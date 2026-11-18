package gallery

import (
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/extend"
	"github.com/goiridium/iridium/core/context/ctxWidget"
	"github.com/goiridium/iridium/core/field/fieldUtil"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/network/wrapper"
)

// Ctx is the context every gallery widget's callbacks receive: the request,
// the signed-in user and the panel, as for Iridium's own widgets.
type Ctx = *ctxWidget.Widget

// pollPath is the route, under a widget's slug, that a polling widget
// reloads itself from.
const pollPath = "/widget"

// Base is what every gallery widget embeds: the slug, label, visibility and
// grid span that every Iridium widget has, and an optional poll interval.
// Its builders return the widget's own type, so a chain keeps it, and it
// implements widget.IWidgetResolvable, so any page's HeaderWidgets or
// FooterWidgets takes a gallery widget.
type Base[W any, C widget.IWidgetConcrete] struct {
	widget.WidgetResolvable[Ctx]
	// PollInterval, when above zero, makes the widget reload itself that often.
	PollInterval time.Duration
	// CardActions are the widget's own buttons (Actions).
	CardActions []*Action
	// ItemActionsArr are the buttons on each item of a list widget (ItemActions).
	ItemActionsArr []*Action

	self W
	kind *kind[W, C]
	// itemKeys lists the keys of the items a list widget shows for a request,
	// which an item action's posted key must be one of.
	itemKeys func(ctx Ctx) []string
}

func newBase[W any, C widget.IWidgetConcrete](self W, k *kind[W, C], slug string) Base[W, C] {
	k.register()
	return Base[W, C]{
		WidgetResolvable: *widget.NewWidget[Ctx](slug),
		self:             self,
		kind:             k,
	}
}

// Builders //

// Label sets the heading shown above the widget. Leave it empty for a widget
// whose card has a title of its own.
func (b *Base[W, C]) Label(label string) W {
	tools.SetFieldValue(&b.LabelStr, label)
	return b.self
}

// LabelFn is a callback wrapper for Label.
func (b *Base[W, C]) LabelFn(fn func(ctx Ctx) string) W {
	tools.SetFieldValue(&b.LabelStr, fn)
	return b.self
}

// Hidden hides the widget: a page leaves it out and refuses its routes with
// 403, so it can keep a widget's data from users who should not see it.
func (b *Base[W, C]) Hidden() W {
	tools.SetFieldValue(&b.HiddenBool, true)
	return b.self
}

// HiddenFn is a callback wrapper for Hidden, checked again on every request
// to the widget's routes.
func (b *Base[W, C]) HiddenFn(fn func(ctx Ctx) bool) W {
	tools.SetFieldValue(&b.HiddenBool, fn)
	return b.self
}

// Visible makes the widget visible, or hidden with Visible(false).
func (b *Base[W, C]) Visible(con ...bool) W {
	visible := len(con) == 0 || con[0]
	tools.SetFieldValue(&b.HiddenBool, !visible)
	return b.self
}

// VisibleFn is a callback wrapper for Visible.
func (b *Base[W, C]) VisibleFn(fn func(ctx Ctx) bool) W {
	tools.SetFieldValue(&b.HiddenBool, func(ctx Ctx) bool { return !fn(ctx) })
	return b.self
}

// Span sets how many columns of the page's widget grid (HeaderColumns or
// FooterColumns) the widget occupies, per breakpoint ("xs" to "2xl").
func (b *Base[W, C]) Span(span map[string]int) W {
	tools.SetFieldValue(&b.ColumnSpanMap, span)
	return b.self
}

// SpanFixed is shorthand for the same span at every breakpoint.
func (b *Base[W, C]) SpanFixed(span int) W {
	tools.SetFieldValue(&b.ColumnSpanMap, fieldUtil.ColumnSpanFixed(span))
	return b.self
}

// SpanFull makes the widget span the full width of the page's widget grid.
func (b *Base[W, C]) SpanFull() W {
	tools.SetFieldValue(&b.ColumnSpanMap, map[string]int{})
	return b.self
}

// Poll makes the widget reload itself every interval from a route of its own,
// so callbacks (StatusFn, ServicesFn, ...) show fresh values without a page
// reload. The reload morphs the widget in place and a failed reload raises
// no toast: the next one tries again. Intervals under a second are raised to
// one second.
func (b *Base[W, C]) Poll(interval time.Duration) W {
	if interval > 0 && interval < time.Second {
		interval = time.Second
	}
	b.PollInterval = interval
	return b.self
}

// Actions sets buttons that run a callback on the server, in the widget's
// footer (beside the heading for Metrics and QuickLinks). After the callback
// the widget renders again in place; see Action.
func (b *Base[W, C]) Actions(actions ...*Action) W {
	b.CardActions = actions
	return b.self
}

// setItemActions sets the buttons on each item of a list widget; keys lists
// the items' keys for a request.
func (b *Base[W, C]) setItemActions(keys func(ctx Ctx) []string, actions []*Action) W {
	b.ItemActionsArr = actions
	b.itemKeys = keys
	return b.self
}

// IWidgetResolvable //

// Resolve resolves the widget for ctx.
func (b *Base[W, C]) Resolve(ctx Ctx) widget.IWidgetConcrete {
	return b.kind.concrete(ctx, b.self)
}

// ResolveViaRequest resolves the widget for a request.
func (b *Base[W, C]) ResolveViaRequest(r *http.Request, w http.ResponseWriter) widget.IWidgetConcrete {
	return b.kind.concreteFor(w, r, b.self)
}

// Component renders the widget for this request outside a page's widget list
// (for example in a custom page's content), or nothing when it is hidden.
func (b *Base[W, C]) Component(w http.ResponseWriter, r *http.Request) templ.Component {
	if b.HiddenFor(w, r) {
		return templ.NopComponent
	}
	return b.kind.component(w, r, b.self)
}

// RegisterRoutes registers the widget's routes under its slug: the one it
// renders again from (for Poll and ActionCtx.Refresh) and one per action.
// The page puts them behind its access checks and the widget's Hidden.
func (b *Base[W, C]) RegisterRoutes(mux wrapper.IMux) {
	mux.HandleFunc("GET "+b.Slug+pollPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if err := b.Component(w, r).Render(r.Context(), w); err != nil {
			logger.Error("gallery widget %q: render: %v", b.Slug, err)
		}
	})
	seen := map[string]bool{}
	for _, a := range b.CardActions {
		if seen["card:"+a.Name] {
			logger.Warn("gallery widget %q has two actions named %q; the second is not registered", b.Slug, a.Name)
			continue
		}
		seen["card:"+a.Name] = true
		mux.HandleFunc("POST "+cardActionRoute(b.Slug, a.Name), b.handleAction(a, false))
	}
	for _, a := range b.ItemActionsArr {
		if seen["item:"+a.Name] {
			logger.Warn("gallery widget %q has two item actions named %q; the second is not registered", b.Slug, a.Name)
			continue
		}
		seen["item:"+a.Name] = true
		mux.HandleFunc("POST "+itemActionRoute(b.Slug, a.Name), b.handleAction(a, true))
	}
}

// resolveFrame resolves the part every gallery widget shares.
func (b *Base[W, C]) resolveFrame(ctx Ctx) (Frame, error) {
	frame := Frame{ID: domID(b.Slug)}
	if base := b.WidgetResolvable.Resolve(ctx); base != nil {
		frame.WidgetConcrete = *base
	} else {
		frame.WidgetConcrete = *widget.NewWidgetConcrete(b.Slug)
	}
	slug, err := routes.Resolve(b.Slug, ctx.GetRequest())
	if err != nil {
		return frame, err
	}
	frame.slug = slug
	frame.SourceURL = ctx.PanelPath() + slug + pollPath
	if b.PollInterval > 0 {
		frame.PollURL = frame.SourceURL
		frame.PollTrigger = pollTrigger(b.PollInterval)
	}
	actionCtx := newActionCtx(ctx.GetRequest(), ctx.GetWriter(), "")
	for _, a := range b.CardActions {
		if button := a.render(actionCtx, cardActionRoute(slug, a.Name), frame.ID); button != nil {
			frame.Actions = append(frame.Actions, button)
		}
	}
	return frame, nil
}

// resolveItemActions resolves the item actions' buttons for each item key.
func (b *Base[W, C]) resolveItemActions(ctx Ctx, frame *Frame, keys []string) {
	if len(b.ItemActionsArr) == 0 {
		return
	}
	frame.ItemActions = make(map[string][]templ.Component, len(keys))
	for _, key := range keys {
		actionCtx := newActionCtx(ctx.GetRequest(), ctx.GetWriter(), key)
		for _, a := range b.ItemActionsArr {
			if button := a.render(actionCtx, itemActionRoute(frame.slug, a.Name), frame.ID); button != nil {
				frame.ItemActions[key] = append(frame.ItemActions[key], button)
			}
		}
	}
}

// Frame is the part of every resolved gallery widget that the shared wrapper
// renders: Iridium's widget fields (slug, label, span) and the poll route.
type Frame struct {
	widget.WidgetConcrete
	// ID is the widget's DOM id, derived from its slug.
	ID string
	// PollURL is where a polling widget reloads itself from; empty otherwise.
	PollURL string
	// PollTrigger is the htmx trigger for the reload ("every 5s").
	PollTrigger string
	// SourceURL is where the widget renders again from.
	SourceURL string
	// Actions are the widget's own resolved action buttons.
	Actions []templ.Component
	// ItemActions are each item's resolved action buttons, by item key.
	ItemActions map[string][]templ.Component
	// ActionsInHeading puts Actions beside the heading, for a widget with no
	// card of its own to hold a footer.
	ActionsInHeading bool

	slug string
}

// GetFrame returns the shared part of a resolved widget.
func (f *Frame) GetFrame() *Frame {
	return f
}

// Registry plumbing //

// kind ties one widget type to its resolver and view in Iridium's registry,
// so an app can replace either with bootstrap.OverrideResolver or
// bootstrap.OverrideView, as for Iridium's own widgets.
type kind[R any, C widget.IWidgetConcrete] struct {
	resolver string
	view     string
	resolve  func(ctx Ctx, v R) (C, error)
	render   func(c C) templ.Component
	once     sync.Once
}

func newKind[R any, C widget.IWidgetConcrete](resolver, view string, resolve func(Ctx, R) (C, error), render func(C) templ.Component) *kind[R, C] {
	return &kind[R, C]{resolver: resolver, view: view, resolve: resolve, render: render}
}

func (k *kind[R, C]) register() {
	k.once.Do(func() {
		registerAssets()
		extend.RegisterContextFactory[R, Ctx](k.resolver, func(w http.ResponseWriter, r *http.Request, _ R) (Ctx, error) {
			return ctxWidget.NewWidgetContext(r, w), nil
		})
		extend.RegisterContextResolver[R, C, Ctx](k.resolver, k.resolve)
		bootstrap.RegisterNamedView[C](k.view, func(c C) (templ.Component, error) {
			return k.render(c), nil
		})
	})
}

func (k *kind[R, C]) concrete(ctx Ctx, v R) widget.IWidgetConcrete {
	return extend.MustResolveConcreteWithContext[R, C, Ctx](ctx, k.resolver, v)
}

func (k *kind[R, C]) concreteFor(w http.ResponseWriter, r *http.Request, v R) widget.IWidgetConcrete {
	return extend.MustResolveConcreteWithRequest[R, C, Ctx](w, r, k.resolver, v)
}

func (k *kind[R, C]) component(w http.ResponseWriter, r *http.Request, v R) templ.Component {
	return extend.MustResolveComponentFromResolvableWithRequest[R, C, Ctx](w, r, k.resolver, k.view, v)
}

// Helpers //

// get resolves a builder value, falling back to fallback when nothing was set.
func get[V any](ctx Ctx, r tools.Resolvable[Ctx, V], fallback V) V {
	if !r.IsSet() {
		return fallback
	}
	return r.Get(ctx)
}

func pollTrigger(interval time.Duration) string {
	if interval%time.Second == 0 {
		return "every " + strconv.FormatInt(int64(interval/time.Second), 10) + "s"
	}
	return "every " + strconv.FormatInt(interval.Milliseconds(), 10) + "ms"
}

// domID turns a slug ("/overview/{id}/licence") into a DOM id
// ("irwg-overview-id-licence").
func domID(slug string) string {
	var b strings.Builder
	b.WriteString("irwg")
	dash := true
	for _, r := range strings.ToLower(slug) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			if dash {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			dash = false
		default:
			dash = true
		}
	}
	return b.String()
}

package gallery

import (
	"encoding/json"
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/attributes"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/i18n"
)

// ItemParam is the form field an item action's button posts its item's key in.
const ItemParam = "irwg_item"

// ActionCtx is the context an action's callbacks receive: Iridium's widget
// context (the request, the user, HXRedirect, Reload, AppendHXTrigger, and
// notification.New(...).Send(ctx)), and the item the action was clicked on.
type ActionCtx struct {
	*ctxWidget.Widget
	item    string
	keep    bool
	refresh []string
}

func newActionCtx(r *http.Request, w http.ResponseWriter, item string) *ActionCtx {
	return &ActionCtx{Widget: ctxWidget.NewWidgetContext(r, w), item: item}
}

// Item is the key of the item an item action was clicked on (a service, a
// task, a row), or "" for a card's own action. A posted key is checked
// against the items the widget shows the user before any callback runs.
func (c *ActionCtx) Item() string {
	return c.item
}

// KeepWidget leaves the widget as it is after the callback. By default it
// renders again with fresh data, which shows what the callback changed.
func (c *ActionCtx) KeepWidget() {
	c.keep = true
}

// Refresh also renders other gallery widgets on the page again after the
// callback, for an action whose change shows in more than one place.
func (c *ActionCtx) Refresh(widgets ...interface{ GetSlug() string }) {
	for _, w := range widgets {
		c.refresh = append(c.refresh, domID(w.GetSlug()))
	}
}

// Action is a button on a gallery widget that runs a callback on the server.
// Give a whole card its actions with Actions, and each item of a list widget
// (a service, a task, a row) its actions with ItemActions.
//
//	gallery.NewAction("rotate").
//		Label("Rotate secret").
//		Confirm("Rotate the secret?", "Apps using the old one stop working.").
//		Can(func(ctx *gallery.ActionCtx) bool { return isAdmin(ctx) }).
//		Callback(func(ctx *gallery.ActionCtx) error {
//			if err := credentials.Rotate(); err != nil {
//				return err
//			}
//			notification.New("Secret rotated").Success().Send(ctx)
//			return nil // the card renders again with the new secret
//		})
//
// After the callback the widget renders again in place, unless the callback
// navigated away (ctx.HXRedirect, ctx.Reload) or called ctx.KeepWidget.
// Returning an error answers with Iridium's error toast; the error itself is
// logged, never shown.
type Action struct {
	Name       string
	Button     *blocks.ButtonResolvable[*ActionCtx]
	CanFn      func(ctx *ActionCtx) bool
	CallbackFn func(ctx *ActionCtx) error
}

// NewAction builds an action. name is its route segment, unique on its
// widget, and its label until Label sets one.
func NewAction(name string) *Action {
	button := blocks.NewButtonResolvable[*ActionCtx](name).
		Style(config.ButtonStyleOutline).
		Size(config.ButtonSizeSmall)
	return &Action{Name: name, Button: button}
}

// Label sets the button's text. An item action with no label shows only its
// icon, named by its tooltip.
func (a *Action) Label(label string) *Action {
	a.Button.Label(label)
	return a
}

// LabelFn is a callback wrapper for Label.
func (a *Action) LabelFn(fn func(ctx *ActionCtx) string) *Action {
	a.Button.LabelFn(fn)
	return a
}

// IconOnly removes the label, for a compact item action; set a Tooltip to
// name it.
func (a *Action) IconOnly() *Action {
	a.Button.Label("")
	return a
}

// Icon sets the button's icon.
func (a *Action) Icon(i *icon.Icon) *Action {
	a.Button.Icon(i)
	return a
}

// Tooltip sets the text shown on hover; it also names an icon-only button.
func (a *Action) Tooltip(tip string) *Action {
	a.Button.Tooltip(tip)
	return a
}

// Style sets the button's style: config.ButtonStyleOutline by default.
func (a *Action) Style(style config.ButtonStyle) *Action {
	a.Button.Style(style)
	return a
}

// Primary styles the button as the main action.
func (a *Action) Primary() *Action {
	return a.Style(config.ButtonStylePrimary)
}

// Destructive styles the button for an action that removes or stops something.
func (a *Action) Destructive() *Action {
	return a.Style(config.ButtonStyleDestructive)
}

// Ghost styles the button without a border, as item actions usually are.
func (a *Action) Ghost() *Action {
	return a.Style(config.ButtonStyleGhost)
}

// Confirm asks the user to confirm in Iridium's dialog before the action runs.
// Empty strings use Iridium's own title and message.
func (a *Action) Confirm(title, message string) *Action {
	a.Button.RequiresConfirmation()
	if title != "" {
		a.Button.ConfirmationTitle(title)
	}
	if message != "" {
		a.Button.ConfirmationMessage(message)
	}
	return a
}

// ConfirmFn asks for confirmation only when fn returns true.
func (a *Action) ConfirmFn(fn func(ctx *ActionCtx) bool) *Action {
	a.Button.RequiresConfirmationFn(fn)
	return a
}

// Hidden hides the button and refuses the action's route.
func (a *Action) Hidden() *Action {
	a.Button.Hidden()
	return a
}

// HiddenFn hides the button, and refuses the route, when fn returns true. For
// an item action ctx.Item() is the item, so it can hide per item.
func (a *Action) HiddenFn(fn func(ctx *ActionCtx) bool) *Action {
	a.Button.HiddenFn(fn)
	return a
}

// VisibleFn shows the button only when fn returns true.
func (a *Action) VisibleFn(fn func(ctx *ActionCtx) bool) *Action {
	a.Button.HiddenFn(func(ctx *ActionCtx) bool { return !fn(ctx) })
	return a
}

// Disabled shows the button greyed out and refuses the action's route.
func (a *Action) Disabled() *Action {
	a.Button.Disabled()
	return a
}

// DisabledFn is a callback wrapper for Disabled.
func (a *Action) DisabledFn(fn func(ctx *ActionCtx) bool) *Action {
	a.Button.DisabledFn(fn)
	return a
}

// Can authorizes the action: a request it refuses gets 403 before the
// callback, and the button is left out for those users. It is checked on
// every request, with ctx.Item() set for an item action.
func (a *Action) Can(fn func(ctx *ActionCtx) bool) *Action {
	a.CanFn = fn
	return a
}

// Callback sets what the action does.
func (a *Action) Callback(fn func(ctx *ActionCtx) error) *Action {
	a.CallbackFn = fn
	return a
}

// allows reports whether ctx may run the action: Can passes and the button is
// neither hidden nor disabled.
func (a *Action) allows(ctx *ActionCtx) bool {
	if a.CallbackFn == nil {
		return false
	}
	if a.CanFn != nil && !a.CanFn(ctx) {
		return false
	}
	button := a.Button.ResolveToConcrete(ctx)
	return button != nil && !button.HiddenBool && !button.DisabledBool
}

// render resolves the action's button for ctx, posting to route and
// replacing the widget whose DOM id is target. It is nil for a user the
// action is hidden from or refuses.
func (a *Action) render(ctx *ActionCtx, route, target string) templ.Component {
	if a.CanFn != nil && !a.CanFn(ctx) {
		return nil
	}
	button := a.Button.ResolveToConcrete(ctx)
	if button == nil || button.HiddenBool {
		return nil
	}
	attrs := attributes.ActionAttributes(route, button.RequiresConfirmationBool,
		button.ConfirmationMessageStr, button.ConfirmationTitleStr, ctx.GetPanelPath(), ctx.GetRequest().Context())
	attrs["hx-target"] = "#" + target
	attrs["hx-swap"] = "outerMorph"
	if ctx.item != "" {
		vals, _ := json.Marshal(map[string]string{ItemParam: ctx.item})
		attrs["hx-vals"] = string(vals)
	}
	for k, v := range button.AttributesMap {
		attrs[k] = v
	}
	button.SetAttributes(attrs)
	return button.Component()
}

// Routes //

func cardActionRoute(slug, name string) string { return slug + "/actions/" + name }
func itemActionRoute(slug, name string) string { return slug + "/items/" + name }

// handleAction answers an action's route: it checks the item and the action's
// own checks, runs the callback, then renders the widget again unless the
// callback navigated away or kept it.
func (b *Base[W, C]) handleAction(a *Action, itemScoped bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		item := ""
		if itemScoped {
			item = r.PostFormValue(ItemParam)
			if item == "" || !b.offers(r, w, item) {
				i18n.Error(r.Context(), w, "errors.forbidden", http.StatusForbidden)
				return
			}
		}
		ctx := newActionCtx(r, w, item)
		if !a.allows(ctx) {
			i18n.Error(r.Context(), w, "errors.forbidden", http.StatusForbidden)
			return
		}
		if err := a.CallbackFn(ctx); err != nil {
			logger.Error("gallery action %q on %s: %v", a.Name, b.Slug, err)
			i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			return
		}
		if len(ctx.refresh) > 0 {
			ctx.AppendHXTrigger("irwg:refresh", map[string]any{"ids": ctx.refresh})
		}
		header := w.Header()
		if ctx.keep || header.Get("HX-Location") != "" || header.Get("HX-Redirect") != "" || header.Get("HX-Refresh") != "" {
			header.Set("HX-Reswap", "none")
			w.WriteHeader(http.StatusOK)
			return
		}
		// A callback can hide its own widget (a dismissed notice): take it
		// off the page rather than morph it into nothing.
		if b.HiddenFor(w, r) {
			header.Set("HX-Reswap", "delete")
			w.WriteHeader(http.StatusOK)
			return
		}
		header.Set("Content-Type", "text/html; charset=utf-8")
		header.Set("Cache-Control", "no-store")
		if err := b.Component(w, r).Render(r.Context(), w); err != nil {
			logger.Error("gallery widget %q: render after action %q: %v", b.Slug, a.Name, err)
		}
	}
}

// offers reports whether item is the key of an item the widget shows for this
// request, so a posted key can only name something the user can see.
func (b *Base[W, C]) offers(r *http.Request, w http.ResponseWriter, item string) bool {
	if b.itemKeys == nil {
		return false
	}
	for _, key := range b.itemKeys(ctxWidget.NewWidgetContext(r, w)) {
		if key == item {
			return true
		}
	}
	return false
}

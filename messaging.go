package gallery

import (
	"hash/fnv"
	"strings"
	"unicode"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/core/tools"
)

// Callout //

// Callout is a tinted notice with an icon, a title, a message and actions:
// a maintenance window, a billing problem, a feature that is not licensed.
// Hide it with HiddenFn when it does not apply.
type Callout struct {
	Base[*Callout, *CalloutConcrete]
	ToneVal  tools.Resolvable[Ctx, Tone]
	IconObj  *icon.Icon
	TitleStr tools.Resolvable[Ctx, string]
	BodyStr  tools.Resolvable[Ctx, string]
	LinksArr tools.Resolvable[Ctx, []Link]
}

// CalloutConcrete is a resolved Callout, the payload of ViewCallout.
type CalloutConcrete struct {
	Frame
	Tone  Tone
	Icon  *icon.Icon
	Title string
	Body  string
	Links []Link
}

func (c *CalloutConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(ViewCallout, c)
}

var calloutKind = newKind(ResolverCallout, ViewCallout, resolveCallout, calloutView)

// NewCallout builds a callout at slug, in the info tone.
func NewCallout(slug string) *Callout {
	c := &Callout{}
	c.Base = newBase(c, calloutKind, slug)
	tools.SetFieldValue(&c.ToneVal, ToneInfo)
	return c
}

// NewFeatureGate builds the notice shown where a feature is not licensed:
// "<feature> is not licensed on this server", with a key icon.
//
//	gallery.NewFeatureGate("gate", "SSO").VisibleFn(func(ctx gallery.Ctx) bool { return !licence.Has("sso") })
func NewFeatureGate(slug, feature string) *Callout {
	c := NewCallout(slug).Tone(ToneWarning).Icon(icons.KeyRound)
	c.TitleFn(func(ctx Ctx) string { return t(ctx.GetRequest().Context(), "gate.title", feature) })
	c.BodyFn(func(ctx Ctx) string { return t(ctx.GetRequest().Context(), "gate.message") })
	return c
}

// Tone sets the callout's colour.
func (c *Callout) Tone(tone Tone) *Callout {
	tools.SetFieldValue(&c.ToneVal, tone)
	return c
}

// ToneFn is a callback wrapper for Tone.
func (c *Callout) ToneFn(fn func(ctx Ctx) Tone) *Callout {
	tools.SetFieldValue(&c.ToneVal, fn)
	return c
}

// Icon sets the icon; each tone has one by default.
func (c *Callout) Icon(i *icon.Icon) *Callout {
	c.IconObj = i
	return c
}

// Title sets the callout's title.
func (c *Callout) Title(title string) *Callout {
	tools.SetFieldValue(&c.TitleStr, title)
	return c
}

// TitleFn is a callback wrapper for Title.
func (c *Callout) TitleFn(fn func(ctx Ctx) string) *Callout {
	tools.SetFieldValue(&c.TitleStr, fn)
	return c
}

// Body sets the message under the title.
func (c *Callout) Body(body string) *Callout {
	tools.SetFieldValue(&c.BodyStr, body)
	return c
}

// BodyFn is a callback wrapper for Body.
func (c *Callout) BodyFn(fn func(ctx Ctx) string) *Callout {
	tools.SetFieldValue(&c.BodyStr, fn)
	return c
}

// Links sets the callout's buttons.
func (c *Callout) Links(links ...Link) *Callout {
	tools.SetFieldValue(&c.LinksArr, links)
	return c
}

// LinksFn is a callback wrapper for Links.
func (c *Callout) LinksFn(fn func(ctx Ctx) []Link) *Callout {
	tools.SetFieldValue(&c.LinksArr, fn)
	return c
}

func resolveCallout(ctx Ctx, v *Callout) (*CalloutConcrete, error) {
	frame, err := v.resolveFrame(ctx)
	if err != nil {
		return nil, err
	}
	tone := v.ToneVal.Get(ctx)
	ic := v.IconObj
	if ic == nil {
		ic = toneIcon(tone)
	}
	return &CalloutConcrete{
		Frame: frame,
		Tone:  tone,
		Icon:  ic,
		Title: v.TitleStr.Get(ctx),
		Body:  v.BodyStr.Get(ctx),
		Links: v.LinksArr.Get(ctx),
	}, nil
}

func toneIcon(tone Tone) *icon.Icon {
	switch tone {
	case ToneSuccess:
		return icons.CircleCheck
	case ToneWarning:
		return icons.TriangleAlert
	case ToneDanger:
		return icons.CircleAlert
	}
	return icons.Info
}

// QuickLinks //

// Shortcut is one tile of a quick links grid.
type Shortcut struct {
	Title       string
	Description string
	Href        string
	Icon        *icon.Icon
	Tone        Tone
	Badge       Badge
}

// NewShortcut returns a shortcut.
func NewShortcut(title, href string) Shortcut {
	return Shortcut{Title: title, Href: href}
}

// WithIcon returns the shortcut with an icon tile, tinted with tone.
func (s Shortcut) WithIcon(i *icon.Icon, tone ...Tone) Shortcut {
	s.Icon = i
	if len(tone) > 0 {
		s.Tone = tone[0]
	}
	return s
}

// WithDescription returns the shortcut with a line under its title.
func (s Shortcut) WithDescription(description string) Shortcut {
	s.Description = description
	return s
}

// WithBadge returns the shortcut with a badge ("3 pending", "New").
func (s Shortcut) WithBadge(b Badge) Shortcut {
	s.Badge = b
	return s
}

// QuickLinks is a grid of shortcut tiles to the places people go most.
type QuickLinks struct {
	Base[*QuickLinks, *QuickLinksConcrete]
	ShortcutsArr tools.Resolvable[Ctx, []Shortcut]
}

// QuickLinksConcrete is a resolved QuickLinks, the payload of ViewQuickLinks.
type QuickLinksConcrete struct {
	Frame
	Shortcuts []Shortcut
}

func (c *QuickLinksConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(ViewQuickLinks, c)
}

var quickLinksKind = newKind(ResolverQuickLinks, ViewQuickLinks, resolveQuickLinks, quickLinksView)

// NewQuickLinks builds a grid of shortcut tiles at slug.
func NewQuickLinks(slug string) *QuickLinks {
	c := &QuickLinks{}
	c.Base = newBase(c, quickLinksKind, slug)
	return c
}

// Shortcuts sets the tiles.
func (c *QuickLinks) Shortcuts(shortcuts ...Shortcut) *QuickLinks {
	tools.SetFieldValue(&c.ShortcutsArr, shortcuts)
	return c
}

// ShortcutsFn is a callback wrapper for Shortcuts, for tiles that depend on
// the user.
func (c *QuickLinks) ShortcutsFn(fn func(ctx Ctx) []Shortcut) *QuickLinks {
	tools.SetFieldValue(&c.ShortcutsArr, fn)
	return c
}

func resolveQuickLinks(ctx Ctx, v *QuickLinks) (*QuickLinksConcrete, error) {
	frame, err := v.resolveFrame(ctx)
	if err != nil {
		return nil, err
	}
	frame.ActionsInHeading = true
	return &QuickLinksConcrete{Frame: frame, Shortcuts: v.ShortcutsArr.Get(ctx)}, nil
}

// EmptyState //

// EmptyState is a centred placeholder for something with nothing in it yet,
// with the action that fills it.
type EmptyState struct {
	Base[*EmptyState, *EmptyStateConcrete]
	IconObj  *icon.Icon
	TitleStr tools.Resolvable[Ctx, string]
	BodyStr  tools.Resolvable[Ctx, string]
	LinksArr tools.Resolvable[Ctx, []Link]
}

// EmptyStateConcrete is a resolved EmptyState, the payload of ViewEmptyState.
type EmptyStateConcrete struct {
	Frame
	Icon  *icon.Icon
	Title string
	Body  string
	Links []Link
}

func (c *EmptyStateConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(ViewEmptyState, c)
}

var emptyStateKind = newKind(ResolverEmptyState, ViewEmptyState, resolveEmptyState, emptyStateView)

// NewEmptyState builds an empty state at slug.
func NewEmptyState(slug string) *EmptyState {
	c := &EmptyState{IconObj: icons.Inbox}
	c.Base = newBase(c, emptyStateKind, slug)
	return c
}

// Icon replaces the inbox icon.
func (c *EmptyState) Icon(i *icon.Icon) *EmptyState {
	c.IconObj = i
	return c
}

// Title sets the heading ("No invoices yet").
func (c *EmptyState) Title(title string) *EmptyState {
	tools.SetFieldValue(&c.TitleStr, title)
	return c
}

// Body sets the message under the heading.
func (c *EmptyState) Body(body string) *EmptyState {
	tools.SetFieldValue(&c.BodyStr, body)
	return c
}

// Links sets the buttons under the message; make the first AsPrimary.
func (c *EmptyState) Links(links ...Link) *EmptyState {
	tools.SetFieldValue(&c.LinksArr, links)
	return c
}

func resolveEmptyState(ctx Ctx, v *EmptyState) (*EmptyStateConcrete, error) {
	frame, err := v.resolveFrame(ctx)
	if err != nil {
		return nil, err
	}
	return &EmptyStateConcrete{
		Frame: frame,
		Icon:  v.IconObj,
		Title: v.TitleStr.Get(ctx),
		Body:  v.BodyStr.Get(ctx),
		Links: v.LinksArr.Get(ctx),
	}, nil
}

// ProfileCard //

// Profile is what a profile card shows about a person or an account.
type Profile struct {
	Name     string
	Subtitle string
	// AvatarURL is an image; without one the card shows initials. In CSP mode
	// the image must come from the app's own origin.
	AvatarURL string
	// Presence colours the dot on the avatar; empty shows none.
	Presence Tone
	Badges   []Badge
	Rows     []Row
	Links    []Link
}

// ProfileCard shows a person or an account: avatar, name, badges, a few
// details and actions. The signed-in user's card, a customer's account
// manager, the owner of a record.
type ProfileCard struct {
	Base[*ProfileCard, *ProfileCardConcrete]
	ProfileVal tools.Resolvable[Ctx, Profile]
}

// ProfileCardConcrete is a resolved ProfileCard, the payload of ViewProfileCard.
type ProfileCardConcrete struct {
	Frame
	Profile Profile
}

func (c *ProfileCardConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(ViewProfileCard, c)
}

var profileCardKind = newKind(ResolverProfileCard, ViewProfileCard, resolveProfileCard, profileCardView)

// NewProfileCard builds a profile card at slug.
func NewProfileCard(slug string) *ProfileCard {
	c := &ProfileCard{}
	c.Base = newBase(c, profileCardKind, slug)
	return c
}

// Profile sets the profile to show.
func (c *ProfileCard) Profile(p Profile) *ProfileCard {
	tools.SetFieldValue(&c.ProfileVal, p)
	return c
}

// ProfileFn is a callback wrapper for Profile; read ctx's user for a "you"
// card.
func (c *ProfileCard) ProfileFn(fn func(ctx Ctx) Profile) *ProfileCard {
	tools.SetFieldValue(&c.ProfileVal, fn)
	return c
}

func resolveProfileCard(ctx Ctx, v *ProfileCard) (*ProfileCardConcrete, error) {
	frame, err := v.resolveFrame(ctx)
	if err != nil {
		return nil, err
	}
	return &ProfileCardConcrete{Frame: frame, Profile: v.ProfileVal.Get(ctx)}, nil
}

// initials are the first letters of a name's first and last words.
func initials(name string) string {
	words := strings.FieldsFunc(name, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	switch len(words) {
	case 0:
		return "?"
	case 1:
		return strings.ToUpper(string([]rune(words[0])[:1]))
	}
	first, last := []rune(words[0]), []rune(words[len(words)-1])
	return strings.ToUpper(string(first[:1]) + string(last[:1]))
}

// avatarSeries picks a stable chart colour for a name's initials.
func avatarSeries(name string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(name))
	return []string{"1", "2", "3", "4", "5"}[h.Sum32()%5]
}

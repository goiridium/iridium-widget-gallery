package gallery

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/extend"
	"github.com/goiridium/iridium/core/tools"
	"github.com/iridiumgo/iridium-icons/icon"
)

// Rows //

type rowKind int

const (
	rowText rowKind = iota
	rowCode
	rowSecret
)

// Row is one label and value line of a detail card. Build it with TextRow,
// BadgeRow, CodeRow, SecretRow or LinkRow, then adjust it with its With and
// As methods.
type Row struct {
	Label  string
	Value  string
	Badges []Badge
	Href   string
	Hint   string
	// Stacked puts the value under the label, for long values and badge lists.
	Stacked bool
	// Muted dims the row, for something present but inactive.
	Muted    bool
	Copyable bool
	// Key names the row for item actions; its label by default.
	Key  string
	kind rowKind
}

// WithKey returns the row with the key its item actions receive.
func (r Row) WithKey(key string) Row {
	r.Key = key
	return r
}

func (r Row) key() string {
	if r.Key != "" {
		return r.Key
	}
	return r.Label
}

func rowKeys(rows []Row) []string {
	keys := make([]string, len(rows))
	for i, r := range rows {
		keys[i] = r.key()
	}
	return keys
}

// TextRow is a plain label and value.
func TextRow(label, value string) Row {
	return Row{Label: label, Value: value}
}

// BadgeRow shows one or more badges as the value. More than two stack under
// the label.
func BadgeRow(label string, badges ...Badge) Row {
	return Row{Label: label, Badges: badges, Stacked: len(badges) > 2}
}

// CodeRow shows value in monospace with a copy button: a serial, an ID, a
// hostname.
func CodeRow(label, value string) Row {
	return Row{Label: label, Value: value, Copyable: true, kind: rowCode}
}

// SecretRow shows value masked, with buttons to reveal and copy it. The value
// is still in the page; pass a masked value for anything the user must never
// read.
func SecretRow(label, value string) Row {
	return Row{Label: label, Value: value, Copyable: true, kind: rowSecret}
}

// LinkRow shows value as a link to href.
func LinkRow(label, value, href string) Row {
	return Row{Label: label, Value: value, Href: href}
}

// WithHint returns the row with a muted note under its value.
func (r Row) WithHint(hint string) Row {
	r.Hint = hint
	return r
}

// WithBadge returns the row with a badge after its value.
func (r Row) WithBadge(b Badge) Row {
	r.Badges = append(append([]Badge(nil), r.Badges...), b)
	return r
}

// AsStacked returns the row with its value under its label.
func (r Row) AsStacked() Row {
	r.Stacked = true
	return r
}

// Dimmed returns the row muted.
func (r Row) Dimmed() Row {
	r.Muted = true
	return r
}

// WithoutCopy returns a code row without its copy button.
func (r Row) WithoutCopy() Row {
	r.Copyable = false
	return r
}

// InfoCard //

// InfoCard is a titled card of label and value rows with an optional status
// badge, note and footer links: the "system" cards of an overview page
// (server, alerts, configuration) and the detail panels of a record.
//
//	gallery.NewInfoCard("server").
//		Title("Server").
//		Icon(icons.Server).
//		StatusFn(func(ctx gallery.Ctx) gallery.Badge { return gallery.NewBadge("Primary", gallery.ToneSuccess) }).
//		RowsFn(func(ctx gallery.Ctx) []gallery.Row {
//			return []gallery.Row{
//				gallery.TextRow("Version", version),
//				gallery.CodeRow("Host", hostname),
//			}
//		})
type InfoCard struct {
	Base[*InfoCard, *InfoCardConcrete]
	TitleStr       tools.Resolvable[Ctx, string]
	DescriptionStr tools.Resolvable[Ctx, string]
	IconObj        *icon.Icon
	IconToneVal    Tone
	StatusVal      tools.Resolvable[Ctx, Badge]
	NoteStr        tools.Resolvable[Ctx, string]
	NoteToneVal    tools.Resolvable[Ctx, Tone]
	RowsArr        tools.Resolvable[Ctx, []Row]
	LinksArr       tools.Resolvable[Ctx, []Link]
}

// InfoCardConcrete is a resolved InfoCard, the payload of ViewInfoCard.
type InfoCardConcrete struct {
	Frame
	Title       string
	Description string
	Icon        *icon.Icon
	IconTone    Tone
	Status      Badge
	Note        string
	NoteTone    Tone
	Rows        []Row
	Links       []Link
}

func (c *InfoCardConcrete) Component() templ.Component {
	return extend.MustResolveTypedView(ViewInfoCard, c)
}

var infoCardKind = newKind(ResolverInfoCard, ViewInfoCard, resolveInfoCard, infoCardView)

// NewInfoCard builds an info card at slug.
func NewInfoCard(slug string) *InfoCard {
	c := &InfoCard{}
	c.Base = newBase(c, infoCardKind, slug)
	return c
}

// Title sets the card's title.
func (c *InfoCard) Title(title string) *InfoCard {
	tools.SetFieldValue(&c.TitleStr, title)
	return c
}

// TitleFn is a callback wrapper for Title.
func (c *InfoCard) TitleFn(fn func(ctx Ctx) string) *InfoCard {
	tools.SetFieldValue(&c.TitleStr, fn)
	return c
}

// Description sets the line under the title.
func (c *InfoCard) Description(description string) *InfoCard {
	tools.SetFieldValue(&c.DescriptionStr, description)
	return c
}

// DescriptionFn is a callback wrapper for Description.
func (c *InfoCard) DescriptionFn(fn func(ctx Ctx) string) *InfoCard {
	tools.SetFieldValue(&c.DescriptionStr, fn)
	return c
}

// Icon sets the icon beside the title, tinted with tone (neutral by default).
func (c *InfoCard) Icon(i *icon.Icon, tone ...Tone) *InfoCard {
	c.IconObj = i
	if len(tone) > 0 {
		c.IconToneVal = tone[0]
	}
	return c
}

// Status sets the badge at the right of the title.
func (c *InfoCard) Status(b Badge) *InfoCard {
	tools.SetFieldValue(&c.StatusVal, b)
	return c
}

// StatusFn is a callback wrapper for Status.
func (c *InfoCard) StatusFn(fn func(ctx Ctx) Badge) *InfoCard {
	tools.SetFieldValue(&c.StatusVal, fn)
	return c
}

// Note sets a paragraph above the rows, tinted with tone: why something is
// missing, what to do next.
func (c *InfoCard) Note(note string, tone ...Tone) *InfoCard {
	tools.SetFieldValue(&c.NoteStr, note)
	if len(tone) > 0 {
		tools.SetFieldValue(&c.NoteToneVal, tone[0])
	}
	return c
}

// NoteFn is a callback wrapper for Note; an empty note shows nothing.
func (c *InfoCard) NoteFn(fn func(ctx Ctx) (string, Tone)) *InfoCard {
	tools.SetFieldValue(&c.NoteStr, func(ctx Ctx) string { note, _ := fn(ctx); return note })
	tools.SetFieldValue(&c.NoteToneVal, func(ctx Ctx) Tone { _, tone := fn(ctx); return tone })
	return c
}

// Rows sets the card's rows.
func (c *InfoCard) Rows(rows ...Row) *InfoCard {
	tools.SetFieldValue(&c.RowsArr, rows)
	return c
}

// RowsFn is a callback wrapper for Rows.
func (c *InfoCard) RowsFn(fn func(ctx Ctx) []Row) *InfoCard {
	tools.SetFieldValue(&c.RowsArr, fn)
	return c
}

// Links sets the buttons in the card's footer.
func (c *InfoCard) Links(links ...Link) *InfoCard {
	tools.SetFieldValue(&c.LinksArr, links)
	return c
}

// LinksFn is a callback wrapper for Links.
func (c *InfoCard) LinksFn(fn func(ctx Ctx) []Link) *InfoCard {
	tools.SetFieldValue(&c.LinksArr, fn)
	return c
}

// ItemActions puts buttons on every row ("Rotate" beside a secret, "Edit"
// beside a value). ctx.Item() is the row's key (WithKey, or its label); use
// HiddenFn to show an action on some rows only.
func (c *InfoCard) ItemActions(actions ...*Action) *InfoCard {
	return c.setItemActions(func(ctx Ctx) []string { return rowKeys(c.RowsArr.Get(ctx)) }, actions)
}

func resolveInfoCard(ctx Ctx, v *InfoCard) (*InfoCardConcrete, error) {
	frame, err := v.resolveFrame(ctx)
	if err != nil {
		return nil, err
	}
	rows := v.RowsArr.Get(ctx)
	v.resolveItemActions(ctx, &frame, rowKeys(rows))
	return &InfoCardConcrete{
		Frame:       frame,
		Title:       v.TitleStr.Get(ctx),
		Description: v.DescriptionStr.Get(ctx),
		Icon:        v.IconObj,
		IconTone:    v.IconToneVal,
		Status:      v.StatusVal.Get(ctx),
		Note:        v.NoteStr.Get(ctx),
		NoteTone:    v.NoteToneVal.Get(ctx),
		Rows:        rows,
		Links:       v.LinksArr.Get(ctx),
	}, nil
}

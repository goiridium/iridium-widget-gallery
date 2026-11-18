package gallery

import (
	"cmp"
	"slices"
	"strconv"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/extend"
	"github.com/goiridium/iridium/core/tools"
	"github.com/iridiumgo/iridium-icons/icon"
)

// ValueFormat writes a widget's numbers; FormatNumber with no decimals by
// default.
type ValueFormat func(v float64) string

func defaultFormat(v float64) string {
	return FormatNumber(v, 0)
}

// CategoryBar //

// Segment is one part of a category bar.
type Segment struct {
	Label string
	Value float64
	// Tone colours the segment; without one, segments take the theme's chart
	// colours in turn.
	Tone Tone
}

// NewSegment returns a segment.
func NewSegment(label string, value float64) Segment {
	return Segment{Label: label, Value: value}
}

// WithTone returns the segment in a fixed colour.
func (s Segment) WithTone(tone Tone) Segment {
	s.Tone = tone
	return s
}

// CategoryBar splits one total into coloured parts with a legend: storage by
// file type, tickets by status, traffic by source.
//
//	gallery.NewCategoryBar("storage").
//		Title("Storage").
//		Format(func(v float64) string { return gallery.FormatNumber(v, 1) + " GB" }).
//		Segments(
//			gallery.NewSegment("Video", 412),
//			gallery.NewSegment("Images", 128),
//			gallery.NewSegment("Free", 210).WithTone(gallery.ToneNeutral),
//		)
type CategoryBar struct {
	Base[*CategoryBar, *CategoryBarConcrete]
	TitleStr       tools.Resolvable[Ctx, string]
	DescriptionStr tools.Resolvable[Ctx, string]
	IconObj        *icon.Icon
	SegmentsArr    tools.Resolvable[Ctx, []Segment]
	TotalStr       tools.Resolvable[Ctx, string]
	FormatFn       ValueFormat
}

// CategoryBarConcrete is a resolved CategoryBar, the payload of ViewCategoryBar.
type CategoryBarConcrete struct {
	Frame
	Title       string
	Description string
	Icon        *icon.Icon
	Segments    []Segment
	// Total is the headline above the bar; the formatted sum by default.
	Total  string
	Sum    float64
	Format ValueFormat
}

func (c *CategoryBarConcrete) Component() templ.Component {
	return extend.MustResolveTypedView(ViewCategoryBar, c)
}

// colour is the i-th segment's colour: its tone, or else the theme's chart
// colours (1 to 5) in turn.
func (c *CategoryBarConcrete) colour(i int, s Segment) templ.Attributes {
	if s.Tone != "" {
		return templ.Attributes{"data-tone": s.Tone.attr()}
	}
	return templ.Attributes{"data-series": strconv.Itoa(i%5 + 1)}
}

func (c *CategoryBarConcrete) share(s Segment) float64 {
	return ratio(s.Value, c.Sum)
}

var categoryBarKind = newKind(ResolverCategoryBar, ViewCategoryBar, resolveCategoryBar, categoryBarView)

// NewCategoryBar builds a category bar at slug.
func NewCategoryBar(slug string) *CategoryBar {
	c := &CategoryBar{FormatFn: defaultFormat}
	c.Base = newBase(c, categoryBarKind, slug)
	return c
}

// Title sets the card's title.
func (c *CategoryBar) Title(title string) *CategoryBar {
	tools.SetFieldValue(&c.TitleStr, title)
	return c
}

// Description sets the line under the title.
func (c *CategoryBar) Description(description string) *CategoryBar {
	tools.SetFieldValue(&c.DescriptionStr, description)
	return c
}

// Icon sets the icon beside the title.
func (c *CategoryBar) Icon(i *icon.Icon) *CategoryBar {
	c.IconObj = i
	return c
}

// Segments sets the parts of the bar, in order.
func (c *CategoryBar) Segments(segments ...Segment) *CategoryBar {
	tools.SetFieldValue(&c.SegmentsArr, segments)
	return c
}

// SegmentsFn is a callback wrapper for Segments.
func (c *CategoryBar) SegmentsFn(fn func(ctx Ctx) []Segment) *CategoryBar {
	tools.SetFieldValue(&c.SegmentsArr, fn)
	return c
}

// Total replaces the headline above the bar (the formatted sum).
func (c *CategoryBar) Total(total string) *CategoryBar {
	tools.SetFieldValue(&c.TotalStr, total)
	return c
}

// TotalFn is a callback wrapper for Total.
func (c *CategoryBar) TotalFn(fn func(ctx Ctx) string) *CategoryBar {
	tools.SetFieldValue(&c.TotalStr, fn)
	return c
}

// Format sets how values are written.
func (c *CategoryBar) Format(format ValueFormat) *CategoryBar {
	if format != nil {
		c.FormatFn = format
	}
	return c
}

func resolveCategoryBar(ctx Ctx, v *CategoryBar) (*CategoryBarConcrete, error) {
	frame, err := v.resolveFrame(ctx)
	if err != nil {
		return nil, err
	}
	segments := v.SegmentsArr.Get(ctx)
	sum := 0.0
	for _, s := range segments {
		if s.Value > 0 {
			sum += s.Value
		}
	}
	return &CategoryBarConcrete{
		Frame:       frame,
		Title:       v.TitleStr.Get(ctx),
		Description: v.DescriptionStr.Get(ctx),
		Icon:        v.IconObj,
		Segments:    segments,
		Total:       get(ctx, v.TotalStr, v.FormatFn(sum)),
		Sum:         sum,
		Format:      v.FormatFn,
	}, nil
}

// BarList //

// BarItem is one ranked row of a bar list.
type BarItem struct {
	Label string
	Value float64
	Href  string
	Icon  *icon.Icon
	// Key names the item for item actions; its label by default.
	Key string
}

// WithKey returns the item with the key its item actions receive.
func (b BarItem) WithKey(key string) BarItem {
	b.Key = key
	return b
}

func (b BarItem) key() string {
	if b.Key != "" {
		return b.Key
	}
	return b.Label
}

// NewBarItem returns a bar item.
func NewBarItem(label string, value float64) BarItem {
	return BarItem{Label: label, Value: value}
}

// WithLink returns the item linking to href.
func (b BarItem) WithLink(href string) BarItem {
	b.Href = href
	return b
}

// WithIcon returns the item with an icon before its label.
func (b BarItem) WithIcon(i *icon.Icon) BarItem {
	b.Icon = i
	return b
}

// BarList ranks items with a bar behind each, sized against the largest: top
// pages, busiest customers, most common errors.
type BarList struct {
	Base[*BarList, *BarListConcrete]
	TitleStr       tools.Resolvable[Ctx, string]
	DescriptionStr tools.Resolvable[Ctx, string]
	IconObj        *icon.Icon
	ItemsArr       tools.Resolvable[Ctx, []BarItem]
	LinksArr       tools.Resolvable[Ctx, []Link]
	NameHeading    string
	ValueHeading   string
	LimitInt       int
	KeepOrder      bool
	FormatFn       ValueFormat
	ToneVal        Tone
}

// BarListConcrete is a resolved BarList, the payload of ViewBarList.
type BarListConcrete struct {
	Frame
	Title        string
	Description  string
	Icon         *icon.Icon
	Items        []BarItem
	Links        []Link
	NameHeading  string
	ValueHeading string
	Max          float64
	Format       ValueFormat
	Tone         Tone
}

func (c *BarListConcrete) Component() templ.Component {
	return extend.MustResolveTypedView(ViewBarList, c)
}

var barListKind = newKind(ResolverBarList, ViewBarList, resolveBarList, barListView)

// NewBarList builds a bar list at slug.
func NewBarList(slug string) *BarList {
	c := &BarList{FormatFn: defaultFormat, ToneVal: TonePrimary}
	c.Base = newBase(c, barListKind, slug)
	return c
}

// Title sets the card's title.
func (c *BarList) Title(title string) *BarList {
	tools.SetFieldValue(&c.TitleStr, title)
	return c
}

// Description sets the line under the title.
func (c *BarList) Description(description string) *BarList {
	tools.SetFieldValue(&c.DescriptionStr, description)
	return c
}

// Icon sets the icon beside the title.
func (c *BarList) Icon(i *icon.Icon) *BarList {
	c.IconObj = i
	return c
}

// Items sets the rows. They are sorted largest first unless KeepOrder is set.
func (c *BarList) Items(items ...BarItem) *BarList {
	tools.SetFieldValue(&c.ItemsArr, items)
	return c
}

// ItemsFn is a callback wrapper for Items.
func (c *BarList) ItemsFn(fn func(ctx Ctx) []BarItem) *BarList {
	tools.SetFieldValue(&c.ItemsArr, fn)
	return c
}

// Headings sets the small headings over the names and the values.
func (c *BarList) Headings(name, value string) *BarList {
	c.NameHeading, c.ValueHeading = name, value
	return c
}

// Limit shows only the first n rows.
func (c *BarList) Limit(n int) *BarList {
	c.LimitInt = n
	return c
}

// Unsorted keeps the rows in the order given.
func (c *BarList) Unsorted() *BarList {
	c.KeepOrder = true
	return c
}

// Format sets how values are written.
func (c *BarList) Format(format ValueFormat) *BarList {
	if format != nil {
		c.FormatFn = format
	}
	return c
}

// Tone sets the bars' colour (primary by default).
func (c *BarList) Tone(tone Tone) *BarList {
	c.ToneVal = tone
	return c
}

// Links sets the buttons in the card's footer ("View all").
func (c *BarList) Links(links ...Link) *BarList {
	tools.SetFieldValue(&c.LinksArr, links)
	return c
}

// ItemActions puts buttons on every row ("Block", "Details"); ctx.Item() is
// the row's key (WithKey, or its label).
func (c *BarList) ItemActions(actions ...*Action) *BarList {
	return c.setItemActions(func(ctx Ctx) []string { return barKeys(c.items(ctx)) }, actions)
}

// items are the rows shown for ctx: sorted and limited.
func (c *BarList) items(ctx Ctx) []BarItem {
	items := slices.Clone(c.ItemsArr.Get(ctx))
	if !c.KeepOrder {
		slices.SortStableFunc(items, func(a, b BarItem) int { return cmp.Compare(b.Value, a.Value) })
	}
	if c.LimitInt > 0 && len(items) > c.LimitInt {
		items = items[:c.LimitInt]
	}
	return items
}

func barKeys(items []BarItem) []string {
	keys := make([]string, len(items))
	for i, item := range items {
		keys[i] = item.key()
	}
	return keys
}

func resolveBarList(ctx Ctx, v *BarList) (*BarListConcrete, error) {
	frame, err := v.resolveFrame(ctx)
	if err != nil {
		return nil, err
	}
	items := v.items(ctx)
	v.resolveItemActions(ctx, &frame, barKeys(items))
	maxValue := 0.0
	for _, item := range items {
		maxValue = max(maxValue, item.Value)
	}
	return &BarListConcrete{
		Frame:        frame,
		Title:        v.TitleStr.Get(ctx),
		Description:  v.DescriptionStr.Get(ctx),
		Icon:         v.IconObj,
		Items:        items,
		Links:        v.LinksArr.Get(ctx),
		NameHeading:  v.NameHeading,
		ValueHeading: v.ValueHeading,
		Max:          maxValue,
		Format:       v.FormatFn,
		Tone:         v.ToneVal,
	}, nil
}

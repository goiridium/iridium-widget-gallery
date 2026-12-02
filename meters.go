package gallery

import (
	"math"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/bootstrap/extend"
	"github.com/goiridium/iridium/core/tools"
)

// Meter is one usage bar: how much of a limit is used.
type Meter struct {
	Label string
	Used  float64
	Limit float64
	// Unit follows the numbers ("GB", "seats").
	Unit string
	// Caption is a muted line under the bar ("Resets on Dec 1").
	Caption string
	// Tone overrides the colour the thresholds would give.
	Tone Tone
}

// NewMeter returns a meter of used out of limit.
func NewMeter(label string, used, limit float64) Meter {
	return Meter{Label: label, Used: used, Limit: limit}
}

// WithUnit returns the meter with a unit after its numbers.
func (m Meter) WithUnit(unit string) Meter {
	m.Unit = unit
	return m
}

// WithCaption returns the meter with a muted line under its bar.
func (m Meter) WithCaption(caption string) Meter {
	m.Caption = caption
	return m
}

// WithTone returns the meter in a fixed colour.
func (m Meter) WithTone(tone Tone) Meter {
	m.Tone = tone
	return m
}

func (m Meter) ratio() float64 {
	return ratio(m.Used, m.Limit)
}

func (m Meter) amount() string {
	text := FormatNumber(m.Used, 1) + " / " + FormatNumber(m.Limit, 1)
	if m.Unit != "" {
		text += " " + m.Unit
	}
	return text
}

// Meters is a card of usage bars: storage, API calls, seats, build minutes.
// Each bar turns amber and then red as it nears its limit.
type Meters struct {
	Base[*Meters, *MetersConcrete]
	TitleStr       tools.Resolvable[Ctx, string]
	DescriptionStr tools.Resolvable[Ctx, string]
	IconObj        *icon.Icon
	MetersArr      tools.Resolvable[Ctx, []Meter]
	LinksArr       tools.Resolvable[Ctx, []Link]
	ThresholdsVal  Thresholds
}

// MetersConcrete is a resolved Meters, the payload of ViewMeters.
type MetersConcrete struct {
	Frame
	Title       string
	Description string
	Icon        *icon.Icon
	Meters      []Meter
	Links       []Link
	Thresholds  Thresholds
}

func (c *MetersConcrete) Component() templ.Component {
	return extend.MustResolveTypedView(ViewMeters, c)
}

func (c *MetersConcrete) tone(m Meter) Tone {
	if m.Tone != "" {
		return m.Tone
	}
	if m.Limit > 0 && m.Used > m.Limit {
		return ToneDanger
	}
	return c.Thresholds.Tone(m.ratio())
}

var metersKind = newKind(ResolverMeters, ViewMeters, resolveMeters, metersView)

// NewMeters builds a card of usage bars at slug.
func NewMeters(slug string) *Meters {
	c := &Meters{ThresholdsVal: DefaultThresholds}
	c.Base = newBase(c, metersKind, slug)
	return c
}

// Title sets the card's title.
func (c *Meters) Title(title string) *Meters {
	tools.SetFieldValue(&c.TitleStr, title)
	return c
}

// Description sets the line under the title.
func (c *Meters) Description(description string) *Meters {
	tools.SetFieldValue(&c.DescriptionStr, description)
	return c
}

// Icon sets the icon beside the title.
func (c *Meters) Icon(i *icon.Icon) *Meters {
	c.IconObj = i
	return c
}

// Meters sets the bars.
func (c *Meters) Meters(meters ...Meter) *Meters {
	tools.SetFieldValue(&c.MetersArr, meters)
	return c
}

// MetersFn is a callback wrapper for Meters.
func (c *Meters) MetersFn(fn func(ctx Ctx) []Meter) *Meters {
	tools.SetFieldValue(&c.MetersArr, fn)
	return c
}

// Thresholds sets where the bars turn amber and red (75% and 90% by default).
func (c *Meters) Thresholds(th Thresholds) *Meters {
	c.ThresholdsVal = th
	return c
}

// Links sets the buttons in the card's footer ("Upgrade plan").
func (c *Meters) Links(links ...Link) *Meters {
	tools.SetFieldValue(&c.LinksArr, links)
	return c
}

func resolveMeters(ctx Ctx, v *Meters) (*MetersConcrete, error) {
	frame, err := v.resolveFrame(ctx)
	if err != nil {
		return nil, err
	}
	return &MetersConcrete{
		Frame:       frame,
		Title:       v.TitleStr.Get(ctx),
		Description: v.DescriptionStr.Get(ctx),
		Icon:        v.IconObj,
		Meters:      v.MetersArr.Get(ctx),
		Links:       v.LinksArr.Get(ctx),
		Thresholds:  v.ThresholdsVal,
	}, nil
}

// Gauges //

// Gauge is one ring: a value out of a maximum, with its reading in the middle.
type Gauge struct {
	Label string
	Value float64
	Max   float64
	// Display replaces the percentage in the middle of the ring ("42°C").
	Display string
	Caption string
	Tone    Tone
}

// NewGauge returns a gauge of value out of max.
func NewGauge(label string, value, max float64) Gauge {
	return Gauge{Label: label, Value: value, Max: max}
}

// WithDisplay returns the gauge showing display in the ring instead of a
// percentage.
func (g Gauge) WithDisplay(display string) Gauge {
	g.Display = display
	return g
}

// WithCaption returns the gauge with a muted line under its label.
func (g Gauge) WithCaption(caption string) Gauge {
	g.Caption = caption
	return g
}

// WithTone returns the gauge in a fixed colour.
func (g Gauge) WithTone(tone Tone) Gauge {
	g.Tone = tone
	return g
}

func (g Gauge) ratio() float64 {
	return ratio(g.Value, g.Max)
}

func (g Gauge) display() string {
	if g.Display != "" {
		return g.Display
	}
	return FormatPercent(g.ratio(), 0)
}

// ringRadius and ringLength size the gauge ring's SVG circle.
const ringRadius = 40.0

var ringLength = 2 * math.Pi * ringRadius

func ringDash(r float64) string {
	filled := ringLength * r
	return num(filled) + " " + num(ringLength)
}

// Gauges is a card of progress rings: CPU, memory, a goal reached, a score.
type Gauges struct {
	Base[*Gauges, *GaugesConcrete]
	TitleStr       tools.Resolvable[Ctx, string]
	DescriptionStr tools.Resolvable[Ctx, string]
	IconObj        *icon.Icon
	GaugesArr      tools.Resolvable[Ctx, []Gauge]
	ThresholdsVal  Thresholds
}

// GaugesConcrete is a resolved Gauges, the payload of ViewGauges.
type GaugesConcrete struct {
	Frame
	Title       string
	Description string
	Icon        *icon.Icon
	Gauges      []Gauge
	Thresholds  Thresholds
}

func (c *GaugesConcrete) Component() templ.Component {
	return extend.MustResolveTypedView(ViewGauges, c)
}

func (c *GaugesConcrete) tone(g Gauge) Tone {
	if g.Tone != "" {
		return g.Tone
	}
	return c.Thresholds.Tone(g.ratio())
}

var gaugesKind = newKind(ResolverGauges, ViewGauges, resolveGauges, gaugesView)

// NewGauges builds a card of progress rings at slug.
func NewGauges(slug string) *Gauges {
	c := &Gauges{ThresholdsVal: DefaultThresholds}
	c.Base = newBase(c, gaugesKind, slug)
	return c
}

// Title sets the card's title.
func (c *Gauges) Title(title string) *Gauges {
	tools.SetFieldValue(&c.TitleStr, title)
	return c
}

// Description sets the line under the title.
func (c *Gauges) Description(description string) *Gauges {
	tools.SetFieldValue(&c.DescriptionStr, description)
	return c
}

// Icon sets the icon beside the title.
func (c *Gauges) Icon(i *icon.Icon) *Gauges {
	c.IconObj = i
	return c
}

// Gauges sets the rings.
func (c *Gauges) Gauges(gauges ...Gauge) *Gauges {
	tools.SetFieldValue(&c.GaugesArr, gauges)
	return c
}

// GaugesFn is a callback wrapper for Gauges.
func (c *Gauges) GaugesFn(fn func(ctx Ctx) []Gauge) *Gauges {
	tools.SetFieldValue(&c.GaugesArr, fn)
	return c
}

// Thresholds sets where the rings turn amber and red (75% and 90% by
// default); Thresholds{Invert: true} for a value where low is bad.
func (c *Gauges) Thresholds(th Thresholds) *Gauges {
	c.ThresholdsVal = th
	return c
}

func resolveGauges(ctx Ctx, v *Gauges) (*GaugesConcrete, error) {
	frame, err := v.resolveFrame(ctx)
	if err != nil {
		return nil, err
	}
	return &GaugesConcrete{
		Frame:       frame,
		Title:       v.TitleStr.Get(ctx),
		Description: v.DescriptionStr.Get(ctx),
		Icon:        v.IconObj,
		Gauges:      v.GaugesArr.Get(ctx),
		Thresholds:  v.ThresholdsVal,
	}, nil
}

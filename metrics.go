package gallery

import (
	"context"
	"math"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/bootstrap/extend"
	"github.com/goiridium/iridium/core/tools"
)

// Metric is one KPI tile: a value, its change against a previous period and
// a sparkline of its recent history.
type Metric struct {
	Label string
	// Value is shown as given ("$48,210", "1,284", "98.2%"). A plain number
	// counts up when it first renders.
	Value string
	Icon  *icon.Icon
	// Change is the fractional change against the previous period
	// (0.124 for +12.4%); set it with WithChange.
	Change    float64
	HasChange bool
	// Caption follows the change ("vs last week").
	Caption string
	// Trend is the recent history, oldest first, drawn as a sparkline.
	Trend []float64
	// LowerIsBetter colours a fall green and a rise red (costs, latency, churn).
	LowerIsBetter bool
	Href          string
}

// NewMetric returns a metric.
func NewMetric(label, value string) Metric {
	return Metric{Label: label, Value: value}
}

// WithChange returns the metric with its change against a previous period
// (0.124 for +12.4%) and what that period was ("last week").
func (m Metric) WithChange(change float64, period string) Metric {
	m.Change, m.HasChange, m.Caption = change, true, period
	return m
}

// WithTrend returns the metric with a sparkline of points, oldest first.
func (m Metric) WithTrend(points ...float64) Metric {
	m.Trend = points
	return m
}

// WithIcon returns the metric with an icon.
func (m Metric) WithIcon(i *icon.Icon) Metric {
	m.Icon = i
	return m
}

// WithLink returns the metric linking to href.
func (m Metric) WithLink(href string) Metric {
	m.Href = href
	return m
}

// Inverted returns the metric with a fall shown as the good direction.
func (m Metric) Inverted() Metric {
	m.LowerIsBetter = true
	return m
}

// changeTone is the colour of the metric's change.
func (m Metric) changeTone() Tone {
	if !m.HasChange || m.Change == 0 {
		return ToneNeutral
	}
	if (m.Change > 0) != m.LowerIsBetter {
		return ToneSuccess
	}
	return ToneDanger
}

func (m Metric) changeText() string {
	sign := "+"
	if m.Change < 0 {
		sign = "−"
	}
	return sign + FormatPercent(math.Abs(m.Change), 1)
}

func (m Metric) caption(ctx context.Context) string {
	if m.Caption == "" {
		return ""
	}
	return t(ctx, "metric.vs", m.Caption)
}

// Metrics is a row of KPI tiles, each with a value, a coloured change and a
// sparkline. The tiles wrap to fit the width they have.
//
//	gallery.NewMetrics("kpis").Metrics(
//		gallery.NewMetric("Revenue", "$48,210").WithChange(0.124, "last month").WithTrend(31, 35, 33, 40, 44, 48),
//		gallery.NewMetric("Churn", "2.1%").WithChange(-0.08, "last month").Inverted(),
//	)
type Metrics struct {
	Base[*Metrics, *MetricsConcrete]
	MetricsArr tools.Resolvable[Ctx, []Metric]
}

// MetricsConcrete is a resolved Metrics, the payload of ViewMetrics.
type MetricsConcrete struct {
	Frame
	Metrics []Metric
}

func (c *MetricsConcrete) Component() templ.Component {
	return extend.MustResolveTypedView(ViewMetrics, c)
}

var metricsKind = newKind(ResolverMetrics, ViewMetrics, resolveMetrics, metricsView)

// NewMetrics builds a row of KPI tiles at slug.
func NewMetrics(slug string) *Metrics {
	c := &Metrics{}
	c.Base = newBase(c, metricsKind, slug)
	return c
}

// Metrics sets the tiles.
func (c *Metrics) Metrics(metrics ...Metric) *Metrics {
	tools.SetFieldValue(&c.MetricsArr, metrics)
	return c
}

// MetricsFn is a callback wrapper for Metrics.
func (c *Metrics) MetricsFn(fn func(ctx Ctx) []Metric) *Metrics {
	tools.SetFieldValue(&c.MetricsArr, fn)
	return c
}

func resolveMetrics(ctx Ctx, v *Metrics) (*MetricsConcrete, error) {
	frame, err := v.resolveFrame(ctx)
	if err != nil {
		return nil, err
	}
	frame.ActionsInHeading = true
	return &MetricsConcrete{Frame: frame, Metrics: v.MetricsArr.Get(ctx)}, nil
}

// Sparkline //

const (
	sparkWidth  = 120.0
	sparkHeight = 36.0
	sparkPad    = 3.0
)

// sparkPoints maps values onto the sparkline's box, oldest at the left.
func sparkPoints(values []float64) [][2]float64 {
	if len(values) < 2 {
		return nil
	}
	lo, hi := values[0], values[0]
	for _, v := range values {
		lo, hi = math.Min(lo, v), math.Max(hi, v)
	}
	span := hi - lo
	points := make([][2]float64, len(values))
	for i, v := range values {
		x := float64(i) / float64(len(values)-1) * sparkWidth
		y := sparkHeight / 2
		if span > 0 {
			y = sparkPad + (1-(v-lo)/span)*(sparkHeight-2*sparkPad)
		}
		points[i] = [2]float64{x, y}
	}
	return points
}

// sparkLine is the polyline's points attribute.
func sparkLine(values []float64) string {
	var b strings.Builder
	for i, p := range sparkPoints(values) {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(num(p[0]) + "," + num(p[1]))
	}
	return b.String()
}

// sparkArea is the path of the shaded area under the line.
func sparkArea(values []float64) string {
	points := sparkPoints(values)
	if len(points) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("M0," + num(sparkHeight))
	for _, p := range points {
		b.WriteString(" L" + num(p[0]) + "," + num(p[1]))
	}
	b.WriteString(" L" + num(sparkWidth) + "," + num(sparkHeight) + " Z")
	return b.String()
}

func sparkViewBox() string {
	return "0 0 " + num(sparkWidth) + " " + num(sparkHeight)
}

func num(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64)
}

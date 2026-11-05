package gallery

import (
	"context"
	"math"
	"time"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/core/tools"
)

// ServiceStatus is the health of one service.
type ServiceStatus string

const (
	StatusOperational ServiceStatus = "operational"
	StatusDegraded    ServiceStatus = "degraded"
	StatusDown        ServiceStatus = "down"
	StatusMaintenance ServiceStatus = "maintenance"
	StatusUnknown     ServiceStatus = "unknown"
)

// Tone is the colour the status shows in.
func (s ServiceStatus) Tone() Tone {
	switch s {
	case StatusOperational:
		return ToneSuccess
	case StatusDegraded:
		return ToneWarning
	case StatusDown:
		return ToneDanger
	case StatusMaintenance:
		return ToneInfo
	}
	return ToneNeutral
}

func (s ServiceStatus) label(ctx context.Context) string {
	if s == "" {
		s = StatusUnknown
	}
	return t(ctx, "status."+string(s))
}

// Service is one row of a status board.
type Service struct {
	Name   string
	Status ServiceStatus
	// Detail is a muted line under the name ("p95 182 ms", "3 of 4 nodes").
	Detail string
	Href   string
	Icon   *icon.Icon
	// Key names the service for item actions; its name by default.
	Key string
}

// WithKey returns the service with the key its item actions receive.
func (s Service) WithKey(key string) Service {
	s.Key = key
	return s
}

func (s Service) key() string {
	if s.Key != "" {
		return s.Key
	}
	return s.Name
}

func serviceKeys(services []Service) []string {
	keys := make([]string, len(services))
	for i, s := range services {
		keys[i] = s.key()
	}
	return keys
}

// NewService returns a service.
func NewService(name string, status ServiceStatus) Service {
	return Service{Name: name, Status: status}
}

// WithDetail returns the service with a muted line under its name.
func (s Service) WithDetail(detail string) Service {
	s.Detail = detail
	return s
}

// WithLink returns the service linking to href.
func (s Service) WithLink(href string) Service {
	s.Href = href
	return s
}

// WithIcon returns the service with an icon before its name.
func (s Service) WithIcon(i *icon.Icon) Service {
	s.Icon = i
	return s
}

// StatusBoard lists services with their health under a summary banner ("All
// systems operational", "Partial outage"). Give it Poll to keep it current.
//
//	gallery.NewStatusBoard("health").
//		Title("Services").
//		ServicesFn(func(ctx gallery.Ctx) []gallery.Service { return checks.Run() }).
//		Poll(10 * time.Second)
type StatusBoard struct {
	Base[*StatusBoard, *StatusBoardConcrete]
	TitleStr       tools.Resolvable[Ctx, string]
	DescriptionStr tools.Resolvable[Ctx, string]
	IconObj        *icon.Icon
	ServicesArr    tools.Resolvable[Ctx, []Service]
	LinksArr       tools.Resolvable[Ctx, []Link]
	HideSummary    bool
}

// StatusBoardConcrete is a resolved StatusBoard, the payload of ViewStatusBoard.
type StatusBoardConcrete struct {
	Frame
	Title       string
	Description string
	Icon        *icon.Icon
	Services    []Service
	Links       []Link
	Summary     bool
	CheckedAt   time.Time
}

func (c *StatusBoardConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(ViewStatusBoard, c)
}

// Overall sums the services up: the worst status, with "major outage" when
// most of them are down.
func (c *StatusBoardConcrete) Overall() (Tone, string) {
	down, degraded, maintenance := 0, 0, 0
	for _, s := range c.Services {
		switch s.Status {
		case StatusDown:
			down++
		case StatusDegraded:
			degraded++
		case StatusMaintenance:
			maintenance++
		}
	}
	switch {
	case down > 0 && down*2 >= len(c.Services):
		return ToneDanger, "status.major_outage"
	case down > 0:
		return ToneDanger, "status.partial_outage"
	case degraded > 0:
		return ToneWarning, "status.partial_outage"
	case maintenance > 0:
		return ToneInfo, "status.under_maintenance"
	}
	return ToneSuccess, "status.all_operational"
}

var statusBoardKind = newKind(ResolverStatusBoard, ViewStatusBoard, resolveStatusBoard, statusBoardView)

// NewStatusBoard builds a status board at slug.
func NewStatusBoard(slug string) *StatusBoard {
	c := &StatusBoard{}
	c.Base = newBase(c, statusBoardKind, slug)
	return c
}

// Title sets the card's title.
func (c *StatusBoard) Title(title string) *StatusBoard {
	tools.SetFieldValue(&c.TitleStr, title)
	return c
}

// Description sets the line under the title.
func (c *StatusBoard) Description(description string) *StatusBoard {
	tools.SetFieldValue(&c.DescriptionStr, description)
	return c
}

// Icon sets the icon beside the title.
func (c *StatusBoard) Icon(i *icon.Icon) *StatusBoard {
	c.IconObj = i
	return c
}

// Services sets the rows.
func (c *StatusBoard) Services(services ...Service) *StatusBoard {
	tools.SetFieldValue(&c.ServicesArr, services)
	return c
}

// ServicesFn is a callback wrapper for Services, run on every render and poll.
func (c *StatusBoard) ServicesFn(fn func(ctx Ctx) []Service) *StatusBoard {
	tools.SetFieldValue(&c.ServicesArr, fn)
	return c
}

// WithoutSummary leaves out the summary banner.
func (c *StatusBoard) WithoutSummary() *StatusBoard {
	c.HideSummary = true
	return c
}

// Links sets the buttons in the card's footer ("Status page").
func (c *StatusBoard) Links(links ...Link) *StatusBoard {
	tools.SetFieldValue(&c.LinksArr, links)
	return c
}

// ItemActions puts buttons on every service ("Restart", "Silence"); ctx.Item()
// is the service's key (WithKey, or its name).
func (c *StatusBoard) ItemActions(actions ...*Action) *StatusBoard {
	return c.setItemActions(func(ctx Ctx) []string { return serviceKeys(c.ServicesArr.Get(ctx)) }, actions)
}

func resolveStatusBoard(ctx Ctx, v *StatusBoard) (*StatusBoardConcrete, error) {
	frame, err := v.resolveFrame(ctx)
	if err != nil {
		return nil, err
	}
	services := v.ServicesArr.Get(ctx)
	v.resolveItemActions(ctx, &frame, serviceKeys(services))
	return &StatusBoardConcrete{
		Frame:       frame,
		Title:       v.TitleStr.Get(ctx),
		Description: v.DescriptionStr.Get(ctx),
		Icon:        v.IconObj,
		Services:    services,
		Links:       v.LinksArr.Get(ctx),
		Summary:     !v.HideSummary,
		CheckedAt:   now(),
	}, nil
}

// Tracker //

// Block is one cell of a tracker: a day, an hour, a deploy.
type Block struct {
	Tone Tone
	// Tip is shown on hover ("Nov 3: 99.2%, 12 min down").
	Tip string
}

// NewBlock returns a block.
func NewBlock(tone Tone, tip string) Block {
	return Block{Tone: tone, Tip: tip}
}

// Track is one row of a tracker.
type Track struct {
	Name   string
	Blocks []Block
	// Summary is shown at the right of the name; the share of success blocks
	// ("99.4% uptime") by default.
	Summary string
}

// NewTrack returns a track.
func NewTrack(name string, blocks ...Block) Track {
	return Track{Name: name, Blocks: blocks}
}

// WithSummary returns the track with its own summary.
func (tr Track) WithSummary(summary string) Track {
	tr.Summary = summary
	return tr
}

func (tr Track) summary(ctx context.Context) string {
	if tr.Summary != "" || len(tr.Blocks) == 0 {
		return tr.Summary
	}
	good := 0
	for _, b := range tr.Blocks {
		if b.Tone == ToneSuccess {
			good++
		}
	}
	share := float64(good) / float64(len(tr.Blocks))
	decimals := 1
	if share < 1 && share > 0.99 {
		decimals = 2
	}
	return t(ctx, "tracker.uptime", FormatPercent(math.Floor(share*10000)/10000, decimals))
}

// Tracker shows one or more rows of coloured blocks, oldest at the left: 90
// days of uptime per service, the last 30 deploys, nightly backups.
type Tracker struct {
	Base[*Tracker, *TrackerConcrete]
	TitleStr       tools.Resolvable[Ctx, string]
	DescriptionStr tools.Resolvable[Ctx, string]
	IconObj        *icon.Icon
	TracksArr      tools.Resolvable[Ctx, []Track]
	StartStr       string
	EndStr         string
}

// TrackerConcrete is a resolved Tracker, the payload of ViewTracker.
type TrackerConcrete struct {
	Frame
	Title       string
	Description string
	Icon        *icon.Icon
	Tracks      []Track
	Start       string
	End         string
}

func (c *TrackerConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(ViewTracker, c)
}

var trackerKind = newKind(ResolverTracker, ViewTracker, resolveTracker, trackerView)

// NewTracker builds a tracker at slug.
func NewTracker(slug string) *Tracker {
	c := &Tracker{}
	c.Base = newBase(c, trackerKind, slug)
	return c
}

// Title sets the card's title.
func (c *Tracker) Title(title string) *Tracker {
	tools.SetFieldValue(&c.TitleStr, title)
	return c
}

// Description sets the line under the title.
func (c *Tracker) Description(description string) *Tracker {
	tools.SetFieldValue(&c.DescriptionStr, description)
	return c
}

// Icon sets the icon beside the title.
func (c *Tracker) Icon(i *icon.Icon) *Tracker {
	c.IconObj = i
	return c
}

// Tracks sets the rows.
func (c *Tracker) Tracks(tracks ...Track) *Tracker {
	tools.SetFieldValue(&c.TracksArr, tracks)
	return c
}

// TracksFn is a callback wrapper for Tracks.
func (c *Tracker) TracksFn(fn func(ctx Ctx) []Track) *Tracker {
	tools.SetFieldValue(&c.TracksArr, fn)
	return c
}

// Range labels the two ends of the rows ("90 days ago", "Today").
func (c *Tracker) Range(start, end string) *Tracker {
	c.StartStr, c.EndStr = start, end
	return c
}

func resolveTracker(ctx Ctx, v *Tracker) (*TrackerConcrete, error) {
	frame, err := v.resolveFrame(ctx)
	if err != nil {
		return nil, err
	}
	return &TrackerConcrete{
		Frame:       frame,
		Title:       v.TitleStr.Get(ctx),
		Description: v.DescriptionStr.Get(ctx),
		Icon:        v.IconObj,
		Tracks:      v.TracksArr.Get(ctx),
		Start:       v.StartStr,
		End:         v.EndStr,
	}, nil
}

// Heatmap //

// DayValue is one day's count for a heatmap.
type DayValue struct {
	Date  time.Time
	Value float64
}

// HeatCell is one resolved day of a heatmap.
type HeatCell struct {
	Date  time.Time
	Value float64
	// Level is 0 (nothing) to 4 (busiest).
	Level int
	// Future marks days after the last one shown in the final week.
	Future bool
}

// Heatmap is a calendar of days shaded by how busy each was, a week per
// column: commits, sign-ins, orders, incidents.
type Heatmap struct {
	Base[*Heatmap, *HeatmapConcrete]
	TitleStr       tools.Resolvable[Ctx, string]
	DescriptionStr tools.Resolvable[Ctx, string]
	IconObj        *icon.Icon
	DaysArr        tools.Resolvable[Ctx, []DayValue]
	WeeksInt       int
	UnitStr        string
	ToneVal        Tone
}

// HeatmapConcrete is a resolved Heatmap, the payload of ViewHeatmap.
type HeatmapConcrete struct {
	Frame
	Title       string
	Description string
	Icon        *icon.Icon
	// Weeks holds seven cells each, Monday first, oldest week first.
	Weeks [][]HeatCell
	Total float64
	Unit  string
	Tone  Tone
}

func (c *HeatmapConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(ViewHeatmap, c)
}

// monthLabel is the month name to show over week i: on the first week that
// starts in a new month.
func (c *HeatmapConcrete) monthLabel(ctx context.Context, i int) string {
	if len(c.Weeks[i]) == 0 {
		return ""
	}
	first := c.Weeks[i][0].Date
	if i == 0 {
		if first.Day() > 21 {
			return ""
		}
		return monthName(ctx, first.Month())
	}
	previous := c.Weeks[i-1][0].Date
	if first.Month() != previous.Month() {
		return monthName(ctx, first.Month())
	}
	return ""
}

func (c *HeatmapConcrete) tip(ctx context.Context, cell HeatCell) string {
	text := formatDate(ctx, cell.Date) + ": " + FormatNumber(cell.Value, 1)
	if c.Unit != "" {
		text += " " + c.Unit
	}
	return text
}

var heatmapKind = newKind(ResolverHeatmap, ViewHeatmap, resolveHeatmap, heatmapView)

// NewHeatmap builds a heatmap at slug, of the last 26 weeks by default.
func NewHeatmap(slug string) *Heatmap {
	c := &Heatmap{WeeksInt: 26, ToneVal: ToneSuccess}
	c.Base = newBase(c, heatmapKind, slug)
	return c
}

// Title sets the card's title.
func (c *Heatmap) Title(title string) *Heatmap {
	tools.SetFieldValue(&c.TitleStr, title)
	return c
}

// Description sets the line under the title.
func (c *Heatmap) Description(description string) *Heatmap {
	tools.SetFieldValue(&c.DescriptionStr, description)
	return c
}

// Icon sets the icon beside the title.
func (c *Heatmap) Icon(i *icon.Icon) *Heatmap {
	c.IconObj = i
	return c
}

// Days sets each day's count. Days missing from the list count as zero.
func (c *Heatmap) Days(days ...DayValue) *Heatmap {
	tools.SetFieldValue(&c.DaysArr, days)
	return c
}

// DaysFn is a callback wrapper for Days.
func (c *Heatmap) DaysFn(fn func(ctx Ctx) []DayValue) *Heatmap {
	tools.SetFieldValue(&c.DaysArr, fn)
	return c
}

// Weeks sets how many weeks to show, ending with this one.
func (c *Heatmap) Weeks(n int) *Heatmap {
	if n > 0 {
		c.WeeksInt = n
	}
	return c
}

// Unit names what is counted ("deploys"), for the summary and the tips.
func (c *Heatmap) Unit(unit string) *Heatmap {
	c.UnitStr = unit
	return c
}

// Tone sets the shading colour (success by default).
func (c *Heatmap) Tone(tone Tone) *Heatmap {
	c.ToneVal = tone
	return c
}

func resolveHeatmap(ctx Ctx, v *Heatmap) (*HeatmapConcrete, error) {
	frame, err := v.resolveFrame(ctx)
	if err != nil {
		return nil, err
	}
	today := now()
	weeks, total := heatWeeks(v.DaysArr.Get(ctx), v.WeeksInt, today)
	return &HeatmapConcrete{
		Frame:       frame,
		Title:       v.TitleStr.Get(ctx),
		Description: v.DescriptionStr.Get(ctx),
		Icon:        v.IconObj,
		Weeks:       weeks,
		Total:       total,
		Unit:        v.UnitStr,
		Tone:        v.ToneVal,
	}, nil
}

// heatWeeks lays days out in weeks columns, Monday first, ending with the week
// of today, and shades each against the busiest day shown.
func heatWeeks(days []DayValue, weeks int, today time.Time) ([][]HeatCell, float64) {
	byDate := make(map[string]float64, len(days))
	for _, d := range days {
		byDate[d.Date.Format(time.DateOnly)] += d.Value
	}
	day := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())
	weekday := (int(day.Weekday()) + 6) % 7 // Monday is 0
	start := day.AddDate(0, 0, -weekday-7*(weeks-1))

	grid := make([][]HeatCell, weeks)
	busiest, total := 0.0, 0.0
	for w := range grid {
		grid[w] = make([]HeatCell, 7)
		for d := range 7 {
			date := start.AddDate(0, 0, w*7+d)
			cell := HeatCell{Date: date, Future: date.After(day)}
			if !cell.Future {
				cell.Value = byDate[date.Format(time.DateOnly)]
				busiest = math.Max(busiest, cell.Value)
				total += cell.Value
			}
			grid[w][d] = cell
		}
	}
	for w := range grid {
		for d := range grid[w] {
			grid[w][d].Level = heatLevel(grid[w][d].Value, busiest)
		}
	}
	return grid, total
}

func heatLevel(value, busiest float64) int {
	if value <= 0 || busiest <= 0 {
		return 0
	}
	return int(math.Min(4, math.Ceil(value/busiest*4)))
}

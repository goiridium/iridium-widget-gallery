package gallery

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/iridium"
	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
	corepanel "github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/core/widget"
	"github.com/iridiumgo/iridium/network/middleware"
)

// Logic //

func TestLicenceStatusAt(t *testing.T) {
	ref := time.Date(2026, 11, 5, 12, 0, 0, 0, time.UTC)
	month := 30 * 24 * time.Hour
	cases := []struct {
		name    string
		licence Licence
		want    LicenceStatus
	}{
		{"nothing installed", Licence{}, LicenceMissing},
		{"no end date", Licence{Serial: "S"}, LicenceActive},
		{"far from its end", Licence{Serial: "S", Expires: ref.AddDate(0, 6, 0)}, LicenceActive},
		{"within the warning", Licence{Serial: "S", Expires: ref.AddDate(0, 0, 10)}, LicenceExpiring},
		{"past its end", Licence{Serial: "S", Expires: ref.AddDate(0, 0, -1)}, LicenceExpired},
		{"ends right now", Licence{Serial: "S", Expires: ref}, LicenceExpired},
		{"a trial near its end stays a trial", Licence{Serial: "S", Status: LicenceTrial, Expires: ref.AddDate(0, 0, 3)}, LicenceTrial},
		{"an expired trial", Licence{Serial: "S", Status: LicenceTrial, Expires: ref.AddDate(0, 0, -3)}, LicenceExpired},
		{"revoked wins over the date", Licence{Serial: "S", Status: LicenceRevoked, Expires: ref.AddDate(1, 0, 0)}, LicenceRevoked},
	}
	for _, c := range cases {
		if got := c.licence.StatusAt(ref, month); got != c.want {
			t.Errorf("%s: StatusAt = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestMaskKeepsSeparatorsAndTheLastFour(t *testing.T) {
	cases := map[string]string{
		"AB12-CD34-EF56": "••••-••••-EF56",
		"sk_live_9F3A":   "••_••••_9F3A",
		"abc":            "abc",
		"":               "",
	}
	for in, want := range cases {
		if got := mask(in); got != want {
			t.Errorf("mask(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFormatNumber(t *testing.T) {
	cases := []struct {
		v        float64
		decimals int
		want     string
	}{
		{12840, 0, "12,840"},
		{1234567.891, 2, "1,234,567.89"},
		{3.50, 2, "3.5"},
		{-4200, 0, "-4,200"},
		{999, 0, "999"},
		{0, 1, "0"},
	}
	for _, c := range cases {
		if got := FormatNumber(c.v, c.decimals); got != c.want {
			t.Errorf("FormatNumber(%v, %d) = %q, want %q", c.v, c.decimals, got, c.want)
		}
	}
	for v, want := range map[float64]string{1240: "1.2k", 41230: "41k", 3400000: "3.4M", 12: "12"} {
		if got := FormatCompact(v); got != want {
			t.Errorf("FormatCompact(%v) = %q, want %q", v, got, want)
		}
	}
}

func TestHeatWeeksEndsThisWeekMondayFirst(t *testing.T) {
	// A Thursday.
	today := time.Date(2026, 11, 5, 15, 0, 0, 0, time.UTC)
	days := []DayValue{
		{Date: today, Value: 8},
		{Date: today.AddDate(0, 0, -1), Value: 2},
		{Date: today.AddDate(0, 0, -400), Value: 50}, // outside the grid
	}
	weeks, total := heatWeeks(days, 4, today)
	if len(weeks) != 4 {
		t.Fatalf("got %d weeks, want 4", len(weeks))
	}
	if total != 10 {
		t.Errorf("total = %v, want 10 (days outside the grid do not count)", total)
	}
	last := weeks[3]
	if last[0].Date.Weekday() != time.Monday {
		t.Errorf("a week starts on %s, want Monday", last[0].Date.Weekday())
	}
	if !last[3].Date.Equal(time.Date(2026, 11, 5, 0, 0, 0, 0, time.UTC)) || last[3].Future {
		t.Errorf("today is not the fourth cell of the last week: %+v", last[3])
	}
	if !last[4].Future || !last[6].Future {
		t.Error("Friday to Sunday of this week should be in the future")
	}
	if last[3].Level != 4 || last[2].Level != 1 || weeks[0][0].Level != 0 {
		t.Errorf("levels = %d, %d, %d; want 4 for the busiest day, 1 for a quarter of it, 0 for none",
			last[3].Level, last[2].Level, weeks[0][0].Level)
	}
}

func TestStatusBoardOverall(t *testing.T) {
	board := func(statuses ...ServiceStatus) (Tone, string) {
		c := &StatusBoardConcrete{}
		for _, s := range statuses {
			c.Services = append(c.Services, NewService("s", s))
		}
		return c.Overall()
	}
	cases := []struct {
		statuses []ServiceStatus
		tone     Tone
		key      string
	}{
		{[]ServiceStatus{StatusOperational, StatusOperational}, ToneSuccess, "status.all_operational"},
		{[]ServiceStatus{StatusOperational, StatusMaintenance}, ToneInfo, "status.under_maintenance"},
		{[]ServiceStatus{StatusOperational, StatusDegraded, StatusMaintenance}, ToneWarning, "status.partial_outage"},
		{[]ServiceStatus{StatusOperational, StatusOperational, StatusDown}, ToneDanger, "status.partial_outage"},
		{[]ServiceStatus{StatusDown, StatusOperational}, ToneDanger, "status.major_outage"},
	}
	for _, c := range cases {
		tone, key := board(c.statuses...)
		if tone != c.tone || key != c.key {
			t.Errorf("%v: got %s %s, want %s %s", c.statuses, tone, key, c.tone, c.key)
		}
	}
}

func TestThresholds(t *testing.T) {
	th := DefaultThresholds
	if th.Tone(0.5) != ToneSuccess || th.Tone(0.8) != ToneWarning || th.Tone(0.95) != ToneDanger {
		t.Error("default thresholds should turn amber at 75% and red at 90%")
	}
	low := Thresholds{Warn: 0.75, Danger: 0.9, Invert: true}
	if low.Tone(0.05) != ToneDanger || low.Tone(0.9) != ToneSuccess {
		t.Error("inverted thresholds should alarm on low values")
	}
}

func TestDomID(t *testing.T) {
	if got := domID("/overview/{id}/Licence card"); got != "irwg-overview-id-licence-card" {
		t.Errorf("domID = %q", got)
	}
}

func TestMessagesFallBackToEnglish(tt *testing.T) {
	RegisterMessages("fr", map[string]string{"heatmap.less": "Moins"})
	fr := context.WithValue(context.Background(), ctxkeys.Locale, "fr")
	if got := t(fr, "heatmap.less"); got != "Moins" {
		tt.Errorf("French message = %q", got)
	}
	if got := t(fr, "heatmap.more"); got != "More" {
		tt.Errorf("a key French lacks = %q, want the English", got)
	}

	// A locale sets its own date order.
	RegisterMessages("fr", map[string]string{"date.format": "%[2]d %[1]s %[3]d", "month.11": "nov."})
	day := time.Date(2026, 11, 5, 0, 0, 0, 0, time.UTC)
	if got := formatDate(fr, day); got != "5 nov. 2026" {
		tt.Errorf("French date = %q", got)
	}
	if got := formatDate(context.Background(), day); got != "Nov 5, 2026" {
		tt.Errorf("English date = %q", got)
	}
}

// Rendering on a panel //

type testUser struct{}

func (testUser) GetID() uint                                { return 1 }
func (testUser) GetIdentifier() string                      { return "test" }
func (testUser) GetPasswordHash() string                    { return "" }
func (testUser) GetByID(uint) (user.IUser, error)           { return testUser{}, nil }
func (testUser) GetByIdentifier(string) (user.IUser, error) { return testUser{}, nil }

// servePage mounts widgets on a custom page at /admin/page and returns the mux.
func servePage(t *testing.T, widgets ...widget.IWidgetResolvable) *http.ServeMux {
	t.Helper()
	return servePageWithColumns(t, nil, widgets...)
}

func fetch(t *testing.T, mux http.Handler, path string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("HX-Request", "true")
	mux.ServeHTTP(rec, req)
	body, _ := io.ReadAll(rec.Body)
	return rec.Code, string(body)
}

func TestEveryWidgetRendersOnAPage(t *testing.T) {
	mux := servePage(t,
		NewInfoCard("info").Title("Server").Rows(TextRow("Version", "4.12"), SecretRow("Key", "ABCD-1234")),
		NewLicenceCard("licence").Licence(Licence{Serial: "LIC-1", Features: []Feature{NewFeature("SSO", false), NewFeature("Audit log", true)}}),
		NewProfileCard("profile").Profile(Profile{Name: "Dana Whitfield"}),
		NewMetrics("metrics").Metrics(NewMetric("Revenue", "$1").WithChange(0.1, "last week").WithTrend(1, 2, 3)),
		NewMeters("meters").Meters(NewMeter("Storage", 90, 100)),
		NewGauges("gauges").Gauges(NewGauge("CPU", 40, 100)),
		NewCategoryBar("category").Segments(NewSegment("Video", 3), NewSegment("Free", 1).WithTone(ToneNeutral)),
		NewBarList("bars").Items(NewBarItem("/a", 1), NewBarItem("/b", 5)),
		NewStatusBoard("status").Services(NewService("API", StatusDown)),
		NewTracker("tracker").Tracks(NewTrack("API", NewBlock(ToneSuccess, "ok"), NewBlock(ToneDanger, "down"))),
		NewHeatmap("heatmap").Weeks(4),
		NewTimeline("timeline").Events(NewEvent("Deployed", time.Now().Add(-5*time.Minute)).By("Priya Raman")),
		NewChecklist("checklist").Tasks(NewTask("One", true), NewTask("Two", false)),
		NewStepper("stepper").Steps(StepsAt(1, "Placed", "Packed", "Shipped")...),
		NewCallout("callout").Title("Heads up"),
		NewFeatureGate("gate", "SSO"),
		NewQuickLinks("links").Shortcuts(NewShortcut("Customers", "/admin/customers")),
		NewEmptyState("empty").Title("No invoices yet"),
	)
	code, body := fetch(t, mux, "/admin/page")
	if code != http.StatusOK {
		t.Fatalf("GET /admin/page = %d", code)
	}
	for _, want := range []string{
		`data-irwg="info-card"`, `data-irwg="licence-card"`, `data-irwg="profile-card"`, `data-irwg="metrics"`,
		`data-irwg="meters"`, `data-irwg="gauges"`, `data-irwg="category-bar"`, `data-irwg="bar-list"`,
		`data-irwg="status-board"`, `data-irwg="tracker"`, `data-irwg="heatmap"`, `data-irwg="timeline"`,
		`data-irwg="checklist"`, `data-irwg="stepper"`, `data-irwg="callout"`, `data-irwg="quick-links"`,
		`data-irwg="empty-state"`,
		"1 of 2 features active",             // licence features
		"SSO is not licensed on this server", // feature gate
		"Major outage",                       // status summary
		"5m ago",                             // relative time
		"1 of 2 complete",                    // checklist
		"50% uptime",                         // tracker summary
		`data-masked="••••-1234"`,            // secret row
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page is missing %q", want)
		}
	}
	// Only the legend's swatch has the top level: a heatmap with no days has no busiest day.
	if n := strings.Count(body, `data-level="4"`); n != 1 {
		t.Errorf("found %d cells at the top level, want only the legend's", n)
	}

	// A full page load (not htmx) links the gallery's assets in the head.
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/page", nil))
	for _, asset := range []string{"/static/registered/iridium-widget-gallery/gallery.css", "/static/registered/iridium-widget-gallery/gallery.js"} {
		if !strings.Contains(rec.Body.String(), asset) {
			t.Errorf("the page does not load %s", asset)
		}
	}
}

func TestPollingWidgetReloadsFromItsRoute(t *testing.T) {
	calls := 0
	board := NewStatusBoard("health").
		ServicesFn(func(Ctx) []Service { calls++; return []Service{NewService("API", StatusOperational)} }).
		Poll(5 * time.Second)
	mux := servePage(t, board)

	_, page := fetch(t, mux, "/admin/page")
	for _, want := range []string{`hx-get="/admin/page/health/widget"`, `hx-trigger="every 5s"`, `hx-swap="outerMorph"`, "data-irwg-poll"} {
		if !strings.Contains(page, want) {
			t.Errorf("polling widget is missing %s", want)
		}
	}
	code, fragment := fetch(t, mux, "/admin/page/health/widget")
	if code != http.StatusOK {
		t.Fatalf("poll route = %d", code)
	}
	if !strings.HasPrefix(fragment, `<div id="irwg-page-health"`) || strings.Contains(fragment, "<html") {
		t.Errorf("poll route should answer with the widget alone, got %.120q", fragment)
	}
	if calls != 2 {
		t.Errorf("ServicesFn ran %d times, want once per render (2)", calls)
	}
}

func TestHiddenWidgetIsLeftOutAndRefusesItsRoute(t *testing.T) {
	secret := NewInfoCard("secret").Title("Secret card").Rows(TextRow("Key", "hidden-value")).
		HiddenFn(func(Ctx) bool { return true }).
		Poll(time.Second)
	mux := servePage(t, secret)
	_, page := fetch(t, mux, "/admin/page")
	if strings.Contains(page, "hidden-value") || strings.Contains(page, "Secret card") {
		t.Error("a hidden widget rendered on the page")
	}
	if code, body := fetch(t, mux, "/admin/page/secret/widget"); code != http.StatusForbidden || strings.Contains(body, "hidden-value") {
		t.Errorf("a hidden widget's poll route answered %d", code)
	}
}

func TestOverrideViewReplacesAWidgetsView(t *testing.T) {
	bootstrap.OverrideView(ViewEmptyState, func(c *EmptyStateConcrete) (templ.Component, error) {
		return templ.Raw(`<p class="mine">` + templ.EscapeString(c.Title) + `</p>`), nil
	})
	defer bootstrap.OverrideView(ViewEmptyState, func(c *EmptyStateConcrete) (templ.Component, error) {
		return emptyStateView(c), nil
	})
	mux := servePage(t, NewEmptyState("empty").Title("Nothing <here>"))
	_, page := fetch(t, mux, "/admin/page")
	if !strings.Contains(page, `<p class="mine">Nothing &lt;here&gt;</p>`) {
		t.Error("the app's view did not replace the empty state's")
	}
}

func TestSpanReachesThePageGrid(t *testing.T) {
	cfgSpan := map[string]int{"xs": 1, "lg": 2}
	mux := servePageWithColumns(t, map[string]int{"xs": 1, "lg": 3}, NewCallout("wide").Title("Wide").Span(cfgSpan))
	_, page := fetch(t, mux, "/admin/page")
	if !strings.Contains(page, "lg:col-span-2") {
		t.Error("the widget's span did not reach the page grid")
	}
}

// servePageWithColumns mounts widgets on a custom page at /admin/page, in a
// widget grid of columns when given, with the middleware a real panel has.
func servePageWithColumns(t *testing.T, columns map[string]int, widgets ...widget.IWidgetResolvable) *http.ServeMux {
	t.Helper()
	cfg := config.NewIridiumConfig()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 64))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32))
	cfg.AppEnv = "test"
	mux := http.NewServeMux()
	page := pagepanel.NewCustomPanelPage("Page", "page").HeaderWidgets(widgets...)
	if columns != nil {
		page.HeaderColumns(columns)
	}
	admin := corepanel.NewPanel(mux).ID("admin").Path("admin").PanelItems(page).
		Middleware(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxkeys.User, user.IUser(testUser{}))))
			})
		}).
		PanelMiddleware(middleware.Spa, middleware.ErrorPages)
	iridium.NewIridiumApp(cfg).RegisterPanels(admin).Initialize(mux)
	return mux
}

// Actions //

func post(t *testing.T, mux http.Handler, path, item string) *httptest.ResponseRecorder {
	t.Helper()
	body := ""
	if item != "" {
		body = ItemParam + "=" + item
	}
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("HX-Request", "true")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestCardActionRunsThenRendersTheWidgetAgain(t *testing.T) {
	count := 0
	card := NewInfoCard("card").
		RowsFn(func(Ctx) []Row { return []Row{TextRow("Count", strconv.Itoa(count))} }).
		Actions(NewAction("bump").Label("Bump").Callback(func(*ActionCtx) error { count++; return nil }))
	mux := servePage(t, card)

	_, page := fetch(t, mux, "/admin/page")
	for _, want := range []string{`hx-post="/admin/page/card/actions/bump"`, `hx-target="#irwg-page-card"`, `hx-swap="outerMorph"`, ">Bump"} {
		if !strings.Contains(page, want) {
			t.Errorf("the action's button is missing %s", want)
		}
	}
	rec := post(t, mux, "/admin/page/card/actions/bump", "")
	if rec.Code != http.StatusOK || count != 1 {
		t.Fatalf("POST = %d, callback ran %d times", rec.Code, count)
	}
	if body := rec.Body.String(); !strings.HasPrefix(body, `<div id="irwg-page-card"`) || !strings.Contains(body, ">1<") {
		t.Errorf("the response should be the widget with the new count, got %.160q", body)
	}
}

func TestItemActionGetsItsItemAndRefusesOthers(t *testing.T) {
	var got []string
	board := NewStatusBoard("board").
		Services(NewService("API", StatusOperational), NewService("Database", StatusOperational)).
		ItemActions(NewAction("restart").
			HiddenFn(func(ctx *ActionCtx) bool { return ctx.Item() == "Database" }).
			Callback(func(ctx *ActionCtx) error { got = append(got, ctx.Item()); return nil }))
	mux := servePage(t, board)

	_, page := fetch(t, mux, "/admin/page")
	if !strings.Contains(page, `hx-vals="{&#34;irwg_item&#34;:&#34;API&#34;}"`) {
		t.Error("the API service's button does not post its key")
	}
	if strings.Contains(page, `&#34;irwg_item&#34;:&#34;Database&#34;`) {
		t.Error("a button hidden for the Database service rendered")
	}
	if rec := post(t, mux, "/admin/page/board/items/restart", "API"); rec.Code != http.StatusOK {
		t.Errorf("restarting API = %d", rec.Code)
	}
	for _, item := range []string{"Database", "Payroll", ""} {
		if rec := post(t, mux, "/admin/page/board/items/restart", item); rec.Code != http.StatusForbidden {
			t.Errorf("restarting %q = %d, want 403 (hidden for it, not shown, or missing)", item, rec.Code)
		}
	}
	if len(got) != 1 || got[0] != "API" {
		t.Errorf("the callback ran for %v, want only API", got)
	}
}

func TestActionChecksRefuseTheRoute(t *testing.T) {
	ran := false
	run := func(*ActionCtx) error { ran = true; return nil }
	mux := servePage(t, NewCallout("notice").Title("Notice").Actions(
		NewAction("refused").Can(func(*ActionCtx) bool { return false }).Callback(run),
		NewAction("disabled").Disabled().Callback(run),
		NewAction("hidden").Hidden().Callback(run),
	))
	_, page := fetch(t, mux, "/admin/page")
	if strings.Contains(page, "/actions/refused") || strings.Contains(page, "/actions/hidden") {
		t.Error("a button the user may not use rendered")
	}
	for _, name := range []string{"refused", "disabled", "hidden"} {
		if rec := post(t, mux, "/admin/page/notice/actions/"+name, ""); rec.Code != http.StatusForbidden {
			t.Errorf("%s action = %d, want 403", name, rec.Code)
		}
	}
	if ran {
		t.Error("a refused action ran its callback")
	}
}

func TestHiddenWidgetRefusesItsActions(t *testing.T) {
	ran := false
	mux := servePage(t, NewCallout("secret").Title("Secret").HiddenFn(func(Ctx) bool { return true }).
		Actions(NewAction("go").Callback(func(*ActionCtx) error { ran = true; return nil })))
	if rec := post(t, mux, "/admin/page/secret/actions/go", ""); rec.Code != http.StatusForbidden || ran {
		t.Errorf("a hidden widget's action answered %d (ran: %v)", rec.Code, ran)
	}
}

func TestActionResponses(t *testing.T) {
	other := NewEmptyState("other").Title("Other")
	hide := false
	card := NewCallout("card").Title("Card").HiddenFn(func(Ctx) bool { return hide }).Actions(
		NewAction("redirect").Callback(func(ctx *ActionCtx) error { ctx.HXRedirect("/elsewhere"); return nil }),
		NewAction("keep").Callback(func(ctx *ActionCtx) error { ctx.KeepWidget(); return nil }),
		NewAction("refresh").Callback(func(ctx *ActionCtx) error { ctx.Refresh(other); return nil }),
		NewAction("dismiss").Callback(func(*ActionCtx) error { hide = true; return nil }),
		NewAction("fail").Callback(func(*ActionCtx) error { return errors.New("database password is hunter2") }),
	)
	mux := servePage(t, card, other)

	rec := post(t, mux, "/admin/page/card/actions/redirect", "")
	if rec.Header().Get("HX-Location") == "" || rec.Header().Get("HX-Reswap") != "none" || rec.Body.Len() != 0 {
		t.Errorf("a redirect should navigate without swapping the widget: %v %q", rec.Header(), rec.Body.String())
	}
	rec = post(t, mux, "/admin/page/card/actions/keep", "")
	if rec.Header().Get("HX-Reswap") != "none" || rec.Body.Len() != 0 {
		t.Errorf("KeepWidget should leave the widget alone: %v", rec.Header())
	}
	rec = post(t, mux, "/admin/page/card/actions/refresh", "")
	if trigger := rec.Header().Get("HX-Trigger"); !strings.Contains(trigger, "irwg:refresh") || !strings.Contains(trigger, "irwg-page-other") {
		t.Errorf("Refresh should name the other widget, HX-Trigger = %q", trigger)
	}
	rec = post(t, mux, "/admin/page/card/actions/fail", "")
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "hunter2") {
		t.Errorf("a failed callback answered %d %q; its error must not reach the user", rec.Code, rec.Body.String())
	}
	rec = post(t, mux, "/admin/page/card/actions/dismiss", "")
	if rec.Code != http.StatusOK || rec.Header().Get("HX-Reswap") != "delete" {
		t.Errorf("a callback that hides its widget should remove it: %d %v", rec.Code, rec.Header())
	}
}

func TestEveryWidgetRendersAgainFromItsRoute(t *testing.T) {
	mux := servePage(t, NewEmptyState("plain").Title("Plain"))
	_, page := fetch(t, mux, "/admin/page")
	if !strings.Contains(page, `data-irwg-src="/admin/page/plain/widget"`) {
		t.Error("a widget without Poll has no source to render again from")
	}
	if code, body := fetch(t, mux, "/admin/page/plain/widget"); code != http.StatusOK || !strings.Contains(body, "Plain") {
		t.Errorf("the widget's route answered %d", code)
	}
}

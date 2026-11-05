// Package main runs a showcase panel for the Iridium Widget Gallery.
//
//	go run ./demo            # http://localhost:8917/gallery/overview
package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	mathrand "math/rand/v2"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	iridiumconfig "github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/iridium"
	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
	corepanel "github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"

	gallery "github.com/goiridium/iridium-widget-gallery"
)

func main() {
	addr := envOr("ADDR", "localhost:8917")
	mux := newMux()
	fmt.Printf("Iridium Widget Gallery demo: http://%s/gallery/overview\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

// newMux builds the demo app.
func newMux() *http.ServeMux {
	go live.run()

	mux := http.NewServeMux()
	config := iridiumconfig.NewIridiumConfig()
	config.AppName = "Widget Gallery"
	config.AppKey = randomKey(64)
	config.AppEncryptionKey = randomKey(32)
	config.AppEnv = "development"
	// Browsers keep cookies per host, not per port: without a prefix of its
	// own, any other Iridium app opened on localhost replaces this one's
	// session and CSRF cookies, and its actions answer 403.
	config.CookiePrefix = "irwg-demo-"

	panel := corepanel.NewPanel(mux).
		ID("gallery").
		Path("gallery").
		PanelItems(overviewPage(), licensingPage(), monitoringPage(), workflowsPage()).
		Middleware(demoAuthentication, middleware.RecoveryMiddleware, middleware.SecurityHeaders, middleware.CSRFMiddleware).
		PanelMiddleware(middleware.Compression, middleware.Spa, middleware.ErrorPages)

	iridium.NewIridiumApp(config).RegisterPanels(panel).Initialize(mux)
	mux.Handle("GET /{$}", http.RedirectHandler("/gallery/overview", http.StatusFound))
	return mux
}

var (
	full  = map[string]int{}
	third = map[string]int{"xs": 1, "md": 1, "xl": 1}
	two   = map[string]int{"xs": 1, "md": 2, "xl": 2}
	grid3 = map[string]int{"xs": 1, "md": 2, "xl": 3}
	grid2 = map[string]int{"xs": 1, "lg": 2}
)

// Overview //

func overviewPage() *pagepanel.CustomPanelPage {
	// The timeline is built first so the order action can refresh it.
	activity := gallery.NewTimeline("activity").
		Title("Recent activity").
		Icon(icons.Activity).
		EventsFn(func(gallery.Ctx) []gallery.Event { return demo.timeline() }).
		Limit(6).
		ItemActions(
			gallery.NewAction("dismiss").Icon(icons.X).Tooltip("Dismiss").Ghost().IconOnly().
				Callback(func(ctx *gallery.ActionCtx) error {
					demo.dismissEvent(ctx.Item())
					return nil // the timeline renders again without it
				}),
		).
		Links(gallery.NewLink("View all activity", "#activity")).
		Span(third)

	return pagepanel.NewCustomPanelPage("Overview", "overview").
		Title("Operations overview").
		Description("KPI tiles, a live status board, an activity feed and plan usage. The buttons run server callbacks.").
		NavigationIcon(icons.LayoutDashboard).
		NavigationGroup("Dashboards").
		ContentSize(enum.PageSize7Xl).
		HeaderColumns(grid3).
		HeaderWidgets(
			gallery.NewCallout("maintenance").
				Title("Scheduled maintenance on Saturday, 02:00 to 04:00 UTC").
				Body("The API stays up; dashboards may be slow while the database is upgraded.").
				Links(gallery.NewLink("Details", "#maintenance")).
				Span(full),

			gallery.NewMetrics("kpis").
				Label("This month").
				MetricsFn(func(gallery.Ctx) []gallery.Metric { return kpis(demo.orderCount()) }).
				Actions(
					gallery.NewAction("simulate-order").Label("Simulate an order").Icon(icons.Plus).
						Callback(func(ctx *gallery.ActionCtx) error {
							orders := demo.addOrder()
							ctx.Refresh(activity) // the new order shows in the timeline too
							toast(ctx, "Order placed", "Orders is now "+gallery.FormatNumber(float64(orders), 0)+".", gallery.ToneSuccess)
							return nil
						}),
				).
				Span(full),

			gallery.NewStatusBoard("services").
				Title("Services").
				Description("Refreshes every 5 seconds.").
				Icon(icons.Server).
				ServicesFn(func(gallery.Ctx) []gallery.Service { return live.services() }).
				ItemActions(
					gallery.NewAction("restart").Icon(icons.RotateCw).Tooltip("Restart").Ghost().IconOnly().
						Confirm("Restart this service?", "Requests to it fail for a few seconds while it restarts.").
						HiddenFn(func(ctx *gallery.ActionCtx) bool {
							return ctx.Item() == "Database" || demo.isRestarting(ctx.Item())
						}).
						Callback(func(ctx *gallery.ActionCtx) error {
							demo.restart(ctx.Item())
							toast(ctx, ctx.Item()+" is restarting", "It is back in about 8 seconds.", gallery.ToneInfo)
							return nil
						}),
				).
				Links(gallery.NewLink("Status page", "#status").WithIcon(icons.ArrowUpRight)).
				Poll(5*time.Second).
				Span(third),

			activity,

			gallery.NewMeters("usage").
				Title("Plan usage").
				Description("Business plan · resets Dec 1").
				Icon(icons.Gauge).
				Meters(
					gallery.NewMeter("Storage", 72.4, 100).WithUnit("GB").WithCaption("Video uploads grew 8% this week"),
					gallery.NewMeter("API requests", 812000, 1000000).WithCaption("Resets in 26 days"),
					gallery.NewMeter("Team seats", 23, 25).WithCaption("2 seats left"),
					gallery.NewMeter("Build minutes", 1180, 3000),
				).
				Actions(
					gallery.NewAction("upgrade").Label("Upgrade plan").Primary().
						Callback(func(ctx *gallery.ActionCtx) error {
							toast(ctx, "Choose a plan", "Plans and licences are on the Licensing page.", gallery.ToneInfo)
							ctx.HXRedirect("/licensing")
							return nil
						}),
				).
				Span(third),

			gallery.NewQuickLinks("shortcuts").
				Label("Shortcuts").
				Shortcuts(
					gallery.NewShortcut("Customers", "#customers").WithIcon(icons.Users, gallery.TonePrimary).
						WithDescription("Accounts, contacts and notes"),
					gallery.NewShortcut("Invoices", "#invoices").WithIcon(icons.Receipt, gallery.ToneSuccess).
						WithDescription("Billing and payments").WithBadge(gallery.NewBadge("3 overdue", gallery.ToneWarning)),
					gallery.NewShortcut("Reports", "#reports").WithIcon(icons.ChartBar, gallery.ToneInfo).
						WithDescription("Exports and scheduled reports"),
					gallery.NewShortcut("Settings", "#settings").WithIcon(icons.Settings).
						WithDescription("Team, security and integrations"),
				).
				Span(full),
		)
}

// Licensing //

func licensingPage() *pagepanel.CustomPanelPage {
	today := time.Now()
	return pagepanel.NewCustomPanelPage("Licensing", "licensing").
		Title("Licensing and system").
		Description("Licence cards, detail cards and the feature gate shown where a feature is not licensed.").
		NavigationIcon(icons.KeyRound).
		NavigationGroup("Admin").
		ContentSize(enum.PageSize7Xl).
		HeaderColumns(grid2).
		HeaderWidgets(
			gallery.NewLicenceCard("licence").
				Description("What this workspace's licence turns on.").
				Licence(gallery.Licence{
					Plan:       "Enterprise",
					LicensedTo: "Acme Inc.",
					Key:        "ACME-4KQ2-9XWM-7F3A",
					Serial:     "LIC-2026-00412",
					Issued:     today.AddDate(-1, -4, 0),
					Expires:    today.AddDate(0, 8, 3),
					Seats:      25,
					SeatsUsed:  18,
					Features: []gallery.Feature{
						gallery.NewFeature("Single sign-on", true),
						gallery.CountedFeature("Workspaces", 8),
						gallery.NewFeature("Audit log", true),
						gallery.NewFeature("Custom domains", true),
						gallery.NewFeature("Advanced reports", true),
						gallery.NewFeature("Data residency", false),
						gallery.NewFeature("Priority support", false),
					},
				}).
				Links(gallery.NewLink("Manage licence", "#licence").WithIcon(icons.Settings)).
				Actions(
					gallery.NewAction("check").Label("Check for updates").Icon(icons.RefreshCw).
						Callback(func(ctx *gallery.ActionCtx) error {
							toast(ctx, "Licence is up to date", "No newer licence was issued for LIC-2026-00412.", gallery.ToneSuccess)
							ctx.KeepWidget() // nothing changed, so the card stays as it is
							return nil
						}),
				),

			gallery.NewLicenceCard("staging-licence").
				Title("Staging licence").
				Description("A trial that runs out soon.").
				Licence(gallery.Licence{
					Status:     gallery.LicenceTrial,
					Plan:       "Trial",
					LicensedTo: "Acme Inc., staging",
					Serial:     "LIC-TRIAL-0093",
					Expires:    today.AddDate(0, 0, 9),
					Note:       "This trial ends in 9 days. Scheduled jobs stop running when it does.",
					Features: []gallery.Feature{
						gallery.NewFeature("Single sign-on", true),
						gallery.CountedFeature("Workspaces", 2),
						gallery.NewFeature("Audit log", false),
					},
				}).
				Links(gallery.NewLink("Request a licence", "#renew").AsPrimary()),

			gallery.NewFeatureGate("residency-gate", "Data residency").
				Links(gallery.NewLink("Contact sales", "#sales")).
				Span(full),

			gallery.NewInfoCard("server").
				Title("Server").
				Description("This app server and its standby.").
				Icon(icons.Server, gallery.TonePrimary).
				Status(gallery.NewBadge("Primary", gallery.ToneSuccess)).
				Rows(
					gallery.BadgeRow("Role", gallery.NewBadge("Active", gallery.ToneSuccess)),
					gallery.BadgeRow("Failover", gallery.NewBadge("Standby · in sync", gallery.ToneSuccess)),
					gallery.TextRow("Jobs", "1,204 of 5,000").WithHint("Queued for the next hour"),
					gallery.TextRow("Version", "4.12.0 (build 8812)"),
					gallery.CodeRow("Host", "app-01.acme.internal"),
				).
				ItemActions(
					gallery.NewAction("ping").Label("Ping").Ghost().
						VisibleFn(func(ctx *gallery.ActionCtx) bool { return ctx.Item() == "Host" }).
						Callback(func(ctx *gallery.ActionCtx) error {
							toast(ctx, "app-01 answered", "0.4 ms round trip from this server.", gallery.ToneSuccess)
							ctx.KeepWidget()
							return nil
						}),
				),

			gallery.NewInfoCard("alerts").
				Title("Alert delivery").
				Description("Alerts to the on-call team.").
				Icon(icons.Bell, gallery.ToneWarning).
				Status(gallery.NewBadge("Muted", gallery.ToneWarning)).
				Note("Alerts are muted until 14:00 for planned work. They queue and send when it ends.", gallery.ToneWarning).
				Rows(
					gallery.TextRow("Last delivered", "2 minutes ago"),
					gallery.TextRow("Heartbeat", "Every 30 s · last 4 s ago"),
					gallery.TextRow("Queued", "12 of 500"),
					gallery.TextRow("Clock skew", "+12 ms"),
					gallery.TextRow("Dropped", "None").Dimmed(),
				),

			gallery.NewInfoCard("credentials").
				Title("API credentials").
				Description("For the billing integration.").
				Icon(icons.Lock).
				RowsFn(func(gallery.Ctx) []gallery.Row {
					secret, rotated := demo.credentials()
					secretRow := gallery.SecretRow("Secret", secret)
					if !rotated.IsZero() {
						secretRow = secretRow.WithHint("Rotated at " + rotated.Format("15:04:05"))
					}
					return []gallery.Row{
						gallery.CodeRow("Client ID", "acme_live_8b1f2c"),
						secretRow,
						gallery.BadgeRow("Scopes",
							gallery.NewBadge("orders:read", gallery.TonePrimary),
							gallery.NewBadge("orders:write", gallery.TonePrimary),
							gallery.NewBadge("customers:read", gallery.TonePrimary),
							gallery.NewBadge("admin", gallery.ToneNeutral).Dimmed(),
						),
						gallery.TextRow("Last used", "Today at 09:14 from 10.0.4.12"),
					}
				}).
				Links(gallery.NewLink("API docs", "https://example.com/docs").InNewTab().WithIcon(icons.BookOpen)).
				Actions(
					gallery.NewAction("rotate").Label("Rotate secret").Icon(icons.RotateCw).
						Confirm("Rotate the secret?", "Apps using the current secret stop working until they get the new one.").
						Callback(func(ctx *gallery.ActionCtx) error {
							demo.rotateSecret()
							toast(ctx, "Secret rotated", "Update the billing integration with the new secret.", gallery.ToneSuccess)
							return nil // the card renders again with the new secret
						}),
				),

			gallery.NewProfileCard("account-manager").
				Profile(gallery.Profile{
					Name:     "Dana Whitfield",
					Subtitle: "Your account manager · Toronto",
					Presence: gallery.ToneSuccess,
					Badges:   []gallery.Badge{gallery.NewBadge("Enterprise", gallery.TonePrimary), gallery.NewBadge("Online", gallery.ToneSuccess)},
					Rows: []gallery.Row{
						gallery.LinkRow("Email", "dana@acme.test", "mailto:dana@acme.test"),
						gallery.TextRow("Phone", "+1 416 555 0142"),
						gallery.TextRow("Hours", "Mon to Fri, 9:00 to 17:00 ET"),
					},
					Links: []gallery.Link{gallery.NewLink("Book a call", "#call").AsPrimary().WithIcon(icons.Calendar)},
				}),
		)
}

// Monitoring //

func monitoringPage() *pagepanel.CustomPanelPage {
	return pagepanel.NewCustomPanelPage("Monitoring", "monitoring").
		Title("Monitoring").
		Description("Gauges that poll, an uptime tracker, a deploy heatmap and breakdowns.").
		NavigationIcon(icons.Activity).
		NavigationGroup("Dashboards").
		ContentSize(enum.PageSize7Xl).
		HeaderColumns(grid3).
		HeaderWidgets(
			gallery.NewGauges("resources").
				Title("app-01").
				Description("Refreshes every 2 seconds.").
				Icon(icons.Cpu).
				GaugesFn(func(gallery.Ctx) []gallery.Gauge { return live.gauges() }).
				Poll(2*time.Second).
				Span(third),

			gallery.NewCategoryBar("storage").
				Title("Storage").
				Description("750 GB volume").
				Icon(icons.HardDrive).
				Format(func(v float64) string { return gallery.FormatNumber(v, 0) + " GB" }).
				Total("540 GB used").
				Segments(
					gallery.NewSegment("Video", 312),
					gallery.NewSegment("Images", 128),
					gallery.NewSegment("Backups", 64),
					gallery.NewSegment("Logs", 36),
					gallery.NewSegment("Free", 210).WithTone(gallery.ToneNeutral),
				).
				Span(third),

			gallery.NewBarList("endpoints").
				Title("Busiest endpoints").
				Description("Requests in the last 24 hours").
				Icon(icons.Globe).
				Headings("Endpoint", "Requests").
				Format(gallery.FormatCompact).
				Items(
					gallery.NewBarItem("GET /api/orders", 182400),
					gallery.NewBarItem("GET /api/products", 96210),
					gallery.NewBarItem("POST /api/orders", 41230),
					gallery.NewBarItem("GET /api/customers", 38800),
					gallery.NewBarItem("POST /api/auth/token", 12040),
					gallery.NewBarItem("DELETE /api/orders/{id}", 2210),
				).
				Limit(5).
				Span(third),

			gallery.NewTracker("uptime").
				Title("Uptime").
				Description("The last 60 days, oldest at the left. Hover a day for its detail.").
				Icon(icons.Activity).
				Tracks(uptimeTracks()...).
				Range("60 days ago", "Today").
				Span(full),

			gallery.NewHeatmap("deploys").
				Title("Deploys").
				Description("Production deploys per day").
				Icon(icons.Rocket).
				Unit("deploys").
				Days(deployDays()...).
				Span(two),

			gallery.NewEmptyState("incidents").
				Icon(icons.ShieldCheck).
				Title("No open incidents").
				Body("Nothing needs attention right now. New incidents from alerts and on-call pages show here.").
				Links(gallery.NewLink("Report an incident", "#incident").AsPrimary(), gallery.NewLink("History", "#history")).
				Span(third),
		)
}

// Workflows //

func workflowsPage() *pagepanel.CustomPanelPage {
	return pagepanel.NewCustomPanelPage("Workflows", "workflows").
		Title("Workflows").
		Description("Steppers for a process, a setup checklist and an empty state, with actions that change them.").
		NavigationIcon(icons.ListChecks).
		NavigationGroup("Dashboards").
		ContentSize(enum.PageSize7Xl).
		HeaderColumns(grid2).
		HeaderWidgets(
			gallery.NewCallout("demo-state").
				Title("The buttons on this page change the demo's state").
				Body("Advance the order, tick off tasks, retry the failed scan or resolve the payment. Reset puts it all back.").
				Actions(
					gallery.NewAction("reset").Label("Reset demo").Icon(icons.Undo2).
						Callback(func(ctx *gallery.ActionCtx) error {
							demo.reset()
							ctx.Reload() // every widget on the page changed
							return nil
						}),
				).
				Span(full),

			gallery.NewStepper("order").
				Title("Order #10482").
				Description("Northwind Traders · 3 items · $1,240.00").
				Icon(icons.Package).
				StepsFn(func(gallery.Ctx) []gallery.Step { return orderProgress(demo.order()) }).
				Actions(
					gallery.NewAction("advance").Label("Advance order").Primary().
						HiddenFn(func(*gallery.ActionCtx) bool { return demo.order() >= len(orderSteps) }).
						Callback(func(ctx *gallery.ActionCtx) error {
							demo.advanceOrder()
							return nil
						}),
				).
				Span(full),

			gallery.NewChecklist("setup").
				Title("Set up your workspace").
				Description("Finish these to start taking orders.").
				Icon(icons.Rocket).
				TasksFn(func(gallery.Ctx) []gallery.Task {
					return []gallery.Task{
						gallery.NewTask("Create your account", demo.isDone("Create your account")),
						gallery.NewTask("Install the licence", demo.isDone("Install the licence")),
						gallery.NewTask("Connect a payment provider", demo.isDone("Connect a payment provider")).
							WithDescription("Add the API keys from your payment provider's dashboard."),
						gallery.NewTask("Invite your team", demo.isDone("Invite your team")).
							WithDescription("Members can manage orders; admins can change settings."),
						gallery.NewTask("Place a test order", demo.isDone("Place a test order")),
					}
				}).
				ItemActions(
					gallery.NewAction("done").Label("Mark done").
						VisibleFn(func(ctx *gallery.ActionCtx) bool { return !demo.isDone(ctx.Item()) }).
						Callback(func(ctx *gallery.ActionCtx) error {
							demo.setDone(ctx.Item(), true)
							return nil
						}),
					gallery.NewAction("undo").Icon(icons.Undo2).Tooltip("Mark not done").Ghost().IconOnly().
						VisibleFn(func(ctx *gallery.ActionCtx) bool { return demo.isDone(ctx.Item()) }).
						Callback(func(ctx *gallery.ActionCtx) error {
							demo.setDone(ctx.Item(), false)
							return nil
						}),
				),

			gallery.NewStepper("release").
				Title("Release v2.15.0").
				Description("Pipeline #4821 · main").
				Icon(icons.GitBranch).
				Vertical().
				StepsFn(func(gallery.Ctx) []gallery.Step { return releaseSteps(demo.scanPassed()) }).
				ItemActions(
					gallery.NewAction("retry").Label("Retry").Icon(icons.RotateCw).
						VisibleFn(func(ctx *gallery.ActionCtx) bool {
							return ctx.Item() == "Security scan" && !demo.scanPassed()
						}).
						Callback(func(ctx *gallery.ActionCtx) error {
							demo.fixScan()
							toast(ctx, "Security scan passed", "The patched dependency cleared both findings.", gallery.ToneSuccess)
							return nil
						}),
				),

			gallery.NewEmptyState("invoices").
				Icon(icons.Receipt).
				Title("No invoices yet").
				Body("Invoices appear here once a customer is billed. Create one by hand or connect your billing provider.").
				Links(gallery.NewLink("Create invoice", "#new-invoice").AsPrimary(), gallery.NewLink("Connect billing", "#billing")),

			gallery.NewCallout("billing-problem").
				Tone(gallery.ToneDanger).
				Title("Your last payment failed").
				Body("We could not charge the card ending 4242. Update it by Nov 12 to keep your workspace active.").
				HiddenFn(func(gallery.Ctx) bool { return demo.billingResolved() }).
				Links(gallery.NewLink("Update card", "#card").AsPrimary()).
				Actions(
					gallery.NewAction("resolve").Label("Mark resolved").
						Callback(func(ctx *gallery.ActionCtx) error {
							demo.resolveBilling()
							toast(ctx, "Payment marked as resolved", "", gallery.ToneSuccess)
							return nil // hidden now, so the callout leaves the page
						}),
				),
		)
}

// orderProgress is the order's steps with step current in progress, or all
// of them complete once it is past the last.
func orderProgress(current int) []gallery.Step {
	steps := gallery.StepsAt(current, orderSteps...)
	metas := []string{"Nov 3, 09:12", "Nov 3, 09:13", "Warehouse B", "Purolator", "Signed by R. Diaz"}
	for i := range steps {
		if i <= current {
			steps[i] = steps[i].WithMeta(metas[i])
		}
	}
	return steps
}

func releaseSteps(scanPassed bool) []gallery.Step {
	scan := gallery.NewStep("Security scan", gallery.StepFailed).
		WithDescription("2 high-severity findings in a dependency.").WithMeta("4 min ago")
	staging := gallery.NewStep("Deploy to staging", gallery.StepUpcoming)
	if scanPassed {
		scan = gallery.NewStep("Security scan", gallery.StepComplete).WithMeta("0 findings · just now")
		staging = gallery.NewStep("Deploy to staging", gallery.StepCurrent).WithMeta("Rolling out to 3 nodes")
	}
	return []gallery.Step{
		gallery.NewStep("Build", gallery.StepComplete).WithMeta("1 min 42 s"),
		gallery.NewStep("Unit tests", gallery.StepComplete).WithMeta("1,804 passed · 3 min 10 s"),
		scan,
		staging,
		gallery.NewStep("Deploy to production", gallery.StepUpcoming),
	}
}

// Simulated live data //

// live holds the values the polling widgets read, moved a little every second.
var live = &liveState{cpu: 38, memory: 61, disk: 72, temp: 54}

type liveState struct {
	mu                      sync.Mutex
	cpu, memory, disk, temp float64
	once                    sync.Once
}

func (s *liveState) run() {
	s.once.Do(func() {
		go func() {
			for range time.Tick(time.Second) {
				s.mu.Lock()
				s.cpu = drift(s.cpu, 9, 6, 98)
				s.memory = drift(s.memory, 3, 40, 95)
				s.disk = drift(s.disk, 0.2, 60, 99)
				s.temp = drift(s.temp, 2, 41, 82)
				s.mu.Unlock()
			}
		}()
	})
}

func drift(v, step, lo, hi float64) float64 {
	v += (mathrand.Float64()*2 - 1) * step
	return max(lo, min(hi, v))
}

func (s *liveState) gauges() []gallery.Gauge {
	s.mu.Lock()
	defer s.mu.Unlock()
	return []gallery.Gauge{
		gallery.NewGauge("CPU", s.cpu, 100).WithCaption("8 cores"),
		gallery.NewGauge("Memory", s.memory, 100).WithCaption(gallery.FormatNumber(s.memory*0.32, 1) + " of 32 GB"),
		gallery.NewGauge("Disk", s.disk, 100).WithCaption("NVMe"),
		gallery.NewGauge("Temp", s.temp, 100).WithDisplay(gallery.FormatNumber(s.temp, 0) + "°C").WithCaption("Package"),
	}
}

// kpis are the overview's tiles, with the simulated order count.
func kpis(orders int) []gallery.Metric {
	return []gallery.Metric{
		gallery.NewMetric("Revenue", "$48,210").WithIcon(icons.Wallet).
			WithChange(0.124, "last month").WithTrend(31, 34, 33, 38, 36, 41, 44, 43, 48),
		gallery.NewMetric("Active users", "1284").WithIcon(icons.Users).
			WithChange(0.041, "last week").WithTrend(1120, 1150, 1138, 1190, 1210, 1242, 1284),
		gallery.NewMetric("Orders", strconv.Itoa(orders)).WithIcon(icons.ShoppingCart).
			WithChange(float64(orders-3995)/3995, "last week").WithTrend(420, 410, 432, 401, 398, 380, float64(orders-3510)),
		gallery.NewMetric("p95 latency", "182 ms").WithIcon(icons.Gauge).Inverted().
			WithChange(-0.08, "yesterday").WithTrend(240, 228, 231, 210, 205, 190, 182),
	}
}

// services flips the email service between operational and degraded every 15
// seconds, so the board visibly changes as it polls.
func (s *liveState) services() []gallery.Service {
	email := gallery.NewService("Email delivery", gallery.StatusOperational).WithDetail("Queue empty")
	if time.Now().Unix()/15%2 == 0 {
		email = gallery.NewService("Email delivery", gallery.StatusDegraded).WithDetail("Provider slow · 340 queued")
	}
	latency := 90 + mathrand.IntN(60)
	services := []gallery.Service{
		gallery.NewService("API", gallery.StatusOperational).WithDetail(fmt.Sprintf("p95 %d ms", latency)).WithIcon(icons.Zap),
		gallery.NewService("Web app", gallery.StatusOperational).WithDetail("3 of 3 nodes").WithIcon(icons.Globe),
		gallery.NewService("Database", gallery.StatusOperational).WithDetail("Replica lag 0.4 s").WithIcon(icons.Database),
		gallery.NewService("Queue workers", gallery.StatusMaintenance).WithDetail("Draining for upgrade").WithIcon(icons.Cpu),
		email.WithIcon(icons.Mail),
	}
	for i, service := range services {
		if demo.isRestarting(service.Name) {
			services[i].Status = gallery.StatusMaintenance
			services[i].Detail = "Restarting…"
		}
	}
	return services
}

func uptimeTracks() []gallery.Track {
	rng := mathrand.New(mathrand.NewPCG(7, 11))
	today := time.Now()
	track := func(name string, outageEvery int) gallery.Track {
		blocks := make([]gallery.Block, 60)
		for i := range blocks {
			day := today.AddDate(0, 0, i-59).Format("Jan 2")
			switch roll := rng.IntN(outageEvery); {
			case roll == 0:
				blocks[i] = gallery.NewBlock(gallery.ToneDanger, day+": major outage, 47 min down")
			case roll < 3:
				blocks[i] = gallery.NewBlock(gallery.ToneWarning, day+": degraded, 6 min slow")
			default:
				blocks[i] = gallery.NewBlock(gallery.ToneSuccess, day+": no downtime")
			}
		}
		return gallery.NewTrack(name, blocks...)
	}
	noData := track("Email delivery", 30)
	for i := range 12 {
		noData.Blocks[i] = gallery.NewBlock(gallery.ToneNeutral, "No data")
	}
	return []gallery.Track{track("API", 90), track("Web app", 45), noData}
}

func deployDays() []gallery.DayValue {
	rng := mathrand.New(mathrand.NewPCG(3, 5))
	today := time.Now()
	days := make([]gallery.DayValue, 0, 182)
	for i := range 182 {
		date := today.AddDate(0, 0, -i)
		weekend := date.Weekday() == time.Saturday || date.Weekday() == time.Sunday
		count := rng.IntN(7)
		if weekend {
			count = rng.IntN(2)
		}
		if rng.IntN(9) == 0 {
			count = 0
		}
		days = append(days, gallery.DayValue{Date: date, Value: float64(count)})
	}
	return days
}

// Demo plumbing //

type demoUser struct{}

func (demoUser) GetID() uint                                { return 1 }
func (demoUser) GetIdentifier() string                      { return "demo" }
func (demoUser) GetPasswordHash() string                    { return "" }
func (demoUser) GetByID(uint) (user.IUser, error)           { return demoUser{}, nil }
func (demoUser) GetByIdentifier(string) (user.IUser, error) { return demoUser{}, nil }

var _ user.IUser = demoUser{}

// demoAuthentication signs every request in as the demo user. A real panel
// uses Iridium's sign-in.
func demoAuthentication(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), ctxkeys.User, user.IUser(demoUser{}))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func randomKey(size int) string {
	key := make([]byte, size)
	if _, err := rand.Read(key); err != nil {
		log.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(key)
}

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

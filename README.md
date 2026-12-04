# Iridium Widget Gallery

Ready-made dashboard widgets for [Iridium](https://goiridium.dev) admin panels: detail and licence cards, KPI tiles
with trends, usage meters, gauges, status boards, uptime trackers, heatmaps, activity feeds, checklists, steppers,
callouts and more.

<p>
  <img src="docs/screenshots/overview-dark.png" alt="Overview page in dark mode" width="49%">
  <img src="docs/screenshots/licensing-light.png" alt="Licensing page" width="49%">
  <img src="docs/screenshots/monitoring-light.png" alt="Monitoring page" width="49%">
  <img src="docs/screenshots/workflows-light.png" alt="Workflows page" width="49%">
</p>

Every page of the demo, in light and dark mode, is in [docs/screenshots](docs/screenshots).

- **Real Iridium widgets.** Each one goes in a page's `HeaderWidgets` or `FooterWidgets` and takes `Label`,
  `Hidden`, `Visible`, `Span` and their `Fn` variants, like Iridium's own widgets.
- **Live data.** Data is a value or a callback run on every request, and any widget can `Poll` to keep itself
  current.
- **Server-side actions.** Buttons on a widget, or on each row of a list widget, run your Go callbacks. The callback
  decides what happens next: update the widget, refresh others, show a toast, redirect.
- **Your theme.** The widgets use Iridium's theme tokens, so they follow your app's theme and dark mode.
- **Nothing to build.** Server-rendered templ with one small embedded stylesheet and script: no npm and no Tailwind
  configuration in your app.
- **Replaceable.** Any widget's view can be swapped for your own with `bootstrap.OverrideView`.

## Requirements

- Go 1.27 or newer
- Iridium v0.2.0-alpha.9 or newer. Iridium is in alpha, so the gallery's API may change with it.

## Install

```sh
go get github.com/goiridium/iridium-widget-gallery
```

## Quick start

Add widgets to any panel page:

```go
import (
	"time"

	gallery "github.com/goiridium/iridium-widget-gallery"
	"github.com/goiridium/iridium/core/page/pages"
)

func overviewPage() *pages.CustomPanelPage {
	return pages.NewCustomPanelPage("Overview", "overview").
		HeaderColumns(map[string]int{"xs": 1, "md": 2, "xl": 3}).
		HeaderWidgets(
			gallery.NewMetrics("kpis").Metrics(
				gallery.NewMetric("Revenue", "$48,210").WithChange(0.124, "last month").WithTrend(31, 34, 38, 41, 48),
				gallery.NewMetric("p95 latency", "182 ms").WithChange(-0.08, "yesterday").Inverted(),
			).SpanFull(),

			// Fn variants run on every request.
			gallery.NewLicenceCard("licence").LicenceFn(func(ctx gallery.Ctx) gallery.Licence {
				l := currentLicence() // your own lookup
				return gallery.Licence{LicensedTo: l.Customer, Serial: l.Serial, Expires: l.Expires}
			}),

			gallery.NewStatusBoard("services").
				ServicesFn(func(ctx gallery.Ctx) []gallery.Service { return checkServices() }).
				Poll(10 * time.Second),
		)
}
```

Then add the page to a panel's `PanelItems` as usual. Each widget registers its own routes, stylesheet and script.

## The widgets

| Widget | Constructor | What it is for | Data |
|---|---|---|---|
| **Info card** | `NewInfoCard` | A titled card of label and value rows with a status badge, a note and footer links: the system cards of an overview page, a record's details | `Rows(...Row)`: `TextRow`, `BadgeRow`, `CodeRow` (copy), `SecretRow` (masked, reveal, copy), `LinkRow` |
| **Licence card** | `NewLicenceCard` | A licence: status worked out from its end date, holder, plan, masked key, serial, validity, a seats meter and the features it turns on ("5 of 7 features active") | `Licence{...}`, `Feature`, `CountedFeature` |
| **Profile card** | `NewProfileCard` | A person or account: avatar or initials, presence dot, badges, details and links | `Profile{...}` |
| **Metrics** | `NewMetrics` | A row of KPI tiles: value (counts up), coloured change, sparkline; `Inverted()` for metrics where down is good | `NewMetric(label, value)` |
| **Meters** | `NewMeters` | Usage bars that turn amber then red near a limit: storage, API calls, seats | `NewMeter(label, used, limit)` |
| **Gauges** | `NewGauges` | Progress rings: CPU, memory, a goal | `NewGauge(label, value, max)` |
| **Category bar** | `NewCategoryBar` | One total split into coloured parts with a legend: storage by type, tickets by status | `NewSegment(label, value)` |
| **Bar list** | `NewBarList` | Ranked rows with proportional bars: top pages, busiest customers | `NewBarItem(label, value)` |
| **Status board** | `NewStatusBoard` | Services with health dots under a summary ("All systems operational", "Partial outage") | `NewService(name, status)` |
| **Tracker** | `NewTracker` | Rows of coloured blocks with hover tips: 90 days of uptime, the last 30 deploys | `NewTrack(name, ...Block)` |
| **Heatmap** | `NewHeatmap` | A calendar of days shaded by count: deploys, sign-ins, orders | `[]DayValue` |
| **Timeline** | `NewTimeline` | An activity feed with icons, actors and relative times | `NewEvent(title, at)` |
| **Checklist** | `NewChecklist` | Onboarding or setup tasks with progress and a call to action on the next one | `NewTask(title, done)` |
| **Stepper** | `NewStepper` | A process as stages (complete, current, upcoming, failed), horizontal or `Vertical()` | `NewStep`, `StepsAt(current, labels...)` |
| **Callout** | `NewCallout` | A tinted notice with links and actions: maintenance, a failed payment | `Tone`, `Title`, `Body`, `Links` |
| **Feature gate** | `NewFeatureGate` | The "X is not licensed on this server" notice, a preset of the callout | feature name |
| **Quick links** | `NewQuickLinks` | Shortcut tiles with icons, descriptions and badges | `NewShortcut(title, href)` |
| **Empty state** | `NewEmptyState` | A placeholder for something with nothing in it yet, with the action that fills it | `Title`, `Body`, `Links` |

Every builder that takes data has a `...Fn` twin (`RowsFn`, `LicenceFn`, `ServicesFn`, ...) that runs on every request
with a `gallery.Ctx`: Iridium's widget context, which carries the request, the user and the panel. Item types are
values with `With...` methods, so they compose without pointers:

```go
gallery.CodeRow("Host", host).WithHint("Primary node")
gallery.NewEvent("Invoice paid", at).By("Ana Silva").WithIcon(icons.Receipt, gallery.ToneSuccess)
```

## Actions

Buttons on a widget can run Go on the server. `Actions(...)` puts buttons on the widget itself, in its footer or, for
Metrics and QuickLinks, beside its heading. `ItemActions(...)` puts them on each item of a list widget: InfoCard rows,
StatusBoard services, Checklist tasks, Timeline events, BarList rows and Stepper steps.

```go
gallery.NewStatusBoard("services").
	ServicesFn(func(ctx gallery.Ctx) []gallery.Service { return checkServices() }).
	ItemActions(
		gallery.NewAction("restart").Icon(icons.RotateCw).Tooltip("Restart").Ghost().IconOnly().
			Confirm("Restart this service?", "Requests to it fail for a few seconds.").
			Can(func(ctx *gallery.ActionCtx) bool { return isAdmin(ctx) }).
			HiddenFn(func(ctx *gallery.ActionCtx) bool { return ctx.Item() == "Database" }).
			Callback(func(ctx *gallery.ActionCtx) error {
				if err := restartService(ctx.Item()); err != nil {
					return err
				}
				notification.New(ctx.Item() + " is restarting").Info().Send(ctx)
				return nil // the board renders again, showing it restarting
			}),
	)
```

What happens after the callback is up to the callback:

| The callback... | The page... |
|---|---|
| returns `nil` | renders the widget again in place with fresh data, animating bars and rings to their new values |
| calls `ctx.Refresh(otherWidget, ...)` | also renders those gallery widgets again |
| calls `ctx.KeepWidget()` | leaves the widget as it is, for an action that only needs a toast |
| calls `ctx.Redirect(url)` or `ctx.Reload()` | goes to another page, or renders the whole page again |
| hides its own widget (its `HiddenFn` turns true) | removes the widget, for a dismissed notice |
| sends `notification.New(...).Send(ctx)` | shows a toast, together with any of the above |
| returns an error | shows Iridium's error toast; the error is logged, never shown to the user |

`ActionCtx` is Iridium's widget context (the request, the user, the panel path, `Redirect`, `Reload`,
`Trigger`) plus `Item()`, the key of the item that was clicked. The button is Iridium's own button, so
`Label`, `Icon`, `Tooltip`, `Primary`, `Destructive`, `Ghost`, `Confirm` (Iridium's dialog), `Hidden`, `Disabled`
and their `Fn` variants behave as they do everywhere else in Iridium.

**What a request is allowed to do:**
- Every action route sits under its widget's route, behind the page's access checks and the widget's own `Hidden`.
- `Can`, `Hidden` and `Disabled` are checked again on every request, with `ctx.Item()` set for an item action.
- A posted item key must belong to one of the items the widget shows that user, so a request cannot name a row the
  user cannot see.
- Requests go through your panel's `CSRF` middleware, like the rest of Iridium.

An item's key is its `Key` (set with `WithKey`), falling back to its name, title or label. Give items an ID with
`WithKey` when their titles can repeat.

## Live updates

Every widget can render itself again from `GET <page>/<widget>/widget`. `Poll(interval)` makes the widget fetch that
route on a timer and morph in place, so bars and rings animate to their new values. The route sits behind the page's
access checks and the widget's own `Hidden`, and a failed poll fails quietly: no error toast, and the next poll tries
again.

## Customising

### Replace a view

Each widget resolves and renders through Iridium's registry, so you can replace how any of them looks:

```go
bootstrap.OverrideView(gallery.ViewLicenceCard, func(c *gallery.LicenceCardConcrete) (templ.Component, error) {
	return myLicenceCard(c), nil
})
```

The view names are the `gallery.View...` constants, and each view receives the widget's resolved data
(`*gallery.LicenceCardConcrete` here).

### Tones and colours

- **Tones:** `ToneNeutral`, `TonePrimary`, `ToneInfo`, `ToneSuccess`, `ToneWarning` and `ToneDanger` map to your
  theme's `--primary`, `--info`, `--success`, `--warning` and `--destructive`. Categories (segments, avatars) use
  `--chart-1` to `--chart-5`.
- **Thresholds:** meters and gauges colour themselves with `gallery.Thresholds{Warn: 0.75, Danger: 0.9}`. Set
  `Invert: true` for values where low is bad.

### Text and translations

The strings the widgets write themselves ("Expires in 12 days", "All systems operational") come from a catalogue
chosen by the request's locale (`i18n.Locale`). English is built in. Add a language with
`gallery.RegisterMessages("fr", map[string]string{...})`, using the keys from `gallery.Messages()`. Dates use the
`month.1` to `month.12` names and the order in `date.format`: `"%[2]d %[1]s %[3]d"` writes "5 nov. 2026".

### Numbers

`gallery.FormatNumber`, `FormatCompact` and `FormatPercent` format values, and the category bar and bar list take a
`Format(...)` function of their own.

## Content Security Policy

The widgets work with Iridium's `CSPMode`. The script is a registered asset, all behaviour is attached from the
document (no inline handlers), polling elements carry the page's htmx nonce, and the only inline styles are widths and
colours, which the policy allows. Avatar images must come from your app's own origin.

## Run the demo

```sh
go run ./demo
```

Then open <http://localhost:8917/gallery/overview>. Four pages (Overview, Licensing, Monitoring, Workflows) use every
widget. The status board and the gauges poll simulated live data, and the buttons run callbacks that change the demo's
in-memory state: simulate an order, restart a service, rotate a secret, advance an order, tick off tasks.
`ADDR=:9000 go run ./demo` serves it on another address.

Browsers share cookies between apps on the same host, whatever the port. If you run more than one Iridium app on
`localhost`, give each its own `config.CookiePrefix`, as the demo does, or they replace each other's session and CSRF
cookies.

## Contributing

Issues and pull requests are welcome. New widgets that many admin panels need are especially welcome; some that would
fit:

- a chip list with counts
- a countdown list ("Next up", "Ends soon")
- a before-and-after comparison card
- a comparison table

### How a widget is built

Each widget is three small pieces, the same as Iridium's own stats widget:

- a **builder** (such as `*LicenceCard`) that embeds `gallery.Base`, which embeds Iridium's `widget.WidgetResolvable`.
  `Base` gives every widget `Label`, `Hidden`, `Visible`, `Span`, `Poll`, `Actions`, its routes and the
  `widget.IWidgetResolvable` methods;
- a **resolver**, registered under `gallery.ResolverLicenceCard`, that turns the builder into the widget's data for
  the request (`*LicenceCardConcrete`), running its callbacks;
- a **view**, registered under `gallery.ViewLicenceCard`, that renders that data with templ.

To add one, copy a small widget such as `EmptyState` in `messaging.go`: a builder type embedding
`Base[*T, *TConcrete]`, a `newKind(resolverName, viewName, resolve, view)`, a constructor calling `newBase`, and a templ
view wrapped in `@shell(&c.Frame, "kind")`. Styles go in `assets/gallery.css` under an `irwg-` class.

### Development

```sh
templ generate
go test ./...
```

The generated `*_templ.go` files are committed, so `go get` works without templ.

## Licence

MIT. See [LICENSE](LICENSE).

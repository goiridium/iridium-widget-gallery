package gallery

import (
	"context"
	"fmt"
	"maps"
	"sync"

	"github.com/goiridium/iridium/i18n"
)

// The text the widgets write themselves (relative times, summaries, legends)
// comes from this catalogue, in the request's locale (i18n.Locale), with
// English for a locale or key it lacks. Text an app passes in is shown as is.
var (
	messagesMu sync.RWMutex
	messages   = map[string]map[string]string{"en": english}
)

// RegisterMessages adds or replaces the gallery's messages for a locale
// ("fr", "de"), using the keys of English. Call it during startup.
func RegisterMessages(locale string, catalogue map[string]string) {
	locale = i18n.ResolveLocale(locale, "en")
	messagesMu.Lock()
	defer messagesMu.Unlock()
	merged := maps.Clone(messages[locale])
	if merged == nil {
		merged = map[string]string{}
	}
	maps.Copy(merged, catalogue)
	messages[locale] = merged
}

// Messages returns a copy of the English catalogue, the keys a locale can
// translate.
func Messages() map[string]string {
	return maps.Clone(english)
}

// t translates key in ctx's locale.
func t(ctx context.Context, key string, args ...any) string {
	locale := i18n.Locale(ctx)
	messagesMu.RLock()
	format, ok := messages[locale][key]
	if !ok {
		format, ok = messages["en"][key]
	}
	messagesMu.RUnlock()
	if !ok {
		return key
	}
	if len(args) == 0 {
		return format
	}
	return fmt.Sprintf(format, args...)
}

var english = map[string]string{
	// Relative time
	"time.just_now":    "just now",
	"time.minutes_ago": "%dm ago",
	"time.hours_ago":   "%dh ago",
	"time.days_ago":    "%dd ago",
	"time.in_days":     "in %d days",
	"time.in_one_day":  "tomorrow",
	"time.today":       "today",

	// Dates: the month, the day and the year, in this locale's order
	"date.format":     "%[1]s %[2]d, %[3]d",
	"datetime.format": "%s %s",
	"month.1":         "Jan",
	"month.2":         "Feb",
	"month.3":         "Mar",
	"month.4":         "Apr",
	"month.5":         "May",
	"month.6":         "Jun",
	"month.7":         "Jul",
	"month.8":         "Aug",
	"month.9":         "Sep",
	"month.10":        "Oct",
	"month.11":        "Nov",
	"month.12":        "Dec",
	"day.mon":         "Mon",
	"day.wed":         "Wed",
	"day.fri":         "Fri",

	// Copy and reveal
	"copy.copy":    "Copy",
	"copy.copied":  "Copied",
	"copy.reveal":  "Show",
	"copy.conceal": "Hide",

	// Licence
	"licence.title":           "Licence",
	"licence.status.active":   "Active",
	"licence.status.expiring": "Expiring soon",
	"licence.status.expired":  "Expired",
	"licence.status.missing":  "Not licensed",
	"licence.status.trial":    "Trial",
	"licence.status.revoked":  "Revoked",
	"licence.plan":            "Plan",
	"licence.licensed_to":     "Licensed to",
	"licence.key":             "Licence key",
	"licence.serial":          "Serial",
	"licence.issued":          "Issued",
	"licence.valid":           "Valid",
	"licence.until":           "Until %s",
	"licence.ends":            "Ends %s · %s",
	"licence.expired_on":      "Expired %s",
	"licence.no_end":          "No end date",
	"licence.seats":           "Seats",
	"licence.seats_used":      "%s of %s used",
	"licence.features":        "Features",
	"licence.features_active": "%d of %d features active",
	"licence.feature_active":  "Active",
	"licence.feature_off":     "Not licensed",
	"licence.feature_count":   "%s licensed",
	"licence.none":            "No licence is installed.",

	// Feature gate
	"gate.title":   "%s is not licensed on this server",
	"gate.message": "Contact your administrator or account manager to enable it.",

	// Metrics
	"metric.vs": "vs %s",

	// Status
	"status.operational":       "Operational",
	"status.degraded":          "Degraded",
	"status.down":              "Down",
	"status.maintenance":       "Maintenance",
	"status.unknown":           "Unknown",
	"status.all_operational":   "All systems operational",
	"status.partial_outage":    "Partial outage",
	"status.major_outage":      "Major outage",
	"status.under_maintenance": "Under maintenance",
	"status.checked":           "Checked %s",

	// Tracker
	"tracker.uptime": "%s uptime",

	// Heatmap
	"heatmap.less":    "Less",
	"heatmap.more":    "More",
	"heatmap.summary": "%s in the last %d weeks",

	// Checklist
	"checklist.progress": "%d of %d complete",
	"checklist.done":     "All done",

	// Stepper
	"stepper.complete": "Complete",
	"stepper.current":  "In progress",
	"stepper.upcoming": "Upcoming",
	"stepper.failed":   "Failed",

	// Category bar
	"category.total": "Total",
}

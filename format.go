package gallery

import (
	"context"
	"math"
	"strconv"
	"strings"
	"time"
)

// now is the clock the widgets read; tests replace it.
var now = time.Now

// FormatNumber writes v with thousands separators and at most decimals
// decimal places, dropping trailing zeros: 12840 is "12,840", 3.50 is "3.5".
func FormatNumber(v float64, decimals int) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "–"
	}
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	}
	whole, frac, hasFrac := strings.Cut(s, ".")
	var b strings.Builder
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	if hasFrac {
		b.WriteByte('.')
		b.WriteString(frac)
	}
	return sign + b.String()
}

// FormatCompact writes v in a short form for tight spaces: 1240 is "1.2k",
// 3400000 is "3.4M".
func FormatCompact(v float64) string {
	abs := math.Abs(v)
	switch {
	case abs >= 1e9:
		return FormatNumber(v/1e9, 1) + "B"
	case abs >= 1e6:
		return FormatNumber(v/1e6, 1) + "M"
	case abs >= 1e4:
		return FormatNumber(v/1e3, 0) + "k"
	case abs >= 1e3:
		return FormatNumber(v/1e3, 1) + "k"
	}
	return FormatNumber(v, 1)
}

// FormatPercent writes a ratio (0.425) as a percentage ("42.5%").
func FormatPercent(ratio float64, decimals int) string {
	return FormatNumber(ratio*100, decimals) + "%"
}

// ratio returns part/whole clamped to 0..1, and 0 for an empty whole.
func ratio(part, whole float64) float64 {
	if whole <= 0 {
		return 0
	}
	return math.Max(0, math.Min(1, part/whole))
}

// pct writes a ratio as a CSS percentage for a width or an offset.
func pct(r float64) string {
	return strconv.FormatFloat(math.Max(0, math.Min(1, r))*100, 'f', 2, 64) + "%"
}

// relativeTime writes how long ago at was ("5m ago"), or at's date once it is
// more than a week old.
func relativeTime(ctx context.Context, at, reference time.Time) string {
	if at.IsZero() {
		return ""
	}
	d := reference.Sub(at)
	switch {
	case d < time.Minute:
		return t(ctx, "time.just_now")
	case d < time.Hour:
		return t(ctx, "time.minutes_ago", int(d/time.Minute))
	case d < 24*time.Hour:
		return t(ctx, "time.hours_ago", int(d/time.Hour))
	case d < 7*24*time.Hour:
		return t(ctx, "time.days_ago", int(d/(24*time.Hour)))
	}
	return formatDate(ctx, at)
}

// daysUntil counts whole calendar days from reference to at, in at's zone.
func daysUntil(at, reference time.Time) int {
	ref := reference.In(at.Location())
	a := time.Date(at.Year(), at.Month(), at.Day(), 0, 0, 0, 0, time.UTC)
	b := time.Date(ref.Year(), ref.Month(), ref.Day(), 0, 0, 0, 0, time.UTC)
	return int(a.Sub(b).Hours() / 24)
}

// inDays writes a day count ahead ("in 12 days", "tomorrow", "today").
func inDays(ctx context.Context, days int) string {
	switch {
	case days <= 0:
		return t(ctx, "time.today")
	case days == 1:
		return t(ctx, "time.in_one_day")
	}
	return t(ctx, "time.in_days", days)
}

// formatDate writes a date in ctx's locale ("Nov 5, 2026").
func formatDate(ctx context.Context, at time.Time) string {
	return t(ctx, "date.format", monthName(ctx, at.Month()), at.Day(), at.Year())
}

// formatDateTime writes a date and time of day in ctx's locale.
func formatDateTime(ctx context.Context, at time.Time) string {
	return t(ctx, "datetime.format", formatDate(ctx, at), at.Format("15:04"))
}

func monthName(ctx context.Context, m time.Month) string {
	return t(ctx, "month."+strconv.Itoa(int(m)))
}

func itoa(i int) string {
	return strconv.Itoa(i)
}

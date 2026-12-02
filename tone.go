package gallery

import (
	"github.com/goiridium/iridium-icons/icon"
)

// Tone is the colour a widget part takes from the theme. Tones map onto
// Iridium's colour tokens (--success, --warning, --destructive, ...), so they
// follow the app's theme and dark mode.
type Tone string

const (
	ToneNeutral Tone = "neutral"
	TonePrimary Tone = "primary"
	ToneInfo    Tone = "info"
	ToneSuccess Tone = "success"
	ToneWarning Tone = "warning"
	ToneDanger  Tone = "danger"
)

// attr is the tone's data-tone value; an unset tone is neutral.
func (t Tone) attr() string {
	if t == "" {
		return string(ToneNeutral)
	}
	return string(t)
}

// worse returns whichever of t and other is more severe.
func (t Tone) worse(other Tone) Tone {
	if toneRank(other) > toneRank(t) {
		return other
	}
	return t
}

func toneRank(t Tone) int {
	switch t {
	case ToneDanger:
		return 3
	case ToneWarning:
		return 2
	case ToneInfo, TonePrimary:
		return 1
	}
	return 0
}

// Thresholds turns a ratio (0 to 1) into a tone: at or above Danger it is
// danger, at or above Warn it is warning, and success otherwise. With Invert,
// low values are the bad ones (a battery, a remaining balance).
type Thresholds struct {
	Warn   float64
	Danger float64
	Invert bool
}

// DefaultThresholds warn at 75% and alarm at 90%.
var DefaultThresholds = Thresholds{Warn: 0.75, Danger: 0.9}

// Tone returns the tone for ratio.
func (th Thresholds) Tone(ratio float64) Tone {
	if th.Invert {
		ratio = 1 - ratio
	}
	switch {
	case th.Danger > 0 && ratio >= th.Danger:
		return ToneDanger
	case th.Warn > 0 && ratio >= th.Warn:
		return ToneWarning
	}
	return ToneSuccess
}

// Badge is a small pill with a coloured dot: a status, a plan, a feature.
type Badge struct {
	Label string
	Tone  Tone
	// Muted dims the label, for something present but inactive.
	Muted bool
}

// NewBadge returns a badge.
func NewBadge(label string, tone Tone) Badge {
	return Badge{Label: label, Tone: tone}
}

// Dimmed returns the badge with a muted label.
func (b Badge) Dimmed() Badge {
	b.Muted = true
	return b
}

// Link is a button-styled link in a widget's footer or actions.
type Link struct {
	Label string
	Href  string
	Icon  *icon.Icon
	// Primary styles the link as the main action.
	Primary bool
	// NewTab opens the link in a new tab.
	NewTab bool
}

// NewLink returns a link.
func NewLink(label, href string) Link {
	return Link{Label: label, Href: href}
}

// WithIcon returns the link with an icon before its label.
func (l Link) WithIcon(i *icon.Icon) Link {
	l.Icon = i
	return l
}

// AsPrimary returns the link styled as the main action.
func (l Link) AsPrimary() Link {
	l.Primary = true
	return l
}

// InNewTab returns the link opening in a new tab.
func (l Link) InNewTab() Link {
	l.NewTab = true
	return l
}

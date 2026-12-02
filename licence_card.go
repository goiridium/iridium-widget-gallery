package gallery

import (
	"context"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/extend"
	"github.com/goiridium/iridium/core/tools"
)

// LicenceStatus is where a licence stands. Leave Licence.Status empty and the
// card works it out from the expiry date.
type LicenceStatus string

const (
	LicenceActive   LicenceStatus = "active"
	LicenceTrial    LicenceStatus = "trial"
	LicenceExpiring LicenceStatus = "expiring"
	LicenceExpired  LicenceStatus = "expired"
	LicenceMissing  LicenceStatus = "missing"
	LicenceRevoked  LicenceStatus = "revoked"
)

// Tone is the colour the status shows in.
func (s LicenceStatus) Tone() Tone {
	switch s {
	case LicenceActive:
		return ToneSuccess
	case LicenceTrial:
		return ToneInfo
	case LicenceExpiring, LicenceMissing:
		return ToneWarning
	case LicenceExpired, LicenceRevoked:
		return ToneDanger
	}
	return ToneNeutral
}

func (s LicenceStatus) label(ctx context.Context) string {
	return t(ctx, "licence.status."+string(s))
}

// Feature is one capability a licence turns on.
type Feature struct {
	Name     string
	Licensed bool
	// Count, above zero, makes it a counted feature ("8 licensed").
	Count int
	// Detail replaces the state text ("4 in use").
	Detail string
}

// NewFeature returns a feature.
func NewFeature(name string, licensed bool) Feature {
	return Feature{Name: name, Licensed: licensed}
}

// CountedFeature returns a feature licensed count times ("Workspaces: 8").
func CountedFeature(name string, count int) Feature {
	return Feature{Name: name, Licensed: count > 0, Count: count}
}

// Licence is what a licence card shows. Every field is optional: the card
// leaves out what is empty.
type Licence struct {
	// Status overrides the status worked out from the other fields.
	Status     LicenceStatus
	Plan       string
	LicensedTo string
	// Key is shown masked, with reveal and copy buttons.
	Key     string
	Serial  string
	Issued  time.Time
	Expires time.Time
	// Seats, above zero, shows a meter of SeatsUsed out of Seats.
	Seats     int
	SeatsUsed int
	Features  []Feature
	// Note is a paragraph above the details (why it is missing, how to renew).
	Note string
}

// Installed reports whether there is a licence at all.
func (l Licence) Installed() bool {
	return l.Key != "" || l.Serial != "" || l.LicensedTo != "" || l.Plan != ""
}

// StatusAt works out the licence's status at reference: Status when set,
// otherwise missing, expired, expiring (within warnWithin of its end) or
// active.
func (l Licence) StatusAt(reference time.Time, warnWithin time.Duration) LicenceStatus {
	if l.Status == LicenceMissing || l.Status == LicenceRevoked || l.Status == LicenceExpired {
		return l.Status
	}
	if !l.Installed() && l.Status == "" {
		return LicenceMissing
	}
	if !l.Expires.IsZero() {
		switch {
		case !reference.Before(l.Expires):
			return LicenceExpired
		case l.Status == LicenceTrial:
			return LicenceTrial
		case l.Expires.Sub(reference) <= warnWithin:
			return LicenceExpiring
		}
	}
	if l.Status != "" {
		return l.Status
	}
	return LicenceActive
}

// LicenceCard shows a licence: its status, holder, key, validity, seats and
// the features it turns on, with "N of M features active": a licence summary
// for an overview page, or the licence page of an app's settings.
//
//	gallery.NewLicenceCard("licence").
//		LicenceFn(func(ctx gallery.Ctx) gallery.Licence {
//			l := license.Current()
//			return gallery.Licence{
//				LicensedTo: l.Customer + ", " + l.Site,
//				Serial:     l.Serial,
//				Expires:    l.Expires,
//				Features:   []gallery.Feature{gallery.NewFeature("Automation", l.Automation)},
//			}
//		}).
//		Links(gallery.NewLink("Manage licence", "/admin/licence"))
type LicenceCard struct {
	Base[*LicenceCard, *LicenceCardConcrete]
	TitleStr       tools.Resolvable[Ctx, string]
	DescriptionStr tools.Resolvable[Ctx, string]
	IconObj        *icon.Icon
	LicenceVal     tools.Resolvable[Ctx, Licence]
	LinksArr       tools.Resolvable[Ctx, []Link]
	// WarnWithin is how close to its end a licence shows as expiring.
	WarnWithin time.Duration
}

// LicenceCardConcrete is a resolved LicenceCard, the payload of ViewLicenceCard.
type LicenceCardConcrete struct {
	Frame
	Title       string
	Description string
	Icon        *icon.Icon
	Licence     Licence
	Status      LicenceStatus
	// DaysLeft is the number of days until Licence.Expires (negative once past).
	DaysLeft int
	Links    []Link
}

func (c *LicenceCardConcrete) Component() templ.Component {
	return extend.MustResolveTypedView(ViewLicenceCard, c)
}

var licenceCardKind = newKind(ResolverLicenceCard, ViewLicenceCard, resolveLicenceCard, licenceCardView)

// NewLicenceCard builds a licence card at slug.
func NewLicenceCard(slug string) *LicenceCard {
	c := &LicenceCard{IconObj: icons.KeyRound, WarnWithin: 30 * 24 * time.Hour}
	c.Base = newBase(c, licenceCardKind, slug)
	return c
}

// Title replaces the card's title ("Licence").
func (c *LicenceCard) Title(title string) *LicenceCard {
	tools.SetFieldValue(&c.TitleStr, title)
	return c
}

// TitleFn is a callback wrapper for Title.
func (c *LicenceCard) TitleFn(fn func(ctx Ctx) string) *LicenceCard {
	tools.SetFieldValue(&c.TitleStr, fn)
	return c
}

// Description sets the line under the title.
func (c *LicenceCard) Description(description string) *LicenceCard {
	tools.SetFieldValue(&c.DescriptionStr, description)
	return c
}

// DescriptionFn is a callback wrapper for Description.
func (c *LicenceCard) DescriptionFn(fn func(ctx Ctx) string) *LicenceCard {
	tools.SetFieldValue(&c.DescriptionStr, fn)
	return c
}

// Icon replaces the key icon beside the title.
func (c *LicenceCard) Icon(i *icon.Icon) *LicenceCard {
	c.IconObj = i
	return c
}

// Licence sets the licence to show.
func (c *LicenceCard) Licence(l Licence) *LicenceCard {
	tools.SetFieldValue(&c.LicenceVal, l)
	return c
}

// LicenceFn is a callback wrapper for Licence, read on every render (and every
// poll), so a renewed licence shows without a restart.
func (c *LicenceCard) LicenceFn(fn func(ctx Ctx) Licence) *LicenceCard {
	tools.SetFieldValue(&c.LicenceVal, fn)
	return c
}

// ExpiringWithin sets how close to its end a licence shows as expiring
// (30 days by default).
func (c *LicenceCard) ExpiringWithin(d time.Duration) *LicenceCard {
	c.WarnWithin = d
	return c
}

// Links sets the buttons in the card's footer ("Manage licence").
func (c *LicenceCard) Links(links ...Link) *LicenceCard {
	tools.SetFieldValue(&c.LinksArr, links)
	return c
}

// LinksFn is a callback wrapper for Links.
func (c *LicenceCard) LinksFn(fn func(ctx Ctx) []Link) *LicenceCard {
	tools.SetFieldValue(&c.LinksArr, fn)
	return c
}

func resolveLicenceCard(ctx Ctx, v *LicenceCard) (*LicenceCardConcrete, error) {
	frame, err := v.resolveFrame(ctx)
	if err != nil {
		return nil, err
	}
	licence := v.LicenceVal.Get(ctx)
	reference := now()
	concrete := &LicenceCardConcrete{
		Frame:       frame,
		Title:       get(ctx, v.TitleStr, t(ctx.GetRequest().Context(), "licence.title")),
		Description: v.DescriptionStr.Get(ctx),
		Icon:        v.IconObj,
		Licence:     licence,
		Status:      licence.StatusAt(reference, v.WarnWithin),
		Links:       v.LinksArr.Get(ctx),
	}
	if !licence.Expires.IsZero() {
		concrete.DaysLeft = daysUntil(licence.Expires, reference)
	}
	return concrete, nil
}

// validity is the Valid row's badge: "Until Mar 3, 2027", "Ends Nov 20, 2026 ·
// in 15 days", "Expired Oct 1, 2026" or "No end date".
func (c *LicenceCardConcrete) validity(ctx context.Context) Badge {
	expires := c.Licence.Expires
	switch {
	case expires.IsZero():
		return NewBadge(t(ctx, "licence.no_end"), ToneNeutral)
	case c.Status == LicenceExpired:
		return NewBadge(t(ctx, "licence.expired_on", formatDate(ctx, expires)), ToneDanger)
	case c.Status == LicenceExpiring || (c.Status == LicenceTrial && c.DaysLeft <= 30):
		return NewBadge(t(ctx, "licence.ends", formatDate(ctx, expires), inDays(ctx, c.DaysLeft)), ToneWarning)
	}
	return NewBadge(t(ctx, "licence.until", formatDate(ctx, expires)), ToneSuccess)
}

// activeFeatures counts the licensed features.
func (c *LicenceCardConcrete) activeFeatures() int {
	n := 0
	for _, f := range c.Licence.Features {
		if f.Licensed {
			n++
		}
	}
	return n
}

func (f Feature) state(ctx context.Context) string {
	switch {
	case f.Detail != "":
		return f.Detail
	case f.Count > 0:
		return t(ctx, "licence.feature_count", FormatNumber(float64(f.Count), 0))
	case f.Licensed:
		return t(ctx, "licence.feature_active")
	}
	return t(ctx, "licence.feature_off")
}

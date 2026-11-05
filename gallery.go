// Package gallery is a catalogue of display widgets for Iridium admin panels:
// detail and licence cards, KPI tiles with trends, meters, gauges, status
// boards, uptime trackers, activity feeds, checklists, callouts and more.
//
// Every widget is a real Iridium widget. It embeds widget.WidgetResolvable,
// so it goes in a page's HeaderWidgets or FooterWidgets, takes Label, Hidden,
// Span and their Fn variants, and refuses its routes when hidden. Its data
// is set with a value or with a callback evaluated per request, and it
// resolves and renders through Iridium's registry under the names below, so
// an app can replace a view with bootstrap.OverrideView:
//
//	bootstrap.OverrideView(gallery.ViewLicenceCard, func(c *gallery.LicenceCardConcrete) (templ.Component, error) {
//		return myLicenceCard(c), nil
//	})
//
// The widgets render on the server with no client framework of their own.
// The stylesheet and a small script (copy and reveal buttons) are embedded
// and registered with Iridium's asset system the first time a widget is
// built, so an app has nothing to compile.
package gallery

import (
	"embed"
	"sync"

	"github.com/iridiumgo/iridium/core/asset"
)

// AssetPackage namespaces the gallery's assets: they are served under
// /static/registered/iridium-widget-gallery/.
const AssetPackage = "iridium-widget-gallery"

//go:embed assets/gallery.css assets/gallery.js
var assets embed.FS

var registerAssetsOnce sync.Once

func registerAssets() {
	registerAssetsOnce.Do(func() {
		asset.Register(
			asset.CSS("gallery", assets, "assets/gallery.css").Package(AssetPackage),
			asset.JS("gallery", assets, "assets/gallery.js").Package(AssetPackage).Defer(),
		)
	})
}

// Resolver and view names, one pair per widget, for OverrideResolver and
// OverrideView.
const (
	ResolverInfoCard    = "gallery::resolver:info-card"
	ResolverLicenceCard = "gallery::resolver:licence-card"
	ResolverProfileCard = "gallery::resolver:profile-card"
	ResolverMetrics     = "gallery::resolver:metrics"
	ResolverMeters      = "gallery::resolver:meters"
	ResolverGauges      = "gallery::resolver:gauges"
	ResolverCategoryBar = "gallery::resolver:category-bar"
	ResolverBarList     = "gallery::resolver:bar-list"
	ResolverStatusBoard = "gallery::resolver:status-board"
	ResolverTracker     = "gallery::resolver:tracker"
	ResolverHeatmap     = "gallery::resolver:heatmap"
	ResolverTimeline    = "gallery::resolver:timeline"
	ResolverChecklist   = "gallery::resolver:checklist"
	ResolverStepper     = "gallery::resolver:stepper"
	ResolverCallout     = "gallery::resolver:callout"
	ResolverQuickLinks  = "gallery::resolver:quick-links"
	ResolverEmptyState  = "gallery::resolver:empty-state"

	ViewInfoCard    = "gallery::view:info-card"
	ViewLicenceCard = "gallery::view:licence-card"
	ViewProfileCard = "gallery::view:profile-card"
	ViewMetrics     = "gallery::view:metrics"
	ViewMeters      = "gallery::view:meters"
	ViewGauges      = "gallery::view:gauges"
	ViewCategoryBar = "gallery::view:category-bar"
	ViewBarList     = "gallery::view:bar-list"
	ViewStatusBoard = "gallery::view:status-board"
	ViewTracker     = "gallery::view:tracker"
	ViewHeatmap     = "gallery::view:heatmap"
	ViewTimeline    = "gallery::view:timeline"
	ViewChecklist   = "gallery::view:checklist"
	ViewStepper     = "gallery::view:stepper"
	ViewCallout     = "gallery::view:callout"
	ViewQuickLinks  = "gallery::view:quick-links"
	ViewEmptyState  = "gallery::view:empty-state"
)

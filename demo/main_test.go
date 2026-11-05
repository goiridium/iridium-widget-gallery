package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDemoPagesRender(t *testing.T) {
	mux := newMux()
	pages := map[string][]string{
		"/gallery/overview":   {"metrics", "status-board", "timeline", "meters", "quick-links", "callout"},
		"/gallery/licensing":  {"licence-card", "info-card", "profile-card", "callout"},
		"/gallery/monitoring": {"gauges", "category-bar", "bar-list", "tracker", "heatmap", "empty-state"},
		"/gallery/workflows":  {"stepper", "checklist", "empty-state", "callout"},
	}
	for path, kinds := range pages {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s = %d", path, rec.Code)
			continue
		}
		body := rec.Body.String()
		for _, kind := range kinds {
			if !strings.Contains(body, `data-irwg="`+kind+`"`) {
				t.Errorf("%s has no %s widget", path, kind)
			}
		}
		if strings.Contains(body, "ir-rendering-error") {
			t.Errorf("%s shows a rendering error", path)
		}
	}
	for _, path := range []string{"/gallery/overview/services/widget", "/gallery/monitoring/resources/widget"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("poll route %s = %d", path, rec.Code)
		}
	}
}

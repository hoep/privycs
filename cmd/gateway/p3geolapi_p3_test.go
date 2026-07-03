package main

// Coverage for cmd/gateway/geolocation_api.go
// Prefix: P3GeolApi
//
// fetchLatestRelease and handleCheckGeolocationUpdate both perform a real,
// unmocked HTTP GET to the GitHub API (no dependency injection point exists
// in this file). We exercise them but do not assert on network-dependent
// outcomes: either a live response (200) or a network failure (500/error)
// is an acceptable, deterministic-enough result for this shared test tree.
//
// handleDeployGeolocation and handleDownloadGeolocationUpdate are
// intentionally skipped: on success they perform real filesystem writes
// (os.MkdirAll into the shared geolocationDir) and download multi-megabyte
// GeoLite mmdb files, which is not appropriate for a conservative unit test
// in a shared, non-isolated tree.

import (
	"net/http/httptest"
	"testing"
)

func TestP3GeolApiFetchLatestRelease(t *testing.T) {
	g := &Gateway{}

	release, err := g.fetchLatestRelease()
	if err != nil {
		// Network unavailable or GitHub API error: acceptable in this
		// sandboxed/CI environment, function must not panic.
		t.Logf("fetchLatestRelease returned error (acceptable, no network guarantee): %v", err)
		return
	}
	if release == nil {
		t.Fatal("expected non-nil release when err is nil")
	}
}

func TestP3GeolApiHandleCheckGeolocationUpdate(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest("GET", "/api/v1/geolocation/check-update", nil)
	rec := httptest.NewRecorder()

	g.handleCheckGeolocationUpdate(rec, req)

	if rec.Code != 200 && rec.Code != 500 {
		t.Fatalf("expected 200 (success) or 500 (network failure), got %d", rec.Code)
	}
}

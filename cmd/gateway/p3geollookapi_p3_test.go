package main

// Coverage for cmd/gateway/geolocation_lookup_api.go:
//   PURE: lookupIP
//   HTTP: handleGeolocationLookup, handleBatchGeolocationLookup
//
// Only the branches that do not depend on whether the GeoLite2 database
// happens to be installed on the machine running the tests are
// exercised, to keep the tests deterministic in any environment:
//   - lookupIP: invalid IP address format fails before any file access.
//   - handleGeolocationLookup: missing "ip" query parameter -> 400.
//   - handleBatchGeolocationLookup: malformed JSON body -> 400.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func p3GeolLookApiGateway() *Gateway {
	return &Gateway{}
}

// ---------------------------------------------------------------------------
// lookupIP
// ---------------------------------------------------------------------------

func TestP3GeolLookApiLookupIP_InvalidIP(t *testing.T) {
	g := p3GeolLookApiGateway()

	_, err := g.lookupIP("not-an-ip-address")
	if err == nil {
		t.Fatal("expected error for invalid IP address, got nil")
	}
	if !strings.Contains(err.Error(), "invalid IP address") {
		t.Errorf("unexpected error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// handleGeolocationLookup
// ---------------------------------------------------------------------------

func TestP3GeolLookApiHandleGeolocationLookup_MissingIPParam(t *testing.T) {
	g := p3GeolLookApiGateway()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/geolocation/lookup", nil)
	w := httptest.NewRecorder()

	g.handleGeolocationLookup(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 when ip param missing, got %d body=%s", w.Code, w.Body.String())
	}

	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if success, _ := body["success"].(bool); success {
		t.Errorf("expected success=false, got %v", body["success"])
	}
}

// ---------------------------------------------------------------------------
// handleBatchGeolocationLookup
// ---------------------------------------------------------------------------

func TestP3GeolLookApiHandleBatchGeolocationLookup_BadJSON(t *testing.T) {
	g := p3GeolLookApiGateway()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/geolocation/batch", strings.NewReader(`{not-json`))
	w := httptest.NewRecorder()

	g.handleBatchGeolocationLookup(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for malformed JSON, got %d body=%s", w.Code, w.Body.String())
	}

	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if success, _ := body["success"].(bool); success {
		t.Errorf("expected success=false, got %v", body["success"])
	}
}

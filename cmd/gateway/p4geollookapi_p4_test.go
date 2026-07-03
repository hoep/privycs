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

func p4GeolLookApiGateway() *Gateway {
	return &Gateway{}
}

// ---------------------------------------------------------------------------
// lookupIP
// ---------------------------------------------------------------------------

func TestP4GeolLookApiLookupIP_InvalidIPReturnsError(t *testing.T) {
	g := p4GeolLookApiGateway()

	_, err := g.lookupIP("definitely-not-an-ip")
	if err == nil {
		t.Fatal("expected error for invalid IP address, got nil")
	}
	if !strings.Contains(err.Error(), "invalid IP address") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestP4GeolLookApiLookupIP_EmptyStringReturnsError(t *testing.T) {
	g := p4GeolLookApiGateway()

	_, err := g.lookupIP("")
	if err == nil {
		t.Fatal("expected error for empty IP address, got nil")
	}
}

// ---------------------------------------------------------------------------
// handleGeolocationLookup
// ---------------------------------------------------------------------------

func TestP4GeolLookApiHandleGeolocationLookup_MissingIPParamReturns400(t *testing.T) {
	g := p4GeolLookApiGateway()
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

func TestP4GeolLookApiHandleBatchGeolocationLookup_BadJSONReturns400(t *testing.T) {
	g := p4GeolLookApiGateway()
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

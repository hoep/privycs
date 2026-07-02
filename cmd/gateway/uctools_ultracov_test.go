package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// UcToolsDecodeCloudResp decodes a CloudIPRangeResponse from the recorder body,
// failing the test on invalid JSON. Shared by the curated-list handler tests.
func UcToolsDecodeCloudResp(t *testing.T, body []byte) CloudIPRangeResponse {
	t.Helper()
	var resp CloudIPRangeResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("response not valid JSON: %v\nbody=%s", err, string(body))
	}
	return resp
}

// TestUcToolsContainsM365 exercises the pure containsM365 helper on hit, miss
// and empty-slice inputs.
func TestUcToolsContainsM365(t *testing.T) {
	slice := []string{"13.107.6.152/31", "13.107.18.10/31", "2603:1006::/48"}

	if !containsM365(slice, "13.107.18.10/31") {
		t.Error("expected containsM365 to find an existing IPv4 CIDR")
	}
	if !containsM365(slice, "2603:1006::/48") {
		t.Error("expected containsM365 to find an existing IPv6 CIDR")
	}
	if containsM365(slice, "10.0.0.0/8") {
		t.Error("expected containsM365 to report a missing value as absent")
	}
	if containsM365(nil, "anything") {
		t.Error("expected containsM365 on nil slice to be false")
	}
	if containsM365([]string{}, "") {
		t.Error("expected containsM365 on empty slice to be false")
	}
}

// TestUcToolsAkamaiIPRanges verifies the fully-static Akamai handler returns a
// well-formed, self-consistent response without any network dependency.
func TestUcToolsAkamaiIPRanges(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest("GET", "/api/v1/tools/cloud-ips/akamai", nil)
	rec := httptest.NewRecorder()

	g.HandleAkamaiIPRanges(rec, req)

	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected JSON content type, got %q", ct)
	}

	resp := UcToolsDecodeCloudResp(t, rec.Body.Bytes())
	if !resp.Success {
		t.Error("expected success=true")
	}
	if resp.Provider != "akamai" {
		t.Errorf("expected provider akamai, got %q", resp.Provider)
	}
	if len(resp.IPv4CIDRs) == 0 || len(resp.IPv6CIDRs) == 0 {
		t.Errorf("expected non-empty curated IPv4 and IPv6 lists, got %d/%d",
			len(resp.IPv4CIDRs), len(resp.IPv6CIDRs))
	}
	if want := len(resp.IPv4CIDRs) + len(resp.IPv6CIDRs); resp.Count != want {
		t.Errorf("count %d does not match total CIDRs %d", resp.Count, want)
	}
	if resp.FetchedAt == "" {
		t.Error("expected fetched_at timestamp")
	}
}

// TestUcToolsAppleIPRanges verifies the fully-static Apple handler.
func TestUcToolsAppleIPRanges(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest("GET", "/api/v1/tools/cloud-ips/apple", nil)
	rec := httptest.NewRecorder()

	g.HandleAppleIPRanges(rec, req)

	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	resp := UcToolsDecodeCloudResp(t, rec.Body.Bytes())
	if !resp.Success {
		t.Error("expected success=true")
	}
	if resp.Provider != "apple" {
		t.Errorf("expected provider apple, got %q", resp.Provider)
	}
	if want := len(resp.IPv4CIDRs) + len(resp.IPv6CIDRs); resp.Count != want {
		t.Errorf("count %d does not match total CIDRs %d", resp.Count, want)
	}
	// The legacy Apple /8 block must be present in the curated list.
	if !containsM365(resp.IPv4CIDRs, "17.0.0.0/8") {
		t.Errorf("expected Apple 17.0.0.0/8 in curated list, got %v", resp.IPv4CIDRs)
	}
}

// TestUcToolsM365EndpointsByServiceInvalid exercises the input-validation
// branch: an unknown service name must yield 400 before any upstream fetch.
func TestUcToolsM365EndpointsByServiceInvalid(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest("GET", "/api/v1/tools/m365-endpoints/bogus", nil)
	req = mux.SetURLVars(req, map[string]string{"service": "bogus"})
	rec := httptest.NewRecorder()

	g.HandleM365EndpointsByService(rec, req)

	if rec.Code != 400 {
		t.Fatalf("expected 400 for invalid service, got %d body=%s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected JSON content type, got %q", ct)
	}

	var resp struct {
		Success bool   `json:"success"`
		Error   string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response not valid JSON: %v\nbody=%s", err, rec.Body.String())
	}
	if resp.Success {
		t.Error("expected success=false for invalid service")
	}
	if resp.Error == "" {
		t.Error("expected an error message for invalid service")
	}
}

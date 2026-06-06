package main

// Characterization (behavior-pinning) tests for cmd/gateway/tools_api_routes.go.
//
// Purpose: build a refactor safety net by pinning the CURRENT observable
// behavior (HTTP status code + key response-body facts) of the handlers
// DEFINED in tools_api_routes.go.
//
// IMPORTANT DATA-SOURCE NOTE (read before extending):
//
// Every handler in tools_api_routes.go obtains its data either from
//   (c) a LIVE outbound HTTP fetch to a third-party API
//       (endpoints.office.com, ip-ranges.amazonaws.com, gstatic.com,
//        cloudflare.com, zoom.us, api.github.com, githubusercontent.com,
//        api.fastly.com), or
//   (b) a HARDCODED in-memory CIDR list (Akamai, Apple).
//
// NONE of these handlers read the database (no repository.NewXxx, no
// g.dbManager) and NONE read in-memory Gateway state (no g.agents/caches).
// They never dereference the receiver `g` at all. Therefore:
//   * NO go-sqlmock is used in this file (there is no DB to mock).
//   * The Gateway is built as a bare zero-value &Gateway{}; that is
//     sufficient because the handlers do not touch any of its fields.
//
// Characterizable IN-PROCESS (no network) and pinned below:
//   * HandleM365EndpointsByService -- the invalid-service guard returns 400
//     BEFORE any network call (only reachable validation branch).
//   * HandleAkamaiIPRanges         -- returns a hardcoded list, 200.
//   * HandleAppleIPRanges          -- returns a hardcoded list, 200.
//   * containsM365                 -- pure helper.
//
// NOT characterizable in-process (would issue a real outbound request on the
// first reachable line, so they are intentionally NOT invoked here):
//   HandleM365Endpoints (happy path), HandleAWSIPRanges,
//   HandleAWSIPRangesByService, HandleGoogleIPRanges,
//   HandleCloudflareIPRanges, HandleZoomIPRanges, HandleGitHubIPRanges,
//   HandleNetflixIPRanges, HandleFastlyIPRanges. These have no in-process
//   guard/validation branch ahead of the network fetch, so their happy and
//   error paths are exercisable only with network fakery (httptest server +
//   URL injection), which the production code does not currently allow
//   (the target URLs are hardcoded inside each handler).

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// newToolsAPITestGateway builds a minimal Gateway for the tools handlers.
//
// The handlers in tools_api_routes.go never dereference the receiver, so a
// bare zero-value is sufficient and no DB / sqlmock is required. The helper is
// uniquely named to avoid collisions with sibling test files in package main.
func newToolsAPITestGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{}
}

// ---------------------------------------------------------------------------
// HandleM365EndpointsByService -- invalid-service guard (400, no network)
// ---------------------------------------------------------------------------

func TestToolsAPI_M365ByService_InvalidService_Returns400(t *testing.T) {
	g := newToolsAPITestGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/m365-endpoints/bogus", nil)
	req = mux.SetURLVars(req, map[string]string{"service": "bogus"})
	w := httptest.NewRecorder()

	g.HandleM365EndpointsByService(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d (body=%s)", http.StatusBadRequest, w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", ct)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response body is not valid JSON: %v (body=%s)", err, w.Body.String())
	}
	if success, _ := resp["success"].(bool); success {
		t.Errorf("expected success=false, got success=%v", resp["success"])
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("Invalid service")) {
		t.Errorf("expected error message to contain %q, got %s", "Invalid service", w.Body.String())
	}
	// Pin that the offending service value is echoed back in the message.
	if !bytes.Contains(w.Body.Bytes(), []byte("bogus")) {
		t.Errorf("expected error message to echo the bad service value, got %s", w.Body.String())
	}
}

// The guard lowercases the path var before validating; pin that an uppercase
// invalid value is also rejected (i.e. case-folding does not turn it valid).
func TestToolsAPI_M365ByService_InvalidService_UppercaseAlsoRejected(t *testing.T) {
	g := newToolsAPITestGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/m365-endpoints/NOPE", nil)
	req = mux.SetURLVars(req, map[string]string{"service": "NOPE"})
	w := httptest.NewRecorder()

	g.HandleM365EndpointsByService(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d for uppercase invalid service, got %d (body=%s)", http.StatusBadRequest, w.Code, w.Body.String())
	}
	// The error message lowercases the echoed value (vars are ToLower'd first).
	if !bytes.Contains(w.Body.Bytes(), []byte("nope")) {
		t.Errorf("expected lowercased echoed service value %q in message, got %s", "nope", w.Body.String())
	}
}

// Empty service path var is also invalid and must 400 (no network reached).
func TestToolsAPI_M365ByService_EmptyService_Returns400(t *testing.T) {
	g := newToolsAPITestGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/m365-endpoints/", nil)
	req = mux.SetURLVars(req, map[string]string{"service": ""})
	w := httptest.NewRecorder()

	g.HandleM365EndpointsByService(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d for empty service, got %d (body=%s)", http.StatusBadRequest, w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleAkamaiIPRanges -- hardcoded list, fully in-process (200)
// ---------------------------------------------------------------------------

func TestToolsAPI_Akamai_HappyPath_Returns200(t *testing.T) {
	g := newToolsAPITestGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/akamai", nil)
	w := httptest.NewRecorder()

	g.HandleAkamaiIPRanges(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d (body=%s)", http.StatusOK, w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", ct)
	}

	var resp CloudIPRangeResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response body is not a CloudIPRangeResponse: %v (body=%s)", err, w.Body.String())
	}
	if !resp.Success {
		t.Errorf("expected success=true, got false")
	}
	if resp.Provider != "akamai" {
		t.Errorf("expected provider=akamai, got %q", resp.Provider)
	}
	if resp.Service != "Site Shield (curated)" {
		t.Errorf("expected service=%q, got %q", "Site Shield (curated)", resp.Service)
	}
	// Pin the exact hardcoded counts (34 IPv4 + 10 IPv6 = 44).
	if len(resp.IPv4CIDRs) != 34 {
		t.Errorf("expected 34 IPv4 CIDRs, got %d", len(resp.IPv4CIDRs))
	}
	if len(resp.IPv6CIDRs) != 10 {
		t.Errorf("expected 10 IPv6 CIDRs, got %d", len(resp.IPv6CIDRs))
	}
	if resp.Count != 44 {
		t.Errorf("expected Count=44, got %d", resp.Count)
	}
	if resp.Count != len(resp.IPv4CIDRs)+len(resp.IPv6CIDRs) {
		t.Errorf("Count (%d) != len(ipv4)+len(ipv6) (%d)", resp.Count, len(resp.IPv4CIDRs)+len(resp.IPv6CIDRs))
	}
	// Pin a representative known CIDR from the curated list.
	if !bytes.Contains(w.Body.Bytes(), []byte("23.0.0.0/12")) {
		t.Errorf("expected body to contain known akamai CIDR 23.0.0.0/12, got %s", w.Body.String())
	}
	if resp.FetchedAt == "" {
		t.Errorf("expected non-empty fetched_at timestamp")
	}
}

// ---------------------------------------------------------------------------
// HandleAppleIPRanges -- hardcoded list, fully in-process (200)
// ---------------------------------------------------------------------------

func TestToolsAPI_Apple_HappyPath_Returns200(t *testing.T) {
	g := newToolsAPITestGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips/apple", nil)
	w := httptest.NewRecorder()

	g.HandleAppleIPRanges(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d (body=%s)", http.StatusOK, w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %q", ct)
	}

	var resp CloudIPRangeResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response body is not a CloudIPRangeResponse: %v (body=%s)", err, w.Body.String())
	}
	if !resp.Success {
		t.Errorf("expected success=true, got false")
	}
	if resp.Provider != "apple" {
		t.Errorf("expected provider=apple, got %q", resp.Provider)
	}
	if resp.Service != "Apple CDN (curated)" {
		t.Errorf("expected service=%q, got %q", "Apple CDN (curated)", resp.Service)
	}
	// Pin the exact hardcoded counts (10 IPv4 + 4 IPv6 = 14).
	if len(resp.IPv4CIDRs) != 10 {
		t.Errorf("expected 10 IPv4 CIDRs, got %d", len(resp.IPv4CIDRs))
	}
	if len(resp.IPv6CIDRs) != 4 {
		t.Errorf("expected 4 IPv6 CIDRs, got %d", len(resp.IPv6CIDRs))
	}
	if resp.Count != 14 {
		t.Errorf("expected Count=14, got %d", resp.Count)
	}
	if resp.Count != len(resp.IPv4CIDRs)+len(resp.IPv6CIDRs) {
		t.Errorf("Count (%d) != len(ipv4)+len(ipv6) (%d)", resp.Count, len(resp.IPv4CIDRs)+len(resp.IPv6CIDRs))
	}
	// Pin the well-known Apple /8 block.
	if !bytes.Contains(w.Body.Bytes(), []byte("17.0.0.0/8")) {
		t.Errorf("expected body to contain known apple CIDR 17.0.0.0/8, got %s", w.Body.String())
	}
	if resp.FetchedAt == "" {
		t.Errorf("expected non-empty fetched_at timestamp")
	}
}

// ---------------------------------------------------------------------------
// containsM365 -- pure helper used by the M365 aggregation handlers
// ---------------------------------------------------------------------------

func TestToolsAPI_ContainsM365(t *testing.T) {
	cases := []struct {
		name  string
		slice []string
		val   string
		want  bool
	}{
		{"present", []string{"a", "b", "c"}, "b", true},
		{"absent", []string{"a", "b", "c"}, "z", false},
		{"empty-slice", []string{}, "a", false},
		{"nil-slice", nil, "a", false},
		{"exact-match-only", []string{"10.0.0.0/8"}, "10.0.0.0", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := containsM365(tc.slice, tc.val); got != tc.want {
				t.Errorf("containsM365(%v, %q) = %v, want %v", tc.slice, tc.val, got, tc.want)
			}
		})
	}
}

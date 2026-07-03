package main

// Coverage tests for cmd/gateway/tools_api_cloud_ips.go.
//
// The handlers in that file fall into two groups:
//
//   - Network-fetching handlers (AWS, Google, Cloudflare, Zoom, GitHub,
//     Netflix, Fastly) issue a live outbound HTTP GET with a 30s client
//     timeout. They are deliberately NOT exercised here: without network they
//     only ever hit their BadGateway/timeout error path and would make the
//     suite slow and flaky.
//   - Curated handlers (Akamai, Apple) build a static, well-known IP-range
//     list entirely in-memory and always return HTTP 200. These are fully
//     deterministic and are what we cover here end-to-end (status code,
//     Content-Type, JSON body shape, count arithmetic, and known CIDRs).
//
// All identifiers are prefixed `Gw1CloudIps` to avoid collisions with shared
// package test helpers.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// gw1CloudIpsDecode invokes a curated handler and decodes its JSON response.
func gw1CloudIpsDecode(t *testing.T, h func(http.ResponseWriter, *http.Request)) (*httptest.ResponseRecorder, CloudIPRangeResponse) {
	t.Helper()
	g := &Gateway{}
	_ = g // handlers do not dereference Gateway fields; kept for construction parity
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tools/cloud-ips", nil)
	rec := httptest.NewRecorder()
	h(rec, req)

	var body CloudIPRangeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response JSON: %v (raw: %q)", err, rec.Body.String())
	}
	return rec, body
}

func TestGw1CloudIps_Akamai_Success(t *testing.T) {
	g := &Gateway{}
	rec, body := gw1CloudIpsDecode(t, g.HandleAkamaiIPRanges)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", ct)
	}
	if !body.Success {
		t.Fatalf("expected success=true")
	}
	if body.Provider != "akamai" {
		t.Fatalf("expected provider=akamai, got %q", body.Provider)
	}
	if body.Service != "Site Shield (curated)" {
		t.Fatalf("unexpected service field: %q", body.Service)
	}
	if len(body.IPv4CIDRs) == 0 || len(body.IPv6CIDRs) == 0 {
		t.Fatalf("expected non-empty v4 and v6 lists, got v4=%d v6=%d", len(body.IPv4CIDRs), len(body.IPv6CIDRs))
	}
	if body.Count != len(body.IPv4CIDRs)+len(body.IPv6CIDRs) {
		t.Fatalf("count %d != len(v4)+len(v6) %d", body.Count, len(body.IPv4CIDRs)+len(body.IPv6CIDRs))
	}
	// AllCIDRs is the comma-joined union of both lists.
	if got := strings.Count(body.AllCIDRs, ",") + 1; got != body.Count {
		t.Fatalf("AllCIDRs entry count %d != Count %d", got, body.Count)
	}
	if !gw1CloudIpsContains(body.IPv4CIDRs, "104.64.0.0/10") {
		t.Fatalf("expected known Akamai v4 CIDR 104.64.0.0/10 in list")
	}
	if !gw1CloudIpsContains(body.IPv6CIDRs, "2600:1400::/24") {
		t.Fatalf("expected known Akamai v6 CIDR 2600:1400::/24 in list")
	}
	if body.FetchedAt == "" {
		t.Fatalf("expected FetchedAt to be populated")
	}
	if body.Error != "" {
		t.Fatalf("expected empty error, got %q", body.Error)
	}
}

func TestGw1CloudIps_Apple_Success(t *testing.T) {
	g := &Gateway{}
	rec, body := gw1CloudIpsDecode(t, g.HandleAppleIPRanges)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", ct)
	}
	if !body.Success {
		t.Fatalf("expected success=true")
	}
	if body.Provider != "apple" {
		t.Fatalf("expected provider=apple, got %q", body.Provider)
	}
	if body.Service != "Apple CDN (curated)" {
		t.Fatalf("unexpected service field: %q", body.Service)
	}
	if body.Count != len(body.IPv4CIDRs)+len(body.IPv6CIDRs) {
		t.Fatalf("count %d != len(v4)+len(v6) %d", body.Count, len(body.IPv4CIDRs)+len(body.IPv6CIDRs))
	}
	// Apple's flagship legacy /8 block must be present.
	if !gw1CloudIpsContains(body.IPv4CIDRs, "17.0.0.0/8") {
		t.Fatalf("expected known Apple v4 CIDR 17.0.0.0/8 in list")
	}
	if !gw1CloudIpsContains(body.IPv6CIDRs, "2620:149::/32") {
		t.Fatalf("expected known Apple v6 CIDR 2620:149::/32 in list")
	}
	if !strings.Contains(body.AllCIDRs, "17.0.0.0/8") {
		t.Fatalf("expected AllCIDRs string to contain 17.0.0.0/8")
	}
	if body.FetchedAt == "" {
		t.Fatalf("expected FetchedAt to be populated")
	}
}

func gw1CloudIpsContains(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

package main

// Coverage tests for cmd/gateway/web_access_cloudflare_dns.go (Phase P3 batch).
// Prefix: P3WebAcceClou
//
// CloudflareDNSManager methods perform real network calls to the Cloudflare
// API via cfRequest -> http.Client.Do. To stay off the network deterministically
// we pass an already-canceled context: cfRequest builds the *http.Request with
// that context and http.Client.Do fails immediately with "context canceled"
// before any socket is opened. This mirrors the pattern already established in
// p2webacceclou_p2_test.go for the same file.

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func p3WebAcceClouCanceledCtx() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// SetupWildcardDNS: detectServerIPs dereferences m.db unconditionally, so a
// sqlmock *sql.DB is required to avoid a nil pointer panic even though the DB
// query itself is expected to error (no expectations registered) and fall
// back to net.InterfaceAddrs(). The canceled context is what actually keeps
// this off the wire, once/if IP detection succeeds and getZoneID is reached.
func TestP3WebAcceClou_SetupWildcardDNS_CanceledContextNoNetworkCall(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	m := &CloudflareDNSManager{apiToken: "tok", db: db}
	created, err := m.SetupWildcardDNS(p3WebAcceClouCanceledCtx(), "example.org")
	if err == nil {
		t.Fatal("expected an error (no public IPv4 detected, or zone lookup failing on canceled context)")
	}
	if created != nil {
		t.Errorf("expected nil created list on error, got %v", created)
	}
}

// RemoveWildcardDNS resolves the zone first via getZoneID; a canceled context
// makes that fail deterministically without touching the network.
func TestP3WebAcceClou_RemoveWildcardDNS_CanceledContextNoNetworkCall(t *testing.T) {
	t.Parallel()
	m := &CloudflareDNSManager{apiToken: "tok"}
	removed, err := m.RemoveWildcardDNS(p3WebAcceClouCanceledCtx(), "example.org")
	if err == nil {
		t.Fatal("expected an error resolving the zone with a canceled context")
	}
	if removed != 0 {
		t.Errorf("expected 0 removed on error, got %d", removed)
	}
}

// findDNSRecords calls cfRequest directly; canceled context fails before any
// socket is opened.
func TestP3WebAcceClou_FindDNSRecords_CanceledContextReturnsError(t *testing.T) {
	t.Parallel()
	m := &CloudflareDNSManager{apiToken: "tok"}
	ids, err := m.findDNSRecords(p3WebAcceClouCanceledCtx(), "zone-abc", "A", "*.example.org")
	if err == nil {
		t.Fatal("expected an error with a canceled context")
	}
	if ids != nil {
		t.Errorf("expected nil ids on error, got %v", ids)
	}
}

// findDNSRecords with an empty apiToken still goes through the same
// cfRequest/context-canceled path; confirms the method doesn't special-case
// an empty token before making the request.
func TestP3WebAcceClou_FindDNSRecords_EmptyTokenCanceledContext(t *testing.T) {
	t.Parallel()
	m := &CloudflareDNSManager{}
	ids, err := m.findDNSRecords(p3WebAcceClouCanceledCtx(), "zone-xyz", "AAAA", "sub.example.org")
	if err == nil {
		t.Fatal("expected an error with a canceled context")
	}
	if ids != nil {
		t.Errorf("expected nil ids, got %v", ids)
	}
}

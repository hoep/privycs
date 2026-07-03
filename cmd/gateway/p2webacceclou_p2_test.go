package main

// Coverage tests for cmd/gateway/web_access_cloudflare_dns.go (Phase P2 batch).
// Prefix: P2WebAcceClou
//
// CloudflareDNSManager methods perform real network calls out to the
// Cloudflare API (via cfRequest -> http.Client.Do). We avoid the network
// entirely by using an already-canceled context for every entry point:
// cfRequest builds the *http.Request with that context, and
// http.Client.Do fails immediately with "context canceled" before any
// socket is opened -- deterministic and network-free regardless of the
// host's real network interfaces (this shared dev box has a real public
// IP, so we cannot rely on "no public IPv4 detected" to short-circuit
// SetupWildcardDNS; the canceled context is what keeps every test off
// the wire here).

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func p2WebAcceClouCanceledCtx() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func TestP2WebAcceClou_GetZoneID_CanceledContextErrors(t *testing.T) {
	t.Parallel()
	m := &CloudflareDNSManager{apiToken: "test-token"}
	_, err := m.getZoneID(p2WebAcceClouCanceledCtx(), "example.com")
	if err == nil {
		t.Fatal("expected an error with a canceled context")
	}
}

func TestP2WebAcceClou_UpsertDNSRecord_CanceledContextErrors(t *testing.T) {
	t.Parallel()
	m := &CloudflareDNSManager{apiToken: "test-token"}
	err := m.upsertDNSRecord(p2WebAcceClouCanceledCtx(), "zone123", "A", "*.example.com", "1.2.3.4")
	if err == nil {
		t.Fatal("expected an error with a canceled context")
	}
}

func TestP2WebAcceClou_FindDNSRecords_CanceledContextErrors(t *testing.T) {
	t.Parallel()
	m := &CloudflareDNSManager{apiToken: "test-token"}
	ids, err := m.findDNSRecords(p2WebAcceClouCanceledCtx(), "zone123", "A", "*.example.com")
	if err == nil {
		t.Fatal("expected an error with a canceled context")
	}
	if ids != nil {
		t.Errorf("expected nil ids on error, got %v", ids)
	}
}

func TestP2WebAcceClou_DeleteDNSRecord_CanceledContextErrors(t *testing.T) {
	t.Parallel()
	m := &CloudflareDNSManager{apiToken: "test-token"}
	err := m.deleteDNSRecord(p2WebAcceClouCanceledCtx(), "zone123", "record123")
	if err == nil {
		t.Fatal("expected an error with a canceled context")
	}
}

// detectServerIPs (the first step inside SetupWildcardDNS) dereferences
// m.db unconditionally, so a sqlmock *sql.DB is required to avoid a nil
// pointer panic even though we expect the DB query itself to error out
// (no expectations registered) and fall back to net.InterfaceAddrs().
// The canceled ctx we pass in is what actually keeps this test off the
// network: it is threaded through to getZoneID, which is called right
// after IP detection succeeds.
func TestP2WebAcceClou_SetupWildcardDNS_CanceledContextErrorsBeforeNetwork(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	m := &CloudflareDNSManager{apiToken: "test-token", db: db}
	created, err := m.SetupWildcardDNS(p2WebAcceClouCanceledCtx(), "example.com")
	if err == nil {
		t.Fatal("expected an error (either no public IPv4 detected, or zone lookup failing on the canceled context)")
	}
	if created != nil {
		t.Errorf("expected nil created list on error, got %v", created)
	}
}

func TestP2WebAcceClou_RemoveWildcardDNS_CanceledContextErrorsBeforeNetwork(t *testing.T) {
	t.Parallel()
	m := &CloudflareDNSManager{apiToken: "test-token"}
	removed, err := m.RemoveWildcardDNS(p2WebAcceClouCanceledCtx(), "example.com")
	if err == nil {
		t.Fatal("expected an error resolving the zone with a canceled context")
	}
	if removed != 0 {
		t.Errorf("expected 0 removed on error, got %d", removed)
	}
}

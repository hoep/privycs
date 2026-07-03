package main

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// d1DireHealChecMockDB returns a fresh *sql.DB backed by sqlmock with no
// expectations registered, so any query issued against it errors.
func d1DireHealChecMockDB(t *testing.T) *sql.DB {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestD1DireHealChec_getWireGuardExits_dbError(t *testing.T) {
	dhc := &DirectHealthChecker{db: d1DireHealChecMockDB(t)}

	exits, err := dhc.getWireGuardExits(context.Background())
	if err == nil {
		t.Fatalf("expected error from ListWireGuardExitsRows DB failure")
	}
	if exits != nil {
		t.Fatalf("expected nil exits on error, got %+v", exits)
	}
}

func TestD1DireHealChec_getOpenVPNExits_dbError(t *testing.T) {
	dhc := &DirectHealthChecker{db: d1DireHealChecMockDB(t)}

	exits, err := dhc.getOpenVPNExits(context.Background())
	if err == nil {
		t.Fatalf("expected error from ListOpenVPNExitsRows DB failure")
	}
	if exits != nil {
		t.Fatalf("expected nil exits on error, got %+v", exits)
	}
}

func TestD1DireHealChec_getIPSecExits_dbError(t *testing.T) {
	dhc := &DirectHealthChecker{db: d1DireHealChecMockDB(t)}

	exits, err := dhc.getIPSecExits(context.Background())
	if err == nil {
		t.Fatalf("expected error from ListIPSecExitsRows DB failure")
	}
	if exits != nil {
		t.Fatalf("expected nil exits on error, got %+v", exits)
	}
}

func TestD1DireHealChec_updateExitHealth_allTypesNoPanic(t *testing.T) {
	dhc := &DirectHealthChecker{db: d1DireHealChecMockDB(t)}

	// Errors from the underlying UPDATE statements are logged and swallowed;
	// this just exercises all three switch branches without panicking.
	dhc.updateExitHealth(ExitHealth{ID: 1, PeerName: "wg-peer", ExitType: "wireguard"}, "healthy", true)
	dhc.updateExitHealth(ExitHealth{ID: 2, PeerName: "ipsec-exit", ExitType: "ipsec"}, "offline", false)
	dhc.updateExitHealth(ExitHealth{ID: 3, PeerName: "ovpn-exit", ExitType: "openvpn"}, "healthy", true)
}

func TestD1DireHealChec_GetHealthStats_dbErrorZeroValues(t *testing.T) {
	dhc := &DirectHealthChecker{db: d1DireHealChecMockDB(t)}

	wgHealthy, wgOffline, ovpnHealthy, ovpnOffline, ipsecHealthy, ipsecOffline := dhc.GetHealthStats()

	if wgHealthy != 0 || wgOffline != 0 || ovpnHealthy != 0 || ovpnOffline != 0 || ipsecHealthy != 0 || ipsecOffline != 0 {
		t.Fatalf("expected all-zero stats on DB error, got wg=%d/%d ovpn=%d/%d ipsec=%d/%d",
			wgHealthy, wgOffline, ovpnHealthy, ovpnOffline, ipsecHealthy, ipsecOffline)
	}
}

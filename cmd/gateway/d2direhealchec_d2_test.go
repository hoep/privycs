package main

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// D2DireHealChec_newChecker builds a *DirectHealthChecker backed by a
// sqlmock DB with no expectations registered, so the first query issued by
// any DB-backed method under test fails and the documented error-handling
// path executes.
func D2DireHealChec_newChecker(t *testing.T) *DirectHealthChecker {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewDirectHealthChecker(db, time.Minute)
}

func TestD2DireHealChec_GetWireGuardExits_DBError(t *testing.T) {
	dhc := D2DireHealChec_newChecker(t)
	ctx := context.Background()

	exits, err := dhc.getWireGuardExits(ctx)
	if err == nil {
		t.Fatal("expected error when the WireGuard exits query fails against the unmocked DB")
	}
	if exits != nil {
		t.Fatalf("expected nil exits, got %v", exits)
	}
}

func TestD2DireHealChec_GetOpenVPNExits_DBError(t *testing.T) {
	dhc := D2DireHealChec_newChecker(t)
	ctx := context.Background()

	exits, err := dhc.getOpenVPNExits(ctx)
	if err == nil {
		t.Fatal("expected error when the OpenVPN exits query fails against the unmocked DB")
	}
	if exits != nil {
		t.Fatalf("expected nil exits, got %v", exits)
	}
}

func TestD2DireHealChec_GetIPSecExits_DBError(t *testing.T) {
	dhc := D2DireHealChec_newChecker(t)
	ctx := context.Background()

	exits, err := dhc.getIPSecExits(ctx)
	if err == nil {
		t.Fatal("expected error when the IPSec exits query fails against the unmocked DB")
	}
	if exits != nil {
		t.Fatalf("expected nil exits, got %v", exits)
	}
}

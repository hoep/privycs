package main

// Tests for cmd/gateway/unified_routing_exits.go
//
// Strategy: build a *UnifiedRoutingEngine with a fresh sqlmock *sql.DB that
// has no expectations registered, so every query errors and each function
// returns its documented error.

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func D1UnifRoutExit_newEngine(t *testing.T) *UnifiedRoutingEngine {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewUnifiedRoutingEngine(func() *sql.DB { return db })
}

func TestD1UnifRoutExit_GetOpenVPNExitDetails_DBError(t *testing.T) {
	t.Parallel()
	e := D1UnifRoutExit_newEngine(t)
	ctx := context.Background()
	exit, err := e.getOpenVPNExitDetails(ctx, 1, "direct lookup")
	if err == nil {
		t.Fatal("expected error from DB with no expectations registered")
	}
	if exit != nil {
		t.Errorf("expected nil exit on error, got %+v", exit)
	}
}

func TestD1UnifRoutExit_GetAllWireGuardExitsForUI_DBError(t *testing.T) {
	t.Parallel()
	e := D1UnifRoutExit_newEngine(t)
	ctx := context.Background()
	exits, err := e.getAllWireGuardExitsForUI(ctx, "agent-1")
	if err == nil {
		t.Fatal("expected error from DB with no expectations registered")
	}
	if exits != nil {
		t.Errorf("expected nil exits on error, got %+v", exits)
	}
}

func TestD1UnifRoutExit_GetAllOpenVPNExitsForUI_DBError(t *testing.T) {
	t.Parallel()
	e := D1UnifRoutExit_newEngine(t)
	ctx := context.Background()
	exits, err := e.getAllOpenVPNExitsForUI(ctx, "agent-1")
	if err == nil {
		t.Fatal("expected error from DB with no expectations registered")
	}
	if exits != nil {
		t.Errorf("expected nil exits on error, got %+v", exits)
	}
}

func TestD1UnifRoutExit_FindOpenVPNExitByCountry_DBError(t *testing.T) {
	t.Parallel()
	e := D1UnifRoutExit_newEngine(t)
	ctx := context.Background()
	exit, err := e.findOpenVPNExitByCountry(ctx, "agent-1", "DE")
	if err == nil {
		t.Fatal("expected error from DB with no expectations registered")
	}
	if exit != nil {
		t.Errorf("expected nil exit on error, got %+v", exit)
	}
}

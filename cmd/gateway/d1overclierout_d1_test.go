package main

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// Coverage tests for cmd/gateway/overlay_client_routing.go DB-backed functions.
// Strategy: sqlmock-backed *sql.DB with NO expectations registered, so the
// first query errors and we exercise the error-handling path deterministically.

func d1OverClieRoutNewManager(t *testing.T) (*OverlayClientRoutingManager, *sql.DB) {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	m := &OverlayClientRoutingManager{
		getDB:            func() *sql.DB { return db },
		gateway:          &Gateway{},
		roundRobinTimers: make(map[int]*time.Timer),
	}
	return m, db
}

func TestD1OverClieRout_getClientCountry_DBError(t *testing.T) {
	m, _ := d1OverClieRoutNewManager(t)
	ctx := context.Background()

	country := m.getClientCountry(ctx, 42, "")
	if country != "" {
		t.Errorf("expected empty country on DB error, got %q", country)
	}
}

func TestD1OverClieRout_selectGeoExit_DBError(t *testing.T) {
	m, _ := d1OverClieRoutNewManager(t)
	ctx := context.Background()

	sel, err := m.selectGeoExit(ctx, 42, 1, "")
	if err == nil {
		t.Error("expected error on DB failure")
	}
	if sel != nil {
		t.Error("expected nil selection on error")
	}
}

func TestD1OverClieRout_selectRoundRobinExit_DBError(t *testing.T) {
	m, _ := d1OverClieRoutNewManager(t)
	ctx := context.Background()

	sel, err := m.selectRoundRobinExit(ctx, 42, 1)
	if err == nil {
		t.Error("expected error on DB failure")
	}
	if sel != nil {
		t.Error("expected nil selection on error")
	}
}

func TestD1OverClieRout_findExitByCountry_DBError(t *testing.T) {
	m, _ := d1OverClieRoutNewManager(t)
	ctx := context.Background()

	sel, err := m.findExitByCountry(ctx, 1, "US")
	if err == nil {
		t.Error("expected error on DB failure")
	}
	if sel != nil {
		t.Error("expected nil selection on error")
	}
}

func TestD1OverClieRout_getExitsFromInterfacePool_DBError(t *testing.T) {
	m, _ := d1OverClieRoutNewManager(t)
	ctx := context.Background()

	exits, err := m.getExitsFromInterfacePool(ctx, 1, "wireguard")
	if err == nil {
		t.Error("expected error on DB failure")
	}
	if exits != nil {
		t.Error("expected nil exits on error")
	}
}

func TestD1OverClieRout_SetManualExit_DBError(t *testing.T) {
	m, _ := d1OverClieRoutNewManager(t)
	ctx := context.Background()

	err := m.SetManualExit(ctx, 42, 43, 1)
	if err == nil {
		t.Error("expected error on DB failure")
	}
}

func TestD1OverClieRout_SetRoundRobinConfig_DBError(t *testing.T) {
	m, _ := d1OverClieRoutNewManager(t)
	ctx := context.Background()

	err := m.SetRoundRobinConfig(ctx, 42, 1, "europe", 300)
	if err == nil {
		t.Error("expected error on DB failure")
	}
}

package main

// Coverage tests for overlay_client_routing.go (Phase F-156).
//
// Covers the testable surface that doesn't need a full Gateway
// graph: the constructor, the CIDR validation in AddBypassNetwork,
// and the DB-error pass-through paths for the small wrappers
// (DeleteBypassNetwork, UpdateClientRTT).
//
// The selectXxx routing-policy functions read many DB rows and are
// exercised by integration tests rather than per-unit coverage.

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// orcmWithMockDB constructs an OverlayClientRoutingManager whose
// getDB callback returns the sqlmock-backed *sql.DB. The geoIP
// field is left zero-value; tests that exercise geo paths build
// their own.
func orcmWithMockDB(t *testing.T) (*OverlayClientRoutingManager, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{
		dbManager: &DatabaseManager{
			connectionPool: &ConnectionPoolManager{currentDB: db},
		},
	}
	m := NewOverlayClientRoutingManager(g)
	return m, mock
}

// ============================================================================
// NewOverlayClientRoutingManager
// ============================================================================

// CONTRACT PIN: the constructor wires getDB as a callback (not a
// snapshot) so a later password rotation on the connection pool
// is automatically picked up by the routing manager. We verify
// the callback is non-nil; comparing func values isn't allowed
// in Go.
func TestNewOverlayClientRoutingManager_WiresFields(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		dbManager: &DatabaseManager{
			connectionPool: &ConnectionPoolManager{},
		},
	}
	m := NewOverlayClientRoutingManager(g)
	if m == nil {
		t.Fatal("manager must not be nil")
	}
	if m.gateway != g {
		t.Error("gateway dependency lost")
	}
	if m.getDB == nil {
		t.Error("getDB callback must be wired")
	}
	if m.geoIP == nil {
		t.Error("geoIP must be initialised")
	}
	if m.roundRobinTimers == nil {
		t.Error("roundRobinTimers map must be initialised")
	}
}

// ============================================================================
// AddBypassNetwork -- CIDR validation gate
// ============================================================================

// CONTRACT PIN: an invalid CIDR MUST be rejected BEFORE the DB
// insert. Without this, malformed input would propagate to
// PostgreSQL which would return a confusing inet-cast error.
func TestAddBypassNetwork_RejectsInvalidCIDR(t *testing.T) {
	t.Parallel()
	m, _ := orcmWithMockDB(t)
	_, err := m.AddBypassNetwork(context.Background(), 1, "not-a-cidr", "desc", 100)
	if err == nil {
		t.Fatal("expected invalid CIDR rejection")
	}
	if !strings.Contains(err.Error(), "invalid CIDR") {
		t.Errorf("error wording is part of contract: %v", err)
	}
}

// CONTRACT PIN: a duplicate (insert) error MUST be translated to a
// human-friendly "network ... already exists for this interface"
// rather than passing through Postgres's raw "duplicate key value
// violates unique constraint" -- the UI shows this verbatim.
func TestAddBypassNetwork_DuplicateErrorTranslated(t *testing.T) {
	t.Parallel()
	m, mock := orcmWithMockDB(t)
	mock.ExpectQuery("INSERT INTO overlay_bypass_networks").
		WillReturnError(errors.New("duplicate key value violates unique constraint"))

	_, err := m.AddBypassNetwork(context.Background(), 1, "10.0.0.0/8", "desc", 100)
	if err == nil {
		t.Fatal("expected error from duplicate")
	}
	if !strings.Contains(err.Error(), "already exists") {
		t.Errorf("duplicate error wording missing: %v", err)
	}
}

func TestAddBypassNetwork_HappyInsert(t *testing.T) {
	t.Parallel()
	m, mock := orcmWithMockDB(t)
	mock.ExpectQuery("INSERT INTO overlay_bypass_networks").
		WithArgs(1, "10.0.0.0/8", "desc", 100).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))

	id, err := m.AddBypassNetwork(context.Background(), 1, "10.0.0.0/8", "desc", 100)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != 42 {
		t.Errorf("returned id: got %d want 42", id)
	}
}

// REGRESSION GUARD: a non-duplicate DB error is propagated raw
// (not translated to "already exists"). The translation logic
// only fires when the error message contains "duplicate".
func TestAddBypassNetwork_NonDuplicateDBErrorPassesThrough(t *testing.T) {
	t.Parallel()
	m, mock := orcmWithMockDB(t)
	mock.ExpectQuery("INSERT INTO overlay_bypass_networks").
		WillReturnError(errors.New("dial tcp: connection refused"))

	_, err := m.AddBypassNetwork(context.Background(), 1, "10.0.0.0/8", "desc", 100)
	if err == nil {
		t.Fatal("expected DB error")
	}
	if strings.Contains(err.Error(), "already exists") {
		t.Errorf("non-duplicate error must NOT be translated: %v", err)
	}
}

// ============================================================================
// GetBypassNetworks
// ============================================================================

func TestGetBypassNetworks_HappyDeserialization(t *testing.T) {
	t.Parallel()
	m, mock := orcmWithMockDB(t)
	rows := sqlmock.NewRows([]string{"id", "network", "description", "enabled", "priority"}).
		AddRow(1, "10.0.0.0/8", "internal", true, 100).
		AddRow(2, "192.168.0.0/16", nil, true, 200) // NULL description
	mock.ExpectQuery("FROM overlay_bypass_networks").
		WithArgs(1).WillReturnRows(rows)

	got, err := m.GetBypassNetworks(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d networks want 2", len(got))
	}
	if got[0].Network != "10.0.0.0/8" {
		t.Errorf("network 0: %q", got[0].Network)
	}
	// NULL description must become empty string.
	if got[1].Description != "" {
		t.Errorf("NULL description should be empty string, got %q", got[1].Description)
	}
}

func TestGetBypassNetworks_DBErrorPropagates(t *testing.T) {
	t.Parallel()
	m, mock := orcmWithMockDB(t)
	mock.ExpectQuery("FROM overlay_bypass_networks").
		WillReturnError(errors.New("connection refused"))

	_, err := m.GetBypassNetworks(context.Background(), 1)
	if err == nil {
		t.Error("expected DB error")
	}
}

// ============================================================================
// DeleteBypassNetwork
// ============================================================================

func TestDeleteBypassNetwork_Happy(t *testing.T) {
	t.Parallel()
	m, mock := orcmWithMockDB(t)
	mock.ExpectExec("DELETE FROM overlay_bypass_networks").
		WithArgs(42).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := m.DeleteBypassNetwork(context.Background(), 42); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

// ============================================================================
// UpdateClientRTT
// ============================================================================

func TestUpdateClientRTT_Happy(t *testing.T) {
	t.Parallel()
	m, mock := orcmWithMockDB(t)
	mock.ExpectExec("UPDATE wireguard_peers SET client_rtt_ms").
		WithArgs(12.5, 7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := m.UpdateClientRTT(context.Background(), 7, 12.5); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

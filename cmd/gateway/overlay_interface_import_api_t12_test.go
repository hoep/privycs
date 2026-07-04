package main

// Coverage tests for overlay_interface_import_api.go (Phase T12, batch D).
//
// overlay_interface_import_api_validation_test.go already covers the
// top-level HandleImportInterface validation guards (bad JSON, country
// code, base64, missing sections). This file targets the still-uncovered
// pure helpers (nullIfEmpty, getInterfaceName) and the unexported
// findOrCreateInterface / findOrCreatePeer DB helpers via sqlmock, driving
// both the "query failed" and the "not found -> create" branches.

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/config"
)

func TestT12D_nullIfEmpty(t *testing.T) {
	t.Parallel()
	if got := nullIfEmpty(""); got != nil {
		t.Errorf("nullIfEmpty(\"\") = %v, want nil", got)
	}
	if got := nullIfEmpty("abc"); got != "abc" {
		t.Errorf("nullIfEmpty(\"abc\") = %v, want \"abc\"", got)
	}
}

func TestT12D_getInterfaceName(t *testing.T) {
	t.Parallel()
	h := &OverlayInterfaceImportHandler{}
	got := h.getInterfaceName(&config.InterfaceConfig{PrivateKey: "k"})
	if got != "overlay0" {
		t.Errorf("getInterfaceName() = %q, want %q", got, "overlay0")
	}
}

func t12dSQLMockHandler(t *testing.T) (*OverlayInterfaceImportHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	h := &OverlayInterfaceImportHandler{getDB: func() *sql.DB { return db }}
	return h, mock
}

// No expectations registered -> the lookup query errors with something other
// than sql.ErrNoRows -> findOrCreateInterface returns the wrapped
// "query failed" error without ever reaching interface creation.
func TestT12D_findOrCreateInterface_QueryError(t *testing.T) {
	t.Parallel()
	h, _ := t12dSQLMockHandler(t)
	iface := &config.InterfaceConfig{PrivateKey: "priv-key-1"}
	_, _, err := h.findOrCreateInterface(context.Background(), iface, &ImportInterfaceRequest{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "query failed") {
		t.Errorf("error = %v, want it to contain %q", err, "query failed")
	}
}

// Lookup returns sql.ErrNoRows (interface not found) and h.gateway is nil,
// so systemAgentManager can't be consulted -> the function fails closed
// with the "no system agent available" error instead of creating the
// interface under a wrong/dev agent id.
func TestT12D_findOrCreateInterface_NoRows_NoGateway(t *testing.T) {
	t.Parallel()
	h, mock := t12dSQLMockHandler(t)
	mock.ExpectQuery(".*").WillReturnError(sql.ErrNoRows)

	iface := &config.InterfaceConfig{PrivateKey: "priv-key-2", Address: []string{"10.0.0.1/24"}}
	_, _, err := h.findOrCreateInterface(context.Background(), iface, &ImportInterfaceRequest{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "no system agent available") {
		t.Errorf("error = %v, want it to contain %q", err, "no system agent available")
	}
}

// No expectations registered -> FindPeerByEndpointRow errors with something
// other than sql.ErrNoRows -> findOrCreatePeer returns the wrapped
// "query failed" error.
func TestT12D_findOrCreatePeer_QueryError(t *testing.T) {
	t.Parallel()
	h, _ := t12dSQLMockHandler(t)
	peer := &config.PeerConfig{PublicKey: "pub-1", Endpoint: "1.2.3.4:51820"}
	_, _, _, err := h.findOrCreatePeer(context.Background(), 1, peer, "DE", "10.0.0.1/32")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "query failed") {
		t.Errorf("error = %v, want it to contain %q", err, "query failed")
	}
}

// Peer lookup finds an existing row with a NULL namespace -> the duplicate
// branch fires, generates a namespace name, and (best-effort, error
// swallowed) tries to persist it.
func TestT12D_findOrCreatePeer_DuplicateNullNamespace(t *testing.T) {
	t.Parallel()
	h, mock := t12dSQLMockHandler(t)
	rows := sqlmock.NewRows([]string{"id", "network_namespace"}).AddRow(42, nil)
	mock.ExpectQuery(".*").WillReturnRows(rows)

	peer := &config.PeerConfig{PublicKey: "pub-2", Endpoint: "5.6.7.8:51820"}
	peerID, isNew, isDuplicate, err := h.findOrCreatePeer(context.Background(), 1, peer, "US", "10.0.0.2/32")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if peerID != 42 {
		t.Errorf("peerID = %d, want 42", peerID)
	}
	if isNew {
		t.Error("isNew = true, want false (existing peer)")
	}
	if !isDuplicate {
		t.Error("isDuplicate = false, want true")
	}
}

// Peer lookup finds an existing row with a non-empty namespace already set
// -> duplicate branch fires but skips the namespace-assignment update.
func TestT12D_findOrCreatePeer_DuplicateExistingNamespace(t *testing.T) {
	t.Parallel()
	h, mock := t12dSQLMockHandler(t)
	rows := sqlmock.NewRows([]string{"id", "network_namespace"}).AddRow(7, "ns-overlay-peer7")
	mock.ExpectQuery(".*").WillReturnRows(rows)

	peer := &config.PeerConfig{PublicKey: "pub-3", Endpoint: "9.9.9.9:51820"}
	peerID, isNew, isDuplicate, err := h.findOrCreatePeer(context.Background(), 1, peer, "FR", "10.0.0.3/32")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if peerID != 7 || isNew || !isDuplicate {
		t.Errorf("got peerID=%d isNew=%v isDuplicate=%v", peerID, isNew, isDuplicate)
	}
}

// Peer lookup returns sql.ErrNoRows (not found) -> falls into the create
// path, whose INSERT has no expectation registered -> returns the wrapped
// "create peer failed" error.
func TestT12D_findOrCreatePeer_CreateFails(t *testing.T) {
	t.Parallel()
	h, mock := t12dSQLMockHandler(t)
	mock.ExpectQuery(".*").WillReturnError(sql.ErrNoRows)

	peer := &config.PeerConfig{PublicKey: "pub-4", Endpoint: "8.8.8.8:51820", PresharedKey: "psk"}
	_, _, _, err := h.findOrCreatePeer(context.Background(), 1, peer, "DE", "10.0.0.4/32")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "create peer failed") {
		t.Errorf("error = %v, want it to contain %q", err, "create peer failed")
	}
}

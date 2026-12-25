package main

// Coverage tests for backup_restore_api.go.
//
// Strategy:
//   - NewBackupRestoreHandler / findBackupFile are pure-ish helpers:
//     exercised directly, temporarily overriding the package-level
//     gatewayBackupDir var (never in parallel, since it is shared state).
//   - HandleDownloadBackup is driven via httptest with a handler backed by
//     a real sqlmock *sql.DB (so getBackupLocation's DB lookup fails
//     gracefully and falls back to gatewayBackupDir, rather than panicking
//     on a nil *sql.DB).

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gorilla/mux"
)

func p2backrestapiMockDB(t *testing.T) *ConnectionPoolManager {
	t.Helper()
	dbm := newSQLMockDBManager(t)
	return dbm.connectionPool
}

// ---------------------------------------------------------------------
// NewBackupRestoreHandler
// ---------------------------------------------------------------------

func TestP2BackRestApiNewBackupRestoreHandler_WiresGatewayAndDB(t *testing.T) {
	t.Parallel()
	pool := p2backrestapiMockDB(t)
	gw := &Gateway{connectionPool: pool}
	h := NewBackupRestoreHandler(gw)
	if h.gateway != gw {
		t.Error("expected handler.gateway to be the passed Gateway")
	}
	if h.db != pool.GetDB() {
		t.Error("expected handler.db to be the pool's *sql.DB")
	}
}

// ---------------------------------------------------------------------
// findBackupFile
// ---------------------------------------------------------------------

func TestP2BackRestApiFindBackupFile_NotFoundReturnsEmpty(t *testing.T) {
	// Not parallel: overrides package-level gatewayBackupDir.
	tmpDir := t.TempDir()
	orig := gatewayBackupDir
	gatewayBackupDir = tmpDir
	defer func() { gatewayBackupDir = orig }()

	pool := p2backrestapiMockDB(t)
	h := &BackupRestoreHandler{gateway: &Gateway{connectionPool: pool}, db: pool.GetDB()}

	got := h.findBackupFile(context.Background(), "privycs_backup_20260101_full.sql.gz")
	if got != "" {
		t.Errorf("expected empty string for missing file, got %q", got)
	}
}

func TestP2BackRestApiFindBackupFile_FoundInLocalDir(t *testing.T) {
	// Not parallel: overrides package-level gatewayBackupDir.
	tmpDir := t.TempDir()
	orig := gatewayBackupDir
	gatewayBackupDir = tmpDir
	defer func() { gatewayBackupDir = orig }()

	name := "privycs_backup_20260101_full.sql.gz"
	if err := os.WriteFile(filepath.Join(tmpDir, name), []byte("dummy"), 0600); err != nil {
		t.Fatalf("failed to seed backup file: %v", err)
	}

	pool := p2backrestapiMockDB(t)
	h := &BackupRestoreHandler{gateway: &Gateway{connectionPool: pool}, db: pool.GetDB()}

	got := h.findBackupFile(context.Background(), name)
	if got == "" {
		t.Fatal("expected non-empty path for a seeded backup file")
	}
}

// ---------------------------------------------------------------------
// HandleDownloadBackup
// ---------------------------------------------------------------------

func p2backrestapiRouter(h *BackupRestoreHandler) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/backup/download/{name}", h.HandleDownloadBackup).Methods(http.MethodGet)
	return r
}

func TestP2BackRestApiDownloadBackup_InvalidPrefixReturns400(t *testing.T) {
	t.Parallel()
	pool := p2backrestapiMockDB(t)
	h := &BackupRestoreHandler{gateway: &Gateway{connectionPool: pool}, db: pool.GetDB()}
	router := p2backrestapiRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/backup/download/not-a-backup.sql.gz", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP2BackRestApiDownloadBackup_NotFoundReturns404(t *testing.T) {
	// Not parallel: overrides package-level gatewayBackupDir.
	tmpDir := t.TempDir()
	orig := gatewayBackupDir
	gatewayBackupDir = tmpDir
	defer func() { gatewayBackupDir = orig }()

	pool := p2backrestapiMockDB(t)
	h := &BackupRestoreHandler{gateway: &Gateway{connectionPool: pool}, db: pool.GetDB()}
	router := p2backrestapiRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/backup/download/privycs_backup_missing.sql.gz", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (%s)", w.Code, w.Body.String())
	}
}

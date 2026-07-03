package main

// Coverage tests for backup_restore_api.go.
//
// Strategy:
//   - NewBackupRestoreHandler / findBackupFile / getDBConfig are pure-ish
//     helpers: exercised directly, temporarily overriding the package-level
//     gatewayBackupDir var and PRIVYCS_CONFIG env var (never in parallel,
//     since both mutate shared/global state and t.Setenv forbids parallel
//     tests).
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
// getDBConfig
// ---------------------------------------------------------------------

func TestP2BackRestApiGetDBConfig_MissingFileReturnsError(t *testing.T) {
	// Not parallel: t.Setenv forbids parallel tests.
	t.Setenv("PRIVYCS_CONFIG", filepath.Join(t.TempDir(), "does-not-exist.json"))
	_, _, _, _, _, err := getDBConfig()
	if err == nil {
		t.Fatal("expected error for missing config file")
	}
}

func TestP2BackRestApiGetDBConfig_IncompleteConfigReturnsError(t *testing.T) {
	// Not parallel: t.Setenv forbids parallel tests.
	cfgPath := filepath.Join(t.TempDir(), "privycs.json")
	// Missing "name" -> incomplete database configuration.
	body := `{"database":{"host":"localhost","port":5432,"username":"privycs"}}`
	if err := os.WriteFile(cfgPath, []byte(body), 0600); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}
	t.Setenv("PRIVYCS_CONFIG", cfgPath)

	_, _, _, _, _, err := getDBConfig()
	if err == nil {
		t.Fatal("expected error for incomplete database configuration")
	}
}

func TestP2BackRestApiGetDBConfig_ValidConfigReturnsFields(t *testing.T) {
	// Not parallel: t.Setenv forbids parallel tests.
	cfgPath := filepath.Join(t.TempDir(), "privycs.json")
	body := `{"database":{"host":"127.0.0.1","port":5432,"username":"privycs","password":"secret","name":"privycs_db"}}`
	if err := os.WriteFile(cfgPath, []byte(body), 0600); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}
	t.Setenv("PRIVYCS_CONFIG", cfgPath)

	host, port, user, _, dbname, err := getDBConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if host != "127.0.0.1" || port != 5432 || user != "privycs" || dbname != "privycs_db" {
		t.Errorf("unexpected parsed values: host=%s port=%d user=%s dbname=%s", host, port, user, dbname)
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

package main

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// p2GateBackApiNewGateway builds a *Gateway whose connectionPool is backed by
// a sqlmock database with no expectations registered, so getActiveBackupDir
// falls back to the local default directory instead of hitting a real
// database.
func p2GateBackApiNewGateway(t *testing.T) *Gateway {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		connectionPool: &ConnectionPoolManager{currentDB: db},
	}
}

// --- findGatewayBackupFile ---

func TestP2GateBackApiFindGatewayBackupFile_NotFound(t *testing.T) {
	h := &GatewayBackupHandler{gateway: p2GateBackApiNewGateway(t)}

	path := h.findGatewayBackupFile(context.Background(), "gateway_backup_does_not_exist_xyz.tar.gz")

	if path != "" {
		t.Errorf("expected empty path for nonexistent backup file, got %q", path)
	}
}

func TestP2GateBackApiFindGatewayBackupFile_FoundInDefaultDir(t *testing.T) {
	tmpDir := t.TempDir()
	origDir := gatewayBackupDir
	gatewayBackupDir = tmpDir
	t.Cleanup(func() { gatewayBackupDir = origDir })

	name := "gateway_backup_test123.tar.gz"
	fullPath := filepath.Join(tmpDir, name)
	if err := os.WriteFile(fullPath, []byte("dummy"), 0600); err != nil {
		t.Fatalf("failed to write test backup file: %v", err)
	}

	h := &GatewayBackupHandler{gateway: p2GateBackApiNewGateway(t)}
	path := h.findGatewayBackupFile(context.Background(), name)

	if path != fullPath {
		t.Errorf("expected path %q, got %q", fullPath, path)
	}
}

func TestConfigFileOutsideConfigDir(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	real := filepath.Join(dir, "config")
	if err := os.Mkdir(real, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(real, "privycs.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PRIVYCS_CONFIG", filepath.Join(dir, "link", "privycs.json"))
	if got := configFileOutsideConfigDir(); got != filepath.Join(real, "privycs.json") {
		t.Errorf("got %q", got)
	}
	t.Setenv("PRIVYCS_CONFIG", filepath.Join(dir, "missing.json"))
	if got := configFileOutsideConfigDir(); got != "" {
		t.Errorf("missing file: got %q", got)
	}
}

// --- getProjectDir ---

func TestP2GateBackApiGetProjectDir_NonEmpty(t *testing.T) {
	dir := getProjectDir()
	if dir == "" {
		t.Errorf("expected non-empty project dir")
	}
}

// --- HandleDownloadGatewayBackup ---

func TestP2GateBackApiHandleDownloadGatewayBackup_InvalidFilename(t *testing.T) {
	h := &GatewayBackupHandler{gateway: p2GateBackApiNewGateway(t)}
	req := httptest.NewRequest("GET", "/api/v1/backup/gateway/download/not-a-backup.txt", nil)
	req = mux.SetURLVars(req, map[string]string{"name": "not-a-backup.txt"})
	rec := httptest.NewRecorder()

	h.HandleDownloadGatewayBackup(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid backup filename, got %d", rec.Code)
	}
}

func TestP2GateBackApiHandleDownloadGatewayBackup_NotFound(t *testing.T) {
	tmpDir := t.TempDir()
	origDir := gatewayBackupDir
	gatewayBackupDir = tmpDir
	t.Cleanup(func() { gatewayBackupDir = origDir })

	h := &GatewayBackupHandler{gateway: p2GateBackApiNewGateway(t)}
	name := "gateway_backup_missing.tar.gz"
	req := httptest.NewRequest("GET", "/api/v1/backup/gateway/download/"+name, nil)
	req = mux.SetURLVars(req, map[string]string{"name": name})
	rec := httptest.NewRecorder()

	h.HandleDownloadGatewayBackup(rec, req)

	if rec.Code != 404 {
		t.Errorf("expected 404 for missing backup file, got %d", rec.Code)
	}
}

// --- HandleDeleteGatewayBackup ---

func TestP2GateBackApiHandleDeleteGatewayBackup_InvalidFilename(t *testing.T) {
	h := &GatewayBackupHandler{gateway: p2GateBackApiNewGateway(t)}
	req := httptest.NewRequest("DELETE", "/api/v1/backup/gateway/not-a-backup.txt", nil)
	req = mux.SetURLVars(req, map[string]string{"name": "not-a-backup.txt"})
	rec := httptest.NewRecorder()

	h.HandleDeleteGatewayBackup(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid backup filename, got %d", rec.Code)
	}
}

func TestP2GateBackApiHandleDeleteGatewayBackup_NotFound(t *testing.T) {
	tmpDir := t.TempDir()
	origDir := gatewayBackupDir
	gatewayBackupDir = tmpDir
	t.Cleanup(func() { gatewayBackupDir = origDir })

	h := &GatewayBackupHandler{gateway: p2GateBackApiNewGateway(t)}
	name := "gateway_backup_missing.tar.gz"
	req := httptest.NewRequest("DELETE", "/api/v1/backup/gateway/"+name, nil)
	req = mux.SetURLVars(req, map[string]string{"name": name})
	rec := httptest.NewRecorder()

	h.HandleDeleteGatewayBackup(rec, req)

	if rec.Code != 404 {
		t.Errorf("expected 404 for missing backup file, got %d", rec.Code)
	}
}

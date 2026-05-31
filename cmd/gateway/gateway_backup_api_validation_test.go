package main

// Coverage tests for gateway_backup_api.go validation branches
// (Phase F-300). Same path-traversal guard pattern as
// backup_restore_api.

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func newGatewayBackupHandler() *GatewayBackupHandler {
	return &GatewayBackupHandler{}
}

// CONTRACT PIN: filename MUST start with the gateway-backup prefix
// AND end with .tar.gz. Anything else is rejected -- path-traversal
// guard plus suffix enforcement to ensure decompression is safe.
func TestHandleDownloadGatewayBackup_NoPrefix_400(t *testing.T) {
	t.Parallel()
	h := newGatewayBackupHandler()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"name": "passwd"})
	w := httptest.NewRecorder()
	h.HandleDownloadGatewayBackup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleDownloadGatewayBackup_PathTraversal_400(t *testing.T) {
	t.Parallel()
	h := newGatewayBackupHandler()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{
		"name": "../../etc/passwd",
	})
	w := httptest.NewRecorder()
	h.HandleDownloadGatewayBackup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleDeleteGatewayBackup_NoPrefix_400(t *testing.T) {
	t.Parallel()
	h := newGatewayBackupHandler()
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"name": "passwd"})
	w := httptest.NewRecorder()
	h.HandleDeleteGatewayBackup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleDeleteGatewayBackup_PathTraversal_400(t *testing.T) {
	t.Parallel()
	h := newGatewayBackupHandler()
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{
		"name": "../../etc/passwd",
	})
	w := httptest.NewRecorder()
	h.HandleDeleteGatewayBackup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

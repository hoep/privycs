package main

// Coverage tests for backup_restore_api.go input-validation
// branches that return BEFORE any FS/DB call (Phase F-247).

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func newBackupHandler() *BackupRestoreHandler {
	return &BackupRestoreHandler{}
}

// ---------------------------------------------------------------------------
// HandleDownloadBackup -- path-traversal guard
// ---------------------------------------------------------------------------

// CONTRACT PIN: backup filenames MUST start with "privycs_backup_".
// This combined with filepath.Base sanitisation defends against path
// traversal -- ../etc/passwd resolves to "passwd" which fails the
// prefix check. Vital security property; pin it.
func TestHandleDownloadBackup_NoPrefix_400(t *testing.T) {
	t.Parallel()
	h := newBackupHandler()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"name": "passwd"})
	w := httptest.NewRecorder()
	h.HandleDownloadBackup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid backup filename") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// CONTRACT PIN: path-traversal attempt ("../etc/passwd") must be
// reduced to "passwd" by filepath.Base and then rejected by prefix
// check. This is the OWASP file-disclosure defense.
func TestHandleDownloadBackup_PathTraversal_400(t *testing.T) {
	t.Parallel()
	h := newBackupHandler()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{
		"name": "../../etc/passwd",
	})
	w := httptest.NewRecorder()
	h.HandleDownloadBackup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleDeleteBackup -- same path-traversal guard
// ---------------------------------------------------------------------------

func TestHandleDeleteBackup_NoPrefix_400(t *testing.T) {
	t.Parallel()
	h := newBackupHandler()
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"name": "passwd"})
	w := httptest.NewRecorder()
	h.HandleDeleteBackup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleDeleteBackup_PathTraversal_400(t *testing.T) {
	t.Parallel()
	h := newBackupHandler()
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{
		"name": "../../etc/passwd",
	})
	w := httptest.NewRecorder()
	h.HandleDeleteBackup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleRestoreBackup -- no multipart
// ---------------------------------------------------------------------------

// CONTRACT PIN: HandleRestoreBackup expects multipart/form-data with
// a "backup" file part. A plain non-multipart request fails the
// ParseMultipartForm step and short-circuits with 400.
func TestHandleRestoreBackup_NoMultipart_400(t *testing.T) {
	t.Parallel()
	h := newBackupHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		strings.NewReader("not a multipart body"))
	w := httptest.NewRecorder()
	h.HandleRestoreBackup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

package main

// Coverage tests for connect_install_api.go validation branches
// (Phase F-304).

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// CONTRACT PIN: binary-download OS allow-list is {linux, darwin,
// windows}. Anything else short-circuits with explicit allow-list.
func TestHandleConnectBinaryDownload_BadOS_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{
		"os":   "freebsd",
		"arch": "amd64",
	})
	w := httptest.NewRecorder()
	g.HandleConnectBinaryDownload(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "linux") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// CONTRACT PIN: per-OS arch allow-list -- windows only has amd64
// (we don't ship windows/arm64 yet).
func TestHandleConnectBinaryDownload_WindowsArm64_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{
		"os":   "windows",
		"arch": "arm64",
	})
	w := httptest.NewRecorder()
	g.HandleConnectBinaryDownload(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleConnectBinaryDownload_LinuxBadArch_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{
		"os":   "linux",
		"arch": "mips",
	})
	w := httptest.NewRecorder()
	g.HandleConnectBinaryDownload(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

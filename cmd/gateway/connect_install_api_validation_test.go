package main

// Coverage tests for connect_install_api.go validation branches
// (Phase F-304).

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

// CONTRACT PIN: windows/arm64 passes the allow-list and is served exactly
// when its binary is present; a missing binary answers 404, never 400.
func TestHandleConnectBinaryDownload_WindowsArm64_ServedWhenPresent(t *testing.T) {
	g := &Gateway{}
	dir := t.TempDir()
	get := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/x", nil)
		req = mux.SetURLVars(req, map[string]string{"os": "windows", "arch": "arm64"})
		w := httptest.NewRecorder()
		g.serveConnectBinary(w, req, dir)
		return w
	}
	if w := get(); w.Code != http.StatusNotFound {
		t.Fatalf("absent binary: want 404, got %d", w.Code)
	}
	if err := os.WriteFile(filepath.Join(dir, "privycs-connect-windows-arm64.exe"), []byte("MZ"), 0o600); err != nil {
		t.Fatal(err)
	}
	w := get()
	if w.Code != http.StatusOK || w.Body.String() != "MZ" {
		t.Fatalf("present binary: want 200 with its bytes, got %d %q", w.Code, w.Body.String())
	}
	if cd := w.Header().Get("Content-Disposition"); !strings.Contains(cd, "privycs-connect.exe") {
		t.Errorf("download name: %q", cd)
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

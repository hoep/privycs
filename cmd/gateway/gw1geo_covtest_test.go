package main

// Coverage tests for geolocation_api.go (package main, cmd/gateway).
//
// Covered:
//   - getGeolocationStatus(): pure filesystem inspection (no DB, no network).
//   - handleGetGeolocationStatus(): happy JSON response path (200 + success:true).
//   - downloadFile(): connection-error, non-200-status, path-validation
//     (relative + traversal) error branches, and the write-to-disk happy path
//     via an httptest server.
//
// Skipped (documented):
//   - fetchLatestRelease() and the handleDeploy/CheckUpdate/DownloadUpdate
//     handlers reach out to the hardcoded GitHub API const over the real
//     network; not exercised here to keep the suite hermetic.
//   - ensureGeolocationDirectory() may shell out to sudo when the derived base
//     dir is not writable; avoided to keep the suite side-effect-free.

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// getGeolocationStatus is a pure inspector: it must never panic and its
// reported install flags must agree with the filesystem it inspected.
func TestGw1GeoGetGeolocationStatus_ConsistentWithFilesystem(t *testing.T) {
	g := &Gateway{}
	status := g.getGeolocationStatus()

	_, cityErr := os.Stat(geolocationDBPath)
	wantCity := cityErr == nil
	if status.Installed != wantCity {
		t.Errorf("Installed=%v, but os.Stat(city) present=%v", status.Installed, wantCity)
	}

	_, asnErr := os.Stat(asnDBPath)
	wantASN := asnErr == nil
	if status.ASNInstalled != wantASN {
		t.Errorf("ASNInstalled=%v, but os.Stat(asn) present=%v", status.ASNInstalled, wantASN)
	}

	// Absent database => zero-value size (never negative).
	if !status.Installed && status.FileSize != 0 {
		t.Errorf("expected zero FileSize when not installed, got %d", status.FileSize)
	}
}

func TestGw1GeoHandleGetGeolocationStatus_200(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/geolocation/status", nil)
	w := httptest.NewRecorder()

	g.handleGetGeolocationStatus(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("want application/json, got %q", ct)
	}
	body := w.Body.String()
	if !strings.Contains(body, "\"success\":true") {
		t.Errorf("expected success:true in body, got %q", body)
	}
	if !strings.Contains(body, "\"status\"") {
		t.Errorf("expected status object in body, got %q", body)
	}
}

func TestGw1GeoDownloadFile_ConnectionError(t *testing.T) {
	g := &Gateway{}
	// Port 0 is unusable for a client connection => transport error.
	err := g.downloadFile("http://127.0.0.1:0/nope", filepath.Join(t.TempDir(), "out.bin"))
	if err == nil {
		t.Fatal("expected connection error, got nil")
	}
	if !strings.Contains(err.Error(), "failed to download") {
		t.Errorf("expected download error, got %v", err)
	}
}

func TestGw1GeoDownloadFile_Non200Status(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	g := &Gateway{}
	err := g.downloadFile(srv.URL, filepath.Join(t.TempDir(), "out.bin"))
	if err == nil {
		t.Fatal("expected status error, got nil")
	}
	if !strings.Contains(err.Error(), "status") {
		t.Errorf("expected status error, got %v", err)
	}
}

func TestGw1GeoDownloadFile_RelativeDestRejected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("data"))
	}))
	defer srv.Close()

	g := &Gateway{}
	// Relative dest fails security.ValidatePath (must be absolute) after 200.
	err := g.downloadFile(srv.URL, "relative/dest.bin")
	if err == nil {
		t.Fatal("expected path validation error, got nil")
	}
	if !strings.Contains(err.Error(), "validation failed") {
		t.Errorf("expected validation error, got %v", err)
	}
}

func TestGw1GeoDownloadFile_TraversalDestRejected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("data"))
	}))
	defer srv.Close()

	g := &Gateway{}
	err := g.downloadFile(srv.URL, "/tmp/../etc/passwd")
	if err == nil {
		t.Fatal("expected traversal validation error, got nil")
	}
	if !strings.Contains(err.Error(), "validation failed") {
		t.Errorf("expected validation error, got %v", err)
	}
}

func TestGw1GeoDownloadFile_Happy(t *testing.T) {
	payload := "geo-db-bytes"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(payload))
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "geo.mmdb")
	g := &Gateway{}
	if err := g.downloadFile(srv.URL, dest); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, err := os.ReadFile(dest) // #nosec G304 -- test-controlled temp path
	if err != nil {
		t.Fatalf("reading downloaded file: %v", err)
	}
	if string(got) != payload {
		t.Errorf("downloaded content = %q, want %q", string(got), payload)
	}
}

package main

// Characterization (behavior-pinning) tests for cmd/gateway/geolocation_api.go.
//
// SCOPE / DATA SOURCES (per handler):
//   - handleGetGeolocationStatus  -> filesystem only (os.Stat on the two .mmdb
//     files + version files). NO DB, NO network. Always HTTP 200. Fully and
//     deterministically characterized below: status envelope + key shape.
//   - handleDeployGeolocation         -> os.MkdirAll(/opt/...) THEN an external
//     GitHub API call (http.Get) THEN real ~78MB file downloads that OVERWRITE
//     production database files under /opt/privycs/data/geolocation.
//   - handleCheckGeolocationUpdate     -> reads version file THEN external GitHub
//     API call (http.Get to api.github.com).
//   - handleDownloadGeolocationUpdate  -> reads version file THEN external GitHub
//     API call THEN real file downloads that OVERWRITE production files.
//
// WHY THE LAST THREE ARE NOT EXERCISED HERE:
//   githubAPIURL is a package-level const (not a var) and fetchLatestRelease /
//   downloadFile use the default http transport with no injection seam, so the
//   network path cannot be stubbed without editing production code (forbidden by
//   the task constraints). Invoking these handlers would (a) perform real,
//   non-deterministic network I/O against GitHub and (b) DOWNLOAD AND OVERWRITE
//   the live production .mmdb files on the host. Both are unacceptable for a
//   hermetic, side-effect-free unit test, so those handlers are deliberately
//   left uninvoked. The only in-process guard that runs before the network call
//   (os.MkdirAll in handleDeployGeolocation) is also environment-dependent
//   (depends on whether /opt/privycs/data/geolocation is writable by the test
//   user), so it is not pinned to a fixed status code either.
//
// NO DB: this file's handlers never touch g.dbManager, so the Gateway is
// constructed empty (no sqlmock needed). The unique helper below keeps the
// construction self-contained per the task convention.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// newGeolocationTestGateway builds a minimal *Gateway sufficient for the
// geolocation handlers, which depend only on g.respondJSON and filesystem
// helpers (no DB, no agents map access).
func newGeolocationTestGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		agents: map[string]*AgentConnection{},
	}
}

// TestGeolocation_GetStatus_OKEnvelope pins the stable response envelope of
// handleGetGeolocationStatus: it ALWAYS returns HTTP 200 with
// {"success": true, "status": {...}} and a JSON Content-Type. The handler has
// no error branch -- getGeolocationStatus() swallows all os errors and returns
// a (possibly zero-valued) struct -- so 200 + success:true is invariant
// regardless of whether the .mmdb files exist on the test host.
func TestGeolocation_GetStatus_OKEnvelope(t *testing.T) {
	g := newGeolocationTestGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/geolocation/status", nil)
	w := httptest.NewRecorder()

	g.handleGetGeolocationStatus(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status code: got %d, want %d", w.Code, http.StatusOK)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type: got %q, want application/json", ct)
	}

	var body struct {
		Success bool                   `json:"success"`
		Status  map[string]interface{} `json:"status"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal body: %v (raw=%s)", err, w.Body.String())
	}
	if !body.Success {
		t.Fatalf("success: got %v, want true", body.Success)
	}
	if body.Status == nil {
		t.Fatalf("status object missing from response: %s", w.Body.String())
	}
}

// TestGeolocation_GetStatus_KeyShape pins the exact set of JSON keys emitted in
// the "status" object. This is the GeolocationStatus struct serialization and
// is environment-independent (keys are always present even when zero-valued).
func TestGeolocation_GetStatus_KeyShape(t *testing.T) {
	g := newGeolocationTestGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/geolocation/status", nil)
	w := httptest.NewRecorder()

	g.handleGetGeolocationStatus(w, req)

	var body struct {
		Status map[string]json.RawMessage `json:"status"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal body: %v (raw=%s)", err, w.Body.String())
	}

	// City database keys + ASN database keys, exactly as tagged on
	// GeolocationStatus.
	wantKeys := []string{
		"installed", "version", "last_update", "file_size",
		"asn_installed", "asn_version", "asn_last_update", "asn_file_size",
	}
	for _, k := range wantKeys {
		if _, ok := body.Status[k]; !ok {
			t.Errorf("status object missing expected key %q (raw=%s)", k, w.Body.String())
		}
	}
}

// TestGeolocation_GetStatus_BodyDecodesToStruct pins that the "status" object
// decodes cleanly into the GeolocationStatus type, and that the boolean
// "installed"/"asn_installed" flags are consistent with the presence-derived
// timestamp fields: when a DB is reported installed, LastUpdate must be a valid
// RFC3339 timestamp (the format the handler writes). This characterizes the
// getGeolocationStatus() population logic without hard-coding install state.
func TestGeolocation_GetStatus_BodyDecodesToStruct(t *testing.T) {
	g := newGeolocationTestGateway(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/geolocation/status", nil)
	w := httptest.NewRecorder()

	g.handleGetGeolocationStatus(w, req)

	var body struct {
		Status GeolocationStatus `json:"status"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal body: %v (raw=%s)", err, w.Body.String())
	}

	s := body.Status
	if s.Installed {
		if s.LastUpdate == "" {
			t.Errorf("installed=true but last_update is empty")
		} else if _, err := time.Parse(time.RFC3339, s.LastUpdate); err != nil {
			t.Errorf("installed=true: last_update %q is not RFC3339: %v", s.LastUpdate, err)
		}
		if s.FileSize <= 0 {
			t.Errorf("installed=true but file_size=%d (want >0)", s.FileSize)
		}
	} else {
		// Not installed: timestamp/size are left at zero values.
		if s.FileSize != 0 {
			t.Errorf("installed=false but file_size=%d (want 0)", s.FileSize)
		}
	}

	if s.ASNInstalled {
		if s.ASNLastUpdate == "" {
			t.Errorf("asn_installed=true but asn_last_update is empty")
		} else if _, err := time.Parse(time.RFC3339, s.ASNLastUpdate); err != nil {
			t.Errorf("asn_installed=true: asn_last_update %q is not RFC3339: %v", s.ASNLastUpdate, err)
		}
		if s.ASNFileSize <= 0 {
			t.Errorf("asn_installed=true but asn_file_size=%d (want >0)", s.ASNFileSize)
		}
	} else {
		if s.ASNFileSize != 0 {
			t.Errorf("asn_installed=false but asn_file_size=%d (want 0)", s.ASNFileSize)
		}
	}
}

// TestGeolocation_GetGeolocationStatus_HelperConsistency pins the pure helper
// getGeolocationStatus() directly (the data source for handleGetGeolocationStatus):
// it never panics, never returns an error (all os errors are swallowed), and the
// "installed" booleans agree with the per-DB size invariants. This locks in the
// "best-effort, error-free" contract of the status probe.
func TestGeolocation_GetGeolocationStatus_HelperConsistency(t *testing.T) {
	g := newGeolocationTestGateway(t)

	s := g.getGeolocationStatus()

	// City DB invariant: installed <=> non-empty timestamp & positive size.
	if s.Installed != (s.LastUpdate != "" && s.FileSize > 0) {
		t.Errorf("city invariant violated: installed=%v last_update=%q file_size=%d",
			s.Installed, s.LastUpdate, s.FileSize)
	}
	// ASN DB invariant.
	if s.ASNInstalled != (s.ASNLastUpdate != "" && s.ASNFileSize > 0) {
		t.Errorf("asn invariant violated: asn_installed=%v asn_last_update=%q asn_file_size=%d",
			s.ASNInstalled, s.ASNLastUpdate, s.ASNFileSize)
	}
}

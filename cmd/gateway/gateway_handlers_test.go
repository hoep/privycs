package main

// Tests for gateway_handlers.go -- targets the safely-testable funcs
// (16 of 16 were at 0%%). The rich handlers (HandleStatus / HandleMetrics
// / HandleCommand / HandleAgentList / HandleHealth / HandleDashboardStats
// / HandleServers / HandleInterfaces) all need a Gateway with a live
// DatabaseManager and connected agents -- intentionally out of scope here.
// What this file does cover:
//   - NewAPIHandlers (constructor)
//   - respondJSON / sendJSON / sendError / enableCORS (response helpers)
//   - HandleConfig (OPTIONS preflight + missing-config-file 404 branch)
//   - HandleReloadCertificates (Method-Not-Allowed branch + empty-cert 400 branch)
//   - HandleCertificateStatus (Method-Not-Allowed branch + TLS-disabled
//     response shape)

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

// ============================================================================
// NewAPIHandlers -- nil-safe constructor
// ============================================================================

func TestNewAPIHandlers(t *testing.T) {
	t.Parallel()
	h := NewAPIHandlers(nil)
	if h == nil {
		t.Fatal("constructor returned nil")
	}
	// Constructor MUST NOT touch the gateway pointer.
	if h.gateway != nil {
		t.Error("gateway should be the nil we passed in")
	}
}

// ============================================================================
// respondJSON / sendJSON / sendError -- pure encode-and-write helpers
// ============================================================================

func TestAPIHandlers_respondJSON_Happy(t *testing.T) {
	t.Parallel()
	h := NewAPIHandlers(nil)
	w := httptest.NewRecorder()
	h.respondJSON(w, map[string]string{"k": "v"})
	var got map[string]string
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got["k"] != "v" {
		t.Errorf("body = %+v", got)
	}
}

func TestAPIHandlers_sendJSON_SetsContentType(t *testing.T) {
	t.Parallel()
	h := NewAPIHandlers(nil)
	w := httptest.NewRecorder()
	h.sendJSON(w, map[string]int{"n": 42})
	// Contract: sendJSON sets Content-Type to application/json.
	if got := w.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}
	var got map[string]int
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got["n"] != 42 {
		t.Errorf("body = %+v", got)
	}
}

func TestAPIHandlers_sendError(t *testing.T) {
	t.Parallel()
	h := NewAPIHandlers(nil)
	w := httptest.NewRecorder()
	h.sendError(w, "bad input", http.StatusBadRequest)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d want 400", w.Code)
	}
	if got := w.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}
	var got map[string]string
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got["error"] != "bad input" {
		t.Errorf("error body = %+v", got)
	}
}

// ============================================================================
// enableCORS
// ============================================================================

func TestAPIHandlers_enableCORS(t *testing.T) {
	t.Parallel()
	h := NewAPIHandlers(nil)
	w := httptest.NewRecorder()
	h.enableCORS(w)
	// Contract pin: CORS is fronted by nginx, so this helper deliberately
	// ONLY sets Content-Type and does NOT emit Access-Control-Allow-* headers.
	// A future refactor that adds them would double-up with nginx and trigger
	// CORS errors in the browser.
	if got := w.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Error("enableCORS must NOT set Access-Control-Allow-Origin (handled by nginx)")
	}
	if w.Header().Get("Access-Control-Allow-Methods") != "" {
		t.Error("enableCORS must NOT set Access-Control-Allow-Methods (handled by nginx)")
	}
}

// ============================================================================
// HandleConfig -- preflight branch + missing-config-file branch
// ============================================================================

func TestAPIHandlers_HandleConfig_OPTIONSPreflight(t *testing.T) {
	t.Parallel()
	h := NewAPIHandlers(nil) // OPTIONS branch never touches gateway
	r := httptest.NewRequest(http.MethodOptions, "/api/v1/config", nil)
	w := httptest.NewRecorder()
	h.HandleConfig(w, r)
	if w.Code != http.StatusOK {
		t.Errorf("OPTIONS preflight returned %d, want 200", w.Code)
	}
	// Vary: Origin must be set so caches differentiate.
	if got := w.Header().Get("Vary"); got != "Origin" {
		t.Errorf("Vary = %q want Origin", got)
	}
}

func TestAPIHandlers_HandleConfig_MissingFileReturns404(t *testing.T) {
	// Sequential -- overrides config-path env vars.
	h := NewAPIHandlers(nil)

	// Pin privycsConfigPath() to a guaranteed-absent file via the env override
	// so the open fails deterministically. The default lookup falls back to
	// /etc/privycs/privycs.json when present (real install / dev box), which
	// would return 200 and make this test env-dependent -- it must not rely on
	// that file being absent. Both env names are checked (PRIVYCS_CONFIG wins).
	missing := filepath.Join(t.TempDir(), "does-not-exist", "privycs.json")
	t.Setenv("PRIVYCS_CONFIG", missing)
	t.Setenv("PRIVYCS_CONFIG_PATH", missing)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/config", nil)
	w := httptest.NewRecorder()
	h.HandleConfig(w, r)
	if w.Code != http.StatusNotFound {
		t.Errorf("missing-config-file should return 404, got %d", w.Code)
	}
}

// ============================================================================
// HandleReloadCertificates -- 405 + 400 branches
// ============================================================================

func TestAPIHandlers_HandleReloadCertificates_MethodNotAllowed(t *testing.T) {
	t.Parallel()
	h := NewAPIHandlers(nil) // 405 branch returns BEFORE touching gateway
	for _, m := range []string{http.MethodGet, http.MethodPut, http.MethodDelete, http.MethodOptions} {
		r := httptest.NewRequest(m, "/api/v1/certs/reload", nil)
		w := httptest.NewRecorder()
		h.HandleReloadCertificates(w, r)
		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("method %s: code = %d want 405", m, w.Code)
		}
	}
}

func TestAPIHandlers_HandleReloadCertificates_EmptyCertPathReturns400(t *testing.T) {
	t.Parallel()
	// Gateway with empty CertFile/KeyFile -- should return 400 "TLS not configured".
	gw := &Gateway{config: &GatewayConfig{}}
	h := NewAPIHandlers(gw)
	r := httptest.NewRequest(http.MethodPost, "/api/v1/certs/reload", nil)
	w := httptest.NewRecorder()
	h.HandleReloadCertificates(w, r)
	if w.Code != http.StatusBadRequest {
		t.Errorf("empty cert paths should return 400, got %d", w.Code)
	}
	var got map[string]string
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got["error"] == "" {
		t.Error("expected error message")
	}
}

func TestAPIHandlers_HandleReloadCertificates_MissingCertFileReturns404(t *testing.T) {
	t.Parallel()
	gw := &Gateway{config: &GatewayConfig{
		CertFile: "/nonexistent/path/to/cert.pem",
		KeyFile:  "/nonexistent/path/to/key.pem",
	}}
	h := NewAPIHandlers(gw)
	r := httptest.NewRequest(http.MethodPost, "/api/v1/certs/reload", nil)
	w := httptest.NewRecorder()
	h.HandleReloadCertificates(w, r)
	if w.Code != http.StatusNotFound {
		t.Errorf("missing cert file should return 404, got %d", w.Code)
	}
}

// ============================================================================
// HandleCertificateStatus -- 405 branch + TLS-disabled response shape
// ============================================================================

func TestAPIHandlers_HandleCertificateStatus_MethodNotAllowed(t *testing.T) {
	t.Parallel()
	h := NewAPIHandlers(nil) // 405 returns BEFORE touching gateway
	for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		r := httptest.NewRequest(m, "/api/v1/certs/status", nil)
		w := httptest.NewRecorder()
		h.HandleCertificateStatus(w, r)
		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("method %s: code = %d want 405", m, w.Code)
		}
	}
}

func TestAPIHandlers_HandleCertificateStatus_TLSDisabled(t *testing.T) {
	t.Parallel()
	gw := &Gateway{config: &GatewayConfig{TLSEnabled: false}}
	h := NewAPIHandlers(gw)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/certs/status", nil)
	w := httptest.NewRecorder()
	h.HandleCertificateStatus(w, r)
	if w.Code != http.StatusOK {
		t.Errorf("TLS-disabled GET should return 200, got %d", w.Code)
	}
	var got map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got["tls_enabled"] != false {
		t.Errorf("tls_enabled = %v want false", got["tls_enabled"])
	}
	// When TLS is disabled, the 'certificate' block must NOT be present
	// (we don't want to leak cert metadata when TLS is off).
	if _, has := got["certificate"]; has {
		t.Error("certificate block leaked when TLS disabled")
	}
}

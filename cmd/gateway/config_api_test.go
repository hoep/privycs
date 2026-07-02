package main

// Tests for config_api.go -- targets the handler funcs that can be
// exercised against a temp-file configPath without touching the real
// system config. 8 of 11 funcs covered to varying degrees.
//
// Note on scope: each of the 4 POST handlers (System/Network/Security/
// Database) shares the same shape (decode-body -> read file -> merge
// -> saveConfig). We test handleConfigPrivycsSystem end-to-end and
// rely on the others' analogous branches catching the same bugs via
// shared call-site review -- otherwise these tests would just be
// copy-pasted four times.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// configAPIHandlerWithTempFile returns a ConfigAPIHandler whose
// configPath points at a writable temp file pre-populated with the
// supplied JSON content (empty content = no file written yet -- the
// 'missing file' branch).
func configAPIHandlerWithTempFile(t *testing.T, content string) *ConfigAPIHandler {
	t.Helper()
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "privycs.json")
	if content != "" {
		if err := os.WriteFile(cfgPath, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return &ConfigAPIHandler{configPath: cfgPath}
}

// ============================================================================
// NewConfigAPIHandler -- constructor
// ============================================================================

func TestNewConfigAPIHandler(t *testing.T) {
	// Not parallel: pins PRIVYCS_CONFIG so the assertion is deterministic
	// regardless of whether /etc/privycs/privycs.json happens to exist on the
	// host. privycsConfigPath()'s consolidated default is that file (D1); when
	// it is absent the lookup falls back to config/privycs.json, so asserting
	// the bare default is env-dependent (green on a dev box, red in CI).
	t.Setenv("PRIVYCS_CONFIG", "/etc/privycs/privycs.json")
	h := NewConfigAPIHandler()
	if h == nil {
		t.Fatal("constructor returned nil")
	}
	// CONTRACT PIN: the constructor delegates to privycsConfigPath(), which
	// honors the consolidated /etc/privycs config file (D1). A regression that
	// stopped delegating would break the gateway's /api/v1/config endpoints.
	if !strings.HasSuffix(h.configPath, "privycs/privycs.json") {
		t.Errorf("default configPath = %q (must end with privycs/privycs.json)", h.configPath)
	}
}

// ============================================================================
// enableCORS + respondJSON -- thin helpers (mirror gateway_handlers
// versions, but on the ConfigAPIHandler receiver)
// ============================================================================

func TestConfigAPIHandler_enableCORS(t *testing.T) {
	t.Parallel()
	h := &ConfigAPIHandler{}
	w := httptest.NewRecorder()
	h.enableCORS(w)
	// CONTRACT PIN: only Content-Type is set; CORS is fronted by nginx.
	// Mirror of the same contract on (*APIHandlers).enableCORS.
	if got := w.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Error("MUST NOT set Access-Control-Allow-Origin (handled by nginx)")
	}
}

func TestConfigAPIHandler_respondJSON(t *testing.T) {
	t.Parallel()
	h := &ConfigAPIHandler{}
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

// ============================================================================
// RegisterConfigRoutes -- verifies the route table includes the 5 paths
// ============================================================================

// CONTRACT PIN: all 5 config routes MUST be registered. A regression
// that lost one would silently 404 on a config save in the UI.
func TestConfigAPIHandler_RegisterConfigRoutes(t *testing.T) {
	t.Parallel()
	h := &ConfigAPIHandler{}
	router := mux.NewRouter()
	h.RegisterConfigRoutes(router)

	expected := []struct {
		path   string
		method string
	}{
		{"/api/v1/config/privycs", "GET"},
		{"/api/v1/config/privycs/system", "POST"},
		{"/api/v1/config/privycs/network", "POST"},
		{"/api/v1/config/privycs/security", "POST"},
		{"/api/v1/config/privycs/database", "POST"},
	}
	for _, e := range expected {
		r := httptest.NewRequest(e.method, e.path, nil)
		match := &mux.RouteMatch{}
		if !router.Match(r, match) {
			t.Errorf("route %s %s not registered", e.method, e.path)
		}
	}
}

// ============================================================================
// handleConfigPrivycs (GET) -- OPTIONS + missing-file + happy + malformed
// ============================================================================

func TestConfigAPIHandler_handleConfigPrivycs_OPTIONS(t *testing.T) {
	t.Parallel()
	h := configAPIHandlerWithTempFile(t, "")
	r := httptest.NewRequest(http.MethodOptions, "/api/v1/config/privycs", nil)
	w := httptest.NewRecorder()
	h.handleConfigPrivycs(w, r)
	if w.Code != http.StatusOK {
		t.Errorf("OPTIONS preflight returned %d", w.Code)
	}
}

// CONTRACT PIN: a missing config file returns success=false in the
// body, NOT an HTTP 500. The frontend renders the error message in
// a banner; a 500 would trigger a generic 'API is down' alert path
// that would mislead operators.
func TestConfigAPIHandler_handleConfigPrivycs_MissingFile(t *testing.T) {
	t.Parallel()
	h := configAPIHandlerWithTempFile(t, "") // no file written
	r := httptest.NewRequest(http.MethodGet, "/api/v1/config/privycs", nil)
	w := httptest.NewRecorder()
	h.handleConfigPrivycs(w, r)
	// Still 200 -- the body indicates failure via success:false.
	if w.Code != http.StatusOK {
		t.Errorf("missing file should still be 200 with body-level error, got %d", w.Code)
	}
	var got map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got["success"] != false {
		t.Errorf("success = %v want false", got["success"])
	}
	if got["error"] == "" || got["error"] == nil {
		t.Error("error message missing")
	}
}

func TestConfigAPIHandler_handleConfigPrivycs_Happy(t *testing.T) {
	t.Parallel()
	h := configAPIHandlerWithTempFile(t, `{"version": "1.0", "name": "privycs"}`)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/config/privycs", nil)
	w := httptest.NewRecorder()
	h.handleConfigPrivycs(w, r)
	if w.Code != http.StatusOK {
		t.Errorf("status = %d want 200", w.Code)
	}
	var got map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got["success"] != true {
		t.Errorf("success = %v want true", got["success"])
	}
	cfg, ok := got["config"].(map[string]interface{})
	if !ok {
		t.Fatalf("config block = %T", got["config"])
	}
	if cfg["version"] != "1.0" || cfg["name"] != "privycs" {
		t.Errorf("config payload not echoed: %+v", cfg)
	}
}

func TestConfigAPIHandler_handleConfigPrivycs_MalformedJSON(t *testing.T) {
	t.Parallel()
	h := configAPIHandlerWithTempFile(t, "not-json")
	r := httptest.NewRequest(http.MethodGet, "/api/v1/config/privycs", nil)
	w := httptest.NewRecorder()
	h.handleConfigPrivycs(w, r)
	var got map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got["success"] != false {
		t.Errorf("malformed JSON should produce success=false, got %v", got["success"])
	}
}

// ============================================================================
// handleConfigPrivycsSystem (POST) -- OPTIONS + bad JSON + missing-file
// + happy path with merge + save
// ============================================================================

func TestConfigAPIHandler_handleConfigPrivycsSystem_OPTIONS(t *testing.T) {
	t.Parallel()
	h := configAPIHandlerWithTempFile(t, "")
	r := httptest.NewRequest(http.MethodOptions, "/api/v1/config/privycs/system", nil)
	w := httptest.NewRecorder()
	h.handleConfigPrivycsSystem(w, r)
	if w.Code != http.StatusOK {
		t.Errorf("OPTIONS preflight returned %d", w.Code)
	}
}

func TestConfigAPIHandler_handleConfigPrivycsSystem_BadJSON(t *testing.T) {
	t.Parallel()
	h := configAPIHandlerWithTempFile(t, `{"environment": "prod"}`)
	r := httptest.NewRequest(http.MethodPost, "/api/v1/config/privycs/system", strings.NewReader("garbage"))
	w := httptest.NewRecorder()
	h.handleConfigPrivycsSystem(w, r)
	var got map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got["success"] != false {
		t.Errorf("bad JSON should produce success=false")
	}
}

func TestConfigAPIHandler_handleConfigPrivycsSystem_MergesAndSaves(t *testing.T) {
	t.Parallel()
	h := configAPIHandlerWithTempFile(t, `{"environment": "dev", "other": "untouched"}`)
	body, _ := json.Marshal(map[string]interface{}{"environment": "production"})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/config/privycs/system", bytes.NewReader(body))
	w := httptest.NewRecorder()
	h.handleConfigPrivycsSystem(w, r)
	if w.Code != http.StatusOK {
		t.Errorf("status = %d want 200", w.Code)
	}
	var resp map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp["success"] != true {
		t.Errorf("response: %+v", resp)
	}
	// Verify the file on disk got the merge applied.
	written, err := os.ReadFile(h.configPath)
	if err != nil {
		t.Fatal(err)
	}
	var onDisk map[string]interface{}
	if err := json.Unmarshal(written, &onDisk); err != nil {
		t.Fatal(err)
	}
	if onDisk["environment"] != "production" {
		t.Errorf("environment not updated: %v", onDisk["environment"])
	}
	// CONTRACT PIN: merge semantics -- 'other' key must SURVIVE the
	// update because we only patched 'environment'. A regression that
	// replaced the whole config would silently lose every other field.
	if onDisk["other"] != "untouched" {
		t.Errorf("merge dropped existing key 'other': %v", onDisk["other"])
	}
}

// ============================================================================
// saveConfig -- atomic-rename + backup contract
// ============================================================================

// CONTRACT PIN: a successful saveConfig writes a .backup file alongside
// the main config (so a botched future write can restore from it).
func TestConfigAPIHandler_saveConfig_WritesBackup(t *testing.T) {
	t.Parallel()
	h := configAPIHandlerWithTempFile(t, `{"v": 1}`)
	if err := h.saveConfig(map[string]interface{}{"v": 2}); err != nil {
		t.Fatal(err)
	}
	// Backup should now exist with the OLD content.
	backupData, err := os.ReadFile(h.configPath + ".backup")
	if err != nil {
		t.Fatalf("backup not written: %v", err)
	}
	var backup map[string]interface{}
	if err := json.Unmarshal(backupData, &backup); err != nil {
		t.Fatal(err)
	}
	if int(backup["v"].(float64)) != 1 {
		t.Errorf("backup contains wrong old value: %v", backup)
	}
	// Main file has NEW content.
	mainData, err := os.ReadFile(h.configPath)
	if err != nil {
		t.Fatal(err)
	}
	var main map[string]interface{}
	if err := json.Unmarshal(mainData, &main); err != nil {
		t.Fatal(err)
	}
	if int(main["v"].(float64)) != 2 {
		t.Errorf("main file not updated: %v", main)
	}
}

// CONTRACT PIN: file permissions on the main config and backup are
// 0600 (owner-only) -- the inline comment in saveConfig calls this
// out explicitly for security. A regression to 0644 would expose
// secrets (DB password, JWT secret etc.) to any local user.
func TestConfigAPIHandler_saveConfig_PermissionsAre0600(t *testing.T) {
	t.Parallel()
	h := configAPIHandlerWithTempFile(t, `{"v": 1}`)
	if err := h.saveConfig(map[string]interface{}{"v": 2}); err != nil {
		t.Fatal(err)
	}
	mainInfo, err := os.Stat(h.configPath)
	if err != nil {
		t.Fatal(err)
	}
	if mainInfo.Mode().Perm() != 0600 {
		t.Errorf("main file perms = %o, want 0600", mainInfo.Mode().Perm())
	}
	backupInfo, err := os.Stat(h.configPath + ".backup")
	if err != nil {
		t.Fatal(err)
	}
	if backupInfo.Mode().Perm() != 0600 {
		t.Errorf("backup perms = %o, want 0600", backupInfo.Mode().Perm())
	}
}

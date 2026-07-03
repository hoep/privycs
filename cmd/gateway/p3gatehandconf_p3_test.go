package main

// Coverage tests for cmd/gateway/gateway_handlers_config.go (Phase P3 batch).
// Prefix: P3GateHandConf
//
// HandleConfigPrivycs / HandleConfigPrivycsSystem never call w.WriteHeader
// with an error status for their failure branches -- they always respond
// 200 OK with a JSON body of {"success": false, "error": "..."}. So these
// tests assert on the decoded JSON body, not on w.Code, for the error paths.
// The config file location is redirected via PRIVYCS_CONFIG (t.Setenv, same
// pattern already used in gateway_handlers_test.go) so these never touch a
// real installed config.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func p3GateHandConfDecodeBody(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode JSON body %q: %v", w.Body.String(), err)
	}
	return body
}

// ============================================================================
// HandleConfigPrivycs
// ============================================================================

func TestP3GateHandConf_HandleConfigPrivycs_OPTIONS_200(t *testing.T) {
	h := NewAPIHandlers(&Gateway{})
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/config/privycs", nil)
	w := httptest.NewRecorder()
	h.HandleConfigPrivycs(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200 for OPTIONS, got %d", w.Code)
	}
}

func TestP3GateHandConf_HandleConfigPrivycs_MissingFile_SuccessFalse(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist", "privycs.json")
	t.Setenv("PRIVYCS_CONFIG", missing)
	t.Setenv("PRIVYCS_CONFIG_PATH", missing)

	h := NewAPIHandlers(&Gateway{})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/config/privycs", nil)
	w := httptest.NewRecorder()
	h.HandleConfigPrivycs(w, req)

	body := p3GateHandConfDecodeBody(t, w)
	if success, _ := body["success"].(bool); success {
		t.Errorf("expected success=false for missing config file, got body=%v", body)
	}
}

func TestP3GateHandConf_HandleConfigPrivycs_InvalidJSONContent_SuccessFalse(t *testing.T) {
	path := filepath.Join(t.TempDir(), "privycs.json")
	if err := os.WriteFile(path, []byte("{not-json"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PRIVYCS_CONFIG", path)
	t.Setenv("PRIVYCS_CONFIG_PATH", path)

	h := NewAPIHandlers(&Gateway{})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/config/privycs", nil)
	w := httptest.NewRecorder()
	h.HandleConfigPrivycs(w, req)

	body := p3GateHandConfDecodeBody(t, w)
	if success, _ := body["success"].(bool); success {
		t.Errorf("expected success=false for invalid JSON content, got body=%v", body)
	}
}

func TestP3GateHandConf_HandleConfigPrivycs_ValidFile_SuccessTrue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "privycs.json")
	if err := os.WriteFile(path, []byte(`{"environment":"dev"}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PRIVYCS_CONFIG", path)
	t.Setenv("PRIVYCS_CONFIG_PATH", path)

	h := NewAPIHandlers(&Gateway{})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/config/privycs", nil)
	w := httptest.NewRecorder()
	h.HandleConfigPrivycs(w, req)

	body := p3GateHandConfDecodeBody(t, w)
	if success, _ := body["success"].(bool); !success {
		t.Errorf("expected success=true for a valid config file, got body=%v", body)
	}
	cfg, ok := body["config"].(map[string]interface{})
	if !ok || cfg["environment"] != "dev" {
		t.Errorf("expected config.environment == dev, got %v", body["config"])
	}
}

// ============================================================================
// HandleConfigPrivycsSystem
// ============================================================================

func TestP3GateHandConf_HandleConfigPrivycsSystem_OPTIONS_200(t *testing.T) {
	h := NewAPIHandlers(&Gateway{})
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/config/privycs/system", nil)
	w := httptest.NewRecorder()
	h.HandleConfigPrivycsSystem(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200 for OPTIONS, got %d", w.Code)
	}
}

func TestP3GateHandConf_HandleConfigPrivycsSystem_BadJSONBody_SuccessFalse(t *testing.T) {
	h := NewAPIHandlers(&Gateway{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/config/privycs/system",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleConfigPrivycsSystem(w, req)

	body := p3GateHandConfDecodeBody(t, w)
	if success, _ := body["success"].(bool); success {
		t.Errorf("expected success=false for invalid request body, got body=%v", body)
	}
}

func TestP3GateHandConf_HandleConfigPrivycsSystem_MissingConfigFile_SuccessFalse(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nope", "privycs.json")
	t.Setenv("PRIVYCS_CONFIG", missing)
	t.Setenv("PRIVYCS_CONFIG_PATH", missing)

	h := NewAPIHandlers(&Gateway{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/config/privycs/system",
		bytes.NewBufferString(`{"environment":"production"}`))
	w := httptest.NewRecorder()
	h.HandleConfigPrivycsSystem(w, req)

	body := p3GateHandConfDecodeBody(t, w)
	if success, _ := body["success"].(bool); success {
		t.Errorf("expected success=false for missing config file, got body=%v", body)
	}
}

func TestP3GateHandConf_HandleConfigPrivycsSystem_HappyPath_UpdatesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "privycs.json")
	if err := os.WriteFile(path, []byte(`{"environment":"dev","other":"untouched"}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PRIVYCS_CONFIG", path)
	t.Setenv("PRIVYCS_CONFIG_PATH", path)

	h := NewAPIHandlers(&Gateway{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/config/privycs/system",
		bytes.NewBufferString(`{"environment":"production"}`))
	w := httptest.NewRecorder()
	h.HandleConfigPrivycsSystem(w, req)

	body := p3GateHandConfDecodeBody(t, w)
	if success, _ := body["success"].(bool); !success {
		t.Fatalf("expected success=true, got body=%v", body)
	}

	written, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var onDisk map[string]interface{}
	if err := json.Unmarshal(written, &onDisk); err != nil {
		t.Fatal(err)
	}
	if onDisk["environment"] != "production" {
		t.Errorf("environment not updated on disk: %v", onDisk["environment"])
	}
	if onDisk["other"] != "untouched" {
		t.Errorf("merge dropped existing key 'other': %v", onDisk["other"])
	}
}

// ============================================================================
// saveConfig -- direct
// ============================================================================

func TestP3GateHandConf_SaveConfig_RelativePathRejected(t *testing.T) {
	h := NewAPIHandlers(&Gateway{})
	err := h.saveConfig("relative/path/privycs.json", map[string]interface{}{"a": 1})
	if err == nil {
		t.Fatal("expected error for a non-absolute config path")
	}
}

func TestP3GateHandConf_SaveConfig_WritesFileAndBackup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "privycs.json")
	if err := os.WriteFile(path, []byte(`{"v":1}`), 0600); err != nil {
		t.Fatal(err)
	}
	h := NewAPIHandlers(&Gateway{})
	if err := h.saveConfig(path, map[string]interface{}{"v": 2}); err != nil {
		t.Fatalf("saveConfig: %v", err)
	}

	mainData, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var main map[string]interface{}
	if err := json.Unmarshal(mainData, &main); err != nil {
		t.Fatal(err)
	}
	if int(main["v"].(float64)) != 2 {
		t.Errorf("main config not updated: %v", main)
	}

	backupData, err := os.ReadFile(path + ".backup")
	if err != nil {
		t.Fatalf("backup file not written: %v", err)
	}
	var backup map[string]interface{}
	if err := json.Unmarshal(backupData, &backup); err != nil {
		t.Fatal(err)
	}
	if int(backup["v"].(float64)) != 1 {
		t.Errorf("backup should contain the OLD value, got: %v", backup)
	}
}

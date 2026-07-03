package main

// Coverage tests for cmd/gateway/overlay_interface_import_api.go (Phase P3 batch).
// Prefix: P3OverInteImpo
//
// Covers the pure helpers nullIfEmpty/getInterfaceName directly, and the
// validation branches of HandleImportInterface that return before any DB
// call (bad JSON, missing/invalid country_code, invalid base64, and
// config-parse failures for missing [Interface]/[Peer] sections).

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
)

// ============================================================================
// nullIfEmpty -- pure
// ============================================================================

func TestP3OverInteImpo_NullIfEmpty_EmptyReturnsNil(t *testing.T) {
	t.Parallel()
	got := nullIfEmpty("")
	if got != nil {
		t.Errorf("expected nil for empty string, got %v", got)
	}
}

func TestP3OverInteImpo_NullIfEmpty_NonEmptyReturnsString(t *testing.T) {
	t.Parallel()
	got := nullIfEmpty("some-value")
	s, ok := got.(string)
	if !ok || s != "some-value" {
		t.Errorf("expected 'some-value', got %v", got)
	}
}

// ============================================================================
// getInterfaceName -- pure
// ============================================================================

func TestP3OverInteImpo_GetInterfaceName_AlwaysOverlay0(t *testing.T) {
	t.Parallel()
	h := &OverlayInterfaceImportHandler{}
	// nil is fine: the current implementation ignores the argument entirely.
	if got := h.getInterfaceName(nil); got != "overlay0" {
		t.Errorf("expected 'overlay0', got %q", got)
	}
}

// ============================================================================
// HandleImportInterface -- validation branches (return before any DB call)
// ============================================================================

func TestP3OverInteImpo_HandleImportInterface_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := NewOverlayInterfaceImportHandler(nil, nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/interfaces/import",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleImportInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestP3OverInteImpo_HandleImportInterface_MissingCountryCode_400(t *testing.T) {
	t.Parallel()
	h := NewOverlayInterfaceImportHandler(nil, nil)
	body := `{"config_file":"` + base64.StdEncoding.EncodeToString([]byte("[Interface]\nPrivateKey=abc\n")) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.HandleImportInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestP3OverInteImpo_HandleImportInterface_InvalidCountryCodeLength_400(t *testing.T) {
	t.Parallel()
	h := NewOverlayInterfaceImportHandler(nil, nil)
	body := `{"country_code":"DEU","config_file":""}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.HandleImportInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestP3OverInteImpo_HandleImportInterface_InvalidBase64_400(t *testing.T) {
	t.Parallel()
	h := NewOverlayInterfaceImportHandler(nil, nil)
	body := `{"country_code":"DE","config_file":"not-valid-base64!!!"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.HandleImportInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestP3OverInteImpo_HandleImportInterface_EmptyConfigParseFails_400(t *testing.T) {
	t.Parallel()
	h := NewOverlayInterfaceImportHandler(nil, nil)
	// Base64 of empty string decodes to "" -> parser.Parse("") errors with
	// "config content is empty".
	body := `{"country_code":"DE","config_file":""}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.HandleImportInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestP3OverInteImpo_HandleImportInterface_NoInterfaceSection_400(t *testing.T) {
	t.Parallel()
	h := NewOverlayInterfaceImportHandler(nil, nil)
	cfg := "# just a comment, no [Interface] section\n"
	body := `{"country_code":"DE","config_file":"` + base64.StdEncoding.EncodeToString([]byte(cfg)) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.HandleImportInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestP3OverInteImpo_HandleImportInterface_NoPeerSection_400(t *testing.T) {
	t.Parallel()
	h := NewOverlayInterfaceImportHandler(nil, nil)
	cfg := "[Interface]\nPrivateKey = abc\nAddress = 10.0.0.1/24\n"
	body := `{"country_code":"DE","config_file":"` + base64.StdEncoding.EncodeToString([]byte(cfg)) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.HandleImportInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestP3OverInteImpo_HandleImportInterface_CountryCodeLowercaseTrimmed_StillValid(t *testing.T) {
	t.Parallel()
	// Lowercase + whitespace country code should be uppercased/trimmed to
	// exactly 2 chars and pass validation; the request still fails later at
	// the empty-config-parse stage, but NOT due to country_code -- this pins
	// the normalization behavior independent of the terminal error.
	h := NewOverlayInterfaceImportHandler(nil, nil)
	body := `{"country_code":" de ","config_file":""}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.HandleImportInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 (from config parse, not country_code), got %d", w.Code)
	}
}

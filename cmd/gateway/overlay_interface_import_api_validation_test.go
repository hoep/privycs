package main

// Coverage tests for overlay_interface_import_api.go validation
// branches (Phase F-270).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newImportHandler() *OverlayInterfaceImportHandler {
	return &OverlayInterfaceImportHandler{}
}

func TestHandleImportInterface_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newImportHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleImportInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: country_code MUST be exactly 2 chars (ISO 3166-1
// alpha-2). Anything else short-circuits with the explicit allow-list
// hint in the error body.
func TestHandleImportInterface_MissingCountry_400(t *testing.T) {
	t.Parallel()
	h := newImportHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.HandleImportInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "ISO 3166") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestHandleImportInterface_TooLongCountry_400(t *testing.T) {
	t.Parallel()
	h := newImportHandler()
	body := `{"country_code":"USA"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.HandleImportInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: config_file is base64-encoded. Invalid base64 ->
// 400 before parser invocation.
func TestHandleImportInterface_BadBase64_400(t *testing.T) {
	t.Parallel()
	h := newImportHandler()
	body := `{"country_code":"DE","config_file":"not-base64-!@#$%"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.HandleImportInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "base64") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// CONTRACT PIN: decoded config must contain a [Peer] section. An
// imported overlay provider without a peer cannot establish the
// tunnel.
func TestHandleImportInterface_NoPeerSection_400(t *testing.T) {
	t.Parallel()
	h := newImportHandler()
	// base64 of "[Interface]\nPrivateKey=foo\nAddress=10.0.0.1/24\n"
	// -- has Interface but no Peer.
	body := `{"country_code":"DE","config_file":"W0ludGVyZmFjZV0KUHJpdmF0ZUtleT1mb28KQWRkcmVzcz0xMC4wLjAuMS8yNAo="}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.HandleImportInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

package main

// Coverage tests for peer_key_import.go validation branches
// (Phase F-295).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func TestHandleImportPeerPrivateKey_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"peer_id": "1"})
	w := httptest.NewRecorder()
	g.handleImportPeerPrivateKey(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleImportPeerPrivateKey_MissingKey_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"peer_id": "1"})
	w := httptest.NewRecorder()
	g.handleImportPeerPrivateKey(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: WireGuard private keys are exactly 44 base64 chars
// (32 raw bytes). Anything else is rejected before any DB write so
// we don't store mal-formed key material.
func TestHandleImportPeerPrivateKey_BadLength_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"private_key":"shortkey"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"peer_id": "1"})
	w := httptest.NewRecorder()
	g.handleImportPeerPrivateKey(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "invalid private key") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

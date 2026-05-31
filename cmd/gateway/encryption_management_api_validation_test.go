package main

// Coverage tests for encryption_management_api.go validation
// branches (Phase F-297).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandleChangeMasterKey_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleChangeMasterKey(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: master key has minimum 32-char length matching
// AES-256-GCM key requirements after KDF. Shorter keys -> 400
// before any tx.Begin() or re-encryption work.
func TestHandleChangeMasterKey_KeyTooShort_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"new_key":"shortkey"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleChangeMasterKey(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "32 characters") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

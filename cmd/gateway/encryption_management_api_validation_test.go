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

// CONTRACT PIN: HandleChangeMasterKey validates its input BEFORE opening a
// transaction. A malformed body and an unusably short key are both rejected with
// 400, and the gateway never claims to have rotated the key.

func TestHandleChangeMasterKey_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleChangeMasterKey(w, req)
	if w.Code == http.StatusOK {
		t.Fatal("a malformed rotation request must never be answered with success")
	}
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on malformed JSON, got %d", w.Code)
	}
}

func TestHandleChangeMasterKey_KeyTooShort_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"new_key":"shortkey"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleChangeMasterKey(w, req)
	if w.Code == http.StatusOK {
		t.Fatal("a rotation request with an unusable key must never be answered with success")
	}
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on a short key, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "32 characters") {
		t.Errorf("the rejection must name the 32-character minimum: %s", w.Body.String())
	}
}

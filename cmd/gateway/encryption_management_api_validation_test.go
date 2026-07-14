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

// CONTRACT PIN, re-pointed: masterKeyRotationSealed closes HandleChangeMasterKey
// ahead of the body parse and the length check, so neither 400 branch is reachable
// and the endpoint refuses every call with a 503. What is pinned here is the part
// that outlives the seal -- the gateway does not rotate the key, and does not say
// it did. Restore the 400/"32 characters" assertions when the seal is lifted.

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
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("want 503 while the rotation is sealed, got %d", w.Code)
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
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("want 503 while the rotation is sealed, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "disabled") {
		t.Errorf("the refusal must say the rotation is disabled: %s", w.Body.String())
	}
}

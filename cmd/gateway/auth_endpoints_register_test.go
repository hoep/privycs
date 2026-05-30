package main

// Coverage tests for AuthEndpoints.HandleRegister early-return
// branches (Phase F-200).
//
// Covers:
//   * non-POST -> 405
//   * bad JSON -> 400
//   * missing fields -> 400
//
// The DB-touching paths (check-existing / insert / hash) need a
// fully wired Gateway + AuthService and are exercised by
// integration tests.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandleRegister_WrongMethod_405(t *testing.T) {
	t.Parallel()
	ae := &AuthEndpoints{gateway: &Gateway{}}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	ae.HandleRegister(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("want 405 on GET, got %d", w.Code)
	}
}

func TestHandleRegister_BadJSON_400(t *testing.T) {
	t.Parallel()
	ae := &AuthEndpoints{gateway: &Gateway{}}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	ae.HandleRegister(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on bad JSON, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid JSON") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

// CONTRACT PIN: any missing field (email/password/first_name/last_name)
// yields a single combined "All fields are required" error. The UI
// can highlight all fields without parsing which one was missing.
func TestHandleRegister_MissingFields_400(t *testing.T) {
	t.Parallel()
	ae := &AuthEndpoints{gateway: &Gateway{}}
	cases := []string{
		`{}`,
		`{"email":"a@b.c"}`,
		`{"email":"a@b.c","password":"x"}`,
		`{"email":"a@b.c","password":"x","first_name":"Alice"}`,
	}
	for _, body := range cases {
		req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		ae.HandleRegister(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("body=%s: want 400, got %d", body, w.Code)
		}
		if !strings.Contains(w.Body.String(), "All fields are required") {
			t.Errorf("body=%s: wording missing: %s", body, w.Body.String())
		}
	}
}

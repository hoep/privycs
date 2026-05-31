package main

// Coverage tests for ssl_certificate_autorenewal.go validation
// branches (Phase F-296).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func TestConfigureAutoRenewal_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := &SSLAPIHandler{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.ConfigureAutoRenewal(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestConfigureAutoRenewal_MissingDomain_400(t *testing.T) {
	t.Parallel()
	h := &SSLAPIHandler{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.ConfigureAutoRenewal(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestGetAutoRenewalStatus_MissingDomain_400(t *testing.T) {
	t.Parallel()
	h := &SSLAPIHandler{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"domain": ""})
	w := httptest.NewRecorder()
	h.GetAutoRenewalStatus(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

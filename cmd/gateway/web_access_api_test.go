package main

// Coverage tests for web_access_api.go handler validation branches
// (Phase F-231).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// helper to build minimum handler
func newWebAccessHandler() *WebAccessAPIHandler {
	return &WebAccessAPIHandler{}
}

func TestHandleCreateResource_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newWebAccessHandler()
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleCreateResource(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateResource_MissingRequired_400(t *testing.T) {
	t.Parallel()
	h := newWebAccessHandler()
	body := `{"name":"x"}` // missing subdomain, target_host, domain_id
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.HandleCreateResource(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "are required") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

func TestHandleGetResource_BadID_400(t *testing.T) {
	t.Parallel()
	h := newWebAccessHandler()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	h.HandleGetResource(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateResource_BadID_400(t *testing.T) {
	t.Parallel()
	h := newWebAccessHandler()
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	h.HandleUpdateResource(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleDeleteResource_BadID_400(t *testing.T) {
	t.Parallel()
	h := newWebAccessHandler()
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	h.HandleDeleteResource(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleTriggerHealthCheck_BadID_400(t *testing.T) {
	t.Parallel()
	h := newWebAccessHandler()
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	h.HandleTriggerHealthCheck(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

package main

// Validation-branch coverage tests for web_access_api.go (Phase F-104).
// Same pattern as F-97 through F-103.
//
// Note: NewWebAccessAPIHandler is a thin constructor -- pinned via a
// smoke test.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// =========================================================================
// NewWebAccessAPIHandler -- trivial constructor
// =========================================================================

func TestNewWebAccessAPIHandler_BasicConstruction(t *testing.T) {
	t.Parallel()
	h := NewWebAccessAPIHandler(&Gateway{}, nil)
	if h == nil {
		t.Fatal("constructor returned nil")
	}
}

// =========================================================================
// HandleCreateResource -- bad JSON + required fields
// =========================================================================

func TestHandleCreateResource_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	h := NewWebAccessAPIHandler(&Gateway{}, nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/web-access/resources",
		bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	h.HandleCreateResource(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid JSON") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleCreateResource_MissingRequiredFieldsReturns400(t *testing.T) {
	t.Parallel()
	h := NewWebAccessAPIHandler(&Gateway{}, nil)
	cases := []string{
		`{}`,
		`{"name":"x"}`,
		`{"name":"x","subdomain":"y"}`,
		`{"name":"x","subdomain":"y","target_host":"z"}`,               // missing domain_id
		`{"name":"x","subdomain":"y","target_host":"z","domain_id":0}`, // domain_id=0 same as missing
	}
	for _, body := range cases {
		req := httptest.NewRequest(http.MethodPost,
			"/api/v1/web-access/resources",
			bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		h.HandleCreateResource(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("body=%s expected 400, got %d", body, w.Code)
		}
		if !strings.Contains(w.Body.String(),
			"name, subdomain, target_host, and domain_id are required") {
			t.Errorf("body=%s unexpected msg: %s", body, w.Body.String())
		}
	}
}

// =========================================================================
// HandleGetResource / Update / Delete -- bad path id
// =========================================================================

func newWebAccessIDRouter(method string, h *WebAccessAPIHandler,
	handler func(http.ResponseWriter, *http.Request)) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/web-access/resources/{id}", handler).Methods(method)
	return r
}

func TestHandleGetResource_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	h := NewWebAccessAPIHandler(&Gateway{}, nil)
	router := newWebAccessIDRouter(http.MethodGet, h, h.HandleGetResource)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/web-access/resources/not-a-number", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid resource ID") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleUpdateResource_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	h := NewWebAccessAPIHandler(&Gateway{}, nil)
	router := newWebAccessIDRouter(http.MethodPut, h, h.HandleUpdateResource)
	req := httptest.NewRequest(http.MethodPut,
		"/api/v1/web-access/resources/not-a-number",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleDeleteResource_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	h := NewWebAccessAPIHandler(&Gateway{}, nil)
	router := newWebAccessIDRouter(http.MethodDelete, h, h.HandleDeleteResource)
	req := httptest.NewRequest(http.MethodDelete,
		"/api/v1/web-access/resources/not-a-number", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// =========================================================================
// HandleTriggerHealthCheck -- bad path id
// =========================================================================

func TestHandleTriggerHealthCheck_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	h := NewWebAccessAPIHandler(&Gateway{}, nil)
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/web-access/resources/{id}/healthcheck",
		h.HandleTriggerHealthCheck).Methods(http.MethodPost)
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/web-access/resources/not-a-number/healthcheck", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

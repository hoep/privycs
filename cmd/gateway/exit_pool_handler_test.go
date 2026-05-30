package main

// Validation-branch + pure-helper coverage tests for exit_pool_handler.go
// (Phase F-108).
//
// Targets:
//   respondJSON / respondError                 -- pure helpers
//   CreatePool                                 -- JSON validation
//   GetPool / UpdatePool / DeletePool          -- uuid.Parse() failure path
//   ListPoolMembers / AddPoolMember            -- bad path id
//   EnableAllMembers / DisableAllMembers       -- bad path id
//
// Skips NewExitPoolHandler (constructs a Postgres repo against a real
// DB connection; not pure).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// =========================================================================
// respondJSON / respondError
// =========================================================================

func TestExitPoolHandler_RespondJSON_SetsContentTypeAndEncodes(t *testing.T) {
	t.Parallel()
	h := &ExitPoolHandler{}
	w := httptest.NewRecorder()
	h.respondJSON(w, map[string]string{"status": "ok"})
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type: got %q", ct)
	}
	if !strings.Contains(w.Body.String(), `"status":"ok"`) {
		t.Errorf("body: %s", w.Body.String())
	}
}

func TestExitPoolHandler_RespondError_StatusBodyShape(t *testing.T) {
	t.Parallel()
	h := &ExitPoolHandler{}
	w := httptest.NewRecorder()
	h.respondError(w, http.StatusTeapot, "bad pool config")
	if w.Code != http.StatusTeapot {
		t.Errorf("status: got %d want 418", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"error":"bad pool config"`) {
		t.Errorf("body shape: %s", w.Body.String())
	}
}

// =========================================================================
// CreatePool -- JSON decode failure
// =========================================================================

func TestExitPoolHandler_CreatePool_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	h := &ExitPoolHandler{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/exit-pools",
		bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	h.CreatePool(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("expected 'Invalid request body', got %s", w.Body.String())
	}
}

// REGRESSION GUARD: provider pool type requires both
// provider_interface_id and provider_interface_type.
func TestExitPoolHandler_CreatePool_ProviderRequiresInterfaceFields(t *testing.T) {
	t.Parallel()
	h := &ExitPoolHandler{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/exit-pools",
		bytes.NewBufferString(`{"pool_name":"p","pool_type":"provider","routing_strategy":"latency"}`))
	w := httptest.NewRecorder()
	h.CreatePool(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(),
		"Provider pool requires provider_interface_id and provider_interface_type") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

// =========================================================================
// GetPool / UpdatePool / DeletePool -- uuid.Parse failure
// =========================================================================

func newExitPoolIDRouter(method string, h *ExitPoolHandler,
	handler func(http.ResponseWriter, *http.Request)) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/exit-pools/{id}", handler).Methods(method)
	return r
}

func TestExitPoolHandler_GetPool_BadUUIDReturns400(t *testing.T) {
	t.Parallel()
	h := &ExitPoolHandler{}
	router := newExitPoolIDRouter(http.MethodGet, h, h.GetPool)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/exit-pools/not-a-uuid", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid pool ID") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestExitPoolHandler_UpdatePool_BadUUIDReturns400(t *testing.T) {
	t.Parallel()
	h := &ExitPoolHandler{}
	router := newExitPoolIDRouter(http.MethodPut, h, h.UpdatePool)
	req := httptest.NewRequest(http.MethodPut,
		"/api/v1/exit-pools/not-a-uuid",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestExitPoolHandler_DeletePool_BadUUIDReturns400(t *testing.T) {
	t.Parallel()
	h := &ExitPoolHandler{}
	router := newExitPoolIDRouter(http.MethodDelete, h, h.DeletePool)
	req := httptest.NewRequest(http.MethodDelete,
		"/api/v1/exit-pools/not-a-uuid", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

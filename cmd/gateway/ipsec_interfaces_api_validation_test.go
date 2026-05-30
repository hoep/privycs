package main

// Validation-branch coverage tests for the IPSec interfaces API
// handlers (Phase F-97).
//
// Per the memory-documented pattern (project_phase_f_coverage_progress
// §3 "Validation-branch coverage for DB handlers"), these tests hit
// only the EARLY-RETURN paths -- 400 / 404 from JSON decode and field
// validation -- without dragging in DB mocks for the full handler.
//
// Each handler typically has 3-5 of these guards. Lifting them off 0%
// also pins the operator-facing 4xx messages, which double as the UI's
// validation copy.
//
// Handlers exercised here:
//   HandleCreateIPSecInterface  -- JSON / agent_id / interface_name /
//                                  auth_method validation
//   HandleSetIPSecAutostart     -- mux.Vars id / JSON validation
//   HandleUpdateIPSecInterface  -- mux.Vars id / JSON validation

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// =========================================================================
// HandleCreateIPSecInterface -- validation branches
// =========================================================================

func TestHandleCreateIPSecInterface_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces",
		bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()

	gw.HandleCreateIPSecInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 on malformed JSON, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("expected 'Invalid request body' msg, got %s", w.Body.String())
	}
}

func TestHandleCreateIPSecInterface_MissingAgentIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces",
		bytes.NewBufferString(`{"interface_name":"ipsec0","auth_method":"psk"}`))
	w := httptest.NewRecorder()

	gw.HandleCreateIPSecInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "agent_id and interface_name are required") {
		t.Errorf("unexpected error msg: %s", w.Body.String())
	}
}

func TestHandleCreateIPSecInterface_MissingInterfaceNameReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces",
		bytes.NewBufferString(`{"agent_id":"a","auth_method":"psk"}`))
	w := httptest.NewRecorder()

	gw.HandleCreateIPSecInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "agent_id and interface_name are required") {
		t.Errorf("unexpected error msg: %s", w.Body.String())
	}
}

func TestHandleCreateIPSecInterface_MissingAuthMethodReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces",
		bytes.NewBufferString(`{"agent_id":"a","interface_name":"ipsec0"}`))
	w := httptest.NewRecorder()

	gw.HandleCreateIPSecInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "auth_method is required") {
		t.Errorf("unexpected error msg: %s", w.Body.String())
	}
}

// =========================================================================
// HandleSetIPSecAutostart -- mux.Vars id / JSON validation
// =========================================================================

// Helper: wrap a Gateway handler in a router so mux.Vars works.
func newAutostartRouter(gw *Gateway) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/ipsec/interfaces/{id}/autostart",
		gw.HandleSetIPSecAutostart).Methods(http.MethodPut)
	return r
}

func TestHandleSetIPSecAutostart_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newAutostartRouter(gw)
	req := httptest.NewRequest(http.MethodPut,
		"/api/v1/ipsec/interfaces/not-a-number/autostart",
		bytes.NewBufferString(`{"enabled":true}`))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid interface ID") {
		t.Errorf("unexpected error msg: %s", w.Body.String())
	}
}

func TestHandleSetIPSecAutostart_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newAutostartRouter(gw)
	req := httptest.NewRequest(http.MethodPut,
		"/api/v1/ipsec/interfaces/42/autostart",
		bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("unexpected error msg: %s", w.Body.String())
	}
}

// =========================================================================
// HandleUpdateIPSecInterface -- mux.Vars id / JSON validation
// =========================================================================

func newUpdateRouter(gw *Gateway) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/ipsec/interfaces/{id}",
		gw.HandleUpdateIPSecInterface).Methods(http.MethodPut)
	return r
}

func TestHandleUpdateIPSecInterface_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newUpdateRouter(gw)
	req := httptest.NewRequest(http.MethodPut,
		"/api/v1/ipsec/interfaces/not-a-number",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleUpdateIPSecInterface_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newUpdateRouter(gw)
	req := httptest.NewRequest(http.MethodPut,
		"/api/v1/ipsec/interfaces/42",
		bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// =========================================================================
// HandleDeleteIPSecInterface -- mux.Vars id validation
// =========================================================================

func newDeleteRouter(gw *Gateway) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/ipsec/interfaces/{id}",
		gw.HandleDeleteIPSecInterface).Methods(http.MethodDelete)
	return r
}

func TestHandleDeleteIPSecInterface_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newDeleteRouter(gw)
	req := httptest.NewRequest(http.MethodDelete,
		"/api/v1/ipsec/interfaces/not-a-number", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// =========================================================================
// HandleStartIPSecInterface / HandleStopIPSecInterface / HandleRestartIPSecInterface
// -- mux.Vars id validation
// =========================================================================

func newLifecycleRouter(gw *Gateway) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/ipsec/interfaces/{id}/start",
		gw.HandleStartIPSecInterface).Methods(http.MethodPost)
	r.HandleFunc("/api/v1/ipsec/interfaces/{id}/stop",
		gw.HandleStopIPSecInterface).Methods(http.MethodPost)
	r.HandleFunc("/api/v1/ipsec/interfaces/{id}/restart",
		gw.HandleRestartIPSecInterface).Methods(http.MethodPost)
	return r
}

func TestHandleStartIPSecInterface_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	router := newLifecycleRouter(&Gateway{})
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/ipsec/interfaces/not-a-number/start", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleStopIPSecInterface_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	router := newLifecycleRouter(&Gateway{})
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/ipsec/interfaces/not-a-number/stop", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleRestartIPSecInterface_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	router := newLifecycleRouter(&Gateway{})
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/ipsec/interfaces/not-a-number/restart", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// =========================================================================
// HandleGetIPSecInterface (single) -- mux.Vars id validation
// =========================================================================

func newGetSingleRouter(gw *Gateway) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/ipsec/interfaces/{id}",
		gw.HandleGetIPSecInterface).Methods(http.MethodGet)
	return r
}

func TestHandleGetIPSecInterface_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	router := newGetSingleRouter(&Gateway{})
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/interfaces/not-a-number", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

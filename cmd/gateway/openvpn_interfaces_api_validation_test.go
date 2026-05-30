package main

// Validation-branch coverage tests for the OpenVPN interfaces API
// handlers (Phase F-98). Same pattern as ipsec_interfaces_api_validation_test.go.
//
// Handlers exercised:
//   HandleGetOpenVPNInterface      -- mux.Vars id
//   HandleCreateOpenVPNInterface   -- JSON / required fields
//   HandleUpdateOpenVPNInterface   -- mux.Vars id / JSON
//   HandleDeleteOpenVPNInterface   -- mux.Vars id
//   HandleImportOpenVPNInterface   -- JSON / required fields (if present)

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// =========================================================================
// HandleCreateOpenVPNInterface
// =========================================================================

func TestHandleCreateOpenVPNInterface_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces",
		bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()

	gw.HandleCreateOpenVPNInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("expected 'Invalid request body', got %s", w.Body.String())
	}
}

func TestHandleCreateOpenVPNInterface_MissingAgentIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces",
		bytes.NewBufferString(`{"interface_name":"ovpn0"}`))
	w := httptest.NewRecorder()

	gw.HandleCreateOpenVPNInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "agent_id and interface_name are required") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleCreateOpenVPNInterface_MissingInterfaceNameReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces",
		bytes.NewBufferString(`{"agent_id":"a"}`))
	w := httptest.NewRecorder()

	gw.HandleCreateOpenVPNInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// =========================================================================
// HandleGetOpenVPNInterface / Update / Delete (id-bound)
// =========================================================================

func newOpenVPNIDRouter(gw *Gateway, method, path string,
	handler func(http.ResponseWriter, *http.Request)) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc(path, handler).Methods(method)
	return r
}

func TestHandleGetOpenVPNInterface_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newOpenVPNIDRouter(gw, http.MethodGet,
		"/api/v1/openvpn/interfaces/{id}", gw.HandleGetOpenVPNInterface)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/openvpn/interfaces/not-a-number", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid interface ID") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleUpdateOpenVPNInterface_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newOpenVPNIDRouter(gw, http.MethodPut,
		"/api/v1/openvpn/interfaces/{id}", gw.HandleUpdateOpenVPNInterface)
	req := httptest.NewRequest(http.MethodPut,
		"/api/v1/openvpn/interfaces/not-a-number",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleDeleteOpenVPNInterface_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newOpenVPNIDRouter(gw, http.MethodDelete,
		"/api/v1/openvpn/interfaces/{id}", gw.HandleDeleteOpenVPNInterface)
	req := httptest.NewRequest(http.MethodDelete,
		"/api/v1/openvpn/interfaces/not-a-number", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

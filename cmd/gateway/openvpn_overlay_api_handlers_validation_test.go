package main

// Validation-branch coverage tests for openvpn_overlay_api_handlers.go
// (Phase F-103). Same pattern.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// =========================================================================
// HandleGetOpenVPNOverlayProvider / Update / Delete / Toggle -- bad id
// =========================================================================

func newOpenVPNOverlayIDRouter(method, suffix string,
	handler func(http.ResponseWriter, *http.Request)) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/openvpn/overlay/providers/{id}"+suffix,
		handler).Methods(method)
	return r
}

func TestHandleGetOpenVPNOverlayProvider_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newOpenVPNOverlayIDRouter(http.MethodGet, "",
		gw.HandleGetOpenVPNOverlayProvider)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/openvpn/overlay/providers/not-a-number", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid provider ID") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleUpdateOpenVPNOverlayProvider_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newOpenVPNOverlayIDRouter(http.MethodPut, "",
		gw.HandleUpdateOpenVPNOverlayProvider)
	req := httptest.NewRequest(http.MethodPut,
		"/api/v1/openvpn/overlay/providers/not-a-number",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleDeleteOpenVPNOverlayProvider_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newOpenVPNOverlayIDRouter(http.MethodDelete, "",
		gw.HandleDeleteOpenVPNOverlayProvider)
	req := httptest.NewRequest(http.MethodDelete,
		"/api/v1/openvpn/overlay/providers/not-a-number", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleToggleOpenVPNOverlayProvider_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newOpenVPNOverlayIDRouter(http.MethodPost, "/toggle",
		gw.HandleToggleOpenVPNOverlayProvider)
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/openvpn/overlay/providers/not-a-number/toggle",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// =========================================================================
// HandleCreateOpenVPNOverlayProvider -- JSON / required fields
// =========================================================================

func TestHandleCreateOpenVPNOverlayProvider_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/openvpn/overlay/providers",
		bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	gw.HandleCreateOpenVPNOverlayProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleCreateOpenVPNOverlayProvider_MissingAgentIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/openvpn/overlay/providers",
		bytes.NewBufferString(`{"name":"test"}`))
	w := httptest.NewRecorder()
	gw.HandleCreateOpenVPNOverlayProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "agent_id and name are required") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleCreateOpenVPNOverlayProvider_MissingNameReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/openvpn/overlay/providers",
		bytes.NewBufferString(`{"agent_id":"a"}`))
	w := httptest.NewRecorder()
	gw.HandleCreateOpenVPNOverlayProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// =========================================================================
// HandleGetOpenVPNOverlayExit / Update / Delete -- bad id
// =========================================================================

func newOpenVPNExitIDRouter(method string,
	handler func(http.ResponseWriter, *http.Request)) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/openvpn/overlay/exits/{id}",
		handler).Methods(method)
	return r
}

func TestHandleGetOpenVPNOverlayExit_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newOpenVPNExitIDRouter(http.MethodGet,
		gw.HandleGetOpenVPNOverlayExit)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/openvpn/overlay/exits/not-a-number", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleUpdateOpenVPNOverlayExit_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newOpenVPNExitIDRouter(http.MethodPut,
		gw.HandleUpdateOpenVPNOverlayExit)
	req := httptest.NewRequest(http.MethodPut,
		"/api/v1/openvpn/overlay/exits/not-a-number",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleDeleteOpenVPNOverlayExit_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newOpenVPNExitIDRouter(http.MethodDelete,
		gw.HandleDeleteOpenVPNOverlayExit)
	req := httptest.NewRequest(http.MethodDelete,
		"/api/v1/openvpn/overlay/exits/not-a-number", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

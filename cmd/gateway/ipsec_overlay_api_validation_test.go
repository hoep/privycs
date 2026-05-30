package main

// Validation-branch coverage tests for ipsec_overlay_api.go (Phase F-111).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// =========================================================================
// HandleGetIPSecOverlayProvider / Update / Delete -- bad path id
// =========================================================================

func newIPSecOverlayProviderRouter(method string,
	handler func(http.ResponseWriter, *http.Request)) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/ipsec/overlay/providers/{id}",
		handler).Methods(method)
	return r
}

func TestHandleGetIPSecOverlayProvider_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newIPSecOverlayProviderRouter(http.MethodGet,
		gw.HandleGetIPSecOverlayProvider)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/overlay/providers/not-a-number", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid provider ID") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleUpdateIPSecOverlayProvider_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newIPSecOverlayProviderRouter(http.MethodPut,
		gw.HandleUpdateIPSecOverlayProvider)
	req := httptest.NewRequest(http.MethodPut,
		"/api/v1/ipsec/overlay/providers/not-a-number",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleDeleteIPSecOverlayProvider_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newIPSecOverlayProviderRouter(http.MethodDelete,
		gw.HandleDeleteIPSecOverlayProvider)
	req := httptest.NewRequest(http.MethodDelete,
		"/api/v1/ipsec/overlay/providers/not-a-number", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// =========================================================================
// HandleCreateIPSecOverlayProvider -- JSON + required-field validation
// =========================================================================

func TestHandleCreateIPSecOverlayProvider_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/ipsec/overlay/providers",
		bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	gw.HandleCreateIPSecOverlayProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleCreateIPSecOverlayProvider_MissingAgentIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/ipsec/overlay/providers",
		bytes.NewBufferString(`{"name":"x","provider_type":"mullvad","auth_method":"psk"}`))
	w := httptest.NewRecorder()
	gw.HandleCreateIPSecOverlayProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "agent_id and name are required") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleCreateIPSecOverlayProvider_MissingProviderTypeReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/ipsec/overlay/providers",
		bytes.NewBufferString(`{"agent_id":"a","name":"x","auth_method":"psk"}`))
	w := httptest.NewRecorder()
	gw.HandleCreateIPSecOverlayProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(),
		"provider_type is required (mullvad, nordvpn, custom)") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleCreateIPSecOverlayProvider_MissingAuthMethodReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/ipsec/overlay/providers",
		bytes.NewBufferString(`{"agent_id":"a","name":"x","provider_type":"mullvad"}`))
	w := httptest.NewRecorder()
	gw.HandleCreateIPSecOverlayProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(),
		"auth_method is required (psk, certificate, eap)") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

// =========================================================================
// HandleGetIPSecOverlayExit / Delete -- bad path id
// =========================================================================

func newIPSecOverlayExitRouter(method string,
	handler func(http.ResponseWriter, *http.Request)) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/ipsec/overlay/exits/{id}",
		handler).Methods(method)
	return r
}

func TestHandleGetIPSecOverlayExit_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newIPSecOverlayExitRouter(http.MethodGet,
		gw.HandleGetIPSecOverlayExit)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/overlay/exits/not-a-number", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleDeleteIPSecOverlayExit_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newIPSecOverlayExitRouter(http.MethodDelete,
		gw.HandleDeleteIPSecOverlayExit)
	req := httptest.NewRequest(http.MethodDelete,
		"/api/v1/ipsec/overlay/exits/not-a-number", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

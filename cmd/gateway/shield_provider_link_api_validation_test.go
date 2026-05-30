package main

// Validation-branch coverage tests for shield_provider_link_api.go
// (Phase F-101). Same pattern as F-97/98/99/100.
//
// Includes the pure validator validateCreateShieldLinkRequest -- all
// branches testable without any HTTP / DB infra.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// =========================================================================
// NewShieldProviderLinkManager -- trivial constructor
// =========================================================================

func TestNewShieldProviderLinkManager_BasicConstruction(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	m := NewShieldProviderLinkManager(nil, gw)
	if m == nil {
		t.Fatal("constructor returned nil")
	}
}

// =========================================================================
// validateCreateShieldLinkRequest -- pure validator
// =========================================================================

func TestValidateCreateShieldLinkRequest_Happy(t *testing.T) {
	t.Parallel()
	req := &CreateShieldLinkRequest{
		ShieldInterfaceID:   1,
		ShieldInterfaceType: "wireguard",
		ProviderType:        "openvpn",
		ProviderID:          2,
	}
	if err := validateCreateShieldLinkRequest(req); err != nil {
		t.Fatalf("expected nil err, got %v", err)
	}
}

func TestValidateCreateShieldLinkRequest_MissingShieldInterfaceID(t *testing.T) {
	t.Parallel()
	req := &CreateShieldLinkRequest{
		ShieldInterfaceType: "wireguard",
		ProviderType:        "openvpn",
		ProviderID:          1,
	}
	err := validateCreateShieldLinkRequest(req)
	if err == nil || !strings.Contains(err.Error(), "shield_interface_id") {
		t.Fatalf("expected shield_interface_id error, got %v", err)
	}
}

func TestValidateCreateShieldLinkRequest_BadShieldInterfaceType(t *testing.T) {
	t.Parallel()
	req := &CreateShieldLinkRequest{
		ShieldInterfaceID:   1,
		ShieldInterfaceType: "ipsec",
		ProviderType:        "wireguard",
		ProviderID:          1,
	}
	err := validateCreateShieldLinkRequest(req)
	if err == nil || !strings.Contains(err.Error(), "shield_interface_type") {
		t.Fatalf("expected shield_interface_type error, got %v", err)
	}
}

func TestValidateCreateShieldLinkRequest_BadProviderType(t *testing.T) {
	t.Parallel()
	req := &CreateShieldLinkRequest{
		ShieldInterfaceID:   1,
		ShieldInterfaceType: "wireguard",
		ProviderType:        "ipsec",
		ProviderID:          1,
	}
	err := validateCreateShieldLinkRequest(req)
	if err == nil || !strings.Contains(err.Error(), "provider_type") {
		t.Fatalf("expected provider_type error, got %v", err)
	}
}

func TestValidateCreateShieldLinkRequest_MissingProviderID(t *testing.T) {
	t.Parallel()
	req := &CreateShieldLinkRequest{
		ShieldInterfaceID:   1,
		ShieldInterfaceType: "wireguard",
		ProviderType:        "openvpn",
	}
	err := validateCreateShieldLinkRequest(req)
	if err == nil || !strings.Contains(err.Error(), "provider_id") {
		t.Fatalf("expected provider_id error, got %v", err)
	}
}

// =========================================================================
// HandleCreateShieldProviderLink -- JSON + delegated validation
// =========================================================================

func TestHandleCreateShieldProviderLink_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/overlay/shield-links",
		bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	gw.HandleCreateShieldProviderLink(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleCreateShieldProviderLink_ValidationFailureReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	// shield_interface_id=0 will trip the validator.
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/overlay/shield-links",
		bytes.NewBufferString(`{"shield_interface_type":"wireguard","provider_type":"openvpn","provider_id":1}`))
	w := httptest.NewRecorder()
	gw.HandleCreateShieldProviderLink(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "shield_interface_id") {
		t.Errorf("expected shield_interface_id in error, got %s", w.Body.String())
	}
}

// =========================================================================
// HandleActivateShieldProviderLink / HandleDeactivateShieldProviderLink /
// HandleDeleteShieldProviderLink -- mux.Vars id validation
// =========================================================================

func newShieldLinkIDRouter(method, suffix string,
	handler func(http.ResponseWriter, *http.Request)) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/overlay/shield-links/{id}"+suffix,
		handler).Methods(method)
	return r
}

func TestHandleActivateShieldProviderLink_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newShieldLinkIDRouter(http.MethodPost, "/activate",
		gw.HandleActivateShieldProviderLink)
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/overlay/shield-links/not-a-number/activate", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid link ID") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleDeactivateShieldProviderLink_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newShieldLinkIDRouter(http.MethodPost, "/deactivate",
		gw.HandleDeactivateShieldProviderLink)
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/overlay/shield-links/not-a-number/deactivate", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleDeleteShieldProviderLink_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newShieldLinkIDRouter(http.MethodDelete, "",
		gw.HandleDeleteShieldProviderLink)
	req := httptest.NewRequest(http.MethodDelete,
		"/api/v1/overlay/shield-links/not-a-number", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

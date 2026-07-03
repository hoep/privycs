package main

// Coverage for cmd/gateway/openvpn_overlay_api_handlers.go
// Prefix: P1OpenOverApi

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// P1OpenOverApiGateway builds a *Gateway with a sqlmock-backed DatabaseManager
// so every repository/manager call errors out, driving each handler's
// internal-error branch after request-shape validation passes.
func P1OpenOverApiGateway(t *testing.T) *Gateway {
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

func TestP1OpenOverApiHandleGetOpenVPNOverlayProviderInvalidID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn-overlay/providers/not-a-number", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-number"})
	rec := httptest.NewRecorder()

	g.HandleGetOpenVPNOverlayProvider(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid provider ID, got %d", rec.Code)
	}
}

func TestP1OpenOverApiHandleGetOpenVPNOverlayProviderDBError(t *testing.T) {
	g := P1OpenOverApiGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn-overlay/providers/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleGetOpenVPNOverlayProvider(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 on DB error, got %d", rec.Code)
	}
}

func TestP1OpenOverApiHandleCreateOpenVPNOverlayProviderInvalidJSON(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn-overlay/providers", bytes.NewBufferString("not-json"))
	rec := httptest.NewRecorder()

	g.HandleCreateOpenVPNOverlayProvider(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid JSON, got %d", rec.Code)
	}
}

func TestP1OpenOverApiHandleCreateOpenVPNOverlayProviderMissingFields(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn-overlay/providers", bytes.NewBufferString(`{"name":""}`))
	rec := httptest.NewRecorder()

	g.HandleCreateOpenVPNOverlayProvider(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing agent_id/name, got %d", rec.Code)
	}
}

func TestP1OpenOverApiHandleCreateOpenVPNOverlayProviderValidationFailed(t *testing.T) {
	g := &Gateway{}
	body := `{"agent_id":"agent-1","name":"test provider !!","provider_type":"mullvad","auth_type":"certificate"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn-overlay/providers", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()

	g.HandleCreateOpenVPNOverlayProvider(rec, req)

	// The "!!" characters fail the entity's name-format validation before any
	// DB call, so a zero-value Gateway (no dbManager) is safe here.
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid provider name format, got %d", rec.Code)
	}
}

func TestP1OpenOverApiHandleCreateOpenVPNOverlayProviderDBError(t *testing.T) {
	g := P1OpenOverApiGateway(t)
	body := `{"agent_id":"agent-1","name":"testprovider1","provider_type":"mullvad","auth_type":"certificate"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn-overlay/providers", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()

	g.HandleCreateOpenVPNOverlayProvider(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 on DB error, got %d", rec.Code)
	}
}

func TestP1OpenOverApiHandleUpdateOpenVPNOverlayProviderInvalidID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn-overlay/providers/not-a-number", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-number"})
	rec := httptest.NewRecorder()

	g.HandleUpdateOpenVPNOverlayProvider(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid provider ID, got %d", rec.Code)
	}
}

func TestP1OpenOverApiHandleUpdateOpenVPNOverlayProviderInvalidJSON(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn-overlay/providers/1", bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleUpdateOpenVPNOverlayProvider(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid JSON body, got %d", rec.Code)
	}
}

func TestP1OpenOverApiHandleUpdateOpenVPNOverlayProviderDBError(t *testing.T) {
	g := P1OpenOverApiGateway(t)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn-overlay/providers/1", bytes.NewBufferString(`{"name":"updated"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleUpdateOpenVPNOverlayProvider(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 on DB error looking up provider, got %d", rec.Code)
	}
}

func TestP1OpenOverApiHandleDeleteOpenVPNOverlayProviderInvalidID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/openvpn-overlay/providers/not-a-number", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-number"})
	rec := httptest.NewRecorder()

	g.HandleDeleteOpenVPNOverlayProvider(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid provider ID, got %d", rec.Code)
	}
}

func TestP1OpenOverApiHandleDeleteOpenVPNOverlayProviderDBError(t *testing.T) {
	g := P1OpenOverApiGateway(t)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/openvpn-overlay/providers/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleDeleteOpenVPNOverlayProvider(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 on DB error, got %d", rec.Code)
	}
}

func TestP1OpenOverApiHandleToggleOpenVPNOverlayProviderInvalidID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn-overlay/providers/not-a-number/toggle", bytes.NewBufferString(`{"enabled":true}`))
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-number"})
	rec := httptest.NewRecorder()

	g.HandleToggleOpenVPNOverlayProvider(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid provider ID, got %d", rec.Code)
	}
}

func TestP1OpenOverApiHandleToggleOpenVPNOverlayProviderInvalidJSON(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn-overlay/providers/1/toggle", bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleToggleOpenVPNOverlayProvider(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid JSON body, got %d", rec.Code)
	}
}

func TestP1OpenOverApiHandleToggleOpenVPNOverlayProviderDBError(t *testing.T) {
	g := P1OpenOverApiGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn-overlay/providers/1/toggle", bytes.NewBufferString(`{"enabled":true}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleToggleOpenVPNOverlayProvider(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 on DB error, got %d", rec.Code)
	}
}

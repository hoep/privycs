package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func p1OpenInteContNewGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
}

// --- updateOpenVPNInterfaceStatus ---

func TestP1OpenInteContUpdateOpenVPNInterfaceStatus_DBError(t *testing.T) {
	g := p1OpenInteContNewGateway(t)
	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	// UpdateStatus fails against the mock DB; the function only logs the
	// error and does not return anything, so this just verifies no panic.
	g.updateOpenVPNInterfaceStatus(context.Background(), repo, 1, "active")
}

// --- HandleStartOpenVPNInterface ---

func TestP1OpenInteContHandleStartOpenVPNInterface_InvalidID(t *testing.T) {
	g := p1OpenInteContNewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/abc/start", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()
	g.HandleStartOpenVPNInterface(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1OpenInteContHandleStartOpenVPNInterface_DBError(t *testing.T) {
	g := p1OpenInteContNewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/1/start", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()
	g.HandleStartOpenVPNInterface(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rec.Code)
	}
}

// --- HandleStopOpenVPNInterface ---

func TestP1OpenInteContHandleStopOpenVPNInterface_InvalidID(t *testing.T) {
	g := p1OpenInteContNewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/abc/stop", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()
	g.HandleStopOpenVPNInterface(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1OpenInteContHandleStopOpenVPNInterface_DBError(t *testing.T) {
	g := p1OpenInteContNewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/1/stop", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()
	g.HandleStopOpenVPNInterface(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rec.Code)
	}
}

// --- HandleRestartOpenVPNInterface ---

func TestP1OpenInteContHandleRestartOpenVPNInterface_InvalidID(t *testing.T) {
	g := p1OpenInteContNewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/abc/restart", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()
	g.HandleRestartOpenVPNInterface(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1OpenInteContHandleRestartOpenVPNInterface_DBError(t *testing.T) {
	g := p1OpenInteContNewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/1/restart", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()
	g.HandleRestartOpenVPNInterface(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rec.Code)
	}
}

// --- HandleGetOpenVPNInterfaceStatus ---

func TestP1OpenInteContHandleGetOpenVPNInterfaceStatus_InvalidID(t *testing.T) {
	g := p1OpenInteContNewGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/interfaces/abc/status", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()
	g.HandleGetOpenVPNInterfaceStatus(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1OpenInteContHandleGetOpenVPNInterfaceStatus_DBError(t *testing.T) {
	g := p1OpenInteContNewGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/interfaces/1/status", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()
	g.HandleGetOpenVPNInterfaceStatus(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rec.Code)
	}
}

// --- HandleSetOpenVPNAutostart ---

func TestP1OpenInteContHandleSetOpenVPNAutostart_BadJSON(t *testing.T) {
	g := p1OpenInteContNewGateway(t)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/interfaces/1/autostart", bytes.NewBufferString("{not json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()
	g.HandleSetOpenVPNAutostart(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1OpenInteContHandleSetOpenVPNAutostart_InvalidID(t *testing.T) {
	g := p1OpenInteContNewGateway(t)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/interfaces/abc/autostart", bytes.NewBufferString(`{"autostart":true}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()
	g.HandleSetOpenVPNAutostart(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1OpenInteContHandleSetOpenVPNAutostart_DBError(t *testing.T) {
	g := p1OpenInteContNewGateway(t)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/interfaces/1/autostart", bytes.NewBufferString(`{"autostart":true}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()
	g.HandleSetOpenVPNAutostart(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rec.Code)
	}
}

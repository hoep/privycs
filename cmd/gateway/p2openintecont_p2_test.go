package main

import (
	"bytes"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// p2OpenInteContNewGateway builds a minimal *Gateway backed by a sqlmock DB
// manager so handlers can be exercised without a real database or agent.
func p2OpenInteContNewGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
	}
}

func TestP2OpenInteContHandleStartOpenVPNInterface_InvalidID(t *testing.T) {
	g := p2OpenInteContNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/openvpn/interfaces/abc/start", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleStartOpenVPNInterface(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid id, got %d", rec.Code)
	}
}

func TestP2OpenInteContHandleStartOpenVPNInterface_DBError(t *testing.T) {
	g := p2OpenInteContNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/openvpn/interfaces/1/start", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleStartOpenVPNInterface(rec, req)

	if rec.Code < 400 {
		t.Errorf("expected error status when DB has no rows/errors, got %d", rec.Code)
	}
}

func TestP2OpenInteContHandleStopOpenVPNInterface_InvalidID(t *testing.T) {
	g := p2OpenInteContNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/openvpn/interfaces/xyz/stop", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "xyz"})
	rec := httptest.NewRecorder()

	g.HandleStopOpenVPNInterface(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid id, got %d", rec.Code)
	}
}

func TestP2OpenInteContHandleRestartOpenVPNInterface_InvalidID(t *testing.T) {
	g := p2OpenInteContNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/openvpn/interfaces/xyz/restart", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "xyz"})
	rec := httptest.NewRecorder()

	g.HandleRestartOpenVPNInterface(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid id, got %d", rec.Code)
	}
}

func TestP2OpenInteContHandleGetOpenVPNInterfaceStatus_InvalidID(t *testing.T) {
	g := p2OpenInteContNewGateway(t)
	req := httptest.NewRequest("GET", "/api/v1/openvpn/interfaces/xyz/status", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "xyz"})
	rec := httptest.NewRecorder()

	g.HandleGetOpenVPNInterfaceStatus(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid id, got %d", rec.Code)
	}
}

func TestP2OpenInteContHandleSetOpenVPNAutostart_InvalidBody(t *testing.T) {
	g := p2OpenInteContNewGateway(t)
	req := httptest.NewRequest("PUT", "/api/v1/openvpn/interfaces/1/autostart", bytes.NewBufferString("{not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleSetOpenVPNAutostart(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid body, got %d", rec.Code)
	}
}

func TestP2OpenInteContHandleSetOpenVPNAutostart_InvalidID(t *testing.T) {
	g := p2OpenInteContNewGateway(t)
	req := httptest.NewRequest("PUT", "/api/v1/openvpn/interfaces/abc/autostart", bytes.NewBufferString(`{"autostart":true}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleSetOpenVPNAutostart(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid id, got %d", rec.Code)
	}
}

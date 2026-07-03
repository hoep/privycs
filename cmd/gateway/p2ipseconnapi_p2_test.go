package main

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// p2IpseConnApiNewGateway builds a *Gateway with a sqlmock-backed dbManager
// (no expectations registered) so handler code exercises its DB-error path
// deterministically without hitting a real database.
func p2IpseConnApiNewGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

// --- HandleCreateIPSecConnection ---

func TestP2IpseConnApiHandleCreateIPSecConnection_InvalidInterfaceID(t *testing.T) {
	g := p2IpseConnApiNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/ipsec/interfaces/abc/connections", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleCreateIPSecConnection(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid interface ID, got %d", rec.Code)
	}
}

func TestP2IpseConnApiHandleCreateIPSecConnection_InvalidBody(t *testing.T) {
	g := p2IpseConnApiNewGateway(t)
	body := strings.NewReader("{not json")
	req := httptest.NewRequest("POST", "/api/v1/ipsec/interfaces/1/connections", body)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleCreateIPSecConnection(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid JSON body, got %d", rec.Code)
	}
}

// --- HandleDeleteIPSecConnection ---

func TestP2IpseConnApiHandleDeleteIPSecConnection_InvalidID(t *testing.T) {
	g := p2IpseConnApiNewGateway(t)
	req := httptest.NewRequest("DELETE", "/api/v1/ipsec/connections/abc", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleDeleteIPSecConnection(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid connection ID, got %d", rec.Code)
	}
}

func TestP2IpseConnApiHandleDeleteIPSecConnection_DBError(t *testing.T) {
	g := p2IpseConnApiNewGateway(t)
	req := httptest.NewRequest("DELETE", "/api/v1/ipsec/connections/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleDeleteIPSecConnection(rec, req)

	if rec.Code != 500 && rec.Code != 404 {
		t.Errorf("expected 500 or 404 from unmocked DB error path, got %d", rec.Code)
	}
}

// --- HandleUpdateIPSecConnection ---

func TestP2IpseConnApiHandleUpdateIPSecConnection_InvalidID(t *testing.T) {
	g := p2IpseConnApiNewGateway(t)
	req := httptest.NewRequest("PUT", "/api/v1/ipsec/connections/abc", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleUpdateIPSecConnection(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid connection ID, got %d", rec.Code)
	}
}

func TestP2IpseConnApiHandleUpdateIPSecConnection_InvalidBody(t *testing.T) {
	g := p2IpseConnApiNewGateway(t)
	body := strings.NewReader("{not json")
	req := httptest.NewRequest("PUT", "/api/v1/ipsec/connections/1", body)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleUpdateIPSecConnection(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid JSON body, got %d", rec.Code)
	}
}

// --- HandleInitiateIPSecConnection ---

func TestP2IpseConnApiHandleInitiateIPSecConnection_InvalidID(t *testing.T) {
	g := p2IpseConnApiNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/ipsec/connections/abc/initiate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleInitiateIPSecConnection(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid connection ID, got %d", rec.Code)
	}
}

func TestP2IpseConnApiHandleInitiateIPSecConnection_DBError(t *testing.T) {
	g := p2IpseConnApiNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/ipsec/connections/1/initiate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleInitiateIPSecConnection(rec, req)

	if rec.Code != 500 && rec.Code != 404 {
		t.Errorf("expected 500 or 404 from unmocked DB error path, got %d", rec.Code)
	}
}

// --- HandleTerminateIPSecConnection ---

func TestP2IpseConnApiHandleTerminateIPSecConnection_InvalidID(t *testing.T) {
	g := p2IpseConnApiNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/ipsec/connections/abc/terminate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleTerminateIPSecConnection(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid connection ID, got %d", rec.Code)
	}
}

func TestP2IpseConnApiHandleTerminateIPSecConnection_DBError(t *testing.T) {
	g := p2IpseConnApiNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/ipsec/connections/1/terminate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleTerminateIPSecConnection(rec, req)

	if rec.Code != 500 && rec.Code != 404 {
		t.Errorf("expected 500 or 404 from unmocked DB error path, got %d", rec.Code)
	}
}

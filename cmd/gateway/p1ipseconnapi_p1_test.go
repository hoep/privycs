package main

// Coverage tests for ipsec_connections_api.go (Phase P1 batch).
//
// Covered HTTP handlers: HandleCreateIPSecConnection,
// HandleDeleteIPSecConnection, HandleUpdateIPSecConnection,
// HandleInitiateIPSecConnection, HandleTerminateIPSecConnection.
//
// Every handler parses and validates the {id} path parameter before
// touching the database, twin-clone guard, or agent connection, so the
// bad-ID (400) branch is safe to exercise against a zero-value *Gateway.
// HandleInitiateIPSecConnection / HandleTerminateIPSecConnection go
// straight from a valid ID to g.getIPSecConnectionByID, so their DB-error
// (500) branch is additionally exercised against the shared unconfigured
// sqlmock DatabaseManager.

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func TestP1IpseConnApi_HandleCreateIPSecConnection_BadID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleCreateIPSecConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1IpseConnApi_HandleDeleteIPSecConnection_BadID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1IpseConnApi_HandleUpdateIPSecConnection_BadID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleUpdateIPSecConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1IpseConnApi_HandleInitiateIPSecConnection_BadID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleInitiateIPSecConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1IpseConnApi_HandleInitiateIPSecConnection_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleInitiateIPSecConnection(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1IpseConnApi_HandleTerminateIPSecConnection_BadID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleTerminateIPSecConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1IpseConnApi_HandleTerminateIPSecConnection_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleTerminateIPSecConnection(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

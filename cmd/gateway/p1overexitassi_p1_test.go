package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func p1OverExitAssiNewGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
}

// --- exitAssignmentNullIfZero ---

func TestP1OverExitAssiExitAssignmentNullIfZero(t *testing.T) {
	if got := exitAssignmentNullIfZero(0); got != nil {
		t.Errorf("expected nil for zero, got %v", got)
	}
	if got := exitAssignmentNullIfZero(5); got != 5 {
		t.Errorf("expected 5, got %v", got)
	}
	if got := exitAssignmentNullIfZero(-1); got != -1 {
		t.Errorf("expected -1, got %v", got)
	}
}

// --- exitAssignmentNullIfEmpty ---

func TestP1OverExitAssiExitAssignmentNullIfEmpty(t *testing.T) {
	if got := exitAssignmentNullIfEmpty(""); got != nil {
		t.Errorf("expected nil for empty string, got %v", got)
	}
	if got := exitAssignmentNullIfEmpty("hello"); got != "hello" {
		t.Errorf("expected 'hello', got %v", got)
	}
}

// --- isExitAssignmentUniqueViolation ---

// --- HandleGetExitAssignments ---

func TestP1OverExitAssiHandleGetExitAssignments_MissingParams(t *testing.T) {
	g := p1OverExitAssiNewGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/interface-exits", nil)
	rec := httptest.NewRecorder()
	g.HandleGetExitAssignments(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1OverExitAssiHandleGetExitAssignments_InvalidInterfaceID(t *testing.T) {
	g := p1OverExitAssiNewGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/interface-exits?interface_id=abc&interface_vpn_type=wireguard", nil)
	rec := httptest.NewRecorder()
	g.HandleGetExitAssignments(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1OverExitAssiHandleGetExitAssignments_InvalidVPNType(t *testing.T) {
	g := p1OverExitAssiNewGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/interface-exits?interface_id=1&interface_vpn_type=bogus", nil)
	rec := httptest.NewRecorder()
	g.HandleGetExitAssignments(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1OverExitAssiHandleGetExitAssignments_DBError(t *testing.T) {
	g := p1OverExitAssiNewGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/interface-exits?interface_id=1&interface_vpn_type=ipsec", nil)
	rec := httptest.NewRecorder()
	g.HandleGetExitAssignments(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rec.Code)
	}
}

// --- HandleCreateExitAssignment ---

func TestP1OverExitAssiHandleCreateExitAssignment_BadJSON(t *testing.T) {
	g := p1OverExitAssiNewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/interface-exits", bytes.NewBufferString("{not json"))
	rec := httptest.NewRecorder()
	g.HandleCreateExitAssignment(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1OverExitAssiHandleCreateExitAssignment_MissingFields(t *testing.T) {
	g := p1OverExitAssiNewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/interface-exits", bytes.NewBufferString(`{}`))
	rec := httptest.NewRecorder()
	g.HandleCreateExitAssignment(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1OverExitAssiHandleCreateExitAssignment_InvalidInterfaceVPNType(t *testing.T) {
	g := p1OverExitAssiNewGateway(t)
	body := `{"interface_id":1,"interface_vpn_type":"bogus","exit_id":"e1","exit_vpn_type":"wireguard"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/interface-exits", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	g.HandleCreateExitAssignment(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1OverExitAssiHandleCreateExitAssignment_InvalidExitVPNType(t *testing.T) {
	g := p1OverExitAssiNewGateway(t)
	body := `{"interface_id":1,"interface_vpn_type":"wireguard","exit_id":"e1","exit_vpn_type":"bogus"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/interface-exits", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	g.HandleCreateExitAssignment(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1OverExitAssiHandleCreateExitAssignment_InterfaceNotFound(t *testing.T) {
	g := p1OverExitAssiNewGateway(t)
	body := `{"interface_id":1,"interface_vpn_type":"wireguard","exit_id":"e1","exit_vpn_type":"wireguard"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/interface-exits", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	g.HandleCreateExitAssignment(rec, req)
	// With the mock DB erroring on the interface-exists check, the handler
	// treats it as "not found".
	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

// --- HandleUpdateExitAssignment ---

func TestP1OverExitAssiHandleUpdateExitAssignment_InvalidID(t *testing.T) {
	g := p1OverExitAssiNewGateway(t)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/overlay/interface-exits/abc", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()
	g.HandleUpdateExitAssignment(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1OverExitAssiHandleUpdateExitAssignment_BadJSON(t *testing.T) {
	g := p1OverExitAssiNewGateway(t)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/overlay/interface-exits/1", bytes.NewBufferString("{not json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()
	g.HandleUpdateExitAssignment(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1OverExitAssiHandleUpdateExitAssignment_DBErrorTreatedAsNotFound(t *testing.T) {
	g := p1OverExitAssiNewGateway(t)
	body := `{"priority":50}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/overlay/interface-exits/1", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()
	g.HandleUpdateExitAssignment(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

// --- HandleDeleteExitAssignment ---

func TestP1OverExitAssiHandleDeleteExitAssignment_InvalidID(t *testing.T) {
	g := p1OverExitAssiNewGateway(t)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/overlay/interface-exits/abc", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()
	g.HandleDeleteExitAssignment(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1OverExitAssiHandleDeleteExitAssignment_DBError(t *testing.T) {
	g := p1OverExitAssiNewGateway(t)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/overlay/interface-exits/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()
	g.HandleDeleteExitAssignment(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rec.Code)
	}
}

// --- HandleGetInterfacesForExit ---

func TestP1OverExitAssiHandleGetInterfacesForExit_MissingParams(t *testing.T) {
	g := p1OverExitAssiNewGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/exit-interfaces", nil)
	rec := httptest.NewRecorder()
	g.HandleGetInterfacesForExit(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1OverExitAssiHandleGetInterfacesForExit_InvalidVPNType(t *testing.T) {
	g := p1OverExitAssiNewGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/exit-interfaces?exit_id=e1&exit_vpn_type=bogus", nil)
	rec := httptest.NewRecorder()
	g.HandleGetInterfacesForExit(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1OverExitAssiHandleGetInterfacesForExit_DBError(t *testing.T) {
	g := p1OverExitAssiNewGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/exit-interfaces?exit_id=e1&exit_vpn_type=wireguard", nil)
	rec := httptest.NewRecorder()
	g.HandleGetInterfacesForExit(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rec.Code)
	}
}

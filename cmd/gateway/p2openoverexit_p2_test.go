package main

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// p2OpenOverExitNewGateway builds a *Gateway with a sqlmock-backed dbManager
// (no expectations registered) so handler code exercises its DB-error path
// deterministically without hitting a real database.
func p2OpenOverExitNewGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

// --- HandleActivateOpenVPNOverlayExit ---

func TestP2OpenOverExitHandleActivateOpenVPNOverlayExit_InvalidID(t *testing.T) {
	g := p2OpenOverExitNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/openvpn-overlay/exits/abc/activate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleActivateOpenVPNOverlayExit(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid exit ID, got %d", rec.Code)
	}
}

func TestP2OpenOverExitHandleActivateOpenVPNOverlayExit_DBError(t *testing.T) {
	g := p2OpenOverExitNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/openvpn-overlay/exits/1/activate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleActivateOpenVPNOverlayExit(rec, req)

	if rec.Code != 404 {
		t.Errorf("expected 404 (exit not found via unmocked DB), got %d", rec.Code)
	}
}

// --- HandleDeactivateOpenVPNOverlayExit ---

func TestP2OpenOverExitHandleDeactivateOpenVPNOverlayExit_InvalidID(t *testing.T) {
	g := p2OpenOverExitNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/openvpn-overlay/exits/abc/deactivate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleDeactivateOpenVPNOverlayExit(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid exit ID, got %d", rec.Code)
	}
}

func TestP2OpenOverExitHandleDeactivateOpenVPNOverlayExit_DBError(t *testing.T) {
	g := p2OpenOverExitNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/openvpn-overlay/exits/1/deactivate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleDeactivateOpenVPNOverlayExit(rec, req)

	if rec.Code != 404 {
		t.Errorf("expected 404 (exit not found via unmocked DB), got %d", rec.Code)
	}
}

// --- HandleGetOpenVPNOverlayExitStatus ---

func TestP2OpenOverExitHandleGetOpenVPNOverlayExitStatus_InvalidID(t *testing.T) {
	g := p2OpenOverExitNewGateway(t)
	req := httptest.NewRequest("GET", "/api/v1/openvpn-overlay/exits/abc/status", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleGetOpenVPNOverlayExitStatus(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid exit ID, got %d", rec.Code)
	}
}

func TestP2OpenOverExitHandleGetOpenVPNOverlayExitStatus_DBError(t *testing.T) {
	g := p2OpenOverExitNewGateway(t)
	req := httptest.NewRequest("GET", "/api/v1/openvpn-overlay/exits/1/status", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleGetOpenVPNOverlayExitStatus(rec, req)

	if rec.Code != 404 {
		t.Errorf("expected 404 (exit not found via unmocked DB), got %d", rec.Code)
	}
}

// --- HandleRenameOpenVPNOverlayExit ---

func TestP2OpenOverExitHandleRenameOpenVPNOverlayExit_InvalidID(t *testing.T) {
	g := p2OpenOverExitNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/openvpn-overlay/exits/abc/rename", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleRenameOpenVPNOverlayExit(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid exit ID, got %d", rec.Code)
	}
}

func TestP2OpenOverExitHandleRenameOpenVPNOverlayExit_InvalidBody(t *testing.T) {
	g := p2OpenOverExitNewGateway(t)
	body := strings.NewReader("{not json")
	req := httptest.NewRequest("POST", "/api/v1/openvpn-overlay/exits/1/rename", body)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleRenameOpenVPNOverlayExit(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid JSON body, got %d", rec.Code)
	}
}

func TestP2OpenOverExitHandleRenameOpenVPNOverlayExit_EmptyNewName(t *testing.T) {
	g := p2OpenOverExitNewGateway(t)
	body := strings.NewReader(`{"new_exit_name":""}`)
	req := httptest.NewRequest("POST", "/api/v1/openvpn-overlay/exits/1/rename", body)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleRenameOpenVPNOverlayExit(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for empty new_exit_name, got %d", rec.Code)
	}
}

func TestP2OpenOverExitHandleRenameOpenVPNOverlayExit_InvalidCharacters(t *testing.T) {
	g := p2OpenOverExitNewGateway(t)
	body := strings.NewReader(`{"new_exit_name":"bad name; rm -rf"}`)
	req := httptest.NewRequest("POST", "/api/v1/openvpn-overlay/exits/1/rename", body)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleRenameOpenVPNOverlayExit(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for new_exit_name with invalid characters, got %d", rec.Code)
	}
}

func TestP2OpenOverExitHandleRenameOpenVPNOverlayExit_DBError(t *testing.T) {
	g := p2OpenOverExitNewGateway(t)
	body := strings.NewReader(`{"new_exit_name":"newname"}`)
	req := httptest.NewRequest("POST", "/api/v1/openvpn-overlay/exits/1/rename", body)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleRenameOpenVPNOverlayExit(rec, req)

	// The mock DB returns a generic sqlmock error (not sql.ErrNoRows / "not
	// found"), so the handler falls into its generic-error branch (500)
	// rather than the not-found branch (404).
	if rec.Code != 500 && rec.Code != 404 {
		t.Errorf("expected 500 or 404 from unmocked DB error path, got %d", rec.Code)
	}
}

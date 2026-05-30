package main

// Coverage tests for overlay_exit_assignment_api.go validation
// branches (Phase F-265).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// ---------------------------------------------------------------------------
// HandleGetExitAssignments
// ---------------------------------------------------------------------------

func TestHandleGetExitAssignments_MissingRequired_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetExitAssignments(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGetExitAssignments_BadInterfaceID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet,
		"/x?interface_id=abc&interface_vpn_type=wireguard", nil)
	w := httptest.NewRecorder()
	g.HandleGetExitAssignments(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: interface_vpn_type allow-list is {wireguard, openvpn,
// ipsec}. IPSec was added retroactively (the UI broke for IPSec
// overlay_clients before that fix) -- pin the dual-protocol contract.
func TestHandleGetExitAssignments_InvalidVPNType_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet,
		"/x?interface_id=1&interface_vpn_type=telepathy", nil)
	w := httptest.NewRecorder()
	g.HandleGetExitAssignments(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "ipsec") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleCreateExitAssignment
// ---------------------------------------------------------------------------

func TestHandleCreateExitAssignment_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleCreateExitAssignment(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateExitAssignment_MissingRequired_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleCreateExitAssignment(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateExitAssignment_InvalidInterfaceVPNType_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"interface_id":1,"interface_vpn_type":"telepathy","exit_id":"x","exit_vpn_type":"wireguard"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateExitAssignment(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: exit_vpn_type allow-list is {wireguard, openvpn} --
// IPSec exits aren't supported (IPSec is connection-oriented, can't
// be aggregated like overlay providers).
func TestHandleCreateExitAssignment_InvalidExitVPNType_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"interface_id":1,"interface_vpn_type":"wireguard","exit_id":"x","exit_vpn_type":"ipsec"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateExitAssignment(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleUpdateExitAssignment
// ---------------------------------------------------------------------------

func TestHandleUpdateExitAssignment_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleUpdateExitAssignment(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateExitAssignment_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateExitAssignment(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleDeleteExitAssignment
// ---------------------------------------------------------------------------

func TestHandleDeleteExitAssignment_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleDeleteExitAssignment(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleGetInterfacesForExit
// ---------------------------------------------------------------------------

func TestHandleGetInterfacesForExit_MissingRequired_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetInterfacesForExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGetInterfacesForExit_InvalidExitVPNType_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet,
		"/x?exit_id=x&exit_vpn_type=ipsec", nil)
	w := httptest.NewRecorder()
	g.HandleGetInterfacesForExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

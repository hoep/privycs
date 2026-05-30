package main

// Coverage tests for unified_vpn_interface_handlers.go validation
// branches that return BEFORE touching unifiedVPNRepo (Phase F-235).
//
// Pattern: all per-id handlers parse strconv.Atoi(id) first; a
// non-numeric id returns 400 without dereferencing the repo, so we
// can build a bare &Gateway{}.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func badIDVars() map[string]string {
	return map[string]string{
		"protocol": "wireguard",
		"id":       "abc",
	}
}

// ---------------------------------------------------------------------------
// HandleGetUnifiedInterface
// ---------------------------------------------------------------------------

func TestHandleGetUnifiedInterface_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, badIDVars())
	w := httptest.NewRecorder()
	g.HandleGetUnifiedInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: valid id + unknown protocol returns 400 with
// "unsupported protocol", BEFORE touching unifiedVPNRepo. This
// allows the dispatcher to reject unknown variants cheaply.
func TestHandleGetUnifiedInterface_UnsupportedProtocol_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{
		"protocol": "telepathy",
		"id":       "1",
	})
	w := httptest.NewRecorder()
	g.HandleGetUnifiedInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "unsupported protocol") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleCreateUnifiedInterface
// ---------------------------------------------------------------------------

func TestHandleCreateUnifiedInterface_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleCreateUnifiedInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateUnifiedInterface_MissingProtocol_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleCreateUnifiedInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "protocol") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestHandleCreateUnifiedInterface_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"protocol":"wireguard"}`))
	w := httptest.NewRecorder()
	g.HandleCreateUnifiedInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "agent_id") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestHandleCreateUnifiedInterface_MissingInterfaceName_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"protocol":"wireguard","agent_id":"a-1"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateUnifiedInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "interface_name") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleUpdateUnifiedInterface
// ---------------------------------------------------------------------------

func TestHandleUpdateUnifiedInterface_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, badIDVars())
	w := httptest.NewRecorder()
	g.HandleUpdateUnifiedInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleDeleteUnifiedInterface
// ---------------------------------------------------------------------------

func TestHandleDeleteUnifiedInterface_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, badIDVars())
	w := httptest.NewRecorder()
	g.HandleDeleteUnifiedInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleStartUnifiedInterface
// ---------------------------------------------------------------------------

func TestHandleStartUnifiedInterface_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, badIDVars())
	w := httptest.NewRecorder()
	g.HandleStartUnifiedInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleStopUnifiedInterface
// ---------------------------------------------------------------------------

func TestHandleStopUnifiedInterface_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, badIDVars())
	w := httptest.NewRecorder()
	g.HandleStopUnifiedInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleRestartUnifiedInterface
// ---------------------------------------------------------------------------

func TestHandleRestartUnifiedInterface_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, badIDVars())
	w := httptest.NewRecorder()
	g.HandleRestartUnifiedInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleGetUnifiedInterfaceStatus
// ---------------------------------------------------------------------------

func TestHandleGetUnifiedInterfaceStatus_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, badIDVars())
	w := httptest.NewRecorder()
	g.HandleGetUnifiedInterfaceStatus(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleSetUnifiedInterfaceAutostart
// ---------------------------------------------------------------------------

func TestHandleSetUnifiedInterfaceAutostart_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, badIDVars())
	w := httptest.NewRecorder()
	g.HandleSetUnifiedInterfaceAutostart(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

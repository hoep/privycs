package main

// Coverage tests for openvpn_hooks_api.go validation branches
// (Phase F-263).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// ---------------------------------------------------------------------------
// HandleGetOpenVPNHooks
// ---------------------------------------------------------------------------

func TestHandleGetOpenVPNHooks_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"interface_id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNHooks(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleUpdateOpenVPNHook
// ---------------------------------------------------------------------------

func TestHandleUpdateOpenVPNHook_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{
		"interface_id": "abc",
		"hook_type":    "client-connect",
	})
	w := httptest.NewRecorder()
	g.HandleUpdateOpenVPNHook(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: hook_type allow-list matches OpenVPN's documented
// hook events. Unknown names rejected before DB lookup -- protects
// against typos that would silently no-op.
func TestHandleUpdateOpenVPNHook_InvalidHookType_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{
		"interface_id": "1",
		"hook_type":    "telepathy",
	})
	w := httptest.NewRecorder()
	g.HandleUpdateOpenVPNHook(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid hook type") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestHandleUpdateOpenVPNHook_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{
		"interface_id": "1",
		"hook_type":    "client-connect",
	})
	w := httptest.NewRecorder()
	g.HandleUpdateOpenVPNHook(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleOpenVPNAuthHook
// ---------------------------------------------------------------------------

func TestHandleOpenVPNAuthHook_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleOpenVPNAuthHook(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleOpenVPNAuthHook_MissingRequired_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleOpenVPNAuthHook(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "interface_name") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

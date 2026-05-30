package main

// Coverage tests for additional openvpn_overlay_api_handlers
// (Phase F-222).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func TestHandleActivateOpenVPNOverlayExit_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleActivateOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleDeactivateOpenVPNOverlayExit_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleDeactivateOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGetOpenVPNOverlayExitStatus_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNOverlayExitStatus(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleRenameOpenVPNOverlayExit_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleRenameOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleRenameOpenVPNOverlayExit_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleRenameOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleRenameOpenVPNOverlayExit_EmptyName_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"new_exit_name":""}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleRenameOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "is required") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

// CONTRACT PIN: namespace-unsafe characters in new_exit_name MUST
// be rejected. The character allow-list is the only defence
// between an admin's typo and a shell-injection on the agent
// during `ip netns add`.
func TestHandleRenameOpenVPNOverlayExit_InvalidChars_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	for _, bad := range []string{
		`{"new_exit_name":"x;rm -rf /"}`,
		`{"new_exit_name":"x with space"}`,
		`{"new_exit_name":"x|pipe"}`,
		`{"new_exit_name":"x$inject"}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(bad))
		req = mux.SetURLVars(req, map[string]string{"id": "1"})
		w := httptest.NewRecorder()
		g.HandleRenameOpenVPNOverlayExit(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("body=%s: want 400, got %d", bad, w.Code)
		}
		if !strings.Contains(w.Body.String(), "invalid characters") {
			t.Errorf("body=%s: wording missing: %s", bad, w.Body.String())
		}
	}
}

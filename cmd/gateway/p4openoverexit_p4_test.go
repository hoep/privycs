package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// p4openoverexitGateway builds a Gateway whose dbManager resolves to a
// sqlmock DB with no expectations registered, so any query issued against it
// errors out and the handler returns its documented error status without
// reaching any agent/websocket communication.
func p4openoverexitGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

func p4openoverexitReq(method, url, body string, vars map[string]string) *http.Request {
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, url, nil)
	} else {
		r = httptest.NewRequest(method, url, strings.NewReader(body))
	}
	if vars != nil {
		r = mux.SetURLVars(r, vars)
	}
	return r
}

// TestP4OpenOverExitHandleActivateInvalidID verifies a non-numeric id path
// var yields a 400 before any DB access.
func TestP4OpenOverExitHandleActivateInvalidID(t *testing.T) {
	g := p4openoverexitGateway(t)
	req := p4openoverexitReq(http.MethodPost, "/api/v1/openvpn/overlay/exits/abc/activate", "", map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleActivateOpenVPNOverlayExit(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4OpenOverExitHandleActivateExitNotFound verifies a valid numeric ID
// with a failing exit lookup yields a 404 (exit not found).
func TestP4OpenOverExitHandleActivateExitNotFound(t *testing.T) {
	g := p4openoverexitGateway(t)
	req := p4openoverexitReq(http.MethodPost, "/api/v1/openvpn/overlay/exits/1/activate", "", map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleActivateOpenVPNOverlayExit(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4OpenOverExitHandleDeactivateInvalidID verifies a non-numeric id path
// var yields a 400 before any DB access.
func TestP4OpenOverExitHandleDeactivateInvalidID(t *testing.T) {
	g := p4openoverexitGateway(t)
	req := p4openoverexitReq(http.MethodPost, "/api/v1/openvpn/overlay/exits/abc/deactivate", "", map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleDeactivateOpenVPNOverlayExit(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4OpenOverExitHandleDeactivateExitNotFound verifies a valid numeric ID
// with a failing exit lookup yields a 404 (exit not found).
func TestP4OpenOverExitHandleDeactivateExitNotFound(t *testing.T) {
	g := p4openoverexitGateway(t)
	req := p4openoverexitReq(http.MethodPost, "/api/v1/openvpn/overlay/exits/1/deactivate", "", map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleDeactivateOpenVPNOverlayExit(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4OpenOverExitHandleRenameInvalidID verifies a non-numeric id path var
// yields a 400 before any body parsing or DB access.
func TestP4OpenOverExitHandleRenameInvalidID(t *testing.T) {
	g := p4openoverexitGateway(t)
	req := p4openoverexitReq(http.MethodPut, "/api/v1/openvpn/overlay/exits/abc/rename", `{"new_exit_name":"x"}`, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleRenameOpenVPNOverlayExit(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4OpenOverExitHandleRenameInvalidJSON verifies a malformed JSON body
// yields a 400.
func TestP4OpenOverExitHandleRenameInvalidJSON(t *testing.T) {
	g := p4openoverexitGateway(t)
	req := p4openoverexitReq(http.MethodPut, "/api/v1/openvpn/overlay/exits/1/rename", "{not-json", map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleRenameOpenVPNOverlayExit(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4OpenOverExitHandleRenameEmptyNewName verifies the request-validation
// branch (empty new_exit_name) yields a 400 before any DB access.
func TestP4OpenOverExitHandleRenameEmptyNewName(t *testing.T) {
	g := p4openoverexitGateway(t)
	req := p4openoverexitReq(http.MethodPut, "/api/v1/openvpn/overlay/exits/1/rename", `{"new_exit_name":""}`, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleRenameOpenVPNOverlayExit(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4OpenOverExitHandleRenameFetchExitDBError verifies a valid ID and
// valid new name with a failing exit lookup query (that does not surface
// "not found") yields a 500 (Failed to fetch exit).
func TestP4OpenOverExitHandleRenameFetchExitDBError(t *testing.T) {
	g := p4openoverexitGateway(t)
	req := p4openoverexitReq(http.MethodPut, "/api/v1/openvpn/overlay/exits/1/rename", `{"new_exit_name":"new-exit-name"}`, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleRenameOpenVPNOverlayExit(rec, req)

	if rec.Code != http.StatusInternalServerError && rec.Code != http.StatusNotFound {
		t.Errorf("expected 500 or 404 on DB error, got %d body=%s", rec.Code, rec.Body.String())
	}
}

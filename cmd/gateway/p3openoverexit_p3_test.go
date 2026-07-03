package main

// Coverage tests for openvpn_overlay_exits_lifecycle.go (P3 batch).
//
// Covers the pre-DB / first-DB-call branches of:
//   HandleActivateOpenVPNOverlayExit
//   HandleDeactivateOpenVPNOverlayExit
//   HandleRenameOpenVPNOverlayExit

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// CONTRACT PIN: a non-numeric exit id must 400 before any DB interaction.
func TestP3OpenOverExitHandleActivateInvalidID(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/overlay/exits/notanumber/activate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "notanumber"})
	w := httptest.NewRecorder()
	g.HandleActivateOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on invalid exit id, got %d", w.Code)
	}
}

// With a valid numeric id but no matching row (sqlmock errors any query),
// the exit lookup fails and the handler must 404.
func TestP3OpenOverExitHandleActivateDBErrorNotFound(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/overlay/exits/1/activate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleActivateOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404 when exit lookup fails, got %d body=%s", w.Code, w.Body.String())
	}
}

// CONTRACT PIN: a non-numeric exit id must 400 before any DB interaction.
func TestP3OpenOverExitHandleDeactivateInvalidID(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/overlay/exits/notanumber/deactivate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "notanumber"})
	w := httptest.NewRecorder()
	g.HandleDeactivateOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on invalid exit id, got %d", w.Code)
	}
}

func TestP3OpenOverExitHandleDeactivateDBErrorNotFound(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/overlay/exits/1/deactivate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleDeactivateOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404 when exit lookup fails, got %d body=%s", w.Code, w.Body.String())
	}
}

// CONTRACT PIN: a non-numeric exit id must 400 before the request body is
// even inspected.
func TestP3OpenOverExitHandleRenameInvalidID(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	body := bytes.NewBufferString(`{"new_exit_name":"newname"}`)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/overlay/exits/notanumber/rename", body)
	req = mux.SetURLVars(req, map[string]string{"id": "notanumber"})
	w := httptest.NewRecorder()
	g.HandleRenameOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on invalid exit id, got %d", w.Code)
	}
}

// CONTRACT PIN: malformed JSON body must 400 (valid id required to reach
// the body-decode branch).
func TestP3OpenOverExitHandleRenameInvalidBody(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	body := bytes.NewBufferString(`{not-json`)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/overlay/exits/1/rename", body)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleRenameOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on invalid JSON body, got %d", w.Code)
	}
}

// CONTRACT PIN: an empty new_exit_name must be rejected by the validator
// before any DB interaction.
func TestP3OpenOverExitHandleRenameEmptyNewName(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	body := bytes.NewBufferString(`{"new_exit_name":""}`)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/overlay/exits/1/rename", body)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleRenameOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on empty new_exit_name, got %d", w.Code)
	}
}

// CONTRACT PIN: names containing spaces/special characters are rejected
// by the namespace-safe validator before any DB interaction.
func TestP3OpenOverExitHandleRenameInvalidCharacters(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	body := bytes.NewBufferString(`{"new_exit_name":"bad name;rm -rf"}`)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/overlay/exits/1/rename", body)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleRenameOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on invalid characters in new_exit_name, got %d", w.Code)
	}
}

// With a valid id and valid new name, the exit lookup itself fails against
// the error-only sqlmock DB. Since the error text won't contain "not
// found", the handler falls into its generic 500 branch.
func TestP3OpenOverExitHandleRenameDBErrorOnLookup(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	body := bytes.NewBufferString(`{"new_exit_name":"validname"}`)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/overlay/exits/1/rename", body)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleRenameOpenVPNOverlayExit(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500 on generic DB lookup error, got %d body=%s", w.Code, w.Body.String())
	}
}

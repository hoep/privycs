package main

// Coverage tests for openvpn_clients_api.go validation branches
// that return BEFORE the repo call (Phase F-260).
//
// enforceNotManagedTwinClone is nil-safe when g.dbManager is nil, so
// the JSON-decode and field-validation branches that come after it
// are reachable with a bare &Gateway{}.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// ---------------------------------------------------------------------------
// HandleGetOpenVPNClient
// ---------------------------------------------------------------------------

func TestHandleGetOpenVPNClient_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNClient(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleGetOpenVPNInterfaceClients
// ---------------------------------------------------------------------------

func TestHandleGetOpenVPNInterfaceClients_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNInterfaceClients(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleCreateOpenVPNClient
// ---------------------------------------------------------------------------

func TestHandleCreateOpenVPNClient_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNClient(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateOpenVPNClient_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNClient(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateOpenVPNClient_MissingClientName_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNClient(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "client_name is required") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// CONTRACT PIN: client_name MUST NOT contain shell-meta characters.
// These would propagate into namespace names and shell-quoted exec
// args downstream -- a command-injection guardrail.
func TestHandleCreateOpenVPNClient_InvalidChars_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"client_name":"name with space"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNClient(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "invalid characters") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestHandleCreateOpenVPNClient_ShellMetaChars_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	// Shell-meta: backtick, semicolon, ampersand. Even one is fatal.
	body := `{"client_name":"name;rm"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNClient(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: post-allow-list regex rejects unicode and slashes.
// Even names that pass the shell-meta blacklist must still be
// alphanumeric+dash+underscore only.
func TestHandleCreateOpenVPNClient_UnicodeName_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"client_name":"nämé"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNClient(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleUpdateOpenVPNClient
// ---------------------------------------------------------------------------

func TestHandleUpdateOpenVPNClient_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleUpdateOpenVPNClient(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

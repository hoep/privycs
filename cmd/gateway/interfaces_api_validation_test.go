package main

// Coverage tests for interfaces_api.go HandleCreateInterface
// validation branches that return BEFORE any agent/DB call
// (Phase F-257).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandleCreateInterface_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleCreateInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateInterface_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleCreateInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "agent_id") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestHandleCreateInterface_MissingInterfaceName_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"agent_id":"a-1"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "interface_name") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// CONTRACT PIN: at least one address CIDR must be present. Without
// an address the interface has no IP layer; reject up front instead
// of letting wg-quick fail mid-setup with a cryptic error.
func TestHandleCreateInterface_MissingAddress_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"agent_id":"a-1","interface_name":"wg0"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "address") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

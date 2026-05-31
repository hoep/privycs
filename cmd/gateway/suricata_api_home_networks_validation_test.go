package main

// Coverage tests for suricata_api_home_networks_handler.go
// validation branches (Phase F-281).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func TestHandleUpdateHomeNetworks_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	g.HandleUpdateHomeNetworks(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateHomeNetworks_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.HandleUpdateHomeNetworks(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateHomeNetworks_EmptyHomeNet_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{"home_net":"   "}`))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.HandleUpdateHomeNetworks(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: home_net entries must be valid CIDR. Garbage value
// short-circuits with explicit "Invalid CIDR" message that names
// the offending network so the operator can fix it.
func TestHandleUpdateHomeNetworks_InvalidCIDR_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"home_net":"definitely-not-a-cidr"}`
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.HandleUpdateHomeNetworks(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid CIDR") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

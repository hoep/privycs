package main

// Coverage tests for domain_routing_api.go validation branches
// (Phase F-176).
//
// Covers all 4 fail-fast paths in HandleCreateDomainRoutingGroup:
//   missing agentId, bad JSON, missing group_name, missing exit_protocol,
//   bad exit_protocol, exit_id-required-for-vpn.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// ============================================================================
// F-211: more handler bad-ID/missing-AgentID validations
// ============================================================================

func TestHandleListDomainRoutingGroups_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": ""})
	w := httptest.NewRecorder()
	g.HandleListDomainRoutingGroups(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleRemoveDomainRoutingRule_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleRemoveDomainRoutingRule(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleForceSyncDomainRouting_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleForceSyncDomainRouting(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateDomainRoutingGroup_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"agentId": ""})
	w := httptest.NewRecorder()
	g.HandleCreateDomainRoutingGroup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateDomainRoutingGroup_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"agentId": "a-1"})
	w := httptest.NewRecorder()
	g.HandleCreateDomainRoutingGroup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateDomainRoutingGroup_MissingGroupName_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"exit_protocol":"wireguard","exit_id":1}`))
	req = mux.SetURLVars(req, map[string]string{"agentId": "a-1"})
	w := httptest.NewRecorder()
	g.HandleCreateDomainRoutingGroup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "group_name is required") {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}

func TestHandleCreateDomainRoutingGroup_MissingExitProtocol_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"group_name":"streaming"}`))
	req = mux.SetURLVars(req, map[string]string{"agentId": "a-1"})
	w := httptest.NewRecorder()
	g.HandleCreateDomainRoutingGroup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "exit_protocol is required") {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}

// CONTRACT PIN: exit_protocol allow-list. Drift would silently
// land bad values in the DB and crash the agent at sync.
func TestHandleCreateDomainRoutingGroup_BadExitProtocol_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"group_name":"streaming","exit_protocol":"shadowsocks"}`))
	req = mux.SetURLVars(req, map[string]string{"agentId": "a-1"})
	w := httptest.NewRecorder()
	g.HandleCreateDomainRoutingGroup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "exit_protocol must be") {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}

// CONTRACT PIN: exit_id is required for VPN protocols but
// optional for "default" (default-gateway routing). Drift would
// either require exit_id where none exists OR allow VPN
// protocols to route nowhere.
func TestHandleCreateDomainRoutingGroup_VPNRequiresExitID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	for _, proto := range []string{"wireguard", "openvpn", "ipsec"} {
		body := `{"group_name":"streaming","exit_protocol":"` + proto + `","exit_id":0}`
		req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
		req = mux.SetURLVars(req, map[string]string{"agentId": "a-1"})
		w := httptest.NewRecorder()
		g.HandleCreateDomainRoutingGroup(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("protocol=%s with exit_id=0 should fail, got %d", proto, w.Code)
		}
		if !strings.Contains(w.Body.String(), "exit_id is required") {
			t.Errorf("%s: wording missing, got %s", proto, w.Body.String())
		}
	}
}

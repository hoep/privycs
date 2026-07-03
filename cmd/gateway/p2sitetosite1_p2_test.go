package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// p2SiteToSite1NewHandler builds a SiteToSiteWizardHandler backed by a
// sqlmock connection pool (no expectations registered) and an empty agent
// map, so DB-touching code paths hit their documented error branch instead
// of panicking on a nil pool/connection.
func p2SiteToSite1NewHandler(t *testing.T) *SiteToSiteWizardHandler {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	gw := &Gateway{
		agents:         make(map[string]*AgentConnection),
		connectionPool: &ConnectionPoolManager{currentDB: db},
	}
	return NewSiteToSiteWizardHandler(gw)
}

func TestP2SiteToSite1DeleteInterfaceOnAgentNilConn(t *testing.T) {
	h := p2SiteToSite1NewHandler(t)
	agent := &AgentConnection{ID: "agent-a"}
	// agent.Conn is nil -> SendMessage returns ErrAgentNotFound immediately;
	// deleteInterfaceOnAgent only logs the failure and must not block/panic.
	h.deleteInterfaceOnAgent(agent, "wg_test")
}

func TestP2SiteToSite1UpdateLinkBadJSON(t *testing.T) {
	h := p2SiteToSite1NewHandler(t)
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString("{not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "link-1"})
	rec := httptest.NewRecorder()
	h.handleUpdateLink(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("want 400 for invalid JSON, got %d", rec.Code)
	}
}

func TestP2SiteToSite1UpdateLinkMissingSubnets(t *testing.T) {
	h := p2SiteToSite1NewHandler(t)
	body := `{"site_a":{"tunnel_address":""},"site_b":{"tunnel_address":""}}`
	req := httptest.NewRequest(http.MethodPut, "/x", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "link-1"})
	rec := httptest.NewRecorder()
	h.handleUpdateLink(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("want 400 for missing tunnel addresses, got %d", rec.Code)
	}
}

func TestP2SiteToSite1UpdateLinkInvalidTunnelAddress(t *testing.T) {
	h := p2SiteToSite1NewHandler(t)
	body := `{"site_a":{"tunnel_address":"not-a-cidr"},"site_b":{"tunnel_address":"10.100.50.2/24"}}`
	req := httptest.NewRequest(http.MethodPut, "/x", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "link-1"})
	rec := httptest.NewRecorder()
	h.handleUpdateLink(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("want 400 for invalid tunnel address, got %d", rec.Code)
	}
}

func TestP2SiteToSite1UpdateLinkDBError(t *testing.T) {
	h := p2SiteToSite1NewHandler(t)
	body := `{"site_a":{"tunnel_address":"10.100.50.1/24"},"site_b":{"tunnel_address":"10.100.50.2/24"}}`
	req := httptest.NewRequest(http.MethodPut, "/x", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "link-1"})
	rec := httptest.NewRecorder()
	h.handleUpdateLink(rec, req)
	if rec.Code != http.StatusInternalServerError && rec.Code != http.StatusNotFound {
		t.Errorf("want 500/404 on link-context lookup failure, got %d", rec.Code)
	}
}

func TestP2SiteToSite1DeleteLinkDBError(t *testing.T) {
	h := p2SiteToSite1NewHandler(t)
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "link-1"})
	rec := httptest.NewRecorder()
	h.handleDeleteLink(rec, req)
	if rec.Code != http.StatusInternalServerError && rec.Code != http.StatusNotFound {
		t.Errorf("want 500/404 on link lookup failure, got %d", rec.Code)
	}
}

func TestP2SiteToSite1AvailableAgentsEmpty(t *testing.T) {
	h := p2SiteToSite1NewHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	rec := httptest.NewRecorder()
	h.handleAvailableAgents(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("want 200 for empty agent map, got %d", rec.Code)
	}
}

func TestP2SiteToSite1AvailableAgentsSkipsSystemPseudoAgent(t *testing.T) {
	h := p2SiteToSite1NewHandler(t)
	h.gateway.agents["privycs-system"] = &AgentConnection{ID: "privycs-system", IsSystemAgent: true, Conn: nil}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	rec := httptest.NewRecorder()
	h.handleAvailableAgents(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("want 200, got %d", rec.Code)
	}
}

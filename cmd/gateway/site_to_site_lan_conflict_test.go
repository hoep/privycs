package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// expectFreeOnAgent registers the four lookups one LAN network costs when
// nothing on the agent overlaps it.
func expectFreeOnAgent(mock sqlmock.Sqlmock, agentID string, excludeID int, hostSubnets string) {
	mock.ExpectQuery("SELECT address FROM wireguard_interfaces").
		WithArgs(agentID, excludeID).
		WillReturnRows(sqlmock.NewRows([]string{"address"}))
	mock.ExpectQuery("SELECT id, server_network FROM openvpn_interfaces").
		WithArgs(agentID, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id", "server_network"}))
	mock.ExpectQuery("SELECT id, virtual_ip_pool FROM ipsec_interfaces").
		WithArgs(agentID, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id", "virtual_ip_pool"}))
	mock.ExpectQuery("SELECT local_subnets::text FROM agent_configurations").
		WithArgs(agentID).
		WillReturnRows(sqlmock.NewRows([]string{"local_subnets"}).AddRow(hostSubnets))
}

// The demo case: Site A claims 10.18.0.0/24, which is a WireGuard interface
// network on Site B.
func TestS2SLANConflict_SiteALANIsInterfaceNetworkOnSiteB(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	h := &SiteToSiteWizardHandler{gateway: gw}
	mock.ExpectQuery("SELECT address FROM wireguard_interfaces").
		WithArgs("agent-b", 0).
		WillReturnRows(sqlmock.NewRows([]string{"address"}).AddRow("10.18.0.1/24,fd42:18::1/64"))

	a := quickLinkSide{LANNetworks: []string{" 10.18.0.0/24 "}}
	err := h.checkS2SLANsFreeOnPeerSites(context.Background(), a, quickLinkSide{}, "agent-a", "agent-b", 0, 0)
	if err == nil {
		t.Fatal("expected a conflict error")
	}
	for _, want := range []string{"Site A network 10.18.0.0/24", "in use on Site B", "10.18.0.1/24"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q does not contain %q", err, want)
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// The other direction, against an OpenVPN network on Site A.
func TestS2SLANConflict_SiteBLANIsOpenVPNNetworkOnSiteA(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	h := &SiteToSiteWizardHandler{gateway: gw}
	mock.ExpectQuery("SELECT address FROM wireguard_interfaces").
		WithArgs("agent-a", 7).
		WillReturnRows(sqlmock.NewRows([]string{"address"}))
	mock.ExpectQuery("SELECT id, server_network FROM openvpn_interfaces").
		WithArgs("agent-a", 0).
		WillReturnRows(sqlmock.NewRows([]string{"id", "server_network"}).AddRow(3, "10.100.121.254/24"))

	b := quickLinkSide{LANNetworks: []string{"10.100.121.0/25"}}
	err := h.checkS2SLANsFreeOnPeerSites(context.Background(), quickLinkSide{}, b, "agent-a", "agent-b", 7, 8)
	if err == nil || !strings.Contains(err.Error(), "Site B network 10.100.121.0/25 is already in use on Site A") {
		t.Fatalf("expected Site B conflict, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// A network the other site reported as one of its own host networks.
func TestS2SLANConflict_HostNetworkOnOtherSite(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	h := &SiteToSiteWizardHandler{gateway: gw}
	expectFreeOnAgent(mock, "agent-b", 0, `["152.53.164.0/22","2a0a:4cc0:2000:991f::/64"]`)

	a := quickLinkSide{LANNetworks: []string{"152.53.165.0/24"}}
	err := h.checkS2SLANsFreeOnPeerSites(context.Background(), a, quickLinkSide{}, "agent-a", "agent-b", 0, 0)
	if err == nil || !strings.Contains(err.Error(), "agent host network 152.53.164.0/22") {
		t.Fatalf("expected host network conflict, got %v", err)
	}
}

// On edit the link's own interface is left out (wireguard id passed as the
// exclusion), and networks free on both sites pass: the Prod FSN-US case,
// where Site A lists the link's own tunnel network.
func TestS2SLANConflict_FreeNetworksPassWithOwnInterfaceExcluded(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	h := &SiteToSiteWizardHandler{gateway: gw}
	expectFreeOnAgent(mock, "agent-b", 22, `["10.100.11.0/24"]`)
	expectFreeOnAgent(mock, "agent-a", 11, `null`)

	a := quickLinkSide{LANNetworks: []string{"10.100.255.0/31", ""}}
	b := quickLinkSide{LANNetworks: []string{"10.30.10.0/24"}}
	if err := h.checkS2SLANsFreeOnPeerSites(context.Background(), a, b, "agent-a", "agent-b", 11, 22); err != nil {
		t.Fatalf("expected no conflict, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// External devices have no stored networks: their side is skipped, and a
// gateway without a database checks nothing.
func TestS2SLANConflict_ExternalSideAndNoDatabaseSkip(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	h := &SiteToSiteWizardHandler{gateway: gw}
	a := quickLinkSide{LANNetworks: []string{"10.18.0.0/24"}}
	b := quickLinkSide{LANNetworks: []string{"10.19.0.0/24"}}
	if err := h.checkS2SLANsFreeOnPeerSites(context.Background(), a, b, "", "", 0, 0); err != nil {
		t.Fatalf("external sides: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}

	bare := &SiteToSiteWizardHandler{gateway: &Gateway{}}
	if err := bare.checkS2SLANsFreeOnPeerSites(context.Background(), a, b, "agent-a", "agent-b", 0, 0); err != nil {
		t.Fatalf("no database: %v", err)
	}
	if err := (&SiteToSiteWizardHandler{}).checkS2SLANsFreeOnSite(context.Background(), "Site A", "Site B", a.LANNetworks, "agent-b", 0); err != nil {
		t.Fatalf("no gateway: %v", err)
	}
}

// The create handler answers 400 before any link row is written.
func TestS2SLANConflict_CreateHandlerRejectsBeforeInsert(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	gw.agents = map[string]*AgentConnection{"agent-a": {ID: "agent-a"}, "agent-b": {ID: "agent-b"}}
	h := &SiteToSiteWizardHandler{gateway: gw}
	mock.ExpectQuery("SELECT address FROM wireguard_interfaces").
		WithArgs("agent-b", 0).
		WillReturnRows(sqlmock.NewRows([]string{"address"}).AddRow("10.18.0.1/24"))

	body, _ := json.Marshal(map[string]interface{}{
		"link_name": "t",
		"site_a":    map[string]interface{}{"agent_id": "agent-a", "tunnel_address": "10.99.78.1/30", "lan_networks": []string{"10.18.0.0/24"}},
		"site_b":    map[string]interface{}{"agent_id": "agent-b", "tunnel_address": "10.99.78.2/30"},
	})
	rec := httptest.NewRecorder()
	h.handleCreateQuickLink(rec, httptest.NewRequest(http.MethodPost, "/api/v1/site-to-site/quick-link", bytes.NewReader(body)))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "already in use on Site B") {
		t.Fatalf("expected 400 conflict, got %d %s", rec.Code, rec.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

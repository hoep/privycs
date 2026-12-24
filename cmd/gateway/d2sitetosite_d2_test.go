package main

import (
	"context"
	"testing"
)

// D2SiteToSite_newHandler builds a *SiteToSiteWizardHandler whose gateway's
// connection pool is backed by a sqlmock DB with no expectations registered,
// so the first query issued by any DB-backed method under test fails and the
// documented error-handling path executes.
func D2SiteToSite_newHandler(t *testing.T) *SiteToSiteWizardHandler {
	t.Helper()
	gw := &Gateway{
		connectionPool: &ConnectionPoolManager{currentDB: newSQLMockDBManager(t).GetDB()},
		agents:         make(map[string]*AgentConnection),
	}
	return &SiteToSiteWizardHandler{gateway: gw}
}

func D2SiteToSite_req() quickLinkRequest {
	return quickLinkRequest{
		SiteA: quickLinkSide{
			AgentID:     "agent-a",
			Subnet:      "10.100.50.1/24",
			LANNetworks: []string{"192.168.1.0/24"},
		},
		SiteB: quickLinkSide{
			AgentID:     "agent-b",
			Subnet:      "10.100.50.2/24",
			LANNetworks: []string{"192.168.2.0/24"},
		},
		ServerSide:          "a",
		LinkName:            "test-link",
		PersistentKeepalive: 25,
		MTU:                 1420,
	}
}

func TestD2SiteToSite_DeployQuickLink_DBError(t *testing.T) {
	h := D2SiteToSite_newHandler(t)
	agentA := &AgentConnection{ID: "agent-a"}
	agentB := &AgentConnection{ID: "agent-b"}

	// detectEndpoint fails (DB error) and there's no live connection to fall
	// back to -> endpoint resolution fails -> early "error" status update,
	// which itself is a no-op DB write (ignored). Must not panic.
	h.deployQuickLink("link-1", D2SiteToSite_req(), agentA, agentB)
}

func TestD2SiteToSite_DeployQuickLinkMixed_DBError(t *testing.T) {
	h := D2SiteToSite_newHandler(t)

	// Both sides are agent-sides (extA=false, extB=false): resolveMixedSide
	// hits detectEndpoint which fails against the mock DB with no
	// expectations, producing an early error return.
	h.deployQuickLinkMixed("link-1", D2SiteToSite_req(), false, false)
}

func TestD2SiteToSite_ApplyMixedSide_DBError(t *testing.T) {
	h := D2SiteToSite_newHandler(t)
	ctx := context.Background()
	req := D2SiteToSite_req()

	self := mixedSide{
		external: true,
		letter:   "a",
		profile:  "standard",
		pubKey:   "peerpubkey",
		endpoint: "203.0.113.9:51830",
	}
	peer := mixedSide{
		external:  false,
		letter:    "b",
		pubKey:    "otherpubkey",
		transitIP: "10.100.50.2/32",
	}

	_, err := h.applyMixedSide(ctx, "link-1", "s2s-test", req, self, peer, "")
	if err == nil {
		t.Fatal("expected error from applyMixedSide when UpdateLinkExternalSide fails against unmocked DB")
	}
}

func TestD2SiteToSite_FindAvailablePort_DBError(t *testing.T) {
	h := D2SiteToSite_newHandler(t)

	if port, err := h.findAvailablePort("agent-a"); err == nil {
		t.Fatalf("a port must not be called free when the used ones are unknown, got %d", port)
	}
}

func TestD2SiteToSite_AddPeerOnAgent_SendFails(t *testing.T) {
	h := D2SiteToSite_newHandler(t)
	agent := &AgentConnection{ID: "agent-a"} // Conn is nil -> SendMessage fails fast

	err := h.addPeerOnAgent(agent, "s2s-test", "pubkey", "203.0.113.9:51830", "10.100.50.2/32", 25, 1, "Test Peer")
	if err == nil {
		t.Fatal("expected error from addPeerOnAgent when agent has no live connection")
	}
}

func TestD2SiteToSite_RedeployLink_DBError(t *testing.T) {
	h := D2SiteToSite_newHandler(t)
	agentA := &AgentConnection{ID: "agent-a"}
	agentB := &AgentConnection{ID: "agent-b"}
	req := D2SiteToSite_req()

	// detectEndpoint fails immediately (DB error, no live connection) ->
	// early "error" status update. Must not panic.
	h.redeployLink("link-1", "s2s-test", "s2s-test", "agent-a", "agent-b", agentA, agentB, 1, 2, req, req)
}

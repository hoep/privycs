package main

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// d1SiteToSiteMockPool returns a *ConnectionPoolManager backed by a fresh
// sqlmock database with NO expectations registered, so any query issued
// against it fails immediately. This exercises the DB-error handling paths
// of SiteToSiteWizardHandler methods without a real database.
func d1SiteToSiteMockPool(t *testing.T) *ConnectionPoolManager {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &ConnectionPoolManager{currentDB: db}
}

func TestD1SiteToSite_detectEndpoint_dbErrorNoAgent(t *testing.T) {
	gw := &Gateway{connectionPool: d1SiteToSiteMockPool(t)}
	h := &SiteToSiteWizardHandler{gateway: gw}

	got := h.detectEndpoint("agent-does-not-exist")
	if got != "" {
		t.Fatalf("expected empty endpoint when DB errors and agent is not connected, got %q", got)
	}
}

func TestD1SiteToSite_findAvailablePort_dbError(t *testing.T) {
	gw := &Gateway{connectionPool: d1SiteToSiteMockPool(t)}
	h := &SiteToSiteWizardHandler{gateway: gw}

	if got, err := h.findAvailablePort("agent-x"); err == nil {
		t.Fatalf("a port must not be called free when the used ones are unknown, got %d", got)
	}
}

func TestD1SiteToSite_broadcastS2SCount_dbError(t *testing.T) {
	gw := &Gateway{connectionPool: d1SiteToSiteMockPool(t)}
	h := &SiteToSiteWizardHandler{gateway: gw}

	// CountActiveLinks errors against the unmatched mock; broadcastS2SCount
	// must log and return without panicking (no frontend clients registered).
	h.broadcastS2SCount(context.Background())
}

func TestD1SiteToSite_deployQuickLink_dbErrorEarlyReturn(t *testing.T) {
	gw := &Gateway{connectionPool: d1SiteToSiteMockPool(t)}
	h := &SiteToSiteWizardHandler{gateway: gw}

	req := quickLinkRequest{
		SiteA:      quickLinkSide{AgentID: "agent-a", Subnet: "10.100.50.1/24"},
		SiteB:      quickLinkSide{AgentID: "agent-b", Subnet: "10.100.50.2/24"},
		ServerSide: "a",
		LinkName:   "test-link",
	}

	// Both endpoints resolve to "" (DB error + no agent registered in
	// gw.agents), so deployQuickLink must update the link status to "error"
	// and return before touching any agent/network code (agentA/agentB nil
	// is therefore safe).
	h.deployQuickLink("link-1", req, nil, nil)
}

func TestD1SiteToSite_deployQuickLinkMixed_dbErrorEarlyReturn(t *testing.T) {
	gw := &Gateway{connectionPool: d1SiteToSiteMockPool(t)}
	h := &SiteToSiteWizardHandler{gateway: gw}

	req := quickLinkRequest{
		SiteA:      quickLinkSide{AgentID: "agent-a", Subnet: "10.100.50.1/24"},
		SiteB:      quickLinkSide{AgentID: "agent-b", Subnet: "10.100.50.2/24"},
		ServerSide: "a",
		LinkName:   "mixed-link",
	}

	// extA=false, extB=false: resolveMixedSide for Site A calls detectEndpoint
	// which returns "" (DB error, no agent registered), so it errors out
	// before any agent/network interaction and deployQuickLinkMixed returns
	// early via the DB-backed updateStatus closure.
	h.deployQuickLinkMixed("link-2", req, false, false)
}

func TestD1SiteToSite_applyMixedSide_externalDBError(t *testing.T) {
	gw := &Gateway{connectionPool: d1SiteToSiteMockPool(t)}
	h := &SiteToSiteWizardHandler{gateway: gw}

	req := quickLinkRequest{LinkName: "ext-link", PersistentKeepalive: 25, MTU: 1420}

	self := mixedSide{
		external:   true,
		letter:     "a",
		profile:    "standard",
		pubKey:     "selfpub",
		endpoint:   "1.2.3.4:51820",
		deviceAddr: "10.0.0.1",
		generated:  false,
	}
	peer := mixedSide{
		pubKey:    "peerpub",
		endpoint:  "5.6.7.8:51820",
		transitIP: "10.0.0.2/32",
	}

	ifaceID, err := h.applyMixedSide(context.Background(), "link-1", "s2s-ext", req, self, peer, "")
	if err == nil {
		t.Fatalf("expected error from DB failure on UpdateLinkExternalSide, got ifaceID=%d", ifaceID)
	}
}

func TestD1SiteToSite_addPeerOnAgent_sendFailsNoConn(t *testing.T) {
	gw := &Gateway{connectionPool: d1SiteToSiteMockPool(t)}
	h := &SiteToSiteWizardHandler{gateway: gw}

	// agent.Conn is nil so SendMessage fails immediately (ErrAgentNotFound)
	// without any real network I/O.
	agent := &AgentConnection{ID: "agent-a"}

	err := h.addPeerOnAgent(agent, "wg-s2s0", "pubkey", "1.2.3.4:51820", "10.0.0.2/32", 25, 1, "peer-name")
	if err == nil {
		t.Fatalf("expected error when agent has no active connection")
	}
}

func TestD1SiteToSite_redeployLink_dbErrorEarlyReturn(t *testing.T) {
	gw := &Gateway{connectionPool: d1SiteToSiteMockPool(t)}
	h := &SiteToSiteWizardHandler{gateway: gw}

	req := quickLinkRequest{
		SiteA:      quickLinkSide{Subnet: "10.100.50.1/24"},
		SiteB:      quickLinkSide{Subnet: "10.100.50.2/24"},
		ServerSide: "a",
		LinkName:   "redeploy-link",
	}

	// Both endpoints resolve to "" (DB error + no agent registered), so
	// redeployLink updates status to "error" and returns before touching
	// agentA/agentB (nil is safe here).
	h.redeployLink("link-3", "wg-s2s0", "wg-s2s0", "agent-a", "agent-b", nil, nil, 1, 2, req, req)
}

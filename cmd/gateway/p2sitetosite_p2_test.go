package main

import (
	"context"
	"testing"
	"time"
)

// TestP2SiteToSiteDeployLinkSide_EmptyAllowedIPs verifies the guard that
// refuses to deploy a peer with no AllowedIPs (neither a transit /32 nor any
// LAN network). This branch returns before any agent/DB access.
func TestP2SiteToSiteDeployLinkSide_EmptyAllowedIPs(t *testing.T) {
	g := &Gateway{}
	h := NewSiteToSiteWizardHandler(g)

	_, err := h.deployLinkSide(context.Background(), linkSideParams{
		localAgentID:    "agent-a",
		ifaceName:       "s2s-test",
		peerTransitIP:   "",
		peerLANNetworks: nil,
	})

	if err == nil {
		t.Fatal("expected error for empty AllowedIPs, got nil")
	}
}

// TestP2SiteToSitePeerHandshakeRecent_ZeroInterfaceID verifies the
// short-circuit guard that returns false without touching the repository
// when interfaceID is 0.
func TestP2SiteToSitePeerHandshakeRecent_ZeroInterfaceID(t *testing.T) {
	g := &Gateway{}
	h := NewSiteToSiteWizardHandler(g)

	got := h.peerHandshakeRecent(context.Background(), nil, 0, "somepubkey", time.Minute)
	if got {
		t.Errorf("expected false for interfaceID=0, got true")
	}
}

// TestP2SiteToSitePeerHandshakeRecent_EmptyPubKey verifies the short-circuit
// guard that returns false without touching the repository when pubKey is
// empty.
func TestP2SiteToSitePeerHandshakeRecent_EmptyPubKey(t *testing.T) {
	g := &Gateway{}
	h := NewSiteToSiteWizardHandler(g)

	got := h.peerHandshakeRecent(context.Background(), nil, 5, "", time.Minute)
	if got {
		t.Errorf("expected false for empty pubKey, got true")
	}
}

// TestP2SiteToSiteGenerateKeysOnAgent_SendFails verifies the error path when
// the agent has no live websocket connection: SendMessage fails immediately
// (no real network round trip, no timeout wait).
func TestP2SiteToSiteGenerateKeysOnAgent_SendFails(t *testing.T) {
	g := &Gateway{}
	h := NewSiteToSiteWizardHandler(g)
	agent := &AgentConnection{ID: "agent-1"} // Conn is nil -> SendMessage fails fast

	_, _, err := h.generateKeysOnAgent(agent)
	if err == nil {
		t.Fatal("expected error when agent has no connection, got nil")
	}
}

// TestP2SiteToSiteDeployInterface_SendFails verifies deployInterface surfaces
// an error when the underlying agent command cannot be sent. Uses a
// non-routing role to steer buildWireGuardConfigWithRoleMode down its legacy
// (DB-free) path.
func TestP2SiteToSiteDeployInterface_SendFails(t *testing.T) {
	g := &Gateway{}
	h := NewSiteToSiteWizardHandler(g)
	agent := &AgentConnection{ID: "agent-1"} // Conn nil -> send fails fast

	req := InterfaceCreateRequest{
		AgentID:       "agent-1",
		InterfaceName: "wg-test",
		InterfaceType: "wireguard",
		ListenPort:    51820,
		PrivateKey:    "priv",
		PublicKey:     "pub",
		Address:       []string{"10.0.0.1/24"},
	}

	_, err := h.deployInterface(context.Background(), agent, req, "", 100)
	if err == nil {
		t.Fatal("expected error when agent send fails, got nil")
	}
}

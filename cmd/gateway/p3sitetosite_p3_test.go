package main

// Coverage for cmd/gateway/site_to_site_wizard_deploy.go.
//
// PURE: deployLinkSide, peerHandshakeRecent, generateKeysOnAgent,
// deployInterface. These reach into agent WebSocket + DB calls deeper in the
// call chain, so tests are limited to branches reachable WITHOUT a live
// WebSocket connection or a populated mock DB:
//   - deployLinkSide: the "empty AllowedIPs" guard (no agent/DB calls at
//     all), and the agent-send-failure path (agent.Conn is nil, so
//     SendMessage fails fast with ErrAgentNotFound instead of blocking).
//   - peerHandshakeRecent: the interfaceID==0/pubKey=="" short-circuit (no
//     DB access), and the DB-error path with a no-expectation mock DB.
//   - generateKeysOnAgent: the agent-send-failure path (nil Conn).
//   - deployInterface: the agent-send-failure path (nil Conn); config
//     generation for a routing/server interface has no DB dependency, and
//     req.Peers is empty so the access-control DB branch is skipped.
//
// No HTTP handlers are exported from this file.

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// p3SiteToSiteHandler builds a SiteToSiteWizardHandler backed by a Gateway
// with a mocked DB (no registered expectations => all queries error) and an
// empty agents map.
func p3SiteToSiteHandler(t *testing.T) *SiteToSiteWizardHandler {
	t.Helper()
	dm := newSQLMockDBManager(t)
	gw := &Gateway{
		dbManager:      dm,
		connectionPool: dm.connectionPool,
		agents:         map[string]*AgentConnection{},
	}
	return &SiteToSiteWizardHandler{gateway: gw}
}

// p3SiteToSiteAgent returns a disconnected (Conn==nil) agent connection so
// SendMessage fails immediately instead of blocking on a timeout.
func p3SiteToSiteAgent(id string) *AgentConnection {
	return &AgentConnection{ID: id}
}

// ===========================================================================
// deployLinkSide
// ===========================================================================

func TestP3SiteToSiteDeployLinkSide_EmptyAllowedIPsRefused(t *testing.T) {
	h := p3SiteToSiteHandler(t)

	_, err := h.deployLinkSide(context.Background(), linkSideParams{
		localAgent:   p3SiteToSiteAgent("agent-a"),
		localAgentID: "agent-a",
		ifaceName:    "s2s0",
		listenPort:   51830,
		// No peerTransitIP and no peerLANNetworks -> empty AllowedIPs.
	})

	if err == nil {
		t.Fatal("expected error for empty AllowedIPs, got nil")
	}
	if !strings.Contains(err.Error(), "empty AllowedIPs") {
		t.Errorf("error = %q, want to mention empty AllowedIPs", err.Error())
	}
}

func TestP3SiteToSiteDeployLinkSide_AgentSendFailurePropagates(t *testing.T) {
	h := p3SiteToSiteHandler(t)

	_, err := h.deployLinkSide(context.Background(), linkSideParams{
		localAgent:     p3SiteToSiteAgent("agent-a"),
		localAgentID:   "agent-a",
		ifaceName:      "s2s0",
		listenPort:     51830,
		localTransitIP: "10.100.50.1/24",
		peerPubKey:     "peerpubkey",
		peerTransitIP:  "10.100.50.2/32",
		isServer:       true,
	})

	if err == nil {
		t.Fatal("expected error when agent is disconnected, got nil")
	}
	if !strings.Contains(err.Error(), "interface deploy failed") {
		t.Errorf("error = %q, want to contain 'interface deploy failed'", err.Error())
	}
}

// ===========================================================================
// peerHandshakeRecent
// ===========================================================================

func TestP3SiteToSitePeerHandshakeRecent_ZeroInterfaceIDShortCircuits(t *testing.T) {
	h := p3SiteToSiteHandler(t)

	// interfaceID==0 must short-circuit before touching s2s (nil is safe here).
	got := h.peerHandshakeRecent(context.Background(), nil, 0, "somepubkey", time.Minute)
	if got {
		t.Error("want false when interfaceID is 0")
	}
}

func TestP3SiteToSitePeerHandshakeRecent_EmptyPubKeyShortCircuits(t *testing.T) {
	h := p3SiteToSiteHandler(t)

	got := h.peerHandshakeRecent(context.Background(), nil, 5, "", time.Minute)
	if got {
		t.Error("want false when pubKey is empty")
	}
}

func TestP3SiteToSitePeerHandshakeRecent_DBErrorReturnsFalse(t *testing.T) {
	h := p3SiteToSiteHandler(t)
	s2s := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB())

	got := h.peerHandshakeRecent(context.Background(), s2s, 5, "somepubkey", time.Minute)
	if got {
		t.Error("want false when the DB query errors")
	}
}

// ===========================================================================
// generateKeysOnAgent
// ===========================================================================

func TestP3SiteToSiteGenerateKeysOnAgent_AgentSendFailure(t *testing.T) {
	h := p3SiteToSiteHandler(t)

	priv, pub, err := h.generateKeysOnAgent(p3SiteToSiteAgent("agent-a"))

	if err == nil {
		t.Fatal("expected error when agent is disconnected, got nil")
	}
	if priv != "" || pub != "" {
		t.Errorf("expected empty keys on error, got priv=%q pub=%q", priv, pub)
	}
	if !strings.Contains(err.Error(), "key generation command failed") {
		t.Errorf("error = %q, want to contain 'key generation command failed'", err.Error())
	}
}

// ===========================================================================
// deployInterface
// ===========================================================================

func TestP3SiteToSiteDeployInterface_AgentSendFailure(t *testing.T) {
	h := p3SiteToSiteHandler(t)

	req := InterfaceCreateRequest{
		AgentID:       "agent-a",
		InterfaceName: "s2s0",
		InterfaceType: "wireguard",
		InterfaceRole: "routing",
		InterfaceMode: "server",
		ListenPort:    51830,
		PrivateKey:    "priv",
		PublicKey:     "pub",
		Address:       []string{"10.100.50.1/24"},
	}

	_, err := h.deployInterface(context.Background(), p3SiteToSiteAgent("agent-a"), req, "", 1100)

	if err == nil {
		t.Fatal("expected error when agent is disconnected, got nil")
	}
	if !strings.Contains(err.Error(), "deploy command failed") {
		t.Errorf("error = %q, want to contain 'deploy command failed'", err.Error())
	}
}

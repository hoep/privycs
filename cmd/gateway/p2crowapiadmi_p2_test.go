package main

// Coverage tests for cmd/gateway/crowdsec_api_admin_http_helpers.go
// (Phase P2 batch). Prefix: P2CrowApiAdmi
//
// broadcastDecisionUpdates / syncManualBanToAllAgents /
// syncManualUnbanToAllAgents / sendBlockCommandToAgent must never panic. The
// ban/unban helpers are no longer fire-and-forget: they wait for the agent to
// confirm the rule and report an error when it does not, so an unconnected
// agent must surface as an error and NOT as a silent success. We drive them
// with an empty in-memory agents map (so agent lookups fail fast, mirroring the
// contract already pinned by TestSendCommandAndWait_NoAgentReturnsClearError)
// and a mocked, unconfigured sqlmock DB (so every DB call returns an error
// and the functions take their documented error/early-return paths without
// panicking or touching a real database).

import (
	"context"
	"net"
	"testing"
)

func p2CrowApiAdmiDecision(t *testing.T) *CrowdSecDecision {
	t.Helper()
	return &CrowdSecDecision{
		AgentID:      "agent-a",
		IPAddress:    net.ParseIP("1.2.3.4"),
		DecisionType: "ban",
		Origin:       "manual",
		IsActive:     true,
	}
}

func TestP2CrowApiAdmi_BroadcastDecisionUpdates_NoPanicWithMockDB(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	// Must not panic: isIPAlreadyBanned/LogSystemEvent/broadcastActiveBansCount/
	// broadcastSecurityAlertCount all fail their DB calls against the
	// unconfigured mock and return/log early. browserClients and
	// frontendConnections are both nil maps, which is safe to range over.
	broadcastDecisionUpdates(g, p2CrowApiAdmiDecision(t))
}

func TestP2CrowApiAdmi_SyncManualBanToAllAgents_NoOtherAgentsReturnsNil(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
	req := CrowdSecDecisionRequest{IPAddress: "1.2.3.4", DecisionType: "ban"}
	synced := g.syncManualBanToAllAgents(context.Background(), "source-agent", mustBanTarget(t, "1.2.3.4"), req, "admin", nil)
	if synced != nil {
		t.Errorf("expected nil sync list when there are no other connected agents, got %v", synced)
	}
}

func TestP2CrowApiAdmi_SyncManualBanToAllAgents_ExcludesSourceAgentOnly(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents: map[string]*AgentConnection{
			"conn1": {ID: "source-agent"},
		},
	}
	req := CrowdSecDecisionRequest{IPAddress: "1.2.3.4", DecisionType: "ban"}
	// The only connected agent is the source itself, so after exclusion
	// there are zero candidate agents and the function must short-circuit
	// (returning nil) rather than dereferencing anything DB-related.
	synced := g.syncManualBanToAllAgents(context.Background(), "source-agent", mustBanTarget(t, "1.2.3.4"), req, "admin", nil)
	if synced != nil {
		t.Errorf("expected nil sync list, got %v", synced)
	}
}

func TestP2CrowApiAdmi_SyncManualUnbanToAllAgents_NoOtherAgentsNoOp(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
	// Must not panic; loop body never executes since agentIDs is empty.
	g.syncManualUnbanToAllAgents(context.Background(), "source-agent", net.ParseIP("1.2.3.4"), "1.2.3.4")
}

func TestP2CrowApiAdmi_SendBlockCommandToAgent_AgentNotConnectedNoPanic(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}}
	duration := "1h"
	reason := "test ban"
	req := CrowdSecDecisionRequest{
		IPAddress:    "5.6.7.8",
		DecisionType: "ban",
		Duration:     &duration,
		Reason:       &reason,
	}
	// sendBlockCommandToAgent now WAITS for the agent to confirm the rule.
	// For an unconnected agent it returns "agent ... is not connected"
	// immediately -- it must report that error and must not panic.
	if err := sendBlockCommandToAgent(g, "not-connected-agent", req); err == nil {
		t.Error("expected an error for an unconnected agent, got nil (a ban that never left the gateway must never report success)")
	}
}

func TestP2CrowApiAdmi_SendBlockCommandToAgent_NilDurationAndReason(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}}
	req := CrowdSecDecisionRequest{
		IPAddress:    "5.6.7.8",
		DecisionType: "captcha",
	}
	if err := sendBlockCommandToAgent(g, "not-connected-agent", req); err == nil {
		t.Error("expected an error for an unconnected agent, got nil")
	}
}

func mustBanTarget(t *testing.T, text string) *net.IPNet {
	t.Helper()
	target, err := parseBanTarget(text)
	if err != nil {
		t.Fatalf("parseBanTarget(%q): %v", text, err)
	}
	return target
}

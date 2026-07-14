package main

// Regression pins for the two agent replies that the router used to drop.
//
// The agent answers crowdsec_whitelist_sync with whitelist_sync_response and
// suricata_config_update with suricata_config_update_result. Both dispatch sites
// are fire-and-forget and both persist their intent BEFORE the agent has done any
// work, so these replies are the only report of the real outcome that ever reaches
// the gateway. Neither had a case in processAgentMessage: they landed in the
// default branch and were logged as "Unknown message type". An honest reply that
// nobody routes is indistinguishable from no reply at all.
//
// If these tests time out, the agent is once again telling the truth into a void.

import (
	"strings"
	"testing"
	"time"
)

const replyAgentID = "agent-reply-routing"

// dbManager is left nil on purpose: it proves the handlers degrade safely when no
// database is wired, and keeps the pin focused on ROUTING and ESCALATION.
func replyGateway(events chan NotificationEvent) (*Gateway, *AgentConnection) {
	agent := &AgentConnection{ID: replyAgentID, Hostname: "edge-07"}
	gw := &Gateway{
		agents:                 map[string]*AgentConnection{replyAgentID: agent},
		notificationDispatcher: &NotificationDispatcher{eventChan: events},
	}
	return gw, agent
}

func expectEvent(t *testing.T, events chan NotificationEvent, wantType, failMsg string) NotificationEvent {
	t.Helper()
	select {
	case event := <-events:
		if string(event.Type) != wantType {
			t.Errorf("event type = %q, want %q", event.Type, wantType)
		}
		if event.SourceID != replyAgentID {
			t.Errorf("SourceID = %q, want %q -- an alert with no device is unactionable", event.SourceID, replyAgentID)
		}
		return event
	case <-time.After(5 * time.Second):
		t.Fatal(failMsg)
	}
	return NotificationEvent{}
}

func expectSilence(t *testing.T, events chan NotificationEvent) {
	t.Helper()
	select {
	case event := <-events:
		t.Fatalf("a successful apply raised an operator alert (%q): an alarm that cries wolf gets muted", event.Type)
	case <-time.After(200 * time.Millisecond):
	}
}

// The agent could not write the parser. Before the fix this died in the default
// branch and CrowdSec went on banning the addresses the operator had whitelisted.
func TestWhitelistSyncResponse_FailureReachesAnOperator(t *testing.T) {
	events := make(chan NotificationEvent, 4)
	gw, agent := replyGateway(events)

	gw.processAgentMessage(agent, GatewayMessage{
		Type: "whitelist_sync_response",
		Data: map[string]interface{}{
			"success": false,
			"error":   "permission denied writing /etc/crowdsec/parsers/s02-enrich/privycs-whitelist.yaml",
		},
	})

	event := expectEvent(t, events, "crowdsec_whitelist_sync_failed",
		"agent reported the whitelist as NOT applied and no operator notification was raised: "+
			"the reply fell into the router's default branch, exactly as before the fix")

	// The agent's own words must survive: "something failed" sends nobody to the
	// right file.
	if !strings.Contains(event.Message, "permission denied") {
		t.Errorf("operator notification loses the agent's reason: %q", event.Message)
	}
}

// The quiet version of the same lie: the entries were written, but CrowdSec never
// loaded the parser -- so the whitelist is NOT in effect. Recording that as
// "synced" because success=true would swap a loud lie for a quiet one.
func TestWhitelistSyncResponse_WrittenButParserNotLoadedIsNotSuccess(t *testing.T) {
	events := make(chan NotificationEvent, 4)
	gw, agent := replyGateway(events)

	gw.processAgentMessage(agent, GatewayMessage{
		Type: "whitelist_sync_response",
		Data: map[string]interface{}{
			"success":         true,
			"parser_loaded":   false,
			"entries_written": float64(12), // JSON numbers decode as float64
		},
	})

	event := expectEvent(t, events, "crowdsec_whitelist_sync_failed",
		"entries were written but CrowdSec never loaded the parser -- the whitelist is not in effect "+
			"and nobody was told")

	if !strings.Contains(event.Message, "NOT in effect") {
		t.Errorf("notification does not say the whitelist is inactive: %q", event.Message)
	}
}

// A fully applied sync must stay quiet.
func TestWhitelistSyncResponse_AppliedDoesNotAlert(t *testing.T) {
	events := make(chan NotificationEvent, 4)
	gw, agent := replyGateway(events)

	gw.processAgentMessage(agent, GatewayMessage{
		Type: "whitelist_sync_response",
		Data: map[string]interface{}{
			"success":         true,
			"parser_loaded":   true,
			"entries_written": float64(12),
		},
	})

	expectSilence(t, events)
}

// The engine rejected the config. The gateway had already persisted it and told
// the operator it was saved.
func TestSuricataConfigUpdateResult_FailureReachesAnOperator(t *testing.T) {
	events := make(chan NotificationEvent, 4)
	gw, agent := replyGateway(events)

	gw.processAgentMessage(agent, GatewayMessage{
		Type: "suricata_config_update_result",
		Data: map[string]interface{}{
			"success": false,
			"message": "Failed to update config: suricata -T failed, HOME_NET invalid",
		},
	})

	event := expectEvent(t, events, "suricata_config_update_failed",
		"agent reported the Suricata config as NOT applied and no operator notification was raised: "+
			"the reply fell into the router's default branch, exactly as before the fix")

	if !strings.Contains(event.Message, "HOME_NET invalid") {
		t.Errorf("operator notification loses the agent's reason: %q", event.Message)
	}
}

func TestSuricataConfigUpdateResult_SuccessDoesNotAlert(t *testing.T) {
	events := make(chan NotificationEvent, 4)
	gw, agent := replyGateway(events)

	gw.processAgentMessage(agent, GatewayMessage{
		Type: "suricata_config_update_result",
		Data: map[string]interface{}{
			"success": true,
			"message": "Suricata configuration updated and reloaded successfully",
		},
	})

	expectSilence(t, events)
}

// A failure without a stated reason must still raise the alarm: the missing detail
// is not a licence to stay silent.
func TestReplyRouting_FailureWithoutReasonStillAlerts(t *testing.T) {
	for _, tc := range []struct {
		msgType   string
		eventType string
	}{
		{"whitelist_sync_response", "crowdsec_whitelist_sync_failed"},
		{"suricata_config_update_result", "suricata_config_update_failed"},
	} {
		events := make(chan NotificationEvent, 4)
		gw, agent := replyGateway(events)

		gw.processAgentMessage(agent, GatewayMessage{
			Type: tc.msgType,
			Data: map[string]interface{}{"success": false},
		})

		expectEvent(t, events, tc.eventType,
			"a reasonless failure of "+tc.msgType+" was swallowed; it must still reach an operator")
	}
}

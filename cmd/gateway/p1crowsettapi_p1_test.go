package main

import (
	"testing"
)

// --- handleCrowdSecSettingsUpdateResponse ---

func TestP1CrowSettApiHandleCrowdSecSettingsUpdateResponse_Success(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Data: map[string]interface{}{
			"success": true,
			"message": "applied",
		},
	}
	// No connected browser clients: BroadcastToFrontendClients is a no-op.
	g.handleCrowdSecSettingsUpdateResponse(agent, msg)
}

func TestP1CrowSettApiHandleCrowdSecSettingsUpdateResponse_Failure(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Data: map[string]interface{}{
			"success": false,
			"error":   "boom",
		},
	}
	g.handleCrowdSecSettingsUpdateResponse(agent, msg)
}

func TestP1CrowSettApiHandleCrowdSecSettingsUpdateResponse_MissingFields(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{Data: map[string]interface{}{}}
	// success type-asserts to false by default -> failure branch, no panic.
	g.handleCrowdSecSettingsUpdateResponse(agent, msg)
}

// --- broadcastCrowdSecSettingsUpdateSuccess ---

func TestP1CrowSettApiBroadcastCrowdSecSettingsUpdateSuccess(t *testing.T) {
	g := &Gateway{}
	g.broadcastCrowdSecSettingsUpdateSuccess("agent-1", "all good")
}

// --- broadcastCrowdSecSettingsUpdateError ---

func TestP1CrowSettApiBroadcastCrowdSecSettingsUpdateError(t *testing.T) {
	g := &Gateway{}
	g.broadcastCrowdSecSettingsUpdateError("agent-1", "something broke")
}

// --- handleCrowdSecCheckUpdateResponse ---

func TestP1CrowSettApiHandleCrowdSecCheckUpdateResponse(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Data: map[string]interface{}{
			"update_available": true,
			"current_version":  "1.0.0",
		},
	}
	g.handleCrowdSecCheckUpdateResponse(agent, msg)
}

// --- handleCrowdSecPerformUpdateResponse ---

func TestP1CrowSettApiHandleCrowdSecPerformUpdateResponse_Success(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Data: map[string]interface{}{
			"success": true,
			"result": map[string]interface{}{
				"new_version": "1.2.0",
			},
		},
	}
	g.handleCrowdSecPerformUpdateResponse(agent, msg)
}

func TestP1CrowSettApiHandleCrowdSecPerformUpdateResponse_Failure(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Data: map[string]interface{}{
			"success": false,
			"error":   "update failed",
		},
	}
	g.handleCrowdSecPerformUpdateResponse(agent, msg)
}

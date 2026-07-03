package main

import (
	"sync"
	"testing"
	"time"
)

// p1WebsOpenOvermkGateway builds a minimal Gateway with a sqlmock-backed
// DatabaseManager (queries error out, exercising the logged-error paths)
// and an empty browser-client set for broadcast functions.
func p1WebsOpenOvermkGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager:           newSQLMockDBManager(t),
		browserClients:      map[*BrowserClient]bool{},
		browserClientsMutex: sync.RWMutex{},
	}
}

func p1WebsOpenOvermkAgent() *AgentConnection {
	return &AgentConnection{ID: "agent-1", Location: "loc1"}
}

func TestP1WebsOpenOverHandleOvpnOverlayStatusUpdate(t *testing.T) {
	g := p1WebsOpenOvermkGateway(t)
	agent := p1WebsOpenOvermkAgent()

	msg := GatewayMessage{
		Type:    "ovpn_overlay_status_update",
		AgentID: agent.ID,
		Data: map[string]interface{}{
			"exit_id":      1,
			"exit_name":    "exit-a",
			"status":       "active",
			"namespace_up": true,
			"openvpn_up":   true,
		},
	}
	// Should not panic even though DB queries fail (sqlmock has no expectations).
	g.handleOvpnOverlayStatusUpdate(agent, msg)
}

func TestP1WebsOpenOverHandleOvpnOverlayStatusUpdateMissingIdentifier(t *testing.T) {
	g := p1WebsOpenOvermkGateway(t)
	agent := p1WebsOpenOvermkAgent()

	msg := GatewayMessage{
		Type:    "ovpn_overlay_status_update",
		AgentID: agent.ID,
		Data: map[string]interface{}{
			"status": "active",
		},
	}
	// Missing exit_id and exit_name -> should return early without panicking.
	g.handleOvpnOverlayStatusUpdate(agent, msg)
}

func TestP1WebsOpenOverHandleOvpnOverlayStatusUpdateByName(t *testing.T) {
	g := p1WebsOpenOvermkGateway(t)
	agent := p1WebsOpenOvermkAgent()

	msg := GatewayMessage{
		Type:    "ovpn_overlay_status_update",
		AgentID: agent.ID,
		Data: map[string]interface{}{
			"exit_name":    "exit-b",
			"status":       "error",
			"namespace_up": false,
			"openvpn_up":   false,
		},
	}
	// GetByNamespace will error (no rows/mock expectation) -> should return early, logged.
	g.handleOvpnOverlayStatusUpdate(agent, msg)
}

func TestP1WebsOpenOverHandleOvpnOverlaySync(t *testing.T) {
	g := p1WebsOpenOvermkGateway(t)
	agent := p1WebsOpenOvermkAgent()

	msg := GatewayMessage{
		Type:    "ovpn_overlay_sync",
		AgentID: agent.ID,
		Data: map[string]interface{}{
			"agent_id": agent.ID,
			"exits": []map[string]interface{}{
				{
					"exit_id":      1,
					"exit_name":    "exit-a",
					"status":       "active",
					"namespace_up": true,
					"openvpn_up":   true,
				},
			},
			"timestamp": time.Now(),
		},
	}
	// GetByAgentID will error against the mock DB -> function logs and returns.
	g.handleOvpnOverlaySync(agent, msg)
}

func TestP1WebsOpenOverHandleOvpnOverlaySyncInvalidData(t *testing.T) {
	g := p1WebsOpenOvermkGateway(t)
	agent := p1WebsOpenOvermkAgent()

	msg := GatewayMessage{
		Type:    "ovpn_overlay_sync",
		AgentID: agent.ID,
		Data:    map[string]interface{}{"exits": "not-an-array"},
	}
	// json.Unmarshal will fail on type mismatch -> function should return early.
	g.handleOvpnOverlaySync(agent, msg)
}

func TestP1WebsOpenOverHandleOvpnOverlayActivated(t *testing.T) {
	g := p1WebsOpenOvermkGateway(t)
	agent := p1WebsOpenOvermkAgent()

	msg := GatewayMessage{
		Type:    "ovpn_overlay_activated",
		AgentID: agent.ID,
		Data: map[string]interface{}{
			"exit_id":   1,
			"exit_name": "exit-a",
			"success":   true,
			"namespace": "ns-ovpn-exit-a",
			"tunnel_ip": "10.9.0.2",
		},
	}
	g.handleOvpnOverlayActivated(agent, msg)
}

func TestP1WebsOpenOverHandleOvpnOverlayActivatedFailure(t *testing.T) {
	g := p1WebsOpenOvermkGateway(t)
	agent := p1WebsOpenOvermkAgent()

	msg := GatewayMessage{
		Type:    "ovpn_overlay_activated",
		AgentID: agent.ID,
		Data: map[string]interface{}{
			"exit_id":   2,
			"exit_name": "exit-b",
			"success":   false,
			"error":     "namespace setup failed",
		},
	}
	g.handleOvpnOverlayActivated(agent, msg)
}

func TestP1WebsOpenOverHandleOvpnOverlayDeactivated(t *testing.T) {
	g := p1WebsOpenOvermkGateway(t)
	agent := p1WebsOpenOvermkAgent()

	msg := GatewayMessage{
		Type:    "ovpn_overlay_deactivated",
		AgentID: agent.ID,
		Data: map[string]interface{}{
			"exit_id":   1,
			"exit_name": "exit-a",
			"success":   true,
		},
	}
	g.handleOvpnOverlayDeactivated(agent, msg)
}

func TestP1WebsOpenOverHandleOvpnOverlayDeactivatedFailure(t *testing.T) {
	g := p1WebsOpenOvermkGateway(t)
	agent := p1WebsOpenOvermkAgent()

	msg := GatewayMessage{
		Type:    "ovpn_overlay_deactivated",
		AgentID: agent.ID,
		Data: map[string]interface{}{
			"exit_id":   1,
			"exit_name": "exit-a",
			"success":   false,
			"error":     "teardown failed",
		},
	}
	g.handleOvpnOverlayDeactivated(agent, msg)
}

func TestP1WebsOpenOverHandleOvpnOverlayHealthCheck(t *testing.T) {
	g := p1WebsOpenOvermkGateway(t)
	agent := p1WebsOpenOvermkAgent()

	msg := GatewayMessage{
		Type:    "ovpn_overlay_health_check",
		AgentID: agent.ID,
		Data: map[string]interface{}{
			"exit_id":    1,
			"exit_name":  "exit-a",
			"healthy":    true,
			"latency_ms": 42,
		},
	}
	g.handleOvpnOverlayHealthCheck(agent, msg)
}

func TestP1WebsOpenOverHandleOvpnOverlayHealthCheckUnhealthy(t *testing.T) {
	g := p1WebsOpenOvermkGateway(t)
	agent := p1WebsOpenOvermkAgent()

	msg := GatewayMessage{
		Type:    "ovpn_overlay_health_check",
		AgentID: agent.ID,
		Data: map[string]interface{}{
			"exit_id":   1,
			"exit_name": "exit-a",
			"healthy":   false,
			"error":     "unreachable",
		},
	}
	g.handleOvpnOverlayHealthCheck(agent, msg)
}

func TestP1WebsOpenOverBroadcastOvpnOverlayExitStatus(t *testing.T) {
	g := p1WebsOpenOvermkGateway(t)
	status := OvpnOverlayExitStatusUpdate{
		ExitName:    "exit-a",
		Status:      "active",
		NamespaceUp: true,
		OpenVPNUp:   true,
		TunnelIP:    "10.9.0.2",
	}
	// No connected clients; should just return without blocking or panicking.
	g.broadcastOvpnOverlayExitStatus(1, status)
}

func TestP1WebsOpenOverBroadcastOvpnOverlayFullSync(t *testing.T) {
	g := p1WebsOpenOvermkGateway(t)
	sync := OvpnOverlaySyncMessage{
		AgentID:   "agent-1",
		Exits:     []OvpnOverlayExitStatusUpdate{{ExitName: "exit-a", Status: "active"}},
		Timestamp: time.Now(),
	}
	g.broadcastOvpnOverlayFullSync("agent-1", sync)
}

func TestP1WebsOpenOverBroadcastOvpnOverlayActivationResult(t *testing.T) {
	g := p1WebsOpenOvermkGateway(t)
	g.broadcastOvpnOverlayActivationResult(1, "exit-a", true, "")
	g.broadcastOvpnOverlayActivationResult(2, "exit-b", false, "failed to start")
}

func TestP1WebsOpenOverBroadcastOvpnOverlayDeactivationResult(t *testing.T) {
	g := p1WebsOpenOvermkGateway(t)
	g.broadcastOvpnOverlayDeactivationResult(1, "exit-a", true, "")
	g.broadcastOvpnOverlayDeactivationResult(2, "exit-b", false, "failed to stop")
}

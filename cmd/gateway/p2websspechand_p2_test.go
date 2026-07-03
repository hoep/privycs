package main

// Coverage tests for websocket_special_handlers.go (batch P2).
//
// handleAgentHeartbeat, handleAgentCommandResponse, handleAgentStatus and
// handlePeerTraffic are exercised directly against a minimally-constructed
// Gateway + AgentConnection (no live WebSocket, no goroutines started).

import (
	"sync"
	"testing"
	"time"
)

func p2websspechandNewAgent(id string) *AgentConnection {
	return &AgentConnection{
		ID:       id,
		Hostname: "host-" + id,
		// Conn intentionally left nil: SendMessage() returns ErrAgentNotFound
		// on a nil Conn instead of touching the network, which is exactly the
		// safe path these tests want to exercise.
	}
}

func TestP2WebsSpecHandHandleAgentHeartbeat_NilConnDoesNotPanic(t *testing.T) {
	g := &Gateway{}
	agent := p2websspechandNewAgent("agent-1")

	if !agent.GetLastHeartbeat().IsZero() {
		t.Fatal("test setup invariant violated: expected zero LastHeartbeat before call")
	}
	g.handleAgentHeartbeat(agent, GatewayMessage{Type: MessageTypeHeartbeat})
	if agent.GetLastHeartbeat().IsZero() {
		t.Errorf("expected LastHeartbeat to be updated after handleAgentHeartbeat")
	}
}

func TestP2WebsSpecHandHandleAgentStatus_NoPanic(t *testing.T) {
	g := &Gateway{}
	agent := p2websspechandNewAgent("agent-1")

	msg := GatewayMessage{
		Type: "agent_status",
		Data: map[string]interface{}{"status": "ok"},
	}

	// Purely logs; must not panic on a minimally-constructed Gateway/agent.
	g.handleAgentStatus(agent, msg)
}

func TestP2WebsSpecHandHandleAgentCommandResponse_MissingRequestID(t *testing.T) {
	g := &Gateway{}
	agent := p2websspechandNewAgent("agent-1")

	// No RequestID -> logs a warning and returns immediately; must not touch
	// any of the (nil) command maps.
	g.handleAgentCommandResponse(agent, GatewayMessage{
		Type: "command_response",
		Data: map[string]interface{}{"success": true},
	})
}

func TestP2WebsSpecHandHandleAgentCommandResponse_UnknownRequestID(t *testing.T) {
	g := &Gateway{
		interfaceCommands: map[string]*InterfaceCommandContext{},
		peerCommands:      map[string]*PeerCommandContext{},
		pendingCommands:   map[string]chan *GatewayMessage{},
	}
	agent := p2websspechandNewAgent("agent-1")

	// RequestID set but not present in any tracking map -> logs and returns.
	g.handleAgentCommandResponse(agent, GatewayMessage{
		Type:      "command_response",
		RequestID: "req-does-not-exist",
		Data:      map[string]interface{}{"success": true},
	})
}

func TestP2WebsSpecHandHandleAgentCommandResponse_DeliversToPendingChannel(t *testing.T) {
	respChan := make(chan *GatewayMessage, 1)
	g := &Gateway{
		pendingCommands: map[string]chan *GatewayMessage{
			"req-123": respChan,
		},
		pendingCommandsMutex: sync.RWMutex{},
	}
	agent := p2websspechandNewAgent("agent-1")

	msg := GatewayMessage{
		Type:      "command_response",
		RequestID: "req-123",
		Data:      map[string]interface{}{"success": true},
	}
	g.handleAgentCommandResponse(agent, msg)

	select {
	case got := <-respChan:
		if got.RequestID != "req-123" {
			t.Errorf("expected delivered message RequestID=req-123, got %q", got.RequestID)
		}
	default:
		t.Fatal("expected response to be delivered to pending channel")
	}
}

func TestP2WebsSpecHandHandlePeerTraffic_MissingFieldsIsNoOp(t *testing.T) {
	g := &Gateway{
		peerConnectionStates: map[string]bool{},
	}
	agent := p2websspechandNewAgent("agent-1")

	// Missing interface_name / peer_public_key -> logged and ignored.
	g.handlePeerTraffic(agent, GatewayMessage{
		Data: map[string]interface{}{},
	})

	if len(g.peerConnectionStates) != 0 {
		t.Errorf("expected no state to be recorded for invalid peer traffic data")
	}
}

func TestP2WebsSpecHandHandlePeerTraffic_ValidDataUpdatesState(t *testing.T) {
	batcher := NewMetricsBatcher(&Gateway{}, 10, time.Hour)

	g := &Gateway{
		peerConnectionStates: map[string]bool{},
		metricsBatcher:       batcher,
	}
	agent := p2websspechandNewAgent("agent-1")

	msg := GatewayMessage{
		Data: map[string]interface{}{
			"interface_name":  "wg0",
			"peer_public_key": "abcdefgh1234567890==",
			"rx_bytes":        float64(1000),
			"tx_bytes":        float64(2000),
			"connected_ip":    "10.8.0.5",
			"is_connected":    true,
			"timestamp":       float64(time.Now().Unix()),
		},
	}

	g.handlePeerTraffic(agent, msg)

	key := "abcdefgh1234567890==@wg0"
	g.peerStatesMutex.Lock()
	state, ok := g.peerConnectionStates[key]
	g.peerStatesMutex.Unlock()

	if !ok {
		t.Fatal("expected peer connection state to be recorded")
	}
	if !state {
		t.Errorf("expected peer connection state true, got false")
	}
}

package main

import (
	"testing"
	"time"
)

// Coverage tests for cmd/gateway/websocket_auth_handler.go DB-backed
// functions. Strategy: sqlmock-backed *sql.DB with NO expectations
// registered, so DB calls error and we exercise the error-handling path
// deterministically. handleAgentAuth is only exercised via a path that
// never reaches the success branch (which spawns background goroutines).

func TestD1WebsAuthHand_handleAgentAuth_InvalidTokenDBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}

	agent := &AgentConnection{
		ID:            "",
		RemoteAddr:    "127.0.0.1:1234",
		Authenticated: false,
	}

	msg := GatewayMessage{
		Type:      MessageTypeAuth,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"agent_id": "agent-1",
			"token":    "some-invalid-token",
			"version":  "0.9.9.9",
		},
	}

	// agent.Authenticated=false + non-empty token forces validateAgentJWTReturningID
	// which, with dbManager set, queries the DB (errors) then falls through
	// to reject the token. handleAgentAuth then calls sendAuthResponse with
	// success=false, which does NOT spawn the background config-sync
	// goroutines (only the success path does).
	g.handleAgentAuth(agent, msg)
}

func TestD1WebsAuthHand_handleAgentAuth_MissingAgentID(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}

	agent := &AgentConnection{RemoteAddr: "127.0.0.1:1234"}
	msg := GatewayMessage{
		Type: MessageTypeAuth,
		Data: map[string]interface{}{
			// agent_id intentionally missing/wrong type
			"agent_id": 12345,
		},
	}

	g.handleAgentAuth(agent, msg)
}

func TestD1WebsAuthHand_sendSystemConfig_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	agent := &AgentConnection{ID: "agent-1"}

	// No return value: verify no panic when the system-config query fails
	// (falls back to defaults) and SendMessage fails (nil Conn, logged).
	g.sendSystemConfig(agent)
}

func TestD1WebsAuthHand_getDNSNetworksForAgent_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}

	networks := g.getDNSNetworksForAgent("agent-1")
	if len(networks) != 0 {
		t.Errorf("expected empty network list on DB error, got %v", networks)
	}
}

func TestD1WebsAuthHand_getDNSNetworksForAgent_NilDBManager(t *testing.T) {
	g := &Gateway{}

	networks := g.getDNSNetworksForAgent("agent-1")
	if len(networks) != 0 {
		t.Errorf("expected empty network list with nil dbManager, got %v", networks)
	}
}

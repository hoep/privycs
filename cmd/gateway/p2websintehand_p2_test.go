package main

import "testing"

func TestP2WebsInteHandStateChangeMissingInterfaceName(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{Data: map[string]interface{}{"state": "up"}}
	// Missing interface_name: must return early without touching the DB.
	g.handleInterfaceStateChange(agent, msg)
}

func TestP2WebsInteHandStateChangeInvalidState(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{Data: map[string]interface{}{
		"interface_name": "wg0",
		"state":          "sideways",
	}}
	g.handleInterfaceStateChange(agent, msg)
}

func TestP2WebsInteHandStateChangeDBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{Data: map[string]interface{}{
		"interface_name": "wg0",
		"state":          "up",
	}}
	// checkInterfaceStatusChanged's query fails against the mock DB (no
	// expectations registered), so the function logs and returns early.
	g.handleInterfaceStateChange(agent, msg)
}

func TestP2WebsInteHandMapStateToStatusUp(t *testing.T) {
	if got := mapStateToStatus("up"); got != "active" {
		t.Errorf("up: got %q want active", got)
	}
}

func TestP2WebsInteHandMapStateToStatusDown(t *testing.T) {
	if got := mapStateToStatus("down"); got != "inactive" {
		t.Errorf("down: got %q want inactive", got)
	}
}

func TestP2WebsInteHandMapStateToStatusOther(t *testing.T) {
	if got := mapStateToStatus("unknown"); got != "inactive" {
		t.Errorf("unknown: got %q want inactive", got)
	}
}

func TestP2WebsInteHandBroadcastInterfaceStatusChange(t *testing.T) {
	g := &Gateway{}
	// Zero-value Gateway has a nil browserClients map; broadcasting must not
	// panic when there are no connected frontend clients.
	g.broadcastInterfaceStatusChange("wg0", "agent-1", "active", "up")
}

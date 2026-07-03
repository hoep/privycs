package main

import (
	"testing"
)

// TestP2WebsRoutSyncSendRoutingSyncToAgent_NilAgent verifies the nil-agent
// guard returns without panicking.
func TestP2WebsRoutSyncSendRoutingSyncToAgent_NilAgent(t *testing.T) {
	g := &Gateway{}
	g.sendRoutingSyncToAgent(nil)
}

// TestP2WebsRoutSyncSendRoutingSyncToAgent_EmptyID verifies the empty-ID
// guard returns without panicking.
func TestP2WebsRoutSyncSendRoutingSyncToAgent_EmptyID(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: ""}
	g.sendRoutingSyncToAgent(agent)
}

// TestP2WebsRoutSyncSendRoutingSyncToAgent_NoConnectionPool verifies the
// missing-connection-pool guard returns without touching the database.
func TestP2WebsRoutSyncSendRoutingSyncToAgent_NoConnectionPool(t *testing.T) {
	g := &Gateway{connectionPool: nil}
	agent := &AgentConnection{ID: "agent-1"}
	g.sendRoutingSyncToAgent(agent)
}

// TestP2WebsRoutSyncSendRoutingSyncError verifies the error path does not
// panic even though the agent has no live websocket connection.
func TestP2WebsRoutSyncSendRoutingSyncError(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-1"}
	g.sendRoutingSyncError(agent, "boom")
}

// TestP2WebsRoutSyncHandleRoutingSyncResponse_Success exercises the
// success branch; with a nil connectionPool storeRoutingSyncStatus returns
// early so no real database access occurs.
func TestP2WebsRoutSyncHandleRoutingSyncResponse_Success(t *testing.T) {
	g := &Gateway{connectionPool: nil}
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Data: map[string]interface{}{
			"success":       true,
			"applied_count": float64(3),
			"removed_count": float64(1),
		},
	}
	g.handleRoutingSyncResponse(agent, msg)
}

// TestP2WebsRoutSyncHandleRoutingSyncResponse_Failure exercises the
// failure branch.
func TestP2WebsRoutSyncHandleRoutingSyncResponse_Failure(t *testing.T) {
	g := &Gateway{connectionPool: nil}
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Data: map[string]interface{}{
			"success": false,
			"error":   "sync failed",
		},
	}
	g.handleRoutingSyncResponse(agent, msg)
}

// TestP2WebsRoutSyncBroadcastRouteStatusUpdate verifies the logging-only
// helper does not panic for either status value.
func TestP2WebsRoutSyncBroadcastRouteStatusUpdate(t *testing.T) {
	g := &Gateway{}
	g.broadcastRouteStatusUpdate("agent-1", "success", 2, 0)
	g.broadcastRouteStatusUpdate("agent-1", "failed", 0, 0)
}

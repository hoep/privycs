package main

// Coverage tests for log_rotation_websocket_handler.go (Phase P1 batch).
//
// Covered: SendLogRotationSync, PushLogRotationConfigToAgent,
// HandleLogRotationConfigAck, HandleLogRotationStatus,
// broadcastLogRotationUpdate, syncPendingLogRotationConfigs.
//
// None of these start goroutines/tickers themselves. Every DB-touching path
// is exercised against the shared unconfigured sqlmock DatabaseManager, so
// repo calls fail fast and the functions take their logged-error return
// path instead of reaching real system state.

import (
	"testing"
	"time"
)

func TestP1LogRotaWebs_SendLogRotationSync_AgentNotConnected(t *testing.T) {
	g := &Gateway{agents: map[string]*AgentConnection{}}
	msg := &LogRotationSyncMessage{Type: MessageTypeLogRotationConfigSync, AgentID: "agent-1", ConfigVersion: 1}
	if err := g.SendLogRotationSync("agent-1", msg); err != nil {
		t.Fatalf("expected nil error for disconnected agent, got %v", err)
	}
}

func TestP1LogRotaWebs_SendLogRotationSync_ConnectedAgentNoConn(t *testing.T) {
	agent := &AgentConnection{ID: "agent-2"}
	g := &Gateway{agents: map[string]*AgentConnection{"agent-2": agent}}
	msg := &LogRotationSyncMessage{Type: MessageTypeLogRotationConfigSync, AgentID: "agent-2", ConfigVersion: 1}
	// agent.Conn is nil -> SendMessage returns ErrAgentNotFound, which
	// SendLogRotationSync propagates.
	if err := g.SendLogRotationSync("agent-2", msg); err == nil {
		t.Fatalf("expected error when agent has no live connection")
	}
}

func TestP1LogRotaWebs_PushLogRotationConfigToAgent_DBError(t *testing.T) {
	g := &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
	if err := g.PushLogRotationConfigToAgent("agent-3"); err == nil {
		t.Fatalf("expected error from unconfigured sqlmock DB")
	}
}

func TestP1LogRotaWebs_HandleLogRotationConfigAck_Success(t *testing.T) {
	g := &Gateway{
		dbManager:      newSQLMockDBManager(t),
		browserClients: map[*BrowserClient]bool{},
	}
	agent := &AgentConnection{ID: "agent-4"}
	msg := GatewayMessage{
		Type: MessageTypeLogRotationConfigSync,
		Data: map[string]interface{}{
			"success":              true,
			"config_version":       float64(2),
			"crowdsec_applied":     true,
			"suricata_applied":     false,
			"crowdsec_config_file": "/etc/crowdsec/x.yaml",
			"suricata_config_file": "",
		},
	}
	// repo.GetLogRotationConfig fails against the unconfigured sqlmock DB,
	// so the handler logs and returns without reaching MarkConfigApplied or
	// the frontend broadcast -- still a clean, panic-free run.
	g.HandleLogRotationConfigAck(agent, msg)
}

func TestP1LogRotaWebs_HandleLogRotationConfigAck_Failure(t *testing.T) {
	g := &Gateway{
		dbManager:      newSQLMockDBManager(t),
		browserClients: map[*BrowserClient]bool{},
	}
	agent := &AgentConnection{ID: "agent-5"}
	msg := GatewayMessage{
		Type: MessageTypeLogRotationConfigSync,
		Data: map[string]interface{}{
			"success":        false,
			"config_version": float64(2),
			"error":          "agent write failed",
		},
	}
	// repo.MarkConfigFailed also fails against the unconfigured DB; the
	// handler logs the failure and still broadcasts to (zero) frontend
	// clients without panicking.
	g.HandleLogRotationConfigAck(agent, msg)
}

func TestP1LogRotaWebs_HandleLogRotationStatus(t *testing.T) {
	g := &Gateway{browserClients: map[*BrowserClient]bool{}}
	agent := &AgentConnection{ID: "agent-6"}
	msg := GatewayMessage{
		Data: map[string]interface{}{
			"crowdsec": map[string]interface{}{"status": "healthy"},
			"suricata": map[string]interface{}{"status": "warning"},
		},
	}
	g.HandleLogRotationStatus(agent, msg)
}

func TestP1LogRotaWebs_HandleLogRotationStatus_NoServiceData(t *testing.T) {
	g := &Gateway{browserClients: map[*BrowserClient]bool{}}
	agent := &AgentConnection{ID: "agent-7"}
	msg := GatewayMessage{Data: map[string]interface{}{}}
	g.HandleLogRotationStatus(agent, msg)
}

func TestP1LogRotaWebs_BroadcastLogRotationUpdate(t *testing.T) {
	g := &Gateway{browserClients: map[*BrowserClient]bool{}}
	g.broadcastLogRotationUpdate("agent-8", true, 3, "")
	g.broadcastLogRotationUpdate("agent-8", false, 3, "boom")
	// Give any (unexpected) fire-and-forget goroutine a chance to run; the
	// function itself is synchronous over an empty client map, so this is
	// just a safety margin, not a requirement.
	time.Sleep(time.Millisecond)
}

func TestP1LogRotaWebs_SyncPendingLogRotationConfigs_DBError(t *testing.T) {
	g := &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
	// repo.GetPendingLogRotationConfigs fails against the unconfigured
	// sqlmock DB; the function logs and returns without iterating agents.
	g.syncPendingLogRotationConfigs()
}

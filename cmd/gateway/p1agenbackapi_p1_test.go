package main

import (
	"sync"
	"testing"
	"time"
)

func p1AgenBackApimkGateway() *Gateway {
	return &Gateway{
		agents:               map[string]*AgentConnection{},
		agentsMutex:          sync.RWMutex{},
		pendingCommands:      map[string]chan *GatewayMessage{},
		pendingCommandsMutex: sync.RWMutex{},
	}
}

func p1AgenBackApiCleanupGlobals(t *testing.T) {
	t.Helper()
	reset := func() {
		agentBackupCacheMutex.Lock()
		agentBackupCaches = make(map[string]*perAgentBackupCache)
		agentBackupCacheMutex.Unlock()

		pendingBackupAgentsMutex.Lock()
		pendingBackupAgents = make(map[string]bool)
		siteBackupFailures, siteBackupDone, restoringSite = nil, 0, ""
		pendingBackupAgentsMutex.Unlock()

		operationsMutex.Lock()
		delete(runningOperations, "agent_backup_create")
		delete(runningOperations, "agent_backup_restore")
		operationsMutex.Unlock()
	}
	reset()
	t.Cleanup(reset)
}

func TestP1AgenBackApiRequestAgentBackupListNoConn(t *testing.T) {
	p1AgenBackApiCleanupGlobals(t)
	g := p1AgenBackApimkGateway()
	h := NewAgentBackupHandler(g)
	agent := &AgentConnection{ID: "p1agenbackapi-agent-1"}

	// agent.Conn is nil -> SendMessage returns ErrAgentNotFound; the
	// function only logs, it must not panic.
	h.requestAgentBackupList(agent)
}

func TestP1AgenBackApiHandleAgentBackupStatusCreateCompletedAllDone(t *testing.T) {
	p1AgenBackApiCleanupGlobals(t)
	g := p1AgenBackApimkGateway()
	agent := &AgentConnection{ID: "p1agenbackapi-agent-2"}

	setOperationRunning("agent_backup_create", "")
	pendingBackupAgentsMutex.Lock()
	pendingBackupAgents = map[string]bool{agent.ID: true}
	pendingBackupAgentsMutex.Unlock()

	msg := GatewayMessage{
		Data: map[string]interface{}{
			"status":  "completed",
			"message": "done",
		},
	}
	g.handleAgentBackupStatus(agent, msg)

	operationsMutex.RLock()
	op := runningOperations["agent_backup_create"]
	operationsMutex.RUnlock()
	if op == nil || op.Status != "completed" {
		t.Errorf("expected agent_backup_create to be marked completed, got %+v", op)
	}
}

func TestP1AgenBackApiHandleAgentBackupStatusCreateCompletedStillPending(t *testing.T) {
	p1AgenBackApiCleanupGlobals(t)
	g := p1AgenBackApimkGateway()
	agentA := &AgentConnection{ID: "p1agenbackapi-agent-3a"}
	agentB := &AgentConnection{ID: "p1agenbackapi-agent-3b"}

	setOperationRunning("agent_backup_create", "")
	pendingBackupAgentsMutex.Lock()
	pendingBackupAgents = map[string]bool{agentA.ID: true, agentB.ID: true}
	pendingBackupAgentsMutex.Unlock()

	msg := GatewayMessage{Data: map[string]interface{}{"status": "completed", "message": "done"}}
	g.handleAgentBackupStatus(agentA, msg)

	pendingBackupAgentsMutex.Lock()
	_, stillPendingA := pendingBackupAgents[agentA.ID]
	_, stillPendingB := pendingBackupAgents[agentB.ID]
	pendingBackupAgentsMutex.Unlock()

	if stillPendingA {
		t.Error("expected agentA to be removed from pending set")
	}
	if !stillPendingB {
		t.Error("expected agentB to remain pending")
	}

	operationsMutex.RLock()
	op := runningOperations["agent_backup_create"]
	operationsMutex.RUnlock()
	if op == nil || op.Status != "running" {
		t.Errorf("expected agent_backup_create to still be running, got %+v", op)
	}
}

func TestP1AgenBackApiHandleAgentBackupStatusRestoreCompleted(t *testing.T) {
	p1AgenBackApiCleanupGlobals(t)
	g := p1AgenBackApimkGateway()
	agent := &AgentConnection{ID: "p1agenbackapi-agent-4"}

	setOperationRunning("agent_backup_restore", "backup.tar.gz")

	msg := GatewayMessage{Data: map[string]interface{}{"status": "completed", "message": "restored"}}
	g.handleAgentBackupStatus(agent, msg)

	operationsMutex.RLock()
	op := runningOperations["agent_backup_restore"]
	operationsMutex.RUnlock()
	if op == nil || op.Status != "completed" {
		t.Errorf("expected agent_backup_restore completed, got %+v", op)
	}
}

func TestP1AgenBackApiHandleAgentBackupStatusError(t *testing.T) {
	p1AgenBackApiCleanupGlobals(t)
	g := p1AgenBackApimkGateway()
	agent := &AgentConnection{ID: "p1agenbackapi-agent-5"}

	setOperationRunning("agent_backup_create", "")
	pendingBackupAgentsMutex.Lock()
	pendingBackupAgents = map[string]bool{agent.ID: true}
	pendingBackupAgentsMutex.Unlock()

	msg := GatewayMessage{Data: map[string]interface{}{"status": "error", "message": "boom"}}
	g.handleAgentBackupStatus(agent, msg)

	operationsMutex.RLock()
	op := runningOperations["agent_backup_create"]
	operationsMutex.RUnlock()
	if op == nil || op.Status != "failed" {
		t.Errorf("expected agent_backup_create marked failed, got %+v", op)
	}
}

func TestP1AgenBackApiHandleAgentBackupStatusUnknownStatusIsNoop(t *testing.T) {
	p1AgenBackApiCleanupGlobals(t)
	g := p1AgenBackApimkGateway()
	agent := &AgentConnection{ID: "p1agenbackapi-agent-6"}

	msg := GatewayMessage{Data: map[string]interface{}{"status": "in_progress", "message": "working"}}
	// Should just log and return without touching any tracked operation.
	g.handleAgentBackupStatus(agent, msg)
}

func TestP1AgenBackApiHandleAgentBackupListResponse(t *testing.T) {
	p1AgenBackApiCleanupGlobals(t)
	g := p1AgenBackApimkGateway()
	agent := &AgentConnection{ID: "p1agenbackapi-agent-7", Hostname: "host7"}

	msg := GatewayMessage{
		Data: map[string]interface{}{
			"backups": []interface{}{
				map[string]interface{}{"name": "backup1.tar.gz"},
			},
		},
	}
	g.handleAgentBackupListResponse(agent, msg)

	agentBackupCacheMutex.RLock()
	cache, exists := agentBackupCaches[agent.ID]
	agentBackupCacheMutex.RUnlock()

	if !exists {
		t.Fatal("expected cache entry to be created for agent")
	}
	if len(cache.Backups) != 1 {
		t.Fatalf("expected 1 backup entry, got %d", len(cache.Backups))
	}
	bm, ok := cache.Backups[0].(map[string]interface{})
	if !ok {
		t.Fatalf("expected backup entry to be a map, got %T", cache.Backups[0])
	}
	if bm["agent_id"] != agent.ID {
		t.Errorf("expected agent_id annotation %q, got %v", agent.ID, bm["agent_id"])
	}
	if bm["agent_hostname"] != "host7" {
		t.Errorf("expected agent_hostname annotation, got %v", bm["agent_hostname"])
	}
}

func TestP1AgenBackApiHandleAgentBackupListResponseNoBackups(t *testing.T) {
	p1AgenBackApiCleanupGlobals(t)
	g := p1AgenBackApimkGateway()
	agent := &AgentConnection{ID: "p1agenbackapi-agent-8"}

	msg := GatewayMessage{Data: map[string]interface{}{}}
	g.handleAgentBackupListResponse(agent, msg)

	agentBackupCacheMutex.RLock()
	cache, exists := agentBackupCaches[agent.ID]
	agentBackupCacheMutex.RUnlock()
	if !exists {
		t.Fatal("expected empty cache entry to still be created")
	}
	if len(cache.Backups) != 0 {
		t.Errorf("expected 0 backups, got %d", len(cache.Backups))
	}
}

func TestP1AgenBackApiHandleAgentBackupDataResponseMissingRequestID(t *testing.T) {
	g := p1AgenBackApimkGateway()
	agent := &AgentConnection{ID: "p1agenbackapi-agent-9"}
	msg := GatewayMessage{Data: map[string]interface{}{}}
	// No request_id anywhere -> should log and return without panicking.
	g.handleAgentBackupDataResponse(agent, msg)
}

func TestP1AgenBackApiHandleAgentBackupDataResponseNoPendingChannel(t *testing.T) {
	g := p1AgenBackApimkGateway()
	agent := &AgentConnection{ID: "p1agenbackapi-agent-10"}
	msg := GatewayMessage{RequestID: "req-does-not-exist"}
	g.handleAgentBackupDataResponse(agent, msg)
}

func TestP1AgenBackApiHandleAgentBackupDataResponseDeliversToChannel(t *testing.T) {
	g := p1AgenBackApimkGateway()
	agent := &AgentConnection{ID: "p1agenbackapi-agent-11"}

	responseChan := make(chan *GatewayMessage, 1)
	g.pendingCommandsMutex.Lock()
	g.pendingCommands["req-123"] = responseChan
	g.pendingCommandsMutex.Unlock()

	msg := GatewayMessage{RequestID: "req-123", Data: map[string]interface{}{"success": true}}
	g.handleAgentBackupDataResponse(agent, msg)

	select {
	case received := <-responseChan:
		if received.RequestID != "req-123" {
			t.Errorf("expected request id req-123, got %s", received.RequestID)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("expected message to be delivered to response channel")
	}
}

func TestP1AgenBackApiHandleAgentBackupDeleteResponseMissingRequestID(t *testing.T) {
	g := p1AgenBackApimkGateway()
	agent := &AgentConnection{ID: "p1agenbackapi-agent-12"}
	msg := GatewayMessage{Data: map[string]interface{}{}}
	g.handleAgentBackupDeleteResponse(agent, msg)
}

func TestP1AgenBackApiHandleAgentBackupDeleteResponseDeliversToChannel(t *testing.T) {
	g := p1AgenBackApimkGateway()
	agent := &AgentConnection{ID: "p1agenbackapi-agent-13"}

	responseChan := make(chan *GatewayMessage, 1)
	g.pendingCommandsMutex.Lock()
	g.pendingCommands["req-456"] = responseChan
	g.pendingCommandsMutex.Unlock()

	msg := GatewayMessage{RequestID: "req-456", Data: map[string]interface{}{"success": true}}
	g.handleAgentBackupDeleteResponse(agent, msg)

	select {
	case received := <-responseChan:
		if received.RequestID != "req-456" {
			t.Errorf("expected request id req-456, got %s", received.RequestID)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("expected message to be delivered to response channel")
	}
}

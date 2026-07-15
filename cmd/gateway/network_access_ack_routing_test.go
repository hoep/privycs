package main

// Regression pins for handleNetworkAccessAck.
//
// firewall_rules_cache rows are written as PENDING (is_applied=false) at dispatch.
// The agent answers a network_access_sync push with network_access_ack{success}.
// That reply used to be logged and thrown away while cacheAccessRulesForAgent had
// already stamped is_applied=TRUE from a goroutine -- so an agent whose iptables
// rebuild failed still showed an enforced ACL in the Firewall Rules UI that did
// not exist in its kernel. A device read as protected while its traffic was free.
//
// These pins prove the reply now decides the cache state: promote on success,
// force back to pending AND alarm on failure.

import (
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

const netAckAgentID = "agent-net-ack"

func netAckGateway(t *testing.T, events chan NotificationEvent) (*Gateway, *AgentConnection, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	agent := &AgentConnection{ID: netAckAgentID, Hostname: "edge-net-01"}
	gw := &Gateway{
		agents:                 map[string]*AgentConnection{netAckAgentID: agent},
		dbManager:              &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		notificationDispatcher: &NotificationDispatcher{eventChan: events},
	}
	return gw, agent, mock
}

// success=true: the cache is promoted to applied and NO operator alert fires.
func TestHandleNetworkAccessAckSuccessPromotesCache(t *testing.T) {
	events := make(chan NotificationEvent, 1)
	gw, agent, mock := netAckGateway(t, events)

	mock.ExpectExec(`UPDATE firewall_rules_cache SET is_applied = TRUE, applied_at = NOW\(\) WHERE agent_id = \$1`).
		WithArgs(netAckAgentID).
		WillReturnResult(sqlmock.NewResult(0, 3))

	gw.handleNetworkAccessAck(agent, GatewayMessage{
		Type: "network_access_ack",
		Data: map[string]interface{}{"success": true},
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expected the cache to be promoted to applied: %v", err)
	}
	select {
	case ev := <-events:
		t.Fatalf("a successful apply raised an alert (%q): an alarm that cries wolf gets muted", ev.Type)
	case <-time.After(150 * time.Millisecond):
	}
}

// success=false: the cache is forced back to pending AND a critical alert fires.
// The failure must be loud -- a silently-pending ACL still reads as "not applied"
// in the UI, which is truthful, but the operator has no reason to look.
func TestHandleNetworkAccessAckFailureMarksPendingAndAlerts(t *testing.T) {
	events := make(chan NotificationEvent, 1)
	gw, agent, mock := netAckGateway(t, events)

	mock.ExpectExec(`UPDATE firewall_rules_cache SET is_applied = FALSE, applied_at = NULL WHERE agent_id = \$1`).
		WithArgs(netAckAgentID).
		WillReturnResult(sqlmock.NewResult(0, 3))

	gw.handleNetworkAccessAck(agent, GatewayMessage{
		Type: "network_access_ack",
		Data: map[string]interface{}{"success": false, "error": "iptables-restore: chain rebuild failed"},
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expected the cache to be forced back to pending: %v", err)
	}
	select {
	case ev := <-events:
		if string(ev.Type) != "network_access_sync_failed" {
			t.Errorf("event type = %q, want network_access_sync_failed", ev.Type)
		}
		if ev.Severity != SeverityCritical {
			t.Errorf("severity = %v, want SeverityCritical -- an unenforced ACL is a security gap", ev.Severity)
		}
		if ev.SourceID != netAckAgentID {
			t.Errorf("SourceID = %q, want %q -- an alert with no device is unactionable", ev.SourceID, netAckAgentID)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a failed network access sync raised no alert: the operator has no way to learn the ACL is not enforced")
	}
}

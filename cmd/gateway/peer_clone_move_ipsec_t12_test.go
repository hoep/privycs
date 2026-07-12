package main

// Coverage tests for cmd/gateway/peer_clone_move_ipsec.go.
// Unique prefix TestT12A.

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func t12AIPSecGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock, *sql.DB) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	g := &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:    map[string]*AgentConnection{},
	}
	return g, mock, db
}

// t12AIPSecConnRows builds a full row matching LoadConnectionForCloneRow's scan order.
func t12AIPSecConnRows(connID int, connName, agentID, pubKey string) *sqlmock.Rows {
	cols := []string{
		"id", "connection_name", "interface_id", "interface_name", "agent_id",
		"remote_id", "remote_id_type", "remote_address", "remote_port",
		"local_ts", "remote_ts", "connection_type",
		"start_action", "close_action", "dpd_action",
		"auth_method", "remote_cert_id", "psk_encrypted", "eap_identity", "eap_password_encrypted",
		"virtual_ip", "virtual_ipv6", "request_virtual_ip",
		"user_id", "peer_networks", "server_networks", "device_type", "interface_role",
	}
	return sqlmock.NewRows(cols).AddRow(
		connID, connName, 2, "ipsec0", agentID,
		"remote-id-1", "fqdn", "1.2.3.4", 500,
		"0.0.0.0/0", "0.0.0.0/0", "tunnel",
		"start", "trap", "clear",
		"psk", 0, "", "", "",
		"10.99.0.5", "", false,
		nil, "", "", "mobile", "server",
	)
}

func TestT12AProcessOneIPSecConnection_LoadFails(t *testing.T) {
	g, _, db := t12AIPSecGateway(t)
	target := &targetInterfaceInfo{ID: 1, InterfaceName: "ipsec0", AgentID: "agent-1"}

	result := g.processOneIPSecConnection(context.Background(), db, 42, target, "clone")

	if result.Status != "error" {
		t.Fatalf("expected error status, got %q", result.Status)
	}
	if !strings.Contains(result.Error, "load connection") {
		t.Fatalf("expected 'load connection' in error, got %q", result.Error)
	}
}

func TestT12AProcessOneIPSecConnection_DuplicateName(t *testing.T) {
	g, mock, db := t12AIPSecGateway(t)
	target := &targetInterfaceInfo{ID: 1, InterfaceName: "ipsec0", AgentID: "agent-1"}

	mock.ExpectQuery(`FROM ipsec_connections`).WithArgs(42).
		WillReturnRows(t12AIPSecConnRows(42, "conn-a", "agent-src", "pub1"))
	mock.ExpectQuery(`FROM ipsec_connections`).WithArgs(1, "conn-a").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	result := g.processOneIPSecConnection(context.Background(), db, 42, target, "clone")

	if result.Status != "error" {
		t.Fatalf("expected error status, got %q", result.Status)
	}
	if !strings.Contains(result.Error, "already exists") {
		t.Fatalf("expected 'already exists' in error, got %q", result.Error)
	}
}

func TestT12AProcessOneIPSecConnection_AgentDeployFails(t *testing.T) {
	g, mock, db := t12AIPSecGateway(t)
	target := &targetInterfaceInfo{ID: 1, InterfaceName: "ipsec0", AgentID: "agent-1"}

	mock.ExpectQuery(`FROM ipsec_connections`).WithArgs(42).
		WillReturnRows(t12AIPSecConnRows(42, "conn-a", "agent-src", "pub1"))
	mock.ExpectQuery(`FROM ipsec_connections`).WithArgs(1, "conn-a").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	result := g.processOneIPSecConnection(context.Background(), db, 42, target, "clone")

	if result.Status != "error" {
		t.Fatalf("expected error status, got %q", result.Status)
	}
	if !strings.Contains(result.Error, "agent deploy failed") {
		t.Fatalf("expected 'agent deploy failed' in error, got %q", result.Error)
	}
}

func TestT12ACopyIPSecRoutingRule_NoRowNoPanic(t *testing.T) {
	g, _, db := t12AIPSecGateway(t)
	// No expectations queued -> GetConnectionRoutingRuleRow errors -> function
	// returns silently without inserting anything.
	g.copyIPSecRoutingRule(context.Background(), db, 1, 2, 3)
}

func TestT12ARemoveIPSecConnectionFromSource_NoAgentNoPanic(t *testing.T) {
	g, _, db := t12AIPSecGateway(t)
	src := &ipsecConnectionSource{
		ID: 5, ConnectionName: "conn-x", AgentID: "agent-offline", InterfaceName: "ipsec0", InterfaceID: 1,
	}
	// Agent isn't registered -> SendCommandAndWait fails gracefully; DB
	// deletes below also fail gracefully (errors ignored by the callee).
	g.removeIPSecConnectionFromSource(context.Background(), db, 5, src)
}

func TestT12AReEncryptIPSecConnectionSecretsForAgent_SameAgent_NoOp(t *testing.T) {
	g, _, db := t12AIPSecGateway(t)
	// srcAgentID == tgtAgentID short-circuits before any DB access.
	g.reEncryptIPSecConnectionSecretsForAgent(context.Background(), db, 1, "agent-1", "agent-1")
}

func TestT12AReEncryptIPSecConnectionSecretsForAgent_EmptyAgentIDs_NoOp(t *testing.T) {
	g, _, db := t12AIPSecGateway(t)
	g.reEncryptIPSecConnectionSecretsForAgent(context.Background(), db, 1, "", "agent-2")
	g.reEncryptIPSecConnectionSecretsForAgent(context.Background(), db, 1, "agent-1", "")
}

func TestT12AReEncryptIPSecConnectionSecretsForAgent_NilKeyManager_NoOp(t *testing.T) {
	g, _, db := t12AIPSecGateway(t)
	g.agentKeyManager = nil
	g.reEncryptIPSecConnectionSecretsForAgent(context.Background(), db, 1, "agent-1", "agent-2")
}

func TestT12AReEncryptIPSecConnectionSecretsForAgent_ListConnectionsError(t *testing.T) {
	g, _, db := t12AIPSecGateway(t)
	g.agentKeyManager = &AgentKeyManager{}
	// No expectations queued at all -> ListConnectionSecretsRows errors on
	// the first query -> the function logs a warning and returns.
	g.reEncryptIPSecConnectionSecretsForAgent(context.Background(), db, 7, "agent-1", "agent-2")
}

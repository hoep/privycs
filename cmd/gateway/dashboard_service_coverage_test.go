package main

import (
	"context"
	"database/sql"
	"sync"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// Tests for the previously -short-skipped DB paths in dashboard_service.go:
// GetServerList and getConfiguredAgentsFromDB. These run under -short using
// sqlmock (no real DB / network).
//
// Prefix: TestDashCov_ / helper prefix: dashCov

// dashCovGatewayWithDB builds a Gateway whose dbManager is backed by a sqlmock
// *sql.DB, mirroring the construction used elsewhere in the package.
func dashCovGatewayWithDB(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	g := &Gateway{
		dbManager: &DatabaseManager{
			connectionPool: &ConnectionPoolManager{currentDB: db},
		},
		agents:      make(map[string]*AgentConnection),
		agentsMutex: sync.RWMutex{},
	}
	return g, mock
}

// dashCovActiveAgentRows returns a single-row result matching the 9-column
// projection of ListActiveAgentConfigsRows.
func dashCovActiveAgentRows(agentID, hostname string) *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"agent_id", "agent_hostname", "agent_public_ip", "status",
		"last_seen", "public_ipv4", "public_ipv6", "public_fqdn", "location",
	}).AddRow(agentID, hostname, "1.2.3.4", "active",
		time.Now(), "1.2.3.4", nil, nil, "")
}

// dashCovCapabilityRows returns the 9-column projection of
// GetAgentDNSAndCapabilityRow.
func dashCovCapabilityRows(awgCapable bool) *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"dns_ipv4_primary", "dns_ipv4_secondary", "dns_ipv6_primary", "dns_ipv6_secondary",
		"awg_capable", "is_container", "dns_routing_capable", "coredns_installed", "coredns_version",
	}).AddRow(nil, nil, nil, nil, awgCapable, false, true, true, "1.14.7")
}

func TestDashCov_GetConfiguredAgentsFromDB_NilDBManager(t *testing.T) {
	t.Parallel()
	// No dbManager -> falls back to GetConnectedAgents(). With no connected
	// agents this returns an empty (non-nil) slice and touches no DB.
	g := &Gateway{
		agents:      make(map[string]*AgentConnection),
		agentsMutex: sync.RWMutex{},
	}
	out := g.getConfiguredAgentsFromDB(context.Background())
	if out == nil {
		t.Fatal("expected non-nil slice")
	}
	if len(out) != 0 {
		t.Fatalf("expected 0 agents, got %d", len(out))
	}
}

func TestDashCov_GetConfiguredAgentsFromDB_QueryError_FallsBack(t *testing.T) {
	t.Parallel()
	g, mock := dashCovGatewayWithDB(t)
	mock.ExpectQuery("SELECT agent_id, COALESCE").WillReturnError(sql.ErrConnDone)

	out := g.getConfiguredAgentsFromDB(context.Background())
	// Query failed -> fall back to connected agents (none) -> empty slice.
	if len(out) != 0 {
		t.Fatalf("expected fallback to 0 connected agents, got %d", len(out))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestDashCov_GetConfiguredAgentsFromDB_Success(t *testing.T) {
	t.Parallel()
	g, mock := dashCovGatewayWithDB(t)
	mock.ExpectQuery("SELECT agent_id, COALESCE").
		WillReturnRows(dashCovActiveAgentRows("agent-prod-1", "prod-01.example.com"))
	// Per-agent capability enrichment query.
	mock.ExpectQuery("SELECT dns_ipv4_primary").
		WithArgs("agent-prod-1").
		WillReturnRows(dashCovCapabilityRows(true))

	out := g.getConfiguredAgentsFromDB(context.Background())
	if len(out) != 1 {
		t.Fatalf("expected 1 agent, got %d", len(out))
	}
	agent := out[0]
	if agent["id"] != "agent-prod-1" {
		t.Fatalf("unexpected id: %v", agent["id"])
	}
	if agent["awg_capable"] != true {
		t.Fatalf("expected awg_capable true, got %v", agent["awg_capable"])
	}
	if agent["dns_routing_capable"] != true {
		t.Fatalf("expected dns_routing_capable true, got %v", agent["dns_routing_capable"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestDashCov_GetConfiguredAgentsFromDB_CapabilityQueryMissing(t *testing.T) {
	t.Parallel()
	g, mock := dashCovGatewayWithDB(t)
	mock.ExpectQuery("SELECT agent_id, COALESCE").
		WillReturnRows(dashCovActiveAgentRows("agent-prod-2", "prod-02.example.com"))
	// Capability row absent -> defaults applied.
	mock.ExpectQuery("SELECT dns_ipv4_primary").
		WithArgs("agent-prod-2").
		WillReturnError(sql.ErrNoRows)

	out := g.getConfiguredAgentsFromDB(context.Background())
	if len(out) != 1 {
		t.Fatalf("expected 1 agent, got %d", len(out))
	}
	if out[0]["awg_capable"] != false {
		t.Fatalf("expected awg_capable to default false, got %v", out[0]["awg_capable"])
	}
	if out[0]["coredns_installed"] != false {
		t.Fatalf("expected coredns_installed to default false, got %v", out[0]["coredns_installed"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestDashCov_GetServerList_ReturnsAllValidAgents(t *testing.T) {
	t.Parallel()
	g, mock := dashCovGatewayWithDB(t)
	// Two well-formed agents. The name-based test-agent blacklist was removed, so
	// both are production sites -- even the one whose name contains "test".
	rows := sqlmock.NewRows([]string{
		"agent_id", "agent_hostname", "agent_public_ip", "status",
		"last_seen", "public_ipv4", "public_ipv6", "public_fqdn", "location",
	}).
		AddRow("agent-prod-real", "prod-01.example.com", "1.2.3.4", "active",
			time.Now(), "1.2.3.4", nil, nil, "").
		AddRow("agent-privycs-test-rhel-local", "privycs-test-rhel.local", "5.6.7.8", "active",
			time.Now(), "5.6.7.8", nil, nil, "privycs-test-rhel.local")
	mock.ExpectQuery("SELECT agent_id, COALESCE").WillReturnRows(rows)
	// Capability query runs per scanned agent.
	mock.ExpectQuery("SELECT dns_ipv4_primary").
		WithArgs("agent-prod-real").
		WillReturnRows(dashCovCapabilityRows(true))
	mock.ExpectQuery("SELECT dns_ipv4_primary").
		WithArgs("agent-privycs-test-rhel-local").
		WillReturnRows(dashCovCapabilityRows(false))
	// getAgentHealthStatus runs for every surviving production agent (no health data).
	mock.ExpectQuery("SELECT healthy_services").
		WithArgs("agent-prod-real").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("SELECT healthy_services").
		WithArgs("agent-privycs-test-rhel-local").
		WillReturnError(sql.ErrNoRows)

	servers := g.GetServerList(context.Background())
	if len(servers) != 2 {
		t.Fatalf("expected 2 production servers (no name filtering), got %d", len(servers))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestDashCov_GetServerList_Empty(t *testing.T) {
	t.Parallel()
	g, mock := dashCovGatewayWithDB(t)
	mock.ExpectQuery("SELECT agent_id, COALESCE").WillReturnRows(sqlmock.NewRows([]string{
		"agent_id", "agent_hostname", "agent_public_ip", "status",
		"last_seen", "public_ipv4", "public_ipv6", "public_fqdn", "location",
	}))

	servers := g.GetServerList(context.Background())
	if len(servers) != 0 {
		t.Fatalf("expected 0 servers, got %d", len(servers))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestDashCov_GetServerList_QueryError_FallsBack(t *testing.T) {
	t.Parallel()
	g, mock := dashCovGatewayWithDB(t)
	// Connect one production agent in-memory so the fallback path yields it.
	g.agents["agent-conn-1"] = &AgentConnection{
		ID:            "agent-conn-1",
		Location:      "datacenter-eu",
		ConnectedAt:   time.Now(),
		LastHeartbeat: time.Now(),
	}
	mock.ExpectQuery("SELECT agent_id, COALESCE").WillReturnError(sql.ErrConnDone)
	// Fallback GetConnectedAgents() enriches each connected agent via the
	// capability query.
	mock.ExpectQuery("SELECT dns_ipv4_primary").
		WithArgs("agent-conn-1").
		WillReturnRows(dashCovCapabilityRows(false))
	// Surviving production agent triggers a health lookup.
	mock.ExpectQuery("SELECT healthy_services").
		WithArgs("agent-conn-1").
		WillReturnError(sql.ErrNoRows)

	servers := g.GetServerList(context.Background())
	if len(servers) != 1 {
		t.Fatalf("expected 1 fallback production server, got %d", len(servers))
	}
	if servers[0]["id"] != "agent-conn-1" {
		t.Fatalf("unexpected agent: %v", servers[0]["id"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

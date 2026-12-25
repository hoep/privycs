package main

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// This file adds coverage for cmd/gateway/network_access_sync.go. Every
// top-level identifier is prefixed with "UcNetAccess" to avoid collisions with
// sibling test files. It relies only on go-sqlmock (via pkg/testutil) and the
// exported Gateway/DatabaseManager types.

// ucNetAccessEntryCols mirrors the six columns the three grant queries
// (direct/group/matrix) return, consumed by scanNetworkAccessEntries.
var ucNetAccessEntryCols = []string{
	"network_cidr", "network_name", "access_type",
	"allowed_protocols", "allowed_ports", "denied_ports",
}

// ucNetAccessMappingCols mirrors the five columns the VPN-client-mapping and
// unassigned-peer queries return.
var ucNetAccessMappingCols = []string{
	"user_id", "vpn_ip", "vpn_ipv6", "protocol", "peer_name",
}

// ucNetAccessGateway builds a *Gateway wired to a sqlmock-backed
// *DatabaseManager and an empty agents map, returning the mock for expectation
// setup.
func ucNetAccessGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{
		agents:    make(map[string]*AgentConnection),
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
	}
	return g, mock
}

// ---------------------------------------------------------------------------
// scanNetworkAccessEntries -- pure scan path (no receiver).
// ---------------------------------------------------------------------------

func TestUcNetAccessScanEntriesErrorPassthrough(t *testing.T) {
	t.Parallel()
	sentinel := errors.New("query failed")
	entries, err := scanNetworkAccessEntries(nil, sentinel)
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected sentinel error, got %v", err)
	}
	if entries != nil {
		t.Fatalf("expected nil entries on error, got %v", entries)
	}
}

func TestUcNetAccessScanEntriesSuccess(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("SELECT n.network_cidr").
		WillReturnRows(sqlmock.NewRows(ucNetAccessEntryCols).
			AddRow("10.0.0.0/24", "office", "allow", "{tcp,udp}", "{80,443}", "{22}").
			AddRow("10.0.1.0/24", "dmz", "deny", "{}", "{}", "{}"))

	entries, err := scanNetworkAccessEntries(
		db.QueryContext(context.Background(), "SELECT n.network_cidr FROM x"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	first := entries[0]
	if first.NetworkCIDR != "10.0.0.0/24" || first.AccessType != "allow" {
		t.Errorf("unexpected first entry: %+v", first)
	}
	if len(first.AllowedProtocols) != 2 || first.AllowedProtocols[0] != "tcp" {
		t.Errorf("unexpected protocols: %v", first.AllowedProtocols)
	}
	if len(first.AllowedPorts) != 2 || first.AllowedPorts[0] != 80 || first.AllowedPorts[1] != 443 {
		t.Errorf("unexpected allowed ports: %v", first.AllowedPorts)
	}
	if len(first.DeniedPorts) != 1 || first.DeniedPorts[0] != 22 {
		t.Errorf("unexpected denied ports: %v", first.DeniedPorts)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestUcNetAccessScanEntriesScanError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	// Only one column returned -> Scan into six destinations fails.
	mock.ExpectQuery("SELECT n.network_cidr").
		WillReturnRows(sqlmock.NewRows([]string{"network_cidr"}).AddRow("10.0.0.0/24"))

	_, err := scanNetworkAccessEntries(
		db.QueryContext(context.Background(), "SELECT n.network_cidr FROM x"))
	if err == nil {
		t.Fatalf("expected scan error, got nil")
	}
}

// ---------------------------------------------------------------------------
// getVPNClientUserMappings / getUnassignedClientPeers
// ---------------------------------------------------------------------------

func TestUcNetAccessGetVPNClientUserMappingsSuccess(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("WITH wg_peers AS").
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows(ucNetAccessMappingCols).
			AddRow("user-1", "10.101.0.4", "fd52::4", "wireguard", "laptop").
			AddRow("user-2", "10.101.0.5", "", "openvpn", "phone"))

	mappings, err := getVPNClientUserMappings(context.Background(), db, "agent-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mappings) != 2 {
		t.Fatalf("expected 2 mappings, got %d", len(mappings))
	}
	if mappings[0].UserID != "user-1" || mappings[0].Protocol != "wireguard" || mappings[0].VPNIPv6 != "fd52::4" {
		t.Errorf("unexpected first mapping: %+v", mappings[0])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestUcNetAccessGetVPNClientUserMappingsQueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("WITH wg_peers AS").
		WithArgs("agent-1").
		WillReturnError(errors.New("boom"))

	_, err := getVPNClientUserMappings(context.Background(), db, "agent-1")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestUcNetAccessGetUnassignedClientPeersSuccess(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("WITH unassigned AS").
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows(ucNetAccessMappingCols).
			AddRow("", "10.101.0.9", "", "wireguard", "guest"))

	peers, err := getUnassignedClientPeers(context.Background(), db, "agent-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(peers) != 1 || peers[0].VPNIP != "10.101.0.9" || peers[0].UserID != "" {
		t.Fatalf("unexpected peers: %+v", peers)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestUcNetAccessGetUnassignedClientPeersQueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("WITH unassigned AS").
		WithArgs("agent-1").
		WillReturnError(errors.New("boom"))

	_, err := getUnassignedClientPeers(context.Background(), db, "agent-1")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

// ---------------------------------------------------------------------------
// resolveUserNetworkAccess -- merge of direct/group/matrix with de-dup.
// ---------------------------------------------------------------------------

func ucNetAccessExpectUserEmail(mock sqlmock.Sqlmock, email string) {
	mock.ExpectQuery("SELECT COALESCE\\(email").
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"email", "is_active"}).AddRow(email, true))
}

func TestUcNetAccessResolveUserNetworkAccessMergeDedup(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)

	ucNetAccessExpectUserEmail(mock, "alice@example.com")
	// Direct grant.
	mock.ExpectQuery("FROM user_network_access una").
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows(ucNetAccessEntryCols).
			AddRow("10.0.0.0/24", "direct", "allow", "{}", "{}", "{}"))
	// Group grant -- distinct CIDR, kept.
	mock.ExpectQuery("FROM group_network_access gna").
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows(ucNetAccessEntryCols).
			AddRow("10.0.1.0/24", "group", "allow", "{}", "{}", "{}"))
	// Matrix grant -- duplicate of direct CIDR, de-duplicated away.
	mock.ExpectQuery("FROM access_control_matrix acm").
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows(ucNetAccessEntryCols).
			AddRow("10.0.0.0/24", "matrix-dup", "allow", "{}", "{}", "{}"))

	entries, userName, err := resolveUserNetworkAccess(context.Background(), db, "user-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if userName != "alice@example.com" {
		t.Errorf("unexpected userName: %q", userName)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 merged entries (matrix dup dropped), got %d: %+v", len(entries), entries)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestUcNetAccessResolveUserNetworkAccessDirectError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	ucNetAccessExpectUserEmail(mock, "alice@example.com")
	mock.ExpectQuery("FROM user_network_access una").
		WithArgs("user-1").
		WillReturnError(errors.New("direct boom"))

	_, userName, err := resolveUserNetworkAccess(context.Background(), db, "user-1")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	// userName is still returned even on the direct-query failure path.
	if userName != "alice@example.com" {
		t.Errorf("expected userName preserved, got %q", userName)
	}
}

// ---------------------------------------------------------------------------
// resolveAccessRulesForAgent -- receiver method over the full pipeline.
// ---------------------------------------------------------------------------

func TestUcNetAccessResolveAccessRulesForAgentMappingsError(t *testing.T) {
	t.Parallel()
	g, mock := ucNetAccessGateway(t)
	mock.ExpectQuery("WITH wg_peers AS").
		WithArgs("agent-1").
		WillReturnError(errors.New("mappings boom"))

	_, err := g.resolveAccessRulesForAgent(context.Background(), "agent-1")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestUcNetAccessResolveAccessRulesForAgentEmpty(t *testing.T) {
	t.Parallel()
	g, mock := ucNetAccessGateway(t)
	// Zero mappings -> early return with empty (non-nil) slice, no further queries.
	mock.ExpectQuery("WITH wg_peers AS").
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows(ucNetAccessMappingCols))

	rules, err := g.resolveAccessRulesForAgent(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rules == nil || len(rules) != 0 {
		t.Fatalf("expected empty non-nil rules, got %v", rules)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestUcNetAccessResolveAccessRulesForAgentFull(t *testing.T) {
	t.Parallel()
	g, mock := ucNetAccessGateway(t)

	// One assigned client for user-1.
	mock.ExpectQuery("WITH wg_peers AS").
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows(ucNetAccessMappingCols).
			AddRow("user-1", "10.101.0.4", "fd52::4", "wireguard", "laptop"))
	// Per-user access resolution (email + 3 grant queries).
	ucNetAccessExpectUserEmail(mock, "alice@example.com")
	mock.ExpectQuery("FROM user_network_access una").
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows(ucNetAccessEntryCols).
			AddRow("10.0.0.0/24", "office", "allow", "{tcp}", "{443}", "{}"))
	mock.ExpectQuery("FROM group_network_access gna").
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows(ucNetAccessEntryCols))
	mock.ExpectQuery("FROM access_control_matrix acm").
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows(ucNetAccessEntryCols))
	// Unassigned peers pass -- one default-deny device.
	mock.ExpectQuery("WITH unassigned AS").
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows(ucNetAccessMappingCols).
			AddRow("", "10.101.0.9", "", "wireguard", "guest"))

	rules, err := g.resolveAccessRulesForAgent(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rules) != 2 {
		t.Fatalf("expected 2 rules (1 assigned + 1 unassigned), got %d: %+v", len(rules), rules)
	}
	if rules[0].UserID != "user-1" || rules[0].UserName != "alice@example.com" {
		t.Errorf("unexpected assigned rule: %+v", rules[0])
	}
	if len(rules[0].AllowedNetworks) != 1 || rules[0].AllowedNetworks[0].NetworkCIDR != "10.0.0.0/24" {
		t.Errorf("unexpected allowed networks: %+v", rules[0].AllowedNetworks)
	}
	if rules[1].UserName != "(unassigned)" || len(rules[1].AllowedNetworks) != 0 {
		t.Errorf("unexpected unassigned rule: %+v", rules[1])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// cacheAccessRulesForAgent -- replaces the rows of the agent (ACCEPT/DROP).
// ---------------------------------------------------------------------------

func TestUcNetAccessCacheAccessRulesForAgent(t *testing.T) {
	t.Parallel()
	g, mock := ucNetAccessGateway(t)

	mock.ExpectBegin()
	mock.ExpectExec("DELETE FROM firewall_rules_cache").
		WithArgs("agent-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	// One statement for all; a value PostgreSQL would refuse is left out.
	mock.ExpectExec("INSERT INTO firewall_rules_cache").
		WithArgs("agent-1", `{"user-1","user-1"}`, sqlmock.AnyArg(), `{"10.101.0.4","10.101.0.4"}`,
			`{"10.0.0.0/24","10.0.1.0/24"}`, `{"ACCEPT","DROP"}`, `{"laptop","laptop"}`, `{"wireguard","wireguard"}`).
		WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectCommit()

	rules := []NetworkAccessSyncRule{
		{
			SourceIP: "10.101.0.4",
			Protocol: "wireguard",
			UserID:   "user-1",
			PeerName: "laptop",
			AllowedNetworks: []NetworkAccessSyncEntry{
				{NetworkCIDR: "10.0.0.0/24", NetworkName: "office", AccessType: "allow"},
				{NetworkCIDR: "10.0.1.0/24", NetworkName: "dmz", AccessType: "deny"},
				{NetworkCIDR: "10.0.2.1/24", NetworkName: "typo", AccessType: "allow"},
			},
		},
	}

	g.cacheAccessRulesForAgent("agent-1", rules)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// sync entry points -- reachable branches without a live agent connection.
// ---------------------------------------------------------------------------

func TestUcNetAccessSyncToAllAgentsNoAgents(t *testing.T) {
	t.Parallel()
	g, _ := ucNetAccessGateway(t)
	// Empty agents map -> iterates nothing, no queries, no panic.
	g.syncNetworkAccessToAllAgents()
}

func TestUcNetAccessSyncToAgentNotConnected(t *testing.T) {
	t.Parallel()
	g, mock := ucNetAccessGateway(t)
	// resolveAccessRulesForAgent runs first (zero mappings -> empty rules),
	// then the agent-not-connected branch returns without sending.
	mock.ExpectQuery("WITH wg_peers AS").
		WithArgs("agent-x").
		WillReturnRows(sqlmock.NewRows(ucNetAccessMappingCols))

	g.syncNetworkAccessToAgent("agent-x")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestUcNetAccessSyncToAgentResolveError(t *testing.T) {
	t.Parallel()
	g, mock := ucNetAccessGateway(t)
	// resolveAccessRulesForAgent fails -> logged and returned early.
	mock.ExpectQuery("WITH wg_peers AS").
		WithArgs("agent-y").
		WillReturnError(errors.New("resolve boom"))

	g.syncNetworkAccessToAgent("agent-y")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// A deactivated user keeps no access: no grant query runs and the devices get
// only the per-client DROP. Grants to "all users" used to keep working.
func TestResolveUserNetworkAccess_InactiveUserGetsNoAccess(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("SELECT COALESCE\\(email").
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"email", "is_active"}).AddRow("gone@example.com", false))

	entries, userName, err := resolveUserNetworkAccess(context.Background(), db, "user-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 0 || entries == nil {
		t.Fatalf("want an empty, non-nil entry list, got %+v", entries)
	}
	if userName != "gone@example.com" {
		t.Errorf("unexpected userName: %q", userName)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// A deleted user (an OpenVPN or IPSec client still naming the old id) keeps
// no access either.
func TestResolveUserNetworkAccess_DeletedUserGetsNoAccess(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("SELECT COALESCE\\(email").
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"email", "is_active"}))

	entries, _, err := resolveUserNetworkAccess(context.Background(), db, "user-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("want no entries, got %+v", entries)
	}
}

package main

// Coverage tests for firewall_service.go (Phase F-127).
//
// Covers:
//   NewFirewallService              -- trivial constructor + default mode
//   NewFirewallRulesCacheRepository -- trivial constructor
//   ruleToIPTablesArgs              -- pure rule -> argv translator
//
// ruleToIPTablesArgs is the pure half of the firewall service: it
// produces the iptables argv slice that the exec layer hands to the
// kernel. Pin this contract densely because a malformed argv either
// silently drops rules or worse, opens unintended traffic paths.

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/testutil"
)

// ============================================================================
// Constructors
// ============================================================================

// CONTRACT PIN: default mode MUST be "iptables", not "nftables" or
// empty. Several downstream branches read this field and would
// behave wrongly with the wrong default.
func TestNewFirewallService_DefaultsToIPTablesMode(t *testing.T) {
	t.Parallel()
	s := NewFirewallService(nil, nil, nil)
	if s == nil {
		t.Fatal("svc must not be nil")
	}
	if s.mode != "iptables" {
		t.Errorf("default mode: got %q want iptables", s.mode)
	}
}

func TestNewFirewallService_DependenciesStoredByReference(t *testing.T) {
	t.Parallel()
	rg := &FirewallRuleGenerator{}
	cache := &FirewallRulesCacheRepository{}
	s := NewFirewallService(nil, rg, cache)
	if s.ruleGenerator != rg {
		t.Error("ruleGenerator dependency lost")
	}
	if s.firewallCacheRepo != cache {
		t.Error("firewallCacheRepo dependency lost")
	}
}

func TestNewFirewallRulesCacheRepository_Constructor(t *testing.T) {
	t.Parallel()
	r := NewFirewallRulesCacheRepository(nil)
	if r == nil {
		t.Fatal("repo must not be nil")
	}
}

// ============================================================================
// ruleToIPTablesArgs -- pure translator
// ============================================================================

// CONTRACT PIN: a minimal accept-everything rule produces just
// ["-A", chain, "-j", action]. Any extra args here would silently
// narrow the rule's match.
func TestRuleToIPTablesArgs_MinimalAcceptEverything(t *testing.T) {
	t.Parallel()
	s := NewFirewallService(nil, nil, nil)
	got := s.ruleToIPTablesArgs("USER_alice", services.FirewallRule{
		Action: "ACCEPT",
	})
	want := []string{"-A", "USER_alice", "-j", "ACCEPT"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

// CONTRACT PIN: 0.0.0.0/0 in DestinationCIDR is interpreted as
// "any destination" and MUST be elided from the argv. Otherwise
// iptables happily matches it, but it's redundant noise that bloats
// the chain and slows hot-path packet inspection.
func TestRuleToIPTablesArgs_OmitsAnyDestinationCIDR(t *testing.T) {
	t.Parallel()
	s := NewFirewallService(nil, nil, nil)
	got := s.ruleToIPTablesArgs("c", services.FirewallRule{
		DestinationCIDR: "0.0.0.0/0",
		Action:          "DROP",
	})
	for _, a := range got {
		if a == "-d" {
			t.Errorf("0.0.0.0/0 should be elided, but argv contains -d: %v", got)
		}
	}
}

// CONTRACT PIN: a destination port without a protocol MUST NOT be
// emitted (iptables requires -p before --dport). Otherwise the rule
// would be rejected by iptables-restore and the chain would be
// left in an inconsistent state mid-sync.
func TestRuleToIPTablesArgs_PortWithoutProtocolNotEmitted(t *testing.T) {
	t.Parallel()
	s := NewFirewallService(nil, nil, nil)
	got := s.ruleToIPTablesArgs("c", services.FirewallRule{
		DestinationPort: 443,
		Action:          "ACCEPT",
	})
	for _, a := range got {
		if a == "--dport" {
			t.Errorf("port without protocol should not be emitted: %v", got)
		}
	}
}

// CONTRACT PIN: protocol "all" is the magic value meaning "no -p
// arg". This matches iptables semantics where -p all is the default.
func TestRuleToIPTablesArgs_AllProtocolElided(t *testing.T) {
	t.Parallel()
	s := NewFirewallService(nil, nil, nil)
	got := s.ruleToIPTablesArgs("c", services.FirewallRule{
		Protocol: "all",
		Action:   "ACCEPT",
	})
	for _, a := range got {
		if a == "-p" {
			t.Errorf("Protocol=all should be elided, got argv: %v", got)
		}
	}
}

// Happy path: full rule with all optional fields populated.
func TestRuleToIPTablesArgs_FullRule(t *testing.T) {
	t.Parallel()
	s := NewFirewallService(nil, nil, nil)
	got := s.ruleToIPTablesArgs("USER_bob", services.FirewallRule{
		SourceIP:        "10.0.0.42",
		DestinationCIDR: "192.168.1.0/24",
		Protocol:        "tcp",
		DestinationPort: 443,
		Action:          "ACCEPT",
		Comment:         "user-bob-https",
	})
	want := []string{
		"-A", "USER_bob",
		"-s", "10.0.0.42",
		"-d", "192.168.1.0/24",
		"-p", "tcp",
		"--dport", "443",
		"-j", "ACCEPT",
		"-m", "comment", "--comment", "user-bob-https",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("\n got: %v\nwant: %v", got, want)
	}
}

// CONTRACT PIN: an empty Comment must NOT emit `-m comment` at all.
// Otherwise iptables would reject the unmatched `--comment ""`.
func TestRuleToIPTablesArgs_EmptyCommentNoCommentArgs(t *testing.T) {
	t.Parallel()
	s := NewFirewallService(nil, nil, nil)
	got := s.ruleToIPTablesArgs("c", services.FirewallRule{
		Action:  "ACCEPT",
		Comment: "",
	})
	for _, a := range got {
		if a == "-m" || a == "--comment" {
			t.Errorf("empty comment must not emit -m/--comment: %v", got)
		}
	}
}

// ============================================================================
// FirewallRulesCacheRepository -- DB-backed CRUD (via go-sqlmock)
// ============================================================================
//
// These exercise the SQL/scan layer of the cache repository: the
// argument ordering of INSERT, the WHERE clause of DELETE, the
// row->struct scan mapping, and the NULL-agent_id handling. None of
// them touch iptables or a live agent; the only external dependency
// (the database) is a sqlmock that asserts the literal query shape.

// CONTRACT PIN: InsertRule must pass all 14 columns in the documented
// order. A reordering here would silently write source_ip into the
// destination column, etc. We pin the exact arg vector.
func TestFWCacheRepo_InsertRule_ArgOrderAndColumns(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	repo := NewFirewallRulesCacheRepository(db)

	now := time.Now()
	entry := &FirewallRuleCacheEntry{
		UserID:          "user-1",
		AgentID:         "agent-9",
		RuleChain:       "PRIVYCS_USER_user1",
		RuleType:        "iptables",
		RuleContent:     "iptables -A FORWARD -j DROP",
		SourceIP:        "10.0.0.5",
		DestinationCIDR: "192.168.0.0/24",
		Protocol:        "tcp",
		DestinationPort: 443,
		Action:          "ACCEPT",
		IsApplied:       true,
		AppliedAt:       now,
		GeneratedAt:     now,
	}

	mock.ExpectExec(`INSERT INTO firewall_rules_cache`).
		WithArgs(
			"user-1", "agent-9", "PRIVYCS_USER_user1", "iptables", "iptables -A FORWARD -j DROP",
			"10.0.0.5", "192.168.0.0/24", "tcp", 443, "ACCEPT",
			true, now, now, nil, // ExpiresAt is a nil *time.Time
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.InsertRule(context.Background(), entry); err != nil {
		t.Fatalf("InsertRule: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestFWCacheRepo_InsertRule_DBErrorWrapped(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	repo := NewFirewallRulesCacheRepository(db)

	mock.ExpectExec(`INSERT INTO firewall_rules_cache`).
		WillReturnError(errors.New("boom"))

	err := repo.InsertRule(context.Background(), &FirewallRuleCacheEntry{})
	if err == nil {
		t.Fatal("expected error from InsertRule")
	}
}

// CONTRACT PIN: ClearUserRules must scope the DELETE to the given
// user_id. A missing WHERE here would flush every user's cache.
func TestFWCacheRepo_ClearUserRules_ScopesByUser(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	repo := NewFirewallRulesCacheRepository(db)

	mock.ExpectExec(`DELETE FROM firewall_rules_cache WHERE user_id = \$1`).
		WithArgs("user-7").
		WillReturnResult(sqlmock.NewResult(0, 3))

	if err := repo.ClearUserRules(context.Background(), "user-7"); err != nil {
		t.Fatalf("ClearUserRules: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestFWCacheRepo_ClearUserRules_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	repo := NewFirewallRulesCacheRepository(db)

	mock.ExpectExec(`DELETE FROM firewall_rules_cache`).
		WillReturnError(errors.New("boom"))

	if err := repo.ClearUserRules(context.Background(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

// CONTRACT PIN: ListUserRules maps each column to the right struct
// field. A scan-order mismatch is the classic silent-corruption bug,
// so we assert real field values, not just len()==1.
func TestFWCacheRepo_ListUserRules_ScanMapping(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	repo := NewFirewallRulesCacheRepository(db)

	now := time.Now()
	cols := []string{
		"id", "user_id", "agent_id", "rule_chain", "rule_type", "rule_content",
		"source_ip", "destination_cidr", "protocol", "destination_port", "action",
		"is_applied", "applied_at", "generated_at", "expires_at",
	}
	rows := sqlmock.NewRows(cols).AddRow(
		"id-1", "user-1", "agent-2", "CHAIN", "iptables", "rule-text",
		"10.0.0.1", "0.0.0.0/0", "udp", 53, "ACCEPT",
		true, now, now, nil,
	)
	mock.ExpectQuery(`SELECT[\s\S]*FROM firewall_rules_cache\s+WHERE user_id = \$1`).
		WithArgs("user-1").
		WillReturnRows(rows)

	got, err := repo.ListUserRules(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("ListUserRules: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 row, got %d", len(got))
	}
	r := got[0]
	if r.ID != "id-1" || r.UserID != "user-1" || r.AgentID != "agent-2" ||
		r.RuleChain != "CHAIN" || r.RuleContent != "rule-text" ||
		r.SourceIP != "10.0.0.1" || r.DestinationCIDR != "0.0.0.0/0" ||
		r.Protocol != "udp" || r.DestinationPort != 53 || r.Action != "ACCEPT" ||
		!r.IsApplied {
		t.Errorf("scan mapping mismatch: %+v", r)
	}
}

// CONTRACT PIN: a NULL agent_id must scan into an empty string, not
// crash the Scan with a "converting NULL to string" error.
func TestFWCacheRepo_ListUserRules_NullAgentID(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	repo := NewFirewallRulesCacheRepository(db)

	now := time.Now()
	cols := []string{
		"id", "user_id", "agent_id", "rule_chain", "rule_type", "rule_content",
		"source_ip", "destination_cidr", "protocol", "destination_port", "action",
		"is_applied", "applied_at", "generated_at", "expires_at",
	}
	rows := sqlmock.NewRows(cols).AddRow(
		"id-1", "user-1", nil, "CHAIN", "iptables", "rule-text",
		"10.0.0.1", "10.0.0.0/8", "all", 0, "DROP",
		false, now, now, nil,
	)
	mock.ExpectQuery(`FROM firewall_rules_cache`).
		WithArgs("user-1").
		WillReturnRows(rows)

	got, err := repo.ListUserRules(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("ListUserRules with NULL agent_id: %v", err)
	}
	if len(got) != 1 || got[0].AgentID != "" {
		t.Errorf("NULL agent_id must map to empty string, got %+v", got)
	}
}

func TestFWCacheRepo_ListUserRules_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	repo := NewFirewallRulesCacheRepository(db)

	mock.ExpectQuery(`FROM firewall_rules_cache`).
		WillReturnError(errors.New("boom"))

	if _, err := repo.ListUserRules(context.Background(), "u"); err == nil {
		t.Fatal("expected query error")
	}
}

// CONTRACT PIN: GetRuleStats projects the four aggregate columns into
// a stable map keyed by total_rules/total_users/applied_rules/
// expired_rules. Downstream JSON consumers depend on these keys.
func TestFWCacheRepo_GetRuleStats_MapShape(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	repo := NewFirewallRulesCacheRepository(db)

	rows := sqlmock.NewRows([]string{"total_rules", "total_users", "applied_rules", "expired_rules"}).
		AddRow(10, 3, 8, 2)
	mock.ExpectQuery(`SELECT[\s\S]*FROM firewall_rules_cache`).
		WillReturnRows(rows)

	stats, err := repo.GetRuleStats(context.Background())
	if err != nil {
		t.Fatalf("GetRuleStats: %v", err)
	}
	want := map[string]interface{}{
		"total_rules":   10,
		"total_users":   3,
		"applied_rules": 8,
		"expired_rules": 2,
	}
	if !reflect.DeepEqual(stats, want) {
		t.Errorf("stats map mismatch:\n got %v\nwant %v", stats, want)
	}
}

func TestFWCacheRepo_GetRuleStats_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	repo := NewFirewallRulesCacheRepository(db)

	mock.ExpectQuery(`FROM firewall_rules_cache`).
		WillReturnError(errors.New("boom"))

	if _, err := repo.GetRuleStats(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// CONTRACT PIN: ListAllRules selects the two extra COALESCE columns
// (peer_name, vpn_protocol) and must scan them into the struct.
func TestFWCacheRepo_ListAllRules_ScanIncludesPeerAndProtocol(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	repo := NewFirewallRulesCacheRepository(db)

	now := time.Now()
	cols := []string{
		"id", "user_id", "agent_id", "rule_chain", "rule_type", "rule_content",
		"source_ip", "destination_cidr", "protocol", "destination_port", "action",
		"is_applied", "applied_at", "generated_at", "expires_at",
		"peer_name", "vpn_protocol",
	}
	rows := sqlmock.NewRows(cols).AddRow(
		"id-1", "user-1", nil, "CHAIN", "iptables", "rule-text",
		"10.0.0.1", "10.0.0.0/8", "tcp", 22, "ACCEPT",
		true, now, now, nil,
		"laptop", "wireguard",
	)
	mock.ExpectQuery(`FROM firewall_rules_cache\s+WHERE is_applied = TRUE`).
		WillReturnRows(rows)

	got, err := repo.ListAllRules(context.Background())
	if err != nil {
		t.Fatalf("ListAllRules: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 row, got %d", len(got))
	}
	if got[0].PeerName != "laptop" || got[0].VPNProtocol != "wireguard" {
		t.Errorf("peer_name/vpn_protocol not scanned: %+v", got[0])
	}
	if got[0].AgentID != "" {
		t.Errorf("NULL agent_id must remain empty: %+v", got[0])
	}
}

func TestFWCacheRepo_ListAllRules_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	repo := NewFirewallRulesCacheRepository(db)

	mock.ExpectQuery(`FROM firewall_rules_cache`).
		WillReturnError(errors.New("boom"))

	if _, err := repo.ListAllRules(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// SyncAllUsers -- DB query path only
// ============================================================================
//
// SyncUserRules itself shells out to iptables and needs a real
// ruleGenerator, so we only exercise the upstream DB error path here:
// if the DISTINCT user_id query fails, SyncAllUsers must surface the
// error before touching any chain. The happy path (which would invoke
// SyncUserRules -> iptables) is intentionally NOT exercised.
func TestFWService_SyncAllUsers_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	s := NewFirewallService(db, nil, nil)

	mock.ExpectQuery(`SELECT DISTINCT user_id[\s\S]*FROM firewall_rules_cache`).
		WillReturnError(errors.New("boom"))

	if err := s.SyncAllUsers(context.Background(), 1); err == nil {
		t.Fatal("expected error from SyncAllUsers when user_id query fails")
	}
}

// Empty result set: no users -> no SyncUserRules calls -> nil error.
// This stays entirely on the DB side and never reaches iptables.
func TestFWService_SyncAllUsers_NoUsersNoError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	s := NewFirewallService(db, nil, nil)

	mock.ExpectQuery(`SELECT DISTINCT user_id[\s\S]*FROM firewall_rules_cache`).
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}))

	if err := s.SyncAllUsers(context.Background(), 1); err != nil {
		t.Fatalf("SyncAllUsers with no users: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

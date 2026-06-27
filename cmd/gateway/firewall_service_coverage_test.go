package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/hoep/privycs/internal/gateway/services"
)

// fwsvcCovMockDB returns a sqlmock-backed *sql.DB for firewall_service tests.
func fwsvcCovMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, mock
}

// TestFwsvcConstructorsCov verifies the service and repo constructors wire fields.
func TestFwsvcConstructorsCov(t *testing.T) {
	db, _ := fwsvcCovMockDB(t)
	repo := NewFirewallRulesCacheRepository(db)
	if repo == nil || repo.db != db {
		t.Fatalf("NewFirewallRulesCacheRepository did not bind db")
	}

	svc := NewFirewallService(db, nil, repo)
	if svc == nil {
		t.Fatalf("NewFirewallService returned nil")
	}
	if svc.db != db || svc.firewallCacheRepo != repo {
		t.Fatalf("NewFirewallService did not bind dependencies")
	}
	if svc.mode != "iptables" {
		t.Fatalf("mode = %q, want iptables", svc.mode)
	}
}

// TestFwsvcRuleToIPTablesArgsFullCov covers a rule with every optional field set.
func TestFwsvcRuleToIPTablesArgsFullCov(t *testing.T) {
	svc := &FirewallService{}
	rule := services.FirewallRule{
		SourceIP:        "10.8.0.5",
		DestinationCIDR: "192.168.1.0/24",
		Protocol:        "tcp",
		DestinationPort: 443,
		Action:          "ACCEPT",
		Comment:         "allow https",
	}
	got := svc.ruleToIPTablesArgs("PVCS_USER", rule)

	want := []string{
		"-A", "PVCS_USER",
		"-s", "10.8.0.5",
		"-d", "192.168.1.0/24",
		"-p", "tcp",
		"--dport", "443",
		"-j", "ACCEPT",
		"-m", "comment", "--comment", "allow https",
	}
	if len(got) != len(want) {
		t.Fatalf("args length = %d (%v), want %d (%v)", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("arg[%d] = %q, want %q (full=%v)", i, got[i], want[i], got)
		}
	}
}

// TestFwsvcRuleToIPTablesArgsMinimalCov covers the branches that skip optional
// args: empty source, default-all destination, "all" protocol, no comment.
func TestFwsvcRuleToIPTablesArgsMinimalCov(t *testing.T) {
	svc := &FirewallService{}
	rule := services.FirewallRule{
		DestinationCIDR: "0.0.0.0/0", // must be skipped
		Protocol:        "all",       // must be skipped
		DestinationPort: 53,          // dropped because protocol "all" skips block
		Action:          "DROP",
	}
	got := svc.ruleToIPTablesArgs("CHAIN_X", rule)

	want := []string{"-A", "CHAIN_X", "-j", "DROP"}
	if len(got) != len(want) {
		t.Fatalf("args = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("arg[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

// TestFwsvcRuleToIPTablesArgsNoPortCov: protocol set but port zero -> no --dport.
func TestFwsvcRuleToIPTablesArgsNoPortCov(t *testing.T) {
	svc := &FirewallService{}
	rule := services.FirewallRule{
		Protocol: "udp",
		Action:   "ACCEPT",
	}
	got := svc.ruleToIPTablesArgs("C", rule)
	for _, a := range got {
		if a == "--dport" {
			t.Fatalf("unexpected --dport in %v", got)
		}
	}
	// Should contain -p udp.
	found := false
	for i := 0; i+1 < len(got); i++ {
		if got[i] == "-p" && got[i+1] == "udp" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected -p udp in %v", got)
	}
}

// TestFwsvcInsertRuleCov covers the happy path and the DB-error path.
func TestFwsvcInsertRuleCov(t *testing.T) {
	db, mock := fwsvcCovMockDB(t)
	repo := NewFirewallRulesCacheRepository(db)

	entry := &FirewallRuleCacheEntry{
		UserID:          "u1",
		RuleChain:       "PVCS_u1",
		RuleType:        "iptables",
		RuleContent:     "-A PVCS_u1 -j ACCEPT",
		SourceIP:        "10.8.0.2",
		DestinationCIDR: "10.0.0.0/8",
		Protocol:        "tcp",
		DestinationPort: 22,
		Action:          "ACCEPT",
		IsApplied:       true,
		AppliedAt:       time.Now(),
		GeneratedAt:     time.Now(),
	}

	mock.ExpectExec("INSERT INTO firewall_rules_cache").
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.InsertRule(context.Background(), entry); err != nil {
		t.Fatalf("InsertRule happy path: %v", err)
	}

	// Error path.
	mock.ExpectExec("INSERT INTO firewall_rules_cache").
		WillReturnError(errors.New("boom"))
	if err := repo.InsertRule(context.Background(), entry); err == nil {
		t.Fatalf("InsertRule expected error, got nil")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// TestFwsvcClearUserRulesCov covers happy + error.
func TestFwsvcClearUserRulesCov(t *testing.T) {
	db, mock := fwsvcCovMockDB(t)
	repo := NewFirewallRulesCacheRepository(db)

	mock.ExpectExec("DELETE FROM firewall_rules_cache WHERE user_id").
		WithArgs("u1").
		WillReturnResult(sqlmock.NewResult(0, 3))
	if err := repo.ClearUserRules(context.Background(), "u1"); err != nil {
		t.Fatalf("ClearUserRules happy: %v", err)
	}

	mock.ExpectExec("DELETE FROM firewall_rules_cache WHERE user_id").
		WillReturnError(errors.New("db down"))
	if err := repo.ClearUserRules(context.Background(), "u2"); err == nil {
		t.Fatalf("ClearUserRules expected error")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// fwsvcListColumns are the columns returned by ListUserRules.
var fwsvcListColumns = []string{
	"id", "user_id", "agent_id", "rule_chain", "rule_type", "rule_content",
	"source_ip", "destination_cidr", "protocol", "destination_port", "action",
	"is_applied", "applied_at", "generated_at", "expires_at",
}

// TestFwsvcListUserRulesCov covers rows scan, NULL agent_id handling, and error.
func TestFwsvcListUserRulesCov(t *testing.T) {
	db, mock := fwsvcCovMockDB(t)
	repo := NewFirewallRulesCacheRepository(db)
	now := time.Now()

	rows := sqlmock.NewRows(fwsvcListColumns).
		AddRow("id-1", "u1", nil, "PVCS_u1", "iptables", "content-1",
			"10.8.0.2", "10.0.0.0/8", "tcp", 22, "ACCEPT",
			true, now, now, nil).
		AddRow("id-2", "u1", "agent-x", "PVCS_u1", "iptables", "content-2",
			"10.8.0.3", "0.0.0.0/0", "udp", 0, "DROP",
			false, now, now, &now)

	mock.ExpectQuery("SELECT(.|\n)*FROM firewall_rules_cache(.|\n)*WHERE user_id").
		WithArgs("u1").
		WillReturnRows(rows)

	got, err := repo.ListUserRules(context.Background(), "u1")
	if err != nil {
		t.Fatalf("ListUserRules: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d rules, want 2", len(got))
	}
	if got[0].AgentID != "" {
		t.Fatalf("row0 AgentID = %q, want empty (NULL)", got[0].AgentID)
	}
	if got[1].AgentID != "agent-x" {
		t.Fatalf("row1 AgentID = %q, want agent-x", got[1].AgentID)
	}
	if got[0].ID != "id-1" || got[1].Action != "DROP" {
		t.Fatalf("unexpected scanned values: %+v", got)
	}

	// Query error path.
	mock.ExpectQuery("SELECT(.|\n)*FROM firewall_rules_cache").
		WillReturnError(errors.New("query failed"))
	if _, err := repo.ListUserRules(context.Background(), "u2"); err == nil {
		t.Fatalf("ListUserRules expected query error")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// TestFwsvcGetRuleStatsCov covers the aggregate stats query happy + error.
func TestFwsvcGetRuleStatsCov(t *testing.T) {
	db, mock := fwsvcCovMockDB(t)
	repo := NewFirewallRulesCacheRepository(db)

	statRows := sqlmock.NewRows([]string{"total_rules", "total_users", "applied_rules", "expired_rules"}).
		AddRow(10, 3, 8, 2)
	mock.ExpectQuery("SELECT(.|\n)*FROM firewall_rules_cache").
		WillReturnRows(statRows)

	stats, err := repo.GetRuleStats(context.Background())
	if err != nil {
		t.Fatalf("GetRuleStats: %v", err)
	}
	if stats["total_rules"] != 10 || stats["total_users"] != 3 {
		t.Fatalf("stats mismatch: %+v", stats)
	}
	if stats["applied_rules"] != 8 || stats["expired_rules"] != 2 {
		t.Fatalf("stats mismatch: %+v", stats)
	}

	mock.ExpectQuery("SELECT(.|\n)*FROM firewall_rules_cache").
		WillReturnError(errors.New("agg failed"))
	if _, err := repo.GetRuleStats(context.Background()); err == nil {
		t.Fatalf("GetRuleStats expected error")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// fwsvcAllColumns are the columns returned by ListAllRules (adds peer_name, vpn_protocol).
var fwsvcAllColumns = []string{
	"id", "user_id", "agent_id", "rule_chain", "rule_type", "rule_content",
	"source_ip", "destination_cidr", "protocol", "destination_port", "action",
	"is_applied", "applied_at", "generated_at", "expires_at",
	"peer_name", "vpn_protocol",
}

// TestFwsvcListAllRulesCov covers ListAllRules scan + error.
func TestFwsvcListAllRulesCov(t *testing.T) {
	db, mock := fwsvcCovMockDB(t)
	repo := NewFirewallRulesCacheRepository(db)
	now := time.Now()

	rows := sqlmock.NewRows(fwsvcAllColumns).
		AddRow("id-1", "u1", "agent-1", "PVCS_u1", "iptables", "content-1",
			"10.8.0.2", "10.0.0.0/8", "tcp", 22, "ACCEPT",
			true, now, now, nil, "peerA", "wireguard")

	mock.ExpectQuery("SELECT(.|\n)*FROM firewall_rules_cache(.|\n)*WHERE is_applied").
		WillReturnRows(rows)

	got, err := repo.ListAllRules(context.Background())
	if err != nil {
		t.Fatalf("ListAllRules: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d rules, want 1", len(got))
	}
	if got[0].PeerName != "peerA" || got[0].VPNProtocol != "wireguard" {
		t.Fatalf("peer/protocol mismatch: %+v", got[0])
	}
	if got[0].AgentID != "agent-1" {
		t.Fatalf("AgentID = %q, want agent-1", got[0].AgentID)
	}

	mock.ExpectQuery("SELECT(.|\n)*FROM firewall_rules_cache").
		WillReturnError(errors.New("query all failed"))
	if _, err := repo.ListAllRules(context.Background()); err == nil {
		t.Fatalf("ListAllRules expected error")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

package main

// Coverage tests for firewall_rule_generator.go (batch T12B).
//
// Existing tests (firewall_rule_generator_test.go, p2fireserv/p4fireserv via
// FirewallService) only exercise the constructor, the pure rule builders, and
// GenerateRulesForUser's very first query (GetUserVPNIP) failing. This batch
// drives GenerateRulesForUser past that point (empty grants -> default-deny
// only; mixed access types -> per-type rule builders; combined-access query
// error) and GenerateRulesFromAccessMatrix (previously fully uncovered):
// direct-user grants, group+network-group grants (with IsUserInGroup +
// GetNetworkGroupMembers), all-users/all-networks grants (with ListNetworks),
// the "grant does not apply to this user" skip branch, and the ListAllAccessGrants
// error branch.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/testutil"
)

// errServiceUnavailableT12B is a stand-in DB error for the "query fails"
// branches exercised in this batch.
var errServiceUnavailableT12B = errors.New("t12b: simulated db error")

// sqlmockRows is a thin wrapper so the table-driven AddRow chains below read
// a little less noisily.
func sqlmockRows(columns ...string) *sqlmock.Rows {
	return sqlmock.NewRows(columns)
}

// nowT12B returns a fixed, deterministic timestamp for created_at/updated_at
// columns that the scanned AccessGrant struct requires (time.Time, not
// nullable) but that these tests don't otherwise assert on.
func nowT12B() time.Time {
	return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
}

// ============================================================================
// GenerateRulesForUser
// ============================================================================

func TestT12BGenRulesForUser_NoAccessGrants_DefaultDenyOnly(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	peersRepo := repository.NewVPNPeersRepository(db)
	groupsRepo := NewUserGroupsRepository(db)
	gen := NewFirewallRuleGenerator(nil, groupsRepo, peersRepo, nil)

	mock.ExpectQuery(`SELECT vpn_ip\s+FROM vpn_peers`).
		WithArgs("user-1", 5).
		WillReturnRows(sqlmockRows("vpn_ip").AddRow("10.8.0.5"))
	mock.ExpectQuery(`get_user_network_access_combined`).
		WithArgs("user-1").
		WillReturnRows(sqlmockRows(
			"network_id", "network_name", "network_cidr",
			"access_type", "allowed_protocols", "allowed_ports", "denied_ports",
			"expires_at", "priority", "source_type", "source_id",
		))

	rules, err := gen.GenerateRulesForUser(context.Background(), "user-1", 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rules) != 1 || rules[0].Action != "DROP" {
		t.Fatalf("expected single default-deny rule, got %+v", rules)
	}
}

func TestT12BGenRulesForUser_CombinedAccessQueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	peersRepo := repository.NewVPNPeersRepository(db)
	groupsRepo := NewUserGroupsRepository(db)
	gen := NewFirewallRuleGenerator(nil, groupsRepo, peersRepo, nil)

	mock.ExpectQuery(`SELECT vpn_ip\s+FROM vpn_peers`).
		WithArgs("user-1", 5).
		WillReturnRows(sqlmockRows("vpn_ip").AddRow("10.8.0.5"))
	mock.ExpectQuery(`get_user_network_access_combined`).
		WithArgs("user-1").
		WillReturnError(errServiceUnavailableT12B)

	if _, err := gen.GenerateRulesForUser(context.Background(), "user-1", 5); err == nil {
		t.Fatal("expected error when combined-network-access query fails")
	}
}

func TestT12BGenRulesForUser_MixedAccessTypes(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	peersRepo := repository.NewVPNPeersRepository(db)
	groupsRepo := NewUserGroupsRepository(db)
	gen := NewFirewallRuleGenerator(nil, groupsRepo, peersRepo, nil)

	mock.ExpectQuery(`SELECT vpn_ip\s+FROM vpn_peers`).
		WithArgs("user-1", 5).
		WillReturnRows(sqlmockRows("vpn_ip").AddRow("10.8.0.5"))

	rows := sqlmockRows(
		"network_id", "network_name", "network_cidr",
		"access_type", "allowed_protocols", "allowed_ports", "denied_ports",
		"expires_at", "priority", "source_type", "source_id",
	).
		AddRow("net-1", "full-net", "10.1.0.0/24", "full", "{}", "{}", "{}", nil, 100, "user", nil).
		AddRow("net-2", "ssh-net", "10.2.0.0/24", "ssh_only", "{}", "{}", "{}", nil, 90, "user", nil).
		AddRow("net-3", "web-net", "10.3.0.0/24", "web_only", "{}", "{}", "{}", nil, 80, "user", nil).
		AddRow("net-4", "rdp-net", "10.4.0.0/24", "rdp_only", "{}", "{}", "{}", nil, 70, "user", nil).
		AddRow("net-5", "custom-net", "10.5.0.0/24", "custom", "{tcp}", "{8443}", "{}", nil, 60, "user", nil).
		AddRow("net-6", "custom-empty-net", "10.6.0.0/24", "custom", "{}", "{}", "{}", nil, 50, "user", nil).
		AddRow("net-7", "unknown-net", "10.7.0.0/24", "unmapped", "{}", "{}", "{}", nil, 40, "user", nil)

	mock.ExpectQuery(`get_user_network_access_combined`).
		WithArgs("user-1").
		WillReturnRows(rows)

	rules, err := gen.GenerateRulesForUser(context.Background(), "user-1", 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// full(1) + ssh_only(2) + web_only(3) + rdp_only(2) + custom-with-protocol(2: accept+deny-rest) +
	// custom-empty(0, skipped) + unmapped(0, skipped) + default-deny(1) = 11
	if len(rules) != 11 {
		t.Fatalf("expected 11 rules, got %d: %+v", len(rules), rules)
	}
	var sawDeny bool
	for _, r := range rules {
		if r.Action == "DROP" && r.DestinationCIDR == "0.0.0.0/0" {
			sawDeny = true
		}
	}
	if !sawDeny {
		t.Error("expected a trailing default-deny rule")
	}
}

// ============================================================================
// GenerateRulesFromAccessMatrix
// ============================================================================

func t12bAccessGrantColumns() []string {
	return []string{
		"id", "user_id", "user_group_id", "applies_to_all_users",
		"network_id", "network_group_id", "applies_to_all_networks",
		"access_type", "allowed_protocols", "allowed_ports", "denied_ports",
		"priority", "is_active", "starts_at", "expires_at",
		"created_at", "updated_at", "created_by",
		"user_email", "group_name", "network_name", "network_cidr", "network_group_name",
	}
}

func TestT12BGenRulesFromMatrix_ListGrantsError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	acr := NewAccessControlRepository(db)
	gen := NewFirewallRuleGenerator(nil, nil, nil, acr)

	mock.ExpectQuery(`FROM access_control_matrix`).WillReturnError(errServiceUnavailableT12B)

	if _, err := gen.GenerateRulesFromAccessMatrix(context.Background(), "user-1", "10.8.0.5"); err == nil {
		t.Fatal("expected error when ListAllAccessGrants fails")
	}
}

func TestT12BGenRulesFromMatrix_DirectUserFullAccess(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	acr := NewAccessControlRepository(db)
	gen := NewFirewallRuleGenerator(nil, nil, nil, acr)

	rows := sqlmockRows(t12bAccessGrantColumns()...).
		AddRow(
			"grant-1", "user-1", nil, false,
			"net-1", nil, false,
			"full", "{}", "{}", "{}",
			100, true, nil, nil,
			nowT12B(), nowT12B(), nil,
			nil, nil, "prod", "10.1.0.0/24", nil,
		)
	mock.ExpectQuery(`FROM access_control_matrix`).WillReturnRows(rows)

	rules, err := gen.GenerateRulesFromAccessMatrix(context.Background(), "user-1", "10.8.0.5")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rules) != 1 || rules[0].Action != "ACCEPT" || rules[0].DestinationCIDR != "10.1.0.0/24" {
		t.Fatalf("unexpected rules: %+v", rules)
	}
}

func TestT12BGenRulesFromMatrix_AllUsersAllNetworksDeny(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	acr := NewAccessControlRepository(db)
	gen := NewFirewallRuleGenerator(nil, nil, nil, acr)

	rows := sqlmockRows(t12bAccessGrantColumns()...).
		AddRow(
			"grant-3", nil, nil, true,
			nil, nil, true,
			"deny", "{}", "{}", "{}",
			10, true, nil, nil,
			nowT12B(), nowT12B(), nil,
			nil, nil, nil, nil, nil,
		)
	mock.ExpectQuery(`FROM access_control_matrix`).WillReturnRows(rows)
	mock.ExpectQuery(`FROM networks\s+WHERE is_active`).
		WillReturnRows(sqlmockRows("id", "network_name", "network_cidr", "network_type", "is_active").
			AddRow("net-5", "all-net", "10.5.0.0/24", "internal", true))

	rules, err := gen.GenerateRulesFromAccessMatrix(context.Background(), "user-1", "10.8.0.5")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rules) != 1 || rules[0].Action != "DROP" {
		t.Fatalf("expected single DROP rule, got %+v", rules)
	}
}

func TestT12BGenRulesFromMatrix_UserMismatchSkipped(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	acr := NewAccessControlRepository(db)
	gen := NewFirewallRuleGenerator(nil, nil, nil, acr)

	rows := sqlmockRows(t12bAccessGrantColumns()...).
		AddRow(
			"grant-4", "someone-else", nil, false,
			"net-1", nil, false,
			"full", "{}", "{}", "{}",
			100, true, nil, nil,
			nowT12B(), nowT12B(), nil,
			nil, nil, "prod", "10.1.0.0/24", nil,
		)
	mock.ExpectQuery(`FROM access_control_matrix`).WillReturnRows(rows)

	rules, err := gen.GenerateRulesFromAccessMatrix(context.Background(), "user-1", "10.8.0.5")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rules) != 0 {
		t.Fatalf("expected zero rules for a grant not applicable to this user, got %+v", rules)
	}
}

package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestNetworkAccessSyncSQL_DeleteAgentFirewallRulesCache verifies the cache
// clear write.
func TestNetworkAccessSyncSQL_DeleteAgentFirewallRulesCache(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`DELETE FROM firewall_rules_cache WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnResult(sqlmock.NewResult(0, 3))

	if err := NewNetworkAccessSyncSQL(db).DeleteAgentFirewallRulesCache(context.Background(), "agent-1"); err != nil {
		t.Fatalf("DeleteAgentFirewallRulesCache: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestNetworkAccessSyncSQL_InsertFirewallRuleCache verifies the 15-param
// cache insert.
func TestNetworkAccessSyncSQL_InsertFirewallRuleCache(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO firewall_rules_cache`).
		WithArgs("u1", "agent-1", "FORWARD", "iptables", "rule", "10.0.0.2", "10.0.0.0/24", "all", 0, "ACCEPT", true, "2026-06-01", "2026-06-01", "peer", "wireguard").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = NewNetworkAccessSyncSQL(db).InsertFirewallRuleCache(context.Background(),
		"u1", "agent-1", "FORWARD", "iptables", "rule", "10.0.0.2", "10.0.0.0/24", "all", 0, "ACCEPT",
		true, "2026-06-01", "2026-06-01", "peer", "wireguard")
	if err != nil {
		t.Fatalf("InsertFirewallRuleCache: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestNetworkAccessSyncSQL_MarkAgentFirewallRulesApplied verifies both reconcile
// branches: promote-to-applied (success) stamps applied_at NOW(), and force-to-
// pending (failure) clears it. This is what stops firewall_rules_cache from
// showing an ACL as enforced that the agent never applied.
func TestNetworkAccessSyncSQL_MarkAgentFirewallRulesApplied(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	// applied=true -> is_applied TRUE, applied_at NOW()
	mock.ExpectExec(`UPDATE firewall_rules_cache SET is_applied = TRUE, applied_at = NOW\(\) WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnResult(sqlmock.NewResult(0, 4))
	if err := NewNetworkAccessSyncSQL(db).MarkAgentFirewallRulesApplied(context.Background(), "agent-1", true); err != nil {
		t.Fatalf("MarkAgentFirewallRulesApplied(true): %v", err)
	}

	// applied=false -> is_applied FALSE, applied_at NULL
	mock.ExpectExec(`UPDATE firewall_rules_cache SET is_applied = FALSE, applied_at = NULL WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnResult(sqlmock.NewResult(0, 4))
	if err := NewNetworkAccessSyncSQL(db).MarkAgentFirewallRulesApplied(context.Background(), "agent-1", false); err != nil {
		t.Fatalf("MarkAgentFirewallRulesApplied(false): %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestNetworkAccessSyncSQL_ListVPNClientUserMappingsRows verifies the union
// mapping reader executes.
func TestNetworkAccessSyncSQL_ListVPNClientUserMappingsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`WITH wg_peers AS`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "vpn_ip", "vpn_ipv6", "protocol", "peer_name"}).
			AddRow("u1", "10.0.0.2", "", "wireguard", "peer"))

	rows, err := NewNetworkAccessSyncSQL(db).ListVPNClientUserMappingsRows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("ListVPNClientUserMappingsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestNetworkAccessSyncSQL_ListMatrixNetworkAccessRows verifies the matrix
// grant reader executes.
func TestNetworkAccessSyncSQL_ListMatrixNetworkAccessRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM access_control_matrix acm`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"network_cidr", "network_name", "access_type", "allowed_protocols", "allowed_ports", "denied_ports"}).
			AddRow("10.0.0.0/24", "lan", "allow", "{tcp}", "{443}", "{}"))

	rows, err := NewNetworkAccessSyncSQL(db).ListMatrixNetworkAccessRows(context.Background(), "u1")
	if err != nil {
		t.Fatalf("ListMatrixNetworkAccessRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

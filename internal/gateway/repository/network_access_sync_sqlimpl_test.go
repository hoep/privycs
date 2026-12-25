package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// The rows of an agent are replaced completely or not at all.
func TestNetworkAccessSyncSQL_ReplaceAgentFirewallRulesCache(t *testing.T) {
	rows := []FirewallRuleCacheRow{
		{UserID: "u1", Content: "rule 1", SourceIP: "10.0.0.2", DestinationCIDR: "10.1.0.0/24", Action: "ACCEPT", PeerName: "peer", VPNProtocol: "wireguard"},
		{UserID: "u2", Content: "rule 2", SourceIP: "10.0.0.3", DestinationCIDR: "10.2.0.0/24", Action: "DROP", VPNProtocol: "ipsec"},
	}
	for name, insertErr := range map[string]error{"stored": nil, "rolled back": errors.New("disk full")} {
		t.Run(name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("sqlmock.New: %v", err)
			}
			defer func() { _ = db.Close() }()

			mock.ExpectBegin()
			mock.ExpectExec(`DELETE FROM firewall_rules_cache WHERE agent_id = \$1`).
				WithArgs("agent-1").WillReturnResult(sqlmock.NewResult(0, 3))
			insert := mock.ExpectExec(`INSERT INTO firewall_rules_cache`).
				WithArgs("agent-1", `{"u1","u2"}`, `{"rule 1","rule 2"}`, `{"10.0.0.2","10.0.0.3"}`,
					`{"10.1.0.0/24","10.2.0.0/24"}`, `{"ACCEPT","DROP"}`, `{"peer",""}`, `{"wireguard","ipsec"}`)
			if insertErr == nil {
				insert.WillReturnResult(sqlmock.NewResult(0, 2))
				mock.ExpectCommit()
			} else {
				insert.WillReturnError(insertErr)
				mock.ExpectRollback()
			}

			err = NewNetworkAccessSyncSQL(db).ReplaceAgentFirewallRulesCache(context.Background(), "agent-1", rows)
			if !errors.Is(err, insertErr) {
				t.Errorf("err = %v, want %v", err, insertErr)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("expectations: %v", err)
			}
		})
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

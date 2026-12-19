package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestAgentSQL_CountActiveAgentConfigs verifies the active-agent count query
// used by the dashboard server-count broadcast.
func TestAgentSQL_CountActiveAgentConfigs(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM agent_configurations WHERE status = 'active'`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(4))

	got, err := NewAgentSQL(db).CountActiveAgentConfigs(context.Background())
	if err != nil {
		t.Fatalf("CountActiveAgentConfigs: %v", err)
	}
	if got != 4 {
		t.Errorf("got %d, want 4", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAgentSQL_GetAgentDNSAndCapabilityRow verifies the DNS+capability summary
// read binds the agent id.
func TestAgentSQL_GetAgentDNSAndCapabilityRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT dns_ipv4_primary.+awg_capable, is_container, dns_routing_capable, coredns_installed,\s+COALESCE\(coredns_version, ''\)\s+FROM agent_configurations\s+WHERE agent_id = \$1`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"dns_ipv4_primary", "dns_ipv4_secondary", "dns_ipv6_primary", "dns_ipv6_secondary", "awg_capable", "is_container", "dns_routing_capable", "coredns_installed", "coredns_version"}).
			AddRow("10.0.0.1", nil, nil, nil, true, false, true, false, "1.14.7"))

	var p, s, p6, s6 sql.NullString
	var awg, cont, dnsCap, coreDNS sql.NullBool
	var coreDNSVer string
	if err := NewAgentSQL(db).GetAgentDNSAndCapabilityRow(context.Background(), "agentA").Scan(&p, &s, &p6, &s6, &awg, &cont, &dnsCap, &coreDNS, &coreDNSVer); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if p.String != "10.0.0.1" || !awg.Bool || coreDNSVer != "1.14.7" {
		t.Errorf("unexpected: p=%q awg=%v", p.String, awg.Bool)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestAgentSQL_UpdateAgentLastSeenAndVersion(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)UPDATE agent_configurations\s+SET last_seen = NOW\(\), agent_version = \$2\s+WHERE agent_id = \$1`).
		WithArgs("agentA", "0.9.1.4").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewAgentSQL(db).UpdateAgentLastSeenAndVersion(context.Background(), "agentA", "0.9.1.4"); err != nil {
		t.Fatalf("err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

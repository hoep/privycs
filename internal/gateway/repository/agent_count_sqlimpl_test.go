package repository

import (
	"context"
	"reflect"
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

// One query answers for all agents.
func TestAgentSQL_ListAgentCapabilities(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT agent_id.+FROM agent_configurations\s+WHERE agent_id = ANY\(\$1\)`).
		WithArgs(`{"agentA","agentB","agentC"}`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "dns1", "dns2", "awg", "container", "dns", "coredns", "version"}).
			AddRow("agentA", "10.0.0.1", "10.0.0.2", true, false, true, true, "1.14.7").
			AddRow("agentB", "", "", false, true, false, false, ""))

	got, err := NewAgentSQL(db).ListAgentCapabilities(context.Background(), []string{"agentA", "agentB", "agentC"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]AgentCapabilities{
		"agentA": {DNSIPv4Primary: "10.0.0.1", DNSIPv4Secondary: "10.0.0.2", AWGCapable: true, DNSRoutingCapable: true, CoreDNSInstalled: true, CoreDNSVersion: "1.14.7"},
		"agentB": {IsContainer: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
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

package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestWebsocketAuthSQL_UpsertAgentCapabilities verifies the auth-time
// capability upsert.
func TestWebsocketAuthSQL_UpsertAgentCapabilities(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO agent_configurations .*awg_capable.*ON CONFLICT`).
		WithArgs("agent-1", true, false, "[]").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = NewWebsocketAuthSQL(db).UpsertAgentCapabilities(context.Background(), "agent-1", true, false, "[]")
	if err != nil {
		t.Fatalf("UpsertAgentCapabilities: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWebsocketAuthSQL_GetAgentDNSServersRow verifies the DNS-servers read.
func TestWebsocketAuthSQL_GetAgentDNSServersRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT dns_ipv4_primary, dns_ipv4_secondary\s+FROM agent_configurations`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"p", "s"}).AddRow("10.0.0.8", "10.0.0.9"))

	var p, s string
	if err := NewWebsocketAuthSQL(db).GetAgentDNSServersRow(context.Background(), "agent-1").Scan(&p, &s); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if p != "10.0.0.8" {
		t.Errorf("got %q", p)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWebsocketAuthSQL_ListAgentOverlayProviderPeersRows verifies the overlay
// provider-peer reader (encrypted key columns opaque).
func TestWebsocketAuthSQL_ListAgentOverlayProviderPeersRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_peers p\s+INNER JOIN wireguard_interfaces i.*interface_role = 'overlay_providers'`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name"}).AddRow(1, "exit"))

	rows, err := NewWebsocketAuthSQL(db).ListAgentOverlayProviderPeersRows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("ListAgentOverlayProviderPeersRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

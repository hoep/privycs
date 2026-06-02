package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestPeerDisconnectSQL_GetPeerByInterfaceAndKeyRow verifies the peer lookup
// binds (interface, agent, key).
func TestPeerDisconnectSQL_GetPeerByInterfaceAndKeyRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_peers p\s+JOIN wireguard_interfaces i.*WHERE i.interface_name = \$1 AND i.agent_id = \$2 AND p.public_key = \$3`).
		WithArgs("wg0", "agent-1", "PUB").
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name"}).AddRow(7, "alice"))

	var id int
	var name string
	err = NewPeerDisconnectSQL(db).GetPeerByInterfaceAndKeyRow(context.Background(), "wg0", "agent-1", "PUB").Scan(&id, &name)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 7 || name != "alice" {
		t.Errorf("got id=%d name=%s", id, name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPeerDisconnectSQL_ClearPeerLatency verifies the latency NULL-out.
func TestPeerDisconnectSQL_ClearPeerLatency(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE wireguard_peers\s+SET latency_ms = NULL`).
		WithArgs(7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewPeerDisconnectSQL(db).ClearPeerLatency(context.Background(), 7); err != nil {
		t.Fatalf("ClearPeerLatency: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPeerDisconnectSQL_InsertRoutingEvent verifies the 5-param routing-event
// audit insert.
func TestPeerDisconnectSQL_InsertRoutingEvent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO routing_events`).
		WithArgs("agent-1", 7, "peer_disconnected", "1.2.3.4", true).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = NewPeerDisconnectSQL(db).InsertRoutingEvent(context.Background(),
		"agent-1", 7, "peer_disconnected", "1.2.3.4", true)
	if err != nil {
		t.Fatalf("InsertRoutingEvent: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

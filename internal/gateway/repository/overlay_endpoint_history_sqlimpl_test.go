package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestOverlayEndpointHistorySQL_GetWireGuardExitDetailsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM wireguard_peers p.+WHERE p.peer_name = \$1`).
		WithArgs("NL-PR-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "endpoint", "country", "agent_id"}).
			AddRow(7, "1.2.3.4:51820", "NL", "agentA"))

	var id int
	var endpoint, country, agentID string
	if err := NewOverlayEndpointHistorySQL(db).GetWireGuardExitDetailsRow(context.Background(), "NL-PR-1").Scan(&id, &endpoint, &country, &agentID); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 7 || country != "NL" {
		t.Errorf("unexpected: id=%d country=%q", id, country)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayEndpointHistorySQL_GetOpenVPNExitDetailsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM openvpn_overlay_exits e.+JOIN openvpn_overlay_providers p.+WHERE e.exit_name = \$1`).
		WithArgs("exitA").
		WillReturnRows(sqlmock.NewRows([]string{"id", "endpoint", "country", "agent_id"}).
			AddRow(3, "5.6.7.8", "DE", "agentB"))

	var id int
	var endpoint, country, agentID string
	if err := NewOverlayEndpointHistorySQL(db).GetOpenVPNExitDetailsRow(context.Background(), "exitA").Scan(&id, &endpoint, &country, &agentID); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 3 || country != "DE" {
		t.Errorf("unexpected: id=%d country=%q", id, country)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayEndpointHistorySQL_InsertHealthChangeEvent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)INSERT INTO overlay_endpoint_history`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	vals := make([]interface{}, 10)
	for i := range vals {
		vals[i] = i
	}
	if err := NewOverlayEndpointHistorySQL(db).InsertHealthChangeEvent(context.Background(), vals...); err != nil {
		t.Fatalf("InsertHealthChangeEvent: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

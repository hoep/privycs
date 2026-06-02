package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestOverlayRoutingSQL_GetProviderOverlayInterfaceIDRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM openvpn_interfaces oi.+JOIN openvpn_overlay_providers p.+interface_role = 'overlay_providers'`).
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(5))

	var id int
	if err := NewOverlayRoutingSQL(db).GetProviderOverlayInterfaceIDRow(context.Background(), 9).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 5 {
		t.Errorf("id = %d, want 5", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_DeleteOpenVPNExitInterfaceAssignments(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)DELETE FROM overlay_provider_interface_exits\s+WHERE exit_id = \$1 AND exit_vpn_type = 'openvpn'`).
		WithArgs("12").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOverlayRoutingSQL(db).DeleteOpenVPNExitInterfaceAssignments(context.Background(), "12"); err != nil {
		t.Fatalf("err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_ClearPeerRoutingRulesForOpenVPNExit(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)UPDATE peer_routing_rules\s+SET openvpn_exit_id = NULL, exit_protocol = NULL, updated_at = NOW\(\)\s+WHERE openvpn_exit_id = \$1`).
		WithArgs(12).
		WillReturnResult(sqlmock.NewResult(0, 2))

	if err := NewOverlayRoutingSQL(db).ClearPeerRoutingRulesForOpenVPNExit(context.Background(), 12); err != nil {
		t.Fatalf("err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_TouchOpenVPNExitInterfaceAssignments(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)UPDATE overlay_provider_interface_exits\s+SET updated_at = NOW\(\)\s+WHERE exit_id = \$1 AND exit_vpn_type = 'openvpn'`).
		WithArgs("12").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOverlayRoutingSQL(db).TouchOpenVPNExitInterfaceAssignments(context.Background(), "12"); err != nil {
		t.Fatalf("err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_GetOpenVPNInterfaceNameByNameRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT interface_name FROM openvpn_interfaces WHERE interface_name = \$1 LIMIT 1`).
		WithArgs("ovpool0").
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("ovpool0"))

	var name string
	if err := NewOverlayRoutingSQL(db).GetOpenVPNInterfaceNameByNameRow(context.Background(), "ovpool0").Scan(&name); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if name != "ovpool0" {
		t.Errorf("name = %q", name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

package main

import (
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// A config sync sent before the agent processed a delete still lists the
// interface. It must not re-create the row the delete removed, but it must
// keep updating a row that exists (a server re-created under the same name).
func TestStoreOpenVPNInterfaceSkipsRowOfInterfaceBeingDeleted(t *testing.T) {
	g, mock := ctdGateway(t)
	g.commandTracker.addToCache(NewCommand(CommandTypeOpenVPNInterfaceDelete,
		CommandPayload{"interface_name": "ovpn-office"}, "agent-1", "u", "u"))

	mock.ExpectQuery(`SELECT EXISTS`).WithArgs("agent-1", "ovpn-office").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	if err := g.storeOpenVPNInterface("agent-1", &OpenVPNInterfaceSyncPayload{Name: "ovpn-office"}); err != nil {
		t.Fatalf("store: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unexpected queries: %v", err)
	}

	mock.ExpectQuery(`SELECT EXISTS`).WithArgs("agent-1", "ovpn-office").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectExec(`INSERT INTO openvpn_interfaces`).WillReturnResult(sqlmock.NewResult(1, 1))
	if err := g.storeOpenVPNInterface("agent-1", &OpenVPNInterfaceSyncPayload{Name: "ovpn-office"}); err != nil {
		t.Fatalf("store: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("an existing row must still be updated: %v", err)
	}
}

func TestStoreOpenVPNInterfaceWithoutDeleteUpserts(t *testing.T) {
	g, mock := ctdGateway(t)
	mock.ExpectExec(`INSERT INTO openvpn_interfaces`).WillReturnResult(sqlmock.NewResult(1, 1))
	if err := g.storeOpenVPNInterface("agent-1", &OpenVPNInterfaceSyncPayload{Name: "ovpn-office"}); err != nil {
		t.Fatalf("store: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected the upsert: %v", err)
	}
}

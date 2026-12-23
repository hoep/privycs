package main

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// Tests in this file cover interface_migration_rollback.go DB-backed
// functions using Strategy 1 (DB-error path): a sqlmock-backed *sql.DB with
// no expectations registered means the lookup of the target interface fails.
// The rollback then logs at Error and KEEPS the row rather than deleting an
// interface it could not identify or tear down. These cases exercise the code
// paths without panicking; the invariant itself is asserted by
// TestD1InteMigrRollUnconfirmedTeardownKeepsRow below.

func D1InteMigrRollNewService(t *testing.T) (*MigrationService, *Gateway) {
	t.Helper()
	dbm := newSQLMockDBManager(t)
	gw := &Gateway{
		dbManager:      dbm,
		connectionPool: dbm.connectionPool,
		agents:         map[string]*AgentConnection{},
	}
	return NewMigrationService(gw), gw
}

func TestD1InteMigrRollRollbackWireguard(t *testing.T) {
	ms, gw := D1InteMigrRollNewService(t)
	db := gw.connectionPool.GetDB()

	rb := rollbackInfo{TargetInterfaceID: 10}
	// The SELECT of agent_id/interface_name fails against the empty mock, so the
	// rollback cannot establish what to tear down: it logs at Error and returns
	// WITHOUT deleting the row. Void return, just verify no panic.
	ms.rollbackWireguard(context.Background(), db, rb)
}

// TestD1InteMigrRollUnconfirmedTeardownKeepsRow locks in the invariant these
// rollbacks exist for: when the target agent does not confirm the teardown (here
// it is simply not connected), the interface may still be LIVE on the box, so
// its row must be KEPT and flagged status='error' -- never deleted. A DELETE
// here would erase the only record of a running interface.
func TestD1InteMigrRollUnconfirmedTeardownKeepsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	gw := &Gateway{agents: map[string]*AgentConnection{}} // no agent connected
	ms := NewMigrationService(gw)

	mock.ExpectQuery("SELECT agent_id, interface_name, .* FROM wireguard_interfaces").
		WithArgs(10).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "interface_name", "role"}).AddRow("agent-1", "wg0", "server"))

	// The ONLY write allowed on this path. Neither the pool-assignment DELETE nor
	// the interface DELETE may run; sqlmock fails the test on any unexpected one.
	mock.ExpectExec("UPDATE wireguard_interfaces SET status = 'error'").
		WithArgs(10).
		WillReturnResult(sqlmock.NewResult(0, 1))

	ms.rollbackWireguard(context.Background(), db, rollbackInfo{TargetInterfaceID: 10})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unconfirmed teardown did not keep and flag the interface row: %v", err)
	}
}

func TestD1InteMigrRollRollbackWireguardNoop(t *testing.T) {
	ms, gw := D1InteMigrRollNewService(t)
	db := gw.connectionPool.GetDB()

	rb := rollbackInfo{TargetInterfaceID: 0}
	ms.rollbackWireguard(context.Background(), db, rb)
}

func TestD1InteMigrRollRollbackOpenVPN(t *testing.T) {
	ms, gw := D1InteMigrRollNewService(t)
	db := gw.connectionPool.GetDB()

	rb := rollbackInfo{TargetInterfaceID: 11}
	ms.rollbackOpenVPN(context.Background(), db, rb)
}

func TestD1InteMigrRollRollbackIPSec(t *testing.T) {
	ms, gw := D1InteMigrRollNewService(t)
	db := gw.connectionPool.GetDB()

	rb := rollbackInfo{TargetInterfaceID: 12}
	ms.rollbackIPSec(context.Background(), db, rb)
}

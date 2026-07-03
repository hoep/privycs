package main

import (
	"context"
	"testing"
)

// Tests in this file cover interface_migration_rollback.go DB-backed
// functions using Strategy 1 (DB-error path): a sqlmock-backed *sql.DB with
// no expectations registered means the first query/exec fails silently
// (errors are intentionally ignored by these rollback helpers), exercising
// the code paths without panicking.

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
	// SELECT agent_id/interface_name fails -> targetAgentID/ifaceName stay
	// empty -> SendCommandAndWait skipped; DELETE + DeleteInterface both fail
	// silently. Void return, just verify no panic.
	ms.rollbackWireguard(context.Background(), db, rb)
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

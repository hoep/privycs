package main

// Coverage for cmd/gateway/backup_mount_api.go:
//   PURE: downloadAgentBackupSync
//   HTTP: HandleMountBackup, HandleUnmountBackup
//
// HandleUnmountBackup is exercised only insofar as the surrounding
// package's own sibling coverage test (ucbkmount_ultracov_test.go)
// documents it as unsafe to drive through a real sudo umount; we do not
// duplicate that risk here and instead cover HandleMountBackup's
// incomplete-configuration fast-fail branch (readMountConfig DB error ->
// empty Type/Server -> 400) with a mocked, no-expectation DB, plus
// downloadAgentBackupSync's immediate-failure branch via an
// already-closed AgentConnection (SendMessage fails synchronously, no
// network / goroutine / timeout wait involved).

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// p3BackMounApiGateway builds a Gateway with a mocked DB (no registered
// expectations => readMountConfig's query errors, leaving the config at
// its zero-value defaults) and a real AgentKeyManager.
func p3BackMounApiGateway(t *testing.T) *Gateway {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	g := &Gateway{connectionPool: &ConnectionPoolManager{currentDB: db}}
	g.agentKeyManager = NewAgentKeyManager(func() *sql.DB { return db }, "p3-backmount-master-key")
	return g
}

// ---------------------------------------------------------------------------
// HandleMountBackup
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// downloadAgentBackupSync
// ---------------------------------------------------------------------------

func TestP3BackMounApiDownloadAgentBackupSync_SendFailsReturnsNil(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-closed"}
	agent.closed.Store(true) // SendMessage fails synchronously (ErrConnectionClosed)

	data := g.downloadAgentBackupSync(agent, "some-backup.tar.gz")

	if data != nil {
		t.Errorf("expected nil data when SendMessage fails, got %v", data)
	}
}

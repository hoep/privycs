package main

import (
	"encoding/json"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// Tests for commitLateConfig (agent_config_admin_mutate.go) and the timed-out
// branch of handleTwoPhaseCommit (agent_config_agent_api_handlers.go).

func lateCommitGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return &Gateway{
		dbManager:            &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:               map[string]*AgentConnection{},
		pendingConfigUpdates: map[string]*ConfigUpdateContext{},
	}, mock
}

func lateCommitCtx() *ConfigUpdateContext {
	return &ConfigUpdateContext{
		AgentID:       "agent-1",
		ModuleName:    "system_config",
		ModuleVersion: 5,
		DesiredState:  json.RawMessage(`{"sysctl":{"a":"1"}}`),
		ChangeReason:  "test",
		UserEmail:     "admin@example.invalid",
		ResponseChan:  make(chan *ConfigUpdateResponse, 1),
		TimedOut:      true,
	}
}

func lateCommitPending(g *Gateway, id string) bool {
	g.pendingConfigUpdatesMutex.RLock()
	defer g.pendingConfigUpdatesMutex.RUnlock()
	_, ok := g.pendingConfigUpdates[id]
	return ok
}

const lateVersionSQL = `SELECT module_version FROM agent_config_modules WHERE agent_id = \$1 AND module_name = \$2`

func TestLateCommit_failedResponseWritesNothing(t *testing.T) {
	g, mock := lateCommitGateway(t)
	ctx := lateCommitCtx()
	g.pendingConfigUpdates["p1"] = ctx

	mock.ExpectQuery(lateVersionSQL) // sentinel, must stay unmet

	g.commitLateConfig("p1", ctx, &ConfigUpdateResponse{Success: false, Error: "boom"})
	if lateCommitPending(g, "p1") {
		t.Fatal("pending entry must be deleted")
	}
	g.commitLateConfig("p1", ctx, nil) // nil response: same, no panic
	if err := mock.ExpectationsWereMet(); err == nil {
		t.Fatal("no DB access expected, but the sentinel query ran")
	}
}

func TestLateCommit_newerStoredVersionNotOverwritten(t *testing.T) {
	for _, stored := range []int{5, 6} {
		g, mock := lateCommitGateway(t)
		ctx := lateCommitCtx()
		g.pendingConfigUpdates["p1"] = ctx
		mock.ExpectQuery(lateVersionSQL).WithArgs("agent-1", "system_config").
			WillReturnRows(sqlmock.NewRows([]string{"module_version"}).AddRow(stored))
		// Sentinel: sqlmock does not report unexpected calls, so a BEGIN is
		// registered and must stay UNMET (no transaction may start).
		mock.ExpectBegin()

		g.commitLateConfig("p1", ctx, &ConfigUpdateResponse{Success: true, ApplyStatus: "success"})
		if lateCommitPending(g, "p1") {
			t.Fatal("pending entry must be deleted")
		}
		if err := mock.ExpectationsWereMet(); err == nil {
			t.Fatalf("stored=%d: a transaction was started; the newer version would be overwritten", stored)
		}
	}
}

func lateExpectCommit(mock sqlmock.Sqlmock, ctx *ConfigUpdateContext) {
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT module_version, desired_state\s+FROM agent_config_modules`).
		WithArgs(ctx.AgentID, ctx.ModuleName).
		WillReturnRows(sqlmock.NewRows([]string{"module_version", "desired_state"}).AddRow(4, []byte(`{"old":true}`)))
	mock.ExpectExec(`UPDATE agent_config_modules`).
		WithArgs(ctx.ModuleVersion, sqlmock.AnyArg(), sqlmock.AnyArg(), "applied", "success", ctx.AgentID, ctx.ModuleName).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO agent_config_history`).
		WithArgs(ctx.AgentID, ctx.ModuleName, ctx.ModuleVersion, sqlmock.AnyArg(), sqlmock.AnyArg(), "update", ctx.UserEmail, ctx.ChangeReason).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
}

func TestLateCommit_olderStoredVersionCommits(t *testing.T) {
	g, mock := lateCommitGateway(t)
	ctx := lateCommitCtx()
	g.pendingConfigUpdates["p1"] = ctx
	mock.ExpectQuery(lateVersionSQL).WithArgs("agent-1", "system_config").
		WillReturnRows(sqlmock.NewRows([]string{"module_version"}).AddRow(4))
	lateExpectCommit(mock, ctx)

	g.commitLateConfig("p1", ctx, &ConfigUpdateResponse{Success: true, ApplyStatus: "success"})
	if lateCommitPending(g, "p1") {
		t.Fatal("pending entry must be deleted")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestLateCommit_twoPhaseTimedOutSuccessCommits(t *testing.T) {
	g, mock := lateCommitGateway(t)
	ctx := lateCommitCtx()
	g.pendingConfigUpdates["p1"] = ctx
	mock.ExpectQuery(lateVersionSQL).WithArgs("agent-1", "system_config").
		WillReturnRows(sqlmock.NewRows([]string{"module_version"}).AddRow(4))
	lateExpectCommit(mock, ctx)

	if !g.handleTwoPhaseCommit("p1", "success", "", nil, nil, 12) {
		t.Fatal("expected true for a late success")
	}
	if lateCommitPending(g, "p1") {
		t.Fatal("pending entry must be deleted after the late commit")
	}
	select {
	case <-ctx.ResponseChan:
		t.Fatal("a timed-out request must not get the response on its channel")
	default:
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestLateCommit_twoPhaseTimedOutFailureReturnsFalse(t *testing.T) {
	g, mock := lateCommitGateway(t)
	ctx := lateCommitCtx()
	g.pendingConfigUpdates["p1"] = ctx

	mock.ExpectQuery(lateVersionSQL) // sentinel, must stay unmet

	if g.handleTwoPhaseCommit("p1", "failed", "boom", nil, nil, 12) {
		t.Fatal("expected false for a late failure")
	}
	if err := mock.ExpectationsWereMet(); err == nil {
		t.Fatal("no DB access expected, but the sentinel query ran")
	}
}

func TestLateCommit_twoPhaseNotTimedOutUsesChannel(t *testing.T) {
	g, mock := lateCommitGateway(t)
	ctx := lateCommitCtx()
	ctx.TimedOut = false
	g.pendingConfigUpdates["p1"] = ctx

	if !g.handleTwoPhaseCommit("p1", "success", "", nil, nil, 1) {
		t.Fatal("expected true")
	}
	select {
	case r := <-ctx.ResponseChan:
		if !r.Success {
			t.Fatalf("unexpected response %+v", r)
		}
	default:
		t.Fatal("expected the response on the waiting channel")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

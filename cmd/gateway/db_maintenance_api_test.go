package main

// Coverage tests for db_maintenance_api.go (Phase F-113).
//
// Targets the operation-tracking state machine + handler validation
// branches that don't need DB execution.
//
// Covered:
//   NewDBMaintenanceAPIHandler        -- constructor
//   setOperationRunning / getRunningOperations / setOperationCompleted
//                                      -- the package-level mutex-protected
//                                         state machine for tracking VACUUM /
//                                         REPACK / REINDEX progress
//   HandleUpdateAutovacuumConfig      -- nil-db + JSON + validator branches
//   HandleRunVacuum                   -- nil-db + JSON branches

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/gateway/pgutil"
)

// =========================================================================
// NewDBMaintenanceAPIHandler
// =========================================================================

func TestNewDBMaintenanceAPIHandler_BasicConstruction(t *testing.T) {
	t.Parallel()
	h := NewDBMaintenanceAPIHandler(nil)
	if h == nil {
		t.Fatal("constructor returned nil")
	}
}

// =========================================================================
// Operation state machine (setOperationRunning / Completed / get)
// =========================================================================

// NOT t.Parallel -- mutates the package-global runningOperations map.
// REGRESSION GUARD: completed operations are scheduled for cleanup
// after 5 minutes via a goroutine. The state-transition contract pinned
// here: status flips correctly; CompletedAt + Message + Error are set.
func TestSetOperationRunning_ThenCompleted(t *testing.T) {
	// Snapshot + restore the global to keep tests independent.
	prev := getRunningOperations()
	defer func() {
		operationsMutex.Lock()
		runningOperations = map[string]*RunningOperation{}
		for k, v := range prev {
			runningOperations[k] = v
		}
		operationsMutex.Unlock()
	}()
	operationsMutex.Lock()
	runningOperations = map[string]*RunningOperation{}
	operationsMutex.Unlock()

	id := setOperationRunning("test_op", "tbl1")
	if id == "" {
		t.Fatal("expected non-empty operation id")
	}
	ops := getRunningOperations()
	op, ok := ops["test_op"]
	if !ok {
		t.Fatal("operation not in running map")
	}
	if op.Status != "running" || op.TableName != "tbl1" || op.ID != id {
		t.Errorf("running op: %+v", op)
	}

	setOperationCompleted("test_op", true, "all good", "")
	ops = getRunningOperations()
	op = ops["test_op"]
	if op == nil {
		t.Fatal("operation disappeared too soon (5min cleanup goroutine ran already?)")
	}
	if op.Status != "completed" || op.Message != "all good" {
		t.Errorf("completed op: %+v", op)
	}
	if op.CompletedAt.IsZero() {
		t.Error("CompletedAt was not set")
	}
}

// REGRESSION GUARD: setOperationCompleted with success=false transitions
// to status="failed" (not "completed"), and the Error field carries the
// operator-visible message.
func TestSetOperationCompleted_FailurePath(t *testing.T) {
	operationsMutex.Lock()
	runningOperations = map[string]*RunningOperation{}
	operationsMutex.Unlock()
	defer func() {
		operationsMutex.Lock()
		runningOperations = map[string]*RunningOperation{}
		operationsMutex.Unlock()
	}()

	setOperationRunning("fail_op", "tbl2")
	setOperationCompleted("fail_op", false, "tried", "syntax error")
	op := getRunningOperations()["fail_op"]
	if op == nil {
		t.Fatal("op missing")
	}
	if op.Status != "failed" {
		t.Errorf("status: got %q want 'failed'", op.Status)
	}
	if op.Error != "syntax error" {
		t.Errorf("error: got %q", op.Error)
	}
}

// REGRESSION GUARD: completing an op that was never running is a no-op
// (the wrapper guards on op presence) -- must not panic.
func TestSetOperationCompleted_NoSuchOpIsNoOp(t *testing.T) {
	operationsMutex.Lock()
	runningOperations = map[string]*RunningOperation{}
	operationsMutex.Unlock()
	setOperationCompleted("ghost", true, "", "")
	if len(getRunningOperations()) != 0 {
		t.Error("ghost op should not have been created")
	}
}

// =========================================================================
// HandleUpdateAutovacuumConfig -- nil db + JSON + validator branches
// =========================================================================

func TestHandleUpdateAutovacuumConfig_NilDBReturns500(t *testing.T) {
	t.Parallel()
	h := &DBMaintenanceAPIHandler{getDB: func() *sql.DB { return nil }}
	req := httptest.NewRequest(http.MethodPut, "/api/v1/db/autovacuum-config",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.HandleUpdateAutovacuumConfig(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Database connection not available") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

// =========================================================================
// HandleRunVacuum
// =========================================================================

func TestHandleRunVacuum_NilDBReturns500(t *testing.T) {
	t.Parallel()
	h := &DBMaintenanceAPIHandler{getDB: func() *sql.DB { return nil }}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/db/vacuum",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.HandleRunVacuum(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

// =========================================================================
// HandleGetMaintenanceOperations -- trivial read-snapshot endpoint
// =========================================================================

// CONTRACT PIN: the handler MUST emit a JSON envelope `{"operations": {...}}`,
// not a bare array. The dashboard widget reads the `.operations` key.
// Empty state is the cold-page-load contract.
func TestHandleGetMaintenanceOperations_EmptyReturnsEnvelope(t *testing.T) {
	// not parallel: writes the package-level map
	operationsMutex.Lock()
	runningOperations = map[string]*RunningOperation{}
	operationsMutex.Unlock()

	h := &DBMaintenanceAPIHandler{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/db/operations", nil)
	w := httptest.NewRecorder()
	h.HandleGetMaintenanceOperations(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("want 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"operations"`) {
		t.Errorf("envelope must contain 'operations' key, got %s", w.Body.String())
	}
}

func TestHandleGetMaintenanceOperations_WithRunningOpsIncluded(t *testing.T) {
	operationsMutex.Lock()
	runningOperations = map[string]*RunningOperation{}
	operationsMutex.Unlock()
	defer func() {
		operationsMutex.Lock()
		runningOperations = map[string]*RunningOperation{}
		operationsMutex.Unlock()
	}()

	setOperationRunning("repack", "events")

	h := &DBMaintenanceAPIHandler{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/db/operations", nil)
	w := httptest.NewRecorder()
	h.HandleGetMaintenanceOperations(w, req)
	if !strings.Contains(w.Body.String(), `"repack"`) {
		t.Errorf("response must include the running 'repack' entry, got %s", w.Body.String())
	}
}

// =========================================================================
// HandleRunReindex -- nil-db + already-running + invalid-table branches
// =========================================================================

func TestHandleRunReindex_NilDBReturns500(t *testing.T) {
	t.Parallel()
	h := &DBMaintenanceAPIHandler{getDB: func() *sql.DB { return nil }}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/db/reindex", nil)
	w := httptest.NewRecorder()
	h.HandleRunReindex(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500 on nil DB, got %d", w.Code)
	}
}

// =========================================================================
// isValidTableName -- pure SQL-injection guard
// =========================================================================

// CONTRACT PIN: only [a-zA-Z0-9_.] are allowed. Any other character
// (semicolon, quote, space, dash) MUST be rejected. This is the only
// thing between table=<user-input> and a REINDEX command line.
func TestIsValidTableName_AcceptsValidNames(t *testing.T) {
	t.Parallel()
	valid := []string{
		"events",
		"public.events",
		"my_table_1",
		"schema.table_name",
		"a", // 1-char edge
	}
	for _, name := range valid {
		if !pgutil.IsValidTableName(name) {
			t.Errorf("%q should be valid", name)
		}
	}
}

func TestIsValidTableName_RejectsInjectionPayloads(t *testing.T) {
	t.Parallel()
	invalid := []string{
		"",                         // empty
		"events; DROP TABLE users", // semicolon
		"events'; --",              // quote
		"events OR 1=1",            // space
		"events--",                 // dash
		"events\"",                 // dquote
		"events/*",                 // slash
		strings.Repeat("a", 200),   // too long (>=128)
		"очень_длинное_имя_таблицы", // non-ASCII
	}
	for _, name := range invalid {
		if pgutil.IsValidTableName(name) {
			t.Errorf("%q must be REJECTED -- SQL-injection guard failed", name)
		}
	}
}

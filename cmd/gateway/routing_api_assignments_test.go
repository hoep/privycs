package main

// Characterization + correctness tests for cmd/gateway/routing_api_assignments.go.
//
// These tests exercise the route-assignment HTTP handlers through httptest with
// sqlmock standing in for the RoutingRepository's database. The handlers also
// call WireGuard-sync side effects against gateway.dbManager; we point that at a
// CLOSED *sql.DB so the sync fails fast and is only logged (non-fatal), matching
// the production "warn-but-continue" semantics. We never use agent_id "gateway"
// so the kernel-route / gateway-routing-sync branches (which need a live host)
// are not exercised here -- those are listed as skipped in the summary.

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/testutil"
)

// raRepo builds a RoutingRepository backed by a regexp-matching sqlmock DB.
func raRepo(t *testing.T) (*RoutingRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: db}}, mock
}

// raGateway returns a *Gateway whose dbManager is wired to an already-closed DB.
// Any WireGuard-sync query the handler triggers will fail immediately; the
// handler logs the warning and proceeds, so the HTTP outcome is unaffected.
func raGateway(t *testing.T) *Gateway {
	t.Helper()
	db, _ := testutil.NewSQLMock(t)
	_ = db.Close() // force ErrConnDone on any sync query
	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:    map[string]*AgentConnection{},
	}
}

func raBodyContains(w *httptest.ResponseRecorder, substr string) bool {
	return bytes.Contains(w.Body.Bytes(), []byte(substr))
}

func raStrPtr(s string) *string { return &s }

func raNow() time.Time { return time.Now().Truncate(time.Second) }

// assignmentSelectColumns mirrors GetRouteAssignmentByID's scan order.
var assignmentSelectColumns = []string{
	"id", "route_template_id", "target_type", "agent_id", "agent_group_id",
	"override_gateway", "override_metric", "override_interface", "override_routing_table_id",
	"enabled", "created_at", "updated_at", "created_by", "updated_by", "metadata",
}

// ===========================================================================
// validateRouteAssignmentInput (pure validation, no DB)
// ===========================================================================

func TestRouteAssign_Validate_BadTargetType(t *testing.T) {
	t.Parallel()
	if err := validateRouteAssignmentInput(&RouteAssignment{TargetType: "bogus"}); err == nil {
		t.Fatal("expected error for invalid target_type")
	}
}

func TestRouteAssign_Validate_AgentMissingID(t *testing.T) {
	t.Parallel()
	if err := validateRouteAssignmentInput(&RouteAssignment{TargetType: "agent"}); err == nil {
		t.Fatal("expected error: agent_id required when target_type=agent")
	}
	empty := ""
	if err := validateRouteAssignmentInput(&RouteAssignment{TargetType: "agent", AgentID: &empty}); err == nil {
		t.Fatal("expected error: empty agent_id must be rejected")
	}
}

func TestRouteAssign_Validate_GroupMissingID(t *testing.T) {
	t.Parallel()
	if err := validateRouteAssignmentInput(&RouteAssignment{TargetType: "agent_group"}); err == nil {
		t.Fatal("expected error: agent_group_id required when target_type=agent_group")
	}
}

func TestRouteAssign_Validate_HappyAgent(t *testing.T) {
	t.Parallel()
	if err := validateRouteAssignmentInput(&RouteAssignment{TargetType: "agent", AgentID: raStrPtr("a1")}); err != nil {
		t.Fatalf("valid agent assignment rejected: %v", err)
	}
}

func TestRouteAssign_Validate_HappyGroup(t *testing.T) {
	t.Parallel()
	gid := uuid.New()
	if err := validateRouteAssignmentInput(&RouteAssignment{TargetType: "agent_group", AgentGroupID: &gid}); err != nil {
		t.Fatalf("valid group assignment rejected: %v", err)
	}
}

// ===========================================================================
// handleCreateRouteAssignment
// ===========================================================================

// Valid agent assignment persists. We assert that the INSERT carries the exact
// template id, target type and agent id supplied by the caller (no silent drop).
func TestRouteAssign_Create_PersistsValues(t *testing.T) {
	repo, mock := raRepo(t)
	gw := raGateway(t)

	tmplID := uuid.New()
	now := raNow()
	mock.ExpectQuery(`INSERT INTO route_assignments`).
		WithArgs(
			sqlmock.AnyArg(), // generated id
			tmplID,           // route_template_id - must be carried through
			"agent",          // target_type
			"agent-42",       // agent_id - must be carried through
			nil,              // agent_group_id
			sqlmock.AnyArg(), // override_gateway
			sqlmock.AnyArg(), // override_metric
			sqlmock.AnyArg(), // override_interface
			sqlmock.AnyArg(), // override_routing_table_id
			true,             // enabled - forced true by repo
			sqlmock.AnyArg(), // created_at
			sqlmock.AnyArg(), // updated_at
			nil,              // created_by
			sqlmock.AnyArg(), // metadata JSON
		).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(uuid.New(), now, now))

	body := map[string]interface{}{
		"route_template_id": tmplID.String(),
		"target_type":       "agent",
		"agent_id":          "agent-42",
	}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/routing/assignments", bytes.NewReader(raw))
	w := httptest.NewRecorder()

	handleCreateRouteAssignment(w, req, repo, gw)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !raBodyContains(w, "created successfully") {
		t.Errorf("expected success message, got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

// Invalid input (missing agent_id for target_type=agent) must 400 with NO DB write.
func TestRouteAssign_Create_InvalidNoDBWrite(t *testing.T) {
	repo, mock := raRepo(t)
	gw := raGateway(t)
	// Deliberately queue NOTHING: any INSERT would surface as an unexpected call.

	body := map[string]interface{}{
		"route_template_id": uuid.New().String(),
		"target_type":       "agent", // but no agent_id
	}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/routing/assignments", bytes.NewReader(raw))
	w := httptest.NewRecorder()

	handleCreateRouteAssignment(w, req, repo, gw)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("a rejected assignment must not touch the DB: %v", err)
	}
}

func TestRouteAssign_Create_BadJSON(t *testing.T) {
	repo, _ := raRepo(t)
	gw := raGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/routing/assignments", bytes.NewReader([]byte("{not json")))
	w := httptest.NewRecorder()
	handleCreateRouteAssignment(w, req, repo, gw)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on malformed body, got %d", w.Code)
	}
}

func TestRouteAssign_Create_DBError(t *testing.T) {
	repo, mock := raRepo(t)
	gw := raGateway(t)
	mock.ExpectQuery(`INSERT INTO route_assignments`).
		WillReturnError(context.DeadlineExceeded)

	body := map[string]interface{}{
		"route_template_id": uuid.New().String(),
		"target_type":       "agent",
		"agent_id":          "a1",
	}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/routing/assignments", bytes.NewReader(raw))
	w := httptest.NewRecorder()
	handleCreateRouteAssignment(w, req, repo, gw)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on DB error, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// ===========================================================================
// handleGetRouteAssignment
// ===========================================================================

func TestRouteAssign_Get_Happy(t *testing.T) {
	repo, mock := raRepo(t)
	id := uuid.New()
	tmpl := uuid.New()
	now := raNow()
	mock.ExpectQuery(`FROM route_assignments\s+WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(sqlmock.NewRows(assignmentSelectColumns).AddRow(
			id, tmpl, "agent", "agent-7", nil,
			nil, nil, nil, nil,
			true, now, now, nil, nil, []byte("{}"),
		))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": id.String()})
	w := httptest.NewRecorder()
	handleGetRouteAssignment(w, req, repo)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !raBodyContains(w, "agent-7") {
		t.Errorf("expected scanned agent_id in body, got %s", w.Body.String())
	}
}

func TestRouteAssign_Get_BadID_400(t *testing.T) {
	repo, _ := raRepo(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-uuid"})
	w := httptest.NewRecorder()
	handleGetRouteAssignment(w, req, repo)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for malformed UUID, got %d", w.Code)
	}
}

func TestRouteAssign_Get_NotFound_404(t *testing.T) {
	repo, mock := raRepo(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM route_assignments`).
		WithArgs(id).
		WillReturnError(context.Canceled) // any error -> not found per handler
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": id.String()})
	w := httptest.NewRecorder()
	handleGetRouteAssignment(w, req, repo)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

// ===========================================================================
// handleListRouteAssignments
// ===========================================================================

func TestRouteAssign_List_Happy(t *testing.T) {
	repo, mock := raRepo(t)
	now := raNow()
	rows := sqlmock.NewRows(assignmentSelectColumns).
		AddRow(uuid.New(), uuid.New(), "agent", "a1", nil, nil, nil, nil, nil, true, now, now, nil, nil, []byte("{}")).
		AddRow(uuid.New(), uuid.New(), "agent_group", nil, uuid.New(), nil, nil, nil, nil, true, now, now, nil, nil, []byte("{}"))
	// default enabledOnly=true, targetType=""
	mock.ExpectQuery(`FROM route_assignments\s+WHERE`).
		WithArgs(true, "").
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/routing/assignments", nil)
	w := httptest.NewRecorder()
	handleListRouteAssignments(w, req, repo)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !raBodyContains(w, "\"count\":2") {
		t.Errorf("expected count=2, got %s", w.Body.String())
	}
}

func TestRouteAssign_List_Filters(t *testing.T) {
	repo, mock := raRepo(t)
	// ?enabled=false&target_type=agent_group
	mock.ExpectQuery(`FROM route_assignments`).
		WithArgs(false, "agent_group").
		WillReturnRows(sqlmock.NewRows(assignmentSelectColumns))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/routing/assignments?enabled=false&target_type=agent_group", nil)
	w := httptest.NewRecorder()
	handleListRouteAssignments(w, req, repo)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("query-string filters not forwarded as args: %v", err)
	}
}

func TestRouteAssign_List_DBError_500(t *testing.T) {
	repo, mock := raRepo(t)
	mock.ExpectQuery(`FROM route_assignments`).WillReturnError(context.DeadlineExceeded)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/routing/assignments", nil)
	w := httptest.NewRecorder()
	handleListRouteAssignments(w, req, repo)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

// ===========================================================================
// handleUpdateRouteAssignment
// ===========================================================================

// Update first reads the old assignment, then UPDATEs. We assert the UPDATE
// carries the new values (id pinned from the URL, not the body).
func TestRouteAssign_Update_Happy(t *testing.T) {
	repo, mock := raRepo(t)
	gw := raGateway(t)
	id := uuid.New()
	oldTmpl := uuid.New()
	newTmpl := uuid.New()
	now := raNow()

	// 1) GetRouteAssignmentByID (old)
	mock.ExpectQuery(`FROM route_assignments\s+WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(sqlmock.NewRows(assignmentSelectColumns).AddRow(
			id, oldTmpl, "agent", "a1", nil,
			nil, nil, nil, nil, true, now, now, nil, nil, []byte("{}"),
		))
	// 2) UPDATE ... RETURNING updated_at. $1 must be the URL id, $2 the new template.
	mock.ExpectQuery(`UPDATE route_assignments SET`).
		WithArgs(
			id,      // $1 id (pinned from URL)
			newTmpl, // $2 route_template_id
			"agent", // $3 target_type
			"a1",    // $4 agent_id
			nil,     // $5 agent_group_id
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), // enabled
			sqlmock.AnyArg(), // updated_at
			nil,              // updated_by
			sqlmock.AnyArg(), // metadata
		).
		WillReturnRows(sqlmock.NewRows([]string{"updated_at"}).AddRow(now))

	body := map[string]interface{}{
		"route_template_id": newTmpl.String(),
		"target_type":       "agent",
		"agent_id":          "a1",
	}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewReader(raw))
	req = mux.SetURLVars(req, map[string]string{"id": id.String()})
	w := httptest.NewRecorder()

	handleUpdateRouteAssignment(w, req, repo, gw)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("update did not carry expected values: %v", err)
	}
}

func TestRouteAssign_Update_NotFound_404(t *testing.T) {
	repo, mock := raRepo(t)
	gw := raGateway(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM route_assignments`).
		WithArgs(id).
		WillReturnError(context.Canceled) // old lookup fails -> 404, no UPDATE
	body, _ := json.Marshal(map[string]interface{}{"target_type": "agent", "agent_id": "a1"})
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": id.String()})
	w := httptest.NewRecorder()
	handleUpdateRouteAssignment(w, req, repo, gw)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (body=%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("missing assignment must not be UPDATEd: %v", err)
	}
}

func TestRouteAssign_Update_BadID_400(t *testing.T) {
	repo, _ := raRepo(t)
	gw := raGateway(t)
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewReader([]byte("{}")))
	req = mux.SetURLVars(req, map[string]string{"id": "nope"})
	w := httptest.NewRecorder()
	handleUpdateRouteAssignment(w, req, repo, gw)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

// ===========================================================================
// handleEnableRouteAssignment / handleDisableRouteAssignment
// ===========================================================================

func TestRouteAssign_Enable_Happy(t *testing.T) {
	repo, mock := raRepo(t)
	gw := raGateway(t)
	id := uuid.New()
	now := raNow()
	// get (target a non-gateway agent so kernel branch is skipped)
	mock.ExpectQuery(`FROM route_assignments\s+WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(sqlmock.NewRows(assignmentSelectColumns).AddRow(
			id, uuid.New(), "agent", "a1", nil,
			nil, nil, nil, nil, false, now, now, nil, nil, []byte("{}"),
		))
	mock.ExpectExec(`UPDATE route_assignments SET\s+enabled = TRUE`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": id.String()})
	w := httptest.NewRecorder()
	handleEnableRouteAssignment(w, req, repo, gw)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !raBodyContains(w, "enabled successfully") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestRouteAssign_Enable_NotFound_404(t *testing.T) {
	repo, mock := raRepo(t)
	gw := raGateway(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM route_assignments`).WithArgs(id).WillReturnError(context.Canceled)
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": id.String()})
	w := httptest.NewRecorder()
	handleEnableRouteAssignment(w, req, repo, gw)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("missing assignment must not run the enable UPDATE: %v", err)
	}
}

func TestRouteAssign_Enable_BadID_400(t *testing.T) {
	repo, _ := raRepo(t)
	gw := raGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "bad"})
	w := httptest.NewRecorder()
	handleEnableRouteAssignment(w, req, repo, gw)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestRouteAssign_Disable_Happy(t *testing.T) {
	repo, mock := raRepo(t)
	gw := raGateway(t)
	id := uuid.New()
	now := raNow()
	mock.ExpectQuery(`FROM route_assignments\s+WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(sqlmock.NewRows(assignmentSelectColumns).AddRow(
			id, uuid.New(), "agent", "a1", nil,
			nil, nil, nil, nil, true, now, now, nil, nil, []byte("{}"),
		))
	mock.ExpectExec(`UPDATE route_assignments SET\s+enabled = FALSE`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": id.String()})
	w := httptest.NewRecorder()
	handleDisableRouteAssignment(w, req, repo, gw)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !raBodyContains(w, "disabled successfully") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestRouteAssign_Disable_NotFound_404(t *testing.T) {
	repo, mock := raRepo(t)
	gw := raGateway(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM route_assignments`).WithArgs(id).WillReturnError(context.Canceled)
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": id.String()})
	w := httptest.NewRecorder()
	handleDisableRouteAssignment(w, req, repo, gw)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

// ===========================================================================
// handleDeleteRouteAssignment
// ===========================================================================

func TestRouteAssign_Delete_Happy(t *testing.T) {
	repo, mock := raRepo(t)
	gw := raGateway(t)
	id := uuid.New()
	now := raNow()
	mock.ExpectQuery(`FROM route_assignments\s+WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(sqlmock.NewRows(assignmentSelectColumns).AddRow(
			id, uuid.New(), "agent", "a1", nil,
			nil, nil, nil, nil, true, now, now, nil, nil, []byte("{}"),
		))
	mock.ExpectExec(`DELETE FROM route_assignments`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": id.String()})
	w := httptest.NewRecorder()
	handleDeleteRouteAssignment(w, req, repo, gw)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !raBodyContains(w, "deleted successfully") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestRouteAssign_Delete_NotFound_404(t *testing.T) {
	repo, mock := raRepo(t)
	gw := raGateway(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM route_assignments`).WithArgs(id).WillReturnError(context.Canceled)
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": id.String()})
	w := httptest.NewRecorder()
	handleDeleteRouteAssignment(w, req, repo, gw)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("missing assignment must not run DELETE: %v", err)
	}
}

func TestRouteAssign_Delete_BadID_400(t *testing.T) {
	repo, _ := raRepo(t)
	gw := raGateway(t)
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "bad"})
	w := httptest.NewRecorder()
	handleDeleteRouteAssignment(w, req, repo, gw)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

// ===========================================================================
// shouldResyncWireGuard (pure helper)
// ===========================================================================

func TestRouteAssign_ShouldResync(t *testing.T) {
	t.Parallel()
	base := &RouteAssignment{RouteTemplateID: uuid.New()}
	same := *base
	if shouldResyncWireGuard(base, &same) {
		t.Error("identical assignments should not require resync")
	}
	changed := *base
	changed.RouteTemplateID = uuid.New()
	if !shouldResyncWireGuard(base, &changed) {
		t.Error("changed template id must trigger resync")
	}
	gwChanged := *base
	gwChanged.OverrideGateway = raStrPtr("10.0.0.1")
	if !shouldResyncWireGuard(base, &gwChanged) {
		t.Error("changed override_gateway must trigger resync")
	}
}

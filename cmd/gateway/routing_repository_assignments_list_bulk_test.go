package main

// Tests for routing_repository_assignments_list.go (4 funcs) +
// routing_repository_bulk_ops.go (3 funcs). All 7 were 0%%.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

// 15-column SELECT shared by all 4 ListRouteAssignments* methods.
var routeAssignmentListCols = []string{
	"id", "route_template_id", "target_type", "agent_id", "agent_group_id",
	"override_gateway", "override_metric", "override_interface", "override_routing_table_id",
	"enabled", "created_at", "updated_at", "created_by", "updated_by", "metadata",
}

func routeAssignmentListRow(id uuid.UUID) *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	tmplID := uuid.New()
	agentID := "agent-1"
	return sqlmock.NewRows(routeAssignmentListCols).AddRow(
		id, tmplID, "agent", &agentID, nil,
		nil, nil, nil, nil,
		true, now, now, nil, nil,
		[]byte(`{"key":"value"}`),
	)
}

// ============================================================================
// ListRouteAssignments
// ============================================================================

func TestListRouteAssignments_HappyAllRows(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM route_assignments\s+WHERE \(\$1 = FALSE OR enabled = TRUE\)`).
		WithArgs(false, "").
		WillReturnRows(routeAssignmentListRow(uuid.New()))
	got, err := r.ListRouteAssignments(context.Background(), false, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].Metadata["key"] != "value" {
		t.Errorf("metadata not unmarshalled: %+v", got[0].Metadata)
	}
}

func TestListRouteAssignments_WithFilters(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM route_assignments`).
		WithArgs(true, "agent").
		WillReturnRows(sqlmock.NewRows(routeAssignmentListCols))
	if _, err := r.ListRouteAssignments(context.Background(), true, "agent"); err != nil {
		t.Fatal(err)
	}
}

func TestListRouteAssignments_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.ListRouteAssignments(context.Background(), false, ""); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestListRouteAssignments_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM route_assignments`).WillReturnError(errors.New("boom"))
	if _, err := r.ListRouteAssignments(context.Background(), false, ""); err == nil {
		t.Fatal("expected error")
	}
}

func TestListRouteAssignments_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM route_assignments`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uuid.New()))
	if _, err := r.ListRouteAssignments(context.Background(), false, ""); err == nil {
		t.Fatal("expected scan error")
	}
}

func TestListRouteAssignments_BadMetadataJSON(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	now := time.Now()
	// Bad JSON in metadata -> production LOGS Info but does NOT propagate.
	mock.ExpectQuery(`FROM route_assignments`).
		WillReturnRows(sqlmock.NewRows(routeAssignmentListCols).AddRow(
			uuid.New(), uuid.New(), "agent", nil, nil,
			nil, nil, nil, nil,
			true, now, now, nil, nil,
			[]byte("!!not-json!!"),
		))
	got, err := r.ListRouteAssignments(context.Background(), false, "")
	if err != nil {
		t.Fatalf("bad metadata JSON should be tolerated, got %v", err)
	}
	if len(got) != 1 {
		t.Errorf("row should still be returned: %+v", got)
	}
}

// ============================================================================
// ListRouteAssignmentsForAgent
// ============================================================================

func TestListRouteAssignmentsForAgent_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM route_assignments\s+WHERE target_type = 'agent'\s+AND agent_id = \$1`).
		WithArgs("agent-1", true).
		WillReturnRows(routeAssignmentListRow(uuid.New()))
	got, err := r.ListRouteAssignmentsForAgent(context.Background(), "agent-1", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestListRouteAssignmentsForAgent_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.ListRouteAssignmentsForAgent(context.Background(), "a", false); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestListRouteAssignmentsForAgent_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM route_assignments`).WillReturnError(errors.New("boom"))
	if _, err := r.ListRouteAssignmentsForAgent(context.Background(), "a", false); err == nil {
		t.Fatal("expected error")
	}
}

func TestListRouteAssignmentsForAgent_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM route_assignments`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uuid.New()))
	if _, err := r.ListRouteAssignmentsForAgent(context.Background(), "a", false); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// ListRouteAssignmentsForGroup
// ============================================================================

func TestListRouteAssignmentsForGroup_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	groupID := uuid.New()
	mock.ExpectQuery(`FROM route_assignments\s+WHERE target_type = 'agent_group'\s+AND agent_group_id = \$1`).
		WithArgs(groupID, false).
		WillReturnRows(routeAssignmentListRow(uuid.New()))
	if _, err := r.ListRouteAssignmentsForGroup(context.Background(), groupID, false); err != nil {
		t.Fatal(err)
	}
}

func TestListRouteAssignmentsForGroup_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.ListRouteAssignmentsForGroup(context.Background(), uuid.New(), false); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestListRouteAssignmentsForGroup_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM route_assignments`).WillReturnError(errors.New("boom"))
	if _, err := r.ListRouteAssignmentsForGroup(context.Background(), uuid.New(), false); err == nil {
		t.Fatal("expected error")
	}
}

func TestListRouteAssignmentsForGroup_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM route_assignments`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uuid.New()))
	if _, err := r.ListRouteAssignmentsForGroup(context.Background(), uuid.New(), false); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// ListRouteAssignmentsForTemplate
// ============================================================================

func TestListRouteAssignmentsForTemplate_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	tmplID := uuid.New()
	mock.ExpectQuery(`FROM route_assignments\s+WHERE route_template_id = \$1`).
		WithArgs(tmplID, false).
		WillReturnRows(routeAssignmentListRow(uuid.New()))
	if _, err := r.ListRouteAssignmentsForTemplate(context.Background(), tmplID, false); err != nil {
		t.Fatal(err)
	}
}

func TestListRouteAssignmentsForTemplate_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.ListRouteAssignmentsForTemplate(context.Background(), uuid.New(), false); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestListRouteAssignmentsForTemplate_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM route_assignments`).WillReturnError(errors.New("boom"))
	if _, err := r.ListRouteAssignmentsForTemplate(context.Background(), uuid.New(), false); err == nil {
		t.Fatal("expected error")
	}
}

func TestListRouteAssignmentsForTemplate_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM route_assignments`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uuid.New()))
	if _, err := r.ListRouteAssignmentsForTemplate(context.Background(), uuid.New(), false); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// BulkAssignRouteToAgents -- transactional INSERT per agent
// ============================================================================

func TestBulkAssignRouteToAgents_Happy3Agents(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectBegin()
	for i := 0; i < 3; i++ {
		mock.ExpectExec(`INSERT INTO route_assignments.*ON CONFLICT DO NOTHING`).
			WillReturnResult(sqlmock.NewResult(0, 1))
	}
	mock.ExpectCommit()
	if err := r.BulkAssignRouteToAgents(context.Background(), uuid.New(),
		[]string{"agent-1", "agent-2", "agent-3"}, nil); err != nil {
		t.Fatal(err)
	}
}

func TestBulkAssignRouteToAgents_EmptyAgentList(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	// Empty list -> Begin + immediate Commit, no INSERT.
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := r.BulkAssignRouteToAgents(context.Background(), uuid.New(), nil, nil); err != nil {
		t.Fatal(err)
	}
}

func TestBulkAssignRouteToAgents_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if err := r.BulkAssignRouteToAgents(context.Background(), uuid.New(), []string{"a"}, nil); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestBulkAssignRouteToAgents_BeginError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectBegin().WillReturnError(errors.New("begin boom"))
	if err := r.BulkAssignRouteToAgents(context.Background(), uuid.New(), []string{"a"}, nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkAssignRouteToAgents_InsertErrorMidLoop(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO route_assignments`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO route_assignments`).
		WillReturnError(errors.New("insert boom"))
	mock.ExpectRollback()
	if err := r.BulkAssignRouteToAgents(context.Background(), uuid.New(),
		[]string{"a1", "a2"}, nil); err == nil {
		t.Fatal("expected error mid-loop")
	}
}

// ============================================================================
// BulkRemoveRouteFromAgents
// ============================================================================

func TestBulkRemoveRouteFromAgents_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM route_assignments`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`DELETE FROM route_assignments`).
		WillReturnResult(sqlmock.NewResult(0, 0)) // already removed
	mock.ExpectCommit()
	if err := r.BulkRemoveRouteFromAgents(context.Background(), uuid.New(),
		[]string{"a1", "a2"}); err != nil {
		t.Fatal(err)
	}
}

func TestBulkRemoveRouteFromAgents_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if err := r.BulkRemoveRouteFromAgents(context.Background(), uuid.New(), []string{"a"}); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestBulkRemoveRouteFromAgents_BeginError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectBegin().WillReturnError(errors.New("begin boom"))
	if err := r.BulkRemoveRouteFromAgents(context.Background(), uuid.New(), []string{"a"}); err == nil {
		t.Fatal("expected error")
	}
}

func TestBulkRemoveRouteFromAgents_DeleteError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM route_assignments`).WillReturnError(errors.New("delete boom"))
	mock.ExpectRollback()
	if err := r.BulkRemoveRouteFromAgents(context.Background(), uuid.New(), []string{"a"}); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetRoutingStatistics -- 6 sequential COUNT queries
// ============================================================================

func TestGetRoutingStatistics_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM networks WHERE is_active = TRUE`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(5))
	mock.ExpectQuery(`FROM route_templates WHERE is_active = TRUE`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(10))
	mock.ExpectQuery(`FROM agent_groups WHERE is_active = TRUE`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))
	mock.ExpectQuery(`FROM route_assignments WHERE enabled = TRUE`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(20))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM agent_routes_expanded$`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(100))
	mock.ExpectQuery(`SELECT COUNT\(DISTINCT agent_id\) FROM agent_routes_expanded`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(7))
	stats, err := r.GetRoutingStatistics(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats["networks_count"] != 5 || stats["templates_count"] != 10 ||
		stats["groups_count"] != 3 || stats["assignments_count"] != 20 ||
		stats["expanded_routes_count"] != 100 || stats["agents_with_routes_count"] != 7 {
		t.Errorf("stats = %+v", stats)
	}
}

func TestGetRoutingStatistics_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.GetRoutingStatistics(context.Background()); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestGetRoutingStatistics_NetworksCountError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM networks`).WillReturnError(errors.New("boom"))
	if _, err := r.GetRoutingStatistics(context.Background()); err == nil {
		t.Fatal("expected error -- production short-circuits on first count failure")
	}
}

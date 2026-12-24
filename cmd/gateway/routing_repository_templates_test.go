package main

// Tests for routing_repository_templates.go: RouteTemplate CRUD +
// AgentGroup CRUD + AgentGroup member operations. All 16 funcs were 0%%.
//
// All methods follow the established RoutingRepository pattern:
// connectionPool.GetDB() returning the sqlmock-backed *sql.DB. The
// shared newRoutingRepoForTest helper (defined in F-25's routes test)
// handles setup.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

// 21-column SELECT used by GetRouteTemplateByID / GetRouteTemplateByName / ListRouteTemplates.
var routeTemplateCols = []string{
	"id", "template_name", "description", "destination_network_id", "destination_cidr",
	"gateway", "metric", "interface_name", "routing_table_id",
	"failover_enabled", "failover_gateway",
	"health_check_enabled", "health_check_interval", "health_check_timeout",
	"tags", "is_active", "created_at", "updated_at", "created_by", "updated_by", "metadata",
}

func routeTemplateRow(id uuid.UUID, name string) *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	gw := "10.0.0.1"
	iface := "wg0"
	netID := uuid.New()
	cidr := "192.168.0.0/24"
	failGW := "10.0.0.2"
	return sqlmock.NewRows(routeTemplateCols).AddRow(
		id, name, "desc", &netID, &cidr,
		&gw, 100, &iface, 254,
		true, &failGW,
		true, 30, 5,
		"{prod,backup}", true,
		now, now, nil, nil,
		[]byte(`{"key":"value"}`),
	)
}

// 10-column SELECT used by GetAgentGroupByID / GetAgentGroupByName.
var agentGroupCols = []string{
	"id", "group_name", "description", "tags", "is_active",
	"created_at", "updated_at", "created_by", "updated_by", "metadata",
}

func agentGroupRow(id uuid.UUID, name string) *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	return sqlmock.NewRows(agentGroupCols).AddRow(
		id, name, "desc", "{prod}", true,
		now, now, nil, nil,
		[]byte(`{"k":"v"}`),
	)
}

// 12-column SELECT used by ListAgentGroups (adds member_count + assignment_count).
var agentGroupListCols = append(append([]string{}, agentGroupCols...), "member_count", "assignment_count")

// ============================================================================
// CreateRouteTemplate
// ============================================================================

func TestCreateRouteTemplate_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO route_templates`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(uuid.New(), now, now))
	mock.ExpectExec(`DELETE FROM route_template_networks`).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`INSERT INTO route_template_networks`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	tmpl := &RouteTemplate{NetworkIDs: []uuid.UUID{uuid.New()}, TemplateName: "main-route", Metric: 100}
	if err := r.CreateRouteTemplate(context.Background(), tmpl); err != nil {
		t.Fatal(err)
	}
	if tmpl.ID == uuid.Nil {
		t.Error("ID not assigned")
	}
	if !tmpl.IsActive {
		t.Error("IsActive default not applied")
	}
	if tmpl.Tags == nil || tmpl.Metadata == nil {
		t.Errorf("nil defaults not initialised: Tags=%v Metadata=%v", tmpl.Tags, tmpl.Metadata)
	}
}

func TestCreateRouteTemplate_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if err := r.CreateRouteTemplate(context.Background(), &RouteTemplate{}); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestCreateRouteTemplate_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO route_templates`).WillReturnError(errors.New("boom"))
	if err := r.CreateRouteTemplate(context.Background(), &RouteTemplate{}); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetRouteTemplateByID
// ============================================================================

func TestGetRouteTemplateByID_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM route_templates\s+WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(routeTemplateRow(id, "main-route"))
	got, err := r.GetRouteTemplateByID(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if got.TemplateName != "main-route" {
		t.Errorf("got = %+v", got)
	}
	if got.Metadata["key"] != "value" {
		t.Errorf("metadata: %+v", got.Metadata)
	}
}

func TestGetRouteTemplateByID_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM route_templates`).WillReturnError(sql.ErrNoRows)
	_, err := r.GetRouteTemplateByID(context.Background(), uuid.New())
	if err == nil || err.Error() != "route template not found" {
		t.Errorf("err = %v", err)
	}
}

func TestGetRouteTemplateByID_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.GetRouteTemplateByID(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestGetRouteTemplateByID_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM route_templates`).WillReturnError(errors.New("boom"))
	if _, err := r.GetRouteTemplateByID(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected error")
	}
}

func TestGetRouteTemplateByID_BadMetadataJSON(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	id := uuid.New()
	now := time.Now()
	mock.ExpectQuery(`FROM route_templates`).
		WillReturnRows(sqlmock.NewRows(routeTemplateCols).AddRow(
			id, "x", "", nil, nil,
			nil, 100, nil, 254,
			false, nil,
			false, 30, 5,
			"{}", true,
			now, now, nil, nil,
			[]byte("!!not-json!!"),
		))
	if _, err := r.GetRouteTemplateByID(context.Background(), id); err == nil {
		t.Fatal("expected unmarshal error")
	}
}

// ============================================================================
// GetRouteTemplateByName
// ============================================================================

func TestGetRouteTemplateByName_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM route_templates\s+WHERE template_name = \$1`).
		WithArgs("main-route").
		WillReturnRows(routeTemplateRow(id, "main-route"))
	got, err := r.GetRouteTemplateByName(context.Background(), "main-route")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != id {
		t.Errorf("ID = %v", got.ID)
	}
}

func TestGetRouteTemplateByName_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM route_templates`).WillReturnError(sql.ErrNoRows)
	if _, err := r.GetRouteTemplateByName(context.Background(), "missing"); err == nil {
		t.Fatal("expected error")
	}
}

func TestGetRouteTemplateByName_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.GetRouteTemplateByName(context.Background(), "x"); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestGetRouteTemplateByName_BadMetadata(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	now := time.Now()
	mock.ExpectQuery(`FROM route_templates`).
		WillReturnRows(sqlmock.NewRows(routeTemplateCols).AddRow(
			uuid.New(), "x", "", nil, nil,
			nil, 100, nil, 254,
			false, nil,
			false, 30, 5,
			"{}", true,
			now, now, nil, nil,
			[]byte("!!bad!!"),
		))
	if _, err := r.GetRouteTemplateByName(context.Background(), "x"); err == nil {
		t.Fatal("expected unmarshal error")
	}
}

// ============================================================================
// ListRouteTemplates
// ============================================================================

func TestListRouteTemplates_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM route_templates\s+WHERE \(\$1 = FALSE OR is_active = TRUE\)`).
		WithArgs(false, nil).
		WillReturnRows(sqlmock.NewRows(append(append([]string{}, routeTemplateCols...), "assignment_count")).
			AddRow(uuid.New(), "main", "", nil, nil, nil, 100, nil, 0, false, nil, false, 30, 5, "{}", true, time.Now(), time.Now(), nil, nil, []byte(`{}`), 0).
			AddRow(uuid.New(), "fallback", "", nil, nil, nil, 200, nil, 254, false, nil, false, 30, 5, "{}", true, time.Now(), time.Now(), nil, nil, []byte(`{}`), 3))
	got, err := r.ListRouteTemplates(context.Background(), false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestListRouteTemplates_WithTagsFilter(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM route_templates`).
		WithArgs(true, sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(routeTemplateCols))
	got, err := r.ListRouteTemplates(context.Background(), true, []string{"prod"})
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Error("expected non-nil empty slice")
	}
}

func TestListRouteTemplates_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.ListRouteTemplates(context.Background(), false, nil); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestListRouteTemplates_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM route_templates`).WillReturnError(errors.New("boom"))
	if _, err := r.ListRouteTemplates(context.Background(), false, nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestListRouteTemplates_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM route_templates`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uuid.New()))
	if _, err := r.ListRouteTemplates(context.Background(), false, nil); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// UpdateRouteTemplate
// ============================================================================

func TestUpdateRouteTemplate_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectBegin()
	mock.ExpectQuery(`UPDATE route_templates SET\s+template_name = \$2`).
		WillReturnRows(sqlmock.NewRows([]string{"updated_at"}).AddRow(now))
	mock.ExpectExec(`DELETE FROM route_template_networks`).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()
	tmpl := &RouteTemplate{ID: uuid.New(), TemplateName: "x", Metric: 100}
	if err := r.UpdateRouteTemplate(context.Background(), tmpl); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateRouteTemplate_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectBegin()
	mock.ExpectQuery(`UPDATE route_templates SET`).WillReturnError(sql.ErrNoRows)
	err := r.UpdateRouteTemplate(context.Background(), &RouteTemplate{ID: uuid.New()})
	if err == nil || err.Error() != "route template not found" {
		t.Errorf("err = %v", err)
	}
}

func TestUpdateRouteTemplate_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if err := r.UpdateRouteTemplate(context.Background(), &RouteTemplate{}); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestUpdateRouteTemplate_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`UPDATE route_templates`).WillReturnError(errors.New("boom"))
	if err := r.UpdateRouteTemplate(context.Background(), &RouteTemplate{ID: uuid.New()}); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// DeleteRouteTemplate
// ============================================================================

func TestDeleteRouteTemplate_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectExec(`UPDATE route_templates SET\s+is_active = FALSE`).
		WithArgs(sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.DeleteRouteTemplate(context.Background(), uuid.New()); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteRouteTemplate_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectExec(`UPDATE route_templates`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	err := r.DeleteRouteTemplate(context.Background(), uuid.New())
	if err == nil || err.Error() != "route template not found" {
		t.Errorf("err = %v", err)
	}
}

func TestDeleteRouteTemplate_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if err := r.DeleteRouteTemplate(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestDeleteRouteTemplate_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectExec(`UPDATE route_templates`).WillReturnError(errors.New("boom"))
	if err := r.DeleteRouteTemplate(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// CreateAgentGroup
// ============================================================================

func TestCreateAgentGroup_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`INSERT INTO agent_groups`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(uuid.New(), now, now))
	g := &AgentGroup{GroupName: "edge-group"}
	if err := r.CreateAgentGroup(context.Background(), g); err != nil {
		t.Fatal(err)
	}
	if g.ID == uuid.Nil || !g.IsActive {
		t.Errorf("defaults not applied: %+v", g)
	}
	if g.Tags == nil || g.Metadata == nil {
		t.Errorf("nil defaults not initialised: tags=%v meta=%v", g.Tags, g.Metadata)
	}
}

func TestCreateAgentGroup_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if err := r.CreateAgentGroup(context.Background(), &AgentGroup{}); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestCreateAgentGroup_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO agent_groups`).WillReturnError(errors.New("boom"))
	if err := r.CreateAgentGroup(context.Background(), &AgentGroup{}); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetAgentGroupByID + GetAgentGroupByName
// ============================================================================

func TestGetAgentGroupByID_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM agent_groups\s+WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(agentGroupRow(id, "edge"))
	got, err := r.GetAgentGroupByID(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if got.GroupName != "edge" {
		t.Errorf("got = %+v", got)
	}
}

func TestGetAgentGroupByID_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM agent_groups`).WillReturnError(sql.ErrNoRows)
	_, err := r.GetAgentGroupByID(context.Background(), uuid.New())
	if err == nil || err.Error() != "agent group not found" {
		t.Errorf("err = %v", err)
	}
}

func TestGetAgentGroupByID_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.GetAgentGroupByID(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestGetAgentGroupByID_BadMetadata(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	now := time.Now()
	mock.ExpectQuery(`FROM agent_groups`).
		WillReturnRows(sqlmock.NewRows(agentGroupCols).AddRow(
			uuid.New(), "x", "", "{}", true,
			now, now, nil, nil,
			[]byte("!!bad!!"),
		))
	if _, err := r.GetAgentGroupByID(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected unmarshal error")
	}
}

func TestGetAgentGroupByName_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM agent_groups\s+WHERE group_name = \$1`).
		WithArgs("edge").
		WillReturnRows(agentGroupRow(id, "edge"))
	got, err := r.GetAgentGroupByName(context.Background(), "edge")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != id {
		t.Errorf("ID = %v", got.ID)
	}
}

func TestGetAgentGroupByName_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM agent_groups`).WillReturnError(sql.ErrNoRows)
	if _, err := r.GetAgentGroupByName(context.Background(), "missing"); err == nil {
		t.Fatal("expected error")
	}
}

func TestGetAgentGroupByName_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.GetAgentGroupByName(context.Background(), "x"); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

// ============================================================================
// ListAgentGroups (LEFT JOIN with COUNT aggregates)
// ============================================================================

func TestListAgentGroups_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM agent_groups ag\s+LEFT JOIN agent_group_members.*WHERE \(\$1 = FALSE OR ag.is_active = TRUE\)`).
		WithArgs(false).
		WillReturnRows(sqlmock.NewRows(agentGroupListCols).
			AddRow(uuid.New(), "edge", "", "{prod}", true,
				now, now, nil, nil, []byte(`{}`),
				12, 5))
	got, err := r.ListAgentGroups(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].MemberCount != 12 || got[0].AssignmentCount != 5 {
		t.Errorf("counts: %+v", got[0])
	}
}

func TestListAgentGroups_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.ListAgentGroups(context.Background(), false); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestListAgentGroups_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM agent_groups ag`).WillReturnError(errors.New("boom"))
	if _, err := r.ListAgentGroups(context.Background(), false); err == nil {
		t.Fatal("expected error")
	}
}

func TestListAgentGroups_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM agent_groups ag`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uuid.New()))
	if _, err := r.ListAgentGroups(context.Background(), false); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// UpdateAgentGroup
// ============================================================================

func TestUpdateAgentGroup_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`UPDATE agent_groups SET\s+group_name = \$2`).
		WillReturnRows(sqlmock.NewRows([]string{"updated_at"}).AddRow(now))
	if err := r.UpdateAgentGroup(context.Background(), &AgentGroup{ID: uuid.New(), GroupName: "x"}); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateAgentGroup_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`UPDATE agent_groups SET`).WillReturnError(sql.ErrNoRows)
	err := r.UpdateAgentGroup(context.Background(), &AgentGroup{ID: uuid.New()})
	if err == nil || err.Error() != "agent group not found" {
		t.Errorf("err = %v", err)
	}
}

func TestUpdateAgentGroup_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if err := r.UpdateAgentGroup(context.Background(), &AgentGroup{}); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestUpdateAgentGroup_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`UPDATE agent_groups`).WillReturnError(errors.New("boom"))
	if err := r.UpdateAgentGroup(context.Background(), &AgentGroup{ID: uuid.New()}); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// DeleteAgentGroup
// ============================================================================

func TestDeleteAgentGroup_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE agent_groups SET\s+is_active = FALSE`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`DELETE FROM route_assignments WHERE agent_group_id`).WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectCommit()
	if err := r.DeleteAgentGroup(context.Background(), uuid.New()); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteAgentGroup_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE agent_groups`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.DeleteAgentGroup(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected not-found")
	}
}

func TestDeleteAgentGroup_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if err := r.DeleteAgentGroup(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestDeleteAgentGroup_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE agent_groups`).WillReturnError(errors.New("boom"))
	if err := r.DeleteAgentGroup(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// AddAgentToGroup -- ON CONFLICT DO NOTHING + RETURNING (subtle: ErrNoRows
// on the RETURNING means "row already existed" -> production maps to nil)
// ============================================================================

func TestAddAgentToGroup_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO agent_group_members.*ON CONFLICT.*RETURNING id`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uuid.New()))
	if err := r.AddAgentToGroup(context.Background(), uuid.New(), "agent-1", nil); err != nil {
		t.Fatal(err)
	}
}

func TestAddAgentToGroup_AlreadyExistsNoOp(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	// ON CONFLICT DO NOTHING -> no row returned -> ErrNoRows -> success no-op.
	// Production logs "already in group" and returns nil. Pinning that contract
	// here so a refactor doesn't accidentally surface this as an error.
	mock.ExpectQuery(`INSERT INTO agent_group_members`).WillReturnError(sql.ErrNoRows)
	if err := r.AddAgentToGroup(context.Background(), uuid.New(), "agent-1", nil); err != nil {
		t.Fatalf("ErrNoRows must map to nil no-op success, got %v", err)
	}
}

func TestAddAgentToGroup_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if err := r.AddAgentToGroup(context.Background(), uuid.New(), "a", nil); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestAddAgentToGroup_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO agent_group_members`).WillReturnError(errors.New("boom"))
	if err := r.AddAgentToGroup(context.Background(), uuid.New(), "a", nil); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// RemoveAgentFromGroup
// ============================================================================

func TestRemoveAgentFromGroup_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	groupID := uuid.New()
	mock.ExpectExec(`DELETE FROM agent_group_members\s+WHERE agent_group_id = \$1 AND agent_id = \$2`).
		WithArgs(groupID, "agent-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.RemoveAgentFromGroup(context.Background(), groupID, "agent-1"); err != nil {
		t.Fatal(err)
	}
}

func TestRemoveAgentFromGroup_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectExec(`DELETE FROM agent_group_members`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.RemoveAgentFromGroup(context.Background(), uuid.New(), "x"); err == nil {
		t.Fatal("expected 'agent not found in group' error")
	}
}

func TestRemoveAgentFromGroup_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if err := r.RemoveAgentFromGroup(context.Background(), uuid.New(), "x"); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestRemoveAgentFromGroup_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectExec(`DELETE FROM agent_group_members`).WillReturnError(errors.New("boom"))
	if err := r.RemoveAgentFromGroup(context.Background(), uuid.New(), "x"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetGroupMembers
// ============================================================================

func TestGetGroupMembers_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	groupID := uuid.New()
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM agent_group_members\s+WHERE agent_group_id = \$1`).
		WithArgs(groupID).
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_group_id", "agent_id", "added_at", "added_by", "metadata"}).
			AddRow(uuid.New(), groupID, "agent-1", now, nil, []byte(`{"k":"v"}`)).
			AddRow(uuid.New(), groupID, "agent-2", now, nil, []byte("!!bad!!"))) // bad JSON -> logged, continues
	got, err := r.GetGroupMembers(context.Background(), groupID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].Metadata["k"] != "v" {
		t.Errorf("row0 metadata: %v", got[0].Metadata)
	}
}

func TestGetGroupMembers_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.GetGroupMembers(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestGetGroupMembers_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM agent_group_members`).WillReturnError(errors.New("boom"))
	if _, err := r.GetGroupMembers(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected error")
	}
}

func TestGetGroupMembers_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM agent_group_members`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uuid.New()))
	if _, err := r.GetGroupMembers(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// GetAgentGroups (inverse direction)
// ============================================================================

func TestGetAgentGroups_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM agent_groups ag\s+INNER JOIN agent_group_members.*WHERE agm.agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(agentGroupRow(uuid.New(), "edge"))
	got, err := r.GetAgentGroups(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].GroupName != "edge" {
		t.Errorf("got = %+v", got)
	}
}

func TestGetAgentGroups_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.GetAgentGroups(context.Background(), "a"); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestGetAgentGroups_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM agent_groups ag`).WillReturnError(errors.New("boom"))
	if _, err := r.GetAgentGroups(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestGetAgentGroups_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM agent_groups ag`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uuid.New()))
	if _, err := r.GetAgentGroups(context.Background(), "a"); err == nil {
		t.Fatal("expected scan error")
	}
}

package main

// Tests for routing_repository_assignments_crud.go: CreateRouteAssignment,
// GetRouteAssignmentByID, UpdateRouteAssignment.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

// assignmentColumns matches the SELECT * column order in GetRouteAssignmentByID.
var assignmentColumns = []string{
	"id", "route_template_id", "target_type", "agent_id", "agent_group_id",
	"override_gateway", "override_metric", "override_interface", "override_routing_table_id",
	"enabled", "created_at", "updated_at", "created_by", "updated_by", "metadata",
}

// ===== CreateRouteAssignment =====

func TestCreateRouteAssignment_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)

	tmplID := uuid.New()
	agentID := "agent-1"
	now := time.Now()
	mock.ExpectQuery(`INSERT INTO route_assignments`).
		WithArgs(
			sqlmock.AnyArg(), tmplID, "agent", &agentID, (*uuid.UUID)(nil),
			(*string)(nil), (*int)(nil), (*string)(nil), (*int)(nil),
			true, sqlmock.AnyArg(), sqlmock.AnyArg(),
			(*uuid.UUID)(nil), sqlmock.AnyArg(),
		).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(uuid.New(), now, now))

	a := &RouteAssignment{
		RouteTemplateID: tmplID,
		TargetType:      "agent",
		AgentID:         &agentID,
	}
	if err := r.CreateRouteAssignment(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	if a.ID == uuid.Nil {
		t.Error("expected ID to be assigned")
	}
	if !a.Enabled {
		t.Error("Enabled should default to true")
	}
	if a.Metadata == nil {
		t.Error("Metadata should be initialised when nil")
	}
}

func TestCreateRouteAssignment_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if err := r.CreateRouteAssignment(context.Background(), &RouteAssignment{}); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestCreateRouteAssignment_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO route_assignments`).
		WillReturnError(errors.New("constraint violation"))
	err := r.CreateRouteAssignment(context.Background(), &RouteAssignment{
		RouteTemplateID: uuid.New(),
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetRouteAssignmentByID =====

func TestGetRouteAssignmentByID_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	id := uuid.New()
	tmplID := uuid.New()
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM route_assignments\s+WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(sqlmock.NewRows(assignmentColumns).AddRow(
			id, tmplID, "agent", "agent-1", nil,
			nil, nil, nil, nil,
			true, now, now, nil, nil, []byte(`{"k":"v"}`),
		))
	got, err := r.GetRouteAssignmentByID(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != id || got.RouteTemplateID != tmplID {
		t.Errorf("mismatch: %+v", got)
	}
	if got.Metadata["k"] != "v" {
		t.Errorf("metadata not unmarshalled: %+v", got.Metadata)
	}
}

func TestGetRouteAssignmentByID_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM route_assignments`).
		WithArgs(id).
		WillReturnError(sql.ErrNoRows)
	_, err := r.GetRouteAssignmentByID(context.Background(), id)
	if err == nil || err.Error() != "route assignment not found" {
		t.Errorf("err = %v", err)
	}
}

func TestGetRouteAssignmentByID_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM route_assignments`).
		WithArgs(id).
		WillReturnError(errors.New("boom"))
	if _, err := r.GetRouteAssignmentByID(context.Background(), id); err == nil {
		t.Fatal("expected error")
	}
}

func TestGetRouteAssignmentByID_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.GetRouteAssignmentByID(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestGetRouteAssignmentByID_BadMetadataJSON(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	id := uuid.New()
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM route_assignments`).
		WithArgs(id).
		WillReturnRows(sqlmock.NewRows(assignmentColumns).AddRow(
			id, uuid.New(), "agent", "a", nil,
			nil, nil, nil, nil,
			true, now, now, nil, nil, []byte(`!!not json!!`),
		))
	if _, err := r.GetRouteAssignmentByID(context.Background(), id); err == nil {
		t.Fatal("expected unmarshal error")
	}
}

// ===== UpdateRouteAssignment =====

func TestUpdateRouteAssignment_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	id := uuid.New()
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`UPDATE route_assignments SET`).
		WithArgs(id, sqlmock.AnyArg(), "agent", sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
		).
		WillReturnRows(sqlmock.NewRows([]string{"updated_at"}).AddRow(now))

	a := &RouteAssignment{ID: id, RouteTemplateID: uuid.New(), TargetType: "agent"}
	if err := r.UpdateRouteAssignment(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	if a.UpdatedAt.IsZero() {
		t.Error("UpdatedAt should be set")
	}
}

func TestUpdateRouteAssignment_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`UPDATE route_assignments SET`).
		WillReturnError(sql.ErrNoRows)
	err := r.UpdateRouteAssignment(context.Background(), &RouteAssignment{ID: uuid.New()})
	if err == nil || err.Error() != "route assignment not found" {
		t.Errorf("err = %v", err)
	}
}

func TestUpdateRouteAssignment_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`UPDATE route_assignments SET`).
		WillReturnError(errors.New("boom"))
	if err := r.UpdateRouteAssignment(context.Background(), &RouteAssignment{ID: uuid.New()}); err == nil {
		t.Fatal("expected error")
	}
}

func TestUpdateRouteAssignment_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if err := r.UpdateRouteAssignment(context.Background(), &RouteAssignment{}); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

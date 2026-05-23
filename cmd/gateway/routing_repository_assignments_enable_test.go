package main

// Tests for routing_repository_assignments_enable.go: EnableRouteAssignment,
// DisableRouteAssignment, DeleteRouteAssignment.
//
// These methods reach the DB via r.connectionPool.GetDB(). We give the
// repository a ConnectionPoolManager whose currentDB is wired to the sqlmock
// instance directly (same-package access to unexported field).

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/hoep/privycs/pkg/testutil"
)

// newRoutingRepoForTest returns a RoutingRepository whose connectionPool.GetDB()
// returns the sqlmock-backed *sql.DB.
func newRoutingRepoForTest(t *testing.T) (*RoutingRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	pool := &ConnectionPoolManager{currentDB: db}
	return &RoutingRepository{connectionPool: pool}, mock
}

// ===== EnableRouteAssignment =====

func TestEnableRouteAssignment_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	id := uuid.New()
	mock.ExpectExec(`UPDATE route_assignments SET\s+enabled = TRUE`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.EnableRouteAssignment(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestEnableRouteAssignment_NoRows(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	id := uuid.New()
	mock.ExpectExec(`UPDATE route_assignments`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 0))
	err := r.EnableRouteAssignment(context.Background(), id)
	if err == nil || err.Error() != "route assignment not found" {
		t.Errorf("err = %v, want 'route assignment not found'", err)
	}
}

func TestEnableRouteAssignment_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	id := uuid.New()
	mock.ExpectExec(`UPDATE route_assignments`).
		WithArgs(id).
		WillReturnError(errors.New("connection lost"))
	if err := r.EnableRouteAssignment(context.Background(), id); err == nil {
		t.Fatal("expected error")
	}
}

func TestEnableRouteAssignment_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	err := r.EnableRouteAssignment(context.Background(), uuid.New())
	if err == nil {
		t.Fatal("nil DB should error")
	}
}

// ===== DisableRouteAssignment =====

func TestDisableRouteAssignment_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	id := uuid.New()
	mock.ExpectExec(`UPDATE route_assignments SET\s+enabled = FALSE`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.DisableRouteAssignment(context.Background(), id); err != nil {
		t.Fatal(err)
	}
}

func TestDisableRouteAssignment_NoRows(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	id := uuid.New()
	mock.ExpectExec(`UPDATE route_assignments`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 0))
	err := r.DisableRouteAssignment(context.Background(), id)
	if err == nil || err.Error() != "route assignment not found" {
		t.Errorf("err = %v", err)
	}
}

func TestDisableRouteAssignment_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	id := uuid.New()
	mock.ExpectExec(`UPDATE route_assignments`).
		WillReturnError(errors.New("boom"))
	_ = id
	if err := r.DisableRouteAssignment(context.Background(), id); err == nil {
		t.Fatal("expected error")
	}
}

func TestDisableRouteAssignment_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if err := r.DisableRouteAssignment(context.Background(), uuid.New()); err == nil {
		t.Fatal("nil DB should error")
	}
}

// ===== DeleteRouteAssignment =====

func TestDeleteRouteAssignment_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	id := uuid.New()
	mock.ExpectExec(`DELETE FROM route_assignments`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.DeleteRouteAssignment(context.Background(), id); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteRouteAssignment_NoRows(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	id := uuid.New()
	mock.ExpectExec(`DELETE FROM route_assignments`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 0))
	err := r.DeleteRouteAssignment(context.Background(), id)
	if err == nil || err.Error() != "route assignment not found" {
		t.Errorf("err = %v", err)
	}
}

func TestDeleteRouteAssignment_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectExec(`DELETE FROM route_assignments`).
		WillReturnError(errors.New("boom"))
	if err := r.DeleteRouteAssignment(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected error")
	}
}

func TestDeleteRouteAssignment_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if err := r.DeleteRouteAssignment(context.Background(), uuid.New()); err == nil {
		t.Fatal("nil DB should error")
	}
}

package main

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// ===== DeleteDNSConfig =====

func TestDNSRepo_DeleteConfig_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectExec(`DELETE FROM dns_configurations WHERE agent_id = \$1`).
		WithArgs("a-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.DeleteDNSConfig(context.Background(), "a-1"); err != nil {
		t.Fatal(err)
	}
}

func TestDNSRepo_DeleteConfig_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectExec(`DELETE FROM dns_configurations`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.DeleteDNSConfig(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestDNSRepo_DeleteConfig_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectExec(`DELETE FROM dns_configurations`).WillReturnError(errors.New("boom"))
	if err := r.DeleteDNSConfig(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateSyncStatus =====

func TestDNSRepo_UpdateSyncStatus_WithError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	errMsg := "timeout"
	mock.ExpectExec(`UPDATE dns_configurations SET sync_status = \$1.*last_sync_error = \$2`).
		WithArgs("failed", "timeout", "a-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.UpdateSyncStatus(context.Background(), "a-1", "failed", &errMsg); err != nil {
		t.Fatal(err)
	}
}

func TestDNSRepo_UpdateSyncStatus_WithoutError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectExec(`UPDATE dns_configurations SET sync_status = \$1.*last_sync_error = NULL`).
		WithArgs("synced", "a-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.UpdateSyncStatus(context.Background(), "a-1", "synced", nil); err != nil {
		t.Fatal(err)
	}
}

func TestDNSRepo_UpdateSyncStatus_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectExec(`UPDATE dns_configurations`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.UpdateSyncStatus(context.Background(), "a", "synced", nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestDNSRepo_UpdateSyncStatus_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectExec(`UPDATE dns_configurations`).WillReturnError(errors.New("boom"))
	if err := r.UpdateSyncStatus(context.Background(), "a", "synced", nil); err == nil {
		t.Fatal("expected error")
	}
}

// ===== MarkSync* (delegators) =====

func TestDNSRepo_MarkSyncStarted(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectExec(`UPDATE dns_configurations`).
		WithArgs("syncing", "a").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.MarkSyncStarted(context.Background(), "a"); err != nil {
		t.Fatal(err)
	}
}

func TestDNSRepo_MarkSyncCompleted(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectExec(`UPDATE dns_configurations`).
		WithArgs("synced", "a").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.MarkSyncCompleted(context.Background(), "a"); err != nil {
		t.Fatal(err)
	}
}

func TestDNSRepo_MarkSyncFailed(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectExec(`UPDATE dns_configurations`).
		WithArgs("failed", "boom", "a").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.MarkSyncFailed(context.Background(), "a", "boom"); err != nil {
		t.Fatal(err)
	}
}

// ===== Pure helpers =====

func TestGetBoolDefault(t *testing.T) {
	t.Parallel()
	if !getBoolDefault(nil, true) {
		t.Error("nil + default true should be true")
	}
	v := false
	if getBoolDefault(&v, true) {
		t.Error("explicit false should win over default true")
	}
}

func TestGetIntDefault(t *testing.T) {
	t.Parallel()
	if getIntDefault(nil, 42) != 42 {
		t.Error("default not applied")
	}
	v := 7
	if getIntDefault(&v, 42) != 7 {
		t.Error("explicit value not preserved")
	}
}

func TestGetStringDefault(t *testing.T) {
	t.Parallel()
	if getStringDefault(nil, "def") != "def" {
		t.Error("default not applied")
	}
	v := "set"
	if getStringDefault(&v, "def") != "set" {
		t.Error("explicit value not preserved")
	}
}

func TestAddOptionalBoolClause(t *testing.T) {
	t.Parallel()
	var clauses []string
	var args []interface{}
	v := true
	idx := addOptionalBoolClause(&v, "col", &clauses, &args, 5)
	if idx != 6 || len(clauses) != 1 || len(args) != 1 {
		t.Errorf("bad result: idx=%d clauses=%v args=%v", idx, clauses, args)
	}
	// nil leaves idx unchanged.
	clauses = nil
	args = nil
	idx = addOptionalBoolClause(nil, "col", &clauses, &args, 5)
	if idx != 5 || len(clauses) != 0 {
		t.Errorf("nil should be no-op")
	}
}

func TestAddOptionalIntClause(t *testing.T) {
	t.Parallel()
	var clauses []string
	var args []interface{}
	v := 7
	idx := addOptionalIntClause(&v, "col", &clauses, &args, 3)
	if idx != 4 || len(clauses) != 1 {
		t.Error("bad result")
	}
	idx = addOptionalIntClause(nil, "col", &clauses, &args, 4)
	if idx != 4 {
		t.Error("nil no-op")
	}
}

func TestAddOptionalStringClause(t *testing.T) {
	t.Parallel()
	var clauses []string
	var args []interface{}
	v := "x"
	idx := addOptionalStringClause(&v, "col", &clauses, &args, 1)
	if idx != 2 || len(clauses) != 1 {
		t.Error("bad result")
	}
}

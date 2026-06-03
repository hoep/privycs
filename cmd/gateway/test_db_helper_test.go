package main

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// newSQLMockDBManager returns a *DatabaseManager backed by a sqlmock database so
// that handler/repository code under test receives a non-nil *sql.DB. With no
// expectations registered, any query returns an error and the handlers respond
// with their documented error status (e.g. 500) instead of dereferencing a nil
// *sql.DB and panicking (SIGSEGV).
//
// Tests that need specific rows should register their own expectations on their
// own mock; this helper is for the common "exercise routing / param parsing /
// no-DB error path without a real database" case. Replaces the previous
// `&DatabaseManager{}` (empty, nil connection pool -> GetDB() returns nil ->
// panic at the first QueryContext) pattern.
func newSQLMockDBManager(t *testing.T) *DatabaseManager {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &DatabaseManager{
		connectionPool: &ConnectionPoolManager{currentDB: db},
	}
}

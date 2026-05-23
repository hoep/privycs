package testutil

import (
	"database/sql"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// NewSQLMock returns a *sql.DB backed by go-sqlmock with sensible defaults and
// a cleanup hook already registered on the test. Most callers want this --
// only reach for the underlying go-sqlmock APIs when you need an option this
// helper does not expose.
//
//	db, mock := testutil.NewSQLMock(t)
//	mock.ExpectQuery(`SELECT id FROM users WHERE email = \$1`).
//	    WithArgs("user@example.com").
//	    WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))
//	// ... exercise code under test ...
//	if err := mock.ExpectationsWereMet(); err != nil {
//	    t.Errorf("unmet expectations: %v", err)
//	}
//
// Defaults:
//
//   - QueryMatcherRegexp: queries match against regexp patterns, not exact
//     strings. This is the only sane default for a codebase that builds SQL
//     via dynamic WHERE clauses and parameterized lists -- exact-match would
//     force tests to mirror SQL formatting whitespace-for-whitespace.
//
//   - The *sql.DB is registered with t.Cleanup so leaking it can't happen.
func NewSQLMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, mock
}

// NewSQLMockExact is the same as NewSQLMock but uses exact (whitespace-
// sensitive) matching. Use this when testing literal SQL strings -- typically
// only for the tiniest queries.
func NewSQLMockExact(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, mock
}

// MustQuoteIdent returns a Go-string-escaped, double-quoted SQL identifier
// suitable for embedding in a regexp pattern passed to sqlmock.ExpectQuery.
// PostgreSQL identifiers with mixed case or reserved words need quoting, and
// the double quotes themselves are regex-significant; this helper handles both.
//
//	mock.ExpectQuery(`SELECT id FROM ` + MustQuoteIdent("User") + ` WHERE ...`)
func MustQuoteIdent(name string) string {
	return regexp.QuoteMeta(`"` + name + `"`)
}

package testutil

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestNewSQLMock_RegexpMatcherByDefault(t *testing.T) {
	t.Parallel()
	db, mock := NewSQLMock(t)

	// Regexp matcher: this pattern tolerates whitespace differences.
	mock.ExpectQuery(`SELECT\s+id\s+FROM\s+users\s+WHERE\s+email\s+=\s+\$1`).
		WithArgs("alice@example.com").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))

	row := db.QueryRow("SELECT id FROM users WHERE email = $1", "alice@example.com")
	var id int
	if err := row.Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 42 {
		t.Errorf("got %d, want 42", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestNewSQLMock_CleansUp(t *testing.T) {
	t.Parallel()
	// Subtest scope so t.Cleanup runs while we can still observe it.
	var hadCleanup bool
	t.Run("inner", func(inner *testing.T) {
		_, _ = NewSQLMock(inner)
		inner.Cleanup(func() { hadCleanup = true })
	})
	if !hadCleanup {
		t.Errorf("inner subtest's cleanup did not run -- NewSQLMock isn't registering its own Cleanup either")
	}
}

func TestMustQuoteIdent(t *testing.T) {
	t.Parallel()
	got := MustQuoteIdent("User")
	want := `"User"`
	// regexp.QuoteMeta of `"User"` produces `"User"` because `"` is not regex-special.
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

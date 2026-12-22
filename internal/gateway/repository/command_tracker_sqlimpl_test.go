package repository

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestCommandTrackerSQL_InsertCommand(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO commands`).WillReturnResult(sqlmock.NewResult(1, 1))

	vals := make([]interface{}, 17)
	for i := range vals {
		vals[i] = i
	}
	if err := NewCommandTrackerSQL(db).InsertCommand(context.Background(), vals...); err != nil {
		t.Fatalf("InsertCommand: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestCommandTrackerSQL_UpdateCommand(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)UPDATE commands SET\s+state = \$1.*WHERE id = \$11`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	vals := make([]interface{}, 11)
	for i := range vals {
		vals[i] = i
	}
	if err := NewCommandTrackerSQL(db).UpdateCommand(context.Background(), vals...); err != nil {
		t.Fatalf("UpdateCommand: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestCommandTrackerSQL_ListActiveCommandsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM commands\s+WHERE deleted_at IS NULL\s+AND state IN \('pending', 'acknowledged', 'executing'\).*LIMIT \$1`).
		WithArgs(100).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("c1"))

	rows, err := NewCommandTrackerSQL(db).ListActiveCommandsRows(context.Background(), 100)
	if err != nil {
		t.Fatalf("ListActiveCommandsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// The INSERT column list must name plain columns. 0.9.6.55 put
// COALESCE(initiated_by_user_id, ”) there; sqlmock's pattern accepted it and
// PostgreSQL rejected every tracked command.
func TestCommandTrackerSQL_InsertCommandPlainColumns(t *testing.T) {
	var got string
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherFunc(func(_, actual string) error {
		got = actual
		return nil
	})))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`INSERT`).WillReturnResult(sqlmock.NewResult(1, 1))
	vals := make([]interface{}, 17)
	for i := range vals {
		vals[i] = i
	}
	if err := NewCommandTrackerSQL(db).InsertCommand(context.Background(), vals...); err != nil {
		t.Fatalf("InsertCommand: %v", err)
	}
	cols := regexp.MustCompile(`(?s)INSERT INTO commands \((.*?)\) VALUES`).FindStringSubmatch(got)
	if cols == nil {
		t.Fatalf("no column list in %q", got)
	}
	if regexp.MustCompile(`[()]`).MatchString(cols[1]) {
		t.Fatalf("column list contains an expression: %s", cols[1])
	}
}

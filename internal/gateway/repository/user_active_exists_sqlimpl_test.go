package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestUserSQL_ActiveUserExists verifies the EXISTS check binds the user id and
// returns the boolean.
func TestUserSQL_ActiveUserExists(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM users WHERE id = \$1 AND is_active = true\)`).
		WithArgs("u-7").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	got, err := NewUserSQL(db).ActiveUserExists(context.Background(), "u-7")
	if err != nil {
		t.Fatalf("ActiveUserExists: %v", err)
	}
	if !got {
		t.Error("expected exists=true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestUserAvatarSQL_GetUserAvatarRow verifies the avatar read.
func TestUserAvatarSQL_GetUserAvatarRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT avatar, mime_type FROM users WHERE id = \$1`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"avatar", "mime_type"}).AddRow("data:...", "image/png"))

	var avatar, mime string
	if err := NewUserAvatarSQL(db).GetUserAvatarRow(context.Background(), "u1").Scan(&avatar, &mime); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if mime != "image/png" {
		t.Errorf("got %q", mime)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUserAvatarSQL_UpdateUserAvatar verifies the avatar update binds
// (id, avatar, mime, updatedAt) and returns a result.
func TestUserAvatarSQL_UpdateUserAvatar(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE users\s+SET avatar = \$2, mime_type = \$3, updated_at = \$4\s+WHERE id = \$1`).
		WithArgs("u1", "data:...", "image/png", "2026-06-02").
		WillReturnResult(sqlmock.NewResult(0, 1))

	res, err := NewUserAvatarSQL(db).UpdateUserAvatar(context.Background(), "u1", "data:...", "image/png", "2026-06-02")
	if err != nil {
		t.Fatalf("UpdateUserAvatar: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("rows affected = %d, want 1", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUserAvatarSQL_RemoveUserAvatar verifies the avatar clear binds
// (updatedAt, id).
func TestUserAvatarSQL_RemoveUserAvatar(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE users SET avatar = NULL, mime_type = NULL, updated_at = \$1 WHERE id = \$2`).
		WithArgs("2026-06-02", "u1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewUserAvatarSQL(db).RemoveUserAvatar(context.Background(), "2026-06-02", "u1"); err != nil {
		t.Fatalf("RemoveUserAvatar: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

package repository

import (
	"context"
	"database/sql"
)

// UserAvatarSQL is the production *sql.DB-backed UserAvatarRepository.
type UserAvatarSQL struct {
	db *sql.DB
}

// NewUserAvatarSQL returns a UserAvatarSQL bound to the given *sql.DB.
func NewUserAvatarSQL(db *sql.DB) *UserAvatarSQL {
	return &UserAvatarSQL{db: db}
}

// GetUserAvatarRow -- getAvatar. SQL preserved verbatim.
func (r *UserAvatarSQL) GetUserAvatarRow(ctx context.Context, userID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `SELECT avatar, mime_type FROM users WHERE id = $1`, userID)
}

// UpdateUserAvatar -- uploadAvatar. SQL preserved verbatim (4 values variadic).
func (r *UserAvatarSQL) UpdateUserAvatar(ctx context.Context, args ...interface{}) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
		UPDATE users
		SET avatar = $2, mime_type = $3, updated_at = $4
		WHERE id = $1
	`, args...)
}

// RemoveUserAvatar -- removeAvatar. SQL preserved verbatim (2 values variadic).
func (r *UserAvatarSQL) RemoveUserAvatar(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET avatar = NULL, mime_type = NULL, updated_at = $1 WHERE id = $2`, args...)
	return err
}

// EnsureUsersTable -- ensureUsersTable. SQL (DDL) preserved verbatim.
func (r *UserAvatarSQL) EnsureUsersTable(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS users (
			id VARCHAR(255) PRIMARY KEY,
			avatar TEXT,
			mime_type VARCHAR(100),
			first_name VARCHAR(255),
			last_name VARCHAR(255),
			email VARCHAR(255),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	return err
}

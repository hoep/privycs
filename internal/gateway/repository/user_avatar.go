package repository

import (
	"context"
	"database/sql"
)

// UserAvatarRepository abstracts SQL access for the user avatar API
// (cmd/gateway/user_avatar_api.go): the users.avatar read/update/clear and
// the lazy users-table bootstrap.
//
// Scope (Phase 2.82): the 4 inline-SQL sites in user_avatar_api.go.
type UserAvatarRepository interface {
	// GetUserAvatarRow returns (avatar, mime_type) for a user (Pattern-D).
	GetUserAvatarRow(ctx context.Context, userID string) *sql.Row
	// UpdateUserAvatar sets avatar + mime_type for a user; returns sql.Result
	// so the caller can 404 on no-match. Args order: (id, avatar, mimeType,
	// updatedAt).
	UpdateUserAvatar(ctx context.Context, args ...interface{}) (sql.Result, error)
	// RemoveUserAvatar clears a user's avatar columns. Args order:
	// (updatedAt, id).
	RemoveUserAvatar(ctx context.Context, args ...interface{}) error
	// EnsureUsersTable creates the users table if absent (lazy bootstrap DDL).
	EnsureUsersTable(ctx context.Context) error
}

package repositories

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
)

// SessionRepository defines interface for session management
type SessionRepository interface {
	// CreateSession creates a new user session
	CreateSession(ctx context.Context, session *entities.Session) error

	// GetSession retrieves session by ID
	GetSession(ctx context.Context, sessionID string) (*entities.Session, error)

	// UpdateSession updates existing session
	UpdateSession(ctx context.Context, session *entities.Session) error

	// DeleteSession removes session by ID
	DeleteSession(ctx context.Context, sessionID string) error

	// GetUserSessions retrieves all sessions for user
	GetUserSessions(ctx context.Context, userID string) ([]*entities.Session, error)

	// ExpireSessions marks sessions as expired
	ExpireSessions(ctx context.Context, userID string) error

	// CleanupExpiredSessions removes expired sessions
	CleanupExpiredSessions(ctx context.Context, before time.Time) error

	// ValidateSession checks if session is valid and active
	ValidateSession(ctx context.Context, sessionID string) (*entities.Session, error)
}

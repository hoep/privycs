package persistence

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
	"github.com/hoep/privycs/internal/api-gateway/domain/repositories"
)

// memorySessionRepository implements SessionRepository using in-memory storage
type memorySessionRepository struct {
	sessions map[string]*entities.Session
	mutex    sync.RWMutex
}

// NewMemorySessionRepository creates new in-memory session repository
func NewMemorySessionRepository() repositories.SessionRepository {
	return &memorySessionRepository{
		sessions: make(map[string]*entities.Session),
	}
}

// CreateSession creates a new user session
func (r *memorySessionRepository) CreateSession(ctx context.Context, session *entities.Session) error {
	if session.ID == "" {
		return fmt.Errorf("session ID cannot be empty")
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	// Check if session already exists
	if _, exists := r.sessions[session.ID]; exists {
		return fmt.Errorf("session already exists")
	}

	// Store session copy to avoid external modification
	sessionCopy := *session
	r.sessions[session.ID] = &sessionCopy

	return nil
}

// GetSession retrieves session by ID
func (r *memorySessionRepository) GetSession(ctx context.Context, sessionID string) (*entities.Session, error) {
	if sessionID == "" {
		return nil, fmt.Errorf("session ID cannot be empty")
	}

	r.mutex.RLock()
	defer r.mutex.RUnlock()

	session, exists := r.sessions[sessionID]
	if !exists {
		return nil, fmt.Errorf("session not found")
	}

	// Return copy to avoid external modification
	sessionCopy := *session
	return &sessionCopy, nil
}

// UpdateSession updates existing session
func (r *memorySessionRepository) UpdateSession(ctx context.Context, session *entities.Session) error {
	if session.ID == "" {
		return fmt.Errorf("session ID cannot be empty")
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	// Check if session exists
	if _, exists := r.sessions[session.ID]; !exists {
		return fmt.Errorf("session not found")
	}

	// Store session copy
	sessionCopy := *session
	r.sessions[session.ID] = &sessionCopy

	return nil
}

// DeleteSession removes session by ID
func (r *memorySessionRepository) DeleteSession(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return fmt.Errorf("session ID cannot be empty")
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	// Check if session exists
	if _, exists := r.sessions[sessionID]; !exists {
		return fmt.Errorf("session not found")
	}

	delete(r.sessions, sessionID)
	return nil
}

// GetUserSessions retrieves all sessions for user
func (r *memorySessionRepository) GetUserSessions(ctx context.Context, userID string) ([]*entities.Session, error) {
	if userID == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}

	r.mutex.RLock()
	defer r.mutex.RUnlock()

	var userSessions []*entities.Session

	for _, session := range r.sessions {
		if session.UserID == userID {
			// Add copy to avoid external modification
			sessionCopy := *session
			userSessions = append(userSessions, &sessionCopy)
		}
	}

	return userSessions, nil
}

// ExpireSessions marks sessions as expired
func (r *memorySessionRepository) ExpireSessions(ctx context.Context, userID string) error {
	if userID == "" {
		return fmt.Errorf("user ID cannot be empty")
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	for _, session := range r.sessions {
		if session.UserID == userID && session.Active {
			session.Active = false
			// Note: UpdatedAt field doesn't exist in entities.Session
		}
	}

	return nil
}

// CleanupExpiredSessions removes expired sessions
func (r *memorySessionRepository) CleanupExpiredSessions(ctx context.Context, before time.Time) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	for sessionID, session := range r.sessions {
		if session.ExpiresAt.Before(before) {
			delete(r.sessions, sessionID)
		}
	}

	return nil
}

// ValidateSession checks if session is valid and active
func (r *memorySessionRepository) ValidateSession(ctx context.Context, sessionID string) (*entities.Session, error) {
	if sessionID == "" {
		return nil, fmt.Errorf("session ID cannot be empty")
	}

	r.mutex.RLock()
	defer r.mutex.RUnlock()

	session, exists := r.sessions[sessionID]
	if !exists {
		return nil, fmt.Errorf("session not found")
	}

	if !session.IsValid() {
		return nil, fmt.Errorf("session is invalid or expired")
	}

	// Return copy
	sessionCopy := *session
	return &sessionCopy, nil
}

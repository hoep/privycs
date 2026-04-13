package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"time"
)

// CleanupExpiredSessions removes expired sessions from the database
func (as *AuthService) CleanupExpiredSessions(ctx context.Context) error {
	query := `
		DELETE FROM user_sessions
		WHERE expires_at < CURRENT_TIMESTAMP
		   OR refresh_expires_at < CURRENT_TIMESTAMP
	`

	result, err := as.getDB().ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to cleanup expired sessions: %w", err)
	}

	rowsAffected, raErr := result.RowsAffected()
	if raErr != nil {
		logger.Warning("Failed to get rows affected for session cleanup: %v", raErr)
	} else if rowsAffected > 0 {
		logger.Info("Cleaned up %d expired sessions", rowsAffected)
	}

	return nil
}

// GetUserSessions retrieves active sessions for a user
func (as *AuthService) GetUserSessions(ctx context.Context, userID string) ([]map[string]interface{}, error) {
	query := `
		SELECT id, ip_address, user_agent, created_at, last_activity, expires_at
		FROM user_sessions
		WHERE user_id = $1 AND revoked = false AND expires_at > CURRENT_TIMESTAMP
		ORDER BY last_activity DESC
	`

	rows, err := as.getDB().QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user sessions: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var sessions []map[string]interface{}

	for rows.Next() {
		var sessionID string
		var ipAddress sql.NullString
		var userAgent sql.NullString
		var createdAt, lastActivity, expiresAt time.Time

		err := rows.Scan(&sessionID, &ipAddress, &userAgent, &createdAt, &lastActivity, &expiresAt)
		if err != nil {
			continue
		}

		session := map[string]interface{}{
			"id":            sessionID,
			"ip_address":    ipAddress.String,
			"user_agent":    userAgent.String,
			"created_at":    createdAt,
			"last_activity": lastActivity,
			"expires_at":    expiresAt,
		}

		sessions = append(sessions, session)
	}

	return sessions, nil
}

// UpdateSessionActivity updates the last_activity timestamp for a session
func (as *AuthService) UpdateSessionActivity(ctx context.Context, sessionID string) error {
	query := `
		UPDATE user_sessions
		SET last_activity = CURRENT_TIMESTAMP
		WHERE (id::text = $1 OR session_token = $1) AND expires_at > CURRENT_TIMESTAMP
	`

	result, err := as.getDB().ExecContext(ctx, query, sessionID)
	if err != nil {
		return fmt.Errorf("failed to update session activity: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}

	if rowsAffected == 0 {
		// Session not found or expired
		return nil // Don't error, just silently fail
	}

	return nil
}

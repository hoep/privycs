package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// alterDatabaseUserPasswordOn executes ALTER USER on db.
func alterDatabaseUserPasswordOn(db *sql.DB, username, newPassword string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// PostgreSQL requires quoted password in ALTER USER - escape single quotes
	escapedPassword := strings.ReplaceAll(newPassword, "'", "''")

	// Validate username to prevent SQL injection (allow only alphanumeric and underscore)
	if !services.IsValidPostgreSQLIdentifier(username) {
		return fmt.Errorf("invalid username format: %s", username)
	}

	// Build the ALTER USER query with properly quoted password
	query := fmt.Sprintf("ALTER USER %s WITH PASSWORD '%s'", username, escapedPassword)

	_, err := db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("ALTER USER command failed: %w", err)
	}

	logger.Info("Successfully executed ALTER USER for %s", username)
	return nil
}

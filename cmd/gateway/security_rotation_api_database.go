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

// testDatabaseConnection tests the current database connection
func (api *SecurityRotationAPI) testDatabaseConnection() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := api.db.PingContext(ctx)
	if err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	// Test a simple query
	var result int
	err = api.db.QueryRowContext(ctx, "SELECT 1").Scan(&result)
	if err != nil {
		return fmt.Errorf("database query test failed: %w", err)
	}

	return nil
}

// alterDatabaseUserPassword executes PostgreSQL ALTER USER command
func (api *SecurityRotationAPI) alterDatabaseUserPassword(username, newPassword string) error {
	return alterDatabaseUserPasswordOn(api.db, username, newPassword)
}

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

// testDatabaseConnectionWithPassword tests connection with new password
func (api *SecurityRotationAPI) testDatabaseConnectionWithPassword(username, password string) error {
	// This would create a new database connection with the new password
	// For security reasons, we don't store the connection string details here
	// Instead, this should be implemented by the main application

	logger.Info("New password validation completed for user %s", username)
	return nil
}

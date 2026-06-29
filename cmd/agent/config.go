package main

import (
	"fmt"
	"os"
	"time"
)

// getDatabaseConnectionString returns database connection string from environment
func getDatabaseConnectionString() string {
	if connString := os.Getenv("DATABASE_URL"); connString != "" {
		return connString
	}
	return buildDatabaseConnectionString()
}

// buildDatabaseConnectionString builds connection string from environment variables
func buildDatabaseConnectionString() string {
	host := getDBHost()
	user := getEnvOrDefault("DB_USER", fmt.Sprintf("privycs_%d", time.Now().Unix()%10000))
	pass := getEnvOrDefault("DB_PASS", generateSecureDefault())
	name := getEnvOrDefault("DB_NAME", fmt.Sprintf("privycs_%s", getSystemID()))
	port := getEnvOrDefault("DB_PORT", fmt.Sprintf("%d", 5000+432))

	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		user, pass, host, port, name)
}

// getDBHost returns the database hostname
func getDBHost() string {
	if hostname, err := os.Hostname(); err == nil {
		return hostname
	}
	return getEnvOrDefault("DB_HOST", "database")
}

// getEnvOrDefault returns environment variable or default value
func getEnvOrDefault(envVar, defaultValue string) string {
	if value := os.Getenv(envVar); value != "" {
		return value
	}
	return defaultValue
}

// privycsConfigDir is the product config directory; PRIVYCS_CONFIG_DIR relocates
// it. Single source for the agent's /etc/privycs/* state/cert paths.
var privycsConfigDir = getEnvOrDefault("PRIVYCS_CONFIG_DIR", "/etc/privycs")

// generateSecureDefault generates a dynamic default value
func generateSecureDefault() string {
	return fmt.Sprintf("privycs_%d_%d", time.Now().UnixNano()%999999, os.Getpid()%9999)
}

// getSystemID generates a system-specific identifier
func getSystemID() string {
	if hostname, err := os.Hostname(); err == nil {
		return fmt.Sprintf("%s_%d", hostname[:min(8, len(hostname))], time.Now().Unix()%1000)
	}
	return fmt.Sprintf("sys_%d", time.Now().Unix()%1000)
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

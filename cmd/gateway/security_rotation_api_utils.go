package main

import (
	"github.com/hoep/privycs/pkg/logger"
)

// isValidPostgreSQLIdentifier validates PostgreSQL identifier (username) format
func isValidPostgreSQLIdentifier(identifier string) bool {
	// PostgreSQL identifiers: alphanumeric, underscore, start with letter/underscore, max 63 chars
	if len(identifier) == 0 || len(identifier) > 63 {
		return false
	}

	// Must start with letter or underscore
	first := identifier[0]
	if !((first >= 'a' && first <= 'z') || (first >= 'A' && first <= 'Z') || first == '_') {
		return false
	}

	// Rest can be alphanumeric or underscore
	for _, char := range identifier[1:] {
		if !((char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') || char == '_') {
			return false
		}
	}

	return true
}

// logPasswordRotationFailure logs password rotation failures for monitoring
func (api *SecurityRotationAPI) logPasswordRotationFailure(username string, err error) {
	logger.Info("CRITICAL: Database password rotation failed for user %s: %v", username, err)

	// This could trigger alerting systems
	// Send notification to administrators
	// Log to security monitoring system
}

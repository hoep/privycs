package main

import (
	"github.com/hoep/privycs/pkg/logger"
)

// isValidPostgreSQLIdentifier moved to internal/gateway/services.IsValidPostgreSQLIdentifier

// logPasswordRotationFailure logs password rotation failures for monitoring
func (api *SecurityRotationAPI) logPasswordRotationFailure(username string, err error) {
	logger.Info("CRITICAL: Database password rotation failed for user %s: %v", username, err)

	// This could trigger alerting systems
	// Send notification to administrators
	// Log to security monitoring system
}

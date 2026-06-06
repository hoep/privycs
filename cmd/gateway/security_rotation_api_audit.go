package main

import (
	"context"
	"encoding/json"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// auditLogSecurityChange logs security changes for compliance
func (api *SecurityRotationAPI) auditLogSecurityChange(operation, userID string, details map[string]interface{}) {
	auditEntry := map[string]interface{}{
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
		"operation":  operation,
		"user_id":    userID,
		"details":    details,
		"ip_address": "unknown", // This should be extracted from request
		"user_agent": "unknown", // This should be extracted from request
	}

	auditJSON, err := json.Marshal(auditEntry)
	if err != nil {
		logger.Error("Failed to marshal audit log entry: %v", err)
		return
	}

	logger.Info("AUDIT: %s", string(auditJSON))

	// Store audit log in database
	api.storeAuditLog(auditEntry)
}

// storeAuditLog stores audit logs in database for compliance
func (api *SecurityRotationAPI) storeAuditLog(auditEntry map[string]interface{}) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	auditJSON, _ := json.Marshal(auditEntry)

	err := repository.NewSecurityAuditSQL(api.db).InsertAuditLog(ctx,
		auditEntry["timestamp"],
		auditEntry["operation"],
		auditEntry["user_id"],
		string(auditJSON),
	)

	if err != nil {
		logger.Error("Failed to store audit log: %v", err)
	}
}

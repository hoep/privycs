package repositories

import (
	"context"
	"strings"
	"testing"
	"time"
)

// TestMockAuditLogRepository_DataAccessLogs tests data access logging functionality
func TestMockAuditLogRepository_DataAccessLogs(t *testing.T) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	userID := "user_123"
	accessedBy := "admin_456"

	// Test LogDataAccess
	metadata := map[string]interface{}{"table": "users", "query": "SELECT * FROM users"}
	err := repo.LogDataAccess(ctx, "database", accessedBy, "read", metadata)
	if err != nil {
		t.Errorf("Unexpected error logging data access: %v", err)
	}

	// Test LogDataExport
	dataTypes := []string{"user_profiles", "session_data"}
	err = repo.LogDataExport(ctx, userID, accessedBy, dataTypes)
	if err != nil {
		t.Errorf("Unexpected error logging data export: %v", err)
	}

	// Test LogDataImport
	err = repo.LogDataImport(ctx, accessedBy, 1000, "user_data")
	if err != nil {
		t.Errorf("Unexpected error logging data import: %v", err)
	}

	if repo.GetLogCount() != 3 {
		t.Errorf("Expected 3 logs, got %d", repo.GetLogCount())
	}
}

// TestMockAuditLogRepository_GDPRLogs tests GDPR compliance logging
func TestMockAuditLogRepository_GDPRLogs(t *testing.T) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	userID := "user_123"
	requestedBy := "admin_456"

	// Test LogGDPRAction
	err := repo.LogGDPRAction(ctx, userID, "data_export_requested", requestedBy)
	if err != nil {
		t.Errorf("Unexpected error logging GDPR action: %v", err)
	}

	// Test LogDataErasure
	err = repo.LogDataErasure(ctx, userID, requestedBy)
	if err != nil {
		t.Errorf("Unexpected error logging data erasure: %v", err)
	}

	// Test LogConsentUpdate - granted
	err = repo.LogConsentUpdate(ctx, userID, "marketing", true)
	if err != nil {
		t.Errorf("Unexpected error logging consent granted: %v", err)
	}

	// Test LogConsentUpdate - revoked
	err = repo.LogConsentUpdate(ctx, userID, "analytics", false)
	if err != nil {
		t.Errorf("Unexpected error logging consent revoked: %v", err)
	}

	if repo.GetLogCount() != 4 {
		t.Errorf("Expected 4 logs, got %d", repo.GetLogCount())
	}
}

// TestMockAuditLogRepository_ComplianceFeatures tests comprehensive compliance features
func TestMockAuditLogRepository_ComplianceFeatures(t *testing.T) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	userID := "user_compliance_test"

	// Create logs with different compliance requirements
	repo.LogUserCreation(ctx, userID, "admin", map[string]interface{}{"email": "test@example.com"})
	repo.LogGDPRAction(ctx, userID, "data_export", "user_request")
	repo.LogDataExport(ctx, userID, "admin", []string{"profile", "activity"})
	repo.LogSecurityEvent(ctx, userID, "data_breach", "Unauthorized access detected")

	// Test compliance report generation
	from := time.Now().Add(-1 * time.Hour)
	to := time.Now().Add(1 * time.Hour)

	gdprReport, err := repo.GetComplianceReport(ctx, "GDPR", from, to)
	if err != nil {
		t.Errorf("Unexpected error getting GDPR report: %v", err)
	}

	if gdprReport.DataSubjectRequests != 1 {
		t.Errorf("Expected 1 GDPR request, got %d", gdprReport.DataSubjectRequests)
	}
	if gdprReport.SecurityIncidents != 1 {
		t.Errorf("Expected 1 security incident, got %d", gdprReport.SecurityIncidents)
	}

	// Test audit trail for GDPR compliance
	userLogs, err := repo.GetUserAuditLogs(ctx, userID, 100)
	if err != nil {
		t.Errorf("Unexpected error getting user logs: %v", err)
	}

	gdprLogs := 0
	for _, log := range userLogs {
		for _, compliance := range log.Compliance {
			if compliance == "GDPR" {
				gdprLogs++
				break
			}
		}
	}

	if gdprLogs != 4 { // user.created, gdpr.data_export, data.exported, security.data_breach (GDPR Article 33)
		t.Errorf("Expected 4 GDPR-compliant logs, got %d", gdprLogs)
	}
}

// TestMockAuditLogRepository_Export tests audit log export functionality
func TestMockAuditLogRepository_Export(t *testing.T) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	// Create test logs
	repo.LogUserCreation(ctx, "user1", "admin", nil)
	repo.LogUserUpdate(ctx, "user1", "admin", nil, nil)

	// Test ExportAuditLogs
	filters := AuditLogFilters{
		UserID: "user1",
		Limit:  100,
	}
	exportData, err := repo.ExportAuditLogs(ctx, filters)
	if err != nil {
		t.Errorf("Unexpected error exporting audit logs: %v", err)
	}

	if len(exportData) == 0 {
		t.Error("Expected export data to be non-empty")
	}

	// Verify CSV format
	csvString := string(exportData)
	if !strings.Contains(csvString, "ID,Timestamp,UserID,Action,Resource,Result,Details") {
		t.Error("Expected CSV header in export data")
	}
	if !strings.Contains(csvString, "user.created") {
		t.Error("Expected user creation log in export data")
	}
}

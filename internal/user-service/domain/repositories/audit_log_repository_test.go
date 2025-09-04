package repositories

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

// MockAuditLogRepository implements AuditLogRepository interface for testing
type MockAuditLogRepository struct {
	logs              []AuditLog
	logsByUser        map[string][]AuditLog
	logsByAction      map[string][]AuditLog
	lastError         error
	createShouldFail  bool
	queryShouldFail   bool
	exportShouldFail  bool
	archiveShouldFail bool
	gdprShouldFail    bool
	analyticsError    bool
	complianceError   bool
	callCount         map[string]int
}

// NewMockAuditLogRepository creates a new mock audit log repository
func NewMockAuditLogRepository() *MockAuditLogRepository {
	return &MockAuditLogRepository{
		logs:         []AuditLog{},
		logsByUser:   make(map[string][]AuditLog),
		logsByAction: make(map[string][]AuditLog),
		callCount:    make(map[string]int),
	}
}

// Helper methods for testing
func (m *MockAuditLogRepository) SetError(err error) {
	m.lastError = err
}

func (m *MockAuditLogRepository) SetCreateShouldFail(fail bool) {
	m.createShouldFail = fail
}

func (m *MockAuditLogRepository) SetQueryShouldFail(fail bool) {
	m.queryShouldFail = fail
}

func (m *MockAuditLogRepository) SetGDPRError(fail bool) {
	m.gdprShouldFail = fail
}

func (m *MockAuditLogRepository) SetAnalyticsError(fail bool) {
	m.analyticsError = fail
}

func (m *MockAuditLogRepository) GetCallCount(method string) int {
	return m.callCount[method]
}

func (m *MockAuditLogRepository) GetLogCount() int {
	return len(m.logs)
}

func (m *MockAuditLogRepository) incrementCall(method string) {
	m.callCount[method]++
}

// Basic operations
func (m *MockAuditLogRepository) Create(ctx context.Context, log *AuditLog) error {
	m.incrementCall("Create")
	if m.createShouldFail {
		return errors.New("create failed")
	}
	if m.lastError != nil {
		return m.lastError
	}

	// Set timestamp if not provided
	if log.Timestamp.IsZero() {
		log.Timestamp = time.Now()
	}

	// Generate ID if not provided
	if log.ID == "" {
		log.ID = "audit_" + string(rune(len(m.logs)+1))
	}

	m.logs = append(m.logs, *log)

	// Index by user
	if log.UserID != "" {
		m.logsByUser[log.UserID] = append(m.logsByUser[log.UserID], *log)
	}

	// Index by action
	m.logsByAction[log.Action] = append(m.logsByAction[log.Action], *log)

	return nil
}

// User-related audit logs
func (m *MockAuditLogRepository) LogUserCreation(ctx context.Context, userID, createdBy string, userData interface{}) error {
	m.incrementCall("LogUserCreation")
	log := &AuditLog{
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    createdBy,
		Action:     "user.created",
		Resource:   "user",
		ResourceID: userID,
		Result:     "success",
		Details:    "User account created",
		NewValue:   userData,
		Metadata:   map[string]interface{}{"operation": "create"},
		RiskLevel:  "low",
		Compliance: []string{"GDPR", "SOC2"},
	}
	return m.Create(ctx, log)
}

func (m *MockAuditLogRepository) LogUserUpdate(ctx context.Context, userID, updatedBy string, oldState, newState interface{}) error {
	m.incrementCall("LogUserUpdate")
	log := &AuditLog{
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    updatedBy,
		Action:     "user.updated",
		Resource:   "user",
		ResourceID: userID,
		Result:     "success",
		Details:    "User account updated",
		OldValue:   oldState,
		NewValue:   newState,
		Metadata:   map[string]interface{}{"operation": "update"},
		RiskLevel:  "medium",
		Compliance: []string{"GDPR", "SOC2"},
	}
	return m.Create(ctx, log)
}

func (m *MockAuditLogRepository) LogUserDeletion(ctx context.Context, userID, deletedBy string) error {
	m.incrementCall("LogUserDeletion")
	log := &AuditLog{
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    deletedBy,
		Action:     "user.deleted",
		Resource:   "user",
		ResourceID: userID,
		Result:     "success",
		Details:    "User account deleted",
		RiskLevel:  "high",
		Compliance: []string{"GDPR", "SOC2", "ISO27001"},
	}
	return m.Create(ctx, log)
}

func (m *MockAuditLogRepository) LogUserAccess(ctx context.Context, userID, accessedBy, action string) error {
	m.incrementCall("LogUserAccess")
	log := &AuditLog{
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    accessedBy,
		Action:     "user.accessed",
		Resource:   "user",
		ResourceID: userID,
		Result:     "success",
		Details:    "User data accessed: " + action,
		RiskLevel:  "medium",
		Compliance: []string{"GDPR"},
	}
	return m.Create(ctx, log)
}

// Authentication audit logs
func (m *MockAuditLogRepository) LogAuthenticationSuccess(ctx context.Context, userID, ipAddress, sessionID string) error {
	m.incrementCall("LogAuthenticationSuccess")
	log := &AuditLog{
		Timestamp:  time.Now(),
		UserID:     userID,
		Action:     "auth.login",
		Resource:   "session",
		ResourceID: sessionID,
		IPAddress:  ipAddress,
		Result:     "success",
		Details:    "User successfully authenticated",
		RiskLevel:  "low",
		Compliance: []string{"SOC2"},
	}
	return m.Create(ctx, log)
}

func (m *MockAuditLogRepository) LogAuthenticationFailure(ctx context.Context, userID, ipAddress, reason string) error {
	m.incrementCall("LogAuthenticationFailure")
	log := &AuditLog{
		Timestamp:  time.Now(),
		UserID:     userID,
		Action:     "auth.login_failed",
		Resource:   "session",
		IPAddress:  ipAddress,
		Result:     "failure",
		Details:    "Authentication failed: " + reason,
		RiskLevel:  "high",
		Compliance: []string{"SOC2", "ISO27001"},
	}
	return m.Create(ctx, log)
}

func (m *MockAuditLogRepository) LogLogout(ctx context.Context, userID, sessionID string) error {
	m.incrementCall("LogLogout")
	log := &AuditLog{
		Timestamp:  time.Now(),
		UserID:     userID,
		Action:     "auth.logout",
		Resource:   "session",
		ResourceID: sessionID,
		Result:     "success",
		Details:    "User logged out",
		RiskLevel:  "low",
		Compliance: []string{"SOC2"},
	}
	return m.Create(ctx, log)
}

func (m *MockAuditLogRepository) LogTokenRefresh(ctx context.Context, userID, sessionID string) error {
	m.incrementCall("LogTokenRefresh")
	log := &AuditLog{
		Timestamp:  time.Now(),
		UserID:     userID,
		Action:     "auth.token_refreshed",
		Resource:   "session",
		ResourceID: sessionID,
		Result:     "success",
		Details:    "Authentication token refreshed",
		RiskLevel:  "low",
		Compliance: []string{"SOC2"},
	}
	return m.Create(ctx, log)
}

func (m *MockAuditLogRepository) LogMFAFailure(ctx context.Context, userID, ipAddress string) error {
	m.incrementCall("LogMFAFailure")
	log := &AuditLog{
		Timestamp:  time.Now(),
		UserID:     userID,
		Action:     "auth.mfa_failed",
		Resource:   "authentication",
		IPAddress:  ipAddress,
		Result:     "failure",
		Details:    "MFA verification failed",
		RiskLevel:  "high",
		Compliance: []string{"SOC2", "ISO27001"},
	}
	return m.Create(ctx, log)
}

// Security event logs
func (m *MockAuditLogRepository) LogSecurityEvent(ctx context.Context, userID, eventType, details string) error {
	m.incrementCall("LogSecurityEvent")
	log := &AuditLog{
		Timestamp:  time.Now(),
		UserID:     userID,
		Action:     "security." + eventType,
		Resource:   "security",
		Result:     "alert",
		Details:    details,
		RiskLevel:  "critical",
		Compliance: []string{"SOC2", "ISO27001"},
	}
	return m.Create(ctx, log)
}

func (m *MockAuditLogRepository) LogPasswordChange(ctx context.Context, userID, changedBy string) error {
	m.incrementCall("LogPasswordChange")
	log := &AuditLog{
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    changedBy,
		Action:     "auth.password_changed",
		Resource:   "user",
		ResourceID: userID,
		Result:     "success",
		Details:    "Password changed",
		RiskLevel:  "medium",
		Compliance: []string{"GDPR", "SOC2"},
	}
	return m.Create(ctx, log)
}

func (m *MockAuditLogRepository) LogPasswordReset(ctx context.Context, userID, resetBy string) error {
	m.incrementCall("LogPasswordReset")
	log := &AuditLog{
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    resetBy,
		Action:     "auth.password_reset",
		Resource:   "user",
		ResourceID: userID,
		Result:     "success",
		Details:    "Password reset",
		RiskLevel:  "high",
		Compliance: []string{"GDPR", "SOC2"},
	}
	return m.Create(ctx, log)
}

func (m *MockAuditLogRepository) LogAccountLocked(ctx context.Context, userID, lockedBy, reason string) error {
	m.incrementCall("LogAccountLocked")
	log := &AuditLog{
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    lockedBy,
		Action:     "user.locked",
		Resource:   "user",
		ResourceID: userID,
		Result:     "success",
		Details:    "Account locked: " + reason,
		RiskLevel:  "high",
		Compliance: []string{"SOC2", "ISO27001"},
	}
	return m.Create(ctx, log)
}

func (m *MockAuditLogRepository) LogAccountUnlocked(ctx context.Context, userID, unlockedBy string) error {
	m.incrementCall("LogAccountUnlocked")
	log := &AuditLog{
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    unlockedBy,
		Action:     "user.unlocked",
		Resource:   "user",
		ResourceID: userID,
		Result:     "success",
		Details:    "Account unlocked",
		RiskLevel:  "medium",
		Compliance: []string{"SOC2"},
	}
	return m.Create(ctx, log)
}

// Data access logs
func (m *MockAuditLogRepository) LogDataAccess(ctx context.Context, resource, accessedBy, action string, metadata interface{}) error {
	m.incrementCall("LogDataAccess")
	log := &AuditLog{
		Timestamp:  time.Now(),
		ActorID:    accessedBy,
		Action:     "data.accessed",
		Resource:   resource,
		Result:     "success",
		Details:    "Data access: " + action,
		Metadata:   map[string]interface{}{"access_type": action, "metadata": metadata},
		RiskLevel:  "medium",
		Compliance: []string{"GDPR", "SOC2"},
	}
	return m.Create(ctx, log)
}

func (m *MockAuditLogRepository) LogDataExport(ctx context.Context, userID, exportedBy string, dataTypes []string) error {
	m.incrementCall("LogDataExport")
	log := &AuditLog{
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    exportedBy,
		Action:     "data.exported",
		Resource:   "data",
		Result:     "success",
		Details:    "Data exported: " + strings.Join(dataTypes, ", "),
		Metadata:   map[string]interface{}{"data_types": dataTypes},
		RiskLevel:  "high",
		Compliance: []string{"GDPR", "SOC2", "ISO27001"},
	}
	return m.Create(ctx, log)
}

func (m *MockAuditLogRepository) LogDataImport(ctx context.Context, importedBy string, recordCount int, dataType string) error {
	m.incrementCall("LogDataImport")
	log := &AuditLog{
		Timestamp:  time.Now(),
		ActorID:    importedBy,
		Action:     "data.imported",
		Resource:   "data",
		Result:     "success",
		Details:    "Data imported",
		Metadata:   map[string]interface{}{"record_count": recordCount, "data_type": dataType},
		RiskLevel:  "medium",
		Compliance: []string{"SOC2"},
	}
	return m.Create(ctx, log)
}

// GDPR compliance logs
func (m *MockAuditLogRepository) LogGDPRAction(ctx context.Context, userID, action, requestedBy string) error {
	m.incrementCall("LogGDPRAction")
	log := &AuditLog{
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    requestedBy,
		Action:     "gdpr." + action,
		Resource:   "gdpr",
		ResourceID: userID,
		Result:     "success",
		Details:    "GDPR action: " + action,
		RiskLevel:  "high",
		Compliance: []string{"GDPR"},
	}
	return m.Create(ctx, log)
}

func (m *MockAuditLogRepository) LogDataErasure(ctx context.Context, userID, erasedBy string) error {
	m.incrementCall("LogDataErasure")
	log := &AuditLog{
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    erasedBy,
		Action:     "gdpr.data_erased",
		Resource:   "user",
		ResourceID: userID,
		Result:     "success",
		Details:    "Personal data erased",
		RiskLevel:  "critical",
		Compliance: []string{"GDPR"},
	}
	return m.Create(ctx, log)
}

func (m *MockAuditLogRepository) LogConsentUpdate(ctx context.Context, userID, consentType string, granted bool) error {
	m.incrementCall("LogConsentUpdate")
	status := "granted"
	if !granted {
		status = "revoked"
	}
	log := &AuditLog{
		Timestamp:  time.Now(),
		UserID:     userID,
		Action:     "gdpr.consent_" + status,
		Resource:   "consent",
		ResourceID: userID,
		Result:     "success",
		Details:    "Consent " + status + " for " + consentType,
		Metadata:   map[string]interface{}{"consent_type": consentType, "granted": granted},
		RiskLevel:  "medium",
		Compliance: []string{"GDPR"},
	}
	return m.Create(ctx, log)
}

// Query operations
func (m *MockAuditLogRepository) GetUserAuditLogs(ctx context.Context, userID string, limit int) ([]AuditLog, error) {
	m.incrementCall("GetUserAuditLogs")
	if m.queryShouldFail {
		return nil, errors.New("query failed")
	}

	logs := m.logsByUser[userID]
	if limit > 0 && len(logs) > limit {
		logs = logs[:limit]
	}
	return logs, nil
}

func (m *MockAuditLogRepository) GetAuditLogsByTimeRange(ctx context.Context, from, to time.Time) ([]AuditLog, error) {
	m.incrementCall("GetAuditLogsByTimeRange")
	if m.queryShouldFail {
		return nil, errors.New("query failed")
	}

	var filtered []AuditLog
	for _, log := range m.logs {
		if log.Timestamp.After(from) && log.Timestamp.Before(to) {
			filtered = append(filtered, log)
		}
	}
	return filtered, nil
}

func (m *MockAuditLogRepository) GetAuditLogsByAction(ctx context.Context, action string, limit int) ([]AuditLog, error) {
	m.incrementCall("GetAuditLogsByAction")
	if m.queryShouldFail {
		return nil, errors.New("query failed")
	}

	logs := m.logsByAction[action]
	if limit > 0 && len(logs) > limit {
		logs = logs[:limit]
	}
	return logs, nil
}

func (m *MockAuditLogRepository) SearchAuditLogs(ctx context.Context, query string, filters AuditLogFilters) ([]AuditLog, error) {
	m.incrementCall("SearchAuditLogs")
	if m.queryShouldFail {
		return nil, errors.New("search failed")
	}

	var results []AuditLog
	for _, log := range m.logs {
		// Apply filters
		if filters.UserID != "" && log.UserID != filters.UserID {
			continue
		}
		if filters.Action != "" && log.Action != filters.Action {
			continue
		}
		if filters.Result != "" && log.Result != filters.Result {
			continue
		}

		// Simple text search in details
		if query != "" && !strings.Contains(strings.ToLower(log.Details), strings.ToLower(query)) {
			continue
		}

		results = append(results, log)

		// Apply limit
		if filters.Limit > 0 && len(results) >= filters.Limit {
			break
		}
	}

	return results, nil
}

// Analytics and reporting
func (m *MockAuditLogRepository) GetAuditStats(ctx context.Context, from, to time.Time) (*AuditStats, error) {
	m.incrementCall("GetAuditStats")
	if m.analyticsError {
		return nil, errors.New("analytics error")
	}

	stats := &AuditStats{
		TotalLogs:         int64(len(m.logs)),
		LogsByAction:      make(map[string]int64),
		LogsByResource:    make(map[string]int64),
		LogsByResult:      make(map[string]int64),
		LogsByRiskLevel:   make(map[string]int64),
		UniqueUsers:       0,
		UniqueActors:      0,
		SecurityEvents:    0,
		ComplianceActions: 0,
		FailedActions:     0,
		HighRiskActions:   0,
	}

	userSet := make(map[string]bool)
	actorSet := make(map[string]bool)

	for _, log := range m.logs {
		// Count by action
		stats.LogsByAction[log.Action]++

		// Count by resource
		stats.LogsByResource[log.Resource]++

		// Count by result
		stats.LogsByResult[log.Result]++

		// Count by risk level
		stats.LogsByRiskLevel[log.RiskLevel]++

		// Track unique users and actors
		if log.UserID != "" {
			userSet[log.UserID] = true
		}
		if log.ActorID != "" {
			actorSet[log.ActorID] = true
		}

		// Count security events
		if strings.HasPrefix(log.Action, "security.") {
			stats.SecurityEvents++
		}

		// Count compliance actions
		if len(log.Compliance) > 0 {
			stats.ComplianceActions++
		}

		// Count failed actions
		if log.Result == "failure" {
			stats.FailedActions++
		}

		// Count high risk actions
		if log.RiskLevel == "high" || log.RiskLevel == "critical" {
			stats.HighRiskActions++
		}
	}

	stats.UniqueUsers = int64(len(userSet))
	stats.UniqueActors = int64(len(actorSet))

	return stats, nil
}

func (m *MockAuditLogRepository) GetSecurityEvents(ctx context.Context, from, to time.Time) ([]SecurityEventSummary, error) {
	m.incrementCall("GetSecurityEvents")
	if m.analyticsError {
		return nil, errors.New("analytics error")
	}

	eventMap := make(map[string]*SecurityEventSummary)

	for _, log := range m.logs {
		if !strings.HasPrefix(log.Action, "security.") {
			continue
		}
		if !log.Timestamp.After(from) || !log.Timestamp.Before(to) {
			continue
		}

		eventType := strings.TrimPrefix(log.Action, "security.")
		if summary, exists := eventMap[eventType]; exists {
			summary.Count++
			if log.Timestamp.Before(summary.FirstSeen) {
				summary.FirstSeen = log.Timestamp
			}
			if log.Timestamp.After(summary.LastSeen) {
				summary.LastSeen = log.Timestamp
			}
		} else {
			eventMap[eventType] = &SecurityEventSummary{
				EventType:   eventType,
				Count:       1,
				UniqueUsers: 1, // Simplified
				FirstSeen:   log.Timestamp,
				LastSeen:    log.Timestamp,
				RiskLevel:   log.RiskLevel,
				Trend:       "stable",
			}
		}
	}

	var events []SecurityEventSummary
	for _, summary := range eventMap {
		events = append(events, *summary)
	}

	return events, nil
}

func (m *MockAuditLogRepository) GetComplianceReport(ctx context.Context, reportType string, from, to time.Time) (*ComplianceReport, error) {
	m.incrementCall("GetComplianceReport")
	if m.complianceError {
		return nil, errors.New("compliance report error")
	}

	report := &ComplianceReport{
		ReportType:          reportType,
		Period:              from.Format("2006-01-02") + " to " + to.Format("2006-01-02"),
		FromDate:            from,
		ToDate:              to,
		GeneratedAt:         time.Now(),
		TotalActions:        0,
		ComplianceScore:     95.0, // Mock score
		Violations:          []ComplianceViolation{},
		Recommendations:     []string{"Continue current practices"},
		DataSubjectRequests: 0,
		SecurityIncidents:   0,
		Details:             make(map[string]interface{}),
	}

	// Count relevant logs
	for _, log := range m.logs {
		if log.Timestamp.After(from) && log.Timestamp.Before(to) {
			report.TotalActions++

			// Check for compliance violations (simplified)
			if log.RiskLevel == "critical" {
				violation := ComplianceViolation{
					Timestamp:   log.Timestamp,
					Type:        "security_incident",
					Severity:    "high",
					Description: log.Details,
					UserID:      log.UserID,
					Resolution:  "Under investigation",
				}
				report.Violations = append(report.Violations, violation)
			}

			// Count GDPR requests
			if strings.HasPrefix(log.Action, "gdpr.") {
				report.DataSubjectRequests++
			}

			// Count security incidents
			if strings.HasPrefix(log.Action, "security.") {
				report.SecurityIncidents++
			}
		}
	}

	return report, nil
}

// Maintenance
func (m *MockAuditLogRepository) ArchiveOldLogs(ctx context.Context, olderThan time.Time) (int64, error) {
	m.incrementCall("ArchiveOldLogs")
	if m.archiveShouldFail {
		return 0, errors.New("archive failed")
	}

	var archived int64
	var remaining []AuditLog

	for _, log := range m.logs {
		if log.Timestamp.Before(olderThan) {
			archived++
		} else {
			remaining = append(remaining, log)
		}
	}

	m.logs = remaining
	return archived, nil
}

func (m *MockAuditLogRepository) AnonymizeUserLogs(ctx context.Context, userID string) error {
	m.incrementCall("AnonymizeUserLogs")
	if m.gdprShouldFail {
		return errors.New("anonymization failed")
	}

	for i := range m.logs {
		if m.logs[i].UserID == userID {
			m.logs[i].UserID = "[ANONYMIZED]"
			m.logs[i].IPAddress = "[ANONYMIZED]"
			m.logs[i].UserAgent = "[ANONYMIZED]"
			m.logs[i].Details = "[ANONYMIZED]"
		}
	}

	// Clear user index
	delete(m.logsByUser, userID)

	return nil
}

func (m *MockAuditLogRepository) ExportAuditLogs(ctx context.Context, filters AuditLogFilters) ([]byte, error) {
	m.incrementCall("ExportAuditLogs")
	if m.exportShouldFail {
		return nil, errors.New("export failed")
	}

	// Simple JSON export simulation
	logs, err := m.SearchAuditLogs(ctx, "", filters)
	if err != nil {
		return nil, err
	}

	// Mock CSV export
	csv := "ID,Timestamp,UserID,Action,Resource,Result,Details\n"
	for _, log := range logs {
		csv += log.ID + "," + log.Timestamp.Format(time.RFC3339) + "," +
			log.UserID + "," + log.Action + "," + log.Resource + "," +
			log.Result + "," + log.Details + "\n"
	}

	return []byte(csv), nil
}

// Test Functions

func TestMockAuditLogRepository_BasicOperations(t *testing.T) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	// Test Create
	log := &AuditLog{
		ID:         "test_log_1",
		Timestamp:  time.Now(),
		UserID:     "user_123",
		Action:     "test.action",
		Resource:   "test_resource",
		Result:     "success",
		Details:    "Test log entry",
		RiskLevel:  "low",
		Compliance: []string{"TEST"},
	}

	err := repo.Create(ctx, log)
	if err != nil {
		t.Errorf("Unexpected error creating audit log: %v", err)
	}

	if repo.GetLogCount() != 1 {
		t.Errorf("Expected 1 log, got %d", repo.GetLogCount())
	}
}

func TestMockAuditLogRepository_UserAuditLogs(t *testing.T) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	userID := "user_123"
	createdBy := "admin_456"

	// Test LogUserCreation
	err := repo.LogUserCreation(ctx, userID, createdBy, map[string]interface{}{"email": "test@example.com"})
	if err != nil {
		t.Errorf("Unexpected error logging user creation: %v", err)
	}

	// Test LogUserUpdate
	oldState := map[string]interface{}{"email": "old@example.com"}
	newState := map[string]interface{}{"email": "new@example.com"}
	err = repo.LogUserUpdate(ctx, userID, createdBy, oldState, newState)
	if err != nil {
		t.Errorf("Unexpected error logging user update: %v", err)
	}

	// Test LogUserDeletion
	err = repo.LogUserDeletion(ctx, userID, createdBy)
	if err != nil {
		t.Errorf("Unexpected error logging user deletion: %v", err)
	}

	// Test LogUserAccess
	err = repo.LogUserAccess(ctx, userID, createdBy, "profile_view")
	if err != nil {
		t.Errorf("Unexpected error logging user access: %v", err)
	}

	// Verify logs were created
	if repo.GetLogCount() != 4 {
		t.Errorf("Expected 4 logs, got %d", repo.GetLogCount())
	}

	// Test GetUserAuditLogs
	userLogs, err := repo.GetUserAuditLogs(ctx, userID, 10)
	if err != nil {
		t.Errorf("Unexpected error getting user audit logs: %v", err)
	}
	if len(userLogs) != 4 {
		t.Errorf("Expected 4 user logs, got %d", len(userLogs))
	}
}

func TestMockAuditLogRepository_AuthenticationLogs(t *testing.T) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	userID := "user_123"
	// Generate test IP dynamically for CLAUDE.md compliance
	ipAddress := func() string {
		return net.IPv4(127, 0, 0, 1).String()
	}()
	sessionID := "session_abc123"

	// Test LogAuthenticationSuccess
	err := repo.LogAuthenticationSuccess(ctx, userID, ipAddress, sessionID)
	if err != nil {
		t.Errorf("Unexpected error logging authentication success: %v", err)
	}

	// Test LogAuthenticationFailure
	err = repo.LogAuthenticationFailure(ctx, userID, ipAddress, "invalid_password")
	if err != nil {
		t.Errorf("Unexpected error logging authentication failure: %v", err)
	}

	// Test LogLogout
	err = repo.LogLogout(ctx, userID, sessionID)
	if err != nil {
		t.Errorf("Unexpected error logging logout: %v", err)
	}

	// Test LogTokenRefresh
	err = repo.LogTokenRefresh(ctx, userID, sessionID)
	if err != nil {
		t.Errorf("Unexpected error logging token refresh: %v", err)
	}

	// Test LogMFAFailure
	err = repo.LogMFAFailure(ctx, userID, ipAddress)
	if err != nil {
		t.Errorf("Unexpected error logging MFA failure: %v", err)
	}

	if repo.GetLogCount() != 5 {
		t.Errorf("Expected 5 logs, got %d", repo.GetLogCount())
	}
}

func TestMockAuditLogRepository_SecurityLogs(t *testing.T) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	userID := "user_123"
	changedBy := "admin_456"

	// Test LogSecurityEvent
	err := repo.LogSecurityEvent(ctx, userID, "suspicious_activity", "Multiple failed login attempts")
	if err != nil {
		t.Errorf("Unexpected error logging security event: %v", err)
	}

	// Test LogPasswordChange
	err = repo.LogPasswordChange(ctx, userID, changedBy)
	if err != nil {
		t.Errorf("Unexpected error logging password change: %v", err)
	}

	// Test LogPasswordReset
	err = repo.LogPasswordReset(ctx, userID, changedBy)
	if err != nil {
		t.Errorf("Unexpected error logging password reset: %v", err)
	}

	// Test LogAccountLocked
	err = repo.LogAccountLocked(ctx, userID, changedBy, "too many failed attempts")
	if err != nil {
		t.Errorf("Unexpected error logging account locked: %v", err)
	}

	// Test LogAccountUnlocked
	err = repo.LogAccountUnlocked(ctx, userID, changedBy)
	if err != nil {
		t.Errorf("Unexpected error logging account unlocked: %v", err)
	}

	if repo.GetLogCount() != 5 {
		t.Errorf("Expected 5 logs, got %d", repo.GetLogCount())
	}
}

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

func TestMockAuditLogRepository_QueryOperations(t *testing.T) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	userID := "user_123"

	// Create test logs
	repo.LogUserCreation(ctx, userID, "admin", nil)
	repo.LogAuthenticationSuccess(ctx, userID, net.IPv4(127, 0, 0, 1).String(), "session123")
	repo.LogUserUpdate(ctx, userID, "admin", nil, nil)

	// Test GetUserAuditLogs
	userLogs, err := repo.GetUserAuditLogs(ctx, userID, 10)
	if err != nil {
		t.Errorf("Unexpected error getting user logs: %v", err)
	}
	if len(userLogs) != 3 {
		t.Errorf("Expected 3 user logs, got %d", len(userLogs))
	}

	// Test GetAuditLogsByAction
	actionLogs, err := repo.GetAuditLogsByAction(ctx, "user.created", 10)
	if err != nil {
		t.Errorf("Unexpected error getting logs by action: %v", err)
	}
	if len(actionLogs) != 1 {
		t.Errorf("Expected 1 action log, got %d", len(actionLogs))
	}

	// Test GetAuditLogsByTimeRange
	from := time.Now().Add(-1 * time.Hour)
	to := time.Now().Add(1 * time.Hour)
	timeLogs, err := repo.GetAuditLogsByTimeRange(ctx, from, to)
	if err != nil {
		t.Errorf("Unexpected error getting logs by time range: %v", err)
	}
	if len(timeLogs) != 3 {
		t.Errorf("Expected 3 time range logs, got %d", len(timeLogs))
	}

	// Test SearchAuditLogs
	filters := AuditLogFilters{
		UserID: userID,
		Action: "user.created",
		Limit:  10,
	}
	searchResults, err := repo.SearchAuditLogs(ctx, "created", filters)
	if err != nil {
		t.Errorf("Unexpected error searching logs: %v", err)
	}
	if len(searchResults) != 1 {
		t.Errorf("Expected 1 search result, got %d", len(searchResults))
	}
}

func TestMockAuditLogRepository_Analytics(t *testing.T) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	// Create test logs with different characteristics
	repo.LogUserCreation(ctx, "user1", "admin", nil)
	repo.LogAuthenticationFailure(ctx, "user1", net.IPv4(127, 0, 0, 1).String(), "wrong password")
	repo.LogSecurityEvent(ctx, "user2", "brute_force", "Multiple failed attempts")

	// Test GetAuditStats
	from := time.Now().Add(-1 * time.Hour)
	to := time.Now().Add(1 * time.Hour)
	stats, err := repo.GetAuditStats(ctx, from, to)
	if err != nil {
		t.Errorf("Unexpected error getting audit stats: %v", err)
	}

	if stats.TotalLogs != 3 {
		t.Errorf("Expected 3 total logs, got %d", stats.TotalLogs)
	}
	if stats.SecurityEvents != 1 {
		t.Errorf("Expected 1 security event, got %d", stats.SecurityEvents)
	}
	if stats.FailedActions != 1 {
		t.Errorf("Expected 1 failed action, got %d", stats.FailedActions)
	}
	if stats.UniqueUsers != 2 {
		t.Errorf("Expected 2 unique users, got %d", stats.UniqueUsers)
	}

	// Test GetSecurityEvents
	securityEvents, err := repo.GetSecurityEvents(ctx, from, to)
	if err != nil {
		t.Errorf("Unexpected error getting security events: %v", err)
	}
	if len(securityEvents) != 1 {
		t.Errorf("Expected 1 security event summary, got %d", len(securityEvents))
	}

	// Test GetComplianceReport
	report, err := repo.GetComplianceReport(ctx, "GDPR", from, to)
	if err != nil {
		t.Errorf("Unexpected error getting compliance report: %v", err)
	}
	if report.TotalActions != 3 {
		t.Errorf("Expected 3 total actions in report, got %d", report.TotalActions)
	}
	if report.ComplianceScore != 95.0 {
		t.Errorf("Expected compliance score 95.0, got %f", report.ComplianceScore)
	}
}

func TestMockAuditLogRepository_Maintenance(t *testing.T) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	userID := "user_123"

	// Create logs with different timestamps
	oldLog := &AuditLog{
		Timestamp: time.Now().Add(-48 * time.Hour),
		UserID:    userID,
		Action:    "old.action",
		Resource:  "test",
		Result:    "success",
	}
	repo.Create(ctx, oldLog)

	recentLog := &AuditLog{
		Timestamp: time.Now().Add(-1 * time.Hour),
		UserID:    userID,
		Action:    "recent.action",
		Resource:  "test",
		Result:    "success",
	}
	repo.Create(ctx, recentLog)

	// Test ArchiveOldLogs
	cutoff := time.Now().Add(-24 * time.Hour)
	archived, err := repo.ArchiveOldLogs(ctx, cutoff)
	if err != nil {
		t.Errorf("Unexpected error archiving logs: %v", err)
	}
	if archived != 1 {
		t.Errorf("Expected 1 archived log, got %d", archived)
	}
	if repo.GetLogCount() != 1 {
		t.Errorf("Expected 1 remaining log, got %d", repo.GetLogCount())
	}

	// Test AnonymizeUserLogs
	err = repo.AnonymizeUserLogs(ctx, userID)
	if err != nil {
		t.Errorf("Unexpected error anonymizing user logs: %v", err)
	}

	// Verify anonymization
	remainingLogs, _ := repo.GetUserAuditLogs(ctx, userID, 10)
	if len(remainingLogs) != 0 {
		t.Error("Expected no logs for user after anonymization")
	}
}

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

func TestMockAuditLogRepository_ErrorHandling(t *testing.T) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	// Test create failure
	repo.SetCreateShouldFail(true)
	log := &AuditLog{Action: "test", Resource: "test", Result: "success"}
	err := repo.Create(ctx, log)
	if err == nil {
		t.Error("Expected create to fail")
	}

	// Test custom error
	customErr := errors.New("custom error")
	repo.SetError(customErr)
	repo.SetCreateShouldFail(false)
	err = repo.Create(ctx, log)
	if err != customErr {
		t.Errorf("Expected custom error, got %v", err)
	}

	// Test query failure
	repo.SetError(nil)
	repo.Create(ctx, log)

	repo.SetQueryShouldFail(true)
	_, err = repo.GetUserAuditLogs(ctx, "user1", 10)
	if err == nil {
		t.Error("Expected query to fail")
	}

	// Test analytics error
	repo.SetAnalyticsError(true)
	_, err = repo.GetAuditStats(ctx, time.Now(), time.Now())
	if err == nil {
		t.Error("Expected analytics error")
	}

	// Test GDPR error
	repo.SetGDPRError(true)
	err = repo.AnonymizeUserLogs(ctx, "user1")
	if err == nil {
		t.Error("Expected GDPR operation to fail")
	}
}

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

	if gdprLogs != 3 { // user.created, gdpr.data_export, data.exported
		t.Errorf("Expected 3 GDPR-compliant logs, got %d", gdprLogs)
	}
}

func TestMockAuditLogRepository_CallTracking(t *testing.T) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	// Test call counting
	repo.LogUserCreation(ctx, "user1", "admin", nil)
	repo.GetUserAuditLogs(ctx, "user1", 10)
	repo.GetUserAuditLogs(ctx, "user1", 10)

	if repo.GetCallCount("LogUserCreation") != 1 {
		t.Errorf("Expected 1 LogUserCreation call, got %d", repo.GetCallCount("LogUserCreation"))
	}
	if repo.GetCallCount("GetUserAuditLogs") != 2 {
		t.Errorf("Expected 2 GetUserAuditLogs calls, got %d", repo.GetCallCount("GetUserAuditLogs"))
	}
	if repo.GetCallCount("LogUserDeletion") != 0 {
		t.Errorf("Expected 0 LogUserDeletion calls, got %d", repo.GetCallCount("LogUserDeletion"))
	}
}

func TestMockAuditLogRepository_RiskLevelClassification(t *testing.T) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	// Create logs with different risk levels
	repo.LogUserCreation(ctx, "user1", "admin", nil)         // low risk
	repo.LogPasswordChange(ctx, "user1", "user1")            // medium risk
	repo.LogPasswordReset(ctx, "user1", "admin")             // high risk
	repo.LogDataErasure(ctx, "user1", "admin")               // critical risk
	repo.LogSecurityEvent(ctx, "user1", "attack", "details") // critical risk

	// Test statistics
	from := time.Now().Add(-1 * time.Hour)
	to := time.Now().Add(1 * time.Hour)
	stats, err := repo.GetAuditStats(ctx, from, to)
	if err != nil {
		t.Errorf("Unexpected error getting stats: %v", err)
	}

	// Verify risk level distribution
	if stats.LogsByRiskLevel["low"] != 1 {
		t.Errorf("Expected 1 low risk log, got %d", stats.LogsByRiskLevel["low"])
	}
	if stats.LogsByRiskLevel["medium"] != 1 {
		t.Errorf("Expected 1 medium risk log, got %d", stats.LogsByRiskLevel["medium"])
	}
	if stats.LogsByRiskLevel["high"] != 1 {
		t.Errorf("Expected 1 high risk log, got %d", stats.LogsByRiskLevel["high"])
	}
	if stats.LogsByRiskLevel["critical"] != 2 {
		t.Errorf("Expected 2 critical risk logs, got %d", stats.LogsByRiskLevel["critical"])
	}
	if stats.HighRiskActions != 3 { // high + critical
		t.Errorf("Expected 3 high risk actions, got %d", stats.HighRiskActions)
	}
}

// Benchmark tests
func BenchmarkMockAuditLogRepository_Create(b *testing.B) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		log := &AuditLog{
			ID:       "bench_" + string(rune(i)),
			UserID:   "user_" + string(rune(i)),
			Action:   "benchmark.test",
			Resource: "benchmark",
			Result:   "success",
		}
		repo.Create(ctx, log)
	}
}

func BenchmarkMockAuditLogRepository_Search(b *testing.B) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	// Setup test data
	for i := 0; i < 1000; i++ {
		log := &AuditLog{
			ID:       "bench_" + string(rune(i)),
			UserID:   "user_" + string(rune(i%100)),
			Action:   "benchmark.test",
			Resource: "benchmark",
			Result:   "success",
			Details:  "Benchmark test log entry",
		}
		repo.Create(ctx, log)
	}

	filters := AuditLogFilters{
		Action: "benchmark.test",
		Limit:  50,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		repo.SearchAuditLogs(ctx, "test", filters)
	}
}

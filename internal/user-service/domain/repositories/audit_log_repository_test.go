package repositories

import (
	"context"
	"encoding/csv"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// MockAuditLogRepository is an in-memory implementation of AuditLogRepository for testing
type MockAuditLogRepository struct {
	mu       sync.RWMutex
	logs     []AuditLog
	archived []AuditLog
}

// NewMockAuditLogRepository creates a new instance of MockAuditLogRepository
func NewMockAuditLogRepository() *MockAuditLogRepository {
	return &MockAuditLogRepository{
		logs:     make([]AuditLog, 0),
		archived: make([]AuditLog, 0),
	}
}

// GetLogCount returns the current number of logs (for testing)
func (m *MockAuditLogRepository) GetLogCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.logs)
}

// Create creates a new audit log entry
func (m *MockAuditLogRepository) Create(ctx context.Context, log *AuditLog) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if log.ID == "" {
		log.ID = uuid.New().String()
	}
	if log.Timestamp.IsZero() {
		log.Timestamp = time.Now()
	}

	m.logs = append(m.logs, *log)
	return nil
}

// LogUserCreation logs user creation events
func (m *MockAuditLogRepository) LogUserCreation(ctx context.Context, userID, createdBy string, userData interface{}) error {
	log := &AuditLog{
		ID:         uuid.New().String(),
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    createdBy,
		Action:     "user.created",
		Resource:   "user",
		ResourceID: userID,
		Result:     "success",
		Details:    "User account created",
		NewValue:   userData,
		RiskLevel:  "low",
		Compliance: []string{"GDPR", "SOC2"},
	}
	return m.Create(ctx, log)
}

// LogUserUpdate logs user update events
func (m *MockAuditLogRepository) LogUserUpdate(ctx context.Context, userID, updatedBy string, oldState, newState interface{}) error {
	log := &AuditLog{
		ID:         uuid.New().String(),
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
		RiskLevel:  "low",
		Compliance: []string{"GDPR", "SOC2"},
	}
	return m.Create(ctx, log)
}

// LogUserDeletion logs user deletion events
func (m *MockAuditLogRepository) LogUserDeletion(ctx context.Context, userID, deletedBy string) error {
	log := &AuditLog{
		ID:         uuid.New().String(),
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    deletedBy,
		Action:     "user.deleted",
		Resource:   "user",
		ResourceID: userID,
		Result:     "success",
		Details:    "User account deleted",
		RiskLevel:  "high",
		Compliance: []string{"GDPR"},
	}
	return m.Create(ctx, log)
}

// LogUserAccess logs user access events
func (m *MockAuditLogRepository) LogUserAccess(ctx context.Context, userID, accessedBy, action string) error {
	log := &AuditLog{
		ID:         uuid.New().String(),
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    accessedBy,
		Action:     "user.accessed",
		Resource:   "user",
		ResourceID: userID,
		Result:     "success",
		Details:    fmt.Sprintf("User accessed for action: %s", action),
		RiskLevel:  "low",
		Compliance: []string{"GDPR"},
	}
	return m.Create(ctx, log)
}

// LogAuthenticationSuccess logs successful authentication
func (m *MockAuditLogRepository) LogAuthenticationSuccess(ctx context.Context, userID, ipAddress, sessionID string) error {
	log := &AuditLog{
		ID:         uuid.New().String(),
		Timestamp:  time.Now(),
		UserID:     userID,
		Action:     "auth.success",
		Resource:   "authentication",
		ResourceID: sessionID,
		IPAddress:  ipAddress,
		Result:     "success",
		Details:    "Authentication successful",
		RiskLevel:  "low",
		Compliance: []string{"SOC2", "ISO27001"},
	}
	return m.Create(ctx, log)
}

// LogAuthenticationFailure logs failed authentication attempts
func (m *MockAuditLogRepository) LogAuthenticationFailure(ctx context.Context, userID, ipAddress, reason string) error {
	log := &AuditLog{
		ID:         uuid.New().String(),
		Timestamp:  time.Now(),
		UserID:     userID,
		Action:     "auth.failed",
		Resource:   "authentication",
		IPAddress:  ipAddress,
		Result:     "failure",
		Details:    fmt.Sprintf("Authentication failed: %s", reason),
		RiskLevel:  "medium",
		Compliance: []string{"SOC2", "ISO27001"},
	}
	return m.Create(ctx, log)
}

// LogLogout logs user logout events
func (m *MockAuditLogRepository) LogLogout(ctx context.Context, userID, sessionID string) error {
	log := &AuditLog{
		ID:         uuid.New().String(),
		Timestamp:  time.Now(),
		UserID:     userID,
		Action:     "auth.logout",
		Resource:   "authentication",
		ResourceID: sessionID,
		Result:     "success",
		Details:    "User logged out",
		RiskLevel:  "low",
		Compliance: []string{"SOC2"},
	}
	return m.Create(ctx, log)
}

// LogTokenRefresh logs token refresh events
func (m *MockAuditLogRepository) LogTokenRefresh(ctx context.Context, userID, sessionID string) error {
	log := &AuditLog{
		ID:         uuid.New().String(),
		Timestamp:  time.Now(),
		UserID:     userID,
		Action:     "auth.token_refresh",
		Resource:   "authentication",
		ResourceID: sessionID,
		Result:     "success",
		Details:    "Token refreshed",
		RiskLevel:  "low",
		Compliance: []string{"SOC2"},
	}
	return m.Create(ctx, log)
}

// LogMFAFailure logs MFA failure events
func (m *MockAuditLogRepository) LogMFAFailure(ctx context.Context, userID, ipAddress string) error {
	log := &AuditLog{
		ID:         uuid.New().String(),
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

// LogSecurityEvent logs security events
func (m *MockAuditLogRepository) LogSecurityEvent(ctx context.Context, userID, eventType, details string) error {
	log := &AuditLog{
		ID:         uuid.New().String(),
		Timestamp:  time.Now(),
		UserID:     userID,
		Action:     fmt.Sprintf("security.%s", eventType),
		Resource:   "security",
		Result:     "detected",
		Details:    details,
		RiskLevel:  "critical",
		Compliance: []string{"SOC2", "ISO27001", "GDPR"},
	}
	return m.Create(ctx, log)
}

// LogPasswordChange logs password change events
func (m *MockAuditLogRepository) LogPasswordChange(ctx context.Context, userID, changedBy string) error {
	log := &AuditLog{
		ID:         uuid.New().String(),
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    changedBy,
		Action:     "security.password_changed",
		Resource:   "user",
		ResourceID: userID,
		Result:     "success",
		Details:    "Password changed",
		RiskLevel:  "medium",
		Compliance: []string{"SOC2", "ISO27001"},
	}
	return m.Create(ctx, log)
}

// LogPasswordReset logs password reset events
func (m *MockAuditLogRepository) LogPasswordReset(ctx context.Context, userID, resetBy string) error {
	log := &AuditLog{
		ID:         uuid.New().String(),
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    resetBy,
		Action:     "security.password_reset",
		Resource:   "user",
		ResourceID: userID,
		Result:     "success",
		Details:    "Password reset",
		RiskLevel:  "high",
		Compliance: []string{"SOC2", "ISO27001"},
	}
	return m.Create(ctx, log)
}

// LogAccountLocked logs account lock events
func (m *MockAuditLogRepository) LogAccountLocked(ctx context.Context, userID, lockedBy, reason string) error {
	log := &AuditLog{
		ID:         uuid.New().String(),
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    lockedBy,
		Action:     "security.account_locked",
		Resource:   "user",
		ResourceID: userID,
		Result:     "success",
		Details:    fmt.Sprintf("Account locked: %s", reason),
		RiskLevel:  "high",
		Compliance: []string{"SOC2", "ISO27001"},
	}
	return m.Create(ctx, log)
}

// LogAccountUnlocked logs account unlock events
func (m *MockAuditLogRepository) LogAccountUnlocked(ctx context.Context, userID, unlockedBy string) error {
	log := &AuditLog{
		ID:         uuid.New().String(),
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    unlockedBy,
		Action:     "security.account_unlocked",
		Resource:   "user",
		ResourceID: userID,
		Result:     "success",
		Details:    "Account unlocked",
		RiskLevel:  "medium",
		Compliance: []string{"SOC2", "ISO27001"},
	}
	return m.Create(ctx, log)
}

// LogDataAccess logs data access events
func (m *MockAuditLogRepository) LogDataAccess(ctx context.Context, resource, accessedBy, action string, metadata interface{}) error {
	log := &AuditLog{
		ID:         uuid.New().String(),
		Timestamp:  time.Now(),
		ActorID:    accessedBy,
		Action:     fmt.Sprintf("data.%s", action),
		Resource:   resource,
		Result:     "success",
		Details:    fmt.Sprintf("Data accessed: %s", action),
		Metadata:   metadata.(map[string]interface{}),
		RiskLevel:  "low",
		Compliance: []string{"GDPR", "SOC2"},
	}
	return m.Create(ctx, log)
}

// LogDataExport logs data export events
func (m *MockAuditLogRepository) LogDataExport(ctx context.Context, userID, exportedBy string, dataTypes []string) error {
	log := &AuditLog{
		ID:         uuid.New().String(),
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    exportedBy,
		Action:     "data.exported",
		Resource:   "data",
		Result:     "success",
		Details:    fmt.Sprintf("Data exported: %v", dataTypes),
		RiskLevel:  "medium",
		Compliance: []string{"GDPR", "SOC2"},
		Metadata: map[string]interface{}{
			"data_types": dataTypes,
		},
	}
	return m.Create(ctx, log)
}

// LogDataImport logs data import events
func (m *MockAuditLogRepository) LogDataImport(ctx context.Context, importedBy string, recordCount int, dataType string) error {
	log := &AuditLog{
		ID:         uuid.New().String(),
		Timestamp:  time.Now(),
		ActorID:    importedBy,
		Action:     "data.imported",
		Resource:   "data",
		Result:     "success",
		Details:    fmt.Sprintf("Data imported: %d records of type %s", recordCount, dataType),
		RiskLevel:  "medium",
		Compliance: []string{"GDPR", "SOC2"},
		Metadata: map[string]interface{}{
			"record_count": recordCount,
			"data_type":    dataType,
		},
	}
	return m.Create(ctx, log)
}

// LogGDPRAction logs GDPR-related actions
func (m *MockAuditLogRepository) LogGDPRAction(ctx context.Context, userID, action, requestedBy string) error {
	log := &AuditLog{
		ID:         uuid.New().String(),
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    requestedBy,
		Action:     fmt.Sprintf("gdpr.%s", action),
		Resource:   "gdpr",
		ResourceID: userID,
		Result:     "success",
		Details:    fmt.Sprintf("GDPR action: %s", action),
		RiskLevel:  "high",
		Compliance: []string{"GDPR"},
	}
	return m.Create(ctx, log)
}

// LogDataErasure logs data erasure events
func (m *MockAuditLogRepository) LogDataErasure(ctx context.Context, userID, erasedBy string) error {
	log := &AuditLog{
		ID:         uuid.New().String(),
		Timestamp:  time.Now(),
		UserID:     userID,
		ActorID:    erasedBy,
		Action:     "gdpr.data_erased",
		Resource:   "user",
		ResourceID: userID,
		Result:     "success",
		Details:    "User data erased per GDPR request",
		RiskLevel:  "critical",
		Compliance: []string{"GDPR"},
	}
	return m.Create(ctx, log)
}

// LogConsentUpdate logs consent update events
func (m *MockAuditLogRepository) LogConsentUpdate(ctx context.Context, userID, consentType string, granted bool) error {
	action := "revoked"
	if granted {
		action = "granted"
	}

	log := &AuditLog{
		ID:         uuid.New().String(),
		Timestamp:  time.Now(),
		UserID:     userID,
		Action:     fmt.Sprintf("gdpr.consent_%s", action),
		Resource:   "consent",
		ResourceID: consentType,
		Result:     "success",
		Details:    fmt.Sprintf("Consent %s for %s", action, consentType),
		RiskLevel:  "low",
		Compliance: []string{"GDPR"},
		Metadata: map[string]interface{}{
			"consent_type": consentType,
			"granted":      granted,
		},
	}
	return m.Create(ctx, log)
}

// GetUserAuditLogs retrieves audit logs for a specific user
func (m *MockAuditLogRepository) GetUserAuditLogs(ctx context.Context, userID string, limit int) ([]AuditLog, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]AuditLog, 0)
	for _, log := range m.logs {
		if log.UserID == userID {
			result = append(result, log)
			if len(result) >= limit {
				break
			}
		}
	}
	return result, nil
}

// GetAuditLogsByTimeRange retrieves audit logs within a time range
func (m *MockAuditLogRepository) GetAuditLogsByTimeRange(ctx context.Context, from, to time.Time) ([]AuditLog, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]AuditLog, 0)
	for _, log := range m.logs {
		if (log.Timestamp.After(from) || log.Timestamp.Equal(from)) &&
			(log.Timestamp.Before(to) || log.Timestamp.Equal(to)) {
			result = append(result, log)
		}
	}
	return result, nil
}

// GetAuditLogsByAction retrieves audit logs by action type
func (m *MockAuditLogRepository) GetAuditLogsByAction(ctx context.Context, action string, limit int) ([]AuditLog, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]AuditLog, 0)
	for _, log := range m.logs {
		if log.Action == action {
			result = append(result, log)
			if len(result) >= limit {
				break
			}
		}
	}
	return result, nil
}

// SearchAuditLogs searches audit logs based on query and filters
func (m *MockAuditLogRepository) SearchAuditLogs(ctx context.Context, query string, filters AuditLogFilters) ([]AuditLog, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]AuditLog, 0)
	for _, log := range m.logs {
		// Apply filters
		if filters.UserID != "" && log.UserID != filters.UserID {
			continue
		}
		if filters.Action != "" && log.Action != filters.Action {
			continue
		}
		if filters.Resource != "" && log.Resource != filters.Resource {
			continue
		}

		// Apply search query
		if query != "" {
			queryLower := strings.ToLower(query)
			if !strings.Contains(strings.ToLower(log.Action), queryLower) &&
				!strings.Contains(strings.ToLower(log.Details), queryLower) {
				continue
			}
		}

		result = append(result, log)
		if filters.Limit > 0 && len(result) >= filters.Limit {
			break
		}
	}
	return result, nil
}

// GetAuditStats retrieves audit statistics
func (m *MockAuditLogRepository) GetAuditStats(ctx context.Context, from, to time.Time) (*AuditStats, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stats := &AuditStats{
		LogsByAction:    make(map[string]int64),
		LogsByResource:  make(map[string]int64),
		LogsByResult:    make(map[string]int64),
		LogsByRiskLevel: make(map[string]int64),
	}

	uniqueUsers := make(map[string]bool)
	uniqueActors := make(map[string]bool)

	for _, log := range m.logs {
		if (log.Timestamp.After(from) || log.Timestamp.Equal(from)) &&
			(log.Timestamp.Before(to) || log.Timestamp.Equal(to)) {

			stats.TotalLogs++
			stats.LogsByAction[log.Action]++
			stats.LogsByResource[log.Resource]++
			stats.LogsByResult[log.Result]++
			stats.LogsByRiskLevel[log.RiskLevel]++

			if log.UserID != "" {
				uniqueUsers[log.UserID] = true
			}
			if log.ActorID != "" {
				uniqueActors[log.ActorID] = true
			}

			if strings.HasPrefix(log.Action, "security.") {
				stats.SecurityEvents++
			}

			for _, compliance := range log.Compliance {
				if compliance == "GDPR" {
					stats.ComplianceActions++
					break
				}
			}

			if log.Result == "failure" || log.Result == "failed" {
				stats.FailedActions++
			}

			if log.RiskLevel == "high" || log.RiskLevel == "critical" {
				stats.HighRiskActions++
			}
		}
	}

	stats.UniqueUsers = int64(len(uniqueUsers))
	stats.UniqueActors = int64(len(uniqueActors))

	return stats, nil
}

// GetSecurityEvents retrieves security event summaries
func (m *MockAuditLogRepository) GetSecurityEvents(ctx context.Context, from, to time.Time) ([]SecurityEventSummary, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	events := make(map[string]*SecurityEventSummary)

	for _, log := range m.logs {
		if !strings.HasPrefix(log.Action, "security.") {
			continue
		}

		if (log.Timestamp.After(from) || log.Timestamp.Equal(from)) &&
			(log.Timestamp.Before(to) || log.Timestamp.Equal(to)) {

			eventType := log.Action

			if summary, exists := events[eventType]; exists {
				summary.Count++
				if log.Timestamp.Before(summary.FirstSeen) {
					summary.FirstSeen = log.Timestamp
				}
				if log.Timestamp.After(summary.LastSeen) {
					summary.LastSeen = log.Timestamp
				}
			} else {
				events[eventType] = &SecurityEventSummary{
					EventType:   eventType,
					Count:       1,
					UniqueUsers: 1,
					FirstSeen:   log.Timestamp,
					LastSeen:    log.Timestamp,
					RiskLevel:   log.RiskLevel,
					Trend:       "stable",
				}
			}
		}
	}

	result := make([]SecurityEventSummary, 0, len(events))
	for _, summary := range events {
		result = append(result, *summary)
	}

	return result, nil
}

// GetComplianceReport generates a compliance report
func (m *MockAuditLogRepository) GetComplianceReport(ctx context.Context, reportType string, from, to time.Time) (*ComplianceReport, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	report := &ComplianceReport{
		ReportType:      reportType,
		FromDate:        from,
		ToDate:          to,
		GeneratedAt:     time.Now(),
		ComplianceScore: 95.0,
		Violations:      make([]ComplianceViolation, 0),
		Recommendations: make([]string, 0),
		Details:         make(map[string]interface{}),
	}

	for _, log := range m.logs {
		if (log.Timestamp.After(from) || log.Timestamp.Equal(from)) &&
			(log.Timestamp.Before(to) || log.Timestamp.Equal(to)) {

			report.TotalActions++

			// Count GDPR-specific metrics
			if reportType == "GDPR" {
				if strings.HasPrefix(log.Action, "gdpr.") {
					report.DataSubjectRequests++
				}
				if strings.HasPrefix(log.Action, "security.") {
					report.SecurityIncidents++
				}
			}
		}
	}

	return report, nil
}

// ArchiveOldLogs archives logs older than the specified time
func (m *MockAuditLogRepository) ArchiveOldLogs(ctx context.Context, olderThan time.Time) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	archived := int64(0)
	remaining := make([]AuditLog, 0)

	for _, log := range m.logs {
		if log.Timestamp.Before(olderThan) {
			m.archived = append(m.archived, log)
			archived++
		} else {
			remaining = append(remaining, log)
		}
	}

	m.logs = remaining
	return archived, nil
}

// AnonymizeUserLogs anonymizes logs for a specific user
func (m *MockAuditLogRepository) AnonymizeUserLogs(ctx context.Context, userID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for i := range m.logs {
		if m.logs[i].UserID == userID {
			m.logs[i].UserID = "ANONYMIZED"
			m.logs[i].IPAddress = "0.0.0.0"
			m.logs[i].Details = "ANONYMIZED"
			if m.logs[i].Metadata != nil {
				m.logs[i].Metadata = map[string]interface{}{"status": "anonymized"}
			}
		}
	}

	return nil
}

// ExportAuditLogs exports audit logs in CSV format
func (m *MockAuditLogRepository) ExportAuditLogs(ctx context.Context, filters AuditLogFilters) ([]byte, error) {
	logs, err := m.SearchAuditLogs(ctx, "", filters)
	if err != nil {
		return nil, err
	}

	var buf strings.Builder
	writer := csv.NewWriter(&buf)

	// Write CSV header
	header := []string{"ID", "Timestamp", "UserID", "Action", "Resource", "Result", "Details"}
	if err := writer.Write(header); err != nil {
		return nil, err
	}

	// Write log entries
	for _, log := range logs {
		record := []string{
			log.ID,
			log.Timestamp.Format(time.RFC3339),
			log.UserID,
			log.Action,
			log.Resource,
			log.Result,
			log.Details,
		}
		if err := writer.Write(record); err != nil {
			return nil, err
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}

	return []byte(buf.String()), nil
}

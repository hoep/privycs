package repositories

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
)

// AuditLogRepository defines the contract for audit log persistence
// ULTRATHINK: Enterprise audit logging with compliance and analytics
type AuditLogRepository interface {
	// Basic operations
	Create(ctx context.Context, log *entities.AuditLog) error

	// User-related audit logs
	LogUserCreation(ctx context.Context, userID, createdBy string, userData interface{}) error
	LogUserUpdate(ctx context.Context, userID, updatedBy string, oldState, newState interface{}) error
	LogUserDeletion(ctx context.Context, userID, deletedBy string) error
	LogUserAccess(ctx context.Context, userID, accessedBy, action string) error

	// Authentication audit logs
	LogAuthenticationSuccess(ctx context.Context, userID, ipAddress, sessionID string) error
	LogAuthenticationFailure(ctx context.Context, userID, ipAddress, reason string) error
	LogLogout(ctx context.Context, userID, sessionID string) error
	LogTokenRefresh(ctx context.Context, userID, sessionID string) error
	LogMFAFailure(ctx context.Context, userID, ipAddress string) error

	// Security event logs
	LogSecurityEvent(ctx context.Context, userID, eventType, details string) error
	LogPasswordChange(ctx context.Context, userID, changedBy string) error
	LogPasswordReset(ctx context.Context, userID, resetBy string) error
	LogAccountLocked(ctx context.Context, userID, lockedBy, reason string) error
	LogAccountUnlocked(ctx context.Context, userID, unlockedBy string) error

	// Data access logs
	LogDataAccess(ctx context.Context, resource, accessedBy, action string, metadata interface{}) error
	LogDataExport(ctx context.Context, userID, exportedBy string, dataTypes []string) error
	LogDataImport(ctx context.Context, importedBy string, recordCount int, dataType string) error

	// GDPR compliance logs
	LogGDPRAction(ctx context.Context, userID, action, requestedBy string) error
	LogDataErasure(ctx context.Context, userID, erasedBy string) error
	LogConsentUpdate(ctx context.Context, userID, consentType string, granted bool) error

	// Query operations
	GetUserAuditLogs(ctx context.Context, userID string, limit int) ([]AuditLog, error)
	GetAuditLogsByTimeRange(ctx context.Context, from, to time.Time) ([]AuditLog, error)
	GetAuditLogsByAction(ctx context.Context, action string, limit int) ([]AuditLog, error)
	SearchAuditLogs(ctx context.Context, query string, filters AuditLogFilters) ([]AuditLog, error)

	// Analytics and reporting
	GetAuditStats(ctx context.Context, from, to time.Time) (*AuditStats, error)
	GetSecurityEvents(ctx context.Context, from, to time.Time) ([]SecurityEventSummary, error)
	GetComplianceReport(ctx context.Context, reportType string, from, to time.Time) (*ComplianceReport, error)

	// Maintenance
	ArchiveOldLogs(ctx context.Context, olderThan time.Time) (int64, error)
	AnonymizeUserLogs(ctx context.Context, userID string) error
	ExportAuditLogs(ctx context.Context, filters AuditLogFilters) ([]byte, error)
}

// AuditLog represents an audit log entry
type AuditLog struct {
	ID         string                 `json:"id"`
	Timestamp  time.Time              `json:"timestamp"`
	UserID     string                 `json:"user_id,omitempty"`
	ActorID    string                 `json:"actor_id,omitempty"`
	Action     string                 `json:"action"`
	Resource   string                 `json:"resource"`
	ResourceID string                 `json:"resource_id,omitempty"`
	IPAddress  string                 `json:"ip_address,omitempty"`
	UserAgent  string                 `json:"user_agent,omitempty"`
	Result     string                 `json:"result"`
	Details    string                 `json:"details,omitempty"`
	OldValue   interface{}            `json:"old_value,omitempty"`
	NewValue   interface{}            `json:"new_value,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
	RiskLevel  string                 `json:"risk_level,omitempty"`
	Compliance []string               `json:"compliance,omitempty"`
}

// AuditLogFilters defines filters for audit log queries
type AuditLogFilters struct {
	UserID    string     `json:"user_id,omitempty"`
	ActorID   string     `json:"actor_id,omitempty"`
	Action    string     `json:"action,omitempty"`
	Resource  string     `json:"resource,omitempty"`
	FromTime  *time.Time `json:"from_time,omitempty"`
	ToTime    *time.Time `json:"to_time,omitempty"`
	IPAddress string     `json:"ip_address,omitempty"`
	Result    string     `json:"result,omitempty"`
	RiskLevel string     `json:"risk_level,omitempty"`
	Limit     int        `json:"limit,omitempty"`
	Offset    int        `json:"offset,omitempty"`
}

// AuditStats contains audit statistics
type AuditStats struct {
	TotalLogs         int64            `json:"total_logs"`
	LogsByAction      map[string]int64 `json:"logs_by_action"`
	LogsByResource    map[string]int64 `json:"logs_by_resource"`
	LogsByResult      map[string]int64 `json:"logs_by_result"`
	LogsByRiskLevel   map[string]int64 `json:"logs_by_risk_level"`
	UniqueUsers       int64            `json:"unique_users"`
	UniqueActors      int64            `json:"unique_actors"`
	SecurityEvents    int64            `json:"security_events"`
	ComplianceActions int64            `json:"compliance_actions"`
	FailedActions     int64            `json:"failed_actions"`
	HighRiskActions   int64            `json:"high_risk_actions"`
}

// SecurityEventSummary summarizes security events
type SecurityEventSummary struct {
	EventType    string    `json:"event_type"`
	Count        int64     `json:"count"`
	UniqueUsers  int64     `json:"unique_users"`
	FirstSeen    time.Time `json:"first_seen"`
	LastSeen     time.Time `json:"last_seen"`
	RiskLevel    string    `json:"risk_level"`
	TopLocations []string  `json:"top_locations"`
	Trend        string    `json:"trend"`
}

// ComplianceReport represents a compliance report
type ComplianceReport struct {
	ReportType          string                 `json:"report_type"`
	Period              string                 `json:"period"`
	FromDate            time.Time              `json:"from_date"`
	ToDate              time.Time              `json:"to_date"`
	GeneratedAt         time.Time              `json:"generated_at"`
	TotalActions        int64                  `json:"total_actions"`
	ComplianceScore     float64                `json:"compliance_score"`
	Violations          []ComplianceViolation  `json:"violations,omitempty"`
	Recommendations     []string               `json:"recommendations,omitempty"`
	DataSubjectRequests int64                  `json:"data_subject_requests,omitempty"`
	SecurityIncidents   int64                  `json:"security_incidents,omitempty"`
	Details             map[string]interface{} `json:"details,omitempty"`
}

// ComplianceViolation represents a compliance violation
type ComplianceViolation struct {
	Timestamp   time.Time `json:"timestamp"`
	Type        string    `json:"type"`
	Severity    string    `json:"severity"`
	Description string    `json:"description"`
	UserID      string    `json:"user_id,omitempty"`
	Resolution  string    `json:"resolution,omitempty"`
}

// AuditLogFilter defines filtering options for audit log queries
type AuditLogFilter struct {
	UserID   *string    `json:"user_id,omitempty"`
	Action   *string    `json:"action,omitempty"`
	Resource *string    `json:"resource,omitempty"`
	From     *time.Time `json:"from,omitempty"`
	To       *time.Time `json:"to,omitempty"`
	Severity *string    `json:"severity,omitempty"`
	Success  *bool      `json:"success,omitempty"`
}

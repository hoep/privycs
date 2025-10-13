package entities

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"time"
)

// AuditLogID represents a unique identifier for an audit log entry
type AuditLogID string

// AuditAction represents the type of action being audited
type AuditAction string

// Common audit actions
const (
	// Authentication actions
	AuditActionLogin           AuditAction = "auth.login"
	AuditActionLogout          AuditAction = "auth.logout"
	AuditActionLoginFailed     AuditAction = "auth.login_failed"
	AuditActionMFAEnabled      AuditAction = "auth.mfa_enabled"
	AuditActionMFADisabled     AuditAction = "auth.mfa_disabled"
	AuditActionMFAVerified     AuditAction = "auth.mfa_verified"
	AuditActionMFAFailed       AuditAction = "auth.mfa_failed"
	AuditActionPasswordChanged AuditAction = "auth.password_changed"
	AuditActionPasswordReset   AuditAction = "auth.password_reset"
	// #nosec G101 - False positive: This is an audit event name, not a credential
	AuditActionTokenRefreshed AuditAction = "auth.token_refreshed"

	// User actions
	AuditActionUserCreated   AuditAction = "user.created"
	AuditActionUserUpdated   AuditAction = "user.updated"
	AuditActionUserDeleted   AuditAction = "user.deleted"
	AuditActionUserSuspended AuditAction = "user.suspended"
	AuditActionUserActivated AuditAction = "user.activated"
	AuditActionUserExported  AuditAction = "user.exported"

	// Role actions
	AuditActionRoleCreated  AuditAction = "role.created"
	AuditActionRoleUpdated  AuditAction = "role.updated"
	AuditActionRoleDeleted  AuditAction = "role.deleted"
	AuditActionRoleAssigned AuditAction = "role.assigned"
	AuditActionRoleRevoked  AuditAction = "role.revoked"

	// Permission actions
	AuditActionPermissionGranted AuditAction = "permission.granted"
	AuditActionPermissionRevoked AuditAction = "permission.revoked"

	// Session actions
	AuditActionSessionCreated AuditAction = "session.created"
	AuditActionSessionRevoked AuditAction = "session.revoked"
	AuditActionSessionExpired AuditAction = "session.expired"

	// Security actions
	AuditActionSecurityAlert      AuditAction = "security.alert"
	AuditActionAccessDenied       AuditAction = "security.access_denied"
	AuditActionIPBlocked          AuditAction = "security.ip_blocked"
	AuditActionSuspiciousActivity AuditAction = "security.suspicious_activity"

	// Data actions
	AuditActionDataAccessed AuditAction = "data.accessed"
	AuditActionDataModified AuditAction = "data.modified"
	AuditActionDataDeleted  AuditAction = "data.deleted"
	AuditActionDataExported AuditAction = "data.exported"

	// System actions
	AuditActionSystemStartup  AuditAction = "system.startup"
	AuditActionSystemShutdown AuditAction = "system.shutdown"
	AuditActionConfigChanged  AuditAction = "system.config_changed"
	AuditActionBackupCreated  AuditAction = "system.backup_created"
)

// AuditSeverity represents the severity level of an audit event
type AuditSeverity string

const (
	AuditSeverityInfo     AuditSeverity = "info"
	AuditSeverityWarning  AuditSeverity = "warning"
	AuditSeverityError    AuditSeverity = "error"
	AuditSeverityCritical AuditSeverity = "critical"
)

// AuditLog represents an audit log entry with GDPR compliance
type AuditLog struct {
	ID            AuditLogID             `json:"id"`
	Action        AuditAction            `json:"action"`
	UserID        UserID                 `json:"user_id,omitempty"`
	ActorID       UserID                 `json:"actor_id,omitempty"` // Who performed the action
	SessionID     SessionID              `json:"session_id,omitempty"`
	Resource      string                 `json:"resource"`
	ResourceID    string                 `json:"resource_id,omitempty"`
	Severity      AuditSeverity          `json:"severity"`
	Success       bool                   `json:"success"`
	Message       string                 `json:"message"`
	Details       map[string]interface{} `json:"details,omitempty"`
	Changes       *AuditChanges          `json:"changes,omitempty"`
	IPAddress     net.IP                 `json:"ip_address"`
	UserAgent     string                 `json:"user_agent,omitempty"`
	RequestID     string                 `json:"request_id,omitempty"`
	TraceID       string                 `json:"trace_id,omitempty"`
	Location      *AuditLocation         `json:"location,omitempty"`
	Compliance    ComplianceMetadata     `json:"compliance"`
	Risk          RiskMetadata           `json:"risk"`
	Timestamp     time.Time              `json:"timestamp"`
	ProcessedAt   *time.Time             `json:"processed_at,omitempty"`
	RetentionDate time.Time              `json:"retention_date"`
}

// AuditChanges represents before/after changes for update operations
type AuditChanges struct {
	Before map[string]interface{} `json:"before,omitempty"`
	After  map[string]interface{} `json:"after,omitempty"`
	Fields []string               `json:"fields"`
}

// AuditLocation represents geographical information
type AuditLocation struct {
	Country   string  `json:"country"`
	Region    string  `json:"region"`
	City      string  `json:"city"`
	Latitude  float64 `json:"latitude,omitempty"`
	Longitude float64 `json:"longitude,omitempty"`
	ISP       string  `json:"isp,omitempty"`
}

// ComplianceMetadata contains compliance-related information
type ComplianceMetadata struct {
	DataClassification string   `json:"data_classification"` // public, internal, confidential, restricted
	PersonalData       bool     `json:"personal_data"`
	SensitiveData      bool     `json:"sensitive_data"`
	Regulations        []string `json:"regulations"` // GDPR, HIPAA, SOC2, etc.
	LegalBasis         string   `json:"legal_basis,omitempty"`
	DataSubjectID      string   `json:"data_subject_id,omitempty"`
	Purpose            string   `json:"purpose,omitempty"`
}

// RiskMetadata contains risk assessment information
type RiskMetadata struct {
	Score       float32  `json:"score"`
	Level       string   `json:"level"` // low, medium, high, critical
	Indicators  []string `json:"indicators,omitempty"`
	Mitigations []string `json:"mitigations,omitempty"`
	Anomalous   bool     `json:"anomalous"`
}

// NewAuditLog creates a new audit log entry with enterprise compliance
func NewAuditLog(action AuditAction, resource string, userID, actorID UserID) (*AuditLog, error) {
	// Input validation
	if !isValidAuditAction(action) {
		return nil, fmt.Errorf("invalid audit action")
	}
	if resource == "" {
		return nil, fmt.Errorf("resource cannot be empty")
	}

	now := time.Now()
	auditID := generateAuditLogID()

	// Determine severity based on action
	severity := getSeverityForAction(action)

	// Determine retention period based on action and compliance
	retentionDate := calculateRetentionDate(action, now)

	return &AuditLog{
		ID:       auditID,
		Action:   action,
		UserID:   userID,
		ActorID:  actorID,
		Resource: resource,
		Severity: severity,
		Success:  true, // Default to true, can be changed
		Details:  make(map[string]interface{}),
		Compliance: ComplianceMetadata{
			DataClassification: "internal",
			PersonalData:       false,
			SensitiveData:      false,
			Regulations:        []string{},
		},
		Risk: RiskMetadata{
			Score:      0,
			Level:      "low",
			Indicators: []string{},
			Anomalous:  false,
		},
		Timestamp:     now,
		RetentionDate: retentionDate,
	}, nil
}

// Validate validates the audit log entry
func (a *AuditLog) Validate() error {
	// Comprehensive validation
	if a.ID == "" {
		return fmt.Errorf("audit log ID cannot be empty")
	}
	if !isValidAuditAction(a.Action) {
		return fmt.Errorf("invalid audit action")
	}
	if a.Resource == "" {
		return fmt.Errorf("resource cannot be empty")
	}
	if !isValidAuditSeverity(a.Severity) {
		return fmt.Errorf("invalid audit severity")
	}
	if a.Timestamp.IsZero() {
		return fmt.Errorf("timestamp cannot be zero")
	}
	if a.RetentionDate.IsZero() {
		return fmt.Errorf("retention date cannot be zero")
	}
	return nil
}

// SetSuccess marks the audit log as successful or failed
func (a *AuditLog) SetSuccess(success bool, message string) {
	a.Success = success
	a.Message = message

	// Update severity for failures
	if !success && a.Severity == AuditSeverityInfo {
		a.Severity = AuditSeverityWarning
	}
}

// SetChanges sets the before/after changes for update operations
func (a *AuditLog) SetChanges(before, after map[string]interface{}) {
	fields := []string{}
	changes := make(map[string]interface{})

	// Identify changed fields
	for key, afterValue := range after {
		beforeValue, exists := before[key]
		if !exists || beforeValue != afterValue {
			fields = append(fields, key)
			changes[key] = map[string]interface{}{
				"before": beforeValue,
				"after":  afterValue,
			}
		}
	}

	a.Changes = &AuditChanges{
		Before: before,
		After:  after,
		Fields: fields,
	}

	// Mark as sensitive if PII fields changed
	for _, field := range fields {
		if isSensitiveField(field) {
			a.Compliance.SensitiveData = true
			a.Compliance.PersonalData = true
			break
		}
	}
}

// AddDetail adds a detail to the audit log
func (a *AuditLog) AddDetail(key string, value interface{}) {
	if a.Details == nil {
		a.Details = make(map[string]interface{})
	}
	a.Details[key] = value

	// Check if adding sensitive data
	if isSensitiveField(key) {
		a.Compliance.SensitiveData = true
	}
}

// SetCompliance sets compliance metadata
func (a *AuditLog) SetCompliance(classification string, regulations []string, legalBasis string) {
	a.Compliance.DataClassification = classification
	a.Compliance.Regulations = regulations
	a.Compliance.LegalBasis = legalBasis

	// Update retention based on regulations
	if contains(regulations, "GDPR") {
		a.Compliance.PersonalData = true
	}
	if contains(regulations, "HIPAA") {
		a.Compliance.SensitiveData = true
		// HIPAA requires 6 years retention
		sixYears := a.Timestamp.AddDate(6, 0, 0)
		if sixYears.After(a.RetentionDate) {
			a.RetentionDate = sixYears
		}
	}
}

// SetRisk sets risk metadata
func (a *AuditLog) SetRisk(score float32, indicators []string) {
	a.Risk.Score = score
	a.Risk.Indicators = indicators

	// Determine risk level based on score
	switch {
	case score >= 0.8:
		a.Risk.Level = "critical"
		a.Severity = AuditSeverityCritical
		a.Risk.Anomalous = true
	case score >= 0.6:
		a.Risk.Level = "high"
		if a.Severity < AuditSeverityError {
			a.Severity = AuditSeverityError
		}
		a.Risk.Anomalous = true
	case score >= 0.4:
		a.Risk.Level = "medium"
		if a.Severity < AuditSeverityWarning {
			a.Severity = AuditSeverityWarning
		}
	default:
		a.Risk.Level = "low"
	}
}

// SetLocation sets location metadata
func (a *AuditLog) SetLocation(location *AuditLocation) {
	a.Location = location

	// Check for suspicious locations
	if location != nil && isSuspiciousLocation(location.Country) {
		a.Risk.Score += 0.2
		a.Risk.Indicators = append(a.Risk.Indicators, "suspicious_location")
	}
}

// Anonymize removes personally identifiable information for GDPR compliance
func (a *AuditLog) Anonymize() {
	// Clear user identifiers
	a.UserID = ""
	a.ActorID = ""
	a.IPAddress = nil
	a.UserAgent = ""

	// Clear location data
	a.Location = nil

	// Anonymize details
	for key := range a.Details {
		if isSensitiveField(key) {
			a.Details[key] = "[REDACTED]"
		}
	}

	// Anonymize changes
	if a.Changes != nil {
		for key := range a.Changes.Before {
			if isSensitiveField(key) {
				a.Changes.Before[key] = "[REDACTED]"
			}
		}
		for key := range a.Changes.After {
			if isSensitiveField(key) {
				a.Changes.After[key] = "[REDACTED]"
			}
		}
	}

	// Update compliance metadata
	a.Compliance.PersonalData = false
	a.Compliance.DataSubjectID = ""
}

// ToJSON converts audit log to JSON for storage
func (a *AuditLog) ToJSON() ([]byte, error) {
	return json.Marshal(a)
}

// IsRetentionExpired checks if retention period has expired
func (a *AuditLog) IsRetentionExpired() bool {
	return time.Now().After(a.RetentionDate)
}

// Helper functions

func generateAuditLogID() AuditLogID {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		// Crypto random failure is critical - panic is appropriate for security operations
		panic(fmt.Sprintf("CRITICAL: Failed to generate secure AuditLogID: %v", err))
	}
	return AuditLogID(fmt.Sprintf("audit_%d_%s",
		time.Now().UnixNano(),
		base64.RawURLEncoding.EncodeToString(b)[:12]))
}

func isValidAuditAction(action AuditAction) bool {
	// Check if action follows the pattern category.action
	actionStr := string(action)
	if len(actionStr) < 3 {
		return false
	}

	// Must contain a dot separator
	for i, char := range actionStr {
		if char == '.' && i > 0 && i < len(actionStr)-1 {
			return true
		}
	}
	return false
}

func isValidAuditSeverity(severity AuditSeverity) bool {
	switch severity {
	case AuditSeverityInfo, AuditSeverityWarning, AuditSeverityError, AuditSeverityCritical:
		return true
	default:
		return false
	}
}

func getSeverityForAction(action AuditAction) AuditSeverity {
	// Determine default severity based on action type
	switch action {
	case AuditActionLoginFailed, AuditActionMFAFailed, AuditActionAccessDenied:
		return AuditSeverityWarning
	case AuditActionSecurityAlert, AuditActionIPBlocked, AuditActionSuspiciousActivity:
		return AuditSeverityError
	case AuditActionUserDeleted, AuditActionRoleDeleted, AuditActionDataDeleted:
		return AuditSeverityWarning
	default:
		return AuditSeverityInfo
	}
}

func calculateRetentionDate(action AuditAction, timestamp time.Time) time.Time {
	// Compliance-based retention periods
	switch action {
	// Security events - 5 years
	case AuditActionSecurityAlert, AuditActionIPBlocked, AuditActionSuspiciousActivity:
		return timestamp.AddDate(5, 0, 0)
	// Authentication events - 2 years
	case AuditActionLogin, AuditActionLogout, AuditActionLoginFailed:
		return timestamp.AddDate(2, 0, 0)
	// Data modification - 7 years
	case AuditActionDataModified, AuditActionDataDeleted, AuditActionUserDeleted:
		return timestamp.AddDate(7, 0, 0)
	// Default - 3 years
	default:
		return timestamp.AddDate(3, 0, 0)
	}
}

func isSensitiveField(field string) bool {
	sensitiveFields := []string{
		"password", "email", "phone", "ssn", "credit_card",
		"bank_account", "address", "date_of_birth", "ip_address",
		"location", "health", "race", "religion", "political",
		"sexual_orientation", "union_membership", "biometric",
		"genetic", "criminal", "mfa_secret", "token", "api_key",
	}

	fieldLower := strings.ToLower(field)
	for _, sensitive := range sensitiveFields {
		if strings.Contains(fieldLower, sensitive) {
			return true
		}
	}
	return false
}

func isSuspiciousLocation(country string) bool {
	// Countries with high cybercrime rates or sanctions
	suspiciousCountries := []string{
		"KP", "IR", "SY", "CU", "SD", "RU", "CN",
	}

	for _, suspicious := range suspiciousCountries {
		if country == suspicious {
			return true
		}
	}
	return false
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"time"
)

// AuditLogger handles comprehensive audit logging for security and compliance
type AuditLogger struct {
	getDB        func() *sql.DB // Function to get database connection from pool
	complianceDB *sql.DB        // Separate database for compliance logs
	logLevel     AuditLogLevel
	retention    AuditRetentionPolicy
}

// AuditLogLevel defines the level of audit logging
type AuditLogLevel int

const (
	AuditLogMinimal AuditLogLevel = iota
	AuditLogStandard
	AuditLogVerbose
	AuditLogFull
)

// AuditRetentionPolicy defines how long audit logs are retained
type AuditRetentionPolicy struct {
	SecurityEvents  time.Duration // Critical security events
	Authentication  time.Duration // Login/logout events
	Configuration   time.Duration // Configuration changes
	DataAccess      time.Duration // Data access events
	AdminOperations time.Duration // Administrative operations
}

// AuditLogEntry represents a comprehensive audit log entry
type AuditLogEntry struct {
	ID                string                 `json:"id"`
	Timestamp         time.Time              `json:"timestamp"`
	EventType         string                 `json:"event_type"`
	EventCategory     string                 `json:"event_category"`
	Severity          string                 `json:"severity"`
	UserID            string                 `json:"user_id"`
	Username          string                 `json:"username"`
	IPAddress         string                 `json:"ip_address"`
	UserAgent         string                 `json:"user_agent"`
	RequestID         string                 `json:"request_id"`
	SessionID         string                 `json:"session_id"`
	Resource          string                 `json:"resource"`
	Action            string                 `json:"action"`
	Result            string                 `json:"result"`
	Details           map[string]interface{} `json:"details"`
	ComplianceFlags   []string               `json:"compliance_flags"`
	RiskScore         int                    `json:"risk_score"`
	GeolocationInfo   *GeolocationInfo       `json:"geolocation_info,omitempty"`
	DeviceFingerprint string                 `json:"device_fingerprint,omitempty"`
}

// GeolocationInfo contains geographical information for audit trails
type GeolocationInfo struct {
	Country      string  `json:"country"`
	Region       string  `json:"region"`
	City         string  `json:"city"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	ISP          string  `json:"isp"`
	Organization string  `json:"organization"`
}

// SecurityAuditEvent represents specific security audit events
type SecurityAuditEvent struct {
	EventType         string                 `json:"event_type"`
	ThreatLevel       string                 `json:"threat_level"`
	AttackVector      string                 `json:"attack_vector"`
	MitigationActions []string               `json:"mitigation_actions"`
	IOCData           map[string]interface{} `json:"ioc_data"` // Indicators of Compromise
}

// NewAuditLogger creates a new audit logger
func NewAuditLogger(getDB func() *sql.DB, complianceDB *sql.DB) *AuditLogger {
	return &AuditLogger{
		getDB:        getDB,
		complianceDB: complianceDB,
		logLevel:     AuditLogStandard,
		retention: AuditRetentionPolicy{
			SecurityEvents:  7 * 365 * 24 * time.Hour, // 7 years for security events
			Authentication:  2 * 365 * 24 * time.Hour, // 2 years for auth events
			Configuration:   5 * 365 * 24 * time.Hour, // 5 years for config changes
			DataAccess:      1 * 365 * 24 * time.Hour, // 1 year for data access
			AdminOperations: 3 * 365 * 24 * time.Hour, // 3 years for admin operations
		},
	}
}

// LogSecurityEvent logs a security-related event
func (al *AuditLogger) LogSecurityEvent(ctx context.Context, r *http.Request, userID, eventType, action string, details map[string]interface{}) error {
	entry := al.createBaseAuditEntry(r, userID, eventType, "security", action)
	entry.Severity = "high"
	entry.Details = details
	entry.ComplianceFlags = []string{"SOC2", "ISO27001", "GDPR"}
	entry.RiskScore = al.calculateRiskScore(eventType, details)

	return al.storeAuditEntry(ctx, entry, true) // true = store in compliance DB
}

// LogAuthenticationEvent logs authentication-related events
func (al *AuditLogger) LogAuthenticationEvent(ctx context.Context, r *http.Request, userID, eventType, result string, details map[string]interface{}) error {
	entry := al.createBaseAuditEntry(r, userID, eventType, "authentication", "authenticate")
	entry.Result = result
	entry.Details = details
	entry.ComplianceFlags = []string{"SOC2", "PCI"}

	// Higher risk score for failed attempts
	if result != "success" {
		entry.RiskScore = 75
		entry.Severity = "medium"
	} else {
		entry.RiskScore = 10
		entry.Severity = "low"
	}

	return al.storeAuditEntry(ctx, entry, true)
}

// LogConfigurationChange logs configuration changes
func (al *AuditLogger) LogConfigurationChange(ctx context.Context, r *http.Request, userID, resource string, changes map[string]interface{}) error {
	entry := al.createBaseAuditEntry(r, userID, "configuration_change", "configuration", "modify")
	entry.Resource = resource
	entry.Severity = "medium"
	entry.Details = map[string]interface{}{
		"changes":   changes,
		"timestamp": time.Now().UTC(),
	}
	entry.ComplianceFlags = []string{"SOC2", "ISO27001"}
	entry.RiskScore = al.calculateConfigurationRiskScore(resource, changes)

	return al.storeAuditEntry(ctx, entry, true)
}

// LogDataAccess logs data access events
func (al *AuditLogger) LogDataAccess(ctx context.Context, r *http.Request, userID, resource, operation string, recordCount int) error {
	entry := al.createBaseAuditEntry(r, userID, "data_access", "data", operation)
	entry.Resource = resource
	entry.Severity = "low"
	entry.Details = map[string]interface{}{
		"record_count": recordCount,
		"operation":    operation,
		"timestamp":    time.Now().UTC(),
	}
	entry.ComplianceFlags = []string{"GDPR", "HIPAA"}
	entry.RiskScore = al.calculateDataAccessRiskScore(operation, recordCount)

	return al.storeAuditEntry(ctx, entry, false) // false = store only in main DB
}

// LogAdminOperation logs administrative operations
func (al *AuditLogger) LogAdminOperation(ctx context.Context, r *http.Request, userID, operation string, details map[string]interface{}) error {
	entry := al.createBaseAuditEntry(r, userID, "admin_operation", "administration", operation)
	entry.Severity = "high"
	entry.Details = details
	entry.ComplianceFlags = []string{"SOC2", "ISO27001"}
	entry.RiskScore = 90 // Admin operations are high risk by default

	return al.storeAuditEntry(ctx, entry, true)
}

// LogDatabasePasswordRotation logs database password rotation events
func (al *AuditLogger) LogDatabasePasswordRotation(ctx context.Context, r *http.Request, userID, username, result string, validationScore int) error {
	details := map[string]interface{}{
		"database_username": username,
		"validation_score":  validationScore,
		"operation":         "database_password_rotation",
		"zero_downtime":     true,
		"connection_pool":   "hot_swapped",
	}

	entry := al.createBaseAuditEntry(r, userID, "database_password_rotation", "security", "rotate_password")
	entry.Resource = fmt.Sprintf("database_user:%s", username)
	entry.Result = result
	entry.Severity = "critical"
	entry.Details = details
	entry.ComplianceFlags = []string{"SOC2", "ISO27001", "PCI", "NIST"}
	entry.RiskScore = 95 // Very high risk operation

	return al.storeAuditEntry(ctx, entry, true)
}

// LogJWTSecretRotation logs JWT secret rotation events
func (al *AuditLogger) LogJWTSecretRotation(ctx context.Context, r *http.Request, userID, result string, invalidatedSessions int) error {
	details := map[string]interface{}{
		"operation":            "jwt_secret_rotation",
		"invalidated_sessions": invalidatedSessions,
		"overlap_period":       "15_minutes",
		"secret_strength":      "high_entropy",
	}

	entry := al.createBaseAuditEntry(r, userID, "jwt_secret_rotation", "security", "rotate_secret")
	entry.Resource = "jwt_authentication_system"
	entry.Result = result
	entry.Severity = "critical"
	entry.Details = details
	entry.ComplianceFlags = []string{"SOC2", "ISO27001", "NIST"}
	entry.RiskScore = 90

	return al.storeAuditEntry(ctx, entry, true)
}

// createBaseAuditEntry creates a base audit entry with common fields
func (al *AuditLogger) createBaseAuditEntry(r *http.Request, userID, eventType, category, action string) *AuditLogEntry {
	return &AuditLogEntry{
		ID:                al.generateAuditID(),
		Timestamp:         time.Now().UTC(),
		EventType:         eventType,
		EventCategory:     category,
		UserID:            userID,
		IPAddress:         al.extractClientIP(r),
		UserAgent:         r.Header.Get("User-Agent"),
		RequestID:         al.extractRequestID(r),
		SessionID:         al.extractSessionID(r),
		Action:            action,
		Result:            "success",
		Details:           make(map[string]interface{}),
		ComplianceFlags:   []string{},
		GeolocationInfo:   al.getGeolocationInfo(al.extractClientIP(r)),
		DeviceFingerprint: al.generateDeviceFingerprint(r),
	}
}

// storeAuditEntry stores an audit entry in the appropriate database(s)
func (al *AuditLogger) storeAuditEntry(ctx context.Context, entry *AuditLogEntry, compliance bool) error {
	// Serialize details as JSON
	detailsJSON, err := json.Marshal(entry.Details)
	if err != nil {
		return fmt.Errorf("failed to serialize audit details: %w", err)
	}

	// Serialize compliance flags
	flagsJSON, err := json.Marshal(entry.ComplianceFlags)
	if err != nil {
		return fmt.Errorf("failed to serialize compliance flags: %w", err)
	}

	// Serialize geolocation info
	var geoJSON []byte
	if entry.GeolocationInfo != nil {
		geoJSON, err = json.Marshal(entry.GeolocationInfo)
		if err != nil {
			return fmt.Errorf("failed to serialize geolocation info: %w", err)
		}
	}

	// Store in main audit log
	err = al.storeInMainDB(ctx, entry, detailsJSON, flagsJSON, geoJSON)
	if err != nil {
		log.Printf("ERROR: Failed to store audit entry in main DB: %v", err)
	}

	// Store in compliance database if required
	if compliance && al.complianceDB != nil {
		err = al.storeInComplianceDB(ctx, entry, detailsJSON, flagsJSON, geoJSON)
		if err != nil {
			log.Printf("ERROR: Failed to store audit entry in compliance DB: %v", err)
			// Don't return error for compliance DB failure to avoid blocking operations
		}
	}

	// Log to system logs for immediate monitoring
	al.logToSystemLogs(entry)

	return nil
}

// storeInMainDB stores audit entry in main database
func (al *AuditLogger) storeInMainDB(ctx context.Context, entry *AuditLogEntry, detailsJSON, flagsJSON, geoJSON []byte) error {
	query := `
		INSERT INTO audit_log (
			id, timestamp, event_type, event_category, severity, user_id, 
			ip_address, user_agent, request_id, session_id, resource, action, 
			result, details, compliance_flags, risk_score, geolocation_info, 
			device_fingerprint, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, NOW()
		)
	`

	_, err := al.getDB().ExecContext(ctx, query,
		entry.ID, entry.Timestamp, entry.EventType, entry.EventCategory,
		entry.Severity, entry.UserID, entry.IPAddress, entry.UserAgent,
		entry.RequestID, entry.SessionID, entry.Resource, entry.Action,
		entry.Result, detailsJSON, flagsJSON, entry.RiskScore,
		geoJSON, entry.DeviceFingerprint,
	)

	return err
}

// storeInComplianceDB stores audit entry in compliance database
func (al *AuditLogger) storeInComplianceDB(ctx context.Context, entry *AuditLogEntry, detailsJSON, flagsJSON, geoJSON []byte) error {
	query := `
		INSERT INTO compliance_audit_log (
			id, timestamp, event_type, event_category, severity, user_id, 
			ip_address, user_agent, request_id, session_id, resource, action, 
			result, details, compliance_flags, risk_score, geolocation_info, 
			device_fingerprint, retention_until, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, NOW()
		)
	`

	retentionUntil := al.calculateRetentionDate(entry.EventCategory)

	_, err := al.complianceDB.ExecContext(ctx, query,
		entry.ID, entry.Timestamp, entry.EventType, entry.EventCategory,
		entry.Severity, entry.UserID, entry.IPAddress, entry.UserAgent,
		entry.RequestID, entry.SessionID, entry.Resource, entry.Action,
		entry.Result, detailsJSON, flagsJSON, entry.RiskScore,
		geoJSON, entry.DeviceFingerprint, retentionUntil,
	)

	return err
}

// logToSystemLogs logs audit entry to system logs for real-time monitoring
func (al *AuditLogger) logToSystemLogs(entry *AuditLogEntry) {
	logEntry := map[string]interface{}{
		"audit_id":       entry.ID,
		"event_type":     entry.EventType,
		"event_category": entry.EventCategory,
		"severity":       entry.Severity,
		"user_id":        entry.UserID,
		"ip_address":     entry.IPAddress,
		"action":         entry.Action,
		"result":         entry.Result,
		"risk_score":     entry.RiskScore,
		"timestamp":      entry.Timestamp.Format(time.RFC3339),
	}

	logJSON, _ := json.Marshal(logEntry)
	log.Printf("AUDIT: %s", string(logJSON))
}

// Helper functions
func (al *AuditLogger) generateAuditID() string {
	// Generate unique audit ID
	return fmt.Sprintf("audit_%d_%d", time.Now().UnixNano(), time.Now().Unix())
}

func (al *AuditLogger) extractClientIP(r *http.Request) string {
	// Same implementation as in SecurityValidator
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		return strings.Split(forwarded, ",")[0]
	}
	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return realIP
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	return ip
}

func (al *AuditLogger) extractRequestID(r *http.Request) string {
	return r.Header.Get("X-Request-ID")
}

func (al *AuditLogger) extractSessionID(r *http.Request) string {
	// Extract session ID from JWT token or session cookie
	return r.Header.Get("X-Session-ID")
}

func (al *AuditLogger) getGeolocationInfo(ip string) *GeolocationInfo {
	// This would integrate with a geolocation service
	// For now, return nil (to be implemented with external service)
	return nil
}

func (al *AuditLogger) generateDeviceFingerprint(r *http.Request) string {
	// Generate device fingerprint based on headers
	fingerprint := fmt.Sprintf("%s|%s|%s",
		r.Header.Get("User-Agent"),
		r.Header.Get("Accept-Language"),
		r.Header.Get("Accept-Encoding"),
	)
	return fingerprint
}

func (al *AuditLogger) calculateRiskScore(eventType string, details map[string]interface{}) int {
	baseScore := 50

	switch eventType {
	case "database_password_rotation":
		return 95
	case "jwt_secret_rotation":
		return 90
	case "failed_login":
		return 60
	case "successful_login":
		return 10
	case "configuration_change":
		return 70
	case "admin_operation":
		return 85
	default:
		return baseScore
	}
}

func (al *AuditLogger) calculateConfigurationRiskScore(resource string, changes map[string]interface{}) int {
	baseScore := 50

	// Higher risk for security-related configuration
	if strings.Contains(resource, "security") || strings.Contains(resource, "auth") {
		baseScore += 30
	}

	// Higher risk for database configuration
	if strings.Contains(resource, "database") {
		baseScore += 20
	}

	return baseScore
}

func (al *AuditLogger) calculateDataAccessRiskScore(operation string, recordCount int) int {
	baseScore := 10

	// Higher risk for bulk operations
	if recordCount > 1000 {
		baseScore += 40
	} else if recordCount > 100 {
		baseScore += 20
	}

	// Higher risk for deletion operations
	if operation == "delete" {
		baseScore += 30
	}

	return baseScore
}

func (al *AuditLogger) calculateRetentionDate(category string) time.Time {
	switch category {
	case "security":
		return time.Now().Add(al.retention.SecurityEvents)
	case "authentication":
		return time.Now().Add(al.retention.Authentication)
	case "configuration":
		return time.Now().Add(al.retention.Configuration)
	case "data":
		return time.Now().Add(al.retention.DataAccess)
	case "administration":
		return time.Now().Add(al.retention.AdminOperations)
	default:
		return time.Now().Add(al.retention.SecurityEvents) // Default to longest retention
	}
}

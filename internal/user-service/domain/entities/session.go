package entities

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net"
	"time"
)

// SessionID represents a unique identifier for a session
type SessionID string

// SessionType represents the type of session
type SessionType string

const (
	SessionTypeWeb     SessionType = "web"
	SessionTypeMobile  SessionType = "mobile"
	SessionTypeAPI     SessionType = "api"
	SessionTypeDesktop SessionType = "desktop"
	SessionTypeCLI     SessionType = "cli"
)

// SessionStatus represents the current state of a session
type SessionStatus string

const (
	SessionStatusActive   SessionStatus = "active"
	SessionStatusExpired  SessionStatus = "expired"
	SessionStatusRevoked  SessionStatus = "revoked"
	SessionStatusInactive SessionStatus = "inactive"
)

// Session represents a user session with enterprise security
type Session struct {
	ID               SessionID              `json:"id"`
	UserID           UserID                 `json:"user_id"`
	Type             SessionType            `json:"type"`
	Status           SessionStatus          `json:"status"`
	Token            string                 `json:"-"` // Never expose in JSON
	RefreshToken     string                 `json:"-"` // Never expose in JSON
	CSRFToken        string                 `json:"-"` // CSRF protection token
	IPAddress        net.IP                 `json:"ip_address"`
	UserAgent        string                 `json:"user_agent"`
	DeviceID         string                 `json:"device_id,omitempty"`
	DeviceName       string                 `json:"device_name,omitempty"`
	DeviceType       string                 `json:"device_type,omitempty"`
	Location         *SessionLocation       `json:"location,omitempty"`
	LastActivityAt   time.Time              `json:"last_activity_at"`
	IdleTimeout      time.Duration          `json:"idle_timeout"`
	AbsoluteTimeout  time.Duration          `json:"absolute_timeout"`
	RefreshCount     int                    `json:"refresh_count"`
	MaxRefreshCount  int                    `json:"max_refresh_count"`
	MFAVerified      bool                   `json:"mfa_verified"`
	MFAVerifiedAt    *time.Time             `json:"mfa_verified_at,omitempty"`
	Permissions      []Permission           `json:"permissions"`
	Roles            []string               `json:"roles"`
	Metadata         map[string]interface{} `json:"metadata,omitempty"`
	SecurityMetadata SecurityMetadata       `json:"security_metadata"`
	CreatedAt        time.Time              `json:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at"`
	ExpiresAt        time.Time              `json:"expires_at"`
	RefreshExpiresAt time.Time              `json:"-"`
}

// SessionLocation represents geographical location of session
type SessionLocation struct {
	Country    string  `json:"country"`
	Region     string  `json:"region"`
	City       string  `json:"city"`
	PostalCode string  `json:"postal_code,omitempty"`
	Latitude   float64 `json:"latitude,omitempty"`
	Longitude  float64 `json:"longitude,omitempty"`
	Timezone   string  `json:"timezone"`
	ISP        string  `json:"isp,omitempty"`
	ASN        string  `json:"asn,omitempty"`
}

// SecurityMetadata contains security-related session metadata
type SecurityMetadata struct {
	RiskScore          float32         `json:"risk_score"`
	ThreatLevel        string          `json:"threat_level"`
	IsVPN              bool            `json:"is_vpn"`
	IsProxy            bool            `json:"is_proxy"`
	IsTor              bool            `json:"is_tor"`
	IsBot              bool            `json:"is_bot"`
	IsSuspicious       bool            `json:"is_suspicious"`
	FailedAttempts     int             `json:"failed_attempts"`
	SecurityEvents     []SecurityEvent `json:"security_events,omitempty"`
	DeviceFingerprint  string          `json:"device_fingerprint"`
	BrowserFingerprint string          `json:"browser_fingerprint,omitempty"`
}

// SecurityEvent represents a security event in session
type SecurityEvent struct {
	Type        string    `json:"type"`
	Description string    `json:"description"`
	Severity    string    `json:"severity"`
	Timestamp   time.Time `json:"timestamp"`
}

// NewSession creates a new session with enterprise security
func NewSession(userID UserID, sessionType SessionType, ip net.IP) (*Session, error) {
	// Input validation
	if userID == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}
	if !isValidSessionType(sessionType) {
		return nil, fmt.Errorf("invalid session type")
	}
	if ip == nil {
		return nil, fmt.Errorf("IP address cannot be nil")
	}

	now := time.Now()
	sessionID := generateSessionID()
	token := generateSecureToken(64)
	refreshToken := generateSecureToken(64)
	csrfToken := generateSecureToken(32)

	// Configure timeouts based on session type
	idleTimeout, absoluteTimeout := getTimeoutsForType(sessionType)

	return &Session{
		ID:              sessionID,
		UserID:          userID,
		Type:            sessionType,
		Status:          SessionStatusActive,
		Token:           token,
		RefreshToken:    refreshToken,
		CSRFToken:       csrfToken,
		IPAddress:       ip,
		LastActivityAt:  now,
		IdleTimeout:     idleTimeout,
		AbsoluteTimeout: absoluteTimeout,
		RefreshCount:    0,
		MaxRefreshCount: 10, // Default max refresh count
		MFAVerified:     false,
		Permissions:     []Permission{},
		Roles:           []string{},
		Metadata:        make(map[string]interface{}),
		SecurityMetadata: SecurityMetadata{
			RiskScore:      0,
			ThreatLevel:    "low",
			FailedAttempts: 0,
			SecurityEvents: []SecurityEvent{},
		},
		CreatedAt:        now,
		UpdatedAt:        now,
		ExpiresAt:        now.Add(idleTimeout),
		RefreshExpiresAt: now.Add(absoluteTimeout),
	}, nil
}

// Validate validates the session entity
func (s *Session) Validate() error {
	// Comprehensive validation
	if s.ID == "" {
		return fmt.Errorf("session ID cannot be empty")
	}
	if s.UserID == "" {
		return fmt.Errorf("user ID cannot be empty")
	}
	if !isValidSessionType(s.Type) {
		return fmt.Errorf("invalid session type")
	}
	if !isValidSessionStatus(s.Status) {
		return fmt.Errorf("invalid session status")
	}
	if s.Token == "" {
		return fmt.Errorf("session token cannot be empty")
	}
	if s.IPAddress == nil {
		return fmt.Errorf("IP address cannot be nil")
	}
	if s.IdleTimeout <= 0 {
		return fmt.Errorf("idle timeout must be positive")
	}
	if s.AbsoluteTimeout <= 0 {
		return fmt.Errorf("absolute timeout must be positive")
	}
	return nil
}

// IsValid checks if the session is valid and not expired
func (s *Session) IsValid() bool {
	if s.Status != SessionStatusActive {
		return false
	}

	now := time.Now()

	// Check absolute expiry
	if now.After(s.RefreshExpiresAt) {
		s.Status = SessionStatusExpired
		return false
	}

	// Check idle expiry
	if now.After(s.ExpiresAt) {
		s.Status = SessionStatusExpired
		return false
	}

	// Check if idle timeout exceeded
	if now.Sub(s.LastActivityAt) > s.IdleTimeout {
		s.Status = SessionStatusInactive
		return false
	}

	return true
}

// Touch updates the last activity time
func (s *Session) Touch() {
	now := time.Now()
	s.LastActivityAt = now
	s.ExpiresAt = now.Add(s.IdleTimeout)
	s.UpdatedAt = now
}

// Refresh refreshes the session tokens
func (s *Session) Refresh() error {
	if s.Status != SessionStatusActive {
		return fmt.Errorf("cannot refresh inactive session")
	}

	if s.RefreshCount >= s.MaxRefreshCount {
		return fmt.Errorf("maximum refresh count exceeded")
	}

	now := time.Now()

	// Check if refresh token is still valid
	if now.After(s.RefreshExpiresAt) {
		s.Status = SessionStatusExpired
		return fmt.Errorf("refresh token expired")
	}

	// Generate new tokens
	s.Token = generateSecureToken(64)
	s.RefreshToken = generateSecureToken(64)
	s.CSRFToken = generateSecureToken(32)

	// Update counters and timestamps
	s.RefreshCount++
	s.LastActivityAt = now
	s.UpdatedAt = now
	s.ExpiresAt = now.Add(s.IdleTimeout)

	// Extend refresh expiry if less than half remaining
	remainingTime := s.RefreshExpiresAt.Sub(now)
	if remainingTime < s.AbsoluteTimeout/2 {
		s.RefreshExpiresAt = now.Add(s.AbsoluteTimeout)
	}

	return nil
}

// Revoke revokes the session
func (s *Session) Revoke(reason string) {
	s.Status = SessionStatusRevoked
	s.UpdatedAt = time.Now()

	// Add security event
	s.AddSecurityEvent("session_revoked", reason, "medium")

	// Clear sensitive tokens
	s.Token = ""
	s.RefreshToken = ""
	s.CSRFToken = ""
}

// VerifyMFA marks the session as MFA verified
func (s *Session) VerifyMFA() {
	now := time.Now()
	s.MFAVerified = true
	s.MFAVerifiedAt = &now
	s.UpdatedAt = now

	// Add security event
	s.AddSecurityEvent("mfa_verified", "MFA verification successful", "info")
}

// AddSecurityEvent adds a security event to the session
func (s *Session) AddSecurityEvent(eventType, description, severity string) {
	event := SecurityEvent{
		Type:        eventType,
		Description: description,
		Severity:    severity,
		Timestamp:   time.Now(),
	}

	s.SecurityMetadata.SecurityEvents = append(s.SecurityMetadata.SecurityEvents, event)

	// Update risk score based on severity
	s.updateRiskScore(severity)

	s.UpdatedAt = time.Now()
}

// updateRiskScore updates the session risk score based on events
func (s *Session) updateRiskScore(severity string) {
	var increment float32

	switch severity {
	case "critical":
		increment = 0.3
		s.SecurityMetadata.ThreatLevel = "critical"
	case "high":
		increment = 0.2
		if s.SecurityMetadata.ThreatLevel != "critical" {
			s.SecurityMetadata.ThreatLevel = "high"
		}
	case "medium":
		increment = 0.1
		if s.SecurityMetadata.ThreatLevel != "critical" && s.SecurityMetadata.ThreatLevel != "high" {
			s.SecurityMetadata.ThreatLevel = "medium"
		}
	case "low":
		increment = 0.05
	default:
		increment = 0
	}

	s.SecurityMetadata.RiskScore += increment

	// Cap risk score at 1.0
	if s.SecurityMetadata.RiskScore > 1.0 {
		s.SecurityMetadata.RiskScore = 1.0
	}

	// Mark as suspicious if risk score is high
	if s.SecurityMetadata.RiskScore > 0.7 {
		s.SecurityMetadata.IsSuspicious = true
	}
}

// RecordFailedAttempt records a failed authentication attempt
func (s *Session) RecordFailedAttempt() {
	s.SecurityMetadata.FailedAttempts++
	s.AddSecurityEvent("failed_attempt", "Failed authentication attempt", "medium")

	// Revoke session after too many failed attempts
	if s.SecurityMetadata.FailedAttempts >= 5 {
		s.Revoke("Too many failed authentication attempts")
	}
}

// UpdateLocation updates the session location
func (s *Session) UpdateLocation(location *SessionLocation) {
	s.Location = location
	s.UpdatedAt = time.Now()

	// Check for suspicious location changes
	if s.Location != nil && location != nil {
		if s.Location.Country != location.Country {
			s.AddSecurityEvent("location_change",
				fmt.Sprintf("Location changed from %s to %s", s.Location.Country, location.Country),
				"high")
		}
	}
}

// SetPermissions sets the session permissions
func (s *Session) SetPermissions(permissions []Permission) {
	s.Permissions = permissions
	s.UpdatedAt = time.Now()
}

// SetRoles sets the session roles
func (s *Session) SetRoles(roles []string) {
	s.Roles = roles
	s.UpdatedAt = time.Now()
}

// HasPermission checks if session has a specific permission
func (s *Session) HasPermission(permission Permission) bool {
	for _, p := range s.Permissions {
		if p == permission {
			return true
		}
	}
	return false
}

// HasRole checks if session has a specific role
func (s *Session) HasRole(role string) bool {
	for _, r := range s.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// Helper functions

func generateSessionID() SessionID {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// Crypto random failure is critical - panic is appropriate for security operations
		panic(fmt.Sprintf("CRITICAL: Failed to generate secure SessionID: %v", err))
	}
	return SessionID(fmt.Sprintf("sess_%s_%d",
		base64.RawURLEncoding.EncodeToString(b)[:16],
		time.Now().UnixNano()))
}

func generateSecureToken(length int) string {
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		// Crypto random failure is critical - panic is appropriate for security operations
		panic(fmt.Sprintf("CRITICAL: Failed to generate secure token: %v", err))
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func isValidSessionType(sessionType SessionType) bool {
	switch sessionType {
	case SessionTypeWeb, SessionTypeMobile, SessionTypeAPI, SessionTypeDesktop, SessionTypeCLI:
		return true
	default:
		return false
	}
}

func isValidSessionStatus(status SessionStatus) bool {
	switch status {
	case SessionStatusActive, SessionStatusExpired, SessionStatusRevoked, SessionStatusInactive:
		return true
	default:
		return false
	}
}

func getTimeoutsForType(sessionType SessionType) (idle time.Duration, absolute time.Duration) {
	// Security-focused timeout configuration
	switch sessionType {
	case SessionTypeWeb:
		return 30 * time.Minute, 8 * time.Hour
	case SessionTypeMobile:
		return 7 * 24 * time.Hour, 30 * 24 * time.Hour // Mobile sessions last longer
	case SessionTypeAPI:
		return 1 * time.Hour, 24 * time.Hour
	case SessionTypeDesktop:
		return 2 * time.Hour, 12 * time.Hour
	case SessionTypeCLI:
		return 15 * time.Minute, 1 * time.Hour
	default:
		return 15 * time.Minute, 1 * time.Hour // Conservative defaults
	}
}

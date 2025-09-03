package use_cases

import (
	"context"
	"net"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
)

// EventPublisher defines the interface for publishing domain events
type EventPublisher interface {
	// Publish publishes an event with the given topic and payload
	Publish(topic string, payload map[string]interface{}) error

	// PublishAsync publishes an event asynchronously
	PublishAsync(topic string, payload map[string]interface{}) error
}

// Validator defines the interface for request validation
type Validator interface {
	// Validate validates a struct based on validation tags
	Validate(s interface{}) error

	// ValidateField validates a single field
	ValidateField(field interface{}, tag string) error
}

// MFAService defines the interface for multi-factor authentication
type MFAService interface {
	// GenerateSecret generates a new MFA secret
	GenerateSecret(mfaType entities.MFAType, identifier string) (string, error)

	// GenerateChallenge generates an MFA challenge
	GenerateChallenge(mfaType entities.MFAType, secret string) (string, error)

	// VerifyCode verifies an MFA code
	VerifyCode(mfaType entities.MFAType, secret, code string) bool

	// VerifyBackupCode verifies a backup code and marks it as used
	VerifyBackupCode(backupCodes []string, code string) bool

	// GenerateQRCode generates a QR code for TOTP setup
	GenerateQRCode(secret, identifier string) (string, error)

	// GenerateBackupCodes generates backup codes
	GenerateBackupCodes(count int) []string
}

// GeoLocationService defines the interface for geo-location services
type GeoLocationService interface {
	// GetLocation gets location information for an IP address
	GetLocation(ip net.IP) (*entities.SessionLocation, error)

	// IsRiskyLocation checks if a location is considered risky
	IsRiskyLocation(location *entities.SessionLocation) bool

	// GetISPInfo gets ISP information for an IP address
	GetISPInfo(ip net.IP) (string, string, error) // ISP name, ASN
}

// EmailService defines the interface for email operations
type EmailService interface {
	// SendVerificationEmail sends an email verification email
	SendVerificationEmail(to, username, verificationToken string) error

	// SendPasswordResetEmail sends a password reset email
	SendPasswordResetEmail(to, username, resetToken string) error

	// SendMFAEnabledEmail sends an MFA enabled notification email
	SendMFAEnabledEmail(to, username string, mfaType entities.MFAType) error

	// SendSuspiciousLoginEmail sends a suspicious login alert email
	SendSuspiciousLoginEmail(to, username string, location *entities.SessionLocation, ip net.IP) error

	// SendPasswordChangedEmail sends a password changed notification email
	SendPasswordChangedEmail(to, username string) error

	// SendAccountLockedEmail sends an account locked notification email
	SendAccountLockedEmail(to, username string, unlockTime *time.Time) error
}

// SMSService defines the interface for SMS operations
type SMSService interface {
	// SendMFACode sends an MFA code via SMS
	SendMFACode(to, code string) error

	// SendPasswordResetCode sends a password reset code via SMS
	SendPasswordResetCode(to, code string) error

	// SendSuspiciousLoginAlert sends a suspicious login alert via SMS
	SendSuspiciousLoginAlert(to string, location *entities.SessionLocation) error
}

// OAuth2Service defines the interface for OAuth2/OIDC operations
type OAuth2Service interface {
	// GetAuthorizationURL gets the authorization URL for a provider
	GetAuthorizationURL(provider, state, redirectURI string) (string, error)

	// ExchangeCodeForToken exchanges an authorization code for tokens
	ExchangeCodeForToken(provider, code, redirectURI string) (*OAuth2TokenResponse, error)

	// GetUserInfo gets user information from the provider
	GetUserInfo(provider, accessToken string) (*OAuth2UserInfo, error)

	// RefreshToken refreshes an OAuth2 token
	RefreshToken(provider, refreshToken string) (*OAuth2TokenResponse, error)

	// RevokeToken revokes an OAuth2 token
	RevokeToken(provider, token string) error
}

// OAuth2TokenResponse represents an OAuth2 token response
type OAuth2TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	Scope        string `json:"scope,omitempty"`
}

// OAuth2UserInfo represents user information from OAuth2 provider
type OAuth2UserInfo struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Username    string `json:"username,omitempty"`
	FirstName   string `json:"first_name,omitempty"`
	LastName    string `json:"last_name,omitempty"`
	DisplayName string `json:"display_name,omitempty"`
	Avatar      string `json:"avatar,omitempty"`
	Verified    bool   `json:"verified"`
}

// WebAuthnService defines the interface for WebAuthn operations
type WebAuthnService interface {
	// BeginRegistration begins WebAuthn credential registration
	BeginRegistration(userID entities.UserID, username, displayName string) (*WebAuthnRegistrationOptions, error)

	// FinishRegistration finishes WebAuthn credential registration
	FinishRegistration(userID entities.UserID, response *WebAuthnRegistrationResponse) (*entities.WebAuthnCredential, error)

	// BeginAuthentication begins WebAuthn authentication
	BeginAuthentication(userID entities.UserID) (*WebAuthnAuthenticationOptions, error)

	// FinishAuthentication finishes WebAuthn authentication
	FinishAuthentication(userID entities.UserID, response *WebAuthnAuthenticationResponse) (*entities.WebAuthnCredential, error)

	// GetCredentials gets WebAuthn credentials for a user
	GetCredentials(userID entities.UserID) ([]*entities.WebAuthnCredential, error)

	// DeleteCredential deletes a WebAuthn credential
	DeleteCredential(userID entities.UserID, credentialID string) error
}

// WebAuthnRegistrationOptions represents WebAuthn registration options
type WebAuthnRegistrationOptions struct {
	PublicKey             PublicKeyCredentialCreationOptions `json:"publicKey"`
	Challenge             string                             `json:"challenge"`
	RegistrationSessionID string                             `json:"registration_session_id"`
}

// WebAuthnAuthenticationOptions represents WebAuthn authentication options
type WebAuthnAuthenticationOptions struct {
	PublicKey               PublicKeyCredentialRequestOptions `json:"publicKey"`
	Challenge               string                            `json:"challenge"`
	AuthenticationSessionID string                            `json:"authentication_session_id"`
}

// PublicKeyCredentialCreationOptions represents WebAuthn creation options
type PublicKeyCredentialCreationOptions struct {
	RP                     RelyingParty                    `json:"rp"`
	User                   UserEntity                      `json:"user"`
	Challenge              []byte                          `json:"challenge"`
	PubKeyCredParams       []PublicKeyCredentialParameters `json:"pubKeyCredParams"`
	Timeout                int64                           `json:"timeout,omitempty"`
	ExcludeCredentials     []PublicKeyCredentialDescriptor `json:"excludeCredentials,omitempty"`
	AuthenticatorSelection AuthenticatorSelectionCriteria  `json:"authenticatorSelection,omitempty"`
	Attestation            string                          `json:"attestation,omitempty"`
}

// PublicKeyCredentialRequestOptions represents WebAuthn request options
type PublicKeyCredentialRequestOptions struct {
	Challenge        []byte                          `json:"challenge"`
	Timeout          int64                           `json:"timeout,omitempty"`
	RPID             string                          `json:"rpId,omitempty"`
	AllowCredentials []PublicKeyCredentialDescriptor `json:"allowCredentials,omitempty"`
	UserVerification string                          `json:"userVerification,omitempty"`
}

// RelyingParty represents the relying party
type RelyingParty struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// UserEntity represents the user entity for WebAuthn
type UserEntity struct {
	ID          []byte `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
}

// PublicKeyCredentialParameters represents credential parameters
type PublicKeyCredentialParameters struct {
	Type string `json:"type"`
	Alg  int    `json:"alg"`
}

// PublicKeyCredentialDescriptor represents a credential descriptor
type PublicKeyCredentialDescriptor struct {
	Type       string   `json:"type"`
	ID         []byte   `json:"id"`
	Transports []string `json:"transports,omitempty"`
}

// AuthenticatorSelectionCriteria represents authenticator selection criteria
type AuthenticatorSelectionCriteria struct {
	AuthenticatorAttachment string `json:"authenticatorAttachment,omitempty"`
	RequireResidentKey      bool   `json:"requireResidentKey,omitempty"`
	UserVerification        string `json:"userVerification,omitempty"`
}

// WebAuthnRegistrationResponse represents a WebAuthn registration response
type WebAuthnRegistrationResponse struct {
	ID       string                           `json:"id"`
	RawID    []byte                           `json:"rawId"`
	Response AuthenticatorAttestationResponse `json:"response"`
	Type     string                           `json:"type"`
}

// WebAuthnAuthenticationResponse represents a WebAuthn authentication response
type WebAuthnAuthenticationResponse struct {
	ID       string                         `json:"id"`
	RawID    []byte                         `json:"rawId"`
	Response AuthenticatorAssertionResponse `json:"response"`
	Type     string                         `json:"type"`
}

// AuthenticatorAttestationResponse represents an attestation response
type AuthenticatorAttestationResponse struct {
	ClientDataJSON    []byte `json:"clientDataJSON"`
	AttestationObject []byte `json:"attestationObject"`
}

// AuthenticatorAssertionResponse represents an assertion response
type AuthenticatorAssertionResponse struct {
	ClientDataJSON    []byte `json:"clientDataJSON"`
	AuthenticatorData []byte `json:"authenticatorData"`
	Signature         []byte `json:"signature"`
	UserHandle        []byte `json:"userHandle,omitempty"`
}

// PasswordService defines the interface for password operations
type PasswordService interface {
	// GenerateResetToken generates a password reset token
	GenerateResetToken(userID entities.UserID) (string, error)

	// ValidateResetToken validates a password reset token
	ValidateResetToken(token string) (entities.UserID, error)

	// CheckPasswordStrength checks password strength
	CheckPasswordStrength(password string) (*PasswordStrengthResult, error)

	// GeneratePassword generates a secure password
	GeneratePassword(length int, includeSymbols bool) string

	// IsPasswordCompromised checks if a password is in breach databases
	IsPasswordCompromised(password string) (bool, error)
}

// PasswordStrengthResult represents password strength assessment
type PasswordStrengthResult struct {
	Score       int      `json:"score"`         // 0-100
	Level       string   `json:"level"`         // weak, fair, good, strong
	Suggestions []string `json:"suggestions"`   // Improvement suggestions
	TimeToCrack string   `json:"time_to_crack"` // Estimated time to crack
}

// RateLimitService defines the interface for rate limiting
type RateLimitService interface {
	// IsAllowed checks if an action is allowed under rate limits
	IsAllowed(ctx context.Context, key string, limit int, window time.Duration) (bool, error)

	// GetRemaining gets remaining attempts
	GetRemaining(ctx context.Context, key string, limit int, window time.Duration) (int, error)

	// Reset resets rate limit for a key
	Reset(ctx context.Context, key string) error

	// Block blocks a key for a specific duration
	Block(ctx context.Context, key string, duration time.Duration) error
}

// AuditService defines the interface for audit operations
type AuditService interface {
	// Log creates an audit log entry
	Log(ctx context.Context, action entities.AuditAction, resource string, userID entities.UserID, details map[string]interface{}) error

	// LogWithContext creates an audit log entry with request context
	LogWithContext(ctx context.Context, action entities.AuditAction, resource string, userID entities.UserID, reqCtx RequestContext, details map[string]interface{}) error

	// GetUserAuditTrail gets audit trail for a user
	GetUserAuditTrail(ctx context.Context, userID entities.UserID, limit int) ([]*entities.AuditLog, error)

	// ExportAuditLogs exports audit logs for compliance
	ExportAuditLogs(ctx context.Context, filter repositories.AuditLogFilter, format string) ([]byte, error)
}

// NotificationService defines the interface for notifications
type NotificationService interface {
	// SendNotification sends a notification to a user
	SendNotification(ctx context.Context, userID entities.UserID, notification *Notification) error

	// SendBulkNotification sends notifications to multiple users
	SendBulkNotification(ctx context.Context, userIDs []entities.UserID, notification *Notification) error

	// GetNotifications gets notifications for a user
	GetNotifications(ctx context.Context, userID entities.UserID, limit int) ([]*Notification, error)

	// MarkAsRead marks notifications as read
	MarkAsRead(ctx context.Context, userID entities.UserID, notificationIDs []string) error
}

// Notification represents a notification
type Notification struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Title     string                 `json:"title"`
	Message   string                 `json:"message"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Priority  string                 `json:"priority"` // low, medium, high, urgent
	Channels  []string               `json:"channels"` // email, sms, push, in_app
	ExpiresAt *time.Time             `json:"expires_at,omitempty"`
}

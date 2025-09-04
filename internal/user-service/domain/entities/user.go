package entities

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

// UserID represents a unique identifier for a user
type UserID string

// UserStatus represents the current state of a user account
type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusInactive  UserStatus = "inactive"
	UserStatusSuspended UserStatus = "suspended"
	UserStatusDeleted   UserStatus = "deleted"
	UserStatusPending   UserStatus = "pending"
)

// MFAType represents the type of multi-factor authentication
type MFAType string

const (
	MFATypeNone     MFAType = "none"
	MFATypeTOTP     MFAType = "totp"
	MFATypeWebAuthn MFAType = "webauthn"
	MFATypeSMS      MFAType = "sms"
	MFATypeEmail    MFAType = "email"
)

// RiskLevel represents the risk level of an operation
type RiskLevel string

const (
	RiskLevelLow      RiskLevel = "low"
	RiskLevelMedium   RiskLevel = "medium"
	RiskLevelHigh     RiskLevel = "high"
	RiskLevelCritical RiskLevel = "critical"
)

// User represents a user entity with ULTRATHINK security
type User struct {
	ID                  UserID                 `json:"id"`
	Email               string                 `json:"email"`
	Username            string                 `json:"username"`
	PasswordHash        string                 `json:"-"` // Never expose
	PasswordSalt        string                 `json:"-"` // Argon2id salt
	FirstName           string                 `json:"first_name"`
	LastName            string                 `json:"last_name"`
	DisplayName         string                 `json:"display_name"`
	Avatar              string                 `json:"avatar_url,omitempty"`
	Status              UserStatus             `json:"status"`
	EmailVerified       bool                   `json:"email_verified"`
	PhoneNumber         string                 `json:"phone_number,omitempty"`
	PhoneVerified       bool                   `json:"phone_verified"`
	MFAEnabled          bool                   `json:"mfa_enabled"`
	MFAType             MFAType                `json:"mfa_type"`
	MFASecret           string                 `json:"-"` // Encrypted TOTP secret
	MFABackupCodes      []string               `json:"-"` // Encrypted backup codes
	WebAuthnCredentials []WebAuthnCredential   `json:"-"` // WebAuthn credentials
	Roles               []string               `json:"roles"`
	Permissions         []string               `json:"permissions"`
	Metadata            map[string]interface{} `json:"metadata,omitempty"`
	LastLoginAt         *time.Time             `json:"last_login_at,omitempty"`
	LastLoginIP         net.IP                 `json:"last_login_ip,omitempty"`
	LastLoginDevice     string                 `json:"last_login_device,omitempty"`
	FailedAttempts      int                    `json:"-"`
	LockedUntil         *time.Time             `json:"-"`
	PasswordChangedAt   time.Time              `json:"password_changed_at"`
	MustChangePassword  bool                   `json:"must_change_password"`
	AcceptedTermsAt     *time.Time             `json:"accepted_terms_at,omitempty"`
	AcceptedTermsIP     net.IP                 `json:"accepted_terms_ip,omitempty"`
	Preferences         UserPreferences        `json:"preferences"`
	CreatedAt           time.Time              `json:"created_at"`
	UpdatedAt           time.Time              `json:"updated_at"`
	DeletedAt           *time.Time             `json:"deleted_at,omitempty"`
}

// WebAuthnCredential represents a WebAuthn credential
type WebAuthnCredential struct {
	ID              string     `json:"id"`
	PublicKey       []byte     `json:"-"`
	AttestationType string     `json:"attestation_type"`
	Transport       []string   `json:"transport"`
	BackupEligible  bool       `json:"backup_eligible"`
	BackupState     bool       `json:"backup_state"`
	CreatedAt       time.Time  `json:"created_at"`
	LastUsedAt      *time.Time `json:"last_used_at,omitempty"`
	Name            string     `json:"name"`
}

// UserPreferences represents user preferences
type UserPreferences struct {
	Language      string                  `json:"language"`
	Timezone      string                  `json:"timezone"`
	Theme         string                  `json:"theme"`
	Notifications NotificationPreferences `json:"notifications"`
	Privacy       PrivacySettings         `json:"privacy"`
}

// NotificationPreferences represents notification settings
type NotificationPreferences struct {
	Email          bool `json:"email"`
	SMS            bool `json:"sms"`
	Push           bool `json:"push"`
	SecurityAlerts bool `json:"security_alerts"`
	ProductUpdates bool `json:"product_updates"`
}

// PrivacySettings represents privacy settings
type PrivacySettings struct {
	ProfileVisible bool `json:"profile_visible"`
	ShowEmail      bool `json:"show_email"`
	ShowLastSeen   bool `json:"show_last_seen"`
	AllowAnalytics bool `json:"allow_analytics"`
}

// Argon2 parameters for ULTRATHINK security
type Argon2Params struct {
	Memory      uint32
	Iterations  uint32
	Parallelism uint8
	SaltLength  uint32
	KeyLength   uint32
}

// DefaultArgon2Params returns secure default parameters
func DefaultArgon2Params() *Argon2Params {
	return &Argon2Params{
		Memory:      64 * 1024, // 64 MB
		Iterations:  3,
		Parallelism: 2,
		SaltLength:  16,
		KeyLength:   32,
	}
}

// NewUser creates a new user with ULTRATHINK validation
func NewUser(email, username string) (*User, error) {
	// ULTRATHINK: Input validation
	if email == "" {
		return nil, fmt.Errorf("email cannot be empty")
	}
	if !isValidEmail(email) {
		return nil, fmt.Errorf("invalid email format")
	}
	if username == "" {
		return nil, fmt.Errorf("username cannot be empty")
	}
	if !isValidUsername(username) {
		return nil, fmt.Errorf("invalid username format")
	}

	now := time.Now()
	userID := generateUserID(email)

	return &User{
		ID:                 userID,
		Email:              strings.ToLower(email),
		Username:           username,
		Status:             UserStatusPending,
		EmailVerified:      false,
		PhoneVerified:      false,
		MFAEnabled:         false,
		MFAType:            MFATypeNone,
		Roles:              []string{"user"},
		Permissions:        []string{},
		Metadata:           make(map[string]interface{}),
		FailedAttempts:     0,
		PasswordChangedAt:  now,
		MustChangePassword: false,
		Preferences: UserPreferences{
			Language: "en",
			Timezone: "UTC",
			Theme:    "light",
			Notifications: NotificationPreferences{
				Email:          true,
				SMS:            false,
				Push:           true,
				SecurityAlerts: true,
				ProductUpdates: false,
			},
			Privacy: PrivacySettings{
				ProfileVisible: true,
				ShowEmail:      false,
				ShowLastSeen:   true,
				AllowAnalytics: true,
			},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// Validate validates the user entity
func (u *User) Validate() error {
	// ULTRATHINK: Comprehensive validation
	if u.ID == "" {
		return fmt.Errorf("user ID cannot be empty")
	}
	if u.Email == "" {
		return fmt.Errorf("email cannot be empty")
	}
	if !isValidEmail(u.Email) {
		return fmt.Errorf("invalid email format")
	}
	if u.Username == "" {
		return fmt.Errorf("username cannot be empty")
	}
	if !isValidUsername(u.Username) {
		return fmt.Errorf("invalid username format")
	}
	if !isValidUserStatus(u.Status) {
		return fmt.Errorf("invalid user status")
	}
	if u.MFAEnabled && !isValidMFAType(u.MFAType) {
		return fmt.Errorf("invalid MFA type")
	}
	return nil
}

// SetPassword sets the user password with Argon2id hashing
func (u *User) SetPassword(password string) error {
	// ULTRATHINK: Password strength validation
	if err := validatePasswordStrength(password); err != nil {
		return fmt.Errorf("password validation failed: %w", err)
	}

	params := DefaultArgon2Params()
	salt := make([]byte, params.SaltLength)
	if _, err := rand.Read(salt); err != nil {
		return fmt.Errorf("failed to generate salt: %w", err)
	}

	hash := argon2.IDKey([]byte(password), salt, params.Iterations, params.Memory, params.Parallelism, params.KeyLength)

	u.PasswordSalt = base64.RawStdEncoding.EncodeToString(salt)
	u.PasswordHash = base64.RawStdEncoding.EncodeToString(hash)
	u.PasswordChangedAt = time.Now()
	u.UpdatedAt = time.Now()

	return nil
}

// VerifyPassword verifies the user password
func (u *User) VerifyPassword(password string) bool {
	salt, err := base64.RawStdEncoding.DecodeString(u.PasswordSalt)
	if err != nil {
		return false
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(u.PasswordHash)
	if err != nil {
		return false
	}

	params := DefaultArgon2Params()
	hash := argon2.IDKey([]byte(password), salt, params.Iterations, params.Memory, params.Parallelism, params.KeyLength)

	// Constant time comparison to prevent timing attacks
	if len(hash) != len(expectedHash) {
		return false
	}

	result := byte(0)
	for i := range hash {
		result |= hash[i] ^ expectedHash[i]
	}

	return result == 0
}

// IsLocked checks if the user account is locked
func (u *User) IsLocked() bool {
	if u.LockedUntil == nil {
		return false
	}
	return time.Now().Before(*u.LockedUntil)
}

// RecordFailedAttempt records a failed login attempt
func (u *User) RecordFailedAttempt() {
	u.FailedAttempts++
	u.UpdatedAt = time.Now()

	// ULTRATHINK: Progressive lockout
	if u.FailedAttempts >= 5 {
		lockDuration := time.Duration(u.FailedAttempts-4) * 5 * time.Minute
		if lockDuration > 24*time.Hour {
			lockDuration = 24 * time.Hour
		}
		lockUntil := time.Now().Add(lockDuration)
		u.LockedUntil = &lockUntil
	}
}

// RecordSuccessfulLogin records a successful login
func (u *User) RecordSuccessfulLogin(ip net.IP, device string) {
	now := time.Now()
	u.LastLoginAt = &now
	u.LastLoginIP = ip
	u.LastLoginDevice = device
	u.FailedAttempts = 0
	u.LockedUntil = nil
	u.UpdatedAt = now
}

// EnableMFA enables multi-factor authentication
func (u *User) EnableMFA(mfaType MFAType, secret string) error {
	if !isValidMFAType(mfaType) {
		return fmt.Errorf("invalid MFA type")
	}

	u.MFAEnabled = true
	u.MFAType = mfaType
	u.MFASecret = secret // Should be encrypted before storage
	u.UpdatedAt = time.Now()

	// Generate backup codes
	u.GenerateBackupCodes()

	return nil
}

// GenerateBackupCodes generates MFA backup codes
func (u *User) GenerateBackupCodes() []string {
	codes := make([]string, 10)
	for i := range codes {
		b := make([]byte, 8)
		rand.Read(b)
		codes[i] = base64.RawURLEncoding.EncodeToString(b)
	}
	u.MFABackupCodes = codes // Should be encrypted before storage
	return codes
}

// DisableMFA disables multi-factor authentication
func (u *User) DisableMFA() {
	u.MFAEnabled = false
	u.MFAType = MFATypeNone
	u.MFASecret = ""
	u.MFABackupCodes = []string{}
	u.WebAuthnCredentials = []WebAuthnCredential{}
	u.UpdatedAt = time.Now()
}

// HasRole checks if user has a specific role
func (u *User) HasRole(role string) bool {
	for _, r := range u.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// HasPermission checks if user has a specific permission
func (u *User) HasPermission(permission string) bool {
	for _, p := range u.Permissions {
		if p == permission {
			return true
		}
	}
	return false
}

// IsActive checks if the user is active
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

// IsMFAEnabled checks if MFA is enabled
func (u *User) IsMFAEnabled() bool {
	return u.MFAEnabled
}

// AddRole adds a role to the user
func (u *User) AddRole(role string) {
	if !u.HasRole(role) {
		u.Roles = append(u.Roles, role)
		u.UpdatedAt = time.Now()
	}
}

// RemoveRole removes a role from the user
func (u *User) RemoveRole(role string) {
	roles := []string{}
	for _, r := range u.Roles {
		if r != role {
			roles = append(roles, r)
		}
	}
	u.Roles = roles
	u.UpdatedAt = time.Now()
}

// SoftDelete performs a soft delete on the user
func (u *User) SoftDelete() {
	now := time.Now()
	u.Status = UserStatusDeleted
	u.DeletedAt = &now
	u.UpdatedAt = now
}

// Restore restores a soft-deleted user
func (u *User) Restore() {
	u.Status = UserStatusActive
	u.DeletedAt = nil
	u.UpdatedAt = time.Now()
}

// Helper functions

func generateUserID(email string) UserID {
	b := make([]byte, 16)
	rand.Read(b)
	return UserID(fmt.Sprintf("user_%s_%s",
		strings.Split(email, "@")[0],
		base64.RawURLEncoding.EncodeToString(b)[:8]))
}

func isValidEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(pattern, email)
	return matched
}

func isValidUsername(username string) bool {
	pattern := `^[a-zA-Z0-9_-]{3,32}$`
	matched, _ := regexp.MatchString(pattern, username)
	return matched
}

func isValidUserStatus(status UserStatus) bool {
	switch status {
	case UserStatusActive, UserStatusInactive, UserStatusSuspended, UserStatusDeleted, UserStatusPending:
		return true
	default:
		return false
	}
}

func isValidMFAType(mfaType MFAType) bool {
	switch mfaType {
	case MFATypeNone, MFATypeTOTP, MFATypeWebAuthn, MFATypeSMS, MFATypeEmail:
		return true
	default:
		return false
	}
}

func validatePasswordStrength(password string) error {
	// ULTRATHINK: Enterprise password requirements
	if len(password) < 12 {
		return fmt.Errorf("password must be at least 12 characters long")
	}

	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, char := range password {
		switch {
		case 'A' <= char && char <= 'Z':
			hasUpper = true
		case 'a' <= char && char <= 'z':
			hasLower = true
		case '0' <= char && char <= '9':
			hasDigit = true
		case strings.ContainsRune("!@#$%^&*()_+-=[]{}|;:,.<>?", char):
			hasSpecial = true
		}
	}

	if !hasUpper {
		return fmt.Errorf("password must contain at least one uppercase letter")
	}
	if !hasLower {
		return fmt.Errorf("password must contain at least one lowercase letter")
	}
	if !hasDigit {
		return fmt.Errorf("password must contain at least one digit")
	}
	if !hasSpecial {
		return fmt.Errorf("password must contain at least one special character")
	}

	return nil
}

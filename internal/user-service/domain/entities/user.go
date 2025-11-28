package entities

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net"
	"strings"
	"time"
)

// UserID represents a unique identifier for a user
type UserID string

// UserStatus represents the current state of a user account
type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusInactive  UserStatus = "inactive"
	UserStatusSuspended UserStatus = "suspended"
	UserStatusLocked    UserStatus = "locked"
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

// User represents a user entity with enterprise security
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

// NewUserBasic creates a new user with basic parameters and comprehensive validation
func NewUserBasic(email, username string) (*User, error) {
	// Input validation
	if err := validateBasicUserInput(email, username); err != nil {
		return nil, err
	}

	now := time.Now()
	userID := generateUserID(email)

	user := createBaseUser(userID, email, username, now)
	user.setDefaultPreferences()

	return user, nil
}

// validateBasicUserInput validates email and username for user creation
func validateBasicUserInput(email, username string) error {
	if email == "" {
		return fmt.Errorf("email cannot be empty")
	}
	if !isValidEmail(email) {
		return fmt.Errorf("invalid email format")
	}
	if username == "" {
		return fmt.Errorf("username cannot be empty")
	}
	if !isValidUsername(username) {
		return fmt.Errorf("invalid username format")
	}
	return nil
}

// createBaseUser creates a basic user structure with core fields
func createBaseUser(userID UserID, email, username string, now time.Time) *User {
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
		CreatedAt:          now,
		UpdatedAt:          now,
	}
}

// setDefaultPreferences sets default user preferences
func (u *User) setDefaultPreferences() {
	u.Preferences = UserPreferences{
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
	}
}

// NewUser creates a new user from UserCreation struct with comprehensive validation
func NewUser(creation UserCreation) (*User, error) {
	// Input validation
	if err := validateUserCreation(creation); err != nil {
		return nil, err
	}

	now := time.Now()
	userID := generateUserID(creation.Email)

	// Hash password
	passwordHash, err := hashPassword(creation.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := createCompleteUser(creation, userID, passwordHash, now)
	user.setDefaultPreferences()

	return user, nil
}

// validateUserCreation validates all fields of UserCreation struct
func validateUserCreation(creation UserCreation) error {
	if creation.Email == "" {
		return fmt.Errorf("email cannot be empty")
	}
	if !isValidEmail(creation.Email) {
		return fmt.Errorf("invalid email format")
	}
	if creation.Username == "" {
		return fmt.Errorf("username cannot be empty")
	}
	if !isValidUsername(creation.Username) {
		return fmt.Errorf("invalid username format")
	}
	if creation.Password == "" {
		return fmt.Errorf("password cannot be empty")
	}
	if !isValidPassword(creation.Password) {
		return fmt.Errorf("password does not meet security requirements")
	}
	return nil
}

// createCompleteUser creates a complete user with all fields from UserCreation
func createCompleteUser(creation UserCreation, userID UserID, passwordHash string, now time.Time) *User {
	roles := creation.RoleIDs
	if len(roles) == 0 {
		roles = []string{"user"}
	}

	// Split the combined salt$hash format into separate fields
	var salt, hash string
	parts := strings.Split(passwordHash, "$")
	if len(parts) == 2 {
		salt = parts[0]
		hash = parts[1]
	} else {
		// Fallback: treat the whole string as hash (for backwards compatibility)
		hash = passwordHash
	}

	return &User{
		ID:                 userID,
		Email:              strings.ToLower(creation.Email),
		Username:           creation.Username,
		PasswordHash:       hash,
		PasswordSalt:       salt,
		FirstName:          creation.FirstName,
		LastName:           creation.LastName,
		Status:             UserStatusPending,
		EmailVerified:      false,
		PhoneVerified:      false,
		MFAEnabled:         false,
		MFAType:            MFATypeNone,
		Roles:              roles,
		Permissions:        []string{},
		Metadata:           make(map[string]interface{}),
		FailedAttempts:     0,
		PasswordChangedAt:  now,
		MustChangePassword: false,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
}

// Validate validates the user entity
func (u *User) Validate() error {
	// Comprehensive validation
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

	// Progressive lockout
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
	if string(mfaType) == "" {
		return fmt.Errorf("MFA type cannot be empty")
	}

	if secret == "" {
		return fmt.Errorf("MFA secret cannot be empty")
	}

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
		if _, err := rand.Read(b); err != nil {
			// Crypto random failure is critical - panic is appropriate for security operations
			panic(fmt.Sprintf("CRITICAL: Failed to generate secure MFA backup codes: %v", err))
		}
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

// CanAuthenticate checks if the user can authenticate (active and not locked)
func (u *User) CanAuthenticate() bool {
	return u.Status == UserStatusActive && !u.IsLocked()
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

// IncrementFailedLogin increments the failed login attempts (alias for RecordFailedAttempt)
func (u *User) IncrementFailedLogin() {
	u.RecordFailedAttempt()
}

// UpdateLastLogin updates the last login information with current time and IP
func (u *User) UpdateLastLogin() {
	now := time.Now()
	u.LastLoginAt = &now
	u.FailedAttempts = 0
	u.LockedUntil = nil
	u.UpdatedAt = now
}

// UpdateLastLoginWithDetails updates the last login information with detailed context
func (u *User) UpdateLastLoginWithDetails(ip net.IP, device string) {
	now := time.Now()
	u.LastLoginAt = &now
	u.LastLoginIP = ip
	u.LastLoginDevice = device
	u.FailedAttempts = 0
	u.LockedUntil = nil
	u.UpdatedAt = now
}

// UnlockAccount unlocks a user account
func (u *User) UnlockAccount() {
	u.Status = UserStatusActive
	u.FailedAttempts = 0
	u.LockedUntil = nil
	u.UpdatedAt = time.Now()
}

// GetFullName returns the user's full name
func (u *User) GetFullName() string {
	if u.FirstName != "" && u.LastName != "" {
		return u.FirstName + " " + u.LastName
	}
	if u.FirstName != "" {
		return u.FirstName
	}
	if u.LastName != "" {
		return u.LastName
	}
	return ""
}

package entities

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

// UserID represents a unique identifier for a user
type UserID string

// MFAType represents the type of multi-factor authentication
type MFAType string

const (
	MFATypeTOTP     MFAType = "totp"
	MFATypeWebAuthn MFAType = "webauthn"
	MFATypeSMS      MFAType = "sms"
	MFATypeEmail    MFAType = "email"
)

// UserPreferences represents user preferences
type UserPreferences struct {
	Theme      string `json:"theme"`
	Language   string `json:"language"`
	Timezone   string `json:"timezone"`
	DateFormat string `json:"date_format"`
	TimeFormat string `json:"time_format"`
}

// WebAuthnCredential represents a WebAuthn credential
type WebAuthnCredential struct {
	ID        string    `json:"id"`
	UserID    UserID    `json:"user_id"`
	PublicKey []byte    `json:"public_key"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// User represents a user entity with enterprise features
// ULTRATHINK: Enterprise user management with MFA, RBAC, audit trails
type User struct {
	// Primary identifiers
	ID       UserID `json:"id" db:"id"`
	Email    string `json:"email" db:"email"`
	Username string `json:"username" db:"username"`

	// Authentication
	PasswordHash   string   `json:"-" db:"password_hash"`
	MFASecret      string   `json:"-" db:"mfa_secret"`
	MFAType        MFAType  `json:"mfa_type" db:"mfa_type"`
	MFAEnabled     bool     `json:"mfa_enabled" db:"mfa_enabled"`
	MFABackupCodes []string `json:"-" db:"mfa_backup_codes"`

	// Personal information
	FirstName     string `json:"first_name" db:"first_name"`
	LastName      string `json:"last_name" db:"last_name"`
	DisplayName   string `json:"display_name" db:"display_name"`
	Avatar        string `json:"avatar" db:"avatar"`
	EmailVerified bool   `json:"email_verified" db:"email_verified"`

	// Status and timestamps
	Status      UserStatus `json:"status" db:"status"`
	LastLoginAt *time.Time `json:"last_login_at" db:"last_login_at"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`

	// Security fields
	FailedLoginAttempts int        `json:"failed_login_attempts" db:"failed_login_attempts"`
	LockedUntil         *time.Time `json:"locked_until" db:"locked_until"`
	PasswordChangedAt   time.Time  `json:"password_changed_at" db:"password_changed_at"`

	// Roles and permissions
	RoleIDs     []string         `json:"role_ids" db:"-"`
	Preferences *UserPreferences `json:"preferences,omitempty" db:"preferences"`
	Roles       []Role           `json:"roles,omitempty" db:"-"`

	// Audit fields
	CreatedBy string `json:"created_by" db:"created_by"`
	UpdatedBy string `json:"updated_by" db:"updated_by"`
}

// UserStatus represents user account status
type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusInactive  UserStatus = "inactive"
	UserStatusSuspended UserStatus = "suspended"
	UserStatusLocked    UserStatus = "locked"
	UserStatusPending   UserStatus = "pending"
)

// UserCredentials represents login credentials
type UserCredentials struct {
	Email      string `json:"email" validate:"required,email"`
	Username   string `json:"username" validate:"omitempty,min=3,max=50"`
	Password   string `json:"password" validate:"required,min=8,max=128"`
	MFAToken   string `json:"mfa_token,omitempty" validate:"omitempty,len=6"`
	RememberMe bool   `json:"remember_me"`
}

// UserCreation represents user creation request
type UserCreation struct {
	Email     string   `json:"email" validate:"required,email"`
	Username  string   `json:"username" validate:"required,min=3,max=50"`
	Password  string   `json:"password" validate:"required,min=8,max=128"`
	FirstName string   `json:"first_name" validate:"required,min=1,max=100"`
	LastName  string   `json:"last_name" validate:"required,min=1,max=100"`
	RoleIDs   []string `json:"role_ids" validate:"omitempty"`
}

// UserUpdate represents user update request
type UserUpdate struct {
	Email     *string     `json:"email,omitempty" validate:"omitempty,email"`
	Username  *string     `json:"username,omitempty" validate:"omitempty,min=3,max=50"`
	FirstName *string     `json:"first_name,omitempty" validate:"omitempty,min=1,max=100"`
	LastName  *string     `json:"last_name,omitempty" validate:"omitempty,min=1,max=100"`
	Status    *UserStatus `json:"status,omitempty"`
	RoleIDs   []string    `json:"role_ids,omitempty"`
}

// PasswordChange represents password change request
type PasswordChange struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8,max=128"`
	MFAToken        string `json:"mfa_token,omitempty" validate:"omitempty,len=6"`
}

// MFASetup represents MFA setup request
type MFASetup struct {
	Secret      string   `json:"secret"`
	QRCodeURL   string   `json:"qr_code_url"`
	BackupCodes []string `json:"backup_codes"`
}

// NewUser creates a new user with validation
func NewUser(creation UserCreation) (*User, error) {
	// Validate email format
	if !isValidEmail(creation.Email) {
		return nil, fmt.Errorf("invalid email format")
	}

	// Validate username
	if !isValidUsername(creation.Username) {
		return nil, fmt.Errorf("invalid username format")
	}

	// Validate password strength
	if !isValidPassword(creation.Password) {
		return nil, fmt.Errorf("password does not meet security requirements")
	}

	now := time.Now()
	userID := generateUserID()

	// Hash password with Argon2id
	passwordHash, err := hashPassword(creation.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &User{
		ID:                userID,
		Email:             strings.ToLower(creation.Email),
		Username:          creation.Username,
		PasswordHash:      passwordHash,
		FirstName:         creation.FirstName,
		LastName:          creation.LastName,
		Status:            UserStatusPending,
		CreatedAt:         now,
		UpdatedAt:         now,
		PasswordChangedAt: now,
		RoleIDs:           creation.RoleIDs,
	}

	return user, nil
}

// Validate validates user entity
func (u *User) Validate() error {
	if u.ID == "" {
		return fmt.Errorf("user ID is required")
	}

	if !isValidEmail(u.Email) {
		return fmt.Errorf("invalid email format")
	}

	if !isValidUsername(u.Username) {
		return fmt.Errorf("invalid username format")
	}

	if u.PasswordHash == "" {
		return fmt.Errorf("password hash is required")
	}

	return nil
}

// IsActive checks if user is active
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

// IsLocked checks if user is locked
func (u *User) IsLocked() bool {
	if u.Status == UserStatusLocked {
		return true
	}

	if u.LockedUntil != nil && time.Now().Before(*u.LockedUntil) {
		return true
	}

	return false
}

// IsMFAEnabled checks if MFA is enabled
func (u *User) IsMFAEnabled() bool {
	return u.MFAEnabled && u.MFASecret != "" && u.MFAType != ""
}

// CanAuthenticate checks if user can authenticate
func (u *User) CanAuthenticate() bool {
	return u.IsActive() && !u.IsLocked()
}

// HasRole checks if user has specific role
func (u *User) HasRole(roleID string) bool {
	for _, id := range u.RoleIDs {
		if id == roleID {
			return true
		}
	}
	return false
}

// GetFullName returns user's full name
func (u *User) GetFullName() string {
	return strings.TrimSpace(u.FirstName + " " + u.LastName)
}

// UpdateLastLogin updates last login timestamp
func (u *User) UpdateLastLogin() {
	now := time.Now()
	u.LastLoginAt = &now
	u.UpdatedAt = now
	u.FailedLoginAttempts = 0
	u.LockedUntil = nil
}

// IncrementFailedLogin increments failed login attempts
func (u *User) IncrementFailedLogin() {
	u.FailedLoginAttempts++
	u.UpdatedAt = time.Now()

	// Lock account after 5 failed attempts for 30 minutes
	if u.FailedLoginAttempts >= 5 {
		lockUntil := time.Now().Add(30 * time.Minute)
		u.LockedUntil = &lockUntil
		u.Status = UserStatusLocked
	}
}

// UnlockAccount unlocks user account
func (u *User) UnlockAccount() {
	u.Status = UserStatusActive
	u.FailedLoginAttempts = 0
	u.LockedUntil = nil
	u.UpdatedAt = time.Now()
}

// ChangePassword changes user password
func (u *User) ChangePassword(newPassword string) error {
	if !isValidPassword(newPassword) {
		return fmt.Errorf("password does not meet security requirements")
	}

	passwordHash, err := hashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	u.PasswordHash = passwordHash
	u.PasswordChangedAt = time.Now()
	u.UpdatedAt = time.Now()

	return nil
}

// EnableMFA enables multi-factor authentication
func (u *User) EnableMFA(mfaType MFAType, secret string) error {
	if mfaType == "" {
		return fmt.Errorf("MFA type cannot be empty")
	}
	if secret == "" {
		return fmt.Errorf("MFA secret cannot be empty")
	}

	u.MFAType = mfaType
	u.MFASecret = secret
	u.MFAEnabled = true
	u.UpdatedAt = time.Now()
	return nil
}

// DisableMFA disables multi-factor authentication
func (u *User) DisableMFA() {
	u.MFASecret = ""
	u.MFAType = ""
	u.MFAEnabled = false
	u.UpdatedAt = time.Now()
}

// Utility functions

func generateUserID() UserID {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return UserID("usr_" + hex.EncodeToString(bytes))
}

func isValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

func isValidUsername(username string) bool {
	if len(username) < 3 || len(username) > 50 {
		return false
	}

	usernameRegex := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	return usernameRegex.MatchString(username)
}

func isValidPassword(password string) bool {
	if len(password) < 8 || len(password) > 128 {
		return false
	}

	// Check for at least one uppercase, lowercase, digit, and special character
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasDigit := regexp.MustCompile(`\d`).MatchString(password)
	hasSpecial := regexp.MustCompile(`[!@#$%^&*(),.?":{}|<>]`).MatchString(password)

	return hasUpper && hasLower && hasDigit && hasSpecial
}

func hashPassword(password string) (string, error) {
	// Generate random salt
	salt := make([]byte, 32)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	// Hash password with Argon2id
	hash := argon2.IDKey([]byte(password), salt, 3, 64*1024, 4, 32)

	// Combine salt and hash
	hashString := hex.EncodeToString(salt) + "$" + hex.EncodeToString(hash)

	return hashString, nil
}

// VerifyPassword verifies password against hash
func VerifyPassword(password, hash string) bool {
	parts := strings.Split(hash, "$")
	if len(parts) != 2 {
		return false
	}

	salt, err := hex.DecodeString(parts[0])
	if err != nil {
		return false
	}

	expectedHash, err := hex.DecodeString(parts[1])
	if err != nil {
		return false
	}

	// Hash provided password with same salt
	actualHash := argon2.IDKey([]byte(password), salt, 3, 64*1024, 4, 32)

	// Compare hashes
	if len(expectedHash) != len(actualHash) {
		return false
	}

	for i := 0; i < len(expectedHash); i++ {
		if expectedHash[i] != actualHash[i] {
			return false
		}
	}

	return true
}

// VerifyPassword verifies a password against the user's password hash
func (u *User) VerifyPassword(password string) bool {
	return VerifyPassword(password, u.PasswordHash)
}

// SetPassword sets the user's password by hashing it
func (u *User) SetPassword(password string) error {
	if !isValidPassword(password) {
		return fmt.Errorf("password does not meet security requirements")
	}

	passwordHash, err := hashPassword(password)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	u.PasswordHash = passwordHash
	u.PasswordChangedAt = time.Now()
	u.UpdatedAt = time.Now()

	return nil
}

// SoftDelete performs a soft delete on the user
func (u *User) SoftDelete() {
	u.Status = UserStatusInactive
	u.UpdatedAt = time.Now()
}

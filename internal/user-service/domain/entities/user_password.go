package entities

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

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

// SetPassword sets the user password with Argon2id hashing
func (u *User) SetPassword(password string) error {
	// ULTRATHINK: Password strength validation
	if err := validatePasswordStrength(password); err != nil {
		return fmt.Errorf("password does not meet security requirements")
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

// ChangePassword changes the user password with validation and hashing
func (u *User) ChangePassword(newPassword string) error {
	return u.SetPassword(newPassword)
}

func validatePasswordStrength(password string) error {
	// ULTRATHINK: Enterprise password requirements
	if len(password) < 12 {
		return fmt.Errorf("password must be at least 12 characters long")
	}

	charReqs := checkPasswordCharacterRequirements(password)
	return validateCharacterRequirements(charReqs)
}

type passwordCharReqs struct {
	hasUpper   bool
	hasLower   bool
	hasDigit   bool
	hasSpecial bool
}

func checkPasswordCharacterRequirements(password string) passwordCharReqs {
	var reqs passwordCharReqs
	for _, char := range password {
		switch {
		case 'A' <= char && char <= 'Z':
			reqs.hasUpper = true
		case 'a' <= char && char <= 'z':
			reqs.hasLower = true
		case '0' <= char && char <= '9':
			reqs.hasDigit = true
		case strings.ContainsRune("!@#$%^&*()_+-=[]{}|;:,.<>?", char):
			reqs.hasSpecial = true
		}
	}
	return reqs
}

func validateCharacterRequirements(reqs passwordCharReqs) error {
	if !reqs.hasUpper {
		return fmt.Errorf("password must contain at least one uppercase letter")
	}
	if !reqs.hasLower {
		return fmt.Errorf("password must contain at least one lowercase letter")
	}
	if !reqs.hasDigit {
		return fmt.Errorf("password must contain at least one digit")
	}
	if !reqs.hasSpecial {
		return fmt.Errorf("password must contain at least one special character")
	}
	return nil
}

// isValidPassword validates password using the password strength validator
func isValidPassword(password string) bool {
	return validatePasswordStrength(password) == nil
}

// hashPassword hashes a password using Argon2id with ULTRATHINK security
func hashPassword(password string) (string, error) {
	params := DefaultArgon2Params()

	// Generate salt
	salt := make([]byte, params.SaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("failed to generate salt: %w", err)
	}

	// Hash password with Argon2id
	hash := argon2.IDKey([]byte(password), salt, params.Iterations, params.Memory, params.Parallelism, params.KeyLength)

	// Encode salt and hash as base64 and return as salt$hash format
	encodedSalt := base64.RawStdEncoding.EncodeToString(salt)
	encodedHash := base64.RawStdEncoding.EncodeToString(hash)

	return fmt.Sprintf("%s$%s", encodedSalt, encodedHash), nil
}

// VerifyPassword verifies a password against a hash using Argon2id
func VerifyPassword(password, hash string) bool {
	// Split the hash into salt and hash parts
	parts := strings.Split(hash, "$")
	if len(parts) != 2 {
		return false
	}

	// Decode salt and hash from base64
	salt, err := base64.RawStdEncoding.DecodeString(parts[0])
	if err != nil {
		return false
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}

	// Hash the provided password with the same parameters
	params := DefaultArgon2Params()
	computedHash := argon2.IDKey([]byte(password), salt, params.Iterations, params.Memory, params.Parallelism, params.KeyLength)

	// Compare hashes in constant time
	return len(computedHash) == len(expectedHash) && constantTimeEqual(computedHash, expectedHash)
}

// constantTimeEqual performs constant-time comparison of two byte slices
func constantTimeEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}

	var result byte
	for i := 0; i < len(a); i++ {
		result |= a[i] ^ b[i]
	}

	return result == 0
}

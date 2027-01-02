package main

import (
	"crypto/rand"
	"fmt"
	"strings"
	"unicode"
)

// PasswordValidationResult represents the result of password validation
type PasswordValidationResult struct {
	Valid        bool                 `json:"valid"`
	Score        int                  `json:"score"`    // 0-100 strength score
	Strength     string               `json:"strength"` // weak, fair, good, strong
	Errors       []string             `json:"errors"`
	Suggestions  []string             `json:"suggestions"`
	Requirements PasswordRequirements `json:"requirements"`
}

// PasswordRequirements defines password complexity requirements
type PasswordRequirements struct {
	MinLength        int  `json:"min_length"`
	RequireUppercase bool `json:"require_uppercase"`
	RequireLowercase bool `json:"require_lowercase"`
	RequireNumbers   bool `json:"require_numbers"`
	RequireSymbols   bool `json:"require_symbols"`
	MaxLength        int  `json:"max_length"`
}

// PasswordValidator handles database password validation
type PasswordValidator struct {
	requirements    PasswordRequirements
	commonPasswords []string
}

// NewPasswordValidator creates a new password validator
func NewPasswordValidator() *PasswordValidator {
	return &PasswordValidator{
		requirements: PasswordRequirements{
			MinLength:        12,
			RequireUppercase: true,
			RequireLowercase: true,
			RequireNumbers:   true,
			RequireSymbols:   true,
			MaxLength:        128,
		},
		commonPasswords: []string{
			// A word before those that are part of it.
			"password123", "admin123", "root123", "abc123",
			"password", "123456789", "12345678", "1234567", "123456", "12345",
			"admin", "root", "user", "test", "guest", "qwerty",
			"privycs", "database", "db", "postgresql", "postgres",
		},
	}
}

// ValidatePassword validates a password against security requirements
func (pv *PasswordValidator) ValidatePassword(password string) *PasswordValidationResult {
	result := &PasswordValidationResult{
		Valid:        true,
		Score:        0,
		Strength:     "weak",
		Errors:       []string{},
		Suggestions:  []string{},
		Requirements: pv.requirements,
	}

	// Check basic requirements
	if len(password) < pv.requirements.MinLength {
		result.Valid = false
		result.Errors = append(result.Errors, fmt.Sprintf("Password must be at least %d characters long", pv.requirements.MinLength))
		result.Suggestions = append(result.Suggestions, "Add more characters to increase length")
	} else {
		result.Score += 20
	}

	if len(password) > pv.requirements.MaxLength {
		result.Valid = false
		result.Errors = append(result.Errors, fmt.Sprintf("Password must not exceed %d characters", pv.requirements.MaxLength))
	}

	// Check character requirements
	var hasUpper, hasLower, hasNumber, hasSymbol bool

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSymbol = true
		}
	}

	if pv.requirements.RequireUppercase && !hasUpper {
		result.Valid = false
		result.Errors = append(result.Errors, "Password must contain at least one uppercase letter")
		result.Suggestions = append(result.Suggestions, "Add uppercase letters (A-Z)")
	} else if hasUpper {
		result.Score += 15
	}

	if pv.requirements.RequireLowercase && !hasLower {
		result.Valid = false
		result.Errors = append(result.Errors, "Password must contain at least one lowercase letter")
		result.Suggestions = append(result.Suggestions, "Add lowercase letters (a-z)")
	} else if hasLower {
		result.Score += 15
	}

	if pv.requirements.RequireNumbers && !hasNumber {
		result.Valid = false
		result.Errors = append(result.Errors, "Password must contain at least one number")
		result.Suggestions = append(result.Suggestions, "Add numbers (0-9)")
	} else if hasNumber {
		result.Score += 15
	}

	if pv.requirements.RequireSymbols && !hasSymbol {
		result.Valid = false
		result.Errors = append(result.Errors, "Password must contain at least one special character")
		result.Suggestions = append(result.Suggestions, "Add special characters (!@#$%^&*)")
	} else if hasSymbol {
		result.Score += 15
	}

	// A common word is no reason to refuse a password with enough else in it:
	// random ones contain "db" or "test" by chance.
	lowerPassword := strings.ToLower(password)
	rest := lowerPassword
	for _, common := range pv.commonPasswords {
		rest = strings.ReplaceAll(rest, common, "")
	}
	if rest != lowerPassword && distinctChars(rest) < minUncommonChars {
		result.Valid = false
		result.Errors = append(result.Errors, "Password is too common or predictable")
		result.Suggestions = append(result.Suggestions, "Use a unique password that's not easily guessable")
	}

	// Check for patterns
	if pv.hasSequentialChars(password) {
		result.Errors = append(result.Errors, "Password contains sequential characters")
		result.Suggestions = append(result.Suggestions, "Avoid sequential patterns like 123, abc, or qwerty")
		result.Score -= 10
	}

	if pv.hasRepeatingChars(password) {
		result.Errors = append(result.Errors, "Password contains too many repeating characters")
		result.Suggestions = append(result.Suggestions, "Avoid repeating the same character multiple times")
		result.Score -= 10
	}

	// Additional complexity scoring
	if len(password) >= 16 {
		result.Score += 10
	}
	if len(password) >= 20 {
		result.Score += 10
	}

	// Ensure score is within bounds
	if result.Score < 0 {
		result.Score = 0
	}
	if result.Score > 100 {
		result.Score = 100
	}

	// Determine strength
	switch {
	case result.Score >= 80:
		result.Strength = "strong"
	case result.Score >= 60:
		result.Strength = "good"
	case result.Score >= 40:
		result.Strength = "fair"
	default:
		result.Strength = "weak"
	}

	return result
}

// maxAccountPasswordBytes is bcrypt's limit: it refuses to hash a longer one.
const maxAccountPasswordBytes = 72

// validateAccountPassword checks a new password of a user account. Registration,
// password change, password reset and the administrator's user pages all use it,
// so one of them cannot be weaker than the others. Signing in does not: an
// account keeps the password it has until someone sets a new one.
func validateAccountPassword(password string) error {
	pv := NewPasswordValidator()
	pv.requirements.MaxLength = maxAccountPasswordBytes
	if res := pv.ValidatePassword(password); !res.Valid {
		return &passwordPolicyError{errs: res.Errors}
	}
	return nil
}

// minUncommonChars is how many different characters a password with a common
// word in it needs besides that word.
const minUncommonChars = 8

func distinctChars(s string) int {
	seen := map[rune]bool{}
	for _, char := range s {
		seen[char] = true
	}
	return len(seen)
}

// hasSequentialChars checks for sequential character patterns
func (pv *PasswordValidator) hasSequentialChars(password string) bool {
	sequential := []string{
		"123", "234", "345", "456", "567", "678", "789", "890",
		"abc", "bcd", "cde", "def", "efg", "fgh", "ghi", "hij", "ijk", "jkl", "klm", "lmn", "mno", "nop", "opq", "pqr", "qrs", "rst", "stu", "tuv", "uvw", "vwx", "wxy", "xyz",
		"qwerty", "asdf", "zxcv",
	}

	lowerPassword := strings.ToLower(password)
	for _, seq := range sequential {
		if strings.Contains(lowerPassword, seq) {
			return true
		}
	}
	return false
}

// hasRepeatingChars checks for excessive character repetition
func (pv *PasswordValidator) hasRepeatingChars(password string) bool {
	for i := 0; i < len(password)-2; i++ {
		if password[i] == password[i+1] && password[i+1] == password[i+2] {
			return true
		}
	}
	return false
}

// GenerateSecurePassword generates a cryptographically secure random password
func (pv *PasswordValidator) GenerateSecurePassword(length int) (string, error) {
	if length < pv.requirements.MinLength {
		length = pv.requirements.MinLength
	}
	if length > pv.requirements.MaxLength {
		length = pv.requirements.MaxLength
	}

	// Character sets
	lowercase := "abcdefghijklmnopqrstuvwxyz"
	uppercase := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	numbers := "0123456789"
	symbols := "!@#$%^&*()_+-=[]{}|;:,.<>?"

	// Ensure at least one character from each required set
	var password strings.Builder
	var charset string

	if pv.requirements.RequireLowercase {
		char, err := pv.getRandomChar(lowercase)
		if err != nil {
			return "", err
		}
		password.WriteByte(char)
		charset += lowercase
	}

	if pv.requirements.RequireUppercase {
		char, err := pv.getRandomChar(uppercase)
		if err != nil {
			return "", err
		}
		password.WriteByte(char)
		charset += uppercase
	}

	if pv.requirements.RequireNumbers {
		char, err := pv.getRandomChar(numbers)
		if err != nil {
			return "", err
		}
		password.WriteByte(char)
		charset += numbers
	}

	if pv.requirements.RequireSymbols {
		char, err := pv.getRandomChar(symbols)
		if err != nil {
			return "", err
		}
		password.WriteByte(char)
		charset += symbols
	}

	// Fill the rest with random characters from the complete charset
	for password.Len() < length {
		char, err := pv.getRandomChar(charset)
		if err != nil {
			return "", err
		}
		password.WriteByte(char)
	}

	// Shuffle the password to avoid predictable patterns
	passwordBytes := []byte(password.String())
	for i := len(passwordBytes) - 1; i > 0; i-- {
		j, err := pv.getRandomInt(i + 1)
		if err != nil {
			return "", err
		}
		passwordBytes[i], passwordBytes[j] = passwordBytes[j], passwordBytes[i]
	}

	return string(passwordBytes), nil
}

// getRandomChar returns a cryptographically secure random character from the given set
func (pv *PasswordValidator) getRandomChar(charset string) (byte, error) {
	if len(charset) == 0 {
		return 0, fmt.Errorf("empty charset")
	}

	index, err := pv.getRandomInt(len(charset))
	if err != nil {
		return 0, err
	}

	return charset[index], nil
}

// getRandomInt returns a cryptographically secure random integer in range [0, max)
func (pv *PasswordValidator) getRandomInt(max int) (int, error) {
	if max <= 0 {
		return 0, fmt.Errorf("max must be positive")
	}

	bytes := make([]byte, 4)
	_, err := rand.Read(bytes)
	if err != nil {
		return 0, err
	}

	// Convert bytes to int and ensure it's in range
	num := int(bytes[0])<<24 | int(bytes[1])<<16 | int(bytes[2])<<8 | int(bytes[3])
	if num < 0 {
		num = -num
	}

	return num % max, nil
}

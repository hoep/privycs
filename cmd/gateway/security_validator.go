package main

import (
	"fmt"
	"math"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/hoep/privycs/pkg/logger"
)

// SecurityValidator handles comprehensive security validation for credential rotation
type SecurityValidator struct {
	passwordPolicy  *PasswordPolicy
	jwtSecretPolicy *JWTSecretPolicy
	ipWhitelist     []string
	maxAttempts     int
	lockoutDuration time.Duration
	attemptTracking map[string]*AttemptTracker
}

// PasswordPolicy defines password security requirements
type PasswordPolicy struct {
	MinLength        int
	MaxLength        int
	RequireUppercase bool
	RequireLowercase bool
	RequireNumbers   bool
	RequireSpecial   bool
	ForbiddenWords   []string
	NoUserInfo       bool
}

// JWTSecretPolicy defines JWT secret security requirements
type JWTSecretPolicy struct {
	MinLength         int
	RequireRandomness bool
	ForbiddenPatterns []string
	EntropyThreshold  float64
}

// AttemptTracker tracks failed security rotation attempts
type AttemptTracker struct {
	Count       int
	LastAttempt time.Time
	LockedUntil time.Time
	IPAddress   string
	UserID      string
}

// SecurityValidationError represents a security validation error
type SecurityValidationError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// SecurityValidationResult represents the result of security validation
type SecurityValidationResult struct {
	Valid  bool                      `json:"valid"`
	Errors []SecurityValidationError `json:"errors"`
	Score  int                       `json:"score"`
}

// NewSecurityValidator creates a new security validator
func NewSecurityValidator() *SecurityValidator {
	return &SecurityValidator{
		passwordPolicy: &PasswordPolicy{
			MinLength:        12,
			MaxLength:        128,
			RequireUppercase: true,
			RequireLowercase: true,
			RequireNumbers:   true,
			RequireSpecial:   true,
			ForbiddenWords: []string{
				"password", "admin", "root", "user", "test", "demo",
				"privycs", "secret", "key", "token", "auth",
			},
			NoUserInfo: true,
		},
		jwtSecretPolicy: &JWTSecretPolicy{
			MinLength:         32,
			RequireRandomness: true,
			ForbiddenPatterns: []string{
				"secret", "password", "key", "token", "jwt",
				"123", "abc", "test", "demo", "admin",
			},
			EntropyThreshold: 4.0,
		},
		maxAttempts:     3,
		lockoutDuration: 15 * time.Minute,
		attemptTracking: make(map[string]*AttemptTracker),
	}
}

// ValidateDatabasePasswordRotation validates database password rotation request
func (sv *SecurityValidator) ValidateDatabasePasswordRotation(r *http.Request, username, newPassword string) (*SecurityValidationResult, error) {
	result := &SecurityValidationResult{
		Valid:  true,
		Errors: []SecurityValidationError{},
		Score:  100,
	}

	// Extract client information
	clientIP := sv.getClientIP(r)
	userAgent := r.Header.Get("User-Agent")

	// Check rate limiting
	if sv.isRateLimited(clientIP, "database_password") {
		result.Valid = false
		result.Errors = append(result.Errors, SecurityValidationError{
			Field:   "request",
			Code:    "RATE_LIMITED",
			Message: "Too many password rotation attempts. Please try again later.",
		})
		return result, nil
	}

	// Validate source IP
	if !sv.isIPWhitelisted(clientIP) {
		logger.Info("SECURITY: Database password rotation attempted from non-whitelisted IP: %s", clientIP)
		result.Score -= 20
	}

	// Validate username
	if err := sv.validateDatabaseUsername(username); err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, SecurityValidationError{
			Field:   "username",
			Code:    "INVALID_USERNAME",
			Message: err.Error(),
		})
	}

	// Validate password strength
	passwordResult := sv.validatePasswordStrength(newPassword, username)
	if !passwordResult.Valid {
		result.Valid = false
		result.Errors = append(result.Errors, passwordResult.Errors...)
		result.Score -= 30
	}

	// Check for suspicious patterns
	if sv.detectSuspiciousActivity(clientIP, userAgent, "database_password") {
		result.Score -= 25
		logger.Info("SECURITY: Suspicious activity detected for database password rotation from %s", clientIP)
	}

	// Log validation result
	logger.Info("SECURITY: Database password validation - IP: %s, Username: %s, Valid: %t, Score: %d",
		clientIP, username, result.Valid, result.Score)

	return result, nil
}

// ValidateJWTSecretRotation validates JWT secret rotation request
func (sv *SecurityValidator) ValidateJWTSecretRotation(r *http.Request, newSecret string) (*SecurityValidationResult, error) {
	result := &SecurityValidationResult{
		Valid:  true,
		Errors: []SecurityValidationError{},
		Score:  100,
	}

	// Extract client information
	clientIP := sv.getClientIP(r)
	userAgent := r.Header.Get("User-Agent")

	// Check rate limiting
	if sv.isRateLimited(clientIP, "jwt_secret") {
		result.Valid = false
		result.Errors = append(result.Errors, SecurityValidationError{
			Field:   "request",
			Code:    "RATE_LIMITED",
			Message: "Too many JWT secret rotation attempts. Please try again later.",
		})
		return result, nil
	}

	// Validate source IP
	if !sv.isIPWhitelisted(clientIP) {
		logger.Info("SECURITY: JWT secret rotation attempted from non-whitelisted IP: %s", clientIP)
		result.Score -= 20
	}

	// Validate JWT secret strength
	secretResult := sv.validateJWTSecretStrength(newSecret)
	if !secretResult.Valid {
		result.Valid = false
		result.Errors = append(result.Errors, secretResult.Errors...)
		result.Score -= 40
	}

	// Check for suspicious patterns
	if sv.detectSuspiciousActivity(clientIP, userAgent, "jwt_secret") {
		result.Score -= 25
		logger.Info("SECURITY: Suspicious activity detected for JWT secret rotation from %s", clientIP)
	}

	// Log validation result
	logger.Info("SECURITY: JWT secret validation - IP: %s, Valid: %t, Score: %d",
		clientIP, result.Valid, result.Score)

	return result, nil
}

// validatePasswordStrength validates password strength according to policy
func (sv *SecurityValidator) validatePasswordStrength(password, username string) *SecurityValidationResult {
	result := &SecurityValidationResult{
		Valid:  true,
		Errors: []SecurityValidationError{},
		Score:  100,
	}

	policy := sv.passwordPolicy

	// Check length
	if len(password) < policy.MinLength {
		result.Valid = false
		result.Errors = append(result.Errors, SecurityValidationError{
			Field:   "password",
			Code:    "TOO_SHORT",
			Message: fmt.Sprintf("Password must be at least %d characters long", policy.MinLength),
		})
	}

	if len(password) > policy.MaxLength {
		result.Valid = false
		result.Errors = append(result.Errors, SecurityValidationError{
			Field:   "password",
			Code:    "TOO_LONG",
			Message: fmt.Sprintf("Password must not exceed %d characters", policy.MaxLength),
		})
	}

	// Check character requirements
	hasUpper := false
	hasLower := false
	hasNumber := false
	hasSpecial := false

	for _, char := range password {
		if unicode.IsUpper(char) {
			hasUpper = true
		} else if unicode.IsLower(char) {
			hasLower = true
		} else if unicode.IsNumber(char) {
			hasNumber = true
		} else if unicode.IsPunct(char) || unicode.IsSymbol(char) {
			hasSpecial = true
		}
	}

	if policy.RequireUppercase && !hasUpper {
		result.Valid = false
		result.Errors = append(result.Errors, SecurityValidationError{
			Field:   "password",
			Code:    "MISSING_UPPERCASE",
			Message: "Password must contain at least one uppercase letter",
		})
	}

	if policy.RequireLowercase && !hasLower {
		result.Valid = false
		result.Errors = append(result.Errors, SecurityValidationError{
			Field:   "password",
			Code:    "MISSING_LOWERCASE",
			Message: "Password must contain at least one lowercase letter",
		})
	}

	if policy.RequireNumbers && !hasNumber {
		result.Valid = false
		result.Errors = append(result.Errors, SecurityValidationError{
			Field:   "password",
			Code:    "MISSING_NUMBER",
			Message: "Password must contain at least one number",
		})
	}

	if policy.RequireSpecial && !hasSpecial {
		result.Valid = false
		result.Errors = append(result.Errors, SecurityValidationError{
			Field:   "password",
			Code:    "MISSING_SPECIAL",
			Message: "Password must contain at least one special character",
		})
	}

	// Check forbidden words
	passwordLower := strings.ToLower(password)
	for _, word := range policy.ForbiddenWords {
		if strings.Contains(passwordLower, word) {
			result.Valid = false
			result.Errors = append(result.Errors, SecurityValidationError{
				Field:   "password",
				Code:    "FORBIDDEN_WORD",
				Message: fmt.Sprintf("Password cannot contain common words like '%s'", word),
			})
		}
	}

	// Check user information
	if policy.NoUserInfo && username != "" {
		usernameLower := strings.ToLower(username)
		if strings.Contains(passwordLower, usernameLower) {
			result.Valid = false
			result.Errors = append(result.Errors, SecurityValidationError{
				Field:   "password",
				Code:    "CONTAINS_USERNAME",
				Message: "Password cannot contain the username",
			})
		}
	}

	return result
}

// validateJWTSecretStrength validates JWT secret strength
func (sv *SecurityValidator) validateJWTSecretStrength(secret string) *SecurityValidationResult {
	result := &SecurityValidationResult{
		Valid:  true,
		Errors: []SecurityValidationError{},
		Score:  100,
	}

	policy := sv.jwtSecretPolicy

	// Check length
	if len(secret) < policy.MinLength {
		result.Valid = false
		result.Errors = append(result.Errors, SecurityValidationError{
			Field:   "jwt_secret",
			Code:    "TOO_SHORT",
			Message: fmt.Sprintf("JWT secret must be at least %d characters long", policy.MinLength),
		})
	}

	// Check forbidden patterns
	secretLower := strings.ToLower(secret)
	for _, pattern := range policy.ForbiddenPatterns {
		if strings.Contains(secretLower, pattern) {
			result.Valid = false
			result.Errors = append(result.Errors, SecurityValidationError{
				Field:   "jwt_secret",
				Code:    "FORBIDDEN_PATTERN",
				Message: fmt.Sprintf("JWT secret cannot contain common patterns like '%s'", pattern),
			})
		}
	}

	// Check entropy
	if policy.RequireRandomness {
		entropy := sv.calculateEntropy(secret)
		if entropy < policy.EntropyThreshold {
			result.Valid = false
			result.Errors = append(result.Errors, SecurityValidationError{
				Field:   "jwt_secret",
				Code:    "LOW_ENTROPY",
				Message: fmt.Sprintf("JWT secret has insufficient randomness (entropy: %.2f, required: %.2f)", entropy, policy.EntropyThreshold),
			})
		}
	}

	return result
}

// validateDatabaseUsername validates database username
func (sv *SecurityValidator) validateDatabaseUsername(username string) error {
	// Check for valid database username pattern
	validUsername := regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]{1,63}$`)
	if !validUsername.MatchString(username) {
		return fmt.Errorf("invalid database username format")
	}

	// Check for reserved usernames
	reservedUsers := []string{"postgres", "root", "administrator", "sa", "system"}
	for _, reserved := range reservedUsers {
		if strings.EqualFold(username, reserved) {
			return fmt.Errorf("cannot rotate password for reserved username: %s", username)
		}
	}

	return nil
}

// calculateEntropy calculates the entropy of a string
func (sv *SecurityValidator) calculateEntropy(s string) float64 {
	if len(s) == 0 {
		return 0
	}

	// Count character frequencies
	freq := make(map[rune]int)
	for _, char := range s {
		freq[char]++
	}

	// Calculate entropy
	entropy := 0.0
	length := float64(len(s))

	for _, count := range freq {
		p := float64(count) / length
		if p > 0 {
			entropy -= p * (log2(p))
		}
	}

	return entropy
}

// log2 calculates log base 2
func log2(x float64) float64 {
	return math.Log(x) / math.Log(2)
}

// getClientIP extracts the real client IP address
func (sv *SecurityValidator) getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		// Take the first IP if multiple are present
		ips := strings.Split(forwarded, ",")
		return strings.TrimSpace(ips[0])
	}

	// Check X-Real-IP header
	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return realIP
	}

	// Fall back to RemoteAddr
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

// isIPWhitelisted checks if an IP is in the whitelist
func (sv *SecurityValidator) isIPWhitelisted(ip string) bool {
	// If no whitelist is configured, allow all IPs
	if len(sv.ipWhitelist) == 0 {
		return true
	}

	for _, whitelistedIP := range sv.ipWhitelist {
		if ip == whitelistedIP {
			return true
		}
		// TODO: Add CIDR support
	}
	return false
}

// isRateLimited checks if a request should be rate limited
func (sv *SecurityValidator) isRateLimited(clientIP, operation string) bool {
	key := fmt.Sprintf("%s:%s", clientIP, operation)

	tracker, exists := sv.attemptTracking[key]
	if !exists {
		sv.attemptTracking[key] = &AttemptTracker{
			Count:       1,
			LastAttempt: time.Now(),
			IPAddress:   clientIP,
		}
		return false
	}

	// Check if a previous lockout has now expired. The IsZero guard is critical:
	// without it the predicate is unconditionally true (time.Now() is always
	// after the year-0001 zero value), which silently disables rate-limiting
	// from the second call onward. Tracked by TestIsRateLimited.
	if !tracker.LockedUntil.IsZero() && time.Now().After(tracker.LockedUntil) {
		tracker.Count = 1
		tracker.LastAttempt = time.Now()
		tracker.LockedUntil = time.Time{}
		return false
	}

	// Check if still locked out
	if !tracker.LockedUntil.IsZero() {
		return true
	}

	// Increment attempt count
	tracker.Count++
	tracker.LastAttempt = time.Now()

	// Check if max attempts reached
	if tracker.Count >= sv.maxAttempts {
		tracker.LockedUntil = time.Now().Add(sv.lockoutDuration)
		logger.Info("SECURITY: Rate limit exceeded for %s operation from IP %s. Locked until %v",
			operation, clientIP, tracker.LockedUntil)
		return true
	}

	return false
}

// detectSuspiciousActivity detects suspicious patterns in requests
func (sv *SecurityValidator) detectSuspiciousActivity(clientIP, userAgent, operation string) bool {
	suspicious := false

	// Check for automated tools in user agent
	suspiciousAgents := []string{"curl", "wget", "python", "bot", "crawler", "scanner"}
	userAgentLower := strings.ToLower(userAgent)
	for _, agent := range suspiciousAgents {
		if strings.Contains(userAgentLower, agent) {
			suspicious = true
			logger.Info("SECURITY: Suspicious user agent detected: %s from IP %s", userAgent, clientIP)
			break
		}
	}

	// Check for rapid requests from same IP
	key := fmt.Sprintf("%s:%s", clientIP, operation)
	if tracker, exists := sv.attemptTracking[key]; exists {
		if time.Since(tracker.LastAttempt) < 5*time.Second {
			suspicious = true
			logger.Info("SECURITY: Rapid requests detected from IP %s for operation %s", clientIP, operation)
		}
	}

	return suspicious
}

// CleanupTracking removes old tracking entries
func (sv *SecurityValidator) CleanupTracking() {
	cutoff := time.Now().Add(-24 * time.Hour)

	for key, tracker := range sv.attemptTracking {
		if tracker.LastAttempt.Before(cutoff) && tracker.LockedUntil.Before(time.Now()) {
			delete(sv.attemptTracking, key)
		}
	}
}

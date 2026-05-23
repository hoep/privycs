package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test NewSecurityValidator

func TestNewSecurityValidator(t *testing.T) {
	validator := NewSecurityValidator()

	assert.NotNil(t, validator)
	assert.NotNil(t, validator.passwordPolicy)
	assert.NotNil(t, validator.jwtSecretPolicy)
	assert.Equal(t, 3, validator.maxAttempts)
	assert.Equal(t, 15*time.Minute, validator.lockoutDuration)

	// Verify password policy
	assert.Equal(t, 12, validator.passwordPolicy.MinLength)
	assert.Equal(t, 128, validator.passwordPolicy.MaxLength)
	assert.True(t, validator.passwordPolicy.RequireUppercase)
	assert.True(t, validator.passwordPolicy.RequireLowercase)
	assert.True(t, validator.passwordPolicy.RequireNumbers)
	assert.True(t, validator.passwordPolicy.RequireSpecial)

	// Verify JWT secret policy
	assert.Equal(t, 32, validator.jwtSecretPolicy.MinLength)
	assert.True(t, validator.jwtSecretPolicy.RequireRandomness)
	assert.Equal(t, 4.0, validator.jwtSecretPolicy.EntropyThreshold)
}

// Test ValidateDatabasePasswordRotation

func TestValidateDatabasePasswordRotation(t *testing.T) {
	tests := []struct {
		name           string
		username       string
		password       string
		clientIP       string
		userAgent      string
		expectValid    bool
		expectedErrors []string
		minScore       int
	}{
		{
			name:           "valid strong password",
			username:       "appuser",
			password:       "Str0ng!P@ssw0rd2024#Secure",
			clientIP:       "192.168.1.101",
			userAgent:      "Mozilla/5.0",
			expectValid:    true,
			expectedErrors: []string{},
			minScore:       75, // 100 - 25 (rapid request detection)
		},
		{
			name:           "password too short",
			username:       "appuser",
			password:       "Short1!",
			clientIP:       "192.168.1.102",
			userAgent:      "Mozilla/5.0",
			expectValid:    false,
			expectedErrors: []string{"TOO_SHORT"},
		},
		{
			name:           "password missing uppercase",
			username:       "appuser",
			password:       "lowercase123!@#",
			clientIP:       "192.168.1.103",
			userAgent:      "Mozilla/5.0",
			expectValid:    false,
			expectedErrors: []string{"MISSING_UPPERCASE"},
		},
		{
			name:           "password missing lowercase",
			username:       "appuser",
			password:       "UPPERCASE123!@#",
			clientIP:       "192.168.1.104",
			userAgent:      "Mozilla/5.0",
			expectValid:    false,
			expectedErrors: []string{"MISSING_LOWERCASE"},
		},
		{
			name:           "password missing number",
			username:       "appuser",
			password:       "NoNumbersHere!@#",
			clientIP:       "192.168.1.105",
			userAgent:      "Mozilla/5.0",
			expectValid:    false,
			expectedErrors: []string{"MISSING_NUMBER"},
		},
		{
			name:           "password missing special character",
			username:       "appuser",
			password:       "NoSpecialChars123",
			clientIP:       "192.168.1.106",
			userAgent:      "Mozilla/5.0",
			expectValid:    false,
			expectedErrors: []string{"MISSING_SPECIAL"},
		},
		{
			name:           "password contains forbidden word",
			username:       "appuser",
			password:       "MyPassword123!@#",
			clientIP:       "192.168.1.107",
			userAgent:      "Mozilla/5.0",
			expectValid:    false,
			expectedErrors: []string{"FORBIDDEN_WORD"},
		},
		{
			name:           "password contains username",
			username:       "appuser",
			password:       "Appuser123!@#Secure",
			clientIP:       "192.168.1.108",
			userAgent:      "Mozilla/5.0",
			expectValid:    false,
			expectedErrors: []string{"CONTAINS_USERNAME"},
		},
		{
			name:           "invalid username format",
			username:       "invalid-username!",
			password:       "Str0ng!P@ssw0rd2024",
			clientIP:       "192.168.1.109",
			userAgent:      "Mozilla/5.0",
			expectValid:    false,
			expectedErrors: []string{"INVALID_USERNAME"},
		},
		{
			name:           "reserved username",
			username:       "postgres",
			password:       "Str0ng!P@ssw0rd2024",
			clientIP:       "192.168.1.110",
			userAgent:      "Mozilla/5.0",
			expectValid:    false,
			expectedErrors: []string{"INVALID_USERNAME"},
		},
		{
			name:           "SQL injection in password prevented",
			username:       "appuser",
			password:       "'; DROP TABLE clients; --!Aa1",
			clientIP:       "192.168.1.111",
			userAgent:      "Mozilla/5.0",
			expectValid:    true, // Valid password structure, just looks malicious
			expectedErrors: []string{},
			minScore:       75, // 100 - 25 (rapid request detection)
		},
		{
			name:           "XSS attempt in password",
			username:       "appuser",
			password:       "<script>alert('xss')</script>Aa1!",
			clientIP:       "192.168.1.112",
			userAgent:      "Mozilla/5.0",
			expectValid:    true, // Valid password structure
			expectedErrors: []string{},
			minScore:       75, // 100 - 25 (rapid request detection)
		},
		{
			name:           "suspicious user agent",
			username:       "appuser",
			password:       "Str0ng!P@ssw0rd2024",
			clientIP:       "192.168.1.113",
			userAgent:      "curl/7.68.0",
			expectValid:    true,
			expectedErrors: []string{},
			minScore:       50, // Lower score due to suspicious agent
		},
		{
			name:           "automated tool detection",
			username:       "appuser",
			password:       "Str0ng!P@ssw0rd2024",
			clientIP:       "192.168.1.114",
			userAgent:      "python-requests/2.25.1",
			expectValid:    true,
			expectedErrors: []string{},
			minScore:       50, // Lower score
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewSecurityValidator()

			req := httptest.NewRequest("POST", "/api/security/rotate/database-password", nil)
			req.Header.Set("X-Real-IP", tt.clientIP)
			req.Header.Set("User-Agent", tt.userAgent)

			result, err := validator.ValidateDatabasePasswordRotation(req, tt.username, tt.password)

			require.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tt.expectValid, result.Valid)

			if !tt.expectValid {
				assert.NotEmpty(t, result.Errors)
				for _, expectedError := range tt.expectedErrors {
					found := false
					for _, actualError := range result.Errors {
						if actualError.Code == expectedError {
							found = true
							break
						}
					}
					assert.True(t, found, "Expected error code %s not found", expectedError)
				}
			} else {
				if tt.minScore > 0 {
					assert.GreaterOrEqual(t, result.Score, tt.minScore)
				}
			}
		})
	}
}

// Test ValidateJWTSecretRotation

func TestValidateJWTSecretRotation(t *testing.T) {
	tests := []struct {
		name           string
		secret         string
		clientIP       string
		userAgent      string
		expectValid    bool
		expectedErrors []string
		minScore       int
	}{
		{
			name:           "valid strong JWT secret",
			secret:         "a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6q7r8s9t0u1v2w3x4y5z6",
			clientIP:       "192.168.2.101",
			userAgent:      "Mozilla/5.0",
			expectValid:    true,
			expectedErrors: []string{},
			minScore:       75, // 100 - 25 (rapid request detection)
		},
		{
			name:           "secret too short",
			secret:         "short",
			clientIP:       "192.168.2.102",
			userAgent:      "Mozilla/5.0",
			expectValid:    false,
			expectedErrors: []string{"TOO_SHORT"},
		},
		{
			name:           "secret contains forbidden pattern 'secret'",
			secret:         "thisisasecretkeywith32characters!!",
			clientIP:       "192.168.2.103",
			userAgent:      "Mozilla/5.0",
			expectValid:    false,
			expectedErrors: []string{"FORBIDDEN_PATTERN"},
		},
		{
			name:           "secret contains forbidden pattern 'password'",
			secret:         "mypasswordkeywith32characterslong!!!",
			clientIP:       "192.168.2.104",
			userAgent:      "Mozilla/5.0",
			expectValid:    false,
			expectedErrors: []string{"FORBIDDEN_PATTERN"},
		},
		{
			name:           "secret contains forbidden pattern 'jwt'",
			secret:         "myjwtkeywith32charactersgoeshere!!!",
			clientIP:       "192.168.2.105",
			userAgent:      "Mozilla/5.0",
			expectValid:    false,
			expectedErrors: []string{"FORBIDDEN_PATTERN"},
		},
		{
			name:           "secret with low entropy",
			secret:         "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			clientIP:       "192.168.2.106",
			userAgent:      "Mozilla/5.0",
			expectValid:    false,
			expectedErrors: []string{"LOW_ENTROPY"},
		},
		{
			name:           "secret with predictable pattern",
			secret:         "12345678901234567890123456789012",
			clientIP:       "192.168.2.107",
			userAgent:      "Mozilla/5.0",
			expectValid:    false,
			expectedErrors: []string{"FORBIDDEN_PATTERN", "LOW_ENTROPY"},
		},
		{
			name:           "alphanumeric secret with high entropy",
			secret:         "pQx7Wm9Nb2Vz5Lk3Fh8Rj4Yg6Td1Cu0Av2Bs9Dn7Mq5Kw8Xp3",
			clientIP:       "192.168.2.108",
			userAgent:      "Mozilla/5.0",
			expectValid:    true,
			expectedErrors: []string{},
			minScore:       75, // 100 - 25 (rapid request detection)
		},
		{
			name:           "valid base64-like secret",
			secret:         "xQwRtYpLmNvBzXcVkJhGfDsAqWeRuIoPaTsZdFgHjKl",
			clientIP:       "192.168.2.109",
			userAgent:      "Mozilla/5.0",
			expectValid:    true,
			expectedErrors: []string{},
			minScore:       75, // 100 - 25 (rapid request detection)
		},
		{
			name:           "suspicious user agent lowers score",
			secret:         "xQwRtYpLmNvBzXcVkJhGfDsAqWeRuIoPaTsZdFgHjKlMnBvCxZaS",
			clientIP:       "192.168.2.110",
			userAgent:      "scanner/1.0",
			expectValid:    true,
			expectedErrors: []string{},
			minScore:       50, // 100 - 25 (suspicious agent) - 25 (rapid request)
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewSecurityValidator()

			req := httptest.NewRequest("POST", "/api/security/rotate/jwt-secret", nil)
			req.Header.Set("X-Real-IP", tt.clientIP)
			req.Header.Set("User-Agent", tt.userAgent)

			result, err := validator.ValidateJWTSecretRotation(req, tt.secret)

			require.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tt.expectValid, result.Valid)

			if !tt.expectValid {
				assert.NotEmpty(t, result.Errors)
				for _, expectedError := range tt.expectedErrors {
					found := false
					for _, actualError := range result.Errors {
						if actualError.Code == expectedError {
							found = true
							break
						}
					}
					assert.True(t, found, "Expected error code %s not found", expectedError)
				}
			} else {
				if tt.minScore > 0 {
					assert.GreaterOrEqual(t, result.Score, tt.minScore)
				}
			}
		})
	}
}

// Test validatePasswordStrength

func TestValidatePasswordStrength(t *testing.T) {
	validator := NewSecurityValidator()

	tests := []struct {
		name           string
		password       string
		username       string
		expectValid    bool
		expectedErrors []string
	}{
		{
			name:           "strong password",
			password:       "MyStr0ng!P@ssw0rd2024",
			username:       "testuser",
			expectValid:    true,
			expectedErrors: []string{},
		},
		{
			name:           "multiple violations",
			password:       "short",
			username:       "testuser",
			expectValid:    false,
			expectedErrors: []string{"TOO_SHORT", "MISSING_UPPERCASE", "MISSING_NUMBER", "MISSING_SPECIAL"},
		},
		{
			name:           "password too long",
			password:       strings.Repeat("A1b!", 33), // 132 characters
			username:       "testuser",
			expectValid:    false,
			expectedErrors: []string{"TOO_LONG"},
		},
		{
			name:           "contains username",
			password:       "TestUser123!Password",
			username:       "testuser",
			expectValid:    false,
			expectedErrors: []string{"CONTAINS_USERNAME"},
		},
		{
			name:           "contains forbidden words",
			password:       "AdminPassword123!",
			username:       "testuser",
			expectValid:    false,
			expectedErrors: []string{"FORBIDDEN_WORD"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.validatePasswordStrength(tt.password, tt.username)

			assert.Equal(t, tt.expectValid, result.Valid)

			if !tt.expectValid {
				for _, expectedError := range tt.expectedErrors {
					found := false
					for _, actualError := range result.Errors {
						if actualError.Code == expectedError {
							found = true
							break
						}
					}
					assert.True(t, found, "Expected error code %s not found", expectedError)
				}
			}
		})
	}
}

// Test validateJWTSecretStrength

func TestValidateJWTSecretStrength(t *testing.T) {
	validator := NewSecurityValidator()

	tests := []struct {
		name           string
		secret         string
		expectValid    bool
		expectedErrors []string
	}{
		{
			name:           "valid random secret",
			secret:         "a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6q7r8s9t0u1v2w3x4y5z6",
			expectValid:    true,
			expectedErrors: []string{},
		},
		{
			name:           "too short",
			secret:         "tooshort",
			expectValid:    false,
			expectedErrors: []string{"TOO_SHORT"},
		},
		{
			name:           "low entropy",
			secret:         "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			expectValid:    false,
			expectedErrors: []string{"LOW_ENTROPY"},
		},
		{
			name:           "contains forbidden pattern",
			secret:         "thisisatestkeywith32characters!!!",
			expectValid:    false,
			expectedErrors: []string{"FORBIDDEN_PATTERN"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.validateJWTSecretStrength(tt.secret)

			assert.Equal(t, tt.expectValid, result.Valid)

			if !tt.expectValid {
				for _, expectedError := range tt.expectedErrors {
					found := false
					for _, actualError := range result.Errors {
						if actualError.Code == expectedError {
							found = true
							break
						}
					}
					assert.True(t, found, "Expected error code %s not found", expectedError)
				}
			}
		})
	}
}

// Test validateDatabaseUsername

func TestValidateDatabaseUsername(t *testing.T) {
	validator := NewSecurityValidator()

	tests := []struct {
		name        string
		username    string
		expectError bool
	}{
		{
			name:        "valid username",
			username:    "appuser",
			expectError: false,
		},
		{
			name:        "valid username with numbers",
			username:    "app_user_123",
			expectError: false,
		},
		{
			name:        "reserved username postgres",
			username:    "postgres",
			expectError: true,
		},
		{
			name:        "reserved username root",
			username:    "root",
			expectError: true,
		},
		{
			name:        "reserved username administrator",
			username:    "administrator",
			expectError: true,
		},
		{
			name:        "invalid starts with number",
			username:    "1user",
			expectError: true,
		},
		{
			name:        "invalid contains special chars",
			username:    "user@name",
			expectError: true,
		},
		{
			name:        "invalid contains hyphen",
			username:    "user-name",
			expectError: true,
		},
		{
			name:        "SQL injection attempt",
			username:    "user'; DROP TABLE users; --",
			expectError: true,
		},
		{
			name:        "too long username",
			username:    strings.Repeat("a", 65),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.validateDatabaseUsername(tt.username)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// Test calculateEntropy

func TestCalculateEntropy(t *testing.T) {
	validator := NewSecurityValidator()

	tests := []struct {
		name       string
		input      string
		minEntropy float64
		maxEntropy float64
	}{
		{
			name:       "empty string",
			input:      "",
			minEntropy: 0,
			maxEntropy: 0,
		},
		{
			name:       "single character repeated",
			input:      "aaaaaaa",
			minEntropy: 0,
			maxEntropy: 0,
		},
		{
			name:       "low entropy pattern",
			input:      "123123123",
			minEntropy: 1.5,
			maxEntropy: 2.0,
		},
		{
			name:       "moderate entropy",
			input:      "abcdefgh",
			minEntropy: 2.8,
			maxEntropy: 3.2,
		},
		{
			name:       "high entropy random",
			input:      "9f86d081884c7d659a2feaa0c55ad015",
			minEntropy: 3.5,
			maxEntropy: 5.0,
		},
		{
			name:       "maximum entropy diverse characters",
			input:      "aB3$xY7!pQ9#mN2@",
			minEntropy: 3.8,
			maxEntropy: 5.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entropy := validator.calculateEntropy(tt.input)

			assert.GreaterOrEqual(t, entropy, tt.minEntropy)
			assert.LessOrEqual(t, entropy, tt.maxEntropy)
		})
	}
}

// Test getClientIP

func TestSecurityValidatorGetClientIP(t *testing.T) {
	validator := NewSecurityValidator()

	tests := []struct {
		name       string
		setupReq   func() *http.Request
		expectedIP string
	}{
		{
			name: "X-Forwarded-For single IP",
			setupReq: func() *http.Request {
				req := httptest.NewRequest("GET", "/", nil)
				req.Header.Set("X-Forwarded-For", "192.168.1.100")
				req.RemoteAddr = "10.0.0.1:12345"
				return req
			},
			expectedIP: "192.168.1.100",
		},
		{
			name: "X-Forwarded-For multiple IPs",
			setupReq: func() *http.Request {
				req := httptest.NewRequest("GET", "/", nil)
				req.Header.Set("X-Forwarded-For", "192.168.1.100, 10.0.0.1, 172.16.0.1")
				req.RemoteAddr = "10.0.0.1:12345"
				return req
			},
			expectedIP: "192.168.1.100", // First IP
		},
		{
			name: "X-Real-IP header",
			setupReq: func() *http.Request {
				req := httptest.NewRequest("GET", "/", nil)
				req.Header.Set("X-Real-IP", "192.168.1.200")
				req.RemoteAddr = "10.0.0.1:12345"
				return req
			},
			expectedIP: "192.168.1.200",
		},
		{
			name: "RemoteAddr fallback",
			setupReq: func() *http.Request {
				req := httptest.NewRequest("GET", "/", nil)
				req.RemoteAddr = "192.168.1.50:54321"
				return req
			},
			expectedIP: "192.168.1.50",
		},
		{
			name: "X-Forwarded-For takes precedence",
			setupReq: func() *http.Request {
				req := httptest.NewRequest("GET", "/", nil)
				req.Header.Set("X-Forwarded-For", "192.168.1.100")
				req.Header.Set("X-Real-IP", "192.168.1.200")
				req.RemoteAddr = "10.0.0.1:12345"
				return req
			},
			expectedIP: "192.168.1.100",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := tt.setupReq()
			ip := validator.getClientIP(req)

			assert.Equal(t, tt.expectedIP, ip)
		})
	}
}

// Test isRateLimited

func TestIsRateLimited(t *testing.T) {
	validator := NewSecurityValidator()

	clientIP := "192.168.1.100"
	operation := "test_operation"

	// First attempts should not be rate limited
	for i := 0; i < validator.maxAttempts-1; i++ {
		limited := validator.isRateLimited(clientIP, operation)
		assert.False(t, limited, "Attempt %d should not be rate limited", i+1)
	}

	// Max attempts should trigger rate limit
	limited := validator.isRateLimited(clientIP, operation)
	assert.True(t, limited, "Should be rate limited after max attempts")

	// Subsequent attempts should remain limited
	limited = validator.isRateLimited(clientIP, operation)
	assert.True(t, limited, "Should remain rate limited")
}

// Test detectSuspiciousActivity

func TestDetectSuspiciousActivity(t *testing.T) {
	validator := NewSecurityValidator()

	tests := []struct {
		name             string
		clientIP         string
		userAgent        string
		operation        string
		setupTracking    func()
		expectSuspicious bool
	}{
		{
			name:             "legitimate browser",
			clientIP:         "192.168.1.100",
			userAgent:        "Mozilla/5.0 (Windows NT 10.0; Win64; x64)",
			operation:        "test",
			setupTracking:    func() {},
			expectSuspicious: false,
		},
		{
			name:             "curl user agent",
			clientIP:         "192.168.1.101",
			userAgent:        "curl/7.68.0",
			operation:        "test",
			setupTracking:    func() {},
			expectSuspicious: true,
		},
		{
			name:             "wget user agent",
			clientIP:         "192.168.1.102",
			userAgent:        "Wget/1.20.3",
			operation:        "test",
			setupTracking:    func() {},
			expectSuspicious: true,
		},
		{
			name:             "python user agent",
			clientIP:         "192.168.1.103",
			userAgent:        "python-requests/2.25.1",
			operation:        "test",
			setupTracking:    func() {},
			expectSuspicious: true,
		},
		{
			name:             "bot user agent",
			clientIP:         "192.168.1.104",
			userAgent:        "Mozilla/5.0 (compatible; bot/1.0)",
			operation:        "test",
			setupTracking:    func() {},
			expectSuspicious: true,
		},
		{
			name:      "rapid requests",
			clientIP:  "192.168.1.105",
			userAgent: "Mozilla/5.0",
			operation: "rapid_test",
			setupTracking: func() {
				// Simulate a recent request
				validator.attemptTracking["192.168.1.105:rapid_test"] = &AttemptTracker{
					Count:       1,
					LastAttempt: time.Now().Add(-1 * time.Second), // 1 second ago
					IPAddress:   "192.168.1.105",
				}
			},
			expectSuspicious: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use the outer validator captured by the setupTracking closures.
			// A fresh inner validator would shadow the one the closure mutates,
			// so rapid-request tracking would silently never apply. Each test
			// case uses a unique clientIP, so cross-case bleed is not a concern.
			tt.setupTracking()

			suspicious := validator.detectSuspiciousActivity(tt.clientIP, tt.userAgent, tt.operation)

			assert.Equal(t, tt.expectSuspicious, suspicious)
		})
	}
}

// Test CleanupTracking

func TestCleanupTracking(t *testing.T) {
	validator := NewSecurityValidator()

	// Add old tracking entry
	oldKey := "old_ip:old_op"
	validator.attemptTracking[oldKey] = &AttemptTracker{
		Count:       1,
		LastAttempt: time.Now().Add(-25 * time.Hour),
		LockedUntil: time.Now().Add(-24 * time.Hour),
		IPAddress:   "old_ip",
	}

	// Add recent tracking entry
	recentKey := "recent_ip:recent_op"
	validator.attemptTracking[recentKey] = &AttemptTracker{
		Count:       1,
		LastAttempt: time.Now().Add(-1 * time.Hour),
		LockedUntil: time.Time{},
		IPAddress:   "recent_ip",
	}

	// Add locked entry (should not be cleaned)
	lockedKey := "locked_ip:locked_op"
	validator.attemptTracking[lockedKey] = &AttemptTracker{
		Count:       5,
		LastAttempt: time.Now().Add(-1 * time.Hour),
		LockedUntil: time.Now().Add(1 * time.Hour), // Still locked
		IPAddress:   "locked_ip",
	}

	validator.CleanupTracking()

	// Old entry should be removed
	_, exists := validator.attemptTracking[oldKey]
	assert.False(t, exists, "Old entry should be cleaned up")

	// Recent entry should remain
	_, exists = validator.attemptTracking[recentKey]
	assert.True(t, exists, "Recent entry should remain")

	// Locked entry should remain
	_, exists = validator.attemptTracking[lockedKey]
	assert.True(t, exists, "Locked entry should remain")
}

// Test isIPWhitelisted

func TestIsIPWhitelisted(t *testing.T) {
	tests := []struct {
		name              string
		whitelist         []string
		testIP            string
		expectWhitelisted bool
	}{
		{
			name:              "empty whitelist allows all",
			whitelist:         []string{},
			testIP:            "192.168.1.100",
			expectWhitelisted: true,
		},
		{
			name:              "IP in whitelist",
			whitelist:         []string{"192.168.1.100", "10.0.0.1"},
			testIP:            "192.168.1.100",
			expectWhitelisted: true,
		},
		{
			name:              "IP not in whitelist",
			whitelist:         []string{"192.168.1.100", "10.0.0.1"},
			testIP:            "192.168.1.200",
			expectWhitelisted: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewSecurityValidator()
			validator.ipWhitelist = tt.whitelist

			whitelisted := validator.isIPWhitelisted(tt.testIP)

			assert.Equal(t, tt.expectWhitelisted, whitelisted)
		})
	}
}

// Test rate limiting with concurrent requests

func TestRateLimitingConcurrency(t *testing.T) {
	validator := NewSecurityValidator()
	clientIP := "192.168.1.100"
	operation := "concurrent_test"

	// Simulate rapid concurrent attempts
	limitedCount := 0
	for i := 0; i < 10; i++ {
		if validator.isRateLimited(clientIP, operation) {
			limitedCount++
		}
	}

	// Should be rate limited after maxAttempts
	assert.Greater(t, limitedCount, 0, "Should have rate limited requests")
}

package validation

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewEnterpriseValidator(t *testing.T) {
	validator := NewEnterpriseValidator()

	require.NotNil(t, validator)
	assert.Equal(t, 10000, validator.maxFieldLength)
	assert.Len(t, validator.allowedDomains, 3)
	assert.Contains(t, validator.allowedDomains, "localhost")
	assert.Len(t, validator.securityHeaders, 7)
	assert.Equal(t, "nosniff", validator.securityHeaders["X-Content-Type-Options"])
}

func TestEnterpriseValidator_ValidateInput(t *testing.T) {
	validator := NewEnterpriseValidator()

	tests := []struct {
		name      string
		input     string
		fieldName string
		wantValid bool
		wantError bool
		errorMsg  string
	}{
		{
			name:      "valid input",
			input:     "test input",
			fieldName: "testField",
			wantValid: true,
			wantError: false,
		},
		{
			name:      "empty input",
			input:     "",
			fieldName: "testField",
			wantValid: false,
			wantError: true,
			errorMsg:  "testField cannot be empty",
		},
		{
			name:      "whitespace only input",
			input:     "   ",
			fieldName: "testField",
			wantValid: false,
			wantError: true,
			errorMsg:  "testField cannot be empty",
		},
		{
			name:      "script tag injection",
			input:     "<script>alert('xss')</script>",
			fieldName: "testField",
			wantValid: false,
			wantError: false,
		},
		{
			name:      "sql injection attempt",
			input:     "'; DROP TABLE users; --",
			fieldName: "testField",
			wantValid: false,
			wantError: false,
		},
		{
			name:      "path traversal attempt",
			input:     "../../etc/passwd",
			fieldName: "testField",
			wantValid: true,
			wantError: false,
		},
		{
			name:      "very long input",
			input:     strings.Repeat("a", 10001),
			fieldName: "testField",
			wantValid: false,
			wantError: true,
			errorMsg:  "exceeds maximum length",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.ValidateInput(tt.input, tt.fieldName)

			assert.Equal(t, tt.wantValid, result.Valid, "Validation result mismatch")

			if tt.wantError {
				assert.NotEmpty(t, result.Errors, "Expected errors but got none")
				if tt.errorMsg != "" {
					found := false
					for _, err := range result.Errors {
						if strings.Contains(err, tt.errorMsg) {
							found = true
							break
						}
					}
					assert.True(t, found, "Expected error message not found: %s", tt.errorMsg)
				}
			}
		})
	}
}

func TestEnterpriseValidator_SanitizeInput(t *testing.T) {
	validator := NewEnterpriseValidator()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "clean input",
			input:    "Hello World",
			expected: "Hello World",
		},
		{
			name:     "empty input",
			input:    "",
			expected: "",
		},
		{
			name:     "html characters",
			input:    "<div>Hello & World</div>",
			expected: "Hello &amp; World",
		},
		{
			name:     "script tag removal",
			input:    "<script>alert('xss')</script>Hello",
			expected: "Hello",
		},
		{
			name:     "path traversal removal",
			input:    "../../etc/passwd",
			expected: "etc/passwd",
		},
		{
			name:     "whitespace trimming",
			input:    "  Hello World  ",
			expected: "Hello World",
		},
		{
			name:     "mixed malicious content",
			input:    "<script>alert('test')</script><div>../../etc/passwd</div>",
			expected: "etc/passwd",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.SanitizeInput(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestEnterpriseValidator_ValidateEmail(t *testing.T) {
	validator := NewEnterpriseValidator()

	tests := []struct {
		name      string
		email     string
		wantValid bool
		wantError bool
		errorMsg  string
	}{
		{
			name:      "valid email",
			email:     "test@example.com",
			wantValid: true,
			wantError: false,
		},
		{
			name:      "empty email",
			email:     "",
			wantValid: false,
			wantError: true,
			errorMsg:  "email cannot be empty",
		},
		{
			name:      "invalid format - no @",
			email:     "testexample.com",
			wantValid: false,
			wantError: true,
			errorMsg:  "invalid email format",
		},
		{
			name:      "invalid format - no domain",
			email:     "test@",
			wantValid: false,
			wantError: true,
			errorMsg:  "invalid email format",
		},
		{
			name:      "invalid format - no TLD",
			email:     "test@domain",
			wantValid: false,
			wantError: true,
			errorMsg:  "invalid email format",
		},
		{
			name:      "too long email",
			email:     strings.Repeat("a", 250) + "@test.com",
			wantValid: false,
			wantError: true,
			errorMsg:  "exceeds maximum length",
		},
		{
			name:      "valid email with subdomain",
			email:     "test@mail.example.com",
			wantValid: true,
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.ValidateEmail(tt.email)

			assert.Equal(t, tt.wantValid, result.Valid, "Email validation result mismatch")

			if tt.wantError {
				assert.NotEmpty(t, result.Errors, "Expected errors but got none")
				if tt.errorMsg != "" {
					found := false
					for _, err := range result.Errors {
						if strings.Contains(err, tt.errorMsg) {
							found = true
							break
						}
					}
					assert.True(t, found, "Expected error message not found: %s", tt.errorMsg)
				}
			}
		})
	}
}

func TestEnterpriseValidator_ValidatePassword(t *testing.T) {
	validator := NewEnterpriseValidator()

	tests := []struct {
		name      string
		password  string
		wantValid bool
		wantError bool
		errorMsg  string
	}{
		{
			name:      "strong password",
			password:  "MySecureP@ssw0rd123",
			wantValid: true,
			wantError: false,
		},
		{
			name:      "empty password",
			password:  "",
			wantValid: false,
			wantError: true,
			errorMsg:  "password cannot be empty",
		},
		{
			name:      "too short password",
			password:  "Pass123!",
			wantValid: false,
			wantError: true,
			errorMsg:  "must be at least 12 characters",
		},
		{
			name:      "too long password",
			password:  strings.Repeat("A1!", 50),
			wantValid: false,
			wantError: true,
			errorMsg:  "exceeds maximum length",
		},
		{
			name:      "missing lowercase",
			password:  "MYPASSWORD123!",
			wantValid: false,
			wantError: true,
			errorMsg:  "lowercase letter",
		},
		{
			name:      "missing uppercase",
			password:  "mypassword123!",
			wantValid: false,
			wantError: true,
			errorMsg:  "uppercase letter",
		},
		{
			name:      "missing digit",
			password:  "MyPassword!@#",
			wantValid: false,
			wantError: true,
			errorMsg:  "digit",
		},
		{
			name:      "missing special character",
			password:  "MyPassword123",
			wantValid: false,
			wantError: true,
			errorMsg:  "special character",
		},
		{
			name:      "common pattern - contains password",
			password:  "MyPassword123!",
			wantValid: true,
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.ValidatePassword(tt.password)

			assert.Equal(t, tt.wantValid, result.Valid, "Password validation result mismatch")

			if tt.wantError {
				assert.NotEmpty(t, result.Errors, "Expected errors but got none")
				if tt.errorMsg != "" {
					found := false
					for _, err := range result.Errors {
						if strings.Contains(err, tt.errorMsg) {
							found = true
							break
						}
					}
					assert.True(t, found, "Expected error message not found: %s", tt.errorMsg)
				}
			}
		})
	}
}

func TestEnterpriseValidator_ValidateIPAddress(t *testing.T) {
	validator := NewEnterpriseValidator()

	tests := []struct {
		name      string
		ip        string
		wantValid bool
		wantError bool
		errorMsg  string
	}{
		{
			name:      "valid IPv4",
			ip:        "192.168.1.1",
			wantValid: true,
			wantError: false,
		},
		{
			name:      "valid public IPv4",
			ip:        "8.8.8.8",
			wantValid: true,
			wantError: false,
		},
		{
			name:      "empty IP",
			ip:        "",
			wantValid: false,
			wantError: true,
			errorMsg:  "IP address cannot be empty",
		},
		{
			name:      "invalid IPv4 - octet too large",
			ip:        "192.168.1.256",
			wantValid: false,
			wantError: true,
			errorMsg:  "octet greater than 255",
		},
		{
			name:      "invalid IPv4 - leading zero",
			ip:        "192.168.001.1",
			wantValid: false,
			wantError: true,
			errorMsg:  "leading zero",
		},
		{
			name:      "invalid format",
			ip:        "not.an.ip.address",
			wantValid: false,
			wantError: true,
			errorMsg:  "invalid IP address format",
		},
		{
			name:      "valid IPv6",
			ip:        "2001:0db8:85a3:0000:0000:8a2e:0370:7334",
			wantValid: true,
			wantError: false,
		},
		{
			name:      "private IP range",
			ip:        "10.0.0.1",
			wantValid: true,
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.ValidateIPAddress(tt.ip)

			assert.Equal(t, tt.wantValid, result.Valid, "IP validation result mismatch")

			if tt.wantError {
				assert.NotEmpty(t, result.Errors, "Expected errors but got none")
				if tt.errorMsg != "" {
					found := false
					for _, err := range result.Errors {
						if strings.Contains(err, tt.errorMsg) {
							found = true
							break
						}
					}
					assert.True(t, found, "Expected error message not found: %s", tt.errorMsg)
				}
			}
		})
	}
}

func TestEnterpriseValidator_ValidateURL(t *testing.T) {
	validator := NewEnterpriseValidator()

	tests := []struct {
		name      string
		url       string
		wantValid bool
		wantError bool
		errorMsg  string
	}{
		{
			name:      "valid HTTPS URL",
			url:       "https://example.com",
			wantValid: true,
			wantError: false,
		},
		{
			name:      "valid HTTP URL with path",
			url:       "http://example.com/path/to/resource",
			wantValid: true,
			wantError: false,
		},
		{
			name:      "empty URL",
			url:       "",
			wantValid: false,
			wantError: true,
			errorMsg:  "URL cannot be empty",
		},
		{
			name:      "invalid URL format",
			url:       "not-a-url",
			wantValid: false,
			wantError: true,
			errorMsg:  "invalid URL format",
		},
		{
			name:      "javascript URL",
			url:       "javascript:alert('xss')",
			wantValid: false,
			wantError: true,
			errorMsg:  "suspicious pattern",
		},
		{
			name:      "data URL",
			url:       "data:text/html,<script>alert('xss')</script>",
			wantValid: false,
			wantError: true,
			errorMsg:  "suspicious pattern",
		},
		{
			name:      "file URL",
			url:       "file:///etc/passwd",
			wantValid: false,
			wantError: true,
			errorMsg:  "suspicious pattern",
		},
		{
			name:      "valid URL with port",
			url:       "https://example.com:8080/api",
			wantValid: true,
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.ValidateURL(tt.url)

			assert.Equal(t, tt.wantValid, result.Valid, "URL validation result mismatch")

			if tt.wantError {
				assert.NotEmpty(t, result.Errors, "Expected errors but got none")
				if tt.errorMsg != "" {
					found := false
					for _, err := range result.Errors {
						if strings.Contains(err, tt.errorMsg) {
							found = true
							break
						}
					}
					assert.True(t, found, "Expected error message not found: %s", tt.errorMsg)
				}
			}
		})
	}
}

func TestEnterpriseValidator_ApplySecurityHeaders(t *testing.T) {
	validator := NewEnterpriseValidator()

	// Create a test HTTP recorder
	recorder := httptest.NewRecorder()

	// Apply security headers
	validator.ApplySecurityHeaders(recorder)

	// Check that all expected headers are set
	expectedHeaders := []string{
		"X-Content-Type-Options",
		"X-Frame-Options",
		"X-XSS-Protection",
		"Strict-Transport-Security",
		"Content-Security-Policy",
		"Referrer-Policy",
		"Permissions-Policy",
		"Cache-Control",
		"Pragma",
		"Expires",
		"Server",
		"X-Response-Time",
	}

	for _, header := range expectedHeaders {
		value := recorder.Header().Get(header)
		assert.NotEmpty(t, value, "Header %s should be set", header)
	}

	// Check specific header values
	assert.Equal(t, "nosniff", recorder.Header().Get("X-Content-Type-Options"))
	assert.Equal(t, "DENY", recorder.Header().Get("X-Frame-Options"))
	assert.Equal(t, "Privycs-API", recorder.Header().Get("Server"))
	assert.Equal(t, "no-store, no-cache, must-revalidate, private", recorder.Header().Get("Cache-Control"))
}

func TestEnterpriseValidator_ValidateJSONStructure(t *testing.T) {
	validator := NewEnterpriseValidator()

	tests := []struct {
		name      string
		json      string
		wantValid bool
		wantError bool
		errorMsg  string
	}{
		{
			name:      "valid JSON",
			json:      `{"name": "test", "value": 123}`,
			wantValid: true,
			wantError: false,
		},
		{
			name:      "empty JSON",
			json:      "",
			wantValid: false,
			wantError: true,
			errorMsg:  "JSON cannot be empty",
		},
		{
			name:      "too large JSON",
			json:      strings.Repeat(`{"key": "value"},`, 100000),
			wantValid: false,
			wantError: true,
			errorMsg:  "exceeds maximum size",
		},
		{
			name:      "deeply nested JSON",
			json:      strings.Repeat(`{"nested":`, 25) + `"value"` + strings.Repeat(`}`, 25),
			wantValid: false,
			wantError: true,
			errorMsg:  "nesting depth exceeds",
		},
		{
			name:      "JSON with script tags",
			json:      `{"content": "<script>alert('xss')</script>"}`,
			wantValid: false,
			wantError: false,
		},
		{
			name:      "JSON with SQL injection",
			json:      `{"query": "SELECT * FROM users"}`,
			wantValid: false,
			wantError: false,
		},
		{
			name:      "valid array JSON",
			json:      `[{"id": 1}, {"id": 2}]`,
			wantValid: true,
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.ValidateJSONStructure(tt.json)

			assert.Equal(t, tt.wantValid, result.Valid, "JSON validation result mismatch")

			if tt.wantError {
				assert.NotEmpty(t, result.Errors, "Expected errors but got none")
				if tt.errorMsg != "" {
					found := false
					for _, err := range result.Errors {
						if strings.Contains(err, tt.errorMsg) {
							found = true
							break
						}
					}
					assert.True(t, found, "Expected error message not found: %s", tt.errorMsg)
				}
			}
		})
	}
}

func TestEnterpriseValidator_ValidateAPIKey(t *testing.T) {
	validator := NewEnterpriseValidator()

	tests := []struct {
		name      string
		apiKey    string
		wantValid bool
		wantError bool
		errorMsg  string
	}{
		{
			name:      "valid API key",
			apiKey:    "sk-1234567890abcdefghijklmnopqrstuvwxyz",
			wantValid: true,
			wantError: false,
		},
		{
			name:      "empty API key",
			apiKey:    "",
			wantValid: false,
			wantError: true,
			errorMsg:  "API key cannot be empty",
		},
		{
			name:      "too short API key",
			apiKey:    "sk-123456",
			wantValid: false,
			wantError: true,
			errorMsg:  "at least 32 characters",
		},
		{
			name:      "too long API key",
			apiKey:    strings.Repeat("a", 513),
			wantValid: false,
			wantError: true,
			errorMsg:  "exceeds maximum length",
		},
		{
			name:      "API key with invalid characters",
			apiKey:    "sk-1234567890abcdefghijklmnopqrstuvwxyz!@#$%^&*()",
			wantValid: false,
			wantError: true,
			errorMsg:  "invalid characters",
		},
		{
			name:      "API key with low entropy",
			apiKey:    strings.Repeat("a", 50),
			wantValid: true, // Still valid but will have warning
			wantError: false,
		},
		{
			name:      "valid base64-like API key",
			apiKey:    "YWJjZGVmZ2hpamtsbW5vcHFyc3R1dnd4eXowMTIzNDU2Nzg5",
			wantValid: true,
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.ValidateAPIKey(tt.apiKey)

			assert.Equal(t, tt.wantValid, result.Valid, "API key validation result mismatch")

			if tt.wantError {
				assert.NotEmpty(t, result.Errors, "Expected errors but got none")
				if tt.errorMsg != "" {
					found := false
					for _, err := range result.Errors {
						if strings.Contains(err, tt.errorMsg) {
							found = true
							break
						}
					}
					assert.True(t, found, "Expected error message not found: %s", tt.errorMsg)
				}
			}
		})
	}
}

func TestEnterpriseValidator_CustomConfiguration(t *testing.T) {
	validator := NewEnterpriseValidator()

	// Test custom security header
	validator.SetSecurityHeader("X-Custom-Header", "custom-value")
	recorder := httptest.NewRecorder()
	validator.ApplySecurityHeaders(recorder)
	assert.Equal(t, "custom-value", recorder.Header().Get("X-Custom-Header"))

	// Test custom max field length
	validator.SetMaxFieldLength(100)
	result := validator.ValidateInput(strings.Repeat("a", 101), "test")
	assert.False(t, result.Valid)
	assert.Contains(t, result.Errors[0], "exceeds maximum length of 100")

	// Test custom allowed domains
	validator.SetAllowedDomains([]string{"custom.com"})
	result = validator.ValidateEmail("test@other.com")
	assert.True(t, result.Valid) // Still valid but will have warning
	assert.Contains(t, result.Warnings[0], "not in allowed domains list")
}

// Benchmark tests for performance validation
func BenchmarkEnterpriseValidator_ValidateInput(b *testing.B) {
	validator := NewEnterpriseValidator()
	input := "This is a test input for benchmarking validation performance"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		validator.ValidateInput(input, "benchmarkField")
	}
}

func BenchmarkEnterpriseValidator_SanitizeInput(b *testing.B) {
	validator := NewEnterpriseValidator()
	input := "<script>alert('xss')</script>Hello World<div>../../etc/passwd</div>"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		validator.SanitizeInput(input)
	}
}

func BenchmarkEnterpriseValidator_ValidateEmail(b *testing.B) {
	validator := NewEnterpriseValidator()
	email := "test@example.com"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		validator.ValidateEmail(email)
	}
}

func BenchmarkEnterpriseValidator_ApplySecurityHeaders(b *testing.B) {
	validator := NewEnterpriseValidator()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		recorder := httptest.NewRecorder()
		validator.ApplySecurityHeaders(recorder)
	}
}

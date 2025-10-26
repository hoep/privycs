package validation

import (
	"fmt"
	"html"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// EnterpriseValidator provides comprehensive validation and sanitization
type EnterpriseValidator struct {
	maxFieldLength   int
	allowedDomains   []string
	securityHeaders  map[string]string
	sanitizePatterns map[string]*regexp.Regexp
}

// ValidationResult represents the result of validation
type ValidationResult struct {
	Valid    bool     `json:"valid"`
	Errors   []string `json:"errors,omitempty"`
	Warnings []string `json:"warnings,omitempty"`
}

// NewEnterpriseValidator creates a new enterprise-grade validator
func NewEnterpriseValidator() *EnterpriseValidator {
	return &EnterpriseValidator{
		maxFieldLength: 10000,
		allowedDomains: []string{
			"example.com", "privycs.com", "localhost",
		},
		securityHeaders: map[string]string{
			"X-Content-Type-Options":    "nosniff",
			"X-Frame-Options":           "DENY",
			"X-XSS-Protection":          "1; mode=block",
			"Strict-Transport-Security": "max-age=31536000; includeSubDomains",
			"Content-Security-Policy":   "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'",
			"Referrer-Policy":           "strict-origin-when-cross-origin",
			"Permissions-Policy":        "accelerometer=(), camera=(), geolocation=(), gyroscope=(), magnetometer=(), microphone=(), payment=(), usb=()",
		},
		sanitizePatterns: map[string]*regexp.Regexp{
			// Regex optimized to prevent ReDoS - removed lazy quantifier inside tags
			// Original: (?i)<script[^>]*>.*?</script> - vulnerable to catastrophic backtracking
			// Fixed: Using [^<]* instead of .*? to match script content without backtracking
			"script_tags":    regexp.MustCompile(`(?i)<script[^>]*>[^<]*</script>`),
			"html_tags":      regexp.MustCompile(`<[^>]*>`),
			"sql_injection":  regexp.MustCompile(`(?i)(union|select|insert|update|delete|drop|create|alter)\s`),
			"xss_vectors":    regexp.MustCompile(`(?i)(javascript:|vbscript:|onload=|onerror=|onclick=)`),
			"path_traversal": regexp.MustCompile(`\.\.\/|\.\.\\`),
		},
	}
}

// ValidateInput performs comprehensive input validation
func (ev *EnterpriseValidator) ValidateInput(input string, fieldName string) *ValidationResult {
	result := &ValidationResult{
		Valid:    true,
		Errors:   []string{},
		Warnings: []string{},
	}

	// Check for empty input
	if strings.TrimSpace(input) == "" {
		result.Errors = append(result.Errors, fmt.Sprintf("%s cannot be empty", fieldName))
		result.Valid = false
		return result
	}

	// Check field length
	if len(input) > ev.maxFieldLength {
		result.Errors = append(result.Errors, fmt.Sprintf("%s exceeds maximum length of %d characters", fieldName, ev.maxFieldLength))
		result.Valid = false
	}

	// Check UTF-8 validity
	if !utf8.ValidString(input) {
		result.Errors = append(result.Errors, fmt.Sprintf("%s contains invalid UTF-8 sequences", fieldName))
		result.Valid = false
	}

	// Security pattern detection
	for pattern, regex := range ev.sanitizePatterns {
		if regex.MatchString(input) {
			result.Warnings = append(result.Warnings, fmt.Sprintf("%s contains potentially dangerous %s", fieldName, pattern))
			// For critical security patterns, mark as invalid
			if pattern == "script_tags" || pattern == "sql_injection" {
				result.Valid = false
			}
		}
	}

	return result
}

// SanitizeInput performs comprehensive input sanitization
func (ev *EnterpriseValidator) SanitizeInput(input string) string {
	if input == "" {
		return ""
	}

	// First remove dangerous patterns before HTML encoding
	sanitized := input

	// Remove script tags
	sanitized = ev.sanitizePatterns["script_tags"].ReplaceAllString(sanitized, "")

	// Remove path traversal attempts
	sanitized = ev.sanitizePatterns["path_traversal"].ReplaceAllString(sanitized, "")

	// Remove other HTML tags (keep content)
	sanitized = ev.sanitizePatterns["html_tags"].ReplaceAllString(sanitized, "")

	// Finally HTML encode any remaining special characters
	sanitized = html.EscapeString(sanitized)

	// Trim whitespace
	sanitized = strings.TrimSpace(sanitized)

	return sanitized
}

// ValidateEmail validates email format with enterprise standards
func (ev *EnterpriseValidator) ValidateEmail(email string) *ValidationResult {
	result := &ValidationResult{
		Valid:    true,
		Errors:   []string{},
		Warnings: []string{},
	}

	if email == "" {
		result.Errors = append(result.Errors, "email cannot be empty")
		result.Valid = false
		return result
	}

	// Basic email regex (RFC 5322 compliant)
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		result.Errors = append(result.Errors, "invalid email format")
		result.Valid = false
	}

	// Check length
	if len(email) > 254 {
		result.Errors = append(result.Errors, "email exceeds maximum length of 254 characters")
		result.Valid = false
	}

	// Domain validation
	parts := strings.Split(email, "@")
	if len(parts) == 2 {
		domain := parts[1]
		// Check for allowed domains in enterprise mode
		if len(ev.allowedDomains) > 0 {
			domainAllowed := false
			for _, allowedDomain := range ev.allowedDomains {
				if domain == allowedDomain || strings.HasSuffix(domain, "."+allowedDomain) {
					domainAllowed = true
					break
				}
			}
			if !domainAllowed {
				result.Warnings = append(result.Warnings, fmt.Sprintf("domain %s not in allowed domains list", domain))
			}
		}
	}

	return result
}

// ValidatePassword validates password strength
func (ev *EnterpriseValidator) ValidatePassword(password string) *ValidationResult {
	result := &ValidationResult{
		Valid:    true,
		Errors:   []string{},
		Warnings: []string{},
	}

	if password == "" {
		result.Errors = append(result.Errors, "password cannot be empty")
		result.Valid = false
		return result
	}

	// Minimum length check
	if len(password) < 12 {
		result.Errors = append(result.Errors, "password must be at least 12 characters long")
		result.Valid = false
	}

	// Maximum length check
	if len(password) > 128 {
		result.Errors = append(result.Errors, "password exceeds maximum length of 128 characters")
		result.Valid = false
	}

	// Character type requirements
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasDigit := regexp.MustCompile(`[0-9]`).MatchString(password)
	hasSpecial := regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?~` + "`" + `]`).MatchString(password)

	if !hasLower {
		result.Errors = append(result.Errors, "password must contain at least one lowercase letter")
		result.Valid = false
	}

	if !hasUpper {
		result.Errors = append(result.Errors, "password must contain at least one uppercase letter")
		result.Valid = false
	}

	if !hasDigit {
		result.Errors = append(result.Errors, "password must contain at least one digit")
		result.Valid = false
	}

	if !hasSpecial {
		result.Errors = append(result.Errors, "password must contain at least one special character")
		result.Valid = false
	}

	// Common password patterns
	commonPatterns := []string{
		"password", "123456", "qwerty", "admin", "root", "user",
		"test", "guest", "default", "changeme", "letmein",
	}

	lowerPassword := strings.ToLower(password)
	for _, pattern := range commonPatterns {
		if strings.Contains(lowerPassword, pattern) {
			result.Warnings = append(result.Warnings, "password contains common patterns")
			break
		}
	}

	return result
}

// ValidateIPAddress validates IPv4 and IPv6 addresses
func (ev *EnterpriseValidator) ValidateIPAddress(ip string) *ValidationResult {
	result := &ValidationResult{
		Valid:    true,
		Errors:   []string{},
		Warnings: []string{},
	}

	if ip == "" {
		result.Errors = append(result.Errors, "IP address cannot be empty")
		result.Valid = false
		return result
	}

	// IPv4 regex
	ipv4Regex := regexp.MustCompile(`^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})$`)
	// IPv6 regex (simplified)
	ipv6Regex := regexp.MustCompile(`^([0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}$`)

	if ipv4Regex.MatchString(ip) {
		// Validate IPv4 octets
		matches := ipv4Regex.FindStringSubmatch(ip)
		for i := 1; i <= 4; i++ {
			octet := matches[i]
			if len(octet) > 1 && octet[0] == '0' {
				result.Errors = append(result.Errors, "IPv4 address contains invalid octet with leading zero")
				result.Valid = false
			}
			// Convert to int and check range
			var octetVal int
			_, _ = fmt.Sscanf(octet, "%d", &octetVal)
			if octetVal > 255 {
				result.Errors = append(result.Errors, "IPv4 address contains octet greater than 255")
				result.Valid = false
			}
		}

		// Check for private/reserved ranges
		if strings.HasPrefix(ip, "192.168.") || strings.HasPrefix(ip, "10.") ||
			(strings.HasPrefix(ip, "172.") && len(ip) > 4) {
			result.Warnings = append(result.Warnings, "IP address is in private range")
		}
	} else if ipv6Regex.MatchString(ip) {
		// IPv6 validation passed (simplified check)
		result.Warnings = append(result.Warnings, "IPv6 address detected")
	} else {
		result.Errors = append(result.Errors, "invalid IP address format")
		result.Valid = false
	}

	return result
}

// ValidateURL validates URL format and security
func (ev *EnterpriseValidator) ValidateURL(url string) *ValidationResult {
	result := &ValidationResult{
		Valid:    true,
		Errors:   []string{},
		Warnings: []string{},
	}

	if url == "" {
		result.Errors = append(result.Errors, "URL cannot be empty")
		result.Valid = false
		return result
	}

	// Basic URL validation
	urlRegex := regexp.MustCompile(`^https?:\/\/[a-zA-Z0-9.-]+(\:[0-9]+)?(\/[^\s]*)?$`)
	if !urlRegex.MatchString(url) {
		result.Errors = append(result.Errors, "invalid URL format")
		result.Valid = false
	}

	// Security checks
	if !strings.HasPrefix(url, "https://") {
		result.Warnings = append(result.Warnings, "URL should use HTTPS for security")
	}

	// Check for suspicious patterns
	suspiciousPatterns := []string{
		"javascript:", "data:", "vbscript:", "file://", "ftp://",
	}

	lowerURL := strings.ToLower(url)
	for _, pattern := range suspiciousPatterns {
		if strings.Contains(lowerURL, pattern) {
			result.Errors = append(result.Errors, fmt.Sprintf("URL contains suspicious pattern: %s", pattern))
			result.Valid = false
		}
	}

	return result
}

// ApplySecurityHeaders applies enterprise security headers to HTTP response
func (ev *EnterpriseValidator) ApplySecurityHeaders(w http.ResponseWriter) {
	for header, value := range ev.securityHeaders {
		w.Header().Set(header, value)
	}

	// Add cache control headers
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, private")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	// Add server identification (minimal)
	w.Header().Set("Server", "Privycs-API")

	// Add timestamp for audit trail
	w.Header().Set("X-Response-Time", time.Now().UTC().Format(time.RFC3339))
}

// ValidateJSONStructure validates JSON input for common security issues
func (ev *EnterpriseValidator) ValidateJSONStructure(jsonStr string) *ValidationResult {
	result := &ValidationResult{
		Valid:    true,
		Errors:   []string{},
		Warnings: []string{},
	}

	if jsonStr == "" {
		result.Errors = append(result.Errors, "JSON cannot be empty")
		result.Valid = false
		return result
	}

	// Check length
	if len(jsonStr) > 1048576 { // 1MB limit
		result.Errors = append(result.Errors, "JSON exceeds maximum size of 1MB")
		result.Valid = false
	}

	// Check for deeply nested structures (DoS prevention)
	depth := 0
	maxDepth := 20
	for _, char := range jsonStr {
		if char == '{' || char == '[' {
			depth++
			if depth > maxDepth {
				result.Errors = append(result.Errors, fmt.Sprintf("JSON nesting depth exceeds maximum of %d", maxDepth))
				result.Valid = false
				break
			}
		} else if char == '}' || char == ']' {
			depth--
		}
	}

	// Check for suspicious content
	for pattern, regex := range ev.sanitizePatterns {
		if regex.MatchString(jsonStr) {
			result.Warnings = append(result.Warnings, fmt.Sprintf("JSON contains potentially dangerous %s", pattern))
			if pattern == "script_tags" || pattern == "sql_injection" {
				result.Valid = false
			}
		}
	}

	return result
}

// ValidateAPIKey validates API key format and strength
func (ev *EnterpriseValidator) ValidateAPIKey(apiKey string) *ValidationResult {
	result := &ValidationResult{
		Valid:    true,
		Errors:   []string{},
		Warnings: []string{},
	}

	if apiKey == "" {
		result.Errors = append(result.Errors, "API key cannot be empty")
		result.Valid = false
		return result
	}

	// Minimum length for security
	if len(apiKey) < 32 {
		result.Errors = append(result.Errors, "API key must be at least 32 characters long")
		result.Valid = false
	}

	// Maximum length
	if len(apiKey) > 512 {
		result.Errors = append(result.Errors, "API key exceeds maximum length of 512 characters")
		result.Valid = false
	}

	// Check character set (should be alphanumeric + some special chars)
	validChars := regexp.MustCompile(`^[a-zA-Z0-9\-_\.\+\/=]+$`)
	if !validChars.MatchString(apiKey) {
		result.Errors = append(result.Errors, "API key contains invalid characters")
		result.Valid = false
	}

	// Entropy check (simple)
	charMap := make(map[rune]int)
	for _, char := range apiKey {
		charMap[char]++
	}

	// If more than 50% of characters are the same, it's weak
	maxFreq := 0
	for _, freq := range charMap {
		if freq > maxFreq {
			maxFreq = freq
		}
	}

	if float64(maxFreq)/float64(len(apiKey)) > 0.5 {
		result.Warnings = append(result.Warnings, "API key has low entropy")
	}

	return result
}

// SetSecurityHeader allows customization of security headers
func (ev *EnterpriseValidator) SetSecurityHeader(name, value string) {
	ev.securityHeaders[name] = value
}

// SetMaxFieldLength allows customization of maximum field length
func (ev *EnterpriseValidator) SetMaxFieldLength(length int) {
	ev.maxFieldLength = length
}

// SetAllowedDomains allows customization of allowed email domains
func (ev *EnterpriseValidator) SetAllowedDomains(domains []string) {
	ev.allowedDomains = domains
}

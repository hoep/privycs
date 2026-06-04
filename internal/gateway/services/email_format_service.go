package services

import "strings"

// Email format/security-type helpers extracted from cmd/gateway's
// email_validation.go. Pure (strings only). The SMTP-config request validators
// that call these stay in cmd/gateway.

// IsValidEmail validates email format with a basic structural + length check
// (5..254 total, local 1..64, domain 1..253 containing a dot, exactly one
// trailing-permitted '@'). It is intentionally NOT a full RFC validator.
func IsValidEmail(email string) bool {
	// Simple email validation - could be enhanced with more sophisticated regex
	if len(email) < 5 || len(email) > 254 {
		return false
	}

	// Must contain @ symbol
	atIndex := strings.LastIndex(email, "@")
	if atIndex <= 0 || atIndex == len(email)-1 {
		return false
	}

	localPart := email[:atIndex]
	domainPart := email[atIndex+1:]

	// Basic validation
	if len(localPart) == 0 || len(localPart) > 64 {
		return false
	}
	if len(domainPart) == 0 || len(domainPart) > 253 {
		return false
	}

	// Domain must contain at least one dot
	if !strings.Contains(domainPart, ".") {
		return false
	}

	return true
}

// ConvertEncryptionType converts a frontend encryption type to the backend
// security type, defaulting unknown values to "STARTTLS".
func ConvertEncryptionType(encryption string) string {
	switch strings.ToLower(encryption) {
	case "tls", "starttls":
		return "STARTTLS"
	case "ssl":
		return "SSL"
	case "none":
		return "NONE"
	default:
		return "STARTTLS"
	}
}

// ConvertSecurityTypeToFrontend converts a backend security type to the
// frontend encryption type. "starttls" maps to "TLS" for legacy frontend
// compatibility; everything else is lowercased pass-through.
func ConvertSecurityTypeToFrontend(securityType string) string {
	frontendEncryption := strings.ToLower(securityType)
	if frontendEncryption == "starttls" {
		return "TLS"
	}
	return frontendEncryption
}

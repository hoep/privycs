package main

import (
	"strings"
)

// Email validation utilities

// EmailValidationError represents validation error
type EmailValidationError struct {
	Field   string
	Message string
}

func (e *EmailValidationError) Error() string {
	return e.Message
}

// validateSMTPConfiguration validates SMTP configuration fields
func validateSMTPConfiguration(config *SMTPConfiguration, isUpdate bool) error {
	// Validate required fields for create operations
	if !isUpdate {
		if config.Name == "" {
			return &EmailValidationError{Field: "name", Message: "Configuration name is required"}
		}
		if config.SMTPHost == "" {
			return &EmailValidationError{Field: "smtp_host", Message: "SMTP host is required"}
		}
		if config.FromEmail == "" {
			return &EmailValidationError{Field: "from_email", Message: "From email is required"}
		}
	}

	// Validate email formats
	if config.FromEmail != "" && !isValidEmail(config.FromEmail) {
		return &EmailValidationError{Field: "from_email", Message: "Invalid from email format"}
	}
	if config.ReplyToEmail != "" && !isValidEmail(config.ReplyToEmail) {
		return &EmailValidationError{Field: "reply_to_email", Message: "Invalid reply-to email format"}
	}

	// Validate port range
	if config.SMTPPort <= 0 || config.SMTPPort > 65535 {
		config.SMTPPort = 587 // Default
	}

	// Validate security type
	if config.SecurityType != "NONE" && config.SecurityType != "SSL" && config.SecurityType != "STARTTLS" {
		config.SecurityType = "STARTTLS" // Default
	}

	return nil
}

// validateTestEmailRequest validates test email request
func validateTestEmailRequest(req *TestEmailRequest) error {
	if req.ToEmail == "" {
		return &EmailValidationError{Field: "to_email", Message: "To email is required"}
	}
	if !isValidEmail(req.ToEmail) {
		return &EmailValidationError{Field: "to_email", Message: "Invalid email format"}
	}
	if req.Subject == "" {
		req.Subject = "Test Email from Privycs"
	}
	if req.Message == "" {
		req.Message = "This is a test email sent from Privycs email service."
	}
	return nil
}

// validateTemplateEmailRequest validates template email request
func validateTemplateEmailRequest(req *TemplateEmailRequest) error {
	if req.TemplateKey == "" {
		return &EmailValidationError{Field: "template_key", Message: "Template key is required"}
	}
	if req.ToEmail == "" {
		return &EmailValidationError{Field: "to_email", Message: "To email is required"}
	}
	if !isValidEmail(req.ToEmail) {
		return &EmailValidationError{Field: "to_email", Message: "Invalid email format"}
	}
	if req.Variables == nil {
		req.Variables = make(map[string]interface{})
	}
	return nil
}

// validateFrontendEmailConfig validates frontend email configuration
func validateFrontendEmailConfig(config *FrontendEmailConfig) error {
	if config.Enabled {
		if config.Host == "" {
			return &EmailValidationError{Field: "host", Message: "SMTP host is required"}
		}
		if config.Username == "" {
			return &EmailValidationError{Field: "username", Message: "SMTP username is required"}
		}
		if config.FromEmail == "" {
			return &EmailValidationError{Field: "fromEmail", Message: "From email is required"}
		}
		if !isValidEmail(config.FromEmail) {
			return &EmailValidationError{Field: "fromEmail", Message: "Invalid from email format"}
		}
		if config.Port <= 0 || config.Port > 65535 {
			return &EmailValidationError{Field: "port", Message: "Invalid port number"}
		}
	}
	return nil
}

// isValidEmail validates email format
func isValidEmail(email string) bool {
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

// convertEncryptionType converts frontend encryption type to backend security type
func convertEncryptionType(encryption string) string {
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

// convertSecurityTypeToFrontend converts backend security type to frontend encryption type
func convertSecurityTypeToFrontend(securityType string) string {
	frontendEncryption := strings.ToLower(securityType)
	if frontendEncryption == "starttls" {
		return "TLS"
	}
	return frontendEncryption
}

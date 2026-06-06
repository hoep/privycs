package main

import "github.com/hoep/privycs/internal/gateway/services"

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
	if config.FromEmail != "" && !services.IsValidEmail(config.FromEmail) {
		return &EmailValidationError{Field: "from_email", Message: "Invalid from email format"}
	}
	if config.ReplyToEmail != "" && !services.IsValidEmail(config.ReplyToEmail) {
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
	if !services.IsValidEmail(req.ToEmail) {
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
	if !services.IsValidEmail(req.ToEmail) {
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
		if !services.IsValidEmail(config.FromEmail) {
			return &EmailValidationError{Field: "fromEmail", Message: "Invalid from email format"}
		}
		if config.Port <= 0 || config.Port > 65535 {
			return &EmailValidationError{Field: "port", Message: "Invalid port number"}
		}
	}
	return nil
}

// isValidEmail / convertEncryptionType / convertSecurityTypeToFrontend moved
// to internal/gateway/services (email_format_service.go).

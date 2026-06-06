package main

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/services"
)

// Email business logic layer

// EmailBusinessLogic handles email-related business operations
type EmailBusinessLogic struct {
	emailService *EmailService
}

// NewEmailBusinessLogic creates new email business logic
func NewEmailBusinessLogic(emailService *EmailService) *EmailBusinessLogic {
	return &EmailBusinessLogic{
		emailService: emailService,
	}
}

// GetSMTPConfigurations retrieves all SMTP configurations
func (ebl *EmailBusinessLogic) GetSMTPConfigurations(ctx context.Context) ([]*SMTPConfiguration, error) {
	return ebl.emailService.GetSMTPConfigurations(ctx)
}

// GetSMTPConfiguration retrieves specific SMTP configuration
func (ebl *EmailBusinessLogic) GetSMTPConfiguration(ctx context.Context, configID string) (*SMTPConfiguration, error) {
	return ebl.emailService.GetSMTPConfiguration(ctx, configID)
}

// CreateSMTPConfiguration creates new SMTP configuration
func (ebl *EmailBusinessLogic) CreateSMTPConfiguration(ctx context.Context, config *SMTPConfiguration, userID string) error {
	// Validate configuration
	if err := validateSMTPConfiguration(config, false); err != nil {
		return err
	}

	return ebl.emailService.CreateSMTPConfiguration(ctx, config, userID)
}

// UpdateSMTPConfiguration updates existing SMTP configuration
func (ebl *EmailBusinessLogic) UpdateSMTPConfiguration(ctx context.Context, configID string, updates *SMTPConfiguration, userID string) error {
	// Validate updates
	if err := validateSMTPConfiguration(updates, true); err != nil {
		return err
	}

	return ebl.emailService.UpdateSMTPConfiguration(ctx, configID, updates, userID)
}

// DeleteSMTPConfiguration deletes SMTP configuration
func (ebl *EmailBusinessLogic) DeleteSMTPConfiguration(ctx context.Context, configID string) error {
	return ebl.emailService.DeleteSMTPConfiguration(ctx, configID)
}

// TestSMTPConfiguration tests SMTP configuration
func (ebl *EmailBusinessLogic) TestSMTPConfiguration(ctx context.Context, configID string) error {
	return ebl.emailService.TestSMTPConfiguration(ctx, configID)
}

// SendTestEmail sends test email using specific configuration
func (ebl *EmailBusinessLogic) SendTestEmail(ctx context.Context, configID string, req *TestEmailRequest) error {
	// Validate request
	if err := validateTestEmailRequest(req); err != nil {
		return err
	}

	// Get SMTP configuration
	smtpConfig, err := ebl.emailService.GetSMTPConfiguration(ctx, configID)
	if err != nil {
		return err
	}

	// Create test email
	testEmail := &EmailQueueItem{
		ToEmail:     req.ToEmail,
		Subject:     req.Subject,
		TextContent: req.Message,
		HTMLContent: fmt.Sprintf("<p>%s</p>", req.Message),
		Priority:    5,
		SendAfter:   time.Now(),
		Status:      "sending",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Send email immediately (bypass queue for test)
	return ebl.emailService.SendEmail(testEmail, smtpConfig)
}

// GetEmailTemplates retrieves email templates
func (ebl *EmailBusinessLogic) GetEmailTemplates(ctx context.Context, category string) ([]*EmailTemplate, error) {
	return ebl.emailService.GetEmailTemplates(ctx, category)
}

// SendEmailFromTemplate sends email using template
func (ebl *EmailBusinessLogic) SendEmailFromTemplate(ctx context.Context, req *TemplateEmailRequest, userID string) (*EmailQueueItem, error) {
	// Validate request
	if err := validateTemplateEmailRequest(req); err != nil {
		return nil, err
	}

	// Render email from template
	email, err := ebl.emailService.RenderEmailTemplate(ctx, req.TemplateKey, req.Variables)
	if err != nil {
		return nil, err
	}

	// Set recipient and metadata
	email.ToEmail = req.ToEmail
	email.ToName = req.ToName
	email.SMTPConfigID = req.SMTPConfigID
	email.UserID = userID

	// Set send time
	if req.SendAfter != nil {
		email.SendAfter = *req.SendAfter
	}

	return email, nil
}

// SendEmailImmediately sends email immediately with SMTP config resolution
func (ebl *EmailBusinessLogic) SendEmailImmediately(ctx context.Context, email *EmailQueueItem) error {
	// Get SMTP configuration if not specified
	if email.SMTPConfigID == "" {
		configs, err := ebl.emailService.GetSMTPConfigurations(ctx)
		if err != nil {
			return fmt.Errorf("failed to get SMTP configurations: %w", err)
		}

		// Find default configuration
		var defaultConfig *SMTPConfiguration
		for _, config := range configs {
			if config.IsDefault && config.Enabled {
				defaultConfig = config
				break
			}
		}

		if defaultConfig == nil {
			// Use first enabled configuration
			for _, config := range configs {
				if config.Enabled {
					defaultConfig = config
					break
				}
			}
		}

		if defaultConfig == nil {
			return fmt.Errorf("no enabled SMTP configuration available")
		}

		email.SMTPConfigID = defaultConfig.ID
	}

	// Get SMTP configuration with credentials
	smtpConfig, err := ebl.emailService.GetSMTPConfiguration(ctx, email.SMTPConfigID)
	if err != nil {
		return fmt.Errorf("failed to get SMTP configuration: %w", err)
	}

	// Send email immediately
	return ebl.emailService.SendEmail(email, smtpConfig)
}

// GetActiveEmailConfig gets active email configuration for frontend
func (ebl *EmailBusinessLogic) GetActiveEmailConfig(ctx context.Context) (*SMTPConfiguration, error) {
	configs, err := ebl.emailService.GetSMTPConfigurations(ctx)
	if err != nil {
		return nil, err
	}

	// Find default or first enabled configuration
	var activeConfig *SMTPConfiguration
	for _, config := range configs {
		if config.IsDefault && config.Enabled {
			activeConfig = config
			break
		}
	}

	if activeConfig == nil {
		for _, config := range configs {
			if config.Enabled {
				activeConfig = config
				break
			}
		}
	}

	return activeConfig, nil
}

// SaveFrontendEmailConfig saves email configuration from frontend
func (ebl *EmailBusinessLogic) SaveFrontendEmailConfig(ctx context.Context, config *FrontendEmailConfig, userID string) error {
	// Validate configuration
	if err := validateFrontendEmailConfig(config); err != nil {
		return err
	}

	// Convert encryption type
	securityType := services.ConvertEncryptionType(config.Encryption)

	// Get existing configurations
	configs, err := ebl.emailService.GetSMTPConfigurations(ctx)
	if err != nil {
		return fmt.Errorf("failed to get SMTP configurations: %w", err)
	}

	// Find target configuration to update
	targetConfig := ebl.findTargetConfigForUpdate(configs)

	if targetConfig != nil {
		// Update existing configuration
		updates := SMTPConfiguration{
			Name:              "Default SMTP",
			SMTPHost:          config.Host,
			SMTPPort:          config.Port,
			Username:          config.Username,
			SecurityType:      securityType,
			FromEmail:         config.FromEmail,
			FromName:          config.FromName,
			Enabled:           config.Enabled,
			ConnectionTimeout: 30,
			ReadTimeout:       30,
			MaxConnections:    10,
			MaxEmailsPerHour:  100,
			MaxEmailsPerDay:   1000,
			VerifySSL:         true,
			TestMode:          false,
		}

		// Only update password if provided
		if config.Password != "" {
			updates.Password = config.Password
		}

		return ebl.emailService.UpdateSMTPConfiguration(ctx, targetConfig.ID, &updates, userID)
	} else {
		// Create new configuration
		newConfig := SMTPConfiguration{
			Name:              "Default SMTP",
			SMTPHost:          config.Host,
			SMTPPort:          config.Port,
			Username:          config.Username,
			Password:          config.Password,
			SecurityType:      securityType,
			FromEmail:         config.FromEmail,
			FromName:          config.FromName,
			Enabled:           config.Enabled,
			IsDefault:         true,
			ConnectionTimeout: 30,
			ReadTimeout:       30,
			MaxConnections:    10,
			MaxEmailsPerHour:  100,
			MaxEmailsPerDay:   1000,
			VerifySSL:         true,
			TestMode:          false,
		}

		return ebl.emailService.CreateSMTPConfiguration(ctx, &newConfig, userID)
	}
}

// findTargetConfigForUpdate finds the target configuration to update
func (ebl *EmailBusinessLogic) findTargetConfigForUpdate(configs []*SMTPConfiguration) *SMTPConfiguration {
	// Find default configuration first
	for _, config := range configs {
		if config.IsDefault {
			return config
		}
	}

	// If no default found, look for "Default SMTP"
	for _, config := range configs {
		if config.Name == "Default SMTP" {
			return config
		}
	}

	// Use first configuration if available
	if len(configs) > 0 {
		return configs[0]
	}

	return nil
}

// TestFrontendEmailConfig tests frontend email configuration
func (ebl *EmailBusinessLogic) TestFrontendEmailConfig(config *FrontendEmailTestRequest) error {
	// Convert to SMTP configuration for testing
	testConfig := &SMTPConfiguration{
		SMTPHost:     config.Host,
		SMTPPort:     config.Port,
		Username:     config.Username,
		Password:     config.Password,
		SecurityType: services.ConvertEncryptionType(config.Encryption),
		FromEmail:    config.FromEmail,
		FromName:     config.FromName,
		Enabled:      true,
	}

	// Create test email
	testEmail := &EmailQueueItem{
		ToEmail: config.Username, // Send to same email as username
		Subject: "Privycs SMTP Configuration Test",
		TextContent: fmt.Sprintf("This is a test email from Privycs.\n\nIf you received this message, your SMTP configuration is working correctly.\n\nConfiguration details:\n- SMTP Server: %s:%d\n- Encryption: %s\n- From: %s <%s>\n\nSent at: %s\n\nBest regards,\nPrivycs System",
			testConfig.SMTPHost, testConfig.SMTPPort, testConfig.SecurityType, testConfig.FromName, testConfig.FromEmail, time.Now().Format(time.RFC3339)),
		HTMLContent: fmt.Sprintf(`<html><body><h2>Privycs SMTP Configuration Test</h2><p>This is a test email from Privycs.</p><p>If you received this message, your SMTP configuration is working correctly.</p><h3>Configuration details:</h3><ul><li>SMTP Server: %s:%d</li><li>Encryption: %s</li><li>From: %s &lt;%s&gt;</li></ul><p>Sent at: %s</p><p>Best regards,<br>Privycs System</p></body></html>`,
			testConfig.SMTPHost, testConfig.SMTPPort, testConfig.SecurityType, testConfig.FromName, testConfig.FromEmail, time.Now().Format(time.RFC3339)),
		Priority:  5,
		SendAfter: time.Now(),
		Status:    "sending",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Send test email
	return ebl.emailService.SendEmail(testEmail, testConfig)
}

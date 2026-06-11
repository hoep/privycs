package main

import (
	"context"
	"crypto/tls"
	"database/sql"
	"fmt"
	"net/smtp"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
)

// GetSMTPConfigurations retrieves all SMTP configurations
func (s *EmailService) GetSMTPConfigurations(ctx context.Context) ([]*SMTPConfiguration, error) {
	rows, err := repository.NewAdminConfigSQL(s.connectionPool.GetDB()).ListSMTPConfigurationsRows(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to query SMTP configurations: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var configs []*SMTPConfiguration
	for rows.Next() {
		var config SMTPConfiguration
		var createdBy, replyToEmail, testErrorMessage sql.NullString
		var lastTestedAt sql.NullTime
		var testStatus sql.NullString

		err := rows.Scan(
			&config.ID, &config.Name, &config.SMTPHost, &config.SMTPPort,
			&config.SecurityType, &config.Username, &config.FromEmail,
			&config.FromName, &replyToEmail, &config.ConnectionTimeout,
			&config.ReadTimeout, &config.MaxConnections, &config.MaxEmailsPerHour,
			&config.MaxEmailsPerDay, &config.Enabled, &config.IsDefault,
			&config.VerifySSL, &config.TestMode, &config.CreatedAt,
			&config.UpdatedAt, &createdBy, &lastTestedAt, &testStatus,
			&testErrorMessage,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan SMTP configuration: %w", err)
		}

		if replyToEmail.Valid {
			config.ReplyToEmail = replyToEmail.String
		}
		if createdBy.Valid {
			config.CreatedBy = createdBy.String
		}
		if lastTestedAt.Valid {
			config.LastTestedAt = &lastTestedAt.Time
		}
		if testStatus.Valid {
			config.TestStatus = testStatus.String
		}
		if testErrorMessage.Valid {
			config.TestErrorMessage = testErrorMessage.String
		}

		configs = append(configs, &config)
	}

	return configs, nil
}

// GetSMTPConfiguration retrieves a specific SMTP configuration
func (s *EmailService) GetSMTPConfiguration(ctx context.Context, configID string) (*SMTPConfiguration, error) {
	var config SMTPConfiguration
	var passwordEncrypted EncryptedString
	var encryptionKeyID string
	var createdBy, replyToEmail, testErrorMessage sql.NullString
	var lastTestedAt sql.NullTime
	var testStatus sql.NullString

	err := repository.NewAdminConfigSQL(s.connectionPool.GetDB()).GetSMTPConfigurationRow(ctx, configID).Scan(
		&config.ID, &config.Name, &config.SMTPHost, &config.SMTPPort,
		&config.SecurityType, &config.Username, &passwordEncrypted,
		&encryptionKeyID, &config.FromEmail, &config.FromName,
		&replyToEmail, &config.ConnectionTimeout, &config.ReadTimeout,
		&config.MaxConnections, &config.MaxEmailsPerHour, &config.MaxEmailsPerDay,
		&config.Enabled, &config.IsDefault, &config.VerifySSL, &config.TestMode,
		&config.CreatedAt, &config.UpdatedAt, &createdBy, &lastTestedAt,
		&testStatus, &testErrorMessage,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("SMTP configuration not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get SMTP configuration: %w", err)
	}

	// password_encrypted is decrypted transparently by EncryptedString.Scan
	// (tolerant — legacy plaintext rows pass through unchanged).
	if pw := passwordEncrypted.String(); pw != "" && pw != "ENCRYPTED_PLACEHOLDER" {
		config.Password = pw
	}

	if replyToEmail.Valid {
		config.ReplyToEmail = replyToEmail.String
	}
	if createdBy.Valid {
		config.CreatedBy = createdBy.String
	}
	if lastTestedAt.Valid {
		config.LastTestedAt = &lastTestedAt.Time
	}
	if testStatus.Valid {
		config.TestStatus = testStatus.String
	}
	if testErrorMessage.Valid {
		config.TestErrorMessage = testErrorMessage.String
	}

	return &config, nil
}

// CreateSMTPConfiguration creates a new SMTP configuration
func (s *EmailService) CreateSMTPConfiguration(ctx context.Context, config *SMTPConfiguration, createdByUserID string) error {
	if config.Name == "" || config.SMTPHost == "" || config.FromEmail == "" {
		return fmt.Errorf("name, smtp_host, and from_email are required")
	}

	// password_encrypted is encrypted transparently by EncryptedString.Value.
	var keyID string
	if config.Password != "" {
		keyID = "default-key"
	}

	// Generate ID and set timestamps
	config.ID = uuid.New().String()
	config.CreatedAt = time.Now()
	config.UpdatedAt = time.Now()
	config.CreatedBy = createdByUserID

	// Set defaults
	if config.SMTPPort == 0 {
		config.SMTPPort = 587
	}
	if config.SecurityType == "" {
		config.SecurityType = "starttls"
	}
	if config.FromName == "" {
		config.FromName = s.config.DefaultFromName
	}
	if config.ConnectionTimeout == 0 {
		config.ConnectionTimeout = 30
	}
	if config.ReadTimeout == 0 {
		config.ReadTimeout = 60
	}
	if config.MaxConnections == 0 {
		config.MaxConnections = 10
	}
	if config.MaxEmailsPerHour == 0 {
		config.MaxEmailsPerHour = 100
	}
	if config.MaxEmailsPerDay == 0 {
		config.MaxEmailsPerDay = 1000
	}

	err := repository.NewAdminConfigSQL(s.connectionPool.GetDB()).InsertSMTPConfiguration(ctx,
		config.ID, config.Name, config.SMTPHost, config.SMTPPort,
		config.SecurityType, config.Username, EncryptedString(config.Password), keyID,
		config.FromEmail, config.FromName, config.ReplyToEmail,
		config.ConnectionTimeout, config.ReadTimeout, config.MaxConnections,
		config.MaxEmailsPerHour, config.MaxEmailsPerDay, config.Enabled,
		config.IsDefault, config.VerifySSL, config.TestMode,
		config.CreatedAt, config.UpdatedAt, config.CreatedBy,
	)

	if err != nil {
		return fmt.Errorf("failed to create SMTP configuration: %w", err)
	}

	logger.Info("Created SMTP configuration: %s (%s)", config.Name, config.ID)
	return nil
}

// UpdateSMTPConfiguration updates an existing SMTP configuration
func (s *EmailService) UpdateSMTPConfiguration(ctx context.Context, configID string, updates *SMTPConfiguration, updatedByUserID string) error {
	// password_encrypted is encrypted transparently by EncryptedString.Value.
	var encryptedPassword EncryptedString
	var keyID string
	if updates.Password != "" {
		encryptedPassword = EncryptedString(updates.Password)
		keyID = "default-key"
	}

	repo := repository.NewAdminConfigSQL(s.connectionPool.GetDB())

	var result sql.Result
	var err error

	if encryptedPassword != "" {
		// Update with new password
		result, err = repo.UpdateSMTPConfigurationWithPassword(ctx,
			configID, updates.Name, updates.SMTPHost, updates.SMTPPort,
			updates.SecurityType, updates.Username, encryptedPassword, keyID,
			updates.FromEmail, updates.FromName, updates.ReplyToEmail,
			updates.ConnectionTimeout, updates.ReadTimeout, updates.MaxConnections,
			updates.MaxEmailsPerHour, updates.MaxEmailsPerDay, updates.Enabled,
			updates.IsDefault, updates.VerifySSL, updates.TestMode,
			time.Now(), updatedByUserID,
		)
	} else {
		// Update without changing password
		result, err = repo.UpdateSMTPConfigurationWithoutPassword(ctx,
			configID, updates.Name, updates.SMTPHost, updates.SMTPPort,
			updates.SecurityType, updates.Username, updates.FromEmail,
			updates.FromName, updates.ReplyToEmail, updates.ConnectionTimeout,
			updates.ReadTimeout, updates.MaxConnections, updates.MaxEmailsPerHour,
			updates.MaxEmailsPerDay, updates.Enabled, updates.IsDefault,
			updates.VerifySSL, updates.TestMode, time.Now(), updatedByUserID,
		)
	}

	if err != nil {
		return fmt.Errorf("failed to update SMTP configuration: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("SMTP configuration not found")
	}

	logger.Info("Updated SMTP configuration: %s (%s)", updates.Name, configID)
	return nil
}

// DeleteSMTPConfiguration deletes an SMTP configuration
func (s *EmailService) DeleteSMTPConfiguration(ctx context.Context, configID string) error {
	repo := repository.NewAdminConfigSQL(s.connectionPool.GetDB())

	// Check if configuration is in use
	var queueCount int
	err := repo.CountActiveEmailQueueForConfigRow(ctx, configID).Scan(&queueCount)
	if err != nil {
		return fmt.Errorf("failed to check SMTP configuration usage: %w", err)
	}

	if queueCount > 0 {
		return fmt.Errorf("cannot delete SMTP configuration: %d emails are queued using this configuration", queueCount)
	}

	// Delete configuration
	result, err := repo.DeleteSMTPConfiguration(ctx, configID)
	if err != nil {
		return fmt.Errorf("failed to delete SMTP configuration: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("SMTP configuration not found")
	}

	logger.Info("Deleted SMTP configuration: %s", configID)
	return nil
}

// TestSMTPConfiguration tests SMTP configuration
func (s *EmailService) TestSMTPConfiguration(ctx context.Context, configID string) error {
	config, err := s.GetSMTPConfiguration(ctx, configID)
	if err != nil {
		return fmt.Errorf("failed to get SMTP configuration: %w", err)
	}

	// Test SMTP connection
	err = s.testSMTPConnection(config)

	// Update test status in database
	var testStatus, testErrorMessage string

	if err != nil {
		testStatus = "failed"
		testErrorMessage = err.Error()
	} else {
		testStatus = "success"
		testErrorMessage = ""
	}

	updateErr := repository.NewAdminConfigSQL(s.connectionPool.GetDB()).SetSMTPTestStatus(ctx,
		time.Now(), testStatus, testErrorMessage, configID,
	)
	if updateErr != nil {
		logger.Info("Failed to update SMTP test status: %v", updateErr)
	}

	return err
}

// testSMTPConnection tests SMTP connection
func (s *EmailService) testSMTPConnection(config *SMTPConfiguration) error {
	// Build server address
	serverAddr := fmt.Sprintf("%s:%d", config.SMTPHost, config.SMTPPort)

	// Create TLS config
	tlsConfig := &tls.Config{
		ServerName:         config.SMTPHost,
		InsecureSkipVerify: !config.VerifySSL, // #nosec G402 - User-configurable for internal SMTP servers
		MinVersion:         tls.VersionTLS12,  // SMTP servers may not support TLS 1.3 yet
		CipherSuites: []uint16{
			tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
		},
	}

	var client *smtp.Client
	var err error

	switch config.SecurityType {
	case "ssl":
		// Direct SSL connection
		conn, err := tls.Dial("tcp", serverAddr, tlsConfig)
		if err != nil {
			return fmt.Errorf("failed to connect with SSL: %w", err)
		}
		defer func() {
			if err := conn.Close(); err != nil {
				// Failed to close conn
			}
		}()

		client, err = smtp.NewClient(conn, config.SMTPHost)
		if err != nil {
			return fmt.Errorf("failed to create SMTP client: %w", err)
		}

	case "starttls":
		// Plain connection then STARTTLS
		client, err = smtp.Dial(serverAddr)
		if err != nil {
			return fmt.Errorf("failed to connect to SMTP server: %w", err)
		}

		if err = client.StartTLS(tlsConfig); err != nil {
			_ = client.Close()
			return fmt.Errorf("failed to start TLS: %w", err)
		}

	default:
		// Plain connection (no encryption)
		client, err = smtp.Dial(serverAddr)
		if err != nil {
			return fmt.Errorf("failed to connect to SMTP server: %w", err)
		}
	}

	defer func() {
		if err := client.Close(); err != nil {
			// Failed to close client
		}
	}()

	// Test authentication if credentials provided
	if config.Username != "" && config.Password != "" {
		auth := smtp.PlainAuth("", config.Username, config.Password, config.SMTPHost)
		if err = client.Auth(auth); err != nil {
			return fmt.Errorf("SMTP authentication failed: %w", err)
		}
	}

	return nil
}

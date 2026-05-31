package main

import (
	"context"
	"crypto/tls"
	"database/sql"
	"fmt"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
	"net/smtp"
	"time"

	"github.com/google/uuid"
)

// GetSMTPConfigurations retrieves all SMTP configurations
func (s *EmailService) GetSMTPConfigurations(ctx context.Context) ([]*SMTPConfiguration, error) {
	db := s.connectionPool.GetDB()

	query := `
		SELECT id, name, smtp_host, smtp_port, security_type, username,
		       from_email, from_name, reply_to_email, connection_timeout,
		       read_timeout, max_connections, max_emails_per_hour,
		       max_emails_per_day, enabled, is_default, verify_ssl,
		       test_mode, created_at, updated_at, created_by,
		       last_tested_at, test_status, test_error_message
		FROM smtp_configurations
		ORDER BY is_default DESC, name
	`

	rows, err := db.QueryContext(ctx, query)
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
	db := s.connectionPool.GetDB()

	query := `
		SELECT id, name, smtp_host, smtp_port, security_type, username,
		       password_encrypted, encryption_key_id, from_email, from_name,
		       reply_to_email, connection_timeout, read_timeout, max_connections,
		       max_emails_per_hour, max_emails_per_day, enabled, is_default,
		       verify_ssl, test_mode, created_at, updated_at, created_by,
		       last_tested_at, test_status, test_error_message
		FROM smtp_configurations
		WHERE id = $1
	`

	var config SMTPConfiguration
	var passwordEncrypted EncryptedString
	var encryptionKeyID string
	var createdBy, replyToEmail, testErrorMessage sql.NullString
	var lastTestedAt sql.NullTime
	var testStatus sql.NullString

	err := db.QueryRowContext(ctx, query, configID).Scan(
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

	db := s.connectionPool.GetDB()
	query := `
		INSERT INTO smtp_configurations (
			id, name, smtp_host, smtp_port, security_type, username,
			password_encrypted, encryption_key_id, from_email, from_name,
			reply_to_email, connection_timeout, read_timeout, max_connections,
			max_emails_per_hour, max_emails_per_day, enabled, is_default,
			verify_ssl, test_mode, created_at, updated_at, created_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23
		)
	`

	_, err := db.ExecContext(ctx, query,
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

	db := s.connectionPool.GetDB()

	var query string
	var args []interface{}

	if encryptedPassword != "" {
		// Update with new password
		query = `
			UPDATE smtp_configurations SET
				name = $2, smtp_host = $3, smtp_port = $4, security_type = $5,
				username = $6, password_encrypted = $7, encryption_key_id = $8,
				from_email = $9, from_name = $10, reply_to_email = $11,
				connection_timeout = $12, read_timeout = $13, max_connections = $14,
				max_emails_per_hour = $15, max_emails_per_day = $16, enabled = $17,
				is_default = $18, verify_ssl = $19, test_mode = $20,
				updated_at = $21, updated_by = $22
			WHERE id = $1
		`
		args = []interface{}{
			configID, updates.Name, updates.SMTPHost, updates.SMTPPort,
			updates.SecurityType, updates.Username, encryptedPassword, keyID,
			updates.FromEmail, updates.FromName, updates.ReplyToEmail,
			updates.ConnectionTimeout, updates.ReadTimeout, updates.MaxConnections,
			updates.MaxEmailsPerHour, updates.MaxEmailsPerDay, updates.Enabled,
			updates.IsDefault, updates.VerifySSL, updates.TestMode,
			time.Now(), updatedByUserID,
		}
	} else {
		// Update without changing password
		query = `
			UPDATE smtp_configurations SET
				name = $2, smtp_host = $3, smtp_port = $4, security_type = $5,
				username = $6, from_email = $7, from_name = $8, reply_to_email = $9,
				connection_timeout = $10, read_timeout = $11, max_connections = $12,
				max_emails_per_hour = $13, max_emails_per_day = $14, enabled = $15,
				is_default = $16, verify_ssl = $17, test_mode = $18,
				updated_at = $19, updated_by = $20
			WHERE id = $1
		`
		args = []interface{}{
			configID, updates.Name, updates.SMTPHost, updates.SMTPPort,
			updates.SecurityType, updates.Username, updates.FromEmail,
			updates.FromName, updates.ReplyToEmail, updates.ConnectionTimeout,
			updates.ReadTimeout, updates.MaxConnections, updates.MaxEmailsPerHour,
			updates.MaxEmailsPerDay, updates.Enabled, updates.IsDefault,
			updates.VerifySSL, updates.TestMode, time.Now(), updatedByUserID,
		}
	}

	result, err := db.ExecContext(ctx, query, args...)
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
	db := s.connectionPool.GetDB()

	// Check if configuration is in use
	var queueCount int
	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM email_queue WHERE smtp_config_id = $1 AND status IN ('pending', 'sending')", configID).Scan(&queueCount)
	if err != nil {
		return fmt.Errorf("failed to check SMTP configuration usage: %w", err)
	}

	if queueCount > 0 {
		return fmt.Errorf("cannot delete SMTP configuration: %d emails are queued using this configuration", queueCount)
	}

	// Delete configuration
	result, err := repository.NewAdminConfigSQL(db).DeleteSMTPConfiguration(ctx, configID)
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
	db := s.connectionPool.GetDB()
	var testStatus, testErrorMessage string

	if err != nil {
		testStatus = "failed"
		testErrorMessage = err.Error()
	} else {
		testStatus = "success"
		testErrorMessage = ""
	}

	_, updateErr := db.ExecContext(ctx,
		"UPDATE smtp_configurations SET last_tested_at = $1, test_status = $2, test_error_message = $3 WHERE id = $4",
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

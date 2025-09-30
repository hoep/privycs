package main

import (
	"bytes"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/smtp"
	"strings"
	texttemplate "text/template"
	"time"

	"github.com/google/uuid"
)

// EmailService handles email operations
type EmailService struct {
	connectionPool *ConnectionPoolManager
	config         *EmailConfig
	defaultSMTP    *SMTPConfiguration
}

// EmailConfig contains email service configuration
type EmailConfig struct {
	MaxQueueSize      int
	MaxRetryAttempts  int
	RetryDelay        time.Duration
	QueueProcessDelay time.Duration
	DefaultFromName   string
	DefaultReplyTo    string
}

// SMTPConfiguration represents SMTP server configuration
type SMTPConfiguration struct {
	ID                string     `json:"id"`
	Name              string     `json:"name"`
	SMTPHost          string     `json:"smtp_host"`
	SMTPPort          int        `json:"smtp_port"`
	SecurityType      string     `json:"security_type"` // none, ssl, starttls
	Username          string     `json:"username"`
	Password          string     `json:"-"` // Never include in JSON responses
	FromEmail         string     `json:"from_email"`
	FromName          string     `json:"from_name"`
	ReplyToEmail      string     `json:"reply_to_email,omitempty"`
	ConnectionTimeout int        `json:"connection_timeout"`
	ReadTimeout       int        `json:"read_timeout"`
	MaxConnections    int        `json:"max_connections"`
	MaxEmailsPerHour  int        `json:"max_emails_per_hour"`
	MaxEmailsPerDay   int        `json:"max_emails_per_day"`
	Enabled           bool       `json:"enabled"`
	IsDefault         bool       `json:"is_default"`
	VerifySSL         bool       `json:"verify_ssl"`
	TestMode          bool       `json:"test_mode"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	CreatedBy         string     `json:"created_by,omitempty"`
	LastTestedAt      *time.Time `json:"last_tested_at,omitempty"`
	TestStatus        string     `json:"test_status,omitempty"`
	TestErrorMessage  string     `json:"test_error_message,omitempty"`
}

// EmailTemplate represents an email template
type EmailTemplate struct {
	ID                string    `json:"id"`
	TemplateKey       string    `json:"template_key"`
	Name              string    `json:"name"`
	Description       string    `json:"description,omitempty"`
	Subject           string    `json:"subject"`
	HTMLContent       string    `json:"html_content"`
	TextContent       string    `json:"text_content,omitempty"`
	RequiredVariables []string  `json:"required_variables"`
	OptionalVariables []string  `json:"optional_variables,omitempty"`
	Category          string    `json:"category"`
	Priority          int       `json:"priority"`
	Enabled           bool      `json:"enabled"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	CreatedBy         string    `json:"created_by,omitempty"`
	Version           int       `json:"version"`
}

// EmailQueueItem represents an email in the queue
type EmailQueueItem struct {
	ID                string                 `json:"id"`
	SMTPConfigID      string                 `json:"smtp_config_id,omitempty"`
	TemplateID        string                 `json:"template_id,omitempty"`
	ToEmail           string                 `json:"to_email"`
	ToName            string                 `json:"to_name,omitempty"`
	CCEmails          []string               `json:"cc_emails,omitempty"`
	BCCEmails         []string               `json:"bcc_emails,omitempty"`
	Subject           string                 `json:"subject"`
	HTMLContent       string                 `json:"html_content,omitempty"`
	TextContent       string                 `json:"text_content,omitempty"`
	TemplateVariables map[string]interface{} `json:"template_variables,omitempty"`
	Priority          int                    `json:"priority"`
	SendAfter         time.Time              `json:"send_after"`
	MaxAttempts       int                    `json:"max_attempts"`
	AttemptCount      int                    `json:"attempt_count"`
	Status            string                 `json:"status"` // pending, sending, sent, failed, cancelled
	SentAt            *time.Time             `json:"sent_at,omitempty"`
	FailedAt          *time.Time             `json:"failed_at,omitempty"`
	ErrorMessage      string                 `json:"error_message,omitempty"`
	MessageID         string                 `json:"message_id,omitempty"`
	DeliveryStatus    string                 `json:"delivery_status,omitempty"`
	UserID            string                 `json:"user_id,omitempty"`
	Context           string                 `json:"context,omitempty"`
	CreatedAt         time.Time              `json:"created_at"`
	UpdatedAt         time.Time              `json:"updated_at"`
}

// NewEmailService creates a new email service
func NewEmailService(connectionPool *ConnectionPoolManager) (*EmailService, error) {
	config := &EmailConfig{
		MaxQueueSize:      1000,
		MaxRetryAttempts:  3,
		RetryDelay:        5 * time.Minute,
		QueueProcessDelay: 10 * time.Second,
		DefaultFromName:   "Privycs",
	}

	return &EmailService{
		connectionPool: connectionPool,
		config:         config,
	}, nil
}

// GetSMTPConfigurations retrieves all SMTP configurations
func (s *EmailService) GetSMTPConfigurations() ([]*SMTPConfiguration, error) {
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

	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query SMTP configurations: %w", err)
	}
	defer rows.Close()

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
func (s *EmailService) GetSMTPConfiguration(configID string) (*SMTPConfiguration, error) {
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
	var passwordEncrypted, encryptionKeyID string
	var createdBy, replyToEmail, testErrorMessage sql.NullString
	var lastTestedAt sql.NullTime
	var testStatus sql.NullString

	err := db.QueryRow(query, configID).Scan(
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

	// For now, use password as stored (TODO: implement proper encryption)
	if passwordEncrypted != "" && passwordEncrypted != "ENCRYPTED_PLACEHOLDER" {
		config.Password = passwordEncrypted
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
func (s *EmailService) CreateSMTPConfiguration(config *SMTPConfiguration, createdByUserID string) error {
	if config.Name == "" || config.SMTPHost == "" || config.FromEmail == "" {
		return fmt.Errorf("name, smtp_host, and from_email are required")
	}

	// Encrypt password
	var encryptedPassword, keyID string
	// For now, store password as plain text (TODO: implement proper encryption)
	if config.Password != "" {
		encryptedPassword = config.Password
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

	_, err := db.Exec(query,
		config.ID, config.Name, config.SMTPHost, config.SMTPPort,
		config.SecurityType, config.Username, encryptedPassword, keyID,
		config.FromEmail, config.FromName, config.ReplyToEmail,
		config.ConnectionTimeout, config.ReadTimeout, config.MaxConnections,
		config.MaxEmailsPerHour, config.MaxEmailsPerDay, config.Enabled,
		config.IsDefault, config.VerifySSL, config.TestMode,
		config.CreatedAt, config.UpdatedAt, config.CreatedBy,
	)

	if err != nil {
		return fmt.Errorf("failed to create SMTP configuration: %w", err)
	}

	log.Printf("Created SMTP configuration: %s (%s)", config.Name, config.ID)
	return nil
}

// UpdateSMTPConfiguration updates an existing SMTP configuration
func (s *EmailService) UpdateSMTPConfiguration(configID string, updates *SMTPConfiguration, updatedByUserID string) error {
	// For now, store password as plain text (TODO: implement proper encryption)
	var encryptedPassword, keyID string
	if updates.Password != "" {
		encryptedPassword = updates.Password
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

	result, err := db.Exec(query, args...)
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

	log.Printf("Updated SMTP configuration: %s (%s)", updates.Name, configID)
	return nil
}

// DeleteSMTPConfiguration deletes an SMTP configuration
func (s *EmailService) DeleteSMTPConfiguration(configID string) error {
	db := s.connectionPool.GetDB()

	// Check if configuration is in use
	var queueCount int
	err := db.QueryRow("SELECT COUNT(*) FROM email_queue WHERE smtp_config_id = $1 AND status IN ('pending', 'sending')", configID).Scan(&queueCount)
	if err != nil {
		return fmt.Errorf("failed to check SMTP configuration usage: %w", err)
	}

	if queueCount > 0 {
		return fmt.Errorf("cannot delete SMTP configuration: %d emails are queued using this configuration", queueCount)
	}

	// Delete configuration
	result, err := db.Exec("DELETE FROM smtp_configurations WHERE id = $1", configID)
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

	log.Printf("Deleted SMTP configuration: %s", configID)
	return nil
}

// TestSMTPConfiguration tests SMTP configuration
func (s *EmailService) TestSMTPConfiguration(configID string) error {
	config, err := s.GetSMTPConfiguration(configID)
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

	_, updateErr := db.Exec(
		"UPDATE smtp_configurations SET last_tested_at = $1, test_status = $2, test_error_message = $3 WHERE id = $4",
		time.Now(), testStatus, testErrorMessage, configID,
	)
	if updateErr != nil {
		log.Printf("Failed to update SMTP test status: %v", updateErr)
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
		InsecureSkipVerify: !config.VerifySSL,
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
		defer conn.Close()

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
			client.Close()
			return fmt.Errorf("failed to start TLS: %w", err)
		}

	default:
		// Plain connection (no encryption)
		client, err = smtp.Dial(serverAddr)
		if err != nil {
			return fmt.Errorf("failed to connect to SMTP server: %w", err)
		}
	}

	defer client.Close()

	// Test authentication if credentials provided
	if config.Username != "" && config.Password != "" {
		auth := smtp.PlainAuth("", config.Username, config.Password, config.SMTPHost)
		if err = client.Auth(auth); err != nil {
			return fmt.Errorf("SMTP authentication failed: %w", err)
		}
	}

	return nil
}

// SendEmail sends an email using the specified SMTP configuration
func (s *EmailService) SendEmail(email *EmailQueueItem, smtpConfig *SMTPConfiguration) error {
	if smtpConfig.TestMode {
		log.Printf("TEST MODE: Would send email to %s with subject '%s'", email.ToEmail, email.Subject)
		return nil
	}

	// Build message
	message, err := s.buildEmailMessage(email, smtpConfig)
	if err != nil {
		return fmt.Errorf("failed to build email message: %w", err)
	}

	// Send email
	err = s.sendSMTPEmail(smtpConfig, email.ToEmail, message)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	log.Printf("Email sent successfully to %s", email.ToEmail)
	return nil
}

// buildEmailMessage builds the email message
func (s *EmailService) buildEmailMessage(email *EmailQueueItem, smtpConfig *SMTPConfiguration) (string, error) {
	var buffer bytes.Buffer

	// Headers
	buffer.WriteString(fmt.Sprintf("From: %s <%s>\r\n", smtpConfig.FromName, smtpConfig.FromEmail))
	buffer.WriteString(fmt.Sprintf("To: %s", email.ToEmail))
	if email.ToName != "" {
		buffer.WriteString(fmt.Sprintf(" <%s>", email.ToName))
	}
	buffer.WriteString("\r\n")

	// CC and BCC
	if len(email.CCEmails) > 0 {
		buffer.WriteString(fmt.Sprintf("Cc: %s\r\n", strings.Join(email.CCEmails, ", ")))
	}

	if smtpConfig.ReplyToEmail != "" {
		buffer.WriteString(fmt.Sprintf("Reply-To: %s\r\n", smtpConfig.ReplyToEmail))
	}

	buffer.WriteString(fmt.Sprintf("Subject: %s\r\n", email.Subject))
	buffer.WriteString("MIME-Version: 1.0\r\n")

	// Content
	if email.HTMLContent != "" && email.TextContent != "" {
		// Multipart email
		boundary := fmt.Sprintf("boundary_%s", uuid.New().String())
		buffer.WriteString(fmt.Sprintf("Content-Type: multipart/alternative; boundary=\"%s\"\r\n\r\n", boundary))

		// Text part
		buffer.WriteString(fmt.Sprintf("--%s\r\n", boundary))
		buffer.WriteString("Content-Type: text/plain; charset=utf-8\r\n\r\n")
		buffer.WriteString(email.TextContent)
		buffer.WriteString("\r\n\r\n")

		// HTML part
		buffer.WriteString(fmt.Sprintf("--%s\r\n", boundary))
		buffer.WriteString("Content-Type: text/html; charset=utf-8\r\n\r\n")
		buffer.WriteString(email.HTMLContent)
		buffer.WriteString("\r\n\r\n")

		buffer.WriteString(fmt.Sprintf("--%s--\r\n", boundary))

	} else if email.HTMLContent != "" {
		// HTML only
		buffer.WriteString("Content-Type: text/html; charset=utf-8\r\n\r\n")
		buffer.WriteString(email.HTMLContent)

	} else {
		// Text only
		buffer.WriteString("Content-Type: text/plain; charset=utf-8\r\n\r\n")
		buffer.WriteString(email.TextContent)
	}

	return buffer.String(), nil
}

// sendSMTPEmail sends email via SMTP (IPv4 only to avoid blocklist issues)
func (s *EmailService) sendSMTPEmail(config *SMTPConfiguration, toEmail, message string) error {
	// Build server address (IPv6 compatible)
	serverAddr := net.JoinHostPort(config.SMTPHost, fmt.Sprintf("%d", config.SMTPPort))

	// Create TLS config
	tlsConfig := &tls.Config{
		ServerName:         config.SMTPHost,
		InsecureSkipVerify: !config.VerifySSL,
	}

	var client *smtp.Client
	var err error

	switch config.SecurityType {
	case "SSL":
		// Direct SSL connection with IPv4 only
		dialer := &net.Dialer{
			Timeout: time.Duration(config.ConnectionTimeout) * time.Second,
		}
		conn, err := tls.DialWithDialer(dialer, "tcp4", serverAddr, tlsConfig)
		if err != nil {
			return fmt.Errorf("failed to connect with SSL: %w", err)
		}
		defer conn.Close()

		client, err = smtp.NewClient(conn, config.SMTPHost)
		if err != nil {
			return fmt.Errorf("failed to create SMTP client: %w", err)
		}

	case "STARTTLS":
		// Plain connection then STARTTLS with IPv4 only
		dialer := &net.Dialer{
			Timeout: time.Duration(config.ConnectionTimeout) * time.Second,
		}
		conn, err := dialer.Dial("tcp4", serverAddr)
		if err != nil {
			return fmt.Errorf("failed to connect to SMTP server: %w", err)
		}

		client, err = smtp.NewClient(conn, config.SMTPHost)
		if err != nil {
			conn.Close()
			return fmt.Errorf("failed to create SMTP client: %w", err)
		}

		if err = client.StartTLS(tlsConfig); err != nil {
			client.Close()
			return fmt.Errorf("failed to start TLS: %w", err)
		}

	default:
		// Plain connection (no encryption) with IPv4 only
		dialer := &net.Dialer{
			Timeout: time.Duration(config.ConnectionTimeout) * time.Second,
		}
		conn, err := dialer.Dial("tcp4", serverAddr)
		if err != nil {
			return fmt.Errorf("failed to connect to SMTP server: %w", err)
		}

		client, err = smtp.NewClient(conn, config.SMTPHost)
		if err != nil {
			conn.Close()
			return fmt.Errorf("failed to create SMTP client: %w", err)
		}
	}

	defer client.Close()

	// Authenticate if credentials provided
	if config.Username != "" && config.Password != "" {
		auth := smtp.PlainAuth("", config.Username, config.Password, config.SMTPHost)
		if err = client.Auth(auth); err != nil {
			return fmt.Errorf("SMTP authentication failed: %w", err)
		}
	}

	// Set sender
	if err = client.Mail(config.FromEmail); err != nil {
		return fmt.Errorf("failed to set sender: %w", err)
	}

	// Set recipient
	if err = client.Rcpt(toEmail); err != nil {
		return fmt.Errorf("failed to set recipient: %w", err)
	}

	// Send message
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("failed to get data writer: %w", err)
	}

	_, err = writer.Write([]byte(message))
	if err != nil {
		writer.Close()
		return fmt.Errorf("failed to write message: %w", err)
	}

	err = writer.Close()
	if err != nil {
		return fmt.Errorf("failed to close message writer: %w", err)
	}

	return client.Quit()
}

// GetEmailTemplates retrieves email templates
func (s *EmailService) GetEmailTemplates(category string) ([]*EmailTemplate, error) {
	db := s.connectionPool.GetDB()

	query := `
		SELECT id, template_key, name, description, subject, html_content,
		       text_content, required_variables, optional_variables,
		       category, priority, enabled, created_at, updated_at,
		       created_by, version
		FROM email_templates
	`

	var args []interface{}
	if category != "" {
		query += " WHERE category = $1"
		args = append(args, category)
	}
	query += " ORDER BY category, name"

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query email templates: %w", err)
	}
	defer rows.Close()

	var templates []*EmailTemplate
	for rows.Next() {
		var template EmailTemplate
		var description, textContent, optionalVariablesJSON sql.NullString
		var requiredVariablesJSON string
		var createdBy sql.NullString

		err := rows.Scan(
			&template.ID, &template.TemplateKey, &template.Name, &description,
			&template.Subject, &template.HTMLContent, &textContent,
			&requiredVariablesJSON, &optionalVariablesJSON, &template.Category,
			&template.Priority, &template.Enabled, &template.CreatedAt,
			&template.UpdatedAt, &createdBy, &template.Version,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan email template: %w", err)
		}

		if description.Valid {
			template.Description = description.String
		}
		if textContent.Valid {
			template.TextContent = textContent.String
		}
		if createdBy.Valid {
			template.CreatedBy = createdBy.String
		}

		// Parse JSON arrays
		if err := json.Unmarshal([]byte(requiredVariablesJSON), &template.RequiredVariables); err != nil {
			log.Printf("Warning: failed to parse required variables for template %s: %v", template.ID, err)
			template.RequiredVariables = []string{}
		}

		if optionalVariablesJSON.Valid {
			if err := json.Unmarshal([]byte(optionalVariablesJSON.String), &template.OptionalVariables); err != nil {
				log.Printf("Warning: failed to parse optional variables for template %s: %v", template.ID, err)
			}
		}

		templates = append(templates, &template)
	}

	return templates, nil
}

// RenderEmailTemplate renders an email template with variables
func (s *EmailService) RenderEmailTemplate(templateKey string, variables map[string]interface{}) (*EmailQueueItem, error) {
	db := s.connectionPool.GetDB()

	// Get template
	query := `
		SELECT id, template_key, name, subject, html_content, text_content,
		       required_variables, priority
		FROM email_templates
		WHERE template_key = $1 AND enabled = true
	`

	var template EmailTemplate
	var textContent sql.NullString
	var requiredVariablesJSON string

	err := db.QueryRow(query, templateKey).Scan(
		&template.ID, &template.TemplateKey, &template.Name,
		&template.Subject, &template.HTMLContent, &textContent,
		&requiredVariablesJSON, &template.Priority,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("email template not found: %s", templateKey)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get email template: %w", err)
	}

	if textContent.Valid {
		template.TextContent = textContent.String
	}

	// Parse required variables
	if err := json.Unmarshal([]byte(requiredVariablesJSON), &template.RequiredVariables); err != nil {
		return nil, fmt.Errorf("failed to parse required variables: %w", err)
	}

	// Validate required variables
	for _, required := range template.RequiredVariables {
		if _, exists := variables[required]; !exists {
			return nil, fmt.Errorf("required template variable missing: %s", required)
		}
	}

	// Render templates
	renderedSubject, err := s.renderTemplate(template.Subject, variables)
	if err != nil {
		return nil, fmt.Errorf("failed to render subject: %w", err)
	}

	renderedHTML, err := s.renderTemplate(template.HTMLContent, variables)
	if err != nil {
		return nil, fmt.Errorf("failed to render HTML content: %w", err)
	}

	var renderedText string
	if template.TextContent != "" {
		renderedText, err = s.renderTemplate(template.TextContent, variables)
		if err != nil {
			return nil, fmt.Errorf("failed to render text content: %w", err)
		}
	}

	// Create email queue item
	email := &EmailQueueItem{
		ID:                uuid.New().String(),
		TemplateID:        template.ID,
		Subject:           renderedSubject,
		HTMLContent:       renderedHTML,
		TextContent:       renderedText,
		TemplateVariables: variables,
		Priority:          template.Priority,
		SendAfter:         time.Now(),
		MaxAttempts:       s.config.MaxRetryAttempts,
		Status:            "pending",
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	return email, nil
}

// renderTemplate renders a template with variables
func (s *EmailService) renderTemplate(templateStr string, variables map[string]interface{}) (string, error) {
	tmpl, err := texttemplate.New("email").Parse(templateStr)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	var buffer bytes.Buffer
	err = tmpl.Execute(&buffer, variables)
	if err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buffer.String(), nil
}

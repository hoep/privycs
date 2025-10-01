package main

import (
	"time"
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

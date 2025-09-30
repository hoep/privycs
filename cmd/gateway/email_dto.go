package main

import (
	"time"
)

// Email API Data Transfer Objects

// TestEmailRequest represents test email request from frontend
type TestEmailRequest struct {
	ToEmail string `json:"to_email"`
	Subject string `json:"subject"`
	Message string `json:"message"`
}

// TemplateEmailRequest represents template-based email request
type TemplateEmailRequest struct {
	TemplateKey  string                 `json:"template_key"`
	ToEmail      string                 `json:"to_email"`
	ToName       string                 `json:"to_name"`
	Variables    map[string]interface{} `json:"variables"`
	SMTPConfigID string                 `json:"smtp_config_id"`
	SendAfter    *time.Time             `json:"send_after"`
}

// FrontendEmailConfig represents simplified email config for frontend
type FrontendEmailConfig struct {
	Enabled    bool   `json:"enabled"`
	Host       string `json:"host"`
	Port       int    `json:"port"`
	Username   string `json:"username"`
	Password   string `json:"password"`
	Encryption string `json:"encryption"`
	FromEmail  string `json:"fromEmail"`
	FromName   string `json:"fromName"`
}

// FrontendEmailTestRequest represents test request for frontend
type FrontendEmailTestRequest struct {
	Enabled    bool   `json:"enabled"`
	Host       string `json:"host"`
	Port       int    `json:"port"`
	Username   string `json:"username"`
	Password   string `json:"password"`
	Encryption string `json:"encryption"`
	FromEmail  string `json:"fromEmail"`
	FromName   string `json:"fromName"`
}

// APIResponse represents standard API response structure
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// SMTPConfigResponse represents SMTP configuration response
type SMTPConfigResponse struct {
	Success        bool                  `json:"success"`
	Configurations []*SMTPConfiguration `json:"configurations,omitempty"`
	Configuration  *SMTPConfiguration   `json:"configuration,omitempty"`
	Message        string                `json:"message,omitempty"`
}

// EmailTemplatesResponse represents email templates response
type EmailTemplatesResponse struct {
	Success   bool                 `json:"success"`
	Templates []*EmailTemplate   `json:"templates"`
}

// EmailSendResponse represents email send response
type EmailSendResponse struct {
	Success bool             `json:"success"`
	Message string           `json:"message"`
	Email   *EmailQueueItem  `json:"email,omitempty"`
	Error   string           `json:"error,omitempty"`
}

// FrontendEmailConfigResponse represents frontend config response
type FrontendEmailConfigResponse struct {
	Success bool                    `json:"success"`
	Config  map[string]interface{}  `json:"config"`
}

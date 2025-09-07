package monitoring

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/smtp"
	"time"
)

// EmailAlertHandler handles alerts via email
type EmailAlertHandler struct {
	SMTPHost     string
	SMTPPort     int
	Username     string
	Password     string
	FromAddress  string
	ToAddresses  []string
	Subject      string
	Template     string
	MaxRetries   int
	RetryDelay   time.Duration
}

// SlackAlertHandler handles alerts via Slack webhook
type SlackAlertHandler struct {
	WebhookURL   string
	Channel      string
	Username     string
	IconEmoji    string
	MaxRetries   int
	RetryDelay   time.Duration
	HTTPTimeout  time.Duration
}

// WebhookAlertHandler handles generic webhook alerts
type WebhookAlertHandler struct {
	URL          string
	Method       string
	Headers      map[string]string
	MaxRetries   int
	RetryDelay   time.Duration
	HTTPTimeout  time.Duration
	AuthToken    string
}

// DatabaseAlertHandler stores alerts in database for audit trail
type DatabaseAlertHandler struct {
	// Database connection would be injected here
	MaxRetentionDays int
}

// NewEmailAlertHandler creates a new email alert handler
func NewEmailAlertHandler(config *EmailConfig) *EmailAlertHandler {
	return &EmailAlertHandler{
		SMTPHost:    config.SMTPHost,
		SMTPPort:    config.SMTPPort,
		Username:    config.Username,
		Password:    config.Password,
		FromAddress: config.FromAddress,
		ToAddresses: config.ToAddresses,
		Subject:     config.Subject,
		Template:    config.Template,
		MaxRetries:  3,
		RetryDelay:  5 * time.Second,
	}
}

// HandleAlert implements AlertHandler interface for email
func (e *EmailAlertHandler) HandleAlert(ctx context.Context, alert *HandshakeAlert) error {
	return e.sendEmailWithRetry(ctx, alert, 0)
}

// sendEmailWithRetry implements retry logic for email sending
func (e *EmailAlertHandler) sendEmailWithRetry(ctx context.Context, alert *HandshakeAlert, attempt int) error {
	if attempt >= e.MaxRetries {
		return fmt.Errorf("failed to send email after %d attempts", e.MaxRetries)
	}

	err := e.sendEmail(ctx, alert)
	if err != nil {
		log.Printf("Email send attempt %d failed: %v", attempt+1, err)
		
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(e.RetryDelay):
			return e.sendEmailWithRetry(ctx, alert, attempt+1)
		}
	}

	return nil
}

// sendEmail sends the actual email
func (e *EmailAlertHandler) sendEmail(ctx context.Context, alert *HandshakeAlert) error {
	auth := smtp.PlainAuth("", e.Username, e.Password, e.SMTPHost)
	
	body := e.formatEmailBody(alert)
	msg := e.buildEmailMessage(alert, body)

	addr := fmt.Sprintf("%s:%d", e.SMTPHost, e.SMTPPort)
	return smtp.SendMail(addr, auth, e.FromAddress, e.ToAddresses, []byte(msg))
}

// formatEmailBody formats the alert into email body
func (e *EmailAlertHandler) formatEmailBody(alert *HandshakeAlert) string {
	return fmt.Sprintf(`
WireGuard Alert: %s

Severity: %s
Interface: %s
Peer: %s
Message: %s
Timestamp: %s

Metadata:
%s

---
Privycs VPN Monitoring System
`, alert.Type, alert.Severity, alert.InterfaceID, alert.PeerID, 
   alert.Message, alert.Timestamp.Format(time.RFC3339), 
   e.formatMetadata(alert.Metadata))
}

// buildEmailMessage builds the complete email message
func (e *EmailAlertHandler) buildEmailMessage(alert *HandshakeAlert, body string) string {
	subject := fmt.Sprintf("[%s] %s - %s", alert.Severity, e.Subject, alert.Type)
	
	return fmt.Sprintf(`To: %s
Subject: %s
Content-Type: text/plain; charset=UTF-8

%s`, e.ToAddresses[0], subject, body)
}

// formatMetadata formats metadata for display
func (e *EmailAlertHandler) formatMetadata(metadata map[string]string) string {
	var buf bytes.Buffer
	for key, value := range metadata {
		buf.WriteString(fmt.Sprintf("  %s: %s\n", key, value))
	}
	return buf.String()
}

// NewSlackAlertHandler creates a new Slack alert handler
func NewSlackAlertHandler(config *SlackConfig) *SlackAlertHandler {
	return &SlackAlertHandler{
		WebhookURL:  config.WebhookURL,
		Channel:     config.Channel,
		Username:    config.Username,
		IconEmoji:   config.IconEmoji,
		MaxRetries:  3,
		RetryDelay:  2 * time.Second,
		HTTPTimeout: 10 * time.Second,
	}
}

// HandleAlert implements AlertHandler interface for Slack
func (s *SlackAlertHandler) HandleAlert(ctx context.Context, alert *HandshakeAlert) error {
	return s.sendSlackMessageWithRetry(ctx, alert, 0)
}

// sendSlackMessageWithRetry implements retry logic for Slack
func (s *SlackAlertHandler) sendSlackMessageWithRetry(ctx context.Context, alert *HandshakeAlert, attempt int) error {
	if attempt >= s.MaxRetries {
		return fmt.Errorf("failed to send Slack message after %d attempts", s.MaxRetries)
	}

	err := s.sendSlackMessage(ctx, alert)
	if err != nil {
		log.Printf("Slack send attempt %d failed: %v", attempt+1, err)
		
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(s.RetryDelay):
			return s.sendSlackMessageWithRetry(ctx, alert, attempt+1)
		}
	}

	return nil
}

// sendSlackMessage sends the actual Slack message
func (s *SlackAlertHandler) sendSlackMessage(ctx context.Context, alert *HandshakeAlert) error {
	payload := s.buildSlackPayload(alert)
	
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal Slack payload: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, s.HTTPTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "POST", s.WebhookURL, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return fmt.Errorf("failed to create HTTP request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send Slack webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Slack webhook returned status %d", resp.StatusCode)
	}

	return nil
}

// buildSlackPayload builds the Slack message payload
func (s *SlackAlertHandler) buildSlackPayload(alert *HandshakeAlert) map[string]interface{} {
	color := s.getSeverityColor(alert.Severity)
	
	return map[string]interface{}{
		"channel":   s.Channel,
		"username":  s.Username,
		"icon_emoji": s.IconEmoji,
		"attachments": []map[string]interface{}{
			{
				"color": color,
				"title": fmt.Sprintf("WireGuard Alert: %s", alert.Type),
				"fields": []map[string]interface{}{
					{
						"title": "Severity",
						"value": string(alert.Severity),
						"short": true,
					},
					{
						"title": "Interface",
						"value": alert.InterfaceID,
						"short": true,
					},
					{
						"title": "Peer",
						"value": alert.PeerID,
						"short": true,
					},
					{
						"title": "Message",
						"value": alert.Message,
						"short": false,
					},
					{
						"title": "Timestamp",
						"value": alert.Timestamp.Format(time.RFC3339),
						"short": true,
					},
				},
				"footer": "Privycs VPN Monitoring",
				"ts": alert.Timestamp.Unix(),
			},
		},
	}
}

// getSeverityColor returns color for Slack message based on severity
func (s *SlackAlertHandler) getSeverityColor(severity AlertSeverity) string {
	switch severity {
	case AlertSeverityCritical:
		return "danger"
	case AlertSeverityWarning:
		return "warning"
	case AlertSeverityInfo:
		return "good"
	default:
		return "#36a64f"
	}
}

// NewWebhookAlertHandler creates a new webhook alert handler
func NewWebhookAlertHandler(config *WebhookConfig) *WebhookAlertHandler {
	return &WebhookAlertHandler{
		URL:         config.URL,
		Method:      config.Method,
		Headers:     config.Headers,
		MaxRetries:  3,
		RetryDelay:  2 * time.Second,
		HTTPTimeout: 15 * time.Second,
		AuthToken:   config.AuthToken,
	}
}

// HandleAlert implements AlertHandler interface for webhooks
func (w *WebhookAlertHandler) HandleAlert(ctx context.Context, alert *HandshakeAlert) error {
	return w.sendWebhookWithRetry(ctx, alert, 0)
}

// sendWebhookWithRetry implements retry logic for webhooks
func (w *WebhookAlertHandler) sendWebhookWithRetry(ctx context.Context, alert *HandshakeAlert, attempt int) error {
	if attempt >= w.MaxRetries {
		return fmt.Errorf("failed to send webhook after %d attempts", w.MaxRetries)
	}

	err := w.sendWebhook(ctx, alert)
	if err != nil {
		log.Printf("Webhook send attempt %d failed: %v", attempt+1, err)
		
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.RetryDelay):
			return w.sendWebhookWithRetry(ctx, alert, attempt+1)
		}
	}

	return nil
}

// sendWebhook sends the actual webhook
func (w *WebhookAlertHandler) sendWebhook(ctx context.Context, alert *HandshakeAlert) error {
	jsonPayload, err := json.Marshal(alert)
	if err != nil {
		return fmt.Errorf("failed to marshal webhook payload: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, w.HTTPTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, w.Method, w.URL, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return fmt.Errorf("failed to create HTTP request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	
	if w.AuthToken != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", w.AuthToken))
	}

	for key, value := range w.Headers {
		req.Header.Set(key, value)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("webhook returned status %d", resp.StatusCode)
	}

	return nil
}

// Configuration structures for alert handlers
type EmailConfig struct {
	SMTPHost     string   `yaml:"smtp_host"`
	SMTPPort     int      `yaml:"smtp_port"`
	Username     string   `yaml:"username"`
	Password     string   `yaml:"password"`
	FromAddress  string   `yaml:"from_address"`
	ToAddresses  []string `yaml:"to_addresses"`
	Subject      string   `yaml:"subject"`
	Template     string   `yaml:"template"`
}

type SlackConfig struct {
	WebhookURL string `yaml:"webhook_url"`
	Channel    string `yaml:"channel"`
	Username   string `yaml:"username"`
	IconEmoji  string `yaml:"icon_emoji"`
}

type WebhookConfig struct {
	URL       string            `yaml:"url"`
	Method    string            `yaml:"method"`
	Headers   map[string]string `yaml:"headers"`
	AuthToken string            `yaml:"auth_token"`
}
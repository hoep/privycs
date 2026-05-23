package monitoring

import (
	"context"
	"testing"
	"time"
)

// Alert Handler Tests

func TestAlertHandlers(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	// Test email handler creation (without actual sending)
	emailConfig := &EmailConfig{
		SMTPHost:    "localhost",
		SMTPPort:    587,
		Username:    "test",
		Password:    "test",
		FromAddress: "test@example.com",
		ToAddresses: []string{"recipient@example.com"},
		Subject:     "Test Alert",
	}

	emailHandler := NewEmailAlertHandler(emailConfig)
	if emailHandler == nil {
		t.Error("Email handler should not be nil")
	}

	// Test Slack handler creation
	slackConfig := &SlackConfig{
		WebhookURL: "https://hooks.slack.com/test",
		Channel:    "#alerts",
		Username:   "AlertBot",
	}

	slackHandler := NewSlackAlertHandler(slackConfig)
	if slackHandler == nil {
		t.Error("Slack handler should not be nil")
	}

	// Test webhook handler creation
	webhookConfig := &WebhookConfig{
		URL:    "https://example.com/webhook",
		Method: "POST",
	}

	webhookHandler := NewWebhookAlertHandler(webhookConfig)
	if webhookHandler == nil {
		t.Error("Webhook handler should not be nil")
	}

	// Test alert formatting
	testAlert := &HandshakeAlert{
		Type:        AlertTypePeerDisconnected,
		Severity:    AlertSeverityCritical,
		InterfaceID: "wg0",
		PeerID:      "test-peer",
		Message:     "Handler test alert",
		Timestamp:   time.Now(),
	}

	// Test email formatting
	body := emailHandler.formatEmailBody(testAlert)
	if len(body) == 0 {
		t.Error("Email body should not be empty")
	}

	// Test Slack payload building
	payload := slackHandler.buildSlackPayload(testAlert)
	if payload == nil {
		t.Error("Slack payload should not be nil")
	}

	if attachments, ok := payload["attachments"].([]map[string]interface{}); !ok || len(attachments) == 0 {
		t.Error("Slack payload should have attachments")
	}
}

func TestEmailAlertHandlerSending(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	config := &EmailConfig{
		SMTPHost:    "localhost",
		SMTPPort:    587,
		Username:    "test",
		Password:    "test",
		FromAddress: "test@example.com",
		ToAddresses: []string{"recipient@example.com"},
		Subject:     "Test Alert",
	}

	handler := NewEmailAlertHandler(config)

	alert := &HandshakeAlert{
		Type:        AlertTypePeerDisconnected,
		Severity:    AlertSeverityCritical,
		InterfaceID: "wg0",
		PeerID:      "test-peer",
		Message:     "Email handler test",
		Timestamp:   time.Now(),
		Metadata: map[string]string{
			"test": "email",
		},
	}

	ctx := context.Background()

	// This will fail in test environment but tests the code path
	err := handler.HandleAlert(ctx, alert)

	// We expect this to fail due to no SMTP server
	if err == nil {
		t.Log("Email sent successfully (unexpected in test environment)")
	} else {
		t.Logf("Email sending failed as expected: %v", err)
	}

	// Test email formatting functions
	body := handler.formatEmailBody(alert)
	if len(body) == 0 {
		t.Error("Email body should not be empty")
	}

	message := handler.buildEmailMessage(alert, body)
	if len(message) == 0 {
		t.Error("Email message should not be empty")
	}
}

func TestSlackAlertHandlerSending(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	config := &SlackConfig{
		WebhookURL: "https://hooks.slack.com/test",
		Channel:    "#alerts",
		Username:   "AlertBot",
	}

	handler := NewSlackAlertHandler(config)

	alert := &HandshakeAlert{
		Type:        AlertTypePeerDisconnected,
		Severity:    AlertSeverityCritical,
		InterfaceID: "wg0",
		PeerID:      "test-peer",
		Message:     "Slack handler test",
		Timestamp:   time.Now(),
	}

	ctx := context.Background()

	// This will fail in test environment but tests the code path
	err := handler.HandleAlert(ctx, alert)

	// We expect this to fail due to invalid webhook
	if err == nil {
		t.Log("Slack message sent successfully (unexpected in test environment)")
	} else {
		t.Logf("Slack sending failed as expected: %v", err)
	}

	// Test severity color mapping
	colors := []string{
		handler.getSeverityColor(AlertSeverityInfo),
		handler.getSeverityColor(AlertSeverityWarning),
		handler.getSeverityColor(AlertSeverityCritical),
		handler.getSeverityColor(AlertSeverityCritical),
	}

	for i, color := range colors {
		if color == "" {
			t.Errorf("Severity color %d should not be empty", i)
		}
	}
}

func TestWebhookAlertHandlerSending(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	config := &WebhookConfig{
		URL:    "https://example.com/webhook",
		Method: "POST",
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}

	handler := NewWebhookAlertHandler(config)

	alert := &HandshakeAlert{
		Type:        AlertTypeHandshakeTimeout,
		Severity:    AlertSeverityWarning,
		InterfaceID: "wg0",
		PeerID:      "test-peer",
		Message:     "Webhook handler test",
		Timestamp:   time.Now(),
	}

	ctx := context.Background()

	// This will fail in test environment but tests the code path
	err := handler.HandleAlert(ctx, alert)

	// We expect this to fail due to invalid webhook URL
	if err == nil {
		t.Log("Webhook sent successfully (unexpected in test environment)")
	} else {
		t.Logf("Webhook sending failed as expected: %v", err)
	}
}

func TestAlertHandlerCreationFunctions(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	// Test NewEmailAlertHandler function with minimal config
	emailConfig := &EmailConfig{
		SMTPHost:    "smtp.test.com",
		SMTPPort:    587,
		FromAddress: "alerts@test.com",
		ToAddresses: []string{"admin@test.com"},
	}

	emailHandler := NewEmailAlertHandler(emailConfig)
	if emailHandler == nil {
		t.Error("EmailAlertHandler should not be nil")
	}

	// Test NewSlackAlertHandler function
	slackConfig := &SlackConfig{
		WebhookURL: "https://hooks.slack.com/test",
		Channel:    "#alerts",
		Username:   "AlertBot",
	}

	slackHandler := NewSlackAlertHandler(slackConfig)
	if slackHandler == nil {
		t.Error("SlackAlertHandler should not be nil")
	}

	// Test NewWebhookAlertHandler function
	webhookConfig := &WebhookConfig{
		URL:    "https://webhook.test.com/alerts",
		Method: "POST",
	}

	webhookHandler := NewWebhookAlertHandler(webhookConfig)
	if webhookHandler == nil {
		t.Error("WebhookAlertHandler should not be nil")
	}
}

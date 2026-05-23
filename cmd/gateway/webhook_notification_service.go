package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// WebhookService sends notifications via generic HTTP webhooks
type WebhookService struct {
	getDB      func() *sql.DB
	httpClient *http.Client
}

// NewWebhookService creates a new webhook notification service
func NewWebhookService(getDB func() *sql.DB) *WebhookService {
	return &WebhookService{
		getDB:      getDB,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

// WebhookConfig holds per-user webhook configuration
type WebhookConfig struct {
	Enabled       bool
	URL           string
	Secret        string
	Notifications map[string]interface{}
}

// WebhookPayload is the JSON structure sent to the webhook URL
type WebhookPayload struct {
	Event     string                 `json:"event"`
	Severity  string                 `json:"severity"`
	Title     string                 `json:"title"`
	Message   string                 `json:"message"`
	Category  string                 `json:"category"`
	Timestamp time.Time              `json:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// SendNotification sends a webhook notification
func (s *WebhookService) SendNotification(ctx context.Context, userID string, event, title, message, severity, category string, metadata map[string]interface{}) error {
	config, err := s.getUserConfig(userID)
	if err != nil {
		return fmt.Errorf("failed to get webhook config: %w", err)
	}

	if !config.Enabled || config.URL == "" {
		return fmt.Errorf("webhook not configured for user %s", userID)
	}

	payload := WebhookPayload{
		Event:     event,
		Severity:  severity,
		Title:     title,
		Message:   message,
		Category:  category,
		Timestamp: time.Now(),
		Metadata:  metadata,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", config.URL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Privycs-Webhook/1.0")

	// HMAC signature if secret configured
	if config.Secret != "" {
		mac := hmac.New(sha256.New, []byte(config.Secret))
		mac.Write(body)
		signature := hex.EncodeToString(mac.Sum(nil))
		req.Header.Set("X-Privycs-Signature-256", "sha256="+signature)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("webhook request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("webhook returned %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// getUserConfig reads webhook config for a user
func (s *WebhookService) getUserConfig(userID string) (*WebhookConfig, error) {
	db := s.getDB()
	var enabled bool
	var webhookURL, secret sql.NullString
	var notifJSON []byte

	err := db.QueryRowContext(context.Background(), `
		SELECT COALESCE(webhook_enabled, false), webhook_url, webhook_secret, webhook_notifications
		FROM user_settings WHERE user_id = $1`, userID).Scan(&enabled, &webhookURL, &secret, &notifJSON)
	if err != nil {
		return nil, err
	}

	config := &WebhookConfig{Enabled: enabled}
	if webhookURL.Valid {
		config.URL = webhookURL.String
	}
	if secret.Valid {
		config.Secret = secret.String
	}
	if notifJSON != nil {
		_ = json.Unmarshal(notifJSON, &config.Notifications)
	}
	return config, nil
}

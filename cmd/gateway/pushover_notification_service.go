package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"io"
	"net/http"
	"net/url"
	"time"
)

// PushoverService handles Pushover push notifications
type PushoverService struct {
	getDB           func() *sql.DB
	agentKeyManager *AgentKeyManager
	apiURL          string
	validateURL     string
}

// PushoverConfig represents user's Pushover configuration
type PushoverConfig struct {
	Enabled       bool                   `json:"enabled"`
	UserKey       string                 `json:"user_key,omitempty"`
	APIToken      string                 `json:"api_token,omitempty"`
	Device        string                 `json:"device,omitempty"`
	Priority      int                    `json:"priority"`
	Sound         string                 `json:"sound"`
	VerifiedAt    *time.Time             `json:"verified_at,omitempty"`
	Notifications map[string]interface{} `json:"notifications"`
}

// PushoverMessage represents a message to send via Pushover
type PushoverMessage struct {
	UserKey   string `json:"user"`
	APIToken  string `json:"token"`
	Title     string `json:"title"`
	Message   string `json:"message"`
	Priority  int    `json:"priority,omitempty"`
	Sound     string `json:"sound,omitempty"`
	Device    string `json:"device,omitempty"`
	URL       string `json:"url,omitempty"`
	URLTitle  string `json:"url_title,omitempty"`
	Timestamp int64  `json:"timestamp,omitempty"`
	HTML      int    `json:"html,omitempty"`
}

// PushoverResponse represents Pushover API response
type PushoverResponse struct {
	Status  int      `json:"status"`
	Request string   `json:"request"`
	Errors  []string `json:"errors,omitempty"`
	User    string   `json:"user,omitempty"`
	Devices []string `json:"devices,omitempty"`
}

// PushoverSounds available notification sounds
var PushoverSounds = []string{
	"pushover", "bike", "bugle", "cashregister", "classical", "cosmic",
	"falling", "gamelan", "incoming", "intermission", "magic", "mechanical",
	"pianobar", "siren", "spacealarm", "tugboat", "alien", "climb",
	"persistent", "echo", "updown", "vibrate", "none",
}

// NewPushoverService creates a new Pushover notification service
func NewPushoverService(getDB func() *sql.DB, agentKeyManager *AgentKeyManager) *PushoverService {
	return &PushoverService{
		getDB:           getDB,
		agentKeyManager: agentKeyManager,
		apiURL:          "https://api.pushover.net/1/messages.json",
		validateURL:     "https://api.pushover.net/1/users/validate.json",
	}
}

// GetPushoverConfig retrieves user's Pushover configuration
func (s *PushoverService) GetPushoverConfig(ctx context.Context, userID string) (*PushoverConfig, error) {
	db := s.getDB()

	var config PushoverConfig
	var userKeyEnc, apiTokenEnc sql.NullString
	var device sql.NullString
	var verifiedAt sql.NullTime
	var notificationsJSON []byte

	err := db.QueryRowContext(ctx, `
		SELECT
			COALESCE(pushover_enabled, false),
			pushover_user_key_encrypted,
			pushover_api_token_encrypted,
			pushover_device,
			COALESCE(pushover_priority, 0),
			COALESCE(pushover_sound, 'pushover'),
			pushover_verified_at,
			COALESCE(pushover_notifications, '{}'::jsonb)
		FROM user_settings
		WHERE user_id = $1
	`, userID).Scan(
		&config.Enabled,
		&userKeyEnc,
		&apiTokenEnc,
		&device,
		&config.Priority,
		&config.Sound,
		&verifiedAt,
		&notificationsJSON,
	)

	if err == sql.ErrNoRows {
		// Return default config if no settings exist
		return &PushoverConfig{
			Enabled:  false,
			Priority: 0,
			Sound:    "pushover",
			Notifications: map[string]interface{}{
				"security_alerts":    true,
				"server_status":      true,
				"vpn_changes":        false,
				"maintenance":        true,
				"health_alerts":      true,
				"certificate_expiry": true,
			},
		}, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get pushover config: %w", err)
	}

	if device.Valid {
		config.Device = device.String
	}

	if verifiedAt.Valid {
		config.VerifiedAt = &verifiedAt.Time
	}

	// Parse notifications JSON
	if len(notificationsJSON) > 0 {
		if err := json.Unmarshal(notificationsJSON, &config.Notifications); err != nil {
			config.Notifications = make(map[string]interface{})
		}
	}

	// Don't return decrypted keys to frontend - just indicate if they're set
	config.UserKey = ""
	config.APIToken = ""
	if userKeyEnc.Valid && userKeyEnc.String != "" {
		config.UserKey = "********" // Indicate key is set
	}
	if apiTokenEnc.Valid && apiTokenEnc.String != "" {
		config.APIToken = "********" // Indicate token is set
	}

	return &config, nil
}

// SavePushoverConfig saves user's Pushover configuration
func (s *PushoverService) SavePushoverConfig(ctx context.Context, userID string, config *PushoverConfig) error {
	db := s.getDB()

	// Encrypt sensitive fields if provided
	var userKeyEnc, apiTokenEnc *string
	if config.UserKey != "" && config.UserKey != "********" {
		encrypted, err := s.agentKeyManager.EncryptKey(config.UserKey)
		if err != nil {
			return fmt.Errorf("failed to encrypt user key: %w", err)
		}
		userKeyEnc = &encrypted
	}
	if config.APIToken != "" && config.APIToken != "********" {
		encrypted, err := s.agentKeyManager.EncryptKey(config.APIToken)
		if err != nil {
			return fmt.Errorf("failed to encrypt API token: %w", err)
		}
		apiTokenEnc = &encrypted
	}

	// Marshal notifications to JSON
	notificationsJSON, err := json.Marshal(config.Notifications)
	if err != nil {
		return fmt.Errorf("failed to marshal notifications: %w", err)
	}

	// Upsert pushover settings
	query := `
		INSERT INTO user_settings (user_id, pushover_enabled, pushover_device, pushover_priority, pushover_sound, pushover_notifications)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_id) DO UPDATE SET
			pushover_enabled = EXCLUDED.pushover_enabled,
			pushover_device = EXCLUDED.pushover_device,
			pushover_priority = EXCLUDED.pushover_priority,
			pushover_sound = EXCLUDED.pushover_sound,
			pushover_notifications = EXCLUDED.pushover_notifications,
			updated_at = NOW()
	`

	_, err = db.ExecContext(ctx, query,
		userID,
		config.Enabled,
		nullIfEmptyStr(config.Device),
		config.Priority,
		config.Sound,
		notificationsJSON,
	)

	if err != nil {
		return fmt.Errorf("failed to save pushover config: %w", err)
	}

	// Update encrypted keys separately if provided
	if userKeyEnc != nil {
		_, err = db.ExecContext(ctx, `
			UPDATE user_settings SET pushover_user_key_encrypted = $1 WHERE user_id = $2
		`, *userKeyEnc, userID)
		if err != nil {
			return fmt.Errorf("failed to save user key: %w", err)
		}
	}

	if apiTokenEnc != nil {
		_, err = db.ExecContext(ctx, `
			UPDATE user_settings SET pushover_api_token_encrypted = $1 WHERE user_id = $2
		`, *apiTokenEnc, userID)
		if err != nil {
			return fmt.Errorf("failed to save API token: %w", err)
		}
	}

	return nil
}

// ValidateCredentials validates Pushover credentials with the API
func (s *PushoverService) ValidateCredentials(ctx context.Context, userID, userKey, apiToken string) (*PushoverResponse, error) {
	// Use provided keys or fetch from database
	if userKey == "" || userKey == "********" {
		storedUserKey, err := s.getDecryptedUserKey(ctx, userID)
		if err != nil {
			return nil, fmt.Errorf("no user key provided and none stored")
		}
		userKey = storedUserKey
	}

	if apiToken == "" || apiToken == "********" {
		storedToken, err := s.getDecryptedAPIToken(ctx, userID)
		if err != nil {
			// Use default system token if available
			apiToken = s.getSystemAPIToken()
			if apiToken == "" {
				return nil, fmt.Errorf("no API token provided and none stored")
			}
		} else {
			apiToken = storedToken
		}
	}

	// Call Pushover validate API
	data := url.Values{}
	data.Set("token", apiToken)
	data.Set("user", userKey)

	req, err := http.NewRequestWithContext(ctx, "POST", s.validateURL, bytes.NewBufferString(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to validate credentials: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var pushoverResp PushoverResponse
	if err := json.Unmarshal(body, &pushoverResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Update verified_at if successful
	if pushoverResp.Status == 1 {
		db := s.getDB()
		_, _ = db.ExecContext(ctx, `
			UPDATE user_settings SET pushover_verified_at = NOW() WHERE user_id = $1
		`, userID)
	}

	return &pushoverResp, nil
}

// SendNotification sends a push notification via Pushover
func (s *PushoverService) SendNotification(ctx context.Context, userID string, msg *PushoverMessage) error {
	db := s.getDB()

	// Get user's Pushover config
	var enabled bool
	var userKeyEnc, apiTokenEnc sql.NullString
	var device sql.NullString
	var priority int
	var sound string

	err := db.QueryRowContext(ctx, `
		SELECT
			COALESCE(pushover_enabled, false),
			pushover_user_key_encrypted,
			pushover_api_token_encrypted,
			pushover_device,
			COALESCE(pushover_priority, 0),
			COALESCE(pushover_sound, 'pushover')
		FROM user_settings
		WHERE user_id = $1
	`, userID).Scan(&enabled, &userKeyEnc, &apiTokenEnc, &device, &priority, &sound)

	if err != nil {
		return fmt.Errorf("failed to get pushover config: %w", err)
	}

	if !enabled {
		return fmt.Errorf("pushover notifications not enabled for user")
	}

	if !userKeyEnc.Valid || userKeyEnc.String == "" {
		return fmt.Errorf("pushover user key not configured")
	}

	// Decrypt user key
	userKey, err := s.agentKeyManager.decryptKey(userKeyEnc.String)
	if err != nil {
		return fmt.Errorf("failed to decrypt user key: %w", err)
	}

	// Decrypt or use system API token
	var apiToken string
	if apiTokenEnc.Valid && apiTokenEnc.String != "" {
		apiToken, err = s.agentKeyManager.decryptKey(apiTokenEnc.String)
		if err != nil {
			return fmt.Errorf("failed to decrypt API token: %w", err)
		}
	} else {
		apiToken = s.getSystemAPIToken()
		if apiToken == "" {
			return fmt.Errorf("no API token configured")
		}
	}

	// Set message fields from config if not overridden
	msg.UserKey = userKey
	msg.APIToken = apiToken
	if msg.Priority == 0 {
		msg.Priority = priority
	}
	if msg.Sound == "" {
		msg.Sound = sound
	}
	if msg.Device == "" && device.Valid {
		msg.Device = device.String
	}
	if msg.Timestamp == 0 {
		msg.Timestamp = time.Now().Unix()
	}

	// Send notification
	return s.sendPushoverMessage(ctx, userID, msg)
}

// sendPushoverMessage sends the actual message to Pushover API
func (s *PushoverService) sendPushoverMessage(ctx context.Context, userID string, msg *PushoverMessage) error {
	db := s.getDB()

	// Log notification attempt
	var logID string
	err := db.QueryRowContext(ctx, `
		INSERT INTO notification_logs (user_id, notification_type, channel, title, message, priority, status)
		VALUES ($1, 'push', 'pushover', $2, $3, $4, 'pending')
		RETURNING id
	`, userID, msg.Title, msg.Message, msg.Priority).Scan(&logID)
	if err != nil {
		logger.Warning("Failed to log notification: %v", err)
	}

	// Build form data
	data := url.Values{}
	data.Set("token", msg.APIToken)
	data.Set("user", msg.UserKey)
	data.Set("title", msg.Title)
	data.Set("message", msg.Message)
	data.Set("priority", fmt.Sprintf("%d", msg.Priority))
	if msg.Sound != "" {
		data.Set("sound", msg.Sound)
	}
	if msg.Device != "" {
		data.Set("device", msg.Device)
	}
	if msg.URL != "" {
		data.Set("url", msg.URL)
	}
	if msg.URLTitle != "" {
		data.Set("url_title", msg.URLTitle)
	}
	if msg.Timestamp > 0 {
		data.Set("timestamp", fmt.Sprintf("%d", msg.Timestamp))
	}
	if msg.HTML > 0 {
		data.Set("html", "1")
	}

	// Send request
	req, err := http.NewRequestWithContext(ctx, "POST", s.apiURL, bytes.NewBufferString(data.Encode()))
	if err != nil {
		s.updateNotificationLog(db, logID, "failed", "", err.Error())
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		s.updateNotificationLog(db, logID, "failed", "", err.Error())
		return fmt.Errorf("failed to send notification: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		s.updateNotificationLog(db, logID, "failed", "", err.Error())
		return fmt.Errorf("failed to read response: %w", err)
	}

	var pushoverResp PushoverResponse
	if err := json.Unmarshal(body, &pushoverResp); err != nil {
		s.updateNotificationLog(db, logID, "failed", "", err.Error())
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if pushoverResp.Status != 1 {
		errMsg := "unknown error"
		if len(pushoverResp.Errors) > 0 {
			errMsg = pushoverResp.Errors[0]
		}
		s.updateNotificationLog(db, logID, "failed", pushoverResp.Request, errMsg)
		return fmt.Errorf("pushover API error: %s", errMsg)
	}

	s.updateNotificationLog(db, logID, "sent", pushoverResp.Request, "")
	logger.Info("Pushover notification sent to user %s: %s", userID, msg.Title)
	return nil
}

// updateNotificationLog updates the notification log entry
func (s *PushoverService) updateNotificationLog(db *sql.DB, logID, status, externalID, errorMsg string) {
	if logID == "" {
		return
	}
	_, err := db.ExecContext(context.Background(), `
		UPDATE notification_logs
		SET status = $1, external_id = $2, error_message = $3, sent_at = NOW()
		WHERE id = $4
	`, status, nullIfEmptyStr(externalID), nullIfEmptyStr(errorMsg), logID)
	if err != nil {
		logger.Warning("Failed to update notification log: %v", err)
	}
}

// getDecryptedUserKey retrieves and decrypts the user's Pushover user key
func (s *PushoverService) getDecryptedUserKey(ctx context.Context, userID string) (string, error) {
	db := s.getDB()
	var encryptedKey sql.NullString

	err := db.QueryRowContext(ctx, `
		SELECT pushover_user_key_encrypted FROM user_settings WHERE user_id = $1
	`, userID).Scan(&encryptedKey)

	if err != nil || !encryptedKey.Valid || encryptedKey.String == "" {
		return "", fmt.Errorf("user key not found")
	}

	return s.agentKeyManager.decryptKey(encryptedKey.String)
}

// getDecryptedAPIToken retrieves and decrypts the user's Pushover API token
func (s *PushoverService) getDecryptedAPIToken(ctx context.Context, userID string) (string, error) {
	db := s.getDB()
	var encryptedToken sql.NullString

	err := db.QueryRowContext(ctx, `
		SELECT pushover_api_token_encrypted FROM user_settings WHERE user_id = $1
	`, userID).Scan(&encryptedToken)

	if err != nil || !encryptedToken.Valid || encryptedToken.String == "" {
		return "", fmt.Errorf("API token not found")
	}

	return s.agentKeyManager.decryptKey(encryptedToken.String)
}

// getSystemAPIToken returns the system default Pushover API token
func (s *PushoverService) getSystemAPIToken() string {
	// Could be loaded from environment or config
	// For now, return empty - users must provide their own token
	return ""
}

// GetDecryptedKeys returns the decrypted user key and API token for display
// This should only be called when user explicitly requests to view their keys
func (s *PushoverService) GetDecryptedKeys(ctx context.Context, userID string) (userKey string, apiToken string, err error) {
	db := s.getDB()

	var userKeyEnc, apiTokenEnc sql.NullString

	err = db.QueryRowContext(ctx, `
		SELECT pushover_user_key_encrypted, pushover_api_token_encrypted
		FROM user_settings
		WHERE user_id = $1
	`, userID).Scan(&userKeyEnc, &apiTokenEnc)

	if err != nil {
		return "", "", fmt.Errorf("failed to get encrypted keys: %w", err)
	}

	// Decrypt user key if present
	if userKeyEnc.Valid && userKeyEnc.String != "" {
		decrypted, err := s.agentKeyManager.decryptKey(userKeyEnc.String)
		if err != nil {
			logger.Warning("Failed to decrypt user key: %v", err)
		} else {
			userKey = decrypted
		}
	}

	// Decrypt API token if present
	if apiTokenEnc.Valid && apiTokenEnc.String != "" {
		decrypted, err := s.agentKeyManager.decryptKey(apiTokenEnc.String)
		if err != nil {
			logger.Warning("Failed to decrypt API token: %v", err)
		} else {
			apiToken = decrypted
		}
	}

	return userKey, apiToken, nil
}

// nullIfEmptyStr returns nil if string is empty, otherwise returns pointer to string
func nullIfEmptyStr(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

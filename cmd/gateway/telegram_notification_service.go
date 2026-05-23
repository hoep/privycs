package main

import (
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

// TelegramService sends notifications via Telegram Bot API
type TelegramService struct {
	getDB           func() *sql.DB
	agentKeyManager *AgentKeyManager
	httpClient      *http.Client
}

// NewTelegramService creates a new Telegram notification service
func NewTelegramService(getDB func() *sql.DB, agentKeyManager *AgentKeyManager) *TelegramService {
	return &TelegramService{
		getDB:           getDB,
		agentKeyManager: agentKeyManager,
		httpClient:      &http.Client{Timeout: 10 * time.Second},
	}
}

// TelegramConfig holds per-user Telegram configuration
type TelegramConfig struct {
	Enabled       bool
	ChatID        string
	BotToken      string // decrypted at runtime
	Notifications map[string]interface{}
}

// SendNotification sends a message to a user's Telegram chat
func (s *TelegramService) SendNotification(ctx context.Context, userID string, title, message, severity string) error {
	config, err := s.getUserConfig(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get Telegram config: %w", err)
	}

	if !config.Enabled || config.BotToken == "" || config.ChatID == "" {
		return fmt.Errorf("Telegram not configured for user %s", userID)
	}

	// Format message with severity indicator
	severityIcon := map[string]string{
		"critical": "CRITICAL", "error": "ERROR", "warning": "WARNING",
		"info": "INFO", "debug": "DEBUG",
	}
	icon := severityIcon[severity]
	if icon == "" {
		icon = "INFO"
	}

	text := fmt.Sprintf("<b>[%s] %s</b>\n\n%s", icon, title, message)

	// Send via Telegram Bot API
	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", config.BotToken)
	resp, err := s.httpClient.PostForm(apiURL, url.Values{
		"chat_id":    {config.ChatID},
		"text":       {text},
		"parse_mode": {"HTML"},
	})
	if err != nil {
		return fmt.Errorf("Telegram API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Telegram API returned %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// ValidateBotToken checks if a bot token is valid by calling getMe
func (s *TelegramService) ValidateBotToken(token string) (string, error) {
	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/getMe", token)
	resp, err := s.httpClient.Get(apiURL)
	if err != nil {
		return "", fmt.Errorf("failed to contact Telegram API: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		OK     bool `json:"ok"`
		Result struct {
			Username string `json:"username"`
		} `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}
	if !result.OK {
		return "", fmt.Errorf("invalid bot token")
	}
	return result.Result.Username, nil
}

// getUserConfig reads Telegram config for a user
func (s *TelegramService) getUserConfig(ctx context.Context, userID string) (*TelegramConfig, error) {
	db := s.getDB()
	var enabled bool
	var chatID, botTokenEnc sql.NullString
	var notifJSON []byte

	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(telegram_enabled, false), telegram_chat_id, telegram_bot_token_encrypted, telegram_notifications
		FROM user_settings WHERE user_id = $1`, userID).Scan(&enabled, &chatID, &botTokenEnc, &notifJSON)
	if err != nil {
		return nil, err
	}

	config := &TelegramConfig{
		Enabled: enabled,
	}
	if chatID.Valid {
		config.ChatID = chatID.String
	}
	if botTokenEnc.Valid && botTokenEnc.String != "" && s.agentKeyManager != nil {
		decrypted, err := s.agentKeyManager.decryptKey(botTokenEnc.String)
		if err != nil {
			logger.Info("[Telegram] Failed to decrypt bot token for user %s: %v", userID, err)
		} else {
			config.BotToken = decrypted
		}
	}
	if notifJSON != nil {
		_ = json.Unmarshal(notifJSON, &config.Notifications)
	}
	return config, nil
}

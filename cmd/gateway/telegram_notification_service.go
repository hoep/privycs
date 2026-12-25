package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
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
func (s *TelegramService) SendNotification(ctx context.Context, userID string, event NotificationEvent) error {
	config, err := s.getUserConfig(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get Telegram config: %w", err)
	}

	if !config.Enabled || config.BotToken == "" || config.ChatID == "" {
		return fmt.Errorf("Telegram not configured for user %s", userID)
	}

	// Clean, branded HTML message (Telegram parse_mode=HTML): bold title, a muted
	// "Privycs · SEVERITY" subline, the body, and a dashboard link when configured.
	// All dynamic text is HTML-escaped so it cannot break the HTML parse mode.
	event = event.translated()
	text := fmt.Sprintf("<b>%s</b>\n<i>%s · %s</i>\n\n%s",
		html.EscapeString(event.Title), html.EscapeString(event.reader.severity(event.Severity)), html.EscapeString(event.reader.time(time.Now())), html.EscapeString(event.Message))
	if base := getDashboardBaseURL(); base != "" {
		text += fmt.Sprintf("\n\n<a href=\"%s\">%s</a>", html.EscapeString(base), html.EscapeString(event.reader.t("Open dashboard")))
	}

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
	var enabled bool
	var chatID, botTokenEnc sql.NullString
	var notifJSON []byte

	err := repository.NewUserSettingsSQL(s.getDB()).
		GetTelegramConfigRow(ctx, userID).Scan(&enabled, &chatID, &botTokenEnc, &notifJSON)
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

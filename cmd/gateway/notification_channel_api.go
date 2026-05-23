package main

import (
	"database/sql"
	"encoding/json"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
)

// HandleGetTelegramConfig returns the user's Telegram notification config
func (g *Gateway) HandleGetTelegramConfig(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	db := g.connectionPool.GetDB()
	var enabled bool
	var chatID sql.NullString
	var notifJSON []byte

	err := db.QueryRowContext(r.Context(), `
		SELECT COALESCE(telegram_enabled, false), telegram_chat_id, telegram_notifications
		FROM user_settings WHERE user_id = $1`, claims.UserID).Scan(&enabled, &chatID, &notifJSON)
	if err != nil && err != sql.ErrNoRows {
		respondWithError(w, http.StatusInternalServerError, "Failed to load config", nil)
		return
	}

	config := map[string]interface{}{"enabled": enabled, "chat_id": ""}
	if chatID.Valid {
		config["chat_id"] = chatID.String
	}
	if notifJSON != nil {
		var notifs interface{}
		_ = json.Unmarshal(notifJSON, &notifs)
		config["notifications"] = notifs
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "config": config})
}

// HandleSaveTelegramConfig saves the user's Telegram config
func (g *Gateway) HandleSaveTelegramConfig(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	var req struct {
		Enabled       bool                   `json:"enabled"`
		ChatID        string                 `json:"chat_id"`
		BotToken      string                 `json:"bot_token"`
		Notifications map[string]interface{} `json:"notifications"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request", nil)
		return
	}

	db := g.connectionPool.GetDB()
	notifJSON, _ := json.Marshal(req.Notifications)

	// Encrypt bot token if provided
	var tokenEnc interface{} = nil
	if req.BotToken != "" && g.agentKeyManager != nil {
		encrypted, err := g.agentKeyManager.EncryptKey(req.BotToken)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to encrypt token", nil)
			return
		}
		tokenEnc = encrypted
	}

	// Upsert
	if tokenEnc != nil {
		_, err := db.ExecContext(r.Context(), `
			INSERT INTO user_settings (user_id, telegram_enabled, telegram_chat_id, telegram_bot_token_encrypted, telegram_notifications)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (user_id) DO UPDATE SET
				telegram_enabled = $2, telegram_chat_id = $3, telegram_bot_token_encrypted = $4, telegram_notifications = $5`,
			claims.UserID, req.Enabled, req.ChatID, tokenEnc, notifJSON)
		if err != nil {
			logger.Info("[Telegram] Save failed: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to save config", nil)
			return
		}
	} else {
		_, err := db.ExecContext(r.Context(), `
			INSERT INTO user_settings (user_id, telegram_enabled, telegram_chat_id, telegram_notifications)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (user_id) DO UPDATE SET
				telegram_enabled = $2, telegram_chat_id = $3, telegram_notifications = $4`,
			claims.UserID, req.Enabled, req.ChatID, notifJSON)
		if err != nil {
			logger.Info("[Telegram] Save failed: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to save config", nil)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
}

// HandleTestTelegram sends a test message
func (g *Gateway) HandleTestTelegram(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	if g.notificationDispatcher.telegramService == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Telegram service not available", nil)
		return
	}

	ctx := r.Context()
	err := g.notificationDispatcher.telegramService.SendNotification(ctx, claims.UserID,
		"Privycs Test Notification", "This is a test message from Privycs. If you see this, Telegram notifications are working.", "info")
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "message": "Test message sent"})
}

// HandleValidateTelegramBot validates a bot token
func (g *Gateway) HandleValidateTelegramBot(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BotToken string `json:"bot_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.BotToken == "" {
		respondWithError(w, http.StatusBadRequest, "bot_token required", nil)
		return
	}

	if g.notificationDispatcher.telegramService == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Telegram service not available", nil)
		return
	}

	username, err := g.notificationDispatcher.telegramService.ValidateBotToken(req.BotToken)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "bot_username": username})
}

// HandleGetWebhookConfig returns the user's webhook config
func (g *Gateway) HandleGetWebhookConfig(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	db := g.connectionPool.GetDB()
	var enabled bool
	var webhookURL, secret sql.NullString
	var notifJSON []byte

	err := db.QueryRowContext(r.Context(), `
		SELECT COALESCE(webhook_enabled, false), webhook_url, webhook_secret, webhook_notifications
		FROM user_settings WHERE user_id = $1`, claims.UserID).Scan(&enabled, &webhookURL, &secret, &notifJSON)
	if err != nil && err != sql.ErrNoRows {
		respondWithError(w, http.StatusInternalServerError, "Failed to load config", nil)
		return
	}

	config := map[string]interface{}{"enabled": enabled, "url": "", "has_secret": false}
	if webhookURL.Valid {
		config["url"] = webhookURL.String
	}
	if secret.Valid && secret.String != "" {
		config["has_secret"] = true
	}
	if notifJSON != nil {
		var notifs interface{}
		_ = json.Unmarshal(notifJSON, &notifs)
		config["notifications"] = notifs
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "config": config})
}

// HandleSaveWebhookConfig saves the user's webhook config
func (g *Gateway) HandleSaveWebhookConfig(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	var req struct {
		Enabled       bool                   `json:"enabled"`
		URL           string                 `json:"url"`
		Secret        string                 `json:"secret"`
		Notifications map[string]interface{} `json:"notifications"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request", nil)
		return
	}

	db := g.connectionPool.GetDB()
	notifJSON, _ := json.Marshal(req.Notifications)

	_, err := db.ExecContext(r.Context(), `
		INSERT INTO user_settings (user_id, webhook_enabled, webhook_url, webhook_secret, webhook_notifications)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id) DO UPDATE SET
			webhook_enabled = $2, webhook_url = $3, webhook_secret = COALESCE(NULLIF($4, ''), user_settings.webhook_secret), webhook_notifications = $5`,
		claims.UserID, req.Enabled, req.URL, req.Secret, notifJSON)
	if err != nil {
		logger.Info("[Webhook] Save failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to save config", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
}

// HandleTestWebhook sends a test webhook
func (g *Gateway) HandleTestWebhook(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	if g.notificationDispatcher.webhookService == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Webhook service not available", nil)
		return
	}

	ctx := r.Context()
	err := g.notificationDispatcher.webhookService.SendNotification(ctx, claims.UserID,
		"test", "Privycs Test", "This is a test webhook from Privycs.", "info", "system_event", nil)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "message": "Test webhook sent"})
}

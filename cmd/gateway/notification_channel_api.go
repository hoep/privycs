package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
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

	err := repository.NewNotificationChannelSQL(db).
		GetTelegramConfigRow(r.Context(), claims.UserID).Scan(&enabled, &chatID, &notifJSON)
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
	notifRepo := repository.NewNotificationChannelSQL(db)
	if tokenEnc != nil {
		err := notifRepo.UpsertTelegramConfigWithToken(r.Context(),
			claims.UserID, req.Enabled, req.ChatID, tokenEnc, notifJSON)
		if err != nil {
			logger.Info("[Telegram] Save failed: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to save config", nil)
			return
		}
	} else {
		err := notifRepo.UpsertTelegramConfigNoToken(r.Context(),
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
	event := NotificationEvent{Title: "Privycs Test Notification", Severity: SeverityInfo,
		reader:  loadNotificationReader(ctx, g.notificationDispatcher.getDB(), claims.UserID),
		Message: "This is a test message from Privycs. If you see this, Telegram notifications are working."}
	err := g.notificationDispatcher.deliver(channelTelegram, claims.UserID, event, func() error {
		return g.notificationDispatcher.telegramService.SendNotification(ctx, claims.UserID, event)
	})
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": deliveryErrorText(err)})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "message": "Test message sent"})
}

// HandleTestNotification dispatches a sample notification through the real
// render pipeline to a single user's enabled channels (email + pushover).
// Targets the email in the request body (admin use), or the requesting user
// when omitted. Never broadcasts to other users.
func (g *Gateway) HandleTestNotification(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}
	var req struct {
		Email string `json:"email"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	targetUserID := claims.UserID
	if req.Email != "" {
		db := g.notificationDispatcher.getDB()
		if db == nil {
			respondWithError(w, http.StatusServiceUnavailable, "Database unavailable", nil)
			return
		}
		if err := db.QueryRowContext(r.Context(), "SELECT id FROM users WHERE email = $1", req.Email).Scan(&targetUserID); err != nil {
			respondWithError(w, http.StatusNotFound, "User not found", nil)
			return
		}
	}

	results, err := g.notificationDispatcher.SendTestNotificationToUser(targetUserID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": deliveryErrorText(err)})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(testNotificationAnswer(results))
}

// testNotificationAnswer reports which channels accepted the test. It succeeded
// only when every enabled channel did.
func testNotificationAnswer(results []channelTestResult) map[string]interface{} {
	var failures []string
	for _, r := range results {
		if r.Error != "" {
			failures = append(failures, r.Channel+": "+r.Error)
		}
	}
	answer := map[string]interface{}{
		"success": len(failures) == 0, "channels_sent": len(results) - len(failures), "channels": results,
	}
	if len(failures) > 0 {
		answer["error"] = strings.Join(failures, "; ")
	}
	return answer
}

// HandleSelfTestNotification sends a sample notification to the requesting
// user's own enabled channels (email + pushover + telegram + webhook) through
// the real render pipeline. Powers the self-service "test my notifications" button.
func (g *Gateway) HandleSelfTestNotification(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}
	results, err := g.notificationDispatcher.SendTestNotificationToUser(claims.UserID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": deliveryErrorText(err)})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(testNotificationAnswer(results))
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
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": deliveryErrorText(err)})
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

	err := repository.NewNotificationChannelSQL(db).
		GetWebhookConfigRow(r.Context(), claims.UserID).Scan(&enabled, &webhookURL, &secret, &notifJSON)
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

	err := repository.NewNotificationChannelSQL(db).UpsertWebhookConfig(r.Context(),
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
	event := NotificationEvent{Title: "Privycs Test", Message: "This is a test webhook from Privycs."}
	err := g.notificationDispatcher.deliver(channelWebhook, claims.UserID, event, func() error {
		return g.notificationDispatcher.webhookService.SendNotification(ctx, claims.UserID,
			"test", event.Title, event.Message, "info", "system_event", nil)
	})
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": deliveryErrorText(err)})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "message": "Test webhook sent"})
}

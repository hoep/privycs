package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// PushoverAPI handles Pushover notification API endpoints
type PushoverAPI struct {
	gateway         *Gateway
	pushoverService *PushoverService
}

// NewPushoverAPI creates a new Pushover API handler
func NewPushoverAPI(gateway *Gateway) *PushoverAPI {
	return &PushoverAPI{
		gateway: gateway,
		pushoverService: NewPushoverService(
			func() *sql.DB { return gateway.dbManager.GetDB() },
			gateway.agentKeyManager,
		),
	}
}

// RegisterPushoverRoutes registers Pushover API routes
func (api *PushoverAPI) RegisterPushoverRoutes(router *mux.Router) {
	authMiddleware := NewAuthMiddleware(api.gateway)

	// Get Pushover configuration
	router.HandleFunc("/api/v1/user/notifications/pushover",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(api.GetPushoverConfig))))).Methods("GET", "OPTIONS")

	// Save Pushover configuration
	router.HandleFunc("/api/v1/user/notifications/pushover",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(api.SavePushoverConfig))))).Methods("PUT", "OPTIONS")

	// Validate Pushover credentials
	router.HandleFunc("/api/v1/user/notifications/pushover/validate",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(api.ValidatePushoverCredentials))))).Methods("POST", "OPTIONS")

	// Send test notification
	router.HandleFunc("/api/v1/user/notifications/pushover/test",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(api.SendTestNotification))))).Methods("POST", "OPTIONS")

	// Get available sounds
	router.HandleFunc("/api/v1/user/notifications/pushover/sounds",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(api.GetPushoverSounds))))).Methods("GET", "OPTIONS")

	// Get decrypted keys (for eye toggle display)
	router.HandleFunc("/api/v1/user/notifications/pushover/keys",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(api.GetDecryptedKeys))))).Methods("GET", "OPTIONS")

	// Get notification history
	router.HandleFunc("/api/v1/user/notifications/history",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(api.GetNotificationHistory))))).Methods("GET", "OPTIONS")

	// Save email notification settings
	router.HandleFunc("/api/v1/user/notifications/email",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(api.SaveEmailNotificationSettings))))).Methods("PUT", "OPTIONS")

	log.Printf("[INFO] Registered Pushover notification API routes")
}

// GetPushoverConfig retrieves user's Pushover configuration
func (api *PushoverAPI) GetPushoverConfig(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value("user_claims").(*JWTClaims)
	if !ok || claims == nil {
		respondWithError(w, http.StatusUnauthorized, `{"success":false,"error":"Unauthorized"}`, nil)
		return
	}
	userID := claims.UserID

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	config, err := api.pushoverService.GetPushoverConfig(ctx, userID)
	if err != nil {
		log.Printf("[ERROR] Failed to get pushover config for user %s: %v", userID, err)
		respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"Failed to retrieve configuration"}`, nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"config":  config,
	})
}

// SavePushoverConfig saves user's Pushover configuration
func (api *PushoverAPI) SavePushoverConfig(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value("user_claims").(*JWTClaims)
	if !ok || claims == nil {
		respondWithError(w, http.StatusUnauthorized, `{"success":false,"error":"Unauthorized"}`, nil)
		return
	}
	userID := claims.UserID

	var config PushoverConfig
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		respondWithError(w, http.StatusBadRequest, `{"success":false,"error":"Invalid request body"}`, nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if err := api.pushoverService.SavePushoverConfig(ctx, userID, &config); err != nil {
		log.Printf("[ERROR] Failed to save pushover config for user %s: %v", userID, err)
		respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"Failed to save configuration"}`, nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Pushover configuration saved successfully",
	})
}

// ValidatePushoverCredentials validates Pushover credentials
func (api *PushoverAPI) ValidatePushoverCredentials(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value("user_claims").(*JWTClaims)
	if !ok || claims == nil {
		respondWithError(w, http.StatusUnauthorized, `{"success":false,"error":"Unauthorized"}`, nil)
		return
	}
	userID := claims.UserID

	var req struct {
		UserKey  string `json:"user_key"`
		APIToken string `json:"api_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, `{"success":false,"error":"Invalid request body"}`, nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	resp, err := api.pushoverService.ValidateCredentials(ctx, userID, req.UserKey, req.APIToken)
	if err != nil {
		log.Printf("[ERROR] Failed to validate pushover credentials for user %s: %v", userID, err)
		respondWithError(w, http.StatusBadRequest, fmt.Sprintf(`{"success":false,"error":"%s"}`, err.Error()), nil)
		return
	}

	valid := resp.Status == 1
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"valid":    valid,
		"devices":  resp.Devices,
		"errors":   resp.Errors,
		"verified": valid,
	})
}

// SendTestNotification sends a test notification
func (api *PushoverAPI) SendTestNotification(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value("user_claims").(*JWTClaims)
	if !ok || claims == nil {
		respondWithError(w, http.StatusUnauthorized, `{"success":false,"error":"Unauthorized"}`, nil)
		return
	}
	userID := claims.UserID

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	msg := &PushoverMessage{
		Title:   "Privycs Test Notification",
		Message: "This is a test notification from your Privycs dashboard. If you received this, your Pushover integration is working correctly!",
		HTML:    0,
	}

	err := api.pushoverService.SendNotification(ctx, userID, msg)
	if err != nil {
		log.Printf("[ERROR] Failed to send test notification for user %s: %v", userID, err)
		respondWithError(w, http.StatusBadRequest, fmt.Sprintf(`{"success":false,"error":"%s"}`, err.Error()), nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Test notification sent successfully",
	})
}

// GetDecryptedKeys returns the decrypted user key and API token for display
func (api *PushoverAPI) GetDecryptedKeys(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value("user_claims").(*JWTClaims)
	if !ok || claims == nil {
		respondWithError(w, http.StatusUnauthorized, `{"success":false,"error":"Unauthorized"}`, nil)
		return
	}
	userID := claims.UserID

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	userKey, apiToken, err := api.pushoverService.GetDecryptedKeys(ctx, userID)
	if err != nil {
		log.Printf("[ERROR] Failed to get decrypted keys for user %s: %v", userID, err)
		respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"Failed to retrieve keys"}`, nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":   true,
		"user_key":  userKey,
		"api_token": apiToken,
	})
}

// GetPushoverSounds returns available Pushover notification sounds
func (api *PushoverAPI) GetPushoverSounds(w http.ResponseWriter, r *http.Request) {
	sounds := []map[string]string{
		{"id": "pushover", "name": "Pushover (default)"},
		{"id": "bike", "name": "Bike"},
		{"id": "bugle", "name": "Bugle"},
		{"id": "cashregister", "name": "Cash Register"},
		{"id": "classical", "name": "Classical"},
		{"id": "cosmic", "name": "Cosmic"},
		{"id": "falling", "name": "Falling"},
		{"id": "gamelan", "name": "Gamelan"},
		{"id": "incoming", "name": "Incoming"},
		{"id": "intermission", "name": "Intermission"},
		{"id": "magic", "name": "Magic"},
		{"id": "mechanical", "name": "Mechanical"},
		{"id": "pianobar", "name": "Piano Bar"},
		{"id": "siren", "name": "Siren"},
		{"id": "spacealarm", "name": "Space Alarm"},
		{"id": "tugboat", "name": "Tugboat"},
		{"id": "alien", "name": "Alien Alarm"},
		{"id": "climb", "name": "Climb"},
		{"id": "persistent", "name": "Persistent"},
		{"id": "echo", "name": "Echo"},
		{"id": "updown", "name": "Up Down"},
		{"id": "vibrate", "name": "Vibrate Only"},
		{"id": "none", "name": "None (Silent)"},
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"sounds":  sounds,
	})
}

// GetNotificationHistory returns the user's notification history
func (api *PushoverAPI) GetNotificationHistory(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value("user_claims").(*JWTClaims)
	if !ok || claims == nil {
		respondWithError(w, http.StatusUnauthorized, `{"success":false,"error":"Unauthorized"}`, nil)
		return
	}
	userID := claims.UserID
	db := api.gateway.dbManager.GetDB()

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	rows, err := db.QueryContext(ctx, `
		SELECT id, notification_type, channel, title, message, priority, status, error_message, sent_at, created_at
		FROM notification_logs
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT 50
	`, userID)

	if err != nil {
		log.Printf("[ERROR] Failed to get notification history for user %s: %v", userID, err)
		respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"Failed to retrieve history"}`, nil)
		return
	}
	defer rows.Close()

	var notifications []map[string]interface{}
	for rows.Next() {
		var id, notifType, channel, title, message, status string
		var priority int
		var errorMsg sql.NullString
		var sentAt, createdAt sql.NullTime

		if err := rows.Scan(&id, &notifType, &channel, &title, &message, &priority, &status, &errorMsg, &sentAt, &createdAt); err != nil {
			continue
		}

		notif := map[string]interface{}{
			"id":       id,
			"type":     notifType,
			"channel":  channel,
			"title":    title,
			"message":  message,
			"priority": priority,
			"status":   status,
		}

		if errorMsg.Valid {
			notif["error"] = errorMsg.String
		}
		if sentAt.Valid {
			notif["sent_at"] = sentAt.Time
		}
		if createdAt.Valid {
			notif["created_at"] = createdAt.Time
		}

		notifications = append(notifications, notif)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":       true,
		"notifications": notifications,
	})
}

// SaveEmailNotificationSettings saves user's email notification preferences
func (api *PushoverAPI) SaveEmailNotificationSettings(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value("user_claims").(*JWTClaims)
	if !ok || claims == nil {
		respondWithError(w, http.StatusUnauthorized, `{"success":false,"error":"Unauthorized"}`, nil)
		return
	}
	userID := claims.UserID

	// Parse request body
	var emailSettings map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&emailSettings); err != nil {
		log.Printf("[ERROR] Failed to parse email settings: %v", err)
		respondWithError(w, http.StatusBadRequest, `{"success":false,"error":"Invalid request format"}`, nil)
		return
	}

	// Convert to JSON for storage
	emailSettingsJSON, err := json.Marshal(emailSettings)
	if err != nil {
		log.Printf("[ERROR] Failed to marshal email settings: %v", err)
		respondWithError(w, http.StatusBadRequest, `{"success":false,"error":"Invalid settings format"}`, nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	db := api.gateway.dbManager.GetDB()

	// Ensure user settings exist
	_, err = db.ExecContext(ctx, `
		INSERT INTO user_settings (user_id)
		VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING
	`, userID)
	if err != nil {
		log.Printf("[ERROR] Failed to ensure user settings exist: %v", err)
		respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"Database error"}`, nil)
		return
	}

	// Update email notification settings
	_, err = db.ExecContext(ctx, `
		UPDATE user_settings
		SET email_notifications = $2, updated_at = NOW()
		WHERE user_id = $1
	`, userID, emailSettingsJSON)

	if err != nil {
		log.Printf("[ERROR] Failed to save email settings for user %s: %v", userID, err)
		respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"Failed to save settings"}`, nil)
		return
	}

	log.Printf("[INFO] Email notification settings saved for user %s", userID)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Email notification settings saved",
	})
}

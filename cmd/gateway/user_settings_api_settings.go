package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
)

// safeIntToInt32 safely converts int to int32 with validation
// Used for session timeout values which should fit in int32 range
func safeIntToInt32(val int) (int32, error) {
	if val < math.MinInt32 {
		return 0, fmt.Errorf("value %d is less than MinInt32 (%d)", val, math.MinInt32)
	}
	if val > math.MaxInt32 {
		return 0, fmt.Errorf("value %d exceeds MaxInt32 (%d)", val, math.MaxInt32)
	}
	return int32(val), nil
}

// GetUserSettings retrieves user settings

func (api *UserSettingsAPI) GetUserSettings(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := GetUserClaims(r)
	if !ok {
		log.Printf("ERROR: Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	userID := claims.UserID

	// Query user settings
	query := `
		SELECT
			us.id,
			us.user_id,
			us.theme,
			us.language,
			us.date_format,
			us.time_format,
			us.timezone,
			us.week_start,
			us.session_timeout,
			COALESCE(us.session_timeout_is_custom, false),
			us.two_factor_enabled,
			us.login_notifications,
			us.email_notifications,
			us.desktop_notifications,
			us.sound_enabled,
			us.sidebar_collapsed,
			us.dashboard_layout,
			us.table_density,
			us.items_per_page,
			us.default_vpn_protocol,
			us.auto_connect,
			us.kill_switch,
			us.telemetry_enabled,
			us.analytics_enabled,
			COALESCE(us.color_theme, 'privycs'),
			COALESCE(us.user_color_themes, '{}'::jsonb),
			COALESCE(us.ui_theme_dark, 'dark-default'),
			COALESCE(us.ui_theme_light, 'light-default'),
			COALESCE(us.ui_mode, 'dark'),
			COALESCE(us.ui_custom_colors, '{}'::jsonb),
			COALESCE(us.user_ui_themes, '{}'::jsonb),
			us.created_at,
			us.updated_at
		FROM user_settings us
		WHERE us.user_id = $1
	`

	var settings UserSettings
	var emailNotificationsJSON []byte
	var userColorThemesJSON []byte
	var uiCustomColorsJSON []byte
	var userUIThemesJSON []byte
	var sessionTimeout sql.NullInt32
	var sessionTimeoutIsCustom sql.NullBool

	err := api.getDB().QueryRowContext(r.Context(), query, userID).Scan(
		&settings.ID,
		&settings.UserID,
		&settings.Theme,
		&settings.Language,
		&settings.DateFormat,
		&settings.TimeFormat,
		&settings.Timezone,
		&settings.WeekStart,
		&sessionTimeout,
		&sessionTimeoutIsCustom,
		&settings.TwoFactorEnabled,
		&settings.LoginNotifications,
		&emailNotificationsJSON,
		&settings.DesktopNotifications,
		&settings.SoundEnabled,
		&settings.SidebarCollapsed,
		&settings.DashboardLayout,
		&settings.TableDensity,
		&settings.ItemsPerPage,
		&settings.DefaultVPNProtocol,
		&settings.AutoConnect,
		&settings.KillSwitch,
		&settings.TelemetryEnabled,
		&settings.AnalyticsEnabled,
		&settings.ColorTheme,
		&userColorThemesJSON,
		&settings.UIThemeDark,
		&settings.UIThemeLight,
		&settings.UIMode,
		&uiCustomColorsJSON,
		&userUIThemesJSON,
		&settings.CreatedAt,
		&settings.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		// Create default settings for user
		createQuery := `
			INSERT INTO user_settings (user_id)
			VALUES ($1)
			RETURNING id, created_at, updated_at
		`
		err = api.getDB().QueryRowContext(r.Context(), createQuery, userID).Scan(&settings.ID, &settings.CreatedAt, &settings.UpdatedAt)
		if err != nil {
			log.Printf("ERROR: Failed to create default settings: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to create settings", nil)
			return
		}

		// Set defaults
		settings.UserID = userID
		settings.Theme = "system"
		settings.Language = "en"
		settings.DateFormat = "YYYY-MM-DD"
		settings.TimeFormat = "24h"
		settings.Timezone = "UTC"
		settings.WeekStart = "monday"
		timeout := 5
		settings.SessionTimeout = &timeout
		settings.EmailNotifications = map[string]interface{}{
			"security_alerts": true,
			"server_status":   false,
			"vpn_changes":     false,
			"maintenance":     true,
			"frequency":       "immediate",
		}
		settings.DashboardLayout = "default"
		settings.TableDensity = "normal"
		settings.ItemsPerPage = 20
		settings.DefaultVPNProtocol = "wireguard"
		settings.LoginNotifications = true
		settings.DesktopNotifications = true
		settings.ColorTheme = "privycs"
		settings.UserColorThemes = make(map[string]interface{})
		settings.UIThemeDark = "dark-default"
		settings.UIThemeLight = "light-default"
		settings.UIMode = "dark"
		settings.UICustomColors = make(map[string]interface{})
		settings.UserUIThemes = make(map[string]interface{})
	} else if err != nil {
		log.Printf("ERROR: Failed to query settings: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve settings", nil)
		return
	} else {
		// Parse email notifications JSON
		if len(emailNotificationsJSON) > 0 {
			err = json.Unmarshal(emailNotificationsJSON, &settings.EmailNotifications)
			if err != nil {
				log.Printf("ERROR: Failed to parse email_notifications: %v", err)
				settings.EmailNotifications = make(map[string]interface{})
			}
		}

		// Parse user color themes JSON
		if len(userColorThemesJSON) > 0 {
			err = json.Unmarshal(userColorThemesJSON, &settings.UserColorThemes)
			if err != nil {
				log.Printf("ERROR: Failed to parse user_color_themes: %v", err)
				settings.UserColorThemes = make(map[string]interface{})
			}
		}

		// Parse UI custom colors JSON
		if len(uiCustomColorsJSON) > 0 {
			err = json.Unmarshal(uiCustomColorsJSON, &settings.UICustomColors)
			if err != nil {
				log.Printf("ERROR: Failed to parse ui_custom_colors: %v", err)
				settings.UICustomColors = make(map[string]interface{})
			}
		}

		// Parse user UI themes JSON
		if len(userUIThemesJSON) > 0 {
			err = json.Unmarshal(userUIThemesJSON, &settings.UserUIThemes)
			if err != nil {
				log.Printf("ERROR: Failed to parse user_ui_themes: %v", err)
				settings.UserUIThemes = make(map[string]interface{})
			}
		}

		// Handle nullable session_timeout
		if sessionTimeout.Valid {
			timeout := int(sessionTimeout.Int32)
			settings.SessionTimeout = &timeout
		} else {
			settings.SessionTimeout = nil // never timeout
		}

		// Handle session_timeout_is_custom flag
		if sessionTimeoutIsCustom.Valid {
			isCustom := sessionTimeoutIsCustom.Bool
			settings.SessionTimeoutIsCustom = &isCustom
		}
	}

	// Log successful retrieval
	log.Printf("Retrieved settings for user %s", userID)

	// Return settings
	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, map[string]interface{}{
		"success":  true,
		"settings": settings,
	})
}

// UpdateUserSettings updates all user settings (PUT)
func (api *UserSettingsAPI) UpdateUserSettings(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := GetUserClaims(r)
	if !ok {
		log.Printf("ERROR: Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	userID := claims.UserID

	// Parse request body
	var settings UserSettings
	err := json.NewDecoder(r.Body).Decode(&settings)
	if err != nil {
		log.Printf("ERROR: Failed to parse request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request format", nil)
		return
	}

	// Ensure settings exist for user
	insertQuery := `
		INSERT INTO user_settings (user_id)
		VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING
	`
	_, err = api.getDB().ExecContext(r.Context(), insertQuery, userID)
	if err != nil {
		log.Printf("ERROR: Failed to ensure settings exist: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}

	// Convert email notifications to JSON
	emailNotificationsJSON, err := json.Marshal(settings.EmailNotifications)
	if err != nil {
		log.Printf("ERROR: Failed to marshal email_notifications: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid email notifications format", nil)
		return
	}

	// Update settings
	updateQuery := `
		UPDATE user_settings SET
			theme = $2,
			language = $3,
			date_format = $4,
			time_format = $5,
			timezone = $6,
			week_start = $7,
			session_timeout = $8,
			two_factor_enabled = $9,
			login_notifications = $10,
			email_notifications = $11,
			desktop_notifications = $12,
			sound_enabled = $13,
			sidebar_collapsed = $14,
			dashboard_layout = $15,
			table_density = $16,
			items_per_page = $17,
			default_vpn_protocol = $18,
			auto_connect = $19,
			kill_switch = $20,
			telemetry_enabled = $21,
			analytics_enabled = $22,
			updated_at = NOW()
		WHERE user_id = $1
	`

	// Handle nullable session_timeout with safe conversion
	var sessionTimeout sql.NullInt32
	if settings.SessionTimeout != nil {
		timeoutInt32, err := safeIntToInt32(*settings.SessionTimeout)
		if err != nil {
			log.Printf("ERROR: Invalid session timeout value: %v", err)
			respondWithError(w, http.StatusBadRequest, "Invalid session timeout value", nil)
			return
		}
		sessionTimeout = sql.NullInt32{Int32: timeoutInt32, Valid: true}
	} else {
		sessionTimeout = sql.NullInt32{Valid: false}
	}

	_, err = api.getDB().ExecContext(r.Context(), updateQuery,
		userID,
		settings.Theme,
		settings.Language,
		settings.DateFormat,
		settings.TimeFormat,
		settings.Timezone,
		settings.WeekStart,
		sessionTimeout,
		settings.TwoFactorEnabled,
		settings.LoginNotifications,
		emailNotificationsJSON,
		settings.DesktopNotifications,
		settings.SoundEnabled,
		settings.SidebarCollapsed,
		settings.DashboardLayout,
		settings.TableDensity,
		settings.ItemsPerPage,
		settings.DefaultVPNProtocol,
		settings.AutoConnect,
		settings.KillSwitch,
		settings.TelemetryEnabled,
		settings.AnalyticsEnabled,
	)

	if err != nil {
		log.Printf("ERROR: Failed to update settings: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update settings", nil)
		return
	}

	// Also update the session_timeout in the users table for JWT token generation
	if settings.SessionTimeout != nil {
		_, err = api.getDB().ExecContext(r.Context(), `UPDATE users SET session_timeout = $1 WHERE id = $2`, *settings.SessionTimeout, userID)
		if err != nil {
			log.Printf("Warning: Failed to sync session_timeout to users table: %v", err)
		}
	} else {
		// NULL means never timeout - set a very large value (10080 minutes = 7 days)
		_, err = api.getDB().ExecContext(r.Context(), `UPDATE users SET session_timeout = 10080 WHERE id = $1`, userID)
		if err != nil {
			log.Printf("Warning: Failed to sync session_timeout to users table: %v", err)
		}
	}

	// Log successful update
	log.Printf("Updated settings for user %s", userID)

	// Return success
	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Settings updated successfully",
	})
}

// PatchUserSettings partially updates user settings (PATCH)
func (api *UserSettingsAPI) PatchUserSettings(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := GetUserClaims(r)
	if !ok {
		log.Printf("ERROR: Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	userID := claims.UserID

	// Parse request body as generic map
	var updates map[string]interface{}
	err := json.NewDecoder(r.Body).Decode(&updates)
	if err != nil {
		log.Printf("ERROR: Failed to parse request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request format", nil)
		return
	}

	// Ensure settings exist for user
	insertQuery := `
		INSERT INTO user_settings (user_id)
		VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING
	`
	_, err = api.getDB().ExecContext(r.Context(), insertQuery, userID)
	if err != nil {
		log.Printf("ERROR: Failed to ensure settings exist: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}

	// Convert updates to JSON for database function
	updatesJSON, err := json.Marshal(updates)
	if err != nil {
		log.Printf("ERROR: Failed to marshal updates: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid updates format", nil)
		return
	}

	// Call database function to update settings
	var success bool
	err = api.getDB().QueryRowContext(r.Context(), "SELECT update_user_settings($1, $2)", userID, updatesJSON).Scan(&success)
	if err != nil {
		log.Printf("ERROR: Failed to update settings: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update settings", nil)
		return
	}

	// Log successful update
	log.Printf("Patched settings for user %s: %v", userID, updates)

	// Return success
	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Settings updated successfully",
		"updated": updates,
	})
}

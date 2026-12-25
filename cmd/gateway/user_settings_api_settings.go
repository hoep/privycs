package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/lib/pq"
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
		logger.Error("Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	userID := claims.UserID

	// Query user settings
	var settings UserSettings
	var emailNotificationsJSON []byte
	var userColorThemesJSON []byte
	var uiCustomColorsJSON []byte
	var userUIThemesJSON []byte
	var sessionTimeout sql.NullInt32
	var sessionTimeoutIsCustom sql.NullBool

	err := repository.NewUserSettingsSQL(api.getDB()).GetUserSettingsRow(r.Context(), userID).Scan(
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

	switch {
	case err == sql.ErrNoRows:
		// Create default settings for user
		err = repository.NewUserSettingsSQL(api.getDB()).InsertDefaultUserSettingsRow(r.Context(), userID).Scan(&settings.ID, &settings.CreatedAt, &settings.UpdatedAt)
		if err != nil {
			logger.Error("Failed to create default settings: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to create settings", nil)
			return
		}

		// Set defaults
		settings.UserID = userID
		settings.Theme = "system"
		settings.Language = "en"
		settings.DateFormat = "auto"
		settings.TimeFormat = "auto"
		settings.Timezone = "Europe/Vienna"
		settings.WeekStart = "monday"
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
	case err != nil:
		logger.Error("Failed to query settings: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve settings", nil)
		return
	default:
		// Parse email notifications JSON
		if len(emailNotificationsJSON) > 0 {
			err = json.Unmarshal(emailNotificationsJSON, &settings.EmailNotifications)
			if err != nil {
				logger.Error("Failed to parse email_notifications: %v", err)
				settings.EmailNotifications = make(map[string]interface{})
			}
		}

		// Parse user color themes JSON
		if len(userColorThemesJSON) > 0 {
			err = json.Unmarshal(userColorThemesJSON, &settings.UserColorThemes)
			if err != nil {
				logger.Error("Failed to parse user_color_themes: %v", err)
				settings.UserColorThemes = make(map[string]interface{})
			}
		}

		// Parse UI custom colors JSON
		if len(uiCustomColorsJSON) > 0 {
			err = json.Unmarshal(uiCustomColorsJSON, &settings.UICustomColors)
			if err != nil {
				logger.Error("Failed to parse ui_custom_colors: %v", err)
				settings.UICustomColors = make(map[string]interface{})
			}
		}

		// Parse user UI themes JSON
		if len(userUIThemesJSON) > 0 {
			err = json.Unmarshal(userUIThemesJSON, &settings.UserUIThemes)
			if err != nil {
				logger.Error("Failed to parse user_ui_themes: %v", err)
				settings.UserUIThemes = make(map[string]interface{})
			}
		}

		// Handle session_timeout_is_custom flag
		if sessionTimeoutIsCustom.Valid {
			isCustom := sessionTimeoutIsCustom.Bool
			settings.SessionTimeoutIsCustom = &isCustom
		}
	}

	// The timeout that applies: the user's choice (nil: never) or the default
	// of the role.
	timeout := int(getSessionTimeoutForRole(claims.Role))
	if sessionTimeout.Valid && sessionTimeoutIsCustom.Bool {
		timeout = int(sessionTimeout.Int32)
	}
	if timeout != sessionTimeoutNever {
		settings.SessionTimeout = &timeout
	}

	// Log successful retrieval
	logger.Info("Retrieved settings for user %s", userID)

	// Return settings
	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, map[string]interface{}{
		"success":  true,
		"settings": settings,
	})
}

// respondSettingsError tells a value that the database does not accept from a
// failure. The constraints are named user_settings_<setting>_check.
func respondSettingsError(w http.ResponseWriter, err error) {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && (pqErr.Code.Class() == "22" || pqErr.Code.Class() == "23") {
		logger.Warning("Refused user settings: %v", err)
		setting := strings.TrimSuffix(strings.TrimPrefix(pqErr.Constraint, "user_settings_"), "_check")
		if setting == "" {
			respondWithError(w, http.StatusBadRequest, "A setting has an invalid value", nil)
			return
		}
		respondInvalidSetting(w, setting)
		return
	}
	logger.Error("Failed to update settings: %v", err)
	respondWithError(w, http.StatusInternalServerError, "Failed to update settings", nil)
}

func respondInvalidSetting(w http.ResponseWriter, setting string) {
	respondWithError(w, http.StatusBadRequest, fmt.Sprintf("Invalid value for the setting '%s'", setting), nil)
}

// knownTimezone answers the request if there is no such time zone; times could
// not be written in it.
func knownTimezone(w http.ResponseWriter, zone string) bool {
	if _, err := time.LoadLocation(zone); err != nil || zone == "Local" {
		respondInvalidSetting(w, "timezone")
		return false
	}
	return true
}

// UpdateUserSettings updates all user settings (PUT)
func (api *UserSettingsAPI) UpdateUserSettings(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := GetUserClaims(r)
	if !ok {
		logger.Error("Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	userID := claims.UserID

	// Parse request body
	var settings UserSettings
	err := json.NewDecoder(r.Body).Decode(&settings)
	if err != nil {
		logger.Error("Failed to parse request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request format", nil)
		return
	}

	if !knownTimezone(w, settings.Timezone) {
		return
	}

	// Ensure settings exist for user
	err = repository.NewUserSettingsSQL(api.getDB()).EnsureUserSettings(r.Context(), userID)
	if err != nil {
		logger.Error("Failed to ensure settings exist: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}

	// Validate the email-notifications payload but do NOT persist it here: the
	// email channel config (frequency + per-category JSON) is owned solely by the
	// /notifications/email endpoint. A general settings save must not overwrite it
	// -- doing so previously wiped the email channel, leaving only Pushover working.
	_, err = json.Marshal(settings.EmailNotifications)
	if err != nil {
		logger.Error("Failed to marshal email_notifications: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid email notifications format", nil)
		return
	}

	// Handle nullable session_timeout with safe conversion
	var sessionTimeout sql.NullInt32
	if settings.SessionTimeout != nil {
		timeoutInt32, err := safeIntToInt32(*settings.SessionTimeout)
		if err != nil {
			logger.Error("Invalid session timeout value: %v", err)
			respondWithError(w, http.StatusBadRequest, "Invalid session timeout value", nil)
			return
		}
		sessionTimeout = sql.NullInt32{Int32: timeoutInt32, Valid: true}
	} else {
		sessionTimeout = sql.NullInt32{Int32: sessionTimeoutNever, Valid: true}
	}

	err = repository.NewUserSettingsSQL(api.getDB()).UpdateUserSettings(r.Context(),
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
		nil, // email_notifications: owned by /notifications/email, preserved via COALESCE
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
		respondSettingsError(w, err)
		return
	}

	// Also update the session_timeout in the users table for JWT token generation
	usRepo := repository.NewUserSettingsSQL(api.getDB())
	if settings.SessionTimeout != nil {
		if err = usRepo.SetUserSessionTimeout(r.Context(), userID, *settings.SessionTimeout); err != nil {
			logger.Warning("Failed to sync session_timeout to users table: %v", err)
		}
	} else {
		// NULL means never timeout - set a very large value (10080 minutes = 7 days)
		if err = usRepo.SetUserSessionTimeout(r.Context(), userID, 10080); err != nil {
			logger.Warning("Failed to sync session_timeout to users table: %v", err)
		}
	}

	// Log successful update
	logger.Info("Updated settings for user %s", userID)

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
		logger.Error("Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	userID := claims.UserID

	// Parse request body as generic map
	var updates map[string]interface{}
	err := json.NewDecoder(r.Body).Decode(&updates)
	if err != nil {
		logger.Error("Failed to parse request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request format", nil)
		return
	}

	// null means never. The database function reads null as "not given" and
	// kept the old value, so never is stored as 0.
	if v, given := updates["session_timeout"]; given {
		minutes, ok := v.(float64)
		if v != nil && (!ok || minutes != math.Trunc(minutes) || minutes < 5 || minutes > 43200) {
			respondWithError(w, http.StatusBadRequest, "The session timeout must be at least 5 minutes", nil)
			return
		}
		updates["session_timeout"] = int(minutes)
		// Saving all settings sends the default of the role back unchanged.
		if _, given := updates["session_timeout_is_custom"]; !given {
			updates["session_timeout_is_custom"] = true
		}
	}

	if zone, given := updates["timezone"].(string); given && !knownTimezone(w, zone) {
		return
	}

	// Ensure settings exist for user
	usRepo := repository.NewUserSettingsSQL(api.getDB())
	err = usRepo.EnsureUserSettings(r.Context(), userID)
	if err != nil {
		logger.Error("Failed to ensure settings exist: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database error", nil)
		return
	}

	// Convert updates to JSON for database function
	updatesJSON, err := json.Marshal(updates)
	if err != nil {
		logger.Error("Failed to marshal updates: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid updates format", nil)
		return
	}

	// Call database function to update settings
	_, err = usRepo.CallUpdateUserSettingsFunc(r.Context(), userID, updatesJSON)
	if err != nil {
		respondSettingsError(w, err)
		return
	}

	// Log successful update
	logger.Info("Patched settings for user %s: %v", userID, updates)

	// Return success
	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Settings updated successfully",
		"updated": updates,
	})
}

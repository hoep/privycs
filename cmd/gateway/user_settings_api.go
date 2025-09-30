package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"
)

// UserSettings represents user preferences and settings
type UserSettings struct {
	ID                   string                 `json:"id"`
	UserID               string                 `json:"user_id"`
	Theme                string                 `json:"theme"`
	Language             string                 `json:"language"`
	DateFormat           string                 `json:"date_format"`
	TimeFormat           string                 `json:"time_format"`
	Timezone             string                 `json:"timezone"`
	WeekStart            string                 `json:"week_start"`
	SessionTimeout       *int                   `json:"session_timeout"` // nil means never
	TwoFactorEnabled     bool                   `json:"two_factor_enabled"`
	LoginNotifications   bool                   `json:"login_notifications"`
	EmailNotifications   map[string]interface{} `json:"email_notifications"`
	DesktopNotifications bool                   `json:"desktop_notifications"`
	SoundEnabled         bool                   `json:"sound_enabled"`
	SidebarCollapsed     bool                   `json:"sidebar_collapsed"`
	DashboardLayout      string                 `json:"dashboard_layout"`
	TableDensity         string                 `json:"table_density"`
	ItemsPerPage         int                    `json:"items_per_page"`
	DefaultVPNProtocol   string                 `json:"default_vpn_protocol"`
	AutoConnect          bool                   `json:"auto_connect"`
	KillSwitch           bool                   `json:"kill_switch"`
	TelemetryEnabled     bool                   `json:"telemetry_enabled"`
	AnalyticsEnabled     bool                   `json:"analytics_enabled"`
	CreatedAt            time.Time              `json:"created_at"`
	UpdatedAt            time.Time              `json:"updated_at"`
}

// UserSettingsAPI handles user settings API endpoints
type UserSettingsAPI struct {
	getDB   func() *sql.DB // Function to get database connection from pool
	gateway *Gateway
}

// NewUserSettingsAPI creates a new user settings API handler
func NewUserSettingsAPI(getDB func() *sql.DB, gateway *Gateway) *UserSettingsAPI {
	return &UserSettingsAPI{
		getDB:   getDB,
		gateway: gateway,
	}
}

// RegisterUserSettingsRoutes registers user settings API routes
func (api *UserSettingsAPI) RegisterUserSettingsRoutes(router *mux.Router) {
	// Create authentication middleware
	authMiddleware := NewAuthMiddleware(api.gateway)

	// User Settings endpoints - require authentication
	router.HandleFunc("/api/v1/user/settings",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(api.GetUserSettings))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/user/settings",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(api.UpdateUserSettings))))).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/user/settings",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(api.PatchUserSettings))))).Methods("PATCH", "OPTIONS")

	// User Profile endpoints - require authentication
	router.HandleFunc("/api/v1/user/profile",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(api.GetUserProfile))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/user/profile",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(api.UpdateUserProfile))))).Methods("PUT", "OPTIONS")

	// Change Password endpoint - require authentication
	router.HandleFunc("/api/v1/user/change-password",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(api.ChangePassword))))).Methods("POST", "OPTIONS")

}

// GetUserSettings retrieves user settings
func (api *UserSettingsAPI) GetUserSettings(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := GetUserClaims(r)
	if !ok {
		log.Printf("ERROR: Failed to get user claims from context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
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
			us.created_at,
			us.updated_at
		FROM user_settings us
		WHERE us.user_id = $1
	`

	var settings UserSettings
	var emailNotificationsJSON []byte
	var sessionTimeout sql.NullInt32

	err := api.getDB().QueryRow(query, userID).Scan(
		&settings.ID,
		&settings.UserID,
		&settings.Theme,
		&settings.Language,
		&settings.DateFormat,
		&settings.TimeFormat,
		&settings.Timezone,
		&settings.WeekStart,
		&sessionTimeout,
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
		err = api.getDB().QueryRow(createQuery, userID).Scan(&settings.ID, &settings.CreatedAt, &settings.UpdatedAt)
		if err != nil {
			log.Printf("ERROR: Failed to create default settings: %v", err)
			http.Error(w, "Failed to create settings", http.StatusInternalServerError)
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
	} else if err != nil {
		log.Printf("ERROR: Failed to query settings: %v", err)
		http.Error(w, "Failed to retrieve settings", http.StatusInternalServerError)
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

		// Handle nullable session_timeout
		if sessionTimeout.Valid {
			timeout := int(sessionTimeout.Int32)
			settings.SessionTimeout = &timeout
		} else {
			settings.SessionTimeout = nil // never timeout
		}
	}

	// Log successful retrieval
	log.Printf("Retrieved settings for user %s", userID)

	// Return settings
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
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
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userID := claims.UserID

	// Parse request body
	var settings UserSettings
	err := json.NewDecoder(r.Body).Decode(&settings)
	if err != nil {
		log.Printf("ERROR: Failed to parse request: %v", err)
		http.Error(w, "Invalid request format", http.StatusBadRequest)
		return
	}

	// Ensure settings exist for user
	insertQuery := `
		INSERT INTO user_settings (user_id) 
		VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING
	`
	_, err = api.getDB().Exec(insertQuery, userID)
	if err != nil {
		log.Printf("ERROR: Failed to ensure settings exist: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Convert email notifications to JSON
	emailNotificationsJSON, err := json.Marshal(settings.EmailNotifications)
	if err != nil {
		log.Printf("ERROR: Failed to marshal email_notifications: %v", err)
		http.Error(w, "Invalid email notifications format", http.StatusBadRequest)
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

	// Handle nullable session_timeout
	var sessionTimeout sql.NullInt32
	if settings.SessionTimeout != nil {
		sessionTimeout = sql.NullInt32{Int32: int32(*settings.SessionTimeout), Valid: true}
	} else {
		sessionTimeout = sql.NullInt32{Valid: false}
	}

	_, err = api.getDB().Exec(updateQuery,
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
		http.Error(w, "Failed to update settings", http.StatusInternalServerError)
		return
	}

	// Also update the session_timeout in the users table for JWT token generation
	if settings.SessionTimeout != nil {
		_, err = api.getDB().Exec(`UPDATE users SET session_timeout = $1 WHERE id = $2`, *settings.SessionTimeout, userID)
		if err != nil {
			log.Printf("Warning: Failed to sync session_timeout to users table: %v", err)
		}
	} else {
		// NULL means never timeout - set a very large value (10080 minutes = 7 days)
		_, err = api.getDB().Exec(`UPDATE users SET session_timeout = 10080 WHERE id = $1`, userID)
		if err != nil {
			log.Printf("Warning: Failed to sync session_timeout to users table: %v", err)
		}
	}

	// Log successful update
	log.Printf("Updated settings for user %s", userID)

	// Return success
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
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
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userID := claims.UserID

	// Parse request body as generic map
	var updates map[string]interface{}
	err := json.NewDecoder(r.Body).Decode(&updates)
	if err != nil {
		log.Printf("ERROR: Failed to parse request: %v", err)
		http.Error(w, "Invalid request format", http.StatusBadRequest)
		return
	}

	// Ensure settings exist for user
	insertQuery := `
		INSERT INTO user_settings (user_id) 
		VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING
	`
	_, err = api.getDB().Exec(insertQuery, userID)
	if err != nil {
		log.Printf("ERROR: Failed to ensure settings exist: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Convert updates to JSON for database function
	updatesJSON, err := json.Marshal(updates)
	if err != nil {
		log.Printf("ERROR: Failed to marshal updates: %v", err)
		http.Error(w, "Invalid updates format", http.StatusBadRequest)
		return
	}

	// Call database function to update settings
	var success bool
	err = api.getDB().QueryRow("SELECT update_user_settings($1, $2)", userID, updatesJSON).Scan(&success)
	if err != nil {
		log.Printf("ERROR: Failed to update settings: %v", err)
		http.Error(w, "Failed to update settings", http.StatusInternalServerError)
		return
	}

	// Log successful update
	log.Printf("Patched settings for user %s: %v", userID, updates)

	// Return success
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Settings updated successfully",
		"updated": updates,
	})
}

// UserProfile represents user profile data
type UserProfile struct {
	ID             string    `json:"id"`
	FirstName      string    `json:"firstName"`
	LastName       string    `json:"lastName"`
	Email          string    `json:"email"`
	Username       string    `json:"username"`
	JobTitle       string    `json:"jobTitle"`
	Avatar         string    `json:"avatar,omitempty"`
	Role           string    `json:"role"`
	IsActive       bool      `json:"is_active"`
	MFAEnabled     bool      `json:"mfa_enabled"`
	TOTPEnabled    bool      `json:"totp_enabled"`
	PasskeyEnabled bool      `json:"passkey_enabled"`
	OAuthEnabled   bool      `json:"oauth_enabled"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// GetUserProfile retrieves user profile information
func (api *UserSettingsAPI) GetUserProfile(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := GetUserClaims(r)
	if !ok {
		log.Printf("ERROR: Failed to get user claims from context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userID := claims.UserID

	// Query user profile from database (include all fields needed by frontend)
	query := `
		SELECT u.id, u.email, u.first_name, u.last_name, u.avatar, u.role, u.is_active,
		       u.mfa_enabled, u.totp_enabled, u.passkey_enabled,
		       (SELECT COUNT(*) FROM user_oauth_accounts WHERE user_id = u.id AND account_status = 'active') > 0 as oauth_enabled,
		       u.created_at, u.updated_at
		FROM users u
		WHERE u.id = $1
	`

	var profile UserProfile
	var avatar sql.NullString
	err := api.getDB().QueryRow(query, userID).Scan(
		&profile.ID,
		&profile.Email,
		&profile.FirstName,
		&profile.LastName,
		&avatar,
		&profile.Role,
		&profile.IsActive,
		&profile.MFAEnabled,
		&profile.TOTPEnabled,
		&profile.PasskeyEnabled,
		&profile.OAuthEnabled,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)

	// Handle nullable avatar
	if avatar.Valid {
		profile.Avatar = avatar.String
	}

	// Set default values for fields not in database
	profile.Username = "" // Username not stored in users table
	profile.JobTitle = "" // Job title not stored in users table

	if err != nil {
		log.Printf("ERROR: Failed to query user profile: %v", err)
		http.Error(w, "Failed to load profile", http.StatusInternalServerError)
		return
	}

	// Return profile data
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    profile,
	})
}

// UpdateUserProfile updates user profile information
func (api *UserSettingsAPI) UpdateUserProfile(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := GetUserClaims(r)
	if !ok {
		log.Printf("ERROR: Failed to get user claims from context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userID := claims.UserID

	// Parse request body
	var profile UserProfile
	if err := json.NewDecoder(r.Body).Decode(&profile); err != nil {
		log.Printf("ERROR: Failed to decode profile data: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Update user profile in database (only fields that exist)
	query := `
		UPDATE users 
		SET first_name = $1, last_name = $2, email = $3, updated_at = NOW()
		WHERE id = $4
	`

	_, err := api.getDB().Exec(query,
		profile.FirstName,
		profile.LastName,
		profile.Email,
		userID,
	)

	if err != nil {
		log.Printf("ERROR: Failed to update user profile: %v", err)
		http.Error(w, "Failed to update profile", http.StatusInternalServerError)
		return
	}

	// Log successful update
	log.Printf("Updated profile for user %s", userID)

	// Return success
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Profile updated successfully",
	})
}

// ChangePasswordRequest represents the request structure for password change
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// ChangePassword handles user password change
func (api *UserSettingsAPI) ChangePassword(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := GetUserClaims(r)
	if !ok {
		log.Printf("ERROR: Failed to get user claims from context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userID := claims.UserID

	// Parse request body
	var req ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("ERROR: Failed to decode password change request: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request
	if req.CurrentPassword == "" || req.NewPassword == "" {
		log.Printf("ERROR: Missing required fields in password change request")
		http.Error(w, "Current password and new password are required", http.StatusBadRequest)
		return
	}

	// Validate new password strength (basic validation)
	if len(req.NewPassword) < 8 {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "New password must be at least 8 characters long",
		})
		return
	}

	// Get current password hash from database
	var currentHashedPassword string
	query := `SELECT password_hash FROM users WHERE id = $1`
	err := api.getDB().QueryRow(query, userID).Scan(&currentHashedPassword)

	if err != nil {
		log.Printf("ERROR: Failed to retrieve user password for verification: %v", err)
		http.Error(w, "Failed to verify current password", http.StatusInternalServerError)
		return
	}

	// Verify current password using bcrypt
	err = bcrypt.CompareHashAndPassword([]byte(currentHashedPassword), []byte(req.CurrentPassword))
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Current password is incorrect",
		})
		return
	}

	// Hash the new password with bcrypt
	hashedNewPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("ERROR: Failed to hash new password: %v", err)
		http.Error(w, "Failed to process new password", http.StatusInternalServerError)
		return
	}

	// Update password in database with hashed password
	updateQuery := `
		UPDATE users 
		SET password_hash = $1, password_changed_at = NOW(), updated_at = NOW()
		WHERE id = $2
	`

	_, err = api.getDB().Exec(updateQuery, string(hashedNewPassword), userID)

	if err != nil {
		log.Printf("ERROR: Failed to update user password: %v", err)
		http.Error(w, "Failed to update password", http.StatusInternalServerError)
		return
	}

	// Log successful password change (without logging the actual passwords)
	log.Printf("Password successfully changed for user %s", userID)

	// Return success
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Password changed successfully",
	})
}

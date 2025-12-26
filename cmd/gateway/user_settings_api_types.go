package main

import (
	"database/sql"
	"time"
)

// UserSettings represents user preferences and settings
type UserSettings struct {
	ID                     string                 `json:"id"`
	UserID                 string                 `json:"user_id"`
	Theme                  string                 `json:"theme"`
	Language               string                 `json:"language"`
	DateFormat             string                 `json:"date_format"`
	TimeFormat             string                 `json:"time_format"`
	Timezone               string                 `json:"timezone"`
	WeekStart              string                 `json:"week_start"`
	SessionTimeout         *int                   `json:"session_timeout"`           // nil means never
	SessionTimeoutIsCustom *bool                  `json:"session_timeout_is_custom"` // true if manually set by user
	TwoFactorEnabled       bool                   `json:"two_factor_enabled"`
	LoginNotifications     bool                   `json:"login_notifications"`
	EmailNotifications     map[string]interface{} `json:"email_notifications"`
	DesktopNotifications   bool                   `json:"desktop_notifications"`
	SoundEnabled           bool                   `json:"sound_enabled"`
	SidebarCollapsed       bool                   `json:"sidebar_collapsed"`
	DashboardLayout        string                 `json:"dashboard_layout"`
	TableDensity           string                 `json:"table_density"`
	ItemsPerPage           int                    `json:"items_per_page"`
	DefaultVPNProtocol     string                 `json:"default_vpn_protocol"`
	AutoConnect            bool                   `json:"auto_connect"`
	KillSwitch             bool                   `json:"kill_switch"`
	TelemetryEnabled       bool                   `json:"telemetry_enabled"`
	AnalyticsEnabled       bool                   `json:"analytics_enabled"`
	ColorTheme             string                 `json:"color_theme"`
	UserColorThemes        map[string]interface{} `json:"user_color_themes"`
	UIThemeDark            string                 `json:"ui_theme_dark"`
	UIThemeLight           string                 `json:"ui_theme_light"`
	UIMode                 string                 `json:"ui_mode"`
	UICustomColors         map[string]interface{} `json:"ui_custom_colors"`
	UserUIThemes           map[string]interface{} `json:"user_ui_themes"`
	CreatedAt              time.Time              `json:"created_at"`
	UpdatedAt              time.Time              `json:"updated_at"`
}

// UserSettingsAPI handles user settings API endpoints
type UserSettingsAPI struct {
	getDB   func() *sql.DB // Function to get database connection from pool
	gateway *Gateway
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

// ChangePasswordRequest represents the request structure for password change
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

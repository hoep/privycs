package repository

import (
	"context"
	"database/sql"
)

// UserSettingsSQL is the production *sql.DB-backed
// UserSettingsRepository.
type UserSettingsSQL struct {
	db *sql.DB
}

// NewUserSettingsSQL returns a UserSettingsSQL bound to the given *sql.DB.
func NewUserSettingsSQL(db *sql.DB) *UserSettingsSQL {
	return &UserSettingsSQL{db: db}
}

// GetUserSettingsRow migrated from GetUserSettings. SQL preserved verbatim
// (33-col projection with COALESCE defaults for the theme/jsonb columns).
func (r *UserSettingsSQL) GetUserSettingsRow(ctx context.Context, userID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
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
	`, userID)
}

// InsertDefaultUserSettingsRow migrated from GetUserSettings' ErrNoRows
// branch. SQL preserved verbatim (RETURNING id, created_at, updated_at).
func (r *UserSettingsSQL) InsertDefaultUserSettingsRow(ctx context.Context, userID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO user_settings (user_id)
		VALUES ($1)
		RETURNING id, created_at, updated_at
	`, userID)
}

// EnsureUserSettings migrated from the Update/Patch handlers' ON CONFLICT
// insert. SQL preserved verbatim.
func (r *UserSettingsSQL) EnsureUserSettings(ctx context.Context, userID string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_settings (user_id)
		VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING
	`, userID)
	return err
}

// UpdateUserSettings migrated from UpdateUserSettings. SQL preserved
// verbatim (21-field UPDATE + updated_at = NOW()). Values passed as a
// variadic args slice ($1 = user_id).
func (r *UserSettingsSQL) UpdateUserSettings(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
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
			email_notifications = COALESCE($11, email_notifications),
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
	`, args...)
	return err
}

// SetUserSessionTimeout migrated from UpdateUserSettings' users-table
// mirror. The original used a bound value in one branch and the literal
// 10080 in the other; both collapse here ($1 timeout, $2 id).
func (r *UserSettingsSQL) SetUserSessionTimeout(ctx context.Context, userID string, timeout int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET session_timeout = $1 WHERE id = $2`, timeout, userID)
	return err
}

// CallUpdateUserSettingsFunc migrated from PatchUserSettings. SQL
// preserved verbatim (the update_user_settings(jsonb) DB function).
func (r *UserSettingsSQL) CallUpdateUserSettingsFunc(ctx context.Context, userID string, updatesJSON []byte) (bool, error) {
	var success bool
	err := r.db.QueryRowContext(ctx,
		"SELECT update_user_settings($1, $2)", userID, updatesJSON).Scan(&success)
	return success, err
}

// GetTelegramConfigRow -- TelegramService.getUserConfig. SQL preserved
// verbatim (encrypted bot token handed back opaque).
func (r *UserSettingsSQL) GetTelegramConfigRow(ctx context.Context, userID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(telegram_enabled, false), telegram_chat_id, telegram_bot_token_encrypted, telegram_notifications
		FROM user_settings WHERE user_id = $1`, userID)
}

// GetWebhookConfigRow -- WebhookService.getUserConfig. SQL preserved verbatim
// (webhook secret handed back opaque).
func (r *UserSettingsSQL) GetWebhookConfigRow(ctx context.Context, userID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(webhook_enabled, false), webhook_url, webhook_secret, webhook_notifications
		FROM user_settings WHERE user_id = $1`, userID)
}

// GetKillSwitch -- KillSwitchHandler read. SQL preserved verbatim.
func (r *UserSettingsSQL) GetKillSwitch(ctx context.Context, userID string) (bool, error) {
	var killSwitch bool
	err := r.db.QueryRowContext(ctx,
		"SELECT COALESCE(kill_switch, false) FROM user_settings WHERE user_id = $1", userID).Scan(&killSwitch)
	return killSwitch, err
}

// SetKillSwitch -- updateKillSwitchSetting. SQL preserved verbatim.
func (r *UserSettingsSQL) SetKillSwitch(ctx context.Context, userID string, enabled bool) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE user_settings SET kill_switch = $1, updated_at = NOW() WHERE user_id = $2",
		enabled, userID)
	return err
}

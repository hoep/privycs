-- =============================================================================
-- Privycs Database Schema - Add UI Theme Settings
-- Migration: 054 - Add ui_theme_dark, ui_theme_light, ui_mode, ui_custom_colors, user_ui_themes columns
-- =============================================================================

-- Add ui_theme_dark column for storing the dark mode UI theme ID
ALTER TABLE user_settings
ADD COLUMN IF NOT EXISTS ui_theme_dark VARCHAR(100) DEFAULT 'dark-default';

-- Add ui_theme_light column for storing the light mode UI theme ID
ALTER TABLE user_settings
ADD COLUMN IF NOT EXISTS ui_theme_light VARCHAR(100) DEFAULT 'light-default';

-- Add ui_mode column for storing the active mode (dark/light/system)
ALTER TABLE user_settings
ADD COLUMN IF NOT EXISTS ui_mode VARCHAR(20) DEFAULT 'dark';

-- Add ui_custom_colors column for storing custom color overrides
ALTER TABLE user_settings
ADD COLUMN IF NOT EXISTS ui_custom_colors JSONB DEFAULT '{}'::jsonb;

-- Add user_ui_themes column for storing user-created UI themes
ALTER TABLE user_settings
ADD COLUMN IF NOT EXISTS user_ui_themes JSONB DEFAULT '{}'::jsonb;

-- Drop existing function to recreate with new return type
DROP FUNCTION IF EXISTS get_user_settings(UUID);

-- Update the get_user_settings function to include new columns
CREATE OR REPLACE FUNCTION get_user_settings(p_user_id UUID)
RETURNS TABLE (
    theme VARCHAR,
    language VARCHAR,
    date_format VARCHAR,
    time_format VARCHAR,
    timezone VARCHAR,
    week_start VARCHAR,
    session_timeout INTEGER,
    two_factor_enabled BOOLEAN,
    login_notifications BOOLEAN,
    email_notifications JSONB,
    desktop_notifications BOOLEAN,
    sound_enabled BOOLEAN,
    sidebar_collapsed BOOLEAN,
    dashboard_layout VARCHAR,
    table_density VARCHAR,
    items_per_page INTEGER,
    default_vpn_protocol VARCHAR,
    auto_connect BOOLEAN,
    kill_switch BOOLEAN,
    telemetry_enabled BOOLEAN,
    analytics_enabled BOOLEAN,
    color_theme VARCHAR,
    user_color_themes JSONB,
    ui_theme_dark VARCHAR,
    ui_theme_light VARCHAR,
    ui_mode VARCHAR,
    ui_custom_colors JSONB,
    user_ui_themes JSONB
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        COALESCE(us.theme, 'system'::VARCHAR),
        COALESCE(us.language, 'en'::VARCHAR),
        COALESCE(us.date_format, 'YYYY-MM-DD'::VARCHAR),
        COALESCE(us.time_format, '24h'::VARCHAR),
        COALESCE(us.timezone, 'UTC'::VARCHAR),
        COALESCE(us.week_start, 'monday'::VARCHAR),
        COALESCE(us.session_timeout, 5),
        COALESCE(us.two_factor_enabled, false),
        COALESCE(us.login_notifications, true),
        COALESCE(us.email_notifications, '{
            "security_alerts": true,
            "server_status": false,
            "vpn_changes": false,
            "maintenance": true,
            "frequency": "immediate"
        }'::jsonb),
        COALESCE(us.desktop_notifications, true),
        COALESCE(us.sound_enabled, false),
        COALESCE(us.sidebar_collapsed, false),
        COALESCE(us.dashboard_layout, 'default'::VARCHAR),
        COALESCE(us.table_density, 'normal'::VARCHAR),
        COALESCE(us.items_per_page, 20),
        COALESCE(us.default_vpn_protocol, 'wireguard'::VARCHAR),
        COALESCE(us.auto_connect, false),
        COALESCE(us.kill_switch, false),
        COALESCE(us.telemetry_enabled, false),
        COALESCE(us.analytics_enabled, false),
        COALESCE(us.color_theme, 'privycs'::VARCHAR),
        COALESCE(us.user_color_themes, '{}'::jsonb),
        COALESCE(us.ui_theme_dark, 'dark-default'::VARCHAR),
        COALESCE(us.ui_theme_light, 'light-default'::VARCHAR),
        COALESCE(us.ui_mode, 'dark'::VARCHAR),
        COALESCE(us.ui_custom_colors, '{}'::jsonb),
        COALESCE(us.user_ui_themes, '{}'::jsonb)
    FROM users u
    LEFT JOIN user_settings us ON u.id = us.user_id
    WHERE u.id = p_user_id;
END;
$$ LANGUAGE plpgsql;

-- Update the update_user_settings function to handle new columns
CREATE OR REPLACE FUNCTION update_user_settings(
    p_user_id UUID,
    p_settings JSONB
)
RETURNS BOOLEAN AS $$
BEGIN
    INSERT INTO user_settings (user_id)
    VALUES (p_user_id)
    ON CONFLICT (user_id) DO NOTHING;

    UPDATE user_settings
    SET
        theme = COALESCE((p_settings->>'theme')::VARCHAR, theme),
        language = COALESCE((p_settings->>'language')::VARCHAR, language),
        date_format = COALESCE((p_settings->>'date_format')::VARCHAR, date_format),
        time_format = COALESCE((p_settings->>'time_format')::VARCHAR, time_format),
        timezone = COALESCE((p_settings->>'timezone')::VARCHAR, timezone),
        week_start = COALESCE((p_settings->>'week_start')::VARCHAR, week_start),
        session_timeout = COALESCE((p_settings->>'session_timeout')::INTEGER, session_timeout),
        two_factor_enabled = COALESCE((p_settings->>'two_factor_enabled')::BOOLEAN, two_factor_enabled),
        login_notifications = COALESCE((p_settings->>'login_notifications')::BOOLEAN, login_notifications),
        email_notifications = COALESCE(p_settings->'email_notifications', email_notifications),
        desktop_notifications = COALESCE((p_settings->>'desktop_notifications')::BOOLEAN, desktop_notifications),
        sound_enabled = COALESCE((p_settings->>'sound_enabled')::BOOLEAN, sound_enabled),
        sidebar_collapsed = COALESCE((p_settings->>'sidebar_collapsed')::BOOLEAN, sidebar_collapsed),
        dashboard_layout = COALESCE((p_settings->>'dashboard_layout')::VARCHAR, dashboard_layout),
        table_density = COALESCE((p_settings->>'table_density')::VARCHAR, table_density),
        items_per_page = COALESCE((p_settings->>'items_per_page')::INTEGER, items_per_page),
        default_vpn_protocol = COALESCE((p_settings->>'default_vpn_protocol')::VARCHAR, default_vpn_protocol),
        auto_connect = COALESCE((p_settings->>'auto_connect')::BOOLEAN, auto_connect),
        kill_switch = COALESCE((p_settings->>'kill_switch')::BOOLEAN, kill_switch),
        telemetry_enabled = COALESCE((p_settings->>'telemetry_enabled')::BOOLEAN, telemetry_enabled),
        analytics_enabled = COALESCE((p_settings->>'analytics_enabled')::BOOLEAN, analytics_enabled),
        color_theme = COALESCE((p_settings->>'color_theme')::VARCHAR, color_theme),
        user_color_themes = COALESCE(p_settings->'user_color_themes', user_color_themes),
        ui_theme_dark = COALESCE((p_settings->>'ui_theme_dark')::VARCHAR, ui_theme_dark),
        ui_theme_light = COALESCE((p_settings->>'ui_theme_light')::VARCHAR, ui_theme_light),
        ui_mode = COALESCE((p_settings->>'ui_mode')::VARCHAR, ui_mode),
        ui_custom_colors = COALESCE(p_settings->'ui_custom_colors', ui_custom_colors),
        user_ui_themes = COALESCE(p_settings->'user_ui_themes', user_ui_themes),
        updated_at = NOW()
    WHERE user_id = p_user_id;

    RETURN true;
END;
$$ LANGUAGE plpgsql;

-- Add comments for documentation
COMMENT ON COLUMN user_settings.ui_theme_dark IS 'Dark mode UI theme ID (e.g., dark-default, dark-slate, user_ui_mytheme_123)';
COMMENT ON COLUMN user_settings.ui_theme_light IS 'Light mode UI theme ID (e.g., light-default, light-clean, user_ui_mytheme_123)';
COMMENT ON COLUMN user_settings.ui_mode IS 'Active UI mode: dark, light, or system';
COMMENT ON COLUMN user_settings.ui_custom_colors IS 'Custom color overrides for UI elements stored as JSONB';
COMMENT ON COLUMN user_settings.user_ui_themes IS 'User-created custom UI themes stored as JSONB';

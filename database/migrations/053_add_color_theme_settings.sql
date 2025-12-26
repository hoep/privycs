-- =============================================================================
-- Privycs Database Schema - Add Color Theme Settings
-- Migration: 053 - Add color_theme and user_color_themes columns
-- =============================================================================

-- Add color_theme column for storing the active color theme ID
ALTER TABLE user_settings
ADD COLUMN IF NOT EXISTS color_theme VARCHAR(100) DEFAULT 'privycs';

-- Add user_color_themes column for storing user-created custom themes
ALTER TABLE user_settings
ADD COLUMN IF NOT EXISTS user_color_themes JSONB DEFAULT '{}'::jsonb;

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
    user_color_themes JSONB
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
        COALESCE(us.user_color_themes, '{}'::jsonb)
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
        updated_at = NOW()
    WHERE user_id = p_user_id;

    RETURN true;
END;
$$ LANGUAGE plpgsql;

-- Add comment for documentation
COMMENT ON COLUMN user_settings.color_theme IS 'Active chart color theme ID (e.g., privycs, wonderland, user_mytheme_123)';
COMMENT ON COLUMN user_settings.user_color_themes IS 'User-created custom color themes stored as JSONB';

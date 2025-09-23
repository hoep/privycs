-- =============================================================================
-- Privycs Database Schema - User Settings Table
-- Migration: 003 - Create User Settings and Preferences
-- =============================================================================

-- Create user_settings table for storing user preferences
CREATE TABLE IF NOT EXISTS user_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255) NOT NULL,
    
    -- Display Preferences
    theme VARCHAR(20) DEFAULT 'system',
    language VARCHAR(10) DEFAULT 'en',
    date_format VARCHAR(20) DEFAULT 'YYYY-MM-DD',
    time_format VARCHAR(20) DEFAULT '24h',
    timezone VARCHAR(100) DEFAULT 'UTC',
    week_start VARCHAR(10) DEFAULT 'monday',
    
    -- Security Preferences
    session_timeout INTEGER DEFAULT 5, -- minutes, NULL = never
    two_factor_enabled BOOLEAN DEFAULT false,
    login_notifications BOOLEAN DEFAULT true,
    
    -- Notification Preferences
    email_notifications JSONB DEFAULT '{
        "security_alerts": true,
        "server_status": false,
        "vpn_changes": false,
        "maintenance": true,
        "frequency": "immediate"
    }'::jsonb,
    
    desktop_notifications BOOLEAN DEFAULT true,
    sound_enabled BOOLEAN DEFAULT false,
    
    -- UI Preferences  
    sidebar_collapsed BOOLEAN DEFAULT false,
    dashboard_layout VARCHAR(50) DEFAULT 'default',
    table_density VARCHAR(20) DEFAULT 'normal',
    items_per_page INTEGER DEFAULT 20,
    
    -- VPN Preferences
    default_vpn_protocol VARCHAR(20) DEFAULT 'wireguard',
    auto_connect BOOLEAN DEFAULT false,
    kill_switch BOOLEAN DEFAULT false,
    
    -- Privacy Preferences
    telemetry_enabled BOOLEAN DEFAULT false,
    analytics_enabled BOOLEAN DEFAULT false,
    
    -- Metadata
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT user_settings_user_id_unique UNIQUE(user_id),
    CONSTRAINT user_settings_theme_check CHECK (theme IN ('light', 'dark', 'system')),
    CONSTRAINT user_settings_language_check CHECK (language IN ('en', 'de')),
    CONSTRAINT user_settings_date_format_check CHECK (date_format IN ('YYYY-MM-DD', 'DD/MM/YYYY', 'MM/DD/YYYY')),
    CONSTRAINT user_settings_time_format_check CHECK (time_format IN ('12h', '24h')),
    CONSTRAINT user_settings_week_start_check CHECK (week_start IN ('sunday', 'monday')),
    CONSTRAINT user_settings_table_density_check CHECK (table_density IN ('compact', 'normal', 'comfortable')),
    CONSTRAINT user_settings_vpn_protocol_check CHECK (default_vpn_protocol IN ('wireguard', 'openvpn', 'ipsec'))
);

-- Create indexes for performance
CREATE INDEX idx_user_settings_user_id ON user_settings(user_id);
CREATE INDEX idx_user_settings_created_at ON user_settings(created_at);

-- Create trigger for updated_at
CREATE TRIGGER update_user_settings_updated_at 
    BEFORE UPDATE ON user_settings 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Insert default settings for existing users
INSERT INTO user_settings (user_id)
SELECT id FROM users
ON CONFLICT (user_id) DO NOTHING;

-- Grant permissions to privycs user
GRANT SELECT, INSERT, UPDATE, DELETE ON user_settings TO privycs;

-- Function to get user settings with defaults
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
    analytics_enabled BOOLEAN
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
        COALESCE(us.analytics_enabled, false)
    FROM users u
    LEFT JOIN user_settings us ON u.id = us.user_id
    WHERE u.id = p_user_id;
END;
$$ LANGUAGE plpgsql;

-- Function to update user settings (creates if not exists)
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
        updated_at = NOW()
    WHERE user_id = p_user_id;
    
    RETURN true;
END;
$$ LANGUAGE plpgsql;
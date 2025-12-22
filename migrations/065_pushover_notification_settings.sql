-- =============================================================================
-- Privycs Database Schema - Pushover Notification Settings
-- Migration: 065 - Add Pushover push notification configuration
-- =============================================================================

-- Add Pushover configuration columns to user_settings table
ALTER TABLE user_settings
ADD COLUMN IF NOT EXISTS pushover_enabled BOOLEAN DEFAULT false,
ADD COLUMN IF NOT EXISTS pushover_user_key_encrypted TEXT,
ADD COLUMN IF NOT EXISTS pushover_api_token_encrypted TEXT,
ADD COLUMN IF NOT EXISTS pushover_device TEXT,
ADD COLUMN IF NOT EXISTS pushover_priority INTEGER DEFAULT 0,
ADD COLUMN IF NOT EXISTS pushover_sound VARCHAR(50) DEFAULT 'pushover',
ADD COLUMN IF NOT EXISTS pushover_verified_at TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS pushover_notifications JSONB DEFAULT '{
    "security_alerts": true,
    "server_status": true,
    "vpn_changes": false,
    "maintenance": true,
    "health_alerts": true,
    "certificate_expiry": true
}'::jsonb;

-- Add constraint for pushover_priority (-2 to 2 as per Pushover API)
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'user_settings_pushover_priority_check'
    ) THEN
        ALTER TABLE user_settings
        ADD CONSTRAINT user_settings_pushover_priority_check
        CHECK (pushover_priority >= -2 AND pushover_priority <= 2);
    END IF;
END
$$;

-- Create notification_logs table for tracking sent notifications
CREATE TABLE IF NOT EXISTS notification_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255) NOT NULL,
    notification_type VARCHAR(50) NOT NULL,
    channel VARCHAR(20) NOT NULL,
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    priority INTEGER DEFAULT 0,
    status VARCHAR(20) DEFAULT 'pending',
    external_id VARCHAR(255),
    error_message TEXT,
    sent_at TIMESTAMP WITH TIME ZONE,
    delivered_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    CONSTRAINT notification_logs_channel_check CHECK (channel IN ('pushover', 'email', 'webhook', 'sms')),
    CONSTRAINT notification_logs_status_check CHECK (status IN ('pending', 'sent', 'delivered', 'failed', 'expired'))
);

-- Create indexes for notification_logs
CREATE INDEX IF NOT EXISTS idx_notification_logs_user_id ON notification_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_notification_logs_type ON notification_logs(notification_type);
CREATE INDEX IF NOT EXISTS idx_notification_logs_channel ON notification_logs(channel);
CREATE INDEX IF NOT EXISTS idx_notification_logs_status ON notification_logs(status);
CREATE INDEX IF NOT EXISTS idx_notification_logs_created_at ON notification_logs(created_at);

-- Grant permissions
GRANT SELECT, INSERT, UPDATE, DELETE ON notification_logs TO privycs;

-- Update get_user_settings function to include Pushover fields
CREATE OR REPLACE FUNCTION get_user_settings_v2(p_user_id UUID)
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
    pushover_enabled BOOLEAN,
    pushover_device VARCHAR,
    pushover_priority INTEGER,
    pushover_sound VARCHAR,
    pushover_verified_at TIMESTAMP WITH TIME ZONE,
    pushover_notifications JSONB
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
        COALESCE(us.pushover_enabled, false),
        us.pushover_device,
        COALESCE(us.pushover_priority, 0),
        COALESCE(us.pushover_sound, 'pushover'::VARCHAR),
        us.pushover_verified_at,
        COALESCE(us.pushover_notifications, '{
            "security_alerts": true,
            "server_status": true,
            "vpn_changes": false,
            "maintenance": true,
            "health_alerts": true,
            "certificate_expiry": true
        }'::jsonb)
    FROM users u
    LEFT JOIN user_settings us ON u.id = us.user_id
    WHERE u.id = p_user_id;
END;
$$ LANGUAGE plpgsql;

-- Add comment for documentation
COMMENT ON COLUMN user_settings.pushover_enabled IS 'Whether Pushover notifications are enabled for this user';
COMMENT ON COLUMN user_settings.pushover_user_key_encrypted IS 'AES-256-GCM encrypted Pushover user key';
COMMENT ON COLUMN user_settings.pushover_api_token_encrypted IS 'AES-256-GCM encrypted Pushover API token (optional, uses system default if empty)';
COMMENT ON COLUMN user_settings.pushover_device IS 'Specific device to send notifications to (optional)';
COMMENT ON COLUMN user_settings.pushover_priority IS 'Notification priority: -2 (lowest) to 2 (emergency)';
COMMENT ON COLUMN user_settings.pushover_sound IS 'Notification sound (pushover, bike, bugle, etc.)';
COMMENT ON COLUMN user_settings.pushover_verified_at IS 'Timestamp when Pushover credentials were last verified';
COMMENT ON COLUMN user_settings.pushover_notifications IS 'JSON configuration for which events trigger Pushover notifications';

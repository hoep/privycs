-- Revert update_user_settings(character varying, jsonb) to the pre-fix body
-- (without the UI theme / color columns).

BEGIN;

CREATE OR REPLACE FUNCTION public.update_user_settings(p_user_id character varying, p_settings jsonb)
 RETURNS boolean
 LANGUAGE plpgsql
AS $function$
BEGIN
    INSERT INTO user_settings (user_id) VALUES (p_user_id) ON CONFLICT (user_id) DO NOTHING;
    UPDATE user_settings SET
        theme = COALESCE((p_settings->>'theme')::VARCHAR, theme),
        language = COALESCE((p_settings->>'language')::VARCHAR, language),
        date_format = COALESCE((p_settings->>'date_format')::VARCHAR, date_format),
        time_format = COALESCE((p_settings->>'time_format')::VARCHAR, time_format),
        timezone = COALESCE((p_settings->>'timezone')::VARCHAR, timezone),
        week_start = COALESCE((p_settings->>'week_start')::VARCHAR, week_start),
        session_timeout = COALESCE((p_settings->>'session_timeout')::INTEGER, session_timeout),
        session_timeout_is_custom = COALESCE((p_settings->>'session_timeout_is_custom')::BOOLEAN, session_timeout_is_custom),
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
$function$;

COMMIT;

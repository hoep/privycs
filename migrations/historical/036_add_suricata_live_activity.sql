-- database/migrations/036_add_suricata_live_activity.sql
-- Migration: Integrate Suricata events into unified activity feed
-- Author: Privycs Engineering Team
-- Date: 2025-10-14
-- Description: Extends system_activity_events and creates unified_activity_feed view with Suricata integration

-- Extend system_activity_events for Suricata events
ALTER TABLE system_activity_events ADD COLUMN IF NOT EXISTS event_category VARCHAR(50);
CREATE INDEX IF NOT EXISTS idx_system_activity_category ON system_activity_events(event_category);

-- Create view for unified activity feed including Suricata
CREATE OR REPLACE VIEW unified_activity_feed AS
    -- Interface events
    SELECT
        'interface' as type,
        event_id,
        event_type,
        interface_name,
        agent_id,
        event_timestamp,
        '' as peer_key,
        '' as peer_name,
        'other' as peer_type,
        '' as peer_endpoint,
        triggered_by,
        success,
        '' as actor_username,
        '' as target_name,
        'info' as severity,
        NULL as ip_address,
        NULL as signature
    FROM interface_control_events

    UNION ALL

    -- Peer events
    SELECT
        'peer' as type,
        pae.event_id,
        pae.event_type,
        pae.interface_name,
        pae.server_id as agent_id,
        pae.event_timestamp,
        pae.peer_public_key as peer_key,
        COALESCE(wp.peer_name, '') as peer_name,
        COALESCE(wp.peer_type, 'other') as peer_type,
        pae.peer_endpoint,
        '' as triggered_by,
        true as success,
        '' as actor_username,
        '' as target_name,
        'info' as severity,
        NULL as ip_address,
        NULL as signature
    FROM peer_activity_events pae
    LEFT JOIN wireguard_peers wp ON pae.peer_public_key = wp.public_key

    UNION ALL

    -- System events
    SELECT
        'system' as type,
        event_id,
        event_type,
        COALESCE(target_name, '') as interface_name,
        COALESCE(actor_id, '') as agent_id,
        event_timestamp,
        '' as peer_key,
        '' as peer_name,
        'other' as peer_type,
        '' as peer_endpoint,
        COALESCE(actor_type, '') as triggered_by,
        success,
        COALESCE(actor_username, '') as actor_username,
        COALESCE(target_name, '') as target_name,
        COALESCE(severity, 'info') as severity,
        NULL as ip_address,
        NULL as signature
    FROM system_activity_events

    UNION ALL

    -- Suricata alert events (NEW)
    SELECT
        'security_suricata' as type,
        alert_id as event_id,
        CASE
            WHEN auto_ban_triggered THEN 'suricata_alert_banned'
            ELSE 'suricata_alert'
        END as event_type,
        agent_id as interface_name,
        agent_id,
        timestamp as event_timestamp,
        '' as peer_key,
        '' as peer_name,
        'other' as peer_type,
        '' as peer_endpoint,
        'suricata' as triggered_by,
        NOT auto_ban_triggered as success,
        '' as actor_username,
        signature as target_name,
        severity,
        src_ip::text as ip_address,
        signature
    FROM suricata_alerts
    WHERE timestamp >= NOW() - INTERVAL '7 days'

    UNION ALL

    -- Suricata auto-ban events (NEW)
    SELECT
        'security_autoban' as type,
        id::text as event_id,
        'suricata_auto_ban' as event_type,
        agent_id as interface_name,
        agent_id,
        ban_timestamp as event_timestamp,
        '' as peer_key,
        '' as peer_name,
        'other' as peer_type,
        '' as peer_endpoint,
        'suricata' as triggered_by,
        true as success,
        '' as actor_username,
        signature as target_name,
        severity,
        ip_address::text as ip_address,
        signature
    FROM suricata_auto_bans
    WHERE ban_timestamp >= NOW() - INTERVAL '7 days';

COMMENT ON VIEW unified_activity_feed IS 'Unified activity feed including interface, peer, system, and Suricata security events';

-- Default data retention for every installation.
--
-- The baseline migration is a schema-only dump, so a fresh install had no
-- data_retention_config row and only the three SSL policies. The cleanup
-- worker reads "no row" as "disabled", so nothing was ever deleted: a
-- standard demo install held 26 GB after six months, agent logs included.
--
-- 1. Per-table policies, the values in effect on the reference installation.
--    Policies an admin already set are kept (ON CONFLICT DO NOTHING).
INSERT INTO data_retention_policies (table_name, retention_days, aggregation_tier, enabled, description) VALUES
    ('agent_logs', 14, 'raw', true, 'Agent log entries (30 days) | shortened from 30 to 14 days on 2026-09-25 to reclaim disk'),
    ('audit_log', 730, 'raw', true, 'Audit trail for all system actions (2 years)'),
    ('crowdsec_metrics', 90, 'raw', true, 'CrowdSec security metrics (90 days)'),
    ('crowdsec_metrics_1min', 14, '1min', true, '1-minute aggregated CrowdSec metrics (30 days) | aligned to the 14d 1min retention actually in force when data_retention_policies became authoritative'),
    ('crowdsec_metrics_5min', 90, '5min', true, '5-minute aggregated CrowdSec metrics (90 days)'),
    ('crowdsec_metrics_daily', 730, 'raw', true, NULL),
    ('crowdsec_metrics_hourly', 365, 'raw', true, NULL),
    ('network_metrics_1min', 14, '1min', true, '1-minute aggregated network metrics (30 days) | aligned to the 14d 1min retention actually in force when data_retention_policies became authoritative'),
    ('network_metrics_5min', 90, '5min', true, '5-minute aggregated network metrics (90 days)'),
    ('network_metrics_timeseries', 1, 'raw', true, 'Raw network metrics (1 week) | aligned to the 24h raw retention actually in force when data_retention_policies became authoritative'),
    ('openvpn_interface_metrics_timeseries', 1, 'raw', true, 'OpenVPN interface metrics raw data | aligned to the 24h raw retention actually in force when data_retention_policies became authoritative'),
    ('openvpn_traffic_metrics_1min', 14, '1min', true, 'OpenVPN 1-minute aggregated traffic metrics | aligned to the 14d 1min retention actually in force when data_retention_policies became authoritative'),
    ('openvpn_traffic_metrics_5min', 90, '5min', true, 'OpenVPN 5-minute aggregated traffic metrics'),
    ('openvpn_traffic_metrics_daily', 730, 'daily', true, 'OpenVPN daily aggregated traffic metrics'),
    ('openvpn_traffic_metrics_hourly', 365, 'hourly', true, 'OpenVPN hourly aggregated traffic metrics'),
    ('openvpn_traffic_timeseries', 1, 'raw', true, 'OpenVPN client traffic raw metrics | aligned to the 24h raw retention actually in force when data_retention_policies became authoritative'),
    ('peer_metrics_1min', 14, '1min', true, '1-minute aggregated peer metrics (30 days) | aligned to the 14d 1min retention actually in force when data_retention_policies became authoritative'),
    ('peer_metrics_5min', 90, '5min', true, '5-minute aggregated peer metrics (90 days)'),
    ('peer_metrics_daily', 730, 'daily', true, 'Daily aggregated peer metrics (2 years)'),
    ('peer_metrics_hourly', 365, 'hourly', true, 'Hourly aggregated peer metrics (1 year)'),
    ('peer_metrics_timeseries', 1, 'raw', true, 'Raw peer connection metrics (1 week) | aligned to the 24h raw retention actually in force when data_retention_policies became authoritative'),
    ('peer_traffic_metrics', 1, 'raw', true, 'Raw peer traffic metrics (1 week) | aligned to the 24h raw retention actually in force when data_retention_policies became authoritative'),
    ('peer_traffic_metrics_1min', 14, '1min', true, '1-minute aggregated peer traffic metrics (30 days) | aligned to the 14d 1min retention actually in force when data_retention_policies became authoritative'),
    ('peer_traffic_metrics_5min', 90, '5min', true, '5-minute aggregated peer traffic metrics (90 days)'),
    ('security_events', 90, 'raw', true, 'Security events and alerts (90 days)'),
    ('security_metrics_common', 1, 'raw', true, 'Raw security metrics common (1 week) | aligned to the 24h raw retention actually in force when data_retention_policies became authoritative'),
    ('security_metrics_common_1min', 14, '1min', true, '1-minute aggregated security metrics (30 days) | aligned to the 14d 1min retention actually in force when data_retention_policies became authoritative'),
    ('security_metrics_source_specific', 1, 'raw', true, 'Raw security metrics source specific (1 week) | aligned to the 24h raw retention actually in force when data_retention_policies became authoritative'),
    ('server_metrics_1min', 14, '1min', true, '1-minute aggregated server metrics (30 days) | aligned to the 14d 1min retention actually in force when data_retention_policies became authoritative'),
    ('server_metrics_5min', 90, '5min', true, '5-minute aggregated server metrics (90 days)'),
    ('server_metrics_daily', 730, 'daily', true, 'Daily aggregated server metrics (2 years)'),
    ('server_metrics_hourly', 365, 'hourly', true, 'Hourly aggregated server metrics (1 year)'),
    ('server_metrics_timeseries', 1, 'raw', true, 'Raw server resource metrics (1 week) | aligned to the 24h raw retention actually in force when data_retention_policies became authoritative'),
    ('service_health_history', 90, 'raw', true, NULL),
    ('site_gateway_latency', 1, 'raw', true, 'Raw latency measurements between sites and gateway (1 week) | aligned to the 24h raw retention actually in force when data_retention_policies became authoritative'),
    ('site_gateway_latency_1min', 14, '1min', true, '1-minute aggregated latency data (30 days) | aligned to the 14d 1min retention actually in force when data_retention_policies became authoritative'),
    ('site_gateway_latency_5min', 90, '5min', true, '5-minute aggregated latency data (90 days)'),
    ('site_gateway_latency_daily', 730, 'daily', true, 'Daily aggregated latency data (2 years)'),
    ('site_gateway_latency_hourly', 365, 'hourly', true, 'Hourly aggregated latency data (1 year)'),
    ('ssl_deployment_logs', 90, 'raw', true, 'Per-operation progress logs; outcomes are also kept in ssl_events'),
    ('ssl_events', 365, 'raw', true, 'Certificate lifecycle history; a year keeps about six renewal cycles'),
    ('ssl_health_metrics', 30, 'raw', true, 'Hourly certificate health samples; the dashboard reads at most one day'),
    ('suricata_alerts', 90, 'raw', true, 'Suricata intrusion detection alerts (90 days)'),
    ('system_metrics_1min', 14, '1min', true, '1-minute aggregated system metrics (30 days) | aligned to the 14d 1min retention actually in force when data_retention_policies became authoritative'),
    ('system_metrics_timeseries', 1, 'raw', true, 'Raw system metrics (1 week) | aligned to the 24h raw retention actually in force when data_retention_policies became authoritative'),
    ('vpn_metrics', 30, 'raw', true, 'VPN connection events and metrics (30 days)'),
    ('wireguard_metrics_1min', 14, '1min', true, '1-minute aggregated WireGuard metrics (30 days) | aligned to the 14d 1min retention actually in force when data_retention_policies became authoritative'),
    ('wireguard_metrics_5min', 90, '5min', true, '5-minute aggregated WireGuard metrics (90 days)'),
    ('wireguard_metrics_timeseries', 1, 'raw', true, 'Raw WireGuard interface metrics (1 week) | aligned to the 24h raw retention actually in force when data_retention_policies became authoritative')
ON CONFLICT (table_name) DO NOTHING;

-- 2. Global configuration: create it where it is missing ...
INSERT INTO data_retention_config
    (preset, raw_retention_hours, one_min_retention_days, five_min_retention_days,
     hourly_retention_days, non_aggregated_retention_days, daily_retention_days,
     enabled, cleanup_enabled, cleanup_interval_hours, dry_run, updated_by, change_reason)
SELECT 'extended_730', 24, 14, 90, 730, 730, 0,
       true, true, 6, false, 'migration', 'Default retention (migration 20261214150000)'
WHERE NOT EXISTS (SELECT 1 FROM data_retention_config WHERE enabled = true);

-- ... and switch automatic cleanup on where it was off or left in dry-run
-- mode (the column default), which deleted nothing either.
UPDATE data_retention_config
SET cleanup_enabled = true,
    dry_run = false,
    updated_by = 'migration',
    change_reason = 'Automatic cleanup enabled (migration 20261214150000)'
WHERE id = (SELECT id FROM data_retention_config WHERE enabled = true ORDER BY created_at DESC LIMIT 1)
  AND (cleanup_enabled IS NOT TRUE OR dry_run IS NOT FALSE);

-- 3. Aggregation: the cleanup deletes raw data after 24 hours, so the 1min,
--    5min and hourly rollups must be built first, or week and month views
--    stay empty for good. The aggregation worker also reads "no active row"
--    as "disabled". One active row at most (unique_active_aggregation_config).
INSERT INTO data_retention_aggregation_config
    (enabled, timeseries_1min_interval_minutes, one_min_5min_interval_minutes,
     five_min_hourly_interval_minutes, updated_by, change_reason)
SELECT true, 2, 5, 60, 'migration', 'Default aggregation (migration 20261214150000)'
WHERE NOT EXISTS (SELECT 1 FROM data_retention_aggregation_config WHERE enabled = true);

-- 4. Storage snapshots (database size history on the Data Retention page).
INSERT INTO data_retention_snapshot_config (interval_minutes, enabled, updated_by, change_reason)
SELECT 60, true, 'migration', 'Default storage snapshots (migration 20261214150000)'
WHERE NOT EXISTS (SELECT 1 FROM data_retention_snapshot_config WHERE enabled = true);

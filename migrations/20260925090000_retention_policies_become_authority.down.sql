-- Reverses the switch to data_retention_policies as the retention authority.
--
-- The helper is dropped and the twenty-six functions are NOT restored here: their
-- previous bodies differ only in reading a data_retention_config column directly
-- instead of going through resolve_retention_days, and re-emitting twenty-six
-- near-identical bodies in a down migration is a worse liability than the one line
-- of behaviour it restores. Rolling back to a release before this one restores
-- them from the migration that created them.
--
-- The aligned policy rows are put back to the values they carried: 7 days for the
-- raw tier, 30 days for the 1min tier. Be aware that those numbers, once
-- authoritative, mean roughly 31 GB more data than the 24h/14d that had actually
-- been in force.

UPDATE data_retention_policies
SET retention_days = 7, updated_at = NOW()
WHERE enabled = true AND aggregation_tier = 'raw' AND retention_days = 1
  AND table_name IN (
    'network_metrics_timeseries', 'openvpn_interface_metrics_timeseries',
    'openvpn_traffic_timeseries', 'peer_metrics_timeseries', 'peer_traffic_metrics',
    'security_metrics_common', 'security_metrics_source_specific',
    'server_metrics_timeseries', 'site_gateway_latency', 'system_metrics_timeseries',
    'wireguard_metrics_timeseries'
  );

UPDATE data_retention_policies
SET retention_days = 30, updated_at = NOW()
WHERE enabled = true AND aggregation_tier = '1min' AND retention_days = 14;

DROP FUNCTION IF EXISTS public.resolve_retention_days(text, integer);

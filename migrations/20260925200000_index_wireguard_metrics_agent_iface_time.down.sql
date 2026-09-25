-- Removes the index. v_site_health_ranking returns to sorting the whole of
-- wireguard_metrics_timeseries on every call, which measured 8.9 seconds for that
-- one CTE and pushed the view past the health-ranking handler's 10-second timeout.
DROP INDEX IF EXISTS idx_wireguard_metrics_agent_iface_time;

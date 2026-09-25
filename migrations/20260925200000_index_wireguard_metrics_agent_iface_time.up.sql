-- Index wireguard_metrics_timeseries in the order v_site_health_ranking reads it.
--
-- The view picks the newest row per agent and interface with
-- DISTINCT ON (agent_id, interface_name) ORDER BY agent_id, interface_name, time DESC.
-- No index existed in that order: the table's indexes lead with "time"
-- ((time DESC, agent_id), (time), and a partial unique on
-- (time, agent_id, interface_name, peer_public_key) WHERE peer_public_key IS NOT NULL),
-- so the planner sorted the whole table on every call.
--
-- Measured before this index, on 4.2 GB and 4.2 million rows: that single CTE took
-- 8.9 seconds, sorting 5513507 rows to produce 277, spilling 102463 blocks to
-- temporary files. The whole view took 11.0 seconds against a handler timeout of 10,
-- so /api/v1/sites/health/ranking answered "Request timeout" every time it was
-- called with an agent_id.
--
-- The two sibling CTEs in the same view already had matching indexes --
-- site_gateway_latency has (agent_id, gateway_id, timestamp DESC) and
-- system_metrics_timeseries has (agent_id, time DESC) -- so this table was the only
-- one paying for a full sort.
--
-- Built without CONCURRENTLY: golang-migrate runs each migration in a transaction,
-- which CONCURRENTLY forbids. The build reads one table and takes seconds.

CREATE INDEX IF NOT EXISTS idx_wireguard_metrics_agent_iface_time
    ON wireguard_metrics_timeseries (agent_id, interface_name, "time" DESC);

COMMENT ON INDEX idx_wireguard_metrics_agent_iface_time IS
'Supports the DISTINCT ON (agent_id, interface_name) ... ORDER BY time DESC in v_site_health_ranking. Without it that view sorts the entire table and exceeds the health-ranking handler timeout.';

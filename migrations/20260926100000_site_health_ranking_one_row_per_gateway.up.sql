-- v_site_health_ranking: one row per gateway, and fast.
--
-- Two faults in this view, fixed together because they sit in the same CTE.
--
-- 1. THE RANKING WAS NOT A RANKING. latest_vpn_metrics returned one row per
--    (agent, interface) and was joined to the latency rows on agent_id alone, so
--    every gateway was repeated once per WireGuard interface its agent reported.
--    Measured before this migration: for agent-privycs-dev the view returned 104
--    rows, all of them for ONE gateway. /api/v1/sites/health/ranking, which reads
--    this view with LIMIT 50, answered "50 servers" -- the same server fifty times,
--    each copy carrying one interface's peer counts as if they were the whole
--    agent's.
--
--    VPN load is now one row per agent: SUM of connected_peers and total_peers over
--    the newest row of each interface. That is exactly how the sibling query
--    (GetAllAgentsHealthRanking, the /ranking/all endpoint) already computes it,
--    including its tie-break -- total_peers DESC NULLS LAST, connected_peers DESC
--    NULLS LAST -- which prefers the interface-level row over peer rows written in
--    the same instant. The two endpoints now agree on what "VPN load" means.
--
-- 2. IT READ EVERY ROW TO FIND 277. DISTINCT ON (agent_id, interface_name) over
--    wireguard_metrics_timeseries walks the whole table even with a matching index:
--    PostgreSQL 17 has no B-tree skip scan (that arrives in 18), so the index only
--    supplied the order. 5.5 million rows were read to produce 277. The view took
--    11.0 seconds before the index in 20260925200000 and about 6 after it.
--
--    Both "newest row per key" CTEs now find their keys with a recursive loose
--    index scan -- jump to the next distinct key through the index, one probe per
--    key -- and fetch each key's newest row with a LATERAL LIMIT 1. Measured on the
--    key walk alone: 277 keys in 7 ms instead of 1.5 seconds.
--
--    There are no NULL key values in either table (checked before writing this),
--    so the row-comparison recursion visits exactly the groups DISTINCT ON did.
--
-- latest_system_metrics is unchanged: DISTINCT ON (agent_id) over its table took
-- 50 ms and has one key per agent.
--
-- The outer SELECT is carried over verbatim, so every column keeps its name, type
-- and order -- CREATE OR REPLACE VIEW refuses anything else, and the SUMs are cast
-- back to integer for that reason.

CREATE OR REPLACE VIEW v_site_health_ranking AS
WITH RECURSIVE
latency_keys AS (
    (SELECT agent_id, gateway_id
       FROM site_gateway_latency
      ORDER BY agent_id, gateway_id
      LIMIT 1)
    UNION ALL
    SELECT nxt.agent_id, nxt.gateway_id
      FROM latency_keys k
      CROSS JOIN LATERAL (
          SELECT s.agent_id, s.gateway_id
            FROM site_gateway_latency s
           WHERE (s.agent_id, s.gateway_id) > (k.agent_id, k.gateway_id)
           ORDER BY s.agent_id, s.gateway_id
           LIMIT 1) nxt
),
latest_latency AS (
    -- CROSS JOIN, not LEFT: a key with no successful measurement produces no row,
    -- exactly as the WHERE measurement_success = true inside DISTINCT ON did.
    SELECT k.agent_id,
           k.gateway_id,
           x.latency_ms,
           x.packet_loss_percent,
           x.latency_timestamp
      FROM latency_keys k
      CROSS JOIN LATERAL (
          SELECT s.latency_ms,
                 s.packet_loss_percent,
                 s."timestamp" AS latency_timestamp
            FROM site_gateway_latency s
           WHERE s.agent_id = k.agent_id
             AND s.gateway_id = k.gateway_id
             AND s.measurement_success = true
           ORDER BY s."timestamp" DESC
           LIMIT 1) x
),
latest_system_metrics AS (
    SELECT DISTINCT ON (system_metrics_timeseries.agent_id)
           system_metrics_timeseries.agent_id,
           system_metrics_timeseries.cpu_usage_percent,
           system_metrics_timeseries.memory_used_percent AS memory_usage_percent,
           system_metrics_timeseries."time" AS metrics_timestamp
      FROM system_metrics_timeseries
     ORDER BY system_metrics_timeseries.agent_id, system_metrics_timeseries."time" DESC
),
vpn_keys AS (
    (SELECT agent_id, interface_name
       FROM wireguard_metrics_timeseries
      ORDER BY agent_id, interface_name
      LIMIT 1)
    UNION ALL
    SELECT nxt.agent_id, nxt.interface_name
      FROM vpn_keys k
      CROSS JOIN LATERAL (
          SELECT w.agent_id, w.interface_name
            FROM wireguard_metrics_timeseries w
           WHERE (w.agent_id, w.interface_name) > (k.agent_id, k.interface_name)
           ORDER BY w.agent_id, w.interface_name
           LIMIT 1) nxt
),
latest_vpn_metrics AS (
    -- One row per AGENT. See fault 1 above.
    SELECT k.agent_id,
           SUM(x.connected_peers)::integer AS active_connections,
           SUM(x.total_peers)::integer     AS total_peers,
           max(x."time")                   AS vpn_timestamp
      FROM vpn_keys k
      CROSS JOIN LATERAL (
          SELECT w.connected_peers,
                 w.total_peers,
                 w."time"
            FROM wireguard_metrics_timeseries w
           WHERE w.agent_id = k.agent_id
             AND w.interface_name = k.interface_name
           ORDER BY w."time" DESC,
                    w.total_peers DESC NULLS LAST,
                    w.connected_peers DESC NULLS LAST
           LIMIT 1) x
     GROUP BY k.agent_id
)
SELECT l.agent_id,
    l.gateway_id,
    COALESCE(ac.agent_hostname, l.agent_id) AS hostname,
    l.latency_ms,
    l.packet_loss_percent,
    COALESCE(sm.cpu_usage_percent, 0::numeric) AS cpu_usage_percent,
    COALESCE(sm.memory_usage_percent, 0::numeric) AS memory_usage_percent,
    COALESCE(vm.active_connections, 0) AS vpn_active_connections,
    COALESCE(vm.total_peers, 0) AS vpn_total_peers,
    (l.latency_ms / 2.0 * 0.40 + COALESCE(sm.cpu_usage_percent, 0::numeric) * 0.20 + COALESCE(sm.memory_usage_percent, 0::numeric) * 0.20)::double precision +
        CASE
            WHEN COALESCE(vm.total_peers, 0) > 0 THEN COALESCE(vm.active_connections, 0)::double precision / vm.total_peers::double precision * 100::double precision * 0.10::double precision
            ELSE 0::double precision
        END + (l.packet_loss_percent * 0.10)::double precision AS health_score,
        CASE
            WHEN l.latency_ms < 50::numeric AND l.packet_loss_percent < 1::numeric AND COALESCE(sm.cpu_usage_percent, 0::numeric) < 70::numeric THEN 'optimal'::text
            WHEN l.latency_ms < 100::numeric AND l.packet_loss_percent < 3::numeric AND COALESCE(sm.cpu_usage_percent, 0::numeric) < 85::numeric THEN 'good'::text
            WHEN l.latency_ms < 200::numeric AND l.packet_loss_percent < 10::numeric THEN 'degraded'::text
            ELSE 'poor'::text
        END AS status,
    rank() OVER (PARTITION BY l.gateway_id ORDER BY ((l.latency_ms / 2.0 * 0.40 + COALESCE(sm.cpu_usage_percent, 0::numeric) * 0.20 + COALESCE(sm.memory_usage_percent, 0::numeric) * 0.20)::double precision +
        CASE
            WHEN COALESCE(vm.total_peers, 0) > 0 THEN COALESCE(vm.active_connections, 0)::double precision / vm.total_peers::double precision * 100::double precision * 0.10::double precision
            ELSE 0::double precision
        END + (l.packet_loss_percent * 0.10)::double precision)) AS rank,
    l.latency_timestamp,
    COALESCE(sm.metrics_timestamp, l.latency_timestamp) AS last_updated
   FROM latest_latency l
     LEFT JOIN agent_configurations ac ON ac.agent_id::text = l.agent_id::text
     LEFT JOIN latest_system_metrics sm ON sm.agent_id::text = l.agent_id::text
     LEFT JOIN latest_vpn_metrics vm ON vm.agent_id::text = l.agent_id::text;

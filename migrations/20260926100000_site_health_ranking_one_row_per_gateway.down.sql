-- Restores the previous definition: one row per (gateway, interface), found by
-- DISTINCT ON over the whole table. See the up migration for what that meant.

CREATE OR REPLACE VIEW v_site_health_ranking AS
 WITH latest_latency AS (
         SELECT DISTINCT ON (site_gateway_latency.agent_id, site_gateway_latency.gateway_id) site_gateway_latency.agent_id,
            site_gateway_latency.gateway_id,
            site_gateway_latency.latency_ms,
            site_gateway_latency.packet_loss_percent,
            site_gateway_latency."timestamp" AS latency_timestamp
           FROM site_gateway_latency
          WHERE site_gateway_latency.measurement_success = true
          ORDER BY site_gateway_latency.agent_id, site_gateway_latency.gateway_id, site_gateway_latency."timestamp" DESC
        ), latest_system_metrics AS (
         SELECT DISTINCT ON (system_metrics_timeseries.agent_id) system_metrics_timeseries.agent_id,
            system_metrics_timeseries.cpu_usage_percent,
            system_metrics_timeseries.memory_used_percent AS memory_usage_percent,
            system_metrics_timeseries."time" AS metrics_timestamp
           FROM system_metrics_timeseries
          ORDER BY system_metrics_timeseries.agent_id, system_metrics_timeseries."time" DESC
        ), latest_vpn_metrics AS (
         SELECT DISTINCT ON (wireguard_metrics_timeseries.agent_id, wireguard_metrics_timeseries.interface_name) wireguard_metrics_timeseries.agent_id,
            wireguard_metrics_timeseries.connected_peers AS active_connections,
            wireguard_metrics_timeseries.total_peers,
            wireguard_metrics_timeseries."time" AS vpn_timestamp
           FROM wireguard_metrics_timeseries
          ORDER BY wireguard_metrics_timeseries.agent_id, wireguard_metrics_timeseries.interface_name, wireguard_metrics_timeseries."time" DESC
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

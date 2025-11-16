-- Migration: Fix backfill_gap_system_metrics_daily function column names
-- Issue: Function uses _avg and _max suffixes that don't exist in table
-- Fix: Update function to match actual table column names

CREATE OR REPLACE FUNCTION backfill_gap_system_metrics_daily(
    p_start_time TIMESTAMPTZ,
    p_end_time TIMESTAMPTZ
)
RETURNS TABLE(rows_aggregated BIGINT, execution_time_ms NUMERIC)
LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMPTZ;
    v_rows_inserted BIGINT;
BEGIN
    v_start_time := clock_timestamp();

    INSERT INTO system_metrics_daily (
        time, agent_id,
        cpu_usage_percent, cpu_cores,
        memory_total_bytes, memory_used_bytes, memory_available_bytes, memory_used_percent,
        network_total_rx_bytes, network_total_tx_bytes,
        network_active_connections, network_interfaces_count,
        vpn_active_connections, vpn_total_peers, vpn_interfaces_count,
        system_uptime_seconds, system_load_avg_1m, system_load_avg_5m, system_load_avg_15m,
        system_processes, system_os_name, system_os_version, system_kernel_version, system_architecture,
        system_cpu_model, system_cpu_cores_physical, system_cpu_threads_logical,
        system_primary_interface, system_root_disk_usage_gb, system_root_disk_total_gb
    )
    SELECT
        date_trunc('day', time) AS time,
        agent_id,
        AVG(cpu_usage_percent) AS cpu_usage_percent,
        MAX(cpu_cores) AS cpu_cores,
        MAX(memory_total_bytes) AS memory_total_bytes,
        AVG(memory_used_bytes)::BIGINT AS memory_used_bytes,
        MIN(memory_available_bytes) AS memory_available_bytes,
        AVG(memory_used_percent) AS memory_used_percent,
        MAX(network_total_rx_bytes) AS network_total_rx_bytes,
        MAX(network_total_tx_bytes) AS network_total_tx_bytes,
        AVG(network_active_connections)::INTEGER AS network_active_connections,
        MAX(network_interfaces_count) AS network_interfaces_count,
        AVG(vpn_active_connections)::INTEGER AS vpn_active_connections,
        MAX(vpn_total_peers) AS vpn_total_peers,
        MAX(vpn_interfaces_count) AS vpn_interfaces_count,
        MAX(system_uptime_seconds) AS system_uptime_seconds,
        AVG(system_load_avg_1m) AS system_load_avg_1m,
        AVG(system_load_avg_5m) AS system_load_avg_5m,
        AVG(system_load_avg_15m) AS system_load_avg_15m,
        AVG(system_processes)::INTEGER AS system_processes,
        MODE() WITHIN GROUP (ORDER BY system_os_name) AS system_os_name,
        MODE() WITHIN GROUP (ORDER BY system_os_version) AS system_os_version,
        MODE() WITHIN GROUP (ORDER BY system_kernel_version) AS system_kernel_version,
        MODE() WITHIN GROUP (ORDER BY system_architecture) AS system_architecture,
        MODE() WITHIN GROUP (ORDER BY system_cpu_model) AS system_cpu_model,
        MAX(system_cpu_cores_physical) AS system_cpu_cores_physical,
        MAX(system_cpu_threads_logical) AS system_cpu_threads_logical,
        MODE() WITHIN GROUP (ORDER BY system_primary_interface) AS system_primary_interface,
        AVG(system_root_disk_usage_gb) AS system_root_disk_usage_gb,
        MAX(system_root_disk_total_gb) AS system_root_disk_total_gb
    FROM system_metrics_hourly
    WHERE time >= p_start_time AND time < p_end_time
    GROUP BY date_trunc('day', time), agent_id
    ON CONFLICT (time, agent_id) DO UPDATE SET
        cpu_usage_percent = EXCLUDED.cpu_usage_percent,
        cpu_cores = EXCLUDED.cpu_cores,
        memory_total_bytes = EXCLUDED.memory_total_bytes,
        memory_used_bytes = EXCLUDED.memory_used_bytes,
        memory_available_bytes = EXCLUDED.memory_available_bytes,
        memory_used_percent = EXCLUDED.memory_used_percent,
        network_total_rx_bytes = EXCLUDED.network_total_rx_bytes,
        network_total_tx_bytes = EXCLUDED.network_total_tx_bytes,
        network_active_connections = EXCLUDED.network_active_connections,
        network_interfaces_count = EXCLUDED.network_interfaces_count,
        vpn_active_connections = EXCLUDED.vpn_active_connections,
        vpn_total_peers = EXCLUDED.vpn_total_peers,
        vpn_interfaces_count = EXCLUDED.vpn_interfaces_count,
        system_uptime_seconds = EXCLUDED.system_uptime_seconds,
        system_load_avg_1m = EXCLUDED.system_load_avg_1m,
        system_load_avg_5m = EXCLUDED.system_load_avg_5m,
        system_load_avg_15m = EXCLUDED.system_load_avg_15m,
        system_processes = EXCLUDED.system_processes,
        system_os_name = EXCLUDED.system_os_name,
        system_os_version = EXCLUDED.system_os_version,
        system_kernel_version = EXCLUDED.system_kernel_version,
        system_architecture = EXCLUDED.system_architecture,
        system_cpu_model = EXCLUDED.system_cpu_model,
        system_cpu_cores_physical = EXCLUDED.system_cpu_cores_physical,
        system_cpu_threads_logical = EXCLUDED.system_cpu_threads_logical,
        system_primary_interface = EXCLUDED.system_primary_interface,
        system_root_disk_usage_gb = EXCLUDED.system_root_disk_usage_gb,
        system_root_disk_total_gb = EXCLUDED.system_root_disk_total_gb;

    GET DIAGNOSTICS v_rows_inserted = ROW_COUNT;
    RETURN QUERY SELECT v_rows_inserted,
        ROUND(EXTRACT(EPOCH FROM (clock_timestamp() - v_start_time)) * 1000, 2);
END;
$function$;

-- Add comment
COMMENT ON FUNCTION backfill_gap_system_metrics_daily IS 'Backfill gaps in system_metrics_daily aggregations from hourly data - Fixed column names to match table structure';

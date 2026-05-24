-- 001_cleanup_and_daily_aggregation_gaps.up.sql
--
-- Two fixes shipped together because they share the same scope
-- (retention/aggregation pipeline) and the same risk profile (additive
-- only — no DROP, no DELETE of live data):
--
--   A. Cleanup-Lücken schließen:
--      - crowdsec_metrics-Familie (raw/1min/5min/hourly/daily) hatte
--        keine cleanup_*-Funktion und wuchs unbegrenzt (~2.5 GB heute,
--        ältester Datensatz 2025-10-09, also 7.5 Monate ungeräumt).
--      - service_health_history (721 MB, älteste Zeile 2026-03-07) hatte
--        weder Policy noch cleanup-Funktion.
--
--   B. Daily-Aggregation für drei kaputte Familien:
--      - runHourlyDailyAggregations() in cmd/gateway/aggregation_worker.go
--        ruft aggregate_peer_traffic_metrics_hourly_to_daily(),
--        aggregate_openvpn_traffic_hourly_to_daily() und
--        aggregate_ipsec_traffic_hourly_to_daily() — aber NICHT für
--        WireGuard, System oder CrowdSec. Die drei Funktionen
--        aggregate_wireguard_hourly_to_daily, aggregate_system_hourly_to_daily,
--        aggregate_crowdsec_metrics_hourly_to_daily existierten nicht in
--        der DB.
--      - Symptom: wireguard_metrics_daily = 0 Zeilen (nie aggregiert),
--        system_metrics_daily und crowdsec_metrics_daily froren beide
--        am 2025-12-07 ein (vorhandene Funktion entfernt / Worker-Call
--        verloren). 6 Monate hourly-Daten warten auf Backfill.
--
-- Policy-Werte für die neuen crowdsec-Tiers spiegeln das Schema der
-- analogen openvpn_traffic_metrics-Policies (1min=30d, 5min=90d,
-- hourly=365d, daily=730d). raw=90d ist die bereits in
-- data_retention_policies hinterlegte Policy für crowdsec_metrics.

BEGIN;

-- ============================================================================
-- A. Retention-Policies für die bisher ungekannten Tabellen
-- ============================================================================

-- crowdsec_metrics_hourly + _daily haben bisher KEINE Policy. Die anderen
-- crowdsec-Tiers (raw/1min/5min) sind schon in data_retention_policies.
INSERT INTO data_retention_policies (table_name, retention_days, enabled)
VALUES
    ('crowdsec_metrics_hourly', 365, true),
    ('crowdsec_metrics_daily',  730, true),
    ('service_health_history',   90, true)
ON CONFLICT (table_name) DO NOTHING;

-- ============================================================================
-- A. Cleanup-Funktionen für die crowdsec_metrics-Familie
-- ============================================================================
-- Pattern: per-Tabellen-Policy aus data_retention_policies lesen (analog
-- cleanup_old_security_metrics, cleanup_agent_logs). Globale dry_run-
-- Flag aus data_retention_config respektieren.

CREATE OR REPLACE FUNCTION public.cleanup_crowdsec_metrics_raw()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql
AS $function$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    is_dry_run BOOLEAN;
    retention_days_config INTEGER;
BEGIN
    SELECT COALESCE(dry_run, false) INTO is_dry_run
    FROM data_retention_config WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    SELECT drp.retention_days INTO retention_days_config
    FROM data_retention_policies drp
    WHERE drp.table_name = 'crowdsec_metrics' AND drp.enabled = true
    LIMIT 1;

    IF is_dry_run IS NULL THEN is_dry_run := false; END IF;
    IF retention_days_config IS NULL THEN retention_days_config := 90; END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format(
            'SELECT COUNT(*) FROM crowdsec_metrics WHERE time < NOW() - INTERVAL ''%s days''',
            retention_days_config
        ) INTO rows_removed;
    ELSE
        EXECUTE format(
            'DELETE FROM crowdsec_metrics WHERE time < NOW() - INTERVAL ''%s days''',
            retention_days_config
        );
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_crowdsec_metrics_1min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql
AS $function$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    is_dry_run BOOLEAN;
    retention_days_config INTEGER;
BEGIN
    SELECT COALESCE(dry_run, false) INTO is_dry_run
    FROM data_retention_config WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    SELECT drp.retention_days INTO retention_days_config
    FROM data_retention_policies drp
    WHERE drp.table_name = 'crowdsec_metrics_1min' AND drp.enabled = true
    LIMIT 1;

    IF is_dry_run IS NULL THEN is_dry_run := false; END IF;
    IF retention_days_config IS NULL THEN retention_days_config := 30; END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format(
            'SELECT COUNT(*) FROM crowdsec_metrics_1min WHERE time < NOW() - INTERVAL ''%s days''',
            retention_days_config
        ) INTO rows_removed;
    ELSE
        EXECUTE format(
            'DELETE FROM crowdsec_metrics_1min WHERE time < NOW() - INTERVAL ''%s days''',
            retention_days_config
        );
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_crowdsec_metrics_5min()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql
AS $function$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    is_dry_run BOOLEAN;
    retention_days_config INTEGER;
BEGIN
    SELECT COALESCE(dry_run, false) INTO is_dry_run
    FROM data_retention_config WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    SELECT drp.retention_days INTO retention_days_config
    FROM data_retention_policies drp
    WHERE drp.table_name = 'crowdsec_metrics_5min' AND drp.enabled = true
    LIMIT 1;

    IF is_dry_run IS NULL THEN is_dry_run := false; END IF;
    IF retention_days_config IS NULL THEN retention_days_config := 90; END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format(
            'SELECT COUNT(*) FROM crowdsec_metrics_5min WHERE time < NOW() - INTERVAL ''%s days''',
            retention_days_config
        ) INTO rows_removed;
    ELSE
        EXECUTE format(
            'DELETE FROM crowdsec_metrics_5min WHERE time < NOW() - INTERVAL ''%s days''',
            retention_days_config
        );
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_crowdsec_metrics_hourly()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql
AS $function$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    is_dry_run BOOLEAN;
    retention_days_config INTEGER;
BEGIN
    SELECT COALESCE(dry_run, false) INTO is_dry_run
    FROM data_retention_config WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    SELECT drp.retention_days INTO retention_days_config
    FROM data_retention_policies drp
    WHERE drp.table_name = 'crowdsec_metrics_hourly' AND drp.enabled = true
    LIMIT 1;

    IF is_dry_run IS NULL THEN is_dry_run := false; END IF;
    IF retention_days_config IS NULL THEN retention_days_config := 365; END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format(
            'SELECT COUNT(*) FROM crowdsec_metrics_hourly WHERE time < NOW() - INTERVAL ''%s days''',
            retention_days_config
        ) INTO rows_removed;
    ELSE
        EXECUTE format(
            'DELETE FROM crowdsec_metrics_hourly WHERE time < NOW() - INTERVAL ''%s days''',
            retention_days_config
        );
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$function$;

CREATE OR REPLACE FUNCTION public.cleanup_crowdsec_metrics_daily()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql
AS $function$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    is_dry_run BOOLEAN;
    retention_days_config INTEGER;
BEGIN
    SELECT COALESCE(dry_run, false) INTO is_dry_run
    FROM data_retention_config WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    SELECT drp.retention_days INTO retention_days_config
    FROM data_retention_policies drp
    WHERE drp.table_name = 'crowdsec_metrics_daily' AND drp.enabled = true
    LIMIT 1;

    IF is_dry_run IS NULL THEN is_dry_run := false; END IF;
    IF retention_days_config IS NULL THEN retention_days_config := 730; END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format(
            'SELECT COUNT(*) FROM crowdsec_metrics_daily WHERE time < NOW() - INTERVAL ''%s days''',
            retention_days_config
        ) INTO rows_removed;
    ELSE
        EXECUTE format(
            'DELETE FROM crowdsec_metrics_daily WHERE time < NOW() - INTERVAL ''%s days''',
            retention_days_config
        );
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$function$;

-- ============================================================================
-- A. Cleanup-Funktion für service_health_history
-- ============================================================================
-- Tabelle ist NICHT zeitserien-getiered (es gibt nur die eine Tabelle).
-- Filterspalte ist 'checked_at' (nicht 'time'/'timestamp').

CREATE OR REPLACE FUNCTION public.cleanup_service_health_history()
RETURNS TABLE(rows_deleted integer, time_taken interval)
LANGUAGE plpgsql
AS $function$
DECLARE
    start_time TIMESTAMP;
    rows_removed INTEGER := 0;
    is_dry_run BOOLEAN;
    retention_days_config INTEGER;
BEGIN
    SELECT COALESCE(dry_run, false) INTO is_dry_run
    FROM data_retention_config WHERE enabled = true
    ORDER BY created_at DESC LIMIT 1;

    SELECT drp.retention_days INTO retention_days_config
    FROM data_retention_policies drp
    WHERE drp.table_name = 'service_health_history' AND drp.enabled = true
    LIMIT 1;

    IF is_dry_run IS NULL THEN is_dry_run := false; END IF;
    IF retention_days_config IS NULL THEN retention_days_config := 90; END IF;

    start_time := clock_timestamp();

    IF is_dry_run THEN
        EXECUTE format(
            'SELECT COUNT(*) FROM service_health_history WHERE checked_at < NOW() - INTERVAL ''%s days''',
            retention_days_config
        ) INTO rows_removed;
    ELSE
        EXECUTE format(
            'DELETE FROM service_health_history WHERE checked_at < NOW() - INTERVAL ''%s days''',
            retention_days_config
        );
        GET DIAGNOSTICS rows_removed = ROW_COUNT;
    END IF;

    RETURN QUERY SELECT rows_removed, clock_timestamp() - start_time;
END;
$function$;

-- ============================================================================
-- B. WireGuard hourly -> daily Aggregation
-- ============================================================================
-- Schema und Spalten-Semantik gespiegelt aus aggregate_wireguard_5min_to_hourly:
--   rx_bytes / tx_bytes        -> MAX (kumulative Counter aus `wg show`)
--   rx_rate / tx_rate          -> AVG (Raten)
--   latency_ms                 -> AVG
--   last_handshake_seconds_ago -> MIN (kleinster = jüngster Handshake)
--   connected_peers/total_peers-> MAX
--   packet_loss_percent        -> MAX
--
-- Backfill-Fenster wie in aggregate_peer_traffic_metrics_hourly_to_daily:
-- COALESCE(MAX(time) AUS daily, sentinel) bis date_trunc('day', NOW()-1h).
-- Bei leerer daily-Tabelle (heute 0 rows) holt der erste Lauf 6 Monate
-- aufgestauter Hourly-Daten auf einen Schlag — eine geplante Backfill.

CREATE OR REPLACE FUNCTION public.aggregate_wireguard_hourly_to_daily()
RETURNS TABLE(rows_aggregated bigint, window_start timestamp without time zone, window_end timestamp without time zone, execution_time_ms double precision)
LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_end_time TIMESTAMP;
    v_rows BIGINT := 0;
    v_exec_start TIMESTAMP;
BEGIN
    v_exec_start := clock_timestamp();

    -- Rolling window: ab dem letzten Daily-Tag bis exklusiv heute.
    -- '-1 hour' Safety-Buffer damit kein laufender Tag berührt wird.
    SELECT COALESCE(MAX(time), '2025-01-01'::timestamp) INTO v_start_time
    FROM wireguard_metrics_daily;
    v_end_time := date_trunc('day', NOW() - INTERVAL '1 hour');

    -- Nichts zu tun wenn schon bis heute aggregiert.
    IF v_start_time::date >= v_end_time::date THEN
        RETURN QUERY SELECT 0::BIGINT, v_start_time, v_end_time, 0.0::FLOAT;
        RETURN;
    END IF;

    INSERT INTO wireguard_metrics_daily (
        time,
        agent_id,
        interface_name,
        peer_public_key,
        rx_bytes,
        tx_bytes,
        rx_rate_bytes_per_sec,
        tx_rate_bytes_per_sec,
        latency_ms,
        last_handshake_seconds_ago,
        connected_peers,
        total_peers,
        packet_loss_percent
    )
    SELECT
        date_trunc('day', time) AS time,
        agent_id,
        interface_name,
        peer_public_key,
        MAX(rx_bytes)                          AS rx_bytes,
        MAX(tx_bytes)                          AS tx_bytes,
        AVG(rx_rate_bytes_per_sec)::BIGINT     AS rx_rate_bytes_per_sec,
        AVG(tx_rate_bytes_per_sec)::BIGINT     AS tx_rate_bytes_per_sec,
        AVG(latency_ms)                        AS latency_ms,
        MIN(last_handshake_seconds_ago)        AS last_handshake_seconds_ago,
        MAX(connected_peers)                   AS connected_peers,
        MAX(total_peers)                       AS total_peers,
        MAX(packet_loss_percent)               AS packet_loss_percent
    FROM wireguard_metrics_hourly
    WHERE time >= v_start_time
      AND time < v_end_time + INTERVAL '1 day'
    GROUP BY date_trunc('day', time), agent_id, interface_name, peer_public_key
    ON CONFLICT (time, agent_id, interface_name, peer_public_key)
    DO UPDATE SET
        rx_bytes                   = EXCLUDED.rx_bytes,
        tx_bytes                   = EXCLUDED.tx_bytes,
        rx_rate_bytes_per_sec      = EXCLUDED.rx_rate_bytes_per_sec,
        tx_rate_bytes_per_sec      = EXCLUDED.tx_rate_bytes_per_sec,
        latency_ms                 = EXCLUDED.latency_ms,
        last_handshake_seconds_ago = EXCLUDED.last_handshake_seconds_ago,
        connected_peers            = EXCLUDED.connected_peers,
        total_peers                = EXCLUDED.total_peers,
        packet_loss_percent        = EXCLUDED.packet_loss_percent;

    GET DIAGNOSTICS v_rows = ROW_COUNT;

    RETURN QUERY SELECT v_rows, v_start_time, v_end_time,
        (EXTRACT(EPOCH FROM (clock_timestamp() - v_exec_start)) * 1000)::FLOAT;
END;
$function$;

-- ============================================================================
-- B. System Metrics hourly -> daily Aggregation
-- ============================================================================
-- Schema und Spalten-Semantik gespiegelt aus aggregate_system_5min_to_hourly:
--   cpu_usage_percent / memory_used_percent / load_avg_* -> AVG (Gauges)
--   memory_used_bytes / network_active_connections / processes -> AVG (Gauges)
--   cpu_cores / memory_total/available / network_total_rx/tx / uptime -> MAX
--   text/varchar Identitäts-Felder (os_name, kernel_version etc.) -> MODE
--     (häufigster Wert im Tag — Agent-Identität wechselt typisch nicht)
--
-- Daily-Backfill startet bei MAX(time) der daily-Tabelle (heute
-- 2025-12-07) — die ersten 5.5 Monate hourly werden im ersten Lauf
-- nachgeholt.

CREATE OR REPLACE FUNCTION public.aggregate_system_hourly_to_daily()
RETURNS TABLE(rows_aggregated bigint, window_start timestamp without time zone, window_end timestamp without time zone, execution_time_ms double precision)
LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_end_time TIMESTAMP;
    v_rows BIGINT := 0;
    v_exec_start TIMESTAMP;
BEGIN
    v_exec_start := clock_timestamp();

    SELECT COALESCE(MAX(time), '2025-01-01'::timestamp) INTO v_start_time
    FROM system_metrics_daily;
    v_end_time := date_trunc('day', NOW() - INTERVAL '1 hour');

    IF v_start_time::date >= v_end_time::date THEN
        RETURN QUERY SELECT 0::BIGINT, v_start_time, v_end_time, 0.0::FLOAT;
        RETURN;
    END IF;

    INSERT INTO system_metrics_daily (
        time, agent_id,
        cpu_usage_percent, cpu_cores,
        memory_total_bytes, memory_used_bytes, memory_available_bytes, memory_used_percent,
        network_total_rx_bytes, network_total_tx_bytes, network_active_connections, network_interfaces_count,
        vpn_active_connections, vpn_total_peers, vpn_interfaces_count,
        system_uptime_seconds, system_load_avg_1m, system_load_avg_5m, system_load_avg_15m, system_processes,
        system_os_name, system_os_version, system_kernel_version, system_architecture,
        system_cpu_model, system_cpu_cores_physical, system_cpu_threads_logical, system_primary_interface,
        system_root_disk_usage_gb, system_root_disk_total_gb
    )
    SELECT
        date_trunc('day', time) AS time,
        agent_id,
        AVG(cpu_usage_percent)                                    AS cpu_usage_percent,
        MAX(cpu_cores)                                            AS cpu_cores,
        MAX(memory_total_bytes)                                   AS memory_total_bytes,
        AVG(memory_used_bytes)::BIGINT                            AS memory_used_bytes,
        MAX(memory_available_bytes)                               AS memory_available_bytes,
        AVG(memory_used_percent)                                  AS memory_used_percent,
        MAX(network_total_rx_bytes)                               AS network_total_rx_bytes,
        MAX(network_total_tx_bytes)                               AS network_total_tx_bytes,
        AVG(network_active_connections)::INTEGER                  AS network_active_connections,
        MAX(network_interfaces_count)                             AS network_interfaces_count,
        AVG(vpn_active_connections)::INTEGER                      AS vpn_active_connections,
        MAX(vpn_total_peers)                                      AS vpn_total_peers,
        MAX(vpn_interfaces_count)                                 AS vpn_interfaces_count,
        MAX(system_uptime_seconds)                                AS system_uptime_seconds,
        AVG(system_load_avg_1m)                                   AS system_load_avg_1m,
        AVG(system_load_avg_5m)                                   AS system_load_avg_5m,
        AVG(system_load_avg_15m)                                  AS system_load_avg_15m,
        AVG(system_processes)::INTEGER                            AS system_processes,
        MODE() WITHIN GROUP (ORDER BY system_os_name)             AS system_os_name,
        MODE() WITHIN GROUP (ORDER BY system_os_version)          AS system_os_version,
        MODE() WITHIN GROUP (ORDER BY system_kernel_version)      AS system_kernel_version,
        MODE() WITHIN GROUP (ORDER BY system_architecture)        AS system_architecture,
        MODE() WITHIN GROUP (ORDER BY system_cpu_model)           AS system_cpu_model,
        MAX(system_cpu_cores_physical)                            AS system_cpu_cores_physical,
        MAX(system_cpu_threads_logical)                           AS system_cpu_threads_logical,
        MODE() WITHIN GROUP (ORDER BY system_primary_interface)   AS system_primary_interface,
        AVG(system_root_disk_usage_gb)                            AS system_root_disk_usage_gb,
        MAX(system_root_disk_total_gb)                            AS system_root_disk_total_gb
    FROM system_metrics_hourly
    WHERE time >= v_start_time
      AND time < v_end_time + INTERVAL '1 day'
    GROUP BY date_trunc('day', time), agent_id
    ON CONFLICT (time, agent_id) DO UPDATE SET
        cpu_usage_percent          = EXCLUDED.cpu_usage_percent,
        cpu_cores                  = EXCLUDED.cpu_cores,
        memory_total_bytes         = EXCLUDED.memory_total_bytes,
        memory_used_bytes          = EXCLUDED.memory_used_bytes,
        memory_available_bytes     = EXCLUDED.memory_available_bytes,
        memory_used_percent        = EXCLUDED.memory_used_percent,
        network_total_rx_bytes     = EXCLUDED.network_total_rx_bytes,
        network_total_tx_bytes     = EXCLUDED.network_total_tx_bytes,
        network_active_connections = EXCLUDED.network_active_connections,
        network_interfaces_count   = EXCLUDED.network_interfaces_count,
        vpn_active_connections     = EXCLUDED.vpn_active_connections,
        vpn_total_peers            = EXCLUDED.vpn_total_peers,
        vpn_interfaces_count       = EXCLUDED.vpn_interfaces_count,
        system_uptime_seconds      = EXCLUDED.system_uptime_seconds,
        system_load_avg_1m         = EXCLUDED.system_load_avg_1m,
        system_load_avg_5m         = EXCLUDED.system_load_avg_5m,
        system_load_avg_15m        = EXCLUDED.system_load_avg_15m,
        system_processes           = EXCLUDED.system_processes,
        system_os_name             = EXCLUDED.system_os_name,
        system_os_version          = EXCLUDED.system_os_version,
        system_kernel_version      = EXCLUDED.system_kernel_version,
        system_architecture        = EXCLUDED.system_architecture,
        system_cpu_model           = EXCLUDED.system_cpu_model,
        system_cpu_cores_physical  = EXCLUDED.system_cpu_cores_physical,
        system_cpu_threads_logical = EXCLUDED.system_cpu_threads_logical,
        system_primary_interface   = EXCLUDED.system_primary_interface,
        system_root_disk_usage_gb  = EXCLUDED.system_root_disk_usage_gb,
        system_root_disk_total_gb  = EXCLUDED.system_root_disk_total_gb;

    GET DIAGNOSTICS v_rows = ROW_COUNT;

    RETURN QUERY SELECT v_rows, v_start_time, v_end_time,
        (EXTRACT(EPOCH FROM (clock_timestamp() - v_exec_start)) * 1000)::FLOAT;
END;
$function$;

-- ============================================================================
-- B. CrowdSec Metrics hourly -> daily Aggregation
-- ============================================================================
-- Spalten-Semantik gespiegelt aus aggregate_crowdsec_metrics_5min_to_hourly:
--   Counter (decisions, scenarios, ipset_size) -> AVG (gerundet auf INTEGER)
--   Boolean+Identitäts-Felder (bouncer_*, service_running) -> MODE
--   JSONB-Listen (collections_list, scenarios_list) -> letzter Eintrag
--     im Fenster (array_agg ORDER BY time DESC)[1]
--
-- Backfill: ältester Hourly-Eintrag 2025-10-09; daily-Tabelle stehengeblieben
-- bei 2025-12-07. Erste Ausführung holt ~5.5 Monate hourly nach.

CREATE OR REPLACE FUNCTION public.aggregate_crowdsec_metrics_hourly_to_daily()
RETURNS TABLE(rows_aggregated bigint, window_start timestamp without time zone, window_end timestamp without time zone, execution_time_ms double precision)
LANGUAGE plpgsql
AS $function$
DECLARE
    v_start_time TIMESTAMP;
    v_end_time TIMESTAMP;
    v_rows BIGINT := 0;
    v_exec_start TIMESTAMP;
BEGIN
    v_exec_start := clock_timestamp();

    SELECT COALESCE(MAX(time), '2025-01-01'::timestamp) INTO v_start_time
    FROM crowdsec_metrics_daily;
    v_end_time := date_trunc('day', NOW() - INTERVAL '1 hour');

    IF v_start_time::date >= v_end_time::date THEN
        RETURN QUERY SELECT 0::BIGINT, v_start_time, v_end_time, 0.0::FLOAT;
        RETURN;
    END IF;

    INSERT INTO crowdsec_metrics_daily (
        time, agent_id,
        total_decisions, active_bans, active_captchas, active_throttles,
        crowdsec_decisions, manual_decisions, capi_decisions, list_decisions,
        ssh_bruteforce, http_scan, http_exploit, other_scenarios,
        ipset_size_v4, ipset_size_v6,
        bouncer_installed, bouncer_mode, service_running,
        collections_count, scenarios_count,
        collections_list, scenarios_list
    )
    SELECT
        date_trunc('day', time) AS time,
        agent_id,
        ROUND(AVG(total_decisions))::INTEGER     AS total_decisions,
        ROUND(AVG(active_bans))::INTEGER         AS active_bans,
        ROUND(AVG(active_captchas))::INTEGER     AS active_captchas,
        ROUND(AVG(active_throttles))::INTEGER    AS active_throttles,
        ROUND(AVG(crowdsec_decisions))::INTEGER  AS crowdsec_decisions,
        ROUND(AVG(manual_decisions))::INTEGER    AS manual_decisions,
        ROUND(AVG(capi_decisions))::INTEGER      AS capi_decisions,
        ROUND(AVG(list_decisions))::INTEGER      AS list_decisions,
        ROUND(AVG(ssh_bruteforce))::INTEGER      AS ssh_bruteforce,
        ROUND(AVG(http_scan))::INTEGER           AS http_scan,
        ROUND(AVG(http_exploit))::INTEGER        AS http_exploit,
        ROUND(AVG(other_scenarios))::INTEGER     AS other_scenarios,
        ROUND(AVG(ipset_size_v4))::INTEGER       AS ipset_size_v4,
        ROUND(AVG(ipset_size_v6))::INTEGER       AS ipset_size_v6,
        MODE() WITHIN GROUP (ORDER BY bouncer_installed) AS bouncer_installed,
        MODE() WITHIN GROUP (ORDER BY bouncer_mode)      AS bouncer_mode,
        MODE() WITHIN GROUP (ORDER BY service_running)   AS service_running,
        ROUND(AVG(collections_count))::INTEGER   AS collections_count,
        ROUND(AVG(scenarios_count))::INTEGER     AS scenarios_count,
        (array_agg(collections_list ORDER BY time DESC))[1] AS collections_list,
        (array_agg(scenarios_list   ORDER BY time DESC))[1] AS scenarios_list
    FROM crowdsec_metrics_hourly
    WHERE time >= v_start_time
      AND time < v_end_time + INTERVAL '1 day'
    GROUP BY date_trunc('day', time), agent_id
    ON CONFLICT (time, agent_id) DO UPDATE SET
        total_decisions    = EXCLUDED.total_decisions,
        active_bans        = EXCLUDED.active_bans,
        active_captchas    = EXCLUDED.active_captchas,
        active_throttles   = EXCLUDED.active_throttles,
        crowdsec_decisions = EXCLUDED.crowdsec_decisions,
        manual_decisions   = EXCLUDED.manual_decisions,
        capi_decisions     = EXCLUDED.capi_decisions,
        list_decisions     = EXCLUDED.list_decisions,
        ssh_bruteforce     = EXCLUDED.ssh_bruteforce,
        http_scan          = EXCLUDED.http_scan,
        http_exploit       = EXCLUDED.http_exploit,
        other_scenarios    = EXCLUDED.other_scenarios,
        ipset_size_v4      = EXCLUDED.ipset_size_v4,
        ipset_size_v6      = EXCLUDED.ipset_size_v6,
        bouncer_installed  = EXCLUDED.bouncer_installed,
        bouncer_mode       = EXCLUDED.bouncer_mode,
        service_running    = EXCLUDED.service_running,
        collections_count  = EXCLUDED.collections_count,
        scenarios_count    = EXCLUDED.scenarios_count,
        collections_list   = EXCLUDED.collections_list,
        scenarios_list     = EXCLUDED.scenarios_list;

    GET DIAGNOSTICS v_rows = ROW_COUNT;

    RETURN QUERY SELECT v_rows, v_start_time, v_end_time,
        (EXTRACT(EPOCH FROM (clock_timestamp() - v_exec_start)) * 1000)::FLOAT;
END;
$function$;

COMMIT;

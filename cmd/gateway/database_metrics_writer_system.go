package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/lib/pq"
)

// execMetricsChunkNoSync runs a single metrics INSERT in its own transaction with
// synchronous_commit disabled. SET LOCAL is transaction-scoped, so the async-commit
// setting can never leak onto other queries that share the connection pool.
// Used for the loss-tolerant metrics write path where a lost tail of rows after a
// crash is acceptable in exchange for far cheaper commits.
func (dmw *DatabaseMetricsWriter) execMetricsChunkNoSync(ctx context.Context, query string, args []interface{}) error {
	_, err := dmw.execMetricsChunkNoSyncRows(ctx, query, args)
	return err
}

// execMetricsChunkNoSyncRows is execMetricsChunkNoSync plus the row count the
// database actually accepted. It exists so a metrics INSERT that succeeds while
// writing NOTHING (every row absorbed by ON CONFLICT DO NOTHING) can be told apart
// from a real write instead of looking identical to one. It returns -1 when the
// driver does not report RowsAffected, so callers can distinguish "no rows" from
// "not measurable". The transaction semantics (own transaction, SET LOCAL
// synchronous_commit = off) are unchanged.
func (dmw *DatabaseMetricsWriter) execMetricsChunkNoSyncRows(ctx context.Context, query string, args []interface{}) (int64, error) {
	db := dmw.connectionPool.GetDB()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }() // ErrTxDone after Commit is discarded
	if _, err := tx.ExecContext(ctx, "SET LOCAL synchronous_commit = off"); err != nil {
		return 0, err
	}
	res, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	affected, affErr := res.RowsAffected() // read before Commit: the result belongs to the tx
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	if affErr != nil {
		return -1, nil // committed; the driver just cannot tell us how many rows
	}
	return affected, nil
}

// metricsRowPlaceholders builds a "($1, $2, ...), ($n, ...), ..." VALUES clause for
// a multi-row INSERT of numRows rows with numCols columns each, numbering the bind
// parameters sequentially from $1. Mirrors the placeholder builder used by the
// CrowdSec batch upsert.
func metricsRowPlaceholders(numRows, numCols int) string {
	var sb strings.Builder
	idx := 1
	for r := 0; r < numRows; r++ {
		if r > 0 {
			sb.WriteString(", ")
		}
		sb.WriteByte('(')
		for c := 0; c < numCols; c++ {
			if c > 0 {
				sb.WriteString(", ")
			}
			sb.WriteByte('$')
			sb.WriteString(strconv.Itoa(idx))
			idx++
		}
		sb.WriteByte(')')
	}
	return sb.String()
}

// networkMetricRow is one prepared network_metrics_timeseries row. The legacy
// flat path and the nested per-interface path extract DIFFERENT source fields, so
// each branch fills this struct with its own extraction before the shared batch
// insert runs.
type networkMetricRow struct {
	ts                  time.Time
	interfaceName       string
	rxBytes             int64
	txBytes             int64
	rxPackets           int64
	txPackets           int64
	interfaceStatus     string
	interfaceSpeedMbps  int
	systemUptimeSeconds int
}

// WriteNetworkMetrics writes network metrics to network_metrics_timeseries table.
// Rows are collected across all messages, deduplicated by the conflict key, then
// written as chunked multi-row INSERTs under synchronous_commit=off (loss-tolerant).
func (dmw *DatabaseMetricsWriter) WriteNetworkMetrics(agentID string, metrics []GatewayMessage) error {
	if len(metrics) == 0 {
		return nil
	}

	var rows []networkMetricRow

	for _, metric := range metrics {
		// Handle both legacy "network" type and new "agent_metrics" with nested network data
		var networkInterfaces []interface{}

		switch metric.Data["metric_type"] {
		case "network":
			// Legacy flat structure - single interface (branch-specific extraction)
			rows = append(rows, networkMetricRow{
				ts:                  metric.Timestamp,
				interfaceName:       services.GetDBStringValue(metric.Data, "interface_name", "unknown"),
				rxBytes:             services.GetDBInt64Value(metric.Data, "bytes_received", 0),
				txBytes:             services.GetDBInt64Value(metric.Data, "bytes_sent", 0),
				rxPackets:           services.GetDBInt64Value(metric.Data, "packets_received", 0),
				txPackets:           services.GetDBInt64Value(metric.Data, "packets_sent", 0),
				interfaceStatus:     services.GetDBStringValue(metric.Data, "interface_status", "unknown"),
				interfaceSpeedMbps:  services.GetDBIntValue(metric.Data, "interface_speed_mbps", 0),
				systemUptimeSeconds: services.GetDBIntValue(metric.Data, "system_uptime_seconds", 0),
			})
			continue
		case "agent_metrics":
			// New nested structure - extract network interfaces array
			if netRaw, ok := metric.Data["network"].(map[string]interface{}); ok {
				if ifacesRaw, ifacesOk := netRaw["interfaces"].([]interface{}); ifacesOk {
					networkInterfaces = ifacesRaw
				} else {
					continue // No network interfaces in this message
				}
			} else {
				continue // No network data in this message
			}
		default:
			continue // Not a network metric
		}

		// Process each network interface (branch-specific extraction)
		for _, ifaceRaw := range networkInterfaces {
			ifaceData, ok := ifaceRaw.(map[string]interface{})
			if !ok {
				continue
			}

			rows = append(rows, networkMetricRow{
				ts:                 metric.Timestamp,
				interfaceName:      services.GetDBStringValue(ifaceData, "name", "unknown"),
				rxBytes:            services.GetDBInt64Value(ifaceData, "bytes_received", 0),
				txBytes:            services.GetDBInt64Value(ifaceData, "bytes_sent", 0),
				rxPackets:          services.GetDBInt64Value(ifaceData, "packets_received", 0),
				txPackets:          services.GetDBInt64Value(ifaceData, "packets_sent", 0),
				interfaceStatus:    services.GetInterfaceStatusFromBool(ifaceData, "is_up", "unknown"),
				interfaceSpeedMbps: services.GetDBIntValue(ifaceData, "speed_mbps", 0),
				// system_uptime_seconds not available in new format
				systemUptimeSeconds: 0,
			})
		}
	}

	// Deduplicate by (time, agent_id, interface_name) BEFORE building VALUES so the
	// multi-row INSERT never presents two rows that collide on the conflict target
	// (agent_id is constant per call). First occurrence wins, mirroring
	// ON CONFLICT DO NOTHING.
	seen := make(map[string]struct{}, len(rows))
	deduped := rows[:0:0]
	for _, r := range rows {
		key := strconv.FormatInt(r.ts.UnixNano(), 10) + "|" + r.interfaceName
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		deduped = append(deduped, r)
	}

	return dmw.flushNetworkRows(agentID, deduped)
}

// flushNetworkRows writes network rows as chunked multi-row INSERTs. On a chunk
// error it falls back to per-row inserts (each carrying the same ON CONFLICT
// clause) so one bad row cannot drop the whole flush. All rows are attempted
// (loss-tolerant); a persistent per-row failure is logged and surfaced as the
// returned error so the batcher's error accounting still reflects a dead DB.
func (dmw *DatabaseMetricsWriter) flushNetworkRows(agentID string, rows []networkMetricRow) error {
	const chunkSize = 1500
	ctx := context.Background()
	var lastErr error
	for i := 0; i < len(rows); i += chunkSize {
		end := i + chunkSize
		if end > len(rows) {
			end = len(rows)
		}
		chunk := rows[i:end]
		query, args := buildNetworkInsert(agentID, chunk)
		if err := dmw.execMetricsChunkNoSync(ctx, query, args); err != nil {
			// Fall back to per-row inserts for this chunk.
			for _, r := range chunk {
				q, a := buildNetworkInsert(agentID, []networkMetricRow{r})
				if ferr := dmw.execMetricsChunkNoSync(ctx, q, a); ferr != nil {
					logger.Warning("[Metrics] network row insert failed (agent %s, iface %s): %v", agentID, r.interfaceName, ferr)
					lastErr = ferr
				}
			}
		}
	}
	return lastErr
}

const networkMetricsColumns = 10

func buildNetworkInsert(agentID string, chunk []networkMetricRow) (string, []interface{}) {
	args := make([]interface{}, 0, len(chunk)*networkMetricsColumns)
	for _, r := range chunk {
		args = append(args,
			r.ts, agentID, r.interfaceName, r.rxBytes, r.txBytes,
			r.rxPackets, r.txPackets, r.interfaceStatus,
			r.interfaceSpeedMbps, r.systemUptimeSeconds)
	}
	query := `
		INSERT INTO network_metrics_timeseries (
			time, agent_id, interface_name, rx_bytes, tx_bytes,
			rx_packets, tx_packets, interface_status,
			interface_speed_mbps, system_uptime_seconds
		) VALUES ` + metricsRowPlaceholders(len(chunk), networkMetricsColumns) + `
		ON CONFLICT (time, agent_id, interface_name) DO NOTHING`
	return query, args
}

// systemMetricRow is one prepared system_metrics_timeseries row (all 29 value
// columns beyond time+agent_id), captured after the per-row memory clamp and the
// VPN-summary extraction have run.
type systemMetricRow struct {
	ts                     time.Time
	cpuUsagePercent        float64
	cpuCores               int
	memoryTotalBytes       int64
	memoryUsedBytes        int64
	memoryAvailableBytes   int64
	memoryUsedPercent      float64
	networkTotalRxBytes    int64
	networkTotalTxBytes    int64
	networkActiveConns     int
	networkInterfacesCount int
	vpnActiveConnections   int
	vpnTotalPeers          int
	vpnInterfacesCount     int
	systemUptimeSeconds    int
	systemLoadAvg1m        float64
	systemLoadAvg5m        float64
	systemLoadAvg15m       float64
	systemProcesses        int
	systemOSName           string
	systemOSVersion        string
	systemKernelVersion    string
	systemArchitecture     string
	systemCPUModel         string
	systemCPUCoresPhysical int
	systemCPUThreads       int
	systemPrimaryInterface string
	systemRootDiskUsageGB  float64
	systemRootDiskTotalGB  float64
	systemDiskUsagePercent float64
}

// WriteSystemMetrics writes system metrics to system_metrics_timeseries table.
// Rows are collected, deduplicated by (time, agent_id), then written as chunked
// multi-row INSERTs under synchronous_commit=off (loss-tolerant).
func (dmw *DatabaseMetricsWriter) WriteSystemMetrics(agentID string, metrics []GatewayMessage) error {
	if len(metrics) == 0 {
		return nil
	}

	var rows []systemMetricRow

	for _, metric := range metrics {
		// Handle both legacy "system" type and new "agent_metrics" with nested system data
		var systemData map[string]interface{}

		switch metric.Data["metric_type"] {
		case "system":
			// Legacy flat structure
			systemData = metric.Data
		case "agent_metrics":
			// New nested structure - extract system data
			if sysRaw, ok := metric.Data["system"].(map[string]interface{}); ok {
				systemData = sysRaw
			} else {
				continue // No system data in this message
			}
		default:
			continue // Not a system metric
		}

		// Extract VPN summary data for VPN fields
		var vpnActivePeers, vpnTotalPeers, vpnInterfaceCount int
		if vpnRaw, ok := metric.Data["vpn"].(map[string]interface{}); ok {
			if summaryRaw, summaryOk := vpnRaw["summary"].(map[string]interface{}); summaryOk {
				vpnActivePeers = services.GetDBIntValue(summaryRaw, "connected_peers", 0)
				vpnTotalPeers = services.GetDBIntValue(summaryRaw, "total_peers", 0)
			}
			if interfacesRaw, interfacesOk := vpnRaw["interfaces"].([]interface{}); interfacesOk {
				vpnInterfaceCount = len(interfacesRaw)
			}
		}

		// Validate and sanitize memory_used_percent to prevent invalid display values
		memoryUsedPercent := services.GetDBFloat64Value(systemData, "memory_usage", 0.0)
		// If memory_usage looks like bytes instead of percent (> 100), calculate from bytes
		if memoryUsedPercent > 100 {
			memoryTotal := services.GetDBInt64Value(systemData, "memory_total", 0)
			memoryUsed := services.GetDBInt64Value(systemData, "memory_used", 0)
			if memoryTotal > 0 {
				memoryUsedPercent = (float64(memoryUsed) / float64(memoryTotal)) * 100.0
			} else {
				memoryUsedPercent = 0.0
			}
		}
		// Clamp to valid range [0, 100]
		if memoryUsedPercent < 0 {
			memoryUsedPercent = 0.0
		} else if memoryUsedPercent > 100 {
			memoryUsedPercent = 100.0
		}

		rows = append(rows, systemMetricRow{
			ts:                     metric.Timestamp,
			cpuUsagePercent:        services.GetDBFloat64Value(systemData, "cpu_usage", 0.0),
			cpuCores:               services.GetDBIntValue(systemData, "cpu_cores", 0),
			memoryTotalBytes:       services.GetDBInt64Value(systemData, "memory_total", 0),
			memoryUsedBytes:        services.GetDBInt64Value(systemData, "memory_used", 0),
			memoryAvailableBytes:   services.GetDBInt64Value(systemData, "memory_available", 0),
			memoryUsedPercent:      memoryUsedPercent,
			networkTotalRxBytes:    services.GetDBInt64Value(systemData, "network_total_rx_bytes", 0),
			networkTotalTxBytes:    services.GetDBInt64Value(systemData, "network_total_tx_bytes", 0),
			networkActiveConns:     services.GetDBIntValue(systemData, "network_active_connections", 0),
			networkInterfacesCount: services.GetDBIntValue(systemData, "network_interfaces_count", 0),
			vpnActiveConnections:   vpnActivePeers,
			vpnTotalPeers:          vpnTotalPeers,
			vpnInterfacesCount:     vpnInterfaceCount,
			systemUptimeSeconds:    services.GetDBIntValue(systemData, "uptime_seconds", 0),
			systemLoadAvg1m:        services.GetDBFloat64Value(systemData, "load_avg_1m", 0.0),
			systemLoadAvg5m:        services.GetDBFloat64Value(systemData, "load_avg_5m", 0.0),
			systemLoadAvg15m:       services.GetDBFloat64Value(systemData, "load_avg_15m", 0.0),
			systemProcesses:        services.GetDBIntValue(systemData, "process_count", 0),
			systemOSName:           services.GetDBStringValue(systemData, "os_name", ""),
			systemOSVersion:        services.GetDBStringValue(systemData, "os_version", ""),
			systemKernelVersion:    services.GetDBStringValue(systemData, "kernel_version", ""),
			systemArchitecture:     services.GetDBStringValue(systemData, "architecture", ""),
			systemCPUModel:         services.GetDBStringValue(systemData, "cpu_model", ""),
			systemCPUCoresPhysical: services.GetDBIntValue(systemData, "cpu_cores", 0),
			systemCPUThreads:       services.GetDBIntValue(systemData, "cpu_threads", 0),
			systemPrimaryInterface: services.GetDBStringValue(systemData, "primary_interface", ""),
			systemRootDiskUsageGB:  services.GetDBFloat64Value(systemData, "root_disk_usage_gb", 0.0),
			systemRootDiskTotalGB:  services.GetDBFloat64Value(systemData, "root_disk_total_gb", 0.0),
			systemDiskUsagePercent: services.GetDBFloat64Value(systemData, "disk_usage", 0.0),
		})
	}

	// Deduplicate by (time, agent_id) BEFORE building VALUES (agent_id constant per
	// call). First occurrence wins, mirroring ON CONFLICT DO NOTHING.
	seen := make(map[int64]struct{}, len(rows))
	deduped := rows[:0:0]
	for _, r := range rows {
		key := r.ts.UnixNano()
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		deduped = append(deduped, r)
	}

	return dmw.flushSystemRows(agentID, deduped)
}

// flushSystemRows writes system rows as chunked multi-row INSERTs. On a chunk
// error it falls back to per-row inserts (each carrying the same ON CONFLICT
// clause) so one bad row cannot drop the whole flush. 31 cols x 1500 = 46500
// bind params, comfortably under PostgreSQL's 65535 limit. All rows are
// attempted (loss-tolerant); a persistent per-row failure is logged and
// surfaced as the returned error.
func (dmw *DatabaseMetricsWriter) flushSystemRows(agentID string, rows []systemMetricRow) error {
	const chunkSize = 1500
	ctx := context.Background()
	var lastErr error
	for i := 0; i < len(rows); i += chunkSize {
		end := i + chunkSize
		if end > len(rows) {
			end = len(rows)
		}
		chunk := rows[i:end]
		query, args := buildSystemInsert(agentID, chunk)
		if err := dmw.execMetricsChunkNoSync(ctx, query, args); err != nil {
			for _, r := range chunk {
				q, a := buildSystemInsert(agentID, []systemMetricRow{r})
				if ferr := dmw.execMetricsChunkNoSync(ctx, q, a); ferr != nil {
					logger.Warning("[Metrics] system row insert failed (agent %s): %v", agentID, ferr)
					lastErr = ferr
				}
			}
		}
	}
	return lastErr
}

const systemMetricsColumns = 31

func buildSystemInsert(agentID string, chunk []systemMetricRow) (string, []interface{}) {
	args := make([]interface{}, 0, len(chunk)*systemMetricsColumns)
	for _, r := range chunk {
		args = append(args,
			r.ts, agentID,
			r.cpuUsagePercent, r.cpuCores,
			r.memoryTotalBytes, r.memoryUsedBytes, r.memoryAvailableBytes, r.memoryUsedPercent,
			r.networkTotalRxBytes, r.networkTotalTxBytes, r.networkActiveConns, r.networkInterfacesCount,
			r.vpnActiveConnections, r.vpnTotalPeers, r.vpnInterfacesCount,
			r.systemUptimeSeconds, r.systemLoadAvg1m, r.systemLoadAvg5m, r.systemLoadAvg15m, r.systemProcesses,
			r.systemOSName, r.systemOSVersion, r.systemKernelVersion, r.systemArchitecture,
			r.systemCPUModel, r.systemCPUCoresPhysical, r.systemCPUThreads,
			r.systemPrimaryInterface, r.systemRootDiskUsageGB, r.systemRootDiskTotalGB,
			r.systemDiskUsagePercent)
	}
	query := `
		INSERT INTO system_metrics_timeseries (
			time, agent_id, cpu_usage_percent, cpu_cores,
			memory_total_bytes, memory_used_bytes, memory_available_bytes, memory_used_percent,
			network_total_rx_bytes, network_total_tx_bytes, network_active_connections, network_interfaces_count,
			vpn_active_connections, vpn_total_peers, vpn_interfaces_count,
			system_uptime_seconds, system_load_avg_1m, system_load_avg_5m, system_load_avg_15m, system_processes,
			system_os_name, system_os_version, system_kernel_version, system_architecture,
			system_cpu_model, system_cpu_cores_physical, system_cpu_threads_logical,
			system_primary_interface, system_root_disk_usage_gb, system_root_disk_total_gb,
			system_disk_usage_percent
		) VALUES ` + metricsRowPlaceholders(len(chunk), systemMetricsColumns) + `
		ON CONFLICT (time, agent_id) DO NOTHING`
	return query, args
}

// WriteHealthStatus writes agent health status to agent_health_status table
func (dmw *DatabaseMetricsWriter) WriteHealthStatus(agentID string, metrics []GatewayMessage) error {
	if len(metrics) == 0 {
		return nil
	}

	for _, metric := range metrics {
		if metric.Data["metric_type"] != "health_status" {
			continue
		}

		// Extract unhealthy services array
		var unhealthyServices []string
		if unhealthyRaw, ok := metric.Data["unhealthy_services"].([]interface{}); ok {
			for _, service := range unhealthyRaw {
				if serviceStr, ok := service.(string); ok {
					unhealthyServices = append(unhealthyServices, serviceStr)
				}
			}
		}

		// Convert unhealthy services to PostgreSQL array format
		var unhealthyServicesArray interface{}
		if len(unhealthyServices) > 0 {
			unhealthyServicesArray = unhealthyServices
		}

		// Single-row INSERT ... ON CONFLICT DO UPDATE, routed through
		// execMetricsChunkNoSync so it commits with synchronous_commit=off.
		query := `
			INSERT INTO agent_health_status (
				time, agent_id, healthy_services, total_services,
				health_percentage, deployment_state, unhealthy_services
			) VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (time, agent_id) DO UPDATE SET
				healthy_services = EXCLUDED.healthy_services,
				total_services = EXCLUDED.total_services,
				health_percentage = EXCLUDED.health_percentage,
				deployment_state = EXCLUDED.deployment_state,
				unhealthy_services = EXCLUDED.unhealthy_services
		`
		args := []interface{}{
			metric.Timestamp, agentID,
			services.GetDBIntValue(metric.Data, "healthy_services", 0),
			services.GetDBIntValue(metric.Data, "total_services", 0),
			services.GetDBFloat64Value(metric.Data, "health_percentage", 0.0),
			services.GetDBStringValue(metric.Data, "deployment_state", "unknown"),
			unhealthyServicesArray,
		}

		if err := dmw.execMetricsChunkNoSync(context.Background(), query, args); err != nil {
			return fmt.Errorf("failed to write health status metric: %w", err)
		}
	}

	return nil
}

// StoreAgentLog stores agent log messages
func (dmw *DatabaseMetricsWriter) StoreAgentLog(agentID string, level string, message string) error {
	query := `
		INSERT INTO agent_logs (timestamp, agent_id, level, message)
		VALUES (NOW(), $1, $2, $3)
	`
	_, err := dmw.connectionPool.GetDB().ExecContext(context.Background(), query, agentID, level, message)
	return err
}

// StorePeerTrafficMetrics stores peer traffic metrics for timestamp-based analysis
func (dmw *DatabaseMetricsWriter) StorePeerTrafficMetrics(
	agentID string,
	interfaceName string,
	peerPublicKey string,
	rxBytes int64,
	txBytes int64,
	connectedIP string,
	lastHandshake *time.Time,
	isConnected bool,
	timestamp time.Time,
) error {
	query := `
		INSERT INTO peer_traffic_metrics (
			agent_id, interface_name, peer_public_key, timestamp,
			rx_bytes, tx_bytes, connected_ip, last_handshake, is_connected
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	var connectedIPParam interface{}
	if connectedIP != "" {
		connectedIPParam = connectedIP
	}

	_, err := dmw.connectionPool.GetDB().ExecContext(context.Background(),
		query,
		agentID,
		interfaceName,
		peerPublicKey,
		timestamp,
		rxBytes,
		txBytes,
		connectedIPParam,
		lastHandshake,
		isConnected,
	)

	if err != nil {
		return fmt.Errorf("failed to store peer traffic metrics: %w", err)
	}

	// Route status updates through PeerStatusManager if available
	if dmw.peerStatusManager != nil {
		if err := dmw.storePeerCounters(agentID, []PeerTrafficData{{
			InterfaceName: interfaceName, PeerPublicKey: peerPublicKey, RxBytes: rxBytes, TxBytes: txBytes,
		}}); err != nil {
			return fmt.Errorf("failed to store peer counters: %w", err)
		}
		// Overlay PROVIDER peers (VPN exit points) are skipped by interface.
		// Namespaced exits are reported as "<exit>@ns-<exit>"; they match no
		// interface row, so PeerStatusManager resolves no peer id for them and
		// writes nothing. The public key alone is not used: a site router may
		// share it between its site-to-site tunnel and the exits it serves.
		if !dmw.isOverlayInterface(interfaceName) {
			dmw.peerStatusManager.UpdatePeerStatus(
				SourceTrafficHandler,
				agentID,
				interfaceName,
				peerPublicKey,
				"",    // peerName not needed for non-overlay peers
				false, // isOverlay = false
				isConnected,
				"",  // Let PeerStatusManager calculate health
				nil, // No latency from traffic handler
				lastHandshake,
				true, // Traffic data is always "complete"
			)
		}
		// For overlay provider peers: skip PeerStatusManager, DirectHealthChecker handles health
	} else {
		// Fallback: Direct database update (legacy path)
		updatePeerQuery := `
			UPDATE wireguard_peers
			SET is_connected = $1,
				last_handshake = COALESCE($2, last_handshake),
				rx_bytes = $3,
				tx_bytes = $4,
				updated_at = NOW()
			WHERE public_key = $5
			AND interface_id IN (
				SELECT id FROM wireguard_interfaces WHERE interface_name = $6 AND agent_id = $7
			)
		`
		_, _ = dmw.connectionPool.GetDB().ExecContext(context.Background(),
			updatePeerQuery,
			isConnected,
			lastHandshake,
			rxBytes,
			txBytes,
			peerPublicKey,
			interfaceName,
			agentID,
		)
	}

	return nil
}

const peerTrafficColumns = 9

// StorePeerTrafficMetricsBatch stores many peer traffic metrics in chunked
// multi-row INSERTs (no ON CONFLICT: the table has a surrogate bigint PK and
// duplicates are allowed) under synchronous_commit=off. It then replays the same
// per-row status side effect StorePeerTrafficMetrics performs today.
func (dmw *DatabaseMetricsWriter) StorePeerTrafficMetricsBatch(agentID string, items []PeerTrafficData) error {
	if len(items) == 0 {
		return nil
	}

	const chunkSize = 1500
	ctx := context.Background()
	var lastErr error
	for i := 0; i < len(items); i += chunkSize {
		end := i + chunkSize
		if end > len(items) {
			end = len(items)
		}
		chunk := items[i:end]
		query, args := buildPeerTrafficInsert(agentID, chunk)
		if err := dmw.execMetricsChunkNoSync(ctx, query, args); err != nil {
			// Fall back to per-row inserts for this chunk so one bad row cannot
			// drop the whole flush.
			for _, item := range chunk {
				q, a := buildPeerTrafficInsert(agentID, []PeerTrafficData{item})
				if ferr := dmw.execMetricsChunkNoSync(ctx, q, a); ferr != nil {
					logger.Warning("[Metrics] peer traffic row insert failed (agent %s, peer %s): %v", agentID, item.PeerPublicKey, ferr)
					lastErr = ferr
				}
			}
		}
	}

	if dmw.peerStatusManager != nil {
		if err := dmw.storePeerCounters(agentID, items); err != nil {
			logger.Warning("[Metrics] peer counters not stored (agent %s): %v", agentID, err)
			lastErr = err
		}
	}

	// Per-row side effect, identical to StorePeerTrafficMetrics today.
	for _, item := range items {
		if dmw.peerStatusManager != nil {
			// Overlay PROVIDER peers are skipped by interface; see
			// StorePeerTrafficMetrics for why the public key is not used.
			if !dmw.isOverlayInterface(item.InterfaceName) {
				dmw.peerStatusManager.UpdatePeerStatus(
					SourceTrafficHandler,
					agentID,
					item.InterfaceName,
					item.PeerPublicKey,
					"",    // peerName not needed for non-overlay peers
					false, // isOverlay = false
					item.IsConnected,
					"",  // Let PeerStatusManager calculate health
					nil, // No latency from traffic handler
					item.LastHandshake,
					true, // Traffic data is always "complete"
				)
			}
			// For overlay provider peers: skip PeerStatusManager, DirectHealthChecker handles health
		} else {
			// Fallback: Direct database update (legacy path). Stays per-row on the
			// DEFAULT durable path (NOT via execMetricsChunkNoSync).
			updatePeerQuery := `
				UPDATE wireguard_peers
				SET is_connected = $1,
					last_handshake = COALESCE($2, last_handshake),
					rx_bytes = $3,
					tx_bytes = $4,
					updated_at = NOW()
				WHERE public_key = $5
				AND interface_id IN (
					SELECT id FROM wireguard_interfaces WHERE interface_name = $6 AND agent_id = $7
				)
			`
			_, _ = dmw.connectionPool.GetDB().ExecContext(context.Background(),
				updatePeerQuery,
				item.IsConnected,
				item.LastHandshake,
				item.RxBytes,
				item.TxBytes,
				item.PeerPublicKey,
				item.InterfaceName,
				agentID,
			)
		}
	}

	return lastErr
}

// storePeerCounters writes the measured byte counters to the peers themselves,
// where the client lists and detail pages read them. PeerStatusManager stores
// only the status; without this the counters stood still until the next change of
// a config file on the site. Peers locked by a running config sync are skipped:
// the sync writes the counters too, and the next measurement follows shortly.
//
// Every provider exit has its own interface on the site, named like the exit, but
// is stored as a peer of the provider interface: it is found by name and key.
func (dmw *DatabaseMetricsWriter) storePeerCounters(agentID string, items []PeerTrafficData) error {
	type key struct{ iface, peer string }
	at := make(map[key]int, len(items))
	var ifaces, peers []string
	var rx, tx []int64
	for _, item := range items {
		if dmw.isOverlayInterface(item.InterfaceName) {
			continue
		}
		k := key{item.InterfaceName, item.PeerPublicKey}
		if i, seen := at[k]; seen { // several measurements in one flush: the last one counts
			rx[i], tx[i] = item.RxBytes, item.TxBytes
			continue
		}
		at[k] = len(ifaces)
		ifaces, peers = append(ifaces, item.InterfaceName), append(peers, item.PeerPublicKey)
		rx, tx = append(rx, item.RxBytes), append(tx, item.TxBytes)
	}
	if len(ifaces) == 0 {
		return nil
	}
	return dmw.execMetricsChunkNoSync(context.Background(), `
		WITH measured AS (
			SELECT p.id, m.rx, m.tx
			FROM unnest($2::text[], $3::text[], $4::bigint[], $5::bigint[]) AS m(iface, peer, rx, tx)
			JOIN wireguard_interfaces i ON i.agent_id = $1
			JOIN wireguard_peers p ON p.interface_id = i.id AND p.public_key = m.peer
				AND (i.interface_name = m.iface
					OR (i.interface_role = 'overlay_providers' AND p.peer_name = m.iface))
			WHERE (p.rx_bytes, p.tx_bytes) IS DISTINCT FROM (m.rx, m.tx)
			ORDER BY p.id
			FOR UPDATE OF p SKIP LOCKED
		)
		UPDATE wireguard_peers p
		SET rx_bytes = measured.rx, tx_bytes = measured.tx
		FROM measured
		WHERE p.id = measured.id`,
		[]interface{}{agentID, pq.Array(ifaces), pq.Array(peers), pq.Array(rx), pq.Array(tx)})
}

func buildPeerTrafficInsert(agentID string, chunk []PeerTrafficData) (string, []interface{}) {
	args := make([]interface{}, 0, len(chunk)*peerTrafficColumns)
	for _, item := range chunk {
		var connectedIPParam interface{}
		if item.ConnectedIP != "" {
			connectedIPParam = item.ConnectedIP
		}
		args = append(args,
			agentID,
			item.InterfaceName,
			item.PeerPublicKey,
			item.Timestamp,
			item.RxBytes,
			item.TxBytes,
			connectedIPParam,
			item.LastHandshake,
			item.IsConnected,
		)
	}
	query := `
		INSERT INTO peer_traffic_metrics (
			agent_id, interface_name, peer_public_key, timestamp,
			rx_bytes, tx_bytes, connected_ip, last_handshake, is_connected
		) VALUES ` + metricsRowPlaceholders(len(chunk), peerTrafficColumns)
	return query, args
}

package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// Database metrics writing operations

// WireGuardMetricSnapshot stores previous metric values for rate calculation
type WireGuardMetricSnapshot struct {
	Timestamp time.Time
	RxBytes   int64
	TxBytes   int64
}

// ExitHealthChangeEvent represents a health status change for a VPN exit peer
type ExitHealthChangeEvent struct {
	PeerName  string
	PeerID    int
	OldStatus string
	NewStatus string
	LatencyMs float64
	Timestamp time.Time
}

// ExitHealthChangeCallback is called when a VPN exit's health status changes
type ExitHealthChangeCallback func(event ExitHealthChangeEvent)

// PendingHealthChange tracks a health status change waiting for stabilization
type PendingHealthChange struct {
	OldStatus      string
	NewStatus      string
	LatencyMs      float64
	DetectedAt     time.Time
	PeerID         int
	StabilizeTimer *time.Timer
}

// HealthChangeStabilizationDuration is the time a health status must remain stable before broadcasting
const HealthChangeStabilizationDuration = 30 * time.Second

// DatabaseMetricsWriter handles all write operations for metrics data
type DatabaseMetricsWriter struct {
	connectionPool *ConnectionPoolManager
	// Track previous metric values for rate calculation
	// Key format: "agent_id:interface_name:peer_public_key" (peer_public_key can be empty for interface-level)
	previousMetrics map[string]*WireGuardMetricSnapshot
	metricsMutex    sync.RWMutex

	// Callback for health status changes (set by Gateway)
	onExitHealthChange ExitHealthChangeCallback

	// Callback for fragmentation stats updates (set by Gateway)
	onFragStatsUpdate func(agentID string, stats *AgentFragStats)

	// Debounce tracking for health status changes (prevents flapping notifications)
	// Key: peer_name, Value: pending change waiting for stabilization
	pendingHealthChanges map[string]*PendingHealthChange
	healthChangeMutex    sync.Mutex

	// Reference to centralized PeerStatusManager (bulletproof health check system)
	// When set, all status updates are routed through this manager instead of direct DB writes
	peerStatusManager *PeerStatusManager

	// Cache of overlay provider interface names (interface_role = 'overlay_providers')
	// Used to skip PeerStatusManager processing for overlay peers (DirectHealthChecker handles those)
	overlayInterfaceNames map[string]bool
	overlayInterfaceMutex sync.RWMutex

	// Cache of overlay provider PUBLIC KEYS - needed because namespace interfaces have different names
	// When agent reports metrics from wg0 inside a namespace, we check by public key instead
	overlayProviderPubKeys map[string]bool
	overlayPubKeyMutex     sync.RWMutex
}

// NewDatabaseMetricsWriter creates a new database metrics writer
func NewDatabaseMetricsWriter(connectionPool *ConnectionPoolManager) *DatabaseMetricsWriter {
	dmw := &DatabaseMetricsWriter{
		connectionPool:         connectionPool,
		previousMetrics:        make(map[string]*WireGuardMetricSnapshot),
		pendingHealthChanges:   make(map[string]*PendingHealthChange),
		overlayInterfaceNames:  make(map[string]bool),
		overlayProviderPubKeys: make(map[string]bool),
	}
	// Ensure disk_usage_percent column exists (added to fix dashboard vs sites discrepancy)
	dmw.ensureDiskUsagePercentColumn()
	// Pre-load overlay interface names AND public keys from database
	dmw.loadOverlayInterfaceNames()
	dmw.loadOverlayProviderPubKeys()
	return dmw
}

// ensureDiskUsagePercentColumn adds the system_disk_usage_percent column if missing.
// This stores the exact percentage from gopsutil instead of recalculating from rounded GB values.
func (dmw *DatabaseMetricsWriter) ensureDiskUsagePercentColumn() {
	if dmw.connectionPool == nil {
		return
	}
	db := dmw.connectionPool.GetDB()
	if db == nil {
		return
	}
	_, err := db.ExecContext(context.Background(),
		`ALTER TABLE system_metrics_timeseries ADD COLUMN IF NOT EXISTS system_disk_usage_percent DECIMAL(5,2) DEFAULT 0`)
	if err != nil {
		logger.Warning("failed to add system_disk_usage_percent column: %v", err)
	}
}

// loadOverlayInterfaceNames loads overlay provider interface names from database
// These interfaces have interface_role = 'overlay_providers' and their peers
// should be handled by DirectHealthChecker, not PeerStatusManager
func (dmw *DatabaseMetricsWriter) loadOverlayInterfaceNames() {
	if dmw.connectionPool == nil {
		return
	}
	db := dmw.connectionPool.GetDB()
	if db == nil {
		return
	}

	rows, err := db.QueryContext(context.Background(), `
		SELECT interface_name FROM wireguard_interfaces
		WHERE interface_role = 'overlay_providers'
	`)
	if err != nil {
		logger.Info("[DatabaseMetricsWriter] Failed to load overlay interface names: %v", err)
		return
	}
	defer rows.Close()

	dmw.overlayInterfaceMutex.Lock()
	defer dmw.overlayInterfaceMutex.Unlock()

	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err == nil {
			dmw.overlayInterfaceNames[name] = true
		}
	}

	logger.Info("[DatabaseMetricsWriter] Loaded %d overlay provider interface names", len(dmw.overlayInterfaceNames))
}

// isOverlayInterface checks if an interface name is an overlay provider interface
func (dmw *DatabaseMetricsWriter) isOverlayInterface(interfaceName string) bool {
	dmw.overlayInterfaceMutex.RLock()
	defer dmw.overlayInterfaceMutex.RUnlock()
	return dmw.overlayInterfaceNames[interfaceName]
}

// loadOverlayProviderPubKeys loads public keys of all overlay provider peers
// This is needed because namespace interfaces have names like 'wg0' not 'wgVPNProviders1'
func (dmw *DatabaseMetricsWriter) loadOverlayProviderPubKeys() {
	if dmw.connectionPool == nil {
		return
	}
	db := dmw.connectionPool.GetDB()
	if db == nil {
		return
	}

	rows, err := db.QueryContext(context.Background(), `
		SELECT wp.public_key
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wi.interface_role = 'overlay_providers'
	`)
	if err != nil {
		logger.Info("[DatabaseMetricsWriter] Failed to load overlay provider public keys: %v", err)
		return
	}
	defer rows.Close()

	dmw.overlayPubKeyMutex.Lock()
	defer dmw.overlayPubKeyMutex.Unlock()

	for rows.Next() {
		var pubKey string
		if err := rows.Scan(&pubKey); err == nil && pubKey != "" {
			dmw.overlayProviderPubKeys[pubKey] = true
		}
	}

	logger.Info("[DatabaseMetricsWriter] Loaded %d overlay provider public keys", len(dmw.overlayProviderPubKeys))
}

// isOverlayProviderPeer checks if a public key belongs to an overlay provider peer
func (dmw *DatabaseMetricsWriter) isOverlayProviderPeer(publicKey string) bool {
	dmw.overlayPubKeyMutex.RLock()
	defer dmw.overlayPubKeyMutex.RUnlock()
	return dmw.overlayProviderPubKeys[publicKey]
}

// SetExitHealthChangeCallback sets the callback for VPN exit health status changes
func (dmw *DatabaseMetricsWriter) SetExitHealthChangeCallback(callback ExitHealthChangeCallback) {
	dmw.onExitHealthChange = callback
}

// SetFragStatsCallback sets the callback for fragmentation stats updates
func (dmw *DatabaseMetricsWriter) SetFragStatsCallback(callback func(agentID string, stats *AgentFragStats)) {
	dmw.onFragStatsUpdate = callback
}

// SetPeerStatusManager sets the centralized peer status manager
// When set, all status updates are routed through this manager for debouncing and batching
func (dmw *DatabaseMetricsWriter) SetPeerStatusManager(psm *PeerStatusManager) {
	dmw.peerStatusManager = psm
	logger.Info("[DatabaseMetricsWriter] PeerStatusManager connected - using centralized status handling")
}

// calculateRates calculates rx and tx rates from current and previous byte values
// Returns (rxRate, txRate, shouldStore) where shouldStore indicates if we should update the cache
func (dmw *DatabaseMetricsWriter) calculateRates(key string, timestamp time.Time, currentRxBytes, currentTxBytes int64) (int64, int64, bool) {
	dmw.metricsMutex.Lock()
	defer dmw.metricsMutex.Unlock()

	previous, exists := dmw.previousMetrics[key]

	// If no previous data, store current as baseline and return 0 rates
	if !exists {
		dmw.previousMetrics[key] = &WireGuardMetricSnapshot{
			Timestamp: timestamp,
			RxBytes:   currentRxBytes,
			TxBytes:   currentTxBytes,
		}
		return 0, 0, true
	}

	// Calculate time difference in seconds
	timeDiff := timestamp.Sub(previous.Timestamp).Seconds()
	if timeDiff <= 0 {
		// Invalid time progression, don't update cache
		return 0, 0, false
	}

	// Calculate byte differences (handle counter resets)
	rxDiff := currentRxBytes - previous.RxBytes
	txDiff := currentTxBytes - previous.TxBytes

	// Handle counter resets (negative diff means counter wrapped or reset)
	if rxDiff < 0 {
		rxDiff = 0
	}
	if txDiff < 0 {
		txDiff = 0
	}

	// Calculate rates in bytes per second
	rxRate := int64(float64(rxDiff) / timeDiff)
	txRate := int64(float64(txDiff) / timeDiff)

	// Update cache with current values
	dmw.previousMetrics[key] = &WireGuardMetricSnapshot{
		Timestamp: timestamp,
		RxBytes:   currentRxBytes,
		TxBytes:   currentTxBytes,
	}

	return rxRate, txRate, true
}

// WriteNetworkMetrics writes network metrics to network_metrics_timeseries table
func (dmw *DatabaseMetricsWriter) WriteNetworkMetrics(agentID string, metrics []GatewayMessage) error {
	if len(metrics) == 0 {
		return nil
	}

	for _, metric := range metrics {
		// Handle both legacy "network" type and new "agent_metrics" with nested network data
		var networkInterfaces []interface{}

		if metric.Data["metric_type"] == "network" {
			// Legacy flat structure - single interface
			_, err := dmw.connectionPool.GetDB().ExecContext(context.Background(), `
				INSERT INTO network_metrics_timeseries (
					time, agent_id, interface_name, rx_bytes, tx_bytes,
					rx_packets, tx_packets, interface_status,
					interface_speed_mbps, system_uptime_seconds
				) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			`,
				metric.Timestamp, agentID,
				services.GetDBStringValue(metric.Data, "interface_name", "unknown"),
				services.GetDBInt64Value(metric.Data, "bytes_received", 0),
				services.GetDBInt64Value(metric.Data, "bytes_sent", 0),
				services.GetDBInt64Value(metric.Data, "packets_received", 0),
				services.GetDBInt64Value(metric.Data, "packets_sent", 0),
				services.GetDBStringValue(metric.Data, "interface_status", "unknown"),
				services.GetDBIntValue(metric.Data, "interface_speed_mbps", 0),
				services.GetDBIntValue(metric.Data, "system_uptime_seconds", 0))

			if err != nil {
				return fmt.Errorf("failed to write network metric: %w", err)
			}
			continue
		} else if metric.Data["metric_type"] == "agent_metrics" {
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
		} else {
			continue // Not a network metric
		}

		// Process each network interface
		for _, ifaceRaw := range networkInterfaces {
			ifaceData, ok := ifaceRaw.(map[string]interface{})
			if !ok {
				continue
			}

			_, err := dmw.connectionPool.GetDB().ExecContext(context.Background(), `
				INSERT INTO network_metrics_timeseries (
					time, agent_id, interface_name, rx_bytes, tx_bytes,
					rx_packets, tx_packets, interface_status,
					interface_speed_mbps, system_uptime_seconds
				) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			`,
				metric.Timestamp, agentID,
				services.GetDBStringValue(ifaceData, "name", "unknown"),
				services.GetDBInt64Value(ifaceData, "bytes_received", 0),
				services.GetDBInt64Value(ifaceData, "bytes_sent", 0),
				services.GetDBInt64Value(ifaceData, "packets_received", 0),
				services.GetDBInt64Value(ifaceData, "packets_sent", 0),
				services.GetInterfaceStatusFromBool(ifaceData, "is_up", "unknown"),
				services.GetDBIntValue(ifaceData, "speed_mbps", 0),
				0) // system_uptime_seconds not available in new format

			if err != nil {
				return fmt.Errorf("failed to write network metric for interface %s: %w",
					services.GetDBStringValue(ifaceData, "name", "unknown"), err)
			}
		}
	}

	return nil
}

// WriteSystemMetrics writes system metrics to system_metrics_timeseries table
func (dmw *DatabaseMetricsWriter) WriteSystemMetrics(agentID string, metrics []GatewayMessage) error {
	if len(metrics) == 0 {
		return nil
	}

	for _, metric := range metrics {
		// Handle both legacy "system" type and new "agent_metrics" with nested system data
		var systemData map[string]interface{}

		if metric.Data["metric_type"] == "system" {
			// Legacy flat structure
			systemData = metric.Data
		} else if metric.Data["metric_type"] == "agent_metrics" {
			// New nested structure - extract system data
			if sysRaw, ok := metric.Data["system"].(map[string]interface{}); ok {
				systemData = sysRaw
			} else {
				continue // No system data in this message
			}
		} else {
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

		_, err := dmw.connectionPool.GetDB().ExecContext(context.Background(), `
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
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26, $27, $28, $29, $30, $31)
		`,
			metric.Timestamp, agentID,
			services.GetDBFloat64Value(systemData, "cpu_usage", 0.0),
			services.GetDBIntValue(systemData, "cpu_cores", 0),
			services.GetDBInt64Value(systemData, "memory_total", 0),
			services.GetDBInt64Value(systemData, "memory_used", 0),
			services.GetDBInt64Value(systemData, "memory_available", 0),
			memoryUsedPercent,
			services.GetDBInt64Value(systemData, "network_total_rx_bytes", 0),
			services.GetDBInt64Value(systemData, "network_total_tx_bytes", 0),
			services.GetDBIntValue(systemData, "network_active_connections", 0),
			services.GetDBIntValue(systemData, "network_interfaces_count", 0),
			vpnActivePeers,
			vpnTotalPeers,
			vpnInterfaceCount,
			services.GetDBIntValue(systemData, "uptime_seconds", 0),
			services.GetDBFloat64Value(systemData, "load_avg_1m", 0.0),
			services.GetDBFloat64Value(systemData, "load_avg_5m", 0.0),
			services.GetDBFloat64Value(systemData, "load_avg_15m", 0.0),
			services.GetDBIntValue(systemData, "process_count", 0),
			services.GetDBStringValue(systemData, "os_name", ""),
			services.GetDBStringValue(systemData, "os_version", ""),
			services.GetDBStringValue(systemData, "kernel_version", ""),
			services.GetDBStringValue(systemData, "architecture", ""),
			services.GetDBStringValue(systemData, "cpu_model", ""),
			services.GetDBIntValue(systemData, "cpu_cores", 0),
			services.GetDBIntValue(systemData, "cpu_threads", 0),
			services.GetDBStringValue(systemData, "primary_interface", ""),
			services.GetDBFloat64Value(systemData, "root_disk_usage_gb", 0.0),
			services.GetDBFloat64Value(systemData, "root_disk_total_gb", 0.0),
			services.GetDBFloat64Value(systemData, "disk_usage", 0.0))

		if err != nil {
			return fmt.Errorf("failed to write system metric: %w", err)
		}
	}

	return nil
}

// WriteVPNMetrics writes VPN metrics to wireguard_metrics_timeseries table
func (dmw *DatabaseMetricsWriter) WriteVPNMetrics(agentID string, metrics []GatewayMessage) error {
	if len(metrics) == 0 {
		return nil
	}

	logger.Debug("WriteVPNMetrics called for agent %s with %d metrics", agentID, len(metrics))

	for _, metric := range metrics {
		metricType := metric.Data["metric_type"]
		logger.Debug("WriteVPNMetrics: Processing metric_type=%v", metricType)

		if metricType != "vpn" && metricType != "vpn_comprehensive" && metricType != "agent_metrics" && metricType != "" {
			logger.Debug("WriteVPNMetrics: Skipping metric_type=%v", metricType)
			continue
		}

		// Handle different VPN metric structures
		switch metricType {
		case "agent_metrics":
			// New nested structure with vpn sub-object
			logger.Debug("WriteVPNMetrics: Processing agent_metrics, has vpn=%v", metric.Data["vpn"] != nil)
			if err := dmw.writeAgentMetricsVPNData(agentID, metric); err != nil {
				logger.Error("WriteVPNMetrics: writeAgentMetricsVPNData failed: %v", err)
			}
		case "vpn_comprehensive":
			// Comprehensive VPN metrics with interfaces array directly in Data
			logger.Debug("WriteVPNMetrics: Processing vpn_comprehensive")
			if err := dmw.writeVPNComprehensiveData(agentID, metric); err != nil {
				logger.Error("WriteVPNMetrics: writeVPNComprehensiveData failed: %v", err)
			}
		default:
			// Legacy flat structure for backward compatibility
			logger.Debug("WriteVPNMetrics: Processing legacy flat structure")
			_ = dmw.writeFlatVPNMetric(agentID, metric)
		}
	}

	return nil
}

// writeAgentMetricsVPNData processes the new nested agent_metrics structure
func (dmw *DatabaseMetricsWriter) writeAgentMetricsVPNData(agentID string, metric GatewayMessage) error {
	// Check for cycle completeness flag (bulletproof health check system)
	cycleComplete := false
	if complete, ok := metric.Data["cycle_complete"].(bool); ok {
		cycleComplete = complete
	}
	cycleID := ""
	if id, ok := metric.Data["cycle_id"].(string); ok {
		cycleID = id
	}

	if cycleComplete {
		logger.Debug("writeAgentMetricsVPNData: Processing COMPLETE cycle %s from agent %s", cycleID, agentID)
	} else {
		logger.Debug("writeAgentMetricsVPNData: Processing metrics from agent %s (cycle_complete=%v)", agentID, cycleComplete)
	}

	// Extract VPN data from nested structure
	vpnData, ok := metric.Data["vpn"].(map[string]interface{})
	if !ok {
		logger.Debug("writeAgentMetricsVPNData: vpn data not found or wrong type for agent %s", agentID)
		return nil
	}

	logger.Debug("writeAgentMetricsVPNData: Found vpn data with keys: %v", getMapKeys(vpnData))

	// Extract and store fragmentation stats from VPN data if present
	if fragRaw, ok := vpnData["frag_stats"].(map[string]interface{}); ok && dmw.onFragStatsUpdate != nil {
		stats := parseFragStats(fragRaw)
		dmw.onFragStatsUpdate(agentID, stats)
	}

	// Extract interfaces array
	interfacesRaw, ok := vpnData["interfaces"].([]interface{})
	if !ok {
		logger.Debug("writeAgentMetricsVPNData: interfaces not found in vpn data for agent %s", agentID)
		return nil
	}

	logger.Debug("writeAgentMetricsVPNData: Found %d interfaces for agent %s", len(interfacesRaw), agentID)

	// BATCH INSERT: Collect all rows first, then write in one bulk INSERT
	// This reduces 103+ individual round-trips to 1 single database call
	type tsRow struct {
		interfaceName    string
		peerPublicKey    *string // nil for interface-level
		rxBytes, txBytes int64
		rxRate, txRate   int64
		latencyMs        float64
		handshakeAgo     int
		connectedPeers   int
		totalPeers       int
		packetLoss       float64
	}

	var tsRows []tsRow

	// Peer status updates are collected separately (cannot be batched easily due to dynamic columns)
	type peerUpdate struct {
		interfaceName string
		peerData      map[string]interface{}
		handshakeAgo  int
		isConnected   bool
	}
	var peerUpdates []peerUpdate

	// Phase 1: Collect all data (fast, no I/O)
	for _, interfaceRaw := range interfacesRaw {
		interfaceData, ok := interfaceRaw.(map[string]interface{})
		if !ok {
			continue
		}

		interfaceName := services.GetDBStringValue(interfaceData, "name", "")
		if interfaceName == "" {
			continue
		}

		connectedPeers := services.GetDBIntValue(interfaceData, "connected_peers", 0)
		totalPeers := services.GetDBIntValue(interfaceData, "total_peers", 0)
		currentRxBytes := services.GetDBInt64Value(interfaceData, "bytes_received", 0)
		currentTxBytes := services.GetDBInt64Value(interfaceData, "bytes_sent", 0)
		metricKey := fmt.Sprintf("%s:%s:", agentID, interfaceName)
		rxRate, txRate, _ := dmw.calculateRates(metricKey, metric.Timestamp, currentRxBytes, currentTxBytes)

		// Interface-level row
		tsRows = append(tsRows, tsRow{
			interfaceName:  interfaceName,
			peerPublicKey:  nil,
			rxBytes:        currentRxBytes,
			txBytes:        currentTxBytes,
			rxRate:         rxRate,
			txRate:         txRate,
			latencyMs:      services.GetDBFloat64Value(interfaceData, "latency_ms", 0.0),
			handshakeAgo:   0,
			connectedPeers: connectedPeers,
			totalPeers:     totalPeers,
			packetLoss:     services.GetDBFloat64Value(interfaceData, "packet_loss_percent", 0.0),
		})

		// Peer-level rows
		peersRaw, hasPeers := interfaceData["peers"].([]interface{})
		if hasPeers {
			for _, peerRaw := range peersRaw {
				peerData, ok := peerRaw.(map[string]interface{})
				if !ok {
					continue
				}
				peerPublicKey := services.GetDBStringValue(peerData, "peer_public_key", "")
				if peerPublicKey == "" {
					continue
				}

				var handshakeSecondsAgo int = 0
				if lastHandshakeStr := services.GetDBStringValue(peerData, "handshake_ago", ""); lastHandshakeStr != "" && lastHandshakeStr != "never" {
					handshakeSecondsAgo = services.ParseHandshakeSecondsAgo(lastHandshakeStr)
				}

				peerRxBytes := services.GetDBInt64Value(peerData, "bytes_received", 0)
				peerTxBytes := services.GetDBInt64Value(peerData, "bytes_sent", 0)
				peerKey := fmt.Sprintf("%s:%s:%s", agentID, interfaceName, peerPublicKey)
				peerRxRate, peerTxRate, _ := dmw.calculateRates(peerKey, metric.Timestamp, peerRxBytes, peerTxBytes)

				pk := peerPublicKey
				tsRows = append(tsRows, tsRow{
					interfaceName:  interfaceName,
					peerPublicKey:  &pk,
					rxBytes:        peerRxBytes,
					txBytes:        peerTxBytes,
					rxRate:         peerRxRate,
					txRate:         peerTxRate,
					latencyMs:      services.GetDBFloat64Value(peerData, "latency_ms", 0.0),
					handshakeAgo:   handshakeSecondsAgo,
					connectedPeers: 0,
					totalPeers:     0,
					packetLoss:     services.GetDBFloat64Value(peerData, "packet_loss_percent", 0.0),
				})

				// Collect peer status update
				isOverlayProvider := dmw.isOverlayInterface(interfaceName) || dmw.isOverlayProviderPeer(peerPublicKey)
				if !isOverlayProvider {
					// Prefer the agent's reported connection state: the agent derives
					// it RX-counter-first with hysteresis (agent peer_connection_tracker.go),
					// which does not flap the way a bare handshake-age threshold does.
					// Fall back to the handshake heuristic only for older agents that do
					// not report is_active.
					isConnected := handshakeSecondsAgo > 0 && handshakeSecondsAgo < 180
					if v, ok := peerData["is_active"].(bool); ok {
						isConnected = v
					}
					peerUpdates = append(peerUpdates, peerUpdate{
						interfaceName: interfaceName,
						peerData:      peerData,
						handshakeAgo:  handshakeSecondsAgo,
						isConnected:   isConnected,
					})
				}

				if dmw.peerStatusManager == nil {
					dmw.updateOverlayPeerStatus(interfaceName, peerData, metric.Timestamp)
				}

			}
		}
	}

	// Phase 2+3: Use a SINGLE transaction with prepared statements for both
	// bulk INSERT (timeseries) and batch UPDATE (peer status).
	// This reduces PostgreSQL round-trips from 100+ to ~3.
	db := dmw.connectionPool.GetDB()

	tx, txErr := db.Begin()
	if txErr != nil {
		logger.Error("Failed to begin transaction for agent %s: %v", agentID, txErr)
		return txErr
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
		}
	}()

	// Phase 2: Bulk INSERT timeseries with prepared statement in transaction
	if len(tsRows) > 0 {
		stmt, err := tx.Prepare(`INSERT INTO wireguard_metrics_timeseries (
			time, agent_id, interface_name, peer_public_key,
			rx_bytes, tx_bytes, rx_rate_bytes_per_sec, tx_rate_bytes_per_sec,
			latency_ms, last_handshake_seconds_ago, connected_peers, total_peers, packet_loss_percent
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`)
		if err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("failed to prepare INSERT statement: %w", err)
		}

		for _, row := range tsRows {
			_, err := stmt.ExecContext(context.Background(),
				metric.Timestamp, agentID, row.interfaceName, row.peerPublicKey,
				row.rxBytes, row.txBytes, row.rxRate, row.txRate,
				row.latencyMs, row.handshakeAgo, row.connectedPeers, row.totalPeers, row.packetLoss)
			if err != nil {
				logger.Warning("INSERT failed for interface %s: %v", row.interfaceName, err)
			}
		}
		_ = stmt.Close()
	}

	// Phase 3: Batch peer status UPDATEs with prepared statement in same transaction
	if len(peerUpdates) > 0 {
		updateStmt, err := tx.Prepare(`
			UPDATE wireguard_peers SET
				is_connected = $1,
				endpoint = CASE WHEN $2::text != '' THEN $2 ELSE endpoint END,
				last_handshake = COALESCE($3, last_handshake),
				latency_ms = CASE WHEN $4::float > 0 THEN $4 ELSE latency_ms END,
				updated_at = NOW()
			WHERE public_key = $5
			AND interface_id IN (SELECT id FROM wireguard_interfaces WHERE interface_name = $6)`)
		if err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("failed to prepare UPDATE statement: %w", err)
		}

		for _, pu := range peerUpdates {
			peerPublicKey := services.GetDBStringValue(pu.peerData, "peer_public_key", "")
			peerEndpoint := services.GetDBStringValue(pu.peerData, "peer_endpoint", "")
			lastHandshakeTimestamp := calculateLastHandshakeTimestamp(metric.Timestamp, pu.handshakeAgo)
			latencyMs := services.GetDBFloat64Value(pu.peerData, "latency_ms", 0.0)

			if peerEndpoint == "(none)" || peerEndpoint == "none" {
				peerEndpoint = ""
			}

			_, updateErr := updateStmt.ExecContext(context.Background(), pu.isConnected, peerEndpoint, lastHandshakeTimestamp, latencyMs, peerPublicKey, pu.interfaceName)
			if updateErr != nil {
				if len(peerPublicKey) > 8 {
					logger.Warning("Failed to update peer %s: %v", peerPublicKey[:8], updateErr)
				}
			}
		}
		_ = updateStmt.Close()
	}

	if err := tx.Commit(); err != nil {
		logger.Error("Transaction commit failed for agent %s: %v", agentID, err)
		return err
	}

	// Project the freshly-reported per-interface handshakes onto site-to-site link
	// status. The agent reports routing-interface peers continuously here (same WS
	// path as every other interface), but nothing previously mapped that to the
	// s2s_links.status, so manual external links (FRITZ!Box configured AFTER deploy)
	// stayed "deploying" forever even with a live tunnel.
	dmw.reconcileSiteToSiteStatus(agentID)

	return nil
}

// reconcileSiteToSiteStatus flips site-to-site link status from the latest
// per-peer handshake the agent just reported. It is driven entirely by the
// continuous WebSocket metrics stream (no separate poller). Matching is by the
// deterministic interface name (wg_ + sanitized, truncated link name) so it does
// not depend on the link's interface_id FK, which can be unset for mixed links.
//   - fresh handshake (<180s)        -> connected
//   - stale handshake while connected -> disconnected
//   - otherwise (e.g. still deploying, never handshook) left unchanged
func (dmw *DatabaseMetricsWriter) reconcileSiteToSiteStatus(agentID string) {
	db := dmw.connectionPool.GetDB()
	ctx := context.Background()

	// 1. Backfill site_*_interface_id for this agent's links whose FK is still unset,
	//    matched ONCE by the deploy-time interface name (wg_ + sanitized link name).
	//    This runs within seconds of deploy — long before a user could rename a link.
	//    Afterwards all matching uses the stable interface_id, which survives a link
	//    RENAME (handleUpdateLink deliberately never renames the WireGuard interface,
	//    so deriving the name from the current link name would otherwise break).
	const backfill = `
UPDATE site_to_site_links l SET %[1]s = wi.id
FROM wireguard_interfaces wi
WHERE l.%[1]s IS NULL
  AND l.status <> 'deleted'
  AND l.%[2]s = $1
  AND wi.agent_id = $1
  AND wi.interface_name = 'wg_' || LEFT(regexp_replace(l.link_name, '[^a-zA-Z0-9_]', '_', 'g'), 12)`
	// #nosec G201 -- format args are fixed column-name literals, agentID is parameterized
	_, _ = db.ExecContext(ctx, fmt.Sprintf(backfill, "site_a_interface_id", "site_a_agent_id"), agentID)
	// #nosec G201 -- format args are fixed column-name literals, agentID is parameterized
	_, _ = db.ExecContext(ctx, fmt.Sprintf(backfill, "site_b_interface_id", "site_b_agent_id"), agentID)

	// 2. Project the latest reported handshake onto link status, joined via the STABLE
	//    interface_id -> interface_name (rename-safe). The agent reports its routing
	//    interfaces in the same continuous WS metrics stream as everything else.
	const statusSQL = `
WITH latest AS (
    SELECT DISTINCT ON (interface_name)
        interface_name,
        (last_handshake_seconds_ago > 0 AND last_handshake_seconds_ago < 180) AS connected
    FROM wireguard_metrics_timeseries
    WHERE agent_id = $1
      AND peer_public_key IS NOT NULL
      AND time > NOW() - INTERVAL '3 minutes'
    ORDER BY interface_name, time DESC
)
UPDATE site_to_site_links l SET
    status = CASE WHEN lt.connected THEN 'connected'
                  WHEN l.status = 'connected' THEN 'disconnected'
                  ELSE l.status END,
    error_message = CASE WHEN lt.connected THEN '' ELSE l.error_message END,
    updated_at = NOW()
FROM wireguard_interfaces wi
JOIN latest lt ON lt.interface_name = wi.interface_name
WHERE wi.agent_id = $1
  AND (wi.id = l.site_a_interface_id OR wi.id = l.site_b_interface_id)
  AND l.status <> 'deleted'
  AND (
       (lt.connected AND l.status <> 'connected')
    OR (NOT lt.connected AND l.status = 'connected')
  )`
	if _, err := db.ExecContext(ctx, statusSQL, agentID); err != nil {
		logger.Warning("reconcileSiteToSiteStatus failed for agent %s: %v", agentID, err)
	}
}

// writeVPNComprehensiveData processes vpn_comprehensive metrics from the agent
// This format has interfaces directly in Data (not nested under vpn)
func (dmw *DatabaseMetricsWriter) writeVPNComprehensiveData(agentID string, metric GatewayMessage) error {
	// Check for cycle completeness flag (bulletproof health check system)
	cycleComplete := false
	if complete, ok := metric.Data["cycle_complete"].(bool); ok {
		cycleComplete = complete
	}
	cycleID := ""
	if id, ok := metric.Data["cycle_id"].(string); ok {
		cycleID = id
	}

	if cycleComplete {
		logger.Debug("writeVPNComprehensiveData: Processing COMPLETE cycle %s from agent %s", cycleID, agentID)
	}

	// Extract and store fragmentation stats if present
	if fragRaw, ok := metric.Data["frag_stats"].(map[string]interface{}); ok && dmw.onFragStatsUpdate != nil {
		stats := parseFragStats(fragRaw)
		dmw.onFragStatsUpdate(agentID, stats)
	}

	// Extract interfaces array directly from Data
	interfacesRaw, ok := metric.Data["interfaces"].([]interface{})
	if !ok {
		return nil
	}

	// Process each interface
	for _, interfaceRaw := range interfacesRaw {
		interfaceData, ok := interfaceRaw.(map[string]interface{})
		if !ok {
			continue
		}

		interfaceName := services.GetDBStringValue(interfaceData, "name", "")
		if interfaceName == "" {
			continue
		}

		// Count connected peers from the peers array
		peersRaw, hasPeers := interfaceData["peers"].([]interface{})
		connectedPeers := 0
		totalPeers := 0
		var totalRxBytes, totalTxBytes int64

		if hasPeers {
			totalPeers = len(peersRaw)
			for _, peerRaw := range peersRaw {
				peerData, ok := peerRaw.(map[string]interface{})
				if !ok {
					continue
				}
				if isActive, ok := peerData["is_active"].(bool); ok && isActive {
					connectedPeers++
				}
				// Accumulate traffic
				totalRxBytes += services.GetDBInt64Value(peerData, "transfer_rx", 0)
				totalTxBytes += services.GetDBInt64Value(peerData, "transfer_tx", 0)
			}
		}

		// Calculate rates from previous values
		metricKey := fmt.Sprintf("%s:%s:", agentID, interfaceName)
		rxRate, txRate, _ := dmw.calculateRates(metricKey, metric.Timestamp, totalRxBytes, totalTxBytes)

		// Get latency from namespace cache if available (for overlay interfaces)
		latencyMs := services.GetDBFloat64Value(interfaceData, "latency_ms", 0.0)
		packetLoss := services.GetDBFloat64Value(interfaceData, "packet_loss", 0.0)

		// Write interface-level summary metric
		_, err := dmw.connectionPool.GetDB().ExecContext(context.Background(), `
			INSERT INTO wireguard_metrics_timeseries (
				time, agent_id, interface_name, peer_public_key,
				rx_bytes, tx_bytes, rx_rate_bytes_per_sec, tx_rate_bytes_per_sec,
				latency_ms, last_handshake_seconds_ago, connected_peers, total_peers, packet_loss_percent
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		`,
			metric.Timestamp, agentID,
			interfaceName,
			nil, // peer_public_key - interface level metric
			totalRxBytes,
			totalTxBytes,
			rxRate,
			txRate,
			latencyMs,
			0, // last_handshake - not applicable for interface summary
			connectedPeers,
			totalPeers,
			packetLoss)

		if err != nil {
			logger.Error("Failed to write vpn_comprehensive metric for %s: %v", interfaceName, err)
			continue
		}

		// Process individual peers
		if hasPeers {
			for _, peerRaw := range peersRaw {
				peerData, ok := peerRaw.(map[string]interface{})
				if !ok {
					continue
				}

				peerPublicKey := services.GetDBStringValue(peerData, "public_key", "")
				if peerPublicKey == "" {
					continue
				}

				// Get transfer values
				peerRxBytes := services.GetDBInt64Value(peerData, "transfer_rx", 0)
				peerTxBytes := services.GetDBInt64Value(peerData, "transfer_tx", 0)

				// Calculate peer rates
				peerKey := fmt.Sprintf("%s:%s:%s", agentID, interfaceName, peerPublicKey)
				peerRxRate, peerTxRate, _ := dmw.calculateRates(peerKey, metric.Timestamp, peerRxBytes, peerTxBytes)

				// Parse handshake string to seconds ago
				handshakeSecondsAgo := 0
				if handshakeStr := services.GetDBStringValue(peerData, "last_handshake", ""); handshakeStr != "" && handshakeStr != "never" {
					handshakeSecondsAgo = services.ParseHandshakeSecondsAgo(handshakeStr)
				}

				// Get peer latency if available
				peerLatency := services.GetDBFloat64Value(peerData, "latency_ms", 0.0)

				// Write peer metric
				_, err := dmw.connectionPool.GetDB().ExecContext(context.Background(), `
					INSERT INTO wireguard_metrics_timeseries (
						time, agent_id, interface_name, peer_public_key,
						rx_bytes, tx_bytes, rx_rate_bytes_per_sec, tx_rate_bytes_per_sec,
						latency_ms, last_handshake_seconds_ago, connected_peers, total_peers, packet_loss_percent
					) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
				`,
					metric.Timestamp, agentID,
					interfaceName,
					peerPublicKey,
					peerRxBytes,
					peerTxBytes,
					peerRxRate,
					peerTxRate,
					peerLatency,
					handshakeSecondsAgo,
					0,   // connected_peers not applicable at peer level
					0,   // total_peers not applicable at peer level
					0.0) // packet_loss not available per-peer

				if err != nil {
					logger.Error("Failed to write vpn_comprehensive peer metric for %s: %v", peerPublicKey[:8], err)
				}
			}
		}
	}

	return nil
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

		_, err := dmw.connectionPool.GetDB().ExecContext(context.Background(), `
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
		`,
			metric.Timestamp, agentID,
			services.GetDBIntValue(metric.Data, "healthy_services", 0),
			services.GetDBIntValue(metric.Data, "total_services", 0),
			services.GetDBFloat64Value(metric.Data, "health_percentage", 0.0),
			services.GetDBStringValue(metric.Data, "deployment_state", "unknown"),
			unhealthyServicesArray)

		if err != nil {
			return fmt.Errorf("failed to write health status metric: %w", err)
		}
	}

	return nil
}

// writeFlatVPNMetric handles legacy flat VPN metric structure
func (dmw *DatabaseMetricsWriter) writeFlatVPNMetric(agentID string, metric GatewayMessage) error {
	_, err := dmw.connectionPool.GetDB().ExecContext(context.Background(), `
		INSERT INTO wireguard_metrics_timeseries (
			time, agent_id, interface_name, peer_public_key,
			rx_bytes, tx_bytes, rx_rate_bytes_per_sec, tx_rate_bytes_per_sec,
			latency_ms, last_handshake_seconds_ago, connected_peers, total_peers, packet_loss_percent
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`,
		metric.Timestamp, agentID,
		services.GetDBStringValue(metric.Data, "interface_name", "wg0"),
		services.NilIfEmpty(services.GetDBStringValue(metric.Data, "peer_public_key", "")),
		services.GetDBInt64Value(metric.Data, "total_rx", 0),
		services.GetDBInt64Value(metric.Data, "total_tx", 0),
		services.GetDBInt64Value(metric.Data, "rx_rate", 0),
		services.GetDBInt64Value(metric.Data, "tx_rate", 0),
		services.GetDBFloat64Value(metric.Data, "latency_ms", 0.0),
		services.GetDBIntValue(metric.Data, "last_handshake_seconds_ago", 0),
		services.GetDBIntValue(metric.Data, "connected_peers", 0),
		services.GetDBIntValue(metric.Data, "total_peers", 0),
		services.GetDBFloat64Value(metric.Data, "packet_loss_percent", 0.0))

	if err != nil {
		return fmt.Errorf("failed to write flat VPN metric: %w", err)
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
		// Check if this is an overlay PROVIDER peer (VPN exit point):
		// Check by interface name OR by public key (namespace interfaces have different names)
		isOverlayProvider := dmw.isOverlayInterface(interfaceName) || dmw.isOverlayProviderPeer(peerPublicKey)

		if !isOverlayProvider {
			dmw.peerStatusManager.UpdatePeerStatus(
				SourceTrafficHandler,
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
				SELECT id FROM wireguard_interfaces WHERE interface_name = $6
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
		)
	}

	return nil
}

// calculateLastHandshakeTimestamp calculates the actual timestamp of last handshake
// based on current time and seconds ago
func calculateLastHandshakeTimestamp(currentTime time.Time, secondsAgo int) *time.Time {
	if secondsAgo == 0 {
		return nil // No handshake or never connected
	}
	timestamp := currentTime.Add(-time.Duration(secondsAgo) * time.Second)
	return &timestamp
}

// updateOverlayPeerStatus updates the connection status of an overlay peer based on namespace interface metrics
// Interface names from namespaces are tagged as "interfaceName@ns-{peer_name}" by the agent
// Also writes to peer_traffic_metrics for historical analytics (Peer Comparison Statistics)
func (dmw *DatabaseMetricsWriter) updateOverlayPeerStatus(interfaceName string, peerData map[string]interface{}, timestamp time.Time) {
	// Check if this is a namespace-tagged interface (format: AT-VIE-001@ns-AT-VIE-001)
	if !strings.Contains(interfaceName, "@ns-") {
		return // Not a namespace interface
	}

	// Extract peer name from namespace tag
	// Format: "AT-VIE-001@ns-AT-VIE-001" -> peer_name = "AT-VIE-001"
	parts := strings.SplitN(interfaceName, "@ns-", 2)
	if len(parts) != 2 || parts[1] == "" {
		return
	}
	peerName := parts[0] // Extract the interface name before "@ns-"

	// Get peer public key
	peerPublicKey := services.GetDBStringValue(peerData, "peer_public_key", "")

	// Extract traffic data for peer_traffic_metrics
	rxBytes := services.GetDBInt64Value(peerData, "bytes_received", 0)
	txBytes := services.GetDBInt64Value(peerData, "bytes_sent", 0)
	connectedIP := services.GetDBStringValue(peerData, "peer_endpoint", "")

	// Calculate connection status from handshake
	// NOTE: health_status is managed by DirectHealthChecker (REAL namespace ping tests)
	var isConnected bool
	var lastHandshake *time.Time
	var latencyMs *float64

	// Try to get last_handshake as time.Time first (from cache-based metrics)
	if lh, ok := peerData["last_handshake"].(time.Time); ok && !lh.IsZero() {
		lastHandshake = &lh
		// Connected if handshake within 3 minutes (180 seconds)
		secondsAgo := int(time.Since(lh).Seconds())
		isConnected = secondsAgo < 180
	} else if handshakeAgo := services.GetDBStringValue(peerData, "handshake_ago", ""); handshakeAgo != "" && handshakeAgo != "never" {
		// Fallback: parse handshake_ago string
		handshakeSecondsAgo := services.ParseHandshakeSecondsAgo(handshakeAgo)
		if handshakeSecondsAgo > 0 {
			lastHandshake = calculateLastHandshakeTimestamp(timestamp, handshakeSecondsAgo)
			isConnected = handshakeSecondsAgo < 180
		}
	}

	// Prefer the agent's reported connection state (RX-counter-first with
	// hysteresis; see the agent's peer_connection_tracker.go) over the bare
	// handshake-age recompute above, which flaps.
	if isActive, ok := peerData["is_active"].(bool); ok {
		isConnected = isActive
	}

	// Get latency if available (for analytics only, not health determination)
	if latencyRaw, ok := peerData["latency_ms"]; ok {
		if lat, ok := latencyRaw.(float64); ok && lat > 0 {
			latencyMs = &lat
		}
	}

	// Update the overlay peer in wireguard_peers table by peer_name
	// peer_name matches the namespace suffix (ns-{peer_name})
	// NOTE: is_connected and health_status are NOT updated here - DirectHealthChecker is the
	// sole source of truth for overlay peer connection/health status (performs REAL namespace
	// handshake checks and ping tests). We only update traffic data and latency here.
	query := `
		UPDATE wireguard_peers
		SET last_handshake = COALESCE($1, last_handshake),
		    last_health_check = $2,
		    latency_ms = COALESCE($3, latency_ms)
		WHERE peer_name = $4
		  AND network_namespace IS NOT NULL
	`

	result, err := dmw.connectionPool.GetDB().ExecContext(context.Background(), query, lastHandshake, timestamp, latencyMs, peerName)
	if err != nil {
		logger.Warning("Failed to update overlay peer status for %s: %v", peerName, err)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected > 0 {
		// NOTE: is_connected and health_status are managed by DirectHealthChecker, not here
		// We only update traffic data and latency metrics
		logger.Info("[OVERLAY] Updated peer %s traffic metrics (connection status managed by DirectHealthChecker)", peerName)
	}

	// Write to peer_traffic_metrics for historical analytics (Peer Comparison Statistics)
	// This is essential for the Peer Analytics tab to show overlay/namespace peer data
	if peerPublicKey != "" {
		// Use parent interface name (wgVPNProviders1) for consistency with peer analytics queries
		// The peer analytics looks up peers by their interface_id which is linked to wgVPNProviders1
		parentInterface := dmw.getOverlayParentInterface(peerName)
		if parentInterface == "" {
			parentInterface = interfaceName // Fallback to namespace interface name
		}

		trafficQuery := `
			INSERT INTO peer_traffic_metrics (
				agent_id, interface_name, peer_public_key, timestamp,
				rx_bytes, tx_bytes, connected_ip, last_handshake, is_connected
			) VALUES (
				(SELECT agent_id FROM wireguard_interfaces WHERE interface_name = $1 LIMIT 1),
				$1, $2, $3, $4, $5, $6, $7, $8
			)
		`

		var connectedIPParam interface{}
		if connectedIP != "" && connectedIP != "(none)" {
			// Extract IP only (remove port) - inet type doesn't accept IP:Port format
			if idx := strings.LastIndex(connectedIP, ":"); idx > 0 {
				connectedIPParam = connectedIP[:idx]
			} else {
				connectedIPParam = connectedIP
			}
		}

		_, trafficErr := dmw.connectionPool.GetDB().ExecContext(context.Background(),
			trafficQuery,
			parentInterface,
			peerPublicKey,
			timestamp,
			rxBytes,
			txBytes,
			connectedIPParam,
			lastHandshake,
			isConnected,
		)
		if trafficErr != nil {
			logger.Warning("Failed to store overlay peer traffic metrics for %s: %v", peerName, trafficErr)
		}
	}
}

// getOverlayParentInterface returns the parent interface name for an overlay peer
// Looks up the interface_name from wireguard_interfaces where the peer belongs
func (dmw *DatabaseMetricsWriter) getOverlayParentInterface(peerName string) string {
	var parentInterface string
	err := dmw.connectionPool.GetDB().QueryRowContext(context.Background(), `
		SELECT wi.interface_name
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wp.peer_name = $1
		  AND wp.network_namespace IS NOT NULL
		LIMIT 1
	`, peerName).Scan(&parentInterface)
	if err != nil {
		return ""
	}
	return parentInterface
}

// handleHealthChangeWithDebounce implements debounce logic for health status changes
// A health change is only broadcast after the new status remains stable for 30 seconds
// This prevents "flapping" notifications when a peer rapidly switches between healthy/unhealthy
func (dmw *DatabaseMetricsWriter) handleHealthChangeWithDebounce(
	peerName string,
	peerID int,
	oldStatus string,
	newStatus string,
	latencyMs float64,
	timestamp time.Time,
) {
	dmw.healthChangeMutex.Lock()
	defer dmw.healthChangeMutex.Unlock()

	// Check if there's already a pending change for this peer
	if pending, exists := dmw.pendingHealthChanges[peerName]; exists {
		// Cancel the existing timer
		if pending.StabilizeTimer != nil {
			pending.StabilizeTimer.Stop()
		}

		// Check if the status reverted back to the original
		if newStatus == pending.OldStatus {
			// Status reverted - this was a flap, cancel the pending notification
			delete(dmw.pendingHealthChanges, peerName)
			logger.Info("[OVERLAY] Health flap detected for %s: %s -> %s -> %s (suppressed)",
				peerName, pending.OldStatus, pending.NewStatus, newStatus)
			return
		}

		// Status changed to something different - update the pending change
		logger.Info("[OVERLAY] Health change updated for %s: %s -> %s (was pending %s -> %s)",
			peerName, pending.OldStatus, newStatus, pending.OldStatus, pending.NewStatus)
		pending.NewStatus = newStatus
		pending.LatencyMs = latencyMs
		pending.DetectedAt = timestamp
	} else {
		// New pending change
		dmw.pendingHealthChanges[peerName] = &PendingHealthChange{
			OldStatus:  oldStatus,
			NewStatus:  newStatus,
			LatencyMs:  latencyMs,
			DetectedAt: timestamp,
			PeerID:     peerID,
		}
		logger.Info("[OVERLAY] Health change pending for %s: %s -> %s (will broadcast in %v if stable)",
			peerName, oldStatus, newStatus, HealthChangeStabilizationDuration)
	}

	// Start/restart the stabilization timer
	pending := dmw.pendingHealthChanges[peerName]
	pending.StabilizeTimer = time.AfterFunc(HealthChangeStabilizationDuration, func() {
		dmw.broadcastStabilizedHealthChange(peerName)
	})
}

// broadcastStabilizedHealthChange broadcasts a health change after stabilization period
func (dmw *DatabaseMetricsWriter) broadcastStabilizedHealthChange(peerName string) {
	dmw.healthChangeMutex.Lock()
	pending, exists := dmw.pendingHealthChanges[peerName]
	if !exists {
		dmw.healthChangeMutex.Unlock()
		return
	}

	// Copy values before deleting from map
	event := ExitHealthChangeEvent{
		PeerName:  peerName,
		PeerID:    pending.PeerID,
		OldStatus: pending.OldStatus,
		NewStatus: pending.NewStatus,
		LatencyMs: pending.LatencyMs,
		Timestamp: time.Now(), // Use current time for the broadcast
	}

	// Remove from pending
	delete(dmw.pendingHealthChanges, peerName)
	dmw.healthChangeMutex.Unlock()

	// Broadcast the stabilized health change
	logger.Info("[OVERLAY] Health status STABILIZED for %s: %s -> %s (broadcasting after %v)",
		peerName, event.OldStatus, event.NewStatus, HealthChangeStabilizationDuration)

	// Log health change to overlay_endpoint_history table
	if dmw.connectionPool != nil {
		db := dmw.connectionPool.GetDB()
		if db != nil {
			// Extract country code from peer name (first 2 characters, e.g., "JP-OSA-MV-001" -> "JP")
			var exitCountry *string
			if len(event.PeerName) >= 2 {
				countryCode := event.PeerName[:2]
				// Validate it looks like a country code (2 uppercase letters)
				if countryCode[0] >= 'A' && countryCode[0] <= 'Z' && countryCode[1] >= 'A' && countryCode[1] <= 'Z' {
					exitCountry = &countryCode
				}
			}
			_, insertErr := db.ExecContext(context.Background(), `
				INSERT INTO overlay_endpoint_history
				(event_type, peer_id, peer_name, old_status, new_status, latency_ms, trigger_reason, exit_country)
				VALUES ('health_change', $1, $2, $3, $4, $5, 'health_check_stabilized', $6)
			`, event.PeerID, event.PeerName, event.OldStatus, event.NewStatus, event.LatencyMs, exitCountry)
			if insertErr != nil {
				logger.Info("[OVERLAY] Failed to log health change to history: %v", insertErr)
			} else {
				logger.Info("[OVERLAY] Logged health change to history: %s %s -> %s", event.PeerName, event.OldStatus, event.NewStatus)
			}
		}
	}

	if dmw.onExitHealthChange != nil {
		dmw.onExitHealthChange(event)
	}
}

// parseFragStats parses fragmentation statistics from a JSON map (agent metrics)
func parseFragStats(fragRaw map[string]interface{}) *AgentFragStats {
	stats := &AgentFragStats{
		PerInterface: make(map[string]*InterfaceFragStat),
	}
	if v, ok := fragRaw["ip_frag_fails"].(float64); ok {
		stats.IPFragFails = int64(v)
	}
	if v, ok := fragRaw["ip_frag_creates"].(float64); ok {
		stats.IPFragCreates = int64(v)
	}
	if v, ok := fragRaw["ip_reasm_fails"].(float64); ok {
		stats.IPReasmFails = int64(v)
	}
	if perIface, ok := fragRaw["per_interface"].(map[string]interface{}); ok {
		for ifName, ifRaw := range perIface {
			if ifData, ok := ifRaw.(map[string]interface{}); ok {
				ifStat := &InterfaceFragStat{InterfaceName: ifName}
				if v, ok := ifData["tx_errors"].(float64); ok {
					ifStat.TxErrors = int64(v)
				}
				if v, ok := ifData["tx_dropped"].(float64); ok {
					ifStat.TxDropped = int64(v)
				}
				if v, ok := ifData["rx_errors"].(float64); ok {
					ifStat.RxErrors = int64(v)
				}
				if v, ok := ifData["mtu"].(float64); ok {
					ifStat.MTU = int(v)
				}
				stats.PerInterface[ifName] = ifStat
			}
		}
	}
	return stats
}

package main

import (
	"context"
	"sync"
	"time"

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

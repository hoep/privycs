package main

import (
	"database/sql"
	"log"
	"sync"
	"time"
)

// PeerStatusManager provides centralized, debounced peer status management
// This eliminates race conditions from multiple concurrent status update sources
type PeerStatusManager struct {
	db *sql.DB

	// In-memory state tracking for all peers
	// Key: peer identifier (public_key or peer_name for overlay peers)
	peerStates     map[string]*PeerStatusState
	peerStatesMu   sync.RWMutex

	// Pending status changes waiting for stabilization
	pendingChanges   map[string]*PendingStatusChange
	pendingChangesMu sync.Mutex

	// Batch update queue for efficient DB writes
	updateQueue   []*PeerStatusUpdate
	updateQueueMu sync.Mutex

	// Configuration
	connectionDebounceTime time.Duration
	healthDebounceTime     time.Duration
	batchInterval          time.Duration

	// Shutdown control
	stopChan chan struct{}
	wg       sync.WaitGroup

	// Callback for health status changes (for WebSocket broadcast)
	onHealthChange func(event ExitHealthChangeEvent)
}

// PeerStatusState tracks the current known state of a peer
type PeerStatusState struct {
	PeerID            int
	PublicKey         string
	PeerName          string
	IsOverlay         bool
	IsConnected       bool
	HealthStatus      string
	LatencyMs         float64
	LastHandshake     *time.Time
	LastUpdate        time.Time
	ConsecutiveFails  int    // Track consecutive ping failures
	HistoricalLatency []float64 // Last 5 latency measurements for scoring
}

// PendingStatusChange tracks a status change waiting for stabilization
type PendingStatusChange struct {
	PeerKey           string
	OldConnected      bool
	NewConnected      bool
	OldHealth         string
	NewHealth         string
	LatencyMs         float64
	DetectedAt        time.Time
	StabilizeTimer    *time.Timer
	ChangeType        string // "connection", "health", "both"
}

// PeerStatusUpdate represents a batched status update for the database
type PeerStatusUpdate struct {
	PeerKey       string
	PeerID        int
	PublicKey     string
	PeerName      string
	IsOverlay     bool
	IsConnected   bool
	HealthStatus  string
	LatencyMs     *float64
	LastHandshake *time.Time
	Timestamp     time.Time
}

// StatusUpdateSource identifies where a status update originated
type StatusUpdateSource string

const (
	SourceMetricsWriter   StatusUpdateSource = "metrics_writer"
	SourceTrafficHandler  StatusUpdateSource = "traffic_handler"
	SourceSyncHandler     StatusUpdateSource = "sync_handler"
	SourceOverlayStatus   StatusUpdateSource = "overlay_status"
)

// Debounce durations
const (
	DefaultConnectionDebounce = 15 * time.Second
	DefaultHealthDebounce     = 30 * time.Second
	DefaultBatchInterval      = 5 * time.Second
)

// NewPeerStatusManager creates a new centralized peer status manager
func NewPeerStatusManager(db *sql.DB) *PeerStatusManager {
	psm := &PeerStatusManager{
		db:                     db,
		peerStates:             make(map[string]*PeerStatusState),
		pendingChanges:         make(map[string]*PendingStatusChange),
		updateQueue:            make([]*PeerStatusUpdate, 0),
		connectionDebounceTime: DefaultConnectionDebounce,
		healthDebounceTime:     DefaultHealthDebounce,
		batchInterval:          DefaultBatchInterval,
		stopChan:               make(chan struct{}),
	}

	// Start the batch writer goroutine
	psm.wg.Add(1)
	go psm.batchWriterLoop()

	log.Printf("[PeerStatusManager] Initialized with debounce: connection=%v, health=%v, batch=%v",
		psm.connectionDebounceTime, psm.healthDebounceTime, psm.batchInterval)

	return psm
}

// SetHealthChangeCallback sets the callback for health status change broadcasts
func (psm *PeerStatusManager) SetHealthChangeCallback(callback func(event ExitHealthChangeEvent)) {
	psm.onHealthChange = callback
}

// Stop gracefully shuts down the peer status manager
func (psm *PeerStatusManager) Stop() {
	close(psm.stopChan)
	psm.wg.Wait()

	// Flush any remaining updates
	psm.flushUpdateQueue()

	log.Printf("[PeerStatusManager] Shutdown complete")
}

// UpdatePeerStatus is the single entry point for ALL peer status updates
// This replaces all direct database updates from various handlers
func (psm *PeerStatusManager) UpdatePeerStatus(
	source StatusUpdateSource,
	publicKey string,
	peerName string,
	isOverlay bool,
	isConnected bool,
	healthStatus string,
	latencyMs *float64,
	lastHandshake *time.Time,
	cycleComplete bool,
) {
	// CRITICAL: Skip ALL overlay peers - DirectHealthChecker is the sole source of truth
	// for overlay peer health (performs REAL namespace ping tests to 8.8.8.8)
	if isOverlay {
		return
	}

	// Generate peer key
	peerKey := psm.getPeerKey(publicKey, peerName, isOverlay)

	psm.peerStatesMu.Lock()
	state, exists := psm.peerStates[peerKey]

	if !exists {
		// New peer - create initial state
		state = &PeerStatusState{
			PublicKey:         publicKey,
			PeerName:          peerName,
			IsOverlay:         isOverlay,
			IsConnected:       isConnected,
			HealthStatus:      healthStatus,
			LastUpdate:        time.Now(),
			HistoricalLatency: make([]float64, 0, 5),
			LastHandshake:     lastHandshake, // CRITICAL: Set handshake from initial data
		}

		// Set latency if provided
		if latencyMs != nil {
			state.LatencyMs = *latencyMs
			state.HistoricalLatency = append(state.HistoricalLatency, *latencyMs)
		}

		// Try to get peer ID from database
		state.PeerID = psm.lookupPeerID(publicKey, peerName, isOverlay)

		psm.peerStates[peerKey] = state
		log.Printf("[PeerStatusManager] New peer registered: %s (overlay=%v, connected=%v)", peerKey, isOverlay, isConnected)

		// CONSERVATIVE: Only queue DB write for CONNECTED peers
		// This prevents writing is_connected=false from stale initial data
		// Disconnected peers will be updated when they actually connect
		if isConnected {
			initialUpdate := &PeerStatusUpdate{
				PeerKey:      peerKey,
				PeerID:       state.PeerID,
				PublicKey:    publicKey,
				PeerName:     peerName,
				IsOverlay:    isOverlay,
				IsConnected:  isConnected,
				HealthStatus: healthStatus,
				Timestamp:    time.Now(),
			}
			if latencyMs != nil {
				initialUpdate.LatencyMs = latencyMs
			}
			if lastHandshake != nil {
				initialUpdate.LastHandshake = lastHandshake
			}
			psm.peerStatesMu.Unlock()

			// Queue the initial write for connected peers only
			psm.queueUpdate(initialUpdate)
			log.Printf("[PeerStatusManager] Queued initial DB write for connected peer %s", peerKey)
			return // Initial state written, no need for further processing this cycle
		}

		psm.peerStatesMu.Unlock()
		log.Printf("[PeerStatusManager] Skipped initial DB write for disconnected peer %s (will update when connected)", peerKey)
		return
	}
	psm.peerStatesMu.Unlock()

	// Update latency history for multi-factor scoring
	if latencyMs != nil {
		psm.updateLatencyHistory(peerKey, *latencyMs)
	}

	// Ignore incomplete cycle data for health decisions
	if !cycleComplete && source == SourceMetricsWriter {
		log.Printf("[PeerStatusManager] Ignoring incomplete cycle data for %s from %s", peerKey, source)
		return
	}

	// Calculate multi-factor health score
	calculatedHealth := psm.calculateHealthStatus(peerKey, isConnected, latencyMs, lastHandshake)

	// Check if status actually changed
	psm.peerStatesMu.RLock()
	currentState := psm.peerStates[peerKey]
	connectionChanged := currentState.IsConnected != isConnected
	healthChanged := currentState.HealthStatus != calculatedHealth
	psm.peerStatesMu.RUnlock()

	if !connectionChanged && !healthChanged {
		// No change - just update timestamp
		psm.peerStatesMu.Lock()
		psm.peerStates[peerKey].LastUpdate = time.Now()
		if latencyMs != nil {
			psm.peerStates[peerKey].LatencyMs = *latencyMs
		}
		if lastHandshake != nil {
			psm.peerStates[peerKey].LastHandshake = lastHandshake
		}
		psm.peerStatesMu.Unlock()
		return
	}

	// Status changed - apply debouncing
	psm.handleStatusChange(peerKey, currentState, isConnected, calculatedHealth, latencyMs, lastHandshake, connectionChanged, healthChanged)
}

// handleStatusChange applies debounce logic to status changes
func (psm *PeerStatusManager) handleStatusChange(
	peerKey string,
	currentState *PeerStatusState,
	newConnected bool,
	newHealth string,
	latencyMs *float64,
	lastHandshake *time.Time,
	connectionChanged bool,
	healthChanged bool,
) {
	psm.pendingChangesMu.Lock()
	defer psm.pendingChangesMu.Unlock()

	// Check for existing pending change
	if pending, exists := psm.pendingChanges[peerKey]; exists {
		// Cancel existing timer
		if pending.StabilizeTimer != nil {
			pending.StabilizeTimer.Stop()
		}

		// Check if status reverted back to original
		if newConnected == pending.OldConnected && newHealth == pending.OldHealth {
			// Flap detected - suppress notification
			delete(psm.pendingChanges, peerKey)
			log.Printf("[PeerStatusManager] Flap suppressed for %s: reverted to original state", peerKey)
			return
		}

		// Update pending change with new values
		pending.NewConnected = newConnected
		pending.NewHealth = newHealth
		if latencyMs != nil {
			pending.LatencyMs = *latencyMs
		}
		pending.DetectedAt = time.Now()
	} else {
		// New pending change
		var lat float64
		if latencyMs != nil {
			lat = *latencyMs
		}
		psm.pendingChanges[peerKey] = &PendingStatusChange{
			PeerKey:      peerKey,
			OldConnected: currentState.IsConnected,
			NewConnected: newConnected,
			OldHealth:    currentState.HealthStatus,
			NewHealth:    newHealth,
			LatencyMs:    lat,
			DetectedAt:   time.Now(),
		}
	}

	// Determine debounce duration based on change type
	var debounceTime time.Duration
	if connectionChanged && healthChanged {
		debounceTime = psm.healthDebounceTime // Use longer debounce for combined changes
		psm.pendingChanges[peerKey].ChangeType = "both"
	} else if connectionChanged {
		debounceTime = psm.connectionDebounceTime
		psm.pendingChanges[peerKey].ChangeType = "connection"
	} else {
		debounceTime = psm.healthDebounceTime
		psm.pendingChanges[peerKey].ChangeType = "health"
	}

	// Special case: Immediate disconnect after handshake timeout (3+ minutes)
	// This allows quick detection of actual disconnects while preventing flapping
	if connectionChanged && !newConnected {
		if lastHandshake != nil && time.Since(*lastHandshake) > 3*time.Minute {
			debounceTime = 5 * time.Second // Short debounce for confirmed disconnects
			log.Printf("[PeerStatusManager] Fast disconnect path for %s (handshake timeout)", peerKey)
		}
	}

	log.Printf("[PeerStatusManager] Status change pending for %s: connected=%v->%v, health=%s->%s (debounce=%v)",
		peerKey, currentState.IsConnected, newConnected, currentState.HealthStatus, newHealth, debounceTime)

	// Start stabilization timer
	pending := psm.pendingChanges[peerKey]
	pending.StabilizeTimer = time.AfterFunc(debounceTime, func() {
		psm.commitStatusChange(peerKey, lastHandshake)
	})
}

// commitStatusChange finalizes a status change after stabilization period
func (psm *PeerStatusManager) commitStatusChange(peerKey string, lastHandshake *time.Time) {
	psm.pendingChangesMu.Lock()
	pending, exists := psm.pendingChanges[peerKey]
	if !exists {
		psm.pendingChangesMu.Unlock()
		return
	}

	// Copy values before deleting
	newConnected := pending.NewConnected
	newHealth := pending.NewHealth
	latencyMs := pending.LatencyMs
	oldHealth := pending.OldHealth

	delete(psm.pendingChanges, peerKey)
	psm.pendingChangesMu.Unlock()

	// Update in-memory state
	psm.peerStatesMu.Lock()
	state, exists := psm.peerStates[peerKey]
	if !exists {
		psm.peerStatesMu.Unlock()
		return
	}

	state.IsConnected = newConnected
	state.HealthStatus = newHealth
	state.LatencyMs = latencyMs
	if lastHandshake != nil {
		state.LastHandshake = lastHandshake
	}
	state.LastUpdate = time.Now()

	// Copy state for update
	update := &PeerStatusUpdate{
		PeerKey:      peerKey,
		PeerID:       state.PeerID,
		PublicKey:    state.PublicKey,
		PeerName:     state.PeerName,
		IsOverlay:    state.IsOverlay,
		IsConnected:  newConnected,
		HealthStatus: newHealth,
		Timestamp:    time.Now(),
	}
	if latencyMs > 0 {
		update.LatencyMs = &latencyMs
	}
	if lastHandshake != nil {
		update.LastHandshake = lastHandshake
	}

	psm.peerStatesMu.Unlock()

	log.Printf("[PeerStatusManager] Status STABILIZED for %s: connected=%v, health=%s (latency=%.1fms)",
		peerKey, newConnected, newHealth, latencyMs)

	// Queue for batch database write
	psm.queueUpdate(update)

	// Trigger health change callback if health changed
	if oldHealth != newHealth && psm.onHealthChange != nil {
		psm.onHealthChange(ExitHealthChangeEvent{
			PeerName:  state.PeerName,
			PeerID:    state.PeerID,
			OldStatus: oldHealth,
			NewStatus: newHealth,
			LatencyMs: latencyMs,
			Timestamp: time.Now(),
		})
	}
}

// calculateHealthStatus determines health based on connection and traffic
// Simple logic: connected with traffic = healthy, connected without traffic = degraded, not connected = offline
func (psm *PeerStatusManager) calculateHealthStatus(
	peerKey string,
	isConnected bool,
	latencyMs *float64,
	lastHandshake *time.Time,
) string {
	// Not connected = offline
	if !isConnected {
		return "offline"
	}

	// Connected - check if there's recent handshake (indicates active tunnel)
	if lastHandshake != nil {
		secondsAgo := time.Since(*lastHandshake).Seconds()
		// Handshake within 3 minutes = healthy (tunnel is active)
		if secondsAgo < 180 {
			return "healthy"
		}
		// Handshake older than 3 minutes but still marked connected = degraded
		return "degraded"
	}

	// No handshake data but marked as connected = degraded
	return "degraded"
}

// calculateHealthStatusFromState determines health status from a state object
// Simple logic: connected with recent handshake = healthy, otherwise degraded/offline
func (psm *PeerStatusManager) calculateHealthStatusFromState(state *PeerStatusState, latencyMs *float64) string {
	// Not connected = offline
	if !state.IsConnected {
		return "offline"
	}

	// Connected - check if there's recent handshake (indicates active tunnel)
	if state.LastHandshake != nil {
		secondsAgo := time.Since(*state.LastHandshake).Seconds()
		// Handshake within 3 minutes = healthy (tunnel is active)
		if secondsAgo < 180 {
			return "healthy"
		}
		// Handshake older than 3 minutes but still marked connected = degraded
		return "degraded"
	}

	// No handshake data but marked as connected = degraded
	return "degraded"
}

// updateLatencyHistory adds a latency measurement to the history
func (psm *PeerStatusManager) updateLatencyHistory(peerKey string, latency float64) {
	psm.peerStatesMu.Lock()
	defer psm.peerStatesMu.Unlock()

	state, exists := psm.peerStates[peerKey]
	if !exists {
		return
	}

	// Keep only last 5 measurements
	state.HistoricalLatency = append(state.HistoricalLatency, latency)
	if len(state.HistoricalLatency) > 5 {
		state.HistoricalLatency = state.HistoricalLatency[1:]
	}
}

// queueUpdate adds an update to the batch queue
func (psm *PeerStatusManager) queueUpdate(update *PeerStatusUpdate) {
	psm.updateQueueMu.Lock()
	psm.updateQueue = append(psm.updateQueue, update)
	psm.updateQueueMu.Unlock()
}

// batchWriterLoop periodically flushes the update queue to the database
// Also performs periodic full sync every 30 seconds to ensure DB stays fresh
func (psm *PeerStatusManager) batchWriterLoop() {
	defer psm.wg.Done()

	ticker := time.NewTicker(psm.batchInterval)
	defer ticker.Stop()

	// Periodic full sync ticker (every 30 seconds)
	syncTicker := time.NewTicker(30 * time.Second)
	defer syncTicker.Stop()

	for {
		select {
		case <-psm.stopChan:
			return
		case <-ticker.C:
			psm.flushUpdateQueue()
		case <-syncTicker.C:
			psm.syncAllPeersToDatabase()
		}
	}
}

// syncAllPeersToDatabase writes current state of RECENTLY UPDATED peers to the database
// CONSERVATIVE: Only sync peers that have been updated in the last 60 seconds
// This prevents stale in-memory state from overwriting correct database values
func (psm *PeerStatusManager) syncAllPeersToDatabase() {
	psm.peerStatesMu.RLock()
	peerCount := len(psm.peerStates)
	if peerCount == 0 {
		psm.peerStatesMu.RUnlock()
		return
	}

	// Only sync peers with RECENT updates (within last 60 seconds)
	// This prevents stale in-memory state from overwriting correct database values
	recentThreshold := time.Now().Add(-60 * time.Second)

	// Copy all peer states for sync and calculate health status
	updates := make([]*PeerStatusUpdate, 0, peerCount)
	skippedCount := 0
	for peerKey, state := range psm.peerStates {
		// CRITICAL: Skip peers that haven't been updated recently
		// This prevents writing stale is_connected=false values to the database
		if state.LastUpdate.Before(recentThreshold) {
			skippedCount++
			continue
		}

		// Calculate current health status (don't use potentially stale stored value)
		var latencyPtr *float64
		if state.LatencyMs > 0 {
			lat := state.LatencyMs
			latencyPtr = &lat
		}
		healthStatus := psm.calculateHealthStatusFromState(state, latencyPtr)

		update := &PeerStatusUpdate{
			PeerKey:      peerKey,
			PeerID:       state.PeerID,
			PublicKey:    state.PublicKey,
			PeerName:     state.PeerName,
			IsOverlay:    state.IsOverlay,
			IsConnected:  state.IsConnected,
			HealthStatus: healthStatus,
			Timestamp:    time.Now(),
		}
		if latencyPtr != nil {
			update.LatencyMs = latencyPtr
		}
		if state.LastHandshake != nil {
			update.LastHandshake = state.LastHandshake
		}
		updates = append(updates, update)
	}
	psm.peerStatesMu.RUnlock()

	if len(updates) == 0 {
		log.Printf("[PeerStatusManager] Periodic sync: no recent updates (skipped %d stale peers)", skippedCount)
		return
	}

	log.Printf("[PeerStatusManager] Periodic sync: writing %d peer states to database (skipped %d stale)", len(updates), skippedCount)

	// Write all updates to database
	for _, update := range updates {
		if update.IsOverlay {
			psm.writeOverlayPeerStatus(update)
		} else {
			psm.writeRegularPeerStatus(update)
		}
	}

	log.Printf("[PeerStatusManager] Periodic sync complete: %d peers synced", len(updates))
}

// flushUpdateQueue writes all pending updates to the database
func (psm *PeerStatusManager) flushUpdateQueue() {
	psm.updateQueueMu.Lock()
	if len(psm.updateQueue) == 0 {
		psm.updateQueueMu.Unlock()
		return
	}

	// Take all updates and clear queue
	updates := psm.updateQueue
	psm.updateQueue = make([]*PeerStatusUpdate, 0)
	psm.updateQueueMu.Unlock()

	log.Printf("[PeerStatusManager] Flushing %d status updates to database", len(updates))

	// Write each update to database
	for _, update := range updates {
		if update.IsOverlay {
			psm.writeOverlayPeerStatus(update)
		} else {
			psm.writeRegularPeerStatus(update)
		}
	}
}

// writeRegularPeerStatus writes status for regular WireGuard peers
// CRITICAL: Excludes overlay_providers peers - their health is managed by DirectHealthChecker
func (psm *PeerStatusManager) writeRegularPeerStatus(update *PeerStatusUpdate) {
	query := `
		UPDATE wireguard_peers
		SET is_connected = $1,
		    health_status = $2,
		    updated_at = NOW()
	`
	args := []interface{}{update.IsConnected, update.HealthStatus}
	argIdx := 3

	if update.LatencyMs != nil {
		query += `, latency_ms = $` + string(rune('0'+argIdx))
		args = append(args, *update.LatencyMs)
		argIdx++
	}

	if update.LastHandshake != nil {
		query += `, last_handshake = $` + string(rune('0'+argIdx))
		args = append(args, *update.LastHandshake)
		argIdx++
	}

	// CRITICAL: Use PeerID (unique) when available to avoid public key collision
	// Same public key can exist on multiple interfaces (e.g., AT-PH-HOME on wgVPNProviders1 AND Homesite on wgRouter1)
	if update.PeerID > 0 {
		query += ` WHERE id = $` + string(rune('0'+argIdx))
		query += ` AND interface_id NOT IN (SELECT id FROM wireguard_interfaces WHERE interface_role = 'overlay_providers')`
		args = append(args, update.PeerID)
	} else {
		// Fallback to public_key if PeerID not available (should be rare)
		query += ` WHERE public_key = $` + string(rune('0'+argIdx))
		query += ` AND interface_id NOT IN (SELECT id FROM wireguard_interfaces WHERE interface_role = 'overlay_providers')`
		args = append(args, update.PublicKey)
		log.Printf("[PeerStatusManager] WARN: Using public_key fallback for %s - may cause collision", update.PublicKey[:8])
	}

	_, err := psm.db.Exec(query, args...)
	if err != nil {
		log.Printf("[PeerStatusManager] Failed to update peer %s: %v", update.PublicKey[:8], err)
	}
}

// writeOverlayPeerStatus writes status for overlay/namespace peers
// DISABLED: DirectHealthChecker now handles overlay peer health with REAL ping tests
func (psm *PeerStatusManager) writeOverlayPeerStatus(update *PeerStatusUpdate) {
	// Skip overlay peers - DirectHealthChecker is the sole source of truth for overlay health
	// This prevents the broken multi-factor scoring from overwriting correct ping-based health
	return

	query := `
		UPDATE wireguard_peers
		SET is_connected = $1,
		    is_active = $1,
		    health_status = $2,
		    last_health_check = $3,
		    updated_at = NOW()
	`
	args := []interface{}{update.IsConnected, update.HealthStatus, update.Timestamp}
	argIdx := 4

	if update.LatencyMs != nil {
		query += `, latency_ms = $` + string(rune('0'+argIdx))
		args = append(args, *update.LatencyMs)
		argIdx++
	}

	if update.LastHandshake != nil {
		query += `, last_handshake = $` + string(rune('0'+argIdx))
		args = append(args, *update.LastHandshake)
		argIdx++
	}

	query += ` WHERE peer_name = $` + string(rune('0'+argIdx)) + ` AND network_namespace IS NOT NULL`
	args = append(args, update.PeerName)

	result, err := psm.db.Exec(query, args...)
	if err != nil {
		log.Printf("[PeerStatusManager] Failed to update overlay peer %s: %v", update.PeerName, err)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected > 0 {
		log.Printf("[PeerStatusManager] Updated overlay peer %s: connected=%v, health=%s",
			update.PeerName, update.IsConnected, update.HealthStatus)

		// Log to overlay_endpoint_history
		psm.logOverlayHealthChange(update)
	}
}

// logOverlayHealthChange logs health changes to the history table
func (psm *PeerStatusManager) logOverlayHealthChange(update *PeerStatusUpdate) {
	// Extract country code from peer name
	var exitCountry *string
	if len(update.PeerName) >= 2 {
		countryCode := update.PeerName[:2]
		if countryCode[0] >= 'A' && countryCode[0] <= 'Z' && countryCode[1] >= 'A' && countryCode[1] <= 'Z' {
			exitCountry = &countryCode
		}
	}

	_, err := psm.db.Exec(`
		INSERT INTO overlay_endpoint_history
		(event_type, peer_id, peer_name, new_status, latency_ms, trigger_reason, exit_country)
		VALUES ('health_change', $1, $2, $3, $4, 'peer_status_manager', $5)
	`, update.PeerID, update.PeerName, update.HealthStatus, update.LatencyMs, exitCountry)

	if err != nil {
		log.Printf("[PeerStatusManager] Failed to log overlay history for %s: %v", update.PeerName, err)
	}
}

// getPeerKey generates a unique key for a peer
func (psm *PeerStatusManager) getPeerKey(publicKey, peerName string, isOverlay bool) string {
	if isOverlay && peerName != "" {
		return "overlay:" + peerName
	}
	if publicKey != "" {
		if len(publicKey) > 12 {
			return "peer:" + publicKey[:12]
		}
		return "peer:" + publicKey
	}
	return "unknown:" + peerName
}

// lookupPeerID retrieves the peer ID from the database
func (psm *PeerStatusManager) lookupPeerID(publicKey, peerName string, isOverlay bool) int {
	var peerID int
	var err error

	if isOverlay && peerName != "" {
		err = psm.db.QueryRow(`
			SELECT id FROM wireguard_peers
			WHERE peer_name = $1 AND network_namespace IS NOT NULL
		`, peerName).Scan(&peerID)
	} else if publicKey != "" {
		err = psm.db.QueryRow(`
			SELECT id FROM wireguard_peers WHERE public_key = $1
		`, publicKey).Scan(&peerID)
	}

	if err != nil {
		return 0
	}
	return peerID
}

// GetPeerState returns the current state of a peer (for debugging/monitoring)
func (psm *PeerStatusManager) GetPeerState(peerKey string) (*PeerStatusState, bool) {
	psm.peerStatesMu.RLock()
	defer psm.peerStatesMu.RUnlock()

	state, exists := psm.peerStates[peerKey]
	if !exists {
		return nil, false
	}

	// Return a copy to prevent race conditions
	stateCopy := *state
	return &stateCopy, true
}

// GetStats returns statistics about the peer status manager
func (psm *PeerStatusManager) GetStats() map[string]interface{} {
	psm.peerStatesMu.RLock()
	totalPeers := len(psm.peerStates)
	connectedCount := 0
	healthyCount := 0
	for _, state := range psm.peerStates {
		if state.IsConnected {
			connectedCount++
		}
		if state.HealthStatus == "healthy" {
			healthyCount++
		}
	}
	psm.peerStatesMu.RUnlock()

	psm.pendingChangesMu.Lock()
	pendingChanges := len(psm.pendingChanges)
	psm.pendingChangesMu.Unlock()

	psm.updateQueueMu.Lock()
	queuedUpdates := len(psm.updateQueue)
	psm.updateQueueMu.Unlock()

	return map[string]interface{}{
		"total_peers":     totalPeers,
		"connected":       connectedCount,
		"healthy":         healthyCount,
		"pending_changes": pendingChanges,
		"queued_updates":  queuedUpdates,
	}
}

package main

import (
	"context"
	"database/sql"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// PeerStatusManager provides centralized, debounced peer status management
// This eliminates race conditions from multiple concurrent status update sources
type PeerStatusManager struct {
	db *sql.DB

	// In-memory state tracking for all peers
	// Key: agent + interface + public key (peer_name for overlay peers). A site
	// router may use one key on several tunnels, so the key alone is not an identity.
	peerStates   map[string]*PeerStatusState
	peerStatesMu sync.RWMutex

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

	// Called (in its own goroutine) when a peer's connection is confirmed LOST
	// after debouncing. Overlay provider exits show up here as a regular peer of
	// their own namespaced interface, so this is the fastest signal that an exit's
	// tunnel died; the receiver decides whether the interface is an exit.
	onConnectionLost func(agentID, interfaceName string)
}

// PeerStatusState tracks the current known state of a peer
type PeerStatusState struct {
	PeerID            int
	AgentID           string
	InterfaceName     string
	PublicKey         string
	PeerName          string
	IsOverlay         bool
	IsConnected       bool
	HealthStatus      string
	LatencyMs         float64
	LastHandshake     *time.Time
	LastUpdate        time.Time
	ConsecutiveFails  int       // Track consecutive ping failures
	HistoricalLatency []float64 // Last 5 latency measurements for scoring
}

// PendingStatusChange tracks a status change waiting for stabilization
type PendingStatusChange struct {
	PeerKey        string
	OldConnected   bool
	NewConnected   bool
	OldHealth      string
	NewHealth      string
	LatencyMs      float64
	DetectedAt     time.Time
	StabilizeTimer *time.Timer
	ChangeType     string // "connection", "health", "both"
}

// PeerStatusUpdate represents a batched status update for the database
type PeerStatusUpdate struct {
	PeerKey       string
	PeerID        int
	AgentID       string
	InterfaceName string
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
	SourceMetricsWriter  StatusUpdateSource = "metrics_writer"
	SourceTrafficHandler StatusUpdateSource = "traffic_handler"
	SourceSyncHandler    StatusUpdateSource = "sync_handler"
	SourceOverlayStatus  StatusUpdateSource = "overlay_status"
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

	logger.Info("[PeerStatusManager] Initialized with debounce: connection=%v, health=%v, batch=%v",
		psm.connectionDebounceTime, psm.healthDebounceTime, psm.batchInterval)

	return psm
}

// SetHealthChangeCallback sets the callback for health status change broadcasts
func (psm *PeerStatusManager) SetHealthChangeCallback(callback func(event ExitHealthChangeEvent)) {
	psm.onHealthChange = callback
}

// SetConnectionLostCallback sets the callback for confirmed connection losses.
func (psm *PeerStatusManager) SetConnectionLostCallback(callback func(agentID, interfaceName string)) {
	psm.onConnectionLost = callback
}

// Stop gracefully shuts down the peer status manager
func (psm *PeerStatusManager) Stop() {
	close(psm.stopChan)
	psm.wg.Wait()

	// Flush any remaining updates
	psm.flushUpdateQueue()

	logger.Info("[PeerStatusManager] Shutdown complete")
}

// UpdatePeerStatus is the single entry point for ALL peer status updates
// This replaces all direct database updates from various handlers
func (psm *PeerStatusManager) UpdatePeerStatus(
	source StatusUpdateSource,
	agentID string,
	interfaceName string,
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
	peerKey := psm.getPeerKey(agentID, interfaceName, publicKey, peerName, isOverlay)

	psm.peerStatesMu.Lock()
	_, exists := psm.peerStates[peerKey]

	if !exists {
		// Callers may leave health to this manager (the traffic path passes "").
		// An empty value violates wireguard_peers_health_status_check on the
		// initial write, and it would make the next cycle register a spurious
		// health change, so derive it here exactly as later cycles do.
		if healthStatus == "" {
			healthStatus = psm.calculateHealthStatus(peerKey, isConnected, latencyMs, lastHandshake)
		}

		// New peer - create initial state
		state := &PeerStatusState{
			AgentID:           agentID,
			InterfaceName:     interfaceName,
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
		state.PeerID = psm.lookupPeerID(agentID, interfaceName, publicKey, peerName, isOverlay)

		psm.peerStates[peerKey] = state
		logger.Info("[PeerStatusManager] New peer registered: %s (overlay=%v, connected=%v)", peerKey, isOverlay, isConnected)

		// CONSERVATIVE: Only queue DB write for CONNECTED peers
		// This prevents writing is_connected=false from stale initial data
		// Disconnected peers will be updated when they actually connect
		if isConnected {
			initialUpdate := &PeerStatusUpdate{
				PeerKey:       peerKey,
				PeerID:        state.PeerID,
				AgentID:       agentID,
				InterfaceName: interfaceName,
				PublicKey:     publicKey,
				PeerName:      peerName,
				IsOverlay:     isOverlay,
				IsConnected:   isConnected,
				HealthStatus:  healthStatus,
				Timestamp:     time.Now(),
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
			logger.Info("[PeerStatusManager] Queued initial DB write for connected peer %s", peerKey)
			return // Initial state written, no need for further processing this cycle
		}

		psm.peerStatesMu.Unlock()
		logger.Info("[PeerStatusManager] Skipped initial DB write for disconnected peer %s (will update when connected)", peerKey)
		return
	}
	psm.peerStatesMu.Unlock()

	// Update latency history for multi-factor scoring
	if latencyMs != nil {
		psm.updateLatencyHistory(peerKey, *latencyMs)
	}

	// Ignore incomplete cycle data for health decisions
	if !cycleComplete && source == SourceMetricsWriter {
		logger.Info("[PeerStatusManager] Ignoring incomplete cycle data for %s from %s", peerKey, source)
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
		// The peer is (again) in its known state. A change that is still waiting
		// was a short interruption: without this it was committed all the same,
		// and one report without a handshake took a working exit out of use.
		psm.dropPendingChange(peerKey)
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

// dropPendingChange withdraws a change that has not been committed yet.
func (psm *PeerStatusManager) dropPendingChange(peerKey string) {
	psm.pendingChangesMu.Lock()
	defer psm.pendingChangesMu.Unlock()
	pending, exists := psm.pendingChanges[peerKey]
	if !exists {
		return
	}
	if pending.StabilizeTimer != nil {
		pending.StabilizeTimer.Stop()
	}
	delete(psm.pendingChanges, peerKey)
	logger.Info("[PeerStatusManager] Flap suppressed for %s: reverted to original state", peerKey)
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
		// A report that confirms the pending change keeps its timer running:
		// the change commits once it has been stable for the debounce time
		// since it was FIRST seen. Restarting the timer on every confirming
		// report meant a peer reporting more often than the debounce time
		// (every 2-16 s) never committed its return to online.
		if pending.StabilizeTimer != nil && pending.NewConnected == newConnected && pending.NewHealth == newHealth {
			if latencyMs != nil {
				pending.LatencyMs = *latencyMs
			}
			return
		}
		// Cancel existing timer
		if pending.StabilizeTimer != nil {
			pending.StabilizeTimer.Stop()
		}

		// Check if status reverted back to original
		if newConnected == pending.OldConnected && newHealth == pending.OldHealth {
			// Flap detected - suppress notification
			delete(psm.pendingChanges, peerKey)
			logger.Info("[PeerStatusManager] Flap suppressed for %s: reverted to original state", peerKey)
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
	switch {
	case connectionChanged && healthChanged:
		debounceTime = psm.healthDebounceTime // Use longer debounce for combined changes
		psm.pendingChanges[peerKey].ChangeType = "both"
	case connectionChanged:
		debounceTime = psm.connectionDebounceTime
		psm.pendingChanges[peerKey].ChangeType = "connection"
	default:
		debounceTime = psm.healthDebounceTime
		psm.pendingChanges[peerKey].ChangeType = "health"
	}

	// Special case: Immediate disconnect after handshake timeout (3+ minutes)
	// This allows quick detection of actual disconnects while preventing flapping
	if connectionChanged && !newConnected {
		if lastHandshake != nil && time.Since(*lastHandshake) > 3*time.Minute {
			debounceTime = 5 * time.Second // Short debounce for confirmed disconnects
			logger.Info("[PeerStatusManager] Fast disconnect path for %s (handshake timeout)", peerKey)
		}
	}

	logger.Info("[PeerStatusManager] Status change pending for %s: connected=%v->%v, health=%s->%s (debounce=%v)",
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
	oldConnected := pending.OldConnected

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
		PeerKey:       peerKey,
		PeerID:        state.PeerID,
		AgentID:       state.AgentID,
		InterfaceName: state.InterfaceName,
		PublicKey:     state.PublicKey,
		PeerName:      state.PeerName,
		IsOverlay:     state.IsOverlay,
		IsConnected:   newConnected,
		HealthStatus:  newHealth,
		Timestamp:     time.Now(),
	}
	if latencyMs > 0 {
		update.LatencyMs = &latencyMs
	}
	if lastHandshake != nil {
		update.LastHandshake = lastHandshake
	}

	psm.peerStatesMu.Unlock()

	logger.Info("[PeerStatusManager] Status STABILIZED for %s: connected=%v, health=%s (latency=%.1fms)",
		peerKey, newConnected, newHealth, latencyMs)

	// Queue for batch database write
	psm.queueUpdate(update)

	// A confirmed connection loss is reported once, on the true -> false edge only.
	if oldConnected && !newConnected && psm.onConnectionLost != nil {
		go psm.onConnectionLost(update.AgentID, update.InterfaceName)
	}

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
			PeerKey:       peerKey,
			PeerID:        state.PeerID,
			AgentID:       state.AgentID,
			InterfaceName: state.InterfaceName,
			PublicKey:     state.PublicKey,
			PeerName:      state.PeerName,
			IsOverlay:     state.IsOverlay,
			IsConnected:   state.IsConnected,
			HealthStatus:  healthStatus,
			Timestamp:     time.Now(),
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
		logger.Info("[PeerStatusManager] Periodic sync: no recent updates (skipped %d stale peers)", skippedCount)
		return
	}

	logger.Info("[PeerStatusManager] Periodic sync: writing %d peer states to database (skipped %d stale)", len(updates), skippedCount)

	// Write all updates to database
	for _, update := range updates {
		if update.IsOverlay {
			psm.writeOverlayPeerStatus(update)
		} else {
			psm.writeRegularPeerStatus(update)
		}
	}

	logger.Info("[PeerStatusManager] Periodic sync complete: %d peers synced", len(updates))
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

	logger.Info("[PeerStatusManager] Flushing %d status updates to database", len(updates))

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

	// The row is addressed by its id ONLY. The id is resolved from agent +
	// interface + public key (lookupPeerID); a public key alone is not unique,
	// because one site router may use the same key for its site-to-site tunnel
	// and for the provider exits it serves. Without an id nothing is written.
	if update.PeerID <= 0 {
		update.PeerID = psm.resolvePeerID(update)
		if update.PeerID <= 0 {
			logger.Debug("[PeerStatusManager] No peer row for %s, status not written", update.PeerKey)
			return
		}
	}
	query += ` WHERE id = $` + string(rune('0'+argIdx))
	query += ` AND interface_id NOT IN (SELECT id FROM wireguard_interfaces WHERE interface_role = 'overlay_providers')`
	args = append(args, update.PeerID)

	res, err := psm.db.ExecContext(context.Background(), query, args...)
	if err != nil {
		logger.Info("[PeerStatusManager] Failed to update peer %s: %v", update.PeerKey, err)
		return
	}
	// A cached id can go stale when the peer is deleted and re-created. Look it
	// up again once and retry with the new id.
	if n, rerr := res.RowsAffected(); rerr == nil && n == 0 {
		staleID := update.PeerID
		if newID := psm.resolvePeerID(update); newID > 0 && newID != staleID {
			args[len(args)-1] = newID
			if _, err := psm.db.ExecContext(context.Background(), query, args...); err != nil {
				logger.Info("[PeerStatusManager] Failed to update peer %s: %v", update.PeerKey, err)
			}
		}
	}
}

// resolvePeerID looks the peer row up again for an update and stores the result
// in the in-memory state, so later writes use it.
func (psm *PeerStatusManager) resolvePeerID(update *PeerStatusUpdate) int {
	id := psm.lookupPeerID(update.AgentID, update.InterfaceName, update.PublicKey, update.PeerName, update.IsOverlay)
	psm.peerStatesMu.Lock()
	if state, ok := psm.peerStates[update.PeerKey]; ok {
		state.PeerID = id
	}
	psm.peerStatesMu.Unlock()
	return id
}

// writeOverlayPeerStatus writes status for overlay/namespace peers
// DISABLED: DirectHealthChecker now handles overlay peer health with REAL ping tests
// This function intentionally does nothing -- overlay health is managed by DirectHealthChecker
func (psm *PeerStatusManager) writeOverlayPeerStatus(update *PeerStatusUpdate) {
	// Skip overlay peers - DirectHealthChecker is the sole source of truth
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

	_, err := psm.db.ExecContext(context.Background(), `
		INSERT INTO overlay_endpoint_history
		(event_type, peer_id, peer_name, new_status, latency_ms, trigger_reason, exit_country)
		VALUES ('health_change', $1, $2, $3, $4, 'peer_status_manager', $5)
	`, update.PeerID, update.PeerName, update.HealthStatus, update.LatencyMs, exitCountry)

	if err != nil {
		logger.Info("[PeerStatusManager] Failed to log overlay history for %s: %v", update.PeerName, err)
	}
}

// getPeerKey generates a unique key for a peer
func (psm *PeerStatusManager) getPeerKey(agentID, interfaceName, publicKey, peerName string, isOverlay bool) string {
	if isOverlay && peerName != "" {
		return "overlay:" + peerName
	}
	if publicKey != "" {
		return "peer:" + agentID + "|" + interfaceName + "|" + publicKey
	}
	return "unknown:" + peerName
}

// lookupPeerID retrieves the peer ID from the database. A regular peer is
// identified by the reporting agent, the interface name and the public key;
// peers on overlay_providers interfaces are never returned (their health is
// owned by DirectHealthChecker). Returns 0 when no unique row is known.
func (psm *PeerStatusManager) lookupPeerID(agentID, interfaceName, publicKey, peerName string, isOverlay bool) int {
	var peerID int
	var err error

	switch {
	case isOverlay && peerName != "":
		err = psm.db.QueryRowContext(context.Background(), `
			SELECT id FROM wireguard_peers
			WHERE peer_name = $1 AND network_namespace IS NOT NULL
		`, peerName).Scan(&peerID)
	case publicKey != "" && agentID != "" && interfaceName != "":
		err = psm.db.QueryRowContext(context.Background(), `
			SELECT wp.id FROM wireguard_peers wp
			JOIN wireguard_interfaces wi ON wi.id = wp.interface_id
			WHERE wp.public_key = $1 AND wi.agent_id = $2 AND wi.interface_name = $3
			AND wi.interface_role IS DISTINCT FROM 'overlay_providers'
			ORDER BY wp.id
			LIMIT 1
		`, publicKey, agentID, interfaceName).Scan(&peerID)
	default:
		return 0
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

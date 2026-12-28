package main

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// exitRecoveryTimeout covers a restart on the site: OpenVPN waits 15 seconds for
// its handshake, and WireGuard may try several server addresses.
const exitRecoveryTimeout = 90 * time.Second

// ExitRecoveryWorker has failed exits restarted by the site they run on. It
// decides when to try; the site's agent does the restart.
type ExitRecoveryWorker struct {
	db       *sql.DB
	stopChan chan struct{}
	wg       sync.WaitGroup

	// recoverOnSite asks the site to restart the exit and waits for the result
	recoverOnSite func(agentID, exitType, exitName string) error

	// Track recovery attempts to avoid infinite loops
	recoveryAttempts map[string]*RecoveryAttempt
	attemptsMu       sync.Mutex

	// Configuration
	maxRetries     int           // Max recovery attempts before giving up
	retryInterval  time.Duration // Time between retry attempts
	cooldownPeriod time.Duration // Cooldown after max retries before trying again
}

// RecoveryAttempt tracks recovery attempts for an exit
type RecoveryAttempt struct {
	ExitType    string
	AgentID     string
	PeerName    string
	Attempts    int
	LastAttempt time.Time
	LastSuccess time.Time
	InCooldown  bool
}

// NewExitRecoveryWorker creates a new recovery worker
func NewExitRecoveryWorker(db *sql.DB, recoverOnSite func(agentID, exitType, exitName string) error) *ExitRecoveryWorker {
	return &ExitRecoveryWorker{
		db:               db,
		recoverOnSite:    recoverOnSite,
		stopChan:         make(chan struct{}),
		recoveryAttempts: make(map[string]*RecoveryAttempt),
		maxRetries:       3,
		retryInterval:    2 * time.Minute,
		cooldownPeriod:   15 * time.Minute,
	}
}

// Start begins the recovery worker
func (erw *ExitRecoveryWorker) Start() {
	erw.wg.Add(1)
	go erw.recoveryLoop()
	logger.Info("[ExitRecoveryWorker] Started - auto-recovery for failed exits (max %d retries, %v cooldown)",
		erw.maxRetries, erw.cooldownPeriod)
}

// Stop gracefully stops the recovery worker
func (erw *ExitRecoveryWorker) Stop() {
	close(erw.stopChan)
	erw.wg.Wait()
	logger.Info("[ExitRecoveryWorker] Stopped")
}

// recoveryLoop periodically checks for exits needing recovery
func (erw *ExitRecoveryWorker) recoveryLoop() {
	defer erw.wg.Done()

	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			erw.checkAndRecoverExits()
		case <-erw.stopChan:
			return
		}
	}
}

// TriggerRecovery starts the recovery of an offline exit, unless it was tried a
// moment ago or is in its cooldown. Exits of two sites may have the same name.
func (erw *ExitRecoveryWorker) TriggerRecovery(exitType, agentID, peerName string) {
	key := exitType + ":" + agentID + ":" + peerName

	erw.attemptsMu.Lock()
	defer erw.attemptsMu.Unlock()

	attempt, exists := erw.recoveryAttempts[key]
	if !exists {
		attempt = &RecoveryAttempt{
			ExitType: exitType,
			AgentID:  agentID,
			PeerName: peerName,
		}
		erw.recoveryAttempts[key] = attempt
	}

	// Check if in cooldown
	if attempt.InCooldown && time.Since(attempt.LastAttempt) < erw.cooldownPeriod {
		return
	}

	// Reset cooldown if period has passed
	if attempt.InCooldown && time.Since(attempt.LastAttempt) >= erw.cooldownPeriod {
		attempt.InCooldown = false
		attempt.Attempts = 0
		logger.Info("[ExitRecoveryWorker] %s %s: cooldown expired, resetting attempts", exitType, peerName)
	}

	// Check max retries
	if attempt.Attempts >= erw.maxRetries {
		attempt.InCooldown = true
		logger.Info("[ExitRecoveryWorker] %s %s: max retries (%d) reached, entering cooldown for %v",
			exitType, peerName, erw.maxRetries, erw.cooldownPeriod)
		return
	}

	// Don't retry too quickly
	if time.Since(attempt.LastAttempt) < erw.retryInterval {
		return
	}

	// Attempt recovery
	go erw.recoverExit(attempt)
}

// checkAndRecoverExits checks all offline exits and attempts recovery
func (erw *ExitRecoveryWorker) checkAndRecoverExits() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Get offline WireGuard exits
	wgExits, err := erw.getOfflineWireGuardExits(ctx)
	if err != nil {
		logger.Info("[ExitRecoveryWorker] Failed to get offline WG exits: %v", err)
	}

	// Get offline OpenVPN exits
	ovpnExits, err := erw.getOfflineOpenVPNExits(ctx)
	if err != nil {
		logger.Info("[ExitRecoveryWorker] Failed to get offline OVPN exits: %v", err)
	}

	recoveryCount := 0
	for _, exit := range append(wgExits, ovpnExits...) {
		erw.TriggerRecovery(exit.ExitType, exit.AgentID, exit.PeerName)
		recoveryCount++
	}

	if recoveryCount > 0 {
		logger.Info("[ExitRecoveryWorker] Triggered recovery for %d offline exits", recoveryCount)
	}
}

// recoverExit attempts to recover a single exit
func (erw *ExitRecoveryWorker) recoverExit(attempt *RecoveryAttempt) {
	erw.attemptsMu.Lock()
	attempt.Attempts++
	attempt.LastAttempt = time.Now()
	erw.attemptsMu.Unlock()

	logger.Info("[ExitRecoveryWorker] Attempting recovery for %s %s on %s (attempt %d/%d)",
		attempt.ExitType, attempt.PeerName, attempt.AgentID, attempt.Attempts, erw.maxRetries)

	err := erw.recoverOnSite(attempt.AgentID, attempt.ExitType, attempt.PeerName)
	if errors.Is(err, ErrAgentNotFound) {
		// The site is offline: that says nothing about the exit.
		erw.attemptsMu.Lock()
		attempt.Attempts--
		erw.attemptsMu.Unlock()
		logger.Info("[ExitRecoveryWorker] %s %s: site %s is not connected", attempt.ExitType, attempt.PeerName, attempt.AgentID)
		return
	}

	if err == nil {
		erw.attemptsMu.Lock()
		attempt.LastSuccess = time.Now()
		attempt.Attempts = 0
		attempt.InCooldown = false
		erw.attemptsMu.Unlock()
		logger.Info("[ExitRecoveryWorker] Successfully recovered %s %s", attempt.ExitType, attempt.PeerName)
	} else {
		logger.Info("[ExitRecoveryWorker] Failed to recover %s %s on %s (attempt %d/%d): %v",
			attempt.ExitType, attempt.PeerName, attempt.AgentID, attempt.Attempts, erw.maxRetries, err)
	}
}

// getOfflineWireGuardExits returns WireGuard exits that are offline
func (erw *ExitRecoveryWorker) getOfflineWireGuardExits(ctx context.Context) ([]ExitHealth, error) {
	rows, err := repository.NewExitRecoverySQL(erw.db).ListOfflineWireGuardExitsRows(ctx)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exits []ExitHealth
	for rows.Next() {
		var e ExitHealth
		e.ExitType = "wireguard"
		if err := rows.Scan(&e.ID, &e.PeerName, &e.Namespace, &e.CurrentStatus, &e.IsConnected, &e.AgentID); err != nil {
			continue
		}
		exits = append(exits, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return exits, nil
}

// getOfflineOpenVPNExits returns OpenVPN exits that are offline
func (erw *ExitRecoveryWorker) getOfflineOpenVPNExits(ctx context.Context) ([]ExitHealth, error) {
	rows, err := repository.NewExitRecoverySQL(erw.db).ListOfflineOpenVPNExitsRows(ctx)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exits []ExitHealth
	for rows.Next() {
		var e ExitHealth
		e.ExitType = "openvpn"
		if err := rows.Scan(&e.ID, &e.PeerName, &e.Namespace, &e.CurrentStatus, &e.IsConnected, &e.AgentID); err != nil {
			continue
		}
		exits = append(exits, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return exits, nil
}

// GetRecoveryStats returns recovery statistics
func (erw *ExitRecoveryWorker) GetRecoveryStats() map[string]interface{} {
	erw.attemptsMu.Lock()
	defer erw.attemptsMu.Unlock()

	inRecovery := 0
	inCooldown := 0
	for _, attempt := range erw.recoveryAttempts {
		if attempt.InCooldown {
			inCooldown++
		} else if attempt.Attempts > 0 {
			inRecovery++
		}
	}

	return map[string]interface{}{
		"tracked_exits": len(erw.recoveryAttempts),
		"in_recovery":   inRecovery,
		"in_cooldown":   inCooldown,
		"max_retries":   erw.maxRetries,
	}
}

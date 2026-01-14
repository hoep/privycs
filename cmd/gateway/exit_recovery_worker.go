package main

import (
	"context"
	"database/sql"
	"log"
	"os/exec"
	"sync"
	"time"
)

// ExitRecoveryWorker attempts to recover failed exit points
// by restarting WireGuard interfaces or OpenVPN processes
type ExitRecoveryWorker struct {
	db       *sql.DB
	stopChan chan struct{}
	wg       sync.WaitGroup

	// Track recovery attempts to avoid infinite loops
	recoveryAttempts map[string]*RecoveryAttempt
	attemptsMu       sync.Mutex

	// Configuration
	maxRetries       int           // Max recovery attempts before giving up
	retryInterval    time.Duration // Time between retry attempts
	cooldownPeriod   time.Duration // Cooldown after max retries before trying again
}

// RecoveryAttempt tracks recovery attempts for an exit
type RecoveryAttempt struct {
	ExitType      string
	PeerName      string
	Namespace     string
	Attempts      int
	LastAttempt   time.Time
	LastSuccess   time.Time
	InCooldown    bool
}

// NewExitRecoveryWorker creates a new recovery worker
func NewExitRecoveryWorker(db *sql.DB) *ExitRecoveryWorker {
	return &ExitRecoveryWorker{
		db:               db,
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
	log.Printf("[ExitRecoveryWorker] Started - auto-recovery for failed exits (max %d retries, %v cooldown)",
		erw.maxRetries, erw.cooldownPeriod)
}

// Stop gracefully stops the recovery worker
func (erw *ExitRecoveryWorker) Stop() {
	close(erw.stopChan)
	erw.wg.Wait()
	log.Printf("[ExitRecoveryWorker] Stopped")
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

// TriggerRecovery is called when an exit goes offline (callback from DirectHealthChecker)
func (erw *ExitRecoveryWorker) TriggerRecovery(exitType, peerName, namespace string) {
	key := exitType + ":" + peerName

	erw.attemptsMu.Lock()
	defer erw.attemptsMu.Unlock()

	attempt, exists := erw.recoveryAttempts[key]
	if !exists {
		attempt = &RecoveryAttempt{
			ExitType:  exitType,
			PeerName:  peerName,
			Namespace: namespace,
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
		log.Printf("[ExitRecoveryWorker] %s %s: cooldown expired, resetting attempts", exitType, peerName)
	}

	// Check max retries
	if attempt.Attempts >= erw.maxRetries {
		attempt.InCooldown = true
		log.Printf("[ExitRecoveryWorker] %s %s: max retries (%d) reached, entering cooldown for %v",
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
		log.Printf("[ExitRecoveryWorker] Failed to get offline WG exits: %v", err)
	}

	// Get offline OpenVPN exits
	ovpnExits, err := erw.getOfflineOpenVPNExits(ctx)
	if err != nil {
		log.Printf("[ExitRecoveryWorker] Failed to get offline OVPN exits: %v", err)
	}

	recoveryCount := 0
	for _, exit := range append(wgExits, ovpnExits...) {
		erw.TriggerRecovery(exit.ExitType, exit.PeerName, exit.Namespace)
		recoveryCount++
	}

	if recoveryCount > 0 {
		log.Printf("[ExitRecoveryWorker] Triggered recovery for %d offline exits", recoveryCount)
	}
}

// recoverExit attempts to recover a single exit
func (erw *ExitRecoveryWorker) recoverExit(attempt *RecoveryAttempt) {
	erw.attemptsMu.Lock()
	attempt.Attempts++
	attempt.LastAttempt = time.Now()
	erw.attemptsMu.Unlock()

	log.Printf("[ExitRecoveryWorker] Attempting recovery for %s %s (attempt %d/%d)",
		attempt.ExitType, attempt.PeerName, attempt.Attempts, erw.maxRetries)

	var success bool
	if attempt.ExitType == "wireguard" {
		success = erw.recoverWireGuardExit(attempt.PeerName, attempt.Namespace)
	} else {
		success = erw.recoverOpenVPNExit(attempt.PeerName, attempt.Namespace)
	}

	if success {
		erw.attemptsMu.Lock()
		attempt.LastSuccess = time.Now()
		attempt.Attempts = 0
		attempt.InCooldown = false
		erw.attemptsMu.Unlock()
		log.Printf("[ExitRecoveryWorker] Successfully recovered %s %s", attempt.ExitType, attempt.PeerName)
	} else {
		log.Printf("[ExitRecoveryWorker] Failed to recover %s %s (attempt %d/%d)",
			attempt.ExitType, attempt.PeerName, attempt.Attempts, erw.maxRetries)
	}
}

// recoverWireGuardExit attempts to restart WireGuard interface in namespace
func (erw *ExitRecoveryWorker) recoverWireGuardExit(peerName, namespace string) bool {
	if namespace == "" {
		return false
	}

	// Get WireGuard config file name from database
	var configFile string
	err := erw.db.QueryRow(`
		SELECT COALESCE(config_file, peer_name || '.conf')
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wp.peer_name = $1 AND wi.interface_role = 'overlay_providers'
	`, peerName).Scan(&configFile)

	if err != nil {
		log.Printf("[ExitRecoveryWorker] Failed to get config for %s: %v", peerName, err)
		// Use default naming
		configFile = peerName + ".conf"
	}

	// Try to bring down existing interface first (ignore errors)
	downCmd := exec.Command("sudo", "ip", "netns", "exec", namespace, "wg-quick", "down", "wg0")
	_ = downCmd.Run()

	// Small delay
	time.Sleep(500 * time.Millisecond)

	// Bring up the interface
	// WireGuard config should be at /etc/wireguard/<namespace>/wg0.conf or similar
	upCmd := exec.Command("sudo", "ip", "netns", "exec", namespace, "wg-quick", "up", "/etc/wireguard/"+namespace+"/wg0.conf")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	upCmd = exec.CommandContext(ctx, upCmd.Path, upCmd.Args[1:]...)

	output, err := upCmd.CombinedOutput()
	if err != nil {
		log.Printf("[ExitRecoveryWorker] wg-quick up failed for %s: %v - %s", peerName, err, string(output))

		// Try alternative config location
		altCmd := exec.CommandContext(ctx, "sudo", "ip", "netns", "exec", namespace, "wg-quick", "up", "wg0")
		altOutput, altErr := altCmd.CombinedOutput()
		if altErr != nil {
			log.Printf("[ExitRecoveryWorker] Alternative wg-quick up also failed: %v - %s", altErr, string(altOutput))
			return false
		}
	}

	// Verify connectivity
	time.Sleep(2 * time.Second)
	pingCmd := exec.Command("sudo", "ip", "netns", "exec", namespace, "ping", "-c", "1", "-W", "3", "8.8.8.8")
	if err := pingCmd.Run(); err != nil {
		log.Printf("[ExitRecoveryWorker] %s still not connected after restart", peerName)
		return false
	}

	return true
}

// recoverOpenVPNExit attempts to restart OpenVPN process in namespace
func (erw *ExitRecoveryWorker) recoverOpenVPNExit(exitName, namespace string) bool {
	if namespace == "" {
		return false
	}

	// Kill existing OpenVPN processes in namespace
	killCmd := exec.Command("sudo", "ip", "netns", "exec", namespace, "pkill", "-9", "openvpn")
	_ = killCmd.Run()

	time.Sleep(1 * time.Second)

	// Get OpenVPN config from database
	var configPath string
	var serverHostname string
	var port int
	var protocol string

	err := erw.db.QueryRow(`
		SELECT
			COALESCE(extra_config, ''),
			server_hostname,
			port,
			protocol
		FROM openvpn_overlay_exits
		WHERE exit_name = $1
	`, exitName).Scan(&configPath, &serverHostname, &port, &protocol)

	if err != nil {
		log.Printf("[ExitRecoveryWorker] Failed to get OpenVPN config for %s: %v", exitName, err)
		return false
	}

	// Try to find and restart OpenVPN with the config
	// Config should be at /etc/openvpn/overlays/<namespace>/<exitName>.ovpn or similar
	configLocations := []string{
		"/etc/openvpn/overlays/" + namespace + "/" + exitName + ".ovpn",
		"/etc/openvpn/overlays/" + exitName + ".ovpn",
		"/etc/openvpn/" + namespace + "/" + exitName + ".ovpn",
	}

	var startedSuccessfully bool
	for _, configPath := range configLocations {
		// Check if config exists
		checkCmd := exec.Command("sudo", "test", "-f", configPath)
		if checkCmd.Run() != nil {
			continue
		}

		// Start OpenVPN
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		startCmd := exec.CommandContext(ctx, "sudo", "ip", "netns", "exec", namespace,
			"openvpn", "--config", configPath, "--daemon", "--log", "/var/log/openvpn/"+exitName+".log")

		if err := startCmd.Run(); err != nil {
			cancel()
			log.Printf("[ExitRecoveryWorker] Failed to start OpenVPN for %s with config %s: %v",
				exitName, configPath, err)
			continue
		}
		cancel()
		startedSuccessfully = true
		break
	}

	if !startedSuccessfully {
		log.Printf("[ExitRecoveryWorker] Could not find valid OpenVPN config for %s", exitName)
		return false
	}

	// Wait for connection and verify
	time.Sleep(5 * time.Second)
	pingCmd := exec.Command("sudo", "ip", "netns", "exec", namespace, "ping", "-c", "1", "-W", "3", "8.8.8.8")
	if err := pingCmd.Run(); err != nil {
		log.Printf("[ExitRecoveryWorker] %s still not connected after OpenVPN restart", exitName)
		return false
	}

	return true
}

// getOfflineWireGuardExits returns WireGuard exits that are offline
func (erw *ExitRecoveryWorker) getOfflineWireGuardExits(ctx context.Context) ([]ExitHealth, error) {
	query := `
		SELECT wp.id, wp.peer_name, wp.network_namespace, wp.health_status, wp.is_connected
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wi.interface_role = 'overlay_providers'
		  AND wp.network_namespace IS NOT NULL
		  AND wp.health_status = 'offline'
		ORDER BY wp.updated_at ASC
		LIMIT 10
	`

	rows, err := erw.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exits []ExitHealth
	for rows.Next() {
		var e ExitHealth
		e.ExitType = "wireguard"
		if err := rows.Scan(&e.ID, &e.PeerName, &e.Namespace, &e.CurrentStatus, &e.IsConnected); err != nil {
			continue
		}
		exits = append(exits, e)
	}

	return exits, nil
}

// getOfflineOpenVPNExits returns OpenVPN exits that are offline
func (erw *ExitRecoveryWorker) getOfflineOpenVPNExits(ctx context.Context) ([]ExitHealth, error) {
	query := `
		SELECT id, exit_name, network_namespace, health_status, is_active
		FROM openvpn_overlay_exits
		WHERE network_namespace IS NOT NULL
		  AND health_status = 'offline'
		ORDER BY updated_at ASC
		LIMIT 10
	`

	rows, err := erw.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exits []ExitHealth
	for rows.Next() {
		var e ExitHealth
		e.ExitType = "openvpn"
		if err := rows.Scan(&e.ID, &e.PeerName, &e.Namespace, &e.CurrentStatus, &e.IsConnected); err != nil {
			continue
		}
		exits = append(exits, e)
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

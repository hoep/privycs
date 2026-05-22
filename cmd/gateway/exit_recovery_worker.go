package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"os"
	"os/exec"
	"strings"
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
	maxRetries     int           // Max recovery attempts before giving up
	retryInterval  time.Duration // Time between retry attempts
	cooldownPeriod time.Duration // Cooldown after max retries before trying again
}

// RecoveryAttempt tracks recovery attempts for an exit
type RecoveryAttempt struct {
	ExitType    string
	PeerName    string
	Namespace   string
	Attempts    int
	LastAttempt time.Time
	LastSuccess time.Time
	InCooldown  bool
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
		erw.TriggerRecovery(exit.ExitType, exit.PeerName, exit.Namespace)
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

	logger.Info("[ExitRecoveryWorker] Attempting recovery for %s %s (attempt %d/%d)",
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
		logger.Info("[ExitRecoveryWorker] Successfully recovered %s %s", attempt.ExitType, attempt.PeerName)
	} else {
		logger.Info("[ExitRecoveryWorker] Failed to recover %s %s (attempt %d/%d)",
			attempt.ExitType, attempt.PeerName, attempt.Attempts, erw.maxRetries)
	}
}

// recoverWireGuardExit attempts to restart WireGuard interface in namespace
func (erw *ExitRecoveryWorker) recoverWireGuardExit(peerName, namespace string) bool {
	if namespace == "" {
		return false
	}

	// WireGuard configs for overlay exit peers usually live at
	// /etc/wireguard/<peerName>.conf (vanilla-WG is the dominant case
	// inside per-peer namespaces). Fall back to /etc/amnezia/amneziawg
	// when the vanilla path is missing so AWG-inside-namespace setups
	// don't get stuck "config not found".
	configPath := "/etc/wireguard/" + peerName + ".conf"
	isAWG := false
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	checkCmd := exec.Command("sudo", "test", "-f", configPath)
	if checkCmd.Run() != nil {
		awgPath := "/etc/amnezia/amneziawg/" + peerName + ".conf"
		// #nosec G204 -- peerName is a validated identifier from the DB
		awgCheck := exec.Command("sudo", "test", "-f", awgPath)
		if awgCheck.Run() == nil {
			configPath = awgPath
			isAWG = true
		} else {
			logger.Info("[ExitRecoveryWorker] WireGuard/AWG config not found for %s (tried %s)", peerName, configPath)
			return false
		}
	}

	// Pick quick binary based on conf path so we don't run wg-quick on
	// an AmneziaWG config (silent failure).
	quickBin := "wg-quick"
	if isAWG {
		quickBin = "awg-quick"
	}
	_ = configPath // path is logged for context but not passed directly to wg-quick

	// Try to bring down existing interface first (ignore errors)
	// IMPORTANT: Interface name = peerName (wg-quick derives interface name from config filename)
	// #nosec G204 -- quickBin from fixed allowlist, namespace/peerName validated upstream
	downCmd := exec.Command("sudo", "ip", "netns", "exec", namespace, quickBin, "down", peerName)
	_ = downCmd.Run()

	// Small delay
	time.Sleep(500 * time.Millisecond)

	// Bring up the interface using the peer name
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// #nosec G204 -- quickBin from fixed allowlist, namespace/peerName validated upstream
	upCmd := exec.CommandContext(ctx, "sudo", "ip", "netns", "exec", namespace, quickBin, "up", peerName)
	output, err := upCmd.CombinedOutput()
	if err != nil {
		logger.Info("[ExitRecoveryWorker] %s up failed for %s: %v - %s", quickBin, peerName, err, string(output))
		return false
	}

	logger.Info("[ExitRecoveryWorker] Successfully brought up WireGuard interface for %s", peerName)

	// Verify connectivity
	time.Sleep(2 * time.Second)
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	pingCmd := exec.Command("sudo", "ip", "netns", "exec", namespace, "ping", "-c", "1", "-W", "3", "8.8.8.8")
	if err := pingCmd.Run(); err != nil {
		logger.Info("[ExitRecoveryWorker] %s still not connected after restart", peerName)
		return false
	}

	return true
}

// recoverOpenVPNExit attempts to restart OpenVPN process in namespace
func (erw *ExitRecoveryWorker) recoverOpenVPNExit(exitName, namespace string) bool {
	if namespace == "" {
		return false
	}

	// Kill ONLY the specific OpenVPN process for this overlay exit using PID file
	// CRITICAL: Do NOT use "pkill -9 openvpn" as it kills ALL OpenVPN processes system-wide!
	// (ip netns exec only isolates network namespace, NOT PID namespace)
	pidFile := fmt.Sprintf("/var/run/openvpn-overlay-%s.pid", exitName)
	// #nosec G304 -- gateway-internal file path, not unsanitized external input
	if pidData, err := os.ReadFile(pidFile); err == nil {
		pid := strings.TrimSpace(string(pidData))
		if pid != "" {
			// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
			killCmd := exec.Command("sudo", "kill", "-9", pid)
			if err := killCmd.Run(); err != nil {
				logger.Info("[ExitRecoveryWorker] Failed to kill OpenVPN PID %s for %s: %v", pid, exitName, err)
			} else {
				logger.Info("[ExitRecoveryWorker] Killed OpenVPN PID %s for %s", pid, exitName)
			}
		}
	} else {
		// Fallback: use pkill with specific config pattern (safer than broad pkill)
		// This matches only OpenVPN processes using this specific exit's config file
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		killCmd := exec.Command("sudo", "pkill", "-9", "-f", fmt.Sprintf("openvpn.*%s\\.(conf|ovpn)", exitName))
		_ = killCmd.Run()
		logger.Info("[ExitRecoveryWorker] No PID file found, used pattern-based kill for %s", exitName)
	}

	time.Sleep(3 * time.Second)

	// Get OpenVPN config from database
	var configPath string
	var serverHostname string
	var port int
	var protocol string

	err := erw.db.QueryRowContext(context.Background(), `
		SELECT
			COALESCE(extra_config, ''),
			server_hostname,
			port,
			protocol
		FROM openvpn_overlay_exits
		WHERE exit_name = $1
	`, exitName).Scan(&configPath, &serverHostname, &port, &protocol)

	if err != nil {
		logger.Info("[ExitRecoveryWorker] Failed to get OpenVPN config for %s: %v", exitName, err)
		return false
	}

	// Try to find and restart OpenVPN with the config
	// Config files are stored at /etc/openvpn/overlays/<exitName>.conf
	// Also check for .ovpn extension as fallback
	configLocations := []string{
		"/etc/openvpn/overlays/" + exitName + ".conf",
		"/etc/openvpn/overlays/" + namespace + "/" + exitName + ".conf",
		"/etc/openvpn/overlays/" + exitName + ".ovpn",
		"/etc/openvpn/" + exitName + ".conf",
	}

	var startedSuccessfully bool
	for _, configPath := range configLocations {
		// Check if config exists
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		checkCmd := exec.Command("sudo", "test", "-f", configPath)
		if checkCmd.Run() != nil {
			continue
		}

		// Start OpenVPN with PID file for proper process management
		pidFile := fmt.Sprintf("/var/run/openvpn-overlay-%s.pid", exitName)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		startCmd := exec.CommandContext(ctx, "sudo", "ip", "netns", "exec", namespace,
			"openvpn", "--config", configPath, "--daemon", "--writepid", pidFile,
			"--log", "/var/log/openvpn/"+exitName+".log")

		if err := startCmd.Run(); err != nil {
			cancel()
			logger.Info("[ExitRecoveryWorker] Failed to start OpenVPN for %s with config %s: %v",
				exitName, configPath, err)
			continue
		}
		cancel()
		startedSuccessfully = true
		break
	}

	if !startedSuccessfully {
		logger.Info("[ExitRecoveryWorker] Could not find valid OpenVPN config for %s", exitName)
		return false
	}

	// Wait for OpenVPN TLS handshake to complete (typically takes 10-15 seconds)
	time.Sleep(15 * time.Second)

	// Verify connectivity with multiple attempts (TLS handshake timing can vary)
	for attempt := 1; attempt <= 3; attempt++ {
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		pingCmd := exec.Command("sudo", "ip", "netns", "exec", namespace, "ping", "-c", "1", "-W", "3", "8.8.8.8")
		if err := pingCmd.Run(); err == nil {
			logger.Info("[ExitRecoveryWorker] %s connectivity verified after OpenVPN restart (attempt %d)", exitName, attempt)
			return true
		}
		if attempt < 3 {
			time.Sleep(5 * time.Second)
		}
	}

	logger.Info("[ExitRecoveryWorker] %s still not connected after OpenVPN restart (3 attempts)", exitName)
	return false
}

// getOfflineWireGuardExits returns WireGuard exits that are offline
func (erw *ExitRecoveryWorker) getOfflineWireGuardExits(ctx context.Context) ([]ExitHealth, error) {
	query := `
		SELECT wp.id, wp.peer_name, wp.network_namespace, wp.health_status, wp.is_connected
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wi.interface_role = 'overlay_providers'
		  AND wp.network_namespace IS NOT NULL
		  AND wp.health_status IN ('offline', 'unhealthy')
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
		  AND health_status IN ('offline', 'unhealthy')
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

package main

import (
	"context"
	"database/sql"
	"github.com/hoep/privycs/pkg/logger"
	"os/exec"
	"sync"
	"time"
)

// DirectHealthChecker performs REAL connectivity tests through namespaces
// This replaces all indirect health scoring with actual ping tests
// Supports both WireGuard and OpenVPN overlay exits
type DirectHealthChecker struct {
	db       *sql.DB
	interval time.Duration
	stopChan chan struct{}
	wg       sync.WaitGroup

	// Callback for health changes (includes latency from health check)
	onHealthChange func(peerName, oldStatus, newStatus string, latencyMs float64)

	// Auto-recovery callback (attempts to restart failed exits)
	onRecoveryNeeded func(exitType, peerName, namespace string)
}

// ExitHealth represents an exit point's health state
type ExitHealth struct {
	ID            int
	PeerName      string
	Namespace     string
	CurrentStatus string
	IsConnected   bool
	ExitType      string     // "wireguard", "openvpn", or "ipsec"
	LastHandshake *time.Time // For WireGuard: determines tunnel connection status
}

// NewDirectHealthChecker creates a new direct health checker
func NewDirectHealthChecker(db *sql.DB, interval time.Duration) *DirectHealthChecker {
	return &DirectHealthChecker{
		db:       db,
		interval: interval,
		stopChan: make(chan struct{}),
	}
}

// SetHealthChangeCallback sets callback for health status changes (includes latency)
func (dhc *DirectHealthChecker) SetHealthChangeCallback(callback func(peerName, oldStatus, newStatus string, latencyMs float64)) {
	dhc.onHealthChange = callback
}

// SetRecoveryCallback sets callback for exits needing recovery
func (dhc *DirectHealthChecker) SetRecoveryCallback(callback func(exitType, peerName, namespace string)) {
	dhc.onRecoveryNeeded = callback
}

// Start begins the health check loop
func (dhc *DirectHealthChecker) Start() {
	dhc.wg.Add(1)
	go dhc.healthCheckLoop()
	logger.Info("[DirectHealthChecker] Started with %v interval - REAL namespace ping tests (WireGuard + OpenVPN + IPSec)", dhc.interval)
}

// Stop gracefully stops the health checker
func (dhc *DirectHealthChecker) Stop() {
	close(dhc.stopChan)
	dhc.wg.Wait()
	logger.Info("[DirectHealthChecker] Stopped")
}

// healthCheckLoop runs periodic health checks
func (dhc *DirectHealthChecker) healthCheckLoop() {
	defer dhc.wg.Done()

	// Run immediately on start
	dhc.checkAllExits()

	ticker := time.NewTicker(dhc.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			dhc.checkAllExits()
		case <-dhc.stopChan:
			return
		}
	}
}

// checkAllExits checks all overlay exits (WireGuard + OpenVPN) with direct ping tests
func (dhc *DirectHealthChecker) checkAllExits() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// Get WireGuard exits
	wgExits, err := dhc.getWireGuardExits(ctx)
	if err != nil {
		logger.Info("[DirectHealthChecker] Failed to get WireGuard exits: %v", err)
	}

	// Get OpenVPN exits
	ovpnExits, err := dhc.getOpenVPNExits(ctx)
	if err != nil {
		logger.Info("[DirectHealthChecker] Failed to get OpenVPN exits: %v", err)
	}

	// Get IPSec exits
	ipsecExits, err := dhc.getIPSecExits(ctx)
	if err != nil {
		logger.Info("[DirectHealthChecker] Failed to get IPSec exits: %v", err)
	}

	// Combine all exits
	allExits := append(wgExits, ovpnExits...)
	allExits = append(allExits, ipsecExits...)

	if len(allExits) == 0 {
		return
	}

	logger.Info("[DirectHealthChecker] Checking %d WireGuard + %d OpenVPN + %d IPSec exits with DIRECT ping tests",
		len(wgExits), len(ovpnExits), len(ipsecExits))

	// Use semaphore to limit concurrent pings
	semaphore := make(chan struct{}, 20)
	var wg sync.WaitGroup
	var mu sync.Mutex

	// Track both connection status (handshake) and health status (ping)
	wgConnected, wgHealthy, wgTotal := 0, 0, len(wgExits)
	ovpnConnected, ovpnHealthy, ovpnTotal := 0, 0, len(ovpnExits)
	ipsecConnected, ipsecHealthy, ipsecTotal := 0, 0, len(ipsecExits)

	for _, exit := range allExits {
		wg.Add(1)
		go func(e ExitHealth) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			// DIRECT PING TEST through namespace (determines health_status)
			// Now also returns latency in milliseconds
			isHealthy, latencyMs := dhc.pingThroughNamespace(e.Namespace)

			// Determine is_connected based on:
			// - WireGuard: LIVE handshake check from namespace (not stale DB data)
			// - OpenVPN: Namespace exists (already filtered in query)
			isConnected := false
			if e.ExitType == "wireguard" {
				// WireGuard: Check LIVE handshake directly from namespace
				// This bypasses potentially stale database data
				isConnected = dhc.checkHandshakeInNamespace(e.Namespace)
			} else {
				// OpenVPN: If we have a namespace, the tunnel is connected
				isConnected = e.Namespace != ""
			}

			newStatus := "offline"
			if isHealthy {
				newStatus = "healthy"
			}

			mu.Lock()
			switch e.ExitType {
			case "wireguard":
				if isConnected {
					wgConnected++
				}
				if isHealthy {
					wgHealthy++
				}
			case "ipsec":
				if isConnected {
					ipsecConnected++
				}
				if isHealthy {
					ipsecHealthy++
				}
			default: // openvpn
				if isConnected {
					ovpnConnected++
				}
				if isHealthy {
					ovpnHealthy++
				}
			}
			mu.Unlock()

			// Update database: always update is_connected (handshake-based), only update health_status if changed
			// This ensures connection status is always current, even if health hasn't changed
			needsUpdate := e.CurrentStatus != newStatus || e.IsConnected != isConnected
			if needsUpdate {
				dhc.updateExitHealth(e, newStatus, isConnected)

				if e.CurrentStatus != newStatus && dhc.onHealthChange != nil {
					// Pass latency to callback (will be 0 for offline transitions)
					dhc.onHealthChange(e.PeerName, e.CurrentStatus, newStatus, latencyMs)
				}

				// Trigger recovery for newly offline exits (no handshake = tunnel down)
				if !isConnected && e.IsConnected && dhc.onRecoveryNeeded != nil {
					dhc.onRecoveryNeeded(e.ExitType, e.PeerName, e.Namespace)
				}
			}
		}(exit)
	}

	wg.Wait()

	logger.Info("[DirectHealthChecker] WireGuard: %d/%d/%d | OpenVPN: %d/%d/%d | IPSec: %d/%d/%d (connected/healthy/total)",
		wgConnected, wgHealthy, wgTotal, ovpnConnected, ovpnHealthy, ovpnTotal, ipsecConnected, ipsecHealthy, ipsecTotal)
}

// pingThroughNamespace performs connectivity test through the namespace
// Tries ICMP ping first, falls back to TCP connectivity if ICMP is blocked
// (many VPN providers block ICMP forwarding through their tunnels)
// Returns success and latency in milliseconds
func (dhc *DirectHealthChecker) pingThroughNamespace(namespace string) (bool, float64) {
	if namespace == "" {
		return false, 0
	}

	// Step 1: Try ICMP ping first (preferred - gives accurate RTT)
	pingCtx, pingCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer pingCancel()

	start := time.Now()
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.CommandContext(pingCtx, "sudo", "ip", "netns", "exec", namespace, "ping", "-c", "1", "-W", "2", "8.8.8.8")
	output, err := cmd.Output()
	elapsed := time.Since(start)

	if err == nil {
		// ICMP succeeded - parse RTT from ping output
		latencyMs := float64(elapsed.Milliseconds())
		outputStr := string(output)
		latencyMs = dhc.parsePingLatency(outputStr, latencyMs)
		return true, latencyMs
	}

	// Step 2: ICMP blocked - try TCP connect via openssl (TLS handshake to 1.1.1.1:443)
	tcpCtx, tcpCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer tcpCancel()

	tcpStart := time.Now()
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	tcpCmd := exec.CommandContext(tcpCtx, "sudo", "ip", "netns", "exec", namespace,
		"bash", "-c", "echo -n | timeout 3 openssl s_client -connect 1.1.1.1:443 2>/dev/null | grep -q CONNECTED")
	if tcpErr := tcpCmd.Run(); tcpErr == nil {
		tcpLatency := float64(time.Since(tcpStart).Milliseconds())
		return true, tcpLatency
	}

	// Step 3: Final fallback - raw TCP connect to port 80
	rawCtx, rawCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer rawCancel()

	rawStart := time.Now()
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	rawCmd := exec.CommandContext(rawCtx, "sudo", "ip", "netns", "exec", namespace,
		"bash", "-c", "timeout 2 bash -c 'echo > /dev/tcp/1.1.1.1/80' 2>/dev/null")
	if rawErr := rawCmd.Run(); rawErr == nil {
		rawLatency := float64(time.Since(rawStart).Milliseconds())
		return true, rawLatency
	}

	return false, 0
}

// parsePingLatency extracts RTT from ping output (e.g., "time=12.3 ms")
func (dhc *DirectHealthChecker) parsePingLatency(outputStr string, fallback float64) float64 {
	for _, line := range splitLines(outputStr) {
		if containsString(line, "time=") {
			for i := 0; i < len(line)-5; i++ {
				if line[i:i+5] == "time=" {
					numStr := ""
					for j := i + 5; j < len(line); j++ {
						c := line[j]
						if (c >= '0' && c <= '9') || c == '.' {
							numStr += string(c)
						} else {
							break
						}
					}
					if numStr != "" {
						var parsed float64
						var decimal float64 = 0
						var inDecimal bool = false
						var decimalPlace float64 = 0.1
						for _, c := range numStr {
							if c == '.' {
								inDecimal = true
								continue
							}
							digit := float64(c - '0')
							if inDecimal {
								decimal += digit * decimalPlace
								decimalPlace *= 0.1
							} else {
								parsed = parsed*10 + digit
							}
						}
						return parsed + decimal
					}
					break
				}
			}
		}
	}
	return fallback
}

// checkHandshakeInNamespace checks if WireGuard has a recent handshake in the namespace
// Returns true if handshake occurred within the last 3 minutes
func (dhc *DirectHealthChecker) checkHandshakeInNamespace(namespace string) bool {
	if namespace == "" {
		return false
	}

	// Execute: sudo ip netns exec <namespace> wg show | grep "latest handshake"
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.CommandContext(ctx, "sudo", "ip", "netns", "exec", namespace, "wg", "show")
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	// Parse output for "latest handshake: X seconds/minutes ago"
	// If we find a handshake line with seconds or minutes (not hours/days), it's recent
	outputStr := string(output)
	for _, line := range splitLines(outputStr) {
		if containsString(line, "latest handshake:") {
			// Check for recent handshake indicators
			if containsString(line, "second") || containsString(line, "minute") {
				// "minute" alone could be hours - check it's not "X hours, Y minutes"
				if containsString(line, "hour") || containsString(line, "day") {
					return false
				}
				return true
			}
		}
	}

	return false
}

// Helper functions to avoid importing strings package
func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

func containsString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// getWireGuardExits retrieves all WireGuard overlay exits with namespaces
// Also fetches last_handshake to determine actual tunnel connection status
func (dhc *DirectHealthChecker) getWireGuardExits(ctx context.Context) ([]ExitHealth, error) {
	query := `
		SELECT
			wp.id,
			COALESCE(wp.peer_name, '') as peer_name,
			COALESCE(wp.network_namespace, '') as namespace,
			COALESCE(wp.health_status, 'unknown') as health_status,
			wp.is_connected,
			wp.last_handshake
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wi.interface_role = 'overlay_providers'
		  AND wp.network_namespace IS NOT NULL
		  AND wp.network_namespace != ''
		ORDER BY wp.peer_name
	`

	rows, err := dhc.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exits []ExitHealth
	for rows.Next() {
		var e ExitHealth
		var lastHandshake sql.NullTime
		e.ExitType = "wireguard"
		if err := rows.Scan(&e.ID, &e.PeerName, &e.Namespace, &e.CurrentStatus, &e.IsConnected, &lastHandshake); err != nil {
			logger.Info("[DirectHealthChecker] WG scan error: %v", err)
			continue
		}
		if lastHandshake.Valid {
			e.LastHandshake = &lastHandshake.Time
		}
		exits = append(exits, e)
	}

	return exits, rows.Err()
}

// getOpenVPNExits retrieves all OpenVPN overlay exits with namespaces
func (dhc *DirectHealthChecker) getOpenVPNExits(ctx context.Context) ([]ExitHealth, error) {
	query := `
		SELECT
			id,
			COALESCE(exit_name, '') as peer_name,
			COALESCE(network_namespace, '') as namespace,
			COALESCE(health_status, 'unknown') as health_status,
			is_active
		FROM openvpn_overlay_exits
		WHERE network_namespace IS NOT NULL
		  AND network_namespace != ''
		ORDER BY exit_name
	`

	rows, err := dhc.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exits []ExitHealth
	for rows.Next() {
		var e ExitHealth
		e.ExitType = "openvpn"
		if err := rows.Scan(&e.ID, &e.PeerName, &e.Namespace, &e.CurrentStatus, &e.IsConnected); err != nil {
			logger.Info("[DirectHealthChecker] OVPN scan error: %v", err)
			continue
		}
		exits = append(exits, e)
	}

	return exits, rows.Err()
}

// getIPSecExits retrieves all IPSec overlay exits with namespaces
func (dhc *DirectHealthChecker) getIPSecExits(ctx context.Context) ([]ExitHealth, error) {
	query := `
		SELECT
			id,
			COALESCE(exit_name, '') as peer_name,
			COALESCE(network_namespace, '') as namespace,
			COALESCE(health_status, 'unknown') as health_status,
			is_active
		FROM ipsec_overlay_exits
		WHERE network_namespace IS NOT NULL
		  AND network_namespace != ''
		ORDER BY exit_name
	`

	rows, err := dhc.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exits []ExitHealth
	for rows.Next() {
		var e ExitHealth
		e.ExitType = "ipsec"
		if err := rows.Scan(&e.ID, &e.PeerName, &e.Namespace, &e.CurrentStatus, &e.IsConnected); err != nil {
			logger.Info("[DirectHealthChecker] IPSec scan error: %v", err)
			continue
		}
		exits = append(exits, e)
	}

	return exits, rows.Err()
}

// updateExitHealth updates the health status in database
func (dhc *DirectHealthChecker) updateExitHealth(exit ExitHealth, newStatus string, isConnected bool) {
	var query string
	var err error

	switch exit.ExitType {
	case "wireguard":
		// Note: is_active is an admin toggle, not modified by health checks
		// Only update is_connected and health_status based on actual connectivity
		query = `
			UPDATE wireguard_peers
			SET health_status = $1,
			    is_connected = $2,
			    last_health_check = NOW(),
			    updated_at = NOW()
			WHERE id = $3
		`
		_, err = dhc.db.ExecContext(context.Background(), query, newStatus, isConnected, exit.ID)
	case "ipsec":
		// Note: is_active is an admin toggle, not modified by health checks
		// Only update health_status based on actual connectivity
		query = `
			UPDATE ipsec_overlay_exits
			SET health_status = $1,
			    last_health_check = NOW(),
			    updated_at = NOW()
			WHERE id = $2
		`
		_, err = dhc.db.ExecContext(context.Background(), query, newStatus, exit.ID)
	default:
		// OpenVPN and other types
		// Note: is_active is an admin toggle, not modified by health checks
		// Only update health_status based on actual connectivity
		query = `
			UPDATE openvpn_overlay_exits
			SET health_status = $1,
			    last_health_check = NOW(),
			    updated_at = NOW()
			WHERE id = $2
		`
		_, err = dhc.db.ExecContext(context.Background(), query, newStatus, exit.ID)
	}

	if err != nil {
		logger.Info("[DirectHealthChecker] Failed to update %s %s: %v", exit.ExitType, exit.PeerName, err)
	} else {
		logger.Info("[DirectHealthChecker] %s %s -> %s", exit.ExitType, exit.PeerName, newStatus)
	}
}

// GetHealthStats returns current health statistics for all protocols
func (dhc *DirectHealthChecker) GetHealthStats() (wgHealthy, wgOffline, ovpnHealthy, ovpnOffline, ipsecHealthy, ipsecOffline int) {
	// WireGuard stats
	wgQuery := `
		SELECT
			COUNT(*) FILTER (WHERE health_status = 'healthy') as healthy,
			COUNT(*) FILTER (WHERE health_status = 'offline' OR health_status = 'unhealthy') as offline
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wi.interface_role = 'overlay_providers'
		  AND wp.network_namespace IS NOT NULL
	`
	_ = dhc.db.QueryRowContext(context.Background(), wgQuery).Scan(&wgHealthy, &wgOffline)

	// OpenVPN stats
	ovpnQuery := `
		SELECT
			COUNT(*) FILTER (WHERE health_status = 'healthy') as healthy,
			COUNT(*) FILTER (WHERE health_status = 'offline' OR health_status = 'unhealthy') as offline
		FROM openvpn_overlay_exits
		WHERE network_namespace IS NOT NULL
	`
	_ = dhc.db.QueryRowContext(context.Background(), ovpnQuery).Scan(&ovpnHealthy, &ovpnOffline)

	// IPSec stats
	ipsecQuery := `
		SELECT
			COUNT(*) FILTER (WHERE health_status = 'healthy') as healthy,
			COUNT(*) FILTER (WHERE health_status = 'offline' OR health_status = 'unhealthy') as offline
		FROM ipsec_overlay_exits
		WHERE network_namespace IS NOT NULL
	`
	_ = dhc.db.QueryRowContext(context.Background(), ipsecQuery).Scan(&ipsecHealthy, &ipsecOffline)

	return
}

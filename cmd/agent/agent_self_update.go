package main

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/hoep/privycs/internal/version"
	"github.com/hoep/privycs/pkg/logger"
)

// updateMarkerSuffix is appended to the binary path to create the update marker file.
// The marker contains the Unix timestamp when the update was initiated.
const updateMarkerSuffix = ".update-marker"

// updatePreviousSuffix is the backup binary created during the update process.
const updatePreviousSuffix = ".previous"

// updateBootAttemptSuffix marks that a post-update boot has already been ATTEMPTED.
// It is what lets checkAndRollbackAfterCrash tell a healthy first boot (marker
// present, no attempt recorded yet) apart from a crash reboot (marker present AND a
// prior boot already recorded but never confirmed health). Without it the rollback
// check fires on EVERY first boot after an update -- because a fresh marker plus a
// .previous backup is exactly the normal first-boot state -- and no update can ever
// stick. That latent flaw was masked for a long time only because the marker used to
// be written to the wrong (.previous-suffixed) path and so was never found on boot;
// once the path was made consistent, the broken rollback logic surfaced.
const updateBootAttemptSuffix = ".update-booting"

// rollbackGracePeriod is the maximum age of an update marker for rollback to trigger.
// If the marker is older than this, we assume the update succeeded at some point.
const rollbackGracePeriod = 2 * time.Minute

// healthCheckStabilizationDelay is how long the agent waits after connecting
// before running the post-update health check, allowing services to stabilize.
const healthCheckStabilizationDelay = 10 * time.Second

// healthCheckConfirmDelay is how long the agent runs successfully before
// removing the update marker (confirming the update is healthy).
const healthCheckConfirmDelay = 30 * time.Second

// checkAndRollbackAfterCrash detects if the agent crashed shortly after a binary
// update and rolls back to the previous binary. This must be called very early
// in main(), before any heavy initialization.
//
// Logic:
//  1. If {binary}.update-marker exists AND was written < 2 minutes ago
//  2. AND {binary}.previous exists
//  3. Then this is a post-update restart that crashed before health confirmation
//  4. Restore the previous binary and exit (systemd restarts with old binary)
//
// Returns true if a rollback was performed and the process should exit.
func checkAndRollbackAfterCrash() bool {
	currentBinary, err := canonicalBinaryPath()
	if err != nil {
		return false
	}

	markerPath := currentBinary + updateMarkerSuffix
	previousPath := currentBinary + updatePreviousSuffix
	bootAttemptPath := currentBinary + updateBootAttemptSuffix

	// Check if marker file exists
	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	markerData, err := os.ReadFile(markerPath)
	if err != nil {
		// No marker = no recent update. Clear any stray boot-attempt flag so it can
		// never leak into a later, unrelated update.
		_ = os.Remove(bootAttemptPath)
		return false
	}

	// Check if previous binary exists
	if _, err := os.Stat(previousPath); os.IsNotExist(err) {
		// No backup to rollback to - remove stale marker
		_ = os.Remove(markerPath)
		_ = os.Remove(bootAttemptPath)
		return false
	}

	// Parse marker timestamp
	markerTimestamp, err := strconv.ParseInt(strings.TrimSpace(string(markerData)), 10, 64)
	if err != nil {
		// Corrupt marker - remove it
		_ = os.Remove(markerPath)
		_ = os.Remove(bootAttemptPath)
		return false
	}

	markerTime := time.Unix(markerTimestamp, 0)
	markerAge := time.Since(markerTime)

	// If marker is too old, the update was successful at some earlier run
	// but the marker was not cleaned up (e.g., unclean shutdown unrelated to update)
	if markerAge > rollbackGracePeriod {
		logger.Info("Update marker found but aged %v (> %v) - assuming previous update was healthy, cleaning up",
			markerAge.Round(time.Second), rollbackGracePeriod)
		_ = os.Remove(markerPath)
		_ = os.Remove(previousPath)
		_ = os.Remove(bootAttemptPath)
		return false
	}

	// Fresh marker (< grace period) + a .previous backup is the state at EVERY
	// post-update boot -- both the healthy first boot and a crash reboot. The
	// boot-attempt flag is what distinguishes them:
	//
	//   - flag absent  -> this is the FIRST boot after the update. Record the attempt
	//     and let the agent come up; postUpdateHealthCheck removes the marker (and this
	//     flag) once it has run healthy for healthCheckConfirmDelay. Rolling back here
	//     would abort every healthy update.
	//   - flag present -> a previous post-update boot started but never confirmed
	//     health before the process restarted. That is the crash the rollback exists
	//     for. Roll back.
	if _, err := os.Stat(bootAttemptPath); os.IsNotExist(err) {
		if werr := os.WriteFile(bootAttemptPath, []byte(fmt.Sprintf("%d", time.Now().Unix())), 0600); werr != nil {
			// If we cannot record the attempt we must NOT roll back (that would loop on
			// a healthy update); we only lose crash protection for this one update.
			logger.Warning("Could not record post-update boot attempt (%v); rollback protection disabled for this update", werr)
		}
		logger.Info("First boot after update (marker age: %v) - proceeding to health check",
			markerAge.Round(time.Second))
		return false
	}

	// Boot-attempt flag present: the new binary came up once and restarted without
	// confirming health.
	logger.Warning("ROLLBACK: Agent restarted after update without confirming health (marker age: %v). Rolling back to previous binary.",
		markerAge.Round(time.Second))

	// Restore previous binary
	if err := os.Rename(previousPath, currentBinary); err != nil {
		logger.Error("ROLLBACK FAILED: Could not restore previous binary: %v", err)
		return false
	}

	// Remove the marker and the boot-attempt flag so we do not loop
	_ = os.Remove(markerPath)
	_ = os.Remove(bootAttemptPath)

	logger.Warning("ROLLBACK: Previous binary restored at %s. Exiting for systemd restart with rolled-back binary.", currentBinary)

	// Write a rollback indicator file so the next startup can report it to the gateway
	rollbackIndicatorPath := currentBinary + ".rollback-pending"
	_ = os.WriteFile(rollbackIndicatorPath, []byte(fmt.Sprintf("%d", time.Now().Unix())), 0600)

	return true
}

// createUpdateMarker writes the update marker file with the current Unix timestamp.
// This is called just before os.Exit(0) in the update flow, so that on the next
// startup the agent knows it was just updated.
func createUpdateMarker() error {
	currentBinary, err := canonicalBinaryPath()
	if err != nil {
		return err
	}

	markerPath := currentBinary + updateMarkerSuffix
	data := []byte(fmt.Sprintf("%d", time.Now().Unix()))
	if err := os.WriteFile(markerPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write update marker: %w", err)
	}

	logger.Info("Update marker written at %s", markerPath)
	return nil
}

// hasUpdateMarker checks if the update marker file exists and is recent,
// indicating the agent was just updated and needs health verification.
func hasUpdateMarker() bool {
	currentBinary, err := canonicalBinaryPath()
	if err != nil {
		return false
	}

	markerPath := currentBinary + updateMarkerSuffix
	_, err = os.Stat(markerPath)
	return err == nil
}

// hasRollbackIndicator checks if a rollback happened on the previous startup
// and returns true if we need to report rollback to the gateway.
func hasRollbackIndicator() bool {
	currentBinary, err := canonicalBinaryPath()
	if err != nil {
		return false
	}

	rollbackPath := currentBinary + ".rollback-pending"
	_, err = os.Stat(rollbackPath)
	return err == nil
}

// removeRollbackIndicator removes the rollback indicator file after reporting.
func removeRollbackIndicator() {
	currentBinary, err := canonicalBinaryPath()
	if err != nil {
		return
	}
	_ = os.Remove(currentBinary + ".rollback-pending")
}

// removeUpdateMarker removes the update marker, confirming the update is healthy.
func removeUpdateMarker() {
	currentBinary, err := canonicalBinaryPath()
	if err != nil {
		return
	}
	markerPath := currentBinary + updateMarkerSuffix
	if err := os.Remove(markerPath); err != nil && !os.IsNotExist(err) {
		logger.Warning("Failed to remove update marker: %v", err)
	} else {
		logger.Info("Update marker removed - update confirmed healthy")
	}
	// Clear the boot-attempt flag: the update is confirmed, so a later restart must
	// start from a clean slate and not be read as a crash reboot.
	_ = os.Remove(currentBinary + updateBootAttemptSuffix)
	// Also clean up the backup binary since the update is confirmed good
	previousPath := currentBinary + updatePreviousSuffix
	if err := os.Remove(previousPath); err != nil && !os.IsNotExist(err) {
		logger.Debug("Failed to remove previous binary backup: %v", err)
	}
}

// clearBootAttemptOnDeliberateStop is called from the SIGTERM/SIGINT shutdown path.
// A stop that arrives through the signal handler is deliberate (systemctl restart,
// an operator, a release), not a crash: a panic, SIGKILL, the OOM killer or a failed
// start never reach the handler. Without this, a restart inside the post-update
// confirmation window left the boot-attempt flag behind and the next start rolled
// back a healthy update (seen on v0.9.5.55 and v0.9.5.140). Clearing the flag makes
// the next start a first boot again: the health check runs once more, and a crash
// after that still rolls back. The update marker and the backup stay in place.
func clearBootAttemptOnDeliberateStop() {
	currentBinary, err := canonicalBinaryPath()
	if err != nil {
		return
	}
	bootAttemptPath := currentBinary + updateBootAttemptSuffix
	if err := os.Remove(bootAttemptPath); err == nil {
		logger.Info("Deliberate stop before the update was confirmed - the next start re-runs the post-update health check instead of rolling back")
	} else if !os.IsNotExist(err) {
		logger.Warning("Failed to clear post-update boot-attempt flag: %v", err)
	}
}

// postUpdateHealthCheck runs after the agent reconnects to the gateway following
// a binary update. It verifies that the agent is operational and reports health
// status to the gateway.
//
// This function should be called from the post-authentication flow.
func (w *WebSocketAgent) postUpdateHealthCheck() {
	// Check for rollback first - if this agent just rolled back, report it
	if hasRollbackIndicator() {
		logger.Warning("Reporting rollback status to gateway")
		w.sendBinaryUpdateStatus("rollback", 0, "agent crashed after update - rolled back to previous binary")
		removeRollbackIndicator()
		return
	}

	// Check if we were just updated (marker file exists)
	if !hasUpdateMarker() {
		return
	}

	logger.Info("Post-update health check: waiting %v for services to stabilize...", healthCheckStabilizationDelay)
	time.Sleep(healthCheckStabilizationDelay)

	// Run health checks
	checks := w.runHealthChecks()

	// Determine overall health
	overallHealthy := true
	for _, check := range checks {
		if !check.healthy {
			overallHealthy = false
			break
		}
	}

	// Build check results for the status message
	checkResults := make([]map[string]interface{}, 0, len(checks))
	for _, check := range checks {
		checkResults = append(checkResults, map[string]interface{}{
			"name":    check.name,
			"healthy": check.healthy,
			"detail":  check.detail,
		})
	}

	state := "healthy"
	if !overallHealthy {
		state = "degraded"
	}

	logger.Info("Post-update health check complete: state=%s, checks=%d", state, len(checks))

	// Send health status to gateway
	msg := GatewayMessage{
		Type:      "agent_binary_update_health",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"state":   state,
			"version": version.Version,
			"build":   version.BuildNumber,
			"checks":  checkResults,
		},
	}
	if err := w.sendMessage(msg); err != nil {
		logger.Warning("Failed to send post-update health status: %v", err)
	}

	// Wait for the confirmation delay before removing the marker.
	// If the agent crashes during this window, the next startup will rollback.
	logger.Info("Post-update health check: waiting %v before confirming update...", healthCheckConfirmDelay)
	time.Sleep(healthCheckConfirmDelay)

	// All good - remove the marker to confirm the update
	removeUpdateMarker()
}

// healthCheckResult holds the result of a single health check.
type healthCheckResult struct {
	name    string
	healthy bool
	detail  string
}

// runHealthChecks performs basic health checks to verify the agent is operational.
func (w *WebSocketAgent) runHealthChecks() []healthCheckResult {
	var results []healthCheckResult

	// Check 1: Agent config is readable
	configCheck := healthCheckResult{name: "config_readable", healthy: true, detail: "agent configuration loaded"}
	if w.config == nil || w.config.AgentID == "" {
		configCheck.healthy = false
		configCheck.detail = "agent configuration not loaded or agent ID empty"
	}
	results = append(results, configCheck)

	// Check 2: WebSocket connection is active
	wsCheck := healthCheckResult{name: "websocket_connected", healthy: true, detail: "connected to gateway"}
	w.mutex.RLock()
	connected := w.authenticated && w.conn != nil
	w.mutex.RUnlock()
	if !connected {
		wsCheck.healthy = false
		wsCheck.detail = "not connected to gateway"
	}
	results = append(results, wsCheck)

	// Check 3: WireGuard / AmneziaWG interfaces are up (if any existed before update)
	wgCheck := healthCheckResult{name: "wireguard_interfaces", healthy: true}
	wgOutput, wgErr := exec.Command("wg", "show", "interfaces").Output()
	awgOutput, _ := exec.Command("awg", "show", "interfaces").Output()
	combined := strings.TrimSpace(string(wgOutput) + " " + string(awgOutput))
	if wgErr != nil && len(awgOutput) == 0 {
		wgCheck.detail = "wireguard/amneziawg not available or no interfaces configured"
	} else {
		if combined == "" {
			wgCheck.detail = "no wireguard/amneziawg interfaces active"
		} else {
			wgCheck.detail = fmt.Sprintf("active interfaces: %s", combined)
		}
	}
	results = append(results, wgCheck)

	// Check 4: systemd service is running (agent itself via systemd)
	svcCheck := healthCheckResult{name: "systemd_service", healthy: true}
	svcOutput, err := exec.Command("systemctl", "is-active", "privycs-agent").Output()
	if err != nil {
		svcCheck.detail = "could not check systemd service status"
	} else {
		status := strings.TrimSpace(string(svcOutput))
		if status == "active" {
			svcCheck.detail = "privycs-agent service is active"
		} else {
			svcCheck.healthy = false
			svcCheck.detail = fmt.Sprintf("privycs-agent service status: %s", status)
		}
	}
	results = append(results, svcCheck)

	return results
}

// handleAgentBinaryUpdate processes the agent_binary_update command from the gateway.
// This is a long-running operation (downloads a ~30 MB binary), so it runs in its own goroutine.
// The update process: download -> verify SHA256 -> atomic replace -> restart via systemd.
func (w *WebSocketAgent) handleAgentBinaryUpdate(msg GatewayMessage) {
	gatewayVersion, _ := msg.Data["gateway_version"].(string)
	gatewayBuild, _ := msg.Data["gateway_build"].(string)
	checksum, _ := msg.Data["checksum"].(string)
	signature, _ := msg.Data["signature"].(string)
	downloadURL, _ := msg.Data["download_url"].(string)
	fileSizeFloat, _ := msg.Data["file_size"].(float64)
	fileSize := int64(fileSizeFloat)

	logger.Info("Received binary update command: gateway=%s/%s checksum=%s url=%s size=%d",
		gatewayVersion, gatewayBuild, checksum, downloadURL, fileSize)

	// Skip if already at target version AND build
	if version.Version == gatewayVersion && version.BuildNumber == gatewayBuild {
		logger.Info("Agent already at target version %s/%s, skipping update", gatewayVersion, gatewayBuild)
		w.sendBinaryUpdateStatus("complete", 100, "")
		return
	}

	// Build full download URL from the gateway WebSocket URL
	fullURL, err := w.buildDownloadURL(downloadURL)
	if err != nil {
		logger.Info("ERROR: Failed to build download URL: %v", err)
		w.sendBinaryUpdateStatus("failed", 0, fmt.Sprintf("invalid download URL: %v", err))
		return
	}

	if err := w.downloadAndApplyUpdate(fullURL, checksum, fileSize, signature); err != nil {
		logger.Info("ERROR: Binary update failed: %v", err)
		w.sendBinaryUpdateStatus("failed", 0, err.Error())
		return
	}

	// Send completed status BEFORE restart so the frontend can close the spinner
	w.sendBinaryUpdateStatus("completed", 100, "")
	// Brief delay to ensure the status message is sent before connection drops
	time.Sleep(500 * time.Millisecond)

	// Restart -- systemd Restart=always will bring us back with the new binary
	w.restartSelf()
}

// buildDownloadURL converts the relative download path into a full HTTP(S) URL
// using the gateway WebSocket URL as the base.
// Example: wss://10.100.10.150:8443/ws/agent -> https://10.100.10.150:8443/downloads/privycs-agent-amd64
func (w *WebSocketAgent) buildDownloadURL(relativePath string) (string, error) {
	u, err := url.Parse(w.config.GatewayURL)
	if err != nil {
		return "", fmt.Errorf("failed to parse gateway URL: %w", err)
	}

	// Convert ws(s) scheme to http(s)
	switch u.Scheme {
	case "wss":
		u.Scheme = "https"
	case "ws":
		u.Scheme = "http"
	}

	// Replace the path with the download path
	u.Path = relativePath
	u.RawQuery = ""
	u.Fragment = ""

	return u.String(), nil
}

// downloadAndApplyUpdate downloads the new binary, verifies its checksum
// (and, in transition mode, its Ed25519 signature -- log only), and
// atomically replaces the current binary.
func (w *WebSocketAgent) downloadAndApplyUpdate(downloadURL, expectedChecksum string, expectedSize int64, signature string) error {
	// Step 1: Determine current binary path
	currentBinary, err := canonicalBinaryPath()
	if err != nil {
		return err
	}

	binaryDir := filepath.Dir(currentBinary)
	logger.Info("Current binary: %s", currentBinary)

	// Step 2: Download to temp file in the same directory (same filesystem for atomic rename)
	w.sendBinaryUpdateStatus("downloading", 0, "")

	tmpFile, err := os.CreateTemp(binaryDir, "privycs-agent-update-*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer func() {
		// Clean up temp file on any error
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
	}()

	// Configure HTTP client with TLS settings matching the WebSocket connection
	httpClient := &http.Client{
		Timeout: 5 * time.Minute,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: w.config.SkipTLSVerify, // #nosec G402 - matches WS config
				MinVersion:         tls.VersionTLS12,
			},
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", downloadURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create download request: %w", err)
	}
	// Authenticate with agent JWT token
	if w.config.Token != "" {
		req.Header.Set("Authorization", "Bearer "+w.config.Token)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to download binary: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status %d", resp.StatusCode)
	}

	// Stream download with concurrent SHA256 computation
	hasher := sha256.New()
	multiWriter := io.MultiWriter(tmpFile, hasher)

	written, err := io.Copy(multiWriter, resp.Body)
	if err != nil {
		return fmt.Errorf("download interrupted after %d bytes: %w", written, err)
	}

	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("failed to close temp file: %w", err)
	}

	logger.Info("Downloaded %d bytes to %s", written, tmpPath)
	w.sendBinaryUpdateStatus("downloading", 100, "")

	// Step 3: Verify checksum
	w.sendBinaryUpdateStatus("verifying", 0, "")

	actualChecksum := hex.EncodeToString(hasher.Sum(nil))
	expectedHash := strings.TrimPrefix(expectedChecksum, "sha256:")

	if actualChecksum != expectedHash {
		return fmt.Errorf("checksum mismatch: expected %s, got %s", expectedHash, actualChecksum)
	}
	logger.Info("Checksum verified: %s", actualChecksum)

	// Plan 0.4 ENFORCE mode: verify the Ed25519 signature against the
	// embedded pinned gateway pubkey. Legacy builds (no embedded pubkey)
	// skip verification with an info log; signing-capable builds reject
	// any update without a valid signature.
	if err := verifyAgentBinarySignature(tmpPath, signature); err != nil {
		return fmt.Errorf("agent-update signature verification failed: %w", err)
	}

	// Verify file size if provided
	if expectedSize > 0 && written != expectedSize {
		return fmt.Errorf("size mismatch: expected %d bytes, got %d", expectedSize, written)
	}

	w.sendBinaryUpdateStatus("verifying", 100, "")

	// Step 4: Set permissions to match current binary
	w.sendBinaryUpdateStatus("replacing", 0, "")

	currentInfo, err := os.Stat(currentBinary)
	if err != nil {
		return fmt.Errorf("failed to stat current binary: %w", err)
	}
	if err := os.Chmod(tmpPath, currentInfo.Mode()); err != nil {
		return fmt.Errorf("failed to set permissions: %w", err)
	}

	// Step 5: Backup current binary
	backupPath := currentBinary + updatePreviousSuffix
	if err := os.Rename(currentBinary, backupPath); err != nil {
		return fmt.Errorf("failed to backup current binary: %w", err)
	}
	logger.Info("Backed up current binary to %s", backupPath)

	// Step 6: Atomic rename new binary into place
	if err := os.Rename(tmpPath, currentBinary); err != nil {
		// Attempt to restore backup
		if restoreErr := os.Rename(backupPath, currentBinary); restoreErr != nil {
			logger.Info("CRITICAL: Failed to restore backup after rename failure: %v (original error: %v)", restoreErr, err)
		}
		return fmt.Errorf("failed to install new binary: %w", err)
	}

	logger.Info("New binary installed at %s (backup at %s)", currentBinary, backupPath)
	w.sendBinaryUpdateStatus("replacing", 100, "")

	return nil
}

// execSelf replaces the current process image with binary. On success it never
// returns. It is a variable so tests can substitute it.
var execSelf = syscall.Exec

// canonicalBinaryPath returns the INSTALL path of the agent -- the path systemd and
// every future update use -- rather than wherever this particular process happens to
// be running from.
//
// The two differ, and the difference is not academic. The update renames the running
// binary to <path>.previous BEFORE moving the new one into <path>. On Linux
// /proc/self/exe follows the INODE, so from that moment on os.Executable() returns
// ".../privycs-agent.previous" -- the old file, at its backup name.
//
// That cost us both halves of the update on 2026-07-14:
//   - restartSelf re-executed os.Executable(), i.e. the OLD binary at the .previous
//     path. The agent never actually ran the update it had just installed.
//   - the next update then renamed THAT path, producing .previous.previous, and the
//     one after that .previous.previous.previous. After 27 rounds the rename failed
//     with "file name too long" and auto-update was dead fleet-wide.
//
// Stripping the suffixes is therefore not cosmetic: it is what lets an agent that is
// already running from a poisoned path repair itself on the next update instead of
// digging deeper. os.Executable() is still the starting point -- we only refuse to
// treat a backup name as the install location.
func canonicalBinaryPath() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("failed to determine executable path: %w", err)
	}
	if resolved, resolveErr := filepath.EvalSymlinks(path); resolveErr == nil {
		path = resolved
	}

	stripped := path
	for strings.HasSuffix(stripped, updatePreviousSuffix) {
		stripped = strings.TrimSuffix(stripped, updatePreviousSuffix)
	}
	if stripped != path {
		logger.Warning("Running from a backup path (%s); the install path is %s. "+
			"A previous update re-executed the backup instead of the new binary -- repairing on this update.",
			path, stripped)
	}
	return stripped, nil
}

// restartSelf relaunches the agent into the freshly installed binary.
//
// It used to simply os.Exit(0) "because systemd will restart us". That assumption
// does not hold everywhere: on the gateway host the agent is launched detached by
// privycs-start.sh (nohup ... &) inside a Type=forking unit whose tracked process is
// the GATEWAY. Nothing supervises the agent there, so exiting meant the agent stayed
// dead until an operator restarted the whole service by hand -- it sat dead for seven
// hours after a routine binary update on 2026-07-13, and the unit kept reporting
// active the entire time because the gateway half was still alive.
//
// Re-executing ourselves removes the dependency on a supervisor entirely: the process
// image is replaced in place, so the agent comes back on its own no matter who (if
// anyone) is watching. The PID survives, so a supervisor that IS watching keeps
// tracking the same process. The os.Exit(0) fallback stays for the case where exec
// itself fails, so a host that does have a supervisor is no worse off than before.
func (w *WebSocketAgent) restartSelf() {
	logger.Info("Binary update complete, restarting into the new binary...")
	w.sendBinaryUpdateStatus("restarting", 100, "")

	// Create update marker BEFORE restarting so the next startup knows it was just
	// updated. If the new binary crashes, the marker enables automatic rollback.
	if err := createUpdateMarker(); err != nil {
		logger.Warning("Failed to create update marker (rollback will not be available): %v", err)
	}

	// Give the WebSocket message time to flush
	time.Sleep(500 * time.Millisecond)

	// The INSTALL path -- NOT os.Executable(). By the time we get here the update has
	// already renamed the running binary to <path>.previous and moved the new one into
	// <path>, so /proc/self/exe (and therefore os.Executable()) points at the OLD file
	// under its backup name. Re-executing that would relaunch the binary we just
	// replaced -- which is exactly what happened on 2026-07-14, silently, for every
	// self-update on the fleet. See canonicalBinaryPath.
	binary, err := canonicalBinaryPath()
	if err == nil {
		logger.Info("Re-executing the newly installed binary at %s", binary)
		err = execSelf(binary, os.Args, os.Environ())
	}

	logger.Warning("Self re-exec failed (%v); exiting so a supervisor can restart us", err)
	os.Exit(0)
}

// sendBinaryUpdateStatus sends update progress back to the gateway.
func (w *WebSocketAgent) sendBinaryUpdateStatus(state string, progress int, errMsg string) {
	msg := GatewayMessage{
		Type:      "agent_binary_update_status",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"state":    state,
			"progress": progress,
			"error":    errMsg,
		},
	}

	if err := w.sendMessage(msg); err != nil {
		logger.Info("WARNING: Failed to send binary update status: %v", err)
	}
}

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
	"path/filepath"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/version"
	"github.com/hoep/privycs/pkg/logger"
)

// handleAgentBinaryUpdate processes the agent_binary_update command from the gateway.
// This is a long-running operation (downloads a ~30 MB binary), so it runs in its own goroutine.
// The update process: download -> verify SHA256 -> atomic replace -> restart via systemd.
func (w *WebSocketAgent) handleAgentBinaryUpdate(msg GatewayMessage) {
	gatewayVersion, _ := msg.Data["gateway_version"].(string)
	gatewayBuild, _ := msg.Data["gateway_build"].(string)
	checksum, _ := msg.Data["checksum"].(string)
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

	if err := w.downloadAndApplyUpdate(fullURL, checksum, fileSize); err != nil {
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

// downloadAndApplyUpdate downloads the new binary, verifies its checksum, and
// atomically replaces the current binary.
func (w *WebSocketAgent) downloadAndApplyUpdate(downloadURL, expectedChecksum string, expectedSize int64) error {
	// Step 1: Determine current binary path
	currentBinary, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to determine executable path: %w", err)
	}
	currentBinary, err = filepath.EvalSymlinks(currentBinary)
	if err != nil {
		return fmt.Errorf("failed to resolve symlinks: %w", err)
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
		tmpFile.Close()
		os.Remove(tmpPath)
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
	backupPath := currentBinary + ".previous"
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

// restartSelf sends the final status and exits, relying on systemd Restart=always
// to restart the agent with the new binary.
func (w *WebSocketAgent) restartSelf() {
	logger.Info("Binary update complete, restarting via systemd...")
	w.sendBinaryUpdateStatus("restarting", 100, "")

	// Give the WebSocket message time to flush
	time.Sleep(500 * time.Millisecond)

	// Exit cleanly -- systemd will restart us with the new binary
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

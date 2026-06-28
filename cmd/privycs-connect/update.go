package main

import (
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strings"

	"github.com/hoep/privycs/internal/version"
)

// cmdUpdate checks for and applies updates to the privycs-connect binary.
// It contacts the gateway to compare versions, downloads the new binary if available,
// verifies the checksum, and replaces itself.
func cmdUpdate(args []string) {
	if os.Geteuid() != 0 {
		fmt.Fprintf(os.Stderr, "Error: 'update' requires root privileges. Use sudo.\n")
		os.Exit(1)
	}

	state, err := LoadState()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Not enrolled. Run 'privycs-connect enroll' first.\n")
		os.Exit(1)
	}

	gatewayURL := strings.TrimSuffix(state.GatewayURL, "/")
	// Strip /ws/agent suffix if present (gateway URL from enrollment may include WebSocket path)
	gatewayURL = strings.TrimSuffix(gatewayURL, "/ws/agent")
	// Convert wss:// to https://
	gatewayURL = strings.Replace(gatewayURL, "wss://", "https://", 1)
	gatewayURL = strings.Replace(gatewayURL, "ws://", "http://", 1)

	fmt.Printf("Checking for updates from %s ...\n", gatewayURL)

	// Step 1: Check version via connect-specific endpoint (public, returns connect binary checksum)
	checkURL := fmt.Sprintf("%s/api/v1/connect/version-check?client_version=%s&os=%s&arch=%s",
		gatewayURL, version.Version, runtime.GOOS, runtime.GOARCH)

	resp, err := httpGet(checkURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to check for updates: %v\n", err)
		os.Exit(1)
	}
	// resp.Body is closed explicitly on every path below instead of via defer,
	// because the error paths call os.Exit (which would skip a deferred Close).

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		fmt.Fprintf(os.Stderr, "Error: Version check failed (HTTP %d): %s\n", resp.StatusCode, strings.TrimSpace(string(body)))
		_ = resp.Body.Close()
		os.Exit(1)
	}

	var versionInfo struct {
		UpdateAvailable bool   `json:"update_available"`
		GatewayVersion  string `json:"gateway_version"`
		ClientVersion   string `json:"client_version"`
		Checksum        string `json:"checksum"`
		DownloadURL     string `json:"download_url"`
		FileSize        int64  `json:"file_size"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&versionInfo); err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to parse version response: %v\n", err)
		_ = resp.Body.Close()
		os.Exit(1)
	}
	_ = resp.Body.Close()

	fmt.Printf("  Current: v%s\n", version.Version)
	fmt.Printf("  Latest:  v%s\n", versionInfo.GatewayVersion)

	// Only compare semantic version, not build number.
	// Build numbers differ between agent and connect binaries (separate build counters).
	if version.Version == versionInfo.GatewayVersion {
		fmt.Println("Already up to date.")
		return
	}

	fmt.Printf("\nUpdate available. Downloading ...\n")

	// Step 2: Download new binary
	targetOS := runtime.GOOS
	targetArch := runtime.GOARCH
	downloadURL := fmt.Sprintf("%s/api/v1/connect/download/%s/%s", gatewayURL, targetOS, targetArch)

	resp2, err := httpGet(downloadURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to download update: %v\n", err)
		os.Exit(1)
	}
	// resp2.Body is closed explicitly on every path below instead of via defer,
	// because the error paths call os.Exit (which would skip a deferred Close).

	if resp2.StatusCode != 200 {
		fmt.Fprintf(os.Stderr, "Error: Download failed with status %d\n", resp2.StatusCode)
		_ = resp2.Body.Close()
		os.Exit(1)
	}

	// Write to temp file next to current binary
	execPath, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Cannot determine executable path: %v\n", err)
		_ = resp2.Body.Close()
		os.Exit(1)
	}

	tmpPath := execPath + ".update"
	// #nosec G304 G302 -- privycs-connect writes its own update file at an internal path; the downloaded binary must carry the execute bit
	tmpFile, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0700)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Cannot create temp file: %v\n", err)
		_ = resp2.Body.Close()
		os.Exit(1)
	}

	// Download with checksum verification
	hasher := sha256.New()
	writer := io.MultiWriter(tmpFile, hasher)
	written, err := io.Copy(writer, resp2.Body)
	_ = tmpFile.Close()
	_ = resp2.Body.Close()

	if err != nil {
		_ = os.Remove(tmpPath)
		fmt.Fprintf(os.Stderr, "Error: Download interrupted: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("  Downloaded: %d bytes\n", written)

	// Step 3: Verify SHA-256 checksum — MANDATORY
	// Refuse to install if server did not provide a checksum (prevents MITM stripping)
	downloadChecksum := "sha256:" + hex.EncodeToString(hasher.Sum(nil))
	if versionInfo.Checksum == "" {
		_ = os.Remove(tmpPath)
		fmt.Fprintf(os.Stderr, "Error: Server did not provide a checksum — refusing to install unverified binary\n")
		os.Exit(1)
	}
	if versionInfo.Checksum != downloadChecksum {
		_ = os.Remove(tmpPath)
		fmt.Fprintf(os.Stderr, "Error: Checksum mismatch!\n  Expected: %s\n  Got:      %s\n", versionInfo.Checksum, downloadChecksum)
		os.Exit(1)
	}
	fmt.Println("  Checksum: verified")

	// Step 4: Replace binary (atomic rename)
	backupPath := execPath + ".old"
	_ = os.Remove(backupPath) // Remove old backup if exists

	if err := os.Rename(execPath, backupPath); err != nil {
		_ = os.Remove(tmpPath)
		fmt.Fprintf(os.Stderr, "Error: Cannot backup current binary: %v\n", err)
		os.Exit(1)
	}

	if err := os.Rename(tmpPath, execPath); err != nil {
		// Rollback
		_ = os.Rename(backupPath, execPath)
		fmt.Fprintf(os.Stderr, "Error: Cannot install new binary: %v\n", err)
		os.Exit(1)
	}

	// Cleanup backup
	_ = os.Remove(backupPath)

	fmt.Printf("\nUpdated successfully: v%s -> v%s\n",
		version.Version, versionInfo.GatewayVersion)
	fmt.Println("Restart the VPN connection to use the new version:")
	fmt.Println("  sudo privycs-connect down && sudo privycs-connect up")
}

// httpGet performs an HTTP GET with TLS skip for self-signed certs
func httpGet(url string) (*http.Response, error) {
	client := &http.Client{
		Transport: &http.Transport{
			// #nosec G402 -- insecureTLS is false by default; verification is skipped only when the user passes the explicit --insecure/-k flag (curl-style opt-out for self-signed gateways)
			TLSClientConfig: &tls.Config{InsecureSkipVerify: insecureTLS},
		},
	}
	return client.Get(url)
}

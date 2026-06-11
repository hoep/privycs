package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// MULTI-DISTRIBUTION PACKAGE MANAGEMENT
// ============================================================================
//
// Supports multiple Linux distributions:
// - Debian/Ubuntu: APT (apt-get, apt)
// - Arch Linux: Pacman
// - Fedora/RHEL/CentOS: DNF/YUM
// - openSUSE: Zypper
// - Alpine: APK

// GatewayPackageManager represents a Linux package manager
type GatewayPackageManager string

const (
	GatewayPMAPT     GatewayPackageManager = "apt"
	GatewayPMPacman  GatewayPackageManager = "pacman"
	GatewayPMDNF     GatewayPackageManager = "dnf"
	GatewayPMYUM     GatewayPackageManager = "yum"
	GatewayPMZypper  GatewayPackageManager = "zypper"
	GatewayPMAPK     GatewayPackageManager = "apk"
	GatewayPMUnknown GatewayPackageManager = "unknown"
)

// detectGatewayPackageManager detects the system's package manager
func detectGatewayPackageManager() GatewayPackageManager {
	// Check in order of preference
	if _, err := exec.LookPath("apt"); err == nil {
		return GatewayPMAPT
	}
	if _, err := exec.LookPath("pacman"); err == nil {
		return GatewayPMPacman
	}
	if _, err := exec.LookPath("dnf"); err == nil {
		return GatewayPMDNF
	}
	if _, err := exec.LookPath("yum"); err == nil {
		return GatewayPMYUM
	}
	if _, err := exec.LookPath("zypper"); err == nil {
		return GatewayPMZypper
	}
	if _, err := exec.LookPath("apk"); err == nil {
		return GatewayPMAPK
	}
	return GatewayPMUnknown
}

// SystemUpdatesAPIHandler handles system updates for the local gateway server
type SystemUpdatesAPIHandler struct {
	gateway *Gateway
}

// NewSystemUpdatesAPIHandler creates a new system updates handler
func NewSystemUpdatesAPIHandler(gateway *Gateway) *SystemUpdatesAPIHandler {
	return &SystemUpdatesAPIHandler{gateway: gateway}
}

// Package represents an upgradable package
type Package struct {
	Name           string `json:"name"`
	CurrentVersion string `json:"currentVersion"`
	NewVersion     string `json:"newVersion"`
	Arch           string `json:"arch"`
	Source         string `json:"source,omitempty"`
}

// UpdateCheckResponse represents the response for update check
type UpdateCheckResponse struct {
	Packages []Package `json:"packages"`
	OSInfo   string    `json:"os_info"`
	Count    int       `json:"count"`
}

// HandleCheckUpdates checks for available system updates (local execution)
func (h *SystemUpdatesAPIHandler) HandleCheckUpdates(w http.ResponseWriter, r *http.Request) {
	logger.Info("[SystemUpdates] Checking for updates on gateway server")

	// Detect package manager
	pm := detectGatewayPackageManager()
	logger.Info("[SystemUpdates] Detected package manager: %s", pm)

	if pm == GatewayPMUnknown {
		respondWithError(w, http.StatusInternalServerError, "No supported package manager found (apt, pacman, dnf, yum, zypper, apk)", nil)
		return
	}

	// Get OS info
	osInfo := getOSInfo()

	// Update package lists
	if err := updateGatewayPackageDatabase(pm); err != nil {
		logger.Info("[SystemUpdates] Warning: Package database update failed: %v", err)
	}

	// Get upgradable packages
	packages, err := getGatewayUpgradablePackages(pm)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to check updates", err)
		return
	}

	response := UpdateCheckResponse{
		Packages: packages,
		OSInfo:   osInfo,
		Count:    len(packages),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// HandleUpgrade performs system upgrade with streaming output (local execution)
func (h *SystemUpdatesAPIHandler) HandleUpgrade(w http.ResponseWriter, r *http.Request) {
	logger.Info("[SystemUpdates] Starting system upgrade on gateway server")

	// Detect package manager
	pm := detectGatewayPackageManager()
	logger.Info("[SystemUpdates] Detected package manager: %s", pm)

	// Set headers for streaming
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := w.(http.Flusher)
	if !ok {
		respondWithError(w, http.StatusInternalServerError, "Streaming not supported", nil)
		return
	}

	if pm == GatewayPMUnknown {
		sendStreamLine(w, flusher, "error", "No supported package manager found (apt, pacman, dnf, yum, zypper, apk)")
		sendStreamComplete(w, flusher, false, "No supported package manager found")
		return
	}

	// Send initial message
	sendStreamLine(w, flusher, "info", fmt.Sprintf("Preparing system upgrade using %s...", pm))

	// Get the appropriate upgrade command
	cmd, err := getGatewayUpgradeCommand(pm)
	if err != nil {
		sendStreamLine(w, flusher, "error", fmt.Sprintf("Failed to get upgrade command: %v", err))
		sendStreamComplete(w, flusher, false, err.Error())
		return
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		sendStreamLine(w, flusher, "error", fmt.Sprintf("Failed to create stdout pipe: %v", err))
		sendStreamComplete(w, flusher, false, err.Error())
		return
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		sendStreamLine(w, flusher, "error", fmt.Sprintf("Failed to create stderr pipe: %v", err))
		sendStreamComplete(w, flusher, false, err.Error())
		return
	}

	if err := cmd.Start(); err != nil {
		sendStreamLine(w, flusher, "error", fmt.Sprintf("Failed to start upgrade: %v", err))
		sendStreamComplete(w, flusher, false, err.Error())
		return
	}

	// Stream stdout
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			lineType := classifyOutputLine(line)
			sendStreamLine(w, flusher, lineType, line)
		}
	}()

	// Stream stderr
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			line := scanner.Text()
			sendStreamLine(w, flusher, "warning", line)
		}
	}()

	// Wait for completion with timeout
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	select {
	case err := <-done:
		if err != nil {
			sendStreamLine(w, flusher, "error", fmt.Sprintf("Upgrade failed: %v", err))
			sendStreamComplete(w, flusher, false, err.Error())
			return
		}
		sendStreamLine(w, flusher, "success", "System upgrade completed successfully!")
		sendStreamComplete(w, flusher, true, "")
	case <-time.After(30 * time.Minute):
		_ = cmd.Process.Kill()
		sendStreamLine(w, flusher, "error", "Upgrade timed out after 30 minutes")
		sendStreamComplete(w, flusher, false, "Upgrade timed out")
	}
}

// Helper functions

func sendStreamLine(w http.ResponseWriter, flusher http.Flusher, lineType, text string) {
	data := map[string]interface{}{
		"line":      text,
		"type":      lineType,
		"timestamp": time.Now().Format(time.RFC3339),
	}
	_ = json.NewEncoder(w).Encode(data)
	flusher.Flush()
}

func sendStreamComplete(w http.ResponseWriter, flusher http.Flusher, success bool, errorMsg string) {
	data := map[string]interface{}{
		"complete":  true,
		"success":   success,
		"error":     errorMsg,
		"timestamp": time.Now().Format(time.RFC3339),
	}
	_ = json.NewEncoder(w).Encode(data)
	flusher.Flush()
}

func classifyOutputLine(line string) string {
	lowerLine := strings.ToLower(line)
	if strings.Contains(lowerLine, "error") || strings.Contains(lowerLine, "failed") {
		return "error"
	}
	if strings.Contains(lowerLine, "warning") || strings.Contains(lowerLine, "warn") {
		return "warning"
	}
	if strings.Contains(lowerLine, "done") || strings.Contains(lowerLine, "complete") ||
		strings.Contains(lowerLine, "unpacking") || strings.Contains(lowerLine, "setting up") {
		return "success"
	}
	return "info"
}

func getOSInfo() string {
	// Try to read from /etc/os-release
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return "Unknown"
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			value := strings.TrimPrefix(line, "PRETTY_NAME=")
			value = strings.Trim(value, "\"")
			return value
		}
	}

	return "Linux"
}

// ============================================================================
// PACKAGE MANAGER SPECIFIC IMPLEMENTATIONS
// ============================================================================

// updateGatewayPackageDatabase updates the package database for the detected package manager
func updateGatewayPackageDatabase(pm GatewayPackageManager) error {
	var cmd *exec.Cmd

	switch pm {
	case GatewayPMAPT:
		cmd = exec.Command("sudo", "apt-get", "update", "-qq")
		cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
	case GatewayPMPacman:
		cmd = exec.Command("sudo", "pacman", "-Sy", "--noconfirm")
	case GatewayPMDNF:
		cmd = exec.Command("sudo", "dnf", "makecache", "-y")
	case GatewayPMYUM:
		cmd = exec.Command("sudo", "yum", "makecache", "-y")
	case GatewayPMZypper:
		cmd = exec.Command("sudo", "zypper", "--non-interactive", "refresh")
	case GatewayPMAPK:
		cmd = exec.Command("sudo", "apk", "update")
	default:
		return fmt.Errorf("unsupported package manager: %s", pm)
	}

	return cmd.Run()
}

// getGatewayUpgradablePackages returns a list of packages that can be upgraded
func getGatewayUpgradablePackages(pm GatewayPackageManager) ([]Package, error) {
	switch pm {
	case GatewayPMAPT:
		return getGatewayAPTPackages()
	case GatewayPMPacman:
		return getGatewayPacmanPackages()
	case GatewayPMDNF:
		return getGatewayDNFPackages()
	case GatewayPMYUM:
		return getGatewayYUMPackages()
	case GatewayPMZypper:
		return getGatewayZypperPackages()
	case GatewayPMAPK:
		return getGatewayAPKPackages()
	default:
		return nil, fmt.Errorf("unsupported package manager: %s", pm)
	}
}

// getGatewayUpgradeCommand returns the command to perform a system upgrade
func getGatewayUpgradeCommand(pm GatewayPackageManager) (*exec.Cmd, error) {
	var cmd *exec.Cmd

	switch pm {
	case GatewayPMAPT:
		cmd = exec.Command("sudo", "apt-get", "upgrade", "-y", "-o", "Dpkg::Options::=--force-confdef", "-o", "Dpkg::Options::=--force-confold")
		cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
	case GatewayPMPacman:
		cmd = exec.Command("sudo", "pacman", "-Syu", "--noconfirm")
	case GatewayPMDNF:
		cmd = exec.Command("sudo", "dnf", "upgrade", "-y")
	case GatewayPMYUM:
		cmd = exec.Command("sudo", "yum", "update", "-y")
	case GatewayPMZypper:
		cmd = exec.Command("sudo", "zypper", "--non-interactive", "update")
	case GatewayPMAPK:
		cmd = exec.Command("sudo", "apk", "upgrade")
	default:
		return nil, fmt.Errorf("unsupported package manager: %s", pm)
	}

	return cmd, nil
}

// ============================================================================
// APT (Debian/Ubuntu) Implementation
// ============================================================================

func getGatewayAPTPackages() ([]Package, error) {
	cmd := exec.Command("apt", "list", "--upgradable")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list upgradable packages: %w", err)
	}

	var packages []Package
	lines := strings.Split(string(output), "\n")

	// Pattern: package/source version arch [upgradable from: old_version]
	pattern := regexp.MustCompile(`^([^/]+)/([^\s]+)\s+([^\s]+)\s+([^\s]+)\s+\[upgradable from:\s+([^\]]+)\]`)

	for _, line := range lines {
		if strings.HasPrefix(line, "Listing...") || line == "" {
			continue
		}

		matches := pattern.FindStringSubmatch(line)
		if len(matches) >= 6 {
			packages = append(packages, Package{
				Name:           matches[1],
				Source:         matches[2],
				NewVersion:     matches[3],
				Arch:           matches[4],
				CurrentVersion: matches[5],
			})
		}
	}

	return packages, nil
}

// ============================================================================
// Pacman (Arch Linux) Implementation
// ============================================================================

func getGatewayPacmanPackages() ([]Package, error) {
	// pacman -Qu lists packages that can be upgraded
	cmd := exec.Command("pacman", "-Qu")
	output, err := cmd.Output()
	if err != nil {
		// Exit code 1 means no updates available
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return []Package{}, nil
		}
		return nil, fmt.Errorf("failed to list upgradable packages: %w", err)
	}

	var packages []Package
	lines := strings.Split(string(output), "\n")

	// Pattern: package current_version -> new_version
	pattern := regexp.MustCompile(`^(\S+)\s+(\S+)\s+->\s+(\S+)$`)

	for _, line := range lines {
		if line == "" {
			continue
		}

		matches := pattern.FindStringSubmatch(line)
		if len(matches) >= 4 {
			packages = append(packages, Package{
				Name:           matches[1],
				CurrentVersion: matches[2],
				NewVersion:     matches[3],
				Arch:           runtime.GOARCH,
				Source:         "pacman",
			})
		}
	}

	return packages, nil
}

// ============================================================================
// DNF (Fedora) Implementation
// ============================================================================

func getGatewayDNFPackages() ([]Package, error) {
	// dnf check-update lists packages that can be upgraded
	cmd := exec.Command("dnf", "check-update", "-q")
	output, err := cmd.Output()
	if err != nil {
		// Exit code 100 means updates available, 0 means no updates
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 100 {
			// This is actually success with updates available
		} else if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 0 {
			return []Package{}, nil
		} else {
			return nil, fmt.Errorf("failed to check updates: %w", err)
		}
	}

	var packages []Package
	lines := strings.Split(string(output), "\n")

	// Pattern: package.arch version repository
	pattern := regexp.MustCompile(`^(\S+)\.(\S+)\s+(\S+)\s+(\S+)$`)

	for _, line := range lines {
		if line == "" || strings.HasPrefix(line, "Last metadata") {
			continue
		}

		matches := pattern.FindStringSubmatch(line)
		if len(matches) >= 5 {
			packages = append(packages, Package{
				Name:       matches[1],
				Arch:       matches[2],
				NewVersion: matches[3],
				Source:     matches[4],
			})
		}
	}

	return packages, nil
}

// ============================================================================
// YUM (RHEL/CentOS) Implementation
// ============================================================================

func getGatewayYUMPackages() ([]Package, error) {
	// yum check-update lists packages that can be upgraded
	cmd := exec.Command("yum", "check-update", "-q")
	output, err := cmd.Output()
	if err != nil {
		// Exit code 100 means updates available
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 100 {
			// This is actually success with updates available
		} else {
			return nil, fmt.Errorf("failed to check updates: %w", err)
		}
	}

	var packages []Package
	lines := strings.Split(string(output), "\n")

	// Pattern: package.arch version repository
	pattern := regexp.MustCompile(`^(\S+)\.(\S+)\s+(\S+)\s+(\S+)$`)

	for _, line := range lines {
		if line == "" {
			continue
		}

		matches := pattern.FindStringSubmatch(line)
		if len(matches) >= 5 {
			packages = append(packages, Package{
				Name:       matches[1],
				Arch:       matches[2],
				NewVersion: matches[3],
				Source:     matches[4],
			})
		}
	}

	return packages, nil
}

// ============================================================================
// Zypper (openSUSE) Implementation
// ============================================================================

func getGatewayZypperPackages() ([]Package, error) {
	// zypper list-updates shows available updates
	cmd := exec.Command("zypper", "--non-interactive", "list-updates")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list updates: %w", err)
	}

	var packages []Package
	lines := strings.Split(string(output), "\n")

	// Pattern: S | Repository | Name | Current Version | Available Version | Arch
	// Skip header lines (start with S or -)
	pattern := regexp.MustCompile(`^\s*v\s*\|\s*(\S+)\s*\|\s*(\S+)\s*\|\s*(\S+)\s*\|\s*(\S+)\s*\|\s*(\S+)`)

	for _, line := range lines {
		if line == "" || strings.HasPrefix(line, "S ") || strings.HasPrefix(line, "--") {
			continue
		}

		matches := pattern.FindStringSubmatch(line)
		if len(matches) >= 6 {
			packages = append(packages, Package{
				Name:           matches[2],
				Source:         matches[1],
				CurrentVersion: matches[3],
				NewVersion:     matches[4],
				Arch:           matches[5],
			})
		}
	}

	return packages, nil
}

// ============================================================================
// APK (Alpine Linux) Implementation
// ============================================================================

func getGatewayAPKPackages() ([]Package, error) {
	// apk list -u shows upgradable packages
	cmd := exec.Command("apk", "list", "-u")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list upgradable packages: %w", err)
	}

	var packages []Package
	lines := strings.Split(string(output), "\n")

	// Pattern: package-version-rX arch {origin} (license) [flags]
	// Example: curl-8.5.0-r0 x86_64 {curl} (MIT) [upgradable from: curl-8.4.0-r0]
	pattern := regexp.MustCompile(`^(\S+)-(\d\S*)\s+(\S+)\s+\{(\S+)\}.*\[upgradable from:\s*(\S+)\]`)

	for _, line := range lines {
		if line == "" {
			continue
		}

		matches := pattern.FindStringSubmatch(line)
		if len(matches) >= 6 {
			packages = append(packages, Package{
				Name:           matches[1],
				NewVersion:     matches[2],
				Arch:           matches[3],
				Source:         matches[4],
				CurrentVersion: matches[5],
			})
		}
	}

	return packages, nil
}

// Legacy function for backwards compatibility
func getUpgradablePackages() ([]Package, error) {
	pm := detectGatewayPackageManager()
	return getGatewayUpgradablePackages(pm)
}

// RegisterSystemUpdatesRoutes registers routes for local system updates
func (h *SystemUpdatesAPIHandler) RegisterSystemUpdatesRoutes(router interface{}, authMiddleware *AuthMiddleware) {
	// Type assert to mux.Router
	muxRouter, ok := router.(interface {
		HandleFunc(path string, f func(http.ResponseWriter, *http.Request)) interface {
			Methods(methods ...string) interface{}
		}
	})
	if !ok {
		logger.Info("[SystemUpdates] Warning: Could not register routes - invalid router type")
		return
	}

	muxRouter.HandleFunc("/api/v1/system/updates/check",
		authMiddleware.RequireAdmin(h.HandleCheckUpdates)).Methods("POST", "OPTIONS")

	muxRouter.HandleFunc("/api/v1/system/updates/upgrade",
		authMiddleware.RequireAdmin(h.HandleUpgrade)).Methods("POST", "OPTIONS")

	logger.Info("[SystemUpdates] Routes registered: /api/v1/system/updates/check, /api/v1/system/updates/upgrade")
}

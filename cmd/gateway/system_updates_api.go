package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"testing"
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
	Warning  string    `json:"warning,omitempty"`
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

	// Update package lists. A failure is reported with the result: the list
	// below then comes from stale package lists, and "up to date" would be
	// unfounded.
	var warning string
	if err := updateGatewayPackageDatabase(pm); err != nil {
		logger.Info("[SystemUpdates] Warning: Package database update failed: %v", err)
		warning = fmt.Sprintf("Refreshing the package lists failed, results may be outdated: %v", err)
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
		Warning:  warning,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// systemUpgradeStreamTimeout is how long the page follows an upgrade. The
// upgrade itself is never killed: stopping apt-get during dpkg configuration
// leaves the gateway half upgraded.
var systemUpgradeStreamTimeout = 30 * time.Minute

// HandleUpgrade performs system upgrade with streaming output (local execution)
func (h *SystemUpdatesAPIHandler) HandleUpgrade(w http.ResponseWriter, r *http.Request) {
	logger.Info("[SystemUpdates] Starting system upgrade on gateway server")

	// Detect package manager
	pm := detectGatewayPackageManager()
	logger.Info("[SystemUpdates] Detected package manager: %s", pm)

	flusher, ok := w.(http.Flusher)
	if !ok {
		respondWithError(w, http.StatusInternalServerError, "Streaming not supported", nil)
		return
	}
	if !systemUpgradeRunning.TryLock() {
		respondWithError(w, http.StatusConflict, "A system upgrade is already running", nil)
		return
	}
	unlockInHandler := true
	defer func() {
		if unlockInHandler {
			systemUpgradeRunning.Unlock()
		}
	}()

	// Set headers for streaming
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	stream := &upgradeStream{w: w, flusher: flusher}

	if pm == GatewayPMUnknown {
		stream.line("error", "No supported package manager found (apt, pacman, dnf, yum, zypper, apk)")
		stream.complete(false, "No supported package manager found")
		return
	}

	// Send initial message
	stream.line("info", fmt.Sprintf("Preparing system upgrade using %s...", pm))

	// Get the appropriate upgrade command
	cmd, err := upgradeCommandToRun(pm)
	if err != nil {
		stream.line("error", fmt.Sprintf("Failed to get upgrade command: %v", err))
		stream.complete(false, err.Error())
		return
	}

	// A package's post-install step may restart a long-running daemon (nginx, the
	// privycs service, etc.) that INHERITS the write end of our stdout/stderr
	// pipes. With the default WaitDelay (0), cmd.Wait reads those pipes "until
	// EOF" -- which never arrives while the restarted daemon keeps the descriptor
	// open -- so Wait would block and the frontend's "Upgrade in progress"
	// spinner would hang even though apt-get already finished. Bounding
	// WaitDelay makes Wait return shortly after the process itself exits and
	// report exec.ErrWaitDelay, which we treat as success below.
	cmd.WaitDelay = 10 * time.Second

	stdoutW := &streamLineWriter{stream: stream, classify: classifyOutputLine}
	stderrW := &streamLineWriter{stream: stream, classify: func(string) string { return "warning" }}
	cmd.Stdout = stdoutW
	cmd.Stderr = stderrW

	if err := cmd.Start(); err != nil {
		stream.line("error", fmt.Sprintf("Failed to start upgrade: %v", err))
		stream.complete(false, err.Error())
		return
	}

	done := make(chan error, 1)
	go func() {
		err := cmd.Wait()
		stdoutW.flush()
		stderrW.flush()
		done <- err
	}()

	select {
	case err := <-done:
		reportSystemUpgradeResult(stream, err)
	case <-time.After(systemUpgradeStreamTimeout):
		h.finishUpgradeInBackground(stream, done, "The upgrade is still running after 30 minutes. It continues in the background; the result is logged and sent as a notification.")
		unlockInHandler = false
	case <-r.Context().Done():
		h.finishUpgradeInBackground(stream, done, "")
		unlockInHandler = false
	}
}

// reportSystemUpgradeResult sends the final line and status for err.
// exec.ErrWaitDelay means the process exited cleanly (exit code 0) but a
// child/daemon kept an I/O pipe open past WaitDelay -- e.g. a service the
// upgrade restarted inherited our stdout/stderr. That is NOT an upgrade
// failure, so it counts as success.
func reportSystemUpgradeResult(stream *upgradeStream, err error) {
	if err != nil && !errors.Is(err, exec.ErrWaitDelay) {
		stream.line("error", fmt.Sprintf("Upgrade failed: %v", err))
		stream.complete(false, err.Error())
		return
	}
	stream.line("success", "System upgrade completed successfully!")
	stream.complete(true, "")
}

// finishUpgradeInBackground lets a running upgrade complete after the page
// stopped following it (timeout or closed tab). It used to kill apt-get at
// the timeout. The result is logged and sent as a notification; the upgrade
// lock is released when it ends.
func (h *SystemUpdatesAPIHandler) finishUpgradeInBackground(stream *upgradeStream, done <-chan error, msg string) {
	if msg != "" {
		stream.pending(msg)
	} else {
		stream.detach()
	}
	go func() {
		defer systemUpgradeRunning.Unlock()
		err := <-done
		success := err == nil || errors.Is(err, exec.ErrWaitDelay)
		if success {
			logger.Info("[SystemUpdates] Background upgrade completed successfully")
		} else {
			logger.Error("[SystemUpdates] Background upgrade failed: %v", err)
		}
		if h.gateway == nil || h.gateway.notificationDispatcher == nil {
			return
		}
		event := NotificationEvent{
			Type:     "system_upgrade",
			Title:    "Gateway system upgrade completed",
			Message:  "The package upgrade finished after the page stopped following it.",
			Severity: SeveritySuccess,
			Category: "maintenance",
		}
		if !success {
			event.Title = "Gateway system upgrade failed"
			event.Message = fmt.Sprintf("The package upgrade failed after the page stopped following it: %v", err)
			event.Severity = SeverityWarning
		}
		h.gateway.notificationDispatcher.Dispatch(event)
	}()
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

// privilegedSystemCommand builds a command that needs root privileges (package
// manager operations). The gateway may run as root (systemd, on some installs)
// OR as an unprivileged service user (e.g. "privycs"). When already root we run
// the command directly: prepending "sudo" is redundant and outright FAILS on
// minimal/root-only hosts that ship no sudo binary (cmd.Start would return
// "exec: sudo: executable file not found"). When not root we prepend sudo so the
// operation still gets the privileges it needs. This mirrors the agent's proven
// execCommand behavior (cmd/agent/exec_helper.go). Routing through execCommand
// keeps the test DI seam intact.
func privilegedSystemCommand(name string, args ...string) *exec.Cmd {
	if os.Geteuid() == 0 {
		return execCommand(name, args...)
	}
	return execCommand("sudo", append([]string{name}, args...)...)
}

// updateGatewayPackageDatabase updates the package database for the detected package manager
func updateGatewayPackageDatabase(pm GatewayPackageManager) error {
	var cmd *exec.Cmd

	switch pm {
	case GatewayPMAPT:
		cmd = privilegedSystemCommand("apt-get", "update", "-qq")
		cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
	case GatewayPMPacman:
		cmd = privilegedSystemCommand("pacman", "-Sy", "--noconfirm")
	case GatewayPMDNF:
		cmd = privilegedSystemCommand("dnf", "makecache", "-y")
	case GatewayPMYUM:
		cmd = privilegedSystemCommand("yum", "makecache", "-y")
	case GatewayPMZypper:
		cmd = privilegedSystemCommand("zypper", "--non-interactive", "refresh")
	case GatewayPMAPK:
		cmd = privilegedSystemCommand("apk", "update")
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
// systemUpgradeTestCommand replaces the package upgrade under go test, where
// the real command is refused: it would upgrade the packages of the host
// running the tests.
var systemUpgradeTestCommand func() *exec.Cmd

// upgradeCommandToRun returns the command HandleUpgrade executes: the real
// package upgrade in production, the test replacement (or a refusal) under
// go test.
func upgradeCommandToRun(pm GatewayPackageManager) (*exec.Cmd, error) {
	if testing.Testing() {
		if systemUpgradeTestCommand == nil {
			return nil, fmt.Errorf("system upgrade refused under go test")
		}
		return systemUpgradeTestCommand(), nil
	}
	return getGatewayUpgradeCommand(pm)
}

func getGatewayUpgradeCommand(pm GatewayPackageManager) (*exec.Cmd, error) {
	var cmd *exec.Cmd

	switch pm {
	case GatewayPMAPT:
		// full-upgrade: the package list comes from `apt list --upgradable`,
		// which includes packages "upgrade" holds back (new dependencies, for
		// example a new kernel). With plain upgrade they stayed listed after
		// every run (owner decision 2026-12-19).
		cmd = privilegedSystemCommand("apt-get", "full-upgrade", "-y", "-o", "Dpkg::Options::=--force-confdef", "-o", "Dpkg::Options::=--force-confold")
		cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
	case GatewayPMPacman:
		cmd = privilegedSystemCommand("pacman", "-Syu", "--noconfirm")
	case GatewayPMDNF:
		cmd = privilegedSystemCommand("dnf", "upgrade", "-y")
	case GatewayPMYUM:
		cmd = privilegedSystemCommand("yum", "update", "-y")
	case GatewayPMZypper:
		cmd = privilegedSystemCommand("zypper", "--non-interactive", "update")
	case GatewayPMAPK:
		cmd = privilegedSystemCommand("apk", "upgrade")
	default:
		return nil, fmt.Errorf("unsupported package manager: %s", pm)
	}

	return cmd, nil
}

// ============================================================================
// APT (Debian/Ubuntu) Implementation
// ============================================================================

func getGatewayAPTPackages() ([]Package, error) {
	cmd := execCommand("apt", "list", "--upgradable")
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
	cmd := execCommand("pacman", "-Qu")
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
	cmd := execCommand("dnf", "check-update", "-q")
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
	cmd := execCommand("yum", "check-update", "-q")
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
	cmd := execCommand("zypper", "--non-interactive", "list-updates")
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
	cmd := execCommand("apk", "list", "-u")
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

package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// SYSTEM UPDATES COMMANDS - Multi-Distribution Package Management
// ============================================================================
//
// This file implements commands for checking and performing system updates
// on the agent host. Supports multiple Linux distributions:
// - Debian/Ubuntu: APT (apt-get, apt)
// - Arch Linux: Pacman
// - Fedora/RHEL/CentOS: DNF/YUM
// - openSUSE: Zypper
// - Alpine: APK
//
// Commands:
// - system_check_updates: Check for available package updates
// - system_upgrade: Perform system upgrade with real-time output streaming

// PackageInfo represents information about an upgradable package
type PackageInfo struct {
	Name           string `json:"name"`
	CurrentVersion string `json:"currentVersion"`
	NewVersion     string `json:"newVersion"`
	Arch           string `json:"arch"`
	Source         string `json:"source,omitempty"`
}

// PackageManager represents a Linux package manager
type PackageManager string

const (
	PackageManagerAPT     PackageManager = "apt"
	PackageManagerPacman  PackageManager = "pacman"
	PackageManagerDNF     PackageManager = "dnf"
	PackageManagerYUM     PackageManager = "yum"
	PackageManagerZypper  PackageManager = "zypper"
	PackageManagerAPK     PackageManager = "apk"
	PackageManagerUnknown PackageManager = "unknown"
)

// detectPackageManager detects the system's package manager
func detectPackageManager() PackageManager {
	// Check in order of preference
	if _, err := exec.LookPath("apt"); err == nil {
		return PackageManagerAPT
	}
	if _, err := exec.LookPath("pacman"); err == nil {
		return PackageManagerPacman
	}
	if _, err := exec.LookPath("dnf"); err == nil {
		return PackageManagerDNF
	}
	if _, err := exec.LookPath("yum"); err == nil {
		return PackageManagerYUM
	}
	if _, err := exec.LookPath("zypper"); err == nil {
		return PackageManagerZypper
	}
	if _, err := exec.LookPath("apk"); err == nil {
		return PackageManagerAPK
	}
	return PackageManagerUnknown
}

// systemCheckUpdates checks for available system updates
func (w *WebSocketAgent) systemCheckUpdates(args map[string]interface{}) *CommandResult {
	logger.Info("Checking for system updates")

	// Detect package manager
	pm := detectPackageManager()
	logger.Info("Detected package manager: %s", pm)

	// The page waits for a message, not for the command's result.
	fail := func(reason string) *CommandResult {
		w.sendUpdateResult("update_check_error", map[string]interface{}{"error": reason})
		return &CommandResult{Success: false, Error: reason}
	}

	if pm == PackageManagerUnknown {
		return fail("No supported package manager found (apt, pacman, dnf, yum, zypper, apk)")
	}

	// Get OS info
	osInfo := getAgentOSInfo()

	// Update package lists first. A failure still shows the cached results, but
	// says that they can be old.
	var warning string
	if err := updatePackageDatabase(pm); err != nil {
		logger.Warning("Package database update failed: %v", err)
		warning = "The package lists could not be refreshed. The list below can be out of date."
	}

	// Get upgradable packages
	packages, err := getUpgradablePackages(pm)
	if err != nil {
		return fail(fmt.Sprintf("Failed to check updates: %v", err))
	}

	// Send result back to gateway
	w.sendUpdateResult("update_check_result", map[string]interface{}{
		"packages":        packages,
		"os_info":         osInfo,
		"count":           len(packages),
		"package_manager": string(pm),
		"warning":         warning,
	})

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"packages":        packages,
			"os_info":         osInfo,
			"count":           len(packages),
			"package_manager": string(pm),
			"warning":         warning,
		},
	}
}

// upgradeSlowNotice is how long an upgrade may run before the page is told
// that it takes unusually long.
var upgradeSlowNotice = 30 * time.Minute

// systemUpgrade performs a full system upgrade with real-time output streaming
func (w *WebSocketAgent) systemUpgrade(args map[string]interface{}) *CommandResult {
	logger.Info("Starting system upgrade")

	// Detect package manager
	pm := detectPackageManager()
	logger.Info("Detected package manager: %s", pm)

	if pm == PackageManagerUnknown {
		errMsg := "No supported package manager found (apt, pacman, dnf, yum, zypper, apk)"
		w.sendUpgradeOutput("error", errMsg)
		w.sendUpgradeComplete(false, errMsg)
		return &CommandResult{Success: false, Error: errMsg}
	}

	// Send initial status
	w.sendUpgradeOutput("info", fmt.Sprintf("Starting system upgrade using %s...", pm))

	// Make sure DKMS has something to build against BEFORE the upgrade runs.
	// An upgrade that carries a new kernel -- or a new amneziawg-dkms -- triggers
	// a module build from dpkg's post-install step, and without headers matching
	// the running kernel that build fails with "no kernel headers found". The
	// module then stays unbuilt while the upgrade itself reports success, so the
	// breakage only surfaces later when an AWG interface will not come up.
	w.prepareDKMSBuildInput(pm)

	// Get the appropriate upgrade command
	cmd, err := getUpgradeCommand(pm)
	if err != nil {
		errMsg := fmt.Sprintf("Failed to get upgrade command: %v", err)
		w.sendUpgradeOutput("error", errMsg)
		w.sendUpgradeComplete(false, errMsg)
		return &CommandResult{Success: false, Error: errMsg}
	}

	// A package's post-install step may restart a long-running daemon that
	// INHERITS the write end of our stdout/stderr pipes. With the default
	// WaitDelay (0), cmd.Wait reads those pipes until EOF -- which never arrives
	// while the restarted daemon holds the descriptor open -- so Wait would block
	// (and no upgrade_complete would be sent) until the 30-minute timeout. Bound
	// WaitDelay so Wait returns shortly after the process itself exits, closing
	// the lingering pipes and reporting exec.ErrWaitDelay, handled as success below.
	cmd.WaitDelay = 10 * time.Second

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		errMsg := fmt.Sprintf("Failed to create stdout pipe: %v", err)
		w.sendUpgradeOutput("error", errMsg)
		w.sendUpgradeComplete(false, errMsg)
		return &CommandResult{Success: false, Error: errMsg}
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		errMsg := fmt.Sprintf("Failed to create stderr pipe: %v", err)
		w.sendUpgradeOutput("error", errMsg)
		w.sendUpgradeComplete(false, errMsg)
		return &CommandResult{Success: false, Error: errMsg}
	}

	if err := cmd.Start(); err != nil {
		errMsg := fmt.Sprintf("Failed to start upgrade: %v", err)
		w.sendUpgradeOutput("error", errMsg)
		w.sendUpgradeComplete(false, errMsg)
		return &CommandResult{Success: false, Error: errMsg}
	}

	// Stream stdout
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			lineType := classifyAgentOutputLine(line)
			w.sendUpgradeOutput(lineType, line)
		}
	}()

	// Stream stderr
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			line := scanner.Text()
			w.sendUpgradeOutput("warning", line)
		}
	}()

	// Wait for completion
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	// The package manager is never killed: that can leave packages half
	// configured.
	slow := time.NewTicker(upgradeSlowNotice)
	defer slow.Stop()
	for {
		select {
		case err := <-done:
			return w.finishUpgrade(err)
		case <-slow.C:
			w.sendUpgradeOutput("warning", "The upgrade is still running. It takes unusually long.")
		}
	}
}

// finishUpgrade reports the end of the package manager.
func (w *WebSocketAgent) finishUpgrade(err error) *CommandResult {
	// exec.ErrWaitDelay means the process exited cleanly but a child/daemon kept
	// an I/O pipe open past WaitDelay (e.g. a service the upgrade restarted
	// inherited our stdout/stderr). That is not an upgrade failure.
	if err != nil && !errors.Is(err, exec.ErrWaitDelay) {
		errMsg := fmt.Sprintf("Upgrade failed: %v", err)
		w.sendUpgradeOutput("error", errMsg)
		w.sendUpgradeComplete(false, errMsg)
		return &CommandResult{Success: false, Error: errMsg}
	}
	w.sendUpgradeOutput("success", "System upgrade completed successfully!")
	w.sendUpgradeComplete(true, "")
	return &CommandResult{Success: true, Result: "System upgrade completed successfully"}
}

// sendUpdateResult sends an update result message to the gateway
func (w *WebSocketAgent) sendUpdateResult(resultType string, data map[string]interface{}) {
	msg := GatewayMessage{
		Type:      resultType,
		Timestamp: time.Now(),
		Data:      data,
	}
	_ = w.sendMessage(msg)
}

// sendUpgradeOutput sends an upgrade output line to the gateway
func (w *WebSocketAgent) sendUpgradeOutput(lineType, text string) {
	msg := GatewayMessage{
		Type:      "upgrade_output",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"line":      text,
			"line_type": lineType,
		},
	}
	_ = w.sendMessage(msg)
}

// sendUpgradeComplete sends an upgrade completion message to the gateway
func (w *WebSocketAgent) sendUpgradeComplete(success bool, errorMsg string) {
	msg := GatewayMessage{
		Type:      "upgrade_complete",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"success": success,
			"error":   errorMsg,
		},
	}
	_ = w.sendMessage(msg)
}

// Helper functions

func classifyAgentOutputLine(line string) string {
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

func getAgentOSInfo() string {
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

// updatePackageDatabase updates the package database for the detected package manager
// NOTE: Package database updates require root privileges (sudo)
func updatePackageDatabase(pm PackageManager) error {
	var cmd *exec.Cmd

	switch pm {
	case PackageManagerAPT:
		cmd = execCommand("apt-get", "update", "-qq")
		cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
	case PackageManagerPacman:
		cmd = execCommand("pacman", "-Sy", "--noconfirm")
	case PackageManagerDNF:
		cmd = execCommand("dnf", "makecache", "-y", "-q")
	case PackageManagerYUM:
		cmd = execCommand("yum", "makecache", "-y", "-q")
	case PackageManagerZypper:
		cmd = execCommand("zypper", "--non-interactive", "--quiet", "refresh")
	case PackageManagerAPK:
		cmd = execCommand("apk", "update", "-q")
	default:
		return fmt.Errorf("unsupported package manager: %s", pm)
	}

	logger.Debug("Running package database update: %v", cmd.Args)
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Warning("Package database update failed: %v, output: %s", err, string(output))
		return err
	}
	logger.Info("Package database updated successfully")
	return nil
}

// getUpgradablePackages returns a list of packages that can be upgraded
func getUpgradablePackages(pm PackageManager) ([]PackageInfo, error) {
	switch pm {
	case PackageManagerAPT:
		return getAPTUpgradablePackages()
	case PackageManagerPacman:
		return getPacmanUpgradablePackages()
	case PackageManagerDNF:
		return getDNFUpgradablePackages()
	case PackageManagerYUM:
		return getYUMUpgradablePackages()
	case PackageManagerZypper:
		return getZypperUpgradablePackages()
	case PackageManagerAPK:
		return getAPKUpgradablePackages()
	default:
		return nil, fmt.Errorf("unsupported package manager: %s", pm)
	}
}

// getUpgradeCommand returns the command to perform a system upgrade
// NOTE: System upgrades require root privileges (sudo)
func getUpgradeCommand(pm PackageManager) (*exec.Cmd, error) {
	var cmd *exec.Cmd

	switch pm {
	case PackageManagerAPT:
		// Use dist-upgrade to handle packages that require new dependencies (like kernel packages)
		cmd = execCommand("apt-get", "dist-upgrade", "-y", "-o", "Dpkg::Options::=--force-confdef", "-o", "Dpkg::Options::=--force-confold")
		cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
	case PackageManagerPacman:
		cmd = execCommand("pacman", "-Syu", "--noconfirm")
	case PackageManagerDNF:
		cmd = execCommand("dnf", "upgrade", "-y")
	case PackageManagerYUM:
		cmd = execCommand("yum", "update", "-y")
	case PackageManagerZypper:
		cmd = execCommand("zypper", "--non-interactive", "update")
	case PackageManagerAPK:
		cmd = execCommand("apk", "upgrade")
	default:
		return nil, fmt.Errorf("unsupported package manager: %s", pm)
	}

	return cmd, nil
}

// ============================================================================
// APT (Debian/Ubuntu) Implementation
// ============================================================================

func getAPTUpgradablePackages() ([]PackageInfo, error) {
	cmd := exec.Command("apt", "list", "--upgradable")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list upgradable packages: %w", err)
	}

	var packages []PackageInfo
	lines := strings.Split(string(output), "\n")

	// Pattern: package/source version arch [upgradable from: old_version]
	pattern := regexp.MustCompile(`^([^/]+)/([^\s]+)\s+([^\s]+)\s+([^\s]+)\s+\[upgradable from:\s+([^\]]+)\]`)

	for _, line := range lines {
		if strings.HasPrefix(line, "Listing...") || line == "" {
			continue
		}

		matches := pattern.FindStringSubmatch(line)
		if len(matches) >= 6 {
			packages = append(packages, PackageInfo{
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

func getPacmanUpgradablePackages() ([]PackageInfo, error) {
	// pacman -Qu lists packages that can be upgraded
	cmd := exec.Command("pacman", "-Qu")
	output, err := cmd.Output()
	if err != nil {
		// Exit code 1 means no updates available
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return []PackageInfo{}, nil
		}
		return nil, fmt.Errorf("failed to list upgradable packages: %w", err)
	}

	var packages []PackageInfo
	lines := strings.Split(string(output), "\n")

	// Pattern: package current_version -> new_version
	pattern := regexp.MustCompile(`^(\S+)\s+(\S+)\s+->\s+(\S+)$`)

	for _, line := range lines {
		if line == "" {
			continue
		}

		matches := pattern.FindStringSubmatch(line)
		if len(matches) >= 4 {
			packages = append(packages, PackageInfo{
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

func getDNFUpgradablePackages() ([]PackageInfo, error) {
	// dnf check-update lists packages that can be upgraded. Bound it with a
	// timeout so a slow/hanging metadata refresh cannot wedge the caller (the UI
	// "check for updates" spinner never returned), and skip unavailable repos so
	// one broken repo -- e.g. a COPR with no chroot for this EL version -- does
	// not fail the whole check.
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	// Skip *-source / *-debuginfo repos: they never provide binary package
	// updates but massively slow the scan (the AmneziaWG DKMS build enables a pile
	// of -source repos, and PGDG ships one repo per PG major -- 'check for
	// updates' took "forever" otherwise).
	cmd := exec.CommandContext(ctx, "dnf", "check-update", "-q",
		"--setopt=*.skip_if_unavailable=1", "--disablerepo=*-source", "--disablerepo=*-debuginfo")
	output, err := cmd.Output()
	if ctx.Err() == context.DeadlineExceeded {
		return nil, fmt.Errorf("dnf check-update timed out after 90s")
	}
	if err != nil {
		// Exit code 100 means updates available, 0 means no updates
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 100 {
			// This is actually success with updates available
		} else if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 0 {
			return []PackageInfo{}, nil
		} else {
			return nil, fmt.Errorf("failed to check updates: %w", err)
		}
	}

	var packages []PackageInfo
	lines := strings.Split(string(output), "\n")

	// Pattern: package.arch version repository
	pattern := regexp.MustCompile(`^(\S+)\.(\S+)\s+(\S+)\s+(\S+)$`)

	for _, line := range lines {
		if line == "" || strings.HasPrefix(line, "Last metadata") {
			continue
		}

		matches := pattern.FindStringSubmatch(line)
		if len(matches) >= 5 {
			packages = append(packages, PackageInfo{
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

func getYUMUpgradablePackages() ([]PackageInfo, error) {
	// yum check-update lists packages that can be upgraded. Same guards as the DNF
	// path: a timeout so a hanging repo cannot wedge the UI spinner, and
	// skip_if_unavailable so a single broken repo does not fail the whole check.
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	// Skip *-source / *-debuginfo repos (never binary updates; huge scan-time win).
	cmd := exec.CommandContext(ctx, "yum", "check-update", "-q",
		"--setopt=*.skip_if_unavailable=1", "--disablerepo=*-source", "--disablerepo=*-debuginfo")
	output, err := cmd.Output()
	if ctx.Err() == context.DeadlineExceeded {
		return nil, fmt.Errorf("yum check-update timed out after 90s")
	}
	if err != nil {
		// Exit code 100 means updates available
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 100 {
			// This is actually success with updates available
		} else {
			return nil, fmt.Errorf("failed to check updates: %w", err)
		}
	}

	var packages []PackageInfo
	lines := strings.Split(string(output), "\n")

	// Pattern: package.arch version repository
	pattern := regexp.MustCompile(`^(\S+)\.(\S+)\s+(\S+)\s+(\S+)$`)

	for _, line := range lines {
		if line == "" {
			continue
		}

		matches := pattern.FindStringSubmatch(line)
		if len(matches) >= 5 {
			packages = append(packages, PackageInfo{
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

func getZypperUpgradablePackages() ([]PackageInfo, error) {
	// zypper list-updates shows available updates
	cmd := exec.Command("zypper", "--non-interactive", "list-updates")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list updates: %w", err)
	}

	var packages []PackageInfo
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
			packages = append(packages, PackageInfo{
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

func getAPKUpgradablePackages() ([]PackageInfo, error) {
	// apk list -u shows upgradable packages
	cmd := exec.Command("apk", "list", "-u")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list upgradable packages: %w", err)
	}

	var packages []PackageInfo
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
			packages = append(packages, PackageInfo{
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

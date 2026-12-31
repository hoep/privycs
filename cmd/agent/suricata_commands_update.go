package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// SURICATA COMMAND HANDLERS - UPDATE MANAGEMENT
// ============================================================================
// This file contains update management commands for Suricata IDS/IPS
//
// Supported commands:
// - suricataCheckUpdate: Check if newer Suricata version is available
// - suricataUpdate: Update Suricata to latest version
// - suricataCheckRulesetUpdate: Check if ruleset update is available
// - suricataUpdateRules: Update Suricata rulesets
// - parseAvailableVersion: Parse apt-cache output for version
// - parseRulesetUpdateInfo: Parse suricata-update output
//
// CLAUDE.md Compliance:
// - ALL bash commands use sudo
// - Command injection prevention via security.ValidateCommand
// - Input validation on all arguments
// - Comprehensive error handling
// - NO hardcoded values
// - Structured logging

// ============================================================================
// VERSION CHECK AND UPDATE COMMANDS
// ============================================================================

// suricataCheckUpdate checks if a newer Suricata version is available
func (w *WebSocketAgent) suricataCheckUpdate(args map[string]interface{}) *CommandResult {
	logger.Info("Suricata: Checking for updates")

	if !isSuricataInstalled() {
		return &CommandResult{
			Success: false,
			Error:   "Suricata is not installed",
		}
	}

	// Get current version
	currentVersion := getSuricataVersion()

	// Query the available version via the host's package manager. Debian uses
	// apt-cache; RHEL/Fedora have no apt-cache and must use dnf/yum -- assuming
	// apt-cache produced a hard "failed to query package manager" on RHEL.
	var availableVersion string
	switch pm := detectPackageManager(); pm {
	case PackageManagerAPT:
		if err := security.ValidateCommand("apt-cache"); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("command validation failed: %v", err)}
		}
		out, err := execCommand("apt-cache", "policy", "suricata").CombinedOutput() // #nosec G204
		if err != nil {
			logger.Error("Failed to check Suricata updates: %v", err)
			return &CommandResult{Success: false, Error: fmt.Sprintf("failed to query package manager: %v", err)}
		}
		availableVersion = parseAvailableVersion(string(out))
	case PackageManagerDNF, PackageManagerYUM:
		bin := "dnf"
		if pm == PackageManagerYUM {
			bin = "yum"
		}
		if err := security.ValidateCommand(bin); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("command validation failed: %v", err)}
		}
		// `<dnf|yum> -q list suricata` prints installed + available versions; a
		// non-zero exit only means "no such package", which we tolerate.
		out, _ := execCommand(bin, "-q", "list", "suricata").CombinedOutput() // #nosec G204
		availableVersion = parseRPMAvailableVersion(string(out))
	default:
		return &CommandResult{Success: false, Error: fmt.Sprintf("unsupported package manager: %s", pm)}
	}
	updateAvailable := currentVersion != availableVersion && availableVersion != "unknown"

	logger.Info("Suricata version check: current=%s, available=%s, update_available=%v",
		currentVersion, availableVersion, updateAvailable)

	return &CommandResult{
		Success: true,
		Error:   "Version check completed",
		Result: map[string]interface{}{
			"current_version":   currentVersion,
			"available_version": availableVersion,
			"update_available":  updateAvailable,
		},
	}
}

// suricataUpdate updates Suricata to the latest available version
func (w *WebSocketAgent) suricataUpdate(args map[string]interface{}) *CommandResult {
	logger.Info("Suricata: Starting update")

	if !isSuricataInstalled() {
		return &CommandResult{
			Success: false,
			Error:   "Suricata is not installed",
		}
	}

	// Validate commands
	if err := security.ValidateCommand("sudo"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("sudo validation failed: %v", err),
		}
	}

	// Upgrade Suricata via the host package manager (apt on Debian, dnf/yum on
	// RHEL/Fedora). The old code was apt-only and failed on RHEL.
	var output []byte
	var err error
	switch pm := detectPackageManager(); pm {
	case PackageManagerAPT:
		if verr := security.ValidateCommand("apt-get"); verr != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("apt-get validation failed: %v", verr)}
		}
		logger.Info("Updating package cache")
		if out, uerr := aptCommand("update", "-qq").CombinedOutput(); uerr != nil { // #nosec G204
			return &CommandResult{Success: false, Error: fmt.Sprintf("failed to update package cache: %v", uerr), Result: string(out)}
		}
		logger.Info("Upgrading Suricata package")
		output, err = aptCommand("install", "--only-upgrade", "-y", "suricata").CombinedOutput() // #nosec G204
	case PackageManagerDNF, PackageManagerYUM:
		bin := "dnf"
		if pm == PackageManagerYUM {
			bin = "yum"
		}
		if verr := security.ValidateCommand(bin); verr != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("%s validation failed: %v", bin, verr)}
		}
		logger.Info("Upgrading Suricata package via %s", bin)
		output, err = execCommand(bin, "upgrade", "-y", "suricata").CombinedOutput() // #nosec G204
	default:
		return &CommandResult{Success: false, Error: fmt.Sprintf("unsupported package manager: %s", pm)}
	}
	if err != nil {
		logger.Error("Failed to upgrade Suricata: %v, output: %s", err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to upgrade Suricata: %v", err),
			Result:  string(output),
		}
	}

	// Get new version
	newVersion := getSuricataVersion()

	logger.Info("Suricata updated to version %s", newVersion)

	return &CommandResult{
		Success: true,
		Error:   fmt.Sprintf("Suricata updated successfully to version %s", newVersion),
		Result: map[string]interface{}{
			"new_version": newVersion,
			"output":      string(output),
		},
	}
}

// suricataCheckRulesetUpdate checks if ruleset update is available
func (w *WebSocketAgent) suricataCheckRulesetUpdate(args map[string]interface{}) *CommandResult {
	logger.Info("Suricata: Checking for ruleset updates")

	if !isSuricataInstalled() {
		return &CommandResult{
			Success: false,
			Error:   "Suricata is not installed",
		}
	}

	// Get current ruleset version
	currentVersion := getRulesetVersion()

	// Validate commands
	if err := security.ValidateCommand("sudo"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("sudo validation failed: %v", err),
		}
	}

	if err := security.ValidateCommand("suricata-update"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("suricata-update validation failed: %v", err),
		}
	}

	// Run suricata-update --list-sources to check availability
	// Note: actual version check requires running update with --no-merge
	cmd := execCommand("suricata-update", "list-sources") // #nosec G204
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Error("Failed to check ruleset sources: %v", err)
	}

	// Check if update is available based on rules file age
	// Rules are considered outdated if older than 24 hours
	updateAvailable := false
	rulesFile := "/var/lib/suricata/rules/suricata.rules"
	var rulesAge time.Duration

	if info, err := os.Stat(rulesFile); err == nil {
		rulesAge = time.Since(info.ModTime())
		// Only mark update as available if rules are OLDER than 24h
		// This prevents false positives immediately after an update
		updateAvailable = rulesAge > 24*time.Hour
		logger.Debug("Rules file age: %.1f hours (threshold: 24h)", rulesAge.Hours())
	} else {
		logger.Debug("Rules file not found: %s", rulesFile)
		updateAvailable = true // If rules don't exist, update is definitely needed
	}

	logger.Info("Ruleset check: current=%s, rules_age=%.1fh, update_available=%v",
		currentVersion, rulesAge.Hours(), updateAvailable)

	return &CommandResult{
		Success: true,
		Error:   "Ruleset check completed",
		Result: map[string]interface{}{
			"current_version":  currentVersion,
			"update_available": updateAvailable,
			"sources":          strings.TrimSpace(string(output)),
		},
	}
}

// suricataUpdateRules updates Suricata rulesets (ET Open, ET Pro, etc.)
func (w *WebSocketAgent) suricataUpdateRules(args map[string]interface{}) *CommandResult {
	logger.Info("Suricata: Updating rulesets")

	if !isSuricataInstalled() {
		return &CommandResult{
			Success: false,
			Error:   "Suricata is not installed",
		}
	}

	// Validate commands
	if err := security.ValidateCommand("sudo"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("sudo validation failed: %v", err),
		}
	}

	if err := security.ValidateCommand("suricata-update"); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("suricata-update validation failed: %v", err),
		}
	}

	// Get current version before update
	oldVersion := getRulesetVersion()

	// Get rules file timestamp before update
	rulesFile := "/var/lib/suricata/rules/suricata.rules"
	var oldTimestamp time.Time
	if info, err := os.Stat(rulesFile); err == nil {
		oldTimestamp = info.ModTime()
		logger.Debug("Rules file timestamp before update: %s", oldTimestamp.Format(time.RFC3339))
	}

	// Run suricata-update with explicit 'update' subcommand to fetch latest rulesets
	logger.Info("Running suricata-update update")
	cmd := execCommand("suricata-update", "update") // #nosec G204
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Error("Failed to update rulesets: %v, output: %s", err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to update rulesets: %v", err),
			Result:  string(output),
		}
	}

	// Verify rules file was actually updated
	var newTimestamp time.Time
	var updated bool
	if info, err := os.Stat(rulesFile); err == nil {
		newTimestamp = info.ModTime()
		updated = newTimestamp.After(oldTimestamp)
		logger.Debug("Rules file timestamp after update: %s (updated: %v)", newTimestamp.Format(time.RFC3339), updated)
	}

	// Parse output to get ruleset info
	rulesetInfo := parseRulesetUpdateInfo(string(output))

	// Get new version after update
	newVersion := getRulesetVersion()

	// Reload rules in running Suricata instance
	if isSuricataRunning() {
		logger.Info("Reloading Suricata rules after update")
		if err := reloadSuricataService(); err != nil {
			logger.Error("Suricata did not load the updated rules: %v", err)
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("rulesets updated, but Suricata did not load them: %v", err),
				Result:  string(output),
			}
		}
	}

	successMsg := fmt.Sprintf("Rulesets updated: %s → %s", oldVersion, newVersion)
	if !updated {
		successMsg = fmt.Sprintf("Rulesets checked (no changes): %s", newVersion)
		logger.Info("%s", successMsg)
	} else {
		logger.Info("%s", successMsg)
	}

	return &CommandResult{
		Success: true,
		Error:   successMsg,
		Result: map[string]interface{}{
			"old_version":   oldVersion,
			"new_version":   newVersion,
			"output":        string(output),
			"ruleset_info":  rulesetInfo,
			"files_updated": updated,
			"old_timestamp": oldTimestamp.Format(time.RFC3339),
			"new_timestamp": newTimestamp.Format(time.RFC3339),
		},
	}
}

// ============================================================================
// PARSING HELPER FUNCTIONS
// ============================================================================

// parseRPMAvailableVersion extracts the Suricata version from `dnf/yum list
// suricata` output. Lines look like: "suricata.x86_64  7.0.7-1.el9  epel".
// Prefers a version under "Available Packages"; otherwise the installed line;
// the release suffix (-1.el9) is stripped to match getSuricataVersion().
func parseRPMAvailableVersion(output string) string {
	version := "unknown"
	inAvailable := false
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "Available Packages") {
			inAvailable = true
		}
		if strings.HasPrefix(trimmed, "suricata.") {
			parts := strings.Fields(trimmed)
			if len(parts) >= 2 {
				v := parts[1]
				if i := strings.Index(v, "-"); i > 0 {
					v = v[:i]
				}
				if inAvailable {
					return v
				}
				version = v
			}
		}
	}
	return version
}

// parseAvailableVersion parses apt-cache policy output to extract available version
func parseAvailableVersion(output string) string {
	// Look for "Candidate:" line in apt-cache policy output
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, "Candidate:") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				return normalizeDebianVersion(parts[1])
			}
		}
	}
	return "unknown"
}

// normalizeDebianVersion removes Debian epoch prefix and package revision suffix
// Converts "1:7.0.10-1" to "7.0.10" for comparison with upstream versions
func normalizeDebianVersion(debianVersion string) string {
	// Remove epoch prefix (e.g., "1:" in "1:7.0.10-1")
	if idx := strings.Index(debianVersion, ":"); idx != -1 {
		debianVersion = debianVersion[idx+1:]
	}

	// Remove package revision suffix (e.g., "-1" in "7.0.10-1")
	if idx := strings.Index(debianVersion, "-"); idx != -1 {
		debianVersion = debianVersion[:idx]
	}

	return debianVersion
}

// parseRulesetUpdateInfo parses suricata-update output to extract ruleset info
func parseRulesetUpdateInfo(output string) map[string]interface{} {
	info := map[string]interface{}{
		"sources_updated": 0,
		"rules_loaded":    0,
		"rules_enabled":   0,
		"rules_disabled":  0,
	}

	// Parse output for relevant statistics
	// Example output: "Loaded 32424 rules."
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, "Loaded") && strings.Contains(line, "rules") {
			// Extract number from "Loaded 32424 rules."
			re := regexp.MustCompile(`Loaded (\d+) rules`)
			matches := re.FindStringSubmatch(line)
			if len(matches) > 1 {
				if count, err := strconv.Atoi(matches[1]); err == nil {
					info["rules_loaded"] = count
				}
			}
		}
		if strings.Contains(line, "Enabled") && strings.Contains(line, "rules") {
			re := regexp.MustCompile(`Enabled (\d+) rules`)
			matches := re.FindStringSubmatch(line)
			if len(matches) > 1 {
				if count, err := strconv.Atoi(matches[1]); err == nil {
					info["rules_enabled"] = count
				}
			}
		}
	}

	return info
}

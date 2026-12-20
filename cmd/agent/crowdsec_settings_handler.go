package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// handleCrowdSecSettingsUpdate handles CrowdSec settings update from gateway
func (w *WebSocketAgent) handleCrowdSecSettingsUpdate(data map[string]interface{}) {
	logger.Info("Received CrowdSec settings update from gateway")

	// Extract settings
	banDuration, _ := data["ban_duration"].(string)
	progressiveBan, _ := data["progressive_ban"].(bool)
	progressiveMultiplier, _ := data["progressive_multiplier"].(float64) // JSON numbers are float64
	debugMode, _ := data["debug_mode"].(bool)

	if banDuration == "" {
		logger.Error("Invalid ban_duration in settings update")
		w.sendCrowdSecSettingsUpdateResponse(false, "", "Invalid ban_duration")
		return
	}

	multiplier := int(progressiveMultiplier)
	logger.Info("Applying CrowdSec settings: ban_duration=%s, progressive_ban=%v, multiplier=%d, debug=%v",
		banDuration, progressiveBan, multiplier, debugMode)

	// Check if CrowdSec is installed
	if !isCrowdSecInstalled() {
		logger.Error("CrowdSec is not installed on this agent")
		w.sendCrowdSecSettingsUpdateResponse(false, "", "CrowdSec is not installed")
		return
	}

	// Update profiles.yaml
	err := w.updateCrowdSecProfiles(banDuration, progressiveBan, multiplier, debugMode)
	if errors.Is(err, errCrowdSecProfilesUnchanged) {
		// The gateway also sends the stored settings on every connect; an
		// unchanged profile needs no CrowdSec reload.
		logger.Info("CrowdSec settings unchanged, no reload")
		w.sendCrowdSecSettingsUpdateResponse(true, "CrowdSec settings already applied", "")
		return
	}
	if err != nil {
		logger.Error("Failed to update CrowdSec profiles.yaml: %v", err)
		w.sendCrowdSecSettingsUpdateResponse(false, "", fmt.Sprintf("Failed to update profiles.yaml: %v", err))
		return
	}

	// Reload CrowdSec service
	err = w.reloadCrowdSecService()
	if err != nil {
		logger.Error("Failed to reload CrowdSec service: %v", err)
		w.sendCrowdSecSettingsUpdateResponse(false, "", fmt.Sprintf("Settings applied but failed to reload service: %v", err))
		return
	}

	logger.Info("CrowdSec settings applied and service reloaded successfully")
	w.sendCrowdSecSettingsUpdateResponse(true, "CrowdSec settings applied successfully", "")
}

// errCrowdSecProfilesUnchanged: profiles.yaml already holds these settings.
var errCrowdSecProfilesUnchanged = errors.New("profiles.yaml unchanged")

// crowdsecProgressiveDurationExpr is the profile's duration_expr for
// progressive bans: base hours times multiplier^(earlier decisions for the
// IP), capped at the longest ban an ipset can hold. In CrowdSec's expression language ^ yields a
// float, so the former Sprintf('%dh', base * (m ^ n)) produced
// "%!d(float64=168)h": CrowdSec logged "Failed to parse expr duration result"
// on every ban and used the fixed duration, i.e. escalation never happened.
// Without the cap the value overflows a Go duration from the ninth repeat on.
// The bouncer's ipset timeouts end at 2147483 s (596 h); a longer ban is cut
// to that, so 596 h is the longest escalation that is actually enforced.
func crowdsecProgressiveDurationExpr(baseHours string, multiplier int) string {
	return fmt.Sprintf("Sprintf('%%dh', int(min(%s * (%d ^ GetDecisionsCount(Alert.GetValue())), %d)))",
		baseHours, multiplier, crowdsecProgressiveMaxHours)
}

// crowdsecProgressiveMaxHours caps an escalated ban at the ipset limit.
const crowdsecProgressiveMaxHours = 596

// updateCrowdSecProfiles edits /etc/crowdsec/profiles.yaml with new settings
func (w *WebSocketAgent) updateCrowdSecProfiles(banDuration string, progressiveBan bool, multiplier int, debugMode bool) error {
	profilesPath := "/etc/crowdsec/profiles.yaml"

	logger.Debug("Reading CrowdSec profiles from %s", profilesPath)

	// Read profiles.yaml
	file, err := os.Open(profilesPath) // #nosec G304 -- static CrowdSec configuration path
	if err != nil {
		return fmt.Errorf("failed to open profiles.yaml: %w", err)
	}
	defer func() {
		_ = file.Close()
	}()

	// Parse profiles and apply changes
	var outputLines, inputLines []string
	scanner := bufio.NewScanner(file)

	inProfile := false
	inDecisions := false
	currentProfileName := ""
	lineNumber := 0
	debugLineProcessed := false
	durationExprProcessed := false

	// Regex patterns
	profileNameRegex := regexp.MustCompile(`^name:\s*(.+)`)
	debugRegex := regexp.MustCompile(`^#?debug:\s*`)
	durationExprRegex := regexp.MustCompile(`^#?duration_expr:`) // Profile-level (no leading spaces)
	filtersRegex := regexp.MustCompile(`^filters:`)
	decisionsRegex := regexp.MustCompile(`^decisions:`)
	durationRegex := regexp.MustCompile(`^\s+duration:\s*\d+[smhd]`)

	for scanner.Scan() {
		line := scanner.Text()
		lineNumber++
		originalLine := line
		inputLines = append(inputLines, line)

		// Check for profile name
		if matches := profileNameRegex.FindStringSubmatch(line); matches != nil {
			currentProfileName = strings.TrimSpace(matches[1])
			inProfile = (currentProfileName == "default_ip_remediation" || currentProfileName == "default_range_remediation")
			inDecisions = false
			debugLineProcessed = false
			durationExprProcessed = false

			if inProfile {
				logger.Debug("Found profile: %s at line %d", currentProfileName, lineNumber)
			}
			outputLines = append(outputLines, originalLine)
			continue
		}

		// Check for debug line (only for profiles we're updating)
		if inProfile && !inDecisions && debugRegex.MatchString(line) {
			// Replace debug line
			if debugMode {
				outputLines = append(outputLines, "debug: true")
				logger.Debug("Set debug: true for profile %s", currentProfileName)
			} else {
				outputLines = append(outputLines, "#debug: true")
				logger.Debug("Set debug: false (commented) for profile %s", currentProfileName)
			}
			debugLineProcessed = true
			continue
		}

		// Check for duration_expr line on PROFILE LEVEL (after debug, before filters)
		if inProfile && !inDecisions && durationExprRegex.MatchString(line) {
			// Extract base duration value (e.g., "4h" -> 4)
			baseDuration := strings.TrimSuffix(banDuration, "h")

			if progressiveBan {
				// Enable progressive ban with formula
				formula := crowdsecProgressiveDurationExpr(baseDuration, multiplier)
				outputLines = append(outputLines, fmt.Sprintf("duration_expr: %s", formula))
				logger.Debug("Enabled progressive ban with multiplier %dx for profile %s", multiplier, currentProfileName)
			} else {
				// Disable progressive ban (comment out)
				outputLines = append(outputLines, "#duration_expr: Sprintf('%dh', (GetDecisionsCount(Alert.GetValue()) + 1) * 4)")
				logger.Debug("Disabled progressive ban for profile %s", currentProfileName)
			}
			durationExprProcessed = true
			continue
		}

		// Insert duration_expr after debug line if it doesn't exist yet
		if inProfile && debugLineProcessed && !durationExprProcessed && filtersRegex.MatchString(line) {
			debugLineProcessed = false // Reset flag

			// Insert duration_expr line before filters
			baseDuration := strings.TrimSuffix(banDuration, "h")
			if progressiveBan {
				formula := crowdsecProgressiveDurationExpr(baseDuration, multiplier)
				outputLines = append(outputLines, fmt.Sprintf("duration_expr: %s", formula))
				logger.Debug("Inserted progressive ban with multiplier %dx for profile %s", multiplier, currentProfileName)
			} else {
				// Insert commented duration_expr
				outputLines = append(outputLines, "#duration_expr: Sprintf('%dh', (GetDecisionsCount(Alert.GetValue()) + 1) * 4)")
				logger.Debug("Inserted commented duration_expr for profile %s", currentProfileName)
			}
			durationExprProcessed = true

			// Now add the filters line
			outputLines = append(outputLines, originalLine)
			continue
		}

		// Check for decisions section
		if inProfile && decisionsRegex.MatchString(line) {
			inDecisions = true
			outputLines = append(outputLines, originalLine)
			continue
		}

		// Check for duration line in decisions section
		if inProfile && inDecisions && durationRegex.MatchString(line) {
			// Extract indentation
			leadingSpaces := len(line) - len(strings.TrimLeft(line, " "))
			indent := strings.Repeat(" ", leadingSpaces)

			// Always update duration (will be ignored if duration_expr is active on profile level)
			newLine := fmt.Sprintf("%sduration: %s", indent, banDuration)
			outputLines = append(outputLines, newLine)
			logger.Debug("Updated duration to %s for profile %s", banDuration, currentProfileName)
			continue
		}

		// Check for end of decisions section (when we hit a line that doesn't start with spaces or is separator)
		if inDecisions && (strings.HasPrefix(line, "---") || (strings.TrimSpace(line) != "" && !strings.HasPrefix(line, " "))) {
			inDecisions = false
		}

		// Keep all other lines unchanged
		outputLines = append(outputLines, originalLine)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading profiles.yaml: %w", err)
	}

	if strings.Join(outputLines, "\n") == strings.Join(inputLines, "\n") {
		return errCrowdSecProfilesUnchanged
	}

	// Write back to file with sudo
	logger.Debug("Writing updated profiles to %s", profilesPath)

	// Create temporary file with unpredictable name (prevents TOCTOU symlink attacks)
	tmpFileHandle, err := os.CreateTemp("", "crowdsec-profiles-*.yaml")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpFile := tmpFileHandle.Name()

	writer := bufio.NewWriter(tmpFileHandle)
	for _, line := range outputLines {
		_, err := writer.WriteString(line + "\n")
		if err != nil {
			if closeErr := tmpFileHandle.Close(); closeErr != nil {
				logger.Warning("Failed to close temp file after write error: %v", closeErr)
			}
			return fmt.Errorf("failed to write to temp file: %w", err)
		}
	}

	if err := writer.Flush(); err != nil {
		if closeErr := tmpFileHandle.Close(); closeErr != nil {
			logger.Warning("Failed to close temp file after flush error: %v", closeErr)
		}
		return fmt.Errorf("failed to flush temp file: %w", err)
	}

	if err := tmpFileHandle.Close(); err != nil {
		return fmt.Errorf("failed to close temp file: %w", err)
	}

	// VALIDATE BEFORE APPLYING: Test the new config with CrowdSec
	logger.Debug("Validating new profiles.yaml before applying...")

	// Copy temp file to a test location (unpredictable name)
	testFileHandle, testErr := os.CreateTemp("", "crowdsec-profiles-test-*.yaml")
	if testErr != nil {
		_ = os.Remove(tmpFile)
		return fmt.Errorf("failed to create test file: %w", testErr)
	}
	testFile := testFileHandle.Name()
	_ = testFileHandle.Close()
	cmdCopy := execCommand("cp", tmpFile, testFile)
	if output, err := cmdCopy.CombinedOutput(); err != nil {
		_ = os.Remove(tmpFile) // Best-effort cleanup
		return fmt.Errorf("failed to create test file: %v - %s", err, string(output))
	}

	// Validate with CrowdSec config test (using actual profiles.yaml path for now, will replace after validation)
	// First, backup current profiles.yaml
	backupFile := profilesPath + ".backup"
	cmdBackup := execCommand("cp", profilesPath, backupFile)
	if output, err := cmdBackup.CombinedOutput(); err != nil {
		_ = os.Remove(tmpFile)  // Best-effort cleanup
		_ = os.Remove(testFile) // Best-effort cleanup
		return fmt.Errorf("failed to create backup: %v - %s", err, string(output))
	}

	// Replace profiles.yaml with new version for testing
	cmdReplace := execCommand("cp", tmpFile, profilesPath)
	if output, err := cmdReplace.CombinedOutput(); err != nil {
		_ = os.Remove(tmpFile)  // Best-effort cleanup
		_ = os.Remove(testFile) // Best-effort cleanup
		return fmt.Errorf("failed to copy test file: %v - %s", err, string(output))
	}

	// Run CrowdSec config validation
	cmdValidate := execCommand("crowdsec", "-c", "/etc/crowdsec/config.yaml", "-t")
	validateOutput, validateErr := cmdValidate.CombinedOutput()

	if validateErr != nil {
		// VALIDATION FAILED - RESTORE BACKUP!
		logger.Error("CrowdSec config validation FAILED! Restoring backup...")
		cmdRestore := execCommand("cp", backupFile, profilesPath)
		if restoreOutput, restoreErr := cmdRestore.CombinedOutput(); restoreErr != nil {
			logger.Error("Failed to restore backup: %v - %s", restoreErr, string(restoreOutput))
		} else {
			logger.Info("Backup restored successfully")
		}

		// Cleanup
		_ = os.Remove(tmpFile)                  // Best-effort cleanup
		_ = os.Remove(testFile)                 // Best-effort cleanup
		_ = execCommand("rm", backupFile).Run() // Best-effort cleanup

		return fmt.Errorf("CrowdSec config validation failed: %v - %s", validateErr, string(validateOutput))
	}

	// VALIDATION PASSED!
	logger.Info("CrowdSec config validation PASSED!")

	// Clean up backup and temp files
	_ = execCommand("rm", backupFile).Run() // Best-effort cleanup
	_ = os.Remove(tmpFile)                  // Best-effort cleanup
	_ = os.Remove(testFile)                 // Best-effort cleanup

	logger.Info("CrowdSec profiles.yaml updated and validated successfully")
	return nil
}

// reloadCrowdSecService reloads CrowdSec service to apply new settings
func (w *WebSocketAgent) reloadCrowdSecService() error {
	logger.Info("Reloading CrowdSec service...")

	// Try reload first (if supported)
	cmd := execCommand("systemctl", "reload", "crowdsec")
	_, err := cmd.CombinedOutput()

	if err != nil {
		// Reload not supported, try restart
		logger.Warning("CrowdSec reload not supported, performing restart: %v", err)
		cmd = execCommand("systemctl", "restart", "crowdsec")
		output, err := cmd.CombinedOutput()

		if err != nil {
			return fmt.Errorf("failed to restart CrowdSec service: %v - %s", err, string(output))
		}

		logger.Info("CrowdSec service restarted successfully")
	} else {
		logger.Info("CrowdSec service reloaded successfully")
	}

	return nil
}

// sendCrowdSecSettingsUpdateResponse sends response back to gateway
func (w *WebSocketAgent) sendCrowdSecSettingsUpdateResponse(success bool, message string, errorMsg string) {
	response := GatewayMessage{
		Type:      "crowdsec_settings_update_response",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"success": success,
			"message": message,
			"error":   errorMsg,
		},
	}

	w.writeMutex.Lock()
	defer w.writeMutex.Unlock()

	w.mutex.RLock()
	conn := w.conn
	w.mutex.RUnlock()

	if conn == nil {
		logger.Error("Failed to send crowdsec_settings_update_response: no connection")
		return
	}

	if err := conn.WriteJSON(response); err != nil {
		logger.Error("Failed to send crowdsec_settings_update_response: %v", err)
	} else {
		logger.Debug("Sent crowdsec_settings_update_response (success=%v)", success)
	}
}

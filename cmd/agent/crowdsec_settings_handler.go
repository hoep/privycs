package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// handleCrowdSecSettingsUpdate handles CrowdSec settings update from gateway
func (w *WebSocketAgent) handleCrowdSecSettingsUpdate(data map[string]interface{}) {
	log.Printf("[INFO] Received CrowdSec settings update from gateway")

	// Extract settings
	banDuration, _ := data["ban_duration"].(string)
	progressiveBan, _ := data["progressive_ban"].(bool)
	progressiveMultiplier, _ := data["progressive_multiplier"].(float64) // JSON numbers are float64
	debugMode, _ := data["debug_mode"].(bool)

	if banDuration == "" {
		log.Printf("[ERROR] Invalid ban_duration in settings update")
		w.sendCrowdSecSettingsUpdateResponse(false, "", "Invalid ban_duration")
		return
	}

	multiplier := int(progressiveMultiplier)
	log.Printf("[INFO] Applying CrowdSec settings: ban_duration=%s, progressive_ban=%v, multiplier=%d, debug=%v",
		banDuration, progressiveBan, multiplier, debugMode)

	// Check if CrowdSec is installed
	if !isCrowdSecInstalled() {
		log.Printf("[ERROR] CrowdSec is not installed on this agent")
		w.sendCrowdSecSettingsUpdateResponse(false, "", "CrowdSec is not installed")
		return
	}

	// Update profiles.yaml
	err := w.updateCrowdSecProfiles(banDuration, progressiveBan, multiplier, debugMode)
	if err != nil {
		log.Printf("[ERROR] Failed to update CrowdSec profiles.yaml: %v", err)
		w.sendCrowdSecSettingsUpdateResponse(false, "", fmt.Sprintf("Failed to update profiles.yaml: %v", err))
		return
	}

	// Reload CrowdSec service
	err = w.reloadCrowdSecService()
	if err != nil {
		log.Printf("[ERROR] Failed to reload CrowdSec service: %v", err)
		w.sendCrowdSecSettingsUpdateResponse(false, "", fmt.Sprintf("Settings applied but failed to reload service: %v", err))
		return
	}

	log.Printf("[SUCCESS] CrowdSec settings applied and service reloaded successfully")
	w.sendCrowdSecSettingsUpdateResponse(true, "CrowdSec settings applied successfully", "")
}

// updateCrowdSecProfiles edits /etc/crowdsec/profiles.yaml with new settings
func (w *WebSocketAgent) updateCrowdSecProfiles(banDuration string, progressiveBan bool, multiplier int, debugMode bool) error {
	profilesPath := "/etc/crowdsec/profiles.yaml"

	log.Printf("[DEBUG] Reading CrowdSec profiles from %s", profilesPath)

	// Read profiles.yaml
	file, err := os.Open(profilesPath) // #nosec G304 -- static CrowdSec configuration path
	if err != nil {
		return fmt.Errorf("failed to open profiles.yaml: %w", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			// Failed to close file
		}
	}()

	// Parse profiles and apply changes
	var outputLines []string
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

		// Check for profile name
		if matches := profileNameRegex.FindStringSubmatch(line); matches != nil {
			currentProfileName = strings.TrimSpace(matches[1])
			inProfile = (currentProfileName == "default_ip_remediation" || currentProfileName == "default_range_remediation")
			inDecisions = false
			debugLineProcessed = false
			durationExprProcessed = false

			if inProfile {
				log.Printf("[DEBUG] Found profile: %s at line %d", currentProfileName, lineNumber)
			}
			outputLines = append(outputLines, originalLine)
			continue
		}

		// Check for debug line (only for profiles we're updating)
		if inProfile && !inDecisions && debugRegex.MatchString(line) {
			// Replace debug line
			if debugMode {
				outputLines = append(outputLines, "debug: true")
				log.Printf("[DEBUG] Set debug: true for profile %s", currentProfileName)
			} else {
				outputLines = append(outputLines, "#debug: true")
				log.Printf("[DEBUG] Set debug: false (commented) for profile %s", currentProfileName)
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
				formula := fmt.Sprintf("Sprintf('%%dh', %s * (%d ^ GetDecisionsCount(Alert.GetValue())))", baseDuration, multiplier)
				outputLines = append(outputLines, fmt.Sprintf("duration_expr: %s", formula))
				log.Printf("[DEBUG] Enabled progressive ban with multiplier %dx for profile %s", multiplier, currentProfileName)
			} else {
				// Disable progressive ban (comment out)
				outputLines = append(outputLines, "#duration_expr: Sprintf('%dh', (GetDecisionsCount(Alert.GetValue()) + 1) * 4)")
				log.Printf("[DEBUG] Disabled progressive ban for profile %s", currentProfileName)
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
				formula := fmt.Sprintf("Sprintf('%%dh', %s * (%d ^ GetDecisionsCount(Alert.GetValue())))", baseDuration, multiplier)
				outputLines = append(outputLines, fmt.Sprintf("duration_expr: %s", formula))
				log.Printf("[DEBUG] Inserted progressive ban with multiplier %dx for profile %s", multiplier, currentProfileName)
			} else {
				// Insert commented duration_expr
				outputLines = append(outputLines, "#duration_expr: Sprintf('%dh', (GetDecisionsCount(Alert.GetValue()) + 1) * 4)")
				log.Printf("[DEBUG] Inserted commented duration_expr for profile %s", currentProfileName)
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
			log.Printf("[DEBUG] Updated duration to %s for profile %s", banDuration, currentProfileName)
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

	// Write back to file with sudo
	log.Printf("[DEBUG] Writing updated profiles to %s", profilesPath)

	// Create temporary file
	tmpFile := "/tmp/crowdsec_profiles_new.yaml"
	tmpFileHandle, err := os.Create(tmpFile)
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}

	writer := bufio.NewWriter(tmpFileHandle)
	for _, line := range outputLines {
		_, err := writer.WriteString(line + "\n")
		if err != nil {
			if closeErr := tmpFileHandle.Close(); closeErr != nil {
				log.Printf("Warning: Failed to close temp file after write error: %v", closeErr)
			}
			return fmt.Errorf("failed to write to temp file: %w", err)
		}
	}

	if err := writer.Flush(); err != nil {
		if closeErr := tmpFileHandle.Close(); closeErr != nil {
			log.Printf("Warning: Failed to close temp file after flush error: %v", closeErr)
		}
		return fmt.Errorf("failed to flush temp file: %w", err)
	}

	if err := tmpFileHandle.Close(); err != nil {
		return fmt.Errorf("failed to close temp file: %w", err)
	}

	// VALIDATE BEFORE APPLYING: Test the new config with CrowdSec
	log.Printf("[DEBUG] Validating new profiles.yaml before applying...")

	// Copy temp file to a test location
	testFile := "/tmp/crowdsec_profiles_test.yaml"
	cmdCopy := exec.Command("sudo", "cp", tmpFile, testFile)
	if output, err := cmdCopy.CombinedOutput(); err != nil {
		_ = os.Remove(tmpFile) // Best-effort cleanup
		return fmt.Errorf("failed to create test file: %v - %s", err, string(output))
	}

	// Validate with CrowdSec config test (using actual profiles.yaml path for now, will replace after validation)
	// First, backup current profiles.yaml
	backupFile := profilesPath + ".backup"
	cmdBackup := exec.Command("sudo", "cp", profilesPath, backupFile)
	if output, err := cmdBackup.CombinedOutput(); err != nil {
		_ = os.Remove(tmpFile)  // Best-effort cleanup
		_ = os.Remove(testFile) // Best-effort cleanup
		return fmt.Errorf("failed to create backup: %v - %s", err, string(output))
	}

	// Replace profiles.yaml with new version for testing
	cmdReplace := exec.Command("sudo", "cp", tmpFile, profilesPath)
	if output, err := cmdReplace.CombinedOutput(); err != nil {
		_ = os.Remove(tmpFile)  // Best-effort cleanup
		_ = os.Remove(testFile) // Best-effort cleanup
		return fmt.Errorf("failed to copy test file: %v - %s", err, string(output))
	}

	// Run CrowdSec config validation
	cmdValidate := exec.Command("sudo", "crowdsec", "-c", "/etc/crowdsec/config.yaml", "-t")
	validateOutput, validateErr := cmdValidate.CombinedOutput()

	if validateErr != nil {
		// VALIDATION FAILED - RESTORE BACKUP!
		log.Printf("[ERROR] CrowdSec config validation FAILED! Restoring backup...")
		cmdRestore := exec.Command("sudo", "cp", backupFile, profilesPath)
		if restoreOutput, restoreErr := cmdRestore.CombinedOutput(); restoreErr != nil {
			log.Printf("[CRITICAL] Failed to restore backup: %v - %s", restoreErr, string(restoreOutput))
		} else {
			log.Printf("[SUCCESS] Backup restored successfully")
		}

		// Cleanup
		_ = os.Remove(tmpFile)                           // Best-effort cleanup
		_ = os.Remove(testFile)                          // Best-effort cleanup
		_ = exec.Command("sudo", "rm", backupFile).Run() // Best-effort cleanup

		return fmt.Errorf("CrowdSec config validation failed: %v - %s", validateErr, string(validateOutput))
	}

	// VALIDATION PASSED!
	log.Printf("[SUCCESS] CrowdSec config validation PASSED!")

	// Clean up backup and temp files
	_ = exec.Command("sudo", "rm", backupFile).Run() // Best-effort cleanup
	_ = os.Remove(tmpFile)                           // Best-effort cleanup
	_ = os.Remove(testFile)                          // Best-effort cleanup

	log.Printf("[SUCCESS] CrowdSec profiles.yaml updated and validated successfully")
	return nil
}

// reloadCrowdSecService reloads CrowdSec service to apply new settings
func (w *WebSocketAgent) reloadCrowdSecService() error {
	log.Printf("[INFO] Reloading CrowdSec service...")

	// Try reload first (if supported)
	cmd := exec.Command("sudo", "systemctl", "reload", "crowdsec")
	output, err := cmd.CombinedOutput()

	if err != nil {
		// Reload not supported, try restart
		log.Printf("[WARN] CrowdSec reload not supported, performing restart: %v", err)
		cmd = exec.Command("sudo", "systemctl", "restart", "crowdsec")
		output, err = cmd.CombinedOutput()

		if err != nil {
			return fmt.Errorf("failed to restart CrowdSec service: %v - %s", err, string(output))
		}

		log.Printf("[SUCCESS] CrowdSec service restarted successfully")
	} else {
		log.Printf("[SUCCESS] CrowdSec service reloaded successfully")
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
		log.Printf("[ERROR] Failed to send crowdsec_settings_update_response: no connection")
		return
	}

	if err := conn.WriteJSON(response); err != nil {
		log.Printf("[ERROR] Failed to send crowdsec_settings_update_response: %v", err)
	} else {
		log.Printf("[DEBUG] Sent crowdsec_settings_update_response (success=%v)", success)
	}
}

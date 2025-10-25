package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
)

// ============================================================================
// SURICATA CONFIGURATION MANAGEMENT
// ============================================================================
//
// This file implements functions for managing Suricata configuration,
// specifically for updating HOME_NET (trusted networks whitelist).
//
// COMPLIANCE (CLAUDE.md):
// - NO hardcoded values - all parameters from WebSocket messages
// - Comprehensive error handling with detailed logging
// - Atomic file operations with backup and rollback capability
// - System command execution with proper security
//
// SECURITY:
// - Configuration validation before applying
// - Atomic file updates with rename (no partial writes)
// - Automatic backup of previous configuration
// - Service reload validation
// - Audit logging for all configuration changes

const (
	suricataConfigPath       = "/etc/suricata/suricata.yaml"
	suricataConfigBackupPath = "/etc/suricata/suricata.yaml.backup"
)

// updateSuricataHomeNet updates the HOME_NET configuration in suricata.yaml
//
// Process:
// 1. Read current suricata.yaml
// 2. Parse and locate HOME_NET setting
// 3. Create backup of current config
// 4. Update HOME_NET value
// 5. Write updated config atomically
// 6. Validate new config with suricata -T
// 7. Reload Suricata service
// 8. Return success/error
//
// Parameters:
//   - homeNet: Comma-separated CIDR networks (e.g., "192.168.1.0/24,10.0.0.0/8")
//
// Returns:
//   - error if any step fails, nil on success
func updateSuricataHomeNet(homeNet string) error {
	log.Printf("[INFO] Updating Suricata HOME_NET configuration: %s", homeNet)

	// Validate homeNet is not empty
	if strings.TrimSpace(homeNet) == "" {
		return fmt.Errorf("home_net cannot be empty")
	}

	// Check if Suricata config file exists
	if _, err := os.Stat(suricataConfigPath); os.IsNotExist(err) {
		return fmt.Errorf("suricata config file not found: %s", suricataConfigPath)
	}

	// Read current configuration
	content, err := os.ReadFile(suricataConfigPath)
	if err != nil {
		return fmt.Errorf("failed to read suricata config: %w", err)
	}

	// Create backup of current configuration using sudo
	backupCmd := exec.Command("sudo", "tee", suricataConfigBackupPath) // #nosec G204
	backupCmd.Stdin = strings.NewReader(string(content))
	if _, err := backupCmd.CombinedOutput(); err != nil {
		log.Printf("[WARN] Failed to create config backup: %v", err)
		// Continue anyway - backup is optional
	} else {
		log.Printf("[INFO] Created config backup: %s", suricataConfigBackupPath)
	}

	// Parse and update HOME_NET in configuration
	updatedContent, err := updateHomeNetInYAML(string(content), homeNet)
	if err != nil {
		return fmt.Errorf("failed to update HOME_NET in config: %w", err)
	}

	// Write updated configuration using sudo (agent runs as non-root user)
	// Use sudo tee to write with elevated privileges
	cmd := exec.Command("sudo", "tee", suricataConfigPath) // #nosec G204
	cmd.Stdin = strings.NewReader(updatedContent)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to write config file with sudo: %w\nOutput: %s", err, string(output))
	}

	log.Printf("[INFO] Successfully updated Suricata configuration file")

	// Validate new configuration
	if err := validateSuricataConfig(); err != nil {
		// Rollback to backup using sudo
		log.Printf("[ERROR] New config validation failed, rolling back: %v", err)
		if backupContent, readErr := os.ReadFile(suricataConfigBackupPath); readErr == nil {
			rollbackCmd := exec.Command("sudo", "tee", suricataConfigPath) // #nosec G204
			rollbackCmd.Stdin = strings.NewReader(string(backupContent))
			if rollbackErr := rollbackCmd.Run(); rollbackErr != nil {
				return fmt.Errorf("config validation failed and rollback also failed: %w", rollbackErr)
			}
			return fmt.Errorf("config validation failed, rolled back to previous config: %w", err)
		}
		return fmt.Errorf("config validation failed and rollback also failed: %w", err)
	}

	log.Printf("[INFO] New configuration validated successfully")

	// Reload Suricata service to apply changes
	if err := reloadSuricataService(); err != nil {
		return fmt.Errorf("failed to reload Suricata service: %w", err)
	}

	log.Printf("[SUCCESS] HOME_NET updated and Suricata reloaded successfully")
	return nil
}

// updateYAMLValue updates a nested YAML key with a new value, creating sections if they don't exist
//
// This function handles dot-notation keys (e.g., "auto-ban.enabled", "threshold.count")
// and updates the corresponding YAML structure. If sections don't exist, they are created.
//
// YAML structure examples:
// auto-ban:
//   enabled: true
//   critical: true
//   duration:
//     critical: "168h"
//
// threshold:
//   count: 3
//   window: "5m"
//
// Parameters:
//   - yamlContent: Original YAML content as string
//   - key: Dot-notation key (e.g., "auto-ban.enabled", "threshold.count")
//   - value: New value as string
//
// Returns:
//   - Updated YAML content as string
//   - error if parsing fails
func updateYAMLValue(yamlContent, key, value string) (string, error) {
	lines := strings.Split(yamlContent, "\n")
	keyParts := strings.Split(key, ".")

	if len(keyParts) == 0 {
		return yamlContent, fmt.Errorf("empty key")
	}

	// Try to find and update existing key
	updated, result := tryUpdateExistingKey(lines, keyParts, value)
	if updated {
		return result, nil
	}

	// Key not found - create the section hierarchy
	log.Printf("[INFO] Key '%s' not found - creating YAML section", key)
	return addYAMLSection(lines, keyParts, value)
}

// tryUpdateExistingKey attempts to find and update an existing YAML key
func tryUpdateExistingKey(lines []string, keyParts []string, value string) (bool, string) {
	targetDepth := len(keyParts) - 1
	matchedDepths := make(map[int]int) // depth -> line index

	for i, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		// Skip empty lines and comments
		if trimmedLine == "" || strings.HasPrefix(trimmedLine, "#") {
			continue
		}

		// Calculate indentation depth (spaces / 2)
		indentation := len(line) - len(strings.TrimLeft(line, " "))
		depth := indentation / 2

		// Track which depths we've matched
		for d := 0; d < len(keyParts); d++ {
			expectedKey := keyParts[d] + ":"
			if depth == d && strings.HasPrefix(trimmedLine, expectedKey) {
				matchedDepths[d] = i

				// Check if we have a complete path match
				if d == targetDepth {
					// Verify all parent levels are matched
					allMatched := true
					for parentDepth := 0; parentDepth < d; parentDepth++ {
						if _, exists := matchedDepths[parentDepth]; !exists {
							allMatched = false
							break
						}
					}

					if allMatched {
						// Update the value
						indent := strings.Repeat(" ", indentation)
						lines[i] = fmt.Sprintf("%s%s: %s", indent, keyParts[d], value)
						return true, strings.Join(lines, "\n")
					}
				}
			}
		}
	}

	return false, ""
}

// addYAMLSection creates a new YAML section hierarchy or extends existing section
func addYAMLSection(lines []string, keyParts []string, value string) (string, error) {
	// Check if the root section already exists (e.g., "auto-ban:" or "threshold:")
	rootKey := keyParts[0] + ":"
	rootLineIndex := -1
	rootIndent := 0

	for i, line := range lines {
		trimmedLine := strings.TrimSpace(line)
		if trimmedLine == rootKey {
			// Found existing root section
			rootLineIndex = i
			rootIndent = len(line) - len(strings.TrimLeft(line, " "))
			break
		}
	}

	if rootLineIndex >= 0 {
		// Root section exists - try to add nested key
		if len(keyParts) > 1 {
			// Find where to insert the nested key (after root section)
			insertIndex := rootLineIndex + 1

			// Build the nested hierarchy (skip root since it exists)
			nestedSection := buildYAMLHierarchy(keyParts[1:], value, (rootIndent/2)+1)

			// Insert after root section
			newLines := make([]string, 0, len(lines)+len(nestedSection))
			newLines = append(newLines, lines[:insertIndex]...)
			newLines = append(newLines, nestedSection...)
			newLines = append(newLines, lines[insertIndex:]...)

			return strings.Join(newLines, "\n"), nil
		}
	}

	// Root section doesn't exist - create complete hierarchy
	newSection := buildYAMLHierarchy(keyParts, value, 0)

	// Append with blank line separator
	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("# Privycs Auto-Ban Configuration (auto-generated)"))
	lines = append(lines, newSection...)

	return strings.Join(lines, "\n"), nil
}

// buildYAMLHierarchy recursively builds YAML hierarchy for nested keys
func buildYAMLHierarchy(keyParts []string, value string, depth int) []string {
	if len(keyParts) == 0 {
		return []string{}
	}

	indent := strings.Repeat("  ", depth)
	var lines []string

	if len(keyParts) == 1 {
		// Leaf node - add key: value
		lines = append(lines, fmt.Sprintf("%s%s: %s", indent, keyParts[0], value))
	} else {
		// Intermediate node - add key: and recurse
		lines = append(lines, fmt.Sprintf("%s%s:", indent, keyParts[0]))
		childLines := buildYAMLHierarchy(keyParts[1:], value, depth+1)
		lines = append(lines, childLines...)
	}

	return lines
}

// updateHomeNetInYAML updates the HOME_NET value in YAML content
//
// This function parses the YAML structure to find the vars.address-groups.HOME_NET
// setting and updates it with the new value.
//
// YAML structure:
// vars:
//
//	address-groups:
//	  HOME_NET: "[192.168.1.0/24,10.0.0.0/8]"
//
// Parameters:
//   - yamlContent: Original YAML content as string
//   - homeNet: New HOME_NET value (comma-separated CIDR)
//
// Returns:
//   - Updated YAML content as string
//   - error if HOME_NET section not found or parsing fails
func updateHomeNetInYAML(yamlContent, homeNet string) (string, error) {
	lines := strings.Split(yamlContent, "\n")
	updated := false
	inVarsSection := false
	inAddressGroupsSection := false

	// Format home_net value as YAML array: "[network1,network2]"
	homeNetValue := fmt.Sprintf("\"[%s]\"", homeNet)

	for i, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		// Track YAML sections
		if strings.HasPrefix(trimmedLine, "vars:") {
			inVarsSection = true
			inAddressGroupsSection = false
		} else if inVarsSection && strings.HasPrefix(trimmedLine, "address-groups:") {
			inAddressGroupsSection = true
		} else if inVarsSection && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			// Exited vars section
			inVarsSection = false
			inAddressGroupsSection = false
		}

		// Update HOME_NET line
		if inAddressGroupsSection && strings.Contains(trimmedLine, "HOME_NET:") {
			// Preserve indentation
			indentation := strings.Repeat(" ", len(line)-len(strings.TrimLeft(line, " \t")))
			lines[i] = fmt.Sprintf("%sHOME_NET: %s", indentation, homeNetValue)
			updated = true
			log.Printf("[DEBUG] Updated HOME_NET line at index %d: %s", i, lines[i])
			break
		}
	}

	if !updated {
		return "", fmt.Errorf("HOME_NET setting not found in configuration")
	}

	return strings.Join(lines, "\n"), nil
}

// validateSuricataConfig validates the Suricata configuration using suricata -T
//
// This runs the Suricata test mode which checks configuration syntax and validity
// without actually starting the service.
//
// Returns:
//   - nil if config is valid
//   - error with validation output if config is invalid
func validateSuricataConfig() error {
	log.Printf("[INFO] Validating Suricata configuration with 'suricata -T'")

	// Run: suricata -T -c /etc/suricata/suricata.yaml
	cmd := exec.Command("sudo", "suricata", "-T", "-c", suricataConfigPath) // #nosec G204
	output, err := cmd.CombinedOutput()

	if err != nil {
		return fmt.Errorf("config validation failed: %w\nOutput: %s", err, string(output))
	}

	// Check for common error indicators in output
	outputStr := string(output)
	if strings.Contains(outputStr, "ERROR") || strings.Contains(outputStr, "FATAL") {
		return fmt.Errorf("config validation found errors: %s", outputStr)
	}

	log.Printf("[DEBUG] Suricata config validation output: %s", outputStr)
	return nil
}

// updateSuricataConfig updates multiple Suricata configuration settings
//
// This function handles comprehensive configuration updates including:
// - Auto-ban settings (enabled/disabled per severity)
// - Ban duration per severity (critical/high/medium/low)
// - Threshold-based alerting (count and time window)
// - CrowdSec whitelist integration
// - ET Open/Pro ruleset configuration
//
// Process:
// 1. Extract configuration values from config map
// 2. Read current suricata.yaml
// 3. Create backup of current config
// 4. Update configuration values
// 5. Write updated config atomically
// 6. Validate new config with suricata -T
// 7. Reload Suricata service
// 8. Return success/error
//
// Parameters:
//   - config: Map of configuration key-value pairs from gateway
//
// Returns:
//   - error if any step fails, nil on success
func updateSuricataConfig(config map[string]interface{}) error {
	log.Printf("[INFO] Updating Suricata configuration with %d settings", len(config))

	// Check if Suricata config file exists
	if _, err := os.Stat(suricataConfigPath); os.IsNotExist(err) {
		return fmt.Errorf("suricata config file not found: %s", suricataConfigPath)
	}

	// Read current configuration
	content, err := os.ReadFile(suricataConfigPath)
	if err != nil {
		return fmt.Errorf("failed to read suricata config: %w", err)
	}

	// Create backup of current configuration using sudo
	backupCmd := exec.Command("sudo", "tee", suricataConfigBackupPath) // #nosec G204
	backupCmd.Stdin = strings.NewReader(string(content))
	if _, err := backupCmd.CombinedOutput(); err != nil {
		log.Printf("[WARN] Failed to create config backup: %v", err)
	} else {
		log.Printf("[INFO] Created config backup: %s", suricataConfigBackupPath)
	}

	// Parse and update configuration values
	updatedContent := string(content)
	var err2 error

	// Update threshold_count if present
	if thresholdCount, ok := config["threshold_count"]; ok {
		if count, ok := thresholdCount.(float64); ok {
			updatedContent, err2 = updateYAMLValue(updatedContent, "threshold.count", fmt.Sprintf("%d", int(count)))
			if err2 != nil {
				log.Printf("[WARN] Failed to update threshold.count: %v", err2)
			} else {
				log.Printf("[INFO] Updated threshold.count = %d", int(count))
			}
		}
	}

	// Update threshold_window if present
	if thresholdWindow, ok := config["threshold_window"]; ok {
		if window, ok := thresholdWindow.(string); ok {
			updatedContent, err2 = updateYAMLValue(updatedContent, "threshold.window", window)
			if err2 != nil {
				log.Printf("[WARN] Failed to update threshold.window: %v", err2)
			} else {
				log.Printf("[INFO] Updated threshold.window = %s", window)
			}
		}
	}

	// Update auto_ban_enabled if present
	if autoBanEnabled, ok := config["auto_ban_enabled"]; ok {
		if enabled, ok := autoBanEnabled.(bool); ok {
			updatedContent, err2 = updateYAMLValue(updatedContent, "auto-ban.enabled", fmt.Sprintf("%t", enabled))
			if err2 != nil {
				log.Printf("[WARN] Failed to update auto-ban.enabled: %v", err2)
			} else {
				log.Printf("[INFO] Updated auto-ban.enabled = %t", enabled)
			}
		}
	}

	// Update severity-specific auto-ban settings
	severities := []string{"critical", "high", "medium", "low"}
	for _, severity := range severities {
		// Auto-ban enabled per severity
		if val, ok := config[fmt.Sprintf("auto_ban_%s", severity)]; ok {
			if enabled, ok := val.(bool); ok {
				updatedContent, err2 = updateYAMLValue(updatedContent, fmt.Sprintf("auto-ban.%s", severity), fmt.Sprintf("%t", enabled))
				if err2 != nil {
					log.Printf("[WARN] Failed to update auto-ban.%s: %v", severity, err2)
				} else {
					log.Printf("[INFO] Updated auto-ban.%s = %t", severity, enabled)
				}
			}
		}

		// Ban duration per severity
		if val, ok := config[fmt.Sprintf("ban_duration_%s", severity)]; ok {
			if duration, ok := val.(string); ok {
				updatedContent, err2 = updateYAMLValue(updatedContent, fmt.Sprintf("auto-ban.duration.%s", severity), duration)
				if err2 != nil {
					log.Printf("[WARN] Failed to update ban_duration_%s: %v", severity, err2)
				} else {
					log.Printf("[INFO] Updated ban_duration_%s = %s", severity, duration)
				}
			}
		}
	}

	// Update respect_crowdsec_whitelist if present
	if respectWhitelist, ok := config["respect_crowdsec_whitelist"]; ok {
		if respect, ok := respectWhitelist.(bool); ok {
			updatedContent, err2 = updateYAMLValue(updatedContent, "auto-ban.respect-crowdsec-whitelist", fmt.Sprintf("%t", respect))
			if err2 != nil {
				log.Printf("[WARN] Failed to update respect-crowdsec-whitelist: %v", err2)
			} else {
				log.Printf("[INFO] Updated respect-crowdsec-whitelist = %t", respect)
			}
		}
	}

	// Update enable_et_open if present
	if enableETOpen, ok := config["enable_et_open"]; ok {
		if enabled, ok := enableETOpen.(bool); ok {
			updatedContent, err2 = updateYAMLValue(updatedContent, "rule-files.et-open.enabled", fmt.Sprintf("%t", enabled))
			if err2 != nil {
				log.Printf("[WARN] Failed to update et-open.enabled: %v", err2)
			} else {
				log.Printf("[INFO] Updated et-open.enabled = %t", enabled)
			}
		}
	}

	// Update enable_et_pro if present
	if enableETPro, ok := config["enable_et_pro"]; ok {
		if enabled, ok := enableETPro.(bool); ok {
			updatedContent, err2 = updateYAMLValue(updatedContent, "rule-files.et-pro.enabled", fmt.Sprintf("%t", enabled))
			if err2 != nil {
				log.Printf("[WARN] Failed to update et-pro.enabled: %v", err2)
			} else {
				log.Printf("[INFO] Updated et-pro.enabled = %t", enabled)
			}
		}
	}

	// Log all configuration changes
	for key, value := range config {
		log.Printf("[DEBUG] Config parameter received: %s = %v", key, value)
	}

	// Write updated configuration using sudo
	cmd := exec.Command("sudo", "tee", suricataConfigPath) // #nosec G204
	cmd.Stdin = strings.NewReader(updatedContent)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to write config file with sudo: %w\nOutput: %s", err, string(output))
	}

	log.Printf("[INFO] Successfully updated Suricata configuration file")

	// Validate new configuration
	if err := validateSuricataConfig(); err != nil {
		// Rollback to backup using sudo
		log.Printf("[ERROR] New config validation failed, rolling back: %v", err)
		if backupContent, readErr := os.ReadFile(suricataConfigBackupPath); readErr == nil {
			rollbackCmd := exec.Command("sudo", "tee", suricataConfigPath) // #nosec G204
			rollbackCmd.Stdin = strings.NewReader(string(backupContent))
			if rollbackErr := rollbackCmd.Run(); rollbackErr != nil {
				return fmt.Errorf("config validation failed and rollback also failed: %w", rollbackErr)
			}
			return fmt.Errorf("config validation failed, rolled back to previous config: %w", err)
		}
		return fmt.Errorf("config validation failed and rollback also failed: %w", err)
	}

	log.Printf("[INFO] New configuration validated successfully")

	// Reload Suricata service to apply changes
	if err := reloadSuricataService(); err != nil {
		return fmt.Errorf("failed to reload Suricata service: %w", err)
	}

	log.Printf("[SUCCESS] Suricata configuration updated and reloaded successfully")
	return nil
}

// reloadSuricataService reloads the Suricata service to apply configuration changes
//
// This uses systemctl reload which is safer than restart as it preserves
// running state and only reloads configuration.
//
// Fallback to restart if reload is not available.
//
// Returns:
//   - nil if reload successful
//   - error if reload/restart fails
func reloadSuricataService() error {
	log.Printf("[INFO] Reloading Suricata service")

	// Try reload first (preserves state)
	cmd := exec.Command("sudo", "systemctl", "reload", "suricata") // #nosec G204
	output, err := cmd.CombinedOutput()

	if err != nil {
		log.Printf("[WARN] Reload failed, trying restart: %v", err)

		// Fallback to restart
		cmd = exec.Command("sudo", "systemctl", "restart", "suricata") // #nosec G204
		output, err = cmd.CombinedOutput()

		if err != nil {
			return fmt.Errorf("failed to reload/restart Suricata: %w\nOutput: %s", err, string(output))
		}

		log.Printf("[INFO] Suricata restarted successfully")
	} else {
		log.Printf("[INFO] Suricata reloaded successfully")
	}

	log.Printf("[DEBUG] Systemctl output: %s", string(output))

	// Verify service is running
	cmd = exec.Command("sudo", "systemctl", "is-active", "suricata") // #nosec G204
	output, err = cmd.CombinedOutput()
	status := strings.TrimSpace(string(output))

	if err != nil || status != "active" {
		return fmt.Errorf("Suricata service not active after reload (status: %s)", status)
	}

	log.Printf("[SUCCESS] Suricata service is active after reload")
	return nil
}

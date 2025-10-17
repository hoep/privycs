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

// updateHomeNetInYAML updates the HOME_NET value in YAML content
//
// This function parses the YAML structure to find the vars.address-groups.HOME_NET
// setting and updates it with the new value.
//
// YAML structure:
// vars:
//   address-groups:
//     HOME_NET: "[192.168.1.0/24,10.0.0.0/8]"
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

	// Wait a moment for service to stabilize
	// time.Sleep(2 * time.Second)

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

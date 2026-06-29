package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/hoep/privycs/pkg/security"
)

// HandleConfigPrivycs reads and returns the entire Privycs configuration
func (h *APIHandlers) HandleConfigPrivycs(w http.ResponseWriter, r *http.Request) {
	h.enableCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Read the configuration file
	configPath := privycsConfigPath()
	data, err := os.ReadFile(configPath) // #nosec G304 -- configPath is privycsConfigPath(): a fixed config location (env override / /etc / in-tree), not user input
	if err != nil {
		h.sendJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to read configuration: %v", err),
		})
		return
	}

	// Parse the configuration
	var config map[string]interface{}
	if err := json.Unmarshal(data, &config); err != nil {
		h.sendJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to parse configuration: %v", err),
		})
		return
	}

	h.sendJSON(w, map[string]interface{}{
		"success": true,
		"config":  config,
	})
}

// HandleConfigPrivycsSystem saves system configuration
func (h *APIHandlers) HandleConfigPrivycsSystem(w http.ResponseWriter, r *http.Request) {
	h.enableCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Read the request body
	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		h.sendJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Invalid request body: %v", err),
		})
		return
	}

	// Read existing configuration
	configPath := privycsConfigPath()
	data, err := os.ReadFile(configPath) // #nosec G304 -- configPath is privycsConfigPath(): a fixed config location (env override / /etc / in-tree), not user input
	if err != nil {
		h.sendJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to read configuration: %v", err),
		})
		return
	}

	var config map[string]interface{}
	if err := json.Unmarshal(data, &config); err != nil {
		h.sendJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to parse configuration: %v", err),
		})
		return
	}

	// Update system configuration
	if env, ok := updates["environment"]; ok {
		config["environment"] = env
	}
	if sysConfig, ok := updates["system_config"]; ok {
		config["system_config"] = sysConfig
	}
	if logging, ok := updates["logging"]; ok {
		config["logging"] = logging
	}

	// Save the updated configuration
	if err := h.saveConfig(configPath, config); err != nil {
		h.sendJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to save configuration: %v", err),
		})
		return
	}

	h.sendJSON(w, map[string]interface{}{
		"success": true,
		"message": "System configuration saved successfully",
	})
}

// saveConfig saves configuration to file with backup and atomic write
func (h *APIHandlers) saveConfig(configPath string, config map[string]interface{}) error {
	// Validate config path
	if err := security.ValidatePath(configPath); err != nil {
		return fmt.Errorf("config path validation failed for '%s': %w", configPath, err)
	}

	// Create a backup
	backupPath := configPath + ".backup"
	// #nosec G304 -- Path validated by security.ValidatePath above
	if data, err := os.ReadFile(configPath); err == nil {
		// Configuration backup - owner only for security
		_ = os.WriteFile(backupPath, data, 0600)
	}

	// Marshal the configuration with indentation
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal configuration: %v", err)
	}

	// Write to a temporary file first
	tempFile := configPath + ".tmp"
	// Temporary configuration file - owner only for security
	if err := os.WriteFile(tempFile, data, 0600); err != nil {
		return fmt.Errorf("failed to write temporary file: %v", err)
	}

	// Rename the temporary file to the actual configuration file
	if err := os.Rename(tempFile, configPath); err != nil {
		// Try to restore from backup if rename fails
		// Validate backup path (it's derived from configPath, so should be safe, but validate anyway)
		if verr := security.ValidatePath(backupPath); verr == nil {
			// #nosec G304 -- Path validated by security.ValidatePath above
			if backupData, berr := os.ReadFile(backupPath); berr == nil {
				// Configuration restore - owner only for security
				_ = os.WriteFile(configPath, backupData, 0600)
			}
		}
		return fmt.Errorf("failed to save configuration: %v", err)
	}

	return nil
}

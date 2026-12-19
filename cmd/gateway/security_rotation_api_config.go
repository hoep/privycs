package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/hoep/privycs/pkg/security"
)

// updateJWTSecret updates the JWT secret in configuration
func (api *SecurityRotationAPI) updateJWTSecret(newSecret string) error {
	// Update the JWT secret in the gateway's auth service
	if api.gateway != nil && api.gateway.authManager != nil {
		// Update the auth service with new JWT secret
		err := api.gateway.authManager.UpdateJWTSecret(newSecret)
		if err != nil {
			return fmt.Errorf("failed to update auth service JWT secret: %w", err)
		}
		logger.Info("Auth service JWT secret updated and sessions invalidated")
	}

	// Update the configuration file (privycs.json)
	err := api.updateConfigurationFile(newSecret)
	if err != nil {
		return fmt.Errorf("failed to update configuration file: %w", err)
	}

	logger.Info("JWT secret updated successfully in configuration")
	return nil
}

// updateConfigurationFile updates the JWT secret in privycs.json
func (api *SecurityRotationAPI) updateConfigurationFile(newSecret string) error {
	configPath := privycsConfigPath()

	// Read current configuration
	configData, err := os.ReadFile(configPath) // #nosec G304 -- configPath is privycsConfigPath(): a fixed config location, not user input
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse JSON
	var config map[string]interface{}
	if err := json.Unmarshal(configData, &config); err != nil {
		return fmt.Errorf("failed to parse config JSON: %w", err)
	}

	// Update JWT secret in security section
	if security, ok := config["security"].(map[string]interface{}); ok {
		security["jwt_secret"] = newSecret
	} else {
		// Create security section if it doesn't exist
		config["security"] = map[string]interface{}{
			"jwt_secret": newSecret,
		}
	}

	// Write back to file with proper formatting
	updatedData, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal updated config: %w", err)
	}

	// Write to file
	// Configuration with JWT secret - owner only for security
	if err := os.WriteFile(configPath, updatedData, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	logger.Info("Configuration file updated with new JWT secret")
	return nil
}

// updateDatabasePasswordInConfig updates the privycs.json file with new database password
func (api *SecurityRotationAPI) updateDatabasePasswordInConfig(username, newPassword string) error {
	// Resolve the canonical path first, then fall back to in-tree locations.
	configPaths := []string{privycsConfigPath(), "config/privycs.json", "privycs.json"}
	var configPath string
	var configData []byte
	var err error

	for _, path := range configPaths {
		// The default path is relative to the working directory, and
		// ValidatePath rejects relative paths: until 0.9.6.28 every candidate
		// was skipped and no rotation could ever write the file.
		if abs, aerr := filepath.Abs(path); aerr == nil {
			path = abs
		}
		// Validate path to prevent directory traversal
		if err := security.ValidatePath(path); err != nil {
			logger.Info("Skipping invalid config path '%s': %v", path, err)
			continue
		}

		configData, err = os.ReadFile(path) // #nosec G304 -- path validated by security.ValidatePath above
		if err == nil {
			configPath = path
			break
		}
	}

	if configPath == "" {
		if err == nil {
			err = fmt.Errorf("no usable path among %v", configPaths)
		}
		return fmt.Errorf("failed to read configuration file: %w", err)
	}

	// Parse JSON
	var config map[string]interface{}
	if err := json.Unmarshal(configData, &config); err != nil {
		return fmt.Errorf("failed to parse config JSON: %w", err)
	}

	// Update database password in database section
	if database, ok := config["database"].(map[string]interface{}); ok {
		// Verify that the username matches before updating
		if currentUser, exists := database["username"].(string); exists && currentUser == username {
			database["password"] = newPassword
			logger.Info("Updated database password for user %s in configuration", username)
		} else if !exists {
			return fmt.Errorf("database username not found in configuration")
		} else {
			return fmt.Errorf("username mismatch: config has %s, rotation request for %s", currentUser, username)
		}
	} else {
		return fmt.Errorf("database section not found in configuration")
	}

	// Write back to file with proper formatting
	updatedData, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal updated config: %w", err)
	}

	// Create backup before writing
	backupPath := configPath + ".backup." + time.Now().Format("20060102-150405")
	// Configuration backup with credentials - owner only for security
	if err := os.WriteFile(backupPath, configData, 0600); err != nil {
		logger.Warning("Failed to create config backup: %v", err)
	} else {
		logger.Info("Configuration backup created: %s", backupPath)
	}

	// Write to file
	// Configuration with database credentials - owner only for security
	if err := os.WriteFile(configPath, updatedData, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	logger.Info("Configuration file %s updated with new database password", configPath)
	return nil
}

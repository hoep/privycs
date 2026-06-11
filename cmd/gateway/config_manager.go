package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ConfigManager handles reliable configuration file operations
type ConfigManager struct {
	configPath string
}

// NewConfigManager creates a new configuration manager
func NewConfigManager(configPath string) *ConfigManager {
	return &ConfigManager{
		configPath: configPath,
	}
}

// LoadDatabaseConfig loads database configuration from privycs.json
func (cm *ConfigManager) LoadDatabaseConfig() (DatabaseConfig, error) {
	configData, err := ioutil.ReadFile(cm.configPath)
	if err != nil {
		return DatabaseConfig{}, fmt.Errorf("failed to read config file: %w", err)
	}

	var fullConfig map[string]interface{}
	if err := json.Unmarshal(configData, &fullConfig); err != nil {
		return DatabaseConfig{}, fmt.Errorf("failed to parse config file: %w", err)
	}

	database, ok := fullConfig["database"].(map[string]interface{})
	if !ok {
		return DatabaseConfig{}, fmt.Errorf("database section not found in config")
	}

	// Extract database configuration with proper type assertions
	config := DatabaseConfig{
		Host:            getStringValue(database, "host", "localhost"),
		Port:            getIntValue(database, "port", 5432),
		Name:            getStringValue(database, "name", "privycs"),
		Username:        getStringValue(database, "username", "privycs"),
		Password:        getStringValue(database, "password", ""),
		SSLMode:         getStringValue(database, "ssl_mode", "disable"),
		MaxConnections:  getIntValue(database, "max_connections", 25),
		ConnectTimeout:  time.Duration(getIntValue(database, "connection_timeout_seconds", 30)) * time.Second,
		MaxIdleConns:    getIntValue(database, "max_idle_conns", 10),
		MaxOpenConns:    getIntValue(database, "max_open_conns", 25),
		ConnMaxLifetime: time.Duration(getIntValue(database, "conn_max_lifetime_minutes", 30)) * time.Minute,
	}

	if config.Password == "" {
		return DatabaseConfig{}, fmt.Errorf("database password not configured")
	}

	return config, nil
}

// SaveDatabasePassword saves database password reliably to privycs.json
func (cm *ConfigManager) SaveDatabasePassword(newPassword string) error {
	logger.Info("Starting reliable save of database password")

	// Step 1: Read current complete privycs.json structure
	configData, err := ioutil.ReadFile(cm.configPath)
	if err != nil {
		return fmt.Errorf("failed to read current config: %w", err)
	}

	// Step 2: Parse current config into generic map to preserve all fields
	var config map[string]interface{}
	if err := json.Unmarshal(configData, &config); err != nil {
		return fmt.Errorf("failed to parse current config: %w", err)
	}

	// Step 3: Create backup of current file
	backupPath := fmt.Sprintf("%s.backup.%s", cm.configPath, time.Now().Format("20060102-150405"))
	if err := ioutil.WriteFile(backupPath, configData, 0600); err != nil {
		logger.Warning("Failed to create backup: %v", err)
		// Continue anyway - backup failure shouldn't block operation
	} else {
		logger.Info("Configuration backup created: %s", backupPath)
	}

	// Step 4: Update only the database password field
	if database, ok := config["database"].(map[string]interface{}); ok {
		database["password"] = newPassword
		logger.Info("Updated database password in configuration")
	} else {
		return fmt.Errorf("database section not found in configuration")
	}

	// Step 5: Marshal updated config with pretty formatting
	updatedData, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal updated config: %w", err)
	}

	// Step 6: Write to temporary file first (atomic operation)
	tempPath := cm.configPath + ".tmp"
	if err := ioutil.WriteFile(tempPath, updatedData, 0600); err != nil {
		return fmt.Errorf("failed to write temporary config: %w", err)
	}

	// Step 7: Atomic rename (atomic operation on most filesystems)
	if err := os.Rename(tempPath, cm.configPath); err != nil {
		// Cleanup temp file on failure
		_ = os.Remove(tempPath) // Best-effort cleanup
		return fmt.Errorf("failed to atomically update config: %w", err)
	}

	// Step 8: Verify the write by reading back
	verifyData, err := ioutil.ReadFile(cm.configPath)
	if err != nil {
		return fmt.Errorf("failed to verify config write: %w", err)
	}

	var verifyConfig map[string]interface{}
	if err := json.Unmarshal(verifyData, &verifyConfig); err != nil {
		return fmt.Errorf("failed to parse verification config: %w", err)
	}

	// Verify password was saved correctly
	if database, ok := verifyConfig["database"].(map[string]interface{}); ok {
		if savedPassword, ok := database["password"].(string); ok && savedPassword == newPassword {
			logger.Info("Database configuration saved and verified successfully")
			return nil
		}
	}

	return fmt.Errorf("configuration verification failed - password mismatch")
}

// Helper functions for safe type conversion from interface{}
func getStringValue(data map[string]interface{}, key, defaultValue string) string {
	if value, ok := data[key].(string); ok {
		return value
	}
	return defaultValue
}

func getIntValue(data map[string]interface{}, key string, defaultValue int) int {
	if value, ok := data[key].(float64); ok { // JSON numbers are float64
		return int(value)
	}
	if value, ok := data[key].(int); ok {
		return value
	}
	return defaultValue
}

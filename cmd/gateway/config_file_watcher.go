package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
)

// ConfigFileWatcher monitors privycs.json for changes and triggers reloads
type ConfigFileWatcher struct {
	configPath  string
	poolManager *ConnectionPoolManager
	watcher     *fsnotify.Watcher
	stopChan    chan bool
}

// NewConfigFileWatcher creates a new config file watcher
func NewConfigFileWatcher(configPath string, poolManager *ConnectionPoolManager) (*ConfigFileWatcher, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	return &ConfigFileWatcher{
		configPath:  configPath,
		poolManager: poolManager,
		watcher:     watcher,
		stopChan:    make(chan bool, 1),
	}, nil
}

// Start begins monitoring the config file
func (cfw *ConfigFileWatcher) Start() error {
	// Watch the config file directory (more reliable than watching the file directly)
	configDir := filepath.Dir(cfw.configPath)
	err := cfw.watcher.Add(configDir)
	if err != nil {
		return err
	}

	log.Printf("INFO: Config file watcher started for %s", cfw.configPath)

	go cfw.watchLoop()
	return nil
}

// Stop stops the config file watcher
func (cfw *ConfigFileWatcher) Stop() {
	close(cfw.stopChan)
	_ = cfw.watcher.Close()
	log.Printf("INFO: Config file watcher stopped")
}

// watchLoop handles file system events
func (cfw *ConfigFileWatcher) watchLoop() {
	configFileName := filepath.Base(cfw.configPath)

	for {
		select {
		case event, ok := <-cfw.watcher.Events:
			if !ok {
				return
			}

			// Only respond to writes to our specific config file
			if filepath.Base(event.Name) == configFileName && event.Op&fsnotify.Write == fsnotify.Write {
				log.Printf("INFO: Config file change detected: %s", event.Name)

				// Small delay to ensure file write is complete
				time.Sleep(500 * time.Millisecond)

				// Trigger config reload
				go cfw.handleConfigChange()
			}

		case err, ok := <-cfw.watcher.Errors:
			if !ok {
				return
			}
			log.Printf("ERROR: Config file watcher error: %v", err)

		case <-cfw.stopChan:
			return
		}
	}
}

// handleConfigChange processes config file changes
func (cfw *ConfigFileWatcher) handleConfigChange() {
	log.Printf("INFO: Processing config file change")

	// Load new configuration
	configManager := NewConfigManager(cfw.configPath)
	newConfig, err := configManager.LoadDatabaseConfig()
	if err != nil {
		log.Printf("ERROR: Failed to load new config: %v", err)
		cfw.logActivityEvent("CONFIG_LOAD_FAILED", "critical", err.Error())
		return
	}

	// Try to test current connection with new password
	if err := cfw.testCurrentConnection(); err != nil {
		log.Printf("WARNING: Current database connection failed: %v", err)
		log.Printf("INFO: Attempting automatic password rotation")

		cfw.logActivityEvent("DB_AUTH_FAILURE_DETECTED", "warning", fmt.Sprintf("Connection test failed: %v", err))

		// Trigger hot-swap with new password
		if err := cfw.poolManager.RotatePassword(newConfig.Password); err != nil {
			log.Printf("ERROR: Automatic password rotation failed: %v", err)
			cfw.logActivityEvent("DB_PASSWORD_ROTATION_FAILED", "critical", err.Error())
		} else {
			log.Printf("SUCCESS: Automatic password rotation completed")
			cfw.logActivityEvent("DB_PASSWORD_ROTATION_SUCCESS", "info", "Zero-downtime password rotation completed")
		}
	} else {
		log.Printf("DEBUG: Current database connection still healthy, no rotation needed")
		cfw.logActivityEvent("CONFIG_CHANGE_NO_ACTION", "info", "Configuration changed but database connection still healthy")
	}
}

// testCurrentConnection tests if current DB credentials are still valid
// This uses ForceConnectionTest from the pool manager for proper testing
func (cfw *ConfigFileWatcher) testCurrentConnection() error {
	// Use the pool manager's force connection test method
	// This creates a temporary NEW connection to verify credentials
	return cfw.poolManager.ForceConnectionTest()
}

// logActivityEvent logs database resilience events to system_alerts_history table
func (cfw *ConfigFileWatcher) logActivityEvent(eventType, severity, message string) {
	db := cfw.poolManager.GetDB()
	if db == nil {
		log.Printf("WARNING: Cannot log activity event - no database connection")
		return
	}

	hostname, _ := os.Hostname()

	query := `
		INSERT INTO system_alerts_history (
			alert_id, alert_type, severity, category, title, message,
			server_id, hostname, metadata, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, CURRENT_TIMESTAMP
		)`

	alertID := fmt.Sprintf("db_resilience_%d", time.Now().UnixNano())

	_, err := db.ExecContext(context.Background(), query,
		alertID,
		eventType,
		severity,
		"database",
		"Database Resilience Event",
		message,
		"gateway",
		hostname,
		fmt.Sprintf(`{"config_path": "%s", "auto_rotation": true}`, cfw.configPath),
	)

	if err != nil {
		log.Printf("WARNING: Failed to log activity event: %v", err)
	} else {
		log.Printf("DEBUG: Logged activity event: %s (%s)", eventType, severity)
	}
}

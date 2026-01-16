package wireguard

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// NewWireGuardMonitor creates a new WireGuard configuration monitor (WebSocket-only)
func NewWireGuardMonitor(agentID string, checkInterval time.Duration) (*WireGuardMonitor, error) {
	// WebSocket-only mode - no database connection
	monitor := &WireGuardMonitor{
		agentID:            agentID,
		configDir:          "/etc/wireguard",
		checkInterval:      checkInterval,
		stopChan:           make(chan struct{}),
		configTimestamps:   make(map[string]int64),
		encryption:         nil, // Will be initialized when encryption key is available
		lastSeenInterfaces: make(map[string]bool),
		lastSeenPeers:      make(map[string]*PeerConnectionState),
	}

	// log.Printf("WireGuard monitor initialized for agent %s with %v check interval", agentID, checkInterval)
	return monitor, nil
}

// Start begins monitoring WireGuard configurations
func (m *WireGuardMonitor) Start() {
	// log.Printf("Starting WireGuard monitoring for agent %s", m.agentID)

	// Wait for encryption key to be available before starting
	go m.waitForEncryptionKeyAndStart()
}

// waitForEncryptionKeyAndStart waits for encryption key availability and then starts monitoring
func (m *WireGuardMonitor) waitForEncryptionKeyAndStart() {
	// Poll for encryption key availability
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-m.stopChan:
			return
		case <-ticker.C:
			if m.isEncryptionKeyAvailable() {
				logger.Info("Encryption key available - starting WireGuard monitoring")
				m.startMonitoring()
				return
			}
		}
	}
}

// isEncryptionKeyAvailable checks if encryption key is available from WebSocket agent
func (m *WireGuardMonitor) isEncryptionKeyAvailable() bool {
	wsAgent := m.getWebSocketAgent()
	if wsAgent == nil {
		return false
	}
	return wsAgent.HasEncryptionKey()
}

// initializeEncryption initializes encryption service with dynamic key
func (m *WireGuardMonitor) initializeEncryption() error {
	wsAgent := m.getWebSocketAgent()
	if wsAgent == nil {
		return fmt.Errorf("WebSocket agent not available")
	}

	encryptionKey := wsAgent.GetEncryptionKey()
	if encryptionKey == "" {
		return fmt.Errorf("encryption key not available")
	}

	encryption, err := NewEncryptionService(encryptionKey)
	if err != nil {
		return fmt.Errorf("failed to initialize encryption: %w", err)
	}

	m.mu.Lock()
	m.encryption = encryption
	m.mu.Unlock()

	logger.Info("Encryption service initialized successfully")
	return nil
}

// startMonitoring starts the actual monitoring process
func (m *WireGuardMonitor) startMonitoring() {
	// Initialize encryption service first
	if err := m.initializeEncryption(); err != nil {
		logger.Error("Failed to initialize encryption: %v", err)
		return
	}

	// Initial sync (this also initializes lastSeenInterfaces)
	if err := m.syncConfigurations(); err != nil {
		// logger.Error("during initial sync: %v", err)
	}

	ticker := time.NewTicker(m.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := m.checkAndSync(); err != nil {
				logger.Error("agent: Error checking WireGuard configs: %v", err)
			}
			if err := m.collectMetrics(); err != nil {
				logger.Error("agent: Error collecting WireGuard metrics: %v", err)
			}
			if err := m.collectPeerTrafficMetrics(); err != nil {
				logger.Error("agent: Error collecting peer traffic metrics: %v", err)
			}
		case <-m.stopChan:
			logger.Info("agent: Stopping WireGuard monitoring for agent %s", m.agentID)
			return
		}
	}
}

// Stop stops the monitoring
func (m *WireGuardMonitor) Stop() {
	if m.stopChan != nil {
		close(m.stopChan)
	}
	// No database to close in WebSocket-only mode
}

// SetWebSocketAgent sets the WebSocket agent for gateway communication
func (m *WireGuardMonitor) SetWebSocketAgent(wsAgent WebSocketAgentInterface) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.wsAgent = wsAgent
}

// getWebSocketAgent returns the WebSocket agent instance
func (m *WireGuardMonitor) getWebSocketAgent() WebSocketAgentInterface {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.wsAgent
}

// checkAndSync checks for configuration changes and syncs if needed
func (m *WireGuardMonitor) checkAndSync() error {
	// List all .conf files in /etc/wireguard
	configFiles, err := m.listConfigFiles()
	if err != nil {
		return fmt.Errorf("failed to list config files: %w", err)
	}

	// Check for changes (protected by mutex)
	hasChanges := false
	currentConfigs := make(map[string]int64)

	m.mu.Lock()
	for _, file := range configFiles {
		info, err := os.Stat(file)
		if err != nil {
			// logger.Error("stating file %s: %v", file, err)
			continue
		}

		mtime := info.ModTime().Unix()
		currentConfigs[file] = mtime

		if oldMtime, exists := m.configTimestamps[file]; !exists || oldMtime != mtime {
			hasChanges = true
			// log.Printf("Detected change in %s (old: %d, new: %d)", file, oldMtime, mtime)
		}
	}

	// Check for deleted configs
	for file := range m.configTimestamps {
		if _, exists := currentConfigs[file]; !exists {
			hasChanges = true
			// log.Printf("Detected deletion of %s", file)
		}
	}

	if hasChanges {
		m.configTimestamps = currentConfigs
	}
	m.mu.Unlock() // Release lock BEFORE calling syncConfigurations

	// Sync outside of lock to avoid deadlock with getWebSocketAgent
	if hasChanges {
		return m.syncConfigurations()
	}

	return nil
}

// listConfigFiles lists all WireGuard config files
func (m *WireGuardMonitor) listConfigFiles() ([]string, error) {
	// Validate sudo command
	if err := security.ValidateCommand("sudo"); err != nil {
		return nil, fmt.Errorf("command validation failed: %w", err)
	}

	// Build arguments
	args := []string{"find", m.configDir, "-name", "*.conf", "-type", "f"}
	if err := security.ValidateArguments(args); err != nil {
		return nil, fmt.Errorf("argument validation failed: %w", err)
	}

	// Use sudo to list files in /etc/wireguard
	cmd := exec.Command("sudo", args...) // #nosec G204 -- arguments validated by security.ValidateArguments
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list config files: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	var files []string
	for _, line := range lines {
		if line != "" {
			files = append(files, line)
		}
	}

	return files, nil
}

// syncConfigurations syncs all WireGuard configurations via WebSocket (no direct database access)
func (m *WireGuardMonitor) syncConfigurations() error {
	// log.Printf("Syncing WireGuard configurations for agent %s", m.agentID)

	configFiles, err := m.listConfigFiles()
	if err != nil {
		return fmt.Errorf("failed to list config files: %w", err)
	}

	// WebSocket-only mode: No direct database operations
	// All data is sent to Gateway via WebSocket

	// Track all interfaces that have config files for state change detection
	configuredInterfaces := make(map[string]bool)

	for _, configFile := range configFiles {
		interfaceName := strings.TrimSuffix(filepath.Base(configFile), ".conf")
		configuredInterfaces[interfaceName] = true

		// Parse configuration file
		iface, err := m.parseConfigFile(configFile)
		if err != nil {
			// logger.Error("parsing %s: %v", configFile, err)
			continue
		}

		iface.Name = interfaceName
		iface.ConfigFilePath = configFile

		// Get file modification time
		info, err := os.Stat(configFile)
		if err == nil {
			iface.ConfigFileMTime = info.ModTime().Unix()
		}

		// Check if interface is active
		if m.isInterfaceActive(interfaceName) {
			iface.Status = "active"

			// CRITICAL: Merge runtime stats (handshake, traffic, connected status) from wg show
			// Without this, IsConnected is always false (default value from config parsing)
			m.mergeRuntimeStats(iface)
		} else {
			iface.Status = "inactive"
		}

		// Determine interface type
		iface.Type = m.determineInterfaceType(iface)

		// Encrypt sensitive keys before sending to gateway
		if err := m.encryptInterfaceKeys(iface); err != nil {
			// logger.Error("encrypting keys for interface %s: %v", interfaceName, err)
			continue
		}

		// Send encrypted data to gateway (not direct database save)
		if err := m.sendInterfaceToGateway(iface); err != nil {
			// logger.Error("saving interface %s: %v", interfaceName, err)
		}
	}

	// Initialize lastSeenInterfaces with currently active interfaces ONLY
	// We track which interfaces are UP to detect when they go DOWN
	// Inactive interfaces are not in the map, so if they become active, we detect the UP event
	activeInterfaces, _ := m.getActiveInterfaces()
	// NOTE: Don't lock here - caller (checkAndSync) may already hold the lock
	// The caller is responsible for synchronization
	for _, interfaceName := range activeInterfaces {
		m.lastSeenInterfaces[interfaceName] = true
	}

	// Skip cleanup in WebSocket-only mode (no database operations)
	// Cleanup is handled by gateway when receiving interface sync data

	return nil
}

// saveInterface saves an interface and its peers to the database
// saveInterface - REMOVED: Agent operates in WebSocket-only mode
// Interface data is sent to gateway via WebSocket (sendInterfaceToGateway)
func (m *WireGuardMonitor) saveInterface(iface *Interface) error {
	// WebSocket-only mode: no database operations
	// Data is sent to gateway via sendInterfaceToGateway()
	return nil
}

// cleanupDeletedInterfaces removes interfaces that no longer have config files
// cleanupDeletedInterfaces - REMOVED: Agent operates in WebSocket-only mode
// Gateway handles interface cleanup based on WebSocket sync data
func (m *WireGuardMonitor) cleanupDeletedInterfaces(currentConfigFiles []string) error {
	// WebSocket-only mode: no database operations
	// Interface cleanup is handled by gateway when receiving sync data
	return nil
}

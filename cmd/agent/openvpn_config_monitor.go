package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// OPENVPN CONFIG MONITOR - CONFIG FILE CHANGE DETECTION
// ============================================================================
//
// This file implements config file change detection for OpenVPN interfaces,
// analogous to the WireGuard config monitor. It monitors /etc/openvpn/server/
// for .conf file changes and syncs configurations to the Gateway.
//
// Key Features:
// - Tracks modification times of config files
// - Detects new, modified, and deleted configs
// - Parses OpenVPN server configs
// - Syncs interface configurations to Gateway via WebSocket
//
// Architecture Compliance:
// - Runs as background goroutine in Agent
// - WebSocket-only mode (no direct database access)
// - Sends sync messages to Gateway

// OpenVPNConfigMonitor monitors OpenVPN configuration file changes
type OpenVPNConfigMonitor struct {
	agent            *WebSocketAgent
	configDir        string
	checkInterval    time.Duration
	intervalMutex    sync.RWMutex
	configTimestamps map[string]int64 // file path -> mtime
	// lastStatus is the service state we last reported per interface. Liveness
	// changes WITHOUT the config file changing (a crash, a reboot with no
	// autostart, a manual stop), so an mtime-only trigger would never report it
	// and the gateway would keep serving a stale "active" forever. Tracking it
	// here lets checkAndSync fire on a status flip too, without re-syncing the
	// whole config set on every tick.
	lastStatus map[string]string // interface name -> "active"/"inactive"
	// lastConn is the gateway connection the last report went out on. A report
	// queued on a connection that broke may never have arrived, so every new
	// connection gets a complete one.
	lastConn        *websocket.Conn
	timestampsMutex sync.RWMutex
	stopCh          chan struct{}
	restartCh       chan struct{}
	running         bool
	runningMutex    sync.Mutex
}

// OpenVPNInterfaceConfig represents a parsed OpenVPN server interface configuration
type OpenVPNInterfaceConfig struct {
	Name            string   `json:"name"`
	ConfigFilePath  string   `json:"config_file_path"`
	ConfigFileMTime int64    `json:"config_file_mtime"`
	Status          string   `json:"status"` // active/inactive
	Port            int      `json:"port"`
	Protocol        string   `json:"protocol"` // udp/tcp
	Device          string   `json:"device"`   // tun/tap
	DeviceName      string   `json:"device_name"`
	ServerNetwork   string   `json:"server_network"`
	ServerNetmask   string   `json:"server_netmask"`
	ManagementPort  int      `json:"management_port"`
	MaxClients      int      `json:"max_clients"`
	Cipher          string   `json:"cipher"`
	Auth            string   `json:"auth"`
	TLSAuth         bool     `json:"tls_auth"`
	CompLZO         bool     `json:"comp_lzo"`
	PersistKey      bool     `json:"persist_key"`
	PersistTun      bool     `json:"persist_tun"`
	Keepalive       string   `json:"keepalive"`
	DNSServers      []string `json:"dns_servers"`
	Routes          []string `json:"routes"`
	ClientToClient  bool     `json:"client_to_client"`
	DuplicateCN     bool     `json:"duplicate_cn"`
}

// NewOpenVPNConfigMonitor creates a new OpenVPN config monitor
func NewOpenVPNConfigMonitor(agent *WebSocketAgent) *OpenVPNConfigMonitor {
	return &OpenVPNConfigMonitor{
		agent:            agent,
		configDir:        "/etc/openvpn/server",
		checkInterval:    2 * time.Second, // Default, will be updated from Gateway config
		configTimestamps: make(map[string]int64),
		lastStatus:       make(map[string]string),
		stopCh:           make(chan struct{}),
		restartCh:        make(chan struct{}, 1),
	}
}

// UpdateInterval updates the check interval and restarts the ticker
func (m *OpenVPNConfigMonitor) UpdateInterval(newInterval time.Duration) {
	m.intervalMutex.Lock()
	oldInterval := m.checkInterval
	m.checkInterval = newInterval
	m.intervalMutex.Unlock()

	if oldInterval != newInterval {
		logger.Info("OpenVPN config monitor interval changed: %v -> %v", oldInterval, newInterval)
		select {
		case m.restartCh <- struct{}{}:
		default:
		}
	}
}

// getInterval returns the current interval (thread-safe)
func (m *OpenVPNConfigMonitor) getInterval() time.Duration {
	m.intervalMutex.RLock()
	defer m.intervalMutex.RUnlock()
	return m.checkInterval
}

// Start begins monitoring OpenVPN configurations
func (m *OpenVPNConfigMonitor) Start() {
	m.runningMutex.Lock()
	if m.running {
		m.runningMutex.Unlock()
		logger.Warning("OpenVPN config monitor already running")
		return
	}
	m.running = true
	m.runningMutex.Unlock()

	logger.Info("Starting OpenVPN config monitor (interval: %v)", m.getInterval())

	go m.monitorLoop()
}

// Stop stops the config monitor
func (m *OpenVPNConfigMonitor) Stop() {
	m.runningMutex.Lock()
	if !m.running {
		m.runningMutex.Unlock()
		return
	}
	m.running = false
	m.runningMutex.Unlock()

	close(m.stopCh)
	logger.Info("Stopped OpenVPN config monitor")
}

// monitorLoop is the main monitoring loop
func (m *OpenVPNConfigMonitor) monitorLoop() {
	// Initial sync
	if err := m.checkAndSync(); err != nil {
		logger.Error("OpenVPN config initial sync failed: %v", err)
	}

	interval := m.getInterval()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := m.checkAndSync(); err != nil {
				logger.Debug("OpenVPN config check error: %v", err)
			}
		case <-m.restartCh:
			ticker.Stop()
			newInterval := m.getInterval()
			ticker = time.NewTicker(newInterval)
			logger.Info("OpenVPN config monitor ticker restarted with interval: %v", newInterval)
		case <-m.stopCh:
			logger.Info("OpenVPN config monitor stopped")
			return
		}
	}
}

// checkAndSync checks for config file changes and syncs if needed
//
// What was seen is remembered only once the report is on its way. Remembering
// it before meant that a change during a lost connection was never reported:
// the next check found nothing new.
func (m *OpenVPNConfigMonitor) checkAndSync() error {
	var conn *websocket.Conn
	if m.agent != nil {
		if conn = m.agent.loggedInConn(); conn == nil {
			return nil // reported after the login
		}
	}

	// List all .conf files in /etc/openvpn/server/
	configFiles, err := m.listConfigFiles()
	if err != nil {
		return fmt.Errorf("failed to list config files: %w", err)
	}

	// Check for changes
	currentConfigs := make(map[string]int64)

	m.timestampsMutex.Lock()
	hasChanges := conn != m.lastConn
	for _, file := range configFiles {
		info, err := os.Stat(file)
		if err != nil {
			continue
		}

		mtime := info.ModTime().Unix()
		currentConfigs[file] = mtime

		if oldMtime, exists := m.configTimestamps[file]; !exists || oldMtime != mtime {
			hasChanges = true
			if !exists {
				logger.Info("OpenVPN config detected: new file %s", filepath.Base(file))
			} else {
				logger.Info("OpenVPN config detected: modified %s", filepath.Base(file))
			}
		}
	}

	// Check for deleted configs
	for file := range m.configTimestamps {
		if _, exists := currentConfigs[file]; !exists {
			hasChanges = true
			logger.Info("OpenVPN config detected: deleted %s", filepath.Base(file))
		}
	}

	// A service can die without its config file being touched -- a crash, a reboot
	// with autostart never enabled, an operator stopping it. mtime does not move, so
	// an mtime-only trigger reports nothing and the gateway keeps a stale "active"
	// indefinitely. That is exactly how ovnShield2/3/US came to display as running
	// while no OpenVPN process existed on any of the three hosts. Sync on a status
	// flip as well; the interface set is unchanged, so this stays cheap.
	currentStatus := make(map[string]string, len(configFiles))
	for _, file := range configFiles {
		name := strings.TrimSuffix(filepath.Base(file), ".conf")
		st := m.getServiceStatus(name)
		currentStatus[name] = st
		if prev, seen := m.lastStatus[name]; !seen || prev != st {
			hasChanges = true
			if seen {
				logger.Info("OpenVPN service state changed: %s %s -> %s", name, prev, st)
			}
		}
	}

	m.timestampsMutex.Unlock()

	if !hasChanges {
		return nil
	}
	if err := m.syncConfigurations(configFiles, currentStatus); err != nil {
		return err // nothing remembered: the next check tries again
	}

	m.timestampsMutex.Lock()
	m.configTimestamps = currentConfigs
	m.lastStatus = currentStatus
	m.lastConn = conn
	m.timestampsMutex.Unlock()
	return nil
}

// listConfigFiles lists all OpenVPN config files
func (m *OpenVPNConfigMonitor) listConfigFiles() ([]string, error) {
	pattern := filepath.Join(m.configDir, "*.conf")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("glob failed: %w", err)
	}
	return matches, nil
}

// syncConfigurations syncs all OpenVPN configurations to Gateway. statuses holds
// the service state per interface as seen by the caller, so that what is sent is
// also what is remembered.
func (m *OpenVPNConfigMonitor) syncConfigurations(configFiles []string, statuses map[string]string) error {
	logger.Info("Syncing OpenVPN configurations to Gateway (%d files)", len(configFiles))

	interfaces := make([]*OpenVPNInterfaceConfig, 0, len(configFiles))

	for _, configFile := range configFiles {
		iface, err := m.parseConfigFile(configFile)
		if err != nil {
			logger.Warning("Failed to parse OpenVPN config %s: %v", filepath.Base(configFile), err)
			continue
		}

		iface.Status = statuses[iface.Name]

		interfaces = append(interfaces, iface)
	}

	// Send to Gateway via WebSocket
	if err := m.sendConfigSyncToGateway(interfaces); err != nil {
		return fmt.Errorf("failed to send config sync: %w", err)
	}

	logger.Info("OpenVPN config sync completed: %d interfaces synced", len(interfaces))
	return nil
}

// parseConfigFile parses an OpenVPN server config file
func (m *OpenVPNConfigMonitor) parseConfigFile(configPath string) (*OpenVPNInterfaceConfig, error) {
	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	file, err := os.Open(configPath)
	if err != nil {
		// Try with sudo cat for root-owned files
		return m.parseConfigFileWithSudo(configPath)
	}
	defer file.Close()

	return m.parseConfigFromReader(configPath, file)
}

// parseConfigFileWithSudo parses config using sudo cat
func (m *OpenVPNConfigMonitor) parseConfigFileWithSudo(configPath string) (*OpenVPNInterfaceConfig, error) {
	cmd := execCommand("cat", configPath)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	return m.parseConfigFromString(configPath, string(output))
}

// parseConfigFromReader parses config from a reader
func (m *OpenVPNConfigMonitor) parseConfigFromReader(configPath string, file *os.File) (*OpenVPNInterfaceConfig, error) {
	interfaceName := strings.TrimSuffix(filepath.Base(configPath), ".conf")

	iface := &OpenVPNInterfaceConfig{
		Name:           interfaceName,
		ConfigFilePath: configPath,
		Protocol:       "udp", // Default
		Device:         "tun", // Default
		DNSServers:     []string{},
		Routes:         []string{},
	}

	// Get mtime
	info, err := os.Stat(configPath)
	if err == nil {
		iface.ConfigFileMTime = info.ModTime().Unix()
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		m.parseConfigLine(iface, scanner.Text())
	}

	return iface, scanner.Err()
}

// parseConfigFromString parses config from string content
func (m *OpenVPNConfigMonitor) parseConfigFromString(configPath string, content string) (*OpenVPNInterfaceConfig, error) {
	interfaceName := strings.TrimSuffix(filepath.Base(configPath), ".conf")

	iface := &OpenVPNInterfaceConfig{
		Name:           interfaceName,
		ConfigFilePath: configPath,
		Protocol:       "udp",
		Device:         "tun",
		DNSServers:     []string{},
		Routes:         []string{},
	}

	// Get mtime
	info, err := os.Stat(configPath)
	if err == nil {
		iface.ConfigFileMTime = info.ModTime().Unix()
	}

	lines := strings.Split(content, "\n")
	for _, line := range lines {
		m.parseConfigLine(iface, line)
	}

	return iface, nil
}

// parseConfigLine parses a single config line
func (m *OpenVPNConfigMonitor) parseConfigLine(iface *OpenVPNInterfaceConfig, line string) {
	line = strings.TrimSpace(line)

	// Skip comments and empty lines
	if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
		return
	}

	parts := strings.Fields(line)
	if len(parts) == 0 {
		return
	}

	directive := strings.ToLower(parts[0])

	switch directive {
	case "port":
		if len(parts) >= 2 {
			if port, err := strconv.Atoi(parts[1]); err == nil {
				iface.Port = port
			}
		}
	case "proto":
		if len(parts) >= 2 {
			iface.Protocol = strings.ToLower(parts[1])
		}
	case "dev":
		if len(parts) >= 2 {
			dev := parts[1]
			if strings.HasPrefix(dev, "tun") {
				iface.Device = "tun"
				iface.DeviceName = dev
			} else if strings.HasPrefix(dev, "tap") {
				iface.Device = "tap"
				iface.DeviceName = dev
			}
		}
	case "server":
		if len(parts) >= 3 {
			iface.ServerNetwork = parts[1]
			iface.ServerNetmask = parts[2]
		}
	case "management":
		if len(parts) >= 3 {
			if port, err := strconv.Atoi(parts[2]); err == nil {
				iface.ManagementPort = port
			}
		}
	case "max-clients":
		if len(parts) >= 2 {
			if max, err := strconv.Atoi(parts[1]); err == nil {
				iface.MaxClients = max
			}
		}
	case "cipher":
		if len(parts) >= 2 {
			iface.Cipher = parts[1]
		}
	case "auth":
		if len(parts) >= 2 {
			iface.Auth = parts[1]
		}
	case "tls-auth", "tls-crypt":
		iface.TLSAuth = true
	case "comp-lzo":
		iface.CompLZO = true
	case "persist-key":
		iface.PersistKey = true
	case "persist-tun":
		iface.PersistTun = true
	case "keepalive":
		if len(parts) >= 3 {
			iface.Keepalive = fmt.Sprintf("%s %s", parts[1], parts[2])
		}
	case "push":
		if len(parts) >= 2 {
			pushContent := strings.Join(parts[1:], " ")
			pushContent = strings.Trim(pushContent, "\"")

			if strings.HasPrefix(pushContent, "dhcp-option DNS ") {
				dns := strings.TrimPrefix(pushContent, "dhcp-option DNS ")
				iface.DNSServers = append(iface.DNSServers, dns)
			} else if strings.HasPrefix(pushContent, "route ") {
				route := strings.TrimPrefix(pushContent, "route ")
				iface.Routes = append(iface.Routes, route)
			}
		}
	case "client-to-client":
		iface.ClientToClient = true
	case "duplicate-cn":
		iface.DuplicateCN = true
	}
}

// getServiceStatus checks if OpenVPN service is active
func (m *OpenVPNConfigMonitor) getServiceStatus(interfaceName string) string {
	serviceName := "openvpn-server@" + interfaceName
	cmd := execCommand("systemctl", "is-active", serviceName)
	output, _ := cmd.Output()

	status := strings.TrimSpace(string(output))
	if status == "active" {
		return "active"
	}
	return "inactive"
}

// sendConfigSyncToGateway sends interface configurations to Gateway
func (m *OpenVPNConfigMonitor) sendConfigSyncToGateway(interfaces []*OpenVPNInterfaceConfig) error {
	if m.agent == nil {
		return fmt.Errorf("agent not available")
	}

	// Convert to map for JSON serialization
	interfaceData := make([]map[string]interface{}, 0, len(interfaces))
	for _, iface := range interfaces {
		data := map[string]interface{}{
			"name":              iface.Name,
			"config_file_path":  iface.ConfigFilePath,
			"config_file_mtime": iface.ConfigFileMTime,
			"status":            iface.Status,
			"port":              iface.Port,
			"protocol":          iface.Protocol,
			"device":            iface.Device,
			"device_name":       iface.DeviceName,
			"server_network":    iface.ServerNetwork,
			"server_netmask":    iface.ServerNetmask,
			"management_port":   iface.ManagementPort,
			"max_clients":       iface.MaxClients,
			"cipher":            iface.Cipher,
			"auth":              iface.Auth,
			"tls_auth":          iface.TLSAuth,
			"comp_lzo":          iface.CompLZO,
			"persist_key":       iface.PersistKey,
			"persist_tun":       iface.PersistTun,
			"keepalive":         iface.Keepalive,
			"dns_servers":       iface.DNSServers,
			"routes":            iface.Routes,
			"client_to_client":  iface.ClientToClient,
			"duplicate_cn":      iface.DuplicateCN,
		}
		interfaceData = append(interfaceData, data)
	}

	message := GatewayMessage{
		Type:    "openvpn_config_sync",
		AgentID: m.agent.config.AgentID,
		Data: map[string]interface{}{
			"interfaces": interfaceData,
			"count":      len(interfaces),
			"timestamp":  time.Now().Unix(),
		},
	}

	return m.agent.SendMessage(message)
}

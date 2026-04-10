package openvpn

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ============================================================================
// OpenVPN Manager - Instance Lifecycle Management
// ============================================================================

// NewOpenVPNManager creates a new OpenVPN manager instance
func NewOpenVPNManager(agentID string, configDir string, pkiDir string) *OpenVPNManager {
	if configDir == "" {
		configDir = "/etc/openvpn"
	}
	if pkiDir == "" {
		pkiDir = "/etc/openvpn/pki"
	}

	return &OpenVPNManager{
		agentID:          agentID,
		configDir:        configDir,
		pkiDir:           pkiDir,
		checkInterval:    10 * time.Second,
		stopChan:         make(chan struct{}),
		instances:        make(map[string]*Instance),
		instanceStatuses: make(map[string]*InstanceStatus),
		lastSeenClients:  make(map[string]*ClientConnectionState),
	}
}

// SetWebSocketAgent sets the WebSocket agent interface for metrics/events
func (m *OpenVPNManager) SetWebSocketAgent(ws WebSocketAgentInterface) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.wsAgent = ws
}

// Start begins the OpenVPN manager monitoring loop
func (m *OpenVPNManager) Start() error {
	// Ensure directories exist
	if err := m.ensureDirectories(); err != nil {
		return fmt.Errorf("failed to ensure directories: %w", err)
	}

	// Load existing instances from config files
	if err := m.loadExistingInstances(); err != nil {
		return fmt.Errorf("failed to load existing instances: %w", err)
	}

	// Start monitoring goroutine
	go m.monitorLoop()

	return nil
}

// Stop gracefully stops the manager
func (m *OpenVPNManager) Stop() {
	close(m.stopChan)
}

// ============================================================================
// Instance Management
// ============================================================================

// GetInstance returns an instance by name
func (m *OpenVPNManager) GetInstance(name string) (*Instance, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	instance, ok := m.instances[name]
	return instance, ok
}

// GetAllInstances returns all managed instances
func (m *OpenVPNManager) GetAllInstances() []*Instance {
	m.mu.RLock()
	defer m.mu.RUnlock()

	instances := make([]*Instance, 0, len(m.instances))
	for _, inst := range m.instances {
		instances = append(instances, inst)
	}
	return instances
}

// GetInstanceStatus returns the runtime status of an instance
func (m *OpenVPNManager) GetInstanceStatus(name string) (*InstanceStatus, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	status, ok := m.instanceStatuses[name]
	return status, ok
}

// CreateInstance creates a new OpenVPN instance
func (m *OpenVPNManager) CreateInstance(cmd *CreateInstanceCommand) *CommandResult {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Validate name
	if cmd.Name == "" {
		return &CommandResult{Success: false, Error: "instance name required"}
	}

	// Check if already exists
	if _, exists := m.instances[cmd.Name]; exists {
		return &CommandResult{Success: false, Error: fmt.Sprintf("instance %s already exists", cmd.Name)}
	}

	// Write PKI files
	if err := m.writePKIFiles(cmd); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to write PKI files: %v", err)}
	}

	// Generate config file
	configPath, err := m.generateConfigFile(cmd)
	if err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to generate config: %v", err)}
	}

	// Store instance
	instance := &cmd.Config
	instance.Name = cmd.Name
	instance.ConfigFilePath = configPath
	instance.Status = "inactive"
	m.instances[cmd.Name] = instance

	return &CommandResult{
		Success: true,
		Data: map[string]interface{}{
			"name":        cmd.Name,
			"config_path": configPath,
		},
	}
}

// UpdateInstance updates an existing OpenVPN instance configuration
func (m *OpenVPNManager) UpdateInstance(cmd *UpdateInstanceCommand) *CommandResult {
	m.mu.Lock()
	defer m.mu.Unlock()

	instance, exists := m.instances[cmd.Name]
	if !exists {
		return &CommandResult{Success: false, Error: fmt.Sprintf("instance %s not found", cmd.Name)}
	}

	// Apply partial updates from config map
	if err := m.applyConfigUpdates(instance, cmd.Config); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to apply updates: %v", err)}
	}

	// Regenerate config file
	// Note: This would require restarting the instance for changes to take effect
	return &CommandResult{
		Success: true,
		Data: map[string]interface{}{
			"name":           cmd.Name,
			"restart_needed": true,
		},
	}
}

// DeleteInstance removes an OpenVPN instance
func (m *OpenVPNManager) DeleteInstance(name string) *CommandResult {
	m.mu.Lock()
	defer m.mu.Unlock()

	instance, exists := m.instances[name]
	if !exists {
		return &CommandResult{Success: false, Error: fmt.Sprintf("instance %s not found", name)}
	}

	// Stop if running
	if instance.Status == "active" {
		// Will be handled by caller via StopInstance
		return &CommandResult{Success: false, Error: "instance is running, stop it first"}
	}

	// Remove config file
	if instance.ConfigFilePath != "" {
		os.Remove(instance.ConfigFilePath)
	}

	// Remove from tracking
	delete(m.instances, name)
	delete(m.instanceStatuses, name)

	return &CommandResult{Success: true}
}

// ============================================================================
// Client Management
// ============================================================================

// UpdateClientCCD updates the Client Config Directory file for a client
func (m *OpenVPNManager) UpdateClientCCD(cmd *UpdateClientCCDCommand) *CommandResult {
	m.mu.Lock()
	defer m.mu.Unlock()

	instance, exists := m.instances[cmd.InterfaceName]
	if !exists {
		return &CommandResult{Success: false, Error: fmt.Sprintf("instance %s not found", cmd.InterfaceName)}
	}

	if instance.CCDDir == "" {
		return &CommandResult{Success: false, Error: "CCD directory not configured for this instance"}
	}

	// Generate CCD file content
	content := m.generateCCDContent(&cmd.Config)

	// Write CCD file
	ccdPath := filepath.Join(instance.CCDDir, cmd.Config.CommonName)
	if err := os.WriteFile(ccdPath, []byte(content), 0600); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to write CCD file: %v", err)}
	}

	return &CommandResult{
		Success: true,
		Data: map[string]interface{}{
			"ccd_path": ccdPath,
		},
	}
}

// ============================================================================
// Metrics Collection
// ============================================================================

// CollectTrafficMetrics collects traffic metrics from all instances
func (m *OpenVPNManager) CollectTrafficMetrics() []TrafficMetrics {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var metrics []TrafficMetrics
	now := time.Now()

	for name, status := range m.instanceStatuses {
		if status.Clients == nil {
			continue
		}

		for _, client := range status.Clients {
			metric := TrafficMetrics{
				Timestamp:      now,
				AgentID:        m.agentID,
				InterfaceName:  name,
				CommonName:     client.CommonName,
				BytesReceived:  client.BytesReceived,
				BytesSent:      client.BytesSent,
				RealAddress:    client.RealAddress,
				VirtualAddress: client.VirtualAddress,
				IsConnected:    true,
				ConnectedSince: &client.ConnectedSince,
			}
			metrics = append(metrics, metric)
		}
	}

	return metrics
}

// CollectInterfaceMetrics collects interface-level metrics
func (m *OpenVPNManager) CollectInterfaceMetrics() []InterfaceMetrics {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var metrics []InterfaceMetrics
	now := time.Now()

	for name, status := range m.instanceStatuses {
		metric := InterfaceMetrics{
			Timestamp:        now,
			AgentID:          m.agentID,
			InterfaceName:    name,
			Status:           status.Status,
			ConnectedClients: status.ConnectedClients,
			TotalClients:     len(status.Clients),
			TotalBytesIn:     status.TotalBytesIn,
			TotalBytesOut:    status.TotalBytesOut,
			UptimeSeconds:    status.UptimeSeconds,
		}
		metrics = append(metrics, metric)
	}

	return metrics
}

// ============================================================================
// Internal Methods
// ============================================================================

func (m *OpenVPNManager) ensureDirectories() error {
	dirs := []string{
		m.configDir,
		filepath.Join(m.configDir, "server"),
		filepath.Join(m.configDir, "client"),
		m.pkiDir,
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0750); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	return nil
}

func (m *OpenVPNManager) loadExistingInstances() error {
	// Scan for existing .conf files
	serverDir := filepath.Join(m.configDir, "server")
	entries, err := os.ReadDir(serverDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".conf" {
			name := entry.Name()[:len(entry.Name())-5] // Remove .conf
			configPath := filepath.Join(serverDir, entry.Name())

			// Parse config file (basic implementation)
			instance := &Instance{
				Name:           name,
				ConfigFilePath: configPath,
				Status:         "unknown",
			}
			m.instances[name] = instance
		}
	}

	return nil
}

func (m *OpenVPNManager) monitorLoop() {
	ticker := time.NewTicker(m.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.updateAllInstanceStatuses()
			m.checkClientChanges()
			m.sendMetricsToGateway()
		case <-m.stopChan:
			return
		}
	}
}

func (m *OpenVPNManager) updateAllInstanceStatuses() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for name, instance := range m.instances {
		status := m.getInstanceStatusInternal(instance)
		m.instanceStatuses[name] = status
	}
}

func (m *OpenVPNManager) getInstanceStatusInternal(instance *Instance) *InstanceStatus {
	status := &InstanceStatus{
		Name:             instance.Name,
		Status:           "unknown",
		LastStatusUpdate: time.Now(),
		Clients:          make(map[string]*ClientStatus),
	}

	// Check if process is running
	if instance.ProcessID > 0 {
		if m.isProcessRunning(instance.ProcessID) {
			status.Status = "active"
		} else {
			status.Status = "inactive"
			instance.ProcessID = 0
		}
	}

	// If management interface is configured, get detailed status
	if instance.ManagementPort > 0 {
		// TODO: Connect to management interface and get status
		// This will be implemented in management.go
	}

	// Parse status file if available
	if instance.StatusFile != "" {
		m.parseStatusFile(instance.StatusFile, status)
	}

	return status
}

func (m *OpenVPNManager) isProcessRunning(pid int) bool {
	if pid <= 0 {
		return false
	}
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	// On Unix, FindProcess always succeeds, so we need to send signal 0
	err = process.Signal(nil)
	return err == nil
}

func (m *OpenVPNManager) parseStatusFile(path string, status *InstanceStatus) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}

	// Parse OpenVPN status file format
	// Format depends on status-version (1, 2, or 3)
	// Basic implementation - full parser in status_parser.go
	_ = data // TODO: Implement status file parsing
}

func (m *OpenVPNManager) checkClientChanges() {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Compare current clients with last seen to detect connects/disconnects
	// TODO: Implement client change detection and event generation
}

func (m *OpenVPNManager) sendMetricsToGateway() {
	if m.wsAgent == nil {
		return
	}

	// Collect and send traffic metrics
	trafficMetrics := m.CollectTrafficMetrics()
	if len(trafficMetrics) > 0 {
		_ = m.wsAgent.SendMetrics("openvpn_traffic", trafficMetrics)
	}

	// Collect and send interface metrics
	interfaceMetrics := m.CollectInterfaceMetrics()
	if len(interfaceMetrics) > 0 {
		_ = m.wsAgent.SendMetrics("openvpn_interface", interfaceMetrics)
	}
}

func (m *OpenVPNManager) writePKIFiles(cmd *CreateInstanceCommand) error {
	instancePKIDir := filepath.Join(m.pkiDir, cmd.Name)
	if err := os.MkdirAll(instancePKIDir, 0700); err != nil {
		return err
	}

	// Write CA certificate
	if cmd.CACert != "" {
		caPath := filepath.Join(instancePKIDir, "ca.crt")
		if err := os.WriteFile(caPath, []byte(cmd.CACert), 0600); err != nil {
			return fmt.Errorf("failed to write CA cert: %w", err)
		}
		cmd.Config.CACertPath = caPath
	}

	// Write server certificate
	if cmd.ServerCert != "" {
		certPath := filepath.Join(instancePKIDir, "server.crt")
		if err := os.WriteFile(certPath, []byte(cmd.ServerCert), 0600); err != nil {
			return fmt.Errorf("failed to write server cert: %w", err)
		}
		cmd.Config.ServerCertPath = certPath
	}

	// Write server key (secure permissions)
	if cmd.ServerKey != "" {
		keyPath := filepath.Join(instancePKIDir, "server.key")
		if err := os.WriteFile(keyPath, []byte(cmd.ServerKey), 0600); err != nil {
			return fmt.Errorf("failed to write server key: %w", err)
		}
		cmd.Config.ServerKeyPath = keyPath
	}

	// Write DH parameters
	if cmd.DHParams != "" {
		dhPath := filepath.Join(instancePKIDir, "dh.pem")
		if err := os.WriteFile(dhPath, []byte(cmd.DHParams), 0600); err != nil {
			return fmt.Errorf("failed to write DH params: %w", err)
		}
		cmd.Config.DHParamsPath = dhPath
	}

	// Write TLS auth key
	if cmd.TLSAuthKey != "" {
		taPath := filepath.Join(instancePKIDir, "ta.key")
		if err := os.WriteFile(taPath, []byte(cmd.TLSAuthKey), 0600); err != nil {
			return fmt.Errorf("failed to write TLS auth key: %w", err)
		}
		cmd.Config.TLSAuthKeyPath = taPath
	}

	// Write TLS crypt key
	if cmd.TLSCryptKey != "" {
		tcPath := filepath.Join(instancePKIDir, "tc.key")
		if err := os.WriteFile(tcPath, []byte(cmd.TLSCryptKey), 0600); err != nil {
			return fmt.Errorf("failed to write TLS crypt key: %w", err)
		}
		cmd.Config.TLSCryptKeyPath = tcPath
	}

	// Write CRL
	if cmd.CRL != "" {
		crlPath := filepath.Join(instancePKIDir, "crl.pem")
		if err := os.WriteFile(crlPath, []byte(cmd.CRL), 0600); err != nil {
			return fmt.Errorf("failed to write CRL: %w", err)
		}
		cmd.Config.CRLPath = crlPath
	}

	return nil
}

func (m *OpenVPNManager) generateConfigFile(cmd *CreateInstanceCommand) (string, error) {
	config := &cmd.Config

	// Determine config directory based on type
	configDir := filepath.Join(m.configDir, "server")
	if config.Type == "client" {
		configDir = filepath.Join(m.configDir, "client")
	}

	configPath := filepath.Join(configDir, fmt.Sprintf("%s.conf", cmd.Name))

	// Generate config content
	content := m.generateConfigContent(config)

	// Write config file
	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		return "", fmt.Errorf("failed to write config file: %w", err)
	}

	return configPath, nil
}

func (m *OpenVPNManager) generateConfigContent(config *Instance) string {
	var lines []string

	// Basic settings
	lines = append(lines, fmt.Sprintf("dev %s", config.DeviceType))
	lines = append(lines, fmt.Sprintf("proto %s", config.Protocol))
	if config.Type == "server" {
		lines = append(lines, fmt.Sprintf("port %d", config.ListenPort))
		if config.ListenAddress != "" && config.ListenAddress != "0.0.0.0" {
			lines = append(lines, fmt.Sprintf("local %s", config.ListenAddress))
		}
	}

	// Topology
	if config.Topology != "" {
		lines = append(lines, fmt.Sprintf("topology %s", config.Topology))
	}

	// Server network
	if config.ServerNetwork != "" && config.ServerNetmask != "" {
		lines = append(lines, fmt.Sprintf("server %s %s", config.ServerNetwork, config.ServerNetmask))
	}

	// PKI
	if config.CACertPath != "" {
		lines = append(lines, fmt.Sprintf("ca %s", config.CACertPath))
	}
	if config.ServerCertPath != "" {
		lines = append(lines, fmt.Sprintf("cert %s", config.ServerCertPath))
	}
	if config.ServerKeyPath != "" {
		lines = append(lines, fmt.Sprintf("key %s", config.ServerKeyPath))
	}
	if config.DHParamsPath != "" {
		lines = append(lines, fmt.Sprintf("dh %s", config.DHParamsPath))
	}
	if config.TLSAuthKeyPath != "" {
		lines = append(lines, fmt.Sprintf("tls-auth %s 0", config.TLSAuthKeyPath))
	}
	if config.TLSCryptKeyPath != "" {
		lines = append(lines, fmt.Sprintf("tls-crypt %s", config.TLSCryptKeyPath))
	}
	if config.CRLPath != "" {
		lines = append(lines, fmt.Sprintf("crl-verify %s", config.CRLPath))
	}

	// Security
	if config.Cipher != "" {
		lines = append(lines, fmt.Sprintf("cipher %s", config.Cipher))
	}
	if config.AuthDigest != "" {
		lines = append(lines, fmt.Sprintf("auth %s", config.AuthDigest))
	}
	if config.TLSVersionMin != "" {
		lines = append(lines, fmt.Sprintf("tls-version-min %s", config.TLSVersionMin))
	}
	if config.TLSCipher != "" {
		lines = append(lines, fmt.Sprintf("tls-cipher %s", config.TLSCipher))
	}

	// Connection options
	if config.KeepaliveInterval > 0 && config.KeepaliveTimeout > 0 {
		lines = append(lines, fmt.Sprintf("keepalive %d %d", config.KeepaliveInterval, config.KeepaliveTimeout))
	}
	if config.MaxClients > 0 {
		lines = append(lines, fmt.Sprintf("max-clients %d", config.MaxClients))
	}
	if config.DuplicateCN {
		lines = append(lines, "duplicate-cn")
	}
	if config.ClientToClient {
		lines = append(lines, "client-to-client")
	}

	// Push options
	for _, route := range config.PushRoutes {
		lines = append(lines, fmt.Sprintf("push \"route %s\"", route))
	}
	for idx, dns := range config.PushDNS {
		lines = append(lines, fmt.Sprintf("push \"dhcp-option DNS %s\"", dns))
		// OpenVPN 2.7+: new dns option uses NRPT on Windows (bypasses broken netsh)
		lines = append(lines, fmt.Sprintf("push \"dns server %d address %s\"", idx+1, dns))
	}
	for _, opt := range config.PushOptions {
		lines = append(lines, fmt.Sprintf("push \"%s\"", opt))
	}

	// Compression
	if config.Compress != "" {
		lines = append(lines, fmt.Sprintf("compress %s", config.Compress))
	}

	// Logging
	if config.LogFile != "" {
		lines = append(lines, fmt.Sprintf("log %s", config.LogFile))
	}
	lines = append(lines, fmt.Sprintf("verb %d", config.LogVerbosity))
	if config.StatusFile != "" {
		lines = append(lines, fmt.Sprintf("status %s %d", config.StatusFile, config.StatusInterval))
	}

	// Management interface
	if config.ManagementPort > 0 {
		addr := config.ManagementAddress
		if addr == "" {
			addr = "127.0.0.1"
		}
		lines = append(lines, fmt.Sprintf("management %s %d", addr, config.ManagementPort))
	}

	// CCD directory
	if config.CCDDir != "" {
		lines = append(lines, fmt.Sprintf("client-config-dir %s", config.CCDDir))
	}

	// Scripts
	if config.ClientConnectScript != "" {
		lines = append(lines, fmt.Sprintf("client-connect %s", config.ClientConnectScript))
	}
	if config.ClientDisconnectScript != "" {
		lines = append(lines, fmt.Sprintf("client-disconnect %s", config.ClientDisconnectScript))
	}
	if config.UpScript != "" {
		lines = append(lines, fmt.Sprintf("up %s", config.UpScript))
	}
	if config.DownScript != "" {
		lines = append(lines, fmt.Sprintf("down %s", config.DownScript))
	}

	// Standard options
	lines = append(lines, "persist-key")
	lines = append(lines, "persist-tun")
	lines = append(lines, "user nobody")
	lines = append(lines, "group nogroup")

	return fmt.Sprintf("# OpenVPN Configuration for %s\n# Generated by Privycs Agent\n\n%s\n",
		config.Name, joinLines(lines))
}

func (m *OpenVPNManager) generateCCDContent(config *ClientConfig) string {
	var lines []string

	if config.Disable {
		lines = append(lines, "disable")
		return joinLines(lines)
	}

	if config.IfconfigPush != "" {
		lines = append(lines, fmt.Sprintf("ifconfig-push %s", config.IfconfigPush))
	}
	if config.IfconfigPushV6 != "" {
		lines = append(lines, fmt.Sprintf("ifconfig-ipv6-push %s", config.IfconfigPushV6))
	}

	if config.PushReset {
		lines = append(lines, "push-reset")
		// Re-add topology subnet after push-reset (required for correct routing in OpenVPN 2.4+)
		lines = append(lines, "push \"topology subnet\"")

		// Add route-gateway after push-reset (required for routes to work in topology subnet mode)
		// Calculate server gateway IP from client's assigned IP (server is always .254 in the network)
		if config.IfconfigPush != "" {
			// IfconfigPush format: "10.100.121.3 255.255.255.0" or just "10.100.121.3"
			ipPart := strings.Fields(config.IfconfigPush)[0]
			parts := strings.Split(ipPart, ".")
			if len(parts) == 4 {
				gatewayIP := fmt.Sprintf("%s.%s.%s.254", parts[0], parts[1], parts[2])
				lines = append(lines, fmt.Sprintf("push \"route-gateway %s\"", gatewayIP))
			}
		}
	}

	for _, route := range config.PushRoutes {
		lines = append(lines, fmt.Sprintf("push \"route %s\"", route))
	}
	for _, iroute := range config.IRoutes {
		lines = append(lines, fmt.Sprintf("iroute %s", iroute))
	}
	for _, opt := range config.PushOptions {
		lines = append(lines, fmt.Sprintf("push \"%s\"", opt))
	}

	return joinLines(lines)
}

func (m *OpenVPNManager) applyConfigUpdates(instance *Instance, updates map[string]interface{}) error {
	// Apply updates from map to instance struct
	// This is a simplified implementation - full version would use reflection
	for key, value := range updates {
		switch key {
		case "max_clients":
			if v, ok := value.(float64); ok {
				instance.MaxClients = int(v)
			}
		case "keepalive_interval":
			if v, ok := value.(float64); ok {
				instance.KeepaliveInterval = int(v)
			}
		case "keepalive_timeout":
			if v, ok := value.(float64); ok {
				instance.KeepaliveTimeout = int(v)
			}
		case "log_verbosity":
			if v, ok := value.(float64); ok {
				instance.LogVerbosity = int(v)
			}
		case "push_routes":
			if v, ok := value.([]interface{}); ok {
				routes := make([]string, 0, len(v))
				for _, r := range v {
					if s, ok := r.(string); ok {
						routes = append(routes, s)
					}
				}
				instance.PushRoutes = routes
			}
		case "push_dns":
			if v, ok := value.([]interface{}); ok {
				dns := make([]string, 0, len(v))
				for _, d := range v {
					if s, ok := d.(string); ok {
						dns = append(dns, s)
					}
				}
				instance.PushDNS = dns
			}
		}
	}
	return nil
}

func joinLines(lines []string) string {
	result := ""
	for _, line := range lines {
		result += line + "\n"
	}
	return result
}

package openvpn

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ServerManager manages OpenVPN server instances and configurations
type ServerManager struct {
	configDir string
	logDir    string
	pidDir    string
	mutex     sync.RWMutex
	servers   map[string]*ServerInstance
	caManager *CertificateAuthority
	templates *ConfigTemplates
}

// ServerInstance represents a running OpenVPN server instance
type ServerInstance struct {
	Name          string                 `json:"name"`
	ConfigPath    string                 `json:"config_path"`
	LogPath       string                 `json:"log_path"`
	StatusPath    string                 `json:"status_path"`
	PidPath       string                 `json:"pid_path"`
	Port          int                    `json:"port"`
	Protocol      string                 `json:"protocol"`
	Network       string                 `json:"network"`
	Netmask       string                 `json:"netmask"`
	IsRunning     bool                   `json:"is_running"`
	PID           int                    `json:"pid"`
	StartTime     time.Time              `json:"start_time"`
	ClientCount   int                    `json:"client_count"`
	BytesReceived int64                  `json:"bytes_received"`
	BytesSent     int64                  `json:"bytes_sent"`
	Status        string                 `json:"status"`
	ErrorMessage  string                 `json:"error_message,omitempty"`
	Configuration *ServerConfig          `json:"configuration"`
	Clients       []*ConnectedClient     `json:"clients"`
	Statistics    map[string]interface{} `json:"statistics"`
}

// ServerConfig represents OpenVPN server configuration
type ServerConfig struct {
	// Server settings
	ServerName string `json:"server_name"`
	Port       int    `json:"port"`
	Protocol   string `json:"protocol"` // udp or tcp
	Network    string `json:"network"`
	Netmask    string `json:"netmask"`

	// Certificate settings
	CAPath      string `json:"ca_path"`
	CertPath    string `json:"cert_path"`
	KeyPath     string `json:"key_path"`
	DHPath      string `json:"dh_path"`
	TLSAuthPath string `json:"tls_auth_path"`

	// Encryption settings
	Cipher  string `json:"cipher"`
	Auth    string `json:"auth"`
	KeySize int    `json:"key_size"`

	// Networking settings
	DNS1       string   `json:"dns1"`
	DNS2       string   `json:"dns2"`
	Routes     []string `json:"routes"`
	PushRoutes []string `json:"push_routes"`

	// Client settings
	MaxClients     int  `json:"max_clients"`
	Duplicate      bool `json:"duplicate"`
	ClientToClient bool `json:"client_to_client"`

	// Logging and monitoring
	Verbosity  int    `json:"verbosity"`
	StatusFile string `json:"status_file"`
	LogFile    string `json:"log_file"`

	// Advanced settings
	CompLZO          bool     `json:"comp_lzo"`
	PersistKey       bool     `json:"persist_key"`
	PersistTun       bool     `json:"persist_tun"`
	KeepAlive        string   `json:"keep_alive"`
	Management       string   `json:"management"`
	CustomDirectives []string `json:"custom_directives"`
}

// ConnectedClient represents a connected OpenVPN client
type ConnectedClient struct {
	CommonName     string    `json:"common_name"`
	RealAddress    string    `json:"real_address"`
	VirtualAddress string    `json:"virtual_address"`
	BytesReceived  int64     `json:"bytes_received"`
	BytesSent      int64     `json:"bytes_sent"`
	ConnectedSince time.Time `json:"connected_since"`
	LastRef        time.Time `json:"last_ref"`
}

// ServerOperation represents a server operation result
type ServerOperation struct {
	Server    string        `json:"server"`
	Operation string        `json:"operation"`
	Success   bool          `json:"success"`
	Duration  time.Duration `json:"duration"`
	Error     string        `json:"error,omitempty"`
	Output    string        `json:"output,omitempty"`
	Timestamp time.Time     `json:"timestamp"`
}

// NewServerManager creates a new OpenVPN server manager
func NewServerManager(configDir, logDir, pidDir string) (*ServerManager, error) {
	if configDir == "" {
		configDir = "/etc/openvpn/server"
	}
	if logDir == "" {
		logDir = "/var/log/openvpn"
	}
	if pidDir == "" {
		pidDir = "/var/run/openvpn"
	}

	// Ensure directories exist
	for _, dir := range []string{configDir, logDir, pidDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	// Initialize CA manager
	caManager, err := NewCertificateAuthority(filepath.Join(configDir, "ca"))
	if err != nil {
		return nil, fmt.Errorf("failed to initialize CA manager: %w", err)
	}

	return &ServerManager{
		configDir: configDir,
		logDir:    logDir,
		pidDir:    pidDir,
		servers:   make(map[string]*ServerInstance),
		caManager: caManager,
		templates: NewConfigTemplates(),
	}, nil
}

// CreateServer creates a new OpenVPN server configuration
func (sm *ServerManager) CreateServer(ctx context.Context, config *ServerConfig) (*ServerInstance, error) {
	if config.ServerName == "" {
		return nil, fmt.Errorf("server name cannot be empty")
	}

	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	// Check if server already exists
	if _, exists := sm.servers[config.ServerName]; exists {
		return nil, fmt.Errorf("server %s already exists", config.ServerName)
	}

	// Validate configuration
	if err := sm.validateServerConfig(config); err != nil {
		return nil, fmt.Errorf("invalid server configuration: %w", err)
	}

	// Create server paths
	configPath := filepath.Join(sm.configDir, config.ServerName+".conf")
	logPath := filepath.Join(sm.logDir, config.ServerName+".log")
	statusPath := filepath.Join(sm.logDir, config.ServerName+"-status.log")
	pidPath := filepath.Join(sm.pidDir, config.ServerName+".pid")

	// Generate server certificates if not provided
	if config.CertPath == "" || config.KeyPath == "" {
		certInfo, err := sm.caManager.GenerateServerCertificate(config.ServerName)
		if err != nil {
			return nil, fmt.Errorf("failed to generate server certificate: %w", err)
		}
		config.CertPath = certInfo.CertPath
		config.KeyPath = certInfo.KeyPath
		config.CAPath = certInfo.CAPath
		if config.DHPath == "" {
			config.DHPath = certInfo.DHPath
		}
	}

	// Generate configuration file
	configContent, err := sm.templates.GenerateServerConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to generate configuration: %w", err)
	}

	// Write configuration file
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		return nil, fmt.Errorf("failed to write configuration file: %w", err)
	}

	// Create server instance
	instance := &ServerInstance{
		Name:          config.ServerName,
		ConfigPath:    configPath,
		LogPath:       logPath,
		StatusPath:    statusPath,
		PidPath:       pidPath,
		Port:          config.Port,
		Protocol:      config.Protocol,
		Network:       config.Network,
		Netmask:       config.Netmask,
		IsRunning:     false,
		Configuration: config,
		Clients:       make([]*ConnectedClient, 0),
		Statistics:    make(map[string]interface{}),
	}

	sm.servers[config.ServerName] = instance

	return instance, nil
}

// StartServer starts an OpenVPN server instance
func (sm *ServerManager) StartServer(ctx context.Context, serverName string) (*ServerOperation, error) {
	sm.mutex.RLock()
	instance, exists := sm.servers[serverName]
	sm.mutex.RUnlock()

	if !exists {
		return nil, fmt.Errorf("server %s not found", serverName)
	}

	start := time.Now()

	// Check if already running
	if instance.IsRunning {
		return &ServerOperation{
			Server:    serverName,
			Operation: "start",
			Success:   true,
			Duration:  time.Since(start),
			Output:    "Server already running",
			Timestamp: time.Now(),
		}, nil
	}

	// Start OpenVPN process
	cmd := exec.CommandContext(ctx, "openvpn", "--config", instance.ConfigPath, "--daemon")
	output, err := cmd.CombinedOutput()

	op := &ServerOperation{
		Server:    serverName,
		Operation: "start",
		Success:   err == nil,
		Duration:  time.Since(start),
		Output:    string(output),
		Timestamp: time.Now(),
	}

	if err != nil {
		op.Error = err.Error()
		return op, err
	}

	// Update instance status
	instance.IsRunning = true
	instance.StartTime = time.Now()
	instance.Status = "running"

	// Update PID
	go sm.updateServerPID(serverName)

	return op, nil
}

// StopServer stops an OpenVPN server instance
func (sm *ServerManager) StopServer(ctx context.Context, serverName string) (*ServerOperation, error) {
	sm.mutex.RLock()
	instance, exists := sm.servers[serverName]
	sm.mutex.RUnlock()

	if !exists {
		return nil, fmt.Errorf("server %s not found", serverName)
	}

	start := time.Now()

	op := &ServerOperation{
		Server:    serverName,
		Operation: "stop",
		Success:   true,
		Duration:  time.Since(start),
		Timestamp: time.Now(),
	}

	// If not running, nothing to do
	if !instance.IsRunning {
		op.Output = "Server not running"
		return op, nil
	}

	// Try to stop via PID file first
	if instance.PID > 0 {
		if err := sm.stopProcessByPID(instance.PID); err == nil {
			instance.IsRunning = false
			instance.PID = 0
			instance.Status = "stopped"
			op.Output = "Server stopped via PID"
			return op, nil
		}
	}

	// Fallback: use pkill
	cmd := exec.CommandContext(ctx, "pkill", "-f", fmt.Sprintf("openvpn.*%s.conf", serverName))
	output, err := cmd.CombinedOutput()

	if err != nil {
		// Check if process was not found (which is actually success)
		if strings.Contains(string(output), "no process found") || cmd.ProcessState.ExitCode() == 1 {
			instance.IsRunning = false
			instance.PID = 0
			instance.Status = "stopped"
			op.Output = "Server stopped (process not found)"
			return op, nil
		}
		op.Success = false
		op.Error = err.Error()
		return op, err
	}

	instance.IsRunning = false
	instance.PID = 0
	instance.Status = "stopped"
	op.Output = string(output)

	return op, nil
}

// RestartServer restarts an OpenVPN server instance
func (sm *ServerManager) RestartServer(ctx context.Context, serverName string) (*ServerOperation, error) {
	start := time.Now()

	// Stop the server
	stopOp, err := sm.StopServer(ctx, serverName)
	if err != nil {
		return &ServerOperation{
			Server:    serverName,
			Operation: "restart",
			Success:   false,
			Duration:  time.Since(start),
			Error:     fmt.Sprintf("failed to stop server: %v", err),
			Timestamp: time.Now(),
		}, err
	}

	// Wait a moment for cleanup
	time.Sleep(2 * time.Second)

	// Start the server
	startOp, err := sm.StartServer(ctx, serverName)
	if err != nil {
		return &ServerOperation{
			Server:    serverName,
			Operation: "restart",
			Success:   false,
			Duration:  time.Since(start),
			Error:     fmt.Sprintf("failed to start server after stop: %v", err),
			Output:    fmt.Sprintf("Stop: %s", stopOp.Output),
			Timestamp: time.Now(),
		}, err
	}

	return &ServerOperation{
		Server:    serverName,
		Operation: "restart",
		Success:   true,
		Duration:  time.Since(start),
		Output:    fmt.Sprintf("Stop: %s\nStart: %s", stopOp.Output, startOp.Output),
		Timestamp: time.Now(),
	}, nil
}

// GetServerStatus gets the current status of a server instance
func (sm *ServerManager) GetServerStatus(ctx context.Context, serverName string) (*ServerInstance, error) {
	sm.mutex.RLock()
	instance, exists := sm.servers[serverName]
	sm.mutex.RUnlock()

	if !exists {
		return nil, fmt.Errorf("server %s not found", serverName)
	}

	// Update runtime status
	sm.updateServerStatus(instance)

	return instance, nil
}

// ListServers lists all configured server instances
func (sm *ServerManager) ListServers(ctx context.Context) ([]*ServerInstance, error) {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	var servers []*ServerInstance
	for _, instance := range sm.servers {
		// Update status for each server
		sm.updateServerStatus(instance)
		servers = append(servers, instance)
	}

	return servers, nil
}

// DeleteServer removes a server configuration and stops it if running
func (sm *ServerManager) DeleteServer(ctx context.Context, serverName string) (*ServerOperation, error) {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	instance, exists := sm.servers[serverName]
	if !exists {
		return nil, fmt.Errorf("server %s not found", serverName)
	}

	start := time.Now()

	// Stop server if running
	if instance.IsRunning {
		_, err := sm.StopServer(ctx, serverName)
		if err != nil {
			return &ServerOperation{
				Server:    serverName,
				Operation: "delete",
				Success:   false,
				Duration:  time.Since(start),
				Error:     fmt.Sprintf("failed to stop server before deletion: %v", err),
				Timestamp: time.Now(),
			}, err
		}
	}

	// Remove configuration file
	if err := os.Remove(instance.ConfigPath); err != nil && !os.IsNotExist(err) {
		return &ServerOperation{
			Server:    serverName,
			Operation: "delete",
			Success:   false,
			Duration:  time.Since(start),
			Error:     fmt.Sprintf("failed to remove configuration file: %v", err),
			Timestamp: time.Now(),
		}, err
	}

	// Remove log files
	os.Remove(instance.LogPath)
	os.Remove(instance.StatusPath)
	os.Remove(instance.PidPath)

	// Remove from servers map
	delete(sm.servers, serverName)

	return &ServerOperation{
		Server:    serverName,
		Operation: "delete",
		Success:   true,
		Duration:  time.Since(start),
		Output:    "Server deleted successfully",
		Timestamp: time.Now(),
	}, nil
}

// GetServerLogs retrieves the logs for a server instance
func (sm *ServerManager) GetServerLogs(ctx context.Context, serverName string, lines int) ([]string, error) {
	sm.mutex.RLock()
	instance, exists := sm.servers[serverName]
	sm.mutex.RUnlock()

	if !exists {
		return nil, fmt.Errorf("server %s not found", serverName)
	}

	// Read log file
	file, err := os.Open(instance.LogPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}
	defer file.Close()

	var logLines []string
	scanner := bufio.NewScanner(file)

	// Read all lines first
	for scanner.Scan() {
		logLines = append(logLines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading log file: %w", err)
	}

	// Return last N lines if specified
	if lines > 0 && len(logLines) > lines {
		return logLines[len(logLines)-lines:], nil
	}

	return logLines, nil
}

// validateServerConfig validates a server configuration
func (sm *ServerManager) validateServerConfig(config *ServerConfig) error {
	// Validate server name
	if !isValidServerName(config.ServerName) {
		return fmt.Errorf("invalid server name: %s", config.ServerName)
	}

	// Validate port
	if config.Port < 1 || config.Port > 65535 {
		return fmt.Errorf("invalid port: %d", config.Port)
	}

	// Validate protocol
	if config.Protocol != "udp" && config.Protocol != "tcp" {
		return fmt.Errorf("invalid protocol: %s", config.Protocol)
	}

	// Validate network and netmask
	if config.Network != "" && config.Netmask != "" {
		// Convert netmask to CIDR notation for validation
		if net.ParseIP(config.Network) == nil {
			return fmt.Errorf("invalid network address: %s", config.Network)
		}
		if net.ParseIP(config.Netmask) == nil {
			return fmt.Errorf("invalid netmask: %s", config.Netmask)
		}
	}

	// Validate DNS
	if config.DNS1 != "" && net.ParseIP(config.DNS1) == nil {
		return fmt.Errorf("invalid DNS1 address: %s", config.DNS1)
	}
	if config.DNS2 != "" && net.ParseIP(config.DNS2) == nil {
		return fmt.Errorf("invalid DNS2 address: %s", config.DNS2)
	}

	return nil
}

// updateServerStatus updates the runtime status of a server instance
func (sm *ServerManager) updateServerStatus(instance *ServerInstance) {
	// Check if process is running via PID
	if instance.PID > 0 {
		if sm.isProcessRunning(instance.PID) {
			instance.IsRunning = true
			instance.Status = "running"
		} else {
			instance.IsRunning = false
			instance.PID = 0
			instance.Status = "stopped"
		}
	} else {
		// Try to find PID from PID file
		sm.updateServerPID(instance.Name)
	}

	// Update client information from status file
	sm.updateServerClients(instance)

	// Update statistics
	instance.Statistics = map[string]interface{}{
		"uptime_seconds": time.Since(instance.StartTime).Seconds(),
		"client_count":   instance.ClientCount,
		"bytes_received": instance.BytesReceived,
		"bytes_sent":     instance.BytesSent,
		"last_updated":   time.Now().Format(time.RFC3339),
	}
}

// updateServerPID updates the PID for a server instance
func (sm *ServerManager) updateServerPID(serverName string) {
	instance := sm.servers[serverName]
	if instance == nil {
		return
	}

	// Try to read PID from PID file
	if pidData, err := os.ReadFile(instance.PidPath); err == nil {
		if pid, err := strconv.Atoi(strings.TrimSpace(string(pidData))); err == nil {
			if sm.isProcessRunning(pid) {
				instance.PID = pid
				instance.IsRunning = true
				instance.Status = "running"
			}
		}
	}
}

// updateServerClients updates client information from status file
func (sm *ServerManager) updateServerClients(instance *ServerInstance) {
	if instance.StatusPath == "" {
		return
	}

	file, err := os.Open(instance.StatusPath)
	if err != nil {
		return
	}
	defer file.Close()

	var clients []*ConnectedClient
	var bytesReceived, bytesSent int64

	scanner := bufio.NewScanner(file)
	inClientList := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if strings.HasPrefix(line, "OpenVPN CLIENT LIST") {
			inClientList = true
			continue
		}

		if strings.HasPrefix(line, "ROUTING TABLE") {
			inClientList = false
			continue
		}

		if inClientList && strings.Contains(line, ",") {
			parts := strings.Split(line, ",")
			if len(parts) >= 5 {
				client := &ConnectedClient{
					CommonName:     parts[0],
					RealAddress:    parts[1],
					VirtualAddress: parts[2],
				}

				if recv, err := strconv.ParseInt(parts[3], 10, 64); err == nil {
					client.BytesReceived = recv
					bytesReceived += recv
				}

				if sent, err := strconv.ParseInt(parts[4], 10, 64); err == nil {
					client.BytesSent = sent
					bytesSent += sent
				}

				if len(parts) >= 6 {
					if connTime, err := time.Parse("Mon Jan 2 15:04:05 2006", parts[5]); err == nil {
						client.ConnectedSince = connTime
					}
				}

				clients = append(clients, client)
			}
		}
	}

	instance.Clients = clients
	instance.ClientCount = len(clients)
	instance.BytesReceived = bytesReceived
	instance.BytesSent = bytesSent
}

// isProcessRunning checks if a process with given PID is running
func (sm *ServerManager) isProcessRunning(pid int) bool {
	if pid <= 0 {
		return false
	}

	// Check /proc/PID directory
	if _, err := os.Stat(fmt.Sprintf("/proc/%d", pid)); err == nil {
		return true
	}

	return false
}

// stopProcessByPID stops a process by PID
func (sm *ServerManager) stopProcessByPID(pid int) error {
	if pid <= 0 {
		return fmt.Errorf("invalid PID: %d", pid)
	}

	// Send SIGTERM first
	cmd := exec.Command("kill", strconv.Itoa(pid))
	if err := cmd.Run(); err != nil {
		// If SIGTERM fails, try SIGKILL
		cmd = exec.Command("kill", "-9", strconv.Itoa(pid))
		return cmd.Run()
	}

	return nil
}

// isValidServerName validates a server name
func isValidServerName(name string) bool {
	if len(name) == 0 || len(name) > 32 {
		return false
	}

	// Server name should contain only alphanumeric characters, hyphens, and underscores
	matched, _ := regexp.MatchString("^[a-zA-Z0-9_-]+$", name)
	return matched
}

// GetCertificateAuthority returns the CA manager
func (sm *ServerManager) GetCertificateAuthority() *CertificateAuthority {
	return sm.caManager
}

// GetStats returns server manager statistics
func (sm *ServerManager) GetStats() map[string]interface{} {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	runningCount := 0
	totalClients := 0
	var totalBytesReceived, totalBytesSent int64

	for _, instance := range sm.servers {
		if instance.IsRunning {
			runningCount++
		}
		totalClients += instance.ClientCount
		totalBytesReceived += instance.BytesReceived
		totalBytesSent += instance.BytesSent
	}

	return map[string]interface{}{
		"total_servers":        len(sm.servers),
		"running_servers":      runningCount,
		"total_clients":        totalClients,
		"total_bytes_received": totalBytesReceived,
		"total_bytes_sent":     totalBytesSent,
		"config_directory":     sm.configDir,
		"log_directory":        sm.logDir,
		"pid_directory":        sm.pidDir,
	}
}

package openvpn

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/security"
)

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
	// OpenVPN server configuration - owner only for security
	if err := os.WriteFile(configPath, []byte(configContent), 0600); err != nil {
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

	// Validate openvpn command
	if err := security.ValidateCommand("openvpn"); err != nil {
		return &ServerOperation{
			Server:    serverName,
			Operation: "start",
			Success:   false,
			Duration:  time.Since(start),
			Error:     fmt.Sprintf("command validation failed: %v", err),
			Timestamp: time.Now(),
		}, err
	}

	// Validate arguments
	args := []string{"openvpn", "--config", instance.ConfigPath, "--daemon"}
	if err := security.ValidateArguments(args); err != nil {
		return &ServerOperation{
			Server:    serverName,
			Operation: "start",
			Success:   false,
			Duration:  time.Since(start),
			Error:     fmt.Sprintf("argument validation failed: %v", err),
			Timestamp: time.Now(),
		}, err
	}

	// Start OpenVPN process
	cmd := exec.CommandContext(ctx, "openvpn", "--config", instance.ConfigPath, "--daemon") // #nosec G204 -- config path validated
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

	// Validate pkill command
	if err := security.ValidateCommand("pkill"); err != nil {
		op.Success = false
		op.Error = fmt.Sprintf("command validation failed: %v", err)
		return op, err
	}

	// Validate arguments
	searchPattern := fmt.Sprintf("openvpn.*%s.conf", serverName)
	args := []string{"pkill", "-f", searchPattern}
	if err := security.ValidateArguments(args); err != nil {
		op.Success = false
		op.Error = fmt.Sprintf("argument validation failed: %v", err)
		return op, err
	}

	// Fallback: use pkill
	cmd := exec.CommandContext(ctx, "pkill", "-f", searchPattern) // #nosec G204 -- search pattern validated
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

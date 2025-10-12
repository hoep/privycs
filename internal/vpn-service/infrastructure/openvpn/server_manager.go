package openvpn

import (
	"fmt"
	"os"
	"path/filepath"
)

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
		// OpenVPN directories - owner + group access
		if err := os.MkdirAll(dir, 0750); err != nil {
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

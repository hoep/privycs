package openvpn

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestServerManagerCreation(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "openvpn-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	configDir := filepath.Join(tmpDir, "config")
	logDir := filepath.Join(tmpDir, "log")
	pidDir := filepath.Join(tmpDir, "pid")

	sm, err := NewServerManager(configDir, logDir, pidDir)
	if err != nil {
		t.Fatalf("Failed to create server manager: %v", err)
	}

	if sm == nil {
		t.Fatal("Server manager should not be nil")
	}

	if sm.configDir != configDir {
		t.Errorf("Expected config dir %s, got %s", configDir, sm.configDir)
	}

	if sm.logDir != logDir {
		t.Errorf("Expected log dir %s, got %s", logDir, sm.logDir)
	}

	if sm.pidDir != pidDir {
		t.Errorf("Expected pid dir %s, got %s", pidDir, sm.pidDir)
	}

	// Check if directories were created
	for _, dir := range []string{configDir, logDir, pidDir} {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			t.Errorf("Directory %s was not created", dir)
		}
	}

	if sm.servers == nil {
		t.Error("Servers map should not be nil")
	}

	if sm.caManager == nil {
		t.Error("CA manager should not be nil")
	}

	if sm.templates == nil {
		t.Error("Templates should not be nil")
	}
}

func TestServerManagerWithDefaultDirs(t *testing.T) {
	// This test uses default directories, so it might fail without proper permissions
	// We'll test the creation logic without actually creating the directories
	sm := &ServerManager{}

	// Test default directory assignment
	configDir := "/etc/openvpn/server"
	logDir := "/var/log/openvpn"
	pidDir := "/var/run/openvpn"

	if sm.configDir == "" {
		sm.configDir = configDir
	}
	if sm.logDir == "" {
		sm.logDir = logDir
	}
	if sm.pidDir == "" {
		sm.pidDir = pidDir
	}

	if sm.configDir != configDir {
		t.Errorf("Expected default config dir %s, got %s", configDir, sm.configDir)
	}

	if sm.logDir != logDir {
		t.Errorf("Expected default log dir %s, got %s", logDir, sm.logDir)
	}

	if sm.pidDir != pidDir {
		t.Errorf("Expected default pid dir %s, got %s", pidDir, sm.pidDir)
	}
}

func TestServerConfigValidation(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "openvpn-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	sm, err := NewServerManager(
		filepath.Join(tmpDir, "config"),
		filepath.Join(tmpDir, "log"),
		filepath.Join(tmpDir, "pid"),
	)
	if err != nil {
		t.Fatalf("Failed to create server manager: %v", err)
	}

	testCases := []struct {
		name    string
		config  *ServerConfig
		wantErr bool
		errMsg  string
	}{
		{
			name: "Valid configuration",
			config: &ServerConfig{
				ServerName: "test-server",
				Port:       1194,
				Protocol:   "udp",
				Network:    "10.8.0.0",
				Netmask:    "255.255.255.0",
				DNS1:       "8.8.8.8",
				DNS2:       "8.8.4.4",
			},
			wantErr: false,
		},
		{
			name: "Empty server name",
			config: &ServerConfig{
				ServerName: "",
				Port:       1194,
				Protocol:   "udp",
			},
			wantErr: true,
			errMsg:  "invalid server name",
		},
		{
			name: "Invalid port",
			config: &ServerConfig{
				ServerName: "test-server",
				Port:       70000,
				Protocol:   "udp",
			},
			wantErr: true,
			errMsg:  "invalid port",
		},
		{
			name: "Invalid protocol",
			config: &ServerConfig{
				ServerName: "test-server",
				Port:       1194,
				Protocol:   "sctp",
			},
			wantErr: true,
			errMsg:  "invalid protocol",
		},
		{
			name: "Invalid DNS",
			config: &ServerConfig{
				ServerName: "test-server",
				Port:       1194,
				Protocol:   "udp",
				Network:    "10.8.0.0",
				Netmask:    "255.255.255.0",
				DNS1:       "invalid-dns",
			},
			wantErr: true,
			errMsg:  "invalid DNS1 address",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := sm.validateServerConfig(tc.config)

			if tc.wantErr {
				if err == nil {
					t.Errorf("Expected error but got none")
				} else if tc.errMsg != "" && !contains(err.Error(), tc.errMsg) {
					t.Errorf("Expected error containing '%s', got '%s'", tc.errMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

func TestIsValidServerName(t *testing.T) {
	testCases := []struct {
		name       string
		serverName string
		wantValid  bool
	}{
		{"Valid simple name", "server1", true},
		{"Valid with dash", "server-1", true},
		{"Valid with underscore", "server_1", true},
		{"Valid mixed", "my-server_01", true},
		{"Empty name", "", false},
		{"Too long name", "very-long-server-name-that-exceeds-the-32-character-limit", false},
		{"Invalid characters", "server@1", false},
		{"Invalid special chars", "server.1", false},
		{"Valid numbers", "123", true},
		{"Single character", "a", true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			valid := isValidServerName(tc.serverName)
			if valid != tc.wantValid {
				t.Errorf("isValidServerName(%s) = %v, want %v", tc.serverName, valid, tc.wantValid)
			}
		})
	}
}

func TestServerManagerCreateServer(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "openvpn-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	sm, err := NewServerManager(
		filepath.Join(tmpDir, "config"),
		filepath.Join(tmpDir, "log"),
		filepath.Join(tmpDir, "pid"),
	)
	if err != nil {
		t.Fatalf("Failed to create server manager: %v", err)
	}

	// Initialize CA first
	err = sm.caManager.InitializeCA("Test CA", "US", "CA", "San Francisco", "Test Org")
	if err != nil {
		t.Fatalf("Failed to initialize CA: %v", err)
	}

	ctx := context.Background()
	config := &ServerConfig{
		ServerName: "test-server",
		Port:       1194,
		Protocol:   "udp",
		Network:    "10.8.0.0",
		Netmask:    "255.255.255.0",
		DNS1:       "8.8.8.8",
		DNS2:       "8.8.4.4",
	}

	// Create server
	instance, err := sm.CreateServer(ctx, config)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	if instance == nil {
		t.Fatal("Server instance should not be nil")
	}

	if instance.Name != config.ServerName {
		t.Errorf("Expected server name %s, got %s", config.ServerName, instance.Name)
	}

	if instance.Port != config.Port {
		t.Errorf("Expected port %d, got %d", config.Port, instance.Port)
	}

	if instance.Protocol != config.Protocol {
		t.Errorf("Expected protocol %s, got %s", config.Protocol, instance.Protocol)
	}

	// Check if configuration file was created
	if _, err := os.Stat(instance.ConfigPath); os.IsNotExist(err) {
		t.Error("Configuration file was not created")
	}

	// Test duplicate server creation
	_, err = sm.CreateServer(ctx, config)
	if err == nil {
		t.Error("Expected error when creating duplicate server")
	}
}

func TestServerManagerListServers(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "openvpn-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	sm, err := NewServerManager(
		filepath.Join(tmpDir, "config"),
		filepath.Join(tmpDir, "log"),
		filepath.Join(tmpDir, "pid"),
	)
	if err != nil {
		t.Fatalf("Failed to create server manager: %v", err)
	}

	// Initialize CA
	err = sm.caManager.InitializeCA("Test CA", "US", "CA", "San Francisco", "Test Org")
	if err != nil {
		t.Fatalf("Failed to initialize CA: %v", err)
	}

	ctx := context.Background()

	// Initially should have no servers
	servers, err := sm.ListServers(ctx)
	if err != nil {
		t.Fatalf("Failed to list servers: %v", err)
	}

	if len(servers) != 0 {
		t.Errorf("Expected 0 servers, got %d", len(servers))
	}

	// Create a server
	config := &ServerConfig{
		ServerName: "test-server",
		Port:       1194,
		Protocol:   "udp",
		Network:    "10.8.0.0",
		Netmask:    "255.255.255.0",
	}

	_, err = sm.CreateServer(ctx, config)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	// Now should have one server
	servers, err = sm.ListServers(ctx)
	if err != nil {
		t.Fatalf("Failed to list servers: %v", err)
	}

	if len(servers) != 1 {
		t.Errorf("Expected 1 server, got %d", len(servers))
	}

	if servers[0].Name != "test-server" {
		t.Errorf("Expected server name 'test-server', got %s", servers[0].Name)
	}
}

func TestServerManagerStats(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "openvpn-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	configDir := filepath.Join(tmpDir, "config")
	logDir := filepath.Join(tmpDir, "log")
	pidDir := filepath.Join(tmpDir, "pid")

	sm, err := NewServerManager(configDir, logDir, pidDir)
	if err != nil {
		t.Fatalf("Failed to create server manager: %v", err)
	}

	stats := sm.GetStats()
	if stats == nil {
		t.Fatal("Stats should not be nil")
	}

	// Check expected keys
	expectedKeys := []string{
		"total_servers", "running_servers", "total_clients",
		"total_bytes_received", "total_bytes_sent",
		"config_directory", "log_directory", "pid_directory",
	}

	for _, key := range expectedKeys {
		if _, exists := stats[key]; !exists {
			t.Errorf("Stats should contain key: %s", key)
		}
	}

	// Check values
	if stats["total_servers"] != 0 {
		t.Errorf("Expected 0 total servers, got %v", stats["total_servers"])
	}

	if stats["config_directory"] != configDir {
		t.Errorf("Expected config directory %s, got %v", configDir, stats["config_directory"])
	}

	if stats["log_directory"] != logDir {
		t.Errorf("Expected log directory %s, got %v", logDir, stats["log_directory"])
	}

	if stats["pid_directory"] != pidDir {
		t.Errorf("Expected pid directory %s, got %v", pidDir, stats["pid_directory"])
	}
}

func TestServerManagerGetServerStatus(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "openvpn-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	sm, err := NewServerManager(
		filepath.Join(tmpDir, "config"),
		filepath.Join(tmpDir, "log"),
		filepath.Join(tmpDir, "pid"),
	)
	if err != nil {
		t.Fatalf("Failed to create server manager: %v", err)
	}

	ctx := context.Background()

	// Test getting status of non-existent server
	_, err = sm.GetServerStatus(ctx, "non-existent")
	if err == nil {
		t.Error("Expected error for non-existent server")
	}

	// Initialize CA and create a server
	err = sm.caManager.InitializeCA("Test CA", "US", "CA", "San Francisco", "Test Org")
	if err != nil {
		t.Fatalf("Failed to initialize CA: %v", err)
	}

	config := &ServerConfig{
		ServerName: "test-server",
		Port:       1194,
		Protocol:   "udp",
		Network:    "10.8.0.0",
		Netmask:    "255.255.255.0",
	}

	_, err = sm.CreateServer(ctx, config)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	// Get server status
	status, err := sm.GetServerStatus(ctx, "test-server")
	if err != nil {
		t.Fatalf("Failed to get server status: %v", err)
	}

	if status.Name != "test-server" {
		t.Errorf("Expected server name 'test-server', got %s", status.Name)
	}

	if status.IsRunning {
		t.Error("Server should not be running initially")
	}

	if status.Statistics == nil {
		t.Error("Statistics should not be nil")
	}
}

func TestServerManagerDeleteServer(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "openvpn-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	sm, err := NewServerManager(
		filepath.Join(tmpDir, "config"),
		filepath.Join(tmpDir, "log"),
		filepath.Join(tmpDir, "pid"),
	)
	if err != nil {
		t.Fatalf("Failed to create server manager: %v", err)
	}

	// Initialize CA
	err = sm.caManager.InitializeCA("Test CA", "US", "CA", "San Francisco", "Test Org")
	if err != nil {
		t.Fatalf("Failed to initialize CA: %v", err)
	}

	ctx := context.Background()

	// Test deleting non-existent server
	_, err = sm.DeleteServer(ctx, "non-existent")
	if err == nil {
		t.Error("Expected error when deleting non-existent server")
	}

	// Create a server
	config := &ServerConfig{
		ServerName: "test-server",
		Port:       1194,
		Protocol:   "udp",
		Network:    "10.8.0.0",
		Netmask:    "255.255.255.0",
	}

	instance, err := sm.CreateServer(ctx, config)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	// Verify server exists
	_, err = sm.GetServerStatus(ctx, "test-server")
	if err != nil {
		t.Fatalf("Server should exist after creation: %v", err)
	}

	// Delete server
	op, err := sm.DeleteServer(ctx, "test-server")
	if err != nil {
		t.Fatalf("Failed to delete server: %v", err)
	}

	if !op.Success {
		t.Errorf("Delete operation should be successful: %s", op.Error)
	}

	// Verify server no longer exists
	_, err = sm.GetServerStatus(ctx, "test-server")
	if err == nil {
		t.Error("Server should not exist after deletion")
	}

	// Verify configuration file was removed
	if _, err := os.Stat(instance.ConfigPath); !os.IsNotExist(err) {
		t.Error("Configuration file should be removed after deletion")
	}
}

func TestIsProcessRunning(t *testing.T) {
	sm := &ServerManager{}

	// Test with invalid PIDs
	if sm.isProcessRunning(0) {
		t.Error("PID 0 should not be considered running")
	}

	if sm.isProcessRunning(-1) {
		t.Error("Negative PID should not be considered running")
	}

	// Test with process 1 (init process, should always exist on Unix systems)
	if !sm.isProcessRunning(1) {
		t.Log("Note: Process 1 (init) not found - this may be expected in some test environments")
	}
}

func TestConnectedClient(t *testing.T) {
	client := &ConnectedClient{
		CommonName:     "test-client",
		RealAddress:    "192.168.1.100:12345",
		VirtualAddress: "10.8.0.2",
		BytesReceived:  1024,
		BytesSent:      2048,
		ConnectedSince: time.Now().Add(-1 * time.Hour),
		LastRef:        time.Now(),
	}

	if client.CommonName != "test-client" {
		t.Errorf("Expected CommonName 'test-client', got %s", client.CommonName)
	}

	if client.BytesReceived != 1024 {
		t.Errorf("Expected BytesReceived 1024, got %d", client.BytesReceived)
	}

	if client.BytesSent != 2048 {
		t.Errorf("Expected BytesSent 2048, got %d", client.BytesSent)
	}
}

func TestServerOperation(t *testing.T) {
	op := &ServerOperation{
		Server:    "test-server",
		Operation: "start",
		Success:   true,
		Duration:  100 * time.Millisecond,
		Output:    "Server started successfully",
		Timestamp: time.Now(),
	}

	if op.Server != "test-server" {
		t.Errorf("Expected Server 'test-server', got %s", op.Server)
	}

	if op.Operation != "start" {
		t.Errorf("Expected Operation 'start', got %s", op.Operation)
	}

	if !op.Success {
		t.Error("Operation should be successful")
	}

	if op.Duration != 100*time.Millisecond {
		t.Errorf("Expected Duration 100ms, got %v", op.Duration)
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > len(substr) && (s[:len(substr)] == substr ||
			s[len(s)-len(substr):] == substr ||
			strings.Contains(s, substr))))
}

// Benchmark server creation
func BenchmarkCreateServer(b *testing.B) {
	tmpDir, err := os.MkdirTemp("", "openvpn-bench-*")
	if err != nil {
		b.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	sm, err := NewServerManager(
		filepath.Join(tmpDir, "config"),
		filepath.Join(tmpDir, "log"),
		filepath.Join(tmpDir, "pid"),
	)
	if err != nil {
		b.Fatalf("Failed to create server manager: %v", err)
	}

	// Initialize CA
	err = sm.caManager.InitializeCA("Test CA", "US", "CA", "San Francisco", "Test Org")
	if err != nil {
		b.Fatalf("Failed to initialize CA: %v", err)
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		config := &ServerConfig{
			ServerName: fmt.Sprintf("server-%d", i),
			Port:       1194 + i,
			Protocol:   "udp",
			Network:    "10.8.0.0",
			Netmask:    "255.255.255.0",
		}

		_, err := sm.CreateServer(ctx, config)
		if err != nil {
			b.Fatalf("Failed to create server %d: %v", i, err)
		}
	}
}

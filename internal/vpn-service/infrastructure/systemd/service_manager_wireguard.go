package systemd

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// EnableWireGuardInterface enables and starts a WireGuard interface service
func (sm *ServiceManager) EnableWireGuardInterface(ctx context.Context, interfaceName string) (*ServiceOperation, error) {
	if interfaceName == "" {
		return nil, fmt.Errorf("interface name cannot be empty")
	}

	serviceName := fmt.Sprintf("wg-quick@%s", interfaceName)
	start := time.Now()

	// Enable the service
	enableOp, err := sm.EnableService(ctx, serviceName)
	if err != nil {
		return &ServiceOperation{
			Service:   serviceName,
			Operation: "enable",
			Success:   false,
			Duration:  time.Since(start),
			Error:     err.Error(),
			Timestamp: time.Now(),
		}, err
	}

	// Start the service
	startOp, err := sm.StartService(ctx, serviceName)
	if err != nil {
		return &ServiceOperation{
			Service:   serviceName,
			Operation: "enable_and_start",
			Success:   false,
			Duration:  time.Since(start),
			Error:     fmt.Sprintf("enabled but failed to start: %v", err),
			Output:    enableOp.Output,
			Timestamp: time.Now(),
		}, err
	}

	return &ServiceOperation{
		Service:   serviceName,
		Operation: "enable_and_start",
		Success:   true,
		Duration:  time.Since(start),
		Output:    fmt.Sprintf("Enable: %s\nStart: %s", enableOp.Output, startOp.Output),
		Timestamp: time.Now(),
	}, nil
}

// DisableWireGuardInterface stops and disables a WireGuard interface service
func (sm *ServiceManager) DisableWireGuardInterface(ctx context.Context, interfaceName string) (*ServiceOperation, error) {
	if interfaceName == "" {
		return nil, fmt.Errorf("interface name cannot be empty")
	}

	serviceName := fmt.Sprintf("wg-quick@%s", interfaceName)
	start := time.Now()

	// Stop the service first
	stopOp, err := sm.StopService(ctx, serviceName)
	if err != nil {
		// Continue with disable even if stop fails
		fmt.Printf("Warning: Failed to stop service %s: %v\n", serviceName, err)
	}

	// Disable the service
	disableOp, err := sm.DisableService(ctx, serviceName)
	if err != nil {
		return &ServiceOperation{
			Service:   serviceName,
			Operation: "stop_and_disable",
			Success:   false,
			Duration:  time.Since(start),
			Error:     fmt.Sprintf("stopped but failed to disable: %v", err),
			Output:    stopOp.Output,
			Timestamp: time.Now(),
		}, err
	}

	output := fmt.Sprintf("Stop: %s\nDisable: %s", stopOp.Output, disableOp.Output)
	return &ServiceOperation{
		Service:   serviceName,
		Operation: "stop_and_disable",
		Success:   true,
		Duration:  time.Since(start),
		Output:    output,
		Timestamp: time.Now(),
	}, nil
}

// GetWireGuardServiceStatus gets the status of a WireGuard interface service
func (sm *ServiceManager) GetWireGuardServiceStatus(ctx context.Context, interfaceName string) (*ServiceInfo, error) {
	serviceName := fmt.Sprintf("wg-quick@%s", interfaceName)
	return sm.GetServiceStatus(ctx, serviceName)
}

// ListWireGuardServices lists all WireGuard services
func (sm *ServiceManager) ListWireGuardServices(ctx context.Context) ([]*ServiceInfo, error) {
	cmd := exec.CommandContext(ctx, "systemctl", "list-units", "--type=service", "wg-quick@*", "--no-page")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to list WireGuard services: %w", err)
	}

	services, err := sm.parseServiceList(string(output))
	if err != nil {
		return nil, fmt.Errorf("failed to parse service list: %w", err)
	}

	// Filter for WireGuard services only
	var wgServices []*ServiceInfo
	for _, service := range services {
		if strings.HasPrefix(service.Name, "wg-quick@") {
			wgServices = append(wgServices, service)
		}
	}

	return wgServices, nil
}

// CreateWireGuardServiceOverride creates a systemd service override for WireGuard
func (sm *ServiceManager) CreateWireGuardServiceOverride(interfaceName string, config *WireGuardServiceConfig) error {
	if config == nil {
		config = &WireGuardServiceConfig{
			InterfaceName: interfaceName,
			Description:   fmt.Sprintf("WireGuard VPN tunnel for %s", interfaceName),
			WantedBy:      "multi-user.target",
			After:         "network-online.target",
			Restart:       "on-failure",
			RestartSec:    5,
		}
	}

	// Create systemd override directory
	overrideDir := fmt.Sprintf("/etc/systemd/system/wg-quick@%s.service.d", interfaceName)
	// Systemd override directory - owner + group access
	if err := os.MkdirAll(overrideDir, 0750); err != nil {
		return fmt.Errorf("failed to create override directory: %w", err)
	}

	// Create override file
	overrideFile := filepath.Join(overrideDir, "override.conf")
	content := fmt.Sprintf(`[Unit]
Description=%s
After=%s

[Service]
Restart=%s
RestartSec=%d

[Install]
WantedBy=%s
`, config.Description, config.After, config.Restart, config.RestartSec, config.WantedBy)

	// Systemd override configuration - owner only for security
	if err := os.WriteFile(overrideFile, []byte(content), 0600); err != nil {
		return fmt.Errorf("failed to create override file: %w", err)
	}

	return nil
}

// RemoveWireGuardServiceOverride removes a systemd service override
func (sm *ServiceManager) RemoveWireGuardServiceOverride(interfaceName string) error {
	overrideDir := fmt.Sprintf("/etc/systemd/system/wg-quick@%s.service.d", interfaceName)

	if err := os.RemoveAll(overrideDir); err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("failed to remove override directory: %w", err)
		}
	}

	return nil
}

package systemd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// WireGuardIntegration provides integration between WireGuard and systemd
type WireGuardIntegration struct {
	serviceManager *ServiceManager
	configDir      string
}

// InterfaceServiceStatus represents the complete status of a WireGuard interface service
type InterfaceServiceStatus struct {
	InterfaceName    string            `json:"interface_name"`
	ServiceName      string            `json:"service_name"`
	ConfigExists     bool              `json:"config_exists"`
	ConfigPath       string            `json:"config_path"`
	ServiceInfo      *ServiceInfo      `json:"service_info"`
	IsEnabled        bool              `json:"is_enabled"`
	IsActive         bool              `json:"is_active"`
	LastOperation    *ServiceOperation `json:"last_operation,omitempty"`
	HealthStatus     string            `json:"health_status"`
	ErrorDetails     string            `json:"error_details,omitempty"`
	InterfaceExists  bool              `json:"interface_exists"`
	NetworkNamespace string            `json:"network_namespace,omitempty"`
}

// WireGuardDeployment represents a complete WireGuard interface deployment
type WireGuardDeployment struct {
	InterfaceName string                  `json:"interface_name"`
	ConfigPath    string                  `json:"config_path"`
	ServiceConfig *WireGuardServiceConfig `json:"service_config"`
	Operations    []*ServiceOperation     `json:"operations"`
	Status        *InterfaceServiceStatus `json:"status"`
	StartTime     time.Time               `json:"start_time"`
	EndTime       time.Time               `json:"end_time"`
	Success       bool                    `json:"success"`
	ErrorMessage  string                  `json:"error_message,omitempty"`
}

// NewWireGuardIntegration creates a new WireGuard systemd integration
func NewWireGuardIntegration(configDir string) *WireGuardIntegration {
	if configDir == "" {
		configDir = "/etc/wireguard"
	}

	return &WireGuardIntegration{
		serviceManager: NewServiceManager(),
		configDir:      configDir,
	}
}

// DeployInterface deploys a complete WireGuard interface with systemd integration
func (wg *WireGuardIntegration) DeployInterface(ctx context.Context, interfaceName string, configContent string, serviceConfig *WireGuardServiceConfig) (*WireGuardDeployment, error) {
	deployment := &WireGuardDeployment{
		InterfaceName: interfaceName,
		ServiceConfig: serviceConfig,
		Operations:    make([]*ServiceOperation, 0),
		StartTime:     time.Now(),
	}

	// Validate interface name
	if !isValidInterfaceName(interfaceName) {
		deployment.Success = false
		deployment.ErrorMessage = "invalid interface name"
		deployment.EndTime = time.Now()
		return deployment, fmt.Errorf("invalid interface name: %s", interfaceName)
	}

	// Ensure configuration directory exists
	if err := os.MkdirAll(wg.configDir, 0700); err != nil {
		deployment.Success = false
		deployment.ErrorMessage = fmt.Sprintf("failed to create config directory: %v", err)
		deployment.EndTime = time.Now()
		return deployment, fmt.Errorf("failed to create config directory: %w", err)
	}

	// Write configuration file
	configPath := filepath.Join(wg.configDir, fmt.Sprintf("%s.conf", interfaceName))
	deployment.ConfigPath = configPath

	if err := os.WriteFile(configPath, []byte(configContent), 0600); err != nil {
		deployment.Success = false
		deployment.ErrorMessage = fmt.Sprintf("failed to write config file: %v", err)
		deployment.EndTime = time.Now()
		return deployment, fmt.Errorf("failed to write config file: %w", err)
	}

	// Create service override if provided
	if serviceConfig != nil {
		if err := wg.serviceManager.CreateWireGuardServiceOverride(interfaceName, serviceConfig); err != nil {
			deployment.ErrorMessage = fmt.Sprintf("failed to create service override: %v", err)
			// Continue deployment even if override creation fails
			fmt.Printf("Warning: Failed to create service override: %v\n", err)
		}
	}

	// Reload systemd daemon
	reloadOp, err := wg.serviceManager.ReloadSystemdDaemon(ctx)
	deployment.Operations = append(deployment.Operations, reloadOp)
	if err != nil {
		deployment.Success = false
		deployment.ErrorMessage = fmt.Sprintf("failed to reload systemd daemon: %v", err)
		deployment.EndTime = time.Now()
		return deployment, fmt.Errorf("failed to reload systemd daemon: %w", err)
	}

	// Enable and start the service
	enableStartOp, err := wg.serviceManager.EnableWireGuardInterface(ctx, interfaceName)
	deployment.Operations = append(deployment.Operations, enableStartOp)
	if err != nil {
		deployment.Success = false
		deployment.ErrorMessage = fmt.Sprintf("failed to enable and start service: %v", err)
		deployment.EndTime = time.Now()
		return deployment, fmt.Errorf("failed to enable and start service: %w", err)
	}

	// Get final status
	status, err := wg.GetInterfaceServiceStatus(ctx, interfaceName)
	if err != nil {
		deployment.Success = false
		deployment.ErrorMessage = fmt.Sprintf("deployment completed but failed to get status: %v", err)
		deployment.EndTime = time.Now()
		return deployment, fmt.Errorf("deployment completed but failed to get status: %w", err)
	}

	deployment.Status = status
	deployment.Success = status.IsActive && status.IsEnabled
	deployment.EndTime = time.Now()

	return deployment, nil
}

// UndeployInterface completely removes a WireGuard interface and its service
func (wg *WireGuardIntegration) UndeployInterface(ctx context.Context, interfaceName string) (*WireGuardDeployment, error) {
	deployment := &WireGuardDeployment{
		InterfaceName: interfaceName,
		Operations:    make([]*ServiceOperation, 0),
		StartTime:     time.Now(),
	}

	// Stop and disable the service
	disableStopOp, err := wg.serviceManager.DisableWireGuardInterface(ctx, interfaceName)
	deployment.Operations = append(deployment.Operations, disableStopOp)
	if err != nil {
		fmt.Printf("Warning: Failed to disable and stop service: %v\n", err)
	}

	// Remove service override
	if err := wg.serviceManager.RemoveWireGuardServiceOverride(interfaceName); err != nil {
		fmt.Printf("Warning: Failed to remove service override: %v\n", err)
	}

	// Remove configuration file
	configPath := filepath.Join(wg.configDir, fmt.Sprintf("%s.conf", interfaceName))
	deployment.ConfigPath = configPath

	if err := os.Remove(configPath); err != nil {
		if !os.IsNotExist(err) {
			deployment.ErrorMessage = fmt.Sprintf("failed to remove config file: %v", err)
			fmt.Printf("Warning: Failed to remove config file: %v\n", err)
		}
	}

	// Reload systemd daemon
	reloadOp, err := wg.serviceManager.ReloadSystemdDaemon(ctx)
	deployment.Operations = append(deployment.Operations, reloadOp)
	if err != nil {
		fmt.Printf("Warning: Failed to reload systemd daemon: %v\n", err)
	}

	deployment.Success = true
	deployment.EndTime = time.Now()

	return deployment, nil
}

// GetInterfaceServiceStatus gets the complete status of a WireGuard interface service
func (wg *WireGuardIntegration) GetInterfaceServiceStatus(ctx context.Context, interfaceName string) (*InterfaceServiceStatus, error) {
	serviceName := fmt.Sprintf("wg-quick@%s", interfaceName)
	configPath := filepath.Join(wg.configDir, fmt.Sprintf("%s.conf", interfaceName))

	status := &InterfaceServiceStatus{
		InterfaceName: interfaceName,
		ServiceName:   serviceName,
		ConfigPath:    configPath,
		HealthStatus:  "unknown",
	}

	// Check if config exists
	if _, err := os.Stat(configPath); err == nil {
		status.ConfigExists = true
	}

	// Get service info
	serviceInfo, err := wg.serviceManager.GetServiceStatus(ctx, serviceName)
	if err != nil {
		status.ErrorDetails = err.Error()
		status.HealthStatus = "error"
		return status, nil
	}
	status.ServiceInfo = serviceInfo

	// Check if service is enabled
	enabled, err := wg.serviceManager.IsServiceEnabled(ctx, serviceName)
	if err != nil {
		status.ErrorDetails = fmt.Sprintf("failed to check enabled status: %v", err)
	} else {
		status.IsEnabled = enabled
	}

	// Check if service is active
	active, err := wg.serviceManager.IsServiceActive(ctx, serviceName)
	if err != nil {
		status.ErrorDetails = fmt.Sprintf("failed to check active status: %v", err)
	} else {
		status.IsActive = active
	}

	// Check if network interface exists
	status.InterfaceExists = wg.checkNetworkInterface(interfaceName)

	// Determine health status
	status.HealthStatus = wg.determineHealthStatus(status)

	return status, nil
}

// ListAllInterfaceServices lists all WireGuard interface services
func (wg *WireGuardIntegration) ListAllInterfaceServices(ctx context.Context) ([]*InterfaceServiceStatus, error) {
	var allStatuses []*InterfaceServiceStatus

	// Get services from systemd
	services, err := wg.serviceManager.ListWireGuardServices(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list services: %w", err)
	}

	// Get status for each service
	for _, service := range services {
		// Extract interface name from service name
		if !strings.HasPrefix(service.Name, "wg-quick@") {
			continue
		}

		interfaceName := strings.TrimPrefix(service.Name, "wg-quick@")
		if strings.HasSuffix(interfaceName, ".service") {
			interfaceName = strings.TrimSuffix(interfaceName, ".service")
		}

		status, err := wg.GetInterfaceServiceStatus(ctx, interfaceName)
		if err != nil {
			// Create a basic status with error info
			status = &InterfaceServiceStatus{
				InterfaceName: interfaceName,
				ServiceName:   service.Name,
				HealthStatus:  "error",
				ErrorDetails:  err.Error(),
			}
		}

		allStatuses = append(allStatuses, status)
	}

	// Also check for config files without services
	configFiles, err := wg.getConfigFiles()
	if err == nil {
		for _, configFile := range configFiles {
			interfaceName := strings.TrimSuffix(filepath.Base(configFile), ".conf")

			// Check if we already have this interface
			found := false
			for _, status := range allStatuses {
				if status.InterfaceName == interfaceName {
					found = true
					break
				}
			}

			if !found {
				status, err := wg.GetInterfaceServiceStatus(ctx, interfaceName)
				if err == nil {
					allStatuses = append(allStatuses, status)
				}
			}
		}
	}

	return allStatuses, nil
}

// RestartInterface restarts a WireGuard interface service
func (wg *WireGuardIntegration) RestartInterface(ctx context.Context, interfaceName string) (*ServiceOperation, error) {
	serviceName := fmt.Sprintf("wg-quick@%s", interfaceName)
	return wg.serviceManager.RestartService(ctx, serviceName)
}

// GetInterfaceLogs gets the systemd journal logs for a WireGuard interface
func (wg *WireGuardIntegration) GetInterfaceLogs(ctx context.Context, interfaceName string, lines int) ([]string, error) {
	serviceName := fmt.Sprintf("wg-quick@%s", interfaceName)
	return wg.serviceManager.GetServiceJournalLogs(ctx, serviceName, lines)
}

// UpdateInterfaceConfig updates the configuration file for a WireGuard interface
func (wg *WireGuardIntegration) UpdateInterfaceConfig(ctx context.Context, interfaceName string, configContent string, restart bool) error {
	configPath := filepath.Join(wg.configDir, fmt.Sprintf("%s.conf", interfaceName))

	// Write new configuration
	if err := os.WriteFile(configPath, []byte(configContent), 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	// Restart service if requested
	if restart {
		_, err := wg.RestartInterface(ctx, interfaceName)
		if err != nil {
			return fmt.Errorf("failed to restart interface after config update: %w", err)
		}
	}

	return nil
}

// ValidateInterfaceConfig validates a WireGuard configuration before deployment
func (wg *WireGuardIntegration) ValidateInterfaceConfig(configContent string) error {
	// Basic validation - check for required sections
	if !strings.Contains(configContent, "[Interface]") {
		return fmt.Errorf("configuration missing [Interface] section")
	}

	// Check for required Interface fields
	interfaceSection := wg.extractSection(configContent, "Interface")
	if interfaceSection == "" {
		return fmt.Errorf("empty [Interface] section")
	}

	// Check for PrivateKey
	if !strings.Contains(interfaceSection, "PrivateKey") {
		return fmt.Errorf("configuration missing PrivateKey in [Interface] section")
	}

	// Additional validation can be added here
	return nil
}

// GetServiceManager returns the underlying service manager
func (wg *WireGuardIntegration) GetServiceManager() *ServiceManager {
	return wg.serviceManager
}

// checkNetworkInterface checks if a network interface exists
func (wg *WireGuardIntegration) checkNetworkInterface(interfaceName string) bool {
	interfacePath := fmt.Sprintf("/sys/class/net/%s", interfaceName)
	_, err := os.Stat(interfacePath)
	return err == nil
}

// determineHealthStatus determines the overall health status
func (wg *WireGuardIntegration) determineHealthStatus(status *InterfaceServiceStatus) string {
	if status.ErrorDetails != "" {
		return "error"
	}

	if !status.ConfigExists {
		return "config_missing"
	}

	if status.ServiceInfo == nil {
		return "service_unknown"
	}

	if !status.IsEnabled {
		return "disabled"
	}

	if !status.IsActive {
		return "inactive"
	}

	if !status.InterfaceExists {
		return "interface_missing"
	}

	return "healthy"
}

// getConfigFiles gets list of all WireGuard config files
func (wg *WireGuardIntegration) getConfigFiles() ([]string, error) {
	pattern := filepath.Join(wg.configDir, "*.conf")
	return filepath.Glob(pattern)
}

// extractSection extracts a specific section from WireGuard config
func (wg *WireGuardIntegration) extractSection(config, sectionName string) string {
	lines := strings.Split(config, "\n")
	var sectionLines []string
	inSection := false

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Check for section header
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			if inSection {
				break // End of current section
			}
			if line == fmt.Sprintf("[%s]", sectionName) {
				inSection = true
				continue
			}
		}

		if inSection && line != "" && !strings.HasPrefix(line, "#") {
			sectionLines = append(sectionLines, line)
		}
	}

	return strings.Join(sectionLines, "\n")
}

// isValidInterfaceName validates a WireGuard interface name
func isValidInterfaceName(name string) bool {
	if len(name) == 0 || len(name) > 15 {
		return false
	}

	// Interface name should contain only alphanumeric characters and hyphens
	for _, char := range name {
		if !((char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '-' || char == '_') {
			return false
		}
	}

	return true
}

// GetStats returns WireGuard integration statistics
func (wg *WireGuardIntegration) GetStats() map[string]interface{} {
	managerStats := wg.serviceManager.GetStats()

	stats := map[string]interface{}{
		"config_directory": wg.configDir,
		"service_manager":  managerStats,
	}

	// Count config files
	configFiles, err := wg.getConfigFiles()
	if err == nil {
		stats["config_files"] = len(configFiles)
	}

	return stats
}

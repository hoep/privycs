package systemd

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ServiceManager manages systemd services for WireGuard interfaces
type ServiceManager struct {
	serviceTimeout time.Duration
	mutex          sync.RWMutex
	services       map[string]*ServiceInfo
}

// ServiceInfo represents information about a systemd service
type ServiceInfo struct {
	Name         string            `json:"name"`
	Unit         string            `json:"unit"`
	LoadState    string            `json:"load_state"`
	ActiveState  string            `json:"active_state"`
	SubState     string            `json:"sub_state"`
	Description  string            `json:"description"`
	ExecMainPID  int               `json:"exec_main_pid"`
	MainPID      int               `json:"main_pid"`
	LoadedTime   time.Time         `json:"loaded_time"`
	ActiveTime   time.Time         `json:"active_time"`
	InactiveTime time.Time         `json:"inactive_time"`
	Properties   map[string]string `json:"properties"`
}

// ServiceOperation represents a service operation result
type ServiceOperation struct {
	Service   string        `json:"service"`
	Operation string        `json:"operation"`
	Success   bool          `json:"success"`
	Duration  time.Duration `json:"duration"`
	Error     string        `json:"error,omitempty"`
	Output    string        `json:"output,omitempty"`
	Timestamp time.Time     `json:"timestamp"`
}

// WireGuardServiceConfig represents WireGuard service configuration
type WireGuardServiceConfig struct {
	InterfaceName string `json:"interface_name"`
	ConfigPath    string `json:"config_path"`
	Description   string `json:"description"`
	WantedBy      string `json:"wanted_by"`
	After         string `json:"after"`
	Restart       string `json:"restart"`
	RestartSec    int    `json:"restart_sec"`
}

// NewServiceManager creates a new systemd service manager
func NewServiceManager() *ServiceManager {
	return &ServiceManager{
		serviceTimeout: 30 * time.Second,
		services:       make(map[string]*ServiceInfo),
	}
}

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

// EnableService enables a systemd service
func (sm *ServiceManager) EnableService(ctx context.Context, serviceName string) (*ServiceOperation, error) {
	start := time.Now()

	cmd := exec.CommandContext(ctx, "systemctl", "enable", serviceName)
	output, err := cmd.CombinedOutput()

	op := &ServiceOperation{
		Service:   serviceName,
		Operation: "enable",
		Success:   err == nil,
		Duration:  time.Since(start),
		Output:    string(output),
		Timestamp: time.Now(),
	}

	if err != nil {
		op.Error = err.Error()
		return op, err
	}

	return op, nil
}

// DisableService disables a systemd service
func (sm *ServiceManager) DisableService(ctx context.Context, serviceName string) (*ServiceOperation, error) {
	start := time.Now()

	cmd := exec.CommandContext(ctx, "systemctl", "disable", serviceName)
	output, err := cmd.CombinedOutput()

	op := &ServiceOperation{
		Service:   serviceName,
		Operation: "disable",
		Success:   err == nil,
		Duration:  time.Since(start),
		Output:    string(output),
		Timestamp: time.Now(),
	}

	if err != nil {
		op.Error = err.Error()
		return op, err
	}

	return op, nil
}

// StartService starts a systemd service
func (sm *ServiceManager) StartService(ctx context.Context, serviceName string) (*ServiceOperation, error) {
	start := time.Now()

	cmd := exec.CommandContext(ctx, "systemctl", "start", serviceName)
	output, err := cmd.CombinedOutput()

	op := &ServiceOperation{
		Service:   serviceName,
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

	// Update service cache
	sm.updateServiceCache(serviceName)

	return op, nil
}

// StopService stops a systemd service
func (sm *ServiceManager) StopService(ctx context.Context, serviceName string) (*ServiceOperation, error) {
	start := time.Now()

	cmd := exec.CommandContext(ctx, "systemctl", "stop", serviceName)
	output, err := cmd.CombinedOutput()

	op := &ServiceOperation{
		Service:   serviceName,
		Operation: "stop",
		Success:   err == nil,
		Duration:  time.Since(start),
		Output:    string(output),
		Timestamp: time.Now(),
	}

	if err != nil {
		op.Error = err.Error()
		return op, err
	}

	// Update service cache
	sm.updateServiceCache(serviceName)

	return op, nil
}

// RestartService restarts a systemd service
func (sm *ServiceManager) RestartService(ctx context.Context, serviceName string) (*ServiceOperation, error) {
	start := time.Now()

	cmd := exec.CommandContext(ctx, "systemctl", "restart", serviceName)
	output, err := cmd.CombinedOutput()

	op := &ServiceOperation{
		Service:   serviceName,
		Operation: "restart",
		Success:   err == nil,
		Duration:  time.Since(start),
		Output:    string(output),
		Timestamp: time.Now(),
	}

	if err != nil {
		op.Error = err.Error()
		return op, err
	}

	// Update service cache
	sm.updateServiceCache(serviceName)

	return op, nil
}

// ReloadService reloads a systemd service configuration
func (sm *ServiceManager) ReloadService(ctx context.Context, serviceName string) (*ServiceOperation, error) {
	start := time.Now()

	cmd := exec.CommandContext(ctx, "systemctl", "reload", serviceName)
	output, err := cmd.CombinedOutput()

	op := &ServiceOperation{
		Service:   serviceName,
		Operation: "reload",
		Success:   err == nil,
		Duration:  time.Since(start),
		Output:    string(output),
		Timestamp: time.Now(),
	}

	if err != nil {
		op.Error = err.Error()
		return op, err
	}

	return op, nil
}

// GetServiceStatus gets the status of a systemd service
func (sm *ServiceManager) GetServiceStatus(ctx context.Context, serviceName string) (*ServiceInfo, error) {
	// Check cache first
	if service := sm.getCachedService(serviceName); service != nil {
		// Refresh if older than 30 seconds
		if time.Since(service.ActiveTime) < 30*time.Second {
			return service, nil
		}
	}

	cmd := exec.CommandContext(ctx, "systemctl", "show", serviceName, "--no-page")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to get service status: %w", err)
	}

	service, err := sm.parseServiceShow(serviceName, string(output))
	if err != nil {
		return nil, fmt.Errorf("failed to parse service status: %w", err)
	}

	// Update cache
	sm.updateServiceInCache(serviceName, service)

	return service, nil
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

// IsServiceEnabled checks if a service is enabled
func (sm *ServiceManager) IsServiceEnabled(ctx context.Context, serviceName string) (bool, error) {
	cmd := exec.CommandContext(ctx, "systemctl", "is-enabled", serviceName)
	output, err := cmd.CombinedOutput()

	if err != nil {
		// is-enabled returns non-zero for disabled services
		outputStr := strings.TrimSpace(string(output))
		if outputStr == "disabled" || outputStr == "masked" {
			return false, nil
		}
		return false, fmt.Errorf("failed to check service enabled status: %w", err)
	}

	outputStr := strings.TrimSpace(string(output))
	return outputStr == "enabled" || outputStr == "static", nil
}

// IsServiceActive checks if a service is active
func (sm *ServiceManager) IsServiceActive(ctx context.Context, serviceName string) (bool, error) {
	cmd := exec.CommandContext(ctx, "systemctl", "is-active", serviceName)
	output, err := cmd.CombinedOutput()

	if err != nil {
		// is-active returns non-zero for inactive services
		outputStr := strings.TrimSpace(string(output))
		if outputStr == "inactive" || outputStr == "failed" {
			return false, nil
		}
		return false, fmt.Errorf("failed to check service active status: %w", err)
	}

	outputStr := strings.TrimSpace(string(output))
	return outputStr == "active", nil
}

// ReloadSystemdDaemon reloads the systemd daemon configuration
func (sm *ServiceManager) ReloadSystemdDaemon(ctx context.Context) (*ServiceOperation, error) {
	start := time.Now()

	cmd := exec.CommandContext(ctx, "systemctl", "daemon-reload")
	output, err := cmd.CombinedOutput()

	op := &ServiceOperation{
		Service:   "systemd",
		Operation: "daemon-reload",
		Success:   err == nil,
		Duration:  time.Since(start),
		Output:    string(output),
		Timestamp: time.Now(),
	}

	if err != nil {
		op.Error = err.Error()
		return op, err
	}

	return op, nil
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
	if err := os.MkdirAll(overrideDir, 0755); err != nil {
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

	if err := os.WriteFile(overrideFile, []byte(content), 0644); err != nil {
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

// GetServiceJournalLogs gets the journal logs for a service
func (sm *ServiceManager) GetServiceJournalLogs(ctx context.Context, serviceName string, lines int) ([]string, error) {
	args := []string{"journalctl", "-u", serviceName, "--no-page"}
	if lines > 0 {
		args = append(args, "-n", strconv.Itoa(lines))
	}

	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to get journal logs: %w", err)
	}

	var logs []string
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		logs = append(logs, scanner.Text())
	}

	return logs, nil
}

// parseServiceShow parses systemctl show output
func (sm *ServiceManager) parseServiceShow(serviceName, output string) (*ServiceInfo, error) {
	service := &ServiceInfo{
		Name:       serviceName,
		Properties: make(map[string]string),
	}

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		service.Properties[key] = value

		// Parse key fields
		switch key {
		case "Id":
			service.Unit = value
		case "LoadState":
			service.LoadState = value
		case "ActiveState":
			service.ActiveState = value
		case "SubState":
			service.SubState = value
		case "Description":
			service.Description = value
		case "ExecMainPID":
			if pid, err := strconv.Atoi(value); err == nil {
				service.ExecMainPID = pid
			}
		case "MainPID":
			if pid, err := strconv.Atoi(value); err == nil {
				service.MainPID = pid
			}
		case "ActiveEnterTimestamp":
			if t, err := time.Parse("Mon 2006-01-02 15:04:05 MST", value); err == nil {
				service.ActiveTime = t
			}
		case "InactiveEnterTimestamp":
			if t, err := time.Parse("Mon 2006-01-02 15:04:05 MST", value); err == nil {
				service.InactiveTime = t
			}
		}
	}

	return service, nil
}

// parseServiceList parses systemctl list-units output
func (sm *ServiceManager) parseServiceList(output string) ([]*ServiceInfo, error) {
	var services []*ServiceInfo

	// Skip header lines
	lines := strings.Split(output, "\n")
	var dataLines []string
	headerFound := false

	for _, line := range lines {
		if strings.Contains(line, "UNIT") && strings.Contains(line, "LOAD") {
			headerFound = true
			continue
		}
		if headerFound && strings.TrimSpace(line) != "" {
			if strings.Contains(line, "LOAD") || strings.Contains(line, "listed.") {
				break
			}
			dataLines = append(dataLines, line)
		}
	}

	// Parse service lines using regex - handle bullet points
	serviceRegex := regexp.MustCompile(`^\s*[●\*]?\s*(\S+)\s+(\S+)\s+(\S+)\s+(\S+)\s+(.+)$`)

	for _, line := range dataLines {
		matches := serviceRegex.FindStringSubmatch(line)
		if len(matches) == 6 {
			service := &ServiceInfo{
				Unit:        matches[1],
				Name:        matches[1],
				LoadState:   matches[2],
				ActiveState: matches[3],
				SubState:    matches[4],
				Description: matches[5],
				Properties:  make(map[string]string),
			}
			services = append(services, service)
		}
	}

	return services, nil
}

// getCachedService gets a service from the cache
func (sm *ServiceManager) getCachedService(serviceName string) *ServiceInfo {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	return sm.services[serviceName]
}

// updateServiceInCache updates a service in the cache
func (sm *ServiceManager) updateServiceInCache(serviceName string, service *ServiceInfo) {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	sm.services[serviceName] = service
}

// updateServiceCache updates the service cache by getting fresh status
func (sm *ServiceManager) updateServiceCache(serviceName string) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		service, err := sm.GetServiceStatus(ctx, serviceName)
		if err == nil {
			sm.updateServiceInCache(serviceName, service)
		}
	}()
}

// GetStats returns service manager statistics
func (sm *ServiceManager) GetStats() map[string]interface{} {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	return map[string]interface{}{
		"cached_services": len(sm.services),
		"service_timeout": sm.serviceTimeout.String(),
	}
}

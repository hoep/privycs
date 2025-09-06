package system

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// ServiceManager handles systemd service operations for VPN interfaces
type ServiceManager struct {
	commandExecutor CommandExecutor
	validator       *ServiceValidator
}

// ServiceValidator validates systemd requirements
type ServiceValidator struct{}

// ServiceStatus represents the status of a systemd service
type ServiceStatus struct {
	Name        string    `json:"name"`
	Active      bool      `json:"active"`
	Enabled     bool      `json:"enabled"`
	Failed      bool      `json:"failed"`
	Since       time.Time `json:"since,omitempty"`
	MainPID     int       `json:"main_pid,omitempty"`
	LoadState   string    `json:"load_state"`
	ActiveState string    `json:"active_state"`
	SubState    string    `json:"sub_state"`
}

// NewServiceManager creates a new service manager
func NewServiceManager() *ServiceManager {
	return &ServiceManager{
		commandExecutor: &DefaultCommandExecutor{},
		validator:       &ServiceValidator{},
	}
}

// EnableInterfaceService enables systemd service for a VPN interface
func (m *ServiceManager) EnableInterfaceService(ctx context.Context, iface *entities.VPNInterface) error {
	if !m.isSystemdAvailable(ctx) {
		return fmt.Errorf("systemd not available on this system")
	}

	if err := m.validator.ValidateServiceRequirements(ctx); err != nil {
		return fmt.Errorf("service validation failed: %w", err)
	}

	serviceName := m.getServiceName(iface)

	switch iface.Type {
	case entities.VPNTypeWireGuard:
		return m.enableWireGuardService(ctx, serviceName)
	case entities.VPNTypeOpenVPN:
		return m.enableOpenVPNService(ctx, iface, serviceName)
	case entities.VPNTypeIPSec:
		return m.enableIPSecService(ctx, iface, serviceName)
	default:
		return fmt.Errorf("unsupported VPN type for service management: %s", iface.Type)
	}
}

// DisableInterfaceService disables systemd service for a VPN interface
func (m *ServiceManager) DisableInterfaceService(ctx context.Context, iface *entities.VPNInterface) error {
	if !m.isSystemdAvailable(ctx) {
		return nil // Not an error if systemd is not available
	}

	serviceName := m.getServiceName(iface)

	// Stop the service
	if err := m.stopService(ctx, serviceName); err != nil {
		// Log but don't fail - service might not be running
	}

	// Disable the service
	if err := m.disableService(ctx, serviceName); err != nil {
		// Log but don't fail - service might not be enabled
	}

	return nil
}

// StartInterfaceService starts systemd service for a VPN interface
func (m *ServiceManager) StartInterfaceService(ctx context.Context, iface *entities.VPNInterface) error {
	if !m.isSystemdAvailable(ctx) {
		return fmt.Errorf("systemd not available on this system")
	}

	serviceName := m.getServiceName(iface)
	return m.startService(ctx, serviceName)
}

// StopInterfaceService stops systemd service for a VPN interface
func (m *ServiceManager) StopInterfaceService(ctx context.Context, iface *entities.VPNInterface) error {
	if !m.isSystemdAvailable(ctx) {
		return nil // Not an error if systemd is not available
	}

	serviceName := m.getServiceName(iface)
	return m.stopService(ctx, serviceName)
}

// RestartInterfaceService restarts systemd service for a VPN interface
func (m *ServiceManager) RestartInterfaceService(ctx context.Context, iface *entities.VPNInterface) error {
	if !m.isSystemdAvailable(ctx) {
		return fmt.Errorf("systemd not available on this system")
	}

	serviceName := m.getServiceName(iface)
	return m.restartService(ctx, serviceName)
}

// GetServiceStatus gets the status of a VPN interface service
func (m *ServiceManager) GetServiceStatus(ctx context.Context, iface *entities.VPNInterface) (*ServiceStatus, error) {
	if !m.isSystemdAvailable(ctx) {
		return nil, fmt.Errorf("systemd not available on this system")
	}

	serviceName := m.getServiceName(iface)
	return m.getServiceStatus(ctx, serviceName)
}

// IsServiceActive checks if a VPN interface service is active
func (m *ServiceManager) IsServiceActive(ctx context.Context, iface *entities.VPNInterface) (bool, error) {
	status, err := m.GetServiceStatus(ctx, iface)
	if err != nil {
		return false, err
	}
	return status.Active, nil
}

// IsServiceEnabled checks if a VPN interface service is enabled
func (m *ServiceManager) IsServiceEnabled(ctx context.Context, iface *entities.VPNInterface) (bool, error) {
	status, err := m.GetServiceStatus(ctx, iface)
	if err != nil {
		return false, err
	}
	return status.Enabled, nil
}

// getServiceName returns the systemd service name for an interface
func (m *ServiceManager) getServiceName(iface *entities.VPNInterface) string {
	switch iface.Type {
	case entities.VPNTypeWireGuard:
		return fmt.Sprintf("wg-quick@%s", iface.Name)
	case entities.VPNTypeOpenVPN:
		return fmt.Sprintf("openvpn@%s", iface.Name)
	case entities.VPNTypeIPSec:
		return "strongswan" // strongSwan typically uses a single service
	default:
		return fmt.Sprintf("vpn-%s", iface.Name)
	}
}

// enableWireGuardService enables WireGuard service
func (m *ServiceManager) enableWireGuardService(ctx context.Context, serviceName string) error {
	// WireGuard uses wg-quick@ template service
	if err := m.enableService(ctx, serviceName); err != nil {
		return fmt.Errorf("failed to enable WireGuard service: %w", err)
	}
	return nil
}

// enableOpenVPNService enables OpenVPN service
func (m *ServiceManager) enableOpenVPNService(ctx context.Context, iface *entities.VPNInterface, serviceName string) error {
	// OpenVPN might need custom service file
	configPath := fmt.Sprintf("/etc/openvpn/server/%s.conf", iface.Name)

	// Check if config exists
	if _, err := m.commandExecutor.Execute(ctx, "test", "-f", configPath); err != nil {
		return fmt.Errorf("OpenVPN config not found at %s", configPath)
	}

	if err := m.enableService(ctx, serviceName); err != nil {
		return fmt.Errorf("failed to enable OpenVPN service: %w", err)
	}

	return nil
}

// enableIPSecService enables IPSec service
func (m *ServiceManager) enableIPSecService(ctx context.Context, iface *entities.VPNInterface, serviceName string) error {
	// strongSwan typically uses a single service
	if err := m.enableService(ctx, "strongswan"); err != nil {
		return fmt.Errorf("failed to enable strongSwan service: %w", err)
	}
	return nil
}

// enableService enables a systemd service
func (m *ServiceManager) enableService(ctx context.Context, serviceName string) error {
	_, err := m.commandExecutor.Execute(ctx, "systemctl", "enable", serviceName)
	return err
}

// disableService disables a systemd service
func (m *ServiceManager) disableService(ctx context.Context, serviceName string) error {
	_, err := m.commandExecutor.Execute(ctx, "systemctl", "disable", serviceName)
	return err
}

// startService starts a systemd service
func (m *ServiceManager) startService(ctx context.Context, serviceName string) error {
	_, err := m.commandExecutor.Execute(ctx, "systemctl", "start", serviceName)
	return err
}

// stopService stops a systemd service
func (m *ServiceManager) stopService(ctx context.Context, serviceName string) error {
	_, err := m.commandExecutor.Execute(ctx, "systemctl", "stop", serviceName)
	return err
}

// restartService restarts a systemd service
func (m *ServiceManager) restartService(ctx context.Context, serviceName string) error {
	_, err := m.commandExecutor.Execute(ctx, "systemctl", "restart", serviceName)
	return err
}

// getServiceStatus gets the status of a systemd service
func (m *ServiceManager) getServiceStatus(ctx context.Context, serviceName string) (*ServiceStatus, error) {
	output, err := m.commandExecutor.Execute(ctx, "systemctl", "show", serviceName, "--no-page")
	if err != nil {
		return nil, fmt.Errorf("failed to get service status: %w", err)
	}

	status := &ServiceStatus{
		Name: serviceName,
	}

	// Parse systemctl show output
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch key {
		case "LoadState":
			status.LoadState = value
		case "ActiveState":
			status.ActiveState = value
			status.Active = (value == "active")
		case "SubState":
			status.SubState = value
		case "UnitFileState":
			status.Enabled = (value == "enabled")
		case "MainPID":
			if pid, err := parseIntFromString(value); err == nil {
				status.MainPID = pid
			}
		case "ActiveEnterTimestamp":
			if timestamp, err := time.Parse("Mon 2006-01-02 15:04:05 MST", value); err == nil {
				status.Since = timestamp
			}
		}
	}

	// Check if service is failed
	status.Failed = (status.ActiveState == "failed")

	return status, nil
}

// isSystemdAvailable checks if systemd is available on the system
func (m *ServiceManager) isSystemdAvailable(ctx context.Context) bool {
	_, err := m.commandExecutor.Execute(ctx, "systemctl", "--version")
	return err == nil
}

// ReloadSystemd reloads systemd daemon
func (m *ServiceManager) ReloadSystemd(ctx context.Context) error {
	if !m.isSystemdAvailable(ctx) {
		return fmt.Errorf("systemd not available")
	}

	_, err := m.commandExecutor.Execute(ctx, "systemctl", "daemon-reload")
	return err
}

// GetAllVPNServices gets status of all VPN-related services
func (m *ServiceManager) GetAllVPNServices(ctx context.Context) ([]*ServiceStatus, error) {
	if !m.isSystemdAvailable(ctx) {
		return nil, fmt.Errorf("systemd not available")
	}

	var services []*ServiceStatus

	// Get WireGuard services
	wgServices, err := m.getServicesByPattern(ctx, "wg-quick@*")
	if err != nil {
		// Log but continue
	} else {
		services = append(services, wgServices...)
	}

	// Get OpenVPN services
	ovpnServices, err := m.getServicesByPattern(ctx, "openvpn@*")
	if err != nil {
		// Log but continue
	} else {
		services = append(services, ovpnServices...)
	}

	// Get strongSwan service
	if strongSwanStatus, err := m.getServiceStatus(ctx, "strongswan"); err == nil {
		services = append(services, strongSwanStatus)
	}

	return services, nil
}

// getServicesByPattern gets services matching a pattern
func (m *ServiceManager) getServicesByPattern(ctx context.Context, pattern string) ([]*ServiceStatus, error) {
	output, err := m.commandExecutor.Execute(ctx, "systemctl", "list-units", pattern, "--no-page", "--no-legend")
	if err != nil {
		return nil, fmt.Errorf("failed to list services: %w", err)
	}

	var services []*ServiceStatus
	lines := strings.Split(string(output), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Parse service name from first column
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}

		serviceName := fields[0]
		if status, err := m.getServiceStatus(ctx, serviceName); err == nil {
			services = append(services, status)
		}
	}

	return services, nil
}

// ValidateServiceRequirements validates systemd requirements
func (v *ServiceValidator) ValidateServiceRequirements(ctx context.Context) error {
	executor := &DefaultCommandExecutor{}

	// Check if systemctl is available
	if _, err := executor.Execute(ctx, "systemctl", "--version"); err != nil {
		return fmt.Errorf("systemctl not found: %w", err)
	}

	// Check if systemd is the init system
	output, err := executor.Execute(ctx, "ps", "-p", "1", "-o", "comm=")
	if err != nil {
		return fmt.Errorf("failed to check init system: %w", err)
	}

	if !strings.Contains(string(output), "systemd") {
		return fmt.Errorf("systemd is not the init system")
	}

	return nil
}

// parseIntFromString parses an integer from a string, ignoring errors
func parseIntFromString(s string) (int, error) {
	// Extract digits from string
	re := regexp.MustCompile(`\d+`)
	match := re.FindString(s)
	if match == "" {
		return 0, fmt.Errorf("no digits found in string: %s", s)
	}

	var result int
	_, err := fmt.Sscanf(match, "%d", &result)
	return result, err
}

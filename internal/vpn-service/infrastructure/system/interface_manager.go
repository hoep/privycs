package system

import (
	"context"
	"fmt"
	"net"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// InterfaceManager handles system-level VPN interface operations
type InterfaceManager struct {
	commandExecutor CommandExecutor
	validator       *SystemValidator
}

// CommandExecutor defines the interface for executing system commands
type CommandExecutor interface {
	Execute(ctx context.Context, command string, args ...string) ([]byte, error)
	ExecuteWithInput(ctx context.Context, input, command string, args ...string) ([]byte, error)
}

// SystemValidator validates system requirements
type SystemValidator struct{}

// NewInterfaceManager creates a new interface manager
func NewInterfaceManager() *InterfaceManager {
	return &InterfaceManager{
		commandExecutor: &DefaultCommandExecutor{},
		validator:       &SystemValidator{},
	}
}

// CreateInterface creates a new VPN interface
func (m *InterfaceManager) CreateInterface(ctx context.Context, iface *entities.VPNInterface) error {
	if err := m.validator.ValidateSystemRequirements(ctx, iface.Type); err != nil {
		return fmt.Errorf("system validation failed: %w", err)
	}

	switch iface.Type {
	case entities.VPNTypeWireGuard:
		return m.createWireGuardInterface(ctx, iface)
	case entities.VPNTypeOpenVPN:
		return m.createOpenVPNInterface(ctx, iface)
	case entities.VPNTypeIPSec:
		return m.createIPSecInterface(ctx, iface)
	default:
		return fmt.Errorf("unsupported VPN type: %s", iface.Type)
	}
}

// StartInterface starts a VPN interface
func (m *InterfaceManager) StartInterface(ctx context.Context, iface *entities.VPNInterface) error {
	switch iface.Type {
	case entities.VPNTypeWireGuard:
		return m.startWireGuardInterface(ctx, iface)
	case entities.VPNTypeOpenVPN:
		return m.startOpenVPNInterface(ctx, iface)
	case entities.VPNTypeIPSec:
		return m.startIPSecInterface(ctx, iface)
	default:
		return fmt.Errorf("unsupported VPN type: %s", iface.Type)
	}
}

// StopInterface stops a VPN interface
func (m *InterfaceManager) StopInterface(ctx context.Context, iface *entities.VPNInterface) error {
	switch iface.Type {
	case entities.VPNTypeWireGuard:
		return m.stopWireGuardInterface(ctx, iface)
	case entities.VPNTypeOpenVPN:
		return m.stopOpenVPNInterface(ctx, iface)
	case entities.VPNTypeIPSec:
		return m.stopIPSecInterface(ctx, iface)
	default:
		return fmt.Errorf("unsupported VPN type: %s", iface.Type)
	}
}

// GetInterfaceStatus gets the current status of an interface
func (m *InterfaceManager) GetInterfaceStatus(ctx context.Context, ifaceName string) (*InterfaceStatusInfo, error) {
	// Check if interface exists
	exists, err := m.interfaceExists(ctx, ifaceName)
	if err != nil {
		return nil, fmt.Errorf("failed to check interface existence: %w", err)
	}
	if !exists {
		return &InterfaceStatusInfo{
			Name:   ifaceName,
			Status: entities.InterfaceStatusDown,
			Exists: false,
		}, nil
	}

	// Get interface information
	output, err := m.commandExecutor.Execute(ctx, "ip", "addr", "show", ifaceName)
	if err != nil {
		return nil, fmt.Errorf("failed to get interface info: %w", err)
	}

	status := m.parseInterfaceStatus(string(output))

	return &InterfaceStatusInfo{
		Name:    ifaceName,
		Status:  status,
		Exists:  true,
		RawInfo: string(output),
	}, nil
}

// createWireGuardInterface creates a WireGuard interface.
//
// TODO(awg): this package is currently dead code — no caller imports
// internal/vpn-service/infrastructure/system. When/if this design-doc
// layer is wired up, the hardcoded /etc/wireguard path below must
// become variant-aware (use cmd/agent/amneziawg_paths.go's
// InterfaceVariant.ConfigPath so AmneziaWG interfaces land in
// /etc/amnezia/amneziawg). Verified unused 2026-05-12 via
// `grep -rn "infrastructure/system\"" --include="*.go"` returning 0 hits
// outside this package's own tests.
func (m *InterfaceManager) createWireGuardInterface(ctx context.Context, iface *entities.VPNInterface) error {
	configPath := fmt.Sprintf("/etc/wireguard/%s.conf", iface.Name)

	// Generate WireGuard configuration
	config := m.generateWireGuardConfig(iface)

	// Write configuration file
	if _, err := m.commandExecutor.ExecuteWithInput(ctx, config, "tee", configPath); err != nil {
		return fmt.Errorf("failed to write WireGuard config: %w", err)
	}

	// Set correct permissions
	if _, err := m.commandExecutor.Execute(ctx, "chmod", "600", configPath); err != nil {
		return fmt.Errorf("failed to set config permissions: %w", err)
	}

	return nil
}

// startWireGuardInterface starts a WireGuard interface
func (m *InterfaceManager) startWireGuardInterface(ctx context.Context, iface *entities.VPNInterface) error {
	// Use wg-quick to start the interface
	if _, err := m.commandExecutor.Execute(ctx, "wg-quick", "up", iface.Name); err != nil {
		return fmt.Errorf("failed to start WireGuard interface: %w", err)
	}

	// Enable systemd service if available
	if m.systemdAvailable(ctx) {
		serviceName := fmt.Sprintf("wg-quick@%s", iface.Name)
		if _, err := m.commandExecutor.Execute(ctx, "systemctl", "enable", serviceName); err != nil {
			// Log but don't fail - service might already be enabled
		}
	}

	return nil
}

// stopWireGuardInterface stops a WireGuard interface
func (m *InterfaceManager) stopWireGuardInterface(ctx context.Context, iface *entities.VPNInterface) error {
	// Use wg-quick to stop the interface
	if _, err := m.commandExecutor.Execute(ctx, "wg-quick", "down", iface.Name); err != nil {
		return fmt.Errorf("failed to stop WireGuard interface: %w", err)
	}

	return nil
}

// createOpenVPNInterface creates an OpenVPN interface
func (m *InterfaceManager) createOpenVPNInterface(ctx context.Context, iface *entities.VPNInterface) error {
	// Create TUN interface
	if _, err := m.commandExecutor.Execute(ctx, "ip", "tuntap", "add", "dev", iface.Name, "mode", "tun"); err != nil {
		return fmt.Errorf("failed to create TUN interface: %w", err)
	}

	// Configure IP address
	if len(iface.Config.Address) == 0 {
		return fmt.Errorf("interface must have at least one address")
	}
	address := iface.Config.Address[0] // Use first address for primary configuration
	if _, err := m.commandExecutor.Execute(ctx, "ip", "addr", "add", address, "dev", iface.Name); err != nil {
		return fmt.Errorf("failed to set interface address: %w", err)
	}

	// Set MTU if specified
	if iface.Config.MTU > 0 {
		mtuStr := strconv.Itoa(iface.Config.MTU)
		if _, err := m.commandExecutor.Execute(ctx, "ip", "link", "set", "dev", iface.Name, "mtu", mtuStr); err != nil {
			return fmt.Errorf("failed to set interface MTU: %w", err)
		}
	}

	return nil
}

// startOpenVPNInterface starts an OpenVPN interface
func (m *InterfaceManager) startOpenVPNInterface(ctx context.Context, iface *entities.VPNInterface) error {
	// Bring interface up
	if _, err := m.commandExecutor.Execute(ctx, "ip", "link", "set", "dev", iface.Name, "up"); err != nil {
		return fmt.Errorf("failed to bring interface up: %w", err)
	}

	return nil
}

// stopOpenVPNInterface stops an OpenVPN interface
func (m *InterfaceManager) stopOpenVPNInterface(ctx context.Context, iface *entities.VPNInterface) error {
	// Bring interface down
	if _, err := m.commandExecutor.Execute(ctx, "ip", "link", "set", "dev", iface.Name, "down"); err != nil {
		return fmt.Errorf("failed to bring interface down: %w", err)
	}

	// Delete interface
	if _, err := m.commandExecutor.Execute(ctx, "ip", "link", "delete", iface.Name); err != nil {
		// Interface might already be deleted, log but don't fail
	}

	return nil
}

// createIPSecInterface creates an IPSec interface
func (m *InterfaceManager) createIPSecInterface(ctx context.Context, iface *entities.VPNInterface) error {
	// IPSec interfaces are typically managed by strongSwan or similar
	// This is a placeholder implementation
	return fmt.Errorf("IPSec interface creation not implemented yet")
}

// startIPSecInterface starts an IPSec interface
func (m *InterfaceManager) startIPSecInterface(ctx context.Context, iface *entities.VPNInterface) error {
	return fmt.Errorf("IPSec interface start not implemented yet")
}

// stopIPSecInterface stops an IPSec interface
func (m *InterfaceManager) stopIPSecInterface(ctx context.Context, iface *entities.VPNInterface) error {
	return fmt.Errorf("IPSec interface stop not implemented yet")
}

// generateWireGuardConfig generates a WireGuard configuration string
func (m *InterfaceManager) generateWireGuardConfig(iface *entities.VPNInterface) string {
	var config strings.Builder

	config.WriteString("[Interface]\n")
	config.WriteString(fmt.Sprintf("Address = %s\n", strings.Join(iface.Config.Address, ", ")))
	config.WriteString(fmt.Sprintf("ListenPort = %d\n", iface.Config.ListenPort))
	config.WriteString(fmt.Sprintf("PrivateKey = %s\n", iface.Config.PrivateKey))

	if iface.Config.MTU > 0 {
		config.WriteString(fmt.Sprintf("MTU = %d\n", iface.Config.MTU))
	}

	if len(iface.Config.DNS) > 0 {
		var dnsServers []string
		for _, dns := range iface.Config.DNS {
			dnsServers = append(dnsServers, dns)
		}
		config.WriteString(fmt.Sprintf("DNS = %s\n", strings.Join(dnsServers, ", ")))
	}

	if iface.Config.Table != "" {
		config.WriteString(fmt.Sprintf("Table = %s\n", iface.Config.Table))
	}

	for _, cmd := range iface.Config.PreUp {
		config.WriteString(fmt.Sprintf("PreUp = %s\n", cmd))
	}

	for _, cmd := range iface.Config.PostUp {
		config.WriteString(fmt.Sprintf("PostUp = %s\n", cmd))
	}

	for _, cmd := range iface.Config.PreDown {
		config.WriteString(fmt.Sprintf("PreDown = %s\n", cmd))
	}

	for _, cmd := range iface.Config.PostDown {
		config.WriteString(fmt.Sprintf("PostDown = %s\n", cmd))
	}

	if iface.Config.SaveConfig {
		config.WriteString("SaveConfig = true\n")
	}

	return config.String()
}

// interfaceExists checks if a network interface exists
func (m *InterfaceManager) interfaceExists(ctx context.Context, name string) (bool, error) {
	output, err := m.commandExecutor.Execute(ctx, "ip", "link", "show", name)
	if err != nil {
		if strings.Contains(err.Error(), "does not exist") {
			return false, nil
		}
		return false, err
	}
	return len(output) > 0, nil
}

// parseInterfaceStatus parses the output of 'ip addr show' to determine interface status
func (m *InterfaceManager) parseInterfaceStatus(output string) entities.InterfaceStatus {
	// Look for UP flag in the interface flags
	upRegex := regexp.MustCompile(`state UP`)
	downRegex := regexp.MustCompile(`state DOWN`)

	if upRegex.MatchString(output) {
		return entities.InterfaceStatusUp
	} else if downRegex.MatchString(output) {
		return entities.InterfaceStatusDown
	}

	return entities.InterfaceStatusError
}

// systemdAvailable checks if systemd is available on the system
func (m *InterfaceManager) systemdAvailable(ctx context.Context) bool {
	_, err := m.commandExecutor.Execute(ctx, "systemctl", "--version")
	return err == nil
}

// prefixLength calculates the prefix length from a network mask
func prefixLength(mask net.IPMask) int {
	ones, _ := mask.Size()
	return ones
}

// ValidateSystemRequirements validates that the system has required components
func (v *SystemValidator) ValidateSystemRequirements(ctx context.Context, vpnType entities.VPNInterfaceType) error {
	executor := &DefaultCommandExecutor{}

	switch vpnType {
	case entities.VPNTypeWireGuard:
		return v.validateWireGuardRequirements(ctx, executor)
	case entities.VPNTypeOpenVPN:
		return v.validateOpenVPNRequirements(ctx, executor)
	case entities.VPNTypeIPSec:
		return v.validateIPSecRequirements(ctx, executor)
	default:
		return fmt.Errorf("unsupported VPN type: %s", vpnType)
	}
}

func (v *SystemValidator) validateWireGuardRequirements(ctx context.Context, executor CommandExecutor) error {
	// Check if WireGuard tools are available
	if _, err := executor.Execute(ctx, "wg", "version"); err != nil {
		return fmt.Errorf("WireGuard tools not found: %w", err)
	}

	if _, err := executor.Execute(ctx, "wg-quick", "help"); err != nil {
		return fmt.Errorf("wg-quick not found: %w", err)
	}

	return nil
}

func (v *SystemValidator) validateOpenVPNRequirements(ctx context.Context, executor CommandExecutor) error {
	// Check if OpenVPN is available
	if _, err := executor.Execute(ctx, "openvpn", "--version"); err != nil {
		return fmt.Errorf("OpenVPN not found: %w", err)
	}

	return nil
}

func (v *SystemValidator) validateIPSecRequirements(ctx context.Context, executor CommandExecutor) error {
	// Check if strongSwan or similar is available
	if _, err := executor.Execute(ctx, "ipsec", "version"); err != nil {
		return fmt.Errorf("IPSec tools not found: %w", err)
	}

	return nil
}

// InterfaceStatusInfo contains information about an interface's status
type InterfaceStatusInfo struct {
	Name    string                   `json:"name"`
	Status  entities.InterfaceStatus `json:"status"`
	Exists  bool                     `json:"exists"`
	RawInfo string                   `json:"raw_info,omitempty"`
}

// DefaultCommandExecutor implements CommandExecutor using exec.Command
type DefaultCommandExecutor struct{}

// Execute executes a system command
func (e *DefaultCommandExecutor) Execute(ctx context.Context, command string, args ...string) ([]byte, error) {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.CommandContext(ctx, command, args...)
	return cmd.CombinedOutput()
}

// ExecuteWithInput executes a system command with input
func (e *DefaultCommandExecutor) ExecuteWithInput(ctx context.Context, input, command string, args ...string) ([]byte, error) {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Stdin = strings.NewReader(input)
	return cmd.CombinedOutput()
}

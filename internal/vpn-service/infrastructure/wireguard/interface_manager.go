package wireguard

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/hoep/privycs/pkg/security"
)

// InterfaceManager handles WireGuard interface creation and management
type InterfaceManager struct {
	keyManager  *KeyManager
	configPath  string
	systemdPath string
}

// InterfaceConfig represents a WireGuard interface configuration
type InterfaceConfig struct {
	Interface InterfaceSection `json:"interface"`
	Peers     []PeerSection    `json:"peers,omitempty"`
}

// InterfaceSection represents the [Interface] section of WireGuard config
type InterfaceSection struct {
	PrivateKey string   `json:"private_key"`
	Address    []string `json:"address"`
	ListenPort int      `json:"listen_port,omitempty"`
	DNS        []string `json:"dns,omitempty"`
	MTU        int      `json:"mtu,omitempty"`
	Table      string   `json:"table,omitempty"`
	PreUp      []string `json:"pre_up,omitempty"`
	PostUp     []string `json:"post_up,omitempty"`
	PreDown    []string `json:"pre_down,omitempty"`
	PostDown   []string `json:"post_down,omitempty"`
	SaveConfig bool     `json:"save_config,omitempty"`
}

// PeerSection represents a [Peer] section of WireGuard config
type PeerSection struct {
	PublicKey           string   `json:"public_key"`
	PresharedKey        string   `json:"preshared_key,omitempty"`
	AllowedIPs          []string `json:"allowed_ips"`
	Endpoint            string   `json:"endpoint,omitempty"`
	PersistentKeepalive int      `json:"persistent_keepalive,omitempty"`
}

// NewInterfaceManager creates a new WireGuard interface manager
func NewInterfaceManager() *InterfaceManager {
	return &InterfaceManager{
		keyManager:  NewKeyManager(),
		configPath:  "/etc/wireguard",
		systemdPath: "/etc/systemd/system",
	}
}

// CreateInterface creates a new WireGuard interface with configuration
func (im *InterfaceManager) CreateInterface(vpnInterface *entities.VPNInterface) error {
	if err := im.validateInterface(vpnInterface); err != nil {
		return fmt.Errorf("interface validation failed: %w", err)
	}

	config, err := im.buildInterfaceConfig(vpnInterface)
	if err != nil {
		return fmt.Errorf("failed to build interface config: %w", err)
	}

	configFile := im.getConfigFilePath(vpnInterface.Name)
	if err := im.writeConfigFile(configFile, config); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	if err := im.enableInterface(vpnInterface.Name); err != nil {
		return fmt.Errorf("failed to enable interface: %w", err)
	}

	return nil
}

// UpdateInterface updates an existing WireGuard interface configuration
func (im *InterfaceManager) UpdateInterface(vpnInterface *entities.VPNInterface) error {
	if err := im.validateInterface(vpnInterface); err != nil {
		return fmt.Errorf("interface validation failed: %w", err)
	}

	// Stop interface before updating
	if err := im.StopInterface(vpnInterface.Name); err != nil {
		return fmt.Errorf("failed to stop interface for update: %w", err)
	}

	config, err := im.buildInterfaceConfig(vpnInterface)
	if err != nil {
		return fmt.Errorf("failed to build updated interface config: %w", err)
	}

	configFile := im.getConfigFilePath(vpnInterface.Name)
	if err := im.writeConfigFile(configFile, config); err != nil {
		return fmt.Errorf("failed to write updated config file: %w", err)
	}

	if err := im.StartInterface(vpnInterface.Name); err != nil {
		return fmt.Errorf("failed to start updated interface: %w", err)
	}

	return nil
}

// StartInterface starts a WireGuard interface using wg-quick
func (im *InterfaceManager) StartInterface(interfaceName string) error {
	if err := im.validateInterfaceName(interfaceName); err != nil {
		return fmt.Errorf("invalid interface name: %w", err)
	}

	// Validate wg-quick command
	if err := security.ValidateCommand("wg-quick"); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}

	// Validate interface name
	if err := security.ValidateInterface(interfaceName); err != nil {
		return fmt.Errorf("interface validation failed: %w", err)
	}

	// Validate arguments
	args := []string{"wg-quick", "up", interfaceName}
	if err := security.ValidateArguments(args); err != nil {
		return fmt.Errorf("argument validation failed: %w", err)
	}

	cmd := exec.Command("wg-quick", "up", interfaceName) // #nosec G204 -- interface name validated
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to start interface %s: %v, output: %s", interfaceName, err, string(output))
	}

	return nil
}

// StopInterface stops a WireGuard interface using wg-quick
func (im *InterfaceManager) StopInterface(interfaceName string) error {
	if err := im.validateInterfaceName(interfaceName); err != nil {
		return fmt.Errorf("invalid interface name: %w", err)
	}

	// Validate wg-quick command
	if err := security.ValidateCommand("wg-quick"); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}

	// Validate interface name
	if err := security.ValidateInterface(interfaceName); err != nil {
		return fmt.Errorf("interface validation failed: %w", err)
	}

	// Validate arguments
	args := []string{"wg-quick", "down", interfaceName}
	if err := security.ValidateArguments(args); err != nil {
		return fmt.Errorf("argument validation failed: %w", err)
	}

	cmd := exec.Command("wg-quick", "down", interfaceName) // #nosec G204 -- interface name validated
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Don't fail if interface is already down
		if strings.Contains(string(output), "is not a WireGuard interface") ||
			strings.Contains(string(output), "No such device") {
			return nil
		}
		return fmt.Errorf("failed to stop interface %s: %v, output: %s", interfaceName, err, string(output))
	}

	return nil
}

// DeleteInterface removes a WireGuard interface and its configuration
func (im *InterfaceManager) DeleteInterface(interfaceName string) error {
	if err := im.validateInterfaceName(interfaceName); err != nil {
		return fmt.Errorf("invalid interface name: %w", err)
	}

	// Stop interface first
	if err := im.StopInterface(interfaceName); err != nil {
		return fmt.Errorf("failed to stop interface before deletion: %w", err)
	}

	// Disable systemd service
	if err := im.disableInterface(interfaceName); err != nil {
		return fmt.Errorf("failed to disable interface service: %w", err)
	}

	// Remove configuration file
	configFile := im.getConfigFilePath(interfaceName)
	if err := os.Remove(configFile); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove config file: %w", err)
	}

	return nil
}

// GetInterfaceStatus returns the current status of a WireGuard interface
func (im *InterfaceManager) GetInterfaceStatus(interfaceName string) (*entities.InterfaceStatusInfo, error) {
	if err := im.validateInterfaceName(interfaceName); err != nil {
		return nil, fmt.Errorf("invalid interface name: %w", err)
	}

	// Validate wg command
	if err := security.ValidateCommand("wg"); err != nil {
		return nil, fmt.Errorf("command validation failed: %w", err)
	}

	// Validate interface name
	if err := security.ValidateInterface(interfaceName); err != nil {
		return nil, fmt.Errorf("interface validation failed: %w", err)
	}

	// Validate arguments
	args := []string{"wg", "show", interfaceName}
	if err := security.ValidateArguments(args); err != nil {
		return nil, fmt.Errorf("argument validation failed: %w", err)
	}

	// Check if interface exists in system
	cmd := exec.Command("wg", "show", interfaceName) // #nosec G204 -- interface name validated
	output, err := cmd.Output()
	if err != nil {
		return &entities.InterfaceStatusInfo{
			Status: entities.InterfaceStatusDown,
			Health: entities.InterfaceHealth{
				Status:      entities.HealthStatusCritical,
				Score:       0,
				Issues:      []string{"Interface not found or down"},
				LastChecked: time.Now(),
			},
			LastSeen: time.Now(),
		}, nil
	}

	// Parse wg show output for statistics
	stats, err := im.parseInterfaceStats(string(output))
	if err != nil {
		return nil, fmt.Errorf("failed to parse interface stats: %w", err)
	}

	// Calculate health score based on interface status
	health := im.calculateInterfaceHealth(*stats)

	return &entities.InterfaceStatusInfo{
		Status:     entities.InterfaceStatusUp,
		Statistics: *stats,
		LastSeen:   time.Now(),
		Health:     health,
		Errors:     []entities.InterfaceError{}, // Empty for now, can be populated with specific errors
	}, nil
}

// validateInterface validates a VPN interface configuration
func (im *InterfaceManager) validateInterface(vpnInterface *entities.VPNInterface) error {
	if vpnInterface == nil {
		return fmt.Errorf("interface cannot be nil")
	}

	if err := im.validateInterfaceName(vpnInterface.Name); err != nil {
		return err
	}

	if err := im.validateInterfaceType(vpnInterface); err != nil {
		return err
	}

	if err := im.validateInterfaceAddresses(vpnInterface); err != nil {
		return err
	}

	if err := im.validateInterfacePort(vpnInterface); err != nil {
		return err
	}

	return im.validateInterfacePrivateKey(vpnInterface)
}

// validateInterfaceType validates the VPN interface type
func (im *InterfaceManager) validateInterfaceType(vpnInterface *entities.VPNInterface) error {
	if vpnInterface.Type != entities.VPNTypeWireGuard {
		return fmt.Errorf("interface type must be WireGuard, got: %s", vpnInterface.Type)
	}
	return nil
}

// validateInterfaceAddresses validates the interface addresses
func (im *InterfaceManager) validateInterfaceAddresses(vpnInterface *entities.VPNInterface) error {
	if len(vpnInterface.Config.Address) == 0 {
		return fmt.Errorf("interface must have at least one address")
	}

	for _, addr := range vpnInterface.Config.Address {
		if _, _, err := net.ParseCIDR(addr); err != nil {
			return fmt.Errorf("invalid address format %s: %w", addr, err)
		}
	}
	return nil
}

// validateInterfacePort validates the listen port
func (im *InterfaceManager) validateInterfacePort(vpnInterface *entities.VPNInterface) error {
	if vpnInterface.Config.ListenPort < 0 || vpnInterface.Config.ListenPort > 65535 {
		return fmt.Errorf("invalid listen port: %d", vpnInterface.Config.ListenPort)
	}
	return nil
}

// validateInterfacePrivateKey validates the private key
func (im *InterfaceManager) validateInterfacePrivateKey(vpnInterface *entities.VPNInterface) error {
	if vpnInterface.Config.PrivateKey != "" {
		if err := im.keyManager.ValidatePrivateKey(vpnInterface.Config.PrivateKey); err != nil {
			return fmt.Errorf("invalid private key: %w", err)
		}
	}
	return nil
}

// validateInterfaceName validates WireGuard interface naming conventions
func (im *InterfaceManager) validateInterfaceName(name string) error {
	if name == "" {
		return fmt.Errorf("interface name cannot be empty")
	}

	if len(name) > 15 {
		return fmt.Errorf("interface name too long (max 15 characters): %s", name)
	}

	if err := im.validateInterfaceCharacters(name); err != nil {
		return err
	}

	// Must start with letter
	if name[0] >= '0' && name[0] <= '9' {
		return fmt.Errorf("interface name cannot start with digit: %s", name)
	}

	return nil
}

// validateInterfaceCharacters checks for valid characters in interface name
func (im *InterfaceManager) validateInterfaceCharacters(name string) error {
	for _, char := range name {
		if !im.isValidInterfaceChar(char) {
			return fmt.Errorf("interface name contains invalid character: %c", char)
		}
	}
	return nil
}

// isValidInterfaceChar checks if a character is valid for interface names
func (im *InterfaceManager) isValidInterfaceChar(char rune) bool {
	return (char >= 'a' && char <= 'z') ||
		(char >= 'A' && char <= 'Z') ||
		(char >= '0' && char <= '9') ||
		char == '_'
}

// buildInterfaceConfig builds WireGuard configuration from VPN interface
func (im *InterfaceManager) buildInterfaceConfig(vpnInterface *entities.VPNInterface) (*InterfaceConfig, error) {
	config := &InterfaceConfig{
		Interface: InterfaceSection{
			Address:    vpnInterface.Config.Address,
			DNS:        vpnInterface.Config.DNS,
			MTU:        vpnInterface.Config.MTU,
			Table:      vpnInterface.Config.Table,
			SaveConfig: vpnInterface.Config.SaveConfig,
		},
		Peers: make([]PeerSection, 0),
	}

	// Generate private key if not provided
	if vpnInterface.Config.PrivateKey == "" {
		keyPair, err := im.keyManager.GenerateKeyPair()
		if err != nil {
			return nil, fmt.Errorf("failed to generate key pair: %w", err)
		}
		config.Interface.PrivateKey = keyPair.PrivateKey
	} else {
		config.Interface.PrivateKey = vpnInterface.Config.PrivateKey
	}

	// Set listen port
	if vpnInterface.Config.ListenPort > 0 {
		config.Interface.ListenPort = vpnInterface.Config.ListenPort
	}

	// Add routing and firewall rules for server interfaces
	if len(vpnInterface.Config.PostUp) > 0 {
		config.Interface.PostUp = vpnInterface.Config.PostUp
	}

	if len(vpnInterface.Config.PostDown) > 0 {
		config.Interface.PostDown = vpnInterface.Config.PostDown
	}

	return config, nil
}

// writeConfigFile writes WireGuard configuration to file
func (im *InterfaceManager) writeConfigFile(filePath string, config *InterfaceConfig) error {
	// Ensure config directory exists
	if err := os.MkdirAll(filepath.Dir(filePath), 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	configContent := im.formatConfig(config)

	// Write with secure permissions (600 = rw-------)
	if err := os.WriteFile(filePath, []byte(configContent), 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// formatConfig formats InterfaceConfig as WireGuard configuration file
func (im *InterfaceManager) formatConfig(config *InterfaceConfig) string {
	var builder strings.Builder

	im.formatInterfaceSection(&builder, &config.Interface)
	im.formatPeerSections(&builder, config.Peers)

	return builder.String()
}

// formatInterfaceSection formats the [Interface] section
func (im *InterfaceManager) formatInterfaceSection(builder *strings.Builder, iface *InterfaceSection) {
	builder.WriteString("[Interface]\n")
	builder.WriteString(fmt.Sprintf("PrivateKey = %s\n", iface.PrivateKey))

	for _, addr := range iface.Address {
		builder.WriteString(fmt.Sprintf("Address = %s\n", addr))
	}

	if iface.ListenPort > 0 {
		builder.WriteString(fmt.Sprintf("ListenPort = %d\n", iface.ListenPort))
	}

	for _, dns := range iface.DNS {
		builder.WriteString(fmt.Sprintf("DNS = %s\n", dns))
	}

	if iface.MTU > 0 {
		builder.WriteString(fmt.Sprintf("MTU = %d\n", iface.MTU))
	}

	if iface.Table != "" {
		builder.WriteString(fmt.Sprintf("Table = %s\n", iface.Table))
	}

	for _, cmd := range iface.PostUp {
		builder.WriteString(fmt.Sprintf("PostUp = %s\n", cmd))
	}

	for _, cmd := range iface.PostDown {
		builder.WriteString(fmt.Sprintf("PostDown = %s\n", cmd))
	}

	if iface.SaveConfig {
		builder.WriteString("SaveConfig = true\n")
	}
}

// formatPeerSections formats all [Peer] sections
func (im *InterfaceManager) formatPeerSections(builder *strings.Builder, peers []PeerSection) {
	for _, peer := range peers {
		im.formatSinglePeer(builder, &peer)
	}
}

// formatSinglePeer formats a single [Peer] section
func (im *InterfaceManager) formatSinglePeer(builder *strings.Builder, peer *PeerSection) {
	builder.WriteString("\n[Peer]\n")
	builder.WriteString(fmt.Sprintf("PublicKey = %s\n", peer.PublicKey))

	if peer.PresharedKey != "" {
		builder.WriteString(fmt.Sprintf("PresharedKey = %s\n", peer.PresharedKey))
	}

	for _, allowedIP := range peer.AllowedIPs {
		builder.WriteString(fmt.Sprintf("AllowedIPs = %s\n", allowedIP))
	}

	if peer.Endpoint != "" {
		builder.WriteString(fmt.Sprintf("Endpoint = %s\n", peer.Endpoint))
	}

	if peer.PersistentKeepalive > 0 {
		builder.WriteString(fmt.Sprintf("PersistentKeepalive = %d\n", peer.PersistentKeepalive))
	}
}

// getConfigFilePath returns the full path to the WireGuard config file
func (im *InterfaceManager) getConfigFilePath(interfaceName string) string {
	return filepath.Join(im.configPath, interfaceName+".conf")
}

// enableInterface enables the WireGuard interface via systemd
func (im *InterfaceManager) enableInterface(interfaceName string) error {
	serviceName := fmt.Sprintf("wg-quick@%s", interfaceName)

	// Validate systemctl command
	if err := security.ValidateCommand("systemctl"); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}

	// Enable service
	enableArgs := []string{"systemctl", "enable", serviceName}
	if err := security.ValidateArguments(enableArgs); err != nil {
		return fmt.Errorf("argument validation failed for enable: %w", err)
	}

	cmd := exec.Command("systemctl", "enable", serviceName) // #nosec G204 -- service name validated
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to enable service %s: %v, output: %s", serviceName, err, string(output))
	}

	// Start service
	startArgs := []string{"systemctl", "start", serviceName}
	if err := security.ValidateArguments(startArgs); err != nil {
		return fmt.Errorf("argument validation failed for start: %w", err)
	}

	cmd = exec.Command("systemctl", "start", serviceName) // #nosec G204 -- service name validated
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to start service %s: %v, output: %s", serviceName, err, string(output))
	}

	return nil
}

// disableInterface disables the WireGuard interface via systemd
func (im *InterfaceManager) disableInterface(interfaceName string) error {
	serviceName := fmt.Sprintf("wg-quick@%s", interfaceName)

	// Validate systemctl command
	if err := security.ValidateCommand("systemctl"); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}

	// Stop service
	stopArgs := []string{"systemctl", "stop", serviceName}
	if err := security.ValidateArguments(stopArgs); err != nil {
		return fmt.Errorf("argument validation failed for stop: %w", err)
	}

	cmd := exec.Command("systemctl", "stop", serviceName) // #nosec G204 -- service name validated
	if output, err := cmd.CombinedOutput(); err != nil {
		// Don't fail if service is already stopped
		if !strings.Contains(string(output), "not loaded") {
			return fmt.Errorf("failed to stop service %s: %v, output: %s", serviceName, err, string(output))
		}
	}

	// Disable service
	disableArgs := []string{"systemctl", "disable", serviceName}
	if err := security.ValidateArguments(disableArgs); err != nil {
		return fmt.Errorf("argument validation failed for disable: %w", err)
	}

	cmd = exec.Command("systemctl", "disable", serviceName) // #nosec G204 -- service name validated
	if output, err := cmd.CombinedOutput(); err != nil {
		// Don't fail if service is already disabled
		if !strings.Contains(string(output), "not loaded") {
			return fmt.Errorf("failed to disable service %s: %v, output: %s", serviceName, err, string(output))
		}
	}

	return nil
}

// parseInterfaceStats parses wg show output to extract interface statistics
func (im *InterfaceManager) parseInterfaceStats(output string) (*entities.InterfaceStats, error) {
	stats := &entities.InterfaceStats{
		BytesReceived:      0,
		BytesTransmitted:   0,
		PacketsReceived:    0,
		PacketsTransmitted: 0,
		PeersConnected:     0,
		LastHandshake:      time.Time{},
	}

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "peer:") {
			stats.PeersConnected++
		}
		// Additional parsing for transfer statistics would go here
		// This is a simplified version for basic functionality
	}

	return stats, nil
}

// calculateInterfaceHealth calculates health score and status based on interface statistics
func (im *InterfaceManager) calculateInterfaceHealth(stats entities.InterfaceStats) entities.InterfaceHealth {
	health := entities.InterfaceHealth{
		Status:      entities.HealthStatusHealthy,
		Score:       100,
		Issues:      []string{},
		LastChecked: time.Now(),
	}

	// Check for issues that would affect health score
	issues := []string{}

	// No peers connected - warning
	if stats.PeersConnected == 0 {
		health.Score -= 30
		issues = append(issues, "No peers connected")
		health.Status = entities.HealthStatusWarning
	}

	// Old handshake - potential connectivity issue
	if !stats.LastHandshake.IsZero() && time.Since(stats.LastHandshake) > 3*time.Minute {
		health.Score -= 20
		issues = append(issues, "Last handshake over 3 minutes ago")
		if health.Status != entities.HealthStatusCritical {
			health.Status = entities.HealthStatusWarning
		}
	}

	// Very old handshake or never - critical
	if !stats.LastHandshake.IsZero() && time.Since(stats.LastHandshake) > 10*time.Minute {
		health.Score -= 40
		issues = append(issues, "Last handshake over 10 minutes ago")
		health.Status = entities.HealthStatusCritical
	}

	// Ensure minimum score
	if health.Score < 0 {
		health.Score = 0
	}

	// Determine final status based on score
	if health.Score <= 50 {
		health.Status = entities.HealthStatusCritical
	} else if health.Score <= 70 {
		health.Status = entities.HealthStatusWarning
	}

	health.Issues = issues
	return health
}

package config

import (
	"fmt"
	"net"
	"strings"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// InterfaceConfigGenerator generates WireGuard interface configurations
// with Role+Mode awareness for all 9 combinations
type InterfaceConfigGenerator struct {
	externalInterfaceDetector ExternalInterfaceDetector
}

// ExternalInterfaceDetector defines interface for detecting external network interface
type ExternalInterfaceDetector interface {
	DetectExternalInterface() (string, error)
	GetDefaultRoute() (string, error)
}

// NewInterfaceConfigGenerator creates a new interface configuration generator
func NewInterfaceConfigGenerator(detector ExternalInterfaceDetector) *InterfaceConfigGenerator {
	if detector == nil {
		detector = NewDefaultExternalInterfaceDetector()
	}
	return &InterfaceConfigGenerator{
		externalInterfaceDetector: detector,
	}
}

// GenerateInterfaceConfig generates complete WireGuard interface configuration
// with Role+Mode aware PostUp/PostDown commands
func (g *InterfaceConfigGenerator) GenerateInterfaceConfig(iface *entities.VPNInterface) (*WireGuardConfig, error) {
	if iface == nil {
		return nil, fmt.Errorf("interface cannot be nil")
	}

	if err := entities.ValidateInterfaceRole(iface.Role); err != nil {
		return nil, fmt.Errorf("invalid interface role: %w", err)
	}

	if err := entities.ValidateInterfaceMode(iface.Mode); err != nil {
		return nil, fmt.Errorf("invalid interface mode: %w", err)
	}

	// Validate Role×Mode combination
	hasEndpoints := false // Will be determined by peers
	if err := entities.ValidateRoleModeCombination(iface.Role, iface.Mode, iface.Config.ListenPort, hasEndpoints); err != nil {
		return nil, fmt.Errorf("invalid Role×Mode combination: %w", err)
	}

	config := &WireGuardConfig{
		Interface: WireGuardInterface{
			PrivateKey: iface.Config.PrivateKey,
			Address:    iface.Config.Address,
			ListenPort: g.formatListenPort(iface.Config.ListenPort),
			DNS:        iface.Config.DNS,
			MTU:        g.formatMTU(iface.Config.MTU),
			Table:      iface.Config.Table,
		},
		Peers: []WireGuardPeer{},
	}

	// Generate Role+Mode specific PostUp/PostDown commands
	postUp, err := g.GeneratePostUp(iface)
	if err != nil {
		return nil, fmt.Errorf("failed to generate PostUp commands: %w", err)
	}
	config.Interface.PostUp = postUp

	postDown, err := g.GeneratePostDown(iface)
	if err != nil {
		return nil, fmt.Errorf("failed to generate PostDown commands: %w", err)
	}
	config.Interface.PostDown = postDown

	// Add custom PreUp/PostUp/PreDown/PostDown if specified
	config.Interface.PreUp = iface.Config.PreUp
	if len(iface.Config.PostUp) > 0 {
		config.Interface.PostUp = append(config.Interface.PostUp, iface.Config.PostUp...)
	}
	config.Interface.PreDown = iface.Config.PreDown
	if len(iface.Config.PostDown) > 0 {
		config.Interface.PostDown = append(config.Interface.PostDown, iface.Config.PostDown...)
	}

	return config, nil
}

// GeneratePostUp generates PostUp commands based on Role+Mode combination
func (g *InterfaceConfigGenerator) GeneratePostUp(iface *entities.VPNInterface) ([]string, error) {
	var commands []string

	// Get external interface for NAT configuration
	externalIf := ""
	if iface.NATConfig != nil && iface.NATConfig.ExternalInterface != "" {
		externalIf = iface.NATConfig.ExternalInterface
	}

	if externalIf == "" {
		detectedIf, err := g.externalInterfaceDetector.DetectExternalInterface()
		if err != nil {
			return nil, fmt.Errorf("failed to detect external interface: %w", err)
		}
		externalIf = detectedIf
	}

	// Generate commands based on Role+Mode combination
	switch iface.Role {
	case entities.InterfaceRoleServer:
		commands = g.generateServerRolePostUp(iface, externalIf)
	case entities.InterfaceRoleRouting:
		commands = g.generateRoutingRolePostUp(iface, externalIf)
	case entities.InterfaceRoleOverlay:
		commands = g.generateOverlayRolePostUp(iface, externalIf)
	default:
		return nil, fmt.Errorf("unsupported interface role: %s", iface.Role)
	}

	return commands, nil
}

// generateServerRolePostUp generates PostUp for Server role (always NAT)
func (g *InterfaceConfigGenerator) generateServerRolePostUp(iface *entities.VPNInterface, externalIf string) []string {
	var commands []string

	// Server role ALWAYS enables IPv4 forwarding and NAT (all modes)
	commands = append(commands, "sysctl -w net.ipv4.ip_forward=1")
	commands = append(commands, "sysctl -w net.ipv6.conf.all.forwarding=1")

	// IPv4 NAT with MASQUERADE for internet routing
	commands = append(commands, fmt.Sprintf("iptables -t nat -A POSTROUTING -s %s -o %s -j MASQUERADE",
		g.getFirstSubnet(iface.Config.Address), externalIf))

	// Accept forwarding for VPN traffic
	commands = append(commands, fmt.Sprintf("iptables -A FORWARD -i %s -j ACCEPT", iface.Name))
	commands = append(commands, fmt.Sprintf("iptables -A FORWARD -o %s -j ACCEPT", iface.Name))

	// Optional: IPv6 NAT if configured
	if iface.NATConfig != nil && iface.NATConfig.EnableIPv6NAT {
		commands = append(commands, fmt.Sprintf("ip6tables -t nat -A POSTROUTING -s %s -o %s -j MASQUERADE",
			g.getFirstIPv6Subnet(iface.Config.Address), externalIf))
	}

	return commands
}

// generateRoutingRolePostUp generates PostUp for Routing role (NO NAT)
func (g *InterfaceConfigGenerator) generateRoutingRolePostUp(iface *entities.VPNInterface, externalIf string) []string {
	var commands []string

	// Routing role: Enable forwarding but NO NAT (preserves source IPs)
	commands = append(commands, "sysctl -w net.ipv4.ip_forward=1")
	commands = append(commands, "sysctl -w net.ipv6.conf.all.forwarding=1")

	// Accept forwarding for VPN traffic (but NO MASQUERADE)
	commands = append(commands, fmt.Sprintf("iptables -A FORWARD -i %s -j ACCEPT", iface.Name))
	commands = append(commands, fmt.Sprintf("iptables -A FORWARD -o %s -j ACCEPT", iface.Name))

	// Optional: IPv6 NAT for private→public translations
	if iface.NATConfig != nil && iface.NATConfig.EnableIPv6NAT {
		commands = append(commands, fmt.Sprintf("ip6tables -t nat -A POSTROUTING -s %s -o %s -j MASQUERADE",
			g.getFirstIPv6Subnet(iface.Config.Address), externalIf))
	}

	return commands
}

// generateOverlayRolePostUp generates PostUp for Overlay role (selective NAT)
func (g *InterfaceConfigGenerator) generateOverlayRolePostUp(iface *entities.VPNInterface, externalIf string) []string {
	var commands []string

	// Overlay role: Enable forwarding
	commands = append(commands, "sysctl -w net.ipv4.ip_forward=1")
	commands = append(commands, "sysctl -w net.ipv6.conf.all.forwarding=1")

	// Accept forwarding for VPN traffic
	commands = append(commands, fmt.Sprintf("iptables -A FORWARD -i %s -j ACCEPT", iface.Name))
	commands = append(commands, fmt.Sprintf("iptables -A FORWARD -o %s -j ACCEPT", iface.Name))

	// Overlay+Client mode (exit node): Enable NAT for internet routing
	if iface.Mode == entities.InterfaceModeClient && iface.NATConfig != nil && iface.NATConfig.EnableIPv4NAT {
		commands = append(commands, fmt.Sprintf("iptables -t nat -A POSTROUTING -s %s -o %s -j MASQUERADE",
			g.getFirstSubnet(iface.Config.Address), externalIf))
	}

	// Overlay+Server/Hybrid modes: Pure forwarding (no NAT)

	return commands
}

// GeneratePostDown generates PostDown commands based on Role+Mode combination
func (g *InterfaceConfigGenerator) GeneratePostDown(iface *entities.VPNInterface) ([]string, error) {
	var commands []string

	// Get external interface for NAT cleanup
	externalIf := ""
	if iface.NATConfig != nil && iface.NATConfig.ExternalInterface != "" {
		externalIf = iface.NATConfig.ExternalInterface
	}

	if externalIf == "" {
		detectedIf, err := g.externalInterfaceDetector.DetectExternalInterface()
		if err != nil {
			return nil, fmt.Errorf("failed to detect external interface: %w", err)
		}
		externalIf = detectedIf
	}

	// Generate commands based on Role+Mode combination
	switch iface.Role {
	case entities.InterfaceRoleServer:
		commands = g.generateServerRolePostDown(iface, externalIf)
	case entities.InterfaceRoleRouting:
		commands = g.generateRoutingRolePostDown(iface, externalIf)
	case entities.InterfaceRoleOverlay:
		commands = g.generateOverlayRolePostDown(iface, externalIf)
	default:
		return nil, fmt.Errorf("unsupported interface role: %s", iface.Role)
	}

	return commands, nil
}

// generateServerRolePostDown generates PostDown for Server role
func (g *InterfaceConfigGenerator) generateServerRolePostDown(iface *entities.VPNInterface, externalIf string) []string {
	var commands []string

	// Remove NAT rules
	commands = append(commands, fmt.Sprintf("iptables -t nat -D POSTROUTING -s %s -o %s -j MASQUERADE",
		g.getFirstSubnet(iface.Config.Address), externalIf))

	// Remove forwarding rules
	commands = append(commands, fmt.Sprintf("iptables -D FORWARD -i %s -j ACCEPT", iface.Name))
	commands = append(commands, fmt.Sprintf("iptables -D FORWARD -o %s -j ACCEPT", iface.Name))

	// Optional: Remove IPv6 NAT if configured
	if iface.NATConfig != nil && iface.NATConfig.EnableIPv6NAT {
		commands = append(commands, fmt.Sprintf("ip6tables -t nat -D POSTROUTING -s %s -o %s -j MASQUERADE",
			g.getFirstIPv6Subnet(iface.Config.Address), externalIf))
	}

	return commands
}

// generateRoutingRolePostDown generates PostDown for Routing role
func (g *InterfaceConfigGenerator) generateRoutingRolePostDown(iface *entities.VPNInterface, externalIf string) []string {
	var commands []string

	// Remove forwarding rules (no NAT rules to remove)
	commands = append(commands, fmt.Sprintf("iptables -D FORWARD -i %s -j ACCEPT", iface.Name))
	commands = append(commands, fmt.Sprintf("iptables -D FORWARD -o %s -j ACCEPT", iface.Name))

	// Optional: Remove IPv6 NAT if configured
	if iface.NATConfig != nil && iface.NATConfig.EnableIPv6NAT {
		commands = append(commands, fmt.Sprintf("ip6tables -t nat -D POSTROUTING -s %s -o %s -j MASQUERADE",
			g.getFirstIPv6Subnet(iface.Config.Address), externalIf))
	}

	return commands
}

// generateOverlayRolePostDown generates PostDown for Overlay role
func (g *InterfaceConfigGenerator) generateOverlayRolePostDown(iface *entities.VPNInterface, externalIf string) []string {
	var commands []string

	// Remove forwarding rules
	commands = append(commands, fmt.Sprintf("iptables -D FORWARD -i %s -j ACCEPT", iface.Name))
	commands = append(commands, fmt.Sprintf("iptables -D FORWARD -o %s -j ACCEPT", iface.Name))

	// Overlay+Client mode (exit node): Remove NAT
	if iface.Mode == entities.InterfaceModeClient && iface.NATConfig != nil && iface.NATConfig.EnableIPv4NAT {
		commands = append(commands, fmt.Sprintf("iptables -t nat -D POSTROUTING -s %s -o %s -j MASQUERADE",
			g.getFirstSubnet(iface.Config.Address), externalIf))
	}

	return commands
}

// Helper methods

// getFirstSubnet extracts the first subnet from address list
func (g *InterfaceConfigGenerator) getFirstSubnet(addresses []string) string {
	if len(addresses) == 0 {
		return "0.0.0.0/0"
	}

	// Parse CIDR to get network address
	_, ipNet, err := net.ParseCIDR(addresses[0])
	if err != nil {
		return addresses[0]
	}

	return ipNet.String()
}

// getFirstIPv6Subnet extracts the first IPv6 subnet from address list
func (g *InterfaceConfigGenerator) getFirstIPv6Subnet(addresses []string) string {
	for _, addr := range addresses {
		ip, _, err := net.ParseCIDR(addr)
		if err != nil {
			continue
		}
		if ip.To4() == nil { // IPv6
			return addr
		}
	}
	return "::/0"
}

// formatListenPort formats the listen port as string
func (g *InterfaceConfigGenerator) formatListenPort(port int) string {
	if port == 0 {
		return ""
	}
	return fmt.Sprintf("%d", port)
}

// formatMTU formats the MTU as string
func (g *InterfaceConfigGenerator) formatMTU(mtu int) string {
	if mtu == 0 {
		return "1420" // Default WireGuard MTU
	}
	return fmt.Sprintf("%d", mtu)
}

// GenerateWireGuardConfig generates the complete WireGuard configuration file content
func (g *InterfaceConfigGenerator) GenerateWireGuardConfig(config *WireGuardConfig) string {
	var result strings.Builder

	// Write [Interface] section
	result.WriteString("[Interface]\n")
	if config.Interface.PrivateKey != "" {
		result.WriteString(fmt.Sprintf("PrivateKey = %s\n", config.Interface.PrivateKey))
	}

	for _, addr := range config.Interface.Address {
		result.WriteString(fmt.Sprintf("Address = %s\n", addr))
	}

	if config.Interface.ListenPort != "" {
		result.WriteString(fmt.Sprintf("ListenPort = %s\n", config.Interface.ListenPort))
	}

	for _, dns := range config.Interface.DNS {
		result.WriteString(fmt.Sprintf("DNS = %s\n", dns))
	}

	if config.Interface.MTU != "" {
		result.WriteString(fmt.Sprintf("MTU = %s\n", config.Interface.MTU))
	}

	if config.Interface.Table != "" {
		result.WriteString(fmt.Sprintf("Table = %s\n", config.Interface.Table))
	}

	// Write PreUp commands
	for _, cmd := range config.Interface.PreUp {
		result.WriteString(fmt.Sprintf("PreUp = %s\n", cmd))
	}

	// Write PostUp commands
	for _, cmd := range config.Interface.PostUp {
		result.WriteString(fmt.Sprintf("PostUp = %s\n", cmd))
	}

	// Write PreDown commands
	for _, cmd := range config.Interface.PreDown {
		result.WriteString(fmt.Sprintf("PreDown = %s\n", cmd))
	}

	// Write PostDown commands
	for _, cmd := range config.Interface.PostDown {
		result.WriteString(fmt.Sprintf("PostDown = %s\n", cmd))
	}

	// Write [Peer] sections
	for _, peer := range config.Peers {
		result.WriteString("\n[Peer]\n")
		result.WriteString(fmt.Sprintf("PublicKey = %s\n", peer.PublicKey))

		if peer.PresharedKey != "" {
			result.WriteString(fmt.Sprintf("PresharedKey = %s\n", peer.PresharedKey))
		}

		if len(peer.AllowedIPs) > 0 {
			result.WriteString(fmt.Sprintf("AllowedIPs = %s\n", strings.Join(peer.AllowedIPs, ", ")))
		}

		if peer.Endpoint != "" {
			result.WriteString(fmt.Sprintf("Endpoint = %s\n", peer.Endpoint))
		}

		if peer.PersistentKeepalive != "" && peer.PersistentKeepalive != "0" {
			result.WriteString(fmt.Sprintf("PersistentKeepalive = %s\n", peer.PersistentKeepalive))
		}
	}

	return result.String()
}

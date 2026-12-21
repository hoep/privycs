package config

import (
	"context"
	"fmt"
	"net"
	"strings"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// InterfaceConfigGenerator generates WireGuard interface configurations
// with Role+Mode awareness for all 9 combinations
type InterfaceConfigGenerator struct {
	externalInterfaceDetector ExternalInterfaceDetector
	firewallGenerator         *FirewallRuleGenerator
}

// PeerAccessInfo contains peer and access control information for firewall rules
type PeerAccessInfo struct {
	Peer               *PeerInfo
	DeniedNetworks     []Network
	AccessRestrictions []AccessRestriction
	NetworkMap         map[string]Network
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
		firewallGenerator:         NewFirewallRuleGenerator(),
	}
}

// GenerateInterfaceConfig generates complete WireGuard interface configuration
// with Role+Mode aware PostUp/PostDown commands
// validateInterfaceBasics performs basic validation on interface parameters
func (g *InterfaceConfigGenerator) validateInterfaceBasics(iface *entities.VPNInterface) error {
	if iface == nil {
		return fmt.Errorf("interface cannot be nil")
	}
	if err := entities.ValidateInterfaceRole(iface.Role); err != nil {
		return fmt.Errorf("invalid interface role: %w", err)
	}
	if err := entities.ValidateInterfaceMode(iface.Mode); err != nil {
		return fmt.Errorf("invalid interface mode: %w", err)
	}
	// Peer validation (hasEndpoints) is the API handler's job during Create —
	// it knows the actual peer list. The generator only builds the [Interface]
	// block and never sees peers, so it cannot meaningfully validate the
	// Role×Mode×endpoint triple.
	//
	// The previous version called ValidateRoleModeCombination with
	// hasEndpoints=true "to skip the peer-count check", but that's wrong:
	// mode=server explicitly fails when hasEndpoints=true (because servers
	// must NOT have peer endpoints — peers connect to them). That made every
	// server-mode interface unbuildable through this path.
	//
	// We still validate the ListenPort/Mode invariants directly here so
	// nonsensical inputs don't reach config emission.
	switch iface.Mode {
	case entities.InterfaceModeServer:
		if iface.Config.ListenPort == 0 {
			return fmt.Errorf("invalid Role×Mode combination: server mode requires ListenPort")
		}
	case entities.InterfaceModeClient:
		if iface.Config.ListenPort != 0 {
			return fmt.Errorf("invalid Role×Mode combination: client mode should not have ListenPort set")
		}
	case entities.InterfaceModeHybrid:
		if iface.Config.ListenPort == 0 {
			return fmt.Errorf("invalid Role×Mode combination: hybrid mode requires ListenPort")
		}
	}
	return nil
}

func (g *InterfaceConfigGenerator) GenerateInterfaceConfig(iface *entities.VPNInterface) (*WireGuardConfig, error) {
	if err := g.validateInterfaceBasics(iface); err != nil {
		return nil, err
	}

	config := &WireGuardConfig{
		Interface: WireGuardInterface{
			PrivateKey: iface.Config.PrivateKey,
			Address:    iface.Config.Address,
			ListenPort: g.formatListenPort(iface.Config.ListenPort),
			DNS:        iface.Config.DNS,
			MTU:        g.formatMTU(iface.Config.MTU),
			Table:      iface.Config.Table,
			FwMark:     g.formatFwMark(iface.Config.FwMark),

			// AmneziaWG passes through unchanged from the domain entity.
			// The config-file writer (writeInterfaceNetworkFields) emits
			// the AWG-specific fields when ObfuscationEnabled=true; when
			// false the resulting [Interface] block is byte-identical to
			// pre-AWG output.
			ObfuscationEnabled: iface.Config.ObfuscationEnabled,
			Obfuscation:        iface.Config.Obfuscation,
		},
		Peers: []WireGuardPeer{},
	}

	// Generate Role+Mode specific PreDown/PostUp/PostDown commands.
	// PreDown gets interface-bound cleanup (ip route del with dev %i, sysctl
	// resets) because wg-quick / awg-quick deletes the link BEFORE PostDown
	// runs — by that point dev-based commands fail with "Cannot find device".
	// PostDown keeps iptables -D rules because iptables matches by rule-text
	// string and works fine after the link is gone.
	postUp, err := g.GeneratePostUp(iface)
	if err != nil {
		return nil, fmt.Errorf("failed to generate PostUp commands: %w", err)
	}
	config.Interface.PostUp = postUp

	preDown, err := g.GeneratePreDown(iface)
	if err != nil {
		return nil, fmt.Errorf("failed to generate PreDown commands: %w", err)
	}
	config.Interface.PreDown = preDown

	postDown, err := g.GeneratePostDown(iface)
	if err != nil {
		return nil, fmt.Errorf("failed to generate PostDown commands: %w", err)
	}
	config.Interface.PostDown = postDown

	// Append user-supplied custom hooks after the auto-generated ones.
	config.Interface.PreUp = iface.Config.PreUp
	if len(iface.Config.PostUp) > 0 {
		config.Interface.PostUp = append(config.Interface.PostUp, iface.Config.PostUp...)
	}
	if len(iface.Config.PreDown) > 0 {
		config.Interface.PreDown = append(config.Interface.PreDown, iface.Config.PreDown...)
	}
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
	case entities.InterfaceRoleOverlayProviders:
		// Overlay providers: outgoing connections to VPN providers, no NAT needed
		commands = g.generateOverlayProvidersRolePostUp(iface, externalIf)
	case entities.InterfaceRoleOverlayClients:
		// Overlay clients: clients connect here, NAT enabled + local routing fixes
		commands = g.generateOverlayClientsRolePostUp(iface, externalIf)
	default:
		return nil, fmt.Errorf("unsupported interface role: %s", iface.Role)
	}

	return commands, nil
}

// generateServerRolePostUp generates PostUp for Server role (always NAT).
// Uses %i for interface name so the conf is rename-safe (wg-quick/awg-quick
// substitute %i with the actual interface name at execution time).
func (g *InterfaceConfigGenerator) generateServerRolePostUp(iface *entities.VPNInterface, externalIf string) []string {
	var commands []string

	// Server role ALWAYS enables IPv4 forwarding and NAT (all modes)
	commands = append(commands, "sysctl -w net.ipv4.ip_forward=1")
	commands = append(commands, "sysctl -w net.ipv6.conf.all.forwarding=1")

	// IPv4 / IPv6 MASQUERADE follow the interface's NAT switches. Without a
	// NAT config both stay on (the previous behaviour). Before, the switches
	// were shown for this role but ignored: MASQUERADE was always set.
	natV4, natV6 := serverRoleNAT(iface)
	ipv4Subnet := g.getFirstSubnet(iface.Config.Address)
	if natV4 {
		commands = append(commands, fmt.Sprintf("iptables -t nat -A POSTROUTING -s %s -o %s -j MASQUERADE",
			ipv4Subnet, externalIf))
	}
	ipv6Subnet := g.getFirstIPv6Subnet(iface.Config.Address)
	if natV6 && ipv6Subnet != "" {
		commands = append(commands, fmt.Sprintf("ip6tables -t nat -A POSTROUTING -s %s -o %s -j MASQUERADE",
			ipv6Subnet, externalIf))
	}

	// Accept forwarding for VPN traffic (IPv4 + IPv6 dual-stack)
	commands = append(commands, "iptables -A FORWARD -i %i -j ACCEPT")
	commands = append(commands, "iptables -A FORWARD -o %i -j ACCEPT")
	commands = append(commands, "ip6tables -A FORWARD -i %i -j ACCEPT")
	commands = append(commands, "ip6tables -A FORWARD -o %i -j ACCEPT")

	return commands
}

// generateRoutingRolePostUp generates PostUp for Routing role (NO NAT)
func (g *InterfaceConfigGenerator) generateRoutingRolePostUp(iface *entities.VPNInterface, externalIf string) []string {
	var commands []string

	// Routing role: Enable forwarding but NO NAT (preserves source IPs)
	commands = append(commands, "sysctl -w net.ipv4.ip_forward=1")
	commands = append(commands, "sysctl -w net.ipv6.conf.all.forwarding=1")

	// Accept forwarding for VPN traffic — IPv4 + IPv6 (but NO MASQUERADE).
	// INSERT at the top (-I FORWARD 1), NOT append (-A): the FORWARD chain starts
	// with the PRIVYCS-ACCESS ACL (per-client default-deny). Appended ACCEPTs land
	// AFTER it, so the ACL drops site-to-site/routing traffic before reaching them.
	// Inserting first lets routed traffic through. PostDown's -D matches by spec
	// regardless of position, so cleanup is unaffected.
	commands = append(commands, "iptables -I FORWARD 1 -i %i -j ACCEPT")
	commands = append(commands, "iptables -I FORWARD 1 -o %i -j ACCEPT")
	commands = append(commands, "ip6tables -I FORWARD 1 -i %i -j ACCEPT")
	commands = append(commands, "ip6tables -I FORWARD 1 -o %i -j ACCEPT")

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

	// Accept forwarding for VPN traffic (IPv4 + IPv6)
	commands = append(commands, "iptables -A FORWARD -i %i -j ACCEPT")
	commands = append(commands, "iptables -A FORWARD -o %i -j ACCEPT")
	commands = append(commands, "ip6tables -A FORWARD -i %i -j ACCEPT")
	commands = append(commands, "ip6tables -A FORWARD -o %i -j ACCEPT")

	// Overlay+Client mode (exit node): Enable NAT for internet routing
	if iface.Mode == entities.InterfaceModeClient && iface.NATConfig != nil && iface.NATConfig.EnableIPv4NAT {
		commands = append(commands, fmt.Sprintf("iptables -t nat -A POSTROUTING -s %s -o %s -j MASQUERADE",
			g.getFirstSubnet(iface.Config.Address), externalIf))
	}
	// Overlay+Client mode: IPv6 NAT if configured
	if iface.Mode == entities.InterfaceModeClient && iface.NATConfig != nil && iface.NATConfig.EnableIPv6NAT {
		commands = append(commands, fmt.Sprintf("ip6tables -t nat -A POSTROUTING -s %s -o %s -j MASQUERADE",
			g.getFirstIPv6Subnet(iface.Config.Address), externalIf))
	}

	return commands
}

// GeneratePreDown generates PreDown commands — interface-bound cleanup that
// must run BEFORE the link disappears. wg-quick / awg-quick semantics:
//
//	PreDown hooks   ← run first, interface still up
//	ip link delete  ← kernel removes interface; kernel auto-drops dev-bound routes
//	(internal DNS + iptables cleanup the tool does itself)
//	PostDown hooks  ← run last, interface is gone (so `ip route del dev <iface>`
//	                  fails with "Cannot find device")
//
// Anything that references the live device via `dev %i` belongs in PreDown.
// Per-interface sysctl resets (`net.ipv4.conf.%i.X`) live here too — once
// the link is gone, /proc/sys/net/ipv4/conf/<iface>/ disappears.
func (g *InterfaceConfigGenerator) GeneratePreDown(iface *entities.VPNInterface) ([]string, error) {
	var commands []string
	switch iface.Role {
	case entities.InterfaceRoleServer,
		entities.InterfaceRoleRouting,
		entities.InterfaceRoleOverlay,
		entities.InterfaceRoleOverlayProviders:
		// These roles don't add any `dev %i` cleanup currently.
	case entities.InterfaceRoleOverlayClients:
		commands = g.generateOverlayClientsRolePreDown(iface)
	default:
		return nil, fmt.Errorf("unsupported interface role: %s", iface.Role)
	}
	return commands, nil
}

// generateOverlayClientsRolePreDown removes the table-100 routes BEFORE the
// link is deleted. Old code did this in PostDown with `|| true` because
// the kernel had already cleared the routes when the interface went away —
// noisy and diagnostic-hostile. Doing it in PreDown removes both the routes
// and the need for the swallow.
func (g *InterfaceConfigGenerator) generateOverlayClientsRolePreDown(iface *entities.VPNInterface) []string {
	var commands []string
	interfaceSubnet := g.getFirstSubnet(iface.Config.Address)
	commands = append(commands, fmt.Sprintf("ip route del %s dev %%i scope link table 100", interfaceSubnet))
	ipv6Subnet := g.getFirstIPv6Subnet(iface.Config.Address)
	if ipv6Subnet != "" {
		commands = append(commands, fmt.Sprintf("ip -6 route del %s dev %%i scope link table 100", ipv6Subnet))
	}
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
	case entities.InterfaceRoleOverlayProviders:
		// Overlay providers: minimal cleanup (no NAT rules to remove)
		commands = g.generateOverlayProvidersRolePostDown(iface, externalIf)
	case entities.InterfaceRoleOverlayClients:
		// Overlay clients: NAT cleanup + routing table 100 cleanup
		commands = g.generateOverlayClientsRolePostDown(iface, externalIf)
	default:
		return nil, fmt.Errorf("unsupported interface role: %s", iface.Role)
	}

	return commands, nil
}

// generateServerRolePostDown generates PostDown for Server role.
// iptables -D matches rules by their string content, so it works after the
// interface link has been deleted. No `|| true` needed.
func (g *InterfaceConfigGenerator) generateServerRolePostDown(iface *entities.VPNInterface, externalIf string) []string {
	var commands []string

	// Remove the NAT rules PostUp added (same switches as PostUp).
	natV4, natV6 := serverRoleNAT(iface)
	if natV4 {
		commands = append(commands, fmt.Sprintf("iptables -t nat -D POSTROUTING -s %s -o %s -j MASQUERADE",
			g.getFirstSubnet(iface.Config.Address), externalIf))
	}

	// Remove forwarding rules (IPv4 + IPv6)
	commands = append(commands, "iptables -D FORWARD -i %i -j ACCEPT")
	commands = append(commands, "iptables -D FORWARD -o %i -j ACCEPT")
	commands = append(commands, "ip6tables -D FORWARD -i %i -j ACCEPT")
	commands = append(commands, "ip6tables -D FORWARD -o %i -j ACCEPT")

	if ipv6Subnet := g.getFirstIPv6Subnet(iface.Config.Address); natV6 && ipv6Subnet != "" {
		commands = append(commands, fmt.Sprintf("ip6tables -t nat -D POSTROUTING -s %s -o %s -j MASQUERADE",
			ipv6Subnet, externalIf))
	}

	return commands
}

// generateRoutingRolePostDown generates PostDown for Routing role
func (g *InterfaceConfigGenerator) generateRoutingRolePostDown(iface *entities.VPNInterface, externalIf string) []string {
	var commands []string

	// Remove forwarding rules (IPv4 + IPv6, no NAT rules to remove)
	commands = append(commands, "iptables -D FORWARD -i %i -j ACCEPT")
	commands = append(commands, "iptables -D FORWARD -o %i -j ACCEPT")
	commands = append(commands, "ip6tables -D FORWARD -i %i -j ACCEPT")
	commands = append(commands, "ip6tables -D FORWARD -o %i -j ACCEPT")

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

	// Remove forwarding rules (IPv4 + IPv6)
	commands = append(commands, "iptables -D FORWARD -i %i -j ACCEPT")
	commands = append(commands, "iptables -D FORWARD -o %i -j ACCEPT")
	commands = append(commands, "ip6tables -D FORWARD -i %i -j ACCEPT")
	commands = append(commands, "ip6tables -D FORWARD -o %i -j ACCEPT")

	// Overlay+Client mode (exit node): Remove NAT
	if iface.Mode == entities.InterfaceModeClient && iface.NATConfig != nil && iface.NATConfig.EnableIPv4NAT {
		commands = append(commands, fmt.Sprintf("iptables -t nat -D POSTROUTING -s %s -o %s -j MASQUERADE",
			g.getFirstSubnet(iface.Config.Address), externalIf))
	}
	if iface.Mode == entities.InterfaceModeClient && iface.NATConfig != nil && iface.NATConfig.EnableIPv6NAT {
		commands = append(commands, fmt.Sprintf("ip6tables -t nat -D POSTROUTING -s %s -o %s -j MASQUERADE",
			g.getFirstIPv6Subnet(iface.Config.Address), externalIf))
	}

	return commands
}

// generateOverlayProvidersRolePostUp generates PostUp for OverlayProviders role
// OverlayProviders are outgoing connections to external VPN providers - NO NAT needed
// (the provider handles NAT on their side)
func (g *InterfaceConfigGenerator) generateOverlayProvidersRolePostUp(iface *entities.VPNInterface, externalIf string) []string {
	var commands []string

	// Enable IP forwarding for traffic routing
	commands = append(commands, "sysctl -w net.ipv4.ip_forward=1")
	commands = append(commands, "sysctl -w net.ipv6.conf.all.forwarding=1")

	// Accept forwarding for VPN traffic — IPv4 + IPv6 (no NAT - provider handles it)
	commands = append(commands, "iptables -A FORWARD -i %i -j ACCEPT")
	commands = append(commands, "iptables -A FORWARD -o %i -j ACCEPT")
	commands = append(commands, "ip6tables -A FORWARD -i %i -j ACCEPT")
	commands = append(commands, "ip6tables -A FORWARD -o %i -j ACCEPT")

	return commands
}

// generateOverlayProvidersRolePostDown generates PostDown for OverlayProviders role
func (g *InterfaceConfigGenerator) generateOverlayProvidersRolePostDown(iface *entities.VPNInterface, externalIf string) []string {
	var commands []string

	// Remove forwarding rules — IPv4 + IPv6 (no NAT rules to remove)
	commands = append(commands, "iptables -D FORWARD -i %i -j ACCEPT")
	commands = append(commands, "iptables -D FORWARD -o %i -j ACCEPT")
	commands = append(commands, "ip6tables -D FORWARD -i %i -j ACCEPT")
	commands = append(commands, "ip6tables -D FORWARD -o %i -j ACCEPT")

	return commands
}

// generateOverlayClientsRolePostUp generates PostUp for OverlayClients role
// OverlayClients are like Server role (NAT enabled) but need additional sysctl
// and routing fixes to allow connectivity to the server's own local IP
func (g *InterfaceConfigGenerator) generateOverlayClientsRolePostUp(iface *entities.VPNInterface, externalIf string) []string {
	var commands []string

	// Start with server role commands (IP forwarding, NAT, FORWARD rules)
	commands = g.generateServerRolePostUp(iface, externalIf)

	// CRITICAL FIX: Allow interface to accept packets destined to local IPs
	// Without this, packets from overlay clients to server's own IP (e.g., 10.100.10.150) are dropped
	commands = append(commands, "sysctl -w net.ipv4.conf.%i.accept_local=1")
	commands = append(commands, "sysctl -w net.ipv4.conf.%i.route_localnet=1")

	// CRITICAL FIX: Add route to routing table 100 for this interface's subnet
	// This fixes asymmetric routing when server replies to overlay clients
	// (server's local IP 10.100.10.150 has policy routing that uses table 100)
	interfaceSubnet := g.getFirstSubnet(iface.Config.Address)
	commands = append(commands, fmt.Sprintf("ip route add %s dev %%i scope link table 100", interfaceSubnet))

	// IPv6 routing table 100 entry for dual-stack overlay clients
	ipv6Subnet := g.getFirstIPv6Subnet(iface.Config.Address)
	if ipv6Subnet != "" {
		commands = append(commands, fmt.Sprintf("ip -6 route add %s dev %%i scope link table 100", ipv6Subnet))
	}

	return commands
}

// generateOverlayClientsRolePostDown generates PostDown for OverlayClients role.
// Note: interface-bound cleanup (ip route del with dev %i) lives in PreDown
// for this role — see generateOverlayClientsRolePreDown. Only the iptables
// FORWARD/NAT removal remains here, which works fine after the link is gone.
func (g *InterfaceConfigGenerator) generateOverlayClientsRolePostDown(iface *entities.VPNInterface, externalIf string) []string {
	// Cleanup NAT and FORWARD rules using server role cleanup.
	return g.generateServerRolePostDown(iface, externalIf)
}

// Helper methods

// getFirstSubnet extracts the first subnet from address list
func (g *InterfaceConfigGenerator) getFirstSubnet(addresses []string) string {
	if len(addresses) == 0 {
		return "0.0.0.0/0"
	}

	for _, addr := range addresses {
		ip, ipNet, err := net.ParseCIDR(addr)
		if err != nil || ip.To4() == nil {
			continue
		}

		// For NAT MASQUERADE, a /32 host address is useless — it only covers
		// the server itself, not the clients. Widen to /24 so all peers in the
		// subnet are NATed.
		ones, _ := ipNet.Mask.Size()
		if ones == 32 {
			ipNet.Mask = net.CIDRMask(24, 32)
			ipNet.IP = ipNet.IP.Mask(ipNet.Mask)
		}

		return ipNet.String()
	}

	return "0.0.0.0/0"
}

// getFirstIPv6Subnet extracts the first IPv6 network subnet from address list.
// Returns the network address (e.g. fd43:43:45::/64), not the host address.
func (g *InterfaceConfigGenerator) getFirstIPv6Subnet(addresses []string) string {
	for _, addr := range addresses {
		ip, ipNet, err := net.ParseCIDR(addr)
		if err != nil {
			continue
		}
		if ip.To4() == nil { // IPv6
			return ipNet.String()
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
// writeInterfaceSection writes the [Interface] section of WireGuard config
func (g *InterfaceConfigGenerator) writeInterfaceSection(result *strings.Builder, iface WireGuardInterface) {
	result.WriteString("[Interface]\n")
	if iface.PrivateKey != "" {
		result.WriteString(fmt.Sprintf("PrivateKey = %s\n", iface.PrivateKey))
	}
	for _, addr := range iface.Address {
		result.WriteString(fmt.Sprintf("Address = %s\n", addr))
	}
	if iface.ListenPort != "" {
		result.WriteString(fmt.Sprintf("ListenPort = %s\n", iface.ListenPort))
	}
	for _, dns := range iface.DNS {
		result.WriteString(fmt.Sprintf("DNS = %s\n", dns))
	}
	if iface.MTU != "" {
		result.WriteString(fmt.Sprintf("MTU = %s\n", iface.MTU))
	}
	if iface.Table != "" {
		result.WriteString(fmt.Sprintf("Table = %s\n", iface.Table))
	}
	if iface.FwMark != "" {
		result.WriteString(fmt.Sprintf("FwMark = %s\n", iface.FwMark))
	}
	// AmneziaWG obfuscation fields. Empty when ObfuscationEnabled=false
	// or Obfuscation=nil — i.e. the default vanilla-WG path emits zero
	// extra bytes here (back-compat).
	if iface.ObfuscationEnabled && iface.Obfuscation != nil {
		result.WriteString(iface.Obfuscation.RenderInterfaceFields())
	}
	for _, cmd := range iface.PreUp {
		result.WriteString(fmt.Sprintf("PreUp = %s\n", cmd))
	}
	for _, cmd := range iface.PostUp {
		result.WriteString(fmt.Sprintf("PostUp = %s\n", cmd))
	}
	for _, cmd := range iface.PreDown {
		result.WriteString(fmt.Sprintf("PreDown = %s\n", cmd))
	}
	for _, cmd := range iface.PostDown {
		result.WriteString(fmt.Sprintf("PostDown = %s\n", cmd))
	}
}

// writePeerSection writes a single [Peer] section of WireGuard config
func (g *InterfaceConfigGenerator) writePeerSection(result *strings.Builder, peer WireGuardPeer) {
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

func (g *InterfaceConfigGenerator) GenerateWireGuardConfig(config *WireGuardConfig) string {
	var result strings.Builder
	g.writeInterfaceSection(&result, config.Interface)
	for _, peer := range config.Peers {
		g.writePeerSection(&result, peer)
	}
	return result.String()
}

// ============================================================================
// FIREWALL INTEGRATION (Task 5.5.3 Day 2)
// ============================================================================

// GeneratePostUpWithFirewall generates PostUp commands with integrated firewall rules
// This provides Defense-in-Depth security by adding iptables DENY/REJECT rules
//
// Parameters:
//   - ctx: Context for cancellation
//   - iface: VPN interface configuration
//   - peerAccessInfo: List of peer access information for firewall rules
//
// Returns:
//   - []string: Complete PostUp commands with firewall rules properly ordered
//   - error: If generation fails
//
// Rule ordering:
//  1. sysctl (IP forwarding enablement)
//  2. DENY rules (highest priority, inserted at position 1)
//  3. Protocol restriction rules (ACCEPT + conditional REJECT)
//  4. General FORWARD rules (broader ACCEPT)
//  5. NAT rules (POSTROUTING, MASQUERADE)
func (g *InterfaceConfigGenerator) GeneratePostUpWithFirewall(ctx context.Context, iface *entities.VPNInterface, peerAccessInfo []PeerAccessInfo) ([]string, error) {
	// Generate base PostUp commands (without firewall rules)
	basePostUp, err := g.GeneratePostUp(iface)
	if err != nil {
		return nil, fmt.Errorf("failed to generate base PostUp: %w", err)
	}

	// Generate firewall rules for all peers
	var allDenyRules []string
	var allProtocolRules []string

	for _, peerInfo := range peerAccessInfo {
		if peerInfo.Peer == nil {
			continue
		}

		// Generate DENY rules for this peer
		denyRules := g.firewallGenerator.GenerateDenyRules(peerInfo.Peer, peerInfo.DeniedNetworks)
		allDenyRules = append(allDenyRules, denyRules...)

		// Generate protocol restriction rules for this peer
		protocolRules := g.firewallGenerator.GenerateProtocolRestrictionRules(
			peerInfo.Peer,
			peerInfo.AccessRestrictions,
			peerInfo.NetworkMap,
		)
		allProtocolRules = append(allProtocolRules, protocolRules...)
	}

	// Integrate firewall rules with base PostUp commands
	integratedCommands := g.firewallGenerator.IntegrateWithPostUp(basePostUp, allDenyRules, allProtocolRules)

	return integratedCommands, nil
}

// GeneratePostDownWithFirewall generates PostDown commands with firewall cleanup
// This ensures all firewall rules are removed when the interface goes down
//
// Parameters:
//   - ctx: Context for cancellation
//   - iface: VPN interface configuration
//   - peerAccessInfo: List of peer access information for firewall cleanup
//
// Returns:
//   - []string: Complete PostDown commands with firewall cleanup
//   - error: If generation fails
func (g *InterfaceConfigGenerator) GeneratePostDownWithFirewall(ctx context.Context, iface *entities.VPNInterface, peerAccessInfo []PeerAccessInfo) ([]string, error) {
	// Generate base PostDown commands
	basePostDown, err := g.GeneratePostDown(iface)
	if err != nil {
		return nil, fmt.Errorf("failed to generate base PostDown: %w", err)
	}

	// Generate firewall cleanup rules for all peers
	var cleanupCommands []string

	for _, peerInfo := range peerAccessInfo {
		if peerInfo.Peer == nil {
			continue
		}

		// Generate cleanup rules for this peer
		cleanup := g.firewallGenerator.GeneratePostDownCleanup(
			peerInfo.Peer,
			peerInfo.DeniedNetworks,
			peerInfo.AccessRestrictions,
			peerInfo.NetworkMap,
		)
		cleanupCommands = append(cleanupCommands, cleanup...)
	}

	// Combine base PostDown with firewall cleanup
	allCommands := append([]string{}, cleanupCommands...)
	allCommands = append(allCommands, basePostDown...)

	return allCommands, nil
}

// ValidateFirewallIntegration validates that firewall rules are correctly integrated
// This performs safety checks before deploying configuration
//
// Parameters:
//   - postUpCommands: PostUp commands to validate
//
// Returns:
//   - []error: List of validation errors (empty if valid)
func (g *InterfaceConfigGenerator) ValidateFirewallIntegration(postUpCommands []string) []error {
	return g.firewallGenerator.ValidateFirewallRules(postUpCommands)
}

// formatFwMark renders the firewall mark; 0 means "not set" (left out).
func (g *InterfaceConfigGenerator) formatFwMark(mark int) string {
	if mark <= 0 {
		return ""
	}
	return fmt.Sprintf("%d", mark)
}

// serverRoleNAT returns whether the server/overlay_clients PostUp sets IPv4
// and IPv6 MASQUERADE: the NAT switches when a NAT config is given, both on
// otherwise.
func serverRoleNAT(iface *entities.VPNInterface) (v4, v6 bool) {
	if iface.NATConfig == nil {
		return true, true
	}
	return iface.NATConfig.EnableIPv4NAT, iface.NATConfig.EnableIPv6NAT
}

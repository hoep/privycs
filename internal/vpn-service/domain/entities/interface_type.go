package entities

import (
	"fmt"
	"time"
)

// InterfaceRole represents the business purpose of a VPN interface (What)
// This defines WHAT the interface is used for
type InterfaceRole string

const (
	// InterfaceRoleServer: Full-tunnel Internet VPN with NAT
	// - Full internet routing (0.0.0.0/0)
	// - IPv4 NAT enabled via MASQUERADE
	// - Client → VPN Server → Internet
	// - Typical use case: Remote access VPN, privacy VPN
	InterfaceRoleServer InterfaceRole = "server"

	// InterfaceRoleRouting: Site-to-site routing without NAT
	// - Specific subnet routing (e.g., 192.168.1.0/24 ↔ 10.0.0.0/24)
	// - NO IPv4 NAT (preserves source IPs for internal routing)
	// - IPv6 NAT may be enabled for private → public translations
	// - Typical use case: Office-to-office VPN, branch connectivity, Router1
	InterfaceRoleRouting InterfaceRole = "routing"

	// InterfaceRoleOverlay: Multi-hop overlay network
	// - Used for linked interface pairs in multi-hop VPN chains
	// - Forwards traffic between VPN interfaces (wg0 → wg1)
	// - Selective NAT based on position (entry/bridge/exit)
	// - Typical use case: Privacy chains (double/triple VPN)
	InterfaceRoleOverlay InterfaceRole = "overlay"

	// InterfaceRoleOverlayProviders: External VPN provider connections
	// - Peers are external VPN providers (Mullvad, NordVPN, etc.)
	// - Outgoing connections only (client mode)
	// - NO NAT (provider handles it)
	// - Typical use case: Connect to commercial VPN services
	InterfaceRoleOverlayProviders InterfaceRole = "overlay_providers"

	// InterfaceRoleOverlayClients: Client-facing server for overlay routing
	// - Clients connect here, traffic routed through overlay_providers
	// - Server mode with NAT enabled
	// - Links to overlay_providers interface via overlay_provider_interface_id
	// - Typical use case: Your clients using external VPN providers
	InterfaceRoleOverlayClients InterfaceRole = "overlay_clients"
)

// InterfaceMode represents the connectivity mode of a VPN interface (How)
// This defines HOW connections are established
type InterfaceMode string

const (
	// InterfaceModeServer: Accepts incoming connections only
	// - ListenPort MUST be set
	// - Peers should NOT have Endpoints
	// - Use case: Hub in hub-and-spoke, classic VPN server
	InterfaceModeServer InterfaceMode = "server"

	// InterfaceModeClient: Initiates outgoing connections only
	// - ListenPort MUST NOT be set (or = 0)
	// - At least one Peer MUST have Endpoint
	// - Use case: Spoke in hub-and-spoke, roaming client
	InterfaceModeClient InterfaceMode = "client"

	// InterfaceModeHybrid: Bidirectional (both server and client)
	// - ListenPort MUST be set (accepts connections)
	// - At least one Peer MUST have Endpoint (initiates connections)
	// - Use case: Mesh node (Router1!), cascaded VPN, bridge node
	InterfaceModeHybrid InterfaceMode = "hybrid"
)

// InterfaceType is kept for backward compatibility
// DEPRECATED: Use InterfaceRole instead
type InterfaceType = InterfaceRole

const (
	// DEPRECATED: Use InterfaceRoleServer
	InterfaceTypeServer = InterfaceRoleServer
	// DEPRECATED: Use InterfaceRoleRouting
	InterfaceTypeRouting = InterfaceRoleRouting
	// DEPRECATED: Use InterfaceRoleOverlay
	InterfaceTypeOverlay = InterfaceRoleOverlay
)

// NATConfig represents Network Address Translation configuration for an interface
// NAT behavior varies based on InterfaceType to support different networking scenarios
type NATConfig struct {
	ID                  string        `json:"id"`
	InterfaceID         string        `json:"interface_id"`
	EnableIPv4NAT       bool          `json:"enable_ipv4_nat"`
	EnableIPv6NAT       bool          `json:"enable_ipv6_nat"`
	MasqueradeInterface string        `json:"masquerade_interface"` // e.g., "eth0", "wg1"
	ExternalInterface   string        `json:"external_interface"`   // Auto-detected or manually specified
	SourceNATRules      []string      `json:"source_nat_rules,omitempty"`
	DestinationNATRules []string      `json:"destination_nat_rules,omitempty"`
	CreatedAt           time.Time     `json:"created_at"`
	UpdatedAt           time.Time     `json:"updated_at"`
}

// NewNATConfig creates a NATConfig with defaults based on interface type
// This implements automatic configuration logic to reduce manual setup
func NewNATConfig(interfaceID string, interfaceType InterfaceType, externalInterface string) (*NATConfig, error) {
	if interfaceID == "" {
		return nil, fmt.Errorf("interface_id cannot be empty")
	}

	now := time.Now().UTC()
	natConfig := &NATConfig{
		ID:                generateNATConfigID(interfaceID),
		InterfaceID:       interfaceID,
		ExternalInterface: externalInterface,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	// Configure NAT based on interface type
	switch interfaceType {
	case InterfaceTypeServer:
		// Full-tunnel server: ALWAYS enable IPv4 NAT for internet routing
		natConfig.enableIPv4NAT(externalInterface)

	case InterfaceTypeRouting:
		// Site-to-site routing: NO IPv4 NAT (preserve source IPs)
		// IPv6 NAT may be enabled for private → public translations
		natConfig.enableIPv6NAT()

	case InterfaceTypeOverlay:
		// Overlay network: Selective NAT based on privacy requirements
		// Default: NO NAT (pure forwarding between VPN interfaces)
		// No action needed, defaults are already false

	default:
		return nil, fmt.Errorf("unsupported interface type: %s", interfaceType)
	}

	return natConfig, nil
}

// enableIPv4NAT is a private helper to enable IPv4 NAT during initialization
func (n *NATConfig) enableIPv4NAT(externalInterface string) {
	n.EnableIPv4NAT = true
	n.MasqueradeInterface = externalInterface
	n.SourceNATRules = []string{
		fmt.Sprintf("iptables -t nat -A POSTROUTING -o %s -j MASQUERADE", externalInterface),
	}
}

// enableIPv6NAT is a private helper to enable IPv6 NAT during initialization
func (n *NATConfig) enableIPv6NAT() {
	n.EnableIPv6NAT = true
}

// SetIPv4NAT enables or disables IPv4 Network Address Translation
func (n *NATConfig) SetIPv4NAT(enable bool, externalInterface string) error {
	if enable {
		if externalInterface == "" {
			return fmt.Errorf("external interface cannot be empty when enabling NAT")
		}
		n.EnableIPv4NAT = true
		n.MasqueradeInterface = externalInterface
		n.SourceNATRules = []string{
			fmt.Sprintf("iptables -t nat -A POSTROUTING -o %s -j MASQUERADE", externalInterface),
		}
	} else {
		n.EnableIPv4NAT = false
		n.MasqueradeInterface = ""
		n.SourceNATRules = []string{}
	}
	n.UpdatedAt = time.Now().UTC()
	return nil
}

// SetIPv6NAT enables or disables IPv6 Network Address Translation
func (n *NATConfig) SetIPv6NAT(enable bool, externalInterface string) error {
	if enable && externalInterface == "" {
		return fmt.Errorf("external interface cannot be empty when enabling IPv6 NAT")
	}

	n.EnableIPv6NAT = enable
	n.UpdatedAt = time.Now().UTC()
	return nil
}

// AddSourceNATRule adds a custom SNAT rule
func (n *NATConfig) AddSourceNATRule(rule string) error {
	if rule == "" {
		return fmt.Errorf("NAT rule cannot be empty")
	}

	n.SourceNATRules = append(n.SourceNATRules, rule)
	n.UpdatedAt = time.Now().UTC()
	return nil
}

// AddDestinationNATRule adds a custom DNAT rule (for port forwarding)
func (n *NATConfig) AddDestinationNATRule(rule string) error {
	if rule == "" {
		return fmt.Errorf("NAT rule cannot be empty")
	}

	n.DestinationNATRules = append(n.DestinationNATRules, rule)
	n.UpdatedAt = time.Now().UTC()
	return nil
}

// ValidateInterfaceRole validates that the interface role is supported
func ValidateInterfaceRole(role InterfaceRole) error {
	switch role {
	case InterfaceRoleServer, InterfaceRoleRouting, InterfaceRoleOverlay, InterfaceRoleOverlayProviders, InterfaceRoleOverlayClients:
		return nil
	default:
		return fmt.Errorf("unsupported interface role: %s (valid roles: server, routing, overlay, overlay_providers, overlay_clients)", role)
	}
}

// ValidateInterfaceMode validates that the interface mode is supported
func ValidateInterfaceMode(mode InterfaceMode) error {
	switch mode {
	case InterfaceModeServer, InterfaceModeClient, InterfaceModeHybrid:
		return nil
	default:
		return fmt.Errorf("unsupported interface mode: %s (valid modes: server, client, hybrid)", mode)
	}
}

// ValidateInterfaceType validates that the interface type is supported
// DEPRECATED: Use ValidateInterfaceRole instead
func ValidateInterfaceType(interfaceType InterfaceType) error {
	return ValidateInterfaceRole(interfaceType)
}

// GetInterfaceTypeDescription returns a human-readable description of the interface type
func GetInterfaceTypeDescription(interfaceType InterfaceType) string {
	switch interfaceType {
	case InterfaceTypeServer:
		return "Full-tunnel VPN server with internet routing and IPv4 NAT"
	case InterfaceTypeRouting:
		return "Site-to-site routing interface without IPv4 NAT (preserves source IPs)"
	case InterfaceTypeOverlay:
		return "Multi-hop overlay network interface for VPN chaining"
	default:
		return "Unknown interface type"
	}
}

// RequiresNAT returns true if the interface type typically requires NAT
func RequiresNAT(interfaceType InterfaceType) bool {
	switch interfaceType {
	case InterfaceTypeServer:
		return true // Full-tunnel servers always need NAT
	case InterfaceTypeRouting:
		return false // Site-to-site routing preserves IPs
	case InterfaceTypeOverlay:
		return false // Overlay networks default to pure forwarding
	default:
		return false
	}
}

// ValidateRoleModeCombination validates a specific Role×Mode combination
// Returns error if the combination is invalid or has configuration issues
func ValidateRoleModeCombination(role InterfaceRole, mode InterfaceMode, listenPort int, hasEndpoints bool) error {
	// First validate role and mode individually
	if err := ValidateInterfaceRole(role); err != nil {
		return err
	}
	if err := ValidateInterfaceMode(mode); err != nil {
		return err
	}

	// Validate Mode requirements
	switch mode {
	case InterfaceModeServer:
		// Server mode: MUST have ListenPort, SHOULD NOT have endpoints
		if listenPort == 0 {
			return fmt.Errorf("server mode requires ListenPort to be set")
		}
		if hasEndpoints {
			return fmt.Errorf("server mode should not have peer endpoints (peers connect to this interface)")
		}

	case InterfaceModeClient:
		// Client mode: MUST NOT have ListenPort, MUST have endpoints
		// Exception: overlay_providers and routing can be created without peers (added later)
		if listenPort != 0 {
			return fmt.Errorf("client mode should not have ListenPort set (initiates connections only)")
		}
		if !hasEndpoints && role != InterfaceRoleOverlayProviders && role != InterfaceRoleRouting {
			return fmt.Errorf("client mode requires at least one peer with endpoint")
		}

	case InterfaceModeHybrid:
		// Hybrid mode: MUST have both ListenPort AND endpoints
		// Exception: overlay_providers and routing can be created without peers (added later)
		if listenPort == 0 {
			return fmt.Errorf("hybrid mode requires ListenPort (accepts connections)")
		}
		if !hasEndpoints && role != InterfaceRoleOverlayProviders && role != InterfaceRoleRouting {
			return fmt.Errorf("hybrid mode requires at least one peer with endpoint (initiates connections)")
		}
	}

	// All combinations are valid if they pass mode validation
	// No Role×Mode combinations are forbidden
	return nil
}

// DetectInterfaceMode automatically detects the interface mode based on configuration
// This is useful for migrating existing interfaces to the Role+Mode model
func DetectInterfaceMode(listenPort int, hasEndpoints bool) InterfaceMode {
	hasListenPort := listenPort > 0

	if hasListenPort && hasEndpoints {
		return InterfaceModeHybrid
	} else if hasListenPort {
		return InterfaceModeServer
	} else {
		return InterfaceModeClient
	}
}

// GetRoleModeDisplayName returns a user-friendly name for a Role×Mode combination
func GetRoleModeDisplayName(role InterfaceRole, mode InterfaceMode) string {
	switch role {
	case InterfaceRoleServer:
		switch mode {
		case InterfaceModeServer:
			return "VPN Server"
		case InterfaceModeClient:
			return "VPN Client"
		case InterfaceModeHybrid:
			return "Cascaded VPN"
		}
	case InterfaceRoleRouting:
		switch mode {
		case InterfaceModeServer:
			return "Site Hub"
		case InterfaceModeClient:
			return "Site Spoke"
		case InterfaceModeHybrid:
			return "Site Mesh"
		}
	case InterfaceRoleOverlay:
		switch mode {
		case InterfaceModeServer:
			return "Chain Entry"
		case InterfaceModeClient:
			return "Chain Exit"
		case InterfaceModeHybrid:
			return "Chain Bridge"
		}
	}
	return fmt.Sprintf("%s (%s mode)", role, mode)
}

// GetRoleModeDescription returns a detailed description of a Role×Mode combination
func GetRoleModeDescription(role InterfaceRole, mode InterfaceMode) string {
	switch role {
	case InterfaceRoleServer:
		switch mode {
		case InterfaceModeServer:
			return "Classic VPN server accepting client connections with full internet routing and NAT"
		case InterfaceModeClient:
			return "Roaming VPN client connecting to a remote VPN server"
		case InterfaceModeHybrid:
			return "VPN server with upstream connection (accepts clients and connects to upstream)"
		}
	case InterfaceRoleRouting:
		switch mode {
		case InterfaceModeServer:
			return "Hub in hub-and-spoke topology accepting spoke connections without NAT"
		case InterfaceModeClient:
			return "Spoke in hub-and-spoke topology connecting to central hub without NAT"
		case InterfaceModeHybrid:
			return "Mesh node in bidirectional topology (Router1 scenario) without NAT"
		}
	case InterfaceRoleOverlay:
		switch mode {
		case InterfaceModeServer:
			return "Entry node in multi-hop chain accepting client connections"
		case InterfaceModeClient:
			return "Exit node in multi-hop chain with internet routing"
		case InterfaceModeHybrid:
			return "Bridge node in multi-hop chain forwarding between interfaces"
		}
	}
	return fmt.Sprintf("Interface with %s role in %s mode", role, mode)
}

// RequiresNAT returns true if the Role×Mode combination typically requires NAT
func RequiresNATForRoleMode(role InterfaceRole, mode InterfaceMode) bool {
	switch role {
	case InterfaceRoleServer:
		// Server role ALWAYS has NAT, regardless of mode
		return true
	case InterfaceRoleRouting:
		// Routing NEVER has IPv4 NAT, preserves source IPs
		return false
	case InterfaceRoleOverlay:
		// Overlay: Only exit nodes (client mode) typically have NAT
		return mode == InterfaceModeClient
	}
	return false
}

// generateNATConfigID generates a unique ID for the NAT configuration
func generateNATConfigID(interfaceID string) string {
	timestamp := time.Now().UnixNano()
	return fmt.Sprintf("nat-%s-%d", interfaceID, timestamp)
}

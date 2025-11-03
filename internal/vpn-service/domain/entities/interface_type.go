package entities

import (
	"fmt"
	"time"
)

// InterfaceType represents the networking role of a VPN interface
// This is distinct from VPNInterfaceType which represents the protocol (wireguard/openvpn)
type InterfaceType string

const (
	// InterfaceTypeServer represents a full-tunnel VPN server
	// - Full internet routing (0.0.0.0/0)
	// - IPv4 NAT enabled via MASQUERADE
	// - Client → VPN Server → Internet
	// - Typical use case: Remote access VPN, privacy VPN
	InterfaceTypeServer InterfaceType = "server"

	// InterfaceTypeRouting represents a site-to-site routing interface
	// - Specific subnet routing (e.g., 192.168.1.0/24 ↔ 10.0.0.0/24)
	// - NO IPv4 NAT (preserves source IPs for internal routing)
	// - IPv6 NAT may be enabled for private → public translations
	// - Typical use case: Office-to-office VPN, branch connectivity
	InterfaceTypeRouting InterfaceType = "routing"

	// InterfaceTypeOverlay represents a multi-hop overlay network interface
	// - Used for linked interface pairs in multi-hop VPN chains
	// - Forwards traffic between VPN interfaces (wg0 → wg1)
	// - May have selective NAT for privacy enhancement
	// - Typical use case: Privacy chains (double/triple VPN)
	InterfaceTypeOverlay InterfaceType = "overlay"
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

// ValidateInterfaceType validates that the interface type is supported
func ValidateInterfaceType(interfaceType InterfaceType) error {
	switch interfaceType {
	case InterfaceTypeServer, InterfaceTypeRouting, InterfaceTypeOverlay:
		return nil
	default:
		return fmt.Errorf("unsupported interface type: %s (valid types: server, routing, overlay)", interfaceType)
	}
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

// generateNATConfigID generates a unique ID for the NAT configuration
func generateNATConfigID(interfaceID string) string {
	timestamp := time.Now().UnixNano()
	return fmt.Sprintf("nat-%s-%d", interfaceID, timestamp)
}

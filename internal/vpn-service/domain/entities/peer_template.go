package entities

import (
	"fmt"
	"net"
	"strings"
	"time"
)

// TunnelType represents the type of VPN tunnel
type TunnelType string

const (
	// TunnelTypeFull routes all traffic through VPN (0.0.0.0/0)
	TunnelTypeFull TunnelType = "full"
	// TunnelTypeSplit routes only specific networks through VPN
	TunnelTypeSplit TunnelType = "split"
)

// PeerTemplate represents a reusable configuration template for WireGuard peers
type PeerTemplate struct {
	ID                  int        `json:"id"`
	TemplateName        string     `json:"template_name"`
	InterfaceID         int        `json:"interface_id"`
	InterfaceName       string     `json:"interface_name,omitempty"` // Populated from join
	TunnelType          TunnelType `json:"tunnel_type"`
	ServerNetworks      []string   `json:"server_networks"`      // Networks behind server
	PeerNetworks        []string   `json:"peer_networks"`        // Networks behind peer
	PersistentKeepalive int        `json:"persistent_keepalive"` // Seconds (0 = disabled)
	PeerType            string     `json:"peer_type"`
	Description         string     `json:"description"`
	CreatedBy           string     `json:"created_by"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

// NewPeerTemplate creates a new peer template with validation
func NewPeerTemplate(
	templateName string,
	interfaceID int,
	tunnelType TunnelType,
	keepalive int,
) (*PeerTemplate, error) {
	if templateName == "" {
		return nil, fmt.Errorf("template name cannot be empty")
	}

	if len(templateName) > 100 {
		return nil, fmt.Errorf("template name cannot exceed 100 characters")
	}

	if interfaceID <= 0 {
		return nil, fmt.Errorf("invalid interface ID: %d", interfaceID)
	}

	if err := ValidateTunnelType(tunnelType); err != nil {
		return nil, err
	}

	if err := ValidateKeepalive(keepalive); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	return &PeerTemplate{
		TemplateName:        templateName,
		InterfaceID:         interfaceID,
		TunnelType:          tunnelType,
		PersistentKeepalive: keepalive,
		PeerType:            "client",
		ServerNetworks:      []string{},
		PeerNetworks:        []string{},
		CreatedAt:           now,
		UpdatedAt:           now,
	}, nil
}

// ValidateTunnelType validates the tunnel type
func ValidateTunnelType(tunnelType TunnelType) error {
	switch tunnelType {
	case TunnelTypeFull, TunnelTypeSplit:
		return nil
	default:
		return fmt.Errorf("invalid tunnel type: %s (must be 'full' or 'split')", tunnelType)
	}
}

// ValidateKeepalive validates the keepalive interval
func ValidateKeepalive(keepalive int) error {
	if keepalive < 0 || keepalive > 300 {
		return fmt.Errorf("keepalive must be between 0 and 300 seconds, got %d", keepalive)
	}
	return nil
}

// ValidateNetwork validates a network CIDR string
func ValidateNetwork(network string) error {
	if network == "" {
		return fmt.Errorf("network cannot be empty")
	}

	// Parse as CIDR
	_, _, err := net.ParseCIDR(network)
	if err != nil {
		return fmt.Errorf("invalid network CIDR '%s': %w", network, err)
	}

	return nil
}

// ValidateNetworks validates a list of network CIDRs
func ValidateNetworks(networks []string) error {
	for i, network := range networks {
		if err := ValidateNetwork(network); err != nil {
			return fmt.Errorf("network at index %d: %w", i, err)
		}
	}
	return nil
}

// Validate performs comprehensive validation on the peer template
func (pt *PeerTemplate) Validate() error {
	if pt.TemplateName == "" {
		return fmt.Errorf("template name is required")
	}

	if len(pt.TemplateName) > 100 {
		return fmt.Errorf("template name cannot exceed 100 characters")
	}

	if pt.InterfaceID <= 0 {
		return fmt.Errorf("invalid interface ID: %d", pt.InterfaceID)
	}

	if err := ValidateTunnelType(pt.TunnelType); err != nil {
		return err
	}

	if err := ValidateKeepalive(pt.PersistentKeepalive); err != nil {
		return err
	}

	// Validate peer type
	validPeerTypes := map[string]bool{"client": true, "server": true, "other": true}
	if !validPeerTypes[pt.PeerType] {
		return fmt.Errorf("invalid peer type: %s (must be 'client', 'server', or 'other')", pt.PeerType)
	}

	// Validate networks for split tunneling
	if pt.TunnelType == TunnelTypeSplit {
		if len(pt.ServerNetworks) == 0 && len(pt.PeerNetworks) == 0 {
			return fmt.Errorf("split tunnel requires at least one server or peer network")
		}

		if err := ValidateNetworks(pt.ServerNetworks); err != nil {
			return fmt.Errorf("invalid server networks: %w", err)
		}

		if err := ValidateNetworks(pt.PeerNetworks); err != nil {
			return fmt.Errorf("invalid peer networks: %w", err)
		}
	}

	return nil
}

// SetServerNetworks sets the server networks with validation
func (pt *PeerTemplate) SetServerNetworks(networks []string) error {
	if err := ValidateNetworks(networks); err != nil {
		return err
	}
	pt.ServerNetworks = networks
	pt.UpdatedAt = time.Now().UTC()
	return nil
}

// SetPeerNetworks sets the peer networks with validation
func (pt *PeerTemplate) SetPeerNetworks(networks []string) error {
	if err := ValidateNetworks(networks); err != nil {
		return err
	}
	pt.PeerNetworks = networks
	pt.UpdatedAt = time.Now().UTC()
	return nil
}

// SetKeepalive sets the persistent keepalive with validation
func (pt *PeerTemplate) SetKeepalive(keepalive int) error {
	if err := ValidateKeepalive(keepalive); err != nil {
		return err
	}
	pt.PersistentKeepalive = keepalive
	pt.UpdatedAt = time.Now().UTC()
	return nil
}

// SetDescription sets the template description
func (pt *PeerTemplate) SetDescription(description string) {
	pt.Description = strings.TrimSpace(description)
	pt.UpdatedAt = time.Now().UTC()
}

// GetAllowedIPs returns the allowed IPs based on tunnel type
func (pt *PeerTemplate) GetAllowedIPs() []string {
	if pt.TunnelType == TunnelTypeFull {
		return []string{"0.0.0.0/0", "::/0"}
	}

	// Split tunnel - combine server and peer networks
	allowedIPs := make([]string, 0)
	allowedIPs = append(allowedIPs, pt.ServerNetworks...)
	allowedIPs = append(allowedIPs, pt.PeerNetworks...)
	return allowedIPs
}

// GetDisplayName returns a user-friendly display name
func (pt *PeerTemplate) GetDisplayName() string {
	return pt.TemplateName
}

// GetTypeDescription returns a description of the tunnel type
func (pt *PeerTemplate) GetTypeDescription() string {
	switch pt.TunnelType {
	case TunnelTypeFull:
		return "Full Tunnel (All traffic through VPN)"
	case TunnelTypeSplit:
		return "Split Tunnel (Specific networks only)"
	default:
		return string(pt.TunnelType)
	}
}

// GetKeepaliveDescription returns a user-friendly keepalive description
func (pt *PeerTemplate) GetKeepaliveDescription() string {
	if pt.PersistentKeepalive == 0 {
		return "Disabled (no keepalive)"
	}
	return fmt.Sprintf("%d seconds", pt.PersistentKeepalive)
}

// IsSystemTemplate checks if this is a system-provided template
func (pt *PeerTemplate) IsSystemTemplate() bool {
	return pt.CreatedBy == "system"
}

// Clone creates a deep copy of the template
func (pt *PeerTemplate) Clone() *PeerTemplate {
	clone := *pt
	clone.ServerNetworks = make([]string, len(pt.ServerNetworks))
	copy(clone.ServerNetworks, pt.ServerNetworks)
	clone.PeerNetworks = make([]string, len(pt.PeerNetworks))
	copy(clone.PeerNetworks, pt.PeerNetworks)
	return &clone
}

package entities

import (
	"fmt"
	"net"
	"time"

	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// OpenVPNOverlayClient represents an OpenVPN server interface where end-users connect
// Traffic from connected clients is routed through overlay exits
type OpenVPNOverlayClient struct {
	ID      int
	AgentID string

	// Interface Configuration
	InterfaceName string
	Description   *string

	// OpenVPN Server Config
	ListenAddress string
	ListenPort    int
	Protocol      string

	// Network Configuration
	NetworkAddress string // CIDR, e.g., 10.100.0.0/24

	// PKI References
	CAID         *int // References openvpn_certificate_authorities
	ServerCertID *int // References openvpn_certificates

	// Routing Policy
	RoutingPolicy value_objects.RoutingPolicy

	// Manual routing: fixed exit assignment
	RoutingProviderID *int // OVPN provider
	RoutingExitID     *int // OVPN exit
	RoutingWGPeerID   *int // WireGuard peer (for cross-protocol)

	// Round Robin Settings
	RoundRobinRegion          *string
	RoundRobinIntervalSeconds int
	RoundRobinLastRotation    *time.Time
	RoundRobinCurrentIndex    int

	// Cross-Protocol Routing
	AllowWireGuardExits bool
	PreferredExitType   string // "any", "openvpn", "wireguard"

	// Status
	Enabled   bool
	IsRunning bool
	Autostart bool

	// Audit
	CreatedAt time.Time
	UpdatedAt time.Time
	CreatedBy *string
}

// interfaceNameOvpnPattern validates OpenVPN interface names
var interfaceNameOvpnPattern = interfaceNamePattern // reuse from WireGuard

// NewOpenVPNOverlayClient creates a new client interface with validation
func NewOpenVPNOverlayClient(
	agentID string,
	interfaceName string,
	listenPort int,
	protocol string,
	networkAddress string,
) (*OpenVPNOverlayClient, error) {
	if agentID == "" {
		return nil, fmt.Errorf("agent_id required")
	}
	if interfaceName == "" {
		return nil, fmt.Errorf("interface_name required")
	}
	if !interfaceNameOvpnPattern.MatchString(interfaceName) {
		return nil, fmt.Errorf("invalid interface_name format")
	}
	if listenPort <= 0 || listenPort > 65535 {
		return nil, fmt.Errorf("invalid listen_port: must be 1-65535")
	}
	validProtocols := map[string]bool{"udp": true, "tcp": true, "udp6": true, "tcp6": true}
	if !validProtocols[protocol] {
		return nil, fmt.Errorf("invalid protocol: must be udp, tcp, udp6, or tcp6")
	}
	if networkAddress == "" {
		return nil, fmt.Errorf("network_address required")
	}
	if _, _, err := net.ParseCIDR(networkAddress); err != nil {
		return nil, fmt.Errorf("invalid network_address: %w", err)
	}

	now := time.Now()
	client := &OpenVPNOverlayClient{
		AgentID:                   agentID,
		InterfaceName:             interfaceName,
		ListenAddress:             "0.0.0.0",
		ListenPort:                listenPort,
		Protocol:                  protocol,
		NetworkAddress:            networkAddress,
		RoutingPolicy:             value_objects.GeoPolicy,
		RoundRobinIntervalSeconds: 300,
		RoundRobinCurrentIndex:    0,
		AllowWireGuardExits:       true,
		PreferredExitType:         "any",
		Enabled:                   true,
		IsRunning:                 false,
		Autostart:                 false,
		CreatedAt:                 now,
		UpdatedAt:                 now,
	}

	return client, nil
}

// Validate performs comprehensive validation
func (c *OpenVPNOverlayClient) Validate() error {
	if c.AgentID == "" {
		return fmt.Errorf("agent_id required")
	}
	if c.InterfaceName == "" {
		return fmt.Errorf("interface_name required")
	}
	if !interfaceNameOvpnPattern.MatchString(c.InterfaceName) {
		return fmt.Errorf("invalid interface_name format")
	}
	if c.ListenPort <= 0 || c.ListenPort > 65535 {
		return fmt.Errorf("invalid listen_port: must be 1-65535")
	}
	validProtocols := map[string]bool{"udp": true, "tcp": true, "udp6": true, "tcp6": true}
	if !validProtocols[c.Protocol] {
		return fmt.Errorf("invalid protocol")
	}
	if c.NetworkAddress == "" {
		return fmt.Errorf("network_address required")
	}
	if _, _, err := net.ParseCIDR(c.NetworkAddress); err != nil {
		return fmt.Errorf("invalid network_address: %w", err)
	}
	if err := c.RoutingPolicy.Validate(); err != nil {
		return err
	}
	validExitTypes := map[string]bool{"any": true, "openvpn": true, "wireguard": true}
	if !validExitTypes[c.PreferredExitType] {
		return fmt.Errorf("invalid preferred_exit_type: must be any, openvpn, or wireguard")
	}
	if c.RoundRobinIntervalSeconds < 60 {
		return fmt.Errorf("round_robin_interval_seconds must be >= 60")
	}

	// Validate manual routing has exit set
	if c.RoutingPolicy == value_objects.ManualPolicy {
		if c.RoutingExitID == nil && c.RoutingWGPeerID == nil {
			return fmt.Errorf("manual routing requires routing_exit_id or routing_wg_peer_id")
		}
	}

	return nil
}

// SetDescription sets the interface description
func (c *OpenVPNOverlayClient) SetDescription(desc string) {
	if desc == "" {
		c.Description = nil
	} else {
		c.Description = &desc
	}
	c.UpdatedAt = time.Now()
}

// SetListenAddress sets the listen address
func (c *OpenVPNOverlayClient) SetListenAddress(addr string) error {
	if addr == "" {
		addr = "0.0.0.0"
	}
	if net.ParseIP(addr) == nil {
		return fmt.Errorf("invalid listen_address")
	}
	c.ListenAddress = addr
	c.UpdatedAt = time.Now()
	return nil
}

// SetPKI sets the PKI references
func (c *OpenVPNOverlayClient) SetPKI(caID, serverCertID *int) {
	c.CAID = caID
	c.ServerCertID = serverCertID
	c.UpdatedAt = time.Now()
}

// SetRoutingPolicy sets the routing policy
func (c *OpenVPNOverlayClient) SetRoutingPolicy(policy value_objects.RoutingPolicy) error {
	if err := policy.Validate(); err != nil {
		return err
	}
	c.RoutingPolicy = policy
	c.UpdatedAt = time.Now()
	return nil
}

// SetManualRouting sets manual routing to specific exit
func (c *OpenVPNOverlayClient) SetManualRouting(providerID, exitID *int, exitType string) error {
	if exitID == nil {
		return fmt.Errorf("exit_id required for manual routing")
	}
	validExitTypes := map[string]bool{"openvpn": true, "wireguard": true}
	if !validExitTypes[exitType] {
		return fmt.Errorf("invalid exit_type: must be openvpn or wireguard")
	}

	c.RoutingPolicy = value_objects.ManualPolicy
	c.RoutingProviderID = providerID
	if exitType == "openvpn" {
		c.RoutingExitID = exitID
		c.RoutingWGPeerID = nil
	} else {
		c.RoutingWGPeerID = exitID
		c.RoutingExitID = nil
	}
	c.UpdatedAt = time.Now()
	return nil
}

// SetRoundRobinConfig sets round-robin configuration
func (c *OpenVPNOverlayClient) SetRoundRobinConfig(region *string, intervalSeconds int) error {
	if intervalSeconds < 60 {
		return fmt.Errorf("interval must be >= 60 seconds")
	}
	c.RoutingPolicy = value_objects.RoundRobinPolicy
	c.RoundRobinRegion = region
	c.RoundRobinIntervalSeconds = intervalSeconds
	c.UpdatedAt = time.Now()
	return nil
}

// AdvanceRoundRobin advances to next exit in rotation
func (c *OpenVPNOverlayClient) AdvanceRoundRobin(totalExits int) int {
	if totalExits <= 0 {
		return 0
	}
	c.RoundRobinCurrentIndex = (c.RoundRobinCurrentIndex + 1) % totalExits
	now := time.Now()
	c.RoundRobinLastRotation = &now
	c.UpdatedAt = now
	return c.RoundRobinCurrentIndex
}

// ShouldRotate checks if round-robin rotation is due
func (c *OpenVPNOverlayClient) ShouldRotate() bool {
	if c.RoutingPolicy != value_objects.RoundRobinPolicy {
		return false
	}
	if c.RoundRobinLastRotation == nil {
		return true
	}
	elapsed := time.Since(*c.RoundRobinLastRotation)
	return elapsed.Seconds() >= float64(c.RoundRobinIntervalSeconds)
}

// SetCrossProtocolConfig sets cross-protocol routing options
func (c *OpenVPNOverlayClient) SetCrossProtocolConfig(allowWG bool, preferredType string) error {
	validExitTypes := map[string]bool{"any": true, "openvpn": true, "wireguard": true}
	if !validExitTypes[preferredType] {
		return fmt.Errorf("invalid preferred_exit_type")
	}
	c.AllowWireGuardExits = allowWG
	c.PreferredExitType = preferredType
	c.UpdatedAt = time.Now()
	return nil
}

// Enable enables the client interface
func (c *OpenVPNOverlayClient) Enable() {
	c.Enabled = true
	c.UpdatedAt = time.Now()
}

// Disable disables the client interface
func (c *OpenVPNOverlayClient) Disable() {
	c.Enabled = false
	c.UpdatedAt = time.Now()
}

// SetRunning sets the running state
func (c *OpenVPNOverlayClient) SetRunning(running bool) {
	c.IsRunning = running
	c.UpdatedAt = time.Now()
}

// SetAutostart sets autostart preference
func (c *OpenVPNOverlayClient) SetAutostart(enabled bool) {
	c.Autostart = enabled
	c.UpdatedAt = time.Now()
}

// CanUseExit checks if this client can use a specific exit type
func (c *OpenVPNOverlayClient) CanUseExit(exitType string) bool {
	if c.PreferredExitType == "any" {
		if exitType == "wireguard" {
			return c.AllowWireGuardExits
		}
		return true
	}
	return c.PreferredExitType == exitType
}

// GetEffectiveRoutingPolicy returns the routing policy to use
func (c *OpenVPNOverlayClient) GetEffectiveRoutingPolicy() value_objects.RoutingPolicy {
	return c.RoutingPolicy
}

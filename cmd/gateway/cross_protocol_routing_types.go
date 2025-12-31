package main

// ============================================================================
// CROSS-PROTOCOL ROUTING TYPES
// ============================================================================
//
// Types for unified cross-protocol overlay routing between WireGuard and OpenVPN.
// These types enable routing rules to work with clients and exits from either protocol.
//
// Compliance: CLAUDE.md - Clean Architecture, proper documentation
// ============================================================================

// ClientProtocol represents the VPN protocol of a client (source)
type ClientProtocol string

const (
	ClientProtocolWireGuard ClientProtocol = "wireguard"
	ClientProtocolOpenVPN   ClientProtocol = "openvpn"
)

// CrossProtocolClient represents a VPN client from either WireGuard or OpenVPN
// This is used as a unified client representation for routing decisions
type CrossProtocolClient struct {
	// Client identification
	ClientID       int            `json:"client_id"`
	ClientProtocol ClientProtocol `json:"client_protocol"`
	ClientName     string         `json:"client_name"`

	// Network information
	ClientNetwork string `json:"client_network"` // Allowed IPs (WG) or Assigned IP (OVPN)

	// Interface information
	AgentID           string `json:"agent_id"`
	InterfaceID       int    `json:"interface_id"`
	InterfaceName     string `json:"interface_name"`
	InterfaceRole     string `json:"interface_role"`

	// Geo information for geo-based routing
	LastSeenIP    string  `json:"last_seen_ip,omitempty"`
	CountryCode   string  `json:"country_code,omitempty"`
	City          string  `json:"city,omitempty"`
	Latitude      float64 `json:"latitude,omitempty"`
	Longitude     float64 `json:"longitude,omitempty"`
	ClientRTTMs   float64 `json:"client_rtt_ms,omitempty"`

	// Connection status
	IsConnected   bool   `json:"is_connected"`
	ConnectedAt   string `json:"connected_at,omitempty"`
	LastSeenAt    string `json:"last_seen_at,omitempty"`

	// Traffic stats
	BytesReceived int64 `json:"bytes_received"`
	BytesSent     int64 `json:"bytes_sent"`
}

// CrossProtocolRoutingRule represents a unified routing rule for any client type
type CrossProtocolRoutingRule struct {
	// Rule identification
	RuleID  int  `json:"rule_id"`
	Enabled bool `json:"enabled"`

	// Client (source) - can be WireGuard or OpenVPN
	ClientID       int            `json:"client_id"`
	ClientProtocol ClientProtocol `json:"client_protocol"`

	// Exit (destination) - can be WireGuard or OpenVPN
	ExitID       int          `json:"exit_id,omitempty"`
	ExitProtocol ExitProtocol `json:"exit_protocol,omitempty"`

	// Routing policy
	RoutingPolicy      UnifiedRoutingPolicy `json:"routing_policy"`
	ProtocolPreference ProtocolPreference   `json:"protocol_preference"`

	// Round robin configuration
	RoundRobinRegion          string `json:"round_robin_region,omitempty"`
	RoundRobinIntervalSeconds int    `json:"round_robin_interval_seconds,omitempty"`
	RoundRobinLastRotation    string `json:"round_robin_last_rotation,omitempty"`
	RoundRobinCurrentIndex    int    `json:"round_robin_current_index,omitempty"`

	// Timestamps
	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

// CrossProtocolExitInfo extends UnifiedExitSelection with namespace routing details
// This provides all information needed to apply routing through a namespace
type CrossProtocolExitInfo struct {
	// Embed the base exit selection
	UnifiedExitSelection

	// Namespace routing details (filled when routing is applied)
	VethHostIP string `json:"veth_host_ip,omitempty"`
	VethNsIP   string `json:"veth_ns_ip,omitempty"`
	GatewayIP  string `json:"gateway_ip,omitempty"`
}

// UnhealthyExitClient represents a client currently routed through an unhealthy exit
// Used by the health rerouter to find clients that need failover
type UnhealthyExitClient struct {
	// Client information
	ClientProtocol ClientProtocol `json:"client_protocol"`
	ClientID       int            `json:"client_id"`
	ClientName     string         `json:"client_name"`
	ClientNetwork  string         `json:"client_network"` // Allowed IPs (WG) or Virtual Address (OVPN)
	AgentID        string         `json:"agent_id"`

	// Current (unhealthy) exit information
	CurrentExitProtocol string `json:"current_exit_protocol"` // String for DB compatibility
	CurrentExitID       int    `json:"current_exit_id"`
	CurrentExitName     string `json:"current_exit_name"`

	// Routing policy for selecting replacement
	RoutingPolicy      string `json:"routing_policy"`
	ProtocolPreference string `json:"protocol_preference,omitempty"`
}

// ApplyRoutingRequest represents a request to apply routing for a client
type ApplyRoutingRequest struct {
	// Client identification
	ClientID       int            `json:"client_id"`
	ClientProtocol ClientProtocol `json:"client_protocol"`
	ClientNetwork  string         `json:"client_network"` // IP/CIDR to route

	// Exit selection
	ExitID       int          `json:"exit_id"`
	ExitProtocol ExitProtocol `json:"exit_protocol"`

	// Namespace routing (pre-filled from exit)
	Namespace  string `json:"namespace"`
	VethHost   string `json:"veth_host"`
	VethNs     string `json:"veth_ns"`
	VethSubnet string `json:"veth_subnet,omitempty"`
	TunnelIP   string `json:"tunnel_ip,omitempty"`
}

// ApplyRoutingResponse contains the result of applying routing
type ApplyRoutingResponse struct {
	Success        bool   `json:"success"`
	Message        string `json:"message,omitempty"`
	Error          string `json:"error,omitempty"`

	// Applied routing details
	ClientID       int            `json:"client_id"`
	ClientProtocol ClientProtocol `json:"client_protocol"`
	ExitID         int            `json:"exit_id"`
	ExitProtocol   ExitProtocol   `json:"exit_protocol"`
	Namespace      string         `json:"namespace"`

	// Timestamp
	AppliedAt string `json:"applied_at,omitempty"`
}

// RoutingAssignment represents the current routing assignment for a client
type RoutingAssignment struct {
	// Client information
	ClientID       int            `json:"client_id"`
	ClientProtocol ClientProtocol `json:"client_protocol"`
	ClientName     string         `json:"client_name"`
	AgentID        string         `json:"agent_id"`

	// Exit information
	ExitID       int          `json:"exit_id,omitempty"`
	ExitProtocol ExitProtocol `json:"exit_protocol,omitempty"`
	ExitName     string       `json:"exit_name,omitempty"`

	// Routing details
	RoutingPolicy string `json:"routing_policy"`
	Namespace     string `json:"namespace,omitempty"`
	VethHost      string `json:"veth_host,omitempty"`
	VethNs        string `json:"veth_ns,omitempty"`

	// Status
	IsActive bool   `json:"is_active"`
	Status   string `json:"status,omitempty"` // "active", "pending", "failed"
}

// CrossProtocolRoutingStats provides statistics about cross-protocol routing
type CrossProtocolRoutingStats struct {
	// Client counts by protocol
	WireGuardClients int `json:"wireguard_clients"`
	OpenVPNClients   int `json:"openvpn_clients"`
	TotalClients     int `json:"total_clients"`

	// Exit counts by protocol
	WireGuardExits int `json:"wireguard_exits"`
	OpenVPNExits   int `json:"openvpn_exits"`
	TotalExits     int `json:"total_exits"`

	// Active routing assignments
	ActiveWireGuardToWireGuard int `json:"active_wg_to_wg"`
	ActiveWireGuardToOpenVPN   int `json:"active_wg_to_ovpn"`
	ActiveOpenVPNToWireGuard   int `json:"active_ovpn_to_wg"`
	ActiveOpenVPNToOpenVPN     int `json:"active_ovpn_to_ovpn"`

	// Health status
	HealthyExits    int `json:"healthy_exits"`
	UnhealthyExits  int `json:"unhealthy_exits"`
	PendingReroutes int `json:"pending_reroutes"`
}

// OpenVPNClientConnectedEvent is sent by the agent when an OpenVPN client connects
type OpenVPNClientConnectedEvent struct {
	// Client identification
	ClientID     int    `json:"client_id"`
	CommonName   string `json:"common_name"`
	InterfaceID  int    `json:"interface_id"`

	// Connection information
	RealAddress    string `json:"real_address"`
	VirtualAddress string `json:"virtual_address"`
	ConnectedAt    string `json:"connected_at"`

	// Agent information
	AgentID string `json:"agent_id"`
}

// OpenVPNClientDisconnectedEvent is sent by the agent when an OpenVPN client disconnects
type OpenVPNClientDisconnectedEvent struct {
	// Client identification
	ClientID     int    `json:"client_id"`
	CommonName   string `json:"common_name"`
	InterfaceID  int    `json:"interface_id"`

	// Connection information
	DisconnectedAt   string `json:"disconnected_at"`
	DurationSeconds  int    `json:"duration_seconds"`
	DisconnectReason string `json:"disconnect_reason,omitempty"`

	// Traffic stats
	BytesReceived int64 `json:"bytes_received"`
	BytesSent     int64 `json:"bytes_sent"`

	// Agent information
	AgentID string `json:"agent_id"`
}

// CrossProtocolRoutingCommand is the WebSocket command sent to agent for routing
type CrossProtocolRoutingCommand struct {
	Command string `json:"command"` // "apply_cross_protocol_routing"

	// Client information
	ClientID       int    `json:"client_id"`
	ClientProtocol string `json:"client_protocol"` // "wireguard" or "openvpn"
	ClientNetwork  string `json:"client_network"`  // IP/CIDR to route

	// Exit information
	ExitID       int    `json:"exit_id"`
	ExitProtocol string `json:"exit_protocol"` // "wireguard" or "openvpn"

	// Namespace routing parameters
	Namespace  string `json:"namespace"`
	VethHost   string `json:"veth_host"`
	VethNs     string `json:"veth_ns"`
	VethSubnet string `json:"veth_subnet,omitempty"`
	TunnelIP   string `json:"tunnel_ip,omitempty"`
	GatewayIP  string `json:"gateway_ip,omitempty"`

	// MTU configuration - OpenVPN clients need to match overlay provider MTU
	OverlayMTU int `json:"overlay_mtu,omitempty"`

	// Request ID for response correlation
	RequestID string `json:"request_id,omitempty"`
}

// CrossProtocolRoutingResponse is the agent's response to a routing command
type CrossProtocolRoutingResult struct {
	Success   bool   `json:"success"`
	Message   string `json:"message,omitempty"`
	Error     string `json:"error,omitempty"`
	RequestID string `json:"request_id,omitempty"`

	// Applied configuration
	Namespace     string `json:"namespace,omitempty"`
	ClientNetwork string `json:"client_network,omitempty"`
	GatewayIP     string `json:"gateway_ip,omitempty"`
}

// ValidProtocolPreferences returns valid protocol preference values
func ValidProtocolPreferences() []ProtocolPreference {
	return []ProtocolPreference{
		PreferWireGuard,
		PreferOpenVPN,
		PreferAny,
	}
}

// ValidRoutingPolicies returns valid routing policy values
func ValidRoutingPolicies() []UnifiedRoutingPolicy {
	return []UnifiedRoutingPolicy{
		UnifiedPolicyManual,
		UnifiedPolicyGeo,
		UnifiedPolicyLowestLatency,
		UnifiedPolicyRoundRobin,
	}
}

// IsValidClientProtocol checks if the given protocol is valid
func IsValidClientProtocol(p string) bool {
	return p == string(ClientProtocolWireGuard) || p == string(ClientProtocolOpenVPN)
}

// IsValidExitProtocol checks if the given exit protocol is valid
func IsValidExitProtocol(p string) bool {
	return p == string(ExitProtocolWireGuard) || p == string(ExitProtocolOpenVPN)
}

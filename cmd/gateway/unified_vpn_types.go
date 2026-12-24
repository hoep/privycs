package main

import "time"

// ============================================================================
// UNIFIED VPN TYPES - Protocol-agnostic request/response structures
// ============================================================================
// Reference: Unified_Architecture.md, Unified_Architecture_TODO.md
// Compliance: CLAUDE.md - Clean Architecture, proper validation tags
// ============================================================================

// ============================================================================
// RESPONSE TYPES
// ============================================================================

// UnifiedVPNInterface represents any VPN interface (WireGuard, OpenVPN, IPSec)
// in API responses. This is the protocol-agnostic representation.
type UnifiedVPNInterface struct {
	ID                         int       `json:"id"`
	Protocol                   string    `json:"protocol"` // wireguard, openvpn, ipsec
	AgentID                    string    `json:"agent_id"`
	InterfaceName              string    `json:"interface_name"`
	InterfaceType              string    `json:"interface_type"`
	InterfaceRole              string    `json:"interface_role"`
	InterfaceMode              string    `json:"interface_mode"`
	ListenPort                 int       `json:"listen_port"`
	NetworkAddress             *string   `json:"network_address,omitempty"`
	ServerNetwork              *string   `json:"server_network,omitempty"`
	DNSServers                 *string   `json:"dns_servers,omitempty"`
	MTU                        *int      `json:"mtu,omitempty"`
	HasPrivateKey              bool      `json:"has_private_key"`
	PublicKey                  *string   `json:"public_key,omitempty"`
	Status                     string    `json:"status"`
	Autostart                  bool      `json:"autostart"`
	ConnectionCount            int       `json:"connection_count"`
	ConnectedCount             int       `json:"connected_count"`
	OverlayProviderInterfaceID *int      `json:"overlay_provider_interface_id,omitempty"`
	OverlayRoutingPolicy       *string   `json:"overlay_routing_policy,omitempty"`
	CreatedAt                  time.Time `json:"created_at"`
	UpdatedAt                  time.Time `json:"updated_at"`
	ObfuscationEnabled         bool      `json:"obfuscation_enabled"`
	// Digital-twin link: "" | "source" | "clone"; counterpart is the
	// other side's interface id (0 if none / multiple).
	TwinRole          string `json:"twin_role,omitempty"`
	TwinCounterpartID int    `json:"twin_counterpart_id,omitempty"`
	TwinAutosync      bool   `json:"twin_autosync"`
	TwinID            int    `json:"twin_id,omitempty"`
}

// UnifiedVPNConnection represents any VPN connection (Peer or Client)
// in API responses. This is the protocol-agnostic representation.
type UnifiedVPNConnection struct {
	ID                    int         `json:"id"`
	Protocol              string      `json:"protocol"`
	InterfaceID           int         `json:"interface_id"`
	InterfaceName         string      `json:"interface_name"`
	AgentID               string      `json:"agent_id"`
	ConnectionName        string      `json:"connection_name"`
	Identifier            *string     `json:"identifier,omitempty"`     // WireGuard: public_key
	CertificateCN         *string     `json:"certificate_cn,omitempty"` // OpenVPN: cert CN
	Endpoint              *string     `json:"endpoint,omitempty"`
	AssignedNetworks      *string     `json:"assigned_networks,omitempty"`
	TunnelAddress         string      `json:"tunnel_address,omitempty"`  // IPSec: virtual addresses of the client
	PeerNetworks          *string     `json:"peer_networks,omitempty"`   // Networks behind the peer (for routing)
	ServerNetworks        *string     `json:"server_networks,omitempty"` // Networks the server routes to peer (split tunnel)
	PersistentKeepalive   *int        `json:"persistent_keepalive,omitempty"`
	PeerType              string      `json:"peer_type"`   // WireGuard: device type (client, router, server, mobile, etc.)
	ClientType            string      `json:"client_type"` // OpenVPN: client type (standard, mobile, site-to-site, etc.)
	IsConnected           bool        `json:"is_connected"`
	LastHandshake         *time.Time  `json:"last_handshake,omitempty"`
	TransferRX            int64       `json:"transfer_rx"`
	TransferTX            int64       `json:"transfer_tx"`
	RoutingProviderPeerID *int        `json:"routing_provider_peer_id,omitempty"`
	RoutingPolicy         *string     `json:"routing_policy,omitempty"`
	CreatedAt             time.Time   `json:"created_at"`
	UpdatedAt             time.Time   `json:"updated_at"`
	InterfaceRole         string      `json:"interface_role"`    // Interface role (overlay_clients, overlay_providers, server, etc.)
	UserID                *string     `json:"user_id,omitempty"` // Assigned user ID
	MtuWarning            interface{} `json:"mtu_warning"`       // MTU fragmentation warning (nil = no issue)
	// ClientAllowedIPs is the [Peer] AllowedIPs string the client's downloaded
	// .conf actually contains. Computed via ComputeWGClientAllowedIPsBase from
	// peer/interface metadata; mirrors the wireguard_client_config.go runtime
	// generator so the UI can show what the user sees in their .conf instead
	// of the server-side cryptokey IPs (which duplicate AssignedNetworks).
	// Excluded networks (peer_bypass_networks) are NOT subtracted here.
	ClientAllowedIPs string `json:"client_allowed_ips,omitempty"`
	// ObfuscationEnabled mirrors the parent WireGuard interface's
	// obfuscation_enabled flag. True means the connection's parent runs
	// awg-quick — UI swaps the WireGuard logo for the AmneziaWG one.
	// Always false for OpenVPN / IPSec connections.
	ObfuscationEnabled bool `json:"obfuscation_enabled"`
}

// ============================================================================
// REQUEST TYPES
// ============================================================================

// CreateUnifiedInterfaceRequest represents a request to create a new VPN interface.
// The protocol field determines which protocol-specific handler processes the request.
type CreateUnifiedInterfaceRequest struct {
	Protocol       string                 `json:"protocol" validate:"required,oneof=wireguard openvpn ipsec"`
	AgentID        string                 `json:"agent_id" validate:"required"`
	InterfaceName  string                 `json:"interface_name" validate:"required,max=15"`
	InterfaceRole  string                 `json:"interface_role" validate:"required,oneof=server client routing overlay overlay_providers overlay_clients"`
	InterfaceMode  string                 `json:"interface_mode" validate:"required,oneof=server client hybrid"`
	ListenPort     int                    `json:"listen_port" validate:"min=1,max=65535"`
	Autostart      bool                   `json:"autostart"`
	ProtocolConfig map[string]interface{} `json:"protocol_config"`
}

// UpdateUnifiedInterfaceRequest represents a request to update an existing VPN interface.
type UpdateUnifiedInterfaceRequest struct {
	InterfaceName  *string                `json:"interface_name,omitempty"`
	InterfaceRole  *string                `json:"interface_role,omitempty"`
	InterfaceMode  *string                `json:"interface_mode,omitempty"`
	ListenPort     *int                   `json:"listen_port,omitempty"`
	Autostart      *bool                  `json:"autostart,omitempty"`
	ProtocolConfig map[string]interface{} `json:"protocol_config,omitempty"`
}

// CreateUnifiedConnectionRequest represents a request to create a new connection.
type CreateUnifiedConnectionRequest struct {
	ConnectionName        string                 `json:"connection_name" validate:"required"`
	PublicKey             *string                `json:"public_key,omitempty"`           // WireGuard
	AllowedIPs            *string                `json:"allowed_ips,omitempty"`          // WireGuard
	Endpoint              *string                `json:"endpoint,omitempty"`             // WireGuard
	PersistentKeepalive   *int                   `json:"persistent_keepalive,omitempty"` // WireGuard
	GenerateCertificate   *bool                  `json:"generate_certificate,omitempty"` // OpenVPN
	RoutingProviderPeerID *int                   `json:"routing_provider_peer_id,omitempty"`
	RoutingPolicy         *string                `json:"routing_policy,omitempty"`
	ProtocolConfig        map[string]interface{} `json:"protocol_config,omitempty"`
}

// UpdateUnifiedConnectionRequest represents a request to update an existing connection.
type UpdateUnifiedConnectionRequest struct {
	ConnectionName        *string                `json:"connection_name,omitempty"`
	AllowedIPs            *string                `json:"allowed_ips,omitempty"`
	Endpoint              *string                `json:"endpoint,omitempty"`
	PersistentKeepalive   *int                   `json:"persistent_keepalive,omitempty"`
	RoutingProviderPeerID *int                   `json:"routing_provider_peer_id,omitempty"`
	RoutingPolicy         *string                `json:"routing_policy,omitempty"`
	UserID                *string                `json:"user_id"`
	ProtocolConfig        map[string]interface{} `json:"protocol_config,omitempty"`
}

// ============================================================================
// LIST RESPONSE TYPES
// ============================================================================

// UnifiedInterfaceListResponse represents a paginated list of VPN interfaces.
type UnifiedInterfaceListResponse struct {
	Interfaces []UnifiedVPNInterface `json:"interfaces"`
	Total      int                   `json:"total"`
	Page       int                   `json:"page"`
	PageSize   int                   `json:"page_size"`
	TotalPages int                   `json:"total_pages"`
}

// UnifiedConnectionListResponse represents a paginated list of VPN connections.
type UnifiedConnectionListResponse struct {
	Connections []UnifiedVPNConnection `json:"connections"`
	Total       int                    `json:"total"`
	Page        int                    `json:"page"`
	PageSize    int                    `json:"page_size"`
	TotalPages  int                    `json:"total_pages"`
}

// UnifiedVPNStats represents aggregate statistics for all VPN interfaces.
type UnifiedVPNStats struct {
	TotalInterfaces      int `json:"total_interfaces"`
	ActiveInterfaces     int `json:"active_interfaces"`
	WireGuardCount       int `json:"wireguard_count"`
	OpenVPNCount         int `json:"openvpn_count"`
	IPSecCount           int `json:"ipsec_count"`
	TotalConnections     int `json:"total_connections"`
	ConnectedConnections int `json:"connected_connections"`
}

// ============================================================================
// FILTER TYPES
// ============================================================================

// UnifiedInterfaceFilter represents query filters for listing interfaces.
type UnifiedInterfaceFilter struct {
	Protocol *string `json:"protocol,omitempty"`
	AgentID  *string `json:"agent_id,omitempty"`
	Role     *string `json:"role,omitempty"`
	Status   *string `json:"status,omitempty"`
	Search   *string `json:"search,omitempty"`
	Page     int     `json:"page"`
	PageSize int     `json:"page_size"`
}

// UnifiedConnectionFilter represents query filters for listing connections.
type UnifiedConnectionFilter struct {
	Protocol    *string `json:"protocol,omitempty"`
	InterfaceID *int    `json:"interface_id,omitempty"`
	AgentID     *string `json:"agent_id,omitempty"`
	IsConnected *bool   `json:"is_connected,omitempty"`
	Search      *string `json:"search,omitempty"`
	Page        int     `json:"page"`
	PageSize    int     `json:"page_size"`
}

// ============================================================================
// PROTOCOL-SPECIFIC CONFIG TYPES
// ============================================================================

// WireGuardInterfaceConfig contains WireGuard-specific interface configuration.
type WireGuardInterfaceConfig struct {
	PrivateKey string  `json:"private_key,omitempty"`
	PublicKey  string  `json:"public_key,omitempty"`
	Address    string  `json:"address"`
	DNSServers *string `json:"dns_servers,omitempty"`
	MTU        *int    `json:"mtu,omitempty"`
	PostUp     *string `json:"post_up,omitempty"`
	PostDown   *string `json:"post_down,omitempty"`
}

// NOTE: OpenVPNInterfaceConfig is defined in openvpn_types.go
// Reusing existing type to avoid duplication

// WireGuardConnectionConfig contains WireGuard peer-specific configuration.
type WireGuardConnectionConfig struct {
	PublicKey           string  `json:"public_key"`
	PresharedKey        *string `json:"preshared_key,omitempty"`
	AllowedIPs          string  `json:"allowed_ips"`
	Endpoint            *string `json:"endpoint,omitempty"`
	PersistentKeepalive *int    `json:"persistent_keepalive,omitempty"`
}

// OpenVPNConnectionConfig contains OpenVPN client-specific configuration.
type OpenVPNConnectionConfig struct {
	CertificateCN     string  `json:"certificate_cn"`
	CertificateSerial *string `json:"certificate_serial,omitempty"`
	CCDConfig         *string `json:"ccd_config,omitempty"`
	StaticIP          *string `json:"static_ip,omitempty"`
}

// ============================================================================
// EXIT POINT TYPES
// ============================================================================

// UnifiedVPNExitPoint represents an overlay exit point (VPN server endpoint)
// that provider interfaces connect to for overlay routing.
type UnifiedVPNExitPoint struct {
	ID               string    `json:"id"`
	Protocol         string    `json:"protocol"` // wireguard, openvpn
	ExitName         string    `json:"exit_name"`
	CountryCode      *string   `json:"country_code,omitempty"`
	GeoCountryCode   *string   `json:"geo_country_code,omitempty"` // geolocated country when it differs from country_code
	City             *string   `json:"city,omitempty"`
	Endpoint         *string   `json:"endpoint,omitempty"`
	HealthStatus     string    `json:"health_status"`
	LatencyMs        *int      `json:"latency_ms,omitempty"`
	InterfaceID      *int      `json:"interface_id,omitempty"`
	InterfaceName    *string   `json:"interface_name,omitempty"`
	AgentID          *string   `json:"agent_id,omitempty"`
	IsConnected      bool      `json:"is_connected"`
	Priority         *int      `json:"priority,omitempty"`
	Weight           *int      `json:"weight,omitempty"`
	NetworkNamespace *string   `json:"network_namespace,omitempty"`
	DNSOnly          bool      `json:"dns_only"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// UnifiedExitPointListResponse represents a paginated list of VPN exit points.
type UnifiedExitPointListResponse struct {
	Exits      []UnifiedVPNExitPoint  `json:"exits"`
	Total      int                    `json:"total"`
	Page       int                    `json:"page"`
	PageSize   int                    `json:"page_size"`
	TotalPages int                    `json:"total_pages"`
	Stats      *UnifiedExitPointStats `json:"stats,omitempty"` // Atomic stats computed with exits
}

// UnifiedExitPointStats represents aggregate statistics for exit points.
type UnifiedExitPointStats struct {
	TotalExits     int `json:"total_exits"`
	HealthyExits   int `json:"healthy_exits"`
	WireGuardCount int `json:"wireguard_count"`
	OpenVPNCount   int `json:"openvpn_count"`
	ConnectedExits int `json:"connected_exits"`
	CountriesCount int `json:"countries_count"`
}

// UnifiedExitPointFilter represents query filters for listing exit points.
type UnifiedExitPointFilter struct {
	Protocol     *string `json:"protocol,omitempty"`
	InterfaceID  *int    `json:"interface_id,omitempty"`
	HealthStatus *string `json:"health_status,omitempty"`
	CountryCode  *string `json:"country_code,omitempty"`
	Search       *string `json:"search,omitempty"`
	Page         int     `json:"page"`
	PageSize     int     `json:"page_size"`
}

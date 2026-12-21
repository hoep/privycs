package main

import (
	"time"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// InterfaceResponse represents a WireGuard interface with peers
type InterfaceResponse struct {
	ID                         int                  `json:"id"`
	AgentID                    string               `json:"agent_id"`
	InterfaceName              string               `json:"interface_name"`
	InterfaceType              string               `json:"interface_type"`           // Legacy: kept for backward compatibility
	InterfaceRole              string               `json:"interface_role,omitempty"` // NEW: server, routing, overlay, overlay_providers, overlay_clients
	InterfaceMode              string               `json:"interface_mode,omitempty"` // NEW: server, client, hybrid
	ListenPort                 *int                 `json:"listen_port"`
	PublicKey                  string               `json:"public_key"`
	Address                    []string             `json:"address"`
	DNS                        []string             `json:"dns"`
	MTU                        int                  `json:"mtu"`
	FwMark                     int                  `json:"fw_mark,omitempty"` // Firewall mark for policy routing
	Table                      string               `json:"table,omitempty"`   // Routing table
	PreUp                      string               `json:"pre_up,omitempty"`
	PostUp                     string               `json:"post_up,omitempty"`
	PreDown                    string               `json:"pre_down,omitempty"`
	PostDown                   string               `json:"post_down,omitempty"`
	Description                string               `json:"description,omitempty"` // Interface description/notes
	ConfigFilePath             string               `json:"config_file_path"`
	Status                     string               `json:"status"`
	PeerCount                  int                  `json:"peer_count"`
	ConnectedPeers             int                  `json:"connected_peers"`
	Peers                      []PeerResponse       `json:"peers,omitempty"`
	CreatedAt                  time.Time            `json:"created_at"`
	UpdatedAt                  time.Time            `json:"updated_at"`
	Statistics                 *InterfaceStatistics `json:"statistics,omitempty"`
	NATConfig                  *NATConfigResponse   `json:"nat_config,omitempty"`                    // NEW: NAT configuration
	ExternalInterface          string               `json:"external_interface,omitempty"`            // NEW: External interface for NAT
	OverlayProviderInterfaceID *int                 `json:"overlay_provider_interface_id,omitempty"` // For overlay_clients: link to provider interface
	OverlayRoutingPolicy       string               `json:"overlay_routing_policy,omitempty"`        // For overlay_clients: lowest_latency, round_robin, geo_nearest, manual
	Autostart                  bool                 `json:"autostart"`                               // Whether interface auto-starts on boot
	SystemdEnabled             bool                 `json:"systemd_enabled"`                         // Whether systemd service is enabled
	// AmneziaWG state. ObfuscationEnabled=true means the interface runs
	// awg-quick; peer-create modals consult these fields to decide
	// whether to render the per-peer Jc/Jmin/Jmax override section.
	ObfuscationEnabled bool                           `json:"obfuscation_enabled"`
	ObfuscationConfig  *entities.AWGObfuscationConfig `json:"obfuscation_config,omitempty"`
}

// PeerResponse represents a WireGuard peer
type PeerResponse struct {
	ID                  int        `json:"id"`
	PublicKey           string     `json:"public_key"`
	PeerName            string     `json:"peer_name,omitempty"`
	Endpoint            string     `json:"endpoint,omitempty"`
	ConnectedIP         string     `json:"connected_ip,omitempty"`
	AllowedIPs          []string   `json:"allowed_ips"`
	PersistentKeepalive *int       `json:"persistent_keepalive,omitempty"`
	PeerType            string     `json:"peer_type,omitempty"`
	LastHandshake       *time.Time `json:"last_handshake,omitempty"`
	RxBytes             int64      `json:"rx_bytes"`
	TxBytes             int64      `json:"tx_bytes"`
	IsConnected         bool       `json:"is_connected"`
	LatencyMs           *float64   `json:"latency_ms,omitempty"`
}

// InterfaceStatistics represents aggregated statistics for an interface
type InterfaceStatistics struct {
	TotalRxBytes int64   `json:"total_rx_bytes"`
	TotalTxBytes int64   `json:"total_tx_bytes"`
	AvgLatencyMs float64 `json:"avg_latency_ms"`
}

// InterfaceCreateRequest represents request to create new interface
type InterfaceCreateRequest struct {
	AgentID       string   `json:"agent_id"`
	InterfaceName string   `json:"interface_name"`
	InterfaceType string   `json:"interface_type"`           // Legacy: kept for backward compatibility
	InterfaceRole string   `json:"interface_role,omitempty"` // NEW: server, routing, overlay, overlay_providers, overlay_clients
	InterfaceMode string   `json:"interface_mode,omitempty"` // NEW: server, client, hybrid
	ListenPort    int      `json:"listen_port"`
	PrivateKey    string   `json:"private_key,omitempty"` // Optional: auto-generated if not provided
	PublicKey     string   `json:"public_key,omitempty"`  // Optional: derived from private key if not provided
	Address       []string `json:"address"`
	DNS           []string `json:"dns,omitempty"`
	MTU           int      `json:"mtu,omitempty"`
	FwMark        int      `json:"fw_mark,omitempty"`   // Firewall mark for policy routing
	Table         string   `json:"table,omitempty"`     // Routing table (e.g., "off", "auto", or table number)
	PreUp         string   `json:"pre_up,omitempty"`    // Hook script before interface up
	PostUp        string   `json:"post_up,omitempty"`   // Hook script after interface up
	PreDown       string   `json:"pre_down,omitempty"`  // Hook script before interface down
	PostDown      string   `json:"post_down,omitempty"` // Hook script after interface down
	// The operator's own hook commands (one per line), appended after the
	// role-generated ones. post_up/pre_down/post_down above mirror the
	// generated conf; these are stored apart (custom_* columns).
	CustomPostUp               *string             `json:"custom_post_up,omitempty"`
	CustomPreDown              *string             `json:"custom_pre_down,omitempty"`
	CustomPostDown             *string             `json:"custom_post_down,omitempty"`
	Description                string              `json:"description,omitempty"` // Interface description/notes
	Autostart                  bool                `json:"autostart,omitempty"`   // Auto-start on boot
	Peers                      []PeerCreateRequest `json:"peers,omitempty"`
	NATConfig                  *NATConfigRequest   `json:"nat_config,omitempty"`                    // NEW: NAT configuration
	OverlayProviderInterfaceID *int                `json:"overlay_provider_interface_id,omitempty"` // For overlay_clients: link to provider interface
	OverlayProviderVPNType     string              `json:"overlay_provider_vpn_type,omitempty"`     // For overlay_clients: 'wireguard' or 'openvpn'
	OverlayRoutingPolicy       string              `json:"overlay_routing_policy,omitempty"`        // For overlay_clients: lowest_latency, round_robin, geo_nearest, manual

	// AmneziaWG (DPI-bypass obfuscation). When ObfuscationEnabled=true the
	// agent runs awg-quick instead of wg-quick and emits the AWG fields
	// from ObfuscationConfig in the [Interface] block. Both default to
	// vanilla-WG semantics when the toggle is off (false / nil).
	ObfuscationEnabled bool                           `json:"obfuscation_enabled,omitempty"`
	ObfuscationConfig  *entities.AWGObfuscationConfig `json:"obfuscation_config,omitempty"`
}

// NATConfigRequest represents NAT configuration in API requests
type NATConfigRequest struct {
	ExternalInterface string `json:"external_interface,omitempty"`
	EnableIPv4NAT     bool   `json:"enable_ipv4_nat,omitempty"`
	EnableIPv6NAT     bool   `json:"enable_ipv6_nat,omitempty"`
}

// NATConfigResponse represents NAT configuration in API responses
type NATConfigResponse struct {
	ExternalInterface string `json:"external_interface"`
	EnableIPv4NAT     bool   `json:"enable_ipv4_nat"`
	EnableIPv6NAT     bool   `json:"enable_ipv6_nat"`
}

// PeerCreateRequest represents request to create/add peer
type PeerCreateRequest struct {
	PublicKey           string   `json:"public_key"`
	PeerName            string   `json:"peer_name,omitempty"`
	PresharedKey        string   `json:"preshared_key,omitempty"`
	Endpoint            string   `json:"endpoint,omitempty"`
	AllowedIPs          []string `json:"allowed_ips"`
	PersistentKeepalive *int     `json:"persistent_keepalive,omitempty"`
	PeerType            string   `json:"peer_type,omitempty"`
	OwnerUserID         string   `json:"owner_user_id,omitempty"` // NEW: Owner of this peer for access control

	// Optional per-peer override of Jc/Jmin/Jmax for AWG-enabled
	// interfaces. Custom UnmarshalJSON on AWGPeerObfuscationOverrides
	// rejects any other AWG field at decode time. Nil means the peer
	// inherits its parent interface's obfuscation config unchanged.
	ObfuscationOverrides *entities.AWGPeerObfuscationOverrides `json:"obfuscation_overrides,omitempty"`
}

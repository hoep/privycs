package main

import (
	"time"
)

// ============================================================================
// NAT TRAVERSAL TYPE DEFINITIONS
// ============================================================================
// Gateway-centric STUN/TURN relay infrastructure for clients behind
// restrictive NATs. Uses struct composition to stay under 15-field limit.
// ============================================================================

// ============================================================================
// GLOBAL CONFIG (gateway-level STUN/TURN server settings)
// ============================================================================

// NATTraversalSTUNConfig contains STUN server settings
type NATTraversalSTUNConfig struct {
	STUNEnabled bool `json:"stun_enabled" db:"stun_enabled"`
	STUNPort    int  `json:"stun_port" db:"stun_port"`
}

// NATTraversalTURNConfig contains TURN relay server settings
type NATTraversalTURNConfig struct {
	TURNEnabled              bool   `json:"turn_enabled" db:"turn_enabled"`
	TURNRelayPortMin         int    `json:"turn_relay_port_min" db:"turn_relay_port_min"`
	TURNRelayPortMax         int    `json:"turn_relay_port_max" db:"turn_relay_port_max"`
	TURNTLSEnabled           bool   `json:"turn_tls_enabled" db:"turn_tls_enabled"`
	TURNTLSPort              int    `json:"turn_tls_port" db:"turn_tls_port"`
	TURNExternalIP           string `json:"turn_external_ip" db:"turn_external_ip"`
	TURNRealm                string `json:"turn_realm" db:"turn_realm"`
	TURNMaxAllocations       int    `json:"turn_max_allocations" db:"turn_max_allocations"`
	TURNCredentialTTLSeconds int    `json:"turn_credential_ttl_seconds" db:"turn_credential_ttl_seconds"`
	// TURNTLSHostname is the name TURN-over-TLS clients connect to; its
	// certificate comes from the gateway's Let's Encrypt lineages. Stored in
	// system_config (no column).
	TURNTLSHostname string `json:"turn_tls_hostname" db:"-"`
}

// NATTraversalConfig is the global NAT traversal configuration (singleton row)
type NATTraversalConfig struct {
	ID int `json:"id" db:"id"`
	NATTraversalSTUNConfig
	NATTraversalTURNConfig
	TURNSharedSecret string    `json:"-" db:"turn_shared_secret"` // Never exposed via API
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}

// ============================================================================
// PER-AGENT CONFIG (TCP tunnel for WireGuard UDP-over-TCP)
// ============================================================================

// NATTraversalAgentConfig is the per-agent TCP tunnel configuration
type NATTraversalAgentConfig struct {
	ID               int       `json:"id" db:"id"`
	AgentID          string    `json:"agent_id" db:"agent_id"`
	TCPTunnelEnabled bool      `json:"tcp_tunnel_enabled" db:"tcp_tunnel_enabled"`
	TCPTunnelPort    int       `json:"tcp_tunnel_port" db:"tcp_tunnel_port"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}

// ============================================================================
// PER-INTERFACE TCP TUNNELS (multi-tunnel support)
// ============================================================================

// TCPTunnel represents a TCP tunnel configuration for a specific WireGuard interface
type TCPTunnel struct {
	ID            int       `json:"id" db:"id"`
	AgentID       string    `json:"agent_id" db:"agent_id"`
	InterfaceID   int       `json:"interface_id" db:"interface_id"`
	InterfaceName string    `json:"interface_name" db:"interface_name"`
	TCPPort       int       `json:"tcp_port" db:"tcp_port"`
	WGPort        int       `json:"wg_port" db:"wg_port"`
	Enabled       bool      `json:"enabled" db:"enabled"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// ============================================================================
// CREDENTIALS (RFC 5766 time-limited TURN authentication)
// ============================================================================

// NATTraversalCredential represents a short-term TURN credential
// Username format: unix_expiry:user_id:agent_id
// Credential: base64(HMAC-SHA1(username, shared_secret))
type NATTraversalCredential struct {
	ID         int       `json:"id" db:"id"`
	Username   string    `json:"username" db:"username"`
	Credential string    `json:"credential" db:"credential"`
	UserID     string    `json:"user_id,omitempty" db:"user_id"`
	AgentID    string    `json:"agent_id,omitempty" db:"agent_id"`
	PeerID     *int      `json:"peer_id,omitempty" db:"peer_id"`
	Protocol   string    `json:"protocol,omitempty" db:"protocol"`
	ExpiresAt  time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// NATTraversalCredentialRequest is the API request to generate a TURN credential
type NATTraversalCredentialRequest struct {
	AgentID  string `json:"agent_id"`
	PeerID   *int   `json:"peer_id,omitempty"`
	Protocol string `json:"protocol,omitempty"` // wireguard, openvpn, ipsec
}

// ============================================================================
// SESSIONS (active relay monitoring)
// ============================================================================

// NATTraversalSession represents an active or completed relay session
type NATTraversalSession struct {
	ID               int        `json:"id" db:"id"`
	CredentialID     *int       `json:"credential_id,omitempty" db:"credential_id"`
	AgentID          string     `json:"agent_id" db:"agent_id"`
	ClientIP         string     `json:"client_ip" db:"client_ip"`
	ClientPort       int        `json:"client_port" db:"client_port"`
	RelayIP          string     `json:"relay_ip,omitempty" db:"relay_ip"`
	RelayPort        int        `json:"relay_port,omitempty" db:"relay_port"`
	PeerIP           string     `json:"peer_ip,omitempty" db:"peer_ip"`
	PeerPort         int        `json:"peer_port,omitempty" db:"peer_port"`
	Protocol         string     `json:"protocol,omitempty" db:"protocol"`
	NATType          string     `json:"nat_type,omitempty" db:"nat_type"`
	ConnectionMethod string     `json:"connection_method" db:"connection_method"`
	BytesRelayedRx   int64      `json:"bytes_relayed_rx" db:"bytes_relayed_rx"`
	BytesRelayedTx   int64      `json:"bytes_relayed_tx" db:"bytes_relayed_tx"`
	StartedAt        time.Time  `json:"started_at" db:"started_at"`
	EndedAt          *time.Time `json:"ended_at,omitempty" db:"ended_at"`
}

// ============================================================================
// API RESPONSE TYPES
// ============================================================================

// NATTraversalStatusResponse is the API response for TURN server status
type NATTraversalStatusResponse struct {
	ServerRunning     bool   `json:"server_running"`
	STUNEnabled       bool   `json:"stun_enabled"`
	TURNEnabled       bool   `json:"turn_enabled"`
	ListenAddress     string `json:"listen_address,omitempty"`
	TLSRunning        bool   `json:"tls_running"`
	TLSAddress        string `json:"tls_address,omitempty"`
	TLSError          string `json:"tls_error,omitempty"`
	ActiveAllocations int    `json:"active_allocations"`
	TotalBytesRelayed int64  `json:"total_bytes_relayed"`
	UptimeSeconds     int64  `json:"uptime_seconds"`
}

// NATTraversalConfigUpdateRequest is the API request to update global config
type NATTraversalConfigUpdateRequest struct {
	STUNEnabled              *bool   `json:"stun_enabled,omitempty"`
	STUNPort                 *int    `json:"stun_port,omitempty"`
	TURNEnabled              *bool   `json:"turn_enabled,omitempty"`
	TURNRelayPortMin         *int    `json:"turn_relay_port_min,omitempty"`
	TURNRelayPortMax         *int    `json:"turn_relay_port_max,omitempty"`
	TURNTLSEnabled           *bool   `json:"turn_tls_enabled,omitempty"`
	TURNTLSPort              *int    `json:"turn_tls_port,omitempty"`
	TURNExternalIP           *string `json:"turn_external_ip,omitempty"`
	TURNRealm                *string `json:"turn_realm,omitempty"`
	TURNMaxAllocations       *int    `json:"turn_max_allocations,omitempty"`
	TURNCredentialTTLSeconds *int    `json:"turn_credential_ttl_seconds,omitempty"`
	TURNTLSHostname          *string `json:"turn_tls_hostname,omitempty"`
}

// ClientNATTraversalInfo is embedded in VPN client config responses
// to provide NAT traversal connection info for the Privycs client app
type ClientNATTraversalInfo struct {
	STUNServer     string `json:"stun_server,omitempty"`     // "gateway.example.com:3478"
	TURNServer     string `json:"turn_server,omitempty"`     // "gateway.example.com:3478"
	TURNSServer    string `json:"turns_server,omitempty"`    // "gateway.example.com:5349"
	TURNUsername   string `json:"turn_username,omitempty"`   // Time-limited username
	TURNCredential string `json:"turn_credential,omitempty"` // HMAC credential
	ExpiresAt      int64  `json:"expires_at,omitempty"`      // Unix timestamp
	TCPTunnelHost  string `json:"tcp_tunnel_host,omitempty"` // Agent TCP tunnel host
	TCPTunnelPort  int    `json:"tcp_tunnel_port,omitempty"` // Agent TCP tunnel port
}

// NATType constants for NAT type detection results
const (
	NATTypeFullCone       = "full_cone"
	NATTypeRestrictedCone = "restricted_cone"
	NATTypePortRestricted = "port_restricted"
	NATTypeSymmetric      = "symmetric"
	NATTypeUnknown        = "unknown"
)

// ConnectionMethod constants
const (
	ConnectionMethodDirect    = "direct"
	ConnectionMethodSTUN      = "stun_assisted"
	ConnectionMethodTURNRelay = "turn_relay"
	ConnectionMethodTCPTunnel = "tcp_tunnel"
)

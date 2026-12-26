package main

import "time"

// ConnectEnrollmentToken represents a one-time or multi-use enrollment token
// for privycs-connect clients. When a client enrolls with this token,
// the gateway auto-provisions a WireGuard peer and returns a full config.
type ConnectEnrollmentToken struct {
	ID int `json:"id"`
	// Token is returned once, by the create call. Lists carry TokenHint.
	Token          string `json:"token,omitempty"`
	TokenHint      string `json:"token_hint,omitempty"`
	Label          string `json:"label"`
	InterfaceID    int    `json:"interface_id"`
	InterfaceName  string `json:"interface_name,omitempty"` // Joined from wireguard_interfaces
	PeerType       string `json:"peer_type"`
	TunnelType     string `json:"tunnel_type"`     // "full" or "split"
	ServerNetworks string `json:"server_networks"` // Comma-separated for split tunnel
	DNSOverride    string `json:"dns_override"`
	// Router mode: the enrolled client acts as a route-only VPN router for a
	// downstream LAN. AdvertisedRoutes are the comma-separated LAN subnets
	// (dual-stack) reachable behind the client; RouterNAT toggles MASQUERADE
	// on the client (false = pure route-only, the default).
	RouterMode       bool      `json:"router_mode"`
	AdvertisedRoutes string    `json:"advertised_routes"`
	RouterNAT        bool      `json:"router_nat"`
	ExpiresAt        time.Time `json:"expires_at"`
	MaxUses          int       `json:"max_uses"`
	UseCount         int       `json:"use_count"`
	IsRevoked        bool      `json:"is_revoked"`
	CreatedBy        *string   `json:"created_by,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	// UserID is the user the enrolled devices belong to; they get that user's
	// network access grants. Empty: no owner, internal networks stay closed.
	UserID string `json:"user_id"`
}

// ConnectEnrollmentRequest is the payload sent by privycs-connect during enrollment
type ConnectEnrollmentRequest struct {
	Token    string `json:"token"`
	Hostname string `json:"hostname"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	Version  string `json:"version"`
}

// ConnectEnrollmentResponse is returned after successful enrollment
type ConnectEnrollmentResponse struct {
	Success  bool                    `json:"success"`
	PeerID   int                     `json:"peer_id"`
	AgentID  string                  `json:"agent_id"`
	Config   ConnectWireGuardConfig  `json:"config"`
	NATInfo  *ClientNATTraversalInfo `json:"nat_traversal,omitempty"`
	JWTToken string                  `json:"connect_token"` // For reconnect/refresh
	Router   *ConnectRouterConfig    `json:"router,omitempty"`
}

// ConnectRouterConfig is the client-facing router-mode block. When present and
// Enabled, the privycs-connect client enables IP forwarding for the downstream
// LAN it advertises (a route-only VPN router).
type ConnectRouterConfig struct {
	Enabled bool `json:"enabled"`
	// AdvertisedRoutes are the downstream LAN subnets behind the client (dual-stack).
	// The client sets FORWARD/MASQUERADE rules for these.
	AdvertisedRoutes string `json:"advertised_routes"`
	// ReturnRoutes are the VPN subnet(s) the client must route INTO the tunnel so
	// replies from the LAN reach the VPN clients. With "Table = off" wg-quick
	// installs no routes, so the client adds these manually. Dual-stack.
	ReturnRoutes string `json:"return_routes"`
	// NAT masquerades VPN->LAN on the client. false = pure route-only (default).
	NAT bool `json:"nat"`
}

// ConnectWireGuardConfig is the complete WireGuard config for the enrolled client
type ConnectWireGuardConfig struct {
	Interface ConnectInterfaceConfig `json:"interface"`
	Peer      ConnectPeerConfig      `json:"peer"`
}

// ConnectInterfaceConfig is the [Interface] section
type ConnectInterfaceConfig struct {
	PrivateKey string `json:"private_key"`
	Address    string `json:"address"`
	DNS        string `json:"dns"`
	// MTU is set for devices of a shield, which need a smaller one. 0 leaves the
	// choice to the device.
	MTU int `json:"mtu,omitempty"`
	// Obfuscation carries the pre-rendered AmneziaWG Jc/Jmin/Jmax/S/H/I
	// lines that the client must append to the [Interface] section when
	// the parent interface runs awg-quick. Empty for vanilla WireGuard
	// interfaces so the client's generated .conf stays byte-identical
	// to pre-AWG output. Per-peer Jc/Jmin/Jmax overrides (if any) are
	// merged on top of interface defaults before rendering.
	Obfuscation string `json:"obfuscation,omitempty"`
}

// ConnectPeerConfig is the [Peer] section
type ConnectPeerConfig struct {
	PublicKey           string `json:"public_key"`
	PresharedKey        string `json:"preshared_key,omitempty"`
	Endpoint            string `json:"endpoint"`
	AllowedIPs          string `json:"allowed_ips"`
	PersistentKeepalive int    `json:"persistent_keepalive"`
}

// ConnectClientCredential tracks JWT credentials for enrolled clients
type ConnectClientCredential struct {
	ID          int        `json:"id"`
	PeerID      int        `json:"peer_id"`
	JWTSecret   string     `json:"-"` // Never expose
	Hostname    string     `json:"hostname"`
	OS          string     `json:"os"`
	Arch        string     `json:"arch"`
	EnrolledVia *int       `json:"enrolled_via,omitempty"`
	IsRevoked   bool       `json:"is_revoked"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// ConnectRefreshResponse is returned on credential refresh
type ConnectRefreshResponse struct {
	NATInfo *ClientNATTraversalInfo `json:"nat_traversal,omitempty"`
}

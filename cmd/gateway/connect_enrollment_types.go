package main

import "time"

// ConnectEnrollmentToken represents a one-time or multi-use enrollment token
// for privycs-connect clients. When a client enrolls with this token,
// the gateway auto-provisions a WireGuard peer and returns a full config.
type ConnectEnrollmentToken struct {
	ID             int       `json:"id"`
	Token          string    `json:"token"`
	Label          string    `json:"label"`
	InterfaceID    int       `json:"interface_id"`
	InterfaceName  string    `json:"interface_name,omitempty"` // Joined from wireguard_interfaces
	PeerType       string    `json:"peer_type"`
	TunnelType     string    `json:"tunnel_type"`     // "full" or "split"
	ServerNetworks string    `json:"server_networks"` // Comma-separated for split tunnel
	DNSOverride    string    `json:"dns_override"`
	ExpiresAt      time.Time `json:"expires_at"`
	MaxUses        int       `json:"max_uses"`
	UseCount       int       `json:"use_count"`
	IsRevoked      bool      `json:"is_revoked"`
	CreatedBy      *string   `json:"created_by,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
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

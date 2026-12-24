package main

import "time"

// ============================================================================
// CONNECT V2 ENROLLMENT TYPES
// ============================================================================
// V2 enrollment returns configs for ALL available protocols (WireGuard,
// OpenVPN, IPSec) in a single response. The client can then switch protocols
// without re-enrolling.

// ConnectEnrollmentV2Request is the payload for v2 enrollment
type ConnectEnrollmentV2Request struct {
	Token    string `json:"token"`
	Hostname string `json:"hostname"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	Version  string `json:"version"`
	// Requested protocols (empty = all available)
	Protocols []string `json:"protocols,omitempty"`
}

// ConnectEnrollmentV2Response is the v2 multi-protocol enrollment response
type ConnectEnrollmentV2Response struct {
	Success            bool                    `json:"success"`
	PeerID             int                     `json:"peer_id"`
	AgentID            string                  `json:"agent_id"`
	AvailableProtocols []string                `json:"available_protocols"`
	DefaultProtocol    string                  `json:"default_protocol"`
	WireGuard          *ConnectWireGuardConfig `json:"wireguard,omitempty"`
	OpenVPN            *ConnectOpenVPNConfig   `json:"openvpn,omitempty"`
	IPSec              *ConnectIPSecConfig     `json:"ipsec,omitempty"`
	NATInfo            *ClientNATTraversalInfo `json:"nat_traversal,omitempty"`
	JWTToken           string                  `json:"connect_token"`
	EnrolledAt         time.Time               `json:"enrolled_at"`
	GatewayURL         string                  `json:"gateway_url,omitempty"`
	Router             *ConnectRouterConfig    `json:"router,omitempty"`
}

// ConnectOpenVPNConfig holds the complete OpenVPN config for an enrolled client
type ConnectOpenVPNConfig struct {
	ClientID   int    `json:"client_id"`
	ConfigFile string `json:"config_file"` // Full .ovpn content
	Protocol   string `json:"protocol"`    // udp or tcp
	Port       int    `json:"port"`
	Endpoint   string `json:"endpoint"`
}

// ConnectIPSecConfig holds the IKEv2/IPSec config for an enrolled client
type ConnectIPSecConfig struct {
	ConnectionID  int    `json:"connection_id"`
	RemoteAddress string `json:"remote_address"`
	RemoteID      string `json:"remote_id"`
	LocalID       string `json:"local_id"`
	IKEProposals  string `json:"ike_proposals"`
	ESPProposals  string `json:"esp_proposals"`
	// RemoteTS lists the networks a split tunnel reaches; empty: everything.
	RemoteTS      string `json:"remote_ts,omitempty"`
	CACertPEM     string `json:"ca_cert_pem,omitempty"`
	ClientCertPEM string `json:"client_cert_pem,omitempty"`
	ClientKeyPEM  string `json:"client_key_pem,omitempty"`
	// Platform-specific profiles (pre-generated)
	IOSProfile     string `json:"ios_profile,omitempty"`     // .mobileconfig base64
	AndroidProfile string `json:"android_profile,omitempty"` // .sswan base64
	LinuxConfig    string `json:"linux_config,omitempty"`    // swanctl.conf content
}

// ConnectConfigResponse is returned by GET /api/v1/connect/config/{protocol}
type ConnectConfigResponse struct {
	Protocol  string                  `json:"protocol"`
	WireGuard *ConnectWireGuardConfig `json:"wireguard,omitempty"`
	OpenVPN   *ConnectOpenVPNConfig   `json:"openvpn,omitempty"`
	IPSec     *ConnectIPSecConfig     `json:"ipsec,omitempty"`
	NATInfo   *ClientNATTraversalInfo `json:"nat_traversal,omitempty"`
}

// ConnectQREnrollmentResponse is returned by POST /api/v1/connect/enroll/qr
type ConnectQREnrollmentResponse struct {
	QRCodeBase64 string `json:"qr_code_base64"` // data:image/png;base64,...
	QRCodeURL    string `json:"qr_code_url"`    // privycs://enroll?gateway=X&token=Y
	Token        string `json:"token"`
	ExpiresAt    string `json:"expires_at"`
}

// ConnectGatewayInfo is returned by GET /api/v1/connect/gateways
type ConnectGatewayInfo struct {
	AgentID     string   `json:"agent_id"`
	Name        string   `json:"name"`
	FQDN        string   `json:"fqdn,omitempty"`
	IPv4        string   `json:"ipv4,omitempty"`
	CountryCode string   `json:"country_code,omitempty"`
	Protocols   []string `json:"protocols"`
	LatencyMS   float64  `json:"latency_ms,omitempty"`
	IsConnected bool     `json:"is_connected"`
}

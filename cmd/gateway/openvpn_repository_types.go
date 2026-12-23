package main

import (
	"time"
)

// ============================================================================
// OpenVPN Repository Types
// ============================================================================
// Shared type definitions for OpenVPN repositories.
// Types are composed using embedded structs to satisfy field count limits
// while maintaining flat JSON serialization.
// ============================================================================

// ============================================================================
// OpenVPN Interface Component Types (for composition)
// ============================================================================

// OVPNInterfaceIdentity contains core identification fields
type OVPNInterfaceIdentity struct {
	ID            int    `json:"id"`
	AgentID       string `json:"agent_id"`
	InterfaceName string `json:"interface_name"`
	InterfaceType string `json:"interface_type"` // server, client, p2p
	InterfaceRole string `json:"interface_role"` // server, client, routing, overlay, etc.
	InterfaceMode string `json:"interface_mode"` // server, client, hybrid
	Description   string `json:"description"`
}

// OVPNInterfaceNetwork contains network configuration
type OVPNInterfaceNetwork struct {
	ListenAddress     string   `json:"listen_address"`
	ListenPort        int      `json:"listen_port"`
	Protocol          string   `json:"protocol"`    // udp, tcp, udp6, tcp6
	DeviceType        string   `json:"device_type"` // tun, tap
	Topology          string   `json:"topology"`    // net30, p2p, subnet
	ServerNetwork     *string  `json:"server_network,omitempty"`
	ServerNetworkIPv6 *string  `json:"server_network_ipv6,omitempty"`
	PushRoutes        []string `json:"push_routes,omitempty"`
	PushDNS           []string `json:"push_dns,omitempty"`
	PushOptions       []string `json:"push_options,omitempty"`
}

// OVPNInterfacePKI contains PKI configuration
type OVPNInterfacePKI struct {
	CAID                *int    `json:"ca_id,omitempty"`
	ServerCert          *string `json:"server_cert,omitempty"`
	ServerKeyEncrypted  *string `json:"server_key_encrypted,omitempty"`
	DHParams            *string `json:"dh_params,omitempty"`
	TLSAuthKey          *string `json:"tls_auth_key,omitempty"`
	TLSCryptKey         *string `json:"tls_crypt_key,omitempty"`
	TLSMode             string  `json:"tls_mode"`                          // none | tls-auth | tls-crypt | tls-crypt-v2
	TLSCryptV2ServerKey *string `json:"tls_crypt_v2_server_key,omitempty"` // tls-crypt-v2 server (wrapping) key
	CRLVerify           bool    `json:"crl_verify"`
}

// OVPNInterfaceAuth contains authentication configuration
type OVPNInterfaceAuth struct {
	AuthType             string  `json:"auth_type"` // certificate, password, both, none
	AuthUserPassVerify   *string `json:"auth_user_pass_verify,omitempty"`
	AuthUserPassOptional bool    `json:"auth_user_pass_optional"`
	UsernameAsCommonName bool    `json:"username_as_common_name"`
}

// OVPNInterfaceSecurity contains security options
type OVPNInterfaceSecurity struct {
	Cipher        string  `json:"cipher"`
	AuthDigest    string  `json:"auth_digest"`
	TLSVersionMin string  `json:"tls_version_min"`
	TLSCipher     *string `json:"tls_cipher,omitempty"`
}

// OVPNInterfaceConnection contains connection options
type OVPNInterfaceConnection struct {
	KeepaliveInterval int     `json:"keepalive_interval"`
	KeepaliveTimeout  int     `json:"keepalive_timeout"`
	MaxClients        int     `json:"max_clients"`
	DuplicateCN       bool    `json:"duplicate_cn"`
	ClientToClient    bool    `json:"client_to_client"`
	Compress          *string `json:"compress,omitempty"`
	TunMTU            int     `json:"tun_mtu"`
}

// OVPNInterfaceLogging contains logging configuration
type OVPNInterfaceLogging struct {
	LogFile        *string `json:"log_file,omitempty"`
	LogVerbosity   int     `json:"log_verbosity"`
	StatusFile     *string `json:"status_file,omitempty"`
	StatusInterval int     `json:"status_interval"`
}

// OVPNInterfaceManagement contains management interface config
type OVPNInterfaceManagement struct {
	ManagementAddress           *string `json:"management_address,omitempty"`
	ManagementPort              *int    `json:"management_port,omitempty"`
	ManagementPasswordEncrypted *string `json:"management_password_encrypted,omitempty"`
}

// OVPNInterfaceScripts contains script paths
type OVPNInterfaceScripts struct {
	ClientConnectScript    *string `json:"client_connect_script,omitempty"`
	ClientDisconnectScript *string `json:"client_disconnect_script,omitempty"`
	UpScript               *string `json:"up_script,omitempty"`
	DownScript             *string `json:"down_script,omitempty"`
	LearnAddressScript     *string `json:"learn_address_script,omitempty"`
}

// OVPNInterfaceStatus contains runtime status
type OVPNInterfaceStatus struct {
	ConfigFilePath *string `json:"config_file_path,omitempty"`
	Status         string  `json:"status"` // active, inactive, error, starting, stopping
	ProcessID      *int    `json:"process_id,omitempty"`
	Autostart      bool    `json:"autostart"`
	SystemdEnabled bool    `json:"systemd_enabled"`
}

// OVPNInterfaceMetadata contains timestamps and joined fields
type OVPNInterfaceMetadata struct {
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
	CAName           *string   `json:"ca_name,omitempty"`
	ClientCount      int       `json:"client_count,omitempty"`
	ConnectedClients int       `json:"connected_clients,omitempty"`
	AgentName        *string   `json:"agent_name,omitempty"`
}

// OVPNInterfaceOverlay contains overlay routing configuration
// Used when interface_role = 'overlay_clients' to specify routing through a provider
type OVPNInterfaceOverlay struct {
	// Provider interface reference (can be WireGuard or OpenVPN)
	OverlayProviderInterfaceID *int    `json:"overlay_provider_interface_id,omitempty"`
	OverlayProviderVPNType     *string `json:"overlay_provider_vpn_type,omitempty"` // 'wireguard' or 'openvpn'
	OverlayRoutingPolicy       string  `json:"overlay_routing_policy"`              // 'manual', 'geo_nearest', 'lowest_latency', 'round_robin'
}

// ============================================================================
// OpenVPN Interface Main Types
// ============================================================================

// OpenVPNInterface represents an OpenVPN interface configuration from the database
type OpenVPNInterface struct {
	OVPNInterfaceIdentity
	OVPNInterfaceNetwork
	OVPNInterfacePKI
	OVPNInterfaceAuth
	OVPNInterfaceSecurity
	OVPNInterfaceConnection
	OVPNInterfaceLogging
	OVPNInterfaceManagement
	OVPNInterfaceScripts
	OVPNInterfaceStatus
	OVPNInterfaceOverlay
	OVPNInterfaceMetadata
}

// CreateOpenVPNInterfaceRequest represents a request to create an OpenVPN interface
type CreateOpenVPNInterfaceRequest struct {
	// Identity fields (not embedded to allow validation)
	AgentID       string `json:"agent_id"`
	InterfaceName string `json:"interface_name"`
	InterfaceType string `json:"interface_type"`
	InterfaceRole string `json:"interface_role"`
	InterfaceMode string `json:"interface_mode"`
	Description   string `json:"description"`

	// Embedded configuration components
	OVPNInterfaceNetwork
	OVPNInterfacePKI
	OVPNInterfaceAuth
	OVPNInterfaceSecurity
	OVPNInterfaceConnection
	OVPNInterfaceLogging
	OVPNInterfaceManagement
	OVPNInterfaceScripts
	OVPNInterfaceOverlay

	// Service config (not embedded to keep flat)
	Autostart bool `json:"autostart"`
}

// OpenVPNInterfaceListFilters represents filters for listing interfaces
type OpenVPNInterfaceListFilters struct {
	AgentID       *string `json:"agent_id,omitempty"`
	InterfaceType *string `json:"interface_type,omitempty"`
	InterfaceRole *string `json:"interface_role,omitempty"`
	Status        *string `json:"status,omitempty"`
	Autostart     *bool   `json:"autostart,omitempty"`
	Limit         int     `json:"limit"`
	Offset        int     `json:"offset"`
}

// ============================================================================
// OpenVPN Client Component Types (for composition)
// ============================================================================

// OVPNClientIdentity contains core identification fields
type OVPNClientIdentity struct {
	ID          int     `json:"id"`
	InterfaceID int     `json:"interface_id"`
	ClientName  string  `json:"client_name"`
	ClientType  string  `json:"client_type"` // client, server, p2p, site
	UserID      *string `json:"user_id,omitempty"`
}

// OVPNClientCertificate contains certificate information
type OVPNClientCertificate struct {
	CertificateCN            *string    `json:"certificate_cn,omitempty"`
	CertificateSerial        *string    `json:"certificate_serial,omitempty"`
	CertificateFingerprint   *string    `json:"certificate_fingerprint,omitempty"`
	CertificateIssuedAt      *time.Time `json:"certificate_issued_at,omitempty"`
	CertificateExpiresAt     *time.Time `json:"certificate_expires_at,omitempty"`
	CertificateRevoked       bool       `json:"certificate_revoked"`
	CertificateRevokedAt     *time.Time `json:"certificate_revoked_at,omitempty"`
	CertificateRevokedReason *string    `json:"certificate_revoked_reason,omitempty"`
	CertificatePEM           *string    `json:"certificate_pem,omitempty"`
	PrivateKeyEncrypted      *string    `json:"private_key_encrypted,omitempty"`
}

// OVPNClientNetwork contains network assignment
type OVPNClientNetwork struct {
	AssignedIP     *string `json:"assigned_ip,omitempty"`
	AssignedIPIPv6 *string `json:"assigned_ip_ipv6,omitempty"`
}

// OVPNClientCCD contains client config directory options
type OVPNClientCCD struct {
	PushRoutes          []string `json:"push_routes,omitempty"`
	IRoute              []string `json:"iroute,omitempty"`
	PushReset           bool     `json:"push_reset"`
	IfconfigPushNetmask *string  `json:"ifconfig_push_netmask,omitempty"`
	CCDConfig           *string  `json:"ccd_config,omitempty"`
	PersistentTunnel    bool     `json:"persistent_tunnel"` // Prevents timeout when device sleeps (mobile clients)
}

// OVPNClientConnection contains connection state
type OVPNClientConnection struct {
	ConnectedSince     *time.Time `json:"connected_since,omitempty"`
	RealAddress        *string    `json:"real_address,omitempty"`
	VirtualAddress     *string    `json:"virtual_address,omitempty"`
	VirtualAddressIPv6 *string    `json:"virtual_address_ipv6,omitempty"`
	BytesReceived      int64      `json:"bytes_received"`
	BytesSent          int64      `json:"bytes_sent"`
	IsConnected        bool       `json:"is_connected"`
	LastRef            *time.Time `json:"last_ref,omitempty"`
	// LastByteDeltaAt is updated by a DB trigger when bytes_received or
	// bytes_sent grow. UI uses it to render activity-state (active/idle/
	// stale/disconnected) — distinguishes phantom connections (status-sync
	// keepalives only) from healthy active sessions.
	LastByteDeltaAt *time.Time `json:"last_byte_delta_at,omitempty"`
	OpenVPNClientID *int       `json:"openvpn_client_id,omitempty"`
	OpenVPNPeerID   *int       `json:"openvpn_peer_id,omitempty"`
}

// OVPNClientMetadata contains timestamps and joined fields
type OVPNClientMetadata struct {
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	InterfaceName   string    `json:"interface_name,omitempty"`
	AgentID         string    `json:"agent_id,omitempty"`
	UserEmail       *string   `json:"user_email,omitempty"`
	PendingDeletion bool      `json:"pending_deletion"`
	// ExpiresAt ends a time-limited access; nil is permanent.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// ============================================================================
// OpenVPN Client Main Types
// ============================================================================

// OpenVPNClient represents an OpenVPN client configuration from the database
type OpenVPNClient struct {
	OVPNClientIdentity
	OVPNClientCertificate
	OVPNClientNetwork
	OVPNClientCCD
	OVPNClientConnection
	OVPNClientMetadata
}

// CreateOpenVPNClientRequest represents a request to create an OpenVPN client
type CreateOpenVPNClientRequest struct {
	// Identity (not embedded to allow validation)
	InterfaceID int     `json:"interface_id"`
	ClientName  string  `json:"client_name"`
	ClientType  string  `json:"client_type"`
	UserID      *string `json:"user_id,omitempty"`

	// Certificate info (subset - no revocation fields on create)
	CertificateCN          *string    `json:"certificate_cn,omitempty"`
	CertificateSerial      *string    `json:"certificate_serial,omitempty"`
	CertificateFingerprint *string    `json:"certificate_fingerprint,omitempty"`
	CertificateIssuedAt    *time.Time `json:"certificate_issued_at,omitempty"`
	CertificateExpiresAt   *time.Time `json:"certificate_expires_at,omitempty"`
	CertificatePEM         *string    `json:"certificate_pem,omitempty"`
	PrivateKeyEncrypted    *string    `json:"private_key_encrypted,omitempty"`

	// Persistent tunnel (prevents disconnect when mobile device sleeps)
	// Default: true for better mobile experience
	PersistentTunnel bool `json:"persistent_tunnel"`

	// Embedded components
	OVPNClientNetwork
	OVPNClientCCD
}

// OpenVPNClientListFilters represents filters for listing clients
type OpenVPNClientListFilters struct {
	InterfaceID *int    `json:"interface_id,omitempty"`
	UserID      *string `json:"user_id,omitempty"`
	IsConnected *bool   `json:"is_connected,omitempty"`
	IsRevoked   *bool   `json:"is_revoked,omitempty"`
	ClientType  *string `json:"client_type,omitempty"`
	SearchQuery *string `json:"search_query,omitempty"` // Search by name or CN
	Limit       int     `json:"limit"`
	Offset      int     `json:"offset"`
}

// ============================================================================
// OpenVPN CA Component Types (for composition)
// ============================================================================

// OVPNCAIdentity contains core identification fields
type OVPNCAIdentity struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	AgentID string `json:"agent_id"`
}

// OVPNCACertData contains certificate data
type OVPNCACertData struct {
	CACert         string `json:"ca_cert"`
	CAKeyEncrypted string `json:"ca_key_encrypted"` // NEVER expose this in API responses
	CASerial       int    `json:"ca_serial"`
}

// OVPNCAConfig contains CA configuration
type OVPNCAConfig struct {
	KeySize   int    `json:"key_size"`
	Digest    string `json:"digest"`
	DaysValid int    `json:"days_valid"`
}

// OVPNCASubject contains X.509 subject fields
type OVPNCASubject struct {
	Country            *string `json:"country,omitempty"`
	State              *string `json:"state,omitempty"`
	Locality           *string `json:"locality,omitempty"`
	Organization       *string `json:"organization,omitempty"`
	OrganizationalUnit *string `json:"organizational_unit,omitempty"`
	CommonName         string  `json:"common_name"`
	Email              *string `json:"email,omitempty"`
}

// OVPNCACRL contains Certificate Revocation List data
type OVPNCACRL struct {
	CRL           *string    `json:"crl,omitempty"`
	CRLUpdatedAt  *time.Time `json:"crl_updated_at,omitempty"`
	CRLNextUpdate *time.Time `json:"crl_next_update,omitempty"`
}

// OVPNCAMetadata contains timestamps and joined fields
type OVPNCAMetadata struct {
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
	InterfaceCount      int       `json:"interface_count,omitempty"`
	ClientCount         int       `json:"client_count,omitempty"`
	CertificatesIssued  int       `json:"certificates_issued,omitempty"`
	CertificatesRevoked int       `json:"certificates_revoked,omitempty"`
}

// ============================================================================
// OpenVPN CA Main Types
// ============================================================================

// OpenVPNCA represents a Certificate Authority from the database
type OpenVPNCA struct {
	OVPNCAIdentity
	OVPNCACertData
	OVPNCAConfig
	OVPNCASubject
	OVPNCACRL
	OVPNCAMetadata
}

// OpenVPNCAPublic represents public CA data safe for API responses (without private key)
type OpenVPNCAPublic struct {
	OVPNCAIdentity
	// Certificate data without private key
	CACert   string `json:"ca_cert"`
	CASerial int    `json:"ca_serial"`

	OVPNCAConfig
	OVPNCASubject

	// CRL timestamps only (not the CRL itself)
	CRLUpdatedAt  *time.Time `json:"crl_updated_at,omitempty"`
	CRLNextUpdate *time.Time `json:"crl_next_update,omitempty"`

	OVPNCAMetadata
}

// CreateOpenVPNCARequest represents a request to create a CA
type CreateOpenVPNCARequest struct {
	// Identity (not embedded for validation)
	Name    string `json:"name"`
	AgentID string `json:"agent_id"`

	// Certificate data
	CACert         string `json:"ca_cert"`
	CAKeyEncrypted string `json:"ca_key_encrypted"`
	CASerial       int    `json:"ca_serial"`

	// Embedded components
	OVPNCAConfig
	OVPNCASubject
}

// OpenVPNCAListFilters represents filters for listing CAs
type OpenVPNCAListFilters struct {
	AgentID *string `json:"agent_id,omitempty"`
	Limit   int     `json:"limit"`
	Offset  int     `json:"offset"`
}

// ============================================================================
// Internal Query Helper Types
// ============================================================================

// queryParams holds common query building parameters
type queryParams struct {
	whereClause string
	args        []interface{}
	argIdx      int
}

// ============================================================================
// Operation Types for Complex Updates
// ============================================================================

// UpdateCertificateRequest contains parameters for certificate updates
type UpdateCertificateRequest struct {
	CertificatePEM      string    `json:"certificate_pem"`
	PrivateKeyEncrypted string    `json:"private_key_encrypted"`
	CertificateCN       string    `json:"certificate_cn"`
	CertificateSerial   string    `json:"certificate_serial"`
	Fingerprint         string    `json:"fingerprint"`
	IssuedAt            time.Time `json:"issued_at"`
	ExpiresAt           time.Time `json:"expires_at"`
}

// ConnectionStatusUpdate contains parameters for connection status updates
type ConnectionStatusUpdate struct {
	IsConnected    bool       `json:"is_connected"`
	RealAddress    string     `json:"real_address"`
	VirtualAddress string     `json:"virtual_address"`
	BytesReceived  int64      `json:"bytes_received"`
	BytesSent      int64      `json:"bytes_sent"`
	ConnectedSince *time.Time `json:"connected_since"`
}

// ToPublic converts an OpenVPNCA to OpenVPNCAPublic (strips private key)
func (ca *OpenVPNCA) ToPublic() *OpenVPNCAPublic {
	return &OpenVPNCAPublic{
		OVPNCAIdentity: ca.OVPNCAIdentity,
		CACert:         ca.CACert,
		CASerial:       ca.CASerial,
		OVPNCAConfig:   ca.OVPNCAConfig,
		OVPNCASubject:  ca.OVPNCASubject,
		CRLUpdatedAt:   ca.CRLUpdatedAt,
		CRLNextUpdate:  ca.CRLNextUpdate,
		OVPNCAMetadata: ca.OVPNCAMetadata,
	}
}

package main

import (
	"time"
)

// ============================================================================
// IPSEC TYPE DEFINITIONS
// ============================================================================
// Following patterns from openvpn_types.go and interfaces_types.go
// Uses struct composition to stay under 15-field limit per component
// ============================================================================

// ============================================================================
// DATABASE MODEL COMPONENTS (Embedded Structs)
// ============================================================================

// IPSecInterfaceIdentity contains identity fields for IPSec interfaces
type IPSecInterfaceIdentity struct {
	ID            int    `json:"id" db:"id"`
	AgentID       string `json:"agent_id" db:"agent_id"`
	InterfaceName string `json:"interface_name" db:"interface_name"`
	InterfaceType string `json:"interface_type" db:"interface_type"`
	InterfaceRole string `json:"interface_role" db:"interface_role"`
	InterfaceMode string `json:"interface_mode" db:"interface_mode"`
}

// IPSecInterfaceNetwork contains network configuration
type IPSecInterfaceNetwork struct {
	ListenPort  int      `json:"listen_port" db:"listen_port"`
	LocalID     *string  `json:"local_id,omitempty" db:"local_id"`
	RemoteID    *string  `json:"remote_id,omitempty" db:"remote_id"`
	LocalAddrs  []string `json:"local_addrs,omitempty" db:"local_addrs"`
	RemoteAddrs []string `json:"remote_addrs,omitempty" db:"remote_addrs"`
	// Address is the server's VPN address in CIDR notation (e.g., "10.100.125.254/24")
	// Like WireGuard/OpenVPN: defines both the gateway IP and the internal network
	Address           *string  `json:"address,omitempty" db:"address"`
	VirtualIPPool     *string  `json:"virtual_ip_pool,omitempty" db:"virtual_ip_pool"`
	VirtualIPPoolIPv6 *string  `json:"virtual_ip_pool_ipv6,omitempty" db:"virtual_ip_pool_ipv6"`
	PushDNS           []string `json:"push_dns,omitempty" db:"push_dns"`
	PushRoutes        []string `json:"push_routes,omitempty" db:"push_routes"`
}

// IPSecInterfaceIKE contains IKE/Phase 1 configuration
type IPSecInterfaceIKE struct {
	IKEVersion      int      `json:"ike_version" db:"ike_version"`
	IKEProposals    []string `json:"ike_proposals,omitempty" db:"ike_proposals"`
	IKELifetime     *string  `json:"ike_lifetime,omitempty" db:"ike_lifetime"`
	RekeyTime       *string  `json:"rekey_time,omitempty" db:"rekey_time"`
	DPDDelay        *string  `json:"dpd_delay,omitempty" db:"dpd_delay"`
	DPDTimeout      *string  `json:"dpd_timeout,omitempty" db:"dpd_timeout"`
	Fragmentation   *string  `json:"fragmentation,omitempty" db:"fragmentation"`
	MobIKE          *bool    `json:"mobike,omitempty" db:"mobike"`
	Encap           *bool    `json:"encap,omitempty" db:"encap"`
	SendCertRequest *bool    `json:"send_cert_request,omitempty" db:"send_cert_request"`
	SendCert        *string  `json:"send_cert,omitempty" db:"send_cert"`
}

// IPSecInterfaceESP contains ESP/Phase 2 (Child SA) configuration
type IPSecInterfaceESP struct {
	ESPProposals []string `json:"esp_proposals,omitempty" db:"esp_proposals"`
	ESPLifetime  *string  `json:"esp_lifetime,omitempty" db:"esp_lifetime"`
	LocalTS      []string `json:"local_ts,omitempty" db:"local_ts"`
	RemoteTS     []string `json:"remote_ts,omitempty" db:"remote_ts"`
	StartAction  *string  `json:"start_action,omitempty" db:"start_action"`
	CloseAction  *string  `json:"close_action,omitempty" db:"close_action"`
	DPDAction    *string  `json:"dpd_action,omitempty" db:"dpd_action"`
	Mode         *string  `json:"mode,omitempty" db:"mode"`
	ReplayWindow *int     `json:"replay_window,omitempty" db:"replay_window"`
	Compress     *bool    `json:"compress,omitempty" db:"compress"`
}

// IPSecInterfaceAuth contains authentication configuration
type IPSecInterfaceAuth struct {
	AuthMethod        string  `json:"auth_method" db:"auth_method"`
	LocalAuthMethod   *string `json:"local_auth_method,omitempty" db:"local_auth_method"`
	RemoteAuthMethod  *string `json:"remote_auth_method,omitempty" db:"remote_auth_method"`
	LocalCertID       *int    `json:"local_cert_id,omitempty" db:"local_cert_id"`
	RemoteCertID      *int    `json:"remote_cert_id,omitempty" db:"remote_cert_id"`
	CAID              *int    `json:"ca_id,omitempty" db:"ca_id"`
	PSKEncrypted      *string `json:"psk_encrypted,omitempty" db:"psk_encrypted"`
	LocalKeyEncrypted *string `json:"local_key_encrypted,omitempty" db:"local_key_encrypted"`
	EAPIdentity       *string `json:"eap_identity,omitempty" db:"eap_identity"`
	EAPMethod         *string `json:"eap_method,omitempty" db:"eap_method"`
	EAPEnabled        bool    `json:"eap_enabled" db:"eap_enabled"`
}

// IPSecEAPUser represents an EAP-MSCHAPv2 user for Windows IKEv2 clients
type IPSecEAPUser struct {
	ID                int       `json:"id" db:"id"`
	InterfaceID       int       `json:"interface_id" db:"interface_id"`
	Username          string    `json:"username" db:"username"`
	PasswordEncrypted string    `json:"-" db:"password_encrypted"`
	Enabled           bool      `json:"enabled" db:"enabled"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time `json:"updated_at" db:"updated_at"`
}

// CreateIPSecEAPUserRequest is the API request for creating an EAP user
type CreateIPSecEAPUserRequest struct {
	Username string `json:"username" validate:"required,min=1,max=255"`
	Password string `json:"password" validate:"required,min=6"`
}

// IPSecInterfaceStatus contains status and metadata
type IPSecInterfaceStatus struct {
	Status    string `json:"status" db:"status"`
	Autostart bool   `json:"autostart" db:"autostart"`
	// PQSafe mirrors the ipsec_interfaces.pq_safe column. When true, the
	// interface uses RFC 8784 PPK on every IKE_AUTH exchange. See
	// ensureIPSecPQSafeSchema for the schema migration.
	PQSafe bool `json:"pq_safe" db:"pq_safe"`
	// PPKID is the public RFC 8784 identifier; null when pq_safe is false.
	PPKID *string `json:"ppk_id,omitempty" db:"ppk_id"`
	// PPKSecretEncrypted is the AES-256-GCM-encrypted 256-bit secret. Never
	// serialised to API clients (json:"-"); decrypted server-side only at
	// swanctl push time.
	PPKSecretEncrypted *string   `json:"-" db:"ppk_secret_encrypted"`
	CreatedAt          time.Time `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time `json:"updated_at" db:"updated_at"`
}

// IPSecInterfaceOverlay contains overlay routing configuration
type IPSecInterfaceOverlay struct {
	OverlayProviderInterfaceID *int `json:"overlay_provider_interface_id,omitempty" db:"overlay_provider_interface_id"`
	// OverlayProviderVPNType identifies which protocol the linked
	// provider interface speaks (wireguard|openvpn|ipsec). The frontend
	// (e.g. ExitPoolConfigModal) needs this to dispatch the lookup of
	// the provider to the right per-protocol API; without it the modal
	// falls back to the client's own vpn_type and 404s when the client
	// and the provider are on different protocols (the common case
	// today: IPSec/OpenVPN shields with a WireGuard overlay pool).
	OverlayProviderVPNType *string `json:"overlay_provider_vpn_type,omitempty" db:"overlay_provider_vpn_type"`
	OverlayRoutingPolicy   *string `json:"overlay_routing_policy,omitempty" db:"overlay_routing_policy"`
}

// ============================================================================
// COMPOSITE DATABASE MODEL
// ============================================================================

// IPSecInterface represents an IPSec interface in the database
type IPSecInterface struct {
	IPSecInterfaceIdentity
	IPSecInterfaceNetwork
	IPSecInterfaceIKE
	IPSecInterfaceESP
	IPSecInterfaceAuth
	IPSecInterfaceStatus
	IPSecInterfaceOverlay

	// Computed fields from JOINs (not stored in DB)
	CAName          string `json:"ca_name,omitempty" db:"ca_name"`
	ConnectionCount int    `json:"connection_count" db:"connection_count"`
	ConnectedCount  int    `json:"connected_count" db:"connected_count"`
}

// ============================================================================
// IPSEC CONNECTION (Child SA / Peer)
// ============================================================================

// IPSecConnection represents an IPSec connection/peer
type IPSecConnection struct {
	ID             int        `json:"id" db:"id"`
	InterfaceID    int        `json:"interface_id" db:"interface_id"`
	ConnectionName string     `json:"connection_name" db:"connection_name"`
	RemoteID       *string    `json:"remote_id,omitempty" db:"remote_id"`
	RemoteAddress  *string    `json:"remote_address,omitempty" db:"remote_address"`
	LocalTS        []string   `json:"local_ts,omitempty" db:"local_ts"`
	RemoteTS       []string   `json:"remote_ts,omitempty" db:"remote_ts"`
	PeerNetworks   []string   `json:"peer_networks,omitempty" db:"peer_networks"`
	ServerNetworks []string   `json:"server_networks,omitempty" db:"server_networks"`
	IsConnected    bool       `json:"is_connected" db:"is_connected"`
	ConnectedSince *time.Time `json:"connected_since,omitempty" db:"connected_since"`
	// LastByteDeltaAt is updated by a DB trigger whenever bytes_in or bytes_out
	// actually grow. Frontend uses it to compute activity_state (active/idle/
	// stale/disconnected) — the boolean IsConnected can no longer distinguish
	// a healthy active client from a phantom that only sends keepalives.
	LastByteDeltaAt *time.Time `json:"last_byte_delta_at,omitempty" db:"last_byte_delta_at"`
	BytesIn         int64      `json:"bytes_in" db:"bytes_in"`
	BytesOut        int64      `json:"bytes_out" db:"bytes_out"`
	PacketsIn       int64      `json:"packets_in" db:"packets_in"`
	PacketsOut      int64      `json:"packets_out" db:"packets_out"`
	IKESAState      *string    `json:"ike_sa_state,omitempty" db:"ike_sa_state"`
	ChildSAState    *string    `json:"child_sa_state,omitempty" db:"child_sa_state"`
	RekeyTime       *time.Time `json:"rekey_time,omitempty" db:"rekey_time"`
	UserID          *string    `json:"user_id,omitempty" db:"user_id"`
	DeviceType      string     `json:"device_type" db:"device_type"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" db:"updated_at"`

	// Computed fields
	InterfaceName string  `json:"interface_name,omitempty" db:"interface_name"`
	AgentID       string  `json:"agent_id,omitempty" db:"agent_id"`
	VirtualIP     *string `json:"virtual_ip,omitempty" db:"virtual_ip"`
	InterfaceRole string  `json:"interface_role,omitempty" db:"interface_role"`
}

// ============================================================================
// CERTIFICATE AUTHORITY
// ============================================================================

// IPSecCertificateAuthority represents an IPSec CA
type IPSecCertificateAuthority struct {
	ID                    int       `json:"id" db:"id"`
	AgentID               string    `json:"agent_id" db:"agent_id"`
	Name                  string    `json:"name" db:"name"`
	CommonName            string    `json:"common_name" db:"common_name"`
	Organization          *string   `json:"organization,omitempty" db:"organization"`
	OrganizationalUnit    *string   `json:"organizational_unit,omitempty" db:"organizational_unit"`
	Country               *string   `json:"country,omitempty" db:"country"`
	State                 *string   `json:"state,omitempty" db:"state"`
	Locality              *string   `json:"locality,omitempty" db:"locality"`
	KeyType               string    `json:"key_type" db:"key_type"`
	KeySize               int       `json:"key_size" db:"key_size"`
	ValidityDays          int       `json:"validity_days" db:"validity_days"`
	CACertificate         string    `json:"ca_certificate" db:"ca_certificate"`
	CAKeyEncrypted        string    `json:"ca_key_encrypted" db:"ca_key_encrypted"`
	CASerial              int       `json:"ca_serial" db:"ca_serial"`
	CRLDistributionPoints []string  `json:"crl_distribution_points,omitempty" db:"crl_distribution_points"`
	IssuedAt              time.Time `json:"issued_at" db:"issued_at"`
	ExpiresAt             time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt             time.Time `json:"created_at" db:"created_at"`
	UpdatedAt             time.Time `json:"updated_at" db:"updated_at"`

	// Computed fields
	CertificateCount int `json:"certificate_count" db:"certificate_count"`
}

// ============================================================================
// CERTIFICATE
// ============================================================================

// IPSecCertificate represents an IPSec certificate
type IPSecCertificate struct {
	ID                  int        `json:"id" db:"id"`
	CAID                int        `json:"ca_id" db:"ca_id"`
	CommonName          string     `json:"common_name" db:"common_name"`
	CertificateType     string     `json:"certificate_type" db:"certificate_type"`
	SerialNumber        string     `json:"serial_number" db:"serial_number"`
	SubjectAltNames     []string   `json:"subject_alt_names,omitempty" db:"subject_alt_names"`
	KeyUsage            []string   `json:"key_usage,omitempty" db:"key_usage"`
	ExtKeyUsage         []string   `json:"ext_key_usage,omitempty" db:"ext_key_usage"`
	Certificate         string     `json:"certificate" db:"certificate"`
	PrivateKeyEncrypted *string    `json:"private_key_encrypted,omitempty" db:"private_key_encrypted"`
	IssuedAt            time.Time  `json:"issued_at" db:"issued_at"`
	ExpiresAt           time.Time  `json:"expires_at" db:"expires_at"`
	RevokedAt           *time.Time `json:"revoked_at,omitempty" db:"revoked_at"`
	RevocationReason    *string    `json:"revocation_reason,omitempty" db:"revocation_reason"`
	CreatedAt           time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at" db:"updated_at"`

	// Computed fields
	CAName string `json:"ca_name,omitempty" db:"ca_name"`
}

// ============================================================================
// OVERLAY PROVIDER
// ============================================================================

// IPSecOverlayProvider represents an IPSec VPN provider (e.g., Mullvad, NordVPN)
type IPSecOverlayProvider struct {
	ID                   int       `json:"id" db:"id"`
	AgentID              string    `json:"agent_id" db:"agent_id"`
	Name                 string    `json:"name" db:"name"`
	ProviderType         string    `json:"provider_type" db:"provider_type"`
	Description          *string   `json:"description,omitempty" db:"description"`
	AuthMethod           string    `json:"auth_method" db:"auth_method"`
	UsernameEncrypted    *string   `json:"username_encrypted,omitempty" db:"username_encrypted"`
	PasswordEncrypted    *string   `json:"password_encrypted,omitempty" db:"password_encrypted"`
	PSKEncrypted         *string   `json:"psk_encrypted,omitempty" db:"psk_encrypted"`
	CertificateEncrypted *string   `json:"certificate_encrypted,omitempty" db:"certificate_encrypted"`
	PrivateKeyEncrypted  *string   `json:"private_key_encrypted,omitempty" db:"private_key_encrypted"`
	CACertificate        *string   `json:"ca_certificate,omitempty" db:"ca_certificate"`
	IKEProposals         []string  `json:"ike_proposals,omitempty" db:"ike_proposals"`
	ESPProposals         []string  `json:"esp_proposals,omitempty" db:"esp_proposals"`
	Enabled              bool      `json:"enabled" db:"enabled"`
	CreatedAt            time.Time `json:"created_at" db:"created_at"`
	UpdatedAt            time.Time `json:"updated_at" db:"updated_at"`

	// Computed fields
	ExitCount       int `json:"exit_count" db:"exit_count"`
	ActiveExitCount int `json:"active_exit_count" db:"active_exit_count"`
}

// ============================================================================
// OVERLAY EXIT
// ============================================================================

// IPSecOverlayExit represents an IPSec overlay exit point
type IPSecOverlayExit struct {
	ID               int        `json:"id" db:"id"`
	ProviderID       int        `json:"provider_id" db:"provider_id"`
	ExitName         string     `json:"exit_name" db:"exit_name"`
	ServerHostname   string     `json:"server_hostname" db:"server_hostname"`
	ServerPort       int        `json:"server_port" db:"server_port"`
	CountryCode      *string    `json:"country_code,omitempty" db:"country_code"`
	City             *string    `json:"city,omitempty" db:"city"`
	RemoteID         *string    `json:"remote_id,omitempty" db:"remote_id"`
	LocalTS          []string   `json:"local_ts,omitempty" db:"local_ts"`
	RemoteTS         []string   `json:"remote_ts,omitempty" db:"remote_ts"`
	Weight           int        `json:"weight" db:"weight"`
	IsActive         bool       `json:"is_active" db:"is_active"`
	HealthStatus     string     `json:"health_status" db:"health_status"`
	LatencyMs        *int       `json:"latency_ms,omitempty" db:"latency_ms"`
	LastHealthCheck  *time.Time `json:"last_health_check,omitempty" db:"last_health_check"`
	LastConnectedAt  *time.Time `json:"last_connected_at,omitempty" db:"last_connected_at"`
	NetworkNamespace *string    `json:"network_namespace,omitempty" db:"network_namespace"`
	VethHostIP       *string    `json:"veth_host_ip,omitempty" db:"veth_host_ip"`
	VethNsIP         *string    `json:"veth_ns_ip,omitempty" db:"veth_ns_ip"`
	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at" db:"updated_at"`

	// Computed fields
	ProviderName string `json:"provider_name,omitempty" db:"provider_name"`
	AgentID      string `json:"agent_id,omitempty" db:"agent_id"`
}

// ============================================================================
// API REQUEST DTOs
// ============================================================================

// CreateIPSecInterfaceRequest is the API request for creating an IPSec interface
type CreateIPSecInterfaceRequest struct {
	AgentID       string `json:"agent_id" validate:"required"`
	InterfaceName string `json:"interface_name" validate:"required,min=1,max=15"`
	InterfaceType string `json:"interface_type" validate:"required,oneof=roadwarrior site-to-site site_to_site hub-spoke overlay_providers overlay_clients"`
	InterfaceRole string `json:"interface_role,omitempty" validate:"omitempty,oneof=server client gateway overlay_providers overlay_clients"`
	InterfaceMode string `json:"interface_mode,omitempty"` // Auto-set to ikev1/ikev2 based on IKEVersion if empty

	// Network Configuration
	ListenPort        int      `json:"listen_port" validate:"omitempty,min=1,max=65535"`
	LocalID           *string  `json:"local_id,omitempty"`
	RemoteID          *string  `json:"remote_id,omitempty"`
	LocalAddrs        []string `json:"local_addrs,omitempty"`
	RemoteAddrs       []string `json:"remote_addrs,omitempty"`
	Address           *string  `json:"address,omitempty" validate:"omitempty,cidr"` // Server VPN address in CIDR (e.g., "10.100.125.254/24")
	VirtualIPPool     *string  `json:"virtual_ip_pool,omitempty"`
	VirtualIPPoolIPv6 *string  `json:"virtual_ip_pool_ipv6,omitempty"`
	PushDNS           []string `json:"push_dns,omitempty"`
	PushRoutes        []string `json:"push_routes,omitempty"`

	// Overlay client linkage. When InterfaceRole=overlay_clients, this MUST
	// point at an existing overlay_providers interface on the same agent —
	// the create handler now rejects nil to surface the missing link early.
	OverlayProviderInterfaceID *int    `json:"overlay_provider_interface_id,omitempty"`
	OverlayProviderVPNType     string  `json:"overlay_provider_vpn_type,omitempty"`
	OverlayRoutingPolicy       *string `json:"overlay_routing_policy,omitempty"`

	// IKE Configuration
	IKEVersion   int      `json:"ike_version" validate:"omitempty,oneof=1 2"`
	IKEProposals []string `json:"ike_proposals,omitempty"`
	IKELifetime  *string  `json:"ike_lifetime,omitempty"`
	DPDDelay     *string  `json:"dpd_delay,omitempty"`
	DPDTimeout   *string  `json:"dpd_timeout,omitempty"`

	// ESP Configuration
	ESPProposals []string `json:"esp_proposals,omitempty"`
	ESPLifetime  *string  `json:"esp_lifetime,omitempty"`
	LocalTS      []string `json:"local_ts,omitempty"`
	RemoteTS     []string `json:"remote_ts,omitempty"`

	// Authentication
	AuthMethod  string  `json:"auth_method" validate:"required,oneof=pubkey psk eap eap-tls eap-mschapv2"`
	CAID        *int    `json:"ca_id,omitempty"`
	LocalCertID *int    `json:"local_cert_id,omitempty"`
	PSK         *string `json:"psk,omitempty"`
	EAPIdentity *string `json:"eap_identity,omitempty"`
	EAPMethod   *string `json:"eap_method,omitempty"`

	// IKE Options
	MobIKE *bool `json:"mobike,omitempty"`
	Encap  *bool `json:"encap,omitempty"`

	// Options
	Autostart bool `json:"autostart"`

	// Post-quantum safe: when true, every connection created under this
	// interface gets a 256-bit RFC 8784 PPK that strongSwan mixes into the
	// IKE_AUTH exchange. Defaults to false (classical-only). Compatible
	// only with strongSwan >= 5.9.6 on both ends; iOS NEVPN and Windows
	// IKEv2 do not support PPK and would fail to connect.
	PQSafe bool `json:"pq_safe,omitempty"`
}

// UpdateIPSecInterfaceRequest is the API request for updating an IPSec interface
type UpdateIPSecInterfaceRequest struct {
	InterfaceName *string `json:"interface_name,omitempty"`
	InterfaceRole *string `json:"interface_role,omitempty"`
	InterfaceMode *string `json:"interface_mode,omitempty"`

	// Network Configuration
	ListenPort        *int     `json:"listen_port,omitempty"`
	LocalID           *string  `json:"local_id,omitempty"`
	RemoteID          *string  `json:"remote_id,omitempty"`
	LocalAddrs        []string `json:"local_addrs,omitempty"`
	RemoteAddrs       []string `json:"remote_addrs,omitempty"`
	Address           *string  `json:"address,omitempty"` // Server VPN address in CIDR (e.g., "10.100.125.254/24")
	VirtualIPPool     *string  `json:"virtual_ip_pool,omitempty"`
	VirtualIPPoolIPv6 *string  `json:"virtual_ip_pool_ipv6,omitempty"`
	PushDNS           []string `json:"push_dns,omitempty"`
	PushRoutes        []string `json:"push_routes,omitempty"`

	// IKE Configuration
	IKEProposals []string `json:"ike_proposals,omitempty"`
	IKELifetime  *string  `json:"ike_lifetime,omitempty"`
	DPDDelay     *string  `json:"dpd_delay,omitempty"`
	DPDTimeout   *string  `json:"dpd_timeout,omitempty"`

	// ESP Configuration
	ESPProposals []string `json:"esp_proposals,omitempty"`
	ESPLifetime  *string  `json:"esp_lifetime,omitempty"`
	LocalTS      []string `json:"local_ts,omitempty"`
	RemoteTS     []string `json:"remote_ts,omitempty"`

	// IKE Options
	MobIKE *bool `json:"mobike,omitempty"`
	Encap  *bool `json:"encap,omitempty"`

	// Authentication / PKI
	AuthMethod  *string `json:"auth_method,omitempty"`
	CAID        *int    `json:"ca_id,omitempty"`
	LocalCertID *int    `json:"local_cert_id,omitempty"`
	EAPEnabled  *bool   `json:"eap_enabled,omitempty"`

	// Options
	Autostart *bool `json:"autostart,omitempty"`

	// Restart Control - signals that identity fields changed and interface must be restarted
	RestartRequired *bool `json:"restart_required,omitempty"`
	IdentityChanged *bool `json:"identity_changed,omitempty"`
}

// CreateIPSecConnectionRequest is the API request for creating an IPSec connection
type CreateIPSecConnectionRequest struct {
	InterfaceID    int      `json:"interface_id" validate:"required"`
	ConnectionName string   `json:"connection_name" validate:"required,min=1,max=100"`
	DeviceType     string   `json:"device_type,omitempty"`
	RemoteID       *string  `json:"remote_id,omitempty"`
	RemoteAddress  *string  `json:"remote_address,omitempty"`
	LocalTS        []string `json:"local_ts,omitempty"`
	RemoteTS       []string `json:"remote_ts,omitempty"`
	PeerNetworks   []string `json:"peer_networks,omitempty"`
	ServerNetworks []string `json:"server_networks,omitempty"`
	UserID         *string  `json:"user_id,omitempty"`
	RemoteCertID   *int     `json:"remote_cert_id,omitempty"`
}

// UpdateIPSecConnectionRequest is the API request for updating an IPSec connection
type UpdateIPSecConnectionRequest struct {
	ConnectionName *string   `json:"connection_name,omitempty"`
	DeviceType     *string   `json:"device_type,omitempty"`
	RemoteID       *string   `json:"remote_id,omitempty"`
	RemoteAddress  *string   `json:"remote_address,omitempty"`
	RemoteCertID   *int      `json:"remote_cert_id,omitempty"`
	PeerNetworks   *[]string `json:"peer_networks,omitempty"`
	ServerNetworks *[]string `json:"server_networks,omitempty"`
}

// CreateIPSecOverlayProviderRequest is the API request for creating an overlay provider
type CreateIPSecOverlayProviderRequest struct {
	AgentID       string   `json:"agent_id" validate:"required"`
	Name          string   `json:"name" validate:"required,min=1,max=100"`
	ProviderType  string   `json:"provider_type" validate:"required,oneof=mullvad nordvpn custom"`
	Description   *string  `json:"description,omitempty"`
	AuthMethod    string   `json:"auth_method" validate:"required,oneof=psk certificate eap"`
	Username      *string  `json:"username,omitempty"`
	Password      *string  `json:"password,omitempty"`
	PSK           *string  `json:"psk,omitempty"`
	Certificate   *string  `json:"certificate,omitempty"`
	PrivateKey    *string  `json:"private_key,omitempty"`
	CACertificate *string  `json:"ca_certificate,omitempty"`
	IKEProposals  []string `json:"ike_proposals,omitempty"`
	ESPProposals  []string `json:"esp_proposals,omitempty"`
	Enabled       bool     `json:"enabled"`
}

// CreateIPSecOverlayExitRequest is the API request for creating an overlay exit
type CreateIPSecOverlayExitRequest struct {
	ProviderID     int      `json:"provider_id" validate:"required"`
	ExitName       string   `json:"exit_name" validate:"required,min=1,max=100"`
	ServerHostname string   `json:"server_hostname" validate:"required"`
	ServerPort     int      `json:"server_port" validate:"omitempty,min=1,max=65535"`
	CountryCode    *string  `json:"country_code,omitempty"`
	City           *string  `json:"city,omitempty"`
	RemoteID       *string  `json:"remote_id,omitempty"`
	LocalTS        []string `json:"local_ts,omitempty"`
	RemoteTS       []string `json:"remote_ts,omitempty"`
	Weight         int      `json:"weight"`
}

// ============================================================================
// API RESPONSE DTOs
// ============================================================================

// IPSecInterfaceResponse is the API response for an IPSec interface
type IPSecInterfaceResponse struct {
	ID            int    `json:"id"`
	AgentID       string `json:"agent_id"`
	InterfaceName string `json:"interface_name"`
	InterfaceType string `json:"interface_type"`
	InterfaceRole string `json:"interface_role"`
	InterfaceMode string `json:"interface_mode"`

	// Network
	ListenPort        int      `json:"listen_port"`
	LocalID           *string  `json:"local_id,omitempty"`
	RemoteID          *string  `json:"remote_id,omitempty"`
	LocalAddrs        []string `json:"local_addrs,omitempty"`
	RemoteAddrs       []string `json:"remote_addrs,omitempty"`
	Address           *string  `json:"address,omitempty"` // Server VPN address in CIDR (e.g., "10.100.125.254/24")
	VirtualIPPool     *string  `json:"virtual_ip_pool,omitempty"`
	VirtualIPPoolIPv6 *string  `json:"virtual_ip_pool_ipv6,omitempty"`
	LocalTS           []string `json:"local_ts,omitempty"`
	RemoteTS          []string `json:"remote_ts,omitempty"`
	PushDNS           []string `json:"push_dns,omitempty"`
	PushRoutes        []string `json:"push_routes,omitempty"`

	// IKE
	IKEVersion   int      `json:"ike_version"`
	IKEProposals []string `json:"ike_proposals,omitempty"`
	IKELifetime  *string  `json:"ike_lifetime,omitempty"`
	DPDDelay     *string  `json:"dpd_delay,omitempty"`
	DPDTimeout   *string  `json:"dpd_timeout,omitempty"`

	// ESP
	ESPProposals []string `json:"esp_proposals,omitempty"`
	ESPLifetime  *string  `json:"esp_lifetime,omitempty"`

	// IKE Options
	MobIKE *bool `json:"mobike,omitempty"`
	Encap  *bool `json:"encap,omitempty"`

	// Auth
	AuthMethod  string `json:"auth_method"`
	CAID        *int   `json:"ca_id,omitempty"`
	LocalCertID *int   `json:"local_cert_id,omitempty"`
	CAName      string `json:"ca_name,omitempty"`
	EAPEnabled  bool   `json:"eap_enabled"`

	// Status
	Status          string `json:"status"`
	Autostart       bool   `json:"autostart"`
	ConnectionCount int    `json:"connection_count"`
	ConnectedCount  int    `json:"connected_count"`

	// Overlay
	OverlayProviderInterfaceID *int    `json:"overlay_provider_interface_id,omitempty"`
	OverlayProviderVPNType     *string `json:"overlay_provider_vpn_type,omitempty"`
	OverlayRoutingPolicy       *string `json:"overlay_routing_policy,omitempty"`

	// Timestamps
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Nested data (optional)
	Connections []IPSecConnectionResponse `json:"connections,omitempty"`
}

// IPSecConnectionResponse is the API response for an IPSec connection
type IPSecConnectionResponse struct {
	ID              int         `json:"id"`
	InterfaceID     int         `json:"interface_id"`
	InterfaceName   string      `json:"interface_name,omitempty"`
	ConnectionName  string      `json:"connection_name"`
	RemoteID        *string     `json:"remote_id,omitempty"`
	RemoteAddress   *string     `json:"remote_address,omitempty"`
	LocalTS         []string    `json:"local_ts,omitempty"`
	RemoteTS        []string    `json:"remote_ts,omitempty"`
	PeerNetworks    []string    `json:"peer_networks,omitempty"`
	ServerNetworks  []string    `json:"server_networks,omitempty"`
	IsConnected     bool        `json:"is_connected"`
	ConnectedSince  *time.Time  `json:"connected_since,omitempty"`
	LastByteDeltaAt *time.Time  `json:"last_byte_delta_at,omitempty"`
	BytesIn         int64       `json:"bytes_in"`
	BytesOut        int64       `json:"bytes_out"`
	IKESAState      *string     `json:"ike_sa_state,omitempty"`
	ChildSAState    *string     `json:"child_sa_state,omitempty"`
	UserID          *string     `json:"user_id,omitempty"`
	DeviceType      string      `json:"device_type"`
	VirtualIP       *string     `json:"virtual_ip,omitempty"`
	InterfaceRole   string      `json:"interface_role,omitempty"`
	MtuWarning      interface{} `json:"mtu_warning"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
}

// IPSecOverlayProviderResponse is the API response for an overlay provider
type IPSecOverlayProviderResponse struct {
	ID              int       `json:"id"`
	AgentID         string    `json:"agent_id"`
	Name            string    `json:"name"`
	ProviderType    string    `json:"provider_type"`
	Description     *string   `json:"description,omitempty"`
	AuthMethod      string    `json:"auth_method"`
	HasCredentials  bool      `json:"has_credentials"`
	HasCertificate  bool      `json:"has_certificate"`
	IKEProposals    []string  `json:"ike_proposals,omitempty"`
	ESPProposals    []string  `json:"esp_proposals,omitempty"`
	Enabled         bool      `json:"enabled"`
	ExitCount       int       `json:"exit_count"`
	ActiveExitCount int       `json:"active_exit_count"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// IPSecOverlayExitResponse is the API response for an overlay exit
type IPSecOverlayExitResponse struct {
	ID               int        `json:"id"`
	ProviderID       int        `json:"provider_id"`
	ProviderName     string     `json:"provider_name,omitempty"`
	ExitName         string     `json:"exit_name"`
	ServerHostname   string     `json:"server_hostname"`
	ServerPort       int        `json:"server_port"`
	CountryCode      *string    `json:"country_code,omitempty"`
	City             *string    `json:"city,omitempty"`
	Weight           int        `json:"weight"`
	IsActive         bool       `json:"is_active"`
	HealthStatus     string     `json:"health_status"`
	LatencyMs        *int       `json:"latency_ms,omitempty"`
	LastHealthCheck  *time.Time `json:"last_health_check,omitempty"`
	LastConnectedAt  *time.Time `json:"last_connected_at,omitempty"`
	NetworkNamespace *string    `json:"network_namespace,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// IPSecStatusResponse is the API response for IPSec daemon status
type IPSecStatusResponse struct {
	DaemonRunning   bool   `json:"daemon_running"`
	Version         string `json:"version,omitempty"`
	Uptime          int64  `json:"uptime"`
	ActiveIKESAs    int    `json:"active_ike_sas"`
	ActiveChildSAs  int    `json:"active_child_sas"`
	HalfOpenIKESAs  int    `json:"half_open_ike_sas"`
	WorkerThreads   int    `json:"worker_threads"`
	WorkerQueueSize int    `json:"worker_queue_size"`
}

// ============================================================================
// LIST/FILTER TYPES
// ============================================================================

// IPSecInterfaceFilter contains filter parameters for listing interfaces
type IPSecInterfaceFilter struct {
	AgentID       *string `json:"agent_id,omitempty"`
	InterfaceType *string `json:"interface_type,omitempty"`
	InterfaceRole *string `json:"interface_role,omitempty"`
	Status        *string `json:"status,omitempty"`
	Search        *string `json:"search,omitempty"`
	Limit         int     `json:"limit"`
	Offset        int     `json:"offset"`
}

// IPSecConnectionFilter contains filter parameters for listing connections
type IPSecConnectionFilter struct {
	InterfaceID *int    `json:"interface_id,omitempty"`
	IsConnected *bool   `json:"is_connected,omitempty"`
	Search      *string `json:"search,omitempty"`
	Limit       int     `json:"limit"`
	Offset      int     `json:"offset"`
}

// IPSecOverlayExitFilter contains filter parameters for listing overlay exits
type IPSecOverlayExitFilter struct {
	ProviderID   *int    `json:"provider_id,omitempty"`
	CountryCode  *string `json:"country_code,omitempty"`
	IsActive     *bool   `json:"is_active,omitempty"`
	HealthStatus *string `json:"health_status,omitempty"`
	Search       *string `json:"search,omitempty"`
	Limit        int     `json:"limit"`
	Offset       int     `json:"offset"`
}

// ============================================================================
// AGENT COMMAND TYPES (for WebSocket communication)
// ============================================================================

// IPSecAgentCommand represents a command to send to the agent
type IPSecAgentCommand struct {
	Command string                 `json:"command"`
	Params  map[string]interface{} `json:"params"`
}

// IPSecAgentResponse represents a response from the agent
type IPSecAgentResponse struct {
	Success bool                   `json:"success"`
	Error   string                 `json:"error,omitempty"`
	Data    map[string]interface{} `json:"data,omitempty"`
}

// IPSecConnectionConfig represents the configuration to send to the agent
type IPSecConnectionConfig struct {
	Name        string             `json:"name"`
	Version     int                `json:"version"`
	LocalAddrs  []string           `json:"local_addrs,omitempty"`
	RemoteAddrs []string           `json:"remote_addrs,omitempty"`
	LocalID     string             `json:"local_id,omitempty"`
	RemoteID    string             `json:"remote_id,omitempty"`
	LocalAuth   IPSecAuthConfig    `json:"local_auth"`
	RemoteAuth  IPSecAuthConfig    `json:"remote_auth"`
	Children    []IPSecChildConfig `json:"children"`
	Proposals   []string           `json:"proposals,omitempty"`
	Rekey       int                `json:"rekey,omitempty"`
	DPDDelay    int                `json:"dpd_delay,omitempty"`
	DPDTimeout  int                `json:"dpd_timeout,omitempty"`
	Pools       []string           `json:"pools,omitempty"`
}

// IPSecAuthConfig represents authentication configuration
type IPSecAuthConfig struct {
	AuthMethod string   `json:"auth"`
	ID         string   `json:"id,omitempty"`
	EAPType    string   `json:"eap_type,omitempty"`
	Certs      []string `json:"certs,omitempty"`
	CACerts    []string `json:"cacerts,omitempty"`
}

// IPSecChildConfig represents a child SA configuration
type IPSecChildConfig struct {
	Name         string   `json:"name"`
	LocalTS      []string `json:"local_ts,omitempty"`
	RemoteTS     []string `json:"remote_ts,omitempty"`
	ESPProposals []string `json:"esp_proposals,omitempty"`
	StartAction  string   `json:"start_action,omitempty"`
	CloseAction  string   `json:"close_action,omitempty"`
	DPDAction    string   `json:"dpd_action,omitempty"`
	Mode         string   `json:"mode,omitempty"`
}

package main

import (
	"encoding/json"
	"time"
)

// ============================================================================
// OpenVPN Interface Types - API Response/Request Structures
// ============================================================================

// OpenVPNInterfaceResponse represents an OpenVPN interface in API responses.
type OpenVPNInterfaceResponse struct {
	ID            int    `json:"id"`
	AgentID       string `json:"agent_id"`
	InterfaceName string `json:"interface_name"`
	InterfaceType string `json:"interface_type"` // server, client, p2p
	InterfaceRole string `json:"interface_role"` // server, client, routing, overlay
	InterfaceMode string `json:"interface_mode"` // server, client, hybrid

	// Network Configuration
	ListenAddress  string `json:"listen_address"`
	ListenPort     int    `json:"listen_port"`
	Protocol       string `json:"protocol"`                  // udp, tcp, udp6, tcp6
	DeviceType     string `json:"device_type"`               // tun, tap
	Topology       string `json:"topology"`                  // net30, p2p, subnet
	PublicEndpoint string `json:"public_endpoint,omitempty"` // Resolved from agent_configurations (FQDN > IPv4 > IPv6)

	// Server Network
	ServerNetwork     string   `json:"server_network,omitempty"`
	ServerNetworkIPv6 string   `json:"server_network_ipv6,omitempty"`
	PushRoutes        []string `json:"push_routes,omitempty"`
	PushDNS           []string `json:"push_dns,omitempty"`
	PushOptions       []string `json:"push_options,omitempty"`

	// PKI Configuration
	CAID           *int   `json:"ca_id,omitempty"`
	CAName         string `json:"ca_name,omitempty"` // Resolved from CA table
	ServerCertPath string `json:"server_cert_path,omitempty"`
	DHParamsPath   string `json:"dh_params_path,omitempty"`
	TLSAuthKeyPath string `json:"tls_auth_key_path,omitempty"`
	TLSCryptPath   string `json:"tls_crypt_path,omitempty"`
	CRLVerify      bool   `json:"crl_verify"`

	// Authentication
	AuthType             string `json:"auth_type"`                         // certificate, password, both, none
	AuthUserPassVerify   string `json:"auth_user_pass_verify,omitempty"`   // External auth script path
	AuthUserPassOptional bool   `json:"auth_user_pass_optional,omitempty"` // Allow cert-only auth when using both
	UsernameAsCommonName bool   `json:"username_as_common_name,omitempty"`

	// Security Options
	Cipher        string `json:"cipher"`      // AES-256-GCM, etc.
	AuthDigest    string `json:"auth_digest"` // SHA256, SHA512, etc.
	TLSVersionMin string `json:"tls_version_min"`
	TLSCipher     string `json:"tls_cipher,omitempty"`
	TLSMode       string `json:"tls_mode"` // none | tls-auth | tls-crypt | tls-crypt-v2

	// Connection Options
	KeepaliveInterval int  `json:"keepalive_interval"`
	KeepaliveTimeout  int  `json:"keepalive_timeout"`
	MaxClients        int  `json:"max_clients"`
	DuplicateCN       bool `json:"duplicate_cn"`
	ClientToClient    bool `json:"client_to_client"`

	// Compression
	Compress string `json:"compress,omitempty"`

	// MTU Configuration
	TunMTU int `json:"tun_mtu"`

	// Description
	Description string `json:"description,omitempty"`

	// Logging Configuration
	LogFile        string `json:"log_file,omitempty"`
	LogVerbosity   int    `json:"log_verbosity"`
	StatusFile     string `json:"status_file,omitempty"`
	StatusInterval int    `json:"status_interval"`

	// Management Interface
	ManagementAddress string `json:"management_address,omitempty"`
	ManagementPort    *int   `json:"management_port,omitempty"`

	// Scripts
	ClientConnectScript    string `json:"client_connect_script,omitempty"`
	ClientDisconnectScript string `json:"client_disconnect_script,omitempty"`
	UpScript               string `json:"up_script,omitempty"`
	DownScript             string `json:"down_script,omitempty"`

	// Runtime Status
	ConfigFilePath string `json:"config_file_path,omitempty"`
	Status         string `json:"status"` // active, inactive, error, starting, stopping
	ProcessID      *int   `json:"process_id,omitempty"`

	// Service Management
	Autostart      bool `json:"autostart"`
	SystemdEnabled bool `json:"systemd_enabled"`

	// Overlay Configuration (for overlay_clients role)
	OverlayProviderInterfaceID *int   `json:"overlay_provider_interface_id,omitempty"`
	OverlayProviderVPNType     string `json:"overlay_provider_vpn_type,omitempty"`
	OverlayRoutingPolicy       string `json:"overlay_routing_policy,omitempty"`

	// Computed Fields
	ClientCount          int `json:"client_count"`
	ConnectedClientCount int `json:"connected_client_count"`

	// Timestamps
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Nested Data (optional, included based on request)
	Clients []OpenVPNClientResponse `json:"clients,omitempty"`
	CA      *OpenVPNCAResponse      `json:"ca,omitempty"`
}

// OpenVPNInterfaceCreateRequest represents a request to create an OpenVPN interface.
type OpenVPNInterfaceCreateRequest struct {
	AgentID       string `json:"agent_id" validate:"required"`
	InterfaceName string `json:"interface_name" validate:"required,min=1,max=100"`
	InterfaceType string `json:"interface_type" validate:"required,oneof=server client p2p"`
	InterfaceRole string `json:"interface_role,omitempty"`
	InterfaceMode string `json:"interface_mode,omitempty"`

	// Network Configuration
	ListenAddress string `json:"listen_address,omitempty"`
	ListenPort    int    `json:"listen_port" validate:"required,min=1,max=65535"`
	Protocol      string `json:"protocol" validate:"required,oneof=udp tcp udp6 tcp6"`
	DeviceType    string `json:"device_type,omitempty"`
	Topology      string `json:"topology,omitempty"`

	// Server Network
	ServerNetwork     string   `json:"server_network" validate:"required_if=InterfaceType server"`
	ServerNetworkIPv6 string   `json:"server_network_ipv6,omitempty"`
	PushRoutes        []string `json:"push_routes,omitempty"`
	PushDNS           []string `json:"push_dns,omitempty"`
	PushOptions       []string `json:"push_options,omitempty"`

	// PKI Configuration
	CAID int `json:"ca_id,omitempty"` // Reference to existing CA

	// Authentication
	AuthType string `json:"auth_type,omitempty"`

	// Security Options
	Cipher        string `json:"cipher,omitempty"`
	AuthDigest    string `json:"auth_digest,omitempty"`
	TLSVersionMin string `json:"tls_version_min,omitempty"`

	// TLS Protection mode: none | tls-auth | tls-crypt | tls-crypt-v2
	TLSMode string `json:"tls_mode,omitempty"`

	// Connection Options
	KeepaliveInterval int  `json:"keepalive_interval,omitempty"`
	KeepaliveTimeout  int  `json:"keepalive_timeout,omitempty"`
	MaxClients        int  `json:"max_clients,omitempty"`
	DuplicateCN       bool `json:"duplicate_cn,omitempty"`
	ClientToClient    bool `json:"client_to_client,omitempty"`

	// Compression
	Compress string `json:"compress,omitempty"`

	// MTU Configuration
	TunMTU int `json:"tun_mtu,omitempty"` // Tunnel MTU (default: 1500)

	// Description
	Description string `json:"description,omitempty"`

	// Logging
	LogVerbosity   int `json:"log_verbosity,omitempty"`
	StatusInterval int `json:"status_interval,omitempty"`

	// Management Interface
	ManagementPort *int `json:"management_port,omitempty"`

	// Service Management
	Autostart bool `json:"autostart,omitempty"`

	// Overlay Client Configuration (for interface_role = 'overlay_clients')
	OverlayProviderInterfaceID *int   `json:"overlay_provider_interface_id,omitempty"`
	OverlayProviderVPNType     string `json:"overlay_provider_vpn_type,omitempty"` // 'wireguard' or 'openvpn'
	OverlayRoutingPolicy       string `json:"overlay_routing_policy,omitempty"`    // 'manual', 'geo_nearest', 'lowest_latency', 'round_robin'
}

// OpenVPNInterfaceUpdateRequest represents a request to update an OpenVPN interface.
type OpenVPNInterfaceUpdateRequest struct {
	InterfaceName *string `json:"interface_name,omitempty"`

	// Network Configuration (requires restart)
	ListenPort    *int    `json:"listen_port,omitempty"`
	Protocol      *string `json:"protocol,omitempty"`
	ServerNetwork *string `json:"server_network,omitempty"`

	// Options (hot-reloadable with SIGHUP)
	PushRoutes  []string `json:"push_routes,omitempty"`
	PushDNS     []string `json:"push_dns,omitempty"`
	PushOptions []string `json:"push_options,omitempty"`

	// Security Options
	Cipher     *string `json:"cipher,omitempty"`
	AuthDigest *string `json:"auth_digest,omitempty"`

	// Connection Options
	KeepaliveInterval *int  `json:"keepalive_interval,omitempty"`
	KeepaliveTimeout  *int  `json:"keepalive_timeout,omitempty"`
	MaxClients        *int  `json:"max_clients,omitempty"`
	DuplicateCN       *bool `json:"duplicate_cn,omitempty"`
	ClientToClient    *bool `json:"client_to_client,omitempty"`

	// Logging
	LogVerbosity   *int `json:"log_verbosity,omitempty"`
	StatusInterval *int `json:"status_interval,omitempty"`

	// MTU Configuration
	TunMTU *int `json:"tun_mtu,omitempty"`

	// Description
	Description *string `json:"description,omitempty"`

	// Service Management
	Autostart *bool `json:"autostart,omitempty"`
}

// ============================================================================
// OpenVPN Client Types
// ============================================================================

// OpenVPNClientResponse represents an OpenVPN client in API responses.
type OpenVPNClientResponse struct {
	ID          int    `json:"id"`
	InterfaceID int    `json:"interface_id"`
	ClientName  string `json:"client_name"`
	ClientType  string `json:"client_type"` // client, server, p2p, site
	UserID      string `json:"user_id,omitempty"`

	// Certificate Information
	CertificateCN            string     `json:"certificate_cn,omitempty"`
	CertificateSerial        string     `json:"certificate_serial,omitempty"`
	CertificateFingerprint   string     `json:"certificate_fingerprint,omitempty"`
	CertificateIssuedAt      *time.Time `json:"certificate_issued_at,omitempty"`
	CertificateExpiresAt     *time.Time `json:"certificate_expires_at,omitempty"`
	CertificateRevoked       bool       `json:"certificate_revoked"`
	CertificateRevokedAt     *time.Time `json:"certificate_revoked_at,omitempty"`
	CertificateRevokedReason string     `json:"certificate_revoked_reason,omitempty"`

	// Network Assignment
	AssignedIP     string   `json:"assigned_ip,omitempty"`
	AssignedIPIPv6 string   `json:"assigned_ip_ipv6,omitempty"`
	PushRoutes     []string `json:"push_routes,omitempty"`
	IRoutes        []string `json:"iroutes,omitempty"`

	// Connection Options
	PersistentTunnel bool `json:"persistent_tunnel"` // Prevents timeout when device sleeps (mobile)

	// Connection State (runtime)
	ConnectedSince   *time.Time `json:"connected_since,omitempty"`
	RealAddress      string     `json:"real_address,omitempty"`
	VirtualAddress   string     `json:"virtual_address,omitempty"`
	VirtualAddressV6 string     `json:"virtual_address_v6,omitempty"`
	BytesReceived    int64      `json:"bytes_received"`
	BytesSent        int64      `json:"bytes_sent"`
	IsConnected      bool       `json:"is_connected"`
	LastRef          *time.Time `json:"last_ref,omitempty"`

	// ExpiresAt ends a time-limited access; absent means permanent.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`

	// Computed Fields
	CanDownloadConfig bool `json:"can_download_config"`

	// Warning says what did not fully take effect although the request worked.
	Warning string `json:"warning,omitempty"`

	// MTU fragmentation warning (set at API response time, not stored)
	MtuWarning interface{} `json:"mtu_warning"`

	// Timestamps
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// OpenVPNClientCreateRequest represents a request to create an OpenVPN client.
type OpenVPNClientCreateRequest struct {
	ClientName string `json:"client_name" validate:"required,min=1,max=255"`
	ClientType string `json:"client_type,omitempty"`
	UserID     string `json:"user_id,omitempty"` // Assign to existing Privycs user

	// Network Assignment (optional - auto-assigned if not provided)
	// Frontend sends as static_ip/static_ip_ipv6, backend stores as assigned_ip/assigned_ip_ipv6
	StaticIP       string   `json:"static_ip,omitempty"`        // Static IPv4 for this client
	StaticIPIPv6   string   `json:"static_ip_ipv6,omitempty"`   // Static IPv6 for this client
	AssignedIP     string   `json:"assigned_ip,omitempty"`      // Alias for static_ip (backwards compat)
	AssignedIPIPv6 string   `json:"assigned_ip_ipv6,omitempty"` // Alias for static_ip_ipv6 (backwards compat)
	PushRoutes     []string `json:"push_routes,omitempty"`
	IRoutes        []string `json:"iroutes,omitempty"` // Client-side routes

	// Connection Options
	PersistentTunnel *bool `json:"persistent_tunnel,omitempty"` // Prevents timeout when device sleeps (mobile)

	// Certificate Options
	CertificateDaysValid int `json:"certificate_days_valid,omitempty"` // Default: use CA setting

	// ExpiresAt ends a time-limited access; absent means permanent.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// OpenVPNClientUpdateRequest represents a request to update an OpenVPN client.
// An absent field keeps the stored value; an empty one clears it.
type OpenVPNClientUpdateRequest struct {
	ClientName       *string    `json:"client_name,omitempty"`
	ClientType       *string    `json:"client_type,omitempty"`
	UserID           *string    `json:"user_id,omitempty"`
	StaticIP         *string    `json:"static_ip,omitempty"`        // Static IPv4 for this client
	StaticIPIPv6     *string    `json:"static_ip_ipv6,omitempty"`   // Static IPv6 for this client
	AssignedIP       *string    `json:"assigned_ip,omitempty"`      // Alias for static_ip (backwards compat)
	AssignedIPIPv6   *string    `json:"assigned_ip_ipv6,omitempty"` // Alias for static_ip_ipv6 (backwards compat)
	PushRoutes       *[]string  `json:"push_routes,omitempty"`
	IRoutes          *[]string  `json:"iroutes,omitempty"`
	PersistentTunnel *bool      `json:"persistent_tunnel,omitempty"`
	ExpiresAt        *time.Time `json:"expires_at,omitempty"`
	ClearExpiry      bool       `json:"clear_expiry,omitempty"` // back to permanent
}

// ============================================================================
// OpenVPN Certificate Authority Types
// ============================================================================

// OpenVPNCAResponse represents a Certificate Authority in API responses.
type OpenVPNCAResponse struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	AgentID string `json:"agent_id"`

	// CA Certificate Info (public info only - no private key)
	CACert    string `json:"ca_cert,omitempty"`
	CASerial  int    `json:"ca_serial"`
	KeySize   int    `json:"key_size"`
	Digest    string `json:"digest"`
	DaysValid int    `json:"days_valid"`

	// Subject Fields
	Country            string `json:"country,omitempty"`
	State              string `json:"state,omitempty"`
	Locality           string `json:"locality,omitempty"`
	Organization       string `json:"organization,omitempty"`
	OrganizationalUnit string `json:"organizational_unit,omitempty"`
	CommonName         string `json:"common_name"`
	Email              string `json:"email,omitempty"`

	// CRL Information
	CRLUpdatedAt  *time.Time `json:"crl_updated_at,omitempty"`
	CRLNextUpdate *time.Time `json:"crl_next_update,omitempty"`

	// Computed Fields
	InterfaceCount      int `json:"interface_count"`
	ClientCount         int `json:"client_count"`
	CertificatesIssued  int `json:"certificates_issued"`
	CertificatesRevoked int `json:"certificates_revoked"`

	// Timestamps
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"` // from the CA certificate
}

// OpenVPNCACreateRequest represents a request to create a new CA.
type OpenVPNCACreateRequest struct {
	Name    string `json:"name" validate:"required,min=1,max=255"`
	AgentID string `json:"agent_id" validate:"required"`

	// Key Configuration
	KeySize   int    `json:"key_size,omitempty"`   // Default: 4096
	Digest    string `json:"digest,omitempty"`     // Default: sha256
	DaysValid int    `json:"days_valid,omitempty"` // Default: 3650 (10 years)

	// Subject Fields
	Country            string `json:"country,omitempty"`
	State              string `json:"state,omitempty"`
	Locality           string `json:"locality,omitempty"`
	Organization       string `json:"organization,omitempty"`
	OrganizationalUnit string `json:"organizational_unit,omitempty"`
	CommonName         string `json:"common_name" validate:"required"`
	Email              string `json:"email,omitempty"`
}

// ============================================================================
// OpenVPN Control Event Types (Audit Log)
// ============================================================================

// OpenVPNControlEvent represents an audit log entry for OpenVPN operations.
type OpenVPNControlEvent struct {
	ID              int             `json:"id"`
	EventID         string          `json:"event_id"`
	InterfaceID     *int            `json:"interface_id,omitempty"`
	InterfaceName   string          `json:"interface_name"`
	AgentID         string          `json:"agent_id"`
	EventType       string          `json:"event_type"`
	UserEmail       string          `json:"user_email,omitempty"`
	Success         bool            `json:"success"`
	ErrorMessage    string          `json:"error_message,omitempty"`
	CommandSent     json.RawMessage `json:"command_sent,omitempty"`
	CommandResponse json.RawMessage `json:"command_response,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
}

// ============================================================================
// OpenVPN Client Event Types (Connection Events)
// ============================================================================

// OpenVPNClientEvent represents a client connection/disconnection event.
type OpenVPNClientEvent struct {
	ID               int        `json:"id"`
	EventID          string     `json:"event_id"`
	ClientID         *int       `json:"client_id,omitempty"`
	InterfaceID      *int       `json:"interface_id,omitempty"`
	InterfaceName    string     `json:"interface_name"`
	AgentID          string     `json:"agent_id"`
	CommonName       string     `json:"common_name"`
	EventType        string     `json:"event_type"` // connected, disconnected, reconnected, auth_failed, cert_error
	RealAddress      string     `json:"real_address,omitempty"`
	VirtualAddress   string     `json:"virtual_address,omitempty"`
	BytesReceived    int64      `json:"bytes_received"`
	BytesSent        int64      `json:"bytes_sent"`
	ConnectedSince   *time.Time `json:"connected_since,omitempty"`
	DurationSeconds  *int       `json:"duration_seconds,omitempty"`
	DisconnectReason string     `json:"disconnect_reason,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

// ============================================================================
// OpenVPN WebSocket Command Types (Gateway -> Agent)
// ============================================================================

// OpenVPNCreateInterfaceCommand is sent to agent to create an interface.
type OpenVPNCreateInterfaceCommand struct {
	InterfaceName string                 `json:"interface_name"`
	Config        OpenVPNInterfaceConfig `json:"config"`
}

// OpenVPNInterfaceConfig represents the full configuration for an OpenVPN interface.
type OpenVPNInterfaceConfig struct {
	Mode              string `json:"mode"`     // server, client, p2p
	Protocol          string `json:"protocol"` // udp, tcp
	ListenPort        int    `json:"listen_port"`
	DeviceType        string `json:"device_type"` // tun, tap
	Topology          string `json:"topology"`    // subnet, net30, p2p
	ServerNetwork     string `json:"server_network"`
	ServerNetworkIPv6 string `json:"server_network_ipv6,omitempty"`

	// PKI (sent from Gateway to Agent for config generation)
	CACert           string `json:"ca_cert"`
	ServerCert       string `json:"server_cert"`
	ServerKey        string `json:"server_key"` // Decrypted before sending to agent
	DHParams         string `json:"dh_params,omitempty"`
	TLSAuthKey       string `json:"tls_auth_key,omitempty"`
	TLSAuthDirection int    `json:"tls_auth_direction,omitempty"`
	TLSCryptKey      string `json:"tls_crypt_key,omitempty"`
	CRL              string `json:"crl,omitempty"`

	// Security
	Cipher        string `json:"cipher"`
	AuthDigest    string `json:"auth_digest"`
	TLSVersionMin string `json:"tls_version_min"`
	TLSCipher     string `json:"tls_cipher,omitempty"`

	// Connection
	KeepaliveInterval int  `json:"keepalive_interval"`
	KeepaliveTimeout  int  `json:"keepalive_timeout"`
	MaxClients        int  `json:"max_clients"`
	DuplicateCN       bool `json:"duplicate_cn"`
	ClientToClient    bool `json:"client_to_client"`

	// Push Options
	PushRoutes  []string `json:"push_routes,omitempty"`
	PushDNS     []string `json:"push_dns,omitempty"`
	PushOptions []string `json:"push_options,omitempty"`

	// Logging
	LogVerbosity   int `json:"log_verbosity"`
	StatusInterval int `json:"status_interval"`

	// Management Interface
	ManagementPort     int    `json:"management_port,omitempty"`
	ManagementPassword string `json:"management_password,omitempty"`

	// Scripts
	ClientConnectScript    string `json:"client_connect_script,omitempty"`
	ClientDisconnectScript string `json:"client_disconnect_script,omitempty"`

	// Compression
	Compress string `json:"compress,omitempty"`
}

// OpenVPNGenerateClientCertCommand is sent to agent to generate a client certificate.
type OpenVPNGenerateClientCertCommand struct {
	ClientName string `json:"client_name"`
	DaysValid  int    `json:"days_valid"`
	CACert     string `json:"ca_cert"`
	CAKey      string `json:"ca_key"` // Decrypted before sending
	CASerial   int    `json:"ca_serial"`
}

// OpenVPNGenerateClientCertResponse is returned from agent after cert generation.
type OpenVPNGenerateClientCertResponse struct {
	Success     bool   `json:"success"`
	CertPEM     string `json:"cert_pem,omitempty"`
	KeyPEM      string `json:"key_pem,omitempty"` // Gateway encrypts before storing
	Serial      string `json:"serial,omitempty"`
	Fingerprint string `json:"fingerprint,omitempty"`
	ExpiresAt   string `json:"expires_at,omitempty"`
	Error       string `json:"error,omitempty"`
}

// OpenVPNUpdateClientCCDCommand is sent to agent to update CCD file.
type OpenVPNUpdateClientCCDCommand struct {
	InterfaceName string   `json:"interface_name"`
	ClientName    string   `json:"client_name"`
	AssignedIP    string   `json:"assigned_ip,omitempty"`
	PushRoutes    []string `json:"push_routes,omitempty"`
	IRoutes       []string `json:"iroutes,omitempty"`
	PushReset     bool     `json:"push_reset,omitempty"`
}

// OpenVPNRevokeClientCommand is sent to agent to revoke a client certificate.
type OpenVPNRevokeClientCommand struct {
	ClientName string `json:"client_name"`
	CACert     string `json:"ca_cert"`
	CAKey      string `json:"ca_key"`        // Decrypted before sending
	CRL        string `json:"crl,omitempty"` // Current CRL
}

// OpenVPNRevokeClientResponse is returned from agent after revocation.
type OpenVPNRevokeClientResponse struct {
	Success bool   `json:"success"`
	NewCRL  string `json:"new_crl,omitempty"`
	Error   string `json:"error,omitempty"`
}

// OpenVPNStatusResponse represents the status returned from management interface.
type OpenVPNStatusResponse struct {
	Clients []OpenVPNClientStatus `json:"clients"`
	Stats   OpenVPNStats          `json:"stats"`
}

// OpenVPNClientStatus represents a single client's status.
type OpenVPNClientStatus struct {
	CommonName     string    `json:"common_name"`
	RealAddress    string    `json:"real_address"`
	VirtualAddress string    `json:"virtual_address"`
	BytesReceived  int64     `json:"bytes_received"`
	BytesSent      int64     `json:"bytes_sent"`
	ConnectedSince time.Time `json:"connected_since"`
	LastRef        time.Time `json:"last_ref"`
	ClientID       int       `json:"client_id,omitempty"`
	PeerID         int       `json:"peer_id,omitempty"`
}

// OpenVPNStats represents aggregate server statistics.
type OpenVPNStats struct {
	ConnectedClients   int   `json:"connected_clients"`
	TotalBytesReceived int64 `json:"total_bytes_received"`
	TotalBytesSent     int64 `json:"total_bytes_sent"`
	UptimeSeconds      int   `json:"uptime_seconds,omitempty"`
}

// ============================================================================
// OpenVPN Client Config Generation Types
// ============================================================================

// OpenVPNClientConfigResponse represents a generated .ovpn configuration file.
type OpenVPNClientConfigResponse struct {
	Config   string `json:"config"`   // Full .ovpn file content
	Filename string `json:"filename"` // Suggested filename
}

// ============================================================================
// OpenVPN Traffic Metrics Types (for analytics)
// ============================================================================

// OpenVPNTrafficMetric represents a single traffic metric entry.
type OpenVPNTrafficMetric struct {
	Time           time.Time `json:"time"`
	AgentID        string    `json:"agent_id"`
	InterfaceName  string    `json:"interface_name"`
	CommonName     string    `json:"common_name"`
	RxBytes        int64     `json:"rx_bytes"`
	TxBytes        int64     `json:"tx_bytes"`
	RealAddress    string    `json:"real_address,omitempty"`
	VirtualAddress string    `json:"virtual_address,omitempty"`
	IsConnected    bool      `json:"is_connected"`
}

// OpenVPNTrafficSummary represents aggregated traffic statistics.
type OpenVPNTrafficSummary struct {
	AgentID       string `json:"agent_id"`
	InterfaceName string `json:"interface_name,omitempty"`
	CommonName    string `json:"common_name,omitempty"`
	TotalRxBytes  int64  `json:"total_rx_bytes"`
	TotalTxBytes  int64  `json:"total_tx_bytes"`
	TotalBytes    int64  `json:"total_bytes"`
	DataPoints    int    `json:"data_points"`
}

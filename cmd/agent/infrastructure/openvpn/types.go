package openvpn

import (
	"sync"
	"time"
)

// ============================================================================
// OpenVPN Agent Types - Runtime Structures for OpenVPN Management
// ============================================================================

// OpenVPNManager handles OpenVPN instance management on the agent
type OpenVPNManager struct {
	agentID       string
	configDir     string // /etc/openvpn or /etc/openvpn/server
	checkInterval time.Duration
	stopChan      chan struct{}
	mu            sync.RWMutex

	// Instance tracking
	instances          map[string]*Instance            // map[interface_name]*Instance
	instanceStatuses   map[string]*InstanceStatus      // map[interface_name]*InstanceStatus
	lastSeenClients    map[string]*ClientConnectionState // map[common_name]*ClientConnectionState

	// PKI management
	pkiDir        string // /etc/openvpn/pki or /etc/easy-rsa/pki

	// WebSocket interface
	wsAgent       WebSocketAgentInterface
}

// WebSocketAgentInterface defines the interface for WebSocket communication
type WebSocketAgentInterface interface {
	SendMetrics(metricsType string, data interface{}) error
	SendEvent(eventType string, data interface{}) error
}

// ============================================================================
// Instance Configuration Types
// ============================================================================

// Instance represents an OpenVPN server/client instance configuration
type Instance struct {
	ID            int       `json:"id,omitempty"`
	Name          string    `json:"name"`
	Type          string    `json:"type"` // "server", "client", "p2p"
	Protocol      string    `json:"protocol"` // "udp", "tcp", "udp6", "tcp6"
	DeviceType    string    `json:"device_type"` // "tun", "tap"

	// Network Configuration
	ListenAddress string   `json:"listen_address"`
	ListenPort    int      `json:"listen_port"`
	ServerNetwork string   `json:"server_network,omitempty"` // e.g., "10.8.0.0/24"
	ServerNetmask string   `json:"server_netmask,omitempty"` // e.g., "255.255.255.0"
	Topology      string   `json:"topology,omitempty"` // "subnet", "net30", "p2p"

	// Push options
	PushRoutes  []string `json:"push_routes,omitempty"`
	PushDNS     []string `json:"push_dns,omitempty"`
	PushOptions []string `json:"push_options,omitempty"`

	// Security Configuration
	Cipher        string `json:"cipher"`
	AuthDigest    string `json:"auth_digest"`
	TLSVersionMin string `json:"tls_version_min"`
	TLSCipher     string `json:"tls_cipher,omitempty"`

	// PKI Paths (on disk)
	CACertPath      string `json:"ca_cert_path"`
	ServerCertPath  string `json:"server_cert_path"`
	ServerKeyPath   string `json:"server_key_path"`
	DHParamsPath    string `json:"dh_params_path,omitempty"`
	TLSAuthKeyPath  string `json:"tls_auth_key_path,omitempty"`
	TLSCryptKeyPath string `json:"tls_crypt_key_path,omitempty"`
	CRLPath         string `json:"crl_path,omitempty"`

	// Connection Options
	KeepaliveInterval int  `json:"keepalive_interval"`
	KeepaliveTimeout  int  `json:"keepalive_timeout"`
	MaxClients        int  `json:"max_clients"`
	DuplicateCN       bool `json:"duplicate_cn"`
	ClientToClient    bool `json:"client_to_client"`

	// Compression
	Compress string `json:"compress,omitempty"` // "lz4", "lz4-v2", "lzo", ""

	// Logging
	LogFile        string `json:"log_file,omitempty"`
	LogVerbosity   int    `json:"log_verbosity"`
	StatusFile     string `json:"status_file,omitempty"`
	StatusInterval int    `json:"status_interval"`

	// Management Interface
	ManagementAddress  string `json:"management_address,omitempty"`
	ManagementPort     int    `json:"management_port,omitempty"`
	ManagementPassword string `json:"management_password,omitempty"` // Not stored, only in memory

	// Scripts (executed by OpenVPN)
	ClientConnectScript    string `json:"client_connect_script,omitempty"`
	ClientDisconnectScript string `json:"client_disconnect_script,omitempty"`
	UpScript               string `json:"up_script,omitempty"`
	DownScript             string `json:"down_script,omitempty"`
	LearnAddressScript     string `json:"learn_address_script,omitempty"`

	// CCD (Client Config Directory)
	CCDDir string `json:"ccd_dir,omitempty"`

	// Runtime State
	ConfigFilePath string     `json:"config_file_path"`
	ConfigMTime    int64      `json:"config_mtime"`
	Status         string     `json:"status"` // "active", "inactive", "starting", "stopping", "error"
	ProcessID      int        `json:"process_id,omitempty"`
	StartedAt      *time.Time `json:"started_at,omitempty"`

	// Systemd
	SystemdUnit    string `json:"systemd_unit,omitempty"` // e.g., "openvpn-server@instance"
	SystemdEnabled bool   `json:"systemd_enabled"`
}

// InstanceStatus represents runtime status of an OpenVPN instance
type InstanceStatus struct {
	Name              string                 `json:"name"`
	Status            string                 `json:"status"` // "active", "inactive", "error"
	ProcessID         int                    `json:"process_id,omitempty"`
	UptimeSeconds     int                    `json:"uptime_seconds"`
	ConnectedClients  int                    `json:"connected_clients"`
	TotalBytesIn      int64                  `json:"total_bytes_in"`
	TotalBytesOut     int64                  `json:"total_bytes_out"`
	LastStatusUpdate  time.Time              `json:"last_status_update"`
	Clients           map[string]*ClientStatus `json:"clients,omitempty"`
}

// ============================================================================
// Client Types
// ============================================================================

// ClientStatus represents a connected client's current status (from management interface)
type ClientStatus struct {
	CommonName      string    `json:"common_name"`
	RealAddress     string    `json:"real_address"`     // IP:port of client
	VirtualAddress  string    `json:"virtual_address"`  // Assigned VPN IP
	VirtualAddressV6 string   `json:"virtual_address_v6,omitempty"`
	BytesReceived   int64     `json:"bytes_received"`
	BytesSent       int64     `json:"bytes_sent"`
	ConnectedSince  time.Time `json:"connected_since"`
	LastRef         time.Time `json:"last_ref"`
	ClientID        int       `json:"client_id,omitempty"`
	PeerID          int       `json:"peer_id,omitempty"`
	DataChannelCipher string  `json:"data_channel_cipher,omitempty"`
	Username        string    `json:"username,omitempty"` // If using auth-user-pass
}

// ClientConnectionState tracks client connection for event detection
type ClientConnectionState struct {
	CommonName     string
	InterfaceName  string
	RealAddress    string
	VirtualAddress string
	ConnectedSince time.Time
	LastSeen       time.Time
	WasConnected   bool
	BytesReceived  int64
	BytesSent      int64
}

// ClientConfig represents client-specific configuration (CCD file content)
type ClientConfig struct {
	CommonName string   `json:"common_name"`

	// IP Assignment
	IfconfigPush   string `json:"ifconfig_push,omitempty"`   // Assign specific IP
	IfconfigPushV6 string `json:"ifconfig_push_v6,omitempty"`

	// Routing
	PushRoutes []string `json:"push_routes,omitempty"` // Routes to push to this client
	IRoutes    []string `json:"iroutes,omitempty"`     // Routes that client brings (for site-to-site)

	// Client-specific options
	PushReset   bool     `json:"push_reset,omitempty"`
	PushOptions []string `json:"push_options,omitempty"`

	// Access Control
	Disable bool `json:"disable,omitempty"` // Block this client
}

// ============================================================================
// PKI / Certificate Types
// ============================================================================

// CertificateAuthority represents a CA for OpenVPN PKI
type CertificateAuthority struct {
	Name       string    `json:"name"`
	BasePath   string    `json:"base_path"` // /etc/openvpn/pki

	// CA Certificate (public)
	CACertPath string `json:"ca_cert_path"`
	CACert     string `json:"ca_cert,omitempty"` // PEM content (public, can be shared)

	// CA Private Key (never sent over network - stays on agent)
	CAKeyPath  string `json:"ca_key_path"`

	// Serial tracking
	SerialFile string `json:"serial_file"`
	Serial     int    `json:"serial"`

	// CRL
	CRLPath       string     `json:"crl_path"`
	CRLUpdatedAt  *time.Time `json:"crl_updated_at,omitempty"`

	// DH Parameters
	DHParamsPath string `json:"dh_params_path,omitempty"`

	// TLS Auth/Crypt Key
	TLSAuthKeyPath  string `json:"tls_auth_key_path,omitempty"`
	TLSCryptKeyPath string `json:"tls_crypt_key_path,omitempty"`
}

// CertificateRequest represents a certificate signing request
type CertificateRequest struct {
	CommonName string `json:"common_name"`
	Type       string `json:"type"` // "server", "client"
	DaysValid  int    `json:"days_valid"`

	// Optional X.509 fields
	Country            string `json:"country,omitempty"`
	State              string `json:"state,omitempty"`
	Locality           string `json:"locality,omitempty"`
	Organization       string `json:"organization,omitempty"`
	OrganizationalUnit string `json:"organizational_unit,omitempty"`
	Email              string `json:"email,omitempty"`
}

// Certificate represents a generated certificate
type Certificate struct {
	CommonName  string    `json:"common_name"`
	Type        string    `json:"type"` // "ca", "server", "client"
	Serial      string    `json:"serial"`
	Fingerprint string    `json:"fingerprint"` // SHA256 fingerprint
	IssuedAt    time.Time `json:"issued_at"`
	ExpiresAt   time.Time `json:"expires_at"`
	Revoked     bool      `json:"revoked"`
	RevokedAt   *time.Time `json:"revoked_at,omitempty"`

	// Paths on disk
	CertPath string `json:"cert_path"`
	KeyPath  string `json:"key_path"`

	// PEM content (for transfer to gateway - encrypted)
	CertPEM string `json:"cert_pem,omitempty"`
	KeyPEM  string `json:"key_pem,omitempty"` // Only sent encrypted
}

// ============================================================================
// Management Interface Types
// ============================================================================

// ManagementClient handles communication with OpenVPN management interface
type ManagementClient struct {
	Address  string
	Port     int
	Password string
	conn     interface{} // net.Conn when connected
	mu       sync.Mutex
}

// ManagementCommand represents a command to send to management interface
type ManagementCommand struct {
	Command string   `json:"command"`
	Args    []string `json:"args,omitempty"`
}

// ManagementResponse represents a response from management interface
type ManagementResponse struct {
	Success bool     `json:"success"`
	Lines   []string `json:"lines,omitempty"`
	Error   string   `json:"error,omitempty"`
}

// ============================================================================
// Metrics Types (for streaming to Gateway)
// ============================================================================

// TrafficMetrics represents traffic data for a single client (sent to gateway)
type TrafficMetrics struct {
	Timestamp       time.Time `json:"timestamp"`
	AgentID         string    `json:"agent_id"`
	InterfaceName   string    `json:"interface_name"`
	CommonName      string    `json:"common_name"`
	BytesReceived   int64     `json:"bytes_received"`   // Cumulative
	BytesSent       int64     `json:"bytes_sent"`       // Cumulative
	RealAddress     string    `json:"real_address,omitempty"`
	VirtualAddress  string    `json:"virtual_address,omitempty"`
	IsConnected     bool      `json:"is_connected"`
	ConnectedSince  *time.Time `json:"connected_since,omitempty"`
}

// InterfaceMetrics represents interface-level metrics (sent to gateway)
type InterfaceMetrics struct {
	Timestamp        time.Time `json:"timestamp"`
	AgentID          string    `json:"agent_id"`
	InterfaceName    string    `json:"interface_name"`
	Status           string    `json:"status"`
	ConnectedClients int       `json:"connected_clients"`
	TotalClients     int       `json:"total_clients"`
	TotalBytesIn     int64     `json:"total_bytes_in"`
	TotalBytesOut    int64     `json:"total_bytes_out"`
	UptimeSeconds    int       `json:"uptime_seconds"`
}

// ============================================================================
// Event Types (for streaming to Gateway)
// ============================================================================

// ClientEvent represents a client connection/disconnection event
type ClientEvent struct {
	EventID          string     `json:"event_id"`
	Timestamp        time.Time  `json:"timestamp"`
	AgentID          string     `json:"agent_id"`
	InterfaceName    string     `json:"interface_name"`
	CommonName       string     `json:"common_name"`
	EventType        string     `json:"event_type"` // "connected", "disconnected", "reconnected", "auth_failed"
	RealAddress      string     `json:"real_address,omitempty"`
	VirtualAddress   string     `json:"virtual_address,omitempty"`
	BytesReceived    int64      `json:"bytes_received"`
	BytesSent        int64      `json:"bytes_sent"`
	ConnectedSince   *time.Time `json:"connected_since,omitempty"`
	DurationSeconds  int        `json:"duration_seconds,omitempty"`
	DisconnectReason string     `json:"disconnect_reason,omitempty"`
}

// ============================================================================
// Command Types (received from Gateway via WebSocket)
// ============================================================================

// CreateInstanceCommand is received from gateway to create an OpenVPN instance
type CreateInstanceCommand struct {
	Name   string   `json:"name"`
	Config Instance `json:"config"`

	// PKI data (sent encrypted from gateway)
	CACert     string `json:"ca_cert"`
	ServerCert string `json:"server_cert"`
	ServerKey  string `json:"server_key"` // Decrypted by gateway before sending
	DHParams   string `json:"dh_params,omitempty"`
	TLSAuthKey string `json:"tls_auth_key,omitempty"`
	TLSCryptKey string `json:"tls_crypt_key,omitempty"`
	CRL        string `json:"crl,omitempty"`
}

// UpdateInstanceCommand is received from gateway to update an OpenVPN instance
type UpdateInstanceCommand struct {
	Name   string                 `json:"name"`
	Config map[string]interface{} `json:"config"` // Partial update
}

// GenerateClientCertCommand is received from gateway to generate a client certificate
type GenerateClientCertCommand struct {
	CAName     string `json:"ca_name"`
	ClientName string `json:"client_name"`
	DaysValid  int    `json:"days_valid"`

	// CA key for signing (decrypted by gateway before sending)
	CAKey string `json:"ca_key"`
}

// GenerateClientCertResponse is sent back to gateway after cert generation
type GenerateClientCertResponse struct {
	Success     bool      `json:"success"`
	CertPEM     string    `json:"cert_pem,omitempty"`
	KeyPEM      string    `json:"key_pem,omitempty"` // Gateway will encrypt before storing
	Serial      string    `json:"serial,omitempty"`
	Fingerprint string    `json:"fingerprint,omitempty"`
	ExpiresAt   time.Time `json:"expires_at,omitempty"`
	Error       string    `json:"error,omitempty"`
}

// RevokeClientCommand is received from gateway to revoke a client certificate
type RevokeClientCommand struct {
	CAName     string `json:"ca_name"`
	ClientName string `json:"client_name"`
	CAKey      string `json:"ca_key"` // For CRL signing
	CurrentCRL string `json:"current_crl,omitempty"`
}

// RevokeClientResponse is sent back to gateway after revocation
type RevokeClientResponse struct {
	Success bool   `json:"success"`
	NewCRL  string `json:"new_crl,omitempty"`
	Error   string `json:"error,omitempty"`
}

// UpdateClientCCDCommand is received from gateway to update client config
type UpdateClientCCDCommand struct {
	InterfaceName string       `json:"interface_name"`
	Config        ClientConfig `json:"config"`
}

// KillClientCommand is received from gateway to disconnect a client
type KillClientCommand struct {
	InterfaceName string `json:"interface_name"`
	CommonName    string `json:"common_name"`
}

// ============================================================================
// Command Result Types (response to Gateway)
// ============================================================================

// CommandResult is the standard response format for commands
type CommandResult struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

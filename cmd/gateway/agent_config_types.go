package main

import (
	"encoding/json"
	"time"
)

// AgentConfiguration represents the central agent configuration
type AgentConfiguration struct {
	ID                 int       `json:"id"`
	AgentID            string    `json:"agent_id"`
	AgentHostname      string    `json:"agent_hostname"`
	AgentPublicIP      string    `json:"agent_public_ip"` // Legacy field
	PublicIPv4         string    `json:"public_ipv4"`
	PublicIPv6         string    `json:"public_ipv6"`
	PublicFQDN         string    `json:"public_fqdn"`
	EndpointPreference string    `json:"endpoint_preference"`
	DNSIPv4Primary     string    `json:"dns_ipv4_primary"`
	DNSIPv4Secondary   string    `json:"dns_ipv4_secondary"`
	DNSIPv6Primary     string    `json:"dns_ipv6_primary"`
	DNSIPv6Secondary   string    `json:"dns_ipv6_secondary"`
	GlobalVersion      int       `json:"global_version"`
	DriftPolicy        string    `json:"drift_policy"`
	LastSeen           time.Time `json:"last_seen"`
	Status             string    `json:"status"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// AgentConfigModule represents a modular configuration unit
type AgentConfigModule struct {
	ID                 int             `json:"id"`
	AgentID            string          `json:"agent_id"`
	ModuleName         string          `json:"module_name"`
	ModuleVersion      int             `json:"module_version"`
	DesiredState       json.RawMessage `json:"desired_state"`
	AppliedState       json.RawMessage `json:"applied_state,omitempty"`
	PendingState       json.RawMessage `json:"pending_state,omitempty"`
	Status             string          `json:"status"`
	ApplyStatusMessage string          `json:"apply_status_message,omitempty"`
	LastAppliedAt      *time.Time      `json:"last_applied_at,omitempty"`
	LastDriftCheck     *time.Time      `json:"last_drift_check,omitempty"`
	DriftPolicy        string          `json:"drift_policy"`
	AutoApply          bool            `json:"auto_apply"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
}

// AgentConfigHistory represents a historical configuration record
type AgentConfigHistory struct {
	ID             int             `json:"id"`
	AgentID        string          `json:"agent_id"`
	ModuleName     string          `json:"module_name"`
	ModuleVersion  int             `json:"module_version"`
	DesiredState   json.RawMessage `json:"desired_state"`
	AppliedState   json.RawMessage `json:"applied_state,omitempty"`
	ChangeType     string          `json:"change_type"`
	ChangedBy      string          `json:"changed_by"`
	ChangeReason   string          `json:"change_reason,omitempty"`
	ChangeMetadata json.RawMessage `json:"change_metadata,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
}

// AgentConfigDrift represents a detected configuration drift
type AgentConfigDrift struct {
	ID              int             `json:"id"`
	AgentID         string          `json:"agent_id"`
	ModuleName      string          `json:"module_name"`
	DriftType       string          `json:"drift_type"`
	ResourceType    string          `json:"resource_type"`
	ResourcePath    string          `json:"resource_path"`
	ExpectedValue   json.RawMessage `json:"expected_value"`
	ActualValue     json.RawMessage `json:"actual_value"`
	DetectedAt      time.Time       `json:"detected_at"`
	ResolvedAt      *time.Time      `json:"resolved_at,omitempty"`
	Resolution      *string         `json:"resolution,omitempty"`
	Status          *string         `json:"status,omitempty"`
	ResolvedBy      *string         `json:"resolved_by,omitempty"`
	ResolutionNotes *string         `json:"resolution_notes,omitempty"`
}

// AgentApplyAction represents an agent apply action log entry
type AgentApplyAction struct {
	ID              int             `json:"id"`
	AgentID         string          `json:"agent_id"`
	ModuleName      string          `json:"module_name"`
	ModuleVersion   int             `json:"module_version,omitempty"`
	ActionType      string          `json:"action_type"`
	ActionStatus    string          `json:"action_status"`
	ChangesApplied  json.RawMessage `json:"changes_applied,omitempty"`
	ExecutionTimeMS int             `json:"execution_time_ms,omitempty"`
	ErrorMessage    string          `json:"error_message,omitempty"`
	TriggeredBy     string          `json:"triggered_by"`
	StartedAt       time.Time       `json:"started_at"`
	CompletedAt     *time.Time      `json:"completed_at,omitempty"`
}

// Module configuration structures

// AgentSystemConfig represents system-level configuration
type AgentSystemConfig struct {
	Sysctl        map[string]interface{} `json:"sysctl"`
	Packages      AgentPackageConfig     `json:"packages"`
	KernelModules []string               `json:"kernel_modules"`
}

// AgentSecurityMetricsConfig represents security metrics collection configuration
type AgentSecurityMetricsConfig struct {
	Enabled     bool `json:"enabled"`      // Enable/disable metrics collection (default: true)
	IntervalSec int  `json:"interval_sec"` // Collection interval in seconds (default: 10, range: 5-300)
}

// AgentPackageConfig represents package management configuration
type AgentPackageConfig struct {
	Required       []string `json:"required"`
	AutoInstall    bool     `json:"auto_install"`
	AllowDowngrade bool     `json:"allow_downgrade"`
}

// VPNInterfacesConfig represents VPN interface configuration
type VPNInterfacesConfig struct {
	WireGuard *AgentWireGuardConfig `json:"wireguard,omitempty"`
	OpenVPN   *AgentOpenVPNConfig   `json:"openvpn,omitempty"`
}

// AgentWireGuardConfig represents WireGuard configuration
type AgentWireGuardConfig struct {
	Interfaces []AgentWireGuardInterface `json:"interfaces"`
}

// AgentWireGuardInterface represents a single WireGuard interface
type AgentWireGuardInterface struct {
	Name     string                      `json:"name"`
	Enabled  bool                        `json:"enabled"`
	Protocol string                      `json:"protocol"`
	Type     string                      `json:"type"`
	Config   AgentWireGuardInterfaceConf `json:"config"`
	Systemd  AgentSystemdConfig          `json:"systemd"`
}

// AgentWireGuardInterfaceConf represents WireGuard interface configuration
type AgentWireGuardInterfaceConf struct {
	Interface AgentWireGuardInterfaceSection `json:"interface"`
	Peers     []AgentWireGuardPeerSection    `json:"peers"`
}

// AgentWireGuardInterfaceSection represents [Interface] section
type AgentWireGuardInterfaceSection struct {
	Address    []string `json:"address"`
	ListenPort int      `json:"listen_port"`
	PrivateKey string   `json:"private_key"`
	MTU        int      `json:"mtu,omitempty"`
	Table      string   `json:"table,omitempty"`
	PostUp     string   `json:"post_up,omitempty"`
	PostDown   string   `json:"post_down,omitempty"`
}

// AgentWireGuardPeerSection represents [Peer] section
type AgentWireGuardPeerSection struct {
	PublicKey           string   `json:"public_key"`
	AllowedIPs          []string `json:"allowed_ips"`
	Endpoint            string   `json:"endpoint,omitempty"`
	PersistentKeepalive int      `json:"persistent_keepalive,omitempty"`
	PresharedKey        string   `json:"preshared_key,omitempty"`
	Comment             string   `json:"comment,omitempty"`
}

// AgentOpenVPNConfig represents OpenVPN configuration
type AgentOpenVPNConfig struct {
	Instances []AgentOpenVPNInstance `json:"instances"`
}

// AgentOpenVPNInstance represents a single OpenVPN instance
type AgentOpenVPNInstance struct {
	Name     string                   `json:"name"`
	Enabled  bool                     `json:"enabled"`
	Protocol string                   `json:"protocol"`
	Type     string                   `json:"type"`
	Config   AgentOpenVPNInstanceConf `json:"config"`
	Systemd  AgentSystemdConfig       `json:"systemd"`
}

// AgentOpenVPNInstanceConf represents OpenVPN instance configuration
type AgentOpenVPNInstanceConf struct {
	Mode         string                 `json:"mode"`
	Protocol     string                 `json:"protocol"`
	ListenPort   int                    `json:"listen_port"`
	Network      string                 `json:"network"`
	Netmask      string                 `json:"netmask"`
	Topology     string                 `json:"topology"`
	PKI          AgentOpenVPNPKI        `json:"pki"`
	Crypto       AgentOpenVPNCrypto     `json:"crypto"`
	ClientConfig AgentOpenVPNClientConf `json:"client_config"`
	DNS          AgentOpenVPNDNS        `json:"dns"`
	Logging      AgentOpenVPNLogging    `json:"logging"`
}

// AgentOpenVPNPKI represents PKI configuration
type AgentOpenVPNPKI struct {
	CACert              string `json:"ca_cert"`
	ServerCert          string `json:"server_cert"`
	ServerKeyEncrypted  string `json:"server_key_encrypted"`
	DHParams            string `json:"dh_params"`
	TLSAuthKeyEncrypted string `json:"tls_auth_key_encrypted,omitempty"`
	TLSAuthDirection    int    `json:"tls_auth_direction,omitempty"`
}

// OpenVPNCrypto represents crypto configuration
type AgentOpenVPNCrypto struct {
	Cipher        string `json:"cipher"`
	Auth          string `json:"auth"`
	TLSVersionMin string `json:"tls_version_min"`
}

// OpenVPNClientConf represents client configuration
type AgentOpenVPNClientConf struct {
	ClientToClient bool   `json:"client_to_client"`
	DuplicateCN    bool   `json:"duplicate_cn"`
	MaxClients     int    `json:"max_clients"`
	Keepalive      string `json:"keepalive"`
	PersistKey     bool   `json:"persist_key"`
	PersistTun     bool   `json:"persist_tun"`
}

// OpenVPNDNS represents DNS configuration
type AgentOpenVPNDNS struct {
	PushDNS    []string `json:"push_dns"`
	PushRoutes []string `json:"push_routes"`
}

// OpenVPNLogging represents logging configuration
type AgentOpenVPNLogging struct {
	StatusFile string `json:"status_file"`
	LogFile    string `json:"log_file"`
	Verb       int    `json:"verb"`
}

// SystemdConfig represents systemd service configuration
type AgentSystemdConfig struct {
	Enabled       bool   `json:"enabled"`
	Autostart     bool   `json:"autostart"`
	RestartPolicy string `json:"restart_policy"`
}

// FirewallConfig represents firewall configuration
type AgentFirewallConfig struct {
	Mode     string               `json:"mode"` // "ufw" or "iptables"
	Iptables *AgentIptablesConfig `json:"iptables,omitempty"`
	UFW      *AgentUFWConfig      `json:"ufw,omitempty"`
	NFTables *AgentNFTablesConfig `json:"nftables,omitempty"`
}

// IptablesConfig represents iptables configuration
type AgentIptablesConfig struct {
	IPv4Rules []AgentIptablesRule  `json:"ipv4_rules"`
	IPv6Rules []AgentIptablesRule  `json:"ipv6_rules"`
	Persist   AgentIptablesPersist `json:"persist"`
}

// IptablesRule represents a single iptables rule
type AgentIptablesRule struct {
	Table           string `json:"table,omitempty"`
	Chain           string `json:"chain"`
	InInterface     string `json:"in_interface,omitempty"`
	OutInterface    string `json:"out_interface,omitempty"`
	Protocol        string `json:"protocol,omitempty"`
	Source          string `json:"source,omitempty"`
	Destination     string `json:"destination,omitempty"`
	SourcePort      string `json:"source_port,omitempty"`
	DestinationPort string `json:"destination_port,omitempty"`
	Action          string `json:"action"`
	Comment         string `json:"comment,omitempty"`
}

// AgentIptablesPersist represents iptables persistence configuration
type AgentIptablesPersist struct {
	Enabled bool   `json:"enabled"`
	Method  string `json:"method"`
	Path    string `json:"path"`
}

// UFWConfig represents UFW configuration
type AgentUFWConfig struct {
	Enabled       bool                  `json:"enabled"`
	DefaultPolicy AgentUFWDefaultPolicy `json:"default_policy"`
	AllowSSH      bool                  `json:"allow_ssh"`   // Lockout prevention: auto-allow SSH
	SSHPort       int                   `json:"ssh_port"`    // SSH port (default 22)
	AllowHTTPS    bool                  `json:"allow_https"` // Lockout prevention: auto-allow HTTPS
}

// AgentUFWDefaultPolicy represents UFW default policy
type AgentUFWDefaultPolicy struct {
	Incoming string `json:"incoming"`
	Outgoing string `json:"outgoing"`
	Routed   string `json:"routed"`
}

// NFTablesConfig represents nftables configuration
type AgentNFTablesConfig struct {
	Enabled bool `json:"enabled"`
}

// RoutingConfig represents routing configuration
type AgentRoutingConfig struct {
	StaticRoutes  []AgentStaticRoute     `json:"static_routes"`
	PolicyRouting AgentPolicyRoutingConf `json:"policy_routing"`
	DNS           AgentDNSConfig         `json:"dns"`
}

// StaticRoute represents a static route
type AgentStaticRoute struct {
	Destination string `json:"destination"`
	Gateway     string `json:"gateway"`
	Interface   string `json:"interface"`
	Metric      int    `json:"metric"`
	Comment     string `json:"comment,omitempty"`
}

// AgentPolicyRoutingConf represents policy routing configuration
type AgentPolicyRoutingConf struct {
	Enabled bool          `json:"enabled"`
	Rules   []interface{} `json:"rules"`
}

// AgentDNSConfig represents DNS configuration
type AgentDNSConfig struct {
	Enabled       bool     `json:"enabled"`
	Resolver      string   `json:"resolver"`
	Servers       []string `json:"servers"`
	SearchDomains []string `json:"search_domains"`
}

// API Request/Response types

// UpdateConfigRequest represents a config update request
type UpdateConfigRequest struct {
	ModuleName   string          `json:"module_name"`
	DesiredState json.RawMessage `json:"desired_state"`
	ChangeReason string          `json:"change_reason,omitempty"`
	NotifyAgent  bool            `json:"notify_agent"`
}

// ReportActualStateRequest represents agent actual state report
type ReportActualStateRequest struct {
	AgentID         string          `json:"agent_id"`
	ModuleName      string          `json:"module_name"`
	VersionApplied  int             `json:"version_applied"`
	ActualState     json.RawMessage `json:"actual_state"`
	ApplyStatus     string          `json:"apply_status"`
	ApplyDurationMS int             `json:"apply_duration_ms,omitempty"`
	ChangesApplied  json.RawMessage `json:"changes_made,omitempty"`
}

// ReportDriftRequest represents drift report from agent
type ReportDriftRequest struct {
	AgentID    string      `json:"agent_id"`
	ModuleName string      `json:"module_name"`
	DriftItems []DriftItem `json:"drift_items"`
	DetectedAt time.Time   `json:"detected_at"`
}

// DriftItem represents a single drift item
type DriftItem struct {
	DriftType     string          `json:"drift_type"`
	ResourceType  string          `json:"resource_type"`
	ResourcePath  string          `json:"resource_path"`
	ExpectedValue json.RawMessage `json:"expected_value"`
	ActualValue   json.RawMessage `json:"actual_value"`
}

// ResolveDriftRequest represents drift resolution request
type ResolveDriftRequest struct {
	Resolution string `json:"resolution"`
	Notes      string `json:"notes,omitempty"`
}

// RollbackConfigRequest represents config rollback request
type RollbackConfigRequest struct {
	ModuleName    string `json:"module_name"`
	TargetVersion int    `json:"target_version"`
	Reason        string `json:"reason,omitempty"`
}

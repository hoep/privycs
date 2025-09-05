package entities

import (
	"crypto/x509"
	"net"
	"time"
)

// AgentID represents a unique identifier for an agent
type AgentID string

// String returns the string representation of AgentID
func (id AgentID) String() string {
	return string(id)
}

// AgentStatus represents the current state of an agent
type AgentStatus string

const (
	AgentStatusRegistering AgentStatus = "registering"
	AgentStatusActive      AgentStatus = "active"
	AgentStatusInactive    AgentStatus = "inactive"
	AgentStatusSuspended   AgentStatus = "suspended"
	AgentStatusDegraded    AgentStatus = "degraded"
	AgentStatusOffline     AgentStatus = "offline"
	AgentStatusTerminated  AgentStatus = "terminated"
)

// AgentType represents the type/role of the agent
type AgentType string

const (
	AgentTypeVPN       AgentType = "vpn"
	AgentTypeRelay     AgentType = "relay"
	AgentTypeGateway   AgentType = "gateway"
	AgentTypeCollector AgentType = "collector"
	AgentTypeClient    AgentType = "client"
)

// Agent represents a VPN agent in the system
type Agent struct {
	ID          AgentID     `json:"id" validate:"required"`
	Name        string      `json:"name" validate:"required,min=3,max=100"`
	Type        AgentType   `json:"type" validate:"required"`
	Status      AgentStatus `json:"status" validate:"required"`
	Environment string      `json:"environment" validate:"required"`
	Description string      `json:"description,omitempty"`

	// Network information
	NetworkInfo NetworkInfo `json:"network_info"`

	// Platform information
	Platform Platform `json:"platform"`

	// Version information
	Version VersionInfo `json:"version"`

	// Capabilities
	Capabilities Capabilities `json:"capabilities"`

	// Health and monitoring
	Health HealthStatus `json:"health"`

	// Certificate information
	Certificate CertificateInfo `json:"certificate,omitempty"`

	// Configuration
	Configuration map[string]interface{} `json:"configuration,omitempty"`

	// Metadata and tagging
	Tags     map[string]string      `json:"tags,omitempty"`
	Labels   map[string]string      `json:"labels,omitempty"`
	Location map[string]interface{} `json:"location,omitempty"`

	// Audit trail
	RegisteredAt  time.Time  `json:"registered_at"`
	RegisteredBy  string     `json:"registered_by,omitempty"`
	ActivatedAt   *time.Time `json:"activated_at,omitempty"`
	LastSeen      time.Time  `json:"last_seen"`
	LastUpdatedAt time.Time  `json:"last_updated_at"`
	TerminatedAt  *time.Time `json:"terminated_at,omitempty"`
}

// NetworkInfo contains network-related information about the agent
type NetworkInfo struct {
	PublicIP    net.IP   `json:"public_ip,omitempty"`
	PrivateIP   net.IP   `json:"private_ip,omitempty"`
	MACAddress  string   `json:"mac_address,omitempty"`
	Interfaces  []string `json:"interfaces,omitempty"`
	Hostname    string   `json:"hostname,omitempty"`
	FQDN        string   `json:"fqdn,omitempty"`
	ListenPorts []int    `json:"listen_ports,omitempty"`
}

// Platform contains platform-specific information
type Platform struct {
	OS           string `json:"os"`
	Architecture string `json:"architecture"`
	Version      string `json:"version,omitempty"`
	Kernel       string `json:"kernel,omitempty"`
	Distribution string `json:"distribution,omitempty"`
}

// VersionInfo contains version information about the agent
type VersionInfo struct {
	Version       string `json:"version"`
	BuildNumber   string `json:"build_number,omitempty"`
	BuildDate     string `json:"build_date,omitempty"`
	UpdateVersion string `json:"update_version,omitempty"`
}

// Capabilities represents agent capabilities
type Capabilities struct {
	SupportedProtocols []string          `json:"supported_protocols,omitempty"`
	Features           []string          `json:"features,omitempty"`
	MaxConnections     int               `json:"max_connections,omitempty"`
	ResourceLimits     map[string]string `json:"resource_limits,omitempty"`
	Extensions         []string          `json:"extensions,omitempty"`
}

// HealthStatus represents the health status of an agent
type HealthStatus string

const (
	HealthStatusHealthy   HealthStatus = "healthy"
	HealthStatusDegraded  HealthStatus = "degraded"
	HealthStatusUnhealthy HealthStatus = "unhealthy"
	HealthStatusUnknown   HealthStatus = "unknown"
)

// CertificateInfo contains certificate information for the agent
type CertificateInfo struct {
	SerialNumber string             `json:"serial_number"`
	Subject      CertificateSubject `json:"subject"`
	Issuer       CertificateIssuer  `json:"issuer"`
	NotBefore    time.Time          `json:"not_before"`
	NotAfter     time.Time          `json:"not_after"`
	KeyUsage     []x509.KeyUsage    `json:"key_usage,omitempty"`
	ExtKeyUsage  []x509.ExtKeyUsage `json:"ext_key_usage,omitempty"`
	IsCA         bool               `json:"is_ca"`
	DNSNames     []string           `json:"dns_names,omitempty"`
	IPAddresses  []net.IP           `json:"ip_addresses,omitempty"`
}

// CertificateSubject represents certificate subject
type CertificateSubject string

// CertificateIssuer represents certificate issuer
type CertificateIssuer string

// NewAgent creates a new agent entity
func NewAgent(name string, agentType string, environment string, platform Platform) (*Agent, error) {
	now := time.Now()

	agent := &Agent{
		ID:            AgentID(generateAgentID()),
		Name:          name,
		Type:          AgentType(agentType),
		Status:        AgentStatusRegistering,
		Environment:   environment,
		Platform:      platform,
		Health:        HealthStatusUnknown,
		RegisteredAt:  now,
		LastSeen:      now,
		LastUpdatedAt: now,
		Tags:          make(map[string]string),
		Labels:        make(map[string]string),
		Location:      make(map[string]interface{}),
		Configuration: make(map[string]interface{}),
	}

	return agent, nil
}

// generateAgentID generates a unique agent ID
func generateAgentID() string {
	return "agent-" + time.Now().Format("20060102150405") + "-" + randomString(8)
}

// randomString generates a random string of specified length
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(result)
}

// IsActive returns true if the agent is active
func (a *Agent) IsActive() bool {
	return a.Status == AgentStatusActive
}

// IsHealthy returns true if the agent is healthy
func (a *Agent) IsHealthy() bool {
	return a.Health == HealthStatusHealthy
}

// UpdateHealth updates the health status of the agent
func (a *Agent) UpdateHealth(status HealthStatus) {
	a.Health = status
	a.LastUpdatedAt = time.Now()
}

// UpdateLastSeen updates the last seen timestamp
func (a *Agent) UpdateLastSeen() {
	a.LastSeen = time.Now()
	a.LastUpdatedAt = time.Now()
}

// Activate activates the agent
func (a *Agent) Activate() {
	now := time.Now()
	a.Status = AgentStatusActive
	a.ActivatedAt = &now
	a.Health = HealthStatusHealthy
	a.LastUpdatedAt = now
}

// Suspend suspends the agent
func (a *Agent) Suspend() {
	a.Status = AgentStatusSuspended
	a.Health = HealthStatusDegraded
	a.LastUpdatedAt = time.Now()
}

// Terminate terminates the agent
func (a *Agent) Terminate() {
	now := time.Now()
	a.Status = AgentStatusTerminated
	a.TerminatedAt = &now
	a.Health = HealthStatusUnhealthy
	a.LastUpdatedAt = now
}

// GetUptime returns the uptime duration of the agent
func (a *Agent) GetUptime() time.Duration {
	if a.ActivatedAt == nil {
		return 0
	}

	end := time.Now()
	if a.TerminatedAt != nil {
		end = *a.TerminatedAt
	}

	return end.Sub(*a.ActivatedAt)
}

// AuditAction represents the type of action being audited
type AuditAction string

const (
	AuditActionCreate   AuditAction = "create"
	AuditActionUpdate   AuditAction = "update"
	AuditActionDelete   AuditAction = "delete"
	AuditActionActivate AuditAction = "activate"
	AuditActionSuspend  AuditAction = "suspend"
	AuditActionLogin    AuditAction = "login"
	AuditActionLogout   AuditAction = "logout"
)

// AuditLog represents an audit log entry
type AuditLog struct {
	ID        string                 `json:"id"`
	Action    AuditAction            `json:"action"`
	AgentID   AgentID                `json:"agent_id,omitempty"`
	UserID    string                 `json:"user_id,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	Details   map[string]interface{} `json:"details,omitempty"`
	IPAddress string                 `json:"ip_address,omitempty"`
	UserAgent string                 `json:"user_agent,omitempty"`
}

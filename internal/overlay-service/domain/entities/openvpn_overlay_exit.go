package entities

import (
	"fmt"
	"net"
	"regexp"
	"time"

	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// OpenVPNOverlayExit represents a specific VPN server/exit point
// Each exit runs in its own network namespace
type OpenVPNOverlayExit struct {
	ID          int
	ProviderID  int
	InterfaceID *int // FK to openvpn_interfaces (overlay_providers)

	// Exit Point Identification
	ExitName    string
	Description *string

	// Server Configuration
	ServerHostname string
	ServerIP       *string // Resolved IP (cached)
	Port           int
	Protocol       string

	// Server-specific overrides (optional)
	Cipher *string // Override provider default
	Auth   *string // Override provider default

	// Per-exit authentication (overrides provider auth if set)
	AuthUsername          *string
	AuthPasswordEncrypted *string // AES-256-GCM encrypted

	// Extra OpenVPN configuration directives
	ExtraConfig *string

	// Geo Location
	CountryCode *string
	CountryName *string
	City        *string
	Region      *string
	Latitude    *float64
	Longitude   *float64

	// Network Namespace
	NetworkNamespace *string // ns-ovpn-AT-VIE-MV-001
	VethHost         *string // v0-ovpn-{id}
	VethNamespace    *string // v1-ovpn-{id}
	VethSubnet       *string // 10.201.x.x/30

	// Assigned tunnel IP from OpenVPN server
	TunnelIP *string

	// Status & Health
	IsActive            bool
	HealthStatus        value_objects.HealthStatus
	LatencyMs           *int
	LastHealthCheck     *time.Time
	ConsecutiveFailures int
	LastConnectedAt     *time.Time
	LastError           *string

	// Capacity & Weight
	MaxConnections     int
	CurrentConnections int
	Weight             int // For weighted round-robin

	// Autostart & Persistence
	Autostart  bool
	ConfigHash *string // SHA256 of generated config

	// Traffic stats
	BytesReceived int64
	BytesSent     int64

	// Audit
	CreatedAt time.Time
	UpdatedAt time.Time
}

// exitNamePattern validates exit point names
var exitNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_\-]{0,253}[A-Za-z0-9]$|^[A-Za-z0-9]$`)

// NewOpenVPNOverlayExit creates a new exit point with validation
func NewOpenVPNOverlayExit(
	providerID int,
	exitName string,
	serverHostname string,
	port int,
	protocol string,
) (*OpenVPNOverlayExit, error) {
	if providerID <= 0 {
		return nil, fmt.Errorf("provider_id required")
	}
	if exitName == "" {
		return nil, fmt.Errorf("exit_name required")
	}
	if !exitNamePattern.MatchString(exitName) {
		return nil, fmt.Errorf("invalid exit_name format")
	}
	if serverHostname == "" {
		return nil, fmt.Errorf("server_hostname required")
	}
	if port <= 0 || port > 65535 {
		return nil, fmt.Errorf("invalid port: must be 1-65535")
	}
	validProtocols := map[string]bool{"udp": true, "tcp": true, "udp6": true, "tcp6": true}
	if !validProtocols[protocol] {
		return nil, fmt.Errorf("invalid protocol: must be udp, tcp, udp6, or tcp6")
	}

	now := time.Now()
	exit := &OpenVPNOverlayExit{
		ProviderID:          providerID,
		ExitName:            exitName,
		ServerHostname:      serverHostname,
		Port:                port,
		Protocol:            protocol,
		IsActive:            false,
		HealthStatus:        value_objects.Unknown,
		ConsecutiveFailures: 0,
		MaxConnections:      1000,
		CurrentConnections:  0,
		Weight:              100,
		Autostart:           false,
		BytesReceived:       0,
		BytesSent:           0,
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	return exit, nil
}

// Validate performs comprehensive validation
func (e *OpenVPNOverlayExit) Validate() error {
	if e.ProviderID <= 0 {
		return fmt.Errorf("provider_id required")
	}
	if e.ExitName == "" {
		return fmt.Errorf("exit_name required")
	}
	if !exitNamePattern.MatchString(e.ExitName) {
		return fmt.Errorf("invalid exit_name format")
	}
	if e.ServerHostname == "" {
		return fmt.Errorf("server_hostname required")
	}
	if e.Port <= 0 || e.Port > 65535 {
		return fmt.Errorf("invalid port: must be 1-65535")
	}
	validProtocols := map[string]bool{"udp": true, "tcp": true, "udp6": true, "tcp6": true}
	if !validProtocols[e.Protocol] {
		return fmt.Errorf("invalid protocol")
	}
	if err := e.HealthStatus.Validate(); err != nil {
		return err
	}
	if e.Weight < 0 || e.Weight > 1000 {
		return fmt.Errorf("weight must be 0-1000")
	}
	if e.CountryCode != nil && !countryCodePattern.MatchString(*e.CountryCode) {
		return fmt.Errorf("invalid country_code: must be 2 uppercase letters")
	}

	// Validate veth subnet if set
	if e.VethSubnet != nil {
		_, _, err := net.ParseCIDR(*e.VethSubnet)
		if err != nil {
			return fmt.Errorf("invalid veth_subnet: %w", err)
		}
	}

	return nil
}

// SetDescription sets the exit description
func (e *OpenVPNOverlayExit) SetDescription(desc string) {
	if desc == "" {
		e.Description = nil
	} else {
		e.Description = &desc
	}
	e.UpdatedAt = time.Now()
}

// SetGeoLocation sets geographic location
func (e *OpenVPNOverlayExit) SetGeoLocation(countryCode, countryName, city, region string, lat, lon float64) error {
	if countryCode != "" {
		if !countryCodePattern.MatchString(countryCode) {
			return fmt.Errorf("invalid country_code format")
		}
		e.CountryCode = &countryCode
	}
	if countryName != "" {
		e.CountryName = &countryName
	}
	if city != "" {
		e.City = &city
	}
	if region != "" {
		e.Region = &region
	}
	if lat != 0 || lon != 0 {
		e.Latitude = &lat
		e.Longitude = &lon
	}
	e.UpdatedAt = time.Now()
	return nil
}

// SetNamespace sets the network namespace configuration
func (e *OpenVPNOverlayExit) SetNamespace(namespace, vethHost, vethNs, vethSubnet string) error {
	if namespace == "" {
		return fmt.Errorf("namespace required")
	}
	if vethHost == "" {
		return fmt.Errorf("veth_host required")
	}
	if vethNs == "" {
		return fmt.Errorf("veth_namespace required")
	}
	if vethSubnet != "" {
		_, _, err := net.ParseCIDR(vethSubnet)
		if err != nil {
			return fmt.Errorf("invalid veth_subnet: %w", err)
		}
	}

	e.NetworkNamespace = &namespace
	e.VethHost = &vethHost
	e.VethNamespace = &vethNs
	if vethSubnet != "" {
		e.VethSubnet = &vethSubnet
	}
	e.UpdatedAt = time.Now()
	return nil
}

// ClearNamespace clears the namespace configuration
func (e *OpenVPNOverlayExit) ClearNamespace() {
	e.NetworkNamespace = nil
	e.VethHost = nil
	e.VethNamespace = nil
	e.VethSubnet = nil
	e.TunnelIP = nil
	e.UpdatedAt = time.Now()
}

// SetTunnelIP sets the assigned tunnel IP
func (e *OpenVPNOverlayExit) SetTunnelIP(ip string) error {
	if ip == "" {
		e.TunnelIP = nil
	} else {
		if net.ParseIP(ip) == nil {
			return fmt.Errorf("invalid tunnel_ip format")
		}
		e.TunnelIP = &ip
	}
	e.UpdatedAt = time.Now()
	return nil
}

// SetServerIP sets the resolved server IP
func (e *OpenVPNOverlayExit) SetServerIP(ip string) error {
	if ip == "" {
		e.ServerIP = nil
	} else {
		if net.ParseIP(ip) == nil {
			return fmt.Errorf("invalid server_ip format")
		}
		e.ServerIP = &ip
	}
	e.UpdatedAt = time.Now()
	return nil
}

// SetOverrides sets server-specific cipher/auth overrides
func (e *OpenVPNOverlayExit) SetOverrides(cipher, auth *string) {
	e.Cipher = cipher
	e.Auth = auth
	e.UpdatedAt = time.Now()
}

// SetAuthCredentials sets per-exit authentication credentials
// The password should be pre-encrypted before passing to this method
func (e *OpenVPNOverlayExit) SetAuthCredentials(username, passwordEncrypted string) {
	if username == "" {
		e.AuthUsername = nil
	} else {
		e.AuthUsername = &username
	}
	if passwordEncrypted == "" {
		e.AuthPasswordEncrypted = nil
	} else {
		e.AuthPasswordEncrypted = &passwordEncrypted
	}
	e.UpdatedAt = time.Now()
}

// HasAuthCredentials checks if per-exit auth credentials are set
func (e *OpenVPNOverlayExit) HasAuthCredentials() bool {
	return e.AuthUsername != nil && *e.AuthUsername != "" &&
		e.AuthPasswordEncrypted != nil && *e.AuthPasswordEncrypted != ""
}

// SetExtraConfig sets extra OpenVPN configuration directives
func (e *OpenVPNOverlayExit) SetExtraConfig(config string) {
	if config == "" {
		e.ExtraConfig = nil
	} else {
		e.ExtraConfig = &config
	}
	e.UpdatedAt = time.Now()
}

// Activate marks the exit as active
func (e *OpenVPNOverlayExit) Activate() {
	e.IsActive = true
	now := time.Now()
	e.LastConnectedAt = &now
	e.UpdatedAt = now
}

// Deactivate marks the exit as inactive
func (e *OpenVPNOverlayExit) Deactivate() {
	e.IsActive = false
	e.UpdatedAt = time.Now()
}

// UpdateHealth updates health metrics
func (e *OpenVPNOverlayExit) UpdateHealth(latencyMs int, status value_objects.HealthStatus) {
	e.LatencyMs = &latencyMs
	e.HealthStatus = status
	now := time.Now()
	e.LastHealthCheck = &now

	if status == value_objects.Healthy {
		e.ConsecutiveFailures = 0
		e.LastError = nil
	}
	e.UpdatedAt = now
}

// RecordFailure records a health check failure
func (e *OpenVPNOverlayExit) RecordFailure(err string) {
	e.ConsecutiveFailures++
	e.LastError = &err
	now := time.Now()
	e.LastHealthCheck = &now

	// Update status based on failures
	if e.ConsecutiveFailures >= 3 {
		e.HealthStatus = value_objects.Unreachable
	} else {
		e.HealthStatus = value_objects.Degraded
	}
	e.UpdatedAt = now
}

// UpdateTrafficStats updates traffic counters
func (e *OpenVPNOverlayExit) UpdateTrafficStats(bytesRx, bytesTx int64) {
	e.BytesReceived = bytesRx
	e.BytesSent = bytesTx
	e.UpdatedAt = time.Now()
}

// SetWeight sets the routing weight
func (e *OpenVPNOverlayExit) SetWeight(weight int) error {
	if weight < 0 || weight > 1000 {
		return fmt.Errorf("weight must be 0-1000")
	}
	e.Weight = weight
	e.UpdatedAt = time.Now()
	return nil
}

// SetAutostart enables or disables autostart
func (e *OpenVPNOverlayExit) SetAutostart(enabled bool) {
	e.Autostart = enabled
	e.UpdatedAt = time.Now()
}

// SetConfigHash sets the configuration hash
func (e *OpenVPNOverlayExit) SetConfigHash(hash string) {
	if hash == "" {
		e.ConfigHash = nil
	} else {
		e.ConfigHash = &hash
	}
	e.UpdatedAt = time.Now()
}

// IsHealthy checks if exit is in healthy state
func (e *OpenVPNOverlayExit) IsHealthy() bool {
	return e.HealthStatus == value_objects.Healthy
}

// IsOperational checks if exit is usable
func (e *OpenVPNOverlayExit) IsOperational() bool {
	return e.IsActive && e.HealthStatus.IsOperational()
}

// ShouldCheckHealth determines if health check is needed
func (e *OpenVPNOverlayExit) ShouldCheckHealth(intervalMinutes int) bool {
	if e.LastHealthCheck == nil {
		return true
	}
	elapsed := time.Since(*e.LastHealthCheck)
	return elapsed.Minutes() >= float64(intervalMinutes)
}

// HasNamespace checks if namespace is configured
func (e *OpenVPNOverlayExit) HasNamespace() bool {
	return e.NetworkNamespace != nil && *e.NetworkNamespace != ""
}

// GetNamespaceName returns the namespace name or generates one
func (e *OpenVPNOverlayExit) GetNamespaceName() string {
	if e.NetworkNamespace != nil && *e.NetworkNamespace != "" {
		return *e.NetworkNamespace
	}
	return fmt.Sprintf("ns-ovpn-%s", e.ExitName)
}

package entities

import (
	"fmt"
	"time"
)

// VPNInterfaceType represents the type of VPN interface
type VPNInterfaceType string

const (
	// VPNTypeWireGuard represents WireGuard VPN protocol
	VPNTypeWireGuard VPNInterfaceType = "wireguard"
	// VPNTypeOpenVPN represents OpenVPN protocol
	VPNTypeOpenVPN VPNInterfaceType = "openvpn"
	// VPNTypeIPSec represents IPSec protocol
	VPNTypeIPSec VPNInterfaceType = "ipsec"
)

// InterfaceStatus represents the current status of a VPN interface
type InterfaceStatus string

const (
	// InterfaceStatusDown indicates the interface is not active
	InterfaceStatusDown InterfaceStatus = "down"
	// InterfaceStatusUp indicates the interface is active
	InterfaceStatusUp InterfaceStatus = "up"
	// InterfaceStatusConfiguring indicates the interface is being configured
	InterfaceStatusConfiguring InterfaceStatus = "configuring"
	// InterfaceStatusError indicates the interface has an error
	InterfaceStatusError InterfaceStatus = "error"
)

// VPNInterface represents a VPN network interface
type VPNInterface struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Type        VPNInterfaceType `json:"type"` // Protocol type (wireguard/openvpn/ipsec)
	Role        InterfaceRole    `json:"role"` // Business purpose (server/routing/overlay)
	Mode        InterfaceMode    `json:"mode"` // Connectivity mode (server/client/hybrid)
	Status      InterfaceStatus  `json:"status"`
	Config      InterfaceConfig  `json:"config"`
	NATConfig   *NATConfig       `json:"nat_config,omitempty"` // NAT configuration (nil if NAT disabled)
	Statistics  InterfaceStats   `json:"statistics"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
	LastStarted time.Time        `json:"last_started,omitempty"`
	ErrorMsg    string           `json:"error_msg,omitempty"`

	// Deprecated: Use Role instead
	InterfaceType InterfaceType `json:"interface_type,omitempty"` // Kept for backward compatibility
}

// InterfaceConfig contains configuration for a VPN interface
type InterfaceConfig struct {
	Address       []string               `json:"address"` // Support multiple addresses
	ListenPort    int                    `json:"listen_port"`
	PrivateKey    string                 `json:"-"` // Never expose in JSON
	PublicKey     string                 `json:"public_key"`
	MTU           int                    `json:"mtu"`
	DNS           []string               `json:"dns"` // String format for easier management
	Table         string                 `json:"table,omitempty"`
	PreUp         []string               `json:"pre_up,omitempty"`    // Support multiple commands
	PostUp        []string               `json:"post_up,omitempty"`   // Support multiple commands
	PreDown       []string               `json:"pre_down,omitempty"`  // Support multiple commands
	PostDown      []string               `json:"post_down,omitempty"` // Support multiple commands
	SaveConfig    bool                   `json:"save_config"`
	FwMark        int                    `json:"fw_mark,omitempty"`
	CustomOptions map[string]interface{} `json:"custom_options,omitempty"`

	// AmneziaWG (AWG) obfuscation. When ObfuscationEnabled is true, the
	// agent runs awg-quick@<iface> instead of wg-quick@<iface> and the
	// renderer appends Obfuscation's fields to the [Interface] block. The
	// Obfuscation pointer is nil for vanilla-WG interfaces — that is the
	// default and matches pre-AWG behaviour byte-for-byte.
	ObfuscationEnabled bool                  `json:"obfuscation_enabled,omitempty"`
	Obfuscation        *AWGObfuscationConfig `json:"obfuscation,omitempty"`
}

// InterfaceStats contains statistics for a VPN interface
type InterfaceStats struct {
	BytesReceived      uint64        `json:"bytes_received"`
	BytesTransmitted   uint64        `json:"bytes_transmitted"` // Renamed for consistency
	PacketsReceived    uint64        `json:"packets_received"`
	PacketsTransmitted uint64        `json:"packets_transmitted"` // Renamed for consistency
	PeersConnected     int           `json:"peers_connected"`     // Renamed for consistency
	TotalPeers         int           `json:"total_peers"`
	Uptime             time.Duration `json:"uptime"`
	LastHandshake      time.Time     `json:"last_handshake,omitempty"`
}

// InterfaceStatusInfo contains the current operational status of a VPN interface
type InterfaceStatusInfo struct {
	Status     InterfaceStatus  `json:"status"`
	Statistics InterfaceStats   `json:"statistics"`
	LastSeen   time.Time        `json:"last_seen"`
	Health     InterfaceHealth  `json:"health"`
	Errors     []InterfaceError `json:"errors,omitempty"`
}

// InterfaceHealth represents the health status of an interface
type InterfaceHealth struct {
	Status      HealthStatus `json:"status"`
	Score       int          `json:"score"` // 0-100
	Issues      []string     `json:"issues,omitempty"`
	LastChecked time.Time    `json:"last_checked"`
}

// HealthStatus represents different health states
type HealthStatus string

const (
	HealthStatusHealthy  HealthStatus = "healthy"
	HealthStatusWarning  HealthStatus = "warning"
	HealthStatusCritical HealthStatus = "critical"
	HealthStatusUnknown  HealthStatus = "unknown"
)

// InterfaceError represents an interface error
type InterfaceError struct {
	Code      string    `json:"code"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
	Severity  string    `json:"severity"`
}

// NewVPNInterface creates a new VPN interface with automatic NAT configuration based on Role+Mode
func NewVPNInterface(name string, vpnType VPNInterfaceType, role InterfaceRole, mode InterfaceMode, config InterfaceConfig, externalInterface string) (*VPNInterface, error) {
	if name == "" {
		return nil, fmt.Errorf("interface name cannot be empty")
	}

	if err := validateVPNInterfaceType(vpnType); err != nil {
		return nil, err
	}

	if err := ValidateInterfaceRole(role); err != nil {
		return nil, err
	}

	if err := ValidateInterfaceMode(mode); err != nil {
		return nil, err
	}

	if err := validateInterfaceConfig(&config); err != nil {
		return nil, fmt.Errorf("invalid interface config: %w", err)
	}

	// Validate Role×Mode combination with configuration
	// Note: We can't fully validate hasEndpoints here without peers, so we skip that check
	// The validation will be done when peers are added
	if err := ValidateRoleModeCombination(role, mode, config.ListenPort, false); err != nil {
		// Only check ListenPort requirement for now
		if mode == InterfaceModeServer && config.ListenPort == 0 {
			return nil, fmt.Errorf("server mode requires ListenPort to be set")
		}
		if mode == InterfaceModeClient && config.ListenPort != 0 {
			return nil, fmt.Errorf("client mode should not have ListenPort set")
		}
		if mode == InterfaceModeHybrid && config.ListenPort == 0 {
			return nil, fmt.Errorf("hybrid mode requires ListenPort to be set")
		}
	}

	now := time.Now().UTC()
	interfaceID := generateInterfaceID(name, vpnType)

	// Create NAT configuration based on Role+Mode
	var natConfig *NATConfig
	var err error
	if RequiresNATForRoleMode(role, mode) {
		natConfig, err = NewNATConfig(interfaceID, role, externalInterface)
		if err != nil {
			return nil, fmt.Errorf("failed to create NAT config: %w", err)
		}
	}

	return &VPNInterface{
		ID:            interfaceID,
		Name:          name,
		Type:          vpnType,
		Role:          role,
		Mode:          mode,
		Status:        InterfaceStatusDown,
		Config:        config,
		NATConfig:     natConfig,
		Statistics:    InterfaceStats{},
		CreatedAt:     now,
		UpdatedAt:     now,
		InterfaceType: role, // For backward compatibility
	}, nil
}

// NewVPNInterfaceWithAutoDetection creates a VPN interface and automatically detects Mode from config
// This is useful for migrating existing interfaces
func NewVPNInterfaceWithAutoDetection(name string, vpnType VPNInterfaceType, role InterfaceRole, config InterfaceConfig, externalInterface string) (*VPNInterface, error) {
	// Detect mode from configuration
	// Note: hasEndpoints is approximated as false here, will be updated when peers are loaded
	mode := DetectInterfaceMode(config.ListenPort, false)

	return NewVPNInterface(name, vpnType, role, mode, config, externalInterface)
}

// Start marks the interface as starting
func (i *VPNInterface) Start() error {
	if i.Status == InterfaceStatusUp {
		return fmt.Errorf("interface %s is already up", i.Name)
	}

	i.Status = InterfaceStatusConfiguring
	i.UpdatedAt = time.Now().UTC()
	return nil
}

// MarkUp marks the interface as up and running
func (i *VPNInterface) MarkUp() {
	i.Status = InterfaceStatusUp
	i.LastStarted = time.Now().UTC()
	i.UpdatedAt = i.LastStarted
	i.ErrorMsg = ""
}

// MarkDown marks the interface as down
func (i *VPNInterface) MarkDown() {
	i.Status = InterfaceStatusDown
	i.UpdatedAt = time.Now().UTC()
	i.ErrorMsg = ""
}

// MarkError marks the interface as having an error
func (i *VPNInterface) MarkError(err error) {
	i.Status = InterfaceStatusError
	i.UpdatedAt = time.Now().UTC()
	if err != nil {
		i.ErrorMsg = err.Error()
	}
}

// UpdateStatistics updates the interface statistics
func (i *VPNInterface) UpdateStatistics(stats InterfaceStats) {
	i.Statistics = stats
	if i.Status == InterfaceStatusUp && !i.LastStarted.IsZero() {
		i.Statistics.Uptime = time.Since(i.LastStarted)
	}
	i.UpdatedAt = time.Now().UTC()
}

// IsUp returns true if the interface is up
func (i *VPNInterface) IsUp() bool {
	return i.Status == InterfaceStatusUp
}

// GetUptime returns the current uptime of the interface
func (i *VPNInterface) GetUptime() time.Duration {
	if i.IsUp() && !i.LastStarted.IsZero() {
		return time.Since(i.LastStarted)
	}
	return 0
}

// UpdateConfig updates the interface configuration
func (i *VPNInterface) UpdateConfig(config InterfaceConfig) error {
	if i.Status == InterfaceStatusUp {
		return fmt.Errorf("cannot update config while interface is up")
	}

	if err := validateInterfaceConfig(&config); err != nil {
		return fmt.Errorf("invalid interface config: %w", err)
	}

	i.Config = config
	i.UpdatedAt = time.Now().UTC()
	return nil
}

// validateVPNInterfaceType validates the VPN protocol type (not to be confused with InterfaceType)
func validateVPNInterfaceType(vpnType VPNInterfaceType) error {
	switch vpnType {
	case VPNTypeWireGuard, VPNTypeOpenVPN, VPNTypeIPSec:
		return nil
	default:
		return fmt.Errorf("unsupported VPN protocol type: %s", vpnType)
	}
}

// validateInterfaceConfig validates the interface configuration
func validateInterfaceConfig(config *InterfaceConfig) error {
	if config.ListenPort < 0 || config.ListenPort > 65535 {
		return fmt.Errorf("invalid listen port: %d", config.ListenPort)
	}

	if config.MTU < 0 {
		return fmt.Errorf("invalid MTU: %d", config.MTU)
	}

	if config.MTU == 0 {
		config.MTU = 1420 // Default MTU for WireGuard
	}

	return nil
}

// generateInterfaceID generates a unique ID for the interface
func generateInterfaceID(name string, vpnType VPNInterfaceType) string {
	timestamp := time.Now().UnixNano()
	return fmt.Sprintf("%s-%s-%d", vpnType, name, timestamp)
}

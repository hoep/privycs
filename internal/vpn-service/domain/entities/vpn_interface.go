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
	ID            string           `json:"id"`
	Name          string           `json:"name"`
	Type          VPNInterfaceType `json:"type"`           // Protocol type (wireguard/openvpn)
	InterfaceType InterfaceType    `json:"interface_type"` // Networking role (server/routing/overlay)
	Status        InterfaceStatus  `json:"status"`
	Config        InterfaceConfig  `json:"config"`
	NATConfig     *NATConfig       `json:"nat_config,omitempty"` // NAT configuration (nil if NAT disabled)
	Statistics    InterfaceStats   `json:"statistics"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
	LastStarted   time.Time        `json:"last_started,omitempty"`
	ErrorMsg      string           `json:"error_msg,omitempty"`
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

// NewVPNInterface creates a new VPN interface with automatic NAT configuration
func NewVPNInterface(name string, vpnType VPNInterfaceType, interfaceType InterfaceType, config InterfaceConfig, externalInterface string) (*VPNInterface, error) {
	if name == "" {
		return nil, fmt.Errorf("interface name cannot be empty")
	}

	if err := validateVPNInterfaceType(vpnType); err != nil {
		return nil, err
	}

	if err := ValidateInterfaceType(interfaceType); err != nil {
		return nil, err
	}

	if err := validateInterfaceConfig(&config); err != nil {
		return nil, fmt.Errorf("invalid interface config: %w", err)
	}

	now := time.Now().UTC()
	interfaceID := generateInterfaceID(name, vpnType)

	// Create NAT configuration based on interface type
	var natConfig *NATConfig
	var err error
	if RequiresNAT(interfaceType) {
		natConfig, err = NewNATConfig(interfaceID, interfaceType, externalInterface)
		if err != nil {
			return nil, fmt.Errorf("failed to create NAT config: %w", err)
		}
	}

	return &VPNInterface{
		ID:            interfaceID,
		Name:          name,
		Type:          vpnType,
		InterfaceType: interfaceType,
		Status:        InterfaceStatusDown,
		Config:        config,
		NATConfig:     natConfig,
		Statistics:    InterfaceStats{},
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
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

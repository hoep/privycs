package main

import "context"

// ============================================================================
// VPN PROTOCOL INTERFACE
// ============================================================================
// Abstracts WireGuard, OpenVPN, and IPSec behind a common interface.
// Each implementation manages its own system-level configuration.

// VPNProtocol is the interface that all VPN protocol implementations must satisfy
type VPNProtocol interface {
	// Name returns the protocol identifier (wireguard, openvpn, ipsec)
	Name() string

	// Up brings up the VPN tunnel using the stored configuration
	Up(ctx context.Context) error

	// Down tears down the VPN tunnel
	Down(ctx context.Context) error

	// Status returns the current connection status
	Status() ProtocolStatus

	// IsAvailable checks if the protocol can be used on this system
	IsAvailable() bool

	// Configure applies a protocol-specific configuration
	Configure(cfg []byte) error
}

// ProtocolStatus represents the current state of a VPN protocol connection
type ProtocolStatus struct {
	Connected     bool    `json:"connected"`
	Protocol      string  `json:"protocol"`
	ServerAddress string  `json:"server_address,omitempty"`
	LocalAddress  string  `json:"local_address,omitempty"`
	BytesRx       int64   `json:"bytes_rx"`
	BytesTx       int64   `json:"bytes_tx"`
	ConnectedAt   string  `json:"connected_at,omitempty"`
	LastHandshake string  `json:"last_handshake,omitempty"`
	LatencyMS     float64 `json:"latency_ms,omitempty"`
	Error         string  `json:"error,omitempty"`
}

// ProtocolManager manages multiple VPN protocol implementations
type ProtocolManager struct {
	protocols      map[string]VPNProtocol
	activeProtocol string
	log            *Logger
}

// NewProtocolManager creates a new protocol manager
func NewProtocolManager(log *Logger) *ProtocolManager {
	return &ProtocolManager{
		protocols: make(map[string]VPNProtocol),
		log:       log,
	}
}

// Register adds a protocol implementation
func (pm *ProtocolManager) Register(p VPNProtocol) {
	pm.protocols[p.Name()] = p
	pm.log.Info("Protocol registered: %s (available: %v)", p.Name(), p.IsAvailable())
}

// Get returns a protocol by name
func (pm *ProtocolManager) Get(name string) (VPNProtocol, bool) {
	p, ok := pm.protocols[name]
	return p, ok
}

// Active returns the currently active protocol
func (pm *ProtocolManager) Active() VPNProtocol {
	if pm.activeProtocol == "" {
		return nil
	}
	p, _ := pm.protocols[pm.activeProtocol]
	return p
}

// SetActive sets the active protocol by name
func (pm *ProtocolManager) SetActive(name string) error {
	if _, ok := pm.protocols[name]; !ok {
		return &ProtocolError{Protocol: name, Message: "protocol not registered"}
	}
	pm.activeProtocol = name
	return nil
}

// ActiveName returns the name of the active protocol
func (pm *ProtocolManager) ActiveName() string {
	return pm.activeProtocol
}

// Available returns all available protocol names
func (pm *ProtocolManager) Available() []string {
	var names []string
	for name, p := range pm.protocols {
		if p.IsAvailable() {
			names = append(names, name)
		}
	}
	return names
}

// Connect brings up the active protocol
func (pm *ProtocolManager) Connect(ctx context.Context) error {
	p := pm.Active()
	if p == nil {
		return &ProtocolError{Protocol: pm.activeProtocol, Message: "no active protocol set"}
	}
	return p.Up(ctx)
}

// Disconnect tears down the active protocol
func (pm *ProtocolManager) Disconnect(ctx context.Context) error {
	p := pm.Active()
	if p == nil {
		return &ProtocolError{Protocol: pm.activeProtocol, Message: "no active protocol"}
	}
	return p.Down(ctx)
}

// Status returns the status of the active protocol
func (pm *ProtocolManager) Status() ProtocolStatus {
	p := pm.Active()
	if p == nil {
		return ProtocolStatus{Protocol: pm.activeProtocol, Error: "no active protocol"}
	}
	return p.Status()
}

// ProtocolError represents a protocol-specific error
type ProtocolError struct {
	Protocol string
	Message  string
}

func (e *ProtocolError) Error() string {
	return e.Protocol + ": " + e.Message
}

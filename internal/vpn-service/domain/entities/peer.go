package entities

import (
	"fmt"
	"net"
	"strings"
	"time"
)

// PeerStatus represents the status of a VPN peer
type PeerStatus string

const (
	// PeerStatusActive indicates the peer is actively connected
	PeerStatusActive PeerStatus = "active"
	// PeerStatusInactive indicates the peer is not connected
	PeerStatusInactive PeerStatus = "inactive"
	// PeerStatusHandshaking indicates the peer is performing handshake
	PeerStatusHandshaking PeerStatus = "handshaking"
	// PeerStatusDisabled indicates the peer is administratively disabled
	PeerStatusDisabled PeerStatus = "disabled"
)

// Peer represents a VPN peer/client
type Peer struct {
	ID                  string            `json:"id"`
	InterfaceID         string            `json:"interface_id"`
	Name                string            `json:"name"`
	Description         string            `json:"description,omitempty"`
	PublicKey           string            `json:"public_key"`
	PresharedKey        string            `json:"-"` // Never expose in JSON
	AllowedIPs          []net.IPNet       `json:"allowed_ips"`
	Endpoint            *net.UDPAddr      `json:"endpoint,omitempty"`
	PersistentKeepalive int               `json:"persistent_keepalive,omitempty"`
	Status              PeerStatus        `json:"status"`
	LastHandshake       time.Time         `json:"last_handshake,omitempty"`
	TransferRX          uint64            `json:"transfer_rx"`
	TransferTX          uint64            `json:"transfer_tx"`
	LatestActivityTime  time.Time         `json:"latest_activity,omitempty"`
	DNS                 []net.IP          `json:"dns,omitempty"`
	MTU                 int               `json:"mtu,omitempty"`
	Metadata            map[string]string `json:"metadata,omitempty"`
	CreatedAt           time.Time         `json:"created_at"`
	UpdatedAt           time.Time         `json:"updated_at"`
	ExpiresAt           *time.Time        `json:"expires_at,omitempty"`

	// AmneziaWG per-peer override of Jc/Jmin/Jmax. Nil when the peer
	// inherits its parent interface's obfuscation config unchanged.
	// Only meaningful when the parent interface has obfuscation enabled;
	// for vanilla-WG interfaces this stays nil. Per AWG spec only these
	// three fields may legitimately differ per peer — the rendering
	// layer ignores any other field that might end up here.
	ObfuscationOverrides *AWGPeerObfuscationOverrides `json:"obfuscation_overrides,omitempty"`
}

// NewPeer creates a new VPN peer
func NewPeer(interfaceID, name, publicKey string, allowedIPs []net.IPNet) (*Peer, error) {
	if interfaceID == "" {
		return nil, fmt.Errorf("interface ID cannot be empty")
	}

	if name == "" {
		return nil, fmt.Errorf("peer name cannot be empty")
	}

	if publicKey == "" {
		return nil, fmt.Errorf("public key cannot be empty")
	}

	if len(allowedIPs) == 0 {
		return nil, fmt.Errorf("at least one allowed IP must be specified")
	}

	now := time.Now().UTC()
	return &Peer{
		ID:          generatePeerID(interfaceID, publicKey),
		InterfaceID: interfaceID,
		Name:        name,
		PublicKey:   publicKey,
		AllowedIPs:  allowedIPs,
		Status:      PeerStatusInactive,
		TransferRX:  0,
		TransferTX:  0,
		Metadata:    make(map[string]string),
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// SetEndpoint sets the peer's endpoint
func (p *Peer) SetEndpoint(endpoint *net.UDPAddr) {
	p.Endpoint = endpoint
	p.UpdatedAt = time.Now().UTC()
}

// SetPresharedKey sets the peer's preshared key
func (p *Peer) SetPresharedKey(psk string) {
	p.PresharedKey = psk
	p.UpdatedAt = time.Now().UTC()
}

// SetKeepalive sets the persistent keepalive interval
func (p *Peer) SetKeepalive(seconds int) error {
	if seconds < 0 {
		return fmt.Errorf("keepalive cannot be negative")
	}
	p.PersistentKeepalive = seconds
	p.UpdatedAt = time.Now().UTC()
	return nil
}

// UpdateHandshake updates the last handshake time
func (p *Peer) UpdateHandshake(handshakeTime time.Time) {
	p.LastHandshake = handshakeTime
	p.LatestActivityTime = handshakeTime
	if time.Since(handshakeTime) < 3*time.Minute {
		p.Status = PeerStatusActive
	} else {
		p.Status = PeerStatusInactive
	}
	p.UpdatedAt = time.Now().UTC()
}

// UpdateTransferStats updates the transfer statistics
func (p *Peer) UpdateTransferStats(rx, tx uint64) {
	p.TransferRX = rx
	p.TransferTX = tx
	p.LatestActivityTime = time.Now().UTC()
	p.UpdatedAt = p.LatestActivityTime
}

// IsActive returns true if the peer is considered active
func (p *Peer) IsActive() bool {
	if p.Status == PeerStatusDisabled {
		return false
	}

	// Consider peer active if last handshake was within 3 minutes
	if !p.LastHandshake.IsZero() && time.Since(p.LastHandshake) < 3*time.Minute {
		return true
	}

	return p.Status == PeerStatusActive
}

// IsExpired returns true if the peer has expired
func (p *Peer) IsExpired() bool {
	if p.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*p.ExpiresAt)
}

// Enable enables the peer
func (p *Peer) Enable() error {
	if p.IsExpired() {
		return fmt.Errorf("cannot enable expired peer")
	}

	if p.Status != PeerStatusDisabled {
		return fmt.Errorf("peer is not disabled")
	}

	p.Status = PeerStatusInactive
	p.UpdatedAt = time.Now().UTC()
	return nil
}

// Disable disables the peer
func (p *Peer) Disable() {
	p.Status = PeerStatusDisabled
	p.UpdatedAt = time.Now().UTC()
}

// SetExpiration sets the expiration time for the peer
func (p *Peer) SetExpiration(expiresAt time.Time) error {
	if expiresAt.Before(time.Now()) {
		return fmt.Errorf("expiration time cannot be in the past")
	}

	p.ExpiresAt = &expiresAt
	p.UpdatedAt = time.Now().UTC()
	return nil
}

// ClearExpiration removes the expiration time
func (p *Peer) ClearExpiration() {
	p.ExpiresAt = nil
	p.UpdatedAt = time.Now().UTC()
}

// AddAllowedIP adds an allowed IP to the peer
func (p *Peer) AddAllowedIP(ip net.IPNet) error {
	// Check for duplicates
	for _, existing := range p.AllowedIPs {
		if existing.String() == ip.String() {
			return fmt.Errorf("IP %s already allowed", ip.String())
		}
	}

	p.AllowedIPs = append(p.AllowedIPs, ip)
	p.UpdatedAt = time.Now().UTC()
	return nil
}

// RemoveAllowedIP removes an allowed IP from the peer
func (p *Peer) RemoveAllowedIP(ip net.IPNet) error {
	if len(p.AllowedIPs) <= 1 {
		return fmt.Errorf("cannot remove last allowed IP")
	}

	for i, existing := range p.AllowedIPs {
		if existing.String() == ip.String() {
			p.AllowedIPs = append(p.AllowedIPs[:i], p.AllowedIPs[i+1:]...)
			p.UpdatedAt = time.Now().UTC()
			return nil
		}
	}

	return fmt.Errorf("IP %s not found in allowed IPs", ip.String())
}

// SetMetadata sets a metadata key-value pair
func (p *Peer) SetMetadata(key, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}
	p.Metadata[key] = value
	p.UpdatedAt = time.Now().UTC()
}

// GetMetadata gets a metadata value by key
func (p *Peer) GetMetadata(key string) (string, bool) {
	if p.Metadata == nil {
		return "", false
	}
	value, exists := p.Metadata[key]
	return value, exists
}

// ToWireGuardConfig generates WireGuard configuration for the peer
func (p *Peer) ToWireGuardConfig() string {
	var config strings.Builder

	config.WriteString("[Peer]\n")
	config.WriteString(fmt.Sprintf("PublicKey = %s\n", p.PublicKey))

	if p.PresharedKey != "" {
		config.WriteString(fmt.Sprintf("PresharedKey = %s\n", p.PresharedKey))
	}

	if len(p.AllowedIPs) > 0 {
		var ips []string
		for _, ip := range p.AllowedIPs {
			ips = append(ips, ip.String())
		}
		config.WriteString(fmt.Sprintf("AllowedIPs = %s\n", strings.Join(ips, ", ")))
	}

	if p.Endpoint != nil {
		config.WriteString(fmt.Sprintf("Endpoint = %s\n", p.Endpoint.String()))
	}

	if p.PersistentKeepalive > 0 {
		config.WriteString(fmt.Sprintf("PersistentKeepalive = %d\n", p.PersistentKeepalive))
	}

	return config.String()
}

// generatePeerID generates a unique ID for the peer
func generatePeerID(interfaceID, publicKey string) string {
	// Use first 8 chars of public key for uniqueness
	keyPrefix := publicKey
	if len(keyPrefix) > 8 {
		keyPrefix = keyPrefix[:8]
	}

	timestamp := time.Now().UnixNano()
	return fmt.Sprintf("peer-%s-%s-%d", interfaceID, keyPrefix, timestamp)
}

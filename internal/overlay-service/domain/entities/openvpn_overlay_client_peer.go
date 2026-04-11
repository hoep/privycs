package entities

import (
	"fmt"
	"net"
	"time"

	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// OpenVPNOverlayClientPeer represents a connected client to an overlay client interface
type OpenVPNOverlayClientPeer struct {
	ID                int
	ClientInterfaceID int

	// Client Identification
	CommonName    string
	CertificateID *int // References openvpn_certificates

	// Assigned IP
	AssignedIP *string

	// Client-specific Routing (overrides interface default)
	RoutingPolicy   *value_objects.RoutingPolicy
	RoutingExitID   *int    // Can reference WG or OVPN exit
	RoutingExitType *string // "wireguard" or "openvpn"

	// Client Geo (for geo-routing)
	LastSeenIP        *net.IP
	ClientCountryCode *string
	ClientCity        *string
	ClientLatitude    *float64
	ClientLongitude   *float64
	ClientRTTMs       *float64

	// Connection Status
	IsConnected   bool
	ConnectedAt   *time.Time
	LastSeenAt    *time.Time
	BytesReceived int64
	BytesSent     int64

	// OpenVPN management interface IDs
	OpenVPNClientID *int
	OpenVPNPeerID   *int

	// Audit
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewOpenVPNOverlayClientPeer creates a new client peer with validation
func NewOpenVPNOverlayClientPeer(
	clientInterfaceID int,
	commonName string,
) (*OpenVPNOverlayClientPeer, error) {
	if clientInterfaceID <= 0 {
		return nil, fmt.Errorf("client_interface_id required")
	}
	if commonName == "" {
		return nil, fmt.Errorf("common_name required")
	}

	now := time.Now()
	peer := &OpenVPNOverlayClientPeer{
		ClientInterfaceID: clientInterfaceID,
		CommonName:        commonName,
		IsConnected:       false,
		BytesReceived:     0,
		BytesSent:         0,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	return peer, nil
}

// Validate performs comprehensive validation
func (p *OpenVPNOverlayClientPeer) Validate() error {
	if p.ClientInterfaceID <= 0 {
		return fmt.Errorf("client_interface_id required")
	}
	if p.CommonName == "" {
		return fmt.Errorf("common_name required")
	}
	if p.RoutingPolicy != nil {
		if err := p.RoutingPolicy.Validate(); err != nil {
			return err
		}
	}
	if p.RoutingExitType != nil {
		validTypes := map[string]bool{"wireguard": true, "openvpn": true}
		if !validTypes[*p.RoutingExitType] {
			return fmt.Errorf("invalid routing_exit_type: must be wireguard or openvpn")
		}
	}
	if p.ClientCountryCode != nil && !countryCodePattern.MatchString(*p.ClientCountryCode) {
		return fmt.Errorf("invalid client_country_code: must be 2 uppercase letters")
	}
	return nil
}

// SetAssignedIP sets the IP assigned to this client
func (p *OpenVPNOverlayClientPeer) SetAssignedIP(ip string) error {
	if ip == "" {
		p.AssignedIP = nil
		p.UpdatedAt = time.Now()
		return nil
	}
	if net.ParseIP(ip) == nil {
		return fmt.Errorf("invalid IP address")
	}
	p.AssignedIP = &ip
	p.UpdatedAt = time.Now()
	return nil
}

// SetCertificateID sets the certificate reference
func (p *OpenVPNOverlayClientPeer) SetCertificateID(certID int) {
	p.CertificateID = &certID
	p.UpdatedAt = time.Now()
}

// SetRoutingOverride sets client-specific routing override
func (p *OpenVPNOverlayClientPeer) SetRoutingOverride(policy value_objects.RoutingPolicy, exitID *int, exitType *string) error {
	if err := policy.Validate(); err != nil {
		return err
	}
	if exitType != nil {
		validTypes := map[string]bool{"wireguard": true, "openvpn": true}
		if !validTypes[*exitType] {
			return fmt.Errorf("invalid exit_type: must be wireguard or openvpn")
		}
	}

	p.RoutingPolicy = &policy
	p.RoutingExitID = exitID
	p.RoutingExitType = exitType
	p.UpdatedAt = time.Now()
	return nil
}

// ClearRoutingOverride removes client-specific routing
func (p *OpenVPNOverlayClientPeer) ClearRoutingOverride() {
	p.RoutingPolicy = nil
	p.RoutingExitID = nil
	p.RoutingExitType = nil
	p.UpdatedAt = time.Now()
}

// HasRoutingOverride checks if peer has custom routing
func (p *OpenVPNOverlayClientPeer) HasRoutingOverride() bool {
	return p.RoutingPolicy != nil
}

// SetClientGeo sets the client's geographic location
func (p *OpenVPNOverlayClientPeer) SetClientGeo(countryCode, city string, lat, lon float64) error {
	if countryCode != "" {
		if !countryCodePattern.MatchString(countryCode) {
			return fmt.Errorf("invalid country_code format")
		}
		p.ClientCountryCode = &countryCode
	}
	if city != "" {
		p.ClientCity = &city
	}
	if lat != 0 || lon != 0 {
		p.ClientLatitude = &lat
		p.ClientLongitude = &lon
	}
	p.UpdatedAt = time.Now()
	return nil
}

// SetLastSeenIP updates the last seen IP and potentially geo data
func (p *OpenVPNOverlayClientPeer) SetLastSeenIP(ip net.IP) {
	p.LastSeenIP = &ip
	now := time.Now()
	p.LastSeenAt = &now
	p.UpdatedAt = now
}

// SetClientRTT sets the measured round-trip time to client
func (p *OpenVPNOverlayClientPeer) SetClientRTT(rttMs float64) {
	p.ClientRTTMs = &rttMs
	p.UpdatedAt = time.Now()
}

// Connect marks the peer as connected
func (p *OpenVPNOverlayClientPeer) Connect(realIP net.IP, assignedIP string) error {
	if assignedIP != "" {
		if err := p.SetAssignedIP(assignedIP); err != nil {
			return err
		}
	}

	p.IsConnected = true
	now := time.Now()
	p.ConnectedAt = &now
	p.LastSeenAt = &now
	if realIP != nil {
		p.LastSeenIP = &realIP
	}
	p.UpdatedAt = now
	return nil
}

// Disconnect marks the peer as disconnected
func (p *OpenVPNOverlayClientPeer) Disconnect() {
	p.IsConnected = false
	now := time.Now()
	p.LastSeenAt = &now
	p.UpdatedAt = now
}

// UpdateTrafficStats updates traffic counters
func (p *OpenVPNOverlayClientPeer) UpdateTrafficStats(bytesRx, bytesTx int64) {
	p.BytesReceived = bytesRx
	p.BytesSent = bytesTx
	now := time.Now()
	p.LastSeenAt = &now
	p.UpdatedAt = now
}

// SetOpenVPNIDs sets the OpenVPN management interface IDs
func (p *OpenVPNOverlayClientPeer) SetOpenVPNIDs(clientID, peerID *int) {
	p.OpenVPNClientID = clientID
	p.OpenVPNPeerID = peerID
	p.UpdatedAt = time.Now()
}

// GetConnectionDuration returns how long the peer has been connected
func (p *OpenVPNOverlayClientPeer) GetConnectionDuration() time.Duration {
	if !p.IsConnected || p.ConnectedAt == nil {
		return 0
	}
	return time.Since(*p.ConnectedAt)
}

// IsActive checks if peer is actively connected
func (p *OpenVPNOverlayClientPeer) IsActive() bool {
	return p.IsConnected
}

// NeedsGeoUpdate checks if geo data should be updated
func (p *OpenVPNOverlayClientPeer) NeedsGeoUpdate() bool {
	// Needs update if connected but no geo data
	if !p.IsConnected {
		return false
	}
	if p.LastSeenIP == nil {
		return false
	}
	return p.ClientCountryCode == nil
}

package entities

import (
	"fmt"
	"net"
	"regexp"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// OverlayProvider represents a complete WireGuard routing interface for egress traffic
// through VPN providers. Each provider is a full interface configuration (not just a peer).
type OverlayProvider struct {
	ID uuid.UUID

	// Provider Information
	ProviderName string
	CountryCode  *string
	City         *string

	// Interface Configuration (our client config to connect TO provider)
	InterfaceName    string   // "wg-mullvad-de", "wg-nordvpn-us"
	ClientPrivateKey string   // OUR private key for auth with provider
	ClientAddress    string   // IP provider assigns us (10.70.23.254/32)
	ClientDNS        []string // Provider's DNS servers
	MTU              int      // Interface MTU

	// Peer Configuration (the provider's peer config)
	PeerPublicKey           string   // Provider's public key
	PeerEndpoint            string   // Provider's endpoint (146.70.116.98:51820)
	PeerPresharedKey        *string  // Optional preshared key
	PeerAllowedIPs          []string // Routing CIDRs (typically ["0.0.0.0/0", "::/0"])
	PeerPersistentKeepalive int      // Keepalive interval

	// Import Source
	ConfigSource *string

	// Health Metrics
	LatencyMs       *int
	LastHealthCheck *time.Time
	HealthStatus    value_objects.HealthStatus

	// Metadata
	ImportedBy *string

	// Timestamps
	CreatedAt time.Time
	UpdatedAt time.Time
}

// countryCodePattern matches ISO 3166-1 alpha-2 country codes
var countryCodePattern = regexp.MustCompile(`^[A-Z]{2}$`)

// interfaceNamePattern matches valid WireGuard interface names
var interfaceNamePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,15}$`)

// NewOverlayProvider creates a new routing interface provider with validation
func NewOverlayProvider(
	providerName string,
	interfaceName string,
	clientPrivateKey string,
	clientAddress string,
	peerPublicKey string,
	peerEndpoint string,
) (*OverlayProvider, error) {
	if providerName == "" {
		return nil, fmt.Errorf("provider_name required")
	}
	if interfaceName == "" {
		return nil, fmt.Errorf("interface_name required")
	}
	if !interfaceNamePattern.MatchString(interfaceName) {
		return nil, fmt.Errorf("invalid interface_name format")
	}
	if err := ValidateWireGuardKey(clientPrivateKey); err != nil {
		return nil, fmt.Errorf("invalid client_private_key: %w", err)
	}
	if err := validateIPAddress(clientAddress); err != nil {
		return nil, fmt.Errorf("invalid client_address: %w", err)
	}
	if err := ValidateWireGuardKey(peerPublicKey); err != nil {
		return nil, fmt.Errorf("invalid peer_public_key: %w", err)
	}
	if peerEndpoint == "" {
		return nil, fmt.Errorf("peer_endpoint required")
	}

	provider := &OverlayProvider{
		ID:                      uuid.New(),
		ProviderName:            providerName,
		InterfaceName:           interfaceName,
		ClientPrivateKey:        clientPrivateKey,
		ClientAddress:           clientAddress,
		ClientDNS:               []string{},
		MTU:                     1420,
		PeerPublicKey:           peerPublicKey,
		PeerEndpoint:            peerEndpoint,
		PeerAllowedIPs:          []string{"0.0.0.0/0", "::/0"},
		PeerPersistentKeepalive: 25,
		HealthStatus:            value_objects.Unknown,
		CreatedAt:               time.Now(),
		UpdatedAt:               time.Now(),
	}

	return provider, nil
}

// Validate performs comprehensive validation
func (p *OverlayProvider) Validate() error {
	if p.ProviderName == "" {
		return fmt.Errorf("provider_name required")
	}
	if p.InterfaceName == "" {
		return fmt.Errorf("interface_name required")
	}
	if !interfaceNamePattern.MatchString(p.InterfaceName) {
		return fmt.Errorf("invalid interface_name format")
	}
	if err := ValidateWireGuardKey(p.ClientPrivateKey); err != nil {
		return fmt.Errorf("invalid client_private_key: %w", err)
	}
	if err := validateIPAddress(p.ClientAddress); err != nil {
		return fmt.Errorf("invalid client_address: %w", err)
	}
	if err := ValidateWireGuardKey(p.PeerPublicKey); err != nil {
		return fmt.Errorf("invalid peer_public_key: %w", err)
	}
	if p.PeerPresharedKey != nil {
		if err := ValidateWireGuardKey(*p.PeerPresharedKey); err != nil {
			return fmt.Errorf("invalid peer_preshared_key: %w", err)
		}
	}
	if p.PeerEndpoint == "" {
		return fmt.Errorf("peer_endpoint required")
	}
	if p.CountryCode != nil {
		if !countryCodePattern.MatchString(*p.CountryCode) {
			return fmt.Errorf("invalid country_code: must be 2 uppercase letters")
		}
	}
	if p.PeerPersistentKeepalive < 0 || p.PeerPersistentKeepalive > 65535 {
		return fmt.Errorf("invalid peer_persistent_keepalive: 0-65535")
	}
	if p.MTU < 576 || p.MTU > 9000 {
		return fmt.Errorf("invalid mtu: 576-9000")
	}
	if err := p.HealthStatus.Validate(); err != nil {
		return err
	}
	return nil
}

// SetCountryAndCity sets geographic location
func (p *OverlayProvider) SetCountryAndCity(countryCode, city string) error {
	if countryCode != "" {
		if !countryCodePattern.MatchString(countryCode) {
			return fmt.Errorf("invalid country_code format")
		}
		p.CountryCode = &countryCode
	}
	if city != "" {
		p.City = &city
	}
	p.UpdatedAt = time.Now()
	return nil
}

// SetClientDNS sets DNS servers from provider
func (p *OverlayProvider) SetClientDNS(dnsServers []string) {
	p.ClientDNS = dnsServers
	p.UpdatedAt = time.Now()
}

// SetPeerPresharedKey sets optional preshared key
func (p *OverlayProvider) SetPeerPresharedKey(key string) error {
	if err := ValidateWireGuardKey(key); err != nil {
		return fmt.Errorf("invalid preshared_key: %w", err)
	}
	p.PeerPresharedKey = &key
	p.UpdatedAt = time.Now()
	return nil
}

// SetPeerAllowedIPs sets routing CIDRs
func (p *OverlayProvider) SetPeerAllowedIPs(allowedIPs []string) error {
	for _, ip := range allowedIPs {
		if err := validateIPAddress(ip); err != nil {
			return fmt.Errorf("invalid allowed_ip %s: %w", ip, err)
		}
	}
	p.PeerAllowedIPs = allowedIPs
	p.UpdatedAt = time.Now()
	return nil
}

// IsHealthy checks if provider is in healthy state
func (p *OverlayProvider) IsHealthy() bool {
	return p.HealthStatus == value_objects.Healthy
}

// ShouldCheckHealth determines if health check is needed
func (p *OverlayProvider) ShouldCheckHealth(intervalMinutes int) bool {
	if p.LastHealthCheck == nil {
		return true
	}
	elapsed := time.Since(*p.LastHealthCheck)
	return elapsed.Minutes() >= float64(intervalMinutes)
}

// UpdateHealthMetrics updates health status and latency
func (p *OverlayProvider) UpdateHealthMetrics(
	latency int,
	status value_objects.HealthStatus,
) {
	p.LatencyMs = &latency
	p.HealthStatus = status
	now := time.Now()
	p.LastHealthCheck = &now
	p.UpdatedAt = now
}

// ValidateWireGuardKey validates a WireGuard base64 key (44 characters)
func ValidateWireGuardKey(key string) error {
	if len(key) != 44 {
		return fmt.Errorf("invalid key length: expected 44, got %d", len(key))
	}

	// WireGuard keys: 43 chars + '=' OR 42 chars + '=='
	keyPattern := regexp.MustCompile(`^[A-Za-z0-9+/]{43}=$|^[A-Za-z0-9+/]{42}==$`)
	if !keyPattern.MatchString(key) {
		return fmt.Errorf("invalid base64 key format")
	}

	return nil
}

// validateIPAddress validates IP with optional CIDR notation
func validateIPAddress(ipAddr string) error {
	if ipAddr == "" {
		return fmt.Errorf("IP address is empty")
	}

	// Check if CIDR notation
	_, _, err := net.ParseCIDR(ipAddr)
	if err == nil {
		return nil // Valid CIDR
	}

	// Check plain IP
	if ip := net.ParseIP(ipAddr); ip != nil {
		return nil // Valid IP
	}

	return fmt.Errorf("invalid IP address format")
}

package entities

import (
	"fmt"
	"regexp"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// OverlayProvider represents an external VPN provider endpoint configuration
type OverlayProvider struct {
	ID          uuid.UUID
	InterfaceID int

	// Provider Information
	ProviderName string
	CountryCode  *string
	City         *string

	// WireGuard Configuration
	Endpoint           string
	PublicKey          string
	PresharedKey       *string
	AllowedIPs         string
	PersistentKeepalive int

	// Import Source
	ConfigSource *string

	// Status
	IsActive bool
	Enabled  bool

	// Health Metrics
	LatencyMs       *int
	LastHealthCheck *time.Time
	HealthStatus    value_objects.HealthStatus

	// Timestamps
	CreatedAt time.Time
	UpdatedAt time.Time
}

// countryCodePattern matches ISO 3166-1 alpha-2 country codes
var countryCodePattern = regexp.MustCompile(`^[A-Z]{2}$`)

// NewOverlayProvider creates a new overlay provider entity with validation
func NewOverlayProvider(
	interfaceID int,
	providerName string,
	endpoint string,
	publicKey string,
) (*OverlayProvider, error) {
	if interfaceID <= 0 {
		return nil, fmt.Errorf("invalid interface_id: must be positive")
	}
	if providerName == "" {
		return nil, fmt.Errorf("provider_name is required")
	}
	if endpoint == "" {
		return nil, fmt.Errorf("endpoint is required")
	}
	if err := ValidateWireGuardKey(publicKey); err != nil {
		return nil, fmt.Errorf("invalid public_key: %w", err)
	}

	provider := &OverlayProvider{
		ID:                  uuid.New(),
		InterfaceID:         interfaceID,
		ProviderName:        providerName,
		Endpoint:            endpoint,
		PublicKey:           publicKey,
		AllowedIPs:          "0.0.0.0/0, ::/0",
		PersistentKeepalive: 25,
		IsActive:            false,
		Enabled:             true,
		HealthStatus:        value_objects.Unknown,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}

	return provider, nil
}

// Validate performs comprehensive validation of the provider entity
func (p *OverlayProvider) Validate() error {
	if p.InterfaceID <= 0 {
		return fmt.Errorf("invalid interface_id")
	}
	if p.ProviderName == "" {
		return fmt.Errorf("provider_name is required")
	}
	if p.Endpoint == "" {
		return fmt.Errorf("endpoint is required")
	}
	if err := ValidateWireGuardKey(p.PublicKey); err != nil {
		return fmt.Errorf("invalid public_key: %w", err)
	}
	if p.PresharedKey != nil {
		if err := ValidateWireGuardKey(*p.PresharedKey); err != nil {
			return fmt.Errorf("invalid preshared_key: %w", err)
		}
	}
	if p.CountryCode != nil {
		if !countryCodePattern.MatchString(*p.CountryCode) {
			return fmt.Errorf("invalid country_code: must be 2 uppercase letters")
		}
	}
	if p.PersistentKeepalive < 0 || p.PersistentKeepalive > 65535 {
		return fmt.Errorf("invalid persistent_keepalive: must be 0-65535")
	}
	if err := p.HealthStatus.Validate(); err != nil {
		return err
	}
	return nil
}

// IsHealthy checks if provider is in healthy state
func (p *OverlayProvider) IsHealthy() bool {
	return p.HealthStatus == value_objects.Healthy
}

// IsOperational checks if provider can be used for routing
func (p *OverlayProvider) IsOperational() bool {
	return p.Enabled && p.HealthStatus.IsOperational()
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

// Activate marks this provider as active
func (p *OverlayProvider) Activate() {
	p.IsActive = true
	p.UpdatedAt = time.Now()
}

// Deactivate marks this provider as inactive
func (p *OverlayProvider) Deactivate() {
	p.IsActive = false
	p.UpdatedAt = time.Now()
}

// Enable marks this provider as enabled
func (p *OverlayProvider) Enable() {
	p.Enabled = true
	p.UpdatedAt = time.Now()
}

// Disable marks this provider as disabled
func (p *OverlayProvider) Disable() {
	p.Enabled = false
	p.UpdatedAt = time.Now()
}

// ValidateWireGuardKey validates a WireGuard base64 key (44 characters)
func ValidateWireGuardKey(key string) error {
	if len(key) != 44 {
		return fmt.Errorf("invalid key length: expected 44, got %d", len(key))
	}

	keyPattern := regexp.MustCompile(`^[A-Za-z0-9+/]{42}[AEIMQUYcgkosw048]==$`)
	if !keyPattern.MatchString(key) {
		return fmt.Errorf("invalid base64 key format")
	}

	return nil
}

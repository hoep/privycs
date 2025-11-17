package entities

import (
	"fmt"
	"regexp"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// RoutingPolicy defines the provider selection strategy for an overlay interface
type RoutingPolicy struct {
	ID          uuid.UUID
	InterfaceID int

	// Selection Strategy
	SelectionStrategy value_objects.SelectionStrategy

	// Country Preferences (for country_preference strategy)
	PreferredCountries []string
	ExcludeCountries   []string

	// Rotation Settings (for round_robin/random strategies)
	EnableRotation          bool
	RotationIntervalMinutes int
	LastRotation            *time.Time

	// Fallback Configuration
	FallbackProviderID *uuid.UUID
	FallbackEnabled    bool

	// Latency Thresholds (for lowest_latency strategy)
	MaxAcceptableLatencyMs      int
	LatencyCheckIntervalMinutes int

	// Timestamps
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewRoutingPolicy creates a new routing policy with validation
func NewRoutingPolicy(
	interfaceID int,
	strategy value_objects.SelectionStrategy,
) (*RoutingPolicy, error) {
	if interfaceID <= 0 {
		return nil, fmt.Errorf("invalid interface_id: must be positive")
	}
	if err := strategy.Validate(); err != nil {
		return nil, err
	}

	policy := &RoutingPolicy{
		ID:                          uuid.New(),
		InterfaceID:                 interfaceID,
		SelectionStrategy:           strategy,
		EnableRotation:              false,
		RotationIntervalMinutes:     60,
		FallbackEnabled:             true,
		MaxAcceptableLatencyMs:      300,
		LatencyCheckIntervalMinutes: 5,
		CreatedAt:                   time.Now(),
		UpdatedAt:                   time.Now(),
	}

	return policy, nil
}

// Validate performs comprehensive validation of the routing policy
func (rp *RoutingPolicy) Validate() error {
	if rp.InterfaceID <= 0 {
		return fmt.Errorf("invalid interface_id")
	}
	if err := rp.SelectionStrategy.Validate(); err != nil {
		return err
	}
	if rp.RotationIntervalMinutes < 1 {
		return fmt.Errorf("rotation_interval_minutes must be >= 1")
	}
	if rp.MaxAcceptableLatencyMs <= 0 {
		return fmt.Errorf("max_acceptable_latency_ms must be > 0")
	}
	if rp.LatencyCheckIntervalMinutes < 1 {
		return fmt.Errorf("latency_check_interval_minutes must be >= 1")
	}

	// Validate country codes
	for _, code := range rp.PreferredCountries {
		if err := validateCountryCode(code); err != nil {
			return fmt.Errorf("invalid preferred_country: %w", err)
		}
	}
	for _, code := range rp.ExcludeCountries {
		if err := validateCountryCode(code); err != nil {
			return fmt.Errorf("invalid exclude_country: %w", err)
		}
	}

	return nil
}

// ShouldRotate determines if automatic rotation should occur
func (rp *RoutingPolicy) ShouldRotate() bool {
	if !rp.EnableRotation {
		return false
	}
	if rp.LastRotation == nil {
		return true
	}
	elapsed := time.Since(*rp.LastRotation)
	return elapsed.Minutes() >= float64(rp.RotationIntervalMinutes)
}

// GetNextRotationTime calculates when next rotation should occur
func (rp *RoutingPolicy) GetNextRotationTime() *time.Time {
	if !rp.EnableRotation || rp.LastRotation == nil {
		return nil
	}
	nextRotation := rp.LastRotation.Add(time.Duration(rp.RotationIntervalMinutes) * time.Minute)
	return &nextRotation
}

// MarkRotated updates the last rotation timestamp
func (rp *RoutingPolicy) MarkRotated() {
	now := time.Now()
	rp.LastRotation = &now
	rp.UpdatedAt = now
}

// SetStrategy updates the selection strategy with validation
func (rp *RoutingPolicy) SetStrategy(strategy value_objects.SelectionStrategy) error {
	if err := strategy.Validate(); err != nil {
		return err
	}
	rp.SelectionStrategy = strategy
	rp.UpdatedAt = time.Now()
	return nil
}

// SetPreferredCountries updates preferred countries with validation
func (rp *RoutingPolicy) SetPreferredCountries(countries []string) error {
	for _, code := range countries {
		if err := validateCountryCode(code); err != nil {
			return err
		}
	}
	rp.PreferredCountries = countries
	rp.UpdatedAt = time.Now()
	return nil
}

// SetExcludeCountries updates excluded countries with validation
func (rp *RoutingPolicy) SetExcludeCountries(countries []string) error {
	for _, code := range countries {
		if err := validateCountryCode(code); err != nil {
			return err
		}
	}
	rp.ExcludeCountries = countries
	rp.UpdatedAt = time.Now()
	return nil
}

// validateCountryCode validates ISO 3166-1 alpha-2 country codes
func validateCountryCode(code string) error {
	pattern := regexp.MustCompile(`^[A-Z]{2}$`)
	if !pattern.MatchString(code) {
		return fmt.Errorf("invalid country code: %s (must be 2 uppercase letters)", code)
	}
	return nil
}

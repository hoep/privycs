package value_objects

import "fmt"

// SelectionStrategy defines the provider selection algorithm
type SelectionStrategy string

const (
	// Manual - User explicitly selects which provider to use
	Manual SelectionStrategy = "manual"

	// LowestLatency - Select provider with lowest measured latency
	LowestLatency SelectionStrategy = "lowest_latency"

	// CountryPreference - Select based on preferred countries list
	CountryPreference SelectionStrategy = "country_preference"

	// RoundRobin - Rotate through all healthy providers sequentially
	RoundRobin SelectionStrategy = "round_robin"

	// Random - Select random healthy provider
	Random SelectionStrategy = "random"
)

// AllSelectionStrategies returns all valid selection strategies
func AllSelectionStrategies() []SelectionStrategy {
	return []SelectionStrategy{
		Manual,
		LowestLatency,
		CountryPreference,
		RoundRobin,
		Random,
	}
}

// IsValid validates the selection strategy value
func (s SelectionStrategy) IsValid() bool {
	switch s {
	case Manual, LowestLatency, CountryPreference, RoundRobin, Random:
		return true
	default:
		return false
	}
}

// String returns the string representation of the selection strategy
func (s SelectionStrategy) String() string {
	return string(s)
}

// Validate returns an error if the strategy is invalid
func (s SelectionStrategy) Validate() error {
	if !s.IsValid() {
		return fmt.Errorf("invalid selection strategy: %s", s)
	}
	return nil
}

// RequiresCountryPreferences checks if strategy needs country configuration
func (s SelectionStrategy) RequiresCountryPreferences() bool {
	return s == CountryPreference
}

// SupportsRotation checks if strategy supports automatic rotation
func (s SelectionStrategy) SupportsRotation() bool {
	return s == RoundRobin || s == Random
}

// RequiresLatencyMetrics checks if strategy needs latency measurements
func (s SelectionStrategy) RequiresLatencyMetrics() bool {
	return s == LowestLatency
}

package value_objects

import "fmt"

// RoutingPolicy defines the exit selection policy for overlay clients
type RoutingPolicy string

const (
	// ManualPolicy - User explicitly selects exit point
	ManualPolicy RoutingPolicy = "manual"

	// GeoPolicy - Select exit based on geographic proximity to client
	GeoPolicy RoutingPolicy = "geo_nearest"

	// LowestLatencyPolicy - Select exit with lowest measured latency
	LowestLatencyPolicy RoutingPolicy = "lowest_latency"

	// RoundRobinPolicy - Rotate through exits in region
	RoundRobinPolicy RoutingPolicy = "round_robin"
)

// AllRoutingPolicies returns all valid routing policies
func AllRoutingPolicies() []RoutingPolicy {
	return []RoutingPolicy{
		ManualPolicy,
		GeoPolicy,
		LowestLatencyPolicy,
		RoundRobinPolicy,
	}
}

// IsValid validates the routing policy value
func (r RoutingPolicy) IsValid() bool {
	switch r {
	case ManualPolicy, GeoPolicy, LowestLatencyPolicy, RoundRobinPolicy:
		return true
	default:
		return false
	}
}

// String returns the string representation
func (r RoutingPolicy) String() string {
	return string(r)
}

// Validate returns an error if invalid
func (r RoutingPolicy) Validate() error {
	if !r.IsValid() {
		return fmt.Errorf("invalid routing policy: %s", r)
	}
	return nil
}

// RequiresGeoData checks if policy needs client geo location
func (r RoutingPolicy) RequiresGeoData() bool {
	return r == GeoPolicy
}

// RequiresLatencyMetrics checks if policy needs latency measurements
func (r RoutingPolicy) RequiresLatencyMetrics() bool {
	return r == LowestLatencyPolicy
}

// RequiresManualSelection checks if policy needs manual exit selection
func (r RoutingPolicy) RequiresManualSelection() bool {
	return r == ManualPolicy
}

// SupportsAutoRotation checks if policy supports automatic rotation
func (r RoutingPolicy) SupportsAutoRotation() bool {
	return r == RoundRobinPolicy
}

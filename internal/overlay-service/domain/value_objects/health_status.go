package value_objects

import "fmt"

// HealthStatus defines the health state of an overlay provider
type HealthStatus string

const (
	// Healthy - Provider is responding normally with acceptable latency
	Healthy HealthStatus = "healthy"

	// Degraded - Provider is responding but with high latency or intermittent issues
	Degraded HealthStatus = "degraded"

	// Unreachable - Provider is not responding to health checks
	Unreachable HealthStatus = "unreachable"

	// Unknown - Health status has not been determined yet
	Unknown HealthStatus = "unknown"
)

// AllHealthStatuses returns all valid health status values
func AllHealthStatuses() []HealthStatus {
	return []HealthStatus{
		Healthy,
		Degraded,
		Unreachable,
		Unknown,
	}
}

// IsValid validates the health status value
func (h HealthStatus) IsValid() bool {
	switch h {
	case Healthy, Degraded, Unreachable, Unknown:
		return true
	default:
		return false
	}
}

// String returns the string representation of the health status
func (h HealthStatus) String() string {
	return string(h)
}

// Validate returns an error if the health status is invalid
func (h HealthStatus) Validate() error {
	if !h.IsValid() {
		return fmt.Errorf("invalid health status: %s", h)
	}
	return nil
}

// IsOperational checks if the provider is in a usable state
func (h HealthStatus) IsOperational() bool {
	return h == Healthy || h == Degraded
}

// IsFailure checks if the provider is in a failure state
func (h HealthStatus) IsFailure() bool {
	return h == Unreachable
}

// Priority returns numeric priority for selection (lower is better)
func (h HealthStatus) Priority() int {
	switch h {
	case Healthy:
		return 1
	case Degraded:
		return 2
	case Unknown:
		return 3
	case Unreachable:
		return 4
	default:
		return 5
	}
}

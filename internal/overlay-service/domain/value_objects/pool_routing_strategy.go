package value_objects

import "fmt"

// PoolRoutingStrategy defines how exits are selected within a pool
type PoolRoutingStrategy string

const (
	// PoolRoutingLowestLatency - Select the exit with lowest measured latency
	PoolRoutingLowestLatency PoolRoutingStrategy = "lowest_latency"

	// PoolRoutingRoundRobin - Rotate through exits in sequence
	PoolRoutingRoundRobin PoolRoutingStrategy = "round_robin"

	// PoolRoutingWeighted - Select based on configured weights
	PoolRoutingWeighted PoolRoutingStrategy = "weighted"

	// PoolRoutingRandom - Random selection from available exits
	PoolRoutingRandom PoolRoutingStrategy = "random"

	// PoolRoutingFailover - Use primary exit, failover to next on failure
	PoolRoutingFailover PoolRoutingStrategy = "failover"

	// PoolRoutingManual - Manual selection only, no automatic routing
	PoolRoutingManual PoolRoutingStrategy = "manual"
)

// Validate checks if the routing strategy is valid
func (prs PoolRoutingStrategy) Validate() error {
	switch prs {
	case PoolRoutingLowestLatency, PoolRoutingRoundRobin, PoolRoutingWeighted,
		PoolRoutingRandom, PoolRoutingFailover, PoolRoutingManual:
		return nil
	default:
		return fmt.Errorf("invalid pool_routing_strategy: %s", prs)
	}
}

// String returns the string representation
func (prs PoolRoutingStrategy) String() string {
	return string(prs)
}

// RequiresHealthChecks returns true if the strategy needs health monitoring
func (prs PoolRoutingStrategy) RequiresHealthChecks() bool {
	return prs == PoolRoutingLowestLatency || prs == PoolRoutingFailover
}

// SupportsWeights returns true if the strategy uses weight configuration
func (prs PoolRoutingStrategy) SupportsWeights() bool {
	return prs == PoolRoutingWeighted || prs == PoolRoutingRoundRobin
}

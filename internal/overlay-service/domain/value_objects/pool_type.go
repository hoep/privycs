package value_objects

import "fmt"

// PoolType defines how an exit pool is organized
type PoolType string

const (
	// PoolTypeRegional - Pool groups exits by geographic region (auto-populated by country codes)
	PoolTypeRegional PoolType = "regional"

	// PoolTypeCustom - Pool with manually assigned exits
	PoolTypeCustom PoolType = "custom"

	// PoolTypeProvider - Pool containing all exits from a single provider interface
	PoolTypeProvider PoolType = "provider"

	// PoolTypeGlobal - Pool containing exits from all available sources
	PoolTypeGlobal PoolType = "global"
)

// Validate checks if the pool type is valid
func (pt PoolType) Validate() error {
	switch pt {
	case PoolTypeRegional, PoolTypeCustom, PoolTypeProvider, PoolTypeGlobal:
		return nil
	default:
		return fmt.Errorf("invalid pool_type: %s (must be one of: regional, custom, provider, global)", pt)
	}
}

// String returns the string representation
func (pt PoolType) String() string {
	return string(pt)
}

// IsRegional returns true if this is a regional pool
func (pt PoolType) IsRegional() bool {
	return pt == PoolTypeRegional
}

// IsAutoPopulated returns true if the pool auto-populates based on criteria
func (pt PoolType) IsAutoPopulated() bool {
	return pt == PoolTypeRegional || pt == PoolTypeProvider || pt == PoolTypeGlobal
}

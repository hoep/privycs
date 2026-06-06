package repository

import "context"

// DBHealthRepository is the trivial liveness probe used by the connection-pool
// health checker -- a `SELECT 1` round-trip that proves the pool can execute a
// query (distinct from a raw PingContext, which only proves a connection).
type DBHealthRepository interface {
	// SelectOne runs `SELECT 1` and returns the scanned value (always 1 on a
	// healthy pool) or the execution error.
	SelectOne(ctx context.Context) (int, error)
}

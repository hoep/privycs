package repository

// ValidationError is a domain-specific validation error. Relocated verbatim
// from cmd/gateway/server_metrics.go in phase 3.12 (shared-type consolidation)
// so the relocated metric/latency repositories and their DTO validators share a
// single exported source. Only ever constructed and returned as an error (no
// cross-package type assertions), so the move is behaviour-neutral.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

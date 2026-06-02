package repository

import "context"

// WebAccessHealthRepository records web-access resource health-check history.
type WebAccessHealthRepository interface {
	// InsertHealthHistory appends a web_access_health_history row for a
	// resource.
	InsertHealthHistory(ctx context.Context, resourceID int, status string, responseMs int, errMsg string) error
}

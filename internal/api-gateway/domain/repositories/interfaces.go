package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
)

// RouteRepository defines the interface for route persistence with ULTRATHINK principles
type RouteRepository interface {
	// Create creates a new route
	Create(ctx context.Context, route *entities.Route) error

	// Get retrieves a route by ID
	Get(ctx context.Context, id entities.RouteID) (*entities.Route, error)

	// GetByPathAndMethod retrieves a route by path and method
	GetByPathAndMethod(ctx context.Context, path string, method entities.HTTPMethod) (*entities.Route, error)

	// List retrieves all routes with optional filtering
	List(ctx context.Context, filter RouteFilter) ([]*entities.Route, error)

	// Update updates an existing route
	Update(ctx context.Context, route *entities.Route) error

	// Delete deletes a route by ID
	Delete(ctx context.Context, id entities.RouteID) error

	// BulkCreate creates multiple routes in a transaction
	BulkCreate(ctx context.Context, routes []*entities.Route) error

	// BulkUpdate updates multiple routes in a transaction
	BulkUpdate(ctx context.Context, routes []*entities.Route) error

	// FindMatching finds routes that match the given path and method
	FindMatching(ctx context.Context, path string, method string) ([]*entities.Route, error)

	// Count returns the total number of routes
	Count(ctx context.Context, filter RouteFilter) (int64, error)
}

// RouteFilter represents filtering options for routes
type RouteFilter struct {
	Service    string
	IsPublic   *bool
	Method     entities.HTTPMethod
	PathPrefix string
	Tags       []string
	Limit      int
	Offset     int
	SortBy     string
	SortOrder  string
}

// RateLimitRepository defines the interface for rate limit persistence
type RateLimitRepository interface {
	// Get retrieves or creates a rate limit for the given key
	Get(ctx context.Context, key entities.RateLimitKey) (*entities.RateLimit, error)

	// Create creates a new rate limit
	Create(ctx context.Context, rateLimit *entities.RateLimit) error

	// Update updates an existing rate limit
	Update(ctx context.Context, rateLimit *entities.RateLimit) error

	// Delete removes a rate limit by key
	Delete(ctx context.Context, key entities.RateLimitKey) error

	// IncrementCounter increments the counter for a rate limit
	IncrementCounter(ctx context.Context, key entities.RateLimitKey, amount int64) error

	// ResetCounter resets the counter for a rate limit
	ResetCounter(ctx context.Context, key entities.RateLimitKey) error

	// CleanupExpired removes expired rate limits
	CleanupExpired(ctx context.Context, before time.Time) (int64, error)

	// GetStatus retrieves the current status of a rate limit
	GetStatus(ctx context.Context, key entities.RateLimitKey) (*entities.RateLimitStatus, error)

	// BulkGet retrieves multiple rate limits by keys
	BulkGet(ctx context.Context, keys []entities.RateLimitKey) (map[entities.RateLimitKey]*entities.RateLimit, error)
}

// TokenRepository defines the interface for token persistence with ULTRATHINK security
type TokenRepository interface {
	// Create stores a new token
	Create(ctx context.Context, token *entities.Token) error

	// Get retrieves a token by ID
	Get(ctx context.Context, id entities.TokenID) (*entities.Token, error)

	// GetByJWT retrieves a token by JWT string
	GetByJWT(ctx context.Context, jwt string) (*entities.Token, error)

	// GetByUser retrieves all tokens for a user
	GetByUser(ctx context.Context, userID string) ([]*entities.Token, error)

	// GetBySession retrieves all tokens for a session
	GetBySession(ctx context.Context, sessionID string) ([]*entities.Token, error)

	// Update updates an existing token
	Update(ctx context.Context, token *entities.Token) error

	// Revoke revokes a token with a reason
	Revoke(ctx context.Context, id entities.TokenID, reason string) error

	// RevokeByUser revokes all tokens for a user
	RevokeByUser(ctx context.Context, userID string, reason string) (int64, error)

	// RevokeBySession revokes all tokens for a session
	RevokeBySession(ctx context.Context, sessionID string, reason string) (int64, error)

	// Delete permanently removes a token
	Delete(ctx context.Context, id entities.TokenID) error

	// CleanupExpired removes expired and revoked tokens
	CleanupExpired(ctx context.Context, before time.Time) (int64, error)

	// RecordUsage updates the last used time and usage count
	RecordUsage(ctx context.Context, id entities.TokenID) error

	// ValidateNonce checks if a nonce has been used (replay attack prevention)
	ValidateNonce(ctx context.Context, nonce string) (bool, error)

	// StoreNonce stores a nonce with expiration
	StoreNonce(ctx context.Context, nonce string, expiry time.Time) error
}

// PolicyRepository defines the interface for policy persistence with Zero-Trust
type PolicyRepository interface {
	// Create creates a new policy
	Create(ctx context.Context, policy *entities.Policy) error

	// Get retrieves a policy by ID
	Get(ctx context.Context, id entities.PolicyID) (*entities.Policy, error)

	// GetByName retrieves a policy by name
	GetByName(ctx context.Context, name string) (*entities.Policy, error)

	// List retrieves all policies with optional filtering
	List(ctx context.Context, filter PolicyFilter) ([]*entities.Policy, error)

	// Update updates an existing policy
	Update(ctx context.Context, policy *entities.Policy) error

	// Delete deletes a policy by ID
	Delete(ctx context.Context, id entities.PolicyID) error

	// GetByType retrieves policies by type
	GetByType(ctx context.Context, policyType entities.PolicyType) ([]*entities.Policy, error)

	// GetEnabled retrieves all enabled policies
	GetEnabled(ctx context.Context) ([]*entities.Policy, error)

	// GetByPriority retrieves policies ordered by priority
	GetByPriority(ctx context.Context) ([]*entities.Policy, error)

	// BulkCreate creates multiple policies in a transaction
	BulkCreate(ctx context.Context, policies []*entities.Policy) error

	// BulkUpdate updates multiple policies in a transaction
	BulkUpdate(ctx context.Context, policies []*entities.Policy) error

	// Count returns the total number of policies
	Count(ctx context.Context, filter PolicyFilter) (int64, error)

	// UpdatePriorities updates the priorities of multiple policies
	UpdatePriorities(ctx context.Context, priorities map[entities.PolicyID]int) error
}

// PolicyFilter represents filtering options for policies
type PolicyFilter struct {
	Type        entities.PolicyType
	Effect      entities.PolicyEffect
	Enabled     *bool
	MinPriority int
	MaxPriority int
	Tags        []string
	Limit       int
	Offset      int
	SortBy      string
	SortOrder   string
}

// TransactionManager defines the interface for managing database transactions
type TransactionManager interface {
	// Begin starts a new transaction
	Begin(ctx context.Context) (Transaction, error)
}

// Transaction represents a database transaction
type Transaction interface {
	// Commit commits the transaction
	Commit() error

	// Rollback rolls back the transaction
	Rollback() error

	// Context returns the transaction context
	Context() context.Context
}

// HealthChecker defines the interface for repository health checks
type HealthChecker interface {
	// Check performs a health check on the repository
	Check(ctx context.Context) error

	// Ping checks if the repository is reachable
	Ping(ctx context.Context) error
}

// MetricsCollector defines the interface for collecting repository metrics
type MetricsCollector interface {
	// RecordLatency records the latency of a repository operation
	RecordLatency(operation string, duration time.Duration)

	// RecordError records an error from a repository operation
	RecordError(operation string, err error)

	// RecordSuccess records a successful repository operation
	RecordSuccess(operation string)

	// GetMetrics returns current metrics
	GetMetrics() map[string]interface{}
}

// CacheManager defines the interface for repository caching
type CacheManager interface {
	// Get retrieves a value from cache
	Get(ctx context.Context, key string) (interface{}, error)

	// Set stores a value in cache with expiration
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error

	// Delete removes a value from cache
	Delete(ctx context.Context, key string) error

	// Clear clears all cached values
	Clear(ctx context.Context) error

	// Exists checks if a key exists in cache
	Exists(ctx context.Context, key string) (bool, error)
}

// AuditLogger defines the interface for audit logging
type AuditLogger interface {
	// LogCreate logs a create operation
	LogCreate(ctx context.Context, entity string, id string, data interface{})

	// LogRead logs a read operation
	LogRead(ctx context.Context, entity string, id string)

	// LogUpdate logs an update operation
	LogUpdate(ctx context.Context, entity string, id string, changes interface{})

	// LogDelete logs a delete operation
	LogDelete(ctx context.Context, entity string, id string)

	// LogQuery logs a query operation
	LogQuery(ctx context.Context, entity string, filter interface{}, count int)

	// LogError logs an error
	LogError(ctx context.Context, entity string, operation string, err error)
}

// EventPublisher defines the interface for publishing domain events
type EventPublisher interface {
	// Publish publishes a domain event
	Publish(ctx context.Context, event DomainEvent) error

	// PublishBatch publishes multiple domain events
	PublishBatch(ctx context.Context, events []DomainEvent) error
}

// DomainEvent represents a domain event
type DomainEvent struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Entity    string                 `json:"entity"`
	EntityID  string                 `json:"entity_id"`
	Timestamp time.Time              `json:"timestamp"`
	UserID    string                 `json:"user_id,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// RepositoryError represents a repository-specific error
type RepositoryError struct {
	Code      string
	Message   string
	Entity    string
	Operation string
	Cause     error
}

func (e *RepositoryError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s (caused by: %v)", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Common error codes
const (
	ErrCodeNotFound      = "NOT_FOUND"
	ErrCodeAlreadyExists = "ALREADY_EXISTS"
	ErrCodeInvalidInput  = "INVALID_INPUT"
	ErrCodeConstraint    = "CONSTRAINT_VIOLATION"
	ErrCodeTimeout       = "TIMEOUT"
	ErrCodeConnection    = "CONNECTION_ERROR"
	ErrCodeTransaction   = "TRANSACTION_ERROR"
	ErrCodeUnauthorized  = "UNAUTHORIZED"
	ErrCodeForbidden     = "FORBIDDEN"
)

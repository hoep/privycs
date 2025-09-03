package entities

import (
	"fmt"
	"regexp"
	"sync"
	"time"
)

// RouteID represents a unique identifier for a route
type RouteID string

// HTTPMethod represents HTTP methods
type HTTPMethod string

const (
	MethodGET     HTTPMethod = "GET"
	MethodPOST    HTTPMethod = "POST"
	MethodPUT     HTTPMethod = "PUT"
	MethodPATCH   HTTPMethod = "PATCH"
	MethodDELETE  HTTPMethod = "DELETE"
	MethodHEAD    HTTPMethod = "HEAD"
	MethodOPTIONS HTTPMethod = "OPTIONS"
)

// Route represents an API gateway route with ULTRATHINK security
type Route struct {
	ID          RouteID           `json:"id"`
	Path        string            `json:"path"`
	Method      HTTPMethod        `json:"method"`
	Service     string            `json:"service"`
	Policies    []Policy          `json:"policies"`
	Description string            `json:"description"`
	IsPublic    bool              `json:"is_public"`
	RateLimit   *RateLimit        `json:"rate_limit,omitempty"`
	Timeout     time.Duration     `json:"timeout"`
	Headers     map[string]string `json:"headers,omitempty"`
	QueryParams map[string]string `json:"query_params,omitempty"`
	PathRegex   *regexp.Regexp    `json:"-"` // Compiled regex for path matching
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Version     int               `json:"version"` // For optimistic locking
	Tags        []string          `json:"tags,omitempty"`
}

// NewRoute creates a new route with ULTRATHINK validation
func NewRoute(path string, method HTTPMethod, service string) (*Route, error) {
	// ULTRATHINK: Input validation
	if path == "" {
		return nil, fmt.Errorf("route path cannot be empty")
	}
	if service == "" {
		return nil, fmt.Errorf("service name cannot be empty")
	}
	if !isValidHTTPMethod(method) {
		return nil, fmt.Errorf("invalid HTTP method: %s", method)
	}

	// Compile path regex for efficient matching
	pathRegex, err := regexp.Compile(convertPathToRegex(path))
	if err != nil {
		return nil, fmt.Errorf("invalid path pattern: %w", err)
	}

	now := time.Now()
	return &Route{
		ID:        generateRouteID(path, method),
		Path:      path,
		Method:    method,
		Service:   service,
		Policies:  []Policy{},
		Timeout:   30 * time.Second, // Default timeout
		PathRegex: pathRegex,
		CreatedAt: now,
		UpdatedAt: now,
		Version:   1,
		Headers:   make(map[string]string),
	}, nil
}

// Validate performs ULTRATHINK validation on the route
func (r *Route) Validate() error {
	if r.ID == "" {
		return fmt.Errorf("route ID cannot be empty")
	}
	if r.Path == "" {
		return fmt.Errorf("route path cannot be empty")
	}
	if r.Service == "" {
		return fmt.Errorf("service name cannot be empty")
	}
	if !isValidHTTPMethod(r.Method) {
		return fmt.Errorf("invalid HTTP method: %s", r.Method)
	}
	if r.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}
	if r.Timeout > 5*time.Minute {
		return fmt.Errorf("timeout cannot exceed 5 minutes")
	}

	// Validate policies
	for _, policy := range r.Policies {
		if err := policy.Validate(); err != nil {
			return fmt.Errorf("invalid policy: %w", err)
		}
	}

	// Validate rate limit if present
	if r.RateLimit != nil {
		if err := r.RateLimit.Validate(); err != nil {
			return fmt.Errorf("invalid rate limit: %w", err)
		}
	}

	return nil
}

// Matches checks if the given path and method match this route
func (r *Route) Matches(path string, method string) bool {
	if string(r.Method) != method {
		return false
	}

	if r.PathRegex != nil {
		return r.PathRegex.MatchString(path)
	}

	return r.Path == path
}

// ApplyPolicies applies all policies to determine if request is allowed
func (r *Route) ApplyPolicies(ctx PolicyContext) (bool, error) {
	// If route is public and no policies, allow
	if r.IsPublic && len(r.Policies) == 0 {
		return true, nil
	}

	// ULTRATHINK: Deny by default
	if len(r.Policies) == 0 {
		return false, fmt.Errorf("no policies defined for protected route")
	}

	// Apply all policies (AND logic)
	for _, policy := range r.Policies {
		allowed, err := policy.Evaluate(ctx)
		if err != nil {
			return false, fmt.Errorf("policy evaluation failed: %w", err)
		}
		if !allowed {
			return false, nil
		}
	}

	return true, nil
}

// AddPolicy adds a policy to the route
func (r *Route) AddPolicy(policy Policy) error {
	if err := policy.Validate(); err != nil {
		return fmt.Errorf("invalid policy: %w", err)
	}

	// Check for duplicate policies
	for _, existing := range r.Policies {
		if existing.ID == policy.ID {
			return fmt.Errorf("policy %s already exists", policy.ID)
		}
	}

	r.Policies = append(r.Policies, policy)
	r.UpdatedAt = time.Now()
	r.Version++
	return nil
}

// SetRateLimit sets or updates the rate limit for this route
func (r *Route) SetRateLimit(limit *RateLimit) error {
	if limit != nil {
		if err := limit.Validate(); err != nil {
			return fmt.Errorf("invalid rate limit: %w", err)
		}
	}

	r.RateLimit = limit
	r.UpdatedAt = time.Now()
	r.Version++
	return nil
}

// Helper functions

func isValidHTTPMethod(method HTTPMethod) bool {
	switch method {
	case MethodGET, MethodPOST, MethodPUT, MethodPATCH, MethodDELETE, MethodHEAD, MethodOPTIONS:
		return true
	default:
		return false
	}
}

func generateRouteID(path string, method HTTPMethod) RouteID {
	// Generate deterministic ID from path and method
	return RouteID(fmt.Sprintf("%s:%s", method, path))
}

func convertPathToRegex(path string) string {
	// Convert path parameters to regex
	// Example: /users/:id -> /users/([^/]+)
	regex := regexp.MustCompile(`:(\w+)`)
	return "^" + regex.ReplaceAllString(path, "([^/]+)") + "$"
}

// RouteCollection represents a collection of routes with efficient lookup
type RouteCollection struct {
	routes    map[RouteID]*Route
	byPath    map[string][]*Route // Grouped by path for efficient matching
	createdAt time.Time
	updatedAt time.Time
	mu        sync.RWMutex
}

// NewRouteCollection creates a new route collection
func NewRouteCollection() *RouteCollection {
	now := time.Now()
	return &RouteCollection{
		routes:    make(map[RouteID]*Route),
		byPath:    make(map[string][]*Route),
		createdAt: now,
		updatedAt: now,
	}
}

// Add adds a route to the collection
func (rc *RouteCollection) Add(route *Route) error {
	if err := route.Validate(); err != nil {
		return fmt.Errorf("invalid route: %w", err)
	}

	rc.mu.Lock()
	defer rc.mu.Unlock()

	if _, exists := rc.routes[route.ID]; exists {
		return fmt.Errorf("route %s already exists", route.ID)
	}

	rc.routes[route.ID] = route
	rc.byPath[route.Path] = append(rc.byPath[route.Path], route)
	rc.updatedAt = time.Now()
	return nil
}

// Find finds a route by path and method
func (rc *RouteCollection) Find(path string, method string) *Route {
	rc.mu.RLock()
	defer rc.mu.RUnlock()

	// First try exact match
	if routes, ok := rc.byPath[path]; ok {
		for _, route := range routes {
			if route.Matches(path, method) {
				return route
			}
		}
	}

	// Then try pattern matching
	for _, route := range rc.routes {
		if route.Matches(path, method) {
			return route
		}
	}

	return nil
}

// Remove removes a route from the collection
func (rc *RouteCollection) Remove(id RouteID) error {
	route, exists := rc.routes[id]
	if !exists {
		return fmt.Errorf("route %s not found", id)
	}

	delete(rc.routes, id)

	// Remove from byPath index
	if routes, ok := rc.byPath[route.Path]; ok {
		for i, r := range routes {
			if r.ID == id {
				rc.byPath[route.Path] = append(routes[:i], routes[i+1:]...)
				break
			}
		}
	}

	rc.updatedAt = time.Now()
	return nil
}

// GetAll returns all routes
func (rc *RouteCollection) GetAll() []*Route {
	routes := make([]*Route, 0, len(rc.routes))
	for _, route := range rc.routes {
		routes = append(routes, route)
	}
	return routes
}

// Count returns the number of routes
func (rc *RouteCollection) Count() int {
	return len(rc.routes)
}

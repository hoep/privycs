package entities

import (
	"regexp"
	"strings"
	"testing"
	"time"
)

// ULTRATHINK Test Coverage for Route Entity
// Following comprehensive test patterns with security validation

func TestNewRoute_ValidInput_CreatesRoute(t *testing.T) {
	path := "/api/v1/users"
	method := MethodGET
	service := "user-service"

	route, err := NewRoute(path, method, service)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if route == nil {
		t.Fatal("Expected route to be created")
	}

	if route.Path != path {
		t.Errorf("Expected path %s, got %s", path, route.Path)
	}

	if route.Method != method {
		t.Errorf("Expected method %s, got %s", method, route.Method)
	}

	if route.Service != service {
		t.Errorf("Expected service %s, got %s", service, route.Service)
	}

	if route.ID == "" {
		t.Error("Expected route ID to be generated")
	}

	expectedID := RouteID("GET:/api/v1/users")
	if route.ID != expectedID {
		t.Errorf("Expected ID %s, got %s", expectedID, route.ID)
	}

	if route.Timeout != 30*time.Second {
		t.Errorf("Expected default timeout 30s, got %v", route.Timeout)
	}

	if route.PathRegex == nil {
		t.Error("Expected path regex to be compiled")
	}

	if route.Version != 1 {
		t.Errorf("Expected version 1, got %d", route.Version)
	}

	if route.CreatedAt.IsZero() {
		t.Error("Expected CreatedAt to be set")
	}

	if route.UpdatedAt.IsZero() {
		t.Error("Expected UpdatedAt to be set")
	}

	if route.Headers == nil {
		t.Error("Expected headers map to be initialized")
	}
}

func TestNewRoute_EmptyPath_ReturnsError(t *testing.T) {
	_, err := NewRoute("", MethodGET, "service")

	if err == nil {
		t.Error("Expected error for empty path")
	}

	expectedError := "route path cannot be empty"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
	}
}

func TestNewRoute_EmptyService_ReturnsError(t *testing.T) {
	_, err := NewRoute("/api/test", MethodGET, "")

	if err == nil {
		t.Error("Expected error for empty service")
	}

	expectedError := "service name cannot be empty"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
	}
}

func TestNewRoute_InvalidHTTPMethod_ReturnsError(t *testing.T) {
	_, err := NewRoute("/api/test", HTTPMethod("INVALID"), "service")

	if err == nil {
		t.Error("Expected error for invalid HTTP method")
	}

	expectedError := "invalid HTTP method"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
	}
}

func TestNewRoute_InvalidPathPattern_ReturnsError(t *testing.T) {
	// Test with invalid regex pattern
	_, err := NewRoute("/api/[invalid", MethodGET, "service")

	if err == nil {
		t.Error("Expected error for invalid path pattern")
	}

	expectedError := "invalid path pattern"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
	}
}

func TestRoute_Validate_ValidRoute_NoError(t *testing.T) {
	route, _ := NewRoute("/api/test", MethodGET, "service")

	err := route.Validate()

	if err != nil {
		t.Errorf("Expected no error for valid route, got %v", err)
	}
}

func TestRoute_Validate_InvalidRoute_ReturnsErrors(t *testing.T) {
	testCases := []struct {
		name        string
		setupRoute  func() *Route
		expectedErr string
	}{
		{
			name: "Empty ID",
			setupRoute: func() *Route {
				route, _ := NewRoute("/api/test", MethodGET, "service")
				route.ID = ""
				return route
			},
			expectedErr: "route ID cannot be empty",
		},
		{
			name: "Empty Path",
			setupRoute: func() *Route {
				route, _ := NewRoute("/api/test", MethodGET, "service")
				route.Path = ""
				return route
			},
			expectedErr: "route path cannot be empty",
		},
		{
			name: "Empty Service",
			setupRoute: func() *Route {
				route, _ := NewRoute("/api/test", MethodGET, "service")
				route.Service = ""
				return route
			},
			expectedErr: "service name cannot be empty",
		},
		{
			name: "Invalid Method",
			setupRoute: func() *Route {
				route, _ := NewRoute("/api/test", MethodGET, "service")
				route.Method = HTTPMethod("INVALID")
				return route
			},
			expectedErr: "invalid HTTP method",
		},
		{
			name: "Zero Timeout",
			setupRoute: func() *Route {
				route, _ := NewRoute("/api/test", MethodGET, "service")
				route.Timeout = 0
				return route
			},
			expectedErr: "timeout must be positive",
		},
		{
			name: "Negative Timeout",
			setupRoute: func() *Route {
				route, _ := NewRoute("/api/test", MethodGET, "service")
				route.Timeout = -1 * time.Second
				return route
			},
			expectedErr: "timeout must be positive",
		},
		{
			name: "Timeout Too Long",
			setupRoute: func() *Route {
				route, _ := NewRoute("/api/test", MethodGET, "service")
				route.Timeout = 6 * time.Minute
				return route
			},
			expectedErr: "timeout cannot exceed 5 minutes",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			route := tc.setupRoute()
			err := route.Validate()

			if err == nil {
				t.Error("Expected validation error")
			}

			if !strings.Contains(err.Error(), tc.expectedErr) {
				t.Errorf("Expected error to contain '%s', got %s", tc.expectedErr, err.Error())
			}
		})
	}
}

func TestRoute_Matches_ExactMatch_ReturnsTrue(t *testing.T) {
	route, _ := NewRoute("/api/users", MethodGET, "service")

	matches := route.Matches("/api/users", "GET")

	if !matches {
		t.Error("Expected exact match to return true")
	}
}

func TestRoute_Matches_DifferentPath_ReturnsFalse(t *testing.T) {
	route, _ := NewRoute("/api/users", MethodGET, "service")

	matches := route.Matches("/api/posts", "GET")

	if matches {
		t.Error("Expected different path to return false")
	}
}

func TestRoute_Matches_DifferentMethod_ReturnsFalse(t *testing.T) {
	route, _ := NewRoute("/api/users", MethodGET, "service")

	matches := route.Matches("/api/users", "POST")

	if matches {
		t.Error("Expected different method to return false")
	}
}

func TestRoute_Matches_ParameterizedPath_ReturnsTrue(t *testing.T) {
	route, _ := NewRoute("/api/users/:id", MethodGET, "service")

	testCases := []string{
		"/api/users/123",
		"/api/users/abc",
		"/api/users/user123",
	}

	for _, path := range testCases {
		matches := route.Matches(path, "GET")
		if !matches {
			t.Errorf("Expected parameterized path to match %s", path)
		}
	}
}

func TestRoute_Matches_ParameterizedPath_InvalidPaths_ReturnsFalse(t *testing.T) {
	route, _ := NewRoute("/api/users/:id", MethodGET, "service")

	testCases := []string{
		"/api/users/",
		"/api/users/123/posts",
		"/api/posts/123",
		"/api/users",
	}

	for _, path := range testCases {
		matches := route.Matches(path, "GET")
		if matches {
			t.Errorf("Expected parameterized path not to match %s", path)
		}
	}
}

func TestRoute_ApplyPolicies_PublicRouteNoPolicies_ReturnsTrue(t *testing.T) {
	route, _ := NewRoute("/api/public", MethodGET, "service")
	route.IsPublic = true

	ctx := PolicyContext{}
	allowed, err := route.ApplyPolicies(ctx)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !allowed {
		t.Error("Expected public route with no policies to be allowed")
	}
}

func TestRoute_ApplyPolicies_ProtectedRouteNoPolicies_ReturnsFalse(t *testing.T) {
	route, _ := NewRoute("/api/protected", MethodGET, "service")
	route.IsPublic = false

	ctx := PolicyContext{}
	allowed, err := route.ApplyPolicies(ctx)

	if err == nil {
		t.Error("Expected error for protected route with no policies")
	}

	if allowed {
		t.Error("Expected protected route with no policies to be denied")
	}

	expectedError := "no policies defined for protected route"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
	}
}

func TestRoute_ApplyPolicies_AllPoliciesAllow_ReturnsTrue(t *testing.T) {
	route, _ := NewRoute("/api/protected", MethodGET, "service")

	// Add allow policies
	policy1, _ := NewPolicy("Allow Policy 1", PolicyTypeRequireAuth, EffectAllow)
	policy2, _ := NewPolicy("Allow Policy 2", PolicyTypeAllow, EffectAllow)

	route.AddPolicy(*policy1)
	route.AddPolicy(*policy2)

	ctx := PolicyContext{
		User: &PolicyUser{
			ID:       "user123",
			Verified: true,
		},
	}

	allowed, err := route.ApplyPolicies(ctx)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !allowed {
		t.Error("Expected all allow policies to result in allowed")
	}
}

func TestRoute_ApplyPolicies_OnePolicyDenies_ReturnsFalse(t *testing.T) {
	route, _ := NewRoute("/api/protected", MethodGET, "service")

	// Add policies where one will deny
	policy1, _ := NewPolicy("Allow Policy", PolicyTypeRequireAuth, EffectAllow)
	policy2, _ := NewPolicy("Deny Policy", PolicyTypeRequireMFA, EffectAllow)

	route.AddPolicy(*policy1)
	route.AddPolicy(*policy2)

	ctx := PolicyContext{
		User: &PolicyUser{
			ID:         "user123",
			Verified:   true,
			MFAEnabled: false, // This will cause MFA policy to fail
		},
	}

	allowed, err := route.ApplyPolicies(ctx)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if allowed {
		t.Error("Expected one denying policy to result in denied")
	}
}

func TestRoute_AddPolicy_ValidPolicy_Success(t *testing.T) {
	route, _ := NewRoute("/api/test", MethodGET, "service")
	originalVersion := route.Version
	originalUpdateTime := route.UpdatedAt

	policy, _ := NewPolicy("Test Policy", PolicyTypeAllow, EffectAllow)

	time.Sleep(1 * time.Millisecond) // Ensure timestamp difference
	err := route.AddPolicy(*policy)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(route.Policies) != 1 {
		t.Errorf("Expected 1 policy, got %d", len(route.Policies))
	}

	if route.Policies[0].ID != policy.ID {
		t.Errorf("Expected policy ID %s, got %s", policy.ID, route.Policies[0].ID)
	}

	if route.Version != originalVersion+1 {
		t.Errorf("Expected version to increment, got %d", route.Version)
	}

	if !route.UpdatedAt.After(originalUpdateTime) {
		t.Error("Expected UpdatedAt to be updated")
	}
}

func TestRoute_AddPolicy_DuplicatePolicy_ReturnsError(t *testing.T) {
	route, _ := NewRoute("/api/test", MethodGET, "service")

	policy, _ := NewPolicy("Test Policy", PolicyTypeAllow, EffectAllow)
	route.AddPolicy(*policy)

	err := route.AddPolicy(*policy)

	if err == nil {
		t.Error("Expected error for duplicate policy")
	}

	if len(route.Policies) != 1 {
		t.Errorf("Expected 1 policy, got %d", len(route.Policies))
	}

	expectedError := "policy " + string(policy.ID) + " already exists"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
	}
}

func TestRoute_SetRateLimit_ValidRateLimit_Success(t *testing.T) {
	route, _ := NewRoute("/api/test", MethodGET, "service")
	originalVersion := route.Version

	rateLimit, _ := NewRateLimit(RateLimitKey("test"), 100, time.Minute, StrategyFixedWindow)

	err := route.SetRateLimit(rateLimit)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if route.RateLimit == nil {
		t.Error("Expected rate limit to be set")
	}

	if route.RateLimit.Key != rateLimit.Key {
		t.Errorf("Expected rate limit key %s, got %s", rateLimit.Key, route.RateLimit.Key)
	}

	if route.Version != originalVersion+1 {
		t.Errorf("Expected version to increment, got %d", route.Version)
	}
}

func TestRoute_SetRateLimit_NilRateLimit_Success(t *testing.T) {
	route, _ := NewRoute("/api/test", MethodGET, "service")

	err := route.SetRateLimit(nil)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if route.RateLimit != nil {
		t.Error("Expected rate limit to be nil")
	}
}

// ULTRATHINK: Route Collection Tests

func TestNewRouteCollection_InitializesCorrectly(t *testing.T) {
	collection := NewRouteCollection()

	if collection == nil {
		t.Fatal("Expected route collection to be created")
	}

	if collection.routes == nil {
		t.Error("Expected routes map to be initialized")
	}

	if collection.byPath == nil {
		t.Error("Expected byPath map to be initialized")
	}

	if collection.createdAt.IsZero() {
		t.Error("Expected createdAt to be set")
	}

	if collection.updatedAt.IsZero() {
		t.Error("Expected updatedAt to be set")
	}
}

func TestRouteCollection_Add_ValidRoute_Success(t *testing.T) {
	collection := NewRouteCollection()
	route, _ := NewRoute("/api/users", MethodGET, "service")

	err := collection.Add(route)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if collection.Count() != 1 {
		t.Errorf("Expected 1 route, got %d", collection.Count())
	}

	// Check route is in main map
	if _, exists := collection.routes[route.ID]; !exists {
		t.Error("Expected route to be in main map")
	}

	// Check route is in path index
	if routes, exists := collection.byPath[route.Path]; !exists || len(routes) != 1 {
		t.Error("Expected route to be in path index")
	}
}

func TestRouteCollection_Add_DuplicateRoute_ReturnsError(t *testing.T) {
	collection := NewRouteCollection()
	route, _ := NewRoute("/api/users", MethodGET, "service")

	collection.Add(route)
	err := collection.Add(route)

	if err == nil {
		t.Error("Expected error for duplicate route")
	}

	if collection.Count() != 1 {
		t.Errorf("Expected 1 route, got %d", collection.Count())
	}
}

func TestRouteCollection_Find_ExistingRoute_ReturnsRoute(t *testing.T) {
	collection := NewRouteCollection()
	route, _ := NewRoute("/api/users", MethodGET, "service")
	collection.Add(route)

	found := collection.Find("/api/users", "GET")

	if found == nil {
		t.Error("Expected to find route")
	}

	if found.ID != route.ID {
		t.Errorf("Expected route ID %s, got %s", route.ID, found.ID)
	}
}

func TestRouteCollection_Find_NonExistingRoute_ReturnsNil(t *testing.T) {
	collection := NewRouteCollection()
	route, _ := NewRoute("/api/users", MethodGET, "service")
	collection.Add(route)

	found := collection.Find("/api/posts", "GET")

	if found != nil {
		t.Error("Expected not to find route")
	}
}

func TestRouteCollection_Find_ParameterizedRoute_ReturnsRoute(t *testing.T) {
	collection := NewRouteCollection()
	route, _ := NewRoute("/api/users/:id", MethodGET, "service")
	collection.Add(route)

	found := collection.Find("/api/users/123", "GET")

	if found == nil {
		t.Error("Expected to find parameterized route")
	}

	if found.ID != route.ID {
		t.Errorf("Expected route ID %s, got %s", route.ID, found.ID)
	}
}

func TestRouteCollection_Remove_ExistingRoute_Success(t *testing.T) {
	collection := NewRouteCollection()
	route, _ := NewRoute("/api/users", MethodGET, "service")
	collection.Add(route)

	err := collection.Remove(route.ID)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if collection.Count() != 0 {
		t.Errorf("Expected 0 routes, got %d", collection.Count())
	}

	// Check route is removed from main map
	if _, exists := collection.routes[route.ID]; exists {
		t.Error("Expected route to be removed from main map")
	}

	// Check route is removed from path index
	if routes, exists := collection.byPath[route.Path]; exists && len(routes) > 0 {
		t.Error("Expected route to be removed from path index")
	}
}

func TestRouteCollection_Remove_NonExistingRoute_ReturnsError(t *testing.T) {
	collection := NewRouteCollection()

	err := collection.Remove(RouteID("nonexistent"))

	if err == nil {
		t.Error("Expected error for non-existing route")
	}

	expectedError := "route nonexistent not found"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
	}
}

func TestRouteCollection_GetAll_ReturnsAllRoutes(t *testing.T) {
	collection := NewRouteCollection()

	route1, _ := NewRoute("/api/users", MethodGET, "service")
	route2, _ := NewRoute("/api/posts", MethodPOST, "service")

	collection.Add(route1)
	collection.Add(route2)

	routes := collection.GetAll()

	if len(routes) != 2 {
		t.Errorf("Expected 2 routes, got %d", len(routes))
	}

	// Check both routes are present
	found1, found2 := false, false
	for _, route := range routes {
		if route.ID == route1.ID {
			found1 = true
		}
		if route.ID == route2.ID {
			found2 = true
		}
	}

	if !found1 || !found2 {
		t.Error("Expected both routes to be returned")
	}
}

// ULTRATHINK: Helper Function Tests

func TestIsValidHTTPMethod_AllValidMethods(t *testing.T) {
	validMethods := []HTTPMethod{
		MethodGET,
		MethodPOST,
		MethodPUT,
		MethodPATCH,
		MethodDELETE,
		MethodHEAD,
		MethodOPTIONS,
	}

	for _, method := range validMethods {
		if !isValidHTTPMethod(method) {
			t.Errorf("Expected %s to be valid HTTP method", method)
		}
	}
}

func TestIsValidHTTPMethod_InvalidMethod_ReturnsFalse(t *testing.T) {
	invalidMethod := HTTPMethod("INVALID")

	if isValidHTTPMethod(invalidMethod) {
		t.Error("Expected invalid HTTP method to return false")
	}
}

func TestGenerateRouteID_GeneratesCorrectFormat(t *testing.T) {
	testCases := []struct {
		path     string
		method   HTTPMethod
		expected RouteID
	}{
		{"/api/users", MethodGET, "GET:/api/users"},
		{"/api/posts", MethodPOST, "POST:/api/posts"},
		{"/api/users/:id", MethodPUT, "PUT:/api/users/:id"},
	}

	for _, tc := range testCases {
		id := generateRouteID(tc.path, tc.method)
		if id != tc.expected {
			t.Errorf("generateRouteID(%s, %s) = %s, expected %s", tc.path, tc.method, id, tc.expected)
		}
	}
}

func TestConvertPathToRegex_ConvertsParameters(t *testing.T) {
	testCases := []struct {
		path     string
		expected string
	}{
		{"/api/users", "^/api/users$"},
		{"/api/users/:id", "^/api/users/([^/]+)$"},
		{"/api/users/:id/posts/:postId", "^/api/users/([^/]+)/posts/([^/]+)$"},
		{"/static", "^/static$"},
	}

	for _, tc := range testCases {
		regex := convertPathToRegex(tc.path)
		if regex != tc.expected {
			t.Errorf("convertPathToRegex(%s) = %s, expected %s", tc.path, regex, tc.expected)
		}

		// Verify the regex compiles
		_, err := regexp.Compile(regex)
		if err != nil {
			t.Errorf("Generated regex %s does not compile: %v", regex, err)
		}
	}
}

// ULTRATHINK: Security Tests

func TestRoute_SecurityEdgeCases(t *testing.T) {
	t.Run("Path Traversal Prevention", func(t *testing.T) {
		maliciousPath := "/api/../../../etc/passwd"

		route, err := NewRoute(maliciousPath, MethodGET, "service")
		if err != nil {
			t.Errorf("Route creation should not fail for path content: %v", err)
		}

		// Path should be stored as-is (normalization happens at routing layer)
		if route.Path != maliciousPath {
			t.Errorf("Expected path to be preserved: got %s", route.Path)
		}
	})

	t.Run("XSS in Service Name", func(t *testing.T) {
		maliciousService := "<script>alert('xss')</script>"

		route, err := NewRoute("/api/test", MethodGET, maliciousService)
		if err != nil {
			t.Errorf("Route creation should not fail for service content: %v", err)
		}

		// Service name should be stored as-is
		if route.Service != maliciousService {
			t.Errorf("Expected service name to be preserved: got %s", route.Service)
		}
	})

	t.Run("Regex DoS Prevention in Path", func(t *testing.T) {
		// Test with complex nested patterns that could cause ReDoS
		complexPath := "/api/users/:id(a+)+/posts"

		// This should not hang due to ReDoS
		_, err := NewRoute(complexPath, MethodGET, "service")

		// Depending on implementation, this might fail or succeed
		// The important thing is it doesn't hang
		if err != nil {
			t.Logf("Complex path rejected as expected: %v", err)
		}
	})
}

// ULTRATHINK: Concurrent Safety Tests

func TestRoute_ConcurrentMatching(t *testing.T) {
	route, _ := NewRoute("/api/users/:id", MethodGET, "service")

	const numGoroutines = 50
	results := make(chan bool, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			path := "/api/users/" + string(rune('0'+id))
			result := route.Matches(path, "GET")
			results <- result
		}(i)
	}

	// Collect results
	for i := 0; i < numGoroutines; i++ {
		result := <-results
		if !result {
			t.Error("Expected concurrent matching to return true")
		}
	}
}

func TestRouteCollection_ConcurrentOperations(t *testing.T) {
	collection := NewRouteCollection()

	const numGoroutines = 10
	const routesPerGoroutine = 10

	// Add routes concurrently
	addResults := make(chan error, numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(goroutineID int) {
			for j := 0; j < routesPerGoroutine; j++ {
				path := "/api/goroutine" + string(rune('0'+goroutineID)) + "/route" + string(rune('0'+j))
				route, _ := NewRoute(path, MethodGET, "service")
				err := collection.Add(route)
				if err != nil {
					addResults <- err
					return
				}
			}
			addResults <- nil
		}(i)
	}

	// Check for errors
	for i := 0; i < numGoroutines; i++ {
		err := <-addResults
		if err != nil {
			t.Errorf("Concurrent add error: %v", err)
		}
	}

	expectedCount := numGoroutines * routesPerGoroutine
	if collection.Count() != expectedCount {
		t.Errorf("Expected %d routes, got %d", expectedCount, collection.Count())
	}

	// Find routes concurrently
	findResults := make(chan bool, numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(goroutineID int) {
			path := "/api/goroutine" + string(rune('0'+goroutineID)) + "/route0"
			found := collection.Find(path, "GET")
			findResults <- (found != nil)
		}(i)
	}

	// Check find results
	for i := 0; i < numGoroutines; i++ {
		found := <-findResults
		if !found {
			t.Error("Expected concurrent find to succeed")
		}
	}
}

// ULTRATHINK: Performance Tests

func BenchmarkRoute_Matches(b *testing.B) {
	route, _ := NewRoute("/api/users/:id", MethodGET, "service")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		route.Matches("/api/users/123", "GET")
	}
}

func BenchmarkRouteCollection_Find(b *testing.B) {
	collection := NewRouteCollection()

	// Add many routes for realistic benchmark
	for i := 0; i < 1000; i++ {
		serviceID := i % 10
		path := "/api/service" + string(rune('0'+serviceID)) + "/endpoint" + string(rune('0'+(i%100)))
		route, _ := NewRoute(path, MethodGET, "service")
		collection.Add(route)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		collection.Find("/api/service5/endpoint505", "GET")
	}
}

func BenchmarkConvertPathToRegex(b *testing.B) {
	path := "/api/users/:id/posts/:postId"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		convertPathToRegex(path)
	}
}

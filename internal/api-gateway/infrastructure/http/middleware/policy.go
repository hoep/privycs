package middleware

import (
	"context"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/hoep/privycs/internal/api-gateway/application/dto"
	"github.com/hoep/privycs/internal/api-gateway/application/use_cases"
	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
)

// PolicyConfig represents policy middleware configuration
type PolicyConfig struct {
	PolicyUseCase   *use_cases.PolicyUseCase
	Enabled         bool
	SkipPaths       []string
	PublicPaths     []string // Paths that don't require policy evaluation
	OnAccessDenied  fiber.Handler
	ContextEnricher func(c fiber.Ctx, ctx *dto.PolicyContextRequest)
}

// NewPolicyMiddleware creates a new policy enforcement middleware
func NewPolicyMiddleware(config *PolicyConfig) fiber.Handler {
	// Set defaults
	if config.OnAccessDenied == nil {
		config.OnAccessDenied = defaultAccessDeniedHandler
	}

	return func(c fiber.Ctx) error {
		// Skip if policy enforcement is disabled
		if !config.Enabled {
			return c.Next()
		}

		// Skip for certain paths
		path := c.Path()
		for _, skipPath := range config.SkipPaths {
			if path == skipPath || strings.HasPrefix(path, skipPath) {
				return c.Next()
			}
		}

		// Allow public paths without policy evaluation
		for _, publicPath := range config.PublicPaths {
			if path == publicPath || strings.HasPrefix(path, publicPath) {
				return c.Next()
			}
		}

		// Build policy evaluation context
		policyContext := buildPolicyContext(c)

		// Enhance context with custom enricher if provided
		if config.ContextEnricher != nil {
			config.ContextEnricher(c, policyContext)
		}

		// Get applicable policies for this route/resource
		policyIDs := getPolicyIDsForRoute(c)

		// If no policies are defined, deny access by default (Zero-Trust)
		if len(policyIDs) == 0 {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error":   "Access denied",
				"code":    "NO_POLICIES_DEFINED",
				"message": "No access policies defined for this resource",
			})
		}

		// Evaluate policies
		allowed, reason, err := config.PolicyUseCase.EvaluatePolicies(
			context.Background(),
			policyIDs,
			*policyContext,
		)

		if err != nil {
			// On policy evaluation error, deny access
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   "Policy evaluation failed",
				"code":    "POLICY_EVALUATION_ERROR",
				"message": err.Error(),
			})
		}

		// Store policy evaluation result in context
		c.Locals("policy_allowed", allowed)
		c.Locals("policy_reason", reason)

		if !allowed {
			// Access denied by policy
			c.Locals("access_denied_reason", reason)
			return config.OnAccessDenied(c)
		}

		return c.Next()
	}
}

// buildPolicyContext creates a policy evaluation context from the request
func buildPolicyContext(c fiber.Ctx) *dto.PolicyContextRequest {
	context := &dto.PolicyContextRequest{
		RequestPath: c.Path(),
		Method:      c.Method(),
		Timestamp:   time.Now(),
		Headers:     make(map[string]string),
		QueryParams: make(map[string]string),
		Custom:      make(map[string]interface{}),
	}

	// Get IP address
	if realIP := c.Locals("real_ip"); realIP != nil {
		if ipStr, ok := realIP.(string); ok {
			context.IPAddress = ipStr
		}
	}
	if context.IPAddress == "" {
		context.IPAddress = c.IP()
	}

	// Get user agent
	context.UserAgent = c.Get("User-Agent")

	// Get user information if authenticated
	if user, ok := GetUserFromContext(c); ok {
		context.UserID = user.UserID
		context.Email = user.Email
		context.Roles = user.Roles
		context.Permissions = user.Permissions
		context.SessionID = user.SessionID
		context.DeviceID = user.DeviceID
	}

	// Extract relevant headers (security-sensitive ones)
	securityHeaders := []string{
		"Authorization",
		"X-API-Key",
		"X-Forwarded-For",
		"X-Real-IP",
		"X-Device-Fingerprint",
		"Referer",
		"Origin",
		"Host",
		"X-Requested-With",
		"Content-Type",
		"Accept",
	}

	for _, header := range securityHeaders {
		value := c.Get(header)
		if value != "" {
			context.Headers[strings.ToLower(header)] = value
		}
	}

	// Extract query parameters
	c.Request().URI().QueryArgs().VisitAll(func(key, value []byte) {
		context.QueryParams[string(key)] = string(value)
	})

	// Add request metadata
	context.Custom["request_size"] = c.Request().Header.ContentLength()
	context.Custom["protocol"] = c.Protocol()
	context.Custom["is_secure"] = c.Secure()
	context.Custom["subdomain"] = strings.Join(c.Subdomains(), ".")
	context.Custom["hostname"] = c.Hostname()

	// Add rate limit information if available
	if rateLimitRemaining := c.Get("X-RateLimit-Remaining"); rateLimitRemaining != "" {
		context.Custom["rate_limit_remaining"] = rateLimitRemaining
	}

	return context
}

// getPolicyIDsForRoute gets the policy IDs applicable to the current route
func getPolicyIDsForRoute(c fiber.Ctx) []entities.PolicyID {
	// In a real implementation, this would:
	// 1. Look up the route configuration
	// 2. Get the policies associated with the route
	// 3. Get global policies that apply to all routes
	// 4. Return the combined set of policy IDs

	// For now, return some default policy IDs based on the path
	path := c.Path()
	method := c.Method()

	var policyIDs []entities.PolicyID

	// Example policy mapping - in production this would come from route configuration
	if strings.HasPrefix(path, "/api/v1/admin") {
		policyIDs = append(policyIDs, "admin-access-policy")
	}

	if strings.HasPrefix(path, "/api/v1/users") && method != "GET" {
		policyIDs = append(policyIDs, "user-modification-policy")
	}

	if strings.HasPrefix(path, "/api/v1/") {
		policyIDs = append(policyIDs, "api-access-policy")
		policyIDs = append(policyIDs, "authentication-policy")
	}

	// Add global policies
	policyIDs = append(policyIDs, "ip-filtering-policy")
	policyIDs = append(policyIDs, "time-window-policy")

	return policyIDs
}

// defaultAccessDeniedHandler handles access denied responses
func defaultAccessDeniedHandler(c fiber.Ctx) error {
	reason := "Access denied by policy"
	if storedReason := c.Locals("access_denied_reason"); storedReason != nil {
		if reasonStr, ok := storedReason.(string); ok {
			reason = reasonStr
		}
	}

	return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
		"error":   "Access denied",
		"code":    "POLICY_VIOLATION",
		"message": reason,
	})
}

// CreatePolicyMiddleware creates a policy middleware with custom configuration
func CreatePolicyMiddleware(
	policyUC *use_cases.PolicyUseCase,
	skipPaths []string,
	publicPaths []string,
) fiber.Handler {
	config := &PolicyConfig{
		PolicyUseCase: policyUC,
		Enabled:       true,
		SkipPaths:     skipPaths,
		PublicPaths:   publicPaths,
	}

	return NewPolicyMiddleware(config)
}

// RequirePolicy creates a middleware that requires a specific policy to allow access
func RequirePolicy(policyUC *use_cases.PolicyUseCase, policyID entities.PolicyID) fiber.Handler {
	return func(c fiber.Ctx) error {
		// Build policy context
		policyContext := buildPolicyContext(c)

		// Evaluate the specific policy
		evalReq := &dto.PolicyEvaluationRequest{
			PolicyID: policyID,
			Context:  *policyContext,
		}

		evalResp, err := policyUC.EvaluatePolicy(context.Background(), evalReq)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   "Policy evaluation failed",
				"code":    "POLICY_EVALUATION_ERROR",
				"message": err.Error(),
			})
		}

		if !evalResp.Allowed {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error":     "Policy violation",
				"code":      "POLICY_DENIED",
				"message":   evalResp.Reason,
				"policy_id": policyID,
			})
		}

		// Store policy result in context
		c.Locals("policy_result", evalResp)

		return c.Next()
	}
}

// ConditionalPolicy creates a middleware that applies a policy based on a condition
func ConditionalPolicy(
	policyUC *use_cases.PolicyUseCase,
	policyID entities.PolicyID,
	condition func(c fiber.Ctx) bool,
) fiber.Handler {
	return func(c fiber.Ctx) error {
		// Check condition
		if !condition(c) {
			return c.Next()
		}

		// Apply policy
		return RequirePolicy(policyUC, policyID)(c)
	}
}

// TimeBasedPolicy creates a middleware that applies policies based on time windows
func TimeBasedPolicy(
	policyUC *use_cases.PolicyUseCase,
	businessHoursPolicy entities.PolicyID,
	afterHoursPolicy entities.PolicyID,
	businessStart int, // Hour in 24h format
	businessEnd int, // Hour in 24h format
) fiber.Handler {
	return func(c fiber.Ctx) error {
		now := time.Now()
		hour := now.Hour()

		var policyID entities.PolicyID
		if hour >= businessStart && hour < businessEnd {
			policyID = businessHoursPolicy
		} else {
			policyID = afterHoursPolicy
		}

		// Apply the appropriate policy
		return RequirePolicy(policyUC, policyID)(c)
	}
}

// IPBasedPolicy creates a middleware that applies different policies based on IP ranges
func IPBasedPolicy(
	policyUC *use_cases.PolicyUseCase,
	internalPolicy entities.PolicyID,
	externalPolicy entities.PolicyID,
	internalRanges []string, // CIDR ranges for internal networks
) fiber.Handler {
	return func(c fiber.Ctx) error {
		clientIP := c.IP()
		if realIP := c.Locals("real_ip"); realIP != nil {
			if ipStr, ok := realIP.(string); ok {
				clientIP = ipStr
			}
		}

		// Determine if IP is internal or external
		isInternal := false
		for _, cidr := range internalRanges {
			if isIPInCIDR(clientIP, cidr) {
				isInternal = true
				break
			}
		}

		var policyID entities.PolicyID
		if isInternal {
			policyID = internalPolicy
		} else {
			policyID = externalPolicy
		}

		// Apply the appropriate policy
		return RequirePolicy(policyUC, policyID)(c)
	}
}

// isIPInCIDR checks if an IP address is within a CIDR range
func isIPInCIDR(ipStr, cidr string) bool {
	// Simplified implementation - in production use proper IP parsing
	// This is a placeholder
	return false
}

// ResourceBasedPolicy creates a middleware that applies policies based on resource patterns
func ResourceBasedPolicy(
	policyUC *use_cases.PolicyUseCase,
	resourcePolicies map[string]entities.PolicyID, // path pattern -> policy ID
) fiber.Handler {
	return func(c fiber.Ctx) error {
		path := c.Path()

		// Find matching resource policy
		for pattern, policyID := range resourcePolicies {
			if strings.Contains(path, pattern) || strings.HasPrefix(path, pattern) {
				return RequirePolicy(policyUC, policyID)(c)
			}
		}

		// No specific policy found, allow
		return c.Next()
	}
}

// MultiPolicy creates a middleware that evaluates multiple policies
func MultiPolicy(
	policyUC *use_cases.PolicyUseCase,
	policyIDs []entities.PolicyID,
	requireAll bool, // If true, all policies must pass; if false, any policy passing is sufficient
) fiber.Handler {
	return func(c fiber.Ctx) error {
		policyContext := buildPolicyContext(c)

		allowed := false
		var reasons []string

		for _, policyID := range policyIDs {
			evalReq := &dto.PolicyEvaluationRequest{
				PolicyID: policyID,
				Context:  *policyContext,
			}

			evalResp, err := policyUC.EvaluatePolicy(context.Background(), evalReq)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error":     "Policy evaluation failed",
					"code":      "POLICY_EVALUATION_ERROR",
					"message":   err.Error(),
					"policy_id": policyID,
				})
			}

			if requireAll {
				if !evalResp.Allowed {
					return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
						"error":     "Policy violation",
						"code":      "POLICY_DENIED",
						"message":   evalResp.Reason,
						"policy_id": policyID,
					})
				}
			} else {
				if evalResp.Allowed {
					allowed = true
					break
				}
				reasons = append(reasons, evalResp.Reason)
			}
		}

		if !requireAll && !allowed {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error":   "All policies denied access",
				"code":    "ALL_POLICIES_DENIED",
				"reasons": reasons,
			})
		}

		return c.Next()
	}
}

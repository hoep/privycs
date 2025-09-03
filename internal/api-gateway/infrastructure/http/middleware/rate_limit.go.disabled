package middleware

import (
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/hoep/privycs/internal/api-gateway/application/dto"
	"github.com/hoep/privycs/internal/api-gateway/application/use_cases"
	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
)

// RateLimitConfig represents rate limiting middleware configuration
type RateLimitConfig struct {
	RateLimitUseCase *use_cases.RateLimitUseCase
	Enabled          bool
	DefaultLimit     int64
	DefaultWindow    time.Duration
	KeyGenerator     func(c fiber.Ctx) string
	SkipPaths        []string
	OnLimitReached   fiber.Handler
	Headers          bool // Add rate limit headers to response
}

// NewRateLimitMiddleware creates a new rate limiting middleware
func NewRateLimitMiddleware(config *RateLimitConfig) fiber.Handler {
	// Set defaults
	if config.KeyGenerator == nil {
		config.KeyGenerator = defaultKeyGenerator
	}
	if config.OnLimitReached == nil {
		config.OnLimitReached = defaultLimitReachedHandler
	}
	if config.DefaultLimit <= 0 {
		config.DefaultLimit = 100
	}
	if config.DefaultWindow <= 0 {
		config.DefaultWindow = time.Minute
	}

	return func(c fiber.Ctx) error {
		// Skip if rate limiting is disabled
		if !config.Enabled {
			return c.Next()
		}

		// Skip for certain paths
		path := c.Path()
		for _, skipPath := range config.SkipPaths {
			if path == skipPath || (len(path) >= len(skipPath) && path[:len(skipPath)] == skipPath) {
				return c.Next()
			}
		}

		// Generate rate limit key
		key := entities.RateLimitKey(config.KeyGenerator(c))

		// Check rate limit
		checkReq := &dto.RateLimitCheckRequest{
			Key:   key,
			Count: 1,
		}

		checkResp, err := config.RateLimitUseCase.CheckRateLimit(context.Background(), checkReq)
		if err != nil {
			// On error, allow request but log error
			// TODO: Add proper logging
			return c.Next()
		}

		// Set rate limit headers
		if config.Headers {
			c.Set("X-RateLimit-Limit", fmt.Sprintf("%d", checkResp.Status.Limit))
			c.Set("X-RateLimit-Remaining", fmt.Sprintf("%d", checkResp.Status.Remaining))
			c.Set("X-RateLimit-Reset", checkResp.Status.ResetAt.Format(time.RFC3339))

			if checkResp.Status.Blocked {
				c.Set("X-RateLimit-Blocked-Until", checkResp.Status.BlockedUntil.Format(time.RFC3339))
			}
		}

		// Check if request is allowed
		if !checkResp.Allowed {
			// Set retry-after header
			if checkResp.RetryAfter > 0 {
				c.Set("Retry-After", fmt.Sprintf("%.0f", checkResp.RetryAfter.Seconds()))
			}

			// Call custom handler if request is rate limited
			return config.OnLimitReached(c)
		}

		return c.Next()
	}
}

// defaultKeyGenerator generates rate limit keys based on user or IP
func defaultKeyGenerator(c fiber.Ctx) string {
	// Try to get authenticated user first
	if user, ok := GetUserFromContext(c); ok {
		return fmt.Sprintf("user:%s", user.UserID)
	}

	// Fallback to IP-based rate limiting
	ip := c.IP()
	if realIP := c.Locals("real_ip"); realIP != nil {
		if realIPStr, ok := realIP.(string); ok {
			ip = realIPStr
		}
	}

	return fmt.Sprintf("ip:%s", ip)
}

// defaultLimitReachedHandler handles rate limit exceeded responses
func defaultLimitReachedHandler(c fiber.Ctx) error {
	return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
		"error":   "Rate limit exceeded",
		"code":    "RATE_LIMIT_EXCEEDED",
		"message": "Too many requests, please try again later",
	})
}

// IPBasedKeyGenerator creates a key generator based on IP address
func IPBasedKeyGenerator(c fiber.Ctx) string {
	ip := c.IP()
	if realIP := c.Locals("real_ip"); realIP != nil {
		if realIPStr, ok := realIP.(string); ok {
			ip = realIPStr
		}
	}
	return fmt.Sprintf("ip:%s", ip)
}

// UserBasedKeyGenerator creates a key generator based on authenticated user
func UserBasedKeyGenerator(c fiber.Ctx) string {
	if user, ok := GetUserFromContext(c); ok {
		return fmt.Sprintf("user:%s", user.UserID)
	}
	// Fallback to IP if user not authenticated
	return IPBasedKeyGenerator(c)
}

// PathBasedKeyGenerator creates a key generator based on request path
func PathBasedKeyGenerator(prefix string) func(c fiber.Ctx) string {
	return func(c fiber.Ctx) string {
		path := c.Path()
		key := fmt.Sprintf("%s:path:%s", prefix, path)

		// Add user context if available
		if user, ok := GetUserFromContext(c); ok {
			key = fmt.Sprintf("%s:user:%s", key, user.UserID)
		} else {
			// Add IP if user not authenticated
			ip := c.IP()
			if realIP := c.Locals("real_ip"); realIP != nil {
				if realIPStr, ok := realIP.(string); ok {
					ip = realIPStr
				}
			}
			key = fmt.Sprintf("%s:ip:%s", key, ip)
		}

		return key
	}
}

// EndpointBasedKeyGenerator creates a key generator based on method and path
func EndpointBasedKeyGenerator(c fiber.Ctx) string {
	method := c.Method()
	path := c.Path()
	key := fmt.Sprintf("endpoint:%s:%s", method, path)

	// Add user context if available
	if user, ok := GetUserFromContext(c); ok {
		key = fmt.Sprintf("%s:user:%s", key, user.UserID)
	} else {
		// Add IP if user not authenticated
		ip := c.IP()
		if realIP := c.Locals("real_ip"); realIP != nil {
			if realIPStr, ok := realIP.(string); ok {
				ip = realIPStr
			}
		}
		key = fmt.Sprintf("%s:ip:%s", key, ip)
	}

	return key
}

// CreateRateLimitMiddleware creates a rate limit middleware with custom configuration
func CreateRateLimitMiddleware(
	rateLimitUC *use_cases.RateLimitUseCase,
	limit int64,
	window time.Duration,
	keyGen func(c fiber.Ctx) string,
) fiber.Handler {
	config := &RateLimitConfig{
		RateLimitUseCase: rateLimitUC,
		Enabled:          true,
		DefaultLimit:     limit,
		DefaultWindow:    window,
		KeyGenerator:     keyGen,
		Headers:          true,
	}

	return NewRateLimitMiddleware(config)
}

// CreatePerIPRateLimit creates a rate limiter based on IP address
func CreatePerIPRateLimit(rateLimitUC *use_cases.RateLimitUseCase, limit int64, window time.Duration) fiber.Handler {
	return CreateRateLimitMiddleware(rateLimitUC, limit, window, IPBasedKeyGenerator)
}

// CreatePerUserRateLimit creates a rate limiter based on authenticated user
func CreatePerUserRateLimit(rateLimitUC *use_cases.RateLimitUseCase, limit int64, window time.Duration) fiber.Handler {
	return CreateRateLimitMiddleware(rateLimitUC, limit, window, UserBasedKeyGenerator)
}

// CreatePerEndpointRateLimit creates a rate limiter based on endpoint
func CreatePerEndpointRateLimit(rateLimitUC *use_cases.RateLimitUseCase, limit int64, window time.Duration) fiber.Handler {
	return CreateRateLimitMiddleware(rateLimitUC, limit, window, EndpointBasedKeyGenerator)
}

// RateLimitGroup applies different rate limits to different route groups
type RateLimitGroup struct {
	rateLimitUC *use_cases.RateLimitUseCase
	rules       []RateLimitRule
}

// RateLimitRule represents a rate limiting rule
type RateLimitRule struct {
	PathPrefix   string
	Method       string
	Limit        int64
	Window       time.Duration
	KeyGenerator func(c fiber.Ctx) string
}

// NewRateLimitGroup creates a new rate limit group
func NewRateLimitGroup(rateLimitUC *use_cases.RateLimitUseCase) *RateLimitGroup {
	return &RateLimitGroup{
		rateLimitUC: rateLimitUC,
		rules:       make([]RateLimitRule, 0),
	}
}

// AddRule adds a rate limiting rule to the group
func (rlg *RateLimitGroup) AddRule(rule RateLimitRule) *RateLimitGroup {
	if rule.KeyGenerator == nil {
		rule.KeyGenerator = UserBasedKeyGenerator
	}
	rlg.rules = append(rlg.rules, rule)
	return rlg
}

// Middleware returns the middleware handler for the group
func (rlg *RateLimitGroup) Middleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		path := c.Path()
		method := c.Method()

		// Find matching rule
		for _, rule := range rlg.rules {
			if (rule.PathPrefix == "" || (len(path) >= len(rule.PathPrefix) && path[:len(rule.PathPrefix)] == rule.PathPrefix)) &&
				(rule.Method == "" || rule.Method == method) {

				// Apply this rule
				key := entities.RateLimitKey(rule.KeyGenerator(c))

				checkReq := &dto.RateLimitCheckRequest{
					Key:   key,
					Count: 1,
				}

				checkResp, err := rlg.rateLimitUC.CheckRateLimit(context.Background(), checkReq)
				if err != nil {
					// On error, allow request but log error
					return c.Next()
				}

				// Set rate limit headers
				c.Set("X-RateLimit-Limit", fmt.Sprintf("%d", checkResp.Status.Limit))
				c.Set("X-RateLimit-Remaining", fmt.Sprintf("%d", checkResp.Status.Remaining))
				c.Set("X-RateLimit-Reset", checkResp.Status.ResetAt.Format(time.RFC3339))

				// Check if request is allowed
				if !checkResp.Allowed {
					if checkResp.RetryAfter > 0 {
						c.Set("Retry-After", fmt.Sprintf("%.0f", checkResp.RetryAfter.Seconds()))
					}

					return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
						"error":   "Rate limit exceeded",
						"code":    "RATE_LIMIT_EXCEEDED",
						"message": fmt.Sprintf("Rate limit exceeded for %s %s", method, rule.PathPrefix),
					})
				}

				break // Apply only the first matching rule
			}
		}

		return c.Next()
	}
}

// BurstRateLimit creates a middleware that allows bursts up to a limit
func BurstRateLimit(rateLimitUC *use_cases.RateLimitUseCase, burstLimit int64, sustainedLimit int64, window time.Duration) fiber.Handler {
	return func(c fiber.Ctx) error {
		key := entities.RateLimitKey(UserBasedKeyGenerator(c))

		// Check burst limit first
		burstKey := entities.RateLimitKey(fmt.Sprintf("burst:%s", key))
		burstReq := &dto.RateLimitCheckRequest{
			Key:   burstKey,
			Count: 1,
		}

		burstResp, err := rateLimitUC.CheckRateLimit(context.Background(), burstReq)
		if err == nil && !burstResp.Allowed {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error":   "Burst rate limit exceeded",
				"code":    "BURST_RATE_LIMIT_EXCEEDED",
				"message": "Too many requests in a short time",
			})
		}

		// Check sustained limit
		sustainedReq := &dto.RateLimitCheckRequest{
			Key:   key,
			Count: 1,
		}

		sustainedResp, err := rateLimitUC.CheckRateLimit(context.Background(), sustainedReq)
		if err != nil {
			return c.Next()
		}

		// Set headers based on more restrictive limit
		var limit, remaining int64
		var resetAt time.Time

		if burstResp != nil && burstResp.Status.Remaining < sustainedResp.Status.Remaining {
			limit = burstResp.Status.Limit
			remaining = burstResp.Status.Remaining
			resetAt = burstResp.Status.ResetAt
		} else {
			limit = sustainedResp.Status.Limit
			remaining = sustainedResp.Status.Remaining
			resetAt = sustainedResp.Status.ResetAt
		}

		c.Set("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
		c.Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
		c.Set("X-RateLimit-Reset", resetAt.Format(time.RFC3339))

		if !sustainedResp.Allowed {
			if sustainedResp.RetryAfter > 0 {
				c.Set("Retry-After", fmt.Sprintf("%.0f", sustainedResp.RetryAfter.Seconds()))
			}

			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error":   "Rate limit exceeded",
				"code":    "RATE_LIMIT_EXCEEDED",
				"message": "Sustained rate limit exceeded",
			})
		}

		return c.Next()
	}
}

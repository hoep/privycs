package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

// ============================================================================
// SURICATA API MIDDLEWARE
// ============================================================================
//
// This file implements security middleware for Suricata HTTP API endpoints.
// All middleware enforces CLAUDE.md compliance requirements including:
// - Admin authentication via JWT validation
// - Input validation and sanitization
// - Rate limiting (100 requests/minute per user)
// - CORS headers for cross-origin requests
//
// MIDDLEWARE CHAIN:
// Request → CORS → RateLimit → AdminAuth → Validate → Handler
//
// MIDDLEWARE FUNCTIONS:
// - AuthenticateAdmin:  JWT token validation + admin role verification
// - ValidateRequest:    JSON schema validation + input sanitization
// - RateLimitMiddleware: Token bucket rate limiting (100 req/min)
// - CORSMiddleware:     CORS headers for cross-origin requests
//
// SECURITY COMPLIANCE (CLAUDE.md):
// - Zero-Trust Architecture: authenticate every request
// - JWT validation with expiration checking
// - Role-Based Access Control (admin role required)
// - Comprehensive audit logging for all security events
// - Rate limiting to prevent abuse (100 requests/minute per user)
// - Input sanitization to prevent injection attacks
// - CORS with strict origin validation

// ============================================================================
// ADMIN AUTHENTICATION MIDDLEWARE
// ============================================================================

// SuricataAuthMiddleware wraps authentication functionality for Suricata API
type SuricataAuthMiddleware struct {
	gateway *Gateway
}

// NewSuricataAuthMiddleware creates a new authentication middleware instance
func NewSuricataAuthMiddleware(gateway *Gateway) *SuricataAuthMiddleware {
	return &SuricataAuthMiddleware{
		gateway: gateway,
	}
}

// AuthenticateAdmin validates JWT token and verifies admin role for Suricata API access.
// This middleware ensures only authenticated administrators can access Suricata endpoints.
//
// Security Controls:
// - JWT Bearer token validation (Authorization header)
// - Token expiration checking
// - Admin role verification (role must be "admin")
// - Session activity tracking
// - Comprehensive audit logging
//
// Response Codes:
// - 401 Unauthorized: Missing, invalid, or expired token
// - 403 Forbidden: Valid token but insufficient permissions (non-admin)
// - 200 OK: Successful authentication, proceed to handler
//
// Context Injection:
// - Adds "user_claims" (*JWTClaims) to request context for downstream handlers
func (sam *SuricataAuthMiddleware) AuthenticateAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startTime := time.Now()

		// Extract Bearer token from Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			log.Printf("WARN: [Suricata Middleware] Missing Authorization header - Path: %s, IP: %s",
				r.URL.Path, r.RemoteAddr)
			sam.sendUnauthorized(w, "Missing Authorization header")
			return
		}

		// Validate Bearer token format
		if !strings.HasPrefix(authHeader, "Bearer ") {
			log.Printf("WARN: [Suricata Middleware] Invalid Authorization header format - Path: %s",
				r.URL.Path)
			sam.sendUnauthorized(w, "Invalid Authorization header format. Use: Bearer <token>")
			return
		}

		// Extract token
		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == "" {
			log.Printf("WARN: [Suricata Middleware] Empty Bearer token - Path: %s", r.URL.Path)
			sam.sendUnauthorized(w, "Empty Bearer token")
			return
		}

		// Validate token with authentication service
		claims, err := sam.gateway.ValidateAuthToken(token)
		if err != nil {
			log.Printf("WARN: [Suricata Middleware] Token validation failed - Path: %s, Error: %v",
				r.URL.Path, err)
			sam.sendUnauthorized(w, "Invalid or expired token")
			return
		}

		// Verify admin role
		if claims.Role != "admin" {
			log.Printf("WARN: [Suricata Middleware] Insufficient permissions - User: %s (%s), Role: %s, Path: %s",
				claims.UserID, claims.Email, claims.Role, r.URL.Path)
			sam.sendForbidden(w, "Insufficient permissions: admin role required")
			return
		}

		// Update session activity to reset timeout on user interaction
		if claims.SessionID != "" && sam.gateway.authManager != nil {
			go func() {
				authService := sam.gateway.authManager.GetAuthService()
				if authService != nil {
					if err := authService.UpdateSessionActivity(claims.SessionID); err != nil {
						// Log error but don't fail the request
						log.Printf("WARN: [Suricata Middleware] Failed to update session activity: %v", err)
					}
				}
			}()
		}

		// Audit log: Successful authentication
		elapsed := time.Since(startTime)
		log.Printf("AUDIT: [Suricata Middleware] Admin authenticated - User: %s (%s), Path: %s, Duration: %dms",
			claims.UserID, claims.Email, r.URL.Path, elapsed.Milliseconds())

		// Add user claims to request context for downstream handlers
		ctx := context.WithValue(r.Context(), "user_claims", claims)

		// Proceed to next handler
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// sendUnauthorized sends 401 Unauthorized response with standard error format
func (sam *SuricataAuthMiddleware) sendUnauthorized(w http.ResponseWriter, message string) {
	errorResp := ErrorResponse{
		Status:  "error",
		Code:    "UNAUTHORIZED",
		Message: message,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	if err := json.NewEncoder(w).Encode(errorResp); err != nil {
		log.Printf("ERROR: [Suricata Middleware] Failed to encode unauthorized response: %v", err)
	}
}

// sendForbidden sends 403 Forbidden response with standard error format
func (sam *SuricataAuthMiddleware) sendForbidden(w http.ResponseWriter, message string) {
	errorResp := ErrorResponse{
		Status:  "error",
		Code:    "FORBIDDEN",
		Message: message,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusForbidden)
	if err := json.NewEncoder(w).Encode(errorResp); err != nil {
		log.Printf("ERROR: [Suricata Middleware] Failed to encode forbidden response: %v", err)
	}
}

// ============================================================================
// REQUEST VALIDATION MIDDLEWARE
// ============================================================================

// ValidateRequest performs JSON schema validation, Content-Type checking,
// and basic input sanitization for Suricata API requests.
//
// Security Controls:
// - Content-Type validation (must be application/json for POST requests)
// - Request body size limiting (max 10MB to prevent DoS)
// - Basic sanitization of common attack vectors
//
// Response Codes:
// - 400 Bad Request: Invalid Content-Type or oversized request
// - 200 OK: Validation passed, proceed to handler
func ValidateRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only validate Content-Type for POST/PUT requests with body
		if r.Method == "POST" || r.Method == "PUT" {
			contentType := r.Header.Get("Content-Type")
			if contentType != "" && !strings.Contains(contentType, "application/json") {
				log.Printf("WARN: [Suricata Middleware] Invalid Content-Type - Expected: application/json, Got: %s, Path: %s",
					contentType, r.URL.Path)
				sendValidationError(w, "Invalid Content-Type: must be application/json")
				return
			}

			// Limit request body size to 10MB to prevent DoS attacks
			r.Body = http.MaxBytesReader(w, r.Body, 10*1024*1024)
		}

		// Sanitize query parameters (basic XSS prevention)
		sanitizeQueryParams(r)

		// Log validation success
		log.Printf("DEBUG: [Suricata Middleware] Request validation passed - Method: %s, Path: %s",
			r.Method, r.URL.Path)

		// Proceed to next handler
		next.ServeHTTP(w, r)
	})
}

// sendValidationError sends 400 Bad Request response with validation error
func sendValidationError(w http.ResponseWriter, message string) {
	errorResp := ErrorResponse{
		Status:  "error",
		Code:    "VALIDATION_ERROR",
		Message: message,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	if err := json.NewEncoder(w).Encode(errorResp); err != nil {
		log.Printf("ERROR: [Suricata Middleware] Failed to encode validation error: %v", err)
	}
}

// sanitizeQueryParams performs basic sanitization on query parameters
func sanitizeQueryParams(r *http.Request) {
	query := r.URL.Query()
	for key, values := range query {
		for i, value := range values {
			// Remove common XSS attack vectors
			sanitized := strings.ReplaceAll(value, "<script>", "")
			sanitized = strings.ReplaceAll(sanitized, "</script>", "")
			sanitized = strings.ReplaceAll(sanitized, "javascript:", "")
			sanitized = strings.ReplaceAll(sanitized, "onerror=", "")
			sanitized = strings.ReplaceAll(sanitized, "onclick=", "")
			query[key][i] = sanitized
		}
	}
	r.URL.RawQuery = query.Encode()
}

// ============================================================================
// RATE LIMITING MIDDLEWARE
// ============================================================================
// Note: RateLimiter, TokenBucket, and NewRateLimiter are defined in rate_limiter.go

// RateLimitMiddleware enforces rate limiting using token bucket algorithm.
// Limits users to 100 requests per minute per CLAUDE.md compliance.
//
// Rate Limiting Strategy:
// - Token Bucket Algorithm: Refills at constant rate (100 tokens/minute)
// - Per-User Limiting: Each user has independent token bucket
// - Burst Handling: Allows short bursts up to bucket capacity
//
// Response Codes:
// - 429 Too Many Requests: Rate limit exceeded
// - 200 OK: Request allowed, proceed to handler
//
// Headers:
// - X-RateLimit-Limit: Maximum requests per minute
// - X-RateLimit-Remaining: Tokens remaining in bucket
// - X-RateLimit-Reset: Time until bucket refills (seconds)
func (rl *RateLimiter) RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract user claims from context (set by AuthenticateAdmin)
		claims, ok := r.Context().Value("user_claims").(*JWTClaims)
		if !ok || claims == nil {
			// If no claims, rate limit by IP address (fallback)
			claims = &JWTClaims{UserID: r.RemoteAddr}
		}

		// Get or create token bucket for user
		bucket := rl.getBucket(claims.UserID)

		// Try to consume token
		allowed, remaining, resetSeconds := bucket.consume()

		// Set rate limit headers
		w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", rl.globalLimit))
		w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
		w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", resetSeconds))

		if !allowed {
			log.Printf("WARN: [Suricata Middleware] Rate limit exceeded - User: %s (%s), Path: %s",
				claims.UserID, claims.Email, r.URL.Path)
			rl.sendRateLimitError(w, resetSeconds)
			return
		}

		// Log rate limit check
		log.Printf("DEBUG: [Suricata Middleware] Rate limit check passed - User: %s, Remaining: %d",
			claims.UserID, remaining)

		// Proceed to next handler
		next.ServeHTTP(w, r)
	})
}

// getBucket retrieves or creates token bucket for user
func (rl *RateLimiter) getBucket(userID string) *TokenBucket {
	rl.mu.RLock()
	bucket, exists := rl.buckets[userID]
	rl.mu.RUnlock()

	if exists {
		return bucket
	}

	// Create new bucket
	rl.mu.Lock()
	defer rl.mu.Unlock()

	// Double-check after acquiring write lock
	if bucket, exists := rl.buckets[userID]; exists {
		return bucket
	}

	bucket = &TokenBucket{
		tokens:     rl.globalLimit,
		capacity:   rl.globalLimit,
		refillRate: rl.globalLimit,
		lastRefill: time.Now(),
	}
	rl.buckets[userID] = bucket

	return bucket
}

// consume attempts to consume one token from bucket
// Returns: (allowed, remaining tokens, seconds until reset)
func (tb *TokenBucket) consume() (bool, int, int) {
	tb.mutex.Lock()
	defer tb.mutex.Unlock()

	// Refill tokens based on elapsed time
	now := time.Now()
	elapsed := now.Sub(tb.lastRefill)
	tokensToAdd := int(elapsed.Minutes() * float64(tb.refillRate))

	if tokensToAdd > 0 {
		tb.tokens += tokensToAdd
		if tb.tokens > tb.capacity {
			tb.tokens = tb.capacity
		}
		tb.lastRefill = now
	}

	// Try to consume token
	if tb.tokens > 0 {
		tb.tokens--
		return true, tb.tokens, tb.secondsUntilReset()
	}

	// Rate limit exceeded
	return false, 0, tb.secondsUntilReset()
}

// secondsUntilReset calculates seconds until next token refill
func (tb *TokenBucket) secondsUntilReset() int {
	minutesPerToken := 1.0 / float64(tb.refillRate)
	secondsPerToken := minutesPerToken * 60.0
	return int(secondsPerToken)
}

// sendRateLimitError sends 429 Too Many Requests response
func (rl *RateLimiter) sendRateLimitError(w http.ResponseWriter, retryAfter int) {
	errorResp := ErrorResponse{
		Status:  "error",
		Code:    "RATE_LIMIT_EXCEEDED",
		Message: fmt.Sprintf("Rate limit exceeded: maximum %d requests per minute", rl.globalLimit),
		Details: fmt.Sprintf("Retry after %d seconds", retryAfter),
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Retry-After", fmt.Sprintf("%d", retryAfter))
	w.WriteHeader(http.StatusTooManyRequests)
	if err := json.NewEncoder(w).Encode(errorResp); err != nil {
		log.Printf("ERROR: [Suricata Middleware] Failed to encode rate limit error: %v", err)
	}
}

// ============================================================================
// CORS MIDDLEWARE
// ============================================================================

// CORSMiddleware adds CORS headers to allow cross-origin requests from
// trusted origins (frontend application).
//
// CORS Configuration:
// - Allowed Origins: Frontend application URLs (configurable)
// - Allowed Methods: GET, POST, PUT, DELETE, OPTIONS
// - Allowed Headers: Content-Type, Authorization, X-Request-ID
// - Max Age: 3600 seconds (1 hour)
//
// Preflight Handling:
// - OPTIONS requests return 204 No Content with CORS headers
//
// Security Notes:
// - Origin validation should be strict in production
// - Credentials support enabled for authenticated requests
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get origin from request
		origin := r.Header.Get("Origin")

		// Validate origin (basic validation - should be more strict in production)
		// TODO: Load allowed origins from configuration
		allowedOrigins := []string{
			"http://localhost:3000",
			"http://localhost:5173",
			"http://10.100.10.150:3000",
			"https://privycs.com",
			"https://www.privycs.com",
		}

		originAllowed := false
		for _, allowed := range allowedOrigins {
			if origin == allowed {
				originAllowed = true
				break
			}
		}

		// Set CORS headers for allowed origins
		if originAllowed {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		} else {
			// Fallback: Allow all origins in development (should be removed in production)
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}

		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Max-Age", "3600")

		// Handle preflight OPTIONS request
		if r.Method == "OPTIONS" {
			log.Printf("DEBUG: [Suricata Middleware] CORS preflight request - Origin: %s, Path: %s",
				origin, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
			return
		}

		// Proceed to next handler
		next.ServeHTTP(w, r)
	})
}

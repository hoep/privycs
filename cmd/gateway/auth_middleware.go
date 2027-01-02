package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// AuthMiddleware handles JWT Bearer token authentication for API endpoints
type AuthMiddleware struct {
	gateway *Gateway
}

// NewAuthMiddleware creates a new authentication middleware instance
func NewAuthMiddleware(gateway *Gateway) *AuthMiddleware {
	return &AuthMiddleware{
		gateway: gateway,
	}
}

// RequireAuthentication middleware validates JWT Bearer tokens
// respondJSON encodes and sends JSON response, logging any encoding errors
func (am *AuthMiddleware) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error("Failed to encode JSON response: %v", err)
	}
}

func (am *AuthMiddleware) RequireAuthentication(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Handle OPTIONS for CORS preflight - no authentication required
		if r.Method == http.MethodOptions {
			origin := r.Header.Get("Origin")
			if origin != "" && checkOrigin(r) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.WriteHeader(http.StatusOK)
			return
		}

		// Extract token from: 1) Authorization header (API clients), 2) httpOnly cookie (browser)
		var token string
		authHeader := r.Header.Get("Authorization")
		if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
			token = strings.TrimPrefix(authHeader, "Bearer ")
		}

		// Fallback: read from httpOnly cookie (browser clients)
		if token == "" {
			if cookie, err := r.Cookie("auth-token"); err == nil && cookie.Value != "" {
				token = cookie.Value
				// CSRF protection: cookie-based auth requires X-Requested-With header
				// on state-changing requests (POST/PUT/DELETE). Browsers enforce CORS
				// preflight for custom headers, preventing cross-origin CSRF.
				if r.Method != "GET" && r.Method != "HEAD" && r.Method != "OPTIONS" {
					if r.Header.Get("X-Requested-With") == "" {
						am.sendUnauthorized(w, "Missing X-Requested-With header (CSRF protection)")
						return
					}
				}
			}
		}

		if token == "" {
			am.sendUnauthorized(w, "Missing authentication (no Bearer token or auth cookie)")
			return
		}

		// Check if token is an API key (starts with "pvcs_")
		if strings.HasPrefix(token, "pvcs_") {
			db := am.gateway.connectionPool.GetDB()
			userID, email, role, scopes, err := validateAPIKey(r.Context(), db, token)
			if err != nil {
				am.sendUnauthorized(w, "Invalid or expired API key")
				return
			}

			// 'tv' device tokens (issued by TV device-code enrollment) are
			// scoped strictly read-only to the connect config-pull endpoints.
			// Reject them on any other route or non-GET method -- a TV never
			// manages, creates, or deletes anything.
			for _, s := range scopes {
				if s == "tv" {
					if r.Method != http.MethodGet ||
						!strings.HasPrefix(r.URL.Path, "/api/v1/connect/my-configs") {
						am.sendForbidden(w, "This device token is read-only and limited to config retrieval")
						return
					}
					break
				}
			}

			// The key's scope narrows its owner's rights; see api_key_scopes.go.
			if !apiKeyScopeAllowsMethod(scopes, r.Method) {
				am.sendForbidden(w, "This API key is read-only")
				return
			}

			// Build JWTClaims-compatible object for downstream handlers
			claims := &JWTClaims{
				UserID:        userID,
				Email:         email,
				Role:          role,
				SecurityLevel: "api_key",
			}

			// Store scopes in context for the admin-route check in enforceRole
			ctx := withAuthenticatedUser(r.Context(), claims)
			ctx = context.WithValue(ctx, ctxKeyAPIKeyScopes, scopes)
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		// Validate token with authentication service (JWT path)
		claims, err := am.gateway.ValidateSessionToken(r.Context(), token)
		if err != nil {
			am.sendUnauthorized(w, "Invalid or expired token")
			return
		}

		// Note that the session is in use. It is found by its token; the
		// session id in the claims names no row.
		if claims.SessionID != "" && am.gateway.authManager != nil {
			go func() {
				authService := am.gateway.authManager.GetAuthService()
				if authService != nil {
					if err := authService.UpdateSessionActivity(context.Background(), token); err != nil {
						// Log error but don't fail the request
						logger.Info("Failed to update session activity: %v", err)
					}
				}
			}()
		}

		// Add user claims to request context
		ctx := withAuthenticatedUser(r.Context(), claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// RequireRole middleware validates user role permissions
func (am *AuthMiddleware) RequireRole(allowedRoles ...string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return am.RequireAuthentication(func(w http.ResponseWriter, r *http.Request) {
			am.enforceRole(w, r, allowedRoles, next)
		})
	}
}

// enforceRole is the gateway's authorization gate. Every Require* variant reaches
// it through RequireRole, and it runs inside RequireAuthentication -- so the
// account has already proved who it is, and a refusal here is a genuine
// authorization decision rather than unauthenticated traffic.
//
// It is a named method rather than a closure so the gate can be tested directly:
// reaching it through the middleware chain requires a valid token, which is a
// large amount of setup for the one decision that matters.
func (am *AuthMiddleware) enforceRole(
	w http.ResponseWriter,
	r *http.Request,
	allowedRoles []string,
	next http.HandlerFunc,
) {
	claims, ok := r.Context().Value(ctxKeyUserClaims).(*JWTClaims)
	if !ok {
		am.sendForbidden(w, "Failed to retrieve user claims")
		// A refusal is the one authorization outcome worth recording; see
		// audit_authorization.go.
		recordAuthorizationDenial(am.authorizationAuditDB(), r, nil,
			authzDenialNoClaims, allowedRoles)
		return
	}

	for _, allowedRole := range allowedRoles {
		if claims.Role == allowedRole {
			if scopes, isKey := apiKeyScopesFromContext(r.Context()); isKey && !apiKeyScopeAllowsRoles(scopes, allowedRoles) {
				am.sendForbidden(w, "This API key lacks the admin scope")
				recordAuthorizationDenial(am.authorizationAuditDB(), r, claims,
					authzDenialKeyScope, allowedRoles)
				return
			}
			next.ServeHTTP(w, r)
			return
		}
	}

	am.sendForbidden(w, "Insufficient permissions for this endpoint")
	recordAuthorizationDenial(am.authorizationAuditDB(), r, claims,
		authzDenialRoleNotAllowed, allowedRoles)
}

// authorizationAuditDB returns the database handle for authorization audit rows,
// or nil when the middleware has no gateway wired (as in the narrower tests).
// recordAuthorizationDenial treats a nil handle as "do not record".
func (am *AuthMiddleware) authorizationAuditDB() *sql.DB {
	if am.gateway == nil || am.gateway.dbManager == nil {
		return nil
	}
	return am.gateway.dbManager.GetDB()
}

// RequireAdmin middleware restricts access to admin users only
func (am *AuthMiddleware) RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return am.RequireRole("admin")(next)
}

// RequireSystemOrAdmin middleware allows system and admin users
func (am *AuthMiddleware) RequireSystemOrAdmin(next http.HandlerFunc) http.HandlerFunc {
	return am.RequireRole("admin", "system")(next)
}

// RequireUserOrAdmin middleware allows user and admin roles (for self-service endpoints)
func (am *AuthMiddleware) RequireUserOrAdmin(next http.HandlerFunc) http.HandlerFunc {
	return am.RequireRole("admin", "user")(next)
}

// RequireAPIAccess middleware allows admin and api roles (for read-only data endpoints)
func (am *AuthMiddleware) RequireAPIAccess(next http.HandlerFunc) http.HandlerFunc {
	return am.RequireRole("admin", "api")(next)
}

// LocalOrAPIAccess lets a program on this host through without signing in and
// asks everyone else for RequireAPIAccess. nginx runs on this host too, so a
// request that came through a proxy does not count as local.
func (am *AuthMiddleware) LocalOrAPIAccess(next http.HandlerFunc) http.HandlerFunc {
	authenticated := am.RequireAPIAccess(next)
	return func(w http.ResponseWriter, r *http.Request) {
		if isDirectLocalRequest(r) {
			next(w, r)
			return
		}
		authenticated(w, r)
	}
}

// isDirectLocalRequest reports whether the request comes from this host and not
// through a proxy.
func isDirectLocalRequest(r *http.Request) bool {
	for _, header := range []string{"X-Forwarded-For", "X-Real-IP", "X-Forwarded-Proto", "Forwarded"} {
		if r.Header.Get(header) != "" {
			return false
		}
	}
	ip := net.ParseIP(peerIP(r))
	return ip != nil && ip.IsLoopback()
}

// RequireAnyRole middleware allows any valid authenticated role (admin, user, api)
func (am *AuthMiddleware) RequireAnyRole(next http.HandlerFunc) http.HandlerFunc {
	return am.RequireRole("admin", "user", "api")(next)
}

// RequireMFA middleware validates MFA verification status
func (am *AuthMiddleware) RequireMFA(next http.HandlerFunc) http.HandlerFunc {
	return am.RequireAuthentication(func(w http.ResponseWriter, r *http.Request) {
		// Get user claims from context
		claims, ok := r.Context().Value(ctxKeyUserClaims).(*JWTClaims)
		if !ok {
			am.sendForbidden(w, "Failed to retrieve user claims")
			return
		}

		// Check if MFA is verified for security-sensitive operations
		if !claims.MFAVerified {
			am.sendMFARequired(w, "MFA verification required for this operation")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// OptionalAuthentication middleware validates tokens if present but doesn't require them
func (am *AuthMiddleware) OptionalAuthentication(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		// Try Bearer token first
		authHeader := r.Header.Get("Authorization")

		if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
			token := strings.TrimPrefix(authHeader, "Bearer ")
			if token != "" {
				// Validate token if provided
				claims, err := am.gateway.ValidateSessionToken(r.Context(), token)
				if err == nil {
					// Update session activity to reset timeout on user interaction
					if claims.SessionID != "" && am.gateway.authManager != nil {
						go func() {
							authService := am.gateway.authManager.GetAuthService()
							if authService != nil {
								if err := authService.UpdateSessionActivity(context.Background(), claims.SessionID); err != nil {
									// Log error but don't fail the request
									logger.Info("Failed to update session activity: %v", err)
								}
							}
						}()
					}
					// Add valid claims to context
					ctx := withAuthenticatedUser(r.Context(), claims)
					r = r.WithContext(ctx)
				}
				// Continue even if token validation fails for optional auth
			}
		} else {
			// If no Bearer token, try to extract JWT from cookie (for OAuth)

			cookie, err := r.Cookie("auth-token")
			if err == nil && cookie.Value != "" {
				// Validate cookie token
				claims, err := am.gateway.ValidateSessionToken(r.Context(), cookie.Value)
				if err == nil {
					// Update session activity to reset timeout on user interaction
					if claims.SessionID != "" && am.gateway.authManager != nil {
						go func() {
							authService := am.gateway.authManager.GetAuthService()
							if authService != nil {
								if err := authService.UpdateSessionActivity(context.Background(), claims.SessionID); err != nil {
									// Log error but don't fail the request
									logger.Info("Failed to update session activity: %v", err)
								}
							}
						}()
					}
					// Add valid claims to context
					ctx := withAuthenticatedUser(r.Context(), claims)
					r = r.WithContext(ctx)
				}
				// Continue even if cookie token validation fails for optional auth
			}
		}

		next.ServeHTTP(w, r)
	}
}

// CORSMiddleware - DISABLED: nginx handles CORS headers
// nginx configuration already sets proper CORS headers for app.example.com
func (am *AuthMiddleware) CORSMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// CORS is handled by nginx - do not set additional headers here
		// This prevents duplicate CORS headers (*, https://app.privycs.com)

		// Handle preflight OPTIONS requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	}
}

// rateLimitBuckets tracks request counts per limit and IP for rate limiting
var rateLimitBuckets sync.Map // map[string]*rateBucket

type rateBucket struct {
	mu      sync.Mutex
	count   int
	resetAt time.Time
}

// rateLimitSweepEvery is how many requests pass between sweeps of
// rateLimitBuckets. The map is keyed by client IP and every new address adds an
// entry, so without a sweep it grows for the lifetime of the process -- one
// entry per address ever seen. A port scan or a botnet turns that into
// unbounded memory. Sweeping opportunistically on the request path keeps this
// free of background goroutines (which would leak in tests) and costs one
// Range every rateLimitSweepEvery requests.
const rateLimitSweepEvery = 1000

var rateLimitSweepCounter atomic.Uint64

// sweepRateLimitBuckets drops buckets whose window expired long enough ago that
// a returning client would start a fresh window anyway. grace keeps a bucket
// that is merely idle between two requests inside the same window.
func sweepRateLimitBuckets(now time.Time, grace time.Duration) int {
	removed := 0
	rateLimitBuckets.Range(func(key, val any) bool {
		b, ok := val.(*rateBucket)
		if !ok {
			rateLimitBuckets.Delete(key)
			removed++
			return true
		}
		b.mu.Lock()
		stale := now.Sub(b.resetAt) > grace
		b.mu.Unlock()
		if stale {
			rateLimitBuckets.Delete(key)
			removed++
		}
		return true
	})
	return removed
}

// maybeSweepRateLimitBuckets runs a sweep on every rateLimitSweepEvery-th call.
func maybeSweepRateLimitBuckets(now time.Time) {
	if rateLimitSweepCounter.Add(1)%rateLimitSweepEvery != 0 {
		return
	}
	if n := sweepRateLimitBuckets(now, 10*time.Minute); n > 0 {
		logger.Debug("rate limiter: swept %d stale IP buckets", n)
	}
}

// RateLimitMiddleware implements per-IP rate limiting.
// Default: 100 req/min. Auth endpoints should use AuthRateLimitMiddleware (stricter).
func (am *AuthMiddleware) RateLimitMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return am.rateLimitHandler(next, 100, time.Minute)
}

// AuthRateLimitMiddleware implements stricter rate limiting for auth endpoints.
// 30 requests per minute per IP to prevent brute force attacks.
func (am *AuthMiddleware) AuthRateLimitMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return am.rateLimitHandler(next, authRateLimitPerMinute, time.Minute)
}

// authRateLimitPerMinute is the per-IP budget of the login and refresh
// endpoints; it is never replaced by the per-user budget.
const authRateLimitPerMinute = 30

func (am *AuthMiddleware) rateLimitHandler(next http.HandlerFunc, maxReqs int, window time.Duration) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// trustedClientIP strips the source port and only believes
		// X-Forwarded-For from a trusted proxy. Taking r.RemoteAddr raw gave
		// every TCP connection its own bucket (the port differs each time), and
		// believing the header unconditionally let a caller pick its own key.
		ip := trustedClientIP(r)
		// One bucket per limit and IP. A shared bucket let ordinary API calls
		// (100/min) use up the 30/min of the login and refresh endpoints, so a
		// busy console session locked its own IP out of signing in.
		key := fmt.Sprintf("%d/%s|%s", maxReqs, window, ip)
		// The general API budget (not the stricter auth one) is per user for a
		// signed-in request, so users behind one address do not share it.
		if maxReqs != authRateLimitPerMinute {
			if uid := am.rateLimitSubject(r); uid != "" {
				maxReqs = userRateLimitPerMinute
				key = fmt.Sprintf("%d/%s|user:%s", maxReqs, window, uid)
			}
		}

		now := time.Now()
		maybeSweepRateLimitBuckets(now)
		val, _ := rateLimitBuckets.LoadOrStore(key, &rateBucket{count: 0, resetAt: now.Add(window)})
		bucket := val.(*rateBucket)

		// All reads and writes of count/resetAt happen under bucket.mu.
		// sync.Map protects the map's identity layer but not the per-bucket
		// fields, which are read and written by every request from a given
		// IP. Without this lock the race detector trips immediately, and in
		// production the count++ would lose updates under load.
		bucket.mu.Lock()
		if now.After(bucket.resetAt) {
			bucket.count = 0
			bucket.resetAt = now.Add(window)
		}
		bucket.count++
		over := bucket.count > maxReqs
		retryAfter := int(bucket.resetAt.Sub(now).Seconds())
		bucket.mu.Unlock()

		if over {
			logger.Info("SECURITY: API rate limit (%d/%s) exceeded for %s on %s", maxReqs, window, rateLimitLogKey(key), r.URL.Path)
			w.Header().Set("Retry-After", fmt.Sprintf("%d", retryAfter))
			respondWithError(w, http.StatusTooManyRequests, "Rate limit exceeded", nil)
			return
		}

		next.ServeHTTP(w, r)
	}
}

// LoggingMiddleware logs all API requests for audit purposes
func (am *AuthMiddleware) LoggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Get user claims if available
		var userID, userEmail string
		if claims, ok := r.Context().Value(ctxKeyUserClaims).(*JWTClaims); ok {
			userID = claims.UserID
			userEmail = claims.Email
		}

		// Log request for audit trail
		logger.Info("API Request: %s %s | User: %s (%s) | IP: %s | UserAgent: %s",
			r.Method, r.URL.Path, userID, userEmail, r.RemoteAddr, r.UserAgent())

		next.ServeHTTP(w, r)
	}
}

// GetUserClaims extracts user claims from request context
func GetUserClaims(r *http.Request) (*JWTClaims, bool) {
	claims, ok := r.Context().Value(ctxKeyUserClaims).(*JWTClaims)
	return claims, ok
}

// IsAuthenticated checks if request has valid authentication
func IsAuthenticated(r *http.Request) bool {
	_, ok := GetUserClaims(r)
	return ok
}

// HasRole checks if authenticated user has specific role
func HasRole(r *http.Request, role string) bool {
	claims, ok := GetUserClaims(r)
	if !ok {
		return false
	}
	return claims.Role == role
}

// IsAdmin checks if authenticated user is admin
func IsAdmin(r *http.Request) bool {
	return HasRole(r, "admin")
}

// IsSystemUser checks if authenticated user is system user
func IsSystemUser(r *http.Request) bool {
	return HasRole(r, "system")
}

// Helper methods for consistent error responses

func (am *AuthMiddleware) sendUnauthorized(w http.ResponseWriter, message string) {
	am.sendErrorResponse(w, http.StatusUnauthorized, "unauthorized", message)
}

func (am *AuthMiddleware) sendForbidden(w http.ResponseWriter, message string) {
	am.sendErrorResponse(w, http.StatusForbidden, "forbidden", message)
}

func (am *AuthMiddleware) sendMFARequired(w http.ResponseWriter, message string) {
	response := map[string]interface{}{
		"success":     false,
		"error":       "mfa_required",
		"message":     message,
		"mfa_methods": []string{"totp", "webauthn"},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusForbidden)
	am.respondJSON(w, response)
}

func (am *AuthMiddleware) sendErrorResponse(w http.ResponseWriter, statusCode int, errorType, message string) {
	response := map[string]interface{}{
		"success": false,
		"error":   errorType,
		"message": message,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	am.respondJSON(w, response)
}

// Security headers middleware for additional protection
func (am *AuthMiddleware) SecurityHeadersMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Security headers as per OWASP recommendations
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")

		next.ServeHTTP(w, r)
	}
}

// withAuthenticatedUser stores the verified claims and, derived from them, the
// plain user keys (user_id, user_email, username, user). Handlers across the
// gateway read those keys for attribution, but until now only the claims were
// stored: every created_by stayed empty and every action was logged as
// "system" or "unknown". The values come from the verified claims only.
func withAuthenticatedUser(ctx context.Context, claims *JWTClaims) context.Context {
	ctx = context.WithValue(ctx, ctxKeyUserClaims, claims)
	if claims == nil {
		return ctx
	}
	if a := auditedRequestFrom(ctx); a != nil {
		a.claims = claims
	}
	if claims.UserID != "" {
		ctx = context.WithValue(ctx, ctxKeyUserID, claims.UserID)
	}
	if claims.Email != "" {
		ctx = context.WithValue(ctx, ctxKeyUserEmail, claims.Email)
		ctx = context.WithValue(ctx, ctxKeyUsername, claims.Email)
		ctx = context.WithValue(ctx, ctxKeyUser, claims.Email)
	}
	return ctx
}

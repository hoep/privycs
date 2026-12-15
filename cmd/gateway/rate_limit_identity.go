package main

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v4"
)

// Signed-in console sessions get their own request budget per user. A per-IP
// budget made one busy console hit its limit on ordinary page changes, and put
// every user behind the same NAT address (a whole office) into one bucket.
const userRateLimitPerMinute = 600

// rateLimitSubject returns the user ID of a request that carries a JWT with a
// valid signature and expiry, or "" when it carries none. Only the signature
// and the expiry are checked (no session lookup): enough to key a rate-limit
// bucket, because a forged token cannot pass the signature check, so random
// tokens never get a fresh bucket. Authentication itself stays with
// RequireAuthentication. API keys (pvcs_) keep the per-IP budget.
func (am *AuthMiddleware) rateLimitSubject(r *http.Request) string {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if token == r.Header.Get("Authorization") {
		token = ""
	}
	if token == "" {
		if c, err := r.Cookie("auth-token"); err == nil {
			token = c.Value
		}
	}
	if token == "" || strings.HasPrefix(token, "pvcs_") || am.gateway == nil || am.gateway.authManager == nil {
		return ""
	}
	as := am.gateway.authManager.GetAuthService()
	if as == nil {
		return ""
	}
	return as.verifiedTokenSubject(token)
}

// verifiedTokenSubject checks signature and expiry of a login token and
// returns its user ID; "" when the token is not valid.
func (as *AuthService) verifiedTokenSubject(tokenString string) string {
	parsed, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(as.config.JWTSecret), nil
	})
	if err != nil || !parsed.Valid {
		return ""
	}
	if claims, ok := parsed.Claims.(*JWTClaims); ok {
		return claims.UserID
	}
	return ""
}

// rateLimitLogKey names the bucket in the log without its limit prefix.
func rateLimitLogKey(key string) string {
	if i := strings.Index(key, "|"); i >= 0 {
		return key[i+1:]
	}
	return key
}

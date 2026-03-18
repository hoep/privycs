package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

// timeNow is a variable for testing override
var timeNow = time.Now

// WebAccessProxyHandler handles reverse proxy requests for web access resources
type WebAccessProxyHandler struct {
	repo    *WebAccessRepository
	gateway *Gateway
}

// NewWebAccessProxyHandler creates a new proxy handler
func NewWebAccessProxyHandler(gateway *Gateway, repo *WebAccessRepository) *WebAccessProxyHandler {
	return &WebAccessProxyHandler{
		repo:    repo,
		gateway: gateway,
	}
}

// ServeHTTP handles incoming requests and proxies them to internal targets
func (h *WebAccessProxyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	host := r.Host
	// Strip port if present
	if idx := strings.LastIndex(host, ":"); idx != -1 {
		host = host[:idx]
	}

	// Look up resource from in-memory cache
	resource := h.repo.GetResourceByHost(host)
	if resource == nil {
		// Not a known web access host - return 404
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}

	// Authenticate via cookie
	token := ""
	if cookie, err := r.Cookie("auth-token"); err == nil {
		token = cookie.Value
	}

	if token == "" {
		// Redirect to login with return URL
		redirectURL := fmt.Sprintf("https://%s%s", r.Host, r.RequestURI)
		loginURL := fmt.Sprintf("/login?redirect=%s", url.QueryEscape(redirectURL))
		http.Redirect(w, r, loginURL, http.StatusTemporaryRedirect)
		return
	}

	// Validate token
	claims, err := h.gateway.ValidateAuthToken(token)
	if err != nil {
		// Invalid token - redirect to login
		redirectURL := fmt.Sprintf("https://%s%s", r.Host, r.RequestURI)
		loginURL := fmt.Sprintf("/login?redirect=%s", url.QueryEscape(redirectURL))
		http.Redirect(w, r, loginURL, http.StatusTemporaryRedirect)
		return
	}

	// Check MFA requirement
	if resource.RequireMFA && !claims.MFAVerified {
		http.Error(w, "MFA verification required", http.StatusForbidden)
		return
	}

	// Check ACL (allowed users/groups)
	if !h.isUserAllowed(claims, resource) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	// Build target URL
	targetURL := &url.URL{
		Scheme: resource.TargetProtocol,
		Host:   fmt.Sprintf("%s:%d", resource.TargetHost, resource.TargetPort),
	}

	// Create reverse proxy
	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	// Custom director for forwarding headers
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)

		// Set forwarding headers
		req.Header.Set("X-Forwarded-For", r.RemoteAddr)
		req.Header.Set("X-Forwarded-Host", r.Host)
		req.Header.Set("X-Forwarded-Proto", "https")
		req.Header.Set("X-Real-IP", r.RemoteAddr)
		req.Header.Set("X-Privycs-User", claims.Email)
		req.Header.Set("X-Privycs-UserID", claims.UserID)

		// Apply custom headers
		for key, value := range resource.CustomHeaders {
			req.Header.Set(key, value)
		}

		// Preserve original host if configured
		if resource.PreserveHost {
			req.Host = r.Host
		}
	}

	// WebSocket upgrade support
	if isWebSocketUpgrade(r) {
		proxy.ModifyResponse = nil // Let WebSocket through unmodified
	}

	// Custom error handler for branded error page when target is unreachable
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("[WebAccess] Proxy error for %s -> %s: %v", host, targetURL.String(), err)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusBadGateway)
		fmt.Fprintf(w, `<!DOCTYPE html>
<html><head><title>Service Unavailable</title>
<style>body{font-family:sans-serif;display:flex;align-items:center;justify-content:center;height:100vh;margin:0;background:#f9fafb}
.card{text-align:center;padding:3rem;border-radius:12px;background:#fff;box-shadow:0 1px 3px rgba(0,0,0,.1)}
h1{color:#ef4444;margin-bottom:.5rem}p{color:#6b7280}</style></head>
<body><div class="card"><h1>502 Bad Gateway</h1>
<p>The target service at <strong>%s</strong> is currently unreachable.</p>
<p>Resource: %s</p></div></body></html>`, resource.TargetHost, resource.Name)
	}

	proxy.ServeHTTP(w, r)
}

// isUserAllowed checks if the authenticated user is allowed to access the resource
func (h *WebAccessProxyHandler) isUserAllowed(claims *JWTClaims, resource *WebAccessResource) bool {
	// Admin always has access
	if claims.Role == "admin" {
		return true
	}

	// If no ACL restrictions, allow all authenticated users
	if len(resource.AllowedUserIDs) == 0 && len(resource.AllowedGroupIDs) == 0 {
		return true
	}

	// Check user ID
	for _, uid := range resource.AllowedUserIDs {
		if uid == claims.UserID {
			return true
		}
	}

	// Group check would require DB lookup - for now, user-based ACL is sufficient
	// Group integration can be added when needed
	return false
}

// isWebSocketUpgrade checks if the request is a WebSocket upgrade
func isWebSocketUpgrade(r *http.Request) bool {
	return strings.EqualFold(r.Header.Get("Connection"), "Upgrade") &&
		strings.EqualFold(r.Header.Get("Upgrade"), "websocket")
}

// IsWebAccessHost checks if a hostname matches any configured web access domain
// Used by the main router to distinguish web access requests from API requests
func (h *WebAccessProxyHandler) IsWebAccessHost(host string) bool {
	// Strip port
	if idx := strings.LastIndex(host, ":"); idx != -1 {
		host = host[:idx]
	}
	return h.repo.GetResourceByHost(host) != nil
}

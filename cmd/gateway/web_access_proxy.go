package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// timeNow is a variable for testing override
var timeNow = time.Now

// rateLimitWindow is the sliding window for rate_limit_rpm (requests per minute).
const rateLimitWindow = time.Minute

// webAccessRateBucket tracks request timestamps for one (resource+principal) key.
type webAccessRateBucket struct {
	timestamps []time.Time
}

// WebAccessProxyHandler handles reverse proxy requests for web access resources
type WebAccessProxyHandler struct {
	repo    *repository.WebAccessRepository
	gateway *Gateway

	// groupMember answers "is this user in one of these groups"; nil means
	// h.repo.IsUserInAnyGroup. A field so tests need no database.
	groupMember func(ctx context.Context, userID string, groupIDs []string) (bool, error)

	// rateMu guards rateBuckets, the in-memory per-principal sliding-window
	// rate-limit state keyed by "<resourceID>:<userID|clientIP>".
	rateMu      sync.Mutex
	rateBuckets map[string]*webAccessRateBucket
}

// NewWebAccessProxyHandler creates a new proxy handler
func NewWebAccessProxyHandler(gateway *Gateway, repo *repository.WebAccessRepository) *WebAccessProxyHandler {
	return &WebAccessProxyHandler{
		repo:        repo,
		gateway:     gateway,
		rateBuckets: make(map[string]*webAccessRateBucket),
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
		// Unknown host (e.g. a typo'd subdomain that matches the wildcard nginx
		// vhost but no configured resource). Give a human the branded 404 page;
		// keep the JSON error for API/XHR clients that parse it.
		if clientWantsHTMLDocument(r) {
			h.gateway.writeBranded404(w, r)
			return
		}
		respondWithError(w, http.StatusNotFound, "Not Found", nil)
		return
	}

	// ====================================================================
	// SECURITY BOUNDARY -- DO NOT WEAKEN, REORDER, OR MOVE.
	// cookie auth-token -> ValidateAuthToken -> MFA -> ACL -> else login.
	// ALL proxy behaviour below this block runs only after auth passes.
	// ====================================================================

	// Authenticate via cookie
	token := ""
	if cookie, err := r.Cookie("auth-token"); err == nil {
		token = cookie.Value
	}

	if token == "" {
		// Redirect to main app login (NOT relative -- that would cause a redirect loop on the subdomain)
		redirectURL := fmt.Sprintf("https://%s%s", r.Host, r.RequestURI)
		loginURL := h.buildLoginURL(redirectURL)
		http.Redirect(w, r, loginURL, http.StatusTemporaryRedirect)
		return
	}

	// Validate token
	claims, err := h.gateway.ValidateSessionToken(r.Context(), token)
	if err != nil {
		// Invalid token - redirect to main app login
		redirectURL := fmt.Sprintf("https://%s%s", r.Host, r.RequestURI)
		loginURL := h.buildLoginURL(redirectURL)
		http.Redirect(w, r, loginURL, http.StatusTemporaryRedirect)
		return
	}

	// Check MFA requirement
	if resource.RequireMFA && !claims.MFAVerified {
		respondWithError(w, http.StatusForbidden, "MFA verification required", nil)
		return
	}

	// Check ACL (allowed users/groups)
	if !h.isUserAllowed(claims, resource) {
		respondWithError(w, http.StatusForbidden, "Access denied", nil)
		return
	}

	// ====================================================================
	// END SECURITY BOUNDARY -- auth has passed. New proxy behaviour follows.
	// ====================================================================

	clientIP := clientIPFromRequest(r)

	// block_common_exploits: reject obvious attack patterns in path/query.
	if resource.BlockCommonExploits && requestMatchesCommonExploit(r) {
		respondWithError(w, http.StatusForbidden, "Forbidden", nil)
		return
	}

	// websocket_enabled=false: reject Upgrade requests outright.
	if !resource.WebsocketEnabled && isWebSocketUpgrade(r) {
		respondWithError(w, http.StatusBadRequest, "WebSocket connections are not permitted for this resource", nil)
		return
	}

	// rate_limit_rpm: per (resource + principal) sliding window.
	if resource.RateLimitRPM > 0 {
		principal := claims.UserID
		if principal == "" {
			principal = clientIP
		}
		if !h.allowRequest(resource.ID, principal, resource.RateLimitRPM) {
			respondWithError(w, http.StatusTooManyRequests, "Rate limit exceeded", nil)
			return
		}
	}

	// Resolve the active backend for this request: a matching custom_locations
	// prefix overrides the main target (its own host/port/protocol/path).
	backendHost := resource.TargetHost
	backendPort := resource.TargetPort
	backendProto := resource.TargetProtocol
	pathPrefix := resource.TargetPath
	if loc := matchCustomLocation(resource, r.URL.Path); loc != nil {
		backendHost = loc.TargetHost
		backendPort = loc.TargetPort
		backendProto = loc.TargetProtocol
		pathPrefix = loc.TargetPath
		if backendProto == "" {
			backendProto = resource.TargetProtocol
		}
	}

	// path_mode resolution. Legacy resources may have an empty path_mode; treat
	// empty as 'redirect' (the compatible default) so behaviour is deterministic.
	pathMode := resource.PathMode
	if pathMode == "" {
		pathMode = "redirect"
	}

	// path_mode 'redirect': on the ROOT request only, 302 the browser to the
	// target_path. Other paths pass through unchanged. A target_path of "" or
	// "/" is a no-op here -- redirecting root->root is an infinite loop
	// (ERR_TOO_MANY_REDIRECTS), so for root apps 'redirect' behaves like 'none'.
	if pathMode == "redirect" && pathPrefix != "" && pathPrefix != "/" && (r.URL.Path == "/" || r.URL.Path == "") {
		http.Redirect(w, r, pathPrefix, http.StatusFound)
		return
	}

	// Build target URL.
	targetURL := &url.URL{
		Scheme: backendProto,
		Host:   fmt.Sprintf("%s:%d", backendHost, backendPort),
	}

	// host_mode resolution. Legacy preserve_host=true maps to 'incoming' when
	// host_mode is empty.
	hostMode := resource.HostMode
	if hostMode == "" {
		if resource.PreserveHost {
			hostMode = "incoming"
		} else {
			hostMode = "target"
		}
	}

	// forwarded_proto: auto -> https (we always terminate TLS in front).
	fwdProto := "https"
	switch resource.ForwardedProto {
	case "http", "https":
		fwdProto = resource.ForwardedProto
	}

	// Effective path prefix to mount under path_mode 'rewrite'. 'none' and
	// 'redirect' do not prepend.
	mountPrefix := ""
	if pathMode == "rewrite" {
		mountPrefix = normalizePrefix(pathPrefix)
	}

	proxyScheme := "https"
	proxyHost := host // the public subdomain host (port already stripped)

	// Create reverse proxy
	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	// Custom director for forwarding headers + path mounting.
	//
	// Director is deprecated since Go 1.26 in favour of Rewrite. Kept on purpose:
	// Rewrite is not a drop-in -- SetURL rewrites the outbound Host, and nothing
	// appends the peer address to X-Forwarded-For -- so switching would change
	// what every published app receives. That is a separate, deliberate change.
	originalDirector := proxy.Director         //nolint:staticcheck // SA1019: see above
	proxy.Director = func(req *http.Request) { //nolint:staticcheck // SA1019: see above
		originalDirector(req)

		// The Privycs session must never reach the published app: the
		// auth-token cookie is scoped to the whole parent domain, so the
		// browser sends it to every Web Access subdomain, and any backend
		// could replay it against the Privycs API. Until v0.9.6.37 it was
		// forwarded unchanged.
		stripPrivycsCredentialCookies(req.Header)

		// path_mode 'rewrite': prepend the target_path prefix to EVERY request.
		if mountPrefix != "" {
			req.URL.Path = joinPath(mountPrefix, req.URL.Path)
		}

		// Forwarding headers. X-Forwarded-For / X-Real-IP carry the bare client
		// IP (no :port).
		req.Header.Set("X-Forwarded-For", clientIP)
		req.Header.Set("X-Real-IP", clientIP)
		req.Header.Set("X-Forwarded-Host", r.Host)
		req.Header.Set("X-Forwarded-Proto", fwdProto)
		if port := forwardedPort(r); port != "" {
			req.Header.Set("X-Forwarded-Port", port)
		}
		req.Header.Set("X-Forwarded-Prefix", pathPrefix)
		req.Header.Set("X-Privycs-User", claims.Email)
		req.Header.Set("X-Privycs-UserID", claims.UserID)

		// Apply custom (request) headers.
		for key, value := range resource.CustomHeaders {
			req.Header.Set(key, value)
		}

		// host_mode selection.
		switch hostMode {
		case "incoming":
			req.Host = r.Host
		case "custom":
			if resource.CustomHost != "" {
				req.Host = resource.CustomHost
			}
		case "target":
			// leave req.Host as the backend host (set by the single-host director)
		}

		// basic_auth: inject Authorization to the BACKEND from stored creds.
		if resource.BasicAuthUser != "" {
			if pw, derr := h.decryptBasicAuthPassword(resource); derr == nil {
				cred := base64.StdEncoding.EncodeToString([]byte(resource.BasicAuthUser + ":" + pw))
				req.Header.Set("Authorization", "Basic "+cred)
			} else {
				logger.Info("[WebAccess] basic-auth decrypt failed for %s: %v", host, derr)
			}
		}
	}

	// Custom transport honouring TLS + timeout knobs.
	proxy.Transport = buildProxyTransport(resource)

	// stream_responses: disable response buffering.
	if resource.StreamResponses {
		proxy.FlushInterval = -1
	}

	// ModifyResponse honours the response-side knobs. Skipped entirely for a 101
	// Switching Protocols (WebSocket) response so the upgrade passes through.
	proxy.ModifyResponse = func(resp *http.Response) error {
		if resp.StatusCode == http.StatusSwitchingProtocols {
			return nil
		}

		// response_headers: set/override.
		for k, v := range resource.ResponseHeaders {
			resp.Header.Set(k, v)
		}

		// HSTS.
		if resource.HSTSEnabled {
			maxAge := resource.HSTSMaxAge
			if maxAge <= 0 {
				maxAge = 31536000
			}
			hsts := fmt.Sprintf("max-age=%d", maxAge)
			if resource.HSTSSubdomains {
				hsts += "; includeSubDomains"
			}
			resp.Header.Set("Strict-Transport-Security", hsts)
		}

		// Branded 404, for human navigations ONLY -- never for XHR/asset fetches,
		// whose callers branch on the status and parse the body themselves.
		//
		// Placed after the security headers (HSTS/response_headers still apply to
		// the error page) but before every rewrite: our page carries no backend
		// URLs and no cookies, so the rewrites below have nothing to do, and
		// swapping here means the backend body is never read at all.
		if resp.StatusCode == http.StatusNotFound && clientWantsHTMLDocument(r) {
			serveBranded404(resp, h.gateway.renderCurrentErrorPage(r.Context()))
			return nil
		}

		// rewrite_redirects: rewrite the Location header from the backend
		// host/scheme to the proxy host/https and strip the mounted prefix.
		if resource.RewriteRedirects {
			if loc := resp.Header.Get("Location"); loc != "" {
				resp.Header.Set("Location", rewriteLocation(loc, backendHost, backendPort, backendProto, proxyScheme, proxyHost, mountPrefix))
			}
		}

		// rewrite_cookies: rewrite each Set-Cookie (Domain -> proxy host, strip
		// prefix from Path, force Secure).
		if resource.RewriteCookies {
			if cookies := resp.Header.Values("Set-Cookie"); len(cookies) > 0 {
				rewritten := make([]string, 0, len(cookies))
				for _, c := range cookies {
					rewritten = append(rewritten, rewriteSetCookie(c, proxyHost, mountPrefix))
				}
				resp.Header.Del("Set-Cookie")
				for _, c := range rewritten {
					resp.Header.Add("Set-Cookie", c)
				}
			}
		}

		// rewrite_body: replace absolute backend-URL occurrences with the proxy
		// host in html/css/js bodies. Gated (default off).
		if resource.RewriteBody && isRewritableContentType(resp.Header.Get("Content-Type")) {
			if err := rewriteResponseBody(resp, backendHost, backendPort, backendProto, proxyScheme, proxyHost); err != nil {
				// The body is consumed and closed by now. Continuing would hand a
				// dead body to the copier, which aborts the connection with NO
				// status line -- the client sees an empty reply and the operator
				// sees nothing. Surface it: ErrorHandler renders a real 502.
				logger.Info("[WebAccess] body rewrite failed for %s: %v", host, err)
				return err
			}
		}

		// cache_assets: long cache for static assets.
		if resource.CacheAssets && isStaticAsset(r.URL.Path) {
			resp.Header.Set("Cache-Control", "public, max-age=86400")
		}

		return nil
	}

	// Custom error handler for branded error page when target is unreachable.
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		logger.Info("[WebAccess] Proxy error for %s -> %s: %v", host, targetURL.String(), err)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusBadGateway)
		fmt.Fprintf(w, `<!DOCTYPE html>
<html><head><title>Service Unavailable</title>
<style>body{font-family:sans-serif;display:flex;align-items:center;justify-content:center;height:100vh;margin:0;background:#f9fafb}
.card{text-align:center;padding:3rem;border-radius:12px;background:#fff;box-shadow:0 1px 3px rgba(0,0,0,.1)}
h1{color:#ef4444;margin-bottom:.5rem}p{color:#6b7280}</style></head>
<body><div class="card"><h1>502 Bad Gateway</h1>
<p>The target service at <strong>%s</strong> is currently unreachable.</p>
<p>Resource: %s</p></div></body></html>`, html.EscapeString(resource.TargetHost), html.EscapeString(resource.Name))
	}

	proxy.ServeHTTP(w, r)
}

// --- request-side helpers ---

// clientIPFromRequest returns the bare client IP (no :port) from RemoteAddr.
func clientIPFromRequest(r *http.Request) string {
	if ip, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return ip
	}
	return r.RemoteAddr
}

// forwardedPort returns the client-facing port (X-Forwarded-Port value).
// Falls back to "443" since the proxy always terminates TLS.
func forwardedPort(r *http.Request) string {
	if _, port, err := net.SplitHostPort(r.Host); err == nil && port != "" {
		return port
	}
	return "443"
}

// matchCustomLocation returns the custom location whose path_prefix matches the
// request path (longest prefix wins), or nil.
func matchCustomLocation(resource *repository.WebAccessResource, path string) *repository.CustomLocation {
	var best *repository.CustomLocation
	bestLen := -1
	for i := range resource.CustomLocations {
		loc := &resource.CustomLocations[i]
		if loc.PathPrefix == "" {
			continue
		}
		if pathHasPrefix(path, loc.PathPrefix) && len(loc.PathPrefix) > bestLen {
			best = loc
			bestLen = len(loc.PathPrefix)
		}
	}
	return best
}

// pathHasPrefix reports whether path is under prefix on a path-segment boundary.
func pathHasPrefix(path, prefix string) bool {
	if !strings.HasPrefix(path, prefix) {
		return false
	}
	if len(path) == len(prefix) {
		return true
	}
	// Boundary: next char is '/' or prefix already ends with '/'.
	return strings.HasSuffix(prefix, "/") || path[len(prefix)] == '/'
}

// commonExploitPatterns are substrings/markers that, when present in the raw
// path or query, indicate a common web attack. Lowercased before matching.
var commonExploitPatterns = []string{
	"../", "..\\", "%2e%2e", "<script", "%3cscript",
	"union select", "union+select", "/etc/passwd", "' or '1'='1",
	"' or 1=1", "onerror=", "javascript:", "concat(", "information_schema",
	"base64_decode", "exec(", "/bin/sh", "cmd.exe", "${jndi:", "/.git/",
}

// requestMatchesCommonExploit reports whether the raw path/query matches a
// common attack pattern.
func requestMatchesCommonExploit(r *http.Request) bool {
	raw := strings.ToLower(r.URL.EscapedPath() + "?" + r.URL.RawQuery)
	// Also fold a decoded copy so percent-encoded payloads are caught.
	if dec, err := url.QueryUnescape(r.URL.RawQuery); err == nil {
		raw += " " + strings.ToLower(r.URL.Path+" "+dec)
	} else {
		raw += " " + strings.ToLower(r.URL.Path)
	}
	for _, p := range commonExploitPatterns {
		if strings.Contains(raw, p) {
			return true
		}
	}
	return false
}

// allowRequest implements a per-key sliding-window rate limiter. It returns true
// if the request is within rpm for the trailing minute, false otherwise.
func (h *WebAccessProxyHandler) allowRequest(resourceID int, principal string, rpm int) bool {
	key := fmt.Sprintf("%d:%s", resourceID, principal)
	now := timeNow()
	cutoff := now.Add(-rateLimitWindow)

	h.rateMu.Lock()
	defer h.rateMu.Unlock()

	b := h.rateBuckets[key]
	if b == nil {
		b = &webAccessRateBucket{}
		h.rateBuckets[key] = b
	}
	// Drop timestamps outside the window.
	kept := b.timestamps[:0]
	for _, ts := range b.timestamps {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	b.timestamps = kept

	if len(b.timestamps) >= rpm {
		return false
	}
	b.timestamps = append(b.timestamps, now)
	return true
}

// decryptBasicAuthPassword decrypts the stored basic-auth ciphertext using the
// project's master-key field crypto (AgentKeyManager.decryptKey).
func (h *WebAccessProxyHandler) decryptBasicAuthPassword(resource *repository.WebAccessResource) (string, error) {
	if resource.BasicAuthPasswordEncrypted == "" {
		return "", nil
	}
	if h.gateway == nil || h.gateway.agentKeyManager == nil {
		return "", fmt.Errorf("field encryption unavailable")
	}
	return h.gateway.agentKeyManager.decryptKey(resource.BasicAuthPasswordEncrypted)
}

// --- path helpers ---

// normalizePrefix ensures a non-root prefix has a leading slash and no trailing
// slash; a root or empty prefix collapses to "".
func normalizePrefix(p string) string {
	p = strings.TrimSpace(p)
	if p == "" || p == "/" {
		return ""
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return strings.TrimRight(p, "/")
}

// joinPath prepends prefix to path with exactly one slash between them.
func joinPath(prefix, path string) string {
	if prefix == "" {
		return path
	}
	if path == "" || path == "/" {
		return prefix + "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return prefix + path
}

// stripPrefix removes a mounted path prefix from the front of path (used on the
// response side). Returns path unchanged when prefix is empty or absent.
func stripPrefix(path, prefix string) string {
	if prefix == "" || !strings.HasPrefix(path, prefix) {
		return path
	}
	rest := path[len(prefix):]
	if rest == "" {
		return "/"
	}
	if !strings.HasPrefix(rest, "/") {
		return path // not a segment boundary -- leave as-is
	}
	return rest
}

// --- response-side helpers ---

// rewriteLocation rewrites a redirect Location: backend host/scheme -> proxy
// host/scheme, stripping the mounted path prefix. Relative locations only get
// their prefix stripped.
func rewriteLocation(loc, backendHost string, backendPort int, backendProto, proxyScheme, proxyHost, mountPrefix string) string {
	u, err := url.Parse(loc)
	if err != nil {
		return loc
	}
	if u.IsAbs() {
		backendHostPort := fmt.Sprintf("%s:%d", backendHost, backendPort)
		if u.Host == backendHostPort || u.Hostname() == backendHost {
			u.Scheme = proxyScheme
			u.Host = proxyHost
			u.Path = stripPrefix(u.Path, mountPrefix)
		}
		return u.String()
	}
	// Relative redirect: strip the prefix from the path.
	u.Path = stripPrefix(u.Path, mountPrefix)
	return u.String()
}

// rewriteSetCookie rewrites a single Set-Cookie header value: replaces/drops the
// Domain to the proxy host, strips the mounted prefix from Path, and forces
// Secure.
func rewriteSetCookie(setCookie, proxyHost, mountPrefix string) string {
	parts := strings.Split(setCookie, ";")
	out := make([]string, 0, len(parts)+1)
	hasSecure := false
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		lower := strings.ToLower(trimmed)
		switch {
		case strings.HasPrefix(lower, "domain="):
			out = append(out, " Domain="+proxyHost)
		case strings.HasPrefix(lower, "path="):
			p := strings.TrimSpace(trimmed[len("path="):])
			out = append(out, " Path="+stripPrefix(p, mountPrefix))
		case lower == "secure":
			hasSecure = true
			out = append(out, " Secure")
		default:
			out = append(out, part)
		}
	}
	if !hasSecure {
		out = append(out, " Secure")
	}
	return strings.Join(out, ";")
}

// isRewritableContentType reports whether body rewriting applies to ct
// (html/css/js only).
func isRewritableContentType(ct string) bool {
	ct = strings.ToLower(ct)
	return strings.Contains(ct, "text/html") ||
		strings.Contains(ct, "text/css") ||
		strings.Contains(ct, "javascript")
}

// rewriteResponseBody reads the full body, replaces absolute backend-URL
// occurrences with the proxy host, and resets Body + Content-Length.
func rewriteResponseBody(resp *http.Response, backendHost string, backendPort int, backendProto, proxyScheme, proxyHost string) error {
	// io.ReadAll returns the bytes it managed to read ALONGSIDE the error. Some
	// backends end an EOF-delimited response with a RST instead of a clean FIN
	// (the ProCon.IP pool controller does this on every 404: HTTP/1.0, no
	// Content-Length, body terminated by reset). curl and browsers keep what
	// arrived; discarding it here would leave the caller with a consumed body and
	// abort the whole response with no status at all. Keep what arrived.
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		if len(body) == 0 {
			return err
		}
		logger.Info("[WebAccess] backend ended the body early for %s (%d bytes kept): %v",
			proxyHost, len(body), err)
	}

	replacements := []struct{ from, to string }{
		{fmt.Sprintf("%s://%s:%d", backendProto, backendHost, backendPort), fmt.Sprintf("%s://%s", proxyScheme, proxyHost)},
		{fmt.Sprintf("%s://%s", backendProto, backendHost), fmt.Sprintf("%s://%s", proxyScheme, proxyHost)},
	}
	for _, rep := range replacements {
		body = bytes.ReplaceAll(body, []byte(rep.from), []byte(rep.to))
	}

	resp.Body = io.NopCloser(bytes.NewReader(body))
	resp.ContentLength = int64(len(body))
	resp.Header.Set("Content-Length", fmt.Sprintf("%d", len(body)))
	return nil
}

// staticAssetExts are extensions treated as cacheable static assets.
var staticAssetExts = []string{
	".css", ".js", ".png", ".jpg", ".jpeg", ".gif", ".svg", ".ico",
	".woff", ".woff2", ".ttf", ".eot", ".webp", ".mp4", ".webm", ".map",
}

// isStaticAsset reports whether path points at a cacheable static asset.
func isStaticAsset(path string) bool {
	lower := strings.ToLower(path)
	if i := strings.IndexByte(lower, '?'); i != -1 {
		lower = lower[:i]
	}
	for _, ext := range staticAssetExts {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

// buildProxyTransport constructs an *http.Transport honouring the resource's TLS
// and timeout knobs. A zero timeout falls back to a sane default.
func buildProxyTransport(resource *repository.WebAccessResource) *http.Transport {
	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
		// #nosec G402 -- InsecureSkipVerify is an explicit per-resource operator
		// opt-in for private/self-signed HTTPS backends (default false). When a
		// target_ca_cert is supplied verification stays on against that CA.
		InsecureSkipVerify: resource.InsecureSkipVerify,
	}
	if resource.TLSServername != "" {
		tlsConfig.ServerName = resource.TLSServername
	}
	if resource.TargetCACert != "" {
		pool := x509.NewCertPool()
		if pool.AppendCertsFromPEM([]byte(resource.TargetCACert)) {
			tlsConfig.RootCAs = pool
		}
	}

	connectTimeout := durationOrDefault(resource.ConnectTimeoutSeconds, 10*time.Second)
	readTimeout := durationOrDefault(resource.ReadTimeoutSeconds, 60*time.Second)
	idleTimeout := durationOrDefault(resource.IdleTimeoutSeconds, 90*time.Second)

	dialer := &net.Dialer{Timeout: connectTimeout}
	return &http.Transport{
		DialContext:           dialer.DialContext,
		TLSClientConfig:       tlsConfig,
		ResponseHeaderTimeout: readTimeout,
		IdleConnTimeout:       idleTimeout,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
	}
}

// durationOrDefault converts seconds to a Duration, falling back to def for <=0.
func durationOrDefault(seconds int, def time.Duration) time.Duration {
	if seconds <= 0 {
		return def
	}
	return time.Duration(seconds) * time.Second
}

// isUserAllowed checks if the authenticated user is allowed to access the resource
func (h *WebAccessProxyHandler) isUserAllowed(claims *JWTClaims, resource *repository.WebAccessResource) bool {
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

	// Group check: an active member of one of the allowed, active groups.
	// A lookup error denies access (fail closed).
	if len(resource.AllowedGroupIDs) > 0 && (h.groupMember != nil || h.repo != nil) {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		lookup := h.groupMember
		if lookup == nil {
			lookup = h.repo.IsUserInAnyGroup
		}
		member, err := lookup(ctx, claims.UserID, resource.AllowedGroupIDs)
		if err != nil {
			logger.Warning("[WebAccess] group check for user %s on %s failed, denying: %v", claims.UserID, resource.Subdomain, err)
			return false
		}
		return member
	}
	return false
}

// buildLoginURL constructs the absolute login URL on the main app domain.
// The console URL the installer configured (frontend.api_base_url) wins. Only
// without it is app.{root-domain} derived from the agent's public FQDN, which
// is right only where the console really runs on "app.".
func (h *WebAccessProxyHandler) buildLoginURL(redirectURL string) string {
	if consoleURL := consoleBaseURLFromConfig(privycsConfigPath()); consoleURL != "" {
		return fmt.Sprintf("%s/login?redirect=%s", consoleURL, url.QueryEscape(redirectURL))
	}

	fqdn := ""
	if h.gateway.connectionPool != nil {
		_ = repository.NewServiceDiscoverySQL(h.gateway.connectionPool.GetDB()).
			GetSystemAgentPublicFQDNRow(context.Background()).Scan(&fqdn)
	}

	// Derive root domain: "zerotrust.example.com" -> "example.com" -> "app.example.com".
	// Fall back to this server's own hostname, never a foreign brand domain.
	appHost := getHostname()
	if fqdn != "" {
		parts := strings.Split(fqdn, ".")
		if len(parts) >= 2 {
			rootDomain := strings.Join(parts[len(parts)-2:], ".")
			appHost = "app." + rootDomain
		}
	}

	return fmt.Sprintf("https://%s/login?redirect=%s", appHost, url.QueryEscape(redirectURL))
}

// consoleBaseURLFromConfig returns frontend.api_base_url from the config file
// without a trailing slash, or "" when it is missing or not an https URL with
// a host.
func consoleBaseURLFromConfig(path string) string {
	data, err := os.ReadFile(path) // #nosec G304 -- fixed config path
	if err != nil {
		return ""
	}
	var cfg struct {
		Frontend struct {
			APIBaseURL string `json:"api_base_url"`
		} `json:"frontend"`
	}
	if json.Unmarshal(data, &cfg) != nil {
		return ""
	}
	u, err := url.Parse(strings.TrimSpace(cfg.Frontend.APIBaseURL))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return ""
	}
	return "https://" + u.Host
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

// privycsCredentialCookies are the cookies that carry a Privycs session.
var privycsCredentialCookies = map[string]bool{"auth-token": true, "refresh-token": true}

// stripPrivycsCredentialCookies removes the Privycs session cookies from the
// Cookie header(s) of a request bound for a backend and keeps every other
// cookie, in order.
func stripPrivycsCredentialCookies(h http.Header) {
	if len(h.Values("Cookie")) == 0 {
		return
	}
	kept := make([]string, 0, 4)
	for _, c := range (&http.Request{Header: h}).Cookies() {
		if privycsCredentialCookies[c.Name] {
			continue
		}
		kept = append(kept, c.Name+"="+c.Value)
	}
	if len(kept) == 0 {
		h.Del("Cookie")
		return
	}
	h.Set("Cookie", strings.Join(kept, "; "))
}

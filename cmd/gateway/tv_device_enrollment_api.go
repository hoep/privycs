package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// registerTVDeviceRoutes wires the TV device-code enrollment endpoints.
// start/poll are public (rate-limited); approve requires a logged-in user
// session and uses the stricter auth rate limiter (brute-force protection).
func (g *Gateway) registerTVDeviceRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/v1/tv/device/start",
		authMiddleware.RateLimitMiddleware(g.handleTVDeviceStart)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/tv/device/poll",
		authMiddleware.RateLimitMiddleware(g.handleTVDevicePoll)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/tv/device/approve",
		authMiddleware.AuthRateLimitMiddleware(authMiddleware.RequireAuthentication(authMiddleware.SessionOnly(g.handleTVDeviceApprove)))).Methods("POST", "OPTIONS")
}

// ============================================================================
// TV DEVICE-CODE ENROLLMENT ("Link a TV") -- RFC 8628, trimmed.
// ============================================================================
//
// Flow: the TV calls /start (no auth) and shows the user_code; the user opens
// www.<domain>/link on their phone (logged in) and calls /approve (auth), which
// binds the code to that user and mints a scoped, revocable per-device token
// (an api_keys row, scope 'tv', read-only); the TV polls /poll (no auth) until
// it receives that token. The token then works as Bearer against the existing
// GET /api/v1/connect/my-configs* endpoints (read-only -- enforced in
// auth_middleware for 'tv'-scoped keys).

// tvVerificationBaseURL returns the app base (e.g. https://app.privycs.com)
// where the /link page lives. The /link page requires a logged-in session, so
// it lives in the app (frontend/), not the marketing site -- the app base is
// read from config (frontend.api_base_url, the same key oauth_service uses), no
// hardcoded host.
func tvVerificationBaseURL() string {
	base := "https://" + getHostname()
	if data, err := os.ReadFile(privycsConfigPath()); err == nil {
		var cfg map[string]interface{}
		if json.Unmarshal(data, &cfg) == nil {
			if fe, ok := cfg["frontend"].(map[string]interface{}); ok {
				if u, ok := fe["api_base_url"].(string); ok && u != "" {
					base = strings.TrimRight(u, "/")
				}
			}
		}
	}
	return base
}

// requestBaseURL derives the scheme://host the caller reached us on (the gateway
// runs behind nginx with TLS terminated, so prefer X-Forwarded-Proto).
func requestBaseURL(r *http.Request) string {
	scheme := r.Header.Get("X-Forwarded-Proto")
	if scheme == "" {
		if r.TLS != nil {
			scheme = "https"
		} else {
			scheme = "http"
		}
	}
	return scheme + "://" + r.Host
}

// humanizeTVClient maps a client id to a display label.
func humanizeTVClient(client string) string {
	switch client {
	case "appletv":
		return "Apple TV"
	case "androidtv":
		return "Android TV"
	default:
		return "TV"
	}
}

// handleTVDeviceStart -- POST /api/v1/tv/device/start (no auth).
func (g *Gateway) handleTVDeviceStart(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Client     string `json:"client"`
		AppVersion string `json:"app_version"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	if req.Client != "appletv" && req.Client != "androidtv" {
		respondWithError(w, http.StatusBadRequest, "client must be 'appletv' or 'androidtv'", nil)
		return
	}

	db := g.dbManager.GetDB()
	clientIP := getClientIP(r)
	now := time.Now()
	expiresAt := now.Add(tvExpiresInSeconds * time.Second)

	deviceCode, err := generateTVDeviceCode()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to generate device code", nil)
		return
	}

	// Generate a user_code, retrying on the (rare) live-collision unique-index
	// violation so each live handshake has a distinct code.
	var displayCode string
	inserted := false
	for attempt := 0; attempt < 5 && !inserted; attempt++ {
		dc, err := generateTVUserCode()
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to generate user code", nil)
			return
		}
		stored := normalizeTVUserCode(dc)
		_, err = db.ExecContext(r.Context(),
			`INSERT INTO tv_device_codes
			   (device_code, user_code, client, app_version, status, client_ip, created_at, expires_at)
			 VALUES ($1, $2, $3, $4, 'pending', $5, $6, $7)`,
			deviceCode, stored, req.Client, req.AppVersion, clientIP, now, expiresAt)
		if err == nil {
			displayCode = dc
			inserted = true
			break
		}
		if !strings.Contains(strings.ToLower(err.Error()), "duplicate") &&
			!strings.Contains(strings.ToLower(err.Error()), "unique") {
			logger.Error("[TVEnroll] start insert failed: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to start device enrollment", nil)
			return
		}
	}
	if !inserted {
		respondWithError(w, http.StatusInternalServerError, "Could not allocate a user code, please retry", nil)
		return
	}

	verifyBase := tvVerificationBaseURL()
	logger.Info("[TVEnroll] start: client=%s ip=%s user_code=%s", req.Client, clientIP, displayCode)
	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"device_code":               deviceCode,
		"user_code":                 displayCode,
		"verification_uri":          verifyBase + "/link",
		"verification_uri_complete": verifyBase + "/link?code=" + displayCode,
		"interval":                  tvPollInterval,
		"expires_in":                tvExpiresInSeconds,
	})
}

// handleTVDevicePoll -- POST /api/v1/tv/device/poll (no auth).
func (g *Gateway) handleTVDevicePoll(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DeviceCode string `json:"device_code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.DeviceCode == "" {
		respondWithError(w, http.StatusBadRequest, "device_code is required", nil)
		return
	}

	db := g.dbManager.GetDB()
	now := time.Now()

	var status, label string
	var issuedToken sql.NullString
	var expiresAt time.Time
	var lastPoll sql.NullTime
	err := db.QueryRowContext(r.Context(),
		`SELECT status, COALESCE(issued_token, ''), COALESCE(label, ''), expires_at, last_poll_at
		   FROM tv_device_codes WHERE device_code = $1`, req.DeviceCode).
		Scan(&status, &issuedToken, &label, &expiresAt, &lastPoll)
	if err == sql.ErrNoRows {
		// Unknown/garbage device_code -- treat as expired/invalid, don't leak.
		respondWithJSONError(w, http.StatusBadRequest, "expired_token")
		return
	}
	if err != nil {
		logger.Error("[TVEnroll] poll query failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to poll", nil)
		return
	}

	// Enforce the minimum poll interval (slow_down).
	tooFast := lastPoll.Valid && now.Sub(lastPoll.Time) < tvPollInterval*time.Second
	_, _ = db.ExecContext(r.Context(),
		`UPDATE tv_device_codes SET last_poll_at = $1 WHERE device_code = $2`, now, req.DeviceCode)

	// Expiry takes precedence over everything.
	if now.After(expiresAt) || status == "expired" {
		_, _ = db.ExecContext(r.Context(),
			`UPDATE tv_device_codes SET status = 'expired' WHERE device_code = $1 AND status = 'pending'`, req.DeviceCode)
		respondWithJSONError(w, http.StatusBadRequest, "expired_token")
		return
	}
	if tooFast {
		respondWithJSONError(w, http.StatusTooManyRequests, "slow_down")
		return
	}

	switch status {
	case "pending":
		respondWithJSONError(w, http.StatusPreconditionRequired, "authorization_pending") // 428
	case "approved":
		// Hand over the token exactly once, then mark consumed and wipe it.
		_, _ = db.ExecContext(r.Context(),
			`UPDATE tv_device_codes SET status = 'consumed', issued_token = NULL WHERE device_code = $1`, req.DeviceCode)
		logger.Info("[TVEnroll] poll: token delivered, device_code consumed (label=%s)", label)
		respondWithJSON(w, http.StatusOK, map[string]interface{}{
			"token":       issuedToken.String,
			"gateway_url": requestBaseURL(r),
			"label":       label,
		})
	default: // consumed / anything else -> single-use exhausted
		respondWithJSONError(w, http.StatusBadRequest, "expired_token")
	}
}

// handleTVDeviceApprove -- POST /api/v1/tv/device/approve (AUTHENTICATED).
func (g *Gateway) handleTVDeviceApprove(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetUserClaims(r)
	if !ok || claims.UserID == "" {
		respondWithError(w, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	var req struct {
		UserCode string `json:"user_code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserCode == "" {
		respondWithError(w, http.StatusBadRequest, "user_code is required", nil)
		return
	}
	norm := normalizeTVUserCode(req.UserCode)

	db := g.dbManager.GetDB()
	now := time.Now()

	var deviceCode, status, client string
	var expiresAt time.Time
	err := db.QueryRowContext(r.Context(),
		`SELECT device_code, status, client, expires_at
		   FROM tv_device_codes
		  WHERE user_code = $1
		  ORDER BY created_at DESC LIMIT 1`, norm).
		Scan(&deviceCode, &status, &client, &expiresAt)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Code not found", nil)
		return
	}
	if err != nil {
		logger.Error("[TVEnroll] approve lookup failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to look up code", nil)
		return
	}
	if now.After(expiresAt) {
		_, _ = db.ExecContext(r.Context(),
			`UPDATE tv_device_codes SET status = 'expired' WHERE device_code = $1 AND status = 'pending'`, deviceCode)
		respondWithError(w, http.StatusGone, "Code expired", nil)
		return
	}
	if status != "pending" {
		respondWithError(w, http.StatusConflict, "Code already used", nil)
		return
	}

	// Mint a scoped, revocable per-device token (a normal api_keys row, scope
	// 'tv' -> read-only, enforced in auth_middleware). NEVER the user's primary key.
	plaintext, prefix, keyHash, err := generateAPIKey()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to issue token", nil)
		return
	}
	label := humanizeTVClient(client) + " - " + now.Format("2006-01-02")
	if _, err := createAPIKey(r.Context(), db, claims.UserID, label, prefix, keyHash, []string{"tv"}, nil); err != nil {
		logger.Error("[TVEnroll] approve: failed to create token: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to issue token", nil)
		return
	}

	// Bind to the user and stash the token for the next poll.
	if _, err := db.ExecContext(r.Context(),
		`UPDATE tv_device_codes
		    SET status = 'approved', user_id = $1, issued_token = $2, label = $3
		  WHERE device_code = $4 AND status = 'pending'`,
		claims.UserID, plaintext, label, deviceCode); err != nil {
		logger.Error("[TVEnroll] approve: failed to bind code: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to approve", nil)
		return
	}

	logger.Info("[TVEnroll] approve: user=%s linked %s (label=%s)", claims.Email, client, label)
	respondWithJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "label": label})
}

// respondWithJSONError writes {"error": "<code>"} with the given HTTP status --
// the RFC-8628-style error body the TV client switches on.
func respondWithJSONError(w http.ResponseWriter, status int, code string) {
	respondWithJSON(w, status, map[string]interface{}{"error": code})
}

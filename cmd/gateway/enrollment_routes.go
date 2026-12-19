package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// registerEnrollmentRoutes registers all enrollment API routes
func (g *Gateway) registerEnrollmentRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	authChain := createAuthChain(authMiddleware)

	// Token management (admin-only, requires auth)
	router.HandleFunc("/api/v1/admin/enrollment-tokens",
		authChain(g.handleCreateEnrollmentToken)).Methods(http.MethodPost, http.MethodOptions)

	router.HandleFunc("/api/v1/admin/enrollment-tokens",
		authChain(g.handleListEnrollmentTokens)).Methods(http.MethodGet, http.MethodOptions)

	router.HandleFunc("/api/v1/admin/enrollment-tokens/{id}",
		authChain(g.handleRevokeEnrollmentToken)).Methods(http.MethodDelete, http.MethodOptions)

	// Install script endpoint (public - the caller must pass the enrollment
	// token itself as ?token=; the id alone is not enough)
	router.HandleFunc("/api/v1/admin/enrollment-tokens/{id}/install-script",
		g.handleGetInstallScript).Methods(http.MethodGet, http.MethodOptions)

	logger.Info("Enrollment API routes registered")
}

// CreateEnrollmentTokenRequest is the request body for creating enrollment tokens
type CreateEnrollmentTokenRequest struct {
	Label       string   `json:"label"`
	Location    string   `json:"location,omitempty"`
	ExpiryHours int      `json:"expiry_hours"`
	MaxUses     int      `json:"max_uses"`
	Tags        []string `json:"tags,omitempty"`
}

// handleCreateEnrollmentToken creates a new enrollment token
func (g *Gateway) handleCreateEnrollmentToken(w http.ResponseWriter, r *http.Request) {
	var req CreateEnrollmentTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.Label == "" {
		respondWithError(w, http.StatusBadRequest, "Label is required", nil)
		return
	}
	if req.ExpiryHours <= 0 {
		req.ExpiryHours = 24
	}
	if req.MaxUses <= 0 {
		req.MaxUses = 1
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	svc := NewEnrollmentService(g.dbManager.GetDB())
	token, err := svc.GenerateEnrollmentToken(ctx, req.Label, req.Location, req.ExpiryHours, req.MaxUses, nil, req.Tags)
	if err != nil {
		logger.Error("Failed to create enrollment token: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create enrollment token", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(token)
}

// handleListEnrollmentTokens returns all enrollment tokens
func (g *Gateway) handleListEnrollmentTokens(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	svc := NewEnrollmentService(g.dbManager.GetDB())
	tokens, err := svc.ListEnrollmentTokens(ctx)
	if err != nil {
		logger.Error("Failed to list enrollment tokens: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list enrollment tokens", nil)
		return
	}

	// Compute stats
	now := time.Now()
	activeCount := 0
	usedCount := 0
	expiredCount := 0
	for _, t := range tokens {
		switch {
		case t.IsRevoked:
			// counted as revoked, not active
		case now.After(t.ExpiresAt):
			expiredCount++
		case t.UseCount >= t.MaxUses:
			usedCount++
		default:
			activeCount++
		}
	}

	// A token is shown once, when it is created; the list only identifies it.
	for i := range tokens {
		tokens[i].TokenHint = secretHint(tokens[i].Token)
		tokens[i].Token = ""
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"tokens": tokens,
		"total":  len(tokens),
		"stats": map[string]int{
			"active":  activeCount,
			"used":    usedCount,
			"expired": expiredCount,
		},
	})
}

// handleRevokeEnrollmentToken revokes or permanently deletes an enrollment token.
// Use ?purge=true to permanently delete (only works for revoked/expired/used tokens).
func (g *Gateway) handleRevokeEnrollmentToken(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid token ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	svc := NewEnrollmentService(g.dbManager.GetDB())

	// Check if this is a permanent delete request
	if r.URL.Query().Get("purge") == "true" {
		if err := svc.DeleteEnrollmentToken(ctx, id); err != nil {
			logger.Error("Failed to delete enrollment token %d: %v", id, err)
			respondWithError(w, http.StatusBadRequest, "Failed to delete token", err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "Token permanently deleted",
		})
		return
	}

	if err := svc.RevokeEnrollmentToken(ctx, id); err != nil {
		logger.Error("Failed to revoke enrollment token %d: %v", id, err)
		respondWithError(w, http.StatusNotFound, "Failed to revoke token", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Token revoked successfully",
	})
}

// handleGetInstallScript returns a dynamic shell script for agent installation
func (g *Gateway) handleGetInstallScript(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid token ID", nil)
		return
	}

	// This route is public and the script embeds the plaintext enrollment
	// token, so the caller must already hold that token. Keyed by the
	// sequential id alone it handed a valid token to anyone who could reach
	// the gateway (id 1 is the local agent's long-lived token).
	provided := r.URL.Query().Get("token")
	if provided == "" {
		respondWithError(w, http.StatusUnauthorized, "Enrollment token required (?token=...)", nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	svc := NewEnrollmentService(g.dbManager.GetDB())
	token, err := svc.GetEnrollmentToken(ctx, id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Token not found", nil)
		return
	}
	// A wrong token answers exactly like an unknown id: no existence oracle.
	if subtle.ConstantTimeCompare([]byte(provided), []byte(token.Token)) != 1 {
		respondWithError(w, http.StatusNotFound, "Token not found", nil)
		return
	}

	if token.IsRevoked || time.Now().After(token.ExpiresAt) || token.UseCount >= token.MaxUses {
		respondWithError(w, http.StatusGone, "Token is no longer valid", nil)
		return
	}

	// Build the gateway URL from the request
	// Use X-Forwarded-Proto header (set by nginx) since TLS is terminated at the reverse proxy
	scheme := r.Header.Get("X-Forwarded-Proto")
	if scheme == "" {
		scheme = "https"
		if r.TLS == nil {
			scheme = "http"
		}
	}
	gatewayURL := fmt.Sprintf("%s://%s", scheme, r.Host)

	// Build WebSocket URL
	wsScheme := "wss"
	if scheme == "http" {
		wsScheme = "ws"
	}
	wsURL := fmt.Sprintf("%s://%s/ws/agent", wsScheme, r.Host)

	q := r.URL.Query()
	script := generateInstallScriptWithProtocols(token.Token, gatewayURL, wsURL,
		protocolChoiceFromQuery(q.Get("openvpn")), protocolChoiceFromQuery(q.Get("ipsec")))
	sums := map[string]string{}
	for _, arch := range []string{"amd64", "arm64"} {
		if sum, _, err := g.getAgentBinaryChecksum(arch); err == nil {
			sums[arch] = sum
		} else {
			logger.Warning("Install script: no checksum for the %s agent binary: %v", arch, err)
		}
	}
	script = withAgentChecksums(script, sums)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", "inline")
	_, _ = w.Write([]byte(script))
}

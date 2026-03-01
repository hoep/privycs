package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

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

	// Install script endpoint (public - the enrollment token itself is the auth)
	router.HandleFunc("/api/v1/admin/enrollment-tokens/{id}/install-script",
		g.handleGetInstallScript).Methods(http.MethodGet, http.MethodOptions)

	log.Println("Enrollment API routes registered")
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
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Label == "" {
		http.Error(w, "Label is required", http.StatusBadRequest)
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
		log.Printf("ERROR: Failed to create enrollment token: %v", err)
		http.Error(w, "Failed to create enrollment token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(token)
}

// handleListEnrollmentTokens returns all enrollment tokens
func (g *Gateway) handleListEnrollmentTokens(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	svc := NewEnrollmentService(g.dbManager.GetDB())
	tokens, err := svc.ListEnrollmentTokens(ctx)
	if err != nil {
		log.Printf("ERROR: Failed to list enrollment tokens: %v", err)
		http.Error(w, "Failed to list enrollment tokens", http.StatusInternalServerError)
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

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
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
		http.Error(w, "Invalid token ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	svc := NewEnrollmentService(g.dbManager.GetDB())

	// Check if this is a permanent delete request
	if r.URL.Query().Get("purge") == "true" {
		if err := svc.DeleteEnrollmentToken(ctx, id); err != nil {
			log.Printf("ERROR: Failed to delete enrollment token %d: %v", id, err)
			http.Error(w, fmt.Sprintf("Failed to delete token: %v", err), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "Token permanently deleted",
		})
		return
	}

	if err := svc.RevokeEnrollmentToken(ctx, id); err != nil {
		log.Printf("ERROR: Failed to revoke enrollment token %d: %v", id, err)
		http.Error(w, fmt.Sprintf("Failed to revoke token: %v", err), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Token revoked successfully",
	})
}

// handleGetInstallScript returns a dynamic shell script for agent installation
func (g *Gateway) handleGetInstallScript(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid token ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	svc := NewEnrollmentService(g.dbManager.GetDB())
	token, err := svc.GetEnrollmentToken(ctx, id)
	if err != nil {
		http.Error(w, "Token not found", http.StatusNotFound)
		return
	}

	if token.IsRevoked || time.Now().After(token.ExpiresAt) || token.UseCount >= token.MaxUses {
		http.Error(w, "Token is no longer valid", http.StatusGone)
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

	script := generateInstallScript(token.Token, gatewayURL, wsURL)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", "inline")
	w.Write([]byte(script))
}

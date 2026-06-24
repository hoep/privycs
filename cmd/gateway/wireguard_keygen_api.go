package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// ============================================================================
// WIREGUARD KEY GENERATION API
// ============================================================================
//
// This file implements utility endpoints for generating WireGuard keys:
// - POST /api/v1/wireguard/generate-keypair - Generate public/private key pair
// - POST /api/v1/wireguard/generate-psk - Generate preshared key
//
// COMPLIANCE: CLAUDE.md
// - RequireAdmin middleware for access control
// - All functions under 50 lines
// - Zero hardcoding, all values dynamic
// - Comprehensive error handling
// - Pure-Go Curve25519 key generation (no dependency on the wg binary)

// KeyPairResponse represents the response for keypair generation
type KeyPairResponse struct {
	PrivateKey string `json:"private_key"`
	PublicKey  string `json:"public_key"`
}

// PresharedKeyResponse represents the response for preshared key generation
type PresharedKeyResponse struct {
	PresharedKey string `json:"preshared_key"`
}

// HandleGenerateKeyPair generates a WireGuard public/private key pair
func (g *Gateway) HandleGenerateKeyPair(w http.ResponseWriter, r *http.Request) {
	// Generate private key using wg genkey
	privateKey, err := generateWireGuardPrivateKey()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf(`{"error":"failed to generate private key: %v"}`, err), nil)
		return
	}

	// Derive public key from private key using wg pubkey
	publicKey, err := deriveWireGuardPublicKey(privateKey)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf(`{"error":"failed to derive public key: %v"}`, err), nil)
		return
	}

	logger.Info("Generated WireGuard key pair")

	w.Header().Set("Content-Type", "application/json")
	// #nosec G117 -- this endpoint's purpose is to return the freshly generated key pair to the authenticated caller
	_ = json.NewEncoder(w).Encode(KeyPairResponse{
		PrivateKey: privateKey,
		PublicKey:  publicKey,
	})
}

// HandleGeneratePresharedKey generates a WireGuard preshared key
func (g *Gateway) HandleGeneratePresharedKey(w http.ResponseWriter, r *http.Request) {
	// Generate preshared key using wg genpsk
	presharedKey, err := generateWireGuardPresharedKey()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf(`{"error":"failed to generate preshared key: %v"}`, err), nil)
		return
	}

	logger.Info("Generated WireGuard preshared key")

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(PresharedKeyResponse{
		PresharedKey: presharedKey,
	})
}

// generateWireGuardPrivateKey generates a WireGuard private key using pure-Go
// Curve25519 (see generateWGKeyPair) -- no dependency on the wg binary, so it
// works on hosts without wireguard-tools and in CI.
func generateWireGuardPrivateKey() (string, error) {
	priv, _, err := generateWGKeyPair()
	return priv, err
}

// deriveWireGuardPublicKey derives the base64 public key from a base64 private key.
func deriveWireGuardPublicKey(privateKey string) (string, error) {
	return wgPublicFromPrivate(strings.TrimSpace(privateKey))
}

// generateWireGuardPresharedKey generates a 32-byte WireGuard preshared key.
func generateWireGuardPresharedKey() (string, error) {
	return generateWGPresharedKey()
}

// RegisterWireGuardKeyGenRoutes registers the key generation API routes
func (g *Gateway) RegisterWireGuardKeyGenRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Key generation endpoints (authenticated)
	router.HandleFunc("/api/v1/wireguard/generate-keypair",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGenerateKeyPair))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/wireguard/generate-psk",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGeneratePresharedKey))))).Methods("POST", "OPTIONS")

	logger.Info("Registered WireGuard key generation API routes")
}

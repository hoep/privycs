package main

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/hoep/privycs/pkg/logger"
)

// RegisterAmneziaWGRoutes wires the AmneziaWG-specific HTTP endpoints
// onto the gateway router. Currently a single GET endpoint for the
// recommended-values helper used by the obfuscation form.
func (g *Gateway) RegisterAmneziaWGRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/v1/wireguard/amneziawg/recommended",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleAWGRecommended))))).Methods("GET", "OPTIONS")

	logger.Info("Registered AmneziaWG API routes")
}

// AmneziaWG recommended-values endpoint.
//
// The Privycs UI presents an obfuscation toggle when creating or editing
// a WireGuard interface. When the toggle is ON, the operator wants
// sensible defaults so they do not need to memorise the AmneziaWG
// parameter ranges. This endpoint returns one fresh recommendation set
// per call:
//
//   * Junk packets (Jc/Jmin/Jmax) — fixed at the upstream-recommended
//     7 / 16 / 80. Safe trade-off between bandwidth overhead and DPI
//     fingerprint blur. Operator can still hand-tune in the form.
//   * Padding (S1-S4) — fixed at moderate values within spec ranges.
//   * Magic headers (H1-H4) — fresh 32-bit random per call. The whole
//     point of dynamic headers is that every interface gets unique
//     values so DPI cannot pattern-match across deployments. Generating
//     fresh values per "Generate Recommended" click means an operator
//     who clicks twice gets a different set, which in turn means the
//     persisted set is inherently unique to this interface.
//   * Mimicry packets (I1-I5) — left empty. Most deployments do not
//     need them; they can be enabled in the advanced UI.
//
// The endpoint is stateless and pure: it takes no input, performs no
// DB work, and never persists anything. Persistence happens later when
// the operator submits the create/update form.

// handleAWGRecommended returns a fresh AWG parameter recommendation.
//
// Auth: admin-only via the route registration.
// Method: GET
func (g *Gateway) handleAWGRecommended(w http.ResponseWriter, r *http.Request) {
	cfg, err := generateRecommendedAWGConfig()
	if err != nil {
		logger.Error("Failed to generate recommended AWG config: %v", err)
		respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"failed to generate recommendation"}`, nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	resp := map[string]interface{}{
		"success":            true,
		"obfuscation_config": cfg,
	}
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		logger.Warning("Failed to encode AWG recommendation: %v", err)
	}
}

// generateRecommendedAWGConfig produces a fresh recommended parameter
// set. Numeric ranges follow the AmneziaWG spec (see obsfuscation.md).
// Pure function — no I/O — so callers (handler + tests) can invoke it
// freely without setup.
func generateRecommendedAWGConfig() (*entities.AWGObfuscationConfig, error) {
	h, err := randomUint32Quad()
	if err != nil {
		return nil, err
	}
	return &entities.AWGObfuscationConfig{
		// Upstream-recommended junk profile.
		Jc:   7,
		Jmin: 16,
		Jmax: 80,
		// Padding — moderate within 0-64 / 0-32 spec ranges.
		S1: 24, S2: 32, S3: 16, S4: 8,
		// Random magic headers — unique per call so an operator who
		// regenerates gets a fresh fingerprint.
		H1: h[0], H2: h[1], H3: h[2], H4: h[3],
		// Mimicry packets left empty by default.
	}, nil
}

// randomUint32Quad returns four cryptographically random uint32 values.
// Used to populate H1..H4 for an AWG recommendation. Fails closed: any
// crypto/rand error (essentially unreachable on a healthy Linux host)
// is propagated to the caller rather than fallback to math/rand —
// predictable headers would defeat the obfuscation point.
func randomUint32Quad() ([4]uint32, error) {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return [4]uint32{}, err
	}
	var out [4]uint32
	for i := 0; i < 4; i++ {
		out[i] = binary.BigEndian.Uint32(buf[i*4 : (i+1)*4])
	}
	return out, nil
}

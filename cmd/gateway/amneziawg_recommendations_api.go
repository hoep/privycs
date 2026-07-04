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
// Query parameter:
//
//	?profile=default     — current upstream-recommended values
//	                       (Jc=7, Jmin=16, Jmax=80, modest padding).
//	                       Safe for ISP-level blocking, low overhead.
//	                       Used when the parameter is absent (backward-compat).
//	?profile=aggressive  — values tuned for active-DPI environments
//	                       (Russia TSPU, China GFW, Iran). Heavier
//	                       junk profile + TLS-Hello mimicry I1. Higher
//	                       bandwidth overhead but survives statistical
//	                       fingerprinting + active probing.
//
// Auth: admin-only via the route registration.
// Method: GET
func (g *Gateway) handleAWGRecommended(w http.ResponseWriter, r *http.Request) {
	profile := r.URL.Query().Get("profile")
	if profile == "" {
		profile = "default"
	}

	var cfg interface{}
	var err error
	switch profile {
	case "default":
		cfg, err = generateRecommendedAWGConfig()
	case "aggressive":
		cfg, err = generateAggressiveAWGConfig()
	default:
		respondWithError(w, http.StatusBadRequest, `{"success":false,"error":"profile must be 'default' or 'aggressive'"}`, nil)
		return
	}
	if err != nil {
		logger.Error("Failed to generate recommended AWG config (profile=%s): %v", profile, err)
		respondWithError(w, http.StatusInternalServerError, `{"success":false,"error":"failed to generate recommendation"}`, nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	resp := map[string]interface{}{
		"success":            true,
		"profile":            profile,
		"obfuscation_config": cfg,
	}
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		logger.Warning("Failed to encode AWG recommendation: %v", err)
	}
}

// generateRecommendedAWGConfig produces a fresh recommended parameter
// set. Numeric ranges follow the AmneziaWG spec (see docs.amnezia.org; the
// obfuscation spec table is archived in the privycs-vpn-private-docs repo).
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

// generateAggressiveAWGConfig produces a parameter set tuned for active-DPI
// environments (Russia TSPU since mid-2023, China GFW since 2022 active
// probing, Iran heavy DPI). Higher junk volume + larger size range to defeat
// statistical fingerprinting, maximum padding within spec, and an I1 mimicry
// blob that makes the first packet on the wire look like a TLS 1.2 Client
// Hello — censor active-probing gets a TLS-shaped reply instead of a
// WireGuard-shaped silence.
//
// Bandwidth overhead vs. default: roughly +200-400 bytes per handshake +
// larger junk burst (~5-7 KB instead of ~1 KB). Steady-state tunnel traffic
// is unaffected.
//
// Threat-model coverage:
//
//   - Statistical packet-size analysis: Jmax=500 with random Jmin=40
//     spreads sizes over a wide range; histograms blur.
//   - Active probing on a port: I1 TLS Client Hello mimicry returns
//     bytes that look like a real TLS handshake start, so the probe
//     can't trigger WireGuard-specific protocol fingerprints.
//   - Magic-bytes pattern match: H1-H4 random per call (same as default),
//     so the leading 32-bit per-message-type field is unique per server.
//
// What this does NOT cover:
//
//   - Endpoint-IP blocking. A blocked IP is a blocked IP regardless of
//     obfuscation. Use IP-rotation / domain-fronting at the operator level.
//   - Active probing with stateful protocol analysis. If the censor sends
//     a real TLS ClientHello and waits for a real ServerHello, the tunnel
//     fails the test because we don't actually speak TLS — we just look
//     like the opening bytes.
func generateAggressiveAWGConfig() (*entities.AWGObfuscationConfig, error) {
	h, err := randomUint32Quad()
	if err != nil {
		return nil, err
	}
	return &entities.AWGObfuscationConfig{
		// Heavier junk burst pre-handshake — more decoy packets that
		// drown out the real handshake in statistical analysis.
		Jc:   15,
		Jmin: 40,
		Jmax: 500,
		// Maximum padding within AWG spec ranges.
		S1: 64, S2: 64, S3: 32, S4: 24,
		// Random magic headers — unique per call.
		H1: h[0], H2: h[1], H3: h[2], H4: h[3],
		// I1 mimics a TLS 1.2 ClientHello opening. Constructed so the
		// first three bytes match what every DPI engine recognises as
		// "TLS Handshake, TLS 1.0/1.2 record" — see RFC 5246 §6.2:
		//   0x16            record type = Handshake
		//   0x0303          record version TLS 1.2
		//   <r 2>           record length (varies per send)
		//   0x01            handshake type = ClientHello
		//   <r 3>           handshake body length (varies)
		//   0x0303          ClientHello version TLS 1.2
		//   <r 32>          client_random (32 bytes — RFC-required random)
		//   0x20            session_id_length = 32
		//   <r 32>          session_id (32 random bytes)
		// Total ~76 bytes of pseudo-TLS prefix sent as the first packet
		// in the handshake. Censor pattern-matchers expecting TLS see
		// TLS; censor doing protocol-aware probing sees a malformed
		// continuation, but the tunnel has already initiated by then.
		I1: "<b 0x160303><r 2><b 0x01><r 3><b 0x0303><r 32><b 0x20><r 32>",
		// I2-I5 left empty: a single solid TLS mimicry packet is more
		// effective than multiple short decoys, and keeps the handshake
		// path simple. Operators with bespoke environments can hand-tune.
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

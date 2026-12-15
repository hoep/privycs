package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// INTERFACE DIGITAL TWIN — CREATE FLOW (Phase 2)
// ============================================================================
//
// "Interface -> New -> Digital Twin": clone an existing interface (any
// protocol) onto a different agent incl. all peers, then record the
// twin link. Pure orchestration: it wraps the existing migration
// service (mode=clone, cross-agent, address override -> Phase-2b
// re-home) and records interface_twins once the async job has produced
// the clone interface id. No core clone path is modified.

type InterfaceTwinCreateRequest struct {
	InterfaceID         int    `json:"interface_id"`
	SourceAgentID       string `json:"source_agent_id"`
	TargetAgentID       string `json:"target_agent_id"`
	Protocol            string `json:"protocol"` // wireguard|openvpn|ipsec
	NameOverride        string `json:"name_override"`
	AddressOverride     string `json:"address_override"`
	IPv6AddressOverride string `json:"ipv6_address_override"`
	Autosync            bool   `json:"autosync"`
	// Optional explicit override for the overlay-provider attachment on
	// the target agent. When 0/omitted the migration service falls back to
	// the auto-heuristic (see resolveTwinOverlayProvider). Set when the
	// target agent runs more than one matching overlay-provider and the
	// auto-heuristic would otherwise refuse with "ambiguous".
	TargetOverlayProviderID int `json:"target_overlay_provider_id,omitempty"`
}

// HandleCreateInterfaceTwin starts a clone job and, on completion,
// records the twin link (optionally autosync). Returns the migration
// job so the UI tracks progress via the existing /migrate/jobs APIs.
func (g *Gateway) HandleCreateInterfaceTwin(w http.ResponseWriter, r *http.Request) {
	var req InterfaceTwinCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	if req.InterfaceID == 0 || req.SourceAgentID == "" || req.TargetAgentID == "" {
		respondWithError(w, http.StatusBadRequest, "interface_id, source_agent_id, target_agent_id required", nil)
		return
	}
	if req.SourceAgentID == req.TargetAgentID {
		respondWithError(w, http.StatusBadRequest, "target agent must differ from source agent", nil)
		return
	}
	protocol := req.Protocol
	if protocol == "" {
		protocol = "wireguard"
	}
	if protocol != "wireguard" && protocol != "openvpn" && protocol != "ipsec" {
		respondWithError(w, http.StatusBadRequest, "protocol must be wireguard, openvpn or ipsec", nil)
		return
	}
	// A name given for the twin must be free; without one the clone gets a
	// unique numbered variant of the source's name.
	if strings.TrimSpace(req.NameOverride) != "" &&
		rejectTakenInterfaceName(w, r, g.dbManager.GetDB(), req.NameOverride, "", 0) {
		return
	}

	userID := ""
	if claims, ok := GetUserClaims(r); ok {
		userID = claims.UserID
	}

	mreq := MigrationRequest{
		SourceAgentID:           req.SourceAgentID,
		TargetAgentID:           req.TargetAgentID,
		Protocol:                protocol,
		InterfaceID:             req.InterfaceID,
		Mode:                    "clone",
		NameOverride:            req.NameOverride,
		AddressOverride:         req.AddressOverride,
		IPv6AddressOverride:     req.IPv6AddressOverride,
		TargetOverlayProviderID: req.TargetOverlayProviderID,
		IncludeOverlayProviders: true,
		IncludeConnectClients:   true,
		IncludeEnrollmentTokens: true,
	}

	job, err := g.migrationService.Execute(r.Context(), mreq, userID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "message": err.Error()})
		return
	}

	logger.Info("[InterfaceTwin] Clone job %s started: %s iface %d %s->%s (autosync=%v)",
		job.ID, protocol, req.InterfaceID, req.SourceAgentID, req.TargetAgentID, req.Autosync)

	// Finalize the twin link once the async clone job has produced the
	// clone interface id. Detached: the UI tracks the job itself.
	go g.finalizeTwinLink(job.ID, req.InterfaceID, protocol, req.Autosync)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "job": job})
}

// InterfaceTwinLinkRequest marries two EXISTING interfaces (no clone):
// records source -> clone as a managed twin. The clone immediately
// becomes read-only; remaining divergence is shown in the Gap-Analyzer
// and converged by the synchronizer / autosync.
type InterfaceTwinLinkRequest struct {
	SourceInterfaceID int    `json:"source_interface_id"`
	CloneInterfaceID  int    `json:"clone_interface_id"`
	Protocol          string `json:"protocol"`
	Autosync          bool   `json:"autosync"`
}

// HandleLinkInterfaceTwin records a twin link between two existing
// interfaces ("marry retroactively"). POST /api/v1/interfaces/twin/link
func (g *Gateway) HandleLinkInterfaceTwin(w http.ResponseWriter, r *http.Request) {
	var req InterfaceTwinLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	if req.SourceInterfaceID == 0 || req.CloneInterfaceID == 0 ||
		req.SourceInterfaceID == req.CloneInterfaceID {
		respondWithError(w, http.StatusBadRequest, "source_interface_id and clone_interface_id required and must differ", nil)
		return
	}
	protocol := req.Protocol
	if protocol == "" {
		protocol = "wireguard"
	}
	if protocol != "wireguard" && protocol != "openvpn" && protocol != "ipsec" {
		respondWithError(w, http.StatusBadRequest, "protocol must be wireguard, openvpn or ipsec", nil)
		return
	}
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		respondWithError(w, http.StatusInternalServerError, "Database not available", nil)
		return
	}
	db := g.dbManager.GetDB()

	// Refuse to make a source-of-a-twin into someone else's clone (no
	// chains) and refuse if the clone is already a clone of something.
	if role, _, _, _ := twinInfoFor(r.Context(), db, protocol, req.CloneInterfaceID); role == "clone" {
		respondWithError(w, http.StatusConflict, "target is already a managed clone of another interface", nil)
		return
	}
	if role, _, _, _ := twinInfoFor(r.Context(), db, protocol, req.CloneInterfaceID); role == "source" {
		respondWithError(w, http.StatusConflict, "target is itself a twin source — cannot also be a clone", nil)
		return
	}

	id, err := createTwinLink(r.Context(), db, req.SourceInterfaceID, req.CloneInterfaceID, protocol, req.Autosync)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to record twin link: "+err.Error(), nil)
		return
	}
	logger.Info("[InterfaceTwin] Married existing interfaces: %s src=%d -> clone=%d (autosync=%v, link=%d)",
		protocol, req.SourceInterfaceID, req.CloneInterfaceID, req.Autosync, id)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "twin_id": id})
}

// finalizeTwinLink polls the migration job until it has a clone
// interface id, then records the interface_twins row. Bounded; a
// failed/timed-out job records no link (no orphan twin).
func (g *Gateway) finalizeTwinLink(jobID string, sourceInterfaceID int, protocol string, autosync bool) {
	if g.dbManager == nil {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}
	ctx := context.Background()
	deadline := time.Now().Add(15 * time.Minute)
	for time.Now().Before(deadline) {
		time.Sleep(5 * time.Second)
		var status string
		var targetID *int
		err := repository.NewInterfaceMigrationJobSQL(db).
			GetStatusAndTargetRow(ctx, jobID).Scan(&status, &targetID)
		if err != nil {
			continue
		}
		s := strings.ToLower(status)
		if strings.Contains(s, "fail") || strings.Contains(s, "error") || strings.Contains(s, "rollback") {
			logger.Warning("[InterfaceTwin] Clone job %s ended %q — no twin link recorded", jobID, status)
			return
		}
		if targetID != nil && *targetID != 0 &&
			(strings.Contains(s, "complet") || strings.Contains(s, "done") || strings.Contains(s, "success")) {
			if _, err := createTwinLink(ctx, db, sourceInterfaceID, *targetID, protocol, autosync); err != nil {
				logger.Error("[InterfaceTwin] job %s: failed to record twin link (src=%d clone=%d): %v",
					jobID, sourceInterfaceID, *targetID, err)
				return
			}
			logger.Info("[InterfaceTwin] Twin link recorded: %s src=%d -> clone=%d (autosync=%v)",
				protocol, sourceInterfaceID, *targetID, autosync)
			return
		}
	}
	logger.Warning("[InterfaceTwin] Clone job %s did not complete within 15m — no twin link recorded", jobID)
}

// HandleListInterfaceTwins returns every digital-twin link with both
// interface names resolved. GET /api/v1/interfaces/twins — the overview
// the interface lists overlay to render the twin-pair connector pill,
// in the unified view AND the per-protocol (WireGuard/OpenVPN/IPSec)
// interface views whose DTOs carry no twin fields of their own.
func (g *Gateway) HandleListInterfaceTwins(w http.ResponseWriter, r *http.Request) {
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		respondWithError(w, http.StatusInternalServerError, "Database not available", nil)
		return
	}
	twins, err := listAllTwinsWithNames(r.Context(), g.dbManager.GetDB())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to list twin links: "+err.Error(), nil)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "twins": twins})
}

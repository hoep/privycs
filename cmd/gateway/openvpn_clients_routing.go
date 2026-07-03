package main

import (
	"net/http"

	"github.com/hoep/privycs/pkg/logger"
)

// HandleTriggerMissingOpenVPNRouting triggers auto-routing for connected OpenVPN clients
// that don't have routing rules yet. This is useful after switching from Shield-Provider
// Link to Overlay Client Routing for already connected clients.
// POST /api/v1/openvpn/routing/trigger-missing
func (g *Gateway) HandleTriggerMissingOpenVPNRouting(w http.ResponseWriter, r *http.Request) {
	triggered, err := g.TriggerMissingOpenVPNRouting()
	if err != nil {
		logger.Error("Failed to trigger missing OpenVPN routing: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to trigger routing", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":   true,
		"triggered": triggered,
		"message":   "Routing triggered for connected clients without rules",
	})
}

// HandleRepairEmptyOpenVPNRouting repairs OpenVPN clients that have routing rules
// in the database but empty routing tables in the kernel.
// POST /api/v1/openvpn/routing/repair-empty
func (g *Gateway) HandleRepairEmptyOpenVPNRouting(w http.ResponseWriter, r *http.Request) {
	repaired, err := g.RepairEmptyOpenVPNRoutingTables()
	if err != nil {
		logger.Error("Failed to repair empty OpenVPN routing tables: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to repair routing", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":  true,
		"repaired": repaired,
		"message":  "Routing repaired for clients with empty kernel tables",
	})
}

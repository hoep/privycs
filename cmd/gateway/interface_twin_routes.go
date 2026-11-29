package main

import "github.com/gorilla/mux"

// registerInterfaceTwinRoutes registers the "Interface -> Digital Twin"
// create endpoint. It wraps the existing migration service (clone) and
// records the interface_twins link on job completion.
func (g *Gateway) registerInterfaceTwinRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/v1/interfaces/twin",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandleCreateInterfaceTwin))).Methods("POST", "OPTIONS")

	// Marry two existing interfaces retroactively (no clone).
	router.HandleFunc("/api/v1/interfaces/twin/link",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandleLinkInterfaceTwin))).Methods("POST", "OPTIONS")

	// Release an existing twin (delete the link; clone kept intact).
	router.HandleFunc("/api/v1/interfaces/twin/unlink",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandleUnlinkInterfaceTwin))).Methods("POST", "OPTIONS")

	// Toggle autosync on an existing twin at any time.
	router.HandleFunc("/api/v1/interfaces/twin/autosync",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandleSetInterfaceTwinAutosync))).Methods("POST", "OPTIONS")

	// Set a WireGuard clone's MTU (per-host, never synced) and redeploy it.
	router.HandleFunc("/api/v1/interfaces/twin/mtu",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandleSetInterfaceTwinMTU))).Methods("POST", "OPTIONS")

	// Twin status for a clone interface (UIs without the unified payload).
	router.HandleFunc("/api/v1/interfaces/twin/status",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandleGetInterfaceTwinStatus))).Methods("GET", "OPTIONS")

	// All twin links with resolved interface names — the overlay the
	// interface lists (unified + per-protocol) read to render the
	// twin-pair connector pill.
	router.HandleFunc("/api/v1/interfaces/twins",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandleListInterfaceTwins))).Methods("GET", "OPTIONS")

	// Global digital-twin autosync settings (single row, hot-tunable).
	router.HandleFunc("/api/v1/interfaces/twin/settings",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandleGetTwinAutosyncSettings))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/interfaces/twin/settings",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandleUpdateTwinAutosyncSettings))).Methods("PUT", "OPTIONS")
}

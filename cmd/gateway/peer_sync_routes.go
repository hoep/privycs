package main

import "github.com/gorilla/mux"

// registerPeerSyncRoutes registers the per-peer digital-twin
// synchronizer endpoint. The Gap-Analyzer view is the preview/diff;
// this is the apply (no server-side dry-run).
func (g *Gateway) registerPeerSyncRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/v1/peers/sync",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandlePeerSync))).Methods("POST", "OPTIONS")
}

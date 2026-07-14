package main

import "github.com/gorilla/mux"

// registerPeerSyncRoutes registers the per-entity digital-twin
// synchronizer endpoint. The Gap-Analyzer view is the preview/diff;
// this is the apply (no server-side dry-run).
//
// Bound to HandleEntitySync, not the WireGuard-only HandlePeerSync: the
// dispatcher routes on the request's protocol field and an absent/WireGuard
// value still reaches executePeerSync, so an older client that omits the
// field behaves exactly as before.
func (g *Gateway) registerPeerSyncRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/v1/peers/sync",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandleEntitySync))).Methods("POST", "OPTIONS")
}

package main

import "github.com/gorilla/mux"

// registerPeerCloneMoveRoutes registers peer clone/move API endpoints
func (g *Gateway) registerPeerCloneMoveRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Preview what would happen (dry-run)
	router.HandleFunc("/api/v1/peers/clone-move/preview",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandlePeerCloneMovePreview))).Methods("POST", "OPTIONS")

	// Execute the clone/move operation
	router.HandleFunc("/api/v1/peers/clone-move/execute",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAdmin(g.HandlePeerCloneMoveExecute))).Methods("POST", "OPTIONS")
}

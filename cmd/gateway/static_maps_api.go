package main

import (
	"encoding/json"
	"net/http"
	"os"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// RegisterStaticMapsRoutes registers static map data API routes
func (g *Gateway) RegisterStaticMapsRoutes(router *mux.Router) {
	router.HandleFunc("/api/v1/maps/world.json", g.HandleWorldMapData).Methods("GET")
}

// HandleWorldMapData serves the world map GeoJSON data
func (g *Gateway) HandleWorldMapData(w http.ResponseWriter, r *http.Request) {
	// Read world map GeoJSON file
	data, err := os.ReadFile("static/maps/world.json")
	if err != nil {
		logger.Error("Failed to read world map data: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to load map data", nil)
		return
	}

	// Validate JSON
	var geoJSON interface{}
	if err := json.Unmarshal(data, &geoJSON); err != nil {
		logger.Error("Invalid world map JSON: %v", err)
		respondWithError(w, http.StatusInternalServerError, "invalid map data", nil)
		return
	}

	// Set CORS headers for frontend access (use configured origin, not wildcard)
	origin := r.Header.Get("Origin")
	if origin != "" && checkOrigin(r) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=86400") // Cache for 24 hours

	_, _ = w.Write(data)
}

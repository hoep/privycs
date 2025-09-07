package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/hoep/privycs/cmd/real-api-gateway/monitor"
)

func (h *Handler) DashboardHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Printf("Dashboard stats request from %s", r.RemoteAddr)

	stats, err := monitor.GetRealSystemStats()
	if err != nil {
		log.Printf("Failed to get dashboard stats: %v", err)
		http.Error(w, "Failed to retrieve dashboard stats", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

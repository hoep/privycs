package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/hoep/privycs/cmd/real-api-gateway/monitor"
)

func (h *Handler) ServersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Printf("Servers request from %s", r.RemoteAddr)

	servers, err := monitor.GetRealServers()
	if err != nil {
		log.Printf("Failed to get real servers: %v", err)
		http.Error(w, "Failed to retrieve servers", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(servers)
}

func (h *Handler) InterfacesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Printf("Interfaces request from %s", r.RemoteAddr)

	interfaces, err := monitor.GetRealInterfaces()
	if err != nil {
		log.Printf("Failed to get real interfaces: %v", err)
		http.Error(w, "Failed to retrieve interfaces", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(interfaces)
}

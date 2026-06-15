package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// CreateServiceRequest is the request body for creating a service
type CreateServiceRequest struct {
	NetworkID               string   `json:"network_id"`
	ServiceName             string   `json:"service_name"`
	DNSName                 string   `json:"dns_name"`
	Description             string   `json:"description"`
	Protocol                string   `json:"protocol"`
	Port                    int      `json:"port"`
	InternalIP              string   `json:"internal_ip"`
	HealthCheckType         string   `json:"health_check_type"`
	HealthCheckPath         string   `json:"health_check_path"`
	HealthCheckSkipTLS      bool     `json:"health_check_skip_tls"`
	HealthCheckIntervalSecs int      `json:"health_check_interval_seconds"`
	HealthCheckTimeoutSecs  int      `json:"health_check_timeout_seconds"`
	Tags                    []string `json:"tags"`
}

// UpdateServiceRequest is the request body for updating a service
type UpdateServiceRequest struct {
	ServiceName             string   `json:"service_name"`
	DNSName                 string   `json:"dns_name"`
	Description             string   `json:"description"`
	Protocol                string   `json:"protocol"`
	Port                    int      `json:"port"`
	InternalIP              string   `json:"internal_ip"`
	HealthCheckType         string   `json:"health_check_type"`
	HealthCheckPath         string   `json:"health_check_path"`
	HealthCheckSkipTLS      bool     `json:"health_check_skip_tls"`
	HealthCheckIntervalSecs int      `json:"health_check_interval_seconds"`
	HealthCheckTimeoutSecs  int      `json:"health_check_timeout_seconds"`
	Tags                    []string `json:"tags"`
}

// handleListServices lists all services with optional filters
func (g *Gateway) handleListServices(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	networkID := r.URL.Query().Get("network_id")
	healthStatus := r.URL.Query().Get("status")
	search := r.URL.Query().Get("search")

	repo := NewServiceDiscoveryRepository(g.dbManager.GetDB())
	services, err := repo.ListServices(ctx, networkID, healthStatus, search)
	if err != nil {
		logger.Error("Failed to list services: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list services", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"services": services,
		"total":    len(services),
	})
}

// handleCreateService creates a new service
func (g *Gateway) handleCreateService(w http.ResponseWriter, r *http.Request) {
	var req CreateServiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.NetworkID == "" || req.ServiceName == "" || req.Protocol == "" || req.Port == 0 || req.InternalIP == "" {
		respondWithError(w, http.StatusBadRequest, "network_id, service_name, protocol, port, and internal_ip are required", nil)
		return
	}

	// Validate protocol
	validProtocols := map[string]bool{"tcp": true, "udp": true, "http": true, "https": true, "grpc": true}
	if !validProtocols[req.Protocol] {
		respondWithError(w, http.StatusBadRequest, "Invalid protocol. Must be one of: tcp, udp, http, https, grpc", nil)
		return
	}

	if req.Port < 1 || req.Port > 65535 {
		respondWithError(w, http.StatusBadRequest, "Port must be between 1 and 65535", nil)
		return
	}

	if req.HealthCheckIntervalSecs <= 0 {
		req.HealthCheckIntervalSecs = 30
	}
	if req.HealthCheckTimeoutSecs <= 0 {
		req.HealthCheckTimeoutSecs = 5
	}
	if req.HealthCheckType == "" {
		req.HealthCheckType = "none"
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewServiceDiscoveryRepository(g.dbManager.GetDB())
	svc := &Service{
		NetworkID:               req.NetworkID,
		ServiceName:             req.ServiceName,
		DNSName:                 req.DNSName,
		Description:             req.Description,
		Protocol:                req.Protocol,
		Port:                    req.Port,
		InternalIP:              req.InternalIP,
		HealthCheckType:         req.HealthCheckType,
		HealthCheckPath:         req.HealthCheckPath,
		HealthCheckSkipTLS:      req.HealthCheckSkipTLS,
		HealthCheckIntervalSecs: req.HealthCheckIntervalSecs,
		HealthCheckTimeoutSecs:  req.HealthCheckTimeoutSecs,
		IsActive:                true,
		Tags:                    req.Tags,
	}

	id, err := repo.CreateService(ctx, svc)
	if err != nil {
		logger.Error("Failed to create service: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create service", err)
		return
	}

	// Trigger DNS sync to all connected agents
	go g.syncServiceDNSToAllAgents()

	// Rebuild Nginx reverse proxy config for internal domain TLS
	go g.rebuildWebPKINginx()

	// Trigger immediate health check for the new service
	if svc.HealthCheckType != "none" {
		svc.ID = id
		go g.triggerHealthCheckForService(svc)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"id":      id,
		"message": "Service created successfully",
	})
}

// handleGetService returns a single service with details
func (g *Gateway) handleGetService(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid service ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewServiceDiscoveryRepository(g.dbManager.GetDB())
	svc, err := repo.GetService(ctx, id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Service not found", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(svc)
}

// handleUpdateService updates a service
func (g *Gateway) handleUpdateService(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid service ID", nil)
		return
	}

	var req UpdateServiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewServiceDiscoveryRepository(g.dbManager.GetDB())
	svc := &Service{
		ServiceName:             req.ServiceName,
		DNSName:                 req.DNSName,
		Description:             req.Description,
		Protocol:                req.Protocol,
		Port:                    req.Port,
		InternalIP:              req.InternalIP,
		HealthCheckType:         req.HealthCheckType,
		HealthCheckPath:         req.HealthCheckPath,
		HealthCheckSkipTLS:      req.HealthCheckSkipTLS,
		HealthCheckIntervalSecs: req.HealthCheckIntervalSecs,
		HealthCheckTimeoutSecs:  req.HealthCheckTimeoutSecs,
		Tags:                    req.Tags,
	}

	if err := repo.UpdateService(ctx, id, svc); err != nil {
		logger.Error("Failed to update service %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update service", err)
		return
	}

	// Trigger DNS sync to reflect any IP changes
	go g.syncServiceDNSToAllAgents()

	// Rebuild Nginx reverse proxy config for internal domain TLS
	go g.rebuildWebPKINginx()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Service updated successfully",
	})
}

// handleDeleteService soft-deletes a service
func (g *Gateway) handleDeleteService(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid service ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewServiceDiscoveryRepository(g.dbManager.GetDB())
	if err := repo.DeleteService(ctx, id); err != nil {
		respondWithError(w, http.StatusNotFound, "Failed to delete service", err)
		return
	}

	// Trigger DNS sync to remove deleted service
	go g.syncServiceDNSToAllAgents()

	// Rebuild Nginx reverse proxy config for internal domain TLS
	go g.rebuildWebPKINginx()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Service deleted successfully",
	})
}

// handleServiceDashboard returns aggregated stats
func (g *Gateway) handleServiceDashboard(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewServiceDiscoveryRepository(g.dbManager.GetDB())
	stats, err := repo.GetDashboardStats(ctx)
	if err != nil {
		logger.Error("Failed to get service dashboard stats: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get dashboard stats", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(stats)
}

// handleTriggerHealthCheck triggers immediate health check via agent WebSocket
func (g *Gateway) handleTriggerHealthCheck(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid service ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewServiceDiscoveryRepository(g.dbManager.GetDB())
	svc, err := repo.GetService(ctx, id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Service not found", nil)
		return
	}

	// Send health check to all connected agents
	g.triggerHealthCheckForService(svc)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Health check triggered",
	})
}

// handleServiceHealthHistory returns health history for a service
func (g *Gateway) handleServiceHealthHistory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid service ID", nil)
		return
	}

	limit := 50
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewServiceDiscoveryRepository(g.dbManager.GetDB())
	history, err := repo.GetHealthHistory(ctx, id, limit)
	if err != nil {
		logger.Error("Failed to get health history for service %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get health history", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"history": history,
		"total":   len(history),
	})
}

// handleNetworkServices returns all services for a specific network
func (g *Gateway) handleNetworkServices(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	networkID := vars["id"]

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewServiceDiscoveryRepository(g.dbManager.GetDB())
	services, err := repo.GetServicesByNetwork(ctx, networkID)
	if err != nil {
		logger.Error("Failed to get services for network %s: %v", networkID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get network services", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"services": services,
		"total":    len(services),
	})
}

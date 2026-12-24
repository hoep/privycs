package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"testing"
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
	OpenWithoutRules        bool     `json:"open_without_rules"`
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
	OpenWithoutRules        *bool    `json:"open_without_rules"` // absent: unchanged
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
		OpenWithoutRules:        req.OpenWithoutRules,
	}

	if err := normalizeService(svc); err != nil {
		respondServiceError(w, "create", err)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewServiceDiscoveryRepository(g.dbManager.GetDB())
	if svc.DNSName == "" {
		svc.DNSName = repo.defaultDNSName(ctx, svc)
	}
	if err := repo.checkServiceDNSName(ctx, 0, svc.DNSName); err != nil {
		respondServiceError(w, "create", err)
		return
	}
	id, err := repo.CreateService(ctx, svc)
	if err != nil {
		respondServiceError(w, "create", err)
		return
	}
	warning := g.publishServices()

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
		"warning": warning,
	})
}

// publishServices brings the DNS names to the sites and the services into the
// reverse proxy. Returns what the admin should know if the proxy did not take
// them; the service itself is saved.
func (g *Gateway) publishServices() string {
	go g.syncServiceDNSToAllAgents()
	if testing.Testing() { // writes to /etc/nginx and reloads it
		return ""
	}
	if err := g.rebuildWebPKINginx(); err != nil {
		return "Saved, but the reverse proxy keeps its previous configuration: " + err.Error()
	}
	return ""
}

// respondServiceError answers with the reason if the admin can act on it.
func respondServiceError(w http.ResponseWriter, action string, err error) {
	var refused *serviceInputError
	if errors.As(err, &refused) {
		respondWithError(w, refused.status, refused.message, nil)
		return
	}
	logger.Error("Failed to %s service: %v", action, err)
	respondWithError(w, http.StatusInternalServerError, "Failed to "+action+" service", err)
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
		respondServiceError(w, "load", err)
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

	if err := normalizeService(svc); err != nil {
		respondServiceError(w, "update", err)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := NewServiceDiscoveryRepository(g.dbManager.GetDB())
	current, err := repo.GetService(ctx, id)
	if err != nil {
		respondServiceError(w, "update", err)
		return
	}
	svc.NetworkID = current.NetworkID
	svc.OpenWithoutRules = current.OpenWithoutRules
	if req.OpenWithoutRules != nil {
		svc.OpenWithoutRules = *req.OpenWithoutRules
	}
	if svc.DNSName == "" {
		svc.DNSName = repo.defaultDNSName(ctx, svc)
	}
	// A name that is already in use stays allowed, even if its domain is gone.
	if svc.DNSName != current.DNSName {
		if err := repo.checkServiceDNSName(ctx, id, svc.DNSName); err != nil {
			respondServiceError(w, "update", err)
			return
		}
	}
	if err := repo.UpdateService(ctx, id, svc); err != nil {
		respondServiceError(w, "update", err)
		return
	}
	warning := g.publishServices()
	if svc.HealthCheckType != "none" {
		svc.ID = id
		go g.triggerHealthCheckForService(svc)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Service updated successfully",
		"warning": warning,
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
		respondServiceError(w, "delete", err)
		return
	}
	warning := g.publishServices()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Service deleted successfully",
		"warning": warning,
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
		respondServiceError(w, "load", err)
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

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// M365Endpoint represents a Microsoft 365 endpoint from the API
type M365Endpoint struct {
	ID                     int      `json:"id"`
	ServiceArea            string   `json:"serviceArea"`
	ServiceAreaDisplayName string   `json:"serviceAreaDisplayName"`
	URLs                   []string `json:"urls,omitempty"`
	IPs                    []string `json:"ips,omitempty"`
	TCPPorts               string   `json:"tcpPorts,omitempty"`
	UDPPorts               string   `json:"udpPorts,omitempty"`
	ExpressRoute           bool     `json:"expressRoute"`
	Category               string   `json:"category"`
	Required               bool     `json:"required"`
	Notes                  string   `json:"notes,omitempty"`
}

// M365EndpointsResponse is the response structure for the M365 endpoints API
type M365EndpointsResponse struct {
	Success    bool                       `json:"success"`
	Endpoints  []M365Endpoint             `json:"endpoints,omitempty"`
	Categories map[string][]string        `json:"categories,omitempty"`
	Services   map[string]M365ServiceInfo `json:"services,omitempty"`
	FetchedAt  string                     `json:"fetched_at"`
	Error      string                     `json:"error,omitempty"`
}

// M365ServiceInfo contains aggregated info for a service
type M365ServiceInfo struct {
	Name       string   `json:"name"`
	IPv4CIDRs  []string `json:"ipv4_cidrs"`
	IPv6CIDRs  []string `json:"ipv6_cidrs"`
	AllCIDRs   string   `json:"all_cidrs"`
	Categories []string `json:"categories"`
}

// HandleM365Endpoints fetches Microsoft 365 endpoints from the official API
func (g *Gateway) HandleM365Endpoints(w http.ResponseWriter, r *http.Request) {
	// Generate a client request ID
	clientRequestID := uuid.New().String()

	// Microsoft 365 endpoints API URL
	// Documentation: https://learn.microsoft.com/en-us/microsoft-365/enterprise/microsoft-365-ip-web-service
	apiURL := fmt.Sprintf("https://endpoints.office.com/endpoints/worldwide?clientrequestid=%s", clientRequestID)

	// Optional query parameters
	instance := r.URL.Query().Get("instance")
	if instance != "" {
		// Valid instances: Worldwide, USGovDoD, USGovGCCHigh, China, Germany
		apiURL = fmt.Sprintf("https://endpoints.office.com/endpoints/%s?clientrequestid=%s", instance, clientRequestID)
	}

	// Fetch from Microsoft API
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Get(apiURL)
	if err != nil {
		logger.Error("Failed to fetch M365 endpoints: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(M365EndpointsResponse{
			Success:   false,
			Error:     fmt.Sprintf("Failed to fetch Microsoft 365 endpoints: %v", err),
			FetchedAt: time.Now().UTC().Format(time.RFC3339),
		})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.Error("Failed to read M365 endpoints response: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(M365EndpointsResponse{
			Success:   false,
			Error:     fmt.Sprintf("Failed to read response: %v", err),
			FetchedAt: time.Now().UTC().Format(time.RFC3339),
		})
		return
	}

	// Parse the endpoints
	var endpoints []M365Endpoint
	if err := json.Unmarshal(body, &endpoints); err != nil {
		logger.Error("Failed to parse M365 endpoints: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(M365EndpointsResponse{
			Success:   false,
			Error:     fmt.Sprintf("Failed to parse endpoints: %v", err),
			FetchedAt: time.Now().UTC().Format(time.RFC3339),
		})
		return
	}

	// Aggregate endpoints by service
	services := make(map[string]*M365ServiceInfo)
	categories := make(map[string][]string)

	for _, ep := range endpoints {
		serviceName := ep.ServiceArea
		if serviceName == "" {
			serviceName = "Common"
		}

		// Initialize service if not exists
		if _, exists := services[serviceName]; !exists {
			services[serviceName] = &M365ServiceInfo{
				Name:       ep.ServiceAreaDisplayName,
				IPv4CIDRs:  []string{},
				IPv6CIDRs:  []string{},
				Categories: []string{},
			}
		}

		svc := services[serviceName]

		// Add IPs to the appropriate list
		for _, ip := range ep.IPs {
			if strings.Contains(ip, ":") {
				// IPv6
				if !containsM365(svc.IPv6CIDRs, ip) {
					svc.IPv6CIDRs = append(svc.IPv6CIDRs, ip)
				}
			} else {
				// IPv4
				if !containsM365(svc.IPv4CIDRs, ip) {
					svc.IPv4CIDRs = append(svc.IPv4CIDRs, ip)
				}
			}
		}

		// Track categories
		if ep.Category != "" && !containsM365(svc.Categories, ep.Category) {
			svc.Categories = append(svc.Categories, ep.Category)
		}

		// Aggregate by category
		if ep.Category != "" {
			for _, ip := range ep.IPs {
				if !containsM365(categories[ep.Category], ip) {
					categories[ep.Category] = append(categories[ep.Category], ip)
				}
			}
		}
	}

	// Build AllCIDRs string for each service
	servicesMap := make(map[string]M365ServiceInfo)
	for name, svc := range services {
		allCIDRs := append([]string{}, svc.IPv4CIDRs...)
		allCIDRs = append(allCIDRs, svc.IPv6CIDRs...)
		svc.AllCIDRs = strings.Join(allCIDRs, ", ")
		servicesMap[name] = *svc
	}

	// Return aggregated response
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(M365EndpointsResponse{
		Success:    true,
		Endpoints:  endpoints,
		Services:   servicesMap,
		Categories: categories,
		FetchedAt:  time.Now().UTC().Format(time.RFC3339),
	})
}

// HandleM365EndpointsByService returns endpoints for a specific service
func (g *Gateway) HandleM365EndpointsByService(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	service := strings.ToLower(vars["service"])

	// Validate service name
	validServices := map[string]bool{
		"exchange":   true,
		"sharepoint": true,
		"skype":      true, // Teams is under "Skype" in the API
		"teams":      true, // Alias for Skype
		"common":     true,
		"all":        true,
		"optimize":   true, // Category filter
		"allow":      true, // Category filter
		"default":    true, // Category filter
	}

	if !validServices[service] {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Invalid service: %s. Valid services: exchange, sharepoint, teams, common, all, optimize, allow, default", service),
		})
		return
	}

	// Generate client request ID
	clientRequestID := uuid.New().String()

	// Fetch from Microsoft API
	apiURL := fmt.Sprintf("https://endpoints.office.com/endpoints/worldwide?clientrequestid=%s", clientRequestID)

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Get(apiURL)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to fetch endpoints: %v", err),
		})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to read response: %v", err),
		})
		return
	}

	var endpoints []M365Endpoint
	if err := json.Unmarshal(body, &endpoints); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to parse endpoints: %v", err),
		})
		return
	}

	// Filter endpoints by service or category
	var filteredIPs []string
	for _, ep := range endpoints {
		match := false

		// Check if filtering by category
		switch {
		case service == "optimize" || service == "allow" || service == "default":
			match = strings.ToLower(ep.Category) == service
		case service == "all":
			match = true
		case service == "teams":
			// Teams is listed as "Skype" in the API
			match = strings.ToLower(ep.ServiceArea) == "skype"
		default:
			match = strings.ToLower(ep.ServiceArea) == service
		}

		if match {
			for _, ip := range ep.IPs {
				if !containsM365(filteredIPs, ip) {
					filteredIPs = append(filteredIPs, ip)
				}
			}
		}
	}

	// Separate IPv4 and IPv6
	var ipv4CIDRs, ipv6CIDRs []string
	for _, ip := range filteredIPs {
		if strings.Contains(ip, ":") {
			ipv6CIDRs = append(ipv6CIDRs, ip)
		} else {
			ipv4CIDRs = append(ipv4CIDRs, ip)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"service":    service,
		"ipv4_cidrs": ipv4CIDRs,
		"ipv6_cidrs": ipv6CIDRs,
		"all_cidrs":  strings.Join(filteredIPs, ", "),
		"count":      len(filteredIPs),
		"fetched_at": time.Now().UTC().Format(time.RFC3339),
	})
}

// containsM365 checks if a string slice contains a value (for M365 tools)
func containsM365(slice []string, val string) bool {
	for _, s := range slice {
		if s == val {
			return true
		}
	}
	return false
}

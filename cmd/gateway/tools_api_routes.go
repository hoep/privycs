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

// CloudIPRangeResponse is a generic response for cloud IP ranges
type CloudIPRangeResponse struct {
	Success   bool     `json:"success"`
	Provider  string   `json:"provider"`
	Service   string   `json:"service,omitempty"`
	IPv4CIDRs []string `json:"ipv4_cidrs"`
	IPv6CIDRs []string `json:"ipv6_cidrs"`
	AllCIDRs  string   `json:"all_cidrs"`
	Count     int      `json:"count"`
	FetchedAt string   `json:"fetched_at"`
	Error     string   `json:"error,omitempty"`
}

// registerToolsRoutes registers tools-related API endpoints
func (g *Gateway) registerToolsRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// M365 Endpoints fetcher - proxy to avoid CORS issues
	router.HandleFunc("/api/v1/tools/m365-endpoints",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleM365Endpoints))))).Methods("GET", "OPTIONS")

	// M365 Endpoints by service
	router.HandleFunc("/api/v1/tools/m365-endpoints/{service}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleM365EndpointsByService))))).Methods("GET", "OPTIONS")

	// AWS IP Ranges
	router.HandleFunc("/api/v1/tools/cloud-ips/aws",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleAWSIPRanges))))).Methods("GET", "OPTIONS")

	// AWS IP Ranges by service
	router.HandleFunc("/api/v1/tools/cloud-ips/aws/{service}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleAWSIPRangesByService))))).Methods("GET", "OPTIONS")

	// Google Cloud IP Ranges
	router.HandleFunc("/api/v1/tools/cloud-ips/google",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGoogleIPRanges))))).Methods("GET", "OPTIONS")

	// Cloudflare IP Ranges
	router.HandleFunc("/api/v1/tools/cloud-ips/cloudflare",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleCloudflareIPRanges))))).Methods("GET", "OPTIONS")

	// Zoom IP Ranges
	router.HandleFunc("/api/v1/tools/cloud-ips/zoom",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleZoomIPRanges))))).Methods("GET", "OPTIONS")

	// GitHub IP Ranges
	router.HandleFunc("/api/v1/tools/cloud-ips/github",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGitHubIPRanges))))).Methods("GET", "OPTIONS")

	// Netflix IP Ranges (from official geofeed)
	router.HandleFunc("/api/v1/tools/cloud-ips/netflix",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleNetflixIPRanges))))).Methods("GET", "OPTIONS")

	// Akamai CDN IP Ranges (used by Disney+, HBO, etc.)
	router.HandleFunc("/api/v1/tools/cloud-ips/akamai",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleAkamaiIPRanges))))).Methods("GET", "OPTIONS")

	// Fastly CDN IP Ranges (used by various streaming)
	router.HandleFunc("/api/v1/tools/cloud-ips/fastly",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleFastlyIPRanges))))).Methods("GET", "OPTIONS")

	// Apple IP Ranges (Apple TV+, iCloud, etc.)
	router.HandleFunc("/api/v1/tools/cloud-ips/apple",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleAppleIPRanges))))).Methods("GET", "OPTIONS")

	// Encryption Management
	router.HandleFunc("/api/v1/settings/encryption",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGetEncryptionStatus))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/settings/encryption/generate-key",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGenerateKey))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/settings/encryption/master-key",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleChangeMasterKey))))).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/settings/encryption/re-read-keys",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleReReadKeysFromAgents))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/settings/encryption/backfill",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleEncryptionBackfill))))).Methods("POST", "OPTIONS")

	// MTU Discovery
	router.HandleFunc("/api/v1/tools/mtu-discovery/{agent_id}/start",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleMTUDiscoveryStart))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/tools/mtu-discovery/{agent_id}/recommendations",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleMTURecommendations))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/tools/mtu-discovery/{agent_id}/fix-mtu",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleFixMTU))))).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/tools/mtu-discovery/{agent_id}/interfaces",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleMTUDiscoveryInterfaces))))).Methods("GET", "OPTIONS")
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

// =====================================================
// AWS IP Ranges Handler
// Source: https://ip-ranges.amazonaws.com/ip-ranges.json
// =====================================================

type AWSIPRanges struct {
	SyncToken  string `json:"syncToken"`
	CreateDate string `json:"createDate"`
	Prefixes   []struct {
		IPPrefix           string `json:"ip_prefix"`
		Region             string `json:"region"`
		Service            string `json:"service"`
		NetworkBorderGroup string `json:"network_border_group"`
	} `json:"prefixes"`
	IPv6Prefixes []struct {
		IPv6Prefix         string `json:"ipv6_prefix"`
		Region             string `json:"region"`
		Service            string `json:"service"`
		NetworkBorderGroup string `json:"network_border_group"`
	} `json:"ipv6_prefixes"`
}

func (g *Gateway) HandleAWSIPRanges(w http.ResponseWriter, r *http.Request) {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get("https://ip-ranges.amazonaws.com/ip-ranges.json")
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{Success: false, Provider: "aws", Error: err.Error()})
		return
	}
	defer resp.Body.Close()

	var awsRanges AWSIPRanges
	if err := json.NewDecoder(resp.Body).Decode(&awsRanges); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{Success: false, Provider: "aws", Error: err.Error()})
		return
	}

	// Collect unique CIDRs
	ipv4Set := make(map[string]bool)
	ipv6Set := make(map[string]bool)

	for _, p := range awsRanges.Prefixes {
		ipv4Set[p.IPPrefix] = true
	}
	for _, p := range awsRanges.IPv6Prefixes {
		ipv6Set[p.IPv6Prefix] = true
	}

	var ipv4, ipv6 []string
	for k := range ipv4Set {
		ipv4 = append(ipv4, k)
	}
	for k := range ipv6Set {
		ipv6 = append(ipv6, k)
	}

	all := append([]string{}, ipv4...)
	all = append(all, ipv6...)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{
		Success:   true,
		Provider:  "aws",
		IPv4CIDRs: ipv4,
		IPv6CIDRs: ipv6,
		AllCIDRs:  strings.Join(all, ", "),
		Count:     len(all),
		FetchedAt: time.Now().UTC().Format(time.RFC3339),
	})
}

func (g *Gateway) HandleAWSIPRangesByService(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	service := strings.ToUpper(vars["service"])

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get("https://ip-ranges.amazonaws.com/ip-ranges.json")
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{Success: false, Provider: "aws", Error: err.Error()})
		return
	}
	defer resp.Body.Close()

	var awsRanges AWSIPRanges
	if err := json.NewDecoder(resp.Body).Decode(&awsRanges); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{Success: false, Provider: "aws", Error: err.Error()})
		return
	}

	ipv4Set := make(map[string]bool)
	ipv6Set := make(map[string]bool)

	for _, p := range awsRanges.Prefixes {
		if service == "ALL" || strings.EqualFold(p.Service, service) {
			ipv4Set[p.IPPrefix] = true
		}
	}
	for _, p := range awsRanges.IPv6Prefixes {
		if service == "ALL" || strings.EqualFold(p.Service, service) {
			ipv6Set[p.IPv6Prefix] = true
		}
	}

	var ipv4, ipv6 []string
	for k := range ipv4Set {
		ipv4 = append(ipv4, k)
	}
	for k := range ipv6Set {
		ipv6 = append(ipv6, k)
	}

	all := append([]string{}, ipv4...)
	all = append(all, ipv6...)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{
		Success:   true,
		Provider:  "aws",
		Service:   service,
		IPv4CIDRs: ipv4,
		IPv6CIDRs: ipv6,
		AllCIDRs:  strings.Join(all, ", "),
		Count:     len(all),
		FetchedAt: time.Now().UTC().Format(time.RFC3339),
	})
}

// =====================================================
// Google Cloud IP Ranges Handler
// Source: https://www.gstatic.com/ipranges/cloud.json (GCP)
//
//	https://www.gstatic.com/ipranges/goog.json (All Google services)
//
// =====================================================

type GoogleIPRanges struct {
	SyncToken    string `json:"syncToken"`
	CreationTime string `json:"creationTime"`
	Prefixes     []struct {
		IPv4Prefix string `json:"ipv4Prefix,omitempty"`
		IPv6Prefix string `json:"ipv6Prefix,omitempty"`
		Service    string `json:"service,omitempty"`
		Scope      string `json:"scope,omitempty"`
	} `json:"prefixes"`
}

func (g *Gateway) HandleGoogleIPRanges(w http.ResponseWriter, r *http.Request) {
	// Get type parameter: "cloud" for GCP only, "all" for all Google services
	rangeType := r.URL.Query().Get("type")
	if rangeType == "" {
		rangeType = "all"
	}

	var apiURL string
	if rangeType == "cloud" {
		apiURL = "https://www.gstatic.com/ipranges/cloud.json"
	} else {
		apiURL = "https://www.gstatic.com/ipranges/goog.json"
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(apiURL)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{Success: false, Provider: "google", Error: err.Error()})
		return
	}
	defer resp.Body.Close()

	var googleRanges GoogleIPRanges
	if err := json.NewDecoder(resp.Body).Decode(&googleRanges); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{Success: false, Provider: "google", Error: err.Error()})
		return
	}

	var ipv4, ipv6 []string
	for _, p := range googleRanges.Prefixes {
		if p.IPv4Prefix != "" {
			ipv4 = append(ipv4, p.IPv4Prefix)
		}
		if p.IPv6Prefix != "" {
			ipv6 = append(ipv6, p.IPv6Prefix)
		}
	}

	all := append([]string{}, ipv4...)
	all = append(all, ipv6...)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{
		Success:   true,
		Provider:  "google",
		Service:   rangeType,
		IPv4CIDRs: ipv4,
		IPv6CIDRs: ipv6,
		AllCIDRs:  strings.Join(all, ", "),
		Count:     len(all),
		FetchedAt: time.Now().UTC().Format(time.RFC3339),
	})
}

// =====================================================
// Cloudflare IP Ranges Handler
// Source: https://www.cloudflare.com/ips-v4
//
//	https://www.cloudflare.com/ips-v6
//
// =====================================================

func (g *Gateway) HandleCloudflareIPRanges(w http.ResponseWriter, r *http.Request) {
	client := &http.Client{Timeout: 30 * time.Second}

	// Fetch IPv4
	respV4, err := client.Get("https://www.cloudflare.com/ips-v4")
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{Success: false, Provider: "cloudflare", Error: err.Error()})
		return
	}
	defer respV4.Body.Close()

	bodyV4, _ := io.ReadAll(respV4.Body)
	ipv4 := strings.Split(strings.TrimSpace(string(bodyV4)), "\n")

	// Fetch IPv6
	respV6, err := client.Get("https://www.cloudflare.com/ips-v6")
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{Success: false, Provider: "cloudflare", Error: err.Error()})
		return
	}
	defer respV6.Body.Close()

	bodyV6, _ := io.ReadAll(respV6.Body)
	ipv6 := strings.Split(strings.TrimSpace(string(bodyV6)), "\n")

	all := append([]string{}, ipv4...)
	all = append(all, ipv6...)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{
		Success:   true,
		Provider:  "cloudflare",
		IPv4CIDRs: ipv4,
		IPv6CIDRs: ipv6,
		AllCIDRs:  strings.Join(all, ", "),
		Count:     len(all),
		FetchedAt: time.Now().UTC().Format(time.RFC3339),
	})
}

// =====================================================
// Zoom IP Ranges Handler
// Source: https://assets.zoom.us/docs/ipranges/Zoom.txt
// =====================================================

func (g *Gateway) HandleZoomIPRanges(w http.ResponseWriter, r *http.Request) {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get("https://assets.zoom.us/docs/ipranges/Zoom.txt")
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{Success: false, Provider: "zoom", Error: err.Error()})
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	lines := strings.Split(strings.TrimSpace(string(body)), "\n")

	var ipv4, ipv6 []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.Contains(line, ":") {
			ipv6 = append(ipv6, line)
		} else if strings.Contains(line, "/") {
			ipv4 = append(ipv4, line)
		}
	}

	all := append([]string{}, ipv4...)
	all = append(all, ipv6...)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{
		Success:   true,
		Provider:  "zoom",
		IPv4CIDRs: ipv4,
		IPv6CIDRs: ipv6,
		AllCIDRs:  strings.Join(all, ", "),
		Count:     len(all),
		FetchedAt: time.Now().UTC().Format(time.RFC3339),
	})
}

// =====================================================
// GitHub IP Ranges Handler
// Source: https://api.github.com/meta
// =====================================================

type GitHubMeta struct {
	Hooks               []string `json:"hooks"`
	Web                 []string `json:"web"`
	API                 []string `json:"api"`
	Git                 []string `json:"git"`
	GithubEnterpriseIm  []string `json:"github_enterprise_importer"`
	Packages            []string `json:"packages"`
	Pages               []string `json:"pages"`
	Importer            []string `json:"importer"`
	Actions             []string `json:"actions"`
	Dependabot          []string `json:"dependabot"`
	Copilot             []string `json:"copilot"`
	ActionsRunnersMacos []string `json:"actions_macos"`
}

func (g *Gateway) HandleGitHubIPRanges(w http.ResponseWriter, r *http.Request) {
	client := &http.Client{Timeout: 30 * time.Second}
	req, _ := http.NewRequest("GET", "https://api.github.com/meta", nil)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("User-Agent", "privycs-gateway")

	resp, err := client.Do(req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{Success: false, Provider: "github", Error: err.Error()})
		return
	}
	defer resp.Body.Close()

	var meta GitHubMeta
	if err := json.NewDecoder(resp.Body).Decode(&meta); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{Success: false, Provider: "github", Error: err.Error()})
		return
	}

	// Combine all GitHub IP ranges
	ipSet := make(map[string]bool)
	for _, ip := range meta.Hooks {
		ipSet[ip] = true
	}
	for _, ip := range meta.Web {
		ipSet[ip] = true
	}
	for _, ip := range meta.API {
		ipSet[ip] = true
	}
	for _, ip := range meta.Git {
		ipSet[ip] = true
	}
	for _, ip := range meta.Actions {
		ipSet[ip] = true
	}
	for _, ip := range meta.Pages {
		ipSet[ip] = true
	}
	for _, ip := range meta.Copilot {
		ipSet[ip] = true
	}

	var ipv4, ipv6 []string
	for ip := range ipSet {
		if strings.Contains(ip, ":") {
			ipv6 = append(ipv6, ip)
		} else {
			ipv4 = append(ipv4, ip)
		}
	}

	all := append([]string{}, ipv4...)
	all = append(all, ipv6...)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{
		Success:   true,
		Provider:  "github",
		IPv4CIDRs: ipv4,
		IPv6CIDRs: ipv6,
		AllCIDRs:  strings.Join(all, ", "),
		Count:     len(all),
		FetchedAt: time.Now().UTC().Format(time.RFC3339),
	})
}

// =====================================================
// Netflix IP Ranges Handler
// Source: https://raw.githubusercontent.com/Netflix/nflx-geofeed/main/geofeed.csv
// Official Netflix geofeed (Open Connect CDN)
// =====================================================

func (g *Gateway) HandleNetflixIPRanges(w http.ResponseWriter, r *http.Request) {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get("https://raw.githubusercontent.com/Netflix/nflx-geofeed/main/geofeed.csv")
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{Success: false, Provider: "netflix", Error: err.Error()})
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	lines := strings.Split(string(body), "\n")

	ipSet := make(map[string]bool)
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Geofeed format: prefix,country_code,region_code,city,postal_code
		parts := strings.Split(line, ",")
		if len(parts) > 0 && (strings.Contains(parts[0], "/")) {
			ipSet[parts[0]] = true
		}
	}

	var ipv4, ipv6 []string
	for ip := range ipSet {
		if strings.Contains(ip, ":") {
			ipv6 = append(ipv6, ip)
		} else {
			ipv4 = append(ipv4, ip)
		}
	}

	all := append([]string{}, ipv4...)
	all = append(all, ipv6...)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{
		Success:   true,
		Provider:  "netflix",
		IPv4CIDRs: ipv4,
		IPv6CIDRs: ipv6,
		AllCIDRs:  strings.Join(all, ", "),
		Count:     len(all),
		FetchedAt: time.Now().UTC().Format(time.RFC3339),
	})
}

// =====================================================
// Akamai CDN IP Ranges Handler
// Source: Akamai Site Shield known ranges
// Note: Akamai doesn't have a public API, using curated list
// =====================================================

func (g *Gateway) HandleAkamaiIPRanges(w http.ResponseWriter, r *http.Request) {
	// Akamai Site Shield and EdgeScape known IP ranges
	// These are well-known Akamai ranges used for CDN delivery
	// Source: Various Akamai documentation and community sources
	ipv4 := []string{
		"23.0.0.0/12",      // Akamai primary
		"23.32.0.0/11",     // Akamai
		"23.64.0.0/14",     // Akamai
		"23.72.0.0/13",     // Akamai
		"23.192.0.0/11",    // Akamai
		"104.64.0.0/10",    // Akamai
		"184.24.0.0/13",    // Akamai
		"184.50.0.0/15",    // Akamai
		"184.84.0.0/14",    // Akamai
		"2.16.0.0/13",      // Akamai EU
		"95.100.0.0/15",    // Akamai EU
		"96.6.0.0/15",      // Akamai
		"96.16.0.0/15",     // Akamai
		"118.214.0.0/16",   // Akamai APAC
		"125.56.0.0/14",    // Akamai APAC
		"173.222.0.0/15",   // Akamai
		"184.25.0.0/16",    // Akamai
		"184.26.0.0/15",    // Akamai
		"184.28.0.0/14",    // Akamai
		"72.246.0.0/15",    // Akamai
		"69.192.0.0/16",    // Akamai
		"69.31.0.0/16",     // Akamai
		"63.217.0.0/16",    // Akamai
		"62.115.0.0/16",    // Akamai
		"60.254.128.0/17",  // Akamai APAC
		"88.221.0.0/16",    // Akamai EU
		"92.122.0.0/15",    // Akamai EU
		"193.108.88.0/21",  // Akamai EU
		"195.10.0.0/16",    // Akamai EU
		"203.69.136.0/21",  // Akamai APAC
		"204.2.166.0/24",   // Akamai
		"204.93.0.0/16",    // Akamai
		"209.170.0.0/16",   // Akamai
		"217.212.224.0/19", // Akamai EU
	}

	ipv6 := []string{
		"2600:1400::/24", // Akamai
		"2600:1401::/32", // Akamai
		"2600:1402::/32", // Akamai
		"2600:1404::/32", // Akamai
		"2600:1406::/32", // Akamai
		"2600:1408::/32", // Akamai
		"2600:140a::/32", // Akamai
		"2600:140c::/32", // Akamai
		"2600:140e::/32", // Akamai
		"2a02:26f0::/32", // Akamai EU
	}

	all := append([]string{}, ipv4...)
	all = append(all, ipv6...)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{
		Success:   true,
		Provider:  "akamai",
		Service:   "Site Shield (curated)",
		IPv4CIDRs: ipv4,
		IPv6CIDRs: ipv6,
		AllCIDRs:  strings.Join(all, ", "),
		Count:     len(all),
		FetchedAt: time.Now().UTC().Format(time.RFC3339),
	})
}

// =====================================================
// Fastly CDN IP Ranges Handler
// Source: https://api.fastly.com/public-ip-list
// Official Fastly public IP list
// =====================================================

func (g *Gateway) HandleFastlyIPRanges(w http.ResponseWriter, r *http.Request) {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get("https://api.fastly.com/public-ip-list")
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{Success: false, Provider: "fastly", Error: err.Error()})
		return
	}
	defer resp.Body.Close()

	var fastlyResp struct {
		Addresses     []string `json:"addresses"`
		IPv6Addresses []string `json:"ipv6_addresses"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&fastlyResp); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{Success: false, Provider: "fastly", Error: err.Error()})
		return
	}

	all := append([]string{}, fastlyResp.Addresses...)
	all = append(all, fastlyResp.IPv6Addresses...)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{
		Success:   true,
		Provider:  "fastly",
		IPv4CIDRs: fastlyResp.Addresses,
		IPv6CIDRs: fastlyResp.IPv6Addresses,
		AllCIDRs:  strings.Join(all, ", "),
		Count:     len(all),
		FetchedAt: time.Now().UTC().Format(time.RFC3339),
	})
}

// =====================================================
// Apple IP Ranges Handler
// Source: Known Apple CDN/Service ranges
// Note: Apple TV+, iCloud, App Store ranges
// =====================================================

func (g *Gateway) HandleAppleIPRanges(w http.ResponseWriter, r *http.Request) {
	// Well-known Apple IP ranges for CDN and services
	// These cover Apple TV+, iCloud, App Store, etc.
	ipv4 := []string{
		"17.0.0.0/8",       // Apple primary block (legacy, very large)
		"63.92.224.0/19",   // Apple
		"65.199.22.0/23",   // Apple
		"139.178.128.0/18", // Apple
		"144.178.0.0/19",   // Apple
		"192.35.50.0/24",   // Apple
		"198.183.17.0/24",  // Apple
		"205.180.175.0/24", // Apple
		"206.107.248.0/24", // Apple
		"208.36.245.0/24",  // Apple
	}

	ipv6 := []string{
		"2620:149::/32",  // Apple
		"2a01:b740::/32", // Apple EU
		"2a01:b747::/32", // Apple EU
		"2403:300::/32",  // Apple APAC
	}

	all := append([]string{}, ipv4...)
	all = append(all, ipv6...)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(CloudIPRangeResponse{
		Success:   true,
		Provider:  "apple",
		Service:   "Apple CDN (curated)",
		IPv4CIDRs: ipv4,
		IPv6CIDRs: ipv6,
		AllCIDRs:  strings.Join(all, ", "),
		Count:     len(all),
		FetchedAt: time.Now().UTC().Format(time.RFC3339),
	})
}

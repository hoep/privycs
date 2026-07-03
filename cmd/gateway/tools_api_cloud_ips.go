package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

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

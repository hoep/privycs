package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
)

// DNSLookupResponse represents the response from DNS lookup
type DNSLookupResponse struct {
	Success bool     `json:"success"`
	FQDN    string   `json:"fqdn"`
	IPv4    []string `json:"ipv4,omitempty"`
	IPv6    []string `json:"ipv6,omitempty"`
	Error   string   `json:"error,omitempty"`
}

// HandleDNSLookup performs DNS resolution for a given FQDN
func (g *Gateway) HandleDNSLookup(w http.ResponseWriter, r *http.Request) {
	// Only allow GET requests
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get FQDN from query parameter
	fqdn := r.URL.Query().Get("fqdn")
	if fqdn == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(DNSLookupResponse{
			Success: false,
			Error:   "FQDN parameter is required",
		})
		return
	}

	// Validate FQDN format
	if !isValidFQDN(fqdn) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(DNSLookupResponse{
			Success: false,
			FQDN:    fqdn,
			Error:   "Invalid FQDN format",
		})
		return
	}

	// Perform DNS lookup
	ips, err := net.LookupIP(fqdn)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(DNSLookupResponse{
			Success: false,
			FQDN:    fqdn,
			Error:   fmt.Sprintf("DNS lookup failed: %v", err),
		})
		return
	}

	// Separate IPv4 and IPv6 addresses
	var ipv4Addresses []string
	var ipv6Addresses []string

	for _, ip := range ips {
		if ip.To4() != nil {
			// IPv4 address
			ipv4Addresses = append(ipv4Addresses, ip.String())
		} else {
			// IPv6 address
			ipv6Addresses = append(ipv6Addresses, ip.String())
		}
	}

	// Return successful response
	response := DNSLookupResponse{
		Success: true,
		FQDN:    fqdn,
		IPv4:    ipv4Addresses,
		IPv6:    ipv6Addresses,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// isValidFQDN validates FQDN format
func isValidFQDN(fqdn string) bool {
	// Basic validation
	if len(fqdn) == 0 || len(fqdn) > 253 {
		return false
	}

	// FQDN should contain at least one dot
	if !strings.Contains(fqdn, ".") {
		return false
	}

	// Check each label
	labels := strings.Split(fqdn, ".")
	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 {
			return false
		}

		// Label must start with alphanumeric
		if !isAlphanumeric(rune(label[0])) {
			return false
		}

		// Label must end with alphanumeric
		if !isAlphanumeric(rune(label[len(label)-1])) {
			return false
		}

		// Check each character
		for _, ch := range label {
			if !isAlphanumeric(ch) && ch != '-' {
				return false
			}
		}
	}

	return true
}

// isAlphanumeric checks if a rune is alphanumeric
func isAlphanumeric(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9')
}

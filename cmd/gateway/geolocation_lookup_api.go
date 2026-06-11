package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/oschwald/geoip2-golang"
)

// GeolocationLookup represents the result of an IP geolocation lookup
type GeolocationLookup struct {
	IP           string  `json:"ip"`
	Country      string  `json:"country"`
	CountryCode  string  `json:"country_code"`
	City         string  `json:"city"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	ASN          string  `json:"asn,omitempty"`          // Autonomous System Number (e.g., "AS15169")
	Organization string  `json:"organization,omitempty"` // ISP/Organization (e.g., "GOOGLE")
}

// Batch lookup request
type BatchGeolocationRequest struct {
	IPs []string `json:"ips"`
}

// Batch lookup response
type BatchGeolocationResponse struct {
	Success bool                         `json:"success"`
	Results map[string]GeolocationLookup `json:"results"`
}

// handleGeolocationLookup performs a single IP geolocation lookup

func (g *Gateway) handleGeolocationLookup(w http.ResponseWriter, r *http.Request) {
	// Get IP from query parameter
	ipStr := r.URL.Query().Get("ip")
	if ipStr == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "IP parameter is required",
		})
		return
	}

	// Check if geolocation database exists
	if !g.isGeolocationDBAvailable() {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "Geolocation database not installed",
		})
		return
	}

	// Perform lookup
	result, err := g.lookupIP(ipStr)
	if err != nil {
		logger.Error("Geolocation lookup failed for IP %s: %v", ipStr, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("Lookup failed: %v", err),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"data":    result,
	})
}

// handleBatchGeolocationLookup performs batch IP geolocation lookups
func (g *Gateway) handleBatchGeolocationLookup(w http.ResponseWriter, r *http.Request) {
	var req BatchGeolocationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "Invalid request body",
		})
		return
	}

	// Check if geolocation database exists
	if !g.isGeolocationDBAvailable() {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "Geolocation database not installed",
		})
		return
	}

	// Perform batch lookup
	results := make(map[string]GeolocationLookup)
	for _, ip := range req.IPs {
		if result, err := g.lookupIP(ip); err == nil {
			results[ip] = result
		} else {
			// Add error result
			results[ip] = GeolocationLookup{
				IP:          ip,
				Country:     "Unknown",
				CountryCode: "XX",
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, BatchGeolocationResponse{
		Success: true,
		Results: results,
	})
}

// lookupIP performs the actual geolocation lookup using GeoLite2 databases
func (g *Gateway) lookupIP(ipStr string) (GeolocationLookup, error) {
	// Parse IP
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return GeolocationLookup{}, fmt.Errorf("invalid IP address: %s", ipStr)
	}

	// Open GeoLite2 City database
	cityDB, err := geoip2.Open(geolocationDBPath)
	if err != nil {
		return GeolocationLookup{}, fmt.Errorf("failed to open geolocation database: %w", err)
	}
	defer func() {
		if err := cityDB.Close(); err != nil {
			// Failed to close cityDB
		}
	}()

	// Lookup IP in City database
	cityRecord, err := cityDB.City(ip)
	if err != nil {
		return GeolocationLookup{}, fmt.Errorf("city lookup failed: %w", err)
	}

	// Extract country name in English
	countryName := "Unknown"
	if name, ok := cityRecord.Country.Names["en"]; ok {
		countryName = name
	}

	// Extract city name in English
	cityName := ""
	if name, ok := cityRecord.City.Names["en"]; ok {
		cityName = name
	}

	result := GeolocationLookup{
		IP:          ipStr,
		Country:     countryName,
		CountryCode: strings.ToUpper(cityRecord.Country.IsoCode),
		City:        cityName,
		Latitude:    cityRecord.Location.Latitude,
		Longitude:   cityRecord.Location.Longitude,
	}

	// Try to lookup ASN information (non-critical - don't fail if ASN DB not available)
	if asnDB, err := geoip2.Open(asnDBPath); err == nil {
		defer func() {
			if err := asnDB.Close(); err != nil {
				// Failed to close asnDB
			}
		}()

		if asnRecord, err := asnDB.ASN(ip); err == nil {
			result.ASN = fmt.Sprintf("AS%d", asnRecord.AutonomousSystemNumber)
			result.Organization = asnRecord.AutonomousSystemOrganization
		}
	}

	return result, nil
}

// isGeolocationDBAvailable checks if the geolocation database is installed
func (g *Gateway) isGeolocationDBAvailable() bool {
	status := g.getGeolocationStatus()
	return status.Installed
}

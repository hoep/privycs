package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// geoCache is a simple in-memory cache for GeoIP lookups
var (
	geoCache    = map[string]*geoResult{}
	geoCacheMu  sync.RWMutex
	geoCacheTTL = 10 * time.Minute
)

type geoResult struct {
	Lat      float64 `json:"lat"`
	Lon      float64 `json:"lon"`
	City     string  `json:"city"`
	Country  string  `json:"country"`
	CachedAt time.Time
}

// HandleDashboardGeo returns agents with resolved geo coordinates
func (g *Gateway) HandleDashboardGeo(w http.ResponseWriter, r *http.Request) {
	db := g.connectionPool.GetDB()

	type siteGeo struct {
		ID        string  `json:"id"`
		Hostname  string  `json:"hostname"`
		IP        string  `json:"ip"`
		Lat       float64 `json:"lat"`
		Lon       float64 `json:"lon"`
		City      string  `json:"city"`
		Country   string  `json:"country"`
		Connected bool    `json:"connected"`
		Location  string  `json:"location"`
		Version   string  `json:"version"`
	}

	// Get agent IPs from DB
	rows, err := repository.NewDashboardSQL(db).ListAgentGeoRows(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query agents", err)
		return
	}
	defer rows.Close()

	agentIPs := map[string]string{}
	for rows.Next() {
		var id, ipv4, fqdn string
		_ = rows.Scan(&id, &ipv4, &fqdn)
		if ipv4 != "" {
			agentIPs[id] = ipv4
		}
	}
	if err := rows.Err(); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query agents", err)
		return
	}

	// Get connected status from live agents
	g.agentsMutex.RLock()
	connectedAgents := map[string]*AgentConnection{}
	for _, agent := range g.agents {
		connectedAgents[agent.ID] = agent
	}
	g.agentsMutex.RUnlock()

	var sites []siteGeo
	for id, ip := range agentIPs {
		geo := lookupGeoIP(ip)
		agent := connectedAgents[id]
		hostname := id
		location := ""
		version := ""
		connected := false
		if agent != nil {
			hostname = agent.Hostname
			location = agent.Location
			version = agent.Version
			connected = agent.Authenticated
		}

		sites = append(sites, siteGeo{
			ID:        id,
			Hostname:  hostname,
			IP:        ip,
			Lat:       geo.Lat,
			Lon:       geo.Lon,
			City:      geo.City,
			Country:   geo.Country,
			Connected: connected,
			Location:  location,
			Version:   version,
		})
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"sites":   sites,
	})
}

// lookupGeoIP resolves an IP to lat/lon using ip-api.com with caching
func lookupGeoIP(ip string) *geoResult {
	// Check cache
	geoCacheMu.RLock()
	if cached, ok := geoCache[ip]; ok && time.Since(cached.CachedAt) < geoCacheTTL {
		geoCacheMu.RUnlock()
		return cached
	}
	geoCacheMu.RUnlock()

	// Lookup from ip-api.com
	result := &geoResult{CachedAt: time.Now()}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://ip-api.com/json/%s?fields=lat,lon,city,country,status", ip))
	if err == nil {
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		var data struct {
			Status  string  `json:"status"`
			Lat     float64 `json:"lat"`
			Lon     float64 `json:"lon"`
			City    string  `json:"city"`
			Country string  `json:"country"`
		}
		if json.Unmarshal(body, &data) == nil && data.Status == "success" {
			result.Lat = data.Lat
			result.Lon = data.Lon
			result.City = data.City
			result.Country = data.Country
		}
	}

	// Cache result
	geoCacheMu.Lock()
	geoCache[ip] = result
	geoCacheMu.Unlock()

	return result
}

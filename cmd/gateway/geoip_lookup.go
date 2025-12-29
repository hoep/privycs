package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// GeoIPLookup provides geographic information for IP addresses
type GeoIPLookup struct {
	cache      map[string]*GeoInfo
	cacheMutex sync.RWMutex
	cacheTime  map[string]time.Time
	cacheTTL   time.Duration
	httpClient *http.Client
}

// GeoInfo contains geographic information for an IP
type GeoInfo struct {
	IP          string  `json:"ip"`
	CountryCode string  `json:"country_code"`
	Country     string  `json:"country"`
	City        string  `json:"city"`
	Region      string  `json:"region"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	ISP         string  `json:"isp,omitempty"`
	Timezone    string  `json:"timezone,omitempty"`
}

// NewGeoIPLookup creates a new GeoIP lookup service
func NewGeoIPLookup() *GeoIPLookup {
	return &GeoIPLookup{
		cache:     make(map[string]*GeoInfo),
		cacheTime: make(map[string]time.Time),
		cacheTTL:  10 * time.Minute, // Cache for 10 minutes - short TTL for active routing decisions
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// LookupFresh performs a fresh lookup bypassing cache (for critical routing decisions)
func (g *GeoIPLookup) LookupFresh(ipStr string) *GeoInfo {
	// Validate IP
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return nil
	}

	// Skip private/internal IPs
	if isPrivateIP(ip) {
		return nil
	}

	// Perform fresh lookup (bypass cache)
	info := g.lookupFromServices(ipStr)
	if info != nil {
		// Update cache with fresh data
		g.cacheMutex.Lock()
		g.cache[ipStr] = info
		g.cacheTime[ipStr] = time.Now()
		g.cacheMutex.Unlock()
	}

	return info
}

// Lookup returns geographic information for an IP address
func (g *GeoIPLookup) Lookup(ipStr string) *GeoInfo {
	// Validate IP
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return nil
	}

	// Skip private/internal IPs
	if isPrivateIP(ip) {
		return nil
	}

	// Check cache
	g.cacheMutex.RLock()
	if info, ok := g.cache[ipStr]; ok {
		if time.Since(g.cacheTime[ipStr]) < g.cacheTTL {
			g.cacheMutex.RUnlock()
			return info
		}
	}
	g.cacheMutex.RUnlock()

	// Try multiple services in order
	info := g.lookupFromServices(ipStr)
	if info != nil {
		g.cacheMutex.Lock()
		g.cache[ipStr] = info
		g.cacheTime[ipStr] = time.Now()
		g.cacheMutex.Unlock()
	}

	return info
}

// lookupFromServices tries multiple GeoIP services
func (g *GeoIPLookup) lookupFromServices(ip string) *GeoInfo {
	// Try ip-api.com (free, 45 req/min)
	info := g.lookupIPAPI(ip)
	if info != nil {
		return info
	}

	// Fallback to ipinfo.io (free tier: 50k/month)
	info = g.lookupIPInfo(ip)
	if info != nil {
		return info
	}

	return nil
}

// lookupIPAPI uses ip-api.com (free, no API key needed)
func (g *GeoIPLookup) lookupIPAPI(ip string) *GeoInfo {
	url := fmt.Sprintf("http://ip-api.com/json/%s?fields=status,country,countryCode,region,city,lat,lon,isp,timezone", ip)

	resp, err := g.httpClient.Get(url)
	if err != nil {
		logger.Debug("ip-api.com lookup failed: %v", err)
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}

	var result struct {
		Status      string  `json:"status"`
		Country     string  `json:"country"`
		CountryCode string  `json:"countryCode"`
		Region      string  `json:"region"`
		City        string  `json:"city"`
		Lat         float64 `json:"lat"`
		Lon         float64 `json:"lon"`
		ISP         string  `json:"isp"`
		Timezone    string  `json:"timezone"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil
	}

	if result.Status != "success" {
		return nil
	}

	return &GeoInfo{
		IP:          ip,
		CountryCode: result.CountryCode,
		Country:     result.Country,
		City:        result.City,
		Region:      result.Region,
		Latitude:    result.Lat,
		Longitude:   result.Lon,
		ISP:         result.ISP,
		Timezone:    result.Timezone,
	}
}

// lookupIPInfo uses ipinfo.io
func (g *GeoIPLookup) lookupIPInfo(ip string) *GeoInfo {
	url := fmt.Sprintf("https://ipinfo.io/%s/json", ip)

	resp, err := g.httpClient.Get(url)
	if err != nil {
		logger.Debug("ipinfo.io lookup failed: %v", err)
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}

	var result struct {
		IP       string `json:"ip"`
		City     string `json:"city"`
		Region   string `json:"region"`
		Country  string `json:"country"`
		Loc      string `json:"loc"` // "lat,lon"
		Org      string `json:"org"`
		Timezone string `json:"timezone"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil
	}

	// Parse location
	var lat, lon float64
	if result.Loc != "" {
		_, _ = fmt.Sscanf(result.Loc, "%f,%f", &lat, &lon)
	}

	return &GeoInfo{
		IP:          ip,
		CountryCode: result.Country,
		City:        result.City,
		Region:      result.Region,
		Latitude:    lat,
		Longitude:   lon,
		ISP:         result.Org,
		Timezone:    result.Timezone,
	}
}

// LookupBatch performs batch lookups (for efficiency)
func (g *GeoIPLookup) LookupBatch(ips []string) map[string]*GeoInfo {
	results := make(map[string]*GeoInfo)

	for _, ip := range ips {
		info := g.Lookup(ip)
		if info != nil {
			results[ip] = info
		}
	}

	return results
}

// ClearCache clears the GeoIP cache
func (g *GeoIPLookup) ClearCache() {
	g.cacheMutex.Lock()
	defer g.cacheMutex.Unlock()

	g.cache = make(map[string]*GeoInfo)
	g.cacheTime = make(map[string]time.Time)
}

// GetCacheStats returns cache statistics
func (g *GeoIPLookup) GetCacheStats() map[string]interface{} {
	g.cacheMutex.RLock()
	defer g.cacheMutex.RUnlock()

	return map[string]interface{}{
		"entries":   len(g.cache),
		"ttl_hours": g.cacheTTL.Hours(),
	}
}

// isPrivateIP checks if an IP is private/internal
func isPrivateIP(ip net.IP) bool {
	// Private IPv4 ranges
	privateRanges := []struct {
		start net.IP
		end   net.IP
	}{
		{net.ParseIP("10.0.0.0"), net.ParseIP("10.255.255.255")},
		{net.ParseIP("172.16.0.0"), net.ParseIP("172.31.255.255")},
		{net.ParseIP("192.168.0.0"), net.ParseIP("192.168.255.255")},
		{net.ParseIP("127.0.0.0"), net.ParseIP("127.255.255.255")},
		{net.ParseIP("169.254.0.0"), net.ParseIP("169.254.255.255")},
	}

	ip4 := ip.To4()
	if ip4 == nil {
		// IPv6 - check for link-local, loopback, etc.
		if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsPrivate() {
			return true
		}
		return false
	}

	for _, r := range privateRanges {
		if bytesInRange(ip4, r.start.To4(), r.end.To4()) {
			return true
		}
	}

	return false
}

// bytesInRange checks if ip is between start and end
func bytesInRange(ip, start, end net.IP) bool {
	for i := 0; i < len(ip); i++ {
		if ip[i] < start[i] {
			return false
		}
		if ip[i] > end[i] {
			return false
		}
	}
	return true
}

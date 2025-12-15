package main

import (
	"encoding/json"
	"time"
)

// ==================== External API Response Types ====================

// AbuseIPDBResponse represents the response from AbuseIPDB API
// Endpoint: https://api.abuseipdb.com/api/v2/check
type AbuseIPDBResponse struct {
	Data AbuseIPDBData `json:"data"`
}

// AbuseIPDBData contains the actual data from AbuseIPDB
type AbuseIPDBData struct {
	IPAddress            string   `json:"ipAddress"`
	IsPublic             bool     `json:"isPublic"`
	IPVersion            int      `json:"ipVersion"`
	IsWhitelisted        bool     `json:"isWhitelisted"`
	AbuseConfidenceScore int      `json:"abuseConfidenceScore"` // 0-100
	CountryCode          string   `json:"countryCode"`
	UsageType            string   `json:"usageType"`
	ISP                  string   `json:"isp"`
	Domain               string   `json:"domain"`
	Hostnames            []string `json:"hostnames"`
	TotalReports         int      `json:"totalReports"`
	NumDistinctUsers     int      `json:"numDistinctUsers"`
	LastReportedAt       *string  `json:"lastReportedAt"`
}

// GreyNoiseResponse represents the response from GreyNoise Community API
// Endpoint: https://api.greynoise.io/v3/community/{ip}
type GreyNoiseResponse struct {
	IP             string `json:"ip"`
	Noise          bool   `json:"noise"`          // True if IP is a scanner
	Riot           bool   `json:"riot"`           // True if IP is a known benign service
	Classification string `json:"classification"` // "benign", "malicious", "unknown"
	Name           string `json:"name"`           // Actor name if known
	Link           string `json:"link"`           // GreyNoise visualizer URL
	LastSeen       string `json:"last_seen"`      // Last observation date
	Message        string `json:"message"`        // Additional context
}

// OTXResponse represents the response from OTX AlienVault API
// Endpoint: https://otx.alienvault.com/api/v1/indicators/IPv4/{ip}/general
type OTXResponse struct {
	Indicator    string          `json:"indicator"`
	Type         string          `json:"type"`
	TypeTitle    string          `json:"type_title"`
	PulseInfo    OTXPulseInfo    `json:"pulse_info"`
	Reputation   int             `json:"reputation"`
	CountryCode  string          `json:"country_code"`
	CountryName  string          `json:"country_name"`
	ASN          string          `json:"asn"`
	City         string          `json:"city"`
	Validation   []OTXValidation `json:"validation"`
}

// OTXPulseInfo contains pulse (threat feed) information
type OTXPulseInfo struct {
	Count   int        `json:"count"`
	Pulses  []OTXPulse `json:"pulses"`
	Related OTXRelated `json:"related"`
}

// OTXPulse represents a single threat feed pulse
type OTXPulse struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Modified    string   `json:"modified"`
	Created     string   `json:"created"`
	Tags        []string `json:"tags"`
	Author      string   `json:"author_name"`
	Adversary   string   `json:"adversary"`
	MalwareFams []string `json:"malware_families"`
	Industries  []string `json:"industries"`
}

// OTXRelated contains related threat information
type OTXRelated struct {
	Alienvault OTXAlienvault `json:"alienvault"`
	Other      OTXOther      `json:"other"`
}

// OTXAlienvault contains AlienVault-specific threat data
type OTXAlienvault struct {
	Reputation   int      `json:"reputation"`
	Malware      int      `json:"malware_samples"`
	URLList      int      `json:"url_list"`
	PassiveDNS   int      `json:"passive_dns"`
	Industries   []string `json:"industries"`
	Adversary    []string `json:"adversary"`
	MalwareFams  []string `json:"malware_families"`
}

// OTXOther contains other threat intelligence sources
type OTXOther struct {
	Malware     int `json:"malware"`
	URLList     int `json:"url_list"`
	PassiveDNS  int `json:"passive_dns"`
}

// OTXValidation represents validation warnings/errors from OTX
type OTXValidation struct {
	Source  string `json:"source"`
	Message string `json:"message"`
	Name    string `json:"name"`
}

// ==================== Internal Types ====================

// ThreatIntelResult combines results from all three services
type ThreatIntelResult struct {
	IP            string           `json:"ip"`
	AbuseIPDB     *AbuseIPDBData   `json:"abuseipdb,omitempty"`
	GreyNoise     *GreyNoiseResponse `json:"greynoise,omitempty"`
	OTX           *OTXResponse     `json:"otx,omitempty"`
	RiskScore     int              `json:"risk_score"`       // Calculated 0-100
	RiskLevel     string           `json:"risk_level"`       // low, medium, high, critical
	ThreatSummary string           `json:"threat_summary"`   // Human-readable summary
	CachedAt      time.Time        `json:"cached_at"`
	ExpiresAt     time.Time        `json:"expires_at"`

	// Track which services were queried
	AbuseIPDBQueried bool `json:"abuseipdb_queried"`
	GreyNoiseQueried bool `json:"greynoise_queried"`
	OTXQueried       bool `json:"otx_queried"`
}

// ThreatIntelSettings represents API configuration stored in database
type ThreatIntelSettings struct {
	ID               int       `json:"id"`
	AbuseIPDBApiKey  string    `json:"abuseipdb_api_key"`
	AbuseIPDBEnabled bool      `json:"abuseipdb_enabled"`
	GreyNoiseApiKey  string    `json:"greynoise_api_key"`
	GreyNoiseEnabled bool      `json:"greynoise_enabled"`
	OTXApiKey        string    `json:"otx_api_key"`
	OTXEnabled       bool      `json:"otx_enabled"`
	CacheTTLHours    int       `json:"cache_ttl_hours"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// ThreatIntelStatus represents the current status of threat intel services
type ThreatIntelStatus struct {
	AbuseIPDB     ThreatIntelServiceStatus `json:"abuseipdb"`
	GreyNoise     ThreatIntelServiceStatus `json:"greynoise"`
	OTX           ThreatIntelServiceStatus `json:"otx"`
	CacheSize     int                      `json:"cache_size"`
	CacheTTLHours int                      `json:"cache_ttl_hours"`
	IsConfigured  bool                     `json:"is_configured"`
}

// ThreatIntelServiceStatus represents status for a single service
type ThreatIntelServiceStatus struct {
	Enabled       bool   `json:"enabled"`
	Configured    bool   `json:"configured"`
	DailyLimit    int    `json:"daily_limit"`
	RequestsToday int    `json:"requests_today"`
	Remaining     int    `json:"remaining"`
	ResetTime     string `json:"reset_time"`
}

// ThreatIntelRateLimit tracks rate limits for a service
type ThreatIntelRateLimit struct {
	ServiceName   string     `json:"service_name"`
	DailyLimit    int        `json:"daily_limit"`
	RequestsToday int        `json:"requests_today"`
	LastRequestAt *time.Time `json:"last_request_at"`
	ResetAt       time.Time  `json:"reset_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// ==================== API Request/Response Types ====================

// ThreatIntelLookupRequest represents a single IP lookup request
type ThreatIntelLookupRequest struct {
	IP string `json:"ip"`
}

// ThreatIntelBatchLookupRequest represents a batch lookup request (max 10 IPs)
type ThreatIntelBatchLookupRequest struct {
	IPs []string `json:"ips"`
}

// ThreatIntelLookupResponse represents the API response for a lookup
type ThreatIntelLookupResponse struct {
	Success bool               `json:"success"`
	Data    *ThreatIntelResult `json:"data,omitempty"`
	Error   string             `json:"error,omitempty"`
}

// ThreatIntelBatchLookupResponse represents the API response for batch lookup
type ThreatIntelBatchLookupResponse struct {
	Success bool                         `json:"success"`
	Results map[string]*ThreatIntelResult `json:"results"`
	Errors  map[string]string            `json:"errors,omitempty"`
}

// ThreatIntelSettingsRequest represents a settings update request
type ThreatIntelSettingsRequest struct {
	AbuseIPDBApiKey  *string `json:"abuseipdb_api_key,omitempty"`
	AbuseIPDBEnabled *bool   `json:"abuseipdb_enabled,omitempty"`
	GreyNoiseApiKey  *string `json:"greynoise_api_key,omitempty"`
	GreyNoiseEnabled *bool   `json:"greynoise_enabled,omitempty"`
	OTXApiKey        *string `json:"otx_api_key,omitempty"`
	OTXEnabled       *bool   `json:"otx_enabled,omitempty"`
	CacheTTLHours    *int    `json:"cache_ttl_hours,omitempty"`
}

// ThreatIntelCacheEntry represents a cached threat intel result (for DB persistence)
type ThreatIntelCacheEntry struct {
	IPAddress       string          `json:"ip_address"`
	AbuseIPDBData   json.RawMessage `json:"abuseipdb_data,omitempty"`
	GreyNoiseData   json.RawMessage `json:"greynoise_data,omitempty"`
	OTXData         json.RawMessage `json:"otx_data,omitempty"`
	RiskScore       int             `json:"risk_score"`
	RiskLevel       string          `json:"risk_level"`
	ThreatSummary   string          `json:"threat_summary"`
	CachedAt        time.Time       `json:"cached_at"`
	ExpiresAt       time.Time       `json:"expires_at"`
	AbuseIPDBQueried bool           `json:"abuseipdb_queried"`
	GreyNoiseQueried bool           `json:"greynoise_queried"`
	OTXQueried       bool           `json:"otx_queried"`
}

// ==================== Constants ====================

// Risk level thresholds
const (
	RiskLevelLow      = "low"
	RiskLevelMedium   = "medium"
	RiskLevelHigh     = "high"
	RiskLevelCritical = "critical"

	RiskScoreLowMax      = 29
	RiskScoreMediumMax   = 59
	RiskScoreHighMax     = 79
	// >= 80 is critical

	// Default cache TTL
	DefaultCacheTTLHours = 24

	// API rate limits (free tiers)
	AbuseIPDBDailyLimit = 1000
	GreyNoiseDailyLimit = 50
	OTXDailyLimit       = 10000 // Effectively unlimited, but we set a courtesy limit
)

// GetRiskLevel returns the risk level string for a given score
func GetRiskLevel(score int) string {
	switch {
	case score <= RiskScoreLowMax:
		return RiskLevelLow
	case score <= RiskScoreMediumMax:
		return RiskLevelMedium
	case score <= RiskScoreHighMax:
		return RiskLevelHigh
	default:
		return RiskLevelCritical
	}
}

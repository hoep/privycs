package main

import (
	"encoding/json"
	"strconv"
	"time"
)

// =============================================================================
// DNS CONFIGURATION DOMAIN ENTITIES
// =============================================================================
//
// This file contains all domain entities for the CoreDNS configuration system.
// Gateway stores configuration, Agent executes via local CoreDNS.
//
// Architecture:
// - Gateway: Stores config in PostgreSQL, pushes via WebSocket to Agent
// - Agent: Receives config, generates Corefile, manages CoreDNS lifecycle
// - Namespaces: Use local CoreDNS as DNS resolver

// DNSConfiguration represents the DNS configuration for an Agent/Site
type DNSConfiguration struct {
	ID      int    `json:"id"`
	AgentID string `json:"agent_id" validate:"required"`

	// Upstream DNS Servers (site-specific)
	UpstreamServers []string `json:"upstream_servers" validate:"required,min=1,dive,ip"`

	// Cache Settings
	CacheEnabled    bool `json:"cache_enabled"`
	CacheTTLSeconds int  `json:"cache_ttl_seconds" validate:"min=1,max=86400"`
	CacheMaxSize    int  `json:"cache_max_size" validate:"min=100,max=1000000"`

	// Security Settings
	DNSSECEnabled bool `json:"dnssec_enabled"`

	// Logging Settings
	LoggingEnabled bool `json:"logging_enabled"`
	LogQueries     bool `json:"log_queries"`

	// Custom Zones
	CustomZones []DNSZone `json:"custom_zones,omitempty"`

	// Search Domains for resolv.conf
	SearchDomains []string `json:"search_domains,omitempty"`

	// CoreDNS Specific Settings
	CoreDNSPort           int    `json:"coredns_port" validate:"min=1,max=65535"`
	CoreDNSPrometheusPort int    `json:"coredns_prometheus_port" validate:"min=1,max=65535"`
	CoreDNSHealthPort     int    `json:"coredns_health_port" validate:"min=1,max=65535"`
	BindMode              string `json:"bind_mode" validate:"oneof=all localhost veth internal"`

	// Status
	IsActive      bool       `json:"is_active"`
	SyncStatus    string     `json:"sync_status"` // pending, syncing, synced, failed
	LastSyncAt    *time.Time `json:"last_sync_at,omitempty"`
	LastSyncError *string    `json:"last_sync_error,omitempty"`
	ConfigVersion int        `json:"config_version"`

	// Audit
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	CreatedBy *string   `json:"created_by,omitempty"`
	UpdatedBy *string   `json:"updated_by,omitempty"`
}

// DNSZone represents a custom DNS zone with its records
type DNSZone struct {
	Zone    string      `json:"zone" validate:"required,fqdn"`
	Records []DNSRecord `json:"records" validate:"required,min=1,dive"`
}

// DNSRecord represents a DNS record within a zone
type DNSRecord struct {
	Name  string `json:"name" validate:"required"` // "@" for zone root, or subdomain
	Type  string `json:"type" validate:"required,oneof=A AAAA CNAME MX TXT NS PTR SRV"`
	Value string `json:"value" validate:"required"`
	TTL   int    `json:"ttl,omitempty" validate:"min=0,max=604800"` // Max 7 days
	// MX specific
	Priority *int `json:"priority,omitempty" validate:"omitempty,min=0,max=65535"`
	// SRV specific
	Weight *int `json:"weight,omitempty" validate:"omitempty,min=0,max=65535"`
	Port   *int `json:"port,omitempty" validate:"omitempty,min=1,max=65535"`
}

// DNSMetrics represents DNS metrics reported by an Agent
type DNSMetrics struct {
	ID      int    `json:"id"`
	AgentID string `json:"agent_id"`

	// Query Metrics
	QueriesTotal     int64   `json:"queries_total"`
	QueriesPerSecond float64 `json:"queries_per_second"`

	// Cache Metrics
	CacheSize     int     `json:"cache_size"`
	CacheHits     int64   `json:"cache_hits"`
	CacheMisses   int64   `json:"cache_misses"`
	CacheHitRatio float64 `json:"cache_hit_ratio"`

	// Response Type Counts
	ResponseNoError  int64 `json:"response_noerror"`
	ResponseNXDomain int64 `json:"response_nxdomain"`
	ResponseServFail int64 `json:"response_servfail"`
	ResponseRefused  int64 `json:"response_refused"`

	// Upstream Metrics
	UpstreamRequestsTotal int64   `json:"upstream_requests_total"`
	UpstreamErrors        int64   `json:"upstream_errors"`
	UpstreamLatencyAvgMs  float64 `json:"upstream_latency_avg_ms"`
	UpstreamLatencyP95Ms  float64 `json:"upstream_latency_p95_ms"`

	// Query Type Distribution
	QueryTypes map[string]int64 `json:"query_types"` // {"A": 1000, "AAAA": 500}

	// Top Queried Domains
	TopDomains []DomainQueryCount `json:"top_domains,omitempty"`

	// CoreDNS Process Metrics
	CoreDNSUptimeSeconds int64 `json:"coredns_uptime_seconds"`
	CoreDNSMemoryBytes   int64 `json:"coredns_memory_bytes"`
	CoreDNSGoroutines    int   `json:"coredns_goroutines"`

	// Health Status
	CoreDNSHealthy  bool `json:"coredns_healthy"`
	UpstreamHealthy bool `json:"upstream_healthy"`

	// Timestamp
	RecordedAt time.Time `json:"recorded_at"`
}

// DomainQueryCount represents a domain and its query count
type DomainQueryCount struct {
	Domain string `json:"domain"`
	Count  int64  `json:"count"`
}

// DNSConfigAudit represents an audit log entry for DNS configuration changes
type DNSConfigAudit struct {
	ID       int    `json:"id"`
	AgentID  string `json:"agent_id"`
	ConfigID *int   `json:"config_id,omitempty"`

	// Change Details
	Action string `json:"action"` // created, updated, deleted, synced, sync_failed

	// State (for updates)
	OldValues json.RawMessage `json:"old_values,omitempty"`
	NewValues json.RawMessage `json:"new_values,omitempty"`

	// Sync Details
	SyncDurationMs *int    `json:"sync_duration_ms,omitempty"`
	SyncError      *string `json:"sync_error,omitempty"`

	// User/System Info
	PerformedBy *string   `json:"performed_by,omitempty"`
	PerformedAt time.Time `json:"performed_at"`
	IPAddress   *string   `json:"ip_address,omitempty"`
	UserAgent   *string   `json:"user_agent,omitempty"`
}

// =============================================================================
// REQUEST/RESPONSE DTOs
// =============================================================================

// CreateDNSConfigRequest represents a request to create DNS configuration
type CreateDNSConfigRequest struct {
	AgentID         string    `json:"agent_id" validate:"required"`
	UpstreamServers []string  `json:"upstream_servers" validate:"required,min=1,dive,ip"`
	CacheEnabled    *bool     `json:"cache_enabled,omitempty"`
	CacheTTLSeconds *int      `json:"cache_ttl_seconds,omitempty" validate:"omitempty,min=1,max=86400"`
	DNSSECEnabled   *bool     `json:"dnssec_enabled,omitempty"`
	LoggingEnabled  *bool     `json:"logging_enabled,omitempty"`
	LogQueries      *bool     `json:"log_queries,omitempty"`
	CustomZones     []DNSZone `json:"custom_zones,omitempty"`
	SearchDomains   []string  `json:"search_domains,omitempty"`
	BindMode        *string   `json:"bind_mode,omitempty" validate:"omitempty,oneof=all localhost veth internal"`
}

// UpdateDNSConfigRequest represents a request to update DNS configuration
type UpdateDNSConfigRequest struct {
	UpstreamServers *[]string  `json:"upstream_servers,omitempty" validate:"omitempty,min=1,dive,ip"`
	CacheEnabled    *bool      `json:"cache_enabled,omitempty"`
	CacheTTLSeconds *int       `json:"cache_ttl_seconds,omitempty" validate:"omitempty,min=1,max=86400"`
	CacheMaxSize    *int       `json:"cache_max_size,omitempty" validate:"omitempty,min=100,max=1000000"`
	DNSSECEnabled   *bool      `json:"dnssec_enabled,omitempty"`
	LoggingEnabled  *bool      `json:"logging_enabled,omitempty"`
	LogQueries      *bool      `json:"log_queries,omitempty"`
	CustomZones     *[]DNSZone `json:"custom_zones,omitempty"`
	SearchDomains   *[]string  `json:"search_domains,omitempty"`
	BindMode        *string    `json:"bind_mode,omitempty" validate:"omitempty,oneof=all localhost veth internal"`
	IsActive        *bool      `json:"is_active,omitempty"`
	// Ports of the site DNS page; before v0.9.6.1 they were not part of the
	// request and every edit was dropped.
	CoreDNSPort           *int `json:"coredns_port,omitempty"`
	CoreDNSPrometheusPort *int `json:"coredns_prometheus_port,omitempty"`
	CoreDNSHealthPort     *int `json:"coredns_health_port,omitempty"`
}

// DNSConfigResponse represents the API response for DNS configuration
type DNSConfigResponse struct {
	Success bool              `json:"success"`
	Config  *DNSConfiguration `json:"config,omitempty"`
	Message string            `json:"message,omitempty"`
	Error   string            `json:"error,omitempty"`
}

// DNSConfigListResponse represents the API response for listing DNS configurations
type DNSConfigListResponse struct {
	Success bool               `json:"success"`
	Configs []DNSConfiguration `json:"configs"`
	Total   int                `json:"total"`
}

// DNSMetricsResponse represents the API response for DNS metrics
type DNSMetricsResponse struct {
	Success bool         `json:"success"`
	Metrics []DNSMetrics `json:"metrics"`
	Total   int          `json:"total"`
}

// DNSSyncRequest represents a request to trigger DNS config sync
type DNSSyncRequest struct {
	Force bool `json:"force,omitempty"` // Force sync even if config hasn't changed
}

// DNSSyncResponse represents the response for DNS config sync
type DNSSyncResponse struct {
	Success       bool   `json:"success"`
	SyncStatus    string `json:"sync_status"`
	ConfigVersion int    `json:"config_version"`
	Message       string `json:"message,omitempty"`
	Error         string `json:"error,omitempty"`
}

// =============================================================================
// WEBSOCKET MESSAGE TYPES
// =============================================================================

// DNSConfigSyncMessage is sent from Gateway to Agent to sync DNS configuration
type DNSConfigSyncMessage struct {
	Type      string           `json:"type"` // "dns_config_sync"
	AgentID   string           `json:"agent_id"`
	Config    DNSConfiguration `json:"config"`
	Timestamp int64            `json:"timestamp"`
}

// DNSConfigAckMessage is sent from Agent to Gateway to acknowledge config sync
type DNSConfigAckMessage struct {
	Type          string `json:"type"` // "dns_config_ack"
	AgentID       string `json:"agent_id"`
	Success       bool   `json:"success"`
	ConfigVersion int    `json:"config_version"`
	Error         string `json:"error,omitempty"`
	Timestamp     int64  `json:"timestamp"`
}

// DNSMetricsReportMessage is sent from Agent to Gateway to report DNS metrics
type DNSMetricsReportMessage struct {
	Type      string     `json:"type"` // "dns_metrics"
	AgentID   string     `json:"agent_id"`
	Metrics   DNSMetrics `json:"metrics"`
	Timestamp int64      `json:"timestamp"`
}

// =============================================================================
// HELPER METHODS
// =============================================================================

// NewDNSConfiguration creates a new DNSConfiguration with defaults
func NewDNSConfiguration(agentID string, upstreamServers []string) *DNSConfiguration {
	return &DNSConfiguration{
		AgentID:         agentID,
		UpstreamServers: upstreamServers,
		CacheEnabled:    true,
		CacheTTLSeconds: 300,
		CacheMaxSize:    10000,
		DNSSECEnabled:   true,
		LoggingEnabled:  true,
		LogQueries:      false,
		CustomZones:     []DNSZone{},
		SearchDomains:   []string{},
		// CoreDNS must NOT default to :53 or :8080 -- both belong to another
		// service on every Privycs agent:
		//   :53   is dnsmasq's. CoreDNS forwards its external queries to dnsmasq on
		//         127.0.0.1:53 and shielded clients reach CoreDNS through a
		//         PREROUTING REDIRECT :53 -> :5353, so CoreDNS listens on :5353.
		//         A CoreDNS on :53 races dnsmasq for the port on every boot and the
		//         loser dies -- a reboot then came up healthy or DNS-dead at random.
		//   :8080 is CrowdSec's local API, and its bouncers are pinned to it, so
		//         CrowdSec cannot move. When both wanted it, whoever booted first
		//         won and the other crash-looped indefinitely (observed: CoreDNS at
		//         272 restarts, and on an earlier boot CrowdSec at 76 -- meaning
		//         that host silently had no DNS filtering, or no intrusion
		//         protection, for as long as it lasted).
		// The agent-side Corefile generator refuses both ports as a second line of
		// defence; these defaults keep them from ever being stored in the first place.
		CoreDNSPort:           5353,
		CoreDNSPrometheusPort: 9153,
		CoreDNSHealthPort:     8180,
		BindMode:              "internal",
		IsActive:              true,
		SyncStatus:            "pending",
		ConfigVersion:         1,
	}
}

// Validate validates the DNS configuration
func (c *DNSConfiguration) Validate() error {
	if c.AgentID == "" {
		return &DNSValidationError{Field: "agent_id", Message: "agent_id is required"}
	}
	if len(c.UpstreamServers) == 0 {
		return &DNSValidationError{Field: "upstream_servers", Message: "at least one upstream server is required"}
	}
	if c.CacheTTLSeconds < 1 || c.CacheTTLSeconds > 86400 {
		return &DNSValidationError{Field: "cache_ttl_seconds", Message: "cache_ttl_seconds must be between 1 and 86400"}
	}
	if c.CoreDNSPort < 1 || c.CoreDNSPort > 65535 {
		return &DNSValidationError{Field: "coredns_port", Message: "coredns_port must be between 1 and 65535"}
	}
	if c.BindMode != "all" && c.BindMode != "localhost" && c.BindMode != "veth" {
		return &DNSValidationError{Field: "bind_mode", Message: "bind_mode must be 'all', 'localhost', or 'veth'"}
	}
	return nil
}

// DNSValidationError represents a DNS-specific validation error
type DNSValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *DNSValidationError) Error() string {
	return e.Field + ": " + e.Message
}

// IsSynced returns true if the configuration is synced with the agent
func (c *DNSConfiguration) IsSynced() bool {
	return c.SyncStatus == "synced"
}

// NeedsSync returns true if the configuration needs to be synced
func (c *DNSConfiguration) NeedsSync() bool {
	return c.SyncStatus == "pending" || c.SyncStatus == "failed"
}

// ToCorefile generates CoreDNS Corefile content from the configuration
// This is primarily used by the Agent, but can be previewed in Gateway
func (c *DNSConfiguration) ToCorefile() string {
	var config string

	// Main zone configuration
	config += ".:53 {\n"

	// Forward to upstream servers
	config += "    forward ."
	for _, server := range c.UpstreamServers {
		config += " " + server
	}
	config += "\n"

	// Cache settings
	if c.CacheEnabled {
		config += "    cache " + strconv.Itoa(c.CacheTTLSeconds) + "\n"
	}

	// DNSSEC
	if c.DNSSECEnabled {
		config += "    dnssec\n"
	}

	// Logging
	if c.LoggingEnabled {
		config += "    errors\n"
		if c.LogQueries {
			config += "    log\n"
		}
	}

	// Prometheus metrics
	config += "    prometheus :9153\n"

	// Health check
	config += "    health :8080\n"
	config += "    ready :8081\n"

	config += "}\n"

	// Custom zones
	for _, zone := range c.CustomZones {
		config += "\n" + zone.Zone + " {\n"
		config += "    hosts {\n"
		for _, record := range zone.Records {
			if record.Type == "A" || record.Type == "AAAA" {
				name := record.Name
				if name == "@" {
					name = zone.Zone
				} else {
					name = record.Name + "." + zone.Zone
				}
				config += "        " + record.Value + " " + name + "\n"
			}
		}
		config += "        fallthrough\n"
		config += "    }\n"
		config += "}\n"
	}

	return config
}

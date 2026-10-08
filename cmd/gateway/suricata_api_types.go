package main

import "time"

// ============================================================================
// HTTP API REQUEST/RESPONSE TYPES (Admin Only)
// ============================================================================
//
// This file defines all HTTP API types for Suricata management endpoints
// exposed by the Privycs Gateway. These endpoints are restricted to
// administrator users only and provide comprehensive control over remote
// Suricata deployments.
//
// API Endpoints:
// - GET  /api/v1/admin/suricata/status       - Get Suricata status
// - POST /api/v1/admin/suricata/install      - Install Suricata
// - POST /api/v1/admin/suricata/start        - Start service
// - POST /api/v1/admin/suricata/stop         - Stop service
// - POST /api/v1/admin/suricata/restart      - Restart service
// - GET  /api/v1/admin/suricata/alerts       - Query alerts
// - POST /api/v1/admin/suricata/config       - Update configuration
// - GET  /api/v1/admin/suricata/statistics   - Get statistics
//
// COMPLIANCE REQUIREMENTS (CLAUDE.md):
// - Administrator authentication required for ALL endpoints
// - Comprehensive input validation (validate struct tags)
// - Rate limiting enforced on all endpoints
// - Audit logging for all operations
// - RBAC authorization checks

// ============================================================================
// STANDARD ERROR RESPONSE
// ============================================================================

// ErrorResponse is the standardized error response schema returned by all
// Suricata API endpoints when an error occurs. This ensures consistent
// error handling across the entire API surface.
type ErrorResponse struct {
	// Status always set to "error" for error responses
	Status string `json:"status"`

	// Code machine-readable error code for programmatic handling
	// Examples: "VALIDATION_ERROR", "NOT_FOUND", "UNAUTHORIZED", "INTERNAL_ERROR"
	Code string `json:"code"`

	// Message human-readable error description
	Message string `json:"message"`

	// Details optional additional context about the error
	Details string `json:"details,omitempty"`

	// RequestID unique identifier for request tracing and debugging
	RequestID string `json:"request_id,omitempty"`
}

// ============================================================================
// STATUS ENDPOINT TYPES
// ============================================================================

// SuricataStatusRequest used to request current Suricata status for a
// specific agent. Sent as query parameters or JSON body.
//
// Endpoint: GET /api/v1/admin/suricata/status?agent_id={uuid}
type SuricataStatusRequest struct {
	// AgentID uniquely identifies the target agent
	AgentID string `json:"agent_id" validate:"required,uuid4"`
}

// SuricataStatusResponse returns comprehensive Suricata status including
// installation state, service health, performance metrics, and configuration.
type SuricataStatusResponse struct {
	// Status response status ("success" or "error")
	Status string `json:"status"`

	// AgentID identifies the agent this status belongs to
	AgentID string `json:"agent_id"`

	// Installed indicates whether Suricata is installed
	Installed bool `json:"installed"`

	// Running indicates whether Suricata service is active
	Running bool `json:"running"`

	// Version installed Suricata version
	Version string `json:"version"`

	// Metrics real-time performance and alert metrics
	Metrics *SuricataMetricsData `json:"metrics,omitempty"`

	// Config current Suricata configuration
	Config *SuricataConfigData `json:"config,omitempty"`
}

// SuricataMetricsData contains real-time performance metrics and alert
// statistics for a Suricata deployment.
type SuricataMetricsData struct {
	// PacketsPerSecond current packet processing rate
	PacketsPerSecond int64 `json:"packets_per_second"`

	// DropRate percentage of packets dropped
	DropRate float64 `json:"drop_rate"`

	// CPUUsage percentage of CPU utilized
	CPUUsage float64 `json:"cpu_usage"`

	// MemoryUsageMB memory consumed in megabytes
	MemoryUsageMB int `json:"memory_usage_mb"`

	// RulesLoaded total number of rules loaded
	RulesLoaded int `json:"rules_loaded"`

	// RulesEnabled number of rules currently enabled
	RulesEnabled int `json:"rules_enabled"`

	// AlertsCritical count of critical alerts in last period
	AlertsCritical int `json:"alerts_critical"`

	// AlertsHigh count of high severity alerts in last period
	AlertsHigh int `json:"alerts_high"`

	// AlertsMedium count of medium severity alerts in last period
	AlertsMedium int `json:"alerts_medium"`

	// AlertsLow count of low severity alerts in last period
	AlertsLow int `json:"alerts_low"`
}

// SuricataConfigData contains current Suricata configuration settings.
type SuricataConfigData struct {
	// Interface network interface being monitored
	Interface string `json:"interface"`

	// HomeNet protected network range in CIDR notation
	HomeNet string `json:"home_net"`

	// Mode operation mode ("ids" or "ips")
	Mode string `json:"mode"`

	// AutoBanEnabled whether automatic IP banning is enabled
	AutoBanEnabled bool `json:"auto_ban_enabled"`

	// EnabledCategories list of enabled threat categories
	EnabledCategories []string `json:"enabled_categories"`
}

// ============================================================================
// INSTALLATION ENDPOINT TYPES
// ============================================================================

// SuricataInstallRequest initiates Suricata installation on a remote agent.
//
// Endpoint: POST /api/v1/admin/suricata/install
type SuricataInstallRequest struct {
	// AgentID target agent for installation
	AgentID string `json:"agent_id" validate:"required,uuid4"`

	// Interface network interface to monitor
	Interface string `json:"interface" validate:"required,alphanum"`

	// HomeNet protected network range in CIDR notation
	HomeNet string `json:"home_net" validate:"required,cidr"`
}

// SuricataInstallResponse returns installation session information.
// The SessionID can be used to stream installation progress via WebSocket.
type SuricataInstallResponse struct {
	// Status response status ("success" or "error")
	Status string `json:"status"`

	// Message human-readable status message
	Message string `json:"message"`

	// SessionID unique identifier for WebSocket progress streaming
	// Connect to: ws://gateway/api/v1/admin/suricata/install/stream?session_id={uuid}
	SessionID string `json:"session_id"`
}

// ============================================================================
// SERVICE CONTROL ENDPOINT TYPES
// ============================================================================

// SuricataServiceControlRequest controls Suricata service state (start/stop/restart).
//
// Endpoint: POST /api/v1/admin/suricata/{action}
// Where {action} is one of: start, stop, restart
type SuricataServiceControlRequest struct {
	// AgentID target agent for service control
	AgentID string `json:"agent_id" validate:"required,uuid4"`

	// Action service operation to perform
	Action string `json:"action" validate:"required,oneof=start stop restart"`
}

// SuricataServiceControlResponse returns service control operation result.
type SuricataServiceControlResponse struct {
	// Status response status ("success" or "error")
	Status string `json:"status"`

	// Message human-readable status message
	Message string `json:"message"`

	// Running current service running state after operation
	Running bool `json:"running"`
}

// ============================================================================
// ALERTS QUERY ENDPOINT TYPES
// ============================================================================

// SuricataAlertsRequest queries historical Suricata alerts with filtering
// and pagination support.
//
// Endpoint: GET /api/v1/admin/suricata/alerts
type SuricataAlertsRequest struct {
	// AgentID filter alerts by agent (optional, empty = all agents)
	AgentID string `json:"agent_id" validate:"omitempty,uuid4"`

	// TimeRange time window for alerts
	// Valid values: '1h', '24h', '7d', '30d'
	TimeRange string `json:"time_range" validate:"omitempty,oneof=1h 24h 7d 30d 1y all"`

	// Severity filter by severity level (optional, empty = all severities)
	Severity string `json:"severity" validate:"omitempty,oneof=critical high medium low"`

	// Category filter by threat category (optional, empty = all categories)
	Category string `json:"category" validate:"omitempty"`

	// Limit maximum number of alerts to return (default: 100, no max limit)
	Limit int `json:"limit" validate:"omitempty,gte=0"`

	// Offset pagination offset (default: 0)
	Offset int `json:"offset" validate:"omitempty,gte=0"`
}

// SuricataAlertsResponse returns paginated alert results.
type SuricataAlertsResponse struct {
	// Status response status ("success" or "error")
	Status string `json:"status"`

	// Count total number of alerts matching the query
	Count int `json:"count"`

	// Alerts array of alert data (limited by Limit parameter)
	Alerts []SuricataAlertData `json:"alerts"`
}

// SuricataAlertData contains comprehensive alert information for API responses.
// This includes all relevant fields from the database model for complete alert details.
type SuricataAlertData struct {
	// ID database primary key (alert_id from database)
	ID string `json:"id"`

	// AgentID agent that generated the alert
	AgentID string `json:"agent_id"`

	// AgentName human-readable agent name for display
	AgentName string `json:"agent_name,omitempty"`

	// Timestamp when the alert occurred
	Timestamp time.Time `json:"timestamp"`

	// FlowID uniquely identifies the network flow
	FlowID int64 `json:"flow_id"`

	// InIface network interface where traffic was captured
	InIface string `json:"in_iface"`

	// EventType classification of the event
	EventType string `json:"event_type"`

	// SrcIP source IP address
	SrcIP string `json:"src_ip"`

	// SrcPort source port number
	SrcPort int `json:"src_port"`

	// DestIP destination IP address
	DestIP string `json:"dest_ip"`

	// DestPort destination port number
	DestPort int `json:"dest_port"`

	// Proto transport protocol (TCP, UDP, ICMP, etc.)
	Proto string `json:"proto"`

	// Signature Suricata rule signature
	Signature string `json:"signature"`

	// SignatureID unique identifier for the Suricata rule
	SignatureID int `json:"signature_id"`

	// Gid generator ID for the rule
	Gid int `json:"gid"`

	// Rev revision number of the rule
	Rev int `json:"rev"`

	// Category threat category
	Category string `json:"category"`

	// Severity alert severity level
	Severity string `json:"severity"`

	// Action action taken by Suricata (alert, drop, reject, pass)
	Action string `json:"action"`

	// HTTPHostname HTTP Host header value (if HTTP traffic)
	HTTPHostname string `json:"http_hostname,omitempty"`

	// HTTPURL requested URL path and query string (if HTTP traffic)
	HTTPURL string `json:"http_url,omitempty"`

	// HTTPMethod HTTP request method (if HTTP traffic)
	HTTPMethod string `json:"http_method,omitempty"`

	// HTTPUserAgent HTTP User-Agent header value (if HTTP traffic)
	HTTPUserAgent string `json:"http_user_agent,omitempty"`

	// HTTPStatus HTTP response status code (if HTTP traffic)
	HTTPStatus int `json:"http_status,omitempty"`

	// PayloadPrintable printable representation of packet payload
	PayloadPrintable string `json:"payload_printable,omitempty"`

	// AutoBanTriggered whether this alert triggered an automatic ban
	AutoBanTriggered bool `json:"auto_ban_triggered"`

	// CrowdSecDecisionID foreign key to CrowdSec decision if auto-ban triggered
	CrowdSecDecisionID *int `json:"crowdsec_decision_id,omitempty"`

	// Unified Threat Taxonomy Fields
	ThreatDomain             *string    `json:"threat_domain,omitempty"`
	ThreatCategoryID         *string    `json:"threat_category_id,omitempty"`
	ThreatCategoryName       *string    `json:"threat_category_name,omitempty"`
	ThreatSubcategoryID      *string    `json:"threat_subcategory_id,omitempty"`
	ThreatSubcategoryName    *string    `json:"threat_subcategory_name,omitempty"`
	ThreatSeverity           *string    `json:"threat_severity,omitempty"`
	ThreatPriority           *int       `json:"threat_priority,omitempty"`
	MitreTacticID            *string    `json:"mitre_tactic_id,omitempty"`
	ClassificationConfidence *float64   `json:"classification_confidence,omitempty"`
	ClassifiedAt             *time.Time `json:"classified_at,omitempty"`
}

// ============================================================================
// CONFIGURATION UPDATE ENDPOINT TYPES
// ============================================================================

// SuricataConfigUpdateRequest updates Suricata configuration settings.
// All fields are optional (only provided fields are updated).
//
// Endpoint: POST /api/v1/admin/suricata/config
type SuricataConfigUpdateRequest struct {
	// AgentID target agent for configuration update
	AgentID string `json:"agent_id" validate:"required,uuid4"`

	// AutoBanEnabled enable/disable automatic IP banning
	AutoBanEnabled *bool `json:"auto_ban_enabled,omitempty"`

	// AutoBanCritical enable auto-ban for critical severity alerts
	AutoBanCritical *bool `json:"auto_ban_critical,omitempty"`

	// AutoBanHigh enable auto-ban for high severity alerts
	AutoBanHigh *bool `json:"auto_ban_high,omitempty"`

	// AutoBanMedium enable auto-ban for medium severity alerts
	AutoBanMedium *bool `json:"auto_ban_medium,omitempty"`

	// AutoBanLow enable auto-ban for low severity alerts
	AutoBanLow *bool `json:"auto_ban_low,omitempty"`

	// BanDurationCritical ban duration for critical threats (e.g., "24h")
	BanDurationCritical *string `json:"ban_duration_critical,omitempty" validate:"omitempty,duration"`

	// BanDurationHigh ban duration for high severity threats (e.g., "1h")
	BanDurationHigh *string `json:"ban_duration_high,omitempty" validate:"omitempty,duration"`

	// BanDurationMedium ban duration for medium severity threats (e.g., "30m")
	BanDurationMedium *string `json:"ban_duration_medium,omitempty" validate:"omitempty,duration"`

	// BanDurationLow ban duration for low severity threats (e.g., "15m")
	BanDurationLow *string `json:"ban_duration_low,omitempty" validate:"omitempty,duration"`

	// AutoBanCategories specific threat categories that trigger auto-ban
	AutoBanCategories []string `json:"auto_ban_categories,omitempty"`

	// AutoBanExcludedCategories categories that never trigger auto-ban. A pointer
	// so an explicit [] ("exclude nothing") differs from an absent field.
	AutoBanExcludedCategories *[]string `json:"auto_ban_excluded_categories,omitempty"`

	// ThresholdCount number of alerts required within time window to trigger ban
	ThresholdCount *int `json:"threshold_count,omitempty" validate:"omitempty,gte=1,lte=100"`

	// ThresholdWindow time window for counting alerts (e.g., "5m", "1h")
	ThresholdWindow *string `json:"threshold_window,omitempty" validate:"omitempty,duration"`

	// AutoUpdateEnabled enable periodic agent-side Suricata ruleset updates
	AutoUpdateEnabled *bool `json:"auto_update_enabled,omitempty"`

	// AutoUpdateFrequency ruleset update interval, units m/h/d/w/M/Y (e.g. "1d")
	AutoUpdateFrequency *string `json:"auto_update_frequency,omitempty"`

	// AutoUpdateHour / AutoUpdateMinute fixed nightly run time (0-23 / 0-59),
	// applied for daily-and-coarser frequencies.
	AutoUpdateHour   *int `json:"auto_update_hour,omitempty"`
	AutoUpdateMinute *int `json:"auto_update_minute,omitempty"`

	// RespectCrowdSecWhitelist skip auto-ban for IPs whitelisted in CrowdSec
	RespectCrowdSecWhitelist *bool `json:"respect_crowdsec_whitelist,omitempty"`

	// EnableETOpen enable Emerging Threats Open ruleset
	EnableETOpen *bool `json:"enable_et_open,omitempty"`

	// EnableETProapi enable Emerging Threats Pro ruleset (requires subscription)
	EnableETProapi *bool `json:"enable_et_pro,omitempty"`
}

// SuricataConfigUpdateResponse confirms configuration update.
type SuricataConfigUpdateResponse struct {
	// Status response status ("success" or "error")
	Status string `json:"status"`

	// Message human-readable confirmation message
	Message string `json:"message"`
}

// ============================================================================
// STATISTICS ENDPOINT TYPES
// ============================================================================

// SuricataStatisticsRequest queries aggregated statistics for a time period.
//
// Endpoint: GET /api/v1/admin/suricata/statistics
type SuricataStatisticsRequest struct {
	// AgentID filter statistics by agent (optional, empty = all agents)
	AgentID string `json:"agent_id" validate:"omitempty,uuid4"`

	// TimeRange time window for statistics
	// Valid values: '1h', '24h', '7d', '30d'
	TimeRange string `json:"time_range" validate:"omitempty,oneof=1h 24h 7d 30d 1y all"`
}

// SuricataStatisticsResponse returns aggregated statistics and analytics.
type SuricataStatisticsResponse struct {
	// Status response status ("success" or "error")
	Status string `json:"status"`

	// AgentID agent these statistics belong to (or "all" for aggregated)
	AgentID string `json:"agent_id"`

	// Statistics aggregated statistical data
	Statistics *SuricataStatisticsData `json:"statistics"`
}

// SuricataStatisticsData contains aggregated statistics for analytics and
// reporting purposes. This includes alert distributions, top attackers,
// top signatures, and performance metrics.
type SuricataStatisticsData struct {
	// TotalAlerts total number of alerts in time period
	TotalAlerts int `json:"total_alerts"`

	// AlertsBySeverity alert count grouped by severity level
	// Keys: "critical", "high", "medium", "low"
	AlertsBySeverity map[string]int `json:"alerts_by_severity"`

	// AlertsByCategory alert count grouped by threat category
	// Keys: category names from Suricata rules
	AlertsByCategory map[string]int `json:"alerts_by_category"`

	// TopAttackerIPs most frequent source IPs triggering alerts
	TopAttackerIPs []IPCount `json:"top_attacker_ips"`

	// TopSignatures most frequently triggered Suricata signatures
	TopSignatures []SignatureCount `json:"top_signatures"`

	// AutoBansTriggered total number of automatic bans triggered
	AutoBansTriggered int `json:"auto_bans_triggered"`

	// PacketsAnalyzed total packets analyzed by Suricata
	PacketsAnalyzed int64 `json:"packets_analyzed"`

	// AverageDropRate average packet drop rate percentage
	AverageDropRate float64 `json:"average_drop_rate"`
}

// IPCount represents an IP address and its associated alert count.
// Used for top attacker statistics.
type IPCount struct {
	// IP source IP address
	IP string `json:"ip"`

	// Count number of alerts triggered by this IP
	Count int `json:"count"`
}

// SignatureCount represents a Suricata signature and its trigger count.
// Used for top signature statistics.
type SignatureCount struct {
	// Signature human-readable signature description
	Signature string `json:"signature"`

	// SignatureID Suricata rule ID
	SignatureID int `json:"signature_id"`

	// Count number of times this signature was triggered
	Count int `json:"count"`
}

// SuricataAlertStatistics represents aggregated Suricata alert statistics for fast metrics display.
// This is returned by COUNT-only queries for performance optimization.
type SuricataAlertStatistics struct {
	// AgentID the agent these statistics are for
	AgentID string `json:"agent_id"`

	// TotalCount total number of alerts matching the filter
	TotalCount int `json:"total_count"`

	// CriticalCount number of critical severity alerts
	CriticalCount int `json:"critical_count"`

	// HighCount number of high severity alerts
	HighCount int `json:"high_count"`

	// MediumCount number of medium severity alerts
	MediumCount int `json:"medium_count"`

	// LowCount number of low severity alerts
	LowCount int `json:"low_count"`
}

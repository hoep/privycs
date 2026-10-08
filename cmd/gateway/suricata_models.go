package main

import "time"

// ============================================================================
// DATABASE MODELS
// ============================================================================
//
// This file defines all database model structs for Suricata persistence in
// PostgreSQL with TimescaleDB extensions. These models map directly to the
// database schema defined in migration 035_create_suricata_tables.sql.
//
// Database Tables:
// - suricata_status      : Real-time status snapshots (TimescaleDB hypertable)
// - suricata_alerts      : Security alert events (TimescaleDB hypertable)
// - suricata_auto_bans   : Automatic IP ban audit trail
// - suricata_config      : Per-agent configuration settings
// - compliance_violations: CLAUDE.md compliance enforcement tracking
//
// COMPLIANCE REQUIREMENTS (CLAUDE.md):
// - All queries MUST use parameterized statements (NO string concatenation)
// - Field-level encryption for sensitive data (AES-256-GCM)
// - Comprehensive indexes for query performance (P95 < 100ms)
// - Audit logging for all modifications
// - GDPR compliance (data retention policies, right to erasure)

// ============================================================================
// SURICATA STATUS MODEL
// ============================================================================

// SuricataStatus represents the suricata_status table which stores periodic
// snapshots of Suricata installation status, service health, performance
// metrics, and alert statistics.
//
// This is a TimescaleDB hypertable partitioned by timestamp for efficient
// time-series queries and automatic data retention policies.
//
// Table: suricata_status
// Indexes:
// - idx_suricata_status_agent_time (agent_id, timestamp DESC)
// - idx_suricata_status_timestamp (timestamp DESC)
type SuricataStatus struct {
	// ID primary key (auto-increment)
	ID int `db:"id"`

	// AgentID uniquely identifies the remote agent
	AgentID string `db:"agent_id"`

	// Installed indicates whether Suricata is installed
	Installed bool `db:"installed"`

	// ServiceRunning indicates whether Suricata service is active
	ServiceRunning bool `db:"service_running"`

	// Version installed Suricata version (e.g., "7.0.0")
	Version string `db:"version"`

	// RulesetVersion installed ruleset version/date
	RulesetVersion string `db:"ruleset_version"`

	// Interface network interface Suricata is monitoring
	Interface string `db:"interface"`

	// HomeNet protected network range in CIDR notation
	HomeNet string `db:"home_net"`

	// Mode operation mode ("ids" or "ips")
	Mode string `db:"mode"`

	// PacketsPerSecond current packet processing rate
	PacketsPerSecond int64 `db:"packets_per_second"`

	// DropRate percentage of packets dropped
	DropRate float64 `db:"drop_rate"`

	// CPUUsage percentage of CPU utilized by Suricata
	CPUUsage float64 `db:"cpu_usage"`

	// MemoryUsageMB memory consumed by Suricata in megabytes
	MemoryUsageMB int `db:"memory_usage_mb"`

	// RulesLoaded total number of rules loaded
	RulesLoaded int `db:"rules_loaded"`

	// RulesEnabled number of rules currently enabled
	RulesEnabled int `db:"rules_enabled"`

	// AlertsCritical count of critical severity alerts (last period)
	AlertsCritical int `db:"alerts_critical"`

	// AlertsHigh count of high severity alerts (last period)
	AlertsHigh int `db:"alerts_high"`

	// AlertsMedium count of medium severity alerts (last period)
	AlertsMedium int `db:"alerts_medium"`

	// AlertsLow count of low severity alerts (last period)
	AlertsLow int `db:"alerts_low"`

	// Timestamp when this status snapshot was captured
	Timestamp time.Time `db:"timestamp"`
}

// ============================================================================
// SURICATA ALERT MODEL
// ============================================================================

// SuricataAlert represents the suricata_alerts table which stores all
// security alert events detected by Suricata across all agents.
//
// This is a TimescaleDB hypertable partitioned by timestamp with automatic
// compression after 7 days. Comprehensive indexes enable fast querying by
// agent, time range, severity, category, and IP addresses.
//
// Table: suricata_alerts
// Indexes:
// - idx_suricata_alerts_agent_time (agent_id, timestamp DESC)
// - idx_suricata_alerts_severity (severity, timestamp DESC)
// - idx_suricata_alerts_src_ip (src_ip, timestamp DESC)
// - idx_suricata_alerts_signature_id (signature_id, timestamp DESC)
// - idx_suricata_alerts_category (category, timestamp DESC)
// - idx_suricata_alerts_auto_ban (auto_ban_triggered, timestamp DESC)
type SuricataAlert struct {
	// ID primary key (auto-increment)
	ID int `db:"id"`

	// AlertID unique identifier for this alert event
	AlertID string `db:"alert_id"`

	// AgentID identifies the agent that generated this alert
	AgentID string `db:"agent_id"`

	// Timestamp when the alert was generated
	Timestamp time.Time `db:"timestamp"`

	// FlowID uniquely identifies the network flow
	FlowID int64 `db:"flow_id"`

	// InIface network interface where traffic was captured
	InIface string `db:"in_iface"`

	// EventType classification of the event
	EventType string `db:"event_type"`

	// SrcIP source IP address of the traffic
	SrcIP string `db:"src_ip"`

	// SrcPort source port number
	SrcPort int `db:"src_port"`

	// DestIP destination IP address of the traffic
	DestIP string `db:"dest_ip"`

	// DestPort destination port number
	DestPort int `db:"dest_port"`

	// Proto transport protocol (TCP, UDP, ICMP, etc.)
	Proto string `db:"proto"`

	// Signature human-readable description of detected threat
	Signature string `db:"signature"`

	// SignatureID unique identifier for the Suricata rule
	SignatureID int `db:"signature_id"`

	// Gid generator ID for the rule
	Gid int `db:"gid"`

	// Rev revision number of the rule
	Rev int `db:"rev"`

	// Category threat category
	Category string `db:"category"`

	// Severity threat severity level (critical, high, medium, low)
	Severity string `db:"severity"`

	// Action action taken by Suricata (alert, drop, reject, pass)
	Action string `db:"action"`

	// HTTPHostname HTTP Host header value (if HTTP traffic)
	HTTPHostname string `db:"http_hostname"`

	// HTTPURL requested URL path and query string (if HTTP traffic)
	HTTPURL string `db:"http_url"`

	// HTTPMethod HTTP request method (if HTTP traffic)
	HTTPMethod string `db:"http_method"`

	// HTTPUserAgent HTTP User-Agent header value (if HTTP traffic)
	HTTPUserAgent string `db:"http_user_agent"`

	// HTTPStatus HTTP response status code (if HTTP traffic)
	HTTPStatus int `db:"http_status"`

	// PayloadPrintable printable representation of packet payload
	PayloadPrintable string `db:"payload_printable"`

	// AutoBanTriggered whether this alert triggered an automatic ban
	AutoBanTriggered bool `db:"auto_ban_triggered"`

	// CrowdSecDecisionID foreign key to CrowdSec decision if auto-ban triggered
	CrowdSecDecisionID *int `db:"crowdsec_decision_id"`

	// Metadata additional structured metadata stored as JSONB
	Metadata string `db:"metadata"`

	// CreatedAt record creation timestamp
	CreatedAt time.Time `db:"created_at"`

	// ThreatDomain unified threat taxonomy domain (Level 1)
	ThreatDomain *string `db:"threat_domain" json:"threat_domain,omitempty"`

	// ThreatCategoryID unified category ID (Level 2)
	ThreatCategoryID *string `db:"threat_category_id" json:"threat_category_id,omitempty"`

	// ThreatCategoryName human-readable unified category name
	ThreatCategoryName *string `db:"threat_category_name" json:"threat_category_name,omitempty"`

	// ThreatSubcategoryID unified subcategory ID (Level 3)
	ThreatSubcategoryID *string `db:"threat_subcategory_id" json:"threat_subcategory_id,omitempty"`

	// ThreatSubcategoryName human-readable unified subcategory name
	ThreatSubcategoryName *string `db:"threat_subcategory_name" json:"threat_subcategory_name,omitempty"`

	// ThreatSeverity unified threat severity (low, medium, high, critical)
	ThreatSeverity *string `db:"threat_severity" json:"threat_severity,omitempty"`

	// ThreatPriority unified response priority (1=highest, 5=lowest)
	ThreatPriority *int `db:"threat_priority" json:"threat_priority,omitempty"`

	// MitreTacticID MITRE ATT&CK Tactic ID (e.g., TA0043)
	MitreTacticID *string `db:"mitre_tactic_id" json:"mitre_tactic_id,omitempty"`

	// ClassificationConfidence classification confidence score (0.0 to 1.0)
	ClassificationConfidence *float64 `db:"classification_confidence" json:"classification_confidence,omitempty"`

	// ClassifiedAt timestamp when threat was classified
	ClassifiedAt *time.Time `db:"classified_at" json:"classified_at,omitempty"`
}

// ============================================================================
// SURICATA AUTO-BAN MODEL
// ============================================================================

// SuricataAutoBan represents the suricata_auto_bans table which maintains
// an audit trail of all automatic IP bans triggered by Suricata alerts.
//
// This table enables compliance reporting, ban duration tracking, and
// integration with CrowdSec for distributed threat intelligence.
//
// Table: suricata_auto_bans
// Indexes:
// - idx_suricata_auto_bans_agent_time (agent_id, ban_timestamp DESC)
// - idx_suricata_auto_bans_ip (ip_address, ban_timestamp DESC)
// - idx_suricata_auto_bans_severity (severity, ban_timestamp DESC)
type SuricataAutoBan struct {
	// ID primary key (auto-increment)
	ID int `db:"id"`

	// AlertID references the alert that triggered this ban
	AlertID string `db:"alert_id"`

	// AgentID identifies the agent that triggered the ban
	AgentID string `db:"agent_id"`

	// IPAddress is the IP address being banned
	IPAddress string `db:"ip_address"`

	// BanDuration duration of the ban (e.g., "1h", "24h", "168h")
	BanDuration string `db:"ban_duration"`

	// Severity threat severity that triggered the ban
	Severity string `db:"severity"`

	// Signature Suricata rule signature that triggered the ban
	Signature string `db:"signature"`

	// SignatureID Suricata rule ID
	SignatureID int `db:"signature_id"`

	// Category threat category
	Category string `db:"category"`

	// AlertTimestamp when the original alert occurred
	AlertTimestamp time.Time `db:"alert_timestamp"`

	// SrcPort source port from the alert
	SrcPort int `db:"src_port"`

	// DestIP destination IP from the alert
	DestIP string `db:"dest_ip"`

	// DestPort destination port from the alert
	DestPort int `db:"dest_port"`

	// Protocol transport protocol from the alert
	Protocol string `db:"protocol"`

	// Payload printable payload excerpt from the alert
	Payload string `db:"payload"`

	// BanTimestamp when the ban was executed
	BanTimestamp time.Time `db:"ban_timestamp"`

	// CrowdSecDecisionID foreign key to CrowdSec decision
	CrowdSecDecisionID *int `db:"crowdsec_decision_id"`
}

// ============================================================================
// SURICATA CONFIGURATION MODEL
// ============================================================================

// SuricataConfig represents the suricata_config table which stores
// per-agent Suricata configuration settings including network parameters,
// operation mode, auto-ban policies, and ruleset preferences.
//
// Table: suricata_config
// Indexes:
// - idx_suricata_config_agent_id (agent_id) UNIQUE
type SuricataConfig struct {
	// ID primary key (auto-increment)
	ID int `db:"id"`

	// AgentID uniquely identifies the agent (UNIQUE constraint)
	AgentID string `db:"agent_id"`

	// Interface network interface to monitor
	Interface string `db:"interface"`

	// HomeNet protected network range in CIDR notation
	HomeNet string `db:"home_net"`

	// ExternalNet external network definition (default: "!$HOME_NET")
	ExternalNet string `db:"external_net"`

	// Mode operation mode ("ids" or "ips")
	Mode string `db:"mode"`

	// Threads number of packet processing threads
	Threads int `db:"threads"`

	// RingSize packet capture ring buffer size
	RingSize int `db:"ring_size"`

	// UseMmap whether to use memory-mapped packet capture
	UseMmap bool `db:"use_mmap"`

	// AutoBanEnabled master switch for automatic IP banning
	AutoBanEnabled bool `db:"auto_ban_enabled"`

	// AutoBanCritical enable auto-ban for critical severity alerts
	AutoBanCritical bool `db:"auto_ban_critical"`

	// AutoBanHigh enable auto-ban for high severity alerts
	AutoBanHigh bool `db:"auto_ban_high"`

	// AutoBanMedium enable auto-ban for medium severity alerts
	AutoBanMedium bool `db:"auto_ban_medium"`

	// AutoBanLow enable auto-ban for low severity alerts
	AutoBanLow bool `db:"auto_ban_low"`

	// BanDurationCritical ban duration for critical threats (e.g., "24h")
	BanDurationCritical string `db:"ban_duration_critical"`

	// BanDurationHigh ban duration for high severity threats (e.g., "1h")
	BanDurationHigh string `db:"ban_duration_high"`

	// BanDurationMedium ban duration for medium severity threats (e.g., "30m")
	BanDurationMedium string `db:"ban_duration_medium"`

	// BanDurationLow ban duration for low severity threats (e.g., "15m")
	BanDurationLow string `db:"ban_duration_low"`

	// AutoBanCategories specific threat categories that trigger auto-ban (JSONB)
	// Example: ["Exploit", "Malware", "Botnet"]
	AutoBanCategories string `db:"auto_ban_categories"`

	// AutoBanExcludedCategories categories that never trigger auto-ban (JSONB),
	// checked before severity and AutoBanCategories. Empty string means "not set"
	// and resolves to defaultAutoBanExcludedCategories; "[]" excludes nothing.
	AutoBanExcludedCategories string `db:"auto_ban_excluded_categories"`

	// ThresholdCount number of alerts required within time window to trigger ban
	ThresholdCount int `db:"threshold_count"`

	// ThresholdWindow time window for counting alerts (e.g., "5m", "1h")
	ThresholdWindow string `db:"threshold_window"`

	// RespectCrowdSecWhitelist whether to check CrowdSec whitelist before banning
	RespectCrowdSecWhitelist bool `db:"respect_crowdsec_whitelist"`

	// EnableETOpen enable Emerging Threats Open ruleset
	EnableETOpen bool `db:"enable_et_open"`

	// EnableETPro enable Emerging Threats Pro ruleset (requires subscription)
	EnableETPro bool `db:"enable_et_pro"`

	// EnableCustomRules enable custom user-defined rules
	EnableCustomRules bool `db:"enable_custom_rules"`

	// EveLogPath path to Suricata EVE JSON log file
	EveLogPath string `db:"eve_log_path"`

	// AutoUpdateEnabled when true the agent periodically runs suricata-update.
	AutoUpdateEnabled bool `db:"auto_update_enabled"`

	// AutoUpdateFrequency human duration (m/h/d/w/M/Y, case-sensitive: m=minutes,
	// M=months) parsed agent-side; min 1m, default "1d".
	AutoUpdateFrequency string `db:"auto_update_frequency"`

	// AutoUpdateHour / AutoUpdateMinute fixed wall-clock time (0-23 / 0-59) the
	// agent runs the update at for daily-and-coarser frequencies. Default 03:00.
	AutoUpdateHour   int `db:"auto_update_hour"`
	AutoUpdateMinute int `db:"auto_update_minute"`

	// CreatedAt record creation timestamp
	CreatedAt time.Time `db:"created_at"`

	// UpdatedAt last modification timestamp
	UpdatedAt time.Time `db:"updated_at"`
}

// ============================================================================
// COMPLIANCE VIOLATION MODEL
// ============================================================================

// ComplianceViolation represents the compliance_violations table which
// tracks violations of CLAUDE.md development standards detected in agent
// code during deployment validation and runtime monitoring.
//
// This enables automated enforcement of:
// - NO hardcoded values
// - Proper input validation
// - SQL parameterization
// - Error handling
// - NO emojis in messages
//
// Table: compliance_violations
// Indexes:
// - idx_compliance_violations_agent_time (agent_id, timestamp DESC)
// - idx_compliance_violations_severity (severity, timestamp DESC)
// - idx_compliance_violations_resolved (resolved, timestamp DESC)
type ComplianceViolation struct {
	// ID primary key (auto-increment)
	ID int `db:"id"`

	// AgentID identifies the agent with compliance violation
	AgentID string `db:"agent_id"`

	// ViolationType classification of the violation
	// Examples: "HARDCODED_VALUE", "MISSING_VALIDATION", "SQL_INJECTION_RISK",
	// "MISSING_ERROR_HANDLING", "EMOJI_IN_MESSAGE"
	ViolationType string `db:"violation_type"`

	// Description human-readable description of the violation
	Description string `db:"description"`

	// CodeSnippet excerpt of the violating code
	CodeSnippet string `db:"code_snippet"`

	// Severity severity level of the violation
	// Values: "critical", "high", "medium", "low"
	Severity string `db:"severity"`

	// Resolved whether the violation has been remediated
	Resolved bool `db:"resolved"`

	// Timestamp when the violation was detected
	Timestamp time.Time `db:"timestamp"`
}

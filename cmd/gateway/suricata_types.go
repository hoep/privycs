package main

import "time"

// ============================================================================
// WEBSOCKET MESSAGE TYPES (Agent ↔ Gateway Communication)
// ============================================================================
//
// This file defines all WebSocket message types used for real-time
// communication between Privycs Gateway and remote agents for Suricata
// IDS/IPS management, monitoring, and alert streaming.
//
// These types are used for bidirectional communication:
// - Gateway → Agent: Commands (install, start, stop, restart, status, alerts)
// - Agent → Gateway: Status updates, alert events, installation progress
//
// COMPLIANCE REQUIREMENTS (CLAUDE.md):
// - NO hardcoded values (all values must be dynamic)
// - Comprehensive validation tags on all public fields
// - Proper error handling with detailed error information
// - Security-first design (input validation, sanitization)
// - Enterprise-grade observability (timestamps, tracing)

// ============================================================================
// MESSAGE TYPE CONSTANTS
// ============================================================================

// Command types sent from Gateway to Agent
const (
	// CmdSuricataInstall initiates Suricata installation on remote agent
	CmdSuricataInstall = "suricata_install"

	// CmdSuricataStart starts the Suricata service on remote agent
	CmdSuricataStart = "suricata_start"

	// CmdSuricataStop stops the Suricata service on remote agent
	CmdSuricataStop = "suricata_stop"

	// CmdSuricataRestart restarts the Suricata service on remote agent
	CmdSuricataRestart = "suricata_restart"

	// CmdSuricataGetStatus requests current Suricata status from agent
	CmdSuricataGetStatus = "suricata_get_status"

	// CmdSuricataGetAlerts requests alert history from agent
	CmdSuricataGetAlerts = "suricata_get_alerts"

	// CmdSuricataReloadRules reloads Suricata rules without service restart
	CmdSuricataReloadRules = "suricata_reload_rules"
)

// Event types sent from Agent to Gateway
const (
	// EventSuricataStatusUpdate periodic status update from agent
	EventSuricataStatusUpdate = "suricata_status_update"

	// EventSuricataAlert real-time security alert event
	EventSuricataAlert = "suricata_alert"

	// EventSuricataInstallProgress installation progress update
	EventSuricataInstallProgress = "suricata_install_progress"

	// EventSuricataAutoBan automatic IP ban event triggered by alert
	EventSuricataAutoBan = "suricata_auto_ban"
)

// ============================================================================
// COMMAND REQUEST/RESPONSE TYPES
// ============================================================================

// SuricataCommandRequest sent from Gateway to Agent via WebSocket to execute
// Suricata management commands (install, start, stop, restart, status, etc.).
//
// The Command field must be one of the CmdSuricata* constants.
// Arguments are command-specific parameters passed as key-value pairs.
type SuricataCommandRequest struct {
	// Command specifies the operation to execute
	// Valid values: 'install', 'start', 'stop', 'restart', 'get_status', 'get_alerts', 'reload_rules'
	Command string `json:"command" validate:"required,oneof=install start stop restart get_status get_alerts reload_rules"`

	// Arguments contains command-specific parameters
	// Example for 'install': {"interface": "eth0", "home_net": "10.0.0.0/8"}
	Arguments map[string]interface{} `json:"arguments,omitempty"`
}

// SuricataCommandResponse sent from Agent to Gateway via WebSocket after
// executing a command. Contains success status, human-readable message,
// structured data payload, and error information.
type SuricataCommandResponse struct {
	// Success indicates whether the command executed successfully
	Success bool `json:"success"`

	// Message provides a human-readable status message
	Message string `json:"message" validate:"required"`

	// Data contains command-specific structured response data
	// Example: {"version": "7.0.0", "installed": true}
	Data map[string]interface{} `json:"data,omitempty"`

	// Error contains detailed error information if Success is false
	Error *string `json:"error,omitempty"`
}

// ============================================================================
// STATUS UPDATE TYPES
// ============================================================================

// SuricataStatusUpdate sent periodically from Agent to Gateway to provide
// real-time monitoring of Suricata installation status, service health,
// performance metrics, and alert statistics.
//
// This enables the Gateway to maintain an up-to-date view of all remote
// Suricata deployments for dashboard display and alerting.
type SuricataStatusUpdate struct {
	// AgentID uniquely identifies the remote agent
	AgentID string `json:"agent_id" validate:"required,uuid4"`

	// Installed indicates whether Suricata is installed on the agent
	Installed bool `json:"installed"`

	// ServiceRunning indicates whether the Suricata service is active
	ServiceRunning bool `json:"service_running"`

	// Version is the installed Suricata version (e.g., "7.0.0")
	Version string `json:"version" validate:"omitempty,semver"`

	// Interface is the network interface Suricata is monitoring
	Interface string `json:"interface" validate:"required_if=Installed true"`

	// HomeNet defines the protected network range in CIDR notation
	HomeNet string `json:"home_net" validate:"required_if=Installed true,cidr"`

	// Mode specifies IDS or IPS operation mode
	Mode string `json:"mode" validate:"required_if=Installed true,oneof=ids ips"`

	// PacketsPerSecond current packet processing rate
	PacketsPerSecond int64 `json:"packets_per_second" validate:"gte=0"`

	// DropRate percentage of packets dropped (0.0-100.0)
	DropRate float64 `json:"drop_rate" validate:"gte=0,lte=100"`

	// CPUUsage percentage of CPU utilized by Suricata (0.0-100.0)
	CPUUsage float64 `json:"cpu_usage" validate:"gte=0,lte=100"`

	// MemoryUsageMB memory consumed by Suricata in megabytes
	MemoryUsageMB int `json:"memory_usage_mb" validate:"gte=0"`

	// RulesLoaded total number of rules loaded
	RulesLoaded int `json:"rules_loaded" validate:"gte=0"`

	// RulesEnabled number of rules currently enabled
	RulesEnabled int `json:"rules_enabled" validate:"gte=0,ltefield=RulesLoaded"`

	// AlertsCritical count of critical severity alerts (last period)
	AlertsCritical int `json:"alerts_critical" validate:"gte=0"`

	// AlertsHigh count of high severity alerts (last period)
	AlertsHigh int `json:"alerts_high" validate:"gte=0"`

	// AlertsMedium count of medium severity alerts (last period)
	AlertsMedium int `json:"alerts_medium" validate:"gte=0"`

	// AlertsLow count of low severity alerts (last period)
	AlertsLow int `json:"alerts_low" validate:"gte=0"`

	// Timestamp when this status was generated
	Timestamp time.Time `json:"timestamp" validate:"required"`
}

// ============================================================================
// ALERT EVENT TYPES
// ============================================================================

// SuricataAlertEvent sent from Agent to Gateway when Suricata detects a
// security threat. Contains comprehensive alert details including network
// flow information, signature details, HTTP metadata, and payload data.
//
// These events are stored in the database for compliance, analytics, and
// automated response (auto-ban integration with CrowdSec).
type SuricataAlertEvent struct {
	// AlertID uniquely identifies this alert event
	AlertID string `json:"alert_id" validate:"required,uuid4"`

	// AgentID identifies the agent that generated this alert
	AgentID string `json:"agent_id" validate:"required,uuid4"`

	// Timestamp when the alert was generated
	Timestamp time.Time `json:"timestamp" validate:"required"`

	// FlowID uniquely identifies the network flow
	FlowID int64 `json:"flow_id" validate:"required"`

	// InIface network interface where the traffic was captured
	InIface string `json:"in_iface" validate:"required"`

	// EventType classification of the event (e.g., "alert", "drop")
	EventType string `json:"event_type" validate:"required"`

	// SrcIP source IP address of the traffic
	SrcIP string `json:"src_ip" validate:"required,ip"`

	// SrcPort source port number
	SrcPort int `json:"src_port" validate:"gte=0,lte=65535"`

	// DestIP destination IP address of the traffic
	DestIP string `json:"dest_ip" validate:"required,ip"`

	// DestPort destination port number
	DestPort int `json:"dest_port" validate:"gte=0,lte=65535"`

	// Proto transport protocol (e.g., "TCP", "UDP", "ICMP")
	Proto string `json:"proto" validate:"required,oneof=TCP UDP ICMP SCTP"`

	// Signature human-readable description of the detected threat
	Signature string `json:"signature" validate:"required"`

	// SignatureID unique identifier for the Suricata rule
	SignatureID int `json:"signature_id" validate:"required,gt=0"`

	// Gid generator ID for the rule
	Gid int `json:"gid" validate:"required,gt=0"`

	// Rev revision number of the rule
	Rev int `json:"rev" validate:"required,gte=0"`

	// Category threat category (e.g., "Malware", "Exploit", "Policy Violation")
	Category string `json:"category" validate:"required"`

	// Severity threat severity level
	Severity string `json:"severity" validate:"required,oneof=critical high medium low"`

	// Action action taken by Suricata
	Action string `json:"action" validate:"required,oneof=alert drop reject pass"`

	// HTTP contains HTTP-specific metadata if the alert is HTTP-related
	HTTP *SuricataHTTPInfo `json:"http,omitempty"`

	// PayloadPrintable printable representation of the packet payload
	PayloadPrintable string `json:"payload_printable,omitempty"`

	// Metadata additional structured metadata for the alert
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// SuricataHTTPInfo contains HTTP-specific alert details extracted from
// HTTP traffic that triggered a Suricata alert. This includes request
// metadata (hostname, URL, method, user-agent) and response status.
type SuricataHTTPInfo struct {
	// Hostname HTTP Host header value
	Hostname string `json:"hostname" validate:"omitempty,hostname|ip"`

	// URL requested URL path and query string
	URL string `json:"url" validate:"omitempty,uri"`

	// Method HTTP request method
	Method string `json:"http_method" validate:"omitempty,oneof=GET POST PUT DELETE PATCH HEAD OPTIONS CONNECT TRACE"`

	// UserAgent HTTP User-Agent header value
	UserAgent string `json:"http_user_agent" validate:"omitempty"`

	// Status HTTP response status code
	Status int `json:"status" validate:"omitempty,gte=100,lte=599"`
}

// ============================================================================
// INSTALLATION PROGRESS TYPES
// ============================================================================

// SuricataInstallProgress sent from Agent to Gateway during Suricata
// installation to provide real-time progress updates. This enables the
// Gateway UI to display installation status and logs to administrators.
//
// Installation proceeds through multiple steps: system check, package
// installation, configuration, rule download, service setup, and verification.
type SuricataInstallProgress struct {
	// AgentID identifies the agent being configured
	AgentID string `json:"agent_id" validate:"required,uuid4"`

	// Step current installation step
	// Valid values: 'check', 'packages', 'config', 'rules', 'service', 'verify'
	Step string `json:"step" validate:"required,oneof=check packages config rules service verify"`

	// Progress percentage completion for current step (0-100)
	Progress int `json:"progress" validate:"gte=0,lte=100"`

	// Log human-readable log message for current step
	Log string `json:"log" validate:"required"`

	// Status current step status
	Status string `json:"status" validate:"required,oneof=in_progress success error"`

	// Error detailed error message if Status is 'error'
	Error string `json:"error,omitempty"`
}

// ============================================================================
// AUTO-BAN EVENT TYPES
// ============================================================================

// SuricataAutoBanEvent sent from Agent to Gateway when an automatic IP ban
// is triggered based on Suricata alert severity and category. This event
// records the ban decision and is used to synchronize with CrowdSec for
// distributed threat intelligence.
//
// Auto-ban triggers are configurable per-agent based on severity thresholds
// (critical/high/medium/low) and threat categories.
type SuricataAutoBanEvent struct {
	// AlertID references the alert that triggered the auto-ban
	AlertID string `json:"alert_id" validate:"required,uuid4"`

	// AgentID identifies the agent that triggered the ban
	AgentID string `json:"agent_id" validate:"required,uuid4"`

	// IPAddress is the IP address being banned
	IPAddress string `json:"ip_address" validate:"required,ip"`

	// Severity threat severity that triggered the ban
	Severity string `json:"severity" validate:"required,oneof=critical high medium low"`

	// Signature Suricata rule signature that triggered the ban
	Signature string `json:"signature" validate:"required"`

	// SignatureID Suricata rule ID
	SignatureID int `json:"signature_id" validate:"required,gt=0"`

	// Category threat category
	Category string `json:"category" validate:"required"`

	// BanDuration duration of the ban (e.g., "1h", "24h", "168h")
	BanDuration string `json:"ban_duration" validate:"required,duration"`

	// Timestamp when the ban was triggered
	Timestamp time.Time `json:"timestamp" validate:"required"`
}

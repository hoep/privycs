package main

import (
	"encoding/json"
	"time"
)

// ============================================================================
// DOMAIN TYPES - Security Metrics (Cross-Source Normalized)
// ============================================================================
//
// This file defines domain entities for unified security metrics collection
// from multiple sources (CrowdSec, Suricata) with normalization for
// cross-source comparison and analysis.
//
// MESSAGE FLOW:
// Agent (Collects) → WebSocket → Gateway (Normalizes + Stores) → DB
//
// COMPLIANCE: CLAUDE.md
// - NO hardcoded values
// - Comprehensive validation
// - Field-level documentation

// SecurityMetricsCommon represents normalized metrics comparable across sources
type SecurityMetricsCommon struct {
	ID        int64     `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	AgentID   string    `json:"agent_id"`
	Source    string    `json:"source"` // 'crowdsec' or 'suricata'

	// Normalized Common Metrics (semantically equivalent across sources)
	AlertsGenerated        int     `json:"alerts_generated"`
	EventsProcessedTotal   int64   `json:"events_processed_total"`
	EventsProcessedOK      int64   `json:"events_processed_ok"`
	EventsProcessedFailed  int64   `json:"events_processed_failed"`
	ProcessingSuccessRate  float64 `json:"processing_success_rate"`
	MemoryUsageMB          int     `json:"memory_usage_mb"`
	CPUUsagePercent        float64 `json:"cpu_usage_percent"`
	ActiveThreats          int     `json:"active_threats"`
	BlockDecisionsTotal    int     `json:"block_decisions_total"`
	CollectionDurationMS   int     `json:"collection_duration_ms"`
	CreatedAt              time.Time `json:"created_at"`
}

// SecurityMetricsSourceSpecific represents full source-specific metrics
type SecurityMetricsSourceSpecific struct {
	ID          int64           `json:"id"`
	Timestamp   time.Time       `json:"timestamp"`
	AgentID     string          `json:"agent_id"`
	Source      string          `json:"source"`
	MetricsData json.RawMessage `json:"metrics_data"`
	CreatedAt   time.Time       `json:"created_at"`
}

// ============================================================================
// WEBSOCKET MESSAGE TYPES (Agent → Gateway)
// ============================================================================

// SecurityMetricsMessage sent from Agent to Gateway via WebSocket
type SecurityMetricsMessage struct {
	Type      string    `json:"type"` // "security_metrics_update"
	AgentID   string    `json:"agent_id"`
	Source    string    `json:"source"` // "crowdsec" or "suricata"
	Timestamp time.Time `json:"timestamp"`
	Metrics   interface{} `json:"metrics"` // CrowdSecMetricsRaw or SuricataMetricsRaw
}

// ============================================================================
// RAW METRICS FROM SOURCES (as received from Agent)
// ============================================================================

// CrowdSecMetricsRaw represents raw metrics from CrowdSec Prometheus endpoint
type CrowdSecMetricsRaw struct {
	// Scenario Metrics
	Buckets                 int `json:"cs_buckets"`
	BucketCreatedTotal      int `json:"cs_bucket_created_total"`
	BucketOverflowedTotal   int `json:"cs_bucket_overflowed_total"`
	BucketUnderflowedTotal  int `json:"cs_bucket_underflowed_total"`
	BucketPouredTotal       int `json:"cs_bucket_poured_total"`

	// Parser Metrics
	NodeHitsTotal     int64 `json:"cs_node_hits_total"`
	NodeHitsOKTotal   int64 `json:"cs_node_hits_ok_total"`
	NodeHitsKOTotal   int64 `json:"cs_node_hits_ko_total"`
	ParserHitsTotal   int64 `json:"cs_parser_hits_total"`
	ParserHitsOKTotal int64 `json:"cs_parser_hits_ok_total"`
	ParserHitsKOTotal int64 `json:"cs_parser_hits_ko_total"`

	// Acquisition Metrics
	FilesourceHitsTotal     int64 `json:"cs_filesource_hits_total"`
	JournaldHitsTotal       int64 `json:"cs_journalctlsource_hits_total"`
	SyslogHitsTotal         int64 `json:"cs_syslogsource_hits_total"`
	SyslogParsedTotal       int64 `json:"cs_syslogsource_parsed_total"`

	// LAPI Metrics
	LAPIRouteRequestsTotal   int `json:"cs_lapi_route_requests_total"`
	LAPIMachineRequestsTotal int `json:"cs_lapi_machine_requests_total"`
	LAPIBouncerRequestsTotal int `json:"cs_lapi_bouncer_requests_total"`
	LAPIDecisionsOKTotal     int `json:"cs_lapi_decisions_ok_total"`
	LAPIDecisionsKOTotal     int `json:"cs_lapi_decisions_ko_total"`

	// Active Decisions (from cscli decisions list)
	ActiveDecisionsTotal int `json:"cs_active_decisions_total"`

	// Process Metrics (from system)
	MemoryUsageMB   int     `json:"memory_usage_mb"`
	CPUUsagePercent float64 `json:"cpu_usage_percent"`
}

// SuricataMetricsRaw represents raw metrics from Suricata stats.log
type SuricataMetricsRaw struct {
	// Capture Statistics
	CaptureKernelPackets int64 `json:"capture_kernel_packets"`
	CaptureKernelDrops   int64 `json:"capture_kernel_drops"`
	CaptureAFPacketPolls int64 `json:"capture_afpacket_polls"`
	CapturePollTimeout   int64 `json:"capture_poll_timeout"`
	CapturePollData      int64 `json:"capture_poll_data"`

	// Decoder Statistics
	DecoderPackets    int64 `json:"decoder_pkts"`
	DecoderBytes      int64 `json:"decoder_bytes"`
	DecoderAvgPktSize int   `json:"decoder_avg_pkt_size"`
	DecoderMaxPktSize int   `json:"decoder_max_pkt_size"`
	DecoderInvalid    int64 `json:"decoder_invalid"`
	DecoderIPv4       int64 `json:"decoder_ipv4"`
	DecoderIPv6       int64 `json:"decoder_ipv6"`
	DecoderTCP        int64 `json:"decoder_tcp"`
	DecoderUDP        int64 `json:"decoder_udp"`
	DecoderICMPv4     int64 `json:"decoder_icmpv4"`
	DecoderICMPv6     int64 `json:"decoder_icmpv6"`

	// Flow Management
	FlowTotal       int64 `json:"flow_total"`
	FlowActive      int   `json:"flow_active"`
	FlowTCP         int64 `json:"flow_tcp"`
	FlowUDP         int64 `json:"flow_udp"`
	FlowTCPReuse    int   `json:"flow_tcp_reuse"`
	FlowMemuse      int64 `json:"flow_memuse"`

	// Flow Manager
	FlowMgrFlowsChecked int64 `json:"flow_mgr_flows_checked"`
	FlowMgrFlowsTimeout int64 `json:"flow_mgr_flows_timeout"`
	FlowMgrFlowsEvicted int64 `json:"flow_mgr_flows_evicted"`
	FlowMgrRowsPerSec   int   `json:"flow_mgr_rows_per_sec"`

	// TCP Statistics
	TCPActiveSessions  int   `json:"tcp_active_sessions"`
	TCPSyn             int   `json:"tcp_syn"`
	TCPSynAck          int   `json:"tcp_synack"`
	TCPRst             int   `json:"tcp_rst"`
	TCPMemuse          int64 `json:"tcp_memuse"`
	TCPReassemblyMemuse int64 `json:"tcp_reassembly_memuse"`

	// Application Layer
	AppLayerHTTPFlows int `json:"app_layer_http_flows"`
	AppLayerTLSFlows  int `json:"app_layer_tls_flows"`
	AppLayerDNSTCP    int `json:"app_layer_dns_tcp"`
	AppLayerDNSUDP    int `json:"app_layer_dns_udp"`

	// Detection
	DetectAlert int `json:"detect_alert"`

	// Memory Pressure
	MemcapPressure    int `json:"memcap_pressure"`
	MemcapPressureMax int `json:"memcap_pressure_max"`

	// Process Metrics (from system)
	MemoryUsageMB   int     `json:"memory_usage_mb"`
	CPUUsagePercent float64 `json:"cpu_usage_percent"`

	// Configuration
	Version   string `json:"version"`
	Mode      string `json:"mode"` // "IDS" or "IPS"
	Interface string `json:"interface"`
}

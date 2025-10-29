package main

import (
	"database/sql"
	"encoding/json"
	"net"
	"time"
)

// CrowdSecDecision represents a CrowdSec security decision
type CrowdSecDecision struct {
	ID           int64           `json:"id"`
	AgentID      string          `json:"agent_id"`
	DecisionID   *string         `json:"decision_id,omitempty"`
	IPAddress    net.IP          `json:"ip_address"`
	CIDRRange    *string         `json:"cidr_range,omitempty"` // Original CIDR input (e.g., "192.168.1.0/24")
	DecisionType string          `json:"decision_type"`        // 'ban', 'captcha', 'throttle'
	Origin       string          `json:"origin"`               // 'crowdsec', 'manual', 'capi', 'list'
	Scenario     *string         `json:"scenario,omitempty"`
	Scope        *string         `json:"scope,omitempty"`
	Value        *string         `json:"value,omitempty"`
	Duration     *time.Duration  `json:"duration,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	ExpiresAt    *time.Time      `json:"expires_at,omitempty"`
	DeletedAt    *time.Time      `json:"deleted_at,omitempty"`
	IsActive     bool            `json:"is_active"`
	Reason       *string         `json:"reason,omitempty"`
	Metadata     json.RawMessage `json:"metadata,omitempty"`
	CreatedBy    *string         `json:"created_by,omitempty"`
	UpdatedAt    *time.Time      `json:"updated_at,omitempty"`

	// Unified Threat Taxonomy Fields
	ThreatDomain             *string    `json:"threat_domain,omitempty"`
	ThreatCategoryID         *string    `json:"threat_category_id,omitempty"`
	ThreatCategoryName       *string    `json:"threat_category_name,omitempty"`
	ThreatSeverity           *string    `json:"threat_severity,omitempty"`
	ThreatPriority           *int       `json:"threat_priority,omitempty"`
	MitreTacticID            *string    `json:"mitre_tactic_id,omitempty"`
	ClassificationConfidence *float64   `json:"classification_confidence,omitempty"`
	ClassifiedAt             *time.Time `json:"classified_at,omitempty"`
}

// CrowdSecMetrics represents CrowdSec metrics at a point in time
type CrowdSecMetrics struct {
	Time              time.Time       `json:"time"`
	AgentID           string          `json:"agent_id"`
	TotalDecisions    int             `json:"total_decisions"`
	ActiveBans        int             `json:"active_bans"`
	ActiveCaptchas    int             `json:"active_captchas"`
	ActiveThrottles   int             `json:"active_throttles"`
	CrowdSecDecisions int             `json:"crowdsec_decisions"`
	ManualDecisions   int             `json:"manual_decisions"`
	CapiDecisions     int             `json:"capi_decisions"`
	ListDecisions     int             `json:"list_decisions"`
	SSHBruteforce     int             `json:"ssh_bruteforce"`
	HTTPScan          int             `json:"http_scan"`
	HTTPExploit       int             `json:"http_exploit"`
	OtherScenarios    int             `json:"other_scenarios"`
	IPSetSizeV4       int             `json:"ipset_size_v4"`
	IPSetSizeV6       int             `json:"ipset_size_v6"`
	BouncerInstalled  bool            `json:"bouncer_installed"`
	BouncerMode       *string         `json:"bouncer_mode,omitempty"`
	ServiceRunning    bool            `json:"service_running"`
	CollectionsCount  int             `json:"collections_count"`
	ScenariosCount    int             `json:"scenarios_count"`
	CollectionsList   json.RawMessage `json:"collections_list,omitempty"`
	ScenariosList     json.RawMessage `json:"scenarios_list,omitempty"`
}

// CrowdSecAlert represents a CrowdSec security alert with unified threat taxonomy
type CrowdSecAlert struct {
	ID          int64           `json:"id"`
	AgentID     string          `json:"agent_id"`
	AlertID     *string         `json:"alert_id,omitempty"`
	Scenario    string          `json:"scenario"`
	Message     string          `json:"message"`
	IPAddress   *net.IP         `json:"ip_address,omitempty"`
	EventsCount int             `json:"events_count"`
	Capacity    *int            `json:"capacity,omitempty"`
	Leakspeed   *string         `json:"leakspeed,omitempty"`
	Simulated   bool            `json:"simulated"`
	CreatedAt   time.Time       `json:"created_at"`
	StartsAt    *time.Time      `json:"starts_at,omitempty"`
	StopsAt     *time.Time      `json:"stops_at,omitempty"`
	Metadata    json.RawMessage `json:"metadata,omitempty"`
	Decisions   json.RawMessage `json:"decisions,omitempty"`

	// Unified Threat Taxonomy fields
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

// CrowdSecAlertStatistics represents lightweight alert count statistics (COUNT-only)
// for fast metrics display without loading full alert data.
type CrowdSecAlertStatistics struct {
	AgentID    string `json:"agent_id"`
	TotalCount int    `json:"total_count"`
	LastHour   int    `json:"last_hour"`
	Last24h    int    `json:"last_24h"`
}

// CrowdSecDecisionStatistics represents lightweight decision count statistics (COUNT-only)
// for fast ban metrics display without loading full decision data.
type CrowdSecDecisionStatistics struct {
	AgentID        string `json:"agent_id"`
	TotalCount     int    `json:"total_count"`
	ActiveCount    int    `json:"active_count"`
	ExpiredCount   int    `json:"expired_count"`
	ManualCount    int    `json:"manual_count"`
	CommunityCount int    `json:"community_count"`
	BanCount       int    `json:"ban_count"`
}

// CrowdSecStatistics represents aggregated CrowdSec statistics
type CrowdSecStatistics struct {
	TotalDecisions   int             `json:"total_decisions"`
	ActiveDecisions  int             `json:"active_decisions"`
	ActiveBans       int             `json:"active_bans"`
	ExpiredDecisions int             `json:"expired_decisions"`
	ManualBlocks     int             `json:"manual_blocks"`
	CommunityBlocks  int             `json:"community_blocks"`
	Last24hBlocks    int             `json:"last_24h_blocks"`
	LastHourBlocks   int             `json:"last_hour_blocks"`
	MostBlockedIPs   []string        `json:"most_blocked_ips"`
	TopScenarios     []string        `json:"top_scenarios"`
	BouncerMode      string          `json:"bouncer_mode"`
	ServiceRunning   bool            `json:"service_running"`
	IPSetSizeV4      int             `json:"ipset_size_v4"`
	IPSetSizeV6      int             `json:"ipset_size_v6"`
	CollectionsCount int             `json:"collections_count"`
	ScenariosCount   int             `json:"scenarios_count"`
	CollectionsList  json.RawMessage `json:"collections_list,omitempty"`
	ScenariosList    json.RawMessage `json:"scenarios_list,omitempty"`
	LastUpdate       time.Time       `json:"last_update"`
}

// CrowdSecRepository handles database operations for CrowdSec data
type CrowdSecRepository struct {
	getDB func() *sql.DB // Function to get database connection from pool
}

// NewCrowdSecRepository creates a new CrowdSec repository
func NewCrowdSecRepository(getDB func() *sql.DB) *CrowdSecRepository {
	return &CrowdSecRepository{getDB: getDB}
}

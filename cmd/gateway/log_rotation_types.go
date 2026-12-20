package main

import (
	"encoding/json"
	"path/filepath"
	"time"

	"github.com/hoep/privycs/pkg/logrotatecheck"
)

// LogRotationServiceConfig represents log rotation settings for a single service
type LogRotationServiceConfig struct {
	Enabled       bool     `json:"enabled"`
	Frequency     string   `json:"frequency"`          // daily, weekly, monthly
	RetentionDays int      `json:"retention_days"`     // rotate N
	MaxSizeMB     int      `json:"max_size_mb"`        // maxsize NM
	Compress      bool     `json:"compress"`           // compress
	DelayCompress bool     `json:"delay_compress"`     // delaycompress
	Missingok     bool     `json:"missingok"`          // missingok
	Notifempty    bool     `json:"notifempty"`         // notifempty
	CreateMode    string   `json:"create_mode"`        // file mode (e.g., "0640")
	CreateOwner   string   `json:"create_owner"`       // file owner
	CreateGroup   string   `json:"create_group"`       // file group
	PostrotateCmd string   `json:"postrotate_command"` // postrotate script
	LogPaths      []string `json:"log_paths"`          // paths to rotate
}

// LogRotationFullConfig represents the complete log rotation configuration
type LogRotationFullConfig struct {
	Version   int                       `json:"version"`
	CrowdSec  *LogRotationServiceConfig `json:"crowdsec,omitempty"`
	Suricata  *LogRotationServiceConfig `json:"suricata,omitempty"`
	Privycs   *LogRotationServiceConfig `json:"privycs,omitempty"` // Agent's own logs
	UpdatedAt time.Time                 `json:"updated_at"`
	UpdatedBy string                    `json:"updated_by,omitempty"`
}

// LogRotationRequest represents an API update request
type LogRotationRequest struct {
	CrowdSec *LogRotationServiceConfig `json:"crowdsec,omitempty"`
	Suricata *LogRotationServiceConfig `json:"suricata,omitempty"`
	Privycs  *LogRotationServiceConfig `json:"privycs,omitempty"`
}

// LogRotationResponse represents an API response
type LogRotationResponse struct {
	Success bool                   `json:"success"`
	Message string                 `json:"message,omitempty"`
	Config  *LogRotationFullConfig `json:"config,omitempty"`
	Error   string                 `json:"error,omitempty"`
}

// LogRotationServiceStatus represents rotation status for a single service
type LogRotationServiceStatus struct {
	ServiceName         string     `json:"service_name"`
	ConfigFile          string     `json:"config_file"`
	ConfigExists        bool       `json:"config_exists"`
	LastRotation        *time.Time `json:"last_rotation,omitempty"`
	NextRotation        *time.Time `json:"next_rotation,omitempty"`
	CurrentLogSizeBytes int64      `json:"current_log_size_bytes"`
	RotationCount       int        `json:"rotation_count"`
	Status              string     `json:"status"` // healthy, warning, error, unknown
	LastError           string     `json:"last_error,omitempty"`
}

// LogRotationStatusResponse represents a status API response
type LogRotationStatusResponse struct {
	Success bool                                 `json:"success"`
	Status  map[string]*LogRotationServiceStatus `json:"status"`
	Error   string                               `json:"error,omitempty"`
}

// LogRotationSyncMessage represents the WebSocket sync message to agent
type LogRotationSyncMessage struct {
	Type          string                    `json:"type"`
	AgentID       string                    `json:"agent_id"`
	Timestamp     time.Time                 `json:"timestamp"`
	RequestID     string                    `json:"request_id,omitempty"`
	PendingID     string                    `json:"pending_id,omitempty"`
	ConfigVersion int                       `json:"config_version"`
	CrowdSec      *LogRotationServiceConfig `json:"crowdsec,omitempty"`
	Suricata      *LogRotationServiceConfig `json:"suricata,omitempty"`
	Privycs       *LogRotationServiceConfig `json:"privycs,omitempty"`
}

// LogRotationAckMessage represents the WebSocket acknowledgment from agent
type LogRotationAckMessage struct {
	Type               string    `json:"type"`
	AgentID            string    `json:"agent_id"`
	Timestamp          time.Time `json:"timestamp"`
	Success            bool      `json:"success"`
	ConfigVersion      int       `json:"config_version"`
	PendingID          string    `json:"pending_id,omitempty"`
	CrowdSecApplied    bool      `json:"crowdsec_applied"`
	SuricataApplied    bool      `json:"suricata_applied"`
	PrivycsApplied     bool      `json:"privycs_applied"`
	CrowdSecConfigFile string    `json:"crowdsec_config_file,omitempty"`
	SuricataConfigFile string    `json:"suricata_config_file,omitempty"`
	PrivycsConfigFile  string    `json:"privycs_config_file,omitempty"`
	Error              string    `json:"error,omitempty"`
}

// ToMap converts LogRotationFullConfig to map for WebSocket message
func (c *LogRotationFullConfig) ToMap() map[string]interface{} {
	result := map[string]interface{}{
		"config_version": c.Version,
		"updated_at":     c.UpdatedAt.Format(time.RFC3339),
	}

	if c.CrowdSec != nil {
		result["crowdsec"] = c.CrowdSec
	}
	if c.Suricata != nil {
		result["suricata"] = c.Suricata
	}
	if c.Privycs != nil {
		result["privycs"] = c.Privycs
	}
	if c.UpdatedBy != "" {
		result["updated_by"] = c.UpdatedBy
	}

	return result
}

// ToJSON converts LogRotationFullConfig to JSON for database storage
func (c *LogRotationFullConfig) ToJSON() (json.RawMessage, error) {
	return json.Marshal(c)
}

// DefaultCrowdSecConfig returns default CrowdSec log rotation settings
func DefaultCrowdSecConfig() *LogRotationServiceConfig {
	return &LogRotationServiceConfig{
		Enabled:       true,
		Frequency:     "daily",
		RetentionDays: 30,
		MaxSizeMB:     100,
		Compress:      true,
		DelayCompress: true,
		Missingok:     true,
		Notifempty:    true,
		CreateMode:    "0640",
		CreateOwner:   "root",
		CreateGroup:   "adm",
		PostrotateCmd: logrotatecheck.PostrotateCrowdSecReload,
		LogPaths: []string{
			"/var/log/crowdsec.log",
			"/var/log/crowdsec_api.log",
		},
	}
}

// DefaultSuricataConfig returns default Suricata log rotation settings
// Note: Using root:root because Suricata typically runs as root and logs are owned by root
func DefaultSuricataConfig() *LogRotationServiceConfig {
	return &LogRotationServiceConfig{
		Enabled:       true,
		Frequency:     "daily",
		RetentionDays: 14,
		MaxSizeMB:     500,
		Compress:      true,
		DelayCompress: true,
		Missingok:     true,
		Notifempty:    true,
		CreateMode:    "0640",
		CreateOwner:   "root",
		CreateGroup:   "root",
		PostrotateCmd: logrotatecheck.PostrotateSuricataReopen,
		LogPaths: []string{
			"/var/log/suricata/eve.json",
			"/var/log/suricata/fast.log",
			"/var/log/suricata/stats.log",
			"/var/log/suricata/suricata.log",
		},
	}
}

// DefaultPrivycsAgentLogConfig returns default Privycs agent log rotation settings
func DefaultPrivycsAgentLogConfig() *LogRotationServiceConfig {
	return &LogRotationServiceConfig{
		Enabled:       true,
		Frequency:     "daily",
		RetentionDays: 14,
		MaxSizeMB:     50,
		Compress:      true,
		DelayCompress: true,
		Missingok:     true,
		Notifempty:    true,
		CreateMode:    "0644",
		CreateOwner:   "privycs",
		CreateGroup:   "privycs",
		PostrotateCmd: "", // copytruncate used — no postrotate needed
		LogPaths: []string{
			filepath.Join(privycsBasePath(), "logs", "agent.log"),
		},
	}
}

// DefaultLogRotationConfig returns default full config with all services
func DefaultLogRotationConfig() *LogRotationFullConfig {
	return &LogRotationFullConfig{
		Version:   1,
		CrowdSec:  DefaultCrowdSecConfig(),
		Suricata:  DefaultSuricataConfig(),
		Privycs:   DefaultPrivycsAgentLogConfig(),
		UpdatedAt: time.Now(),
	}
}

// ValidFrequencies contains valid logrotate frequency values
var ValidFrequencies = []string{"daily", "weekly", "monthly"}

// IsValidFrequency checks if frequency is valid
func IsValidFrequency(freq string) bool {
	for _, v := range ValidFrequencies {
		if v == freq {
			return true
		}
	}
	return false
}

// Validate validates the service configuration
func (c *LogRotationServiceConfig) Validate() error {
	if !c.Enabled {
		return nil // disabled config doesn't need validation
	}

	if !IsValidFrequency(c.Frequency) {
		return &LogRotationValidationError{Field: "frequency", Message: "must be daily, weekly, or monthly"}
	}

	if c.RetentionDays < 1 || c.RetentionDays > 365 {
		return &LogRotationValidationError{Field: "retention_days", Message: "must be between 1 and 365"}
	}

	if c.MaxSizeMB < 1 || c.MaxSizeMB > 10240 {
		return &LogRotationValidationError{Field: "max_size_mb", Message: "must be between 1 and 10240"}
	}

	if len(c.LogPaths) == 0 {
		return &LogRotationValidationError{Field: "log_paths", Message: "at least one log path is required"}
	}

	// The values end up in /etc/logrotate.d on the site, run by root: no
	// value may carry extra directives, and postrotate is a preset only.
	if err := logrotatecheck.Service(c.LogPaths, c.CreateMode, c.CreateOwner, c.CreateGroup, c.PostrotateCmd); err != nil {
		return &LogRotationValidationError{Field: "config", Message: err.Error()}
	}
	if err := logrotatecheck.UnderRoots(c.LogPaths, filepath.Join(privycsBasePath(), "logs")+"/"); err != nil {
		return &LogRotationValidationError{Field: "log_paths", Message: err.Error()}
	}

	return nil
}

// LogRotationValidationError represents a log rotation validation error
type LogRotationValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *LogRotationValidationError) Error() string {
	return e.Field + ": " + e.Message
}

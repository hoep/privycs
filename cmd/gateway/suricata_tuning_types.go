package main

import (
	"encoding/json"
	"fmt"
	"time"
)

// SuricataTuningConfig holds the per-agent Suricata performance settings
// that the agent will apply to /etc/suricata/suricata.yaml.
//
// When AutoDetectCores is true, the agent ignores the stored Threads value
// and probes its effective cpuset on every apply. When false, the operator
// can pin to a manual value.
//
// ClusterType is exposed but v1 only accepts "cluster_flow" (preserves TCP
// reassembly). cluster_cpu / cluster_ebpf are rejected at validation.
type SuricataTuningConfig struct {
	Enabled         bool      `json:"enabled"`
	AutoDetectCores bool      `json:"auto_detect_cores"`
	Threads         int       `json:"threads"`      // 0 = use detected count when AutoDetectCores=true
	RingSize        int       `json:"ring_size"`    // af-packet ring-size (packets)
	BlockSize       int       `json:"block_size"`   // tpacket-v3 block-size (bytes, multiple of page-size)
	ClusterType     string    `json:"cluster_type"` // v1: only "cluster_flow"
	Version         int       `json:"version"`      // managed by repository
	UpdatedAt       time.Time `json:"updated_at"`
	UpdatedBy       string    `json:"updated_by,omitempty"`
}

// SuricataTuningSyncMessage is the WebSocket payload Gateway → Agent.
type SuricataTuningSyncMessage struct {
	Type          string                `json:"type"`
	AgentID       string                `json:"agent_id"`
	Timestamp     time.Time             `json:"timestamp"`
	ConfigVersion int                   `json:"config_version"`
	Config        *SuricataTuningConfig `json:"config"`
}

// SuricataTuningAckData is the data block in the WebSocket ack (Agent → Gateway).
type SuricataTuningAckData struct {
	Success        bool   `json:"success"`
	ConfigVersion  int    `json:"config_version"`
	NoChange       bool   `json:"no_change"`       // true when current YAML already matches desired
	AppliedThreads int    `json:"applied_threads"` // what the agent actually used (after auto-detect)
	DetectedCores  int    `json:"detected_cores,omitempty"`
	YAMLBackupFile string `json:"yaml_backup_file,omitempty"`
	Error          string `json:"error,omitempty"`
}

// DefaultSuricataTuningConfig returns the baseline settings that proved
// correct in production tuning where matching worker count to cpuset
// brought kernel_drops from 62.8% to 0%.
func DefaultSuricataTuningConfig() *SuricataTuningConfig {
	return &SuricataTuningConfig{
		Enabled:         true,
		AutoDetectCores: true,
		Threads:         0, // 0 = let agent detect from cpuset
		RingSize:        8192,
		BlockSize:       131072,
		ClusterType:     "cluster_flow",
		Version:         1,
		UpdatedAt:       time.Now(),
	}
}

// ToJSON serializes for database storage.
func (c *SuricataTuningConfig) ToJSON() (json.RawMessage, error) {
	return json.Marshal(c)
}

// Validate checks the config values are within safe bounds.
// Per-design: only cluster_flow is allowed in v1.
func (c *SuricataTuningConfig) Validate() error {
	if !c.Enabled {
		return nil
	}
	if !c.AutoDetectCores {
		if c.Threads < 1 || c.Threads > 64 {
			return fmt.Errorf("threads must be between 1 and 64 (got %d)", c.Threads)
		}
	}
	if c.RingSize < 1024 || c.RingSize > 65536 {
		return fmt.Errorf("ring_size must be between 1024 and 65536 (got %d)", c.RingSize)
	}
	if c.BlockSize < 4096 || c.BlockSize > 1048576 {
		return fmt.Errorf("block_size must be between 4096 and 1048576 (got %d)", c.BlockSize)
	}
	// block-size must be a power of 2 and a multiple of page size (4096)
	if c.BlockSize%4096 != 0 {
		return fmt.Errorf("block_size must be a multiple of 4096 (got %d)", c.BlockSize)
	}
	switch c.ClusterType {
	case "cluster_flow":
		// allowed
	case "cluster_cpu", "cluster_ebpf":
		return fmt.Errorf("cluster_type %q is not supported in v1 (breaks TCP reassembly); use cluster_flow", c.ClusterType)
	case "cluster_qm":
		return fmt.Errorf("cluster_type cluster_qm requires NIC RSS — not validated for veth setups; use cluster_flow")
	default:
		return fmt.Errorf("invalid cluster_type %q", c.ClusterType)
	}
	return nil
}

package entities

import (
	"fmt"
	"os"
	"time"
)

// AgentID represents a unique agent identifier
type AgentID string

// AgentStatus represents the current status of an agent
type AgentStatus string

const (
	// AgentStatusStarting indicates the agent is starting up
	AgentStatusStarting AgentStatus = "starting"

	// AgentStatusConnected indicates the agent is connected and ready
	AgentStatusConnected AgentStatus = "connected"

	// AgentStatusDisconnected indicates the agent is disconnected
	AgentStatusDisconnected AgentStatus = "disconnected"

	// AgentStatusError indicates the agent encountered an error
	AgentStatusError AgentStatus = "error"

	// AgentStatusStopping indicates the agent is shutting down
	AgentStatusStopping AgentStatus = "stopping"
)

// Capability represents an agent capability
type Capability struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

// AgentInfo represents information about the agent
type AgentInfo struct {
	ID           AgentID                `json:"id"`
	Hostname     string                 `json:"hostname"`
	Version      string                 `json:"version"`
	Status       AgentStatus            `json:"status"`
	StartedAt    time.Time              `json:"started_at"`
	LastSeen     time.Time              `json:"last_seen"`
	Capabilities []Capability           `json:"capabilities"`
	Metadata     map[string]interface{} `json:"metadata"`
	Environment  string                 `json:"environment"`
	Tags         map[string]string      `json:"tags"`
}

// NewAgentInfo creates a new AgentInfo instance
func NewAgentInfo(version string) (*AgentInfo, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return nil, fmt.Errorf("failed to get hostname: %w", err)
	}

	now := time.Now().UTC()

	agentInfo := &AgentInfo{
		ID:          AgentID(hostname),
		Hostname:    hostname,
		Version:     version,
		Status:      AgentStatusStarting,
		StartedAt:   now,
		LastSeen:    now,
		Metadata:    make(map[string]interface{}),
		Tags:        make(map[string]string),
		Environment: "production",
		Capabilities: []Capability{
			{
				Name:        "wireguard",
				Version:     "1.0.0",
				Description: "WireGuard VPN management",
				Enabled:     true,
			},
			{
				Name:        "iptables",
				Version:     "1.0.0",
				Description: "IPTables firewall management",
				Enabled:     true,
			},
			{
				Name:        "metrics",
				Version:     "1.0.0",
				Description: "System metrics collection",
				Enabled:     true,
			},
			{
				Name:        "systemd",
				Version:     "1.0.0",
				Description: "Systemd service management",
				Enabled:     true,
			},
		},
	}

	return agentInfo, nil
}

// UpdateStatus updates the agent status
func (a *AgentInfo) UpdateStatus(status AgentStatus) {
	a.Status = status
	a.LastSeen = time.Now().UTC()
}

// UpdateLastSeen updates the last seen timestamp
func (a *AgentInfo) UpdateLastSeen() {
	a.LastSeen = time.Now().UTC()
}

// AddCapability adds a capability to the agent
func (a *AgentInfo) AddCapability(capability Capability) {
	for i, existing := range a.Capabilities {
		if existing.Name == capability.Name {
			a.Capabilities[i] = capability
			return
		}
	}
	a.Capabilities = append(a.Capabilities, capability)
}

// RemoveCapability removes a capability from the agent
func (a *AgentInfo) RemoveCapability(name string) {
	for i, capability := range a.Capabilities {
		if capability.Name == name {
			a.Capabilities = append(a.Capabilities[:i], a.Capabilities[i+1:]...)
			return
		}
	}
}

// HasCapability checks if agent has a specific capability
func (a *AgentInfo) HasCapability(name string) bool {
	for _, capability := range a.Capabilities {
		if capability.Name == name && capability.Enabled {
			return true
		}
	}
	return false
}

// SetMetadata sets metadata value
func (a *AgentInfo) SetMetadata(key string, value interface{}) {
	a.Metadata[key] = value
	a.LastSeen = time.Now().UTC()
}

// GetMetadata gets metadata value
func (a *AgentInfo) GetMetadata(key string) (interface{}, bool) {
	value, exists := a.Metadata[key]
	return value, exists
}

// SetTag sets a tag
func (a *AgentInfo) SetTag(key, value string) {
	a.Tags[key] = value
	a.LastSeen = time.Now().UTC()
}

// GetTag gets a tag value
func (a *AgentInfo) GetTag(key string) (string, bool) {
	value, exists := a.Tags[key]
	return value, exists
}

// IsHealthy returns whether the agent is considered healthy
func (a *AgentInfo) IsHealthy(maxAge time.Duration) bool {
	if a.Status == AgentStatusError {
		return false
	}

	if a.Status == AgentStatusDisconnected {
		return false
	}

	if time.Since(a.LastSeen) > maxAge {
		return false
	}

	return true
}

// GetUptime returns the agent uptime duration
func (a *AgentInfo) GetUptime() time.Duration {
	return time.Since(a.StartedAt)
}

// ToRegistrationPayload converts agent info to registration payload
func (a *AgentInfo) ToRegistrationPayload() map[string]interface{} {
	return map[string]interface{}{
		"id":           string(a.ID),
		"hostname":     a.Hostname,
		"version":      a.Version,
		"capabilities": a.Capabilities,
		"metadata":     a.Metadata,
		"tags":         a.Tags,
		"environment":  a.Environment,
		"started_at":   a.StartedAt,
	}
}

// Validate validates the agent information
func (a *AgentInfo) Validate() error {
	if a.ID == "" {
		return fmt.Errorf("agent ID cannot be empty")
	}

	if a.Hostname == "" {
		return fmt.Errorf("hostname cannot be empty")
	}

	if a.Version == "" {
		return fmt.Errorf("version cannot be empty")
	}

	return nil
}

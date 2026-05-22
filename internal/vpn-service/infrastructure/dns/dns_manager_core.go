package dns

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// DNSManager handles DNS configuration at the system level
type DNSManager struct {
	configPath      string
	backupPath      string
	resolvConfPath  string
	systemdResolve  bool
	commandExecutor DNSCommandExecutor
	validator       *DNSValidator
	mutex           sync.RWMutex
	activeConfigs   map[string]*entities.DNSConfig
	originalConfig  string
}

// DNSCommandExecutor defines interface for executing DNS-related commands
type DNSCommandExecutor interface {
	Execute(ctx context.Context, command string, args ...string) ([]byte, error)
	ExecuteWithInput(ctx context.Context, input, command string, args ...string) ([]byte, error)
}

// DNSValidator validates DNS configurations
type DNSValidator struct{}

// DNSStatus represents the current DNS system status
type DNSStatus struct {
	SystemType      string                `json:"system_type"` // "systemd-resolved", "resolvconf", "static"
	ActiveServers   []string              `json:"active_servers"`
	SearchDomains   []string              `json:"search_domains"`
	ActiveConfig    string                `json:"active_config"`
	ConfiguredDNS   []*entities.DNSConfig `json:"configured_dns"`
	SystemResolvers []string              `json:"system_resolvers"`
	LastUpdated     time.Time             `json:"last_updated"`
}

// DNSQuery represents a DNS query for testing
type DNSQuery struct {
	Domain   string        `json:"domain"`
	Type     string        `json:"type"`   // "A", "AAAA", "MX", etc.
	Server   string        `json:"server"` // DNS server to query
	Response []string      `json:"response"`
	RTT      time.Duration `json:"rtt"`
	Success  bool          `json:"success"`
	Error    string        `json:"error,omitempty"`
}

// NewDNSManager creates a new DNS manager
func NewDNSManager(configPath, backupPath, resolvConfPath string) *DNSManager {
	return &DNSManager{
		configPath:      configPath,
		backupPath:      backupPath,
		resolvConfPath:  resolvConfPath,
		commandExecutor: &DefaultDNSCommandExecutor{},
		validator:       &DNSValidator{},
		activeConfigs:   make(map[string]*entities.DNSConfig),
	}
}

// Initialize initializes the DNS manager and detects system configuration
func (m *DNSManager) Initialize(ctx context.Context) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// Detect DNS system type
	if err := m.detectDNSSystem(ctx); err != nil {
		return fmt.Errorf("failed to detect DNS system: %w", err)
	}

	// Backup original configuration
	if err := m.backupOriginalConfig(ctx); err != nil {
		return fmt.Errorf("failed to backup original config: %w", err)
	}

	// Ensure directories exist
	// DNS config directory - owner + group access
	if err := os.MkdirAll(filepath.Dir(m.configPath), 0750); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// DNS backup directory - owner + group access
	if err := os.MkdirAll(m.backupPath, 0750); err != nil {
		return fmt.Errorf("failed to create backup directory: %w", err)
	}

	return nil
}

// ApplyDNSConfig applies a DNS configuration to the system
func (m *DNSManager) ApplyDNSConfig(ctx context.Context, config *entities.DNSConfig) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if err := m.validator.ValidateDNSConfig(config); err != nil {
		return fmt.Errorf("DNS config validation failed: %w", err)
	}

	// Generate system configuration
	systemConfig, err := m.generateSystemConfig(ctx, config)
	if err != nil {
		return fmt.Errorf("failed to generate system config: %w", err)
	}

	// Apply configuration based on system type
	if err := m.applySystemConfig(ctx, config, systemConfig); err != nil {
		return fmt.Errorf("failed to apply system config: %w", err)
	}

	// Store active configuration
	m.activeConfigs[config.ID] = config

	return nil
}

// RemoveDNSConfig removes a DNS configuration from the system
func (m *DNSManager) RemoveDNSConfig(ctx context.Context, configID string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	config, exists := m.activeConfigs[configID]
	if !exists {
		return fmt.Errorf("DNS config %s is not active", configID)
	}

	// Remove system configuration
	if err := m.removeSystemConfig(ctx, config); err != nil {
		return fmt.Errorf("failed to remove system config: %w", err)
	}

	// Remove from active configurations
	delete(m.activeConfigs, configID)

	return nil
}

// RestoreOriginalConfig restores the original DNS configuration
func (m *DNSManager) RestoreOriginalConfig(ctx context.Context) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if m.originalConfig == "" {
		return fmt.Errorf("no original config to restore")
	}

	// Restore original resolv.conf
	if err := m.writeResolvConf(ctx, m.originalConfig); err != nil {
		return fmt.Errorf("failed to restore resolv.conf: %w", err)
	}

	// Clear active configurations
	m.activeConfigs = make(map[string]*entities.DNSConfig)

	return nil
}

// GetDNSStatus returns the current DNS system status
func (m *DNSManager) GetDNSStatus(ctx context.Context) (*DNSStatus, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	status := &DNSStatus{
		LastUpdated:   time.Now().UTC(),
		ConfiguredDNS: make([]*entities.DNSConfig, 0, len(m.activeConfigs)),
	}

	// Detect system type
	status.SystemType = m.getSystemType(ctx)

	// Get active DNS servers
	servers, err := m.getActiveDNSServers(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get active DNS servers: %w", err)
	}
	status.ActiveServers = servers

	// Get search domains
	domains, err := m.getSearchDomains(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get search domains: %w", err)
	}
	status.SearchDomains = domains

	// Add configured DNS configs
	for _, config := range m.activeConfigs {
		status.ConfiguredDNS = append(status.ConfiguredDNS, config)
	}

	// Get system resolvers
	resolvers, err := m.getSystemResolvers(ctx)
	if err == nil {
		status.SystemResolvers = resolvers
	}

	return status, nil
}

// TestDNSQuery performs a DNS query for testing
func (m *DNSManager) TestDNSQuery(ctx context.Context, domain, queryType, server string) (*DNSQuery, error) {
	query := &DNSQuery{
		Domain: domain,
		Type:   queryType,
		Server: server,
	}

	start := time.Now()

	var args []string
	if server != "" {
		args = []string{fmt.Sprintf("@%s", server), domain, queryType}
	} else {
		args = []string{domain, queryType}
	}

	output, err := m.commandExecutor.Execute(ctx, "dig", args...)
	query.RTT = time.Since(start)

	if err != nil {
		query.Success = false
		query.Error = err.Error()
		return query, nil
	}

	// Parse dig output
	query.Response = m.parseDNSResponse(string(output), queryType)
	query.Success = len(query.Response) > 0

	return query, nil
}

// SetupSplitDNS configures split DNS for specific domains
func (m *DNSManager) SetupSplitDNS(ctx context.Context, config *entities.DNSConfig) error {
	if config.Mode != entities.DNSModeSplit {
		return fmt.Errorf("config is not in split DNS mode")
	}

	if len(config.DomainOverrides) == 0 {
		return fmt.Errorf("no domain overrides configured for split DNS")
	}

	// Configure systemd-resolved for split DNS if available
	if m.systemdResolve {
		return m.configureSystemdSplitDNS(ctx, config)
	}

	// Fallback to dnsmasq or other methods
	return m.configureFallbackSplitDNS(ctx, config)
}

// detectDNSSystem detects the DNS management system in use
func (m *DNSManager) detectDNSSystem(ctx context.Context) error {
	// Check for systemd-resolved
	if _, err := m.commandExecutor.Execute(ctx, "systemctl", "is-active", "systemd-resolved"); err == nil {
		m.systemdResolve = true
		return nil
	}

	// Check for NetworkManager
	if _, err := m.commandExecutor.Execute(ctx, "systemctl", "is-active", "NetworkManager"); err == nil {
		// NetworkManager handles DNS
		return nil
	}

	// Default to static resolv.conf
	m.systemdResolve = false
	return nil
}

// backupOriginalConfig backs up the original DNS configuration
func (m *DNSManager) backupOriginalConfig(ctx context.Context) error {
	if _, err := os.Stat(m.resolvConfPath); os.IsNotExist(err) {
		return nil // No resolv.conf to backup
	}

	content, err := os.ReadFile(m.resolvConfPath) // #nosec G304 -- resolvConfPath is set in NewDNSManager, typically /etc/resolv.conf
	if err != nil {
		return fmt.Errorf("failed to read resolv.conf: %w", err)
	}

	m.originalConfig = string(content)

	// Write backup file
	backupFile := filepath.Join(m.backupPath, "resolv.conf.backup")
	// DNS configuration backup - owner only for security
	// #nosec G703 -- backupPath is a constructor-supplied trusted directory; the filename is constant
	if err := os.WriteFile(backupFile, content, 0600); err != nil {
		return fmt.Errorf("failed to write backup: %w", err)
	}

	return nil
}

package dns

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
	if err := os.MkdirAll(filepath.Dir(m.configPath), 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	if err := os.MkdirAll(m.backupPath, 0755); err != nil {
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
	systemConfig, err := m.generateSystemConfig(config)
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

	content, err := os.ReadFile(m.resolvConfPath)
	if err != nil {
		return fmt.Errorf("failed to read resolv.conf: %w", err)
	}

	m.originalConfig = string(content)

	// Write backup file
	backupFile := filepath.Join(m.backupPath, "resolv.conf.backup")
	if err := os.WriteFile(backupFile, content, 0644); err != nil {
		return fmt.Errorf("failed to write backup: %w", err)
	}

	return nil
}

// generateSystemConfig generates system configuration from DNS config
func (m *DNSManager) generateSystemConfig(config *entities.DNSConfig) (string, error) {
	switch config.Provider {
	case entities.DNSProviderSystem:
		return m.originalConfig, nil
	default:
		return config.ToResolvConf(), nil
	}
}

// applySystemConfig applies configuration to the system
func (m *DNSManager) applySystemConfig(ctx context.Context, config *entities.DNSConfig, systemConfig string) error {
	if m.systemdResolve {
		return m.applySystemdConfig(ctx, config)
	}

	return m.writeResolvConf(ctx, systemConfig)
}

// removeSystemConfig removes configuration from the system
func (m *DNSManager) removeSystemConfig(ctx context.Context, config *entities.DNSConfig) error {
	if m.systemdResolve {
		return m.removeSystemdConfig(ctx, config)
	}

	// For static resolv.conf, restore original
	if m.originalConfig != "" {
		return m.writeResolvConf(ctx, m.originalConfig)
	}

	return nil
}

// applySystemdConfig applies configuration using systemd-resolved
func (m *DNSManager) applySystemdConfig(ctx context.Context, config *entities.DNSConfig) error {
	// Configure global DNS servers
	var args []string
	for _, server := range config.Servers {
		args = append(args, "--set-dns", server.String())
	}

	if len(args) > 0 {
		if _, err := m.commandExecutor.Execute(ctx, "resolvectl", args...); err != nil {
			return fmt.Errorf("failed to set DNS servers: %w", err)
		}
	}

	// Configure search domains
	if len(config.SearchDomains) > 0 {
		args = []string{"--set-domain"}
		args = append(args, config.SearchDomains...)

		if _, err := m.commandExecutor.Execute(ctx, "resolvectl", args...); err != nil {
			return fmt.Errorf("failed to set search domains: %w", err)
		}
	}

	// Configure domain overrides (split DNS)
	for domain, servers := range config.DomainOverrides {
		args = []string{"--set-dns"}
		for _, server := range servers {
			args = append(args, server.String())
		}
		args = append(args, "--set-domain", domain)

		if _, err := m.commandExecutor.Execute(ctx, "resolvectl", args...); err != nil {
			return fmt.Errorf("failed to set domain override for %s: %w", domain, err)
		}
	}

	return nil
}

// removeSystemdConfig removes systemd-resolved configuration
func (m *DNSManager) removeSystemdConfig(ctx context.Context, config *entities.DNSConfig) error {
	// Reset to default DNS
	if _, err := m.commandExecutor.Execute(ctx, "resolvectl", "revert"); err != nil {
		return fmt.Errorf("failed to revert DNS config: %w", err)
	}

	return nil
}

// writeResolvConf writes resolv.conf file
func (m *DNSManager) writeResolvConf(ctx context.Context, content string) error {
	return os.WriteFile(m.resolvConfPath, []byte(content), 0644)
}

// getSystemType returns the detected DNS system type
func (m *DNSManager) getSystemType(ctx context.Context) string {
	if m.systemdResolve {
		return "systemd-resolved"
	}

	// Check if it's a symlink to systemd
	if link, err := os.Readlink(m.resolvConfPath); err == nil {
		if strings.Contains(link, "systemd") {
			return "systemd-resolved"
		}
	}

	return "static"
}

// getActiveDNSServers gets currently active DNS servers
func (m *DNSManager) getActiveDNSServers(ctx context.Context) ([]string, error) {
	if m.systemdResolve {
		output, err := m.commandExecutor.Execute(ctx, "resolvectl", "status")
		if err != nil {
			return nil, err
		}
		return m.parseResolvectlStatus(string(output)), nil
	}

	// Parse resolv.conf
	content, err := os.ReadFile(m.resolvConfPath)
	if err != nil {
		return nil, err
	}

	return m.parseResolvConf(string(content)), nil
}

// getSearchDomains gets currently configured search domains
func (m *DNSManager) getSearchDomains(ctx context.Context) ([]string, error) {
	content, err := os.ReadFile(m.resolvConfPath)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "search ") {
			return strings.Fields(line)[1:], nil
		}
	}

	return []string{}, nil
}

// getSystemResolvers gets system default resolvers
func (m *DNSManager) getSystemResolvers(ctx context.Context) ([]string, error) {
	// Try to get from DHCP lease files or NetworkManager
	return []string{}, nil // Placeholder
}

// parseResolvConf parses resolv.conf for nameservers
func (m *DNSManager) parseResolvConf(content string) []string {
	var servers []string
	lines := strings.Split(content, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "nameserver ") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				servers = append(servers, parts[1])
			}
		}
	}

	return servers
}

// parseResolvectlStatus parses resolvectl status output
func (m *DNSManager) parseResolvectlStatus(output string) []string {
	var servers []string
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "DNS Servers:") {
			parts := strings.Split(line, ":")
			if len(parts) >= 2 {
				serverList := strings.TrimSpace(parts[1])
				servers = append(servers, strings.Fields(serverList)...)
			}
		}
	}

	return servers
}

// parseDNSResponse parses dig command output
func (m *DNSManager) parseDNSResponse(output, queryType string) []string {
	var responses []string
	lines := strings.Split(output, "\n")

	inAnswerSection := false
	for _, line := range lines {
		line = strings.TrimSpace(line)

		if strings.Contains(line, ";; ANSWER SECTION:") {
			inAnswerSection = true
			continue
		}

		if strings.HasPrefix(line, ";;") {
			inAnswerSection = false
			continue
		}

		if inAnswerSection && !strings.HasPrefix(line, ";") {
			fields := strings.Fields(line)
			if len(fields) >= 5 && fields[3] == queryType {
				responses = append(responses, fields[4])
			}
		}
	}

	return responses
}

// configureSystemdSplitDNS configures split DNS using systemd-resolved
func (m *DNSManager) configureSystemdSplitDNS(ctx context.Context, config *entities.DNSConfig) error {
	for domain, servers := range config.DomainOverrides {
		var args []string
		for _, server := range servers {
			args = append(args, "--set-dns", server.String())
		}
		args = append(args, "--set-domain", fmt.Sprintf("~%s", domain))

		if _, err := m.commandExecutor.Execute(ctx, "resolvectl", args...); err != nil {
			return fmt.Errorf("failed to configure split DNS for %s: %w", domain, err)
		}
	}

	return nil
}

// configureFallbackSplitDNS configures split DNS using fallback methods
func (m *DNSManager) configureFallbackSplitDNS(ctx context.Context, config *entities.DNSConfig) error {
	// This would typically use dnsmasq or similar
	return fmt.Errorf("fallback split DNS not implemented yet")
}

// ValidateDNSConfig validates DNS configuration
func (v *DNSValidator) ValidateDNSConfig(config *entities.DNSConfig) error {
	if config.Provider == entities.DNSProviderCustom && len(config.Servers) == 0 {
		return fmt.Errorf("custom DNS provider requires at least one server")
	}

	if config.Mode == entities.DNSModeSplit && len(config.DomainOverrides) == 0 {
		return fmt.Errorf("split DNS mode requires at least one domain override")
	}

	// Validate DNS servers
	for _, server := range config.Servers {
		if server == nil || server.IsUnspecified() {
			return fmt.Errorf("invalid DNS server address")
		}
	}

	return nil
}

// DefaultDNSCommandExecutor implements DNSCommandExecutor interface
type DefaultDNSCommandExecutor struct{}

func (e *DefaultDNSCommandExecutor) Execute(ctx context.Context, command string, args ...string) ([]byte, error) {
	// This would use exec.CommandContext in a real implementation
	return []byte(""), fmt.Errorf("command execution not implemented in this context")
}

func (e *DefaultDNSCommandExecutor) ExecuteWithInput(ctx context.Context, input, command string, args ...string) ([]byte, error) {
	// This would use exec.CommandContext with stdin in a real implementation
	return []byte(""), fmt.Errorf("command execution not implemented in this context")
}

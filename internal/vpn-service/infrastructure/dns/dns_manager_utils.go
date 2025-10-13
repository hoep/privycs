package dns

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// generateSystemConfig generates the system-specific configuration
func (m *DNSManager) generateSystemConfig(ctx context.Context, config *entities.DNSConfig) (string, error) {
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
	// DNS configuration file - owner only for security
	return os.WriteFile(m.resolvConfPath, []byte(content), 0600)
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
	content, err := os.ReadFile(m.resolvConfPath) // #nosec G304 -- resolvConfPath is set in NewDNSManager, typically /etc/resolv.conf
	if err != nil {
		return nil, err
	}

	return m.parseResolvConf(string(content)), nil
}

// getSearchDomains gets currently configured search domains
func (m *DNSManager) getSearchDomains(ctx context.Context) ([]string, error) {
	content, err := os.ReadFile(m.resolvConfPath) // #nosec G304 -- resolvConfPath is set in NewDNSManager, typically /etc/resolv.conf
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
type DefaultDNSCommandExecutor struct {
	// Empty struct for default DNS command execution
}

func (e *DefaultDNSCommandExecutor) Execute(ctx context.Context, command string, args ...string) ([]byte, error) {
	// This would use exec.CommandContext in a real implementation
	return []byte(""), fmt.Errorf("command execution not implemented in this context")
}

func (e *DefaultDNSCommandExecutor) ExecuteWithInput(ctx context.Context, input, command string, args ...string) ([]byte, error) {
	// This would use exec.CommandContext with stdin in a real implementation
	return []byte(""), fmt.Errorf("command execution not implemented in this context")
}

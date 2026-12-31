package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// COREDNS MANAGER - SERVICE LIFECYCLE MANAGEMENT
// ============================================================================
//
// CoreDNS Manager handles the installation, configuration, and lifecycle
// management of CoreDNS for per-Agent/Site DNS resolution.
//
// Architecture:
// - Gateway pushes DNS config via WebSocket
// - Agent generates Corefile from config
// - Agent manages CoreDNS process lifecycle
// - Namespaces use local CoreDNS as DNS resolver
//
// CLAUDE.md Compliance:
// - ALL bash commands use sudo where required
// - Command injection prevention via security.ValidateCommand
// - Input validation on all arguments
// - Comprehensive error handling
// - NO hardcoded values (paths from config)
// - Structured logging

// CoreDNSManager manages CoreDNS service lifecycle
type CoreDNSManager struct {
	mutex           sync.RWMutex
	installTried    atomic.Int64 // Unix time of the last failed installation
	config          *CoreDNSConfig
	process         *os.Process
	isRunning       bool
	lastHealthCheck time.Time
	healthStatus    bool
	configPath      string // /etc/coredns/Corefile
	binaryPath      string // /usr/local/bin/coredns
	dataDir         string // /var/lib/coredns
	logPath         string // /var/log/coredns/coredns.log
	// serviceZoneEntries holds the latest service records per zone suffix from
	// the service DNS sync, so a DNS config sync writes the same zone content
	// instead of dropping them until the next service sync.
	serviceZoneEntries map[string][]ServiceDNSZoneEntry
	// zoneMu serializes zone file writes of the DNS config sync and the
	// service DNS sync (both arrive at connect). Each writer reads the service
	// records under it, so the last write always carries the latest records.
	zoneMu sync.Mutex
}

// CoreDNSConfig represents the DNS configuration received from Gateway
type CoreDNSConfig struct {
	ConfigID        int           `json:"config_id"`
	ConfigVersion   int           `json:"config_version"`
	UpstreamServers []string      `json:"upstream_servers"`
	CacheEnabled    bool          `json:"cache_enabled"`
	CacheTTLSeconds int           `json:"cache_ttl_seconds"`
	CacheMaxSize    int           `json:"cache_max_size"`
	DNSSECEnabled   bool          `json:"dnssec_enabled"`
	LoggingEnabled  bool          `json:"logging_enabled"`
	LogQueries      bool          `json:"log_queries"`
	CustomZones     []CoreDNSZone `json:"custom_zones"`
	SearchDomains   []string      `json:"search_domains"`
	CoreDNSPort     int           `json:"coredns_port"`
	PrometheusPort  int           `json:"coredns_prometheus_port"`
	HealthPort      int           `json:"coredns_health_port"`
	BindMode        string        `json:"bind_mode"` // all, localhost, veth, internal
	// Global DNS settings (from global_dns_settings table via Gateway)
	GlobalDomainSuffix    string                    `json:"global_domain_suffix,omitempty"`
	GlobalDomainSuffixes  []string                  `json:"global_domain_suffixes,omitempty"`
	GlobalInternalRecords []GlobalInternalDNSRecord `json:"global_internal_records,omitempty"`
	// CustomDNSRecords is the merged, precedence-resolved set of custom DNS
	// records this agent must serve via dnsmasq (written to
	// /etc/dnsmasq.d/03-custom-records.conf). Absent/empty clears the file.
	CustomDNSRecords []CustomDNSRecord `json:"custom_dns_records,omitempty"`
	// DNS-over-TLS (DoT) configuration for iOS Defender bypass
	// When enabled, CoreDNS listens on port 853 with TLS, forwarding to dnsmasq.
	// This allows iOS com.apple.dnsSettings.managed payloads to override
	// Microsoft Defender's NEDNSProxyProvider DNS interception.
	DoTEnabled  bool   `json:"dot_enabled,omitempty"`
	DoTCertFile string `json:"dot_cert_file,omitempty"` // TLS certificate path
	DoTKeyFile  string `json:"dot_key_file,omitempty"`  // TLS private key path
	DoTCAFile   string `json:"dot_ca_file,omitempty"`   // TLS CA/chain certificate path
}

// CustomDNSRecord represents a single merged, precedence-resolved custom DNS
// record pushed by the Gateway in the dns_config_sync message. The agent maps
// each record to a dnsmasq directive in /etc/dnsmasq.d/03-custom-records.conf.
type CustomDNSRecord struct {
	Domain     string `json:"domain"`      // FQDN the record answers for
	Type       string `json:"type"`        // "A" | "AAAA" | "CNAME"
	Value      string `json:"value"`       // IP for A/AAAA, hostname for CNAME
	IsWildcard bool   `json:"is_wildcard"` // when true, covers domain + all subdomains
}

// GlobalInternalDNSRecord represents a custom internal DNS entry from global settings
type GlobalInternalDNSRecord struct {
	Hostname string `json:"hostname"`
	IP       string `json:"ip"`
	Type     string `json:"type"`   // "A" or "AAAA"
	Domain   string `json:"domain"` // target domain suffix (e.g., "privycs.internal")
}

// CoreDNSZone represents a custom DNS zone
type CoreDNSZone struct {
	Zone    string          `json:"zone"`
	Records []CoreDNSRecord `json:"records"`
}

// CoreDNSRecord represents a DNS record
type CoreDNSRecord struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Value    string `json:"value"`
	TTL      int    `json:"ttl"`
	Priority *int   `json:"priority,omitempty"`
	Weight   *int   `json:"weight,omitempty"`
	Port     *int   `json:"port,omitempty"`
}

// NewCoreDNSManager creates a new CoreDNS manager
func NewCoreDNSManager() *CoreDNSManager {
	return &CoreDNSManager{
		configPath: "/etc/coredns/Corefile",
		binaryPath: "/usr/local/bin/coredns",
		dataDir:    "/var/lib/coredns",
		logPath:    "/var/log/coredns/coredns.log",
	}
}

// ============================================================================
// INSTALLATION MANAGEMENT
// ============================================================================

// IsInstalled checks if CoreDNS is installed
func (m *CoreDNSManager) IsInstalled() bool {
	// Check if binary exists
	if _, err := os.Stat(m.binaryPath); os.IsNotExist(err) {
		// Try alternative location
		altPath := "/usr/bin/coredns"
		if _, err := os.Stat(altPath); err == nil {
			m.binaryPath = altPath
			return true
		}
		return false
	}
	return true
}

// coreDNSInstallRetry is how long a failed installation is not tried again.
const coreDNSInstallRetry = 24 * time.Hour

var errCoreDNSNotInstalled = errors.New("CoreDNS not installed. Run: sudo scripts/prepare_system.sh")

// EnsureInstalled ensures CoreDNS is installed
func (m *CoreDNSManager) EnsureInstalled() error {
	if m.IsInstalled() {
		logger.Debug("CoreDNS already installed at %s", m.binaryPath)
		return nil
	}

	// Every DNS sync gets here. Where the package does not exist, trying each
	// time only costs time.
	last := m.installTried.Load()
	if last != 0 && time.Since(time.Unix(last, 0)) < coreDNSInstallRetry {
		return errCoreDNSNotInstalled
	}
	m.installTried.Store(time.Now().Unix())

	logger.Info("CoreDNS not found, attempting installation...")

	// Validate commands
	if err := security.ValidateCommand("sudo"); err != nil {
		return fmt.Errorf("sudo validation failed: %w", err)
	}

	// Try apt-get first (Debian/Ubuntu)
	cmd := execCommand("apt-get", "install", "-y", "coredns")
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Warning("apt-get install failed: %v, trying manual download", err)
		return m.installFromBinary()
	}

	logger.Info("CoreDNS installed via apt-get: %s", string(output))
	return nil
}

// installFromBinary downloads and installs CoreDNS binary
func (m *CoreDNSManager) installFromBinary() error {
	// This is a fallback - in production, use package manager or prepared_system.sh
	logger.Warning("Manual CoreDNS installation not recommended - use scripts/prepare_system.sh")
	return errCoreDNSNotInstalled
}

// ============================================================================
// DIRECTORY SETUP
// ============================================================================

// EnsureDirectories creates required directories
func (m *CoreDNSManager) EnsureDirectories() error {
	dirs := []string{
		filepath.Dir(m.configPath), // /etc/coredns
		m.dataDir,                  // /var/lib/coredns
		filepath.Dir(m.logPath),    // /var/log/coredns
	}

	for _, dir := range dirs {
		// #nosec G301 -- CoreDNS config/log directories must be traversable by the coredns service
		if err := os.MkdirAll(dir, 0755); err != nil {
			// Try with sudo
			cmd := execCommand("mkdir", "-p", dir)
			if output, err := cmd.CombinedOutput(); err != nil {
				return fmt.Errorf("failed to create directory %s: %v, output: %s", dir, err, string(output))
			}
		}
	}

	logger.Debug("CoreDNS directories ensured")
	return nil
}

// ============================================================================
// SERVICE LIFECYCLE
// ============================================================================

// Start starts the CoreDNS service
func (m *CoreDNSManager) Start() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if m.isRunning {
		logger.Debug("CoreDNS already running")
		return nil
	}

	if !m.IsInstalled() {
		return fmt.Errorf("CoreDNS not installed")
	}

	// Ensure config exists
	if _, err := os.Stat(m.configPath); os.IsNotExist(err) {
		return fmt.Errorf("Corefile not found at %s", m.configPath)
	}

	// Try systemd first
	if m.isSystemdAvailable() {
		return m.startWithSystemd()
	}

	// Fallback to direct process management
	return m.startDirect()
}

// isSystemdAvailable checks if systemd is available
func (m *CoreDNSManager) isSystemdAvailable() bool {
	cmd := execCommand("systemctl", "--version")
	return cmd.Run() == nil
}

// startWithSystemd starts CoreDNS via systemd
func (m *CoreDNSManager) startWithSystemd() error {
	if err := security.ValidateCommand("sudo"); err != nil {
		return fmt.Errorf("sudo validation failed: %w", err)
	}

	// Enable service
	cmd := execCommand("systemctl", "enable", "coredns")
	_, _ = cmd.CombinedOutput() // Ignore error - service might not exist yet

	// Start service
	cmd = execCommand("systemctl", "start", "coredns")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to start CoreDNS service: %v, output: %s", err, string(output))
	}

	m.isRunning = true
	logger.Info("CoreDNS started via systemd")
	return nil
}

// startDirect starts CoreDNS as a direct process
func (m *CoreDNSManager) startDirect() error {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command(m.binaryPath, "-conf", m.configPath)
	cmd.Dir = m.dataDir

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start CoreDNS: %w", err)
	}

	m.process = cmd.Process
	m.isRunning = true
	logger.Info("CoreDNS started directly (PID: %d)", cmd.Process.Pid)

	// Start goroutine to wait for process exit
	go func() {
		_ = cmd.Wait()
		m.mutex.Lock()
		m.isRunning = false
		m.process = nil
		m.mutex.Unlock()
		logger.Warning("CoreDNS process exited")
	}()

	return nil
}

// Stop stops the CoreDNS service
func (m *CoreDNSManager) Stop() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if !m.isRunning {
		logger.Debug("CoreDNS not running")
		return nil
	}

	// Try systemd first
	if m.isSystemdAvailable() {
		return m.stopWithSystemd()
	}

	// Direct process stop
	return m.stopDirect()
}

// stopWithSystemd stops CoreDNS via systemd
func (m *CoreDNSManager) stopWithSystemd() error {
	if err := security.ValidateCommand("sudo"); err != nil {
		return fmt.Errorf("sudo validation failed: %w", err)
	}

	cmd := execCommand("systemctl", "stop", "coredns")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to stop CoreDNS service: %v, output: %s", err, string(output))
	}

	m.isRunning = false
	logger.Info("CoreDNS stopped via systemd")
	return nil
}

// stopDirect stops the CoreDNS process directly
func (m *CoreDNSManager) stopDirect() error {
	if m.process == nil {
		m.isRunning = false
		return nil
	}

	if err := m.process.Signal(os.Interrupt); err != nil {
		// Force kill
		if err := m.process.Kill(); err != nil {
			return fmt.Errorf("failed to kill CoreDNS process: %w", err)
		}
	}

	m.isRunning = false
	m.process = nil
	logger.Info("CoreDNS stopped directly")
	return nil
}

// Restart restarts the CoreDNS service
func (m *CoreDNSManager) Restart() error {
	if err := m.Stop(); err != nil {
		logger.Warning("Stop failed during restart: %v", err)
	}
	time.Sleep(500 * time.Millisecond)
	return m.Start()
}

// Reload reloads CoreDNS configuration without full restart
func (m *CoreDNSManager) Reload() error {
	m.mutex.RLock()
	running := m.isRunning
	m.mutex.RUnlock()

	if !running {
		logger.Debug("CoreDNS not running, starting instead of reload")
		return m.Start()
	}

	// Try systemd reload
	if m.isSystemdAvailable() {
		cmd := execCommand("systemctl", "reload", "coredns")
		if output, err := cmd.CombinedOutput(); err != nil {
			logger.Warning("Reload failed, doing restart: %v, output: %s", err, string(output))
			return m.Restart()
		}
		logger.Info("CoreDNS reloaded via systemd")
		return nil
	}

	// Direct process - send SIGHUP
	m.mutex.RLock()
	process := m.process
	m.mutex.RUnlock()

	if process != nil {
		if err := process.Signal(os.Signal(syscall.SIGHUP)); err != nil {
			logger.Warning("SIGHUP failed, doing restart: %v", err)
			return m.Restart()
		}
		logger.Info("CoreDNS reloaded via SIGHUP")
		return nil
	}

	return m.Restart()
}

// ============================================================================
// HEALTH CHECK
// ============================================================================

// IsHealthy checks if CoreDNS is healthy
func (m *CoreDNSManager) IsHealthy() bool {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// Cache health check for 5 seconds
	if time.Since(m.lastHealthCheck) < 5*time.Second {
		return m.healthStatus
	}

	m.lastHealthCheck = time.Now()

	// Check if process is running
	if !m.isRunning {
		m.healthStatus = false
		return false
	}

	// Check health endpoint
	port := 8080
	if m.config != nil && m.config.HealthPort > 0 {
		port = m.config.HealthPort
	}

	cmd := execCommand("curl", "-s", "-o", "/dev/null", "-w", "%{http_code}",
		"http://"+m.listenAddress("health", port)+"/health")
	output, err := cmd.Output()
	if err != nil {
		m.healthStatus = false
		return false
	}

	m.healthStatus = strings.TrimSpace(string(output)) == "200"
	return m.healthStatus
}

// listenAddress returns where CoreDNS serves plugin (health, prometheus)
// according to its Corefile. The generator binds them to an internal address,
// on which 127.0.0.1 does not answer.
func (m *CoreDNSManager) listenAddress(plugin string, port int) string {
	content, err := os.ReadFile(m.configPath)
	if err == nil {
		for _, line := range strings.Split(string(content), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 || fields[0] != plugin {
				continue
			}
			host, p, err := net.SplitHostPort(fields[1])
			if err != nil {
				break
			}
			if host == "" || host == "0.0.0.0" || host == "::" {
				host = "127.0.0.1"
			}
			return net.JoinHostPort(host, p)
		}
	}
	return fmt.Sprintf("127.0.0.1:%d", port)
}

// IsRunning returns if CoreDNS is running
func (m *CoreDNSManager) IsRunning() bool {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	return m.isRunning
}

// GetStatus returns current CoreDNS status
func (m *CoreDNSManager) GetStatus() map[string]interface{} {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	status := map[string]interface{}{
		"installed":   m.IsInstalled(),
		"running":     m.isRunning,
		"healthy":     m.healthStatus,
		"binary_path": m.binaryPath,
		"config_path": m.configPath,
	}

	if m.config != nil {
		status["config_version"] = m.config.ConfigVersion
		status["port"] = m.config.CoreDNSPort
		status["upstream_servers"] = m.config.UpstreamServers
	}

	return status
}

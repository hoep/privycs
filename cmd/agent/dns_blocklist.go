package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// dnsBlocklistStatePath persists the blocklist setting so the periodic refresh
// timer survives an agent restart WITHOUT the gateway re-pushing the config.
// Mirrors suricataAutoUpdateStatePath.
var dnsBlocklistStatePath = privycsConfigDir + "/dns_blocklist.json"

// dnsBlocklistConfPath is the managed dnsmasq drop-in holding the downloaded
// `local=/domain/` NXDOMAIN entries. Written/removed only by this manager.
const dnsBlocklistConfPath = "/etc/dnsmasq.d/privycs-blocklist.conf"

// defaultDNSBlocklistSources / defaultDNSBlocklistFrequency match the DB column
// defaults in migration 053.
const defaultDNSBlocklistSources = ""
const defaultDNSBlocklistFrequency = "1d"

// dnsBlocklistSourceURLs maps the curated source keys to their dnsmasq-format
// blocklist URLs. Each URL returns ready-to-use `local=/domain/` lines that are
// downloaded and written AS-IS (no conversion).
var dnsBlocklistSourceURLs = map[string]string{
	"hagezi-light":  "https://cdn.jsdelivr.net/gh/hagezi/dns-blocklists@latest/dnsmasq/light.txt",
	"hagezi-normal": "https://cdn.jsdelivr.net/gh/hagezi/dns-blocklists@latest/dnsmasq/multi.txt",
	"hagezi-pro":    "https://cdn.jsdelivr.net/gh/hagezi/dns-blocklists@latest/dnsmasq/pro.txt",
	"oisd-small":    "https://small.oisd.nl/dnsmasq2",
	"oisd-big":      "https://big.oisd.nl/dnsmasq2",
}

// dnsBlocklistHTTPTimeout bounds a single source download. Large lists (hagezi
// pro ~236k lines) are still small in bytes but slow CDNs warrant a generous
// ceiling.
const dnsBlocklistHTTPTimeout = 90 * time.Second

// dnsBlocklistState is the persisted on-disk state.
type dnsBlocklistState struct {
	Enabled       bool   `json:"enabled"`
	Sources       string `json:"sources"`
	Frequency     string `json:"frequency"`
	CustomSources string `json:"custom_sources"`
	Allowlist     string `json:"allowlist"`
}

// dnsBlocklistManager owns the single periodic blocklist-refresh goroutine.
// Reconfiguring stops the old goroutine and (when enabled) starts a fresh one.
// Mirrors suricataAutoUpdateManager.
type dnsBlocklistManager struct {
	mu     sync.Mutex
	agent  *WebSocketAgent
	cancel context.CancelFunc
	state  dnsBlocklistState
}

var dnsBlocklist = &dnsBlocklistManager{}

// attach binds the manager to the agent and restores the persisted state at
// startup, applying the blocklist if it was enabled (without re-download churn
// beyond the single restore run).
func (m *dnsBlocklistManager) attach(agent *WebSocketAgent) {
	m.mu.Lock()
	m.agent = agent
	m.mu.Unlock()

	st := loadDNSBlocklistState()
	if st.Enabled {
		logger.Info("Restoring DNS blocklist from disk (sources=%s, every %s)", st.Sources, st.Frequency)
	}
	m.configure(st.Enabled, st.Sources, st.Frequency, st.CustomSources, st.Allowlist, st.Enabled)
}

// configure (re)starts or stops the periodic refresh goroutine and persists the
// new state. runNow triggers one immediate refresh (used for a user-initiated
// enable AND for the startup restore so the conf is rebuilt after a wipe).
func (m *dnsBlocklistManager) configure(enabled bool, sources, frequency, customSources, allowlist string, runNow bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if strings.TrimSpace(frequency) == "" {
		frequency = defaultDNSBlocklistFrequency
	}

	// Stop any running goroutine before reconfiguring.
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}

	m.state = dnsBlocklistState{Enabled: enabled, Sources: sources, Frequency: frequency, CustomSources: customSources, Allowlist: allowlist}
	persistDNSBlocklistState(m.state)

	// The allowlist is a small static override set (dnsmasq server=/domain/#) and
	// is (re)applied on every config change, independently of the blocklist
	// download loop. An empty list removes the drop-in.
	if err := applyDNSAllowlist(allowlist); err != nil {
		logger.Warning("Failed to apply DNS allowlist: %v", err)
	}

	// "Nothing to block" means neither a curated source nor a custom URL is set.
	hasBlock := strings.TrimSpace(sources) != "" || len(parseCustomSourceURLs(customSources)) > 0
	if !enabled {
		logger.Info("DNS blocklist disabled")
		if err := removeDNSBlocklist(); err != nil {
			logger.Warning("Failed to remove DNS blocklist: %v", err)
		}
		return
	}
	if !hasBlock {
		logger.Info("DNS blocklist enabled but no sources selected; nothing to apply")
		if err := removeDNSBlocklist(); err != nil {
			logger.Warning("Failed to remove DNS blocklist: %v", err)
		}
		return
	}

	// parseSuricataUpdateFrequency is reused verbatim (same package): identical
	// m/h/d/w/M/Y case-sensitive units and 1-minute floor.
	interval, err := parseSuricataUpdateFrequency(frequency)
	if err != nil {
		logger.Warning("Invalid DNS blocklist frequency %q: %v; falling back to %s",
			frequency, err, defaultDNSBlocklistFrequency)
		interval = 24 * time.Hour
	}

	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	go m.run(ctx, interval, sources, customSources, runNow)
	logger.Info("DNS blocklist enabled (sources=%s, custom=%d, every %s, interval %s)", sources, len(parseCustomSourceURLs(customSources)), frequency, interval)
}

func (m *dnsBlocklistManager) run(ctx context.Context, interval time.Duration, sources, customSources string, runNow bool) {
	if runNow {
		m.runOnce(sources, customSources)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.runOnce(sources, customSources)
		}
	}
}

func (m *dnsBlocklistManager) runOnce(sources, customSources string) {
	logger.Info("DNS blocklist: refreshing from sources %s", sources)
	if err := applyDNSBlocklist(sources, customSources); err != nil {
		logger.Warning("DNS blocklist refresh failed: %v", err)
		return
	}
	logger.Info("DNS blocklist refresh completed")
}

// applyDNSBlocklist downloads each selected source, concatenates the bodies, and
// writes them to the managed dnsmasq drop-in, then restarts dnsmasq.
func applyDNSBlocklist(sources, customSources string) error {
	keys := parseDNSBlocklistSources(sources)
	customURLs := parseCustomSourceURLs(customSources)
	if len(keys) == 0 && len(customURLs) == 0 {
		return fmt.Errorf("no valid blocklist sources in %q / %q", sources, customSources)
	}

	client := &http.Client{
		Timeout: dnsBlocklistHTTPTimeout,
		// Default CheckRedirect follows up to 10 redirects (oisd.nl uses them).
	}

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "# Managed by Privycs DNS blocklist — DO NOT EDIT.\n")
	fmt.Fprintf(&buf, "# Sources: %s\n", strings.Join(keys, ", "))
	fmt.Fprintf(&buf, "# Generated: %s\n", time.Now().Format(time.RFC3339))

	totalLines := 0
	applied := 0
	for _, key := range keys {
		url, ok := dnsBlocklistSourceURLs[key]
		if !ok {
			logger.Warning("DNS blocklist: unknown source key %q; skipping", key)
			continue
		}
		body, err := fetchDNSBlocklistSource(client, url)
		if err != nil {
			logger.Warning("DNS blocklist: failed to fetch %s (%s): %v", key, url, err)
			continue
		}
		fmt.Fprintf(&buf, "\n# --- source: %s ---\n", key)
		buf.Write(body)
		if len(body) > 0 && body[len(body)-1] != '\n' {
			buf.WriteByte('\n')
		}
		lines := bytes.Count(body, []byte("\n"))
		totalLines += lines
		applied++
		logger.Info("DNS blocklist: fetched %s (%d lines)", key, lines)
	}

	// User-provided custom source URLs: fetched directly and normalized into
	// dnsmasq `address=/domain/` lines (they may be hosts-format or plain domains).
	for _, u := range customURLs {
		body, err := fetchDNSBlocklistSource(client, u)
		if err != nil {
			logger.Warning("DNS blocklist: failed to fetch custom source %s: %v", u, err)
			continue
		}
		normalized := toDnsmasqFormat(body)
		fmt.Fprintf(&buf, "\n# --- custom: %s ---\n", u)
		buf.Write(normalized)
		lines := bytes.Count(normalized, []byte("\n"))
		totalLines += lines
		applied++
		logger.Info("DNS blocklist: fetched custom %s (%d block entries)", u, lines)
	}

	if applied == 0 {
		return fmt.Errorf("all %d blocklist source(s) failed to download", len(keys)+len(customURLs))
	}

	if err := writeFileWithSudo(dnsBlocklistConfPath, buf.Bytes(), 0644); err != nil {
		return fmt.Errorf("write blocklist conf: %w", err)
	}

	if err := execCommand("systemctl", "restart", "dnsmasq").Run(); err != nil {
		return fmt.Errorf("restart dnsmasq: %w", err)
	}

	logger.Info("DNS blocklist applied: %d source(s), ~%d entries", applied, totalLines)
	return nil
}

// removeDNSBlocklist deletes the managed dnsmasq drop-in and restarts dnsmasq so
// blocking stops immediately.
func removeDNSBlocklist() error {
	// Removing a privileged file: rm -f via sudo (no-op if already gone).
	if err := execCommand("rm", "-f", dnsBlocklistConfPath).Run(); err != nil {
		return fmt.Errorf("remove blocklist conf: %w", err)
	}
	if err := execCommand("systemctl", "restart", "dnsmasq").Run(); err != nil {
		return fmt.Errorf("restart dnsmasq: %w", err)
	}
	return nil
}

func fetchDNSBlocklistSource(client *http.Client, url string) ([]byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http status %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// parseDNSBlocklistSources splits the comma-separated source key list, trimming
// whitespace and dropping empties. Order/dedup of known keys is preserved.
func parseDNSBlocklistSources(sources string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, part := range strings.Split(sources, ",") {
		key := strings.TrimSpace(part)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, key)
	}
	return out
}

// extractDNSBlocklistConfig pulls the blocklist fields out of a pushed config
// map. present is true if any field was in the map; missing fields fall back to
// the currently persisted value so a partial push never clobbers it.
func extractDNSBlocklistConfig(config map[string]interface{}) (enabled bool, sources, frequency, customSources, allowlist string, present bool) {
	cur := loadDNSBlocklistState()
	enabled = cur.Enabled
	sources = cur.Sources
	frequency = cur.Frequency
	customSources = cur.CustomSources
	allowlist = cur.Allowlist
	if sources == "" {
		sources = defaultDNSBlocklistSources
	}
	if frequency == "" {
		frequency = defaultDNSBlocklistFrequency
	}

	if v, ok := config["blocklist_enabled"]; ok {
		if b, ok := v.(bool); ok {
			enabled = b
			present = true
		}
	}
	if v, ok := config["blocklist_sources"]; ok {
		// Accept an explicit empty value too: deselecting all sources means
		// "no list" and must override the persisted selection.
		if s, ok := v.(string); ok {
			sources = strings.TrimSpace(s)
			present = true
		}
	}
	if v, ok := config["blocklist_frequency"]; ok {
		if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
			frequency = strings.TrimSpace(s)
			present = true
		}
	}
	if v, ok := config["blocklist_custom_sources"]; ok {
		if s, ok := v.(string); ok {
			customSources = strings.TrimSpace(s)
			present = true
		}
	}
	if v, ok := config["blocklist_allowlist"]; ok {
		if s, ok := v.(string); ok {
			allowlist = strings.TrimSpace(s)
			present = true
		}
	}
	return enabled, sources, frequency, customSources, allowlist, present
}

func loadDNSBlocklistState() dnsBlocklistState {
	st := dnsBlocklistState{Enabled: false, Sources: defaultDNSBlocklistSources, Frequency: defaultDNSBlocklistFrequency}
	data, err := readFileWithSudo(dnsBlocklistStatePath)
	if err != nil {
		return st
	}
	if err := json.Unmarshal(data, &st); err != nil {
		logger.Warning("Failed to parse %s: %v; using defaults", dnsBlocklistStatePath, err)
		return dnsBlocklistState{Enabled: false, Sources: defaultDNSBlocklistSources, Frequency: defaultDNSBlocklistFrequency}
	}
	if strings.TrimSpace(st.Sources) == "" {
		st.Sources = defaultDNSBlocklistSources
	}
	if strings.TrimSpace(st.Frequency) == "" {
		st.Frequency = defaultDNSBlocklistFrequency
	}
	return st
}

func persistDNSBlocklistState(st dnsBlocklistState) {
	data, err := json.Marshal(st)
	if err != nil {
		logger.Warning("Failed to marshal DNS blocklist state: %v", err)
		return
	}
	if err := writeFileWithSudo(dnsBlocklistStatePath, data, 0644); err != nil {
		logger.Warning("Failed to persist DNS blocklist state to %s: %v", dnsBlocklistStatePath, err)
	}
}

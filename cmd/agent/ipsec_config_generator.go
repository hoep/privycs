package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

// ============================================================================
// IPSEC CONFIGURATION GENERATOR
// ============================================================================
// Generates swanctl.conf configuration files for strongSwan/charon
// All configurations are written to /etc/swanctl/conf.d/<name>.conf
// ============================================================================

const (
	// SwanctlConfigDir is the directory for swanctl configuration files
	SwanctlConfigDir = "/etc/swanctl/conf.d"

	// Default IKE proposals (strong modern cryptography + Apple/Windows compatibility)
	// ECP groups first (preferred), MODP_2048 last for iOS/macOS/Windows clients
	// that don't support or prefer elliptic curve DH groups.
	DefaultIKEProposals = "aes256gcm16-sha384-ecp384,aes256gcm16-sha256-ecp256,aes256-sha256-ecp384,aes256-sha256-modp2048"

	// Default ESP proposals (strong modern cryptography + Windows compatibility)
	// aes256-sha1 is included because Windows 11 IKEv2 (with NegotiateDH2048_AES256=2)
	// proposes aes256-sha1 as its ESP transform when Set-VpnConnectionIPsecConfiguration
	// is NOT used. Using Set-VpnConnectionIPsecConfiguration breaks Windows machine
	// certificate selection (error 13806), so we accept Windows' default ESP proposal.
	DefaultESPProposals = "aes256gcm16-sha384,aes256gcm16-sha256,aes256-sha256,aes256-sha1"

	// Default IKE lifetime (4 hours)
	DefaultIKELifetime = "4h"

	// Default ESP lifetime (1 hour)
	DefaultESPLifetime = "1h"

	// Default DPD delay (60 seconds - relaxed for mobile clients on flaky networks)
	DefaultDPDDelay = "60s"

	// Default DPD timeout (300 seconds - gives mobile clients 5 minutes to recover
	// from network interruptions like WiFi/cellular handoffs before SA teardown)
	DefaultDPDTimeout = "300s"
)

// ============================================================================
// CONFIGURATION STRUCTS
// ============================================================================

// SwanctlConfig represents the full swanctl.conf configuration
type SwanctlConfig struct {
	Connections map[string]*SwanctlConnection `json:"connections"`
	Secrets     []*SwanctlSecret              `json:"secrets,omitempty"`
	Authorities map[string]*SwanctlAuthority  `json:"authorities,omitempty"`
	Pools       map[string]*SwanctlPool       `json:"pools,omitempty"`
}

// SwanctlConnection represents an IKE connection configuration
type SwanctlConnection struct {
	// Identity
	Name string `json:"-"` // Used as map key

	// IKE SA settings
	Version       int      `json:"version,omitempty"`
	LocalAddrs    []string `json:"local_addrs,omitempty"`
	RemoteAddrs   []string `json:"remote_addrs,omitempty"`
	LocalPort     int      `json:"local_port,omitempty"`
	RemotePort    int      `json:"remote_port,omitempty"`
	Proposals     []string `json:"proposals,omitempty"`
	Encap         bool     `json:"encap,omitempty"`
	Fragmentation string   `json:"fragmentation,omitempty"`
	MobIke        bool     `json:"mobike,omitempty"`
	Unique        string   `json:"unique,omitempty"` // no, never, keep, replace

	// Lifetime and rekeying
	RekeyTime string `json:"rekey_time,omitempty"`
	OverTime  string `json:"over_time,omitempty"`
	RandTime  string `json:"rand_time,omitempty"`

	// DPD settings
	DPDDelay   string `json:"dpd_delay,omitempty"`
	DPDTimeout string `json:"dpd_timeout,omitempty"`

	// Authentication
	Local  *SwanctlAuth `json:"local,omitempty"`
	Remote *SwanctlAuth `json:"remote,omitempty"`

	// Virtual IP pool
	Pools []string `json:"pools,omitempty"`

	// Child SAs (Phase 2)
	Children map[string]*SwanctlChild `json:"children,omitempty"`

	// Certificate options
	SendCertReq string `json:"send_certreq,omitempty"`
	SendCert    string `json:"send_cert,omitempty"`

	// Post-quantum safe (RFC 8784): "yes" refuses a peer that does not use
	// a PPK. A connection-level option; strongSwan rejects it in auth blocks.
	PPKRequired string `json:"ppk_required,omitempty"`
}

// SwanctlAuth represents authentication configuration
type SwanctlAuth struct {
	Auth       string   `json:"auth,omitempty"`
	ID         string   `json:"id,omitempty"`
	EAPType    string   `json:"eap_type,omitempty"`
	AAID       string   `json:"aaa_id,omitempty"`
	Certs      []string `json:"certs,omitempty"`
	CACerts    []string `json:"cacerts,omitempty"`
	Pubkeys    []string `json:"pubkeys,omitempty"`
	Groups     []string `json:"groups,omitempty"`
	CertPolicy []string `json:"cert_policy,omitempty"`
}

// SwanctlChild represents a Child SA (IPSec SA) configuration
type SwanctlChild struct {
	Name string `json:"-"` // Used as map key

	// Traffic selectors
	LocalTS  []string `json:"local_ts,omitempty"`
	RemoteTS []string `json:"remote_ts,omitempty"`

	// ESP settings
	ESPProposals []string `json:"esp_proposals,omitempty"`
	RekeyTime    string   `json:"rekey_time,omitempty"`
	LifeTime     string   `json:"life_time,omitempty"`
	RandTime     string   `json:"rand_time,omitempty"`

	// Mode
	Mode string `json:"mode,omitempty"`

	// Actions
	StartAction string `json:"start_action,omitempty"`
	CloseAction string `json:"close_action,omitempty"`
	DPDAction   string `json:"dpd_action,omitempty"`

	// Options
	HostAccess   bool `json:"hostaccess,omitempty"`
	ReplayWindow int  `json:"replay_window,omitempty"`
	Compress     bool `json:"compress,omitempty"`

	// Marks for routing
	Mark       string `json:"mark,omitempty"`
	SetMark    string `json:"set_mark,omitempty"`
	SetMarkIn  string `json:"set_mark_in,omitempty"`  // Mark on decapsulated inbound packets (XFRMA_OUTPUT_MARK)
	SetMarkOut string `json:"set_mark_out,omitempty"` // Mark on encapsulated outbound packets
	IfIDIn     string `json:"if_id_in,omitempty"`
	IfIDOut    string `json:"if_id_out,omitempty"`

	// Updown script
	Updown string `json:"updown,omitempty"`
}

// SwanctlSecret represents a secret (PSK, EAP, etc.)
type SwanctlSecret struct {
	// Name is the block name; empty falls back to "<type>-<index>". Must be
	// unique across all conf.d files, which swanctl merges into one tree.
	Name   string   `json:"-"`
	Type   string   `json:"type"` // ike, eap, xauth, ntlm, ppk
	ID     string   `json:"id,omitempty"`
	Secret string   `json:"secret,omitempty"`
	File   string   `json:"file,omitempty"`
	Owners []string `json:"owners,omitempty"`
}

// SwanctlAuthority represents a CA configuration
type SwanctlAuthority struct {
	Name        string   `json:"-"`
	CACert      string   `json:"cacert,omitempty"`
	File        string   `json:"file,omitempty"`
	CRLURIs     []string `json:"crl_uris,omitempty"`
	OCSPURIs    []string `json:"ocsp_uris,omitempty"`
	CertURIBase string   `json:"cert_uri_base,omitempty"`
}

// SwanctlPool represents a virtual IP pool
type SwanctlPool struct {
	Name       string   `json:"-"`
	Addrs      string   `json:"addrs,omitempty"`
	DNS        []string `json:"dns,omitempty"`
	NBNS       []string `json:"nbns,omitempty"`
	DHCPServer string   `json:"dhcp,omitempty"`
	NetMask    string   `json:"netmask,omitempty"`
	Split      []string `json:"split,omitempty"`
	// DNSDomains are internal domain suffixes pushed via IKEv2 attribute 25
	// (INTERNAL_DNS_DOMAIN). iOS/macOS system resolver uses this to route
	// DNS queries for these domains through the VPN DNS server. Without this,
	// iOS ignores VPN DNS for getaddrinfo() (ping, Safari, all apps).
	DNSDomains []string `json:"dns_domains,omitempty"`
}

// ============================================================================
// CONFIGURATION GENERATOR
// ============================================================================

// IPSecConfigGenerator generates swanctl configuration files
type IPSecConfigGenerator struct {
	configDir string
}

// NewIPSecConfigGenerator creates a new config generator
func NewIPSecConfigGenerator() *IPSecConfigGenerator {
	return &IPSecConfigGenerator{
		configDir: SwanctlConfigDir,
	}
}

// SetConfigDir sets the configuration directory (for testing)
func (g *IPSecConfigGenerator) SetConfigDir(dir string) {
	g.configDir = dir
}

// GenerateConfig generates a swanctl configuration string from the config struct
func (g *IPSecConfigGenerator) GenerateConfig(config *SwanctlConfig) (string, error) {
	if config == nil {
		return "", fmt.Errorf("config is nil")
	}

	var buf bytes.Buffer

	// Write header comment
	buf.WriteString("# Auto-generated swanctl configuration\n")
	buf.WriteString("# Do not edit manually - managed by Privycs\n\n")

	// Write authorities section
	if len(config.Authorities) > 0 {
		buf.WriteString("authorities {\n")
		for name, auth := range config.Authorities {
			g.writeAuthority(&buf, name, auth, 1)
		}
		buf.WriteString("}\n\n")
	}

	// Write connections section
	if len(config.Connections) > 0 {
		buf.WriteString("connections {\n")
		for name, conn := range config.Connections {
			g.writeConnection(&buf, name, conn, 1)
		}
		buf.WriteString("}\n\n")
	}

	// Write secrets section
	if len(config.Secrets) > 0 {
		buf.WriteString("secrets {\n")
		for i, secret := range config.Secrets {
			g.writeSecret(&buf, i, secret, 1)
		}
		buf.WriteString("}\n\n")
	}

	// Write pools section
	if len(config.Pools) > 0 {
		buf.WriteString("pools {\n")
		for name, pool := range config.Pools {
			g.writePool(&buf, name, pool, 1)
		}
		buf.WriteString("}\n")
	}

	return buf.String(), nil
}

// writeAuthority writes an authority configuration block
func (g *IPSecConfigGenerator) writeAuthority(buf *bytes.Buffer, name string, auth *SwanctlAuthority, indent int) {
	prefix := strings.Repeat("    ", indent)
	buf.WriteString(fmt.Sprintf("%s%s {\n", prefix, name))

	if auth.CACert != "" {
		buf.WriteString(fmt.Sprintf("%s    cacert = %s\n", prefix, auth.CACert))
	}
	if auth.File != "" {
		buf.WriteString(fmt.Sprintf("%s    file = %s\n", prefix, auth.File))
	}
	if len(auth.CRLURIs) > 0 {
		buf.WriteString(fmt.Sprintf("%s    crl_uris = %s\n", prefix, strings.Join(auth.CRLURIs, ", ")))
	}
	if len(auth.OCSPURIs) > 0 {
		buf.WriteString(fmt.Sprintf("%s    ocsp_uris = %s\n", prefix, strings.Join(auth.OCSPURIs, ", ")))
	}

	buf.WriteString(fmt.Sprintf("%s}\n", prefix))
}

// writeConnection writes a connection configuration block
func (g *IPSecConfigGenerator) writeConnection(buf *bytes.Buffer, name string, conn *SwanctlConnection, indent int) {
	prefix := strings.Repeat("    ", indent)
	buf.WriteString(fmt.Sprintf("%s%s {\n", prefix, name))

	// IKE version
	if conn.Version > 0 {
		buf.WriteString(fmt.Sprintf("%s    version = %d\n", prefix, conn.Version))
	}

	// Addresses
	if len(conn.LocalAddrs) > 0 {
		buf.WriteString(fmt.Sprintf("%s    local_addrs = %s\n", prefix, strings.Join(conn.LocalAddrs, ", ")))
	}
	if len(conn.RemoteAddrs) > 0 {
		buf.WriteString(fmt.Sprintf("%s    remote_addrs = %s\n", prefix, strings.Join(conn.RemoteAddrs, ", ")))
	}

	// Ports
	if conn.LocalPort > 0 {
		buf.WriteString(fmt.Sprintf("%s    local_port = %d\n", prefix, conn.LocalPort))
	}
	if conn.RemotePort > 0 {
		buf.WriteString(fmt.Sprintf("%s    remote_port = %d\n", prefix, conn.RemotePort))
	}

	// Proposals
	if len(conn.Proposals) > 0 {
		buf.WriteString(fmt.Sprintf("%s    proposals = %s\n", prefix, strings.Join(conn.Proposals, ", ")))
	}

	// Options
	if conn.Encap {
		buf.WriteString(fmt.Sprintf("%s    encap = yes\n", prefix))
	}
	if conn.Fragmentation != "" {
		buf.WriteString(fmt.Sprintf("%s    fragmentation = %s\n", prefix, conn.Fragmentation))
	}
	if conn.MobIke {
		buf.WriteString(fmt.Sprintf("%s    mobike = yes\n", prefix))
	}
	if conn.Unique != "" {
		buf.WriteString(fmt.Sprintf("%s    unique = %s\n", prefix, conn.Unique))
	}
	if conn.PPKRequired != "" {
		buf.WriteString(fmt.Sprintf("%s    ppk_required = %s\n", prefix, conn.PPKRequired))
	}

	// Lifetime
	if conn.RekeyTime != "" {
		buf.WriteString(fmt.Sprintf("%s    rekey_time = %s\n", prefix, conn.RekeyTime))
	}
	if conn.OverTime != "" {
		buf.WriteString(fmt.Sprintf("%s    over_time = %s\n", prefix, conn.OverTime))
	}

	// DPD
	if conn.DPDDelay != "" {
		buf.WriteString(fmt.Sprintf("%s    dpd_delay = %s\n", prefix, conn.DPDDelay))
	}
	if conn.DPDTimeout != "" {
		buf.WriteString(fmt.Sprintf("%s    dpd_timeout = %s\n", prefix, conn.DPDTimeout))
	}

	// Certificate options
	if conn.SendCertReq != "" {
		buf.WriteString(fmt.Sprintf("%s    send_certreq = %s\n", prefix, conn.SendCertReq))
	}
	if conn.SendCert != "" {
		buf.WriteString(fmt.Sprintf("%s    send_cert = %s\n", prefix, conn.SendCert))
	}

	// Pools
	if len(conn.Pools) > 0 {
		buf.WriteString(fmt.Sprintf("%s    pools = %s\n", prefix, strings.Join(conn.Pools, ", ")))
	}

	// Local authentication
	if conn.Local != nil {
		g.writeAuth(buf, "local", conn.Local, indent+1)
	}

	// Remote authentication
	if conn.Remote != nil {
		g.writeAuth(buf, "remote", conn.Remote, indent+1)
	}

	// Children (Child SAs)
	if len(conn.Children) > 0 {
		buf.WriteString(fmt.Sprintf("%s    children {\n", prefix))
		for childName, child := range conn.Children {
			g.writeChild(buf, childName, child, indent+2)
		}
		buf.WriteString(fmt.Sprintf("%s    }\n", prefix))
	}

	buf.WriteString(fmt.Sprintf("%s}\n", prefix))
}

// writeAuth writes an authentication configuration block
func (g *IPSecConfigGenerator) writeAuth(buf *bytes.Buffer, name string, auth *SwanctlAuth, indent int) {
	prefix := strings.Repeat("    ", indent)
	buf.WriteString(fmt.Sprintf("%s%s {\n", prefix, name))

	if auth.Auth != "" {
		buf.WriteString(fmt.Sprintf("%s    auth = %s\n", prefix, auth.Auth))
	}
	if auth.ID != "" {
		// DN identities (e.g., "O=Privycs, CN=name") must be quoted in swanctl.conf.
		// Without quotes, strongSwan parses the comma as a value separator and
		// truncates the identity. Detect DNs by the presence of key=value patterns.
		id := auth.ID
		if needsDNQuoting(id) {
			id = "\"" + id + "\""
		}
		buf.WriteString(fmt.Sprintf("%s    id = %s\n", prefix, id))
	}
	if auth.EAPType != "" {
		buf.WriteString(fmt.Sprintf("%s    eap_id = %s\n", prefix, auth.EAPType))
	}
	if len(auth.Certs) > 0 {
		buf.WriteString(fmt.Sprintf("%s    certs = %s\n", prefix, strings.Join(auth.Certs, ", ")))
	}
	if len(auth.CACerts) > 0 {
		buf.WriteString(fmt.Sprintf("%s    cacerts = %s\n", prefix, strings.Join(auth.CACerts, ", ")))
	}
	if len(auth.Pubkeys) > 0 {
		buf.WriteString(fmt.Sprintf("%s    pubkeys = %s\n", prefix, strings.Join(auth.Pubkeys, ", ")))
	}
	if len(auth.Groups) > 0 {
		buf.WriteString(fmt.Sprintf("%s    groups = %s\n", prefix, strings.Join(auth.Groups, ", ")))
	}
	buf.WriteString(fmt.Sprintf("%s}\n", prefix))
}

// needsDNQuoting returns true if the identity string looks like a Distinguished Name
// that contains commas (e.g., "O=Privycs, CN=name"). Such identities must be quoted
// in swanctl.conf to prevent strongSwan from treating the comma as a value separator.
func needsDNQuoting(id string) bool {
	// Already quoted
	if strings.HasPrefix(id, "\"") && strings.HasSuffix(id, "\"") {
		return false
	}
	// Email-style identities don't need quoting
	if strings.Contains(id, "@") {
		return false
	}
	// DN identities contain key=value pairs like CN=, O=, OU=, C=
	dnPrefixes := []string{"CN=", "O=", "OU=", "C=", "L=", "ST=", "DC="}
	hasKeyValue := false
	for _, prefix := range dnPrefixes {
		if strings.Contains(id, prefix) {
			hasKeyValue = true
			break
		}
	}
	// Only quote if it has DN key=value patterns AND contains commas
	return hasKeyValue && strings.Contains(id, ",")
}

// writeChild writes a child SA configuration block
func (g *IPSecConfigGenerator) writeChild(buf *bytes.Buffer, name string, child *SwanctlChild, indent int) {
	prefix := strings.Repeat("    ", indent)
	buf.WriteString(fmt.Sprintf("%s%s {\n", prefix, name))

	// Traffic selectors
	if len(child.LocalTS) > 0 {
		buf.WriteString(fmt.Sprintf("%s    local_ts = %s\n", prefix, strings.Join(child.LocalTS, ", ")))
	}
	if len(child.RemoteTS) > 0 {
		buf.WriteString(fmt.Sprintf("%s    remote_ts = %s\n", prefix, strings.Join(child.RemoteTS, ", ")))
	}

	// ESP proposals
	if len(child.ESPProposals) > 0 {
		buf.WriteString(fmt.Sprintf("%s    esp_proposals = %s\n", prefix, strings.Join(child.ESPProposals, ", ")))
	}

	// Lifetime
	if child.RekeyTime != "" {
		buf.WriteString(fmt.Sprintf("%s    rekey_time = %s\n", prefix, child.RekeyTime))
	}
	if child.LifeTime != "" {
		buf.WriteString(fmt.Sprintf("%s    life_time = %s\n", prefix, child.LifeTime))
	}

	// Mode
	if child.Mode != "" {
		buf.WriteString(fmt.Sprintf("%s    mode = %s\n", prefix, child.Mode))
	}

	// Actions
	if child.StartAction != "" {
		buf.WriteString(fmt.Sprintf("%s    start_action = %s\n", prefix, child.StartAction))
	}
	if child.CloseAction != "" {
		buf.WriteString(fmt.Sprintf("%s    close_action = %s\n", prefix, child.CloseAction))
	}
	if child.DPDAction != "" {
		buf.WriteString(fmt.Sprintf("%s    dpd_action = %s\n", prefix, child.DPDAction))
	}

	// Options
	if child.HostAccess {
		buf.WriteString(fmt.Sprintf("%s    hostaccess = yes\n", prefix))
	}
	if child.ReplayWindow > 0 {
		buf.WriteString(fmt.Sprintf("%s    replay_window = %d\n", prefix, child.ReplayWindow))
	}
	if child.Compress {
		buf.WriteString(fmt.Sprintf("%s    compress = yes\n", prefix))
	}

	// Marks
	if child.Mark != "" {
		buf.WriteString(fmt.Sprintf("%s    mark = %s\n", prefix, child.Mark))
	}
	if child.SetMark != "" {
		buf.WriteString(fmt.Sprintf("%s    set_mark = %s\n", prefix, child.SetMark))
	}
	if child.SetMarkIn != "" {
		buf.WriteString(fmt.Sprintf("%s    set_mark_in = %s\n", prefix, child.SetMarkIn))
	}
	if child.SetMarkOut != "" {
		buf.WriteString(fmt.Sprintf("%s    set_mark_out = %s\n", prefix, child.SetMarkOut))
	}
	if child.IfIDIn != "" {
		buf.WriteString(fmt.Sprintf("%s    if_id_in = %s\n", prefix, child.IfIDIn))
	}
	if child.IfIDOut != "" {
		buf.WriteString(fmt.Sprintf("%s    if_id_out = %s\n", prefix, child.IfIDOut))
	}

	// Updown script
	if child.Updown != "" {
		buf.WriteString(fmt.Sprintf("%s    updown = %s\n", prefix, child.Updown))
	}

	buf.WriteString(fmt.Sprintf("%s}\n", prefix))
}

// writeSecret writes a secret configuration block
func (g *IPSecConfigGenerator) writeSecret(buf *bytes.Buffer, index int, secret *SwanctlSecret, indent int) {
	prefix := strings.Repeat("    ", indent)

	// Generate unique name based on type and index
	secretName := secret.Name
	if secretName == "" {
		secretName = fmt.Sprintf("%s-%d", secret.Type, index)
	}
	buf.WriteString(fmt.Sprintf("%s%s {\n", prefix, secretName))

	if secret.ID != "" {
		buf.WriteString(fmt.Sprintf("%s    id = %s\n", prefix, secret.ID))
	}
	if secret.Secret != "" {
		// PPK secrets are written as raw hex (`0x...`) without quotes — that
		// is the strongSwan-canonical form for binary keying material.
		// Other secret types (PSK, EAP password) are textual and need quoting
		// so spaces and special characters survive the parser.
		if secret.Type == "ppk" && strings.HasPrefix(secret.Secret, "0x") {
			buf.WriteString(fmt.Sprintf("%s    secret = %s\n", prefix, secret.Secret))
		} else {
			buf.WriteString(fmt.Sprintf("%s    secret = \"%s\"\n", prefix, secret.Secret))
		}
	}
	if secret.File != "" {
		buf.WriteString(fmt.Sprintf("%s    file = %s\n", prefix, secret.File))
	}
	if len(secret.Owners) > 0 {
		for _, owner := range secret.Owners {
			buf.WriteString(fmt.Sprintf("%s    id = %s\n", prefix, owner))
		}
	}

	buf.WriteString(fmt.Sprintf("%s}\n", prefix))
}

// writePool writes a pool configuration block
func (g *IPSecConfigGenerator) writePool(buf *bytes.Buffer, name string, pool *SwanctlPool, indent int) {
	prefix := strings.Repeat("    ", indent)
	buf.WriteString(fmt.Sprintf("%s%s {\n", prefix, name))

	if pool.Addrs != "" {
		buf.WriteString(fmt.Sprintf("%s    addrs = %s\n", prefix, pool.Addrs))
	}
	if len(pool.DNS) > 0 {
		buf.WriteString(fmt.Sprintf("%s    dns = %s\n", prefix, strings.Join(pool.DNS, ", ")))
	}
	if len(pool.NBNS) > 0 {
		buf.WriteString(fmt.Sprintf("%s    nbns = %s\n", prefix, strings.Join(pool.NBNS, ", ")))
	}
	if pool.DHCPServer != "" {
		buf.WriteString(fmt.Sprintf("%s    dhcp = %s\n", prefix, pool.DHCPServer))
	}
	if pool.NetMask != "" {
		buf.WriteString(fmt.Sprintf("%s    netmask = %s\n", prefix, pool.NetMask))
	}
	if len(pool.Split) > 0 {
		buf.WriteString(fmt.Sprintf("%s    split = %s\n", prefix, strings.Join(pool.Split, ", ")))
	}
	// Attribute 25 = INTERNAL_DNS_DOMAIN (IANA standard)
	// Tells iOS/macOS system resolver which domains to resolve via VPN DNS.
	// Attribute 28674 = UNITY_DEF_DOMAIN (Cisco compat, single domain)
	// Attribute 28675 = UNITY_SPLIT_DNS (Cisco compat, comma-separated)
	if len(pool.DNSDomains) > 0 {
		domainList := strings.Join(pool.DNSDomains, ",")
		buf.WriteString(fmt.Sprintf("%s    25 = %s\n", prefix, domainList))
		buf.WriteString(fmt.Sprintf("%s    28674 = %s\n", prefix, pool.DNSDomains[0]))
		buf.WriteString(fmt.Sprintf("%s    28675 = %s\n", prefix, domainList))
	}

	buf.WriteString(fmt.Sprintf("%s}\n", prefix))
}

// ============================================================================
// FILE OPERATIONS
// ============================================================================

// WriteConfig writes the configuration to a file
func (g *IPSecConfigGenerator) WriteConfig(name string, config *SwanctlConfig) (string, error) {
	// Generate configuration content
	content, err := g.GenerateConfig(config)
	if err != nil {
		return "", fmt.Errorf("failed to generate config: %w", err)
	}

	// Ensure directory exists (using sudo for privileged paths)
	if err := mkdirWithSudo(g.configDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create config directory: %w", err)
	}

	// Sanitize filename
	safeName := sanitizeConfigName(name)
	configPath := filepath.Join(g.configDir, safeName+".conf")
	// A stopped interface keeps its config parked (.conf.off), so a config
	// change does not load it again; starting it activates the file.
	if g.configDir == SwanctlConfigDir && ipsecInterfaceStopped(name) {
		configPath = ipsecOffPath(name)
	}

	// Write file with secure permissions (using sudo for privileged paths)
	if err := writeFileWithSudo(configPath, []byte(content), 0600); err != nil {
		return "", fmt.Errorf("failed to write config file: %w", err)
	}

	return configPath, nil
}

// DeleteConfig removes a configuration file
func (g *IPSecConfigGenerator) DeleteConfig(name string) error {
	safeName := sanitizeConfigName(name)
	configPath := filepath.Join(g.configDir, safeName+".conf")

	cmd := execCommand("rm", "-f", configPath, configPath+".off")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to delete config file: %v - %s", err, string(output))
	}

	return nil
}

// ConfigExists checks if a configuration file exists
func (g *IPSecConfigGenerator) ConfigExists(name string) bool {
	safeName := sanitizeConfigName(name)
	configPath := filepath.Join(g.configDir, safeName+".conf")

	return fileExists(configPath) || fileExists(configPath+".off")
}

// ListConfigs returns all configuration file names in the config directory
func (g *IPSecConfigGenerator) ListConfigs() ([]string, error) {
	entries, err := os.ReadDir(g.configDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to read config directory: %w", err)
	}

	var configs []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		// A stopped interface (.conf.off) still exists.
		if name, ok := strings.CutSuffix(entry.Name(), ".conf"); ok {
			configs = append(configs, name)
		} else if name, ok := strings.CutSuffix(entry.Name(), ipsecOffSuffix); ok && !fileExists(filepath.Join(g.configDir, name+".conf")) {
			configs = append(configs, name)
		}
	}

	return configs, nil
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// sanitizeConfigName removes unsafe characters from config names
func sanitizeConfigName(name string) string {
	// Replace unsafe characters with underscores
	safe := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, name)

	// Ensure it doesn't start with a dash
	if strings.HasPrefix(safe, "-") {
		safe = "_" + safe[1:]
	}

	return safe
}

// ValidateConfig validates a configuration before writing
func (g *IPSecConfigGenerator) ValidateConfig(config *SwanctlConfig) error {
	if config == nil {
		return fmt.Errorf("config is nil")
	}

	// Validate connections
	for name, conn := range config.Connections {
		if name == "" {
			return fmt.Errorf("connection name is empty")
		}
		if conn == nil {
			return fmt.Errorf("connection %s is nil", name)
		}

		// Validate authentication
		if conn.Local == nil || conn.Local.Auth == "" {
			return fmt.Errorf("connection %s: local authentication is required", name)
		}

		// Validate children
		if len(conn.Children) == 0 {
			return fmt.Errorf("connection %s: at least one child SA is required", name)
		}

		for childName, child := range conn.Children {
			if childName == "" {
				return fmt.Errorf("connection %s: child SA name is empty", name)
			}
			if child == nil {
				return fmt.Errorf("connection %s: child SA %s is nil", name, childName)
			}
		}
	}

	return nil
}

// ============================================================================
// TEMPLATE-BASED GENERATION (Alternative Method)
// ============================================================================

const swanctlTemplate = `# Auto-generated swanctl configuration
# Do not edit manually - managed by Privycs
# Generated: {{.Timestamp}}

{{if .Authorities}}
authorities {
{{range $name, $auth := .Authorities}}
    {{$name}} {
        {{if $auth.CACert}}cacert = {{$auth.CACert}}{{end}}
        {{if $auth.File}}file = {{$auth.File}}{{end}}
        {{if $auth.CRLURIs}}crl_uris = {{join $auth.CRLURIs ", "}}{{end}}
    }
{{end}}
}
{{end}}

connections {
{{range $name, $conn := .Connections}}
    {{$name}} {
        {{if $conn.Version}}version = {{$conn.Version}}{{end}}
        {{if $conn.LocalAddrs}}local_addrs = {{join $conn.LocalAddrs ", "}}{{end}}
        {{if $conn.RemoteAddrs}}remote_addrs = {{join $conn.RemoteAddrs ", "}}{{end}}
        {{if $conn.Proposals}}proposals = {{join $conn.Proposals ", "}}{{end}}
        {{if $conn.RekeyTime}}rekey_time = {{$conn.RekeyTime}}{{end}}
        {{if $conn.DPDDelay}}dpd_delay = {{$conn.DPDDelay}}{{end}}
        {{if $conn.Pools}}pools = {{join $conn.Pools ", "}}{{end}}

        {{if $conn.Local}}
        local {
            auth = {{$conn.Local.Auth}}
            {{if $conn.Local.ID}}id = {{$conn.Local.ID}}{{end}}
            {{if $conn.Local.Certs}}certs = {{join $conn.Local.Certs ", "}}{{end}}
            {{if $conn.Local.CACerts}}cacerts = {{join $conn.Local.CACerts ", "}}{{end}}
        }
        {{end}}

        {{if $conn.Remote}}
        remote {
            auth = {{$conn.Remote.Auth}}
            {{if $conn.Remote.ID}}id = {{$conn.Remote.ID}}{{end}}
            {{if $conn.Remote.CACerts}}cacerts = {{join $conn.Remote.CACerts ", "}}{{end}}
        }
        {{end}}

        children {
            {{range $childName, $child := $conn.Children}}
            {{$childName}} {
                {{if $child.LocalTS}}local_ts = {{join $child.LocalTS ", "}}{{end}}
                {{if $child.RemoteTS}}remote_ts = {{join $child.RemoteTS ", "}}{{end}}
                {{if $child.ESPProposals}}esp_proposals = {{join $child.ESPProposals ", "}}{{end}}
                {{if $child.StartAction}}start_action = {{$child.StartAction}}{{end}}
                {{if $child.CloseAction}}close_action = {{$child.CloseAction}}{{end}}
                {{if $child.DPDAction}}dpd_action = {{$child.DPDAction}}{{end}}
                {{if $child.Mode}}mode = {{$child.Mode}}{{end}}
            }
            {{end}}
        }
    }
{{end}}
}

{{if .Secrets}}
secrets {
{{range $i, $secret := .Secrets}}
    {{$secret.Type}}-{{$i}} {
        {{if $secret.ID}}id = {{$secret.ID}}{{end}}
        {{if $secret.Secret}}secret = "{{$secret.Secret}}"{{end}}
    }
{{end}}
}
{{end}}

{{if .Pools}}
pools {
{{range $name, $pool := .Pools}}
    {{$name}} {
        {{if $pool.Addrs}}addrs = {{$pool.Addrs}}{{end}}
        {{if $pool.DNS}}dns = {{join $pool.DNS ", "}}{{end}}
    }
{{end}}
}
{{end}}
`

// GenerateConfigTemplate generates configuration using Go templates
func (g *IPSecConfigGenerator) GenerateConfigTemplate(config *SwanctlConfig) (string, error) {
	funcMap := template.FuncMap{
		"join": strings.Join,
	}

	tmpl, err := template.New("swanctl").Funcs(funcMap).Parse(swanctlTemplate)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, config); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

// ============================================================================
// CONFIGURATION BUILDERS (Convenience Functions)
// ============================================================================

// BuildRoadwarriorConfig builds a configuration for a roadwarrior (remote access) VPN
func BuildRoadwarriorConfig(name string, localID string, pool string, dns []string, authMethod string) *SwanctlConfig {
	config := &SwanctlConfig{
		Connections: map[string]*SwanctlConnection{
			name: {
				Version:     2,
				LocalAddrs:  []string{"%any"},
				RemoteAddrs: []string{"%any"},
				Proposals:   strings.Split(DefaultIKEProposals, ","),
				RekeyTime:   DefaultIKELifetime,
				DPDDelay:    DefaultDPDDelay,
				DPDTimeout:  DefaultDPDTimeout,
				Pools:       []string{pool},
				Local: &SwanctlAuth{
					Auth: authMethod,
					ID:   localID,
				},
				Remote: &SwanctlAuth{
					Auth: authMethod,
				},
				Children: map[string]*SwanctlChild{
					name + "-child": {
						LocalTS:      []string{"0.0.0.0/0", "::/0"},
						RemoteTS:     []string{"dynamic"},
						ESPProposals: strings.Split(DefaultESPProposals, ","),
						StartAction:  "trap",
						CloseAction:  "restart",
						DPDAction:    "restart",
						Mode:         "tunnel",
					},
				},
			},
		},
		Pools: map[string]*SwanctlPool{
			pool: {
				Addrs: "10.10.10.0/24",
				DNS:   dns,
			},
		},
	}

	return config
}

// BuildSiteToSiteConfig builds a configuration for a site-to-site VPN
func BuildSiteToSiteConfig(name string, localID string, remoteID string, localAddrs []string, remoteAddrs []string, localTS []string, remoteTS []string, authMethod string) *SwanctlConfig {
	config := &SwanctlConfig{
		Connections: map[string]*SwanctlConnection{
			name: {
				Version:     2,
				LocalAddrs:  localAddrs,
				RemoteAddrs: remoteAddrs,
				Proposals:   strings.Split(DefaultIKEProposals, ","),
				RekeyTime:   DefaultIKELifetime,
				DPDDelay:    DefaultDPDDelay,
				DPDTimeout:  DefaultDPDTimeout,
				Local: &SwanctlAuth{
					Auth: authMethod,
					ID:   localID,
				},
				Remote: &SwanctlAuth{
					Auth: authMethod,
					ID:   remoteID,
				},
				Children: map[string]*SwanctlChild{
					name + "-child": {
						LocalTS:      localTS,
						RemoteTS:     remoteTS,
						ESPProposals: strings.Split(DefaultESPProposals, ","),
						StartAction:  "start",
						CloseAction:  "restart",
						DPDAction:    "restart",
						Mode:         "tunnel",
					},
				},
			},
		},
	}

	return config
}

// BuildOverlayExitConfig builds a configuration for an overlay exit tunnel
func BuildOverlayExitConfig(name string, serverHostname string, serverPort int, localID string, remoteID string, authMethod string, psk string) *SwanctlConfig {
	config := &SwanctlConfig{
		Connections: map[string]*SwanctlConnection{
			name: {
				Version:     2,
				LocalAddrs:  []string{"%any"},
				RemoteAddrs: []string{serverHostname},
				RemotePort:  serverPort,
				Proposals:   strings.Split(DefaultIKEProposals, ","),
				RekeyTime:   DefaultIKELifetime,
				DPDDelay:    DefaultDPDDelay,
				DPDTimeout:  DefaultDPDTimeout,
				Local: &SwanctlAuth{
					Auth: authMethod,
					ID:   localID,
				},
				Remote: &SwanctlAuth{
					Auth: authMethod,
					ID:   remoteID,
				},
				Children: map[string]*SwanctlChild{
					name + "-child": {
						LocalTS:      []string{"0.0.0.0/0"},
						RemoteTS:     []string{"0.0.0.0/0"},
						ESPProposals: strings.Split(DefaultESPProposals, ","),
						StartAction:  "start",
						CloseAction:  "restart",
						DPDAction:    "restart",
						Mode:         "tunnel",
					},
				},
			},
		},
	}

	// Add PSK secret if provided
	if psk != "" && authMethod == "psk" {
		config.Secrets = []*SwanctlSecret{
			{
				Type:   "ike",
				ID:     localID,
				Secret: psk,
			},
		}
	}

	return config
}

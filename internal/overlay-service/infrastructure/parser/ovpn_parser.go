package parser

import (
	"bufio"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// OVPNConfig represents a parsed .ovpn configuration file
type OVPNConfig struct {
	// Connection Settings
	Remote     []RemoteServer // Can have multiple remotes
	Port       int
	Protocol   string // udp, tcp, udp6, tcp6
	DeviceType string // tun or tap

	// Certificates (PEM encoded, extracted from inline blocks)
	CACertificate     string
	ClientCertificate string
	ClientKey         string

	// TLS Security
	TLSAuthKey       string
	TLSAuthDirection *int // 0 or 1
	TLSCryptKey      string

	// Encryption
	Cipher    string
	Auth      string
	TLSCipher string

	// Authentication
	AuthUserPass bool // If auth-user-pass directive exists

	// Connection Options
	ResolveRetry       string
	Nobind             bool
	PersistKey         bool
	PersistTun         bool
	RemoteCertTLS      string
	VerifyX509Name     string
	VerifyX509NameType string
	Keepalive          *KeepaliveConfig
	CompLZO            bool
	Compress           string

	// Additional options (raw lines)
	ExtraOptions []string

	// Parsing metadata
	FileName    string
	ParseErrors []string
	Warnings    []string
}

// RemoteServer represents a remote server configuration
type RemoteServer struct {
	Hostname string
	Port     int
	Protocol string // Optional, overrides global
}

// KeepaliveConfig represents keepalive settings
type KeepaliveConfig struct {
	Interval int
	Timeout  int
}

// Parser handles .ovpn file parsing
type Parser struct {
	strictMode bool
}

// NewParser creates a new .ovpn parser
func NewParser() *Parser {
	return &Parser{
		strictMode: false,
	}
}

// NewStrictParser creates a parser that fails on unknown directives
func NewStrictParser() *Parser {
	return &Parser{
		strictMode: true,
	}
}

// Parse parses an .ovpn configuration from string content
func (p *Parser) Parse(content string) (*OVPNConfig, error) {
	config := &OVPNConfig{
		Remote:       make([]RemoteServer, 0),
		ExtraOptions: make([]string, 0),
		ParseErrors:  make([]string, 0),
		Warnings:     make([]string, 0),
		// Defaults
		Port:       1194,
		Protocol:   "udp",
		DeviceType: "tun",
	}

	// Extract inline blocks first
	content = p.extractInlineBlocks(content, config)

	// Parse remaining lines
	scanner := bufio.NewScanner(strings.NewReader(content))
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}

		if err := p.parseLine(line, config); err != nil {
			config.ParseErrors = append(config.ParseErrors, fmt.Sprintf("line %d: %v", lineNum, err))
			if p.strictMode {
				return nil, fmt.Errorf("parse error at line %d: %w", lineNum, err)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	// Validate required fields
	if err := p.validate(config); err != nil {
		return nil, err
	}

	return config, nil
}

// extractInlineBlocks extracts <ca>, <cert>, <key>, <tls-auth>, <tls-crypt> blocks
func (p *Parser) extractInlineBlocks(content string, config *OVPNConfig) string {
	// Extract CA certificate
	content = p.extractBlock(content, "ca", &config.CACertificate)

	// Extract client certificate
	content = p.extractBlock(content, "cert", &config.ClientCertificate)

	// Extract client key
	content = p.extractBlock(content, "key", &config.ClientKey)

	// Extract TLS auth key
	content = p.extractBlock(content, "tls-auth", &config.TLSAuthKey)

	// Extract TLS crypt key
	content = p.extractBlock(content, "tls-crypt", &config.TLSCryptKey)

	return content
}

// extractBlock extracts an inline block like <ca>...</ca>
func (p *Parser) extractBlock(content, blockName string, target *string) string {
	startTag := fmt.Sprintf("<%s>", blockName)
	endTag := fmt.Sprintf("</%s>", blockName)

	startIdx := strings.Index(content, startTag)
	if startIdx == -1 {
		return content
	}

	endIdx := strings.Index(content, endTag)
	if endIdx == -1 {
		return content
	}

	// Extract the block content
	blockContent := content[startIdx+len(startTag) : endIdx]
	*target = strings.TrimSpace(blockContent)

	// Remove the block from content
	return content[:startIdx] + content[endIdx+len(endTag):]
}

// parseLine parses a single configuration line
func (p *Parser) parseLine(line string, config *OVPNConfig) error {
	parts := strings.Fields(line)
	if len(parts) == 0 {
		return nil
	}

	directive := strings.ToLower(parts[0])
	args := parts[1:]

	switch directive {
	case "remote":
		return p.parseRemote(args, config)
	case "port":
		return p.parsePort(args, config)
	case "proto":
		return p.parseProto(args, config)
	case "dev":
		return p.parseDev(args, config)
	case "dev-type":
		return p.parseDevType(args, config)
	case "cipher":
		return p.parseCipher(args, config)
	case "auth":
		return p.parseAuth(args, config)
	case "tls-cipher":
		return p.parseTLSCipher(args, config)
	case "tls-auth":
		return p.parseTLSAuth(args, config)
	case "tls-crypt":
		config.TLSCryptKey = strings.Join(args, " ")
	case "key-direction":
		return p.parseKeyDirection(args, config)
	case "auth-user-pass":
		config.AuthUserPass = true
	case "resolv-retry":
		if len(args) > 0 {
			config.ResolveRetry = args[0]
		}
	case "nobind":
		config.Nobind = true
	case "persist-key":
		config.PersistKey = true
	case "persist-tun":
		config.PersistTun = true
	case "remote-cert-tls":
		if len(args) > 0 {
			config.RemoteCertTLS = args[0]
		}
	case "verify-x509-name":
		return p.parseVerifyX509Name(args, config)
	case "keepalive":
		return p.parseKeepalive(args, config)
	case "comp-lzo":
		config.CompLZO = true
	case "compress":
		if len(args) > 0 {
			config.Compress = args[0]
		} else {
			config.Compress = "lz4-v2"
		}
	case "ca", "cert", "key":
		// File references - we prefer inline blocks
		if len(args) > 0 {
			config.Warnings = append(config.Warnings,
				fmt.Sprintf("external file reference '%s %s' - inline blocks preferred", directive, args[0]))
		}
	case "client", "pull", "tls-client", "remote-random", "mute-replay-warnings",
		"verb", "mute", "fast-io", "sndbuf", "rcvbuf", "explicit-exit-notify",
		"ping", "ping-restart", "ping-exit", "connect-retry", "connect-timeout",
		"server-poll-timeout", "reneg-sec", "hand-window", "tran-window",
		"script-security", "up", "down", "route-up", "route-pre-down",
		"redirect-gateway", "route", "route-nopull", "allow-pull-fqdn",
		"dhcp-option", "block-outside-dns", "ignore-unknown-option",
		"setenv", "tun-mtu", "mssfix", "fragment", "link-mtu":
		// Known directives - store as extra options
		config.ExtraOptions = append(config.ExtraOptions, line)
	default:
		// Unknown directive
		config.Warnings = append(config.Warnings, fmt.Sprintf("unknown directive: %s", directive))
		config.ExtraOptions = append(config.ExtraOptions, line)
	}

	return nil
}

// parseRemote parses: remote hostname [port] [proto]
func (p *Parser) parseRemote(args []string, config *OVPNConfig) error {
	if len(args) < 1 {
		return fmt.Errorf("remote requires hostname")
	}

	remote := RemoteServer{
		Hostname: args[0],
		Port:     config.Port, // Default to global port
	}

	if len(args) >= 2 {
		port, err := strconv.Atoi(args[1])
		if err == nil {
			remote.Port = port
		} else {
			// Might be protocol
			remote.Protocol = args[1]
		}
	}

	if len(args) >= 3 {
		remote.Protocol = args[2]
	}

	config.Remote = append(config.Remote, remote)
	return nil
}

// parsePort parses: port number
func (p *Parser) parsePort(args []string, config *OVPNConfig) error {
	if len(args) < 1 {
		return fmt.Errorf("port requires a number")
	}
	port, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid port: %w", err)
	}
	if port <= 0 || port > 65535 {
		return fmt.Errorf("port out of range: %d", port)
	}
	config.Port = port
	return nil
}

// parseProto parses: proto udp|tcp|udp6|tcp6
func (p *Parser) parseProto(args []string, config *OVPNConfig) error {
	if len(args) < 1 {
		return fmt.Errorf("proto requires a value")
	}
	proto := strings.ToLower(args[0])
	validProtos := map[string]bool{"udp": true, "tcp": true, "udp6": true, "tcp6": true, "tcp-client": true, "udp4": true, "tcp4": true}
	if !validProtos[proto] {
		return fmt.Errorf("invalid protocol: %s", proto)
	}
	// Normalize
	switch proto {
	case "tcp-client", "tcp4":
		proto = "tcp"
	case "udp4":
		proto = "udp"
	}
	config.Protocol = proto
	return nil
}

// parseDev parses: dev tunX|tapX
func (p *Parser) parseDev(args []string, config *OVPNConfig) error {
	if len(args) < 1 {
		return fmt.Errorf("dev requires a value")
	}
	dev := strings.ToLower(args[0])
	if strings.HasPrefix(dev, "tun") {
		config.DeviceType = "tun"
	} else if strings.HasPrefix(dev, "tap") {
		config.DeviceType = "tap"
	}
	return nil
}

// parseDevType parses: dev-type tun|tap
func (p *Parser) parseDevType(args []string, config *OVPNConfig) error {
	if len(args) < 1 {
		return fmt.Errorf("dev-type requires a value")
	}
	devType := strings.ToLower(args[0])
	if devType != "tun" && devType != "tap" {
		return fmt.Errorf("invalid dev-type: %s", devType)
	}
	config.DeviceType = devType
	return nil
}

// parseCipher parses: cipher AES-256-GCM
func (p *Parser) parseCipher(args []string, config *OVPNConfig) error {
	if len(args) < 1 {
		return fmt.Errorf("cipher requires a value")
	}
	config.Cipher = strings.ToUpper(args[0])
	return nil
}

// parseAuth parses: auth SHA512
func (p *Parser) parseAuth(args []string, config *OVPNConfig) error {
	if len(args) < 1 {
		return fmt.Errorf("auth requires a value")
	}
	config.Auth = strings.ToUpper(args[0])
	return nil
}

// parseTLSCipher parses: tls-cipher ...
func (p *Parser) parseTLSCipher(args []string, config *OVPNConfig) error {
	if len(args) < 1 {
		return nil
	}
	config.TLSCipher = strings.Join(args, " ")
	return nil
}

// parseTLSAuth parses: tls-auth [file] [direction]
func (p *Parser) parseTLSAuth(args []string, config *OVPNConfig) error {
	// If inline block was already parsed, just get direction
	for _, arg := range args {
		if dir, err := strconv.Atoi(arg); err == nil {
			if dir == 0 || dir == 1 {
				config.TLSAuthDirection = &dir
				return nil
			}
		}
	}
	return nil
}

// parseKeyDirection parses: key-direction 0|1
func (p *Parser) parseKeyDirection(args []string, config *OVPNConfig) error {
	if len(args) < 1 {
		return nil
	}
	dir, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid key-direction: %w", err)
	}
	if dir != 0 && dir != 1 {
		return fmt.Errorf("key-direction must be 0 or 1")
	}
	config.TLSAuthDirection = &dir
	return nil
}

// parseVerifyX509Name parses: verify-x509-name name [type]
func (p *Parser) parseVerifyX509Name(args []string, config *OVPNConfig) error {
	if len(args) < 1 {
		return fmt.Errorf("verify-x509-name requires a name")
	}
	config.VerifyX509Name = args[0]
	if len(args) >= 2 {
		config.VerifyX509NameType = args[1]
	}
	return nil
}

// parseKeepalive parses: keepalive interval timeout
func (p *Parser) parseKeepalive(args []string, config *OVPNConfig) error {
	if len(args) < 2 {
		return fmt.Errorf("keepalive requires interval and timeout")
	}
	interval, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid keepalive interval: %w", err)
	}
	timeout, err := strconv.Atoi(args[1])
	if err != nil {
		return fmt.Errorf("invalid keepalive timeout: %w", err)
	}
	config.Keepalive = &KeepaliveConfig{
		Interval: interval,
		Timeout:  timeout,
	}
	return nil
}

// validate checks that required fields are present
func (p *Parser) validate(config *OVPNConfig) error {
	if len(config.Remote) == 0 {
		return fmt.Errorf("no remote server defined")
	}
	if config.CACertificate == "" {
		return fmt.Errorf("CA certificate required (inline <ca> block)")
	}
	return nil
}

// GetPrimaryRemote returns the first/primary remote server
func (c *OVPNConfig) GetPrimaryRemote() *RemoteServer {
	if len(c.Remote) == 0 {
		return nil
	}
	return &c.Remote[0]
}

// GetEffectivePort returns the port to use (from remote or global)
func (c *OVPNConfig) GetEffectivePort() int {
	if primary := c.GetPrimaryRemote(); primary != nil && primary.Port > 0 {
		return primary.Port
	}
	return c.Port
}

// GetEffectiveProtocol returns the protocol to use (from remote or global)
func (c *OVPNConfig) GetEffectiveProtocol() string {
	if primary := c.GetPrimaryRemote(); primary != nil && primary.Protocol != "" {
		return primary.Protocol
	}
	return c.Protocol
}

// HasCertificateAuth checks if certificate authentication is available
func (c *OVPNConfig) HasCertificateAuth() bool {
	return c.ClientCertificate != "" && c.ClientKey != ""
}

// HasUserPassAuth checks if user/pass authentication is required
func (c *OVPNConfig) HasUserPassAuth() bool {
	return c.AuthUserPass
}

// GetAuthType returns the detected authentication type
func (c *OVPNConfig) GetAuthType() string {
	hasCert := c.HasCertificateAuth()
	hasUserPass := c.HasUserPassAuth()

	switch {
	case hasCert && hasUserPass:
		return "certificate_userpass"
	case hasCert:
		return "certificate"
	case hasUserPass:
		return "userpass"
	default:
		return "certificate" // Assume certificate if nothing specified
	}
}

// HasTLSSecurity checks if TLS auth or crypt is configured
func (c *OVPNConfig) HasTLSSecurity() bool {
	return c.TLSAuthKey != "" || c.TLSCryptKey != ""
}

// UsesTLSCrypt checks if TLS-Crypt is used (vs TLS-Auth)
func (c *OVPNConfig) UsesTLSCrypt() bool {
	return c.TLSCryptKey != ""
}

// hostnameGeoPattern extracts country-city from hostnames
// Matches: at-vie-xxx, de-fra-xxx, ch-zur.xxx
var hostnameGeoPattern = regexp.MustCompile(`(?i)^([a-z]{2})[-_]([a-z]{3,})[-_.]`)

// ExtractGeoFromHostname attempts to extract geo info from hostname
func ExtractGeoFromHostname(hostname string) (countryCode, city string) {
	// Try pattern like: at-vie-ovpn-001.mullvad.net or de-fra-wg-001.mullvad.net
	matches := hostnameGeoPattern.FindStringSubmatch(hostname)
	if len(matches) >= 3 {
		countryCode = strings.ToUpper(matches[1])
		city = cases.Title(language.Und, cases.NoLower).String(strings.ToLower(matches[2]))
	}
	return
}

// filenameGeoPattern extracts geo from filenames like "AT-Vienna.ovpn" or "AT.ovpn"
// Matches: XX-City or XX_City or just XX
var filenameGeoPattern = regexp.MustCompile(`^([A-Z]{2})(?:[-_\s]([A-Za-z]+))?$`)

// ExtractGeoFromFilename attempts to extract geo info from filename
func ExtractGeoFromFilename(filename string) (countryCode, city string) {
	// Remove extension
	name := strings.TrimSuffix(filename, ".ovpn")
	name = strings.TrimSuffix(name, ".conf")

	matches := filenameGeoPattern.FindStringSubmatch(name)
	if len(matches) >= 2 && matches[1] != "" {
		countryCode = strings.ToUpper(matches[1])
		if len(matches) >= 3 && matches[2] != "" {
			// Filter out common non-city parts
			cityCandidate := matches[2]
			excludeWords := map[string]bool{
				"ovpn": true, "openvpn": true, "vpn": true, "tcp": true, "udp": true,
				"server": true, "client": true, "config": true,
			}
			if !excludeWords[strings.ToLower(cityCandidate)] {
				city = cases.Title(language.Und, cases.NoLower).String(strings.ToLower(cityCandidate))
			}
		}
	}
	return
}

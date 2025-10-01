package advanced

import (
	"sync"
	"time"
)

// KillSwitch provides network kill switch functionality for VPN connections
type KillSwitch struct {
	enabled        bool
	vpnInterface   string
	mode           string // strict, relaxed, custom
	allowedSubnets []string
	blockedSubnets []string
	allowedPorts   []int
	blockedPorts   []int
	dnsServers     []string
	rules          []FirewallRule
	backupRules    []FirewallRule
	mutex          sync.RWMutex
	monitoring     bool
	leakProtection bool
}

// FirewallRule represents an iptables/nftables rule
type FirewallRule struct {
	Table    string `json:"table"`
	Chain    string `json:"chain"`
	Rule     string `json:"rule"`
	Priority int    `json:"priority"`
	Type     string `json:"type"` // block, allow, nat, mangle
	Enabled  bool   `json:"enabled"`
}

// KillSwitchConfig represents kill switch configuration
type KillSwitchConfig struct {
	Mode              string   `json:"mode"`
	VPNInterface      string   `json:"vpn_interface"`
	AllowLAN          bool     `json:"allow_lan"`
	AllowLoopback     bool     `json:"allow_loopback"`
	AllowedSubnets    []string `json:"allowed_subnets"`
	BlockedSubnets    []string `json:"blocked_subnets"`
	AllowedPorts      []int    `json:"allowed_ports"`
	BlockedPorts      []int    `json:"blocked_ports"`
	DNSServers        []string `json:"dns_servers"`
	LeakProtection    bool     `json:"leak_protection"`
	IPv6Protection    bool     `json:"ipv6_protection"`
	DNSLeakProtection bool     `json:"dns_leak_protection"`
	WebRTCProtection  bool     `json:"webrtc_protection"`
	AutoReconnect     bool     `json:"auto_reconnect"`
	ReconnectInterval int      `json:"reconnect_interval"`
}

// LeakTest represents results of a leak test
type LeakTest struct {
	Timestamp    time.Time     `json:"timestamp"`
	DNSLeak      bool          `json:"dns_leak"`
	IPv4Leak     bool          `json:"ipv4_leak"`
	IPv6Leak     bool          `json:"ipv6_leak"`
	WebRTCLeak   bool          `json:"webrtc_leak"`
	TorrentLeak  bool          `json:"torrent_leak"`
	LeakedIPs    []string      `json:"leaked_ips"`
	LeakedDNS    []string      `json:"leaked_dns"`
	TestDuration time.Duration `json:"test_duration"`
	Passed       bool          `json:"passed"`
}

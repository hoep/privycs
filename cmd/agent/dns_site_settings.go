package main

import (
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// SITE DNS SETTINGS -> dnsmasq (v0.9.6.1)
// ============================================================================
//
// dnsmasq answers the VPN clients and resolves everything external, so the
// site DNS form's upstream servers, cache and DNSSEC settings belong in its
// base config (00-privycs-base.conf). Until v0.9.6.1 the gateway sent them in
// dns_config_sync but nothing read them: the base config always used the
// discovered upstreams, cache-size=1000 and no DNSSEC.
//
// The settings of the last sync are remembered so the repair path
// (ensureDnsmasqBaseConfig) and a fresh install render the same config
// instead of falling back to the defaults.

// dnsmasqSiteSettings is the dnsmasq part of a site's DNS configuration.
type dnsmasqSiteSettings struct {
	Upstreams    []string // configured upstreams; empty = automatic
	CacheEnabled bool
	CacheSize    int
	CacheMaxTTL  int    // seconds; 0 = dnsmasq default
	DNSSEC       bool   // validate answers
	TrustAnchors string // conf-file with the DNSSEC trust anchors
}

// dnsSyncHostApplyEnabled gates every host change of a DNS config sync
// (handleDNSConfigSync) and of applyDnsmasqSiteSettings. Off in tests, so a
// test can never rewrite or restart the DNS services of the machine it runs on.
var dnsSyncHostApplyEnabled = !testing.Testing()

// dnsmasqPresent is the presence check used here; a seam for tests.
var dnsmasqPresent = isDnsmasqPresent

// defaultDnsmasqCacheSize is the cache size of the base config before the
// site settings were applied, and the default when none were synced yet.
const defaultDnsmasqCacheSize = 1000

var (
	siteDNSSettingsMu sync.RWMutex
	siteDNSSettings   *dnsmasqSiteSettings
)

func rememberedDnsmasqSettings() *dnsmasqSiteSettings {
	siteDNSSettingsMu.RLock()
	defer siteDNSSettingsMu.RUnlock()
	if siteDNSSettings == nil {
		return nil
	}
	s := *siteDNSSettings
	return &s
}

func rememberDnsmasqSettings(s dnsmasqSiteSettings) {
	siteDNSSettingsMu.Lock()
	defer siteDNSSettingsMu.Unlock()
	siteDNSSettings = &s
}

// configuredUpstreams keeps the valid IP entries of the synced list.
func configuredUpstreams(list []string) []string {
	out := make([]string, 0, len(list))
	for _, s := range list {
		s = strings.TrimSpace(s)
		if net.ParseIP(s) != nil {
			out = append(out, s)
		}
	}
	return out
}

// dnsmasqSettingsFromConfig maps a synced site DNS config onto dnsmasq.
// DNSSEC is only kept when this dnsmasq can validate; the returned warning
// explains why it was dropped.
func dnsmasqSettingsFromConfig(cfg *CoreDNSConfig, dnssecSupport func() (string, error)) (dnsmasqSiteSettings, string) {
	s := dnsmasqSiteSettings{
		Upstreams:    configuredUpstreams(cfg.UpstreamServers),
		CacheEnabled: cfg.CacheEnabled,
		CacheSize:    cfg.CacheMaxSize,
		CacheMaxTTL:  cfg.CacheTTLSeconds,
	}
	if s.CacheSize <= 0 {
		s.CacheSize = defaultDnsmasqCacheSize
	}
	if !cfg.DNSSECEnabled {
		return s, ""
	}
	anchors, err := dnssecSupport()
	if err != nil {
		return s, fmt.Sprintf("DNSSEC validation not enabled: %v", err)
	}
	s.DNSSEC = true
	s.TrustAnchors = anchors
	return s, ""
}

// dnsmasqTrustAnchorPaths are the distribution locations of the trust anchor
// file (Debian/Ubuntu ship it with dnsmasq-base, others with dnsmasq).
var dnsmasqTrustAnchorPaths = []string{
	"/usr/share/dnsmasq-base/trust-anchors.conf",
	"/usr/share/dnsmasq/trust-anchors.conf",
}

// dnsmasqDNSSECSupport reports the trust anchor file when the installed
// dnsmasq was built with DNSSEC, or why it cannot validate.
func dnsmasqDNSSECSupport() (string, error) {
	out, err := execCommand("dnsmasq", "--version").Output() // #nosec G204 -- static args
	if err != nil {
		return "", fmt.Errorf("dnsmasq is not installed")
	}
	if !dnsmasqBuiltWithDNSSEC(string(out)) {
		return "", fmt.Errorf("dnsmasq on this site was built without DNSSEC")
	}
	for _, p := range dnsmasqTrustAnchorPaths {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("no DNSSEC trust anchor file found (%s)", strings.Join(dnsmasqTrustAnchorPaths, ", "))
}

// dnsmasqBuiltWithDNSSEC reads the "Compile time options" of dnsmasq
// --version: "DNSSEC" when built with it, "no-DNSSEC" otherwise.
func dnsmasqBuiltWithDNSSEC(version string) bool {
	for _, f := range strings.Fields(version) {
		if f == "DNSSEC" {
			return true
		}
	}
	return false
}

// applyDnsmasqSiteSettings writes the base config for the synced settings and
// restarts dnsmasq when it changed. The new config is checked with
// `dnsmasq --test` first; a failing check restores the previous file, so a bad
// setting can never leave the site without DNS.
func (w *WebSocketAgent) applyDnsmasqSiteSettings(s dnsmasqSiteSettings) error {
	rememberDnsmasqSettings(s)
	if !dnsSyncHostApplyEnabled || !dnsmasqPresent() {
		return nil
	}
	upstreams := w.resolveDnsmasqUpstreams()
	want := buildDnsmasqBaseConfigWith(upstreams, s)
	previous, readErr := readFileWithSudo(dnsmasqBaseConfigPath)
	if readErr == nil && string(previous) == want {
		return nil
	}
	if err := writeFileWithSudo(dnsmasqBaseConfigPath, []byte(want), 0644); err != nil {
		return fmt.Errorf("failed to write dnsmasq base config: %v", err)
	}
	// --conf-file: a plain --test only reads /etc/dnsmasq.conf, which on
	// Debian does not include /etc/dnsmasq.d (the init script adds it), so it
	// would report OK without ever reading this file.
	if out, err := execCommand("dnsmasq", "--test", "--conf-file="+dnsmasqBaseConfigPath).CombinedOutput(); err != nil { // #nosec G204 -- constant path
		if readErr == nil {
			_ = writeFileWithSudo(dnsmasqBaseConfigPath, previous, 0644)
		}
		return fmt.Errorf("dnsmasq rejected the DNS settings, previous config kept: %s", strings.TrimSpace(string(out)))
	}
	if out, err := restartDnsmasqTwice(); err != nil {
		// dnsmasq does not come up with the new config: put the previous one
		// back and start it, so the site keeps its DNS.
		if readErr == nil {
			_ = writeFileWithSudo(dnsmasqBaseConfigPath, previous, 0644)
			if _, rerr := dnsmasqService("restart"); rerr != nil {
				logger.Error("dnsmasq did not start with the previous base config either: %v", rerr)
			}
		}
		return fmt.Errorf("dnsmasq did not start with the DNS settings, previous config restored: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	logger.Info("dnsmasq base config updated: upstreams=%v cache=%v/%d ttl=%d dnssec=%v",
		upstreams, s.CacheEnabled, s.CacheSize, s.CacheMaxTTL, s.DNSSEC)
	return nil
}

// restartDnsmasqTwice restarts dnsmasq and tries once more when the first
// attempt fails (a start can still be aborted by something outside the
// agent's lock, e.g. a package hook).
func restartDnsmasqTwice() ([]byte, error) {
	out, err := dnsmasqService("restart")
	if err == nil {
		return out, nil
	}
	logger.Warning("dnsmasq restart failed, trying once more: %v (%s)", err, strings.TrimSpace(string(out)))
	return dnsmasqService("restart")
}

// joinWarnings joins non-empty warnings with "; ".
func joinWarnings(parts ...string) string {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, "; ")
}

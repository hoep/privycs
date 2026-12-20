package main

import (
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strings"
)

// dnsBlocklistFrequencyRE matches the agent's parser (parseSuricataUpdateFrequency):
// a positive number with an optional m/h/d/w/M/Y unit (none = minutes).
var dnsBlocklistFrequencyRE = regexp.MustCompile(`^[1-9][0-9]{0,5}(m|h|d|w|M|Y)?$`)

// validateDNSBlocklistConfig checks what the agent would otherwise accept
// silently: a frequency it cannot parse fell back to daily on the agent while
// the page kept showing the typed value, and custom source URLs were fetched
// by the site as typed.
func validateDNSBlocklistConfig(cfg *DNSBlocklistConfig) error {
	if !dnsBlocklistFrequencyRE.MatchString(cfg.UpdateFrequency) {
		return fmt.Errorf("update_frequency %q must be a number with an optional unit m, h, d, w, M or Y (e.g. 12h, 1d)", cfg.UpdateFrequency)
	}
	for _, line := range strings.Split(cfg.CustomSources, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if err := validateBlocklistSourceURL(line); err != nil {
			return err
		}
	}
	return nil
}

// validateBlocklistSourceURL accepts http(s) URLs with a host. Literal
// loopback, link-local, private and unspecified addresses are refused: the
// site would fetch them from inside its own network.
func validateBlocklistSourceURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return fmt.Errorf("custom source %q must be an http or https URL", raw)
	}
	host := u.Hostname()
	if strings.EqualFold(host, "localhost") {
		return fmt.Errorf("custom source %q points to the site itself", raw)
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() || ip.IsLinkLocalMulticast() {
			return fmt.Errorf("custom source %q points to a local or private address", raw)
		}
	}
	return nil
}

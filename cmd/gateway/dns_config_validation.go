package main

import (
	"fmt"
	"net"
	"strings"
)

// Ports a site's CoreDNS must never take: dnsmasq owns :53 and CrowdSec's
// local API (which every bouncer is pinned to) owns :8080. The agent forces
// both away anyway; refusing them here tells the admin instead.
const (
	dnsmasqListenPort = 53
	crowdsecLAPIPort  = 8080
	// coreDNSDoTPort is CoreDNS's own DNS-over-TLS listener (tls://.:853).
	coreDNSDoTPort = 853
)

// validateDNSConfigUpdate checks a site DNS update before it is stored. The
// `validate:` tags on UpdateDNSConfigRequest were never evaluated, so until
// v0.9.6.1 any value was stored and pushed to the agent.
func validateDNSConfigUpdate(req *UpdateDNSConfigRequest, mode, primary, secondary string) error {
	if req.UpstreamServers != nil {
		for _, s := range *req.UpstreamServers {
			if net.ParseIP(strings.TrimSpace(s)) == nil {
				return fmt.Errorf("upstream DNS server %q is not an IP address", s)
			}
		}
	}
	if v := req.CacheTTLSeconds; v != nil && (*v < 1 || *v > 86400) {
		return fmt.Errorf("cache TTL must be between 1 and 86400 seconds")
	}
	if v := req.CacheMaxSize; v != nil && (*v < 100 || *v > 1000000) {
		return fmt.Errorf("cache size must be between 100 and 1000000 entries")
	}
	if v := req.BindMode; v != nil {
		switch *v {
		case "all", "localhost", "internal", "veth":
		default:
			return fmt.Errorf("bind mode %q is not supported", *v)
		}
	}
	if err := validateDNSPorts(req); err != nil {
		return err
	}
	if mode == "custom" {
		for _, ip := range []string{primary, secondary} {
			if ip != "" && net.ParseIP(strings.TrimSpace(ip)) == nil {
				return fmt.Errorf("DNS server %q is not an IP address", ip)
			}
		}
	}
	return nil
}

// validateDNSPorts checks the three CoreDNS ports for range, the reserved
// ports and collisions (ready listens on health+1).
func validateDNSPorts(req *UpdateDNSConfigRequest) error {
	named := []struct {
		name string
		v    *int
	}{
		{"the CoreDNS port", req.CoreDNSPort},
		{"the Prometheus port", req.CoreDNSPrometheusPort},
		{"the health port", req.CoreDNSHealthPort},
	}
	used := map[int]string{}
	for _, p := range named {
		if p.v == nil {
			continue
		}
		port := *p.v
		if port < 1 || port > 65535 {
			return fmt.Errorf("%s must be between 1 and 65535", p.name)
		}
		if port == dnsmasqListenPort || port == crowdsecLAPIPort {
			return fmt.Errorf("%s %d is reserved (53 = dnsmasq, 8080 = CrowdSec)", p.name, port)
		}
		if other, ok := used[port]; ok {
			return fmt.Errorf("%s and %s cannot both use port %d", other, strings.TrimPrefix(p.name, "the "), port)
		}
		used[port] = p.name
	}
	if h := req.CoreDNSHealthPort; h != nil {
		if other, ok := used[*h+1]; ok || *h+1 == crowdsecLAPIPort {
			if !ok {
				other = "CrowdSec"
			}
			return fmt.Errorf("the health port %d needs port %d for the readiness check, which %s uses", *h, *h+1, other)
		}
	}
	return nil
}

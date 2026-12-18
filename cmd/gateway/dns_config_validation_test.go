package main

import (
	"strings"
	"testing"
)

func TestValidateDNSConfigUpdate(t *testing.T) {
	ok := []UpdateDNSConfigRequest{
		{},
		{UpstreamServers: &[]string{"10.100.10.8", "2001:db8::53"}},
		{UpstreamServers: &[]string{}}, // empty = automatic
		{CacheTTLSeconds: intp(300), CacheMaxSize: intp(5000), BindMode: strp("internal")},
		{CoreDNSPort: intp(5353), CoreDNSPrometheusPort: intp(9153), CoreDNSHealthPort: intp(8180)},
	}
	for i, r := range ok {
		if err := validateDNSConfigUpdate(&r, "", "", ""); err != nil {
			t.Errorf("ok[%d]: %v", i, err)
		}
	}
	bad := []struct {
		req  UpdateDNSConfigRequest
		want string
	}{
		{UpdateDNSConfigRequest{UpstreamServers: &[]string{"dns.example.com"}}, "not an IP"},
		{UpdateDNSConfigRequest{CacheTTLSeconds: intp(0)}, "cache TTL"},
		{UpdateDNSConfigRequest{CacheMaxSize: intp(50)}, "cache size"},
		{UpdateDNSConfigRequest{BindMode: strp("public")}, "bind mode"},
		{UpdateDNSConfigRequest{CoreDNSPort: intp(53)}, "reserved"},
		{UpdateDNSConfigRequest{CoreDNSHealthPort: intp(8080)}, "reserved"},
		{UpdateDNSConfigRequest{CoreDNSPort: intp(70000)}, "between 1 and 65535"},
		{UpdateDNSConfigRequest{CoreDNSPort: intp(5353), CoreDNSPrometheusPort: intp(5353)}, "cannot both use"},
		{UpdateDNSConfigRequest{CoreDNSPrometheusPort: intp(8181), CoreDNSHealthPort: intp(8180)}, "readiness"},
		{UpdateDNSConfigRequest{CoreDNSHealthPort: intp(8079)}, "readiness"},
	}
	for i, b := range bad {
		err := validateDNSConfigUpdate(&b.req, "", "", "")
		if err == nil || !strings.Contains(err.Error(), b.want) {
			t.Errorf("bad[%d]: want %q, got %v", i, b.want, err)
		}
	}
	if err := validateDNSConfigUpdate(&UpdateDNSConfigRequest{}, "custom", "8.8.8.8", "nope"); err == nil {
		t.Error("custom mode must reject a non-IP DNS server")
	}
	if err := validateDNSConfigUpdate(&UpdateDNSConfigRequest{}, "privycs", "", "ignored"); err != nil {
		t.Errorf("privycs mode sets the server itself: %v", err)
	}
}

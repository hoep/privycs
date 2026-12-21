package main

import (
	"strings"
	"testing"
)

func TestParseGatewayIPConfigPool(t *testing.T) {
	cases := []struct{ cidr, start, end string }{
		{"10.100.121.254/24", "10.100.121.1", "10.100.121.253"}, // production layout, unchanged
		{"10.8.0.1/24", "10.8.0.2", "10.8.0.254"},
		{"10.8.0.254/25", "10.8.0.129", "10.8.0.253"}, // was 10.8.0.1 (outside the /25)
		{"10.8.0.129/25", "10.8.0.130", "10.8.0.254"},
		{"10.8.255.254/16", "10.8.0.1", "10.8.255.253"}, // was 10.8.0.1 - 10.8.0.253
		{"10.8.0.1/16", "10.8.0.2", "10.8.255.254"},
	}
	for _, c := range cases {
		_, _, s, e := parseGatewayIPConfig(c.cidr)
		if s != c.start || e != c.end {
			t.Errorf("%s: pool %s-%s, want %s-%s", c.cidr, s, e, c.start, c.end)
		}
	}
}

// client-to-client and compression from the console reach the server config.
func TestServerConfigClientToClientAndCompress(t *testing.T) {
	data := ParseServerConfigFromArgs(map[string]interface{}{
		"interface_name": "ovnT", "listen_port": float64(1194), "protocol": "udp",
		"server_network": "10.8.0.1/24", "interface_role": "server", "interface_mode": "server",
		"client_to_client": true, "compress": "lz4-v2",
	})
	out, err := GenerateServerConfig(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"\nclient-to-client", "\ncompress lz4-v2"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in server config", strings.TrimSpace(want))
		}
	}
	data = ParseServerConfigFromArgs(map[string]interface{}{
		"interface_name": "ovnT", "listen_port": float64(1194), "protocol": "udp",
		"server_network": "10.8.0.1/24", "interface_role": "server", "interface_mode": "server",
	})
	out, _ = GenerateServerConfig(data)
	if strings.Contains(out, "client-to-client") || strings.Contains(out, "compress ") || strings.Contains(out, "comp-lzo") {
		t.Errorf("defaults must not enable client-to-client or compression")
	}
}

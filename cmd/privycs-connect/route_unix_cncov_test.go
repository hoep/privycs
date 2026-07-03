//go:build !windows

package main

import (
	"net"
	"os/exec"
	"runtime"
	"testing"
)

// ----------------------------------------------------------------------------
// route_unix.go
// ----------------------------------------------------------------------------

func TestCN1RoutUnixParseLinuxRouteLine(t *testing.T) {
	tests := []struct {
		name        string
		line        string
		wantNil     bool
		wantNetwork string
		wantGateway string
		wantDevice  string
		wantDefault bool
	}{
		{
			name:        "default route",
			line:        "default via 10.100.11.1 dev eth0",
			wantNetwork: "0.0.0.0/0",
			wantGateway: "10.100.11.1",
			wantDevice:  "eth0",
			wantDefault: true,
		},
		{
			name:        "directly connected with CIDR",
			line:        "10.100.11.0/24 dev eth0 proto kernel scope link src 10.100.11.9",
			wantNetwork: "10.100.11.0/24",
			wantGateway: "",
			wantDevice:  "eth0",
		},
		{
			name:        "via gateway with CIDR",
			line:        "10.100.10.0/24 via 10.100.11.1 dev eth0",
			wantNetwork: "10.100.10.0/24",
			wantGateway: "10.100.11.1",
			wantDevice:  "eth0",
		},
		{
			name:        "no CIDR gets /32 appended",
			line:        "10.0.0.5 dev eth0",
			wantNetwork: "10.0.0.5/32",
			wantDevice:  "eth0",
		},
		{
			name:    "too few fields returns nil",
			line:    "default",
			wantNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseLinuxRouteLine(tt.line)
			if tt.wantNil {
				if got != nil {
					t.Fatalf("parseLinuxRouteLine(%q) = %+v, want nil", tt.line, got)
				}
				return
			}
			if got == nil {
				t.Fatalf("parseLinuxRouteLine(%q) = nil, want non-nil", tt.line)
			}
			if got.Network != tt.wantNetwork {
				t.Errorf("Network = %q, want %q", got.Network, tt.wantNetwork)
			}
			if got.Gateway != tt.wantGateway {
				t.Errorf("Gateway = %q, want %q", got.Gateway, tt.wantGateway)
			}
			if got.Device != tt.wantDevice {
				t.Errorf("Device = %q, want %q", got.Device, tt.wantDevice)
			}
			if got.IsDefault != tt.wantDefault {
				t.Errorf("IsDefault = %v, want %v", got.IsDefault, tt.wantDefault)
			}
		})
	}
}

func TestCN1RoutUnixIsPrivateNetwork(t *testing.T) {
	tests := []struct {
		cidr string
		want bool
	}{
		{"10.1.2.3/32", true},
		{"172.16.5.5/24", true},
		{"172.32.0.1/32", false}, // outside 172.16.0.0/12
		{"192.168.1.1/32", true},
		{"100.64.0.1/10", true},
		{"8.8.8.8/32", false},
		{"1.1.1.1/32", false},
		{"10.1.1.1", true}, // no CIDR, fallback to ParseIP
		{"not-an-ip", false},
		{"::1/128", false}, // IPv6 skipped
	}

	for _, tt := range tests {
		got := isPrivateNetwork(tt.cidr)
		if got != tt.want {
			t.Errorf("isPrivateNetwork(%q) = %v, want %v", tt.cidr, got, tt.want)
		}
	}
}

func TestCN1RoutUnixBytesInRange(t *testing.T) {
	start := net.IP{10, 0, 0, 0}
	end := net.IP{10, 255, 255, 255}

	tests := []struct {
		ip   net.IP
		want bool
	}{
		{net.IP{10, 0, 0, 0}, true},       // == start
		{net.IP{10, 5, 5, 5}, true},       // inside range
		{net.IP{10, 255, 255, 255}, true}, // == end
		{net.IP{11, 0, 0, 0}, false},      // above range
		{net.IP{9, 255, 255, 255}, false}, // below range
	}

	for _, tt := range tests {
		got := bytesInRange(tt.ip, start, end)
		if got != tt.want {
			t.Errorf("bytesInRange(%v, %v, %v) = %v, want %v", tt.ip, start, end, got, tt.want)
		}
	}
}

func TestCN1RoutUnixGetDefaultGateway(t *testing.T) {
	routes := []LocalRoute{
		{Network: "10.0.0.0/24", Device: "eth0"},
		{Network: "0.0.0.0/0", Gateway: "10.0.0.1", Device: "eth0", IsDefault: true},
	}
	gw, dev := GetDefaultGateway(routes)
	if gw != "10.0.0.1" || dev != "eth0" {
		t.Errorf("GetDefaultGateway = (%q, %q), want (10.0.0.1, eth0)", gw, dev)
	}

	gw, dev = GetDefaultGateway(nil)
	if gw != "" || dev != "" {
		t.Errorf("GetDefaultGateway(nil) = (%q, %q), want empty strings", gw, dev)
	}
}

func TestCN1RoutUnixGetPrivateRoutes(t *testing.T) {
	routes := []LocalRoute{
		{Network: "10.0.0.0/24", Device: "eth0"},
		{Network: "0.0.0.0/0", Gateway: "10.0.0.1", Device: "eth0", IsDefault: true},
		{Network: "192.168.1.0/24", Device: "eth1"},
	}
	private := GetPrivateRoutes(routes)
	if len(private) != 2 {
		t.Fatalf("GetPrivateRoutes returned %d routes, want 2", len(private))
	}
	for _, r := range private {
		if r.IsDefault {
			t.Errorf("GetPrivateRoutes should not include default route, got %+v", r)
		}
	}
}

func cn1RoutUnixFakeExecLinuxRoutes(name string, args ...string) *exec.Cmd {
	out := "default via 10.0.0.1 dev eth0\n" +
		"10.0.0.0/24 dev eth0 proto kernel scope link src 10.0.0.5\n" +
		"8.8.0.0/16 dev eth0\n"
	return exec.Command("printf", "%s", out)
}

func cn1RoutUnixFakeExecFail(name string, args ...string) *exec.Cmd {
	return exec.Command("false")
}

func TestCN1RoutUnixDetectRoutesLinux(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = cn1RoutUnixFakeExecLinuxRoutes

	routes, err := detectRoutesLinux()
	if err != nil {
		t.Fatalf("detectRoutesLinux: %v", err)
	}
	// default route + 10.0.0.0/24 (private) kept; 8.8.0.0/16 (public) dropped.
	if len(routes) != 2 {
		t.Fatalf("detectRoutesLinux returned %d routes, want 2: %+v", len(routes), routes)
	}
}

func TestCN1RoutUnixDetectRoutesLinuxError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = cn1RoutUnixFakeExecFail

	_, err := detectRoutesLinux()
	if err == nil {
		t.Error("expected error when ip route command fails")
	}
}

func cn1RoutUnixFakeExecDarwinRoutes(name string, args ...string) *exec.Cmd {
	out := "Routing tables\n" +
		"\n" +
		"Internet:\n" +
		"Destination        Gateway            Flags        Netif\n" +
		"default             192.168.1.1        UGSc         en0\n" +
		"10.0.0.0/24         link#4             UCS          en0\n" +
		"8.8.0.0/16          link#4             UCS          en0\n"
	return exec.Command("printf", "%s", out)
}

func TestCN1RoutUnixDetectRoutesDarwin(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = cn1RoutUnixFakeExecDarwinRoutes

	routes, err := detectRoutesDarwin()
	if err != nil {
		t.Fatalf("detectRoutesDarwin: %v", err)
	}
	if len(routes) != 2 {
		t.Fatalf("detectRoutesDarwin returned %d routes, want 2: %+v", len(routes), routes)
	}
}

func TestCN1RoutUnixDetectRoutesDarwinError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = cn1RoutUnixFakeExecFail

	_, err := detectRoutesDarwin()
	if err == nil {
		t.Error("expected error when netstat command fails")
	}
}

func TestCN1RoutUnixDetectLocalRoutes(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })

	if runtime.GOOS == "darwin" {
		execCommand = cn1RoutUnixFakeExecDarwinRoutes
	} else {
		execCommand = cn1RoutUnixFakeExecLinuxRoutes
	}

	routes, err := DetectLocalRoutes()
	if err != nil {
		t.Fatalf("DetectLocalRoutes: %v", err)
	}
	if len(routes) != 2 {
		t.Errorf("DetectLocalRoutes returned %d routes, want 2: %+v", len(routes), routes)
	}
}

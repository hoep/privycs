package main

import (
	"net"
	"strings"
	"testing"
	"time"
)

func TestNormalizeService(t *testing.T) {
	valid := Service{ServiceName: " Wiki ", Protocol: "https", Port: 443, InternalIP: "FD00::5",
		DNSName: "Wiki.Example.internal.", HealthCheckPath: "healthz"}
	svc := valid
	if err := normalizeService(&svc); err != nil {
		t.Fatal(err)
	}
	if svc.ServiceName != "Wiki" || svc.InternalIP != "fd00::5" || svc.DNSName != "wiki.example.internal" ||
		svc.HealthCheckPath != "/healthz" || svc.HealthCheckType != "none" ||
		svc.HealthCheckIntervalSecs != 30 || svc.HealthCheckTimeoutSecs != 5 {
		t.Errorf("not normalized: %+v", svc)
	}
	for name, change := range map[string]func(*Service){
		"no name":          func(s *Service) { s.ServiceName = " " },
		"line break":       func(s *Service) { s.ServiceName = "a\nserver_name x;" },
		"directive in DNS": func(s *Service) { s.DNSName = "a.internal; return 200" },
		"network":          func(s *Service) { s.InternalIP = "10.0.0.0/24" },
		"any address":      func(s *Service) { s.InternalIP = "0.0.0.0" },
		"port":             func(s *Service) { s.Port = 70000 },
		"protocol":         func(s *Service) { s.Protocol = "ftp" },
		"check":            func(s *Service) { s.HealthCheckType = "http" },
		"path":             func(s *Service) { s.HealthCheckPath = "/a b" },
		"interval":         func(s *Service) { s.HealthCheckIntervalSecs = 1 },
	} {
		bad := valid
		change(&bad)
		if normalizeService(&bad) == nil {
			t.Errorf("%s was accepted: %+v", name, bad)
		}
	}
}

func TestServiceServerBlockUpstream(t *testing.T) {
	block := generateServiceServerBlock(Service{Protocol: "https", InternalIP: "fd00::5", Port: 443}, "c", "k", "")
	if !strings.Contains(block, "proxy_pass https://[fd00::5]:443;") {
		t.Errorf("IPv6 upstream without brackets:\n%s", block)
	}
	block = generateServiceServerBlock(Service{Protocol: "grpc", InternalIP: "10.0.0.5", Port: 50051}, "c", "k", "")
	if !strings.Contains(block, "grpc_pass grpcs://10.0.0.5:50051;") || strings.Contains(block, "proxy_pass") {
		t.Errorf("gRPC goes through proxy_pass:\n%s", block)
	}
	for protocol, want := range map[string]bool{"tcp": false, "udp": false, "http": true, "https": true, "grpc": true} {
		if (&Service{Protocol: protocol}).behindProxy() != want {
			t.Errorf("%s behind the proxy: want %v", protocol, want)
		}
	}
}

func TestServiceHealthSchedulerFollowsTheIntervalOfEachService(t *testing.T) {
	s := NewServiceHealthScheduler(nil, 5*time.Second)
	services := []Service{{ID: 1, HealthCheckIntervalSecs: 15}, {ID: 2, HealthCheckIntervalSecs: 60}}
	runs := map[int]int{}
	start := time.Now()
	for elapsed := time.Duration(0); elapsed < 2*time.Minute; elapsed += 5 * time.Second {
		for _, check := range s.due(services, start.Add(elapsed)) {
			runs[check.ServiceID]++
		}
	}
	if runs[1] != 8 || runs[2] != 2 {
		t.Errorf("runs in two minutes: %v, want 8 and 2", runs)
	}
	s.due(nil, start)
	if len(s.lastRun) != 0 {
		t.Errorf("deleted services are remembered: %v", s.lastRun)
	}
}

func TestValidatePortForwardFamilies(t *testing.T) {
	six := "fd00::5"
	for _, c := range []struct {
		name, family, dest, sources string
		dest6                       *string
		wantFamily, wantSources     string // no family: refused
	}{
		{"family follows the target", "", "10.0.0.5", "", nil, "v4", ""},
		{"family follows both targets", "", "10.0.0.5", "", &six, "both", ""},
		{"IPv6 target only", "", "fd00::5", "", nil, "v6", ""},
		{"IPv6 without a target", "v6", "10.0.0.5", "", nil, "", ""},
		{"IPv4 without a target", "v4", "fd00::5", "", nil, "", ""},
		{"both with one target", "both", "10.0.0.5", "", nil, "", ""},
		{"one of two targets", "v4", "10.0.0.5", "192.0.2.0/24", &six, "v4", "192.0.2.0/24"},
		{"allowlist per family", "both", "10.0.0.5", "192.0.2.0/24,2001:db8::/32", &six, "both", "192.0.2.0/24, 2001:db8::/32"},
		{"allowlist without IPv6", "both", "10.0.0.5", "192.0.2.0/24", &six, "", ""},
		{"allowlist for everybody", "v4", "10.0.0.5", "0.0.0.0/0", nil, "", ""},
		{"allowlist with nonsense", "v4", "10.0.0.5", "192.0.2.0/24, x", nil, "", ""},
	} {
		fwd := AgentPortForward{ListenFamily: c.family, DestIP: c.dest, DestIPv6: c.dest6, SourceCIDR: &c.sources}
		err := validatePortForwardFamilies(&fwd)
		if (err == nil) != (c.wantFamily != "") {
			t.Errorf("%s: err = %v", c.name, err)
			continue
		}
		if err != nil {
			continue
		}
		sources := ""
		if fwd.SourceCIDR != nil {
			sources = *fwd.SourceCIDR
		}
		if fwd.ListenFamily != c.wantFamily || sources != c.wantSources {
			t.Errorf("%s: got %s %q", c.name, fwd.ListenFamily, sources)
		}
	}
}

func TestPortForwardStateFromTheAnswerOfTheSite(t *testing.T) {
	g := &Gateway{}
	g.handlePortForwardSyncResponse(&AgentConnection{ID: "site"}, GatewayMessage{Data: map[string]interface{}{
		"applied": []interface{}{1.0, 2.0},
		"failed":  []interface{}{map[string]interface{}{"id": 3.0, "reason": "port 22"}},
		"notes":   []interface{}{map[string]interface{}{"id": 2.0, "reason": "no route"}},
	}})
	views := g.portForwardViews([]AgentPortForward{
		{ID: 1, AgentID: "site", Enabled: true}, {ID: 2, AgentID: "site", Enabled: true},
		{ID: 3, AgentID: "site", Enabled: true}, {ID: 4, AgentID: "site", Enabled: true}, {ID: 1, AgentID: "site"}}, nil)
	if s := views[0].ApplyState; s == nil || !s.Success || s.Note != "" {
		t.Errorf("applied: %+v", s)
	}
	if s := views[1].ApplyState; s == nil || !s.Success || s.Note != "no route" {
		t.Errorf("applied with a note: %+v", s)
	}
	if s := views[2].ApplyState; s == nil || s.Success || s.Error != "port 22" {
		t.Errorf("failed: %+v", s)
	}
	if views[3].ApplyState != nil || views[4].ApplyState != nil {
		t.Error("a state for a service that is new or off")
	}
}

// With "Preserve Source IP" the site of the target has a say too.
func TestPortForwardStateIncludesTheWayBack(t *testing.T) {
	g := &Gateway{}
	_, lan, _ := net.ParseCIDR("192.168.50.0/24")
	links := []portForwardLink{{Remote: "far", farLANs: []*net.IPNet{lan}}}
	forward := AgentPortForward{ID: 1, AgentID: "near", Enabled: true, PreserveSource: true, DestIP: "192.168.50.10"}
	state := func() portForwardState {
		return *g.portForwardViews([]AgentPortForward{forward}, links)[0].ApplyState
	}
	answer := func(site string, data map[string]interface{}) {
		g.handlePortForwardSyncResponse(&AgentConnection{ID: site}, GatewayMessage{Data: data})
	}
	answer("near", map[string]interface{}{"applied": []interface{}{1.0}})
	if s := state(); !s.Success || !strings.Contains(s.Note, "waiting for far") {
		t.Errorf("silent target site: %+v", s)
	}
	answer("far", map[string]interface{}{"failed": []interface{}{map[string]interface{}{"id": 1.0, "reason": "no gre"}}})
	if s := state(); s.Success || !strings.Contains(s.Error, "far") || !strings.Contains(s.Error, "no gre") {
		t.Errorf("failed at the target site: %+v", s)
	}
	answer("far", map[string]interface{}{"applied": []interface{}{1.0}})
	if s := state(); !s.Success || s.Note != "" {
		t.Errorf("in place at both sites: %+v", s)
	}
	forward.DestIP = "10.0.0.9" // not at a linked site
	answer("far", nil)
	if s := state(); !s.Success || s.Note != "" {
		t.Errorf("no way back needed: %+v", s)
	}
}

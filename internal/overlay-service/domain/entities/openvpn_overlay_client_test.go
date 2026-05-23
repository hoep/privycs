package entities

import (
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

func TestNewOpenVPNOverlayClient(t *testing.T) {
	t.Parallel()
	c, err := NewOpenVPNOverlayClient("a1", "ovpn0", 1194, "udp", "10.100.0.0/24")
	if err != nil {
		t.Fatal(err)
	}
	if c.RoutingPolicy != value_objects.GeoPolicy || c.PreferredExitType != "any" || !c.AllowWireGuardExits {
		t.Errorf("defaults wrong: %+v", c)
	}

	bad := []struct {
		name, agent, iface, proto, cidr string
		port                            int
		expect                          string
	}{
		{"empty agent", "", "ovpn0", "udp", "10.0.0.0/24", 1194, "agent_id"},
		{"empty iface", "a", "", "udp", "10.0.0.0/24", 1194, "interface_name required"},
		{"bad iface", "a", "@@@", "udp", "10.0.0.0/24", 1194, "interface_name format"},
		{"bad port", "a", "ovpn0", "udp", "10.0.0.0/24", 0, "listen_port"},
		{"bad proto", "a", "ovpn0", "icmp", "10.0.0.0/24", 1194, "invalid protocol"},
		{"empty cidr", "a", "ovpn0", "udp", "", 1194, "network_address required"},
		{"bad cidr", "a", "ovpn0", "udp", "not a cidr", 1194, "network_address"},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewOpenVPNOverlayClient(tc.agent, tc.iface, tc.port, tc.proto, tc.cidr)
			if err == nil || !strings.Contains(err.Error(), tc.expect) {
				t.Errorf("err=%v want %q", err, tc.expect)
			}
		})
	}
}

func TestOpenVPNOverlayClient_Validate(t *testing.T) {
	t.Parallel()
	exitID := 5
	mk := func(modify func(*OpenVPNOverlayClient)) *OpenVPNOverlayClient {
		c := &OpenVPNOverlayClient{
			AgentID: "a", InterfaceName: "ovpn0", ListenPort: 1194,
			Protocol: "udp", NetworkAddress: "10.0.0.0/24",
			RoutingPolicy:             value_objects.GeoPolicy,
			PreferredExitType:         "any",
			RoundRobinIntervalSeconds: 300,
		}
		if modify != nil {
			modify(c)
		}
		return c
	}
	cases := map[string]struct {
		c   *OpenVPNOverlayClient
		msg string
	}{
		"happy":            {mk(nil), ""},
		"empty agent":      {mk(func(c *OpenVPNOverlayClient) { c.AgentID = "" }), "agent_id"},
		"empty iface":      {mk(func(c *OpenVPNOverlayClient) { c.InterfaceName = "" }), "interface_name required"},
		"bad iface":        {mk(func(c *OpenVPNOverlayClient) { c.InterfaceName = "@@@" }), "interface_name format"},
		"bad port":         {mk(func(c *OpenVPNOverlayClient) { c.ListenPort = 99999 }), "listen_port"},
		"bad proto":        {mk(func(c *OpenVPNOverlayClient) { c.Protocol = "x" }), "invalid protocol"},
		"empty cidr":       {mk(func(c *OpenVPNOverlayClient) { c.NetworkAddress = "" }), "network_address required"},
		"bad cidr":         {mk(func(c *OpenVPNOverlayClient) { c.NetworkAddress = "bad" }), "network_address"},
		"bad policy":       {mk(func(c *OpenVPNOverlayClient) { c.RoutingPolicy = "x" }), "invalid routing policy"},
		"bad exit type":    {mk(func(c *OpenVPNOverlayClient) { c.PreferredExitType = "x" }), "preferred_exit_type"},
		"rr interval low":  {mk(func(c *OpenVPNOverlayClient) { c.RoundRobinIntervalSeconds = 10 }), "round_robin_interval"},
		"manual no exit":   {mk(func(c *OpenVPNOverlayClient) { c.RoutingPolicy = value_objects.ManualPolicy }), "manual routing requires"},
		"manual with exit": {mk(func(c *OpenVPNOverlayClient) { c.RoutingPolicy = value_objects.ManualPolicy; c.RoutingExitID = &exitID }), ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := tc.c.Validate()
			if tc.msg == "" {
				if err != nil {
					t.Errorf("unexpected: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.msg) {
				t.Errorf("err=%v want %q", err, tc.msg)
			}
		})
	}
}

func TestOpenVPNOverlayClient_Setters(t *testing.T) {
	t.Parallel()
	c := &OpenVPNOverlayClient{}
	c.SetDescription("server one")
	if *c.Description != "server one" {
		t.Error("description not stored")
	}
	c.SetDescription("")
	if c.Description != nil {
		t.Error("empty desc clears")
	}

	if err := c.SetListenAddress("1.2.3.4"); err != nil {
		t.Fatal(err)
	}
	if c.ListenAddress != "1.2.3.4" {
		t.Error("listen addr")
	}
	if err := c.SetListenAddress(""); err != nil {
		t.Error("empty addr defaults to 0.0.0.0")
	}
	if c.ListenAddress != "0.0.0.0" {
		t.Errorf("got %q", c.ListenAddress)
	}
	if err := c.SetListenAddress("xxx"); err == nil {
		t.Error("bad IP rejected")
	}

	caID, certID := 1, 2
	c.SetPKI(&caID, &certID)
	if *c.CAID != 1 || *c.ServerCertID != 2 {
		t.Error("PKI not stored")
	}

	if err := c.SetRoutingPolicy(value_objects.LowestLatencyPolicy); err != nil {
		t.Fatal(err)
	}
	if c.RoutingPolicy != value_objects.LowestLatencyPolicy {
		t.Error("policy not set")
	}
	if err := c.SetRoutingPolicy("x"); err == nil {
		t.Error("bad policy rejected")
	}

	exitID := 7
	if err := c.SetManualRouting(nil, &exitID, "openvpn"); err != nil {
		t.Fatal(err)
	}
	if c.RoutingPolicy != value_objects.ManualPolicy {
		t.Error("SetManualRouting should set ManualPolicy")
	}
	if c.RoutingExitID == nil || *c.RoutingExitID != 7 || c.RoutingWGPeerID != nil {
		t.Error("openvpn manual routing not set")
	}
	// Now set WG exit -- should clear ovpn exit
	if err := c.SetManualRouting(nil, &exitID, "wireguard"); err != nil {
		t.Fatal(err)
	}
	if c.RoutingWGPeerID == nil || c.RoutingExitID != nil {
		t.Error("wg manual routing not set / not cleared")
	}
	if err := c.SetManualRouting(nil, nil, "openvpn"); err == nil {
		t.Error("nil exit id rejected")
	}
	if err := c.SetManualRouting(nil, &exitID, "ipsec"); err == nil {
		t.Error("bad type rejected")
	}

	region := "eu-west"
	if err := c.SetRoundRobinConfig(&region, 120); err != nil {
		t.Fatal(err)
	}
	if c.RoutingPolicy != value_objects.RoundRobinPolicy || c.RoundRobinIntervalSeconds != 120 {
		t.Error("RR not set")
	}
	if err := c.SetRoundRobinConfig(&region, 30); err == nil {
		t.Error("small interval rejected")
	}

	if err := c.SetCrossProtocolConfig(false, "openvpn"); err != nil {
		t.Fatal(err)
	}
	if c.AllowWireGuardExits || c.PreferredExitType != "openvpn" {
		t.Error("cross-protocol config not stored")
	}
	if err := c.SetCrossProtocolConfig(false, "x"); err == nil {
		t.Error("bad type rejected")
	}
}

func TestOpenVPNOverlayClient_RoundRobin(t *testing.T) {
	t.Parallel()
	c := &OpenVPNOverlayClient{RoutingPolicy: value_objects.RoundRobinPolicy, RoundRobinIntervalSeconds: 300}
	if !c.ShouldRotate() {
		t.Error("RR never-rotated should rotate")
	}
	idx := c.AdvanceRoundRobin(3)
	if idx != 1 {
		t.Errorf("after Advance: idx=%d, want 1", idx)
	}
	idx = c.AdvanceRoundRobin(3)
	if idx != 2 {
		t.Errorf("idx=%d, want 2", idx)
	}
	idx = c.AdvanceRoundRobin(3)
	if idx != 0 {
		t.Errorf("idx=%d, want 0 (wrap)", idx)
	}
	if c.AdvanceRoundRobin(0) != 0 {
		t.Error("0 totalExits short-circuits")
	}

	// After advance, ShouldRotate is false until interval elapses
	if c.ShouldRotate() {
		t.Error("just-rotated should not rotate again")
	}

	// Non-RR policy never rotates
	c2 := &OpenVPNOverlayClient{RoutingPolicy: value_objects.ManualPolicy}
	if c2.ShouldRotate() {
		t.Error("non-RR should never rotate")
	}
}

func TestOpenVPNOverlayClient_Lifecycle(t *testing.T) {
	t.Parallel()
	c := &OpenVPNOverlayClient{}
	c.Enable()
	if !c.Enabled {
		t.Error("enable")
	}
	c.Disable()
	if c.Enabled {
		t.Error("disable")
	}
	c.SetRunning(true)
	if !c.IsRunning {
		t.Error("running")
	}
	c.SetAutostart(true)
	if !c.Autostart {
		t.Error("autostart")
	}
}

func TestOpenVPNOverlayClient_CanUseExit(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, pref, exit string
		allowWG          bool
		want             bool
	}{
		{"any + ovpn", "any", "openvpn", true, true},
		{"any + wg, allowed", "any", "wireguard", true, true},
		{"any + wg, not allowed", "any", "wireguard", false, false},
		{"strict openvpn match", "openvpn", "openvpn", false, true},
		{"strict openvpn mismatch", "openvpn", "wireguard", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := &OpenVPNOverlayClient{PreferredExitType: tc.pref, AllowWireGuardExits: tc.allowWG}
			if got := c.CanUseExit(tc.exit); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestOpenVPNOverlayClient_GetEffectiveRoutingPolicy(t *testing.T) {
	t.Parallel()
	c := &OpenVPNOverlayClient{RoutingPolicy: value_objects.LowestLatencyPolicy}
	if c.GetEffectiveRoutingPolicy() != value_objects.LowestLatencyPolicy {
		t.Error("effective policy mismatch")
	}
}

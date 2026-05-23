package entities

import (
	"net"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

func TestNewOpenVPNOverlayClientPeer(t *testing.T) {
	t.Parallel()
	p, err := NewOpenVPNOverlayClientPeer(1, "alice")
	if err != nil {
		t.Fatal(err)
	}
	if p.IsConnected || p.BytesReceived != 0 || p.BytesSent != 0 {
		t.Error("fresh peer should be disconnected with 0 traffic")
	}
	if _, err := NewOpenVPNOverlayClientPeer(0, "x"); err == nil {
		t.Error("bad iface should fail")
	}
	if _, err := NewOpenVPNOverlayClientPeer(1, ""); err == nil {
		t.Error("empty CN should fail")
	}
}

func TestOpenVPNOverlayClientPeer_Validate(t *testing.T) {
	t.Parallel()
	mk := func(modify func(*OpenVPNOverlayClientPeer)) *OpenVPNOverlayClientPeer {
		p := &OpenVPNOverlayClientPeer{ClientInterfaceID: 1, CommonName: "alice"}
		if modify != nil {
			modify(p)
		}
		return p
	}
	cases := map[string]struct {
		p   *OpenVPNOverlayClientPeer
		msg string
	}{
		"happy":     {mk(nil), ""},
		"bad iface": {mk(func(p *OpenVPNOverlayClientPeer) { p.ClientInterfaceID = 0 }), "client_interface_id"},
		"empty CN":  {mk(func(p *OpenVPNOverlayClientPeer) { p.CommonName = "" }), "common_name"},
		"bad policy": {
			mk(func(p *OpenVPNOverlayClientPeer) {
				pol := value_objects.RoutingPolicy("bad")
				p.RoutingPolicy = &pol
			}),
			"invalid routing policy",
		},
		"bad exit type": {
			mk(func(p *OpenVPNOverlayClientPeer) { s := "x"; p.RoutingExitType = &s }),
			"routing_exit_type",
		},
		"bad country": {
			mk(func(p *OpenVPNOverlayClientPeer) { c := "de"; p.ClientCountryCode = &c }),
			"client_country_code",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := tc.p.Validate()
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

func TestOpenVPNOverlayClientPeer_Setters(t *testing.T) {
	t.Parallel()
	p := &OpenVPNOverlayClientPeer{}
	if err := p.SetAssignedIP("10.0.0.5"); err != nil {
		t.Fatal(err)
	}
	if *p.AssignedIP != "10.0.0.5" {
		t.Error("IP not stored")
	}
	if err := p.SetAssignedIP(""); err != nil {
		t.Error("empty IP should clear")
	}
	if p.AssignedIP != nil {
		t.Error("empty IP should null pointer")
	}
	if err := p.SetAssignedIP("xxx"); err == nil {
		t.Error("bad IP should reject")
	}

	p.SetCertificateID(42)
	if *p.CertificateID != 42 {
		t.Error("cert id not stored")
	}

	exitID := 7
	exitType := "wireguard"
	if err := p.SetRoutingOverride(value_objects.ManualPolicy, &exitID, &exitType); err != nil {
		t.Fatal(err)
	}
	if !p.HasRoutingOverride() {
		t.Error("override should be set")
	}
	badType := "ipsec"
	if err := p.SetRoutingOverride(value_objects.ManualPolicy, &exitID, &badType); err == nil {
		t.Error("bad exit type rejected")
	}
	if err := p.SetRoutingOverride(value_objects.RoutingPolicy("nope"), nil, nil); err == nil {
		t.Error("bad policy rejected")
	}

	p.ClearRoutingOverride()
	if p.HasRoutingOverride() {
		t.Error("Clear should remove override")
	}

	if err := p.SetClientGeo("AT", "Vienna", 48.2, 16.4); err != nil {
		t.Fatal(err)
	}
	if *p.ClientCountryCode != "AT" || *p.ClientCity != "Vienna" {
		t.Error("geo not stored")
	}
	if err := p.SetClientGeo("de", "", 0, 0); err == nil {
		t.Error("bad country should reject")
	}
	if err := p.SetClientGeo("", "", 0, 0); err != nil {
		t.Errorf("empty geo is a no-op, not error: %v", err)
	}

	ip := net.ParseIP("203.0.113.5")
	p.SetLastSeenIP(ip)
	if p.LastSeenIP == nil {
		t.Error("LastSeenIP not stored")
	}

	p.SetClientRTT(25.5)
	if *p.ClientRTTMs != 25.5 {
		t.Error("RTT not stored")
	}

	clientID := 1
	peerID := 2
	p.SetOpenVPNIDs(&clientID, &peerID)
	if *p.OpenVPNClientID != 1 || *p.OpenVPNPeerID != 2 {
		t.Error("ovpn ids not stored")
	}
}

func TestOpenVPNOverlayClientPeer_Lifecycle(t *testing.T) {
	t.Parallel()
	p := &OpenVPNOverlayClientPeer{}
	if p.IsActive() {
		t.Error("fresh peer not active")
	}
	if d := p.GetConnectionDuration(); d != 0 {
		t.Errorf("disconnected duration = %s, want 0", d)
	}

	if err := p.Connect(net.ParseIP("1.2.3.4"), "10.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if !p.IsActive() || *p.AssignedIP != "10.0.0.1" || p.LastSeenIP == nil {
		t.Errorf("Connect state wrong: %+v", p)
	}
	if d := p.GetConnectionDuration(); d <= 0 {
		t.Errorf("connection duration should be > 0, got %s", d)
	}

	p.UpdateTrafficStats(1000, 500)
	if p.BytesReceived != 1000 || p.BytesSent != 500 {
		t.Error("traffic stats wrong")
	}

	p.Disconnect()
	if p.IsActive() {
		t.Error("after Disconnect, not active")
	}

	// Connect with bad assigned IP propagates error.
	q := &OpenVPNOverlayClientPeer{}
	if err := q.Connect(nil, "bad"); err == nil {
		t.Error("bad IP should fail Connect")
	}
}

func TestOpenVPNOverlayClientPeer_NeedsGeoUpdate(t *testing.T) {
	t.Parallel()
	p := &OpenVPNOverlayClientPeer{}
	if p.NeedsGeoUpdate() {
		t.Error("disconnected does not need geo")
	}
	p.IsConnected = true
	if p.NeedsGeoUpdate() {
		t.Error("no LastSeenIP -> false")
	}
	ip := net.ParseIP("1.2.3.4")
	p.LastSeenIP = &ip
	if !p.NeedsGeoUpdate() {
		t.Error("connected with IP but no country -> needs update")
	}
	cc := "AT"
	p.ClientCountryCode = &cc
	if p.NeedsGeoUpdate() {
		t.Error("country set -> no update needed")
	}
}

package config

import (
	"context"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// ws5Interface builds a VPNInterface with a dual-stack address so the IPv6
// branches in the overlay generators are exercised deterministically.
func ws5Interface(t *testing.T, name string, role entities.InterfaceRole, mode entities.InterfaceMode, listenPort int) *entities.VPNInterface {
	t.Helper()
	cfg := entities.InterfaceConfig{
		Address:    []string{"10.50.0.1/24", "fd50::1/64"},
		ListenPort: listenPort,
		PrivateKey: "ws5-private-key",
		PublicKey:  "ws5-public-key",
		MTU:        1420,
	}
	iface, err := entities.NewVPNInterface(name, entities.VPNTypeWireGuard, role, mode, cfg, "eth0")
	if err != nil {
		t.Fatalf("NewVPNInterface(%s/%s) failed: %v", role, mode, err)
	}
	return iface
}

func ws5Gen() *InterfaceConfigGenerator {
	return NewInterfaceConfigGenerator(&MockExternalInterfaceDetector{InterfaceName: "eth0"})
}

// ---------------------------------------------------------------------------
// OverlayProviders role (PostUp/PostDown) — no NAT, forwarding only.
// ---------------------------------------------------------------------------

func TestWS5_OverlayProvidersPostUp_NoNAT(t *testing.T) {
	gen := ws5Gen()
	iface := ws5Interface(t, "wgp0", entities.InterfaceRoleOverlayProviders, entities.InterfaceModeClient, 0)

	cmds, err := gen.GeneratePostUp(iface)
	if err != nil {
		t.Fatalf("GeneratePostUp(overlay_providers) error: %v", err)
	}
	joined := strings.Join(cmds, "\n")

	if !strings.Contains(joined, "net.ipv4.ip_forward=1") {
		t.Error("overlay_providers PostUp must enable IPv4 forwarding")
	}
	if !strings.Contains(joined, "net.ipv6.conf.all.forwarding=1") {
		t.Error("overlay_providers PostUp must enable IPv6 forwarding")
	}
	if strings.Contains(joined, "MASQUERADE") {
		t.Error("overlay_providers must NOT add NAT/MASQUERADE (provider handles it)")
	}
	for _, want := range []string{
		"iptables -A FORWARD -i %i -j ACCEPT",
		"ip6tables -A FORWARD -o %i -j ACCEPT",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("overlay_providers PostUp missing %q", want)
		}
	}
}

func TestWS5_OverlayProvidersPostDown_OnlyForwardCleanup(t *testing.T) {
	gen := ws5Gen()
	iface := ws5Interface(t, "wgp0", entities.InterfaceRoleOverlayProviders, entities.InterfaceModeClient, 0)

	cmds, err := gen.GeneratePostDown(iface)
	if err != nil {
		t.Fatalf("GeneratePostDown(overlay_providers) error: %v", err)
	}
	joined := strings.Join(cmds, "\n")

	if strings.Contains(joined, "MASQUERADE") {
		t.Error("overlay_providers PostDown should have no NAT rules to remove")
	}
	if !strings.Contains(joined, "iptables -D FORWARD -i %i -j ACCEPT") {
		t.Error("overlay_providers PostDown must delete FORWARD ACCEPT rules")
	}
	if len(cmds) != 4 {
		t.Errorf("expected 4 forward-cleanup rules, got %d: %v", len(cmds), cmds)
	}
}

// ---------------------------------------------------------------------------
// OverlayClients role — server-like NAT plus local-routing & table-100 fixes.
// ---------------------------------------------------------------------------

func TestWS5_OverlayClientsPostUp_LocalRoutingAndTable100(t *testing.T) {
	gen := ws5Gen()
	iface := ws5Interface(t, "wgc0", entities.InterfaceRoleOverlayClients, entities.InterfaceModeServer, 51900)

	cmds, err := gen.GeneratePostUp(iface)
	if err != nil {
		t.Fatalf("GeneratePostUp(overlay_clients) error: %v", err)
	}
	joined := strings.Join(cmds, "\n")

	// Inherits server-role NAT.
	if !strings.Contains(joined, "MASQUERADE") {
		t.Error("overlay_clients PostUp must inherit server-role NAT (MASQUERADE)")
	}
	// Local-delivery fixes.
	for _, want := range []string{
		"net.ipv4.conf.%i.accept_local=1",
		"net.ipv4.conf.%i.route_localnet=1",
		"ip route add 10.50.0.0/24 dev %i scope link table 100",
		"ip -6 route add fd50::/64 dev %i scope link table 100",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("overlay_clients PostUp missing %q", want)
		}
	}
}

func TestWS5_OverlayClientsPreDown_DeletesTable100Routes(t *testing.T) {
	gen := ws5Gen()
	iface := ws5Interface(t, "wgc0", entities.InterfaceRoleOverlayClients, entities.InterfaceModeServer, 51900)

	cmds, err := gen.GeneratePreDown(iface)
	if err != nil {
		t.Fatalf("GeneratePreDown(overlay_clients) error: %v", err)
	}
	joined := strings.Join(cmds, "\n")

	if !strings.Contains(joined, "ip route del 10.50.0.0/24 dev %i scope link table 100") {
		t.Errorf("overlay_clients PreDown must delete IPv4 table-100 route, got: %v", cmds)
	}
	if !strings.Contains(joined, "ip -6 route del fd50::/64 dev %i scope link table 100") {
		t.Errorf("overlay_clients PreDown must delete IPv6 table-100 route, got: %v", cmds)
	}
}

func TestWS5_OverlayClientsPreDown_IPv4Only_DefaultV6Route(t *testing.T) {
	gen := ws5Gen()
	iface := ws5Interface(t, "wgc0", entities.InterfaceRoleOverlayClients, entities.InterfaceModeServer, 51900)
	iface.Config.Address = []string{"10.60.0.1/24"} // no explicit IPv6 subnet

	cmds, err := gen.GeneratePreDown(iface)
	if err != nil {
		t.Fatalf("GeneratePreDown(overlay_clients ipv4-only) error: %v", err)
	}
	joined := strings.Join(cmds, "\n")
	// IPv4 table-100 delete always present.
	if !strings.Contains(joined, "ip route del 10.60.0.0/24 dev %i scope link table 100") {
		t.Errorf("expected IPv4 table-100 delete, got: %v", cmds)
	}
	// getFirstIPv6Subnet falls back to ::/0 when no IPv6 address is configured,
	// and PreDown emits the delete because the fallback is non-empty. This pins
	// that documented behaviour rather than asserting absence.
	if !strings.Contains(joined, "ip -6 route del ::/0 dev %i scope link table 100") {
		t.Errorf("expected default ::/0 IPv6 delete (getFirstIPv6Subnet fallback), got: %v", cmds)
	}
}

func TestWS5_OverlayClientsPostDown_ServerCleanup(t *testing.T) {
	gen := ws5Gen()
	iface := ws5Interface(t, "wgc0", entities.InterfaceRoleOverlayClients, entities.InterfaceModeServer, 51900)

	cmds, err := gen.GeneratePostDown(iface)
	if err != nil {
		t.Fatalf("GeneratePostDown(overlay_clients) error: %v", err)
	}
	joined := strings.Join(cmds, "\n")
	if !strings.Contains(joined, "iptables -t nat -D POSTROUTING") {
		t.Error("overlay_clients PostDown must delete the NAT POSTROUTING rule")
	}
}

// ---------------------------------------------------------------------------
// Firewall-integration wrappers on the generator.
// ---------------------------------------------------------------------------

func TestWS5_GeneratePostUpWithFirewall_OrdersDenyBeforeForward(t *testing.T) {
	gen := ws5Gen()
	iface := ws5Interface(t, "wg0", entities.InterfaceRoleServer, entities.InterfaceModeServer, 51820)

	access := []PeerAccessInfo{
		{
			Peer: &PeerInfo{ID: "p1", VPNIPv4: "10.50.0.9"},
			DeniedNetworks: []Network{
				{ID: "n1", NetworkCIDR: "192.168.77.0/24", Name: "prod"},
			},
			AccessRestrictions: []AccessRestriction{
				{NetworkID: "n2", AccessType: "ssh_only"},
			},
			NetworkMap: map[string]Network{
				"n2": {ID: "n2", NetworkCIDR: "192.168.88.0/24", Name: "mgmt"},
			},
		},
		{Peer: nil}, // nil peer must be skipped, not panic.
	}

	cmds, err := gen.GeneratePostUpWithFirewall(context.Background(), iface, access)
	if err != nil {
		t.Fatalf("GeneratePostUpWithFirewall error: %v", err)
	}

	denyIdx, fwdIdx := -1, -1
	for i, c := range cmds {
		if strings.Contains(c, "REJECT") && strings.Contains(c, "192.168.77.0/24") {
			denyIdx = i
		}
		if strings.Contains(c, "FORWARD -i %i -j ACCEPT") {
			fwdIdx = i
		}
	}
	if denyIdx == -1 {
		t.Fatal("expected a DENY rule for the denied network")
	}
	if fwdIdx == -1 {
		t.Fatal("expected a general FORWARD ACCEPT rule")
	}
	if denyIdx >= fwdIdx {
		t.Errorf("DENY rule (idx %d) must precede general FORWARD (idx %d)", denyIdx, fwdIdx)
	}
}

func TestWS5_GeneratePostDownWithFirewall_CleanupBeforeBase(t *testing.T) {
	gen := ws5Gen()
	iface := ws5Interface(t, "wg0", entities.InterfaceRoleServer, entities.InterfaceModeServer, 51820)

	access := []PeerAccessInfo{
		{
			Peer:           &PeerInfo{ID: "p1", VPNIPv4: "10.50.0.9"},
			DeniedNetworks: []Network{{ID: "n1", NetworkCIDR: "192.168.77.0/24"}},
		},
	}

	cmds, err := gen.GeneratePostDownWithFirewall(context.Background(), iface, access)
	if err != nil {
		t.Fatalf("GeneratePostDownWithFirewall error: %v", err)
	}
	if len(cmds) == 0 {
		t.Fatal("expected cleanup + base PostDown commands")
	}
	// First command should be the firewall cleanup (-D with error suppression).
	if !strings.Contains(cmds[0], "192.168.77.0/24") || !strings.Contains(cmds[0], "|| true") {
		t.Errorf("first PostDown command should be firewall cleanup, got: %s", cmds[0])
	}
}

func TestWS5_ValidateFirewallIntegration_DelegatesToGenerator(t *testing.T) {
	gen := ws5Gen()
	errs := gen.ValidateFirewallIntegration([]string{
		"iptables -A FORWARD -j ACCEPT",
		"echo not-a-rule",
	})
	if len(errs) == 0 {
		t.Error("expected at least one validation error for the non-iptables line")
	}
}

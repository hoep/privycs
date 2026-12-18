//go:build integration

package main

import (
	"context"
	"strconv"
	"testing"
)

// TestPeerTCPTunnelAnnounced: a TCP tunnel set up on the NAT Traversal page
// (tcp_tunnels, per WireGuard interface) is announced in the client NAT info
// of that interface's peers -- also with STUN and TURN off -- and disappears
// when it is disabled. Before v0.9.6.1 only the per-site setting was read and
// the info was dropped whenever STUN and TURN were off.
func TestPeerTCPTunnelAnnounced(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()
	const agentID = "nat-tunnel-agent-01"
	if _, err := db.ExecContext(ctx, `INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ($1, $2)`, agentID, "nat-tunnel-host"); err != nil {
		t.Fatalf("seed agent: %v", err)
	}
	var ifaceID, otherIfaceID, peerID int
	if err := db.QueryRowContext(ctx, `
		INSERT INTO wireguard_interfaces (agent_id, interface_name, interface_type, interface_role, interface_mode, listen_port, public_key, address, status)
		VALUES ($1, 'wgtun0', 'wireguard', 'server', 'server', 51820, 'pubkey-tun-0', '10.77.0.1/24', 'active') RETURNING id`, agentID).Scan(&ifaceID); err != nil {
		t.Fatalf("seed interface: %v", err)
	}
	if err := db.QueryRowContext(ctx, `
		INSERT INTO wireguard_interfaces (agent_id, interface_name, interface_type, interface_role, interface_mode, listen_port, public_key, address, status)
		VALUES ($1, 'wgtun1', 'wireguard', 'server', 'server', 51821, 'pubkey-tun-1', '10.77.1.1/24', 'active') RETURNING id`, agentID).Scan(&otherIfaceID); err != nil {
		t.Fatalf("seed other interface: %v", err)
	}
	if err := db.QueryRowContext(ctx, `
		INSERT INTO wireguard_peers (interface_id, public_key, peer_name, allowed_ips, peer_type)
		VALUES ($1, 'pubkey-peer-0', 'laptop', '10.77.0.2/32', 'client') RETURNING id`, ifaceID).Scan(&peerID); err != nil {
		t.Fatalf("seed peer: %v", err)
	}
	pid := strconv.Itoa(peerID)

	// STUN and TURN off: only a TCP tunnel can make the info non-empty.
	off := false
	if _, err := g.UpdateNATTraversalConfig(ctx, &NATTraversalConfigUpdateRequest{STUNEnabled: &off, TURNEnabled: &off}); err != nil {
		t.Fatalf("disable STUN/TURN: %v", err)
	}
	if cfg, err := g.GetNATTraversalConfig(ctx); err != nil || cfg == nil || cfg.STUNEnabled || cfg.TURNEnabled {
		t.Fatalf("STUN/TURN must be off for this test: %+v %v", cfg, err)
	}

	if info := g.buildNATTraversalInfo(ctx, agentID, pid, "vpn.example.test"); info != nil {
		t.Fatalf("no tunnel, no STUN/TURN: want nil, got %+v", info)
	}

	// A tunnel on ANOTHER interface of the site is not this peer's tunnel.
	if _, err := db.ExecContext(ctx, `INSERT INTO tcp_tunnels (agent_id, interface_id, interface_name, tcp_port, wg_port, enabled) VALUES ($1, $2, 'wgtun1', 18500, 51821, true)`, agentID, otherIfaceID); err != nil {
		t.Fatalf("seed other tunnel: %v", err)
	}
	if info := g.buildNATTraversalInfo(ctx, agentID, pid, "vpn.example.test"); info != nil {
		t.Fatalf("tunnel of another interface must not be announced: %+v", info)
	}

	if _, err := db.ExecContext(ctx, `INSERT INTO tcp_tunnels (agent_id, interface_id, interface_name, tcp_port, wg_port, enabled) VALUES ($1, $2, 'wgtun0', 18443, 51820, true)`, agentID, ifaceID); err != nil {
		t.Fatalf("seed tunnel: %v", err)
	}
	info := g.buildNATTraversalInfo(ctx, agentID, pid, "vpn.example.test")
	if info == nil || info.TCPTunnelPort != 18443 || info.TCPTunnelHost != "vpn.example.test" || info.STUNServer != "" {
		t.Fatalf("tunnel of the peer's interface must be announced: %+v", info)
	}

	if _, err := db.ExecContext(ctx, `UPDATE tcp_tunnels SET enabled = false WHERE interface_id = $1`, ifaceID); err != nil {
		t.Fatal(err)
	}
	if info := g.buildNATTraversalInfo(ctx, agentID, pid, "vpn.example.test"); info != nil {
		t.Fatalf("disabled tunnel must not be announced: %+v", info)
	}
}

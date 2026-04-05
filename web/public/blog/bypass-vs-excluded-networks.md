# Bypass Networks vs Excluded Networks: Two Routing Strategies, Very Different Security Models

Your VPN client connects and routes all traffic through the tunnel. But you need some traffic to go around the VPN -- maybe banking websites that block foreign IPs, or local network printers that are not reachable through the tunnel.

There are two ways to do this in Privycs, and they are fundamentally different in where the routing decision happens, what traffic stays encrypted, and what your real IP is exposed to.

Choosing the wrong one does not just affect routing. It affects your security model.

---

## The Two Approaches

### Excluded Networks (Client-Side)

Excluded Networks remove destinations from the VPN tunnel entirely. The client's operating system routes packets directly to the internet through the local network interface, bypassing the VPN completely.

```
Client Device
    ├── VPN Tunnel → Agent → Exit Point → Internet (VPN traffic)
    └── Local Interface → ISP → Internet (excluded traffic)
```

**How it works per protocol:**

- **WireGuard**: Omitted from `AllowedIPs`. If `AllowedIPs = 0.0.0.0/0` routes everything, excluding `203.0.113.0/24` means setting `AllowedIPs` to the complement (all ranges except that one).
- **OpenVPN**: Uses `net_gateway` directive to push routes that bypass the tunnel.
- **IPSec**: Traffic selectors exclude the specified networks.

**Key property**: Traffic to excluded networks **never enters the VPN tunnel**. It goes directly from the client to the destination through the client's ISP.

### Bypass Networks (Agent-Side)

Bypass Networks keep traffic inside the VPN tunnel but route it out through the agent's standard internet connection instead of through the overlay exit point.

```
Client Device
    └── VPN Tunnel → Agent
                      ├── Overlay Exit (e.g., Mullvad) → Internet (overlay traffic)
                      └── Agent's eth0 → Internet (bypassed traffic)
```

**How it works**: The agent receives all traffic through the WireGuard tunnel. For packets destined to bypass networks, the agent applies a routing rule that sends them out through `eth0` instead of forwarding them into the overlay provider's network namespace.

**Key property**: Traffic to bypass networks **travels through the VPN tunnel** from client to agent. The client's real IP is never exposed to the destination. The destination sees the agent's public IP.

---

## The Security Difference

This is where the distinction matters most:

| Property | Excluded Networks | Bypass Networks |
|----------|------------------|-----------------|
| **Client IP visible to destination** | Yes -- client's real ISP IP | No -- agent's server IP |
| **Traffic encrypted client-to-agent** | No -- bypasses tunnel entirely | Yes -- inside WireGuard tunnel |
| **ISP sees destination** | Yes -- plaintext routing through ISP | No -- ISP only sees WireGuard traffic |
| **Works without overlay** | Yes -- any VPN setup | Only with overlay_clients interfaces |
| **Configuration location** | Client device (AllowedIPs) | Agent server (routing rules) |
| **Client OS involvement** | OS routing table | Transparent to client |

### When Excluded Networks Are Dangerous

If you exclude your banking website from the VPN:
- Your ISP sees that you visit `bank.example.com`
- The bank sees your real IP address (which is fine, that is what you want)
- But: **any surveillance on your local network also sees this traffic**

If you are on a coffee shop WiFi, an attacker on the same network can see your excluded traffic. The VPN protects everything except the excluded destinations.

### When Bypass Networks Are Safer

If you bypass your banking website through the agent:
- Your ISP sees only encrypted WireGuard traffic (no destinations visible)
- The bank sees the agent's IP address (a server IP, not your ISP IP)
- Local network attackers see nothing -- all traffic is inside the tunnel
- The agent routes the traffic out through its own internet connection

The trade-off: the bank sees a server IP instead of your home IP. Most banks accept this. Some might flag it as suspicious if the server is in a different country than your usual location.

---

## When to Use Each

### Use Excluded Networks When:

- **Local LAN access**: You need to reach printers, NAS devices, or other devices on your local network that are not routable through the VPN
- **Performance-critical local services**: Video conferencing that needs the lowest possible latency and cannot tolerate the VPN hop
- **Client-side applications that require the real local IP**: Some P2P applications, gaming, or local service discovery protocols

**Example configuration:**
```
Excluded Networks:
  192.168.1.0/24    # Home LAN
  10.0.0.0/8        # Office LAN (if not using VPN for office access)
```

### Use Bypass Networks When:

- **Banking and financial services**: Need to avoid foreign IP blocks but want traffic encrypted between client and agent
- **Streaming services**: Want to use the agent's geographic location instead of the overlay exit's location
- **Government services**: Portals that restrict access by IP country but should not see your residential IP
- **Any service where you want the agent's IP instead of the overlay exit's IP**

**Example configuration:**
```
Bypass Networks:
  203.0.113.0/24    # Banking service IP range
  198.51.100.0/24   # Streaming service that should use agent geo
```

---

## Configuring in Privycs

### Excluded Networks

Excluded Networks are configured per peer and affect the client's WireGuard configuration:

1. Navigate to **VPN** > **WireGuard** > **Peers**
2. Edit the peer
3. In the **Split Tunnel** section, add networks to **Excluded Networks**
4. The client must re-download the configuration (AllowedIPs changes)

For OpenVPN, excluded networks are pushed as routes with `net_gateway`. For IPSec, they modify the traffic selectors.

**Important**: Changing excluded networks requires the client to update their configuration. This is a client-side change.

### Bypass Networks

Bypass Networks are configured per peer on overlay_clients interfaces:

1. Navigate to **VPN** > **WireGuard** > **Peers** (or edit via the Unified view)
2. Edit a peer on an `overlay_clients` interface
3. In the **Bypass Networks** section, add CIDR ranges
4. Changes take effect immediately -- no client reconfiguration needed

The agent applies ip rules that route traffic to bypass destinations through `eth0` instead of the overlay namespace. The client does not know this is happening -- from the client's perspective, all traffic goes through the VPN tunnel.

---

## Combining Both

You can use both on the same peer. Common pattern:

```
Excluded Networks:
  192.168.1.0/24      # Local LAN (printers, NAS)

Bypass Networks:
  203.0.113.0/24      # Banking (encrypted to agent, exits via agent eth0)
  198.51.100.0/24     # Streaming (use agent geo, not exit geo)
```

Traffic flow:
- **192.168.1.x**: Never enters tunnel, goes directly to local LAN
- **203.0.113.x**: Enters tunnel, exits via agent's eth0 (not overlay)
- **Everything else**: Enters tunnel, exits via overlay provider (e.g., Mullvad)

---

## The DNS Angle

There is a subtle interaction with DNS:

- **Excluded Networks**: DNS queries for excluded destinations may still go through the VPN's DNS server, leaking the domain name even if the traffic is excluded. To prevent this, configure per-domain DNS exclusions or use the client's local DNS for excluded domains.
- **Bypass Networks**: DNS queries always go through the VPN (because all traffic enters the tunnel). The DNS response comes through the VPN's DNS server, and only the subsequent data traffic is bypassed at the agent. No DNS leak occurs.

This is another reason bypass networks are generally safer from a privacy perspective -- DNS resolution always happens inside the encrypted tunnel.

---

## Summary

**Excluded Networks** are a client-side routing decision. Traffic never enters the VPN. Fast, simple, but exposes the client's real IP and local network traffic to surveillance.

**Bypass Networks** are an agent-side routing decision. Traffic travels encrypted through the VPN tunnel to the agent, which then routes it out through its own internet connection instead of the overlay exit. The client's real IP is never exposed. The destination sees the agent's IP.

Choose excluded networks for local LAN access. Choose bypass networks for everything else where you need traffic to avoid the overlay exit but still want the security of the encrypted tunnel.

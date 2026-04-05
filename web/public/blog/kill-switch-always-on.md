# Kill Switch and Always-On VPN: Preventing Traffic Leaks When the Tunnel Drops

Your VPN tunnel drops for three seconds. Maybe the WireGuard handshake timed out. Maybe the agent restarted. Maybe your WiFi switched access points. During those three seconds, every application on your device sends packets directly through your ISP. Your real IP address is exposed to every destination. DNS queries go to your ISP's resolver. Three seconds is enough for a browser to complete a dozen requests, leaking your identity to every tracker on every open tab.

A kill switch prevents this. When the VPN tunnel is down, all traffic is blocked. No packets leave the device except through the VPN. The connection is either encrypted or it is nothing.

---

## What Happens Without a Kill Switch

The failure mode is silent:

1. VPN tunnel drops (handshake timeout, server restart, network switch)
2. Operating system falls back to the default route (your ISP)
3. Applications continue sending traffic, unaware the VPN is gone
4. DNS queries go to your ISP's resolver (DNS leak)
5. HTTP requests expose your real IP to destination servers
6. WebRTC in browsers may expose your local IP
7. VPN reconnects after 5-30 seconds
8. You never noticed anything happened

Most users never know their traffic leaked. The VPN client shows "reconnecting" for a few seconds, then "connected" again. Nothing in the UI indicates that traffic was unprotected during the gap.

---

## How Kill Switch Works Per Platform

Each operating system has different mechanisms for blocking non-VPN traffic. Privycs implements the appropriate method for each platform.

### Linux: iptables

On Linux, the kill switch uses iptables rules to block all traffic except:
- Traffic to the VPN gateway (to maintain the WireGuard handshake)
- Traffic on the WireGuard interface itself
- Loopback traffic (localhost)

```bash
# Block all outbound traffic
iptables -A OUTPUT -j DROP

# Allow loopback
iptables -I OUTPUT -o lo -j ACCEPT

# Allow traffic to VPN gateway
iptables -I OUTPUT -d <gateway-ip> -p udp --dport 51820 -j ACCEPT

# Allow traffic on the WireGuard interface
iptables -I OUTPUT -o wg0 -j ACCEPT

# Allow established connections (for the WireGuard handshake)
iptables -I OUTPUT -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT
```

These rules are applied when the kill switch is enabled and removed when it is disabled. If the WireGuard interface goes down, the `OUTPUT -o wg0` rule stops matching, and the `DROP` rule catches everything.

### macOS: pf (Packet Filter)

macOS uses the `pf` firewall with an anchor that Privycs manages:

```
# /etc/pf.anchors/privycs-killswitch
block drop all
pass on lo0 all
pass out proto udp to <gateway-ip> port 51820
pass on utun3 all
```

The anchor is loaded into the active pf configuration. When the VPN disconnects, traffic on `utun3` stops, and the `block drop all` rule prevents any traffic from leaving.

### Windows: WFP (Windows Filtering Platform)

Windows uses the Windows Filtering Platform API to create firewall rules at the kernel level:

- Block all outbound traffic at the network layer
- Permit traffic to the VPN gateway endpoint
- Permit traffic on the WireGuard tunnel adapter
- Permit loopback traffic

WFP rules persist across network changes and application restarts. They are more reliable than Windows Firewall rules because they operate at a lower level.

### iOS: Network Extension API

iOS provides built-in kill switch functionality through the Network Extension framework:

```swift
tunnelProvider.protocolConfiguration.includeAllNetworks = true
tunnelProvider.protocolConfiguration.excludeLocalNetworks = true
```

`includeAllNetworks = true` tells iOS to route ALL traffic through the VPN tunnel. If the tunnel is down, traffic is blocked. `excludeLocalNetworks = true` allows local network access (AirPrint, AirDrop) while keeping internet traffic locked to the VPN.

This is the most reliable kill switch implementation because it is enforced by the operating system itself, not by firewall rules that could be bypassed.

### Android: VpnService API

Android's VPN API provides a similar mechanism:

```java
builder.setBlockNonVpnTraffic(true);
// or equivalently, the system setting:
// Settings.Secure.ALWAYS_ON_VPN_LOCKDOWN = true
```

When set, Android blocks all traffic that does not go through the VPN. This works even if the VPN app crashes -- the OS enforces the block independently.

---

## Always-On VPN

Kill switch blocks traffic when the tunnel drops. Always-On VPN ensures the tunnel is always up -- or trying to reconnect.

### Auto-Connect Triggers

Privycs Connect can automatically establish the VPN tunnel based on network events:

| Trigger | Description | Use Case |
|---------|-------------|----------|
| **App start** | Connect VPN when the client starts | Laptops that should always be on VPN |
| **Untrusted WiFi** | Connect when joining a WiFi network not on the trusted list | Coffee shops, hotels, airports |
| **Cellular** | Connect when on mobile data | Mobile devices on carrier networks |
| **Ethernet** | Connect when on wired network | Office desktops (optional) |
| **Network change** | Reconnect when the network interface changes | WiFi to cellular handoff |

### Trusted Network Detection

Not every network needs VPN protection. Your office network might be trusted. Your home WiFi might be trusted. Privycs lets you define trusted networks by:

- **SSID**: WiFi network name (e.g., "CorpNet-5G")
- **BSSID**: WiFi access point MAC address (more reliable than SSID)
- **Subnet**: Network address range (e.g., "192.168.1.0/24")

When connected to a trusted network, the VPN disconnects automatically (or stays connected but without the kill switch). When you leave the trusted network, the VPN reconnects.

---

## Kill Switch + Bypass Networks

There is an important interaction between the kill switch and bypass networks:

**Bypass networks** route specific traffic through the agent's eth0 instead of the overlay exit. The traffic still goes through the WireGuard tunnel -- it is encrypted between client and agent.

**Kill switch** blocks all traffic that does not go through the WireGuard tunnel.

These two features are compatible: bypass network traffic goes through the tunnel (satisfying the kill switch) and exits through the agent's internet connection (bypassing the overlay). The kill switch does not interfere with bypass networks.

**Excluded networks** are different. Excluded networks remove destinations from the tunnel entirely. The kill switch would block this traffic because it does not go through the VPN interface. If you use excluded networks (e.g., for local LAN access), the kill switch must allow those destinations explicitly.

Privycs handles this automatically: when both kill switch and excluded networks are configured, the firewall rules include exceptions for the excluded CIDR ranges.

---

## Configuring Kill Switch

### In the Dashboard

For Connect clients and managed devices:

1. Navigate to **VPN** > **WireGuard** > **Peers**
2. Edit the peer
3. Enable **Kill Switch**
4. Optionally enable **Always-On VPN**
5. Configure trusted networks (if using Always-On)
6. Save

The settings are pushed to the Connect client on next sync.

### In the Client Configuration

For standalone WireGuard configurations, the kill switch is implemented via PostUp/PostDown scripts:

```ini
[Interface]
PrivateKey = ...
Address = 10.100.113.2/32
DNS = 10.100.10.150

PostUp = iptables -I OUTPUT ! -o %i -m mark ! --mark $(wg show %i fwmark) -m addrtype ! --dst-type LOCAL -j REJECT
PreDown = iptables -D OUTPUT ! -o %i -m mark ! --mark $(wg show %i fwmark) -m addrtype ! --dst-type LOCAL -j REJECT
```

This iptables rule rejects all traffic that does not go through the WireGuard interface (`%i`), except traffic with the WireGuard fwmark (which is the handshake traffic to the gateway) and local traffic.

---

## Testing the Kill Switch

### Verify It Works

1. Connect to VPN with kill switch enabled
2. Check your IP: `curl ifconfig.me` -- should show VPN exit IP
3. Stop the WireGuard interface: `wg-quick down wg0`
4. Try again: `curl ifconfig.me` -- should timeout or be rejected
5. Restart WireGuard: `wg-quick up wg0`
6. Check again: `curl ifconfig.me` -- should show VPN exit IP

If step 4 returns your real IP instead of timing out, the kill switch is not working.

### Common Failures

| Symptom | Cause | Fix |
|---------|-------|-----|
| Traffic leaks during reconnect | Kill switch rules removed too early | Use PreDown instead of PostDown for rule removal |
| Local network inaccessible | Kill switch blocks LAN traffic | Add excluded networks for your LAN subnet |
| VPN cannot reconnect | Kill switch blocks handshake traffic | Ensure gateway IP is in the allow list |
| DNS fails completely | Kill switch blocks DNS to non-VPN servers | Ensure DNS is set to VPN DNS server |

---

## The Cost of Always-On

Always-On VPN with kill switch has trade-offs:

- **Battery**: Maintaining a VPN tunnel consumes power. WireGuard is efficient (1-2% battery impact), but it is not zero.
- **Latency**: All traffic goes through the VPN, adding one hop. For nearby servers, this adds 5-20ms. For distant servers, it can add more.
- **Reliability dependency**: If your VPN server goes down, your internet goes down (by design -- that is what the kill switch does).
- **Troubleshooting**: Network issues become VPN issues. "The internet is not working" might mean "the VPN tunnel is not connecting."

These are acceptable trade-offs for users who prioritize privacy and security. For users who prioritize convenience, the kill switch can be disabled while keeping the VPN connected by default.

The right configuration depends on the threat model. If you are protecting against casual surveillance (ISP tracking, coffee shop sniffing), Always-On without kill switch is sufficient. If you are protecting against targeted surveillance or operating in a hostile network environment, kill switch is essential.

# NAT Traversal Without a Public IP: How Privycs Connect Punches Through Firewalls

You installed WireGuard on your home server. You gave a friend the config. It does not connect. The reason: your ISP puts you behind Carrier-Grade NAT (CGNAT), and your server has no public IP address. WireGuard cannot accept incoming connections because the packets never reach your machine.

This is not an edge case. CGNAT is standard on most mobile carriers and increasingly common on residential ISPs. IPv4 addresses are exhausted. Your server's "public IP" is actually shared with dozens of other subscribers behind a NAT gateway you do not control.

Privycs Connect solves this with a built-in NAT traversal system that works without opening ports, without a static IP, and without paying for a VPN relay service.

---

## Why Standard WireGuard Fails Behind NAT

WireGuard is a peer-to-peer protocol. Each peer needs to know the other's endpoint -- an IP address and port where packets can be delivered. When both peers have public IPs, this is straightforward. When one or both peers are behind NAT, three problems emerge:

### Problem 1: No Inbound Path

NAT translates your internal IP to a shared external IP. Outbound packets work because the NAT gateway creates a mapping. But inbound packets from unknown sources are dropped -- there is no mapping to translate them back.

Your WireGuard server sends `Endpoint = 203.0.113.50:51820` in the config. The client sends a packet to that address. The ISP's CGNAT gateway drops it because port 51820 was never opened from the inside.

### Problem 2: Mapping Timeout

Even when a NAT mapping exists (because the server sent a packet first), it expires. UDP mappings typically last 30-120 seconds depending on the NAT implementation. If WireGuard's keepalive interval is longer than the mapping timeout, the tunnel silently dies.

### Problem 3: Symmetric NAT

The worst case. Symmetric NAT assigns a different external port for every destination. A packet sent to server A gets external port 40000. A packet sent to server B gets external port 40001. There is no way to predict the port, and hole-punching techniques that work with cone NAT fail here.

---

## How Privycs NAT Traversal Works

Privycs runs a NAT traversal coordination server on the gateway. It does not relay VPN traffic -- it helps peers discover each other's addresses and establish a direct connection.

### The Coordination Flow

```
1. Agent starts behind NAT
   → Connects to gateway via WebSocket (outbound, always works)
   → Reports: "I am agent-home, my local IP is 192.168.1.50:51820"

2. Gateway observes the connection
   → Sees the agent's NAT-translated address: 100.64.0.17:48392
   → Stores both the local and external address

3. Client wants to connect to agent-home
   → Asks gateway: "Where is agent-home?"
   → Gateway responds: "External: 100.64.0.17:48392, Local: 192.168.1.50:51820"

4. Client sends packets to the external address
   → Simultaneously, gateway tells agent to send a packet to the client
   → Both sides punch holes in their respective NATs
   → Direct connection established
```

### Credential-Based Authentication

The NAT traversal server does not accept anonymous requests. Every agent authenticates with credentials issued during enrollment:

- **TURN-style credentials**: Time-limited, derived from a shared secret between the agent and gateway
- **Credential rotation**: Credentials are refreshed automatically on each WebSocket reconnection
- **IP binding**: Credentials are optionally bound to the agent's known IP range

This prevents unauthorized users from probing your NAT traversal server to discover agent endpoints.

---

## The Three NAT Types and How Privycs Handles Each

### Full Cone NAT (Easy)

Once an internal host sends a packet to any external address, any external host can send packets back to the mapped address. Hole punching works on the first try.

**Privycs approach**: Single packet from the agent creates the mapping. Client connects directly.

### Restricted Cone NAT (Medium)

The NAT only accepts packets from external addresses that the internal host has previously contacted. The client must be "introduced" first.

**Privycs approach**: Gateway instructs both sides to send packets to each other simultaneously. Both NATs see the outbound packet and create a mapping. The next inbound packet matches the mapping and gets through.

### Symmetric NAT (Hard)

Each destination gets a different mapping. Prediction is unreliable. Direct hole punching often fails.

**Privycs approach**: Falls back to relay mode through the gateway. The agent maintains a persistent WebSocket connection. VPN packets are encapsulated in the WebSocket stream. Performance is reduced (additional encryption overhead, TCP head-of-line blocking), but connectivity is guaranteed.

---

## Persistent Keepalive and Mapping Refresh

WireGuard's `PersistentKeepalive` setting sends a packet every N seconds to keep the NAT mapping alive. The default in most configs is 25 seconds, which is conservative enough for most NATs.

Privycs sets this automatically based on NAT type detection:

| NAT Type | Keepalive Interval | Reason |
|----------|-------------------|--------|
| Full Cone | 25 seconds | Standard, conservative |
| Restricted Cone | 20 seconds | Some restricted NATs have shorter timeouts |
| Symmetric (relayed) | 15 seconds | WebSocket keepalive, prevent idle timeout |
| No NAT (public IP) | Disabled | Not needed, reduces noise |

The Connect client monitors handshake timestamps and automatically increases the keepalive frequency if it detects missed handshakes -- a sign that the NAT mapping is expiring too quickly.

---

## Port Prediction and Birthday Attack Mitigation

Some NAT traversal systems use port prediction to guess the external port assigned by symmetric NAT. This involves sending multiple packets and observing the pattern of assigned ports (sequential, random, etc.).

Privycs does not rely on port prediction for two reasons:

1. **Reliability**: Port prediction works maybe 60% of the time. Privycs needs to work 100% of the time.
2. **Security**: Port prediction sends packets to many ports, which looks like a port scan. Some ISPs and firewalls flag this behavior.

Instead, Privycs uses the relay fallback for symmetric NAT. The performance cost is measurable (10-20% throughput reduction, 5-15ms additional latency) but the reliability is absolute.

---

## Configuring NAT Traversal

### On the Gateway

NAT traversal is enabled by default. The coordination server runs on the same port as the management WebSocket:

1. Navigate to **Settings** > **NAT Traversal**
2. **Enable NAT Traversal Server**: On (default)
3. **Relay Mode**: Allow relay for symmetric NAT (default: enabled)
4. **Credential TTL**: How long agent credentials are valid (default: 24 hours)
5. **Max Relay Connections**: Limit concurrent relayed connections (default: 100)

### On the Agent

The Connect client handles NAT traversal automatically:

```bash
# Enrollment automatically configures NAT traversal
privycs-connect enroll --token YOUR_TOKEN --gateway app.privycs.com

# The client detects NAT type on startup
# No manual configuration needed
```

After enrollment, the client:
1. Detects the local NAT type
2. Connects to the gateway WebSocket
3. Receives NAT traversal credentials
4. Establishes the WireGuard tunnel using the appropriate strategy
5. Monitors connection health and re-punches if needed

---

## Troubleshooting NAT Issues

| Symptom | Likely Cause | Solution |
|---------|-------------|----------|
| Tunnel established but dies after 2 minutes | NAT mapping timeout shorter than keepalive | Reduce PersistentKeepalive to 15 seconds |
| Cannot connect at all | Symmetric NAT with relay disabled | Enable relay mode in gateway settings |
| High latency spikes | Relayed connection through gateway | Check if direct connection is possible (switch ISP, use IPv6) |
| Works on WiFi, fails on mobile data | Mobile carrier uses symmetric NAT | Relay mode handles this automatically |
| Connection drops during network switch | WiFi to mobile handoff breaks NAT mapping | Connect client re-establishes automatically on network change |

---

## The IPv6 Escape Hatch

IPv6 eliminates NAT entirely. Every device gets a globally routable address. If both the server and client have IPv6, NAT traversal is unnecessary.

Privycs Connect prefers IPv6 when available:

1. Check if the gateway has an AAAA DNS record
2. Check if the client has IPv6 connectivity
3. If both: connect via IPv6, skip NAT traversal entirely
4. If not: fall back to IPv4 with NAT traversal

As IPv6 adoption increases, NAT traversal becomes less relevant. But until every ISP, every mobile carrier, and every corporate firewall supports IPv6 -- which is years away -- NAT traversal remains essential for reliable VPN connectivity.

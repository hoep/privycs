# Privacy Overlay Routing: How Multi-Hop VPN Keeps Your Real IP Hidden

Your VPN encrypts your traffic. But does it hide where it came from?

If your VPN server sits in your own data center, every connection leaving that server carries your organization's IP address. Your ISP sees the encrypted tunnel. The destination sees your server. And anyone watching the exit point can correlate traffic patterns back to you.

Privacy Overlay Routing changes that equation entirely.

---

## The Problem With Traditional VPN Exit Points

Picture a standard VPN setup: your users connect to your VPN server, and that server forwards their traffic to the internet. Simple. Effective for access control. Terrible for privacy.

Here is what the world sees:

- **Your ISP** sees encrypted traffic flowing between your users and your VPN server
- **The VPN server's ISP** sees all outbound traffic from your server's IP
- **Destination websites** see your server's IP address on every request
- **Network observers** can correlate timing patterns between incoming VPN connections and outgoing traffic

For many organizations, this is fine. You are protecting access to internal resources, not hiding from nation-state adversaries.

But for some -- journalists, activists, organizations operating in hostile environments, or companies that simply believe in privacy as a principle -- this is not enough.

---

## What Privacy Overlay Routing Actually Does

Privycs implements a multi-hop architecture that separates the "who connected" from the "where traffic exits."

### The Shield Layer

The first hop is your Privycs server. Users connect here via WireGuard, OpenVPN, or IPSec. This is the Shield -- it authenticates users, enforces policies, and manages access control.

But unlike a traditional VPN, the Shield does not send traffic directly to the internet.

### The Overlay Layer

Traffic from the Shield is forwarded through a second VPN tunnel to a commercial VPN provider. This is the Overlay. The traffic exits to the internet from the provider's infrastructure, carrying the provider's IP address -- not yours.

The result:

- **Your ISP** sees encrypted traffic to your VPN server (same as before)
- **The commercial provider** sees encrypted traffic from your server, but cannot see the original user or decrypt the content
- **Destination websites** see the commercial provider's IP address
- **No single point** has the complete picture

### Network Namespace Isolation

This is where Privycs goes beyond a simple proxy chain. Each overlay connection runs inside its own Linux network namespace. This is not just process isolation -- it is kernel-level network stack isolation.

What does that mean in practice?

- Traffic from one overlay cannot leak into another
- If one provider connection drops, traffic does not accidentally route through your server's default gateway
- DNS queries are isolated per namespace -- no DNS leaks between overlays
- Even a compromised process inside one namespace cannot see traffic from others

Think of it as giving each overlay connection its own virtual network card, its own routing table, and its own DNS resolver. Because that is exactly what it is.

---

## How It Works in Practice

### Setting Up an Overlay

In the Privycs dashboard, you configure an overlay interface:

1. Select a commercial VPN provider (or bring your own WireGuard endpoint)
2. Enter the provider's configuration (endpoint, keys, allowed IPs)
3. Assign the overlay to specific users or groups
4. Define which traffic routes through the overlay versus direct

Privycs creates the network namespace, establishes the tunnel, configures routing rules, and monitors the connection health -- all automatically.

### Traffic Flow

Here is what happens when a user browses the web through an overlay:

1. User's device encrypts traffic and sends it to the Privycs Shield server
2. Shield server receives the packet, applies firewall rules and DNS policies
3. The packet enters the overlay's network namespace
4. Inside the namespace, it is encrypted again and sent to the commercial provider
5. The provider decrypts and forwards to the destination
6. The response follows the reverse path

Two layers of encryption. Two separate trust boundaries. No single point of failure for privacy.

### Multi-Provider Strategies

You are not limited to one overlay. Privycs supports multiple overlay connections simultaneously:

- **Geographic diversity:** Route European traffic through a European provider, US traffic through a US provider
- **Redundancy:** If one provider goes down, traffic fails over to another
- **Separation of concerns:** Different teams or projects can use different exit points
- **Risk distribution:** Spread your traffic across providers so no single one sees your full traffic pattern

---

## Why Not Just Use a Commercial VPN Directly?

Fair question. If privacy is the goal, why not just hand everyone a Mullvad account and call it a day?

Because you lose everything else:

- **No centralized access control.** You cannot revoke a user's VPN access when they leave the company.
- **No DNS filtering.** You cannot enforce internal DNS resolution or block malicious domains.
- **No monitoring.** You have no visibility into who is connected, from where, or how much bandwidth they are using.
- **No integration.** Commercial VPNs do not connect to your internal network. They are exit-only.
- **No policy enforcement.** You cannot say "this group gets overlay routing, that group gets direct access."

Privycs gives you the privacy benefits of a commercial VPN exit with the management capabilities of an enterprise VPN platform. Both layers. One system.

---

## The Architecture in Detail

### Shield Interfaces

Shield interfaces are your user-facing VPN endpoints. They support all three protocols (WireGuard, OpenVPN, IPSec) and handle:

- User authentication and authorization
- Device posture checks
- Firewall rule enforcement
- DNS policy application
- Traffic classification (what goes through the overlay, what goes direct)

### Overlay Interfaces

Overlay interfaces are outbound tunnels to external providers. Each one:

- Runs in an isolated network namespace
- Has its own routing table and DNS configuration
- Monitors connection health with configurable checks
- Supports automatic reconnection and failover
- Reports bandwidth and latency metrics to the dashboard

### The Routing Decision

When a packet arrives from a user, Privycs decides where it goes:

- **Internal resources:** Routed directly to internal networks (never through the overlay)
- **Overlay-designated traffic:** Forwarded into the overlay namespace for multi-hop exit
- **Direct internet access:** Exits from the server's own connection (if configured)

This split-routing is configurable per user, per group, or per destination network.

---

## Real-World Use Cases

### Journalism Organizations

Reporters in hostile environments connect to the Shield. Their traffic exits through commercial VPN providers in neutral countries. Even if the Privycs server is seized, the traffic logs show connections to a commercial VPN -- not to the websites the journalists visited.

### Corporate Privacy

A company wants employees to browse the web without revealing the corporate IP range. Overlay routing makes all web traffic appear to come from a commercial provider, while internal application access goes direct.

### Regulatory Compliance

Some regulations require that certain data never transits specific jurisdictions. Overlay routing lets you choose exit points in compliant regions while maintaining centralized management.

### Research and Competitive Intelligence

Market research teams need to access public websites without revealing their corporate identity. Overlay routing provides clean, non-attributable exit points.

---

## What Makes This Different From Tor

Tor provides anonymity through a network of volunteer-run relays. It is excellent for individual anonymity but impractical for organizations:

- Tor is slow (multiple relay hops add significant latency)
- Many websites block Tor exit nodes
- You cannot choose your exit location reliably
- There is no centralized management for enterprise use
- Traffic patterns can still be correlated at entry and exit

Privycs Overlay Routing gives you the privacy benefits of multi-hop routing with the performance and manageability of a commercial VPN infrastructure. You pick your providers. You control the routing. You manage the users.

---

## Getting Started With Overlay Routing

1. Deploy your Privycs server
2. Create a Shield interface for user connections
3. Add an Overlay interface with your chosen provider's credentials
4. Link the overlay to users or groups who need privacy routing
5. Monitor connection health and traffic patterns from the dashboard

From your users' perspective, nothing changes. They connect to the same VPN. Their traffic just takes a more private path to the internet.

Your IP stays hidden. Your management stays centralized. Your privacy stays intact.

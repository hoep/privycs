# Connect Two Sites in Three Steps: The Site-to-Site VPN Wizard

Connecting two office networks used to be a project. Not a task -- a project. With meetings, network diagrams, compatibility checks, key exchanges, and at least one late night troubleshooting why packets were not flowing.

It does not have to be that way.

Privycs includes a site-to-site wizard that connects two networks in three steps. Not three days. Not three hours. Three steps.

---

## Why Site-to-Site VPN Still Matters

In an era of cloud everything, you might wonder why anyone still needs to connect physical sites. The answer is simple: not everything lives in the cloud.

- **Manufacturing facilities** have control systems that cannot leave the local network
- **Retail locations** need access to headquarters inventory systems
- **Branch offices** share file servers, printers, and internal applications
- **Data centers** replicate databases between geographic locations
- **Development teams** need access to test environments in another office

Cloud connectivity solves some of these problems. Site-to-site VPN solves all of them, and it does so without depending on a third-party service for your inter-office communication.

---

## The Traditional Pain

Setting up a site-to-site VPN typically involves:

1. **Choosing a protocol** and hoping both sides support the same version
2. **Generating keys or certificates** and securely transferring them between sites
3. **Configuring network addressing** (what subnets exist on each side, what should be routed)
4. **Writing firewall rules** to allow VPN traffic and inter-site routing
5. **Setting up routing tables** on both sides so traffic finds the right tunnel
6. **Testing connectivity** and troubleshooting the inevitable "it works from one side but not the other" problem
7. **Documenting everything** so the next person can understand what was done

Each of these steps has sub-steps. Each sub-step has potential failure points. The whole process assumes you know what you are doing, and even then, it takes hours at minimum.

---

## Three Steps. Seriously.

### Step 1: Select the Sites

In the Privycs dashboard, you see all your agents -- every server or location where Privycs is installed. The wizard shows you a list. Pick Site A. Pick Site B. Done.

Each agent already knows its own network configuration: local subnets, available interfaces, current WireGuard status. You do not need to look any of this up.

### Step 2: Choose the Networks

The wizard presents the local networks available at each site. Check the boxes for the subnets you want to connect:

- Site A has `192.168.1.0/24` (office network) and `10.0.1.0/24` (server network)
- Site B has `192.168.2.0/24` (office network) and `10.0.2.0/24` (server network)

Select which networks on each side should be reachable from the other. Maybe you want full mesh connectivity. Maybe only the server networks need to talk. You decide by clicking checkboxes.

The wizard validates that there are no overlapping subnets. If Site A and Site B both use `192.168.1.0/24`, you will know before you deploy -- not after an hour of debugging why routing is broken.

### Step 3: Deploy

Click "Create Tunnel." Privycs handles everything:

- **Key generation:** WireGuard key pairs are created on each agent
- **Key exchange:** Public keys are transmitted securely through the Privycs gateway
- **Interface creation:** WireGuard interfaces are configured on both agents
- **Routing setup:** Routes for the selected subnets are added to each agent's routing table
- **Firewall rules:** iptables rules are created to allow traffic between the sites
- **Service activation:** The WireGuard interface is brought up and enabled for persistence

Both sides are configured simultaneously. There is no "configure Site A, then manually configure Site B" dance. The wizard coordinates both agents through the gateway.

---

## What Happens Behind the Scenes

While you clicked three buttons, here is what Privycs actually did:

### On Site A:

1. Generated a WireGuard private/public key pair
2. Created a WireGuard interface with the next available internal IP
3. Added Site B's public key as a peer with the appropriate allowed IPs
4. Added routes for Site B's selected subnets pointing through the WireGuard interface
5. Configured iptables FORWARD rules for inter-site traffic
6. Enabled IP forwarding if not already active
7. Started the WireGuard interface and enabled it at boot

### On Site B:

The mirror image of the above, with Site A's key and subnets.

### On the Gateway:

1. Recorded the tunnel configuration in the database
2. Coordinated key exchange between agents
3. Started monitoring the tunnel health
4. Set up alerting for tunnel down events

Total elapsed time: under a minute.

---

## Monitoring Your Tunnels

Once the tunnel is active, the Privycs dashboard shows you everything you need:

### Connection Status

A clear indicator showing whether the tunnel is up or down. Not "probably up because the interface exists" -- actual handshake verification. WireGuard's latest handshake timestamp tells you exactly when the last successful communication occurred.

### Traffic Metrics

How much data is flowing through the tunnel? Privycs shows:

- **Transfer rates:** Current throughput in both directions
- **Total transferred:** Cumulative data since the tunnel was created
- **Traffic patterns:** Are there spikes? Unusual volumes? The metrics tell you.

### Latency

Round-trip time between the sites. If latency spikes, you will know before users start complaining about slow file transfers.

### Uptime History

How reliable is the connection? See uptime percentage and a timeline of any outages. If a tunnel drops at 3 AM and reconnects at 3:01 AM, it is in the log.

---

## Advanced Configuration

The wizard handles the common case. But Privycs does not lock you into defaults:

### Custom Port Selection

By default, WireGuard uses UDP port 51820. If your firewall requires a different port, you can specify it. Both sides will be configured accordingly.

### MTU Tuning

In some network environments, the default MTU causes fragmentation. The wizard lets you adjust the MTU for the tunnel interface to match your network's requirements.

### Keepalive Settings

If one or both sites are behind NAT, persistent keepalive ensures the tunnel stays active. Configure the interval based on your NAT timeout characteristics.

### Pre-Shared Keys

For environments that require an additional layer of security, you can enable pre-shared keys on the tunnel. This adds symmetric encryption on top of WireGuard's existing asymmetric key exchange.

---

## Multi-Site Topologies

Two sites are the starting point. But what about five? Or twenty?

### Hub and Spoke

Designate one site as the hub. All other sites connect to it. Traffic between spoke sites routes through the hub. Simple to manage, easy to understand.

**Best for:** Organizations with a central data center and multiple branch offices.

### Full Mesh

Every site connects to every other site directly. No traffic needs to route through a central point. Maximum performance, but more tunnels to manage.

**Best for:** Organizations where inter-site latency matters and any site needs to reach any other site directly.

### Hybrid

Some sites connect directly (offices that frequently share data), others connect through a hub (small branches with occasional access needs).

**Best for:** Most real-world organizations, where different sites have different communication patterns.

Privycs supports all of these topologies. The site-to-site wizard creates individual tunnels, and you compose them into whatever topology fits your needs.

---

## Troubleshooting (The Rare Occasion You Need It)

### The Tunnel Shows "No Handshake"

This means the two sides have not successfully communicated. Common causes:

- **Firewall blocking UDP:** Ensure the WireGuard port is open on both sides
- **NAT issues:** Enable persistent keepalive
- **Incorrect endpoint:** Verify that each side can reach the other's public IP

The Privycs dashboard will show you the configured endpoint and the last handshake time, making diagnosis straightforward.

### Traffic Flows One Way

Usually a routing or firewall issue on the non-working side. Check:

- Are the routes present? (Privycs shows the configured routes)
- Are FORWARD rules allowing the traffic? (Privycs manages these automatically)
- Is IP forwarding enabled? (Privycs enables this during setup)

### Performance Is Lower Than Expected

- Check the MTU setting (fragmentation kills throughput)
- Verify that the underlying internet connection between sites is adequate
- Look at CPU usage on both agents (encryption is fast but not free)

---

## Compared to the Alternatives

### Hardware VPN Appliances

Dedicated devices from Cisco, Juniper, or Fortinet. Expensive hardware, complex configuration, vendor-specific management interfaces. Works well but costs five to six figures for multiple sites.

### Cloud-Based SD-WAN

Services like Zscaler or Cato Networks route your inter-site traffic through their cloud. Adds latency, creates a dependency on the provider, and typically involves per-bandwidth pricing.

### Manual WireGuard Setup

Free and fast, but every step is manual. Key exchange is over email or chat (hopefully encrypted). Configuration is hand-written. Monitoring is "ping the other side and see if it responds."

### Privycs Site-to-Site Wizard

Self-hosted, automated, monitored. Three steps instead of thirty. No hardware to buy, no cloud dependency, no manual key exchange. And it is integrated with the rest of your VPN infrastructure.

---

## Getting Started

You need Privycs agents installed at both sites. That is the only prerequisite. If you already have agents for remote access VPN, you are ready for site-to-site.

1. Open the Privycs dashboard
2. Navigate to Site-to-Site
3. Select your two sites
4. Choose the networks to connect
5. Click "Create Tunnel"
6. Watch two networks become one

Five minutes ago, these networks were islands. Now they are connected, monitored, and managed from a single platform.

Site-to-site VPN does not have to be a project. With Privycs, it is barely a task.

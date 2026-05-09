# Agent Guide

The Privycs agent is the component that runs on each VPN site and carries out the actual network operations. This guide covers installation, configuration, and day-to-day management.

---

## What is the Agent?

The agent is a lightweight Go binary that runs on every server where VPN interfaces are managed. It performs the following functions:

- **Connects to the gateway** via a persistent TLS WebSocket connection
- **Manages local VPN interfaces** -- WireGuard (wg-quick, wg set), OpenVPN (process management, PKI), and IPSec/strongSwan (swanctl)
- **Configures DNS** -- CoreDNS zone files, dnsmasq forwarding rules, split DNS
- **Manages firewall rules** -- iptables INPUT/OUTPUT/FORWARD chains, NAT, MASQUERADE
- **Runs security tools** -- CrowdSec ban enforcement, Suricata alert forwarding
- **Reports metrics** -- system resources (CPU, memory, disk, network), VPN peer stats (traffic, handshakes, latency), and security events
- **Receives real-time configuration** -- the gateway pushes config changes over the WebSocket; the agent applies them without restart
- **Manages network namespaces** for overlay exit nodes

On the gateway server, the agent is co-located and connects via localhost. On remote sites, it connects over the network using TLS.

---

## Installation

### On the Gateway Server

The agent is installed automatically by the `install.sh` script. No additional steps are required. It runs as the `privycs-agent` systemd service.

### On Remote Sites

To add a remote VPN site, install the agent binary on that server and enroll it with the gateway:

```bash
# Create user and directories
useradd -r -m -d /opt/privycs -s /bin/bash privycs
mkdir -p /opt/privycs/bin/config /var/log/privycs
chown -R privycs:privycs /opt/privycs /var/log/privycs

# Download agent binary
curl -sL https://www.privycs.com/downloads/privycs-agent-linux-amd64 \
  -o /opt/privycs/bin/agent
chmod +x /opt/privycs/bin/agent
```

For full step-by-step instructions, see [Agent Installation on Remote Sites](/docs/installation#agent-installation-on-remote-sites) in the Installation guide.

---

## Enrollment

Enrollment is the process of registering a new agent with the gateway. It uses a one-time or multi-use token created by an administrator.

### Creating an Enrollment Token

1. In the Privycs dashboard, go to **Sites** in the sidebar.
2. Click **Enrollment** (or **Add Site**).
3. Fill in the fields:
   - **Label** -- a human-readable name for the site (e.g. "Frankfurt DC")
   - **Location** -- geographic location (e.g. "Frankfurt, DE")
   - **Validity** -- how long the token remains valid (e.g. 24 hours, 7 days)
   - **Max Uses** -- how many agents can enroll with this token (1 for a single site, or more for batch enrollment)
4. Click **Create Token**.
5. The dashboard displays the enrollment token and a ready-to-use install command. Copy the token or the full command.

### Enrolling the Agent

On the remote server, create the agent configuration file at `/opt/privycs/bin/config/privycs.json`:

```json
{
  "gateway_url": "wss://vpn.company.com/ws/agent",
  "server_id": "site-frankfurt-01",
  "location": "Frankfurt, DE",
  "enrollment_token": "your-enrollment-token"
}
```

Start the agent (or restart it if already running):

```bash
systemctl restart privycs-agent
```

The agent connects to the gateway, presents the enrollment token, and receives its permanent credentials. On success:

- The enrollment token is consumed (use count decremented)
- The agent stores its permanent authentication JWT locally
- The site appears in the dashboard under **Sites** within seconds

If enrollment fails, check the agent log for the reason:

```bash
journalctl -u privycs-agent --no-pager -n 50
```

Common reasons: expired token, max uses reached, incorrect gateway URL, firewall blocking the WebSocket connection.

---

## Configuration

### Configuration File

The primary configuration file is located at `/opt/privycs/bin/config/privycs.json` (or wherever the agent binary is installed).

Key fields:

| Field | Description | Example |
|---|---|---|
| `gateway_url` | WebSocket URL of the gateway | `wss://vpn.company.com/ws/agent` |
| `server_id` | Unique identifier for this site | `site-frankfurt-01` |
| `location` | Human-readable location | `Frankfurt, DE` |
| `enrollment_token` | One-time enrollment token (removed after enrollment) | `a1b2c3d4...` |

After enrollment, the agent stores additional state (JWT token, assigned ID) in this configuration directory.

### Runtime Configuration from Dashboard

Most operational settings are managed remotely from the dashboard, not from the local config file. When you change a setting in the dashboard, the gateway pushes the update to the agent over the WebSocket in real time.

---

## Per-Site Configuration (from Dashboard)

Each enrolled agent has a comprehensive configuration panel in the dashboard. Navigate to **Sites > select a site > Config** to access it. The configuration is organized into the following tabs:

### Endpoints

Network endpoints for the agent. Includes the public IP address, internal IP, and hostname. The agent auto-detects these values, but you can override them if needed (e.g. when behind a load balancer).

### System

System-level settings for the host. Includes the operating system, kernel version, architecture, and available network interfaces. Mostly informational, auto-populated by the agent.

### VPN Software

Which VPN software is installed and available on this site. The agent detects installed packages (WireGuard, OpenVPN, strongSwan) and reports their versions. You can enable or disable specific protocols per site.

### Monitoring Intervals

Controls how often the agent collects and reports metrics:

- **System metrics interval** -- CPU, memory, disk, load average (default: 30 seconds)
- **VPN metrics interval** -- peer counts, traffic, handshakes (default: 15 seconds)
- **Security metrics interval** -- alerts, bans, events (default: 60 seconds)

Shorter intervals give more granular data but increase WebSocket traffic.

### DNS Bypass Enforcement

Per-agent toggle (since v0.8.3.0) that prevents shielded clients from
circumventing the gateway's pushed DNS resolver via DoH (DNS-over-HTTPS)
or DoT (DNS-over-TLS). Three modes:

- **Off** -- no enforcement; clients can use any DNS server, including public DoH/DoT.
- **Block bypass** -- agent installs an iptables chain `PRIVYCS_DNS_ENFORCE` in `FORWARD` that drops TCP/UDP 853 (DoT) and TCP/UDP 443 to a curated ipset of well-known public DoH resolver IPs. Plain-DNS via the agent's pushed resolver still works. Recommended default for any site that runs AdGuard / blocklists.
- **Force via redirect** -- same drops as Block bypass; the broader DNAT path is currently equivalent and will be expanded in a future release.

Configurable in **Server > [site] > Configuration > DNS > DNS Bypass
Enforcement**. Save propagates to the agent over WebSocket and the
iptables chain is rebuilt within one second.

The curated public-DoH ipset includes Cloudflare, Google, Quad9, OpenDNS,
AdGuard public, AliDNS, NextDNS, ControlD, CleanBrowsing, Comodo, and
Verisign — about 22 v4 + 10 v6 IPs. Blocking AdGuard public is
intentional: clients should use the agent's local AdGuard so blocklist
changes take effect.

To verify the chain is active on a site, SSH to the agent and run
`sudo iptables -L PRIVYCS_DNS_ENFORCE -n -v`. Increasing packet
counters on the DROP rules show clients actively attempting bypass.

Apps that hardcode DoH endpoints behind general Cloudflare 443
infrastructure (a few chat apps, future resistant-discovery
mechanisms) may still slip through; SNI inspection is the next layer
if higher coverage is needed.

### VPN

VPN-specific settings including default listen ports, address pools, and DNS servers pushed to clients. These settings serve as defaults for new interfaces created on this site.

### Firewall

Firewall configuration for this site. Controls whether the agent manages iptables rules, which chains it manages, and default policies. Includes NAT/MASQUERADE settings for VPN traffic forwarding.

### Security -- CrowdSec

CrowdSec integration settings. Enable or disable CrowdSec on this site, configure the local API endpoint, bouncer settings, and which ban lists to subscribe to. The agent monitors CrowdSec decisions and reports bans to the gateway.

### Security -- Suricata

Suricata IDS/IPS settings. Enable or disable Suricata, configure the EVE log path, alert severity thresholds, and which rule categories to enable. The agent tails Suricata EVE logs and forwards alerts to the gateway in real time.

### Routing

Advanced routing configuration. Includes source-based routing tables, policy routing rules, and overlay network routing. Used for split-tunnel configurations and multi-WAN setups.

### Drift Detection

Configuration drift detection settings. The agent periodically compares the actual system state (running interfaces, firewall rules, DNS config) against the desired state from the gateway. Drift events are reported as alerts. Configure the detection interval and which components to monitor.

### History

View the configuration change history for this site. Every configuration change pushed from the gateway is logged with a timestamp, the user who made the change, and the before/after values.

### Overlay

Overlay network settings for site-to-site connectivity and overlay exit nodes. Configure network namespaces, overlay interface roles (hub, spoke, exit), and traffic routing through overlay tunnels.

### DNS

DNS server configuration for this site. Manage CoreDNS zones and records, dnsmasq forwarding rules, split DNS domains, and DNS security settings (open resolver protection, resolver discovery blocking).

### NAT Traversal

NAT traversal settings for clients behind restrictive firewalls. Configure STUN/TURN servers, TCP fallback tunnels, and keepalive intervals. These settings affect how Privycs Connect clients reach this site.

### Logging and Debug

Logging verbosity and debug settings. Control log levels for different subsystems (VPN, DNS, firewall, security), enable packet capture for troubleshooting, and configure log rotation.

---

## What the Agent Manages

The agent executes system commands to manage the following components. All commands are run via the `privycs` user with passwordless sudo for the required binaries.

### WireGuard Interfaces

- Creates and removes interfaces using `wg-quick up` / `wg-quick down`
- Modifies peer configurations using `wg set`
- Generates key pairs using `wg genkey` and `wg pubkey`
- Writes configuration files to `/etc/wireguard/`
- Enables persistent interfaces via `systemctl enable wg-quick@<interface>`

### OpenVPN Servers

- Manages OpenVPN server processes
- Generates and distributes PKI certificates (CA, server, client)
- Writes server configuration files
- Monitors connected clients and traffic

### IPSec / strongSwan

- Manages strongSwan connections via `swanctl --load-all`
- Generates and deploys certificates for IKEv2
- Configures xfrm policies and states
- Monitors SA (Security Association) status
- Generates iOS/macOS mobileconfig profiles

### CoreDNS and dnsmasq

- Generates CoreDNS Corefile with zone-specific and catch-all blocks
- Writes zone files for internal DNS domains
- Configures dnsmasq forwarding rules
- Manages DNS-over-TLS (DoT) on port 853
- Applies DNS firewall protection rules (open resolver prevention)
- Blocks DNS resolver discovery to prevent iOS encrypted DNS auto-upgrade

### iptables Firewall

- Manages INPUT, OUTPUT, and FORWARD chain rules
- Configures NAT with MASQUERADE for VPN traffic
- Applies DNAT rules for DNS redirection
- Manages per-interface firewall rules
- Persists rules across reboots

### CrowdSec and Suricata

- Monitors CrowdSec local API for ban decisions
- Forwards Suricata EVE JSON alerts to the gateway
- Reports security events with severity classification
- Manages CrowdSec bouncer actions

### Network Namespaces

- Creates isolated network namespaces for overlay exit nodes
- Configures veth pairs and routing within namespaces
- Manages traffic forwarding between namespaces and physical interfaces

---

## Monitoring and Metrics

The agent continuously collects and reports metrics to the gateway. All metrics are visible in the dashboard under each site's monitoring panels.

### System Metrics

Collected at the configured system metrics interval (default: 30 seconds):

- **CPU** -- usage percentage per core and aggregate
- **Memory** -- total, used, available, swap usage
- **Disk** -- usage per mount point, I/O rates
- **Load average** -- 1, 5, and 15 minute averages
- **Network** -- bytes/packets in/out per interface, error counts
- **Uptime** -- system uptime

### VPN Metrics

Collected at the configured VPN metrics interval (default: 15 seconds):

- **Peer count** -- connected and total peers per interface
- **Traffic** -- transfer RX/TX bytes per peer and per interface
- **Handshakes** -- last handshake time per peer (indicates connection health)
- **Latency** -- round-trip time to peers (when measurable)
- **Endpoint changes** -- peer roaming events

### Security Metrics

Collected at the configured security metrics interval (default: 60 seconds):

- **CrowdSec** -- active bans, new decisions, ban sources
- **Suricata** -- alert counts by severity and category
- **Firewall** -- dropped packet counts by chain

### Fragmentation Monitoring

The agent monitors IP fragmentation on VPN interfaces to detect MTU issues. High fragmentation rates are reported as warnings.

---

## Agent Binary Update

The agent binary can be updated from the dashboard without manual intervention.

### From the Dashboard

1. Go to **Sites** and select the agent you want to update.
2. Click the **Updates** tab.
3. If a newer version is available, click **Update Agent**.
4. The gateway sends the new binary to the agent over the WebSocket.
5. The agent verifies the checksum, replaces its own binary, and restarts.

### Automatic Updates

Agents can be configured to auto-update when a new version is published to the gateway. This setting is available per-site under **Sites > Config > System**.

### Manual Update

If the WebSocket connection is unavailable, you can update the binary manually:

```bash
systemctl stop privycs-agent
curl -sL https://www.privycs.com/downloads/privycs-agent-linux-amd64 \
  -o /opt/privycs/bin/agent
chmod +x /opt/privycs/bin/agent
systemctl start privycs-agent
```

---

## Troubleshooting

### Check Agent Status

```bash
systemctl status privycs-agent
```

A healthy agent shows `active (running)`. If it shows `failed` or is restarting in a loop, check the logs.

### View Logs

```bash
# Recent log entries
journalctl -u privycs-agent --no-pager -n 100

# Follow logs in real time
journalctl -u privycs-agent -f

# Or read the log file directly
tail -100 /var/log/privycs/agent.log
```

### Common Issues

**Agent not connecting to gateway:**

- Verify the `gateway_url` in the config file is correct and uses `wss://`
- Check that the gateway server is reachable: `curl -k https://vpn.company.com/api/v1/health`
- Ensure port 443 (or the configured port) is open in the firewall between the agent and gateway
- Check TLS certificate validity -- use `--insecure` in the gateway URL for self-signed certs during testing

**Agent not appearing in dashboard after enrollment:**

- Check the agent log for enrollment errors
- Verify the enrollment token has not expired and has remaining uses
- Ensure the agent can resolve the gateway hostname: `dig vpn.company.com`
- Check that the WebSocket connection is not being blocked by a proxy or firewall

**Agent connected but not applying configuration:**

- Check the agent log for permission errors -- the `privycs` user needs passwordless sudo for VPN commands
- Verify that the required VPN software is installed (wireguard-tools, strongswan, openvpn)
- Check that kernel modules are loaded: `lsmod | grep wireguard`

**High CPU or memory usage:**

- Check the monitoring intervals -- very short intervals (under 10 seconds) can cause high resource usage
- Look for runaway VPN processes: `ps aux | grep -E 'wg|openvpn|charon'`
- Check the Suricata EVE log size -- large log files can cause high I/O

**Agent losing connection intermittently:**

- Check network stability between the agent and gateway
- Look for WebSocket timeout settings in any intermediate proxies or load balancers
- The agent reconnects automatically with exponential backoff; transient disconnections are normal and logged as warnings

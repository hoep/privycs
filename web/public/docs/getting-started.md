# Getting Started

[Back to Index](README.md) | [Platform Overview](overview.md) | [WireGuard Guide](vpn-wireguard.md)

---

## First Login

1. Open your browser and navigate to `https://<your-gateway-address>`
2. Log in with your admin credentials
3. You will be taken to the **Dashboard**

If this is your first time, the dashboard will show empty stats until you enroll your first site.

---

## Understanding the Dashboard

The dashboard is your operational overview. It is located at **Dashboard** in the sidebar.

### Stat Cards (top row)

| Card | What it shows | What to look for |
|------|---------------|------------------|
| **Sites Health** | Healthy / Degraded / Connected counts | All sites should show as "Healthy". Degraded means a site has high latency, CPU, or memory usage |
| **VPN Status** | Running interfaces per protocol (WireGuard, OpenVPN, IPSec) | Verify your expected interfaces are listed as running |
| **System Health** | CPU, Memory, Disk usage across all sites | Watch for warning (yellow) or critical (red) indicators |
| **Traffic** | Inbound (RX) and Outbound (TX) bandwidth over 24 hours | Useful for capacity planning |

### Additional Information

Below the stat cards you will find:

- **Latency Chart**: A mini chart showing per-site latency trends. Each line represents one site.
- **Key Averages**: Average latency (ms), CPU (%), and memory (%) across all sites
- **Agent Updates**: Shows if any agents are running outdated binary versions. Click "Bulk Update" to push the latest version.

The **Live** indicator in the top right confirms real-time WebSocket updates are active.

---

## Enrolling Your First Site

A "site" in Privycs is a server running the Privycs agent. To add a site:

### Step 1: Create an Enrollment Token

1. Navigate to **Sites** in the sidebar
2. Click the **Enrollment** tab
3. Click **Create Enrollment Token**
4. Fill in the form:

| Field | Description | Recommendation |
|-------|-------------|----------------|
| **Label** | A name to identify this token | Use the site's hostname or location, e.g., "Frankfurt DC" |
| **Pre-assigned Location** | Optional geographic hint | E.g., "Frankfurt, Germany" |
| **Token Validity** | How long the token can be used | `24h` for immediate enrollment, `7d` if you need more time |
| **Max Uses** | How many agents can use this token | `1` for single site, `10` for batch enrollment |

5. Click **Create**

### Step 2: Install the Agent

After creating the token, you will see:
- The **enrollment token string** (copy it)
- An **Install Command** showing the exact command to run on your server

On your target server, run the provided install command. The agent will:
1. Download and install the Privycs agent binary
2. Connect to your gateway using the enrollment token
3. Authenticate and appear in your Sites list

### Step 3: Verify the Connection

1. Go back to **Sites** > **Overview**
2. Your new site should appear with a green status indicator
3. Click on the site to see its detail page

If the site shows as disconnected, check:
- Network connectivity between the agent and gateway
- Firewall rules allowing WebSocket connections (usually port 443 or 8443)
- The agent service is running: `systemctl status privycs-agent`

---

## Configuring Your First VPN Interface

Once you have a site enrolled, you can create your first VPN interface.

### Quick Start: WireGuard Server

1. Navigate to **VPN** > **WireGuard** > **Interfaces**
2. Click **Create Interface** > **Setup Wizard**
3. Follow the wizard:
   - **Step 1**: Select use case (e.g., "VPN Server" for remote access)
   - **Step 2**: Choose your site, set the interface name, address, and port
   - **Step 3**: Review and create

The wizard auto-suggests sensible defaults for port (51820), address (10.8.0.1/24), and MTU (1420).

### Add Your First Peer (Client)

1. Go to **VPN** > **WireGuard** > **Peers**
2. Click **Add Peer** > **Add Simple**
3. Select the interface you just created
4. The system auto-generates a key pair and suggests the next available IP
5. Click **Create**
6. Click the **download icon** on the new peer to get the client configuration
7. Choose your platform (Linux, Windows, Android, iOS) to get a `.conf` file or QR code

Import the configuration into your WireGuard client and connect.

For detailed WireGuard configuration, see the [WireGuard Guide](vpn-wireguard.md).

---

## Next Steps

Depending on your needs:

- **Multi-protocol VPN**: See [OpenVPN Guide](vpn-openvpn.md) or [IPSec Guide](vpn-ipsec.md)
- **Privacy routing**: See [Privacy Overlay Guide](overlay-privacy.md) to route traffic through VPN providers
- **Security monitoring**: See [CrowdSec & Suricata](security-deployment.md) to deploy threat detection
- **Browser access**: See [Web Access](web-access.md) to expose internal resources without VPN client
- **Compliance**: See [Device Posture & Traffic Flows](compliance.md) for Zero Trust enforcement

---

## Per-Site Configuration

Each enrolled site has 14 configuration sections accessible via **Sites** > click a site > sub-tabs:

| Section | What you configure |
|---------|-------------------|
| **Endpoints** | Public IPv4/IPv6 addresses, FQDN, endpoint preference |
| **System** | Hostname, timezone |
| **VPN Software** | WireGuard/OpenVPN/strongSwan installation status |
| **Monitoring Intervals** | How often each metric type is collected (default: system 30s, VPN 60s) |
| **VPN** | Interface-specific VPN configuration |
| **Firewall** | View and manage iptables rules on this site |
| **Security** | Deploy and configure CrowdSec and Suricata |
| **Routing** | Route tables and policy-based routing |
| **Drift Detection** | Monitor when config diverges from expected state |
| **History** | Configuration change timeline |
| **Overlay** | Overlay provider and namespace configuration |
| **DNS** | CoreDNS + dnsmasq configuration |
| **NAT Traversal** | TCP tunnel configuration for restrictive networks |
| **Updates** | Agent binary version management |

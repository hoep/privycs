# Installation

Privycs is an enterprise VPN management platform that runs on Linux servers. This guide covers installation of the gateway (central management server), remote site agents, the Privycs Connect CLI client, and the Desktop VPN Client for Windows, macOS, and Linux.

---

## Quick Install (One-Liner)

```bash
curl -sL https://www.privycs.com/downloads/install.sh | sudo bash
```

The installer is an interactive script that walks you through a full deployment in approximately 5-10 minutes. It performs 14 steps: OS detection, dependency installation, database setup, binary download, configuration generation, nginx reverse proxy setup, optional SSL certificate provisioning, systemd service creation, kernel tuning, schema migration, and admin user creation.

### Supported Operating Systems

| Distribution | Minimum Version |
|---|---|
| Debian | 12 (Bookworm) |
| Ubuntu | 22.04 LTS (Jammy) |
| RHEL | 9 |
| CentOS Stream | 9 |
| Rocky Linux | 9 |
| AlmaLinux | 9 |

Both `amd64` and `arm64` architectures are supported.

---

## What the Installer Does

The install script performs the following steps in order. If any step fails, the installer stops and prints a diagnostic message.

### Step 1: Detect OS and Architecture

The script reads `/etc/os-release` to determine the distribution and version. It detects CPU architecture via `uname -m`. Unsupported systems are rejected with a clear error.

### Step 2: Collect Configuration

You are prompted for:

- **FQDN** -- the fully qualified domain name for the gateway (e.g. `vpn.company.com`)
- **Admin email** -- used for the initial admin account and Let's Encrypt registration
- **Cloudflare API token** -- optional, required only if you want automated SSL via DNS challenge
- **VPN protocols to enable** -- WireGuard, OpenVPN, IPSec/strongSwan (one or more)
- **Security tools** -- whether to install CrowdSec and/or Suricata

### Step 3: Install System Dependencies

Approximately 30 packages are installed via the system package manager:

- **Networking:** wireguard, wireguard-tools, openvpn, strongswan, iptables, iproute2, conntrack
- **DNS:** dnsmasq, coredns
- **Database:** postgresql, postgresql-contrib
- **Web:** nginx
- **Remote Filesystems:** cifs-utils, nfs-common (nfs-utils on RHEL), sshfs
- **Utilities:** curl, jq, openssl, certbot, unzip, tar, cron
- **Security (optional):** crowdsec, suricata

The remote filesystem packages (`cifs-utils`, `nfs-common`, `sshfs`) are required for the remote backup storage feature, which allows mounting SMB, NFS, or SFTP shares as backup targets.

On Debian/Ubuntu, `apt-get` is used. On RHEL-family systems, `dnf` is used with EPEL enabled.

### Step 3b: AmneziaWG Kernel Module (Optional — DPI-Bypass Obfuscation)

Privycs supports AmneziaWG since v0.8.4.0. AmneziaWG is a WireGuard
fork that adds transport-layer obfuscation (junk packets, dynamic
magic headers, padding) so the VPN handshake is not recognisable to
Deep-Packet-Inspection filters used in censored networks
(Russia, Iran, China). Cryptography is identical to vanilla
WireGuard — only the framing is randomised.

**Optional**. Vanilla WireGuard interfaces continue to work without
AmneziaWG installed. The AWG kernel module is needed only on hosts
that actually run AmneziaWG-variant interfaces
(`obfuscation_enabled = true`). The agent auto-detects the module
on every reauth and reports its capability to the gateway; the admin
UI greys out the AWG toggle for hosts that report
`awg_capable = false`.

The AmneziaWG kernel module must be installed and loaded on the
host **before** the Privycs agent inside an LXC reports
`awg_capable=true`. The steps below are self-contained — no Privycs
server or website is required to fetch them. They install the
upstream Amnezia PPA / COPR directly.

| Distro family | Headers package | Repo source |
|---|---|---|
| Ubuntu / Debian (incl. Proxmox VE 9 / Trixie) | `linux-headers-$(uname -r)` or `proxmox-headers-$(uname -r)` | `ppa:amnezia/ppa` jammy pocket |
| Fedora / RHEL / Rocky / AlmaLinux | `kernel-devel-$(uname -r)` | COPR `amneziavpn/amneziawg` |

#### Manual install (Debian / Ubuntu / Proxmox 9)

The Amnezia PPA does not ship a separate keyring `.deb`. The modern
apt approach is to fetch the PPA signing key directly from
`keyserver.ubuntu.com` and dearmor it into `/etc/apt/keyrings`.

```bash
# 1. Build dependencies + kernel headers
#    On Proxmox use proxmox-headers, on plain Debian/Ubuntu use linux-headers.
sudo apt-get update
sudo apt-get install -y build-essential dwarves dkms gnupg2 ca-certificates curl
if uname -r | grep -q -- '-pve$'; then
    sudo apt-get install -y "proxmox-headers-$(uname -r)"
else
    sudo apt-get install -y "linux-headers-$(uname -r)"
fi

# 2. Fetch the Amnezia PPA signing key (key ID 0x57290828) and add the
#    repo. Pinned to Ubuntu jammy — ABI-compatible with Debian 12 /
#    Proxmox 9 (Trixie).
sudo install -d -m 0755 /etc/apt/keyrings
curl -fsSL "https://keyserver.ubuntu.com/pks/lookup?op=get&search=0x57290828" \
    | sudo gpg --dearmor --yes -o /etc/apt/keyrings/amnezia.gpg
sudo chmod 0644 /etc/apt/keyrings/amnezia.gpg

echo "deb [signed-by=/etc/apt/keyrings/amnezia.gpg] https://ppa.launchpadcontent.net/amnezia/ppa/ubuntu jammy main" \
    | sudo tee /etc/apt/sources.list.d/amnezia.list

# 3. Install kernel module (DKMS) + userspace tools
sudo apt-get update
sudo apt-get install -y amneziawg-dkms amneziawg-tools

# 4. Auto-load on boot
echo amneziawg | sudo tee /etc/modules-load.d/amneziawg.conf

# 5. Verify
sudo modprobe amneziawg
sudo lsmod | grep amneziawg
sudo dkms status | grep amneziawg
which awg awg-quick
```

#### Manual install (Fedora / RHEL)

```bash
sudo dnf install -y dnf-plugins-core
sudo dnf copr enable amneziavpn/amneziawg -y
sudo dnf install -y amneziawg-dkms amneziawg-tools kernel-devel-$(uname -r)
echo amneziawg | sudo tee /etc/modules-load.d/amneziawg.conf
sudo modprobe amneziawg
```

#### LXC and container note

LXC containers share the host kernel. Inside an LXC the AWG kernel
module cannot be loaded — `amneziawg-dkms` must be installed on the
**host**. The LXC itself needs only the userspace `amneziawg-tools`
package:

```bash
# Inside the LXC (after the host already has the kernel module loaded)
sudo install -d -m 0755 /etc/apt/keyrings
sudo apt-get install -y gnupg2 ca-certificates curl
curl -fsSL "https://keyserver.ubuntu.com/pks/lookup?op=get&search=0x57290828" \
    | sudo gpg --dearmor --yes -o /etc/apt/keyrings/amnezia.gpg
sudo chmod 0644 /etc/apt/keyrings/amnezia.gpg
echo "deb [signed-by=/etc/apt/keyrings/amnezia.gpg] https://ppa.launchpadcontent.net/amnezia/ppa/ubuntu jammy main" \
    | sudo tee /etc/apt/sources.list.d/amnezia.list
sudo apt-get update
sudo apt-get install -y amneziawg-tools

# Verify userspace + host kernel are both ready
which awg awg-quick
awg show     # succeeds if the host kernel module is loaded
```

See the
[Proxmox Deployment Guide](proxmox-guide.md#step-2b-amneziawg-kernel-module-optional----dpi-bypass-obfuscation)
for the full Proxmox flow including the dmesg-restrict relaxation
needed for the WireGuard kernel monitor.

#### After install — what the agent does

The agent's capability detector (`cmd/agent/amneziawg_capability.go`)
runs on every WebSocket reauth and:

1. Checks `lsmod | grep amneziawg`.
2. Checks `exec.LookPath("awg")` and `exec.LookPath("awg-quick")`.
3. Reports `awg_capable=true|false` in the auth payload.
4. The gateway upserts the value into
   `agent_configurations.awg_capable`.

The Privycs admin UI uses that flag to enable or grey out the
"DPI Bypass Mode (AmneziaWG)" toggle on the interface-create wizard
and the expert-mode interface modal. Toggling the host capability
on or off (install / uninstall the module) takes effect within one
minute without restarting the Privycs agent.

### Step 4: Create the privycs User

A dedicated `privycs` system user is created with:

- A home directory at `/opt/privycs`
- Membership in the `wireguard` group (if applicable)
- Passwordless `sudo` access restricted to VPN management commands (`wg`, `wg-quick`, `ip`, `iptables`, `systemctl` for VPN services, `sysctl`)

### Step 5: Create Directory Structure

```
/opt/privycs/              # Application home
/opt/privycs/bin/          # Gateway and agent binaries
/opt/privycs/bin/config/   # Runtime configuration files
/etc/privycs/              # System-wide configuration
/etc/privycs/ssl/          # TLS certificates
/var/lib/privycs/          # Persistent data (PKI keys, state)
/var/log/privycs/          # Log files
```

All directories are owned by the `privycs` user with appropriate permissions.

### Step 6: Set Up PostgreSQL

- Creates a `privycs` database user with a randomly generated password
- Creates the `privycs` database owned by that user
- Enables SSL connections to PostgreSQL
- Installs the `pg_cron` extension for scheduled database maintenance
- Configures `pg_hba.conf` for local password authentication

### Step 7: Download Binaries and Frontend

Three artifacts are downloaded from `www.privycs.com/downloads/`:

- `privycs-gateway-linux-{arch}` -- the central management server
- `privycs-agent-linux-{arch}` -- the local site agent
- `privycs-web.tar.gz` -- the compiled Vue.js frontend

Binaries are placed in `/opt/privycs/bin/` and made executable. The frontend is extracted to `/opt/privycs/web/`.

### Step 8: Generate Configuration

A configuration file is written to `/opt/privycs/bin/config/privycs.json` containing:

- Database connection string (with the generated password)
- JWT signing secret (randomly generated, 64 characters)
- Master encryption key for field-level encryption (AES-256, randomly generated)
- Gateway listen address and port
- Agent WebSocket endpoint
- FQDN and admin email from step 2

All secrets are generated using `openssl rand` and never leave the server.

### Step 9: Configure nginx

An nginx virtual host is created with:

- Reverse proxy to the gateway API (`/api/` and `/ws/`)
- Static file serving for the frontend
- WebSocket upgrade headers for `/ws/` paths
- CORS headers
- Content Security Policy headers
- Gzip compression
- Rate limiting on API endpoints

### Step 10: Request SSL Certificate (Optional)

If a Cloudflare API token was provided:

- Certbot is configured with the `dns-cloudflare` plugin
- A wildcard certificate is requested via DNS-01 challenge
- nginx is reconfigured to use the new certificate
- A cron job is created for automatic renewal

If no Cloudflare token was provided, a self-signed certificate is generated instead. You can replace it with your own certificate later.

### Step 11: Create systemd Services

Two service units are created:

**privycs-gateway.service:**
- Runs the gateway binary as the `privycs` user
- Depends on PostgreSQL
- Restarts automatically on failure
- Logs to journald and `/var/log/privycs/gateway.log`

**privycs-agent.service:**
- Runs the agent binary as the `privycs` user
- Depends on the gateway service (on the same host)
- Restarts automatically on failure
- Logs to journald and `/var/log/privycs/agent.log`

Both services are enabled to start on boot.

### Step 12: Configure Kernel Parameters

The following `sysctl` parameters are set in `/etc/sysctl.d/99-privycs.conf`:

```
net.ipv4.ip_forward = 1
net.ipv6.conf.all.forwarding = 1
net.netfilter.nf_conntrack_max = 131072
net.ipv4.conf.all.rp_filter = 0
```

These are applied immediately via `sysctl --system`.

### Step 13: Apply Database Schema

The gateway binary runs an embedded migration that creates 230+ tables covering:

- User management, roles, permissions
- VPN interfaces, peers, configurations
- Site/agent management
- Security events, alerts, bans
- DNS zones, records
- Traffic analytics, metrics history
- Notifications, thresholds
- Audit logging

Seed data is inserted for default roles, notification presets, and system configuration.

### Step 14: Create Admin User

An admin user is created with:

- The email address provided in step 2
- A randomly generated password (printed to the terminal)
- Full administrator role

**Write down the password displayed at the end of installation.** You will use it to log in to the dashboard for the first time.

### Step 15: Start All Services

PostgreSQL, nginx, the gateway, and the agent are started. The installer verifies that each service is running and prints the dashboard URL.

```
Installation complete.
Dashboard: https://vpn.company.com
Username:  admin@company.com
Password:  <displayed above>
```

---

## Manual Installation

If you prefer to install without the automated script, follow these steps.

### Prerequisites

Install required packages.

**Debian / Ubuntu:**

```bash
apt-get update
apt-get install -y \
  wireguard wireguard-tools \
  postgresql postgresql-contrib \
  nginx certbot python3-certbot-dns-cloudflare \
  dnsmasq \
  iptables iproute2 conntrack \
  curl jq openssl tar
```

**RHEL / Rocky / AlmaLinux:**

```bash
dnf install -y epel-release
dnf install -y \
  wireguard-tools \
  postgresql-server postgresql-contrib \
  nginx certbot python3-certbot-dns-cloudflare \
  dnsmasq \
  iptables iproute conntrack-tools \
  curl jq openssl tar

postgresql-setup --initdb
systemctl enable --now postgresql
```

### Create User and Directories

```bash
useradd -r -m -d /opt/privycs -s /bin/bash privycs
mkdir -p /opt/privycs/bin/config /opt/privycs/web
mkdir -p /etc/privycs/ssl
mkdir -p /var/lib/privycs
mkdir -p /var/log/privycs
chown -R privycs:privycs /opt/privycs /etc/privycs /var/lib/privycs /var/log/privycs
```

### Download Binaries

```bash
curl -sL https://www.privycs.com/downloads/privycs-gateway-linux-amd64 \
  -o /opt/privycs/bin/gateway
curl -sL https://www.privycs.com/downloads/privycs-agent-linux-amd64 \
  -o /opt/privycs/bin/agent
curl -sL https://www.privycs.com/downloads/privycs-web.tar.gz \
  -o /tmp/privycs-web.tar.gz

chmod +x /opt/privycs/bin/gateway /opt/privycs/bin/agent
tar -xzf /tmp/privycs-web.tar.gz -C /opt/privycs/web/
chown -R privycs:privycs /opt/privycs/bin /opt/privycs/web
```

### Set Up PostgreSQL

```bash
sudo -u postgres psql <<SQL
CREATE USER privycs WITH PASSWORD 'your-secure-password';
CREATE DATABASE privycs OWNER privycs;
GRANT ALL PRIVILEGES ON DATABASE privycs TO privycs;
SQL
```

### Create Configuration

Write `/opt/privycs/bin/config/privycs.json`:

```json
{
  "database_url": "postgres://privycs:your-secure-password@localhost:5432/privycs?sslmode=disable",
  "jwt_secret": "generate-a-64-char-random-string",
  "master_encryption_key": "generate-a-32-byte-hex-key",
  "listen_addr": "127.0.0.1:8443",
  "fqdn": "vpn.company.com",
  "admin_email": "admin@company.com"
}
```

Generate random secrets:

```bash
# JWT secret (64 characters)
openssl rand -base64 48

# Master encryption key (32 bytes, hex-encoded)
openssl rand -hex 32
```

### Create systemd Services

**/etc/systemd/system/privycs-gateway.service:**

```ini
[Unit]
Description=Privycs Gateway
After=postgresql.service
Requires=postgresql.service

[Service]
Type=simple
User=privycs
Group=privycs
WorkingDirectory=/opt/privycs/bin
ExecStart=/opt/privycs/bin/gateway
Restart=on-failure
RestartSec=5
StandardOutput=append:/var/log/privycs/gateway.log
StandardError=append:/var/log/privycs/gateway.log

[Install]
WantedBy=multi-user.target
```

**/etc/systemd/system/privycs-agent.service:**

```ini
[Unit]
Description=Privycs Agent
After=privycs-gateway.service

[Service]
Type=simple
User=privycs
Group=privycs
WorkingDirectory=/opt/privycs/bin
ExecStart=/opt/privycs/bin/agent
Restart=on-failure
RestartSec=5
StandardOutput=append:/var/log/privycs/agent.log
StandardError=append:/var/log/privycs/agent.log

[Install]
WantedBy=multi-user.target
```

Enable and start:

```bash
systemctl daemon-reload
systemctl enable --now privycs-gateway privycs-agent
```

### Configure Kernel Parameters

```bash
cat > /etc/sysctl.d/99-privycs.conf <<EOF
net.ipv4.ip_forward = 1
net.ipv6.conf.all.forwarding = 1
net.netfilter.nf_conntrack_max = 131072
EOF
sysctl --system
```

### Configure nginx

Set up a reverse proxy for the gateway API and frontend. Refer to the nginx configuration generated by the install script for a complete example, or create a virtual host that proxies `/api/` and `/ws/` to `127.0.0.1:8443` and serves `/opt/privycs/web/` for all other paths.

---

## Agent Installation on Remote Sites

To manage VPN interfaces on a server that is separate from the gateway, install the agent binary on that server and enroll it.

### Step 1: Download the Agent Binary

```bash
curl -sL https://www.privycs.com/downloads/privycs-agent-linux-amd64 \
  -o /opt/privycs/bin/agent
chmod +x /opt/privycs/bin/agent
```

For ARM-based systems:

```bash
curl -sL https://www.privycs.com/downloads/privycs-agent-linux-arm64 \
  -o /opt/privycs/bin/agent
chmod +x /opt/privycs/bin/agent
```

### Step 2: Create Directories

```bash
useradd -r -m -d /opt/privycs -s /bin/bash privycs
mkdir -p /opt/privycs/bin/config
mkdir -p /var/log/privycs
chown -R privycs:privycs /opt/privycs /var/log/privycs
```

### Step 3: Create an Enrollment Token

In the Privycs dashboard:

1. Go to **Sites** in the sidebar
2. Click **Enrollment** or **Add Site**
3. Fill in the label, location, and optional token validity / max uses
4. Click **Create Token**
5. Copy the enrollment token and the install command shown

### Step 4: Create Agent Configuration

Write `/opt/privycs/bin/config/privycs.json`:

```json
{
  "gateway_url": "wss://vpn.company.com/ws/agent",
  "server_id": "site-new-york-01",
  "location": "New York, US",
  "enrollment_token": "paste-your-token-here"
}
```

The `gateway_url` must use `wss://` (TLS) and point to the gateway's WebSocket endpoint. The `server_id` should be a unique identifier for this site.

### Step 5: Create the systemd Service

```bash
cat > /etc/systemd/system/privycs-agent.service <<EOF
[Unit]
Description=Privycs Agent
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=privycs
Group=privycs
WorkingDirectory=/opt/privycs/bin
ExecStart=/opt/privycs/bin/agent
Restart=on-failure
RestartSec=5
StandardOutput=append:/var/log/privycs/agent.log
StandardError=append:/var/log/privycs/agent.log

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now privycs-agent
```

### Step 6: Verify Connection

Check the agent log for a successful connection:

```bash
journalctl -u privycs-agent --no-pager -n 20
```

You should see a message indicating the agent connected to the gateway and enrollment was accepted. The new site will appear in the dashboard under **Sites** within a few seconds.

---

## Privycs Connect Client Installation

Privycs Connect is a lightweight VPN client for end-user devices. See the [Privycs Connect Guide](/docs/connect-guide) for full usage documentation.

### Download

```bash
# Linux (amd64)
curl -sL https://www.privycs.com/downloads/privycs-connect-linux-amd64 \
  -o /usr/local/bin/privycs-connect
chmod +x /usr/local/bin/privycs-connect

# Linux (arm64)
curl -sL https://www.privycs.com/downloads/privycs-connect-linux-arm64 \
  -o /usr/local/bin/privycs-connect
chmod +x /usr/local/bin/privycs-connect
```

For macOS and Windows downloads, see the [Downloads](#downloads) table below.

### Enroll and Connect

```bash
sudo privycs-connect enroll https://vpn.company.com YOUR_ENROLLMENT_TOKEN
sudo privycs-connect up
privycs-connect status
```

---

## Post-Installation

After installation is complete:

1. **Log in to the dashboard** at `https://your-fqdn/` using the admin credentials printed during installation.

2. **Change the admin password** immediately. Go to **Settings > Account** and set a strong password.

3. **Create your first VPN interface.** Go to **Interfaces > Add Interface**, select WireGuard (or your preferred protocol), and configure the network settings (listen port, address range, DNS).

4. **Enroll additional sites** if you have remote servers. Create enrollment tokens under **Sites > Enrollment** and install the agent on each remote server.

5. **Create user accounts** or enrollment tokens for VPN clients under **Users** or **Enrollment**.

---

## Downloads

All binaries are available at `https://www.privycs.com/downloads/`.

| Component | Platform | Architecture | Filename |
|---|---|---|---|
| Install Script | Linux | all | `install.sh` |
| Gateway | Linux | amd64 | `privycs-gateway-linux-amd64` |
| Gateway | Linux | arm64 | `privycs-gateway-linux-arm64` |
| Agent | Linux | amd64 | `privycs-agent-linux-amd64` |
| Agent | Linux | arm64 | `privycs-agent-linux-arm64` |
| Frontend | Linux | all | `privycs-web.tar.gz` |
| Connect Client | Linux | amd64 | `privycs-connect-linux-amd64` |
| Connect Client | Linux | arm64 | `privycs-connect-linux-arm64` |
| Connect Client | macOS | Intel (amd64) | `privycs-connect-darwin-amd64` |
| Connect Client | macOS | Apple Silicon (arm64) | `privycs-connect-darwin-arm64` |
| Connect Client | Windows | amd64 | `privycs-connect-windows-amd64.exe` |
| Desktop Client | Windows | amd64 | `privycs-vpn-windows-amd64-setup.exe` |
| Desktop Client | Windows | amd64 | `privycs-vpn-windows-amd64.exe` (portable) |
| Desktop Client | macOS | Apple Silicon | `privycs-vpn-darwin-arm64.dmg` |
| Desktop Client | macOS | Intel | `privycs-vpn-darwin-amd64.dmg` |
| Desktop Client | Linux | amd64 | `privycs-vpn-linux-amd64.deb` |
| Desktop Client | Linux | amd64 | `privycs-vpn-linux-amd64` (binary) |

---

## Desktop VPN Client

The Desktop Client is a GUI application for end users to connect to Privycs VPN infrastructure. It replaces standalone WireGuard, OpenVPN, and strongSwan applications with a single unified interface.

### Windows

Download and run `privycs-vpn-windows-amd64-setup.exe`. The installer includes the WebView2 runtime and creates a Start Menu shortcut. Requires Administrator privileges for VPN driver installation.

### macOS

Download `privycs-vpn-darwin-arm64.dmg` (Apple Silicon) or `privycs-vpn-darwin-amd64.dmg` (Intel). Open the DMG and drag the app to Applications. On first launch, right-click and select **Open** to bypass Gatekeeper.

### Linux

```bash
sudo dpkg -i privycs-vpn-linux-amd64.deb
sudo apt-get install -f
```

Dependencies: `libgtk-3-0`, `libwebkit2gtk-4.0-0` or `libwebkit2gtk-4.1-0`, `libayatana-appindicator3-1`.

### Usage

1. Launch the application and go to the **Add** tab
2. Import a `.conf` (WireGuard), `.ovpn` (OpenVPN), or `.sswan` (IPSec) configuration file
3. Press the shield button on the **Connect** tab to establish the VPN tunnel
4. Use protocol badges to switch between protocols within the same connection

See the [Desktop Client Guide](desktop-client.md) for full documentation.

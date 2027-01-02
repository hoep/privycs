# privycs-connect

Zero-touch VPN client for Privycs networks. Enrolls a device with a single command and manages the WireGuard tunnel automatically.

## Requirements

- **Linux**: `wireguard-tools` package (`apt install wireguard-tools` / `yum install wireguard-tools`)
- **macOS**: `wireguard-tools` (`brew install wireguard-tools`)
- **Windows**: WireGuard for Windows (https://www.wireguard.com/install/)
- Root/sudo/administrator privileges required for tunnel management

## Quick Start

### One-liner install + enroll

```bash
sudo curl -fsSL https://vpn.example.com/install-connect.sh | bash -s -- <enrollment-token>
```

This downloads the binary, installs dependencies (wireguard-tools, openresolv), enrolls the device, and sets up the systemd service for auto-start.

The gateway's TLS certificate and the checksum of the binary are verified. For a gateway with a self-signed certificate, add the certificate to the trusted ones of the system, or skip the check:

```bash
curl -fsSLk https://vpn.example.com/install-connect.sh | sudo bash -s -- --insecure <enrollment-token>
```

### Manual setup

```bash
# 1. Enroll (run with sudo - saves config to /etc/privycs/connect/)
sudo privycs-connect enroll https://vpn.example.com <enrollment-token>

# 2. Connect
sudo privycs-connect up

# 3. Check status
privycs-connect status

# 4. Disconnect
sudo privycs-connect down

# 5. (Optional) Enable auto-start on boot
sudo privycs-connect service install
sudo privycs-connect service enable
```

## Getting an Enrollment Token

1. Log in to the Privycs management UI
2. Navigate to **VPN Connections > Connect Clients** (or **WireGuard > Peers > Connect Clients**)
3. Click **Create Enrollment Token**
4. Configure: label, WireGuard interface, tunnel type (full/split), expiry, max uses
5. Copy the enrollment command shown after creation

## Commands

### enroll

Enrolls this device with a Privycs gateway. Automatically provisions a WireGuard peer, generates keys, allocates an IP address, and saves the configuration locally.

```bash
sudo privycs-connect enroll <gateway-url> <token>
```

**Arguments:**
- `gateway-url` - The Privycs gateway URL (e.g., `https://vpn.example.com`)
- `token` - The enrollment token provided by the administrator

**What happens:**
1. Sends enrollment request to the gateway API
2. Gateway generates a WireGuard key pair and allocates a VPN IP
3. Returns the complete WireGuard configuration (private key, endpoint, DNS, allowed IPs)
4. Saves state to `/etc/privycs/connect/` (Linux/macOS) or `%APPDATA%\privycs\` (Windows)
5. Generates a standard WireGuard `.conf` file

### up

Connects to the VPN by bringing up the WireGuard interface.

```bash
sudo privycs-connect up [--proxy] [--verbose]
```

**Flags:**
- `--proxy` - Use NAT traversal proxy mode (for servers behind NAT)
- `--verbose` - Show detailed output

**Direct mode (default):** Uses `wg-quick up` (Linux/macOS) or `wireguard.exe /installtunnelservice` (Windows).

**Proxy mode (`--proxy`):** Establishes a TCP tunnel via WebSocket for NAT traversal scenarios where the VPN server is not directly reachable on its WireGuard UDP port.

### down

Disconnects from the VPN.

```bash
sudo privycs-connect down
```

### status

Shows enrollment and connection status. Does not require root.

```bash
privycs-connect status
```

**Output includes:**
- Enrollment status (gateway URL, peer ID, agent ID)
- VPN IP address and DNS configuration
- Server endpoint
- Connection status (up/down, transfer stats, last handshake)

### unenroll

Removes enrollment, brings down the tunnel, and deletes all local configuration.

```bash
sudo privycs-connect unenroll
```

### service

Manages the systemd service for auto-starting the VPN on boot (Linux only).

```bash
# Install the systemd service unit
sudo privycs-connect service install

# Enable auto-start on boot
sudo privycs-connect service enable

# Start/stop the VPN via systemd
sudo privycs-connect service start
sudo privycs-connect service stop

# Disable auto-start
sudo privycs-connect service disable

# Remove the systemd service unit
sudo privycs-connect service uninstall

# Show service status
sudo privycs-connect service status
```

**Available actions:**
- `install` - Creates `/etc/systemd/system/privycs-connect.service`
- `uninstall` - Stops, disables, and removes the service unit
- `enable` - Enables auto-start on boot (`systemctl enable`)
- `disable` - Disables auto-start on boot (`systemctl disable`)
- `start` - Starts the VPN via systemd (`systemctl start`)
- `stop` - Stops the VPN via systemd (`systemctl stop`)
- `status` - Shows `systemctl status` output

The service uses `wg-quick` under the hood with `Type=oneshot` and `RemainAfterExit=yes`, matching how WireGuard services typically work on Linux.

### proxy

Advanced: runs only the NAT traversal TCP proxy without managing WireGuard.

```bash
privycs-connect proxy --gateway <url> --agent-id <id> [--listen 127.0.0.1:51820]
```

## File Locations

### Linux / macOS

| File | Path | Description |
|------|------|-------------|
| State | `/etc/privycs/connect/connect.json` | Enrollment state (gateway URL, peer ID, JWT) |
| WireGuard config (JSON) | `/etc/privycs/connect/wg-config.json` | Full config from enrollment |
| WireGuard config (.conf) | `/etc/privycs/connect/privycs0.conf` | Standard WireGuard config file |

### Windows

| File | Path | Description |
|------|------|-------------|
| State | `%APPDATA%\privycs\connect.json` | Enrollment state |
| WireGuard config (JSON) | `%APPDATA%\privycs\wg-config.json` | Full config from enrollment |
| WireGuard config (.conf) | `%APPDATA%\privycs\privycs0.conf` | Standard WireGuard config file |

## Why sudo?

WireGuard tunnel management requires root/administrator privileges because it:
- Creates network interfaces (`privycs0`)
- Modifies routing tables
- Configures DNS settings

The enrollment step also requires sudo so that the configuration is saved to `/etc/privycs/connect/` -- a system-wide location accessible when `privycs-connect up` runs with sudo. Without sudo, the config would be saved to the user's home directory, which might not match the root user's home during `sudo privycs-connect up`.

## Tunnel Types

- **Full Tunnel** (`AllowedIPs = 0.0.0.0/0, ::/0`): All traffic routed through VPN
- **Split Tunnel** (`AllowedIPs = 10.0.0.0/8, 172.16.0.0/12`): Only specified networks through VPN

The tunnel type is configured by the administrator when creating the enrollment token.

## Troubleshooting

### "wg-quick not found"
Install WireGuard tools:
```bash
# Debian/Ubuntu
sudo apt install wireguard-tools

# RHEL/CentOS/Fedora
sudo dnf install wireguard-tools

# macOS
brew install wireguard-tools
```

### "resolvconf: command not found"
`wg-quick` uses `resolvconf` to configure DNS. Install it:
```bash
# Debian/Ubuntu
sudo apt install openresolv

# RHEL/CentOS/Fedora
sudo dnf install systemd-resolved

# Arch Linux
sudo pacman -S openresolv
```

`privycs-connect up` will attempt to install it automatically when running as root.

### "root/sudo privileges required"
All tunnel management commands must run with sudo:
```bash
sudo privycs-connect up
```

### "Device is already enrolled"
Unenroll first, then re-enroll:
```bash
sudo privycs-connect unenroll
sudo privycs-connect enroll https://vpn.example.com <new-token>
```

### Connection issues
Check status and verify the endpoint is reachable:
```bash
privycs-connect status
ping <server-endpoint-ip>
```

If the server is behind NAT, try proxy mode:
```bash
sudo privycs-connect up --proxy
```

## Building

```bash
# Linux (amd64)
GOOS=linux GOARCH=amd64 go build -o privycs-connect ./cmd/privycs-connect/

# Linux (arm64)
GOOS=linux GOARCH=arm64 go build -o privycs-connect ./cmd/privycs-connect/

# macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o privycs-connect ./cmd/privycs-connect/

# macOS (Intel)
GOOS=darwin GOARCH=amd64 go build -o privycs-connect ./cmd/privycs-connect/

# Windows
GOOS=windows GOARCH=amd64 go build -o privycs-connect.exe ./cmd/privycs-connect/
```

## Security

- Private keys are generated server-side and transmitted over HTTPS
- Configuration files are stored with `0600` permissions (owner-only)
- Enrollment tokens are single-use or limited-use with expiry
- Per-client JWT credentials for reconnect/refresh (separate from enrollment token)
- Token values can be revoked by administrators at any time

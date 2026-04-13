# Desktop VPN Client

[Back to Index](README.md) | [Installation](../web/public/docs/installation.md) | [Connect Client](../web/public/docs/connect-guide.md)

The Privycs VPN Desktop Client is a cross-platform application for Windows, macOS, and Linux that connects to your Privycs VPN infrastructure. It supports WireGuard, OpenVPN, and IPSec/IKEv2 protocols with a single unified interface.

---

## What is the Desktop Client?

The Desktop Client replaces standalone VPN tools (WireGuard app, OpenVPN Connect, strongSwan) with a single application that:

- Imports `.conf` (WireGuard), `.ovpn` (OpenVPN), and `.sswan` (IPSec) configuration files
- Switches between protocols without reconnecting
- Manages multiple VPN connections (home, office, travel)
- Shows real-time transfer statistics and connection health
- Runs in the system tray for always-on connectivity
- Supports dark, light, and system-default themes

---

## Installation

### Windows

1. Download **privycs-vpn-windows-amd64-setup.exe** from your Privycs gateway downloads page
2. Run the installer (requires Administrator privileges for the VPN driver)
3. Follow the setup wizard -- it installs the application and required WebView2 runtime
4. Launch **Privycs VPN** from the Start Menu

The standalone **privycs-vpn-windows-amd64.exe** is also available if you prefer a portable version without installation.

### macOS

**Apple Silicon (M1/M2/M3):**

1. Download **privycs-vpn-darwin-arm64.dmg**
2. Open the DMG and drag **Privycs VPN** to your Applications folder
3. On first launch, right-click the app and select **Open** to bypass Gatekeeper (the app is not yet notarized)

**Intel Mac:**

1. Download **privycs-vpn-darwin-amd64.dmg** (or the `.zip` archive)
2. Same process as above

### Linux

**Debian/Ubuntu (.deb package):**

```bash
sudo dpkg -i privycs-vpn-linux-amd64.deb
sudo apt-get install -f   # install dependencies if needed
```

The package installs to `/usr/local/bin/privycs-vpn` with a desktop entry and application icon.

**Binary (any distribution):**

```bash
chmod +x privycs-vpn-linux-amd64
sudo mv privycs-vpn-linux-amd64 /usr/local/bin/privycs-vpn
```

### Dependencies

| Platform | Required Software |
|----------|-------------------|
| Windows | WebView2 Runtime (installed automatically by setup) |
| macOS | macOS 10.13 (High Sierra) or later |
| Linux | GTK 3, WebKit2GTK 4.1, libayatana-appindicator3 |

**Linux prerequisite install (Debian/Ubuntu/Zorin/Mint):**

```bash
sudo apt install libgtk-3-0 libwebkit2gtk-4.1-0 libayatana-appindicator3-1
```

On older distributions (Ubuntu 20.04 or earlier), use `libwebkit2gtk-4.0-37` instead of `libwebkit2gtk-4.1-0`.

---

## Getting Started

### Step 1: Import a Configuration

1. Open the Desktop Client and navigate to the **Add** tab
2. Click the drop zone or drag a configuration file onto it
3. The client auto-detects the protocol from the file extension:
   - `.conf` -- WireGuard
   - `.ovpn` -- OpenVPN
   - `.sswan` -- IPSec/IKEv2
4. Enter a connection name (e.g. "Office VPN") and click **Import Config**

You can also add a configuration file to an existing connection to enable protocol switching. Select the connection from the dropdown before importing.

### Step 2: Connect

1. Go to the **Connect** tab
2. Press the large shield button to connect
3. The button turns teal and shows **Connected** with an uptime counter
4. Transfer statistics (download/upload) appear below the button

### Step 3: Switch Protocols

If a connection has multiple protocol configs (e.g. WireGuard + OpenVPN), protocol badges appear below the connection name. Tap a badge to switch -- the client disconnects and reconnects with the selected protocol automatically.

---

## Features

### Multiple Connections

The **Configs** tab shows all saved connections. Each connection can have one or more protocol configurations. Click a connection to select it, then use the **Connect** tab to connect.

- **Rename** -- double-click the connection name or use the pencil icon
- **Add protocol** -- click the + icon to import another config for the same connection
- **Delete** -- click the trash icon to remove a connection

### System Tray

On Windows and Linux, the application runs in the system tray when minimized. Right-click the tray icon for:

- **Show** -- bring the window to front
- **Connect / Disconnect** -- toggle the VPN connection
- **Quit** -- disconnect the tunnel and close the application

On macOS, the tray icon is not available (system limitation). Use the Dock icon instead.

### Gateway Sync (API Key)

Instead of manually importing configuration files, you can connect the Desktop Client directly to your Privycs gateway and download configs automatically.

**Setup:**

1. In the Privycs web UI, go to **Settings > API Keys** and create an API key with `read` scope for the user
2. In the Desktop Client, go to **Settings > Privycs Gateway**
3. Enter the Gateway URL (e.g. `https://app.privycs.com`) and the API Key (`pvcs_...`)
4. Click **Verify & Sync** -- the app validates the key and shows your username and config count

**Downloading Configs:**

1. Go to the **Configs** tab and click the **Gateway** button
2. A panel shows all your available VPN configurations from the gateway
3. Each config shows: protocol icon, peer name, interface, and VPN IP
4. Click **Import** next to a config to download it with full secrets (private key, PSK, certificates)
5. The config is imported as a local connection, ready to connect

The API key only grants access to configurations assigned to your user account. Private keys are decrypted server-side and transmitted over TLS. No admin privileges required.

### Settings

| Setting | Description | Default |
|---------|-------------|---------|
| Gateway URL | Privycs gateway address for API-key based config sync | Empty |
| API Key | API key (`pvcs_...`) for gateway authentication | Empty |
| Kill Switch | Block all traffic when VPN disconnects. Uses iptables (Linux), pf (macOS), netsh (Windows). | Off |
| Auto-connect on start | Connect automatically to the last active VPN when the app launches | Off |
| Start at login | Launch the app automatically when you log into your OS | Off |
| Minimize to tray | Minimize to system tray instead of closing | On |
| DNS Override | Override DNS server pushed by the VPN config | Empty (use server DNS) |
| Routing Mode | Full tunnel or split tunnel | Full |
| Theme | Dark, Light, or System Default | Dark |

### Logs

The **View Logs** button in Settings opens the last 100 log entries from `privycs-vpn.log`. Use this for troubleshooting connection issues.

---

## Configuration File Formats

### WireGuard (.conf)

Standard WireGuard configuration with `[Interface]` and `[Peer]` sections. The client extracts the server endpoint and local address for display.

```ini
[Interface]
PrivateKey = YOUR_PRIVATE_KEY
Address = 10.100.110.2/24
DNS = 10.100.10.150

[Peer]
PublicKey = SERVER_PUBLIC_KEY
Endpoint = vpn.company.com:51820
AllowedIPs = 0.0.0.0/0
```

### OpenVPN (.ovpn)

Standard OpenVPN configuration. The client locates the `openvpn` binary automatically on Windows (checks `C:\Program Files\OpenVPN\bin\`) and via `PATH` on Linux/macOS.

### IPSec (.sswan)

strongSwan Android profile format (JSON). The client extracts the PKCS#12 certificate bundle and creates a native IKEv2 connection:

- **Windows** -- creates a VPN connection via `Add-VpnConnection` with machine certificate authentication
- **Linux** -- writes `swanctl.conf` and loads certificates into `/etc/swanctl/`
- **macOS** -- use `.mobileconfig` profiles instead (native IKEv2 support)

---

## Troubleshooting

### Connection fails immediately

- **WireGuard**: Ensure `wg-quick` is installed (`sudo apt install wireguard-tools`)
- **OpenVPN**: Ensure OpenVPN is installed and in PATH (`openvpn --version`)
- **IPSec**: Ensure strongSwan is installed (`swanctl --version`) or use native OS IKEv2

### Windows: "Access Denied" on connect

The VPN tunnel requires Administrator privileges. The client uses UAC elevation (`Start-Process -Verb RunAs`) automatically. If elevation is blocked by Group Policy, run the client as Administrator.

### macOS: App won't open

Right-click the app and select **Open** instead of double-clicking. This bypasses Gatekeeper for unsigned applications.

### Linux: No system tray icon

Install `libayatana-appindicator3-1` and ensure your desktop environment supports AppIndicator (GNOME requires the AppIndicator extension).

### Slow connection or frequent disconnects

Check the **Logs** in Settings. Common causes:

- MTU mismatch -- the server may need `tun-mtu` adjustment
- DNS resolution timeout -- try setting a DNS Override in Settings
- NAT timeout -- ensure the server has keepalive configured

---

## Data Storage

The client stores all data locally in the platform-specific app data directory:

| Platform | Path |
|----------|------|
| Windows | `%LOCALAPPDATA%\privycs-vpn\` |
| macOS | `~/Library/Application Support/privycs-vpn/` |
| Linux | `~/.local/share/privycs-vpn/` |

Files stored:

| File | Description |
|------|-------------|
| `connections.json` | All saved connections and protocol configs |
| `settings.json` | Application settings (theme, kill switch, etc.) |
| `privycs-vpn.log` | Application log file |
| `*.conf` / `*.ovpn` | Imported VPN configuration files |

All files are stored with restricted permissions (owner read/write only).

# One App, Three Protocols: The Privycs Desktop VPN Client for Windows, macOS, and Linux

Most enterprise VPN setups force users to juggle separate applications: WireGuard for fast tunneling, OpenVPN Connect for firewall traversal, and strongSwan or the native OS client for IPSec. Each tool has its own config format, its own UI, and its own quirks. Switching protocols means closing one app, finding the right config file, and opening another.

The Privycs Desktop VPN Client replaces all three with a single application.

---

## What it does

You import your VPN configuration files -- `.conf` for WireGuard, `.ovpn` for OpenVPN, `.sswan` for IPSec -- into the client. Each imported config becomes a protocol option within a named connection. If your office VPN has both a WireGuard and an OpenVPN config, you see both as badges on the same connection. Tap one to switch. The client disconnects the old protocol and connects the new one. No file hunting, no separate apps.

The client runs on all three desktop platforms:

- **Windows**: NSIS installer (`privycs-vpn-windows-amd64-setup.exe`) or portable `.exe`
- **macOS**: DMG installer for both Apple Silicon and Intel
- **Linux**: `.deb` package (Debian/Ubuntu) or standalone binary

---

## The protocol switching problem

Enterprise networks often need multiple protocols for different scenarios:

| Scenario | Best Protocol | Why |
|----------|--------------|-----|
| Daily use | WireGuard | Fastest, lowest latency, instant reconnect |
| Hotel/airport WiFi | OpenVPN (TCP 443) | Looks like HTTPS, passes restrictive firewalls |
| Corporate compliance | IPSec/IKEv2 | Native OS support, certificate-based auth |
| iOS/Android mobile | IPSec/IKEv2 | Built into the OS, no third-party app needed |

With separate apps, switching means: disconnect WireGuard, close the app, open OpenVPN Connect, find the `.ovpn` file, connect, hope the DNS settings carry over. With the Privycs client, it is one click on a protocol badge.

---

## How it works under the hood

The client is built with [Wails v2](https://wails.io) -- a Go backend with a Vue 3 frontend rendered in a native WebView. There is no Electron, no embedded Chromium, no 200 MB runtime. The final binary is under 15 MB.

The Go backend handles all VPN operations through native system tools:

- **WireGuard**: `wg-quick` on Linux/macOS, `wireguard.exe /installtunnelservice` on Windows
- **OpenVPN**: Detects the OpenVPN binary automatically, elevates with UAC on Windows
- **IPSec**: `swanctl` on Linux, `scutil` on macOS, `Add-VpnConnection` PowerShell on Windows

Each protocol handler implements a common interface: `Up()`, `Down()`, `Status()`, `Configure()`. The frontend does not need to know which protocol is active -- it calls the same Go functions regardless.

---

## Security considerations

The client was security-audited as part of the v0.8.1.58 production readiness review:

- **No command injection**: All PowerShell and shell commands use parameterized execution, not string concatenation. Path arguments are escaped with `escapePowerShellString()`.
- **No data races**: The system tray runs in a separate goroutine. All reads and writes to the connection state use `sync.RWMutex` to prevent double-disconnect or state corruption.
- **No credential leaks**: IPSec PKCS#12 passwords are redacted from log output via `redactCredentials()`.
- **Checksum verification**: The built-in update mechanism refuses to install binaries without a valid SHA256 checksum.

---

## System tray and always-on

On Windows and Linux, the client minimizes to the system tray. The tray icon shows connect/disconnect/quit options. On macOS, the tray is not available (Wails AppDelegate conflict with systray libraries), so the app lives in the Dock.

When you close the window, it minimizes to tray by default. The VPN tunnel stays active. This is configurable in Settings.

---

## Multi-connection management

The Configs tab manages multiple saved connections. A "connection" is a named group of one or more protocol configs. For example:

- **Office VPN** -- WireGuard + OpenVPN (two protocol badges)
- **Home Server** -- WireGuard only
- **Travel VPN** -- OpenVPN (TCP 443) + IPSec

Click a connection to select it, then press the shield button to connect. The connection picker dropdown lets you switch between connections from the main Connect screen.

---

## Theme support

The client matches the Privycs web dashboard design system: teal primary color (#00cdab), Inter font, proper dark/light theming. The theme follows your OS preference by default, or you can override it to dark or light in Settings.

---

## Platform prerequisites

The client uses the native VPN tools already installed on your system. If a protocol tool is missing, the client shows it as "Not Installed" in the protocol selector.

| Protocol | Windows | macOS | Linux |
|----------|---------|-------|-------|
| WireGuard | [WireGuard for Windows](https://www.wireguard.com/install/) | `brew install wireguard-tools` | `sudo apt install wireguard-tools` |
| OpenVPN | [OpenVPN Community](https://openvpn.net/community-downloads/) | `brew install openvpn` | `sudo apt install openvpn` |
| IPSec | Built-in (IKEv2) | Built-in (IKEv2) | `sudo apt install strongswan` |

---

## Download

| Platform | Download | Size |
|----------|----------|------|
| Windows Installer | [privycs-vpn-windows-amd64-setup.exe](https://www.privycs.com/downloads/privycs-vpn-windows-amd64-setup.exe) | ~7 MB |
| Windows Portable | [privycs-vpn-windows-amd64.exe](https://www.privycs.com/downloads/privycs-vpn-windows-amd64.exe) | ~12 MB |
| macOS Apple Silicon | [privycs-vpn-darwin-arm64.dmg](https://www.privycs.com/downloads/privycs-vpn-darwin-arm64.dmg) | ~5 MB |
| macOS Intel | [privycs-vpn-darwin-amd64.dmg](https://www.privycs.com/downloads/privycs-vpn-darwin-amd64.dmg) | ~5 MB |
| Linux .deb | [privycs-vpn-linux-amd64.deb](https://www.privycs.com/downloads/privycs-vpn-linux-amd64.deb) | ~4 MB |
| Linux Binary | [privycs-vpn-linux-amd64](https://www.privycs.com/downloads/privycs-vpn-linux-amd64) | ~9 MB |

All downloads include SHA256 checksums (`.sha256` sidecar files) for integrity verification.

---

## What is next

The desktop client is part of the broader Privycs multi-platform strategy. The Connect CLI handles automated headless enrollment. The Desktop Client handles interactive GUI usage.

**Recently shipped:**

- Auto-connect on startup — reconnects to the last active VPN automatically when the app starts
- Kill switch on all platforms — Linux (iptables), macOS (pf anchor rules), Windows (netsh advfirewall)
- Start at login — configurable autostart via Settings toggle (Linux .desktop, macOS LaunchAgent, Windows Registry)

**Planned:**

- Network change detection — auto-reconnect when switching between WiFi networks or cellular
- Auto-update with in-app notification
- QR code scanning for enrollment (webcam-based)

Full documentation: [Desktop Client Guide](https://www.privycs.com/docs/desktop-client)

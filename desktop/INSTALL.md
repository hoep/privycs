# Privycs VPN Client - Installation Guide

## Quick Install

### Linux (Debian/Ubuntu)

```bash
# Download and install the .deb package
curl -fsSL -u 'dl:TOKEN' https://www.privycs.com/downloads/privycs-vpn_latest_amd64.deb -o /tmp/privycs-vpn.deb
sudo dpkg -i /tmp/privycs-vpn.deb
sudo apt-get install -f  # Install any missing dependencies
rm /tmp/privycs-vpn.deb
```

### Linux (AppImage - any distro)

```bash
# Download the AppImage
curl -fsSL -u 'dl:TOKEN' https://www.privycs.com/downloads/privycs-vpn_latest_amd64.AppImage -o ~/privycs-vpn.AppImage
chmod +x ~/privycs-vpn.AppImage
# Run it
~/privycs-vpn.AppImage
```

### macOS

```bash
# Download the .dmg
curl -fsSL -u 'dl:TOKEN' https://www.privycs.com/downloads/privycs-vpn_latest_universal.dmg -o ~/Downloads/privycs-vpn.dmg
open ~/Downloads/privycs-vpn.dmg
# Drag Privycs VPN to Applications folder
```

### Windows

```powershell
# Download the .msi installer
Invoke-WebRequest -Uri "https://www.privycs.com/downloads/privycs-vpn_latest_x64.msi" -OutFile "$env:TEMP\privycs-vpn.msi" -Headers @{Authorization="Basic $(([Convert]::ToBase64String([Text.Encoding]::ASCII.GetBytes('dl:TOKEN'))))" }
Start-Process msiexec.exe -ArgumentList "/i `"$env:TEMP\privycs-vpn.msi`" /quiet" -Wait
Remove-Item "$env:TEMP\privycs-vpn.msi"
```

## CLI-Only Install (no GUI)

If you only need the command-line client without the desktop app:

### Linux/macOS

```bash
# Download privycs-connect binary
curl -fsSL -u 'dl:TOKEN' https://www.privycs.com/downloads/privycs-connect-linux-amd64 -o /usr/local/bin/privycs-connect
chmod +x /usr/local/bin/privycs-connect

# Enroll
sudo privycs-connect enroll https://vpn.example.com YOUR_TOKEN

# Connect
sudo privycs-connect up

# Install as system service (auto-start on boot)
sudo privycs-connect service install
sudo privycs-connect service enable
```

### Windows

```powershell
# Download
Invoke-WebRequest -Uri "https://www.privycs.com/downloads/privycs-connect-windows-amd64.exe" -OutFile "C:\Program Files\Privycs\privycs-connect.exe"

# Enroll and connect
& "C:\Program Files\Privycs\privycs-connect.exe" enroll https://vpn.example.com YOUR_TOKEN
& "C:\Program Files\Privycs\privycs-connect.exe" up
```

## Daemon Mode (for GUI integration)

The desktop app communicates with the daemon via IPC:

```bash
# Start daemon (required for GUI)
sudo privycs-connect daemon

# Or install as systemd service
sudo tee /etc/systemd/system/privycs-connect.service > /dev/null <<EOF
[Unit]
Description=Privycs VPN Connect Daemon
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=/usr/local/bin/privycs-connect daemon
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF

sudo systemctl daemon-reload
sudo systemctl enable --now privycs-connect
```

## IPC Commands (for scripting)

```bash
# Check status
privycs-connect ipc status

# Connect with specific protocol
privycs-connect ipc connect '{"protocol":"wireguard"}'

# Switch protocol
privycs-connect ipc set_protocol '{"protocol":"openvpn"}'

# Disconnect
privycs-connect ipc disconnect

# Enable kill switch
privycs-connect ipc kill_switch '{"enabled":true}'
```

## Requirements

### Desktop App
- **Linux**: Ubuntu 20.04+, Debian 11+, Fedora 36+, or any distro with WebKit2GTK 4.1
- **macOS**: macOS 10.15 (Catalina) or later
- **Windows**: Windows 10 (1809) or later

### VPN Protocols
- **WireGuard**: `wireguard-tools` package (installed automatically with .deb)
- **OpenVPN**: `openvpn` package (optional, for OpenVPN protocol support)
- **IKEv2/IPSec**: `strongswan` + `swanctl` (optional, for IPSec protocol support)

### Architecture Support
- x86_64 (amd64) - Linux, macOS, Windows
- ARM64 (aarch64) - Linux, macOS (Apple Silicon)

## Uninstall

### Linux (deb)
```bash
sudo dpkg -r privycs-vpn
```

### macOS
```bash
rm -rf /Applications/Privycs\ VPN.app
```

### Windows
```powershell
# Via Settings > Apps, or:
msiexec /x privycs-vpn.msi
```

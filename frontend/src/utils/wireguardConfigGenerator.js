/**
 * WireGuard Client Configuration Generator
 * Generates platform-specific .conf files for WireGuard VPN clients
 */

/**
 * Generate WireGuard client configuration
 * @param {Object} params - Configuration parameters
 * @returns {string} Complete .conf file content
 */
export function generateClientConfig(params) {
  const {
    // Client settings
    clientPrivateKey,
    clientAddress,
    clientDNS = ['1.1.1.1', '1.0.0.1'],

    // Server settings
    serverPublicKey,
    serverEndpoint,
    serverPort = 51820,

    // Network settings
    allowedIPs = ['0.0.0.0/0', '::/0'],
    persistentKeepalive = 25,

    // Advanced
    mtu,
    presharedKey,
    interfaceName = 'wg0'
  } = params

  const isFullTunnel = allowedIPs.some(ip => ip.trim() === '0.0.0.0/0')
  // Split-tunnel with public IP ranges: CIDRs like 64.0.0.0/2 cover the endpoint IP,
  // causing a routing loop on Linux. wg-quick handles this for 0.0.0.0/0 but NOT for split CIDRs.
  const hasSplitPublicRoutes = !isFullTunnel && allowedIPs.some(ip => {
    const trimmed = ip.trim()
    return /^\d+\.\d+\.\d+\.\d+\/\d+$/.test(trimmed) && !trimmed.startsWith('10.') && !trimmed.startsWith('172.') && !trimmed.startsWith('192.168.')
  })

  let config = '[Interface]\n'
  config += `PrivateKey = ${clientPrivateKey}\n`

  // Only include Address if provided (routers may not have a tunnel IP)
  if (clientAddress) {
    config += `Address = ${clientAddress}\n`
  }

  if (clientDNS && clientDNS.length > 0) {
    config += `DNS = ${clientDNS.join(', ')}\n`
  }

  if (mtu) {
    config += `MTU = ${mtu}\n`
  }

  // For Linux split-tunnel configs with public IP ranges: add endpoint route
  // to prevent routing loop (encrypted WG packets must bypass the tunnel)
  if (hasSplitPublicRoutes && serverEndpoint) {
    config += `PostUp = ip route add ${serverEndpoint} $(ip route show default | sed 's/default//') || true\n`
    config += `PreDown = ip route del ${serverEndpoint} || true\n`
  }

  config += '\n[Peer]\n'
  config += `PublicKey = ${serverPublicKey}\n`

  if (presharedKey) {
    config += `PresharedKey = ${presharedKey}\n`
  }

  config += `AllowedIPs = ${allowedIPs.join(', ')}\n`
  config += `Endpoint = ${serverEndpoint}:${serverPort}\n`

  if (persistentKeepalive) {
    config += `PersistentKeepalive = ${persistentKeepalive}\n`
  }

  return config
}

/**
 * Generate platform-specific setup instructions
 * @param {string} platform - Platform: 'linux', 'windows', 'android', 'ios'
 * @returns {string} Setup instructions in markdown format
 */
export function generateSetupInstructions(platform) {
  const instructions = {
    linux: `
# Linux Setup

## 1. Install WireGuard
\`\`\`bash
# Ubuntu/Debian
sudo apt install wireguard

# Fedora/RHEL
sudo dnf install wireguard-tools

# Arch Linux
sudo pacman -S wireguard-tools
\`\`\`

## 2. Import Configuration
\`\`\`bash
# Copy config file
sudo cp client.conf /etc/wireguard/wg0.conf

# Set correct permissions
sudo chmod 600 /etc/wireguard/wg0.conf
\`\`\`

## 3. Start VPN
\`\`\`bash
# Start the VPN
sudo wg-quick up wg0

# Enable on boot (optional)
sudo systemctl enable wg-quick@wg0
\`\`\`

## 4. Test Connection
\`\`\`bash
# Check current IP (should show VPN IP)
curl ifconfig.me

# Check VPN status
sudo wg show
\`\`\`
`,

    windows: `
# Windows Setup

## 1. Install WireGuard
- Download: https://www.wireguard.com/install/
- Run installer (wireguard-installer.exe)

## 2. Import Configuration
1. Open WireGuard GUI
2. Click "Import tunnel(s) from file"
3. Select downloaded .conf file
4. Click "Activate"

## 3. Test Connection
1. Open browser and check IP: https://ifconfig.me
2. Verify you see the VPN server's IP address

## 4. Troubleshooting
- Check firewall settings: Windows Defender Firewall
- Reconnect if connection fails: Right-click → Deactivate → Activate
`,

    android: `
# Android Setup

## 1. Install WireGuard
- Download from Google Play Store
- Or F-Droid: https://f-droid.org/packages/com.wireguard.android/

## 2. Import Configuration
**Method 1: QR Code (Easiest)**
1. Open WireGuard app
2. Tap "+" → "Scan from QR code"
3. Scan the QR code displayed on server

**Method 2: File Import**
1. Save .conf file to phone
2. Open WireGuard app
3. Tap "+" → "Import from file or archive"
4. Select .conf file

## 3. Test Connection
1. Connect to VPN
2. Check IP: Open browser → https://ifconfig.me
3. Verify you see the VPN server's IP address

## 4. Always-On VPN (Optional)
1. Android Settings → Network & Internet → VPN
2. Tap ⚙️ next to WireGuard
3. Enable "Always-on VPN"
4. VPN starts automatically on boot
`,

    ios: `
# iOS/iPadOS Setup

## 1. Install WireGuard
- Download from App Store
- https://apps.apple.com/app/wireguard/id1441195209

## 2. Import Configuration
**Method 1: QR Code (Easiest)**
1. Open WireGuard app
2. Tap "+" → "Create from QR code"
3. Scan the QR code displayed on server

**Method 2: File Import**
1. Save .conf file to iCloud/Files
2. Open WireGuard app
3. Tap "+" → "Create from file or archive"
4. Select .conf file

## 3. Test Connection
1. Connect to VPN
2. Check IP: Safari → https://ifconfig.me
3. Verify you see the VPN server's IP address

## 4. Configure On-Demand Activation (Optional)
1. Tap "Edit" → "On-Demand Activation"
2. Add rule: "Cellular" → "Connect"
3. Add rule: "Wi-Fi" → "Connect" → "Any SSID"
4. This keeps VPN always active

## 5. Always-On VPN
iOS 14+ supports always-on VPN:
1. Settings → General → VPN & Device Management
2. Select WireGuard VPN
3. Enable "Connect On Demand"
4. VPN reconnects automatically
`
  }

  return instructions[platform] || 'Platform not supported'
}

/**
 * Generate QR code data for mobile import
 * @param {string} configContent - WireGuard configuration content
 * @returns {string} QR code ready string
 */
export function generateQRCodeData(configContent) {
  // WireGuard mobile apps support direct config import via QR
  return configContent
}

/**
 * Download configuration file
 * @param {string} configContent - Configuration content
 * @param {string} filename - Filename for download
 */
export function downloadConfig(configContent, filename = 'client.conf') {
  const blob = new Blob([configContent], { type: 'text/plain' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  URL.revokeObjectURL(url)
}

export default {
  generateClientConfig,
  generateSetupInstructions,
  generateQRCodeData,
  downloadConfig
}

/**
 * WireGuard Client Configuration Generator
 * Generates platform-specific .conf files for WireGuard VPN clients
 */

/**
 * WireGuard client Endpoint value: an IPv6 literal needs brackets
 * ("[2001:db8::1]:51820"); the Windows and Android apps reject it without.
 * @param {string} host - hostname, IPv4 or IPv6 address
 * @param {number|string} port
 * @returns {string}
 */
export function formatEndpoint(host, port) {
  const h = String(host ?? '')
  const bracketed = h.includes(':') && !h.startsWith('[') ? `[${h}]` : h
  return `${bracketed}:${port}`
}

/**
 * PostUp/PreDown lines that keep the encrypted traffic to the server's
 * address outside the tunnel (host route via the current default route), for
 * the address family of ip.
 * @param {string} ip - resolved server address
 * @returns {string} two config lines ending in a newline, or '' without ip
 */
export function endpointRouteLines(ip) {
  if (!ip) return ''
  const v6 = String(ip).includes(':')
  const fam = v6 ? 'ip -6' : 'ip'
  const host = `${ip}/${v6 ? 128 : 32}`
  return `PostUp = ${fam} route add ${host} $(${fam} route show default | sed 's/default//') || true\n` +
    `PreDown = ${fam} route del ${host} || true\n`
}

/**
 * Config text of an existing peer
 * @param {Object} config - "config" of GET /api/v1/wireguard/peers/{id}/client-config
 * @param {string} platform - linux, macos, windows, android or ios
 * @returns {string} Complete .conf file content
 */
export function peerConfigText(config, platform) {
  let content = '[Interface]\n'
  content += `PrivateKey = ${config.peer_private_key}\n`

  // Only include Address if peer has a tunnel IP (routers may not have one)
  if (config.peer_address) content += `Address = ${config.peer_address}\n`
  if (config.dns) content += `DNS = ${config.dns}\n`
  if (config.mtu > 0) content += `MTU = ${config.mtu}\n`

  // AmneziaWG obfuscation block, pre-rendered server-side from the merged
  // interface defaults + per-peer Jc/Jmin/Jmax override.
  if (config.obfuscation_enabled && config.obfuscation_config_lines) {
    content += config.obfuscation_config_lines
  }

  // Endpoint route protection: prevents a routing loop when AllowedIPs cover
  // the endpoint IP. Linux and macOS use wg-quick, which supports PostUp.
  if ((platform === 'linux' || platform === 'macos') && config.endpoint_route_ip) {
    content += endpointRouteLines(config.endpoint_route_ip)
  }

  content += '\n[Peer]\n'
  content += `PublicKey = ${config.server_public_key}\n`
  if (config.preshared_key) content += `PresharedKey = ${config.preshared_key}\n`
  content += `AllowedIPs = ${config.allowed_ips}\n`
  content += `Endpoint = ${formatEndpoint(config.server_endpoint, config.server_port)}\n`
  if (config.persistent_keepalive > 0) content += `PersistentKeepalive = ${config.persistent_keepalive}\n`

  return content
}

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

  // Endpoint route protection: always include when endpoint is a hostname or public IP.
  // Prevents routing loop when AllowedIPs cover the endpoint (safe to include always).
  const endpointRouteIP = params.endpointRouteIP || serverEndpoint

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

  // Endpoint route protection: add host route via default gateway to prevent routing loop
  // when split-tunnel AllowedIPs cover the endpoint IP. Safe to include always.
  config += endpointRouteLines(endpointRouteIP)

  config += '\n[Peer]\n'
  config += `PublicKey = ${serverPublicKey}\n`

  if (presharedKey) {
    config += `PresharedKey = ${presharedKey}\n`
  }

  config += `AllowedIPs = ${allowedIPs.join(', ')}\n`
  config += `Endpoint = ${formatEndpoint(serverEndpoint, serverPort)}\n`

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

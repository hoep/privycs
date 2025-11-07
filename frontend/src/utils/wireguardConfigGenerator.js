/**
 * WireGuard Client Configuration Generator with Kill Switch Support
 * Generates platform-specific .conf files with integrated kill switch protection
 */

/**
 * Generate kill switch rules for Linux clients
 * @param {string} interfaceName - WireGuard interface name (e.g., wg0)
 * @param {string} mode - Kill switch mode: 'strict', 'relaxed', 'custom'
 * @param {Object} options - Additional options
 * @returns {Object} PostUp and PreDown rules
 */
export function generateLinuxKillSwitchRules(interfaceName, mode = 'strict', options = {}) {
  const {
    allowLAN = false,
    allowedSubnets = [],
    dns = []
  } = options

  const rules = {
    postUp: [],
    preDown: []
  }

  // Core kill switch rule - block all non-VPN traffic
  const killSwitchRule = `iptables -I OUTPUT ! -o ${interfaceName} -m mark ! --mark $(wg show ${interfaceName} fwmark) -m addrtype ! --dst-type LOCAL -j REJECT`
  rules.postUp.push(killSwitchRule)
  rules.preDown.push(killSwitchRule.replace('-I OUTPUT', '-D OUTPUT'))

  // IPv6 kill switch
  const ipv6KillSwitchRule = `ip6tables -I OUTPUT ! -o ${interfaceName} -m mark ! --mark $(wg show ${interfaceName} fwmark) -m addrtype ! --dst-type LOCAL -j REJECT`
  rules.postUp.push(ipv6KillSwitchRule)
  rules.preDown.push(ipv6KillSwitchRule.replace('-I OUTPUT', '-D OUTPUT'))

  // Relaxed mode: Allow LAN traffic
  if (mode === 'relaxed' || allowLAN) {
    // Allow private IPv4 ranges (10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16)
    const lanRules = [
      `iptables -I OUTPUT -d 10.0.0.0/8 -j ACCEPT`,
      `iptables -I OUTPUT -d 172.16.0.0/12 -j ACCEPT`,
      `iptables -I OUTPUT -d 192.168.0.0/16 -j ACCEPT`,
      `iptables -I OUTPUT -d 169.254.0.0/16 -j ACCEPT`, // Link-local
      // IPv6 private ranges
      `ip6tables -I OUTPUT -d fc00::/7 -j ACCEPT`, // Unique local addresses
      `ip6tables -I OUTPUT -d fe80::/10 -j ACCEPT` // Link-local
    ]

    lanRules.forEach(rule => {
      rules.postUp.unshift(rule) // Add before kill switch rule
      rules.preDown.push(rule.replace('-I OUTPUT', '-D OUTPUT'))
    })
  }

  // Custom mode: Allow specific subnets
  if (mode === 'custom' && allowedSubnets.length > 0) {
    allowedSubnets.forEach(subnet => {
      const isIPv6 = subnet.includes(':')
      const cmd = isIPv6 ? 'ip6tables' : 'iptables'
      const rule = `${cmd} -I OUTPUT -d ${subnet} -j ACCEPT`
      rules.postUp.unshift(rule)
      rules.preDown.push(rule.replace('-I OUTPUT', '-D OUTPUT'))
    })
  }

  // DNS leak protection
  if (dns.length > 0) {
    dns.forEach(dnsServer => {
      const isIPv6 = dnsServer.includes(':')
      const cmd = isIPv6 ? 'ip6tables' : 'iptables'
      // Only allow DNS through VPN interface
      const rule = `${cmd} -I OUTPUT -o ${interfaceName} -d ${dnsServer} -p udp --dport 53 -j ACCEPT`
      rules.postUp.unshift(rule)
      rules.preDown.push(rule.replace('-I OUTPUT', '-D OUTPUT'))
    })
  }

  return rules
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

    // Kill switch settings
    killSwitch = false,
    killSwitchMode = 'strict',
    killSwitchOptions = {},

    // Advanced
    mtu,
    presharedKey,
    interfaceName = 'wg0'
  } = params

  let config = '[Interface]\n'
  config += `PrivateKey = ${clientPrivateKey}\n`
  config += `Address = ${clientAddress}\n`

  if (clientDNS && clientDNS.length > 0) {
    config += `DNS = ${clientDNS.join(', ')}\n`
  }

  if (mtu) {
    config += `MTU = ${mtu}\n`
  }

  // Add kill switch rules for Linux
  if (killSwitch) {
    const rules = generateLinuxKillSwitchRules(
      interfaceName,
      killSwitchMode,
      { ...killSwitchOptions, dns: clientDNS }
    )

    config += '\n# Kill Switch Protection (Linux)\n'
    config += '# These rules block all non-VPN traffic to prevent leaks\n'
    rules.postUp.forEach(rule => {
      config += `PostUp = ${rule}\n`
    })
    rules.preDown.forEach(rule => {
      config += `PreDown = ${rule}\n`
    })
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
 * @param {boolean} killSwitch - Whether kill switch is enabled
 * @returns {string} Setup instructions in markdown format
 */
export function generateSetupInstructions(platform, killSwitch = false) {
  const instructions = {
    linux: `
# Linux Setup with Kill Switch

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

## 3. Start VPN with Kill Switch
\`\`\`bash
# Start the VPN
sudo wg-quick up wg0

# Verify kill switch is active
sudo iptables -L OUTPUT -n -v | grep REJECT

# Enable on boot (optional)
sudo systemctl enable wg-quick@wg0
\`\`\`

## 4. Test Kill Switch
\`\`\`bash
# Check current IP (should show VPN IP)
curl ifconfig.me

# Stop VPN
sudo wg-quick down wg0

# Try to connect (should fail with kill switch)
curl ifconfig.me
# ^ This should timeout/fail - kill switch working!
\`\`\`

## 5. Disable Kill Switch Temporarily
\`\`\`bash
# Edit config and comment out PostUp/PreDown rules
sudo nano /etc/wireguard/wg0.conf
# Add # before PostUp and PreDown lines

# Restart VPN
sudo wg-quick down wg0
sudo wg-quick up wg0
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

## 3. Enable Kill Switch (Built-in)
${killSwitch ? `
⚠️ **Note:** Your configuration includes Linux-specific kill switch rules.
Windows has a **built-in kill switch** feature:

1. Right-click tunnel → "Edit"
2. Check **"Block untunneled traffic (kill switch)"**
3. Save and reconnect

Windows kill switch is automatic and more reliable than iptables!
` : `
1. Right-click tunnel → "Edit"
2. Check **"Block untunneled traffic (kill switch)"**
3. Save and reconnect
`}

## 4. Test Kill Switch
1. Open browser and check IP: https://ifconfig.me
2. Disconnect VPN
3. Try to browse - should be blocked!
4. Only local network access remains

## 5. Troubleshooting
- If you can't access local network: Disable kill switch temporarily
- Check firewall settings: Windows Defender Firewall
- Reconnect if kill switch fails: Right-click → Deactivate → Activate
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

## 3. Enable Android Kill Switch
${killSwitch ? `
⚠️ **Note:** Your configuration includes Linux iptables rules that won't work on Android.
Android has **system-level VPN kill switch**:
` : ''}

1. Open tunnel settings (tap tunnel name)
2. Enable **"Block connections without VPN"**
3. This blocks ALL traffic when VPN disconnects
4. Android enforces this at system level (more secure!)

## 4. Test Kill Switch
1. Connect to VPN
2. Check IP: Open browser → https://ifconfig.me
3. Disable VPN
4. Try browsing → Should be blocked
5. Only local network (WiFi/mobile) management allowed

## 5. Always-On VPN (Recommended)
1. Android Settings → Network & Internet → VPN
2. Tap ⚙️ next to WireGuard
3. Enable "Always-on VPN"
4. Enable "Block connections without VPN"
5. VPN starts automatically on boot!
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

## 3. Enable iOS Kill Switch
${killSwitch ? `
⚠️ **Note:** Your configuration includes Linux iptables rules that won't work on iOS.
iOS has **system-level VPN protection**:
` : ''}

1. Open tunnel settings (tap tunnel name)
2. Enable "On Demand"
3. iOS enforces VPN-only connectivity automatically
4. More secure than iptables!

## 4. Configure On-Demand Activation
1. Tap "Edit" → "On-Demand Activation"
2. Add rule: "Cellular" → "Connect"
3. Add rule: "Wi-Fi" → "Connect" → "Any SSID"
4. This keeps VPN always active!

## 5. Test Protection
1. Connect to VPN
2. Check IP: Safari → https://ifconfig.me
3. Disable VPN
4. iOS blocks internet access automatically
5. Only local network (AirDrop, etc.) works

## 6. Always-On VPN
iOS 14+ supports always-on VPN:
1. Settings → General → VPN & Device Management
2. Select WireGuard VPN
3. Enable "Connect On Demand"
4. VPN reconnects automatically!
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
  generateLinuxKillSwitchRules,
  generateSetupInstructions,
  generateQRCodeData,
  downloadConfig
}

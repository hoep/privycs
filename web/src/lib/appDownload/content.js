/* Privycs VPN app-download pages — real, doc-sourced content.
 *
 * The visual design comes from the design package; the *facts* come from the
 * existing /app/:os page (closed beta / TestFlight, real requirements, real
 * AmneziaWG + kill-switch model, real pricing). Deliberately NO fabricated
 * download URLs, versions or checksums — the primary CTA points at the docs,
 * mirroring the /app hub. */

export const PLATFORM_ORDER = ['android', 'ios', 'windows', 'macos', 'linux']

export const PLATFORMS = {
  android: {
    name: 'Android', device: 'phone', store: 'Google Play', tagline: 'Closed beta',
    docs: '/docs/android-client', privacy: '/docs/android-client-privacy',
    primaryLabel: 'Setup guide', primaryIcon: 'file',
    lead: 'Android 8.0 and up. WireGuard, AmneziaWG, OpenVPN and IPSec/IKEv2 in one app, with fine-grained Connect-on-Demand by Wi-Fi name, home-screen widgets and a Quick-Settings tile. Currently in <b>closed testing</b>.',
    meta: [['Min OS', 'Android 8.0+'], ['Channel', 'Closed beta'], ['Protocols', '4'], ['License', 'GPL-3']],
    steps: [
      { ic: 'download', t: 'Get the app', d: 'Closed testing on Google Play, or a direct signed APK. Public release is on the way.' },
      { ic: 'shield', t: 'Approve permissions at first run', d: 'A prominent in-app disclosure explains exactly why each permission is asked. Everything is declinable.' },
      { ic: 'qr', t: 'Import any config', d: 'Scan a QR, open a <code>.conf</code> / <code>.ovpn</code> / <code>.sswan</code> / <code>.mobileconfig</code>, or paste a token — any provider or your own server.' },
    ],
    req: [
      'Android 8.0 (API 26) or later',
      'ARMv8, ARMv7 or x86_64',
      'Optional location only, so Android reveals the Wi-Fi name for on-demand rules (declinable)',
    ],
    security: [
      { t: 'AmneziaWG: built in, zero setup', d: 'The AmneziaWG engine (amneziawg-android) is bundled and runs in-process. Nothing extra to install.' },
      { t: 'Hardcore Kill Switch', d: 'Android VpnService sinkhole plus per-app split tunnel — all traffic blocked the instant the tunnel drops.' },
    ],
    faqExtra: { q: 'Why closed testing?', a: 'Google requires a testing period before public release. The beta is feature-complete and stable; the public Play release is on the way.' },
    screenshots: [
      { key: 'connect', title: 'One tap, four protocols', caption: 'Switch AmneziaWG, WireGuard, OpenVPN or IPSec on a single connection.' },
      { key: 'multi', title: 'Multi-config connections', caption: 'Many protocols and endpoints grouped under one connection.' },
      { key: 'pool', title: 'Live pool with rotation', caption: 'Round-robin pool, auto-rotation and seamless failover.' },
      { key: 'c_pool', title: 'Massive pool coverage', caption: 'Hundreds of servers across continents, with policies.' },
      { key: 'c_exit_pool', title: 'Per-pool tuning', caption: 'Split-tunnel bypass and per-pool DNS override.' },
      { key: 'rules', title: 'Fine-grained on-demand', caption: 'Per-SSID / per-network rules drive connect & disconnect.' },
      { key: 'tunnel_health', title: 'Tunnel health & recovery', caption: 'ICMP health probe with automatic recovery and failover.' },
      { key: 'per_app', title: 'Settings & encrypted backup', caption: 'Per-app VPN, AES-256 backup, diagnostics, theming.' },
    ],
  },
  ios: {
    name: 'iOS', device: 'phone', store: 'TestFlight', tagline: 'TestFlight beta',
    docs: '/docs/ios-client', privacy: '/docs/ios-client-privacy',
    primaryLabel: 'Setup guide', primaryIcon: 'file',
    lead: 'iOS / iPadOS 17 and up. WireGuard, AmneziaWG, OpenVPN and IPSec/IKEv2 in one app, built on Apple’s NetworkExtension — with per-SSID on-demand rules, VPN pools and encrypted cross-platform backup. Currently in <b>TestFlight beta</b>.',
    meta: [['Min OS', 'iOS / iPadOS 17+'], ['Channel', 'TestFlight'], ['Protocols', '4'], ['License', 'GPL-3']],
    steps: [
      { ic: 'apple', t: 'Join the TestFlight beta', d: 'Install via TestFlight; the App Store release is on the way.' },
      { ic: 'shield', t: 'Allow the VPN configuration', d: 'On first connect iOS asks you to allow Privycs to add a VPN configuration (Personal VPN / NetworkExtension).' },
      { ic: 'qr', t: 'Import any config', d: 'Scan a QR, open a <code>.conf</code> / <code>.ovpn</code> / <code>.sswan</code>, or pull from your Privycs gateway — any provider or your own server.' },
    ],
    req: [
      'iOS / iPadOS 17 or later',
      'iPhone or iPad',
      'Optional Wi-Fi information access only, so iOS reveals the Wi-Fi name / BSSID for on-demand rules (declinable)',
    ],
    security: [
      { t: 'AmneziaWG: built in, zero setup', d: 'amneziawg-apple is bundled and runs in-process inside the NetworkExtension — exactly like vanilla WireGuard.' },
      { t: 'Kill Switch by iOS', d: 'On-demand keeps the tunnel up and the NetworkExtension blocks any traffic outside it.' },
    ],
    faqExtra: { q: 'Why is iOS distributed via TestFlight?', a: 'The App Store release is in progress; TestFlight gives you the feature-complete beta now, with automatic updates.' },
  },
  windows: {
    name: 'Windows', device: 'desktop', store: 'Direct download', tagline: '10 / 11',
    docs: '/docs/desktop-client', privacy: '/docs/desktop-client-privacy',
    primaryLabel: 'Setup guide', primaryIcon: 'file',
    lead: 'Windows 10 and 11. WireGuard, AmneziaWG, OpenVPN and IPSec/IKEv2 side by side, with a WFP-backed Hardcore Kill Switch and a privileged helper service that runs the obfuscated tunnels for you.',
    meta: [['OS', 'Windows 10 / 11 (x64)'], ['Channel', 'Direct'], ['Protocols', '4'], ['License', 'GPL-3']],
    steps: [
      { ic: 'download', t: 'Run the installer', d: 'Setup installs the app and the WebView2 Runtime automatically — no manual prerequisites.' },
      { ic: 'cog', t: 'Approve the privileged helper', d: 'On first connect the helper service is registered. It runs AmneziaWG in-process and drives the WFP kill switch.' },
      { ic: 'file', t: 'Import any config', d: 'Open a <code>.conf</code> / <code>.ovpn</code> / <code>.sswan</code>, scan a QR or paste a token — from any provider or your own server.' },
    ],
    req: [
      'Windows 10 or 11 (x64)',
      'WebView2 Runtime — installed automatically by setup',
      'Privileged helper service (installed on first run) for AmneziaWG + Kill Switch',
    ],
    security: [
      { t: 'AmneziaWG: nothing extra to install', d: 'The AmneziaWG engine is built in and runs in-process via the privileged helper. No external userland, no kernel module.' },
      { t: 'Hardcore Kill Switch', d: 'Windows Filtering Platform (WFP), driven by the privileged helper — engages instantly on tunnel drop.' },
    ],
    faqExtra: { q: 'Is the driver safe?', a: 'Privycs uses the standard signed WinTUN driver and Windows Filtering Platform for the kill switch — the same primitives the official WireGuard client uses.' },
  },
  macos: {
    name: 'macOS', device: 'desktop', store: 'Direct download', tagline: 'Universal',
    docs: '/docs/desktop-client', privacy: '/docs/desktop-client-privacy',
    primaryLabel: 'Setup guide', primaryIcon: 'file',
    lead: 'macOS 10.13 High Sierra or later. WireGuard and AmneziaWG are statically linked and run in-process — no Homebrew, no kernel extensions. OpenVPN and IPSec/IKEv2 included, with a pf-backed kill switch.',
    meta: [['OS', 'macOS 10.13+'], ['Arch', 'Apple Silicon · Intel'], ['Protocols', '4'], ['License', 'GPL-3']],
    steps: [
      { ic: 'box', t: 'Open the app', d: 'Move Privycs VPN to Applications and launch it.' },
      { ic: 'cog', t: 'Approve the helper', d: 'macOS asks you to authorise the privileged helper (LaunchDaemon) the first time you connect.' },
      { ic: 'file', t: 'Import any config', d: 'Open a <code>.conf</code> / <code>.ovpn</code> / <code>.sswan</code> / <code>.mobileconfig</code>, scan a QR or paste a token — any provider or your own server.' },
    ],
    req: [
      'macOS 10.13 (High Sierra) or later',
      'Apple Silicon and Intel — universal',
      'Privileged helper (LaunchDaemon), approved on first connect',
    ],
    security: [
      { t: 'AmneziaWG: built in, zero setup', d: 'amneziawg-go is statically linked and runs in-process — exactly like vanilla WireGuard. No Homebrew package, nothing to install.' },
      { t: 'Hardcore Kill Switch', d: 'The macOS packet filter (pf) — engages instantly on tunnel drop.' },
    ],
    faqExtra: { q: 'Gatekeeper warning?', a: 'There shouldn’t be one — the build is notarized and stapled. If macOS still prompts, right-click the app and choose Open the first time.' },
  },
  linux: {
    name: 'Linux', device: 'desktop', store: 'Direct download', tagline: 'GTK · tray',
    docs: '/docs/desktop-client', privacy: '/docs/desktop-client-privacy',
    primaryLabel: 'Setup guide', primaryIcon: 'file',
    lead: 'A native GTK app with system-tray integration. WireGuard, OpenVPN and IPSec/IKEv2 work out of the box; AmneziaWG reuses the system awg-quick userland — the same model as vanilla wg-quick. iptables-backed kill switch.',
    meta: [['UI', 'GTK 3 · tray'], ['Arch', 'x86-64 · aarch64'], ['Protocols', '4'], ['License', 'GPL-3']],
    steps: [
      { ic: 'term', t: 'Install the runtime deps', d: '<code>sudo apt install libgtk-3-0 libwebkit2gtk-4.1-0 libayatana-appindicator3-1</code> (older Ubuntu: <code>libwebkit2gtk-4.0-37</code>).' },
      { ic: 'bolt', t: 'Launch Privycs VPN', d: 'Run the app — it lives in the system tray when minimized. WireGuard / OpenVPN / IPSec work immediately.' },
      { ic: 'cog', t: 'For AmneziaWG: add the userland', d: 'Install <code>amneziawg-tools</code> + a backend (kernel module or amneziawg-go). Full per-distro guide in the desktop docs.' },
    ],
    req: [
      'GTK 3, WebKit2GTK 4.1, libayatana-appindicator3',
      'Debian / Ubuntu / Zorin / Mint: install the prerequisites (see docs)',
      'AmneziaWG protocol: system awg-quick userland (see docs)',
    ],
    security: [
      { t: 'AmneziaWG: one-time userland setup', d: 'The client reuses the system awg-quick userland (same as it uses wg-quick for vanilla WireGuard). The desktop docs have a copy-paste guide.' },
      { t: 'Hardcore Kill Switch', d: 'An iptables PRIVYCS_SINKHOLE chain with snapshot + rollback.' },
    ],
    faqExtra: { q: 'Which package?', a: 'A native GTK build with tray autostart and system integration; see the desktop docs for your distro’s prerequisites.' },
  },
}

/* What you get — shared across every platform (matches the /app hub). */
export const INCLUDED = [
  { ic: 'layers', t: '4 protocols, 1 app', d: 'WireGuard, AmneziaWG, OpenVPN and IPSec/IKEv2 — plus multiple configs per connection.' },
  { ic: 'box', t: 'VPN pools', d: 'Group endpoints into a pool with round-robin rotation, pre-warm and per-pool split tunnel.' },
  { ic: 'wifi', t: 'On-demand rules', d: 'Per-SSID / BSSID and network-type triggers pick the right tunnel automatically.' },
  { ic: 'rotate', t: 'Automatic failover', d: 'A DPI-blocked or unhealthy protocol falls over to the next one with no action from you.' },
  { ic: 'shield', t: 'Kill switch', d: 'All traffic is blocked the instant the tunnel drops — no silent leaks.' },
  { ic: 'eyeoff', t: 'Privacy by design', d: 'No accounts, no telemetry, no ads. Configs and keys stay in on-device storage.' },
]

export const PROTO_LINE = [
  ['amneziawg', 'AmneziaWG', 'DPI-resistant'],
  ['wireguard', 'WireGuard', 'fast & modern'],
  ['openvpn', 'OpenVPN', 'battle-tested'],
  ['ipsec', 'IPSec / IKEv2', 'native'],
]

/* Pricing — the real model: one-time, Free / Pro / Bundle. Pro is currently
 * FREE for everyone (paywall ships dormant, activates once the storefronts are
 * live), so the CTA is "Currently free", never "Buy now". iOS Pro is €10.99. */
export function pricingTiers(platformKey) {
  const proPrice = platformKey === 'ios' ? '€10.99' : '€9.99'
  return [
    {
      name: 'Free', price: '€0', tagline: 'Everything for a single VPN — forever.',
      feats: ['All 4 protocols', 'Any provider or your own server', 'Kill switch + IPv6 leak block', 'Encrypted local backup', 'No accounts · no ads'],
      cta: 'Included', best: false,
    },
    {
      name: 'Pro · single platform', price: proPrice, tagline: 'Power-user automation on one device class.',
      feats: ['Everything in Free', 'Multiple protocols per connection', 'Unlimited saved connections', 'Network rules + gateway download', 'Connection pools + per-pool split tunnel'],
      cta: 'Currently free', best: false,
    },
    {
      name: 'Pro · bundle', price: '€19.99', tagline: 'Power features on every device you own.',
      feats: ['All Pro features', 'One license key, all platforms', 'Future iOS app included on release', 'Activate by email license file — no account', '6 device installs'],
      cta: 'Currently free', best: true,
    },
  ]
}

export const PRICING_NOTE =
  'Pro is currently <b>free for everyone</b> — the paywall ships dormant and activates in a later release, once the storefronts are live. One-time purchase, never a subscription, no account.'

/* Detailed feature comparison — integrated from the former standalone
 * /app/pricing page so the full pricing story lives on every subpage.
 * Per-tier value: true (included), false (—), or a short string. */
export const COMPARE_SECTIONS = [
  {
    name: 'VPN core (free for everyone)',
    features: [
      { name: '4 protocols in one app', tiers: { free: true, pro: true, bundle: true } },
      { name: 'Self-hosted gateway support', tiers: { free: true, pro: true, bundle: true } },
      { name: 'QR / file / paste import', tiers: { free: true, pro: true, bundle: true } },
      { name: 'Kill switch + IPv6 leak protection', tiers: { free: true, pro: true, bundle: true } },
      { name: 'Per-app VPN (Android)', tiers: { free: true, pro: true, bundle: true } },
      { name: 'Tunnel-health watchdog + auto-recovery', tiers: { free: true, pro: true, bundle: true } },
      { name: 'Encrypted local backup', tiers: { free: true, pro: true, bundle: true } },
      { name: 'Encryption-at-rest for stored configs', tiers: { free: true, pro: true, bundle: true } },
      { name: 'Six languages (en/de/es/fr/it/pt)', tiers: { free: true, pro: true, bundle: true } },
    ],
  },
  {
    name: 'Pro power features',
    features: [
      { name: 'Multiple protocols per connection', tiers: { free: false, pro: true, bundle: true } },
      { name: 'Unlimited saved connections', tiers: { free: '1', pro: true, bundle: true } },
      { name: 'Network rules (per-Wi-Fi auto-tunnel)', tiers: { free: false, pro: true, bundle: true } },
      { name: 'Gateway one-tap config download', tiers: { free: false, pro: true, bundle: true } },
      { name: 'Connection pools with rotation', tiers: { free: false, pro: true, bundle: true } },
      { name: 'Per-pool split tunnel', tiers: { free: false, pro: true, bundle: true } },
    ],
  },
  {
    name: 'Platforms covered',
    features: [
      { name: 'Android (8.0+)', tiers: { free: true, pro: 'Pick one', bundle: true } },
      { name: 'Desktop (Windows / macOS / Linux)', tiers: { free: true, pro: 'Pick one', bundle: true } },
      { name: 'iOS (planned, included free in bundle)', tiers: { free: '—', pro: 'Pick one', bundle: 'On release' } },
    ],
  },
  {
    name: 'Support',
    features: [
      { name: 'GitHub issues + community', tiers: { free: true, pro: true, bundle: true } },
      { name: 'Email support', tiers: { free: false, pro: true, bundle: true } },
      { name: 'License-key cross-redeem', tiers: { free: false, pro: false, bundle: true } },
    ],
  },
]

export const COMPARE_TIERS = [
  { id: 'free', label: 'Free' },
  { id: 'pro', label: 'Pro' },
  { id: 'bundle', label: 'Bundle', best: true },
]

/* Pricing-specific FAQ — integrated from the former /app/pricing page. */
export const PRICING_FAQ = [
  { q: 'Is Privycs a hosted VPN service?', a: 'No. Privycs is a <b>client app</b> for any standards-compliant VPN server you run (your own gateway, a friend’s server, a colleague’s router). We don’t sell tunnels; we sell a really good app to manage them.' },
  { q: 'What does “dormant mode” mean for Pro?', a: 'Pro features ship today with the gating master-switch turned off. Every user on every platform can use every feature for free until the switch flips in a later release. Buying now locks in the launch price and the same license keeps working when gating activates.' },
  { q: 'How does the cross-platform bundle work?', a: 'You receive a single license key by email. Drop the same key into the Android app, the Desktop app and (when it ships) the iOS app — each verifies offline against an embedded public key. No account, no phone-home, no online activation.' },
  { q: 'Why is iOS €10.99 single and not €9.99?', a: 'Apple takes 15 % of every App Store payment under their Small Business Program. We absorb part of it; the €1 bump covers what stays at Apple. The bundle (sold off-store) keeps a flat €19.99.' },
  { q: 'Refunds?', a: 'Standard 14-day refund window via the storefront. Email <a href="mailto:support@privycs.com">support@privycs.com</a> with your order number.' },
]

/* Shared FAQ (the per-platform extra is prepended). All answers are truthful. */
export const FAQ = [
  { q: 'Do I need a Privycs account?', a: 'No. Privycs VPN has <b>no accounts and no sign-up</b>. You bring a config from any provider or your own server and it just works.' },
  { q: 'Does it work with my existing VPN?', a: 'Yes — import any standard <code>.conf</code>, <code>.ovpn</code>, <code>.sswan</code> or <code>.mobileconfig</code> from any commercial provider or your own box. Privycs adds pools, rules and failover on top.' },
  { q: 'Is there any tracking or ads?', a: 'None. No analytics, no telemetry, no ads. Configs and keys live in the app’s private on-device storage and never leave your device.' },
  { q: 'Is it open source?', a: 'Yes, licensed GPL-3. Browse and build from <code>github.com/hoep/privycs-vpn</code>.' },
]

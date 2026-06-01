<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import ProtocolLogo from '../components/ProtocolLogo.vue'
import IconGithub from '../components/IconGithub.vue'
import { SunIcon, MoonIcon } from '@heroicons/vue/24/outline'
import MobileNavMenu from '../components/MobileNavMenu.vue'
import {
  ShieldCheckIcon,
  RectangleStackIcon,
  AdjustmentsHorizontalIcon,
  ArrowPathIcon,
  EyeSlashIcon,
  Squares2X2Icon,
  ComputerDesktopIcon,
  DevicePhoneMobileIcon,
  ArrowRightIcon,
  ArrowLeftIcon,
  BookOpenIcon,
  CheckIcon,
  CpuChipIcon,
  CubeTransparentIcon,
  CommandLineIcon,
} from '@heroicons/vue/24/outline'

const props = defineProps({
  os: { type: String, required: true },
  isDark: { type: Boolean, default: false },
})
const emit = defineEmits(['toggleTheme'])
const router = useRouter()

// Per-variant content. Facts sourced from the client docs
// (requirements, install model, AmneziaWG in-process vs. userland,
// kill-switch mechanism). No fabricated download URLs — the primary
// CTA points at the docs, mirroring the /app hub.
const VARIANTS = {
  android: {
    name: 'Android',
    mobile: true,
    eyebrow: 'Privycs VPN for Android',
    headline: 'Every protocol on Android,',
    headlineAccent: 'automation that just runs.',
    blurb:
      'Android 8.0 and up. WireGuard, AmneziaWG, OpenVPN and IPSec/IKEv2 in one app, with fine-grained Connect-on-Demand by Wi-Fi name, home-screen widgets and a Quick-Settings tile. Currently in closed testing.',
    docsLink: '/docs/android-client',
    privacyLink: '/docs/android-client-privacy',
    requirements: [
      'Android 8.0 (API 26) or later',
      'ARMv8, ARMv7 or x86_64',
      'Optional: location / background-location only so Android reveals the Wi-Fi name for on-demand rules (declinable)',
    ],
    steps: [
      { t: 'Get the app', d: 'Closed testing on Google Play, or a direct signed APK. Public release is on the way.' },
      { t: 'Approve permissions at first run', d: 'A prominent in-app disclosure explains exactly why each permission is asked. Everything is declinable.' },
      { t: 'Import any config', d: 'Scan a QR, open a .conf / .ovpn / .sswan / .mobileconfig, or paste a token — any provider or your own server.' },
    ],
    awg: {
      icon: CubeTransparentIcon,
      title: 'AmneziaWG: built in, zero setup',
      text: 'The AmneziaWG engine (amneziawg-android) is bundled in the app and runs in-process. Nothing extra to install.',
    },
    killswitch: 'Kill Switch via the Android VpnService sinkhole, plus per-app split tunnel — all traffic blocked the instant the tunnel drops.',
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
    name: 'iOS',
    mobile: true,
    eyebrow: 'Privycs VPN for iOS',
    headline: 'Every protocol on iPhone & iPad,',
    headlineAccent: 'native NetworkExtension.',
    blurb:
      'iOS / iPadOS 17 and up. WireGuard, AmneziaWG, OpenVPN and IPSec/IKEv2 in one app, built on Apple’s NetworkExtension — with per-SSID on-demand rules, VPN pools and encrypted cross-platform backup. Currently in TestFlight beta.',
    docsLink: '/docs/ios-client',
    privacyLink: '/docs/ios-client-privacy',
    requirements: [
      'iOS / iPadOS 17 or later',
      'iPhone or iPad',
      'Optional: Wi-Fi information access only so iOS reveals the Wi-Fi name / BSSID for on-demand rules (declinable)',
    ],
    steps: [
      { t: 'Join the TestFlight beta', d: 'Install via TestFlight; the App Store release is on the way.' },
      { t: 'Allow the VPN configuration', d: 'On first connect iOS asks you to allow Privycs to add a VPN configuration (Personal VPN / NetworkExtension).' },
      { t: 'Import any config', d: 'Scan a QR, open a .conf / .ovpn / .sswan, or pull from your Privycs gateway — any provider or your own server.' },
    ],
    awg: {
      icon: CubeTransparentIcon,
      title: 'AmneziaWG: built in, zero setup',
      text: 'The AmneziaWG engine (amneziawg-apple) is bundled and runs in-process inside the NetworkExtension — exactly like vanilla WireGuard. Nothing extra to install.',
    },
    killswitch: 'Kill Switch is enforced by iOS itself: on-demand keeps the tunnel up and the NetworkExtension blocks traffic outside it.',
  },
  windows: {
    name: 'Windows',
    mobile: false,
    eyebrow: 'Privycs VPN for Windows',
    headline: 'Every protocol on Windows,',
    headlineAccent: 'in one signed app.',
    blurb:
      'Windows 10 and 11. WireGuard, AmneziaWG, OpenVPN and IPSec/IKEv2 side by side, with a WFP-backed Hardcore Kill Switch and a privileged helper service that runs the obfuscated tunnels for you.',
    docsLink: '/docs/desktop-client',
    privacyLink: '/docs/desktop-client-privacy',
    requirements: [
      'Windows 10 or 11 (x64)',
      'WebView2 Runtime — installed automatically by setup',
      'Privileged helper service (installed on first run) for AmneziaWG + Kill Switch',
    ],
    steps: [
      { t: 'Run the installer', d: 'Setup installs the app and the WebView2 Runtime automatically — no manual prerequisites.' },
      { t: 'Approve the privileged helper', d: 'On first connect the helper service is registered. It runs AmneziaWG in-process and drives the WFP kill switch.' },
      { t: 'Import any config', d: 'Open a .conf / .ovpn / .sswan, scan a QR or paste a token — from any provider or your own server.' },
    ],
    awg: {
      icon: CubeTransparentIcon,
      title: 'AmneziaWG: nothing extra to install',
      text: 'The AmneziaWG engine is built in and runs in-process via the privileged helper. No external userland, no kernel module.',
    },
    killswitch: 'Kill Switch via Windows Filtering Platform (WFP), driven by the privileged helper.',
  },
  macos: {
    name: 'macOS',
    mobile: false,
    eyebrow: 'Privycs VPN for macOS',
    headline: 'A real native app for macOS,',
    headlineAccent: 'Apple Silicon & Intel.',
    blurb:
      'macOS 10.13 High Sierra or later. WireGuard and AmneziaWG are statically linked and run in-process — no Homebrew, no kernel extensions. OpenVPN and IPSec/IKEv2 included, with a pf-backed kill switch.',
    docsLink: '/docs/desktop-client',
    privacyLink: '/docs/desktop-client-privacy',
    requirements: [
      'macOS 10.13 (High Sierra) or later',
      'Apple Silicon and Intel — universal',
      'Privileged helper (LaunchDaemon), approved on first connect',
    ],
    steps: [
      { t: 'Open the app', d: 'Move Privycs VPN to Applications and launch it.' },
      { t: 'Approve the helper', d: 'macOS asks you to authorise the privileged helper (LaunchDaemon) the first time you connect.' },
      { t: 'Import any config', d: 'Open a .conf / .ovpn / .sswan / .mobileconfig, scan a QR or paste a token — any provider or your own server.' },
    ],
    awg: {
      icon: CpuChipIcon,
      title: 'AmneziaWG: built in, zero setup',
      text: 'amneziawg-go is statically linked into the app and runs in-process — exactly like vanilla WireGuard. No Homebrew package, nothing to install.',
    },
    killswitch: 'Kill Switch via the macOS packet filter (pf) — engages instantly on tunnel drop.',
  },
  linux: {
    name: 'Linux',
    mobile: false,
    eyebrow: 'Privycs VPN for Linux',
    headline: 'Power-user VPN on Linux,',
    headlineAccent: 'the way you expect.',
    blurb:
      'A native GTK app with system-tray integration. WireGuard, OpenVPN and IPSec/IKEv2 work out of the box; AmneziaWG reuses the system awg-quick userland — the same model as vanilla wg-quick. iptables-backed kill switch.',
    docsLink: '/docs/desktop-client',
    privacyLink: '/docs/desktop-client-privacy',
    requirements: [
      'GTK 3, WebKit2GTK 4.1, libayatana-appindicator3',
      'Debian/Ubuntu/Zorin/Mint: install the prerequisites (see docs)',
      'AmneziaWG protocol: system awg-quick userland (see docs)',
    ],
    steps: [
      { t: 'Install the runtime deps', d: 'sudo apt install libgtk-3-0 libwebkit2gtk-4.1-0 libayatana-appindicator3-1 (older Ubuntu: libwebkit2gtk-4.0-37).' },
      { t: 'Launch Privycs VPN', d: 'Run the app — it lives in the system tray when minimized. WireGuard / OpenVPN / IPSec work immediately.' },
      { t: 'For AmneziaWG: add the userland', d: 'Install amneziawg-tools + a backend (kernel module or amneziawg-go). Full per-distro guide in the desktop docs.' },
    ],
    awg: {
      icon: CommandLineIcon,
      title: 'AmneziaWG: one-time userland setup',
      text: 'On Linux the client reuses the system awg-quick userland (same as it uses wg-quick for vanilla WireGuard). The desktop docs have a copy-paste install guide.',
    },
    killswitch: 'Kill Switch via an iptables PRIVYCS_SINKHOLE chain with snapshot + rollback.',
  },
}

const data = computed(() => VARIANTS[props.os] || null)

// Invalid :os (shouldn't happen — route regex constrains it) → hub.
if (!VARIANTS[props.os]) {
  router.replace('/app')
}

// Shared, app-level superpowers (condensed from the /app hub so the
// value proposition is consistent across every variant page).
const features = [
  { icon: Squares2X2Icon, title: '4 protocols, 1 app', description: 'AmneziaWG, WireGuard, OpenVPN, IPSec/IKEv2 — even multiple configs per connection.', color: 'text-primary-500', bgColor: 'bg-primary-500/10' },
  { icon: RectangleStackIcon, title: 'VPN pools', description: 'Group endpoints, round-robin rotation, pre-warm and policies — survive a dead node automatically.', color: 'text-purple-500', bgColor: 'bg-purple-500/10' },
  { icon: AdjustmentsHorizontalIcon, title: 'Fine-grained on-demand', description: 'Per-SSID / per-network rules, trusted-network exceptions, per-rule target.', color: 'text-amber-500', bgColor: 'bg-amber-500/10' },
  { icon: ArrowPathIcon, title: 'Automatic failover', description: 'Unhealthy protocol or endpoint? It fails over to the next one on its own.', color: 'text-emerald-500', bgColor: 'bg-emerald-500/10' },
  { icon: ShieldCheckIcon, title: 'Hardcore Kill Switch', description: 'All traffic blocked the instant the tunnel drops — no silent leaks.', color: 'text-red-500', bgColor: 'bg-red-500/10' },
  { icon: EyeSlashIcon, title: 'Privacy by design', description: 'No accounts, no analytics, no ads. Configs and keys stay on device.', color: 'text-sky-500', bgColor: 'bg-sky-500/10' },
]

const protocols = [
  { key: 'amneziawg', label: 'AmneziaWG' },
  { key: 'wireguard', label: 'WireGuard' },
  { key: 'openvpn', label: 'OpenVPN' },
  { key: 'ipsec', label: 'IPSec / IKEv2' },
]
const trust = ['Any provider or server', 'No accounts', 'No tracking', 'No ads']

const ALL = ['android', 'ios', 'windows', 'macos', 'linux']
const others = computed(() =>
  ALL.filter((o) => o !== props.os).map((o) => ({
    slug: o,
    name: VARIANTS[o].name,
    mobile: VARIANTS[o].mobile,
  }))
)
</script>

<template>
  <div v-if="data" class="min-h-screen">
    <!-- Nav (identical chrome to the /app hub) -->
    <nav class="fixed top-0 left-0 right-0 z-50 bg-surface/80 backdrop-blur-md border-b border-border/50">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex items-center justify-between h-16">
          <router-link to="/" class="flex items-center gap-3">
            <img src="/privycs.png" alt="Privycs" class="w-9 h-9 rounded-lg" />
            <span class="font-bold text-xl text-text">Privycs <span class="text-text-secondary font-medium">VPN</span></span>
          </router-link>
          <div class="flex items-center gap-2">
            <router-link to="/app" class="hidden sm:inline-block px-3 py-1.5 text-sm text-text-secondary hover:text-text transition-colors">All apps</router-link>
            <router-link to="/app/pricing" class="hidden sm:inline-block px-3 py-1.5 text-sm text-text-secondary hover:text-text transition-colors">Pricing</router-link>
            <router-link :to="data.docsLink" class="hidden sm:inline-block px-3 py-1.5 text-sm text-text-secondary hover:text-text transition-colors">Docs</router-link>
            <router-link :to="data.privacyLink" class="hidden sm:inline-block px-3 py-1.5 text-sm text-text-secondary hover:text-text transition-colors">Privacy</router-link>
            <router-link to="/" class="hidden sm:inline-block px-4 py-2 text-sm font-medium text-text border border-border hover:bg-surface-hover rounded-lg transition-colors">Server</router-link>
            <!-- Mobile drawer with the items hidden on small screens. -->
            <MobileNavMenu>
              <router-link to="/app" class="px-3 py-3 text-base text-text-secondary hover:bg-surface-hover rounded-lg transition-colors">All apps</router-link>
              <router-link to="/app/pricing" class="px-3 py-3 text-base text-text-secondary hover:bg-surface-hover rounded-lg transition-colors">Pricing</router-link>
              <router-link :to="data.docsLink" class="px-3 py-3 text-base text-text-secondary hover:bg-surface-hover rounded-lg transition-colors">Docs</router-link>
              <router-link :to="data.privacyLink" class="px-3 py-3 text-base text-text-secondary hover:bg-surface-hover rounded-lg transition-colors">Privacy</router-link>
              <router-link to="/" class="px-3 py-3 text-base text-text font-medium hover:bg-surface-hover rounded-lg transition-colors">Server</router-link>
            </MobileNavMenu>
            <button @click="emit('toggleTheme')" class="p-2 rounded-lg text-text-secondary hover:bg-surface-hover transition-colors" :title="isDark ? 'Switch to light mode' : 'Switch to dark mode'">
              <MoonIcon v-if="!isDark" class="w-5 h-5" />
              <SunIcon v-else class="w-5 h-5" />
            </button>
          </div>
        </div>
      </div>
    </nav>

    <!-- Hero -->
    <section class="pt-16">
      <div class="relative overflow-hidden">
        <div class="absolute inset-0 bg-gradient-to-b from-primary-950/20 via-transparent to-transparent dark:from-primary-950/40 pointer-events-none"></div>
        <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-16 pb-12 lg:pt-24 lg:pb-20">
          <div class="grid lg:grid-cols-2 gap-12 items-center">
            <div class="text-center lg:text-left">
              <router-link to="/app" class="inline-flex items-center gap-1.5 text-sm text-text-secondary hover:text-text transition-colors mb-6">
                <ArrowLeftIcon class="w-4 h-4" /> All apps
              </router-link>
              <div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-primary-600/10 text-primary-600 dark:text-primary-400 text-sm font-medium mb-6">
                <component :is="data.mobile ? DevicePhoneMobileIcon : ComputerDesktopIcon" class="w-4 h-4" />
                {{ data.eyebrow }}
              </div>
              <h1 class="text-4xl sm:text-5xl lg:text-6xl font-bold text-text leading-tight mb-6">
                {{ data.headline }}<br />
                <span class="text-primary-600 dark:text-primary-400">{{ data.headlineAccent }}</span>
              </h1>
              <p class="text-lg sm:text-xl text-text-secondary max-w-xl mx-auto lg:mx-0 mb-8 leading-relaxed">
                {{ data.blurb }}
              </p>
              <div class="flex flex-col sm:flex-row items-center gap-4 justify-center lg:justify-start">
                <router-link :to="data.docsLink" class="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 text-base font-semibold text-white bg-primary-600 hover:bg-primary-700 rounded-xl transition-all shadow-lg shadow-primary-600/20 hover:shadow-primary-600/30">
                  <BookOpenIcon class="w-5 h-5" /> Setup guide
                </router-link>
                <router-link :to="data.privacyLink" class="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 text-base font-medium text-text border border-border hover:bg-surface-hover rounded-xl transition-colors">
                  <ShieldCheckIcon class="w-5 h-5" /> Privacy policy
                </router-link>
              </div>
              <div class="mt-6 flex flex-wrap gap-x-5 gap-y-2 justify-center lg:justify-start">
                <span v-for="t in trust" :key="t" class="inline-flex items-center gap-1.5 text-sm text-text-secondary">
                  <CheckIcon class="w-4 h-4 text-emerald-500" /> {{ t }}
                </span>
              </div>
            </div>

            <!-- Neutral device visual (no real screenshots / no infra) -->
            <div class="relative">
              <div class="absolute -inset-6 bg-gradient-to-tr from-primary-600/20 to-transparent blur-2xl rounded-full pointer-events-none"></div>

              <!-- Phone frame for mobile variants -->
              <div v-if="data.mobile" class="relative mx-auto w-[260px] sm:w-[300px] rounded-[2.2rem] border border-border bg-surface shadow-2xl shadow-primary-900/10 p-3">
                <div class="rounded-[1.7rem] bg-surface-secondary/40 border border-border/60 overflow-hidden">
                  <div class="px-5 py-4 flex items-center gap-3 border-b border-border/60">
                    <img src="/privycs.png" alt="" class="w-8 h-8 rounded-lg" />
                    <div>
                      <div class="text-sm font-semibold text-text">Privycs VPN</div>
                      <div class="text-xs text-text-secondary">Any provider · any server</div>
                    </div>
                  </div>
                  <div class="px-5 py-8 text-center">
                    <div class="w-24 h-24 mx-auto rounded-full bg-primary-600/15 border border-primary-600/30 flex items-center justify-center">
                      <ShieldCheckIcon class="w-12 h-12 text-primary-600 dark:text-primary-400" />
                    </div>
                    <div class="mt-4 text-base font-semibold text-text">Connected</div>
                    <div class="text-xs text-text-secondary">Pool · auto-failover active</div>
                  </div>
                  <div class="px-4 pb-5 grid grid-cols-2 gap-2">
                    <div v-for="p in protocols" :key="p.key" class="flex items-center gap-2 rounded-lg border border-border/60 bg-surface px-3 py-2">
                      <ProtocolLogo :name="p.key" size="md" />
                      <div class="text-xs font-semibold text-text">{{ p.label }}</div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Desktop window frame for desktop variants -->
              <div v-else class="relative mx-auto w-full max-w-[420px] rounded-2xl border border-border bg-surface shadow-2xl shadow-primary-900/10 p-3">
                <div class="rounded-xl bg-surface-secondary/40 border border-border/60 overflow-hidden">
                  <div class="px-5 py-3 flex items-center gap-2 border-b border-border/60">
                    <span class="w-3 h-3 rounded-full bg-red-400/70"></span>
                    <span class="w-3 h-3 rounded-full bg-amber-400/70"></span>
                    <span class="w-3 h-3 rounded-full bg-emerald-400/70"></span>
                    <span class="ml-3 text-xs text-text-secondary">Privycs VPN — {{ data.name }}</span>
                  </div>
                  <div class="px-6 py-9 text-center">
                    <div class="w-20 h-20 mx-auto rounded-full bg-primary-600/15 border border-primary-600/30 flex items-center justify-center">
                      <ShieldCheckIcon class="w-10 h-10 text-primary-600 dark:text-primary-400" />
                    </div>
                    <div class="mt-4 text-base font-semibold text-text">Connected</div>
                    <div class="text-xs text-text-secondary">Pool · auto-failover active</div>
                  </div>
                  <div class="px-4 pb-5 grid grid-cols-2 gap-2">
                    <div v-for="p in protocols" :key="p.key" class="flex items-center gap-2 rounded-lg border border-border/60 bg-surface px-3 py-2">
                      <ProtocolLogo :name="p.key" size="md" />
                      <div class="text-xs font-semibold text-text">{{ p.label }}</div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Requirements + Install -->
    <section class="py-16 lg:py-20 bg-surface-secondary/30 border-y border-border/50">
      <div class="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="grid lg:grid-cols-2 gap-10">
          <div>
            <h2 class="text-2xl sm:text-3xl font-bold text-text mb-5">Requirements</h2>
            <ul class="space-y-3">
              <li v-for="r in data.requirements" :key="r" class="flex items-start gap-3 text-text-secondary">
                <CheckIcon class="w-5 h-5 text-emerald-500 shrink-0 mt-0.5" />
                <span>{{ r }}</span>
              </li>
            </ul>
          </div>
          <div>
            <h2 class="text-2xl sm:text-3xl font-bold text-text mb-5">Get connected</h2>
            <div class="space-y-4">
              <div v-for="(s, i) in data.steps" :key="s.t" class="relative rounded-2xl border border-border bg-surface p-5">
                <div class="absolute -top-3 -left-3 w-8 h-8 rounded-full bg-primary-600 text-white text-sm font-bold flex items-center justify-center shadow-lg shadow-primary-600/30">{{ i + 1 }}</div>
                <h3 class="font-semibold text-text mb-1">{{ s.t }}</h3>
                <p class="text-sm text-text-secondary leading-relaxed">{{ s.d }}</p>
              </div>
            </div>
          </div>
        </div>

        <!-- AmneziaWG per-variant callout + kill switch -->
        <div class="grid md:grid-cols-2 gap-6 mt-10">
          <div class="rounded-2xl border border-primary-500/30 bg-surface p-6 shadow-lg shadow-primary-500/5">
            <div class="w-12 h-12 rounded-xl bg-primary-500/10 flex items-center justify-center mb-4">
              <component :is="data.awg.icon" class="w-6 h-6 text-primary-500" />
            </div>
            <h3 class="text-lg font-semibold text-text mb-2">{{ data.awg.title }}</h3>
            <p class="text-sm text-text-secondary leading-relaxed">{{ data.awg.text }}</p>
          </div>
          <div class="rounded-2xl border border-border bg-surface p-6">
            <div class="w-12 h-12 rounded-xl bg-red-500/10 flex items-center justify-center mb-4">
              <ShieldCheckIcon class="w-6 h-6 text-red-500" />
            </div>
            <h3 class="text-lg font-semibold text-text mb-2">Hardcore Kill Switch</h3>
            <p class="text-sm text-text-secondary leading-relaxed">{{ data.killswitch }}</p>
          </div>
        </div>
      </div>
    </section>

    <!-- Shared features -->
    <section class="py-16 lg:py-24">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="text-center mb-16">
          <h2 class="text-3xl sm:text-4xl font-bold text-text mb-4">The same power-user features, on {{ data.name }}</h2>
          <p class="text-lg text-text-secondary max-w-2xl mx-auto">Everything from the Privycs client, native to your platform.</p>
        </div>
        <div class="grid md:grid-cols-2 lg:grid-cols-3 gap-6 lg:gap-8">
          <div v-for="f in features" :key="f.title" class="group rounded-2xl border border-border bg-surface p-6 hover:border-primary-500/30 hover:shadow-lg hover:shadow-primary-500/5 transition-all duration-300">
            <div :class="[f.bgColor, 'w-12 h-12 rounded-xl flex items-center justify-center mb-4']">
              <component :is="f.icon" :class="[f.color, 'w-6 h-6']" />
            </div>
            <h3 class="text-lg font-semibold text-text mb-2">{{ f.title }}</h3>
            <p class="text-sm text-text-secondary leading-relaxed">{{ f.description }}</p>
          </div>
        </div>
      </div>
    </section>

    <!-- Screenshots (variants that ship a gallery, e.g. Android) -->
    <section v-if="data.screenshots" class="py-16 lg:py-24 bg-surface-secondary/30 border-y border-border/50">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="text-center mb-14">
          <h2 class="text-3xl sm:text-4xl font-bold text-text mb-4">A look inside the {{ data.name }} app</h2>
          <p class="text-lg text-text-secondary max-w-2xl mx-auto">More screens land here as the public release approaches.</p>
        </div>
        <div class="grid sm:grid-cols-2 lg:grid-cols-3 gap-8 justify-items-center">
          <div v-for="s in data.screenshots" :key="s.key" class="w-full max-w-[300px]">
            <div class="rounded-[2rem] border border-border bg-surface p-2 shadow-2xl shadow-primary-900/10">
              <img :src="`/img/app/${s.key}_${isDark ? 'd' : 'l'}.png`" :alt="s.title" class="w-full rounded-[1.6rem] border border-border/60" loading="lazy" />
            </div>
            <div class="mt-4 text-center">
              <div class="font-semibold text-text">{{ s.title }}</div>
              <div class="text-sm text-text-secondary mt-1">{{ s.caption }}</div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Other variants + final CTA -->
    <section class="pb-20 pt-16 lg:pt-24">
      <div class="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="relative overflow-hidden rounded-3xl border border-border bg-surface p-10 sm:p-14 text-center">
          <div class="absolute inset-0 bg-gradient-to-br from-primary-600/10 via-transparent to-transparent pointer-events-none"></div>
          <div class="relative">
            <h2 class="text-3xl sm:text-4xl font-bold text-text mb-4">One client. Every VPN. Your rules.</h2>
            <p class="text-text-secondary max-w-2xl mx-auto mb-8 leading-relaxed">
              Keep your provider — or your own server. The client is in active development;
              the docs cover setup, protocols and every platform difference.
            </p>
            <div class="flex flex-col sm:flex-row items-center gap-4 justify-center mb-8">
              <router-link :to="data.docsLink" class="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 text-base font-semibold text-white bg-primary-600 hover:bg-primary-700 rounded-xl transition-all shadow-lg shadow-primary-600/20 hover:shadow-primary-600/30">
                Read the docs <ArrowRightIcon class="w-5 h-5" />
              </router-link>
              <router-link to="/app" class="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 text-base font-medium text-text border border-border hover:bg-surface-hover rounded-xl transition-colors">
                <ArrowLeftIcon class="w-5 h-5" /> All apps
              </router-link>
            </div>
            <p class="text-sm text-text-secondary mb-8">
              Open source —
              <a
                href="https://github.com/hoep/privycs-vpn"
                target="_blank"
                rel="noopener"
                class="inline-flex items-center gap-1 align-middle text-primary-600 dark:text-primary-400 font-medium hover:underline"
              >
                <IconGithub class="w-4 h-4" />
                view the source on GitHub
              </a>
            </p>
            <div class="flex flex-wrap items-center justify-center gap-3">
              <span class="text-sm text-text-secondary">Other builds:</span>
              <router-link v-for="o in others" :key="o.slug" :to="`/app/${o.slug}`" class="inline-flex items-center gap-1.5 px-4 py-2 text-sm font-medium text-text border border-border hover:bg-surface-hover hover:border-primary-500/30 rounded-lg transition-colors">
                <component :is="o.mobile ? DevicePhoneMobileIcon : ComputerDesktopIcon" class="w-4 h-4 text-primary-500" /> {{ o.name }}
              </router-link>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Footnote: Privycs gateway is optional (consistent with /app) -->
    <div class="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 pb-16">
      <p class="text-xs text-text-secondary text-center border-t border-border/50 pt-6">
        Run your own infrastructure? Privycs VPN optionally pairs with the self-hosted Privycs gateway
        for one-tap multi-config sync (Pro). Everything above works with any standards-compliant VPN
        config from any provider or server — the Privycs gateway is entirely optional.
      </p>
    </div>
  </div>
</template>

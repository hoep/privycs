<script setup>
import { SunIcon, MoonIcon } from '@heroicons/vue/24/outline'
import {
  ShieldCheckIcon,
  GlobeAltIcon,
  ServerIcon,
  LockClosedIcon,
  EyeSlashIcon,
  BoltIcon,
  ChartBarIcon,
  DevicePhoneMobileIcon,
  WifiIcon,
  CommandLineIcon,
  CheckIcon,
  XMarkIcon,
  ArrowRightIcon,
  ComputerDesktopIcon,
  CpuChipIcon,
  FingerPrintIcon,
  CloudIcon,
  ClockIcon,
  NewspaperIcon,
} from '@heroicons/vue/24/outline'

import { blogPosts } from '../docs-blog.js'

const props = defineProps({
  isDark: { type: Boolean, default: false }
})
const emit = defineEmits(['toggleTheme'])

function scrollTo(id) {
  const el = document.getElementById(id)
  if (el) el.scrollIntoView({ behavior: 'smooth' })
}

const features = [
  {
    icon: WifiIcon,
    title: 'Multi-Protocol VPN',
    description: 'Manage WireGuard, AmneziaWG, OpenVPN and IPSec/IKEv2 from one dashboard. AmneziaWG adds DPI-bypass obfuscation on top of WireGuard. Create interfaces, add peers, export client configs.',
    color: 'text-primary-500',
    bgColor: 'bg-primary-500/10',
  },
  {
    icon: EyeSlashIcon,
    title: 'Privacy Overlay Routing',
    description: 'Route client traffic through external VPN providers in isolated Linux network namespaces. Your clients connect to your gateway -- their real IP is never exposed.',
    color: 'text-purple-500',
    bgColor: 'bg-purple-500/10',
  },
  {
    icon: ShieldCheckIcon,
    title: 'Built-In Threat Detection',
    description: 'Deploy CrowdSec and Suricata IDS/IPS on any site with one click. Community blocklists, behavioral detection, signature-based intrusion prevention.',
    color: 'text-red-500',
    bgColor: 'bg-red-500/10',
  },
  {
    icon: FingerPrintIcon,
    title: 'Zero Trust Compliance',
    description: 'Device Posture Checks verify firewall, encryption, antivirus, and installed software. Non-compliant devices are warned, blocked, or quarantined automatically.',
    color: 'text-amber-500',
    bgColor: 'bg-amber-500/10',
  },
  {
    icon: ComputerDesktopIcon,
    title: 'Browser-Based Access',
    description: 'Expose internal resources via reverse proxy at service.yourdomain.com. Automatic Cloudflare DNS, wildcard TLS, cross-subdomain auth. No VPN client needed.',
    color: 'text-blue-500',
    bgColor: 'bg-blue-500/10',
  },
  {
    icon: GlobeAltIcon,
    title: 'Site-to-Site in Seconds',
    description: 'Connect any two sites with a WireGuard tunnel using the Quick Wizard. Select agents, choose networks, click deploy. Automatic key exchange and peer configuration.',
    color: 'text-emerald-500',
    bgColor: 'bg-emerald-500/10',
  },
  {
    icon: ChartBarIcon,
    title: 'Real-Time Monitoring',
    description: 'Dashboards for site health, VPN connections, bandwidth, latency, and security events. 4-tier data retention with 98% storage efficiency over 365 days.',
    color: 'text-cyan-500',
    bgColor: 'bg-cyan-500/10',
  },
  {
    icon: CpuChipIcon,
    title: 'Domain-Based Routing',
    description: 'Route traffic to different VPN exits based on destination domain. Geo-routing for streaming, banking, or compliance. DNS resolution refreshes every 60 seconds.',
    color: 'text-orange-500',
    bgColor: 'bg-orange-500/10',
  },
  {
    icon: DevicePhoneMobileIcon,
    title: 'Privycs Connect Client',
    description: 'Zero-touch VPN client with one-liner enrollment. NAT traversal (STUN/TURN/TCP), systemd service, automatic route preservation. Linux, macOS, Windows.',
    color: 'text-indigo-500',
    bgColor: 'bg-indigo-500/10',
  },
  {
    icon: ComputerDesktopIcon,
    title: 'Desktop VPN Client',
    description: 'Cross-platform GUI client for Windows, macOS, and Linux. Import .conf, .ovpn, .sswan configs. Switch protocols with one click. System tray, dark/light theme.',
    color: 'text-teal-500',
    bgColor: 'bg-teal-500/10',
  },
]

const competitors = [
  { feature: 'WireGuard', privycs: true, pangolin: true, defguard: true, netmaker: true, tailscale: true },
  { feature: 'AmneziaWG (DPI bypass)', privycs: true, pangolin: false, defguard: false, netmaker: false, tailscale: false },
  { feature: 'OpenVPN', privycs: true, pangolin: false, defguard: false, netmaker: false, tailscale: false },
  { feature: 'IPSec / IKEv2', privycs: true, pangolin: false, defguard: false, netmaker: false, tailscale: false },
  { feature: 'Multi-Hop Overlay', privycs: true, pangolin: false, defguard: false, netmaker: false, tailscale: false },
  { feature: 'CrowdSec + Suricata IDS', privycs: true, pangolin: false, defguard: false, netmaker: false, tailscale: false },
  { feature: 'LDAP / AD User Sync', privycs: true, pangolin: false, defguard: true, netmaker: false, tailscale: 'paid' },
  { feature: 'Device Posture Checks', privycs: true, pangolin: false, defguard: false, netmaker: false, tailscale: 'paid' },
  { feature: 'Traffic Flow Logging', privycs: true, pangolin: false, defguard: false, netmaker: false, tailscale: 'paid' },
  { feature: 'Browser-Based Access', privycs: true, pangolin: true, defguard: false, netmaker: false, tailscale: false },
  { feature: 'Domain-Based Routing', privycs: true, pangolin: false, defguard: false, netmaker: false, tailscale: false },
  { feature: 'Zero-Touch Connect Client', privycs: true, pangolin: false, defguard: false, netmaker: true, tailscale: true },
  { feature: 'Desktop GUI Client (Win/Mac/Linux)', privycs: true, pangolin: false, defguard: true, netmaker: false, tailscale: true },
  { feature: 'Subnet Calculator', privycs: true, pangolin: false, defguard: false, netmaker: false, tailscale: false },
  { feature: 'Remote Backup (SMB/NFS/SFTP)', privycs: true, pangolin: false, defguard: false, netmaker: false, tailscale: false },
  { feature: 'Fully Self-Hosted', privycs: true, pangolin: true, defguard: true, netmaker: true, tailscale: false },
  { feature: 'Prometheus Endpoint', privycs: true, pangolin: false, defguard: true, netmaker: true, tailscale: false },
]

const stats = [
  { value: '4', label: 'VPN Protocols' },
  { value: '1 min', label: 'Setup Time per Site' },
  { value: '100%', label: 'Self-Hosted' },
  { value: '0', label: 'Cloud Dependencies' },
]
</script>

<template>
  <div class="min-h-screen">
    <!-- Landing Nav -->
    <nav class="fixed top-0 left-0 right-0 z-50 bg-surface/80 backdrop-blur-md border-b border-border/50">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex items-center justify-between h-16">
          <div class="flex items-center gap-3">
            <img src="/privycs.png" alt="" width="36" height="36" decoding="async" class="w-9 h-9 rounded-lg" />
            <span class="font-bold text-xl text-text">Privycs</span>
          </div>
          <div class="flex items-center gap-2">
            <router-link to="/app" class="px-3 py-1.5 text-sm font-medium text-primary-700 dark:text-primary-400 hover:text-primary-700 dark:hover:text-primary-300 transition-colors">Apps</router-link>
            <a href="#features" @click.prevent="scrollTo('features')" class="hidden sm:inline-block px-3 py-1.5 text-sm text-text-secondary hover:text-text transition-colors">Features</a>
            <a href="#comparison" @click.prevent="scrollTo('comparison')" class="hidden sm:inline-block px-3 py-1.5 text-sm text-text-secondary hover:text-text transition-colors">Compare</a>
            <a href="#blog" @click.prevent="scrollTo('blog')" class="hidden sm:inline-block px-3 py-1.5 text-sm text-text-secondary hover:text-text transition-colors">Blog</a>
            <router-link
              to="/docs/overview"
              class="px-4 py-2 text-sm font-medium text-white bg-primary-700 hover:bg-primary-800 rounded-lg transition-colors"
            >
              Documentation
            </router-link>
            <button
              @click="emit('toggleTheme')"
              :aria-label="isDark ? 'Switch to light mode' : 'Switch to dark mode'"
              class="p-2 rounded-lg text-text-secondary hover:bg-surface-hover transition-colors"
            >
              <MoonIcon v-if="!isDark" class="w-5 h-5" />
              <SunIcon v-else class="w-5 h-5" />
            </button>
          </div>
        </div>
      </div>
    </nav>

    <!-- Hero Section -->
    <section class="pt-16">
      <div class="relative overflow-hidden">
        <!-- Background gradient (pointer-events-none so it doesn't block clicks) -->
        <div class="absolute inset-0 bg-gradient-to-b from-primary-950/20 via-transparent to-transparent dark:from-primary-950/40 pointer-events-none"></div>

        <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-16 pb-8 lg:pt-24 lg:pb-16">
          <div class="grid lg:grid-cols-2 gap-12 items-center">
            <!-- Left: Text -->
            <div class="text-center lg:text-left">
              <div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-primary-700/10 text-primary-700 dark:text-primary-400 text-sm font-medium mb-6">
                <LockClosedIcon class="w-4 h-4" />
                Self-Hosted. Open Source. Zero Cloud Dependencies.
              </div>
              <h1 class="text-4xl sm:text-5xl lg:text-6xl font-bold text-text leading-tight mb-6">
                Self-Hosted
                <span class="text-primary-700 dark:text-primary-400">Multi-Protocol VPN</span>
                Management Platform
              </h1>
              <p class="text-lg sm:text-xl text-text-secondary max-w-xl mx-auto lg:mx-0 mb-8 leading-relaxed">
                Run and manage WireGuard, AmneziaWG, OpenVPN and IPSec/IKEv2 across every site
                from a single gateway. Built-in CrowdSec and Suricata threat detection, multi-hop privacy overlay
                routing, device-posture compliance and browser-based access — fully self-hosted on
                your own infrastructure, with zero cloud dependencies.
              </p>
              <div class="flex flex-col sm:flex-row items-center gap-4 justify-center lg:justify-start">
                <router-link
                  to="/docs/getting-started"
                  class="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 text-base font-semibold text-white bg-primary-700 hover:bg-primary-800 rounded-xl transition-all shadow-lg shadow-primary-600/20 hover:shadow-primary-600/30"
                >
                  Get Started
                  <ArrowRightIcon class="w-5 h-5" />
                </router-link>
                <router-link
                  to="/docs/tech-architecture"
                  class="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 text-base font-medium text-text border border-border hover:bg-surface-hover rounded-xl transition-colors"
                >
                  <CommandLineIcon class="w-5 h-5" />
                  Technical Docs
                </router-link>
              </div>
            </div>

            <!-- Right: Hero Image -->
            <div class="relative">
              <div class="relative rounded-2xl overflow-hidden shadow-2xl shadow-primary-900/20 dark:shadow-primary-400/10 border border-border/50">
                <img
                  src="/privycs-2.webp"
                  alt="Privycs self-hosted multi-protocol VPN management platform dashboard"
                  width="1600"
                  height="1073"
                  fetchpriority="high"
                  decoding="async"
                  class="w-full h-auto"
                />
              </div>
              <!-- Decorative glow -->
              <div class="absolute -inset-4 bg-primary-500/5 dark:bg-primary-500/10 rounded-3xl blur-3xl -z-10"></div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Stats Bar -->
    <section class="border-y border-border bg-surface-secondary/50">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <div class="grid grid-cols-2 md:grid-cols-4 gap-8">
          <div v-for="stat in stats" :key="stat.label" class="text-center">
            <div class="text-3xl sm:text-4xl font-bold text-primary-700 dark:text-primary-400">{{ stat.value }}</div>
            <div class="text-sm text-text-secondary mt-1">{{ stat.label }}</div>
          </div>
        </div>
      </div>
    </section>

    <!-- Features Grid -->
    <section id="features" class="py-20 lg:py-28">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="text-center mb-16">
          <h2 class="text-3xl sm:text-4xl font-bold text-text mb-4">Multi-Protocol VPN Management, Security and Compliance</h2>
          <p class="text-lg text-text-secondary max-w-2xl mx-auto">
            One platform for multi-protocol VPN management, security monitoring, compliance enforcement, and network access control.
          </p>
        </div>

        <div class="grid md:grid-cols-2 lg:grid-cols-3 gap-6 lg:gap-8">
          <div
            v-for="feature in features"
            :key="feature.title"
            class="group rounded-2xl border border-border bg-surface p-6 hover:border-primary-500/30 hover:shadow-lg hover:shadow-primary-500/5 transition-all duration-300"
          >
            <div :class="[feature.bgColor, 'w-12 h-12 rounded-xl flex items-center justify-center mb-4']">
              <component :is="feature.icon" :class="[feature.color, 'w-6 h-6']" />
            </div>
            <h3 class="text-lg font-semibold text-text mb-2">{{ feature.title }}</h3>
            <p class="text-sm text-text-secondary leading-relaxed">{{ feature.description }}</p>
          </div>
        </div>
      </div>
    </section>

    <!-- Comparison Table -->
    <section id="comparison" class="py-20 lg:py-28 bg-surface-secondary/30">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="text-center mb-16">
          <h2 class="text-3xl sm:text-4xl font-bold text-text mb-4">How Privycs Compares to Other Self-Hosted VPN Platforms</h2>
          <p class="text-lg text-text-secondary max-w-2xl mx-auto">
            Feature comparison with leading VPN management platforms.
          </p>
        </div>

        <div class="overflow-x-auto rounded-2xl border border-border bg-surface shadow-sm">
          <table class="w-full text-sm">
            <thead>
              <tr class="border-b border-border bg-surface-secondary">
                <th class="text-left px-4 py-4 font-semibold text-text min-w-[180px]">Feature</th>
                <th class="px-4 py-4 text-center">
                  <div class="flex flex-col items-center gap-1.5">
                    <img src="/privycs.png" alt="" width="32" height="32" loading="lazy" decoding="async" class="w-8 h-8 rounded-lg" />
                    <span class="font-semibold text-primary-700 dark:text-primary-400 text-xs">Privycs</span>
                  </div>
                </th>
                <th class="px-4 py-4 text-center">
                  <div class="flex flex-col items-center gap-1.5">
                    <img src="/logos/pangolin-icon.png" alt="" width="32" height="32" loading="lazy" decoding="async" class="w-8 h-8 rounded-lg object-contain" />
                    <span class="font-medium text-text-secondary text-xs">Pangolin</span>
                  </div>
                </th>
                <th class="px-4 py-4 text-center">
                  <div class="flex flex-col items-center gap-1.5">
                    <img src="/logos/defguard-icon.png" alt="" width="32" height="32" loading="lazy" decoding="async" class="w-8 h-8 rounded-lg object-contain" />
                    <span class="font-medium text-text-secondary text-xs">Defguard</span>
                  </div>
                </th>
                <th class="px-4 py-4 text-center hidden md:table-cell">
                  <div class="flex flex-col items-center gap-1.5">
                    <img src="/logos/netmaker-icon.png" alt="" width="32" height="32" loading="lazy" decoding="async" class="w-8 h-8 rounded-lg object-contain" />
                    <span class="font-medium text-text-secondary text-xs">Netmaker</span>
                  </div>
                </th>
                <th class="px-4 py-4 text-center hidden md:table-cell">
                  <div class="flex flex-col items-center gap-1.5">
                    <img src="/logos/tailscale-icon.png" alt="" width="32" height="32" loading="lazy" decoding="async" class="w-8 h-8 rounded-lg object-contain" />
                    <span class="font-medium text-text-secondary text-xs">Tailscale</span>
                  </div>
                </th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="(row, idx) in competitors"
                :key="row.feature"
                :class="idx % 2 === 0 ? '' : 'bg-surface-secondary/50'"
                class="border-b border-border/50 last:border-0"
              >
                <td class="px-4 py-3 font-medium text-text">{{ row.feature }}</td>
                <td class="px-4 py-3 text-center">
                  <CheckIcon class="w-5 h-5 text-emerald-500 mx-auto" />
                </td>
                <td class="px-4 py-3 text-center">
                  <CheckIcon v-if="row.pangolin === true" class="w-5 h-5 text-emerald-500/60 mx-auto" />
                  <XMarkIcon v-else class="w-5 h-5 text-text-secondary/40 mx-auto" />
                </td>
                <td class="px-4 py-3 text-center">
                  <CheckIcon v-if="row.defguard === true" class="w-5 h-5 text-emerald-500/60 mx-auto" />
                  <XMarkIcon v-else class="w-5 h-5 text-text-secondary/40 mx-auto" />
                </td>
                <td class="px-4 py-3 text-center hidden md:table-cell">
                  <CheckIcon v-if="row.netmaker === true" class="w-5 h-5 text-emerald-500/60 mx-auto" />
                  <XMarkIcon v-else class="w-5 h-5 text-text-secondary/40 mx-auto" />
                </td>
                <td class="px-4 py-3 text-center hidden md:table-cell">
                  <CheckIcon v-if="row.tailscale === true" class="w-5 h-5 text-emerald-500/60 mx-auto" />
                  <span v-else-if="row.tailscale === 'paid'" class="text-xs text-amber-700 dark:text-amber-500 font-medium">Paid</span>
                  <XMarkIcon v-else class="w-5 h-5 text-text-secondary/40 mx-auto" />
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <p class="text-center text-xs text-text-secondary mt-4">
          See the full
          <router-link to="/docs/competitive-analysis" class="text-primary-700 dark:text-primary-400 underline">competitive analysis</router-link>
          for detailed comparisons.
        </p>
      </div>
    </section>

    <!-- Architecture Overview -->
    <section class="py-20 lg:py-28">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="text-center mb-16">
          <h2 class="text-3xl sm:text-4xl font-bold text-text mb-4">Gateway-and-Agent Architecture</h2>
          <p class="text-lg text-text-secondary max-w-2xl mx-auto">
            A central gateway manages distributed agents on your VPN sites via encrypted WebSocket.
          </p>
        </div>

        <div class="grid md:grid-cols-3 gap-8">
          <!-- Gateway -->
          <div class="text-center p-8 rounded-2xl border border-border bg-surface">
            <div class="w-16 h-16 rounded-2xl bg-primary-500/10 flex items-center justify-center mx-auto mb-5">
              <ServerIcon class="w-8 h-8 text-primary-500" />
            </div>
            <h3 class="text-xl font-semibold text-text mb-3">Gateway</h3>
            <p class="text-sm text-text-secondary leading-relaxed">
              Central management server. Web UI, REST API, WebSocket hub, PostgreSQL database. Everything configurable from your browser.
            </p>
          </div>

          <!-- Connection -->
          <div class="text-center p-8 rounded-2xl border border-border bg-surface">
            <div class="w-16 h-16 rounded-2xl bg-emerald-500/10 flex items-center justify-center mx-auto mb-5">
              <BoltIcon class="w-8 h-8 text-emerald-500" />
            </div>
            <h3 class="text-xl font-semibold text-text mb-3">TLS WebSocket</h3>
            <p class="text-sm text-text-secondary leading-relaxed">
              Persistent encrypted connections between gateway and agents. Config pushes down, metrics and events flow up. Auto-reconnect on failure.
            </p>
          </div>

          <!-- Agents -->
          <div class="text-center p-8 rounded-2xl border border-border bg-surface">
            <div class="w-16 h-16 rounded-2xl bg-blue-500/10 flex items-center justify-center mx-auto mb-5">
              <CloudIcon class="w-8 h-8 text-blue-500" />
            </div>
            <h3 class="text-xl font-semibold text-text mb-3">Agents</h3>
            <p class="text-sm text-text-secondary leading-relaxed">
              Lightweight Go binaries on each VPN site. Manage WireGuard, AmneziaWG, OpenVPN, IPSec, iptables, CoreDNS, CrowdSec, and Suricata locally.
            </p>
          </div>
        </div>
      </div>
    </section>

    <!-- Why Self-Host (indexable prose + internal links) -->
    <section class="py-20 lg:py-28">
      <div class="max-w-3xl mx-auto px-4 sm:px-6 lg:px-8">
        <h2 class="text-3xl sm:text-4xl font-bold text-text mb-6">Why Self-Host Your VPN Management Platform</h2>
        <div class="space-y-5 text-text-secondary leading-relaxed">
          <p>
            Privycs is a self-hosted VPN management platform: a central gateway plus lightweight
            agents that run on each of your sites. From one dashboard you create and operate
            <router-link to="/docs/vpn-wireguard" class="text-primary-700 dark:text-primary-400 underline">WireGuard</router-link>
            (including AmneziaWG traffic obfuscation),
            <router-link to="/docs/vpn-openvpn" class="text-primary-700 dark:text-primary-400 underline">OpenVPN</router-link>
            and
            <router-link to="/docs/vpn-ipsec" class="text-primary-700 dark:text-primary-400 underline">IPSec/IKEv2</router-link>
            interfaces side by side, add peers and clients, and push configuration to every site
            over an encrypted WebSocket — no SaaS subscription, no vendor lock-in, and no traffic
            or metadata leaving your own infrastructure.
          </p>
          <p>
            Beyond the tunnels, the platform layers in what a real multi-site deployment needs:
            multi-hop
            <router-link to="/docs/overlay-privacy" class="text-primary-700 dark:text-primary-400 underline">privacy overlay routing</router-link>
            through external providers in isolated Linux network namespaces, one-click
            <router-link to="/docs/security-deployment" class="text-primary-700 dark:text-primary-400 underline">CrowdSec and Suricata threat detection</router-link>,
            device-posture compliance, domain-based and geo routing, site-to-site tunnels, and
            <router-link to="/docs/web-access" class="text-primary-700 dark:text-primary-400 underline">browser-based access</router-link>
            to internal resources without any VPN client at all.
          </p>
          <p>
            For endpoints, Privycs also ships companion
            <router-link to="/app" class="text-primary-700 dark:text-primary-400 underline">VPN client apps</router-link>
            for Android, Windows, macOS and Linux that pair with the platform — and because the
            gateway speaks standard WireGuard, OpenVPN and IPSec, any standards-compliant client
            works too. The management platform and the client apps are separate products: this
            page is the self-hosted server platform.
          </p>
        </div>
      </div>
    </section>

    <!-- Blog Section -->
    <section id="blog" class="py-20 lg:py-28 bg-surface-secondary/30">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="text-center mb-16">
          <h2 class="text-3xl sm:text-4xl font-bold text-text mb-4">VPN Engineering from the Privycs Blog</h2>
          <p class="text-lg text-text-secondary max-w-2xl mx-auto">
            Deep dives into Privycs features, architecture decisions, and best practices.
          </p>
        </div>

        <div class="grid md:grid-cols-2 lg:grid-cols-3 gap-8">
          <router-link
            v-for="post in blogPosts.slice(0, 6)"
            :key="post.slug"
            :to="'/blog/' + post.slug"
            class="group rounded-2xl border border-border bg-surface overflow-hidden hover:border-primary-500/30 hover:shadow-lg hover:shadow-primary-500/5 transition-all duration-300"
          >
            <div class="p-6">
              <div class="flex items-center gap-3 mb-4">
                <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-primary-700/10 text-primary-700 dark:text-primary-400">
                  {{ post.category }}
                </span>
                <span class="text-xs text-text-secondary flex items-center gap-1">
                  <ClockIcon class="w-3 h-3" />
                  {{ post.readTime }}
                </span>
              </div>
              <h3 class="text-lg font-semibold text-text mb-3 group-hover:text-primary-700 dark:group-hover:text-primary-400 transition-colors line-clamp-2">
                {{ post.title }}
              </h3>
              <p class="text-sm text-text-secondary leading-relaxed line-clamp-3">
                {{ post.excerpt }}
              </p>
              <div class="mt-4 flex items-center gap-1 text-sm font-medium text-primary-700 dark:text-primary-400">
                Read more
                <ArrowRightIcon class="w-4 h-4 group-hover:translate-x-1 transition-transform" />
              </div>
            </div>
          </router-link>
        </div>

        <div v-if="blogPosts.length > 6" class="text-center mt-10">
          <router-link
            to="/blog"
            class="inline-flex items-center gap-2 px-6 py-3 text-sm font-medium text-text border border-border hover:bg-surface-hover rounded-xl transition-colors"
          >
            <NewspaperIcon class="w-5 h-5" />
            View all {{ blogPosts.length }} articles
          </router-link>
        </div>
      </div>
    </section>

    <!-- CTA Section -->
    <section class="py-20 lg:py-28 bg-gradient-to-b from-primary-950/10 to-primary-950/30 dark:from-primary-950/30 dark:to-primary-950/50">
      <div class="max-w-3xl mx-auto px-4 sm:px-6 lg:px-8 text-center">
        <h2 class="text-3xl sm:text-4xl font-bold text-text mb-6">Deploy Your Self-Hosted VPN Platform</h2>
        <p class="text-lg text-text-secondary mb-10 max-w-xl mx-auto">
          Explore the documentation to set up your first site, configure VPN interfaces, and deploy security monitoring.
        </p>
        <div class="flex flex-col sm:flex-row items-center justify-center gap-4">
          <router-link
            to="/docs/overview"
            class="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-8 py-4 text-lg font-semibold text-white bg-primary-700 hover:bg-primary-800 rounded-xl transition-all shadow-lg shadow-primary-600/25"
          >
            Read the Admin Guide
            <ArrowRightIcon class="w-5 h-5" />
          </router-link>
          <router-link
            to="/docs/tech-architecture"
            class="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-8 py-4 text-lg font-medium text-text border border-border hover:bg-surface-hover rounded-xl transition-colors"
          >
            <CodeBracketIcon class="w-5 h-5" />
            Technical Reference
          </router-link>
          <router-link
            to="/docs/api-authentication"
            class="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-8 py-4 text-lg font-medium text-text border border-border hover:bg-surface-hover rounded-xl transition-colors"
          >
            <CommandLineIcon class="w-5 h-5" />
            API Reference
          </router-link>
        </div>
      </div>
    </section>

    <!-- Footer -->
    <footer class="border-t border-border bg-surface py-8">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex flex-col sm:flex-row items-center justify-between gap-4">
          <div class="flex items-center gap-2">
            <img src="/privycs.png" alt="" width="24" height="24" loading="lazy" decoding="async" class="w-6 h-6 rounded" />
            <span class="text-sm text-text-secondary">Privycs eU -- Secure. Private. Simple.</span>
          </div>
          <div class="flex items-center gap-6 text-sm text-text-secondary">
            <router-link to="/docs/overview" class="hover:text-primary-700 transition-colors">Admin Guide</router-link>
            <router-link to="/docs/tech-architecture" class="hover:text-primary-700 transition-colors">Tech Docs</router-link>
            <router-link to="/docs/api-authentication" class="hover:text-primary-700 transition-colors">API Reference</router-link>
            <router-link to="/docs/competitive-analysis" class="hover:text-primary-700 transition-colors">Compare</router-link>
          </div>
        </div>
        <div class="flex items-center justify-center gap-6 mt-4 pt-4 border-t border-border text-xs text-text-secondary">
          <router-link to="/docs/legal-notice" class="hover:text-primary-700 transition-colors">Legal Notice</router-link>
          <router-link to="/docs/privacy" class="hover:text-primary-700 transition-colors">Privacy Policy</router-link>
          <span>&copy; {{ new Date().getFullYear() }} Privycs eU</span>
        </div>
      </div>
    </footer>
  </div>
</template>

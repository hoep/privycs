<script setup>
import { computed } from 'vue'
import ProtocolLogo from '../components/ProtocolLogo.vue'
import IconGithub from '../components/IconGithub.vue'
import { SunIcon, MoonIcon } from '@heroicons/vue/24/outline'
import MobileNavMenu from '../components/MobileNavMenu.vue'
import {
  ShieldCheckIcon,
  WifiIcon,
  BoltIcon,
  RectangleStackIcon,
  AdjustmentsHorizontalIcon,
  EyeSlashIcon,
  ArrowPathIcon,
  DevicePhoneMobileIcon,
  ComputerDesktopIcon,
  ArrowRightIcon,
  BookOpenIcon,
  QrCodeIcon,
  ArrowDownTrayIcon,
  CheckIcon,
  Squares2X2Icon,
  GlobeAltIcon,
  LockClosedIcon,
} from '@heroicons/vue/24/outline'

defineProps({
  isDark: { type: Boolean, default: false },
})
const emit = defineEmits(['toggleTheme'])

function scrollTo(id) {
  const el = document.getElementById(id)
  if (el) el.scrollIntoView({ behavior: 'smooth' })
}

const trust = ['4 protocols, 1 app', 'Any provider or server', 'No accounts', 'No tracking', 'No ads']

const protocols = [
  { key: 'amneziawg', name: 'AmneziaWG', tag: 'DPI-resistant' },
  { key: 'wireguard', name: 'WireGuard', tag: 'Fast & modern' },
  { key: 'openvpn', name: 'OpenVPN', tag: 'Battle-tested' },
  { key: 'ipsec', name: 'IPSec / IKEv2', tag: 'Native & mobile' },
]

// Unique, app-level superpowers first — these are the reason to use
// Privycs over any provider's own single-protocol app.
const features = [
  { icon: Squares2X2Icon, title: '4 Protocols in One App', description: 'AmneziaWG, WireGuard, OpenVPN and IPSec/IKEv2 side by side — even multiple configs of the same protocol on one connection. No more juggling four separate apps.', color: 'text-primary-500', bgColor: 'bg-primary-500/10' },
  { icon: RectangleStackIcon, title: 'VPN Pools', description: 'Group many endpoints into a pool with round-robin rotation, pre-warm and policies. Spread usage, rotate identities, survive a dead node automatically.', color: 'text-purple-500', bgColor: 'bg-purple-500/10' },
  { icon: AdjustmentsHorizontalIcon, title: 'Fine-Grained On-Demand', description: 'Per-SSID and per-BSSID rules, network-type triggers, trusted-network exceptions, per-rule target connection or pool. Connect or disconnect exactly when you want.', color: 'text-amber-500', bgColor: 'bg-amber-500/10' },
  { icon: ArrowPathIcon, title: 'Automatic Failover', description: 'A protocol or endpoint goes unhealthy? Privycs fails over to the next one on its own — DPI-blocked WireGuard falls back to AmneziaWG without you touching anything.', color: 'text-emerald-500', bgColor: 'bg-emerald-500/10' },
  { icon: ShieldCheckIcon, title: 'Kill Switch', description: 'All traffic blocked the instant the tunnel drops — no silent leaks while reconnecting or failing over.', color: 'text-red-500', bgColor: 'bg-red-500/10' },
  { icon: EyeSlashIcon, title: 'Privacy by Design', description: 'No analytics, no telemetry, no accounts, no ads. Configs and keys stay in the app’s private on-device storage. The app never phones home.', color: 'text-sky-500', bgColor: 'bg-sky-500/10' },
]

const steps = [
  { icon: ArrowDownTrayIcon, title: 'Import any config', text: 'Scan a QR code, open a .conf / .ovpn / .sswan / .mobileconfig, or paste a token — from any commercial provider or your own server.' },
  { icon: AdjustmentsHorizontalIcon, title: 'Add your automation', text: 'Pools, on-demand rules, kill switch, failover order — configure once.' },
  { icon: BoltIcon, title: 'Connect & forget', text: 'It connects, switches and recovers on its own. You just use your phone.' },
]

// Android screenshots moved to the per-variant page (/app/android);
// the hub stays platform-neutral.

// Platform picker. Desktop OSes deep-link to their dedicated
// subpage; Android points at its docs (closed testing — no separate
// app subpage yet); iOS is planned (no link).
const platforms = [
  { icon: DevicePhoneMobileIcon, name: 'Android', status: 'Closed testing', to: '/app/android' },
  { icon: ComputerDesktopIcon, name: 'Windows', status: 'Windows 10 / 11', to: '/app/windows' },
  { icon: ComputerDesktopIcon, name: 'macOS', status: '10.13+ · Apple Silicon & Intel', to: '/app/macos' },
  { icon: ComputerDesktopIcon, name: 'Linux', status: 'GTK · system tray', to: '/app/linux' },
  { icon: DevicePhoneMobileIcon, name: 'iOS', status: 'Planned', to: null },
]
// Split so the template uses two plain v-for loops (no
// <template v-for> + v-if/v-else, which trips Vue's SSR
// "Passing props on template" path under vite-ssg).
const linkedPlatforms = computed(() => platforms.filter((p) => p.to))
const soonPlatforms = computed(() => platforms.filter((p) => !p.to))
</script>

<template>
  <div class="min-h-screen">
    <!-- Nav -->
    <nav class="fixed top-0 left-0 right-0 z-50 bg-surface/80 backdrop-blur-md border-b border-border/50">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex items-center justify-between h-16">
          <router-link to="/" class="flex items-center gap-3">
            <img src="/privycs.png" alt="Privycs" class="w-9 h-9 rounded-lg" />
            <span class="font-bold text-xl text-text">Privycs <span class="text-text-secondary font-medium">VPN</span></span>
          </router-link>
          <div class="flex items-center gap-2">
            <a href="#features" @click.prevent="scrollTo('features')" class="hidden sm:inline-block px-3 py-1.5 text-sm text-text-secondary hover:text-text transition-colors">Features</a>
            <a href="#how" @click.prevent="scrollTo('how')" class="hidden sm:inline-block px-3 py-1.5 text-sm text-text-secondary hover:text-text transition-colors">How it works</a>
            <a href="#platforms" @click.prevent="scrollTo('platforms')" class="hidden sm:inline-block px-3 py-1.5 text-sm text-text-secondary hover:text-text transition-colors">Get the app</a>
            <router-link to="/app/pricing" class="hidden sm:inline-block px-3 py-1.5 text-sm text-text-secondary hover:text-text transition-colors">Pricing</router-link>
            <router-link to="/" class="hidden sm:inline-block px-4 py-2 text-sm font-medium text-text border border-border hover:bg-surface-hover rounded-lg transition-colors">Server</router-link>
            <!-- Mobile drawer with the items hidden on small screens. -->
            <MobileNavMenu>
              <a href="#features" @click.prevent="scrollTo('features')" class="px-3 py-3 text-base text-text-secondary hover:bg-surface-hover rounded-lg transition-colors">Features</a>
              <a href="#how" @click.prevent="scrollTo('how')" class="px-3 py-3 text-base text-text-secondary hover:bg-surface-hover rounded-lg transition-colors">How it works</a>
              <a href="#platforms" @click.prevent="scrollTo('platforms')" class="px-3 py-3 text-base text-text-secondary hover:bg-surface-hover rounded-lg transition-colors">Get the app</a>
              <router-link to="/app/pricing" class="px-3 py-3 text-base text-text-secondary hover:bg-surface-hover rounded-lg transition-colors">Pricing</router-link>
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
              <div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-primary-600/10 text-primary-600 dark:text-primary-400 text-sm font-medium mb-6">
                <GlobeAltIcon class="w-4 h-4" />
                One app for every VPN you already use
              </div>
              <h1 class="text-4xl sm:text-5xl lg:text-6xl font-bold text-text leading-tight mb-6">
                Every protocol.<br />
                <span class="text-primary-600 dark:text-primary-400">Every server. One client.</span>
              </h1>
              <p class="text-lg sm:text-xl text-text-secondary max-w-xl mx-auto lg:mx-0 mb-8 leading-relaxed">
                Bring a config from <span class="text-text font-medium">any</span> commercial provider
                or your own server — WireGuard, AmneziaWG, OpenVPN or IPSec — into a single app, and
                unlock power-user features no provider app gives you: VPN pools, fine-grained
                on-demand automation and automatic failover.
              </p>
              <div class="flex flex-col sm:flex-row items-center gap-4 justify-center lg:justify-start">
                <a href="#platforms" @click.prevent="scrollTo('platforms')" class="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 text-base font-semibold text-white bg-primary-600 hover:bg-primary-700 rounded-xl transition-all shadow-lg shadow-primary-600/20 hover:shadow-primary-600/30">
                  <ArrowDownTrayIcon class="w-5 h-5" /> Get the app
                </a>
                <a href="#features" @click.prevent="scrollTo('features')" class="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 text-base font-medium text-text border border-border hover:bg-surface-hover rounded-xl transition-colors">
                  <BoltIcon class="w-5 h-5" /> See what it does
                </a>
              </div>
              <div class="mt-6 flex flex-wrap gap-x-5 gap-y-2 justify-center lg:justify-start">
                <span v-for="t in trust" :key="t" class="inline-flex items-center gap-1.5 text-sm text-text-secondary">
                  <CheckIcon class="w-4 h-4 text-emerald-500" /> {{ t }}
                </span>
              </div>
            </div>

            <!-- Theme-aware device visual (neutral — no real screenshots / no infra) -->
            <div class="relative">
              <div class="absolute -inset-6 bg-gradient-to-tr from-primary-600/20 to-transparent blur-2xl rounded-full pointer-events-none"></div>
              <div class="relative mx-auto w-[260px] sm:w-[300px] rounded-[2.2rem] border border-border bg-surface shadow-2xl shadow-primary-900/10 p-3">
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
                    <div v-for="p in protocols" :key="p.name" class="flex items-center gap-2 rounded-lg border border-border/60 bg-surface px-3 py-2">
                      <ProtocolLogo :name="p.key" size="md" />
                      <div>
                        <div class="text-xs font-semibold text-text">{{ p.name }}</div>
                        <div class="text-[10px] text-text-secondary">{{ p.tag }}</div>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Works with anything -->
    <section class="py-16 lg:py-20 bg-surface-secondary/30 border-y border-border/50">
      <div class="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 text-center">
        <h2 class="text-3xl sm:text-4xl font-bold text-text mb-3">Works with the VPN you already have</h2>
        <p class="text-lg text-text-secondary max-w-2xl mx-auto mb-10">
          Privycs doesn’t sell you servers. It takes the config you already have — from a commercial
          provider, your company, or a box you run yourself — and makes it dramatically more capable.
          Standards-compliant <code class="text-sm">.conf</code>, <code class="text-sm">.ovpn</code>,
          <code class="text-sm">.sswan</code> and <code class="text-sm">.mobileconfig</code> just work.
        </p>
        <div class="grid sm:grid-cols-3 gap-4 text-left">
          <div class="rounded-2xl border border-border bg-surface p-6">
            <GlobeAltIcon class="w-7 h-7 text-primary-500 mb-3" />
            <h3 class="font-semibold text-text mb-1">Commercial providers</h3>
            <p class="text-sm text-text-secondary">Any WireGuard / OpenVPN / IKEv2 provider config — import and run it with Privycs’ automation on top.</p>
          </div>
          <div class="rounded-2xl border border-border bg-surface p-6">
            <ComputerDesktopIcon class="w-7 h-7 text-primary-500 mb-3" />
            <h3 class="font-semibold text-text mb-1">Your own server</h3>
            <p class="text-sm text-text-secondary">Self-hosted WireGuard, strongSwan or OpenVPN box, or a corporate IKEv2 endpoint — fully supported.</p>
          </div>
          <div class="rounded-2xl border border-border bg-surface p-6">
            <QrCodeIcon class="w-7 h-7 text-primary-500 mb-3" />
            <h3 class="font-semibold text-text mb-1">Effortless import</h3>
            <p class="text-sm text-text-secondary">QR scan, file open, or token. No account, no sign-up, nothing to register.</p>
          </div>
        </div>
      </div>
    </section>

    <!-- Differentiator -->
    <section class="py-16 lg:py-20">
      <div class="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="text-center mb-12">
          <h2 class="text-3xl sm:text-4xl font-bold text-text mb-3">Why not just the provider’s own app?</h2>
        </div>
        <div class="grid md:grid-cols-2 gap-6">
          <div class="rounded-2xl border border-border bg-surface p-7">
            <h3 class="text-lg font-semibold text-text mb-3">A typical provider app</h3>
            <ul class="space-y-2 text-sm text-text-secondary">
              <li>One protocol, one vendor, their network only</li>
              <li>Basic or no on-demand automation</li>
              <li>No multi-endpoint pools or rotation</li>
              <li>Accounts, analytics, sometimes ads</li>
            </ul>
          </div>
          <div class="rounded-2xl border border-primary-500/30 bg-surface p-7 shadow-lg shadow-primary-500/5">
            <h3 class="text-lg font-semibold text-text mb-3">Privycs VPN</h3>
            <ul class="space-y-2 text-sm text-text-secondary">
              <li><span class="text-text font-medium">All 4 protocols</span> + multi-config, any provider or server</li>
              <li>Fine-grained per-SSID / per-network on-demand rules</li>
              <li>VPN pools with rotation, pre-warm and auto-failover</li>
              <li>No accounts, no tracking, no ads — data stays on device</li>
            </ul>
          </div>
        </div>
      </div>
    </section>

    <!-- Protocols -->
    <section class="py-16 lg:py-20 bg-surface-secondary/30 border-y border-border/50">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 text-center">
        <h2 class="text-3xl sm:text-4xl font-bold text-text mb-3">Every protocol that matters — in one app</h2>
        <p class="text-lg text-text-secondary max-w-2xl mx-auto mb-12">
          Mix and match per connection. On a restrictive network, fail over to a DPI-resistant tunnel automatically.
        </p>
        <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
          <div v-for="p in protocols" :key="p.name" class="flex flex-col items-center rounded-2xl border border-border bg-surface p-6 hover:border-primary-500/30 hover:shadow-lg hover:shadow-primary-500/5 transition-all">
            <ProtocolLogo :name="p.key" size="3xl" />
            <div class="text-xl font-bold text-text mt-4">{{ p.name }}</div>
            <div class="text-sm text-primary-600 dark:text-primary-400 mt-1">{{ p.tag }}</div>
          </div>
        </div>
      </div>
    </section>

    <!-- Features -->
    <section id="features" class="py-16 lg:py-24">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="text-center mb-16">
          <h2 class="text-3xl sm:text-4xl font-bold text-text mb-4">The features no provider app gives you</h2>
          <p class="text-lg text-text-secondary max-w-2xl mx-auto">Power-user automation on top of whatever VPN you already use.</p>
        </div>
        <div class="grid md:grid-cols-2 lg:grid-cols-3 gap-6 lg:gap-8">
          <div v-for="feature in features" :key="feature.title" class="group rounded-2xl border border-border bg-surface p-6 hover:border-primary-500/30 hover:shadow-lg hover:shadow-primary-500/5 transition-all duration-300">
            <div :class="[feature.bgColor, 'w-12 h-12 rounded-xl flex items-center justify-center mb-4']">
              <component :is="feature.icon" :class="[feature.color, 'w-6 h-6']" />
            </div>
            <h3 class="text-lg font-semibold text-text mb-2">{{ feature.title }}</h3>
            <p class="text-sm text-text-secondary leading-relaxed">{{ feature.description }}</p>
          </div>
        </div>
      </div>
    </section>

    <!-- How it works -->
    <section id="how" class="py-16 lg:py-24 bg-surface-secondary/30 border-y border-border/50">
      <div class="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="text-center mb-16">
          <h2 class="text-3xl sm:text-4xl font-bold text-text mb-4">Up and running in three steps</h2>
        </div>
        <div class="grid md:grid-cols-3 gap-6 lg:gap-8">
          <div v-for="(s, i) in steps" :key="s.title" class="relative rounded-2xl border border-border bg-surface p-7">
            <div class="absolute -top-3 -left-3 w-8 h-8 rounded-full bg-primary-600 text-white text-sm font-bold flex items-center justify-center shadow-lg shadow-primary-600/30">{{ i + 1 }}</div>
            <div class="w-11 h-11 rounded-xl bg-primary-500/10 flex items-center justify-center mb-4">
              <component :is="s.icon" class="w-6 h-6 text-primary-500" />
            </div>
            <h3 class="text-lg font-semibold text-text mb-2">{{ s.title }}</h3>
            <p class="text-sm text-text-secondary leading-relaxed">{{ s.text }}</p>
          </div>
        </div>
      </div>
    </section>

    <!-- Platform picker -->
    <section id="platforms" class="py-16 lg:py-20">
      <div class="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="text-center mb-12">
          <h2 class="text-3xl sm:text-4xl font-bold text-text mb-3">Get Privycs VPN</h2>
          <p class="text-lg text-text-secondary max-w-2xl mx-auto">Pick your platform — same app, same features, native everywhere.</p>
        </div>
        <div class="grid sm:grid-cols-2 lg:grid-cols-3 gap-4">
          <router-link
            v-for="p in linkedPlatforms"
            :key="p.name"
            :to="p.to"
            class="group flex items-center gap-4 rounded-2xl border border-border bg-surface p-5 hover:border-primary-500/30 hover:shadow-lg hover:shadow-primary-500/5 transition-all"
          >
            <div class="w-12 h-12 rounded-xl bg-primary-500/10 flex items-center justify-center shrink-0">
              <component :is="p.icon" class="w-6 h-6 text-primary-500" />
            </div>
            <div class="flex-1 min-w-0">
              <div class="font-semibold text-text">{{ p.name }}</div>
              <div class="text-sm text-text-secondary">{{ p.status }}</div>
            </div>
            <ArrowRightIcon class="w-5 h-5 text-text-secondary group-hover:text-primary-500 group-hover:translate-x-0.5 transition-all shrink-0" />
          </router-link>
          <div
            v-for="p in soonPlatforms"
            :key="p.name"
            class="flex items-center gap-4 rounded-2xl border border-border bg-surface p-5 opacity-60"
          >
            <div class="w-12 h-12 rounded-xl bg-surface-secondary/60 flex items-center justify-center shrink-0">
              <component :is="p.icon" class="w-6 h-6 text-text-secondary" />
            </div>
            <div class="flex-1 min-w-0">
              <div class="font-semibold text-text">{{ p.name }}</div>
              <div class="text-sm text-text-secondary">{{ p.status }}</div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Final CTA -->
    <section class="pb-20">
      <div class="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="relative overflow-hidden rounded-3xl border border-border bg-surface p-10 sm:p-14 text-center">
          <div class="absolute inset-0 bg-gradient-to-br from-primary-600/10 via-transparent to-transparent pointer-events-none"></div>
          <div class="relative">
            <h2 class="text-3xl sm:text-4xl font-bold text-text mb-4">One client. Every VPN. Your rules.</h2>
            <p class="text-text-secondary max-w-2xl mx-auto mb-8 leading-relaxed">
              Keep your provider — or your own server. Get the protocols, pools, on-demand
              automation and failover that turn it into something far more powerful. No accounts,
              no tracking, no ads — on every platform.
            </p>
            <div class="flex flex-col sm:flex-row items-center gap-4 justify-center">
              <a href="#platforms" @click.prevent="scrollTo('platforms')" class="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 text-base font-semibold text-white bg-primary-600 hover:bg-primary-700 rounded-xl transition-all shadow-lg shadow-primary-600/20 hover:shadow-primary-600/30">
                Choose your platform <ArrowRightIcon class="w-5 h-5" />
              </a>
              <a href="#features" @click.prevent="scrollTo('features')" class="w-full sm:w-auto inline-flex items-center justify-center gap-2 px-6 py-3 text-base font-medium text-text border border-border hover:bg-surface-hover rounded-xl transition-colors">
                <BoltIcon class="w-5 h-5" /> See what it does
              </a>
            </div>
            <p class="mt-6 text-sm text-text-secondary">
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
          </div>
        </div>
      </div>
    </section>

    <!-- Footnote: Privycs own gateway is just one option -->
    <div class="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 pb-16">
      <p class="text-xs text-text-secondary text-center border-t border-border/50 pt-6">
        Run your own infrastructure? Privycs VPN optionally pairs with the self-hosted Privycs gateway
        for one-tap multi-config sync (Pro). Everything above works with any standards-compliant VPN
        config from any provider or server — the Privycs gateway is entirely optional.
      </p>
    </div>
  </div>
</template>

<template>
  <main class="min-h-screen bg-bg text-text">
    <!-- Nav (mirrors AppPage so /app and /app/pricing share the same
         top bar — same items, only "Pricing" is the active state).
         Features/How/Get-the-app link back to /app since /pricing has
         no such sections in-page. -->
    <nav class="fixed top-0 left-0 right-0 z-50 bg-surface/80 backdrop-blur-md border-b border-border/50">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex items-center justify-between h-16">
          <router-link to="/" class="flex items-center gap-3">
            <img src="/privycs.png" alt="Privycs" class="w-9 h-9 rounded-lg" />
            <span class="font-bold text-xl text-text">Privycs <span class="text-text-secondary font-medium">VPN</span></span>
          </router-link>
          <div class="flex items-center gap-2">
            <router-link to="/app#features" class="hidden sm:inline-block px-3 py-1.5 text-sm text-text-secondary hover:text-text transition-colors">Features</router-link>
            <router-link to="/app#how" class="hidden sm:inline-block px-3 py-1.5 text-sm text-text-secondary hover:text-text transition-colors">How it works</router-link>
            <router-link to="/app#platforms" class="hidden sm:inline-block px-3 py-1.5 text-sm text-text-secondary hover:text-text transition-colors">Get the app</router-link>
            <router-link to="/app/pricing" class="hidden sm:inline-block px-3 py-1.5 text-sm font-semibold text-primary-600 dark:text-primary-400 transition-colors">Pricing</router-link>
            <router-link to="/" class="hidden sm:inline-block px-4 py-2 text-sm font-medium text-text border border-border hover:bg-surface-hover rounded-lg transition-colors">Server</router-link>
            <!-- Mobile drawer with the items hidden on small screens. -->
            <MobileNavMenu>
              <router-link to="/app#features" class="px-3 py-3 text-base text-text-secondary hover:bg-surface-hover rounded-lg transition-colors">Features</router-link>
              <router-link to="/app#how" class="px-3 py-3 text-base text-text-secondary hover:bg-surface-hover rounded-lg transition-colors">How it works</router-link>
              <router-link to="/app#platforms" class="px-3 py-3 text-base text-text-secondary hover:bg-surface-hover rounded-lg transition-colors">Get the app</router-link>
              <router-link to="/app/pricing" class="px-3 py-3 text-base font-semibold text-primary-600 dark:text-primary-400 hover:bg-surface-hover rounded-lg transition-colors">Pricing</router-link>
              <router-link to="/" class="px-3 py-3 text-base text-text font-medium hover:bg-surface-hover rounded-lg transition-colors">Server</router-link>
            </MobileNavMenu>
            <button @click="$emit('toggleTheme')" class="p-2 rounded-lg text-text-secondary hover:bg-surface-hover transition-colors" :title="isDark ? 'Switch to light mode' : 'Switch to dark mode'">
              <MoonIcon v-if="!isDark" class="w-5 h-5" />
              <SunIcon v-else class="w-5 h-5" />
            </button>
          </div>
        </div>
      </div>
    </nav>

    <!-- ==========================================================
         Hero + 3-tier overview cards (pt-16 so it clears the fixed nav)
         ========================================================== -->
    <section class="border-b border-border bg-surface/40 pt-16">
      <div class="mx-auto max-w-7xl px-6 lg:px-8 pt-10 sm:pt-14 pb-16">
        <h1 class="mx-auto max-w-3xl text-center text-4xl sm:text-5xl font-bold tracking-tight text-text">
          Privycs VPN — pricing
        </h1>
        <p class="mx-auto mt-6 max-w-2xl text-center text-base sm:text-lg text-text-secondary">
          Privycs is a self-hosted, open-source VPN management app. The core is permanently free; Pro unlocks power features for users who run several VPNs in parallel. <strong class="text-text">One-time purchase, no subscription.</strong>
        </p>

        <!-- Tier cards -->
        <div class="mx-auto mt-14 grid max-w-md grid-cols-1 gap-6 lg:max-w-none lg:grid-cols-3">
          <div
            v-for="tier in tiers"
            :key="tier.id"
            class="rounded-2xl border bg-surface p-6 sm:p-8 flex flex-col"
            :class="tier.featured
              ? 'border-primary-500/60 shadow-lg shadow-primary-500/10 ring-1 ring-primary-500/40'
              : 'border-border'"
          >
            <div class="flex items-center gap-3">
              <h2 class="text-lg font-semibold text-text">{{ tier.name }}</h2>
              <span
                v-if="tier.featured"
                class="inline-flex items-center px-2 py-0.5 text-[11px] font-semibold uppercase tracking-wider rounded-full bg-primary-600 text-white"
              >Best value</span>
            </div>
            <p class="mt-2 text-sm text-text-secondary">{{ tier.description }}</p>

            <div class="mt-6 flex items-baseline gap-2">
              <span class="text-4xl font-bold tracking-tight text-text">{{ tier.priceDisplay }}</span>
              <span class="text-sm text-text-secondary">{{ tier.priceSuffix }}</span>
            </div>

            <ul class="mt-6 space-y-3 text-sm">
              <li
                v-for="hl in tier.highlights"
                :key="hl"
                class="flex gap-2 text-text"
              >
                <CheckIcon class="h-5 w-5 flex-none text-primary-500" />
                <span>{{ hl }}</span>
              </li>
            </ul>

            <!-- CTAs — Free links to /app; paid tiers show "Coming soon"
                 until the LemonSqueezy / Play Console SKUs are live. -->
            <div class="mt-8 space-y-2">
              <template v-if="tier.buttons">
                <div
                  v-for="b in tier.buttons"
                  :key="b.label"
                  class="block w-full rounded-xl px-4 py-2.5 text-sm font-semibold text-center border border-dashed border-border text-text-secondary cursor-not-allowed select-none flex items-center justify-center gap-2"
                  :title="'Purchase opens soon — track launch at support@privycs.com'"
                  aria-disabled="true"
                >
                  <span>{{ b.label }}</span>
                  <span class="inline-flex items-center px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wider rounded bg-primary-500/15 text-primary-600 dark:text-primary-400">soon</span>
                </div>
                <a
                  href="mailto:support@privycs.com?subject=Privycs%20Pro%20launch%20alert"
                  class="block w-full text-center rounded-xl px-4 py-2 text-xs font-medium text-primary-600 dark:text-primary-400 hover:underline"
                >Email me when this is live →</a>
              </template>
              <router-link
                v-else-if="tier.id === 'free'"
                to="/app"
                class="block w-full text-center rounded-xl px-4 py-2.5 text-sm font-semibold border border-primary-500/30 text-primary-600 dark:text-primary-400 hover:bg-primary-500/10"
              >Download the app</router-link>
            </div>
          </div>
        </div>

        <p class="mt-10 text-center text-sm text-text-secondary">
          Pro is currently <strong class="text-text">free for everyone</strong> — the paywall ships dormant in v1.0.x and activates in a later release once the store fronts are live. Want to know the moment purchase opens? <a href="mailto:support@privycs.com?subject=Privycs%20Pro%20launch%20alert" class="text-primary-600 dark:text-primary-400 underline">Drop us a line</a> and we'll send a one-off email.
        </p>
      </div>
    </section>

    <!-- ==========================================================
         Feature comparison
         ========================================================== -->
    <section class="mx-auto max-w-7xl px-6 lg:px-8 py-20 sm:py-24">
      <h2 class="text-2xl sm:text-3xl font-bold text-text text-center">Feature comparison</h2>
      <p class="mx-auto mt-3 max-w-2xl text-center text-sm text-text-secondary">
        Everything below works on all four protocols (AmneziaWG · WireGuard · OpenVPN · IPSec/IKEv2) and against any standards-compliant VPN — not just a Privycs gateway.
      </p>

      <!-- Mobile / md: stacked per tier -->
      <div class="lg:hidden mt-14 space-y-14">
        <div v-for="tier in tiers" :key="tier.id">
          <div
            class="-mt-px border-t-2 pt-6 w-full"
            :class="tier.featured ? 'border-primary-500' : 'border-transparent'"
          >
            <h3 class="text-base font-semibold" :class="tier.featured ? 'text-primary-600 dark:text-primary-400' : 'text-text'">
              {{ tier.name }}
            </h3>
            <p class="text-sm text-text-secondary">{{ tier.description }}</p>
          </div>
          <div v-for="section in sections" :key="section.name" class="mt-8">
            <h4 class="text-sm font-semibold text-text mb-3">{{ section.name }}</h4>
            <dl
              class="divide-y divide-border rounded-lg border border-border bg-surface"
              :class="tier.featured ? 'ring-1 ring-primary-500/40' : ''"
            >
              <div
                v-for="f in section.features"
                :key="f.name"
                class="flex items-center justify-between px-4 py-2.5 text-sm"
              >
                <dt class="text-text-secondary pr-4">{{ f.name }}</dt>
                <dd class="flex items-center justify-end">
                  <template v-if="typeof f.tiers[tier.id] === 'string'">
                    <span :class="tier.featured ? 'text-primary-600 dark:text-primary-400 font-semibold' : 'text-text'">
                      {{ f.tiers[tier.id] }}
                    </span>
                  </template>
                  <template v-else>
                    <CheckIcon
                      v-if="f.tiers[tier.id] === true"
                      class="size-5 text-primary-500"
                    />
                    <XMarkIcon v-else class="size-5 text-text-secondary/40" />
                  </template>
                </dd>
              </div>
            </dl>
          </div>
        </div>
      </div>

      <!-- Desktop lg+: 4-column table (Feature | tier1 | tier2 | tier3) -->
      <div class="hidden lg:block mt-14">
        <!-- header row mirroring template structure -->
        <div class="grid grid-cols-4 gap-x-6 border-t border-border before:block">
          <div
            v-for="tier in tiers"
            :key="tier.id"
            class="-mt-px border-t-2 pt-6"
            :class="tier.featured ? 'border-primary-500' : 'border-transparent'"
          >
            <p class="text-sm font-semibold" :class="tier.featured ? 'text-primary-600 dark:text-primary-400' : 'text-text'">
              {{ tier.name }}
            </p>
            <p class="mt-1 text-xs text-text-secondary">{{ tier.description }}</p>
          </div>
        </div>

        <div class="-mt-2 space-y-14">
          <div v-for="section in sections" :key="section.name">
            <h3 class="text-sm font-semibold text-text mt-10">{{ section.name }}</h3>
            <div class="relative -mx-6 mt-6">
              <!-- card backgrounds (3 columns, skip the leftmost "feature label" col) -->
              <div
                class="absolute inset-x-6 inset-y-0 grid grid-cols-4 gap-x-6 before:block pointer-events-none"
                aria-hidden="true"
              >
                <div
                  v-for="tier in tiers"
                  :key="tier.id"
                  class="size-full rounded-lg bg-surface"
                  :class="tier.featured ? 'ring-1 ring-primary-500/40' : 'ring-1 ring-border'"
                ></div>
              </div>

              <table class="relative w-full border-separate border-spacing-x-6">
                <thead>
                  <tr class="text-left">
                    <th><span class="sr-only">Feature</span></th>
                    <th v-for="tier in tiers" :key="tier.id">
                      <span class="sr-only">{{ tier.name }}</span>
                    </th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="(f, fi) in section.features" :key="f.name">
                    <th
                      scope="row"
                      class="w-1/4 py-3 pr-4 text-left text-sm font-normal text-text"
                    >
                      {{ f.name }}
                      <div
                        v-if="fi !== section.features.length - 1"
                        class="absolute inset-x-6 mt-3 h-px bg-border/80"
                      ></div>
                    </th>
                    <td
                      v-for="tier in tiers"
                      :key="tier.id"
                      class="relative w-1/4 px-4 py-0 text-center"
                    >
                      <span class="relative size-full py-3 block">
                        <template v-if="typeof f.tiers[tier.id] === 'string'">
                          <span
                            class="text-sm"
                            :class="tier.featured
                              ? 'font-semibold text-primary-600 dark:text-primary-400'
                              : 'text-text'"
                          >{{ f.tiers[tier.id] }}</span>
                        </template>
                        <template v-else>
                          <CheckIcon
                            v-if="f.tiers[tier.id] === true"
                            class="mx-auto size-5 text-primary-500"
                          />
                          <XMarkIcon v-else class="mx-auto size-5 text-text-secondary/40" />
                        </template>
                      </span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- ==========================================================
         FAQ — high-signal questions only
         ========================================================== -->
    <section class="border-t border-border bg-surface/40">
      <div class="mx-auto max-w-3xl px-6 lg:px-8 py-20 sm:py-24">
        <h2 class="text-2xl sm:text-3xl font-bold text-text text-center">Frequently asked</h2>
        <dl class="mt-10 space-y-8">
          <div v-for="f in faqs" :key="f.q">
            <dt class="text-base font-semibold text-text">{{ f.q }}</dt>
            <dd class="mt-2 text-sm text-text-secondary leading-relaxed" v-html="f.a"></dd>
          </div>
        </dl>
      </div>
    </section>
  </main>
</template>

<script setup>
import { CheckIcon, XMarkIcon } from '@heroicons/vue/24/solid'
import { MoonIcon, SunIcon } from '@heroicons/vue/24/outline'
import MobileNavMenu from '../components/MobileNavMenu.vue'

defineProps({
  isDark: { type: Boolean, default: false },
})
defineEmits(['toggleTheme'])

// One-time purchase model — no monthly/annual toggle. Prices are
// launch prices; "dormant mode" disclaimer makes the buyer's decision
// honest (every feature is free until the master switch flips).
const tiers = [
  {
    id: 'free',
    name: 'Free',
    description: 'Everything you need for a single VPN — forever.',
    priceDisplay: '€0',
    priceSuffix: 'open-source',
    featured: false,
    highlights: [
      'AmneziaWG · WireGuard · OpenVPN · IPSec/IKEv2',
      'Self-hosted gateway or any standards-compliant VPN',
      'Kill switch + IPv6 leak protection',
      'Encrypted local backup',
      'Six languages (en/de/es/fr/it/pt)',
    ],
  },
  {
    id: 'pro',
    name: 'Pro · single platform',
    description: 'Power features on one device class.',
    priceDisplay: '€9.99',
    priceSuffix: 'one-time',
    featured: false,
    highlights: [
      'All free features',
      'Multiple protocols per connection (failover)',
      'Unlimited saved connections',
      'Network rules + gateway download',
      'Connection pools + per-pool split tunnel',
      'Pick one: Android, Desktop or iOS',
    ],
    buttons: [
      { label: 'Android — €9.99 via Google Play' },
      { label: 'Desktop — €9.99 via privycs.com' },
      { label: 'iOS — €10.99 via App Store' },
    ],
  },
  {
    id: 'bundle',
    name: 'Pro · cross-platform bundle',
    description: 'Power features on every device you own.',
    priceDisplay: '€19.99',
    priceSuffix: 'one-time',
    featured: true,
    highlights: [
      'All Pro features',
      'One license key, all three platforms',
      'Future iOS app included on release',
      'Activate by email license file — no account needed',
      '6 device installs across Android + Desktop + iOS',
    ],
    buttons: [
      { label: 'Cross-platform bundle — €19.99' },
    ],
  },
]

// Feature-comparison sections. Keep concise — every row should
// communicate something a free-tier-curious user can decide on.
const sections = [
  {
    name: 'VPN core (free for everyone)',
    features: [
      { name: '4 protocols in one app',                  tiers: { free: true,  pro: true,  bundle: true } },
      { name: 'Self-hosted gateway support',             tiers: { free: true,  pro: true,  bundle: true } },
      { name: 'QR / file / paste import',                tiers: { free: true,  pro: true,  bundle: true } },
      { name: 'Kill switch + IPv6 leak protection',      tiers: { free: true,  pro: true,  bundle: true } },
      { name: 'Per-app VPN (Android)',                   tiers: { free: true,  pro: true,  bundle: true } },
      { name: 'Tunnel-health watchdog + auto-recovery',  tiers: { free: true,  pro: true,  bundle: true } },
      { name: 'Encrypted local backup',                  tiers: { free: true,  pro: true,  bundle: true } },
      { name: 'Encryption-at-rest for stored configs',   tiers: { free: true,  pro: true,  bundle: true } },
      { name: 'Six languages (en/de/es/fr/it/pt)',       tiers: { free: true,  pro: true,  bundle: true } },
    ],
  },
  {
    name: 'Pro power features',
    features: [
      { name: 'Multiple protocols per connection',       tiers: { free: false, pro: true,  bundle: true } },
      { name: 'Unlimited saved connections',             tiers: { free: '1',   pro: true,  bundle: true } },
      { name: 'Network rules (per-Wi-Fi auto-tunnel)',   tiers: { free: false, pro: true,  bundle: true } },
      { name: 'Gateway one-tap config download',         tiers: { free: false, pro: true,  bundle: true } },
      { name: 'Connection pools with rotation',          tiers: { free: false, pro: true,  bundle: true } },
      { name: 'Per-pool split tunnel',                   tiers: { free: false, pro: true,  bundle: true } },
    ],
  },
  {
    name: 'Platforms covered',
    features: [
      { name: 'Android (8.0+)',                          tiers: { free: true,  pro: 'Pick one', bundle: true } },
      { name: 'Desktop (Windows / macOS / Linux)',       tiers: { free: true,  pro: 'Pick one', bundle: true } },
      { name: 'iOS (planned, included free in bundle)',  tiers: { free: '—',   pro: 'Pick one', bundle: 'On release' } },
    ],
  },
  {
    name: 'Support',
    features: [
      { name: 'GitHub issues + community',               tiers: { free: true,  pro: true,  bundle: true } },
      { name: 'Email support',                           tiers: { free: false, pro: true,  bundle: true } },
      { name: 'License-key cross-redeem',                tiers: { free: false, pro: false, bundle: true } },
    ],
  },
]

const faqs = [
  {
    q: 'Is Privycs a hosted VPN service?',
    a: 'No. Privycs is a <strong>client app</strong> for any standards-compliant VPN server you run (your own gateway, a friend\'s server, a colleague\'s router, …). We don\'t sell tunnels; we sell a really good app to manage them.',
  },
  {
    q: 'What does "dormant mode" mean for Pro?',
    a: 'Pro features ship today with the gating master-switch turned off. Every user on every platform can use every feature for free until the switch flips in a later release. Buying now locks in the launch price and the same license keeps working when gating activates.',
  },
  {
    q: 'How does the cross-platform bundle work?',
    a: 'You receive a single license key by email. Drop the same key into the Android app, the Desktop app and (when it ships) the iOS app — each verifies offline against an embedded public key. No account, no phone-home, no online activation.',
  },
  {
    q: 'Why is iOS €10.99 single and not €9.99?',
    a: 'Apple takes 15 % of every App Store payment under their Small Business Program. We absorb the difference partly; the €1 bump covers what stays at Apple. The bundle (sold off-store via LemonSqueezy) keeps a flat €19.99.',
  },
  {
    q: 'Is the app open source?',
    a: 'Yes — GPL-3. Source at <a href="https://github.com/hoep/privycs-vpn" class="text-primary-600 dark:text-primary-400 underline">github.com/hoep/privycs-vpn</a>. A recompiled build can flip any client-side flag, including the Pro gate. The pricing buys you the convenience of the official signed release, not a security boundary.',
  },
  {
    q: 'Refunds?',
    a: 'Standard 14-day refund window via LemonSqueezy / Google Play. Email <a href="mailto:support@privycs.com" class="text-primary-600 dark:text-primary-400 underline">support@privycs.com</a> with your order number.',
  },
]
</script>

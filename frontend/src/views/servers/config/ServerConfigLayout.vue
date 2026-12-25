<template>
  <div class="cfg-wrap">
    <!-- Grouped + deep-searchable sub-nav -->
    <aside class="cfg-nav">
      <div class="cfg-search">
        <div class="box">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="7" /><path d="M21 21l-4-4" /></svg>
          <input v-model="q" placeholder="Search settings…" />
        </div>
      </div>
      <nav class="cfg-list">
        <template v-for="group in filteredGroups" :key="group.name">
          <div class="cfg-grp"><span class="sl">//</span> {{ group.name }}</div>
          <div v-for="item in group.items" :key="item.id" class="cfg-it-wrap">
            <router-link :to="item.to" class="cfg-it" :class="{ on: isActive(item.id) }">
              <component :is="item.icon" />
              {{ item.name }}
              <span v-if="item.badge" class="badge" :class="item.badge.kind">{{ item.badge.text }}</span>
            </router-link>
            <!-- Deep-content matches: in-page settings that matched the query. -->
            <div v-if="item.matches.length" class="cfg-sub">
              <router-link
                v-for="m in item.matches"
                :key="m"
                :to="{ path: item.to, query: { find: m } }"
                class="cfg-subit"
              >
                <span class="ar">↳</span> {{ m }}
              </router-link>
            </div>
          </div>
        </template>
        <div v-if="!filteredGroups.length" class="cfg-noresult">No settings match.</div>
      </nav>
    </aside>

    <!-- Content (routed config section) -->
    <div ref="contentEl" class="cfg-body">
      <router-view :server-id="serverId" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref, computed, watch, nextTick, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import {
  GlobeAltIcon,
  ServerIcon,
  ServerStackIcon,
  ShieldCheckIcon,
  ShieldExclamationIcon,
  ExclamationTriangleIcon,
  ClockIcon,
  ChartBarIcon,
  ShareIcon,
  SignalIcon,
  WrenchScrewdriverIcon,
  ArrowPathIcon,
  ArrowsRightLeftIcon,
  CommandLineIcon,
} from '@heroicons/vue/24/outline'
// Auto-scraped per-section phrase index (field labels, panel titles,
// placeholders), regenerated on every build by plugins/config-search-index.mjs.
import autoSearchIndex from 'virtual:config-search-index'

const route = useRoute()
const serverId = computed(() => route.params.serverId as string)

// Persist the query so navigating to a result never clears the search.
const SEARCH_KEY = 'privycs:agent-config-search'
const q = ref(sessionStorage.getItem(SEARCH_KEY) || '')
watch(q, v => sessionStorage.setItem(SEARCH_KEY, v))
const contentEl = ref<HTMLElement | null>(null)

interface NavItem {
  id: string
  name: string
  icon: any
  // Curated synonyms ADDED on top of the auto-scraped page phrases.
  keywords?: string[]
  badge?: { text: string; kind: 'warn' | 'danger' }
}

const groups: { name: string; items: NavItem[] }[] = [
  {
    name: tr('Network'),
    items: [
      { id: 'endpoints', name: tr('Endpoints'), icon: GlobeAltIcon, keywords: ['public ip', 'ipv4', 'ipv6', 'fqdn', 'endpoint', 'wireguard peer', 'domain'] },
      { id: 'dns', name: tr('DNS Configuration'), icon: ServerStackIcon, keywords: ['coredns', 'upstream', 'dnssec', 'cache', 'bind mode', 'bypass', 'doh', 'dot', 'resolver', 'forwarder'] },
      { id: 'nat-traversal', name: tr('NAT Traversal'), icon: SignalIcon, keywords: ['tcp tunnel', 'stun', 'turn', 'udp', 'fallback', 'relay'] },
      { id: 'overlay', name: tr('Overlay'), icon: ShareIcon, keywords: ['veth', 'subnet', 'namespace', 'exit', 'cidr'] },
      { id: 'routing', name: tr('IP Rules'), icon: ArrowsRightLeftIcon, keywords: ['ip rules', 'policy routing', 'fwmark', 'blackhole', 'source routing', 'priority', 'table'] },
      { id: 'port-forwards', name: tr('Published Services'), icon: GlobeAltIcon, keywords: ['port forward', 'ingress', 'dnat', 'expose', 'publish', 'inbound', 'nat', 'reverse tunnel', 'public service'] },
    ],
  },
  {
    name: tr('VPN & Security'),
    items: [
      { id: 'vpn-software', name: tr('VPN Software'), icon: WrenchScrewdriverIcon, keywords: ['wireguard', 'amneziawg', 'openvpn', 'strongswan', 'ipsec', 'install', 'package', 'service'] },
      { id: 'firewall', name: tr('Firewall'), icon: ShieldCheckIcon, keywords: ['iptables', 'ip6tables', 'chain', 'masquerade', 'rules', 'nat', 'accept', 'drop'] },
      { id: 'security', name: tr('Security'), icon: ShieldExclamationIcon, keywords: ['crowdsec', 'suricata', 'ids', 'ips', 'ban', 'whitelist', 'scenarios', 'collections', 'auto-ban', 'severity'] },
      { id: 'drift', name: tr('Drift Detection'), icon: ExclamationTriangleIcon, keywords: ['drift', 'revert', 'accept', 'ignore', 'desired state', 'actual state'] },
    ],
  },
  {
    name: tr('System'),
    items: [
      { id: 'system', name: tr('System Settings'), icon: ServerIcon, keywords: ['sysctl', 'performance profile', 'metrics', 'tuning', 'kernel', 'parameters'] },
      { id: 'monitoring', name: tr('Monitoring Intervals'), icon: ChartBarIcon, keywords: ['intervals', 'collection', 'health check', 'crowdsec report', 'traffic metrics'] },
      { id: 'log-rotation', name: tr('Log Rotation'), icon: ArrowPathIcon, keywords: ['logrotate', 'retention', 'compress', 'postrotate', 'log paths'] },
      { id: 'logging', name: tr('Logging & Debug'), icon: CommandLineIcon, keywords: ['log level', 'debug', 'remote logging', 'verbosity'] },
      { id: 'history', name: tr('History'), icon: ClockIcon, keywords: ['audit', 'drift history', 'resolved', 'timeline'] },
    ],
  },
]

interface FilteredItem extends NavItem { to: string; matches: string[] }

function entriesFor(id: string, kw: string[] | undefined): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  for (const p of [...(autoSearchIndex[id] || []).map((p) => tr(p)), ...(kw || [])]) {
    const k = p.toLowerCase()
    if (seen.has(k)) continue
    seen.add(k)
    out.push(p)
  }
  return out
}

const filteredGroups = computed<{ name: string; items: FilteredItem[] }[]>(() => {
  const sid = serverId.value
  const term = q.value.trim().toLowerCase()
  const decorate = (it: NavItem, matches: string[]): FilteredItem => ({
    ...it, to: `/sites/${sid}/config/${it.id}`, matches,
  })
  if (!term) {
    return groups.map(g => ({ name: g.name, items: g.items.map(it => decorate(it, [])) }))
  }
  return groups
    .map(g => ({
      name: g.name,
      items: g.items
        .map(it => {
          const nameHit = it.name.toLowerCase().includes(term)
          const matches = nameHit
            ? []
            : entriesFor(it.id, it.keywords).filter(k => k.toLowerCase().includes(term)).slice(0, 6)
          return { item: it, show: nameHit || matches.length > 0, matches }
        })
        .filter(x => x.show)
        .map(x => decorate(x.item, x.matches)),
    }))
    .filter(g => g.items.length > 0)
})

// /sites/:serverId/config/<id> — match the trailing section segment so the
// 'routing' section doesn't also light up unrelated paths.
const isActive = (id: string): boolean => route.path.endsWith('/config/' + id) || route.path.includes('/config/' + id + '/')

// --- In-page deep-link: scroll to + flash the matched setting (generic) ------
function highlightFind(): void {
  const term = String(route.query.find || '').trim().toLowerCase()
  if (!term || !contentEl.value) return
  const root = contentEl.value
  const candidates = root.querySelectorAll<HTMLElement>('.fl, .pnl-h .pt b, .sec-head h2, .setrow .si b, h2, h3, label')
  let target: HTMLElement | null = null
  for (const el of Array.from(candidates)) {
    if ((el.textContent || '').toLowerCase().includes(term)) { target = el; break }
  }
  if (!target) return
  const card = (target.closest('.pnl, .rotcard, .drift, .svc-banner') as HTMLElement) || target
  card.scrollIntoView({ behavior: 'smooth', block: 'center' })
  card.classList.add('find-flash')
  window.setTimeout(() => card.classList.remove('find-flash'), 2100)
}
function scheduleHighlight(): void {
  if (!route.query.find) return
  nextTick(() => window.setTimeout(highlightFind, 450))
}
watch(() => route.fullPath, scheduleHighlight)
onMounted(scheduleHighlight)
</script>

<template>
  <div class="set-scope set-wrap">
    <!-- Grouped + searchable sub-nav -->
    <aside class="set-nav">
      <div class="set-search">
        <div class="box">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="7" /><path d="M21 21l-4-4" /></svg>
          <input v-model="q" placeholder="Search settings…" />
        </div>
      </div>
      <nav class="set-list">
        <template v-for="group in filteredGroups" :key="group.name">
          <div class="set-grp"><span class="sl">//</span> {{ group.name }}</div>
          <div v-for="item in group.items" :key="item.id" class="set-it-wrap">
            <router-link
              :to="item.to"
              class="set-it"
              :class="{ on: isActive(item.to) }"
            >
              <span class="si"><component :is="item.icon" /></span>
              {{ item.name }}
              <span v-if="item.badge" class="bdg" :class="item.badge.kind">{{ item.badge.text }}</span>
            </router-link>
            <!-- Deep-content matches: shown when the query matched the page's
                 inner settings (not its nav name). Clicking jumps to the page
                 and scrolls/highlights the matched setting. -->
            <div v-if="item.matches.length" class="set-sub">
              <router-link
                v-for="m in item.matches"
                :key="m.key"
                :to="{ path: item.to, query: { find: m.key } }"
                class="set-subit"
              >
                <span class="ar">↳</span> {{ m.label }}
              </router-link>
            </div>
          </div>
        </template>
        <div v-if="!filteredGroups.length" class="set-noresult">No settings match.</div>
      </nav>
    </aside>

    <!-- Content (routed subpage) -->
    <div ref="contentEl" class="min-w-0">
      <router-view />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, nextTick, onMounted } from 'vue'
import { useRoute } from 'vue-router'
// Auto-scraped, per-route phrase index (field labels, headings, placeholders),
// regenerated on every build by build/settings-search-index.mjs.
import autoSearchIndex from 'virtual:settings-search-index'
import {
  LockClosedIcon,
  Cog6ToothIcon,
  ShieldCheckIcon,
  ShieldExclamationIcon,
  EnvelopeIcon,
  WrenchScrewdriverIcon,
  CircleStackIcon,
  WrenchIcon,
  ArrowUpCircleIcon,
  GlobeAltIcon,
  SignalIcon,
  ComputerDesktopIcon,
  ClipboardDocumentCheckIcon,
  ExclamationTriangleIcon,
  KeyIcon,
  TrashIcon,
  ArrowPathIcon,
  ArrowPathRoundedSquareIcon,
} from '@heroicons/vue/24/outline'

const route = useRoute()
// Persist the query so clicking a result (which navigates the child route) never
// clears the search -- the filtered nav + matches stay put. Survives reloads too.
const SEARCH_KEY = 'privycs:settings-search'
const q = ref(sessionStorage.getItem(SEARCH_KEY) || '')
watch(q, v => sessionStorage.setItem(SEARCH_KEY, v))
const contentEl = ref<HTMLElement | null>(null)

interface NavItem {
  id: string
  name: string
  icon: any
  to: string
  // Curated synonyms ADDED on top of the auto-scraped page phrases -- terms a
  // user might search that don't literally appear as a label (e.g. "SSO" for
  // OAuth, "bloat" for DB Maintenance, "GDPR" for Compliance).
  keywords?: string[]
  badge?: { text: string; kind: 'warn' | 'ok' }
}

// Mirrors the design pack's grouping: Security / System / Data & Storage /
// Operations. Every existing settings route is preserved here -- nothing is
// dropped from the previous flat nav. `keywords` powers in-page search.
const groups: { name: string; items: NavItem[] }[] = [
  {
    name: 'Security',
    items: [
      { id: 'ssl', name: 'SSL / TLS', icon: ShieldCheckIcon, to: '/settings/ssl',
        keywords: ['certificate', 'domain', 'ACME', "Let's Encrypt", 'Cloudflare', 'DNS-01', 'auto-renew', 'certificate authority', 'private key', 'expiry', 'HTTPS', 'TLS'] },
      { id: 'oauth', name: 'OAuth Providers', icon: KeyIcon, to: '/settings/oauth',
        keywords: ['OAuth', 'SSO', 'Google', 'GitHub', 'GitLab', 'Discord', 'Apple', 'client ID', 'client secret', 'redirect URI', 'callback', 'scopes', 'login provider'] },
      { id: 'threat-intel', name: 'Threat Intelligence', icon: ShieldExclamationIcon, to: '/settings/threat-intel',
        keywords: ['threat intelligence', 'blocklist', 'feed', 'AbuseIPDB', 'IP reputation', 'provider', 'update interval', 'auto-ban'] },
      { id: 'encryption', name: 'Encryption', icon: LockClosedIcon, to: '/settings/encryption',
        keywords: ['encryption', 'AES-256-GCM', 'key source', 'master key', 'preshared key', 'agent keys', 'field-level encryption', 'key length'] },
    ],
  },
  {
    name: 'System',
    items: [
      { id: 'system', name: 'System Config', icon: Cog6ToothIcon, to: '/settings/system',
        keywords: ['environment', 'hostname', 'domain', 'production domain', 'database host', 'database port', 'database name', 'username', 'password', 'SSL mode', 'max connections', 'gateway host', 'gateway port', 'frontend port', 'frontend host', 'API base URL', 'WebSocket URL', 'agent auto-update', 'canary', 'rollout', 'stagger'] },
      { id: 'replication', name: 'DB Replication', icon: CircleStackIcon, to: '/settings/replication',
        keywords: ['replication', 'failover', 'standby', 'hot standby', 'promote', 'streaming replication', 'high availability', 'HA', 'primary', 'replica', 'disaster recovery', 'replay lag', 'replication slot'] },
      { id: 'updates', name: 'System Updates', icon: ArrowUpCircleIcon, to: '/settings/updates',
        keywords: ['system updates', 'packages', 'apt', 'upgrade', 'OS version', 'check for updates'] },
      { id: 'email', name: 'Email & SMTP', icon: EnvelopeIcon, to: '/settings/email',
        keywords: ['SMTP', 'email', 'mail server', 'port', 'username', 'password', 'encryption', 'TLS', 'from address', 'from name', 'notifications'] },
      { id: 'dns', name: 'DNS Configuration', icon: GlobeAltIcon, to: '/settings/dns',
        keywords: ['DNS', 'domain suffix', 'CoreDNS', 'upstream forwarder', 'internal DNS records', 'bind mode', 'SSL trust packages', 'CA certificate', 'port 53'] },
      { id: 'nat-traversal', name: 'NAT Traversal', icon: SignalIcon, to: '/settings/nat-traversal',
        keywords: ['NAT', 'STUN', 'TURN', 'relay', 'TURNS', 'TLS', 'external IP', 'port range', 'credentials', 'realm', 'bandwidth', 'allocations'] },
    ],
  },
  {
    name: 'Data & Storage',
    items: [
      { id: 'data-retention', name: 'Data Retention', icon: CircleStackIcon, to: '/settings/data-retention',
        keywords: ['retention', 'aggregation', 'snapshot', 'cleanup', 'dry run', 'storage', 'raw data', '1-minute', '5-minute', 'hourly', 'daily', 'agent logs', 'security events'] },
      { id: 'maintenance', name: 'DB Maintenance', icon: WrenchIcon, to: '/settings/maintenance',
        keywords: ['vacuum', 'analyze', 'reindex', 'autovacuum', 'bloat', 'table statistics', 'pg_repack', 'scheduled maintenance'] },
      { id: 'disk-cleanup', name: 'Disk Cleanup', icon: TrashIcon, to: '/settings/disk-cleanup',
        keywords: ['disk cleanup', 'disk usage', 'schedule', 'log retention', 'suricata', 'openvpn', 'backups', 'warning threshold'] },
      { id: 'log-rotation', name: 'Log Rotation', icon: ArrowPathIcon, to: '/settings/log-rotation',
        keywords: ['log rotation', 'max size', 'max age', 'max backups', 'compress'] },
    ],
  },
  {
    name: 'Operations',
    items: [
      { id: 'tools', name: 'Tools', icon: WrenchScrewdriverIcon, to: '/settings/tools',
        keywords: ['GeoLite2', 'GeoIP', 'IP lookup', 'MaxMind', 'database update', 'diagnostics'] },
      { id: 'web-access', name: 'Web Access', icon: ComputerDesktopIcon, to: '/settings/web-access',
        keywords: ['reverse proxy', 'web access', 'domain', 'proxy host', 'certificate', 'auto renew', 'DNS', 'path mode'] },
      { id: 'branding', name: 'Custom 404', icon: ExclamationTriangleIcon, to: '/settings/branding',
        keywords: ['404', 'not found', 'error page', 'branding', 'custom page', 'end of the internet', 'html'] },
      { id: 'digital-twin', name: 'Digital Twin Autosync', icon: ArrowPathRoundedSquareIcon, to: '/settings/digital-twin',
        keywords: ['digital twin', 'autosync', 'event engine', 'backstop', 'debounce', 'sync interval', 'delete propagation'] },
      { id: 'compliance', name: 'Compliance Reporting', icon: ClipboardDocumentCheckIcon, to: '/settings/compliance',
        keywords: ['compliance', 'GDPR', 'SOC2', 'ISO 27001', 'report', 'framework', 'policy', 'audit'] },
    ],
  },
]

interface KeywordMatch { key: string; label: string }
interface FilteredItem extends NavItem { matches: KeywordMatch[] }

// Full per-route search corpus = auto-scraped page phrases + curated synonyms,
// deduped case-insensitively (auto phrases win the display casing).
function entriesFor(it: NavItem): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  for (const p of [...(autoSearchIndex[it.to] || []), ...(it.keywords || [])]) {
    const k = p.toLowerCase()
    if (seen.has(k)) continue
    seen.add(k)
    out.push(p)
  }
  return out
}

const filteredGroups = computed<{ name: string; items: FilteredItem[] }[]>(() => {
  const term = q.value.trim().toLowerCase()
  if (!term) {
    return groups.map(g => ({ name: g.name, items: g.items.map(it => ({ ...it, matches: [] })) }))
  }
  return groups
    .map(g => ({
      name: g.name,
      items: g.items
        .map(it => {
          const nameHit = it.name.toLowerCase().includes(term)
          // Matched inner settings are surfaced as sub-entries UNLESS the name
          // already matched (then the page itself is the result). Cap at 6 so
          // the nav stays compact.
          const matches: KeywordMatch[] = nameHit
            ? []
            : entriesFor(it)
                .filter(k => k.toLowerCase().includes(term))
                .slice(0, 6)
                .map(k => ({ key: k, label: k }))
          return { ...it, matches, _show: nameHit || matches.length > 0 }
        })
        .filter(it => it._show) as FilteredItem[],
    }))
    .filter(g => g.items.length > 0)
})

const isActive = (to: string): boolean => route.path === to || route.path.startsWith(to + '/')

// --- In-page deep-link: scroll to + flash the setting that matched -----------
// Generic across every settings page (no per-page wiring): after the routed
// subpage renders, scan its labels/headings for the `?find=` term, scroll the
// nearest card into view and pulse it.
function highlightFind(): void {
  const term = String(route.query.find || '').trim().toLowerCase()
  if (!term || !contentEl.value) return
  const root = contentEl.value
  const candidates = root.querySelectorAll<HTMLElement>(
    '.fl, .setrow .t, .scard-h b, .stile .l, .prow .pm b, h2, h3, h4, label'
  )
  let target: HTMLElement | null = null
  for (const el of Array.from(candidates)) {
    if ((el.textContent || '').toLowerCase().includes(term)) { target = el; break }
  }
  if (!target) return
  const card = (target.closest('.scard') as HTMLElement) || target
  card.scrollIntoView({ behavior: 'smooth', block: 'center' })
  card.classList.add('find-flash')
  window.setTimeout(() => card.classList.remove('find-flash'), 2100)
}

// The subpage is lazy-loaded and fetches async, but the matched LABEL is static
// markup present right after mount, so a short settle delay is enough.
function scheduleHighlight(): void {
  if (!route.query.find) return
  nextTick(() => window.setTimeout(highlightFind, 400))
}

watch(() => route.fullPath, scheduleHighlight)
onMounted(scheduleHighlight)
</script>

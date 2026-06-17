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
          <router-link
            v-for="item in group.items"
            :key="item.id"
            :to="item.to"
            class="set-it"
            :class="{ on: isActive(item.to) }"
          >
            <span class="si"><component :is="item.icon" /></span>
            {{ item.name }}
            <span v-if="item.badge" class="bdg" :class="item.badge.kind">{{ item.badge.text }}</span>
          </router-link>
        </template>
        <div v-if="!filteredGroups.length" class="set-noresult">No settings match.</div>
      </nav>
    </aside>

    <!-- Content (routed subpage) -->
    <div class="min-w-0">
      <router-view />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute } from 'vue-router'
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
  KeyIcon,
  TrashIcon,
  ArrowPathIcon,
  ArrowPathRoundedSquareIcon,
} from '@heroicons/vue/24/outline'

const route = useRoute()
const q = ref('')

interface NavItem {
  id: string
  name: string
  icon: any
  to: string
  badge?: { text: string; kind: 'warn' | 'ok' }
}

// Mirrors the design pack's grouping: Security / System / Data & Storage /
// Operations. Every existing settings route is preserved here -- nothing is
// dropped from the previous flat nav.
const groups: { name: string; items: NavItem[] }[] = [
  {
    name: 'Security',
    items: [
      { id: 'ssl', name: 'SSL / TLS', icon: ShieldCheckIcon, to: '/settings/ssl' },
      { id: 'oauth', name: 'OAuth Providers', icon: KeyIcon, to: '/settings/oauth' },
      { id: 'threat-intel', name: 'Threat Intelligence', icon: ShieldExclamationIcon, to: '/settings/threat-intel' },
      { id: 'encryption', name: 'Encryption', icon: LockClosedIcon, to: '/settings/encryption' },
    ],
  },
  {
    name: 'System',
    items: [
      { id: 'system', name: 'System Config', icon: Cog6ToothIcon, to: '/settings/system' },
      { id: 'updates', name: 'System Updates', icon: ArrowUpCircleIcon, to: '/settings/updates' },
      { id: 'email', name: 'Email & SMTP', icon: EnvelopeIcon, to: '/settings/email' },
      { id: 'dns', name: 'DNS Configuration', icon: GlobeAltIcon, to: '/settings/dns' },
      { id: 'nat-traversal', name: 'NAT Traversal', icon: SignalIcon, to: '/settings/nat-traversal' },
    ],
  },
  {
    name: 'Data & Storage',
    items: [
      { id: 'data-retention', name: 'Data Retention', icon: CircleStackIcon, to: '/settings/data-retention' },
      { id: 'maintenance', name: 'DB Maintenance', icon: WrenchIcon, to: '/settings/maintenance' },
      { id: 'disk-cleanup', name: 'Disk Cleanup', icon: TrashIcon, to: '/settings/disk-cleanup' },
      { id: 'log-rotation', name: 'Log Rotation', icon: ArrowPathIcon, to: '/settings/log-rotation' },
    ],
  },
  {
    name: 'Operations',
    items: [
      { id: 'tools', name: 'Tools', icon: WrenchScrewdriverIcon, to: '/settings/tools' },
      { id: 'web-access', name: 'Web Access', icon: ComputerDesktopIcon, to: '/settings/web-access' },
      { id: 'digital-twin', name: 'Digital Twin Autosync', icon: ArrowPathRoundedSquareIcon, to: '/settings/digital-twin' },
      { id: 'compliance', name: 'Compliance Reporting', icon: ClipboardDocumentCheckIcon, to: '/settings/compliance' },
    ],
  },
]

const filteredGroups = computed(() => {
  const term = q.value.trim().toLowerCase()
  if (!term) return groups
  return groups
    .map(g => ({ name: g.name, items: g.items.filter(it => it.name.toLowerCase().includes(term)) }))
    .filter(g => g.items.length > 0)
})

const isActive = (to: string): boolean => route.path === to || route.path.startsWith(to + '/')
</script>

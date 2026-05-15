<template>
  <div class="space-y-6">
    <!-- Header -->
    <div>
      <h2 class="text-xl font-semibold text-text">Peer Gap Analyzer</h2>
      <p class="mt-1 text-sm text-text-secondary">
        Compare peer / client definitions between two interfaces. Identifies drift
        in peer DB rows (allowed_ips, endpoints, keys, keepalive) and their
        related networks (bypass / server / excluded). Interface-level fields are
        intentionally excluded — focus is on peer-level gaps.
      </p>
    </div>

    <!-- Stats / Summary Cards -->
    <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Fields</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ summary.total }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                <DocumentMagnifyingGlassIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Compared across both interfaces</p>
        </div>
        <div class="h-1 bg-primary-500"></div>
      </div>

      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Matching</p>
              <p class="mt-3 text-4xl font-bold text-success-600 dark:text-success-400 tabular-nums leading-tight">{{ summary.matching }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                <CheckCircleIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Identical values</p>
        </div>
        <div class="h-1 bg-success-500"></div>
      </div>

      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Differences</p>
              <p class="mt-3 text-4xl font-bold text-warning-600 dark:text-warning-400 tabular-nums leading-tight">{{ summary.different }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                <ExclamationTriangleIcon class="h-7 w-7 text-warning-600 dark:text-warning-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Drifted fields requiring review</p>
        </div>
        <div class="h-1 bg-warning-500"></div>
      </div>
    </div>

    <!-- Interface Picker (Headless Listbox x2) -->
    <div class="card p-6">
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <!-- Parent -->
        <div>
          <label class="block text-sm font-medium text-text mb-2">Parent Interface</label>
          <Listbox v-model="selectedParentId">
            <div class="relative">
              <ListboxButton class="relative w-full cursor-pointer rounded-md bg-surface-secondary border border-border py-2.5 pl-3 pr-10 text-left text-text shadow-sm hover:bg-surface-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500">
                <span class="block truncate">{{ parentLabel || 'Select parent interface…' }}</span>
                <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                  <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                </span>
              </ListboxButton>
              <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                <ListboxOptions class="absolute z-10 mt-1 max-h-72 w-full overflow-auto rounded-md bg-surface border border-border py-1 shadow-lg focus:outline-none">
                  <ListboxOption v-for="iface in interfaceOptions" :key="iface.id" :value="iface.id" v-slot="{ active, selected }">
                    <li :class="[
                      active ? 'bg-primary-50 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300' : 'text-text',
                      'relative cursor-pointer select-none py-2 pl-10 pr-4'
                    ]">
                      <span :class="['block truncate', selected ? 'font-semibold' : 'font-normal']">
                        {{ iface.label }}
                      </span>
                      <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-primary-600 dark:text-primary-400">
                        <CheckIcon class="h-5 w-5" />
                      </span>
                    </li>
                  </ListboxOption>
                  <li v-if="interfaceOptions.length === 0" class="py-2 pl-4 text-text-secondary text-sm">No interfaces available.</li>
                </ListboxOptions>
              </transition>
            </div>
          </Listbox>
        </div>

        <!-- Clone -->
        <div>
          <label class="block text-sm font-medium text-text mb-2">Clone / Comparison Interface</label>
          <Listbox v-model="selectedCloneId">
            <div class="relative">
              <ListboxButton class="relative w-full cursor-pointer rounded-md bg-surface-secondary border border-border py-2.5 pl-3 pr-10 text-left text-text shadow-sm hover:bg-surface-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500">
                <span class="block truncate">{{ cloneLabel || 'Select clone interface…' }}</span>
                <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                  <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                </span>
              </ListboxButton>
              <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                <ListboxOptions class="absolute z-10 mt-1 max-h-72 w-full overflow-auto rounded-md bg-surface border border-border py-1 shadow-lg focus:outline-none">
                  <ListboxOption v-for="iface in cloneInterfaceOptions" :key="iface.id" :value="iface.id" v-slot="{ active, selected }">
                    <li :class="[
                      active ? 'bg-primary-50 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300' : 'text-text',
                      'relative cursor-pointer select-none py-2 pl-10 pr-4'
                    ]">
                      <span :class="['block truncate', selected ? 'font-semibold' : 'font-normal']">
                        {{ iface.label }}
                      </span>
                      <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-primary-600 dark:text-primary-400">
                        <CheckIcon class="h-5 w-5" />
                      </span>
                    </li>
                  </ListboxOption>
                  <li v-if="cloneInterfaceOptions.length === 0" class="py-2 pl-4 text-text-secondary text-sm">Pick a parent first.</li>
                </ListboxOptions>
              </transition>
            </div>
          </Listbox>
        </div>
      </div>

      <!-- Action Row -->
      <div class="mt-4 flex items-center gap-3">
        <button
          type="button"
          :disabled="!canCompare || isLoading"
          @click="runCompare"
          :class="[
            !canCompare || isLoading
              ? 'bg-surface-tertiary text-text-secondary cursor-not-allowed'
              : 'bg-primary-600 hover:bg-primary-700 text-white',
            'inline-flex items-center px-4 py-2 rounded-md text-sm font-medium transition-colors'
          ]"
        >
          <ArrowPathIcon v-if="isLoading" class="h-4 w-4 mr-2 animate-spin" />
          <DocumentMagnifyingGlassIcon v-else class="h-4 w-4 mr-2" />
          {{ isLoading ? 'Comparing…' : 'Compare' }}
        </button>

        <!-- Diff-only filter (Headless Switch) -->
        <div class="flex items-center gap-2">
          <Switch v-model="showOnlyDiffs" :class="[
            showOnlyDiffs ? 'bg-primary-600' : 'bg-surface-tertiary',
            'relative inline-flex h-6 w-11 items-center rounded-full transition-colors focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2'
          ]">
            <span :class="[
              showOnlyDiffs ? 'translate-x-6' : 'translate-x-1',
              'inline-block h-4 w-4 transform rounded-full bg-white transition'
            ]" />
          </Switch>
          <span class="text-sm text-text">Show only differences</span>
        </div>

        <p v-if="errorMessage" class="text-sm text-error-600 dark:text-error-400 ml-auto">{{ errorMessage }}</p>
      </div>
    </div>

    <!-- Comparison Sections (Headless Disclosure for collapsible) -->
    <div v-if="comparisonRows.length > 0" class="space-y-4">
      <Disclosure v-for="section in filteredSections" :key="section.name" v-slot="{ open }" :defaultOpen="section.diffsInSection > 0">
        <div class="card overflow-hidden">
          <DisclosureButton class="w-full px-6 py-4 flex items-center justify-between text-left bg-surface-secondary hover:bg-surface-tertiary transition-colors">
            <div class="flex items-center gap-3">
              <ChevronRightIcon :class="[open ? 'rotate-90' : '', 'h-5 w-5 text-text-secondary transition-transform']" />
              <span class="text-sm font-semibold text-text">{{ section.label }}</span>
              <span v-if="section.diffsInSection > 0" class="rounded-full px-2.5 py-0.5 text-xs font-medium bg-warning-100 dark:bg-warning-900/30 text-warning-700 dark:text-warning-300">
                {{ section.diffsInSection }} {{ section.diffsInSection === 1 ? 'diff' : 'diffs' }}
              </span>
              <span v-else class="rounded-full px-2.5 py-0.5 text-xs font-medium bg-success-100 dark:bg-success-900/30 text-success-700 dark:text-success-300">
                identical
              </span>
            </div>
            <span class="text-xs text-text-secondary">{{ section.visibleRows.length }} field{{ section.visibleRows.length === 1 ? '' : 's' }}</span>
          </DisclosureButton>
          <DisclosurePanel>
            <div class="overflow-x-auto">
              <table class="min-w-full divide-y divide-border">
                <thead class="bg-surface">
                  <tr>
                    <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider w-1/4">Field</th>
                    <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Parent</th>
                    <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Clone</th>
                    <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider w-32">Status</th>
                  </tr>
                </thead>
                <tbody class="bg-surface divide-y divide-border">
                  <tr v-for="row in section.visibleRows" :key="row.field" :class="row.equal ? '' : 'bg-warning-50 dark:bg-warning-900/10'">
                    <td class="px-6 py-3 text-sm font-medium text-text">{{ row.field }}</td>
                    <td class="px-6 py-3 text-sm text-text font-mono break-all">{{ formatValue(row.parent) }}</td>
                    <td class="px-6 py-3 text-sm text-text font-mono break-all">{{ formatValue(row.clone) }}</td>
                    <td class="px-6 py-3 text-sm">
                      <span v-if="row.equal" class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-success-100 dark:bg-success-900/30 text-success-700 dark:text-success-300">
                        <CheckIcon class="h-3 w-3 mr-1" />
                        match
                      </span>
                      <span v-else class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-warning-100 dark:bg-warning-900/30 text-warning-700 dark:text-warning-300" :title="row.diffNote">
                        <ExclamationTriangleIcon class="h-3 w-3 mr-1" />
                        {{ row.diffKind || 'differs' }}
                      </span>
                    </td>
                  </tr>
                  <tr v-if="section.visibleRows.length === 0">
                    <td colspan="4" class="px-6 py-6 text-center text-sm text-text-secondary italic">No fields in this section</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </DisclosurePanel>
        </div>
      </Disclosure>
    </div>

    <!-- Empty state -->
    <div v-else-if="!isLoading && (selectedParentId || selectedCloneId)" class="card p-12 text-center">
      <ScaleIcon class="mx-auto h-12 w-12 text-text-secondary opacity-40" />
      <p class="mt-3 text-sm text-text-secondary">Pick a parent and a clone interface, then click Compare.</p>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import {
  Listbox, ListboxButton, ListboxOptions, ListboxOption,
  Disclosure, DisclosureButton, DisclosurePanel,
  Switch,
} from '@headlessui/vue'
import {
  CheckIcon, CheckCircleIcon, ChevronUpDownIcon, ChevronRightIcon,
  ExclamationTriangleIcon, DocumentMagnifyingGlassIcon,
  ArrowPathIcon, ScaleIcon,
} from '@heroicons/vue/24/outline'
import { getInterfaces, getInterface } from '@/services/interfacesApi'
import { apiRequest } from '@/config/api'

const allInterfaces = ref([])
const selectedParentId = ref(null)
const selectedCloneId = ref(null)
const parentData = ref(null)
const cloneData = ref(null)
const isLoading = ref(false)
const errorMessage = ref('')
const showOnlyDiffs = ref(true)

const interfaceOptions = computed(() => {
  return allInterfaces.value.map(i => ({
    id: i.id,
    label: `${i.interface_name || i.name} — ${i.agent_id || i.agent_hostname || 'agent ?'} ${i.obfuscation_enabled ? '(AWG)' : i.protocol ? '(' + i.protocol + ')' : ''}`,
  }))
})

const cloneInterfaceOptions = computed(() => {
  return interfaceOptions.value.filter(i => i.id !== selectedParentId.value)
})

const parentLabel = computed(() => interfaceOptions.value.find(i => i.id === selectedParentId.value)?.label || '')
const cloneLabel = computed(() => cloneInterfaceOptions.value.find(i => i.id === selectedCloneId.value)?.label || '')

const canCompare = computed(() => !!selectedParentId.value && !!selectedCloneId.value && selectedParentId.value !== selectedCloneId.value)

// Comparison rows. Each section returns rows with {field, parent, clone, equal, diffKind, diffNote}.
const comparisonRows = computed(() => {
  if (!parentData.value || !cloneData.value) return []
  return buildAllRows(parentData.value, cloneData.value)
})

const summary = computed(() => {
  const rows = comparisonRows.value
  return {
    total: rows.length,
    matching: rows.filter(r => r.equal).length,
    different: rows.filter(r => !r.equal).length,
  }
})

const filteredSections = computed(() => {
  const sections = groupRowsBySection(comparisonRows.value)
  return sections.map(s => ({
    ...s,
    visibleRows: showOnlyDiffs.value ? s.rows.filter(r => !r.equal) : s.rows,
    diffsInSection: s.rows.filter(r => !r.equal).length,
  })).filter(s => !showOnlyDiffs.value || s.visibleRows.length > 0)
})

onMounted(async () => {
  try {
    const result = await getInterfaces()
    allInterfaces.value = Array.isArray(result) ? result : (result?.interfaces || result?.data || [])
  } catch (err) {
    errorMessage.value = `Failed to load interfaces: ${err.message || err}`
  }
})

const runCompare = async () => {
  if (!canCompare.value) return
  isLoading.value = true
  errorMessage.value = ''
  try {
    // Interface-meta API embeds nothing peer-related → fetch peers separately.
    // /api/v1/peers returns all peers in DB; filter by interface_id client-side.
    // (Backend's interface_id query param is ignored as of v0.8.4.39.)
    const [pIface, cIface, allPeers] = await Promise.all([
      getInterface(selectedParentId.value),
      getInterface(selectedCloneId.value),
      apiRequest('/api/v1/peers', { method: 'GET' }),
    ])

    const peersArr = Array.isArray(allPeers) ? allPeers : (allPeers?.data || allPeers?.peers || [])
    const parentMeta = pIface?.interface || pIface?.data || pIface || {}
    const cloneMeta = cIface?.interface || cIface?.data || cIface || {}

    parentData.value = {
      ...parentMeta,
      peers: peersArr.filter(p => Number(p.interface_id) === Number(selectedParentId.value)),
    }
    cloneData.value = {
      ...cloneMeta,
      peers: peersArr.filter(p => Number(p.interface_id) === Number(selectedCloneId.value)),
    }
  } catch (err) {
    errorMessage.value = `Failed to fetch peer data: ${err.message || err}`
  } finally {
    isLoading.value = false
  }
}

const formatValue = (v) => {
  if (v === null || v === undefined || v === '') return '—'
  if (typeof v === 'boolean') return v ? 'true' : 'false'
  if (Array.isArray(v)) return v.length === 0 ? '[]' : v.join(', ')
  if (typeof v === 'object') return JSON.stringify(v)
  return String(v)
}

const valuesEqual = (a, b) => {
  if (a === b) return true
  if (a === null || a === undefined) a = ''
  if (b === null || b === undefined) b = ''
  if (Array.isArray(a) && Array.isArray(b)) {
    if (a.length !== b.length) return false
    const sa = [...a].sort()
    const sb = [...b].sort()
    return sa.every((x, i) => x === sb[i])
  }
  if (typeof a === 'object' && typeof b === 'object') return JSON.stringify(a) === JSON.stringify(b)
  return String(a) === String(b)
}

const diffNoteFor = (parent, clone) => {
  if (Array.isArray(parent) && Array.isArray(clone)) {
    const pa = new Set(parent.map(String))
    const cl = new Set(clone.map(String))
    const onlyParent = [...pa].filter(x => !cl.has(x))
    const onlyClone = [...cl].filter(x => !pa.has(x))
    const parts = []
    if (onlyParent.length) parts.push(`only in parent: ${onlyParent.slice(0, 3).join(', ')}${onlyParent.length > 3 ? '…' : ''}`)
    if (onlyClone.length) parts.push(`only in clone: ${onlyClone.slice(0, 3).join(', ')}${onlyClone.length > 3 ? '…' : ''}`)
    return parts.join(' | ')
  }
  return `parent=${formatValue(parent)} clone=${formatValue(clone)}`
}

const buildRow = (field, parent, clone, sectionName) => {
  const equal = valuesEqual(parent, clone)
  let diffKind = 'differs'
  if (!equal) {
    if (parent === null || parent === undefined || parent === '') diffKind = 'added in clone'
    else if (clone === null || clone === undefined || clone === '') diffKind = 'removed in clone'
    else if (Array.isArray(parent) && Array.isArray(clone)) diffKind = 'list differs'
    else diffKind = 'value differs'
  }
  return {
    field,
    parent,
    clone,
    equal,
    diffKind,
    diffNote: equal ? '' : diffNoteFor(parent, clone),
    section: sectionName,
  }
}

// Peer-row fields to compare. All keys match the /api/v1/peers JSON response.
// Matched per peer-pair across both interfaces. List-valued fields use Set
// compare and label onlyParent / onlyClone in the tooltip.
const PEER_FIELDS = [
  'peer_name',
  'public_key',
  'allowed_ips',
  'client_allowed_ips',
  'wg_interface_ip',
  'endpoint',
  'persistent_keepalive',
  'is_connected',
  'health_status',
  'dns_only',
  'in_config_file',
  'peer_type',
  'peer_networks',
  'server_networks',
  'latency_ms',
  'mtu_warning',
  'last_handshake_time',
]

const buildAllRows = (parent, clone) => {
  const rows = []
  const parentPeers = Array.isArray(parent.peers) ? parent.peers : []
  const clonePeers = Array.isArray(clone.peers) ? clone.peers : []

  // Match peers by name first (deterministic for clone workflow where
  // peer-names are typically preserved but pubkeys may diverge). Fall back
  // to pubkey-match for peers without a usable name. Track which clone peers
  // got matched so unmatched ones surface as "only in clone".
  const matchedCloneIdx = new Set()

  for (const pPeer of parentPeers) {
    const name = pPeer.peer_name || ''
    let cPeer = null
    let cIdx = -1
    if (name) {
      cIdx = clonePeers.findIndex(c => (c.peer_name || '') === name)
    }
    if (cIdx === -1) {
      const pk = pPeer.public_key || pPeer.peer_public_key
      if (pk) cIdx = clonePeers.findIndex(c => (c.public_key || c.peer_public_key) === pk)
    }
    if (cIdx !== -1) {
      cPeer = clonePeers[cIdx]
      matchedCloneIdx.add(cIdx)
    }
    rows.push(...peerRowsFor(pPeer, cPeer))
  }

  // Clone peers without parent counterpart
  for (let i = 0; i < clonePeers.length; i++) {
    if (matchedCloneIdx.has(i)) continue
    rows.push(...peerRowsFor(null, clonePeers[i]))
  }

  return rows
}

const peerRowsFor = (pPeer, cPeer) => {
  const peerLabel = (pPeer?.peer_name || cPeer?.peer_name
    || (pPeer?.public_key || cPeer?.public_key || '').slice(0, 16) || '(unnamed)')
  let sectionLabel = `Peer: ${peerLabel}`
  if (!pPeer) sectionLabel += '  — only in clone'
  else if (!cPeer) sectionLabel += '  — only in parent'

  return PEER_FIELDS.map(f => buildRow(f, pPeer?.[f] ?? null, cPeer?.[f] ?? null, sectionLabel))
}

const groupRowsBySection = (rows) => {
  const map = new Map()
  for (const r of rows) {
    if (!map.has(r.section)) map.set(r.section, { name: r.section, label: r.section, rows: [] })
    map.get(r.section).rows.push(r)
  }
  return Array.from(map.values())
}
</script>

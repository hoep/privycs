<template>
  <div>
    <!-- Agent + Interface Selection -->
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <!-- Left: Target Selection -->
      <div class="bg-surface border border-border rounded-xl p-5">
        <h3 class="text-sm font-semibold text-text mb-3">Select Targets</h3>

        <!-- Agent Selector (Menu dropdown like /users filter) -->
        <Menu as="div" class="relative mb-3">
          <MenuButton class="inline-flex w-full justify-center items-center gap-x-2 rounded-lg bg-surface px-4 py-3 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-hover transition-colors">
            <ServerIcon class="size-5 text-primary-600 dark:text-primary-400" />
            {{ selectedAgent || 'Select Agent...' }}
            <ChevronUpDownIcon class="ml-auto size-5 text-text-tertiary" />
          </MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute z-10 mt-2 w-full origin-top rounded-lg bg-surface border border-border shadow-lg">
              <div class="py-1.5">
                <MenuItem v-for="agent in sortedAgents" :key="agent.id" v-slot="{ active }">
                  <button @click="selectedAgent = agent.id; loadInterfaces()"
                    :class="[active ? 'bg-[rgba(0,205,171,0.12)]' : '', selectedAgent === agent.id ? 'font-semibold' : '', 'flex items-center px-4 py-3 text-sm w-full text-left text-text']">
                    <ServerIcon class="mr-3 size-5 text-primary-600 dark:text-primary-400" />
                    {{ agent.id }}
                    <CheckIcon v-if="selectedAgent === agent.id" class="ml-auto size-4 text-primary-600" />
                  </button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>

        <!-- Search -->
        <div class="relative mb-3">
          <MagnifyingGlassIcon class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-text-tertiary" />
          <input v-model="search" type="text" placeholder="Filter interfaces/peers..."
            class="w-full rounded-lg border-0 py-2.5 pl-9 pr-3 text-sm text-text ring-1 ring-inset ring-border bg-background focus:ring-2 focus:ring-primary-600" />
        </div>

        <!-- Quick Actions -->
        <div class="flex gap-3 mb-3">
          <button @click="selectAll" class="text-xs text-primary-600 hover:text-[var(--teal)] font-medium">Select All</button>
          <button @click="selectConnected" class="text-xs text-primary-600 hover:text-[var(--teal)] font-medium">Connected Only</button>
          <button @click="selectedTargets = []" class="text-xs text-text-tertiary hover:text-text-secondary font-medium">Clear</button>
        </div>

        <!-- Interface/Peer List -->
        <div v-if="loadingInterfaces" class="py-8 text-center">
          <div class="animate-spin w-6 h-6 border-2 border-primary-600 border-t-transparent rounded-full mx-auto" />
        </div>
        <div v-else v-scroll-hint class="space-y-1 max-h-[400px] overflow-y-auto">
          <div v-for="iface in filteredInterfaces" :key="iface.id">
            <div class="flex items-center gap-2 py-1.5 px-2 rounded bg-surface-secondary text-xs font-semibold text-text-secondary uppercase tracking-wider">
              <span>{{ iface.name }}</span>
              <span class="text-text-tertiary font-normal normal-case">MTU {{ iface.client_mtu || iface.mtu || '?' }}</span>
            </div>
            <label v-for="peer in iface.peers" :key="peer.id"
              class="flex items-center gap-2 py-1.5 px-2 hover:bg-surface-hover rounded cursor-pointer"
              :class="search && !matchesSearch(peer) ? 'hidden' : ''">
              <AppCheckbox
                :model-value="isTargetSelected(makePeerTarget(iface, peer))"
                @update:model-value="toggleTarget(makePeerTarget(iface, peer))"
                @click.stop
              />
              <span class="w-2 h-2 rounded-full flex-shrink-0" :class="peer.is_connected ? 'bg-success-500' : 'bg-border-secondary'" />
              <span class="text-sm text-text truncate">{{ peer.name }}</span>
            </label>
          </div>
          <p v-if="interfaces.length === 0 && selectedAgent" class="text-sm text-text-tertiary text-center py-4">No interfaces found</p>
        </div>

        <!-- Start Button -->
        <button @click="startDiscovery" :disabled="selectedTargets.length === 0 || running"
          class="mt-4 w-full py-2.5 px-4 rounded-lg text-sm font-semibold text-white bg-primary-600 hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors">
          {{ running ? `Testing ${completedCount}/${selectedTargets.length}...` : `Test ${selectedTargets.length} Target${selectedTargets.length !== 1 ? 's' : ''}` }}
        </button>
      </div>

      <!-- Middle + Right: Results -->
      <div class="lg:col-span-2 space-y-4">

        <!-- Interface Recommendations Panel -->
        <div v-if="recommendations.length > 0" class="bg-surface border border-border rounded-xl overflow-hidden">
          <div class="px-4 py-3 bg-surface-secondary border-b border-border">
            <h3 class="text-sm font-semibold text-text">Interface MTU Configuration</h3>
          </div>
          <div class="divide-y divide-border">
            <div v-for="rec in recommendations" :key="rec.interface_name" class="px-4 py-3">
              <div class="flex items-center justify-between mb-1">
                <div class="flex items-center gap-2">
                  <span class="text-sm font-semibold text-text">{{ rec.interface_name }}</span>
                  <span class="text-xs px-1.5 py-0.5 rounded bg-surface-tertiary text-text-secondary">{{ rec.interface_role }}</span>
                  <span class="text-xs px-1.5 py-0.5 rounded bg-surface-tertiary text-text-tertiary">{{ rec.encapsulation_info }}</span>
                </div>
                <div class="flex items-center gap-3">
                  <span class="text-xs text-text-tertiary">Server: <span class="font-mono font-semibold text-text">{{ rec.current_mtu }}</span></span>
                  <span v-if="rec.client_mtu" class="text-xs text-text-tertiary">Client: <span class="font-mono font-semibold text-text">{{ rec.client_mtu }}</span></span>
                  <span v-if="rec.needs_fix" class="text-xs font-medium text-warning-600">Mismatch</span>
                  <button v-if="rec.needs_fix" @click="fixMTU(rec)" :disabled="fixingMTU === rec.interface_name"
                    class="px-2.5 py-1 text-xs font-medium text-white bg-warning-600 hover:bg-warning-700 rounded-md disabled:opacity-50 transition-colors">
                    {{ fixingMTU === rec.interface_name ? 'Fixing...' : `Fix to ${rec.recommended_mtu}` }}
                  </button>
                  <span v-else class="text-xs font-medium text-success-600">OK</span>
                </div>
              </div>
              <p class="text-xs text-text-tertiary leading-relaxed">{{ rec.explanation }}</p>
            </div>
          </div>
        </div>

        <!-- Discovery Recommendation Banner -->
        <div v-if="recommendation" class="bg-primary-50 dark:bg-primary-900/20 border border-primary-200 dark:border-primary-800 rounded-xl p-4 flex items-start gap-3">
          <LightBulbIcon class="w-5 h-5 text-primary-600 dark:text-primary-400 mt-0.5 flex-shrink-0" />
          <div>
            <p class="text-sm font-semibold text-primary-800 dark:text-primary-200">Discovered Optimal MTU: {{ recommendation.mtu }}</p>
            <p class="text-xs text-primary-700 dark:text-primary-300 mt-0.5">{{ recommendation.reason }}</p>
          </div>
        </div>

        <!-- Live Progress Cards -->
        <div v-if="running || results.length > 0" class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div v-for="result in results" :key="result.target_id"
            class="bg-surface border border-border rounded-xl p-4">
            <div class="flex items-center justify-between mb-2">
              <span class="text-sm font-semibold text-text truncate">{{ result.name }}</span>
              <span v-if="result.status" class="text-xs font-medium px-2 py-0.5 rounded-full"
                :class="{
                  'bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-400': result.status === 'optimal',
                  'bg-warning-100 text-warning-700 dark:bg-warning-900/30 dark:text-warning-400': result.status === 'acceptable',
                  'bg-danger-100 text-danger-700 dark:bg-danger-900/30 dark:text-danger-400': result.status === 'problematic' || result.status === 'failed' || result.status === 'unreachable',
                }">
                {{ result.status }}
              </span>
            </div>

            <!-- Progress bar -->
            <div v-if="!result.discovered_mtu" class="mb-2">
              <div class="h-1.5 bg-surface-tertiary rounded-full overflow-hidden">
                <div class="h-full bg-primary-600 rounded-full transition-all duration-300"
                  :style="{ width: (result.progress || 0) + '%' }" />
              </div>
              <p class="text-xs text-text-tertiary mt-1">{{ result.message || 'Waiting...' }}</p>
            </div>

            <!-- Final result -->
            <div v-else>
              <div class="flex items-end gap-4">
                <div>
                  <p class="text-3xl font-bold text-text">{{ result.discovered_mtu }}</p>
                  <p class="text-xs text-text-tertiary">Path MTU</p>
                </div>
                <div>
                  <p class="text-lg font-bold text-primary-600 dark:text-primary-400">{{ calcOptimalMTU(result) }}</p>
                  <p class="text-xs text-text-tertiary">{{ optimalMTULabel(result) }}</p>
                </div>
                <div class="text-right ml-auto">
                  <p class="text-sm font-mono" :class="result.delta > 0 ? 'text-success-600' : result.delta < 0 ? 'text-danger-600' : 'text-text-secondary'">
                    {{ result.delta > 0 ? '+' : '' }}{{ result.delta }}
                  </p>
                  <p class="text-xs text-text-tertiary">vs config {{ result.config_mtu }}</p>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Results Table -->
        <div v-if="completedResults.length > 0" class="bg-surface border border-border rounded-xl overflow-hidden">
          <table class="w-full text-sm">
            <thead class="bg-surface-secondary">
              <tr>
                <th class="px-4 py-2.5 text-left text-xs font-semibold text-text-secondary uppercase">Target</th>
                <th class="px-4 py-2.5 text-left text-xs font-semibold text-text-secondary uppercase">Config MTU</th>
                <th class="px-4 py-2.5 text-left text-xs font-semibold text-text-secondary uppercase">Path MTU</th>
                <th class="px-4 py-2.5 text-left text-xs font-semibold text-text-secondary uppercase">Recommended</th>
                <th class="px-4 py-2.5 text-left text-xs font-semibold text-text-secondary uppercase">Delta</th>
                <th class="px-4 py-2.5 text-left text-xs font-semibold text-text-secondary uppercase">Status</th>
                <th class="px-4 py-2.5 text-left text-xs font-semibold text-text-secondary uppercase">Time</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border">
              <tr v-for="r in completedResults" :key="r.target_id" class="hover:bg-surface-hover">
                <td class="px-4 py-2.5 text-text font-medium">{{ r.name }}</td>
                <td class="px-4 py-2.5 text-text-secondary font-mono">{{ r.config_mtu }}</td>
                <td class="px-4 py-2.5 text-text font-mono font-semibold">{{ r.discovered_mtu }}</td>
                <td class="px-4 py-2.5 text-primary-600 dark:text-primary-400 font-mono font-semibold">{{ calcOptimalMTU(r) }}</td>
                <td class="px-4 py-2.5 font-mono" :class="r.delta > 0 ? 'text-success-600' : r.delta < 0 ? 'text-danger-600' : 'text-text-secondary'">
                  {{ r.delta > 0 ? '+' : '' }}{{ r.delta }}
                </td>
                <td class="px-4 py-2.5">
                  <span class="text-xs font-medium px-2 py-0.5 rounded-full"
                    :class="{
                      'bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-400': r.status === 'optimal',
                      'bg-warning-100 text-warning-700 dark:bg-warning-900/30 dark:text-warning-400': r.status === 'acceptable',
                      'bg-danger-100 text-danger-700 dark:bg-danger-900/30 dark:text-danger-400': r.status === 'problematic' || r.status === 'unreachable',
                    }">{{ r.status }}</span>
                </td>
                <td class="px-4 py-2.5 text-text-tertiary text-xs">{{ r.duration_ms }}ms</td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Empty State -->
        <div v-if="!running && results.length === 0" class="bg-surface border border-border rounded-xl p-12 text-center">
          <SignalIcon class="w-12 h-12 mx-auto text-text-tertiary mb-3" />
          <p class="text-text-secondary font-medium">Select an agent and targets to begin MTU discovery</p>
          <p class="text-sm text-text-tertiary mt-1">Sends ICMP probes with Don't Fragment flag to find the maximum packet size per path</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import { ServerIcon, ChevronUpDownIcon, CheckIcon, MagnifyingGlassIcon, SignalIcon, LightBulbIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useWebSocket } from '@/composables/useWebSocket'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'

const { on } = useWebSocket()

const agents = ref([])
const selectedAgent = ref('')
const interfaces = ref([])
const loadingInterfaces = ref(false)
const recommendations = ref([])
const fixingMTU = ref('')
const selectedTargets = ref([])
const search = ref('')
const running = ref(false)
const results = ref([])
const requestId = ref('')

// Alphabetically sorted copy for the agent picker dropdown
const sortedAgents = computed(() =>
  [...agents.value].sort((a, b) =>
    String(a.id ?? '').localeCompare(String(b.id ?? ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

const filteredInterfaces = computed(() => {
  if (!search.value) return interfaces.value
  const q = search.value.toLowerCase()
  return interfaces.value.map(iface => ({
    ...iface,
    peers: iface.peers.filter(p => p.name.toLowerCase().includes(q) || (p.allowed_ips || '').includes(q))
  })).filter(iface => iface.peers.length > 0 || iface.name.toLowerCase().includes(q))
})

const completedCount = computed(() => results.value.filter(r => r.discovered_mtu).length)
const completedResults = computed(() => results.value.filter(r => r.discovered_mtu || r.status === 'unreachable'))

// Calculate recommended client MTU from discovered tunnel MTU based on interface role
//
// Key insight: The MTU Discovery pings INSIDE the tunnel. The discovered value
// IS the tunnel capacity. For normal clients, the client MTU equals the discovered
// value (the WG overhead is handled by the tunnel, not the application).
//
// For overlay providers, the discovered value is the OUTER tunnel capacity.
// Shielded clients need: discovered - 60 (inner WG overhead) - 20 (safety margin)
// because their packets go through TWO WireGuard tunnels.
function calcOptimalMTU(result) {
  if (!result.discovered_mtu) return '-'
  const role = result.interface_role || 'server'

  if (role === 'overlay_providers') {
    // Provider tunnel: discovered is outer tunnel capacity
    // Shielded client MTU = discovered - 60 (inner WG) - 20 (safety)
    return Math.max(1280, result.discovered_mtu - 80)
  }
  // Normal/routing/overlay_clients: discovered IS the correct client MTU
  // The WG overhead is added OUTSIDE the tunnel by the WireGuard kernel module
  return result.discovered_mtu
}

// Human-readable label for the optimal MTU column
function optimalMTULabel(result) {
  const role = result.interface_role || 'server'
  if (role === 'overlay_providers') return 'Shielded Client MTU'
  return 'Recommended MTU'
}

// Recommendation based on lowest discovered MTU across all results
const recommendation = computed(() => {
  const completed = completedResults.value.filter(r => r.discovered_mtu > 0)
  if (completed.length === 0) return null

  // Group by role for more accurate recommendations
  const clientPeers = completed.filter(r => !['overlay_providers', 'routing'].includes(r.interface_role))
  const providerPeers = completed.filter(r => r.interface_role === 'overlay_providers')

  // For provider peers: the relevant metric is the client MTU
  if (providerPeers.length > 0 && clientPeers.length === 0) {
    const lowestProvider = Math.min(...providerPeers.map(r => r.discovered_mtu))
    const clientMTU = Math.max(1280, lowestProvider - 80)
    return { mtu: clientMTU, reason: `Lowest provider tunnel MTU is ${lowestProvider}. Recommended shielded client MTU: ${clientMTU} (${lowestProvider} - 60 inner WG - 20 safety). Provider interface MTU ${lowestProvider} is correct.` }
  }

  // For client peers: discovered tunnel MTU IS the correct client MTU
  const lowestPath = Math.min(...clientPeers.length > 0 ? clientPeers.map(r => r.discovered_mtu) : completed.map(r => r.discovered_mtu))
  const currentConfig = (clientPeers.length > 0 ? clientPeers[0] : completed[0])?.config_mtu || 1420

  if (lowestPath === currentConfig) {
    return { mtu: lowestPath, reason: `Tunnel MTU ${lowestPath} matches client configuration (${currentConfig}). No changes needed.` }
  }
  if (lowestPath < currentConfig) {
    return { mtu: lowestPath, reason: `Tunnel supports max ${lowestPath} bytes but client config is ${currentConfig}. Reduce client MTU to ${lowestPath} to avoid fragmentation.` }
  }
  return { mtu: currentConfig, reason: `Tunnel supports ${lowestPath} bytes, client config is ${currentConfig}. Configuration is safe (${lowestPath - currentConfig} bytes headroom).` }
})

function matchesSearch(peer) {
  if (!search.value) return true
  const q = search.value.toLowerCase()
  return peer.name.toLowerCase().includes(q) || (peer.allowed_ips || '').includes(q)
}

function isTargetSelected(target) {
  return selectedTargets.value.some(t => t.id === target.id)
}
function toggleTarget(target) {
  const idx = selectedTargets.value.findIndex(t => t.id === target.id)
  if (idx === -1) {
    selectedTargets.value.push(target)
  } else {
    selectedTargets.value.splice(idx, 1)
  }
}
function makePeerTarget(iface, peer) {
  const ip = peer.ping_target || (peer.allowed_ips || '').split(',')[0].split('/')[0].trim()
  const proto = iface.protocol || 'wireguard'
  // Only use source_if for non-overlay WireGuard interfaces
  // Overlay clients (shielded) and OpenVPN/IPSec: ping without interface binding
  const isOverlay = (iface.role || '').includes('overlay')
  const sourceIf = (proto === 'wireguard' && !peer.namespace && !isOverlay) ? iface.name : ''
  return {
    id: `${proto}-${peer.id}`,
    name: peer.name,
    target_ip: ip || '1.1.1.1',
    target_ip_alt: peer.ping_target_alt || '',
    namespace: peer.namespace || '',
    source_if: sourceIf,
    ipv6: ip.includes(':'),
    config_mtu: iface.client_mtu || iface.mtu || 1420,
    interface_role: iface.role || 'server',
    interface_mtu: iface.mtu || 1420,
    protocol: proto,
  }
}

function selectAll() {
  selectedTargets.value = []
  interfaces.value.forEach(iface => {
    iface.peers.forEach(peer => {
      selectedTargets.value.push(makePeerTarget(iface, peer))
    })
  })
}

function selectConnected() {
  selectedTargets.value = []
  interfaces.value.forEach(iface => {
    iface.peers.forEach(peer => {
      if (peer.is_connected) {
        selectedTargets.value.push(makePeerTarget(iface, peer))
      }
    })
  })
}

async function loadAgents() {
  try {
    const data = await apiRequest('/api/servers')
    agents.value = data || []
  } catch { agents.value = [] }
}

async function loadRecommendations() {
  if (!selectedAgent.value) { recommendations.value = []; return }
  try {
    const data = await apiRequest(`/api/v1/tools/mtu-discovery/${selectedAgent.value}/recommendations`)
    recommendations.value = data.recommendations || []
  } catch { recommendations.value = [] }
}

async function fixMTU(rec) {
  fixingMTU.value = rec.interface_name
  try {
    await apiRequest(`/api/v1/tools/mtu-discovery/${selectedAgent.value}/fix-mtu`, {
      method: 'PUT',
      data: { interface_name: rec.interface_name, new_mtu: rec.recommended_mtu }
    })
    await loadRecommendations()
    await loadInterfaces()
  } catch (e) {
    console.error('MTU fix failed:', e)
  } finally {
    fixingMTU.value = ''
  }
}

async function loadInterfaces() {
  if (!selectedAgent.value) { interfaces.value = []; return }
  loadingInterfaces.value = true
  try {
    const [ifData] = await Promise.all([
      apiRequest(`/api/v1/tools/mtu-discovery/${selectedAgent.value}/interfaces`),
      loadRecommendations()
    ])
    interfaces.value = ifData.interfaces || []
  } catch { interfaces.value = [] }
  finally { loadingInterfaces.value = false }
}

async function startDiscovery() {
  if (selectedTargets.value.length === 0 || !selectedAgent.value) return
  running.value = true
  results.value = selectedTargets.value.map(t => ({ target_id: t.id, name: t.name, config_mtu: t.config_mtu, interface_role: t.interface_role, interface_mtu: t.interface_mtu, progress: 0, message: 'Queued...' }))

  try {
    const data = await apiRequest(`/api/v1/tools/mtu-discovery/${selectedAgent.value}/start`, {
      method: 'POST',
      data: { targets: selectedTargets.value }
    })
    requestId.value = data.request_id
  } catch (e) {
    running.value = false
    console.error('MTU Discovery failed:', e)
  }
}

const unsubProgress = on('mtu_discovery_progress', (data) => {
  if (!data || data.request_id !== requestId.value) return
  const idx = results.value.findIndex(r => r.target_id === data.target_id)
  if (idx >= 0) {
    results.value[idx].progress = Math.round((data.step / data.total_steps) * 100)
    results.value[idx].message = data.message
  }
})

const unsubResult = on('mtu_discovery_result', (data) => {
  if (!data || data.request_id !== requestId.value) return
  const idx = results.value.findIndex(r => r.target_id === data.target_id)
  if (idx >= 0) {
    results.value[idx] = { ...results.value[idx], ...data, progress: 100 }
  }
})

const unsubComplete = on('mtu_discovery_complete', (data) => {
  if (!data || data.request_id !== requestId.value) return
  running.value = false
})

onMounted(loadAgents)
onUnmounted(() => {
  if (unsubProgress) unsubProgress()
  if (unsubResult) unsubResult()
  if (unsubComplete) unsubComplete()
})
</script>

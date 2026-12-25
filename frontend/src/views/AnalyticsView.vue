<template>
  <div class="min-h-screen">
    <!-- Modern Clean Header -->
    <div>
      <div>
        <div class="phead">
          <div>
            <span class="k">[ ANALYTICS CENTER ]</span>
            <h1>Analytics Center</h1>
            <p class="sub">Monitor metrics, trends, and insights across your infrastructure</p>
          </div>
          <div class="flex items-center space-x-2">
            <button
              @click="refreshData"
              :disabled="isRefreshing"
              class="inline-flex items-center px-3 py-1.5 bg-surface border border-border rounded-lg text-xs font-medium text-text hover:bg-surface-tertiary transition-colors"
            >
              <ArrowPathIcon :class="['h-3.5 w-3.5 mr-1.5', isRefreshing && 'animate-spin']" />
              Refresh
            </button>
          </div>
        </div>

        <!-- Section tabs (icon-chip + teal underline) -->
        <div class="sectabs mt-6">
          <button class="sectab" :class="{ on: activeTab === 'security' }" @click="activeTab = 'security'">
            <span class="si"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/></svg></span>Security Analytics
          </button>
          <button class="sectab" :class="{ on: activeTab === 'network' }" @click="activeTab = 'network'">
            <span class="si"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18"/></svg></span>Network Analytics
          </button>
          <button class="sectab" :class="{ on: activeTab === 'vpn' }" @click="activeTab = 'vpn'">
            <span class="si"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="5" y="11" width="14" height="10" rx="2"/><path d="M8 11V7a4 4 0 1 1 8 0v4"/></svg></span>VPN Analytics
          </button>
          <button class="sectab" :class="{ on: activeTab === 'peers' }" @click="activeTab = 'peers'">
            <span class="si"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="9" cy="8" r="3"/><circle cx="17" cy="10" r="2.4"/><path d="M3 19c0-3 2.5-5 6-5M14 19c0-2 1.3-3.5 3.5-3.5"/></svg></span>Peer Analytics
          </button>
          <button class="sectab" :class="{ on: activeTab === 'fragmentation' }" @click="activeTab = 'fragmentation'">
            <span class="si"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 3l9 16H3z"/><path d="M12 10v4M12 17h.01"/></svg></span>Fragmentation
          </button>
          <button class="sectab" :class="{ on: activeTab === 'live-traffic' }" @click="activeTab = 'live-traffic'">
            <span class="si"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M4 7h13l-3-3M20 17H7l3 3"/></svg></span>Live Traffic
          </button>
          <button class="sectab" :class="{ on: activeTab === 'live-attacks' }" @click="activeTab = 'live-attacks'">
            <span class="si"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/><path d="M12 8v5M12 16h.01"/></svg></span>Attacks Live
          </button>
        </div>
      </div>
    </div>

    <div class="pb-8">
      <!-- Loading State -->
      <div v-if="isLoading" class="flex items-center justify-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-secondary-600"></div>
      </div>

      <template v-else>
        <!-- Security Analytics Tab -->
        <div v-show="activeTab === 'security'">
          <SecurityAnalyticsTab
            :agents="agents"
            :selected-agent="selectedAgent"
            :refresh-token="refreshToken"
            @agent-changed="handleAgentChange"
          />
        </div>

        <!-- Network Analytics Tab -->
        <div v-show="activeTab === 'network'">
          <NetworkAnalyticsTab
            v-if="selectedAgent"
            :agent-id="selectedAgent"
            :agents="agents"
            :selected-agent="selectedAgent"
            :refresh-token="refreshToken"
            @agent-changed="handleAgentChange"
          />
          <div v-else class="bg-surface rounded-xl shadow-sm border border-border p-8">
            <div class="text-center">
              <GlobeAltIcon class="mx-auto h-12 w-12 text-text-tertiary" />
              <h3 class="mt-2 text-sm font-semibold text-text">No Agent Selected</h3>
              <p class="mt-1 text-sm text-text-secondary">Please select an agent to view network analytics</p>
            </div>
          </div>
        </div>

        <!-- VPN Analytics Tab -->
        <div v-show="activeTab === 'vpn'">
          <VpnAnalyticsTab
            v-if="selectedAgent"
            :agent-id="selectedAgent"
            :agents="agents"
            :selected-agent="selectedAgent"
            :refresh-token="refreshToken"
            @agent-changed="handleAgentChange"
          />
          <div v-else class="bg-surface rounded-xl shadow-sm border border-border p-8">
            <div class="text-center">
              <LockClosedIcon class="mx-auto h-12 w-12 text-text-tertiary" />
              <h3 class="mt-2 text-sm font-semibold text-text">No Agent Selected</h3>
              <p class="mt-1 text-sm text-text-secondary">Please select an agent to view VPN analytics</p>
            </div>
          </div>
        </div>

        <!-- Peer Analytics Tab -->
        <div v-show="activeTab === 'peers'">
          <PeerAnalyticsTab
            v-if="selectedAgent"
            :agent-id="selectedAgent"
            :agents="agents"
            :selected-agent="selectedAgent"
            :refresh-token="refreshToken"
            @agent-changed="handleAgentChange"
          />
          <div v-else class="bg-surface rounded-xl shadow-sm border border-border p-8">
            <div class="text-center">
              <UserGroupIcon class="mx-auto h-12 w-12 text-text-tertiary" />
              <h3 class="mt-2 text-sm font-semibold text-text">No Agent Selected</h3>
              <p class="mt-1 text-sm text-text-secondary">Please select an agent to view peer analytics</p>
            </div>
          </div>
        </div>

        <!-- Fragmentation Analytics Tab -->
        <div v-show="activeTab === 'fragmentation'">
          <FragmentationAnalyticsTab
            v-if="selectedAgent"
            :agent-id="selectedAgent"
            :agents="agents"
            :selected-agent="selectedAgent"
            :refresh-token="refreshToken"
            @agent-changed="handleAgentChange"
          />
          <div v-else class="bg-surface rounded-xl shadow-sm border border-border p-8">
            <div class="text-center">
              <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-text-tertiary" />
              <h3 class="mt-2 text-sm font-semibold text-text">No Agent Selected</h3>
              <p class="mt-1 text-sm text-text-secondary">Please select an agent to view fragmentation analytics</p>
            </div>
          </div>
        </div>

        <!-- Live funnels (mounted only while open, so they poll only then) -->
        <LiveTrafficAnalyticsTab v-if="activeTab === 'live-traffic'" />
        <LiveAttackAnalyticsTab v-if="activeTab === 'live-attacks'" />
      </template>
    </div>
  </div>

</template>

<script setup>
import { tr } from '@/i18n'
import { ref, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ChartBarIcon, ArrowPathIcon, ShieldCheckIcon, GlobeAltIcon, LockClosedIcon, UserGroupIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import SecurityAnalyticsTab from '@/components/analytics/SecurityAnalyticsTab.vue'
import NetworkAnalyticsTab from '@/components/analytics/NetworkAnalyticsTab.vue'
import VpnAnalyticsTab from '@/components/analytics/VpnAnalyticsTab.vue'
import PeerAnalyticsTab from '@/components/analytics/PeerAnalyticsTab.vue'
import FragmentationAnalyticsTab from '@/components/analytics/FragmentationAnalyticsTab.vue'
import LiveTrafficAnalyticsTab from '@/components/analytics/LiveTrafficAnalyticsTab.vue'
import LiveAttackAnalyticsTab from '@/components/analytics/LiveAttackAnalyticsTab.vue'
import { apiRequest } from '@/config/api'

// Active tab (URL-synced via child route path)
const route = useRoute()
const router = useRouter()
const analyticsTabs2 = ['security', 'network', 'vpn', 'peers', 'fragmentation', 'live-traffic', 'live-attacks']
const getTabFromPath = () => {
  const segment = route.path.split('/').filter(Boolean).pop() || ''
  return analyticsTabs2.includes(segment) ? segment : 'security'
}
const activeTab = ref(getTabFromPath())
watch(activeTab, (newTab) => {
  const targetPath = `/analytics/${newTab}`
  if (route.path !== targetPath) router.replace(targetPath)
})
watch(() => route.path, () => {
  const tab = getTabFromPath()
  if (tab !== activeTab.value) activeTab.value = tab
})
const isLoading = ref(true)
const isRefreshing = ref(false)
// Changes with every refresh; the tabs load again.
const refreshToken = ref(0)
const agents = ref([])
const selectedAgent = ref(null)

// Tabs configuration
const analyticsTabs = [
  {
    id: 'security',
    name: tr('Security Analytics'),
    icon: ShieldCheckIcon
  },
  {
    id: 'network',
    name: tr('Network Analytics'),
    icon: GlobeAltIcon
  },
  {
    id: 'vpn',
    name: tr('VPN Analytics'),
    icon: LockClosedIcon
  },
  {
    id: 'peers',
    name: tr('Peer Analytics'),
    icon: UserGroupIcon
  },
  {
    id: 'fragmentation',
    name: tr('Fragmentation'),
    icon: ExclamationTriangleIcon
  }
]

// Load agents from API
async function loadAgents() {
  try {
    const response = await apiRequest('/api/v1/agents')
    // Exclude only the VIRTUAL pseudo-agent by id (privycs-system / system-agent):
    // it carries the gateway host's metrics for the dashboard, not a real VPN site.
    //
    // NOT `!a.is_system_agent`: that flag is also true for a REAL agent co-located
    // with the gateway (agent-privycs-dev runs on the gateway host, so it is marked
    // is_system_agent + hybrid). The backend's /api/v1/agents already drops the true
    // pseudo-agent (Conn == nil) and deliberately keeps the co-located real one --
    // see GetConnectedAgents(). Re-filtering on the flag here dropped that real agent
    // from every analytics tab, which is exactly the client-side regression the
    // backend comment warns against.
    agents.value = (response || []).filter(a =>
      a.id !== 'privycs-system' && a.id !== 'system-agent')

    // Keep the selected site; select the first one if there is none.
    if (!agents.value.some(a => a.id === selectedAgent.value)) {
      selectedAgent.value = agents.value[0]?.id ?? null
    }
  } catch (error) {
    console.error('Failed to load agents:', error)
    agents.value = []
  }
}

// Refresh data
async function refreshData() {
  isRefreshing.value = true
  try {
    await loadAgents()
    refreshToken.value++
  } finally {
    isRefreshing.value = false
  }
}

// Handle agent selection change
function handleAgentChange(agentId) {
  selectedAgent.value = agentId
}

// Initialize on mount
onMounted(async () => {
  await loadAgents()
  isLoading.value = false
})
</script>

<style scoped>
.sectabs {
  display: flex;
  gap: 2px;
  border-bottom: 1px solid var(--line);
  margin-bottom: 28px; /* standard tabs->content gap (matches SecurityView) so the
                          subpage content doesn't stick to the tabs */
  overflow-x: auto;
  scrollbar-width: none;
}
.sectabs::-webkit-scrollbar { display: none; }
.sectab {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 13.5px;
  font-weight: 500;
  color: var(--fg-3);
  padding: 12px 16px;
  cursor: pointer;
  white-space: nowrap;
  border: 0;
  background: transparent;
  transition: color .2s;
}
.sectab .si { width: 15px; height: 15px; display: flex; }
.sectab .si svg { width: 15px; height: 15px; }
.sectab:hover { color: var(--fg); }
.sectab.on { color: var(--teal); }
.sectab.on::after {
  content: "";
  position: absolute;
  left: 10px;
  right: 10px;
  bottom: -1px;
  height: 2px;
  background: var(--teal);
  border-radius: 2px;
  box-shadow: 0 0 8px var(--teal);
}
</style>

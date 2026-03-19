<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Modern Clean Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <ChartBarIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  Analytics Center
                </h1>
                <p class="text-sm text-text-secondary">
                  Monitor metrics, trends, and insights across your infrastructure
                </p>
              </div>
            </div>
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

        <!-- Tabs -->
        <div class="mt-6">
          <nav class="flex space-x-8">
            <button
              v-for="tab in analyticsTabs"
              :key="tab.id"
              @click="activeTab = tab.id"
              :class="[
                activeTab === tab.id
                  ? 'text-primary-600 dark:text-primary-400 font-semibold'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors',
                activeTab === tab.id && 'bg-primary-50 dark:bg-primary-900/20'
              ]"
            >
              <component :is="tab.icon" class="h-4 w-4" />
              <span>{{ tab.name }}</span>
            </button>
          </nav>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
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
            @agent-changed="handleAgentChange"
          />
        </div>

        <!-- Network Analytics Tab -->
        <div v-show="activeTab === 'network'">
          <NetworkAnalyticsTab
            v-if="selectedAgent"
            :agent-id="selectedAgent"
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
          />
          <div v-else class="bg-surface rounded-xl shadow-sm border border-border p-8">
            <div class="text-center">
              <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-text-tertiary" />
              <h3 class="mt-2 text-sm font-semibold text-text">No Agent Selected</h3>
              <p class="mt-1 text-sm text-text-secondary">Please select an agent to view fragmentation analytics</p>
            </div>
          </div>
        </div>
      </template>
    </div>
  </div>

</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ChartBarIcon, ArrowPathIcon, ShieldCheckIcon, GlobeAltIcon, LockClosedIcon, UserGroupIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import SecurityAnalyticsTab from '@/components/analytics/SecurityAnalyticsTab.vue'
import NetworkAnalyticsTab from '@/components/analytics/NetworkAnalyticsTab.vue'
import VpnAnalyticsTab from '@/components/analytics/VpnAnalyticsTab.vue'
import PeerAnalyticsTab from '@/components/analytics/PeerAnalyticsTab.vue'
import FragmentationAnalyticsTab from '@/components/analytics/FragmentationAnalyticsTab.vue'
import { apiRequest } from '@/config/api'

// Active tab (URL-synced via child route path)
const route = useRoute()
const router = useRouter()
const analyticsTabs2 = ['security', 'network', 'vpn', 'peers', 'fragmentation']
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
const agents = ref([])
const selectedAgent = ref(null)

// Tabs configuration
const analyticsTabs = [
  {
    id: 'security',
    name: 'Security Analytics',
    icon: ShieldCheckIcon
  },
  {
    id: 'network',
    name: 'Network Analytics',
    icon: GlobeAltIcon
  },
  {
    id: 'vpn',
    name: 'VPN Analytics',
    icon: LockClosedIcon
  },
  {
    id: 'peers',
    name: 'Peer Analytics',
    icon: UserGroupIcon
  },
  {
    id: 'fragmentation',
    name: 'Fragmentation',
    icon: ExclamationTriangleIcon
  }
]

// Load agents from API
async function loadAgents() {
  try {
    const response = await apiRequest('/api/v1/agents')
    agents.value = response || []

    // Select first agent by default
    if (agents.value.length > 0) {
      selectedAgent.value = agents.value[0].id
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

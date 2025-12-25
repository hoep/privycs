<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Modern Clean Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-gradient-to-br from-secondary-600 to-secondary-600 rounded-lg flex items-center justify-center">
                <ChartBarIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Analytics Center
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Monitor metrics, trends, and insights across your infrastructure
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-2">
            <button
              @click="refreshData"
              :disabled="isRefreshing"
              class="inline-flex items-center px-3 py-1.5 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg text-xs font-medium text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors"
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
                  ? 'text-secondary-600 dark:text-secondary-400 font-semibold'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors',
                activeTab === tab.id && 'bg-secondary-50 dark:bg-secondary-900/20'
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
          <div v-else class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-8">
            <div class="text-center">
              <GlobeAltIcon class="mx-auto h-12 w-12 text-gray-400" />
              <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No Agent Selected</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Please select an agent to view network analytics</p>
            </div>
          </div>
        </div>

        <!-- VPN Analytics Tab -->
        <div v-show="activeTab === 'vpn'">
          <VpnAnalyticsTab
            v-if="selectedAgent"
            :agent-id="selectedAgent"
          />
          <div v-else class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-8">
            <div class="text-center">
              <LockClosedIcon class="mx-auto h-12 w-12 text-gray-400" />
              <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No Agent Selected</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Please select an agent to view VPN analytics</p>
            </div>
          </div>
        </div>

        <!-- Peer Analytics Tab -->
        <div v-show="activeTab === 'peers'">
          <PeerAnalyticsTab
            v-if="selectedAgent"
            :agent-id="selectedAgent"
          />
          <div v-else class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-8">
            <div class="text-center">
              <UserGroupIcon class="mx-auto h-12 w-12 text-gray-400" />
              <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No Agent Selected</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Please select an agent to view peer analytics</p>
            </div>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ChartBarIcon, ArrowPathIcon, ShieldCheckIcon, GlobeAltIcon, LockClosedIcon, UserGroupIcon } from '@heroicons/vue/24/outline'
import SecurityAnalyticsTab from '@/components/analytics/SecurityAnalyticsTab.vue'
import NetworkAnalyticsTab from '@/components/analytics/NetworkAnalyticsTab.vue'
import VpnAnalyticsTab from '@/components/analytics/VpnAnalyticsTab.vue'
import PeerAnalyticsTab from '@/components/analytics/PeerAnalyticsTab.vue'
import { apiRequest } from '@/config/api'

// State
const activeTab = ref('security')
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

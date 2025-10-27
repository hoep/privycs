<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Modern Clean Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-gradient-to-br from-indigo-600 to-purple-600 rounded-lg flex items-center justify-center">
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
                  ? 'text-indigo-600 dark:text-indigo-400 font-semibold'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors',
                activeTab === tab.id && 'bg-indigo-50 dark:bg-indigo-900/20'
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
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-indigo-600"></div>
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

        <!-- Network Analytics Tab (Placeholder) -->
        <div v-show="activeTab === 'network'">
          <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-8">
            <div class="text-center">
              <ChartBarIcon class="mx-auto h-12 w-12 text-gray-400" />
              <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">Network Analytics</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Coming soon...</p>
            </div>
          </div>
        </div>

        <!-- VPN Analytics Tab (Placeholder) -->
        <div v-show="activeTab === 'vpn'">
          <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-8">
            <div class="text-center">
              <ChartBarIcon class="mx-auto h-12 w-12 text-gray-400" />
              <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">VPN Analytics</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Coming soon...</p>
            </div>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ChartBarIcon, ArrowPathIcon, ShieldCheckIcon, GlobeAltIcon, LockClosedIcon } from '@heroicons/vue/24/outline'
import SecurityAnalyticsTab from '@/components/analytics/SecurityAnalyticsTab.vue'
import axios from 'axios'

const API_BASE_URL = '' // Use relative path - nginx will proxy to gateway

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
  }
]

// Load agents from API
async function loadAgents() {
  try {
    const response = await axios.get(`${API_BASE_URL}/api/v1/agents`)
    agents.value = response.data || []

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

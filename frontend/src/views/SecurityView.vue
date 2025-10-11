<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Modern Clean Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-gradient-to-br from-red-600 to-pink-600 rounded-lg flex items-center justify-center">
                <ShieldCheckIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Security Center
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Monitor threats, alerts, and security events across all agents
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <button
              @click="refreshAll"
              :disabled="isRefreshing"
              class="inline-flex items-center px-4 py-2 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg text-sm font-medium text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors"
            >
              <ArrowPathIcon :class="['h-4 w-4 mr-2', isRefreshing && 'animate-spin']" />
              Refresh
            </button>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Loading State -->
      <div v-if="isLoading" class="flex items-center justify-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-red-600"></div>
      </div>

      <template v-else>
        <!-- Enhanced Stats Overview Cards -->
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
          <!-- Total Agents -->
          <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300">
            <div class="flex items-start justify-between">
              <div class="flex items-center space-x-3">
                <div class="p-3 rounded-xl transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-blue-500 to-blue-600 text-white">
                  <ServerIcon class="h-6 w-6" />
                </div>
                <div>
                  <p class="text-sm font-medium text-gray-600 dark:text-gray-300">
                    Protected
                  </p>
                  <p class="text-sm font-medium text-gray-600 dark:text-gray-300">
                    Agents
                  </p>
                </div>
              </div>
              <div class="text-right">
                <p class="text-3xl font-bold text-gray-900 dark:text-white">
                  {{ stats.totalAgents }}
                </p>
              </div>
            </div>
          </div>

          <!-- Active Threats -->
          <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300">
            <div class="flex items-start justify-between">
              <div class="flex items-center space-x-3">
                <div class="p-3 rounded-xl transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-red-500 to-red-600 text-white">
                  <ExclamationTriangleIcon class="h-6 w-6" />
                </div>
                <div>
                  <p class="text-sm font-medium text-gray-600 dark:text-gray-300">
                    Active
                  </p>
                  <p class="text-sm font-medium text-gray-600 dark:text-gray-300">
                    Bans
                  </p>
                </div>
              </div>
              <div class="text-right">
                <p class="text-3xl font-bold text-gray-900 dark:text-white">
                  {{ stats.totalBans }}
                </p>
              </div>
            </div>
          </div>

          <!-- Recent Alerts -->
          <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300">
            <div class="flex items-start justify-between">
              <div class="flex items-center space-x-3">
                <div class="p-3 rounded-xl transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-yellow-500 to-yellow-600 text-white">
                  <BellIcon class="h-6 w-6" />
                </div>
                <div>
                  <p class="text-sm font-medium text-gray-600 dark:text-gray-300">
                    Recent
                  </p>
                  <p class="text-sm font-medium text-gray-600 dark:text-gray-300">
                    Alerts
                  </p>
                </div>
              </div>
              <div class="text-right">
                <p class="text-3xl font-bold text-gray-900 dark:text-white">
                  {{ stats.recentAlerts }}
                </p>
              </div>
            </div>
          </div>

          <!-- Blocked IPs -->
          <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300">
            <div class="flex items-start justify-between">
              <div class="flex items-center space-x-3">
                <div class="p-3 rounded-xl transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-green-500 to-green-600 text-white">
                  <ShieldCheckIcon class="h-6 w-6" />
                </div>
                <div>
                  <p class="text-sm font-medium text-gray-600 dark:text-gray-300">
                    Blocked
                  </p>
                  <p class="text-sm font-medium text-gray-600 dark:text-gray-300">
                    IPs
                  </p>
                </div>
              </div>
              <div class="text-right">
                <p class="text-3xl font-bold text-gray-900 dark:text-white">
                  {{ formatNumber(stats.blockedIPs) }}
                </p>
              </div>
            </div>
          </div>
        </div>

        <!-- Recent Security Alerts -->
        <div class="mb-8">
          <h3 class="text-2xl font-bold text-gray-900 dark:text-white mb-6">Recent Security Alerts</h3>
          <div class="bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 overflow-hidden">
            <div class="overflow-x-auto">
              <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
                <thead class="bg-gray-50 dark:bg-gray-900/50">
                  <tr>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Agent</th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Scenario</th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">IP Address</th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Events</th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Time</th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Status</th>
                  </tr>
                </thead>
                <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
                  <tr v-if="alerts.length === 0">
                    <td colspan="6" class="px-6 py-12 text-center">
                      <ShieldCheckIcon class="mx-auto h-12 w-12 text-gray-400" />
                      <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">No recent security alerts</p>
                      <p class="text-xs text-gray-400">All systems secure</p>
                    </td>
                  </tr>
                  <tr v-for="alert in alerts" :key="alert.id" class="hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors">
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="flex items-center">
                        <div class="flex-shrink-0 h-8 w-8 bg-blue-100 dark:bg-blue-900/30 rounded-lg flex items-center justify-center">
                          <ServerIcon class="h-5 w-5 text-blue-600 dark:text-blue-400" />
                        </div>
                        <div class="ml-3">
                          <div class="text-sm font-medium text-gray-900 dark:text-white">{{ getAgentName(alert.agent_id) }}</div>
                        </div>
                      </div>
                    </td>
                    <td class="px-6 py-4">
                      <div class="text-sm text-gray-900 dark:text-white">{{ alert.scenario }}</div>
                      <div class="text-xs text-gray-500 dark:text-gray-400">{{ alert.message }}</div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <code class="text-sm font-mono text-gray-900 dark:text-white bg-gray-100 dark:bg-gray-700 px-2 py-1 rounded">
                        {{ alert.ip_address || 'N/A' }}
                      </code>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 dark:bg-blue-900/30 text-blue-800 dark:text-blue-300">
                        {{ alert.events_count }} events
                      </span>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                      {{ formatDate(alert.created_at) }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <span v-if="alert.simulated" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 dark:bg-blue-900/30 text-blue-800 dark:text-blue-300">
                        Simulated
                      </span>
                      <span v-else class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-red-100 dark:bg-red-900/30 text-red-800 dark:text-red-300">
                        Active
                      </span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <!-- CrowdSec History Charts -->
        <div class="mb-8">
          <div class="bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 overflow-hidden">
            <div class="bg-gradient-to-r from-purple-600 to-pink-600 px-6 py-5">
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-3">
                  <div class="p-2 bg-white/10 backdrop-blur-sm rounded-lg">
                    <svg class="h-6 w-6 text-white" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M7.5 14.25v2.25m3-4.5v4.5m3-6.75v6.75m3-9v9M6 20.25h12A2.25 2.25 0 0020.25 18V6A2.25 2.25 0 0018 3.75H6A2.25 2.25 0 003.75 6v12A2.25 2.25 0 006 20.25z" />
                    </svg>
                  </div>
                  <div>
                    <h3 class="text-xl font-bold text-white">Security Metrics History</h3>
                    <p class="text-sm text-purple-100">View historical trends and attack patterns</p>
                  </div>
                </div>
                <!-- Time Range Selector -->
                <div class="flex items-center space-x-2 bg-white/10 backdrop-blur-sm rounded-lg p-1">
                  <button
                    v-for="range in timeRanges"
                    :key="range.value"
                    @click="selectTimeRange(range.value)"
                    :class="[
                      selectedTimeRange === range.value
                        ? 'bg-white text-purple-600 font-semibold'
                        : 'text-white hover:bg-white/20',
                      'px-3 py-1.5 text-sm rounded-md transition-all'
                    ]"
                  >
                    {{ range.label }}
                  </button>
                </div>
              </div>
            </div>

            <!-- Charts Container -->
            <div class="p-6">
              <!-- Loading State -->
              <div v-if="isLoadingHistory" class="flex items-center justify-center py-24">
                <div class="text-center">
                  <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-purple-600 mx-auto mb-4"></div>
                  <p class="text-sm text-gray-500 dark:text-gray-400">Loading historical data...</p>
                </div>
              </div>

              <!-- Charts Display -->
              <div v-else-if="historyData.length > 0" class="space-y-6">
                <!-- Active Bans Chart -->
                <div>
                  <div class="flex items-center justify-between mb-4">
                    <h4 class="text-lg font-semibold text-gray-700 dark:text-gray-300">Active Bans Over Time</h4>
                    <div class="grid grid-cols-3 gap-4">
                      <div class="bg-purple-50 dark:bg-purple-900/20 rounded-lg px-4 py-2 text-center">
                        <p class="text-xs text-purple-600 dark:text-purple-400 font-medium">Current</p>
                        <p class="text-xl font-bold text-purple-700 dark:text-purple-300">{{ currentBans }}</p>
                      </div>
                      <div class="bg-pink-50 dark:bg-pink-900/20 rounded-lg px-4 py-2 text-center">
                        <p class="text-xs text-pink-600 dark:text-pink-400 font-medium">Average</p>
                        <p class="text-xl font-bold text-pink-700 dark:text-pink-300">{{ averageBans }}</p>
                      </div>
                      <div class="bg-purple-50 dark:bg-purple-900/20 rounded-lg px-4 py-2 text-center">
                        <p class="text-xs text-purple-600 dark:text-purple-400 font-medium">Peak</p>
                        <p class="text-xl font-bold text-purple-700 dark:text-purple-300">{{ peakBans }}</p>
                      </div>
                    </div>
                  </div>
                  <CrowdSecHistoryChart
                    :historyData="historyData"
                    metricField="active_bans"
                    chartHeight="350px"
                    :isDark="isDark"
                    title="Active Bans"
                    color="#9333ea"
                  />
                </div>

                <!-- Additional Metrics Charts -->
                <div class="grid grid-cols-1 md:grid-cols-3 gap-6 pt-4 border-t border-gray-200 dark:border-gray-700">
                  <!-- Total Decisions -->
                  <div>
                    <h5 class="text-sm font-medium text-gray-700 dark:text-gray-300 mb-3">Total Decisions</h5>
                    <CrowdSecHistoryChart
                      :historyData="historyData"
                      metricField="total_decisions"
                      chartHeight="200px"
                      :isDark="isDark"
                      title="Decisions"
                      color="#3b82f6"
                    />
                  </div>

                  <!-- SSH Bruteforce -->
                  <div>
                    <h5 class="text-sm font-medium text-gray-700 dark:text-gray-300 mb-3">SSH Bruteforce</h5>
                    <CrowdSecHistoryChart
                      :historyData="historyData"
                      metricField="ssh_bruteforce"
                      chartHeight="200px"
                      :isDark="isDark"
                      title="SSH Attacks"
                      color="#ef4444"
                    />
                  </div>

                  <!-- HTTP Exploits -->
                  <div>
                    <h5 class="text-sm font-medium text-gray-700 dark:text-gray-300 mb-3">HTTP Exploits</h5>
                    <CrowdSecHistoryChart
                      :historyData="historyData"
                      metricField="http_exploit"
                      chartHeight="200px"
                      :isDark="isDark"
                      title="HTTP Exploits"
                      color="#f97316"
                    />
                  </div>
                </div>
              </div>

              <!-- Empty State -->
              <div v-else class="text-center py-24">
                <svg class="mx-auto h-16 w-16 text-gray-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M7.5 14.25v2.25m3-4.5v4.5m3-6.75v6.75m3-9v9M6 20.25h12A2.25 2.25 0 0020.25 18V6A2.25 2.25 0 0018 3.75H6A2.25 2.25 0 003.75 6v12A2.25 2.25 0 006 20.25z" />
                </svg>
                <h3 class="mt-4 text-sm font-semibold text-gray-900 dark:text-white">No historical data available</h3>
                <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Metrics collection has just started or no data exists for this time range</p>
              </div>
            </div>
          </div>
        </div>

        <!-- Agents Security Overview -->
        <div class="mb-8">
          <h3 class="text-2xl font-bold text-gray-900 dark:text-white mb-6">Agents Security Status</h3>
          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            <div v-if="agents.length === 0" class="col-span-full text-center py-12 bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20">
              <ServerIcon class="mx-auto h-12 w-12 text-gray-400" />
              <h3 class="mt-4 text-lg font-medium text-gray-900 dark:text-white">No agents configured</h3>
              <p class="mt-2 text-gray-500 dark:text-gray-400">Deploy your first agent to start monitoring security.</p>
            </div>

            <router-link
              v-for="agent in agents"
              :key="agent.id"
              :to="`/servers/${agent.id}/config/security`"
              class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300 cursor-pointer"
            >
              <div class="flex items-center justify-between mb-4">
                <div class="flex items-center space-x-3">
                  <div class="p-2 bg-blue-100 dark:bg-blue-900/30 rounded-lg">
                    <ServerIcon class="h-6 w-6 text-blue-600 dark:text-blue-400" />
                  </div>
                  <div>
                    <h4 class="text-lg font-semibold text-gray-900 dark:text-white">{{ agent.name }}</h4>
                    <p class="text-sm text-gray-500 dark:text-gray-400">{{ agent.location || 'Unknown Location' }}</p>
                  </div>
                </div>
                <span :class="[
                  'inline-flex items-center px-3 py-1 rounded-full text-xs font-medium',
                  agent.crowdsec_running ? 'bg-green-100 dark:bg-green-900/30 text-green-800 dark:text-green-300' : 'bg-gray-100 dark:bg-gray-700 text-gray-800 dark:text-gray-300'
                ]">
                  <span class="w-2 h-2 mr-1.5 rounded-full" :class="agent.crowdsec_running ? 'bg-green-500' : 'bg-gray-500'"></span>
                  {{ agent.crowdsec_running ? 'Active' : 'Inactive' }}
                </span>
              </div>

              <div class="grid grid-cols-3 gap-4">
                <div class="text-center">
                  <p class="text-2xl font-bold text-gray-900 dark:text-white">{{ agent.active_bans || 0 }}</p>
                  <p class="text-xs text-gray-500 dark:text-gray-400">Active Bans</p>
                </div>
                <div class="text-center">
                  <p class="text-2xl font-bold text-gray-900 dark:text-white">{{ agent.recent_alerts || 0 }}</p>
                  <p class="text-xs text-gray-500 dark:text-gray-400">Alerts</p>
                </div>
                <div class="text-center">
                  <p class="text-2xl font-bold text-gray-900 dark:text-white">{{ formatNumber(agent.blocked_ips || 0) }}</p>
                  <p class="text-xs text-gray-500 dark:text-gray-400">Blocked IPs</p>
                </div>
              </div>

              <div class="mt-4 pt-4 border-t border-gray-200 dark:border-gray-700">
                <div class="flex items-center justify-between text-sm">
                  <span class="text-gray-500 dark:text-gray-400">Last Update</span>
                  <span class="text-gray-900 dark:text-white font-medium">{{ formatDate(agent.last_seen) }}</span>
                </div>
              </div>
            </router-link>
          </div>
        </div>

        <!-- Top Attack Scenarios -->
        <div>
          <h3 class="text-2xl font-bold text-gray-900 dark:text-white mb-6">Top Attack Scenarios</h3>
          <div class="bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-6">
            <div v-if="topScenarios.length === 0" class="text-center py-12">
              <ShieldCheckIcon class="mx-auto h-12 w-12 text-gray-400" />
              <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">No attack scenarios detected</p>
            </div>

            <div v-else class="space-y-4">
              <div v-for="scenario in topScenarios" :key="scenario.name" class="flex items-center justify-between p-4 bg-gray-50 dark:bg-gray-700/30 rounded-xl">
                <div class="flex items-center space-x-3">
                  <div class="p-2 bg-red-100 dark:bg-red-900/30 rounded-lg">
                    <ExclamationTriangleIcon class="h-5 w-5 text-red-600 dark:text-red-400" />
                  </div>
                  <div>
                    <h4 class="text-sm font-medium text-gray-900 dark:text-white">{{ scenario.name }}</h4>
                    <p class="text-xs text-gray-500 dark:text-gray-400">{{ scenario.count }} occurrences</p>
                  </div>
                </div>
                <div class="flex items-center space-x-2">
                  <div class="w-32 h-2 bg-gray-200 dark:bg-gray-700 rounded-full overflow-hidden">
                    <div
                      class="h-full bg-gradient-to-r from-red-500 to-red-600 rounded-full transition-all"
                      :style="{ width: `${(scenario.count / topScenarios[0].count) * 100}%` }"
                    ></div>
                  </div>
                  <span class="text-sm font-medium text-gray-900 dark:text-white">{{ scenario.percentage }}%</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import {
  ShieldCheckIcon,
  ExclamationTriangleIcon,
  BellIcon,
  ServerIcon,
  ArrowPathIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import CrowdSecHistoryChart from '@/components/charts/CrowdSecHistoryChart.vue'

const router = useRouter()

const isLoading = ref(true)
const isRefreshing = ref(false)
const isLoadingHistory = ref(false)

const alerts = ref([])
const agents = ref([])
const historyData = ref([])
const selectedTimeRange = ref('1d')

const timeRanges = [
  { label: '1H', value: '1h' },
  { label: '1D', value: '1d' },
  { label: '1W', value: '1W' },
  { label: '1M', value: '1M' },
  { label: '1Y', value: '1Y' }
]

const stats = ref({
  totalAgents: 0,
  totalBans: 0,
  recentAlerts: 0,
  blockedIPs: 0
})

const topScenarios = ref([])

// Load all security data
const loadSecurityData = async () => {
  try {
    // Load agents/servers
    const serversData = await apiRequest('/api/servers')
    agents.value = serversData || []
    stats.value.totalAgents = agents.value.length

    // Load alerts from all agents
    const allAlerts = []
    let totalBans = 0
    let totalBlockedIPs = 0

    for (const agent of agents.value) {
      try {
        // Load alerts for this agent
        const alertsData = await apiRequest(`/api/v1/admin/agent/${agent.id}/crowdsec/alerts?limit=50`)
        if (alertsData.success && alertsData.alerts) {
          allAlerts.push(...alertsData.alerts)
        }

        // Load statistics for this agent
        const statsData = await apiRequest(`/api/v1/admin/agent/${agent.id}/crowdsec/statistics`)
        if (statsData.success && statsData.statistics) {
          totalBans += statsData.statistics.active_bans || 0
          totalBlockedIPs += (statsData.statistics.ipset_size_v4 || 0) + (statsData.statistics.ipset_size_v6 || 0)

          // Store stats in agent object for display
          agent.active_bans = statsData.statistics.active_bans || 0
          agent.blocked_ips = (statsData.statistics.ipset_size_v4 || 0) + (statsData.statistics.ipset_size_v6 || 0)
          agent.crowdsec_running = statsData.statistics.service_running || false
        }

        // Load recent alerts count
        const decisionsData = await apiRequest(`/api/v1/admin/agent/${agent.id}/crowdsec/decisions`)
        if (decisionsData.success && decisionsData.decisions) {
          agent.recent_alerts = decisionsData.decisions.length
        }
      } catch (error) {
        console.error(`Failed to load security data for agent ${agent.id}:`, error)
      }
    }

    // Sort alerts by date (newest first)
    allAlerts.sort((a, b) => new Date(b.created_at) - new Date(a.created_at))
    alerts.value = allAlerts.slice(0, 50) // Show latest 50 alerts

    stats.value.totalBans = totalBans
    stats.value.blockedIPs = totalBlockedIPs
    stats.value.recentAlerts = allAlerts.length

    // Calculate top scenarios
    calculateTopScenarios(allAlerts)
  } catch (error) {
    console.error('Failed to load security data:', error)
  }
}

// Calculate top attack scenarios
const calculateTopScenarios = (alertsList) => {
  const scenarioCounts = {}

  alertsList.forEach(alert => {
    const scenario = alert.scenario || 'Unknown'
    scenarioCounts[scenario] = (scenarioCounts[scenario] || 0) + 1
  })

  const total = alertsList.length
  const scenarios = Object.entries(scenarioCounts)
    .map(([name, count]) => ({
      name,
      count,
      percentage: total > 0 ? ((count / total) * 100).toFixed(1) : 0
    }))
    .sort((a, b) => b.count - a.count)
    .slice(0, 10) // Top 10 scenarios

  topScenarios.value = scenarios
}

// Load CrowdSec history data (aggregate from all agents)
const loadHistory = async () => {
  if (agents.value.length === 0) {
    historyData.value = []
    return
  }

  isLoadingHistory.value = true
  try {
    // Load history from first agent with CrowdSec (for now)
    const agentWithCrowdSec = agents.value.find(a => a.crowdsec_running)

    if (!agentWithCrowdSec) {
      historyData.value = []
      return
    }

    const data = await apiRequest(
      `/api/v1/admin/agent/${agentWithCrowdSec.id}/crowdsec/metrics/history?range=${selectedTimeRange.value}`,
      { method: 'GET' }
    )

    if (data && data.metrics) {
      historyData.value = data.metrics
    } else {
      historyData.value = []
    }
  } catch (error) {
    console.error('Failed to load history:', error)
    historyData.value = []
  } finally {
    isLoadingHistory.value = false
  }
}

const selectTimeRange = async (range: string) => {
  selectedTimeRange.value = range
  await loadHistory()
}

// Computed properties for history stats
const isDark = computed(() => {
  return document.documentElement.classList.contains('dark')
})

const currentBans = computed(() => {
  if (historyData.value.length === 0) return 0
  const latest = historyData.value[historyData.value.length - 1]
  return latest?.active_bans || 0
})

const averageBans = computed(() => {
  if (historyData.value.length === 0) return 0
  const sum = historyData.value.reduce((acc: number, d: any) => acc + (d.active_bans || 0), 0)
  return Math.round(sum / historyData.value.length)
})

const peakBans = computed(() => {
  if (historyData.value.length === 0) return 0
  return Math.max(...historyData.value.map((d: any) => d.active_bans || 0))
})

// Refresh all data
const refreshAll = async () => {
  isRefreshing.value = true
  try {
    await Promise.all([loadSecurityData(), loadHistory()])
  } catch (error) {
    console.error('Failed to refresh security data:', error)
  } finally {
    isRefreshing.value = false
  }
}

// Helper functions
const formatNumber = (num) => {
  if (num >= 1000000) {
    return (num / 1000000).toFixed(1) + 'M'
  } else if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'K'
  }
  return num.toString()
}

const formatDate = (dateString) => {
  if (!dateString) return 'N/A'

  const date = new Date(dateString)
  const now = new Date()
  const diff = now - date

  const seconds = Math.floor(diff / 1000)
  const minutes = Math.floor(seconds / 60)
  const hours = Math.floor(minutes / 60)
  const days = Math.floor(hours / 24)

  if (days > 0) return `${days}d ago`
  if (hours > 0) return `${hours}h ago`
  if (minutes > 0) return `${minutes}m ago`
  return 'Just now'
}

const getAgentName = (agentId) => {
  const agent = agents.value.find(a => a.id === agentId)
  return agent ? agent.name : agentId
}

// Initialize
onMounted(async () => {
  isLoading.value = true
  try {
    await loadSecurityData()
    await loadHistory()
  } catch (error) {
    console.error('Failed to load security data:', error)
  } finally {
    isLoading.value = false
  }
})
</script>

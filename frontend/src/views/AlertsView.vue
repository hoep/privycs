<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-gradient-to-br from-error-600 to-error-500 rounded-lg flex items-center justify-center">
                <BellIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Security Alerts
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Real-time security alerts across all agents
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-2">
            <!-- Severity Filter -->
            <div class="flex items-center space-x-1 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg p-0.5">
              <button
                v-for="severity in ['critical', 'high', 'medium', 'low']"
                :key="severity"
                @click="toggleSeverity(severity)"
                :class="[
                  selectedSeverities.includes(severity)
                    ? getSeverityButtonActiveClass(severity)
                    : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700',
                  'inline-flex items-center px-2.5 py-1.5 text-xs rounded-md font-medium transition-all'
                ]"
              >
                <span :class="['w-1.5 h-1.5 rounded-full mr-1.5', selectedSeverities.includes(severity) ? getSeverityDotClass(severity) : 'bg-gray-400']"></span>
                {{ severity.charAt(0).toUpperCase() + severity.slice(1) }}
              </button>
            </div>

            <!-- Time Range Selector -->
            <div class="flex items-center space-x-1 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg p-0.5">
              <button
                v-for="range in timeRanges"
                :key="range.value"
                @click="selectTimeRange(range.value)"
                :class="[
                  selectedTimeRange === range.value
                    ? 'bg-info-600 text-white font-semibold'
                    : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700',
                  'px-2.5 py-1.5 text-xs rounded-md transition-all'
                ]"
              >
                {{ range.label }}
              </button>
            </div>
            <button
              @click="refreshAlerts"
              :disabled="isRefreshing"
              class="inline-flex items-center px-3 py-1.5 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg text-xs font-medium text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors"
            >
              <ArrowPathIcon :class="['h-3.5 w-3.5 mr-1.5', isRefreshing && 'animate-spin']" />
              Refresh
            </button>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Loading State -->
      <div v-if="isLoading" class="flex items-center justify-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-error-600"></div>
      </div>

      <template v-else>
        <!-- Stats Summary -->
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
          <!-- Total Alerts -->
          <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total Alerts</p>
                  <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ totalAlerts }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-error-100 dark:bg-error-900/30 rounded-lg">
                    <BellIcon class="h-7 w-7 text-error-600 dark:text-error-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-gray-500 dark:text-gray-400 truncate">In selected time range</p>
            </div>
            <div class="h-1 bg-gradient-to-r from-error-500 to-error-600"></div>
          </div>

          <!-- Active Alerts -->
          <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Active Alerts</p>
                  <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ activeAlerts }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                    <ExclamationTriangleIcon class="h-7 w-7 text-warning-600 dark:text-warning-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Last hour only</p>
            </div>
            <div class="h-1 bg-gradient-to-r from-warning-500 to-warning-600"></div>
          </div>

          <!-- Affected Agents -->
          <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Affected Agents</p>
                  <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ affectedAgents }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                    <ServerIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-gray-500 dark:text-gray-400 truncate">With security events</p>
            </div>
            <div class="h-1 bg-gradient-to-r from-info-500 to-info-600"></div>
          </div>

          <!-- Total Events -->
          <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total Events</p>
                  <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ totalEvents }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                    <ShieldCheckIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Across all alerts</p>
            </div>
            <div class="h-1 bg-gradient-to-r from-secondary-500 to-secondary-600"></div>
          </div>
        </div>

        <!-- Alerts Table -->
        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 overflow-hidden">
          <!-- Table Header with Pagination -->
          <div class="p-6 border-b border-gray-200 dark:border-gray-700">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Security Alerts</h3>
                <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">CrowdSec alerts across all agents</p>
              </div>
              <!-- Pagination Controls -->
              <div v-if="totalPages > 1" class="flex items-center space-x-2">
                <button
                  @click="currentPage = Math.max(1, currentPage - 1)"
                  :disabled="currentPage === 1"
                  class="px-2 py-1 text-sm text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-white disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  <ChevronLeftIcon class="h-5 w-5" />
                </button>
                <span class="text-sm text-gray-600 dark:text-gray-400">
                  Page {{ currentPage }} of {{ totalPages }}
                </span>
                <button
                  @click="currentPage = Math.min(totalPages, currentPage + 1)"
                  :disabled="currentPage === totalPages"
                  class="px-2 py-1 text-sm text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-white disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  <ChevronRightIcon class="h-5 w-5" />
                </button>
              </div>
            </div>
          </div>

          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
              <thead class="bg-gray-50 dark:bg-gray-900/50">
                <tr>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Agent</th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Scenario</th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Threat Category</th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">IP Address</th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Events</th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Time</th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Status</th>
                </tr>
              </thead>
              <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
                <tr v-if="alerts.length === 0">
                  <td colspan="7" class="px-6 py-12 text-center">
                    <ShieldCheckIcon class="mx-auto h-12 w-12 text-gray-400" />
                    <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">No security alerts in selected time range</p>
                    <p class="text-xs text-gray-400">All systems secure</p>
                  </td>
                </tr>
                <tr v-for="alert in paginatedAlerts" :key="alert.id" class="hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors">
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex items-center">
                      <div class="flex-shrink-0 h-8 w-8 bg-info-100 dark:bg-info-900/30 rounded-lg flex items-center justify-center">
                        <ServerIcon class="h-5 w-5 text-info-600 dark:text-info-400" />
                      </div>
                      <div class="ml-3">
                        <div class="text-sm font-medium text-gray-900 dark:text-white">{{ getAgentName(alert.agent_id) }}</div>
                      </div>
                    </div>
                  </td>
                  <td class="px-6 py-4">
                    <div class="text-sm text-gray-900 dark:text-white">{{ formatAlertTitle(alert) }}</div>
                    <div class="text-xs text-gray-500 dark:text-gray-400">{{ formatAlertReason(alert) }}</div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <ThreatCategoryBadge
                      v-if="alert.threat_category_name"
                      :domain="alert.threat_domain"
                      :category-id="alert.threat_category_id"
                      :category-name="alert.threat_category_name"
                      :subcategory-id="alert.threat_subcategory_id"
                      :subcategory-name="alert.threat_subcategory_name"
                      :severity="alert.threat_severity"
                    />
                    <span v-else class="text-xs text-gray-400 dark:text-gray-500">Not classified</span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div
                      class="flex items-center space-x-2 cursor-pointer rounded-md px-2 py-1 -mx-2 transition-colors hover:bg-gray-100 dark:hover:bg-gray-700"
                      @mouseenter="showTooltip($event, alert.ip_address)"
                      @mouseleave="hideTooltip"
                    >
                      <!-- Whitelist flag for Suricata alerts (before country flag) -->
                      <svg
                        v-if="alert._suricata?.whitelisted_source"
                        xmlns="http://www.w3.org/2000/svg"
                        class="h-5 w-5 text-gray-400 dark:text-white flex-shrink-0"
                        viewBox="0 0 20 20"
                        fill="currentColor"
                        title="Whitelisted Source"
                      >
                        <path fill-rule="evenodd" d="M3 6a3 3 0 013-3h10a1 1 0 01.8 1.6L14.25 8l2.55 3.4A1 1 0 0116 13H6a1 1 0 00-1 1v3a1 1 0 11-2 0V6z" clip-rule="evenodd" />
                      </svg>
                      <FlagIcon
                        v-if="geolocationAvailable && getGeoData(alert.ip_address)"
                        :country-code="getGeoData(alert.ip_address)?.country_code"
                        :show-tooltip="false"
                        size="lg"
                      />
                      <code class="text-sm font-mono text-gray-900 dark:text-white bg-gray-50 dark:bg-gray-800/50 px-2 py-1 rounded">
                        {{ formatIP(alert.ip_address) || 'N/A' }}
                      </code>
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-info-100 dark:bg-info-900/30 text-info-800 dark:text-info-300">
                      {{ alert.events_count }} events
                    </span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                    {{ formatDate(alert.created_at) }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span v-if="alert.simulated" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-info-100 dark:bg-info-900/30 text-info-800 dark:text-info-300">
                      Simulated
                    </span>
                    <span v-else class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-error-100 dark:bg-error-900/30 text-error-800 dark:text-error-300">
                      Active
                    </span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Footer with entries info -->
          <div v-if="alerts.length > 0" class="px-6 py-4 bg-gray-50 dark:bg-gray-900/50 border-t border-gray-200 dark:border-gray-700">
            <div class="flex items-center justify-between">
              <span class="text-sm text-gray-500 dark:text-gray-400">
                Showing {{ ((currentPage - 1) * itemsPerPage) + 1 }} to {{ Math.min(currentPage * itemsPerPage, alerts.length) }} of {{ alerts.length }} alert(s)
              </span>
            </div>
          </div>
        </div>
      </template>
    </div>

    <!-- Geolocation Tooltip -->
    <GeolocationTooltip
      :geo-data="tooltipGeoData"
      :target-element="tooltipTargetElement"
      :is-visible="tooltipVisible"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import {
  BellIcon,
  ArrowPathIcon,
  ExclamationTriangleIcon,
  ServerIcon,
  ShieldCheckIcon,
  ChevronLeftIcon,
  ChevronRightIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useWebSocket } from '@/composables/useWebSocket'
import { formatIP } from '@/utils/ipFormat.js'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import GeolocationTooltip from '@/components/ui/GeolocationTooltip.vue'
import ThreatCategoryBadge from '@/components/security/ThreatCategoryBadge.vue'
import { useGeolocation } from '@/composables/useGeolocation'

const alerts = ref([])
const agents = ref([])
const isLoading = ref(true)
const isRefreshing = ref(false)
const selectedTimeRange = ref('1h')

// Severity filter - default: critical and high only
const selectedSeverities = ref(['critical', 'high'])

// Pagination state
const currentPage = ref(1)
const itemsPerPage = ref(50)

const {
  geolocationAvailable,
  checkGeolocationStatus,
  batchLookupIPs
} = useGeolocation()

const geoLookupResults = ref(new Map())

// Tooltip state
const tooltipVisible = ref(false)
const tooltipGeoData = ref(null)
const tooltipTargetElement = ref(null)

const timeRanges = [
  { label: '1H', value: '1h' },
  { label: '1D', value: '1d' },
  { label: '1W', value: '1w' },
  { label: '1M', value: '1m' },
  { label: '1Y', value: '1y' }
]

// Filter alerts by selected severities
const filteredAlerts = computed(() => {
  if (selectedSeverities.value.length === 0) {
    return alerts.value
  }
  return alerts.value.filter(alert => {
    const severity = alert.severity?.toLowerCase() || 'unknown'
    return selectedSeverities.value.includes(severity)
  })
})

const totalAlerts = computed(() => filteredAlerts.value.length)
const activeAlerts = computed(() => {
  const now = new Date()
  const oneHour = 60 * 60 * 1000 // 1 hour in milliseconds

  return filteredAlerts.value.filter(alert => {
    if (alert.simulated) return false
    if (!alert.created_at) return false

    const alertDate = new Date(alert.created_at)
    const timeDiff = now - alertDate
    return timeDiff <= oneHour
  }).length
})
const affectedAgents = computed(() => {
  const agentIds = new Set(filteredAlerts.value.map(a => a.agent_id))
  return agentIds.size
})
const totalEvents = computed(() => filteredAlerts.value.reduce((sum, a) => sum + (a.events_count || 0), 0))

// Pagination computed properties
const totalPages = computed(() => Math.ceil(filteredAlerts.value.length / itemsPerPage.value))
const paginatedAlerts = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage.value
  const end = start + itemsPerPage.value
  return filteredAlerts.value.slice(start, end)
})

onMounted(async () => {
  await checkGeolocationStatus()
  await loadData()

  // Subscribe to real-time alert count updates via WebSocket
  const { on } = useWebSocket()
  const unsubscribeAlertCount = on('security_alert_count_update', async (data) => {
    // Only auto-refresh if we're on the 1h time range (to match the WebSocket event scope)
    if (selectedTimeRange.value === '1h' && data && typeof data.count === 'number') {
      await loadAlerts()
    }
  })

  // Cleanup on unmount
  onUnmounted(() => {
    unsubscribeAlertCount()
  })
})

const loadData = async () => {
  isLoading.value = true
  try {
    // First load agents
    await loadAgents()
    // Then load alerts from all agents
    await loadAlerts()
    // Perform geolocation lookups if available
    await performGeoLookups()
  } catch (error) {
    console.error('Failed to load alerts data:', error)
  } finally {
    isLoading.value = false
  }
}

const performGeoLookups = async () => {
  if (!geolocationAvailable.value) return

  // Extract unique IPs from alerts
  const ips = [...new Set(alerts.value.map(a => a.ip_address).filter(Boolean))]

  if (ips.length === 0) return

  try {
    const results = await batchLookupIPs(ips)
    geoLookupResults.value = results
  } catch (error) {
    console.error('Failed to perform geolocation lookups:', error)
  }
}

const getGeoData = (ip) => {
  if (!ip || !geolocationAvailable.value) return null
  return geoLookupResults.value.get(ip) || null
}

// Tooltip handlers
const showTooltip = (event, ip) => {
  const geoData = getGeoData(ip)
  if (!geoData) return

  tooltipGeoData.value = geoData
  tooltipTargetElement.value = event.currentTarget
  tooltipVisible.value = true
}

const hideTooltip = () => {
  tooltipVisible.value = false
  tooltipGeoData.value = null
  tooltipTargetElement.value = null
}

const loadAgents = async () => {
  try {
    const response = await apiRequest('/api/servers')
    agents.value = response || []
  } catch (error) {
    console.error('Failed to load agents:', error)
    agents.value = []
  }
}

const loadAlerts = async () => {
  try {
    const allAlerts = []

    // Load alerts from all agents (both CrowdSec and Suricata)
    for (const agent of agents.value) {
      try {
        // Load CrowdSec alerts with reduced limit to avoid HTTP/2 protocol errors
        // Use limit=500 instead of 5000 to prevent frame size issues
        const crowdsecResponse = await apiRequest(`/api/v1/admin/agent/${agent.id}/crowdsec/alerts?limit=500`)
        if (crowdsecResponse.success && crowdsecResponse.alerts) {
          const crowdsecAlerts = crowdsecResponse.alerts.map(alert => ({
            ...alert,
            agent_id: agent.id,
            source: 'crowdsec'
          }))
          allAlerts.push(...crowdsecAlerts)
        }
      } catch (error) {
        // Silently fail for CrowdSec alerts if endpoint not available
        // This prevents endless retry loops in console
        if (error.message !== 'Failed to fetch') {
          console.error(`Failed to load CrowdSec alerts for agent ${agent.id}:`, error)
        }
      }

      try {
        // Load Suricata alerts with API time filtering
        // Map selectedTimeRange (1h, 1d, 1w, 1m, 1y) to API format (1h, 24h, 7d, 30d)
        let apiTimeRange = selectedTimeRange.value
        if (apiTimeRange === '1d') apiTimeRange = '24h'
        if (apiTimeRange === '1w') apiTimeRange = '7d'
        if (apiTimeRange === '1m') apiTimeRange = '30d'
        if (apiTimeRange === '1y') apiTimeRange = '' // No API support for 1 year, load all

        const suricataResponse = await apiRequest(
          apiTimeRange && apiTimeRange !== '1y'
            ? `/api/v1/admin/suricata/alerts?agent_id=${agent.id}&time_range=${apiTimeRange}&limit=0`
            : `/api/v1/admin/suricata/alerts?agent_id=${agent.id}&limit=50000`
        )
        if (suricataResponse.status === 'success' && suricataResponse.data?.alerts) {
          const suricataAlerts = suricataResponse.data.alerts.map(alert => ({
            id: alert.id,
            agent_id: agent.id,
            source: 'suricata',
            // Map Suricata fields to CrowdSec-compatible format
            scenario: `Suricata: ${alert.signature || 'Unknown Alert'}`,
            reason: alert.category || 'Unknown Category',
            ip_address: alert.src_ip || 'N/A',
            created_at: alert.timestamp || alert.created_at,
            events_count: 1, // Suricata alerts are single events
            simulated: false, // Suricata alerts are always active
            severity: alert.severity || 'medium',
            // Unified Threat Taxonomy fields from Suricata
            threat_domain: alert.threat_domain,
            threat_category_id: alert.threat_category_id,
            threat_category_name: alert.threat_category_name,
            threat_subcategory_id: alert.threat_subcategory_id,
            threat_subcategory_name: alert.threat_subcategory_name,
            threat_severity: alert.threat_severity,
            threat_priority: alert.threat_priority,
            mitre_tactic_id: alert.mitre_tactic_id,
            classification_confidence: alert.classification_confidence,
            classified_at: alert.classified_at,
            // Keep original Suricata fields for reference
            _suricata: alert
          }))
          allAlerts.push(...suricataAlerts)
        }
      } catch (error) {
        console.error(`Failed to load Suricata alerts for agent ${agent.id}:`, error)
      }
    }

    // CrowdSec alerts still need client-side filtering (API doesn't support time_range)
    const now = new Date()
    const timeRangeMs = getTimeRangeMs(selectedTimeRange.value)

    const filteredAlerts = allAlerts.filter(alert => {
      // Suricata alerts are already filtered by API, only filter CrowdSec
      if (alert.source === 'suricata') return true

      // CrowdSec client-side filtering
      const alertTime = alert.created_at
      if (!alertTime) return false

      const alertDate = new Date(alertTime)
      const isInRange = (now - alertDate) <= timeRangeMs
      return isInRange
    })

    // Sort by date (newest first) - use timestamp OR created_at
    filteredAlerts.sort((a, b) => {
      const aTime = new Date(a.timestamp || a.created_at)
      const bTime = new Date(b.timestamp || b.created_at)
      return bTime - aTime
    })

    alerts.value = filteredAlerts
  } catch (error) {
    console.error('Failed to load alerts:', error)
    alerts.value = []
  }
}

const getTimeRangeMs = (range) => {
  const ranges = {
    '1h': 60 * 60 * 1000,
    '1d': 24 * 60 * 60 * 1000,
    '1w': 7 * 24 * 60 * 60 * 1000,
    '1m': 30 * 24 * 60 * 60 * 1000,
    '1y': 365 * 24 * 60 * 60 * 1000
  }
  return ranges[range] || ranges['1h']
}

const selectTimeRange = async (range) => {
  selectedTimeRange.value = range
  currentPage.value = 1 // Reset pagination when time range changes
  await loadAlerts()
  await performGeoLookups()
}

const refreshAlerts = async () => {
  isRefreshing.value = true
  try {
    await loadAlerts()
    await performGeoLookups()
  } finally {
    isRefreshing.value = false
  }
}

const getAgentName = (agentId) => {
  return agentId
}

/**
 * Format alert title from scenario field
 * For Suricata alerts: "Suricata IDS Alert (severity:high)"
 * For CrowdSec alerts: Keep original scenario text
 */
const formatAlertTitle = (alert) => {
  if (!alert.scenario) return 'Unknown Alert'

  // Check if this is a Suricata alert
  if (alert.scenario.startsWith('Suricata IDS Alert:')) {
    // Extract severity from the scenario text
    const severityMatch = alert.scenario.match(/\(Severity:\s*(\w+),/)
    const severity = severityMatch ? severityMatch[1] : 'unknown'
    return `Suricata IDS Alert (severity:${severity})`
  }

  // For CrowdSec alerts, return scenario as-is
  return alert.scenario
}

/**
 * Format alert reason/detail from scenario field
 * For Suricata alerts: Extract signature text (e.g., "ET CINS Active Threat Intelligence...")
 * For CrowdSec alerts: Use message field if different from scenario
 */
const formatAlertReason = (alert) => {
  if (!alert.scenario) return alert.message || ''

  // Check if this is a Suricata alert
  if (alert.scenario.startsWith('Suricata IDS Alert:')) {
    // Extract the signature text after "Suricata IDS Alert: "
    const signatureText = alert.scenario.replace(/^Suricata IDS Alert:\s*/, '')
    return signatureText
  }

  // For CrowdSec alerts, use message if it's different from scenario
  if (alert.message && alert.message !== alert.scenario) {
    return alert.message
  }

  // Otherwise return empty (title already shows scenario)
  return ''
}

const formatDate = (dateString) => {
  if (!dateString) return 'N/A'
  const date = new Date(dateString)
  const now = new Date()
  const diff = now - date
  const minutes = Math.floor(diff / 60000)
  const hours = Math.floor(diff / 3600000)
  const days = Math.floor(diff / 86400000)

  if (minutes < 1) return 'Just now'
  if (minutes < 60) return `${minutes}m ago`
  if (hours < 24) return `${hours}h ago`
  if (days < 7) return `${days}d ago`
  return date.toLocaleDateString()
}

// Severity filter functions
const toggleSeverity = (severity) => {
  const index = selectedSeverities.value.indexOf(severity)
  if (index > -1) {
    selectedSeverities.value.splice(index, 1)
  } else {
    selectedSeverities.value.push(severity)
  }
}

const getSeverityButtonActiveClass = (severity) => {
  // Using semantic theme colors for severity levels
  const classes = {
    critical: 'bg-error-100 dark:bg-error-900/30 text-error-700 dark:text-error-300 border-error-300 dark:border-error-700',
    high: 'bg-warning-100 dark:bg-warning-900/30 text-warning-700 dark:text-warning-300 border-warning-300 dark:border-warning-700',
    medium: 'bg-warning-100 dark:bg-warning-900/30 text-warning-700 dark:text-warning-300 border-warning-300 dark:border-warning-700',
    low: 'bg-info-100 dark:bg-info-900/30 text-info-700 dark:text-info-300 border-info-300 dark:border-info-700'
  }
  return classes[severity] || 'bg-gray-100 dark:bg-gray-700'
}

const getSeverityDotClass = (severity) => {
  // Using semantic theme colors for severity indicator dots
  const classes = {
    critical: 'bg-error-600 dark:bg-error-400',
    high: 'bg-warning-600 dark:bg-warning-400',
    medium: 'bg-warning-600 dark:bg-warning-400',
    low: 'bg-info-600 dark:bg-info-400'
  }
  return classes[severity] || 'bg-gray-400'
}
</script>

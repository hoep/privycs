<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-warning-600 rounded-lg flex items-center justify-center">
                <BellIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  Security Alerts
                </h1>
                <p class="text-sm text-text-secondary">
                  Real-time security alerts across all agents
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-2">
            <!-- Severity Filter -->
            <div class="flex items-center space-x-1 card border border-border rounded-lg p-0.5">
              <button
                v-for="severity in ['critical', 'high', 'medium', 'low']"
                :key="severity"
                @click="toggleSeverity(severity)"
                :class="[
                  selectedSeverities.includes(severity)
                    ? getSeverityButtonActiveClass(severity)
                    : 'text-text hover:bg-surface-tertiary',
                  'inline-flex items-center px-2.5 py-1.5 text-xs rounded-md font-medium transition-all'
                ]"
              >
                <span :class="['w-1.5 h-1.5 rounded-full mr-1.5', selectedSeverities.includes(severity) ? getSeverityDotClass(severity) : 'bg-surface-tertiary']"></span>
                {{ severity.charAt(0).toUpperCase() + severity.slice(1) }}
              </button>
            </div>

            <!-- Time Range Selector -->
            <div class="flex items-center space-x-1 card border border-border rounded-lg p-0.5">
              <button
                v-for="range in timeRanges"
                :key="range.value"
                @click="selectTimeRange(range.value)"
                :class="[
                  selectedTimeRange === range.value
                    ? 'bg-primary-600 text-white font-semibold'
                    : 'text-text hover:bg-surface-tertiary',
                  'px-2.5 py-1.5 text-xs rounded-md transition-all'
                ]"
              >
                {{ range.label }}
              </button>
            </div>

            <!-- Agent Filter -->
            <Menu as="div" class="relative inline-block">
              <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-1.5 text-xs font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
                {{ selectedAgentId ? getAgentName(selectedAgentId) : 'All Agents' }}
                <ChevronDownIcon class="-mr-1 size-4 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-2 w-64 origin-top-left rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button @click="selectedAgentId = ''; currentPage = 1"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center px-4 py-2 text-sm w-full text-left text-text']">
                        All Agents
                      </button>
                    </MenuItem>
                    <MenuItem v-for="agent in agents" :key="agent.id" v-slot="{ active }">
                      <button @click="selectedAgentId = agent.id; currentPage = 1"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center px-4 py-2 text-sm w-full text-left text-text']">
                        {{ agent.hostname || agent.id }}
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>

            <button
              @click="refreshAlerts"
              :disabled="isRefreshing"
              class="inline-flex items-center px-3 py-1.5 card border border-border rounded-lg text-xs font-medium text-text hover:bg-surface-tertiary transition-colors"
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
        <!-- Stats Summary - Severity-based cards like Security/Intrusion view -->
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
          <!-- Critical Alerts -->
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Critical</p>
                  <p class="mt-3 text-4xl font-bold text-error-600 dark:text-error-400 tabular-nums leading-tight">{{ criticalAlerts }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-surface-secondary rounded-lg">
                    <ExclamationTriangleIcon class="h-7 w-7 text-error-600 dark:text-error-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Highest severity threats</p>
            </div>
            <div class="h-1 bg-error-500"></div>
          </div>

          <!-- High Severity Alerts -->
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">High</p>
                  <p class="mt-3 text-4xl font-bold text-warning-600 dark:text-warning-400 tabular-nums leading-tight">{{ highAlerts }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-surface-secondary rounded-lg">
                    <ExclamationTriangleIcon class="h-7 w-7 text-warning-600 dark:text-warning-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">High priority threats</p>
            </div>
            <div class="h-1 bg-warning-500"></div>
          </div>

          <!-- Medium Severity Alerts -->
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Medium</p>
                  <p class="mt-3 text-4xl font-bold text-info-600 dark:text-info-400 tabular-nums leading-tight">{{ mediumAlerts }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-surface-secondary rounded-lg">
                    <BellIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Moderate threats</p>
            </div>
            <div class="h-1 bg-info-500"></div>
          </div>

          <!-- Total Alerts -->
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ totalAlerts }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-surface-secondary rounded-lg">
                    <ShieldCheckIcon class="h-7 w-7 text-text-secondary" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">All alerts in time range</p>
            </div>
            <div class="h-1 bg-surface-tertiary"></div>
          </div>
        </div>

        <!-- Alerts Card Stream -->
        <div class="card overflow-hidden">
          <div class="px-6 py-4 border-b border-border flex items-center justify-between">
            <h3 class="text-base font-semibold text-text">{{ filteredAlerts.length }} Alerts</h3>
            <div class="flex items-center gap-2 text-sm text-text-secondary">
              <span>{{ paginationStart }}-{{ paginationEnd }} of {{ filteredAlerts.length }}</span>
              <button @click="currentPage--" :disabled="currentPage <= 1" class="p-1 rounded hover:bg-surface-hover disabled:opacity-30">
                <ChevronLeftIcon class="h-4 w-4" />
              </button>
              <button @click="currentPage++" :disabled="currentPage >= totalPages" class="p-1 rounded hover:bg-surface-hover disabled:opacity-30">
                <ChevronRightIcon class="h-4 w-4" />
              </button>
            </div>
          </div>
          <div class="divide-y divide-border max-h-[600px] overflow-y-auto">
            <!-- Empty State -->
            <div v-if="filteredAlerts.length === 0" class="px-6 py-12 text-center">
              <ShieldCheckIcon class="mx-auto h-12 w-12 text-text-secondary" />
              <p class="mt-2 text-sm text-text-secondary">No security alerts in selected time range</p>
              <p class="text-xs text-text-secondary">All systems secure</p>
            </div>
            <!-- Alert Cards -->
            <div v-for="alert in paginatedAlerts" :key="alert.id"
              class="px-6 py-4 hover:bg-surface-hover transition-colors">
              <div class="flex items-start gap-4">
                <!-- Severity indicator -->
                <div class="flex-shrink-0 mt-1">
                  <span class="h-3 w-3 rounded-full block" :class="severityDotClass(alert.severity)" />
                </div>
                <!-- Content -->
                <div class="flex-1 min-w-0">
                  <div class="flex items-center gap-2 mb-1">
                    <div
                      class="flex items-center gap-1 cursor-pointer"
                      @mouseenter="showTooltip($event, alert.ip_address)"
                      @mouseleave="hideTooltip"
                    >
                      <FlagIcon
                        v-if="geolocationAvailable && getGeoData(alert.ip_address)"
                        :country-code="getGeoData(alert.ip_address)?.country_code"
                        :show-tooltip="false"
                        size="sm"
                      />
                      <span class="text-sm font-semibold text-text">{{ formatIP(alert.ip_address) || 'N/A' }}</span>
                    </div>
                    <span class="text-xs px-2 py-0.5 rounded-full font-medium" :class="severityBadgeClass(alert.severity)">{{ alert.severity }}</span>
                    <span v-if="alert.events_count" class="text-xs px-2 py-0.5 rounded-full bg-surface-secondary text-text-secondary">{{ alert.events_count }} events</span>
                    <span v-if="alert.simulated" class="text-xs px-2 py-0.5 rounded-full bg-info-100 dark:bg-info-900/30 text-info-800 dark:text-info-300">Sim</span>
                  </div>
                  <p class="text-sm text-text truncate">{{ formatAlertTitle(alert) }}</p>
                  <div class="mt-0.5">
                    <ThreatCategoryBadge
                      v-if="alert.threat_category_name"
                      :domain="alert.threat_domain"
                      :category-id="alert.threat_category_id"
                      :category-name="alert.threat_category_name"
                      :subcategory-id="alert.threat_subcategory_id"
                      :subcategory-name="alert.threat_subcategory_name"
                      :severity="alert.threat_severity"
                    />
                    <span v-else class="text-xs text-text-tertiary">{{ formatAlertReason(alert) }}</span>
                  </div>
                  <div class="flex items-center gap-3 mt-1 text-xs text-text-tertiary">
                    <span>{{ getAgentName(alert.agent_id) }}</span>
                    <span>{{ formatDate(alert.created_at) }}</span>
                  </div>
                </div>
              </div>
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
  ChevronRightIcon,
  ChevronDownIcon
} from '@heroicons/vue/24/outline'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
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
const selectedAgentId = ref('')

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

// Filter alerts by selected severities and agent
const filteredAlerts = computed(() => {
  return alerts.value.filter(alert => {
    // Agent filter
    if (selectedAgentId.value && alert.agent_id !== selectedAgentId.value) return false
    // Severity filter
    if (selectedSeverities.value.length > 0) {
      const severity = alert.severity?.toLowerCase() || 'unknown'
      if (!selectedSeverities.value.includes(severity)) return false
    }
    return true
  })
})

// Agent-filtered alerts (for stat cards -- filters by agent but NOT by severity)
const agentFilteredAlerts = computed(() => {
  if (!selectedAgentId.value) return alerts.value
  return alerts.value.filter(a => a.agent_id === selectedAgentId.value)
})

const totalAlerts = computed(() => agentFilteredAlerts.value.length)

// Severity-based counts (react to agent filter, show all severities)
const criticalAlerts = computed(() => {
  return agentFilteredAlerts.value.filter(a => a.severity?.toLowerCase() === 'critical').length
})
const highAlerts = computed(() => {
  return agentFilteredAlerts.value.filter(a => a.severity?.toLowerCase() === 'high').length
})
const mediumAlerts = computed(() => {
  return agentFilteredAlerts.value.filter(a => a.severity?.toLowerCase() === 'medium').length
})
const lowAlerts = computed(() => {
  return agentFilteredAlerts.value.filter(a => a.severity?.toLowerCase() === 'low').length
})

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
const totalPages = computed(() => Math.max(1, Math.ceil(filteredAlerts.value.length / itemsPerPage.value)))
const paginatedAlerts = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage.value
  const end = start + itemsPerPage.value
  return filteredAlerts.value.slice(start, end)
})
const paginationStart = computed(() => filteredAlerts.value.length === 0 ? 0 : ((currentPage.value - 1) * itemsPerPage.value) + 1)
const paginationEnd = computed(() => Math.min(currentPage.value * itemsPerPage.value, filteredAlerts.value.length))

function severityDotClass(severity) {
  switch (severity?.toLowerCase()) {
    case 'critical': return 'bg-error-500'
    case 'high': return 'bg-warning-500'
    case 'medium': return 'bg-warning-400'
    default: return 'bg-primary-400'
  }
}

function severityBadgeClass(severity) {
  switch (severity?.toLowerCase()) {
    case 'critical': return 'bg-error-100 text-error-700 dark:bg-error-900/30 dark:text-error-300'
    case 'high': return 'bg-warning-100 text-warning-700 dark:bg-warning-900/30 dark:text-warning-300'
    case 'medium': return 'bg-warning-100 text-warning-700 dark:bg-warning-900/30 dark:text-warning-300'
    default: return 'bg-primary-100 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300'
  }
}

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
    critical: 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300 border-error-300 dark:border-error-700',
    high: 'bg-primary-100 dark:bg-primary-900/30 text-warning-700 dark:text-warning-300 border-warning-300 dark:border-warning-700',
    medium: 'bg-primary-100 dark:bg-primary-900/30 text-warning-700 dark:text-warning-300 border-warning-300 dark:border-warning-700',
    low: 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300 border-info-300 dark:border-info-700'
  }
  return classes[severity] || 'bg-surface-tertiary'
}

const getSeverityDotClass = (severity) => {
  // Using distinct colors per severity level (matching Security/Intrusion view)
  const classes = {
    critical: 'bg-error-600 dark:bg-error-400',
    high: 'bg-warning-600 dark:bg-warning-400',
    medium: 'bg-warning-600 dark:bg-warning-400',
    low: 'bg-primary-600 dark:bg-info-400'
  }
  return classes[severity] || 'bg-surface-tertiary'
}
</script>

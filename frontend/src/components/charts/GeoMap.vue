<template>
  <div class="space-y-6">
    <!-- Header with Filters -->
    <div class="flex items-center justify-between">
      <div>
        <h2 class="text-2xl font-bold text-gray-900 dark:text-white">
          {{ selectedDataType === 'bans' ? 'Global Ban Distribution' : 'Global Alerts Distribution' }}
        </h2>
        <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">
          {{ selectedDataType === 'bans' ? 'Geographic distribution of banned IPs across all agents' : 'Geographic distribution of suspicious IPs across all agents' }}
        </p>
      </div>
      <div class="flex items-center space-x-2 flex-wrap gap-1.5">
        <!-- Data Type Filter -->
        <div class="flex items-center space-x-1 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg p-0.5">
          <button
            v-for="type in dataTypes"
            :key="type.value"
            @click="selectDataType(type.value)"
            :disabled="isLoading"
            :class="[
              selectedDataType === type.value
                ? 'bg-info-600 text-white font-semibold'
                : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700',
              'px-3 py-1.5 text-xs rounded-md transition-all disabled:opacity-50'
            ]"
          >
            {{ type.label }}
          </button>
        </div>

        <!-- Time Range Filter -->
        <div class="flex items-center space-x-1 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg p-0.5">
          <button
            v-for="range in timeRanges"
            :key="range.value"
            @click="selectTimeRange(range.value)"
            :disabled="isLoading"
            :class="[
              selectedTimeRange === range.value
                ? 'bg-error-600 text-white font-semibold'
                : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700',
              'px-2.5 py-1.5 text-xs rounded-md transition-all disabled:opacity-50'
            ]"
          >
            {{ range.label }}
          </button>
        </div>

        <!-- Vectors Toggle (only for Alerts) -->
        <div v-if="selectedDataType === 'alerts'" class="flex items-center bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg px-2.5 py-1.5">
          <label class="flex items-center cursor-pointer">
            <input
              type="checkbox"
              v-model="showAttackVectors"
              @change="createChart"
              class="w-3.5 h-3.5 text-error-600 bg-gray-100 border-gray-300 rounded focus:ring-error-500 dark:focus:ring-error-600 dark:ring-offset-gray-800 focus:ring-2 dark:bg-gray-700 dark:border-gray-600"
            />
            <span class="ml-1.5 text-xs font-medium text-gray-700 dark:text-gray-300">
              Vectors
            </span>
          </label>
        </div>

        <!-- Attack Vector Time Range (only when enabled) -->
        <div v-if="selectedDataType === 'alerts' && showAttackVectors" class="flex items-center space-x-1 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg p-0.5">
          <button
            v-for="range in attackVectorTimeRanges"
            :key="range.value"
            @click="selectAttackVectorTimeRange(range.value)"
            :disabled="isLoading"
            :class="[
              attackVectorTimeRange === range.value
                ? 'bg-warning-600 text-white font-semibold'
                : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700',
              'px-2.5 py-1.5 text-xs rounded-md transition-all disabled:opacity-50'
            ]"
          >
            {{ range.label }}
          </button>
        </div>
      </div>
    </div>

    <!-- Statistics Cards -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <!-- Total Bans/Alerts -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                {{ selectedDataType === 'bans' ? 'Total Bans' : 'Total Alerts' }}
              </p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ totalBans }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-error-100 dark:bg-error-900/30 rounded-lg">
                <svg class="h-7 w-7 text-error-600 dark:text-error-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
                </svg>
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">In selected time range</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-error-500 to-error-600"></div>
      </div>

      <!-- Countries -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Countries</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ totalCountries }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                <svg class="h-7 w-7 text-info-600 dark:text-info-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3.055 11H5a2 2 0 012 2v1a2 2 0 002 2 2 2 0 012 2v2.945M8 3.935V5.5A2.5 2.5 0 0010.5 8h.5a2 2 0 012 2 2 2 0 104 0 2 2 0 012-2h1.064M15 20.488V18a2 2 0 012-2h3.064M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">With security events</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-info-500 to-info-600"></div>
      </div>

      <!-- Top Aggressor -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Top Aggressor</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ topCountry.name || '-' }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-error-100 dark:bg-error-900/30 rounded-lg">
                <ShieldExclamationIcon class="h-7 w-7 text-error-600 dark:text-error-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">{{ topCountry.count || 0 }} {{ selectedDataType === 'bans' ? 'bans' : 'alerts' }}</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-error-500 to-error-600"></div>
      </div>

      <!-- Unique IPs -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Unique IPs</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ uniqueIPs }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                <svg class="h-7 w-7 text-secondary-600 dark:text-secondary-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 21a4 4 0 01-4-4V5a2 2 0 012-2h4a2 2 0 012 2v12a4 4 0 01-4 4zm0 0h12a2 2 0 002-2v-4a2 2 0 00-2-2h-2.343M11 7.343l1.657-1.657a2 2 0 012.828 0l2.829 2.829a2 2 0 010 2.828l-8.486 8.485M7 17h.01" />
                </svg>
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Across all {{ selectedDataType === 'bans' ? 'bans' : 'alerts' }}</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-secondary-500 to-secondary-600"></div>
      </div>
    </div>

    <!-- Map Container -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
      <div v-if="isLoading" class="flex items-center justify-center" style="height: 70vh; min-height: 500px;">
        <div class="text-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-error-600 mx-auto"></div>
          <p class="mt-4 text-sm text-gray-500 dark:text-gray-400">Loading geographic data...</p>
        </div>
      </div>
      <div v-else-if="hasError" class="flex items-center justify-center" style="height: 70vh; min-height: 500px;">
        <div class="text-center">
          <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
          </svg>
          <p class="mt-4 text-sm text-gray-500 dark:text-gray-400">Failed to load geographic data</p>
        </div>
      </div>
      <div v-else ref="chartRef" class="w-full" style="height: 70vh; min-height: 500px;"></div>
    </div>

    <!-- Top Countries List -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
      <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">
        {{ selectedDataType === 'bans' ? 'Top 10 Countries by Bans' : 'Top 10 Countries by Alerts' }}
      </h3>
      <div v-if="topCountriesList.length > 0" class="space-y-2">
        <div v-for="(country, index) in topCountriesList" :key="country.name" class="flex items-center">
          <div class="flex items-center space-x-3 flex-1 min-w-0">
            <span class="text-sm font-medium text-gray-500 dark:text-gray-400 w-6 flex-shrink-0">{{ index + 1 }}.</span>
            <div class="flex-shrink-0">
              <FlagIcon :country-code="country.code" size="md" />
            </div>
            <span class="text-sm font-medium text-gray-900 dark:text-white max-w-[120px]" style="line-height: 1.15; display: inline-block;">{{ country.name }}</span>
          </div>
          <div class="flex items-center space-x-4 flex-shrink-0">
            <div class="w-32 bg-gray-200 dark:bg-gray-700 rounded-full h-2">
              <div
                class="bg-gradient-to-r from-warning-500 to-error-600 h-2 rounded-full transition-all duration-500"
                :style="{ width: country.percentage + '%' }"
              ></div>
            </div>
            <span class="text-sm font-semibold text-gray-900 dark:text-white w-16 text-right">{{ country.count }}</span>
          </div>
        </div>
      </div>
      <div v-else class="text-center py-8">
        <p class="text-sm text-gray-500 dark:text-gray-400">No ban data available for the selected time range</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch, nextTick } from 'vue'
import * as echarts from 'echarts'
import { ShieldExclamationIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useGeolocation } from '@/composables/useGeolocation'
import { useTheme } from '@/composables/useTheme'
import { useToast } from '@/composables/useToast'
import { useChartThemeStore } from '@/stores/chartTheme'
import FlagIcon from '@/components/ui/FlagIcon.vue'

interface GeoBanData {
  country: string
  country_code: string
  count: number
  latitude: number
  longitude: number
  ips: string[]
}

interface AttackVector {
  from: [number, number] // [longitude, latitude] of attacker
  to: [number, number]   // [longitude, latitude] of agent
  attackerIp: string
  agentId: string
  timestamp: Date
}

const props = defineProps<{
  serverId?: string // Optional - if provided, shows data for single server, otherwise all servers
}>()

const { isDark } = useTheme()
const { batchLookupIPs } = useGeolocation()
const { warning } = useToast()
const chartThemeStore = useChartThemeStore()

// Get semantic colors for the heatmap
const getHeatmapColors = () => {
  const warningColor = chartThemeStore.getSemanticColor('warning')
  const errorColor = chartThemeStore.getSemanticColor('error')
  // Generate gradient from warning (light) to error (dark)
  return [
    warningColor + '33', // 20% opacity
    warningColor + '66', // 40% opacity
    warningColor + 'AA', // 67% opacity
    warningColor,        // full warning
    errorColor + 'CC',   // 80% opacity error
    errorColor           // full error
  ]
}

// Get error color with transparency for scatter/line effects
const getErrorColorRGBA = (opacity: number = 0.8) => {
  const errorHex = chartThemeStore.getSemanticColor('error')
  // Convert hex to rgba
  const r = parseInt(errorHex.slice(1, 3), 16)
  const g = parseInt(errorHex.slice(3, 5), 16)
  const b = parseInt(errorHex.slice(5, 7), 16)
  return `rgba(${r}, ${g}, ${b}, ${opacity})`
}

const chartRef = ref<HTMLElement | null>(null)
let chartInstance: echarts.ECharts | null = null

const isLoading = ref(true)
const hasError = ref(false)
const selectedDataType = ref('bans')
const selectedTimeRange = ref('1h') // Default: 1 hour
const geoBanData = ref<GeoBanData[]>([])
const attackVectors = ref<AttackVector[]>([])
const showAttackVectors = ref(false) // Default: hidden
const attackVectorTimeRange = ref('1d') // Default: 1 day

const dataTypes = [
  { label: 'Bans', value: 'bans' },
  { label: 'Alerts', value: 'alerts' }
]

const timeRanges = [
  { label: '1H', value: '1h' },
  { label: '1D', value: '1d' },
  { label: '1W', value: '1w' },
  { label: '1M', value: '1m' },
  { label: '1Y', value: '1y' }
]

const attackVectorTimeRanges = [
  { label: '1H', value: '1h' },
  { label: '1D', value: '1d' },
  { label: '1W', value: '1w' },
  { label: '1M', value: '1m' }
]

// Computed statistics
const totalBans = computed(() => {
  return geoBanData.value.reduce((sum, item) => sum + item.count, 0)
})

const totalCountries = computed(() => {
  return new Set(geoBanData.value.map(item => item.country_code)).size
})

const uniqueIPs = computed(() => {
  const allIPs = new Set<string>()
  geoBanData.value.forEach(item => {
    item.ips.forEach(ip => allIPs.add(ip))
  })
  return allIPs.size
})

const topCountry = computed(() => {
  if (geoBanData.value.length === 0) return { name: null, count: 0 }

  const countryTotals = new Map<string, { name: string, count: number }>()
  geoBanData.value.forEach(item => {
    const existing = countryTotals.get(item.country_code) || { name: item.country, count: 0 }
    existing.count += item.count
    countryTotals.set(item.country_code, existing)
  })

  const sortedCountries = Array.from(countryTotals.values()).sort((a, b) => b.count - a.count)
  return sortedCountries[0] || { name: null, count: 0 }
})

const topCountriesList = computed(() => {
  const countryTotals = new Map<string, { name: string, code: string, count: number }>()

  geoBanData.value.forEach(item => {
    const existing = countryTotals.get(item.country_code) || {
      name: item.country,
      code: item.country_code,
      count: 0
    }
    existing.count += item.count
    countryTotals.set(item.country_code, existing)
  })

  const sortedCountries = Array.from(countryTotals.values()).sort((a, b) => b.count - a.count).slice(0, 10)
  const maxCount = sortedCountries[0]?.count || 1

  return sortedCountries.map(country => ({
    ...country,
    percentage: (country.count / maxCount) * 100
  }))
})

// Load ban/alert data with geolocation
const loadBanData = async () => {
  isLoading.value = true
  hasError.value = false

  try {
    // Calculate time range
    const now = new Date()
    let startTime: Date

    switch (selectedTimeRange.value) {
      case '1h':
        startTime = new Date(now.getTime() - 60 * 60 * 1000)
        break
      case '1d':
        startTime = new Date(now.getTime() - 24 * 60 * 60 * 1000)
        break
      case '1w':
        startTime = new Date(now.getTime() - 7 * 24 * 60 * 60 * 1000)
        break
      case '1m':
        startTime = new Date(now.getTime() - 30 * 24 * 60 * 60 * 1000)
        break
      case '1y':
        startTime = new Date(now.getTime() - 365 * 24 * 60 * 60 * 1000)
        break
      default:
        startTime = new Date(now.getTime() - 7 * 24 * 60 * 60 * 1000)
    }

    // Load servers
    const servers = await apiRequest('/api/servers')
    if (!servers || servers.length === 0) {
      geoBanData.value = []
      return
    }

    // Filter servers if serverId is provided
    const targetServers = props.serverId
      ? servers.filter(s => s.id === props.serverId)
      : servers

    // Collect all IPs from all agents with their counts
    const ipCounts = new Map<string, number>()

    if (selectedDataType.value === 'bans') {
      // Load Bans
      // Clear attack vectors when showing bans
      attackVectors.value = []

      for (const server of targetServers) {
        try {
          // Load CrowdSec decisions (bans)
          const response = await apiRequest(`/api/v1/admin/agent/${server.id}/crowdsec/decisions`)

          if (response.success && response.decisions) {
            response.decisions.forEach((decision: any) => {
              if (!decision.ip_address) return

              // Check if ban is within time range
              const banTime = decision.created_at ? new Date(decision.created_at) : null
              if (banTime && banTime >= startTime) {
                const currentCount = ipCounts.get(decision.ip_address) || 0
                ipCounts.set(decision.ip_address, currentCount + 1)
              }
            })
          }
        } catch (error) {
          console.error(`Failed to load decisions for agent ${server.id}:`, error)
        }
      }
    } else {
      // Load Alerts - CONSOLIDATED (CrowdSec + Suricata)
      // Collect alert data for attack vectors (only for 1h timeframe)
      const alertsForVectors: Array<{ attackerIp: string, agentId: string, agentPublicIp: string, timestamp: Date }> = []

      for (const server of targetServers) {
        try {
          // Load CrowdSec alerts
          const crowdsecResponse = await apiRequest(`/api/v1/admin/agent/${server.id}/crowdsec/alerts?limit=1000`)

          if (crowdsecResponse.success && crowdsecResponse.alerts) {

            crowdsecResponse.alerts.forEach((alert: any) => {
              if (!alert.ip_address) return

              // Check if alert is within time range
              const alertTime = alert.created_at ? new Date(alert.created_at) : null
              if (alertTime && alertTime >= startTime) {
                const currentCount = ipCounts.get(alert.ip_address) || 0
                ipCounts.set(alert.ip_address, currentCount + 1)

                // Collect for attack vectors based on selected timeframe
                let vectorTimeLimit: Date
                switch (attackVectorTimeRange.value) {
                  case '1h':
                    vectorTimeLimit = new Date(now.getTime() - 60 * 60 * 1000)
                    break
                  case '1d':
                    vectorTimeLimit = new Date(now.getTime() - 24 * 60 * 60 * 1000)
                    break
                  case '1w':
                    vectorTimeLimit = new Date(now.getTime() - 7 * 24 * 60 * 60 * 1000)
                    break
                  case '1m':
                    vectorTimeLimit = new Date(now.getTime() - 30 * 24 * 60 * 60 * 1000)
                    break
                  default:
                    vectorTimeLimit = new Date(now.getTime() - 24 * 60 * 60 * 1000)
                }

                if (alertTime >= vectorTimeLimit) {
                  // Try multiple fields for agent IP
                  const targetIp = server.public_ip || server.publicIp || server.public_ipv4 || server.endpoint || server.host || null

                  if (targetIp) {
                    alertsForVectors.push({
                      attackerIp: alert.ip_address,
                      agentId: server.id,
                      agentPublicIp: targetIp,
                      timestamp: alertTime
                    })
                  }
                }
              }
            })
          }

          // Load Suricata alerts (consolidated with CrowdSec)
          // Convert selectedTimeRange to API format for Suricata
          let suricataTimeRange = '24h' // Default
          switch (selectedTimeRange.value) {
            case '1h':
              suricataTimeRange = '1h'
              break
            case '1d':
              suricataTimeRange = '24h'
              break
            case '1w':
              suricataTimeRange = '7d'
              break
            case '1m':
              suricataTimeRange = '30d'
              break
          }

          const suricataResponse = await apiRequest(`/api/v1/admin/suricata/alerts?agent_id=${server.id}&time_range=${suricataTimeRange}&limit=0`)

          if (suricataResponse.status === 'success' && suricataResponse.data?.alerts) {
            console.log(`[GeoMap] Loaded ${suricataResponse.data.alerts.length} Suricata alerts for agent ${server.id} (${suricataTimeRange})`)

            suricataResponse.data.alerts.forEach((alert: any) => {
              // Suricata alerts use 'src_ip' field instead of 'ip_address'
              const alertIp = alert.src_ip || alert.ip_address
              if (!alertIp) return

              // Check if alert is within time range (timestamp field)
              const alertTime = alert.timestamp || alert.created_at ? new Date(alert.timestamp || alert.created_at) : null
              if (alertTime && alertTime >= startTime) {
                const currentCount = ipCounts.get(alertIp) || 0
                ipCounts.set(alertIp, currentCount + 1)

                // Collect for attack vectors based on selected timeframe
                let vectorTimeLimit: Date
                switch (attackVectorTimeRange.value) {
                  case '1h':
                    vectorTimeLimit = new Date(now.getTime() - 60 * 60 * 1000)
                    break
                  case '1d':
                    vectorTimeLimit = new Date(now.getTime() - 24 * 60 * 60 * 1000)
                    break
                  case '1w':
                    vectorTimeLimit = new Date(now.getTime() - 7 * 24 * 60 * 60 * 1000)
                    break
                  case '1m':
                    vectorTimeLimit = new Date(now.getTime() - 30 * 24 * 60 * 60 * 1000)
                    break
                  default:
                    vectorTimeLimit = new Date(now.getTime() - 24 * 60 * 60 * 1000)
                }

                if (alertTime >= vectorTimeLimit) {
                  // Try multiple fields for agent IP
                  const targetIp = server.public_ip || server.publicIp || server.public_ipv4 || server.endpoint || server.host || null

                  if (targetIp) {
                    alertsForVectors.push({
                      attackerIp: alertIp,
                      agentId: server.id,
                      agentPublicIp: targetIp,
                      timestamp: alertTime
                    })
                  }
                }
              }
            })
          }

        } catch (error) {
          console.error(`Failed to load alerts for agent ${server.id}:`, error)
        }
      }

      // Build attack vectors based on selected timeframe
      if (alertsForVectors.length > 0) {
        // Collect all IPs that need geolocation (attackers + agents)
        const attackerIps = [...new Set(alertsForVectors.map(a => a.attackerIp))]
        const agentIps = [...new Set(alertsForVectors.map(a => a.agentPublicIp))]
        const allVectorIps = [...attackerIps, ...agentIps]

        // Batch lookup geolocation for all IPs
        const vectorGeoResults = await batchLookupIPs(allVectorIps)

        // Build attack vectors
        const vectors: AttackVector[] = []
        alertsForVectors.forEach(alert => {
          const attackerGeo = vectorGeoResults.get(alert.attackerIp)
          const agentGeo = vectorGeoResults.get(alert.agentPublicIp)

          if (attackerGeo && agentGeo && attackerGeo.longitude && attackerGeo.latitude && agentGeo.longitude && agentGeo.latitude) {
            vectors.push({
              from: [attackerGeo.longitude, attackerGeo.latitude],
              to: [agentGeo.longitude, agentGeo.latitude],
              attackerIp: alert.attackerIp,
              agentId: alert.agentId,
              timestamp: alert.timestamp
            })
          }
        })

        attackVectors.value = vectors
      } else {
        attackVectors.value = []
      }
    }

    // Get unique IPs
    const uniqueIPsList = Array.from(ipCounts.keys())

    if (uniqueIPsList.length === 0) {
      geoBanData.value = []
      return
    }

    // Batch lookup geolocation for all IPs
    const geoResults = await batchLookupIPs(uniqueIPsList)

    // Aggregate by location (group by coordinates rounded to ~100km)
    const locationMap = new Map<string, GeoBanData>()

    geoResults.forEach((geoData, ip) => {
      if (!geoData || !geoData.latitude || !geoData.longitude) return

      // Round coordinates to ~1 degree (~100km)
      const roundedLat = Math.round(geoData.latitude)
      const roundedLng = Math.round(geoData.longitude)
      const locationKey = `${geoData.country_code}_${roundedLat}_${roundedLng}`

      const existing = locationMap.get(locationKey)
      const banCount = ipCounts.get(ip) || 1

      if (existing) {
        existing.count += banCount
        existing.ips.push(ip)
      } else {
        locationMap.set(locationKey, {
          country: geoData.country,
          country_code: geoData.country_code,
          count: banCount,
          latitude: geoData.latitude,
          longitude: geoData.longitude,
          ips: [ip]
        })
      }
    })

    geoBanData.value = Array.from(locationMap.values())
  } catch (error) {
    console.error('Failed to load ban data:', error)
    hasError.value = true
  } finally {
    isLoading.value = false
  }
}

// Create ECharts map
const createChart = async () => {
  if (!chartRef.value) return

  await nextTick()

  // Dispose existing chart
  if (chartInstance) {
    chartInstance.dispose()
    chartInstance = null
  }

  // Initialize chart with container size
  chartInstance = echarts.init(chartRef.value, isDark.value ? 'dark' : undefined)

  // Aggregate data by country for choropleth
  const countryData = new Map<string, number>()
  geoBanData.value.forEach(item => {
    const existing = countryData.get(item.country) || 0
    countryData.set(item.country, existing + item.count)
  })

  const countryMapData = Array.from(countryData.entries()).map(([name, value]) => ({
    name,
    value
  }))

  // Prepare scatter data (bubbles at coordinates)
  const dataLabel = selectedDataType.value === 'bans' ? 'bans' : 'alerts'
  const scatterData = geoBanData.value.map(item => ({
    name: `${item.country} - ${item.count} ${dataLabel}`,
    value: [item.longitude, item.latitude, item.count]
  }))

  const maxBans = Math.max(...geoBanData.value.map(d => d.count), 1)
  const minBans = Math.min(...geoBanData.value.map(d => d.count), 0)

  const option: echarts.EChartsOption = {
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'item',
      formatter: (params: any) => {
        const label = selectedDataType.value === 'bans' ? 'Bans' : 'Alerts'
        if (params.seriesType === 'scatter') {
          return `${params.data.name}`
        } else if (params.seriesType === 'map') {
          return `${params.name}<br/>Total ${label}: ${params.value || 0}`
        }
        return params.name
      },
      backgroundColor: isDark.value ? 'rgba(0, 0, 0, 0.9)' : 'rgba(255, 255, 255, 0.9)',
      borderColor: isDark.value ? '#444' : '#ddd',
      textStyle: {
        color: isDark.value ? '#fff' : '#333'
      }
    },
    visualMap: [
      {
        // For scatter bubbles
        show: false,
        seriesIndex: 0,
        min: minBans,
        max: maxBans,
        dimension: 2,
        inRange: {
          symbolSize: [10, 50]
        }
      },
      {
        // For country coloring
        left: 'left',
        bottom: '20px',
        seriesIndex: 1,
        min: 0,
        max: Math.max(...Array.from(countryData.values()), 1),
        text: ['High', 'Low'],
        calculable: true,
        inRange: {
          color: getHeatmapColors() // Theme-aware gradient from warning to error
        },
        textStyle: {
          color: isDark.value ? '#9CA3AF' : '#6B7280'
        }
      }
    ],
    geo: {
      map: 'world',
      roam: true,
      zoom: 1.5, // 2 Zoomstufen größer (1.0 = 100%, 1.5 = 150%)
      itemStyle: {
        areaColor: isDark.value ? '#4B5563' : '#F3F4F6', // Hellgrau im Dark Mode, Standard im Light Mode
        borderColor: isDark.value ? '#6B7280' : '#D1D5DB'
      },
      emphasis: {
        itemStyle: {
          areaColor: isDark.value ? '#6B7280' : '#E5E7EB'
        },
        label: {
          show: false
        }
      },
      label: {
        show: false
      }
    },
    series: [
      {
        name: 'Regional Bans',
        type: 'scatter',
        coordinateSystem: 'geo',
        data: scatterData,
        symbolSize: (val: any) => {
          const count = val[2]
          const size = 10 + (count / maxBans) * 40
          return Math.min(Math.max(size, 10), 50)
        },
        itemStyle: {
          color: getErrorColorRGBA(0.8), // Theme error color with transparency
          shadowBlur: 10,
          shadowColor: getErrorColorRGBA(0.5)
        },
        emphasis: {
          itemStyle: {
            color: getErrorColorRGBA(1),
            shadowBlur: 20,
            shadowColor: getErrorColorRGBA(0.8)
          }
        }
      },
      {
        name: 'Country Bans',
        type: 'map',
        geoIndex: 0,
        data: countryMapData,
        emphasis: {
          label: {
            show: true,
            color: isDark.value ? '#fff' : '#000'
          }
        }
      },
      // Attack Vectors (animated curved lines) - only show when enabled
      ...(showAttackVectors.value && attackVectors.value.length > 0 ? [{
        name: 'Attack Vectors',
        type: 'lines',
        coordinateSystem: 'geo',
        zlevel: 2,
        effect: {
          show: true,
          period: 4,
          trailLength: 0.4,
          color: chartThemeStore.getSemanticColor('error'),
          symbolSize: 4,
          symbol: 'circle',
          loop: true
        },
        lineStyle: {
          color: chartThemeStore.getSemanticColor('error'),
          width: 2,
          opacity: 0.6,
          curveness: 0.3
        },
        emphasis: {
          lineStyle: {
            width: 3,
            opacity: 0.9
          }
        },
        data: attackVectors.value.map(vector => ({
          coords: [vector.from, vector.to],
          lineStyle: {
            color: chartThemeStore.getSemanticColor('error'),
            width: 2,
            opacity: 0.6,
            curveness: 0.3
          }
        }))
      }] : [])
    ]
  }

  chartInstance.setOption(option)
}

// Data type selection
const selectDataType = async (type: string) => {
  selectedDataType.value = type
  await loadBanData()
  await createChart()
}

// Time range selection
const selectTimeRange = async (range: string) => {
  selectedTimeRange.value = range

  // Show warning for large time ranges
  if (range === '1w') {
    warning('Large time range selected - Loading data for 1 week may take a moment...', 7000)
  } else if (range === '1m') {
    warning('Large time range selected - Loading data for 1 month may take longer...', 7000)
  } else if (range === '1y') {
    warning('Very large time range selected - Loading data for 1 year may take significant time...', 10000)
  }

  await loadBanData()
  await createChart()
}

// Attack vector time range selection
const selectAttackVectorTimeRange = async (range: string) => {
  attackVectorTimeRange.value = range
  await loadBanData()
  await createChart()
}

// Handle theme changes
watch(isDark, async () => {
  await createChart()
})

// Handle window resize
const handleResize = () => {
  if (chartInstance) {
    chartInstance.resize()
  }
}

// Wait for container to have valid dimensions
const waitForContainerDimensions = async (): Promise<void> => {
  return new Promise((resolve) => {
    const checkDimensions = () => {
      if (chartRef.value) {
        const { offsetWidth, offsetHeight } = chartRef.value

        // Only proceed when container has non-zero dimensions
        if (offsetWidth > 0 && offsetHeight > 0) {
          resolve()
        } else {
          // Keep checking until dimensions are valid
          requestAnimationFrame(checkDimensions)
        }
      } else {
        // Container ref not available yet, check again
        requestAnimationFrame(checkDimensions)
      }
    }
    checkDimensions()
  })
}

onMounted(async () => {
  // Register world map from local GeoJSON
  try {
    const response = await fetch('/world.json')
    if (!response.ok) {
      throw new Error(`Failed to fetch world map: ${response.status}`)
    }

    const worldGeoJSON = await response.json()

    // Register the map with echarts
    echarts.registerMap('world', worldGeoJSON)

    console.log('[GeoMap] World map successfully registered')
  } catch (error) {
    console.error('[GeoMap] Failed to load world map:', error)
    hasError.value = true
    return
  }

  // Load data first
  await loadBanData()

  // Wait for Vue to finish rendering the DOM
  await nextTick()

  // Wait for container to have actual dimensions before creating chart
  await waitForContainerDimensions()

  // Now create the chart with proper dimensions
  await createChart()

  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  if (chartInstance) {
    chartInstance.dispose()
    chartInstance = null
  }
  window.removeEventListener('resize', handleResize)
})
</script>

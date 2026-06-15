<template>
  <div>
    <!-- Header with Filters -->
    <div style="display:flex;align-items:center;justify-content:space-between;gap:16px;margin-bottom:20px;flex-wrap:wrap">
      <div>
        <h2 style="font-size:24px;font-weight:700;margin:0;letter-spacing:-.01em;color:var(--fg)">
          {{ selectedDataType === 'bans' ? 'Global Ban Distribution' : 'Global Alerts Distribution' }}
        </h2>
        <p style="font-size:14px;color:var(--fg-3);margin:6px 0 0">
          {{ selectedDataType === 'bans' ? 'Geographic distribution of banned IPs across all agents' : 'Geographic distribution of suspicious IPs across all agents' }}
        </p>
      </div>
      <div style="display:flex;gap:12px;align-items:center;flex-wrap:wrap">
        <!-- Data Type -->
        <div class="seg3">
          <button
            v-for="type in dataTypes"
            :key="type.value"
            @click="selectDataType(type.value)"
            :disabled="isLoading"
            :class="{ on: selectedDataType === type.value }"
          >{{ type.label }}</button>
        </div>

        <!-- Vectors Toggle -->
        <label class="geo-vectog">
          <AppSwitch v-model="showAttackVectors" @update:model-value="createChart" />
          <span>Vectors</span>
        </label>

        <!-- Time Range -->
        <div class="timeseg red">
          <button
            v-for="range in timeRanges"
            :key="range.value"
            @click="selectTimeRange(range.value)"
            :disabled="isLoading"
            :class="{ on: selectedTimeRange === range.value }"
          >{{ range.label }}</button>
        </div>
      </div>
    </div>

    <!-- KPI Cards -->
    <div class="dx-kpis">
      <div class="dx-kpi">
        <div class="top">
          <span class="l">{{ selectedDataType === 'bans' ? 'Total Bans' : 'Total Alerts' }}</span>
          <span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M5 5l14 14"/></svg>
          </span>
        </div>
        <div class="v tabular-nums">{{ totalBans }}</div>
        <div class="d">In selected time range</div>
      </div>
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Countries</span>
          <span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18"/></svg>
          </span>
        </div>
        <div class="v tabular-nums">{{ totalCountries }}</div>
        <div class="d">With security events</div>
      </div>
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Top Aggressor</span>
          <span class="mk" style="background:rgba(238,66,61,.12);color:var(--danger-fg)">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/></svg>
          </span>
        </div>
        <div v-if="topCountriesList[0]?.code" class="agg-hero-flag"><FlagIcon :country-code="topCountriesList[0].code" size="lg" /></div>
        <div class="v lg" style="font-size:22px">{{ topCountry.name || '-' }}</div>
        <div class="d">{{ topCountry.count || 0 }} {{ selectedDataType === 'bans' ? 'bans' : 'alerts' }}<template v-if="totalBans > 0"> &middot; {{ Math.round((topCountry.count / totalBans) * 100) }}% of total</template></div>
      </div>
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Unique IPs</span>
          <span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18M8 4v16"/></svg>
          </span>
        </div>
        <div class="v tabular-nums">{{ uniqueIPs }}</div>
        <div class="d">Across all {{ selectedDataType === 'bans' ? 'bans' : 'alerts' }}</div>
      </div>
    </div>

    <!-- Map -->
    <div class="panel" style="margin:0 0 22px">
      <div v-if="isLoading" class="flex items-center justify-center" style="height:70vh;min-height:500px">
        <div class="text-center">
          <div class="inline-block h-12 w-12 animate-spin rounded-full border-4 border-solid border-r-transparent" style="border-color:var(--teal);border-right-color:transparent"></div>
          <p class="mt-4 text-sm" style="color:var(--fg-3)">Loading geographic data...</p>
        </div>
      </div>
      <div v-else-if="hasError" class="flex items-center justify-center" style="height:70vh;min-height:500px">
        <div class="text-center">
          <svg class="mx-auto h-12 w-12" style="color:var(--fg-4)" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
          </svg>
          <p class="mt-4 text-sm" style="color:var(--fg-3)">Failed to load geographic data</p>
        </div>
      </div>
      <div v-else ref="chartRef" class="geo-map"></div>
    </div>

    <!-- Top Aggressors by Country -->
    <div class="panel" style="margin:0">
      <div class="ph">
        <div>
          <h3>Top Aggressors by Country</h3>
          <div style="font-size:12px;color:var(--fg-3);margin-top:3px">Ranked by {{ selectedDataType === 'bans' ? 'ban' : 'alert' }} count in selected range</div>
        </div>
      </div>
      <div class="pb">
        <div v-if="topCountriesList.length > 0" class="agg-list">
          <div v-for="(country, index) in topCountriesList" :key="country.name" class="agg-row" :class="{ top: index === 0 }">
            <span class="agg-rank">{{ index + 1 }}</span>
            <span class="agg-flag"><FlagIcon :country-code="country.code" size="md" /></span>
            <div class="agg-meta">
              <b>{{ country.name }}</b>
              <small>{{ country.count }} {{ selectedDataType === 'bans' ? 'bans' : 'alerts' }}</small>
            </div>
            <div class="agg-bar"><i :style="{ width: country.percentage + '%' }"></i></div>
            <span class="agg-val">{{ country.count }}</span>
            <span v-if="index === 0" class="agg-pill">Top</span>
          </div>
        </div>
        <div v-else class="text-center py-8">
          <p class="text-sm" style="color:var(--fg-3)">No data available for the selected time range</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch, nextTick } from 'vue'
import * as echarts from 'echarts'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import { ShieldExclamationIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useGeolocation } from '@/composables/useGeolocation'
import { useTheme } from '@/composables/useTheme'
import { useToast } from '@/composables/useToast'
import { useChartThemeStore } from '@/stores/chartTheme'
import { useChartTheme } from '@/composables/useChartTheme'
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
  selectedAgentId?: string // Optional - if provided, filters to this agent only
}>()

const { isDark } = useTheme()
const { batchLookupIPs } = useGeolocation()
const { warning } = useToast()
const chartThemeStore = useChartThemeStore()
const { tooltipColors } = useChartTheme()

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
// Geolocated agent positions (the attack targets) — vectors point from each
// aggressor data point to these.
const agentLocations = ref<Array<[number, number]>>([])
const showAttackVectors = ref(true) // Default: visible (aggressor -> agent)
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

    // Filter servers if serverId or selectedAgentId is provided
    const targetServers = props.selectedAgentId
      ? servers.filter(s => s.id === props.selectedAgentId)
      : props.serverId
        ? servers.filter(s => s.id === props.serverId)
        : servers

    // Geolocate the agents themselves (the attack targets) so vectors can
    // converge on the agent positions derived from each agent's public IP.
    const agentTargetIps = targetServers
      .map((s: any) => s.public_ip || s.publicIp || s.public_ipv4 || s.endpoint || s.host)
      .filter(Boolean)
    if (agentTargetIps.length > 0) {
      try {
        const agentGeoResults = await batchLookupIPs(agentTargetIps)
        agentLocations.value = agentTargetIps
          .map((ip: string) => agentGeoResults.get(ip))
          .filter((g: any) => g && g.longitude != null && g.latitude != null)
          .map((g: any) => [g.longitude, g.latitude] as [number, number])
      } catch {
        agentLocations.value = []
      }
    } else {
      agentLocations.value = []
    }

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

  // Attack vectors: animated arrows from each aggressor data point converging
  // onto the agent position(s) they attack (agent geolocation from agent IP).
  const fanVectors = agentLocations.value.length > 0
    ? scatterData.flatMap(p =>
        agentLocations.value
          .filter(agent => agent[0] !== p.value[0] || agent[1] !== p.value[1])
          .map(agent => ({ coords: [[p.value[0], p.value[1]], [agent[0], agent[1]]] }))
      )
    : []

  const dark = isDark.value
  const option: echarts.EChartsOption = {
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'item',
      formatter: (params: any) => {
        if (params.seriesType === 'effectScatter') {
          return `${params.data.name}`
        }
        return params.name
      },
      backgroundColor: tooltipColors.value.backgroundColor,
      borderColor: tooltipColors.value.borderColor,
      textStyle: {
        color: tooltipColors.value.textColor
      }
    },
    // Warm threat gradient (yellow -> orange -> red) over the point values
    visualMap: {
      min: 0,
      max: maxBans,
      calculable: true,
      left: 18,
      bottom: 24,
      dimension: 2,
      seriesIndex: 0,
      text: ['High', 'Low'],
      inRange: {
        color: ['#f5d44a', '#f5942f', '#e0524d']
      },
      textStyle: {
        color: tooltipColors.value.axisLabelColor,
        fontSize: 10
      }
    },
    // Uniform dark base map (no per-country choropleth) — matches the design
    geo: {
      map: 'world',
      roam: true,
      zoom: 1.2,
      itemStyle: {
        areaColor: dark ? '#1a2730' : '#dde8e6',
        borderColor: dark ? '#2b3b44' : '#c3d6d2',
        borderWidth: 0.5
      },
      emphasis: {
        itemStyle: {
          areaColor: dark ? '#22323c' : '#cfe0dc'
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
      // Glowing, value-coloured points (zlevel 2 = above the vectors)
      {
        name: 'Regional',
        type: 'effectScatter',
        coordinateSystem: 'geo',
        zlevel: 2,
        data: scatterData,
        symbolSize: (val: any) => Math.max(6, (val[2] / maxBans) * 16 + 6),
        rippleEffect: { brushType: 'stroke', scale: 2.6 },
        itemStyle: {
          shadowBlur: 8,
          shadowColor: '#e0524d'
        }
      },
      // Attack vectors: animated red arrows fanning from the top aggressor
      // (zlevel 1 = beneath the glowing points)
      ...(showAttackVectors.value && fanVectors.length > 0 ? [{
        name: 'Attack Vectors',
        type: 'lines' as const,
        coordinateSystem: 'geo',
        zlevel: 1,
        effect: {
          show: true,
          period: 5,
          trailLength: 0.5,
          symbol: 'arrow',
          symbolSize: 5,
          color: '#ff8a6a',
          loop: true
        },
        lineStyle: {
          color: '#e0524d',
          width: 1,
          opacity: 0.5,
          curveness: 0.3
        },
        data: fanVectors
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

watch(() => props.selectedAgentId, async () => {
  await loadBanData()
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

<style scoped>
/* ===== Geo tab (mock: Security Center) — .dx-kpi/.panel/.ph/.pb are global ===== */
.seg3{display:flex;border:1px solid var(--line-2);border-radius:11px;overflow:hidden}
.seg3 button{font-size:13px;font-weight:600;color:var(--fg-3);background:transparent;border:0;padding:9px 18px;cursor:pointer;transition:.18s}
.seg3 button:hover:not(:disabled){color:var(--fg)}
.seg3 button.on{background:var(--teal);color:#04231d}
.seg3 button:disabled{opacity:.5;cursor:not-allowed}
.timeseg{display:flex;border:1px solid var(--line-2);border-radius:11px;overflow:hidden}
.timeseg button{font-family:var(--mono);font-size:12.5px;font-weight:600;color:var(--fg-3);background:transparent;border:0;padding:9px 15px;cursor:pointer;transition:.18s}
.timeseg button:hover:not(:disabled){color:var(--fg)}
.timeseg button.on{background:var(--teal);color:#04231d}
.timeseg.red button.on{background:var(--danger-fg);color:#fff}
.timeseg button:disabled{opacity:.5;cursor:not-allowed}
.geo-vectog{display:inline-flex;align-items:center;gap:9px;font-size:13px;font-weight:600;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:8px 13px;cursor:pointer}
:global(body.light) .geo-vectog{background:#fff}

.geo-map{width:100%;height:70vh;min-height:520px}
.agg-hero-flag{font-size:30px;line-height:1;margin:12px 0 4px}

/* top aggressors list */
.agg-list{display:flex;flex-direction:column;gap:10px}
.agg-row{display:flex;align-items:center;gap:16px;border:1px solid var(--line);border-radius:14px;background:var(--surface-2);padding:14px 18px;transition:.25s}
:global(body.light) .agg-row{background:#fff}
.agg-row:hover{border-color:var(--line-teal);transform:translateX(2px)}
.agg-row.top{border-color:rgba(224,82,77,.35);background:linear-gradient(100deg,rgba(224,82,77,.06),transparent 60%)}
.agg-rank{width:30px;height:30px;border-radius:9px;flex:none;display:flex;align-items:center;justify-content:center;font-family:var(--mono);font-size:13px;font-weight:700;color:var(--fg-3);background:var(--surface-3);border:1px solid var(--line)}
:global(body.light) .agg-rank{background:#eef4f3}
.agg-row.top .agg-rank{color:#fff;background:var(--danger-fg);border-color:var(--danger-fg)}
.agg-flag{font-size:22px;flex:none;display:inline-flex}
.agg-meta{width:150px;flex:none;min-width:0}
.agg-meta b{font-size:14.5px;font-weight:600;color:var(--fg);display:block}
.agg-meta small{font-family:var(--mono);font-size:11px;color:var(--fg-4)}
.agg-bar{flex:1;height:9px;border-radius:6px;background:var(--surface-3);overflow:hidden}
:global(body.light) .agg-bar{background:#eef4f3}
.agg-bar i{display:block;height:100%;border-radius:6px;background:linear-gradient(90deg,#f5b942,#e0524d)}
.agg-val{font-family:var(--mono);font-size:16px;font-weight:700;color:var(--fg);width:36px;text-align:right;flex:none}
.agg-pill{font-family:var(--mono);font-size:9.5px;font-weight:700;text-transform:uppercase;letter-spacing:.05em;color:#fff;background:var(--danger-fg);border-radius:6px;padding:3px 8px;flex:none}
@media(max-width:1100px){.agg-meta{width:120px}}
</style>

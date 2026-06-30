<template>
  <div style="height:100%;display:flex;flex-direction:column;min-height:0">
    <!-- Chart Container (time-range filter is provided by the parent card) -->
    <div class="w-full" style="flex:1;min-height:0">
      <div v-if="isLoading" class="h-full flex items-center justify-center">
        <div class="text-text-secondary text-sm">Loading...</div>
      </div>
      <div v-else-if="error" class="h-full flex items-center justify-center">
        <div class="text-error-400 text-sm">{{ error }}</div>
      </div>
      <v-chart
        v-else
        :option="chartOption"
        :theme="currentTheme"
        :autoresize="true"
        class="w-full h-full"
      />
    </div>

  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { BarChart } from 'echarts/charts'
import { GridComponent, TooltipComponent } from 'echarts/components'
import VChart from 'vue-echarts'
import { apiRequest } from '@/config/api.js'
import { useChartTheme } from '@/composables/useChartTheme'

// Register ECharts components
use([CanvasRenderer, BarChart, GridComponent, TooltipComponent])

// Use chart theme for consistent theming
const { currentTheme, themeColors, tooltipColors } = useChartTheme()

// Props
interface Props {
  // Current live connected-clients count (the card's big number). The delta badge
  // is computed as this minus the last displayed bar. Undefined -> no delta.
  connectedClients?: number
  autoRefresh?: boolean
  refreshInterval?: number
  // Externally controlled time range (the filter now lives in the parent card).
  range?: string
}

const props = withDefaults(defineProps<Props>(), {
  autoRefresh: true,
  refreshInterval: 10000, // 10 seconds default
  range: '1d'
})

// Time range configuration
const timeRanges = [
  { value: '1h', label: '1H', description: 'Last hour (3 min)', interval: 2, count: 30 },
  { value: '1d', label: '1D', description: 'Last day (hourly)', interval: 60, count: 24 },
  { value: '1w', label: '1W', description: 'Last week (daily)', interval: 720, count: 14 },
  { value: '1mo', label: '1M', description: 'Last month (daily)', interval: 1440, count: 30 }
]

const selectedRange = ref(props.range)
// Keep the internal range in sync with the parent-controlled prop.
watch(() => props.range, (r) => { if (r && r !== selectedRange.value) selectedRange.value = r })

// State
const isLoading = ref(false)
const error = ref<string | null>(null)
const chartData = ref<any[]>([])
const refreshTimer = ref<number | null>(null)

// Max number of bars to render per range: 1H/1D -> 12, 1W -> 14, 1M -> 15.
const maxBars = computed(() => {
  switch (selectedRange.value) {
    case '1w': return 14
    case '1mo': return 15
    default: return 12 // 1h, 1d
  }
})
// Only the most recent maxBars data points are charted.
const displayData = computed(() => {
  let d = chartData.value
  // The trailing bucket is the current, still-in-progress interval: its metrics
  // are partial (e.g. the WG MAX over an incomplete window), so the last bar
  // would dip misleadingly. Drop it and chart only completed buckets.
  if (d.length > 1) d = d.slice(0, d.length - 1)
  return d.length > maxBars.value ? d.slice(d.length - maxBars.value) : d
})

// Delta badge = the CURRENT live connected-clients count (the card's big number)
// minus the LAST DISPLAYED bar value. Emitted to the parent as +N / -N.
const emit = defineEmits<{ (e: 'delta', value: number): void }>()
const delta = computed(() => {
  const d = displayData.value
  if (!d.length || props.connectedClients == null) return 0
  const lastBar = d[d.length - 1].connected_clients ?? 0
  return props.connectedClients - lastBar
})
watch(delta, (v) => emit('delta', v), { immediate: true })

// Fetch historical data from API
const fetchHistoricalData = async (range: string) => {
  // Only show loading on very first load when there's no data at all
  if (chartData.value.length === 0) {
    isLoading.value = true
  }
  error.value = null

  try {
    const data = await apiRequest(`/api/v1/agents/connected-clients/history/${range}`)

    chartData.value = data.data || []

  } catch (err) {
    console.error('Error fetching connected clients history:', err)
    error.value = 'Failed to load historical data'
    chartData.value = []
  } finally {
    isLoading.value = false
  }
}

// Chart configuration
const chartOption = computed(() => ({
  grid: {
    left: 0,
    right: 0,
    top: 0,
    bottom: 0,
    containLabel: false
  },
  silent: true,
  animation: true,
  animationDuration: 200,
  xAxis: {
    type: 'category',
    show: false,
    data: displayData.value.map((_, index) => index)
  },
  yAxis: {
    type: 'value',
    show: false,
    // Don't anchor the bars at 0 -- start below the data minimum so the
    // variation between buckets is visible (like the other charts).
    min: (value: { min: number; max: number }) =>
      Math.max(0, Math.floor(value.min - (value.max - value.min) * 0.6) - 1)
  },
  series: [
    {
      type: 'bar',
      data: displayData.value.map(point => point.connected_clients),
      barWidth: '80%',
      itemStyle: {
        // Console teal gradient (top brighter -> deep teal), matching the design
        // system's spark/bar accent. ECharts accepts the plain gradient object.
        color: {
          type: 'linear', x: 0, y: 0, x2: 0, y2: 1,
          colorStops: [
            { offset: 0, color: '#00CDAB' },
            { offset: 1, color: '#0F766E' }
          ]
        },
        borderRadius: [3, 3, 0, 0]  // Slightly rounded top corners
      },
      emphasis: {
        itemStyle: {
          // Brighter teal on hover
          color: {
            type: 'linear', x: 0, y: 0, x2: 0, y2: 1,
            colorStops: [
              { offset: 0, color: '#16E0BE' },
              { offset: 1, color: '#0F766E' }
            ]
          }
        }
      }
    }
  ],
  tooltip: {
    trigger: 'axis',
    axisPointer: {
      type: 'shadow'
    },
    formatter: (params: any) => {
      const dataIndex = params[0]?.dataIndex
      if (dataIndex !== undefined && displayData.value[dataIndex]) {
        const point = displayData.value[dataIndex]

        // Parse timestamp - handle both ISO strings and Unix timestamps
        let timestamp = point.timestamp
        if (typeof timestamp === 'string') {
          // ISO string from backend
          timestamp = new Date(timestamp).getTime()
        }

        // Create date object and format for Europe/Vienna timezone
        const date = new Date(timestamp).toLocaleString('de-AT', {
          timeZone: 'Europe/Vienna',
          year: 'numeric',
          month: '2-digit',
          day: '2-digit',
          hour: '2-digit',
          minute: '2-digit',
          hour12: false
        })

        return `${point.connected_clients} clients<br/>${date}`
      }
      return 'No data'
    },
    backgroundColor: tooltipColors.value.backgroundColor,
    borderColor: tooltipColors.value.borderColor,
    textStyle: {
      color: tooltipColors.value.textColor,
      fontSize: 12
    }
  }
}))

// Initialize chart data with guaranteed loading
const initializeChart = async () => {
  await nextTick()
  await fetchHistoricalData(selectedRange.value)
}

// Update chart data when range changes
watch(selectedRange, (newRange) => {
  fetchHistoricalData(newRange)
})

// Watch for prop changes to restart auto-refresh
watch([() => props.autoRefresh, () => props.refreshInterval], ([autoRefresh, refreshInterval]) => {
  stopAutoRefresh()
  if (autoRefresh) {
    startAutoRefresh()
  }
})

// Auto-refresh functionality
const startAutoRefresh = () => {
  if (!props.autoRefresh) return

  refreshTimer.value = setInterval(async () => {
    // Only refresh if not currently loading
    if (!isLoading.value) {
      await fetchHistoricalData(selectedRange.value)
    }
  }, props.refreshInterval)
}

const stopAutoRefresh = () => {
  if (refreshTimer.value) {
    clearInterval(refreshTimer.value)
    refreshTimer.value = null
  }
}

// Robust mount initialization with auto-refresh
onMounted(async () => {
  await nextTick()

  // First attempt
  await initializeChart()

  // Start auto-refresh after initial load
  if (props.autoRefresh) {
    startAutoRefresh()
  }

  // Backup retry mechanism with longer timeout
  setTimeout(async () => {
    if (chartData.value.length === 0 && !isLoading.value) {
      // Chart retry attempt 1
      await initializeChart()
    }
  }, 200)

  // Final retry with even longer timeout
  setTimeout(async () => {
    if (chartData.value.length === 0 && !isLoading.value) {
      // Chart retry attempt 2
      await initializeChart()
    }
  }, 500)
})

// Cleanup on unmount
onUnmounted(() => {
  stopAutoRefresh()
})
</script>

<style scoped>
/* Custom scrollbar for time range selector if needed */
</style>

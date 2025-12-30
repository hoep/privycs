<template>
  <div class="">
    <!-- Time Range Selector -->
    <div class="flex justify-end mb-1">
      <div class="flex space-x-1">
        <button
          v-for="range in timeRanges"
          :key="range.value"
          @click="selectedRange = range.value"
          :class="[
            'px-2 py-1 text-xs font-medium rounded transition-colors',
            selectedRange === range.value
              ? 'bg-primary-100 text-primary-700 dark:bg-primary-900 dark:text-primary-300'
              : 'text-text-secondary hover:text-text'
          ]"
        >
          {{ range.label }}
        </button>
      </div>
    </div>

    <!-- Subtitle on top -->
    <div class="flex items-center justify-between text-xs text-text-secondary mb-1">
      <span>{{ timeRanges.find(r => r.value === selectedRange)?.description }}</span>
      <span v-if="chartData.length > 0">{{ chartData[chartData.length - 1].connected_clients }} clients</span>
      <span v-else>{{ props.currentValue }} clients (current)</span>
    </div>

    <!-- Chart Container -->
    <div class="h-24 w-full">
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
  currentValue?: number
  autoRefresh?: boolean
  refreshInterval?: number
}

const props = withDefaults(defineProps<Props>(), {
  currentValue: 0,
  autoRefresh: true,
  refreshInterval: 10000 // 10 seconds default
})

// Time range configuration
const timeRanges = [
  { value: '1h', label: '1H', description: 'Last hour (3 min)', interval: 2, count: 30 },
  { value: '1d', label: '1D', description: 'Last day (hourly)', interval: 60, count: 24 },
  { value: '1w', label: '1W', description: 'Last week (daily)', interval: 720, count: 14 },
  { value: '1mo', label: '1M', description: 'Last month (daily)', interval: 1440, count: 30 }
]

const selectedRange = ref('1d')

// State
const isLoading = ref(false)
const error = ref<string | null>(null)
const chartData = ref<any[]>([])
const refreshTimer = ref<number | null>(null)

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
    data: chartData.value.map((_, index) => index)
  },
  yAxis: {
    type: 'value',
    show: false
  },
  series: [
    {
      type: 'bar',
      data: chartData.value.map(point => point.connected_clients),
      barWidth: '80%',
      itemStyle: {
        color: {
          type: 'linear',
          x: 0,
          y: 0,
          x2: 0,
          y2: 1,
          colorStops: [
            { offset: 0, color: themeColors.value[1] },
            { offset: 1, color: themeColors.value[0] }
          ]
        },
        borderRadius: [1, 1, 0, 0]
      },
      emphasis: {
        itemStyle: {
          color: {
            type: 'linear',
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              { offset: 0, color: themeColors.value[2] },
              { offset: 1, color: themeColors.value[1] }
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
      if (dataIndex !== undefined && chartData.value[dataIndex]) {
        const point = chartData.value[dataIndex]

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

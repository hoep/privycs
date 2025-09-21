<template>
  <!-- Chart without nested subcards -->
  <div class="">
      <!-- Header -->
      <div class="flex items-center justify-end mb-1">
        <div v-if="isLoading" class="w-3 h-3 border border-gray-300 border-t-blue-500 rounded-full animate-spin"></div>
      </div>
      
      <!-- Subtitle showing current rates -->
      <div class="flex items-center justify-between text-xs text-gray-500 dark:text-gray-400 mb-1">
        <span>Real-time throughput</span>
        <span v-if="historyData.length > 0">
          ↑{{ formatBandwidth(historyData[historyData.length - 1]?.tx_bytes_per_sec || 0) }} 
          ↓{{ formatBandwidth(historyData[historyData.length - 1]?.rx_bytes_per_sec || 0) }}
        </span>
      </div>
      
      <!-- Chart Container -->
      <div class="relative h-32 overflow-visible">
        <!-- Error State -->
        <div v-if="error" class="flex items-center justify-center h-full text-red-500 text-xs">
          {{ error }}
        </div>
        
        <!-- Chart -->
        <div v-else class="w-full h-full relative">
          <svg 
            :width="chartWidth" 
            :height="chartHeight" 
            :viewBox="`0 0 ${chartWidth} ${chartHeight}`"
            class="w-full h-full"
          >
            <!-- Definitions for gradients -->
            <defs>
              <!-- TX (Upload) Gradient -->
              <linearGradient id="txGradient" x1="0%" y1="0%" x2="0%" y2="100%">
                <stop offset="0%" :style="`stop-color: ${colors.tx.main}; stop-opacity: 0.6`" />
                <stop offset="100%" :style="`stop-color: ${colors.tx.main}; stop-opacity: 0.1`" />
              </linearGradient>
              
              <!-- RX (Download) Gradient -->
              <linearGradient id="rxGradient" x1="0%" y1="0%" x2="0%" y2="100%">
                <stop offset="0%" :style="`stop-color: ${colors.rx.main}; stop-opacity: 0.1`" />
                <stop offset="100%" :style="`stop-color: ${colors.rx.main}; stop-opacity: 0.6`" />
              </linearGradient>
            </defs>

            <!-- Zero line (subtle) -->
            <line
              :x1="0"
              :y1="zeroLineY"
              :x2="chartWidth"
              :y2="zeroLineY"
              :stroke="isDark ? '#374151' : '#E5E7EB'"
              stroke-width="1"
              opacity="0.5"
            />

            <!-- TX (Upload) Area Chart -->
            <path
              v-if="txAreaPath"
              :d="txAreaPath"
              fill="url(#txGradient)"
              opacity="0.8"
            />
            
            <!-- TX (Upload) Line -->
            <path
              v-if="txLinePath"
              :d="txLinePath"
              fill="none"
              :stroke="colors.tx.main"
              stroke-width="1"
              stroke-linecap="round"
              stroke-linejoin="round"
            />

            <!-- RX (Download) Area Chart -->
            <path
              v-if="rxAreaPath"
              :d="rxAreaPath"
              fill="url(#rxGradient)"
              opacity="0.8"
            />
            
            <!-- RX (Download) Line -->
            <path
              v-if="rxLinePath"
              :d="rxLinePath"
              fill="none"
              :stroke="colors.rx.main"
              stroke-width="1"
              stroke-linecap="round"
              stroke-linejoin="round"
            />

            <!-- Invisible hover zones for tooltips -->
            <g>
              <rect
                v-for="(point, index) in allHoverPoints"
                :key="`hover-${index}`"
                :x="point.x - 15"
                :y="0"
                :width="30"
                :height="chartHeight"
                fill="transparent"
                class="cursor-pointer"
                @mouseover="showTooltip($event, point, index)"
                @mouseleave="hideTooltip"
              />
            </g>
          </svg>

          <!-- Tooltip positioned relative to chart -->
          <div
            v-if="tooltip.show"
            :style="`left: ${tooltip.x}px; top: ${tooltip.y}px; transform: translate(-50%, -100%);`"
            class="absolute z-50 bg-black text-white text-xs rounded px-2 py-1 pointer-events-none whitespace-nowrap shadow-lg"
          >
            <div class="space-y-1">
              <div class="flex items-center space-x-2">
                <div class="w-2 h-2 rounded-full" :style="`background: ${colors.tx.main}`"></div>
                <span>TX: {{ tooltip.txValue }}</span>
              </div>
              <div class="flex items-center space-x-2">
                <div class="w-2 h-2 rounded-full" :style="`background: ${colors.rx.main}`"></div>
                <span>RX: {{ tooltip.rxValue }}</span>
              </div>
              <div class="text-gray-300 text-center">{{ tooltip.time }}</div>
            </div>
          </div>

        </div>
      </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'

// Props
const props = defineProps({
  // For compatibility with DualRingBandwidthChart interface
  uploadBytes: {
    type: Number,
    default: 0
  },
  downloadBytes: {
    type: Number,
    default: 0
  },
  maxBandwidth: {
    type: Number,
    default: 1000000000
  },
  size: {
    type: Number,
    default: 180
  },
  isDark: {
    type: Boolean,
    default: false
  },
  // Area chart specific props
  autoRefresh: {
    type: Boolean,
    default: true
  },
  refreshInterval: {
    type: Number,
    default: 5000 // 5 seconds
  },
  dataLimit: {
    type: Number,
    default: 60
  },
  showGrid: {
    type: Boolean,
    default: true
  },
  showDataPoints: {
    type: Boolean,
    default: false
  }
})

// State
const historyData = ref([])
const isLoading = ref(true)
const error = ref(null)
const refreshTimer = ref(null)
const tooltip = ref({
  show: false,
  x: 0,
  y: 0,
  txValue: '',
  rxValue: '',
  time: ''
})

// Chart dimensions
const chartWidth = computed(() => 300)  // Fixed width for subcard
const chartHeight = computed(() => 192)  // Fixed height (h-48 = 192px)
const padding = 0

// Color scheme
const colors = computed(() => ({
  tx: {
    main: props.isDark ? '#F59E0B' : '#EF4444'  // Orange/Red for TX (upload)
  },
  rx: {
    main: props.isDark ? '#3B82F6' : '#2563EB'  // Blue for RX (download)
  }
}))

const gridColor = computed(() => props.isDark ? '#374151' : '#E5E7EB')

// Data processing
const processedData = computed(() => {
  if (!historyData.value.length) return []
  
  // Sort by timestamp (oldest first for proper line drawing)
  return [...historyData.value].sort((a, b) => new Date(a.timestamp) - new Date(b.timestamp))
})

// Statistics - ensure all values are in bytes/s
const stats = computed(() => {
  if (!processedData.value.length) {
    return { maxTx: 0, maxRx: 0, maxTotal: 0 }
  }
  
  // Ensure all values are treated as bytes/s (numbers)
  const txValues = processedData.value.map(d => Number(d.tx_bytes_per_sec) || 0)
  const rxValues = processedData.value.map(d => Number(d.rx_bytes_per_sec) || 0)
  
  const maxTx = Math.max(...txValues)
  const maxRx = Math.max(...rxValues)
  const maxTotal = Math.max(maxTx, maxRx)
  
  // Chart stats calculated
  
  return { maxTx, maxRx, maxTotal }
})

// Scale calculation - unified scale for TX and RX in bytes/s
const yScale = computed(() => {
  const maxValue = stats.value.maxTotal
  
  // If we have real data, use unified scale for both TX and RX
  if (maxValue > 0) {
    // Use a tighter scale for better visibility of small values
    const scale = maxValue * 1.05 // Only 5% padding for maximum chart utilization
    // Y-axis scale calculated
    return scale
  }
  
  // Fallback scale in bytes/s
  return 1024 // 1 KB/s minimum scale
})

const zeroLineY = computed(() => chartHeight.value / 2)

// Grid lines
const horizontalGridLines = computed(() => {
  const lines = []
  const step = (chartHeight.value - 2 * padding) / 6
  for (let i = 1; i < 6; i++) {
    lines.push(padding + i * step)
  }
  return lines
})

const verticalGridLines = computed(() => {
  const lines = []
  const step = (chartWidth.value - 2 * padding) / 8
  for (let i = 1; i < 8; i++) {
    lines.push(padding + i * step)
  }
  return lines
})

// Point calculations with proper bytes/s scaling
const calculatePoints = (data, valueKey, isNegative = false) => {
  if (!data.length) return []
  
  const xStep = (chartWidth.value - 2 * padding) / Math.max(data.length - 1, 1)
  
  return data.map((point, index) => {
    const x = padding + index * xStep
    let value = Number(point[valueKey]) || 0 // Ensure numeric value in bytes/s
    
    if (isNegative) value = -value
    
    // Scale value to chart coordinates using unified bytes/s scale
    const normalizedValue = value / yScale.value
    // Use FULL available height for each direction (TX below, RX above zero line)
    const halfHeight = chartHeight.value / 2
    // For negative (TX), scale from zero line to bottom; for positive (RX), scale from zero line to top
    const y = zeroLineY.value - (normalizedValue * halfHeight)
    
    // Debug specific problematic values
    const absValue = Math.abs(Number(point[valueKey]))
    if (absValue > 300 && absValue < 400 || absValue > 50000 && absValue < 60000) {
      // Point calculation completed
    }
    
    return {
      x,
      y: Math.max(0, Math.min(chartHeight.value, y)), // No clipping margins for maximum scale
      originalValue: Number(point[valueKey]) || 0, // Store as bytes/s number
      timestamp: point.timestamp
    }
  })
}

const txPoints = computed(() => calculatePoints(processedData.value, 'tx_bytes_per_sec', true)) // TX negative (below zero line)
const rxPoints = computed(() => calculatePoints(processedData.value, 'rx_bytes_per_sec', false)) // RX positive (above zero line)

// Path generation
const generateLinePath = (points) => {
  if (!points.length) return ''
  
  let path = `M ${points[0].x} ${points[0].y}`
  
  for (let i = 1; i < points.length; i++) {
    path += ` L ${points[i].x} ${points[i].y}`
  }
  
  return path
}

const generateAreaPath = (points, isNegative = false) => {
  if (!points.length) return ''
  
  const baseline = zeroLineY.value
  let path = `M ${points[0].x} ${baseline}`
  path += ` L ${points[0].x} ${points[0].y}`
  
  for (let i = 1; i < points.length; i++) {
    path += ` L ${points[i].x} ${points[i].y}`
  }
  
  path += ` L ${points[points.length - 1].x} ${baseline}`
  path += ` Z`
  
  return path
}

// Hover points - combine TX and RX points by timestamp
const allHoverPoints = computed(() => {
  const combined = []
  const maxLength = Math.max(txPoints.value.length, rxPoints.value.length)
  
  for (let i = 0; i < maxLength; i++) {
    const txPoint = txPoints.value[i]
    const rxPoint = rxPoints.value[i]
    
    if (txPoint && rxPoint) {
      combined.push({
        x: txPoint.x,
        txValue: formatBandwidth(Math.abs(txPoint.originalValue)), // Show TX as positive value in tooltip (use Math.abs)
        rxValue: formatBandwidth(rxPoint.originalValue), // Show RX as positive value in tooltip
        timestamp: txPoint.timestamp
      })
    }
  }
  
  return combined
})

const txLinePath = computed(() => generateLinePath(txPoints.value))
const rxLinePath = computed(() => generateLinePath(rxPoints.value))
const txAreaPath = computed(() => generateAreaPath(txPoints.value, true)) // TX area negative (below zero)
const rxAreaPath = computed(() => generateAreaPath(rxPoints.value, false)) // RX area positive (above zero)

// Utility functions
const formatBandwidth = (bytes) => {
  if (bytes === 0) return '0 B/s'
  
  const units = ['B/s', 'KB/s', 'MB/s', 'GB/s']
  const factor = 1024
  let size = Math.abs(bytes)
  let unitIndex = 0
  
  while (size >= factor && unitIndex < units.length - 1) {
    size /= factor
    unitIndex++
  }
  
  const formatted = size.toFixed(size < 10 ? 1 : 0)
  return `${bytes < 0 ? '-' : ''}${formatted} ${units[unitIndex]}`
}

// Tooltip functions
const showTooltip = (event, point, index) => {
  // Use point position relative to chart instead of global mouse position
  tooltip.value = {
    show: true,
    x: point.x, // Use the point's x position within the chart
    y: 10, // Fixed position above the chart
    txValue: point.txValue,
    rxValue: point.rxValue,
    time: new Date(point.timestamp).toLocaleTimeString()
  }
}

const hideTooltip = () => {
  tooltip.value.show = false
}

// API functions
const fetchBandwidthHistory = async () => {
  try {
    // Only show loading on first load, not on updates
    if (historyData.value.length === 0) {
      isLoading.value = true
    }
    error.value = null
    
    const response = await fetch(`/api/v1/agents/bandwidth/history?limit=${props.dataLimit}`)
    
    if (!response.ok) {
      throw new Error(`HTTP ${response.status}: ${response.statusText}`)
    }
    
    const result = await response.json()
    
    if (result.success && result.data) {
      historyData.value = result.data
    } else {
      throw new Error('Invalid response format')
    }
  } catch (err) {
    console.error('Failed to fetch bandwidth history:', err)
    error.value = `Failed to load bandwidth data: ${err.message}`
    historyData.value = []
  } finally {
    isLoading.value = false
  }
}

// Auto-refresh management
const startAutoRefresh = () => {
  if (refreshTimer.value) {
    clearInterval(refreshTimer.value)
  }
  
  if (props.autoRefresh && props.refreshInterval > 0) {
    refreshTimer.value = setInterval(fetchBandwidthHistory, props.refreshInterval)
  }
}

const stopAutoRefresh = () => {
  if (refreshTimer.value) {
    clearInterval(refreshTimer.value)
    refreshTimer.value = null
  }
}

// Lifecycle and watchers
onMounted(() => {
  fetchBandwidthHistory()
  startAutoRefresh()
})

onUnmounted(() => {
  stopAutoRefresh()
})

watch([() => props.autoRefresh, () => props.refreshInterval], () => {
  startAutoRefresh()
})

// Manual refresh function (exposed for parent components)
defineExpose({
  refresh: fetchBandwidthHistory
})
</script>

<style scoped>
.grid line {
  pointer-events: none;
}

.cursor-pointer {
  cursor: pointer;
}

/* Smooth transitions for data updates */
path {
  transition: d 0.15s ease-out;
}

circle {
  transition: cx 0.3s ease-in-out, cy 0.3s ease-in-out;
}
</style>
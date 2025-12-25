<template>
  <div class="w-full">
    <!-- Chart Header -->
    <div v-if="showHeader" class="mb-4 flex items-center justify-between">
      <div>
        <h3 class="text-sm font-medium text-gray-900 dark:text-white">{{ title }}</h3>
        <p v-if="subtitle" class="text-xs text-gray-500 dark:text-gray-400">{{ subtitle }}</p>
      </div>
      <div class="flex items-center space-x-4 text-xs">
        <div class="flex items-center">
          <div class="h-3 w-3 rounded-sm bg-info-500 mr-1.5"></div>
          <span class="text-gray-700 dark:text-gray-300">{{ rxLabel }}</span>
        </div>
        <div class="flex items-center">
          <div class="h-3 w-3 rounded-sm bg-success-500 mr-1.5"></div>
          <span class="text-gray-700 dark:text-gray-300">{{ txLabel }}</span>
        </div>
      </div>
    </div>

    <!-- Simple Bar Chart -->
    <div v-if="chartType === 'bar'" class="space-y-3">
      <div>
        <div class="flex items-center justify-between mb-1">
          <span class="text-xs font-medium text-gray-700 dark:text-gray-300">{{ rxLabel }}</span>
          <span class="text-xs text-gray-500 dark:text-gray-400">{{ formatBytes(bytesReceived) }}</span>
        </div>
        <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2.5">
          <div
            class="bg-info-500 h-2.5 rounded-full transition-all duration-500"
            :style="{ width: rxPercentage + '%' }"
          ></div>
        </div>
      </div>

      <div>
        <div class="flex items-center justify-between mb-1">
          <span class="text-xs font-medium text-gray-700 dark:text-gray-300">{{ txLabel }}</span>
          <span class="text-xs text-gray-500 dark:text-gray-400">{{ formatBytes(bytesSent) }}</span>
        </div>
        <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2.5">
          <div
            class="bg-success-500 h-2.5 rounded-full transition-all duration-500"
            :style="{ width: txPercentage + '%' }"
          ></div>
        </div>
      </div>
    </div>

    <!-- Simple Line/Area Chart -->
    <div v-else-if="chartType === 'line' && dataPoints.length > 0" class="relative">
      <svg :width="chartWidth" :height="chartHeight" class="w-full">
        <!-- Grid lines -->
        <g v-if="showGrid">
          <line
            v-for="i in 5"
            :key="'grid-' + i"
            :x1="0"
            :y1="(chartHeight / 5) * i"
            :x2="chartWidth"
            :y2="(chartHeight / 5) * i"
            stroke="currentColor"
            class="text-gray-200 dark:text-gray-700"
            stroke-width="1"
            opacity="0.5"
          />
        </g>

        <!-- RX Area -->
        <path
          v-if="rxAreaPath"
          :d="rxAreaPath"
          fill="url(#rxGradient)"
          opacity="0.3"
        />

        <!-- TX Area -->
        <path
          v-if="txAreaPath"
          :d="txAreaPath"
          fill="url(#txGradient)"
          opacity="0.3"
        />

        <!-- RX Line -->
        <path
          v-if="rxLinePath"
          :d="rxLinePath"
          :stroke="infoColor"
          stroke-width="2"
          fill="none"
          class="transition-all duration-300"
        />

        <!-- TX Line -->
        <path
          v-if="txLinePath"
          :d="txLinePath"
          :stroke="successColor"
          stroke-width="2"
          fill="none"
          class="transition-all duration-300"
        />

        <!-- Gradients -->
        <defs>
          <linearGradient id="rxGradient" x1="0%" y1="0%" x2="0%" y2="100%">
            <stop offset="0%" :style="`stop-color:${infoColor};stop-opacity:1`" />
            <stop offset="100%" :style="`stop-color:${infoColor};stop-opacity:0`" />
          </linearGradient>
          <linearGradient id="txGradient" x1="0%" y1="0%" x2="0%" y2="100%">
            <stop offset="0%" :style="`stop-color:${successColor};stop-opacity:1`" />
            <stop offset="100%" :style="`stop-color:${successColor};stop-opacity:0`" />
          </linearGradient>
        </defs>
      </svg>

      <!-- Time labels -->
      <div v-if="showTimeLabels" class="flex justify-between mt-2 text-xs text-gray-500 dark:text-gray-400">
        <span>{{ timeLabels.start }}</span>
        <span>{{ timeLabels.end }}</span>
      </div>
    </div>

    <!-- Stats Summary -->
    <div v-if="showStats" class="mt-4 grid grid-cols-2 gap-4 text-sm">
      <div class="bg-gray-50 dark:bg-gray-800 rounded-lg p-3">
        <p class="text-xs text-gray-500 dark:text-gray-400">Total Received</p>
        <p class="text-lg font-semibold text-info-600 dark:text-info-400">{{ formatBytes(bytesReceived) }}</p>
      </div>
      <div class="bg-gray-50 dark:bg-gray-800 rounded-lg p-3">
        <p class="text-xs text-gray-500 dark:text-gray-400">Total Sent</p>
        <p class="text-lg font-semibold text-success-600 dark:text-success-400">{{ formatBytes(bytesSent) }}</p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useChartThemeStore } from '@/stores/chartTheme'

const chartThemeStore = useChartThemeStore()

// Get semantic colors from theme
const infoColor = computed(() => chartThemeStore.getSemanticColor('info'))
const successColor = computed(() => chartThemeStore.getSemanticColor('success'))

const props = defineProps({
  chartType: {
    type: String,
    default: 'bar',
    validator: (value) => ['bar', 'line'].includes(value)
  },
  bytesReceived: {
    type: Number,
    default: 0
  },
  bytesSent: {
    type: Number,
    default: 0
  },
  maxBytes: {
    type: Number,
    default: null
  },
  dataPoints: {
    type: Array,
    default: () => []
    // Expected format: [{ timestamp: Date, rx: Number, tx: Number }, ...]
  },
  title: {
    type: String,
    default: 'Traffic Statistics'
  },
  subtitle: {
    type: String,
    default: null
  },
  rxLabel: {
    type: String,
    default: 'Received'
  },
  txLabel: {
    type: String,
    default: 'Sent'
  },
  showHeader: {
    type: Boolean,
    default: true
  },
  showGrid: {
    type: Boolean,
    default: true
  },
  showStats: {
    type: Boolean,
    default: false
  },
  showTimeLabels: {
    type: Boolean,
    default: true
  },
  chartWidth: {
    type: Number,
    default: 600
  },
  chartHeight: {
    type: Number,
    default: 200
  }
})

// Calculate max value for percentage calculations
const calculatedMaxBytes = computed(() => {
  if (props.maxBytes) return props.maxBytes

  const max = Math.max(props.bytesReceived, props.bytesSent)

  if (max === 0) return 1 // Avoid division by zero

  // Round up to next nice number
  const magnitude = Math.pow(10, Math.floor(Math.log10(max)))
  return Math.ceil(max / magnitude) * magnitude
})

// Calculate percentages for bar chart
const rxPercentage = computed(() => {
  return (props.bytesReceived / calculatedMaxBytes.value) * 100
})

const txPercentage = computed(() => {
  return (props.bytesSent / calculatedMaxBytes.value) * 100
})

// Calculate SVG paths for line chart
const rxLinePath = computed(() => {
  if (props.dataPoints.length === 0) return null
  return generateLinePath(props.dataPoints, 'rx')
})

const txLinePath = computed(() => {
  if (props.dataPoints.length === 0) return null
  return generateLinePath(props.dataPoints, 'tx')
})

const rxAreaPath = computed(() => {
  if (props.dataPoints.length === 0) return null
  return generateAreaPath(props.dataPoints, 'rx')
})

const txAreaPath = computed(() => {
  if (props.dataPoints.length === 0) return null
  return generateAreaPath(props.dataPoints, 'tx')
})

// Time labels for line chart
const timeLabels = computed(() => {
  if (props.dataPoints.length === 0) {
    return { start: 'Now', end: 'Now' }
  }

  const start = props.dataPoints[0].timestamp
  const end = props.dataPoints[props.dataPoints.length - 1].timestamp

  return {
    start: formatTime(start),
    end: formatTime(end)
  }
})

// Helper: Generate SVG line path
function generateLinePath(dataPoints, key) {
  if (!dataPoints || dataPoints.length === 0) return null

  const maxValue = Math.max(...dataPoints.map(d => Math.max(d.rx || 0, d.tx || 0)))
  if (maxValue === 0) return null

  const width = props.chartWidth
  const height = props.chartHeight
  const padding = 10

  const points = dataPoints.map((point, index) => {
    const x = padding + (index / (dataPoints.length - 1)) * (width - 2 * padding)
    const y = height - padding - ((point[key] || 0) / maxValue) * (height - 2 * padding)
    return `${x},${y}`
  })

  return `M ${points.join(' L ')}`
}

// Helper: Generate SVG area path
function generateAreaPath(dataPoints, key) {
  if (!dataPoints || dataPoints.length === 0) return null

  const linePath = generateLinePath(dataPoints, key)
  if (!linePath) return null

  const width = props.chartWidth
  const height = props.chartHeight
  const padding = 10

  const lastX = padding + (width - 2 * padding)
  const baseY = height - padding

  return `${linePath} L ${lastX},${baseY} L ${padding},${baseY} Z`
}

// Helper: Format bytes to human-readable format
function formatBytes(bytes, decimals = 2) {
  if (!bytes || bytes === 0) return '0 Bytes'

  const k = 1024
  const dm = decimals < 0 ? 0 : decimals
  const sizes = ['Bytes', 'KB', 'MB', 'GB', 'TB', 'PB']

  const i = Math.floor(Math.log(bytes) / Math.log(k))

  return `${parseFloat((bytes / Math.pow(k, i)).toFixed(dm))} ${sizes[i]}`
}

// Helper: Format timestamp
function formatTime(timestamp) {
  if (!timestamp) return ''

  const date = new Date(timestamp)
  return date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
}
</script>

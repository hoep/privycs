<template>
  <div class="relative w-full h-48 flex items-center justify-center">
    <!-- SVG Container for Dual Rings -->
    <svg
      :width="size"
      :height="size"
      class="transform -rotate-90"
      viewBox="0 0 200 200"
    >
      <!-- Definitions for gradients and animations -->
      <defs>
        <!-- Upload (TX) Gradient -->
        <linearGradient id="uploadGradient" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" :style="`stop-color: ${colors.upload.start}; stop-opacity: 1`" />
          <stop offset="100%" :style="`stop-color: ${colors.upload.end}; stop-opacity: 1`" />
        </linearGradient>

        <!-- Download (RX) Gradient -->
        <linearGradient id="downloadGradient" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" :style="`stop-color: ${colors.download.start}; stop-opacity: 1`" />
          <stop offset="100%" :style="`stop-color: ${colors.download.end}; stop-opacity: 1`" />
        </linearGradient>

        <!-- Glow filters -->
        <filter id="uploadGlow" x="-50%" y="-50%" width="200%" height="200%">
          <feGaussianBlur stdDeviation="3" result="coloredBlur"/>
          <feMerge>
            <feMergeNode in="coloredBlur"/>
            <feMergeNode in="SourceGraphic"/>
          </feMerge>
        </filter>

        <filter id="downloadGlow" x="-50%" y="-50%" width="200%" height="200%">
          <feGaussianBlur stdDeviation="2" result="coloredBlur"/>
          <feMerge>
            <feMergeNode in="coloredBlur"/>
            <feMergeNode in="SourceGraphic"/>
          </feMerge>
        </filter>
      </defs>

      <!-- Background circles -->
      <circle
        :cx="centerX"
        :cy="centerY"
        :r="outerRadius"
        fill="none"
        :stroke="backgroundStroke"
        :stroke-width="ringWidth"
        class="opacity-20"
      />
      <circle
        :cx="centerX"
        :cy="centerY"
        :r="innerRadius"
        fill="none"
        :stroke="backgroundStroke"
        :stroke-width="ringWidth"
        class="opacity-20"
      />

      <!-- Outer Ring - Download (RX) -->
      <circle
        :cx="centerX"
        :cy="centerY"
        :r="outerRadius"
        fill="none"
        stroke="url(#downloadGradient)"
        :stroke-width="ringWidth"
        :stroke-dasharray="outerCircumference"
        :stroke-dashoffset="outerDashOffset"
        stroke-linecap="round"
        filter="url(#downloadGlow)"
        class="transition-all duration-1000 ease-out"
        :class="{ 'animate-spin-slow': downloadPercentage > 0 }"
      />

      <!-- Inner Ring - Upload (TX) -->
      <circle
        :cx="centerX"
        :cy="centerY"
        :r="innerRadius"
        fill="none"
        stroke="url(#uploadGradient)"
        :stroke-width="ringWidth"
        :stroke-dasharray="innerCircumference"
        :stroke-dashoffset="innerDashOffset"
        stroke-linecap="round"
        filter="url(#uploadGlow)"
        class="transition-all duration-1000 ease-out"
        :class="{ 'animate-spin-reverse': uploadPercentage > 0 }"
      />

      <!-- Pulse dots for activity -->
      <circle
        v-if="downloadPercentage > 0"
        :cx="centerX + outerRadius * Math.cos(downloadAngle)"
        :cy="centerY + outerRadius * Math.sin(downloadAngle)"
        r="3"
        :fill="colors.download.end"
        class="animate-pulse"
      />

      <circle
        v-if="uploadPercentage > 0"
        :cx="centerX + innerRadius * Math.cos(uploadAngle)"
        :cy="centerY + innerRadius * Math.sin(uploadAngle)"
        r="2"
        :fill="colors.upload.end"
        class="animate-pulse"
      />
    </svg>

    <!-- Center Content -->
    <div class="absolute inset-0 flex flex-col items-center justify-center text-center">
      <!-- Total Bandwidth -->
      <div class="text-2xl font-bold text-gray-900 dark:text-white">
        {{ formattedTotalBandwidth.value }}
      </div>
      <div class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wide">
        {{ formattedTotalBandwidth.unit }}
      </div>

      <!-- TX/RX Labels -->
      <div class="mt-2 space-y-1">
        <div class="flex items-center space-x-2 text-xs">
          <div
            class="w-2 h-2 rounded-full"
            :style="`background: ${colors.upload.end}`"
          ></div>
          <span class="text-gray-600 dark:text-gray-300">
            TX: {{ formattedUpload.value }}{{ formattedUpload.unit }}
          </span>
        </div>
        <div class="flex items-center space-x-2 text-xs">
          <div
            class="w-2 h-2 rounded-full"
            :style="`background: ${colors.download.end}`"
          ></div>
          <span class="text-gray-600 dark:text-gray-300">
            RX: {{ formattedDownload.value }}{{ formattedDownload.unit }}
          </span>
        </div>
      </div>
    </div>

    <!-- Legend -->
    <div class="absolute top-2 right-2 space-y-1">
      <div class="flex items-center space-x-1 text-xs">
        <div class="w-3 h-1 rounded" :style="`background: ${colors.upload.end}`"></div>
        <span class="text-gray-500 dark:text-gray-400">Upload</span>
      </div>
      <div class="flex items-center space-x-1 text-xs">
        <div class="w-3 h-1 rounded" :style="`background: ${colors.download.end}`"></div>
        <span class="text-gray-500 dark:text-gray-400">Download</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useChartTheme } from '@/composables/useChartTheme'

// Use chart theme composable for dynamic theme support
const { themeColors } = useChartTheme()

// Props
interface Props {
  uploadBytes?: number
  downloadBytes?: number
  maxBandwidth?: number // For percentage calculation
  size?: number
  autoRefresh?: boolean
  refreshInterval?: number
  isDark?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  uploadBytes: 0,
  downloadBytes: 0,
  maxBandwidth: 1000000000, // 1 Gbps default
  size: 200,
  autoRefresh: true,
  refreshInterval: 2000,
  isDark: false
})

// State
const animationFrame = ref<number | null>(null)
const currentTime = ref(0)

// Ring configuration
const centerX = 100
const centerY = 100
const outerRadius = 85
const innerRadius = 65
const ringWidth = 12

// Color schemes - use theme colors with maximum distinction
const colors = computed(() => ({
  upload: {
    start: themeColors.value[3] || themeColors.value[2],  // Fourth theme color
    end: (themeColors.value[3] || themeColors.value[2]) + 'CC'  // Slightly transparent
  },
  download: {
    start: themeColors.value[0],  // First theme color
    end: themeColors.value[0] + 'CC'  // Slightly transparent
  }
}))

const backgroundStroke = computed(() =>
  props.isDark ? '#374151' : '#E5E7EB'
)

// Calculations
const circumference = (radius: number) => 2 * Math.PI * radius
const outerCircumference = computed(() => circumference(outerRadius))
const innerCircumference = computed(() => circumference(innerRadius))

// Bandwidth formatting
const formatBandwidth = (bytes: number) => {
  if (bytes === 0) return { value: '0', unit: 'B/s' }

  const units = ['B/s', 'KB/s', 'MB/s', 'GB/s']
  const factor = 1024
  let size = bytes
  let unitIndex = 0

  while (size >= factor && unitIndex < units.length - 1) {
    size /= factor
    unitIndex++
  }

  return {
    value: size.toFixed(size < 10 ? 1 : 0),
    unit: units[unitIndex]
  }
}

const formattedUpload = computed(() => formatBandwidth(props.uploadBytes))
const formattedDownload = computed(() => formatBandwidth(props.downloadBytes))
const formattedTotalBandwidth = computed(() =>
  formatBandwidth(props.uploadBytes + props.downloadBytes)
)

// Percentage calculations for ring progress
const uploadPercentage = computed(() =>
  Math.min((props.uploadBytes / props.maxBandwidth) * 100, 100)
)

const downloadPercentage = computed(() =>
  Math.min((props.downloadBytes / props.maxBandwidth) * 100, 100)
)

// Dash offset calculations (reverse direction for progress)
const innerDashOffset = computed(() =>
  innerCircumference.value - (innerCircumference.value * uploadPercentage.value) / 100
)

const outerDashOffset = computed(() =>
  outerCircumference.value - (outerCircumference.value * downloadPercentage.value) / 100
)

// Animation angles for pulse dots
const uploadAngle = computed(() =>
  (currentTime.value * 0.002 * (1 + uploadPercentage.value / 50)) % (2 * Math.PI)
)

const downloadAngle = computed(() =>
  (currentTime.value * -0.003 * (1 + downloadPercentage.value / 50)) % (2 * Math.PI)
)

// Animation loop
const animate = () => {
  currentTime.value += 16 // ~60fps
  animationFrame.value = requestAnimationFrame(animate)
}

// Lifecycle
onMounted(() => {
  if (props.autoRefresh) {
    animate()
  }
})

onUnmounted(() => {
  if (animationFrame.value) {
    cancelAnimationFrame(animationFrame.value)
  }
})

// Watch for prop changes
watch([() => props.autoRefresh], ([autoRefresh]) => {
  if (animationFrame.value) {
    cancelAnimationFrame(animationFrame.value)
    animationFrame.value = null
  }

  if (autoRefresh) {
    animate()
  }
})
</script>

<style scoped>
@keyframes spin-slow {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}

@keyframes spin-reverse {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(-360deg);
  }
}

.animate-spin-slow {
  animation: spin-slow 8s linear infinite;
}

.animate-spin-reverse {
  animation: spin-reverse 6s linear infinite;
}

/* Custom pulse animation */
@keyframes pulse {
  0%, 100% {
    opacity: 1;
    transform: scale(1);
  }
  50% {
    opacity: 0.7;
    transform: scale(1.2);
  }
}

.animate-pulse {
  animation: pulse 1.5s ease-in-out infinite;
}
</style>

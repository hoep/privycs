<template>
  <div class="space-y-8 p-8">
    <h1 class="text-3xl font-bold text-gray-900 dark:text-white">
      Dual-Ring Bandwidth Chart Demo
    </h1>
    
    <!-- Theme Toggle -->
    <div class="flex items-center space-x-4">
      <button
        @click="toggleDarkMode"
        class="px-4 py-2 rounded-lg bg-gray-200 dark:bg-gray-700 text-gray-900 dark:text-white"
      >
        {{ isDark ? '☀️ Light Mode' : '🌙 Dark Mode' }}
      </button>
      
      <button
        @click="toggleAnimation"
        class="px-4 py-2 rounded-lg bg-blue-200 dark:bg-blue-700 text-blue-900 dark:text-blue-100"
      >
        {{ isAnimated ? '⏸️ Pause' : '▶️ Animate' }}
      </button>
    </div>

    <!-- Demo Grid -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      
      <!-- Low Traffic -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-lg p-6">
        <h3 class="text-lg font-semibold mb-4 text-gray-900 dark:text-white">
          Low Traffic
        </h3>
        <DualRingBandwidthChart
          :upload-bytes="lowTraffic.upload"
          :download-bytes="lowTraffic.download"
          :max-bandwidth="maxBandwidth"
          :is-dark="isDark"
          :auto-refresh="isAnimated"
        />
      </div>

      <!-- Medium Traffic -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-lg p-6">
        <h3 class="text-lg font-semibold mb-4 text-gray-900 dark:text-white">
          Medium Traffic
        </h3>
        <DualRingBandwidthChart
          :upload-bytes="mediumTraffic.upload"
          :download-bytes="mediumTraffic.download"
          :max-bandwidth="maxBandwidth"
          :is-dark="isDark"
          :auto-refresh="isAnimated"
        />
      </div>

      <!-- High Traffic -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-lg p-6">
        <h3 class="text-lg font-semibold mb-4 text-gray-900 dark:text-white">
          High Traffic
        </h3>
        <DualRingBandwidthChart
          :upload-bytes="highTraffic.upload"
          :download-bytes="highTraffic.download"
          :max-bandwidth="maxBandwidth"
          :is-dark="isDark"
          :auto-refresh="isAnimated"
        />
      </div>

      <!-- Real-time Simulation -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-lg p-6">
        <h3 class="text-lg font-semibold mb-4 text-gray-900 dark:text-white">
          Real-time Simulation
        </h3>
        <DualRingBandwidthChart
          :upload-bytes="realtimeTraffic.upload"
          :download-bytes="realtimeTraffic.download"
          :max-bandwidth="maxBandwidth"
          :is-dark="isDark"
          :auto-refresh="isAnimated"
        />
      </div>

      <!-- Asymmetric Traffic -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-lg p-6">
        <h3 class="text-lg font-semibold mb-4 text-gray-900 dark:text-white">
          Asymmetric Traffic
        </h3>
        <DualRingBandwidthChart
          :upload-bytes="asymmetricTraffic.upload"
          :download-bytes="asymmetricTraffic.download"
          :max-bandwidth="maxBandwidth"
          :is-dark="isDark"
          :auto-refresh="isAnimated"
        />
      </div>

      <!-- Custom Size -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-lg p-6">
        <h3 class="text-lg font-semibold mb-4 text-gray-900 dark:text-white">
          Large Size
        </h3>
        <div class="flex justify-center">
          <DualRingBandwidthChart
            :upload-bytes="mediumTraffic.upload"
            :download-bytes="mediumTraffic.download"
            :max-bandwidth="maxBandwidth"
            :size="250"
            :is-dark="isDark"
            :auto-refresh="isAnimated"
          />
        </div>
      </div>
    </div>

    <!-- Controls -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-lg p-6">
      <h3 class="text-lg font-semibold mb-4 text-gray-900 dark:text-white">
        Traffic Controls
      </h3>
      
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <!-- Upload Control -->
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
            Upload: {{ formatBytes(customTraffic.upload) }}
          </label>
          <input
            v-model="customTraffic.upload"
            type="range"
            :min="0"
            :max="maxBandwidth"
            :step="maxBandwidth / 100"
            class="w-full h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer dark:bg-gray-700 slider-orange"
          />
        </div>

        <!-- Download Control -->
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
            Download: {{ formatBytes(customTraffic.download) }}
          </label>
          <input
            v-model="customTraffic.download"
            type="range"
            :min="0"
            :max="maxBandwidth"
            :step="maxBandwidth / 100"
            class="w-full h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer dark:bg-gray-700 slider-blue"
          />
        </div>
      </div>

      <!-- Custom Chart -->
      <div class="mt-6 flex justify-center">
        <div class="bg-gray-50 dark:bg-gray-900 rounded-xl p-4">
          <h4 class="text-center text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
            Custom Traffic
          </h4>
          <DualRingBandwidthChart
            :upload-bytes="customTraffic.upload"
            :download-bytes="customTraffic.download"
            :max-bandwidth="maxBandwidth"
            :is-dark="isDark"
            :auto-refresh="isAnimated"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, onUnmounted } from 'vue'
import DualRingBandwidthChart from '@/components/charts/DualRingBandwidthChart.vue'

// State
const isDark = ref(false)
const isAnimated = ref(true)
const maxBandwidth = 100 * 1024 * 1024 // 100 MB/s

// Traffic scenarios
const lowTraffic = reactive({
  upload: 512 * 1024,    // 512 KB/s
  download: 2 * 1024 * 1024  // 2 MB/s
})

const mediumTraffic = reactive({
  upload: 5 * 1024 * 1024,   // 5 MB/s
  download: 25 * 1024 * 1024  // 25 MB/s
})

const highTraffic = reactive({
  upload: 15 * 1024 * 1024,  // 15 MB/s
  download: 80 * 1024 * 1024  // 80 MB/s
})

const asymmetricTraffic = reactive({
  upload: 1 * 1024 * 1024,   // 1 MB/s (typical upload)
  download: 50 * 1024 * 1024  // 50 MB/s (high download)
})

const realtimeTraffic = reactive({
  upload: 0,
  download: 0
})

const customTraffic = reactive({
  upload: 10 * 1024 * 1024,  // 10 MB/s
  download: 30 * 1024 * 1024  // 30 MB/s
})

// Animation for real-time simulation
let animationInterval: number | null = null

const startRealtimeSimulation = () => {
  if (!isAnimated.value) return
  
  animationInterval = setInterval(() => {
    const time = Date.now() / 1000
    
    // Simulate varying traffic with sine waves
    realtimeTraffic.upload = Math.abs(
      Math.sin(time * 0.5) * 20 * 1024 * 1024 + 
      Math.sin(time * 1.2) * 5 * 1024 * 1024
    )
    
    realtimeTraffic.download = Math.abs(
      Math.cos(time * 0.3) * 60 * 1024 * 1024 + 
      Math.sin(time * 0.8) * 20 * 1024 * 1024
    )
  }, 100) // Update every 100ms
}

const stopRealtimeSimulation = () => {
  if (animationInterval) {
    clearInterval(animationInterval)
    animationInterval = null
  }
}

// Utility functions
const toggleDarkMode = () => {
  isDark.value = !isDark.value
  // Apply to document for demo
  if (isDark.value) {
    document.documentElement.classList.add('dark')
  } else {
    document.documentElement.classList.remove('dark')
  }
}

const toggleAnimation = () => {
  isAnimated.value = !isAnimated.value
  if (isAnimated.value) {
    startRealtimeSimulation()
  } else {
    stopRealtimeSimulation()
  }
}

const formatBytes = (bytes: number): string => {
  if (bytes === 0) return '0 B/s'
  
  const units = ['B/s', 'KB/s', 'MB/s', 'GB/s']
  const factor = 1024
  let size = bytes
  let unitIndex = 0
  
  while (size >= factor && unitIndex < units.length - 1) {
    size /= factor
    unitIndex++
  }
  
  return `${size.toFixed(1)} ${units[unitIndex]}`
}

// Lifecycle
onMounted(() => {
  // Check for system dark mode preference
  isDark.value = window.matchMedia('(prefers-color-scheme: dark)').matches
  toggleDarkMode()
  
  if (isAnimated.value) {
    startRealtimeSimulation()
  }
})

onUnmounted(() => {
  stopRealtimeSimulation()
})
</script>

<style scoped>
/* Custom slider styles */
.slider-orange::-webkit-slider-thumb {
  appearance: none;
  height: 20px;
  width: 20px;
  border-radius: 50%;
  background: linear-gradient(45deg, #F59E0B, #DC2626);
  cursor: pointer;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
}

.slider-blue::-webkit-slider-thumb {
  appearance: none;
  height: 20px;
  width: 20px;
  border-radius: 50%;
  background: linear-gradient(45deg, #3B82F6, #1D4ED8);
  cursor: pointer;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
}

.slider-orange::-moz-range-thumb {
  height: 20px;
  width: 20px;
  border-radius: 50%;
  background: linear-gradient(45deg, #F59E0B, #DC2626);
  cursor: pointer;
  border: none;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
}

.slider-blue::-moz-range-thumb {
  height: 20px;
  width: 20px;
  border-radius: 50%;
  background: linear-gradient(45deg, #3B82F6, #1D4ED8);
  cursor: pointer;
  border: none;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
}
</style>
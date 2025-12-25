<template>
  <div
    :class="[
      'rounded-xl border p-6 transition-all',
      isConfigured
        ? 'bg-gradient-to-r from-primary-50 to-secondary-50 dark:from-primary-900/20 dark:to-secondary-900/20 border-primary-200 dark:border-primary-800/50'
        : 'bg-gradient-to-r from-gray-50 to-gray-100 dark:from-gray-800 dark:to-gray-700 border-gray-200 dark:border-gray-600'
    ]"
  >
    <div class="flex items-center justify-between">
      <div class="flex items-center space-x-4">
        <div :class="[
          'p-3 rounded-lg shadow-sm',
          isConfigured
            ? 'bg-primary-100 dark:bg-primary-900/50'
            : 'bg-white dark:bg-gray-800'
        ]">
          <ShieldExclamationIcon :class="[
            'h-6 w-6',
            isConfigured ? 'text-primary-600 dark:text-primary-400' : 'text-gray-400'
          ]" />
        </div>
        <div>
          <h4 class="text-sm font-semibold text-gray-900 dark:text-white">External Threat Intelligence</h4>
          <p class="text-xs text-gray-500 dark:text-gray-400">
            {{ statusText }}
          </p>
        </div>
      </div>

      <!-- Status Section -->
      <div class="flex items-center space-x-3">
        <!-- Loading State -->
        <div v-if="isLoading" class="flex items-center space-x-2">
          <svg class="animate-spin h-4 w-4 text-primary-500" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
          </svg>
          <span class="text-xs text-gray-500 dark:text-gray-400">Checking...</span>
        </div>

        <!-- Configured: Show service badges -->
        <div v-else-if="isConfigured && status" class="flex items-center space-x-2">
          <!-- Service Badges -->
          <div class="flex items-center space-x-1">
            <span
              v-for="service in status.enabled_services"
              :key="service"
              class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400"
            >
              {{ formatServiceName(service) }}
            </span>
          </div>

          <!-- Cache Size -->
          <span v-if="status.cache_size > 0" class="text-xs text-gray-500 dark:text-gray-400">
            {{ status.cache_size }} cached
          </span>

          <!-- Settings Link -->
          <router-link
            to="/settings/threat-intel"
            class="inline-flex items-center text-xs text-primary-600 dark:text-primary-400 hover:text-primary-800 dark:hover:text-primary-300"
          >
            <Cog6ToothIcon class="h-4 w-4" />
          </router-link>
        </div>

        <!-- Not Configured: Setup prompt -->
        <div v-else class="flex items-center space-x-3">
          <span class="inline-flex items-center rounded-full bg-gray-100 dark:bg-gray-700 px-3 py-1 text-xs font-medium text-gray-600 dark:text-gray-300">
            Not Configured
          </span>
          <router-link
            to="/settings/threat-intel"
            class="inline-flex items-center px-3 py-1.5 text-xs font-medium rounded-lg bg-primary-600 text-white hover:bg-primary-700 transition-colors"
          >
            <Cog6ToothIcon class="h-4 w-4 mr-1" />
            Configure
          </router-link>
        </div>
      </div>
    </div>

    <!-- Expanded Info (when configured) -->
    <div v-if="isConfigured && !isLoading && status" class="mt-4 pt-4 border-t border-primary-200/50 dark:border-primary-800/30">
      <div class="grid grid-cols-3 gap-4">
        <!-- AbuseIPDB Status -->
        <div class="flex items-center space-x-2">
          <div class="w-2 h-2 rounded-full" :class="serviceEnabled('abuseipdb') ? 'bg-success-500' : 'bg-gray-400'"></div>
          <span class="text-xs font-medium text-gray-700 dark:text-gray-300">AbuseIPDB</span>
          <span v-if="serviceEnabled('abuseipdb')" class="text-xs text-success-600 dark:text-success-400">Active</span>
          <span v-else class="text-xs text-gray-500">Disabled</span>
        </div>

        <!-- GreyNoise Status -->
        <div class="flex items-center space-x-2">
          <div class="w-2 h-2 rounded-full" :class="serviceEnabled('greynoise') ? 'bg-success-500' : 'bg-gray-400'"></div>
          <span class="text-xs font-medium text-gray-700 dark:text-gray-300">GreyNoise</span>
          <span v-if="serviceEnabled('greynoise')" class="text-xs text-success-600 dark:text-success-400">Active</span>
          <span v-else class="text-xs text-gray-500">Disabled</span>
        </div>

        <!-- OTX Status -->
        <div class="flex items-center space-x-2">
          <div class="w-2 h-2 rounded-full" :class="serviceEnabled('otx') ? 'bg-success-500' : 'bg-gray-400'"></div>
          <span class="text-xs font-medium text-gray-700 dark:text-gray-300">OTX AlienVault</span>
          <span v-if="serviceEnabled('otx')" class="text-xs text-success-600 dark:text-success-400">Active</span>
          <span v-else class="text-xs text-gray-500">Disabled</span>
        </div>
      </div>

      <!-- Rate Limit Info -->
      <div v-if="hasRateLimitWarning" class="mt-3 flex items-center text-xs text-warning-600 dark:text-warning-400">
        <ExclamationTriangleIcon class="h-4 w-4 mr-1" />
        <span>Some services have low remaining requests. Consider enabling caching.</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import {
  ShieldExclamationIcon,
  Cog6ToothIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import { useThreatIntel, type ThreatIntelStatus } from '@/composables/useThreatIntel'

const {
  threatIntelConfigured,
  checkThreatIntelStatus,
  threatIntelStatus
} = useThreatIntel()

const isLoading = ref(false)
const status = ref<ThreatIntelStatus | null>(null)

const isConfigured = computed(() => threatIntelConfigured.value)

const statusText = computed(() => {
  if (isLoading.value) return 'Checking service status...'
  if (!isConfigured.value) return 'Configure API keys for AbuseIPDB, GreyNoise, OTX'

  const count = status.value?.enabled_services?.length || 0
  if (count === 0) return 'No services enabled'
  if (count === 1) return '1 service active'
  return `${count} services active`
})

const hasRateLimitWarning = computed(() => {
  if (!status.value?.rate_limits) return false

  return Object.values(status.value.rate_limits).some(
    (limit: { requests_remaining: number }) => limit.requests_remaining < 10
  )
})

// Check if a specific service is enabled
const serviceEnabled = (service: string): boolean => {
  if (!status.value?.enabled_services) return false
  return status.value.enabled_services.includes(service)
}

// Format service name for display
const formatServiceName = (service: string): string => {
  switch (service) {
    case 'abuseipdb':
      return 'AbuseIPDB'
    case 'greynoise':
      return 'GreyNoise'
    case 'otx':
      return 'OTX'
    default:
      return service
  }
}

// Load status on mount
onMounted(async () => {
  isLoading.value = true
  try {
    await checkThreatIntelStatus()
    status.value = threatIntelStatus.value
  } catch (error) {
    console.error('[ThreatIntelSummary] Failed to load status:', error)
  } finally {
    isLoading.value = false
  }
})
</script>

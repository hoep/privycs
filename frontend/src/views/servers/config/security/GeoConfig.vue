<template>
  <div class="space-y-6">
    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
    </div>

    <template v-else>
      <!-- Geolocation Status Header -->
      <div class="bg-white dark:bg-gray-800 shadow-sm rounded-xl border border-gray-200 dark:border-gray-700 overflow-hidden">
        <div class="bg-gradient-to-r from-blue-600 to-indigo-600 px-6 py-5">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-4">
              <div class="p-3 bg-white/10 backdrop-blur-sm rounded-lg">
                <GlobeAltIcon class="h-8 w-8 text-white" />
              </div>
              <div>
                <h3 class="text-xl font-bold text-white">IP Geolocation</h3>
                <p class="text-sm text-blue-100">IP address geolocation and country detection</p>
              </div>
            </div>
            <div class="flex items-center space-x-3">
              <span class="inline-flex items-center px-4 py-2 rounded-full text-sm font-semibold backdrop-blur-sm bg-green-400/20 text-green-100 ring-2 ring-green-400">
                <span class="w-2.5 h-2.5 mr-2 rounded-full animate-pulse bg-green-300"></span>
                Active
              </span>
            </div>
          </div>
        </div>

        <!-- Database Info -->
        <div class="px-6 py-4 bg-gray-50 dark:bg-gray-900/50 border-t border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between text-sm">
            <div class="flex items-center space-x-6">
              <div>
                <span class="text-gray-500 dark:text-gray-400">Database:</span>
                <span class="ml-2 font-semibold text-gray-900 dark:text-white">GeoLite2-City</span>
              </div>
              <div>
                <span class="text-gray-500 dark:text-gray-400">Version:</span>
                <span class="ml-2 font-medium text-gray-700 dark:text-gray-300">{{ geoStatus?.version || 'N/A' }}</span>
              </div>
              <div>
                <span class="text-gray-500 dark:text-gray-400">Last Update:</span>
                <span class="ml-2 font-medium text-gray-700 dark:text-gray-300">{{ formatDate(geoStatus?.last_update) }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- IP Lookup Tool -->
      <div class="bg-white dark:bg-gray-800 shadow-sm rounded-xl border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">IP Lookup Tool</h3>
        <p class="text-sm text-gray-500 dark:text-gray-400 mb-4">
          Enter an IP address to look up its geolocation information
        </p>

        <div class="flex gap-3">
          <input
            v-model="lookupIP"
            type="text"
            placeholder="e.g., 8.8.8.8"
            class="flex-1 rounded-lg border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-blue-500 focus:ring-blue-500"
            @keyup.enter="performLookup"
          />
          <button
            @click="performLookup"
            :disabled="isLookingUp || !lookupIP"
            class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-lg shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            <MagnifyingGlassIcon class="h-5 w-5 mr-2" />
            Lookup
          </button>
        </div>

        <!-- Lookup Result -->
        <div v-if="lookupResult" class="mt-6 bg-gray-50 dark:bg-gray-900/50 rounded-lg p-4 border border-gray-200 dark:border-gray-700">
          <div class="grid grid-cols-2 gap-4">
            <div>
              <span class="text-sm font-medium text-gray-500 dark:text-gray-400">IP Address:</span>
              <p class="text-base font-semibold text-gray-900 dark:text-white mt-1">{{ lookupResult.ip }}</p>
            </div>
            <div>
              <span class="text-sm font-medium text-gray-500 dark:text-gray-400">Country:</span>
              <div class="flex items-center space-x-2 mt-1">
                <FlagIcon :country-code="lookupResult.country_code" size="lg" />
                <p class="text-base font-semibold text-gray-900 dark:text-white">{{ lookupResult.country }}</p>
              </div>
            </div>
            <div>
              <span class="text-sm font-medium text-gray-500 dark:text-gray-400">City:</span>
              <p class="text-base font-semibold text-gray-900 dark:text-white mt-1">{{ lookupResult.city || 'N/A' }}</p>
            </div>
            <div>
              <span class="text-sm font-medium text-gray-500 dark:text-gray-400">Coordinates:</span>
              <p class="text-base font-semibold text-gray-900 dark:text-white mt-1">
                {{ lookupResult.latitude.toFixed(4) }}, {{ lookupResult.longitude.toFixed(4) }}
              </p>
            </div>
          </div>
        </div>

        <div v-if="lookupError" class="mt-4 bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 rounded-lg p-4">
          <p class="text-sm text-red-800 dark:text-red-200">{{ lookupError }}</p>
        </div>
      </div>

      <!-- Usage Information -->
      <div class="bg-white dark:bg-gray-800 shadow-sm rounded-xl border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">Geolocation Features</h3>
        <div class="space-y-3">
          <div class="flex items-start">
            <CheckCircleIcon class="h-6 w-6 text-green-500 mr-3 flex-shrink-0" />
            <div>
              <p class="text-sm font-medium text-gray-900 dark:text-white">Country Flags in Alerts</p>
              <p class="text-xs text-gray-500 dark:text-gray-400 mt-1">
                IP addresses in security alerts automatically display their country flag
              </p>
            </div>
          </div>
          <div class="flex items-start">
            <CheckCircleIcon class="h-6 w-6 text-green-500 mr-3 flex-shrink-0" />
            <div>
              <p class="text-sm font-medium text-gray-900 dark:text-white">Country Flags in CrowdSec Bans</p>
              <p class="text-xs text-gray-500 dark:text-gray-400 mt-1">
                Banned IP addresses show their country of origin for better threat analysis
              </p>
            </div>
          </div>
          <div class="flex items-start">
            <CheckCircleIcon class="h-6 w-6 text-green-500 mr-3 flex-shrink-0" />
            <div>
              <p class="text-sm font-medium text-gray-900 dark:text-white">Batch IP Lookups</p>
              <p class="text-xs text-gray-500 dark:text-gray-400 mt-1">
                Multiple IP addresses are resolved efficiently with caching for better performance
              </p>
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import {
  GlobeAltIcon,
  MagnifyingGlassIcon,
  CheckCircleIcon
} from '@heroicons/vue/24/outline'
import { useGeolocation } from '@/composables/useGeolocation'
import FlagIcon from '@/components/ui/FlagIcon.vue'

const props = defineProps<{
  serverId: string
}>()

const {
  geolocationStatus: geoStatus,
  lookupIP: lookupIPFn
} = useGeolocation()

const isLoading = ref(false)
const lookupIP = ref('')
const isLookingUp = ref(false)
const lookupResult = ref<any>(null)
const lookupError = ref('')

onMounted(async () => {
  isLoading.value = false
})

const performLookup = async () => {
  if (!lookupIP.value) return

  isLookingUp.value = true
  lookupError.value = ''
  lookupResult.value = null

  try {
    const result = await lookupIPFn(lookupIP.value)
    if (result) {
      lookupResult.value = result
    } else {
      lookupError.value = 'Could not find geolocation data for this IP address'
    }
  } catch (error) {
    lookupError.value = 'Failed to lookup IP address. Please try again.'
    console.error('IP lookup failed:', error)
  } finally {
    isLookingUp.value = false
  }
}

const formatDate = (dateString: string | undefined) => {
  if (!dateString) return 'N/A'
  const date = new Date(dateString)
  return date.toLocaleDateString('en-US', {
    year: 'numeric',
    month: 'short',
    day: 'numeric'
  })
}
</script>

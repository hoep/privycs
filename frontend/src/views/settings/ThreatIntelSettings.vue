<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
    <div class="mb-6">
      <h2 class="text-2xl font-bold text-gray-900 dark:text-white">Threat Intelligence Services</h2>
      <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
        Configure external threat intelligence APIs for IP reputation lookups
      </p>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <svg class="animate-spin h-8 w-8 text-info-500" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
      </svg>
    </div>

    <div v-else class="space-y-8">
      <!-- AbuseIPDB Section -->
      <div class="border border-gray-200 dark:border-gray-700 rounded-xl overflow-hidden">
        <div class="bg-gray-50 dark:bg-gray-900/50 px-6 py-4 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 bg-info-100 dark:bg-info-900/30 rounded-lg">
                <ShieldCheckIcon class="h-5 w-5 text-info-600 dark:text-info-400" />
              </div>
              <div>
                <h3 class="text-lg font-semibold text-gray-900 dark:text-white">AbuseIPDB</h3>
                <p class="text-sm text-gray-500 dark:text-gray-400">IP abuse reports and confidence scores</p>
              </div>
            </div>
            <div class="flex items-center space-x-2">
              <span v-if="config.abuseipdb_api_key" class="text-xs text-success-600 dark:text-success-400 font-medium">Key configured</span>
              <label class="relative inline-flex items-center cursor-pointer">
                <input
                  type="checkbox"
                  v-model="config.abuseipdb_enabled"
                  :disabled="!config.abuseipdb_api_key"
                  class="sr-only peer"
                />
                <div class="w-11 h-6 bg-gray-200 dark:bg-gray-700 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-info-300 dark:peer-focus:ring-info-800 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-info-600 peer-disabled:opacity-50 peer-disabled:cursor-not-allowed"></div>
              </label>
            </div>
          </div>
        </div>
        <div class="px-6 py-4 space-y-4">
          <div>
            <label class="block text-sm font-medium text-gray-900 dark:text-white mb-2">API Key</label>
            <div class="flex space-x-3">
              <input
                :type="showAbuseIPDBKey ? 'text' : 'password'"
                v-model="config.abuseipdb_api_key"
                placeholder="Enter your AbuseIPDB API key"
                class="flex-1 rounded-lg border border-gray-300 dark:border-gray-600 px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-info-500/20 focus:border-info-500 font-mono text-sm"
              />
              <button
                type="button"
                @click="showAbuseIPDBKey = !showAbuseIPDBKey"
                class="px-3 py-2 text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200"
              >
                <EyeIcon v-if="!showAbuseIPDBKey" class="h-5 w-5" />
                <EyeSlashIcon v-else class="h-5 w-5" />
              </button>
            </div>
            <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">
              Get your free API key at <a href="https://www.abuseipdb.com/account/api" target="_blank" class="text-info-600 hover:underline">abuseipdb.com</a>
              <span class="text-gray-400 mx-1">|</span>
              <span>1,000 requests/day (free tier)</span>
            </p>
          </div>
        </div>
      </div>

      <!-- GreyNoise Section -->
      <div class="border border-gray-200 dark:border-gray-700 rounded-xl overflow-hidden">
        <div class="bg-gray-50 dark:bg-gray-900/50 px-6 py-4 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                <SignalIcon class="h-5 w-5 text-secondary-600 dark:text-secondary-400" />
              </div>
              <div>
                <h3 class="text-lg font-semibold text-gray-900 dark:text-white">GreyNoise</h3>
                <p class="text-sm text-gray-500 dark:text-gray-400">Internet background noise classification</p>
              </div>
            </div>
            <div class="flex items-center space-x-2">
              <span v-if="config.greynoise_api_key" class="text-xs text-success-600 dark:text-success-400 font-medium">Key configured</span>
              <label class="relative inline-flex items-center cursor-pointer">
                <input
                  type="checkbox"
                  v-model="config.greynoise_enabled"
                  :disabled="!config.greynoise_api_key"
                  class="sr-only peer"
                />
                <div class="w-11 h-6 bg-gray-200 dark:bg-gray-700 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-secondary-300 dark:peer-focus:ring-secondary-800 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-secondary-600 peer-disabled:opacity-50 peer-disabled:cursor-not-allowed"></div>
              </label>
            </div>
          </div>
        </div>
        <div class="px-6 py-4 space-y-4">
          <div>
            <label class="block text-sm font-medium text-gray-900 dark:text-white mb-2">API Key</label>
            <div class="flex space-x-3">
              <input
                :type="showGreyNoiseKey ? 'text' : 'password'"
                v-model="config.greynoise_api_key"
                placeholder="Enter your GreyNoise API key"
                class="flex-1 rounded-lg border border-gray-300 dark:border-gray-600 px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-secondary-500/20 focus:border-secondary-500 font-mono text-sm"
              />
              <button
                type="button"
                @click="showGreyNoiseKey = !showGreyNoiseKey"
                class="px-3 py-2 text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200"
              >
                <EyeIcon v-if="!showGreyNoiseKey" class="h-5 w-5" />
                <EyeSlashIcon v-else class="h-5 w-5" />
              </button>
            </div>
            <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">
              Get your free API key at <a href="https://viz.greynoise.io/account/api-key" target="_blank" class="text-secondary-600 hover:underline">greynoise.io</a>
              <span class="text-gray-400 mx-1">|</span>
              <span class="text-warning-600">50 requests/day (Community API - very limited!)</span>
            </p>
          </div>
        </div>
      </div>

      <!-- OTX AlienVault Section -->
      <div class="border border-gray-200 dark:border-gray-700 rounded-xl overflow-hidden">
        <div class="bg-gray-50 dark:bg-gray-900/50 px-6 py-4 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 bg-success-100 dark:bg-success-900/30 rounded-lg">
                <GlobeAltIcon class="h-5 w-5 text-success-600 dark:text-success-400" />
              </div>
              <div>
                <h3 class="text-lg font-semibold text-gray-900 dark:text-white">OTX AlienVault</h3>
                <p class="text-sm text-gray-500 dark:text-gray-400">Open Threat Exchange pulse data</p>
              </div>
            </div>
            <div class="flex items-center space-x-2">
              <span v-if="config.otx_api_key" class="text-xs text-success-600 dark:text-success-400 font-medium">Key configured</span>
              <label class="relative inline-flex items-center cursor-pointer">
                <input
                  type="checkbox"
                  v-model="config.otx_enabled"
                  :disabled="!config.otx_api_key"
                  class="sr-only peer"
                />
                <div class="w-11 h-6 bg-gray-200 dark:bg-gray-700 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-success-300 dark:peer-focus:ring-success-800 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-success-600 peer-disabled:opacity-50 peer-disabled:cursor-not-allowed"></div>
              </label>
            </div>
          </div>
        </div>
        <div class="px-6 py-4 space-y-4">
          <div>
            <label class="block text-sm font-medium text-gray-900 dark:text-white mb-2">API Key</label>
            <div class="flex space-x-3">
              <input
                :type="showOTXKey ? 'text' : 'password'"
                v-model="config.otx_api_key"
                placeholder="Enter your OTX AlienVault API key"
                class="flex-1 rounded-lg border border-gray-300 dark:border-gray-600 px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-success-500/20 focus:border-success-500 font-mono text-sm"
              />
              <button
                type="button"
                @click="showOTXKey = !showOTXKey"
                class="px-3 py-2 text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200"
              >
                <EyeIcon v-if="!showOTXKey" class="h-5 w-5" />
                <EyeSlashIcon v-else class="h-5 w-5" />
              </button>
            </div>
            <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">
              Get your free API key at <a href="https://otx.alienvault.com/api" target="_blank" class="text-success-600 hover:underline">otx.alienvault.com</a>
              <span class="text-gray-400 mx-1">|</span>
              <span>Unlimited requests (free)</span>
            </p>
          </div>
        </div>
      </div>

      <!-- Cache Settings -->
      <div class="border border-gray-200 dark:border-gray-700 rounded-xl overflow-hidden">
        <div class="bg-gray-50 dark:bg-gray-900/50 px-6 py-4 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-gray-100 dark:bg-gray-800 rounded-lg">
              <ClockIcon class="h-5 w-5 text-gray-600 dark:text-gray-400" />
            </div>
            <div>
              <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Cache Settings</h3>
              <p class="text-sm text-gray-500 dark:text-gray-400">Configure result caching to reduce API calls</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-4 space-y-4">
          <div>
            <label class="block text-sm font-medium text-gray-900 dark:text-white mb-2">Cache TTL (Hours)</label>
            <div class="flex items-center space-x-4">
              <input
                type="range"
                v-model="config.cache_ttl_hours"
                min="1"
                max="168"
                class="w-64 h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer dark:bg-gray-700"
              />
              <span class="text-sm font-mono text-gray-900 dark:text-white w-16">{{ config.cache_ttl_hours }}h</span>
            </div>
            <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">
              How long to cache lookup results (1-168 hours). Longer = fewer API calls, less fresh data.
            </p>
          </div>

          <!-- Cache Status -->
          <div v-if="status" class="flex items-center justify-between py-3 border-t border-gray-200 dark:border-gray-700">
            <div class="flex items-center space-x-2">
              <span class="text-sm text-gray-600 dark:text-gray-400">Cached entries:</span>
              <span class="text-sm font-medium text-gray-900 dark:text-white">{{ status.cache_size }}</span>
            </div>
            <button
              @click="clearCache"
              :disabled="isClearingCache || status.cache_size === 0"
              class="inline-flex items-center px-3 py-1.5 text-xs font-medium text-error-600 hover:text-error-700 dark:text-error-400 dark:hover:text-error-300 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <TrashIcon class="h-4 w-4 mr-1" />
              {{ isClearingCache ? 'Clearing...' : 'Clear Cache' }}
            </button>
          </div>
        </div>
      </div>

      <!-- Status Message -->
      <div v-if="message" class="p-4 rounded-lg" :class="[
        messageType === 'success'
          ? 'bg-success-50 dark:bg-success-900/20 text-success-800 dark:text-success-200 border border-success-200 dark:border-success-800'
          : 'bg-error-50 dark:bg-error-900/20 text-error-800 dark:text-error-200 border border-error-200 dark:border-error-800'
      ]">
        {{ message }}
      </div>

      <!-- Action Buttons -->
      <div class="flex items-center justify-between pt-4 border-t border-gray-200 dark:border-gray-700">
        <button
          @click="testConnection"
          :disabled="isTesting || !hasAnyEnabled"
          class="inline-flex items-center px-4 py-2.5 bg-gray-600 hover:bg-gray-700 text-white text-sm font-medium rounded-lg focus:outline-none focus:ring-2 focus:ring-gray-500 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          <ArrowPathIcon v-if="isTesting" class="animate-spin -ml-1 mr-2 h-4 w-4" />
          <BeakerIcon v-else class="h-4 w-4 mr-2" />
          {{ isTesting ? 'Testing...' : 'Test Connection' }}
        </button>
        <button
          @click="saveSettings"
          :disabled="isSaving"
          class="inline-flex items-center px-4 py-2.5 bg-info-600 hover:bg-info-700 text-white text-sm font-medium rounded-lg focus:outline-none focus:ring-2 focus:ring-info-500 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          <ArrowPathIcon v-if="isSaving" class="animate-spin -ml-1 mr-2 h-4 w-4" />
          {{ isSaving ? 'Saving...' : 'Save Settings' }}
        </button>
      </div>

      <!-- Test Results -->
      <div v-if="testResults" class="border border-gray-200 dark:border-gray-700 rounded-xl overflow-hidden">
        <div class="bg-gray-50 dark:bg-gray-900/50 px-6 py-4 border-b border-gray-200 dark:border-gray-700">
          <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Test Results</h3>
          <p class="text-sm text-gray-500 dark:text-gray-400">Test IP: {{ testResults.test_ip }}</p>
        </div>
        <div class="px-6 py-4 space-y-3">
          <div v-if="testResults.success" class="space-y-3">
            <div class="flex items-center justify-between">
              <span class="text-sm text-gray-600 dark:text-gray-400">Risk Score</span>
              <span :class="[
                'px-2 py-1 rounded text-sm font-medium',
                getRiskLevelClass(testResults.risk_level)
              ]">
                {{ testResults.risk_score }}% ({{ testResults.risk_level }})
              </span>
            </div>

            <!-- Service Results -->
            <div v-for="(result, service) in testResults.service_results" :key="service" class="flex items-center justify-between py-2 border-t border-gray-200 dark:border-gray-700">
              <span class="text-sm font-medium text-gray-700 dark:text-gray-300">{{ formatServiceName(service) }}</span>
              <span :class="[
                'px-2 py-0.5 rounded text-xs font-medium',
                result.success ? 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400' : 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-400'
              ]">
                {{ result.success ? 'OK' : 'Failed' }}
              </span>
            </div>
          </div>
          <div v-else class="text-error-600 dark:text-error-400">
            {{ testResults.error }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import {
  ShieldCheckIcon,
  SignalIcon,
  GlobeAltIcon,
  ClockIcon,
  EyeIcon,
  EyeSlashIcon,
  ArrowPathIcon,
  BeakerIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'
import { useThreatIntel, type ThreatIntelStatus, type ThreatIntelSettings } from '@/composables/useThreatIntel'

const {
  getSettings,
  updateSettings,
  testConnection: testThreatIntelConnection,
  clearServerCache,
  getRiskLevelClass,
  checkThreatIntelStatus,
  threatIntelStatus
} = useThreatIntel()

// Form state
const config = reactive({
  abuseipdb_api_key: '',
  abuseipdb_enabled: false,
  greynoise_api_key: '',
  greynoise_enabled: false,
  otx_api_key: '',
  otx_enabled: false,
  cache_ttl_hours: 24
})

// UI state
const isLoading = ref(true)
const isSaving = ref(false)
const isTesting = ref(false)
const isClearingCache = ref(false)
const message = ref('')
const messageType = ref<'success' | 'error'>('success')
const status = ref<ThreatIntelStatus | null>(null)
const testResults = ref<any>(null)

// Key visibility toggles
const showAbuseIPDBKey = ref(false)
const showGreyNoiseKey = ref(false)
const showOTXKey = ref(false)

// Computed
const hasAnyEnabled = computed(() =>
  config.abuseipdb_enabled || config.greynoise_enabled || config.otx_enabled
)

// Load settings
const loadSettings = async () => {
  isLoading.value = true
  try {
    const settings = await getSettings()
    if (settings) {
      // Load all settings including API keys
      config.abuseipdb_api_key = settings.abuseipdb_api_key || ''
      config.abuseipdb_enabled = settings.abuseipdb_enabled
      config.greynoise_api_key = settings.greynoise_api_key || ''
      config.greynoise_enabled = settings.greynoise_enabled
      config.otx_api_key = settings.otx_api_key || ''
      config.otx_enabled = settings.otx_enabled
      config.cache_ttl_hours = settings.cache_ttl_hours || 24
    }

    await checkThreatIntelStatus()
    status.value = threatIntelStatus.value
  } catch (error) {
    console.error('[ThreatIntelSettings] Failed to load settings:', error)
    showMessage('Failed to load settings', 'error')
  } finally {
    isLoading.value = false
  }
}

// Save settings
const saveSettings = async () => {
  isSaving.value = true
  try {
    const success = await updateSettings({
      abuseipdb_api_key: config.abuseipdb_api_key || undefined,
      abuseipdb_enabled: config.abuseipdb_enabled,
      greynoise_api_key: config.greynoise_api_key || undefined,
      greynoise_enabled: config.greynoise_enabled,
      otx_api_key: config.otx_api_key || undefined,
      otx_enabled: config.otx_enabled,
      cache_ttl_hours: config.cache_ttl_hours
    })

    if (success) {
      showMessage('Settings saved successfully', 'success')
      // Reload settings and status from server
      await loadSettings()
    } else {
      showMessage('Failed to save settings', 'error')
    }
  } catch (error) {
    console.error('[ThreatIntelSettings] Failed to save settings:', error)
    showMessage('Failed to save settings', 'error')
  } finally {
    isSaving.value = false
  }
}

// Test connection
const testConnection = async () => {
  isTesting.value = true
  testResults.value = null
  try {
    const result = await testThreatIntelConnection()
    testResults.value = result
    if (result.success) {
      showMessage('Connection test successful!', 'success')
    } else {
      showMessage('Connection test failed: ' + result.error, 'error')
    }
  } catch (error) {
    console.error('[ThreatIntelSettings] Connection test failed:', error)
    showMessage('Connection test failed', 'error')
  } finally {
    isTesting.value = false
  }
}

// Clear cache
const clearCache = async () => {
  isClearingCache.value = true
  try {
    const success = await clearServerCache()
    if (success) {
      showMessage('Cache cleared successfully', 'success')
      // Reload status
      await checkThreatIntelStatus()
      status.value = threatIntelStatus.value
    } else {
      showMessage('Failed to clear cache', 'error')
    }
  } catch (error) {
    console.error('[ThreatIntelSettings] Failed to clear cache:', error)
    showMessage('Failed to clear cache', 'error')
  } finally {
    isClearingCache.value = false
  }
}

// Helpers
const showMessage = (msg: string, type: 'success' | 'error') => {
  message.value = msg
  messageType.value = type
  setTimeout(() => {
    message.value = ''
  }, 5000)
}

const formatServiceName = (service: string): string => {
  switch (service) {
    case 'abuseipdb':
      return 'AbuseIPDB'
    case 'greynoise':
      return 'GreyNoise'
    case 'otx':
      return 'OTX AlienVault'
    default:
      return service
  }
}

// Initialize
onMounted(() => {
  loadSettings()
})
</script>

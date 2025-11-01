<template>
  <div class="space-y-6">
    <!-- Geolocation Database -->
    <div class="bg-white dark:bg-gray-800 shadow-sm rounded-xl border border-gray-200 dark:border-gray-700 overflow-hidden">
      <div class="bg-gradient-to-r from-blue-600 to-indigo-600 px-6 py-5">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="p-3 bg-white/10 backdrop-blur-sm rounded-lg">
              <GlobeAltIcon class="h-8 w-8 text-white" />
            </div>
            <div>
              <h3 class="text-xl font-bold text-white">Geolocation Database</h3>
              <p class="text-sm text-blue-100">GeoLite2-City IP geolocation database for Gateway and Frontend</p>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <!-- Installation Status Badge -->
            <span
              v-if="geolocationStatus.installed"
              class="inline-flex items-center px-4 py-2 rounded-full text-sm font-semibold backdrop-blur-sm bg-green-400/20 text-green-100 ring-2 ring-green-400"
            >
              <span class="w-2.5 h-2.5 mr-2 rounded-full animate-pulse bg-green-300"></span>
              Installed
            </span>
            <span
              v-else
              class="inline-flex items-center px-4 py-2 rounded-full text-sm font-semibold backdrop-blur-sm bg-gray-400/20 text-gray-100 ring-2 ring-gray-400"
            >
              Not Installed
            </span>

            <!-- Action Buttons -->
            <div class="flex items-center space-x-2">
              <button
                v-if="!geolocationStatus.installed"
                @click="deployGeolocation"
                :disabled="isDeploying"
                class="inline-flex items-center px-4 py-2 text-sm font-semibold text-white bg-gradient-to-r from-blue-600 to-indigo-600 hover:from-blue-700 hover:to-indigo-700 disabled:from-gray-600 disabled:to-gray-600 rounded-lg shadow-lg transition-all transform hover:scale-105"
              >
                <ArrowPathIcon :class="['h-5 w-5 mr-2', isDeploying && 'animate-spin']" />
                {{ isDeploying ? 'Deploying...' : 'Deploy Database' }}
              </button>

              <template v-else>
                <button
                  @click="checkForUpdates"
                  :disabled="isCheckingUpdate"
                  class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-white bg-yellow-600 hover:bg-yellow-700 disabled:bg-gray-600 rounded-lg transition-colors"
                >
                  <ArrowPathIcon :class="['h-4 w-4 mr-1', isCheckingUpdate && 'animate-spin']" />
                  Check for Update
                </button>

                <button
                  v-if="updateInfo.updateAvailable"
                  @click="downloadUpdate"
                  :disabled="isDownloading"
                  class="inline-flex items-center px-4 py-2 text-sm font-semibold text-white bg-gradient-to-r from-green-600 to-emerald-600 hover:from-green-700 hover:to-emerald-700 disabled:from-gray-600 disabled:to-gray-600 rounded-lg shadow-lg transition-all transform hover:scale-105"
                >
                  <ArrowDownTrayIcon :class="['h-5 w-5 mr-2', isDownloading && 'animate-bounce']" />
                  {{ isDownloading ? 'Downloading...' : 'Download Update' }}
                </button>
              </template>
            </div>
          </div>
        </div>
      </div>

      <!-- Database Info -->
      <div class="px-6 py-4 bg-gray-50 dark:bg-gray-900/50 border-t border-gray-200 dark:border-gray-700">
        <div class="flex items-center justify-between text-sm">
          <div class="flex items-center space-x-6">
            <div>
              <span class="text-gray-500 dark:text-gray-400">Version:</span>
              <span class="ml-2 font-semibold text-gray-900 dark:text-white">
                {{ geolocationStatus.version || 'N/A' }}
              </span>
            </div>
            <div>
              <span class="text-gray-500 dark:text-gray-400">Last Update:</span>
              <span class="ml-2 font-medium text-gray-700 dark:text-gray-300">
                {{ formatDate(geolocationStatus.lastUpdate) }}
              </span>
            </div>
            <div>
              <span class="text-gray-500 dark:text-gray-400">File Size:</span>
              <span class="ml-2 font-medium text-gray-700 dark:text-gray-300">
                {{ formatFileSize(geolocationStatus.fileSize) }}
              </span>
            </div>
          </div>
          <button
            @click="refreshStatus"
            :disabled="isRefreshing"
            class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-gray-700 dark:text-gray-300 hover:text-gray-900 dark:hover:text-white bg-white dark:bg-gray-800 rounded-lg border border-gray-300 dark:border-gray-600 hover:border-gray-400 dark:hover:border-gray-500 transition-colors"
          >
            <ArrowPathIcon :class="['h-4 w-4 mr-2', isRefreshing && 'animate-spin']" />
            Refresh
          </button>
        </div>
      </div>
    </div>

    <!-- Database Info Card -->
    <div class="bg-white dark:bg-gray-800 shadow-sm rounded-xl border border-gray-200 dark:border-gray-700 overflow-hidden">
      <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white flex items-center">
          <InformationCircleIcon class="h-5 w-5 mr-2 text-blue-600" />
          Database Information
        </h3>
      </div>

      <div class="px-6 py-6 space-y-4">
        <div>
          <h4 class="text-sm font-medium text-gray-900 dark:text-white mb-2">About GeoLite2-City</h4>
          <p class="text-sm text-gray-600 dark:text-gray-400">
            The GeoLite2-City database provides geolocation data including country, region, city, and coordinates for IP addresses.
            This database is used by the Gateway for IP-based geolocation lookups and by the Frontend for displaying location information.
          </p>
        </div>

        <div>
          <h4 class="text-sm font-medium text-gray-900 dark:text-white mb-2">Installation Path</h4>
          <code class="block px-3 py-2 bg-gray-100 dark:bg-gray-900 rounded-lg text-sm text-gray-800 dark:text-gray-200 font-mono">
            /opt/privycs/data/geolocation/GeoLite2-City.mmdb
          </code>
        </div>

        <div>
          <h4 class="text-sm font-medium text-gray-900 dark:text-white mb-2">Data Source</h4>
          <p class="text-sm text-gray-600 dark:text-gray-400">
            Database is downloaded from
            <a href="https://github.com/P3TERX/GeoLite.mmdb/releases" target="_blank" class="text-blue-600 hover:text-blue-700 dark:text-blue-400 dark:hover:text-blue-300 underline">
              P3TERX/GeoLite.mmdb GitHub Releases
            </a>
            - a community-maintained mirror of MaxMind GeoLite2 databases.
          </p>
        </div>

        <div>
          <h4 class="text-sm font-medium text-gray-900 dark:text-white mb-2">Update Frequency</h4>
          <p class="text-sm text-gray-600 dark:text-gray-400">
            The database is typically updated weekly. Click "Check for Update" to see if a newer version is available.
          </p>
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
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import {
  GlobeAltIcon,
  ArrowPathIcon,
  InformationCircleIcon,
  MagnifyingGlassIcon,
  ArrowDownTrayIcon
} from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import { useGeolocation } from '@/composables/useGeolocation'
import { apiRequest } from '@/config/api.js'
import FlagIcon from '@/components/ui/FlagIcon.vue'

const { showToast } = useToast()
const { lookupIP: lookupIPFn } = useGeolocation()

const geolocationStatus = ref({
  installed: false,
  version: null,
  lastUpdate: null,
  fileSize: 0
})

const updateInfo = ref({
  updateAvailable: false,
  latestVersion: null,
  downloadUrl: null
})

const isDeploying = ref(false)
const isCheckingUpdate = ref(false)
const isRefreshing = ref(false)
const isDownloading = ref(false)

// IP Lookup Tool state
const lookupIP = ref('')
const isLookingUp = ref(false)
const lookupResult = ref<any>(null)
const lookupError = ref('')

// Format date helper
const formatDate = (dateString: string | null) => {
  if (!dateString) return 'Never'
  const date = new Date(dateString)
  return date.toLocaleString(undefined, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  })
}

// Format file size helper
const formatFileSize = (bytes: number) => {
  if (!bytes || bytes === 0) return 'N/A'
  const mb = bytes / (1024 * 1024)
  return `${mb.toFixed(2)} MB`
}

// Load geolocation status
const loadStatus = async () => {
  try {
    const data = await apiRequest('/api/v1/admin/geolocation/status', {
      method: 'GET'
    })

    if (data.success && data.status) {
      geolocationStatus.value = {
        installed: data.status.installed || false,
        version: data.status.version || null,
        lastUpdate: data.status.last_update || null,
        fileSize: data.status.file_size || 0
      }
    }
  } catch (error) {
    console.error('Failed to load geolocation status:', error)
    showToast('Error', 'Failed to load geolocation database status', 'error', 4000)
  }
}

// Deploy geolocation database
const deployGeolocation = async () => {
  isDeploying.value = true
  try {
    const data = await apiRequest('/api/v1/admin/geolocation/deploy', {
      method: 'POST'
    })

    if (data.success) {
      showToast('Success', data.message || 'Geolocation database deployed successfully', 'success', 4000)
      await loadStatus()
    } else {
      showToast('Deployment Failed', data.message || 'Failed to deploy geolocation database', 'error', 6000)
    }
  } catch (error) {
    console.error('Failed to deploy geolocation database:', error)
    showToast('Deployment Error', 'Failed to deploy geolocation database', 'error', 6000)
  } finally {
    isDeploying.value = false
  }
}

// Check for updates
const checkForUpdates = async () => {
  isCheckingUpdate.value = true
  try {
    const data = await apiRequest('/api/v1/admin/geolocation/check-update', {
      method: 'GET'
    })

    if (data.success) {
      updateInfo.value = {
        updateAvailable: data.update_available || false,
        latestVersion: data.latest_version || null,
        downloadUrl: data.download_url || null
      }

      if (data.update_available) {
        showToast('Update Available', `New version available: ${data.latest_version}`, 'info', 6000)
      } else {
        showToast('Up to Date', 'You have the latest version', 'success', 4000)
      }
    }
  } catch (error) {
    console.error('Failed to check for updates:', error)
    showToast('Check Failed', 'Failed to check for updates', 'error', 4000)
  } finally {
    isCheckingUpdate.value = false
  }
}

// Download update
const downloadUpdate = async () => {
  isDownloading.value = true
  try {
    const data = await apiRequest('/api/v1/admin/geolocation/download-update', {
      method: 'POST'
    })

    if (data.success) {
      showToast('Success', data.message || 'Database updated successfully', 'success', 4000)
      updateInfo.value.updateAvailable = false
      await loadStatus()
    } else {
      showToast('Download Failed', data.message || 'Failed to download update', 'error', 6000)
    }
  } catch (error) {
    console.error('Failed to download update:', error)
    showToast('Download Error', 'Failed to download database update', 'error', 6000)
  } finally {
    isDownloading.value = false
  }
}

// Refresh status
const refreshStatus = async () => {
  isRefreshing.value = true
  await loadStatus()
  isRefreshing.value = false
}

// IP Lookup Tool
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

onMounted(() => {
  loadStatus()
})
</script>

<template>
  <!-- Geolocation Database Management -->
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
    <!-- Header -->
    <div class="mb-6">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-2xl font-bold text-gray-900 dark:text-white">Geolocation Tools</h2>
          <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
            Manage GeoLite2 databases for IP geolocation and ISP identification
          </p>
        </div>

        <!-- Action Buttons -->
        <div class="flex space-x-3">
          <button
            @click="refreshStatus"
            :disabled="isRefreshing"
            class="inline-flex items-center px-4 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm text-sm font-medium text-gray-700 dark:text-gray-200 bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600 disabled:opacity-50"
          >
            <ArrowPathIcon :class="['h-5 w-5 mr-2', isRefreshing && 'animate-spin']" />
            Refresh
          </button>

          <button
            v-if="!geolocationStatus.installed"
            @click="deployGeolocation"
            :disabled="isDeploying"
            class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-info-600 hover:bg-info-700 disabled:opacity-50"
          >
            <ArrowPathIcon :class="['h-5 w-5 mr-2', isDeploying && 'animate-spin']" />
            {{ isDeploying ? 'Deploying...' : 'Deploy Database' }}
          </button>

          <template v-else>
            <button
              @click="checkForUpdates"
              :disabled="isCheckingUpdate"
              class="inline-flex items-center px-4 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm text-sm font-medium text-gray-700 dark:text-gray-200 bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600 disabled:opacity-50"
            >
              <ArrowPathIcon :class="['h-5 w-5 mr-2', isCheckingUpdate && 'animate-spin']" />
              Check for Updates
            </button>

            <button
              v-if="updateInfo.updateAvailable"
              @click="downloadUpdate"
              :disabled="isDownloading"
              class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-warning-600 hover:bg-warning-700 disabled:opacity-50"
            >
              <ArrowDownTrayIcon :class="['h-5 w-5 mr-2', isDownloading && 'animate-spin']" />
              {{ isDownloading ? 'Downloading...' : 'Download Update' }}
            </button>
          </template>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="space-y-8">
      <!-- City Database Status Cards -->
      <section>
        <h3 class="text-sm font-medium text-gray-700 dark:text-gray-300 mb-3">GeoLite2-City Database</h3>
        <div class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
          <!-- City Status Card -->
          <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg">
            <div class="p-5">
              <div class="flex items-center">
                <div class="flex-shrink-0">
                  <GlobeAltIcon class="h-6 w-6 text-gray-400" />
                </div>
                <div class="ml-5 w-0 flex-1">
                  <dl>
                    <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">
                      Status
                    </dt>
                    <dd class="text-lg font-semibold" :class="geolocationStatus.installed ? 'text-success-600 dark:text-success-400' : 'text-gray-900 dark:text-white'">
                      {{ geolocationStatus.installed ? 'Installed' : 'Not Installed' }}
                    </dd>
                  </dl>
                </div>
              </div>
            </div>
          </div>

          <!-- City Version Card -->
          <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg">
            <div class="p-5">
              <div class="flex items-center">
                <div class="flex-shrink-0">
                  <InformationCircleIcon class="h-6 w-6 text-info-400" />
                </div>
                <div class="ml-5 w-0 flex-1">
                  <dl>
                    <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">
                      Version
                    </dt>
                    <dd class="text-lg font-semibold text-gray-900 dark:text-white">
                      {{ geolocationStatus.version || 'N/A' }}
                    </dd>
                  </dl>
                </div>
              </div>
            </div>
          </div>

          <!-- City Last Update Card -->
          <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg">
            <div class="p-5">
              <div class="flex items-center">
                <div class="flex-shrink-0">
                  <ArrowPathIcon class="h-6 w-6 text-secondary-400" />
                </div>
                <div class="ml-5 w-0 flex-1">
                  <dl>
                    <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">
                      Last Update
                    </dt>
                    <dd class="text-sm font-semibold text-gray-900 dark:text-white">
                      {{ formatDateShort(geolocationStatus.lastUpdate) }}
                    </dd>
                  </dl>
                </div>
              </div>
            </div>
          </div>

          <!-- City File Size Card -->
          <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg">
            <div class="p-5">
              <div class="flex items-center">
                <div class="flex-shrink-0">
                  <ArrowDownTrayIcon class="h-6 w-6 text-success-400" />
                </div>
                <div class="ml-5 w-0 flex-1">
                  <dl>
                    <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">
                      File Size
                    </dt>
                    <dd class="text-lg font-semibold text-gray-900 dark:text-white">
                      {{ formatFileSize(geolocationStatus.fileSize) }}
                    </dd>
                  </dl>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- ASN Database Status Cards -->
      <section>
        <h3 class="text-sm font-medium text-gray-700 dark:text-gray-300 mb-3">GeoLite2-ASN Database</h3>
        <div class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
          <!-- ASN Status Card -->
          <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg">
            <div class="p-5">
              <div class="flex items-center">
                <div class="flex-shrink-0">
                  <GlobeAltIcon class="h-6 w-6 text-gray-400" />
                </div>
                <div class="ml-5 w-0 flex-1">
                  <dl>
                    <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">
                      Status
                    </dt>
                    <dd class="text-lg font-semibold" :class="geolocationStatus.asn_installed ? 'text-success-600 dark:text-success-400' : 'text-gray-900 dark:text-white'">
                      {{ geolocationStatus.asn_installed ? 'Installed' : 'Not Installed' }}
                    </dd>
                  </dl>
                </div>
              </div>
            </div>
          </div>

          <!-- ASN Version Card -->
          <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg">
            <div class="p-5">
              <div class="flex items-center">
                <div class="flex-shrink-0">
                  <InformationCircleIcon class="h-6 w-6 text-info-400" />
                </div>
                <div class="ml-5 w-0 flex-1">
                  <dl>
                    <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">
                      Version
                    </dt>
                    <dd class="text-lg font-semibold text-gray-900 dark:text-white">
                      {{ geolocationStatus.asn_version || 'N/A' }}
                    </dd>
                  </dl>
                </div>
              </div>
            </div>
          </div>

          <!-- ASN Last Update Card -->
          <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg">
            <div class="p-5">
              <div class="flex items-center">
                <div class="flex-shrink-0">
                  <ArrowPathIcon class="h-6 w-6 text-secondary-400" />
                </div>
                <div class="ml-5 w-0 flex-1">
                  <dl>
                    <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">
                      Last Update
                    </dt>
                    <dd class="text-sm font-semibold text-gray-900 dark:text-white">
                      {{ formatDateShort(geolocationStatus.asn_last_update) }}
                    </dd>
                  </dl>
                </div>
              </div>
            </div>
          </div>

          <!-- ASN File Size Card -->
          <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg">
            <div class="p-5">
              <div class="flex items-center">
                <div class="flex-shrink-0">
                  <ArrowDownTrayIcon class="h-6 w-6 text-success-400" />
                </div>
                <div class="ml-5 w-0 flex-1">
                  <dl>
                    <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">
                      File Size
                    </dt>
                    <dd class="text-lg font-semibold text-gray-900 dark:text-white">
                      {{ formatFileSize(geolocationStatus.asn_file_size) }}
                    </dd>
                  </dl>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Database Info and IP Lookup in 2 Columns -->
      <section class="grid grid-cols-1 lg:grid-cols-2 gap-8">

        <!-- Database Info Card -->
        <div class="bg-white dark:bg-gray-800 shadow rounded-lg">
          <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
            <h3 class="text-lg font-medium text-gray-900 dark:text-white">
              Database Information
            </h3>
          </div>
          <div class="px-6 py-5 space-y-4">
            <div>
              <h4 class="text-sm font-medium text-gray-900 dark:text-white mb-2">About GeoLite2 Databases</h4>
              <p class="text-sm text-gray-600 dark:text-gray-400">
                <strong>GeoLite2-City:</strong> Provides geolocation data including country, region, city, and coordinates for IP addresses.
              </p>
              <p class="text-sm text-gray-600 dark:text-gray-400 mt-2">
                <strong>GeoLite2-ASN:</strong> Provides Autonomous System Number (ASN) and ISP/Organization information for IP addresses.
              </p>
            </div>

            <div>
              <h4 class="text-sm font-medium text-gray-900 dark:text-white mb-2">Installation Paths</h4>
              <code class="block px-3 py-2 bg-gray-100 dark:bg-gray-900 rounded-lg text-sm text-gray-800 dark:text-gray-200 font-mono mb-2">
                /opt/privycs/data/geolocation/GeoLite2-City.mmdb
              </code>
              <code class="block px-3 py-2 bg-gray-100 dark:bg-gray-900 rounded-lg text-sm text-gray-800 dark:text-gray-200 font-mono">
                /opt/privycs/data/geolocation/GeoLite2-ASN.mmdb
              </code>
            </div>

            <div>
              <h4 class="text-sm font-medium text-gray-900 dark:text-white mb-2">Data Source</h4>
              <p class="text-sm text-gray-600 dark:text-gray-400">
                Databases are downloaded from
                <a href="https://github.com/P3TERX/GeoLite.mmdb/releases" target="_blank" class="text-info-600 hover:text-info-700 dark:text-info-400 dark:hover:text-info-300 underline">
                  P3TERX/GeoLite.mmdb GitHub Releases
                </a>
                - a community-maintained mirror of MaxMind GeoLite2 databases.
              </p>
            </div>

            <div>
              <h4 class="text-sm font-medium text-gray-900 dark:text-white mb-2">Update Frequency</h4>
              <p class="text-sm text-gray-600 dark:text-gray-400">
                The databases are typically updated weekly. Click "Check for Updates" to see if newer versions are available.
              </p>
            </div>
          </div>
        </div>

        <!-- IP Lookup Tool Card -->
        <div class="bg-white dark:bg-gray-800 shadow rounded-lg">
          <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
            <h3 class="text-lg font-medium text-gray-900 dark:text-white">
              IP Lookup Tool
            </h3>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
              Enter an IP address to look up its geolocation information
            </p>
          </div>
          <div class="px-6 py-5">
            <div class="flex gap-3">
              <input
                v-model="lookupIP"
                type="text"
                placeholder="e.g., 8.8.8.8"
                class="flex-1 rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-info-500 focus:ring-info-500"
                @keyup.enter="performLookup"
              />
              <button
                @click="performLookup"
                :disabled="isLookingUp || !lookupIP"
                class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-info-600 hover:bg-info-700 disabled:opacity-50"
              >
                <MagnifyingGlassIcon class="h-5 w-5 mr-2" />
                Lookup
              </button>
            </div>

            <!-- Lookup Result -->
            <div v-if="lookupResult" class="mt-6 bg-gray-50 dark:bg-gray-700/50 rounded-lg p-4 border border-gray-200 dark:border-gray-600">
              <div class="grid grid-cols-2 gap-4">
                <div>
                  <span class="text-sm font-medium text-gray-500 dark:text-gray-400">IP Address:</span>
                  <p class="text-base font-semibold text-gray-900 dark:text-white mt-1">{{ lookupResult.ip }}</p>
                </div>
                <div>
                  <span class="text-sm font-medium text-gray-500 dark:text-gray-400">Country:</span>
                  <div class="flex items-center space-x-2 mt-1">
                    <FlagIcon
                      :country-code="lookupResult.country_code"
                      :country-name="lookupResult.country"
                      :asn="lookupResult.asn"
                      :organization="lookupResult.organization"
                      size="lg"
                    />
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
                <div v-if="lookupResult.asn">
                  <span class="text-sm font-medium text-gray-500 dark:text-gray-400">ASN:</span>
                  <p class="text-base font-semibold text-gray-900 dark:text-white mt-1">{{ lookupResult.asn }}</p>
                </div>
                <div v-if="lookupResult.organization">
                  <span class="text-sm font-medium text-gray-500 dark:text-gray-400">Organization:</span>
                  <p class="text-base font-semibold text-gray-900 dark:text-white mt-1">{{ lookupResult.organization }}</p>
                </div>
              </div>
            </div>

            <div v-if="lookupError" class="mt-4 bg-error-50 dark:bg-error-900/20 border border-error-200 dark:border-error-800 rounded-lg p-4">
              <p class="text-sm text-error-800 dark:text-error-200">{{ lookupError }}</p>
            </div>
          </div>
        </div>
      </section>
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
  fileSize: 0,
  asn_installed: false,
  asn_version: null,
  asn_last_update: null,
  asn_file_size: 0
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

// Format short date helper (for cards)
const formatDateShort = (dateString: string | null) => {
  if (!dateString) return 'Never'
  const date = new Date(dateString)
  return date.toLocaleDateString(undefined, {
    month: 'short',
    day: 'numeric'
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
        fileSize: data.status.file_size || 0,
        asn_installed: data.status.asn_installed || false,
        asn_version: data.status.asn_version || null,
        asn_last_update: data.status.asn_last_update || null,
        asn_file_size: data.status.asn_file_size || 0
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

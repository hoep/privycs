<template>
  <!-- Geolocation Database Management -->
  <div class="set-pane">
    <!-- Header -->
    <div class="pane-h">
      <div class="l">
        <span class="pk">[ OPERATIONS ]</span>
        <h2>Geolocation Tools</h2>
        <p>Manage GeoLite2 databases for IP geolocation and ISP identification</p>
      </div>

      <!-- Action Buttons -->
      <div class="btnbar" style="margin:0">
        <button
          @click="refreshStatus"
          :disabled="isRefreshing"
          class="btn btn-ghost btn-sm"
        >
          <ArrowPathIcon :class="['h-4 w-4', isRefreshing && 'animate-spin']" />
          Refresh
        </button>

        <button
          v-if="!geolocationStatus.installed"
          @click="deployGeolocation"
          :disabled="isDeploying"
          class="btn btn-primary btn-sm"
        >
          <ArrowPathIcon :class="['h-4 w-4', isDeploying && 'animate-spin']" />
          {{ isDeploying ? 'Deploying...' : 'Deploy Database' }}
        </button>

        <template v-else>
          <button
            @click="checkForUpdates"
            :disabled="isCheckingUpdate"
            class="btn btn-ghost btn-sm"
          >
            <ArrowPathIcon :class="['h-4 w-4', isCheckingUpdate && 'animate-spin']" />
            Check for Updates
          </button>

          <button
            v-if="updateInfo.updateAvailable"
            @click="downloadUpdate"
            :disabled="isDownloading"
            class="btn btn-primary btn-sm"
          >
            <ArrowDownTrayIcon :class="['h-4 w-4', isDownloading && 'animate-spin']" />
            {{ isDownloading ? 'Downloading...' : 'Download Update' }}
          </button>
        </template>
      </div>
    </div>

    <!-- Main Content -->
    <div class="space-y-6">
      <!-- City Database Status Cards -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><GlobeAltIcon class="h-4 w-4" /></span>
          <b>GeoLite2-City Database</b>
          <span class="sub">Country, region, city and coordinates for IP addresses</span>
          <span :class="['st', geolocationStatus.installed ? 'active' : 'warn']" style="margin-left:auto">
            {{ geolocationStatus.installed ? 'Installed' : 'Not Installed' }}
          </span>
        </div>
        <div class="scard-b">
          <div class="stiles">
            <div class="stile">
              <div class="l">Status</div>
              <div :class="['v', 'sm', geolocationStatus.installed ? 'teal' : 'warn']">
                {{ geolocationStatus.installed ? 'Installed' : 'Not Installed' }}
              </div>
              <div class="d">Database presence</div>
            </div>
            <div class="stile">
              <div class="l">Version</div>
              <div class="v sm">{{ geolocationStatus.version || 'N/A' }}</div>
              <div class="d">Current build</div>
            </div>
            <div class="stile">
              <div class="l">Last Update</div>
              <div class="v sm">{{ formatDateShort(geolocationStatus.lastUpdate) }}</div>
              <div class="d">Most recent refresh</div>
            </div>
            <div class="stile">
              <div class="l">File Size</div>
              <div class="v sm">{{ formatFileSize(geolocationStatus.fileSize) }}</div>
              <div class="d">On-disk footprint</div>
            </div>
          </div>
        </div>
      </div>

      <!-- ASN Database Status Cards -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><GlobeAltIcon class="h-4 w-4" /></span>
          <b>GeoLite2-ASN Database</b>
          <span class="sub">Autonomous System Number and ISP/Organization data</span>
          <span :class="['st', geolocationStatus.asn_installed ? 'active' : 'warn']" style="margin-left:auto">
            {{ geolocationStatus.asn_installed ? 'Installed' : 'Not Installed' }}
          </span>
        </div>
        <div class="scard-b">
          <div class="stiles">
            <div class="stile">
              <div class="l">Status</div>
              <div :class="['v', 'sm', geolocationStatus.asn_installed ? 'teal' : 'warn']">
                {{ geolocationStatus.asn_installed ? 'Installed' : 'Not Installed' }}
              </div>
              <div class="d">Database presence</div>
            </div>
            <div class="stile">
              <div class="l">Version</div>
              <div class="v sm">{{ geolocationStatus.asn_version || 'N/A' }}</div>
              <div class="d">Current build</div>
            </div>
            <div class="stile">
              <div class="l">Last Update</div>
              <div class="v sm">{{ formatDateShort(geolocationStatus.asn_last_update) }}</div>
              <div class="d">Most recent refresh</div>
            </div>
            <div class="stile">
              <div class="l">File Size</div>
              <div class="v sm">{{ formatFileSize(geolocationStatus.asn_file_size) }}</div>
              <div class="d">On-disk footprint</div>
            </div>
          </div>
        </div>
      </div>

      <!-- Database Info and IP Lookup in 2 Columns -->
      <div class="sgrid2">

        <!-- Database Info Card -->
        <div class="scard">
          <div class="scard-h">
            <span class="ci"><InformationCircleIcon class="h-4 w-4" /></span>
            <b>Database Information</b>
            <span class="sub">GeoLite2 sources, paths and update cadence</span>
          </div>
          <div class="scard-b space-y-4">
            <div>
              <div class="fl">About GeoLite2 Databases</div>
              <p class="txt" style="color:var(--fg-2)">
                <strong style="color:var(--fg)">GeoLite2-City:</strong> Provides geolocation data including country, region, city, and coordinates for IP addresses.
              </p>
              <p class="txt mt-2" style="color:var(--fg-2)">
                <strong style="color:var(--fg)">GeoLite2-ASN:</strong> Provides Autonomous System Number (ASN) and ISP/Organization information for IP addresses.
              </p>
            </div>

            <div>
              <div class="fl">Installation Paths</div>
              <div class="codebox" style="margin-bottom:8px">/opt/privycs/data/geolocation/GeoLite2-City.mmdb</div>
              <div class="codebox">/opt/privycs/data/geolocation/GeoLite2-ASN.mmdb</div>
            </div>

            <div>
              <div class="fl">Data Source</div>
              <p class="txt" style="color:var(--fg-2)">
                With a MaxMind account ID and license key the databases are downloaded from MaxMind and
                verified against the published SHA256. Without them they come from the community mirror
                <a href="https://github.com/P3TERX/GeoLite.mmdb/releases" target="_blank" rel="noopener" style="color:var(--teal)" class="underline">P3TERX/GeoLite.mmdb</a>,
                which publishes no checksums. Current source:
                <strong style="color:var(--fg)">{{ maxmind.source === 'maxmind' ? 'MaxMind' : 'community mirror' }}</strong>.
              </p>
              <div class="f2" style="margin-top:10px">
                <div>
                  <label class="fl">MaxMind Account ID</label>
                  <input v-model="maxmind.accountId" type="text" inputmode="numeric" class="inp mono" placeholder="123456" />
                </div>
                <div>
                  <label class="fl">MaxMind License Key</label>
                  <input
                    v-model="maxmind.licenseKey"
                    type="password"
                    autocomplete="new-password"
                    class="inp mono"
                    :placeholder="maxmind.licenseKeySet ? `Stored${maxmind.licenseKeyHint ? ' (' + maxmind.licenseKeyHint + ')' : ''} - leave empty to keep` : 'Enter license key'"
                  />
                </div>
              </div>
              <div class="btnbar" style="justify-content:flex-end;margin-top:10px">
                <button v-if="maxmind.licenseKeySet" type="button" class="btn btn-ghost btn-sm" :disabled="maxmind.saving" @click="saveMaxMind(true)">Remove key</button>
                <button type="button" class="btn btn-primary btn-sm" :disabled="maxmind.saving" @click="saveMaxMind(false)">
                  {{ maxmind.saving ? 'Saving...' : 'Save MaxMind Account' }}
                </button>
              </div>
            </div>

            <div>
              <div class="fl">Update Frequency</div>
              <p class="txt" style="color:var(--fg-2)">
                The gateway checks daily and updates the databases once they are a week old. A failed
                update is reported as a notification. "Check for Updates" looks right away.
              </p>
            </div>
          </div>
        </div>

        <!-- IP Lookup Tool Card -->
        <div class="scard">
          <div class="scard-h">
            <span class="ci"><MagnifyingGlassIcon class="h-4 w-4" /></span>
            <b>IP Lookup Tool</b>
            <span class="sub">Enter an IP address to look up its geolocation information</span>
          </div>
          <div class="scard-b">
            <div class="flex gap-3">
              <input
                v-model="lookupIP"
                type="text"
                placeholder="e.g., 8.8.8.8"
                class="inp mono"
                style="flex:1"
                @keyup.enter="performLookup"
              />
              <button
                @click="performLookup"
                :disabled="isLookingUp || !lookupIP"
                class="btn btn-primary btn-sm"
              >
                <MagnifyingGlassIcon class="h-4 w-4" />
                Lookup
              </button>
            </div>

            <!-- Lookup Result -->
            <div v-if="lookupResult" class="stiles" style="margin-top:18px">
              <div class="stile">
                <div class="l">IP Address</div>
                <div class="v sm">{{ lookupResult.ip }}</div>
              </div>
              <div class="stile">
                <div class="l">Country</div>
                <div class="v sm">
                  <span class="inline-flex items-center" style="gap:8px">
                    <FlagIcon
                      :country-code="lookupResult.country_code"
                      :country-name="lookupResult.country"
                      :asn="lookupResult.asn"
                      :organization="lookupResult.organization"
                      size="lg"
                    />
                    <span>{{ lookupResult.country }}</span>
                  </span>
                </div>
              </div>
              <div class="stile">
                <div class="l">City</div>
                <div class="v sm">{{ lookupResult.city || 'N/A' }}</div>
              </div>
              <div class="stile">
                <div class="l">Coordinates</div>
                <div class="v sm">
                  {{ lookupResult.latitude.toFixed(4) }}, {{ lookupResult.longitude.toFixed(4) }}
                </div>
              </div>
              <div v-if="lookupResult.asn" class="stile">
                <div class="l">ASN</div>
                <div class="v sm">{{ lookupResult.asn }}</div>
              </div>
              <div v-if="lookupResult.organization" class="stile">
                <div class="l">Organization</div>
                <div class="v sm">{{ lookupResult.organization }}</div>
              </div>
            </div>

            <div v-if="lookupError" class="st warn" style="margin-top:14px;display:block">{{ lookupError }}</div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { showDateTime, showDayMonth } from '@/utils/dateTime'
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

// MaxMind credentials; the license key is write-only (only "is stored" and
// its last characters come back).
const maxmind = ref({
  accountId: '',
  licenseKey: '',
  licenseKeySet: false,
  licenseKeyHint: '',
  source: 'mirror',
  saving: false
})

const loadMaxMind = async () => {
  try {
    const data = await apiRequest('/api/v1/admin/geolocation/maxmind')
    maxmind.value.accountId = data.account_id || ''
    maxmind.value.licenseKeySet = !!data.license_key_set
    maxmind.value.licenseKeyHint = data.license_key_hint || ''
    maxmind.value.source = data.source || 'mirror'
    maxmind.value.licenseKey = ''
  } catch (error) {
    console.error('Failed to load MaxMind settings:', error)
  }
}

const saveMaxMind = async (clearKey: boolean) => {
  maxmind.value.saving = true
  try {
    await apiRequest('/api/v1/admin/geolocation/maxmind', {
      method: 'PUT',
      data: {
        account_id: maxmind.value.accountId.trim(),
        license_key: clearKey ? '' : maxmind.value.licenseKey,
        clear_license_key: clearKey
      }
    })
    showToast(tr('Saved'), clearKey ? tr('MaxMind license key removed') : tr('MaxMind account saved'), 'success')
    await loadMaxMind()
  } catch (error: any) {
    showToast(tr('Save failed'), error?.message || tr('Could not save the MaxMind account'), 'error')
  } finally {
    maxmind.value.saving = false
  }
}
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
  if (!dateString) return tr('Never')
  const date = new Date(dateString)
  return showDateTime(date, { seconds: false })
}

// Format short date helper (for cards)
const formatDateShort = (dateString: string | null) => {
  if (!dateString) return tr('Never')
  const date = new Date(dateString)
  return showDayMonth(date)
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
    showToast(tr('Error'), tr('Failed to load geolocation database status'), 'error', 4000)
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
      showToast(tr('Success'), data.message || tr('Geolocation database deployed successfully'), 'success', 4000)
      await loadStatus()
    } else {
      showToast(tr('Deployment Failed'), data.message || tr('Failed to deploy geolocation database'), 'error', 6000)
    }
  } catch (error) {
    console.error('Failed to deploy geolocation database:', error)
    showToast(tr('Deployment Error'), tr('Failed to deploy geolocation database'), 'error', 6000)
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
        showToast(tr('Update Available'), tr('New version available: {0}', [data.latest_version]), 'info', 6000)
      } else {
        showToast(tr('Up to Date'), tr('You have the latest version'), 'success', 4000)
      }
    }
  } catch (error) {
    console.error('Failed to check for updates:', error)
    showToast(tr('Check Failed'), tr('Failed to check for updates'), 'error', 4000)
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
      showToast(tr('Success'), data.message || tr('Database updated successfully'), 'success', 4000)
      updateInfo.value.updateAvailable = false
      await loadStatus()
    } else {
      showToast(tr('Download Failed'), data.message || tr('Failed to download update'), 'error', 6000)
    }
  } catch (error) {
    console.error('Failed to download update:', error)
    showToast(tr('Download Error'), tr('Failed to download database update'), 'error', 6000)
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
      lookupError.value = tr('Could not find geolocation data for this IP address')
    }
  } catch (error) {
    lookupError.value = tr('Failed to lookup IP address. Please try again.')
    console.error('IP lookup failed:', error)
  } finally {
    isLookingUp.value = false
  }
}

onMounted(() => {
  loadMaxMind()
  loadStatus()
})
</script>

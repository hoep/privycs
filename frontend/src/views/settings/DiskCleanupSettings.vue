<template>
  <div class="bg-surface rounded-xl shadow-sm border border-border p-6">
    <div class="mb-6">
      <h2 class="text-2xl font-bold text-text">Disk Cleanup</h2>
      <p class="mt-2 text-sm text-text-secondary">
        Manage log retention, web deploy backups, and disk usage thresholds
      </p>
    </div>

    <!-- Status Messages -->
    <div v-if="message" :class="[
      'mb-6 rounded-lg px-4 py-3 text-sm',
      messageType === 'success' ? 'bg-success-50 text-success-800 dark:bg-success-900/20 dark:text-success-300' :
      messageType === 'error' ? 'bg-error-50 text-error-800 dark:bg-error-900/20 dark:text-error-300' :
      'bg-warning-50 text-warning-800 dark:bg-warning-900/20 dark:text-warning-300'
    ]">
      {{ message }}
    </div>

    <div v-if="loading" class="flex items-center justify-center py-12">
      <ArrowPathIcon class="h-8 w-8 animate-spin text-text-tertiary" />
    </div>

    <div v-else class="space-y-8">
      <!-- Disk Usage Card -->
      <section class="bg-surface shadow rounded-lg">
        <div class="px-6 py-5 border-b border-border">
          <div class="flex items-center space-x-3">
            <div class="flex-shrink-0 w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <CircleStackIcon class="h-5 w-5 text-white" />
            </div>
            <div>
              <h3 class="text-lg font-medium text-text">Disk Usage</h3>
              <p class="text-sm text-text-secondary">Current storage utilization</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-5">
          <div class="flex items-center space-x-8">
            <!-- Progress bar -->
            <div class="flex-1">
              <div class="flex items-center justify-between mb-2">
                <span class="text-sm font-medium text-text">
                  {{ disk.used_gb }} GB of {{ disk.total_gb }} GB used ({{ disk.used_percent }}%)
                </span>
                <span class="text-sm text-text-secondary">{{ disk.free_gb }} GB free</span>
              </div>
              <div class="w-full bg-surface-secondary rounded-full h-4">
                <div
                  class="h-4 rounded-full transition-all duration-300"
                  :class="diskBarColor"
                  :style="{ width: disk.used_percent + '%' }"
                ></div>
              </div>
            </div>
          </div>
          <!-- Warning if over threshold -->
          <div v-if="disk.used_percent >= config.disk_warning_percent" class="mt-4 flex items-center space-x-2 text-warning-600 dark:text-warning-400">
            <ExclamationTriangleIcon class="h-5 w-5" />
            <span class="text-sm font-medium">Disk usage exceeds the {{ config.disk_warning_percent }}% warning threshold</span>
          </div>
        </div>
      </section>

      <!-- Auto-Cleanup Settings Card -->
      <section class="bg-surface shadow rounded-lg">
        <div class="px-6 py-5 border-b border-border">
          <div class="flex items-center space-x-3">
            <div class="flex-shrink-0 w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <ClockIcon class="h-5 w-5 text-white" />
            </div>
            <div>
              <h3 class="text-lg font-medium text-text">Auto-Cleanup Schedule</h3>
              <p class="text-sm text-text-secondary">Automatic cleanup runs daily after scheduled backups</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-5 space-y-5">
          <!-- Enable toggle -->
          <div class="flex items-center justify-between">
            <div>
              <label class="block text-sm font-medium text-text">Enable Automatic Cleanup</label>
              <p class="mt-1 text-sm text-text-secondary">Run disk cleanup automatically each day</p>
            </div>
            <button @click="config.auto_enabled = !config.auto_enabled" type="button"
              :class="[config.auto_enabled ? 'bg-primary-600' : 'bg-surface-secondary', 'relative inline-flex h-6 w-11 items-center rounded-full transition-colors']">
              <span :class="[config.auto_enabled ? 'translate-x-5' : 'translate-x-0', 'inline-block h-5 w-5 transform rounded-full bg-white shadow transition-transform']" />
            </button>
          </div>

          <!-- Schedule hour -->
          <div v-if="config.auto_enabled">
            <label class="block text-sm font-medium text-text mb-2">Schedule Hour (UTC)</label>
            <Menu as="div" class="relative">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
                {{ String(config.auto_hour).padStart(2, '0') }}:00
                <ChevronDownIcon class="-mr-1 h-4 w-4 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-1 w-36 max-h-60 overflow-y-auto origin-top-left rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-for="h in 24" :key="h - 1" v-slot="{ active }">
                      <button @click="config.auto_hour = h - 1"
                        :class="[active ? 'bg-surface-hover' : '', config.auto_hour === h - 1 ? 'text-primary-600 font-medium' : 'text-text', 'block px-3 py-2 text-sm w-full text-left']">
                        {{ String(h - 1).padStart(2, '0') }}:00
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
            <p class="mt-1 text-xs text-text-tertiary">Cleanup runs at this hour if triggered separately from backups</p>
          </div>

          <!-- Last run info -->
          <div v-if="config.last_run" class="pt-3 border-t border-border">
            <div class="text-sm text-text-secondary">
              <span class="font-medium text-text">Last run:</span> {{ formatDate(config.last_run) }}
            </div>
            <div v-if="config.last_result" class="mt-1 text-sm text-text-secondary">
              <span class="font-medium text-text">Result:</span> {{ config.last_result }}
            </div>
          </div>
        </div>
      </section>

      <!-- Log Retention Card -->
      <section class="bg-surface shadow rounded-lg">
        <div class="px-6 py-5 border-b border-border">
          <div class="flex items-center space-x-3">
            <div class="flex-shrink-0 w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <DocumentTextIcon class="h-5 w-5 text-white" />
            </div>
            <div>
              <h3 class="text-lg font-medium text-text">Log Retention</h3>
              <p class="text-sm text-text-secondary">Configure how long log files are kept before cleanup</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-5 space-y-5">
          <!-- Suricata days -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">Suricata Logs</label>
            <Menu as="div" class="relative">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
                {{ config.suricata_days }} days
                <ChevronDownIcon class="-mr-1 h-4 w-4 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-1 w-36 origin-top-left rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-for="opt in [1, 2, 3, 5, 7, 14, 30]" :key="opt" v-slot="{ active }">
                      <button @click="config.suricata_days = opt"
                        :class="[active ? 'bg-surface-hover' : '', config.suricata_days === opt ? 'text-primary-600 font-medium' : 'text-text', 'block px-3 py-2 text-sm w-full text-left']">
                        {{ opt }} days
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
            <p class="mt-1 text-xs text-text-tertiary">Delete .json and .log files older than this in /var/log/suricata/</p>
          </div>

          <!-- Suricata stats max size -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">Suricata stats.log Max Size</label>
            <Menu as="div" class="relative">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
                {{ config.suricata_stats_max_mb }} MB
                <ChevronDownIcon class="-mr-1 h-4 w-4 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-1 w-36 origin-top-left rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-for="opt in [100, 250, 500, 1000, 2000, 5000]" :key="opt" v-slot="{ active }">
                      <button @click="config.suricata_stats_max_mb = opt"
                        :class="[active ? 'bg-surface-hover' : '', config.suricata_stats_max_mb === opt ? 'text-primary-600 font-medium' : 'text-text', 'block px-3 py-2 text-sm w-full text-left']">
                        {{ opt }} MB
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
            <p class="mt-1 text-xs text-text-tertiary">Truncate stats.log if it exceeds this size</p>
          </div>

          <!-- OpenVPN days -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">OpenVPN Logs</label>
            <Menu as="div" class="relative">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
                {{ config.openvpn_days }} days
                <ChevronDownIcon class="-mr-1 h-4 w-4 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-1 w-36 origin-top-left rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-for="opt in [1, 2, 3, 5, 7, 14, 30]" :key="opt" v-slot="{ active }">
                      <button @click="config.openvpn_days = opt"
                        :class="[active ? 'bg-surface-hover' : '', config.openvpn_days === opt ? 'text-primary-600 font-medium' : 'text-text', 'block px-3 py-2 text-sm w-full text-left']">
                        {{ opt }} days
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
            <p class="mt-1 text-xs text-text-tertiary">Delete .log files older than this in /var/log/openvpn/</p>
          </div>

          <!-- PostgreSQL days -->
          <div>
            <label class="block text-sm font-medium text-text mb-2">PostgreSQL Logs</label>
            <Menu as="div" class="relative">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
                {{ config.postgresql_days }} days
                <ChevronDownIcon class="-mr-1 h-4 w-4 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-1 w-36 origin-top-left rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-for="opt in [1, 2, 3, 5, 7, 14, 30]" :key="opt" v-slot="{ active }">
                      <button @click="config.postgresql_days = opt"
                        :class="[active ? 'bg-surface-hover' : '', config.postgresql_days === opt ? 'text-primary-600 font-medium' : 'text-text', 'block px-3 py-2 text-sm w-full text-left']">
                        {{ opt }} days
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
            <p class="mt-1 text-xs text-text-tertiary">Delete .log files older than this in /var/log/postgresql/</p>
          </div>
        </div>
      </section>

      <!-- Web Deploy Backups Card -->
      <section class="bg-surface shadow rounded-lg">
        <div class="px-6 py-5 border-b border-border">
          <div class="flex items-center space-x-3">
            <div class="flex-shrink-0 w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <FolderIcon class="h-5 w-5 text-white" />
            </div>
            <div>
              <h3 class="text-lg font-medium text-text">Web Deploy Backups</h3>
              <p class="text-sm text-text-secondary">Manage /var/www/privycs.backup.* directories</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-5">
          <div>
            <label class="block text-sm font-medium text-text mb-2">Backups to Keep</label>
            <Menu as="div" class="relative">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
                {{ config.web_backups_keep }} backups
                <ChevronDownIcon class="-mr-1 h-4 w-4 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-1 w-36 origin-top-left rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-for="opt in [1, 2, 3, 5, 10]" :key="opt" v-slot="{ active }">
                      <button @click="config.web_backups_keep = opt"
                        :class="[active ? 'bg-surface-hover' : '', config.web_backups_keep === opt ? 'text-primary-600 font-medium' : 'text-text', 'block px-3 py-2 text-sm w-full text-left']">
                        {{ opt }} backups
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
            <p class="mt-1 text-xs text-text-tertiary">Keep this many web deploy backups, delete older ones</p>
          </div>
        </div>
      </section>

      <!-- Disk Warning Card -->
      <section class="bg-surface shadow rounded-lg">
        <div class="px-6 py-5 border-b border-border">
          <div class="flex items-center space-x-3">
            <div class="flex-shrink-0 w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <ExclamationTriangleIcon class="h-5 w-5 text-white" />
            </div>
            <div>
              <h3 class="text-lg font-medium text-text">Disk Warning Threshold</h3>
              <p class="text-sm text-text-secondary">Alert when disk usage exceeds this percentage</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-5">
          <div>
            <label class="block text-sm font-medium text-text mb-2">Warning Threshold</label>
            <Menu as="div" class="relative">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
                {{ config.disk_warning_percent }}%
                <ChevronDownIcon class="-mr-1 h-4 w-4 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-1 w-36 origin-top-left rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-for="opt in [60, 70, 75, 80, 85, 90, 95]" :key="opt" v-slot="{ active }">
                      <button @click="config.disk_warning_percent = opt"
                        :class="[active ? 'bg-surface-hover' : '', config.disk_warning_percent === opt ? 'text-primary-600 font-medium' : 'text-text', 'block px-3 py-2 text-sm w-full text-left']">
                        {{ opt }}%
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
            <p class="mt-1 text-xs text-text-tertiary">Send a notification when disk usage reaches this level</p>
          </div>
        </div>
      </section>

      <!-- Action Buttons -->
      <div class="flex items-center justify-end space-x-4 pt-4">
        <button
          @click="runCleanupNow"
          :disabled="runningCleanup"
          class="inline-flex items-center px-4 py-2 border border-border rounded-lg shadow-sm text-sm font-medium text-text bg-surface hover:bg-surface-hover disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <TrashIcon class="h-4 w-4 mr-2" />
          <span v-if="runningCleanup">Running...</span>
          <span v-else>Run Cleanup Now</span>
        </button>
        <button
          @click="saveSettings"
          :disabled="saving"
          class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <span v-if="saving">Saving...</span>
          <span v-else>Save Settings</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { apiRequest } from '@/config/api'
import {
  CircleStackIcon,
  ClockIcon,
  DocumentTextIcon,
  FolderIcon,
  ExclamationTriangleIcon,
  TrashIcon,
  ArrowPathIcon,
  ChevronDownIcon
} from '@heroicons/vue/24/outline'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'

const loading = ref(true)
const saving = ref(false)
const runningCleanup = ref(false)
const message = ref('')
const messageType = ref('success')

const config = ref({
  suricata_days: 3,
  openvpn_days: 7,
  postgresql_days: 7,
  web_backups_keep: 3,
  suricata_stats_max_mb: 500,
  disk_warning_percent: 80,
  auto_enabled: true,
  auto_hour: 4,
  last_run: null,
  last_result: null
})

const disk = ref({
  total_gb: 0,
  used_gb: 0,
  free_gb: 0,
  used_percent: 0
})

const diskBarColor = computed(() => {
  const pct = disk.value.used_percent
  if (pct >= 90) return 'bg-error-500'
  if (pct >= config.value.disk_warning_percent) return 'bg-warning-500'
  return 'bg-primary-600'
})

function formatDate(dateStr) {
  if (!dateStr) return 'Never'
  try {
    const d = new Date(dateStr)
    return d.toLocaleString()
  } catch {
    return dateStr
  }
}

function showMessage(text, type = 'success', duration = 5000) {
  message.value = text
  messageType.value = type
  if (duration > 0) {
    setTimeout(() => { message.value = '' }, duration)
  }
}

async function loadConfig() {
  loading.value = true
  try {
    const response = await apiRequest('/api/v1/settings/disk-cleanup', { method: 'GET' })
    if (response.success) {
      config.value = { ...config.value, ...response.config }
      disk.value = { ...disk.value, ...response.disk }
    } else {
      showMessage('Failed to load disk cleanup settings', 'error')
    }
  } catch (error) {
    showMessage(error.message || 'Failed to load settings', 'error')
  } finally {
    loading.value = false
  }
}

async function saveSettings() {
  saving.value = true
  try {
    const response = await apiRequest('/api/v1/settings/disk-cleanup', {
      method: 'PUT',
      data: {
        suricata_days: config.value.suricata_days,
        openvpn_days: config.value.openvpn_days,
        postgresql_days: config.value.postgresql_days,
        web_backups_keep: config.value.web_backups_keep,
        suricata_stats_max_mb: config.value.suricata_stats_max_mb,
        disk_warning_percent: config.value.disk_warning_percent,
        auto_enabled: config.value.auto_enabled,
        auto_hour: config.value.auto_hour
      }
    })
    if (response.success) {
      showMessage('Disk cleanup settings saved successfully')
    } else {
      showMessage(response.message || 'Failed to save settings', 'error')
    }
  } catch (error) {
    showMessage(error.message || 'Failed to save settings', 'error')
  } finally {
    saving.value = false
  }
}

async function runCleanupNow() {
  runningCleanup.value = true
  try {
    const response = await apiRequest('/api/v1/settings/disk-cleanup/run-now', {
      method: 'POST'
    })
    if (response.success) {
      showMessage('Disk cleanup triggered. Refresh in a moment to see results.', 'success')
      // Reload after a short delay to pick up the updated last_run
      setTimeout(() => loadConfig(), 3000)
    } else {
      showMessage(response.message || 'Failed to trigger cleanup', 'error')
    }
  } catch (error) {
    showMessage(error.message || 'Failed to trigger cleanup', 'error')
  } finally {
    runningCleanup.value = false
  }
}

onMounted(() => {
  loadConfig()
})
</script>

<template>
  <div class="set-pane">
    <!-- Header -->
    <div class="pane-h">
      <div class="l">
        <span class="pk">[ DATA ]</span>
        <h2>Disk Cleanup</h2>
        <p>Manage log retention, web deploy backups, and disk usage thresholds</p>
      </div>
      <div class="btnbar" style="margin:0">
        <button
          @click="runCleanupNow"
          :disabled="runningCleanup || loading"
          class="btn btn-ghost btn-sm"
        >
          <TrashIcon class="h-4 w-4" />
          <span v-if="runningCleanup">Running...</span>
          <span v-else>Run Cleanup Now</span>
        </button>
        <button
          @click="saveSettings"
          :disabled="saving || loading"
          class="btn btn-primary btn-sm"
        >
          <span v-if="saving">Saving...</span>
          <span v-else>Save Settings</span>
        </button>
      </div>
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

    <div v-else class="set-list">
      <!-- Disk Usage Card -->
      <section class="scard">
        <div class="scard-h">
          <span class="ci"><CircleStackIcon /></span>
          <div>
            <b>Disk Usage</b>
            <div class="sub">Current storage utilization</div>
          </div>
          <span
            v-if="disk.used_percent >= config.disk_warning_percent"
            class="st warn"
            style="margin-left:auto"
          >Over threshold</span>
        </div>
        <div class="scard-b">
          <div class="stiles">
            <div class="stile">
              <div class="l">Used</div>
              <div class="v" :class="disk.used_percent >= 90 ? 'danger' : disk.used_percent >= config.disk_warning_percent ? 'warn' : 'teal'">{{ disk.used_percent }}%</div>
              <div class="d">{{ disk.used_gb }} GB of {{ disk.total_gb }} GB</div>
            </div>
            <div class="stile">
              <div class="l">Free</div>
              <div class="v sm">{{ disk.free_gb }} GB</div>
              <div class="d">Available space</div>
            </div>
            <div class="stile">
              <div class="l">Total</div>
              <div class="v sm">{{ disk.total_gb }} GB</div>
              <div class="d">Capacity</div>
            </div>
          </div>
          <!-- Progress bar -->
          <div class="mt-4">
            <div class="w-full bg-surface-secondary rounded-full h-4">
              <div
                class="h-4 rounded-full transition-all duration-300"
                :class="diskBarColor"
                :style="{ width: disk.used_percent + '%' }"
              ></div>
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
      <section class="scard">
        <div class="scard-h">
          <span class="ci"><ClockIcon /></span>
          <div>
            <b>Auto-Cleanup Schedule</b>
            <div class="sub">Automatic cleanup runs once a day at the scheduled hour</div>
          </div>
          <span class="st" :class="{ active: config.auto_enabled }" style="margin-left:auto">{{ config.auto_enabled ? 'Enabled' : 'Disabled' }}</span>
        </div>
        <div class="scard-b">
          <!-- Enable toggle -->
          <div class="setrow">
            <div>
              <div class="t">Enable Automatic Cleanup</div>
              <div class="d">Run disk cleanup automatically each day</div>
            </div>
            <AppSwitch v-model="config.auto_enabled" size="md" />
          </div>

          <!-- Schedule hour -->
          <div v-if="config.auto_enabled" class="mt-4">
            <label class="fl">Schedule Hour (server local time)</label>
            <AppListbox
              v-model="config.auto_hour"
              :options="hourOptions"
              placeholder="Select hour"
              button-class="inp"
            />
            <p class="fh">If the gateway is down at this hour, the cleanup runs as soon as it is back the same day</p>
          </div>

          <!-- Last run info -->
          <div v-if="config.last_run" class="mt-4 pt-3 border-t border-border">
            <div class="txt">
              <span class="font-medium text-text">Last run:</span> {{ formatDate(config.last_run) }}
            </div>
            <div v-if="config.last_result" class="mt-1 txt">
              <span class="font-medium text-text">Result:</span> {{ config.last_result }}
            </div>
          </div>
        </div>
      </section>

      <!-- Log Retention Card -->
      <section class="scard">
        <div class="scard-h">
          <span class="ci"><DocumentTextIcon /></span>
          <div>
            <b>Log Retention</b>
            <div class="sub">Configure how long log files are kept before cleanup</div>
          </div>
        </div>
        <div class="scard-b">
          <div class="sgrid2">
            <!-- Suricata days -->
            <div>
              <label class="fl">Suricata Logs</label>
              <AppListbox
                v-model="config.suricata_days"
                :options="dayOptions"
                placeholder="Select days"
                button-class="inp"
              />
              <p class="fh">Delete .json and .log files older than this in /var/log/suricata/</p>
            </div>

            <!-- Suricata stats max size -->
            <div>
              <label class="fl">Suricata stats.log Max Size</label>
              <AppListbox
                v-model="config.suricata_stats_max_mb"
                :options="statsSizeOptions"
                placeholder="Select size"
                button-class="inp"
              />
              <p class="fh">Truncate stats.log if it exceeds this size</p>
            </div>

            <!-- OpenVPN days -->
            <div>
              <label class="fl">OpenVPN Logs</label>
              <AppListbox
                v-model="config.openvpn_days"
                :options="dayOptions"
                placeholder="Select days"
                button-class="inp"
              />
              <p class="fh">Delete .log files older than this in /var/log/openvpn/</p>
            </div>

            <!-- PostgreSQL days -->
            <div>
              <label class="fl">PostgreSQL Logs</label>
              <AppListbox
                v-model="config.postgresql_days"
                :options="dayOptions"
                placeholder="Select days"
                button-class="inp"
              />
              <p class="fh">Delete .log files older than this in /var/log/postgresql/</p>
            </div>
          </div>
        </div>
      </section>

      <!-- Active Log Size Caps Card -->
      <section class="scard">
        <div class="scard-h">
          <span class="ci"><DocumentTextIcon /></span>
          <div>
            <b>Active Log Size Caps</b>
            <div class="sub">Cap the size of currently-active log files independently of age-based retention</div>
          </div>
        </div>
        <div class="scard-b">
          <div class="sgrid2">
            <!-- PostgreSQL max size -->
            <div>
              <label class="fl">PostgreSQL Log Max Size</label>
              <AppListbox
                v-model="config.postgresql_max_mb"
                :options="mbSizeOptions"
                placeholder="Select size"
                button-class="inp"
              />
              <p class="fh">Truncate the active log if it grows beyond this size (recent log tail is discarded)</p>
            </div>

            <!-- OpenVPN max size -->
            <div>
              <label class="fl">OpenVPN Log Max Size</label>
              <AppListbox
                v-model="config.openvpn_max_mb"
                :options="mbSizeOptions"
                placeholder="Select size"
                button-class="inp"
              />
              <p class="fh">Truncate the active log if it grows beyond this size (recent log tail is discarded)</p>
            </div>

            <!-- Journal max size -->
            <div>
              <label class="fl">Systemd Journal Max Size</label>
              <AppListbox
                v-model="config.journal_max_mb"
                :options="mbSizeOptions"
                placeholder="Select size"
                button-class="inp"
              />
              <p class="fh">Vacuum the systemd journal down to this size</p>
            </div>
          </div>
        </div>
      </section>

      <!-- Web Deploy Backups Card -->
      <section class="scard">
        <div class="scard-h">
          <span class="ci"><FolderIcon /></span>
          <div>
            <b>Web Deploy Backups</b>
            <div class="sub">Manage /var/www/privycs.backup.* directories</div>
          </div>
        </div>
        <div class="scard-b">
          <div>
            <label class="fl">Backups to Keep</label>
            <AppListbox
              v-model="config.web_backups_keep"
              :options="backupKeepOptions"
              placeholder="Select count"
              button-class="inp"
            />
            <p class="fh">Keep this many web deploy backups, delete older ones</p>
          </div>
        </div>
      </section>

      <!-- Disk Warning Card -->
      <section class="scard">
        <div class="scard-h">
          <span class="ci"><ExclamationTriangleIcon /></span>
          <div>
            <b>Disk Warning Threshold</b>
            <div class="sub">Alert when disk usage exceeds this percentage</div>
          </div>
        </div>
        <div class="scard-b">
          <div>
            <label class="fl">Warning Threshold</label>
            <AppListbox
              v-model="config.disk_warning_percent"
              :options="warningPercentOptions"
              placeholder="Select threshold"
              button-class="inp"
            />
            <p class="fh">Send a notification when disk usage reaches this level</p>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { showDateTime } from '@/utils/dateTime'
import { ref, computed, onMounted } from 'vue'
import { apiRequest } from '@/config/api'
import {
  CircleStackIcon,
  ClockIcon,
  DocumentTextIcon,
  FolderIcon,
  ExclamationTriangleIcon,
  TrashIcon,
  ArrowPathIcon
} from '@heroicons/vue/24/outline'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import AppListbox from '@/components/ui/AppListbox.vue'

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
  postgresql_max_mb: 200,
  openvpn_max_mb: 100,
  journal_max_mb: 200,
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

const hourOptions = Array.from({ length: 24 }, (_, h) => ({
  value: h,
  label: `${String(h).padStart(2, '0')}:00`
}))
const dayOptions = [1, 2, 3, 5, 7, 14, 30].map(d => ({ value: d, label: tr('{0} days', [d]) }))
const statsSizeOptions = [100, 250, 500, 1000, 2000, 5000].map(s => ({ value: s, label: `${s} MB` }))
const mbSizeOptions = [50, 100, 200, 300, 500, 1000].map(s => ({ value: s, label: `${s} MB` }))
const backupKeepOptions = [1, 2, 3, 5, 10].map(b => ({ value: b, label: tr('{0} backups', [b]) }))
const warningPercentOptions = [60, 70, 75, 80, 85, 90, 95].map(p => ({ value: p, label: `${p}%` }))

const diskBarColor = computed(() => {
  const pct = disk.value.used_percent
  if (pct >= 90) return 'bg-error-500'
  if (pct >= config.value.disk_warning_percent) return 'bg-warning-500'
  return 'bg-primary-600'
})

function formatDate(dateStr) {
  if (!dateStr) return tr('Never')
  try {
    const d = new Date(dateStr)
    return showDateTime(d)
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
      showMessage(tr('Failed to load disk cleanup settings'), 'error')
    }
  } catch (error) {
    showMessage(error.message || tr('Failed to load settings'), 'error')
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
        postgresql_max_mb: config.value.postgresql_max_mb,
        openvpn_max_mb: config.value.openvpn_max_mb,
        journal_max_mb: config.value.journal_max_mb,
        disk_warning_percent: config.value.disk_warning_percent,
        auto_enabled: config.value.auto_enabled,
        auto_hour: config.value.auto_hour
      }
    })
    if (response.success) {
      showMessage(tr('Disk cleanup settings saved successfully'))
    } else {
      showMessage(response.message || tr('Failed to save settings'), 'error')
    }
  } catch (error) {
    showMessage(error.message || tr('Failed to save settings'), 'error')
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
      showMessage(tr('Disk cleanup triggered. Refresh in a moment to see results.'), 'success')
      // Reload after a short delay to pick up the updated last_run
      setTimeout(() => loadConfig(), 3000)
    } else {
      showMessage(response.message || tr('Failed to trigger cleanup'), 'error')
    }
  } catch (error) {
    showMessage(error.message || tr('Failed to trigger cleanup'), 'error')
  } finally {
    runningCleanup.value = false
  }
}

onMounted(() => {
  loadConfig()
})
</script>

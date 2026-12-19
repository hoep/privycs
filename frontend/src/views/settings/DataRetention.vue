<template>
  <div class="set-pane">
    <div class="pane-h">
      <div class="l">
        <span class="pk">[ DATA ]</span>
        <h2>Data Retention Management</h2>
        <p>Configure retention policies, monitor storage, and manage data lifecycle</p>
      </div>
      <div class="btnbar" style="margin:0">
        <!-- Aggregation Toggle -->
        <div v-if="aggregationConfig" class="setrow" style="padding:6px 12px;gap:10px">
          <div class="t txt-xs">Aggregation</div>
          <AppSwitch
            :model-value="aggregationConfig.enabled"
            @update:model-value="toggleAggregation"
            :disabled="togglingAggregation"
            size="md"
          />
        </div>

        <button
          @click="refreshData"
          :disabled="loading"
          class="btn btn-ghost btn-sm"
        >
          <ArrowPathIcon class="h-5 w-5" :class="{ 'animate-spin': loading }" />
          Refresh
        </button>
        <button
          @click="showAggregateModal = true"
          class="btn btn-primary btn-sm"
        >
          <PlayIcon class="h-5 w-5" />
          Trigger Aggregation
        </button>
      </div>
    </div>

    <!-- Main Content -->
    <div class="space-y-8">
      <!-- Storage Overview - Mini Cards -->
      <div class="stiles">
        <div class="stile">
          <div class="l">CURRENT SIZE</div>
          <div class="v sm">{{ formatBytes(storageStatus?.current_size_bytes || 0) }}</div>
        </div>
        <div class="stile">
          <div class="l">TARGET SIZE</div>
          <div class="v sm">{{ formatBytes(storageStatus?.target_size_bytes || 0) }}</div>
        </div>
        <div class="stile">
          <div class="l">SAVED</div>
          <div class="v teal sm">{{ formatBytes(storageStatus?.saved_bytes || 0) }}</div>
        </div>
        <div class="stile">
          <div class="l">SAVINGS</div>
          <div class="v teal sm">{{ (storageStatus?.savings_percent || 0).toFixed(1) }}%</div>
        </div>
      </div>

      <!-- Configuration Cards in 2 Columns -->
      <section class="grid grid-cols-1 lg:grid-cols-2 gap-8">
        <!-- Active Configuration Card -->
        <div class="scard">
          <div class="scard-h">
            <span class="ci"><CircleStackIcon class="h-5 w-5" /></span>
            <div>
              <b>Active Retention Policy</b>
              <div class="sub">Current data lifecycle configuration</div>
            </div>
            <span v-if="activeConfig?.enabled" class="st active" style="margin-left:auto">Active</span>
          </div>
          <div class="scard-b">
            <div v-if="activeConfig" class="space-y-4">
              <!-- Preset Badge -->
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-3">
                  <span class="inline-flex items-center px-3 py-1 rounded-full text-sm font-medium"
                        :class="getPresetClass(activeConfig.preset)">
                    {{ getPresetLabel(activeConfig.preset) }}
                  </span>
                </div>
                <button
                  @click="showConfigModal = true"
                  class="btn btn-ghost btn-sm"
                >
                  Change Policy
                </button>
              </div>

              <!-- Retention Details -->
              <div>
                <label class="fl">Aggregated Metrics Retention</label>
                <div class="sgrid3" style="margin-top:8px">
                  <div style="border:1px solid var(--line);border-radius:10px;padding:12px;background:var(--surface-2)">
                    <div class="fh" style="margin:0">Raw Data</div>
                    <div class="bignum" style="margin-top:4px">{{ activeConfig.raw_retention_hours }}h</div>
                  </div>
                  <div style="border:1px solid var(--line);border-radius:10px;padding:12px;background:var(--surface-2)">
                    <div class="fh" style="margin:0">1-Minute</div>
                    <div class="bignum" style="margin-top:4px">{{ activeConfig.one_min_retention_days }}d</div>
                  </div>
                  <div style="border:1px solid var(--line);border-radius:10px;padding:12px;background:var(--surface-2)">
                    <div class="fh" style="margin:0">5-Minute</div>
                    <div class="bignum" style="margin-top:4px">{{ activeConfig.five_min_retention_days }}d</div>
                  </div>
                  <div style="border:1px solid var(--line);border-radius:10px;padding:12px;background:var(--surface-2)">
                    <div class="fh" style="margin:0">Hourly</div>
                    <div class="bignum" style="margin-top:4px">{{ activeConfig.hourly_retention_days }}d</div>
                  </div>
                  <div style="border:1px solid var(--line);border-radius:10px;padding:12px;background:var(--surface-2)">
                    <div class="fh" style="margin:0">Daily</div>
                    <div class="bignum" style="margin-top:4px">{{ activeConfig.daily_retention_days || 0 }}d</div>
                  </div>
                  <div style="border:1px solid var(--line);border-radius:10px;padding:12px;background:var(--surface-2)">
                    <AppTooltip text="Application logs from all agents"><div class="fh" style="margin:0">Agent Logs</div></AppTooltip>
                    <div class="bignum" style="margin-top:4px">{{ agentLogsRetentionDays }}d</div>
                  </div>
                  <div style="border:1px solid var(--line);border-radius:10px;padding:12px;background:var(--surface-2)">
                    <AppTooltip text="Suricata, CrowdSec, Health status"><div class="fh" style="margin:0">Security Events</div></AppTooltip>
                    <div class="bignum" style="margin-top:4px">{{ activeConfig.non_aggregated_retention_days || 730 }}d</div>
                  </div>
                </div>
              </div>

              <!-- Configuration Metadata -->
              <div class="fh" style="margin:0;line-height:1.6">
                <div>Updated: {{ formatDate(activeConfig.updated_at) }}</div>
                <div v-if="activeConfig.updated_by">By: {{ activeConfig.updated_by }}</div>
                <div v-if="activeConfig.change_reason">Reason: {{ activeConfig.change_reason }}</div>
              </div>
            </div>
            <div v-else class="text-center py-8">
              <ExclamationTriangleIcon class="mx-auto h-12 w-12" style="color:var(--fg-4)" />
              <p class="fh" style="margin-top:8px">No active retention policy configured</p>
              <button
                @click="showConfigModal = true"
                class="btn btn-primary btn-sm"
                style="margin-top:16px"
              >
                Configure Policy
              </button>
            </div>
          </div>
        </div>

        <!-- Recent Jobs Card -->
        <div class="scard">
          <div class="scard-h">
            <span class="ci"><ClockIcon class="h-5 w-5" /></span>
            <div>
              <b>Recent Jobs</b>
              <div class="sub">Latest cleanup and aggregation runs</div>
            </div>
          </div>
          <div class="scard-b">
            <div v-if="jobHistory?.length" class="set-list space-y-3">
              <div v-for="job in jobHistory.slice(0, 5)" :key="job.id"
                   style="border:1px solid var(--line);border-radius:10px;padding:12px;background:var(--surface-2)"
                   :style="job.is_dry_run ? 'border-color:var(--line-teal);background:rgba(0,205,171,.06)' : ''">
                <div class="flex items-center justify-between mb-2">
                  <div class="flex items-center space-x-2">
                    <span class="fh" style="margin:0">{{ job.job_type }}</span>
                    <span v-if="job.is_dry_run" class="keytag">Dry Run</span>
                  </div>
                  <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium"
                        :class="getStatusClass(job.status)">
                    {{ job.status }}
                  </span>
                </div>
                <div class="txt mb-1" style="color:var(--fg)">{{ job.job_name }}</div>
                <div class="flex items-center justify-between fh" style="margin:0">
                  <span>{{ formatDate(job.start_time) }}</span>
                  <span v-if="job.metrics?.duration_ms">{{ formatDuration(job.metrics.duration_ms) }}</span>
                </div>
                <div v-if="job.metrics?.rows_processed" class="fh" style="margin-top:4px">
                  {{ job.is_dry_run ? 'Would delete:' : 'Processed:' }} {{ job.metrics.rows_processed.toLocaleString() }} rows
                </div>
              </div>
            </div>
            <div v-else class="text-center py-8 fh" style="margin:0">
              No job history available
            </div>
          </div>
        </div>
      </section>

      <!-- Snapshot and Cleanup Cards in 2 Columns -->
      <section class="grid grid-cols-1 lg:grid-cols-2 gap-8">
        <!-- Snapshot Interval Configuration Card -->
        <div class="scard">
          <div class="scard-h">
            <span class="ci"><ClockIcon class="h-5 w-5" /></span>
            <div>
              <b>Storage Snapshot Interval</b>
              <div class="sub">Configure how often storage snapshots are recorded for monitoring</div>
            </div>
            <span v-if="snapshotConfig" :class="['st', snapshotConfig.enabled ? 'active' : '']" style="margin-left:auto">
              {{ snapshotConfig.enabled ? 'Active' : 'Inactive' }}
            </span>
          </div>
          <div class="scard-b">
            <div v-if="snapshotConfig" class="space-y-4">
              <!-- Auto-Snapshot Toggle -->
              <div class="setrow">
                <div>
                  <div class="t">Automatic Snapshots</div>
                  <div class="d">
                    {{ snapshotConfig.enabled
                      ? `Snapshots are recorded every ${snapshotConfig.interval_minutes} minutes`
                      : 'Automatic snapshot recording is currently disabled'
                    }}
                  </div>
                  <div v-if="snapshotConfig.enabled && snapshotConfig.next_snapshot_at" class="fh" style="margin:4px 0 0;color:var(--teal)">
                    Next snapshot: {{ formatDate(snapshotConfig.next_snapshot_at) }}
                  </div>
                  <div v-else-if="snapshotConfig.enabled && snapshotConfig.last_snapshot_at" class="fh" style="margin:4px 0 0">
                    Last snapshot: {{ formatDate(snapshotConfig.last_snapshot_at) }}
                  </div>
                </div>
                <AppSwitch
                  :model-value="snapshotConfig.enabled"
                  @update:model-value="toggleSnapshotEnabled"
                  :disabled="updatingSnapshot"
                  size="md"
                />
              </div>

              <!-- Current Interval Display -->
              <div class="flex items-center justify-between">
                <div>
                  <div class="fl">Current Interval</div>
                  <div class="bignum" style="margin-top:4px">
                    {{ snapshotConfig.interval_minutes }} min
                  </div>
                  <div class="fh" style="margin:4px 0 0">{{ formatIntervalDescription(snapshotConfig.interval_minutes) }}</div>
                </div>
                <button
                  @click="showSnapshotModal = true"
                  class="btn btn-primary btn-sm"
                >
                  <ClockIcon class="h-5 w-5" />
                  Change Interval
                </button>
              </div>

              <!-- Quick Presets -->
              <div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
                <button
                  v-for="preset in snapshotPresets"
                  :key="preset.minutes"
                  @click="applySnapshotPreset(preset.minutes)"
                  :disabled="snapshotConfig.interval_minutes === preset.minutes || updatingSnapshot"
                  style="border-radius:10px;padding:10px;text-align:center;transition:all .15s;cursor:pointer"
                  :style="snapshotConfig.interval_minutes === preset.minutes
                    ? 'border:1px solid var(--line-teal);background:rgba(0,205,171,.1);color:var(--teal)'
                    : 'border:1px solid var(--line);background:var(--surface-2);color:var(--fg-2)'"
                >
                  <div class="ttl">{{ preset.minutes }} min</div>
                  <div class="fh" style="margin:4px 0 0">{{ preset.label }}</div>
                </button>
              </div>

              <!-- Configuration Metadata -->
              <div class="fh" style="margin:0;line-height:1.6;padding-top:12px;border-top:1px solid var(--line)">
                <div>Last Updated: {{ formatDate(snapshotConfig.updated_at) }}</div>
                <div v-if="snapshotConfig.updated_by">By: {{ snapshotConfig.updated_by }}</div>
                <div v-if="snapshotConfig.change_reason" class="flex items-start">
                  <span class="font-medium mr-1">Reason:</span>
                  <span>{{ snapshotConfig.change_reason }}</span>
                </div>
              </div>
            </div>
            <div v-else class="text-center py-8">
              <ClockIcon class="mx-auto h-12 w-12" style="color:var(--fg-4)" />
              <p class="fh" style="margin-top:8px">Loading snapshot configuration...</p>
            </div>
          </div>
        </div>

        <!-- Automatic Cleanup Configuration -->
        <div class="scard">
          <div class="scard-h">
            <span class="ci"><TrashIcon class="h-5 w-5" /></span>
            <div>
              <b>Automatic Cleanup</b>
              <div class="sub">Enable automated cleanup based on retention policy settings</div>
            </div>
            <AppSwitch
              :model-value="!!activeConfig?.cleanup_enabled"
              @update:model-value="toggleCleanup"
              :disabled="loading"
              size="md"
              style="margin-left:auto"
            />
          </div>

          <div class="scard-b" v-if="activeConfig">
            <div class="flex items-center space-x-2 mb-4">
              <span :class="['st', activeConfig.cleanup_enabled ? 'active' : '']">
                {{ activeConfig.cleanup_enabled ? 'Active' : 'Inactive' }}
              </span>
              <span v-if="activeConfig.cleanup_enabled" class="fh" style="margin:0">
                Running every {{ activeConfig.cleanup_interval_hours }}h
              </span>
            </div>

            <div v-if="activeConfig.cleanup_enabled" class="space-y-4">
              <!-- Dry Run Mode Toggle -->
              <div class="setrow" style="border-color:var(--line-teal);background:rgba(0,205,171,.06)">
                <div>
                  <div class="t">
                    Dry Run Mode
                    <span v-if="activeConfig.dry_run" class="keytag" style="margin-left:6px">Test Mode</span>
                  </div>
                  <div class="d">Simulate cleanup without deleting data. View results in Recent Jobs.</div>
                </div>
                <AppSwitch
                  :model-value="!!activeConfig.dry_run"
                  @update:model-value="toggleDryRun"
                  :disabled="loading"
                  size="md"
                />
              </div>

              <!-- Cleanup Interval -->
              <div>
                <label class="fl">Cleanup Interval</label>
                <div class="flex items-center justify-between" style="margin:6px 0">
                  <span class="fh" style="margin:0">Run cleanup every</span>
                  <span class="txt font-semibold" style="color:var(--fg)">{{ cleanupIntervalHours }} hours</span>
                </div>
                <AppSlider
                  v-model.number="cleanupIntervalHours"
                  @change="updateCleanupInterval"
                  :min="1"
                  :max="168"
                />
                <div class="flex justify-between fh" style="margin-top:4px">
                  <span>1h</span>
                  <span>7d (168h)</span>
                </div>
              </div>

              <!-- Next Cleanup Run -->
              <div style="border:1px solid var(--line);border-radius:10px;padding:16px;background:var(--surface-2)">
                <div class="flex items-center justify-between">
                  <div>
                    <div class="t" style="margin-bottom:2px">Next Cleanup Run</div>
                    <div class="fh" style="margin:0">{{ nextCleanupTime }}</div>
                  </div>
                  <div class="text-right">
                    <div class="bignum" style="color:var(--teal)">{{ nextCleanupCountdown }}</div>
                    <div v-if="lastCleanupTime" class="fh" style="margin:0">Last run: {{ lastCleanupTime }}</div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Storage History Section -->
      <section class="space-y-4">
        <div class="pane-h" style="border:0;padding:0;margin:0">
          <div class="l"><h2>Storage History</h2></div>
        </div>

        <!-- Storage History Mini Stats -->
        <div class="stiles">
          <div class="stile">
            <div class="l">TOTAL TABLES</div>
            <div class="v">{{ storageOverview?.total_tables || '-' }}</div>
          </div>
          <div class="stile">
            <div class="l">TIMESERIES TABLES</div>
            <div class="v">{{ storageOverview?.timeseries_tables || '-' }}</div>
          </div>
          <div class="stile">
            <div class="l">DATABASE SIZE</div>
            <div class="v sm">{{ storageOverview?.total_database_size || '-' }}</div>
          </div>
          <div class="stile">
            <div class="l">CLEANUP OPPORTUNITY</div>
            <div class="v warn sm">{{ storageOverview?.cleanup_opportunity_size || '-' }}</div>
          </div>
        </div>

        <!-- Chart -->
        <div class="scard">
          <div class="scard-b">
            <StorageHistoryChart />
          </div>
        </div>
      </section>

      <!-- Storage Breakdown by Table -->
      <section v-if="allTables.length > 0" class="space-y-4">
        <div class="pane-h" style="border:0;padding:0;margin:0">
          <div class="l"><h2>Storage Breakdown by Table</h2></div>
        </div>
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          <div
            v-for="table in allTables"
            :key="table.table_name"
            class="scard"
          >
            <!-- Card Header -->
            <div class="scard-h">
              <span class="ci"><CircleStackIcon class="h-5 w-5" /></span>
              <div style="min-width:0">
                <b style="display:block;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">{{ formatTableName(table.table_name) }}</b>
              </div>
              <span class="st active" style="margin-left:auto">{{ table.savings_percent.toFixed(1) }}% saved</span>
            </div>

            <!-- Card Body -->
            <div class="scard-b space-y-4">
              <!-- Storage Size Stats -->
              <div class="space-y-2">
                <div class="flex justify-between items-center">
                  <span class="fh" style="margin:0">Current</span>
                  <span class="txt font-bold" style="color:var(--fg)">{{ table.current_size_mb.toFixed(1) }} MB</span>
                </div>
                <div class="flex justify-between items-center">
                  <span class="fh" style="margin:0">Target</span>
                  <span class="txt font-semibold" style="color:var(--teal)">{{ table.estimated_size_mb.toFixed(1) }} MB</span>
                </div>
              </div>

              <!-- Data Retention Info -->
              <div style="padding-top:8px;border-top:1px solid var(--line)">
                <div class="space-y-1.5">
                  <div v-if="table.raw_size_mb" class="flex justify-between items-center">
                    <span class="fh" style="margin:0">Raw Data (will be deleted)</span>
                    <span class="fh" style="margin:0;color:var(--fg-2)">{{ table.raw_size_mb.toFixed(1) }} MB</span>
                  </div>
                  <div v-if="table.one_min_size_mb" class="flex justify-between items-center">
                    <span class="fh" style="margin:0">1-Min Aggregates (kept)</span>
                    <span class="fh" style="margin:0;color:var(--fg-2)">{{ table.one_min_size_mb.toFixed(1) }} MB</span>
                  </div>
                  <div v-if="table.five_min_size_mb" class="flex justify-between items-center">
                    <span class="fh" style="margin:0">5-Min Aggregates (kept)</span>
                    <span class="fh" style="margin:0;color:var(--fg-2)">{{ table.five_min_size_mb.toFixed(1) }} MB</span>
                  </div>
                  <div v-if="table.hourly_size_mb" class="flex justify-between items-center">
                    <span class="fh" style="margin:0">Hourly Aggregates (kept)</span>
                    <span class="fh" style="margin:0;color:var(--fg-2)">{{ table.hourly_size_mb.toFixed(1) }} MB</span>
                  </div>
                </div>
              </div>

              <!-- Savings Badge -->
              <div style="padding-top:8px;border-top:1px solid var(--line)">
                <div class="flex items-center justify-between">
                  <span class="fh" style="margin:0">Savings</span>
                  <span class="st active">{{ table.saved_mb.toFixed(1) }} MB</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>
    </div>

    <!-- Configuration Modal -->
    <RetentionConfigModal
      v-if="showConfigModal"
      :current-config="{ ...activeConfig, agent_logs_retention_days: agentLogsRetentionDays }"
      :presets="presets"
      @close="showConfigModal = false"
      @applied="handleConfigApplied"
    />

    <!-- Aggregation Trigger Modal -->
    <AggregationModal
      v-if="showAggregateModal"
      @close="showAggregateModal = false"
      @triggered="handleAggregationTriggered"
    />

    <!-- Snapshot Interval Modal -->
    <SnapshotIntervalModal
      v-if="showSnapshotModal"
      :current-interval="snapshotConfig?.interval_minutes || 60"
      @close="showSnapshotModal = false"
      @applied="handleSnapshotApplied"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import {
  CircleStackIcon,
  ChartBarIcon,
  ArrowTrendingDownIcon,
  SparklesIcon,
  ArrowPathIcon,
  PlayIcon,
  ExclamationTriangleIcon,
  ClockIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'
import {
  getStorageStatus,
  getActiveConfig,
  getPresets,
  getSnapshotConfig,
  updateSnapshotConfig,
  updateConfig,
  getAggregationConfig,
  updateAggregationConfig,
  getJobHistory,
  formatBytes,
  formatDuration,
  getPresetInfo,
  getRetentionPolicies
} from '../../services/dataRetentionApi'
import { useToast } from '../../composables/useToast'
import { useAuthStore } from '@/stores/auth'
import AppSlider from '@/components/ui/AppSlider.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import RetentionConfigModal from '../../components/settings/RetentionConfigModal.vue'
import AggregationModal from '../../components/settings/AggregationModal.vue'
import StorageHistoryChart from '../../components/settings/StorageHistoryChart.vue'
import SnapshotIntervalModal from '../../components/settings/SnapshotIntervalModal.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const { showToast } = useToast()
const authStore = useAuthStore()

// The gateway records the logged-in admin as updated_by on its own; the
// value sent here only keeps the page's local state honest until reload.
function currentUser() {
  return authStore.user?.email || ''
}
const loading = ref(false)
const storageStatus = ref(null)
const activeConfig = ref(null)
const presets = ref([])
const jobHistory = ref([])
const showConfigModal = ref(false)
const showAggregateModal = ref(false)
const showSnapshotModal = ref(false)
const snapshotConfig = ref(null)
const updatingSnapshot = ref(false)
const cleanupIntervalHours = ref(6)
const aggregationConfig = ref(null)
const togglingAggregation = ref(false)
const currentTime = ref(new Date())
const agentLogsRetentionDays = ref(30)
const storageOverview = ref(null)
let countdownTimer = null

// Snapshot interval presets
const snapshotPresets = [
  { minutes: 10, label: 'Every 10 min' },
  { minutes: 30, label: 'Every 30 min' },
  { minutes: 60, label: 'Hourly' },
  { minutes: 360, label: 'Every 6 hours' }
]

// Computed: Get all tables from storage status
const allTables = computed(() => {
  if (!storageStatus.value?.tables) return []
  return storageStatus.value.tables.sort((a, b) => {
    // Sort by savings percentage descending
    return (b.savings_percent || 0) - (a.savings_percent || 0)
  })
})

// Computed: Find last cleanup job
const lastCleanupJob = computed(() => {
  if (!jobHistory.value?.length) return null
  return jobHistory.value.find(job => job.job_type === 'cleanup')
})

// Computed: Calculate next cleanup time
const nextCleanupDate = computed(() => {
  if (!activeConfig.value?.cleanup_enabled) return null

  const intervalMs = (activeConfig.value.cleanup_interval_hours || 6) * 60 * 60 * 1000

  if (lastCleanupJob.value?.start_time) {
    return new Date(new Date(lastCleanupJob.value.start_time).getTime() + intervalMs)
  }

  // If no previous run, estimate next run from now
  return new Date(Date.now() + intervalMs)
})

// Computed: Format next cleanup time
const nextCleanupTime = computed(() => {
  if (!nextCleanupDate.value) return 'Not scheduled'

  return nextCleanupDate.value.toLocaleString(undefined, {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false
  })
})

// Computed: Countdown to next cleanup
const nextCleanupCountdown = computed(() => {
  if (!nextCleanupDate.value) return 'N/A'

  const diff = nextCleanupDate.value.getTime() - currentTime.value.getTime()

  if (diff < 0) return 'Running soon...'

  const hours = Math.floor(diff / (1000 * 60 * 60))
  const minutes = Math.floor((diff % (1000 * 60 * 60)) / (1000 * 60))

  if (hours > 24) {
    const days = Math.floor(hours / 24)
    const remainingHours = hours % 24
    return `${days}d ${remainingHours}h`
  }

  if (hours > 0) {
    return `${hours}h ${minutes}m`
  }

  return `${minutes}m`
})

// Computed: Format last cleanup time
const lastCleanupTime = computed(() => {
  if (!lastCleanupJob.value?.start_time) return null

  const date = new Date(lastCleanupJob.value.start_time)
  return date.toLocaleString(undefined, {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false
  })
})

onMounted(() => {
  refreshData()

  // Update countdown every minute
  countdownTimer = setInterval(() => {
    currentTime.value = new Date()
  }, 60000) // Update every minute
})

onUnmounted(() => {
  if (countdownTimer) {
    clearInterval(countdownTimer)
  }
})

async function refreshData() {
  loading.value = true
  try {
    const [storage, config, presetsData, snapshot, aggConfig, policies] = await Promise.all([
      getStorageStatus(),
      getActiveConfig(),
      getPresets(),
      getSnapshotConfig(),
      getAggregationConfig(),
      getRetentionPolicies().catch(() => [])
    ])

    storageStatus.value = storage
    activeConfig.value = config
    presets.value = presetsData
    snapshotConfig.value = snapshot
    aggregationConfig.value = aggConfig

    // Extract agent_logs retention from per-table policies
    const agentLogsPolicy = policies.find(p => p.table_name === 'agent_logs')
    if (agentLogsPolicy) {
      agentLogsRetentionDays.value = agentLogsPolicy.retention_days
    }

    // Build storage overview from storageStatus if available
    if (storage) {
      storageOverview.value = {
        total_tables: storage.tables?.length || 0,
        timeseries_tables: storage.tables?.filter(t => t.table_name?.includes('timeseries') || t.table_name?.includes('_1min') || t.table_name?.includes('_5min') || t.table_name?.includes('_hourly') || t.table_name?.includes('_daily')).length || 0,
        total_database_size: formatBytes(storage.current_size_bytes || 0),
        cleanup_opportunity_size: formatBytes((storage.current_size_bytes || 0) - (storage.target_size_bytes || 0))
      }
    }

    // Initialize cleanup interval from config
    if (config && config.cleanup_interval_hours) {
      cleanupIntervalHours.value = config.cleanup_interval_hours
    }

    // Load job history
    const jobs = await getJobHistory({ limit: 20 })
    jobHistory.value = jobs || []
  } catch (error) {
    console.error('Failed to refresh data retention dashboard:', error)
  } finally {
    loading.value = false
  }
}



async function applySnapshotPreset(minutes) {
  if (updatingSnapshot.value) return

  updatingSnapshot.value = true
  try {
    const result = await updateSnapshotConfig({
      interval_minutes: minutes,
      updated_by: currentUser(),
      change_reason: `Changed snapshot interval to ${minutes} minutes via quick preset`
    })

    snapshotConfig.value.interval_minutes = result.new_interval
    snapshotConfig.value.updated_at = new Date().toISOString()
    snapshotConfig.value.updated_by = currentUser()
    snapshotConfig.value.change_reason = `Changed snapshot interval to ${minutes} minutes via quick preset`

    showToast(`Snapshot interval updated to ${minutes} minutes`, 'success')
  } catch (error) {
    console.error('Failed to update snapshot interval:', error)
    showToast('Failed to update snapshot interval', 'error')
  } finally {
    updatingSnapshot.value = false
  }
}

async function toggleSnapshotEnabled(enabled) {
  if (updatingSnapshot.value) return

  updatingSnapshot.value = true
  try {
    const result = await updateSnapshotConfig({
      interval_minutes: snapshotConfig.value.interval_minutes,
      enabled: enabled,
      updated_by: currentUser(),
      change_reason: enabled ? 'Enabled automatic snapshots' : 'Disabled automatic snapshots'
    })

    snapshotConfig.value.enabled = enabled
    snapshotConfig.value.updated_at = new Date().toISOString()
    snapshotConfig.value.updated_by = currentUser()
    snapshotConfig.value.change_reason = result.change_reason || snapshotConfig.value.change_reason

    showToast(
      enabled ? 'Automatic snapshots enabled' : 'Automatic snapshots disabled',
      'success'
    )
  } catch (error) {
    console.error('Failed to toggle snapshot enabled:', error)
    showToast('Failed to update snapshot configuration', 'error')
  } finally {
    updatingSnapshot.value = false
  }
}

function formatIntervalDescription(minutes) {
  if (minutes < 60) {
    return `Snapshot recorded every ${minutes} minutes`
  } else if (minutes === 60) {
    return 'Snapshot recorded every hour'
  } else if (minutes < 1440) {
    const hours = Math.floor(minutes / 60)
    const remainingMinutes = minutes % 60
    if (remainingMinutes === 0) {
      return `Snapshot recorded every ${hours} hours`
    } else {
      return `Snapshot recorded every ${hours}h ${remainingMinutes}m`
    }
  } else {
    const days = Math.floor(minutes / 1440)
    return `Snapshot recorded every ${days} days`
  }
}

function getPresetLabel(preset) {
  return getPresetInfo(preset).label
}

function getPresetClass(preset) {
  const info = getPresetInfo(preset)
  const colorMap = {
    blue: 'bg-info-100 text-info-800 dark:bg-info-900 dark:text-info-200',
    green: 'bg-success-100 text-success-800 dark:bg-success-900 dark:text-success-200',
    yellow: 'bg-warning-100 text-warning-800 dark:bg-warning-900 dark:text-warning-200',
    purple: 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900 dark:text-secondary-200',
    gray: 'bg-surface-secondary text-text-secondary'
  }
  return colorMap[info.color] || colorMap.gray
}

function getStatusClass(status) {
  const statusMap = {
    running: 'bg-info-100 text-info-800 dark:bg-info-900 dark:text-info-200',
    succeeded: 'bg-success-100 text-success-800 dark:bg-success-900 dark:text-success-200',
    failed: 'bg-error-100 text-error-800 dark:bg-error-900 dark:text-error-200',
    cancelled: 'bg-surface-secondary text-text-secondary'
  }
  return statusMap[status] || statusMap.running
}

function formatDate(dateString) {
  if (!dateString) return 'N/A'
  const date = new Date(dateString)
  return date.toLocaleString(undefined, {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false
  })
}

function handleConfigApplied() {
  showConfigModal.value = false
  refreshData()
}

function handleAggregationTriggered() {
  showAggregateModal.value = false
  setTimeout(() => refreshData(), 1000) // Refresh after 1s to show new job
}

async function handleSnapshotApplied(result) {
  snapshotConfig.value.interval_minutes = result.new_interval
  snapshotConfig.value.updated_at = new Date().toISOString()
  snapshotConfig.value.updated_by = currentUser()
  await refreshData()
}

async function toggleCleanup() {
  if (!activeConfig.value) return

  try {
    loading.value = true
    const newValue = !activeConfig.value.cleanup_enabled

    // Only send fields expected by backend DTO
    const payload = {
      raw_retention_hours: activeConfig.value.raw_retention_hours,
      one_min_retention_days: activeConfig.value.one_min_retention_days,
      five_min_retention_days: activeConfig.value.five_min_retention_days,
      hourly_retention_days: activeConfig.value.hourly_retention_days,
      daily_retention_days: activeConfig.value.daily_retention_days,
      non_aggregated_retention_days: activeConfig.value.non_aggregated_retention_days,
      cleanup_enabled: newValue,
      cleanup_interval_hours: cleanupIntervalHours.value || 6,
      dry_run: activeConfig.value.dry_run ?? false,
      updated_by: currentUser(),
      change_reason: newValue
        ? `Automatic cleanup enabled with ${cleanupIntervalHours.value || 6}h interval`
        : 'Automatic cleanup disabled'
    }

    const response = await updateConfig(payload)
    activeConfig.value = { ...activeConfig.value, ...(response.config || response) }

    showToast(
      newValue ? 'Automatic cleanup enabled' : 'Automatic cleanup disabled',
      'success'
    )
    await refreshData()
  } catch (error) {
    console.error('Failed to toggle cleanup:', error)
    showToast('Failed to toggle cleanup', 'error')
  } finally {
    loading.value = false
  }
}

async function updateCleanupInterval() {
  if (!activeConfig.value || !activeConfig.value.cleanup_enabled) return

  try {
    loading.value = true

    // Send current retention values WITHOUT defaults - preserve preset!
    // CRITICAL: Using defaults (|| 730) causes preset to change to "custom"
    // because backend detects retention value changes
    const payload = {
      raw_retention_hours: activeConfig.value.raw_retention_hours,
      one_min_retention_days: activeConfig.value.one_min_retention_days,
      five_min_retention_days: activeConfig.value.five_min_retention_days,
      hourly_retention_days: activeConfig.value.hourly_retention_days,
      daily_retention_days: activeConfig.value.daily_retention_days,
      non_aggregated_retention_days: activeConfig.value.non_aggregated_retention_days,
      cleanup_enabled: activeConfig.value.cleanup_enabled,
      cleanup_interval_hours: cleanupIntervalHours.value,
      dry_run: activeConfig.value.dry_run,
      updated_by: currentUser(),
      change_reason: `Updated cleanup interval to ${cleanupIntervalHours.value} hours`
    }

    const response = await updateConfig(payload)
    activeConfig.value = { ...activeConfig.value, ...(response.config || response) }

    showToast(
      `Cleanup interval updated to ${cleanupIntervalHours.value} hours`,
      'success'
    )
  } catch (error) {
    console.error('Failed to update cleanup interval:', error)
    showToast('Failed to update cleanup interval', 'error')
  } finally {
    loading.value = false
  }
}

async function toggleDryRun() {
  if (!activeConfig.value) return

  // Allow toggling dry_run even when cleanup is disabled (prepare the setting)
  try {
    loading.value = true
    const newValue = !activeConfig.value.dry_run

    // Send current retention values WITHOUT defaults - preserve preset!
    // CRITICAL: Using defaults (|| 730, || false, || 6) causes preset to change to "custom"
    // because backend detects retention value changes
    const payload = {
      raw_retention_hours: activeConfig.value.raw_retention_hours,
      one_min_retention_days: activeConfig.value.one_min_retention_days,
      five_min_retention_days: activeConfig.value.five_min_retention_days,
      hourly_retention_days: activeConfig.value.hourly_retention_days,
      daily_retention_days: activeConfig.value.daily_retention_days,
      non_aggregated_retention_days: activeConfig.value.non_aggregated_retention_days,
      cleanup_enabled: activeConfig.value.cleanup_enabled,
      cleanup_interval_hours: activeConfig.value.cleanup_interval_hours,
      dry_run: newValue,
      updated_by: currentUser(),
      change_reason: newValue
        ? 'Enabled dry run mode - cleanup will simulate without deleting data'
        : 'Disabled dry run mode - cleanup will delete data normally'
    }

    const response = await updateConfig(payload)
    activeConfig.value = { ...activeConfig.value, ...(response.config || response) }

    showToast(
      newValue
        ? 'Dry run mode enabled - cleanup will simulate without deleting'
        : 'Dry run mode disabled - cleanup will delete data normally',
      newValue ? 'info' : 'success'
    )
    await refreshData()
  } catch (error) {
    console.error('Failed to toggle dry run:', error)
    showToast('Failed to toggle dry run mode', 'error')
  } finally {
    loading.value = false
  }
}

async function toggleAggregation(enabled) {
  togglingAggregation.value = true
  try {
    const config = {
      enabled: enabled,
      timeseries_1min_interval_minutes: aggregationConfig.value?.timeseries_1min_interval_minutes || 2,
      one_min_5min_interval_minutes: aggregationConfig.value?.one_min_5min_interval_minutes || 5,
      five_min_hourly_interval_minutes: aggregationConfig.value?.five_min_hourly_interval_minutes || 60
    }

    const response = await updateAggregationConfig(config)
    aggregationConfig.value = response

    showToast(
      `Aggregation ${enabled ? 'enabled' : 'disabled'} successfully`,
      'success'
    )
  } catch (error) {
    console.error('Failed to toggle aggregation:', error)
    showToast('Failed to update aggregation status', 'error')
    // Revert the toggle on error
    if (aggregationConfig.value) {
      aggregationConfig.value.enabled = !enabled
    }
  } finally {
    togglingAggregation.value = false
  }
}

// Helper function to format table names
function formatTableName(tableName) {
  if (!tableName) return ''

  // Convert snake_case to Title Case
  return tableName
    .split('_')
    .map(word => word.charAt(0).toUpperCase() + word.slice(1))
    .join(' ')
}

// Helper function to format date in short format
function formatDateShort(dateString) {
  if (!dateString) return 'N/A'
  const date = new Date(dateString)
  return date.toLocaleString(undefined, {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false
  })
}
</script>

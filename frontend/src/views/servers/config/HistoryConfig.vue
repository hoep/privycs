<template>
  <div>
    <div class="sec-head">
      <h2>Configuration Drift History</h2>
      <p>Complete audit trail of all configuration drifts including resolved items.</p>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="hc-state">
      <div class="hc-spinner"></div>
      <p>Loading drift history...</p>
    </div>

    <!-- No History State -->
    <div v-else-if="driftHistory.length === 0" class="empty2">
      <div class="ei">
        <ClockIcon class="hc-empty-icon" />
      </div>
      <h3>No Drift History</h3>
      <p>No configuration drifts have been detected yet</p>
    </div>

    <!-- Drift History -->
    <div v-else>
      <!-- Summary Stats -->
      <div class="statrow">
        <div class="statc">
          <div class="v">{{ driftHistory.length }}</div>
          <div class="k">Total Drifts</div>
        </div>
        <div class="statc">
          <div class="v teal">{{ resolvedCount }}</div>
          <div class="k">Resolved</div>
        </div>
        <div class="statc">
          <div class="v amber">{{ activeCount }}</div>
          <div class="k">Active</div>
        </div>
        <div class="statc">
          <div class="v teal">{{ autoResolvedCount }}</div>
          <div class="k">Auto-Resolved</div>
        </div>
      </div>

      <!-- Drift History Panel -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi">
            <ClockIcon class="hc-pi-icon" />
          </span>
          <div class="pt">
            <b>Drift History</b>
            <span>Complete audit trail of all configuration drifts</span>
          </div>
          <div class="ph-act">
            <div class="setrow hc-toggle">
              <AppSwitch v-model="showResolved" size="md" label="Show Resolved" />
            </div>
            <div class="setrow hc-toggle">
              <AppSwitch v-model="showActive" size="md" label="Show Active" />
            </div>
            <button class="btn btn-ghost btn-sm" @click="refreshHistory">
              <ArrowPathIcon class="hc-btn-icon" />
              Refresh
            </button>
          </div>
        </div>
        <div class="pnl-b hc-pnl-b">
          <div class="overflow-x-auto"><table class="tbl">
            <thead>
              <tr>
                <th>Status</th>
                <th>Type</th>
                <th>Resource</th>
                <th>Detected</th>
                <th>Resolved</th>
                <th>Resolution</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="drift in filteredDriftHistory" :key="drift.id">
                <!-- Status -->
                <td>
                  <span v-if="drift.resolved_at" class="pill on">Resolved</span>
                  <span v-else class="pill warn"><span class="pdot"></span> Active</span>
                </td>

                <!-- Drift Type -->
                <td>
                  <span
                    class="pill"
                    :class="driftTypeClass(drift.drift_type)"
                  >{{ drift.drift_type }}</span>
                </td>

                <!-- Resource -->
                <td class="ip">
                  <div>{{ drift.resource_type }}</div>
                  <div class="hc-respath">{{ drift.resource_path }}</div>
                </td>

                <!-- Detected At -->
                <td class="ip">{{ formatDate(drift.detected_at) }}</td>

                <!-- Resolved At -->
                <td class="ip">{{ drift.resolved_at ? formatDate(drift.resolved_at) : '-' }}</td>

                <!-- Resolution -->
                <td>
                  <span v-if="drift.resolution" :class="getResolutionClass(drift.resolution)">
                    {{ formatResolution(drift.resolution) }}
                  </span>
                  <span v-else class="hc-muted">-</span>
                </td>

                <!-- View -->
                <td>
                  <a class="hc-view" @click="viewDriftDetails(drift)">View</a>
                </td>
              </tr>
            </tbody>
          </table></div>
          <div class="tbl-tools hc-foot">
            <span class="mono hc-count">{{ filteredDriftHistory.length }} item(s)</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Drift Details Modal -->
    <div v-if="selectedDrift" class="hc-modal-overlay" @click.self="selectedDrift = null">
      <div class="cfg-scope hc-modal-panel">
        <div class="hc-modal-body">
          <!-- Modal Header -->
          <div class="hc-modal-head">
            <h3 class="hc-modal-title">
              <span class="hc-modal-kick">[ drift ]</span>
              Drift Details
            </h3>
            <button class="hc-modal-x" @click="selectedDrift = null">
              <XMarkIcon class="hc-modal-x-icon" />
            </button>
          </div>

          <!-- Drift Metadata -->
          <div class="row2 hc-meta-grid">
            <div class="fld">
              <label class="fl">Status</label>
              <span v-if="selectedDrift.resolved_at" class="pill on">Resolved</span>
              <span v-else class="pill warn"><span class="pdot"></span> Active</span>
            </div>
            <div class="fld">
              <label class="fl">Drift Type</label>
              <span class="pill" :class="driftTypeClass(selectedDrift.drift_type)">{{ selectedDrift.drift_type }}</span>
            </div>
            <div class="fld">
              <label class="fl">Resource Type</label>
              <div class="hc-meta-val">{{ selectedDrift.resource_type }}</div>
            </div>
            <div class="fld">
              <label class="fl">Resource Path</label>
              <div class="hc-meta-val mono">{{ selectedDrift.resource_path }}</div>
            </div>
            <div class="fld">
              <label class="fl">Detected At</label>
              <div class="hc-meta-val mono">{{ formatDate(selectedDrift.detected_at) }}</div>
            </div>
            <div class="fld">
              <label class="fl">Resolved At</label>
              <div class="hc-meta-val mono">{{ selectedDrift.resolved_at ? formatDate(selectedDrift.resolved_at) : '-' }}</div>
            </div>
            <div v-if="selectedDrift.resolution" class="fld hc-meta-full">
              <label class="fl">Resolution</label>
              <div class="hc-meta-val">{{ formatResolution(selectedDrift.resolution) }}</div>
            </div>
          </div>

          <!-- Expected vs Actual Values -->
          <div class="drift-b hc-drift-values">
            <!-- Expected Value -->
            <div class="drift-col">
              <div class="dl">Expected Value</div>
              <div v-if="selectedDrift.expected_value === null" class="none">
                (none - rule should not exist)
              </div>
              <pre v-else>{{ formatJSON(selectedDrift.expected_value) }}</pre>
            </div>

            <!-- Actual Value -->
            <div class="drift-col">
              <div class="dl">Actual Value</div>
              <div v-if="selectedDrift.actual_value === null" class="none">
                (none - rule does not exist)
              </div>
              <pre v-else>{{ formatJSON(selectedDrift.actual_value) }}</pre>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ClockIcon, ArrowPathIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'

const props = defineProps<{
  serverId: string
}>()

const { showToast } = useToast()

const driftHistory = ref<any[]>([])
const isLoading = ref(true)
const selectedDrift = ref<any | null>(null)
const showResolved = ref(true)
const showActive = ref(true)

// Computed statistics
const resolvedCount = computed(() => driftHistory.value.filter(d => d.resolved_at).length)
const activeCount = computed(() => driftHistory.value.filter(d => !d.resolved_at).length)
const autoResolvedCount = computed(() => driftHistory.value.filter(d => d.resolution === 'auto_resolved').length)

// Filtered drift history based on checkboxes
const filteredDriftHistory = computed(() => {
  return driftHistory.value.filter(drift => {
    if (drift.resolved_at && !showResolved.value) return false
    if (!drift.resolved_at && !showActive.value) return false
    return true
  })
})

// Load complete drift history from API
const loadDriftHistory = async () => {
  isLoading.value = true
  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.serverId}/drift?include_resolved=true`)
    // Show ALL drifts (both resolved and active)
    driftHistory.value = response.drift_items || []
  } catch (error: any) {
    console.error('Failed to load drift history:', error)
    showToast('Failed to load drift history: ' + (error.message || 'Unknown error'), 'error')
  } finally {
    isLoading.value = false
  }
}

// Refresh history
const refreshHistory = async () => {
  await loadDriftHistory()
  showToast('Drift history refreshed', 'info')
}

// View drift details
const viewDriftDetails = (drift: any) => {
  selectedDrift.value = drift
}

// Format JSON for display
const formatJSON = (value: any): string => {
  if (value === null || value === undefined) {
    return '(none)'
  }
  if (typeof value === 'string') {
    return value
  }
  return JSON.stringify(value, null, 2)
}

// Format date for display
const formatDate = (dateString: string): string => {
  if (!dateString) return 'Unknown'
  const date = new Date(dateString)
  return date.toLocaleString('de-DE', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit'
  })
}

// Format resolution type
const formatResolution = (resolution: string): string => {
  const resolutionMap: Record<string, string> = {
    'auto_resolved': 'Auto-Resolved',
    'reverted': 'Reverted to Desired',
    'accepted_update_desired': 'Accepted & Updated',
    'ignored': 'Ignored',
    'manual': 'Manual Resolution'
  }
  return resolutionMap[resolution] || resolution
}

// Get resolution badge class
const getResolutionClass = (resolution: string): string => {
  const classMap: Record<string, string> = {
    'auto_resolved': 'hc-res-teal',
    'reverted': 'hc-res-teal',
    'accepted_update_desired': 'hc-res-teal',
    'ignored': 'hc-muted',
    'manual': 'hc-res-teal'
  }
  return classMap[resolution] || 'hc-muted'
}

// Drift type pill class (removed = danger, added/other = success-tinted)
const driftTypeClass = (driftType: string): string => {
  if (driftType === 'removed') return 'hc-type-removed'
  if (driftType === 'modified') return 'hc-type-modified'
  return 'hc-type-added'
}

// Load drift history on mount
onMounted(() => {
  loadDriftHistory()
})
</script>

<style scoped>
/* Loading / empty states */
.hc-state {
  text-align: center;
  padding: 48px 0;
  color: var(--fg-3);
  font-size: 13px;
}
.hc-spinner {
  display: inline-block;
  width: 40px;
  height: 40px;
  border-radius: 50%;
  border: 3px solid var(--line);
  border-bottom-color: var(--teal);
  animation: hc-spin 0.8s linear infinite;
  margin-bottom: 14px;
}
@keyframes hc-spin {
  to { transform: rotate(360deg); }
}
.empty2 .hc-empty-icon {
  width: 28px;
  height: 28px;
}

/* Panel header / icon sizing */
.hc-pi-icon {
  width: 18px;
  height: 18px;
}
.hc-btn-icon {
  width: 15px;
  height: 15px;
  margin-right: 6px;
}

/* Inline show toggles inside the panel header */
.hc-toggle {
  padding: 0;
  border-bottom: 0;
  font-size: 12.5px;
  color: var(--fg-2);
}

/* Table body wrapper: table provides its own padding via .tbl rules */
.hc-pnl-b {
  padding: 0;
}

/* Resource secondary path line */
.hc-respath {
  color: var(--fg-4);
  font-size: 11px;
  margin-top: 2px;
}

/* Drift type pill tints (rgba only, no solid hex) */
.hc-type-added {
  color: var(--ok-fg);
  background: rgba(34, 197, 94, 0.12);
}
.hc-type-removed {
  color: var(--danger-fg);
  background: rgba(238, 66, 61, 0.14);
}
.hc-type-modified {
  color: var(--warn-fg);
  background: rgba(245, 158, 11, 0.14);
}

/* Resolution text colours */
.hc-res-teal {
  color: var(--teal);
}
.hc-muted {
  color: var(--fg-4);
}

/* View action link */
.hc-view {
  color: var(--teal);
  font-size: 12.5px;
  cursor: pointer;
}

/* Footer item count */
.hc-foot {
  border-top: 1px solid var(--line);
  border-bottom: 0;
}
.hc-count {
  font-size: 11px;
  color: var(--fg-4);
}

/* Drift details modal (kit-aligned) */
.hc-modal-overlay {
  position: fixed;
  inset: 0;
  z-index: 50;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
  background: rgba(0, 0, 0, 0.55);
}
.hc-modal-panel {
  width: 100%;
  max-width: 56rem;
  max-height: 90vh;
  overflow-y: auto;
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 16px;
  box-shadow: 0 24px 60px -20px rgba(0, 0, 0, 0.5);
}
.hc-modal-body {
  padding: 24px;
}
.hc-modal-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 20px;
}
.hc-modal-title {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 16px;
  font-weight: 700;
  letter-spacing: -0.01em;
  color: var(--fg);
  margin: 0;
}
.hc-modal-kick {
  font-family: var(--mono);
  font-size: 11px;
  font-weight: 600;
  color: var(--teal);
}
.hc-modal-x {
  border: 0;
  background: transparent;
  color: var(--fg-4);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 8px;
  padding: 4px;
}
.hc-modal-x:hover {
  color: var(--fg);
  background: rgba(255, 255, 255, 0.05);
}
.hc-modal-x-icon {
  width: 22px;
  height: 22px;
}
.hc-meta-grid {
  margin-bottom: 18px;
}
.hc-meta-full {
  grid-column: 1 / -1;
}
.hc-meta-val {
  font-size: 13px;
  color: var(--fg);
}
.hc-meta-val.mono {
  font-family: var(--mono);
  font-size: 12.5px;
  word-break: break-all;
}
</style>

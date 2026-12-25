<template>
  <div>
    <div class="sec-head">
      <h2>Drift Detection</h2>
      <p>Monitor and manage configuration drift between desired and actual state.</p>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="empty2">
      <div class="ei">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" class="animate-spin">
          <path d="M21 12a9 9 0 1 1-6.219-8.56" />
        </svg>
      </div>
      <h3>Loading drift detection status</h3>
      <p>Fetching the latest configuration drift report for this agent.</p>
    </div>

    <!-- No Drift State -->
    <div v-else-if="driftItems.length === 0" class="empty2">
      <div class="ei">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <circle cx="12" cy="12" r="9" /><path d="m8 12 3 3 5-6" />
        </svg>
      </div>
      <h3>No Configuration Drift Detected</h3>
      <p>Agent configuration is in sync with desired state. Last checked: {{ lastChecked || 'Never' }}</p>
      <button @click="refreshDriftItems" class="btn btn-ghost btn-sm">Refresh</button>
    </div>

    <!-- Drift Items Display -->
    <template v-else>
      <!-- Alert Summary -->
      <div class="note amber">
        <span class="ni">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 3l9 16H3z" /><path d="M12 10v4M12 17h.01" /></svg>
        </span>
        <div class="nb" style="display:flex;align-items:center;justify-content:space-between;width:100%;gap:12px">
          <span><b>Configuration Drift Detected.</b> {{ driftItems.length }} configuration drift item(s) detected. Review and resolve each item below.</span>
          <button @click="refreshDriftItems" class="btn btn-ghost btn-sm">Refresh</button>
        </div>
      </div>

      <!-- Drift Items List -->
      <div
        v-for="drift in driftItems"
        :key="drift.id"
        class="drift"
      >
        <div class="drift-h">
          <span class="drift-tag" :style="driftTagStyle(drift.drift_type)">{{ driftTagLabel(drift.drift_type) }}</span>
          <div>
            <div class="dt">{{ drift.resource_type }}</div>
            <div class="dpath">Resource Path: {{ drift.resource_path }} · Detected {{ formatDate(drift.detected_at) }}</div>
          </div>
          <div class="da">
            <AppTooltip text="Re-apply the saved configuration (rules other subsystems added stay)">
              <button
                @click="resolveDrift(drift.id, 'reverted')"
                :disabled="isResolving === drift.id"
                class="btn btn-ghost btn-sm"
              >
                {{ isResolving === drift.id ? 'Reverting...' : 'Revert' }}
              </button>
            </AppTooltip>
            <AppTooltip text="Accept actual value and update desired state">
              <button
                @click="resolveDrift(drift.id, 'accepted_update_desired')"
                :disabled="isResolving === drift.id"
                class="btn btn-primary btn-sm"
              >
                {{ isResolving === drift.id ? 'Accepting...' : 'Accept' }}
              </button>
            </AppTooltip>
            <AppTooltip text="Ignore this drift">
              <button
                @click="resolveDrift(drift.id, 'ignored')"
                :disabled="isResolving === drift.id"
                class="btn btn-ghost btn-sm"
              >
                {{ isResolving === drift.id ? 'Ignoring...' : 'Ignore' }}
              </button>
            </AppTooltip>
          </div>
        </div>
        <div class="drift-b">
          <div class="drift-col">
            <div class="dl">Expected Value</div>
            <div v-if="drift.expected_value === null" class="none">(none — rule should not exist)</div>
            <pre v-else>{{ formatJSON(drift.expected_value) }}</pre>
          </div>
          <div class="drift-col">
            <div class="dl">Actual Value</div>
            <div v-if="drift.actual_value === null" class="none">(none — rule does not exist)</div>
            <pre v-else>{{ formatJSON(drift.actual_value) }}</pre>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { showDateTime } from '@/utils/dateTime'
import { ref, onMounted } from 'vue'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const props = defineProps<{
  serverId: string
}>()

const { showToast } = useToast()

const driftItems = ref<any[]>([])
const isLoading = ref(true)
const isResolving = ref<number | null>(null)
const lastChecked = ref<string>('')

// Load drift items from API (only unresolved drifts)
const loadDriftItems = async () => {
  isLoading.value = true
  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.serverId}/drift`)
    // Filter to show only active (unresolved) drifts
    driftItems.value = (response.drift_items || []).filter((item: any) => !item.resolved_at)
    lastChecked.value = showDateTime(new Date())
  } catch (error: any) {
    console.error('Failed to load drift items:', error)
    showToast(tr('Failed to load drift detection data: {0}', [(error.message || tr('Unknown error'))]), 'error')
  } finally {
    isLoading.value = false
  }
}

// Refresh drift items
const refreshDriftItems = async () => {
  await loadDriftItems()
  showToast(tr('Drift detection refreshed'), 'info')
}

// Resolve drift item
const resolveDrift = async (driftId: number, resolution: string) => {
  isResolving.value = driftId
  try {
    await apiRequest(`/api/v1/admin/agent/${props.serverId}/drift/${driftId}/resolve`, {
      method: 'POST',
      data: {
        resolution,
        notes: `Resolved via UI: ${resolution}`
      }
    })

    const resolutionLabels: Record<string, string> = {
      'reverted': tr('reverted to desired state'),
      'accepted_update_desired': tr('accepted and desired state updated'),
      'ignored': 'ignored'
    }

    showToast(tr('Drift {0}', [resolutionLabels[resolution] || tr('resolved')]), 'success')

    // Reload drift items after resolution
    await loadDriftItems()
  } catch (error: any) {
    console.error('Failed to resolve drift:', error)
    showToast(tr('Failed to resolve drift: {0}', [(error.message || tr('Unknown error'))]), 'error')
  } finally {
    isResolving.value = null
  }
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

// Drift type tag label (ADDED / REMOVED / MODIFIED)
const driftTagLabel = (driftType: string): string => {
  return (driftType || 'modified').toUpperCase()
}

// Drift type tag tint (preserves added/removed/modified semantics)
const driftTagStyle = (driftType: string): string => {
  if (driftType === 'removed') {
    return 'color:var(--danger-fg);background:rgba(238,66,61,.14)'
  }
  if (driftType === 'modified') {
    return 'color:var(--warn-fg);background:rgba(245,158,11,.14)'
  }
  return ''
}

// Format date for display
const formatDate = (dateString: string): string => {
  if (!dateString) return tr('Unknown')
  const date = new Date(dateString)
  return showDateTime(date)
}

// Load drift items on mount
onMounted(() => {
  loadDriftItems()
})
</script>

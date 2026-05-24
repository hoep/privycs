<template>
  <div class="card p-6">
    <!-- Header -->
    <div class="flex items-center justify-between mb-6">
      <div>
        <h2 class="text-2xl font-bold text-text">Agent Auto-Update</h2>
        <p class="mt-1 text-sm text-text-secondary">
          Automatically push the local agent binary to connected agents when their version is older than the gateway's.
        </p>
      </div>
      <div class="flex items-center space-x-3">
        <button
          @click="loadConfig"
          :disabled="loading"
          class="inline-flex items-center px-3 py-2 border border-border rounded-lg text-sm font-medium text-text-secondary bg-surface hover:bg-surface-hover disabled:opacity-50"
        >
          <ArrowPathIcon class="h-4 w-4 mr-2" :class="{ 'animate-spin': loading }" />
          Refresh
        </button>
        <button
          @click="saveConfig"
          :disabled="saving || !hasChanges"
          class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 disabled:opacity-50"
        >
          <CheckIcon v-if="!saving" class="h-4 w-4 mr-2" />
          <ArrowPathIcon v-else class="h-4 w-4 mr-2 animate-spin" />
          {{ saving ? 'Saving...' : 'Save Changes' }}
        </button>
      </div>
    </div>

    <!-- Last rollout telemetry -->
    <div v-if="config?.last_rollout_at" class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
      <div class="bg-surface-secondary border border-border rounded-lg p-4">
        <div class="text-xs text-text-tertiary mb-1">Last rollout</div>
        <div class="text-sm font-medium text-text">{{ formatTime(config.last_rollout_at) }}</div>
        <div class="text-xs text-text-tertiary">{{ config.last_rollout_version || '-' }}</div>
      </div>
      <div class="bg-surface-secondary border border-border rounded-lg p-4">
        <div class="text-xs text-text-tertiary mb-1">Succeeded</div>
        <div class="text-2xl font-bold text-text">{{ config.last_rollout_succeeded || 0 }}</div>
      </div>
      <div class="bg-surface-secondary border border-border rounded-lg p-4">
        <div class="text-xs text-text-tertiary mb-1">Failed</div>
        <div class="text-2xl font-bold text-text">{{ config.last_rollout_failed || 0 }}</div>
      </div>
      <div class="bg-surface-secondary border border-border rounded-lg p-4">
        <div class="text-xs text-text-tertiary mb-1">Skipped</div>
        <div class="text-2xl font-bold text-text">{{ config.last_rollout_skipped || 0 }}</div>
      </div>
    </div>

    <!-- Skipped-agents detail (only if any) -->
    <div v-if="config?.last_skipped_agent_ids?.length" class="bg-surface-secondary border-l-4 border-warning-500 border-y border-r border-border rounded-lg p-4 mb-6">
      <div class="flex items-start space-x-2">
        <ExclamationTriangleIcon class="h-5 w-5 text-warning-500 flex-shrink-0 mt-0.5" />
        <div class="flex-1">
          <div class="text-sm font-medium text-text mb-2">
            Agents skipped on last rollout (pubkey drift / in-flight / no embedded pubkey)
          </div>
          <ul class="text-xs text-text-secondary space-y-1">
            <li v-for="id in config.last_skipped_agent_ids" :key="id" class="font-mono">{{ id }}</li>
          </ul>
          <p class="text-xs text-text-tertiary mt-3">
            These agents need manual intervention -- SSH in, replace
            <code class="px-1 bg-surface-tertiary rounded">/opt/privycs/bin/privycs-agent</code>
            with a fresh build, then restart the service.
          </p>
        </div>
      </div>
    </div>

    <!-- Form -->
    <div class="space-y-5">
      <!-- Enabled toggle -->
      <div class="flex items-center justify-between py-3 border-b border-border">
        <div class="flex-1">
          <span class="text-sm font-medium text-text">Enable automatic agent updates</span>
          <p class="text-xs text-text-tertiary mt-0.5">
            When ON, the gateway pushes the local agent binary to connected agents at gateway start AND immediately when you flip this toggle.
          </p>
        </div>
        <button
          @click="form.enabled = !form.enabled"
          type="button"
          :class="form.enabled ? 'bg-primary-600' : 'bg-surface-tertiary'"
          class="relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
        >
          <span
            :class="form.enabled ? 'translate-x-5' : 'translate-x-0'"
            class="pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out"
          />
        </button>
      </div>

      <!-- Advanced settings (only shown when enabled) -->
      <div v-if="form.enabled" class="space-y-5 pl-4 border-l-2 border-primary-500">
        <!-- Canary -->
        <div>
          <label class="block text-sm font-medium text-text mb-2">
            Canary agent (push first, wait for success)
          </label>
          <AppListbox
            v-model="form.canary_agent_id"
            :options="canaryOptions"
            placeholder="No canary -- push all in parallel"
            button-class="max-w-md"
          />
          <p class="text-xs text-text-tertiary mt-1">
            The canary is pushed first; the rollout halts if it fails (when "Stop on failure" is on).
          </p>
        </div>

        <div>
          <label class="block text-sm font-medium text-text mb-2">
            Canary timeout (seconds)
          </label>
          <input
            v-model.number="form.canary_timeout_seconds"
            type="number" min="10" max="600"
            class="w-32 px-3 py-2 border border-border rounded-lg text-sm bg-surface text-text focus:outline-none focus:ring-2 focus:ring-primary-500"
          />
          <p class="text-xs text-text-tertiary mt-1">
            How long to wait for the canary's <code class="px-1 bg-surface-tertiary rounded">state=installed</code> before declaring it failed. Default 90.
          </p>
        </div>

        <div>
          <label class="block text-sm font-medium text-text mb-2">
            Stagger between pushes (seconds)
          </label>
          <input
            v-model.number="form.stagger_seconds"
            type="number" min="0" max="600"
            class="w-32 px-3 py-2 border border-border rounded-lg text-sm bg-surface text-text focus:outline-none focus:ring-2 focus:ring-primary-500"
          />
          <p class="text-xs text-text-tertiary mt-1">
            Delay between successive pushes. 0 = parallel. 30 s is a sensible default (each agent downloads ~19 MB).
          </p>
        </div>

        <div>
          <label class="block text-sm font-medium text-text mb-2">
            Interview interval (seconds)
          </label>
          <input
            v-model.number="form.interval_seconds"
            type="number" min="60" max="3600" step="30"
            class="w-32 px-3 py-2 border border-border rounded-lg text-sm bg-surface text-text focus:outline-none focus:ring-2 focus:ring-primary-500"
          />
          <p class="text-xs text-text-tertiary mt-1">
            How often the gateway re-interviews every connected agent and pushes to those still behind. Catches late-connecting remote agents. Range 60..3600 (1 min .. 1 h). Default 300 (5 min).
          </p>
        </div>

        <div class="flex items-center justify-between py-3 border-t border-border">
          <div class="flex-1">
            <span class="text-sm font-medium text-text">Stop rollout on first failure</span>
            <p class="text-xs text-text-tertiary mt-0.5">
              When an agent reports <code class="px-1 bg-surface-tertiary rounded">state=failed</code>, halt remaining pushes in the rollout.
            </p>
          </div>
          <button
            @click="form.stop_on_failure = !form.stop_on_failure"
            type="button"
            :class="form.stop_on_failure ? 'bg-primary-600' : 'bg-surface-tertiary'"
            class="relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out"
          >
            <span
              :class="form.stop_on_failure ? 'translate-x-5' : 'translate-x-0'"
              class="pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out"
            />
          </button>
        </div>
      </div>

      <!-- Manual one-shot trigger -->
      <div class="pt-4 border-t border-border">
        <div class="flex items-center justify-between">
          <div>
            <span class="text-sm font-medium text-text">Trigger rollout now</span>
            <p class="text-xs text-text-tertiary mt-0.5">
              One-shot push to all eligible connected agents, independent of the toggle. Still subject to all safety skip rules.
            </p>
          </div>
          <button
            @click="triggerRollout"
            :disabled="triggering"
            class="inline-flex items-center px-4 py-2 border border-border rounded-lg text-sm font-medium text-text bg-surface hover:bg-surface-hover disabled:opacity-50"
          >
            <PlayIcon v-if="!triggering" class="h-4 w-4 mr-2" />
            <ArrowPathIcon v-else class="h-4 w-4 mr-2 animate-spin" />
            {{ triggering ? 'Triggering...' : 'Trigger Now' }}
          </button>
        </div>
      </div>

      <!-- Safety invariants (informational) -->
      <div class="bg-surface-secondary border-l-4 border-primary-500 border-y border-r border-border rounded-lg p-4 mt-4">
        <div class="flex items-start space-x-2">
          <ShieldCheckIcon class="h-5 w-5 text-primary-500 flex-shrink-0 mt-0.5" />
          <div class="flex-1">
            <h4 class="text-sm font-medium text-text mb-2">Safety invariants (not configurable)</h4>
            <ul class="text-xs text-text-secondary space-y-1 list-disc list-inside">
              <li>Agents with a different pinned signing pubkey than the gateway are always skipped (would fail signature verify).</li>
              <li>Agents already at the target version are skipped.</li>
              <li>Agents with an update already in flight are skipped to prevent duplicate concurrent pushes.</li>
              <li>Legacy agent builds without an embedded pubkey are skipped (no way to verify their signing chain).</li>
            </ul>
          </div>
        </div>
      </div>
    </div>

    <ConfirmationModal
      :is-open="triggerConfirmOpen"
      title="Trigger immediate rollout"
      message="All eligible connected agents will receive the local agent binary version. Safety skip rules (drift, same-version, in-flight) still apply."
      confirm-text="Trigger now"
      variant="info"
      @confirm="executeTriggerRollout"
      @cancel="triggerConfirmOpen = false"
    />
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import {
  ArrowPathIcon, CheckIcon, PlayIcon, ExclamationTriangleIcon, ShieldCheckIcon
} from '@heroicons/vue/24/outline'

const { showSuccess, showError } = useToast()

const loading = ref(false)
const saving = ref(false)
const triggering = ref(false)
const config = ref(null)
const connectedAgents = ref([])

const form = reactive({
  enabled: false,
  canary_agent_id: '',
  canary_timeout_seconds: 90,
  stagger_seconds: 30,
  stop_on_failure: true,
  interval_seconds: 300,
})

// v0.9.0.16: canary options for AppListbox -- includes the empty
// "no canary" sentinel so the operator can clear the selection.
const canaryOptions = computed(() => [
  { value: '', label: 'No canary -- push all in parallel (subject to stagger)' },
  ...connectedAgents.value.map(a => ({
    value: a.agent_id,
    label: `${a.agent_id} (${a.agent_version})`,
  })),
])

const hasChanges = computed(() => {
  if (!config.value) return false
  return form.enabled !== config.value.enabled
    || (form.canary_agent_id || '') !== (config.value.canary_agent_id || '')
    || form.canary_timeout_seconds !== config.value.canary_timeout_seconds
    || form.stagger_seconds !== config.value.stagger_seconds
    || form.stop_on_failure !== config.value.stop_on_failure
    || form.interval_seconds !== config.value.interval_seconds
})

async function loadConfig() {
  loading.value = true
  try {
    const data = await apiRequest('/api/v1/admin/auto-update/config')
    config.value = data
    form.enabled = data.enabled || false
    form.canary_agent_id = data.canary_agent_id || ''
    form.canary_timeout_seconds = data.canary_timeout_seconds || 90
    form.stagger_seconds = data.stagger_seconds ?? 30
    form.stop_on_failure = data.stop_on_failure !== false
    form.interval_seconds = data.interval_seconds || 300
  } catch (err) {
    showError('Failed to load auto-update config: ' + (err.message || err))
  } finally {
    loading.value = false
  }
}

async function loadConnectedAgents() {
  try {
    const data = await apiRequest('/api/v1/admin/agents/binary-update/status')
    connectedAgents.value = (data?.agents || []).map(a => ({
      agent_id: a.agent_id,
      agent_version: a.agent_version,
    }))
  } catch {
    // Non-fatal -- canary dropdown will just be empty
  }
}

async function saveConfig() {
  saving.value = true
  try {
    const data = await apiRequest('/api/v1/admin/auto-update/config', {
      method: 'PUT',
      body: JSON.stringify({ ...form }),
    })
    config.value = data
    showSuccess('Auto-update settings saved')
    if (form.enabled) {
      // Backend triggers a sweep automatically on OFF -> ON flip. Surface
      // that to the operator so they know to watch the rollout panel.
      showSuccess('Auto-update enabled -- gateway is now sweeping connected agents. Watch the panel for telemetry.')
    }
  } catch (err) {
    showError('Failed to save: ' + (err.message || err))
  } finally {
    saving.value = false
  }
}

// v0.9.0.15 Headless-UI sweep: confirm via ConfirmationModal.
const triggerConfirmOpen = ref(false)
function triggerRollout() {
  triggerConfirmOpen.value = true
}
async function executeTriggerRollout() {
  triggerConfirmOpen.value = false
  triggering.value = true
  try {
    await apiRequest('/api/v1/admin/auto-update/trigger', { method: 'POST' })
    showSuccess('Rollout triggered. Watch the gateway log for [AutoUpdate] events; refresh in ~60 s for telemetry.')
  } catch (err) {
    showError('Failed to trigger: ' + (err.message || err))
  } finally {
    triggering.value = false
  }
}

function formatTime(ts) {
  if (!ts) return '-'
  try { return new Date(ts).toLocaleString() } catch { return ts }
}

onMounted(() => {
  loadConfig()
  loadConnectedAgents()
})
</script>

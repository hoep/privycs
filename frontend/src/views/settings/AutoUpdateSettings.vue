<template>
  <div class="scard">
    <div class="scard-h">
      <span class="ci"><ArrowPathIcon class="h-5 w-5" /></span>
      <div><b>Agent Auto-Update</b><div class="sub">Automatically push the local agent binary to connected agents when their version is older than the gateway's.</div></div>
      <div class="btnbar" style="margin:0 0 0 auto">
        <button @click="loadConfig" :disabled="loading" class="btn btn-ghost btn-sm">
          <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': loading }" /> Refresh
        </button>
        <button @click="saveConfig" :disabled="saving || !hasChanges" class="btn btn-primary btn-sm">
          <CheckIcon v-if="!saving" class="h-4 w-4" />
          <ArrowPathIcon v-else class="h-4 w-4 animate-spin" />
          {{ saving ? 'Saving…' : 'Save Changes' }}
        </button>
      </div>
    </div>

    <div class="scard-b">
      <!-- Last rollout telemetry -->
      <div v-if="config?.last_rollout_at" class="stiles" style="margin-bottom:20px">
        <div class="stile">
          <div class="l">Last rollout</div>
          <div class="v xs">{{ formatTime(config.last_rollout_at) }}</div>
          <div class="d">{{ config.last_rollout_version || '-' }}</div>
        </div>
        <div class="stile">
          <div class="l">Succeeded</div>
          <div class="v teal">{{ config.last_rollout_succeeded || 0 }}</div>
        </div>
        <div class="stile">
          <div class="l">Failed</div>
          <div class="v" :class="(config.last_rollout_failed || 0) > 0 ? 'danger' : ''">{{ config.last_rollout_failed || 0 }}</div>
        </div>
        <div class="stile">
          <div class="l">Skipped</div>
          <div class="v" :class="(config.last_rollout_skipped || 0) > 0 ? 'warn' : ''">{{ config.last_rollout_skipped || 0 }}</div>
        </div>
      </div>

      <!-- Skipped-agents detail (only if any) -->
      <div v-if="config?.last_skipped_agent_ids?.length" class="rounded-lg p-4 mb-5" style="background:rgba(245,158,11,.08);border:1px solid rgba(245,158,11,.3)">
        <div class="flex items-start space-x-2">
          <ExclamationTriangleIcon class="h-5 w-5 flex-shrink-0 mt-0.5" style="color:var(--warn-fg)" />
          <div class="flex-1">
            <div class="ttl" style="margin-bottom:8px">
              Agents skipped on last rollout (pubkey drift / in-flight / no embedded pubkey)
            </div>
            <ul class="space-y-1">
              <li v-for="id in config.last_skipped_agent_ids" :key="id" class="mono txt-xs" style="color:var(--fg-2)">{{ id }}</li>
            </ul>
            <p class="fh" style="margin-top:10px">
              These agents need manual intervention -- SSH in, replace
              <code style="color:var(--fg-2)">/opt/privycs/bin/privycs-agent</code>
              with a fresh build, then restart the service.
            </p>
          </div>
        </div>
      </div>

      <!-- Enabled toggle -->
      <div class="setrow">
        <div>
          <div class="t">Enable automatic agent updates</div>
          <div class="d">When ON, the gateway pushes the local agent binary to connected agents at gateway start AND immediately when you flip this toggle.</div>
        </div>
        <AppSwitch v-model="form.enabled" size="md" />
      </div>

      <!-- Advanced settings (only shown when enabled) -->
      <div v-if="form.enabled" style="padding-left:16px;border-left:2px solid var(--line-teal);margin-top:14px">
        <div style="margin-bottom:16px">
          <label class="fl">Canary agent (push first, wait for success)</label>
          <AppListbox
            v-model="form.canary_agent_id"
            :options="canaryOptions"
            placeholder="No canary -- push all in parallel"
            button-class="max-w-md"
          />
          <p class="fh">The canary is pushed first; the rollout halts if it fails (when "Stop on failure" is on).</p>
        </div>

        <div style="margin-bottom:16px">
          <label class="fl">Canary timeout (seconds)</label>
          <NumberInput v-model="form.canary_timeout_seconds" :min="10" :max="600" class="w-32" />
          <p class="fh">How long to wait for the canary's <code style="color:var(--fg-2)">state=installed</code> before declaring it failed. Default 90.</p>
        </div>

        <div style="margin-bottom:16px">
          <label class="fl">Stagger between pushes (seconds)</label>
          <NumberInput v-model="form.stagger_seconds" :min="0" :max="600" class="w-32" />
          <p class="fh">Delay between successive pushes. 0 = parallel. 30 s is a sensible default (each agent downloads ~19 MB).</p>
        </div>

        <div style="margin-bottom:16px">
          <label class="fl">Interview interval (seconds)</label>
          <NumberInput v-model="form.interval_seconds" :min="60" :max="3600" :step="30" class="w-32" />
          <p class="fh">How often the gateway re-interviews every connected agent and pushes to those still behind. Catches late-connecting remote agents. Range 60..3600 (1 min .. 1 h). Default 300 (5 min).</p>
        </div>

        <div class="setrow">
          <div>
            <div class="t">Stop rollout on first failure</div>
            <div class="d">When an agent reports <code style="color:var(--fg-2)">state=failed</code>, halt remaining pushes in the rollout.</div>
          </div>
          <AppSwitch v-model="form.stop_on_failure" size="md" />
        </div>
      </div>

      <!-- Manual one-shot trigger -->
      <div class="setrow" style="border-top:1px solid var(--line);margin-top:14px;padding-top:16px">
        <div>
          <div class="t">Trigger rollout now</div>
          <div class="d">One-shot push to all eligible connected agents, independent of the toggle. Still subject to all safety skip rules.</div>
        </div>
        <button @click="triggerRollout" :disabled="triggering" class="btn btn-ghost btn-sm">
          <PlayIcon v-if="!triggering" class="h-4 w-4" />
          <ArrowPathIcon v-else class="h-4 w-4 animate-spin" />
          {{ triggering ? 'Triggering…' : 'Trigger Now' }}
        </button>
      </div>

      <!-- Safety invariants (informational) -->
      <div class="rounded-lg p-4" style="margin-top:16px;background:rgba(0,205,171,.06);border:1px solid var(--line-teal)">
        <div class="flex items-start space-x-2">
          <ShieldCheckIcon class="h-5 w-5 flex-shrink-0 mt-0.5" style="color:var(--teal)" />
          <div class="flex-1">
            <h4 class="ttl" style="margin-bottom:8px">Safety invariants (not configurable)</h4>
            <ul class="space-y-1 list-disc list-inside txt-xs" style="color:var(--fg-2)">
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
import { tr } from '@/i18n'
import { showDateTime } from '@/utils/dateTime'
import { ref, reactive, computed, onMounted } from 'vue'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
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
  { value: '', label: tr('No canary -- push all in parallel (subject to stagger)') },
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
    showError(tr('Failed to load auto-update config: {0}', [(err.message || err)]))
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
    showSuccess(tr('Auto-update settings saved'))
    if (form.enabled) {
      // Backend triggers a sweep automatically on OFF -> ON flip. Surface
      // that to the operator so they know to watch the rollout panel.
      showSuccess(tr('Auto-update enabled -- gateway is now sweeping connected agents. Watch the panel for telemetry.'))
    }
  } catch (err) {
    showError(tr('Failed to save: {0}', [(err.message || err)]))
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
    showSuccess(tr('Rollout triggered. Watch the gateway log for [AutoUpdate] events; refresh in ~60 s for telemetry.'))
  } catch (err) {
    showError(tr('Failed to trigger: {0}', [(err.message || err)]))
  } finally {
    triggering.value = false
  }
}

function formatTime(ts) {
  if (!ts) return '-'
  try { return showDateTime(ts) } catch { return ts }
}

onMounted(() => {
  loadConfig()
  loadConnectedAgents()
})
</script>

<template>
  <div class="set-pane">
    <div class="pane-h">
      <div class="l">
        <span class="pk">[ OPERATIONS ]</span>
        <h2>Digital Twin Autosync</h2>
        <p>
          Tune how a managed clone interface stays converged with its source. Event-driven sync is primary;
          the backstop is a periodic stale-only safety-net. Saved changes apply at once; a new backstop
          interval counts from the moment you save.
        </p>
      </div>
      <div class="btnbar" style="margin:0">
        <button
          @click="saveSettings"
          :disabled="saving"
          class="btn btn-primary btn-sm"
        >
          <CheckIcon v-if="!saving" class="h-4 w-4" />
          <ArrowPathIcon v-else class="h-4 w-4 animate-spin" />
          {{ saving ? 'Saving…' : 'Save Settings' }}
        </button>
      </div>
    </div>

    <div v-if="message" class="rounded-lg px-4 py-3 text-sm" :style="messageStyle" style="margin-bottom:20px">
      {{ message }}
    </div>

    <div v-if="envForcedOff.length" class="rounded-lg px-4 py-3 text-sm" style="background:rgba(245,158,11,.08);border:1px solid rgba(245,158,11,.3);color:var(--warn-fg);margin-bottom:20px">
      Held off by the gateway environment: {{ envForcedOff.join(', ') }}. Switching it on here has no
      effect until {{ envForcedOff.map(k => `PRIVYCS_TWIN_${k.toUpperCase()}_ENABLED`).join(' and ') }} is removed.
    </div>

    <div v-if="loading" class="flex items-center justify-center py-12">
      <ArrowPathIcon class="h-8 w-8 animate-spin" style="color:var(--fg-4)" />
    </div>

    <div v-else class="set-list">
      <!-- Event Engine -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><BoltIcon class="h-5 w-5" /></span>
          <div><b>Event Engine</b><div class="sub">Add/update changes propagate source to clone, debounced</div></div>
          <div class="st" :class="config.autosync_enabled ? 'active' : ''" style="margin-left:auto">
            {{ config.autosync_enabled ? 'ENABLED' : 'OFF' }}
          </div>
        </div>
        <div class="scard-b">
          <div class="setrow">
            <div>
              <div class="t">Enable Event Autosync</div>
              <div class="d">Master switch. Off = no source to clone event propagation.</div>
            </div>
            <AppSwitch v-model="config.autosync_enabled" size="md" />
          </div>

          <div v-if="config.autosync_enabled" style="padding-left:16px;border-left:2px solid var(--line-teal);margin-top:14px">
            <label class="fl">Debounce Window</label>
            <AppListbox
              :model-value="config.event_debounce_s"
              @update:model-value="config.event_debounce_s = $event"
              :options="debounceOptions"
              button-class="w-36"
            />
            <p class="fh">Coalesces mutation bursts (e.g. a bulk import) into one reconcile. Minimum 2 s.</p>
          </div>
        </div>
      </div>

      <!-- Backstop Worker -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><ArrowPathRoundedSquareIcon class="h-5 w-5" /></span>
          <div><b>Backstop Worker</b><div class="sub">Periodic safety-net for twins the event path missed; the only path that removes entries from a clone</div></div>
          <div class="st" :class="config.backstop_enabled ? 'active' : ''" style="margin-left:auto">
            {{ config.backstop_enabled ? 'ENABLED' : 'OFF' }}
          </div>
        </div>
        <div class="scard-b">
          <div class="setrow">
            <div>
              <div class="t">Enable Backstop</div>
              <div class="d">Re-reconciles stale autosync twins on a timer.</div>
            </div>
            <AppSwitch v-model="config.backstop_enabled" size="md" />
          </div>

          <div v-if="config.backstop_enabled" style="padding-left:16px;border-left:2px solid var(--line-teal);margin-top:14px">
            <div style="margin-bottom:16px">
              <label class="fl">Reconcile Interval</label>
              <AppListbox
                :model-value="config.backstop_interval_min"
                @update:model-value="config.backstop_interval_min = $event"
                :options="intervalOptions"
                button-class="w-36"
              />
              <p class="fh">Twins reconciled by the event engine within this window are treated as fresh and skipped. Minimum 5 min.</p>
            </div>

            <div>
              <label class="fl">Max Twins Per Tick</label>
              <AppListbox
                :model-value="config.max_per_tick"
                @update:model-value="config.max_per_tick = $event"
                :options="maxPerTickOptions"
                button-class="w-36"
              />
              <p class="fh">Bounds load: at most this many stale twins reconciled per tick.</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Delete Propagation -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><ShieldExclamationIcon class="h-5 w-5" /></span>
          <div><b>Delete Propagation</b><div class="sub">How deletions on the source reach the clone</div></div>
          <div class="st" :class="config.backstop_enabled ? 'active' : ''" style="margin-left:auto">
            {{ config.backstop_enabled ? 'ACTIVE' : 'OFF (backstop off)' }}
          </div>
        </div>
        <div class="scard-b">
          <div class="rounded-lg px-4 py-3 text-sm" style="background:rgba(245,158,11,.08);border:1px solid rgba(245,158,11,.3);color:var(--warn-fg);margin-bottom:16px">
            A peer, client or connection that exists on the clone but no longer on the source is removed from the
            clone by the backstop, once it has been missing in the number of consecutive backstop passes below.
            The event engine never deletes. The backstop skips twins the event engine synced within the interval,
            so a removal takes at least passes &times; interval
            ({{ config.delete_confirm_passes * config.backstop_interval_min }} min with these settings).
          </div>
          <div>
            <label class="fl">Delete Confirm Passes</label>
            <AppListbox
              :model-value="config.delete_confirm_passes"
              @update:model-value="config.delete_confirm_passes = $event"
              :options="deleteConfirmOptions"
              button-class="w-36"
            />
            <p class="fh">Consecutive backstop passes that must find the entry missing on the source before it is removed from the clone.</p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed, onMounted } from 'vue'
import { apiRequest } from '@/config/api'
import {
  BoltIcon,
  ArrowPathRoundedSquareIcon,
  ShieldExclamationIcon,
  ArrowPathIcon,
  CheckIcon
} from '@heroicons/vue/24/outline'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import AppListbox from '@/components/ui/AppListbox.vue'

const loading = ref(true)
const saving = ref(false)
const message = ref('')
const envForcedOff = ref([])
const messageType = ref('success')

const debounceOptions = [2, 5, 10, 15, 30, 60].map(v => ({ value: v, label: `${v} s` }))
const intervalOptions = [5, 10, 15, 30, 60].map(v => ({ value: v, label: tr('{0} min', [v]) }))
const maxPerTickOptions = [1, 5, 10, 25, 50, 100].map(v => ({ value: v, label: String(v) }))
const deleteConfirmOptions = [1, 2, 3].map(v => ({ value: v, label: String(v) }))

const messageStyle = computed(() => {
  if (messageType.value === 'success') {
    return 'background:rgba(0,205,171,.08);border:1px solid var(--line-teal);color:var(--ok-fg)'
  }
  if (messageType.value === 'error') {
    return 'background:rgba(239,68,68,.08);border:1px solid rgba(239,68,68,.3);color:var(--danger-fg)'
  }
  return 'background:rgba(245,158,11,.08);border:1px solid rgba(245,158,11,.3);color:var(--warn-fg)'
})

const config = ref({
  autosync_enabled: true,
  backstop_enabled: true,
  backstop_interval_min: 15,
  event_debounce_s: 10,
  max_per_tick: 25,
  delete_confirm_passes: 2
})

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
    const response = await apiRequest('/api/v1/interfaces/twin/settings', { method: 'GET' })
    if (response.success) {
      config.value = { ...config.value, ...response.settings }
      envForcedOff.value = response.env_forced_off || []
    } else {
      showMessage(tr('Failed to load digital twin settings'), 'error')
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
    const response = await apiRequest('/api/v1/interfaces/twin/settings', {
      method: 'PUT',
      data: {
        autosync_enabled: config.value.autosync_enabled,
        backstop_enabled: config.value.backstop_enabled,
        backstop_interval_min: config.value.backstop_interval_min,
        event_debounce_s: config.value.event_debounce_s,
        max_per_tick: config.value.max_per_tick,
        delete_confirm_passes: config.value.delete_confirm_passes
      }
    })
    if (response.success) {
      // Echo back the effective (clamped + env-applied) values so the UI
      // shows exactly what the engine and worker act on.
      config.value = { ...config.value, ...response.settings }
      envForcedOff.value = response.env_forced_off || []
      showMessage(tr('Digital twin settings saved'))
    } else {
      showMessage(response.message || tr('Failed to save settings'), 'error')
    }
  } catch (error) {
    showMessage(error.message || tr('Failed to save settings'), 'error')
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  loadConfig()
})
</script>

<template>
  <div>
    <!-- Section header -->
    <div class="sec-head">
      <h2>Logging &amp; Debug</h2>
      <p>Configure log level and remote logging for this agent.</p>
    </div>

    <!-- Agent Logging panel -->
    <div class="pnl">
      <div class="pnl-h">
        <span class="pi">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
            <path d="M4 17l6-6-6-6M12 19h8" />
          </svg>
        </span>
        <div class="pt">
          <b>Agent Logging</b>
          <span>Configure log level for agent {{ serverId }}</span>
        </div>
      </div>
      <div class="pnl-b">

        <!-- Log Level -->
        <div class="fld" style="max-width:480px">
          <label class="fl">Log Level</label>
          <AppListbox
            v-model="config.level"
            :options="logLevelOptions"
            placeholder="Select log level"
          />
        </div>

        <!-- Remote Logging -->
        <div class="setrow">
          <div class="si">
            <b>Remote Logging</b>
            <span>Stream agent logs to gateway in real-time (visible under Logs tab)</span>
          </div>
          <AppSwitch v-model="config.enableRemote" size="md" />
        </div>

        <!-- Actions -->
        <div class="btnrow">
          <span v-if="saved" class="cfg-saved-note">Applied to agent</span>
          <span v-if="saveError" class="cfg-error-note" data-test="log-config-error">{{ saveError }}</span>
          <button
            class="btn btn-primary btn-sm"
            :disabled="saving"
            @click="save"
          >
            {{ saving ? 'Applying…' : 'Apply to Agent' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed, onMounted } from 'vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import { apiRequest } from '@/config/api'

const props = defineProps({
  serverId: { type: String, required: true }
})

const config = ref({
  level: 'info',
  enableRemote: true
})
const saving = ref(false)
const saved = ref(false)
const saveError = ref('')
const loading = ref(true)

onMounted(async () => {
  try {
    const data = await apiRequest(`/api/v1/admin/agent/log-config?agent_id=${props.serverId}`)
    if (data) {
      config.value.level = data.global_level || 'info'
      config.value.enableRemote = data.enable_remote_logging !== false
    }
  } catch (e) {
    console.error('Failed to load log config:', e)
  } finally {
    loading.value = false
  }
})

const logLevels = [
  { value: 'debug', label: tr('Debug'), desc: tr('All messages including verbose diagnostics'), dot: 'bg-text-tertiary' },
  { value: 'info', label: tr('Info'), desc: tr('Normal operations and status changes'), dot: 'bg-info-500' },
  { value: 'warning', label: tr('Warning'), desc: tr('Potential issues that need attention'), dot: 'bg-warning-500' },
  { value: 'error', label: tr('Error'), desc: tr('Failures and critical errors only'), dot: 'bg-error-500' },
]

const logLevelOptions = computed(() =>
  logLevels.map(l => ({ value: l.value, label: l.label }))
)

const selectedLevelLabel = computed(() => {
  const opt = logLevels.find(l => l.value === config.value.level)
  return opt ? opt.label : tr('Debug')
})

const levelDotClass = computed(() => {
  const opt = logLevels.find(l => l.value === config.value.level)
  return opt ? opt.dot : 'bg-info-500'
})

async function save() {
  saving.value = true
  saved.value = false
  saveError.value = ''
  try {
    await apiRequest('/api/v1/admin/agent/log-config', {
      method: 'POST',
      body: JSON.stringify({
        agent_id: props.serverId,
        global_level: config.value.level,
        enable_remote_logging: config.value.enableRemote
      })
    })
    saved.value = true
    setTimeout(() => { saved.value = false }, 3000)
  } catch (e) {
    console.error('Failed to apply log config:', e)
    // Show why (site offline, save failed) instead of failing silently.
    saveError.value = String(e?.message || tr('Failed to apply log configuration')).replace(/^HTTP \d+:\s*/, '')
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.cfg-saved-note {
  align-self: center;
  font-size: 12px;
  color: var(--teal);
}
.cfg-error-note {
  align-self: center;
  font-size: 12px;
  color: var(--danger-fg);
}
</style>

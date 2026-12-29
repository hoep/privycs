<template>
  <div class="set-pane">
    <!-- Header -->
    <div class="pane-h">
      <div class="l">
        <span class="pk">[ DATA ]</span>
        <h2>Gateway Log Rotation</h2>
        <p>Configure automatic rotation for the gateway log file</p>
      </div>
      <div class="btnbar" style="margin:0">
        <button @click="loadConfig" :disabled="loading" class="btn btn-ghost btn-sm">
          <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': loading }" />
          Refresh
        </button>
        <button @click="saveConfig" :disabled="saving || !hasChanges" class="btn btn-primary btn-sm">
          <CheckIcon v-if="!saving" class="h-4 w-4" />
          <ArrowPathIcon v-else class="h-4 w-4 animate-spin" />
          {{ saving ? 'Saving...' : 'Save Changes' }}
        </button>
      </div>
    </div>

    <!-- Current Log Size -->
    <div v-if="config?.current_sizes" class="stiles">
      <div class="stile">
        <div class="l">
          <DocumentTextIcon class="h-4 w-4" />
          gateway.log
        </div>
        <div class="v sm">{{ config.current_sizes.gateway_log_human || '0 B' }}</div>
        <div class="d">Current size</div>
      </div>
      <div class="stile">
        <div class="l">
          <ArchiveBoxIcon class="h-4 w-4" />
          Rotated Files
        </div>
        <div class="v">{{ config.current_sizes.rotated_files || 0 }}</div>
        <div class="d">On disk</div>
      </div>
    </div>

    <!-- Configuration -->
    <div class="scard">
      <div class="scard-h">
        <span class="ci"><DocumentTextIcon /></span>
        <b>Rotation Configuration</b>
        <span class="sub">When and how the gateway log is rotated</span>
        <span class="st" :class="{ active: form.enabled }" style="margin-left:auto">{{ form.enabled ? 'Enabled' : 'Disabled' }}</span>
      </div>
      <div class="scard-b">
        <!-- Enabled Toggle -->
        <div class="setrow">
          <div>
            <div class="t">Enable Log Rotation</div>
            <div class="d">Automatically rotate the gateway log file</div>
          </div>
          <AppSwitch v-model="form.enabled" size="md" />
        </div>

        <template v-if="form.enabled">
          <!-- Frequency -->
          <div style="margin-top:16px">
            <label class="fl">Rotation Frequency</label>
            <div class="btnbar" style="margin:8px 0 0">
              <button
                v-for="freq in frequencies"
                :key="freq.value"
                @click="form.frequency = freq.value"
                class="btn btn-sm"
                :class="form.frequency === freq.value ? 'btn-primary' : 'btn-ghost'"
              >
                {{ freq.label }}
              </button>
            </div>
          </div>

          <div class="sgrid2" style="margin-top:16px">
            <!-- Retention Days -->
            <div>
              <label class="fl">Retention</label>
              <div style="display:flex;align-items:center;gap:10px">
                <NumberInput
                  v-model="form.retention_days"
                  :min="1"
                  :max="365"
                  class="w-24"
                />
                <span class="fh" style="margin:0">days</span>
              </div>
              <p class="fh">
                Rotated log files older than {{ form.retention_days }} days are deleted
              </p>
            </div>

            <!-- Max Size -->
            <div>
              <label class="fl">Maximum File Size (forced rotation)</label>
              <div style="display:flex;align-items:center;gap:10px">
                <NumberInput
                  v-model="form.max_size_mb"
                  :min="1"
                  :max="10240"
                  class="w-24"
                />
                <span class="fh" style="margin:0">MB</span>
              </div>
              <p class="fh">
                Rotate if the log exceeds {{ form.max_size_mb }} MB, even before the scheduled rotation (checked hourly)
              </p>
            </div>
          </div>

          <!-- Compress -->
          <div class="setrow" style="margin-top:16px">
            <div>
              <div class="t">Compress Rotated Logs</div>
              <div class="d">Compress old log files with gzip to save disk space</div>
            </div>
            <AppSwitch v-model="form.compress" size="md" />
          </div>
        </template>
      </div>
    </div>

    <!-- Info Card -->
    <div class="scard">
      <div class="scard-h">
        <span class="ci"><InformationCircleIcon /></span>
        <b>How It Works</b>
        <span class="sub">logrotate copytruncate mode</span>
      </div>
      <div class="scard-b">
        <div class="fh" style="margin:0;display:flex;flex-direction:column;gap:6px">
          <p>Log rotation uses the system <code class="inp mono" style="display:inline;padding:1px 6px">logrotate</code> utility with <code class="inp mono" style="display:inline;padding:1px 6px">copytruncate</code> mode (no service restart required).</p>
          <p>This page rotates <code class="inp mono" style="display:inline;padding:1px 6px">logs/gateway.log</code>. The size limit is checked hourly.</p>
          <p>Agent log rotation (privycs agent, CrowdSec, Suricata) is configured per-site under <strong>Sites &gt; Configuration &gt; Log Rotation</strong>.</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref, reactive, computed, onMounted } from 'vue'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'
import NumberInput from '@/components/ui/NumberInput.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import {
  ArrowPathIcon,
  CheckIcon,
  DocumentTextIcon,
  ArchiveBoxIcon,
  InformationCircleIcon,
} from '@heroicons/vue/24/outline'

const { showToast } = useToast()

const loading = ref(false)
const saving = ref(false)
const config = ref<any>(null)

const form = reactive({
  enabled: true,
  frequency: 'daily',
  retention_days: 14,
  max_size_mb: 50,
  compress: true,
})

const originalForm = ref<string>('')

const frequencies = [
  { value: 'daily', label: tr('Daily') },
  { value: 'weekly', label: tr('Weekly') },
  { value: 'monthly', label: tr('Monthly') },
]

const hasChanges = computed(() => {
  return JSON.stringify(form) !== originalForm.value
})

async function loadConfig() {
  loading.value = true
  try {
    const data = await apiRequest('/api/v1/settings/log-rotation')
    if (data.success && data.config) {
      config.value = data.config
      Object.assign(form, {
        enabled: data.config.enabled ?? true,
        frequency: data.config.frequency || 'daily',
        retention_days: data.config.retention_days || 14,
        max_size_mb: data.config.max_size_mb || 50,
        compress: data.config.compress ?? true,
      })
      originalForm.value = JSON.stringify(form)
    }
  } catch (error) {
    showToast(tr('Failed to load log rotation configuration'), 'error')
  } finally {
    loading.value = false
  }
}

async function saveConfig() {
  saving.value = true
  try {
    const data = await apiRequest('/api/v1/settings/log-rotation', {
      method: 'PUT',
      data: { ...form },
    })
    if (data.success) {
      config.value = data.config
      originalForm.value = JSON.stringify(form)
      if (data.applied === false) {
        showToast(data.message || tr('Configuration saved but not applied'), 'warning')
      } else {
        showToast(tr('Log rotation configuration saved'), 'success')
      }
    } else {
      showToast(data.message || tr('Failed to save configuration'), 'error')
    }
  } catch (error: any) {
    showToast(error.message || tr('Failed to save configuration'), 'error')
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  loadConfig()
})
</script>

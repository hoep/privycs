<template>
  <TransitionRoot appear :show="true" as="template">
    <Dialog as="div" @close="$emit('close')" class="relative z-50">
      <TransitionChild
        as="template"
        enter="duration-300 ease-out"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="duration-200 ease-in"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-overlay" />
      </TransitionChild>

      <div class="fixed inset-0 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="duration-300 ease-out"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="duration-200 ease-in"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="dlg dlg--md">
              <!-- ================= HEADER ================= -->
              <div class="dlg-head">
                <span class="gi">
                  <ClockIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> DATA RETENTION <span class="br">]</span></span>
                  <DialogTitle as="h3">Configure Retention Policy</DialogTitle>
                  <p class="sub">Tune how long raw metrics, aggregation tiers and logs are kept.</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="$emit('close')">
                  <XMarkIcon class="h-5 w-5" />
                </button>
              </div>

              <div class="dlg-body">
                <!-- Mode Selection -->
                <div class="rc-modebar">
                  <div class="tabs2">
                    <button type="button" @click="mode = 'preset'" :class="{ active: mode === 'preset' }">
                      Preset Policies
                    </button>
                    <button type="button" @click="mode = 'custom'" :class="{ active: mode === 'custom' }">
                      Custom Configuration
                    </button>
                  </div>
                </div>

                <!-- Preset Mode -->
                <div v-if="mode === 'preset'" class="rc-presets">
                  <div
                    v-for="preset in presets"
                    :key="preset.preset"
                    @click="selectedPreset = preset.preset"
                    class="rc-preset"
                    :class="{ on: selectedPreset === preset.preset }"
                  >
                    <div class="rc-preset-head">
                      <div style="min-width:0">
                        <div class="rc-name">{{ preset.name }}</div>
                        <p class="rc-xs" style="margin-top:4px">{{ preset.description }}</p>
                      </div>
                      <CheckCircleIcon v-if="selectedPreset === preset.preset" class="rc-check h-6 w-6" />
                    </div>

                    <div class="rc-preset-grid">
                      <div><span class="rc-xs">Raw:</span> <span class="rc-pv">{{ preset.raw_hours }}h</span></div>
                      <div><span class="rc-xs">1min:</span> <span class="rc-pv">{{ preset.one_min_days }}d</span></div>
                      <div><span class="rc-xs">5min:</span> <span class="rc-pv">{{ preset.five_min_days }}d</span></div>
                      <div><span class="rc-xs">Hourly:</span> <span class="rc-pv">{{ preset.hourly_days }}d</span></div>
                      <div><span class="rc-xs">Daily:</span> <span class="rc-pv">{{ preset.daily_days }}d</span></div>
                      <div><span class="rc-xs">Logs:</span> <span class="rc-pv">{{ preset.agent_logs_days }}d</span></div>
                      <div><span class="rc-xs">Events:</span> <span class="rc-pv">{{ preset.non_aggregated_days }}d</span></div>
                    </div>

                    <div class="rc-preset-meta">
                      <span class="rc-xs">Target: <span class="rc-pv">{{ preset.estimated_size_mb }} MB</span></span>
                      <span class="rc-savings">{{ preset.estimated_savings_percent }}% savings</span>
                    </div>
                  </div>
                </div>

                <!-- Custom Mode -->
                <div v-else class="rc-custom">
                  <div class="f2">
                    <!-- Raw Retention -->
                    <div>
                      <label class="flabel">Raw Data Retention (hours)</label>
                      <NumberInput
                        v-model="customConfig.raw_retention_hours"
                        :min="6"
                        :max="48"
                        input-class="w-full"
                      />
                      <p class="fhint">Range: 6-48 hours</p>
                    </div>

                    <!-- 1-Minute Retention -->
                    <div>
                      <label class="flabel">1-Minute Aggregation Retention (days)</label>
                      <NumberInput
                        v-model="customConfig.one_min_retention_days"
                        :min="3"
                        :max="14"
                        input-class="w-full"
                      />
                      <p class="fhint">Range: 3-14 days</p>
                    </div>

                    <!-- 5-Minute Retention -->
                    <div>
                      <label class="flabel">5-Minute Aggregation Retention (days)</label>
                      <NumberInput
                        v-model="customConfig.five_min_retention_days"
                        :min="7"
                        :max="90"
                        input-class="w-full"
                      />
                      <p class="fhint">Range: 7-90 days</p>
                    </div>

                    <!-- Hourly Retention -->
                    <div>
                      <label class="flabel">Hourly Aggregation Retention (days)</label>
                      <NumberInput
                        v-model="customConfig.hourly_retention_days"
                        :min="0"
                        :max="730"
                        input-class="w-full"
                      />
                      <p class="fhint">Range: 0-730 days (0 = keep forever)</p>
                    </div>

                    <!-- Daily Retention -->
                    <div>
                      <label class="flabel">Daily Aggregation Retention (days)</label>
                      <NumberInput
                        v-model="customConfig.daily_retention_days"
                        :min="0"
                        :max="1825"
                        input-class="w-full"
                      />
                      <p class="fhint">Range: 0-1825 days (0 = keep forever, 1825 = 5 years)</p>
                    </div>
                  </div>

                  <!-- Log Retention Policies -->
                  <div class="rc-section">
                    <div class="rc-section-title">Log Retention</div>
                    <div class="f2">
                      <!-- Agent Logs Retention -->
                      <div>
                        <label class="flabel">Agent Logs Retention (days)</label>
                        <NumberInput
                          v-model="customConfig.agent_logs_retention_days"
                          :min="7"
                          :max="365"
                          input-class="w-full"
                        />
                        <p class="fhint">Range: 7-365 days (Application logs from all agents)</p>
                      </div>

                      <!-- Event Logs Retention -->
                      <div>
                        <label class="flabel">Security Events Retention (days)</label>
                        <NumberInput
                          v-model="customConfig.non_aggregated_retention_days"
                          :min="30"
                          :max="2555"
                          input-class="w-full"
                        />
                        <p class="fhint">Range: 30-2555 days (Suricata alerts, CrowdSec decisions, Health status)</p>
                      </div>
                    </div>
                  </div>

                  <!-- Change Reason -->
                  <div class="rc-section">
                    <label class="flabel">Reason for Change <span class="rc-req">*</span></label>
                    <textarea
                      v-model="changeReason"
                      rows="2"
                      placeholder="e.g., Adjusting retention for compliance requirements"
                      class="inp"
                    ></textarea>
                  </div>
                </div>

                <!-- Error Display -->
                <div v-if="error" class="rc-error">
                  <ExclamationTriangleIcon class="h-5 w-5 rc-error-icon" />
                  <p class="rc-error-text">{{ error }}</p>
                </div>
              </div>

              <!-- ================= FOOTER ================= -->
              <div class="dlg-foot dlg-foot--end">
                <div class="foot-btns">
                  <button @click="$emit('close')" type="button" class="btn btn-ghost">
                    Cancel
                  </button>
                  <button
                    @click="applyConfiguration"
                    :disabled="loading || !isValid"
                    class="btn btn-primary"
                    :class="(loading || !isValid) ? 'btn-disabled' : ''"
                  >
                    <span v-if="loading" class="flex items-center">
                      <svg class="animate-spin -ml-1 mr-2 h-4 w-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      Applying...
                    </span>
                    <span v-else>Apply Configuration</span>
                  </button>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed } from 'vue'
import { TransitionRoot, TransitionChild, Dialog, DialogPanel, DialogTitle } from '@headlessui/vue'
import { CheckCircleIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/solid'
import { ClockIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { applyPreset, updateConfig, updateRetentionPolicy } from '../../services/dataRetentionApi'
import NumberInput from '@/components/ui/NumberInput.vue'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()

const props = defineProps({
  currentConfig: Object,
  presets: Array
})

const emit = defineEmits(['close', 'applied'])

const mode = ref('preset')
const selectedPreset = ref(null)
const customConfig = ref({
  // ?? rather than ||: 0 is a valid period (keep forever) and must survive
  // opening and saving the dialog unchanged.
  raw_retention_hours: props.currentConfig?.raw_retention_hours ?? 12,
  one_min_retention_days: props.currentConfig?.one_min_retention_days ?? 7,
  five_min_retention_days: props.currentConfig?.five_min_retention_days ?? 30,
  hourly_retention_days: props.currentConfig?.hourly_retention_days ?? 90,
  daily_retention_days: props.currentConfig?.daily_retention_days ?? 730,
  non_aggregated_retention_days: props.currentConfig?.non_aggregated_retention_days ?? 730,
  agent_logs_retention_days: props.currentConfig?.agent_logs_retention_days ?? 30
})
const changeReason = ref('')
const loading = ref(false)
const error = ref('')

const isValid = computed(() => {
  if (mode.value === 'preset') {
    return selectedPreset.value !== null
  }
  return changeReason.value.trim().length > 0
})

async function applyConfiguration() {
  if (!isValid.value) return

  loading.value = true
  error.value = ''

  try {
    if (mode.value === 'preset') {
      // The backend sets the agent_logs policy to the preset's own value.
      await applyPreset({
        preset: selectedPreset.value,
        updated_by: authStore.user?.email || '',
        change_reason: `Applied ${selectedPreset.value} preset policy`
      })
    } else {
      const { agent_logs_retention_days, ...globalConfig } = customConfig.value
      // Retention values only: the cleanup schedule and test mode are kept
      // as they are. Leaving them out reset them to off / 0 hours, which the
      // database rejects.
      await updateConfig({
        ...globalConfig,
        cleanup_enabled: props.currentConfig?.cleanup_enabled ?? false,
        cleanup_interval_hours: props.currentConfig?.cleanup_interval_hours ?? 6,
        dry_run: props.currentConfig?.dry_run ?? false,
        updated_by: authStore.user?.email || '',
        change_reason: changeReason.value
      })
      // Also update agent_logs per-table policy
      if (agent_logs_retention_days) {
        await updateRetentionPolicy({
          table_name: 'agent_logs',
          retention_days: agent_logs_retention_days,
          aggregation_tier: 'raw',
          enabled: true,
          description: `Agent log entries (${agent_logs_retention_days} days)`
        })
      }
    }

    emit('applied')
  } catch (err) {
    console.error('Failed to apply retention configuration:', err)
    // Handle both fetch API errors and other errors
    error.value = err.message || tr('Failed to apply configuration')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
/* Mode segmented control — stretch the shared .dlg .tabs2 to full width. */
.rc-modebar { margin-bottom: 18px; }
.rc-modebar :deep(.tabs2) { display: flex; width: 100%; }
.rc-modebar :deep(.tabs2 button) { flex: 1; }

/* Preset selectable tiles (self-contained — no set-scope dependency). */
.rc-presets { display: flex; flex-direction: column; gap: 12px; }
.rc-preset {
  cursor: pointer;
  padding: 16px 18px;
  border: 1px solid var(--line);
  border-radius: 14px;
  background: var(--surface-2);
  transition: .2s;
}
.rc-preset:hover { border-color: var(--line-teal); }
.rc-preset.on { border-color: var(--teal); background: rgba(0, 205, 171, .08); box-shadow: 0 0 0 1px var(--teal); }
.rc-preset-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 14px; }
.rc-name { font-size: 14px; font-weight: 600; color: var(--fg); }
.rc-xs { font-size: 12px; color: var(--fg-3); }
.rc-check { color: var(--teal); flex: none; }
.rc-preset-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 8px 14px;
  margin-top: 14px;
}
.rc-pv { font-size: 13px; font-weight: 600; color: var(--fg); margin-left: 4px; }
.rc-preset-meta { display: flex; align-items: center; gap: 18px; margin-top: 12px; }
.rc-savings { font-size: 12px; font-weight: 600; color: var(--teal); }

/* Custom form */
.rc-custom { display: flex; flex-direction: column; gap: 18px; }
.rc-section { border-top: 1px solid var(--line); padding-top: 16px; }
.rc-section-title { font-size: 15px; font-weight: 600; color: var(--fg); margin-bottom: 14px; }
.rc-req { color: var(--danger-fg); }
.rc-custom textarea.inp { resize: vertical; min-height: 56px; line-height: 1.5; font-family: var(--sans); font-size: 14px; }

/* Error banner */
.rc-error {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  margin-top: 18px;
  padding: 13px 15px;
  border: 1px solid var(--line-teal);
  border-radius: 12px;
  background: rgba(245, 158, 11, .08);
}
.rc-error-icon { color: var(--warn-fg); flex: none; }
.rc-error-text { color: var(--warn-fg); }

/* Footer */
.rc-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  margin-top: 22px;
}

@media (max-width: 640px) {
  .rc-preset-grid { grid-template-columns: repeat(2, 1fr); }
}
</style>

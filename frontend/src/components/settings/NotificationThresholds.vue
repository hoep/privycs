<template>
  <div class="set-scope nt-root">
    <!-- Loading State -->
    <div v-if="isLoading" class="scard">
      <div class="scard-b flex items-center justify-center py-8">
        <svg class="animate-spin h-8 w-8" style="color:var(--teal)" fill="none" viewBox="0 0 24 24">
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
        </svg>
      </div>
    </div>

    <template v-else>
      <!-- Preset Selection -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><AdjustmentsHorizontalIcon class="h-5 w-5" /></span>
          <div><b>Notification Thresholds</b><div class="sub">When alerts are triggered and how often they are sent. These thresholds apply to the whole installation.</div></div>
        </div>
        <div class="scard-b">
          <label class="fl">Quick Preset</label>
          <div class="nt-presets">
            <button
              v-for="preset in presets"
              :key="preset.name"
              @click="applyPreset(preset.name)"
              :disabled="isApplyingPreset"
              class="nt-preset"
              :class="[
                thresholds.preset_name === preset.name ? 'on' : '',
                isApplyingPreset ? 'opacity-50 cursor-not-allowed' : ''
              ]"
            >
              <component :is="preset.icon" class="nt-preset-ic" />
              <span class="ttl">{{ preset.label }}</span>
              <span class="txt-xs" style="text-align:center;margin-top:2px">{{ preset.description }}</span>
            </button>
          </div>
        </div>
      </div>

      <!-- Agent & Gateway -->
      <div class="scard">
        <button class="scard-h nt-toggle" @click="toggleSection('agent')">
          <span class="ci"><ServerIcon class="h-5 w-5" /></span>
          <div><b>Agent &amp; Gateway</b></div>
          <ChevronDownIcon class="nt-chev" :class="{ 'rotate-180': openSections.agent }" />
        </button>
        <div v-show="openSections.agent" class="scard-b nt-body">
          <div class="sgrid2">
            <div>
              <label class="fl">Disconnect Threshold</label>
              <div class="nt-slider">
                <AppSlider
                  v-model.number="thresholds.agent_disconnect_threshold_seconds"
                  :min="10"
                  :max="600"
                  :step="10"
                />
                <span class="txt-xs mono nt-val">{{ thresholds.agent_disconnect_threshold_seconds }}s</span>
              </div>
            </div>
            <div>
              <label class="fl">Reconnect Cooldown</label>
              <div class="nt-slider">
                <AppSlider
                  v-model.number="thresholds.agent_reconnect_cooldown_seconds"
                  :min="60"
                  :max="3600"
                  :step="60"
                />
                <span class="txt-xs mono nt-val">{{ formatDuration(thresholds.agent_reconnect_cooldown_seconds) }}</span>
              </div>
            </div>
          </div>
          <div class="setrow">
            <div>
              <div class="t">Flap Protection</div>
              <div class="d">Suppress rapid connect/disconnect alerts</div>
            </div>
            <AppSwitch v-model="thresholds.agent_flap_protection_enabled" size="md" />
          </div>
          <div v-if="thresholds.agent_flap_protection_enabled" class="sgrid2">
            <div>
              <label class="fl">Flap Window</label>
              <div class="nt-slider">
                <AppSlider
                  v-model.number="thresholds.agent_flap_window_seconds"
                  :min="60"
                  :max="1800"
                  :step="60"
                />
                <span class="txt-xs mono nt-val">{{ formatDuration(thresholds.agent_flap_window_seconds) }}</span>
              </div>
            </div>
            <div>
              <label class="fl">Flap Threshold</label>
              <div class="nt-slider">
                <AppSlider
                  v-model.number="thresholds.agent_flap_threshold_count"
                  :min="2"
                  :max="20"
                  :step="1"
                />
                <span class="txt-xs mono nt-val">{{ thresholds.agent_flap_threshold_count }} changes</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- VPN Metrics -->
      <div class="scard">
        <button class="scard-h nt-toggle" @click="toggleSection('vpn')">
          <span class="ci"><GlobeAltIcon class="h-5 w-5" /></span>
          <div><b>VPN Metrics</b></div>
          <ChevronDownIcon class="nt-chev" :class="{ 'rotate-180': openSections.vpn }" />
        </button>
        <div v-show="openSections.vpn" class="scard-b nt-body">
          <div class="sgrid2">
            <div>
              <label class="fl">Stale Metrics Threshold</label>
              <div class="nt-slider">
                <AppSlider
                  v-model.number="thresholds.vpn_metrics_stale_threshold_seconds"
                  :min="10"
                  :max="600"
                  :step="10"
                />
                <span class="txt-xs mono nt-val">{{ thresholds.vpn_metrics_stale_threshold_seconds }}s</span>
              </div>
            </div>
            <div>
              <label class="fl">Failure Count</label>
              <div class="nt-slider">
                <AppSlider
                  v-model.number="thresholds.vpn_metrics_failure_count"
                  :min="1"
                  :max="20"
                  :step="1"
                />
                <span class="txt-xs mono nt-val">{{ thresholds.vpn_metrics_failure_count }} fails</span>
              </div>
            </div>
            <div>
              <label class="fl">High Latency Threshold</label>
              <div class="nt-slider">
                <AppSlider
                  v-model.number="thresholds.vpn_high_latency_threshold_ms"
                  :min="10"
                  :max="1000"
                  :step="10"
                />
                <span class="txt-xs mono nt-val">{{ thresholds.vpn_high_latency_threshold_ms }}ms</span>
              </div>
            </div>
            <div>
              <label class="fl">Packet Loss Threshold</label>
              <div class="nt-slider">
                <AppSlider
                  v-model.number="thresholds.vpn_packet_loss_threshold_percent"
                  :min="1"
                  :max="50"
                  :step="1"
                />
                <span class="txt-xs mono nt-val">{{ thresholds.vpn_packet_loss_threshold_percent }}%</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Certificates -->
      <div class="scard">
        <button class="scard-h nt-toggle" @click="toggleSection('cert')">
          <span class="ci"><ShieldCheckIcon class="h-5 w-5" /></span>
          <div><b>Certificates</b></div>
          <ChevronDownIcon class="nt-chev" :class="{ 'rotate-180': openSections.cert }" />
        </button>
        <div v-show="openSections.cert" class="scard-b nt-body">
          <div class="sgrid2">
            <div>
              <label class="fl">Warning (days before expiry)</label>
              <div class="nt-slider">
                <AppSlider
                  v-model.number="thresholds.cert_warning_days"
                  :min="1"
                  :max="365"
                  :step="1"
                />
                <span class="txt-xs mono nt-val">{{ thresholds.cert_warning_days }}d</span>
              </div>
            </div>
            <div>
              <label class="fl">Critical (days before expiry)</label>
              <div class="nt-slider">
                <AppSlider
                  v-model.number="thresholds.cert_critical_days"
                  :min="1"
                  :max="90"
                  :step="1"
                />
                <span class="txt-xs mono nt-val">{{ thresholds.cert_critical_days }}d</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- System Resources -->
      <div class="scard">
        <button class="scard-h nt-toggle" @click="toggleSection('system')">
          <span class="ci"><CpuChipIcon class="h-5 w-5" /></span>
          <div><b>System Resources</b></div>
          <ChevronDownIcon class="nt-chev" :class="{ 'rotate-180': openSections.system }" />
        </button>
        <div v-show="openSections.system" class="scard-b nt-body">
          <div class="sgrid3">
            <div>
              <label class="fl">CPU Warning</label>
              <div class="nt-slider">
                <AppSlider
                  v-model.number="thresholds.cpu_warning_threshold_percent"
                  :min="50"
                  :max="99"
                  :step="1"
                />
                <span class="txt-xs mono nt-val">{{ thresholds.cpu_warning_threshold_percent }}%</span>
              </div>
            </div>
            <div>
              <label class="fl">Memory Warning</label>
              <div class="nt-slider">
                <AppSlider
                  v-model.number="thresholds.memory_warning_threshold_percent"
                  :min="50"
                  :max="99"
                  :step="1"
                />
                <span class="txt-xs mono nt-val">{{ thresholds.memory_warning_threshold_percent }}%</span>
              </div>
            </div>
            <div>
              <label class="fl">Disk Warning</label>
              <div class="nt-slider">
                <AppSlider
                  v-model.number="thresholds.disk_warning_threshold_percent"
                  :min="50"
                  :max="99"
                  :step="1"
                />
                <span class="txt-xs mono nt-val">{{ thresholds.disk_warning_threshold_percent }}%</span>
              </div>
            </div>
          </div>
          <div class="sgrid3" style="margin-top:14px">
            <div>
              <label class="fl">CPU Critical</label>
              <div class="nt-slider">
                <AppSlider
                  v-model.number="thresholds.cpu_critical_threshold_percent"
                  :min="60"
                  :max="100"
                  :step="1"
                />
                <span class="txt-xs mono nt-val">{{ thresholds.cpu_critical_threshold_percent }}%</span>
              </div>
            </div>
            <div>
              <label class="fl">Memory Critical</label>
              <div class="nt-slider">
                <AppSlider
                  v-model.number="thresholds.memory_critical_threshold_percent"
                  :min="60"
                  :max="100"
                  :step="1"
                />
                <span class="txt-xs mono nt-val">{{ thresholds.memory_critical_threshold_percent }}%</span>
              </div>
            </div>
            <div>
              <label class="fl">Disk Critical</label>
              <div class="nt-slider">
                <AppSlider
                  v-model.number="thresholds.disk_critical_threshold_percent"
                  :min="60"
                  :max="100"
                  :step="1"
                />
                <span class="txt-xs mono nt-val">{{ thresholds.disk_critical_threshold_percent }}%</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- General Settings -->
      <div class="scard">
        <button class="scard-h nt-toggle" @click="toggleSection('general')">
          <span class="ci"><Cog6ToothIcon class="h-5 w-5" /></span>
          <div><b>General Settings</b></div>
          <ChevronDownIcon class="nt-chev" :class="{ 'rotate-180': openSections.general }" />
        </button>
        <div v-show="openSections.general" class="scard-b nt-body">
          <div class="sgrid2">
            <div>
              <label class="fl">Notification Cooldown</label>
              <div class="nt-slider">
                <AppSlider
                  v-model.number="thresholds.notification_cooldown_minutes"
                  :min="1"
                  :max="120"
                  :step="1"
                />
                <span class="txt-xs mono nt-val">{{ thresholds.notification_cooldown_minutes }}m</span>
              </div>
            </div>
            <div>
              <label class="fl">Minimum Severity</label>
              <AppListbox
                v-model="thresholds.min_severity"
                :options="severityOptions"
                placeholder="Warning and above"
              />
            </div>
          </div>
          <div class="setrow">
            <div>
              <div class="t">Escalation</div>
              <div class="d">Raise the severity of an alert that keeps recurring</div>
            </div>
            <AppSwitch v-model="thresholds.escalation_enabled" size="md" />
          </div>
          <div v-if="thresholds.escalation_enabled" class="sgrid3" style="margin-top:14px">
            <div>
              <label class="fl">One level up after (repeats)</label>
              <div class="nt-slider">
                <AppSlider
                  v-model.number="thresholds.escalation_tier2_count"
                  :min="1"
                  :max="20"
                  :step="1"
                />
                <span class="txt-xs mono nt-val">{{ thresholds.escalation_tier2_count }}x</span>
              </div>
            </div>
            <div>
              <label class="fl">Critical after (repeats)</label>
              <div class="nt-slider">
                <AppSlider
                  v-model.number="thresholds.escalation_tier3_count"
                  :min="2"
                  :max="30"
                  :step="1"
                />
                <span class="txt-xs mono nt-val">{{ thresholds.escalation_tier3_count }}x</span>
              </div>
            </div>
            <div>
              <label class="fl">Within (minutes)</label>
              <div class="nt-slider">
                <AppSlider
                  v-model.number="thresholds.escalation_window_minutes"
                  :min="5"
                  :max="60"
                  :step="1"
                />
                <span class="txt-xs mono nt-val">{{ thresholds.escalation_window_minutes }}m</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Action Buttons -->
      <div class="nt-actions">
        <button
          type="button"
          @click="resetToDefaults"
          :disabled="isSaving"
          class="btn btn-ghost btn-sm"
        >
          Reset to Defaults
        </button>
        <button
          type="button"
          @click="saveThresholds"
          :disabled="isSaving"
          class="btn btn-primary btn-sm"
        >
          <svg v-if="isSaving" class="animate-spin -ml-1 mr-1 h-4 w-4" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
          </svg>
          {{ isSaving ? 'Saving...' : 'Save Changes' }}
        </button>
      </div>
    </template>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, reactive, onMounted } from 'vue'
import {
  AdjustmentsHorizontalIcon,
  ChevronDownIcon,
  ServerIcon,
  GlobeAltIcon,
  ShieldCheckIcon,
  CpuChipIcon,
  Cog6ToothIcon,
  MoonIcon,
  ScaleIcon,
  BellAlertIcon,
  InformationCircleIcon,
  ExclamationTriangleIcon,
  ExclamationCircleIcon
} from '@heroicons/vue/24/outline'
import AppSlider from '@/components/ui/AppSlider.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import { useToast } from '@/composables/useToast'
import { apiRequest } from '@/config/api'

// Severity options for dropdown
const severityOptions = [
  { value: 'info', label: tr('Info (all notifications)'), icon: InformationCircleIcon },
  { value: 'warning', label: tr('Warning and above'), icon: ExclamationTriangleIcon },
  { value: 'critical', label: tr('Critical only'), icon: ExclamationCircleIcon }
]

const { showToast } = useToast()

// Loading states
const isLoading = ref(true)
const isSaving = ref(false)
const isApplyingPreset = ref(false)

// Collapsible sections
const openSections = reactive({
  agent: false,
  vpn: false,
  cert: false,
  system: false,
  general: false
})

// Thresholds data
const thresholds = ref({
  preset_name: 'balanced',
  agent_disconnect_threshold_seconds: 60,
  agent_reconnect_cooldown_seconds: 300,
  agent_flap_protection_enabled: true,
  agent_flap_window_seconds: 300,
  agent_flap_threshold_count: 3,
  vpn_metrics_stale_threshold_seconds: 60,
  vpn_metrics_failure_count: 3,
  vpn_high_latency_threshold_ms: 200,
  vpn_packet_loss_threshold_percent: 10,
  cert_warning_days: 30,
  cert_critical_days: 7,
  cert_check_interval_hours: 24,
  cpu_warning_threshold_percent: 90,
  cpu_critical_threshold_percent: 95,
  memory_warning_threshold_percent: 90,
  memory_critical_threshold_percent: 95,
  disk_warning_threshold_percent: 85,
  disk_critical_threshold_percent: 95,
  brute_force_attempt_threshold: 5,
  brute_force_window_minutes: 15,
  notification_cooldown_minutes: 15,
  min_severity: 'warning',
  escalation_enabled: true,
  escalation_tier2_count: 3,
  escalation_tier3_count: 5,
  escalation_window_minutes: 15
})

// Presets configuration
const presets = [
  {
    name: 'relaxed',
    label: tr('Relaxed'),
    icon: MoonIcon,
    description: tr('Fewer notifications')
  },
  {
    name: 'balanced',
    label: tr('Balanced'),
    icon: ScaleIcon,
    description: tr('Recommended')
  },
  {
    name: 'aggressive',
    label: tr('Aggressive'),
    icon: BellAlertIcon,
    description: tr('More alerts')
  }
]

// Format duration for display
const formatDuration = (seconds) => {
  if (seconds >= 3600) {
    return `${Math.floor(seconds / 3600)}h`
  }
  if (seconds >= 60) {
    return `${Math.floor(seconds / 60)}m`
  }
  return `${seconds}s`
}

// Toggle section
const toggleSection = (section) => {
  openSections[section] = !openSections[section]
}

// Load thresholds from API
const loadThresholds = async () => {
  isLoading.value = true
  try {
    const data = await apiRequest('/api/v1/user/notifications/thresholds')
    Object.assign(thresholds.value, data)
  } catch (error) {
    console.error('Failed to load thresholds:', error)
    showToast(tr('Failed to load notification thresholds'), 'error')
  } finally {
    isLoading.value = false
  }
}

// Save thresholds
const saveThresholds = async () => {
  isSaving.value = true
  try {
    const data = await apiRequest('/api/v1/user/notifications/thresholds', {
      method: 'PUT',
      body: JSON.stringify(thresholds.value)
    })
    Object.assign(thresholds.value, data)
    showToast(tr('Notification thresholds saved'), 'success')
  } catch (error) {
    console.error('Failed to save thresholds:', error)
    showToast(tr('Failed to save thresholds: {0}', [error.message]), 'error')
  } finally {
    isSaving.value = false
  }
}

// Apply preset
const applyPreset = async (presetName) => {
  isApplyingPreset.value = true
  try {
    const data = await apiRequest('/api/v1/user/notifications/thresholds/apply-preset', {
      method: 'POST',
      body: JSON.stringify({ preset: presetName })
    })
    Object.assign(thresholds.value, data)
    showToast(tr('Applied "{0}" preset', [presetName]), 'success')
  } catch (error) {
    console.error('Failed to apply preset:', error)
    showToast(tr('Failed to apply preset'), 'error')
  } finally {
    isApplyingPreset.value = false
  }
}

// Reset to defaults
const resetToDefaults = async () => {
  isSaving.value = true
  try {
    const data = await apiRequest('/api/v1/user/notifications/thresholds/reset', {
      method: 'POST'
    })
    Object.assign(thresholds.value, data)
    showToast(tr('Thresholds reset to defaults'), 'success')
  } catch (error) {
    console.error('Failed to reset thresholds:', error)
    showToast(tr('Failed to reset thresholds'), 'error')
  } finally {
    isSaving.value = false
  }
}

// Load on mount
onMounted(() => {
  loadThresholds()
})
</script>

<style scoped>
/* Collapsible section header reuses .scard-h but is a clickable <button>,
   so neutralise the button defaults and add the chevron + hover affordance. */
.nt-root :deep(.nt-toggle) {
  width: 100%;
  text-align: left;
  background: transparent;
  border: 0;
  border-bottom: 1px solid var(--line);
  cursor: pointer;
  font: inherit;
}
.nt-root :deep(.nt-chev) {
  width: 20px;
  height: 20px;
  margin-left: auto;
  color: var(--fg-3);
  transition: transform .2s;
}
.nt-root :deep(.rotate-180) { transform: rotate(180deg); }

/* When a section is collapsed the header is the last child of the card, so
   drop its bottom border for a flush rounded edge. */
.nt-root :deep(.scard-b.nt-body) { display: flex; flex-direction: column; gap: 18px; }

/* Slider row: slider grows, value sits right-aligned in a fixed mono column. */
.nt-root :deep(.nt-slider) { display: flex; align-items: center; gap: 10px; margin-top: 8px; }
.nt-root :deep(.nt-slider) > :first-child { flex: 1; min-width: 0; }
.nt-root .nt-val { min-width: 64px; text-align: right; flex: none; }

/* Quick-preset selectable tiles. */
.nt-root .nt-presets {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 12px;
  margin-top: 8px;
}
.nt-root .nt-preset {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  padding: 16px;
  border: 1px solid var(--line);
  border-radius: 14px;
  background: var(--card);
  cursor: pointer;
  transition: border-color .2s, background .2s;
}
.nt-root .nt-preset:hover { border-color: var(--line-teal); }
.nt-root .nt-preset.on {
  border-color: var(--line-teal);
  background: rgba(0, 205, 171, .1);
}
.nt-root .nt-preset.on .ttl { color: var(--teal); }
.nt-root :deep(.nt-preset-ic) { width: 24px; height: 24px; color: var(--fg-3); }
.nt-root .nt-preset.on :deep(.nt-preset-ic) { color: var(--teal); }

/* Action button bar. */
.nt-root .nt-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding-top: 6px;
}

@media (max-width: 1080px) {
  .nt-root .nt-presets { grid-template-columns: 1fr; }
}
</style>

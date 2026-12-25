<template>
  <div>
    <!-- Header -->
    <div class="sec-head">
      <h2>Monitoring Intervals</h2>
      <p>Configure data collection and monitoring intervals for this agent.</p>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="cfg-loading">
      <div class="cfg-spinner"></div>
    </div>

    <!-- Configuration Form -->
    <div v-else class="pnl">
      <div class="pnl-h">
        <span class="pi">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
            <path d="M4 19V5M4 19h16M8 15v-4M12 15V8M16 15v-2" />
          </svg>
        </span>
        <div class="pt">
          <b>Monitoring Intervals</b>
          <span>Configure data collection and monitoring intervals</span>
        </div>
      </div>
      <div class="pnl-b">

        <!-- Interval Fields -->
        <div
          v-for="(field, idx) in intervalFields"
          :key="field.model"
          class="fld"
          :style="idx < intervalFields.length - 1
            ? 'margin-bottom:22px;padding-bottom:22px;border-bottom:1px solid var(--line)'
            : 'margin-bottom:22px'"
        >
          <label class="fl">{{ field.label }}</label>
          <div style="font-size:12.5px;color:var(--fg-3);margin:-3px 0 11px;line-height:1.45">
            {{ field.description }}
          </div>
          <div style="display:flex;align-items:center;gap:16px">
            <input
              v-model="config[field.model]"
              type="text"
              class="inp mono"
              style="max-width:200px"
              :placeholder="field.placeholder"
            />
            <span style="font-family:var(--mono);font-size:11.5px;color:var(--fg-4)">
              Recommended: {{ field.recommended }}
            </span>
          </div>
        </div>

        <!-- Info Note -->
        <div class="note">
          <span class="ni">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <circle cx="12" cy="12" r="9" />
              <path d="M12 11v5M12 8h.01" />
            </svg>
          </span>
          <div class="nb">
            <b>Interval Format.</b> Use time duration format: <code>2s</code> <code>1m</code> <code>5m</code>.
            Lower intervals increase system load; higher intervals reduce responsiveness.
          </div>
        </div>

        <!-- Actions -->
        <div class="btnrow">
          <button
            class="btn btn-ghost btn-sm"
            :disabled="isSaving"
            @click="resetToDefaults"
          >
            Reset to Defaults
          </button>
          <button
            class="btn btn-ghost btn-sm"
            :disabled="isSaving"
            @click="loadConfig"
          >
            Cancel
          </button>
          <button
            class="btn btn-primary btn-sm"
            :disabled="isSaving"
            @click="saveConfig"
          >
            {{ isSaving ? 'Saving...' : 'Save Changes' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref, onMounted } from 'vue'
import { useToast } from '@/composables/useToast'
import { apiRequest } from '@/config/api.js'

const props = defineProps<{
  serverId: string
}>()

const { showToast } = useToast()

const isLoading = ref(false)
const isSaving = ref(false)

const config = ref({
  metrics_collection_interval: '2s',
  vpn_monitor_interval: '2s',
  vpn_traffic_metrics_interval: '30s',
  overlay_health_check_interval: '1m',
  crowdsec_report_interval: '5m',
  firewall_drift_check_interval: '30s'
})

const defaults = {
  metrics_collection_interval: '2s',
  vpn_monitor_interval: '2s',
  vpn_traffic_metrics_interval: '30s',
  overlay_health_check_interval: '1m',
  crowdsec_report_interval: '5m',
  firewall_drift_check_interval: '30s'
}

// Interval field metadata (label, description, placeholder, recommended hint)
const intervalFields = [
  {
    model: 'metrics_collection_interval',
    label: tr('System Metrics Collection Interval'),
    description: tr('How often to collect CPU, RAM, disk, and network metrics'),
    placeholder: 'e.g., 2s, 5s, 10s',
    recommended: '2s-10s'
  },
  {
    model: 'vpn_monitor_interval',
    label: tr('VPN Monitoring Interval'),
    description: tr('How often to check WireGuard and OpenVPN configuration changes and synchronize with the Gateway'),
    placeholder: 'e.g., 2s, 5s, 10s',
    recommended: '2s-10s'
  },
  {
    model: 'vpn_traffic_metrics_interval',
    label: tr('VPN Traffic Metrics Interval'),
    description: tr('How often to collect traffic statistics (bytes sent/received) from Shield overlay clients and OpenVPN server clients'),
    placeholder: 'e.g., 30s, 1m, 5m',
    recommended: '30s-2m'
  },
  {
    model: 'overlay_health_check_interval',
    label: tr('Overlay Health Check Interval'),
    description: tr('How often to check health of WireGuard and OpenVPN overlay exit namespaces and reroute clients if unhealthy. Lower values enable faster failover detection.'),
    placeholder: 'e.g., 1m, 5m, 10m',
    recommended: '1m-5m (faster failover)'
  },
  {
    model: 'crowdsec_report_interval',
    label: tr('CrowdSec Report Interval'),
    description: tr('How often to send CrowdSec alerts and decisions to gateway'),
    placeholder: 'e.g., 1m, 5m, 10m',
    recommended: '1m-10m'
  },
  {
    model: 'firewall_drift_check_interval',
    label: tr('Firewall Drift Check Interval'),
    description: tr('How often to check for firewall configuration drift'),
    placeholder: 'e.g., 30s, 1m, 5m',
    recommended: '30s-5m'
  }
]

// Load configuration from API
const loadConfig = async () => {
  isLoading.value = true
  try {
    const data = await apiRequest(`/api/v1/agent/${props.serverId}/intervals`, {
      method: 'GET'
    })

    if (data.success && data.intervals) {
      config.value = { ...config.value, ...data.intervals }
    }
  } catch (error) {
    console.error('Failed to load monitoring intervals:', error)
    showToast(tr('Load Failed'), tr('Could not load monitoring intervals. Using defaults.'), 'warning')
  } finally {
    isLoading.value = false
  }
}

// Save configuration to API
const saveConfig = async () => {
  isSaving.value = true
  try {
    const data = await apiRequest(`/api/v1/agent/${props.serverId}/intervals`, {
      method: 'PUT',
      body: JSON.stringify(config.value)
    })

    if (data.success) {
      showToast(tr('Configuration Saved'), tr('Monitoring intervals updated successfully. Changes will be applied to the agent.'), 'success')
      await loadConfig() // Reload to get server values
    } else {
      throw new Error(data.message || tr('Save failed'))
    }
  } catch (error) {
    console.error('Failed to save monitoring intervals:', error)
    // The gateway names the rejected field and its allowed range; show it
    // with the field's label instead of a generic "try again".
    let detail = String(error?.message || '').replace(/^HTTP \d+:\s*/, '')
    for (const field of intervalFields) {
      detail = detail.replace(`${field.model}:`, `${field.label}:`)
    }
    showToast(tr('Save Failed'), detail || tr('Could not save monitoring intervals. Please try again.'), 'error')
  } finally {
    isSaving.value = false
  }
}

// Reset to default values
const resetToDefaults = () => {
  config.value = { ...defaults }
  showToast(tr('Reset to Defaults'), tr('Configuration has been reset to default values. Click Save to apply.'), 'info')
}

onMounted(() => {
  loadConfig()
})
</script>

<style scoped>
.cfg-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 48px 0;
}
.cfg-spinner {
  width: 40px;
  height: 40px;
  border-radius: 9999px;
  border: 3px solid var(--line-2);
  border-bottom-color: var(--teal);
  animation: cfg-spin 0.8s linear infinite;
}
@keyframes cfg-spin {
  to { transform: rotate(360deg); }
}
</style>

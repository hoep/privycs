<template>
  <div>
    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-secondary-600"></div>
    </div>

    <template v-else>
      <!-- Suricata Status Banner -->
      <div class="svc-banner">
        <span class="svi">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="3" /><path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7-10-7-10-7z" /></svg>
        </span>
        <div class="svt">
          <b>Suricata IDS/IPS</b>
          <span>
            Deep packet inspection with signature-based threat detection · Mode
            <span class="mono" style="text-transform:uppercase">{{ status.mode || 'N/A' }}</span>
            · Engine {{ status.version || 'Unknown' }} · Ruleset {{ status.ruleset_version || 'Unknown' }}
          </span>
        </div>
        <div class="sva">
          <!-- Service Status Badge -->
          <span
            class="pill"
            :style="status.service_running
              ? 'display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:12px;font-weight:600;color:var(--ok-fg);border:1px solid rgba(34,197,94,.3);background:rgba(34,197,94,.1);border-radius:9999px;padding:7px 13px'
              : 'display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:12px;font-weight:600;color:var(--fg-3);border:1px solid var(--line-2);border-radius:9999px;padding:7px 13px'"
          >
            <span class="pdot" :style="status.service_running ? '' : 'background:var(--fg-4);box-shadow:none;animation:none'"></span>
            {{ status.service_running ? 'Service Active' : 'Service Inactive' }}
          </span>

          <!-- Deploy Button -->
          <button
            v-if="!status.installed"
            @click="openDeploymentModal"
            :disabled="isDeploying"
            class="btn btn-primary btn-sm"
          >
            <ArrowPathIcon :class="['h-4 w-4', isDeploying && 'animate-spin']" />
            {{ isDeploying ? 'Deploying...' : 'Deploy Suricata' }}
          </button>

          <!-- Service Control Buttons -->
          <template v-if="status.installed">
            <button
              v-if="!status.service_running"
              @click="serviceControl('start')"
              :disabled="isControlling"
              class="btn btn-primary btn-sm"
            >
              <PlayIcon class="h-4 w-4" />
              Start
            </button>
            <button
              v-if="status.service_running"
              @click="serviceControl('stop')"
              :disabled="isControlling"
              class="btn btn-sm"
              style="background:var(--danger-fg);color:#fff"
            >
              <StopIcon class="h-4 w-4" />
              Stop
            </button>
            <button
              @click="serviceControl('restart')"
              :disabled="isControlling"
              class="btn btn-ghost btn-sm"
            >
              <ArrowPathIcon :class="['h-4 w-4', isControlling && 'animate-spin']" />
              Restart
            </button>
          </template>

          <!-- Engine / Ruleset Update Buttons -->
          <button
            v-if="updateInfo.engine.updateAvailable"
            @click="performEngineUpdate"
            :disabled="isUpdatingEngine"
            class="btn btn-primary btn-sm"
          >
            <ArrowPathIcon :class="['h-4 w-4', isUpdatingEngine && 'animate-spin']" />
            Update to {{ updateInfo.engine.availableVersion }}
          </button>
          <button
            v-if="updateInfo.ruleset.updateAvailable"
            @click="performRulesetUpdate"
            :disabled="isUpdatingRuleset"
            class="btn btn-primary btn-sm"
          >
            <ArrowPathIcon :class="['h-4 w-4', isUpdatingRuleset && 'animate-spin']" />
            Update Available
          </button>

          <!-- Action Buttons -->
          <AppTooltip text="Check for Suricata engine updates">
            <button
              @click="checkEngineUpdates"
              :disabled="isCheckingEngineUpdates"
              class="btn btn-ghost btn-sm"
            >
              <ArrowPathIcon :class="['h-4 w-4', isCheckingEngineUpdates && 'animate-spin']" />
              Check Engine
            </button>
          </AppTooltip>
          <AppTooltip text="Check for ruleset updates">
            <button
              @click="checkRulesetUpdates"
              :disabled="isCheckingRulesetUpdates"
              class="btn btn-ghost btn-sm"
            >
              <ArrowPathIcon :class="['h-4 w-4', isCheckingRulesetUpdates && 'animate-spin']" />
              Check Ruleset
            </button>
          </AppTooltip>
          <button
            @click="refreshStatus"
            :disabled="isRefreshing"
            class="btn btn-ghost btn-sm"
          >
            <ArrowPathIcon :class="['h-4 w-4', isRefreshing && 'animate-spin']" />
            Refresh
          </button>
        </div>
      </div>

      <!-- Automatic Ruleset Update -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="9" /><path d="M12 7v5l3 2" /></svg>
          </span>
          <div class="pt">
            <b>Automatic Ruleset Update</b>
            <span>Let this agent periodically run suricata-update on a schedule</span>
          </div>
        </div>
        <div class="pnl-b">
          <div class="setrow" style="padding-top:0">
            <div class="si">
              <b>Enable Auto-Update</b>
              <span>Agent refreshes the ruleset automatically</span>
            </div>
            <AppSwitch v-model="config.auto_update_enabled" size="md" />
          </div>

          <div v-if="config.auto_update_enabled" class="fld">
            <label class="fl">Update frequency</label>
            <input
              v-model="config.auto_update_frequency"
              type="text"
              placeholder="1d"
              class="inp mono"
              style="max-width:160px"
            />
            <div class="fh">Units: m=minutes, h=hours, d=days, w=weeks, M=months, Y=years (e.g. 1d, 12h, 1w). Minimum 1m.</div>
          </div>

          <div v-if="config.auto_update_enabled" class="fld">
            <label class="fl">Update time</label>
            <input
              v-model="updateTime"
              type="time"
              class="inp mono"
              style="max-width:160px"
            />
            <div class="fh">Fixed nightly wall-clock time for daily-and-longer frequencies (e.g. 03:00) — survives reconnects, no longer reset like before. Ignored for sub-daily frequencies (m/h), which stay interval-based.</div>
          </div>

          <div class="btnrow">
            <button
              @click="saveAutoUpdate"
              :disabled="isSavingAutoUpdate"
              class="btn btn-primary btn-sm"
            >
              <CheckIcon class="h-4 w-4" />
              {{ isSavingAutoUpdate ? 'Saving...' : 'Save Auto-Update' }}
            </button>
          </div>
        </div>
      </div>

      <!-- Auto-Ban Configuration -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M12 3l8 4v5c0 4.5-3 7.5-8 9-5-1.5-8-4.5-8-9V7z" /></svg>
          </span>
          <div class="pt">
            <b>Auto-Ban Configuration</b>
            <span>Configure automatic IP banning based on alert severity</span>
          </div>
        </div>
        <div class="pnl-b">
          <!-- Auto-Ban Enable -->
          <div class="setrow" style="padding-top:0">
            <div class="si">
              <b>Enable Auto-Ban</b>
              <span>Automatically ban IPs triggering alerts</span>
            </div>
            <AppSwitch v-model="config.auto_ban_enabled" size="md" />
          </div>

          <!-- Severity-based Auto-Ban -->
          <div v-if="config.auto_ban_enabled">
            <div class="sevgrid">
              <!-- Critical -->
              <div class="sevcard">
                <div class="sh">
                  <b>Critical Alerts</b>
                  <AppSwitch v-model="config.auto_ban_critical" size="md" />
                </div>
                <input
                  v-model="config.ban_duration_critical"
                  type="text"
                  placeholder="168h"
                  class="inp mono"
                />
              </div>

              <!-- High -->
              <div class="sevcard">
                <div class="sh">
                  <b>High Severity</b>
                  <AppSwitch v-model="config.auto_ban_high" size="md" />
                </div>
                <input
                  v-model="config.ban_duration_high"
                  type="text"
                  placeholder="24h"
                  class="inp mono"
                />
              </div>

              <!-- Medium -->
              <div class="sevcard">
                <div class="sh">
                  <b>Medium Severity</b>
                  <AppSwitch v-model="config.auto_ban_medium" size="md" />
                </div>
                <input
                  v-model="config.ban_duration_medium"
                  type="text"
                  placeholder="4h"
                  class="inp mono"
                />
              </div>

              <!-- Low -->
              <div class="sevcard">
                <div class="sh">
                  <b>Low Severity</b>
                  <AppSwitch v-model="config.auto_ban_low" size="md" />
                </div>
                <input
                  v-model="config.ban_duration_low"
                  type="text"
                  placeholder="1h"
                  class="inp mono"
                />
              </div>
            </div>

            <!-- Category deny list: checked before severity -->
            <div class="fld">
              <label class="fl">Never auto-ban these categories</label>
              <textarea
                v-model="excludedCategoriesText"
                rows="3"
                placeholder="One category per line, e.g. Misc activity"
                class="inp mono"
              ></textarea>
              <div class="fh">Suricata categories that are still logged but never ban an IP, whatever their severity. One per line; leave empty to allow bans for every category.</div>
            </div>

            <!-- Threshold Configuration -->
            <div class="calc">
              <div class="ch">Alert Threshold Settings</div>
              <p style="font-size:12px;color:var(--fg-3);margin:0 0 12px">Ban IP after reaching alert threshold within time window</p>
              <div class="row2">
                <div class="fld" style="margin:0">
                  <label class="fl">Alert Count</label>
                  <div style="position:relative">
                    <input
                      v-model.number="config.threshold_count"
                      type="text"
                      placeholder="3"
                      class="inp mono"
                      style="padding-right:38px"
                      @input="validateThresholdCount"
                    />
                    <div style="position:absolute;inset:1px 1px 1px auto;display:flex;flex-direction:column;border-left:1px solid var(--line-2)">
                      <button
                        type="button"
                        @click="incrementThresholdCount"
                        style="flex:1;padding:0 8px;background:transparent;border:0;cursor:pointer;color:var(--fg-4)"
                      >
                        <ChevronUpIcon class="h-3 w-3" />
                      </button>
                      <button
                        type="button"
                        @click="decrementThresholdCount"
                        style="flex:1;padding:0 8px;background:transparent;border:0;border-top:1px solid var(--line-2);cursor:pointer;color:var(--fg-4)"
                      >
                        <ChevronDownIcon class="h-3 w-3" />
                      </button>
                    </div>
                  </div>
                  <div class="fh">Number of alerts to trigger ban</div>
                </div>
                <div class="fld" style="margin:0">
                  <label class="fl">Time Window</label>
                  <input
                    v-model="config.threshold_window"
                    type="text"
                    placeholder="5m"
                    class="inp mono"
                  />
                  <div class="fh">Time window for counting alerts (e.g., 5m, 1h)</div>
                </div>
              </div>
            </div>

            <!-- Whitelist Respect -->
            <div class="setrow">
              <div class="si">
                <b>Whitelist</b>
                <span>Whitelisted addresses raise no alerts and are never banned automatically</span>
              </div>
            </div>

            <!-- Save Button -->
            <div class="btnrow">
              <button
                @click="saveConfiguration"
                :disabled="isSaving"
                class="btn btn-primary btn-sm"
              >
                <CheckIcon class="h-4 w-4" />
                {{ isSaving ? 'Saving...' : 'Save Configuration' }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </template>

    <!-- Deployment Modal -->
    <SuricataDeploymentModal
      v-if="showDeploymentModal"
      :server-id="serverId"
      @close="showDeploymentModal = false"
      @deployed="handleDeployed"
    />

    <!-- Alert Detail Modal -->
    <SuricataAlertDetailModal
      v-if="selectedAlert"
      :alert="selectedAlert"
      :server-id="serverId"
      @close="selectedAlert = null"
    />
  </div>
</template>

<script>
import { tr } from '@/i18n'
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import {
  ShieldExclamationIcon,
  ArrowPathIcon,
  ArrowDownTrayIcon,
  PlayIcon,
  StopIcon,
  CheckIcon,
  BoltIcon,
  ExclamationTriangleIcon,
  CpuChipIcon,
  ServerIcon,
  ChevronUpIcon,
  ChevronDownIcon
} from '@heroicons/vue/24/outline'
import SuricataMetricCard from '@/components/security/SuricataMetricCard.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import SuricataDeploymentModal from '@/components/security/SuricataDeploymentModal.vue'
import {
  getSuricataStatus,
  controlSuricataService,
  updateSuricataConfig
} from '@/services/suricataApi'
import { useToast } from '@/composables/useToast'
import { apiErrorText } from '@/utils/apiErrorText'
import { useWebSocket } from '@/composables/useWebSocket'
import { apiRequest } from '@/config/api'
import AppTooltip from '@/components/ui/AppTooltip.vue'

export default {
  name: 'SuricataConfig',
  components: {
    ShieldExclamationIcon,
    ArrowPathIcon,
    ArrowDownTrayIcon,
    PlayIcon,
    StopIcon,
    CheckIcon,
    ChevronUpIcon,
    ChevronDownIcon,
    SuricataMetricCard,
    SuricataDeploymentModal,
    AppSwitch
  },
  props: {
    serverId: {
      type: String,
      required: true
    }
  },
  setup(props) {
    const route = useRoute()
    const { showToast } = useToast()
    const { on } = useWebSocket()

    const isLoading = ref(true)
    const isRefreshing = ref(false)
    const isControlling = ref(false)
    const isDeploying = ref(false)
    const isSaving = ref(false)
    const isSavingAutoUpdate = ref(false)
    const showDeploymentModal = ref(false)
    const isCheckingEngineUpdates = ref(false)
    const isCheckingRulesetUpdates = ref(false)
    const isUpdatingEngine = ref(false)
    const isUpdatingRuleset = ref(false)

    const updateInfo = ref({
      engine: {
        updateAvailable: false,
        availableVersion: null
      },
      ruleset: {
        updateAvailable: false
      }
    })

    const status = ref({
      installed: false,
      service_running: false,
      version: null,
      ruleset_version: null,
      interface: null,
      home_net: null,
      mode: 'ids',
      packets_per_second: 0,
      drop_rate: 0,
      cpu_usage: 0,
      memory_usage_mb: 0,
      rules_loaded: 0,
      rules_enabled: 0,
      alerts_critical: 0,
      alerts_high: 0,
      alerts_medium: 0,
      alerts_low: 0
    })

    const config = ref({
      auto_ban_enabled: false,
      auto_ban_critical: true,
      auto_ban_high: true,
      auto_ban_medium: false,
      auto_ban_low: false,
      ban_duration_critical: '168h',
      ban_duration_high: '24h',
      ban_duration_medium: '4h',
      ban_duration_low: '1h',
      threshold_count: 3,
      threshold_window: '5m',
      respect_crowdsec_whitelist: true,
      auto_ban_excluded_categories: ['Not Suspicious Traffic', 'Misc activity'],
      auto_update_enabled: false,
      auto_update_frequency: '1d',
      auto_update_hour: 3,
      auto_update_minute: 0
    })

    // The deny list is an array on the API and one category per line in the form.
    // Blank lines are dropped; the gateway trims and de-duplicates as well.
    const excludedCategoriesText = computed({
      get () {
        return (config.value.auto_ban_excluded_categories || []).join('\n')
      },
      set (val) {
        config.value.auto_ban_excluded_categories = String(val || '')
          .split('\n')
          .map(s => s.trim())
          .filter(Boolean)
      }
    })

    // Bridge the separate hour/minute ints to a native <input type="time"> value.
    const updateTime = computed({
      get () {
        const h = String(config.value.auto_update_hour ?? 3).padStart(2, '0')
        const m = String(config.value.auto_update_minute ?? 0).padStart(2, '0')
        return `${h}:${m}`
      },
      set (val) {
        const [h, m] = String(val || '').split(':')
        config.value.auto_update_hour = Math.min(23, Math.max(0, parseInt(h, 10) || 0))
        config.value.auto_update_minute = Math.min(59, Math.max(0, parseInt(m, 10) || 0))
      }
    })

    const fetchStatus = async () => {
      try {
        const response = await getSuricataStatus(props.serverId)
        if (response.status === 'success') {
          status.value = { ...status.value, ...response.data }

          // Load config from backend if available
          if (response.data.config) {
            config.value = {
              ...config.value,
              ...response.data.config
            }
          }
        }
      } catch (error) {
        console.error('Failed to fetch Suricata status:', error)
        showToast(tr('Failed to load Suricata status'), 'error')
      }
    }

    const refreshStatus = async () => {
      isRefreshing.value = true
      try {
        await fetchStatus()
        showToast(tr('Status refreshed successfully'), 'success')
      } finally {
        isRefreshing.value = false
      }
    }

    const SERVICE_DONE = { start: tr('Suricata is running'), stop: tr('Suricata is stopped'), restart: tr('Suricata was restarted') }
    const SERVICE_FAILED = { start: tr('Failed to start service'), stop: tr('Failed to stop service'), restart: tr('Failed to restart service') }
    const serviceControl = async (action) => {
      isControlling.value = true
      try {
        const response = await controlSuricataService(props.serverId, action)
        if (response.status === 'success') {
          // The site has confirmed it; its next status report follows later.
          status.value.service_running = action !== 'stop'
          showToast(SERVICE_DONE[action], 'success')
        }
      } catch (error) {
        showToast(apiErrorText(error) || SERVICE_FAILED[action], 'error')
      } finally {
        isControlling.value = false
      }
    }

    const openDeploymentModal = () => {
      showDeploymentModal.value = true
    }

    const handleDeployed = () => {
      showDeploymentModal.value = false
      fetchStatus()
      showToast(tr('Suricata deployed successfully'), 'success')
    }

    const saveConfiguration = async () => {
      isSaving.value = true
      try {
        const response = await updateSuricataConfig(props.serverId, config.value)
        if (response.status === 'success') {
          showToast(tr('Configuration saved successfully'), 'success')
        }
      } catch (error) {
        showToast(apiErrorText(error) || tr('Failed to save configuration'), 'error')
      } finally {
        isSaving.value = false
      }
    }

    // Save ONLY the auto-update fields so the agent reconfigures its timer
    // without touching the Suricata YAML (no engine restart).
    const saveAutoUpdate = async () => {
      isSavingAutoUpdate.value = true
      try {
        const response = await updateSuricataConfig(props.serverId, {
          auto_update_enabled: config.value.auto_update_enabled,
          auto_update_frequency: config.value.auto_update_frequency,
          auto_update_hour: config.value.auto_update_hour,
          auto_update_minute: config.value.auto_update_minute
        })
        if (response.status === 'success') {
          showToast(tr('Auto-update settings saved'), 'success')
        }
      } catch (error) {
        showToast(apiErrorText(error) || tr('Failed to save auto-update settings'), 'error')
      } finally {
        isSavingAutoUpdate.value = false
      }
    }

    // WebSocket subscriptions
    const unsubscribeStatus = on('suricata_status_update', (data) => {
      if (data.agent_id === props.serverId) {
        status.value = { ...status.value, ...data }
      }
    })

    let unsubscribers = []
    let left = false

    onMounted(async () => {
      isLoading.value = true
      try {
        await fetchStatus()
      } finally {
        isLoading.value = false
      }

      // WebSocket listeners for update check results
      const unsubscribeEngineCheck = on('suricata_check_update_result', (data) => {
        if (data.agent_id !== props.serverId) return

        isCheckingEngineUpdates.value = false
        const result = data.result || {}

        if (result.success === false) {
          showToast(result.error || tr('Failed to check for updates'), 'error')
          return
        }

        const checkResult = result.result || {}
        updateInfo.value.engine.updateAvailable = checkResult.update_available || false
        updateInfo.value.engine.availableVersion = checkResult.available_version || null

        if (checkResult.update_available) {
          showToast(tr('Update available: {0} → {1}', [checkResult.current_version, checkResult.available_version]), 'success')
        } else {
          showToast(tr('No update available - already on version {0}', [checkResult.current_version || tr('latest')]), 'success')
        }
      })

      const unsubscribeRulesetCheck = on('suricata_check_ruleset_update_result', (data) => {
        if (data.agent_id !== props.serverId) return

        isCheckingRulesetUpdates.value = false
        const result = data.result || {}

        if (result.success === false) {
          showToast(result.error || tr('Failed to check ruleset updates'), 'error')
          return
        }

        const checkResult = result.result || {}
        updateInfo.value.ruleset.updateAvailable = checkResult.update_available || false

        if (checkResult.update_available) {
          showToast(tr('Ruleset update available - current: {0}', [checkResult.current_version || tr('unknown')]), 'success')
        } else {
          showToast(tr('No ruleset update available - current: {0}', [checkResult.current_version || tr('up to date')]), 'success')
        }
      })

      const unsubscribeRulesetUpdate = on('suricata_update_rules_result', (data) => {
        if (data.agent_id !== props.serverId) return

        isUpdatingRuleset.value = false
        const result = data.result || {}

        if (result.success === false) {
          showToast(result.error || tr('Failed to update rulesets'), 'error')
          return
        }

        const updateResult = result.result || {}
        if (updateResult.files_updated) {
          showToast(tr('Rulesets updated: {0} → {1} (rules reloaded)', [updateResult.old_version || '?', updateResult.new_version || '?']), 'success')
        } else {
          showToast(tr('Rulesets already up to date ({0})', [updateResult.new_version || tr('latest')]), 'success')
        }

        // Refresh status to show new version
        setTimeout(async () => {
          await fetchStatus()
        }, 2000)
      })

      unsubscribers = [unsubscribeStatus, unsubscribeEngineCheck, unsubscribeRulesetCheck, unsubscribeRulesetUpdate]
      if (left) unsubscribers.forEach(unsubscribe => unsubscribe())
    })

    // Check for Suricata engine updates
    const checkEngineUpdates = async () => {
      isCheckingEngineUpdates.value = true
      try {
        const response = await apiRequest(`/api/v1/admin/suricata/check-update?agent_id=${props.serverId}`)
        if (response.status !== 'success') {
          showToast(tr('Failed to send check update command'), 'error')
          isCheckingEngineUpdates.value = false
        }
        // Result will be received via WebSocket
      } catch (error) {
        console.error('Failed to check for updates:', error)
        showToast(tr('Failed to check for updates: {0}', [error.message]), 'error')
        isCheckingEngineUpdates.value = false
      }
    }

    // Check for ruleset updates
    const checkRulesetUpdates = async () => {
      isCheckingRulesetUpdates.value = true
      try {
        const response = await apiRequest(`/api/v1/admin/suricata/check-ruleset-update?agent_id=${props.serverId}`)
        if (response.status !== 'success') {
          showToast(tr('Failed to send check ruleset update command'), 'error')
          isCheckingRulesetUpdates.value = false
        }
        // Result will be received via WebSocket
      } catch (error) {
        console.error('Failed to check ruleset updates:', error)
        showToast(tr('Failed to check ruleset updates: {0}', [error.message]), 'error')
        isCheckingRulesetUpdates.value = false
      }
    }

    // Perform Suricata engine update
    const performEngineUpdate = async () => {
      isUpdatingEngine.value = true
      try {
        const response = await apiRequest('/api/v1/admin/suricata/update', {
          method: 'POST',
          body: JSON.stringify({ agent_id: props.serverId })
        })
        if (response.status === 'success') {
          showToast(tr('Suricata engine update started'), 'success')
          // Reset update info
          updateInfo.value.engine.updateAvailable = false
          updateInfo.value.engine.availableVersion = null
          // Refresh status after delay
          setTimeout(async () => {
            await refreshStatus()
          }, 5000)
        }
      } catch (error) {
        console.error('Failed to update Suricata:', error)
        showToast(tr('Failed to update engine: {0}', [apiErrorText(error)]), 'error')
      } finally {
        isUpdatingEngine.value = false
      }
    }

    // Perform ruleset update
    const performRulesetUpdate = async () => {
      isUpdatingRuleset.value = true
      try {
        const response = await apiRequest('/api/v1/admin/suricata/update-rules', {
          method: 'POST',
          body: JSON.stringify({ agent_id: props.serverId })
        })
        if (response.status === 'success') {
          showToast(tr('Downloading rulesets and reloading Suricata...'), 'info')
          updateInfo.value.ruleset.updateAvailable = false
          // isUpdatingRuleset will be reset by WebSocket suricata_update_rules_result handler
        }
      } catch (error) {
        console.error('Failed to update rulesets:', error)
        showToast(tr('Failed to download rulesets: {0}', [apiErrorText(error)]), 'error')
        isUpdatingRuleset.value = false
      }
    }

    // Threshold count increment/decrement methods
    const incrementThresholdCount = () => {
      if (!config.value.threshold_count) {
        config.value.threshold_count = 1
      } else if (config.value.threshold_count < 100) {
        config.value.threshold_count++
      }
    }

    const decrementThresholdCount = () => {
      if (!config.value.threshold_count) {
        config.value.threshold_count = 1
      } else if (config.value.threshold_count > 1) {
        config.value.threshold_count--
      }
    }

    const validateThresholdCount = (event) => {
      const value = parseInt(event.target.value)
      if (isNaN(value) || value < 1) {
        config.value.threshold_count = 1
      } else if (value > 100) {
        config.value.threshold_count = 100
      } else {
        config.value.threshold_count = value
      }
    }

    onUnmounted(() => {
      left = true
      unsubscribers.forEach(unsubscribe => unsubscribe())
    })

    return {
      isLoading,
      isRefreshing,
      isControlling,
      isDeploying,
      isSaving,
      isSavingAutoUpdate,
      showDeploymentModal,
      isCheckingEngineUpdates,
      isCheckingRulesetUpdates,
      isUpdatingEngine,
      isUpdatingRuleset,
      updateInfo,
      status,
      config,
      updateTime,
      excludedCategoriesText,
      refreshStatus,
      serviceControl,
      openDeploymentModal,
      handleDeployed,
      saveConfiguration,
      saveAutoUpdate,
      checkEngineUpdates,
      checkRulesetUpdates,
      performEngineUpdate,
      performRulesetUpdate,
      incrementThresholdCount,
      decrementThresholdCount,
      validateThresholdCount
    }
  }
}
</script>

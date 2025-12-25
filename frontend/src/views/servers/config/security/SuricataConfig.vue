<template>
  <div class="space-y-6">
    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-secondary-600"></div>
    </div>

    <template v-else>
      <!-- Suricata Status Header -->
      <div class="bg-white dark:bg-gray-800 shadow-sm rounded-xl border border-gray-200 dark:border-gray-700 overflow-hidden">
        <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-4">
              <div class="p-3 bg-secondary-50 dark:bg-secondary-900/30 rounded-lg">
                <ShieldExclamationIcon class="h-8 w-8 text-secondary-600 dark:text-secondary-400" />
              </div>
              <div>
                <h3 class="text-xl font-bold text-gray-900 dark:text-white">Suricata IDS/IPS</h3>
                <p class="text-sm text-gray-500 dark:text-gray-400">Deep packet inspection with signature-based threat detection</p>
              </div>
            </div>
            <div class="flex items-center space-x-3">
              <!-- Service Status Badge -->
              <span
                :class="[
                  status.service_running
                    ? 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-300 ring-2 ring-success-500 dark:ring-success-600'
                    : 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-300 ring-2 ring-gray-400 dark:ring-gray-600',
                  'inline-flex items-center px-4 py-2 rounded-full text-sm font-semibold'
                ]"
              >
                <span class="w-2.5 h-2.5 mr-2 rounded-full animate-pulse" :class="status.service_running ? 'bg-success-600 dark:bg-success-400' : 'bg-gray-500 dark:bg-gray-400'"></span>
                {{ status.service_running ? 'Service Active' : 'Service Inactive' }}
              </span>

              <!-- Service Control Buttons -->
              <div class="flex items-center space-x-2">
                <!-- Deploy Button -->
                <button
                  v-if="!status.installed"
                  @click="openDeploymentModal"
                  :disabled="isDeploying"
                  class="inline-flex items-center px-4 py-2 text-sm font-semibold text-white bg-gradient-to-r from-secondary-600 to-pink-600 hover:from-secondary-700 hover:to-pink-700 disabled:from-gray-600 disabled:to-gray-600 rounded-lg shadow-lg transition-all transform hover:scale-105"
                >
                  <ArrowPathIcon :class="['h-5 w-5 mr-2', isDeploying && 'animate-spin']" />
                  {{ isDeploying ? 'Deploying...' : 'Deploy Suricata' }}
                </button>

                <!-- Service Control Buttons -->
                <template v-if="status.installed">
                  <button
                    v-if="!status.service_running"
                    @click="serviceControl('start')"
                    :disabled="isControlling"
                    class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-white bg-success-600 hover:bg-success-700 disabled:bg-gray-600 rounded-lg transition-colors"
                  >
                    <PlayIcon class="h-4 w-4 mr-1" />
                    Start
                  </button>
                  <button
                    v-if="status.service_running"
                    @click="serviceControl('stop')"
                    :disabled="isControlling"
                    class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-white bg-error-600 hover:bg-error-700 disabled:bg-gray-600 rounded-lg transition-colors"
                  >
                    <StopIcon class="h-4 w-4 mr-1" />
                    Stop
                  </button>
                  <button
                    @click="serviceControl('restart')"
                    :disabled="isControlling"
                    class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-white bg-warning-600 hover:bg-warning-700 disabled:bg-gray-600 rounded-lg transition-colors"
                  >
                    <ArrowPathIcon :class="['h-4 w-4 mr-1', isControlling && 'animate-spin']" />
                    Restart
                  </button>
                </template>
              </div>
            </div>
          </div>
        </div>

        <!-- Service Info -->
        <div class="px-6 py-4 bg-gray-50 dark:bg-gray-900/50 border-t border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-8">
              <!-- Mode -->
              <div class="text-sm">
                <span class="text-gray-500 dark:text-gray-400">Mode:</span>
                <span class="ml-2 font-semibold text-gray-900 dark:text-white uppercase">{{ status.mode || 'N/A' }}</span>
              </div>

              <!-- Version Info Stack -->
              <div class="flex items-center space-x-3">
                <div class="space-y-1">
                  <div class="flex items-center text-sm">
                    <span class="text-gray-500 dark:text-gray-400">Engine:</span>
                    <span class="ml-2 font-semibold text-gray-900 dark:text-white">{{ status.version || 'Unknown' }}</span>
                  </div>
                  <div class="flex items-center text-sm">
                    <span class="text-gray-500 dark:text-gray-400">Ruleset:</span>
                    <span class="ml-2 font-semibold text-gray-900 dark:text-white">{{ status.ruleset_version || 'Unknown' }}</span>
                  </div>
                </div>

                <!-- Update Buttons -->
                <div class="flex flex-col space-y-1">
                  <button
                    v-if="updateInfo.engine.updateAvailable"
                    @click="performEngineUpdate"
                    :disabled="isUpdatingEngine"
                    class="inline-flex items-center px-2 py-0.5 text-xs font-medium text-white bg-info-600 hover:bg-info-700 disabled:bg-gray-600 rounded transition-colors"
                  >
                    <ArrowPathIcon :class="['h-3 w-3 mr-1', isUpdatingEngine && 'animate-spin']" />
                    Update to {{ updateInfo.engine.availableVersion }}
                  </button>
                  <button
                    v-if="updateInfo.ruleset.updateAvailable"
                    @click="performRulesetUpdate"
                    :disabled="isUpdatingRuleset"
                    class="inline-flex items-center px-2 py-0.5 text-xs font-medium text-white bg-secondary-600 hover:bg-secondary-700 disabled:bg-gray-600 rounded transition-colors"
                  >
                    <ArrowPathIcon :class="['h-3 w-3 mr-1', isUpdatingRuleset && 'animate-spin']" />
                    Update Available
                  </button>
                </div>
              </div>
            </div>

            <!-- Action Buttons -->
            <div class="flex items-center space-x-2">
              <button
                @click="checkEngineUpdates"
                :disabled="isCheckingEngineUpdates"
                class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-gray-700 dark:text-gray-300 hover:text-gray-900 dark:hover:text-white bg-white dark:bg-gray-800 rounded-lg border border-gray-300 dark:border-gray-600 hover:border-gray-400 dark:hover:border-gray-500 transition-colors"
                title="Check for Suricata engine updates"
              >
                <ArrowPathIcon :class="['h-4 w-4 mr-2', isCheckingEngineUpdates && 'animate-spin']" />
                Check Engine
              </button>
              <button
                @click="checkRulesetUpdates"
                :disabled="isCheckingRulesetUpdates"
                class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-gray-700 dark:text-gray-300 hover:text-gray-900 dark:hover:text-white bg-white dark:bg-gray-800 rounded-lg border border-gray-300 dark:border-gray-600 hover:border-gray-400 dark:hover:border-gray-500 transition-colors"
                title="Check for ruleset updates"
              >
                <ArrowPathIcon :class="['h-4 w-4 mr-2', isCheckingRulesetUpdates && 'animate-spin']" />
                Check Ruleset
              </button>
              <button
                @click="refreshStatus"
                :disabled="isRefreshing"
                class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700 disabled:opacity-50 rounded-lg transition-colors"
              >
                <ArrowPathIcon :class="['h-4 w-4 mr-1.5', isRefreshing && 'animate-spin']" />
                Refresh
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Configuration Section -->
      <div class="bg-white dark:bg-gray-800 shadow-sm rounded-xl border border-gray-200 dark:border-gray-700">
        <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
          <h4 class="text-lg font-semibold text-gray-900 dark:text-white">Auto-Ban Configuration</h4>
          <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">Configure automatic IP banning based on alert severity</p>
        </div>
        <div class="p-6 space-y-6">
          <!-- Auto-Ban Enable -->
          <div class="flex items-center justify-between">
            <div>
              <label class="text-sm font-medium text-gray-900 dark:text-white">Enable Auto-Ban</label>
              <p class="text-sm text-gray-500 dark:text-gray-400">Automatically ban IPs triggering alerts</p>
            </div>
            <button
              @click="config.auto_ban_enabled = !config.auto_ban_enabled"
              :class="[
                config.auto_ban_enabled ? 'bg-secondary-600' : 'bg-gray-200 dark:bg-gray-700',
                'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-secondary-600 focus:ring-offset-2'
              ]"
            >
              <span
                :class="[
                  config.auto_ban_enabled ? 'translate-x-5' : 'translate-x-0',
                  'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                ]"
              />
            </button>
          </div>

          <!-- Severity-based Auto-Ban -->
          <div v-if="config.auto_ban_enabled" class="space-y-4">
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <!-- Critical -->
              <div class="flex items-center justify-between p-4 bg-gray-50 dark:bg-gray-900/50 rounded-lg">
                <div>
                  <span class="text-sm font-medium text-gray-900 dark:text-white">Critical Alerts</span>
                  <input
                    v-model="config.ban_duration_critical"
                    type="text"
                    placeholder="168h"
                    class="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-800 text-sm"
                  />
                </div>
                <input type="checkbox" v-model="config.auto_ban_critical" class="h-4 w-4 text-secondary-600 rounded" />
              </div>

              <!-- High -->
              <div class="flex items-center justify-between p-4 bg-gray-50 dark:bg-gray-900/50 rounded-lg">
                <div>
                  <span class="text-sm font-medium text-gray-900 dark:text-white">High Severity</span>
                  <input
                    v-model="config.ban_duration_high"
                    type="text"
                    placeholder="24h"
                    class="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-800 text-sm"
                  />
                </div>
                <input type="checkbox" v-model="config.auto_ban_high" class="h-4 w-4 text-secondary-600 rounded" />
              </div>

              <!-- Medium -->
              <div class="flex items-center justify-between p-4 bg-gray-50 dark:bg-gray-900/50 rounded-lg">
                <div>
                  <span class="text-sm font-medium text-gray-900 dark:text-white">Medium Severity</span>
                  <input
                    v-model="config.ban_duration_medium"
                    type="text"
                    placeholder="4h"
                    class="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-800 text-sm"
                  />
                </div>
                <input type="checkbox" v-model="config.auto_ban_medium" class="h-4 w-4 text-secondary-600 rounded" />
              </div>

              <!-- Low -->
              <div class="flex items-center justify-between p-4 bg-gray-50 dark:bg-gray-900/50 rounded-lg">
                <div>
                  <span class="text-sm font-medium text-gray-900 dark:text-white">Low Severity</span>
                  <input
                    v-model="config.ban_duration_low"
                    type="text"
                    placeholder="1h"
                    class="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-800 text-sm"
                  />
                </div>
                <input type="checkbox" v-model="config.auto_ban_low" class="h-4 w-4 text-secondary-600 rounded" />
              </div>
            </div>

            <!-- Threshold Configuration -->
            <div class="p-4 bg-warning-50 dark:bg-warning-900/20 rounded-lg border border-warning-200 dark:border-warning-800">
              <div class="flex items-start space-x-3">
                <ExclamationTriangleIcon class="h-5 w-5 text-warning-600 dark:text-warning-400 flex-shrink-0 mt-0.5" />
                <div class="flex-1">
                  <h5 class="text-sm font-semibold text-gray-900 dark:text-white mb-2">Alert Threshold Settings</h5>
                  <p class="text-xs text-gray-600 dark:text-gray-400 mb-3">Ban IP after reaching alert threshold within time window</p>
                  <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                    <div>
                      <label class="block text-xs font-medium text-gray-700 dark:text-gray-300 mb-1">Alert Count</label>
                      <div class="relative">
                        <input
                          v-model.number="config.threshold_count"
                          type="text"
                          placeholder="3"
                          class="block w-full pr-12 rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-800 text-sm focus:ring-2 focus:ring-secondary-500 focus:border-secondary-500"
                          @input="validateThresholdCount"
                        />
                        <div class="absolute inset-y-0 right-0 flex flex-col border-l border-gray-300 dark:border-gray-600">
                          <button
                            type="button"
                            @click="incrementThresholdCount"
                            class="flex-1 px-2 hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors rounded-tr-md"
                          >
                            <ChevronUpIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
                          </button>
                          <button
                            type="button"
                            @click="decrementThresholdCount"
                            class="flex-1 px-2 hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors rounded-br-md border-t border-gray-300 dark:border-gray-600"
                          >
                            <ChevronDownIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
                          </button>
                        </div>
                      </div>
                      <p class="text-xs text-gray-500 dark:text-gray-400 mt-1">Number of alerts to trigger ban</p>
                    </div>
                    <div>
                      <label class="block text-xs font-medium text-gray-700 dark:text-gray-300 mb-1">Time Window</label>
                      <input
                        v-model="config.threshold_window"
                        type="text"
                        placeholder="5m"
                        class="block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-800 text-sm"
                      />
                      <p class="text-xs text-gray-500 dark:text-gray-400 mt-1">Time window for counting alerts (e.g., 5m, 1h)</p>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- Whitelist Respect -->
            <div class="flex items-center justify-between p-4 bg-info-50 dark:bg-info-900/20 rounded-lg">
              <div>
                <label class="text-sm font-medium text-gray-900 dark:text-white">Respect CrowdSec Whitelist</label>
                <p class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">Skip auto-ban for whitelisted IPs</p>
              </div>
              <input type="checkbox" v-model="config.respect_crowdsec_whitelist" class="h-4 w-4 text-secondary-600 rounded" />
            </div>

            <!-- Save Button -->
            <div class="flex justify-end">
              <button
                @click="saveConfiguration"
                :disabled="isSaving"
                class="inline-flex items-center px-4 py-2 text-sm font-semibold text-white bg-secondary-600 hover:bg-secondary-700 disabled:bg-gray-600 rounded-lg transition-colors"
              >
                <CheckIcon class="h-4 w-4 mr-2" />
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
import SuricataDeploymentModal from '@/components/security/SuricataDeploymentModal.vue'
import {
  getSuricataStatus,
  controlSuricataService,
  updateSuricataConfig
} from '@/services/suricataApi'
import { useToast } from '@/composables/useToast'
import { useWebSocket } from '@/composables/useWebSocket'
import { apiRequest } from '@/config/api'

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
    SuricataDeploymentModal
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
      respect_crowdsec_whitelist: true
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
        showToast('Failed to load Suricata status', 'error')
      }
    }

    const refreshStatus = async () => {
      isRefreshing.value = true
      try {
        await fetchStatus()
        showToast('Status refreshed successfully', 'success')
      } finally {
        isRefreshing.value = false
      }
    }

    const serviceControl = async (action) => {
      isControlling.value = true
      try {
        const response = await controlSuricataService(props.serverId, action)
        if (response.status === 'success') {
          showToast(`Service ${action}ed successfully`, 'success')
          setTimeout(() => fetchStatus(), 2000)
        }
      } catch (error) {
        showToast(`Failed to ${action} service`, 'error')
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
      showToast('Suricata deployed successfully', 'success')
    }

    const saveConfiguration = async () => {
      isSaving.value = true
      try {
        const response = await updateSuricataConfig(props.serverId, config.value)
        if (response.status === 'success') {
          showToast('Configuration saved successfully', 'success')
        }
      } catch (error) {
        showToast('Failed to save configuration', 'error')
      } finally {
        isSaving.value = false
      }
    }

    // WebSocket subscriptions
    const unsubscribeStatus = on('suricata_status_update', (data) => {
      if (data.agent_id === props.serverId) {
        status.value = { ...status.value, ...data }
      }
    })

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
          showToast(result.error || 'Failed to check for updates', 'error')
          return
        }

        const checkResult = result.result || {}
        updateInfo.value.engine.updateAvailable = checkResult.update_available || false
        updateInfo.value.engine.availableVersion = checkResult.available_version || null

        if (checkResult.update_available) {
          showToast(`Update available: ${checkResult.current_version} → ${checkResult.available_version}`, 'success')
        } else {
          showToast(`No update available - already on version ${checkResult.current_version || 'latest'}`, 'success')
        }
      })

      const unsubscribeRulesetCheck = on('suricata_check_ruleset_update_result', (data) => {
        if (data.agent_id !== props.serverId) return

        isCheckingRulesetUpdates.value = false
        const result = data.result || {}

        if (result.success === false) {
          showToast(result.error || 'Failed to check ruleset updates', 'error')
          return
        }

        const checkResult = result.result || {}
        updateInfo.value.ruleset.updateAvailable = checkResult.update_available || false

        if (checkResult.update_available) {
          showToast(`Ruleset update available - current: ${checkResult.current_version || 'unknown'}`, 'success')
        } else {
          showToast(`No ruleset update available - current: ${checkResult.current_version || 'up to date'}`, 'success')
        }
      })

      // Store unsubscribe functions for cleanup
      window._suricataUnsubscribers = {
        status: unsubscribeStatus,
        engineCheck: unsubscribeEngineCheck,
        rulesetCheck: unsubscribeRulesetCheck
      }
    })

    // Check for Suricata engine updates
    const checkEngineUpdates = async () => {
      isCheckingEngineUpdates.value = true
      try {
        const response = await apiRequest(`/api/v1/admin/suricata/check-update?agent_id=${props.serverId}`)
        if (response.status !== 'success') {
          showToast('Failed to send check update command', 'error')
          isCheckingEngineUpdates.value = false
        }
        // Result will be received via WebSocket
      } catch (error) {
        console.error('Failed to check for updates:', error)
        showToast(`Failed to check for updates: ${error.message}`, 'error')
        isCheckingEngineUpdates.value = false
      }
    }

    // Check for ruleset updates
    const checkRulesetUpdates = async () => {
      isCheckingRulesetUpdates.value = true
      try {
        const response = await apiRequest(`/api/v1/admin/suricata/check-ruleset-update?agent_id=${props.serverId}`)
        if (response.status !== 'success') {
          showToast('Failed to send check ruleset update command', 'error')
          isCheckingRulesetUpdates.value = false
        }
        // Result will be received via WebSocket
      } catch (error) {
        console.error('Failed to check ruleset updates:', error)
        showToast(`Failed to check ruleset updates: ${error.message}`, 'error')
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
          showToast('Suricata engine update started', 'success')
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
        showToast(`Failed to update engine: ${error.message}`, 'error')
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
          showToast('Downloading latest ET Open rulesets', 'success')
          // Reset update info
          updateInfo.value.ruleset.updateAvailable = false
          // Refresh status after delay
          setTimeout(async () => {
            await refreshStatus()
          }, 8000)
        }
      } catch (error) {
        console.error('Failed to update rulesets:', error)
        showToast(`Failed to download rulesets: ${error.message}`, 'error')
      } finally {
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
      // Cleanup all WebSocket subscriptions
      if (window._suricataUnsubscribers) {
        window._suricataUnsubscribers.status()
        window._suricataUnsubscribers.engineCheck()
        window._suricataUnsubscribers.rulesetCheck()
        delete window._suricataUnsubscribers
      }
    })

    return {
      isLoading,
      isRefreshing,
      isControlling,
      isDeploying,
      isSaving,
      showDeploymentModal,
      isCheckingEngineUpdates,
      isCheckingRulesetUpdates,
      isUpdatingEngine,
      isUpdatingRuleset,
      updateInfo,
      status,
      config,
      refreshStatus,
      serviceControl,
      openDeploymentModal,
      handleDeployed,
      saveConfiguration,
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

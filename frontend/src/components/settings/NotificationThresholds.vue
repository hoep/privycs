<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
    <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
      <div class="flex items-center justify-between">
        <div class="flex items-center space-x-3">
          <div class="w-10 h-10 bg-gradient-to-br from-violet-500 to-secondary-600 rounded-lg flex items-center justify-center">
            <AdjustmentsHorizontalIcon class="w-5 h-5 text-white" />
          </div>
          <div>
            <h2 class="text-lg font-semibold text-gray-900 dark:text-white">Notification Thresholds</h2>
            <p class="text-sm text-gray-600 dark:text-gray-400">Configure when alerts are triggered and how often you receive them</p>
          </div>
        </div>
      </div>
    </div>

    <div class="px-6 py-6">
      <!-- Loading State -->
      <div v-if="isLoading" class="flex items-center justify-center py-8">
        <svg class="animate-spin h-8 w-8 text-primary-600" fill="none" viewBox="0 0 24 24">
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
        </svg>
      </div>

      <div v-else class="space-y-6">
        <!-- Preset Selection -->
        <div>
          <label class="block text-sm font-medium text-gray-900 dark:text-white mb-2">Quick Preset</label>
          <div class="grid grid-cols-3 gap-3">
            <button
              v-for="preset in presets"
              :key="preset.name"
              @click="applyPreset(preset.name)"
              :disabled="isApplyingPreset"
              class="relative flex flex-col items-center p-4 rounded-lg border-2 transition-all"
              :class="[
                thresholds.preset_name === preset.name
                  ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                  : 'border-gray-200 dark:border-gray-700 hover:border-gray-300 dark:hover:border-gray-600',
                isApplyingPreset ? 'opacity-50 cursor-not-allowed' : 'cursor-pointer'
              ]"
            >
              <component :is="preset.icon" class="w-6 h-6 text-gray-600 dark:text-gray-300 mb-1" />
              <span class="text-sm font-medium text-gray-900 dark:text-white">{{ preset.label }}</span>
              <span class="text-xs text-gray-500 dark:text-gray-400 text-center mt-1">{{ preset.description }}</span>
            </button>
          </div>
        </div>

        <!-- Collapsible Sections -->
        <div class="space-y-4">
          <!-- Agent & Gateway -->
          <div class="border border-gray-200 dark:border-gray-700 rounded-lg">
            <button
              @click="toggleSection('agent')"
              class="w-full flex items-center justify-between px-4 py-3 text-left"
            >
              <div class="flex items-center space-x-3">
                <ServerIcon class="w-5 h-5 text-gray-500 dark:text-gray-400" />
                <span class="font-medium text-gray-900 dark:text-white">Agent & Gateway</span>
              </div>
              <ChevronDownIcon
                class="w-5 h-5 text-gray-500 transition-transform"
                :class="{ 'rotate-180': openSections.agent }"
              />
            </button>
            <div v-show="openSections.agent" class="px-4 pb-4 space-y-4">
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm text-gray-700 dark:text-gray-300 mb-1">Disconnect Threshold</label>
                  <div class="flex items-center space-x-2">
                    <input
                      type="range"
                      v-model.number="thresholds.agent_disconnect_threshold_seconds"
                      min="10"
                      max="600"
                      step="10"
                      class="w-full h-2 bg-gray-200 dark:bg-gray-700 rounded-lg appearance-none cursor-pointer accent-primary-600"
                    />
                    <span class="text-sm text-gray-600 dark:text-gray-400 w-16 text-right">{{ thresholds.agent_disconnect_threshold_seconds }}s</span>
                  </div>
                </div>
                <div>
                  <label class="block text-sm text-gray-700 dark:text-gray-300 mb-1">Reconnect Cooldown</label>
                  <div class="flex items-center space-x-2">
                    <input
                      type="range"
                      v-model.number="thresholds.agent_reconnect_cooldown_seconds"
                      min="60"
                      max="3600"
                      step="60"
                      class="w-full h-2 bg-gray-200 dark:bg-gray-700 rounded-lg appearance-none cursor-pointer accent-primary-600"
                    />
                    <span class="text-sm text-gray-600 dark:text-gray-400 w-16 text-right">{{ formatDuration(thresholds.agent_reconnect_cooldown_seconds) }}</span>
                  </div>
                </div>
              </div>
              <div class="flex items-center justify-between p-3 bg-gray-50 dark:bg-gray-900/50 rounded-lg">
                <div>
                  <span class="text-sm font-medium text-gray-900 dark:text-white">Flap Protection</span>
                  <p class="text-xs text-gray-500 dark:text-gray-400">Suppress rapid connect/disconnect alerts</p>
                </div>
                <button
                  type="button"
                  @click="thresholds.agent_flap_protection_enabled = !thresholds.agent_flap_protection_enabled"
                  :class="[
                    thresholds.agent_flap_protection_enabled ? 'bg-primary-600' : 'bg-gray-200 dark:bg-gray-700',
                    'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full transition-colors'
                  ]"
                >
                  <span
                    :class="[
                      thresholds.agent_flap_protection_enabled ? 'translate-x-5' : 'translate-x-0',
                      'pointer-events-none inline-block h-5 w-5 mt-0.5 ml-0.5 transform rounded-full bg-white shadow transition'
                    ]"
                  />
                </button>
              </div>
              <div v-if="thresholds.agent_flap_protection_enabled" class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm text-gray-700 dark:text-gray-300 mb-1">Flap Window</label>
                  <div class="flex items-center space-x-2">
                    <input
                      type="range"
                      v-model.number="thresholds.agent_flap_window_seconds"
                      min="60"
                      max="1800"
                      step="60"
                      class="w-full h-2 bg-gray-200 dark:bg-gray-700 rounded-lg appearance-none cursor-pointer accent-primary-600"
                    />
                    <span class="text-sm text-gray-600 dark:text-gray-400 w-16 text-right">{{ formatDuration(thresholds.agent_flap_window_seconds) }}</span>
                  </div>
                </div>
                <div>
                  <label class="block text-sm text-gray-700 dark:text-gray-300 mb-1">Flap Threshold</label>
                  <div class="flex items-center space-x-2">
                    <input
                      type="range"
                      v-model.number="thresholds.agent_flap_threshold_count"
                      min="2"
                      max="20"
                      step="1"
                      class="w-full h-2 bg-gray-200 dark:bg-gray-700 rounded-lg appearance-none cursor-pointer accent-primary-600"
                    />
                    <span class="text-sm text-gray-600 dark:text-gray-400 w-20 text-right">{{ thresholds.agent_flap_threshold_count }} changes</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- VPN Metrics -->
          <div class="border border-gray-200 dark:border-gray-700 rounded-lg">
            <button
              @click="toggleSection('vpn')"
              class="w-full flex items-center justify-between px-4 py-3 text-left"
            >
              <div class="flex items-center space-x-3">
                <GlobeAltIcon class="w-5 h-5 text-gray-500 dark:text-gray-400" />
                <span class="font-medium text-gray-900 dark:text-white">VPN Metrics</span>
              </div>
              <ChevronDownIcon
                class="w-5 h-5 text-gray-500 transition-transform"
                :class="{ 'rotate-180': openSections.vpn }"
              />
            </button>
            <div v-show="openSections.vpn" class="px-4 pb-4 space-y-4">
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm text-gray-700 dark:text-gray-300 mb-1">Stale Metrics Threshold</label>
                  <div class="flex items-center space-x-2">
                    <input
                      type="range"
                      v-model.number="thresholds.vpn_metrics_stale_threshold_seconds"
                      min="10"
                      max="600"
                      step="10"
                      class="w-full h-2 bg-gray-200 dark:bg-gray-700 rounded-lg appearance-none cursor-pointer accent-primary-600"
                    />
                    <span class="text-sm text-gray-600 dark:text-gray-400 w-16 text-right">{{ thresholds.vpn_metrics_stale_threshold_seconds }}s</span>
                  </div>
                </div>
                <div>
                  <label class="block text-sm text-gray-700 dark:text-gray-300 mb-1">Failure Count</label>
                  <div class="flex items-center space-x-2">
                    <input
                      type="range"
                      v-model.number="thresholds.vpn_metrics_failure_count"
                      min="1"
                      max="20"
                      step="1"
                      class="w-full h-2 bg-gray-200 dark:bg-gray-700 rounded-lg appearance-none cursor-pointer accent-primary-600"
                    />
                    <span class="text-sm text-gray-600 dark:text-gray-400 w-20 text-right">{{ thresholds.vpn_metrics_failure_count }} fails</span>
                  </div>
                </div>
                <div>
                  <label class="block text-sm text-gray-700 dark:text-gray-300 mb-1">High Latency Threshold</label>
                  <div class="flex items-center space-x-2">
                    <input
                      type="range"
                      v-model.number="thresholds.vpn_high_latency_threshold_ms"
                      min="10"
                      max="1000"
                      step="10"
                      class="w-full h-2 bg-gray-200 dark:bg-gray-700 rounded-lg appearance-none cursor-pointer accent-primary-600"
                    />
                    <span class="text-sm text-gray-600 dark:text-gray-400 w-16 text-right">{{ thresholds.vpn_high_latency_threshold_ms }}ms</span>
                  </div>
                </div>
                <div>
                  <label class="block text-sm text-gray-700 dark:text-gray-300 mb-1">Packet Loss Threshold</label>
                  <div class="flex items-center space-x-2">
                    <input
                      type="range"
                      v-model.number="thresholds.vpn_packet_loss_threshold_percent"
                      min="1"
                      max="50"
                      step="1"
                      class="w-full h-2 bg-gray-200 dark:bg-gray-700 rounded-lg appearance-none cursor-pointer accent-primary-600"
                    />
                    <span class="text-sm text-gray-600 dark:text-gray-400 w-12 text-right">{{ thresholds.vpn_packet_loss_threshold_percent }}%</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Certificates -->
          <div class="border border-gray-200 dark:border-gray-700 rounded-lg">
            <button
              @click="toggleSection('cert')"
              class="w-full flex items-center justify-between px-4 py-3 text-left"
            >
              <div class="flex items-center space-x-3">
                <ShieldCheckIcon class="w-5 h-5 text-gray-500 dark:text-gray-400" />
                <span class="font-medium text-gray-900 dark:text-white">Certificates</span>
              </div>
              <ChevronDownIcon
                class="w-5 h-5 text-gray-500 transition-transform"
                :class="{ 'rotate-180': openSections.cert }"
              />
            </button>
            <div v-show="openSections.cert" class="px-4 pb-4 space-y-4">
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm text-gray-700 dark:text-gray-300 mb-1">Warning (days before expiry)</label>
                  <div class="flex items-center space-x-2">
                    <input
                      type="range"
                      v-model.number="thresholds.cert_warning_days"
                      min="1"
                      max="365"
                      step="1"
                      class="w-full h-2 bg-gray-200 dark:bg-gray-700 rounded-lg appearance-none cursor-pointer accent-primary-600"
                    />
                    <span class="text-sm text-gray-600 dark:text-gray-400 w-16 text-right">{{ thresholds.cert_warning_days }}d</span>
                  </div>
                </div>
                <div>
                  <label class="block text-sm text-gray-700 dark:text-gray-300 mb-1">Critical (days before expiry)</label>
                  <div class="flex items-center space-x-2">
                    <input
                      type="range"
                      v-model.number="thresholds.cert_critical_days"
                      min="1"
                      max="90"
                      step="1"
                      class="w-full h-2 bg-gray-200 dark:bg-gray-700 rounded-lg appearance-none cursor-pointer accent-primary-600"
                    />
                    <span class="text-sm text-gray-600 dark:text-gray-400 w-16 text-right">{{ thresholds.cert_critical_days }}d</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- System Resources -->
          <div class="border border-gray-200 dark:border-gray-700 rounded-lg">
            <button
              @click="toggleSection('system')"
              class="w-full flex items-center justify-between px-4 py-3 text-left"
            >
              <div class="flex items-center space-x-3">
                <CpuChipIcon class="w-5 h-5 text-gray-500 dark:text-gray-400" />
                <span class="font-medium text-gray-900 dark:text-white">System Resources</span>
              </div>
              <ChevronDownIcon
                class="w-5 h-5 text-gray-500 transition-transform"
                :class="{ 'rotate-180': openSections.system }"
              />
            </button>
            <div v-show="openSections.system" class="px-4 pb-4 space-y-4">
              <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
                <div>
                  <label class="block text-sm text-gray-700 dark:text-gray-300 mb-1">CPU Warning</label>
                  <div class="flex items-center space-x-2">
                    <input
                      type="range"
                      v-model.number="thresholds.cpu_warning_threshold_percent"
                      min="50"
                      max="99"
                      step="1"
                      class="w-full h-2 bg-gray-200 dark:bg-gray-700 rounded-lg appearance-none cursor-pointer accent-primary-600"
                    />
                    <span class="text-sm text-gray-600 dark:text-gray-400 w-12 text-right">{{ thresholds.cpu_warning_threshold_percent }}%</span>
                  </div>
                </div>
                <div>
                  <label class="block text-sm text-gray-700 dark:text-gray-300 mb-1">Memory Warning</label>
                  <div class="flex items-center space-x-2">
                    <input
                      type="range"
                      v-model.number="thresholds.memory_warning_threshold_percent"
                      min="50"
                      max="99"
                      step="1"
                      class="w-full h-2 bg-gray-200 dark:bg-gray-700 rounded-lg appearance-none cursor-pointer accent-primary-600"
                    />
                    <span class="text-sm text-gray-600 dark:text-gray-400 w-12 text-right">{{ thresholds.memory_warning_threshold_percent }}%</span>
                  </div>
                </div>
                <div>
                  <label class="block text-sm text-gray-700 dark:text-gray-300 mb-1">Disk Warning</label>
                  <div class="flex items-center space-x-2">
                    <input
                      type="range"
                      v-model.number="thresholds.disk_warning_threshold_percent"
                      min="50"
                      max="99"
                      step="1"
                      class="w-full h-2 bg-gray-200 dark:bg-gray-700 rounded-lg appearance-none cursor-pointer accent-primary-600"
                    />
                    <span class="text-sm text-gray-600 dark:text-gray-400 w-12 text-right">{{ thresholds.disk_warning_threshold_percent }}%</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- General Settings -->
          <div class="border border-gray-200 dark:border-gray-700 rounded-lg">
            <button
              @click="toggleSection('general')"
              class="w-full flex items-center justify-between px-4 py-3 text-left"
            >
              <div class="flex items-center space-x-3">
                <Cog6ToothIcon class="w-5 h-5 text-gray-500 dark:text-gray-400" />
                <span class="font-medium text-gray-900 dark:text-white">General Settings</span>
              </div>
              <ChevronDownIcon
                class="w-5 h-5 text-gray-500 transition-transform"
                :class="{ 'rotate-180': openSections.general }"
              />
            </button>
            <div v-show="openSections.general" class="px-4 pb-4 space-y-4">
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm text-gray-700 dark:text-gray-300 mb-1">Notification Cooldown</label>
                  <div class="flex items-center space-x-2">
                    <input
                      type="range"
                      v-model.number="thresholds.notification_cooldown_minutes"
                      min="1"
                      max="120"
                      step="1"
                      class="w-full h-2 bg-gray-200 dark:bg-gray-700 rounded-lg appearance-none cursor-pointer accent-primary-600"
                    />
                    <span class="text-sm text-gray-600 dark:text-gray-400 w-16 text-right">{{ thresholds.notification_cooldown_minutes }}m</span>
                  </div>
                </div>
                <div>
                  <label class="block text-sm text-gray-700 dark:text-gray-300 mb-1">Minimum Severity</label>
                  <Menu as="div" class="relative">
                    <MenuButton class="relative w-full cursor-pointer rounded-md bg-white dark:bg-gray-900 py-2 pl-3 pr-10 text-left text-sm text-gray-900 dark:text-white border border-gray-200 dark:border-gray-700 focus:outline-none focus:ring-2 focus:ring-primary-500">
                      <span class="flex items-center">
                        <component :is="severityOptions.find(s => s.value === thresholds.min_severity)?.icon" class="h-4 w-4 flex-shrink-0 text-gray-500 dark:text-gray-400 mr-2" />
                        <span class="block truncate">{{ severityOptions.find(s => s.value === thresholds.min_severity)?.label || 'Warning and above' }}</span>
                      </span>
                      <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                        <ChevronDownIcon class="h-5 w-5 text-gray-400" aria-hidden="true" />
                      </span>
                    </MenuButton>
                    <transition
                      enter-active-class="transition ease-out duration-100"
                      enter-from-class="transform opacity-0 scale-95"
                      enter-to-class="transform scale-100"
                      leave-active-class="transition ease-in duration-75"
                      leave-from-class="transform scale-100"
                      leave-to-class="transform opacity-0 scale-95"
                    >
                      <MenuItems class="absolute z-10 mt-1 w-full overflow-auto rounded-md bg-white dark:bg-gray-800 py-1 text-sm shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none">
                        <MenuItem v-for="option in severityOptions" :key="option.value" v-slot="{ active }">
                          <button
                            @click="thresholds.min_severity = option.value"
                            :class="[
                              active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-gray-100',
                              thresholds.min_severity === option.value ? 'font-medium' : 'font-normal',
                              'relative cursor-pointer select-none py-2 pl-10 pr-4 w-full text-left'
                            ]"
                          >
                            <span class="flex items-center">
                              <component
                                :is="option.icon"
                                :class="[active ? 'text-white' : 'text-gray-500 dark:text-gray-400', 'absolute left-3 h-4 w-4']"
                              />
                              <span class="block truncate">{{ option.label }}</span>
                            </span>
                          </button>
                        </MenuItem>
                      </MenuItems>
                    </transition>
                  </Menu>
                </div>
              </div>
              <div class="flex items-center justify-between p-3 bg-gray-50 dark:bg-gray-900/50 rounded-lg">
                <div>
                  <span class="text-sm font-medium text-gray-900 dark:text-white">Escalation</span>
                  <p class="text-xs text-gray-500 dark:text-gray-400">Increase priority on repeated events</p>
                </div>
                <button
                  type="button"
                  @click="thresholds.escalation_enabled = !thresholds.escalation_enabled"
                  :class="[
                    thresholds.escalation_enabled ? 'bg-primary-600' : 'bg-gray-200 dark:bg-gray-700',
                    'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full transition-colors'
                  ]"
                >
                  <span
                    :class="[
                      thresholds.escalation_enabled ? 'translate-x-5' : 'translate-x-0',
                      'pointer-events-none inline-block h-5 w-5 mt-0.5 ml-0.5 transform rounded-full bg-white shadow transition'
                    ]"
                  />
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Action Buttons -->
        <div class="flex items-center justify-between pt-4 border-t border-gray-200 dark:border-gray-700">
          <button
            type="button"
            @click="resetToDefaults"
            :disabled="isSaving"
            class="inline-flex items-center px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 rounded-md hover:bg-gray-50 dark:hover:bg-gray-700 disabled:opacity-50"
          >
            Reset to Defaults
          </button>
          <button
            type="button"
            @click="saveThresholds"
            :disabled="isSaving"
            class="inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-md hover:bg-primary-700 disabled:opacity-50"
          >
            <span v-if="isSaving" class="flex items-center">
              <svg class="animate-spin -ml-1 mr-2 h-4 w-4" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              Saving...
            </span>
            <span v-else>Save Changes</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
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
import { useToast } from '@/composables/useToast'

// Severity options for dropdown
const severityOptions = [
  { value: 'info', label: 'Info (all notifications)', icon: InformationCircleIcon },
  { value: 'warning', label: 'Warning and above', icon: ExclamationTriangleIcon },
  { value: 'critical', label: 'Critical only', icon: ExclamationCircleIcon }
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
    label: 'Relaxed',
    icon: MoonIcon,
    description: 'Fewer notifications'
  },
  {
    name: 'balanced',
    label: 'Balanced',
    icon: ScaleIcon,
    description: 'Recommended'
  },
  {
    name: 'aggressive',
    label: 'Aggressive',
    icon: BellAlertIcon,
    description: 'More alerts'
  }
]

// Helper function for API requests
const apiRequest = async (url, options = {}) => {
  const token = localStorage.getItem('auth-token')
  const headers = {
    'Content-Type': 'application/json',
    ...(token ? { 'Authorization': `Bearer ${token}` } : {})
  }

  const response = await fetch(url, {
    ...options,
    headers: {
      ...headers,
      ...options.headers
    }
  })

  if (!response.ok) {
    throw new Error(`HTTP ${response.status}`)
  }

  return response.json()
}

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
    showToast('Failed to load notification thresholds', 'error')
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
    showToast('Notification thresholds saved', 'success')
  } catch (error) {
    console.error('Failed to save thresholds:', error)
    showToast('Failed to save thresholds: ' + error.message, 'error')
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
    showToast(`Applied "${presetName}" preset`, 'success')
  } catch (error) {
    console.error('Failed to apply preset:', error)
    showToast('Failed to apply preset', 'error')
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
    showToast('Thresholds reset to defaults', 'success')
  } catch (error) {
    console.error('Failed to reset thresholds:', error)
    showToast('Failed to reset thresholds', 'error')
  } finally {
    isSaving.value = false
  }
}

// Load on mount
onMounted(() => {
  loadThresholds()
})
</script>

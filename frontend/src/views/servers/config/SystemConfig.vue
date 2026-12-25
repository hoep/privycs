<template>
  <div>
    <div class="sec-head">
      <div class="flex items-start justify-between gap-4">
        <div>
          <h2>System Configuration</h2>
          <p>Optimize system performance with pre-configured sysctl profiles or custom parameters</p>
        </div>
        <div v-if="activeProfile" class="flex flex-col items-end gap-1.5">
          <span class="dx-live">
            <span class="pdot"></span>
            Active: {{ SYSCTL_PROFILES[activeProfile]?.name || activeProfile }}
          </span>
          <span v-if="appliedStatus?.lastApplied" class="fh">
            Last applied: {{ showDateTime(appliedStatus.lastApplied) }}
          </span>
        </div>
      </div>
    </div>

    <!-- Security Metrics Collection -->
    <div class="pnl">
      <div class="pnl-h">
        <span class="pi">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
            <path d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" />
          </svg>
        </span>
        <div class="pt">
          <b>Security Metrics Collection</b>
          <span>Configure real-time security metrics collection interval</span>
        </div>
        <div class="ph-act">
          <span class="dx-live">
            <span class="pdot"></span>
            {{ securityMetricsConfig.interval_sec }}s
          </span>
        </div>
      </div>
      <div class="pnl-b">
        <!-- Current Status -->
        <div class="setrow" style="padding-top:0">
          <div class="si">
            <b>Collection Status</b>
            <span>{{ securityMetricsConfig.enabled ? 'Active' : 'Disabled' }} — current interval: {{ securityMetricsConfig.interval_sec }}s</span>
          </div>
          <AppSwitch v-model="securityMetricsConfig.enabled" size="md" />
        </div>

        <!-- Interval Presets -->
        <div class="fl" style="margin:18px 0 12px">Collection Interval</div>
        <div class="icards">
          <div
            class="icard"
            :class="{ on: securityMetricsConfig.interval_sec === 5 }"
            role="button"
            tabindex="0"
            @click="securityMetricsConfig.interval_sec = 5"
            @keydown.enter.prevent="securityMetricsConfig.interval_sec = 5"
          >
            <div class="ik">Real-Time</div>
            <div class="iv">5s</div>
            <div class="id">High resolution</div>
          </div>
          <div
            class="icard"
            :class="{ on: securityMetricsConfig.interval_sec === 10 }"
            role="button"
            tabindex="0"
            @click="securityMetricsConfig.interval_sec = 10"
            @keydown.enter.prevent="securityMetricsConfig.interval_sec = 10"
          >
            <div class="ik">Standard</div>
            <div class="iv">10s</div>
            <div class="id">Balanced</div>
          </div>
          <div
            class="icard"
            :class="{ on: securityMetricsConfig.interval_sec === 30 }"
            role="button"
            tabindex="0"
            @click="securityMetricsConfig.interval_sec = 30"
            @keydown.enter.prevent="securityMetricsConfig.interval_sec = 30"
          >
            <div class="ik">Efficient</div>
            <div class="iv">30s</div>
            <div class="id">Low overhead</div>
          </div>
          <div
            class="icard"
            :class="{ on: securityMetricsConfig.interval_sec === 60 }"
            role="button"
            tabindex="0"
            @click="securityMetricsConfig.interval_sec = 60"
            @keydown.enter.prevent="securityMetricsConfig.interval_sec = 60"
          >
            <div class="ik">Conservative</div>
            <div class="iv">60s</div>
            <div class="id">Minimal load</div>
          </div>
        </div>

        <!-- Custom Interval -->
        <div class="fld" style="max-width:320px">
          <label class="fl">Custom Interval (seconds)</label>
          <NumberInput
            v-model="securityMetricsConfig.interval_sec"
            :min="5"
            :max="300"
            :step="5"
          />
          <div class="fh">5–300 seconds · ~{{ Math.round(3600 / securityMetricsConfig.interval_sec) }} records/hour per source</div>
        </div>

        <!-- Info Box -->
        <div class="note">
          <span class="ni">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <circle cx="12" cy="12" r="9" />
              <path d="M12 11v5M12 8h.01" />
            </svg>
          </span>
          <div class="nb">
            <b>Note.</b> Lower intervals provide better real-time visibility but increase database storage.
            Recommended: 10s for production monitoring, 30–60s for long-term deployments.
          </div>
        </div>

        <!-- Save Security Metrics Button -->
        <div class="btnrow">
          <button
            type="button"
            class="btn btn-primary btn-sm"
            :disabled="isSavingMetrics"
            @click="saveSecurityMetricsConfig"
          >
            <svg v-if="!isSavingMetrics" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><path d="M5 13l4 4L19 7" /></svg>
            {{ isSavingMetrics ? 'Saving...' : 'Save Security Metrics' }}
          </button>
        </div>
      </div>
    </div>

    <!-- Performance Profile Templates -->
    <div class="pnl">
      <div class="pnl-h">
        <span class="pi">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M13 2L4 13h6l-1 9 9-11h-6l1-9z" /></svg>
        </span>
        <div class="pt">
          <b>Performance Profile Templates</b>
          <span>Optimized sysctl parameters for different scales</span>
        </div>
      </div>
      <div class="pnl-b">
        <!-- Profile Cards Selection -->
        <div class="scards">
          <!-- Small Scale Card -->
          <div
            ref="smallScaleCard"
            class="scard"
            :class="{ on: selectedProfile === 'small_scale' }"
            role="button"
            tabindex="0"
            @mouseenter="showTooltip('small')"
            @mouseleave="hideTooltip('small')"
            @click="selectedProfile = 'small_scale'; updateProfileRecommendation()"
            @keydown.enter.prevent="selectedProfile = 'small_scale'; updateProfileRecommendation()"
          >
            <span class="ck"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6"><path d="M5 12l5 5L20 7" /></svg></span>
            <div class="sk">Small</div>
            <div class="sv">&lt;100</div>
            <div class="sd">Users · hover for params</div>
            <!-- Tooltip with Teleport -->
            <Teleport to="body">
              <div
                v-if="tooltipVisible.small"
                :style="tooltipPosition.small"
                class="fixed pointer-events-none z-[99999] transition-opacity duration-200"
              >
                <div class="bg-surface-inverse text-white text-xs rounded-lg shadow-xl border border-border p-3 w-72 max-h-96 overflow-hidden">
                  <div class="font-semibold mb-2 text-info-400">Small Scale Parameters (50+)</div>
                  <div class="space-y-1 text-white/70">
                    <div class="font-medium text-xs text-info-300 mt-2">Network:</div>
                    <div>• rmem_max: 32MB, wmem_max: 32MB</div>
                    <div>• backlog: 4096, BBR congestion</div>
                    <div>• conntrack: 64K entries</div>
                    <div class="font-medium text-xs text-info-300 mt-2">Memory:</div>
                    <div>• swappiness: 10, min_free: 64MB</div>
                    <div>• dirty_ratio: 20%, overcommit: 0</div>
                    <div class="font-medium text-xs text-info-300 mt-2">Files:</div>
                    <div>• file-max: 200K handles</div>
                    <div>• inotify watches: 8K</div>
                    <div class="font-medium text-xs text-info-300 mt-2">Security:</div>
                    <div>• syncookies, dmesg_restrict</div>
                    <div>• kptr_restrict, rp_filter</div>
                  </div>
                  <div class="mt-2 pt-2 border-t border-border text-center text-white/50">
                    Memory-friendly settings
                  </div>
                </div>
                <div class="w-3 h-3 bg-surface-inverse border-r border-b border-border transform rotate-45 absolute left-1/2 -translate-x-1/2 -bottom-1.5"></div>
              </div>
            </Teleport>
          </div>

          <!-- Medium Scale Card -->
          <div
            ref="mediumScaleCard"
            class="scard"
            :class="{ on: selectedProfile === 'medium_scale' }"
            role="button"
            tabindex="0"
            @mouseenter="showTooltip('medium')"
            @mouseleave="hideTooltip('medium')"
            @click="selectedProfile = 'medium_scale'; updateProfileRecommendation()"
            @keydown.enter.prevent="selectedProfile = 'medium_scale'; updateProfileRecommendation()"
          >
            <span class="ck"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6"><path d="M5 12l5 5L20 7" /></svg></span>
            <div class="sk">Medium</div>
            <div class="sv">100-500</div>
            <div class="sd">Users · hover for params</div>
            <!-- Tooltip with Teleport -->
            <Teleport to="body">
              <div
                v-if="tooltipVisible.medium"
                :style="tooltipPosition.medium"
                class="fixed pointer-events-none z-[99999] transition-opacity duration-200"
              >
                <div class="bg-surface-inverse text-white text-xs rounded-lg shadow-xl border border-border p-3 w-72 max-h-96 overflow-hidden">
                  <div class="font-semibold mb-2 text-primary-400">Medium Scale Parameters (50+)</div>
                  <div class="space-y-1 text-white/70">
                    <div class="font-medium text-xs text-primary-300 mt-2">Network:</div>
                    <div>• rmem_max: 64MB, wmem_max: 64MB</div>
                    <div>• backlog: 8192, BBR congestion</div>
                    <div>• conntrack: 128K entries</div>
                    <div class="font-medium text-xs text-primary-300 mt-2">Memory:</div>
                    <div>• swappiness: 5, min_free: 128MB</div>
                    <div>• dirty_ratio: 15%, overcommit: 1</div>
                    <div class="font-medium text-xs text-primary-300 mt-2">Files:</div>
                    <div>• file-max: 1M handles</div>
                    <div>• inotify watches: 32K</div>
                    <div class="font-medium text-xs text-primary-300 mt-2">TCP:</div>
                    <div>• fin_timeout: 15s (faster)</div>
                    <div>• keepalive: 1h, synack: 3</div>
                  </div>
                  <div class="mt-2 pt-2 border-t border-border text-center text-white/50">
                    Balanced performance
                  </div>
                </div>
                <div class="w-3 h-3 bg-surface-inverse border-r border-b border-border transform rotate-45 absolute left-1/2 -translate-x-1/2 -bottom-1.5"></div>
              </div>
            </Teleport>
          </div>

          <!-- Large Scale Card -->
          <div
            ref="largeScaleCard"
            class="scard"
            :class="{ on: selectedProfile === 'large_scale' }"
            role="button"
            tabindex="0"
            @mouseenter="showTooltip('large')"
            @mouseleave="hideTooltip('large')"
            @click="selectedProfile = 'large_scale'; updateProfileRecommendation()"
            @keydown.enter.prevent="selectedProfile = 'large_scale'; updateProfileRecommendation()"
          >
            <span class="ck"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6"><path d="M5 12l5 5L20 7" /></svg></span>
            <div class="sk">Large</div>
            <div class="sv">500+</div>
            <div class="sd">Users · hover for params</div>
            <!-- Tooltip with Teleport -->
            <Teleport to="body">
              <div
                v-if="tooltipVisible.large"
                :style="tooltipPosition.large"
                class="fixed pointer-events-none z-[99999] transition-opacity duration-200"
              >
                <div class="bg-surface-inverse text-white text-xs rounded-lg shadow-xl border border-border p-3 w-72 max-h-96 overflow-hidden">
                  <div class="font-semibold mb-2 text-secondary-400">Large Scale Parameters (50+)</div>
                  <div class="space-y-1 text-white/70">
                    <div class="font-medium text-xs text-secondary-300 mt-2">Network:</div>
                    <div>• rmem_max: 128MB, wmem_max: 128MB</div>
                    <div>• backlog: 16384, BBR congestion</div>
                    <div>• conntrack: 256K entries</div>
                    <div class="font-medium text-xs text-secondary-300 mt-2">Memory:</div>
                    <div>• swappiness: 1 (minimal)</div>
                    <div>• min_free: 256MB</div>
                    <div>• dirty_ratio: 10%, overcommit: 1</div>
                    <div class="font-medium text-xs text-secondary-300 mt-2">Files:</div>
                    <div>• file-max: 2M handles</div>
                    <div>• inotify watches: 128K</div>
                    <div class="font-medium text-xs text-secondary-300 mt-2">TCP:</div>
                    <div>• fin_timeout: 10s (fastest)</div>
                    <div>• keepalive: 30min, synack: 2</div>
                  </div>
                  <div class="mt-2 pt-2 border-t border-border text-center text-white/50">
                    Maximum throughput
                  </div>
                </div>
                <div class="w-3 h-3 bg-surface-inverse border-r border-b border-border transform rotate-45 absolute left-1/2 -translate-x-1/2 -bottom-1.5"></div>
              </div>
            </Teleport>
          </div>
        </div>

        <!-- Expected Users Input with Stepper -->
        <div class="fld" style="max-width:380px">
          <label class="fl">Expected User Count</label>
          <NumberInput
            v-model="expectedUserCount"
            :min="1"
            :step="10"
            size="lg"
          />
          <div v-if="profileRecommendation" class="fh">
            <span class="teal">{{ profileRecommendation }}</span>
          </div>
        </div>

        <!-- Load Profile Button -->
        <div class="btnrow">
          <button
            type="button"
            class="btn btn-primary btn-sm"
            @click="loadProfileTemplate"
          >
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 3v12m0 0l-4-4m4 4l4-4M4 19h16" /></svg>
            Load Profile Template (50+ params)
          </button>
        </div>
      </div>
    </div>

    <!-- Applied sysctl Parameters -->
    <div class="pnl">
      <div class="pnl-h">
        <span class="pi">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="3" y="4" width="18" height="16" rx="2" /><path d="M3 9h18M8 13h8M8 16h5" /></svg>
        </span>
        <div class="pt">
          <b>Applied sysctl Parameters</b>
          <span>{{ systemConfigData.sysctl.length }} parameters currently applied</span>
        </div>
        <div class="ph-act">
          <span v-if="sysctlOkCount + sysctlFailCount > 0" class="sx-foot">
            <b>{{ sysctlOkCount }}</b> ok · <b style="color:var(--danger-fg)">{{ sysctlFailCount }}</b> failed
          </span>
          <button type="button" class="addbtn" @click="addSysctlParam">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 5v14M5 12h14" /></svg>
            Add Parameter
          </button>
          <button
            v-if="systemConfigData.sysctl.length > 0"
            type="button"
            class="addbtn"
            style="color:var(--fg-3)"
            @click="clearSysctlParams"
          >
            Clear All
          </button>
        </div>
      </div>
      <div class="pnl-b">
        <div class="sx">
          <div
            v-for="(param, index) in systemConfigData.sysctl"
            :key="index"
            class="sx-row"
          >
            <input
              v-model="param.key"
              class="sx-k"
              type="text"
              placeholder="net.ipv4.ip_forward"
            />
            <input
              v-model="param.value"
              class="sx-v"
              type="text"
              placeholder="1"
            />
            <!-- Status Badge -->
            <span
              v-if="parameterStatus[param.key] && parameterStatus[param.key].status === 'success'"
              class="sx-st ok"
              title="Applied successfully"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><path d="M5 12l5 5L20 7" /></svg>
              OK
            </span>
            <span
              v-else-if="parameterStatus[param.key] && parameterStatus[param.key].status === 'failed'"
              class="sx-st fail"
              style="position:relative;cursor:help"
              @mouseenter="showErrorTooltip(param.key)"
              @mouseleave="hideErrorTooltip(param.key)"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 3l9 16H3z" /></svg>
              Failed
              <!-- Error Tooltip -->
              <span
                v-if="errorTooltipVisible[param.key] && parameterStatus[param.key].error"
                class="absolute right-0 bottom-full mb-2 z-[9999] w-80 px-3 py-2.5 text-left text-xs text-white bg-text dark:bg-surface-tertiary rounded-lg shadow-xl border border-border-secondary pointer-events-none normal-case"
                style="font-family:inherit"
              >
                <span class="font-semibold mb-1.5 text-error-400 flex items-center gap-1.5">
                  <!-- Lock Icon -->
                  <svg v-if="parameterStatus[param.key].icon === 'lock'" class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
                  </svg>
                  <!-- Warning Icon -->
                  <svg v-else-if="parameterStatus[param.key].icon === 'warning'" class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
                  </svg>
                  <!-- Error Icon -->
                  <svg v-else-if="parameterStatus[param.key].icon === 'error'" class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 14l2-2m0 0l2-2m-2 2l-2-2m2 2l2 2m7-2a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                  <!-- Default Exclamation Icon -->
                  <svg v-else class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                  <span>Failed to apply parameter</span>
                </span>
                <span class="block text-white/70 leading-relaxed">{{ parameterStatus[param.key].error }}</span>
                <span class="absolute right-6 top-full w-2 h-2 bg-surface-inverse border-r border-b border-border transform rotate-45"></span>
              </span>
            </span>
            <span v-else class="sx-st"></span>
            <AppTooltip text="Remove parameter">
              <button type="button" class="sx-x" @click="removeSysctlParam(index)">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M6 6l12 12M18 6L6 18" /></svg>
              </button>
            </AppTooltip>
          </div>
          <p v-if="systemConfigData.sysctl.length === 0" class="sx-more">
            No sysctl parameters configured. Select a profile template above or add parameters manually.
          </p>
        </div>

        <!-- Save / Reset Buttons -->
        <div class="btnrow">
          <button
            type="button"
            class="btn btn-ghost btn-sm"
            @click="resetConfiguration"
          >
            Reset
          </button>
          <button
            type="button"
            class="btn btn-primary btn-sm"
            :disabled="isSaving"
            @click="saveConfiguration"
          >
            <svg v-if="!isSaving" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 21V9m0 0l-4 4m4-4l4 4M4 5h16" /></svg>
            {{ isSaving ? 'Saving...' : 'Save Configuration' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { showDateTime } from '@/utils/dateTime'
import { ref, computed, watch, onMounted, Teleport } from 'vue'
import { apiRequest } from '@/config/api.js'
import { SYSCTL_PROFILES, getRecommendedProfile, profileToSysctlArray } from '@/config/sysctlProfiles.js'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import { useToast } from '@/composables/useToast'
import NumberInput from '@/components/ui/NumberInput.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const toast = useToast()

const props = defineProps<{
  serverId: string
}>()

// Profile template management
const selectedProfile = ref('medium_scale')
const expectedUserCount = ref(100)
const profileRecommendation = ref('')
const sysctlExpanded = ref(false)
const isSaving = ref(false)
const isSavingMetrics = ref(false)

// Tooltip management with Teleport
const tooltipVisible = ref({
  small: false,
  medium: false,
  large: false
})
const tooltipPosition = ref({
  small: {},
  medium: {},
  large: {}
})
const smallScaleCard = ref(null)
const mediumScaleCard = ref(null)
const largeScaleCard = ref(null)

// Security Metrics Configuration
const securityMetricsConfig = ref({
  enabled: true,
  interval_sec: 10
})

// Configuration structured data
const systemConfigData = ref({
  sysctl: [] as Array<{ key: string; value: string }>,
  packages: [] as Array<{ name: string; state: string }>,
  kernel_modules: [] as Array<{ name: string; state: string }>
})

const originalConfig = ref({
  sysctl: [] as Array<{ key: string; value: string }>,
  security_metrics_interval_sec: 10,
  metrics_collection_enabled: true
})

// Active profile tracking
const activeProfile = ref<string | null>(null)
const appliedStatus = ref<any>(null)
const parameterStatus = ref<Record<string, { status: 'success' | 'failed', error?: string, icon?: string }>>({})
const errorTooltipVisible = ref<Record<string, boolean>>({})

// Applied-parameter status counts (sx-foot)
const sysctlOkCount = computed(() =>
  Object.values(parameterStatus.value).filter(s => s.status === 'success').length
)
const sysctlFailCount = computed(() =>
  Object.values(parameterStatus.value).filter(s => s.status === 'failed').length
)

// Tooltip position calculation
const calculateTooltipPosition = (cardRef: any) => {
  if (!cardRef) return {}

  const rect = cardRef.getBoundingClientRect()
  const tooltipWidth = 288 // w-72 = 18rem = 288px

  return {
    left: `${rect.left + (rect.width / 2) - (tooltipWidth / 2)}px`,
    top: `${rect.top - 10}px`,
    transform: 'translateY(-100%)'
  }
}

const showTooltip = (profile: 'small' | 'medium' | 'large') => {
  let cardRef = null
  if (profile === 'small') cardRef = smallScaleCard.value
  else if (profile === 'medium') cardRef = mediumScaleCard.value
  else if (profile === 'large') cardRef = largeScaleCard.value

  if (cardRef) {
    tooltipVisible.value[profile] = true
    tooltipPosition.value[profile] = calculateTooltipPosition(cardRef)
  }
}

const hideTooltip = (profile: 'small' | 'medium' | 'large') => {
  tooltipVisible.value[profile] = false
}

// Error tooltip management
const showErrorTooltip = (paramKey: string) => {
  errorTooltipVisible.value[paramKey] = true
}

const hideErrorTooltip = (paramKey: string) => {
  errorTooltipVisible.value[paramKey] = false
}

const updateProfileRecommendation = () => {
  if (expectedUserCount.value) {
    const recommended = getRecommendedProfile(expectedUserCount.value)
    const profile = SYSCTL_PROFILES[selectedProfile.value]
    if (recommended !== selectedProfile.value) {
      profileRecommendation.value = tr('⚠️ Recommended: {0}', [SYSCTL_PROFILES[recommended].name])
    } else {
      profileRecommendation.value = tr('✓ Optimal profile for {0} users', [expectedUserCount.value])
    }
  }
}

const loadProfileTemplate = () => {
  if (!selectedProfile.value) return

  const profile = SYSCTL_PROFILES[selectedProfile.value]
  if (!profile) return

  // Convert profile parameters to sysctl array
  systemConfigData.value.sysctl = profileToSysctlArray(selectedProfile.value)

  // Expand the sysctl section
  sysctlExpanded.value = true

  // Show confirmation
  const paramCount = systemConfigData.value.sysctl.length
  toast.success(tr('Loaded {0} - {1} sysctl parameters configured', [profile.name, paramCount]))
}

// Watch user count changes for auto-recommendation
watch(expectedUserCount, (newCount) => {
  if (newCount > 0) {
    const recommended = getRecommendedProfile(newCount)
    selectedProfile.value = recommended
    updateProfileRecommendation()
  }
})

// System Config Functions
const addSysctlParam = () => {
  systemConfigData.value.sysctl.push({ key: '', value: '' })
  sysctlExpanded.value = true
}

const removeSysctlParam = (index: number) => {
  systemConfigData.value.sysctl.splice(index, 1)
}

const clearSysctlParams = () => {
  systemConfigData.value.sysctl = []
  toast.success(tr('Cleared all sysctl parameters'))
}

// Row copies, so v-model edits in the table never reach the saved original.
const copySysctlRows = (rows: Array<{ key: string; value: string }>) => rows.map(p => ({ ...p }))

const resetConfiguration = () => {
  systemConfigData.value.sysctl = copySysctlRows(originalConfig.value.sysctl)
  securityMetricsConfig.value = {
    interval_sec: originalConfig.value.security_metrics_interval_sec || 10,
    enabled: originalConfig.value.metrics_collection_enabled !== false
  }
  toast.success(tr('Reset to original configuration'))
}

// Load agent configuration
const loadConfiguration = async () => {
  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.serverId}/config`)
    const modules = response.modules || []

    modules.forEach((module: any) => {
      const desiredState = module.desired_state || {}

      if (module.module_name === 'system_config') {
        systemConfigData.value = {
          sysctl: Object.entries(desiredState.sysctl || {}).map(([key, value]) => ({
            key,
            value: String(value)
          })),
          packages: (desiredState.packages || []).map((pkg: any) =>
            typeof pkg === 'string' ? { name: pkg, state: 'present' } : pkg
          ),
          kernel_modules: (desiredState.kernel_modules || []).map((mod: any) =>
            typeof mod === 'string' ? { name: mod, state: 'present' } : mod
          )
        }

        // Store original config
        originalConfig.value.sysctl = copySysctlRows(systemConfigData.value.sysctl)

        // Read active profile from metadata
        const metadata = desiredState._metadata || {}
        if (metadata.profile) {
          activeProfile.value = metadata.profile
          selectedProfile.value = metadata.profile
        } else {
          // Fallback: detect based on parameter count (won't work well since all have 52)
          activeProfile.value = null
        }

        // Store apply status
        appliedStatus.value = {
          status: module.status,
          message: module.apply_status_message,
          lastApplied: module.last_applied_at
        }

        // Parse parameter status from error message
        parseParameterStatus(module.apply_status_message, desiredState.sysctl || {})
      } else if (module.module_name === 'security_metrics_config') {
        // saveSecurityMetricsConfig stores this as its own module
        securityMetricsConfig.value = {
          enabled: desiredState.enabled !== false,
          interval_sec: desiredState.interval_sec || 10
        }
        originalConfig.value.security_metrics_interval_sec = securityMetricsConfig.value.interval_sec
        originalConfig.value.metrics_collection_enabled = securityMetricsConfig.value.enabled
      }
    })
  } catch (error) {
    console.error('Failed to load agent configuration:', error)
    toast.error(tr('Failed to load configuration'))
  }
}

// Parse parameter status from apply error message
const parseParameterStatus = (errorMessage: string, sysctlParams: Record<string, any>) => {
  parameterStatus.value = {}

  if (!errorMessage) {
    // All succeeded
    Object.keys(sysctlParams).forEach(key => {
      parameterStatus.value[key] = { status: 'success' }
    })
    return
  }


  // Parse error message to find failed parameters
  const failedParams = new Set<string>()

  // Extract the actual error part after "failed to apply some parameters: "
  let errorPart = errorMessage
  const prefixMatch = errorMessage.match(/failed to apply some parameters:\s*(.+)/s)
  if (prefixMatch) {
    errorPart = prefixMatch[1]
  }

  // Normalize whitespace and newlines, then split by "); "
  // This handles multi-line error messages better
  const normalized = errorPart.replace(/\n\s*/g, ' ').replace(/\s+/g, ' ')

  // Split by "); " to get individual parameter errors
  const errorEntries = normalized.split(/\)\s*;\s*/)


  errorEntries.forEach((entry, idx) => {
    const trimmedEntry = entry.trim()
    if (!trimmedEntry || trimmedEntry === ')') return


    // Extract parameter name from error messages like:
    // "vm.overcommit_memory: exit status 1 (output: sysctl: permission denied on key "vm.overcommit_memory"
    // Match pattern: "parameter.name: error details"
    const match = trimmedEntry.match(/^([a-z0-9._-]+):\s*(.+)/)
    if (match) {
      const paramName = match[1].trim()
      const error = match[2].trim()


      // Check if this is actually a sysctl parameter
      if (!sysctlParams[paramName]) {
        return
      }

      failedParams.add(paramName)

      // Determine error type and icon
      let errorType = tr('Unknown error')
      let errorIcon = 'exclamation'

      if (error.includes('permission denied')) {
        errorType = tr('Permission denied - requires elevated privileges')
        errorIcon = 'lock'
      } else if (error.includes('No such file or directory') || error.includes('cannot stat')) {
        errorType = tr('Kernel module not available on this system')
        errorIcon = 'warning'
      } else if (error.includes('Invalid argument')) {
        errorType = tr('Invalid value for this parameter')
        errorIcon = 'error'
      } else {
        errorType = error.substring(0, 80) + '...'
        errorIcon = 'exclamation'
      }

      parameterStatus.value[paramName] = {
        status: 'failed',
        error: errorType,
        icon: errorIcon
      }

    } else {
    }
  })

  // Mark remaining as success
  Object.keys(sysctlParams).forEach(key => {
    if (!failedParams.has(key)) {
      parameterStatus.value[key] = { status: 'success' }
    }
  })

}

// Save security metrics configuration (separate module)
const saveSecurityMetricsConfig = async () => {
  isSavingMetrics.value = true
  try {
    // Validate interval range
    if (securityMetricsConfig.value.interval_sec < 5 || securityMetricsConfig.value.interval_sec > 300) {
      toast.error(tr('Interval must be between 5 and 300 seconds'))
      return
    }

    const desiredState = {
      enabled: securityMetricsConfig.value.enabled,
      interval_sec: securityMetricsConfig.value.interval_sec
    }

    await apiRequest(`/api/v1/admin/agent/${props.serverId}/config/security_metrics_config`, {
      method: 'POST',
      data: {
        desired_state: desiredState,
        change_reason: `Security metrics configuration update via UI - interval: ${securityMetricsConfig.value.interval_sec}s`,
        notify_agent: true
      }
    })

    // Update original config
    originalConfig.value.security_metrics_interval_sec = securityMetricsConfig.value.interval_sec
    originalConfig.value.metrics_collection_enabled = securityMetricsConfig.value.enabled

    toast.success(tr('Security metrics configuration saved! Collection interval: {0}s', [securityMetricsConfig.value.interval_sec]))
  } catch (error) {
    console.error('Failed to save security metrics configuration:', error)
    toast.error(tr('Failed to save security metrics configuration: {0}', [(error.message || tr('Unknown error'))]))
  } finally {
    isSavingMetrics.value = false
  }
}

// Save configuration
const saveConfiguration = async () => {
  isSaving.value = true
  try {
    // Save exactly the listed parameters; fully blank rows are ignored.
    const rows = systemConfigData.value.sysctl
      .map(p => ({ key: String(p.key ?? '').trim(), value: String(p.value ?? '').trim() }))
      .filter(p => p.key !== '' || p.value !== '')
    if (rows.some(p => p.key === '' || p.value === '')) {
      toast.error(tr('Every sysctl parameter needs a key and a value'))
      return
    }
    if (rows.length === 0) {
      toast.error(tr('No sysctl parameters to apply. Load a profile template or add parameters.'))
      return
    }

    const desiredState = {
      sysctl: Object.fromEntries(rows.map(p => [p.key, p.value])),
      packages: systemConfigData.value.packages,
      kernel_modules: systemConfigData.value.kernel_modules,
      _metadata: {
        profile: selectedProfile.value,
        savedAt: new Date().toISOString()
      }
    }

    const result = await apiRequest(`/api/v1/admin/agent/${props.serverId}/config/system_config`, {
      method: 'POST',
      data: {
        desired_state: desiredState,
        change_reason: `System configuration update via UI - ${SYSCTL_PROFILES[selectedProfile.value]?.name || selectedProfile.value}`,
        notify_agent: true
      }
    })

    activeProfile.value = selectedProfile.value

    // The gateway commits the agent's result before it answers, so the
    // per-parameter status can be read back right away.
    await loadConfiguration()
    const successCount = Object.values(parameterStatus.value).filter(s => s.status === 'success').length
    const failedCount = Object.values(parameterStatus.value).filter(s => s.status === 'failed').length

    if (failedCount > 0) {
      toast.warning(tr('Applied: {0} succeeded, {1} failed (hover for details)', [successCount, failedCount]))
    } else if (result?.warning) {
      toast.warning(tr('Configuration applied with warnings: {0}', [result.warning]))
    } else {
      toast.success(tr('All {0} parameters applied successfully', [successCount]))
    }
  } catch (error) {
    console.error('Failed to save configuration:', error)
    toast.error(tr('Failed to save configuration: {0}', [(error.message || tr('Unknown error'))]))
  } finally {
    isSaving.value = false
  }
}

// Load configuration on mount
onMounted(() => {
  loadConfiguration()
  updateProfileRecommendation()
})
</script>

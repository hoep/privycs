<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
    <div class="mb-6">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-2xl font-bold text-gray-900 dark:text-white">System Configuration</h2>
          <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
            Optimize system performance with pre-configured sysctl profiles or custom parameters
          </p>
        </div>
        <div v-if="activeProfile" class="flex flex-col items-end space-y-2">
          <div class="inline-flex items-center px-3 py-1.5 rounded-lg text-sm font-semibold"
               :class="{
                 'bg-info-100 dark:bg-info-900/40 text-info-800 dark:text-info-300': activeProfile === 'small_scale',
                 'bg-secondary-100 dark:bg-secondary-900/40 text-secondary-800 dark:text-secondary-300': activeProfile === 'medium_scale',
                 'bg-secondary-100 dark:bg-secondary-900/40 text-secondary-800 dark:text-secondary-300': activeProfile === 'large_scale'
               }">
            <CheckCircleIcon class="w-4 h-4 mr-1.5" />
            Active: {{ SYSCTL_PROFILES[activeProfile]?.name || activeProfile }}
          </div>
          <div v-if="appliedStatus?.lastApplied" class="text-xs text-gray-500 dark:text-gray-400">
            Last applied: {{ new Date(appliedStatus.lastApplied).toLocaleString() }}
          </div>
        </div>
      </div>
    </div>

    <div class="space-y-8">
      <!-- Security Metrics Configuration -->
      <div class="bg-gradient-to-br from-success-50 to-success-50 dark:from-success-900/30 dark:to-success-900/30 border border-success-200 dark:border-success-800 rounded-xl shadow-sm overflow-hidden">
        <!-- Header -->
        <div class="px-6 py-4 border-b border-success-200 dark:border-success-800 bg-white/50 dark:bg-gray-900/50">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-gradient-to-br from-success-500 to-success-600 rounded-lg">
              <svg class="h-5 w-5 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" />
              </svg>
            </div>
            <div>
              <h4 class="text-base font-semibold text-gray-900 dark:text-white">
                Security Metrics Collection
              </h4>
              <p class="text-xs text-gray-600 dark:text-gray-400">
                Configure real-time security metrics collection interval
              </p>
            </div>
          </div>
        </div>

        <!-- Content -->
        <div class="px-6 py-5 space-y-4">
          <!-- Current Status -->
          <div class="flex items-center justify-between p-4 bg-white dark:bg-gray-800/50 rounded-lg border border-gray-200 dark:border-gray-700">
            <div class="flex items-center space-x-3">
              <div class="flex-shrink-0">
                <div class="w-3 h-3 rounded-full animate-pulse"
                     :class="securityMetricsConfig.enabled ? 'bg-success-500' : 'bg-gray-400'">
                </div>
              </div>
              <div>
                <div class="text-sm font-medium text-gray-900 dark:text-white">
                  Collection Status
                </div>
                <div class="text-xs text-gray-500 dark:text-gray-400">
                  {{ securityMetricsConfig.enabled ? 'Active' : 'Disabled' }} - Current interval: {{ securityMetricsConfig.interval_sec }}s
                </div>
              </div>
            </div>
            <label class="relative inline-flex items-center cursor-pointer">
              <input
                v-model="securityMetricsConfig.enabled"
                type="checkbox"
                class="sr-only peer"
              />
              <div class="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-success-300 dark:peer-focus:ring-success-800 rounded-full peer dark:bg-gray-700 peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all dark:border-gray-600 peer-checked:bg-success-600"></div>
            </label>
          </div>

          <!-- Interval Presets -->
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-3">
              Collection Interval
            </label>
            <div class="grid grid-cols-4 gap-3">
              <!-- Real-Time -->
              <button
                @click="securityMetricsConfig.interval_sec = 5"
                type="button"
                :class="[
                  'p-3 rounded-lg border-2 transition-all duration-200 text-left',
                  securityMetricsConfig.interval_sec === 5
                    ? 'border-success-500 bg-success-50 dark:bg-success-900/40 shadow-md'
                    : 'border-gray-200 dark:border-gray-700 hover:border-success-300 dark:hover:border-success-700 bg-white dark:bg-gray-800/50'
                ]"
              >
                <div class="flex flex-col space-y-1">
                  <div class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                    Real-Time
                  </div>
                  <div class="text-xl font-bold text-gray-900 dark:text-white">
                    5s
                  </div>
                  <div class="text-xs text-gray-600 dark:text-gray-400">
                    High resolution
                  </div>
                </div>
              </button>

              <!-- Standard -->
              <button
                @click="securityMetricsConfig.interval_sec = 10"
                type="button"
                :class="[
                  'p-3 rounded-lg border-2 transition-all duration-200 text-left',
                  securityMetricsConfig.interval_sec === 10
                    ? 'border-success-500 bg-success-50 dark:bg-success-900/40 shadow-md'
                    : 'border-gray-200 dark:border-gray-700 hover:border-success-300 dark:hover:border-success-700 bg-white dark:bg-gray-800/50'
                ]"
              >
                <div class="flex flex-col space-y-1">
                  <div class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                    Standard
                  </div>
                  <div class="text-xl font-bold text-gray-900 dark:text-white">
                    10s
                  </div>
                  <div class="text-xs text-gray-600 dark:text-gray-400">
                    Balanced
                  </div>
                </div>
              </button>

              <!-- Efficient -->
              <button
                @click="securityMetricsConfig.interval_sec = 30"
                type="button"
                :class="[
                  'p-3 rounded-lg border-2 transition-all duration-200 text-left',
                  securityMetricsConfig.interval_sec === 30
                    ? 'border-success-500 bg-success-50 dark:bg-success-900/40 shadow-md'
                    : 'border-gray-200 dark:border-gray-700 hover:border-success-300 dark:hover:border-success-700 bg-white dark:bg-gray-800/50'
                ]"
              >
                <div class="flex flex-col space-y-1">
                  <div class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                    Efficient
                  </div>
                  <div class="text-xl font-bold text-gray-900 dark:text-white">
                    30s
                  </div>
                  <div class="text-xs text-gray-600 dark:text-gray-400">
                    Low overhead
                  </div>
                </div>
              </button>

              <!-- Conservative -->
              <button
                @click="securityMetricsConfig.interval_sec = 60"
                type="button"
                :class="[
                  'p-3 rounded-lg border-2 transition-all duration-200 text-left',
                  securityMetricsConfig.interval_sec === 60
                    ? 'border-success-500 bg-success-50 dark:bg-success-900/40 shadow-md'
                    : 'border-gray-200 dark:border-gray-700 hover:border-success-300 dark:hover:border-success-700 bg-white dark:bg-gray-800/50'
                ]"
              >
                <div class="flex flex-col space-y-1">
                  <div class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                    Conservative
                  </div>
                  <div class="text-xl font-bold text-gray-900 dark:text-white">
                    60s
                  </div>
                  <div class="text-xs text-gray-600 dark:text-gray-400">
                    Minimal load
                  </div>
                </div>
              </button>
            </div>
          </div>

          <!-- Custom Interval -->
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              Custom Interval (seconds)
            </label>
            <div class="flex items-center space-x-2">
              <input
                v-model.number="securityMetricsConfig.interval_sec"
                type="number"
                min="5"
                max="300"
                step="5"
                class="flex-1 rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 px-4 py-2 text-sm text-gray-900 dark:text-white focus:border-success-500 focus:ring-2 focus:ring-success-500/20"
              />
              <span class="text-sm text-gray-500 dark:text-gray-400">
                (5-300 seconds)
              </span>
            </div>
            <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">
              Collection rate: ~{{ Math.round(3600 / securityMetricsConfig.interval_sec) }} records/hour per source
            </p>
          </div>

          <!-- Info Box -->
          <div class="bg-info-50 dark:bg-info-900/20 border border-info-200 dark:border-info-800 rounded-lg p-3">
            <div class="flex items-start space-x-2">
              <InformationCircleIcon class="w-5 h-5 text-info-600 dark:text-info-400 flex-shrink-0 mt-0.5" />
              <div class="text-xs text-info-800 dark:text-info-300">
                <strong>Note:</strong> Lower intervals provide better real-time visibility but increase database storage.
                Recommended: 10s for production monitoring, 30-60s for long-term deployments.
              </div>
            </div>
          </div>

          <!-- Save Security Metrics Button -->
          <div class="flex justify-end pt-2">
            <button
              @click="saveSecurityMetricsConfig"
              :disabled="isSavingMetrics"
              type="button"
              class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg shadow-sm text-sm font-medium text-white bg-success-600 hover:bg-success-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-success-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors duration-200"
            >
              <svg v-if="!isSavingMetrics" class="mr-2 h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentWidth">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
              </svg>
              <svg v-else class="animate-spin mr-2 h-4 w-4" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              {{ isSavingMetrics ? 'Saving...' : 'Save Security Metrics' }}
            </button>
          </div>
        </div>
      </div>

      <!-- Performance Profile Templates -->
      <div class="bg-gradient-to-br from-info-50 to-primary-50 dark:from-info-900/30 dark:to-primary-900/30 border border-info-200 dark:border-info-800 rounded-xl shadow-sm overflow-hidden">
        <!-- Header -->
        <div class="px-6 py-4 border-b border-info-200 dark:border-info-800 bg-white/50 dark:bg-gray-900/50">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-gradient-to-br from-info-500 to-primary-600 rounded-lg">
              <svg class="h-5 w-5 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z" />
              </svg>
            </div>
            <div>
              <h4 class="text-base font-semibold text-gray-900 dark:text-white">
                Performance Profile Templates
              </h4>
              <p class="text-xs text-gray-600 dark:text-gray-400">
                Optimized sysctl parameters for different scales
              </p>
            </div>
          </div>
        </div>

        <!-- Content -->
        <div class="px-6 py-5 space-y-5">
          <!-- Profile Cards Selection -->
          <div class="grid grid-cols-3 gap-3">
            <!-- Small Scale Card -->
            <div class="relative">
              <button
                ref="smallScaleCard"
                @mouseenter="showTooltip('small')"
                @mouseleave="hideTooltip('small')"
                @click="selectedProfile = 'small_scale'; updateProfileRecommendation()"
                type="button"
                :class="[
                  'relative p-4 rounded-lg border-2 transition-all duration-200 text-left w-full',
                  selectedProfile === 'small_scale'
                    ? 'border-info-500 bg-info-50 dark:bg-info-900/40 shadow-md'
                    : 'border-gray-200 dark:border-gray-700 hover:border-info-300 dark:hover:border-info-700 bg-white dark:bg-gray-800/50'
                ]"
              >
                <div class="flex flex-col space-y-2">
                  <div class="flex items-center justify-between">
                    <span class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                      Small
                    </span>
                    <div v-if="selectedProfile === 'small_scale'" class="w-5 h-5 rounded-full bg-info-500 flex items-center justify-center">
                      <CheckCircleIcon class="w-4 h-4 text-white" />
                    </div>
                  </div>
                  <div class="text-2xl font-bold text-gray-900 dark:text-white">
                    &lt;100
                  </div>
                  <div class="text-xs text-gray-600 dark:text-gray-400">
                    Users
                  </div>
                  <div class="flex items-center text-xs text-gray-500 dark:text-gray-400 mt-2">
                    <InformationCircleIcon class="w-3 h-3 mr-1" />
                    Hover to see params
                  </div>
                </div>
              </button>
              <!-- Tooltip with Teleport -->
              <Teleport to="body">
                <div
                  v-if="tooltipVisible.small"
                  :style="tooltipPosition.small"
                  class="fixed pointer-events-none z-[99999] transition-opacity duration-200"
                >
                  <div class="bg-gray-900 dark:bg-gray-800 text-white text-xs rounded-lg shadow-xl border border-gray-700 p-3 w-72 max-h-96 overflow-hidden">
                    <div class="font-semibold mb-2 text-info-400">Small Scale Parameters (50+)</div>
                    <div class="space-y-1 text-gray-300">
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
                    <div class="mt-2 pt-2 border-t border-gray-700 text-center text-gray-400">
                      Memory-friendly settings
                    </div>
                  </div>
                  <div class="w-3 h-3 bg-gray-900 dark:bg-gray-800 border-r border-b border-gray-700 transform rotate-45 absolute left-1/2 -translate-x-1/2 -bottom-1.5"></div>
                </div>
              </Teleport>
            </div>

            <!-- Medium Scale Card -->
            <div class="relative">
              <button
                ref="mediumScaleCard"
                @mouseenter="showTooltip('medium')"
                @mouseleave="hideTooltip('medium')"
                @click="selectedProfile = 'medium_scale'; updateProfileRecommendation()"
                type="button"
                :class="[
                  'relative p-4 rounded-lg border-2 transition-all duration-200 text-left w-full',
                  selectedProfile === 'medium_scale'
                    ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/40 shadow-md'
                    : 'border-gray-200 dark:border-gray-700 hover:border-primary-300 dark:hover:border-primary-700 bg-white dark:bg-gray-800/50'
                ]"
              >
                <div class="flex flex-col space-y-2">
                  <div class="flex items-center justify-between">
                    <span class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                      Medium
                    </span>
                    <div v-if="selectedProfile === 'medium_scale'" class="w-5 h-5 rounded-full bg-primary-500 flex items-center justify-center">
                      <CheckCircleIcon class="w-4 h-4 text-white" />
                    </div>
                  </div>
                  <div class="text-2xl font-bold text-gray-900 dark:text-white">
                    100-500
                  </div>
                  <div class="text-xs text-gray-600 dark:text-gray-400">
                    Users
                  </div>
                  <div class="flex items-center text-xs text-gray-500 dark:text-gray-400 mt-2">
                    <InformationCircleIcon class="w-3 h-3 mr-1" />
                    Hover to see params
                  </div>
                </div>
              </button>
              <!-- Tooltip with Teleport -->
              <Teleport to="body">
                <div
                  v-if="tooltipVisible.medium"
                  :style="tooltipPosition.medium"
                  class="fixed pointer-events-none z-[99999] transition-opacity duration-200"
                >
                  <div class="bg-gray-900 dark:bg-gray-800 text-white text-xs rounded-lg shadow-xl border border-gray-700 p-3 w-72 max-h-96 overflow-hidden">
                    <div class="font-semibold mb-2 text-primary-400">Medium Scale Parameters (50+)</div>
                    <div class="space-y-1 text-gray-300">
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
                    <div class="mt-2 pt-2 border-t border-gray-700 text-center text-gray-400">
                      Balanced performance
                    </div>
                  </div>
                  <div class="w-3 h-3 bg-gray-900 dark:bg-gray-800 border-r border-b border-gray-700 transform rotate-45 absolute left-1/2 -translate-x-1/2 -bottom-1.5"></div>
                </div>
              </Teleport>
            </div>

            <!-- Large Scale Card -->
            <div class="relative">
              <button
                ref="largeScaleCard"
                @mouseenter="showTooltip('large')"
                @mouseleave="hideTooltip('large')"
                @click="selectedProfile = 'large_scale'; updateProfileRecommendation()"
                type="button"
                :class="[
                  'relative p-4 rounded-lg border-2 transition-all duration-200 text-left w-full',
                  selectedProfile === 'large_scale'
                    ? 'border-secondary-500 bg-secondary-50 dark:bg-secondary-900/40 shadow-md'
                    : 'border-gray-200 dark:border-gray-700 hover:border-secondary-300 dark:hover:border-secondary-700 bg-white dark:bg-gray-800/50'
                ]"
              >
                <div class="flex flex-col space-y-2">
                  <div class="flex items-center justify-between">
                    <span class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                      Large
                    </span>
                    <div v-if="selectedProfile === 'large_scale'" class="w-5 h-5 rounded-full bg-secondary-500 flex items-center justify-center">
                      <CheckCircleIcon class="w-4 h-4 text-white" />
                    </div>
                  </div>
                  <div class="text-2xl font-bold text-gray-900 dark:text-white">
                    500+
                  </div>
                  <div class="text-xs text-gray-600 dark:text-gray-400">
                    Users
                  </div>
                  <div class="flex items-center text-xs text-gray-500 dark:text-gray-400 mt-2">
                    <InformationCircleIcon class="w-3 h-3 mr-1" />
                    Hover to see params
                  </div>
                </div>
              </button>
              <!-- Tooltip with Teleport -->
              <Teleport to="body">
                <div
                  v-if="tooltipVisible.large"
                  :style="tooltipPosition.large"
                  class="fixed pointer-events-none z-[99999] transition-opacity duration-200"
                >
                  <div class="bg-gray-900 dark:bg-gray-800 text-white text-xs rounded-lg shadow-xl border border-gray-700 p-3 w-72 max-h-96 overflow-hidden">
                    <div class="font-semibold mb-2 text-secondary-400">Large Scale Parameters (50+)</div>
                    <div class="space-y-1 text-gray-300">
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
                    <div class="mt-2 pt-2 border-t border-gray-700 text-center text-gray-400">
                      Maximum throughput
                    </div>
                  </div>
                  <div class="w-3 h-3 bg-gray-900 dark:bg-gray-800 border-r border-b border-gray-700 transform rotate-45 absolute left-1/2 -translate-x-1/2 -bottom-1.5"></div>
                </div>
              </Teleport>
            </div>
          </div>

          <!-- Expected Users Input with Stepper -->
          <div class="bg-white dark:bg-gray-800/50 rounded-lg p-4 border border-gray-200 dark:border-gray-700">
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              Expected User Count
            </label>
            <div class="flex items-center space-x-3">
              <button
                @click="expectedUserCount = Math.max(1, expectedUserCount - 10)"
                type="button"
                class="p-2 rounded-lg border border-gray-300 dark:border-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors"
              >
                <svg class="w-5 h-5 text-gray-600 dark:text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 12H4" />
                </svg>
              </button>
              <input
                v-model.number="expectedUserCount"
                type="number"
                min="1"
                step="10"
                class="flex-1 text-center text-lg font-semibold rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 px-4 py-2 text-gray-900 dark:text-white focus:border-info-500 focus:ring-2 focus:ring-info-500/20"
              />
              <button
                @click="expectedUserCount += 10"
                type="button"
                class="p-2 rounded-lg border border-gray-300 dark:border-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors"
              >
                <svg class="w-5 h-5 text-gray-600 dark:text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
                </svg>
              </button>
            </div>
            <p v-if="profileRecommendation" class="mt-2 text-xs text-center" :class="profileRecommendation.startsWith('⚠️') ? 'text-warning-600 dark:text-warning-400' : 'text-success-600 dark:text-success-400'">
              {{ profileRecommendation }}
            </p>
          </div>

          <!-- Load Profile Button -->
          <button
            @click="loadProfileTemplate"
            type="button"
            class="w-full inline-flex items-center justify-center gap-2 px-6 py-3 text-sm font-semibold text-white bg-gradient-to-r from-info-600 to-primary-600 hover:from-info-700 hover:to-primary-700 rounded-lg shadow-md hover:shadow-lg transition-all duration-200"
          >
            <ArrowDownTrayIcon class="h-5 w-5" />
            Load Profile Template
            <span class="px-2 py-0.5 text-xs font-medium bg-white/20 rounded-full">
              50+ params
            </span>
          </button>
        </div>
      </div>

      <!-- Applied sysctl Parameters - Collapsible -->
      <div class="border border-gray-200 dark:border-gray-700 rounded-xl overflow-hidden">
        <!-- Header -->
        <button
          @click="sysctlExpanded = !sysctlExpanded"
          class="w-full px-6 py-4 bg-gray-50 dark:bg-gray-800/50 flex items-center justify-between hover:bg-gray-100 dark:hover:bg-gray-800 transition-colors"
        >
          <div class="flex items-center space-x-3">
            <component :is="sysctlExpanded ? ChevronDownIcon : ChevronRightIcon" class="h-5 w-5 text-gray-500 dark:text-gray-400" />
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
              Applied sysctl Parameters
            </h3>
            <span class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-primary-100 dark:bg-primary-900/40 text-primary-800 dark:text-primary-300">
              {{ systemConfigData.sysctl.length }} parameters
            </span>
          </div>
          <div class="flex items-center space-x-2">
            <button
              v-if="systemConfigData.sysctl.length > 0"
              @click.stop="clearSysctlParams"
              type="button"
              class="inline-flex items-center px-3 py-1 text-xs font-medium text-error-600 dark:text-error-400 hover:bg-error-50 dark:hover:bg-error-900/20 rounded-md transition-colors"
            >
              Clear All
            </button>
            <button
              @click.stop="addSysctlParam"
              type="button"
              class="inline-flex items-center px-3 py-1 text-xs font-medium text-info-600 dark:text-info-400 hover:bg-info-50 dark:hover:bg-info-900/20 rounded-md transition-colors"
            >
              <PlusIcon class="h-4 w-4 mr-1" />
              Add Parameter
            </button>
          </div>
        </button>

        <!-- Content -->
        <div v-show="sysctlExpanded" class="px-6 py-4 space-y-2 bg-white dark:bg-gray-800">
          <div
            v-for="(param, index) in systemConfigData.sysctl"
            :key="index"
            class="flex items-center space-x-2 group"
          >
            <input
              v-model="param.key"
              type="text"
              placeholder="net.ipv4.ip_forward"
              class="flex-1 rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 px-3 py-2 text-sm text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-2 focus:ring-info-500/20"
            />
            <input
              v-model="param.value"
              type="text"
              placeholder="1"
              class="w-40 rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 px-3 py-2 text-sm text-gray-900 dark:text-white focus:border-info-500 focus:outline-none focus:ring-2 focus:ring-info-500/20"
            />
            <!-- Status Badge -->
            <div v-if="parameterStatus[param.key]" class="flex items-center min-w-[80px]">
              <!-- Success Badge -->
              <div v-if="parameterStatus[param.key].status === 'success'"
                   class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-md bg-success-100 dark:bg-success-900/40 text-success-800 dark:text-success-300 text-xs font-medium"
                   title="Applied successfully">
                <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
                </svg>
                <span>OK</span>
              </div>
              <!-- Failed Badge with Tooltip -->
              <div v-else-if="parameterStatus[param.key].status === 'failed'"
                   class="relative inline-block">
                <div class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-md bg-error-100 dark:bg-error-900/40 text-error-800 dark:text-error-300 text-xs font-medium cursor-help"
                     @mouseenter="showErrorTooltip(param.key)"
                     @mouseleave="hideErrorTooltip(param.key)">
                  <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
                  </svg>
                  <span>Failed</span>
                </div>
                <!-- Error Tooltip -->
                <div v-if="errorTooltipVisible[param.key] && parameterStatus[param.key].error"
                     class="absolute right-0 bottom-full mb-2 z-[9999] w-80 px-3 py-2.5 text-xs text-white bg-gray-900 dark:bg-gray-800 rounded-lg shadow-xl border border-gray-700 pointer-events-none">
                  <div class="font-semibold mb-1.5 text-error-400 flex items-center gap-1.5">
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
                  </div>
                  <div class="text-gray-300 leading-relaxed">{{ parameterStatus[param.key].error }}</div>
                  <div class="absolute right-6 top-full w-2 h-2 bg-gray-900 dark:bg-gray-800 border-r border-b border-gray-700 transform rotate-45"></div>
                </div>
              </div>
            </div>
            <div v-else class="min-w-[80px]"></div>
            <button
              @click="removeSysctlParam(index)"
              type="button"
              class="p-2 text-gray-400 dark:text-gray-500 hover:text-error-600 dark:hover:text-error-400 hover:bg-error-50 dark:hover:bg-error-900/20 rounded-md transition-colors"
              title="Remove parameter"
            >
              <XMarkIcon class="h-5 w-5" />
            </button>
          </div>
          <p v-if="systemConfigData.sysctl.length === 0" class="text-sm text-gray-500 dark:text-gray-400 italic text-center py-4">
            No sysctl parameters configured. Select a profile template above or add parameters manually.
          </p>
        </div>
      </div>

      <!-- Save Button -->
      <div class="flex justify-end space-x-3">
        <button
          @click="resetConfiguration"
          type="button"
          class="px-4 py-2 border border-gray-300 dark:border-gray-600 rounded-lg text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-800 hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors"
        >
          Reset
        </button>
        <button
          @click="saveConfiguration"
          :disabled="isSaving"
          type="button"
          class="inline-flex items-center px-6 py-2 border border-transparent rounded-lg text-sm font-semibold text-white bg-info-600 hover:bg-info-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          <ArrowUpTrayIcon v-if="!isSaving" class="h-5 w-5 mr-2" />
          <svg v-else class="animate-spin h-5 w-5 mr-2" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
          </svg>
          {{ isSaving ? 'Saving...' : 'Save Configuration' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted, Teleport } from 'vue'
import {
  CheckCircleIcon,
  InformationCircleIcon,
  ArrowDownTrayIcon,
  ChevronDownIcon,
  ChevronRightIcon,
  PlusIcon,
  XMarkIcon,
  ArrowUpTrayIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
import { SYSCTL_PROFILES, getRecommendedProfile, profileToSysctlArray } from '@/config/sysctlProfiles.js'
import { useToast } from '@/composables/useToast'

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
      profileRecommendation.value = `⚠️ Recommended: ${SYSCTL_PROFILES[recommended].name}`
    } else {
      profileRecommendation.value = `✓ Optimal profile for ${expectedUserCount.value} users`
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
  toast.success(`Loaded ${profile.name} - ${paramCount} sysctl parameters configured`)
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
  toast.success('Cleared all sysctl parameters')
}

const resetConfiguration = () => {
  systemConfigData.value.sysctl = [...originalConfig.value.sysctl]
  securityMetricsConfig.value = {
    interval_sec: originalConfig.value.security_metrics_interval_sec || 10,
    enabled: originalConfig.value.metrics_collection_enabled !== false
  }
  toast.success('Reset to original configuration')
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

        // Load security metrics configuration from backend
        securityMetricsConfig.value = {
          enabled: desiredState.metrics_collection_enabled !== false,
          interval_sec: desiredState.security_metrics_interval_sec || 10
        }

        // Store original config
        originalConfig.value.sysctl = [...systemConfigData.value.sysctl]
        originalConfig.value.security_metrics_interval_sec = securityMetricsConfig.value.interval_sec
        originalConfig.value.metrics_collection_enabled = securityMetricsConfig.value.enabled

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
      }
    })
  } catch (error) {
    console.error('Failed to load agent configuration:', error)
    toast.error('Failed to load configuration')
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

  console.log('Parsing error message:', errorMessage)
  console.log('Total sysctl params:', Object.keys(sysctlParams).length)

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

  console.log(`Found ${errorEntries.length} error entries`)

  errorEntries.forEach((entry, idx) => {
    const trimmedEntry = entry.trim()
    if (!trimmedEntry || trimmedEntry === ')') return

    console.log(`Parsing entry ${idx}:`, trimmedEntry.substring(0, 100))

    // Extract parameter name from error messages like:
    // "vm.overcommit_memory: exit status 1 (output: sysctl: permission denied on key "vm.overcommit_memory"
    // Match pattern: "parameter.name: error details"
    const match = trimmedEntry.match(/^([a-z0-9._-]+):\s*(.+)/)
    if (match) {
      const paramName = match[1].trim()
      const error = match[2].trim()

      console.log(`  -> Matched param: ${paramName}`)

      // Check if this is actually a sysctl parameter
      if (!sysctlParams[paramName]) {
        console.log(`  -> Not in sysctl params, skipping`)
        return
      }

      failedParams.add(paramName)

      // Determine error type and icon
      let errorType = 'Unknown error'
      let errorIcon = 'exclamation'

      if (error.includes('permission denied')) {
        errorType = 'Permission denied - requires elevated privileges'
        errorIcon = 'lock'
      } else if (error.includes('No such file or directory') || error.includes('cannot stat')) {
        errorType = 'Kernel module not available on this system'
        errorIcon = 'warning'
      } else if (error.includes('Invalid argument')) {
        errorType = 'Invalid value for this parameter'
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

      console.log(`  -> Status: failed - ${errorType}`)
    } else {
      console.log(`  -> No regex match for entry`)
    }
  })

  // Mark remaining as success
  Object.keys(sysctlParams).forEach(key => {
    if (!failedParams.has(key)) {
      parameterStatus.value[key] = { status: 'success' }
    }
  })

  console.log('Parameter status parsed:', {
    total: Object.keys(sysctlParams).length,
    success: Object.values(parameterStatus.value).filter(s => s.status === 'success').length,
    failed: failedParams.size,
    failedList: Array.from(failedParams)
  })
}

// Save security metrics configuration (separate module)
const saveSecurityMetricsConfig = async () => {
  isSavingMetrics.value = true
  try {
    // Validate interval range
    if (securityMetricsConfig.value.interval_sec < 5 || securityMetricsConfig.value.interval_sec > 300) {
      toast.error('Interval must be between 5 and 300 seconds')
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

    toast.success(`Security metrics configuration saved! Collection interval: ${securityMetricsConfig.value.interval_sec}s`)
  } catch (error) {
    console.error('Failed to save security metrics configuration:', error)
    toast.error('Failed to save security metrics configuration: ' + (error.message || 'Unknown error'))
  } finally {
    isSavingMetrics.value = false
  }
}

// Save configuration
const saveConfiguration = async () => {
  isSaving.value = true
  try {
    const desiredState = {
      sysctl: Object.fromEntries(
        systemConfigData.value.sysctl.map(p => [p.key, p.value])
      ),
      packages: systemConfigData.value.packages,
      kernel_modules: systemConfigData.value.kernel_modules,
      _metadata: {
        profile: selectedProfile.value,
        savedAt: new Date().toISOString()
      }
    }

    await apiRequest(`/api/v1/admin/agent/${props.serverId}/config/system_config`, {
      method: 'POST',
      data: {
        desired_state: desiredState,
        change_reason: `System configuration update via UI - ${SYSCTL_PROFILES[selectedProfile.value]?.name || selectedProfile.value}`,
        notify_agent: true
      }
    })

    // Update original config and active profile
    originalConfig.value.sysctl = [...systemConfigData.value.sysctl]
    activeProfile.value = selectedProfile.value

    toast.success(`${SYSCTL_PROFILES[selectedProfile.value]?.name} configuration saved successfully!`)

    // Reload configuration after 2 seconds to get apply status
    setTimeout(async () => {
      await loadConfiguration()
      const successCount = Object.values(parameterStatus.value).filter(s => s.status === 'success').length
      const failedCount = Object.values(parameterStatus.value).filter(s => s.status === 'failed').length

      if (failedCount > 0) {
        toast.warning(`Applied: ${successCount} succeeded, ${failedCount} failed (hover for details)`)
      } else {
        toast.success(`All ${successCount} parameters applied successfully!`)
      }
    }, 2000)
  } catch (error) {
    console.error('Failed to save configuration:', error)
    toast.error('Failed to save configuration: ' + (error.message || 'Unknown error'))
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

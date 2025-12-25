<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
    <div class="mb-6">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-2xl font-bold text-gray-900 dark:text-white">Data Retention Management</h2>
          <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
            Configure retention policies, monitor storage, and manage data lifecycle
          </p>
        </div>
        <div class="flex space-x-3">
          <!-- Aggregation Toggle -->
          <div v-if="aggregationConfig" class="flex items-center space-x-2 px-3 py-1.5 bg-gray-50 dark:bg-gray-700 rounded-md border border-gray-200 dark:border-gray-600">
            <span class="text-xs font-medium text-gray-700 dark:text-gray-200">
              Aggregation
            </span>
            <button
              @click="toggleAggregation(!aggregationConfig.enabled)"
              :disabled="togglingAggregation"
              :class="[
                aggregationConfig.enabled
                  ? 'bg-info-600 hover:bg-info-700'
                  : 'bg-gray-300 dark:bg-gray-600 hover:bg-gray-400 dark:hover:bg-gray-500',
                'relative inline-flex h-5 w-9 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-info-500 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed'
              ]"
            >
              <span
                :class="[
                  aggregationConfig.enabled ? 'translate-x-4' : 'translate-x-0',
                  'pointer-events-none inline-block h-4 w-4 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                ]"
              />
            </button>
          </div>

          <button
            @click="refreshData"
            :disabled="loading"
            class="inline-flex items-center px-4 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm text-sm font-medium text-gray-700 dark:text-gray-200 bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600 disabled:opacity-50"
          >
            <ArrowPathIcon class="h-5 w-5 mr-2" :class="{ 'animate-spin': loading }" />
            Refresh
          </button>
          <button
            @click="showAggregateModal = true"
            class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-info-600 hover:bg-info-700"
          >
            <PlayIcon class="h-5 w-5 mr-2" />
            Trigger Aggregation
          </button>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="space-y-8">
      <!-- Storage Overview Section -->
      <section class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
        <!-- Current Size Card -->
        <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <CircleStackIcon class="h-6 w-6 text-gray-400" />
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">
                    Current Size
                  </dt>
                  <dd class="text-lg font-semibold text-gray-900 dark:text-white">
                    {{ formatBytes(storageStatus?.current_size_bytes || 0) }}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <!-- Target Size Card -->
        <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <ChartBarIcon class="h-6 w-6 text-info-400" />
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">
                    Target Size
                  </dt>
                  <dd class="text-lg font-semibold text-gray-900 dark:text-white">
                    {{ formatBytes(storageStatus?.target_size_bytes || 0) }}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <!-- Storage Saved Card -->
        <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <ArrowTrendingDownIcon class="h-6 w-6 text-success-400" />
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">
                    Storage Saved
                  </dt>
                  <dd class="text-lg font-semibold text-success-600 dark:text-success-400">
                    {{ formatBytes(storageStatus?.saved_bytes || 0) }}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <!-- Savings Percent Card -->
        <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <SparklesIcon class="h-6 w-6 text-secondary-400" />
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">
                    Savings
                  </dt>
                  <dd class="text-lg font-semibold text-secondary-600 dark:text-secondary-400">
                    {{ (storageStatus?.savings_percent || 0).toFixed(1) }}%
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Configuration Cards in 2 Columns -->
      <section class="grid grid-cols-1 lg:grid-cols-2 gap-8">
        <!-- Active Configuration Card -->
        <div class="bg-white dark:bg-gray-800 shadow rounded-lg">
          <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
            <h3 class="text-lg font-medium text-gray-900 dark:text-white">
              Active Retention Policy
            </h3>
          </div>
            <div class="px-6 py-5">
              <div v-if="activeConfig" class="space-y-4">
                <!-- Preset Badge -->
                <div class="flex items-center justify-between">
                  <div class="flex items-center space-x-3">
                    <span class="inline-flex items-center px-3 py-1 rounded-full text-sm font-medium"
                          :class="getPresetClass(activeConfig.preset)">
                      {{ getPresetLabel(activeConfig.preset) }}
                    </span>
                    <span v-if="activeConfig.enabled" class="inline-flex items-center px-2 py-1 rounded text-xs font-medium bg-success-100 text-success-800 dark:bg-success-900 dark:text-success-200">
                      Active
                    </span>
                  </div>
                  <button
                    @click="showConfigModal = true"
                    class="text-sm text-info-600 dark:text-info-400 hover:text-info-500 font-medium"
                  >
                    Change Policy
                  </button>
                </div>

                <!-- Retention Details -->
                <div class="space-y-4">
                  <!-- Aggregated Metrics Retention -->
                  <div>
                    <div class="text-xs font-medium text-gray-700 dark:text-gray-300 mb-2">
                      Aggregated Metrics Retention
                    </div>
                    <div class="grid grid-cols-3 gap-4">
                      <div class="border border-gray-200 dark:border-gray-700 rounded-lg p-4">
                        <div class="text-sm text-gray-500 dark:text-gray-400">Raw Data</div>
                        <div class="mt-1 text-2xl font-semibold text-gray-900 dark:text-white">
                          {{ activeConfig.raw_retention_hours }}h
                        </div>
                      </div>
                      <div class="border border-gray-200 dark:border-gray-700 rounded-lg p-4">
                        <div class="text-sm text-gray-500 dark:text-gray-400">1-Minute</div>
                        <div class="mt-1 text-2xl font-semibold text-gray-900 dark:text-white">
                          {{ activeConfig.one_min_retention_days }}d
                        </div>
                      </div>
                      <div class="border border-gray-200 dark:border-gray-700 rounded-lg p-4">
                        <div class="text-sm text-gray-500 dark:text-gray-400">5-Minute</div>
                        <div class="mt-1 text-2xl font-semibold text-gray-900 dark:text-white">
                          {{ activeConfig.five_min_retention_days }}d
                        </div>
                      </div>
                      <div class="border border-gray-200 dark:border-gray-700 rounded-lg p-4">
                        <div class="text-sm text-gray-500 dark:text-gray-400">Hourly</div>
                        <div class="mt-1 text-2xl font-semibold text-gray-900 dark:text-white">
                          {{ activeConfig.hourly_retention_days }}d
                        </div>
                      </div>
                      <div class="border border-gray-200 dark:border-gray-700 rounded-lg p-4">
                        <div class="text-sm text-gray-500 dark:text-gray-400">Daily</div>
                        <div class="mt-1 text-2xl font-semibold text-gray-900 dark:text-white">
                          {{ activeConfig.daily_retention_days || 0 }}d
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Non-Aggregated Event Logs Retention -->
                  <div>
                    <div class="text-xs font-medium text-gray-700 dark:text-gray-300 mb-2">
                      Event Logs Retention (Non-Aggregated)
                    </div>
                    <div class="border border-secondary-200 dark:border-secondary-700 rounded-lg p-4 bg-secondary-50/30 dark:bg-secondary-900/10">
                      <div class="flex items-center justify-between">
                        <div>
                          <div class="text-sm text-gray-500 dark:text-gray-400">Security Alerts & Events</div>
                          <div class="text-xs text-gray-400 dark:text-gray-500 mt-0.5">
                            Suricata, CrowdSec, Health Status
                          </div>
                        </div>
                        <div class="text-2xl font-semibold text-secondary-900 dark:text-secondary-100">
                          {{ activeConfig.non_aggregated_retention_days || 730 }}d
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Configuration Metadata -->
                <div class="text-xs text-gray-500 dark:text-gray-400 space-y-1">
                  <div>Updated: {{ formatDate(activeConfig.updated_at) }}</div>
                  <div v-if="activeConfig.updated_by">By: {{ activeConfig.updated_by }}</div>
                  <div v-if="activeConfig.change_reason">Reason: {{ activeConfig.change_reason }}</div>
                </div>
              </div>
              <div v-else class="text-center py-8">
                <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-gray-400" />
                <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
                  No active retention policy configured
                </p>
                <button
                  @click="showConfigModal = true"
                  class="mt-4 inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-info-600 hover:bg-info-700"
                >
                  Configure Policy
                </button>
              </div>
            </div>
          </div>

        <!-- Recent Jobs Card -->
        <div class="bg-white dark:bg-gray-800 shadow rounded-lg">
          <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
            <h3 class="text-lg font-medium text-gray-900 dark:text-white">
              Recent Jobs
            </h3>
          </div>
          <div class="px-6 py-5">
            <div v-if="jobHistory?.length" class="space-y-3">
              <div v-for="job in jobHistory.slice(0, 5)" :key="job.id"
                   class="border border-gray-200 dark:border-gray-700 rounded-lg p-3"
                   :class="{ 'border-info-300 dark:border-info-700 bg-info-50/30 dark:bg-info-900/10': job.is_dry_run }">
                <div class="flex items-center justify-between mb-2">
                  <div class="flex items-center space-x-2">
                    <span class="text-xs font-medium text-gray-500 dark:text-gray-400">
                      {{ job.job_type }}
                    </span>
                    <span v-if="job.is_dry_run"
                          class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-info-100 text-info-800 dark:bg-info-900 dark:text-info-200">
                      Dry Run
                    </span>
                  </div>
                  <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium"
                        :class="getStatusClass(job.status)">
                    {{ job.status }}
                  </span>
                </div>
                <div class="text-sm text-gray-900 dark:text-white mb-1">
                  {{ job.job_name }}
                </div>
                <div class="flex items-center justify-between text-xs text-gray-500 dark:text-gray-400">
                  <span>{{ formatDate(job.start_time) }}</span>
                  <span v-if="job.metrics?.duration_ms">
                    {{ formatDuration(job.metrics.duration_ms) }}
                  </span>
                </div>
                <div v-if="job.metrics?.rows_processed" class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                  {{ job.is_dry_run ? 'Would delete:' : 'Processed:' }} {{ job.metrics.rows_processed.toLocaleString() }} rows
                </div>
              </div>
            </div>
            <div v-else class="text-center py-8 text-sm text-gray-500 dark:text-gray-400">
              No job history available
            </div>
          </div>
        </div>
      </section>

      <!-- Snapshot and Cleanup Cards in 2 Columns -->
      <section class="grid grid-cols-1 lg:grid-cols-2 gap-8">
        <!-- Snapshot Interval Configuration Card -->
        <div class="bg-white dark:bg-gray-800 shadow rounded-lg">
          <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
            <h3 class="text-lg font-medium text-gray-900 dark:text-white">
              Storage Snapshot Interval
            </h3>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
              Configure how often storage snapshots are recorded for monitoring
            </p>
          </div>
            <div class="px-6 py-5">
              <div v-if="snapshotConfig" class="space-y-4">
                <!-- Auto-Snapshot Toggle -->
                <div class="flex items-center justify-between p-4 bg-gray-50 dark:bg-gray-700 rounded-lg">
                  <div class="flex-1">
                    <div class="flex items-center">
                      <h4 class="text-sm font-medium text-gray-900 dark:text-white">
                        Automatic Snapshots
                      </h4>
                      <span
                        v-if="snapshotConfig.enabled"
                        class="ml-2 inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-success-100 text-success-800 dark:bg-success-900 dark:text-success-200"
                      >
                        Active
                      </span>
                      <span
                        v-else
                        class="ml-2 inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-gray-100 text-gray-800 dark:bg-gray-900 dark:text-gray-200"
                      >
                        Inactive
                      </span>
                    </div>
                    <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
                      {{ snapshotConfig.enabled
                        ? `Snapshots are recorded every ${snapshotConfig.interval_minutes} minutes`
                        : 'Automatic snapshot recording is currently disabled'
                      }}
                    </p>
                    <p v-if="snapshotConfig.enabled && snapshotConfig.next_snapshot_at" class="mt-1 text-xs text-info-600 dark:text-info-400">
                      Next snapshot: {{ formatDate(snapshotConfig.next_snapshot_at) }}
                    </p>
                    <p v-else-if="snapshotConfig.enabled && snapshotConfig.last_snapshot_at" class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                      Last snapshot: {{ formatDate(snapshotConfig.last_snapshot_at) }}
                    </p>
                  </div>
                  <Switch
                    :modelValue="snapshotConfig.enabled"
                    @update:modelValue="toggleSnapshotEnabled"
                    :disabled="updatingSnapshot"
                    :class="[
                      snapshotConfig.enabled ? 'bg-info-600' : 'bg-gray-200 dark:bg-gray-600',
                      'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-info-500 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed'
                    ]"
                  >
                    <span
                      :class="[
                        snapshotConfig.enabled ? 'translate-x-5' : 'translate-x-0',
                        'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                      ]"
                    />
                  </Switch>
                </div>

                <!-- Current Interval Display -->
                <div class="flex items-center justify-between">
                  <div>
                    <div class="text-sm text-gray-500 dark:text-gray-400">Current Interval</div>
                    <div class="mt-1 text-3xl font-bold text-gray-900 dark:text-white">
                      {{ snapshotConfig.interval_minutes }} min
                    </div>
                    <div class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                      {{ formatIntervalDescription(snapshotConfig.interval_minutes) }}
                    </div>
                  </div>
                  <button
                    @click="showSnapshotModal = true"
                    class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-info-600 hover:bg-info-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-info-500"
                  >
                    <ClockIcon class="h-5 w-5 mr-2" />
                    Change Interval
                  </button>
                </div>

                <!-- Quick Presets -->
                <div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
                  <button
                    v-for="preset in snapshotPresets"
                    :key="preset.minutes"
                    @click="applySnapshotPreset(preset.minutes)"
                    :disabled="snapshotConfig.interval_minutes === preset.minutes || updatingSnapshot"
                    :class="[
                      snapshotConfig.interval_minutes === preset.minutes
                        ? 'bg-info-100 dark:bg-info-900 border-info-500 text-info-700 dark:text-info-200'
                        : 'bg-white dark:bg-gray-700 border-gray-300 dark:border-gray-600 text-gray-700 dark:text-gray-200 hover:bg-gray-50 dark:hover:bg-gray-600',
                      'border-2 rounded-lg p-3 text-center transition-colors disabled:opacity-50 disabled:cursor-not-allowed'
                    ]"
                  >
                    <div class="text-lg font-semibold">{{ preset.minutes }} min</div>
                    <div class="text-xs mt-1">{{ preset.label }}</div>
                  </button>
                </div>

                <!-- Configuration Metadata -->
                <div class="text-xs text-gray-500 dark:text-gray-400 space-y-1 pt-3 border-t border-gray-200 dark:border-gray-700">
                  <div>Last Updated: {{ formatDate(snapshotConfig.updated_at) }}</div>
                  <div v-if="snapshotConfig.updated_by">By: {{ snapshotConfig.updated_by }}</div>
                  <div v-if="snapshotConfig.change_reason" class="flex items-start">
                    <span class="font-medium mr-1">Reason:</span>
                    <span>{{ snapshotConfig.change_reason }}</span>
                  </div>
                </div>
              </div>
              <div v-else class="text-center py-8">
                <ClockIcon class="mx-auto h-12 w-12 text-gray-400" />
                <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
                  Loading snapshot configuration...
                </p>
              </div>
            </div>
          </div>

        <!-- Automatic Cleanup Configuration -->
        <div class="bg-white dark:bg-gray-800 shadow rounded-lg">
          <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-lg font-medium text-gray-900 dark:text-white">
                  Automatic Cleanup
                </h3>
                <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
                  Enable automated cleanup based on retention policy settings
                </p>
              </div>
                <button
                  @click="toggleCleanup"
                  :disabled="loading"
                  :class="[
                    activeConfig?.cleanup_enabled
                      ? 'bg-info-600 hover:bg-info-700'
                      : 'bg-gray-300 dark:bg-gray-600 hover:bg-gray-400 dark:hover:bg-gray-500',
                    'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-info-500 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed'
                  ]"
                >
                  <span
                    :class="[
                      activeConfig?.cleanup_enabled ? 'translate-x-5' : 'translate-x-0',
                      'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                    ]"
                  />
                </button>
              </div>
            </div>

            <div class="px-6 py-5" v-if="activeConfig">
              <div class="flex items-center space-x-2 mb-4">
                <span
                  :class="[
                    activeConfig.cleanup_enabled ? 'bg-success-100 text-success-800 dark:bg-success-900 dark:text-success-300' : 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-300',
                    'inline-flex items-center px-3 py-1 rounded-full text-sm font-medium'
                  ]"
                >
                  <span
                    :class="[
                      activeConfig.cleanup_enabled ? 'bg-success-500' : 'bg-gray-400',
                      'w-2 h-2 rounded-full mr-2'
                    ]"
                  ></span>
                  {{ activeConfig.cleanup_enabled ? 'Active' : 'Inactive' }}
                </span>
                <span v-if="activeConfig.cleanup_enabled" class="text-xs text-gray-500 dark:text-gray-400">
                  Running every {{ activeConfig.cleanup_interval_hours }}h
                </span>
              </div>

              <div v-if="activeConfig.cleanup_enabled" class="space-y-4">
                <!-- Dry Run Mode Toggle -->
                <div class="bg-info-50 dark:bg-info-900/20 border border-info-200 dark:border-info-800 rounded-lg p-4">
                  <div class="flex items-center justify-between">
                    <div class="flex-1">
                      <div class="flex items-center space-x-2">
                        <label class="text-sm font-medium text-gray-900 dark:text-white">
                          Dry Run Mode
                        </label>
                        <span
                          v-if="activeConfig.dry_run"
                          class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-info-100 text-info-800 dark:bg-info-900 dark:text-info-200"
                        >
                          Test Mode
                        </span>
                      </div>
                      <p class="mt-1 text-xs text-gray-600 dark:text-gray-400">
                        Simulate cleanup without deleting data. View results in Recent Jobs.
                      </p>
                    </div>
                    <button
                      @click="toggleDryRun"
                      :disabled="loading"
                      :class="[
                        activeConfig.dry_run
                          ? 'bg-info-600 hover:bg-info-700'
                          : 'bg-gray-300 dark:bg-gray-600 hover:bg-gray-400 dark:hover:bg-gray-500',
                        'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-info-500 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed ml-4'
                      ]"
                    >
                      <span
                        :class="[
                          activeConfig.dry_run ? 'translate-x-5' : 'translate-x-0',
                          'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                        ]"
                      />
                    </button>
                  </div>
                </div>

                <!-- Cleanup Interval -->
                <div>
                  <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                    Cleanup Interval
                  </label>
                  <div class="flex items-center justify-between mb-2">
                    <span class="text-sm text-gray-600 dark:text-gray-400">Run cleanup every</span>
                    <span class="text-sm font-semibold text-gray-900 dark:text-white">
                      {{ cleanupIntervalHours }} hours
                    </span>
                  </div>
                  <input
                    type="range"
                    v-model.number="cleanupIntervalHours"
                    @change="updateCleanupInterval"
                    min="1"
                    max="168"
                    class="w-full h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer dark:bg-gray-700"
                  />
                  <div class="flex justify-between text-xs text-gray-500 dark:text-gray-400 mt-1">
                    <span>1h</span>
                    <span>7d (168h)</span>
                  </div>
                </div>

                <!-- Next Cleanup Run -->
                <div class="bg-gray-50 dark:bg-gray-700/50 border border-gray-200 dark:border-gray-600 rounded-lg p-4">
                  <div class="flex items-center justify-between">
                    <div>
                      <div class="text-sm font-medium text-gray-900 dark:text-white mb-1">
                        Next Cleanup Run
                      </div>
                      <div class="text-xs text-gray-600 dark:text-gray-400">
                        {{ nextCleanupTime }}
                      </div>
                    </div>
                    <div class="text-right">
                      <div class="text-lg font-semibold text-info-600 dark:text-info-400">
                        {{ nextCleanupCountdown }}
                      </div>
                      <div v-if="lastCleanupTime" class="text-xs text-gray-500 dark:text-gray-400">
                        Last run: {{ lastCleanupTime }}
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
      </section>

      <!-- Storage History Chart - Full Width -->
      <section>
        <div class="bg-white dark:bg-gray-800 shadow rounded-lg">
          <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
            <h3 class="text-lg font-medium text-gray-900 dark:text-white">
              Storage History
            </h3>
          </div>
          <div class="px-6 py-5">
            <StorageHistoryChart />
          </div>
        </div>
      </section>

      <!-- Storage Breakdown by Table -->
      <section v-if="allTables.length > 0">
        <div class="mb-4">
          <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Storage Breakdown by Table</h3>
        </div>
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          <div
            v-for="table in allTables"
            :key="table.table_name"
            class="bg-gradient-to-br from-gray-50 to-white dark:from-gray-800 dark:to-gray-900 border border-gray-200 dark:border-gray-700 rounded-lg shadow-sm hover:shadow-md transition-all duration-200"
          >
            <!-- Card Header -->
            <div class="px-5 py-4 border-b border-gray-200 dark:border-gray-700">
              <div class="grid grid-cols-2 gap-4 items-start">
                <div>
                  <h3 class="text-base font-semibold text-gray-900 dark:text-white truncate">
                    {{ formatTableName(table.table_name) }}
                  </h3>
                </div>
                <div class="flex justify-end">
                  <span
                    class="inline-flex items-center px-2.5 py-1 rounded-md text-xs font-bold bg-success-100 text-success-800 dark:bg-success-900 dark:text-success-200"
                  >
                    {{ table.savings_percent.toFixed(1) }}% saved
                  </span>
                </div>
              </div>
            </div>

            <!-- Card Body -->
            <div class="px-5 py-4 space-y-4">
              <!-- Storage Size Stats -->
              <div class="space-y-2">
                <div class="flex justify-between items-center">
                  <span class="text-xs font-medium text-gray-600 dark:text-gray-400">Current</span>
                  <span class="text-sm font-bold text-gray-900 dark:text-white">
                    {{ table.current_size_mb.toFixed(1) }} MB
                  </span>
                </div>
                <div class="flex justify-between items-center">
                  <span class="text-xs font-medium text-gray-600 dark:text-gray-400">Target</span>
                  <span class="text-sm font-semibold text-info-600 dark:text-info-400">
                    {{ table.estimated_size_mb.toFixed(1) }} MB
                  </span>
                </div>
              </div>

              <!-- Data Retention Info -->
              <div class="pt-2 border-t border-gray-200 dark:border-gray-700">
                <div class="space-y-1.5">
                  <div v-if="table.raw_size_mb" class="flex justify-between items-center">
                    <span class="text-xs text-gray-500 dark:text-gray-400">Raw Data (will be deleted)</span>
                    <span class="text-xs font-medium text-gray-700 dark:text-gray-300">
                      {{ table.raw_size_mb.toFixed(1) }} MB
                    </span>
                  </div>
                  <div v-if="table.one_min_size_mb" class="flex justify-between items-center">
                    <span class="text-xs text-gray-500 dark:text-gray-400">1-Min Aggregates (kept)</span>
                    <span class="text-xs font-medium text-gray-700 dark:text-gray-300">
                      {{ table.one_min_size_mb.toFixed(1) }} MB
                    </span>
                  </div>
                  <div v-if="table.five_min_size_mb" class="flex justify-between items-center">
                    <span class="text-xs text-gray-500 dark:text-gray-400">5-Min Aggregates (kept)</span>
                    <span class="text-xs font-medium text-gray-700 dark:text-gray-300">
                      {{ table.five_min_size_mb.toFixed(1) }} MB
                    </span>
                  </div>
                  <div v-if="table.hourly_size_mb" class="flex justify-between items-center">
                    <span class="text-xs text-gray-500 dark:text-gray-400">Hourly Aggregates (kept)</span>
                    <span class="text-xs font-medium text-gray-700 dark:text-gray-300">
                      {{ table.hourly_size_mb.toFixed(1) }} MB
                    </span>
                  </div>
                </div>
              </div>

              <!-- Savings Badge -->
              <div class="pt-2 border-t border-gray-200 dark:border-gray-700">
                <div class="flex items-center justify-between">
                  <span class="text-xs font-medium text-gray-600 dark:text-gray-400">Savings</span>
                  <span class="inline-flex items-center px-3 py-1 rounded-full text-sm font-bold bg-success-50 text-success-700 dark:bg-success-900/30 dark:text-success-300 border border-success-200 dark:border-success-800">
                    {{ table.saved_mb.toFixed(1) }} MB
                  </span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>
    </div>

    <!-- Configuration Modal -->
    <RetentionConfigModal
      v-if="showConfigModal"
      :current-config="activeConfig"
      :presets="presets"
      @close="showConfigModal = false"
      @applied="handleConfigApplied"
    />

    <!-- Aggregation Trigger Modal -->
    <AggregationModal
      v-if="showAggregateModal"
      @close="showAggregateModal = false"
      @triggered="handleAggregationTriggered"
    />

    <!-- Snapshot Interval Modal -->
    <SnapshotIntervalModal
      v-if="showSnapshotModal"
      :current-interval="snapshotConfig?.interval_minutes || 60"
      @close="showSnapshotModal = false"
      @applied="handleSnapshotApplied"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import {
  CircleStackIcon,
  ChartBarIcon,
  ArrowTrendingDownIcon,
  SparklesIcon,
  ArrowPathIcon,
  PlayIcon,
  ExclamationTriangleIcon,
  ClockIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'
import {
  getStorageStatus,
  getActiveConfig,
  getPresets,
  getSnapshotConfig,
  updateSnapshotConfig,
  updateConfig,
  getAggregationConfig,
  updateAggregationConfig,
  getJobHistory,
  formatBytes,
  formatDuration,
  getPresetInfo
} from '../../services/dataRetentionApi'
import { useToast } from '../../composables/useToast'
import RetentionConfigModal from '../../components/settings/RetentionConfigModal.vue'
import AggregationModal from '../../components/settings/AggregationModal.vue'
import StorageHistoryChart from '../../components/settings/StorageHistoryChart.vue'
import SnapshotIntervalModal from '../../components/settings/SnapshotIntervalModal.vue'

const { showToast } = useToast()
const loading = ref(false)
const storageStatus = ref(null)
const activeConfig = ref(null)
const presets = ref([])
const jobHistory = ref([])
const showConfigModal = ref(false)
const showAggregateModal = ref(false)
const showSnapshotModal = ref(false)
const snapshotConfig = ref(null)
const updatingSnapshot = ref(false)
const cleanupIntervalHours = ref(6)
const aggregationConfig = ref(null)
const togglingAggregation = ref(false)
const currentTime = ref(new Date())
let countdownTimer = null

// Snapshot interval presets
const snapshotPresets = [
  { minutes: 10, label: 'Every 10 min' },
  { minutes: 30, label: 'Every 30 min' },
  { minutes: 60, label: 'Hourly' },
  { minutes: 360, label: 'Every 6 hours' }
]

// Computed: Get all tables from storage status
const allTables = computed(() => {
  if (!storageStatus.value?.tables) return []
  return storageStatus.value.tables.sort((a, b) => {
    // Sort by savings percentage descending
    return (b.savings_percent || 0) - (a.savings_percent || 0)
  })
})

// Computed: Find last cleanup job
const lastCleanupJob = computed(() => {
  if (!jobHistory.value?.length) return null
  return jobHistory.value.find(job => job.job_type === 'cleanup')
})

// Computed: Calculate next cleanup time
const nextCleanupDate = computed(() => {
  if (!activeConfig.value?.cleanup_enabled) return null

  const intervalMs = (activeConfig.value.cleanup_interval_hours || 6) * 60 * 60 * 1000

  if (lastCleanupJob.value?.start_time) {
    return new Date(new Date(lastCleanupJob.value.start_time).getTime() + intervalMs)
  }

  // If no previous run, estimate next run from now
  return new Date(Date.now() + intervalMs)
})

// Computed: Format next cleanup time
const nextCleanupTime = computed(() => {
  if (!nextCleanupDate.value) return 'Not scheduled'

  return nextCleanupDate.value.toLocaleString(undefined, {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false
  })
})

// Computed: Countdown to next cleanup
const nextCleanupCountdown = computed(() => {
  if (!nextCleanupDate.value) return 'N/A'

  const diff = nextCleanupDate.value.getTime() - currentTime.value.getTime()

  if (diff < 0) return 'Running soon...'

  const hours = Math.floor(diff / (1000 * 60 * 60))
  const minutes = Math.floor((diff % (1000 * 60 * 60)) / (1000 * 60))

  if (hours > 24) {
    const days = Math.floor(hours / 24)
    const remainingHours = hours % 24
    return `${days}d ${remainingHours}h`
  }

  if (hours > 0) {
    return `${hours}h ${minutes}m`
  }

  return `${minutes}m`
})

// Computed: Format last cleanup time
const lastCleanupTime = computed(() => {
  if (!lastCleanupJob.value?.start_time) return null

  const date = new Date(lastCleanupJob.value.start_time)
  return date.toLocaleString(undefined, {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false
  })
})

onMounted(() => {
  refreshData()

  // Update countdown every minute
  countdownTimer = setInterval(() => {
    currentTime.value = new Date()
  }, 60000) // Update every minute
})

onUnmounted(() => {
  if (countdownTimer) {
    clearInterval(countdownTimer)
  }
})

async function refreshData() {
  loading.value = true
  try {
    const [storage, config, presetsData, snapshot, aggConfig] = await Promise.all([
      getStorageStatus(),
      getActiveConfig(),
      getPresets(),
      getSnapshotConfig(),
      getAggregationConfig()
    ])

    storageStatus.value = storage
    activeConfig.value = config
    presets.value = presetsData
    snapshotConfig.value = snapshot
    aggregationConfig.value = aggConfig

    // Initialize cleanup interval from config
    if (config && config.cleanup_interval_hours) {
      cleanupIntervalHours.value = config.cleanup_interval_hours
    }

    // Load job history
    const jobs = await getJobHistory({ limit: 20 })
    jobHistory.value = jobs || []
  } catch (error) {
    console.error('Failed to refresh data retention dashboard:', error)
  } finally {
    loading.value = false
  }
}

async function applySnapshotPreset(minutes) {
  if (updatingSnapshot.value) return

  updatingSnapshot.value = true
  try {
    const result = await updateSnapshotConfig({
      interval_minutes: minutes,
      updated_by: 'admin',
      change_reason: `Changed snapshot interval to ${minutes} minutes via quick preset`
    })

    snapshotConfig.value.interval_minutes = result.new_interval
    snapshotConfig.value.updated_at = new Date().toISOString()
    snapshotConfig.value.updated_by = 'admin'
    snapshotConfig.value.change_reason = `Changed snapshot interval to ${minutes} minutes via quick preset`

    showToast(`Snapshot interval updated to ${minutes} minutes`, 'success')
  } catch (error) {
    console.error('Failed to update snapshot interval:', error)
    showToast('Failed to update snapshot interval', 'error')
  } finally {
    updatingSnapshot.value = false
  }
}

async function toggleSnapshotEnabled(enabled) {
  if (updatingSnapshot.value) return

  updatingSnapshot.value = true
  try {
    const result = await updateSnapshotConfig({
      interval_minutes: snapshotConfig.value.interval_minutes,
      enabled: enabled,
      updated_by: 'admin',
      change_reason: enabled ? 'Enabled automatic snapshots' : 'Disabled automatic snapshots'
    })

    snapshotConfig.value.enabled = enabled
    snapshotConfig.value.updated_at = new Date().toISOString()
    snapshotConfig.value.updated_by = 'admin'
    snapshotConfig.value.change_reason = result.change_reason || snapshotConfig.value.change_reason

    showToast(
      enabled ? 'Automatic snapshots enabled' : 'Automatic snapshots disabled',
      'success'
    )
  } catch (error) {
    console.error('Failed to toggle snapshot enabled:', error)
    showToast('Failed to update snapshot configuration', 'error')
  } finally {
    updatingSnapshot.value = false
  }
}

function formatIntervalDescription(minutes) {
  if (minutes < 60) {
    return `Snapshot recorded every ${minutes} minutes`
  } else if (minutes === 60) {
    return 'Snapshot recorded every hour'
  } else if (minutes < 1440) {
    const hours = Math.floor(minutes / 60)
    const remainingMinutes = minutes % 60
    if (remainingMinutes === 0) {
      return `Snapshot recorded every ${hours} hours`
    } else {
      return `Snapshot recorded every ${hours}h ${remainingMinutes}m`
    }
  } else {
    const days = Math.floor(minutes / 1440)
    return `Snapshot recorded every ${days} days`
  }
}

function getPresetLabel(preset) {
  return getPresetInfo(preset).label
}

function getPresetClass(preset) {
  const info = getPresetInfo(preset)
  const colorMap = {
    blue: 'bg-info-100 text-info-800 dark:bg-info-900 dark:text-info-200',
    green: 'bg-success-100 text-success-800 dark:bg-success-900 dark:text-success-200',
    yellow: 'bg-warning-100 text-warning-800 dark:bg-warning-900 dark:text-warning-200',
    purple: 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900 dark:text-secondary-200',
    gray: 'bg-gray-100 text-gray-800 dark:bg-gray-900 dark:text-gray-200'
  }
  return colorMap[info.color] || colorMap.gray
}

function getStatusClass(status) {
  const statusMap = {
    running: 'bg-info-100 text-info-800 dark:bg-info-900 dark:text-info-200',
    succeeded: 'bg-success-100 text-success-800 dark:bg-success-900 dark:text-success-200',
    failed: 'bg-error-100 text-error-800 dark:bg-error-900 dark:text-error-200',
    cancelled: 'bg-gray-100 text-gray-800 dark:bg-gray-900 dark:text-gray-200'
  }
  return statusMap[status] || statusMap.running
}

function formatDate(dateString) {
  if (!dateString) return 'N/A'
  const date = new Date(dateString)
  return date.toLocaleString(undefined, {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false
  })
}

function handleConfigApplied() {
  showConfigModal.value = false
  refreshData()
}

function handleAggregationTriggered() {
  showAggregateModal.value = false
  setTimeout(() => refreshData(), 1000) // Refresh after 1s to show new job
}

async function handleSnapshotApplied(result) {
  snapshotConfig.value.interval_minutes = result.new_interval
  snapshotConfig.value.updated_at = new Date().toISOString()
  snapshotConfig.value.updated_by = 'admin'
  await refreshData()
}

async function toggleCleanup() {
  if (!activeConfig.value) return

  try {
    loading.value = true
    const newValue = !activeConfig.value.cleanup_enabled

    // Only send fields expected by backend DTO
    const payload = {
      raw_retention_hours: activeConfig.value.raw_retention_hours,
      one_min_retention_days: activeConfig.value.one_min_retention_days,
      five_min_retention_days: activeConfig.value.five_min_retention_days,
      hourly_retention_days: activeConfig.value.hourly_retention_days,
      daily_retention_days: activeConfig.value.daily_retention_days || 730,
      non_aggregated_retention_days: activeConfig.value.non_aggregated_retention_days || 730,
      cleanup_enabled: newValue,
      cleanup_interval_hours: cleanupIntervalHours.value || 6,
      dry_run: activeConfig.value.dry_run || false,
      updated_by: 'admin',
      change_reason: newValue
        ? `Automatic cleanup enabled with ${cleanupIntervalHours.value || 6}h interval`
        : 'Automatic cleanup disabled'
    }

    const response = await updateConfig(payload)
    activeConfig.value = response.config || response

    showToast(
      newValue ? 'Automatic cleanup enabled' : 'Automatic cleanup disabled',
      'success'
    )
    await refreshData()
  } catch (error) {
    console.error('Failed to toggle cleanup:', error)
    showToast('Failed to toggle cleanup', 'error')
  } finally {
    loading.value = false
  }
}

async function updateCleanupInterval() {
  if (!activeConfig.value || !activeConfig.value.cleanup_enabled) return

  try {
    loading.value = true

    // Send current retention values WITHOUT defaults - preserve preset!
    // CRITICAL: Using defaults (|| 730) causes preset to change to "custom"
    // because backend detects retention value changes
    const payload = {
      raw_retention_hours: activeConfig.value.raw_retention_hours,
      one_min_retention_days: activeConfig.value.one_min_retention_days,
      five_min_retention_days: activeConfig.value.five_min_retention_days,
      hourly_retention_days: activeConfig.value.hourly_retention_days,
      daily_retention_days: activeConfig.value.daily_retention_days,
      non_aggregated_retention_days: activeConfig.value.non_aggregated_retention_days,
      cleanup_enabled: activeConfig.value.cleanup_enabled,
      cleanup_interval_hours: cleanupIntervalHours.value,
      dry_run: activeConfig.value.dry_run,
      updated_by: 'admin',
      change_reason: `Updated cleanup interval to ${cleanupIntervalHours.value} hours`
    }

    const response = await updateConfig(payload)
    activeConfig.value = response.config || response

    showToast(
      `Cleanup interval updated to ${cleanupIntervalHours.value} hours`,
      'success'
    )
  } catch (error) {
    console.error('Failed to update cleanup interval:', error)
    showToast('Failed to update cleanup interval', 'error')
  } finally {
    loading.value = false
  }
}

async function toggleDryRun() {
  if (!activeConfig.value) return

  // Allow toggling dry_run even when cleanup is disabled (prepare the setting)
  try {
    loading.value = true
    const newValue = !activeConfig.value.dry_run

    // Send current retention values WITHOUT defaults - preserve preset!
    // CRITICAL: Using defaults (|| 730, || false, || 6) causes preset to change to "custom"
    // because backend detects retention value changes
    const payload = {
      raw_retention_hours: activeConfig.value.raw_retention_hours,
      one_min_retention_days: activeConfig.value.one_min_retention_days,
      five_min_retention_days: activeConfig.value.five_min_retention_days,
      hourly_retention_days: activeConfig.value.hourly_retention_days,
      daily_retention_days: activeConfig.value.daily_retention_days,
      non_aggregated_retention_days: activeConfig.value.non_aggregated_retention_days,
      cleanup_enabled: activeConfig.value.cleanup_enabled,
      cleanup_interval_hours: activeConfig.value.cleanup_interval_hours,
      dry_run: newValue,
      updated_by: 'admin',
      change_reason: newValue
        ? 'Enabled dry run mode - cleanup will simulate without deleting data'
        : 'Disabled dry run mode - cleanup will delete data normally'
    }

    const response = await updateConfig(payload)
    activeConfig.value = response.config || response

    showToast(
      newValue
        ? 'Dry run mode enabled - cleanup will simulate without deleting'
        : 'Dry run mode disabled - cleanup will delete data normally',
      newValue ? 'info' : 'success'
    )
    await refreshData()
  } catch (error) {
    console.error('Failed to toggle dry run:', error)
    showToast('Failed to toggle dry run mode', 'error')
  } finally {
    loading.value = false
  }
}

async function toggleAggregation(enabled) {
  togglingAggregation.value = true
  try {
    const config = {
      enabled: enabled,
      timeseries_1min_interval_minutes: aggregationConfig.value?.timeseries_1min_interval_minutes || 2,
      one_min_5min_interval_minutes: aggregationConfig.value?.one_min_5min_interval_minutes || 5,
      five_min_hourly_interval_minutes: aggregationConfig.value?.five_min_hourly_interval_minutes || 60
    }

    const response = await updateAggregationConfig(config)
    aggregationConfig.value = response

    showToast(
      `Aggregation ${enabled ? 'enabled' : 'disabled'} successfully`,
      'success'
    )
  } catch (error) {
    console.error('Failed to toggle aggregation:', error)
    showToast('Failed to update aggregation status', 'error')
    // Revert the toggle on error
    if (aggregationConfig.value) {
      aggregationConfig.value.enabled = !enabled
    }
  } finally {
    togglingAggregation.value = false
  }
}

// Helper function to format table names
function formatTableName(tableName) {
  if (!tableName) return ''

  // Convert snake_case to Title Case
  return tableName
    .split('_')
    .map(word => word.charAt(0).toUpperCase() + word.slice(1))
    .join(' ')
}

// Helper function to format date in short format
function formatDateShort(dateString) {
  if (!dateString) return 'N/A'
  const date = new Date(dateString)
  return date.toLocaleString(undefined, {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false
  })
}
</script>

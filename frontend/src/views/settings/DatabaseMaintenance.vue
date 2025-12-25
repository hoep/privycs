<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
    <!-- Header -->
    <div class="mb-6">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-2xl font-bold text-gray-900 dark:text-white">Database Maintenance</h2>
          <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
            Manage database health, run maintenance operations, and configure scheduled tasks
          </p>
        </div>
        <div class="flex space-x-3">
          <button
            @click="refreshData"
            :disabled="loading"
            class="inline-flex items-center px-4 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm text-sm font-medium text-gray-700 dark:text-gray-200 bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600 disabled:opacity-50"
          >
            <ArrowPathIcon class="h-5 w-5 mr-2" :class="{ 'animate-spin': loading }" />
            Refresh
          </button>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading && !dbHealth" class="flex justify-center py-12">
      <ArrowPathIcon class="h-8 w-8 animate-spin text-info-500" />
    </div>

    <!-- Content -->
    <div v-else class="space-y-8">
      <!-- Database Overview Cards -->
      <section class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
        <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg border border-gray-200 dark:border-gray-700">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <CircleStackIcon class="h-6 w-6 text-info-400" />
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">Database Size</dt>
                  <dd class="text-lg font-semibold text-gray-900 dark:text-white">
                    {{ dbHealth?.database_size_human || '0 B' }}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg border border-gray-200 dark:border-gray-700">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <TableCellsIcon class="h-6 w-6 text-secondary-400" />
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">Total Tables</dt>
                  <dd class="text-lg font-semibold text-gray-900 dark:text-white">
                    {{ dbHealth?.total_tables || 0 }}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg border border-gray-200 dark:border-gray-700">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <ExclamationTriangleIcon class="h-6 w-6 text-warning-400" />
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">Tables Need Vacuum</dt>
                  <dd class="text-lg font-semibold" :class="dbHealth?.tables_need_vacuum > 0 ? 'text-warning-600 dark:text-warning-400' : 'text-success-600 dark:text-success-400'">
                    {{ dbHealth?.tables_need_vacuum || 0 }}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg border border-gray-200 dark:border-gray-700">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <ChartPieIcon class="h-6 w-6 text-error-400" />
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">Avg Bloat</dt>
                  <dd class="text-lg font-semibold" :class="(dbHealth?.avg_bloat_percent || 0) > 20 ? 'text-error-600 dark:text-error-400' : 'text-gray-900 dark:text-white'">
                    {{ (dbHealth?.avg_bloat_percent || 0).toFixed(1) }}%
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Maintenance Actions -->
      <section class="bg-white dark:bg-gray-800 shadow rounded-lg border border-gray-200 dark:border-gray-700">
        <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
          <h3 class="text-lg font-medium text-gray-900 dark:text-white">Maintenance Operations</h3>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Run database maintenance tasks to optimize performance</p>
        </div>
        <div class="px-6 py-5">
          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
            <!-- VACUUM Button -->
            <div class="bg-gray-50 dark:bg-gray-700/50 rounded-lg p-4">
              <div class="flex items-center justify-between mb-3">
                <h4 class="font-medium text-gray-900 dark:text-white">VACUUM</h4>
                <span v-if="operations['vacuum']?.status === 'running'" class="flex h-3 w-3">
                  <span class="animate-ping absolute inline-flex h-3 w-3 rounded-full bg-info-400 opacity-75"></span>
                  <span class="relative inline-flex rounded-full h-3 w-3 bg-info-500"></span>
                </span>
              </div>
              <p class="text-sm text-gray-500 dark:text-gray-400 mb-4">Clean up dead tuples and free space</p>
              <button
                @click="runVacuum(false)"
                :disabled="operations['vacuum']?.status === 'running'"
                class="w-full inline-flex justify-center items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-info-600 hover:bg-info-700 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <PlayIcon class="h-4 w-4 mr-2" />
                Run VACUUM
              </button>
            </div>

            <!-- VACUUM FULL Button -->
            <div class="bg-gray-50 dark:bg-gray-700/50 rounded-lg p-4">
              <div class="flex items-center justify-between mb-3">
                <h4 class="font-medium text-gray-900 dark:text-white">VACUUM FULL</h4>
                <span v-if="operations['vacuum_full']?.status === 'running'" class="flex h-3 w-3">
                  <span class="animate-ping absolute inline-flex h-3 w-3 rounded-full bg-warning-400 opacity-75"></span>
                  <span class="relative inline-flex rounded-full h-3 w-3 bg-warning-500"></span>
                </span>
              </div>
              <p class="text-sm text-gray-500 dark:text-gray-400 mb-4">Reclaim all space (requires lock)</p>
              <button
                @click="confirmVacuumFull"
                :disabled="operations['vacuum_full']?.status === 'running'"
                class="w-full inline-flex justify-center items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-warning-600 hover:bg-warning-700 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <PlayIcon class="h-4 w-4 mr-2" />
                Run VACUUM FULL
              </button>
            </div>

            <!-- ANALYZE Button -->
            <div class="bg-gray-50 dark:bg-gray-700/50 rounded-lg p-4">
              <div class="flex items-center justify-between mb-3">
                <h4 class="font-medium text-gray-900 dark:text-white">ANALYZE</h4>
                <span v-if="operations['analyze']?.status === 'running'" class="flex h-3 w-3">
                  <span class="animate-ping absolute inline-flex h-3 w-3 rounded-full bg-success-400 opacity-75"></span>
                  <span class="relative inline-flex rounded-full h-3 w-3 bg-success-500"></span>
                </span>
              </div>
              <p class="text-sm text-gray-500 dark:text-gray-400 mb-4">Update query planner statistics</p>
              <button
                @click="runAnalyze()"
                :disabled="operations['analyze']?.status === 'running'"
                class="w-full inline-flex justify-center items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-success-600 hover:bg-success-700 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <PlayIcon class="h-4 w-4 mr-2" />
                Run ANALYZE
              </button>
            </div>

            <!-- REINDEX Button -->
            <div class="bg-gray-50 dark:bg-gray-700/50 rounded-lg p-4">
              <div class="flex items-center justify-between mb-3">
                <h4 class="font-medium text-gray-900 dark:text-white">REINDEX</h4>
                <span v-if="operations['reindex']?.status === 'running'" class="flex h-3 w-3">
                  <span class="animate-ping absolute inline-flex h-3 w-3 rounded-full bg-secondary-400 opacity-75"></span>
                  <span class="relative inline-flex rounded-full h-3 w-3 bg-secondary-500"></span>
                </span>
              </div>
              <p class="text-sm text-gray-500 dark:text-gray-400 mb-4">Rebuild all indexes (concurrent)</p>
              <button
                @click="runReindex()"
                :disabled="operations['reindex']?.status === 'running'"
                class="w-full inline-flex justify-center items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-secondary-600 hover:bg-secondary-700 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <PlayIcon class="h-4 w-4 mr-2" />
                Run REINDEX
              </button>
            </div>
          </div>

          <!-- pg_repack Section -->
          <div class="mt-6 bg-gray-50 dark:bg-gray-700/50 rounded-lg p-4">
            <div class="flex items-center justify-between mb-3">
              <div>
                <h4 class="font-medium text-gray-900 dark:text-white">pg_repack (Online Reorg)</h4>
                <p class="text-sm text-gray-500 dark:text-gray-400">Reorganize tables without locks</p>
              </div>
              <div class="flex items-center space-x-4">
                <span v-if="dbHealth?.pg_repack_installed" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400">
                  <CheckCircleIcon class="h-4 w-4 mr-1" />
                  Installed
                </span>
                <span v-else class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400">
                  <ExclamationCircleIcon class="h-4 w-4 mr-1" />
                  Not Installed
                </span>
                <button
                  v-if="dbHealth?.pg_repack_installed"
                  @click="runRepack()"
                  :disabled="operations['repack']?.status === 'running'"
                  class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-secondary-600 hover:bg-secondary-700 disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  <PlayIcon class="h-4 w-4 mr-2" />
                  Run pg_repack
                </button>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Scheduled Maintenance Section -->
      <section class="bg-white dark:bg-gray-800 shadow rounded-lg border border-gray-200 dark:border-gray-700">
        <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-medium text-gray-900 dark:text-white">Scheduled Maintenance</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Configure automatic maintenance runs</p>
            </div>
            <div class="flex items-center space-x-4">
              <span v-if="scheduledConfig.enabled" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400">
                <CheckCircleIcon class="h-4 w-4 mr-1" />
                Enabled
              </span>
              <span v-else class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-300">
                Disabled
              </span>
            </div>
          </div>
        </div>
        <div class="px-6 py-5">
          <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
            <!-- Configuration -->
            <div class="space-y-4">
              <div class="flex items-center justify-between">
                <label class="text-sm font-medium text-gray-700 dark:text-gray-300">Enable Scheduled Maintenance</label>
                <button
                  @click="toggleScheduledMaintenance"
                  :class="[
                    scheduledConfig.enabled ? 'bg-info-600' : 'bg-gray-200 dark:bg-gray-700',
                    'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-info-600 focus:ring-offset-2'
                  ]"
                >
                  <span
                    :class="[
                      scheduledConfig.enabled ? 'translate-x-5' : 'translate-x-0',
                      'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                    ]"
                  />
                </button>
              </div>

              <div>
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">Run Interval (hours)</label>
                <div class="flex items-center space-x-2">
                  <div class="relative flex items-center">
                    <input
                      type="number"
                      v-model.number="scheduledConfig.interval_hours"
                      @change="updateScheduledConfig"
                      min="1"
                      max="168"
                      class="block w-20 rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-info-500 focus:ring-info-500 sm:text-sm text-center pr-8 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                    />
                    <div class="absolute right-1 flex flex-col">
                      <button
                        type="button"
                        @click="scheduledConfig.interval_hours = Math.min(168, scheduledConfig.interval_hours + 1); updateScheduledConfig()"
                        class="p-0.5 hover:bg-gray-200 dark:hover:bg-gray-600 rounded transition-colors"
                      >
                        <ChevronUpIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
                      </button>
                      <button
                        type="button"
                        @click="scheduledConfig.interval_hours = Math.max(1, scheduledConfig.interval_hours - 1); updateScheduledConfig()"
                        class="p-0.5 hover:bg-gray-200 dark:hover:bg-gray-600 rounded transition-colors"
                      >
                        <ChevronDownIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
                      </button>
                    </div>
                  </div>
                  <span class="text-sm text-gray-500 dark:text-gray-400">hours</span>
                </div>
              </div>

              <div class="space-y-2">
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">Operations</label>
                <div class="space-y-2">
                  <label class="flex items-center">
                    <input
                      type="checkbox"
                      v-model="scheduledConfig.vacuum_enabled"
                      @change="updateScheduledConfig"
                      class="h-4 w-4 rounded border-gray-300 text-info-600 focus:ring-info-500"
                    />
                    <span class="ml-2 text-sm text-gray-700 dark:text-gray-300">VACUUM ANALYZE</span>
                  </label>
                  <label class="flex items-center">
                    <input
                      type="checkbox"
                      v-model="scheduledConfig.analyze_enabled"
                      @change="updateScheduledConfig"
                      :disabled="scheduledConfig.vacuum_enabled"
                      class="h-4 w-4 rounded border-gray-300 text-info-600 focus:ring-info-500 disabled:opacity-50"
                    />
                    <span class="ml-2 text-sm text-gray-700 dark:text-gray-300">ANALYZE only (if VACUUM disabled)</span>
                  </label>
                  <label class="flex items-center">
                    <input
                      type="checkbox"
                      v-model="scheduledConfig.reindex_enabled"
                      @change="updateScheduledConfig"
                      class="h-4 w-4 rounded border-gray-300 text-info-600 focus:ring-info-500"
                    />
                    <span class="ml-2 text-sm text-gray-700 dark:text-gray-300">REINDEX (concurrent)</span>
                  </label>
                </div>
              </div>

              <button
                @click="runScheduledNow"
                :disabled="scheduledSaving"
                class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-info-600 hover:bg-info-700 disabled:opacity-50"
              >
                <PlayIcon class="h-4 w-4 mr-2" />
                Run Now
              </button>
            </div>

            <!-- Status -->
            <div class="bg-gray-50 dark:bg-gray-700/50 rounded-lg p-4 space-y-3">
              <h4 class="font-medium text-gray-900 dark:text-white">Status</h4>

              <div v-if="scheduledConfig.last_run" class="space-y-2">
                <div class="flex justify-between text-sm">
                  <span class="text-gray-500 dark:text-gray-400">Last Run:</span>
                  <span class="text-gray-900 dark:text-white">{{ formatRelativeTime(scheduledConfig.last_run) }}</span>
                </div>
                <div class="flex justify-between text-sm">
                  <span class="text-gray-500 dark:text-gray-400">Status:</span>
                  <span
                    :class="{
                      'text-success-600 dark:text-success-400': scheduledConfig.last_run_status === 'success',
                      'text-warning-600 dark:text-warning-400': scheduledConfig.last_run_status === 'partial_failure',
                      'text-error-600 dark:text-error-400': scheduledConfig.last_run_status === 'failed',
                      'text-gray-600 dark:text-gray-400': scheduledConfig.last_run_status === 'skipped'
                    }"
                  >
                    {{ scheduledConfig.last_run_status || 'N/A' }}
                  </span>
                </div>
                <div class="flex justify-between text-sm">
                  <span class="text-gray-500 dark:text-gray-400">Duration:</span>
                  <span class="text-gray-900 dark:text-white">{{ formatDuration(scheduledConfig.last_run_duration_ms) }}</span>
                </div>
                <div v-if="scheduledConfig.last_run_message" class="text-sm">
                  <span class="text-gray-500 dark:text-gray-400">Message:</span>
                  <p class="text-gray-900 dark:text-white mt-1 text-xs break-all">{{ scheduledConfig.last_run_message }}</p>
                </div>
              </div>
              <div v-else class="text-sm text-gray-500 dark:text-gray-400">
                No maintenance runs yet
              </div>

              <div v-if="scheduledConfig.enabled && scheduledConfig.next_run" class="pt-3 border-t border-gray-200 dark:border-gray-600">
                <div class="flex justify-between text-sm">
                  <span class="text-gray-500 dark:text-gray-400">Next Run:</span>
                  <span class="text-info-600 dark:text-info-400 font-medium">{{ formatRelativeTime(scheduledConfig.next_run) }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Autovacuum Configuration Section -->
      <section class="bg-white dark:bg-gray-800 shadow rounded-lg border border-gray-200 dark:border-gray-700">
        <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-medium text-gray-900 dark:text-white">Autovacuum Configuration</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Configure PostgreSQL automatic maintenance parameters</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-5">
          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            <!-- Vacuum Threshold -->
            <div>
              <div class="flex items-center space-x-2 mb-2">
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">Vacuum Threshold</label>
                <div class="group relative">
                  <InformationCircleIcon class="h-4 w-4 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 cursor-help" />
                  <div class="absolute bottom-full left-1/2 -translate-x-1/2 mb-2 px-3 py-2 bg-gray-900 dark:bg-gray-700 text-white text-xs rounded-lg opacity-0 invisible group-hover:opacity-100 group-hover:visible transition-all duration-200 w-64 z-10">
                    {{ autovacuumTooltips.vacuum_threshold }}
                    <div class="absolute top-full left-1/2 -translate-x-1/2 border-4 border-transparent border-t-gray-900 dark:border-t-gray-700"></div>
                  </div>
                </div>
              </div>
              <div class="relative flex items-center">
                <input
                  type="number"
                  v-model.number="autovacuumConfig.autovacuum_vacuum_threshold"
                  @change="updateAutovacuumConfig"
                  min="0"
                  class="block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-info-500 focus:ring-info-500 sm:text-sm text-center pr-8 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                />
                <div class="absolute right-1 flex flex-col">
                  <button type="button" @click="autovacuumConfig.autovacuum_vacuum_threshold += 10; updateAutovacuumConfig()" class="p-0.5 hover:bg-gray-200 dark:hover:bg-gray-600 rounded transition-colors">
                    <ChevronUpIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
                  </button>
                  <button type="button" @click="autovacuumConfig.autovacuum_vacuum_threshold = Math.max(0, autovacuumConfig.autovacuum_vacuum_threshold - 10); updateAutovacuumConfig()" class="p-0.5 hover:bg-gray-200 dark:hover:bg-gray-600 rounded transition-colors">
                    <ChevronDownIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
                  </button>
                </div>
              </div>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Default: 50 tuples</p>
            </div>

            <!-- Analyze Threshold -->
            <div>
              <div class="flex items-center space-x-2 mb-2">
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">Analyze Threshold</label>
                <div class="group relative">
                  <InformationCircleIcon class="h-4 w-4 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 cursor-help" />
                  <div class="absolute bottom-full left-1/2 -translate-x-1/2 mb-2 px-3 py-2 bg-gray-900 dark:bg-gray-700 text-white text-xs rounded-lg opacity-0 invisible group-hover:opacity-100 group-hover:visible transition-all duration-200 w-64 z-10">
                    {{ autovacuumTooltips.analyze_threshold }}
                    <div class="absolute top-full left-1/2 -translate-x-1/2 border-4 border-transparent border-t-gray-900 dark:border-t-gray-700"></div>
                  </div>
                </div>
              </div>
              <div class="relative flex items-center">
                <input
                  type="number"
                  v-model.number="autovacuumConfig.autovacuum_analyze_threshold"
                  @change="updateAutovacuumConfig"
                  min="0"
                  class="block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-info-500 focus:ring-info-500 sm:text-sm text-center pr-8 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                />
                <div class="absolute right-1 flex flex-col">
                  <button type="button" @click="autovacuumConfig.autovacuum_analyze_threshold += 10; updateAutovacuumConfig()" class="p-0.5 hover:bg-gray-200 dark:hover:bg-gray-600 rounded transition-colors">
                    <ChevronUpIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
                  </button>
                  <button type="button" @click="autovacuumConfig.autovacuum_analyze_threshold = Math.max(0, autovacuumConfig.autovacuum_analyze_threshold - 10); updateAutovacuumConfig()" class="p-0.5 hover:bg-gray-200 dark:hover:bg-gray-600 rounded transition-colors">
                    <ChevronDownIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
                  </button>
                </div>
              </div>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Default: 50 tuples</p>
            </div>

            <!-- Vacuum Scale Factor -->
            <div>
              <div class="flex items-center space-x-2 mb-2">
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">Vacuum Scale Factor</label>
                <div class="group relative">
                  <InformationCircleIcon class="h-4 w-4 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 cursor-help" />
                  <div class="absolute bottom-full left-1/2 -translate-x-1/2 mb-2 px-3 py-2 bg-gray-900 dark:bg-gray-700 text-white text-xs rounded-lg opacity-0 invisible group-hover:opacity-100 group-hover:visible transition-all duration-200 w-64 z-10">
                    {{ autovacuumTooltips.vacuum_scale_factor }}
                    <div class="absolute top-full left-1/2 -translate-x-1/2 border-4 border-transparent border-t-gray-900 dark:border-t-gray-700"></div>
                  </div>
                </div>
              </div>
              <div class="relative flex items-center">
                <input
                  type="number"
                  v-model.number="autovacuumConfig.autovacuum_vacuum_scale_factor"
                  @change="updateAutovacuumConfig"
                  min="0"
                  max="1"
                  step="0.01"
                  class="block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-info-500 focus:ring-info-500 sm:text-sm text-center pr-8 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                />
                <div class="absolute right-1 flex flex-col">
                  <button type="button" @click="autovacuumConfig.autovacuum_vacuum_scale_factor = Math.min(1, +(autovacuumConfig.autovacuum_vacuum_scale_factor + 0.05).toFixed(2)); updateAutovacuumConfig()" class="p-0.5 hover:bg-gray-200 dark:hover:bg-gray-600 rounded transition-colors">
                    <ChevronUpIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
                  </button>
                  <button type="button" @click="autovacuumConfig.autovacuum_vacuum_scale_factor = Math.max(0, +(autovacuumConfig.autovacuum_vacuum_scale_factor - 0.05).toFixed(2)); updateAutovacuumConfig()" class="p-0.5 hover:bg-gray-200 dark:hover:bg-gray-600 rounded transition-colors">
                    <ChevronDownIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
                  </button>
                </div>
              </div>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Default: 0.2 (20%)</p>
            </div>

            <!-- Analyze Scale Factor -->
            <div>
              <div class="flex items-center space-x-2 mb-2">
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">Analyze Scale Factor</label>
                <div class="group relative">
                  <InformationCircleIcon class="h-4 w-4 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 cursor-help" />
                  <div class="absolute bottom-full left-1/2 -translate-x-1/2 mb-2 px-3 py-2 bg-gray-900 dark:bg-gray-700 text-white text-xs rounded-lg opacity-0 invisible group-hover:opacity-100 group-hover:visible transition-all duration-200 w-64 z-10">
                    {{ autovacuumTooltips.analyze_scale_factor }}
                    <div class="absolute top-full left-1/2 -translate-x-1/2 border-4 border-transparent border-t-gray-900 dark:border-t-gray-700"></div>
                  </div>
                </div>
              </div>
              <div class="relative flex items-center">
                <input
                  type="number"
                  v-model.number="autovacuumConfig.autovacuum_analyze_scale_factor"
                  @change="updateAutovacuumConfig"
                  min="0"
                  max="1"
                  step="0.01"
                  class="block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-info-500 focus:ring-info-500 sm:text-sm text-center pr-8 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                />
                <div class="absolute right-1 flex flex-col">
                  <button type="button" @click="autovacuumConfig.autovacuum_analyze_scale_factor = Math.min(1, +(autovacuumConfig.autovacuum_analyze_scale_factor + 0.05).toFixed(2)); updateAutovacuumConfig()" class="p-0.5 hover:bg-gray-200 dark:hover:bg-gray-600 rounded transition-colors">
                    <ChevronUpIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
                  </button>
                  <button type="button" @click="autovacuumConfig.autovacuum_analyze_scale_factor = Math.max(0, +(autovacuumConfig.autovacuum_analyze_scale_factor - 0.05).toFixed(2)); updateAutovacuumConfig()" class="p-0.5 hover:bg-gray-200 dark:hover:bg-gray-600 rounded transition-colors">
                    <ChevronDownIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
                  </button>
                </div>
              </div>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Default: 0.1 (10%)</p>
            </div>

            <!-- Naptime -->
            <div>
              <div class="flex items-center space-x-2 mb-2">
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">Naptime (seconds)</label>
                <div class="group relative">
                  <InformationCircleIcon class="h-4 w-4 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 cursor-help" />
                  <div class="absolute bottom-full left-1/2 -translate-x-1/2 mb-2 px-3 py-2 bg-gray-900 dark:bg-gray-700 text-white text-xs rounded-lg opacity-0 invisible group-hover:opacity-100 group-hover:visible transition-all duration-200 w-64 z-10">
                    {{ autovacuumTooltips.naptime }}
                    <div class="absolute top-full left-1/2 -translate-x-1/2 border-4 border-transparent border-t-gray-900 dark:border-t-gray-700"></div>
                  </div>
                </div>
              </div>
              <div class="relative flex items-center">
                <input
                  type="number"
                  v-model.number="autovacuumConfig.autovacuum_naptime"
                  @change="updateAutovacuumConfig"
                  min="1"
                  class="block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-info-500 focus:ring-info-500 sm:text-sm text-center pr-8 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                />
                <div class="absolute right-1 flex flex-col">
                  <button type="button" @click="autovacuumConfig.autovacuum_naptime += 10; updateAutovacuumConfig()" class="p-0.5 hover:bg-gray-200 dark:hover:bg-gray-600 rounded transition-colors">
                    <ChevronUpIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
                  </button>
                  <button type="button" @click="autovacuumConfig.autovacuum_naptime = Math.max(1, autovacuumConfig.autovacuum_naptime - 10); updateAutovacuumConfig()" class="p-0.5 hover:bg-gray-200 dark:hover:bg-gray-600 rounded transition-colors">
                    <ChevronDownIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
                  </button>
                </div>
              </div>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Default: 60 seconds</p>
            </div>
          </div>
        </div>
      </section>

      <!-- Running Operations Status -->
      <section v-if="Object.keys(operations).length > 0" class="bg-white dark:bg-gray-800 shadow rounded-lg border border-gray-200 dark:border-gray-700">
        <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
          <h3 class="text-lg font-medium text-gray-900 dark:text-white">Operation Status</h3>
        </div>
        <div class="px-6 py-5">
          <div class="space-y-3">
            <div
              v-for="(op, key) in operations"
              :key="key"
              class="flex items-center justify-between p-3 rounded-lg"
              :class="getOperationColors(op.operation, op.status).bg"
            >
              <div class="flex items-center space-x-3">
                <ArrowPathIcon v-if="op.status === 'running'" class="h-5 w-5 animate-spin" :class="getOperationColors(op.operation, op.status).spinner" />
                <CheckCircleIcon v-else-if="op.status === 'completed'" class="h-5 w-5 text-success-500" />
                <XCircleIcon v-else class="h-5 w-5 text-error-500" />
                <div>
                  <p class="font-medium" :class="op.status === 'running' ? getOperationColors(op.operation, op.status).text : 'text-gray-900 dark:text-white'">
                    {{ op.operation.toUpperCase().replace('_', ' ') }} is {{ op.status === 'running' ? 'running in background' : op.status }}
                  </p>
                  <p class="text-sm text-gray-500 dark:text-gray-400">
                    Started {{ formatRelativeTime(op.started_at) }} on all tables
                  </p>
                  <p v-if="op.status === 'running'" class="text-xs text-gray-400 dark:text-gray-500 mt-1">
                    This operation may take several minutes. You can leave this page - the operation will continue.
                  </p>
                </div>
              </div>
              <span class="text-sm text-gray-500 dark:text-gray-400">
                {{ formatTime(op.started_at) }}
              </span>
            </div>
          </div>
        </div>
      </section>

      <!-- Tables List with Pagination -->
      <section class="bg-white dark:bg-gray-800 shadow rounded-lg border border-gray-200 dark:border-gray-700">
        <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700 flex items-center justify-between">
          <div>
            <h3 class="text-lg font-medium text-gray-900 dark:text-white">Table Statistics</h3>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Health metrics for each table</p>
          </div>
          <div class="text-sm text-gray-500 dark:text-gray-400">
            Showing {{ paginatedTables.length }} of {{ dbHealth?.tables?.length || 0 }} tables
          </div>
        </div>
        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
            <thead class="bg-gray-50 dark:bg-gray-700/50">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Table</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total Size</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Live / Dead</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Bloat %</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Last Vacuum</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Last Analyze</th>
              </tr>
            </thead>
            <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
              <tr v-for="table in paginatedTables" :key="table.full_table_name" class="hover:bg-gray-50 dark:hover:bg-gray-700/50">
                <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900 dark:text-white">
                  {{ table.table_name }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                  {{ table.total_size_human }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                  {{ formatNumber(table.live_tuples) }} /
                  <span :class="table.dead_tuples > 1000 ? 'text-warning-600 dark:text-warning-400' : ''">
                    {{ formatNumber(table.dead_tuples) }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span
                    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                    :class="{
                      'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400': table.bloat_percent < 10,
                      'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400': table.bloat_percent >= 10 && table.bloat_percent < 30,
                      'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-400': table.bloat_percent >= 30
                    }"
                  >
                    {{ table.bloat_percent?.toFixed(1) || '0.0' }}%
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                  {{ table.last_vacuum ? formatRelativeTime(table.last_vacuum) : table.last_autovacuum ? formatRelativeTime(table.last_autovacuum) : 'Never' }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                  {{ table.last_analyze ? formatRelativeTime(table.last_analyze) : table.last_autoanalyze ? formatRelativeTime(table.last_autoanalyze) : 'Never' }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Pagination -->
        <div class="px-6 py-4 border-t border-gray-200 dark:border-gray-700 flex items-center justify-between">
          <div class="text-sm text-gray-500 dark:text-gray-400">
            Page {{ currentPage }} of {{ totalPages }}
          </div>
          <div class="flex space-x-2">
            <button
              @click="currentPage = Math.max(1, currentPage - 1)"
              :disabled="currentPage === 1"
              class="px-3 py-1 border border-gray-300 dark:border-gray-600 rounded-md text-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-50 dark:hover:bg-gray-700"
            >
              Previous
            </button>
            <button
              @click="currentPage = Math.min(totalPages, currentPage + 1)"
              :disabled="currentPage === totalPages"
              class="px-3 py-1 border border-gray-300 dark:border-gray-600 rounded-md text-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-50 dark:hover:bg-gray-700"
            >
              Next
            </button>
          </div>
        </div>
      </section>
    </div>

    <!-- VACUUM FULL Confirmation Modal -->
    <div v-if="showVacuumFullConfirm" class="fixed inset-0 z-50 overflow-y-auto">
      <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
        <!-- Backdrop -->
        <div class="fixed inset-0 bg-gray-500/75 dark:bg-gray-900/75 transition-opacity" @click="cancelVacuumFull"></div>

        <!-- Modal -->
        <div class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
          <div class="sm:flex sm:items-start">
            <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-warning-100 dark:bg-warning-900/30 sm:mx-0 sm:h-10 sm:w-10">
              <ExclamationTriangleIcon class="h-6 w-6 text-warning-600 dark:text-warning-400" />
            </div>
            <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left">
              <h3 class="text-base font-semibold leading-6 text-gray-900 dark:text-white">
                Warning: VACUUM FULL
              </h3>
              <div class="mt-2">
                <p class="text-sm text-gray-500 dark:text-gray-400">
                  VACUUM FULL will <strong class="text-warning-600 dark:text-warning-400">lock the entire database</strong> during execution.
                  This means:
                </p>
                <ul class="mt-2 text-sm text-gray-500 dark:text-gray-400 list-disc list-inside space-y-1">
                  <li>All read and write operations will be blocked</li>
                  <li>Users may experience connection timeouts</li>
                  <li>The operation can take several minutes for large tables</li>
                  <li>This should only be run during maintenance windows</li>
                </ul>
                <p class="mt-3 text-sm text-gray-500 dark:text-gray-400">
                  Consider using <strong>pg_repack</strong> instead for online reorganization without locks.
                </p>
              </div>
            </div>
          </div>
          <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
            <button
              type="button"
              @click="executeVacuumFull"
              class="inline-flex w-full justify-center rounded-md bg-warning-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-warning-500 sm:ml-3 sm:w-auto"
            >
              Run VACUUM FULL
            </button>
            <button
              type="button"
              @click="cancelVacuumFull"
              class="mt-3 inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:mt-0 sm:w-auto"
            >
              Cancel
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import {
  ArrowPathIcon,
  CircleStackIcon,
  TableCellsIcon,
  ExclamationTriangleIcon,
  ChartPieIcon,
  PlayIcon,
  CheckCircleIcon,
  XCircleIcon,
  ExclamationCircleIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  InformationCircleIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'

interface TableHealth {
  schema_name: string
  table_name: string
  full_table_name: string
  total_size_bytes: number
  total_size_human: string
  live_tuples: number
  dead_tuples: number
  bloat_percent: number
  last_vacuum: string | null
  last_autovacuum: string | null
  last_analyze: string | null
  last_autoanalyze: string | null
}

interface DBHealth {
  database_name: string
  database_size_bytes: number
  database_size_human: string
  total_tables: number
  total_dead_tuples: number
  tables_need_vacuum: number
  tables_high_bloat: number
  avg_bloat_percent: number
  pg_repack_installed: boolean
  tables: TableHealth[]
}

interface Operation {
  id: string
  operation: string
  table_name?: string
  status: 'running' | 'completed' | 'failed'
  started_at: string
  completed_at?: string
  progress?: string
  message?: string
  error?: string
}

const { showToast } = useToast()

const loading = ref(false)
const dbHealth = ref<DBHealth | null>(null)
const operations = ref<Record<string, Operation>>({})
const currentPage = ref(1)
const pageSize = 20
let pollInterval: ReturnType<typeof setInterval> | null = null

// Scheduled maintenance state
interface ScheduledConfig {
  enabled: boolean
  interval_hours: number
  vacuum_enabled: boolean
  analyze_enabled: boolean
  reindex_enabled: boolean
  last_run: string | null
  next_run: string | null
  last_run_status: string | null
  last_run_message: string | null
  last_run_duration_ms: number | null
}

const scheduledConfig = ref<ScheduledConfig>({
  enabled: false,
  interval_hours: 24,
  vacuum_enabled: true,
  analyze_enabled: true,
  reindex_enabled: false,
  last_run: null,
  next_run: null,
  last_run_status: null,
  last_run_message: null,
  last_run_duration_ms: null
})
const scheduledSaving = ref(false)

// VACUUM FULL confirmation modal
const showVacuumFullConfirm = ref(false)

// Autovacuum parameters
interface AutovacuumConfig {
  autovacuum_vacuum_threshold: number
  autovacuum_analyze_threshold: number
  autovacuum_vacuum_scale_factor: number
  autovacuum_analyze_scale_factor: number
  autovacuum_naptime: number
}

const autovacuumConfig = ref<AutovacuumConfig>({
  autovacuum_vacuum_threshold: 50,
  autovacuum_analyze_threshold: 50,
  autovacuum_vacuum_scale_factor: 0.2,
  autovacuum_analyze_scale_factor: 0.1,
  autovacuum_naptime: 60
})

const autovacuumTooltips = {
  vacuum_threshold: 'Minimum number of dead tuples before VACUUM is triggered. Lower values = more frequent vacuuming.',
  analyze_threshold: 'Minimum number of changed tuples before ANALYZE is triggered. Lower values = more frequent statistics updates.',
  vacuum_scale_factor: 'Fraction of table size added to vacuum_threshold. E.g., 0.2 = VACUUM when dead tuples > threshold + 20% of table rows.',
  analyze_scale_factor: 'Fraction of table size added to analyze_threshold. E.g., 0.1 = ANALYZE when changes > threshold + 10% of table rows.',
  naptime: 'Time in seconds between autovacuum runs. Lower = more responsive but more CPU overhead.'
}

// Operation color mapping
const getOperationColors = (operation: string, status: string) => {
  const colorMap: Record<string, { bg: string; text: string; spinner: string }> = {
    vacuum: {
      bg: status === 'running' ? 'bg-info-50 dark:bg-info-900/20' : status === 'completed' ? 'bg-success-50 dark:bg-success-900/20' : 'bg-error-50 dark:bg-error-900/20',
      text: 'text-info-600 dark:text-info-400',
      spinner: 'text-info-500'
    },
    vacuum_full: {
      bg: status === 'running' ? 'bg-warning-50 dark:bg-warning-900/20' : status === 'completed' ? 'bg-success-50 dark:bg-success-900/20' : 'bg-error-50 dark:bg-error-900/20',
      text: 'text-warning-600 dark:text-warning-400',
      spinner: 'text-warning-500'
    },
    analyze: {
      bg: status === 'running' ? 'bg-success-50 dark:bg-success-900/20' : status === 'completed' ? 'bg-success-50 dark:bg-success-900/20' : 'bg-error-50 dark:bg-error-900/20',
      text: 'text-success-600 dark:text-success-400',
      spinner: 'text-success-500'
    },
    reindex: {
      bg: status === 'running' ? 'bg-secondary-50 dark:bg-secondary-900/20' : status === 'completed' ? 'bg-success-50 dark:bg-success-900/20' : 'bg-error-50 dark:bg-error-900/20',
      text: 'text-secondary-600 dark:text-secondary-400',
      spinner: 'text-secondary-500'
    },
    repack: {
      bg: status === 'running' ? 'bg-secondary-50 dark:bg-secondary-900/20' : status === 'completed' ? 'bg-success-50 dark:bg-success-900/20' : 'bg-error-50 dark:bg-error-900/20',
      text: 'text-secondary-600 dark:text-secondary-400',
      spinner: 'text-secondary-500'
    }
  }
  return colorMap[operation] || colorMap.vacuum
}

const totalPages = computed(() => {
  if (!dbHealth.value?.tables) return 1
  return Math.ceil(dbHealth.value.tables.length / pageSize)
})

const paginatedTables = computed(() => {
  if (!dbHealth.value?.tables) return []
  const start = (currentPage.value - 1) * pageSize
  return dbHealth.value.tables.slice(start, start + pageSize)
})

const formatNumber = (num: number) => {
  return new Intl.NumberFormat().format(num)
}

const formatTime = (dateStr: string) => {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleTimeString()
}

const formatDuration = (ms: number | null) => {
  if (!ms) return 'N/A'

  const seconds = Math.floor(ms / 1000)
  const minutes = Math.floor(seconds / 60)
  const hours = Math.floor(minutes / 60)

  if (hours > 0) {
    const remainingMinutes = minutes % 60
    const remainingSeconds = seconds % 60
    return `${hours}h ${remainingMinutes}m ${remainingSeconds}s`
  }

  if (minutes > 0) {
    const remainingSeconds = seconds % 60
    return `${minutes}m ${remainingSeconds}s`
  }

  if (seconds > 0) {
    return `${seconds}s`
  }

  return `${ms}ms`
}

const formatRelativeTime = (dateStr: string) => {
  if (!dateStr) return ''
  const date = new Date(dateStr)
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()

  // Handle future dates (negative diff)
  if (diffMs < 0) {
    const futureDiffMs = Math.abs(diffMs)
    const futureMins = Math.floor(futureDiffMs / 60000)
    const futureHours = Math.floor(futureMins / 60)
    const futureDays = Math.floor(futureHours / 24)

    if (futureMins < 1) return 'In less than 1m'
    if (futureMins < 60) return `In ${futureMins}m`
    if (futureHours < 24) return `In ${futureHours}h`
    return `In ${futureDays}d`
  }

  // Handle past dates (positive diff)
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMins / 60)
  const diffDays = Math.floor(diffHours / 24)

  if (diffMins < 1) return 'Just now'
  if (diffMins < 60) return `${diffMins}m ago`
  if (diffHours < 24) return `${diffHours}h ago`
  return `${diffDays}d ago`
}

const fetchDBHealth = async () => {
  try {
    const data = await apiRequest('/api/v1/maintenance/db/health')
    dbHealth.value = data
  } catch (error) {
    console.error('Failed to fetch DB health:', error)
  }
}

const fetchOperations = async () => {
  try {
    const data = await apiRequest('/api/v1/maintenance/db/operations')
    operations.value = data.operations || {}
  } catch (error) {
    console.error('Failed to fetch operations:', error)
  }
}

const refreshData = async () => {
  loading.value = true
  await Promise.all([fetchDBHealth(), fetchOperations()])
  loading.value = false
}

const runVacuum = async (full: boolean) => {
  try {
    await apiRequest('/api/v1/maintenance/db/vacuum', {
      method: 'POST',
      body: JSON.stringify({ full, analyze: true })
    })
    await fetchOperations()
  } catch (error) {
    console.error('Failed to start VACUUM:', error)
  }
}

const confirmVacuumFull = () => {
  showVacuumFullConfirm.value = true
}

const executeVacuumFull = async () => {
  showVacuumFullConfirm.value = false
  await runVacuum(true)
}

const cancelVacuumFull = () => {
  showVacuumFullConfirm.value = false
}

// Autovacuum functions
const fetchAutovacuumConfig = async () => {
  try {
    const data = await apiRequest('/api/v1/maintenance/db/autovacuum')
    if (data) {
      autovacuumConfig.value = data
    }
  } catch (error) {
    console.error('Failed to fetch autovacuum config:', error)
  }
}

const updateAutovacuumConfig = async () => {
  try {
    await apiRequest('/api/v1/maintenance/db/autovacuum', {
      method: 'POST',
      body: JSON.stringify(autovacuumConfig.value)
    })
    showToast('Autovacuum settings saved', 'success')
  } catch (error) {
    console.error('Failed to update autovacuum config:', error)
    showToast('Failed to save settings', 'error')
  }
}

const runAnalyze = async () => {
  try {
    await apiRequest('/api/v1/maintenance/db/analyze', { method: 'POST' })
    await fetchOperations()
  } catch (error) {
    console.error('Failed to start ANALYZE:', error)
  }
}

const runReindex = async () => {
  try {
    await apiRequest('/api/v1/maintenance/db/reindex', { method: 'POST' })
    await fetchOperations()
  } catch (error) {
    console.error('Failed to start REINDEX:', error)
  }
}

const runRepack = async () => {
  try {
    await apiRequest('/api/v1/maintenance/db/repack', {
      method: 'POST',
      body: JSON.stringify({})
    })
    await fetchOperations()
  } catch (error) {
    console.error('Failed to start pg_repack:', error)
  }
}

// Scheduled maintenance functions
const fetchScheduledConfig = async () => {
  try {
    const data = await apiRequest('/api/v1/maintenance/db/scheduled')
    scheduledConfig.value = data
  } catch (error) {
    console.error('Failed to fetch scheduled config:', error)
  }
}

const updateScheduledConfig = async () => {
  scheduledSaving.value = true
  try {
    await apiRequest('/api/v1/maintenance/db/scheduled', {
      method: 'POST',
      body: JSON.stringify(scheduledConfig.value)
    })
  } catch (error) {
    console.error('Failed to update scheduled config:', error)
  } finally {
    scheduledSaving.value = false
  }
}

const toggleScheduledMaintenance = async () => {
  scheduledConfig.value.enabled = !scheduledConfig.value.enabled
  await updateScheduledConfig()
  await fetchScheduledConfig()
}

const runScheduledNow = async () => {
  scheduledSaving.value = true
  try {
    await apiRequest('/api/v1/maintenance/db/scheduled/run', { method: 'POST' })
    await fetchScheduledConfig()
  } catch (error) {
    console.error('Failed to run scheduled maintenance:', error)
  } finally {
    scheduledSaving.value = false
  }
}

onMounted(() => {
  refreshData()
  fetchScheduledConfig()
  fetchAutovacuumConfig()
  // Poll for operation status every 3 seconds
  pollInterval = setInterval(fetchOperations, 3000)
})

onUnmounted(() => {
  if (pollInterval) {
    clearInterval(pollInterval)
  }
})
</script>

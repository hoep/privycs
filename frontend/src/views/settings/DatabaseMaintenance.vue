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
      <ArrowPathIcon class="h-8 w-8 animate-spin text-blue-500" />
    </div>

    <!-- Content -->
    <div v-else class="space-y-8">
      <!-- Database Overview Cards -->
      <section class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
        <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg border border-gray-200 dark:border-gray-700">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <CircleStackIcon class="h-6 w-6 text-blue-400" />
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
                <TableCellsIcon class="h-6 w-6 text-purple-400" />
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
                <ExclamationTriangleIcon class="h-6 w-6 text-yellow-400" />
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">Tables Need Vacuum</dt>
                  <dd class="text-lg font-semibold" :class="dbHealth?.tables_need_vacuum > 0 ? 'text-yellow-600 dark:text-yellow-400' : 'text-green-600 dark:text-green-400'">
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
                <ChartPieIcon class="h-6 w-6 text-red-400" />
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">Avg Bloat</dt>
                  <dd class="text-lg font-semibold" :class="(dbHealth?.avg_bloat_percent || 0) > 20 ? 'text-red-600 dark:text-red-400' : 'text-gray-900 dark:text-white'">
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
                  <span class="animate-ping absolute inline-flex h-3 w-3 rounded-full bg-blue-400 opacity-75"></span>
                  <span class="relative inline-flex rounded-full h-3 w-3 bg-blue-500"></span>
                </span>
              </div>
              <p class="text-sm text-gray-500 dark:text-gray-400 mb-4">Clean up dead tuples and free space</p>
              <button
                @click="runVacuum(false)"
                :disabled="operations['vacuum']?.status === 'running'"
                class="w-full inline-flex justify-center items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed"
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
                  <span class="animate-ping absolute inline-flex h-3 w-3 rounded-full bg-orange-400 opacity-75"></span>
                  <span class="relative inline-flex rounded-full h-3 w-3 bg-orange-500"></span>
                </span>
              </div>
              <p class="text-sm text-gray-500 dark:text-gray-400 mb-4">Reclaim all space (requires lock)</p>
              <button
                @click="runVacuum(true)"
                :disabled="operations['vacuum_full']?.status === 'running'"
                class="w-full inline-flex justify-center items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-orange-600 hover:bg-orange-700 disabled:opacity-50 disabled:cursor-not-allowed"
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
                  <span class="animate-ping absolute inline-flex h-3 w-3 rounded-full bg-green-400 opacity-75"></span>
                  <span class="relative inline-flex rounded-full h-3 w-3 bg-green-500"></span>
                </span>
              </div>
              <p class="text-sm text-gray-500 dark:text-gray-400 mb-4">Update query planner statistics</p>
              <button
                @click="runAnalyze()"
                :disabled="operations['analyze']?.status === 'running'"
                class="w-full inline-flex justify-center items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-green-600 hover:bg-green-700 disabled:opacity-50 disabled:cursor-not-allowed"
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
                  <span class="animate-ping absolute inline-flex h-3 w-3 rounded-full bg-purple-400 opacity-75"></span>
                  <span class="relative inline-flex rounded-full h-3 w-3 bg-purple-500"></span>
                </span>
              </div>
              <p class="text-sm text-gray-500 dark:text-gray-400 mb-4">Rebuild all indexes (concurrent)</p>
              <button
                @click="runReindex()"
                :disabled="operations['reindex']?.status === 'running'"
                class="w-full inline-flex justify-center items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-purple-600 hover:bg-purple-700 disabled:opacity-50 disabled:cursor-not-allowed"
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
                <span v-if="dbHealth?.pg_repack_installed" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400">
                  <CheckCircleIcon class="h-4 w-4 mr-1" />
                  Installed
                </span>
                <span v-else class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-yellow-100 text-yellow-800 dark:bg-yellow-900/30 dark:text-yellow-400">
                  <ExclamationCircleIcon class="h-4 w-4 mr-1" />
                  Not Installed
                </span>
                <button
                  v-if="dbHealth?.pg_repack_installed"
                  @click="runRepack()"
                  :disabled="operations['repack']?.status === 'running'"
                  class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-indigo-600 hover:bg-indigo-700 disabled:opacity-50 disabled:cursor-not-allowed"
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
              <span v-if="scheduledConfig.enabled" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400">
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
                    scheduledConfig.enabled ? 'bg-blue-600' : 'bg-gray-200 dark:bg-gray-700',
                    'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-blue-600 focus:ring-offset-2'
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
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">Run Interval</label>
                <select
                  v-model="scheduledConfig.interval_hours"
                  @change="updateScheduledConfig"
                  class="block w-full rounded-md border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                >
                  <option :value="6">Every 6 hours</option>
                  <option :value="24">Every 24 hours</option>
                </select>
              </div>

              <div class="space-y-2">
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">Operations</label>
                <div class="space-y-2">
                  <label class="flex items-center">
                    <input
                      type="checkbox"
                      v-model="scheduledConfig.vacuum_enabled"
                      @change="updateScheduledConfig"
                      class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                    />
                    <span class="ml-2 text-sm text-gray-700 dark:text-gray-300">VACUUM ANALYZE</span>
                  </label>
                  <label class="flex items-center">
                    <input
                      type="checkbox"
                      v-model="scheduledConfig.analyze_enabled"
                      @change="updateScheduledConfig"
                      :disabled="scheduledConfig.vacuum_enabled"
                      class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500 disabled:opacity-50"
                    />
                    <span class="ml-2 text-sm text-gray-700 dark:text-gray-300">ANALYZE only (if VACUUM disabled)</span>
                  </label>
                  <label class="flex items-center">
                    <input
                      type="checkbox"
                      v-model="scheduledConfig.reindex_enabled"
                      @change="updateScheduledConfig"
                      class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                    />
                    <span class="ml-2 text-sm text-gray-700 dark:text-gray-300">REINDEX (concurrent)</span>
                  </label>
                </div>
              </div>

              <button
                @click="runScheduledNow"
                :disabled="scheduledSaving"
                class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 disabled:opacity-50"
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
                      'text-green-600 dark:text-green-400': scheduledConfig.last_run_status === 'success',
                      'text-yellow-600 dark:text-yellow-400': scheduledConfig.last_run_status === 'partial_failure',
                      'text-red-600 dark:text-red-400': scheduledConfig.last_run_status === 'failed',
                      'text-gray-600 dark:text-gray-400': scheduledConfig.last_run_status === 'skipped'
                    }"
                  >
                    {{ scheduledConfig.last_run_status || 'N/A' }}
                  </span>
                </div>
                <div class="flex justify-between text-sm">
                  <span class="text-gray-500 dark:text-gray-400">Duration:</span>
                  <span class="text-gray-900 dark:text-white">{{ scheduledConfig.last_run_duration_ms ? scheduledConfig.last_run_duration_ms + 'ms' : 'N/A' }}</span>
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
                  <span class="text-blue-600 dark:text-blue-400 font-medium">{{ formatRelativeTime(scheduledConfig.next_run) }}</span>
                </div>
              </div>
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
              :class="{
                'bg-blue-50 dark:bg-blue-900/20': op.status === 'running',
                'bg-green-50 dark:bg-green-900/20': op.status === 'completed',
                'bg-red-50 dark:bg-red-900/20': op.status === 'failed'
              }"
            >
              <div class="flex items-center space-x-3">
                <ArrowPathIcon v-if="op.status === 'running'" class="h-5 w-5 text-blue-500 animate-spin" />
                <CheckCircleIcon v-else-if="op.status === 'completed'" class="h-5 w-5 text-green-500" />
                <XCircleIcon v-else class="h-5 w-5 text-red-500" />
                <div>
                  <p class="font-medium text-gray-900 dark:text-white">{{ op.operation.toUpperCase() }}</p>
                  <p class="text-sm text-gray-500 dark:text-gray-400">{{ op.message || op.progress || op.error }}</p>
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
                  <span :class="table.dead_tuples > 1000 ? 'text-yellow-600 dark:text-yellow-400' : ''">
                    {{ formatNumber(table.dead_tuples) }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span
                    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                    :class="{
                      'bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400': table.bloat_percent < 10,
                      'bg-yellow-100 text-yellow-800 dark:bg-yellow-900/30 dark:text-yellow-400': table.bloat_percent >= 10 && table.bloat_percent < 30,
                      'bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-400': table.bloat_percent >= 30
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
  ExclamationCircleIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'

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

const formatRelativeTime = (dateStr: string) => {
  if (!dateStr) return ''
  const date = new Date(dateStr)
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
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
  // Poll for operation status every 3 seconds
  pollInterval = setInterval(fetchOperations, 3000)
})

onUnmounted(() => {
  if (pollInterval) {
    clearInterval(pollInterval)
  }
})
</script>

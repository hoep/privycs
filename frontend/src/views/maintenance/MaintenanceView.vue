<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Modern Clean Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-gradient-to-br from-secondary-600 to-secondary-600 rounded-lg flex items-center justify-center">
                <WrenchScrewdriverIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  System Maintenance
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Monitor worker health, aggregation completeness, and data gaps
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-2">
            <button
              @click="backfillAll"
              :disabled="backfillAllLoading || loading || totalGapsCount === 0"
              class="inline-flex items-center px-3 py-1.5 bg-secondary-600 dark:bg-secondary-600 border border-secondary-600 dark:border-secondary-500 rounded-lg text-xs font-medium text-white hover:bg-secondary-700 dark:hover:bg-secondary-700 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <RocketLaunchIcon :class="['h-3.5 w-3.5 mr-1.5', backfillAllLoading && 'animate-pulse']" />
              {{ backfillAllLoading ? 'Backfilling...' : `Backfill All (${totalGapsCount})` }}
            </button>
            <button
              @click="refreshAll"
              :disabled="loading"
              class="inline-flex items-center px-3 py-1.5 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg text-xs font-medium text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors disabled:opacity-50"
            >
              <ArrowPathIcon :class="['h-3.5 w-3.5 mr-1.5', loading && 'animate-spin']" />
              Refresh
            </button>
          </div>
        </div>

        <!-- Tabs -->
        <div class="mt-6">
          <nav class="flex space-x-8">
            <button
              v-for="tab in maintenanceTabs"
              :key="tab.id"
              @click="activeTab = tab.id"
              :class="[
                activeTab === tab.id
                  ? 'text-secondary-600 dark:text-secondary-400 font-semibold'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors',
                activeTab === tab.id && 'bg-secondary-50 dark:bg-secondary-900/20'
              ]"
            >
              <component :is="tab.icon" class="h-4 w-4" />
              <span>{{ tab.name }}</span>
            </button>
          </nav>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Loading State -->
      <div v-if="loading && !workerStatus" class="flex items-center justify-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-secondary-600"></div>
      </div>

      <template v-else>
        <!-- Data Aggregation Tab -->
        <div v-show="activeTab === 'aggregation'">
          <!-- Stats Overview Cards -->
          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
            <!-- Worker Health with Tier Status Popover -->
            <Popover class="relative">
              <PopoverButton class="w-full text-left focus:outline-none focus:ring-2 focus:ring-secondary-500 focus:ring-offset-2 dark:focus:ring-offset-gray-900 rounded-xl">
                <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow cursor-pointer">
                  <div class="p-6 h-[150px] flex flex-col justify-between">
                    <div class="flex items-start justify-between">
                      <div class="flex-1 min-w-0">
                        <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Worker Health</p>
                        <p class="mt-3 text-2xl font-bold text-gray-900 dark:text-white capitalize">
                          {{ workerStatus?.overall_health || 'Unknown' }}
                        </p>
                      </div>
                      <div class="flex-shrink-0 ml-4">
                        <div class="p-2.5 rounded-lg" :class="getHealthBadgeClass(workerStatus?.overall_health)">
                          <CheckCircleIcon v-if="workerStatus?.overall_health === 'healthy'" class="h-7 w-7 text-success-600 dark:text-success-400" />
                          <ExclamationTriangleIcon v-else-if="workerStatus?.overall_health === 'degraded'" class="h-7 w-7 text-warning-600 dark:text-warning-400" />
                          <XCircleIcon v-else class="h-7 w-7 text-error-600 dark:text-error-400" />
                        </div>
                      </div>
                    </div>
                    <div class="flex items-center justify-between">
                      <p class="text-xs text-gray-500 dark:text-gray-400 truncate">
                        {{ workerStatus?.enabled ? 'Worker running' : 'Worker disabled' }}
                      </p>
                      <p v-if="tierWarningsCount > 0" class="text-xs text-warning-600 dark:text-warning-400 font-medium">
                        {{ tierWarningsCount }} tier warning{{ tierWarningsCount > 1 ? 's' : '' }}
                      </p>
                    </div>
                  </div>
                  <div class="h-1" :class="getHealthGradientClass(workerStatus?.overall_health)"></div>
                </div>
              </PopoverButton>

              <transition
                enter-active-class="transition duration-200 ease-out"
                enter-from-class="translate-y-1 opacity-0"
                enter-to-class="translate-y-0 opacity-100"
                leave-active-class="transition duration-150 ease-in"
                leave-from-class="translate-y-0 opacity-100"
                leave-to-class="translate-y-1 opacity-0"
              >
                <PopoverPanel class="absolute left-0 z-50 mt-3 w-96 origin-top-left">
                  <div class="overflow-hidden rounded-xl bg-white dark:bg-gray-800 shadow-xl ring-1 ring-black/5 dark:ring-white/10">
                    <!-- Header -->
                    <div class="bg-gray-50 dark:bg-gray-700/50 px-4 py-3 border-b border-gray-200 dark:border-gray-600">
                      <h3 class="text-sm font-semibold text-gray-900 dark:text-white">Aggregation Tier Status</h3>
                      <p class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">Worker runs on configured intervals</p>
                    </div>

                    <!-- Tier List -->
                    <div class="divide-y divide-gray-100 dark:divide-gray-700">
                      <div
                        v-for="tier in workerStatus?.tier_statuses"
                        :key="tier.tier_name"
                        class="px-4 py-3 hover:bg-gray-50 dark:hover:bg-gray-700/30 transition-colors"
                      >
                        <div class="flex items-start justify-between">
                          <div class="flex-1 min-w-0">
                            <p class="text-sm font-medium text-gray-900 dark:text-white truncate">
                              {{ tier.tier_name }}
                            </p>
                            <div class="mt-1 flex items-center gap-3 text-xs text-gray-500 dark:text-gray-400">
                              <span>Last: {{ tier.time_since_last_run }}</span>
                              <span class="text-gray-300 dark:text-gray-600">|</span>
                              <span>Expected: {{ tier.expected_interval }}</span>
                            </div>
                          </div>
                          <div class="flex-shrink-0 ml-3">
                            <span
                              :class="[
                                'inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium',
                                tier.status === 'healthy' ? 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400' :
                                tier.status === 'warning' ? 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400' :
                                tier.status === 'critical' ? 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-400' :
                                'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-400'
                              ]"
                            >
                              <span
                                :class="[
                                  'w-1.5 h-1.5 rounded-full mr-1.5',
                                  tier.status === 'healthy' ? 'bg-success-500' :
                                  tier.status === 'warning' ? 'bg-warning-500' :
                                  tier.status === 'critical' ? 'bg-error-500' :
                                  'bg-gray-500'
                                ]"
                              ></span>
                              {{ tier.status }}
                            </span>
                          </div>
                        </div>
                        <!-- Progress bar for data completeness -->
                        <div v-if="tier.data_completeness_percent !== undefined" class="mt-2">
                          <div class="flex items-center justify-between text-xs text-gray-500 dark:text-gray-400 mb-1">
                            <span>Data completeness (24h)</span>
                            <span>{{ Math.min(tier.data_completeness_percent, 100).toFixed(1) }}%</span>
                          </div>
                          <div class="h-1.5 bg-gray-200 dark:bg-gray-600 rounded-full overflow-hidden">
                            <div
                              class="h-full rounded-full transition-all duration-300"
                              :class="[
                                tier.data_completeness_percent >= 95 ? 'bg-success-500' :
                                tier.data_completeness_percent >= 80 ? 'bg-warning-500' :
                                'bg-error-500'
                              ]"
                              :style="{ width: Math.min(tier.data_completeness_percent, 100) + '%' }"
                            ></div>
                          </div>
                        </div>
                      </div>
                    </div>

                    <!-- Footer with recommended action -->
                    <div v-if="workerStatus?.recommended_action" class="bg-warning-50 dark:bg-warning-900/20 px-4 py-3 border-t border-warning-100 dark:border-warning-800/30">
                      <div class="flex items-start gap-2">
                        <InformationCircleIcon class="h-4 w-4 text-warning-600 dark:text-warning-400 flex-shrink-0 mt-0.5" />
                        <p class="text-xs text-warning-800 dark:text-warning-300">
                          {{ workerStatus.recommended_action }}
                        </p>
                      </div>
                    </div>
                  </div>
                </PopoverPanel>
              </transition>
            </Popover>

            <!-- Total Tables -->
            <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
              <div class="p-6 h-[150px] flex flex-col justify-between">
                <div class="flex items-start justify-between">
                  <div class="flex-1 min-w-0">
                    <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total Tables</p>
                    <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">
                      {{ totalTablesCount }}
                    </p>
                  </div>
                  <div class="flex-shrink-0 ml-4">
                    <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                      <TableCellsIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
                    </div>
                  </div>
                </div>
                <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Aggregation tables</p>
              </div>
              <div class="h-1 bg-gradient-to-r from-info-500 to-info-600"></div>
            </div>

            <!-- Complete Tables -->
            <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
              <div class="p-6 h-[150px] flex flex-col justify-between">
                <div class="flex items-start justify-between">
                  <div class="flex-1 min-w-0">
                    <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Complete Tables</p>
                    <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">
                      {{ completeTablesCount }}
                    </p>
                  </div>
                  <div class="flex-shrink-0 ml-4">
                    <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                      <CheckCircleIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                    </div>
                  </div>
                </div>
                <p class="text-xs text-gray-500 dark:text-gray-400 truncate">No gaps found</p>
              </div>
              <div class="h-1 bg-gradient-to-r from-success-500 to-success-600"></div>
            </div>

            <!-- Gaps Found -->
            <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
              <div class="p-6 h-[150px] flex flex-col justify-between">
                <div class="flex items-start justify-between">
                  <div class="flex-1 min-w-0">
                    <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Gaps Found</p>
                    <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">
                      {{ totalGapsCount }}
                    </p>
                  </div>
                  <div class="flex-shrink-0 ml-4">
                    <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                      <ExclamationTriangleIcon class="h-7 w-7 text-warning-600 dark:text-warning-400" />
                    </div>
                  </div>
                </div>
                <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Across all tables</p>
              </div>
              <div class="h-1 bg-gradient-to-r from-warning-500 to-warning-600"></div>
            </div>
          </div>

          <!-- Aggregation Completeness Table -->
          <div class="bg-white dark:bg-gray-800 shadow-sm border border-gray-200 dark:border-gray-700 rounded-lg overflow-hidden">
            <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
              <h3 class="text-sm font-semibold text-gray-900 dark:text-white uppercase tracking-wider">
                Aggregation Completeness
              </h3>
            </div>

            <div class="overflow-x-auto">
              <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
                <thead class="bg-gray-50 dark:bg-gray-900">
                  <tr>
                    <th
                      scope="col"
                      class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider cursor-pointer hover:bg-gray-100 dark:hover:bg-gray-800 transition-colors"
                      @click="sortBy('table_name')"
                    >
                      <div class="flex items-center space-x-1">
                        <span>Table</span>
                        <ChevronUpIcon v-if="sortColumn === 'table_name' && sortDirection === 'asc'" class="h-4 w-4" />
                        <ChevronDownIcon v-else-if="sortColumn === 'table_name' && sortDirection === 'desc'" class="h-4 w-4" />
                      </div>
                    </th>
                    <th
                      scope="col"
                      class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider cursor-pointer hover:bg-gray-100 dark:hover:bg-gray-800 transition-colors"
                      @click="sortBy('completeness_percent')"
                    >
                      <div class="flex items-center space-x-1">
                        <span>Completeness</span>
                        <ChevronUpIcon v-if="sortColumn === 'completeness_percent' && sortDirection === 'asc'" class="h-4 w-4" />
                        <ChevronDownIcon v-else-if="sortColumn === 'completeness_percent' && sortDirection === 'desc'" class="h-4 w-4" />
                      </div>
                    </th>
                    <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                      Time Range
                    </th>
                    <th
                      scope="col"
                      class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider cursor-pointer hover:bg-gray-100 dark:hover:bg-gray-800 transition-colors"
                      @click="sortBy('gap_count')"
                    >
                      <div class="flex items-center space-x-1">
                        <span>Gaps</span>
                        <ChevronUpIcon v-if="sortColumn === 'gap_count' && sortDirection === 'asc'" class="h-4 w-4" />
                        <ChevronDownIcon v-else-if="sortColumn === 'gap_count' && sortDirection === 'desc'" class="h-4 w-4" />
                      </div>
                    </th>
                    <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                      Actions
                    </th>
                  </tr>
                </thead>
                <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
                  <tr
                    v-for="table in sortedTables"
                    :key="table.table_name"
                    class="hover:bg-gray-50 dark:hover:bg-gray-900 transition-colors"
                  >
                    <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900 dark:text-white">
                      {{ table.table_name }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="flex items-center space-x-2">
                        <div class="flex-1 bg-gray-200 dark:bg-gray-700 rounded-full h-2 w-32">
                          <div
                            class="h-2 rounded-full transition-all duration-300"
                            :class="getCompletenessColor(table.completeness_percent)"
                            :style="{ width: `${table.completeness_percent}%` }"
                          ></div>
                        </div>
                        <span class="text-sm font-medium text-gray-900 dark:text-white">
                          {{ table.completeness_percent.toFixed(1) }}%
                        </span>
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                      {{ formatTimestamp(table.first_data_point) }} - {{ formatTimestamp(table.last_data_point) }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <span
                        v-if="table.gap_count > 0"
                        class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-warning-100 dark:bg-warning-900/30 text-warning-800 dark:text-warning-200"
                      >
                        {{ table.gap_count }} {{ table.gap_count === 1 ? 'gap' : 'gaps' }}
                      </span>
                      <span
                        v-else
                        class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-success-100 dark:bg-success-900/30 text-success-800 dark:text-success-200"
                      >
                        Complete
                      </span>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                      <button
                        v-if="table.gap_count > 0"
                        @click="showGaps(table)"
                        class="text-secondary-600 dark:text-secondary-400 hover:text-secondary-900 dark:hover:text-secondary-300 transition-colors"
                      >
                        View Gaps
                      </button>
                      <span v-else class="text-gray-400 dark:text-gray-600">-</span>
                    </td>
                  </tr>
                  <tr v-if="!completeness || !completeness.tables || completeness.tables.length === 0">
                    <td colspan="5" class="px-6 py-12 text-center text-sm text-gray-500 dark:text-gray-400">
                      No aggregation data available
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <!-- DB Maintenance Tab -->
        <div v-show="activeTab === 'database'" @vue:mounted="refreshDBMaintenance">
          <!-- Loading State -->
          <div v-if="dbLoading && !dbHealth" class="flex items-center justify-center py-12">
            <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-secondary-600"></div>
          </div>

          <template v-else>
            <!-- Running Operations Banner -->
            <template v-for="(op, opKey) in runningOperations" :key="opKey">
              <div v-if="op && op.status === 'running'" class="mb-6 bg-secondary-50 dark:bg-secondary-900/20 border border-secondary-200 dark:border-secondary-700 rounded-lg p-4">
                <div class="flex items-center">
                  <div class="flex-shrink-0">
                    <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-secondary-600"></div>
                  </div>
                  <div class="ml-4 flex-1">
                    <h3 class="text-sm font-semibold text-secondary-800 dark:text-secondary-200">
                      {{ operationDisplayNames[opKey] || opKey }} is running in background
                    </h3>
                    <p class="text-sm text-secondary-600 dark:text-secondary-400 mt-1">
                      Started {{ formatRelativeTime(op.started_at) }}
                      <span v-if="op.table_name"> on table: {{ op.table_name }}</span>
                      <span v-else> on all tables</span>
                    </p>
                    <p class="text-xs text-secondary-500 dark:text-secondary-500 mt-1">
                      This operation may take several minutes. You can leave this page - the operation will continue.
                    </p>
                  </div>
                </div>
              </div>
            </template>

            <!-- DB Stats Overview Cards -->
            <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
              <!-- Database Size -->
              <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
                <div class="p-6 h-[150px] flex flex-col justify-between">
                  <div class="flex items-start justify-between">
                    <div class="flex-1 min-w-0">
                      <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Database Size</p>
                      <p class="mt-3 text-2xl font-bold text-gray-900 dark:text-white">
                        {{ dbHealth?.database_size_human || '0 B' }}
                      </p>
                    </div>
                    <div class="flex-shrink-0 ml-4">
                      <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                        <CircleStackIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
                      </div>
                    </div>
                  </div>
                  <p class="text-xs text-gray-500 dark:text-gray-400 truncate">
                    {{ dbHealth?.database_name || 'Unknown' }}
                  </p>
                </div>
                <div class="h-1 bg-gradient-to-r from-info-500 to-info-600"></div>
              </div>

              <!-- Total Tables -->
              <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
                <div class="p-6 h-[150px] flex flex-col justify-between">
                  <div class="flex items-start justify-between">
                    <div class="flex-1 min-w-0">
                      <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total Tables</p>
                      <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">
                        {{ dbHealth?.total_tables || 0 }}
                      </p>
                    </div>
                    <div class="flex-shrink-0 ml-4">
                      <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                        <TableCellsIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
                      </div>
                    </div>
                  </div>
                  <p class="text-xs text-gray-500 dark:text-gray-400 truncate">User tables in database</p>
                </div>
                <div class="h-1 bg-gradient-to-r from-secondary-500 to-secondary-600"></div>
              </div>

              <!-- Dead Tuples -->
              <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
                <div class="p-6 h-[150px] flex flex-col justify-between">
                  <div class="flex items-start justify-between">
                    <div class="flex-1 min-w-0">
                      <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Dead Tuples</p>
                      <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">
                        {{ (dbHealth?.total_dead_tuples || 0).toLocaleString() }}
                      </p>
                    </div>
                    <div class="flex-shrink-0 ml-4">
                      <div class="p-2.5" :class="dbHealth?.total_dead_tuples > 100000 ? 'bg-warning-100 dark:bg-warning-900/30' : 'bg-success-100 dark:bg-success-900/30'">
                        <ExclamationTriangleIcon v-if="dbHealth?.total_dead_tuples > 100000" class="h-7 w-7 text-warning-600 dark:text-warning-400" />
                        <CheckCircleIcon v-else class="h-7 w-7 text-success-600 dark:text-success-400" />
                      </div>
                    </div>
                  </div>
                  <p class="text-xs text-gray-500 dark:text-gray-400 truncate">
                    {{ dbTablesNeedingAttention }} tables need attention
                  </p>
                </div>
                <div class="h-1" :class="dbHealth?.total_dead_tuples > 100000 ? 'bg-gradient-to-r from-warning-500 to-warning-600' : 'bg-gradient-to-r from-success-500 to-success-600'"></div>
              </div>

              <!-- Estimated Bloat -->
              <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
                <div class="p-6 h-[150px] flex flex-col justify-between">
                  <div class="flex items-start justify-between">
                    <div class="flex-1 min-w-0">
                      <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Est. Bloat</p>
                      <p class="mt-3 text-2xl font-bold text-gray-900 dark:text-white">
                        {{ dbTotalBloatSize }}
                      </p>
                    </div>
                    <div class="flex-shrink-0 ml-4">
                      <div class="p-2.5" :class="dbHealth?.avg_bloat_percent > 15 ? 'bg-error-100 dark:bg-error-900/30' : 'bg-success-100 dark:bg-success-900/30'">
                        <XCircleIcon v-if="dbHealth?.avg_bloat_percent > 15" class="h-7 w-7 text-error-600 dark:text-error-400" />
                        <CheckCircleIcon v-else class="h-7 w-7 text-success-600 dark:text-success-400" />
                      </div>
                    </div>
                  </div>
                  <p class="text-xs text-gray-500 dark:text-gray-400 truncate">
                    Avg {{ (dbHealth?.avg_bloat_percent || 0).toFixed(1) }}% bloat
                  </p>
                </div>
                <div class="h-1" :class="dbHealth?.avg_bloat_percent > 15 ? 'bg-gradient-to-r from-error-500 to-error-600' : 'bg-gradient-to-r from-success-500 to-success-600'"></div>
              </div>
            </div>

            <!-- Quick Actions & pg_repack Status -->
            <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-8">
              <!-- Quick Actions Card - Improved Layout -->
              <div class="bg-white dark:bg-gray-800 shadow-sm border border-gray-200 dark:border-gray-700 rounded-lg">
                <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
                  <h3 class="text-sm font-semibold text-gray-900 dark:text-white uppercase tracking-wider">
                    Quick Actions
                  </h3>
                </div>
                <div class="p-6 overflow-visible">
                  <!-- Action Buttons Grid -->
                  <div class="grid grid-cols-2 gap-3">
                    <!-- VACUUM ANALYZE -->
                    <div class="relative group hover:z-[9999]">
                      <button
                        @click="runQuickVacuum()"
                        :disabled="operationLoading['vacuum']"
                        class="w-full inline-flex items-center justify-center px-4 py-3 bg-secondary-600 text-white text-sm font-medium rounded-lg hover:bg-secondary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                      >
                        <ArrowPathIcon :class="['h-5 w-5 mr-2', operationLoading['vacuum'] && 'animate-spin']" />
                        {{ operationLoading['vacuum'] ? 'Running...' : 'VACUUM ANALYZE' }}
                      </button>
                      <div class="absolute bottom-full left-1/2 transform -translate-x-1/2 mb-2 px-3 py-2 bg-gray-900 text-white text-xs rounded-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none whitespace-nowrap z-[9999] shadow-xl">
                        <div class="font-semibold">Non-blocking maintenance</div>
                        <div class="text-gray-300">Reclaims dead tuple space and updates query planner statistics. Safe for production.</div>
                        <div class="absolute top-full left-1/2 transform -translate-x-1/2 border-4 border-transparent border-t-gray-900"></div>
                      </div>
                    </div>

                    <!-- ANALYZE -->
                    <div class="relative group hover:z-[9999]">
                      <button
                        @click="runQuickAnalyze()"
                        :disabled="operationLoading['analyze']"
                        class="w-full inline-flex items-center justify-center px-4 py-3 bg-success-600 text-white text-sm font-medium rounded-lg hover:bg-success-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                      >
                        <ChartBarIcon :class="['h-5 w-5 mr-2', operationLoading['analyze'] && 'animate-spin']" />
                        {{ operationLoading['analyze'] ? 'Running...' : 'ANALYZE' }}
                      </button>
                      <div class="absolute bottom-full left-1/2 transform -translate-x-1/2 mb-2 px-3 py-2 bg-gray-900 text-white text-xs rounded-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none whitespace-nowrap z-[9999] shadow-xl">
                        <div class="font-semibold">Update statistics only</div>
                        <div class="text-gray-300">Updates table statistics for better query planning. Very fast, no locks.</div>
                        <div class="absolute top-full left-1/2 transform -translate-x-1/2 border-4 border-transparent border-t-gray-900"></div>
                      </div>
                    </div>

                    <!-- VACUUM FULL -->
                    <div class="relative group hover:z-[9999]">
                      <button
                        @click="confirmOperation('vacuum_full')"
                        :disabled="operationLoading['vacuum_full']"
                        class="w-full inline-flex items-center justify-center px-4 py-3 bg-warning-600 text-white text-sm font-medium rounded-lg hover:bg-warning-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                      >
                        <ExclamationTriangleIcon class="h-5 w-5 mr-2" />
                        {{ operationLoading['vacuum_full'] ? 'Running...' : 'VACUUM FULL' }}
                      </button>
                      <div class="absolute bottom-full left-1/2 transform -translate-x-1/2 mb-2 px-3 py-2 bg-gray-900 text-white text-xs rounded-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none whitespace-nowrap z-[9999] shadow-xl max-w-xs">
                        <div class="font-semibold text-warning-400">Requires exclusive lock</div>
                        <div class="text-gray-300">Fully reclaims space by rewriting tables. Blocks ALL operations during execution. Use pg_repack instead.</div>
                        <div class="absolute top-full left-1/2 transform -translate-x-1/2 border-4 border-transparent border-t-gray-900"></div>
                      </div>
                    </div>

                    <!-- REINDEX -->
                    <div class="relative group hover:z-[9999]">
                      <button
                        @click="confirmOperation('reindex')"
                        :disabled="operationLoading['reindex']"
                        class="w-full inline-flex items-center justify-center px-4 py-3 bg-gray-600 text-white text-sm font-medium rounded-lg hover:bg-gray-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                      >
                        <CogIcon :class="['h-5 w-5 mr-2', operationLoading['reindex'] && 'animate-spin']" />
                        {{ operationLoading['reindex'] ? 'Running...' : 'REINDEX' }}
                      </button>
                      <div class="absolute bottom-full left-1/2 transform -translate-x-1/2 mb-2 px-3 py-2 bg-gray-900 text-white text-xs rounded-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none whitespace-nowrap z-[9999] shadow-xl">
                        <div class="font-semibold">Rebuild indexes concurrently</div>
                        <div class="text-gray-300">Rebuilds bloated indexes without blocking reads/writes. Improves query performance.</div>
                        <div class="absolute top-full left-1/2 transform -translate-x-1/2 border-4 border-transparent border-t-gray-900"></div>
                      </div>
                    </div>

                    <!-- pg_repack (full width if available) -->
                    <div v-if="pgRepackStatus?.extension_created" class="col-span-2 relative group hover:z-[9999]">
                      <button
                        @click="confirmOperation('repack')"
                        :disabled="operationLoading['repack']"
                        class="w-full inline-flex items-center justify-center px-4 py-3 bg-secondary-600 text-white text-sm font-medium rounded-lg hover:bg-secondary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                      >
                        <RocketLaunchIcon :class="['h-5 w-5 mr-2', operationLoading['repack'] && 'animate-spin']" />
                        {{ operationLoading['repack'] ? 'Running...' : 'REPACK (Recommended)' }}
                      </button>
                      <div class="absolute bottom-full left-1/2 transform -translate-x-1/2 mb-2 px-3 py-2 bg-gray-900 text-white text-xs rounded-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none whitespace-nowrap z-[9999] shadow-xl max-w-xs">
                        <div class="font-semibold text-success-400">Best option for production</div>
                        <div class="text-gray-300">Online table reorganization without exclusive locks. Fully reclaims space while allowing normal operations.</div>
                        <div class="absolute top-full left-1/2 transform -translate-x-1/2 border-4 border-transparent border-t-gray-900"></div>
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- pg_repack Extension Card - Improved Layout -->
              <div class="bg-white dark:bg-gray-800 shadow-sm border border-gray-200 dark:border-gray-700 rounded-lg overflow-hidden">
                <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700 flex items-center justify-between">
                  <h3 class="text-sm font-semibold text-gray-900 dark:text-white uppercase tracking-wider">
                    pg_repack Extension
                  </h3>
                  <span :class="[
                    'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                    pgRepackStatus?.extension_created
                      ? 'bg-success-100 dark:bg-success-900/30 text-success-800 dark:text-success-200'
                      : 'bg-warning-100 dark:bg-warning-900/30 text-warning-800 dark:text-warning-200'
                  ]">
                    {{ pgRepackStatus?.extension_created ? 'Active' : 'Not Installed' }}
                  </span>
                </div>
                <div class="p-6">
                  <!-- Status Grid -->
                  <div class="grid grid-cols-2 gap-4 mb-4">
                    <div class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                      <p class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wider">Extension</p>
                      <p class="text-sm font-medium text-gray-900 dark:text-white mt-1">
                        {{ pgRepackStatus?.extension_created ? 'Installed' : 'Not Installed' }}
                      </p>
                    </div>
                    <div class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                      <p class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wider">Version</p>
                      <p class="text-sm font-medium text-gray-900 dark:text-white mt-1">
                        {{ pgRepackStatus?.version || 'N/A' }}
                      </p>
                    </div>
                    <div class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                      <p class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wider">PostgreSQL</p>
                      <p class="text-sm font-medium text-gray-900 dark:text-white mt-1">
                        {{ pgRepackStatus?.postgres_version || 'Unknown' }}
                      </p>
                    </div>
                    <div class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                      <p class="text-xs text-gray-500 dark:text-gray-400 uppercase tracking-wider">Package</p>
                      <p class="text-sm font-medium text-gray-900 dark:text-white mt-1">
                        {{ pgRepackStatus?.installed ? 'Available' : 'Not Found' }}
                      </p>
                    </div>
                  </div>

                  <!-- Installation Actions -->
                  <div v-if="!pgRepackStatus?.extension_created">
                    <div v-if="pgRepackStatus?.installed" class="mt-4">
                      <button
                        @click="handleInstallPgRepack"
                        :disabled="operationLoading['install-pgrepack']"
                        class="w-full inline-flex items-center justify-center px-4 py-2.5 bg-secondary-600 text-white text-sm font-medium rounded-lg hover:bg-secondary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                      >
                        <ArrowDownTrayIcon :class="['h-4 w-4 mr-2', operationLoading['install-pgrepack'] && 'animate-spin']" />
                        {{ operationLoading['install-pgrepack'] ? 'Creating Extension...' : 'Create Extension in Database' }}
                      </button>
                    </div>

                    <div v-else-if="pgRepackStatus?.install_command" class="mt-4">
                      <p class="text-xs text-gray-500 dark:text-gray-400 mb-2">Install the system package first:</p>
                      <div class="flex items-center space-x-2 bg-gray-100 dark:bg-gray-700 rounded-lg p-2">
                        <code class="flex-1 text-xs font-mono text-gray-800 dark:text-gray-200 overflow-x-auto">
                          {{ pgRepackStatus.install_command }}
                        </code>
                        <button
                          @click="copyToClipboard(pgRepackStatus.install_command)"
                          class="flex-shrink-0 p-1.5 text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 rounded hover:bg-gray-200 dark:hover:bg-gray-600 transition-colors"
                          title="Copy to clipboard"
                        >
                          <CommandLineIcon class="h-4 w-4" />
                        </button>
                      </div>
                    </div>
                  </div>

                  <!-- Benefits Info (when installed) -->
                  <div v-else class="mt-4 bg-success-50 dark:bg-success-900/20 rounded-lg p-3">
                    <p class="text-xs text-success-800 dark:text-success-200">
                      <span class="font-semibold">pg_repack</span> allows online table reorganization without exclusive locks -
                      the recommended way to reclaim space in production databases.
                    </p>
                  </div>
                </div>
              </div>
            </div>

            <!-- Autovacuum Configuration -->
            <div class="bg-white dark:bg-gray-800 shadow-sm border border-gray-200 dark:border-gray-700 rounded-lg overflow-hidden mb-8">
              <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700 flex items-center justify-between">
                <h3 class="text-sm font-semibold text-gray-900 dark:text-white uppercase tracking-wider">
                  Autovacuum Configuration
                </h3>
                <span v-if="autovacuumConfig" :class="[
                  'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                  autovacuumConfig.enabled
                    ? 'bg-success-100 dark:bg-success-900/30 text-success-800 dark:text-success-200'
                    : 'bg-error-100 dark:bg-error-900/30 text-error-800 dark:text-error-200'
                ]">
                  {{ autovacuumConfig.enabled ? 'Enabled' : 'Disabled' }}
                </span>
              </div>
              <div v-if="autovacuumConfig" class="p-6">
                <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
                  <div>
                    <p class="text-xs text-gray-500 dark:text-gray-400">Vacuum Threshold</p>
                    <p class="text-sm font-medium text-gray-900 dark:text-white">{{ autovacuumConfig.vacuum_threshold }}</p>
                  </div>
                  <div>
                    <p class="text-xs text-gray-500 dark:text-gray-400">Vacuum Scale Factor</p>
                    <p class="text-sm font-medium text-gray-900 dark:text-white">{{ ((autovacuumConfig?.vacuum_scale_factor || 0) * 100).toFixed(0) }}%</p>
                  </div>
                  <div>
                    <p class="text-xs text-gray-500 dark:text-gray-400">Analyze Threshold</p>
                    <p class="text-sm font-medium text-gray-900 dark:text-white">{{ autovacuumConfig.analyze_threshold }}</p>
                  </div>
                  <div>
                    <p class="text-xs text-gray-500 dark:text-gray-400">Analyze Scale Factor</p>
                    <p class="text-sm font-medium text-gray-900 dark:text-white">{{ ((autovacuumConfig?.analyze_scale_factor || 0) * 100).toFixed(0) }}%</p>
                  </div>
                  <div>
                    <p class="text-xs text-gray-500 dark:text-gray-400">Max Workers</p>
                    <p class="text-sm font-medium text-gray-900 dark:text-white">{{ autovacuumConfig.max_workers }}</p>
                  </div>
                  <div>
                    <p class="text-xs text-gray-500 dark:text-gray-400">Naptime</p>
                    <p class="text-sm font-medium text-gray-900 dark:text-white">{{ autovacuumConfig.naptime_seconds }}s</p>
                  </div>
                  <div>
                    <p class="text-xs text-gray-500 dark:text-gray-400">Cost Delay</p>
                    <p class="text-sm font-medium text-gray-900 dark:text-white">{{ autovacuumConfig.vacuum_cost_delay_ms }}ms</p>
                  </div>
                  <div>
                    <p class="text-xs text-gray-500 dark:text-gray-400">Maintenance Work Mem</p>
                    <p class="text-sm font-medium text-gray-900 dark:text-white">{{ autovacuumConfig.maintenance_work_mem }}</p>
                  </div>
                </div>
              </div>
            </div>

            <!-- Table Statistics - UsersView Style -->
            <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
              <div class="p-6 border-b border-gray-200 dark:border-gray-700">
                <div class="flex items-center justify-between">
                  <div>
                    <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Table Statistics</h3>
                    <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ dbHealth?.tables?.length || 0 }} table(s) in database</p>
                  </div>
                  <button
                    @click="refreshDBMaintenance"
                    :disabled="dbLoading"
                    class="inline-flex items-center px-3 py-1.5 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-lg text-xs font-medium text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-600 transition-colors disabled:opacity-50"
                  >
                    <ArrowPathIcon :class="['h-3.5 w-3.5 mr-1.5', dbLoading && 'animate-spin']" />
                    Refresh
                  </button>
                </div>
              </div>

              <div class="overflow-x-auto overflow-y-visible">
                <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
                  <thead class="bg-gray-50 dark:bg-gray-900/50">
                    <tr>
                      <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                        <button @click="sortDbTablesBy('table_name')" class="group inline-flex">
                          Table
                          <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                            <ChevronDownIcon v-if="dbSortColumn === 'table_name' && dbSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="dbSortColumn === 'table_name' && dbSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                        <button @click="sortDbTablesBy('total_size_bytes')" class="group inline-flex">
                          Size
                          <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                            <ChevronDownIcon v-if="dbSortColumn === 'total_size_bytes' && dbSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="dbSortColumn === 'total_size_bytes' && dbSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                        <button @click="sortDbTablesBy('dead_tuples')" class="group inline-flex">
                          Live / Dead
                          <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                            <ChevronDownIcon v-if="dbSortColumn === 'dead_tuples' && dbSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="dbSortColumn === 'dead_tuples' && dbSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                        <button @click="sortDbTablesBy('bloat_percent')" class="group inline-flex">
                          Bloat
                          <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                            <ChevronDownIcon v-if="dbSortColumn === 'bloat_percent' && dbSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="dbSortColumn === 'bloat_percent' && dbSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                        <button @click="sortDbTablesBy('last_vacuum')" class="group inline-flex">
                          Last Vacuum
                          <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                            <ChevronDownIcon v-if="dbSortColumn === 'last_vacuum' && dbSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="dbSortColumn === 'last_vacuum' && dbSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                        Actions
                      </th>
                    </tr>
                  </thead>
                  <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
                    <tr
                      v-for="table in sortedDbTables"
                      :key="table.full_table_name"
                      class="hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors"
                    >
                      <td class="px-6 py-4 whitespace-nowrap">
                        <div class="text-sm font-medium text-gray-900 dark:text-white">{{ table.table_name }}</div>
                        <div class="text-xs text-gray-500 dark:text-gray-400">{{ table.schema_name }}</div>
                      </td>
                      <td class="px-6 py-4 whitespace-nowrap">
                        <div class="text-sm text-gray-900 dark:text-white">{{ table.total_size_human }}</div>
                        <div class="text-xs text-gray-500 dark:text-gray-400">
                          Data: {{ table.table_size_human }} / Idx: {{ table.index_size_human }}
                        </div>
                      </td>
                      <td class="px-6 py-4 whitespace-nowrap">
                        <div class="text-sm text-gray-900 dark:text-white">
                          {{ (table.live_tuples || 0).toLocaleString() }} / {{ (table.dead_tuples || 0).toLocaleString() }}
                        </div>
                        <div class="flex items-center space-x-2 mt-1">
                          <div class="flex-1 bg-gray-200 dark:bg-gray-700 rounded-full h-1.5 w-20">
                            <div
                              class="h-1.5 rounded-full transition-all duration-300"
                              :class="getBloatColor(table.dead_tuple_ratio || 0)"
                              :style="{ width: `${Math.min(table.dead_tuple_ratio || 0, 100)}%` }"
                            ></div>
                          </div>
                          <span class="text-xs text-gray-500 dark:text-gray-400">{{ (table.dead_tuple_ratio || 0).toFixed(1) }}%</span>
                        </div>
                      </td>
                      <td class="px-6 py-4 whitespace-nowrap">
                        <span :class="['inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium', getBloatBadgeClass(table.bloat_percent)]">
                          {{ (table.bloat_percent || 0).toFixed(1) }}%
                        </span>
                      </td>
                      <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                        <div>{{ formatRelativeTime(table.last_autovacuum || table.last_vacuum) }}</div>
                        <div class="text-xs">
                          {{ (table.autovacuum_count || 0) + (table.vacuum_count || 0) }} total
                        </div>
                      </td>
                      <td class="px-6 py-4 whitespace-nowrap text-sm font-medium space-x-3">
                        <!-- VACUUM Button with Tooltip -->
                        <div class="inline-flex relative group hover:z-[9999]">
                          <button
                            @click="runQuickVacuum(table.full_table_name)"
                            :disabled="operationLoading[`vacuum-${table.full_table_name}`]"
                            class="inline-flex items-center text-primary-600 hover:text-primary-900 dark:text-primary-400 dark:hover:text-primary-300 transition-colors disabled:opacity-50"
                          >
                            <ArrowPathIcon :class="['h-4 w-4', operationLoading[`vacuum-${table.full_table_name}`] && 'animate-spin']" />
                          </button>
                          <div class="absolute bottom-full left-1/2 transform -translate-x-1/2 mb-2 px-2 py-1 bg-gray-900 text-white text-xs rounded opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none whitespace-nowrap z-[9999] shadow-xl">
                            VACUUM ANALYZE
                            <div class="absolute top-full left-1/2 transform -translate-x-1/2 border-4 border-transparent border-t-gray-900"></div>
                          </div>
                        </div>
                        <!-- ANALYZE Button with Tooltip -->
                        <div class="inline-flex relative group hover:z-[9999]">
                          <button
                            @click="runQuickAnalyze(table.full_table_name)"
                            :disabled="operationLoading[`analyze-${table.full_table_name}`]"
                            class="inline-flex items-center text-success-600 hover:text-success-900 dark:text-success-400 dark:hover:text-success-300 transition-colors disabled:opacity-50"
                          >
                            <ChartBarIcon :class="['h-4 w-4', operationLoading[`analyze-${table.full_table_name}`] && 'animate-spin']" />
                          </button>
                          <div class="absolute bottom-full left-1/2 transform -translate-x-1/2 mb-2 px-2 py-1 bg-gray-900 text-white text-xs rounded opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none whitespace-nowrap z-[9999] shadow-xl">
                            ANALYZE only
                            <div class="absolute top-full left-1/2 transform -translate-x-1/2 border-4 border-transparent border-t-gray-900"></div>
                          </div>
                        </div>
                      </td>
                    </tr>
                    <tr v-if="!sortedDbTables || sortedDbTables.length === 0">
                      <td colspan="6" class="px-6 py-12 text-center text-sm text-gray-500 dark:text-gray-400">
                        No table data available
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </template>
        </div>
      </template>
    </div>

    <!-- Gap Details Modal -->
    <TransitionRoot :show="selectedTable !== null" as="template">
      <Dialog @close="selectedTable = null" class="relative z-50">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-black bg-opacity-50 transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-4xl sm:p-6">
                <div class="w-full">
                  <div class="flex items-center justify-between mb-4">
                    <div>
                      <DialogTitle class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                        Gaps in {{ selectedTable?.table_name }}
                      </DialogTitle>
                      <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">
                        Showing {{ selectedTable?.gaps?.length || 0 }} gaps (limited to 100 most recent)
                      </p>
                    </div>
                    <button
                      v-if="selectedTable && selectedTable.gaps && selectedTable.gaps.some(g => g.is_backfillable)"
                      @click="backfillAllGaps"
                      :disabled="backfillAllLoading"
                      class="inline-flex items-center px-4 py-2 bg-secondary-600 text-white text-sm font-medium rounded-md hover:bg-secondary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                    >
                      <ArrowPathIcon v-if="backfillAllLoading" class="h-4 w-4 mr-2 animate-spin" />
                      <span v-if="backfillAllLoading">Backfilling Visible Gaps...</span>
                      <span v-else>Backfill Visible Gaps ({{ selectedTable.gaps.filter(g => g.is_backfillable).length }})</span>
                    </button>
                  </div>

                  <div v-if="selectedTable && selectedTable.gaps && selectedTable.gaps.length > 0" class="mt-4">
                    <div class="overflow-x-auto">
                      <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
                        <thead class="bg-gray-50 dark:bg-gray-900">
                          <tr>
                            <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Start Time</th>
                            <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">End Time</th>
                            <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Duration</th>
                            <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Status</th>
                            <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Action</th>
                          </tr>
                        </thead>
                        <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
                          <tr v-for="(gap, index) in selectedTable.gaps" :key="index" class="hover:bg-gray-50 dark:hover:bg-gray-900">
                            <td class="px-4 py-3 whitespace-nowrap text-sm text-gray-900 dark:text-white">
                              {{ formatTimestamp(gap.start_time) }}
                            </td>
                            <td class="px-4 py-3 whitespace-nowrap text-sm text-gray-900 dark:text-white">
                              {{ formatTimestamp(gap.end_time) }}
                            </td>
                            <td class="px-4 py-3 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                              {{ gap.duration }}
                            </td>
                            <td class="px-4 py-3 whitespace-nowrap">
                              <span
                                v-if="gap.is_backfillable"
                                class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-success-100 dark:bg-success-900/30 text-success-800 dark:text-success-200"
                              >
                                <CheckCircleIcon class="h-3 w-3 mr-1" />
                                Backfillable
                              </span>
                              <span
                                v-else
                                class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-error-100 dark:bg-error-900/30 text-error-800 dark:text-error-200"
                                :title="gap.gap_reason"
                              >
                                <XCircleIcon class="h-3 w-3 mr-1" />
                                No Source Data
                              </span>
                            </td>
                            <td class="px-4 py-3 whitespace-nowrap text-right text-sm">
                              <button
                                v-if="gap.is_backfillable"
                                @click="confirmBackfill(selectedTable.table_name, gap, index)"
                                :disabled="gapBackfillLoading[`${selectedTable.table_name}-${index}`]"
                                class="inline-flex items-center px-3 py-1.5 bg-secondary-600 text-white text-xs font-medium rounded-md hover:bg-secondary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                              >
                                <span v-if="gapBackfillLoading[`${selectedTable.table_name}-${index}`]">
                                  <ArrowPathIcon class="h-3.5 w-3.5 animate-spin" />
                                </span>
                                <span v-else>Backfill This Gap</span>
                              </button>
                              <span v-else class="text-gray-400 dark:text-gray-600">-</span>
                            </td>
                          </tr>
                        </tbody>
                      </table>
                    </div>
                  </div>

                  <div v-else class="mt-4 text-center text-sm text-gray-500 dark:text-gray-400 py-8">
                    No gaps found for this table
                  </div>
                </div>

                <div class="mt-6 sm:flex sm:flex-row-reverse">
                  <button
                    type="button"
                    @click="selectedTable = null"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:mt-0 sm:w-auto"
                  >
                    Close
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Confirm Backfill Modal -->
    <TransitionRoot :show="confirmBackfillModal.show" as="template">
      <Dialog @close="confirmBackfillModal.show = false" class="relative z-50">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-black bg-opacity-50 transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div>
                  <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-secondary-100 dark:bg-secondary-900/30">
                    <ExclamationTriangleIcon class="h-6 w-6 text-secondary-600 dark:text-secondary-400" />
                  </div>
                  <div class="mt-3 text-center sm:mt-5">
                    <DialogTitle class="text-base font-semibold leading-6 text-gray-900 dark:text-white">
                      Confirm Gap Backfill
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-gray-500 dark:text-gray-400">
                        Backfill gap from <strong>{{ formatTimestamp(confirmBackfillModal.gap?.start_time) }}</strong> to <strong>{{ formatTimestamp(confirmBackfillModal.gap?.end_time) }}</strong>?
                      </p>
                      <p class="text-xs text-gray-400 dark:text-gray-500 mt-2">
                        This operation may take several seconds to complete.
                      </p>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
                  <button
                    type="button"
                    @click="executeBackfill"
                    class="inline-flex w-full justify-center rounded-md bg-secondary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-secondary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-secondary-600 sm:col-start-2"
                  >
                    Confirm Backfill
                  </button>
                  <button
                    type="button"
                    @click="confirmBackfillModal.show = false"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:col-start-1 sm:mt-0"
                  >
                    Cancel
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Confirm DB Operation Modal -->
    <TransitionRoot :show="confirmOperationModal.show" as="template">
      <Dialog @close="confirmOperationModal.show = false" class="relative z-50">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-black bg-opacity-50 transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div>
                  <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full" :class="confirmOperationModal.operation === 'vacuum_full' ? 'bg-warning-100 dark:bg-warning-900/30' : 'bg-secondary-100 dark:bg-secondary-900/30'">
                    <ExclamationTriangleIcon v-if="confirmOperationModal.operation === 'vacuum_full'" class="h-6 w-6 text-warning-600 dark:text-warning-400" />
                    <CogIcon v-else class="h-6 w-6 text-secondary-600 dark:text-secondary-400" />
                  </div>
                  <div class="mt-3 text-center sm:mt-5">
                    <DialogTitle class="text-base font-semibold leading-6 text-gray-900 dark:text-white">
                      Confirm {{ confirmOperationModal.operation?.replace('_', ' ').toUpperCase() }}
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-gray-500 dark:text-gray-400">
                        {{ confirmOperationModal.tableName ? `Run operation on table: ${confirmOperationModal.tableName}` : 'Run operation on all tables' }}
                      </p>
                      <p v-if="confirmOperationModal.warning" class="text-xs text-warning-600 dark:text-warning-400 mt-3 bg-warning-50 dark:bg-warning-900/20 p-3 rounded">
                        <InformationCircleIcon class="h-4 w-4 inline mr-1" />
                        {{ confirmOperationModal.warning }}
                      </p>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
                  <button
                    type="button"
                    @click="executeOperation"
                    :class="[
                      'inline-flex w-full justify-center rounded-md px-3 py-2 text-sm font-semibold text-white shadow-sm sm:col-start-2',
                      confirmOperationModal.operation === 'vacuum_full'
                        ? 'bg-warning-600 hover:bg-warning-500 focus-visible:outline-warning-600'
                        : 'bg-primary-600 hover:bg-primary-500 focus-visible:outline-secondary-600'
                    ]"
                  >
                    Confirm
                  </button>
                  <button
                    type="button"
                    @click="confirmOperationModal.show = false"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:col-start-1 sm:mt-0"
                  >
                    Cancel
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import {
  WrenchScrewdriverIcon,
  ArrowPathIcon,
  CheckCircleIcon,
  ExclamationTriangleIcon,
  XCircleIcon,
  TableCellsIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  ChevronUpDownIcon,
  ChartBarIcon,
  RocketLaunchIcon,
  CircleStackIcon,
  CogIcon,
  PlayIcon,
  CommandLineIcon,
  ArrowDownTrayIcon,
  InformationCircleIcon,
} from '@heroicons/vue/24/outline'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild, Popover, PopoverButton, PopoverPanel } from '@headlessui/vue'
import {
  getWorkerStatus,
  getAggregationCompleteness,
  triggerGapBackfill,
  getDBHealth,
  getAutovacuumConfig,
  runVacuum,
  runRepack,
  runReindex,
  runAnalyze,
  getPgRepackStatus,
  installPgRepack,
  getMaintenanceOperations
} from '@/services/maintenanceApi'
import { useToast } from '@/composables/useToast'

const { addToast } = useToast()

// Tabs configuration
const maintenanceTabs = [
  {
    id: 'aggregation',
    name: 'Data Aggregation',
    icon: ChartBarIcon,
  },
  {
    id: 'database',
    name: 'DB Maintenance',
    icon: CircleStackIcon,
  },
]

const activeTab = ref('aggregation')
const loading = ref(false)
const workerStatus = ref(null)
const completeness = ref(null)
const selectedTable = ref(null)
const gapBackfillLoading = ref({})
const backfillAllLoading = ref(false)
const confirmBackfillModal = ref({
  show: false,
  tableName: null,
  gap: null,
  gapIndex: null,
})

// DB Maintenance state
const dbHealth = ref(null)
const autovacuumConfig = ref(null)
const pgRepackStatus = ref(null)
const dbLoading = ref(false)
const operationLoading = ref({})
const selectedDbTable = ref(null)
const vacuumOptions = ref({
  full: false,
  analyze: true,
  verbose: false
})
const confirmOperationModal = ref({
  show: false,
  operation: null,
  tableName: null,
  warning: null
})

// DB Table Sorting state
const dbSortColumn = ref('total_size_bytes')
const dbSortOrder = ref('desc')

// Running operations state (for async operations like pg_repack)
const runningOperations = ref({})
let operationsPollingInterval = null

// Sorting
const sortColumn = ref('table_name')
const sortDirection = ref('asc')

// Computed properties
const totalTablesCount = computed(() => {
  if (!completeness.value?.tables) return 0
  return completeness.value.tables.length
})

const completeTablesCount = computed(() => {
  if (!completeness.value?.tables) return 0
  return completeness.value.tables.filter(t => !t.gaps || t.gaps.length === 0).length
})

const totalGapsCount = computed(() => {
  if (!completeness.value?.tables) return 0
  return completeness.value.tables.reduce((sum, t) => {
    return sum + (t.gaps ? t.gaps.length : 0)
  }, 0)
})

const tierWarningsCount = computed(() => {
  if (!workerStatus.value?.tier_statuses) return 0
  return workerStatus.value.tier_statuses.filter(t => t.status === 'warning' || t.status === 'critical').length
})

const sortedTables = computed(() => {
  if (!completeness.value?.tables) return []

  const tables = completeness.value.tables.map(t => {
    const gap_count = t.gaps ? t.gaps.length : 0
    // If table has no gaps, ensure completeness is 100%
    const completeness_percent = gap_count === 0 ? 100 : (t.completeness_percent || 0)

    return {
      ...t,
      gap_count,
      completeness_percent
    }
  })

  tables.sort((a, b) => {
    let aVal = a[sortColumn.value]
    let bVal = b[sortColumn.value]

    if (sortColumn.value === 'gap_count') {
      aVal = a.gap_count
      bVal = b.gap_count
    }

    if (sortDirection.value === 'asc') {
      return aVal > bVal ? 1 : -1
    } else {
      return aVal < bVal ? 1 : -1
    }
  })

  return tables
})

// DB Maintenance computed properties
const dbTablesNeedingAttention = computed(() => {
  if (!dbHealth.value?.tables) return 0
  return dbHealth.value.tables.filter(t => t.dead_tuple_ratio > 10).length
})

const dbTotalBloatSize = computed(() => {
  if (!dbHealth.value?.tables) return '0 B'
  const totalBytes = dbHealth.value.tables.reduce((sum, t) => sum + (t.bloat_bytes || 0), 0)
  return formatBytesHuman(totalBytes)
})

const sortedDbTables = computed(() => {
  if (!dbHealth.value?.tables) return []

  // If no sort column set, default sort by size descending
  if (!dbSortColumn.value || !dbSortOrder.value) {
    return [...dbHealth.value.tables].sort((a, b) => b.total_size_bytes - a.total_size_bytes)
  }

  return [...dbHealth.value.tables].sort((a, b) => {
    let aVal = a[dbSortColumn.value]
    let bVal = b[dbSortColumn.value]

    // Handle special cases for date-based sorting
    if (dbSortColumn.value === 'last_vacuum') {
      aVal = a.last_autovacuum || a.last_vacuum
      bVal = b.last_autovacuum || b.last_vacuum
      // Convert to timestamps for comparison
      aVal = aVal ? new Date(aVal).getTime() : 0
      bVal = bVal ? new Date(bVal).getTime() : 0
    }

    // Handle null/undefined values
    if (aVal === null || aVal === undefined) return 1
    if (bVal === null || bVal === undefined) return -1

    // Compare values
    let result = 0
    if (typeof aVal === 'string' && typeof bVal === 'string') {
      result = aVal.localeCompare(bVal)
    } else if (typeof aVal === 'number' && typeof bVal === 'number') {
      result = aVal - bVal
    }

    return dbSortOrder.value === 'asc' ? result : -result
  })
})

// Methods
const sortDbTablesBy = (column) => {
  if (dbSortColumn.value === column) {
    // Same column clicked: cycle through states
    if (dbSortOrder.value === 'asc') {
      dbSortOrder.value = 'desc'
    } else if (dbSortOrder.value === 'desc') {
      // Third click: reset to default (size desc)
      dbSortColumn.value = 'total_size_bytes'
      dbSortOrder.value = 'desc'
    }
  } else {
    // Different column clicked: start with ascending (or desc for size/numeric)
    dbSortColumn.value = column
    dbSortOrder.value = column === 'total_size_bytes' || column === 'dead_tuples' || column === 'bloat_percent' ? 'desc' : 'asc'
  }
}

const sortBy = (column) => {
  if (sortColumn.value === column) {
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = column
    sortDirection.value = 'asc'
  }
}

const getHealthBadgeClass = (health) => {
  switch (health) {
    case 'healthy':
      return 'bg-success-100 dark:bg-success-900/30'
    case 'degraded':
      return 'bg-warning-100 dark:bg-warning-900/30'
    case 'critical':
      return 'bg-error-100 dark:bg-error-900/30'
    default:
      return 'bg-gray-100 dark:bg-gray-700'
  }
}

const getHealthGradientClass = (health) => {
  switch (health) {
    case 'healthy':
      return 'bg-gradient-to-r from-success-500 to-success-600'
    case 'degraded':
      return 'bg-gradient-to-r from-warning-500 to-warning-600'
    case 'critical':
      return 'bg-gradient-to-r from-error-500 to-error-600'
    default:
      return 'bg-gradient-to-r from-gray-400 to-gray-500'
  }
}

const getCompletenessColor = (percent) => {
  if (percent >= 95) return 'bg-success-500'
  if (percent >= 80) return 'bg-warning-500'
  return 'bg-error-500'
}

const formatTimestamp = (timestamp) => {
  if (!timestamp) return 'N/A'
  const date = new Date(timestamp)
  if (isNaN(date.getTime())) return 'N/A'
  // Use browser's local timezone (Europe/Vienna for this user)
  return date.toLocaleString(undefined, {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  })
}

const loadWorkerStatus = async () => {
  try {
    workerStatus.value = await getWorkerStatus()
  } catch (error) {
    console.error('Failed to load worker status:', error)
    addToast('Failed to load worker status', 'error')
  }
}

const loadCompleteness = async () => {
  try {
    completeness.value = await getAggregationCompleteness()
  } catch (error) {
    console.error('Failed to load completeness:', error)
    addToast('Failed to load aggregation completeness', 'error')
  }
}

const refreshAll = async () => {
  loading.value = true
  await Promise.all([loadWorkerStatus(), loadCompleteness()])
  loading.value = false
}

const backfillAll = async () => {
  if (!completeness.value?.tables) return

  // Collect all backfillable gaps across all tables
  const allGaps = []
  completeness.value.tables.forEach(table => {
    if (table.gaps && table.gaps.length > 0) {
      table.gaps.forEach(gap => {
        if (gap.is_backfillable) {
          allGaps.push({
            tableName: table.table_name,
            gap: gap
          })
        }
      })
    }
  })

  if (allGaps.length === 0) {
    addToast('No backfillable gaps found', 'info')
    return
  }

  backfillAllLoading.value = true
  let successCount = 0
  let failCount = 0
  let totalRows = 0

  try {
    for (const { tableName, gap } of allGaps) {
      try {
        const result = await triggerGapBackfill(tableName, gap.start_time, gap.end_time)

        if (result.success && result.rows_aggregated > 0) {
          successCount++
          totalRows += result.rows_aggregated
        } else {
          failCount++
        }
      } catch (error) {
        console.error(`Failed to backfill gap in ${tableName}:`, error)
        failCount++
      }
    }

    // Show summary
    if (successCount > 0) {
      addToast(`Backfilled ${successCount} gaps (${totalRows} total rows)${failCount > 0 ? `, ${failCount} failed` : ''}`, 'success')
    } else {
      addToast(`Failed to backfill all ${failCount} gaps`, 'error')
    }

    // Reload data
    await loadCompleteness()
  } finally {
    backfillAllLoading.value = false
  }
}

const showGaps = (table) => {
  selectedTable.value = table
}

const confirmBackfill = (tableName, gap, gapIndex) => {
  if (!gap.is_backfillable) {
    addToast(`Cannot backfill gap: ${gap.gap_reason || 'No source data available'}`, 'error')
    return
  }

  confirmBackfillModal.value = {
    show: true,
    tableName,
    gap,
    gapIndex,
  }
}

const executeBackfill = async () => {
  const { tableName, gap, gapIndex } = confirmBackfillModal.value
  confirmBackfillModal.value.show = false

  const gapKey = `${tableName}-${gapIndex}`
  gapBackfillLoading.value[gapKey] = true

  try {
    const result = await triggerGapBackfill(tableName, gap.start_time, gap.end_time)

    if (result.success) {
      // Check if any rows were actually aggregated
      if (result.rows_aggregated > 0) {
        addToast(`Gap backfilled: ${result.rows_aggregated} rows in ${result.execution_time_ms}ms`, 'success')
      } else {
        addToast('Backfill completed but no rows aggregated (no source data available)', 'warning')
      }

      // Reload data immediately and update selectedTable if still open
      await loadCompleteness()

      // Update selectedTable with fresh data if modal is still open
      if (selectedTable.value) {
        const updatedTable = completeness.value?.tables.find(t => t.table_name === selectedTable.value.table_name)
        if (updatedTable) {
          selectedTable.value = updatedTable
        }
      }
    } else {
      addToast(result.message || 'Gap backfill failed', 'error')
    }
  } catch (error) {
    addToast(error.message || 'Gap backfill operation failed', 'error')
  } finally {
    delete gapBackfillLoading.value[gapKey]
  }
}

const backfillAllGaps = async () => {
  if (!selectedTable.value || !selectedTable.value.gaps) return

  const backfillableGaps = selectedTable.value.gaps.filter(g => g.is_backfillable)

  if (backfillableGaps.length === 0) {
    addToast('No backfillable gaps found', 'warning')
    return
  }

  backfillAllLoading.value = true

  let successCount = 0
  let failCount = 0
  let noDataCount = 0
  let totalRowsAggregated = 0

  for (const gap of backfillableGaps) {
    try {
      const result = await triggerGapBackfill(selectedTable.value.table_name, gap.start_time, gap.end_time)

      if (result.success) {
        if (result.rows_aggregated > 0) {
          successCount++
          totalRowsAggregated += result.rows_aggregated
        } else {
          noDataCount++
        }
      } else {
        failCount++
      }
    } catch (error) {
      failCount++
    }
  }

  backfillAllLoading.value = false

  // Reload data and update selectedTable
  await loadCompleteness()

  if (selectedTable.value) {
    const updatedTable = completeness.value?.tables.find(t => t.table_name === selectedTable.value.table_name)
    if (updatedTable) {
      selectedTable.value = updatedTable
    }
  }

  // Show detailed summary toast
  if (successCount > 0 && failCount === 0 && noDataCount === 0) {
    addToast(`All ${successCount} gaps backfilled successfully (${totalRowsAggregated} rows)`, 'success')
  } else if (successCount > 0 || noDataCount > 0) {
    const parts = []
    if (successCount > 0) parts.push(`${successCount} backfilled (${totalRowsAggregated} rows)`)
    if (noDataCount > 0) parts.push(`${noDataCount} no source data`)
    if (failCount > 0) parts.push(`${failCount} failed`)
    addToast(parts.join(', '), noDataCount > 0 ? 'warning' : 'success')
  } else {
    addToast(`All ${failCount} gap backfills failed`, 'error')
  }
}

// ============================================================================
// DB MAINTENANCE METHODS
// ============================================================================

const formatBytesHuman = (bytes) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}

const loadDBHealth = async () => {
  try {
    dbHealth.value = await getDBHealth()
  } catch (error) {
    console.error('Failed to load DB health:', error)
    addToast('Failed to load database health', 'error')
  }
}

const loadAutovacuumConfig = async () => {
  try {
    autovacuumConfig.value = await getAutovacuumConfig()
  } catch (error) {
    console.error('Failed to load autovacuum config:', error)
    addToast('Failed to load autovacuum configuration', 'error')
  }
}

const loadPgRepackStatus = async () => {
  try {
    pgRepackStatus.value = await getPgRepackStatus()
  } catch (error) {
    console.error('Failed to load pg_repack status:', error)
  }
}

// Track if we've shown the completed/failed toast to avoid duplicates
const shownOperationToasts = ref(new Set())

// Operation display names
const operationDisplayNames = {
  'vacuum': 'VACUUM',
  'vacuum_full': 'VACUUM FULL',
  'analyze': 'ANALYZE',
  'repack': 'REPACK',
  'reindex': 'REINDEX'
}

// Load running maintenance operations status
const loadMaintenanceOperations = async (isInitialLoad = false) => {
  try {
    const result = await getMaintenanceOperations()
    runningOperations.value = result.operations || {}

    let hasRunningOps = false

    // Check all operation types
    for (const opKey of Object.keys(operationDisplayNames)) {
      const op = runningOperations.value[opKey]
      const displayName = operationDisplayNames[opKey]

      if (op) {
        if (op.status === 'running') {
          hasRunningOps = true
          // Update button loading state
          operationLoading.value[opKey] = true
          // Show toast on initial page load if operation is running
          if (isInitialLoad && !shownOperationToasts.value.has(`${opKey}-running`)) {
            addToast(`${displayName} is currently running in background...`, 'info')
            shownOperationToasts.value.add(`${opKey}-running`)
          }
        } else if (op.status === 'completed' && !shownOperationToasts.value.has(op.id)) {
          shownOperationToasts.value.add(op.id)
          addToast(`${displayName} completed successfully: ${op.message}`, 'success')
          // Refresh DB health to show updated stats
          await loadDBHealth()
          operationLoading.value[opKey] = false
        } else if (op.status === 'failed' && !shownOperationToasts.value.has(op.id)) {
          shownOperationToasts.value.add(op.id)
          addToast(`${displayName} failed: ${op.error}`, 'error')
          operationLoading.value[opKey] = false
        }
      } else {
        // No operation - ensure loading state is cleared
        operationLoading.value[opKey] = false
      }
    }

    // Stop polling if no running operations
    if (!hasRunningOps) {
      stopOperationsPolling()
    } else {
      // Ensure polling is running
      startOperationsPolling()
    }
  } catch (error) {
    console.error('Failed to load maintenance operations:', error)
  }
}

// Start polling for operation status
const startOperationsPolling = () => {
  if (operationsPollingInterval) return
  operationsPollingInterval = setInterval(loadMaintenanceOperations, 3000)
}

// Stop polling
const stopOperationsPolling = () => {
  if (operationsPollingInterval) {
    clearInterval(operationsPollingInterval)
    operationsPollingInterval = null
  }
}

const refreshDBMaintenance = async (isInitialLoad = false) => {
  dbLoading.value = true
  await Promise.all([loadDBHealth(), loadAutovacuumConfig(), loadPgRepackStatus(), loadMaintenanceOperations(isInitialLoad)])
  dbLoading.value = false
}

const getBloatColor = (percent) => {
  if (percent < 5) return 'bg-success-500'
  if (percent < 15) return 'bg-warning-500'
  return 'bg-error-500'
}

const getBloatBadgeClass = (percent) => {
  if (percent < 5) return 'bg-success-100 dark:bg-success-900/30 text-success-800 dark:text-success-200'
  if (percent < 15) return 'bg-warning-100 dark:bg-warning-900/30 text-warning-800 dark:text-warning-200'
  return 'bg-error-100 dark:bg-error-900/30 text-error-800 dark:text-error-200'
}

const formatRelativeTime = (timestamp) => {
  if (!timestamp) return 'Never'
  const date = new Date(timestamp)
  const now = new Date()
  const diffMs = now - date
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMins / 60)
  const diffDays = Math.floor(diffHours / 24)

  if (diffMins < 1) return 'Just now'
  if (diffMins < 60) return `${diffMins}m ago`
  if (diffHours < 24) return `${diffHours}h ago`
  if (diffDays < 7) return `${diffDays}d ago`
  return date.toLocaleDateString()
}

const confirmOperation = (operation, tableName = null, warning = null) => {
  confirmOperationModal.value = {
    show: true,
    operation,
    tableName,
    warning: warning || getOperationWarning(operation)
  }
}

const getOperationWarning = (operation) => {
  switch (operation) {
    case 'vacuum_full':
      return 'VACUUM FULL requires an exclusive lock and will block all operations on the affected tables. This can take a significant amount of time for large tables.'
    case 'repack':
      return 'pg_repack will reorganize tables online with minimal locking. This is recommended over VACUUM FULL for production systems.'
    case 'reindex':
      return 'REINDEX CONCURRENTLY will rebuild indexes without blocking other operations. This may take time for large indexes.'
    default:
      return null
  }
}

const executeOperation = async () => {
  const { operation, tableName } = confirmOperationModal.value
  confirmOperationModal.value.show = false

  const opKey = tableName ? `${operation}-${tableName}` : operation
  operationLoading.value[opKey] = true

  try {
    let result
    switch (operation) {
      case 'vacuum':
        result = await runVacuum({ tableName, analyze: vacuumOptions.value.analyze })
        break
      case 'vacuum_full':
        result = await runVacuum({ tableName, full: true, analyze: vacuumOptions.value.analyze })
        break
      case 'vacuum_analyze':
        result = await runVacuum({ tableName, analyze: true })
        break
      case 'analyze':
        result = await runAnalyze(tableName)
        break
      case 'repack':
        result = await runRepack({ tableName })
        break
      case 'reindex':
        result = await runReindex(tableName)
        break
    }

    // All operations now run asynchronously - start polling for status
    if (result?.async) {
      const opNames = {
        'vacuum': 'VACUUM',
        'vacuum_full': 'VACUUM FULL',
        'vacuum_analyze': 'VACUUM ANALYZE',
        'analyze': 'ANALYZE',
        'repack': 'REPACK',
        'reindex': 'REINDEX'
      }
      addToast(`${opNames[operation] || operation} started in background...`, 'info')
      startOperationsPolling()
      // Keep loading state on - it will be cleared by polling
      return
    }

    if (result?.success) {
      addToast(result.message || `${operation} completed successfully`, 'success')
      await loadDBHealth()
    } else {
      addToast(result?.message || `${operation} failed`, 'error')
    }
  } catch (error) {
    addToast(error.message || `${operation} failed`, 'error')
  } finally {
    // Don't clear loading for async operations - polling will do it
    if (!operationLoading.value[opKey]) {
      delete operationLoading.value[opKey]
    }
  }
}

const runQuickVacuum = async (tableName = null) => {
  const opKey = tableName ? `vacuum-${tableName}` : 'vacuum'
  operationLoading.value[opKey] = true

  try {
    const result = await runVacuum({ tableName, analyze: true })
    // VACUUM now runs asynchronously
    if (result?.async) {
      addToast('VACUUM ANALYZE started in background...', 'info')
      startOperationsPolling()
      return
    }
    if (result?.success) {
      addToast(result.message, 'success')
      await loadDBHealth()
    } else {
      addToast(result?.message || 'VACUUM failed', 'error')
    }
  } catch (error) {
    addToast(error.message || 'VACUUM failed', 'error')
  } finally {
    // Don't clear if async - polling will do it
    if (!operationLoading.value[opKey]?.async) {
      delete operationLoading.value[opKey]
    }
  }
}

const runQuickAnalyze = async (tableName = null) => {
  const opKey = tableName ? `analyze-${tableName}` : 'analyze'
  operationLoading.value[opKey] = true

  try {
    const result = await runAnalyze(tableName)
    // ANALYZE now runs asynchronously
    if (result?.async) {
      addToast('ANALYZE started in background...', 'info')
      startOperationsPolling()
      return
    }
    if (result?.success) {
      addToast(result.message, 'success')
      await loadDBHealth()
    } else {
      addToast(result?.message || 'ANALYZE failed', 'error')
    }
  } catch (error) {
    addToast(error.message || 'ANALYZE failed', 'error')
  } finally {
    // Don't clear if async - polling will do it
    if (!operationLoading.value[opKey]?.async) {
      delete operationLoading.value[opKey]
    }
  }
}

const handleInstallPgRepack = async () => {
  operationLoading.value['install-pgrepack'] = true

  try {
    const result = await installPgRepack()
    if (result?.success) {
      addToast(result.message, 'success')
      await loadPgRepackStatus()
    } else {
      addToast(result?.error || result?.message || 'Installation failed', 'error')
    }
  } catch (error) {
    addToast(error.message || 'Installation failed', 'error')
  } finally {
    delete operationLoading.value['install-pgrepack']
  }
}

const copyToClipboard = async (text) => {
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
    } else {
      const textArea = document.createElement('textarea')
      textArea.value = text
      textArea.style.position = 'fixed'
      textArea.style.left = '-999999px'
      document.body.appendChild(textArea)
      textArea.select()
      document.execCommand('copy')
      document.body.removeChild(textArea)
    }
    addToast('Copied to clipboard', 'success')
  } catch (error) {
    addToast('Failed to copy', 'error')
  }
}

// Watch for tab changes to load data when switching to DB maintenance
watch(activeTab, (newTab) => {
  if (newTab === 'database') {
    if (!dbHealth.value) {
      // First time loading this tab
      refreshDBMaintenance(true)
    } else {
      // Tab was visited before - just check for running operations
      loadMaintenanceOperations(true)
    }
  }
})

onMounted(() => {
  refreshAll()
  // Also load DB maintenance data if we're on that tab
  if (activeTab.value === 'database') {
    refreshDBMaintenance(true)
  }
})

// Cleanup polling when component unmounts
onUnmounted(() => {
  stopOperationsPolling()
})
</script>

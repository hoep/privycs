<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Modern Clean Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-gradient-to-br from-indigo-600 to-purple-600 rounded-lg flex items-center justify-center">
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
              class="inline-flex items-center px-3 py-1.5 bg-indigo-600 dark:bg-indigo-600 border border-indigo-600 dark:border-indigo-500 rounded-lg text-xs font-medium text-white hover:bg-indigo-700 dark:hover:bg-indigo-700 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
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
                  ? 'text-indigo-600 dark:text-indigo-400 font-semibold'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors',
                activeTab === tab.id && 'bg-indigo-50 dark:bg-indigo-900/20'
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
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-indigo-600"></div>
      </div>

      <template v-else>
        <!-- Data Aggregation Tab -->
        <div v-show="activeTab === 'aggregation'">
          <!-- Stats Overview Cards -->
          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
            <!-- Worker Health -->
            <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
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
                      <CheckCircleIcon v-if="workerStatus?.overall_health === 'healthy'" class="h-7 w-7 text-green-600 dark:text-green-400" />
                      <ExclamationTriangleIcon v-else-if="workerStatus?.overall_health === 'degraded'" class="h-7 w-7 text-yellow-600 dark:text-yellow-400" />
                      <XCircleIcon v-else class="h-7 w-7 text-red-600 dark:text-red-400" />
                    </div>
                  </div>
                </div>
                <p class="text-xs text-gray-500 dark:text-gray-400 truncate">
                  {{ workerStatus?.enabled ? 'Worker running' : 'Worker disabled' }}
                </p>
              </div>
              <div class="h-1" :class="getHealthGradientClass(workerStatus?.overall_health)"></div>
            </div>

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
                    <div class="p-2.5 bg-blue-100 dark:bg-blue-900/30 rounded-lg">
                      <TableCellsIcon class="h-7 w-7 text-blue-600 dark:text-blue-400" />
                    </div>
                  </div>
                </div>
                <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Aggregation tables</p>
              </div>
              <div class="h-1 bg-gradient-to-r from-blue-500 to-blue-600"></div>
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
                    <div class="p-2.5 bg-green-100 dark:bg-green-900/30 rounded-lg">
                      <CheckCircleIcon class="h-7 w-7 text-green-600 dark:text-green-400" />
                    </div>
                  </div>
                </div>
                <p class="text-xs text-gray-500 dark:text-gray-400 truncate">No gaps found</p>
              </div>
              <div class="h-1 bg-gradient-to-r from-green-500 to-green-600"></div>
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
                    <div class="p-2.5 bg-yellow-100 dark:bg-yellow-900/30 rounded-lg">
                      <ExclamationTriangleIcon class="h-7 w-7 text-yellow-600 dark:text-yellow-400" />
                    </div>
                  </div>
                </div>
                <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Across all tables</p>
              </div>
              <div class="h-1 bg-gradient-to-r from-yellow-500 to-yellow-600"></div>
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
                        class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-yellow-100 dark:bg-yellow-900/30 text-yellow-800 dark:text-yellow-200"
                      >
                        {{ table.gap_count }} {{ table.gap_count === 1 ? 'gap' : 'gaps' }}
                      </span>
                      <span
                        v-else
                        class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 dark:bg-green-900/30 text-green-800 dark:text-green-200"
                      >
                        Complete
                      </span>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                      <button
                        v-if="table.gap_count > 0"
                        @click="showGaps(table)"
                        class="text-indigo-600 dark:text-indigo-400 hover:text-indigo-900 dark:hover:text-indigo-300 transition-colors"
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
                      class="inline-flex items-center px-4 py-2 bg-indigo-600 text-white text-sm font-medium rounded-md hover:bg-indigo-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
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
                                class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 dark:bg-green-900/30 text-green-800 dark:text-green-200"
                              >
                                <CheckCircleIcon class="h-3 w-3 mr-1" />
                                Backfillable
                              </span>
                              <span
                                v-else
                                class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-red-100 dark:bg-red-900/30 text-red-800 dark:text-red-200"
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
                                class="inline-flex items-center px-3 py-1.5 bg-indigo-600 text-white text-xs font-medium rounded-md hover:bg-indigo-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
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
                  <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-indigo-100 dark:bg-indigo-900/30">
                    <ExclamationTriangleIcon class="h-6 w-6 text-indigo-600 dark:text-indigo-400" />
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
                    class="inline-flex w-full justify-center rounded-md bg-indigo-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-indigo-600 sm:col-start-2"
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
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import {
  WrenchScrewdriverIcon,
  ArrowPathIcon,
  CheckCircleIcon,
  ExclamationTriangleIcon,
  XCircleIcon,
  TableCellsIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  ChartBarIcon,
  RocketLaunchIcon,
} from '@heroicons/vue/24/outline'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import { getWorkerStatus, getAggregationCompleteness, triggerGapBackfill } from '@/services/maintenanceApi'
import { useToast } from '@/composables/useToast'

const { addToast } = useToast()

// Tabs configuration
const maintenanceTabs = [
  {
    id: 'aggregation',
    name: 'Data Aggregation',
    icon: ChartBarIcon,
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

// Methods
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
      return 'bg-green-100 dark:bg-green-900/30'
    case 'degraded':
      return 'bg-yellow-100 dark:bg-yellow-900/30'
    case 'critical':
      return 'bg-red-100 dark:bg-red-900/30'
    default:
      return 'bg-gray-100 dark:bg-gray-700'
  }
}

const getHealthGradientClass = (health) => {
  switch (health) {
    case 'healthy':
      return 'bg-gradient-to-r from-green-500 to-green-600'
    case 'degraded':
      return 'bg-gradient-to-r from-yellow-500 to-yellow-600'
    case 'critical':
      return 'bg-gradient-to-r from-red-500 to-red-600'
    default:
      return 'bg-gradient-to-r from-gray-400 to-gray-500'
  }
}

const getCompletenessColor = (percent) => {
  if (percent >= 95) return 'bg-green-500'
  if (percent >= 80) return 'bg-yellow-500'
  return 'bg-red-500'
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

onMounted(() => {
  refreshAll()
})
</script>

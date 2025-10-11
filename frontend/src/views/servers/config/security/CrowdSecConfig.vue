<template>
  <div class="space-y-6">
    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
    </div>

    <template v-else>
      <!-- CrowdSec Status Header -->
      <div class="bg-white dark:bg-gray-800 shadow-sm rounded-xl border border-gray-200 dark:border-gray-700 overflow-hidden">
        <div class="bg-gradient-to-r from-blue-600 to-indigo-600 px-6 py-5">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-4">
              <div class="p-3 bg-white/10 backdrop-blur-sm rounded-lg">
                <ShieldCheckIcon class="h-8 w-8 text-white" />
              </div>
              <div>
                <h3 class="text-xl font-bold text-white">CrowdSec Security</h3>
                <p class="text-sm text-blue-100">Community-powered IPS/IDS with real-time threat blocking</p>
              </div>
            </div>
            <div class="flex items-center space-x-3">
              <!-- Service Status Badge -->
              <span
                :class="[
                  stats.serviceRunning
                    ? 'bg-green-400/20 text-green-100 ring-2 ring-green-400'
                    : 'bg-gray-400/20 text-gray-100 ring-2 ring-gray-400',
                  'inline-flex items-center px-4 py-2 rounded-full text-sm font-semibold backdrop-blur-sm'
                ]"
              >
                <span class="w-2.5 h-2.5 mr-2 rounded-full animate-pulse" :class="stats.serviceRunning ? 'bg-green-300' : 'bg-gray-300'"></span>
                {{ stats.serviceRunning ? 'Service Active' : 'Service Inactive' }}
              </span>

              <!-- Service Control Buttons -->
              <div class="flex items-center space-x-2">
                <!-- Deploy Button - only show when CrowdSec is not installed -->
                <button
                  v-if="!isCrowdSecInstalled"
                  @click="deployCrowdSec"
                  :disabled="isDeploying"
                  class="inline-flex items-center px-4 py-2 text-sm font-semibold text-white bg-gradient-to-r from-blue-600 to-indigo-600 hover:from-blue-700 hover:to-indigo-700 disabled:from-gray-600 disabled:to-gray-600 rounded-lg shadow-lg transition-all transform hover:scale-105"
                  title="Install and configure CrowdSec with ipset mode"
                >
                  <ArrowPathIcon :class="['h-5 w-5 mr-2', isDeploying && 'animate-spin']" />
                  {{ isDeploying ? 'Deploying...' : 'Deploy CrowdSec' }}
                </button>

                <!-- Service Control Buttons - only show when CrowdSec is installed -->
                <template v-if="isCrowdSecInstalled">
                  <button
                    v-if="!stats.serviceRunning"
                    @click="serviceStart"
                    :disabled="isServiceControlling"
                    class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-white bg-green-600 hover:bg-green-700 disabled:bg-gray-600 rounded-lg transition-colors"
                    title="Start CrowdSec service"
                  >
                    <PlayIcon class="h-4 w-4 mr-1" />
                    Start
                  </button>
                  <button
                    v-if="stats.serviceRunning"
                    @click="serviceStop"
                    :disabled="isServiceControlling"
                    class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-white bg-red-600 hover:bg-red-700 disabled:bg-gray-600 rounded-lg transition-colors"
                    title="Stop CrowdSec service"
                  >
                    <StopIcon class="h-4 w-4 mr-1" />
                    Stop
                  </button>
                  <button
                    @click="serviceRestart"
                    :disabled="isServiceControlling"
                    class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-white bg-yellow-600 hover:bg-yellow-700 disabled:bg-gray-600 rounded-lg transition-colors"
                    title="Restart CrowdSec service"
                  >
                    <ArrowPathIcon :class="['h-4 w-4 mr-1', isServiceControlling && 'animate-spin']" />
                    Restart
                  </button>
                </template>
              </div>
            </div>
          </div>
        </div>

        <!-- Service Info -->
        <div class="px-6 py-4 bg-gray-50 dark:bg-gray-900/50 border-t border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between text-sm">
            <div class="flex items-center space-x-6">
              <div>
                <span class="text-gray-500 dark:text-gray-400">Bouncer Mode:</span>
                <span class="ml-2 font-semibold text-gray-900 dark:text-white">{{ stats.bouncerMode || 'N/A' }}</span>
              </div>
              <div>
                <span class="text-gray-500 dark:text-gray-400">Last Update:</span>
                <span class="ml-2 font-medium text-gray-700 dark:text-gray-300">{{ formatDate(stats.lastUpdate) }}</span>
              </div>
            </div>
            <button
              @click="refreshAll"
              :disabled="isRefreshing"
              class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-gray-700 dark:text-gray-300 hover:text-gray-900 dark:hover:text-white bg-white dark:bg-gray-800 rounded-lg border border-gray-300 dark:border-gray-600 hover:border-gray-400 dark:hover:border-gray-500 transition-colors"
            >
              <ArrowPathIcon :class="['h-4 w-4 mr-2', isRefreshing && 'animate-spin']" />
              Refresh All
            </button>
          </div>
        </div>
      </div>

      <!-- Statistics Grid - with Trending -->
      <div>
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white uppercase tracking-wider mb-4">Security Metrics</h3>
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
          <!-- Active Bans -->
          <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Active Bans</p>
                  <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums">{{ stats.activeBans || 0 }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-red-100 dark:bg-red-900/30 rounded-lg">
                    <ExclamationTriangleIcon class="h-7 w-7 text-red-600 dark:text-red-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-gray-500 dark:text-gray-400 truncate">
                <span class="font-medium">{{ stats.ipsetSizeV4 + stats.ipsetSizeV6 }}</span> IPs blocked via ipset
              </p>
            </div>
            <div class="h-1 bg-gradient-to-r from-red-500 to-red-600"></div>
          </div>

          <!-- Collections -->
          <div
            @click="openCollectionsModal"
            class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md hover:scale-105 transition-all cursor-pointer">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Collections</p>
                  <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums">{{ stats.collectionsCount }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-blue-100 dark:bg-blue-900/30 rounded-lg">
                    <CubeIcon class="h-7 w-7 text-blue-600 dark:text-blue-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Active collections • Click to view</p>
            </div>
            <div class="h-1 bg-gradient-to-r from-blue-500 to-blue-600"></div>
          </div>

          <!-- Scenarios -->
          <div
            @click="openScenariosModal"
            class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md hover:scale-105 transition-all cursor-pointer">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Scenarios</p>
                  <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums">{{ stats.scenariosCount }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-purple-100 dark:bg-purple-900/30 rounded-lg">
                    <DocumentTextIcon class="h-7 w-7 text-purple-600 dark:text-purple-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Detection rules • Click to view</p>
            </div>
            <div class="h-1 bg-gradient-to-r from-purple-500 to-purple-600"></div>
          </div>

          <!-- Blocked IPs -->
          <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Blocked IPs</p>
                  <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums">{{ formatNumber(stats.ipsetSizeV4 + stats.ipsetSizeV6) }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-green-100 dark:bg-green-900/30 rounded-lg">
                    <ShieldCheckIcon class="h-7 w-7 text-green-600 dark:text-green-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-gray-500 dark:text-gray-400 truncate">IPv4 + IPv6 combined</p>
            </div>
            <div class="h-1 bg-gradient-to-r from-green-500 to-green-600"></div>
          </div>
        </div>
      </div>

      <!-- IPv4/IPv6 Blocklists - Separate Display -->
      <div>
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white uppercase tracking-wider mb-4">Blocklist Details</h3>
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <!-- IPv4 Blocklist -->
          <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border-2 border-blue-200 dark:border-blue-800 overflow-hidden">
            <div class="bg-gradient-to-r from-blue-50 to-blue-100 dark:from-blue-900/30 dark:to-blue-800/30 px-6 py-4 border-b border-blue-200 dark:border-blue-700">
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-3">
                  <div class="p-2 bg-blue-600 rounded-lg">
                    <svg class="h-6 w-6 text-white" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75L11.25 15 15 9.75m-3-7.036A11.959 11.959 0 013.598 6 11.99 11.99 0 003 9.749c0 5.592 3.824 10.29 9 11.623 5.176-1.332 9-6.03 9-11.622 0-1.31-.21-2.571-.598-3.751h-.152c-3.196 0-6.1-1.248-8.25-3.285z" />
                    </svg>
                  </div>
                  <div>
                    <h4 class="text-lg font-bold text-gray-900 dark:text-white">IPv4 Blocklist</h4>
                    <p class="text-sm text-gray-600 dark:text-gray-400">Internet Protocol version 4</p>
                  </div>
                </div>
              </div>
            </div>
            <div class="p-8">
              <div class="text-center">
                <p class="text-6xl font-extrabold text-blue-600 dark:text-blue-400">{{ formatNumber(stats.ipsetSizeV4) }}</p>
                <p class="mt-3 text-sm font-medium text-gray-600 dark:text-gray-400 uppercase tracking-wide">Blocked IPv4 Addresses</p>
                <div class="mt-6 pt-6 border-t border-gray-200 dark:border-gray-700">
                  <div class="flex items-center justify-center space-x-2 text-sm text-gray-500 dark:text-gray-400">
                    <span class="inline-flex items-center px-3 py-1 rounded-full bg-blue-100 dark:bg-blue-900/30 text-blue-800 dark:text-blue-300 font-medium">
                      {{ ((stats.ipsetSizeV4 / (stats.ipsetSizeV4 + stats.ipsetSizeV6)) * 100).toFixed(1) }}% of total
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- IPv6 Blocklist -->
          <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border-2 border-indigo-200 dark:border-indigo-800 overflow-hidden">
            <div class="bg-gradient-to-r from-indigo-50 to-indigo-100 dark:from-indigo-900/30 dark:to-indigo-800/30 px-6 py-4 border-b border-indigo-200 dark:border-indigo-700">
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-3">
                  <div class="p-2 bg-indigo-600 rounded-lg">
                    <svg class="h-6 w-6 text-white" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75L11.25 15 15 9.75m-3-7.036A11.959 11.959 0 013.598 6 11.99 11.99 0 003 9.749c0 5.592 3.824 10.29 9 11.623 5.176-1.332 9-6.03 9-11.622 0-1.31-.21-2.571-.598-3.751h-.152c-3.196 0-6.1-1.248-8.25-3.285z" />
                    </svg>
                  </div>
                  <div>
                    <h4 class="text-lg font-bold text-gray-900 dark:text-white">IPv6 Blocklist</h4>
                    <p class="text-sm text-gray-600 dark:text-gray-400">Internet Protocol version 6</p>
                  </div>
                </div>
              </div>
            </div>
            <div class="p-8">
              <div class="text-center">
                <p class="text-6xl font-extrabold text-indigo-600 dark:text-indigo-400">{{ formatNumber(stats.ipsetSizeV6) }}</p>
                <p class="mt-3 text-sm font-medium text-gray-600 dark:text-gray-400 uppercase tracking-wide">Blocked IPv6 Addresses</p>
                <div class="mt-6 pt-6 border-t border-gray-200 dark:border-gray-700">
                  <div class="flex items-center justify-center space-x-2 text-sm text-gray-500 dark:text-gray-400">
                    <span class="inline-flex items-center px-3 py-1 rounded-full bg-indigo-100 dark:bg-indigo-900/30 text-indigo-800 dark:text-indigo-300 font-medium">
                      {{ ((stats.ipsetSizeV6 / (stats.ipsetSizeV4 + stats.ipsetSizeV6)) * 100).toFixed(1) }}% of total
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Active Decisions Table -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="p-6 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Active Decisions</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Currently blocked IPs and security decisions</p>
            </div>
            <button
              @click="showAddBanModal = true"
              class="inline-flex items-center px-4 py-2 bg-red-600 hover:bg-red-700 text-white text-sm font-medium rounded-lg transition-colors"
            >
              <PlusIcon class="h-5 w-5 mr-2" />
              Manual Ban
            </button>
          </div>
        </div>

        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
            <thead class="bg-gray-50 dark:bg-gray-900/50">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">IP Address</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Type</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Scenario</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Origin</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Expires</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Actions</th>
              </tr>
            </thead>
            <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
              <tr v-if="decisions.length === 0">
                <td colspan="6" class="px-6 py-12 text-center">
                  <ShieldCheckIcon class="mx-auto h-12 w-12 text-gray-400" />
                  <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">No active decisions</p>
                  <p class="text-xs text-gray-400">All traffic is currently allowed</p>
                </td>
              </tr>
              <tr v-for="decision in decisions" :key="decision.id" class="hover:bg-gray-50 dark:hover:bg-gray-700/50">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="flex items-center">
                    <code class="text-sm font-mono text-gray-900 dark:text-white">{{ decision.ip_address }}</code>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span :class="getDecisionTypeClass(decision.decision_type)" class="px-2 py-1 text-xs font-medium rounded-full">
                    {{ decision.decision_type }}
                  </span>
                </td>
                <td class="px-6 py-4">
                  <div class="text-sm text-gray-900 dark:text-white">{{ decision.scenario || 'Manual Ban' }}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span :class="getOriginClass(decision.origin)" class="px-2 py-1 text-xs font-medium rounded-full">
                    {{ decision.origin }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                  {{ formatExpiry(decision.expires_at) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm">
                  <button
                    @click="confirmRemoveBan(decision)"
                    class="text-red-600 hover:text-red-900 dark:text-red-400 dark:hover:text-red-300"
                  >
                    <TrashIcon class="h-5 w-5" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div v-if="decisions.length > 0" class="px-6 py-4 bg-gray-50 dark:bg-gray-900/50 border-t border-gray-200 dark:border-gray-700">
          <button
            @click="refreshDecisions"
            :disabled="isRefreshing"
            class="inline-flex items-center px-3 py-1 text-sm text-gray-700 dark:text-gray-300 hover:text-gray-900 dark:hover:text-white"
          >
            <ArrowPathIcon :class="['h-4 w-4 mr-2', isRefreshing && 'animate-spin']" />
            Refresh
          </button>
        </div>
      </div>

      <!-- Security Alerts Table -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="p-6 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Recent Security Alerts</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Attack scenarios detected by CrowdSec</p>
            </div>
            <button
              @click="refreshAlerts"
              :disabled="isRefreshing"
              class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-gray-700 dark:text-gray-300 hover:text-gray-900 dark:hover:text-white bg-white dark:bg-gray-800 rounded-lg border border-gray-300 dark:border-gray-600 hover:border-gray-400 dark:hover:border-gray-500 transition-colors"
            >
              <ArrowPathIcon :class="['h-4 w-4 mr-2', isRefreshing && 'animate-spin']" />
              Refresh
            </button>
          </div>
        </div>

        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
            <thead class="bg-gray-50 dark:bg-gray-900/50">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  <button @click="sortAlertsBy('scenario')" class="group inline-flex items-center">
                    Scenario
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:visible group-focus:visible">
                      <ChevronDownIcon v-if="alertsSortColumn === 'scenario' && alertsSortOrder === 'desc'" class="h-4 w-4" />
                      <ChevronUpIcon v-else-if="alertsSortColumn === 'scenario' && alertsSortOrder === 'asc'" class="h-4 w-4" />
                      <ChevronUpDownIcon v-else class="h-4 w-4" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  <button @click="sortAlertsBy('ip_address')" class="group inline-flex items-center">
                    IP Address
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:visible group-focus:visible">
                      <ChevronDownIcon v-if="alertsSortColumn === 'ip_address' && alertsSortOrder === 'desc'" class="h-4 w-4" />
                      <ChevronUpIcon v-else-if="alertsSortColumn === 'ip_address' && alertsSortOrder === 'asc'" class="h-4 w-4" />
                      <ChevronUpDownIcon v-else class="h-4 w-4" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  <button @click="sortAlertsBy('events_count')" class="group inline-flex items-center">
                    Events
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:visible group-focus:visible">
                      <ChevronDownIcon v-if="alertsSortColumn === 'events_count' && alertsSortOrder === 'desc'" class="h-4 w-4" />
                      <ChevronUpIcon v-else-if="alertsSortColumn === 'events_count' && alertsSortOrder === 'asc'" class="h-4 w-4" />
                      <ChevronUpDownIcon v-else class="h-4 w-4" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  <button @click="sortAlertsBy('created_at')" class="group inline-flex items-center">
                    Time
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:visible group-focus:visible">
                      <ChevronDownIcon v-if="alertsSortColumn === 'created_at' && alertsSortOrder === 'desc'" class="h-4 w-4" />
                      <ChevronUpIcon v-else-if="alertsSortColumn === 'created_at' && alertsSortOrder === 'asc'" class="h-4 w-4" />
                      <ChevronUpDownIcon v-else class="h-4 w-4" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  <button @click="sortAlertsBy('simulated')" class="group inline-flex items-center">
                    Status
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:visible group-focus:visible">
                      <ChevronDownIcon v-if="alertsSortColumn === 'simulated' && alertsSortOrder === 'desc'" class="h-4 w-4" />
                      <ChevronUpIcon v-else-if="alertsSortColumn === 'simulated' && alertsSortOrder === 'asc'" class="h-4 w-4" />
                      <ChevronUpDownIcon v-else class="h-4 w-4" />
                    </span>
                  </button>
                </th>
              </tr>
            </thead>
            <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
              <tr v-if="sortedAlerts.length === 0">
                <td colspan="5" class="px-6 py-12 text-center">
                  <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-gray-400" />
                  <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">No recent alerts</p>
                  <p class="text-xs text-gray-400">System is secure</p>
                </td>
              </tr>
              <tr v-for="alert in sortedAlerts" :key="alert.id" class="hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors">
                <td class="px-6 py-4">
                  <div class="flex items-center space-x-3">
                    <div class="flex-shrink-0">
                      <div class="p-2 bg-yellow-100 dark:bg-yellow-900/30 rounded-lg">
                        <ExclamationTriangleIcon class="h-5 w-5 text-yellow-600 dark:text-yellow-400" />
                      </div>
                    </div>
                    <div>
                      <div class="text-sm font-medium text-gray-900 dark:text-white">{{ alert.scenario }}</div>
                    </div>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <code v-if="alert.ip_address" class="text-sm font-mono text-gray-900 dark:text-white bg-gray-100 dark:bg-gray-700 px-2 py-1 rounded">
                    {{ alert.ip_address }}
                  </code>
                  <span v-else class="text-sm text-gray-400">N/A</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 dark:bg-blue-900/30 text-blue-800 dark:text-blue-300">
                    {{ alert.events_count }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                  {{ formatDate(alert.created_at) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span v-if="alert.simulated" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 dark:bg-blue-900/30 text-blue-800 dark:text-blue-300">
                    Simulated
                  </span>
                  <span v-else class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-red-100 dark:bg-red-900/30 text-red-800 dark:text-red-300">
                    Active
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>

    <!-- Manual Ban Modal - Tailwind Plus Design -->
    <TransitionRoot :show="showAddBanModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showAddBanModal = false">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-gray-900/75 backdrop-blur-sm transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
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
              <DialogPanel class="relative transform overflow-hidden rounded-xl bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div class="absolute right-0 top-0 pr-4 pt-4">
                  <button
                    type="button"
                    @click="showAddBanModal = false"
                    class="rounded-md bg-white dark:bg-gray-800 text-gray-400 hover:text-gray-500 dark:hover:text-gray-300 focus:outline-none focus:ring-2 focus:ring-red-500 focus:ring-offset-2"
                  >
                    <span class="sr-only">Close</span>
                    <XMarkIcon class="h-6 w-6" aria-hidden="true" />
                  </button>
                </div>

                <div class="sm:flex sm:items-start">
                  <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-red-100 dark:bg-red-900/30 sm:mx-0 sm:h-10 sm:w-10">
                    <ShieldCheckIcon class="h-6 w-6 text-red-600 dark:text-red-400" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left flex-1">
                    <DialogTitle as="h3" class="text-xl font-semibold leading-6 text-gray-900 dark:text-white">
                      Manual IP Ban
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-gray-500 dark:text-gray-400">
                        Block an IP address manually with custom duration and reason.
                      </p>
                    </div>
                  </div>
                </div>

                <form @submit.prevent="addManualBan" class="mt-6 space-y-5">
                  <!-- IP Address Input -->
                  <div>
                    <label for="ip-address" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                      IP Address <span class="text-red-500">*</span>
                    </label>
                    <div class="mt-2">
                      <input
                        id="ip-address"
                        v-model="manualBan.ipAddress"
                        type="text"
                        required
                        placeholder="e.g., 192.168.1.100 or 2001:db8::1"
                        class="block w-full rounded-lg border-0 px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-700 shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 placeholder:text-gray-400 dark:placeholder:text-gray-500 focus:ring-2 focus:ring-inset focus:ring-red-600 dark:focus:ring-red-500 sm:text-sm sm:leading-6 transition-all"
                      />
                    </div>
                  </div>

                  <!-- Duration Selector -->
                  <div>
                    <label for="duration" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                      Ban Duration
                    </label>
                    <Menu as="div" class="relative mt-2">
                      <MenuButton class="relative w-full cursor-pointer rounded-lg bg-white dark:bg-gray-700 py-2.5 pl-4 pr-10 text-left text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:outline-none focus:ring-2 focus:ring-red-600 sm:text-sm sm:leading-6 hover:ring-gray-400 dark:hover:ring-gray-500 transition-all">
                        <span class="flex items-center">
                          <component :is="selectedDurationOption.icon" class="h-5 w-5 flex-shrink-0 text-gray-400 dark:text-gray-500" aria-hidden="true" />
                          <span class="ml-3 block truncate">{{ selectedDurationOption.label }}</span>
                        </span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 ml-3 flex items-center pr-3">
                          <ChevronDownIcon class="h-5 w-5 text-gray-400" aria-hidden="true" />
                        </span>
                      </MenuButton>

                      <transition
                        enter-active-class="transition ease-out duration-100"
                        enter-from-class="transform opacity-0 scale-95"
                        enter-to-class="transform opacity-100 scale-100"
                        leave-active-class="transition ease-in duration-75"
                        leave-from-class="transform opacity-100 scale-100"
                        leave-to-class="transform opacity-0 scale-95"
                      >
                        <MenuItems class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-lg bg-white dark:bg-gray-700 py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                          <MenuItem v-for="option in durationOptions" :key="option.value" v-slot="{ active }">
                            <button
                              @click="manualBan.duration = option.value"
                              type="button"
                              :class="[
                                active ? 'bg-red-600 text-white' : 'text-gray-900 dark:text-gray-100',
                                'relative cursor-pointer select-none py-2.5 pl-3 pr-9 w-full text-left transition-colors'
                              ]"
                            >
                              <div class="flex items-center">
                                <component :is="option.icon" :class="[active ? 'text-white' : 'text-gray-400 dark:text-gray-500', 'h-5 w-5 flex-shrink-0']" aria-hidden="true" />
                                <span :class="[manualBan.duration === option.value ? 'font-semibold' : 'font-normal', 'ml-3 block truncate']">
                                  {{ option.label }}
                                </span>
                              </div>

                              <span
                                v-if="manualBan.duration === option.value"
                                :class="[
                                  active ? 'text-white' : 'text-red-600',
                                  'absolute inset-y-0 right-0 flex items-center pr-4'
                                ]"
                              >
                                <CheckIcon class="h-5 w-5" aria-hidden="true" />
                              </span>
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>

                  <!-- Reason Textarea -->
                  <div>
                    <label for="reason" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                      Reason (Optional)
                    </label>
                    <div class="mt-2">
                      <textarea
                        id="reason"
                        v-model="manualBan.reason"
                        rows="3"
                        placeholder="e.g., Malicious activity detected, policy violation..."
                        class="block w-full rounded-lg border-0 px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-700 shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 placeholder:text-gray-400 dark:placeholder:text-gray-500 focus:ring-2 focus:ring-inset focus:ring-red-600 dark:focus:ring-red-500 sm:text-sm sm:leading-6 transition-all"
                      ></textarea>
                    </div>
                  </div>

                  <!-- Action Buttons -->
                  <div class="mt-6 flex flex-col-reverse sm:flex-row sm:justify-end gap-3">
                    <button
                      type="button"
                      @click="showAddBanModal = false"
                      class="inline-flex w-full justify-center rounded-lg bg-white dark:bg-gray-700 px-4 py-2.5 text-sm font-semibold text-gray-900 dark:text-gray-100 shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:w-auto transition-all"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      :disabled="isSubmitting"
                      class="inline-flex w-full justify-center rounded-lg bg-red-600 px-4 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-red-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-600 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed transition-all"
                    >
                      <span v-if="!isSubmitting" class="flex items-center">
                        <ShieldCheckIcon class="h-5 w-5 mr-2" />
                        Add Ban
                      </span>
                      <span v-else class="flex items-center">
                        <svg class="animate-spin h-5 w-5 mr-2" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                        </svg>
                        Adding...
                      </span>
                    </button>
                  </div>
                </form>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Confirm Remove Modal - Tailwind Plus Design -->
    <TransitionRoot :show="showRemoveModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showRemoveModal = false">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-gray-900/75 backdrop-blur-sm transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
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
              <DialogPanel class="relative transform overflow-hidden rounded-xl bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div class="sm:flex sm:items-start">
                  <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-red-100 dark:bg-red-900/30 sm:mx-0 sm:h-10 sm:w-10">
                    <ExclamationTriangleIcon class="h-6 w-6 text-red-600 dark:text-red-400" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left">
                    <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                      Remove IP Ban
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-gray-500 dark:text-gray-400">
                        Are you sure you want to remove the ban for
                        <code class="mx-1 px-2 py-0.5 bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white rounded font-mono text-xs">{{ selectedDecision?.ip_address }}</code>?
                        This action will immediately allow traffic from this IP address.
                      </p>
                    </div>
                  </div>
                </div>

                <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse gap-3">
                  <button
                    type="button"
                    @click="removeBan"
                    :disabled="isSubmitting"
                    class="inline-flex w-full justify-center rounded-lg bg-red-600 px-4 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-red-500 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed transition-all"
                  >
                    <span v-if="!isSubmitting">Remove Ban</span>
                    <span v-else class="flex items-center">
                      <svg class="animate-spin h-4 w-4 mr-2" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      Removing...
                    </span>
                  </button>
                  <button
                    type="button"
                    @click="showRemoveModal = false"
                    class="inline-flex w-full justify-center rounded-lg bg-white dark:bg-gray-700 px-4 py-2.5 text-sm font-semibold text-gray-900 dark:text-gray-100 shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:w-auto transition-all"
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

    <!-- Collections Modal -->
    <TransitionRoot appear :show="showCollectionsModal" as="template">
      <Dialog as="div" @close="closeCollectionsModal" class="relative z-50">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-gray-500/75 dark:bg-gray-900/75 backdrop-blur-sm transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-50 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4 text-center sm:p-0">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="relative transform overflow-hidden rounded-2xl bg-white dark:bg-gray-800 text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-4xl">
                <!-- Header -->
                <div class="bg-gradient-to-r from-blue-600 to-indigo-600 px-6 py-5">
                  <div class="flex items-center justify-between">
                    <div class="flex items-center space-x-3">
                      <div class="p-2 bg-white/10 backdrop-blur-sm rounded-lg">
                        <CubeIcon class="h-6 w-6 text-white" />
                      </div>
                      <div>
                        <DialogTitle as="h3" class="text-xl font-bold text-white">
                          CrowdSec Collections
                        </DialogTitle>
                        <p class="text-sm text-blue-100 mt-0.5">{{ stats.collectionsCount }} active collections</p>
                      </div>
                    </div>
                    <button
                      @click="closeCollectionsModal"
                      class="text-white/80 hover:text-white transition-colors p-2 hover:bg-white/10 rounded-lg"
                    >
                      <XMarkIcon class="h-6 w-6" />
                    </button>
                  </div>
                </div>

                <!-- Content -->
                <div class="px-6 py-6 max-h-[600px] overflow-y-auto">
                  <div v-if="stats.collectionsList && stats.collectionsList.length > 0" class="space-y-3">
                    <div
                      v-for="(collection, index) in stats.collectionsList"
                      :key="index"
                      class="bg-gray-50 dark:bg-gray-700/50 rounded-xl p-4 border border-gray-200 dark:border-gray-600 hover:shadow-md transition-shadow"
                    >
                      <div class="flex items-start justify-between">
                        <div class="flex-1">
                          <div class="flex items-center space-x-3">
                            <span class="inline-flex items-center px-2.5 py-0.5 rounded-lg text-xs font-semibold bg-blue-100 dark:bg-blue-900/30 text-blue-800 dark:text-blue-200">
                              {{ collection.status }}
                            </span>
                            <span class="text-xs font-medium text-gray-500 dark:text-gray-400">
                              v{{ collection.version }}
                            </span>
                          </div>
                          <h4 class="text-base font-semibold text-gray-900 dark:text-white mt-2">
                            {{ collection.name }}
                          </h4>
                          <p class="text-sm text-gray-600 dark:text-gray-300 mt-1">
                            {{ collection.description }}
                          </p>
                        </div>
                      </div>
                    </div>
                  </div>
                  <div v-else class="text-center py-12">
                    <CubeIcon class="h-12 w-12 text-gray-400 dark:text-gray-500 mx-auto mb-3" />
                    <p class="text-gray-500 dark:text-gray-400">No collections installed</p>
                  </div>
                </div>

                <!-- Footer -->
                <div class="bg-gray-50 dark:bg-gray-900/50 px-6 py-4 border-t border-gray-200 dark:border-gray-700">
                  <div class="flex justify-end">
                    <button
                      @click="closeCollectionsModal"
                      class="inline-flex items-center px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-800 hover:bg-gray-50 dark:hover:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-lg transition-colors"
                    >
                      Close
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Scenarios Modal -->
    <TransitionRoot appear :show="showScenariosModal" as="template">
      <Dialog as="div" @close="closeScenariosModal" class="relative z-50">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-gray-500/75 dark:bg-gray-900/75 backdrop-blur-sm transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-50 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4 text-center sm:p-0">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="relative transform overflow-hidden rounded-2xl bg-white dark:bg-gray-800 text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-4xl">
                <!-- Header -->
                <div class="bg-gradient-to-r from-purple-600 to-purple-700 px-6 py-5">
                  <div class="flex items-center justify-between">
                    <div class="flex items-center space-x-3">
                      <div class="p-2 bg-white/10 backdrop-blur-sm rounded-lg">
                        <DocumentTextIcon class="h-6 w-6 text-white" />
                      </div>
                      <div>
                        <DialogTitle as="h3" class="text-xl font-bold text-white">
                          CrowdSec Scenarios
                        </DialogTitle>
                        <p class="text-sm text-purple-100 mt-0.5">{{ stats.scenariosCount }} active detection rules</p>
                      </div>
                    </div>
                    <button
                      @click="closeScenariosModal"
                      class="text-white/80 hover:text-white transition-colors p-2 hover:bg-white/10 rounded-lg"
                    >
                      <XMarkIcon class="h-6 w-6" />
                    </button>
                  </div>
                </div>

                <!-- Content -->
                <div class="px-6 py-6 max-h-[600px] overflow-y-auto">
                  <div v-if="stats.scenariosList && stats.scenariosList.length > 0" class="space-y-3">
                    <div
                      v-for="(scenario, index) in stats.scenariosList"
                      :key="index"
                      class="bg-gray-50 dark:bg-gray-700/50 rounded-xl p-4 border border-gray-200 dark:border-gray-600 hover:shadow-md transition-shadow"
                    >
                      <div class="flex items-start justify-between">
                        <div class="flex-1">
                          <div class="flex items-center space-x-3">
                            <span class="inline-flex items-center px-2.5 py-0.5 rounded-lg text-xs font-semibold bg-purple-100 dark:bg-purple-900/30 text-purple-800 dark:text-purple-200">
                              {{ scenario.status }}
                            </span>
                            <span class="text-xs font-medium text-gray-500 dark:text-gray-400">
                              v{{ scenario.version }}
                            </span>
                          </div>
                          <h4 class="text-base font-semibold text-gray-900 dark:text-white mt-2">
                            {{ scenario.name }}
                          </h4>
                          <p class="text-sm text-gray-600 dark:text-gray-300 mt-1">
                            {{ scenario.description }}
                          </p>
                        </div>
                      </div>
                    </div>
                  </div>
                  <div v-else class="text-center py-12">
                    <DocumentTextIcon class="h-12 w-12 text-gray-400 dark:text-gray-500 mx-auto mb-3" />
                    <p class="text-gray-500 dark:text-gray-400">No scenarios installed</p>
                  </div>
                </div>

                <!-- Footer -->
                <div class="bg-gray-50 dark:bg-gray-900/50 px-6 py-4 border-t border-gray-200 dark:border-gray-700">
                  <div class="flex justify-end">
                    <button
                      @click="closeScenariosModal"
                      class="inline-flex items-center px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-800 hover:bg-gray-50 dark:hover:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-lg transition-colors"
                    >
                      Close
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import {
  ShieldCheckIcon,
  ExclamationTriangleIcon,
  CubeIcon,
  DocumentTextIcon,
  PlusIcon,
  TrashIcon,
  ArrowPathIcon,
  XMarkIcon,
  PlayIcon,
  StopIcon,
  ClockIcon,
  CheckIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon
} from '@heroicons/vue/24/outline'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import { useToast } from '@/composables/useToast'
import { apiRequest } from '@/config/api.js'

const props = defineProps<{
  serverId: string
}>()

const { showToast } = useToast()

const isLoading = ref(true)
const isRefreshing = ref(false)
const isSubmitting = ref(false)
const isServiceControlling = ref(false)
const isDeploying = ref(false)
const showAddBanModal = ref(false)
const showRemoveModal = ref(false)
const selectedDecision = ref(null)

const stats = ref({
  activeBans: 0,
  totalDecisions: 0,
  collectionsCount: 0,
  scenariosCount: 0,
  ipsetSizeV4: 0,
  ipsetSizeV6: 0,
  bouncerMode: '',
  serviceRunning: false,
  lastUpdate: null,
  collectionsList: [],
  scenariosList: []
})

const decisions = ref([])
const alerts = ref([])

// Modal state
const showCollectionsModal = ref(false)
const showScenariosModal = ref(false)

// Sorting state for alerts table
const alertsSortColumn = ref<string | null>(null)
const alertsSortOrder = ref<'asc' | 'desc' | null>(null)

const manualBan = ref({
  ipAddress: '',
  duration: '24h',
  reason: ''
})

// Duration options for ban selection
const durationOptions = [
  { value: '1h', label: '1 Hour', icon: ClockIcon },
  { value: '4h', label: '4 Hours', icon: ClockIcon },
  { value: '24h', label: '24 Hours', icon: ClockIcon },
  { value: '168h', label: '7 Days', icon: ClockIcon },
  { value: '720h', label: '30 Days', icon: ClockIcon },
  { value: '0', label: 'Permanent', icon: ShieldCheckIcon }
]

const selectedDurationOption = computed(() => {
  return durationOptions.find(opt => opt.value === manualBan.value.duration) || durationOptions[2]
})

// Check if CrowdSec is installed
const isCrowdSecInstalled = computed(() => {
  // CrowdSec is considered not installed if service is not running and bouncer mode is N/A
  return stats.value.serviceRunning || (stats.value.bouncerMode && stats.value.bouncerMode !== 'N/A')
})

// Load CrowdSec statistics
const loadStats = async () => {
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/statistics`, {
      method: 'GET'
    })

    if (data.success && data.statistics) {
      stats.value = {
        activeBans: data.statistics.active_bans || 0,
        totalDecisions: data.statistics.total_decisions || 0,
        collectionsCount: data.statistics.collections_count || 0,
        scenariosCount: data.statistics.scenarios_count || 0,
        ipsetSizeV4: data.statistics.ipset_size_v4 || 0,
        ipsetSizeV6: data.statistics.ipset_size_v6 || 0,
        bouncerMode: data.statistics.bouncer_mode || 'N/A',
        serviceRunning: data.statistics.service_running || false,
        lastUpdate: data.statistics.last_update || new Date().toISOString(),
        collectionsList: data.statistics.collections_list || [],
        scenariosList: data.statistics.scenarios_list || []
      }
    }
  } catch (error) {
    console.error('Failed to load CrowdSec stats:', error)
  }
}

// Modal functions
const openCollectionsModal = () => {
  showCollectionsModal.value = true
}

const closeCollectionsModal = () => {
  showCollectionsModal.value = false
}

const openScenariosModal = () => {
  showScenariosModal.value = true
}

const closeScenariosModal = () => {
  showScenariosModal.value = false
}

// Load active decisions
const loadDecisions = async () => {
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/decisions`, {
      method: 'GET'
    })

    if (data.success && data.decisions) {
      decisions.value = data.decisions
    }
  } catch (error) {
    console.error('Failed to load decisions:', error)
    decisions.value = []
  }
}

// Load security alerts
const loadAlerts = async () => {
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/alerts?limit=10`, {
      method: 'GET'
    })

    if (data.success && data.alerts) {
      alerts.value = data.alerts
    }
  } catch (error) {
    console.error('Failed to load alerts:', error)
    alerts.value = []
  }
}

// Refresh all data
const refreshAll = async () => {
  isRefreshing.value = true
  try {
    await Promise.all([loadStats(), loadDecisions(), loadAlerts()])
    showToast('Refreshed', 'All CrowdSec data updated', 'success')
  } catch (error) {
    showToast('Refresh Failed', 'Could not refresh data', 'error')
  } finally {
    isRefreshing.value = false
  }
}

const refreshDecisions = async () => {
  isRefreshing.value = true
  try {
    await Promise.all([loadStats(), loadDecisions()])
    showToast('Refreshed', 'CrowdSec decisions updated', 'success')
  } catch (error) {
    showToast('Refresh Failed', 'Could not refresh decisions', 'error')
  } finally {
    isRefreshing.value = false
  }
}

const refreshAlerts = async () => {
  isRefreshing.value = true
  try {
    await loadAlerts()
    showToast('Refreshed', 'Security alerts updated', 'success')
  } catch (error) {
    showToast('Refresh Failed', 'Could not refresh alerts', 'error')
  } finally {
    isRefreshing.value = false
  }
}

// Add manual ban
const addManualBan = async () => {
  isSubmitting.value = true
  const targetIP = manualBan.value.ipAddress

  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/block`, {
      method: 'POST',
      body: JSON.stringify({
        ip_address: targetIP,
        duration: manualBan.value.duration,
        reason: manualBan.value.reason,
        decision_type: 'ban'
      })
    })

    if (data.success) {
      // Close modal and reset form
      showAddBanModal.value = false
      manualBan.value = { ipAddress: '', duration: '24h', reason: '' }

      // Show info toast - request sent
      showToast('Ban Request Sent', `Applying ban for IP ${targetIP}...`, 'info')

      // Refresh decisions list
      await refreshDecisions()

      // Wait 2 seconds for agent to process, then verify
      setTimeout(async () => {
        await refreshDecisions()

        // Check if the ban appears in the decisions list
        const banFound = decisions.value.some(d =>
          d.ip_address === targetIP || d.ip_address === `${targetIP}/32`
        )

        if (banFound) {
          showToast('Ban Applied', `IP ${targetIP} has been successfully banned`, 'success')
        } else {
          showToast('Ban Verification Failed', `Could not verify ban for IP ${targetIP}`, 'error')
        }
      }, 2000)
    } else {
      throw new Error(data.message || 'Failed to add ban')
    }
  } catch (error) {
    console.error('Failed to add ban:', error)
    showToast('Ban Failed', error.message || 'Could not add ban', 'error')
  } finally {
    isSubmitting.value = false
  }
}

// Confirm remove ban
const confirmRemoveBan = (decision) => {
  selectedDecision.value = decision
  showRemoveModal.value = true
}

// Remove ban
const removeBan = async () => {
  if (!selectedDecision.value) return

  isSubmitting.value = true
  const targetIP = selectedDecision.value.ip_address

  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/unblock`, {
      method: 'POST',
      body: JSON.stringify({
        ip_address: targetIP
      })
    })

    if (data.success) {
      // Close modal and reset
      showRemoveModal.value = false
      selectedDecision.value = null

      // Show info toast - request sent
      showToast('Unban Request Sent', `Removing ban for IP ${targetIP}...`, 'info')

      // Refresh decisions list
      await refreshDecisions()

      // Wait 2 seconds for agent to process, then verify
      setTimeout(async () => {
        await refreshDecisions()

        // Check if the ban is still in the decisions list
        const banStillExists = decisions.value.some(d =>
          d.ip_address === targetIP || d.ip_address === `${targetIP}/32`
        )

        if (!banStillExists) {
          showToast('Ban Removed', `IP ${targetIP} has been successfully unbanned`, 'success')
        } else {
          showToast('Unban Verification Failed', `Could not verify unban for IP ${targetIP}`, 'error')
        }
      }, 2000)
    } else {
      throw new Error(data.message || 'Failed to remove ban')
    }
  } catch (error) {
    console.error('Failed to remove ban:', error)
    showToast('Remove Failed', error.message || 'Could not remove ban', 'error')
  } finally {
    isSubmitting.value = false
  }
}

// Helper functions
const formatNumber = (num) => {
  if (num >= 1000000) {
    return (num / 1000000).toFixed(1) + 'M'
  } else if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'K'
  }
  return num.toString()
}

const getDecisionTypeClass = (type) => {
  const classes = {
    ban: 'bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-300',
    captcha: 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900/30 dark:text-yellow-300',
    throttle: 'bg-orange-100 text-orange-800 dark:bg-orange-900/30 dark:text-orange-300'
  }
  return classes[type] || 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-300'
}

const getOriginClass = (origin) => {
  const classes = {
    crowdsec: 'bg-blue-100 text-blue-800 dark:bg-blue-900/30 dark:text-blue-300',
    manual: 'bg-purple-100 text-purple-800 dark:bg-purple-900/30 dark:text-purple-300',
    capi: 'bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-300',
    list: 'bg-indigo-100 text-indigo-800 dark:bg-indigo-900/30 dark:text-indigo-300'
  }
  return classes[origin] || 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-300'
}

const formatExpiry = (expiresAt) => {
  if (!expiresAt) return 'Permanent'

  const date = new Date(expiresAt)
  const now = new Date()
  const diff = date - now

  if (diff < 0) return 'Expired'

  const hours = Math.floor(diff / (1000 * 60 * 60))
  const days = Math.floor(hours / 24)

  if (days > 0) return `${days}d ${hours % 24}h`
  if (hours > 0) return `${hours}h`
  return '<1h'
}

const formatDate = (dateString) => {
  const date = new Date(dateString)
  const now = new Date()
  const diff = now - date

  const seconds = Math.floor(diff / 1000)
  const minutes = Math.floor(seconds / 60)
  const hours = Math.floor(minutes / 60)
  const days = Math.floor(hours / 24)

  if (days > 0) return `${days}d ago`
  if (hours > 0) return `${hours}h ago`
  if (minutes > 0) return `${minutes}m ago`
  return 'Just now'
}

// Sort alerts by column (3-state: asc → desc → none)
const sortAlertsBy = (column: string) => {
  if (alertsSortColumn.value === column) {
    // Same column clicked: cycle through states
    if (alertsSortOrder.value === 'asc') {
      alertsSortOrder.value = 'desc'
    } else if (alertsSortOrder.value === 'desc') {
      // Third click: clear sorting
      alertsSortColumn.value = null
      alertsSortOrder.value = null
    }
  } else {
    // Different column clicked: start with ascending
    alertsSortColumn.value = column
    alertsSortOrder.value = 'asc'
  }
}

// Sorted alerts computed property
const sortedAlerts = computed(() => {
  if (!alertsSortColumn.value || !alertsSortOrder.value) {
    return alerts.value
  }

  const sorted = [...alerts.value].sort((a, b) => {
    const column = alertsSortColumn.value
    let aValue = a[column]
    let bValue = b[column]

    // Handle null/undefined values
    if (aValue === null || aValue === undefined) aValue = ''
    if (bValue === null || bValue === undefined) bValue = ''

    // Special handling for different column types
    if (column === 'created_at') {
      aValue = new Date(aValue).getTime()
      bValue = new Date(bValue).getTime()
    } else if (column === 'events_count') {
      aValue = parseInt(aValue) || 0
      bValue = parseInt(bValue) || 0
    } else if (column === 'simulated') {
      // Sort booleans: false (Active) before true (Simulated)
      aValue = a.simulated ? 1 : 0
      bValue = b.simulated ? 1 : 0
    } else {
      // String comparison for scenario and ip_address
      aValue = String(aValue).toLowerCase()
      bValue = String(bValue).toLowerCase()
    }

    if (aValue < bValue) return alertsSortOrder.value === 'asc' ? -1 : 1
    if (aValue > bValue) return alertsSortOrder.value === 'asc' ? 1 : -1
    return 0
  })

  return sorted
})

// Poll for status change after service control command
const pollForStatusChange = async (expectedRunning, maxWaitMs) => {
  const startTime = Date.now()
  const pollInterval = 500 // Check every 500ms

  while (Date.now() - startTime < maxWaitMs) {
    await loadStats()

    if (stats.value.serviceRunning === expectedRunning) {
      console.log(`Status change confirmed: serviceRunning = ${expectedRunning}`)
      return true
    }

    // Wait before next poll
    await new Promise(resolve => setTimeout(resolve, pollInterval))
  }

  console.warn(`Status change not detected after ${maxWaitMs}ms, current status: ${stats.value.serviceRunning}`)
  return false
}

// Service Control Functions
const serviceStart = async () => {
  isServiceControlling.value = true
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/service/start`, {
      method: 'POST'
    })
    if (data.success) {
      showToast('Service Started', 'CrowdSec service has been started', 'success')
      // Poll for status change (wait for agent to report new metrics)
      await pollForStatusChange(true, 10000) // Wait up to 10 seconds for status to become "running"
    } else {
      throw new Error(data.message || 'Failed to start service')
    }
  } catch (error) {
    console.error('Failed to start CrowdSec service:', error)
    showToast('Start Failed', error.message || 'Could not start CrowdSec service', 'error')
  } finally {
    isServiceControlling.value = false
  }
}

const serviceStop = async () => {
  isServiceControlling.value = true
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/service/stop`, {
      method: 'POST'
    })
    if (data.success) {
      showToast('Service Stopped', 'CrowdSec service has been stopped', 'success')
      // Poll for status change (wait for agent to report new metrics)
      await pollForStatusChange(false, 10000) // Wait up to 10 seconds for status to become "not running"
    } else {
      throw new Error(data.message || 'Failed to stop service')
    }
  } catch (error) {
    console.error('Failed to stop CrowdSec service:', error)
    showToast('Stop Failed', error.message || 'Could not stop CrowdSec service', 'error')
  } finally {
    isServiceControlling.value = false
  }
}

const serviceRestart = async () => {
  isServiceControlling.value = true
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/service/restart`, {
      method: 'POST'
    })
    if (data.success) {
      showToast('Service Restarted', 'CrowdSec service has been restarted', 'success')
      // Poll for status change (wait for agent to report new metrics)
      await pollForStatusChange(true, 10000) // Wait up to 10 seconds for status to become "running"
    } else {
      throw new Error(data.message || 'Failed to restart service')
    }
  } catch (error) {
    console.error('Failed to restart CrowdSec service:', error)
    showToast('Restart Failed', error.message || 'Could not restart CrowdSec service', 'error')
  } finally {
    isServiceControlling.value = false
  }
}

// Deploy CrowdSec (install and configure)
const deployCrowdSec = async () => {
  isDeploying.value = true
  try {
    showToast('Deployment Started', 'Installing CrowdSec on agent...', 'info')

    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/deploy`, {
      method: 'POST',
      body: JSON.stringify({
        configure_ipset: true,
        start_service: true
      })
    })

    if (data.success) {
      showToast('Deployment Successful', 'CrowdSec installed and configured with ipset mode', 'success')
      // Wait 3 seconds for agent to finish installation, then refresh
      setTimeout(async () => {
        await loadStats()
        // Check if service is now running
        if (stats.value.serviceRunning && stats.value.bouncerMode === 'ipset') {
          showToast('Service Active', 'CrowdSec is now running with ipset bouncer', 'success')
        } else {
          showToast('Verification Needed', 'Installation completed, please verify service status', 'warning')
        }
      }, 3000)
    } else {
      throw new Error(data.message || 'Failed to deploy CrowdSec')
    }
  } catch (error) {
    console.error('Failed to deploy CrowdSec:', error)
    showToast('Deployment Failed', error.message || 'Could not deploy CrowdSec', 'error')
  } finally {
    isDeploying.value = false
  }
}

// Initialize
onMounted(async () => {
  isLoading.value = true
  try {
    await Promise.all([loadStats(), loadDecisions(), loadAlerts()])
  } catch (error) {
    console.error('Failed to load CrowdSec data:', error)
    showToast('Load Failed', 'Could not load CrowdSec configuration', 'error')
  } finally {
    isLoading.value = false
  }
})
</script>

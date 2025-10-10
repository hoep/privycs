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
            <div class="p-6 h-[140px] flex items-center">
              <div class="flex items-center justify-between w-full">
                <div class="flex-1">
                  <p class="text-sm font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wide">Active Bans</p>
                  <p class="mt-2 text-4xl font-bold text-gray-900 dark:text-white">{{ stats.activeBans }}</p>
                  <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">{{ stats.totalDecisions }} total decisions</p>
                </div>
                <div class="flex-shrink-0">
                  <div class="p-3 bg-red-100 dark:bg-red-900/30 rounded-xl">
                    <ExclamationTriangleIcon class="h-8 w-8 text-red-600 dark:text-red-400" />
                  </div>
                </div>
              </div>
            </div>
            <div class="h-1 bg-gradient-to-r from-red-500 to-red-600"></div>
          </div>

          <!-- Collections -->
          <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
            <div class="p-6 h-[140px] flex items-center">
              <div class="flex items-center justify-between w-full">
                <div class="flex-1">
                  <p class="text-sm font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wide">Collections</p>
                  <p class="mt-2 text-4xl font-bold text-gray-900 dark:text-white">{{ stats.collectionsCount }}</p>
                  <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">Active collections</p>
                </div>
                <div class="flex-shrink-0">
                  <div class="p-3 bg-blue-100 dark:bg-blue-900/30 rounded-xl">
                    <CubeIcon class="h-8 w-8 text-blue-600 dark:text-blue-400" />
                  </div>
                </div>
              </div>
            </div>
            <div class="h-1 bg-gradient-to-r from-blue-500 to-blue-600"></div>
          </div>

          <!-- Scenarios -->
          <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
            <div class="p-6 h-[140px] flex items-center">
              <div class="flex items-center justify-between w-full">
                <div class="flex-1">
                  <p class="text-sm font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wide">Scenarios</p>
                  <p class="mt-2 text-4xl font-bold text-gray-900 dark:text-white">{{ stats.scenariosCount }}</p>
                  <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">Detection rules</p>
                </div>
                <div class="flex-shrink-0">
                  <div class="p-3 bg-purple-100 dark:bg-purple-900/30 rounded-xl">
                    <DocumentTextIcon class="h-8 w-8 text-purple-600 dark:text-purple-400" />
                  </div>
                </div>
              </div>
            </div>
            <div class="h-1 bg-gradient-to-r from-purple-500 to-purple-600"></div>
          </div>

          <!-- Total Blocklist Size -->
          <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
            <div class="p-6 h-[140px] flex items-center">
              <div class="flex items-center justify-between w-full">
                <div class="flex-1">
                  <p class="text-sm font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wide">Total Blocked</p>
                  <p class="mt-2 text-4xl font-bold text-gray-900 dark:text-white">{{ formatNumber(stats.ipsetSizeV4 + stats.ipsetSizeV6) }}</p>
                  <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">IPv4 + IPv6 combined</p>
                </div>
                <div class="flex-shrink-0">
                  <div class="p-3 bg-green-100 dark:bg-green-900/30 rounded-xl">
                    <ShieldCheckIcon class="h-8 w-8 text-green-600 dark:text-green-400" />
                  </div>
                </div>
              </div>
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

      <!-- Security Alerts Timeline -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="p-6 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Recent Security Alerts</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Attack scenarios detected by CrowdSec</p>
            </div>
          </div>
        </div>

        <div class="p-6">
          <div v-if="alerts.length === 0" class="text-center py-12">
            <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-gray-400" />
            <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">No recent alerts</p>
            <p class="text-xs text-gray-400">System is secure</p>
          </div>

          <div v-else class="space-y-4">
            <div
              v-for="alert in alerts"
              :key="alert.id"
              class="flex items-start space-x-4 p-4 border border-gray-200 dark:border-gray-700 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-700/50"
            >
              <div class="flex-shrink-0">
                <div class="p-2 bg-yellow-100 dark:bg-yellow-900/30 rounded-lg">
                  <ExclamationTriangleIcon class="h-6 w-6 text-yellow-600 dark:text-yellow-400" />
                </div>
              </div>
              <div class="flex-1 min-w-0">
                <div class="flex items-center justify-between">
                  <p class="text-sm font-medium text-gray-900 dark:text-white">{{ alert.scenario }}</p>
                  <p class="text-xs text-gray-500 dark:text-gray-400">{{ formatDate(alert.created_at) }}</p>
                </div>
                <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{{ alert.message }}</p>
                <div class="mt-2 flex items-center space-x-4 text-xs text-gray-500 dark:text-gray-400">
                  <span v-if="alert.ip_address">IP: <code class="text-gray-900 dark:text-white">{{ alert.ip_address }}</code></span>
                  <span>Events: {{ alert.events_count }}</span>
                  <span v-if="alert.simulated" class="px-2 py-1 bg-blue-100 dark:bg-blue-900/30 text-blue-800 dark:text-blue-300 rounded">Simulated</span>
                </div>
              </div>
            </div>
          </div>

          <div v-if="alerts.length > 0" class="mt-4 text-center">
            <button
              @click="refreshAlerts"
              :disabled="isRefreshing"
              class="inline-flex items-center px-3 py-1 text-sm text-gray-700 dark:text-gray-300 hover:text-gray-900 dark:hover:text-white"
            >
              <ArrowPathIcon :class="['h-4 w-4 mr-2', isRefreshing && 'animate-spin']" />
              Refresh Alerts
            </button>
          </div>
        </div>
      </div>
    </template>

    <!-- Manual Ban Modal -->
    <div
      v-if="showAddBanModal"
      class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity z-50 flex items-center justify-center"
      @click="showAddBanModal = false"
    >
      <div class="bg-white dark:bg-gray-800 rounded-lg shadow-xl max-w-md w-full mx-4" @click.stop>
        <div class="p-6">
          <div class="flex items-center justify-between mb-4">
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Manual Ban</h3>
            <button @click="showAddBanModal = false" class="text-gray-400 hover:text-gray-500">
              <XMarkIcon class="h-6 w-6" />
            </button>
          </div>

          <form @submit.prevent="addManualBan" class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">IP Address</label>
              <input
                v-model="manualBan.ipAddress"
                type="text"
                placeholder="192.168.1.100"
                required
                class="w-full px-4 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-red-500 focus:border-transparent"
              />
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">Duration</label>
              <select
                v-model="manualBan.duration"
                class="w-full px-4 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-red-500 focus:border-transparent"
              >
                <option value="1h">1 Hour</option>
                <option value="4h">4 Hours</option>
                <option value="24h">24 Hours</option>
                <option value="168h">7 Days</option>
                <option value="720h">30 Days</option>
                <option value="0">Permanent</option>
              </select>
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">Reason</label>
              <textarea
                v-model="manualBan.reason"
                rows="3"
                placeholder="Reason for manual ban..."
                class="w-full px-4 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-red-500 focus:border-transparent"
              ></textarea>
            </div>

            <div class="flex space-x-3 pt-4">
              <button
                type="button"
                @click="showAddBanModal = false"
                class="flex-1 px-4 py-2 border border-gray-300 dark:border-gray-600 text-gray-700 dark:text-gray-300 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-700"
              >
                Cancel
              </button>
              <button
                type="submit"
                :disabled="isSubmitting"
                class="flex-1 px-4 py-2 bg-red-600 hover:bg-red-700 text-white rounded-lg disabled:opacity-50"
              >
                {{ isSubmitting ? 'Adding...' : 'Add Ban' }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>

    <!-- Confirm Remove Modal -->
    <div
      v-if="showRemoveModal"
      class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity z-50 flex items-center justify-center"
      @click="showRemoveModal = false"
    >
      <div class="bg-white dark:bg-gray-800 rounded-lg shadow-xl max-w-md w-full mx-4" @click.stop>
        <div class="p-6">
          <div class="flex items-center justify-between mb-4">
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Remove Ban</h3>
            <button @click="showRemoveModal = false" class="text-gray-400 hover:text-gray-500">
              <XMarkIcon class="h-6 w-6" />
            </button>
          </div>

          <p class="text-sm text-gray-600 dark:text-gray-400 mb-4">
            Are you sure you want to remove the ban for <code class="px-2 py-1 bg-gray-100 dark:bg-gray-700 rounded">{{ selectedDecision?.ip_address }}</code>?
          </p>

          <div class="flex space-x-3">
            <button
              @click="showRemoveModal = false"
              class="flex-1 px-4 py-2 border border-gray-300 dark:border-gray-600 text-gray-700 dark:text-gray-300 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-700"
            >
              Cancel
            </button>
            <button
              @click="removeBan"
              :disabled="isSubmitting"
              class="flex-1 px-4 py-2 bg-red-600 hover:bg-red-700 text-white rounded-lg disabled:opacity-50"
            >
              {{ isSubmitting ? 'Removing...' : 'Remove' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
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
  StopIcon
} from '@heroicons/vue/24/outline'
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
  lastUpdate: null
})

const decisions = ref([])
const alerts = ref([])

const manualBan = ref({
  ipAddress: '',
  duration: '24h',
  reason: ''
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
        lastUpdate: data.statistics.last_update || new Date().toISOString()
      }
    }
  } catch (error) {
    console.error('Failed to load CrowdSec stats:', error)
  }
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
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/block`, {
      method: 'POST',
      body: JSON.stringify({
        ip_address: manualBan.value.ipAddress,
        duration: manualBan.value.duration,
        reason: manualBan.value.reason,
        decision_type: 'ban'
      })
    })

    if (data.success) {
      showToast('Ban Added', `IP ${manualBan.value.ipAddress} has been banned`, 'success')
      showAddBanModal.value = false
      manualBan.value = { ipAddress: '', duration: '24h', reason: '' }
      await refreshDecisions()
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
  try {
    const data = await apiRequest(`/api/v1/admin/agent/${props.serverId}/crowdsec/unblock`, {
      method: 'POST',
      body: JSON.stringify({
        ip_address: selectedDecision.value.ip_address
      })
    })

    if (data.success) {
      showToast('Ban Removed', `IP ${selectedDecision.value.ip_address} has been unbanned`, 'success')
      showRemoveModal.value = false
      selectedDecision.value = null
      await refreshDecisions()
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

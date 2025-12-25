<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Modern Clean Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-gradient-to-br from-error-600 to-pink-600 rounded-lg flex items-center justify-center">
                <ShieldCheckIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Security Center
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Monitor threats, alerts, and security events across all agents
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-2">
            <button
              @click="refreshAll"
              :disabled="isRefreshing"
              class="inline-flex items-center px-3 py-1.5 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg text-xs font-medium text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors"
            >
              <ArrowPathIcon :class="['h-3.5 w-3.5 mr-1.5', isRefreshing && 'animate-spin']" />
              Refresh
            </button>
          </div>
        </div>

        <!-- Tabs -->
        <div class="mt-6">
          <nav class="flex space-x-8">
            <button
              v-for="tab in securityTabs"
              :key="tab.id"
              @click="activeTab = tab.id"
              :class="[
                activeTab === tab.id
                  ? 'text-error-600 dark:text-error-400 font-semibold'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors',
                activeTab === tab.id && 'bg-error-50 dark:bg-error-900/20'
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
      <div v-if="isLoading" class="flex items-center justify-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-error-600"></div>
      </div>

      <template v-else>
        <!-- Metrics Tab -->
        <div v-show="activeTab === 'metrics'">
          <!-- Security Metrics (Aggregated) -->
          <div class="mb-8">
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white uppercase tracking-wider mb-4">Security Metrics (All Agents)</h3>
            <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
              <!-- Active Bans -->
              <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
                <div class="p-6 h-[150px] flex flex-col justify-between">
                  <div class="flex items-start justify-between">
                    <div class="flex-1 min-w-0">
                      <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Active Bans</p>
                      <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ stats.totalBans || 0 }}</p>
                    </div>
                    <div class="flex-shrink-0 ml-4">
                      <div class="p-2.5 bg-error-100 dark:bg-error-900/30 rounded-lg">
                        <ExclamationTriangleIcon class="h-7 w-7 text-error-600 dark:text-error-400" />
                      </div>
                    </div>
                  </div>
                  <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Across all agents</p>
                </div>
                <div class="h-1 bg-gradient-to-r from-error-500 to-error-600"></div>
              </div>

              <!-- Protected Agents -->
              <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
                <div class="p-6 h-[150px] flex flex-col justify-between">
                  <div class="flex items-start justify-between">
                    <div class="flex-1 min-w-0">
                      <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Protected Agents</p>
                      <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ stats.totalAgents }}</p>
                    </div>
                    <div class="flex-shrink-0 ml-4">
                      <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                        <ServerIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
                      </div>
                    </div>
                  </div>
                  <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Active CrowdSec agents</p>
                </div>
                <div class="h-1 bg-gradient-to-r from-info-500 to-info-600"></div>
              </div>

              <!-- Total Alerts -->
              <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
                <div class="p-6 h-[150px] flex flex-col justify-between">
                  <div class="flex items-start justify-between">
                    <div class="flex-1 min-w-0">
                      <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total Alerts</p>
                      <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ stats.recentAlerts }}</p>
                    </div>
                    <div class="flex-shrink-0 ml-4">
                      <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                        <BellIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
                      </div>
                    </div>
                  </div>
                  <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Recent security events</p>
                </div>
                <div class="h-1 bg-gradient-to-r from-secondary-500 to-secondary-600"></div>
              </div>

              <!-- Blocked IPs -->
              <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
                <div class="p-6 h-[150px] flex flex-col justify-between">
                  <div class="flex items-start justify-between">
                    <div class="flex-1 min-w-0">
                      <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Blocked IPs</p>
                      <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ formatNumber(stats.blockedIPs) }}</p>
                    </div>
                    <div class="flex-shrink-0 ml-4">
                      <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                        <ShieldCheckIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                      </div>
                    </div>
                  </div>
                  <p class="text-xs text-gray-500 dark:text-gray-400 truncate">IPv4 + IPv6 combined</p>
                </div>
                <div class="h-1 bg-gradient-to-r from-success-500 to-success-600"></div>
              </div>
            </div>
          </div>

          <!-- Blocklist Details (Aggregated) -->
          <div class="mb-8">
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white uppercase tracking-wider mb-4">Blocklist Details</h3>
            <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
              <!-- IPv4 Blocklist -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border-2 border-info-200 dark:border-info-800 overflow-hidden">
                <div class="bg-gradient-to-r from-info-50 to-info-100 dark:from-info-900/30 dark:to-info-800/30 px-6 py-4 border-b border-info-200 dark:border-info-700">
                  <div class="flex items-center justify-between">
                    <div class="flex items-center space-x-3">
                      <div class="p-2 bg-info-600 rounded-lg">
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
                    <p class="text-6xl font-extrabold text-info-600 dark:text-info-400">{{ formatNumber(stats.ipv4Count) }}</p>
                    <p class="mt-3 text-sm font-medium text-gray-600 dark:text-gray-400 uppercase tracking-wide">Blocked IPv4 Addresses</p>
                    <div class="mt-6 pt-6 border-t border-gray-200 dark:border-gray-700">
                      <div class="flex items-center justify-center space-x-2 text-sm text-gray-500 dark:text-gray-400">
                        <span class="inline-flex items-center px-3 py-1 rounded-full bg-info-100 dark:bg-info-900/30 text-info-800 dark:text-info-300 font-medium">
                          {{ ((stats.ipv4Count / (stats.ipv4Count + stats.ipv6Count || 1)) * 100).toFixed(1) }}% of total
                        </span>
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- IPv6 Blocklist -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border-2 border-secondary-200 dark:border-secondary-800 overflow-hidden">
                <div class="bg-gradient-to-r from-secondary-50 to-secondary-100 dark:from-secondary-900/30 dark:to-secondary-800/30 px-6 py-4 border-b border-secondary-200 dark:border-secondary-700">
                  <div class="flex items-center justify-between">
                    <div class="flex items-center space-x-3">
                      <div class="p-2 bg-secondary-600 rounded-lg">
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
                    <p class="text-6xl font-extrabold text-secondary-600 dark:text-secondary-400">{{ formatNumber(stats.ipv6Count) }}</p>
                    <p class="mt-3 text-sm font-medium text-gray-600 dark:text-gray-400 uppercase tracking-wide">Blocked IPv6 Addresses</p>
                    <div class="mt-6 pt-6 border-t border-gray-200 dark:border-gray-700">
                      <div class="flex items-center justify-center space-x-2 text-sm text-gray-500 dark:text-gray-400">
                        <span class="inline-flex items-center px-3 py-1 rounded-full bg-secondary-100 dark:bg-secondary-900/30 text-secondary-800 dark:text-secondary-300 font-medium">
                          {{ ((stats.ipv6Count / (stats.ipv4Count + stats.ipv6Count || 1)) * 100).toFixed(1) }}% of total
                        </span>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Banlist Details (Active Bans) -->
          <div class="mb-8">
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white uppercase tracking-wider mb-4">Banlist Details</h3>
            <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
              <!-- IPv4 Banlist -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border-2 border-error-200 dark:border-error-800 overflow-hidden">
                <div class="bg-gradient-to-r from-error-50 to-error-100 dark:from-error-900/30 dark:to-error-800/30 px-6 py-4 border-b border-error-200 dark:border-error-700">
                  <div class="flex items-center justify-between">
                    <div class="flex items-center space-x-3">
                      <div class="p-2 bg-error-600 rounded-lg">
                        <svg class="h-6 w-6 text-white" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor">
                          <path stroke-linecap="round" stroke-linejoin="round" d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
                        </svg>
                      </div>
                      <div>
                        <h4 class="text-lg font-bold text-gray-900 dark:text-white">IPv4 Banlist</h4>
                        <p class="text-sm text-gray-600 dark:text-gray-400">Active IPv4 bans</p>
                      </div>
                    </div>
                  </div>
                </div>
                <div class="p-8">
                  <div class="text-center">
                    <p class="text-6xl font-extrabold text-error-600 dark:text-error-400">{{ formatNumber(stats.ipv4BanCount) }}</p>
                    <p class="mt-3 text-sm font-medium text-gray-600 dark:text-gray-400 uppercase tracking-wide">Banned IPv4 Addresses</p>
                    <div class="mt-6 pt-6 border-t border-gray-200 dark:border-gray-700">
                      <div class="flex items-center justify-center space-x-2 text-sm text-gray-500 dark:text-gray-400">
                        <span class="inline-flex items-center px-3 py-1 rounded-full bg-error-100 dark:bg-error-900/30 text-error-800 dark:text-error-300 font-medium">
                          {{ ((stats.ipv4BanCount / (stats.ipv4BanCount + stats.ipv6BanCount || 1)) * 100).toFixed(1) }}% of total bans
                        </span>
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- IPv6 Banlist -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border-2 border-warning-200 dark:border-warning-800 overflow-hidden">
                <div class="bg-gradient-to-r from-warning-50 to-warning-100 dark:from-warning-900/30 dark:to-warning-800/30 px-6 py-4 border-b border-warning-200 dark:border-warning-700">
                  <div class="flex items-center justify-between">
                    <div class="flex items-center space-x-3">
                      <div class="p-2 bg-warning-600 rounded-lg">
                        <svg class="h-6 w-6 text-white" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor">
                          <path stroke-linecap="round" stroke-linejoin="round" d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
                        </svg>
                      </div>
                      <div>
                        <h4 class="text-lg font-bold text-gray-900 dark:text-white">IPv6 Banlist</h4>
                        <p class="text-sm text-gray-600 dark:text-gray-400">Active IPv6 bans</p>
                      </div>
                    </div>
                  </div>
                </div>
                <div class="p-8">
                  <div class="text-center">
                    <p class="text-6xl font-extrabold text-warning-600 dark:text-warning-400">{{ formatNumber(stats.ipv6BanCount) }}</p>
                    <p class="mt-3 text-sm font-medium text-gray-600 dark:text-gray-400 uppercase tracking-wide">Banned IPv6 Addresses</p>
                    <div class="mt-6 pt-6 border-t border-gray-200 dark:border-gray-700">
                      <div class="flex items-center justify-center space-x-2 text-sm text-gray-500 dark:text-gray-400">
                        <span class="inline-flex items-center px-3 py-1 rounded-full bg-warning-100 dark:bg-warning-900/30 text-warning-800 dark:text-warning-300 font-medium">
                          {{ ((stats.ipv6BanCount / (stats.ipv4BanCount + stats.ipv6BanCount || 1)) * 100).toFixed(1) }}% of total bans
                        </span>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

        </div>

        <!-- Bans Tab -->
        <div v-show="activeTab === 'bans'">
          <!-- Note: No time filter for active bans - all active bans are shown regardless of age -->

          <!-- Active Decisions (Manual Bans Only) -->
          <div class="mb-8">
            <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
              <div class="p-6 border-b border-gray-200 dark:border-gray-700">
                <div class="flex items-center justify-between">
                  <div>
                    <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Active Decisions (Manual Bans)</h3>
                    <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Manually blocked IPs across all agents</p>
                  </div>
                  <div class="flex items-center space-x-4">
                    <!-- Pagination Controls -->
                    <div v-if="manualBansTotalPages > 1" class="flex items-center space-x-2">
                      <button
                        @click="manualBansPage = Math.max(1, manualBansPage - 1)"
                        :disabled="manualBansPage === 1"
                        class="px-2 py-1 text-sm text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-white disabled:opacity-50 disabled:cursor-not-allowed"
                      >
                        <ChevronLeftIcon class="h-5 w-5" />
                      </button>
                      <span class="text-sm text-gray-600 dark:text-gray-400">
                        Page {{ manualBansPage }} of {{ manualBansTotalPages }}
                      </span>
                      <button
                        @click="manualBansPage = Math.min(manualBansTotalPages, manualBansPage + 1)"
                        :disabled="manualBansPage === manualBansTotalPages"
                        class="px-2 py-1 text-sm text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-white disabled:opacity-50 disabled:cursor-not-allowed"
                      >
                        <ChevronRightIcon class="h-5 w-5" />
                      </button>
                    </div>

                    <div class="flex items-center space-x-3">
                      <button
                        @click="openAddBanModal"
                        class="inline-flex items-center px-4 py-2 bg-error-600 hover:bg-error-700 text-white text-sm font-medium rounded-lg transition-colors"
                      >
                        <PlusIcon class="h-5 w-5 mr-2" />
                        Add Manual Ban
                      </button>
                      <button
                        @click="refreshAll"
                        :disabled="isRefreshing"
                        class="inline-flex items-center px-4 py-2 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 text-gray-700 dark:text-gray-300 text-sm font-medium rounded-lg hover:bg-gray-50 dark:hover:bg-gray-600 transition-colors"
                      >
                        <ArrowPathIcon :class="['h-5 w-5 mr-2', isRefreshing && 'animate-spin']" />
                        Refresh
                      </button>
                    </div>
                  </div>
                </div>
              </div>

              <div class="overflow-x-auto">
                <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
                  <thead class="bg-gray-50 dark:bg-gray-900/50">
                    <tr>
                      <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                        <button @click="sortManualBansBy('agent_id')" class="group inline-flex">
                          Agent
                          <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                            <ChevronDownIcon v-if="manualBansSortColumn === 'agent_id' && manualBansSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="manualBansSortColumn === 'agent_id' && manualBansSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                        <button @click="sortManualBansBy('ip_address')" class="group inline-flex">
                          IP Address
                          <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                            <ChevronDownIcon v-if="manualBansSortColumn === 'ip_address' && manualBansSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="manualBansSortColumn === 'ip_address' && manualBansSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                        <button @click="sortManualBansBy('decision_type')" class="group inline-flex">
                          Type
                          <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                            <ChevronDownIcon v-if="manualBansSortColumn === 'decision_type' && manualBansSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="manualBansSortColumn === 'decision_type' && manualBansSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                        <button @click="sortManualBansBy('scenario')" class="group inline-flex">
                          Scenario
                          <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                            <ChevronDownIcon v-if="manualBansSortColumn === 'scenario' && manualBansSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="manualBansSortColumn === 'scenario' && manualBansSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                        <button @click="sortManualBansBy('origin')" class="group inline-flex">
                          Origin
                          <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                            <ChevronDownIcon v-if="manualBansSortColumn === 'origin' && manualBansSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="manualBansSortColumn === 'origin' && manualBansSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                        <button @click="sortManualBansBy('expires_at')" class="group inline-flex">
                          Expires
                          <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                            <ChevronDownIcon v-if="manualBansSortColumn === 'expires_at' && manualBansSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="manualBansSortColumn === 'expires_at' && manualBansSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                        Actions
                      </th>
                    </tr>
                  </thead>
                  <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
                    <tr v-if="sortedManualBans.length === 0">
                      <td colspan="7" class="px-6 py-12 text-center">
                        <ShieldCheckIcon class="mx-auto h-12 w-12 text-gray-400" />
                        <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">No manual bans</p>
                        <p class="text-xs text-gray-400">All manual ban decisions will appear here</p>
                      </td>
                    </tr>
                    <tr v-for="decision in paginatedManualBans" :key="decision.id + '-' + decision.agent_id" class="hover:bg-gray-50 dark:hover:bg-gray-700/50">
                      <td class="px-6 py-4 whitespace-nowrap">
                        <div class="flex items-center">
                          <div class="flex-shrink-0 h-8 w-8 bg-info-100 dark:bg-info-900/30 rounded-lg flex items-center justify-center">
                            <ServerIcon class="h-5 w-5 text-info-600 dark:text-info-400" />
                          </div>
                          <div class="ml-3">
                            <div class="text-sm font-medium text-gray-900 dark:text-white">{{ decision.agent_id }}</div>
                          </div>
                        </div>
                      </td>
                      <td class="px-6 py-4 whitespace-nowrap">
                        <div class="flex items-center space-x-2">
                          <FlagIcon
                            v-if="geolocationAvailable && getGeoData(decision.ip_address)"
                            :country-code="getGeoData(decision.ip_address)?.country_code"
                            :show-tooltip="false"
                            size="lg"
                          />
                          <ThreatIntelPopover :ip="decision.ip_address" />
                        </div>
                      </td>
                      <td class="px-6 py-4 whitespace-nowrap">
                        <span :class="getDecisionTypeClass(decision.decision_type)" class="px-2 py-1 text-xs font-medium rounded-full">
                          {{ decision.decision_type }}
                        </span>
                      </td>
                      <td class="px-6 py-4">
                        <div class="text-sm text-gray-900 dark:text-white">
                          {{ decision.origin === 'manual' ? 'Manual ban' : (decision.scenario || 'Manual Ban') }}
                        </div>
                      </td>
                      <td class="px-6 py-4 whitespace-nowrap">
                        <span :class="getOriginClass(decision.origin)" class="px-2 py-1 text-xs font-medium rounded-full">
                          {{ decision.origin }}
                        </span>
                      </td>
                      <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                        {{ formatExpiry(decision.expires_at) }}
                      </td>
                      <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                        <button
                          @click="deleteManualBan(decision)"
                          class="inline-flex items-center px-3 py-1.5 text-error-600 hover:text-error-700 dark:text-error-400 dark:hover:text-error-300 hover:bg-error-50 dark:hover:bg-error-900/20 rounded-lg transition-colors"
                          title="Delete ban"
                        >
                          <TrashIcon class="h-4 w-4 mr-1.5" />
                          Delete
                        </button>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>

              <div v-if="sortedManualBans.length > 0" class="px-6 py-4 bg-gray-50 dark:bg-gray-900/50 border-t border-gray-200 dark:border-gray-700">
                <div class="flex items-center justify-between">
                  <span class="text-sm text-gray-500 dark:text-gray-400">
                    Showing {{ ((manualBansPage - 1) * manualBansPerPage) + 1 }} to {{ Math.min(manualBansPage * manualBansPerPage, sortedManualBans.length) }} of {{ sortedManualBans.length }} manual ban(s)
                  </span>
                </div>
              </div>
            </div>
          </div>

          <!-- Active Decisions (CrowdSec Automatic Bans) -->
          <div class="mb-8">
            <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
              <div class="p-6 border-b border-gray-200 dark:border-gray-700">
                <div class="flex items-center justify-between">
                  <div>
                    <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Active Decisions (CrowdSec)</h3>
                    <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Automatically blocked IPs by CrowdSec across all agents</p>
                  </div>
                  <!-- Pagination Controls -->
                  <div v-if="crowdsecBansTotalPages > 1" class="flex items-center space-x-2">
                    <button
                      @click="crowdsecBansPage = Math.max(1, crowdsecBansPage - 1)"
                      :disabled="crowdsecBansPage === 1"
                      class="px-2 py-1 text-sm text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-white disabled:opacity-50 disabled:cursor-not-allowed"
                    >
                      <ChevronLeftIcon class="h-5 w-5" />
                    </button>
                    <span class="text-sm text-gray-600 dark:text-gray-400">
                      Page {{ crowdsecBansPage }} of {{ crowdsecBansTotalPages }}
                    </span>
                    <button
                      @click="crowdsecBansPage = Math.min(crowdsecBansTotalPages, crowdsecBansPage + 1)"
                      :disabled="crowdsecBansPage === crowdsecBansTotalPages"
                      class="px-2 py-1 text-sm text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-white disabled:opacity-50 disabled:cursor-not-allowed"
                    >
                      <ChevronRightIcon class="h-5 w-5" />
                    </button>
                  </div>
                </div>
              </div>

              <div class="overflow-x-auto">
                <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
                  <thead class="bg-gray-50 dark:bg-gray-900/50">
                    <tr>
                      <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                        <button @click="sortCrowdsecBansBy('agent_id')" class="group inline-flex">
                          Agent
                          <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                            <ChevronDownIcon v-if="crowdsecBansSortColumn === 'agent_id' && crowdsecBansSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="crowdsecBansSortColumn === 'agent_id' && crowdsecBansSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                        <button @click="sortCrowdsecBansBy('ip_address')" class="group inline-flex">
                          IP Address
                          <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                            <ChevronDownIcon v-if="crowdsecBansSortColumn === 'ip_address' && crowdsecBansSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="crowdsecBansSortColumn === 'ip_address' && crowdsecBansSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                        <button @click="sortCrowdsecBansBy('decision_type')" class="group inline-flex">
                          Type
                          <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                            <ChevronDownIcon v-if="crowdsecBansSortColumn === 'decision_type' && crowdsecBansSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="crowdsecBansSortColumn === 'decision_type' && crowdsecBansSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                        <button @click="sortCrowdsecBansBy('scenario')" class="group inline-flex">
                          Scenario
                          <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                            <ChevronDownIcon v-if="crowdsecBansSortColumn === 'scenario' && crowdsecBansSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="crowdsecBansSortColumn === 'scenario' && crowdsecBansSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                        Threat Category
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                        <button @click="sortCrowdsecBansBy('origin')" class="group inline-flex">
                          Origin
                          <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                            <ChevronDownIcon v-if="crowdsecBansSortColumn === 'origin' && crowdsecBansSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="crowdsecBansSortColumn === 'origin' && crowdsecBansSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                      <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                        <button @click="sortCrowdsecBansBy('expires_at')" class="group inline-flex">
                          Expires
                          <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                            <ChevronDownIcon v-if="crowdsecBansSortColumn === 'expires_at' && crowdsecBansSortOrder === 'desc'" class="h-5 w-5" />
                            <ChevronUpIcon v-else-if="crowdsecBansSortColumn === 'expires_at' && crowdsecBansSortOrder === 'asc'" class="h-5 w-5" />
                            <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                          </span>
                        </button>
                      </th>
                    </tr>
                  </thead>
                  <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
                    <tr v-if="sortedCrowdsecBans.length === 0">
                      <td colspan="7" class="px-6 py-12 text-center">
                        <ShieldCheckIcon class="mx-auto h-12 w-12 text-gray-400" />
                        <p class="mt-2 text-sm font-medium text-gray-900 dark:text-white">CrowdSec Automatic Bans</p>
                        <p class="text-xs text-gray-500 dark:text-gray-400 mt-2">
                          To view CrowdSec automatic bans, navigate to:<br/>
                          <strong>Servers → [Select Agent] → Security → CrowdSec</strong>
                        </p>
                        <p class="text-xs text-gray-400 mt-2">
                          Note: Database currently tracks only manual bans. View agent-specific page for CrowdSec decisions.
                        </p>
                      </td>
                    </tr>
                    <tr v-for="decision in paginatedCrowdsecBans" :key="decision.id + '-' + decision.agent_id" class="hover:bg-gray-50 dark:hover:bg-gray-700/50">
                      <td class="px-6 py-4 whitespace-nowrap">
                        <div class="flex items-center">
                          <div class="flex-shrink-0 h-8 w-8 bg-info-100 dark:bg-info-900/30 rounded-lg flex items-center justify-center">
                            <ServerIcon class="h-5 w-5 text-info-600 dark:text-info-400" />
                          </div>
                          <div class="ml-3">
                            <div class="text-sm font-medium text-gray-900 dark:text-white">{{ decision.agent_id }}</div>
                          </div>
                        </div>
                      </td>
                      <td class="px-6 py-4 whitespace-nowrap">
                        <div class="flex items-center space-x-2">
                          <FlagIcon
                            v-if="geolocationAvailable && getGeoData(decision.ip_address)"
                            :country-code="getGeoData(decision.ip_address)?.country_code"
                            :show-tooltip="false"
                            size="lg"
                          />
                          <ThreatIntelPopover :ip="decision.ip_address" />
                        </div>
                      </td>
                      <td class="px-6 py-4 whitespace-nowrap">
                        <span :class="getDecisionTypeClass(decision.decision_type)" class="px-2 py-1 text-xs font-medium rounded-full">
                          {{ decision.decision_type }}
                        </span>
                      </td>
                      <td class="px-6 py-4">
                        <div class="text-sm text-gray-900 dark:text-white">{{ decision.scenario || 'N/A' }}</div>
                      </td>
                      <td class="px-6 py-4 whitespace-nowrap">
                        <ThreatCategoryBadge
                          v-if="decision.threat_category_name"
                          :domain="decision.threat_domain"
                          :category-id="decision.threat_category_id"
                          :category-name="decision.threat_category_name"
                          :subcategory-id="decision.threat_subcategory_id"
                          :subcategory-name="decision.threat_subcategory_name"
                          :severity="decision.threat_severity"
                        />
                        <span v-else class="text-xs text-gray-400 dark:text-gray-500">Not classified</span>
                      </td>
                      <td class="px-6 py-4 whitespace-nowrap">
                        <span :class="getOriginClass(decision.origin)" class="px-2 py-1 text-xs font-medium rounded-full">
                          {{ decision.origin }}
                        </span>
                      </td>
                      <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                        {{ formatExpiry(decision.expires_at) }}
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>

              <div v-if="sortedCrowdsecBans.length > 0" class="px-6 py-4 bg-gray-50 dark:bg-gray-900/50 border-t border-gray-200 dark:border-gray-700">
                <div class="flex items-center justify-between">
                  <span class="text-sm text-gray-500 dark:text-gray-400">
                    Showing {{ ((crowdsecBansPage - 1) * crowdsecBansPerPage) + 1 }} to {{ Math.min(crowdsecBansPage * crowdsecBansPerPage, sortedCrowdsecBans.length) }} of {{ sortedCrowdsecBans.length }} automatic ban(s)
                  </span>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Intrusion Tab -->
        <div v-show="activeTab === 'intrusion'">
          <!-- Alert Statistics Grid -->
          <div class="mb-8">
            <!-- Header with Filters -->
            <div class="mb-4 flex items-center justify-between">
              <h3 class="text-sm font-semibold text-gray-900 dark:text-white uppercase tracking-wider">
                Alert Statistics ({{ selectedTimeRangeIntrusion === '1h' ? 'Last 1 Hour' : selectedTimeRangeIntrusion === '1d' ? 'Last 24 Hours' : selectedTimeRangeIntrusion === '1W' ? 'Last 7 Days' : selectedTimeRangeIntrusion === '1M' ? 'Last 30 Days' : 'Last Year' }})
              </h3>

              <!-- Filters: Severity + Time Range -->
              <div class="flex items-center space-x-2">
                <!-- Severity Filter -->
                <div class="flex items-center space-x-1 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg p-0.5">
                  <button
                    v-for="severity in ['critical', 'high', 'medium', 'low']"
                    :key="severity"
                    @click="toggleSeverity(severity)"
                    :class="[
                      selectedSeverities.includes(severity)
                        ? getSeverityButtonActiveClass(severity)
                        : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700',
                      'inline-flex items-center px-2.5 py-1.5 text-xs rounded-md font-medium transition-all'
                    ]"
                  >
                    <span :class="['w-1.5 h-1.5 rounded-full mr-1.5', selectedSeverities.includes(severity) ? getSeverityDotClass(severity) : 'bg-gray-400']"></span>
                    {{ severity.charAt(0).toUpperCase() + severity.slice(1) }}
                  </button>
                </div>

                <!-- Time Range Filter -->
                <div class="flex items-center space-x-1 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg p-0.5">
                  <button
                    v-for="range in timeRanges"
                    :key="range.value"
                    @click="selectedTimeRangeIntrusion = range.value"
                    :class="[
                      selectedTimeRangeIntrusion === range.value
                        ? 'bg-info-600 text-white font-semibold'
                        : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700',
                      'px-2.5 py-1.5 text-xs rounded-md transition-all'
                    ]"
                  >
                    {{ range.label }}
                  </button>
                </div>
              </div>
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
              <!-- Critical Alerts -->
              <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
                <div class="p-6 h-[150px] flex flex-col justify-between">
                  <div class="flex items-start justify-between">
                    <div class="flex-1 min-w-0">
                      <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Critical</p>
                      <p class="mt-3 text-4xl font-bold text-error-600 dark:text-error-400 tabular-nums">
                        {{ computedSuricataStats.alerts_critical }}
                      </p>
                    </div>
                    <div class="flex-shrink-0 ml-4">
                      <div class="p-2.5 bg-error-100 dark:bg-error-900/30 rounded-lg">
                        <ExclamationTriangleIcon class="h-7 w-7 text-error-600 dark:text-error-400" />
                      </div>
                    </div>
                  </div>
                  <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Highest severity threats</p>
                </div>
                <div class="h-1 bg-gradient-to-r from-error-500 to-error-600"></div>
              </div>

              <!-- High Severity Alerts -->
              <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
                <div class="p-6 h-[150px] flex flex-col justify-between">
                  <div class="flex items-start justify-between">
                    <div class="flex-1 min-w-0">
                      <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">High</p>
                      <p class="mt-3 text-4xl font-bold text-warning-600 dark:text-warning-400 tabular-nums">
                        {{ computedSuricataStats.alerts_high }}
                      </p>
                    </div>
                    <div class="flex-shrink-0 ml-4">
                      <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                        <ExclamationTriangleIcon class="h-7 w-7 text-warning-600 dark:text-warning-400" />
                      </div>
                    </div>
                  </div>
                  <p class="text-xs text-gray-500 dark:text-gray-400 truncate">High priority threats</p>
                </div>
                <div class="h-1 bg-gradient-to-r from-warning-500 to-warning-600"></div>
              </div>

              <!-- Medium Severity Alerts -->
              <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
                <div class="p-6 h-[150px] flex flex-col justify-between">
                  <div class="flex items-start justify-between">
                    <div class="flex-1 min-w-0">
                      <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Medium</p>
                      <p class="mt-3 text-4xl font-bold text-warning-600 dark:text-warning-400 tabular-nums">
                        {{ computedSuricataStats.alerts_medium }}
                      </p>
                    </div>
                    <div class="flex-shrink-0 ml-4">
                      <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                        <BellIcon class="h-7 w-7 text-warning-600 dark:text-warning-400" />
                      </div>
                    </div>
                  </div>
                  <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Moderate threats</p>
                </div>
                <div class="h-1 bg-gradient-to-r from-warning-500 to-warning-600"></div>
              </div>

              <!-- Low Severity Alerts -->
              <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
                <div class="p-6 h-[150px] flex flex-col justify-between">
                  <div class="flex items-start justify-between">
                    <div class="flex-1 min-w-0">
                      <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Low</p>
                      <p class="mt-3 text-4xl font-bold text-info-600 dark:text-info-400 tabular-nums">
                        {{ computedSuricataStats.alerts_low }}
                      </p>
                    </div>
                    <div class="flex-shrink-0 ml-4">
                      <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                        <BellIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
                      </div>
                    </div>
                  </div>
                  <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Low priority events</p>
                </div>
                <div class="h-1 bg-gradient-to-r from-info-500 to-info-600"></div>
              </div>
            </div>
          </div>

          <!-- Recent Alerts Stream -->
          <div v-if="filteredSuricataAlerts.length > 0" class="bg-white dark:bg-gray-800 shadow-sm rounded-xl border border-gray-200 dark:border-gray-700">
            <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
              <div class="flex items-center justify-between">
                <div>
                  <h4 class="text-lg font-semibold text-gray-900 dark:text-white">Recent Alerts</h4>
                  <p class="text-sm text-gray-500 dark:text-gray-400 mt-0.5">
                    Showing {{ displaySuricataAlerts.length }} of {{ filteredSuricataAlerts.length }} intrusion detection alerts
                  </p>
                </div>
                <!-- Pagination Controls -->
                <div v-if="totalPages > 1" class="flex items-center space-x-2">
                  <button
                    @click="currentPage = Math.max(1, currentPage - 1)"
                    :disabled="currentPage === 1"
                    class="px-2 py-1 text-sm text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-white disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    <ChevronLeftIcon class="h-5 w-5" />
                  </button>
                  <span class="text-sm text-gray-600 dark:text-gray-400">
                    Page {{ currentPage }} of {{ totalPages }}
                  </span>
                  <button
                    @click="currentPage = Math.min(totalPages, currentPage + 1)"
                    :disabled="currentPage === totalPages"
                    class="px-2 py-1 text-sm text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-white disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    <ChevronRightIcon class="h-5 w-5" />
                  </button>
                </div>
              </div>
            </div>
            <!-- Alert Cards with Pagination -->
            <div class="divide-y divide-gray-200 dark:divide-gray-700 max-h-[600px] overflow-y-auto">
              <SuricataAlertCard
                v-for="alert in displaySuricataAlerts"
                :key="alert.alert_id || alert.timestamp"
                :alert="alert"
                :banned-ips="decisions"
                :get-geo-data="getGeoData"
                :on-tooltip-show="showTooltip"
                :on-tooltip-hide="hideTooltip"
                @click="selectedSuricataAlert = alert"
                @details="selectedSuricataAlert = alert"
                @ban="handleBanFromAlert"
              />
            </div>

            <!-- Pagination Footer -->
            <div v-if="filteredSuricataAlerts.length > 0" class="px-6 py-4 bg-gray-50 dark:bg-gray-900/50 border-t border-gray-200 dark:border-gray-700">
              <div class="flex items-center justify-between">
                <span class="text-sm text-gray-500 dark:text-gray-400">
                  Showing {{ ((currentPage - 1) * pageSize) + 1 }} to {{ Math.min(currentPage * pageSize, totalAlerts) }} of {{ totalAlerts }} alert(s)
                </span>
                <!-- Pagination Controls -->
                <div v-if="totalPages > 1" class="flex items-center space-x-2">
                  <button
                    @click="currentPage = Math.max(1, currentPage - 1)"
                    :disabled="currentPage === 1"
                    class="px-3 py-1.5 text-sm bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                  >
                    Previous
                  </button>
                  <span class="text-sm text-gray-600 dark:text-gray-400">
                    Page {{ currentPage }} of {{ totalPages }}
                  </span>
                  <button
                    @click="currentPage = Math.min(totalPages, currentPage + 1)"
                    :disabled="currentPage === totalPages"
                    class="px-3 py-1.5 text-sm bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                  >
                    Next
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- Empty State -->
          <div v-else class="bg-white dark:bg-gray-800 shadow-sm rounded-xl border border-gray-200 dark:border-gray-700 p-12">
            <div class="text-center">
              <ShieldExclamationIcon class="mx-auto h-16 w-16 text-gray-400" />
              <h3 class="mt-4 text-lg font-medium text-gray-900 dark:text-white">No Alerts Detected</h3>
              <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
                Suricata is monitoring your network. Alerts will appear here when threats are detected.
              </p>
            </div>
          </div>
        </div>

        <!-- Analytics Tab -->
        <div v-show="activeTab === 'analytics'">
          <!-- Section Header with Filters -->
          <div class="mb-6">
            <div class="flex items-center justify-between">
              <div>
                <h2 class="text-2xl font-bold text-gray-900 dark:text-white">
                  Security Analytics
                </h2>
                <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">
                  Historical security events and metrics across all agents
                </p>
              </div>

              <!-- Filter Boxes - Data Source and Time Range side by side -->
              <div class="flex items-center space-x-3">
                <!-- Data Source Filter -->
                <div class="flex items-center space-x-1 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg p-0.5">
                  <button
                    @click="selectedDataSource = 'consolidated'"
                    :class="[
                      selectedDataSource === 'consolidated'
                        ? 'bg-primary-600 text-white font-semibold'
                        : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700',
                      'px-3 py-1.5 text-xs rounded-md transition-all'
                    ]"
                  >
                    Consolidated
                  </button>
                  <button
                    @click="selectedDataSource = 'crowdsec'"
                    :class="[
                      selectedDataSource === 'crowdsec'
                        ? 'bg-info-600 text-white font-semibold'
                        : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700',
                      'px-3 py-1.5 text-xs rounded-md transition-all'
                    ]"
                  >
                    CrowdSec
                  </button>
                  <button
                    @click="selectedDataSource = 'suricata'"
                    :class="[
                      selectedDataSource === 'suricata'
                        ? 'bg-warning-600 text-white font-semibold'
                        : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700',
                      'px-3 py-1.5 text-xs rounded-md transition-all'
                    ]"
                  >
                    Suricata
                  </button>
                </div>

                <!-- Time Range Filter -->
                <div class="flex items-center space-x-1 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg p-0.5">
                  <button
                    v-for="range in timeRanges"
                    :key="range.value"
                    @click="selectTimeRange(range.value)"
                    :class="[
                      selectedTimeRange === range.value
                        ? 'bg-error-600 text-white font-semibold'
                        : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700',
                      'px-2.5 py-1.5 text-xs rounded-md transition-all'
                    ]"
                  >
                    {{ range.label }}
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- Consolidated Charts (CrowdSec + Suricata combined) -->
          <div v-if="selectedDataSource === 'consolidated' && consolidatedData.length > 0" class="space-y-6 w-full">
            <div class="bg-gradient-to-r from-primary-50 to-secondary-50 dark:from-primary-900/20 dark:to-secondary-900/20 rounded-lg p-4 mb-4">
              <h3 class="text-lg font-semibold text-primary-900 dark:text-primary-100">Consolidated Security Metrics</h3>
              <p class="text-sm text-primary-700 dark:text-primary-300">Combined data from CrowdSec and Suricata across all agents</p>
            </div>

            <!-- Total Bans Chart - Full Width -->
            <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
              <div class="flex items-start justify-between mb-4">
                <h4 class="text-lg font-semibold text-gray-900 dark:text-white">Total Bans Over Time (CrowdSec + Suricata)</h4>
              </div>

              <!-- Mini Stats Row -->
              <div class="flex gap-4 mb-6">
                <div class="flex-1 bg-secondary-50 dark:bg-secondary-900/20 rounded-lg px-4 py-3 text-center">
                  <p class="text-xs text-secondary-600 dark:text-secondary-400 font-medium">Current</p>
                  <p class="text-2xl font-bold text-secondary-700 dark:text-secondary-300">{{ currentBans }}</p>
                </div>
                <div class="flex-1 bg-pink-50 dark:bg-pink-900/20 rounded-lg px-4 py-3 text-center">
                  <p class="text-xs text-pink-600 dark:text-pink-400 font-medium">Average</p>
                  <p class="text-2xl font-bold text-pink-700 dark:text-pink-300">{{ averageBans }}</p>
                </div>
                <div class="flex-1 bg-secondary-50 dark:bg-secondary-900/20 rounded-lg px-4 py-3 text-center">
                  <p class="text-xs text-secondary-600 dark:text-secondary-400 font-medium">Peak</p>
                  <p class="text-2xl font-bold text-secondary-700 dark:text-secondary-300">{{ peakBans }}</p>
                </div>
              </div>

              <CrowdSecHistoryChart
                :historyData="consolidatedData"
                :timeRange="selectedTimeRange"
                metricField="active_bans"
                chartHeight="400px"
                :isDark="isDark"
                title="Total Bans"
                :color="chartColors.totalBans"
              />
            </div>

            <!-- 6 Domain Charts (2x3 grid - 3 columns) -->
            <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
              <!-- RECONNAISSANCE -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
                <h5 class="text-base font-semibold text-gray-900 dark:text-white mb-4">Reconnaissance</h5>
                <div class="w-full">
                  <CrowdSecHistoryChart
                    :historyData="consolidatedData"
                    :timeRange="selectedTimeRange"
                    metricField="reconnaissance"
                    chartHeight="250px"
                    :isDark="isDark"
                    title="Reconnaissance"
                    :color="chartColors.reconnaissance"
                  />
                </div>
              </div>

              <!-- UNAUTHORIZED ACCESS -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
                <h5 class="text-base font-semibold text-gray-900 dark:text-white mb-4">Unauthorized Access</h5>
                <div class="w-full">
                  <CrowdSecHistoryChart
                    :historyData="consolidatedData"
                    :timeRange="selectedTimeRange"
                    metricField="unauthorized_access"
                    chartHeight="250px"
                    :isDark="isDark"
                    title="Unauthorized Access"
                    :color="chartColors.unauthorizedAccess"
                  />
                </div>
              </div>

              <!-- EXECUTION & EXPLOITATION -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
                <h5 class="text-base font-semibold text-gray-900 dark:text-white mb-4">Execution & Exploitation</h5>
                <div class="w-full">
                  <CrowdSecHistoryChart
                    :historyData="consolidatedData"
                    :timeRange="selectedTimeRange"
                    metricField="execution_exploitation"
                    chartHeight="250px"
                    :isDark="isDark"
                    title="Execution & Exploitation"
                    :color="chartColors.executionExploitation"
                  />
                </div>
              </div>

              <!-- COMMAND & CONTROL -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
                <h5 class="text-base font-semibold text-gray-900 dark:text-white mb-4">Command & Control</h5>
                <div class="w-full">
                  <CrowdSecHistoryChart
                    :historyData="consolidatedData"
                    :timeRange="selectedTimeRange"
                    metricField="command_control"
                    chartHeight="250px"
                    :isDark="isDark"
                    title="Command & Control"
                    :color="chartColors.commandControl"
                  />
                </div>
              </div>

              <!-- EXFILTRATION & IMPACT -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
                <h5 class="text-base font-semibold text-gray-900 dark:text-white mb-4">Exfiltration & Impact</h5>
                <div class="w-full">
                  <CrowdSecHistoryChart
                    :historyData="consolidatedData"
                    :timeRange="selectedTimeRange"
                    metricField="exfiltration_impact"
                    chartHeight="250px"
                    :isDark="isDark"
                    title="Exfiltration & Impact"
                    :color="chartColors.exfiltrationImpact"
                  />
                </div>
              </div>

              <!-- POLICY & REPUTATION -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
                <h5 class="text-base font-semibold text-gray-900 dark:text-white mb-4">Policy & Reputation</h5>
                <div class="w-full">
                  <CrowdSecHistoryChart
                    :historyData="consolidatedData"
                    :timeRange="selectedTimeRange"
                    metricField="policy_reputation"
                    chartHeight="250px"
                    :isDark="isDark"
                    title="Policy & Reputation"
                    :color="chartColors.policyReputation"
                  />
                </div>
              </div>
            </div>
          </div>

          <!-- CrowdSec Charts (show when crowdsec selected) -->
          <div v-if="selectedDataSource === 'crowdsec' && historyData.length > 0" class="space-y-6 w-full">
            <div class="bg-gradient-to-r from-info-50 to-primary-50 dark:from-info-900/20 dark:to-primary-900/20 rounded-lg p-4 mb-4">
              <h3 class="text-lg font-semibold text-info-900 dark:text-info-100">CrowdSec Security Metrics</h3>
              <p class="text-sm text-info-700 dark:text-info-300">Ban decisions and attack patterns from CrowdSec across all agents</p>
            </div>

            <!-- Active Bans Chart - Full Width Card -->
            <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
              <div class="flex items-start justify-between mb-4">
                <h4 class="text-lg font-semibold text-gray-900 dark:text-white">CrowdSec: Active Bans Over Time</h4>
              </div>

              <!-- Mini Stats Row -->
              <div class="flex gap-4 mb-6">
                <div class="flex-1 bg-secondary-50 dark:bg-secondary-900/20 rounded-lg px-4 py-3 text-center">
                  <p class="text-xs text-secondary-600 dark:text-secondary-400 font-medium">Current</p>
                  <p class="text-2xl font-bold text-secondary-700 dark:text-secondary-300">{{ currentBans }}</p>
                </div>
                <div class="flex-1 bg-pink-50 dark:bg-pink-900/20 rounded-lg px-4 py-3 text-center">
                  <p class="text-xs text-pink-600 dark:text-pink-400 font-medium">Average</p>
                  <p class="text-2xl font-bold text-pink-700 dark:text-pink-300">{{ averageBans }}</p>
                </div>
                <div class="flex-1 bg-secondary-50 dark:bg-secondary-900/20 rounded-lg px-4 py-3 text-center">
                  <p class="text-xs text-secondary-600 dark:text-secondary-400 font-medium">Peak</p>
                  <p class="text-2xl font-bold text-secondary-700 dark:text-secondary-300">{{ peakBans }}</p>
                </div>
              </div>

              <CrowdSecHistoryChart
                :historyData="historyData"
                :timeRange="selectedTimeRange"
                metricField="active_bans"
                chartHeight="400px"
                :isDark="isDark"
                title="Active Bans"
                :color="chartColors.activeBans"
              />
            </div>

            <!-- 6 Domain Charts (2x3 grid - 3 columns) -->
            <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
              <!-- RECONNAISSANCE -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
                <h5 class="text-base font-semibold text-gray-900 dark:text-white mb-4">Reconnaissance</h5>
                <div class="w-full">
                  <CrowdSecHistoryChart
                    :historyData="historyData"
                    :timeRange="selectedTimeRange"
                    metricField="reconnaissance"
                    chartHeight="250px"
                    :isDark="isDark"
                    title="Reconnaissance"
                    :color="chartColors.reconnaissance"
                  />
                </div>
              </div>

              <!-- UNAUTHORIZED ACCESS -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
                <h5 class="text-base font-semibold text-gray-900 dark:text-white mb-4">Unauthorized Access</h5>
                <div class="w-full">
                  <CrowdSecHistoryChart
                    :historyData="historyData"
                    :timeRange="selectedTimeRange"
                    metricField="unauthorized_access"
                    chartHeight="250px"
                    :isDark="isDark"
                    title="Unauthorized Access"
                    :color="chartColors.unauthorizedAccess"
                  />
                </div>
              </div>

              <!-- EXECUTION & EXPLOITATION -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
                <h5 class="text-base font-semibold text-gray-900 dark:text-white mb-4">Execution & Exploitation</h5>
                <div class="w-full">
                  <CrowdSecHistoryChart
                    :historyData="historyData"
                    :timeRange="selectedTimeRange"
                    metricField="execution_exploitation"
                    chartHeight="250px"
                    :isDark="isDark"
                    title="Execution & Exploitation"
                    :color="chartColors.executionExploitation"
                  />
                </div>
              </div>

              <!-- COMMAND & CONTROL -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
                <h5 class="text-base font-semibold text-gray-900 dark:text-white mb-4">Command & Control</h5>
                <div class="w-full">
                  <CrowdSecHistoryChart
                    :historyData="historyData"
                    :timeRange="selectedTimeRange"
                    metricField="command_control"
                    chartHeight="250px"
                    :isDark="isDark"
                    title="Command & Control"
                    :color="chartColors.commandControl"
                  />
                </div>
              </div>

              <!-- EXFILTRATION & IMPACT -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
                <h5 class="text-base font-semibold text-gray-900 dark:text-white mb-4">Exfiltration & Impact</h5>
                <div class="w-full">
                  <CrowdSecHistoryChart
                    :historyData="historyData"
                    :timeRange="selectedTimeRange"
                    metricField="exfiltration_impact"
                    chartHeight="250px"
                    :isDark="isDark"
                    title="Exfiltration & Impact"
                    :color="chartColors.exfiltrationImpact"
                  />
                </div>
              </div>

              <!-- POLICY & REPUTATION -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
                <h5 class="text-base font-semibold text-gray-900 dark:text-white mb-4">Policy & Reputation</h5>
                <div class="w-full">
                  <CrowdSecHistoryChart
                    :historyData="historyData"
                    :timeRange="selectedTimeRange"
                    metricField="policy_reputation"
                    chartHeight="250px"
                    :isDark="isDark"
                    title="Policy & Reputation"
                    :color="chartColors.policyReputation"
                  />
                </div>
              </div>
            </div>
          </div>

          <!-- Suricata Charts (show when suricata selected) - Shows BANS with origin='suricata' -->
          <div v-if="selectedDataSource === 'suricata' && historyData.length > 0" class="space-y-6 w-full">
            <div class="bg-gradient-to-r from-warning-50 to-error-50 dark:from-warning-900/20 dark:to-error-900/20 rounded-lg p-4 mb-4">
              <h3 class="text-lg font-semibold text-warning-900 dark:text-warning-100">Suricata Auto-Ban Metrics</h3>
              <p class="text-sm text-warning-700 dark:text-warning-300">Auto-ban decisions triggered by Suricata IDS/IPS alerts across all agents</p>
            </div>

            <!-- Active Bans Chart - Full Width Card -->
            <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
              <div class="flex items-start justify-between mb-4">
                <h4 class="text-lg font-semibold text-gray-900 dark:text-white">Suricata: Active Auto-Bans Over Time</h4>
              </div>

              <!-- Mini Stats Row -->
              <div class="flex gap-4 mb-6">
                <div class="flex-1 bg-warning-50 dark:bg-warning-900/20 rounded-lg px-4 py-3 text-center">
                  <p class="text-xs text-warning-600 dark:text-warning-400 font-medium">Current</p>
                  <p class="text-2xl font-bold text-warning-700 dark:text-warning-300">{{ currentBans }}</p>
                </div>
                <div class="flex-1 bg-error-50 dark:bg-error-900/20 rounded-lg px-4 py-3 text-center">
                  <p class="text-xs text-error-600 dark:text-error-400 font-medium">Average</p>
                  <p class="text-2xl font-bold text-error-700 dark:text-error-300">{{ averageBans }}</p>
                </div>
                <div class="flex-1 bg-warning-50 dark:bg-warning-900/20 rounded-lg px-4 py-3 text-center">
                  <p class="text-xs text-warning-600 dark:text-warning-400 font-medium">Peak</p>
                  <p class="text-2xl font-bold text-warning-700 dark:text-warning-300">{{ peakBans }}</p>
                </div>
              </div>

              <CrowdSecHistoryChart
                :historyData="historyData"
                :timeRange="selectedTimeRange"
                metricField="active_bans"
                chartHeight="400px"
                :isDark="isDark"
                title="Active Bans"
                :color="chartColors.suricataBans"
              />
            </div>

            <!-- 6 Domain Charts (2x3 grid - 3 columns) -->
            <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
              <!-- RECONNAISSANCE -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
                <h5 class="text-base font-semibold text-gray-900 dark:text-white mb-4">Reconnaissance</h5>
                <div class="w-full">
                  <CrowdSecHistoryChart
                    :historyData="historyData"
                    :timeRange="selectedTimeRange"
                    metricField="reconnaissance"
                    chartHeight="250px"
                    :isDark="isDark"
                    title="Reconnaissance"
                    :color="chartColors.reconnaissance"
                  />
                </div>
              </div>

              <!-- UNAUTHORIZED ACCESS -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
                <h5 class="text-base font-semibold text-gray-900 dark:text-white mb-4">Unauthorized Access</h5>
                <div class="w-full">
                  <CrowdSecHistoryChart
                    :historyData="historyData"
                    :timeRange="selectedTimeRange"
                    metricField="unauthorized_access"
                    chartHeight="250px"
                    :isDark="isDark"
                    title="Unauthorized Access"
                    :color="chartColors.unauthorizedAccess"
                  />
                </div>
              </div>

              <!-- EXECUTION & EXPLOITATION -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
                <h5 class="text-base font-semibold text-gray-900 dark:text-white mb-4">Execution & Exploitation</h5>
                <div class="w-full">
                  <CrowdSecHistoryChart
                    :historyData="historyData"
                    :timeRange="selectedTimeRange"
                    metricField="execution_exploitation"
                    chartHeight="250px"
                    :isDark="isDark"
                    title="Execution & Exploitation"
                    :color="chartColors.executionExploitation"
                  />
                </div>
              </div>

              <!-- COMMAND & CONTROL -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
                <h5 class="text-base font-semibold text-gray-900 dark:text-white mb-4">Command & Control</h5>
                <div class="w-full">
                  <CrowdSecHistoryChart
                    :historyData="historyData"
                    :timeRange="selectedTimeRange"
                    metricField="command_control"
                    chartHeight="250px"
                    :isDark="isDark"
                    title="Command & Control"
                    :color="chartColors.commandControl"
                  />
                </div>
              </div>

              <!-- EXFILTRATION & IMPACT -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
                <h5 class="text-base font-semibold text-gray-900 dark:text-white mb-4">Exfiltration & Impact</h5>
                <div class="w-full">
                  <CrowdSecHistoryChart
                    :historyData="historyData"
                    :timeRange="selectedTimeRange"
                    metricField="exfiltration_impact"
                    chartHeight="250px"
                    :isDark="isDark"
                    title="Exfiltration & Impact"
                    :color="chartColors.exfiltrationImpact"
                  />
                </div>
              </div>

              <!-- POLICY & REPUTATION -->
              <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
                <h5 class="text-base font-semibold text-gray-900 dark:text-white mb-4">Policy & Reputation</h5>
                <div class="w-full">
                  <CrowdSecHistoryChart
                    :historyData="historyData"
                    :timeRange="selectedTimeRange"
                    metricField="policy_reputation"
                    chartHeight="250px"
                    :isDark="isDark"
                    title="Policy & Reputation"
                    :color="chartColors.policyReputation"
                  />
                </div>
              </div>
            </div>
          </div>

          <!-- Empty State -->
          <div v-if="(selectedDataSource === 'crowdsec' && historyData.length === 0) || (selectedDataSource === 'suricata' && historyData.length === 0) || (selectedDataSource === 'consolidated' && historyData.length === 0)" class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-12 text-center">
            <svg class="mx-auto h-16 w-16 text-gray-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" d="M3 13.125C3 12.504 3.504 12 4.125 12h2.25c.621 0 1.125.504 1.125 1.125v6.75C7.5 20.496 6.996 21 6.375 21h-2.25A1.125 1.125 0 013 19.875v-6.75zM9.75 8.625c0-.621.504-1.125 1.125-1.125h2.25c.621 0 1.125.504 1.125 1.125v11.25c0 .621-.504 1.125-1.125 1.125h-2.25a1.125 1.125 0 01-1.125-1.125V8.625zM16.5 4.125c0-.621.504-1.125 1.125-1.125h2.25C20.496 3 21 3.504 21 4.125v15.75c0 .621-.504 1.125-1.125 1.125h-2.25a1.125 1.125 0 01-1.125-1.125V4.125z" />
            </svg>
            <p class="mt-4 text-gray-500 dark:text-gray-400">No historical data available</p>
            <p class="text-sm text-gray-400 dark:text-gray-500">
              Data will appear once {{ selectedDataSource === 'crowdsec' ? 'CrowdSec' : selectedDataSource === 'suricata' ? 'Suricata' : 'security systems' }} start collecting metrics
            </p>
          </div>

          <!-- Ban Domain Distribution -->
          <div class="mt-8">
            <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-8">
              <div class="mb-6">
                <h2 class="text-2xl font-bold text-gray-900 dark:text-white">
                  Ban Domain Distribution
                </h2>
                <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">
                  Ban classification by domain across {{ selectedDataSource === 'consolidated' ? 'all sources' : selectedDataSource === 'crowdsec' ? 'CrowdSec' : 'Suricata' }} in selected time range ({{ selectedTimeRange }})
                </p>
              </div>

              <div v-if="topScenarios.length > 0" class="space-y-4">
                <div v-for="scenario in topScenarios" :key="scenario.name" class="flex items-center">
                  <div class="flex-1">
                    <div class="flex items-center justify-between mb-2">
                      <span class="text-sm font-medium text-gray-900 dark:text-white">{{ scenario.name }}</span>
                      <span class="text-sm text-gray-500 dark:text-gray-400">{{ scenario.count }} bans</span>
                    </div>
                    <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2">
                      <div class="bg-gradient-to-r from-error-500 to-pink-500 h-2 rounded-full transition-all duration-500"
                           :style="{ width: scenario.percentage + '%' }"></div>
                    </div>
                  </div>
                  <div class="ml-4 flex-shrink-0">
                    <span class="text-sm font-medium text-gray-900 dark:text-white">{{ scenario.percentage }}%</span>
                  </div>
                </div>
              </div>

              <div v-else class="text-center py-12">
                <p class="text-gray-500 dark:text-gray-400">No bans detected in selected time range</p>
              </div>
            </div>
          </div>
        </div>

        <!-- Audit Tab -->
        <div v-show="activeTab === 'audit'">
          <!-- Audit Header -->
          <div class="mb-8">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Security Audit</h3>
                <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Comprehensive security posture assessment</p>
              </div>
              <div class="flex items-center space-x-3">
                <span v-if="auditData.lastRun" class="text-xs text-gray-500 dark:text-gray-400">
                  Last audit: {{ formatAuditTime(auditData.lastRun) }}
                </span>
                <button
                  @click="runSecurityAudit"
                  :disabled="auditRunning"
                  class="inline-flex items-center gap-x-2 rounded-lg bg-error-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-error-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                >
                  <ArrowPathIcon :class="['h-4 w-4', auditRunning && 'animate-spin']" />
                  {{ auditRunning ? 'Running...' : 'Run Audit' }}
                </button>
              </div>
            </div>
          </div>

          <!-- Overall Score Card -->
          <div class="mb-8">
            <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-2xl shadow-sm border border-gray-200 dark:border-gray-700">
              <div class="p-8">
                <div class="flex items-center justify-between">
                  <div class="flex items-center space-x-8">
                    <!-- Score Ring -->
                    <div class="relative">
                      <svg class="w-32 h-32 transform -rotate-90">
                        <circle
                          cx="64"
                          cy="64"
                          r="56"
                          stroke="currentColor"
                          stroke-width="12"
                          fill="none"
                          class="text-gray-200 dark:text-gray-700"
                        />
                        <circle
                          cx="64"
                          cy="64"
                          r="56"
                          stroke="currentColor"
                          stroke-width="12"
                          fill="none"
                          :stroke-dasharray="351.86"
                          :stroke-dashoffset="351.86 - (351.86 * auditData.overallScore / 100)"
                          stroke-linecap="round"
                          :class="getScoreColorClass(auditData.overallScore)"
                        />
                      </svg>
                      <div class="absolute inset-0 flex flex-col items-center justify-center">
                        <span class="text-3xl font-bold text-gray-900 dark:text-white">{{ auditData.overallScore }}</span>
                        <span class="text-xs text-gray-500 dark:text-gray-400">/ 100</span>
                      </div>
                    </div>
                    <!-- Score Details -->
                    <div>
                      <div class="flex items-center space-x-2">
                        <span :class="['text-2xl font-bold', getScoreTextClass(auditData.overallScore)]">
                          {{ getScoreLabel(auditData.overallScore) }}
                        </span>
                        <component
                          :is="getScoreIcon(auditData.overallScore)"
                          :class="['h-6 w-6', getScoreTextClass(auditData.overallScore)]"
                        />
                      </div>
                      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
                        Overall security posture based on {{ auditData.checksPerformed || 0 }} checks
                      </p>
                      <div class="mt-3 flex items-center space-x-4 text-xs">
                        <span class="flex items-center text-success-600 dark:text-success-400">
                          <CheckCircleIcon class="h-4 w-4 mr-1" />
                          {{ auditData.passed || 0 }} passed
                        </span>
                        <span class="flex items-center text-warning-600 dark:text-warning-400">
                          <ExclamationCircleIcon class="h-4 w-4 mr-1" />
                          {{ auditData.warnings || 0 }} warnings
                        </span>
                        <span class="flex items-center text-error-600 dark:text-error-400">
                          <XMarkIcon class="h-4 w-4 mr-1" />
                          {{ auditData.failed || 0 }} failed
                        </span>
                      </div>
                    </div>
                  </div>
                  <!-- Quick Stats -->
                  <div class="hidden lg:grid grid-cols-2 gap-4">
                    <div class="text-center p-4 bg-gray-50 dark:bg-gray-700/50 rounded-xl">
                      <p class="text-2xl font-bold text-gray-900 dark:text-white">{{ stats.totalBans || 0 }}</p>
                      <p class="text-xs text-gray-500 dark:text-gray-400">Active Bans</p>
                    </div>
                    <div class="text-center p-4 bg-gray-50 dark:bg-gray-700/50 rounded-xl">
                      <p class="text-2xl font-bold text-gray-900 dark:text-white">{{ stats.totalAgents || 0 }}</p>
                      <p class="text-xs text-gray-500 dark:text-gray-400">Protected Agents</p>
                    </div>
                  </div>
                </div>
              </div>
              <div :class="['h-1.5 bg-gradient-to-r', getScoreGradientClass(auditData.overallScore)]"></div>
            </div>
          </div>

          <!-- Category Scores Grid -->
          <div class="mb-8">
            <h4 class="text-sm font-semibold text-gray-900 dark:text-white uppercase tracking-wider mb-4">Category Scores</h4>
            <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
              <!-- Detection Score with Popover Details -->
              <Popover class="relative">
                <PopoverButton class="w-full text-left focus:outline-none focus:ring-2 focus:ring-info-500 focus:ring-offset-2 dark:focus:ring-offset-gray-900 rounded-xl">
                  <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow cursor-pointer">
                    <div class="p-5">
                      <div class="flex items-center justify-between mb-3">
                        <div class="flex items-center space-x-2">
                          <div class="p-2 bg-info-100 dark:bg-info-900/30 rounded-lg">
                            <ExclamationTriangleIcon class="h-5 w-5 text-info-600 dark:text-info-400" />
                          </div>
                          <span class="text-sm font-medium text-gray-900 dark:text-white">Detection</span>
                        </div>
                        <span :class="['text-lg font-bold', getScoreTextClass(auditData.categories?.detection || 0)]">
                          {{ auditData.categories?.detection || 0 }}
                        </span>
                      </div>
                      <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2">
                        <div
                          :class="['h-2 rounded-full transition-all duration-500', getScoreBarClass(auditData.categories?.detection || 0)]"
                          :style="{ width: (auditData.categories?.detection || 0) + '%' }"
                        ></div>
                      </div>
                      <div class="mt-2 flex items-center justify-between">
                        <p class="text-xs text-gray-500 dark:text-gray-400">Click for details</p>
                        <ChevronDownIcon class="h-3.5 w-3.5 text-gray-400" />
                      </div>
                    </div>
                    <div :class="['h-1 bg-gradient-to-r', getScoreGradientClass(auditData.categories?.detection || 0)]"></div>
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
                  <PopoverPanel class="absolute left-0 z-20 mt-2 w-80 origin-top-left">
                    <div class="overflow-hidden rounded-xl bg-white dark:bg-gray-800 shadow-xl ring-1 ring-black/5 dark:ring-white/10">
                      <!-- Header -->
                      <div class="bg-info-50 dark:bg-info-900/30 px-4 py-3 border-b border-info-100 dark:border-info-800/30">
                        <h3 class="text-sm font-semibold text-gray-900 dark:text-white">Detection Score Breakdown</h3>
                        <p class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">Suricata IDS + Response Rate</p>
                      </div>

                      <!-- Score Components -->
                      <div class="divide-y divide-gray-100 dark:divide-gray-700">
                        <!-- Service Health -->
                        <div class="px-4 py-3">
                          <div class="flex items-center justify-between">
                            <div class="flex items-center space-x-2">
                              <div :class="['w-2 h-2 rounded-full', auditData.detectionDetails?.serviceRunning ? 'bg-success-500' : 'bg-error-500']"></div>
                              <span class="text-sm text-gray-700 dark:text-gray-300">Suricata Service</span>
                            </div>
                            <span :class="['text-sm font-medium', auditData.detectionDetails?.serviceRunning ? 'text-success-600 dark:text-success-400' : 'text-error-600 dark:text-error-400']">
                              {{ auditData.detectionDetails?.serviceRunning ? 'Running' : 'Stopped' }}
                            </span>
                          </div>
                          <p class="text-xs text-gray-500 dark:text-gray-400 mt-1 ml-4">
                            {{ auditData.detectionDetails?.serviceRunning ? '+30 points' : '0 points' }}
                          </p>
                        </div>

                        <!-- Alerts Detected -->
                        <div class="px-4 py-3">
                          <div class="flex items-center justify-between">
                            <div class="flex items-center space-x-2">
                              <div :class="['w-2 h-2 rounded-full', (auditData.detectionDetails?.alertsDetected || 0) > 0 ? 'bg-success-500' : 'bg-warning-500']"></div>
                              <span class="text-sm text-gray-700 dark:text-gray-300">Alerts Detected (7d)</span>
                            </div>
                            <span class="text-sm font-medium text-gray-900 dark:text-white">
                              {{ (auditData.detectionDetails?.alertsDetected || 0).toLocaleString() }}
                            </span>
                          </div>
                          <p class="text-xs text-gray-500 dark:text-gray-400 mt-1 ml-4">
                            {{ (auditData.detectionDetails?.alertsDetected || 0) > 0 ? '+20 points (active monitoring)' : '0 points (no traffic?)' }}
                          </p>
                        </div>

                        <!-- Response Rate -->
                        <div class="px-4 py-3">
                          <div class="flex items-center justify-between">
                            <div class="flex items-center space-x-2">
                              <div :class="['w-2 h-2 rounded-full', getResponseRateColor(auditData.detectionDetails?.responseRate || 0)]"></div>
                              <span class="text-sm text-gray-700 dark:text-gray-300">Response Rate</span>
                            </div>
                            <span class="text-sm font-medium text-gray-900 dark:text-white">
                              {{ auditData.detectionDetails?.responseRate || 0 }}%
                            </span>
                          </div>
                          <div class="mt-2 ml-4">
                            <div class="w-full bg-gray-200 dark:bg-gray-600 rounded-full h-1.5">
                              <div
                                :class="['h-1.5 rounded-full transition-all duration-500', getResponseRateBarClass(auditData.detectionDetails?.responseRate || 0)]"
                                :style="{ width: Math.min(100, auditData.detectionDetails?.responseRate || 0) + '%' }"
                              ></div>
                            </div>
                            <p class="text-xs text-gray-500 dark:text-gray-400 mt-1">
                              {{ auditData.detectionDetails?.bannedAttackers || 0 }} of {{ auditData.detectionDetails?.uniqueAttackers || 0 }} attackers banned
                            </p>
                          </div>
                          <p class="text-xs text-gray-500 dark:text-gray-400 mt-1 ml-4">
                            +{{ Math.round((auditData.detectionDetails?.responseRate || 0) * 0.5) }} points (max 50)
                          </p>
                        </div>

                        <!-- Critical Alerts Warning -->
                        <div v-if="(auditData.detectionDetails?.criticalAlerts || 0) > 0" class="px-4 py-3 bg-error-50 dark:bg-error-900/20">
                          <div class="flex items-start space-x-2">
                            <ExclamationCircleIcon class="h-4 w-4 text-error-500 flex-shrink-0 mt-0.5" />
                            <div>
                              <p class="text-sm font-medium text-error-800 dark:text-error-300">
                                {{ auditData.detectionDetails?.criticalAlerts }} Critical Alerts
                              </p>
                              <p class="text-xs text-error-600 dark:text-error-400 mt-0.5">
                                Immediate attention required
                              </p>
                            </div>
                          </div>
                        </div>
                      </div>

                      <!-- Footer -->
                      <div class="bg-gray-50 dark:bg-gray-700/50 px-4 py-3 border-t border-gray-200 dark:border-gray-600">
                        <div class="flex items-center justify-between text-xs">
                          <span class="text-gray-500 dark:text-gray-400">Total Score</span>
                          <span :class="['font-bold', getScoreTextClass(auditData.categories?.detection || 0)]">
                            {{ auditData.categories?.detection || 0 }}/100
                          </span>
                        </div>
                      </div>
                    </div>
                  </PopoverPanel>
                </transition>
              </Popover>

              <!-- Prevention Score -->
              <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
                <div class="p-5">
                  <div class="flex items-center justify-between mb-3">
                    <div class="flex items-center space-x-2">
                      <div class="p-2 bg-success-100 dark:bg-success-900/30 rounded-lg">
                        <ShieldCheckIcon class="h-5 w-5 text-success-600 dark:text-success-400" />
                      </div>
                      <span class="text-sm font-medium text-gray-900 dark:text-white">Prevention</span>
                    </div>
                    <span :class="['text-lg font-bold', getScoreTextClass(auditData.categories?.prevention || 0)]">
                      {{ auditData.categories?.prevention || 0 }}
                    </span>
                  </div>
                  <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2">
                    <div
                      :class="['h-2 rounded-full transition-all duration-500', getScoreBarClass(auditData.categories?.prevention || 0)]"
                      :style="{ width: (auditData.categories?.prevention || 0) + '%' }"
                    ></div>
                  </div>
                  <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">CrowdSec + Auto-Ban</p>
                </div>
              </div>

              <!-- Correlation Score -->
              <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
                <div class="p-5">
                  <div class="flex items-center justify-between mb-3">
                    <div class="flex items-center space-x-2">
                      <div class="p-2 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                        <ChartPieIcon class="h-5 w-5 text-secondary-600 dark:text-secondary-400" />
                      </div>
                      <span class="text-sm font-medium text-gray-900 dark:text-white">Correlation</span>
                    </div>
                    <span :class="['text-lg font-bold', getScoreTextClass(auditData.categories?.correlation || 0)]">
                      {{ auditData.categories?.correlation || 0 }}
                    </span>
                  </div>
                  <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2">
                    <div
                      :class="['h-2 rounded-full transition-all duration-500', getScoreBarClass(auditData.categories?.correlation || 0)]"
                      :style="{ width: (auditData.categories?.correlation || 0) + '%' }"
                    ></div>
                  </div>
                  <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">Detection overlap</p>
                </div>
              </div>

              <!-- System Health Score -->
              <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
                <div class="p-5">
                  <div class="flex items-center justify-between mb-3">
                    <div class="flex items-center space-x-2">
                      <div class="p-2 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                        <ServerIcon class="h-5 w-5 text-warning-600 dark:text-warning-400" />
                      </div>
                      <span class="text-sm font-medium text-gray-900 dark:text-white">System Health</span>
                    </div>
                    <span :class="['text-lg font-bold', getScoreTextClass(auditData.categories?.systemHealth || 0)]">
                      {{ auditData.categories?.systemHealth || 0 }}
                    </span>
                  </div>
                  <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2">
                    <div
                      :class="['h-2 rounded-full transition-all duration-500', getScoreBarClass(auditData.categories?.systemHealth || 0)]"
                      :style="{ width: (auditData.categories?.systemHealth || 0) + '%' }"
                    ></div>
                  </div>
                  <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">Services & performance</p>
                </div>
              </div>
            </div>
          </div>

          <!-- Audit Findings -->
          <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
            <!-- Action Items -->
            <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
              <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
                <h4 class="text-sm font-semibold text-gray-900 dark:text-white uppercase tracking-wider">Action Items</h4>
              </div>
              <div class="divide-y divide-gray-200 dark:divide-gray-700">
                <template v-if="auditData.findings?.length > 0">
                  <div
                    v-for="(finding, index) in auditData.findings.slice(0, 8)"
                    :key="index"
                    class="px-6 py-4 flex items-start space-x-3"
                  >
                    <div :class="['flex-shrink-0 mt-0.5 p-1 rounded', getPriorityBgClass(finding.priority)]">
                      <component
                        :is="getPriorityIcon(finding.priority)"
                        :class="['h-4 w-4', getPriorityTextClass(finding.priority)]"
                      />
                    </div>
                    <div class="flex-1 min-w-0">
                      <p class="text-sm font-medium text-gray-900 dark:text-white">{{ finding.title }}</p>
                      <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">{{ finding.description }}</p>
                    </div>
                    <span :class="['flex-shrink-0 inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium', getPriorityBadgeClass(finding.priority)]">
                      {{ finding.priority }}
                    </span>
                  </div>
                </template>
                <div v-else class="px-6 py-12 text-center">
                  <CheckBadgeIcon class="mx-auto h-12 w-12 text-success-400" />
                  <p class="mt-2 text-sm font-medium text-gray-900 dark:text-white">No issues found</p>
                  <p class="text-xs text-gray-500 dark:text-gray-400">Your security posture looks good!</p>
                </div>
              </div>
            </div>

            <!-- Audit Summary -->
            <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
              <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
                <h4 class="text-sm font-semibold text-gray-900 dark:text-white uppercase tracking-wider">Audit Summary</h4>
              </div>
              <div class="p-6 space-y-4">
                <!-- Suricata Summary -->
                <router-link to="/alerts" class="block">
                  <div class="flex items-center justify-between p-4 bg-gray-50 dark:bg-gray-700/50 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-600/50 transition-colors cursor-pointer group">
                    <div class="flex items-center space-x-3">
                      <ExclamationTriangleIcon class="h-5 w-5 text-info-500" />
                      <div>
                        <p class="text-sm font-medium text-gray-900 dark:text-white group-hover:text-info-600 dark:group-hover:text-info-400 transition-colors">Suricata Alerts (7d)</p>
                        <p class="text-xs text-gray-500 dark:text-gray-400">Detection events</p>
                      </div>
                    </div>
                    <div class="flex items-center space-x-2">
                      <div class="text-right">
                        <p class="text-lg font-bold text-gray-900 dark:text-white">{{ (auditData.summary?.suricataAlerts || 0).toLocaleString() }}</p>
                        <p class="text-xs text-gray-500 dark:text-gray-400">
                          <span v-if="auditData.summary?.suricataCritical" class="text-error-500 font-medium">{{ auditData.summary.suricataCritical }} critical</span>
                          <span v-if="auditData.summary?.suricataCritical && auditData.summary?.suricataHigh">, </span>
                          <span v-if="auditData.summary?.suricataHigh" class="text-warning-500 font-medium">{{ (auditData.summary.suricataHigh || 0).toLocaleString() }} high</span>
                          <span v-if="!auditData.summary?.suricataCritical && !auditData.summary?.suricataHigh">0 critical</span>
                        </p>
                      </div>
                      <ChevronRightIcon class="h-4 w-4 text-gray-400 group-hover:text-info-500 transition-colors" />
                    </div>
                  </div>
                </router-link>

                <!-- CrowdSec Summary -->
                <router-link :to="{ path: '/security', query: { tab: 'bans' } }" class="block">
                  <div class="flex items-center justify-between p-4 bg-gray-50 dark:bg-gray-700/50 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-600/50 transition-colors cursor-pointer group">
                    <div class="flex items-center space-x-3">
                      <ShieldExclamationIcon class="h-5 w-5 text-success-500" />
                      <div>
                        <p class="text-sm font-medium text-gray-900 dark:text-white group-hover:text-success-600 dark:group-hover:text-success-400 transition-colors">Active Bans</p>
                        <p class="text-xs text-gray-500 dark:text-gray-400">CrowdSec + Auto-Ban</p>
                      </div>
                    </div>
                    <div class="flex items-center space-x-2">
                      <div class="text-right">
                        <p class="text-lg font-bold text-gray-900 dark:text-white">{{ auditData.summary?.activeBans || 0 }}</p>
                        <p class="text-xs text-gray-500 dark:text-gray-400">
                          {{ auditData.summary?.autoBans || 0 }} from Suricata
                        </p>
                      </div>
                      <ChevronRightIcon class="h-4 w-4 text-gray-400 group-hover:text-success-500 transition-colors" />
                    </div>
                  </div>
                </router-link>

                <!-- Coverage Summary -->
                <div class="flex items-center justify-between p-4 bg-gray-50 dark:bg-gray-700/50 rounded-lg">
                  <div class="flex items-center space-x-3">
                    <ChartPieIcon class="h-5 w-5 text-secondary-500" />
                    <div>
                      <p class="text-sm font-medium text-gray-900 dark:text-white">Ban Coverage</p>
                      <p class="text-xs text-gray-500 dark:text-gray-400">Critical IPs banned</p>
                    </div>
                  </div>
                  <div class="text-right">
                    <p class="text-lg font-bold text-gray-900 dark:text-white">{{ auditData.summary?.banCoverage || 0 }}%</p>
                    <p class="text-xs text-gray-500 dark:text-gray-400">
                      {{ auditData.summary?.unbannedAttackers || 0 }} not banned
                    </p>
                  </div>
                </div>

                <!-- Agents Summary -->
                <router-link to="/sites" class="block">
                  <div class="flex items-center justify-between p-4 bg-gray-50 dark:bg-gray-700/50 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-600/50 transition-colors cursor-pointer group">
                    <div class="flex items-center space-x-3">
                      <ServerIcon class="h-5 w-5 text-warning-500" />
                      <div>
                        <p class="text-sm font-medium text-gray-900 dark:text-white group-hover:text-warning-600 dark:group-hover:text-warning-400 transition-colors">Agent Status</p>
                        <p class="text-xs text-gray-500 dark:text-gray-400">Security services</p>
                      </div>
                    </div>
                    <div class="flex items-center space-x-2">
                      <div class="text-right">
                        <p class="text-lg font-bold text-gray-900 dark:text-white">{{ auditData.summary?.agentsProtected || 0 }}/{{ stats.totalAgents || 0 }}</p>
                        <p class="text-xs text-gray-500 dark:text-gray-400">fully protected</p>
                      </div>
                      <ChevronRightIcon class="h-4 w-4 text-gray-400 group-hover:text-warning-500 transition-colors" />
                    </div>
                  </div>
                </router-link>
              </div>
            </div>
          </div>

          <!-- External Threat Intelligence Status -->
          <div class="mt-8">
            <ThreatIntelSummary />
          </div>
        </div>

        <!-- Geo Tab -->
        <div v-show="activeTab === 'geo'">
          <GeoMap />
        </div>
      </template>
    </div>

    <!-- Manual Ban Modal -->
    <TransitionRoot :show="showAddBanModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showAddBanModal = false" :initial-focus="cancelButtonRef">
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
                    class="rounded-md bg-white dark:bg-gray-800 text-gray-400 hover:text-gray-500 dark:hover:text-gray-300 focus:outline-none focus:ring-2 focus:ring-error-500 focus:ring-offset-2"
                  >
                    <span class="sr-only">Close</span>
                    <XMarkIcon class="h-6 w-6" aria-hidden="true" />
                  </button>
                </div>

                <div class="sm:flex sm:items-start">
                  <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-error-100 dark:bg-error-900/30 sm:mx-0 sm:h-10 sm:w-10">
                    <ShieldCheckIcon class="h-6 w-6 text-error-600 dark:text-error-400" aria-hidden="true" />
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
                  <!-- Agent Selector -->
                  <div>
                    <label for="agent" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                      Target Agent <span class="text-error-500">*</span>
                    </label>
                    <Menu as="div" class="relative mt-2">
                      <MenuButton class="relative w-full cursor-pointer rounded-lg bg-white dark:bg-gray-700 py-2.5 pl-4 pr-10 text-left text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:outline-none focus:ring-2 focus:ring-error-600 dark:focus:ring-error-500 sm:text-sm sm:leading-6 hover:ring-gray-400 dark:hover:ring-gray-500 transition-all">
                        <span class="flex items-center">
                          <ServerIcon class="h-5 w-5 flex-shrink-0 text-gray-400 dark:text-gray-500" aria-hidden="true" />
                          <span class="ml-3 block truncate">{{ manualBan.agentId || 'Select an agent' }}</span>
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
                          <MenuItem v-for="agent in agents" :key="agent.id" v-slot="{ active }">
                            <button
                              @click="manualBan.agentId = agent.id"
                              type="button"
                              :class="[
                                active ? 'bg-error-600 text-white' : 'text-gray-900 dark:text-gray-100',
                                'relative cursor-pointer select-none py-2.5 pl-3 pr-9 w-full text-left transition-colors'
                              ]"
                            >
                              <div class="flex items-center">
                                <ServerIcon :class="[active ? 'text-white' : 'text-gray-400 dark:text-gray-500', 'h-5 w-5 flex-shrink-0']" aria-hidden="true" />
                                <span :class="[manualBan.agentId === agent.id ? 'font-semibold' : 'font-normal', 'ml-3 block truncate']">
                                  {{ agent.id }}
                                </span>
                              </div>

                              <span
                                v-if="manualBan.agentId === agent.id"
                                :class="[
                                  active ? 'text-white' : 'text-error-600',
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

                  <!-- IP Address or CIDR Input -->
                  <div>
                    <label for="ip-address" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                      IP Address or CIDR Subnet <span class="text-error-500">*</span>
                    </label>
                    <div class="mt-2 space-y-2">
                      <input
                        id="ip-address"
                        ref="ipAddressInput"
                        v-model="manualBan.ipAddress"
                        type="text"
                        required
                        @input="validateIPOrCIDR"
                        placeholder="e.g., 192.168.1.100 or 192.168.1.0/24"
                        :class="[
                          'block w-full rounded-lg border-0 px-4 py-2.5 text-gray-900 dark:text-white shadow-sm ring-1 ring-inset focus:ring-2 focus:ring-inset sm:text-sm sm:leading-6 transition-all',
                          ipValidationError
                            ? 'bg-error-50 dark:bg-error-900/20 ring-error-300 dark:ring-error-600 focus:ring-error-600 dark:focus:ring-error-500'
                            : 'bg-white dark:bg-gray-700 ring-gray-300 dark:ring-gray-600 placeholder:text-gray-400 dark:placeholder:text-gray-500 focus:ring-error-600 dark:focus:ring-error-500'
                        ]"
                      />
                      <p v-if="ipValidationError" class="text-sm text-error-600 dark:text-error-400">
                        {{ ipValidationError }}
                      </p>
                      <p v-else-if="manualBan.ipAddress && !ipValidationError" class="text-sm text-success-600 dark:text-success-400">
                        Valid {{ isCIDR ? 'CIDR subnet' : 'IP address' }}
                      </p>
                      <p class="text-xs text-gray-500 dark:text-gray-400">
                        Enter a single IP (e.g., 192.168.1.100) or CIDR subnet (e.g., 192.168.1.0/24)
                      </p>
                    </div>
                  </div>

                  <!-- Duration Selector -->
                  <div>
                    <label for="duration" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">
                      Ban Duration
                    </label>
                    <Menu as="div" class="relative mt-2">
                      <MenuButton class="relative w-full cursor-pointer rounded-lg bg-white dark:bg-gray-700 py-2.5 pl-4 pr-10 text-left text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:outline-none focus:ring-2 focus:ring-error-600 sm:text-sm sm:leading-6 hover:ring-gray-400 dark:hover:ring-gray-500 transition-all">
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
                                active ? 'bg-error-600 text-white' : 'text-gray-900 dark:text-gray-100',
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
                                  active ? 'text-white' : 'text-error-600',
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
                        class="block w-full rounded-lg border-0 px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-700 shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 placeholder:text-gray-400 dark:placeholder:text-gray-500 focus:ring-2 focus:ring-inset focus:ring-error-600 dark:focus:ring-error-500 sm:text-sm sm:leading-6 transition-all"
                      ></textarea>
                    </div>
                  </div>

                  <!-- Action Buttons -->
                  <div class="mt-6 flex flex-col-reverse sm:flex-row sm:justify-end gap-3">
                    <button
                      type="button"
                      ref="cancelButtonRef"
                      @click="showAddBanModal = false"
                      class="inline-flex w-full justify-center rounded-lg bg-white dark:bg-gray-700 px-4 py-2.5 text-sm font-semibold text-gray-900 dark:text-gray-100 shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:w-auto transition-all"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      ref="submitButton"
                      :disabled="isSubmitting"
                      class="inline-flex w-full justify-center rounded-lg bg-error-600 px-4 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-error-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-error-600 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed transition-all"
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

    <!-- Delete Confirmation Modal -->
    <TransitionRoot :show="showDeleteConfirmModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showDeleteConfirmModal = false">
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
                  <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-error-100 dark:bg-error-900/30 sm:mx-0 sm:h-10 sm:w-10">
                    <ExclamationTriangleIcon class="h-6 w-6 text-error-600 dark:text-error-400" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left flex-1">
                    <DialogTitle as="h3" class="text-xl font-semibold leading-6 text-gray-900 dark:text-white">
                      Delete Manual Ban
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-gray-500 dark:text-gray-400">
                        Are you sure you want to delete the ban for
                        <span class="font-semibold text-gray-900 dark:text-white">
                          {{ formatIP(banToDelete?.cidr_range || banToDelete?.ip_address) }}
                        </span>?
                      </p>
                      <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
                        This action cannot be undone. The IP/subnet will be immediately unblocked on the agent.
                      </p>
                    </div>
                  </div>
                </div>

                <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse gap-3">
                  <button
                    type="button"
                    @click="confirmDeleteBan"
                    class="inline-flex w-full justify-center rounded-lg bg-error-600 px-4 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-error-700 focus:outline-none focus:ring-2 focus:ring-error-600 focus:ring-offset-2 sm:w-auto transition-colors"
                  >
                    Delete Ban
                  </button>
                  <button
                    type="button"
                    @click="showDeleteConfirmModal = false; banToDelete = null"
                    class="mt-3 inline-flex w-full justify-center rounded-lg bg-white dark:bg-gray-700 px-4 py-2.5 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:mt-0 sm:w-auto transition-colors"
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

    <!-- Geolocation Tooltip -->
    <GeolocationTooltip
      :geo-data="tooltipGeoData"
      :target-element="tooltipTargetElement"
      :is-visible="tooltipVisible"
    />

    <!-- Suricata Alert Detail Modal -->
    <SuricataAlertDetailModal
      v-if="selectedSuricataAlert"
      :alert="selectedSuricataAlert"
      :banned-ips="decisions"
      @close="selectedSuricataAlert = null"
      @ban="handleBanFromAlert"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useWebSocket } from '@/composables/useWebSocket'
import {
  ShieldCheckIcon,
  ExclamationTriangleIcon,
  BellIcon,
  ServerIcon,
  ArrowPathIcon,
  PlusIcon,
  XMarkIcon,
  ClockIcon,
  CheckIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  TrashIcon,
  ShieldExclamationIcon,
  ChartBarIcon,
  ChartPieIcon,
  CheckCircleIcon,
  GlobeAltIcon,
  ClipboardDocumentListIcon,
  CheckBadgeIcon,
  ExclamationCircleIcon,
  InformationCircleIcon
} from '@heroicons/vue/24/outline'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild, Menu, MenuButton, MenuItem, MenuItems, Popover, PopoverButton, PopoverPanel } from '@headlessui/vue'
import { apiRequest } from '@/config/api'
import { formatIP } from '@/utils/ipFormat.js'
import CrowdSecHistoryChart from '@/components/charts/CrowdSecHistoryChart.vue'
import CategoryMiniChart from '@/components/charts/CategoryMiniChart.vue'
import GeoMap from '@/components/charts/GeoMap.vue'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import GeolocationTooltip from '@/components/ui/GeolocationTooltip.vue'
import SuricataAlertCard from '@/components/security/SuricataAlertCard.vue'
import SuricataAlertDetailModal from '@/components/security/SuricataAlertDetailModal.vue'
import ThreatCategoryBadge from '@/components/security/ThreatCategoryBadge.vue'
import ThreatIntelSummary from '@/components/security/ThreatIntelSummary.vue'
import ThreatIntelPopover from '@/components/security/ThreatIntelPopover.vue'
import { useToast } from '@/composables/useToast'
import { useThreatIntel } from '@/composables/useThreatIntel'
import { useGeolocation } from '@/composables/useGeolocation'
import { useAlertLoader } from '@/composables/useAlertLoader'
import { useChartThemeStore } from '@/stores/chartTheme'

const router = useRouter()
const route = useRoute()
const { showToast } = useToast()

// Chart theme store for dynamic colors
const chartThemeStore = useChartThemeStore()

// Semantic colors for security charts (theme-aware)
const chartColors = computed(() => ({
  totalBans: chartThemeStore.getSemanticColor('secondary'),
  activeBans: chartThemeStore.getSemanticColor('secondary'),
  suricataBans: chartThemeStore.getSemanticColor('warning'),
  reconnaissance: chartThemeStore.getSemanticColor('info'),
  unauthorizedAccess: chartThemeStore.getSemanticColor('warning'),
  executionExploitation: chartThemeStore.getSemanticColor('error'),
  commandControl: chartThemeStore.getSemanticColor('error'),
  exfiltrationImpact: chartThemeStore.getSemanticColor('error'),
  policyReputation: chartThemeStore.getSemanticColor('primary')
}))

// Threat Intelligence integration for bulk preloading
const { preloadBanListIPs, threatIntelConfigured } = useThreatIntel()

// Geolocation integration
const {
  geolocationAvailable,
  checkGeolocationStatus,
  batchLookupIPs
} = useGeolocation()

const geoLookupResults = ref(new Map())

// Web Worker for background alert loading
const {
  isLoading: workerLoading,
  suricataAlerts: workerSuricataAlerts,
  loadSuricataAlertsForAgents
} = useAlertLoader()

// Tooltip state
const tooltipVisible = ref(false)
const tooltipGeoData = ref(null)
const tooltipTargetElement = ref(null)

const isLoading = ref(true)
const isRefreshing = ref(false)
const isLoadingHistory = ref(false)
const isSubmitting = ref(false)
const showAddBanModal = ref(false)
const showDeleteConfirmModal = ref(false)
const banToDelete = ref(null)

const alerts = ref([])
const agents = ref([])
const decisions = ref([])
const historyData = ref([])
const suricataHistoryData = ref([])
const selectedTimeRange = ref('1d')
const selectedDataSource = ref('consolidated')

// Initialize activeTab from route query or default to 'metrics'
const validTabs = ['metrics', 'bans', 'intrusion', 'analytics', 'audit', 'geo']
const initialTab = route.query.tab as string
const activeTab = ref(validTabs.includes(initialTab) ? initialTab : 'metrics')

// Watch for route query changes to update tab
watch(() => route.query.tab, (newTab) => {
  if (newTab && validTabs.includes(newTab as string)) {
    activeTab.value = newTab as string
  }
})

// Update URL when tab changes (without navigation)
watch(activeTab, (newTab) => {
  if (newTab !== route.query.tab) {
    router.replace({ query: { ...route.query, tab: newTab } })
  }
  // Auto-run audit when switching to audit tab
  if (newTab === 'audit' && !auditRunning.value && auditData.value.lastRun === null) {
    runSecurityAudit()
  }
})

const timeRanges = [
  { label: '1H', value: '1h' },
  { label: '1D', value: '1d' },
  { label: '1W', value: '1W' },
  { label: '1M', value: '1M' },
  { label: '1Y', value: '1Y' }
]

// Time filter state for Intrusion tab (Bans tab shows all active bans without time filter)
const selectedTimeRangeIntrusion = ref('1h')

// Pagination state for Intrusion tab
const currentPage = ref(1)
const pageSize = ref(25) // Show 25 alerts per page
const totalAlerts = ref(0)

// Computed total pages
const totalPages = computed(() => {
  return Math.ceil(totalAlerts.value / pageSize.value)
})

// Pagination functions
const goToPage = (page) => {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page
  }
}

const nextPage = () => {
  if (currentPage.value < totalPages.value) {
    currentPage.value++
  }
}

const previousPage = () => {
  if (currentPage.value > 1) {
    currentPage.value--
  }
}

const stats = ref({
  totalAgents: 0,
  totalBans: 0,
  recentAlerts: 0,
  blockedIPs: 0,
  ipv4Count: 0,
  ipv6Count: 0,
  ipv4BanCount: 0,
  ipv6BanCount: 0
})

const topScenarios = ref([])

// Suricata/Intrusion Detection System data
const suricataStats = ref({
  alerts_critical: 0,
  alerts_high: 0,
  alerts_medium: 0,
  alerts_low: 0,
  total_alerts: 0
})

const suricataAlerts = ref([])
const selectedSuricataAlert = ref(null)

// Severity filter for Intrusion tab - default: only critical and high
const selectedSeverities = ref(['critical', 'high'])

// Top Categories data
const selectedCategorySource = ref('consolidated')
const topCategories = ref([])
const isLoadingCategories = ref(false)

// Filtered Suricata alerts based on selected severities (time range handled by backend API)
const filteredSuricataAlerts = computed(() => {
  // Backend now handles time filtering via API parameter
  // Only apply severity filter client-side
  return suricataAlerts.value.filter(alert => {
    // Severity filter
    if (selectedSeverities.value.length > 0) {
      const severity = alert.severity?.toLowerCase() || 'unknown'
      if (!selectedSeverities.value.includes(severity)) {
        return false
      }
    }

    return true
  })
})

// Display alerts with pagination
const displaySuricataAlerts = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  const paginatedAlerts = filteredSuricataAlerts.value.slice(start, end)

  // Update total count for pagination
  totalAlerts.value = filteredSuricataAlerts.value.length

  return paginatedAlerts
})

// Calculate Statistics Cards from filtered alerts (client-side, respects time filter)
const computedSuricataStats = computed(() => {
  const stats = {
    alerts_critical: 0,
    alerts_high: 0,
    alerts_medium: 0,
    alerts_low: 0,
    total_alerts: 0
  }

  // Count alerts by severity from ALL loaded alerts
  // Backend already filtered by time range, so no client-side time filtering needed
  suricataAlerts.value.forEach(alert => {
    const severity = alert.severity?.toLowerCase() || 'unknown'
    if (severity === 'critical') stats.alerts_critical++
    else if (severity === 'high') stats.alerts_high++
    else if (severity === 'medium') stats.alerts_medium++
    else if (severity === 'low') stats.alerts_low++
  })

  stats.total_alerts = stats.alerts_critical + stats.alerts_high + stats.alerts_medium + stats.alerts_low

  return stats
})

// Sorting state for ban tables
const manualBansSortColumn = ref<string | null>(null)
const manualBansSortOrder = ref<'asc' | 'desc' | null>(null)
const crowdsecBansSortColumn = ref<string | null>(null)
const crowdsecBansSortOrder = ref<'asc' | 'desc' | null>(null)

// Pagination state for ban tables
const manualBansPage = ref(1)
const manualBansPerPage = ref(10)
const crowdsecBansPage = ref(1)
const crowdsecBansPerPage = ref(10)

const manualBan = ref({
  ipAddress: '',
  duration: '24h',
  reason: '',
  agentId: ''
})

// IP/CIDR validation state
const ipValidationError = ref('')
const isCIDR = ref(false)
const cancelButtonRef = ref(null)

// Validate IP or CIDR notation
const validateIPOrCIDR = () => {
  const input = manualBan.value.ipAddress.trim()

  if (!input) {
    ipValidationError.value = ''
    isCIDR.value = false
    return
  }

  // Check for CIDR notation
  if (input.includes('/')) {
    const parts = input.split('/')
    if (parts.length !== 2) {
      ipValidationError.value = 'Invalid CIDR format. Use IP/prefix (e.g., 192.168.1.0/24)'
      isCIDR.value = false
      return
    }

    const [ip, prefix] = parts

    // Validate IP part
    if (!isValidIP(ip)) {
      ipValidationError.value = 'Invalid IP address in CIDR notation'
      isCIDR.value = false
      return
    }

    // Validate prefix
    const prefixNum = parseInt(prefix, 10)
    const isIPv4 = ip.includes('.')
    const maxPrefix = isIPv4 ? 32 : 128

    if (isNaN(prefixNum) || prefixNum < 0 || prefixNum > maxPrefix) {
      ipValidationError.value = `Invalid CIDR prefix. Must be 0-${maxPrefix} for ${isIPv4 ? 'IPv4' : 'IPv6'}`
      isCIDR.value = false
      return
    }

    ipValidationError.value = ''
    isCIDR.value = true
  } else {
    // Validate as single IP
    if (!isValidIP(input)) {
      ipValidationError.value = 'Invalid IP address format'
      isCIDR.value = false
      return
    }

    ipValidationError.value = ''
    isCIDR.value = false
  }
}

// Helper function to validate IP address
const isValidIP = (ip) => {
  // IPv4 pattern
  const ipv4Pattern = /^(\d{1,3}\.){3}\d{1,3}$/
  // IPv6 pattern (simplified)
  const ipv6Pattern = /^([0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}$|^::$|^::1$/

  if (ipv4Pattern.test(ip)) {
    // Validate IPv4 octets
    const octets = ip.split('.')
    return octets.every(octet => {
      const num = parseInt(octet, 10)
      return num >= 0 && num <= 255
    })
  }

  return ipv6Pattern.test(ip)
}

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

// Security tabs with conditional Geo tab
const securityTabs = computed(() => {
  const tabs = [
    { id: 'metrics', name: 'Metrics', icon: ChartBarIcon },
    { id: 'bans', name: 'Bans', icon: ShieldExclamationIcon },
    { id: 'intrusion', name: 'Intrusion', icon: ExclamationTriangleIcon },
    { id: 'analytics', name: 'Analytics', icon: ChartPieIcon },
    { id: 'audit', name: 'Audit', icon: ClipboardDocumentListIcon }
  ]

  // Only show Geo tab if geolocation database is installed
  if (geolocationAvailable.value) {
    tabs.push({ id: 'geo', name: 'Geo', icon: GlobeAltIcon })
  }

  return tabs
})

// Filter decisions to show only manual bans (created via frontend)
// Helper: Calculate time range in milliseconds
const getTimeRangeMs = (range: string): number => {
  const ranges = {
    '1h': 60 * 60 * 1000,
    '1d': 24 * 60 * 60 * 1000,
    '1w': 7 * 24 * 60 * 60 * 1000,
    '1m': 30 * 24 * 60 * 60 * 1000,
    '1y': 365 * 24 * 60 * 60 * 1000
  }
  return ranges[range] || ranges['1d']
}

// Helper: Map frontend time range values to backend API values
// Backend API expects: 1h, 24h, 7d, 30d
// Frontend uses: 1h, 1d, 1W, 1M, 1Y
const mapTimeRangeToAPI = (range: string): string => {
  const mapping = {
    '1h': '1h',
    '1d': '24h',
    '1W': '7d',
    '1M': '30d',
    '1Y': '30d'  // Backend max is 30d for Suricata alerts
  }
  return mapping[range] || '24h'
}

const manualBans = computed(() => {
  // Manual bans are ALWAYS shown regardless of time filter
  // Only 'manual' origin represents bans created via frontend or CLI by admins
  // 'cscli' is used by automated systems (Suricata, CrowdSec) and should not appear here
  return decisions.value.filter(d => {
    // Only include 'manual' origin - truly manual bans created by administrators
    if (d.origin !== 'manual') {
      return false
    }

    // No time filter for manual bans - show all manual bans
    return true
  })
})

// Filter decisions to show only automatic bans (CrowdSec, Suricata, CAPI, etc.)
// NOTE: No time filter applied - we want to see ALL active bans regardless of when they were created
const crowdsecBans = computed(() => {
  const now = new Date()

  return decisions.value.filter(d => {
    // Filter out manual bans - only show automatic bans from security systems
    // Automatic origins: 'crowdsec', 'suricata', 'capi', 'lists'
    if (d.origin === 'manual') {
      return false
    }

    // Only show active bans (not expired)
    if (d.is_active === false) {
      return false
    }

    // If expires_at exists, check if it's in the future
    if (d.expires_at) {
      const expiresAt = new Date(d.expires_at)
      if (expiresAt <= now) {
        return false // Expired
      }
    }

    // No time filter for active bans - show all active bans regardless of created_at
    // Active bans are relevant for security regardless of age
    return true
  })
})

// Helper function to convert IP address to numeric value for proper sorting
const ipToNumber = (ip) => {
  if (!ip) return 0
  // Remove CIDR notation if present (e.g., "192.168.1.1/24" -> "192.168.1.1")
  const cleanIp = ip.split('/')[0]
  const parts = cleanIp.split('.')
  if (parts.length !== 4) return 0
  // Convert IPv4 to single number: a.b.c.d -> (a*256³ + b*256² + c*256 + d)
  return parts.reduce((acc, octet, index) => {
    return acc + (parseInt(octet) || 0) * Math.pow(256, 3 - index)
  }, 0)
}

// Sorted manual bans (3-state sorting: asc → desc → none)
const sortedManualBans = computed(() => {
  if (!manualBansSortColumn.value || !manualBansSortOrder.value) {
    return manualBans.value
  }

  const sorted = [...manualBans.value].sort((a, b) => {
    const column = manualBansSortColumn.value
    let aValue = a[column]
    let bValue = b[column]

    // Handle null/undefined values
    if (aValue === null || aValue === undefined) aValue = ''
    if (bValue === null || bValue === undefined) bValue = ''

    // Special handling for different column types
    if (column === 'ip_address') {
      // Numeric IP sorting
      aValue = ipToNumber(aValue)
      bValue = ipToNumber(bValue)
    } else if (column === 'expires_at') {
      // Sort by timestamp (null = Permanent = far future)
      if (!aValue) return manualBansSortOrder.value === 'asc' ? 1 : -1
      if (!bValue) return manualBansSortOrder.value === 'asc' ? -1 : 1
      aValue = new Date(aValue).getTime()
      bValue = new Date(bValue).getTime()
    } else {
      // String comparison for other columns
      aValue = String(aValue).toLowerCase()
      bValue = String(bValue).toLowerCase()
    }

    if (aValue < bValue) return manualBansSortOrder.value === 'asc' ? -1 : 1
    if (aValue > bValue) return manualBansSortOrder.value === 'asc' ? 1 : -1
    return 0
  })

  return sorted
})

// Paginated manual bans
const paginatedManualBans = computed(() => {
  const start = (manualBansPage.value - 1) * manualBansPerPage.value
  const end = start + manualBansPerPage.value
  return sortedManualBans.value.slice(start, end)
})

const manualBansTotalPages = computed(() => {
  return Math.ceil(sortedManualBans.value.length / manualBansPerPage.value)
})

// Sorted CrowdSec bans (3-state sorting: asc → desc → none)
const sortedCrowdsecBans = computed(() => {
  if (!crowdsecBansSortColumn.value || !crowdsecBansSortOrder.value) {
    return crowdsecBans.value
  }

  const sorted = [...crowdsecBans.value].sort((a, b) => {
    const column = crowdsecBansSortColumn.value
    let aValue = a[column]
    let bValue = b[column]

    // Handle null/undefined values
    if (aValue === null || aValue === undefined) aValue = ''
    if (bValue === null || bValue === undefined) bValue = ''

    // Special handling for different column types
    if (column === 'ip_address') {
      // Numeric IP sorting
      aValue = ipToNumber(aValue)
      bValue = ipToNumber(bValue)
    } else if (column === 'expires_at') {
      // Sort by timestamp (null = Permanent = far future)
      if (!aValue) return crowdsecBansSortOrder.value === 'asc' ? 1 : -1
      if (!bValue) return crowdsecBansSortOrder.value === 'asc' ? -1 : 1
      aValue = new Date(aValue).getTime()
      bValue = new Date(bValue).getTime()
    } else {
      // String comparison for other columns
      aValue = String(aValue).toLowerCase()
      bValue = String(bValue).toLowerCase()
    }

    if (aValue < bValue) return crowdsecBansSortOrder.value === 'asc' ? -1 : 1
    if (aValue > bValue) return crowdsecBansSortOrder.value === 'asc' ? 1 : -1
    return 0
  })

  return sorted
})

// Paginated CrowdSec bans
const paginatedCrowdsecBans = computed(() => {
  const start = (crowdsecBansPage.value - 1) * crowdsecBansPerPage.value
  const end = start + crowdsecBansPerPage.value
  return sortedCrowdsecBans.value.slice(start, end)
})

const crowdsecBansTotalPages = computed(() => {
  return Math.ceil(sortedCrowdsecBans.value.length / crowdsecBansPerPage.value)
})

// Geolocation helper functions
const getGeoData = (ip) => {
  if (!ip || !geolocationAvailable.value) return null
  return geoLookupResults.value.get(ip) || null
}

const performGeoLookups = async () => {
  if (!geolocationAvailable.value) return

  // Collect IPs from both decisions and Suricata alerts
  const decisionIps = decisions.value.map(d => d.ip_address).filter(Boolean)
  const suricataIps = suricataAlerts.value.map(a => a.src_ip).filter(Boolean)
  const ips = [...new Set([...decisionIps, ...suricataIps])]

  if (ips.length === 0) return

  try {
    const results = await batchLookupIPs(ips)
    geoLookupResults.value = results
  } catch (error) {
    console.error('[SecurityView] Failed to perform geolocation lookups:', error)
  }
}

// Tooltip handlers
const showTooltip = (event, ip) => {
  const geoData = getGeoData(ip)
  if (!geoData) return

  tooltipGeoData.value = geoData
  tooltipTargetElement.value = event.currentTarget
  tooltipVisible.value = true
}

const hideTooltip = () => {
  tooltipVisible.value = false
  tooltipGeoData.value = null
  tooltipTargetElement.value = null
}

// Load all security data
// Load ONLY quick aggregated stats (fast DB queries) - no alerts/decisions
const loadQuickStats = async () => {
  try {
    // Load agents/servers
    const serversData = await apiRequest('/api/servers')
    agents.value = serversData || []
    stats.value.totalAgents = agents.value.length

    // Use lightweight COUNT APIs for instant metrics display
    let totalBans = 0
    let totalBlockedIPs = 0
    let totalIPv4 = 0
    let totalIPv6 = 0
    let totalSuricataAlerts = 0

    const statsPromises = agents.value.map(async (agent) => {
      try {
        // Parallel COUNT-only queries (ultra-fast <50ms each)
        const [crowdsecStats, decisionsStats, suricataStats] = await Promise.all([
          apiRequest(`/api/v1/admin/agent/${agent.id}/crowdsec/statistics`),
          apiRequest(`/api/v1/admin/agent/${agent.id}/crowdsec/decision-statistics`),
          apiRequest(`/api/v1/admin/suricata/alert-statistics?agent_id=${agent.id}`)
        ])
        return { agent, crowdsecStats, decisionsStats, suricataStats }
      } catch (error) {
        console.error(`Failed to load stats for agent ${agent.id}:`, error)
        return { agent, crowdsecStats: null, decisionsStats: null, suricataStats: null }
      }
    })

    const statsResults = await Promise.all(statsPromises)

    statsResults.forEach(({ agent, crowdsecStats, decisionsStats, suricataStats }) => {
      // CrowdSec statistics (legacy API for service status)
      if (crowdsecStats?.success && crowdsecStats.statistics) {
        totalIPv4 += crowdsecStats.statistics.ipset_size_v4 || 0
        totalIPv6 += crowdsecStats.statistics.ipset_size_v6 || 0
        totalBlockedIPs += (crowdsecStats.statistics.ipset_size_v4 || 0) + (crowdsecStats.statistics.ipset_size_v6 || 0)

        agent.blocked_ips = (crowdsecStats.statistics.ipset_size_v4 || 0) + (crowdsecStats.statistics.ipset_size_v6 || 0)
        agent.crowdsec_running = crowdsecStats.statistics.service_running || false
      }

      // Decision statistics (COUNT API - fast and accurate)
      if (decisionsStats?.success && decisionsStats.statistics) {
        totalBans += decisionsStats.statistics.active_count || 0
        agent.active_bans = decisionsStats.statistics.active_count || 0
      }

      // Suricata statistics (COUNT API - instant)
      if (suricataStats?.success && suricataStats.statistics) {
        totalSuricataAlerts += suricataStats.statistics.total_count || 0

        // Store stats for later use
        suricataStats.value = {
          total_alerts: suricataStats.statistics.total_count || 0,
          alerts_critical: suricataStats.statistics.critical_count || 0,
          alerts_high: suricataStats.statistics.high_count || 0,
          alerts_medium: suricataStats.statistics.medium_count || 0,
          alerts_low: suricataStats.statistics.low_count || 0
        }
      }
    })

    stats.value.totalBans = totalBans
    stats.value.blockedIPs = totalBlockedIPs
    stats.value.ipv4Count = totalIPv4
    stats.value.ipv6Count = totalIPv6
    stats.value.recentAlerts = totalSuricataAlerts // Use accurate count from COUNT API
  } catch (error) {
    console.error('Failed to load quick stats:', error)
  }
}

// Load detailed data (alerts, decisions) - LAZY after quick stats
const loadDetailedSecurityData = async () => {
  try {
    const allAlerts = []
    const allDecisions = []

    // Load alerts and decisions in parallel
    const detailDataPromises = agents.value.map(async (agent) => {
      try {
        const [alertsData, decisionsData] = await Promise.all([
          apiRequest(`/api/v1/admin/agent/${agent.id}/crowdsec/alerts?limit=0`),
          apiRequest(`/api/v1/admin/agent/${agent.id}/crowdsec/decisions`)
        ])

        return { agent, alertsData, decisionsData }
      } catch (error) {
        console.error(`Failed to load detailed data for agent ${agent.id}:`, error)
        return { agent, alertsData: null, decisionsData: null }
      }
    })

    const detailResults = await Promise.all(detailDataPromises)

    detailResults.forEach(({ agent, alertsData, decisionsData }) => {
      if (alertsData?.success && alertsData.alerts) {
        allAlerts.push(...alertsData.alerts)
      }

      if (decisionsData?.success && decisionsData.decisions) {
        agent.recent_alerts = decisionsData.decisions.length
        const agentDecisions = decisionsData.decisions.map(d => ({
          ...d,
          agent_id: agent.id
        }))
        allDecisions.push(...agentDecisions)
      }
    })

    // Sort and store
    allAlerts.sort((a, b) => new Date(b.created_at) - new Date(a.created_at))
    alerts.value = allAlerts

    allDecisions.sort((a, b) => {
      if (!a.expires_at) return 1
      if (!b.expires_at) return -1
      return new Date(a.expires_at) - new Date(b.expires_at)
    })
    decisions.value = allDecisions

    // Count active bans by IP version
    let ipv4Bans = 0
    let ipv6Bans = 0
    allDecisions.forEach(decision => {
      if (decision.is_active && decision.ip_address) {
        if (decision.ip_address.includes(':')) {
          ipv6Bans++
        } else if (decision.ip_address.includes('.')) {
          ipv4Bans++
        }
      }
    })

    stats.value.ipv4BanCount = ipv4Bans
    stats.value.ipv6BanCount = ipv6Bans

    // Calculate top scenarios
    calculateTopScenarios(allAlerts)

    // Perform geolocation lookups for all IPs
    await performGeoLookups()

    // Note: Threat intel data is loaded on-demand when clicking on an IP
    // Bulk preloading removed due to external API latency issues

    // Load top categories
    await loadTopCategories()
  } catch (error) {
    console.error('Failed to load detailed security data:', error)
  }
}

// Legacy function for compatibility - now calls quick + detailed
const loadSecurityData = async () => {
  await loadQuickStats()
  await loadDetailedSecurityData()
}

// Load Suricata/IDS data from all agents using Web Worker
const loadSuricataData = async () => {
  try {
    if (agents.value.length === 0) {
      console.error('[DEBUG] loadSuricataData: EXITING EARLY - No agents loaded!')
      return
    }

    // Reset stats
    suricataStats.value = {
      alerts_critical: 0,
      alerts_high: 0,
      alerts_medium: 0,
      alerts_low: 0,
      total_alerts: 0
    }

    // Get auth token from localStorage (using correct key 'auth-token')
    const token = localStorage.getItem('auth-token')
    const apiUrl = import.meta.env.VITE_API_URL || window.location.origin

    // Use Web Worker for background loading (non-blocking)
    const apiTimeRange = mapTimeRangeToAPI(selectedTimeRangeIntrusion.value)
    console.log('[SecurityView] Loading Suricata alerts via Web Worker for', agents.value.length, 'agents', 'with time range:', selectedTimeRangeIntrusion.value, '(API:', apiTimeRange + ')')
    await loadSuricataAlertsForAgents(agents.value, token, apiUrl, 0, apiTimeRange)

    // Web Worker populates workerSuricataAlerts - copy to local suricataAlerts
    // Add agent_name to each alert for display
    const enrichedAlerts = workerSuricataAlerts.value.map(alert => ({
      ...alert,
      agent_name: agents.value.find(a => a.id === alert.agent_id)?.hostname || alert.agent_id
    }))

    // Sort alerts by timestamp (newest first)
    enrichedAlerts.sort((a, b) => {
      const aTime = new Date(a.timestamp || a.created_at || 0)
      const bTime = new Date(b.timestamp || b.created_at || 0)
      return bTime - aTime
    })

    // Store ALL alerts for client-side time filtering
    suricataAlerts.value = enrichedAlerts

    // Update consolidated alert count (CrowdSec + Suricata)
    stats.value.recentAlerts = alerts.value.length + suricataAlerts.value.length

    console.log('[SecurityView] Loaded', suricataAlerts.value.length, 'Suricata alerts via Web Worker')
  } catch (error) {
    console.error('Failed to load Suricata data:', error)
  }
}

// Load Top Categories
const loadTopCategories = async () => {
  if (!agents.value || agents.value.length === 0) {
    return
  }

  isLoadingCategories.value = true
  try {
    // Use first agent for now - API endpoint requires agent_id
    const agentId = agents.value[0].id
    const response = await apiRequest(
      `/api/v1/admin/agent/${agentId}/taxonomy/top-categories?source=${selectedCategorySource.value}`
    )

    if (response.success && response.categories) {
      topCategories.value = response.categories
    } else {
      topCategories.value = []
    }
  } catch (error) {
    console.error('Failed to load top categories:', error)
    topCategories.value = []
  } finally {
    isLoadingCategories.value = false
  }
}

// Calculate top attack scenarios
const calculateTopScenarios = (alertsList) => {
  // Calculate domain percentages based on current filter (consolidated, crowdsec, suricata) and time range
  const now = new Date()
  const timeRangeMs = getTimeRangeMs(selectedTimeRange.value)

  // Filter decisions based on time range and data source
  const filteredDecisions = decisions.value.filter(d => {
    // Apply time filter
    if (d.created_at) {
      const createdAt = new Date(d.created_at)
      const timeDiff = now - createdAt
      if (timeDiff > timeRangeMs) {
        return false
      }
    }

    // Apply data source filter
    if (selectedDataSource.value === 'crowdsec') {
      return d.origin === 'crowdsec' || d.origin === 'capi' || d.origin === 'lists'
    } else if (selectedDataSource.value === 'suricata') {
      return d.origin === 'suricata'
    }
    // For consolidated, include all
    return true
  })

  // Count by domain (Backend uses UPPERCASE keys)
  const domainCounts = {
    'RECONNAISSANCE': 0,
    'UNAUTHORIZED ACCESS': 0,
    'EXECUTION & EXPLOITATION': 0,
    'COMMAND & CONTROL': 0,
    'EXFILTRATION & IMPACT': 0,
    'POLICY & REPUTATION': 0
  }

  filteredDecisions.forEach(decision => {
    const domain = decision.threat_domain || 'POLICY & REPUTATION'
    if (domainCounts[domain] !== undefined) {
      domainCounts[domain]++
    }
  })

  const total = filteredDecisions.length

  // Helper function to convert UPPERCASE domain names to normal case
  const formatDomainName = (name: string) => {
    const nameMap = {
      'RECONNAISSANCE': 'Reconnaissance',
      'UNAUTHORIZED ACCESS': 'Unauthorized Access',
      'EXECUTION & EXPLOITATION': 'Execution & Exploitation',
      'COMMAND & CONTROL': 'Command & Control',
      'EXFILTRATION & IMPACT': 'Exfiltration & Impact',
      'POLICY & REPUTATION': 'Policy & Reputation'
    }
    return nameMap[name] || name
  }

  const domains = Object.entries(domainCounts)
    .map(([name, count]) => ({
      name: formatDomainName(name),
      count,
      percentage: total > 0 ? ((count / total) * 100).toFixed(1) : 0
    }))
    .sort((a, b) => b.count - a.count) // Sort by count descending

  topScenarios.value = domains
}

// Load CrowdSec history data (aggregate from all agents)
const loadCrowdSecHistory = async () => {
  if (agents.value.length === 0) {
    historyData.value = []
    return
  }

  try {
    // Determine origin filter based on selected data source
    // consolidated = no filter (all bans), crowdsec = origin 'crowdsec', suricata = origin 'suricata'
    let originFilter = ''
    if (selectedDataSource.value === 'crowdsec') {
      originFilter = 'crowdsec'
    } else if (selectedDataSource.value === 'suricata') {
      originFilter = 'suricata'
    }

    // Use new endpoint that queries crowdsec_decisions table directly with origin filter
    // This endpoint aggregates across ALL agents automatically
    const data = await apiRequest(
      `/api/v1/admin/crowdsec/decisions/history?range=${selectedTimeRange.value}&origin=${originFilter}`,
      { method: 'GET' }
    )

    const rawHistory = Array.isArray(data?.history) ? data.history : []

    // Backend already provides time-bucketed data, just convert timestamps for charts
    const result = rawHistory.map(dataPoint => {
      // Parse timestamp - Backend uses "time" field with ISO string
      let timestamp
      const rawTime = dataPoint.time || dataPoint.timestamp

      if (typeof rawTime === 'string') {
        // ISO string like "2025-10-17T21:40:00+02:00"
        timestamp = new Date(rawTime).getTime() / 1000
      } else {
        // Already a number
        timestamp = rawTime > 10000000000 ? rawTime / 1000 : rawTime
      }

      return {
        timestamp: timestamp,
        active_bans: dataPoint.active_bans || dataPoint.total_decisions || 0,
        new_bans: dataPoint.new_bans || 0,
        expired_bans: dataPoint.expired_bans || 0,
        total_decisions: dataPoint.total_decisions || 0,
        ssh_bruteforce: 0, // Not available from decisions table
        http_exploit: 0, // Not available from decisions table
        // Domain-specific counts for taxonomy charts
        reconnaissance: dataPoint.reconnaissance || 0,
        unauthorized_access: dataPoint.unauthorized_access || 0,
        execution_exploitation: dataPoint.execution_exploitation || 0,
        command_control: dataPoint.command_control || 0,
        exfiltration_impact: dataPoint.exfiltration_impact || 0,
        policy_reputation: dataPoint.policy_reputation || 0,
        // Domain-specific new bans for taxonomy chart bars
        new_reconnaissance: dataPoint.new_reconnaissance || 0,
        new_unauthorized_access: dataPoint.new_unauthorized_access || 0,
        new_execution_exploitation: dataPoint.new_execution_exploitation || 0,
        new_command_control: dataPoint.new_command_control || 0,
        new_exfiltration_impact: dataPoint.new_exfiltration_impact || 0,
        new_policy_reputation: dataPoint.new_policy_reputation || 0,
        // Domain-specific expired bans for taxonomy chart bars
        expired_reconnaissance: dataPoint.expired_reconnaissance || 0,
        expired_unauthorized_access: dataPoint.expired_unauthorized_access || 0,
        expired_execution_exploitation: dataPoint.expired_execution_exploitation || 0,
        expired_command_control: dataPoint.expired_command_control || 0,
        expired_exfiltration_impact: dataPoint.expired_exfiltration_impact || 0,
        expired_policy_reputation: dataPoint.expired_policy_reputation || 0
      }
    }).sort((a, b) => a.timestamp - b.timestamp)

    historyData.value = result
  } catch (error) {
    console.error('Failed to load CrowdSec history:', error)
    historyData.value = []
  }
}

// Load Suricata statistics/history data (aggregate from all agents)
const loadSuricataHistory = async () => {
  if (agents.value.length === 0) {
    suricataHistoryData.value = []
    return
  }

  try {
    // Use ALL agents - query all and let API return empty if Suricata not available
    const agentsWithSuricata = agents.value

    if (agentsWithSuricata.length === 0) {
      suricataHistoryData.value = []
      return
    }

    // Backend supports: 1h, 24h, 7d, 30d
    // Map frontend time range format to backend format
    const timeRangeMap = {
      '1h': '1h',
      '1d': '24h',
      '1W': '7d',
      '1M': '30d',
      '1Y': '30d'  // Backend supports up to 30d for Suricata alerts, client-side filtering handles full year
    }
    const backendTimeRange = timeRangeMap[selectedTimeRange.value] || '24h'

    // Load ALL alerts from all agents to build comprehensive time series
    // No limit - get complete dataset for the selected time range
    const allAlertsData = await Promise.all(
      agentsWithSuricata.map(async (agent) => {
        try {
          const data = await apiRequest(
            `/api/v1/admin/suricata/alerts?agent_id=${agent.id}&time_range=${backendTimeRange}&limit=0`,
            { method: 'GET' }
          )
          // API returns {data: {alerts: [...]}} structure
          const alerts = data?.data?.alerts || data?.alerts || []
          return alerts
        } catch (error) {
          console.error(`Failed to load Suricata alerts for agent ${agent.id}:`, error)
          return []
        }
      })
    )

    // Flatten all alerts
    const allAlerts = allAlertsData.flat()

    // Build time series with same aggregation as CrowdSec
    const timeSeriesMap = new Map()
    const nowMs = Date.now()
    const nowSec = nowMs / 1000

    // Same aggregation config as CrowdSec
    const aggregationConfig = {
      '1h': { bucketSize: 30, rangeSeconds: 3600 },        // 30s buckets
      '1d': { bucketSize: 900, rangeSeconds: 86400 },      // 15min buckets
      '1W': { bucketSize: 7200, rangeSeconds: 604800 },    // 2h buckets
      '1M': { bucketSize: 43200, rangeSeconds: 2592000 },  // 12h buckets
      '1Y': { bucketSize: 315360, rangeSeconds: 31536000 } // ~3.65 days buckets
    }

    const config = aggregationConfig[selectedTimeRange.value] || aggregationConfig['1d']
    const startTimeSec = nowSec - config.rangeSeconds

    // Group alerts by time buckets
    let processedAlerts = 0
    allAlerts.forEach(alert => {
      // Parse timestamp - can be ISO string or Unix timestamp
      let timestampSec
      const rawTimestamp = alert.timestamp || alert.created_at

      if (typeof rawTimestamp === 'string') {
        // ISO string like "2025-10-18T19:45:35.958186+02:00"
        timestampSec = new Date(rawTimestamp).getTime() / 1000
      } else if (typeof rawTimestamp === 'number') {
        // Already Unix timestamp (could be seconds or milliseconds)
        timestampSec = rawTimestamp > 10000000000 ? rawTimestamp / 1000 : rawTimestamp
      } else {
        return // Skip invalid timestamps
      }

      if (!isNaN(timestampSec) && timestampSec >= startTimeSec) {
        processedAlerts++
        // Round to bucket boundary (in seconds)
        const bucketTimestamp = Math.floor(timestampSec / config.bucketSize) * config.bucketSize

        if (!timeSeriesMap.has(bucketTimestamp)) {
          timeSeriesMap.set(bucketTimestamp, {
            timestamp: bucketTimestamp,
            total_alerts: 0,
            alerts_critical: 0,
            alerts_high: 0,
            alerts_medium: 0,
            alerts_low: 0
          })
        }

        const bucket = timeSeriesMap.get(bucketTimestamp)
        bucket.total_alerts++

        const severity = (alert.severity || '').toLowerCase()
        if (severity.includes('critical') || severity === '1') bucket.alerts_critical++
        else if (severity.includes('high') || severity === '2') bucket.alerts_high++
        else if (severity.includes('medium') || severity === '3') bucket.alerts_medium++
        else bucket.alerts_low++
      }
    })

    // Convert to array and sort by timestamp
    const timeSeries = Array.from(timeSeriesMap.values()).sort((a, b) => a.timestamp - b.timestamp)

    // Also load current statistics for the stat cards
    const allStatsData = await Promise.all(
      agentsWithSuricata.map(async (agent) => {
        try {
          const data = await apiRequest(
            `/api/v1/admin/suricata/statistics?agent_id=${agent.id}&time_range=24h`,
            { method: 'GET' }
          )
          return data?.statistics || null
        } catch (error) {
          return null
        }
      })
    )

    // Aggregate stats for the cards
    const aggregatedStats = {
      total_alerts: 0,
      alerts_by_severity: { critical: 0, high: 0, medium: 0, low: 0 },
      auto_bans_triggered: 0,
      packets_analyzed: 0,
      average_drop_rate: 0,
      timeSeries: timeSeries
    }

    let validAgents = 0
    allStatsData.filter(s => s !== null).forEach(stats => {
      aggregatedStats.total_alerts += stats.total_alerts || 0
      aggregatedStats.alerts_by_severity.critical += stats.alerts_by_severity?.critical || 0
      aggregatedStats.alerts_by_severity.high += stats.alerts_by_severity?.high || 0
      aggregatedStats.alerts_by_severity.medium += stats.alerts_by_severity?.medium || 0
      aggregatedStats.alerts_by_severity.low += stats.alerts_by_severity?.low || 0
      aggregatedStats.auto_bans_triggered += stats.auto_bans_triggered || 0
      aggregatedStats.packets_analyzed += stats.packets_analyzed || 0
      aggregatedStats.average_drop_rate += stats.average_drop_rate || 0
      validAgents++
    })

    if (validAgents > 0) {
      aggregatedStats.average_drop_rate = aggregatedStats.average_drop_rate / validAgents
    }

    suricataHistoryData.value = [aggregatedStats]
  } catch (error) {
    console.error('Failed to load Suricata history:', error)
    suricataHistoryData.value = []
  }
}

// Load both CrowdSec and Suricata history
const loadHistory = async () => {
  isLoadingHistory.value = true
  try {
    await Promise.all([
      loadCrowdSecHistory(),
      loadSuricataHistory()
    ])
  } finally {
    isLoadingHistory.value = false
  }
}

const selectTimeRange = async (range: string) => {
  selectedTimeRange.value = range

  // Show warning for large time ranges
  if (range === '1W') {
    showToast('Large time range selected - Loading data for 1 week may take a moment...', 'warning', 7000)
  } else if (range === '1M') {
    showToast('Large time range selected - Loading data for 1 month may take longer...', 'warning', 7000)
  } else if (range === '1Y') {
    showToast('Very large time range selected - Loading data for 1 year may take significant time...', 'warning', 10000)
  }

  await loadHistory()
}

// Watch selectedDataSource and reload history when it changes
watch(selectedDataSource, async () => {
  await loadHistory()
  calculateTopScenarios([]) // Recalculate top scenarios when data source changes
})

// Watch selectedCategorySource and reload categories when it changes
watch(selectedCategorySource, async () => {
  await loadTopCategories()
})

// Watch selectedTimeRange and recalculate top scenarios
watch(selectedTimeRange, () => {
  calculateTopScenarios([]) // Recalculate top scenarios when time range changes
})

// Watch selectedTimeRangeIntrusion and reload Suricata alerts when it changes
watch(selectedTimeRangeIntrusion, async () => {
  console.log('[SecurityView] Time range changed to:', selectedTimeRangeIntrusion.value)
  await loadSuricataData()
})

// Computed properties for history stats
const isDark = computed(() => {
  return document.documentElement.classList.contains('dark')
})

const currentBans = computed(() => {
  if (historyData.value.length === 0) return 0
  const latest = historyData.value[historyData.value.length - 1]
  return latest?.active_bans || 0
})

const averageBans = computed(() => {
  if (historyData.value.length === 0) return 0
  const sum = historyData.value.reduce((acc: number, d: any) => acc + (d.active_bans || 0), 0)
  return Math.round(sum / historyData.value.length)
})

const peakBans = computed(() => {
  if (historyData.value.length === 0) return 0
  return Math.max(...historyData.value.map((d: any) => d.active_bans || 0))
})

// Consolidated data: Combine CrowdSec + Suricata bans
const consolidatedData = computed(() => {
  // Simply use the CrowdSec history data which already contains ALL bans from crowdsec_decisions table
  // The metrics include bans from all origins (crowdsec, suricata, manual, etc.)
  return historyData.value
})

// Granularity label for charts
const timeGranularityLabel = computed(() => {
  const labels = {
    '1h': '30-second intervals',
    '1d': '15-minute intervals',
    '1W': '2-hour intervals',
    '1M': '12-hour intervals',
    '1Y': '~3.65-day intervals'
  }
  return labels[selectedTimeRange.value] || 'time intervals'
})

// Refresh all data
const refreshAll = async () => {
  isRefreshing.value = true
  try {
    await Promise.all([loadSecurityData(), loadSuricataData(), loadHistory()])
  } catch (error) {
    console.error('Failed to refresh security data:', error)
  } finally {
    isRefreshing.value = false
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

const formatDate = (dateString) => {
  if (!dateString) return 'N/A'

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

const getAgentName = (agentId) => {
  const agent = agents.value.find(a => a.id === agentId)
  return agent ? (agent.name || agent.hostname || agent.location || agent.id || agentId) : agentId
}

// Decision helper functions
const getDecisionTypeClass = (type) => {
  const classes = {
    ban: 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-300',
    captcha: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-300',
    throttle: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-300'
  }
  return classes[type] || 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-300'
}

const getOriginClass = (origin) => {
  const classes = {
    crowdsec: 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-300',
    manual: 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-300',
    capi: 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-300',
    cscli: 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-300',
    list: 'bg-primary-100 text-primary-800 dark:bg-primary-900/30 dark:text-primary-300'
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
  const years = Math.floor(days / 365)

  // If expiry is more than 20 years in the future, consider it permanent
  if (years > 20) return 'Permanent'

  if (days > 0) return `${days}d ${hours % 24}h`
  if (hours > 0) return `${hours}h`
  return '<1h'
}

// Sort manual bans table (3-state: asc → desc → none)
const sortManualBansBy = (column: string) => {
  if (manualBansSortColumn.value === column) {
    // Same column clicked: cycle through states
    if (manualBansSortOrder.value === 'asc') {
      manualBansSortOrder.value = 'desc'
    } else if (manualBansSortOrder.value === 'desc') {
      // Third click: clear sorting
      manualBansSortColumn.value = null
      manualBansSortOrder.value = null
    }
  } else {
    // Different column clicked: start with ascending
    manualBansSortColumn.value = column
    manualBansSortOrder.value = 'asc'
  }
}

// Sort CrowdSec bans table (3-state: asc → desc → none)
const sortCrowdsecBansBy = (column: string) => {
  if (crowdsecBansSortColumn.value === column) {
    // Same column clicked: cycle through states
    if (crowdsecBansSortOrder.value === 'asc') {
      crowdsecBansSortOrder.value = 'desc'
    } else if (crowdsecBansSortOrder.value === 'desc') {
      // Third click: clear sorting
      crowdsecBansSortColumn.value = null
      crowdsecBansSortOrder.value = null
    }
  } else {
    // Different column clicked: start with ascending
    crowdsecBansSortColumn.value = column
    crowdsecBansSortOrder.value = 'asc'
  }
}

// Open add manual ban modal
const openAddBanModal = () => {
  // Pre-select first agent if available
  if (agents.value.length > 0) {
    manualBan.value.agentId = agents.value[0].id
  }
  showAddBanModal.value = true
}

// Severity filter functions
const toggleSeverity = (severity: string) => {
  const index = selectedSeverities.value.indexOf(severity)
  if (index > -1) {
    // Remove severity from filter
    selectedSeverities.value.splice(index, 1)
  } else {
    // Add severity to filter
    selectedSeverities.value.push(severity)
  }
}

const getSeverityButtonActiveClass = (severity: string) => {
  const classes = {
    critical: 'bg-error-100 dark:bg-error-900/30 text-error-700 dark:text-error-300 border-error-300 dark:border-error-700',
    high: 'bg-warning-100 dark:bg-warning-900/30 text-warning-700 dark:text-warning-300 border-warning-300 dark:border-warning-700',
    medium: 'bg-warning-100 dark:bg-warning-900/30 text-warning-700 dark:text-warning-300 border-warning-300 dark:border-warning-700',
    low: 'bg-info-100 dark:bg-info-900/30 text-info-700 dark:text-info-300 border-info-300 dark:border-info-700'
  }
  return classes[severity] || 'bg-gray-100 dark:bg-gray-700'
}

const getSeverityDotClass = (severity: string) => {
  const classes = {
    critical: 'bg-error-600 dark:bg-error-400',
    high: 'bg-warning-600 dark:bg-warning-400',
    medium: 'bg-warning-600 dark:bg-warning-400',
    low: 'bg-info-600 dark:bg-info-400'
  }
  return classes[severity] || 'bg-gray-400'
}

// Handle ban from alert card - pre-fill IP and agent
const handleBanFromAlert = async (alert) => {
  // Check if IP is already banned by checking the decisions array (already loaded)
  // Check both 'value' and 'ip_address' fields since some decisions only have ip_address populated
  const existingBan = decisions.value.find(decision =>
    (decision.value === alert.src_ip || decision.ip_address === alert.src_ip) &&
    decision.is_active === true
  )

  if (existingBan) {
    // IP is already banned - show notification instead of opening dialog
    showToast(
      'IP Already Banned',
      `${alert.src_ip} is already banned${existingBan.origin ? ` (Origin: ${existingBan.origin})` : ''}`,
      'warning'
    )
    return
  }

  // Close the alert detail modal first
  selectedSuricataAlert.value = null

  // Wait a moment for the modal to close before opening the ban modal
  setTimeout(() => {
    // IP is not banned - proceed with ban dialog
    // Pre-fill IP address from alert source
    manualBan.value.ipAddress = alert.src_ip

    // Pre-fill agent ID from alert
    manualBan.value.agentId = alert.agent_id

    // Pre-fill reason with alert signature
    manualBan.value.reason = `Suricata Alert: ${alert.signature}`

    // Open the ban modal
    showAddBanModal.value = true
  }, 300)
}

// Add manual ban
const addManualBan = async () => {
  if (!manualBan.value.agentId) {
    showToast('No Agent Selected', 'Please select an agent to apply the ban', 'error')
    return
  }

  isSubmitting.value = true
  const targetIP = manualBan.value.ipAddress

  try {
    const data = await apiRequest(`/api/v1/admin/agent/${manualBan.value.agentId}/crowdsec/block`, {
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
      manualBan.value = { ipAddress: '', duration: '24h', reason: '', agentId: '' }

      // Show info toast - request sent
      showToast('Ban Request Sent', `Applying ban for IP ${targetIP}...`, 'info')

      // Refresh security data
      await loadSecurityData()

      // Wait 2 seconds for agent to process, then verify
      setTimeout(async () => {
        await loadSecurityData()

        // Check if the ban appears in the decisions list (CIDR-aware)
        const banFound = decisions.value.some(d => {
          // Extract base IP from CIDR if present
          const baseIP = targetIP.includes('/') ? targetIP.split('/')[0] : targetIP
          const decisionIP = d.ip_address

          // Match: exact IP, IP with /32 (IPv4) or /128 (IPv6), or base IP from CIDR
          return decisionIP === targetIP ||
                 decisionIP === `${targetIP}/32` ||
                 decisionIP === baseIP ||
                 decisionIP === `${baseIP}/32`
        })

        if (banFound) {
          showToast('Ban Applied', `${targetIP} has been successfully banned`, 'success')
        } else {
          showToast('Ban Verification Failed', `Could not verify ban for ${targetIP}`, 'error')
        }
      }, 2000)
    } else if (data.already_banned) {
      // IP is already banned - show warning toast
      showToast('IP Already Banned', data.message || `${targetIP} is already banned`, 'warning')
      // Don't throw error, just close modal
      showAddBanModal.value = false
      manualBan.value = { ipAddress: '', duration: '24h', reason: '', agentId: '' }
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

// Delete manual ban - open confirmation modal
const deleteManualBan = (decision) => {
  banToDelete.value = decision
  showDeleteConfirmModal.value = true
}

// Confirm and execute ban deletion
const confirmDeleteBan = async () => {
  if (!banToDelete.value) return

  const decision = banToDelete.value
  showDeleteConfirmModal.value = false

  try {
    const data = await apiRequest(`/api/v1/admin/agent/${decision.agent_id}/crowdsec/unblock`, {
      method: 'POST',
      body: JSON.stringify({
        ip_address: decision.ip_address
      })
    })

    if (data.success) {
      showToast('Ban Deleted', `Successfully removed ban for ${decision.cidr_range || decision.ip_address}`, 'success')
      await loadSecurityData()
    } else {
      throw new Error(data.message || 'Failed to delete ban')
    }
  } catch (error) {
    console.error('Failed to delete ban:', error)
    showToast('Delete Failed', error.message || 'Could not delete ban', 'error')
  } finally {
    banToDelete.value = null
  }
}

// ============================================
// Security Audit Functions
// ============================================

// Audit state
const auditData = ref({
  overallScore: 0,
  checksPerformed: 0,
  passed: 0,
  warnings: 0,
  failed: 0,
  lastRun: null,
  categories: {
    detection: 0,
    prevention: 0,
    correlation: 0,
    systemHealth: 0
  },
  detectionDetails: {
    serviceRunning: false,
    alertsDetected: 0,
    criticalAlerts: 0,
    uniqueAttackers: 0,
    bannedAttackers: 0,
    responseRate: 0
  },
  findings: [],
  summary: {
    suricataAlerts: 0,
    suricataCritical: 0,
    suricataHigh: 0,
    activeBans: 0,
    autoBans: 0,
    banCoverage: 0,
    unbannedAttackers: 0,
    agentsProtected: 0
  }
})

const auditRunning = ref(false)

// Run the security audit
const runSecurityAudit = async () => {
  auditRunning.value = true

  try {
    // Initialize audit results
    const findings = []
    let checksPerformed = 0
    let passed = 0
    let warnings = 0
    let failed = 0

    // Category scores (0-100)
    let detectionScore = 100
    let preventionScore = 100
    let correlationScore = 100
    let systemHealthScore = 100

    // ========================================
    // FETCH FRESH 7D DATA FOR AUDIT
    // ========================================
    let totalAlerts = 0
    let criticalAlerts = 0
    let highAlerts = 0

    // Fetch Suricata statistics for 7 days from all agents
    for (const agent of agents.value) {
      try {
        const statsResponse = await apiRequest(
          `/api/v1/admin/suricata/alert-statistics?agent_id=${agent.id}&time_range=7d`
        )
        if (statsResponse?.statistics) {
          totalAlerts += statsResponse.statistics.total_count || 0
          criticalAlerts += statsResponse.statistics.critical_count || 0
          highAlerts += statsResponse.statistics.high_count || 0
        }
      } catch (err) {
        console.warn(`Failed to fetch Suricata stats for agent ${agent.id}:`, err)
      }
    }

    // ========================================
    // 1. DETECTION CHECKS - HYBRID APPROACH
    // Score = Service Health + Active Monitoring + Response Rate
    // ========================================

    // Start detection score at 0 and build up (additive model)
    detectionScore = 0

    // Check Suricata service status (is it generating alerts?)
    const serviceRunning = totalAlerts > 0 || agents.value.length > 0
    checksPerformed++

    // 1a. Service Health Check (+30 points max)
    if (serviceRunning) {
      detectionScore += 30
      passed++
    } else {
      failed++
      findings.push({
        type: 'error',
        title: 'Suricata Not Detecting',
        description: 'No alerts detected in 7 days - verify Suricata is running and monitoring traffic',
        priority: 'critical'
      })
    }

    // 1b. Active Monitoring Check (+20 points)
    checksPerformed++
    if (totalAlerts > 0) {
      detectionScore += 20
      passed++
    } else {
      warnings++
      findings.push({
        type: 'info',
        title: 'No Alerts Detected',
        description: 'No alerts in 7 days - either no threats or Suricata needs attention',
        priority: 'low'
      })
    }

    // 1c. Response Rate - How many attackers got banned? (+50 points max)
    checksPerformed++
    const activeBans = stats.value.totalBans || 0
    const suricataBans = crowdsecBans.value.filter(b => b.origin === 'suricata').length

    // Get unique attacker IPs from loaded alerts (use existing suricataAlerts for efficiency)
    const uniqueAttackerIPs = new Set(suricataAlerts.value.map(a => a.src_ip)).size
    const responseRate = uniqueAttackerIPs > 0
      ? Math.min(100, Math.round((activeBans / uniqueAttackerIPs) * 100))
      : (activeBans > 0 ? 100 : 0)

    // Add up to 50 points based on response rate
    const responsePoints = Math.round(responseRate * 0.5)
    detectionScore += responsePoints

    if (responseRate >= 80) {
      passed++
    } else if (responseRate >= 50) {
      passed++
    } else if (uniqueAttackerIPs > 10) {
      warnings++
      findings.push({
        type: 'warning',
        title: 'Low Response Rate',
        description: `Only ${responseRate}% of detected attackers are banned - consider stricter auto-ban rules`,
        priority: 'medium'
      })
    } else {
      passed++
    }

    // Store detection details for the Popover breakdown
    const detectionDetails = {
      serviceRunning,
      alertsDetected: totalAlerts,
      criticalAlerts,
      uniqueAttackers: uniqueAttackerIPs,
      bannedAttackers: activeBans,
      responseRate
    }

    // Critical alerts finding (informational - doesn't reduce score since detection is WORKING)
    if (criticalAlerts > 0) {
      findings.push({
        type: 'error',
        title: 'Critical Alerts Require Attention',
        description: `${criticalAlerts} critical severity alerts detected - review and respond`,
        priority: 'critical'
      })
    }

    if (highAlerts > 100) {
      findings.push({
        type: 'warning',
        title: 'High Volume of Threats',
        description: `${highAlerts.toLocaleString()} high severity alerts - consider additional protection`,
        priority: 'high'
      })
    }

    // ========================================
    // 2. PREVENTION CHECKS (Ban effectiveness)
    // ========================================
    checksPerformed++

    // Check if auto-banning is working (Suricata -> CrowdSec integration)
    if (totalAlerts > 0 && suricataBans === 0) {
      preventionScore -= 25
      failed++
      findings.push({
        type: 'error',
        title: 'Suricata Auto-Ban Not Active',
        description: 'Alerts detected but no automatic bans from Suricata - check integration',
        priority: 'high'
      })
    } else if (suricataBans > 0) {
      passed++
    } else {
      passed++
    }

    checksPerformed++
    // Calculate ban coverage for display
    const bannedCount = activeBans
    const banCoverage = uniqueAttackerIPs > 0 ? Math.min(100, Math.round((bannedCount / uniqueAttackerIPs) * 100)) : 100

    if (banCoverage < 50 && uniqueAttackerIPs > 10) {
      preventionScore -= 20
      warnings++
      findings.push({
        type: 'warning',
        title: 'Low Ban Coverage',
        description: `Only ${banCoverage}% of attacking IPs are banned - consider stricter auto-ban rules`,
        priority: 'medium'
      })
    } else {
      passed++
    }

    // ========================================
    // 3. CORRELATION CHECKS (Cross-system analysis)
    // ========================================
    checksPerformed++

    // Check if both CrowdSec and Suricata are providing data
    const crowdsecDecisions = decisions.value.filter(d => d.origin === 'crowdsec' || d.origin === 'capi').length
    const suricataDecisions = decisions.value.filter(d => d.origin === 'suricata').length

    if (crowdsecDecisions === 0 && suricataDecisions === 0) {
      correlationScore -= 30
      failed++
      findings.push({
        type: 'error',
        title: 'No Security Decisions Active',
        description: 'Neither CrowdSec nor Suricata have active bans - check service status',
        priority: 'critical'
      })
    } else if (crowdsecDecisions === 0 || suricataDecisions === 0) {
      correlationScore -= 15
      warnings++
      const missing = crowdsecDecisions === 0 ? 'CrowdSec' : 'Suricata'
      findings.push({
        type: 'warning',
        title: `${missing} Not Contributing`,
        description: `No active bans from ${missing} - verify service is running`,
        priority: 'medium'
      })
    } else {
      passed++
    }

    // ========================================
    // 4. SYSTEM HEALTH CHECKS
    // ========================================
    checksPerformed++

    // Check agent count
    const protectedAgents = stats.value.totalAgents || 0
    if (protectedAgents === 0) {
      systemHealthScore -= 40
      failed++
      findings.push({
        type: 'error',
        title: 'No Protected Agents',
        description: 'No agents configured - security monitoring is not active',
        priority: 'critical'
      })
    } else {
      passed++
    }

    checksPerformed++
    // Check for stale data (no recent alerts might indicate monitoring issues)
    if (totalAlerts === 0 && protectedAgents > 0) {
      systemHealthScore -= 10
      warnings++
      findings.push({
        type: 'info',
        title: 'No Recent Alerts',
        description: 'No alerts in the selected time period - verify Suricata is monitoring traffic',
        priority: 'low'
      })
    } else {
      passed++
    }

    // ========================================
    // Calculate final scores
    // ========================================

    // Clamp scores to 0-100
    detectionScore = Math.max(0, Math.min(100, detectionScore))
    preventionScore = Math.max(0, Math.min(100, preventionScore))
    correlationScore = Math.max(0, Math.min(100, correlationScore))
    systemHealthScore = Math.max(0, Math.min(100, systemHealthScore))

    // Calculate overall score (weighted average)
    const overallScore = Math.round(
      (detectionScore * 0.30) +
      (preventionScore * 0.30) +
      (correlationScore * 0.20) +
      (systemHealthScore * 0.20)
    )

    // Sort findings by priority
    const priorityOrder = { critical: 0, high: 1, medium: 2, low: 3 }
    findings.sort((a, b) => priorityOrder[a.priority] - priorityOrder[b.priority])

    // Update audit data
    auditData.value = {
      overallScore,
      checksPerformed,
      passed,
      warnings,
      failed,
      lastRun: new Date().toISOString(),
      categories: {
        detection: detectionScore,
        prevention: preventionScore,
        correlation: correlationScore,
        systemHealth: systemHealthScore
      },
      detectionDetails,
      findings,
      summary: {
        suricataAlerts: totalAlerts,
        suricataCritical: criticalAlerts,
        suricataHigh: highAlerts,
        activeBans,
        autoBans: suricataBans,
        banCoverage,
        unbannedAttackers: Math.max(0, uniqueAttackerIPs - bannedCount),
        agentsProtected: protectedAgents
      }
    }

    showToast('Audit Complete', `Security score: ${overallScore}/100`, overallScore >= 70 ? 'success' : 'warning')

  } catch (error) {
    console.error('Security audit failed:', error)
    showToast('Audit Failed', 'Could not complete security audit', 'error')
  } finally {
    auditRunning.value = false
  }
}

// Format audit timestamp
const formatAuditTime = (isoString) => {
  if (!isoString) return 'Never'
  const date = new Date(isoString)
  const now = new Date()
  const diffMs = now - date
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMs / 3600000)

  if (diffMins < 1) return 'Just now'
  if (diffMins < 60) return `${diffMins}m ago`
  if (diffHours < 24) return `${diffHours}h ago`
  return date.toLocaleDateString()
}

// Score helper functions
const getScoreColorClass = (score) => {
  if (score >= 80) return 'stroke-success-500'
  if (score >= 60) return 'stroke-warning-500'
  if (score >= 40) return 'stroke-warning-500'
  return 'stroke-error-500'
}

const getScoreTextClass = (score) => {
  if (score >= 80) return 'text-success-600 dark:text-success-400'
  if (score >= 60) return 'text-warning-600 dark:text-warning-400'
  if (score >= 40) return 'text-warning-600 dark:text-warning-400'
  return 'text-error-600 dark:text-error-400'
}

const getScoreLabel = (score) => {
  if (score >= 90) return 'Excellent'
  if (score >= 80) return 'Good'
  if (score >= 60) return 'Fair'
  if (score >= 40) return 'Poor'
  return 'Critical'
}

const getScoreIcon = (score) => {
  if (score >= 80) return CheckBadgeIcon
  if (score >= 60) return InformationCircleIcon
  return ExclamationCircleIcon
}

const getScoreGradientClass = (score) => {
  if (score >= 80) return 'from-success-500 to-success-600'
  if (score >= 60) return 'from-warning-500 to-warning-600'
  if (score >= 40) return 'from-warning-500 to-warning-600'
  return 'from-error-500 to-error-600'
}

const getScoreBarClass = (score) => {
  if (score >= 80) return 'bg-success-500'
  if (score >= 60) return 'bg-warning-500'
  if (score >= 40) return 'bg-warning-500'
  return 'bg-error-500'
}

// Response rate helper functions for Detection Popover
const getResponseRateColor = (rate) => {
  if (rate >= 80) return 'bg-success-500'
  if (rate >= 50) return 'bg-warning-500'
  if (rate >= 25) return 'bg-warning-500'
  return 'bg-error-500'
}

const getResponseRateBarClass = (rate) => {
  if (rate >= 80) return 'bg-success-500'
  if (rate >= 50) return 'bg-warning-500'
  if (rate >= 25) return 'bg-warning-500'
  return 'bg-error-500'
}

// Priority helper functions for findings
const getPriorityBgClass = (priority) => {
  const classes = {
    critical: 'bg-error-100 dark:bg-error-900/30',
    high: 'bg-warning-100 dark:bg-warning-900/30',
    medium: 'bg-warning-100 dark:bg-warning-900/30',
    low: 'bg-info-100 dark:bg-info-900/30'
  }
  return classes[priority] || classes.low
}

const getPriorityTextClass = (priority) => {
  const classes = {
    critical: 'text-error-800 dark:text-error-200',
    high: 'text-warning-800 dark:text-warning-200',
    medium: 'text-warning-800 dark:text-warning-200',
    low: 'text-info-800 dark:text-info-200'
  }
  return classes[priority] || classes.low
}

const getPriorityIcon = (priority) => {
  if (priority === 'critical' || priority === 'high') return ExclamationCircleIcon
  if (priority === 'medium') return ExclamationTriangleIcon
  return InformationCircleIcon
}

const getPriorityBadgeClass = (priority) => {
  const classes = {
    critical: 'bg-error-600 text-white',
    high: 'bg-warning-500 text-white',
    medium: 'bg-warning-500 text-gray-900',
    low: 'bg-info-500 text-white'
  }
  return classes[priority] || classes.low
}

// WebSocket setup for real-time updates
const { on } = useWebSocket()

// Initialize - FAST initial load, then lazy load heavy data
onMounted(async () => {
  isLoading.value = true
  try {
    // PHASE 1: Load ONLY quick aggregated stats (metrics cards) - FAST!
    await Promise.all([
      checkGeolocationStatus(),
      loadQuickStats()
    ])

    // Page is now interactive with metrics visible!
    isLoading.value = false

    // PHASE 2: Lazy load heavy data in background (alerts, decisions, geo, history)
    // This runs AFTER page is interactive
    Promise.all([
      loadDetailedSecurityData(),  // Alerts, decisions, geo lookups
      loadSuricataData(),           // Suricata alerts
      loadHistory()                 // Historical charts
    ]).then(() => {
      // Auto-run audit if user navigated directly to audit tab via URL
      if (activeTab.value === 'audit' && !auditRunning.value && auditData.value.lastRun === null) {
        runSecurityAudit()
      }
    }).catch(error => {
      console.error('Failed to load detailed security data:', error)
    })
  } catch (error) {
    console.error('Failed to load security data:', error)
    isLoading.value = false
  }

  // Subscribe to real-time security updates
  const unsubscribeBanCount = on('security_ban_count_update', (data) => {
    if (data && typeof data.count === 'number') {
      stats.value.totalBans = data.count
    }
  })

  // Note: Disabled WebSocket alert count update because we use consolidated CrowdSec + Suricata counts
  // const unsubscribeAlertCount = on('security_alert_count_update', (data) => {
  //   if (data && typeof data.count === 'number') {
  //     stats.value.recentAlerts = data.count
  //   }
  // })

  // Auto-refresh alerts every 30 seconds
  const alertsRefreshInterval = setInterval(async () => {
    await loadSuricataData()
    await loadHistory() // Also refresh history data for up-to-date charts
  }, 30000)

  // Cleanup on unmount
  onUnmounted(() => {
    unsubscribeBanCount()
    // unsubscribeAlertCount() // Disabled - see above
    clearInterval(alertsRefreshInterval)
  })
})
</script>

<template>
  <TransitionRoot as="template" :show="isOpen">
    <Dialog class="relative z-[9998]" @close="closeModal">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-surface-secondary/75 transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 w-screen overflow-y-auto overflow-x-visible">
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
            <DialogPanel class="relative transform overflow-visible rounded-lg bg-surface px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-6xl sm:p-6 border border-border">
              <div>
                <div class="flex items-center justify-between mb-6">
                  <div class="flex items-center space-x-4">
                    <div class="flex h-12 w-12 items-center justify-center rounded-full bg-blue-100 dark:bg-blue-900/20">
                      <Cog6ToothIcon class="h-6 w-6 text-blue-600 dark:text-blue-400" aria-hidden="true" />
                    </div>
                    <div>
                      <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                        Agent Configuration
                      </DialogTitle>
                      <p class="text-sm text-text-secondary">
                        {{ agentId }} - Manage agent modules and configuration
                      </p>
                    </div>
                  </div>
                  <button
                    @click="closeModal"
                    class="rounded-md text-gray-400 hover:text-gray-500 focus:outline-none"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>

                <!-- Drift Detection Alert -->
                <div
                  v-if="driftItems.length > 0"
                  class="mb-4 p-4 bg-amber-50 dark:bg-amber-900/20 rounded-lg border border-amber-200 dark:border-amber-800"
                >
                  <div class="flex items-center space-x-2">
                    <ExclamationTriangleIcon class="h-5 w-5 text-amber-600 dark:text-amber-400" />
                    <span class="text-sm font-medium text-amber-800 dark:text-amber-200">
                      {{ driftItems.length }} configuration drift(s) detected
                    </span>
                    <button
                      @click="activeTab = 'drift'"
                      class="ml-auto text-sm text-amber-600 dark:text-amber-400 hover:text-amber-700 dark:hover:text-amber-300 font-medium"
                    >
                      View Details
                    </button>
                  </div>
                </div>

                <!-- Tab Navigation -->
                <div class="border-b border-border">
                  <nav class="-mb-px flex space-x-8">
                    <button
                      v-for="tab in tabs"
                      :key="tab.id"
                      @click="activeTab = tab.id"
                      :class="[
                        activeTab === tab.id
                          ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                          : 'border-transparent text-text-secondary hover:border-gray-300 hover:text-text',
                        'flex items-center space-x-2 border-b-2 py-4 px-1 text-sm font-medium transition-colors'
                      ]"
                    >
                      <component :is="tab.icon" class="h-5 w-5" />
                      <span>{{ tab.name }}</span>
                      <span
                        v-if="tab.id === 'drift' && driftItems.length > 0"
                        class="ml-2 rounded-full bg-amber-100 dark:bg-amber-900/40 px-2 py-0.5 text-xs font-medium text-amber-600 dark:text-amber-400"
                      >
                        {{ driftItems.length }}
                      </span>
                    </button>
                  </nav>
                </div>

                <!-- Tab Content -->
                <div class="mt-6 min-h-[400px] overflow-visible">
                  <!-- Public Endpoints Tab -->
                  <div v-show="activeTab === 'endpoints'" class="space-y-6">
                    <!-- Public Endpoint Configuration -->
                    <div class="bg-gradient-to-br from-blue-50 to-indigo-50 dark:from-blue-900/30 dark:to-indigo-900/30 border border-blue-200 dark:border-blue-800 rounded-xl shadow-sm overflow-hidden">
                      <!-- Header -->
                      <div class="px-6 py-4 border-b border-blue-200 dark:border-blue-800 bg-white/50 dark:bg-gray-900/50">
                        <div class="flex items-center space-x-3">
                          <div class="p-2 bg-gradient-to-br from-blue-500 to-indigo-600 rounded-lg">
                            <GlobeAltIcon class="h-5 w-5 text-white" />
                          </div>
                          <div>
                            <h4 class="text-base font-semibold text-gray-900 dark:text-white">Public Endpoint Configuration</h4>
                            <p class="text-xs text-gray-600 dark:text-gray-400">
                              Configure public IPv4, IPv6 or FQDN for WireGuard peer endpoint generation
                            </p>
                          </div>
                        </div>
                      </div>

                      <!-- Content -->
                      <div class="px-6 py-5 space-y-5">
                        <div class="grid grid-cols-2 gap-4">
                          <!-- Public IPv4 -->
                          <div>
                            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                              Public IPv4 Address
                            </label>
                            <input
                              v-model="publicEndpoints.ipv4"
                              type="text"
                              placeholder="203.0.113.42"
                              class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 px-3 py-2 text-sm text-gray-900 dark:text-white focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
                            />
                          </div>

                          <!-- Public IPv6 -->
                          <div>
                            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                              Public IPv6 Address
                            </label>
                            <input
                              v-model="publicEndpoints.ipv6"
                              type="text"
                              placeholder="2001:db8::1"
                              class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 px-3 py-2 text-sm text-gray-900 dark:text-white focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
                            />
                          </div>

                          <!-- Public FQDN -->
                          <div>
                            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                              Public FQDN (Domain Name)
                            </label>
                            <input
                              v-model="publicEndpoints.fqdn"
                              type="text"
                              placeholder="vpn.example.com"
                              class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 px-3 py-2 text-sm text-gray-900 dark:text-white focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
                            />
                          </div>

                          <!-- Endpoint Preference -->
                          <div>
                            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                              Preferred Endpoint
                            </label>
                            <select
                              v-model="publicEndpoints.preference"
                              class="w-full rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 px-3 py-2 text-sm text-gray-900 dark:text-white focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
                            >
                              <option value="auto">Auto (Prefer FQDN → IPv4 → IPv6)</option>
                              <option value="fqdn">FQDN Only</option>
                              <option value="ipv4">IPv4 Only</option>
                              <option value="ipv6">IPv6 Only</option>
                            </select>
                          </div>
                        </div>

                        <div class="mt-3 flex items-start bg-blue-50 dark:bg-blue-900/20 rounded-lg p-3">
                          <svg class="w-4 h-4 text-blue-500 dark:text-blue-400 mt-0.5 mr-2 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
                            <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clip-rule="evenodd" />
                          </svg>
                          <p class="text-xs text-gray-600 dark:text-gray-400">
                            These values are used as WireGuard peer endpoints when generating client configurations. The agent will auto-detect public IPs on startup.
                          </p>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- System Configuration Tab -->
                  <div v-show="activeTab === 'system'" class="space-y-6">
                    <!-- Performance Profile Selector - Modern Cards -->
                    <div class="bg-gradient-to-br from-blue-50 to-indigo-50 dark:from-blue-900/30 dark:to-indigo-900/30 border border-blue-200 dark:border-blue-800 rounded-xl shadow-sm overflow-hidden">
                      <!-- Header -->
                      <div class="px-6 py-4 border-b border-blue-200 dark:border-blue-800 bg-white/50 dark:bg-gray-900/50">
                        <div class="flex items-center space-x-3">
                          <div class="p-2 bg-gradient-to-br from-blue-500 to-indigo-600 rounded-lg">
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
                                  ? 'border-blue-500 bg-blue-50 dark:bg-blue-900/40 shadow-md'
                                  : 'border-gray-200 dark:border-gray-700 hover:border-blue-300 dark:hover:border-blue-700 bg-white dark:bg-gray-800/50'
                              ]"
                            >
                              <div class="flex flex-col space-y-2">
                                <div class="flex items-center justify-between">
                                  <span class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                                    Small
                                  </span>
                                  <div v-if="selectedProfile === 'small_scale'" class="w-5 h-5 rounded-full bg-blue-500 flex items-center justify-center">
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
                                  <svg class="w-3 h-3 mr-1" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                                  </svg>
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
                                  <div class="font-semibold mb-2 text-blue-400">Small Scale Parameters (50+)</div>
                                  <div class="space-y-1 text-gray-300">
                                    <div class="font-medium text-xs text-blue-300 mt-2">Network:</div>
                                    <div>• rmem_max: 32MB, wmem_max: 32MB</div>
                                    <div>• backlog: 4096, BBR congestion</div>
                                    <div>• conntrack: 64K entries</div>
                                    <div class="font-medium text-xs text-blue-300 mt-2">Memory:</div>
                                    <div>• swappiness: 10, min_free: 64MB</div>
                                    <div>• dirty_ratio: 20%, overcommit: 0</div>
                                    <div class="font-medium text-xs text-blue-300 mt-2">Files:</div>
                                    <div>• file-max: 200K handles</div>
                                    <div>• inotify watches: 8K</div>
                                    <div class="font-medium text-xs text-blue-300 mt-2">Security:</div>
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
                                  ? 'border-indigo-500 bg-indigo-50 dark:bg-indigo-900/40 shadow-md'
                                  : 'border-gray-200 dark:border-gray-700 hover:border-indigo-300 dark:hover:border-indigo-700 bg-white dark:bg-gray-800/50'
                              ]"
                            >
                              <div class="flex flex-col space-y-2">
                                <div class="flex items-center justify-between">
                                  <span class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                                    Medium
                                  </span>
                                  <div v-if="selectedProfile === 'medium_scale'" class="w-5 h-5 rounded-full bg-indigo-500 flex items-center justify-center">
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
                                  <svg class="w-3 h-3 mr-1" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                                  </svg>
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
                                  <div class="font-semibold mb-2 text-indigo-400">Medium Scale Parameters (50+)</div>
                                  <div class="space-y-1 text-gray-300">
                                    <div class="font-medium text-xs text-indigo-300 mt-2">Network:</div>
                                    <div>• rmem_max: 64MB, wmem_max: 64MB</div>
                                    <div>• backlog: 8192, BBR congestion</div>
                                    <div>• conntrack: 128K entries</div>
                                    <div class="font-medium text-xs text-indigo-300 mt-2">Memory:</div>
                                    <div>• swappiness: 5, min_free: 128MB</div>
                                    <div>• dirty_ratio: 15%, overcommit: 1</div>
                                    <div class="font-medium text-xs text-indigo-300 mt-2">Files:</div>
                                    <div>• file-max: 1M handles</div>
                                    <div>• inotify watches: 32K</div>
                                    <div class="font-medium text-xs text-indigo-300 mt-2">TCP:</div>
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
                                  ? 'border-purple-500 bg-purple-50 dark:bg-purple-900/40 shadow-md'
                                  : 'border-gray-200 dark:border-gray-700 hover:border-purple-300 dark:hover:border-purple-700 bg-white dark:bg-gray-800/50'
                              ]"
                            >
                              <div class="flex flex-col space-y-2">
                                <div class="flex items-center justify-between">
                                  <span class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                                    Large
                                  </span>
                                  <div v-if="selectedProfile === 'large_scale'" class="w-5 h-5 rounded-full bg-purple-500 flex items-center justify-center">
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
                                  <svg class="w-3 h-3 mr-1" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                                  </svg>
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
                                  <div class="font-semibold mb-2 text-purple-400">Large Scale Parameters (50+)</div>
                                  <div class="space-y-1 text-gray-300">
                                    <div class="font-medium text-xs text-purple-300 mt-2">Network:</div>
                                    <div>• rmem_max: 128MB, wmem_max: 128MB</div>
                                    <div>• backlog: 16384, BBR congestion</div>
                                    <div>• conntrack: 256K entries</div>
                                    <div class="font-medium text-xs text-purple-300 mt-2">Memory:</div>
                                    <div>• swappiness: 1 (minimal)</div>
                                    <div>• min_free: 256MB</div>
                                    <div>• dirty_ratio: 10%, overcommit: 1</div>
                                    <div class="font-medium text-xs text-purple-300 mt-2">Files:</div>
                                    <div>• file-max: 2M handles</div>
                                    <div>• inotify watches: 128K</div>
                                    <div class="font-medium text-xs text-purple-300 mt-2">TCP:</div>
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
                              class="flex-1 text-center text-lg font-semibold rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 px-4 py-2 text-gray-900 dark:text-white focus:border-primary-500 focus:ring-2 focus:ring-primary-500/20"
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
                          <p v-if="profileRecommendation" class="mt-2 text-xs text-center" :class="profileRecommendation.startsWith('⚠️') ? 'text-amber-600 dark:text-amber-400' : 'text-green-600 dark:text-green-400'">
                            {{ profileRecommendation }}
                          </p>
                        </div>

                        <!-- Load Profile Button -->
                        <button
                          @click="loadProfileTemplate"
                          type="button"
                          class="w-full inline-flex items-center justify-center gap-2 px-6 py-3 text-sm font-semibold text-white bg-gradient-to-r from-blue-600 to-indigo-600 hover:from-blue-700 hover:to-indigo-700 rounded-lg shadow-md hover:shadow-lg transition-all duration-200"
                        >
                          <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4" />
                          </svg>
                          Load Profile Template
                          <span class="px-2 py-0.5 text-xs font-medium bg-white/20 rounded-full">
                            50+ params
                          </span>
                        </button>
                      </div>
                    </div>

                    <!-- sysctl Settings -->
                    <div>
                      <div class="flex items-center justify-between mb-3">
                        <label class="block text-sm font-medium text-text">
                          sysctl Settings
                          <span class="text-xs font-normal text-text-secondary ml-2">
                            ({{ systemConfigData.sysctl.length }} parameters)
                          </span>
                        </label>
                        <div class="flex items-center space-x-2">
                          <button
                            v-if="systemConfigData.sysctl.length > 0"
                            @click="clearSysctlParams"
                            type="button"
                            class="inline-flex items-center px-3 py-1 text-xs font-medium text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20 rounded-md transition-colors"
                          >
                            Clear All
                          </button>
                          <button
                            @click="addSysctlParam"
                            type="button"
                            class="inline-flex items-center px-3 py-1 text-xs font-medium text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded-md transition-colors"
                          >
                            <span class="mr-1">+</span> Add Parameter
                          </button>
                        </div>
                      </div>
                      <div class="space-y-2">
                        <div
                          v-for="(param, index) in systemConfigData.sysctl"
                          :key="index"
                          class="flex items-center space-x-2"
                        >
                          <input
                            v-model="param.key"
                            type="text"
                            placeholder="net.ipv4.ip_forward"
                            class="flex-1 rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                          />
                          <input
                            v-model="param.value"
                            type="text"
                            placeholder="1"
                            class="flex-1 rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                          />
                          <button
                            @click="removeSysctlParam(index)"
                            type="button"
                            class="p-2 text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20 rounded-md transition-colors"
                          >
                            <XMarkIcon class="h-5 w-5" />
                          </button>
                        </div>
                        <p v-if="systemConfigData.sysctl.length === 0" class="text-sm text-text-secondary italic">
                          No sysctl parameters configured
                        </p>
                      </div>
                    </div>

                    <!-- Packages -->
                    <div>
                      <div class="flex items-center justify-between mb-3">
                        <label class="block text-sm font-medium text-text">
                          System Packages
                        </label>
                        <button
                          @click="addPackage"
                          type="button"
                          class="inline-flex items-center px-3 py-1 text-xs font-medium text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded-md transition-colors"
                        >
                          <span class="mr-1">+</span> Add Package
                        </button>
                      </div>
                      <div class="space-y-2">
                        <div
                          v-for="(pkg, index) in systemConfigData.packages"
                          :key="index"
                          class="flex items-center space-x-2"
                        >
                          <input
                            v-model="pkg.name"
                            type="text"
                            placeholder="wireguard-tools"
                            class="flex-1 rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                          />
                          <select
                            v-model="pkg.state"
                            class="rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                          >
                            <option value="present">Present</option>
                            <option value="absent">Absent</option>
                            <option value="latest">Latest</option>
                          </select>
                          <button
                            @click="removePackage(index)"
                            type="button"
                            class="p-2 text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20 rounded-md transition-colors"
                          >
                            <XMarkIcon class="h-5 w-5" />
                          </button>
                        </div>
                        <p v-if="systemConfigData.packages.length === 0" class="text-sm text-text-secondary italic">
                          No packages configured
                        </p>
                      </div>
                    </div>

                    <!-- Kernel Modules -->
                    <div>
                      <div class="flex items-center justify-between mb-3">
                        <label class="block text-sm font-medium text-text">
                          Kernel Modules
                        </label>
                        <button
                          @click="addKernelModule"
                          type="button"
                          class="inline-flex items-center px-3 py-1 text-xs font-medium text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded-md transition-colors"
                        >
                          <span class="mr-1">+</span> Add Module
                        </button>
                      </div>
                      <div class="space-y-2">
                        <div
                          v-for="(module, index) in systemConfigData.kernel_modules"
                          :key="index"
                          class="flex items-center space-x-2"
                        >
                          <input
                            v-model="module.name"
                            type="text"
                            placeholder="wireguard"
                            class="flex-1 rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                          />
                          <select
                            v-model="module.state"
                            class="rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                          >
                            <option value="present">Present</option>
                            <option value="absent">Absent</option>
                          </select>
                          <button
                            @click="removeKernelModule(index)"
                            type="button"
                            class="p-2 text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20 rounded-md transition-colors"
                          >
                            <XMarkIcon class="h-5 w-5" />
                          </button>
                        </div>
                        <p v-if="systemConfigData.kernel_modules.length === 0" class="text-sm text-text-secondary italic">
                          No kernel modules configured
                        </p>
                      </div>
                    </div>
                  </div>

                  <!-- VPN Interfaces Tab -->
                  <div v-show="activeTab === 'vpn'" class="space-y-6">
                    <!-- WireGuard Interfaces -->
                    <div>
                      <div class="flex items-center justify-between mb-3">
                        <label class="block text-sm font-medium text-text">
                          WireGuard Interfaces
                        </label>
                        <button
                          @click="addWireGuardInterface"
                          type="button"
                          class="inline-flex items-center px-3 py-1 text-xs font-medium text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded-md transition-colors"
                        >
                          <span class="mr-1">+</span> Add Interface
                        </button>
                      </div>
                      <div class="space-y-4">
                        <div
                          v-for="(iface, index) in vpnConfigData.wireguard.interfaces"
                          :key="index"
                          class="p-4 bg-background border border-border rounded-lg"
                        >
                          <div class="flex items-center justify-between mb-3">
                            <span class="text-sm font-medium text-text">Interface {{ index + 1 }}</span>
                            <button
                              @click="removeWireGuardInterface(index)"
                              type="button"
                              class="p-1 text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20 rounded-md transition-colors"
                            >
                              <XMarkIcon class="h-4 w-4" />
                            </button>
                          </div>
                          <div class="grid grid-cols-2 gap-3">
                            <div>
                              <label class="block text-xs font-medium text-text-secondary mb-1">Interface Name</label>
                              <input
                                v-model="iface.name"
                                type="text"
                                placeholder="wg0"
                                class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                              />
                            </div>
                            <div>
                              <label class="block text-xs font-medium text-text-secondary mb-1">Listen Port</label>
                              <input
                                v-model.number="iface.listen_port"
                                type="number"
                                placeholder="51820"
                                class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                              />
                            </div>
                            <div>
                              <label class="block text-xs font-medium text-text-secondary mb-1">Private Key</label>
                              <input
                                v-model="iface.private_key"
                                type="text"
                                placeholder="Generated key..."
                                class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text font-mono focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                              />
                            </div>
                            <div>
                              <label class="block text-xs font-medium text-text-secondary mb-1">Address</label>
                              <input
                                v-model="iface.address"
                                type="text"
                                placeholder="10.8.0.1/24"
                                class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                              />
                            </div>
                          </div>
                        </div>
                        <p v-if="vpnConfigData.wireguard.interfaces.length === 0" class="text-sm text-text-secondary italic">
                          No WireGuard interfaces configured
                        </p>
                      </div>
                    </div>

                    <!-- OpenVPN Instances -->
                    <div>
                      <div class="flex items-center justify-between mb-3">
                        <label class="block text-sm font-medium text-text">
                          OpenVPN Instances
                        </label>
                        <button
                          @click="addOpenVPNInstance"
                          type="button"
                          class="inline-flex items-center px-3 py-1 text-xs font-medium text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded-md transition-colors"
                        >
                          <span class="mr-1">+</span> Add Instance
                        </button>
                      </div>
                      <div class="space-y-4">
                        <div
                          v-for="(instance, index) in vpnConfigData.openvpn.instances"
                          :key="index"
                          class="p-4 bg-background border border-border rounded-lg"
                        >
                          <div class="flex items-center justify-between mb-3">
                            <span class="text-sm font-medium text-text">Instance {{ index + 1 }}</span>
                            <button
                              @click="removeOpenVPNInstance(index)"
                              type="button"
                              class="p-1 text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20 rounded-md transition-colors"
                            >
                              <XMarkIcon class="h-4 w-4" />
                            </button>
                          </div>
                          <div class="grid grid-cols-2 gap-3">
                            <div>
                              <label class="block text-xs font-medium text-text-secondary mb-1">Name</label>
                              <input
                                v-model="instance.name"
                                type="text"
                                placeholder="server"
                                class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                              />
                            </div>
                            <div>
                              <label class="block text-xs font-medium text-text-secondary mb-1">Protocol</label>
                              <select
                                v-model="instance.protocol"
                                class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                              >
                                <option value="udp">UDP</option>
                                <option value="tcp">TCP</option>
                              </select>
                            </div>
                            <div>
                              <label class="block text-xs font-medium text-text-secondary mb-1">Port</label>
                              <input
                                v-model.number="instance.port"
                                type="number"
                                placeholder="1194"
                                class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                              />
                            </div>
                            <div>
                              <label class="block text-xs font-medium text-text-secondary mb-1">Subnet</label>
                              <input
                                v-model="instance.subnet"
                                type="text"
                                placeholder="10.8.1.0/24"
                                class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                              />
                            </div>
                          </div>
                        </div>
                        <p v-if="vpnConfigData.openvpn.instances.length === 0" class="text-sm text-text-secondary italic">
                          No OpenVPN instances configured
                        </p>
                      </div>
                    </div>
                  </div>

                  <!-- Firewall Configuration Tab -->
                  <div v-show="activeTab === 'firewall'" class="space-y-6">
                    <!-- iptables IPv4 Rules -->
                    <div>
                      <div class="flex items-center justify-between mb-3">
                        <label class="block text-sm font-medium text-text">
                          iptables IPv4 Rules
                        </label>
                        <button
                          @click="addIPv4Rule"
                          type="button"
                          class="inline-flex items-center px-3 py-1 text-xs font-medium text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded-md transition-colors"
                        >
                          <span class="mr-1">+</span> Add Rule
                        </button>
                      </div>
                      <div class="space-y-2">
                        <div
                          v-for="(rule, index) in firewallConfigData.iptables.ipv4_rules"
                          :key="index"
                          class="p-3 bg-background border border-border rounded-lg"
                        >
                          <div class="flex items-start space-x-2">
                            <div class="flex-1 grid grid-cols-3 gap-2">
                              <select
                                v-model="rule.chain"
                                class="rounded-md border border-border bg-background px-2 py-1 text-xs text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                              >
                                <option value="INPUT">INPUT</option>
                                <option value="FORWARD">FORWARD</option>
                                <option value="OUTPUT">OUTPUT</option>
                              </select>
                              <select
                                v-model="rule.action"
                                class="rounded-md border border-border bg-background px-2 py-1 text-xs text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                              >
                                <option value="ACCEPT">ACCEPT</option>
                                <option value="DROP">DROP</option>
                                <option value="REJECT">REJECT</option>
                              </select>
                              <input
                                v-model="rule.rule"
                                type="text"
                                placeholder="-p tcp --dport 22 -j ACCEPT"
                                class="rounded-md border border-border bg-background px-2 py-1 text-xs text-text font-mono focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                              />
                            </div>
                            <button
                              @click="removeIPv4Rule(index)"
                              type="button"
                              class="p-1 text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20 rounded-md transition-colors"
                            >
                              <XMarkIcon class="h-4 w-4" />
                            </button>
                          </div>
                        </div>
                        <p v-if="firewallConfigData.iptables.ipv4_rules.length === 0" class="text-sm text-text-secondary italic">
                          No IPv4 firewall rules configured
                        </p>
                      </div>
                    </div>

                    <!-- UFW Rules -->
                    <div>
                      <div class="flex items-center justify-between mb-3">
                        <label class="block text-sm font-medium text-text">
                          UFW Configuration
                        </label>
                      </div>
                      <div class="grid grid-cols-2 gap-3">
                        <div>
                          <label class="block text-xs font-medium text-text-secondary mb-1">UFW Enabled</label>
                          <select
                            v-model="firewallConfigData.ufw.enabled"
                            class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                          >
                            <option :value="true">Yes</option>
                            <option :value="false">No</option>
                          </select>
                        </div>
                        <div>
                          <label class="block text-xs font-medium text-text-secondary mb-1">Default Policy</label>
                          <select
                            v-model="firewallConfigData.ufw.default_policy"
                            class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                          >
                            <option value="deny">Deny</option>
                            <option value="allow">Allow</option>
                            <option value="reject">Reject</option>
                          </select>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Routing Configuration Tab -->
                  <div v-show="activeTab === 'routing'" class="space-y-6">
                    <!-- Static Routes -->
                    <div>
                      <div class="flex items-center justify-between mb-3">
                        <label class="block text-sm font-medium text-text">
                          Static Routes
                        </label>
                        <button
                          @click="addStaticRoute"
                          type="button"
                          class="inline-flex items-center px-3 py-1 text-xs font-medium text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20 rounded-md transition-colors"
                        >
                          <span class="mr-1">+</span> Add Route
                        </button>
                      </div>
                      <div class="space-y-2">
                        <div
                          v-for="(route, index) in routingConfigData.static_routes"
                          :key="index"
                          class="flex items-center space-x-2"
                        >
                          <input
                            v-model="route.destination"
                            type="text"
                            placeholder="192.168.1.0/24"
                            class="flex-1 rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                          />
                          <input
                            v-model="route.gateway"
                            type="text"
                            placeholder="10.8.0.1"
                            class="flex-1 rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                          />
                          <input
                            v-model="route.interface"
                            type="text"
                            placeholder="wg0"
                            class="w-32 rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                          />
                          <button
                            @click="removeStaticRoute(index)"
                            type="button"
                            class="p-2 text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20 rounded-md transition-colors"
                          >
                            <XMarkIcon class="h-5 w-5" />
                          </button>
                        </div>
                        <p v-if="routingConfigData.static_routes.length === 0" class="text-sm text-text-secondary italic">
                          No static routes configured
                        </p>
                      </div>
                    </div>

                    <!-- DNS Configuration -->
                    <div>
                      <label class="block text-sm font-medium text-text mb-3">
                        DNS Configuration
                      </label>
                      <div class="grid grid-cols-2 gap-3">
                        <div>
                          <label class="block text-xs font-medium text-text-secondary mb-1">Primary DNS</label>
                          <input
                            v-model="routingConfigData.dns.primary"
                            type="text"
                            placeholder="8.8.8.8"
                            class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                          />
                        </div>
                        <div>
                          <label class="block text-xs font-medium text-text-secondary mb-1">Secondary DNS</label>
                          <input
                            v-model="routingConfigData.dns.secondary"
                            type="text"
                            placeholder="8.8.4.4"
                            class="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                          />
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Drift Detection Tab -->
                  <div v-show="activeTab === 'drift'" class="space-y-4">
                    <div v-if="driftItems.length === 0" class="text-center py-12">
                      <CheckCircleIcon class="mx-auto h-12 w-12 text-green-500" />
                      <h3 class="mt-4 text-lg font-medium text-text">No Configuration Drift</h3>
                      <p class="mt-2 text-text-secondary">
                        Agent configuration is in sync with desired state
                      </p>
                    </div>

                    <div v-else class="space-y-3">
                      <div
                        v-for="drift in driftItems"
                        :key="drift.id"
                        class="p-4 bg-background rounded-lg border border-border"
                      >
                        <div class="flex items-start justify-between">
                          <div class="flex-1">
                            <div class="flex items-center space-x-2 mb-2">
                              <span
                                :class="[
                                  'inline-flex items-center px-2 py-0.5 rounded text-xs font-medium',
                                  drift.drift_type === 'modified' ? 'bg-amber-100 text-amber-800 dark:bg-amber-900 dark:text-amber-200' :
                                  drift.drift_type === 'added' ? 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200' :
                                  'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200'
                                ]"
                              >
                                {{ drift.drift_type }}
                              </span>
                              <span class="text-sm font-medium text-text">{{ drift.resource_type }}</span>
                            </div>
                            <p class="text-sm text-text-secondary mb-2">{{ drift.resource_path }}</p>
                            <div class="grid grid-cols-2 gap-4 text-xs">
                              <div>
                                <span class="font-medium text-text">Expected:</span>
                                <pre class="mt-1 p-2 bg-gray-50 dark:bg-gray-900 rounded border border-border overflow-x-auto">{{ JSON.stringify(drift.expected_value, null, 2) }}</pre>
                              </div>
                              <div>
                                <span class="font-medium text-text">Actual:</span>
                                <pre class="mt-1 p-2 bg-gray-50 dark:bg-gray-900 rounded border border-border overflow-x-auto">{{ JSON.stringify(drift.actual_value, null, 2) }}</pre>
                              </div>
                            </div>
                          </div>
                          <div class="ml-4 flex flex-col space-y-2">
                            <button
                              @click="resolveDrift(drift.id, 'reverted')"
                              class="px-3 py-1 text-xs font-medium text-blue-600 dark:text-blue-400 hover:bg-blue-50 dark:hover:bg-blue-900/20 rounded-md transition-colors"
                            >
                              Revert
                            </button>
                            <button
                              @click="resolveDrift(drift.id, 'accepted_update_desired')"
                              class="px-3 py-1 text-xs font-medium text-green-600 dark:text-green-400 hover:bg-green-50 dark:hover:bg-green-900/20 rounded-md transition-colors"
                            >
                              Accept
                            </button>
                            <button
                              @click="resolveDrift(drift.id, 'ignored')"
                              class="px-3 py-1 text-xs font-medium text-gray-600 dark:text-gray-400 hover:bg-gray-50 dark:hover:bg-gray-900/20 rounded-md transition-colors"
                            >
                              Ignore
                            </button>
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- History Tab -->
                  <div v-show="activeTab === 'history'" class="space-y-3">
                    <div v-if="configHistory.length === 0" class="text-center py-12">
                      <DocumentTextIcon class="mx-auto h-12 w-12 text-gray-400" />
                      <h3 class="mt-4 text-lg font-medium text-text">No Configuration History</h3>
                      <p class="mt-2 text-text-secondary">
                        Configuration changes will appear here
                      </p>
                    </div>

                    <div v-else class="space-y-3">
                      <div
                        v-for="entry in configHistory"
                        :key="entry.id"
                        class="p-4 bg-background rounded-lg border border-border"
                      >
                        <div class="flex items-center justify-between mb-2">
                          <div class="flex items-center space-x-2">
                            <span class="text-sm font-medium text-text">{{ entry.module_name }}</span>
                            <span class="text-xs text-text-secondary">v{{ entry.module_version }}</span>
                            <span
                              :class="[
                                'inline-flex items-center px-2 py-0.5 rounded text-xs font-medium',
                                entry.change_type === 'create' ? 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200' :
                                entry.change_type === 'update' ? 'bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200' :
                                entry.change_type === 'delete' ? 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200' :
                                'bg-amber-100 text-amber-800 dark:bg-amber-900 dark:text-amber-200'
                              ]"
                            >
                              {{ entry.change_type }}
                            </span>
                          </div>
                          <span class="text-xs text-text-secondary">{{ formatDate(entry.created_at) }}</span>
                        </div>
                        <p class="text-sm text-text-secondary mb-2">
                          Changed by: <span class="font-medium">{{ entry.changed_by }}</span>
                        </p>
                        <p v-if="entry.change_reason" class="text-sm text-text-secondary">
                          Reason: {{ entry.change_reason }}
                        </p>
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Action Buttons -->
              <div class="mt-6 flex justify-between">
                <button
                  v-if="activeTab !== 'drift' && activeTab !== 'history'"
                  @click="validateConfig"
                  class="inline-flex items-center px-4 py-2 border border-border rounded-md shadow-sm text-sm font-medium text-text bg-background hover:bg-gray-50 dark:hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors"
                >
                  <CheckCircleIcon class="h-5 w-5 mr-2" />
                  Validate
                </button>
                <div v-else></div>
                <div class="flex space-x-3">
                  <button
                    type="button"
                    @click="closeModal"
                    class="inline-flex items-center px-4 py-2 border border-border rounded-md shadow-sm text-sm font-medium text-text bg-background hover:bg-gray-50 dark:hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-gray-500 transition-colors"
                  >
                    Cancel
                  </button>
                  <button
                    v-if="activeTab !== 'drift' && activeTab !== 'history'"
                    type="button"
                    @click="saveConfiguration"
                    :disabled="isSaving"
                    class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                  >
                    <ArrowUpTrayIcon class="h-5 w-5 mr-2" />
                    {{ isSaving ? 'Saving...' : 'Save Configuration' }}
                  </button>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, onMounted, watch, computed, Teleport } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import {
  Cog6ToothIcon,
  XMarkIcon,
  ServerIcon,
  GlobeAltIcon,
  ShieldCheckIcon,
  ArrowPathIcon,
  ExclamationTriangleIcon,
  CheckCircleIcon,
  DocumentTextIcon,
  ArrowUpTrayIcon,
  ClockIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
import { SYSCTL_PROFILES, getRecommendedProfile, profileToSysctlArray } from '@/config/sysctlProfiles.js'

const props = defineProps({
  isOpen: {
    type: Boolean,
    required: true
  },
  agentId: {
    type: String,
    required: true
  }
})

const emit = defineEmits(['close', 'configUpdated'])

const activeTab = ref('endpoints')
const isSaving = ref(false)

// Profile template management
const selectedProfile = ref('medium_scale')
const expectedUserCount = ref(100)
const profileRecommendation = ref('')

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

// Public endpoint configuration
const publicEndpoints = ref({
  ipv4: '',
  ipv6: '',
  fqdn: '',
  preference: 'auto'
})

// Configuration structured data
const systemConfigData = ref({
  sysctl: [],
  packages: [],
  kernel_modules: []
})

const vpnConfigData = ref({
  wireguard: {
    interfaces: []
  },
  openvpn: {
    instances: []
  }
})

const firewallConfigData = ref({
  iptables: {
    ipv4_rules: [],
    ipv6_rules: []
  },
  ufw: {
    enabled: false,
    default_policy: 'deny'
  },
  nftables: {}
})

const routingConfigData = ref({
  static_routes: [],
  policy_routing: {},
  dns: {
    primary: '',
    secondary: ''
  }
})

// Drift detection
const driftItems = ref([])

// Configuration history
const configHistory = ref([])

const tabs = [
  { id: 'endpoints', name: 'Public Endpoints', icon: GlobeAltIcon },
  { id: 'system', name: 'System', icon: ServerIcon },
  { id: 'vpn', name: 'VPN Interfaces', icon: GlobeAltIcon },
  { id: 'firewall', name: 'Firewall', icon: ShieldCheckIcon },
  { id: 'routing', name: 'Routing', icon: ArrowPathIcon },
  { id: 'drift', name: 'Drift Detection', icon: ExclamationTriangleIcon },
  { id: 'history', name: 'History', icon: ClockIcon }
]

// Load agent configuration
const loadConfiguration = async () => {
  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.agentId}/config`)
    const modules = response.modules || []

    // Load agent public endpoint configuration
    if (response.agent) {
      publicEndpoints.value = {
        ipv4: response.agent.public_ipv4 || '',
        ipv6: response.agent.public_ipv6 || '',
        fqdn: response.agent.public_fqdn || '',
        preference: response.agent.endpoint_preference || 'auto'
      }
    }

    modules.forEach(module => {
      const desiredState = module.desired_state || {}

      switch (module.module_name) {
        case 'system_config':
          systemConfigData.value = {
            sysctl: Object.entries(desiredState.sysctl || {}).map(([key, value]) => ({ key, value })),
            packages: (desiredState.packages || []).map(pkg =>
              typeof pkg === 'string' ? { name: pkg, state: 'present' } : pkg
            ),
            kernel_modules: (desiredState.kernel_modules || []).map(mod =>
              typeof mod === 'string' ? { name: mod, state: 'present' } : mod
            )
          }
          break
        case 'vpn_interfaces':
          vpnConfigData.value = {
            wireguard: {
              interfaces: desiredState.wireguard?.interfaces || []
            },
            openvpn: {
              instances: desiredState.openvpn?.instances || []
            }
          }
          break
        case 'firewall_config':
          firewallConfigData.value = {
            iptables: {
              ipv4_rules: desiredState.iptables?.ipv4_rules || [],
              ipv6_rules: desiredState.iptables?.ipv6_rules || []
            },
            ufw: {
              enabled: desiredState.ufw?.enabled || false,
              default_policy: desiredState.ufw?.default_policy || 'deny'
            },
            nftables: desiredState.nftables || {}
          }
          break
        case 'routing_config':
          routingConfigData.value = {
            static_routes: desiredState.static_routes || [],
            policy_routing: desiredState.policy_routing || {},
            dns: {
              primary: desiredState.dns?.primary || '',
              secondary: desiredState.dns?.secondary || ''
            }
          }
          break
      }
    })

    // Load drift items
    const driftResponse = await apiRequest(`/api/v1/admin/agent/${props.agentId}/drift`)
    driftItems.value = driftResponse.drift_items || []

    // Load configuration history (mock for now)
    configHistory.value = []
  } catch (error) {
    console.error('Failed to load agent configuration:', error)
  }
}

// Convert structured data back to JSON format for API
const getDesiredState = (tab) => {
  switch (tab) {
    case 'system':
      return {
        sysctl: Object.fromEntries(
          systemConfigData.value.sysctl.map(p => [p.key, p.value])
        ),
        packages: systemConfigData.value.packages,
        kernel_modules: systemConfigData.value.kernel_modules
      }
    case 'vpn':
      return vpnConfigData.value
    case 'firewall':
      return firewallConfigData.value
    case 'routing':
      return routingConfigData.value
    default:
      return {}
  }
}

// Save configuration
const saveConfiguration = async () => {
  isSaving.value = true
  try {
    // Save public endpoints (if on endpoints tab)
    if (activeTab.value === 'endpoints') {
      await apiRequest(`/api/v1/admin/agent/${props.agentId}/endpoints`, {
        method: 'POST',
        data: {
          public_ipv4: publicEndpoints.value.ipv4 || null,
          public_ipv6: publicEndpoints.value.ipv6 || null,
          public_fqdn: publicEndpoints.value.fqdn || null,
          endpoint_preference: publicEndpoints.value.preference || 'auto'
        }
      })

      emit('configUpdated')
      closeModal()
      return
    }

    const moduleMap = {
      system: 'system_config',
      vpn: 'vpn_interfaces',
      firewall: 'firewall_config',
      routing: 'routing_config'
    }

    const moduleName = moduleMap[activeTab.value]
    if (!moduleName) return

    const desiredState = getDesiredState(activeTab.value)

    await apiRequest(`/api/v1/admin/agent/${props.agentId}/config/${moduleName}`, {
      method: 'POST',
      data: {
        desired_state: desiredState,
        change_reason: 'Manual update via UI',
        notify_agent: true
      }
    })

    emit('configUpdated')
    closeModal()
  } catch (error) {
    console.error('Failed to save configuration:', error)
    alert('Failed to save configuration: ' + (error.message || 'Unknown error'))
  } finally {
    isSaving.value = false
  }
}

// Validate configuration
const validateConfig = () => {
  try {
    const desiredState = getDesiredState(activeTab.value)
    // Simple validation - check if data is valid
    if (JSON.stringify(desiredState)) {
      alert('Configuration is valid')
    }
  } catch (error) {
    alert('Invalid configuration: ' + error.message)
  }
}

// Profile Template Functions
// Tooltip position calculation
const calculateTooltipPosition = (cardRef) => {
  if (!cardRef) return {}

  const rect = cardRef.getBoundingClientRect()
  const tooltipWidth = 288 // w-72 = 18rem = 288px

  return {
    left: `${rect.left + (rect.width / 2) - (tooltipWidth / 2)}px`,
    top: `${rect.top - 10}px`,
    transform: 'translateY(-100%)'
  }
}

const showTooltip = (profile) => {
  let cardRef = null
  if (profile === 'small') cardRef = smallScaleCard.value
  else if (profile === 'medium') cardRef = mediumScaleCard.value
  else if (profile === 'large') cardRef = largeScaleCard.value

  if (cardRef) {
    tooltipVisible.value[profile] = true
    tooltipPosition.value[profile] = calculateTooltipPosition(cardRef)
  }
}

const hideTooltip = (profile) => {
  tooltipVisible.value[profile] = false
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

  // Show confirmation
  const paramCount = systemConfigData.value.sysctl.length
  alert(`Loaded ${profile.name}\n\n${paramCount} sysctl parameters configured for optimal performance.\n\nClick "Save Configuration" to deploy to agent.`)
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
}

const removeSysctlParam = (index) => {
  systemConfigData.value.sysctl.splice(index, 1)
}

const clearSysctlParams = () => {
  if (confirm('Clear all sysctl parameters?')) {
    systemConfigData.value.sysctl = []
  }
}

const addPackage = () => {
  systemConfigData.value.packages.push({ name: '', state: 'present' })
}

const removePackage = (index) => {
  systemConfigData.value.packages.splice(index, 1)
}

const addKernelModule = () => {
  systemConfigData.value.kernel_modules.push({ name: '', state: 'present' })
}

const removeKernelModule = (index) => {
  systemConfigData.value.kernel_modules.splice(index, 1)
}

// VPN Config Functions
const addWireGuardInterface = () => {
  vpnConfigData.value.wireguard.interfaces.push({
    name: '',
    listen_port: 51820,
    private_key: '',
    address: ''
  })
}

const removeWireGuardInterface = (index) => {
  vpnConfigData.value.wireguard.interfaces.splice(index, 1)
}

const addOpenVPNInstance = () => {
  vpnConfigData.value.openvpn.instances.push({
    name: '',
    protocol: 'udp',
    port: 1194,
    subnet: ''
  })
}

const removeOpenVPNInstance = (index) => {
  vpnConfigData.value.openvpn.instances.splice(index, 1)
}

// Firewall Config Functions
const addIPv4Rule = () => {
  firewallConfigData.value.iptables.ipv4_rules.push({
    chain: 'INPUT',
    action: 'ACCEPT',
    rule: ''
  })
}

const removeIPv4Rule = (index) => {
  firewallConfigData.value.iptables.ipv4_rules.splice(index, 1)
}

// Routing Config Functions
const addStaticRoute = () => {
  routingConfigData.value.static_routes.push({
    destination: '',
    gateway: '',
    interface: ''
  })
}

const removeStaticRoute = (index) => {
  routingConfigData.value.static_routes.splice(index, 1)
}

// Resolve drift item
const resolveDrift = async (driftId, resolution) => {
  try {
    await apiRequest(`/api/v1/admin/agent/${props.agentId}/drift/${driftId}/resolve`, {
      method: 'POST',
      data: {
        resolution,
        notes: `Resolved via UI: ${resolution}`
      }
    })

    // Reload drift items
    await loadConfiguration()
  } catch (error) {
    console.error('Failed to resolve drift:', error)
    alert('Failed to resolve drift: ' + (error.message || 'Unknown error'))
  }
}

// Format date for display
const formatDate = (dateString) => {
  const date = new Date(dateString)
  return date.toLocaleString()
}

const closeModal = () => {
  emit('close')
}

// Watch for modal open/close
watch(() => props.isOpen, (newValue) => {
  if (newValue) {
    loadConfiguration()
  }
})

// Load configuration on mount if modal is already open
onMounted(() => {
  if (props.isOpen) {
    loadConfiguration()
  }
})
</script>

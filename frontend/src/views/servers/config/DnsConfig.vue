<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
    <!-- Header -->
    <div class="mb-6">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-2xl font-bold text-gray-900 dark:text-white">DNS Configuration</h2>
          <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
            Configure CoreDNS resolver settings for this site. Changes are automatically synced to the agent.
          </p>
        </div>
        <div class="flex items-center space-x-3">
          <!-- Sync Status Badge -->
          <div class="flex items-center space-x-2">
            <span
              class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
              :class="{
                'bg-success-100 text-success-800 dark:bg-success-900/40 dark:text-success-300': config.sync_status === 'synced',
                'bg-warning-100 text-warning-800 dark:bg-warning-900/40 dark:text-warning-300': config.sync_status === 'pending',
                'bg-error-100 text-error-800 dark:bg-error-900/40 dark:text-error-300': config.sync_status === 'failed'
              }"
            >
              <span class="w-1.5 h-1.5 rounded-full mr-1.5" :class="{
                'bg-success-500': config.sync_status === 'synced',
                'bg-warning-500': config.sync_status === 'pending',
                'bg-error-500': config.sync_status === 'failed'
              }"></span>
              {{ config.sync_status === 'synced' ? 'Synced' : config.sync_status === 'pending' ? 'Pending Sync' : 'Sync Failed' }}
            </span>
            <span class="text-xs text-gray-500 dark:text-gray-400">v{{ config.config_version }}</span>
          </div>
          <!-- Sync Button -->
          <button
            @click="forceSync"
            :disabled="isSyncing"
            class="inline-flex items-center px-3 py-1.5 text-sm font-medium rounded-lg text-white bg-info-600 hover:bg-info-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            <ArrowPathIcon :class="['h-4 w-4 mr-1.5', isSyncing ? 'animate-spin' : '']" />
            {{ isSyncing ? 'Syncing...' : 'Force Sync' }}
          </button>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-2 border-info-500 border-t-transparent"></div>
    </div>

    <!-- Content -->
    <div v-else class="space-y-8">
      <!-- IPv4 Upstream DNS Servers -->
      <div class="bg-gradient-to-br from-info-50 to-primary-50 dark:from-info-900/30 dark:to-primary-900/30 border border-info-200 dark:border-info-800 rounded-xl overflow-hidden">
        <div class="px-6 py-4 border-b border-info-200 dark:border-info-800 bg-white/50 dark:bg-gray-900/50">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-gradient-to-br from-info-500 to-primary-600 rounded-lg">
              <ServerStackIcon class="h-5 w-5 text-white" />
            </div>
            <div>
              <h4 class="text-base font-semibold text-gray-900 dark:text-white">IPv4 Upstream DNS Servers</h4>
              <p class="text-xs text-gray-600 dark:text-gray-400">IPv4 DNS servers to forward queries to (site-specific)</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-5 space-y-4">
          <div v-for="(server, index) in config.upstream_servers" :key="index" class="flex items-center space-x-3">
            <input
              v-model="config.upstream_servers[index]"
              type="text"
              placeholder="10.100.10.8"
              class="flex-1 rounded-lg border border-gray-300 dark:border-gray-600 px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-info-500/20 focus:border-info-500"
            />
            <button
              @click="removeUpstreamServer(index)"
              class="p-2 text-error-500 hover:bg-error-50 dark:hover:bg-error-900/20 rounded-lg transition-colors"
            >
              <TrashIcon class="h-5 w-5" />
            </button>
          </div>
          <button
            @click="addUpstreamServer"
            class="inline-flex items-center px-4 py-2 text-sm font-medium text-info-600 dark:text-info-400 hover:bg-info-50 dark:hover:bg-info-900/20 rounded-lg transition-colors"
          >
            <PlusIcon class="h-4 w-4 mr-1.5" />
            Add IPv4 Server
          </button>
        </div>
      </div>

      <!-- IPv6 Upstream DNS Servers -->
      <div class="bg-gradient-to-br from-secondary-50 to-secondary-50 dark:from-secondary-900/30 dark:to-secondary-900/30 border border-secondary-200 dark:border-secondary-800 rounded-xl overflow-hidden">
        <div class="px-6 py-4 border-b border-secondary-200 dark:border-secondary-800 bg-white/50 dark:bg-gray-900/50">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-gradient-to-br from-secondary-500 to-secondary-600 rounded-lg">
              <ServerStackIcon class="h-5 w-5 text-white" />
            </div>
            <div>
              <h4 class="text-base font-semibold text-gray-900 dark:text-white">IPv6 Upstream DNS Servers</h4>
              <p class="text-xs text-gray-600 dark:text-gray-400">IPv6 DNS servers for dual-stack DNS resolution</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-5 space-y-4">
          <div v-if="config.upstream_servers_ipv6.length === 0" class="text-sm text-gray-500 dark:text-gray-400 italic">
            No IPv6 upstream servers configured. Add servers for dual-stack DNS support.
          </div>
          <div v-for="(server, index) in config.upstream_servers_ipv6" :key="'ipv6-' + index" class="flex items-center space-x-3">
            <input
              v-model="config.upstream_servers_ipv6[index]"
              type="text"
              placeholder="2001:4860:4860::8888"
              class="flex-1 rounded-lg border border-gray-300 dark:border-gray-600 px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-secondary-500/20 focus:border-secondary-500"
            />
            <button
              @click="removeUpstreamServerIPv6(index)"
              class="p-2 text-error-500 hover:bg-error-50 dark:hover:bg-error-900/20 rounded-lg transition-colors"
            >
              <TrashIcon class="h-5 w-5" />
            </button>
          </div>
          <button
            @click="addUpstreamServerIPv6"
            class="inline-flex items-center px-4 py-2 text-sm font-medium text-secondary-600 dark:text-secondary-400 hover:bg-secondary-50 dark:hover:bg-secondary-900/20 rounded-lg transition-colors"
          >
            <PlusIcon class="h-4 w-4 mr-1.5" />
            Add IPv6 Server
          </button>
        </div>
      </div>

      <!-- Cache Settings -->
      <div class="bg-gradient-to-br from-success-50 to-success-50 dark:from-success-900/30 dark:to-success-900/30 border border-success-200 dark:border-success-800 rounded-xl overflow-hidden">
        <div class="px-6 py-4 border-b border-success-200 dark:border-success-800 bg-white/50 dark:bg-gray-900/50">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 bg-gradient-to-br from-success-500 to-success-600 rounded-lg">
                <CircleStackIcon class="h-5 w-5 text-white" />
              </div>
              <div>
                <h4 class="text-base font-semibold text-gray-900 dark:text-white">DNS Cache</h4>
                <p class="text-xs text-gray-600 dark:text-gray-400">Cache DNS responses for faster lookups</p>
              </div>
            </div>
            <label class="relative inline-flex items-center cursor-pointer">
              <input v-model="config.cache_enabled" type="checkbox" class="sr-only peer" />
              <div class="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-success-300 dark:peer-focus:ring-success-800 rounded-full peer dark:bg-gray-700 peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all dark:border-gray-600 peer-checked:bg-success-600"></div>
            </label>
          </div>
        </div>
        <div v-if="config.cache_enabled" class="px-6 py-5 space-y-4">
          <div class="grid grid-cols-2 gap-6">
            <!-- Cache TTL -->
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">Cache TTL (seconds)</label>
              <div class="relative flex items-center">
                <input
                  v-model.number="config.cache_ttl_seconds"
                  type="number"
                  min="60"
                  max="86400"
                  class="w-full rounded-lg border border-gray-300 dark:border-gray-600 pl-4 pr-10 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-success-500/20 focus:border-success-500 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                />
                <div class="absolute right-1 inset-y-1 flex flex-col border-l border-gray-300 dark:border-gray-600">
                  <button
                    type="button"
                    @click="incrementCacheTTL"
                    class="flex-1 px-2 flex items-center justify-center text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-700 rounded-tr-md transition-colors"
                  >
                    <ChevronUpIcon class="h-3 w-3" />
                  </button>
                  <button
                    type="button"
                    @click="decrementCacheTTL"
                    class="flex-1 px-2 flex items-center justify-center text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-700 rounded-br-md transition-colors"
                  >
                    <ChevronDownIcon class="h-3 w-3" />
                  </button>
                </div>
              </div>
            </div>
            <!-- Max Cache Size -->
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">Max Cache Size</label>
              <div class="relative flex items-center">
                <input
                  v-model.number="config.cache_max_size"
                  type="number"
                  min="1000"
                  max="100000"
                  class="w-full rounded-lg border border-gray-300 dark:border-gray-600 pl-4 pr-10 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-success-500/20 focus:border-success-500 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                />
                <div class="absolute right-1 inset-y-1 flex flex-col border-l border-gray-300 dark:border-gray-600">
                  <button
                    type="button"
                    @click="incrementCacheSize"
                    class="flex-1 px-2 flex items-center justify-center text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-700 rounded-tr-md transition-colors"
                  >
                    <ChevronUpIcon class="h-3 w-3" />
                  </button>
                  <button
                    type="button"
                    @click="decrementCacheSize"
                    class="flex-1 px-2 flex items-center justify-center text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-700 rounded-br-md transition-colors"
                  >
                    <ChevronDownIcon class="h-3 w-3" />
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Security Settings -->
      <div class="bg-gradient-to-br from-secondary-50 to-pink-50 dark:from-secondary-900/30 dark:to-pink-900/30 border border-secondary-200 dark:border-secondary-800 rounded-xl overflow-hidden">
        <div class="px-6 py-4 border-b border-secondary-200 dark:border-secondary-800 bg-white/50 dark:bg-gray-900/50">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-gradient-to-br from-secondary-500 to-pink-600 rounded-lg">
              <ShieldCheckIcon class="h-5 w-5 text-white" />
            </div>
            <div>
              <h4 class="text-base font-semibold text-gray-900 dark:text-white">Security & Validation</h4>
              <p class="text-xs text-gray-600 dark:text-gray-400">DNSSEC validation and query logging</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-5 space-y-4">
          <div class="flex items-center justify-between p-4 bg-white dark:bg-gray-800/50 rounded-lg border border-gray-200 dark:border-gray-700">
            <div>
              <div class="text-sm font-medium text-gray-900 dark:text-white">DNSSEC Validation</div>
              <div class="text-xs text-gray-500 dark:text-gray-400">Validate DNS responses using DNSSEC</div>
            </div>
            <label class="relative inline-flex items-center cursor-pointer">
              <input v-model="config.dnssec_enabled" type="checkbox" class="sr-only peer" />
              <div class="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-secondary-300 dark:peer-focus:ring-secondary-800 rounded-full peer dark:bg-gray-700 peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all dark:border-gray-600 peer-checked:bg-secondary-600"></div>
            </label>
          </div>
          <div class="flex items-center justify-between p-4 bg-white dark:bg-gray-800/50 rounded-lg border border-gray-200 dark:border-gray-700">
            <div>
              <div class="text-sm font-medium text-gray-900 dark:text-white">Query Logging</div>
              <div class="text-xs text-gray-500 dark:text-gray-400">Log DNS queries (denial and errors)</div>
            </div>
            <label class="relative inline-flex items-center cursor-pointer">
              <input v-model="config.logging_enabled" type="checkbox" class="sr-only peer" />
              <div class="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-secondary-300 dark:peer-focus:ring-secondary-800 rounded-full peer dark:bg-gray-700 peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all dark:border-gray-600 peer-checked:bg-secondary-600"></div>
            </label>
          </div>
        </div>
      </div>

      <!-- Advanced Settings -->
      <div class="bg-gradient-to-br from-gray-50 to-slate-50 dark:from-gray-900/30 dark:to-slate-900/30 border border-gray-200 dark:border-gray-700 rounded-xl overflow-visible">
        <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700 bg-white/50 dark:bg-gray-900/50">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-gradient-to-br from-gray-500 to-slate-600 rounded-lg">
              <CogIcon class="h-5 w-5 text-white" />
            </div>
            <div>
              <h4 class="text-base font-semibold text-gray-900 dark:text-white">Advanced Settings</h4>
              <p class="text-xs text-gray-600 dark:text-gray-400">Port configuration and bind mode</p>
            </div>
          </div>
        </div>
        <div class="px-6 pt-5 pb-24">
          <div class="grid grid-cols-3 gap-6">
            <!-- CoreDNS Port -->
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">CoreDNS Port</label>
              <div class="relative flex items-center">
                <input
                  v-model.number="config.coredns_port"
                  type="number"
                  min="1"
                  max="65535"
                  class="w-full rounded-lg border border-gray-300 dark:border-gray-600 pl-4 pr-10 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-gray-500/20 focus:border-gray-500 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                />
                <div class="absolute right-1 inset-y-1 flex flex-col border-l border-gray-300 dark:border-gray-600">
                  <button
                    type="button"
                    @click="incrementPort('coredns_port')"
                    class="flex-1 px-2 flex items-center justify-center text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-700 rounded-tr-md transition-colors"
                  >
                    <ChevronUpIcon class="h-3 w-3" />
                  </button>
                  <button
                    type="button"
                    @click="decrementPort('coredns_port')"
                    class="flex-1 px-2 flex items-center justify-center text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-700 rounded-br-md transition-colors"
                  >
                    <ChevronDownIcon class="h-3 w-3" />
                  </button>
                </div>
              </div>
            </div>
            <!-- Prometheus Port -->
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">Prometheus Port</label>
              <div class="relative flex items-center">
                <input
                  v-model.number="config.prometheus_port"
                  type="number"
                  min="1"
                  max="65535"
                  class="w-full rounded-lg border border-gray-300 dark:border-gray-600 pl-4 pr-10 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-gray-500/20 focus:border-gray-500 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                />
                <div class="absolute right-1 inset-y-1 flex flex-col border-l border-gray-300 dark:border-gray-600">
                  <button
                    type="button"
                    @click="incrementPort('prometheus_port')"
                    class="flex-1 px-2 flex items-center justify-center text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-700 rounded-tr-md transition-colors"
                  >
                    <ChevronUpIcon class="h-3 w-3" />
                  </button>
                  <button
                    type="button"
                    @click="decrementPort('prometheus_port')"
                    class="flex-1 px-2 flex items-center justify-center text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-700 rounded-br-md transition-colors"
                  >
                    <ChevronDownIcon class="h-3 w-3" />
                  </button>
                </div>
              </div>
            </div>
            <!-- Health Port -->
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">Health Port</label>
              <div class="relative flex items-center">
                <input
                  v-model.number="config.health_port"
                  type="number"
                  min="1"
                  max="65535"
                  class="w-full rounded-lg border border-gray-300 dark:border-gray-600 pl-4 pr-10 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-gray-500/20 focus:border-gray-500 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                />
                <div class="absolute right-1 inset-y-1 flex flex-col border-l border-gray-300 dark:border-gray-600">
                  <button
                    type="button"
                    @click="incrementPort('health_port')"
                    class="flex-1 px-2 flex items-center justify-center text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-700 rounded-tr-md transition-colors"
                  >
                    <ChevronUpIcon class="h-3 w-3" />
                  </button>
                  <button
                    type="button"
                    @click="decrementPort('health_port')"
                    class="flex-1 px-2 flex items-center justify-center text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-700 rounded-br-md transition-colors"
                  >
                    <ChevronDownIcon class="h-3 w-3" />
                  </button>
                </div>
              </div>
            </div>
          </div>
          <!-- Bind Mode Dropdown -->
          <div class="mt-4">
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">Bind Mode</label>
            <Menu as="div" class="relative">
              <MenuButton class="relative w-full cursor-default rounded-lg bg-white dark:bg-gray-900 border border-gray-300 dark:border-gray-600 py-2.5 pl-4 pr-10 text-left focus:outline-none focus:ring-2 focus:ring-gray-500/20 focus:border-gray-500">
                <span class="flex items-center">
                  <span class="block truncate text-gray-900 dark:text-white">{{ selectedBindModeLabel }}</span>
                  <span class="ml-2 text-xs text-gray-500 dark:text-gray-400">({{ selectedBindModeDescription }})</span>
                </span>
                <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-3">
                  <ChevronUpDownIcon class="h-5 w-5 text-gray-400" aria-hidden="true" />
                </span>
              </MenuButton>
              <transition
                enter-active-class="transition duration-100 ease-out"
                enter-from-class="transform scale-95 opacity-0"
                enter-to-class="transform scale-100 opacity-100"
                leave-active-class="transition duration-75 ease-in"
                leave-from-class="transform scale-100 opacity-100"
                leave-to-class="transform scale-95 opacity-0"
              >
                <MenuItems class="absolute z-50 mt-1 w-full overflow-auto rounded-lg bg-white dark:bg-gray-800 py-1 shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none border border-gray-200 dark:border-gray-700">
                  <MenuItem v-for="option in bindModeOptions" :key="option.value" v-slot="{ active }">
                    <button
                      type="button"
                      @click="config.bind_mode = option.value"
                      :class="[
                        active ? 'bg-gray-100 dark:bg-gray-700' : '',
                        config.bind_mode === option.value ? 'bg-gray-50 dark:bg-gray-700/50' : '',
                        'w-full text-left px-4 py-2.5 text-sm cursor-pointer'
                      ]"
                    >
                      <div class="flex items-center justify-between">
                        <div>
                          <span class="font-medium text-gray-900 dark:text-white">{{ option.label }}</span>
                          <span class="ml-2 text-xs text-gray-500 dark:text-gray-400">({{ option.description }})</span>
                        </div>
                        <CheckIcon v-if="config.bind_mode === option.value" class="h-4 w-4 text-info-600 dark:text-info-400" />
                      </div>
                    </button>
                  </MenuItem>
                </MenuItems>
              </transition>
            </Menu>
          </div>
        </div>
      </div>

      <!-- Save Button -->
      <div class="flex justify-end pt-4 border-t border-gray-200 dark:border-gray-700">
        <button
          @click="saveConfig"
          :disabled="isSaving"
          class="inline-flex items-center px-6 py-2.5 text-sm font-medium rounded-lg text-white bg-info-600 hover:bg-info-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          <CheckIcon v-if="!isSaving" class="h-4 w-4 mr-2" />
          <div v-else class="animate-spin rounded-full h-4 w-4 border-2 border-white border-t-transparent mr-2"></div>
          {{ isSaving ? 'Saving...' : 'Save Configuration' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch, computed } from 'vue'
import { useRoute } from 'vue-router'
import { apiRequest } from '@/config/api'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import {
  ServerStackIcon,
  CircleStackIcon,
  ShieldCheckIcon,
  CogIcon,
  ArrowPathIcon,
  PlusIcon,
  TrashIcon,
  CheckIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  ChevronUpDownIcon
} from '@heroicons/vue/24/outline'

const route = useRoute()

// Reactive state
const isLoading = ref(true)
const isSaving = ref(false)
const isSyncing = ref(false)

interface DnsConfig {
  upstream_servers: string[]
  upstream_servers_ipv6: string[]
  bind_mode: string
  coredns_port: number
  prometheus_port: number
  health_port: number
  cache_enabled: boolean
  cache_ttl_seconds: number
  cache_max_size: number
  dnssec_enabled: boolean
  logging_enabled: boolean
  log_queries: boolean
  config_version: number
  sync_status: string
}

const config = ref<DnsConfig>({
  upstream_servers: ['10.100.10.8', '10.100.11.8'],
  upstream_servers_ipv6: [],
  bind_mode: 'all',
  coredns_port: 5353,
  prometheus_port: 9153,
  health_port: 8180,
  cache_enabled: true,
  cache_ttl_seconds: 600,
  cache_max_size: 10000,
  dnssec_enabled: true,
  logging_enabled: true,
  log_queries: false,
  config_version: 0,
  sync_status: 'pending'
})

// Load configuration
async function loadConfig() {
  isLoading.value = true
  try {
    const serverId = route.params.serverId
    const response = await apiRequest(`/sites/${serverId}/dns`)
    if (response && response.config) {
      config.value = {
        ...config.value,
        ...response.config
      }
    }
  } catch (error) {
    console.error('Failed to load DNS config:', error)
  } finally {
    isLoading.value = false
  }
}

// Save configuration
async function saveConfig() {
  isSaving.value = true
  try {
    const serverId = route.params.serverId
    await apiRequest(`/sites/${serverId}/dns`, {
      method: 'PUT',
      body: JSON.stringify(config.value)
    })
    // Reload to get updated version
    await loadConfig()
  } catch (error) {
    console.error('Failed to save DNS config:', error)
  } finally {
    isSaving.value = false
  }
}

// Force sync to agent
async function forceSync() {
  isSyncing.value = true
  try {
    const serverId = route.params.serverId
    await apiRequest(`/sites/${serverId}/dns/sync`, {
      method: 'POST'
    })
    // Reload to get updated status
    await loadConfig()
  } catch (error) {
    console.error('Failed to sync DNS config:', error)
  } finally {
    isSyncing.value = false
  }
}

// IPv4 Upstream server management
function addUpstreamServer() {
  config.value.upstream_servers.push('')
}

function removeUpstreamServer(index: number) {
  config.value.upstream_servers.splice(index, 1)
}

// IPv6 Upstream server management
function addUpstreamServerIPv6() {
  config.value.upstream_servers_ipv6.push('')
}

function removeUpstreamServerIPv6(index: number) {
  config.value.upstream_servers_ipv6.splice(index, 1)
}

// Bind mode options
const bindModeOptions = [
  { value: 'all', label: 'All Interfaces', description: 'Required for namespace DNS' },
  { value: 'localhost', label: 'Localhost Only', description: '127.0.0.1' },
  { value: 'veth', label: 'VPN Interfaces Only', description: 'WireGuard/OpenVPN interfaces' }
]

const selectedBindModeLabel = computed(() => {
  const option = bindModeOptions.find(o => o.value === config.value.bind_mode)
  return option ? option.label : 'Select bind mode'
})

const selectedBindModeDescription = computed(() => {
  const option = bindModeOptions.find(o => o.value === config.value.bind_mode)
  return option ? option.description : ''
})

// Port increment/decrement helpers
function incrementPort(field: 'coredns_port' | 'prometheus_port' | 'health_port') {
  if (config.value[field] < 65535) {
    config.value[field]++
  }
}

function decrementPort(field: 'coredns_port' | 'prometheus_port' | 'health_port') {
  if (config.value[field] > 1) {
    config.value[field]--
  }
}

// Cache increment/decrement helpers
function incrementCacheTTL() {
  if (config.value.cache_ttl_seconds < 86400) {
    config.value.cache_ttl_seconds += 60
  }
}

function decrementCacheTTL() {
  if (config.value.cache_ttl_seconds > 60) {
    config.value.cache_ttl_seconds -= 60
  }
}

function incrementCacheSize() {
  if (config.value.cache_max_size < 100000) {
    config.value.cache_max_size += 1000
  }
}

function decrementCacheSize() {
  if (config.value.cache_max_size > 1000) {
    config.value.cache_max_size -= 1000
  }
}

onMounted(() => {
  loadConfig()
})
</script>

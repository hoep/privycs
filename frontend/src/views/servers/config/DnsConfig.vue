<template>
  <div class="card p-6">
    <!-- Header -->
    <div class="mb-6">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-2xl font-bold text-text">DNS Configuration</h2>
          <p class="mt-2 text-sm text-text-secondary">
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
                'bg-info-100 text-info-800 dark:bg-info-900/40 dark:text-info-300': config.sync_status === 'syncing',
                'bg-warning-100 text-warning-800 dark:bg-warning-900/40 dark:text-warning-300': config.sync_status === 'pending',
                'bg-error-100 text-error-800 dark:bg-error-900/40 dark:text-error-300': config.sync_status === 'failed'
              }"
            >
              <span class="w-1.5 h-1.5 rounded-full mr-1.5" :class="{
                'bg-success-500': config.sync_status === 'synced',
                'bg-info-500 animate-pulse': config.sync_status === 'syncing',
                'bg-warning-500': config.sync_status === 'pending',
                'bg-error-500': config.sync_status === 'failed'
              }"></span>
              {{ getSyncStatusLabel(config.sync_status) }}
            </span>
            <span class="text-xs text-text-tertiary">v{{ config.config_version }}</span>
          </div>
          <!-- Sync Button -->
          <button
            @click="forceSync"
            :disabled="isSyncing"
            class="inline-flex items-center px-3 py-1.5 text-sm font-medium rounded-lg text-white bg-primary-600 hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            <ArrowPathIcon :class="['h-4 w-4 mr-1.5', isSyncing ? 'animate-spin' : '']" />
            {{ isSyncing ? 'Syncing...' : 'Force Sync' }}
          </button>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-2 border-primary-500 border-t-transparent"></div>
    </div>

    <!-- Content -->
    <div v-else class="space-y-8">

      <!-- VPN Client DNS Server Mode (NEW - at the top) -->
      <div class="bg-primary-50 dark:bg-primary-900/30 border border-primary-200 dark:border-primary-800 rounded-xl overflow-hidden">
        <div class="px-6 py-4 border-b border-primary-200 dark:border-primary-800 bg-surface/50">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-primary-600 rounded-lg">
              <GlobeAltIcon class="h-5 w-5 text-white" />
            </div>
            <div>
              <h4 class="text-base font-semibold text-text">VPN Client DNS Server</h4>
              <p class="text-xs text-text-secondary">Choose which DNS server VPN clients (WireGuard, OpenVPN, IPSec) will use</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-5 space-y-4">
          <!-- Mode Selection -->
          <div class="grid grid-cols-2 gap-4">
            <!-- Privycs DNS Option -->
            <label
              class="relative flex cursor-pointer rounded-xl border-2 p-4 transition-all"
              :class="dnsServerMode === 'privycs'
                ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                : 'border-border hover:border-primary-300'"
            >
              <input type="radio" v-model="dnsServerMode" value="privycs" class="sr-only" />
              <div class="flex items-start space-x-3">
                <div class="flex-shrink-0 mt-0.5">
                  <div class="w-5 h-5 rounded-full border-2 flex items-center justify-center"
                    :class="dnsServerMode === 'privycs' ? 'border-primary-600' : 'border-border'">
                    <div v-if="dnsServerMode === 'privycs'" class="w-2.5 h-2.5 rounded-full bg-primary-600"></div>
                  </div>
                </div>
                <div>
                  <span class="text-sm font-semibold text-text">Privycs DNS (CoreDNS)</span>
                  <p class="mt-1 text-xs text-text-tertiary">CoreDNS on this agent handles all VPN client DNS queries. Enables internal domain resolution.</p>
                  <div v-if="dnsServerMode === 'privycs'" class="mt-2 px-3 py-1.5 bg-surface rounded-lg border border-border">
                    <span class="text-xs text-text-secondary">DNS Server: </span>
                    <span class="text-xs font-mono text-text font-medium">{{ dnsIPv4Primary || 'auto-detected' }}</span>
                  </div>
                </div>
              </div>
            </label>

            <!-- Custom DNS Option -->
            <label
              class="relative flex cursor-pointer rounded-xl border-2 p-4 transition-all"
              :class="dnsServerMode === 'custom'
                ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
                : 'border-border hover:border-primary-300'"
            >
              <input type="radio" v-model="dnsServerMode" value="custom" class="sr-only" />
              <div class="flex items-start space-x-3">
                <div class="flex-shrink-0 mt-0.5">
                  <div class="w-5 h-5 rounded-full border-2 flex items-center justify-center"
                    :class="dnsServerMode === 'custom' ? 'border-primary-600' : 'border-border'">
                    <div v-if="dnsServerMode === 'custom'" class="w-2.5 h-2.5 rounded-full bg-primary-600"></div>
                  </div>
                </div>
                <div>
                  <span class="text-sm font-semibold text-text">Custom DNS Servers</span>
                  <p class="mt-1 text-xs text-text-tertiary">Specify custom DNS servers for VPN clients. Internal domain resolution may not work.</p>
                </div>
              </div>
            </label>
          </div>

          <!-- Custom DNS Inputs (only when custom mode) -->
          <div v-if="dnsServerMode === 'custom'" class="grid grid-cols-2 gap-4 pt-2">
            <div>
              <label class="block text-sm font-medium text-text-secondary mb-1">Primary DNS</label>
              <input
                v-model="dnsIPv4Primary"
                type="text"
                placeholder="e.g., 8.8.8.8"
                class="w-full rounded-lg border border-border px-4 py-2.5 text-text bg-surface focus:outline-none focus:ring-2 focus:ring-primary-500/20 focus:border-primary-500 font-mono text-sm"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-text-secondary mb-1">Secondary DNS</label>
              <input
                v-model="dnsIPv4Secondary"
                type="text"
                placeholder="e.g., 8.8.4.4"
                class="w-full rounded-lg border border-border px-4 py-2.5 text-text bg-surface focus:outline-none focus:ring-2 focus:ring-primary-500/20 focus:border-primary-500 font-mono text-sm"
              />
            </div>
          </div>

          <!-- DNS Test Button -->
          <div class="flex items-center space-x-3 pt-2 border-t border-primary-200 dark:border-primary-800">
            <button
              @click="runDNSTest"
              :disabled="isTesting || !currentDNSServer"
              class="inline-flex items-center px-3 py-1.5 text-sm font-medium rounded-lg border transition-colors"
              :class="isTesting
                ? 'border-border text-text-tertiary cursor-not-allowed'
                : 'border-primary-300 dark:border-primary-700 text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20'"
            >
              <div v-if="isTesting" class="animate-spin rounded-full h-4 w-4 border-2 border-primary-500 border-t-transparent mr-1.5"></div>
              <SignalIcon v-else class="h-4 w-4 mr-1.5" />
              Test DNS
            </button>
            <!-- Test Result -->
            <div v-if="dnsTestResult" class="flex items-center space-x-2 text-sm">
              <CheckCircleIcon v-if="dnsTestResult.success" class="h-5 w-5 text-success-500" />
              <XCircleIcon v-else class="h-5 w-5 text-error-500" />
              <span :class="dnsTestResult.success ? 'text-success-700 dark:text-success-300' : 'text-error-700 dark:text-error-300'">
                <template v-if="dnsTestResult.success">
                  {{ dnsTestResult.result }} ({{ dnsTestResult.latency_ms.toFixed(1) }}ms)
                </template>
                <template v-else>
                  {{ dnsTestResult.error || 'DNS test failed' }}
                </template>
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- IPv4 Upstream DNS Servers -->
      <div class="bg-primary-50 dark:bg-primary-900/30 border border-primary-200 dark:border-primary-800 rounded-xl overflow-hidden">
        <div class="px-6 py-4 border-b border-primary-200 dark:border-primary-800 bg-surface/50">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-primary-600 rounded-lg">
              <ServerStackIcon class="h-5 w-5 text-white" />
            </div>
            <div>
              <h4 class="text-base font-semibold text-text">IPv4 Upstream DNS Servers</h4>
              <p class="text-xs text-text-secondary">IPv4 DNS servers CoreDNS forwards queries to (site-specific)</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-5 space-y-4">
          <div v-for="(server, index) in config.upstream_servers" :key="index" class="flex items-center space-x-3">
            <input
              v-model="config.upstream_servers[index]"
              type="text"
              placeholder="10.100.10.8"
              class="flex-1 rounded-lg border border-border px-4 py-2.5 text-text bg-surface focus:outline-none focus:ring-2 focus:ring-primary-500/20 focus:border-primary-500"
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
            class="inline-flex items-center px-4 py-2 text-sm font-medium text-primary-600 dark:text-primary-400 hover:bg-info-50 dark:hover:bg-info-900/20 rounded-lg transition-colors"
          >
            <PlusIcon class="h-4 w-4 mr-1.5" />
            Add IPv4 Server
          </button>
        </div>
      </div>

      <!-- IPv6 Upstream DNS Servers -->
      <div class="bg-primary-50 dark:bg-primary-900/30 border border-primary-200 dark:border-primary-800 rounded-xl overflow-hidden">
        <div class="px-6 py-4 border-b border-primary-200 dark:border-primary-800 bg-surface/50">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-primary-600 rounded-lg">
              <ServerStackIcon class="h-5 w-5 text-white" />
            </div>
            <div>
              <h4 class="text-base font-semibold text-text">IPv6 Upstream DNS Servers</h4>
              <p class="text-xs text-text-secondary">IPv6 DNS servers for dual-stack DNS resolution</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-5 space-y-4">
          <div v-if="config.upstream_servers_ipv6.length === 0" class="text-sm text-text-tertiary italic">
            No IPv6 upstream servers configured. Add servers for dual-stack DNS support.
          </div>
          <div v-for="(server, index) in config.upstream_servers_ipv6" :key="'ipv6-' + index" class="flex items-center space-x-3">
            <input
              v-model="config.upstream_servers_ipv6[index]"
              type="text"
              placeholder="2001:4860:4860::8888"
              class="flex-1 rounded-lg border border-border px-4 py-2.5 text-text bg-surface focus:outline-none focus:ring-2 focus:ring-primary-500/20 focus:border-secondary-500"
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
            class="inline-flex items-center px-4 py-2 text-sm font-medium text-primary-600 dark:text-primary-400 hover:bg-secondary-50 dark:hover:bg-secondary-900/20 rounded-lg transition-colors"
          >
            <PlusIcon class="h-4 w-4 mr-1.5" />
            Add IPv6 Server
          </button>
        </div>
      </div>

      <!-- Cache Settings -->
      <div class="bg-primary-50 dark:bg-primary-900/30 border border-primary-200 dark:border-primary-800 rounded-xl overflow-hidden">
        <div class="px-6 py-4 border-b border-primary-200 dark:border-primary-800 bg-surface/50">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 bg-success-600 rounded-lg">
                <CircleStackIcon class="h-5 w-5 text-white" />
              </div>
              <div>
                <h4 class="text-base font-semibold text-text">DNS Cache</h4>
                <p class="text-xs text-text-secondary">Cache DNS responses for faster lookups</p>
              </div>
            </div>
            <label class="relative inline-flex items-center cursor-pointer">
              <input v-model="config.cache_enabled" type="checkbox" class="sr-only peer" />
              <div class="w-11 h-6 bg-surface-tertiary peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-primary-300 dark:peer-focus:ring-primary-800 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-border after:border after:rounded-full after:h-5 after:w-5 after:transition-all border-border-secondary peer-checked:bg-primary-600"></div>
            </label>
          </div>
        </div>
        <div v-if="config.cache_enabled" class="px-6 py-5 space-y-4">
          <div class="grid grid-cols-2 gap-6">
            <!-- Cache TTL -->
            <div>
              <label class="block text-sm font-medium text-text-secondary mb-2">Cache TTL (seconds)</label>
              <NumberInput
                v-model="config.cache_ttl_seconds"
                :min="60"
                :max="86400"
                :step="60"
                input-class="rounded-lg border border-border pl-4 py-2.5 text-text bg-surface focus:outline-none focus:ring-2 focus:ring-primary-500/20 focus:border-success-500"
              />
            </div>
            <!-- Max Cache Size -->
            <div>
              <label class="block text-sm font-medium text-text-secondary mb-2">Max Cache Size</label>
              <NumberInput
                v-model="config.cache_max_size"
                :min="1000"
                :max="100000"
                :step="1000"
                input-class="rounded-lg border border-border pl-4 py-2.5 text-text bg-surface focus:outline-none focus:ring-2 focus:ring-primary-500/20 focus:border-success-500"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- Security Settings -->
      <div class="bg-primary-50 dark:bg-primary-900/30 border border-primary-200 dark:border-primary-800 rounded-xl overflow-hidden">
        <div class="px-6 py-4 border-b border-primary-200 dark:border-primary-800 bg-surface/50">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-primary-600 rounded-lg">
              <ShieldCheckIcon class="h-5 w-5 text-white" />
            </div>
            <div>
              <h4 class="text-base font-semibold text-text">Security & Validation</h4>
              <p class="text-xs text-text-secondary">DNSSEC validation and query logging</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-5 space-y-4">
          <div class="flex items-center justify-between p-4 bg-surface-primary rounded-lg border border-border">
            <div>
              <div class="text-sm font-medium text-text">DNSSEC Validation</div>
              <div class="text-xs text-text-tertiary">Validate DNS responses using DNSSEC</div>
            </div>
            <label class="relative inline-flex items-center cursor-pointer">
              <input v-model="config.dnssec_enabled" type="checkbox" class="sr-only peer" />
              <div class="w-11 h-6 bg-surface-tertiary peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-primary-300 dark:peer-focus:ring-primary-800 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-border after:border after:rounded-full after:h-5 after:w-5 after:transition-all border-border-secondary peer-checked:bg-primary-600"></div>
            </label>
          </div>
          <div class="flex items-center justify-between p-4 bg-surface-primary rounded-lg border border-border">
            <div>
              <div class="text-sm font-medium text-text">Query Logging</div>
              <div class="text-xs text-text-tertiary">Log DNS queries (denial and errors)</div>
            </div>
            <label class="relative inline-flex items-center cursor-pointer">
              <input v-model="config.logging_enabled" type="checkbox" class="sr-only peer" />
              <div class="w-11 h-6 bg-surface-tertiary peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-primary-300 dark:peer-focus:ring-primary-800 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-border after:border after:rounded-full after:h-5 after:w-5 after:transition-all border-border-secondary peer-checked:bg-primary-600"></div>
            </label>
          </div>
        </div>
      </div>

      <!-- Advanced Settings -->
      <div class="card overflow-visible">
        <div class="px-6 py-4 border-b border-border bg-surface/50">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-surface-tertiary rounded-lg">
              <CogIcon class="h-5 w-5 text-text-secondary" />
            </div>
            <div>
              <h4 class="text-base font-semibold text-text">Advanced Settings</h4>
              <p class="text-xs text-text-secondary">Port configuration and bind mode</p>
            </div>
          </div>
        </div>
        <div class="px-6 pt-5 pb-24">
          <div class="grid grid-cols-3 gap-6">
            <!-- CoreDNS Port -->
            <div>
              <label class="block text-sm font-medium text-text-secondary mb-2">CoreDNS Port</label>
              <NumberInput
                v-model="config.coredns_port"
                :min="1"
                :max="65535"
                input-class="rounded-lg border border-border pl-4 py-2.5 text-text bg-surface focus:outline-none focus:ring-2 focus:ring-primary-500/20 focus:border-primary-500"
              />
            </div>
            <!-- Prometheus Port -->
            <div>
              <label class="block text-sm font-medium text-text-secondary mb-2">Prometheus Port</label>
              <NumberInput
                v-model="config.prometheus_port"
                :min="1"
                :max="65535"
                input-class="rounded-lg border border-border pl-4 py-2.5 text-text bg-surface focus:outline-none focus:ring-2 focus:ring-primary-500/20 focus:border-primary-500"
              />
            </div>
            <!-- Health Port -->
            <div>
              <label class="block text-sm font-medium text-text-secondary mb-2">Health Port</label>
              <NumberInput
                v-model="config.health_port"
                :min="1"
                :max="65535"
                input-class="rounded-lg border border-border pl-4 py-2.5 text-text bg-surface focus:outline-none focus:ring-2 focus:ring-primary-500/20 focus:border-primary-500"
              />
            </div>
          </div>
          <!-- Bind Mode Dropdown -->
          <div class="mt-4">
            <label class="block text-sm font-medium text-text-secondary mb-2">Bind Mode</label>
            <Menu as="div" class="relative">
              <MenuButton class="relative w-full cursor-default rounded-lg bg-surface border border-border py-2.5 pl-4 pr-10 text-left focus:outline-none focus:ring-2 focus:ring-primary-500/20 focus:border-primary-500">
                <span class="flex items-center">
                  <span class="block truncate text-text">{{ selectedBindModeLabel }}</span>
                  <span class="ml-2 text-xs text-text-tertiary">({{ selectedBindModeDescription }})</span>
                </span>
                <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-3">
                  <ChevronUpDownIcon class="h-5 w-5 text-text-tertiary" aria-hidden="true" />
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
                <MenuItems class="absolute z-50 mt-1 w-full overflow-auto rounded-lg bg-surface py-1 shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none border border-border">
                  <MenuItem v-for="option in bindModeOptions" :key="option.value" v-slot="{ active }">
                    <button
                      type="button"
                      @click="config.bind_mode = option.value"
                      :class="[
                        active ? 'bg-surface-secondary' : '',
                        config.bind_mode === option.value ? 'bg-surface-secondary/50' : '',
                        'w-full text-left px-4 py-2.5 text-sm cursor-pointer'
                      ]"
                    >
                      <div class="flex items-center justify-between">
                        <div>
                          <span class="font-medium text-text">{{ option.label }}</span>
                          <span class="ml-2 text-xs text-text-tertiary">({{ option.description }})</span>
                        </div>
                        <CheckIcon v-if="config.bind_mode === option.value" class="h-4 w-4 text-primary-600 dark:text-primary-400" />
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
      <div class="flex justify-end pt-4 border-t border-border">
        <button
          @click="saveConfig"
          :disabled="isSaving"
          class="inline-flex items-center px-6 py-2.5 text-sm font-medium rounded-lg text-white bg-primary-600 hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          <CheckIcon v-if="!isSaving" class="h-4 w-4 mr-2" />
          <div v-else class="animate-spin rounded-full h-4 w-4 border-2 border-white border-t-transparent mr-2"></div>
          {{ isSaving ? 'Saving...' : 'Save Configuration' }}
        </button>
      </div>
    </div>

    <!-- ===========================================================
         DNS Bypass Enforcement (v0.8.3.0)
         Per-agent iptables enforcement that drops DoT (TCP/UDP 853)
         and DoH (TCP/UDP 443 to known public-DNS resolver IPs).
         Without this, smartphone OS Private DNS / browser Secure-DNS
         silently bypass the gateway's pushed DNS, defeating local
         AdGuard / blocklist filtering.
         =========================================================== -->
    <div v-if="!isLoading" class="mt-8 space-y-6">
      <div class="border-t border-border pt-6">
        <h3 class="text-lg font-semibold text-text mb-1 flex items-center">
          <ShieldCheckIcon class="h-5 w-5 mr-2 text-primary-500" />
          DNS Bypass Enforcement
        </h3>
        <p class="text-sm text-text-secondary mb-4">
          Block client-side DoT/DoH attempts so all DNS goes through this site's resolver. Required for AdGuard / blocklists to actually filter mobile-OS and browser traffic.
        </p>

        <div class="space-y-3">
          <label
            v-for="opt in enforcementModeOptions"
            :key="opt.value"
            class="flex items-start p-3 rounded-lg border cursor-pointer transition-colors"
            :class="enforcement.dns_enforcement_mode === opt.value
              ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20'
              : 'border-border hover:border-primary-300'"
          >
            <input
              type="radio"
              v-model="enforcement.dns_enforcement_mode"
              :value="opt.value"
              class="mt-1 mr-3"
            />
            <div class="flex-1">
              <div class="font-medium text-text">{{ opt.label }}</div>
              <div class="text-xs text-text-secondary mt-1">{{ opt.description }}</div>
            </div>
          </label>
        </div>

        <div class="mt-4 p-3 rounded bg-info-50 dark:bg-info-900/20 text-xs text-text-secondary">
          <strong>How this works:</strong> the agent maintains an iptables chain
          <code class="px-1 bg-surface rounded">PRIVYCS_DNS_ENFORCE</code> in <code class="px-1 bg-surface rounded">FORWARD</code>
          plus an ipset of well-known public DoH resolver IPs (Cloudflare, Google, Quad9, AdGuard public, AliDNS, NextDNS, OpenDNS).
          Only forwarded VPN-client traffic is filtered; the gateway's own outbound is unaffected.
          Hardcoded-DoH apps that use IPs not in the curated set may still bypass — check the changelog for the current list and propose additions.
        </div>

        <div class="flex justify-end mt-4">
          <button
            @click="saveDnsEnforcement"
            :disabled="isSavingEnforcement || !agentId"
            class="inline-flex items-center px-4 py-2 text-sm font-medium rounded-lg text-white bg-primary-600 hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            <CheckIcon v-if="!isSavingEnforcement" class="h-4 w-4 mr-2" />
            <div v-else class="animate-spin rounded-full h-4 w-4 border-2 border-white border-t-transparent mr-2"></div>
            {{ isSavingEnforcement ? 'Applying...' : 'Apply Enforcement' }}
          </button>
        </div>

        <p v-if="enforcementSavedAt" class="mt-2 text-xs text-success-600 dark:text-success-400">
          Applied — agent rebuilt iptables chain at {{ enforcementSavedAt }}
        </p>
        <p v-if="enforcementError" class="mt-2 text-xs text-error-600 dark:text-error-400">
          {{ enforcementError }}
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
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
  ChevronUpDownIcon,
  GlobeAltIcon,
  SignalIcon,
  CheckCircleIcon,
  XCircleIcon
} from '@heroicons/vue/24/outline'
import NumberInput from '@/components/ui/NumberInput.vue'

const route = useRoute()

// Reactive state
const isLoading = ref(true)
const isSaving = ref(false)
const isSyncing = ref(false)
const isTesting = ref(false)

// DNS server mode state
const dnsServerMode = ref('custom')
const dnsIPv4Primary = ref('')
const dnsIPv4Secondary = ref('')

// DNS test result
const dnsTestResult = ref<{ success: boolean; latency_ms: number; result: string; error?: string } | null>(null)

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

// Computed: current DNS server for testing
const currentDNSServer = computed(() => {
  return dnsIPv4Primary.value || ''
})

// Load configuration
async function loadConfig() {
  isLoading.value = true
  try {
    const serverId = route.params.serverId
    const response = await apiRequest(`/api/v1/sites/${serverId}/dns`)
    if (response && response.config) {
      config.value = {
        ...config.value,
        ...response.config
      }
    }
    // Load dns_server_mode fields from extended response
    if (response) {
      dnsServerMode.value = response.dns_server_mode || 'custom'
      dnsIPv4Primary.value = response.dns_ipv4_primary || ''
      dnsIPv4Secondary.value = response.dns_ipv4_secondary || ''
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
    await apiRequest(`/api/v1/sites/${serverId}/dns`, {
      method: 'PUT',
      body: JSON.stringify({
        ...config.value,
        dns_server_mode: dnsServerMode.value,
        custom_dns_primary: dnsIPv4Primary.value,
        custom_dns_secondary: dnsIPv4Secondary.value
      })
    })
    // Reload to get updated version
    await loadConfig()
  } catch (error) {
    console.error('Failed to save DNS config:', error)
  } finally {
    isSaving.value = false
  }
}

// Run DNS test
async function runDNSTest() {
  isTesting.value = true
  dnsTestResult.value = null
  try {
    const serverId = route.params.serverId
    const result = await apiRequest(`/api/v1/sites/${serverId}/dns/test`, {
      method: 'POST',
      body: JSON.stringify({
        dns_server: currentDNSServer.value,
        test_domain: 'google.com'
      })
    })
    dnsTestResult.value = result
  } catch (error) {
    console.error('DNS test failed:', error)
    dnsTestResult.value = { success: false, latency_ms: 0, result: '', error: 'Request failed' }
  } finally {
    isTesting.value = false
  }
}

// Get sync status label
function getSyncStatusLabel(status: string): string {
  switch (status) {
    case 'synced': return 'Synced'
    case 'syncing': return 'Syncing...'
    case 'pending': return 'Pending Sync'
    case 'failed': return 'Sync Failed'
    default: return 'Unknown'
  }
}

// Force sync to agent
async function forceSync() {
  isSyncing.value = true
  try {
    const serverId = route.params.serverId
    await apiRequest(`/api/v1/sites/${serverId}/dns/sync`, {
      method: 'POST'
    })
    // Poll for sync completion (agent needs time to acknowledge)
    let attempts = 0
    const maxAttempts = 10
    while (attempts < maxAttempts) {
      await new Promise(resolve => setTimeout(resolve, 500))
      await loadConfig()
      if (config.value.sync_status === 'synced' || config.value.sync_status === 'failed') {
        break
      }
      attempts++
    }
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

// ============================================================================
// DNS Bypass Enforcement (v0.8.3.0)
// ============================================================================

interface DNSEnforcementConfig {
  dns_enforcement_mode: 'off' | 'block_bypass' | 'force_via_redirect'
  dns_ipv4_primary?: string
  dns_ipv6_primary?: string
  dns_ipv4_secondary?: string
  dns_ipv6_secondary?: string
}

interface ModeOption {
  value: 'off' | 'block_bypass' | 'force_via_redirect'
  label: string
  description: string
}

const enforcementModeOptions: ModeOption[] = [
  {
    value: 'off',
    label: 'Off',
    description: 'No enforcement — clients are free to use any DNS server, including public DoH/DoT resolvers.'
  },
  {
    value: 'block_bypass',
    label: 'Block bypass',
    description: 'Drop DoT (TCP/UDP 853) and DoH (TCP/UDP 443 to known public-DNS resolver IPs) from forwarded VPN-client traffic. Clients can still use any plain-DNS server they configure; only the encrypted-DNS escape paths are closed.'
  },
  {
    value: 'force_via_redirect',
    label: 'Force via redirect',
    description: 'Same as Block bypass plus DNAT — every UDP/TCP 53 from VPN-client subnets is redirected to the agent\'s pushed DNS server, regardless of what the client thinks it\'s talking to. (Currently behaves identically to Block bypass; broad DNAT path is shipped piecewise — see changelog.)'
  }
]

const enforcement = ref<DNSEnforcementConfig>({ dns_enforcement_mode: 'off' })
const agentId = ref('')
const isSavingEnforcement = ref(false)
const enforcementSavedAt = ref('')
const enforcementError = ref('')

async function loadDnsEnforcement() {
  try {
    const serverId = route.params.serverId as string
    // Resolve agent_id from the site row (sites have agent_id; the URL
    // uses serverId which IS the agent ID for self-hosted gateway sites).
    // If your deployment maps differently, replace this with whatever
    // GET /api/v1/sites/{id} returns as agent_id.
    agentId.value = serverId
    const r = await apiRequest(`/api/v1/agent/${agentId.value}/dns-enforcement`)
    if (r && r.config) {
      enforcement.value = {
        dns_enforcement_mode: r.config.dns_enforcement_mode || 'off',
        dns_ipv4_primary: r.config.dns_ipv4_primary || '',
        dns_ipv6_primary: r.config.dns_ipv6_primary || '',
        dns_ipv4_secondary: r.config.dns_ipv4_secondary || '',
        dns_ipv6_secondary: r.config.dns_ipv6_secondary || ''
      }
    }
  } catch (e) {
    console.warn('Failed to load DNS enforcement config (non-fatal):', e)
  }
}

async function saveDnsEnforcement() {
  if (!agentId.value) return
  isSavingEnforcement.value = true
  enforcementError.value = ''
  enforcementSavedAt.value = ''
  try {
    // Carry the existing primary/secondary DNS values so the PUT is a
    // pure mode-change without nulling the resolver IPs already set
    // elsewhere (e.g. by the upstream-server form above).
    const body = {
      dns_enforcement_mode: enforcement.value.dns_enforcement_mode,
      dns_ipv4_primary: enforcement.value.dns_ipv4_primary || dnsIPv4Primary.value || '',
      dns_ipv6_primary: enforcement.value.dns_ipv6_primary || '',
      dns_ipv4_secondary: enforcement.value.dns_ipv4_secondary || dnsIPv4Secondary.value || '',
      dns_ipv6_secondary: enforcement.value.dns_ipv6_secondary || ''
    }
    await apiRequest(`/api/v1/agent/${agentId.value}/dns-enforcement`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body)
    })
    enforcementSavedAt.value = new Date().toLocaleTimeString()
  } catch (e: any) {
    enforcementError.value = e?.message || 'Failed to apply enforcement'
    console.error('saveDnsEnforcement:', e)
  } finally {
    isSavingEnforcement.value = false
  }
}

onMounted(() => {
  loadConfig()
  loadDnsEnforcement()
})
</script>

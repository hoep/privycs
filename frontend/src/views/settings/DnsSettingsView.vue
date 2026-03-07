<template>
  <div class="bg-surface rounded-xl shadow-sm border border-border p-6">
    <div class="mb-6">
      <h2 class="text-2xl font-bold text-text">DNS Configuration</h2>
      <p class="mt-2 text-sm text-text-secondary">
        Configure internal domain suffixes, upstream forwarders, custom DNS records, and CoreDNS settings
      </p>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <svg class="animate-spin h-8 w-8 text-info-500" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
      </svg>
    </div>

    <div v-else class="space-y-8">
      <!-- Domain Suffixes Section -->
      <div class="border border-border rounded-xl overflow-hidden">
        <div class="bg-surface-secondary px-6 py-4 border-b border-border">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
              <GlobeAltIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
            </div>
            <div>
              <h3 class="text-lg font-semibold text-text">Domain Suffixes</h3>
              <p class="text-sm text-text-tertiary">Internal domains for service discovery and VPN DNS resolution. The first suffix is the primary domain.</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-4 space-y-4">
          <!-- Suffix List with reorder -->
          <div class="space-y-2">
            <div
              v-for="(suffix, index) in config.domain_suffixes"
              :key="index"
              class="flex items-center gap-3 rounded-lg border px-4 py-2.5 transition-colors"
              :class="index === 0
                ? 'bg-primary-50 dark:bg-primary-900/20 border-primary-200 dark:border-primary-800'
                : 'bg-surface border-border'"
            >
              <!-- Reorder buttons -->
              <div class="flex flex-col -my-1">
                <button
                  @click="moveSuffix(index, -1)"
                  :disabled="index === 0"
                  class="p-0.5 rounded hover:bg-surface-tertiary disabled:opacity-25 disabled:cursor-not-allowed text-text-tertiary hover:text-text transition-colors"
                  title="Move up"
                >
                  <ChevronUpIcon class="h-3.5 w-3.5" />
                </button>
                <button
                  @click="moveSuffix(index, 1)"
                  :disabled="index === config.domain_suffixes.length - 1"
                  class="p-0.5 rounded hover:bg-surface-tertiary disabled:opacity-25 disabled:cursor-not-allowed text-text-tertiary hover:text-text transition-colors"
                  title="Move down"
                >
                  <ChevronDownIcon class="h-3.5 w-3.5" />
                </button>
              </div>

              <!-- Suffix name -->
              <span class="flex-1 font-mono text-sm text-text">{{ suffix }}</span>

              <!-- Primary badge -->
              <span
                v-if="index === 0"
                class="inline-flex items-center rounded-full bg-primary-100 dark:bg-primary-900/40 px-2.5 py-0.5 text-xs font-medium text-primary-700 dark:text-primary-300"
              >
                Primary
              </span>

              <!-- Remove button -->
              <button
                v-if="config.domain_suffixes.length > 1"
                @click="removeSuffix(index)"
                class="p-1 rounded-md text-text-tertiary hover:text-error-600 dark:hover:text-error-400 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors"
                title="Remove suffix"
              >
                <XMarkIcon class="h-4 w-4" />
              </button>
            </div>
          </div>

          <!-- Add Suffix Input -->
          <div class="flex items-center gap-2">
            <input
              type="text"
              v-model="newSuffix"
              placeholder="e.g., corp.internal"
              @keyup.enter="addSuffix"
              class="flex-1 max-w-sm rounded-md border-0 py-1.5 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-surface font-mono text-sm sm:leading-6"
            />
            <button
              @click="addSuffix"
              :disabled="!newSuffix.trim()"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <PlusIcon class="h-4 w-4" />
              Add
            </button>
          </div>
          <p class="text-xs text-text-tertiary">
            Service records will use the primary suffix (e.g., <code class="font-mono">gateway.{{ config.domain_suffixes[0] || 'privycs.internal' }}</code>).
            Additional suffixes create separate CoreDNS zones for custom DNS resolution.
          </p>
        </div>
      </div>

      <!-- Upstream Forward Servers Section -->
      <div class="border border-border rounded-xl overflow-hidden">
        <div class="bg-surface-secondary px-6 py-4 border-b border-border">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
              <ArrowsRightLeftIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
            </div>
            <div>
              <h3 class="text-lg font-semibold text-text">Upstream Forward Servers</h3>
              <p class="text-sm text-text-tertiary">Default upstream DNS forwarders for all agents. These are used by CoreDNS to resolve external domains.</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-4 space-y-4">
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-text mb-1.5">Primary Forwarder</label>
              <input
                type="text"
                v-model="config.upstream_forward_servers[0]"
                placeholder="e.g., 10.100.10.8 or 8.8.8.8"
                class="block w-full rounded-md border-0 py-1.5 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-surface font-mono text-sm sm:leading-6"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-text mb-1.5">Secondary Forwarder</label>
              <input
                type="text"
                v-model="config.upstream_forward_servers[1]"
                placeholder="e.g., 10.100.11.8 or 8.8.4.4"
                class="block w-full rounded-md border-0 py-1.5 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-surface font-mono text-sm sm:leading-6"
              />
            </div>
          </div>
          <p class="text-xs text-text-tertiary">
            Leave empty to use the per-agent upstream DNS server configuration. These global forwarders serve as defaults.
          </p>
        </div>
      </div>

      <!-- Internal DNS Records Section -->
      <div class="border border-border rounded-xl">
        <div class="bg-surface-secondary px-6 py-4 border-b border-border">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                <ServerStackIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
              </div>
              <div>
                <h3 class="text-lg font-semibold text-text">Internal DNS Records</h3>
                <p class="text-sm text-text-tertiary">Custom DNS entries resolved by CoreDNS for VPN clients</p>
              </div>
            </div>
            <button
              @click="addRecord"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-1.5 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600"
            >
              <PlusIcon class="h-4 w-4" />
              Add Record
            </button>
          </div>
        </div>
        <div class="px-6 py-4">
          <div v-if="config.internal_dns_records.length === 0" class="text-center py-8 text-text-tertiary text-sm">
            No custom DNS records configured. Click "Add Record" to create one.
          </div>
          <table v-else class="min-w-full divide-y divide-border table-fixed">
            <thead class="bg-surface-secondary">
              <tr>
                <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider" style="width: 20%">Hostname</th>
                <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider" style="width: 20%">IP Address</th>
                <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider" style="width: 25%">Domain</th>
                <th class="px-3 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider" style="width: 22%">FQDN</th>
                <th class="px-3 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider" style="width: 13%">Actions</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border">
              <tr
                v-for="(record, index) in config.internal_dns_records"
                :key="index"
                class="hover:bg-surface-secondary/50 transition-colors"
              >
                <td class="px-3 py-2.5">
                  <input
                    type="text"
                    v-model="record.hostname"
                    placeholder="hostname"
                    class="block w-full rounded-md border-0 py-1.5 px-2.5 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-surface font-mono text-sm sm:leading-6"
                  />
                </td>
                <td class="px-3 py-2.5">
                  <div>
                    <input
                      type="text"
                      v-model="record.ip"
                      @input="onIpInput(record)"
                      placeholder="10.100.10.150"
                      :title="record.ip ? `Record type: ${record.type}` : ''"
                      :class="[
                        'block w-full rounded-md border-0 py-1.5 px-2.5 text-text ring-1 ring-inset focus:ring-2 focus:ring-inset bg-surface font-mono text-sm sm:leading-6',
                        record.ip && !isValidIP(record.ip)
                          ? 'ring-error-500 focus:ring-error-600'
                          : 'ring-border focus:ring-primary-600'
                      ]"
                    />
                    <p v-if="record.ip && !isValidIP(record.ip)" class="mt-1 text-xs text-error-500">
                      Invalid IP address
                    </p>
                  </div>
                </td>
                <td class="px-3 py-2.5">
                  <Listbox v-model="record.domain" as="div">
                    <div class="relative" :ref="(el: any) => setDomainRef(index, el)">
                      <ListboxButton class="relative w-full cursor-pointer rounded-md bg-surface py-1.5 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6" @click="updateDropdownPosition(index)">
                        <span class="block truncate font-mono">{{ record.domain || config.domain_suffixes[0] }}</span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                          <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" aria-hidden="true" />
                        </span>
                      </ListboxButton>
                      <Teleport to="body">
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <ListboxOptions
                            class="fixed z-[9999] max-h-60 overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-border focus:outline-none sm:text-sm"
                            :style="domainDropdownStyles[index]"
                          >
                            <ListboxOption v-for="suffix in config.domain_suffixes" :key="suffix" :value="suffix" v-slot="{ active, selected }" as="template">
                              <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-pointer select-none py-2 pl-10 pr-4']">
                                <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate font-mono']">
                                  {{ suffix }}
                                </span>
                                <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600']" class="absolute inset-y-0 left-0 flex items-center pl-3">
                                  <CheckIcon class="h-5 w-5" aria-hidden="true" />
                                </span>
                              </li>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </Teleport>
                    </div>
                  </Listbox>
                </td>
                <td class="px-3 py-2.5 text-text-tertiary font-mono text-xs whitespace-nowrap">
                  {{ record.hostname ? record.hostname + '.' : '' }}{{ record.domain || config.domain_suffixes[0] || 'privycs.internal' }}
                </td>
                <td class="px-3 py-2.5 text-right">
                  <div class="flex items-center justify-end gap-1">
                    <!-- Move up -->
                    <button
                      @click="moveRecord(index, -1)"
                      :disabled="index === 0"
                      class="p-1 rounded-md text-text-tertiary hover:text-text hover:bg-surface-tertiary disabled:opacity-25 disabled:cursor-not-allowed transition-colors"
                      title="Move up"
                    >
                      <ChevronUpIcon class="h-4 w-4" />
                    </button>
                    <!-- Move down -->
                    <button
                      @click="moveRecord(index, 1)"
                      :disabled="index === config.internal_dns_records.length - 1"
                      class="p-1 rounded-md text-text-tertiary hover:text-text hover:bg-surface-tertiary disabled:opacity-25 disabled:cursor-not-allowed transition-colors"
                      title="Move down"
                    >
                      <ChevronDownIcon class="h-4 w-4" />
                    </button>
                    <!-- Remove -->
                    <button
                      @click="removeRecord(index)"
                      class="p-1 rounded-md text-text-tertiary hover:text-error-600 dark:hover:text-error-400 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors"
                      title="Remove record"
                    >
                      <TrashIcon class="h-4 w-4" />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- CoreDNS Settings Section -->
      <div class="border border-border rounded-xl overflow-hidden">
        <div class="bg-surface-secondary px-6 py-4 border-b border-border">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-surface-secondary rounded-lg">
              <Cog6ToothIcon class="h-5 w-5 text-text-secondary" />
            </div>
            <div>
              <h3 class="text-lg font-semibold text-text">CoreDNS Settings</h3>
              <p class="text-sm text-text-tertiary">CoreDNS server configuration for VPN client DNS resolution</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-4 space-y-4">
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-6">
            <div>
              <label class="block text-sm font-medium text-text mb-1.5">DNS Port</label>
              <div class="relative">
                <input
                  type="text"
                  inputmode="numeric"
                  :value="config.coredns_port"
                  @input="onPortInput($event)"
                  class="block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 bg-surface font-mono text-sm sm:leading-6 [appearance:textfield]"
                />
                <div class="absolute inset-y-0 right-0 flex flex-col border-l border-border">
                  <button
                    type="button"
                    @click="adjustPort(1)"
                    class="flex-1 flex items-center justify-center px-1.5 text-text-tertiary hover:text-text hover:bg-surface-tertiary rounded-tr-md transition-colors"
                  >
                    <ChevronUpIcon class="h-3 w-3" />
                  </button>
                  <button
                    type="button"
                    @click="adjustPort(-1)"
                    class="flex-1 flex items-center justify-center px-1.5 text-text-tertiary hover:text-text hover:bg-surface-tertiary rounded-br-md border-t border-border transition-colors"
                  >
                    <ChevronDownIcon class="h-3 w-3" />
                  </button>
                </div>
              </div>
              <p class="mt-1.5 text-xs text-text-tertiary">
                Standard DNS port is 53. VPN clients must use this port.
              </p>
            </div>
            <div>
              <label class="block text-sm font-medium text-text mb-1.5">Bind Mode</label>
              <!-- Bind Mode Dropdown - Headless UI Menu -->
              <Menu as="div" class="relative">
                <MenuButton class="relative w-full cursor-default rounded-md bg-surface py-1.5 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6">
                  <span class="flex items-center">
                    <component :is="getBindModeIcon(config.bind_mode)" class="h-5 w-5 flex-shrink-0 text-text-secondary" />
                    <span class="ml-3 block truncate">{{ getBindModeLabel(config.bind_mode) }}</span>
                  </span>
                  <span class="pointer-events-none absolute inset-y-0 right-0 ml-3 flex items-center pr-2">
                    <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" aria-hidden="true" />
                  </span>
                </MenuButton>
                <transition
                  enter-active-class="transition ease-out duration-100"
                  enter-from-class="transform opacity-0 scale-95"
                  enter-to-class="transform scale-100"
                  leave-active-class="transition ease-in duration-75"
                  leave-from-class="transform scale-100"
                  leave-to-class="transform opacity-0 scale-95"
                >
                  <MenuItems class="absolute z-50 mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                    <MenuItem v-for="mode in bindModes" :key="mode.value" v-slot="{ active }">
                      <button
                        @click="config.bind_mode = mode.value"
                        :class="[
                          active ? 'bg-primary-600 text-white' : 'text-text',
                          'relative w-full cursor-default select-none py-2 pl-3 pr-9 text-left'
                        ]"
                      >
                        <div class="flex items-center">
                          <component :is="mode.icon" :class="[active ? 'text-white' : 'text-text-secondary', 'h-5 w-5 flex-shrink-0']" />
                          <div class="ml-3">
                            <span :class="[config.bind_mode === mode.value ? 'font-semibold' : 'font-normal', 'block truncate']">
                              {{ mode.label }}
                            </span>
                            <span :class="[active ? 'text-primary-100' : 'text-text-tertiary', 'block text-xs truncate']">
                              {{ mode.description }}
                            </span>
                          </div>
                        </div>
                        <span v-if="config.bind_mode === mode.value" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 right-0 flex items-center pr-4']">
                          <CheckIcon class="h-5 w-5" aria-hidden="true" />
                        </span>
                      </button>
                    </MenuItem>
                  </MenuItems>
                </transition>
              </Menu>
              <p class="mt-1.5 text-xs text-text-tertiary">
                Controls which interfaces CoreDNS listens on.
              </p>
            </div>
          </div>

          <!-- Bind mode warning -->
          <div v-if="config.bind_mode === 'all'" class="flex items-start gap-3 p-3 rounded-lg bg-warning-50 dark:bg-warning-900/20 border border-warning-200 dark:border-warning-800">
            <ExclamationTriangleIcon class="h-5 w-5 text-warning-600 dark:text-warning-400 flex-shrink-0 mt-0.5" />
            <p class="text-sm text-warning-800 dark:text-warning-200">
              Binding to all interfaces exposes CoreDNS on public IPs. This creates a DNS amplification risk. Use "Internal IPs Only" unless you have specific requirements.
            </p>
          </div>

          <!-- Upstream forwarding toggle -->
          <div class="flex items-center justify-between py-3 border-t border-border">
            <div>
              <span class="text-sm font-medium text-text">Upstream DNS Forwarding</span>
              <p class="text-xs text-text-tertiary mt-0.5">Forward non-internal queries to upstream DNS servers</p>
            </div>
            <button
              @click="config.upstream_forward_enabled = !config.upstream_forward_enabled"
              type="button"
              :class="[
                config.upstream_forward_enabled ? 'bg-primary-600' : 'bg-gray-200 dark:bg-gray-700',
                'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2'
              ]"
              role="switch"
              :aria-checked="config.upstream_forward_enabled"
            >
              <span
                :class="[
                  config.upstream_forward_enabled ? 'translate-x-5' : 'translate-x-0',
                  'pointer-events-none relative inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                ]"
              />
            </button>
          </div>
        </div>
      </div>

      <!-- Status Message -->
      <div v-if="message" class="rounded-md p-4" :class="[
        messageType === 'success'
          ? 'bg-primary-50 dark:bg-primary-900/20'
          : 'bg-error-50 dark:bg-error-900/20'
      ]">
        <div class="flex">
          <div class="flex-shrink-0">
            <CheckCircleIcon v-if="messageType === 'success'" class="h-5 w-5 text-primary-400" />
            <XCircleIcon v-else class="h-5 w-5 text-error-400" />
          </div>
          <div class="ml-3">
            <p class="text-sm font-medium" :class="[
              messageType === 'success' ? 'text-primary-800 dark:text-primary-200' : 'text-error-800 dark:text-error-200'
            ]">
              {{ message }}
            </p>
          </div>
        </div>
      </div>

      <!-- Action Buttons -->
      <div class="flex items-center justify-end pt-4 border-t border-border">
        <button
          @click="saveSettings"
          :disabled="isSaving"
          class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-4 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <ArrowPathIcon v-if="isSaving" class="animate-spin h-4 w-4" />
          {{ isSaving ? 'Saving...' : 'Save Settings' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, markRaw, type Component } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems, Listbox, ListboxButton, ListboxOption, ListboxOptions } from '@headlessui/vue'
import {
  GlobeAltIcon,
  ServerStackIcon,
  Cog6ToothIcon,
  PlusIcon,
  TrashIcon,
  ArrowPathIcon,
  ExclamationTriangleIcon,
  XMarkIcon,
  ArrowsRightLeftIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  ChevronUpDownIcon,
  CheckIcon,
  CheckCircleIcon,
  XCircleIcon,
  ShieldCheckIcon,
  ComputerDesktopIcon,
  SignalIcon,
  GlobeEuropeAfricaIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'

interface InternalDNSRecord {
  hostname: string
  ip: string
  type: string
  domain: string
}

interface DNSSettings {
  domain_suffix: string
  domain_suffixes: string[]
  internal_dns_records: InternalDNSRecord[]
  coredns_port: number
  bind_mode: string
  upstream_forward_enabled: boolean
  upstream_forward_servers: string[]
}

// Constants
const recordTypes = ['A', 'AAAA']

const bindModes: { value: string; label: string; description: string; icon: Component }[] = [
  { value: 'internal', label: 'Internal IPs Only', description: 'RFC1918 addresses only (Recommended)', icon: markRaw(ShieldCheckIcon) },
  { value: 'localhost', label: 'Localhost Only', description: 'Bind to 127.0.0.1 only', icon: markRaw(ComputerDesktopIcon) },
  { value: 'veth', label: 'Namespace VETHs', description: 'Bind to namespace virtual interfaces', icon: markRaw(SignalIcon) },
  { value: 'all', label: 'All Interfaces', description: 'Bind on all IPs (security risk)', icon: markRaw(GlobeEuropeAfricaIcon) }
]

// Form state
const config = reactive<DNSSettings>({
  domain_suffix: 'privycs.internal',
  domain_suffixes: ['privycs.internal'],
  internal_dns_records: [],
  coredns_port: 53,
  bind_mode: 'internal',
  upstream_forward_enabled: true,
  upstream_forward_servers: ['', '']
})

// UI state
const isLoading = ref(true)
const isSaving = ref(false)
const message = ref('')
const messageType = ref<'success' | 'error'>('success')
const newSuffix = ref('')

// Domain dropdown positioning (Teleport to body requires manual coordinates)
const domainRefs = ref<Record<number, HTMLElement | null>>({})
const domainDropdownStyles = reactive<Record<number, Record<string, string>>>({})

const setDomainRef = (index: number, el: HTMLElement | null) => {
  domainRefs.value[index] = el
}

const updateDropdownPosition = (index: number) => {
  const el = domainRefs.value[index]
  if (!el) return
  const rect = el.getBoundingClientRect()
  domainDropdownStyles[index] = {
    top: `${rect.bottom + 4}px`,
    left: `${rect.left}px`,
    width: `${rect.width}px`
  }
}

// Helpers
const getBindModeLabel = (value: string): string => {
  return bindModes.find(m => m.value === value)?.label || value
}

const getBindModeIcon = (value: string): Component => {
  return bindModes.find(m => m.value === value)?.icon || ShieldCheckIcon
}

// IP validation
const ipv4Regex = /^(\d{1,3}\.){3}\d{1,3}$/
const ipv6Regex = /^([0-9a-fA-F]{0,4}:){2,7}[0-9a-fA-F]{0,4}$/

const isValidIPv4 = (ip: string): boolean => {
  if (!ipv4Regex.test(ip)) return false
  return ip.split('.').every(octet => {
    const n = parseInt(octet, 10)
    return n >= 0 && n <= 255
  })
}

const isValidIPv6 = (ip: string): boolean => {
  return ipv6Regex.test(ip) || /^::$/.test(ip) || /^::1$/.test(ip)
}

const isValidIP = (ip: string): boolean => {
  return isValidIPv4(ip) || isValidIPv6(ip)
}

const detectRecordType = (ip: string): 'A' | 'AAAA' => {
  return ip.includes(':') ? 'AAAA' : 'A'
}

const onIpInput = (record: InternalDNSRecord) => {
  if (record.ip) {
    record.type = detectRecordType(record.ip)
  }
}

// Load settings
const loadSettings = async () => {
  isLoading.value = true
  try {
    const data = await apiRequest('/api/v1/settings/dns')
    if (data && data.settings) {
      config.domain_suffix = data.settings.domain_suffix || 'privycs.internal'
      config.domain_suffixes = data.settings.domain_suffixes || [config.domain_suffix]
      const records = data.settings.internal_dns_records || []
      const defaultDomain = config.domain_suffixes[0] || 'privycs.internal'
      records.forEach((r: InternalDNSRecord) => {
        if (!r.domain) r.domain = defaultDomain
        r.type = r.ip ? detectRecordType(r.ip) : (r.type || 'A')
      })
      config.internal_dns_records = records
      config.coredns_port = data.settings.coredns_port || 53
      config.bind_mode = data.settings.bind_mode || 'internal'
      config.upstream_forward_enabled = data.settings.upstream_forward_enabled !== false
      const servers = data.settings.upstream_forward_servers || []
      config.upstream_forward_servers = [servers[0] || '', servers[1] || '']
    }
  } catch (error) {
    console.error('[DnsSettings] Failed to load settings:', error)
    showMessage('Failed to load DNS settings', 'error')
  } finally {
    isLoading.value = false
  }
}

// Save settings
const saveSettings = async () => {
  // Validate IPs before saving
  const invalidRecords = config.internal_dns_records.filter(r => r.ip && !isValidIP(r.ip))
  if (invalidRecords.length > 0) {
    showMessage(`${invalidRecords.length} record(s) have invalid IP addresses. Please fix them before saving.`, 'error')
    return
  }

  isSaving.value = true
  try {
    const forwarders = config.upstream_forward_servers.filter(s => s && s.trim())

    const data = await apiRequest('/api/v1/settings/dns', {
      method: 'PUT',
      body: JSON.stringify({
        domain_suffix: config.domain_suffixes[0] || config.domain_suffix,
        domain_suffixes: config.domain_suffixes,
        internal_dns_records: config.internal_dns_records,
        coredns_port: config.coredns_port,
        bind_mode: config.bind_mode,
        upstream_forward_enabled: config.upstream_forward_enabled,
        upstream_forward_servers: forwarders
      })
    })

    if (data && data.success) {
      showMessage('DNS settings saved successfully. Configuration will be synced to all agents.', 'success')
    } else {
      showMessage(data?.error || 'Failed to save DNS settings', 'error')
    }
  } catch (error) {
    console.error('[DnsSettings] Failed to save settings:', error)
    showMessage('Failed to save DNS settings', 'error')
  } finally {
    isSaving.value = false
  }
}

// Domain suffix management
const addSuffix = () => {
  const suffix = newSuffix.value.trim().toLowerCase()
  if (suffix && !config.domain_suffixes.includes(suffix)) {
    config.domain_suffixes.push(suffix)
    newSuffix.value = ''
  }
}

const removeSuffix = (index: number) => {
  if (config.domain_suffixes.length > 1) {
    config.domain_suffixes.splice(index, 1)
  }
}

const moveSuffix = (index: number, direction: number) => {
  const newIndex = index + direction
  if (newIndex < 0 || newIndex >= config.domain_suffixes.length) return
  const item = config.domain_suffixes.splice(index, 1)[0]
  config.domain_suffixes.splice(newIndex, 0, item)
}

// Port management
const onPortInput = (event: Event) => {
  const val = parseInt((event.target as HTMLInputElement).value, 10)
  if (!isNaN(val) && val >= 1 && val <= 65535) {
    config.coredns_port = val
  }
}

const adjustPort = (delta: number) => {
  const next = config.coredns_port + delta
  if (next >= 1 && next <= 65535) {
    config.coredns_port = next
  }
}

// Record management
const addRecord = () => {
  config.internal_dns_records.push({
    hostname: '',
    ip: '',
    type: 'A',
    domain: config.domain_suffixes[0] || 'privycs.internal'
  })
}

const removeRecord = (index: number) => {
  config.internal_dns_records.splice(index, 1)
}

const moveRecord = (index: number, direction: number) => {
  const newIndex = index + direction
  if (newIndex < 0 || newIndex >= config.internal_dns_records.length) return
  const item = config.internal_dns_records.splice(index, 1)[0]
  config.internal_dns_records.splice(newIndex, 0, item)
}

const showMessage = (msg: string, type: 'success' | 'error') => {
  message.value = msg
  messageType.value = type
  setTimeout(() => {
    message.value = ''
  }, 5000)
}

// Initialize
onMounted(() => {
  loadSettings()
})
</script>

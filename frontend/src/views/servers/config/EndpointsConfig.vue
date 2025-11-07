<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
    <div class="mb-6">
      <h2 class="text-2xl font-bold text-gray-900 dark:text-white">Endpoints & DNS Configuration</h2>
      <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
        Configure public endpoints and DNS servers for WireGuard peer configuration generation
      </p>
    </div>

    <div class="space-y-6">
      <!-- Endpoint Fields -->
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <!-- Public IPv4 -->
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
            Public IPv4 Address
          </label>
          <input
            v-model="endpoints.ipv4"
            type="text"
            placeholder="203.0.113.42"
            @blur="validateIPv4"
            :class="[
              'w-full rounded-lg border px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-blue-500/20',
              ipv4Error ? 'border-red-500 dark:border-red-500 focus:border-red-500 bg-red-50 dark:bg-red-900/20' : 'border-gray-300 dark:border-gray-600 focus:border-blue-500'
            ]"
          />
          <p v-if="ipv4Error" class="mt-1 text-sm text-red-600 dark:text-red-400">{{ ipv4Error }}</p>
        </div>

        <!-- Public IPv6 -->
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
            Public IPv6 Address
          </label>
          <input
            v-model="endpoints.ipv6"
            type="text"
            placeholder="2001:db8::1"
            @blur="validateIPv6"
            :class="[
              'w-full rounded-lg border px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-blue-500/20',
              ipv6Error ? 'border-red-500 dark:border-red-500 focus:border-red-500 bg-red-50 dark:bg-red-900/20' : 'border-gray-300 dark:border-gray-600 focus:border-blue-500'
            ]"
          />
          <p v-if="ipv6Error" class="mt-1 text-sm text-red-600 dark:text-red-400">{{ ipv6Error }}</p>
        </div>

        <!-- Public FQDN -->
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
            Public FQDN (Domain Name)
          </label>
          <div class="relative">
            <input
              v-model="endpoints.fqdn"
              type="text"
              placeholder="vpn.example.com"
              @blur="handleFQDNBlur"
              @input="dnsLookupFailed = false"
              :class="[
                'w-full rounded-lg border px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-blue-500/20',
                fqdnError || dnsLookupFailed ? 'border-red-500 dark:border-red-500 focus:border-red-500 bg-red-50 dark:bg-red-900/20' : 'border-gray-300 dark:border-gray-600 focus:border-blue-500'
              ]"
            />
            <div v-if="isCheckingDNS" class="absolute right-3 top-3">
              <div class="animate-spin rounded-full h-5 w-5 border-2 border-blue-500 border-t-transparent"></div>
            </div>
          </div>
          <p v-if="fqdnError" class="mt-1 text-sm text-red-600 dark:text-red-400">{{ fqdnError }}</p>
          <div v-if="dnsLookupResult" class="mt-2 p-3 rounded-lg bg-blue-50 dark:bg-blue-900/30 border border-blue-200 dark:border-blue-700">
            <p class="text-sm text-blue-700 dark:text-blue-300 font-medium mb-1">DNS Lookup Results:</p>
            <p v-if="dnsLookupResult.ipv4" class="text-xs text-blue-600 dark:text-blue-300">IPv4: {{ dnsLookupResult.ipv4 }}</p>
            <p v-if="dnsLookupResult.ipv6" class="text-xs text-blue-600 dark:text-blue-300">IPv6: {{ dnsLookupResult.ipv6 }}</p>
          </div>
        </div>

        <!-- Endpoint Preference -->
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
            Preferred Endpoint
          </label>
          <Menu as="div" class="relative inline-block w-full">
            <MenuButton class="inline-flex w-full justify-between items-center gap-x-1.5 rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 px-4 py-2.5 text-sm font-medium text-gray-900 dark:text-white hover:bg-gray-50 dark:hover:bg-gray-800 focus:outline-none focus:ring-2 focus:ring-blue-500/20">
              <span class="flex items-center space-x-2">
                <component :is="getPreferenceIcon(endpoints.preference)" class="h-5 w-5 text-gray-500 dark:text-gray-400" />
                <span>{{ getPreferenceLabel(endpoints.preference) }}</span>
              </span>
              <ChevronDownIcon class="h-5 w-5 text-gray-500 dark:text-gray-400" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute left-0 right-0 z-10 mt-2 origin-top-left divide-y divide-gray-100 dark:divide-gray-700 rounded-lg bg-white dark:bg-gray-800 shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="endpoints.preference = 'auto'" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <SparklesIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 h-5 w-5']" aria-hidden="true" />
                      Auto (Prefer FQDN → IPv4 → IPv6)
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="endpoints.preference = 'fqdn'" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <GlobeAltIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 h-5 w-5']" aria-hidden="true" />
                      FQDN Only
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="endpoints.preference = 'ipv4'" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <HashtagIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 h-5 w-5']" aria-hidden="true" />
                      IPv4 Only
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="endpoints.preference = 'ipv6'" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <Square3Stack3DIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 h-5 w-5']" aria-hidden="true" />
                      IPv6 Only
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>
        </div>
      </div>

      <!-- DNS Servers Section -->
      <div class="pt-6 border-t border-gray-200 dark:border-gray-700">
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">DNS Servers for WireGuard Peers</h3>
        <p class="text-sm text-gray-600 dark:text-gray-400 mb-4">
          Configure DNS servers that will be used in WireGuard peer configurations
        </p>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <!-- Primary IPv4 DNS -->
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              Primary IPv4 DNS <span class="text-red-500">*</span>
            </label>
            <input
              v-model="dnsServers.ipv4_primary"
              type="text"
              placeholder="1.1.1.1"
              @blur="validateDNSIPv4Primary"
              :class="[
                'w-full rounded-lg border px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-blue-500/20',
                dnsIPv4PrimaryError ? 'border-red-500 dark:border-red-500 focus:border-red-500 bg-red-50 dark:bg-red-900/20' : 'border-gray-300 dark:border-gray-600 focus:border-blue-500'
              ]"
            />
            <p v-if="dnsIPv4PrimaryError" class="mt-1 text-sm text-red-600 dark:text-red-400">{{ dnsIPv4PrimaryError }}</p>
          </div>

          <!-- Secondary IPv4 DNS -->
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              Secondary IPv4 DNS <span class="text-red-500">*</span>
            </label>
            <input
              v-model="dnsServers.ipv4_secondary"
              type="text"
              placeholder="8.8.8.8"
              @blur="validateDNSIPv4Secondary"
              :class="[
                'w-full rounded-lg border px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-blue-500/20',
                dnsIPv4SecondaryError ? 'border-red-500 dark:border-red-500 focus:border-red-500 bg-red-50 dark:bg-red-900/20' : 'border-gray-300 dark:border-gray-600 focus:border-blue-500'
              ]"
            />
            <p v-if="dnsIPv4SecondaryError" class="mt-1 text-sm text-red-600 dark:text-red-400">{{ dnsIPv4SecondaryError }}</p>
          </div>

          <!-- Primary IPv6 DNS (Optional) -->
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              Primary IPv6 DNS <span class="text-gray-400">(Optional)</span>
            </label>
            <input
              v-model="dnsServers.ipv6_primary"
              type="text"
              placeholder="2606:4700:4700::1111"
              @blur="validateDNSIPv6Primary"
              :class="[
                'w-full rounded-lg border px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-blue-500/20',
                dnsIPv6PrimaryError ? 'border-red-500 dark:border-red-500 focus:border-red-500 bg-red-50 dark:bg-red-900/20' : 'border-gray-300 dark:border-gray-600 focus:border-blue-500'
              ]"
            />
            <p v-if="dnsIPv6PrimaryError" class="mt-1 text-sm text-red-600 dark:text-red-400">{{ dnsIPv6PrimaryError }}</p>
          </div>

          <!-- Secondary IPv6 DNS (Optional) -->
          <div>
            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              Secondary IPv6 DNS <span class="text-gray-400">(Optional)</span>
            </label>
            <input
              v-model="dnsServers.ipv6_secondary"
              type="text"
              placeholder="2001:4860:4860::8888"
              @blur="validateDNSIPv6Secondary"
              :class="[
                'w-full rounded-lg border px-4 py-2.5 text-gray-900 dark:text-white bg-white dark:bg-gray-900 focus:outline-none focus:ring-2 focus:ring-blue-500/20',
                dnsIPv6SecondaryError ? 'border-red-500 dark:border-red-500 focus:border-red-500 bg-red-50 dark:bg-red-900/20' : 'border-gray-300 dark:border-gray-600 focus:border-blue-500'
              ]"
            />
            <p v-if="dnsIPv6SecondaryError" class="mt-1 text-sm text-red-600 dark:text-red-400">{{ dnsIPv6SecondaryError }}</p>
          </div>
        </div>
      </div>

      <!-- Info Box -->
      <div class="bg-blue-50 dark:bg-blue-900/20 rounded-lg p-4 border border-blue-200 dark:border-blue-800">
        <div class="flex items-start space-x-3">
          <InformationCircleIcon class="w-5 h-5 text-blue-600 dark:text-blue-400 mt-0.5 flex-shrink-0" />
          <div class="text-sm text-blue-700 dark:text-blue-300">
            <p class="font-medium mb-1">Auto-Detection Enabled</p>
            <p>
              These values are used as WireGuard peer endpoints when generating client configurations.
              The agent will auto-detect public IPs on startup and update these values automatically.
            </p>
          </div>
        </div>
      </div>

      <!-- Action Buttons -->
      <div class="flex justify-end space-x-3 pt-4 border-t border-gray-200 dark:border-gray-700">
        <button
          @click="resetToDefaults"
          :disabled="isDetecting"
          class="px-4 py-2 border border-gray-300 dark:border-gray-600 rounded-lg text-sm font-medium text-gray-700 dark:text-gray-200 bg-white dark:bg-gray-800 hover:bg-gray-50 dark:hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <span v-if="isDetecting">Detecting IP...</span>
          <span v-else>Reset to Agent Values</span>
        </button>
        <button
          @click="saveConfiguration"
          :disabled="isSaving || hasValidationErrors"
          class="px-6 py-2 border border-transparent rounded-lg shadow-sm text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          <span v-if="isSaving">Saving...</span>
          <span v-else>Save Configuration</span>
        </button>
      </div>
    </div>

    <!-- DNS Mismatch Confirmation Modal -->
    <TransitionRoot as="template" :show="showDNSMismatchModal">
      <Dialog as="div" class="relative z-50" @close="showDNSMismatchModal = false">
        <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100" leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0">
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100" leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95">
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div>
                  <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-yellow-100 dark:bg-yellow-900/20">
                    <ExclamationTriangleIcon class="h-6 w-6 text-yellow-600 dark:text-yellow-400" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:mt-5">
                    <DialogTitle as="h3" class="text-base font-semibold leading-6 text-gray-900 dark:text-white">
                      DNS Lookup Mismatch Detected
                    </DialogTitle>
                    <div class="mt-4 text-left">
                      <div class="rounded-lg bg-gray-50 dark:bg-gray-900/50 p-4 text-sm">
                        <p class="font-medium text-gray-900 dark:text-white mb-2">DNS Resolution Results:</p>
                        <div class="space-y-1 text-gray-600 dark:text-gray-400">
                          <p v-if="dnsLookupResult?.ipv4">
                            <span class="font-medium">IPv4:</span> {{ dnsLookupResult.ipv4 }}
                            <span v-if="endpoints.ipv4 && dnsLookupResult.ipv4 !== endpoints.ipv4" class="ml-2 text-yellow-600 dark:text-yellow-400">
                              (Current: {{ endpoints.ipv4 }})
                            </span>
                          </p>
                          <p v-if="dnsLookupResult?.ipv6">
                            <span class="font-medium">IPv6:</span> {{ dnsLookupResult.ipv6 }}
                            <span v-if="endpoints.ipv6 && dnsLookupResult.ipv6 !== endpoints.ipv6" class="ml-2 text-yellow-600 dark:text-yellow-400">
                              (Current: {{ endpoints.ipv6 }})
                            </span>
                          </p>
                        </div>
                      </div>
                      <p class="mt-4 text-sm text-gray-500 dark:text-gray-400">
                        The DNS lookup results do not match the configured IP addresses. Do you want to continue saving with the current values, or update them to match the DNS lookup?
                      </p>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-3 sm:gap-3">
                  <button
                    type="button"
                    @click="updateFromDNS"
                    class="inline-flex w-full justify-center rounded-lg bg-blue-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-blue-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600 sm:col-start-2"
                  >
                    Update from DNS
                  </button>
                  <button
                    type="button"
                    @click="confirmManualOverride"
                    class="mt-3 inline-flex w-full justify-center rounded-lg bg-yellow-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-yellow-500 sm:col-start-3 sm:mt-0"
                  >
                    Keep Manual Values
                  </button>
                  <button
                    type="button"
                    @click="showDNSMismatchModal = false"
                    class="mt-3 inline-flex w-full justify-center rounded-lg bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:col-start-1 sm:mt-0"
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

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems, Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import {
  InformationCircleIcon,
  ChevronDownIcon,
  GlobeAltIcon,
  HashtagIcon,
  Square3Stack3DIcon,
  SparklesIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
import { useToast } from '@/composables/useToast'

const toast = useToast()

const props = defineProps<{
  serverId: string
}>()

const endpoints = ref({
  ipv4: '',
  ipv6: '',
  fqdn: '',
  preference: 'auto'
})

const dnsServers = ref({
  ipv4_primary: '',
  ipv4_secondary: '',
  ipv6_primary: '',
  ipv6_secondary: ''
})

const originalFQDN = ref('')
const originalEndpoints = ref({
  ipv4: '',
  ipv6: '',
  fqdn: '',
  preference: 'auto'
})
const ipv4Error = ref('')
const ipv6Error = ref('')
const fqdnError = ref('')
const dnsIPv4PrimaryError = ref('')
const dnsIPv4SecondaryError = ref('')
const dnsIPv6PrimaryError = ref('')
const dnsIPv6SecondaryError = ref('')
const isSaving = ref(false)
const isCheckingDNS = ref(false)
const dnsLookupResult = ref<{ ipv4?: string; ipv6?: string } | null>(null)
const showDNSMismatchModal = ref(false)
const dnsLookupFailed = ref(false)

const hasValidationErrors = computed(() => {
  return !!(ipv4Error.value || ipv6Error.value || fqdnError.value ||
           dnsIPv4PrimaryError.value || dnsIPv4SecondaryError.value ||
           dnsIPv6PrimaryError.value || dnsIPv6SecondaryError.value)
})

// IP validation functions
const validateIPv4 = () => {
  if (!endpoints.value.ipv4) {
    ipv4Error.value = ''
    return true
  }

  const ipv4Regex = /^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$/
  if (!ipv4Regex.test(endpoints.value.ipv4)) {
    ipv4Error.value = 'Invalid IPv4 address format'
    return false
  }

  ipv4Error.value = ''
  return true
}

const validateIPv6 = () => {
  if (!endpoints.value.ipv6) {
    ipv6Error.value = ''
    return true
  }

  // Simplified IPv6 validation
  const ipv6Regex = /^(([0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|::)$/
  if (!ipv6Regex.test(endpoints.value.ipv6)) {
    ipv6Error.value = 'Invalid IPv6 address format'
    return false
  }

  ipv6Error.value = ''
  return true
}

const validateFQDN = () => {
  if (!endpoints.value.fqdn) {
    fqdnError.value = ''
    return true
  }

  const fqdnRegex = /^(?:[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,}$/
  if (!fqdnRegex.test(endpoints.value.fqdn)) {
    fqdnError.value = 'Invalid FQDN format (e.g., vpn.example.com)'
    return false
  }

  fqdnError.value = ''
  return true
}

// DNS Server validation functions
const validateDNSIPv4Primary = () => {
  if (!dnsServers.value.ipv4_primary) {
    dnsIPv4PrimaryError.value = 'Primary IPv4 DNS server is required'
    return false
  }

  const ipv4Regex = /^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$/
  if (!ipv4Regex.test(dnsServers.value.ipv4_primary)) {
    dnsIPv4PrimaryError.value = 'Invalid IPv4 address format'
    return false
  }

  dnsIPv4PrimaryError.value = ''
  return true
}

const validateDNSIPv4Secondary = () => {
  if (!dnsServers.value.ipv4_secondary) {
    dnsIPv4SecondaryError.value = 'Secondary IPv4 DNS server is required'
    return false
  }

  const ipv4Regex = /^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$/
  if (!ipv4Regex.test(dnsServers.value.ipv4_secondary)) {
    dnsIPv4SecondaryError.value = 'Invalid IPv4 address format'
    return false
  }

  dnsIPv4SecondaryError.value = ''
  return true
}

const validateDNSIPv6Primary = () => {
  if (!dnsServers.value.ipv6_primary) {
    dnsIPv6PrimaryError.value = ''
    return true
  }

  const ipv6Regex = /^(([0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|::)$/
  if (!ipv6Regex.test(dnsServers.value.ipv6_primary)) {
    dnsIPv6PrimaryError.value = 'Invalid IPv6 address format'
    return false
  }

  dnsIPv6PrimaryError.value = ''
  return true
}

const validateDNSIPv6Secondary = () => {
  if (!dnsServers.value.ipv6_secondary) {
    dnsIPv6SecondaryError.value = ''
    return true
  }

  const ipv6Regex = /^(([0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|::)$/
  if (!ipv6Regex.test(dnsServers.value.ipv6_secondary)) {
    dnsIPv6SecondaryError.value = 'Invalid IPv6 address format'
    return false
  }

  dnsIPv6SecondaryError.value = ''
  return true
}

// DNS lookup function
const performDNSLookup = async (fqdn: string) => {
  isCheckingDNS.value = true
  dnsLookupResult.value = null
  dnsLookupFailed.value = false

  try {
    const response = await apiRequest(`/api/v1/dns/lookup?fqdn=${encodeURIComponent(fqdn)}`)

    if (response.success) {
      // Backend returns arrays, take first element
      const ipv4Array = response.ipv4 || []
      const ipv6Array = response.ipv6 || []

      dnsLookupResult.value = {
        ipv4: ipv4Array.length > 0 ? ipv4Array[0] : undefined,
        ipv6: ipv6Array.length > 0 ? ipv6Array[0] : undefined
      }

      toast.success(`DNS resolved: ${ipv4Array.length} IPv4, ${ipv6Array.length} IPv6 addresses found`)
      isCheckingDNS.value = false
      dnsLookupFailed.value = false
      return true
    } else {
      toast.error(response.error || 'DNS lookup failed')
      isCheckingDNS.value = false
      dnsLookupFailed.value = true
      return false
    }
  } catch (error) {
    console.error('DNS lookup failed:', error)
    toast.error('DNS lookup failed: ' + (error.message || 'Unknown error'))
    isCheckingDNS.value = false
    dnsLookupFailed.value = true
    return false
  }
}

const handleFQDNBlur = async () => {
  if (!validateFQDN()) {
    return
  }

  // Only perform DNS lookup if FQDN changed
  if (endpoints.value.fqdn && endpoints.value.fqdn !== originalFQDN.value) {
    const dnsSuccess = await performDNSLookup(endpoints.value.fqdn)

    // Show DNS result for 3 seconds before auto-saving
    if (dnsSuccess) {
      await new Promise(resolve => setTimeout(resolve, 3000))
      await saveConfiguration()
    }
  }
}

const checkDNSMismatch = () => {
  if (!dnsLookupResult.value) return false

  const ipv4Mismatch = dnsLookupResult.value.ipv4 &&
                       endpoints.value.ipv4 &&
                       dnsLookupResult.value.ipv4 !== endpoints.value.ipv4

  const ipv6Mismatch = dnsLookupResult.value.ipv6 &&
                       endpoints.value.ipv6 &&
                       dnsLookupResult.value.ipv6 !== endpoints.value.ipv6

  return ipv4Mismatch || ipv6Mismatch
}

const updateFromDNS = () => {
  if (dnsLookupResult.value) {
    if (dnsLookupResult.value.ipv4) {
      endpoints.value.ipv4 = dnsLookupResult.value.ipv4
    }
    if (dnsLookupResult.value.ipv6) {
      endpoints.value.ipv6 = dnsLookupResult.value.ipv6
    }
  }
  showDNSMismatchModal.value = false
  proceedWithSave()
}

const confirmManualOverride = () => {
  showDNSMismatchModal.value = false
  proceedWithSave()
}

const proceedWithSave = async () => {
  isSaving.value = true
  try {
    await apiRequest(`/api/v1/admin/agent/${props.serverId}/endpoints`, {
      method: 'POST',
      data: {
        public_ipv4: endpoints.value.ipv4 || null,
        public_ipv6: endpoints.value.ipv6 || null,
        public_fqdn: endpoints.value.fqdn || null,
        endpoint_preference: endpoints.value.preference || 'auto',
        dns_ipv4_primary: dnsServers.value.ipv4_primary || null,
        dns_ipv4_secondary: dnsServers.value.ipv4_secondary || null,
        dns_ipv6_primary: dnsServers.value.ipv6_primary || null,
        dns_ipv6_secondary: dnsServers.value.ipv6_secondary || null
      }
    })

    originalFQDN.value = endpoints.value.fqdn
    // Keep dnsLookupResult visible so user can see what DNS resolved to

    // Emit event to notify parent component to refresh server data
    window.dispatchEvent(new CustomEvent('endpoint-config-updated', {
      detail: {
        agentId: props.serverId,
        public_ipv4: endpoints.value.ipv4,
        public_ipv6: endpoints.value.ipv6,
        public_fqdn: endpoints.value.fqdn,
        endpoint_preference: endpoints.value.preference
      }
    }))

    toast.success('Configuration saved successfully!')
  } catch (error) {
    console.error('Failed to save configuration:', error)
    toast.error('Failed to save configuration: ' + (error.message || 'Unknown error'))
  } finally {
    isSaving.value = false
  }
}

const saveConfiguration = async () => {
  // Check if DNS lookup failed
  if (dnsLookupFailed.value) {
    toast.error('Cannot save: DNS lookup failed. Please fix the FQDN or remove it.')
    return
  }

  // Validate all fields
  const ipv4Valid = validateIPv4()
  const ipv6Valid = validateIPv6()
  const fqdnValid = validateFQDN()
  const dnsIPv4PrimaryValid = validateDNSIPv4Primary()
  const dnsIPv4SecondaryValid = validateDNSIPv4Secondary()
  const dnsIPv6PrimaryValid = validateDNSIPv6Primary()
  const dnsIPv6SecondaryValid = validateDNSIPv6Secondary()

  if (!ipv4Valid || !ipv6Valid || !fqdnValid ||
      !dnsIPv4PrimaryValid || !dnsIPv4SecondaryValid ||
      !dnsIPv6PrimaryValid || !dnsIPv6SecondaryValid) {
    toast.error('Please fix validation errors before saving')
    return
  }

  // Check for DNS mismatch
  if (endpoints.value.fqdn && checkDNSMismatch()) {
    showDNSMismatchModal.value = true
    return
  }

  await proceedWithSave()
}

const isDetecting = ref(false)

const resetToDefaults = async () => {
  isDetecting.value = true
  try {
    // Trigger IP detection on agent
    toast.info('Triggering public IP detection on agent...')

    const response = await apiRequest(`/api/v1/admin/agent/${props.serverId}/endpoints/detect`, {
      method: 'POST'
    })

    if (response.success) {
      toast.success('IP detection triggered successfully')

      // Wait 3 seconds for agent to detect and report new IPs
      await new Promise(resolve => setTimeout(resolve, 3000))

      // Reload configuration from gateway
      await loadConfiguration()

      toast.success('Configuration refreshed with detected values')
    } else {
      toast.error(response.message || 'Failed to trigger IP detection')

      // Fallback: reset to original values
      endpoints.value = { ...originalEndpoints.value }
      originalFQDN.value = originalEndpoints.value.fqdn
      dnsLookupResult.value = null
      ipv4Error.value = ''
      ipv6Error.value = ''
      fqdnError.value = ''
    }
  } catch (error) {
    console.error('Failed to trigger IP detection:', error)
    toast.error('Failed to trigger IP detection: ' + (error.message || 'Unknown error'))

    // Fallback: reset to original values
    endpoints.value = { ...originalEndpoints.value }
    originalFQDN.value = originalEndpoints.value.fqdn
    dnsLookupResult.value = null
    ipv4Error.value = ''
    ipv6Error.value = ''
    fqdnError.value = ''
  } finally {
    isDetecting.value = false
  }
}

const getPreferenceLabel = (pref: string) => {
  const labels = {
    'auto': 'Auto (Prefer FQDN → IPv4 → IPv6)',
    'fqdn': 'FQDN Only',
    'ipv4': 'IPv4 Only',
    'ipv6': 'IPv6 Only'
  }
  return labels[pref] || 'Auto'
}

const getPreferenceIcon = (pref: string) => {
  const icons = {
    'auto': SparklesIcon,
    'fqdn': GlobeAltIcon,
    'ipv4': HashtagIcon,
    'ipv6': Square3Stack3DIcon
  }
  return icons[pref] || SparklesIcon
}

const loadConfiguration = async () => {
  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.serverId}/config`)
    if (response.agent) {
      const loadedEndpoints = {
        ipv4: response.agent.public_ipv4 || '',
        ipv6: response.agent.public_ipv6 || '',
        fqdn: response.agent.public_fqdn || '',
        preference: response.agent.endpoint_preference || 'auto'
      }
      endpoints.value = { ...loadedEndpoints }
      originalEndpoints.value = { ...loadedEndpoints }
      originalFQDN.value = loadedEndpoints.fqdn

      // Load DNS servers
      dnsServers.value = {
        ipv4_primary: response.agent.dns_ipv4_primary || '',
        ipv4_secondary: response.agent.dns_ipv4_secondary || '',
        ipv6_primary: response.agent.dns_ipv6_primary || '',
        ipv6_secondary: response.agent.dns_ipv6_secondary || ''
      }
    }
  } catch (error) {
    console.error('Failed to load configuration:', error)
  }
}

onMounted(() => {
  loadConfiguration()
})
</script>

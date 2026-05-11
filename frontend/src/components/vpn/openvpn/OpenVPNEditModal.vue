<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="$emit('close')">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-overlay transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            enter-to="opacity-100 translate-y-0 sm:scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 translate-y-0 sm:scale-100"
            leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
          >
            <DialogPanel class="relative transform overflow-hidden rounded-xl bg-surface shadow-xl transition-all w-full max-w-2xl">
              <!-- Header -->
              <div class="px-6 py-4 border-b border-border flex items-center justify-between">
                <div>
                  <DialogTitle as="h3" class="text-lg font-semibold text-text">
                    Edit OpenVPN Interface
                  </DialogTitle>
                  <p class="text-sm text-text-secondary">{{ interfaceData?.interface_name }}</p>
                </div>
                <button
                  type="button"
                  class="rounded-md text-text-tertiary hover:text-text-secondary transition-colors"
                  @click="$emit('close')"
                >
                  <XMarkIcon class="h-6 w-6" />
                </button>
              </div>

              <!-- Form -->
              <form @submit.prevent="handleSubmit" class="p-6 space-y-6">
                <!-- Protocol -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    Protocol <span class="text-error-500">*</span>
                  </label>
                  <Listbox v-model="formData.protocol">
                    <div class="relative">
                      <ListboxButton class="relative w-full cursor-default rounded-lg bg-surface py-2 pl-3 pr-10 text-left ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-500 sm:text-sm">
                        <span class="block truncate">{{ getProtocolLabel(formData.protocol) }}</span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                          <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" aria-hidden="true" />
                        </span>
                      </ListboxButton>
                      <transition
                        leave-active-class="transition duration-100 ease-in"
                        leave-from-class="opacity-100"
                        leave-to-class="opacity-0"
                      >
                        <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black/5 focus:outline-none sm:text-sm">
                          <ListboxOption
                            v-for="opt in protocolOptions"
                            :key="opt.value"
                            :value="opt.value"
                            v-slot="{ active, selected }"
                            as="template"
                          >
                            <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-10 pr-4']">
                              <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">{{ opt.label }}</span>
                              <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 left-0 flex items-center pl-3']">
                                <CheckIcon class="h-5 w-5" aria-hidden="true" />
                              </span>
                            </li>
                          </ListboxOption>
                        </ListboxOptions>
                      </transition>
                    </div>
                  </Listbox>
                </div>

                <!-- Listen Port with Chevron Controls -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    Listen Port <span class="text-error-500">*</span>
                  </label>
                  <div class="relative flex items-center">
                    <input
                      v-model.number="formData.listen_port"
                      type="number"
                      min="1"
                      max="65535"
                      required
                      placeholder="1194"
                      @blur="checkPortConflict"
                      class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 pr-10"
                      :class="{'ring-2 ring-error-500': portError}"
                    />
                    <div class="absolute inset-y-0 right-0 flex flex-col border-l border-border">
                      <button type="button" @click="formData.listen_port = Math.min(65535, (formData.listen_port || 1194) + 1); checkPortConflict()" class="flex-1 px-2 hover:bg-surface-tertiary rounded-tr-lg">
                        <ChevronUpIcon class="h-3 w-3 text-text-secondary" />
                      </button>
                      <button type="button" @click="formData.listen_port = Math.max(1, (formData.listen_port || 1194) - 1); checkPortConflict()" class="flex-1 px-2 hover:bg-surface-tertiary rounded-br-lg border-t border-border">
                        <ChevronDownIcon class="h-3 w-3 text-text-secondary" />
                      </button>
                    </div>
                  </div>
                  <p v-if="!portError" class="mt-1 text-xs text-text-secondary">Port 1-65535</p>
                  <p v-else class="mt-1 text-xs text-error-500">{{ portError }}</p>
                </div>

                <!-- Server Networks -->
                <div class="grid grid-cols-2 gap-4">
                  <div>
                    <label class="block text-sm font-medium text-text mb-2">
                      Server Network IPv4 <span class="text-error-500">*</span>
                    </label>
                    <input
                      v-model="formData.subnet"
                      type="text"
                      required
                      placeholder="10.8.0.254/24"
                      @blur="checkNetworkConflict"
                      class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 font-mono"
                      :class="{'ring-2 ring-error-500': networkError}"
                    />
                    <p v-if="!networkError" class="mt-1 text-xs text-text-secondary">IPv4 interface IP with CIDR</p>
                    <p v-else class="mt-1 text-xs text-error-500">{{ networkError }}</p>
                  </div>
                  <div>
                    <label class="block text-sm font-medium text-text mb-2">
                      Server Network IPv6
                    </label>
                    <input
                      v-model="formData.server_network_ipv6"
                      type="text"
                      placeholder="fd00:vpn::1/64"
                      class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 font-mono"
                      :class="{'ring-2 ring-error-500': formData.server_network_ipv6 && !isValidIPv6CIDR(formData.server_network_ipv6)}"
                    />
                    <p v-if="!formData.server_network_ipv6 || isValidIPv6CIDR(formData.server_network_ipv6)" class="mt-1 text-xs text-text-secondary">Gateway-IP form, e.g. <code>fd00:vpn::1/64</code>. Leave empty to disable IPv6.</p>
                    <p v-else class="mt-1 text-xs text-error-500">Invalid IPv6 CIDR. Use <code>&lt;addr&gt;/&lt;prefix&gt;</code> with a private-range (<code>fc00::/7</code>) address.</p>
                  </div>
                </div>

                <!-- DNS Servers -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    DNS Servers
                  </label>
                  <input
                    v-model="formData.dns"
                    type="text"
                    placeholder="8.8.8.8, 8.8.4.4"
                    class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
                  />
                  <p class="mt-1 text-xs text-text-secondary">Comma-separated DNS servers</p>
                </div>

                <!-- Push Routes -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    Push Routes
                  </label>
                  <textarea
                    v-model="formData.push_routes"
                    rows="3"
                    placeholder="192.168.1.0/24&#10;10.0.0.0/8"
                    class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 font-mono text-sm"
                  ></textarea>
                  <p class="mt-1 text-xs text-text-secondary">One route per line (CIDR notation)</p>
                </div>

                <!-- Advanced Options Collapsible -->
                <div class="border-t border-border pt-4">
                  <button
                    type="button"
                    @click="showAdvancedOptions = !showAdvancedOptions"
                    class="flex items-center justify-between w-full text-left"
                  >
                    <span class="text-sm font-medium text-text">Advanced Options</span>
                    <ChevronDownIcon
                      :class="[showAdvancedOptions ? 'rotate-180' : '', 'h-5 w-5 text-text-secondary transition-transform duration-200']"
                    />
                  </button>

                  <div v-show="showAdvancedOptions" class="mt-4 space-y-4">
                    <!-- Row 1: General -->
                    <div class="grid grid-cols-2 gap-4">
                      <div>
                        <label class="block text-sm font-medium text-text mb-1">Description</label>
                        <input
                          v-model="formData.description"
                          type="text"
                          placeholder="Interface notes"
                          class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm"
                        />
                      </div>
                      <div>
                        <label class="block text-sm font-medium text-text mb-1">Tunnel MTU</label>
                        <div class="relative flex items-center">
                          <input
                            v-model.number="formData.tun_mtu"
                            type="number"
                            min="576"
                            max="9000"
                            placeholder="1500"
                            class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm pr-10"
                          />
                          <div class="absolute inset-y-0 right-0 flex flex-col border-l border-border">
                            <button type="button" @click="formData.tun_mtu = Math.min(9000, (formData.tun_mtu || 1500) + 10)" class="flex-1 px-1.5 hover:bg-surface-tertiary rounded-tr-lg">
                              <ChevronUpIcon class="h-2.5 w-2.5 text-text-secondary" />
                            </button>
                            <button type="button" @click="formData.tun_mtu = Math.max(576, (formData.tun_mtu || 1500) - 10)" class="flex-1 px-1.5 hover:bg-surface-tertiary rounded-br-lg border-t border-border">
                              <ChevronDownIcon class="h-2.5 w-2.5 text-text-secondary" />
                            </button>
                          </div>
                        </div>
                      </div>
                    </div>

                    <!-- Row 2: Security -->
                    <div class="grid grid-cols-3 gap-4">
                      <div>
                        <label class="block text-sm font-medium text-text mb-1">Cipher</label>
                        <Listbox v-model="formData.cipher">
                          <div class="relative">
                            <ListboxButton class="relative w-full cursor-default rounded-lg bg-surface py-2 pl-3 pr-8 text-left ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-500 text-sm">
                              <span class="block truncate">{{ formData.cipher || 'Select' }}</span>
                              <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                                <ChevronUpDownIcon class="h-4 w-4 text-text-secondary" aria-hidden="true" />
                              </span>
                            </ListboxButton>
                            <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                              <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-sm shadow-lg ring-1 ring-black/5 focus:outline-none">
                                <ListboxOption v-for="opt in cipherOptions" :key="opt" :value="opt" v-slot="{ active, selected }" as="template">
                                  <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-8 pr-4']">
                                    <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">{{ opt }}</span>
                                    <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 left-0 flex items-center pl-2']">
                                      <CheckIcon class="h-4 w-4" aria-hidden="true" />
                                    </span>
                                  </li>
                                </ListboxOption>
                              </ListboxOptions>
                            </transition>
                          </div>
                        </Listbox>
                      </div>
                      <div>
                        <label class="block text-sm font-medium text-text mb-1">Auth Digest</label>
                        <Listbox v-model="formData.auth_digest">
                          <div class="relative">
                            <ListboxButton class="relative w-full cursor-default rounded-lg bg-surface py-2 pl-3 pr-8 text-left ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-500 text-sm">
                              <span class="block truncate">{{ formData.auth_digest || 'Select' }}</span>
                              <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                                <ChevronUpDownIcon class="h-4 w-4 text-text-secondary" aria-hidden="true" />
                              </span>
                            </ListboxButton>
                            <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                              <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-sm shadow-lg ring-1 ring-black/5 focus:outline-none">
                                <ListboxOption v-for="opt in authDigestOptions" :key="opt" :value="opt" v-slot="{ active, selected }" as="template">
                                  <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-8 pr-4']">
                                    <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">{{ opt }}</span>
                                    <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 left-0 flex items-center pl-2']">
                                      <CheckIcon class="h-4 w-4" aria-hidden="true" />
                                    </span>
                                  </li>
                                </ListboxOption>
                              </ListboxOptions>
                            </transition>
                          </div>
                        </Listbox>
                      </div>
                      <div>
                        <label class="block text-sm font-medium text-text mb-1">Compression</label>
                        <Listbox v-model="formData.compress">
                          <div class="relative">
                            <ListboxButton class="relative w-full cursor-default rounded-lg bg-surface py-2 pl-3 pr-8 text-left ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-500 text-sm">
                              <span class="block truncate">{{ getCompressionLabel(formData.compress) }}</span>
                              <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                                <ChevronUpDownIcon class="h-4 w-4 text-text-secondary" aria-hidden="true" />
                              </span>
                            </ListboxButton>
                            <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                              <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-sm shadow-lg ring-1 ring-black/5 focus:outline-none">
                                <ListboxOption v-for="opt in compressionOptions" :key="opt.value" :value="opt.value" v-slot="{ active, selected }" as="template">
                                  <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-8 pr-4']">
                                    <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">{{ opt.label }}</span>
                                    <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 left-0 flex items-center pl-2']">
                                      <CheckIcon class="h-4 w-4" aria-hidden="true" />
                                    </span>
                                  </li>
                                </ListboxOption>
                              </ListboxOptions>
                            </transition>
                          </div>
                        </Listbox>
                      </div>
                    </div>

                    <!-- Row 3: Connection -->
                    <div class="grid grid-cols-4 gap-4">
                      <div>
                        <label class="block text-sm font-medium text-text mb-1">Keepalive Int.</label>
                        <div class="relative flex items-center">
                          <input
                            v-model.number="formData.keepalive_interval"
                            type="number"
                            min="1"
                            max="3600"
                            placeholder="10"
                            class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm pr-8"
                          />
                          <div class="absolute inset-y-0 right-0 flex flex-col border-l border-border">
                            <button type="button" @click="formData.keepalive_interval = Math.min(3600, (formData.keepalive_interval || 10) + 5)" class="flex-1 px-1 hover:bg-surface-tertiary rounded-tr-lg">
                              <ChevronUpIcon class="h-2.5 w-2.5 text-text-secondary" />
                            </button>
                            <button type="button" @click="formData.keepalive_interval = Math.max(1, (formData.keepalive_interval || 10) - 5)" class="flex-1 px-1 hover:bg-surface-tertiary rounded-br-lg border-t border-border">
                              <ChevronDownIcon class="h-2.5 w-2.5 text-text-secondary" />
                            </button>
                          </div>
                        </div>
                      </div>
                      <div>
                        <label class="block text-sm font-medium text-text mb-1">Keepalive Timeout</label>
                        <div class="relative flex items-center">
                          <input
                            v-model.number="formData.keepalive_timeout"
                            type="number"
                            min="10"
                            max="3600"
                            placeholder="120"
                            class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm pr-8"
                          />
                          <div class="absolute inset-y-0 right-0 flex flex-col border-l border-border">
                            <button type="button" @click="formData.keepalive_timeout = Math.min(3600, (formData.keepalive_timeout || 120) + 10)" class="flex-1 px-1 hover:bg-surface-tertiary rounded-tr-lg">
                              <ChevronUpIcon class="h-2.5 w-2.5 text-text-secondary" />
                            </button>
                            <button type="button" @click="formData.keepalive_timeout = Math.max(10, (formData.keepalive_timeout || 120) - 10)" class="flex-1 px-1 hover:bg-surface-tertiary rounded-br-lg border-t border-border">
                              <ChevronDownIcon class="h-2.5 w-2.5 text-text-secondary" />
                            </button>
                          </div>
                        </div>
                      </div>
                      <div>
                        <label class="block text-sm font-medium text-text mb-1">Max Clients</label>
                        <div class="relative flex items-center">
                          <input
                            v-model.number="formData.max_clients"
                            type="number"
                            min="1"
                            max="10000"
                            placeholder="100"
                            class="w-full rounded-lg border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm pr-8"
                          />
                          <div class="absolute inset-y-0 right-0 flex flex-col border-l border-border">
                            <button type="button" @click="formData.max_clients = Math.min(10000, (formData.max_clients || 100) + 10)" class="flex-1 px-1 hover:bg-surface-tertiary rounded-tr-lg">
                              <ChevronUpIcon class="h-2.5 w-2.5 text-text-secondary" />
                            </button>
                            <button type="button" @click="formData.max_clients = Math.max(1, (formData.max_clients || 100) - 10)" class="flex-1 px-1 hover:bg-surface-tertiary rounded-br-lg border-t border-border">
                              <ChevronDownIcon class="h-2.5 w-2.5 text-text-secondary" />
                            </button>
                          </div>
                        </div>
                      </div>
                      <div>
                        <label class="block text-sm font-medium text-text mb-1">Verbosity</label>
                        <Listbox v-model="formData.log_verbosity">
                          <div class="relative">
                            <ListboxButton class="relative w-full cursor-default rounded-lg bg-surface py-2 pl-3 pr-8 text-left ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-500 text-sm">
                              <span class="block truncate">{{ getVerbosityLabel(formData.log_verbosity) }}</span>
                              <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                                <ChevronUpDownIcon class="h-4 w-4 text-text-secondary" aria-hidden="true" />
                              </span>
                            </ListboxButton>
                            <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                              <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-sm shadow-lg ring-1 ring-black/5 focus:outline-none">
                                <ListboxOption v-for="opt in verbosityOptions" :key="opt.value" :value="opt.value" v-slot="{ active, selected }" as="template">
                                  <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-8 pr-4']">
                                    <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">{{ opt.label }}</span>
                                    <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 left-0 flex items-center pl-2']">
                                      <CheckIcon class="h-4 w-4" aria-hidden="true" />
                                    </span>
                                  </li>
                                </ListboxOption>
                              </ListboxOptions>
                            </transition>
                          </div>
                        </Listbox>
                      </div>
                    </div>

                    <!-- Row 4: Toggles -->
                    <div class="flex items-center space-x-6">
                      <label class="flex items-center space-x-2">
                        <input
                          v-model="formData.autostart"
                          type="checkbox"
                          class="rounded border-border text-primary-600 focus:ring-primary-500"
                        />
                        <span class="text-sm text-text">Auto-Start</span>
                      </label>
                      <label class="flex items-center space-x-2">
                        <input
                          v-model="formData.client_to_client"
                          type="checkbox"
                          class="rounded border-border text-primary-600 focus:ring-primary-500"
                        />
                        <span class="text-sm text-text">Client-to-Client</span>
                      </label>
                    </div>
                  </div>
                </div>

                <!-- Inline submit error (from backend or pre-submit checks) -->
                <p v-if="submitError" class="text-sm text-error-500 mt-2">{{ submitError }}</p>

                <!-- Actions -->
                <div class="flex justify-end space-x-3 pt-4 border-t border-border">
                  <button
                    type="button"
                    @click="$emit('close')"
                    class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-lg hover:bg-surface-tertiary"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    :disabled="saving || !!portError || !!networkError"
                    class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-500 disabled:opacity-50"
                  >
                    {{ saving ? 'Saving...' : 'Save Changes' }}
                  </button>
                </div>
              </form>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Listbox, ListboxButton, ListboxOptions, ListboxOption } from '@headlessui/vue'
import { XMarkIcon, ChevronDownIcon, ChevronUpIcon, ChevronUpDownIcon, CheckIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { cidrOverlap } from '@/composables/useInterfaceValidation.js'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  interfaceData: {
    type: Object,
    default: null
  },
  // Cross-protocol existing interfaces (WG + OpenVPN + IPSec). Used for
  // port and CIDR overlap detection — backend rejects with 409/400 but
  // we surface the conflict inline before submit for a better UX.
  existingInterfaces: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['close', 'updated'])

const saving = ref(false)
// Inline submit errors (from backend or pre-submit validation).
const submitError = ref('')
const portError = ref('')
const networkError = ref('')

// Cross-protocol port conflict check (excluding self).
const checkPortConflict = () => {
  portError.value = ''
  const port = parseInt(formData.value.listen_port)
  if (!port || port < 1) return
  const agentId = props.interfaceData?.agent_id
  const selfId = props.interfaceData?.id
  const conflict = props.existingInterfaces.find(i =>
    i.listen_port === port &&
    i.id !== selfId &&
    (!agentId || i.agent_id === agentId)
  )
  if (conflict) {
    portError.value = `Port ${port} is already in use by "${conflict.interface_name}" (${conflict.protocol || 'unknown'}) on the same agent.`
  }
}

// Cross-protocol CIDR overlap check (excluding self).
const checkNetworkConflict = () => {
  networkError.value = ''
  const subnet = formData.value.subnet
  if (!subnet) return
  const agentId = props.interfaceData?.agent_id
  const selfId = props.interfaceData?.id
  for (const iface of props.existingInterfaces) {
    if (iface.id === selfId) continue
    if (agentId && iface.agent_id !== agentId) continue
    const candidates = []
    if (Array.isArray(iface.address)) candidates.push(...iface.address)
    if (iface.server_network) candidates.push(iface.server_network)
    if (iface.virtual_ip_pool) candidates.push(iface.virtual_ip_pool)
    for (const c of candidates) {
      if (c && cidrOverlap(subnet, c)) {
        networkError.value = `Network ${subnet} overlaps with "${iface.interface_name}" (${iface.protocol || 'unknown'}) using ${c}.`
        return
      }
    }
  }
}
const formData = ref({
  protocol: 'udp',
  listen_port: 1194,
  subnet: '',
  server_network_ipv6: '',
  dns: '',
  push_routes: '',
  // Advanced options
  tun_mtu: 1420,
  description: '',
  autostart: true,
  cipher: 'AES-256-GCM',
  auth_digest: 'SHA256',
  compress: 'none',
  keepalive_interval: 10,
  keepalive_timeout: 120,
  max_clients: 100,
  client_to_client: false,
  log_verbosity: 3
})

// Toggle for advanced options visibility
const showAdvancedOptions = ref(false)

// Option arrays for Listbox components
const protocolOptions = [
  { value: 'udp', label: 'UDP (Recommended)' },
  { value: 'tcp', label: 'TCP' }
]

const cipherOptions = ['AES-256-GCM', 'AES-128-GCM', 'AES-256-CBC', 'CHACHA20-POLY1305']
const authDigestOptions = ['SHA256', 'SHA384', 'SHA512']
const compressionOptions = [
  { value: 'none', label: 'None' },
  { value: 'lz4-v2', label: 'LZ4 v2' },
  { value: 'lz4', label: 'LZ4' },
  { value: 'lzo', label: 'LZO' }
]
const verbosityOptions = [
  { value: 0, label: '0 - Silent' },
  { value: 1, label: '1 - Minimal' },
  { value: 3, label: '3 - Normal' },
  { value: 5, label: '5 - Debug' }
]

// Label helper functions
const getProtocolLabel = (val) => protocolOptions.find(o => o.value === val)?.label || val
const getCompressionLabel = (val) => compressionOptions.find(o => o.value === val)?.label || val
const getVerbosityLabel = (val) => verbosityOptions.find(o => o.value === val)?.label || val

// Lightweight IPv6 CIDR validator. Accepts any IPv6 address form (gateway-IP
// form like fd00::1/64, network form fd00::/64, or Privycs-WG max-host form
// fd00::ffff:ffff:ffff:ffff/64) and requires the prefix be between 8 and
// 128. Private-range hint (fc00::/7) is a soft suggestion — the validator
// accepts any valid CIDR, the backend's validateSubnetNotLocal does the
// hard rejection for overlap with public ranges bound to the gateway's
// own interfaces.
const isValidIPv6CIDR = (s) => {
  if (!s) return true
  const m = String(s).match(/^([0-9a-fA-F:]+)\/(\d{1,3})$/)
  if (!m) return false
  const prefix = parseInt(m[2], 10)
  if (prefix < 8 || prefix > 128) return false
  const addr = m[1]
  // Reject obvious malformations; IPv6 must contain at least one colon.
  if (!addr.includes(':')) return false
  // Reject pure IPv4 masquerading as IPv6.
  if (/^\d+\.\d+\.\d+\.\d+$/.test(addr)) return false
  return true
}

// Watch interface data changes to populate the form. Watching interfaceData
// (not just props.open) ensures the form repopulates when the parent swaps
// the edited interface or loads data asynchronously after the modal opened.
// Matches the IPSec modal pattern.
watch(() => props.interfaceData, (iface) => {
  // Clear stale inline errors whenever the edited interface swaps.
  submitError.value = ''
  portError.value = ''
  networkError.value = ''
  if (!iface) return

  formData.value = {
    protocol: iface.protocol || 'udp',
    listen_port: iface.listen_port || 1194,
    subnet: iface.server_network || '',
    server_network_ipv6: iface.server_network_ipv6 || '',
    dns: Array.isArray(iface.push_dns) ? iface.push_dns.join(', ') : (iface.push_dns || ''),
    push_routes: Array.isArray(iface.push_routes) ? iface.push_routes.join('\n') : (iface.push_routes || ''),
    // Advanced options - read from interface data
    tun_mtu: iface.tun_mtu || 1420,
    description: iface.description || '',
    autostart: iface.autostart ?? true,
    cipher: iface.cipher || 'AES-256-GCM',
    auth_digest: iface.auth_digest || 'SHA256',
    compress: iface.compress || 'none',
    keepalive_interval: iface.keepalive_interval || 10,
    keepalive_timeout: iface.keepalive_timeout || 120,
    max_clients: iface.max_clients || 100,
    client_to_client: iface.client_to_client || false,
    log_verbosity: iface.log_verbosity ?? 3
  }
}, { immediate: true, deep: true })

const handleSubmit = async () => {
  if (!props.interfaceData?.id) return

  // Pre-submit cross-protocol conflict checks. Backend will reject too
  // (409 for port, 400 for CIDR overlap), but surfacing inline avoids the
  // generic save-failure toast and lets the user fix the form in place.
  submitError.value = ''
  checkPortConflict()
  checkNetworkConflict()
  if (portError.value || networkError.value) {
    submitError.value = 'Please resolve the conflicts above before saving.'
    return
  }

  saving.value = true
  try {
    const payload = {
      protocol: formData.value.protocol,
      listen_port: parseInt(formData.value.listen_port),
      server_network: formData.value.subnet,
      server_network_ipv6: formData.value.server_network_ipv6 || '',
      push_dns: formData.value.dns ? formData.value.dns.split(',').map(d => d.trim()).filter(d => d) : [],
      push_routes: formData.value.push_routes ? formData.value.push_routes.split(/[\n,]/).map(r => r.trim()).filter(r => r) : [],
      // Advanced options
      tun_mtu: formData.value.tun_mtu || 1420,
      description: formData.value.description || '',
      autostart: formData.value.autostart,
      cipher: formData.value.cipher || 'AES-256-GCM',
      auth_digest: formData.value.auth_digest || 'SHA256',
      compress: formData.value.compress || 'none',
      keepalive_interval: formData.value.keepalive_interval || 10,
      keepalive_timeout: formData.value.keepalive_timeout || 120,
      max_clients: formData.value.max_clients || 100,
      client_to_client: formData.value.client_to_client || false,
      log_verbosity: formData.value.log_verbosity ?? 3
    }

    await apiRequest(`/api/v1/openvpn/interfaces/${props.interfaceData.id}`, {
      method: 'PUT',
      body: JSON.stringify(payload)
    })

    emit('updated')
    emit('close')
  } catch (err) {
    console.error('Failed to update OpenVPN interface:', err)
    submitError.value = err?.message || 'Failed to save changes. Please check the server logs.'
  } finally {
    saving.value = false
  }
}
</script>

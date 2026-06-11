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
            <DialogPanel class="modal relative transform px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-3xl sm:p-6 max-h-[90vh] overflow-y-auto">
              <div>
                <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-proto-openvpn/10">
                  <svg class="h-6 w-6 fill-proto-openvpn" viewBox="0 0 24 24" >
                    <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                  </svg>
                </div>
                <div class="mt-3 text-center sm:mt-5">
                  <DialogTitle as="h3" class="text-base font-semibold leading-6 text-text">
                    Add OpenVPN Client (Extended)
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="text-sm text-text-secondary">
                      Full configuration options for OpenVPN client
                    </p>
                  </div>
                </div>
              </div>

              <form @submit.prevent="saveClient" class="mt-5 sm:mt-6">
                <div class="space-y-4">
                  <!-- Template-First Mode: Select Template First -->
                  <div v-if="isTemplateFirstMode && templates.length > 0" class="p-4 rounded-lg bg-proto-openvpn/10 border border-proto-openvpn/30">
                    <label class="block text-sm font-medium text-proto-openvpn">
                      Select Template <span class="text-error-500">*</span>
                    </label>
                    <p class="text-xs text-proto-openvpn/80 mb-3">Choose a template to auto-fill configuration</p>
                    <Menu as="div" class="relative">
                      <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-2 ring-inset ring-proto-openvpn focus:outline-none focus:ring-2 focus:ring-proto-openvpn sm:text-sm">
                        <span class="block truncate">{{ selectedTemplate ? selectedTemplate.template_name : 'Select a template to start' }}</span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                          <ChevronDownIcon class="h-5 w-5 text-proto-openvpn" />
                        </span>
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                        <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                          <MenuItem v-for="template in templates" :key="template.id" v-slot="{ active }">
                            <button
                              type="button"
                              @click="applyTemplateAndExitFirstMode(template)"
                              :class="[active ? 'bg-proto-openvpn text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']"
                            >
                              <span class="block truncate font-medium">{{ template.template_name }}</span>
                              <span class="block truncate text-xs" :class="active ? 'text-proto-openvpn-200' : 'text-text-secondary'">
                                {{ template.interface_name || 'Any Interface' }} - {{ template.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}
                              </span>
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>

                  <!-- No templates available in template-first mode -->
                  <div v-else-if="isTemplateFirstMode && templates.length === 0" class="p-4 rounded-lg bg-warning-50 dark:bg-warning-900/20 border border-warning-200 dark:border-warning-800 text-center">
                    <p class="text-sm text-warning-700 dark:text-warning-300">No templates available</p>
                    <p class="text-xs text-warning-600 dark:text-warning-400 mt-1">Create a template first or continue with manual configuration</p>
                    <button type="button" @click="isTemplateFirstMode = false" class="mt-2 text-xs text-proto-openvpn hover:text-proto-openvpn/80">
                      Continue without template
                    </button>
                  </div>

                  <!-- Row 1: Client Name & Device Type -->
                  <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Client Name <span class="text-error-500">*</span>
                      </label>
                      <div class="mt-1">
                        <input
                          v-model="formData.client_name"
                          type="text"
                          required
                          class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                          placeholder="John's Laptop"
                        />
                      </div>
                      <p class="mt-1 text-xs text-text-tertiary">Friendly name for this client</p>
                    </div>

                    <div>
                      <label class="block text-sm font-medium text-text">Device Type</label>
                      <div class="mt-1">
                        <Menu as="div" class="relative">
                          <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                            <span class="flex items-center">
                              <PeerAvatar :peer-type="formData.client_type" size="sm" class="mr-2" />
                              <span>{{ getClientTypeLabel(formData.client_type) }}</span>
                            </span>
                            <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                              <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                            </span>
                          </MenuButton>
                          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                            <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                              <MenuItem v-for="type in clientTypes" :key="type.value" v-slot="{ active }">
                                <button
                                  type="button"
                                  @click="formData.client_type = type.value"
                                  :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left flex items-center']"
                                >
                                  <PeerAvatar :peer-type="type.value" size="sm" class="mr-2" />
                                  {{ type.label }}
                                </button>
                              </MenuItem>
                            </MenuItems>
                          </transition>
                        </Menu>
                      </div>
                    </div>
                  </div>

                  <!-- Row 2: Interface Selection -->
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Interface <span class="text-error-500">*</span>
                    </label>
                    <div class="mt-1">
                      <Menu as="div" class="relative">
                        <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                          <span class="block truncate">{{ selectedInterfaceName || 'Select Interface' }}</span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                            <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                          </span>
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                          <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                            <MenuItem v-for="iface in interfaces" :key="iface.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="selectInterface(iface)"
                                :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']"
                              >
                                <span>{{ iface.interface_name }}</span>
                                <span class="ml-2 text-xs" :class="active ? 'text-primary-200' : 'text-text-tertiary'">
                                  {{ iface.interface_role || 'standard' }}
                                </span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                  </div>

                  <!-- Row 3: Template Selection -->
                  <div v-if="availableTemplates.length > 0">
                    <label class="block text-sm font-medium text-text">
                      Use Template <span class="text-xs text-text-tertiary">(Optional)</span>
                    </label>
                    <div class="mt-1">
                      <Menu as="div" class="relative">
                        <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                          <span class="block truncate">{{ selectedTemplate ? selectedTemplate.template_name : 'No template (manual)' }}</span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                            <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                          </span>
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                          <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                            <MenuItem v-slot="{ active }">
                              <button
                                type="button"
                                @click="clearTemplate"
                                :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left italic']"
                              >
                                No template (manual configuration)
                              </button>
                            </MenuItem>
                            <MenuItem v-for="template in availableTemplates" :key="template.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="applyTemplate(template)"
                                :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']"
                              >
                                <span class="block truncate">{{ template.template_name }}</span>
                                <span class="block truncate text-xs" :class="active ? 'text-info-200' : 'text-text-secondary'">
                                  {{ template.tunnel_type === 'full' ? 'Full tunnel' : 'Split tunnel' }}
                                </span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                  </div>

                  <!-- Row 4: User Assignment -->
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Assigned User <span class="text-xs text-text-tertiary">(Optional)</span>
                    </label>
                    <div class="mt-1">
                      <Menu as="div" class="relative">
                        <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                          <span class="block truncate">{{ selectedUserLabel || 'No user assigned' }}</span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                            <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                          </span>
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                          <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                            <MenuItem v-slot="{ active }">
                              <button
                                type="button"
                                @click="formData.user_id = ''"
                                :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left italic']"
                              >
                                No user assigned
                              </button>
                            </MenuItem>
                            <MenuItem v-for="user in users" :key="user.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="formData.user_id = user.id"
                                :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']"
                              >
                                <span class="block truncate">{{ user.display_name || user.email }}</span>
                                <span v-if="user.role" class="block truncate text-xs" :class="active ? 'text-primary-200' : 'text-text-secondary'">{{ user.role }}</span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                  </div>

                  <!-- Access Duration -->
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Access Duration <span class="text-xs text-text-tertiary">(Optional)</span>
                    </label>
                    <div class="mt-1">
                      <Menu as="div" class="relative">
                        <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                          <span class="block truncate">{{ selectedDurationLabel }}</span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                            <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                          </span>
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                          <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                            <MenuItem v-slot="{ active }">
                              <button type="button" @click="formData.expires_in_hours = 0"
                                :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']">
                                Permanent (no expiry)
                              </button>
                            </MenuItem>
                            <MenuItem v-for="opt in durationOptions" :key="opt.value" v-slot="{ active }">
                              <button type="button" @click="formData.expires_in_hours = opt.value"
                                :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']">
                                {{ opt.label }}
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                    <p class="mt-1 text-xs text-text-tertiary">Client will be automatically disconnected after this duration</p>
                  </div>

                  <!-- IP Addresses Section -->
                  <div class="space-y-4 rounded-lg bg-surface-secondary p-4">
                    <h4 class="text-sm font-semibold text-text">Client IP Address</h4>

                    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                      <div>
                        <label class="block text-sm font-medium text-text">
                          IP Address (IPv4) <span class="text-error-500">*</span>
                        </label>
                        <div class="mt-1">
                          <input
                            v-model="formData.static_ip"
                            type="text"
                            required
                            class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm font-mono border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                            :placeholder="suggestedIP || '10.8.0.50'"
                          />
                        </div>
                        <p class="mt-1 text-xs text-text-tertiary">Client's IPv4 address in the VPN tunnel</p>
                      </div>

                      <div v-if="selectedInterfaceHasIPv6">
                        <label class="block text-sm font-medium text-text">
                          IP Address (IPv6) <span class="text-xs text-text-tertiary">(Optional)</span>
                        </label>
                        <div class="mt-1">
                          <input
                            v-model="formData.static_ip_ipv6"
                            type="text"
                            class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm font-mono border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                            :placeholder="suggestedIPv6 || 'fd00::2'"
                          />
                        </div>
                        <p class="mt-1 text-xs text-text-tertiary">Client's IPv6 address in the VPN tunnel</p>
                      </div>
                    </div>

                    <!-- Network info box -->
                    <div v-if="selectedInterfaceNetwork" class="text-xs text-primary-700 dark:text-primary-300 bg-primary-50 dark:bg-primary-900/30 p-2 rounded">
                      <p><span class="font-medium">Network:</span> {{ selectedInterfaceNetwork }} | <span class="font-medium">Next Free:</span> {{ suggestedIP }}</p>
                    </div>
                  </div>

                  <!-- Persistent Tunnel Toggle -->
                  <div class="flex items-center justify-between py-2">
                    <div>
                      <label class="text-sm font-medium text-text">Persistent Tunnel</label>
                      <p class="text-xs text-text-tertiary">Keep connection active when device sleeps</p>
                    </div>
                    <button
                      type="button"
                      @click="formData.persistent_tunnel = !formData.persistent_tunnel"
                      :class="[
                        formData.persistent_tunnel ? 'bg-primary-600' : 'bg-surface-tertiary',
                        'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2'
                      ]"
                      role="switch"
                      :aria-checked="formData.persistent_tunnel"
                    >
                      <span :class="[formData.persistent_tunnel ? 'translate-x-5' : 'translate-x-0', 'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                    </button>
                  </div>

                  <!-- Network Selector for non-overlay_clients interfaces (routing, standard) -->
                  <NetworkSelector
                    v-if="!isOverlayClientInterface"
                    v-model:serverNetworks="formData.server_networks"
                    v-model:peerNetworks="formData.peer_networks"
                    serverLabel="Push Routes"
                    peerLabel="Networks Behind Peer"
                    serverHelpText="Routes pushed to the client. Traffic for these networks goes through the VPN tunnel. Format: one route per line (CIDR or 'route network netmask')."
                    peerHelpText="Networks that exist behind this client (e.g., a branch office LAN). The server routes traffic for these networks through this client's tunnel."
                  />

                  <!-- Bypass Networks (only for overlay_clients interfaces) -->
                  <BypassNetworkSelector
                    v-if="isOverlayClientInterface"
                    v-model="formData.bypass_networks"
                    label="Bypass Networks"
                    helpText="Networks that bypass the overlay/privacy tunnel and go directly to the ISP. Used for streaming services or geo-dependent content."
                  />

                  <!-- Excluded Networks (overlay_clients interfaces only) -->
                  <ExcludedNetworkSelector
                    v-if="isOverlayClientInterface"
                    v-model="formData.excluded_networks"
                    :vpn-subnet="selectedInterfaceNetwork"
                    label="Excluded Networks"
                    helpText="Networks routed via the client's local gateway, bypassing the VPN."
                  />

                  <!-- Push Routes with Calculator (for overlay_clients interfaces) -->
                  <div v-if="isOverlayClientInterface">
                    <div class="flex items-center justify-between mb-2">
                      <AppTooltip text="Routes pushed to the client. Traffic for these networks goes through the VPN tunnel. Format: one route per line (CIDR or 'route network netmask').">
                      <label class="block text-sm font-medium text-text">
                        Push Routes
                      </label>
                      </AppTooltip>
                      <button type="button" @click.stop="showCalculator = true"
                        class="inline-flex items-center gap-1 text-xs text-primary-600 hover:text-primary-500">
                        <CalculatorIcon class="h-4 w-4" />
                        Calculator
                      </button>
                    </div>
                    <textarea
                      v-model="formData.server_networks"
                      rows="3"
                      placeholder="route 192.168.1.0 255.255.255.0&#10;route 10.0.0.0 255.0.0.0"
                      class="w-full rounded-md border-0 py-2.5 px-3 bg-surface text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-500 font-mono text-sm"
                    ></textarea>
                    <p class="mt-1 text-xs text-text-secondary">
                      Client-specific routes (one per line, format: route &lt;network&gt; &lt;netmask&gt;)
                    </p>
                  </div>

                  <!-- Error Message -->
                  <div v-if="formError" class="rounded-md bg-error-50 dark:bg-error-900/20 p-4">
                    <div class="flex">
                      <ExclamationCircleIcon class="h-5 w-5 text-error-400" aria-hidden="true" />
                      <div class="ml-3">
                        <p class="text-sm text-error-700 dark:text-error-200">{{ formError }}</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Action Buttons -->
                <div class="mt-6 flex justify-end gap-3">
                  <button
                    type="button"
                    @click="$emit('close')"
                    class="rounded-md bg-surface px-4 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-secondary"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    :disabled="saving || !isFormValid"
                    class="inline-flex items-center gap-2 rounded-md bg-primary-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    <span v-if="saving" class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-solid border-current border-r-transparent"></span>
                    {{ saving ? 'Creating...' : 'Create Client' }}
                  </button>
                </div>
              </form>

              <!-- Push Routes Calculator Modal — rendered as a CHILD of this
                   DialogPanel (not a sibling of the outer Dialog) so HeadlessUI's
                   parent.panel.contains(target) check returns true for clicks
                   inside the calculator. -->
              <AllowedIpsGeneratorModal
                :open="showCalculator"
                mode="openvpn"
                @close="showCalculator = false"
                @apply="applyCalculatorRoutes"
                @apply-excluded="applyCalculatorExcluded"
              />
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import { ChevronDownIcon, ExclamationCircleIcon } from '@heroicons/vue/24/outline'
import { CalculatorIcon } from '@heroicons/vue/24/solid'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import ExcludedNetworkSelector from '@/components/peers/ExcludedNetworkSelector.vue'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'
import AllowedIpsGeneratorModal from '@/components/peers/AllowedIpsGeneratorModal.vue'
import { apiRequest } from '@/config/api'
import { getOpenVPNInterfaces, createOpenVPNClient } from '@/services/openvpnApi'
import { listClientTemplates } from '@/services/openvpnClientTemplatesApi'
import { getAllPeerTypes } from '@/utils/peerTypeIcons.js'
import AppTooltip from '@/components/ui/AppTooltip.vue'

interface OpenVPNInterface {
  id: number | string
  interface_name: string
  interface_role?: string
  interface_type?: string
  server_network?: string
  server_network_ipv6?: string
}

interface User {
  id: string
  email: string
  display_name?: string
  role?: string
}

interface ClientTemplate {
  id: number
  template_name: string
  client_type?: string
  tunnel_type?: string
  interface_id?: number | string
  push_routes?: string[]
  iroute?: string[]
  bypass_networks?: string[]
}

const props = defineProps<{
  open: boolean
  users: User[]
  templateFirstMode?: boolean
}>()

// Local template-first mode state
const isTemplateFirstMode = ref(false)

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'created'): void
}>()

// Get all peer types for client type selection
const allPeerTypes = getAllPeerTypes()

// Access duration options
const durationOptions = [
  { value: 1, label: '1 hour' },
  { value: 4, label: '4 hours' },
  { value: 8, label: '8 hours' },
  { value: 24, label: '24 hours' },
  { value: 168, label: '7 days' },
  { value: 720, label: '30 days' },
]

// Form state
const showCalculator = ref(false)
const formData = ref({
  client_name: '',
  client_type: 'laptop',
  interface_id: '',
  user_id: '',
  static_ip: '',
  static_ip_ipv6: '',
  persistent_tunnel: true,
  server_networks: '',
  peer_networks: '',
  bypass_networks: '',
  excluded_networks: '',
  expires_in_hours: 0,
})

const selectedDurationLabel = computed(() => {
  if (!formData.value.expires_in_hours) return 'Permanent (no expiry)'
  const opt = durationOptions.find(o => o.value === formData.value.expires_in_hours)
  return opt ? opt.label : `${formData.value.expires_in_hours} hours`
})

const saving = ref(false)
const formError = ref('')
const interfaces = ref<OpenVPNInterface[]>([])
const templates = ref<ClientTemplate[]>([])
const selectedTemplate = ref<ClientTemplate | null>(null)
const suggestedIP = ref('')
// IPv6 next-free suggestion. Populated by suggestNextAvailableIP() after the
// IPv4 path completes. Bound to the IPv6 input's placeholder AND auto-filled
// into formData.static_ip_ipv6 so the create payload carries it without the
// user typing — same UX as IPv4. Without this, the IPv6 toggle was hint-only
// and clients shipped with NULL assigned_ip_ipv6 in the DB even on dual-stack
// interfaces.
const suggestedIPv6 = ref('')

// Client types using peer types system
const clientTypes = computed(() => allPeerTypes)

const getClientTypeLabel = (type: string) => {
  const found = allPeerTypes.find(t => t.value === type)
  return found ? found.label : 'Other'
}

// Computed
const selectedInterfaceName = computed(() => {
  if (!formData.value.interface_id) return ''
  const iface = interfaces.value.find(i => String(i.id) === formData.value.interface_id)
  return iface?.interface_name || ''
})

const selectedUserLabel = computed(() => {
  if (!formData.value.user_id) return ''
  const user = props.users.find(u => u.id === formData.value.user_id)
  return user ? (user.display_name || user.email) : ''
})

const availableTemplates = computed(() => {
  if (!formData.value.interface_id) return templates.value
  return templates.value.filter(t => !t.interface_id || String(t.interface_id) === formData.value.interface_id)
})

const isOverlayClientInterface = computed(() => {
  if (!formData.value.interface_id) return false
  const iface = interfaces.value.find(i => String(i.id) === formData.value.interface_id)
  return iface?.interface_role === 'overlay_clients'
})

const selectedInterfaceNetwork = computed(() => {
  if (!formData.value.interface_id) return ''
  const iface = interfaces.value.find(i => String(i.id) === formData.value.interface_id)
  return iface?.server_network || ''
})

const selectedInterfaceHasIPv6 = computed(() => {
  if (!formData.value.interface_id) return false
  const iface = interfaces.value.find(i => String(i.id) === formData.value.interface_id)
  return Boolean(iface?.server_network_ipv6)
})

const isFormValid = computed(() => {
  if (!formData.value.interface_id) return false
  if (!formData.value.client_name || formData.value.client_name.length < 3) return false
  if (!formData.value.static_ip) return false
  return true
})

// Watch for interface changes to suggest next available IP
watch(() => formData.value.interface_id, async (newInterfaceId) => {
  if (newInterfaceId) {
    await suggestNextAvailableIP(newInterfaceId)
  }
})

// Reset form when modal opens
watch(() => props.open, async (isOpen) => {
  if (isOpen) {
    isTemplateFirstMode.value = props.templateFirstMode || false
    resetForm()
    await loadData()
  }
})

onMounted(async () => {
  if (props.open) {
    isTemplateFirstMode.value = props.templateFirstMode || false
    resetForm()
    await loadData()
  }
})

// Methods
const resetForm = () => {
  formData.value = {
    client_name: '',
    client_type: 'laptop',
    interface_id: '',
    user_id: '',
    static_ip: '',
    static_ip_ipv6: '',
    persistent_tunnel: true,
    server_networks: '',
    peer_networks: '',
    bypass_networks: '',
    excluded_networks: '',
    expires_in_hours: 0,
  }
  formError.value = ''
  selectedTemplate.value = null
  suggestedIP.value = ''
  suggestedIPv6.value = ''
}

// Exit template-first mode after template is applied
const applyTemplateAndExitFirstMode = (template: ClientTemplate) => {
  applyTemplate(template)
  isTemplateFirstMode.value = false
}

const selectInterface = (iface: OpenVPNInterface) => {
  formData.value.interface_id = String(iface.id)
}

const loadData = async () => {
  try {
    const [ifacesResponse, templatesResponse] = await Promise.all([
      getOpenVPNInterfaces(),
      listClientTemplates()
    ])
    // API returns { interfaces: [...] } for interfaces - filter for server type
    if (ifacesResponse && ifacesResponse.interfaces) {
      interfaces.value = ifacesResponse.interfaces.filter((i: OpenVPNInterface) => i.interface_type === 'server')
    } else {
      interfaces.value = []
    }

    // API returns { data: [...] } for templates
    templates.value = templatesResponse?.data || []
  } catch (error) {
    console.error('Failed to load data:', error)
  }
}

const applyTemplate = (template: ClientTemplate) => {
  selectedTemplate.value = template
  if (template.client_type) formData.value.client_type = template.client_type
  if (template.interface_id) formData.value.interface_id = String(template.interface_id)
  if (template.push_routes?.length) formData.value.server_networks = template.push_routes.join(', ')
  if (template.iroute?.length) formData.value.peer_networks = template.iroute.join(', ')
  if (template.bypass_networks?.length) formData.value.bypass_networks = template.bypass_networks.join(', ')
}

const clearTemplate = () => {
  selectedTemplate.value = null
}

const suggestNextAvailableIP = async (interfaceId: string) => {
  try {
    const iface = interfaces.value.find(i => String(i.id) === interfaceId)
    if (!iface?.server_network || typeof iface.server_network !== 'string') return

    // Parse the network CIDR (e.g., 10.8.0.0/24)
    const networkMatch = iface.server_network.match(/^(\d+\.\d+\.\d+)\.(\d+)\/(\d+)$/)
    if (!networkMatch) return

    const networkPrefix = networkMatch[1]
    const usedIPs = new Set<number>()
    usedIPs.add(1) // .1 is typically the server

    // Fetch existing OpenVPN clients to find used IPs.
    // Field-name precedence (in this order, FIRST non-empty wins):
    //   assigned_ip   — what convertOpenVPNClientToResponse emits for
    //                   the configured static IP on the row (the
    //                   field that actually appears in this endpoint's
    //                   response shape; lives in OpenVPNClientResponse.AssignedIP)
    //   virtual_address — the runtime push (only set while the client
    //                   is connected; falls back to the configured IP otherwise)
    //   static_ip     — historical alias from older response shapes;
    //                   kept as last-resort fallback so any cached
    //                   payload from a third-party caller still works
    //
    // Pre-fix this list was `client.static_ip || client.virtual_address`
    // — `static_ip` is NOT what the gateway returns, so every client's
    // IP came back empty, the usedIPs set stayed at just `.1` (server),
    // and the next-free loop suggested `.2` every time, then the create
    // endpoint returned 409 Conflict if `.2` was already allocated.
    // User-reported in Issue #7 as the residual bug after v0.8.1.161
    // added the GET endpoint.
    try {
      const clients = await apiRequest(`/api/v1/openvpn/interfaces/${interfaceId}/clients`)
      if (clients) {
        const clientList = Array.isArray(clients) ? clients : (clients?.clients || [])
        clientList.forEach((client: any) => {
          const ip = client.assigned_ip || client.virtual_address || client.static_ip || ''
          const m = ip.match(new RegExp(`^${networkPrefix.replace(/\./g, '\\.')}\\.(\\d+)`))
          if (m) usedIPs.add(parseInt(m[1]))
        })
      }
    } catch (e) {
      // Fallback: just suggest .2 if API fails
    }

    // Find next available IP (start from .2)
    let chosenLastOctet = 0
    for (let i = 2; i <= 254; i++) {
      if (!usedIPs.has(i)) {
        suggestedIP.value = `${networkPrefix}.${i}`
        formData.value.static_ip = suggestedIP.value
        chosenLastOctet = i
        break
      }
    }

    // IPv6 next-free, derived from the same last-octet so v4 and v6 line up
    // 1:1 (matches what the gateway derives in buildOpenVPNCCDIPv6Fields and
    // the new server-side auto-derive in HandleCreateOpenVPNClient). Only
    // fires when the parent interface has server_network_ipv6 configured.
    suggestedIPv6.value = ''
    if (chosenLastOctet > 0 && iface.server_network_ipv6) {
      const v6Cidr = iface.server_network_ipv6
      // Strip "/<prefix>" suffix and split on "::" to get the network base.
      const [v6Addr] = v6Cidr.split('/')
      const colonIdx = v6Addr.indexOf('::')
      if (colonIdx >= 0) {
        // Build "<prefix>::<lastOctet-as-hex>" by reusing the IPv4 last
        // octet; this matches the deterministic mapping the backend uses.
        const v6Prefix = v6Addr.substring(0, colonIdx)
        const candidate = `${v6Prefix}::${chosenLastOctet.toString(16)}`
        suggestedIPv6.value = candidate
        formData.value.static_ip_ipv6 = candidate
      }
    }
  } catch (error) {
    console.error('Failed to suggest IP:', error)
  }
}

const applyCalculatorRoutes = (routes: string) => {
  formData.value.server_networks = routes
  showCalculator.value = false
}

const applyCalculatorExcluded = (excluded: string) => {
  formData.value.excluded_networks = excluded
}

const saveClient = async () => {
  if (!isFormValid.value) return

  saving.value = true
  formError.value = ''

  try {
    const payload: Record<string, any> = {
      client_name: formData.value.client_name,
      client_type: formData.value.client_type,
      user_id: formData.value.user_id || undefined,
      expires_at: formData.value.expires_in_hours > 0
        ? new Date(Date.now() + formData.value.expires_in_hours * 3600000).toISOString()
        : undefined,
      static_ip: formData.value.static_ip || undefined,
      static_ip_ipv6: formData.value.static_ip_ipv6 || undefined,
      persistent_tunnel: formData.value.persistent_tunnel
    }

    // Add push_routes (server_networks) if provided
    if (formData.value.server_networks) {
      payload.push_routes = formData.value.server_networks
        .split(',')
        .map(n => n.trim())
        .filter(n => n)
    }

    // Add iroutes (peer_networks) if provided
    if (formData.value.peer_networks) {
      payload.iroutes = formData.value.peer_networks
        .split(',')
        .map(n => n.trim())
        .filter(n => n)
    }

    // Add excluded_networks if provided
    if (formData.value.excluded_networks) {
      payload.excluded_networks = formData.value.excluded_networks
        .split(',')
        .map((n: string) => n.trim())
        .filter((n: string) => n)
    }

    await createOpenVPNClient(formData.value.interface_id, payload)

    // Handle bypass networks for overlay_clients
    if (isOverlayClientInterface.value && formData.value.bypass_networks) {
      // Bypass networks would be handled via separate API if needed
    }

    emit('created')
  } catch (error: any) {
    console.error('Save client failed:', error)
    formError.value = error.message || 'Failed to create client'
  } finally {
    saving.value = false
  }
}
</script>

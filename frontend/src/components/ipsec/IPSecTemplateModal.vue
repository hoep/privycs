<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="handleClose">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-overlay backdrop-blur-sm" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-3xl transform overflow-hidden rounded-xl bg-surface shadow-2xl transition-all max-h-[90vh] flex flex-col">
              <!-- Header -->
              <div class="px-6 py-4 border-b border-border flex-shrink-0">
                <div class="flex items-center justify-between">
                  <div class="flex items-center gap-3">
                    <div class="w-10 h-10 rounded-full bg-[#2563eb]/10 flex items-center justify-center">
                      <svg class="h-6 w-6" viewBox="0 0 80 50" fill="#2563eb">
                        <path fill-rule="evenodd" d="M79.54,8.91c-1.1-.81-2.12-.6-3.65-.16-.36,.08-.72,.16-1.08,.24-.74-.16-1.66-.69-2.25-1.08-1.27-.86-.51-1.24-.24-2.33,.15-.61,.06-1.38-.08-1.93-.04-.2-.08-.4-.12-.6-.29-.47-1.87-1.25-2.45-1.52-1.23-.58-2.54-1.06-4.09-1.36-3.82-.74-8.23,1.19-9.35,3.45-.35,.7-.64,1.76-.48,2.73,.74,4.55,3.54,4.87,5.78,7.66,2.15,2.68,4.61,5.4,5.86,8.95,2.3,6.53-2.01,12.33-5.82,15.05-1.98,1.41-4.36,2.8-7.26,3.25,.24,.82,.48,1.63,.72,2.45,.58,1.81,.38,3.89,.32,5.82,1.87-.12,3.72-.79,5.26-1.32,8.22-2.86,12.22-8.15,15.01-16.29,1.54-4.49,.79-10.31-1.12-13.84-.72-1.33-1.67-2.43-2.57-3.57-.71-.9-2.2-2.58-3.25-3.05-.07-.08-.13-.16-.2-.24,1.42,.05,2.84,.11,4.25,.16,1.89,.29,4.02-.19,5.38-.52,1.07-.26,1.56-.25,2.09-1-.04-.53-.32-.68-.64-.92Zm-19.98,15.13c-.98-4.36-4.77-6.5-7.83-8.83-.97-.74-1.68-2.07-2.33-3.13-.77-1.27-1.91-3.78-1.52-5.98,.19-1.08,.49-2.11,.68-3.05-4.1-.23-8.77-.95-12.6-.24-8.21,1.52-13.17,6.51-16.73,12.52-1.06,1.79-2.35,3.44-3.29,5.22-.91,1.72-1.41,3.71-2.13,5.5-1.95,4.87-3.9,9.65-8.19,12.4C4.03,39.46,2.35,40.84,0,40.85v9.11c5.58,.01,11.16,.03,16.73,.04-.03-.67-.05-1.34-.08-2.01,0-3.08,.5-5.5,1.52-7.62,2.44-5.06,4.85-7.49,9.51-10.31,.92-.56,1.96-.66,3.01-1.12,1.87-.83,5.35-1.18,7.91-.68,4.06,.79,7.2,2.33,9.79,4.57,.87,.75,1.57,1.72,2.45,2.45v.08c.01-.08,.03-.16,.04-.24,1.21,.55,3.34-.89,4.05-1.36,2.72-1.81,5.62-5.21,4.61-9.71Z"/>
                      </svg>
                    </div>
                    <div>
                      <DialogTitle class="text-lg font-medium text-text">
                        {{ isEditMode ? 'Edit IPSec Template' : 'Create IPSec Template' }}
                      </DialogTitle>
                      <p class="text-sm text-text-secondary">Reusable configuration for IPSec connections</p>
                    </div>
                  </div>
                  <button @click="handleClose" class="text-text-secondary hover:text-text">
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <!-- Scrollable Content -->
              <div class="overflow-y-auto flex-1 p-6">
                <form @submit.prevent="submitForm" class="space-y-6">
                  <!-- Section 1: Interface & Basic Info -->
                  <div class="space-y-4">
                    <h3 class="text-sm font-semibold text-text uppercase tracking-wider flex items-center gap-2">
                      <DocumentTextIcon class="h-4 w-4 text-info-500" />
                      Interface & Basic Information
                    </h3>

                    <!-- Interface Selection -->
                    <div>
                      <Listbox v-model="selectedInterface" @update:model-value="onInterfaceSelected">
                        <ListboxLabel class="block text-sm font-medium text-text">
                          IPSec Interface <span class="text-error-500">*</span>
                        </ListboxLabel>
                        <div class="relative mt-1">
                          <ListboxButton class="relative w-full cursor-default rounded-md bg-background py-2.5 pl-3 pr-10 text-left text-text shadow-sm ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-500 sm:text-sm">
                            <span v-if="selectedInterface" class="flex items-center">
                              <span class="block truncate">{{ selectedInterface.interface_name }}</span>
                              <span class="ml-2 text-text-tertiary text-xs">({{ selectedInterface.agent_id }})</span>
                            </span>
                            <span v-else class="text-text-tertiary">Select an interface...</span>
                            <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                              <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                            </span>
                          </ListboxButton>
                          <transition leave-active-class="transition ease-in duration-100" leave-from-class="opacity-100" leave-to-class="opacity-0">
                            <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                              <div v-if="loadingInterfaces" class="px-4 py-2 text-sm text-text-secondary">
                                <ArrowPathIcon class="h-4 w-4 animate-spin inline mr-2" />
                                Loading interfaces...
                              </div>
                              <div v-else-if="interfaces.length === 0" class="px-4 py-2 text-sm text-text-secondary">
                                No IPSec interfaces available
                              </div>
                              <ListboxOption v-for="iface in interfaces" :key="iface.id" :value="iface" v-slot="{ active, selected }">
                                <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-10 pr-4']">
                                  <div class="flex items-center justify-between">
                                    <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">{{ iface.interface_name }}</span>
                                    <span :class="[active ? 'text-primary-100' : 'text-text-tertiary', 'text-xs ml-2']">
                                      {{ iface.agent_id }}
                                    </span>
                                  </div>
                                  <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 left-0 flex items-center pl-3']">
                                    <CheckIcon class="h-5 w-5" />
                                  </span>
                                </li>
                              </ListboxOption>
                            </ListboxOptions>
                          </transition>
                        </div>
                      </Listbox>
                      <p class="mt-1 text-xs text-text-tertiary">Connections from this template will be added to this interface</p>
                    </div>

                    <!-- Inherited Settings Info -->
                    <div v-if="selectedInterface" class="rounded-lg bg-info-50 dark:bg-info-900/20 p-3 border border-info-200 dark:border-info-800">
                      <p class="text-xs font-medium text-info-800 dark:text-info-300 mb-2">Settings inherited from interface (can be overridden below):</p>
                      <div class="grid grid-cols-3 gap-2 text-xs text-info-700 dark:text-info-400">
                        <div>Auth: <span class="font-medium">{{ getAuthLabel(selectedInterface.auth_method) }}</span></div>
                        <div>IKE: <span class="font-medium">v{{ getIkeVersion(selectedInterface.interface_mode) }}</span></div>
                        <div>DPD: <span class="font-medium">{{ selectedInterface.dpd_delay || 30 }}s</span></div>
                      </div>
                    </div>

                    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                      <!-- Template Name -->
                      <div>
                        <label class="block text-sm font-medium text-text">
                          Template Name <span class="text-error-500">*</span>
                        </label>
                        <input
                          v-model="formData.template_name"
                          type="text"
                          required
                          maxlength="100"
                          placeholder="My IPSec Template"
                          class="mt-1 block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                        />
                      </div>

                      <!-- Template Type -->
                      <div>
                        <Listbox v-model="formData.template_type">
                          <ListboxLabel class="block text-sm font-medium text-text">Template Type</ListboxLabel>
                          <div class="relative mt-1">
                            <ListboxButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text shadow-sm ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-500 sm:text-sm">
                              <span class="block truncate">{{ selectedTemplateType?.label || 'Select type...' }}</span>
                              <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                                <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                              </span>
                            </ListboxButton>
                            <transition leave-active-class="transition ease-in duration-100" leave-from-class="opacity-100" leave-to-class="opacity-0">
                              <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                                <ListboxOption v-for="type in templateTypes" :key="type.value" :value="type.value" v-slot="{ active, selected }">
                                  <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-10 pr-4']">
                                    <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">{{ type.label }}</span>
                                    <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 left-0 flex items-center pl-3']">
                                      <CheckIcon class="h-5 w-5" />
                                    </span>
                                  </li>
                                </ListboxOption>
                              </ListboxOptions>
                            </transition>
                          </div>
                        </Listbox>
                        <p class="mt-1 text-xs text-text-tertiary">{{ currentTypeDescription }}</p>
                      </div>
                    </div>

                    <!-- Description -->
                    <div>
                      <label class="block text-sm font-medium text-text">Description</label>
                      <textarea
                        v-model="formData.description"
                        rows="2"
                        placeholder="Describe the use case for this template..."
                        class="mt-1 block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                      ></textarea>
                    </div>
                  </div>

                  <!-- Section 2: Traffic Selectors -->
                  <div class="space-y-4">
                    <h3 class="text-sm font-semibold text-text uppercase tracking-wider flex items-center gap-2">
                      <GlobeAltIcon class="h-4 w-4 text-success-500" />
                      Traffic Selectors
                    </h3>

                    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                      <!-- Local Traffic Selectors -->
                      <div>
                        <label class="block text-sm font-medium text-text" title="IPSec traffic selectors define which network traffic enters the tunnel. Format: CIDR notation (e.g., 10.0.0.0/8).">Traffic Selectors (Local)</label>
                        <input
                          v-model="localTsInput"
                          type="text"
                          placeholder="10.0.0.0/24, 192.168.1.0/24"
                          class="mt-1 block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                        />
                        <p class="mt-1 text-xs text-text-tertiary">Networks behind local endpoint (CIDR)</p>
                      </div>

                      <!-- Remote Traffic Selectors -->
                      <div>
                        <label class="block text-sm font-medium text-text" title="IPSec traffic selectors define which network traffic enters the tunnel. Format: CIDR notation (e.g., 10.0.0.0/8).">Traffic Selectors (Remote)</label>
                        <input
                          v-model="remoteTsInput"
                          type="text"
                          placeholder="10.1.0.0/24, 172.16.0.0/16"
                          class="mt-1 block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                        />
                        <p class="mt-1 text-xs text-text-tertiary">Networks behind remote endpoint (CIDR)</p>
                      </div>
                    </div>

                    <!-- Bypass Networks (only for overlay_clients interfaces) -->
                    <div v-if="isOverlayClientInterface" class="p-4 rounded-lg border border-warning-200 dark:border-warning-700 bg-primary-50 dark:bg-primary-900/20">
                      <BypassNetworkSelector v-model="formData.bypass_networks" />
                    </div>

                    <!-- Server Networks (push_routes) -->
                    <div v-if="isOverlayClientInterface">
                      <label class="block text-sm font-medium text-text" title="Routes pushed to the client. Traffic for these networks goes through the VPN tunnel. Format: one route per line (CIDR or 'route network netmask').">Push Routes</label>
                      <textarea
                        v-model="formData.push_routes"
                        rows="2"
                        placeholder="10.10.10.0/24, 10.10.20.0/24"
                        class="mt-1 block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500 font-mono"
                      ></textarea>
                      <p class="mt-1 text-xs text-text-tertiary">CIDR networks reachable through VPN server (comma-separated). Routes only these networks through the tunnel.</p>
                    </div>

                    <!-- Peer Networks -->
                    <div>
                      <label class="block text-sm font-medium text-text" title="Networks that exist behind this client (e.g., a branch office LAN). The server routes traffic for these networks through this client's tunnel.">Networks Behind Peer</label>
                      <textarea
                        v-model="formData.peer_networks"
                        rows="2"
                        placeholder="192.168.1.0/24, 172.16.0.0/16"
                        class="mt-1 block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500 font-mono"
                      ></textarea>
                      <p class="mt-1 text-xs text-text-tertiary">CIDR networks reachable behind this peer (comma-separated). Used for site-to-site routing.</p>
                    </div>

                    <!-- Full Tunnel Toggle -->
                    <SwitchGroup>
                      <div class="flex items-center">
                        <Switch
                          v-model="fullTunnel"
                          :class="[
                            fullTunnel ? 'bg-primary-600' : 'bg-surface-hover dark:bg-surface-hover',
                            'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2'
                          ]"
                        >
                          <span
                            :class="[
                              fullTunnel ? 'translate-x-5' : 'translate-x-0',
                              'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                            ]"
                          />
                        </Switch>
                        <SwitchLabel class="ml-3 text-sm text-text cursor-pointer">
                          Full Tunnel (route all traffic: 0.0.0.0/0)
                        </SwitchLabel>
                      </div>
                    </SwitchGroup>
                  </div>

                  <!-- Section 3: Authentication -->
                  <div class="space-y-4">
                    <h3 class="text-sm font-semibold text-text uppercase tracking-wider flex items-center gap-2">
                      <KeyIcon class="h-4 w-4 text-warning-500" />
                      Authentication
                    </h3>

                    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                      <!-- Auth Method -->
                      <div>
                        <Listbox v-model="formData.auth_method">
                          <ListboxLabel class="block text-sm font-medium text-text">Authentication Method</ListboxLabel>
                          <div class="relative mt-1">
                            <ListboxButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text shadow-sm ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-500 sm:text-sm">
                              <span class="block truncate">{{ selectedAuthMethod?.label || 'Select method...' }}</span>
                              <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                                <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                              </span>
                            </ListboxButton>
                            <transition leave-active-class="transition ease-in duration-100" leave-from-class="opacity-100" leave-to-class="opacity-0">
                              <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                                <ListboxOption v-for="method in authMethods" :key="method.value" :value="method.value" v-slot="{ active, selected }">
                                  <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-10 pr-4']">
                                    <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">{{ method.label }}</span>
                                    <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 left-0 flex items-center pl-3']">
                                      <CheckIcon class="h-5 w-5" />
                                    </span>
                                  </li>
                                </ListboxOption>
                              </ListboxOptions>
                            </transition>
                          </div>
                        </Listbox>
                        <p class="mt-1 text-xs text-text-tertiary">{{ currentAuthDescription }}</p>
                      </div>

                      <!-- IKE Version -->
                      <div>
                        <RadioGroup v-model="formData.ike_version">
                          <RadioGroupLabel class="block text-sm font-medium text-text">IKE Version</RadioGroupLabel>
                          <div class="mt-2 flex gap-3">
                            <RadioGroupOption :value="2" v-slot="{ checked }">
                              <div
                                :class="[
                                  checked ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20' : 'border-border',
                                  'relative flex cursor-pointer rounded-lg border px-4 py-2.5 focus:outline-none'
                                ]"
                              >
                                <div class="flex items-center">
                                  <span
                                    :class="[
                                      checked ? 'bg-primary-600 border-transparent' : 'bg-white dark:bg-surface-tertiary border-border',
                                      'h-4 w-4 rounded-full border flex items-center justify-center'
                                    ]"
                                  >
                                    <span v-if="checked" class="h-1.5 w-1.5 rounded-full bg-white" />
                                  </span>
                                  <RadioGroupLabel as="span" class="ml-2.5 text-sm font-medium text-text">
                                    IKEv2 <span class="text-success-600 dark:text-success-400">(Recommended)</span>
                                  </RadioGroupLabel>
                                </div>
                              </div>
                            </RadioGroupOption>
                            <RadioGroupOption :value="1" v-slot="{ checked }">
                              <div
                                :class="[
                                  checked ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20' : 'border-border',
                                  'relative flex cursor-pointer rounded-lg border px-4 py-2.5 focus:outline-none'
                                ]"
                              >
                                <div class="flex items-center">
                                  <span
                                    :class="[
                                      checked ? 'bg-primary-600 border-transparent' : 'bg-white dark:bg-surface-tertiary border-border',
                                      'h-4 w-4 rounded-full border flex items-center justify-center'
                                    ]"
                                  >
                                    <span v-if="checked" class="h-1.5 w-1.5 rounded-full bg-white" />
                                  </span>
                                  <RadioGroupLabel as="span" class="ml-2.5 text-sm font-medium text-text">
                                    IKEv1 <span class="text-text-tertiary">(Legacy)</span>
                                  </RadioGroupLabel>
                                </div>
                              </div>
                            </RadioGroupOption>
                          </div>
                        </RadioGroup>
                      </div>
                    </div>
                  </div>

                  <!-- Section 4: Encryption Proposals -->
                  <div class="space-y-4">
                    <h3 class="text-sm font-semibold text-text uppercase tracking-wider flex items-center gap-2">
                      <ShieldCheckIcon class="h-4 w-4 text-primary-500" />
                      Encryption Settings
                    </h3>

                    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                      <!-- IKE Proposals -->
                      <div>
                        <label class="block text-sm font-medium text-text">IKE Proposals (Phase 1)</label>
                        <select
                          v-model="formData.ike_proposals"
                          multiple
                          class="mt-1 block w-full rounded-md px-3 py-2 text-text shadow-sm focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500 h-24"
                        >
                          <option v-for="prop in ikeProposals" :key="prop" :value="prop">{{ prop }}</option>
                        </select>
                        <p class="mt-1 text-xs text-text-tertiary">Ctrl+Click to select multiple</p>
                      </div>

                      <!-- ESP Proposals -->
                      <div>
                        <label class="block text-sm font-medium text-text">ESP Proposals (Phase 2)</label>
                        <select
                          v-model="formData.esp_proposals"
                          multiple
                          class="mt-1 block w-full rounded-md px-3 py-2 text-text shadow-sm focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500 h-24"
                        >
                          <option v-for="prop in espProposals" :key="prop" :value="prop">{{ prop }}</option>
                        </select>
                        <p class="mt-1 text-xs text-text-tertiary">Ctrl+Click to select multiple</p>
                      </div>
                    </div>

                    <!-- Lifetimes -->
                    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                      <div>
                        <label class="block text-sm font-medium text-text">IKE Lifetime</label>
                        <input
                          v-model="formData.ike_lifetime"
                          type="text"
                          placeholder="4h"
                          class="mt-1 block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                        />
                        <p class="mt-1 text-xs text-text-tertiary">IKE SA lifetime (e.g., 4h, 8h, 1d)</p>
                      </div>

                      <div>
                        <label class="block text-sm font-medium text-text">Child SA Lifetime</label>
                        <input
                          v-model="formData.child_lifetime"
                          type="text"
                          placeholder="1h"
                          class="mt-1 block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                        />
                        <p class="mt-1 text-xs text-text-tertiary">ESP SA lifetime (e.g., 1h, 2h)</p>
                      </div>
                    </div>
                  </div>

                  <!-- Section 5: DPD & Behavior -->
                  <div class="space-y-4">
                    <h3 class="text-sm font-semibold text-text uppercase tracking-wider flex items-center gap-2">
                      <Cog6ToothIcon class="h-4 w-4 text-text-secondary" />
                      Connection Behavior
                    </h3>

                    <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
                      <!-- DPD Delay -->
                      <div>
                        <label class="block text-sm font-medium text-text">DPD Delay</label>
                        <input
                          v-model="formData.dpd_delay"
                          type="text"
                          placeholder="30s"
                          class="mt-1 block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                        />
                      </div>

                      <!-- DPD Timeout -->
                      <div>
                        <label class="block text-sm font-medium text-text">DPD Timeout</label>
                        <input
                          v-model="formData.dpd_timeout"
                          type="text"
                          placeholder="120s"
                          class="mt-1 block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                        />
                      </div>

                      <!-- DPD Action -->
                      <div>
                        <Listbox v-model="formData.dpd_action">
                          <ListboxLabel class="block text-sm font-medium text-text">DPD Action</ListboxLabel>
                          <div class="relative mt-1">
                            <ListboxButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text shadow-sm ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-500 sm:text-sm">
                              <span class="block truncate">{{ selectedDpdAction?.label || 'Select...' }}</span>
                              <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                                <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                              </span>
                            </ListboxButton>
                            <transition leave-active-class="transition ease-in duration-100" leave-from-class="opacity-100" leave-to-class="opacity-0">
                              <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                                <ListboxOption v-for="action in dpdActions" :key="action.value" :value="action.value" v-slot="{ active, selected }">
                                  <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-10 pr-4']">
                                    <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">{{ action.label }}</span>
                                    <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 left-0 flex items-center pl-3']">
                                      <CheckIcon class="h-5 w-5" />
                                    </span>
                                  </li>
                                </ListboxOption>
                              </ListboxOptions>
                            </transition>
                          </div>
                        </Listbox>
                      </div>
                    </div>

                    <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
                      <!-- Start Action -->
                      <div>
                        <Listbox v-model="formData.start_action">
                          <ListboxLabel class="block text-sm font-medium text-text">Start Action</ListboxLabel>
                          <div class="relative mt-1">
                            <ListboxButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text shadow-sm ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-500 sm:text-sm">
                              <span class="block truncate">{{ startActionLabels[formData.start_action] }}</span>
                              <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                                <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                              </span>
                            </ListboxButton>
                            <transition leave-active-class="transition ease-in duration-100" leave-from-class="opacity-100" leave-to-class="opacity-0">
                              <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                                <ListboxOption v-for="opt in startActionOptions" :key="opt.value" :value="opt.value" v-slot="{ active, selected }">
                                  <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-10 pr-4']">
                                    <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">{{ opt.label }}</span>
                                    <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 left-0 flex items-center pl-3']">
                                      <CheckIcon class="h-5 w-5" />
                                    </span>
                                  </li>
                                </ListboxOption>
                              </ListboxOptions>
                            </transition>
                          </div>
                        </Listbox>
                      </div>

                      <!-- Close Action -->
                      <div>
                        <Listbox v-model="formData.close_action">
                          <ListboxLabel class="block text-sm font-medium text-text">Close Action</ListboxLabel>
                          <div class="relative mt-1">
                            <ListboxButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text shadow-sm ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-500 sm:text-sm">
                              <span class="block truncate">{{ closeActionLabels[formData.close_action] }}</span>
                              <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                                <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                              </span>
                            </ListboxButton>
                            <transition leave-active-class="transition ease-in duration-100" leave-from-class="opacity-100" leave-to-class="opacity-0">
                              <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                                <ListboxOption v-for="opt in closeActionOptions" :key="opt.value" :value="opt.value" v-slot="{ active, selected }">
                                  <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-10 pr-4']">
                                    <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">{{ opt.label }}</span>
                                    <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 left-0 flex items-center pl-3']">
                                      <CheckIcon class="h-5 w-5" />
                                    </span>
                                  </li>
                                </ListboxOption>
                              </ListboxOptions>
                            </transition>
                          </div>
                        </Listbox>
                      </div>

                      <!-- Mode -->
                      <div>
                        <Listbox v-model="formData.mode">
                          <ListboxLabel class="block text-sm font-medium text-text">Mode</ListboxLabel>
                          <div class="relative mt-1">
                            <ListboxButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text shadow-sm ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-500 sm:text-sm">
                              <span class="block truncate">{{ modeLabels[formData.mode] }}</span>
                              <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                                <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                              </span>
                            </ListboxButton>
                            <transition leave-active-class="transition ease-in duration-100" leave-from-class="opacity-100" leave-to-class="opacity-0">
                              <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                                <ListboxOption v-for="opt in modeOptions" :key="opt.value" :value="opt.value" v-slot="{ active, selected }">
                                  <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-10 pr-4']">
                                    <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">{{ opt.label }}</span>
                                    <span v-if="selected" :class="[active ? 'text-white' : 'text-primary-600', 'absolute inset-y-0 left-0 flex items-center pl-3']">
                                      <CheckIcon class="h-5 w-5" />
                                    </span>
                                  </li>
                                </ListboxOption>
                              </ListboxOptions>
                            </transition>
                          </div>
                        </Listbox>
                      </div>
                    </div>
                  </div>

                  <!-- Error Message -->
                  <div v-if="errorMessage" class="rounded-md bg-error-50 dark:bg-error-900/20 p-4">
                    <div class="flex">
                      <ExclamationCircleIcon class="h-5 w-5 text-error-400" />
                      <div class="ml-3">
                        <p class="text-sm text-error-700 dark:text-error-400">{{ errorMessage }}</p>
                      </div>
                    </div>
                  </div>
                </form>
              </div>

              <!-- Footer Actions -->
              <div class="px-6 py-4 border-t border-border bg-surface-secondary flex-shrink-0">
                <div class="flex justify-end space-x-3">
                  <button
                    type="button"
                    @click="handleClose"
                    class="px-4 py-2 text-sm font-medium text-text hover:bg-surface-tertiary rounded-md transition-colors"
                  >
                    Cancel
                  </button>
                  <button
                    @click="submitForm"
                    :disabled="isSubmitting || !isFormValid"
                    class="inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 rounded-md disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                  >
                    <ArrowPathIcon v-if="isSubmitting" class="h-4 w-4 mr-2 animate-spin" />
                    {{ isSubmitting ? 'Saving...' : (isEditMode ? 'Update Template' : 'Create Template') }}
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
import { ref, reactive, computed, watch, onMounted } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild,
  Listbox,
  ListboxButton,
  ListboxOptions,
  ListboxOption,
  ListboxLabel,
  RadioGroup,
  RadioGroupOption,
  RadioGroupLabel,
  Switch,
  SwitchGroup,
  SwitchLabel
} from '@headlessui/vue'
import {
  XMarkIcon,
  ArrowPathIcon,
  ExclamationCircleIcon,
  DocumentTextIcon,
  GlobeAltIcon,
  KeyIcon,
  ShieldCheckIcon,
  Cog6ToothIcon,
  ChevronUpDownIcon,
  CheckIcon
} from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import {
  createIPSecTemplate,
  updateIPSecTemplate,
  TEMPLATE_TYPES,
  AUTH_METHODS,
  DPD_ACTIONS,
  IKE_PROPOSALS,
  ESP_PROPOSALS,
  DEFAULT_TEMPLATE
} from '@/services/ipsecTemplatesApi'
import { listIPSecInterfaces } from '@/services/ipsecApi'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  template: {
    type: Object,
    default: null
  }
})

const emit = defineEmits(['close', 'saved'])

const { showToast } = useToast()

// State
const isSubmitting = ref(false)
const errorMessage = ref('')
const localTsInput = ref('')
const remoteTsInput = ref('')
const fullTunnel = ref(false)
const interfaces = ref([])
const loadingInterfaces = ref(false)
const selectedInterface = ref(null)

// Form data
const formData = reactive({ ...DEFAULT_TEMPLATE, bypass_networks: '', push_routes: '', peer_networks: '' })

// Constants
const templateTypes = TEMPLATE_TYPES
const authMethods = AUTH_METHODS
const dpdActions = DPD_ACTIONS
const ikeProposals = IKE_PROPOSALS
const espProposals = ESP_PROPOSALS

// Options for Listbox components
const startActionOptions = [
  { value: 'none', label: 'None (Manual)' },
  { value: 'trap', label: 'Trap (On-Demand)' },
  { value: 'start', label: 'Start (Immediate)' }
]

const closeActionOptions = [
  { value: 'none', label: 'None (Stay Down)' },
  { value: 'trap', label: 'Trap (On-Demand)' },
  { value: 'restart', label: 'Restart (Auto-Reconnect)' }
]

const modeOptions = [
  { value: 'tunnel', label: 'Tunnel (Network-to-Network)' },
  { value: 'transport', label: 'Transport (Host-to-Host)' }
]

// Label maps for display
const startActionLabels = {
  'none': 'None (Manual)',
  'trap': 'Trap (On-Demand)',
  'start': 'Start (Immediate)'
}

const closeActionLabels = {
  'none': 'None (Stay Down)',
  'trap': 'Trap (On-Demand)',
  'restart': 'Restart (Auto-Reconnect)'
}

const modeLabels = {
  'tunnel': 'Tunnel (Network-to-Network)',
  'transport': 'Transport (Host-to-Host)'
}

// Computed
const isEditMode = computed(() => props.template !== null)

const selectedTemplateType = computed(() => {
  return templateTypes.find(t => t.value === formData.template_type)
})

const selectedAuthMethod = computed(() => {
  return authMethods.find(m => m.value === formData.auth_method)
})

const selectedDpdAction = computed(() => {
  return dpdActions.find(a => a.value === formData.dpd_action)
})

const currentTypeDescription = computed(() => {
  return selectedTemplateType.value?.description || ''
})

const currentAuthDescription = computed(() => {
  return selectedAuthMethod.value?.description || ''
})

const isFormValid = computed(() => {
  return formData.template_name?.trim() && selectedInterface.value !== null
})

const isOverlayClientInterface = computed(() => {
  if (!selectedInterface.value) return false
  return selectedInterface.value.interface_role === 'overlay_clients'
})

// Helper methods for interface info display
const getAuthLabel = (authMethod) => {
  const method = authMethods.find(m => m.value === authMethod)
  return method?.label || authMethod || 'PSK'
}

const getIkeVersion = (interfaceMode) => {
  // Parse IKE version from interface mode (e.g., 'ikev2' -> '2')
  if (!interfaceMode) return '2'
  if (interfaceMode.toLowerCase().includes('ikev1')) return '1'
  return '2'
}

// Fetch available IPSec interfaces
const fetchInterfaces = async () => {
  loadingInterfaces.value = true
  try {
    const data = await listIPSecInterfaces()
    interfaces.value = data.interfaces || data || []
  } catch (err) {
    console.error('Failed to fetch IPSec interfaces:', err)
    interfaces.value = []
  } finally {
    loadingInterfaces.value = false
  }
}

// Handle interface selection - pre-fill settings from interface
const onInterfaceSelected = (iface) => {
  if (!iface) {
    selectedInterface.value = null
    formData.interface_id = null
    return
  }

  selectedInterface.value = iface
  formData.interface_id = iface.id

  // Auto-suggest template name if empty
  if (!formData.template_name) {
    formData.template_name = `${iface.interface_name} Template`
  }

  // Determine tunnel mode from interface traffic selectors
  const localTs = iface.local_ts || []
  const remoteTs = iface.remote_ts || []
  const isFullTunnelMode = (
    localTs.includes('0.0.0.0/0') ||
    remoteTs.includes('0.0.0.0/0') ||
    localTs.length === 0 // Default to full tunnel if not specified
  )

  if (isFullTunnelMode) {
    fullTunnel.value = true
    localTsInput.value = ''
    remoteTsInput.value = ''
  } else {
    fullTunnel.value = false
    localTsInput.value = localTs.join(', ')
    remoteTsInput.value = remoteTs.join(', ')
  }

  // Pre-fill settings from interface (can be overridden by user)
  if (iface.auth_method) {
    formData.auth_method = iface.auth_method
  }
  if (iface.interface_mode) {
    formData.ike_version = getIkeVersion(iface.interface_mode) === '1' ? 1 : 2
  }
  if (iface.ike_proposals && iface.ike_proposals.length > 0) {
    formData.ike_proposals = [...iface.ike_proposals]
  }
  if (iface.esp_proposals && iface.esp_proposals.length > 0) {
    formData.esp_proposals = [...iface.esp_proposals]
  }
  if (iface.dpd_delay) {
    formData.dpd_delay = iface.dpd_delay
  }
  if (iface.dpd_timeout) {
    formData.dpd_timeout = iface.dpd_timeout
  }
  if (iface.dpd_action) {
    formData.dpd_action = iface.dpd_action
  }
}

// Methods
const resetForm = () => {
  Object.assign(formData, { ...DEFAULT_TEMPLATE, bypass_networks: '' })
  localTsInput.value = ''
  remoteTsInput.value = ''
  fullTunnel.value = false
  errorMessage.value = ''
  isSubmitting.value = false
  selectedInterface.value = null
}

const loadTemplate = (template) => {
  if (!template) {
    resetForm()
    return
  }

  Object.assign(formData, {
    template_name: template.template_name || '',
    interface_id: template.interface_id || null,
    description: template.description || '',
    template_type: template.template_type || 'custom',
    auth_method: template.auth_method || 'psk',
    ike_version: template.ike_version || 2,
    ike_proposals: template.ike_proposals || ['aes256-sha256-modp2048'],
    ike_lifetime: template.ike_lifetime || '4h',
    esp_proposals: template.esp_proposals || ['aes256-sha256'],
    child_lifetime: template.child_lifetime || '1h',
    dpd_delay: template.dpd_delay || '30s',
    dpd_timeout: template.dpd_timeout || '120s',
    dpd_action: template.dpd_action || 'restart',
    start_action: template.start_action || 'none',
    close_action: template.close_action || 'none',
    mode: template.mode || 'tunnel',
    rekey_time: template.rekey_time || '3h',
    reauth_time: template.reauth_time || '0s',
    fragmentation: template.fragmentation || 'yes',
    bypass_networks: Array.isArray(template.bypass_networks) ? template.bypass_networks.join(', ') : (template.bypass_networks || ''),
    push_routes: Array.isArray(template.push_routes) ? template.push_routes.join(', ') : (template.push_routes || ''),
    peer_networks: Array.isArray(template.peer_networks) ? template.peer_networks.join(', ') : (template.peer_networks || '')
  })

  // Find and set the selected interface if interface_id exists
  if (template.interface_id && interfaces.value.length > 0) {
    const iface = interfaces.value.find(i => i.id === template.interface_id)
    if (iface) {
      selectedInterface.value = iface
    }
  }

  // Check if full tunnel
  const localTs = template.local_ts || []
  const remoteTs = template.remote_ts || []
  if (localTs.includes('0.0.0.0/0') && remoteTs.includes('0.0.0.0/0')) {
    fullTunnel.value = true
    localTsInput.value = ''
    remoteTsInput.value = ''
  } else {
    fullTunnel.value = false
    localTsInput.value = localTs.join(', ')
    remoteTsInput.value = remoteTs.join(', ')
  }
}

const handleClose = () => {
  resetForm()
  emit('close')
}

const submitForm = async () => {
  if (!isFormValid.value) return

  isSubmitting.value = true
  errorMessage.value = ''

  try {
    // Parse traffic selectors
    let localTs, remoteTs
    if (fullTunnel.value) {
      localTs = ['0.0.0.0/0', '::/0']
      remoteTs = ['0.0.0.0/0', '::/0']
    } else {
      localTs = localTsInput.value
        ? localTsInput.value.split(',').map(s => s.trim()).filter(s => s)
        : []
      remoteTs = remoteTsInput.value
        ? remoteTsInput.value.split(',').map(s => s.trim()).filter(s => s)
        : []
    }

    const payload = {
      template_name: formData.template_name.trim(),
      interface_id: formData.interface_id || null,
      description: formData.description?.trim() || '',
      template_type: formData.template_type,
      local_ts: localTs,
      remote_ts: remoteTs,
      auth_method: formData.auth_method,
      ike_version: formData.ike_version,
      ike_proposals: formData.ike_proposals,
      ike_lifetime: formData.ike_lifetime,
      esp_proposals: formData.esp_proposals,
      child_lifetime: formData.child_lifetime,
      dpd_delay: formData.dpd_delay,
      dpd_timeout: formData.dpd_timeout,
      dpd_action: formData.dpd_action,
      start_action: formData.start_action,
      close_action: formData.close_action,
      mode: formData.mode,
      rekey_time: formData.rekey_time,
      reauth_time: formData.reauth_time,
      fragmentation: formData.fragmentation,
      bypass_networks: isOverlayClientInterface.value && formData.bypass_networks
        ? formData.bypass_networks.split(',').map(s => s.trim()).filter(s => s)
        : [],
      push_routes: isOverlayClientInterface.value && formData.push_routes
        ? formData.push_routes.split(',').map(s => s.trim()).filter(s => s)
        : [],
      peer_networks: formData.peer_networks
        ? formData.peer_networks.split(',').map(s => s.trim()).filter(s => s)
        : []
    }

    if (isEditMode.value) {
      await updateIPSecTemplate(props.template.id, payload)
      showToast('Template updated successfully', 'success')
    } else {
      await createIPSecTemplate(payload)
      showToast('Template created successfully', 'success')
    }

    emit('saved')
    handleClose()
  } catch (err) {
    console.error('Failed to save template:', err)
    errorMessage.value = err.message || 'Failed to save template'
    showToast(errorMessage.value, 'error')
  } finally {
    isSubmitting.value = false
  }
}

// Watch for template changes
watch(() => props.template, (newTemplate) => {
  loadTemplate(newTemplate)
}, { immediate: true })

// Watch for modal open
watch(() => props.open, async (isOpen) => {
  if (isOpen) {
    // Fetch interfaces first, then load template
    await fetchInterfaces()
    loadTemplate(props.template)
  }
}, { immediate: true })

// Also fetch on mount in case modal is already open
onMounted(async () => {
  if (props.open) {
    await fetchInterfaces()
    loadTemplate(props.template)
  }
})
</script>

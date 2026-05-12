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
                <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-primary-500/10">
                  <Cog6ToothIcon class="h-6 w-6 text-primary-600" aria-hidden="true" />
                </div>
                <div class="mt-3 text-center sm:mt-5">
                  <DialogTitle as="h3" class="text-base font-semibold leading-6 text-text">
                    Add WireGuard Peer (Extended)
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="text-sm text-text-secondary">
                      Full configuration options for WireGuard peer
                    </p>
                  </div>
                </div>
              </div>

              <form @submit.prevent="savePeer" class="mt-5 sm:mt-6">
                <div class="space-y-4">
                  <!-- Template-First Mode: Select Template First -->
                  <div v-if="isTemplateFirstMode && templates.length > 0" class="p-4 rounded-lg bg-primary-50 dark:bg-primary-900/20 border border-primary-200 dark:border-primary-800">
                    <label class="block text-sm font-medium text-primary-700 dark:text-primary-300">
                      Select Template <span class="text-error-500">*</span>
                    </label>
                    <p class="text-xs text-primary-600 dark:text-primary-400 mb-3">Choose a template to auto-fill configuration</p>
                    <Menu as="div" class="relative">
                      <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-2 ring-inset ring-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                        <span class="block truncate">{{ selectedTemplate ? selectedTemplate.template_name : 'Select a template to start' }}</span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                          <ChevronDownIcon class="h-5 w-5 text-primary-600" />
                        </span>
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                        <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                          <MenuItem v-for="template in templates" :key="template.id" v-slot="{ active }">
                            <button
                              type="button"
                              @click="applyTemplateAndExitFirstMode(template)"
                              :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']"
                            >
                              <span class="block truncate font-medium">{{ template.template_name }}</span>
                              <span class="block truncate text-xs" :class="active ? 'text-primary-200' : 'text-text-secondary'">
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
                    <button type="button" @click="isTemplateFirstMode = false" class="mt-2 text-xs text-primary-600 hover:text-primary-700">
                      Continue without template
                    </button>
                  </div>

                  <!-- Row 1: Peer Name & Device Type -->
                  <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Peer Name <span class="text-xs text-text-tertiary">(Optional)</span>
                      </label>
                      <div class="mt-1">
                        <input
                          v-model="formData.peer_name"
                          type="text"
                          class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                          placeholder="John's Laptop"
                        />
                      </div>
                    </div>

                    <div>
                      <PeerTypeSelector
                        v-model="formData.peer_type"
                        label="Device Type"
                        :show-preview="false"
                      />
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
                                <span class="ml-2 text-xs" :class="active ? 'text-primary-200' : 'text-text-tertiary'">{{ iface.interface_role || 'standard' }}</span>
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
                          <span class="block truncate">{{ selectedUserEmail || 'No user assigned' }}</span>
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
                                <span class="block truncate">{{ user.email }}</span>
                                <span v-if="user.full_name" class="block truncate text-xs" :class="active ? 'text-primary-200' : 'text-text-secondary'">{{ user.full_name }}</span>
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
                    <p class="mt-1 text-xs text-text-tertiary">Peer will be automatically disconnected after this duration</p>
                  </div>

                  <!-- WireGuard Keys Section -->
                  <div class="space-y-4 rounded-lg bg-surface-secondary p-4">
                    <div class="flex items-center justify-between">
                      <h4 class="text-sm font-semibold text-text">WireGuard Keys</h4>
                      <button
                        type="button"
                        @click="generateKeyPair"
                        class="inline-flex items-center gap-2 rounded-md bg-primary-600 px-3 py-1.5 text-xs font-semibold text-white shadow-sm hover:bg-primary-500 transition-colors"
                      >
                        <KeyIcon class="h-4 w-4" />
                        Generate Key Pair
                      </button>
                    </div>

                    <!-- Public Key -->
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Public Key <span class="text-error-500">*</span>
                      </label>
                      <div class="mt-1">
                        <textarea
                          v-model="formData.public_key"
                          rows="2"
                          required
                          class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm font-mono border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                          placeholder="Peer's WireGuard public key"
                        ></textarea>
                      </div>
                    </div>

                    <!-- Private Key (shown only when generated) -->
                    <div v-if="generatedPrivateKey" class="rounded-md bg-warning-50 dark:bg-warning-900/20 p-3 border border-warning-200 dark:border-warning-800">
                      <div class="flex items-start justify-between">
                        <div class="flex-1">
                          <label class="block text-sm font-medium text-warning-800 dark:text-warning-200">
                            Private Key (Client-Side Only)
                          </label>
                          <div class="mt-1">
                            <textarea
                              :value="generatedPrivateKey"
                              readonly
                              rows="2"
                              class="block w-full rounded-md px-3 py-2 text-warning-900 dark:text-warning-100 shadow-sm sm:text-sm font-mono bg-warning-100 dark:bg-warning-900/40 border-warning-300 dark:border-warning-700"
                            ></textarea>
                          </div>
                          <p class="mt-1 text-xs text-warning-600 dark:text-warning-400">
                            Stored encrypted for config download and QR code generation.
                          </p>
                        </div>
                        <button
                          type="button"
                          @click="copyPrivateKey"
                          class="ml-2 inline-flex items-center gap-1 rounded-md bg-warning-600 px-2 py-1 text-xs font-semibold text-white shadow-sm hover:bg-warning-500 transition-colors"
                        >
                          <ClipboardDocumentIcon class="h-4 w-4" />
                          Copy
                        </button>
                      </div>
                    </div>

                    <!-- Post-Quantum Secure Toggle + PSK -->
                    <div
                      class="rounded-lg border p-4 transition-colors"
                      :class="pqSafeEnabled
                        ? 'border-success-500/30 bg-success-50 dark:bg-success-900/10'
                        : 'border-warning-500/40 bg-warning-50 dark:bg-warning-900/10'"
                    >
                      <div class="flex items-start justify-between gap-3">
                        <div class="flex items-start gap-3 flex-1 min-w-0">
                          <ShieldCheckIcon v-if="pqSafeEnabled" class="h-5 w-5 text-success-600 dark:text-success-400 mt-0.5 flex-shrink-0" />
                          <ExclamationTriangleIcon v-else class="h-5 w-5 text-warning-600 dark:text-warning-400 mt-0.5 flex-shrink-0" />
                          <div class="min-w-0">
                            <label class="block text-sm font-semibold text-text">
                              Post-Quantum Secure (PQ-Safe)
                            </label>
                            <p v-if="pqSafeEnabled" class="mt-1 text-xs text-success-700 dark:text-success-300">
                              A 256-bit preshared key protects this tunnel against "Harvest Now, Decrypt Later" attacks. Traffic recorded today stays confidential even if Curve25519 is broken by future quantum computers.
                            </p>
                            <p v-else class="mt-1 text-xs text-warning-700 dark:text-warning-300">
                              Without a PSK, traffic recorded today could be decrypted by a future quantum attacker. Only disable for compatibility with legacy clients that do not support the PresharedKey field.
                            </p>
                          </div>
                        </div>
                        <button
                          type="button"
                          @click="togglePqSafe"
                          :class="[
                            pqSafeEnabled ? 'bg-success-600' : 'bg-surface-tertiary',
                            'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2'
                          ]"
                          role="switch"
                          :aria-checked="pqSafeEnabled"
                        >
                          <span
                            :class="[
                              pqSafeEnabled ? 'translate-x-5' : 'translate-x-0',
                              'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                            ]"
                          />
                        </button>
                      </div>

                      <!-- PSK field (only when PQ-Safe is enabled) -->
                      <div v-if="pqSafeEnabled" class="mt-3 pt-3 border-t border-success-500/20 dark:border-success-500/20">
                        <div class="flex items-center justify-between">
                          <label class="block text-xs font-medium text-text-secondary">
                            Preshared Key <span class="text-text-tertiary">(auto-generated, 256-bit)</span>
                          </label>
                          <button
                            type="button"
                            @click="generatePresharedKey"
                            class="inline-flex items-center gap-1 rounded-md bg-primary-600 px-2 py-1 text-xs font-semibold text-white hover:bg-primary-500 transition-colors"
                          >
                            <KeyIcon class="h-3 w-3" />
                            Regenerate
                          </button>
                        </div>
                        <div class="mt-1">
                          <textarea
                            v-model="formData.preshared_key"
                            rows="2"
                            class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none text-xs font-mono border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                            placeholder="PSK will be auto-generated when PQ-Safe is enabled"
                          ></textarea>
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Peer IP Addresses -->
                  <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Peer IP Address (IPv4) <span class="text-error-500">*</span>
                      </label>
                      <div class="mt-1">
                        <input
                          v-model="formData.wg_interface_ip"
                          type="text"
                          required
                          class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm font-mono border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                          placeholder="10.100.10.50/32"
                        />
                      </div>
                    </div>

                    <div>
                      <label class="block text-sm font-medium text-text">
                        Peer IP Address (IPv6) <span class="text-xs text-text-tertiary">(Optional)</span>
                      </label>
                      <div class="mt-1">
                        <input
                          v-model="formData.wg_interface_ipv6"
                          type="text"
                          class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm font-mono border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                          placeholder="fd00::2/128"
                        />
                      </div>
                    </div>
                  </div>

                  <!-- VPN Exit Point Config (overlay_providers only) -->
                  <div v-if="isOverlayProviderInterface" class="rounded-lg border border-primary-500/30 bg-primary-500/5 p-4 space-y-4">
                    <div class="flex items-center justify-between">
                      <h4 class="text-sm font-semibold text-text">VPN Exit Point Configuration</h4>
                      <label class="inline-flex items-center gap-2 rounded-md bg-primary-600 px-3 py-1.5 text-xs font-semibold text-white shadow-sm hover:bg-primary-500 cursor-pointer transition-colors">
                        Import .conf
                        <input type="file" accept=".conf" class="hidden" @change="handleProviderConfigUpload" />
                      </label>
                    </div>
                    <p class="text-xs text-text-tertiary">Import a WireGuard .conf file from your VPN provider or fill in manually.</p>
                    <div class="grid grid-cols-2 gap-4">
                      <div>
                        <label class="block text-sm font-medium text-text">Country Code</label>
                        <div class="mt-1">
                          <input v-model="formData.provider_country_code" type="text" maxlength="2"
                            class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm uppercase border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                            placeholder="AT" @input="formData.provider_country_code = formData.provider_country_code.toUpperCase()" />
                        </div>
                      </div>
                      <div>
                        <label class="block text-sm font-medium text-text">City <span class="text-xs text-text-tertiary">(Optional)</span></label>
                        <div class="mt-1">
                          <input v-model="formData.provider_city" type="text"
                            class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                            placeholder="Vienna" />
                        </div>
                      </div>
                    </div>
                    <div class="flex items-center gap-3">
                      <button type="button" @click="formData.overlay_autostart = !formData.overlay_autostart"
                        :class="[formData.overlay_autostart ? 'bg-primary-600' : 'bg-surface-tertiary', 'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2']">
                        <span :class="[formData.overlay_autostart ? 'translate-x-5' : 'translate-x-0', 'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                      </button>
                      <span class="text-sm text-text">Autostart on agent boot</span>
                    </div>
                  </div>

                  <!-- Endpoint & Persistent Keepalive -->
                  <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Endpoint <span v-if="isOverlayProviderInterface" class="text-error-500">*</span><span v-else class="text-xs text-text-tertiary">(Optional)</span>
                      </label>
                      <div class="mt-1">
                        <input
                          v-model="formData.endpoint"
                          type="text"
                          class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm font-mono border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                          placeholder="vpn.example.com:51820"
                        />
                      </div>
                      <p class="mt-1 text-xs text-text-tertiary">For site-to-site or provider connections</p>
                    </div>

                    <div>
                      <label class="block text-sm font-medium text-text">
                        Persistent Keepalive <span class="text-xs text-text-tertiary">(seconds)</span>
                      </label>
                      <div class="mt-1">
                        <input
                          v-model.number="formData.persistent_keepalive"
                          type="number"
                          min="0"
                          max="65535"
                          class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                          placeholder="25"
                        />
                      </div>
                      <p class="mt-1 text-xs text-text-tertiary">0 = disabled, 25 = recommended for NAT</p>
                    </div>
                  </div>

                  <!-- Tunnel Type Selector - Always show for extended modal -->
                  <div>
                    <label class="block text-sm font-medium text-text">Tunnel Type</label>
                    <div class="mt-1 flex gap-4">
                      <label class="inline-flex items-center">
                        <input type="radio" v-model="formData.tunnel_type" value="full" class="h-4 w-4 text-primary-600 border-border focus:ring-primary-500" />
                        <span class="ml-2 text-sm text-text">Full Tunnel</span>
                      </label>
                      <label class="inline-flex items-center">
                        <input type="radio" v-model="formData.tunnel_type" value="split" class="h-4 w-4 text-primary-600 border-border focus:ring-primary-500" />
                        <span class="ml-2 text-sm text-text">Split Tunnel</span>
                      </label>
                    </div>
                    <p class="mt-1 text-xs text-text-tertiary">Full: all traffic through VPN. Split: only specified networks.</p>
                  </div>

                  <!-- Network Selector for Split Tunnel (all non-overlay interfaces) -->
                  <NetworkSelector
                    v-if="formData.tunnel_type === 'split' && !isOverlayClientInterface"
                    v-model:serverNetworks="formData.server_networks"
                    v-model:peerNetworks="formData.peer_networks"
                    serverLabel="Server Networks"
                    peerLabel="Networks Behind Peer"
                    serverHelpText="Networks accessible through the VPN server. Added to the peer's AllowedIPs so traffic for these networks is routed through the WireGuard tunnel."
                    peerHelpText="Networks that exist behind this peer (e.g., a branch office LAN). Added to the server's routing table so traffic for these networks is sent through this peer's tunnel."
                  />

                  <!-- Allowed IPs - shown for standard interfaces and overlay_clients (not routing with split) -->
                  <div v-if="!isOverlayProviderInterface && !(isRoutingInterface && formData.tunnel_type === 'split')">
                    <div class="flex items-center justify-between">
                      <label class="block text-sm font-medium text-text" title="Defines which traffic is routed through the VPN tunnel. Acts as both routing table and access control. Use 0.0.0.0/0 for full tunnel.">
                        Allowed IPs
                        <span class="text-xs text-text-tertiary">(Comma-separated)</span>
                      </label>
                      <button
                        type="button"
                        @click="showAllowedIpsGenerator = true"
                        class="inline-flex items-center gap-2 rounded-md bg-primary-600 px-3 py-1.5 text-xs font-semibold text-white shadow-sm hover:bg-primary-500 transition-colors"
                      >
                        <SparklesIcon class="h-4 w-4" />
                        Generate
                      </button>
                    </div>
                    <div class="mt-1">
                      <input
                        v-model="formData.allowed_ips"
                        type="text"
                        class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm font-mono border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                        :placeholder="isOverlayClientInterface && formData.tunnel_type === 'split' ? '10.0.0.0/8, 192.168.0.0/16' : '10.100.10.50/32, fd00::2/128'"
                      />
                    </div>
                    <p class="mt-1 text-xs text-text-tertiary">
                      {{ isOverlayClientInterface && formData.tunnel_type === 'split'
                        ? 'Only traffic to these networks goes through VPN exit'
                        : 'IP ranges this peer can access through the tunnel' }}
                    </p>
                  </div>

                  <!-- Bypass Networks (only for overlay_clients interfaces) -->
                  <BypassNetworkSelector
                    v-if="isOverlayClientInterface"
                    v-model="formData.bypass_networks"
                  />

                  <!-- Excluded Networks (for full tunnel, non-overlay_providers interfaces) -->
                  <ExcludedNetworkSelector
                    v-if="formData.tunnel_type === 'full' && !isOverlayProviderInterface"
                    v-model="formData.excluded_networks"
                  />

                  <!-- AmneziaWG per-peer Jc/Jmin/Jmax override (only for
                       AWG-enabled parent interface). Mirrors the section in
                       AddSimplePeerModal — collapsed by default so the form
                       stays identical to pre-AWG for the common case. -->
                  <PeerObfuscationOverrideSection
                    v-if="selectedInterfaceObfuscation && selectedInterfaceObfuscation.obfuscation_enabled"
                    v-model="formData.obfuscation_overrides"
                    :parent-defaults="selectedInterfaceObfuscation.obfuscation_config || {}"
                  />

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
                    {{ saving ? 'Creating...' : 'Create Peer' }}
                  </button>
                </div>
              </form>

              <!-- Allowed IPs Generator Modal — rendered as a CHILD of this
                   DialogPanel (not a sibling of the outer Dialog) so HeadlessUI's
                   parent.panel.contains(target) check returns true for clicks
                   inside the generator. Without this nesting, clicking inside
                   the generator (e.g., a defined-network button) is interpreted
                   as an "outside click" by the parent Dialog, triggering @close
                   and unmounting both modals. -->
              <AllowedIpsGeneratorModal
                :open="showAllowedIpsGenerator"
                :initial-allowed-ips="formData.allowed_ips"
                tunnel-type="full"
                @close="showAllowedIpsGenerator = false"
                @apply="handleAllowedIpsGenerated"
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
import { Cog6ToothIcon, ChevronDownIcon, KeyIcon, ClipboardDocumentIcon, ExclamationCircleIcon, SparklesIcon, ShieldCheckIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import PeerTypeSelector from '@/components/peers/PeerTypeSelector.vue'
import AllowedIpsGeneratorModal from '@/components/peers/AllowedIpsGeneratorModal.vue'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import ExcludedNetworkSelector from '@/components/peers/ExcludedNetworkSelector.vue'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'
import PeerObfuscationOverrideSection from '@/components/peers/PeerObfuscationOverrideSection.vue'
import { apiRequest } from '@/config/api.js'
import { addPeerBypassNetwork, addPeerExcludedNetwork } from '@/services/overlayClientRoutingApi.js'
import { listPeerTemplates } from '@/services/peerTemplatesApi.js'

interface WireguardInterface {
  id: number
  interface_name: string
  address?: string
  address_ipv6?: string
  interface_role?: string
}

interface User {
  id: string
  email: string
  full_name?: string
}

interface PeerTemplate {
  id: number
  template_name: string
  peer_type?: string
  tunnel_type?: string
  interface_id?: number
  server_networks?: string[]
  peer_networks?: string[]
  allowed_ips?: string[]
  persistent_keepalive?: number
  bypass_networks?: string[]
  excluded_networks?: string[]
}

const props = defineProps<{
  open: boolean
  interfaces: WireguardInterface[]
  users: User[]
  templateFirstMode?: boolean
  defaultInterfaceId?: number | null
}>()

// Local template-first mode state (can be controlled by prop or internally)
const isTemplateFirstMode = ref(false)

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'created'): void
}>()

// Form state
const formData = ref({
  peer_name: '',
  peer_type: 'other',
  interface_id: '',
  user_id: '',
  public_key: '',
  preshared_key: '',
  wg_interface_ip: '',
  wg_interface_ipv6: '',
  endpoint: '',
  persistent_keepalive: 25,
  allowed_ips: '',
  tunnel_type: 'full',
  server_networks: '',
  peer_networks: '',
  bypass_networks: '',
  excluded_networks: '',
  // VPN Exit Point fields (overlay_providers)
  provider_country_code: '',
  provider_city: '',
  overlay_autostart: true,
  provider_private_key: '',
  // AmneziaWG per-peer override of Jc/Jmin/Jmax. Only rendered when
  // the parent interface has obfuscation_enabled=true. null means the
  // peer inherits the interface defaults; the server stores SQL NULL
  // in wireguard_peers.obfuscation_overrides for that state.
  obfuscation_overrides: null,
})

const saving = ref(false)
const formError = ref('')
const generatedPrivateKey = ref('')

// Post-Quantum Safe toggle state (default ON)
// When enabled, the peer is created with an auto-generated 256-bit PSK that
// protects the WireGuard session against Harvest-Now-Decrypt-Later attacks
// via the Noise IKpsk2 handshake's PSK mixing step.
const pqSafeEnabled = ref(true)
const showAllowedIpsGenerator = ref(false)

// Template state
const templates = ref<PeerTemplate[]>([])
const selectedTemplate = ref<PeerTemplate | null>(null)

// Computed
const selectedInterfaceName = computed(() => {
  if (!formData.value.interface_id) return ''
  const iface = props.interfaces.find(i => i.id === parseInt(formData.value.interface_id))
  return iface?.interface_name || ''
})

const selectedUserEmail = computed(() => {
  if (!formData.value.user_id) return ''
  const user = props.users.find(u => u.id === formData.value.user_id)
  return user?.email || ''
})

const availableTemplates = computed(() => {
  if (!formData.value.interface_id) return templates.value
  return templates.value.filter(t => !t.interface_id || t.interface_id === parseInt(formData.value.interface_id))
})

const isOverlayClientInterface = computed(() => {
  if (!formData.value.interface_id) return false
  const iface = props.interfaces.find(i => i.id === parseInt(formData.value.interface_id))
  return iface?.interface_role === 'overlay_clients'
})

const isOverlayProviderInterface = computed(() => {
  if (!formData.value.interface_id) return false
  const iface = props.interfaces.find(i => i.id === parseInt(formData.value.interface_id))
  return iface?.interface_role === 'overlay_providers'
})

const isRoutingInterface = computed(() => {
  if (!formData.value.interface_id) return false
  const iface = props.interfaces.find(i => i.id === parseInt(formData.value.interface_id))
  return iface?.interface_role === 'routing'
})

// Resolve the selected interface's obfuscation state so the per-peer
// override section can render conditionally and use the parent values
// as placeholder hints. Returns null if no interface is selected or
// the interface doesn't have AWG enabled.
const selectedInterfaceObfuscation = computed(() => {
  if (!formData.value.interface_id) return null
  const iface = props.interfaces.find(i => i.id === parseInt(formData.value.interface_id))
  if (!iface || !iface.obfuscation_enabled) return null
  return {
    obfuscation_enabled: true,
    obfuscation_config: iface.obfuscation_config || {},
  }
})

const isFormValid = computed(() => {
  if (!formData.value.interface_id) return false
  if (!formData.value.public_key) return false
  // For overlay_providers: endpoint is required, wg_interface_ip is optional
  if (isOverlayProviderInterface.value) {
    if (!formData.value.endpoint) return false
  } else {
    if (!formData.value.wg_interface_ip) return false
  }
  return true
})

// VPN provider .conf file upload handler
const handleProviderConfigUpload = (event: Event) => {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (!file) return
  const reader = new FileReader()
  reader.onload = (e) => {
    const content = e.target?.result as string
    if (!content) return
    const lines = content.split('\n')
    let section = ''
    for (const line of lines) {
      const trimmed = line.trim()
      if (trimmed === '[Interface]') { section = 'interface'; continue }
      if (trimmed === '[Peer]') { section = 'peer'; continue }
      if (!trimmed || trimmed.startsWith('#')) continue
      const [key, ...rest] = trimmed.split('=')
      const value = rest.join('=').trim()
      if (section === 'interface') {
        if (key.trim() === 'PrivateKey') formData.value.provider_private_key = value
        if (key.trim() === 'Address') {
          const addrs = value.split(',').map((a: string) => a.trim())
          const ipv4 = addrs.find((a: string) => /^\d+\.\d+\.\d+\.\d+\//.test(a))
          const ipv6 = addrs.find((a: string) => a.includes(':'))
          if (ipv4) formData.value.wg_interface_ip = ipv4
          if (ipv6) formData.value.wg_interface_ipv6 = ipv6
        }
      }
      if (section === 'peer') {
        if (key.trim() === 'PublicKey') formData.value.public_key = value
        if (key.trim() === 'Endpoint') formData.value.endpoint = value
        if (key.trim() === 'PresharedKey') formData.value.preshared_key = value
      }
    }
    // Extract country code from filename
    const nameMatch = file.name.replace(/\.conf$/i, '')
    const ccMatch = nameMatch.match(/^([a-z]{2})[-_]/i)
    if (ccMatch) formData.value.provider_country_code = ccMatch[1].toUpperCase()
    // Derive peer name
    const peerName = nameMatch.replace(/\s+/g, '-').replace(/[^a-zA-Z0-9-]/g, '').toUpperCase()
    if (peerName) formData.value.peer_name = peerName
    formData.value.allowed_ips = '0.0.0.0/0, ::/0'
    formData.value.peer_type = 'vpn_exit'
    formData.value.tunnel_type = 'full'
  }
  reader.readAsText(file)
}

// Watch for interface changes to suggest next available IP
watch(() => formData.value.interface_id, async (newInterfaceId) => {
  if (newInterfaceId) {
    await suggestNextAvailableIP(parseInt(newInterfaceId))
  }
})

// Reset form when modal opens, pre-fill interface if provided
watch(() => props.open, async (isOpen) => {
  if (isOpen) {
    isTemplateFirstMode.value = props.templateFirstMode || false
    resetForm()
    if (props.defaultInterfaceId) {
      formData.value.interface_id = String(props.defaultInterfaceId)
    }
    ensurePQSafeKey()
    await loadTemplates()
    if (formData.value.interface_id) {
      await suggestNextAvailableIP(parseInt(formData.value.interface_id))
    }
  }
})

onMounted(async () => {
  if (props.open) {
    isTemplateFirstMode.value = props.templateFirstMode || false
    resetForm()
    if (props.defaultInterfaceId) {
      formData.value.interface_id = String(props.defaultInterfaceId)
    }
    ensurePQSafeKey()
    await loadTemplates()
    if (formData.value.interface_id) {
      await suggestNextAvailableIP(parseInt(formData.value.interface_id))
    }
  }
})

// Access duration options
const durationOptions = [
  { value: 1, label: '1 hour' },
  { value: 4, label: '4 hours' },
  { value: 8, label: '8 hours' },
  { value: 24, label: '24 hours' },
  { value: 168, label: '7 days' },
  { value: 720, label: '30 days' },
]

const selectedDurationLabel = computed(() => {
  if (!formData.value.expires_in_hours) return 'Permanent (no expiry)'
  const opt = durationOptions.find(o => o.value === formData.value.expires_in_hours)
  return opt ? opt.label : `${formData.value.expires_in_hours} hours`
})

// Methods
const resetForm = () => {
  formData.value = {
    peer_name: '',
    peer_type: 'other',
    interface_id: '',
    user_id: '',
    public_key: '',
    preshared_key: '',
    wg_interface_ip: '',
    wg_interface_ipv6: '',
    endpoint: '',
    persistent_keepalive: 25,
    allowed_ips: '',
    tunnel_type: 'full',
    server_networks: '',
    peer_networks: '',
    bypass_networks: '',
    excluded_networks: '',
    expires_in_hours: 0,
    provider_country_code: '',
    provider_city: '',
    overlay_autostart: true,
    provider_private_key: '',
    obfuscation_overrides: null,
  }
  generatedPrivateKey.value = ''
  formError.value = ''
  selectedTemplate.value = null
  pqSafeEnabled.value = true
}

// Exit template-first mode after template is applied
const applyTemplateAndExitFirstMode = (template: PeerTemplate) => {
  applyTemplate(template)
  isTemplateFirstMode.value = false
}

const selectInterface = (iface: WireguardInterface) => {
  formData.value.interface_id = iface.id.toString()
}

const loadTemplates = async () => {
  try {
    const response = await listPeerTemplates()
    templates.value = response?.data || response || []
  } catch (error) {
    console.error('Failed to load templates:', error)
    templates.value = []
  }
}

const applyTemplate = (template: PeerTemplate) => {
  selectedTemplate.value = template
  if (template.peer_type) formData.value.peer_type = template.peer_type
  if (template.tunnel_type) formData.value.tunnel_type = template.tunnel_type
  if (template.interface_id) formData.value.interface_id = template.interface_id.toString()
  if (template.allowed_ips?.length) {
    formData.value.allowed_ips = template.allowed_ips.join(', ')
  } else if (template.tunnel_type === 'full') {
    formData.value.allowed_ips = '0.0.0.0/0, ::/0'
  }
  if (template.server_networks?.length) formData.value.server_networks = template.server_networks.join(', ')
  if (template.peer_networks?.length) formData.value.peer_networks = template.peer_networks.join(', ')
  if (template.bypass_networks?.length) formData.value.bypass_networks = template.bypass_networks.join(', ')
  if (template.excluded_networks?.length) formData.value.excluded_networks = template.excluded_networks.join(', ')
  if (template.persistent_keepalive) formData.value.persistent_keepalive = template.persistent_keepalive
}

const clearTemplate = () => {
  selectedTemplate.value = null
}

const suggestNextAvailableIP = async (interfaceId: number) => {
  try {
    const iface = props.interfaces.find(i => i.id === interfaceId)
    if (!iface) {
      console.warn(`[AddExtendedPeer] suggestNextAvailableIP: interface ${interfaceId} not found in props.interfaces`)
      return
    }

    // address can be a string or array — normalize to find IPv4 and IPv6
    const addresses = Array.isArray(iface.address) ? iface.address : [iface.address].filter(Boolean)
    const ipv4Addr = addresses.find((a: string) => /^\d+\.\d+\.\d+\.\d+\//.test(a)) || ''
    const ipv6Addr = (iface as any).address_ipv6 || addresses.find((a: string) => /^[a-fA-F0-9:]+\//.test(a) && a.includes(':')) || ''

    if (!ipv4Addr && !ipv6Addr) {
      console.warn(`[AddExtendedPeer] Interface ${iface.interface_name || interfaceId} has no Address — peer IP must be entered manually`)
      return
    }

    const addressMatch = ipv4Addr.match(/^(\d+\.\d+\.\d+)\.(\d+)\/(\d+)$/)
    if (!addressMatch) {
      console.warn(`[AddExtendedPeer] Interface address "${ipv4Addr}" did not match expected IPv4 CIDR format`)
      return
    }

    const networkPrefix = addressMatch[1]
    const interfaceHost = parseInt(addressMatch[2])

    // Fetch peers for this interface
    const allPeers = await apiRequest(`/api/v1/peers?interface_id=${interfaceId}`)
    const peers = Array.isArray(allPeers) ? allPeers.filter((p: any) => p.interface_id === interfaceId) : []
    const usedIPs = new Set<number>()
    usedIPs.add(interfaceHost)

    peers.forEach((peer: any) => {
      // Check wg_interface_ip first
      const wgIP = peer.wg_interface_ip || ''
      const wgMatch = wgIP.match(new RegExp(`^${networkPrefix.replace(/\./g, '\\.')}\\.(\\d+)`))
      if (wgMatch) {
        usedIPs.add(parseInt(wgMatch[1]))
      }
      // Also check allowed_ips for peer IPs in same subnet
      const allowedIPs = Array.isArray(peer.allowed_ips) ? peer.allowed_ips : (typeof peer.allowed_ips === 'string' ? peer.allowed_ips.split(',') : [])
      allowedIPs.forEach((ip: string) => {
        const m = ip.trim().match(new RegExp(`^${networkPrefix.replace(/\./g, '\\.')}\\.(\\d+)`))
        if (m) usedIPs.add(parseInt(m[1]))
      })
    })

    // Find next available IPv4
    for (let i = 2; i <= 254; i++) {
      if (!usedIPs.has(i)) {
        formData.value.wg_interface_ip = `${networkPrefix}.${i}/32`
        break
      }
    }

    // Suggest IPv6 based on the IPv4 host number
    if (ipv6Addr) {
      const suggestedHost = formData.value.wg_interface_ip.match(/\.(\d+)\//)
      if (suggestedHost) {
        const hostHex = parseInt(suggestedHost[1]).toString(16)
        const v6PrefixMatch = ipv6Addr.match(/^([a-fA-F0-9:]+::)/)
        if (v6PrefixMatch) {
          formData.value.wg_interface_ipv6 = `${v6PrefixMatch[1]}${hostHex}/128`
        }
      }
    }

    // Suggest VPN endpoint from agent config (FQDN:listen_port)
    const agentId = (iface as any).agent_id
    const listenPort = (iface as any).listen_port
    if (agentId && listenPort && !formData.value.endpoint) {
      try {
        const agentConfig = await apiRequest(`/api/v1/admin/agent/${agentId}/config`)
        const fqdn = agentConfig?.agent?.public_fqdn || agentConfig?.agent?.public_ipv4 || ''
        if (fqdn) {
          formData.value.endpoint = `${fqdn}:${listenPort}`
        }
      } catch (e) {
        // Non-critical - endpoint can be set manually
      }
    }
  } catch (error) {
    console.error('Failed to suggest IP:', error)
  }
}

const generateKeyPair = async () => {
  try {
    const response = await apiRequest('/api/v1/wireguard/generate-keypair', { method: 'POST' })
    if (response.private_key && response.public_key) {
      formData.value.public_key = response.public_key
      generatedPrivateKey.value = response.private_key
    } else {
      formError.value = 'Failed to generate key pair'
    }
  } catch (error) {
    console.error('Key generation failed:', error)
    formError.value = 'Failed to generate key pair'
  }
}

const generatePresharedKey = async () => {
  try {
    const response = await apiRequest('/api/v1/wireguard/generate-psk', { method: 'POST' })
    if (response.preshared_key) {
      formData.value.preshared_key = response.preshared_key
    } else {
      formError.value = 'Failed to generate preshared key'
    }
  } catch (error) {
    console.error('PSK generation failed:', error)
    formError.value = 'Failed to generate preshared key'
  }
}

// Toggle PQ-Safe mode: enabling auto-generates a PSK, disabling clears it
const togglePqSafe = async () => {
  pqSafeEnabled.value = !pqSafeEnabled.value
  if (pqSafeEnabled.value && !formData.value.preshared_key) {
    await generatePresharedKey()
  } else if (!pqSafeEnabled.value) {
    formData.value.preshared_key = ''
  }
}

// Ensure a PSK is present whenever PQ-Safe is active and none is set yet
const ensurePQSafeKey = async () => {
  if (pqSafeEnabled.value && !formData.value.preshared_key) {
    await generatePresharedKey()
  }
}

const handleAllowedIpsGenerated = (generatedIPs: string) => {
  formData.value.allowed_ips = generatedIPs
  showAllowedIpsGenerator.value = false
}

const copyPrivateKey = async () => {
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(generatedPrivateKey.value)
    } else {
      const textArea = document.createElement('textarea')
      textArea.value = generatedPrivateKey.value
      textArea.style.position = 'fixed'
      textArea.style.left = '-999999px'
      document.body.appendChild(textArea)
      textArea.focus()
      textArea.select()
      document.execCommand('copy')
      textArea.remove()
    }
  } catch (error) {
    console.error('Copy failed:', error)
  }
}

const savePeer = async () => {
  if (!isFormValid.value) return

  saving.value = true
  formError.value = ''

  try {
    const allowedIpsArray = formData.value.allowed_ips
      ? formData.value.allowed_ips.split(',').map(ip => ip.trim()).filter(ip => ip)
      : []

    const isSplitTunnelOverlayClient = isOverlayClientInterface.value && formData.value.tunnel_type === 'split'
    const isSplitTunnelRouting = isRoutingInterface.value && formData.value.tunnel_type === 'split'

    let finalAllowedIps = allowedIpsArray
    if (isSplitTunnelOverlayClient) {
      finalAllowedIps = [formData.value.wg_interface_ip]
    } else if (isSplitTunnelRouting && formData.value.peer_networks) {
      finalAllowedIps = formData.value.peer_networks.split(',').map(ip => ip.trim()).filter(ip => ip)
    }

    const peerData = {
      peer_name: formData.value.peer_name || null,
      peer_type: formData.value.peer_type,
      public_key: formData.value.public_key,
      preshared_key: formData.value.preshared_key || null,
      wg_interface_ip: formData.value.wg_interface_ip,
      wg_interface_ipv6: formData.value.wg_interface_ipv6 || null,
      endpoint: formData.value.endpoint || null,
      persistent_keepalive: formData.value.persistent_keepalive || 0,
      allowed_ips: finalAllowedIps,
      user_id: formData.value.user_id || null,
      expires_at: formData.value.expires_in_hours > 0
        ? new Date(Date.now() + formData.value.expires_in_hours * 3600000).toISOString()
        : null,
      tunnel_type: formData.value.tunnel_type,
      // Backend's AddPeerRequest expects JSON field `private_key` (plaintext;
      // it encrypts with the agent key before storing). Sending it under
      // `private_key_encrypted` silently dropped the key, leaving the DB
      // column empty and breaking config download.
      private_key: generatedPrivateKey.value || null,
      server_networks: isSplitTunnelOverlayClient ? formData.value.allowed_ips : (formData.value.server_networks || null),
      peer_networks: formData.value.peer_networks || null
    }

    // Add VPN Exit Point fields for overlay_providers interfaces
    if (isOverlayProviderInterface.value) {
      peerData.provider_country_code = formData.value.provider_country_code?.toUpperCase() || null
      peerData.provider_city = formData.value.provider_city || null
      peerData.overlay_autostart = formData.value.overlay_autostart !== false
      peerData.allowed_ips = ['0.0.0.0/0', '::/0']
      if (formData.value.provider_private_key) {
        peerData.private_key = formData.value.provider_private_key
      }
    }

    // AmneziaWG per-peer override of Jc/Jmin/Jmax. Only sent when the
    // operator filled at least one override field; null is omitted so
    // the gateway stores SQL NULL and the peer inherits the interface
    // defaults. Server-side UnmarshalJSON rejects any non-Jc/Jmin/Jmax
    // key, so the shape here is guaranteed safe.
    if (formData.value.obfuscation_overrides) {
      peerData.obfuscation_overrides = formData.value.obfuscation_overrides
    }

    // apiRequest returns parsed JSON directly (not a Response object) and
    // throws on HTTP errors — so we get the success-payload here on resolve
    // and never need to call .ok / .json() ourselves. Pre-fix this code
    // checked `response.ok` and `await response.json()` as if it were a
    // raw fetch Response; both are undefined on the parsed object, so
    // `.ok` was falsy → fell into the else branch → `await response.json()`
    // threw "TypeError: be.json is not a function" (be = response after
    // minification). The peer was actually created server-side because the
    // POST itself succeeded — the user just saw a misleading error toast.
    // AddSimplePeerModal.vue's twin already had the correct shape with
    // an explicit `// apiRequest returns parsed JSON directly` comment;
    // this commit aligns AddExtendedPeerModal to the same pattern.
    const response = await apiRequest(
      `/api/v1/interfaces/${formData.value.interface_id}/peers`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(peerData)
      }
    )

    if (response && response.success !== false) {
      const peerId = response?.id || response?.peer_id || response?.peer?.id

      if (isOverlayClientInterface.value && formData.value.bypass_networks) {
        const bypassNetworks = formData.value.bypass_networks
          .split(',')
          .map((n: string) => n.trim())
          .filter((n: string) => n)

        if (peerId && bypassNetworks.length > 0) {
          for (const network of bypassNetworks) {
            try {
              await addPeerBypassNetwork(peerId, network)
            } catch (error) {
              console.error('Failed to add bypass network:', network, error)
            }
          }
        }
      }

      if (formData.value.excluded_networks && peerId) {
        const excludedNetworks = formData.value.excluded_networks
          .split(',')
          .map((n: string) => n.trim())
          .filter((n: string) => n)

        for (const network of excludedNetworks) {
          try {
            await addPeerExcludedNetwork(peerId, network)
          } catch (error) {
            console.error('Failed to add excluded network:', network, error)
          }
        }
      }

      emit('created')
    } else {
      formError.value = response?.error || response?.message || 'Failed to create peer'
    }
  } catch (error) {
    console.error('Save peer failed:', error)
    formError.value = 'Failed to create peer'
  } finally {
    saving.value = false
  }
}
</script>

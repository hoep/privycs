<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="handleDialogClose">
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
            <DialogPanel class="relative transform rounded-2xl bg-surface border border-border text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-3xl">
              <!-- Header -->
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-start justify-between">
                  <div>
                    <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ WIREGUARD PEER ]</div>
                    <DialogTitle as="h3" class="text-lg font-semibold text-text">
                      Add Simple Peer
                    </DialogTitle>
                    <p class="mt-1 text-sm" style="color:var(--fg-3)">
                      Quick peer creation with essential fields only
                    </p>
                  </div>
                  <button
                    type="button"
                    class="rounded-[8px] focus:outline-none focus:ring-2 focus:ring-[var(--teal)]"
                    style="color:var(--fg-3)"
                    @click="$emit('close')"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <form @submit.prevent="savePeer">
                <div class="px-6 pt-5">
                  <div class="tabs2">
                    <button type="button" :class="{ active: page === 0 }" @click="page = 0">Basics</button>
                    <button type="button" :class="{ active: page === 1 }" @click="page = 1">Keys</button>
                    <button type="button" :class="{ active: page === 2 }" @click="page = 2">Network</button>
                    <button type="button" :class="{ active: page === 3 }" @click="page = 3">Connectivity</button>
                  </div>
                </div>
                <div class="px-6 pb-5 max-h-[75vh] overflow-y-auto">
                  <div v-show="page === 0" class="space-y-4">
                  <!-- Peer Name & Device Type -->
                  <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <div>
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                        Peer Name <span class="text-xs text-text-tertiary">(Optional)</span>
                      </label>
                      <div class="mt-1">
                        <input
                          v-model="formData.peer_name"
                          type="text"
                          class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                          placeholder="John's Laptop"
                        />
                      </div>
                      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Friendly name for this peer</p>
                    </div>

                    <div>
                      <PeerTypeSelector
                        v-model="formData.peer_type"
                        label="Device Type"
                        :show-preview="false"
                      />
                      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Select device type for icon display</p>
                    </div>
                  </div>

                  <!-- Connect Client Recommendation -->
                  <div v-if="formData.peer_type === 'connect_client'" class="rounded-md bg-[rgba(0,205,171,0.08)] border border-[var(--teal)] p-4">
                    <div class="flex">
                      <div class="flex-shrink-0">
                        <ExclamationCircleIcon class="h-5 w-5 text-[var(--teal)]" />
                      </div>
                      <div class="ml-3">
                        <h3 class="text-sm font-medium text-[var(--teal)]">Connect Client Enrollment</h3>
                        <p class="mt-1 text-xs text-[var(--teal)]">
                          Connect clients are typically enrolled via the CLI tool <code class="font-mono bg-[rgba(0,205,171,0.1)] px-1 rounded">privycs-connect enroll</code> using an enrollment token.
                          This automatically generates keys and configures the client. You can create enrollment tokens in the Connect Clients tab.
                        </p>
                        <p class="mt-2 text-xs text-[var(--teal)]">
                          Creating a connect_client peer manually requires providing the client's public key and configuring the client separately.
                        </p>
                      </div>
                    </div>
                  </div>

                  <!-- Interface Selection -->
                  <div>
                    <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                      Interface <span class="text-error-500">*</span>
                    </label>
                    <div class="mt-1">
                      <Menu as="div" class="relative">
                        <MenuButton class="relative w-full cursor-pointer rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] py-2.5 pl-3.5 pr-10 text-left text-sm text-text focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]">
                          <span class="block truncate">{{ selectedInterfaceName || 'Select Interface' }}</span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                            <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                          </span>
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                          <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                            <MenuItem v-for="iface in sortedInterfaces" :key="iface.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="selectInterface(iface)"
                                :class="[
                                  active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text',
                                  'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                                ]"
                              >
                                {{ iface.interface_name }}
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                  </div>

                  <!-- Template Selection -->
                  <div v-if="availableTemplates.length > 0">
                    <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                      Select Template <span class="text-xs text-text-tertiary">(Optional)</span>
                    </label>
                    <div class="mt-1">
                      <Menu as="div" class="relative">
                        <MenuButton class="relative w-full cursor-pointer rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] py-2.5 pl-3.5 pr-10 text-left text-sm text-text focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]">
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
                                :class="[active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left italic']"
                              >
                                No template (manual configuration)
                              </button>
                            </MenuItem>
                            <MenuItem v-for="template in sortedAvailableTemplates" :key="template.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="applyTemplate(template)"
                                :class="[active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']"
                              >
                                <span class="block truncate">{{ template.template_name }}</span>
                                <span class="block truncate text-xs" :class="active ? 'text-[var(--teal)]' : 'text-text-secondary'">
                                  {{ template.peer_type || 'client' }} - {{ template.tunnel_type === 'full' ? 'Full tunnel' : 'Split tunnel' }}
                                </span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                  </div>

                  <!-- Assigned User (hide for overlay_providers) -->
                  <div v-if="!isOverlayProviderInterface">
                    <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                      Assigned User <span class="text-xs text-text-tertiary">(Optional)</span>
                    </label>
                    <div class="mt-1">
                      <Menu as="div" class="relative">
                        <MenuButton class="relative w-full cursor-pointer rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] py-2.5 pl-3.5 pr-10 text-left text-sm text-text focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]">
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
                                :class="[
                                  active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text',
                                  'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left italic'
                                ]"
                              >
                                No user assigned
                              </button>
                            </MenuItem>
                            <MenuItem v-for="user in sortedUsers" :key="user.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="formData.user_id = user.id"
                                :class="[
                                  active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text',
                                  'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                                ]"
                              >
                                <span class="block truncate">{{ user.email }}</span>
                                <span class="block truncate text-xs text-text-secondary">{{ user.full_name }}</span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                    <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Assign this peer to a specific user</p>
                  </div>

                  <!-- Access Duration (hide for overlay_providers) -->
                  <div v-if="!isOverlayProviderInterface">
                    <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                      Access Duration <span class="text-xs text-text-tertiary">(Optional)</span>
                    </label>
                    <div class="mt-1">
                      <Menu as="div" class="relative">
                        <MenuButton class="relative w-full cursor-pointer rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] py-2.5 pl-3.5 pr-10 text-left text-sm text-text focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]">
                          <span class="block truncate">{{ selectedDurationLabel }}</span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                            <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                          </span>
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                          <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                            <MenuItem v-slot="{ active }">
                              <button type="button" @click="formData.expires_in_hours = 0"
                                :class="[active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']">
                                Permanent (no expiry)
                              </button>
                            </MenuItem>
                            <MenuItem v-for="opt in durationOptions" :key="opt.value" v-slot="{ active }">
                              <button type="button" @click="formData.expires_in_hours = opt.value"
                                :class="[active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']">
                                {{ opt.label }}
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                    <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Peer will be automatically disconnected after this duration</p>
                  </div>
                  </div>

                  <div v-show="page === 1" class="space-y-4">
                  <!-- .conf Import (overlay_providers only) — shown BEFORE keys so the user imports first -->
                  <div v-if="isOverlayProviderInterface" class="rounded-lg border border-[var(--teal)] bg-[rgba(0,205,171,0.08)] p-4 space-y-3">
                    <div class="flex items-center gap-2">
                      <ArrowUpTrayIcon class="h-5 w-5 text-[var(--teal)]" />
                      <span class="text-sm font-medium text-[var(--teal)]">Import from .conf file</span>
                      <span class="text-xs text-text-tertiary">(Optional)</span>
                    </div>
                    <input ref="configFileInput" type="file" accept=".conf" class="hidden" @change="handleProviderConfigUpload" />
                    <div
                      @dragover.prevent="dragOver = true"
                      @dragleave.prevent="dragOver = false"
                      @drop.prevent="handleConfigDrop"
                      @click="($refs.configFileInput as HTMLInputElement)?.click()"
                      :class="[
                        'flex items-center justify-center px-4 py-6 border-2 border-dashed rounded-lg cursor-pointer transition-colors',
                        dragOver ? 'border-[var(--teal)] bg-[rgba(0,205,171,0.1)]' : 'border-border hover:border-[var(--line-teal)] hover:bg-[rgba(0,205,171,0.08)]'
                      ]"
                    >
                      <div class="text-center">
                        <ArrowUpTrayIcon class="mx-auto h-8 w-8 text-text-tertiary" />
                        <p class="mt-1 text-sm text-text-secondary">
                          <span class="font-medium text-[var(--teal)]">Click to upload</span> or drag and drop
                        </p>
                        <p class="text-xs text-text-tertiary">.conf file from Mullvad, NordVPN, Surfshark, etc.</p>
                      </div>
                    </div>
                    <div v-if="providerConfigFileName" class="mt-2 flex items-center gap-2 text-sm text-success-600">
                      <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" /></svg>
                      <span>{{ providerConfigFileName }}</span>
                    </div>
                  </div>

                  <!-- WireGuard Keys Section -->
                  <div class="space-y-4 rounded-lg bg-surface-secondary p-4">
                    <div class="flex items-center justify-between">
                      <div>
                        <h4 class="text-sm font-semibold text-text">WireGuard Keys</h4>
                        <p v-if="isOverlayProviderInterface" class="mt-0.5 text-[11.5px] text-text-tertiary">These keys come from the imported provider configuration.</p>
                      </div>
                      <button
                        v-if="!isOverlayProviderInterface"
                        type="button"
                        @click="generateKeyPair"
                        class="inline-flex items-center gap-2 rounded-md bg-[var(--teal)] px-3 py-1.5 text-xs font-semibold text-white shadow-sm hover:opacity-90 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--teal)] transition-colors"
                      >
                        <KeyIcon class="h-4 w-4" />
                        Generate Key Pair
                      </button>
                    </div>

                    <!-- Public Key -->
                    <div>
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                        Public Key <span class="text-error-500">*</span>
                      </label>
                      <div class="mt-1">
                        <textarea
                          v-model="formData.public_key"
                          rows="2"
                          required
                          :readonly="isOverlayProviderInterface"
                          :class="[
                            'w-full rounded-[10px] border px-3.5 py-2.5 text-sm font-mono focus:outline-none',
                            isOverlayProviderInterface
                              ? 'border-[var(--line-2)] bg-[var(--surface-2)] text-text-tertiary cursor-default'
                              : 'border-[var(--line-2)] bg-[var(--surface-2)] text-text placeholder:text-[var(--fg-4)] focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]'
                          ]"
                          placeholder="7fW3dQXBwXQdL..."
                        ></textarea>
                      </div>
                      <p v-if="isOverlayProviderInterface" class="mt-1.5 text-[11.5px] text-text-tertiary">Imported from the provider .conf</p>
                      <p v-else class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Peer's WireGuard public key</p>
                    </div>

                    <!-- Private Key (shown only when generated) -->
                    <div v-if="generatedPrivateKey" class="rounded-md bg-[rgba(0,205,171,0.08)] p-3 border border-[var(--teal)]">
                      <div class="flex items-start justify-between">
                        <div class="flex-1">
                          <label class="block text-sm font-medium text-[var(--teal)]">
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
                          <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">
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
                        <AppSwitch
                          :model-value="pqSafeEnabled"
                          size="md"
                          @update:model-value="val => { pqSafeEnabled = val; handlePqSafeToggle() }"
                        />
                      </div>

                      <!-- PSK field (only when PQ-Safe is enabled) -->
                      <div v-if="pqSafeEnabled" class="mt-3 pt-3 border-t border-success-500/20 dark:border-success-500/20">
                        <div class="flex items-center justify-between">
                          <label class="block text-xs font-medium text-text-secondary">
                            Preshared Key <span class="text-text-tertiary">(auto-generated, 256-bit)</span>
                          </label>
                          <button
                            v-if="!isOverlayProviderInterface"
                            type="button"
                            @click="generatePresharedKey"
                            class="inline-flex items-center gap-1 rounded-md bg-[var(--teal)] px-2 py-1 text-xs font-semibold text-white hover:opacity-90 transition-colors"
                          >
                            <KeyIcon class="h-3 w-3" />
                            Regenerate
                          </button>
                        </div>
                        <div class="mt-1">
                          <textarea
                            v-model="formData.preshared_key"
                            rows="2"
                            :readonly="isOverlayProviderInterface"
                            :class="[
                              'w-full rounded-[10px] border px-3.5 py-2.5 text-xs font-mono focus:outline-none',
                              isOverlayProviderInterface
                                ? 'border-[var(--line-2)] bg-[var(--surface-2)] text-text-tertiary cursor-default'
                                : 'border-[var(--line-2)] bg-[var(--surface-2)] text-text placeholder:text-[var(--fg-4)] focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]'
                            ]"
                            placeholder="PSK will be auto-generated when PQ-Safe is enabled"
                          ></textarea>
                        </div>
                      </div>
                    </div>
                  </div>
                  </div>

                  <!-- PAGE 3: Network -->
                  <div v-show="page === 2" class="space-y-4">
                  <!-- VPN Exit Point Config (overlay_providers only) -->
                  <div v-if="isOverlayProviderInterface" class="rounded-lg border border-[var(--teal)] bg-[rgba(0,205,171,0.08)] p-4 space-y-4">
                    <div class="flex items-center gap-2">
                      <ArrowUpTrayIcon class="h-5 w-5 text-[var(--teal)]" />
                      <span class="text-sm font-medium text-[var(--teal)]">VPN Provider Configuration</span>
                    </div>

                    <!-- Endpoint -->
                    <div>
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                        Endpoint <span class="text-error-500">*</span>
                      </label>
                      <div class="mt-1">
                        <input
                          v-model="formData.endpoint"
                          type="text"
                          required
                          class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                          placeholder="146.70.116.98:51820"
                        />
                      </div>
                      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">VPN provider server address (IP:Port)</p>
                    </div>

                    <!-- Country Code + City -->
                    <div class="grid grid-cols-2 gap-4">
                      <div>
                        <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Country Code</label>
                        <div class="mt-1">
                          <input
                            v-model="formData.provider_country_code"
                            type="text"
                            maxlength="2"
                            class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono uppercase text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                            placeholder="AT"
                            @input="formData.provider_country_code = formData.provider_country_code.toUpperCase()"
                          />
                        </div>
                      </div>
                      <div>
                        <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">City <span class="text-xs text-text-tertiary">(Optional)</span></label>
                        <div class="mt-1">
                          <input
                            v-model="formData.provider_city"
                            type="text"
                            class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                            placeholder="Vienna"
                          />
                        </div>
                      </div>
                    </div>

                    <!-- Autostart -->
                    <div class="flex items-center gap-3">
                      <AppSwitch v-model="formData.overlay_autostart" size="md" />
                      <span class="text-sm text-text">Autostart on agent boot</span>
                    </div>
                  </div>

                  <!-- Peer IP Addresses -->
                  <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <div>
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                        {{ isOverlayProviderInterface ? 'Tunnel IP (from .conf)' : 'Peer IP Address (IPv4)' }}
                        <span v-if="!isOverlayProviderInterface" class="text-error-500">*</span>
                        <span v-else class="text-xs text-text-tertiary">(from .conf Address field)</span>
                      </label>
                      <div class="mt-1">
                        <input
                          v-model="formData.wg_interface_ip"
                          type="text"
                          required
                          class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                          placeholder="10.100.10.50/32"
                        />
                      </div>
                      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Peer's IPv4 address in the VPN tunnel</p>
                    </div>

                    <div>
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                        Peer IP Address (IPv6) <span class="text-xs text-text-tertiary">(Optional)</span>
                      </label>
                      <div class="mt-1">
                        <input
                          v-model="formData.wg_interface_ipv6"
                          type="text"
                          class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                          placeholder="fd00::2/128"
                        />
                      </div>
                      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Peer's IPv6 address in the VPN tunnel</p>
                    </div>
                  </div>

                  <!-- Tunnel Type Selector (only for overlay_clients) -->
                  <div v-if="isOverlayClientInterface">
                    <AppRadioGroup
                      v-model="formData.tunnel_type"
                      label="Tunnel Type"
                      layout="inline"
                      :options="[
                        { value: 'full', label: 'Full Tunnel' },
                        { value: 'split', label: 'Split Tunnel' },
                      ]"
                    />
                    <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Full: all traffic through VPN exit. Split: only specified networks.</p>
                  </div>

                  <!-- Allowed IPs - shown for standard and overlay_clients, NOT for overlay_providers -->
                  <div v-if="!isOverlayProviderInterface">
                    <div class="flex items-center justify-between">
                      <AppTooltip text="Defines which traffic is routed through the VPN tunnel. Acts as both routing table and access control. Use 0.0.0.0/0 for full tunnel.">
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                        Allowed IPs
                        <span class="text-xs text-text-tertiary">(Comma-separated)</span>
                      </label>
                      </AppTooltip>
                      <button
                        type="button"
                        @click="generateAllowedIPs"
                        class="inline-flex items-center gap-2 rounded-md bg-[var(--teal)] px-3 py-1.5 text-xs font-semibold text-white shadow-sm hover:opacity-90 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--teal)] transition-colors"
                      >
                        <SparklesIcon class="h-4 w-4" />
                        Generate
                      </button>
                    </div>
                    <div class="mt-1">
                      <input
                        v-model="formData.allowed_ips"
                        type="text"
                        class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm font-mono text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                        :placeholder="isOverlayClientInterface && formData.tunnel_type === 'split' ? '10.0.0.0/8, 192.168.0.0/16' : '10.100.10.50/32, fd00::2/128'"
                      />
                    </div>
                    <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">
                      {{ isOverlayClientInterface && formData.tunnel_type === 'split'
                        ? 'Only traffic to these networks goes through VPN exit (client-side AllowedIPs)'
                        : 'IP ranges this peer can access through the tunnel' }}
                    </p>
                  </div>

                  <!-- AmneziaWG per-peer Jc/Jmin/Jmax override (only for
                       AWG-enabled parent interface). Collapsed by default
                       so the form remains identical to pre-AWG for the
                       common case. -->
                  <PeerObfuscationOverrideSection
                    v-if="selectedInterfaceObfuscation && selectedInterfaceObfuscation.obfuscation_enabled"
                    v-model="formData.obfuscation_overrides"
                    :parent-defaults="selectedInterfaceObfuscation.obfuscation_config || {}"
                  />
                  </div>

                  <!-- PAGE 4: Connectivity -->
                  <div v-show="page === 3" class="space-y-4">
                  <!-- Bypass Networks (only for overlay_clients interfaces) -->
                  <BypassNetworkSelector
                    v-if="isOverlayClientInterface"
                    v-model="formData.bypass_networks"
                  />

                  <!-- Excluded Networks (only for overlay_clients interfaces) -->
                  <ExcludedNetworkSelector
                    v-if="isOverlayClientInterface"
                    v-model="formData.excluded_networks"
                    label="Excluded Networks"
                    helpText="Networks excluded from the VPN tunnel. Traffic for these networks uses the client's local gateway instead of the VPN."
                  />

                  <p v-if="!isOverlayClientInterface" class="text-[11.5px] text-[var(--fg-4)] py-2">
                    No connectivity options for this configuration.
                  </p>
                  </div>

                  <!-- Error Message (always visible) -->
                  <div v-if="formError" class="rounded-md bg-[rgba(0,205,171,0.08)] p-4 mt-4">
                    <div class="flex">
                      <ExclamationCircleIcon class="h-5 w-5 text-error-400" aria-hidden="true" />
                      <div class="ml-3">
                        <p class="text-sm text-error-700 dark:text-error-200">{{ formError }}</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Action Buttons -->
                <div class="px-6 py-4 border-t border-border flex items-center justify-between gap-3">
                  <span class="text-[11.5px] font-mono text-[var(--fg-4)]">step {{ page + 1 }} of 4</span>
                  <div class="flex gap-3">
                    <button v-if="page === 0" type="button" @click="$emit('close')" class="btn btn-ghost btn-sm">Cancel</button>
                    <button v-else type="button" @click="page--" class="btn btn-ghost btn-sm">Back</button>
                    <button
                      v-if="page < 3"
                      type="button"
                      @click="page++"
                      class="btn btn-primary btn-sm"
                    >
                      Continue
                    </button>
                    <button
                      v-else
                      type="submit"
                      :disabled="saving || !isFormValid"
                      class="btn btn-primary btn-sm"
                      :style="(saving || !isFormValid) ? 'opacity:.5;cursor:not-allowed' : ''"
                    >
                      <span v-if="saving" class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-solid border-current border-r-transparent"></span>
                      {{ saving ? 'Creating...' : 'Create Peer' }}
                    </button>
                  </div>
                </div>
              </form>

              <!-- Allowed IPs Generator — child of DialogPanel so parent's
                   outside-click check recognises clicks inside as "inside". -->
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
import AppRadioGroup from '@/components/ui/AppRadioGroup.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import { ChevronDownIcon, KeyIcon, ClipboardDocumentIcon, ExclamationCircleIcon, SparklesIcon, ArrowUpTrayIcon, ShieldCheckIcon, ExclamationTriangleIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import PeerTypeSelector from '@/components/peers/PeerTypeSelector.vue'
import AllowedIpsGeneratorModal from '@/components/peers/AllowedIpsGeneratorModal.vue'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import ExcludedNetworkSelector from '@/components/peers/ExcludedNetworkSelector.vue'
import PeerObfuscationOverrideSection from '@/components/peers/PeerObfuscationOverrideSection.vue'
import { apiRequest } from '@/config/api.js'
import { addPeerBypassNetwork, addPeerExcludedNetwork } from '@/services/overlayClientRoutingApi.js'
import { listPeerTemplates } from '@/services/peerTemplatesApi.js'
import AppTooltip from '@/components/ui/AppTooltip.vue'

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

const props = defineProps<{
  open: boolean
  interfaces: WireguardInterface[]
  users: User[]
  defaultInterfaceId?: number | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'created'): void
}>()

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
const formData = ref({
  peer_name: '',
  peer_type: 'other',
  interface_id: '',
  user_id: '',
  public_key: '',
  preshared_key: '',
  wg_interface_ip: '',
  wg_interface_ipv6: '',
  allowed_ips: '',
  tunnel_type: 'full',
  server_networks: '',
  bypass_networks: '',
  excluded_networks: '',
  expires_in_hours: 0, // 0 = permanent
  // VPN Exit Point fields (overlay_providers)
  endpoint: '',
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

const selectedDurationLabel = computed(() => {
  if (!formData.value.expires_in_hours) return 'Permanent (no expiry)'
  const opt = durationOptions.find(o => o.value === formData.value.expires_in_hours)
  return opt ? opt.label : `${formData.value.expires_in_hours} hours`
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

const saving = ref(false)
const formError = ref('')
// Multi-page layout: 0 = Basics, 1 = Options.
const page = ref(0)
const dragOver = ref(false)
const providerConfigFileName = ref('')
const configFileInput = ref<HTMLInputElement | null>(null)

const handleConfigDrop = (event: DragEvent) => {
  dragOver.value = false
  const file = event.dataTransfer?.files?.[0]
  if (file && file.name.endsWith('.conf')) {
    providerConfigFileName.value = file.name
    const reader = new FileReader()
    reader.onload = (e) => {
      parseWireGuardConfig(e.target?.result as string, file.name)
    }
    reader.readAsText(file)
  }
}
const generatedPrivateKey = ref('')
const showAllowedIpsGenerator = ref(false)

// Post-Quantum Safe toggle state (default ON)
// When enabled, the peer is created with an auto-generated 256-bit PSK that
// protects the WireGuard session against Harvest-Now-Decrypt-Later attacks
// via the Noise IKpsk2 handshake's PSK mixing step.
const pqSafeEnabled = ref(true)

// Template state
interface PeerTemplate {
  id: number
  template_name: string
  peer_type?: string
  tunnel_type?: string
  interface_id?: number
  server_networks?: string[]
  peer_networks?: string[]
  dns_servers?: string[]
  allowed_ips?: string[]
}
const templates = ref<PeerTemplate[]>([])
const selectedTemplate = ref<PeerTemplate | null>(null)

// Computed
const selectedInterfaceName = computed(() => {
  if (!formData.value.interface_id) return ''
  const iface = props.interfaces.find(i => i.id === parseInt(formData.value.interface_id))
  return iface?.interface_name || ''
})

// Filter templates by selected interface
const availableTemplates = computed(() => {
  if (!formData.value.interface_id) return templates.value
  return templates.value.filter(t => !t.interface_id || t.interface_id === parseInt(formData.value.interface_id))
})

const selectedUserEmail = computed(() => {
  if (!formData.value.user_id) return ''
  const user = props.users.find(u => u.id === formData.value.user_id)
  return user?.email || ''
})

// Alphabetically sorted entity dropdowns (case-insensitive, A->Z).
const sortedInterfaces = computed(() =>
  [...(props.interfaces ?? [])].sort((a, b) =>
    String(a.interface_name || '').localeCompare(String(b.interface_name || ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

const sortedAvailableTemplates = computed(() =>
  [...(availableTemplates.value ?? [])].sort((a, b) =>
    String(a.template_name || '').localeCompare(String(b.template_name || ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

const sortedUsers = computed(() =>
  [...(props.users ?? [])].sort((a, b) =>
    String(a.email || '').localeCompare(String(b.email || ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

// Check if selected interface is overlay_clients
const isOverlayClientInterface = computed(() => {
  if (!formData.value.interface_id) return false
  const iface = props.interfaces.find(i => i.id === parseInt(formData.value.interface_id))
  return iface?.interface_role === 'overlay_clients'
})

// Check if selected interface is overlay_providers
const isOverlayProviderInterface = computed(() => {
  if (!formData.value.interface_id) return false
  const iface = props.interfaces.find(i => i.id === parseInt(formData.value.interface_id))
  return iface?.interface_role === 'overlay_providers'
})


// Placeholder pattern for detecting incomplete configuration
const placeholderPattern = /(?:insert|your|placeholder|example|xxx|replace|todo|fixme|change_me|edit_this|<.*>|\[.*\])/i

// Validate a WireGuard key (public, private, or preshared)
const validateWireGuardKey = (key: string, keyType: string, required: boolean): string | null => {
  if (!key) {
    return required ? `${keyType} is required` : null
  }

  // Check for placeholder patterns
  if (placeholderPattern.test(key)) {
    return `${keyType} contains placeholder text - please provide a valid WireGuard key`
  }

  // Check length (WireGuard keys are 32 bytes = 44 base64 characters)
  if (key.length !== 44) {
    return `${keyType} must be exactly 44 characters (got ${key.length})`
  }

  // Validate base64 encoding
  try {
    const decoded = atob(key)
    if (decoded.length !== 32) {
      return `${keyType} must decode to 32 bytes`
    }
    // Check for all-zeros key
    if ([...decoded].every(c => c === '\0')) {
      return `${keyType} cannot be all zeros`
    }
  } catch {
    return `${keyType} is not valid base64`
  }

  return null
}

// Computed validation errors for real-time feedback
const validationErrors = computed(() => {
  const errors: Record<string, string> = {}

  // Public key validation (always required)
  const publicKeyError = validateWireGuardKey(formData.value.public_key, 'Public key', true)
  if (publicKeyError) errors.public_key = publicKeyError

  // Preshared key validation (optional)
  if (formData.value.preshared_key) {
    const pskError = validateWireGuardKey(formData.value.preshared_key, 'Preshared key', false)
    if (pskError) errors.preshared_key = pskError
  }

  // Peer name validation
  if (formData.value.peer_name && placeholderPattern.test(formData.value.peer_name)) {
    errors.peer_name = 'Peer name appears to be a placeholder'
  }

  return errors
})

const isFormValid = computed(() => {
  // Basic required fields
  if (!formData.value.interface_id) return false
  if (!formData.value.public_key) return false

  // For overlay_providers: endpoint is required, wg_interface_ip is optional
  // For other interfaces: wg_interface_ip is required
  if (isOverlayProviderInterface.value) {
    if (!formData.value.endpoint) return false
  } else {
    if (!formData.value.wg_interface_ip) return false
  }

  // No validation errors
  return Object.keys(validationErrors.value).length === 0
})

// Watch for interface changes to suggest next available IP
watch(() => formData.value.interface_id, async (newInterfaceId) => {
  if (newInterfaceId) {
    await suggestNextAvailableIP(parseInt(newInterfaceId))
  }
})

// Reset form when modal opens, pre-fill interface if provided
watch(() => props.open, async (isOpen) => {
  if (isOpen) {
    page.value = 0
    resetForm()
    if (props.defaultInterfaceId) {
      formData.value.interface_id = String(props.defaultInterfaceId)
    }
    // PSK generation is fast and independent — fire-and-forget so the field
    // populates quickly even when other init calls are slow
    ensurePQSafeKey()
    await loadTemplates()
    if (formData.value.interface_id) {
      await suggestNextAvailableIP(parseInt(formData.value.interface_id))
    }
  }
})

onMounted(async () => {
  if (props.open) {
    page.value = 0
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

// Methods
// VPN provider .conf file upload handler
const handleProviderConfigUpload = (event: Event) => {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (!file) return
  providerConfigFileName.value = file.name
  const reader = new FileReader()
  reader.onload = (e) => {
    const content = e.target?.result as string
    if (!content) return
    parseWireGuardConfig(content, file.name)
  }
  reader.readAsText(file)
}

const parseWireGuardConfig = (content: string, filename: string) => {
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
      if (key.trim() === 'PrivateKey') {
        formData.value.provider_private_key = value
      }
      if (key.trim() === 'Address') {
        const addrs = value.split(',').map(a => a.trim())
        const ipv4 = addrs.find(a => /^\d+\.\d+\.\d+\.\d+\//.test(a))
        const ipv6 = addrs.find(a => a.includes(':'))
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

  // Extract country code and city from filename (e.g., "at-vie-wg-001.conf")
  const nameMatch = filename.replace(/\.conf$/i, '')
  const ccMatch = nameMatch.match(/^([a-z]{2})[-_]/i)
  if (ccMatch) {
    formData.value.provider_country_code = ccMatch[1].toUpperCase()
  }

  // Derive peer name from filename (uppercase, hyphens)
  const peerName = nameMatch.replace(/\s+/g, '-').replace(/[^a-zA-Z0-9-]/g, '').toUpperCase()
  if (peerName) formData.value.peer_name = peerName

  // Auto-set full tunnel for provider peers
  formData.value.allowed_ips = '0.0.0.0/0, ::/0'
  formData.value.peer_type = 'vpn_exit'
  formData.value.tunnel_type = 'full'
}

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
    allowed_ips: '',
    tunnel_type: 'full',
    server_networks: '',
    bypass_networks: '',
    excluded_networks: '',
    expires_in_hours: 0,
    endpoint: '',
    provider_country_code: '',
    provider_city: '',
    overlay_autostart: true,
    provider_private_key: '',
  }
  generatedPrivateKey.value = ''
  formError.value = ''
  selectedTemplate.value = null
  pqSafeEnabled.value = true
}

const selectInterface = (iface: WireguardInterface) => {
  formData.value.interface_id = iface.id.toString()
  // Auto-set defaults for overlay_providers
  if (iface.interface_role === 'overlay_providers') {
    formData.value.peer_type = 'vpn_exit'
    formData.value.tunnel_type = 'full'
    formData.value.allowed_ips = '0.0.0.0/0, ::/0'
    formData.value.overlay_autostart = true
  }
}

// Template functions
const loadTemplates = async () => {
  try {
    const response = await listPeerTemplates()
    // The API wraps the list as { templates: [...] }; older callers expected
    // .data or a bare array -- handle all three so the selector populates.
    templates.value = response?.templates || response?.data || (Array.isArray(response) ? response : [])
  } catch (error) {
    console.error('Failed to load templates:', error)
    templates.value = []
  }
}

const applyTemplate = (template: PeerTemplate) => {
  selectedTemplate.value = template
  if (template.peer_type) {
    formData.value.peer_type = template.peer_type
  }
  if (template.tunnel_type) {
    formData.value.tunnel_type = template.tunnel_type
  }
  if (template.interface_id) {
    formData.value.interface_id = template.interface_id.toString()
  }
  if (template.allowed_ips && template.allowed_ips.length > 0) {
    formData.value.allowed_ips = template.allowed_ips.join(', ')
  } else if (template.tunnel_type === 'full') {
    formData.value.allowed_ips = '0.0.0.0/0, ::/0'
  }
  if (template.server_networks && template.server_networks.length > 0) {
    formData.value.server_networks = template.server_networks.join(', ')
  }
  if (template.bypass_networks && template.bypass_networks.length > 0) {
    formData.value.bypass_networks = template.bypass_networks.join(', ')
  }
}

const clearTemplate = () => {
  selectedTemplate.value = null
}

const suggestNextAvailableIP = async (interfaceId: number) => {
  try {
    const iface = props.interfaces.find(i => i.id === interfaceId)
    if (!iface) {
      console.warn(`[AddSimplePeer] suggestNextAvailableIP: interface ${interfaceId} not found in props.interfaces`)
      return
    }

    // address can be a string or array — normalize to find IPv4 and IPv6
    const addresses = Array.isArray(iface.address) ? iface.address : [iface.address].filter(Boolean)
    const ipv4Addr = addresses.find((a: string) => /^\d+\.\d+\.\d+\.\d+\//.test(a)) || ''
    const ipv6Addr = (iface as any).address_ipv6 || addresses.find((a: string) => /^[a-fA-F0-9:]+\//.test(a) && a.includes(':')) || ''

    if (!ipv4Addr && !ipv6Addr) {
      // Interface has no Address line in DB — typically happens after a
      // buggy partial PUT erased it. Without an interface address we have
      // no subnet to allocate from. Tell the user instead of failing silent.
      console.warn(`[AddSimplePeer] Interface ${iface.interface_name || interfaceId} has no Address — peer IP must be entered manually`)
      return
    }

    const addressMatch = ipv4Addr.match(/^(\d+\.\d+\.\d+)\.(\d+)\/(\d+)$/)
    if (!addressMatch) {
      console.warn(`[AddSimplePeer] Interface address "${ipv4Addr}" did not match expected IPv4 CIDR format`)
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
  } catch (error) {
    console.error('Failed to suggest IP:', error)
  }
}

const generateKeyPair = async () => {
  try {
    const response = await apiRequest('/api/v1/wireguard/generate-keypair', {
      method: 'POST'
    })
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
    const response = await apiRequest('/api/v1/wireguard/generate-psk', {
      method: 'POST'
    })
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
const handlePqSafeToggle = async () => {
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

const generateAllowedIPs = () => {
  // Open the generator modal
  showAllowedIpsGenerator.value = true
}

const handleAllowedIpsGenerated = (generatedIPs: string) => {
  formData.value.allowed_ips = generatedIPs
  showAllowedIpsGenerator.value = false
}

const handleDialogClose = () => {
  // Only close the parent dialog if the generator modal is not open
  if (!showAllowedIpsGenerator.value) {
    emit('close')
  }
}

const copyPrivateKey = async () => {
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(generatedPrivateKey.value)
    } else {
      // Fallback for HTTP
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
    // Parse allowed_ips string to array
    const allowedIpsArray = formData.value.allowed_ips
      ? formData.value.allowed_ips.split(',').map(ip => ip.trim()).filter(ip => ip)
      : []

    // For overlay_clients with split tunnel: allowed_ips becomes server_networks (client-side AllowedIPs)
    // Server-side allowed_ips will be auto-generated from peer IP
    const isSplitTunnelOverlayClient = isOverlayClientInterface.value && formData.value.tunnel_type === 'split'

    const peerData: Record<string, any> = {
      peer_name: formData.value.peer_name || null,
      peer_type: formData.value.peer_type,
      public_key: formData.value.public_key,
      preshared_key: formData.value.preshared_key || null,
      wg_interface_ip: formData.value.wg_interface_ip || null,
      wg_interface_ipv6: formData.value.wg_interface_ipv6 || null,
      // For split tunnel overlay clients: use peer IP as server-side allowed_ips
      allowed_ips: isSplitTunnelOverlayClient ? [formData.value.wg_interface_ip] : allowedIpsArray,
      user_id: formData.value.user_id || null,
      expires_at: formData.value.expires_in_hours > 0
        ? new Date(Date.now() + formData.value.expires_in_hours * 3600000).toISOString()
        : null,
      tunnel_type: formData.value.tunnel_type,
      persistent_keepalive: 25,
      // Send the plaintext private key under the JSON key the backend
      // expects (`private_key` — the backend encrypts with the agent key
      // before storing). Earlier code sent this under `private_key_encrypted`
      // which the AddPeerRequest struct silently dropped, leaving the DB
      // column empty and breaking config download for every peer created
      // through this modal.
      private_key: generatedPrivateKey.value || null,
      // For overlay_clients split-tunnel: the "Allowed IPs" field value becomes server_networks
      server_networks: isSplitTunnelOverlayClient ? formData.value.allowed_ips : null
    }

    // Add VPN Exit Point fields for overlay_providers interfaces
    if (isOverlayProviderInterface.value) {
      peerData.endpoint = formData.value.endpoint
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

    const response = await apiRequest(
      `/api/interfaces/${formData.value.interface_id}/peers`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(peerData)
      }
    )

    // apiRequest returns parsed JSON directly (not a Response object)
    if (response && response.success !== false) {
      const peerId = response?.id || response?.peer_id || response?.peer?.id

      // Save bypass networks for overlay_clients interfaces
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

      // Save excluded networks for overlay_clients interfaces
      if (isOverlayClientInterface.value && formData.value.excluded_networks && peerId) {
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

<style scoped>
.tabs2 { display: inline-flex; gap: 4px; padding: 4px; border: 1px solid var(--line-2); border-radius: 12px; background: var(--surface-2); margin-bottom: 18px; flex-wrap: wrap; }
.tabs2 button { font-family: var(--sans); font-size: 13px; font-weight: 600; color: var(--fg-3); background: transparent; border: 0; border-radius: 9px; padding: 8px 16px; cursor: pointer; transition: .2s; }
.tabs2 button:hover { color: var(--fg); }
.tabs2 button.active { color: #04231d; background: var(--teal); }
</style>

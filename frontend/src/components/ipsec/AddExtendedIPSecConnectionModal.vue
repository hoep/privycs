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
            <DialogPanel class="relative transform rounded-2xl bg-surface border border-border text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-3xl">
              <!-- Header -->
              <div class="px-6 py-4 border-b border-border">
                <div class="flex items-start justify-between">
                  <div>
                    <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ IPSEC CONNECTION ]</div>
                    <DialogTitle as="h3" class="text-lg font-semibold text-text">
                      Add IPSec Connection (Extended)
                    </DialogTitle>
                    <p class="mt-1 text-sm" style="color:var(--fg-3)">Full configuration options for IPSec/IKEv2 connection</p>
                  </div>
                  <button
                    type="button"
                    class="rounded-[8px] focus:outline-none focus:ring-2 focus:ring-[var(--teal)]"
                    style="color:var(--fg-3)"
                    @click="handleClose"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <form @submit.prevent="saveConnection">
                <div class="px-6 pt-5">
                  <div class="tabs2">
                    <button type="button" :class="{ active: page === 0 }" @click="page = 0">Basic &amp; Identity</button>
                    <button type="button" :class="{ active: page === 1 }" @click="page = 1">Network &amp; Auth</button>
                    <button type="button" :class="{ active: page === 2 }" @click="page = 2">Options</button>
                    <button type="button" :class="{ active: page === 3 }" @click="page = 3">Connectivity</button>
                  </div>
                </div>
                <div class="px-6 pb-5 max-h-[75vh] overflow-y-auto">
                  <div v-show="page === 0" class="space-y-4">
                  <!-- Template-First Mode: Select Template First -->
                  <div v-if="isTemplateFirstMode && templates.length > 0" class="p-4 rounded-lg bg-[rgba(0,205,171,0.08)] border border-[var(--teal)]">
                    <label class="block text-sm font-medium text-[var(--teal)]">
                      Select Template <span class="text-error-500">*</span>
                    </label>
                    <p class="text-xs text-[var(--teal)] mb-3">Choose a template to auto-fill configuration</p>
                    <Menu as="div" class="relative">
                      <MenuButton class="relative w-full cursor-pointer rounded-[10px] border-2 border-[var(--teal)] bg-[var(--surface-2)] py-2.5 pl-3.5 pr-10 text-left text-sm text-text focus:outline-none focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]">
                        <span class="block truncate">{{ selectedTemplate ? selectedTemplate.template_name : 'Select a template to start' }}</span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                          <ChevronDownIcon class="h-5 w-5 text-[var(--teal)]" />
                        </span>
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                        <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                          <MenuItem v-for="template in sortedTemplates" :key="template.id" v-slot="{ active }">
                            <button
                              type="button"
                              @click="applyTemplateAndExitFirstMode(template)"
                              :class="[active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']"
                            >
                              <span class="block truncate font-medium">{{ template.template_name }}</span>
                              <span class="block truncate text-xs" :class="active ? 'text-[var(--teal)]' : 'text-text-secondary'">
                                {{ getTemplateTypeLabel(template.template_type) }} - {{ getAuthMethodLabel(template.auth_method) }}
                              </span>
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>

                  <!-- No templates available in template-first mode -->
                  <div v-else-if="isTemplateFirstMode && templates.length === 0" class="p-4 rounded-lg bg-warning-50 dark:bg-warning-900/20 border border-warning-200 dark:border-warning-800 text-center">
                    <p class="text-sm text-warning-700 dark:text-warning-300">No IPSec templates available</p>
                    <p class="text-xs text-warning-600 dark:text-warning-400 mt-1">Create a template first or continue with manual configuration</p>
                    <button type="button" @click="isTemplateFirstMode = false" class="mt-2 text-xs text-[var(--teal)] hover:text-[var(--teal)]">
                      Continue without template
                    </button>
                  </div>

                  <!-- Interface Selection -->
                  <div>
                    <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                      IPSec Interface <span class="text-error-500">*</span>
                    </label>
                    <div class="mt-1">
                      <Menu as="div" class="relative">
                        <MenuButton class="relative w-full cursor-pointer rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] py-2.5 pl-3.5 pr-10 text-left text-sm text-text focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]">
                          <span v-if="selectedInterface" class="flex items-center">
                            <span class="truncate">{{ selectedInterface.interface_name }}</span>
                            <span class="ml-2 text-text-secondary text-xs">({{ selectedInterface.agent_id }})</span>
                          </span>
                          <span v-else class="text-text-tertiary">Select an interface...</span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                            <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                          </span>
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                          <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                            <MenuItem v-if="interfaces.length === 0" disabled>
                              <div class="px-4 py-2 text-sm text-text-secondary">No IPSec interfaces available</div>
                            </MenuItem>
                            <MenuItem v-for="iface in sortedInterfaces" :key="iface.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="selectInterface(iface)"
                                :class="[
                                  active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text',
                                  'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                                ]"
                              >
                                <div class="flex items-center justify-between">
                                  <span class="truncate">{{ iface.interface_name }}</span>
                                  <span :class="[active ? 'text-[var(--teal)]' : 'text-text-tertiary', 'text-xs ml-2']">
                                    {{ iface.agent_id }}
                                  </span>
                                </div>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                    <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">The IPSec interface to add this connection to</p>
                  </div>

                  <!-- Optional Template Selector (manual mode) -->
                  <div v-if="!isTemplateFirstMode && availableTemplates.length > 0">
                    <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                      Use Template <span class="text-xs text-text-tertiary">(Optional)</span>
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
                                  {{ getTemplateTypeLabel(template.template_type) }} - {{ getAuthMethodLabel(template.auth_method) }}
                                </span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                  </div>

                  <!-- Template Info Badge -->
                  <div v-if="selectedTemplate" class="p-3 rounded-lg bg-[rgba(0,205,171,0.08)] border border-[var(--teal)]">
                    <div class="flex items-center justify-between">
                      <div>
                        <div class="flex items-center gap-2">
                          <span class="text-sm font-medium text-[var(--teal)]">{{ selectedTemplate.template_name }}</span>
                          <span class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium bg-[rgba(0,205,171,0.12)] text-[var(--teal)]">
                            {{ getTemplateTypeLabel(selectedTemplate.template_type) }}
                          </span>
                          <span class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium bg-surface-secondary text-text-secondary">
                            {{ getAuthMethodLabel(selectedTemplate.auth_method) }}
                          </span>
                        </div>
                        <p v-if="selectedTemplate.description" class="text-xs text-[var(--teal)] mt-1">{{ selectedTemplate.description }}</p>
                      </div>
                      <button type="button" @click="clearTemplate" class="text-[var(--teal)] hover:text-[var(--teal)]">
                        <XMarkIcon class="h-4 w-4" />
                      </button>
                    </div>
                  </div>

                  <!-- Connection Name -->
                  <div>
                    <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
                      Connection Name <span class="text-error-500">*</span>
                    </label>
                    <div class="mt-1">
                      <input
                        v-model="formData.connection_name"
                        type="text"
                        required
                        placeholder="site-to-site-office"
                        class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                      />
                    </div>
                    <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Unique name for this IPSec connection (Child SA)</p>
                  </div>

                  <!-- Remote ID (IKE identity) -->
                  <div>
                    <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Remote ID</label>
                    <div class="mt-1">
                      <input
                        v-model="formData.remote_id"
                        type="text"
                        placeholder="remote@example.com"
                        class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                      />
                    </div>
                    <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">IKE identity of the remote peer</p>
                  </div>
                  </div>

                  <div v-show="page === 1" class="space-y-4">
                  <!-- Remote Address -->
                  <div>
                    <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Remote Address</label>
                    <div class="mt-1">
                      <input
                        v-model="formData.remote_address"
                        type="text"
                        :placeholder="selectedTemplate?.template_type === 'roadwarrior' ? '%any' : '203.0.113.1'"
                        class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                      />
                    </div>
                    <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">IP address or hostname of remote peer (%any for roadwarrior)</p>
                  </div>

                  <!-- User Assignment -->
                  <div>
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
                                :class="[active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left italic']"
                              >
                                No user assigned
                              </button>
                            </MenuItem>
                            <MenuItem v-for="user in sortedUsers" :key="user.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="formData.user_id = user.id"
                                :class="[active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']"
                              >
                                <span class="block truncate">{{ user.email }}</span>
                                <span v-if="user.full_name" class="block truncate text-xs" :class="active ? 'text-[var(--teal)]' : 'text-text-secondary'">{{ user.full_name }}</span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                  </div>

                  <!-- Certificate Selection (shown when auth_method requires certs) -->
                  <div v-if="showCertificateSelector" class="space-y-4 rounded-lg bg-surface-secondary p-4">
                    <h4 class="text-sm font-semibold text-text">Certificate Authentication</h4>
                    <p class="text-xs text-text-secondary -mt-2">
                      Template uses {{ getAuthMethodLabel(selectedTemplate?.auth_method) }} - select a client certificate
                    </p>

                    <div>
                      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Client Certificate</label>
                      <div class="mt-1">
                        <Menu as="div" class="relative">
                          <MenuButton class="relative w-full cursor-pointer rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] py-2.5 pl-3.5 pr-10 text-left text-sm text-text focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]">
                            <span class="block truncate">{{ selectedCertificateLabel }}</span>
                            <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                              <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                            </span>
                          </MenuButton>
                          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                            <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                              <MenuItem v-slot="{ active }">
                                <button
                                  type="button"
                                  @click="formData.certificate_id = ''"
                                  :class="[active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left italic']"
                                >
                                  Auto-detect (use interface CA)
                                </button>
                              </MenuItem>
                              <MenuItem v-for="cert in sortedAvailableCertificates" :key="cert.id" v-slot="{ active }">
                                <button
                                  type="button"
                                  @click="formData.certificate_id = cert.id"
                                  :class="[active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text', 'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left']"
                                >
                                  <span class="block truncate">{{ cert.common_name || cert.subject }}</span>
                                  <span class="block truncate text-xs" :class="active ? 'text-[var(--teal)]' : 'text-text-secondary'">
                                    CA: {{ cert.ca_name || 'Unknown' }} | Expires: {{ formatDate(cert.not_after) }}
                                  </span>
                                </button>
                              </MenuItem>
                              <MenuItem v-if="availableCertificates.length === 0" disabled>
                                <div class="px-4 py-2 text-sm text-text-secondary">No client certificates available</div>
                              </MenuItem>
                            </MenuItems>
                          </transition>
                        </Menu>
                      </div>
                    </div>
                  </div>

                  </div>

                  <div v-show="page === 2" class="space-y-4">
                  <!-- Access Duration -->
                  <div>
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
                    <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Connection will be automatically terminated after this duration</p>
                  </div>
                  </div>

                  <!-- PAGE 4: Connectivity -->
                  <div v-show="page === 3" class="space-y-4">
                  <!-- Traffic Selectors -->
                  <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <div>
                      <AppTooltip text="IPSec traffic selectors define which network traffic enters the tunnel. Format: CIDR notation (e.g., 10.0.0.0/8)."><label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Traffic Selectors (Local)</label></AppTooltip>
                      <div class="mt-1">
                        <input
                          v-model="formData.local_ts"
                          type="text"
                          placeholder="10.0.0.0/24, 192.168.1.0/24"
                          class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                        />
                      </div>
                      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Local subnets (comma-separated CIDR)</p>
                    </div>

                    <div>
                      <AppTooltip text="IPSec traffic selectors define which network traffic enters the tunnel. Format: CIDR notation (e.g., 10.0.0.0/8)."><label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">Traffic Selectors (Remote)</label></AppTooltip>
                      <div class="mt-1">
                        <input
                          v-model="formData.remote_ts"
                          type="text"
                          placeholder="10.1.0.0/24, 172.16.0.0/16"
                          class="w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text placeholder:text-[var(--fg-4)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]"
                        />
                      </div>
                      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">Remote subnets (comma-separated CIDR)</p>
                    </div>
                  </div>

                  <!-- Bypass Networks (server-side: route via LAN interface) -->
                  <div v-if="isOverlayClientInterface" class="p-4 rounded-lg border border-warning-200 dark:border-warning-700 bg-[rgba(0,205,171,0.08)]">
                    <BypassNetworkSelector v-model="formData.bypass_networks" />
                  </div>

                  <!-- Excluded Networks (client-side: bypass VPN entirely) -->
                  <div v-if="isOverlayClientInterface" class="p-4 rounded-lg border border-error-200 dark:border-error-700 bg-error-50 dark:bg-error-900/10">
                    <ExcludedNetworkSelector
                      v-model="formData.excluded_networks"
                      label="Excluded Networks"
                      helpText="Networks that bypass the VPN tunnel entirely. The client routes these via its local network instead of through the VPN."
                    />
                  </div>

                  <p v-if="!isOverlayClientInterface" class="text-[11.5px] text-[var(--fg-4)] py-2">No connectivity options for this configuration.</p>
                  </div>

                  <!-- Error Message (always visible) -->
                  <div v-if="errorMessage" class="rounded-md bg-error-50 dark:bg-error-900/20 p-4 mt-4">
                    <div class="flex">
                      <ExclamationCircleIcon class="h-5 w-5 text-error-400" />
                      <div class="ml-3">
                        <p class="text-sm text-error-700 dark:text-error-400">{{ errorMessage }}</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Action Buttons -->
                <div class="px-6 py-4 border-t border-border flex items-center justify-between gap-3">
                  <span class="text-[11.5px] font-mono text-[var(--fg-4)]">step {{ page + 1 }} of 4</span>
                  <div class="flex gap-3">
                    <button v-if="page === 0" type="button" @click="handleClose" class="btn btn-ghost btn-sm">Cancel</button>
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
                      :disabled="isSubmitting || !isFormValid"
                      class="btn btn-primary btn-sm"
                      :style="(isSubmitting || !isFormValid) ? 'opacity:.5;cursor:not-allowed' : ''"
                    >
                      <ArrowPathIcon v-if="isSubmitting" class="h-4 w-4 mr-2 animate-spin" />
                      {{ isSubmitting ? 'Creating...' : 'Create Connection' }}
                    </button>
                  </div>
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
import { ref, computed, watch, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import { XMarkIcon, ChevronDownIcon, ArrowPathIcon, ExclamationCircleIcon } from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import { apiRequest } from '@/config/api'
import { listIPSecTemplates, TEMPLATE_TYPES, AUTH_METHODS } from '@/services/ipsecTemplatesApi'
import { getIPSecCAs, getIPSecCertificates, addIPSecBypassNetwork } from '@/services/ipsecApi'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import ExcludedNetworkSelector from '@/components/peers/ExcludedNetworkSelector.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  users: {
    type: Array,
    default: () => []
  },
  templateFirstMode: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['close', 'created'])

const { showToast } = useToast()

// State
const isSubmitting = ref(false)
const errorMessage = ref('')
// Multi-page layout: 0 = Basic & Identity, 1 = Network & Auth, 2 = Options.
const page = ref(0)
const interfaces = ref([])
const selectedInterface = ref(null)
const isTemplateFirstMode = ref(false)

// Template state
const templates = ref([])
const selectedTemplate = ref(null)

// Certificate state
const cas = ref([])
const certificates = ref([])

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

// Form state
const formData = ref({
  connection_name: '',
  remote_id: '',
  remote_address: '',
  local_ts: '',
  remote_ts: '',
  user_id: '',
  certificate_id: '',
  bypass_networks: '',
  excluded_networks: '',
  expires_in_hours: 0,
})

// Computed
const isFormValid = computed(() => {
  return selectedInterface.value && formData.value.connection_name.trim()
})

const isOverlayClientInterface = computed(() => {
  if (!selectedInterface.value) return false
  return selectedInterface.value.interface_role === 'overlay_clients'
})

const selectedUserEmail = computed(() => {
  if (!formData.value.user_id) return ''
  const user = props.users.find(u => u.id === formData.value.user_id)
  return user?.email || ''
})

const availableTemplates = computed(() => {
  if (!selectedInterface.value) return templates.value
  return templates.value.filter(t =>
    !t.interface_id || t.interface_id === selectedInterface.value.id
  )
})

const showCertificateSelector = computed(() => {
  if (!selectedTemplate.value) return false
  const method = selectedTemplate.value.auth_method
  return method === 'pubkey' || method === 'eap-tls'
})

const selectedCertificateLabel = computed(() => {
  if (!formData.value.certificate_id) return 'Auto-detect (use interface CA)'
  const cert = availableCertificates.value.find(c => c.id === formData.value.certificate_id)
  return cert ? (cert.common_name || cert.subject) : 'Auto-detect (use interface CA)'
})

const availableCertificates = computed(() => {
  return certificates.value.filter(c => c.type === 'client' && c.status !== 'revoked')
})

// Alphabetically-sorted copies of the entity dropdown collections (A->Z,
// case-insensitive). Each sorts by the same expression shown as the label.
const sortByLabel = (arr, labelFn) =>
  [...(arr ?? [])].sort((a, b) =>
    String(labelFn(a)).localeCompare(String(labelFn(b)), undefined, { sensitivity: 'base', numeric: true })
  )

const sortedTemplates = computed(() => sortByLabel(templates.value, t => t.template_name))
const sortedInterfaces = computed(() => sortByLabel(interfaces.value, i => i.interface_name))
const sortedAvailableTemplates = computed(() => sortByLabel(availableTemplates.value, t => t.template_name))
const sortedUsers = computed(() => sortByLabel(props.users, u => u.email))
const sortedAvailableCertificates = computed(() => sortByLabel(availableCertificates.value, c => c.common_name || c.subject))

// Methods
const getTemplateTypeLabel = (type) => {
  const found = TEMPLATE_TYPES.find(t => t.value === type)
  return found ? found.label : type || 'Custom'
}

const getAuthMethodLabel = (method) => {
  const found = AUTH_METHODS.find(m => m.value === method)
  return found ? found.label : method || 'PSK'
}

const formatDate = (dateStr) => {
  if (!dateStr) return 'N/A'
  try {
    return new Date(dateStr).toLocaleDateString()
  } catch {
    return dateStr
  }
}

const selectInterface = (iface) => {
  selectedInterface.value = iface
}

const loadData = async () => {
  await Promise.all([
    fetchInterfaces(),
    fetchTemplates()
  ])
}

const fetchInterfaces = async () => {
  try {
    const data = await apiRequest('/api/v1/ipsec/interfaces')
    interfaces.value = data.interfaces || data || []
  } catch (err) {
    console.error('Failed to fetch IPSec interfaces:', err)
    interfaces.value = []
  }
}

const fetchTemplates = async () => {
  try {
    const response = await listIPSecTemplates()
    templates.value = response?.templates || response || []
  } catch (err) {
    console.error('Failed to fetch IPSec templates:', err)
    templates.value = []
  }
}

const loadCertificates = async () => {
  try {
    const caData = await getIPSecCAs()
    cas.value = caData?.cas || caData || []

    const allCerts = []
    for (const ca of cas.value) {
      try {
        const certData = await getIPSecCertificates(ca.id)
        const certs = certData?.certificates || certData || []
        certs.forEach(c => { c.ca_name = ca.name || ca.common_name })
        allCerts.push(...certs)
      } catch (err) {
        console.error(`Failed to fetch certs for CA ${ca.id}:`, err)
      }
    }
    certificates.value = allCerts
  } catch (err) {
    console.error('Failed to fetch CAs:', err)
    cas.value = []
    certificates.value = []
  }
}

const applyTemplateAndExitFirstMode = (template) => {
  applyTemplate(template)
  isTemplateFirstMode.value = false
}

const applyTemplate = (template) => {
  selectedTemplate.value = template

  // Auto-select interface if template specifies one
  if (template.interface_id) {
    const iface = interfaces.value.find(i => i.id === template.interface_id)
    if (iface) {
      selectedInterface.value = iface
    }
  }

  // Map traffic selectors
  if (template.local_ts?.length) {
    formData.value.local_ts = template.local_ts.join(', ')
  }
  if (template.remote_ts?.length) {
    formData.value.remote_ts = template.remote_ts.join(', ')
  }

  // Smart defaults by template type
  if (template.template_type === 'roadwarrior') {
    if (!formData.value.remote_address) {
      formData.value.remote_address = '%any'
    }
    if (!formData.value.remote_ts) {
      formData.value.remote_ts = '0.0.0.0/0'
    }
  }

  // Map bypass networks from template
  if (template.bypass_networks?.length) {
    formData.value.bypass_networks = Array.isArray(template.bypass_networks)
      ? template.bypass_networks.join(', ')
      : template.bypass_networks
  }

  // Lazy-load certificates if auth method requires them
  if (template.auth_method === 'pubkey' || template.auth_method === 'eap-tls') {
    loadCertificates()
  }
}

const clearTemplate = () => {
  selectedTemplate.value = null
  formData.value.certificate_id = ''
}

const resetForm = () => {
  formData.value = {
    connection_name: '',
    remote_id: '',
    remote_address: '',
    local_ts: '',
    remote_ts: '',
    user_id: '',
    certificate_id: '',
    bypass_networks: '',
    excluded_networks: '',
    expires_in_hours: 0,
  }
  selectedInterface.value = null
  selectedTemplate.value = null
  errorMessage.value = ''
  isSubmitting.value = false
  certificates.value = []
  cas.value = []
}

const handleClose = () => {
  resetForm()
  emit('close')
}

const saveConnection = async () => {
  if (!isFormValid.value) return

  isSubmitting.value = true
  errorMessage.value = ''

  try {
    const localTs = formData.value.local_ts
      ? formData.value.local_ts.split(',').map(s => s.trim()).filter(s => s)
      : []
    const remoteTs = formData.value.remote_ts
      ? formData.value.remote_ts.split(',').map(s => s.trim()).filter(s => s)
      : []

    const payload = {
      connection_name: formData.value.connection_name.trim(),
      remote_id: formData.value.remote_id.trim() || null,
      remote_address: formData.value.remote_address.trim() || null,
      local_ts: localTs.length > 0 ? localTs : null,
      remote_ts: remoteTs.length > 0 ? remoteTs : null,
      user_id: formData.value.user_id || null,
      expires_at: formData.value.expires_in_hours > 0
        ? new Date(Date.now() + formData.value.expires_in_hours * 3600000).toISOString()
        : null,
      remote_cert_id: formData.value.certificate_id ? parseInt(formData.value.certificate_id) : null
    }

    const response = await apiRequest(
      `/api/v1/ipsec/interfaces/${selectedInterface.value.id}/connections`,
      {
        method: 'POST',
        body: JSON.stringify(payload)
      }
    )

    const connectionId = response?.id || response?.connection_id

    // Add bypass networks (server-side: route via LAN interface) after connection creation
    if (isOverlayClientInterface.value && formData.value.bypass_networks) {
      const bypassNetworks = formData.value.bypass_networks
        .split(',')
        .map(n => n.trim())
        .filter(n => n)

      if (connectionId && bypassNetworks.length > 0) {
        for (const network of bypassNetworks) {
          try {
            await addIPSecBypassNetwork(connectionId, { network }, 'bypass')
          } catch (error) {
            console.error('Failed to add bypass network:', network, error)
          }
        }
      }
    }

    // Add excluded networks (client-side: bypass VPN entirely) after connection creation
    if (isOverlayClientInterface.value && formData.value.excluded_networks) {
      const excludedNetworks = formData.value.excluded_networks
        .split(',')
        .map(n => n.trim())
        .filter(n => n)

      if (connectionId && excludedNetworks.length > 0) {
        for (const network of excludedNetworks) {
          try {
            await addIPSecBypassNetwork(connectionId, { network }, 'excluded')
          } catch (error) {
            console.error('Failed to add excluded network:', network, error)
          }
        }
      }
    }

    showToast(`IPSec connection "${formData.value.connection_name}" created successfully`, 'success')
    emit('created')
    handleClose()
  } catch (err) {
    console.error('Failed to create IPSec connection:', err)
    errorMessage.value = err.message || 'Failed to create IPSec connection'
    showToast(errorMessage.value, 'error')
  } finally {
    isSubmitting.value = false
  }
}

// Watchers
watch(() => props.open, async (isOpen) => {
  if (isOpen) {
    page.value = 0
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
</script>

<style scoped>
.tabs2 { display: inline-flex; gap: 4px; padding: 4px; border: 1px solid var(--line-2); border-radius: 12px; background: var(--surface-2); margin-bottom: 18px; flex-wrap: wrap; }
.tabs2 button { font-family: var(--sans); font-size: 13px; font-weight: 600; color: var(--fg-3); background: transparent; border: 0; border-radius: 9px; padding: 8px 16px; cursor: pointer; transition: .2s; }
.tabs2 button:hover { color: var(--fg); }
.tabs2 button.active { color: #04231d; background: var(--teal); }
</style>

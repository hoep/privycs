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
                <AppTooltip text="Move up">
                <button
                  @click="moveSuffix(index, -1)"
                  :disabled="index === 0"
                  class="p-0.5 rounded hover:bg-surface-tertiary disabled:opacity-25 disabled:cursor-not-allowed text-text-tertiary hover:text-text transition-colors"
                 
                >
                  <ChevronUpIcon class="h-3.5 w-3.5" />
                </button>
                </AppTooltip>
                <AppTooltip text="Move down">
                <button
                  @click="moveSuffix(index, 1)"
                  :disabled="index === config.domain_suffixes.length - 1"
                  class="p-0.5 rounded hover:bg-surface-tertiary disabled:opacity-25 disabled:cursor-not-allowed text-text-tertiary hover:text-text transition-colors"
                 
                >
                  <ChevronDownIcon class="h-3.5 w-3.5" />
                </button>
                </AppTooltip>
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
                    <AppTooltip text="Move up">
                    <button
                      @click="moveRecord(index, -1)"
                      :disabled="index === 0"
                      class="p-1 rounded-md text-text-tertiary hover:text-text hover:bg-surface-tertiary disabled:opacity-25 disabled:cursor-not-allowed transition-colors"
                     
                    >
                      <ChevronUpIcon class="h-4 w-4" />
                    </button>
                    </AppTooltip>
                    <!-- Move down -->
                    <AppTooltip text="Move down">
                    <button
                      @click="moveRecord(index, 1)"
                      :disabled="index === config.internal_dns_records.length - 1"
                      class="p-1 rounded-md text-text-tertiary hover:text-text hover:bg-surface-tertiary disabled:opacity-25 disabled:cursor-not-allowed transition-colors"
                     
                    >
                      <ChevronDownIcon class="h-4 w-4" />
                    </button>
                    </AppTooltip>
                    <!-- Remove -->
                    <AppTooltip text="Remove record">
                    <button
                      @click="removeRecord(index)"
                      class="p-1 rounded-md text-text-tertiary hover:text-error-600 dark:hover:text-error-400 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors"
                     
                    >
                      <TrashIcon class="h-4 w-4" />
                    </button>
                    </AppTooltip>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
          <div class="px-6 py-4 border-t border-border">
            <div class="flex items-center justify-between">
              <span class="text-sm text-text-secondary">
                {{ config.internal_dns_records.length }} item(s)
              </span>
            </div>
          </div>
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
                config.upstream_forward_enabled ? 'bg-primary-600' : 'bg-surface-hover dark:bg-surface-hover',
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

      <!-- SSL Trust Packages Section -->
      <div class="border border-border rounded-xl overflow-hidden">
        <div class="bg-surface-secondary px-6 py-4 border-b border-border">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
              <ShieldCheckIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
            </div>
            <div>
              <h3 class="text-lg font-semibold text-text">SSL Trust Packages</h3>
              <p class="text-sm text-text-tertiary">Download platform-specific installers to trust the Privycs Web CA certificate for HTTPS access to internal domains</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-4 space-y-4">
          <!-- CA Status -->
          <div v-if="webCAStatus" class="flex items-start gap-3 p-3 rounded-lg bg-primary-50 dark:bg-primary-900/20 border border-primary-200 dark:border-primary-800">
            <CheckCircleIcon class="h-5 w-5 text-primary-600 dark:text-primary-400 flex-shrink-0 mt-0.5" />
            <div class="text-sm">
              <p class="font-medium text-primary-800 dark:text-primary-200">{{ webCAStatus.common_name }}</p>
              <p class="text-primary-600 dark:text-primary-400 mt-0.5">
                Key: {{ webCAStatus.key_type?.toUpperCase() }} |
                Expires: {{ formatDate(webCAStatus.expires_at) }} |
                Certs issued: {{ webCAStatus.serial_counter }}
              </p>
              <p class="text-primary-500 dark:text-primary-500 mt-0.5 font-mono text-xs truncate" :title="webCAStatus.fingerprint_sha256">
                SHA-256: {{ webCAStatus.fingerprint_sha256 }}
              </p>
            </div>
          </div>
          <div v-else-if="!isLoadingCA" class="flex items-start gap-3 p-3 rounded-lg bg-surface-secondary border border-border">
            <ExclamationTriangleIcon class="h-5 w-5 text-text-tertiary flex-shrink-0 mt-0.5" />
            <p class="text-sm text-text-secondary">No Web CA exists yet. Save DNS settings to auto-generate the CA and SSL certificates.</p>
          </div>

          <!-- Download Buttons Grid -->
          <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3">
            <button
              @click="downloadTrustPackage('ios')"
              class="flex flex-col items-center gap-2 rounded-lg border border-border p-4 hover:bg-surface-secondary hover:border-[var(--line-teal)] hover:border-[var(--line-teal)] transition-colors group"
            >
              <svg class="h-8 w-8 text-text-secondary group-hover:text-[var(--teal)] dark:group-hover:text-[var(--teal)] transition-colors" viewBox="0 0 24 24" fill="currentColor">
                <path d="M18.71 19.5c-.83 1.24-1.71 2.45-3.05 2.47-1.34.03-1.77-.79-3.29-.79-1.53 0-2 .77-3.27.82-1.31.05-2.3-1.32-3.14-2.53C4.25 17 2.94 12.45 4.7 9.39c.87-1.52 2.43-2.48 4.12-2.51 1.28-.02 2.5.87 3.29.87.78 0 2.26-1.07 3.8-.91.65.03 2.47.26 3.64 1.98-.09.06-2.17 1.28-2.15 3.81.03 3.02 2.65 4.03 2.68 4.04-.03.07-.42 1.44-1.38 2.83M13 3.5c.73-.83 1.94-1.46 2.94-1.5.13 1.17-.34 2.35-1.04 3.19-.69.85-1.83 1.51-2.95 1.42-.15-1.15.41-2.35 1.05-3.11z"/>
              </svg>
              <span class="text-xs font-medium text-text-secondary group-hover:text-text transition-colors">iOS / macOS</span>
              <span class="text-[10px] text-text-tertiary">.mobileconfig</span>
            </button>

            <button
              @click="downloadTrustPackage('windows')"
              class="flex flex-col items-center gap-2 rounded-lg border border-border p-4 hover:bg-surface-secondary hover:border-[var(--line-teal)] hover:border-[var(--line-teal)] transition-colors group"
            >
              <svg class="h-8 w-8 text-text-secondary group-hover:text-[var(--teal)] dark:group-hover:text-[var(--teal)] transition-colors" viewBox="0 0 24 24" fill="currentColor">
                <path d="M0 3.449L9.75 2.1v9.451H0m10.949-9.602L24 0v11.4H10.949M0 12.6h9.75v9.451L0 20.699M10.949 12.6H24V24l-12.9-1.801"/>
              </svg>
              <span class="text-xs font-medium text-text-secondary group-hover:text-text transition-colors">Windows</span>
              <span class="text-[10px] text-text-tertiary">.cmd</span>
            </button>

            <button
              @click="downloadTrustPackage('linux')"
              class="flex flex-col items-center gap-2 rounded-lg border border-border p-4 hover:bg-surface-secondary hover:border-[var(--line-teal)] hover:border-[var(--line-teal)] transition-colors group"
            >
              <svg class="h-8 w-8 text-text-secondary group-hover:text-[var(--teal)] dark:group-hover:text-[var(--teal)] transition-colors" viewBox="0 0 24 24" fill="currentColor">
                <path d="M12.504 0c-.155 0-.315.008-.48.021-4.226.333-3.105 4.807-3.17 6.298-.076 1.092-.3 1.953-1.05 3.02-.885 1.051-2.127 2.75-2.716 4.521-.278.832-.41 1.684-.287 2.489a.424.424 0 00-.11.135c-.26.268-.45.6-.663.839-.199.199-.485.267-.797.4-.313.136-.658.269-.864.68-.09.189-.136.394-.132.602 0 .199.027.4.055.536.058.399.116.728.04.97-.249.68-.28 1.145-.106 1.484.174.334.535.47.94.601.81.2 1.91.135 2.774.6.926.466 1.866.67 2.616.47.526-.116.97-.464 1.208-.946.587-.003 1.23-.269 2.26-.334.699-.058 1.574.267 2.577.2.025.134.063.198.114.333l.003.003c.391.778 1.113 1.368 1.884 1.43.868.074 1.68-.535 1.94-1.268a2.142 2.142 0 00.087-.326c.199.045.381.064.524.041a.526.526 0 00.408-.329c.04-.125.072-.29.072-.479 0-.194-.032-.403-.096-.612-.156-.546-.483-1.17-.816-1.697-.162-.268-.337-.503-.457-.696-.07-.107-.137-.2-.18-.285-.04-.073-.073-.146-.073-.221 0-.129.021-.27.045-.385.055-.333.095-.672.022-1.028-.075-.334-.286-.675-.63-.892-.143-.085-.252-.138-.321-.167-.184-.068-.317-.13-.543-.244-.399-.201-.688-.41-1.005-.7-.33-.316-.64-.64-.949-.927-.308-.283-.612-.539-.907-.713-.368-.201-.722-.34-1.107-.437.076-.248.076-.497.061-.745.016-.397.016-.802.016-1.218 0-.268-.018-.55-.076-.824-.075-.373-.247-.737-.49-.963a1.284 1.284 0 00-.367-.27c.036-.04.075-.08.116-.12.869-.879 1.447-1.876 1.762-2.999.361-1.298.395-2.836-.02-4.555C15.68.87 14.17.03 12.504 0z"/>
              </svg>
              <span class="text-xs font-medium text-text-secondary group-hover:text-text transition-colors">Linux</span>
              <span class="text-[10px] text-text-tertiary">.sh</span>
            </button>

            <button
              @click="downloadTrustPackage('android')"
              class="flex flex-col items-center gap-2 rounded-lg border border-border p-4 hover:bg-surface-secondary hover:border-[var(--line-teal)] hover:border-[var(--line-teal)] transition-colors group"
            >
              <svg class="h-8 w-8 text-text-secondary group-hover:text-[var(--teal)] dark:group-hover:text-[var(--teal)] transition-colors" viewBox="0 0 24 24" fill="currentColor">
                <path d="M17.523 15.341a.85.85 0 01-.849-.849.85.85 0 01.849-.849.85.85 0 01.849.849.85.85 0 01-.849.849m-11.046 0a.85.85 0 01-.849-.849.85.85 0 01.849-.849.85.85 0 01.849.849.85.85 0 01-.849.849m11.4-6.02l2.009-3.48a.42.42 0 00-.153-.571.42.42 0 00-.571.153l-2.036 3.527A12.286 12.286 0 0012 7.594a12.29 12.29 0 00-5.126 1.356L4.838 5.423a.42.42 0 00-.571-.153.42.42 0 00-.153.571l2.009 3.48C2.559 11.428 0 15.455 0 20.045h24c0-4.59-2.559-8.617-6.123-10.724"/>
              </svg>
              <span class="text-xs font-medium text-text-secondary group-hover:text-text transition-colors">Android</span>
              <span class="text-[10px] text-text-tertiary">.crt</span>
            </button>

            <button
              @click="downloadTrustPackage('ca.pem')"
              class="flex flex-col items-center gap-2 rounded-lg border border-border p-4 hover:bg-surface-secondary hover:border-[var(--line-teal)] hover:border-[var(--line-teal)] transition-colors group"
            >
              <LockClosedIcon class="h-8 w-8 text-text-secondary group-hover:text-[var(--teal)] dark:group-hover:text-[var(--teal)] transition-colors" />
              <span class="text-xs font-medium text-text-secondary group-hover:text-text transition-colors">CA Certificate</span>
              <span class="text-[10px] text-text-tertiary">.pem</span>
            </button>
          </div>

          <p class="text-xs text-text-tertiary">
            Install these trust packages on client devices to enable trusted HTTPS for internal domains
            ({{ config.domain_suffixes.map(s => '*.' + s).join(', ') }}).
            The iOS/macOS profile is signed for seamless installation.
          </p>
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
  LockClosedIcon,
  ComputerDesktopIcon,
  SignalIcon,
  GlobeEuropeAfricaIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import AppTooltip from '@/components/ui/AppTooltip.vue'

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
const isLoadingCA = ref(false)
const webCAStatus = ref<any>(null)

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

// Web CA status
const loadWebCAStatus = async () => {
  isLoadingCA.value = true
  try {
    const data = await apiRequest('/api/v1/settings/dns/web-ca/status')
    if (data?.success && data.ca_exists) {
      webCAStatus.value = data.ca
    } else {
      webCAStatus.value = null
    }
  } catch (error) {
    console.error('[DnsSettings] Failed to load Web CA status:', error)
    webCAStatus.value = null
  } finally {
    isLoadingCA.value = false
  }
}

const downloadTrustPackage = async (platform: string) => {
  try {
    const token = localStorage.getItem('auth-token')
    const response = await fetch(`/api/v1/settings/dns/trust-package/${platform}`, {
      headers: { 'Authorization': `Bearer ${token}` }
    })
    if (!response.ok) {
      showMessage(`Failed to download ${platform} trust package`, 'error')
      return
    }
    const blob = await response.blob()
    const disposition = response.headers.get('Content-Disposition')
    const filenameMatch = disposition?.match(/filename="(.+)"/)
    const filename = filenameMatch ? filenameMatch[1] : `privycs-trust-${platform}`

    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = filename
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  } catch (error) {
    console.error('[DnsSettings] Failed to download trust package:', error)
    showMessage(`Failed to download ${platform} trust package`, 'error')
  }
}

const formatDate = (dateStr: string): string => {
  if (!dateStr) return 'N/A'
  return new Date(dateStr).toLocaleDateString('en-US', { year: 'numeric', month: 'short', day: 'numeric' })
}

// Initialize
onMounted(() => {
  loadSettings()
  loadWebCAStatus()
})
</script>

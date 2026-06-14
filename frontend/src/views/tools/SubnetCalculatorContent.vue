<template>
  <div class="space-y-6">
    <!-- Input Section: Side by side on large screens -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <!-- Allowed IPs -->
        <div class="rounded-lg border border-border bg-surface p-5">
            <div class="flex items-center justify-between mb-3">
              <label class="text-sm font-semibold text-text flex items-center gap-2">
                <div class="h-2 w-2 rounded-full bg-success-500"></div>
                Base Networks
              </label>
              <Menu as="div" class="relative inline-block">
                <MenuButton class="inline-flex items-center justify-center gap-x-1.5 rounded-md bg-surface px-3 py-1.5 text-xs font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
                  <PlusIcon class="h-3.5 w-3.5" />
                  Presets
                  <ChevronDownIcon class="h-3.5 w-3.5" />
                </MenuButton>
                <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-95" leave-to-class="transform opacity-0 scale-95">
                  <MenuItems class="absolute right-0 z-10 mt-2 w-64 origin-top-right rounded-md bg-surface border border-border shadow-lg">
                    <div class="py-1">
                      <MenuItem v-for="preset in allowedPresets" :key="preset.key" v-slot="{ active }">
                        <button
                          @click="setAllowedPreset(preset.value)"
                          :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex flex-col items-start px-4 py-2 text-sm w-full text-left']"
                        >
                          <span class="flex items-center">
                            <GlobeAltIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-2 h-4 w-4']" />
                            <span class="font-medium">{{ preset.label }}</span>
                          </span>
                          <span class="text-xs text-text-tertiary mt-0.5 ml-6">{{ preset.value }}</span>
                        </button>
                      </MenuItem>
                    </div>
                  </MenuItems>
                </transition>
              </Menu>
            </div>
            <textarea
              v-model="allowedIPs"
              rows="3"
              class="block w-full rounded-md border border-border bg-surface-secondary shadow-sm focus:border-primary-500 focus:ring-primary-500 text-text placeholder-text-tertiary text-sm font-mono"
              placeholder="0.0.0.0/0, ::/0"
            ></textarea>
            <p class="mt-1.5 text-xs text-text-tertiary">
              CIDR ranges separated by commas, semicolons, or newlines
            </p>
        </div>

        <!-- Excluded IPs -->
        <div class="rounded-lg border border-border bg-surface p-5">
            <div class="flex items-center justify-between mb-3">
              <label class="text-sm font-semibold text-text flex items-center gap-2">
                <div class="h-2 w-2 rounded-full bg-error-500"></div>
                Excluded Networks
              </label>
              <Menu as="div" class="relative inline-block">
                <MenuButton class="inline-flex items-center justify-center gap-x-1.5 rounded-md bg-surface px-3 py-1.5 text-xs font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
                  <PlusIcon class="h-3.5 w-3.5" />
                  Presets
                  <ChevronDownIcon class="h-3.5 w-3.5" />
                </MenuButton>
                <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-95" leave-to-class="transform opacity-0 scale-95">
                  <MenuItems class="absolute right-0 z-10 mt-2 w-72 max-h-96 overflow-y-auto origin-top-right rounded-md bg-surface border border-border shadow-lg">
                    <!-- IPv4 Section -->
                    <div class="px-3 py-1.5 text-xs font-semibold text-text-tertiary uppercase tracking-wide bg-surface-tertiary">
                      IPv4 Only
                    </div>
                    <div class="py-1">
                      <MenuItem v-for="preset in excludedPresetsIPv4" :key="preset.key" v-slot="{ active }">
                        <button
                          @click="addExcludedPreset(preset.value)"
                          :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex flex-col items-start px-4 py-2 text-sm w-full text-left']"
                        >
                          <span class="flex items-center">
                            <ServerStackIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-2 h-4 w-4']" />
                            <span class="font-medium">{{ preset.label }}</span>
                          </span>
                          <span class="text-xs text-text-tertiary mt-0.5 ml-6 truncate max-w-[220px]">{{ preset.value }}</span>
                        </button>
                      </MenuItem>
                    </div>

                    <!-- IPv6 Section -->
                    <div class="px-3 py-1.5 text-xs font-semibold text-text-tertiary uppercase tracking-wide bg-surface-tertiary">
                      IPv6 Only
                    </div>
                    <div class="py-1">
                      <MenuItem v-for="preset in excludedPresetsIPv6" :key="preset.key" v-slot="{ active }">
                        <button
                          @click="addExcludedPreset(preset.value)"
                          :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex flex-col items-start px-4 py-2 text-sm w-full text-left']"
                        >
                          <span class="flex items-center">
                            <GlobeAltIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-2 h-4 w-4']" />
                            <span class="font-medium">{{ preset.label }}</span>
                          </span>
                          <span class="text-xs text-text-tertiary mt-0.5 ml-6 truncate max-w-[220px]">{{ preset.value }}</span>
                        </button>
                      </MenuItem>
                    </div>

                    <!-- Dual-Stack Section -->
                    <div class="px-3 py-1.5 text-xs font-semibold text-text-tertiary uppercase tracking-wide bg-surface-tertiary">
                      Dual-Stack (IPv4 + IPv6)
                    </div>
                    <div class="py-1">
                      <MenuItem v-for="preset in excludedPresetsDualStack" :key="preset.key" v-slot="{ active }">
                        <button
                          @click="addExcludedPreset(preset.value)"
                          :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex flex-col items-start px-4 py-2 text-sm w-full text-left']"
                        >
                          <span class="flex items-center">
                            <ServerStackIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-2 h-4 w-4']" />
                            <span class="font-medium">{{ preset.label }}</span>
                          </span>
                          <span class="text-xs text-text-tertiary mt-0.5 ml-6 truncate max-w-[220px]">{{ preset.value }}</span>
                        </button>
                      </MenuItem>
                    </div>

                    <!-- Microsoft 365 Section -->
                    <div class="px-3 py-1.5 text-xs font-semibold text-text-tertiary uppercase tracking-wide bg-gradient-to-r from-info-500/10 to-proto-openvpn-500/10 flex items-center">
                      <svg class="h-3.5 w-3.5 mr-1.5 text-info-500" viewBox="0 0 24 24" fill="currentColor">
                        <path d="M11.5 2.5v9h-9v-9h9zm1 0h9v9h-9v-9zm-1 10v9h-9v-9h9zm1 0h9v9h-9v-9z"/>
                      </svg>
                      Microsoft 365
                    </div>
                    <div class="py-1">
                      <MenuItem v-for="preset in excludedPresetsM365" :key="preset.key" v-slot="{ active }">
                        <button
                          @click="addExcludedPreset(preset.value)"
                          :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex flex-col items-start px-4 py-2 text-sm w-full text-left']"
                        >
                          <span class="flex items-center">
                            <CloudIcon :class="[active ? 'text-info-500' : 'text-info-400', 'mr-2 h-4 w-4']" />
                            <span class="font-medium">{{ preset.label }}</span>
                          </span>
                          <span class="text-xs text-text-tertiary mt-0.5 ml-6">{{ preset.desc }}</span>
                        </button>
                      </MenuItem>
                    </div>
                  </MenuItems>
                </transition>
              </Menu>
            </div>
            <textarea
              v-model="excludedIPs"
              rows="3"
              class="block w-full rounded-md border border-border bg-surface-secondary shadow-sm focus:border-primary-500 focus:ring-primary-500 text-text placeholder-text-tertiary text-sm font-mono"
              placeholder="10.0.0.0/8, 192.168.0.0/16, fc00::/7"
            ></textarea>
            <p class="mt-1.5 text-xs text-text-tertiary">
              Networks excluded via CIDR arithmetic
            </p>

            <!-- Defined Networks Selector -->
            <div v-if="definedNetworks.length > 0" class="mt-3">
              <div class="flex items-center justify-between mb-2">
                <span class="text-xs font-medium text-text-secondary flex items-center gap-1">
                  <GlobeAltIcon class="h-3.5 w-3.5" />
                  Add from Defined Networks
                </span>
                <button
                  v-if="selectedDefinedNetworks.length > 0"
                  type="button"
                  @click="clearSelectedDefinedNetworks"
                  class="text-xs text-text-tertiary hover:text-text-secondary"
                >
                  Clear selection
                </button>
              </div>
              <div class="flex flex-wrap gap-1.5">
                <button
                  v-for="net in definedNetworks"
                  :key="net.id"
                  type="button"
                  @click="toggleDefinedNetwork(net)"
                  :class="[
                    'inline-flex items-center gap-1 px-2 py-1 rounded text-xs font-mono transition-colors',
                    selectedDefinedNetworks.includes(net.network_cidr)
                      ? 'bg-primary-100 dark:bg-primary-900/40 text-primary-800 dark:text-primary-200 ring-1 ring-primary-500/30'
                      : 'bg-surface text-text-secondary ring-1 ring-border hover:ring-[rgba(0,205,171,0.35)] hover:text-text'
                  ]"
                  :title="net.network_name + ' — click to ' + (selectedDefinedNetworks.includes(net.network_cidr) ? 'remove' : 'add as exclusion')"
                >
                  <span class="text-text-tertiary text-[10px] max-w-[80px] truncate">{{ net.network_name }}</span>
                  <span>{{ net.network_cidr }}</span>
                </button>
              </div>
            </div>
        </div>
    </div>

    <!-- Cloud Services + Calculate in a row -->
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-4">
      <!-- Cloud Services IP Fetcher -->
      <div class="lg:col-span-2 rounded-lg border border-border bg-surface p-5">
            <div class="flex items-center justify-between mb-3">
              <h3 class="text-sm font-semibold text-text flex items-center gap-2">
                <CloudIcon class="h-4 w-4 text-primary-500" />
                Cloud Services IP Fetcher
              </h3>
              <span v-if="cloudFetchLastUpdated" class="text-xs text-text-tertiary">
                Updated: {{ cloudFetchLastUpdated }}
              </span>
            </div>

            <div class="space-y-3">
              <!-- Provider Selection -->
              <div class="flex items-center space-x-3">
                <Menu as="div" class="relative flex-1">
                  <MenuButton class="relative w-full cursor-default rounded-md bg-surface py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary text-sm">
                    <span class="flex items-center">
                      <component :is="selectedProvider.icon" class="h-4 w-4 mr-2" :class="selectedProvider.color" />
                      {{ selectedProvider.name }}
                    </span>
                    <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                      <ChevronDownIcon class="h-4 w-4 text-text-tertiary" />
                    </span>
                  </MenuButton>
                  <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-95" leave-to-class="transform opacity-0 scale-95">
                    <MenuItems class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 shadow-lg ring-1 ring-border">
                      <MenuItem v-for="provider in cloudProviders" :key="provider.id" v-slot="{ active }">
                        <button
                          @click="selectedCloudProvider = provider.id"
                          :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-3 py-2 text-sm text-text']"
                        >
                          <component :is="provider.icon" class="h-4 w-4 mr-2" :class="provider.color" />
                          <div class="flex-1 text-left">
                            <span class="font-medium">{{ provider.name }}</span>
                            <span class="block text-xs text-text-tertiary">{{ provider.description }}</span>
                          </div>
                        </button>
                      </MenuItem>
                    </MenuItems>
                  </transition>
                </Menu>
              </div>

              <!-- Service Selection (for providers with services) -->
              <div v-if="selectedProvider.services && selectedProvider.services.length > 0" class="flex items-center space-x-3">
                <Menu as="div" class="relative flex-1">
                  <MenuButton class="relative w-full cursor-default rounded-md bg-surface py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary text-sm">
                    <span>{{ selectedServiceLabel }}</span>
                    <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                      <ChevronDownIcon class="h-4 w-4 text-text-tertiary" />
                    </span>
                  </MenuButton>
                  <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-95" leave-to-class="transform opacity-0 scale-95">
                    <MenuItems class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 shadow-lg ring-1 ring-border">
                      <MenuItem v-for="svc in selectedProvider.services" :key="svc.value" v-slot="{ active }">
                        <button
                          @click="selectedCloudService = svc.value"
                          :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-3 py-2 text-sm text-text text-left']"
                        >
                          {{ svc.label }}
                        </button>
                      </MenuItem>
                    </MenuItems>
                  </transition>
                </Menu>
              </div>

              <!-- Fetch Button -->
              <button
                @click="fetchCloudIPs"
                :disabled="cloudFetchLoading"
                class="w-full inline-flex justify-center items-center px-4 py-2 text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
              >
                <template v-if="cloudFetchLoading">
                  <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                    <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                    <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                  </svg>
                  Fetching {{ selectedProvider.name }}...
                </template>
                <template v-else>
                  <ArrowPathIcon class="h-4 w-4 mr-1.5" />
                  Fetch {{ selectedProvider.name }} IPs
                </template>
              </button>
            </div>

            <div v-if="cloudFetchError" class="mt-3 text-sm text-error-600 dark:text-error-400">
              {{ cloudFetchError }}
            </div>

            <div v-if="cloudFetchCount > 0" class="mt-3 text-sm text-success-600 dark:text-success-400">
              Added {{ cloudFetchCount }} CIDR ranges from {{ selectedProvider.name }}
            </div>
      </div>

      <!-- Calculate Button -->
      <div class="flex items-end">
          <button
            @click="calculate"
            class="w-full inline-flex justify-center items-center px-4 py-3 border border-transparent text-sm font-medium rounded-lg shadow-sm text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors"
          >
            <CalculatorIcon class="h-5 w-5 mr-2" />
            Calculate Subnets
          </button>
      </div>
    </div>

    <!-- Results Section -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
          <!-- WireGuard Result -->
          <div class="rounded-lg border border-border bg-surface p-5">
            <div class="flex items-center justify-between mb-3">
              <div class="flex items-center">
                <div class="flex-shrink-0 h-8 w-8 rounded-lg bg-error-100 dark:bg-error-900/30 flex items-center justify-center">
                  <svg class="h-5 w-5 fill-proto-wireguard" viewBox="0 0 24 24" >
                    <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                  </svg>
                </div>
                <div class="ml-3">
                  <h3 class="text-sm font-medium text-text">WireGuard AllowedIPs</h3>
                  <p class="text-xs text-text-tertiary">Comma-separated CIDR format</p>
                </div>
              </div>
              <button
                @click="copyToClipboard(result)"
                :disabled="!result"
                class="inline-flex items-center px-3 py-1.5 text-xs font-medium rounded-md bg-surface hover:bg-surface-tertiary border border-border text-text-secondary transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <ClipboardDocumentIcon class="h-3.5 w-3.5 mr-1" />
                Copy
              </button>
            </div>
            <div
              class="min-h-[120px] max-h-[300px] overflow-y-auto rounded-md border border-border bg-surface p-3 font-mono text-sm"
              :class="error ? 'border-error-500' : ''"
            >
              <template v-if="error">
                <div class="flex items-start text-error-600 dark:text-error-400">
                  <ExclamationCircleIcon class="h-5 w-5 mr-2 flex-shrink-0 mt-0.5" />
                  <span>{{ error }}</span>
                </div>
              </template>
              <template v-else-if="result">
                <span class="text-text break-all">{{ result }}</span>
              </template>
              <template v-else>
                <span class="text-text-tertiary italic">Results will appear here...</span>
              </template>
            </div>
            <div v-if="networks.length > 0" class="mt-3 flex items-center justify-between text-xs text-text-tertiary">
              <span>{{ networks.length }} subnet(s) generated</span>
              <span>
                {{ networks.filter(n => n.version === 4).length }} IPv4,
                {{ networks.filter(n => n.version === 6).length }} IPv6
              </span>
            </div>
          </div>

          <!-- OpenVPN Result -->
          <div class="rounded-lg border border-border bg-surface p-5">
            <div class="flex items-center justify-between mb-3">
              <div class="flex items-center">
                <div class="flex-shrink-0 h-8 w-8 rounded-lg bg-warning-100 dark:bg-warning-900/30 flex items-center justify-center">
                  <!-- OpenVPN Official Logo (brand color: rgb(var(--color-proto-openvpn))) -->
                  <svg class="h-5 w-5 fill-proto-openvpn" viewBox="0 0 24 24" >
                    <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                  </svg>
                </div>
                <div class="ml-3">
                  <h3 class="text-sm font-medium text-text">OpenVPN Push Routes</h3>
                  <p class="text-xs text-text-tertiary">IPv4 route commands (IPv6 uses route-ipv6)</p>
                </div>
              </div>
              <button
                @click="copyToClipboard(openVPNRoutes)"
                :disabled="!openVPNRoutes"
                class="inline-flex items-center px-3 py-1.5 text-xs font-medium rounded-md bg-surface hover:bg-surface-tertiary border border-border text-text-secondary transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <ClipboardDocumentIcon class="h-3.5 w-3.5 mr-1" />
                Copy
              </button>
            </div>
            <div class="min-h-[120px] max-h-[300px] overflow-y-auto rounded-md border border-border bg-surface p-3 font-mono text-sm">
              <template v-if="openVPNRoutes">
                <pre class="text-text whitespace-pre-wrap">{{ openVPNRoutes }}</pre>
              </template>
              <template v-else>
                <span class="text-text-tertiary italic">OpenVPN routes will appear here...</span>
              </template>
            </div>
          </div>

    </div>

    <!-- Conditional extra results -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
          <!-- OpenVPN Excluded Networks (net_gateway) -->
          <div v-if="excludedIPs && excludedIPs.trim().length > 0 && openVPNRoutes" class="rounded-lg border border-border bg-surface p-5">
            <div class="flex items-center justify-between mb-4">
              <div class="flex items-center">
                <div class="flex-shrink-0 h-8 w-8 rounded-lg bg-warning-100 dark:bg-warning-900/30 flex items-center justify-center">
                  <svg class="h-5 w-5 fill-proto-openvpn" viewBox="0 0 24 24" >
                    <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                  </svg>
                </div>
                <div class="ml-3">
                  <h3 class="text-sm font-medium text-text">OpenVPN Excluded Networks (net_gateway)</h3>
                  <p class="text-xs text-text-tertiary">These networks bypass the VPN via the client's local gateway</p>
                </div>
              </div>
              <button
                @click="copyToClipboard(openVPNExcludedRoutes)"
                :disabled="!openVPNExcludedRoutes"
                class="inline-flex items-center px-3 py-1.5 text-xs font-medium rounded-md bg-surface hover:bg-surface-tertiary border border-border text-text-secondary transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <ClipboardDocumentIcon class="h-3.5 w-3.5 mr-1" />
                Copy
              </button>
            </div>
            <p class="text-xs text-warning-600 dark:text-warning-400 mb-3">
              Add these to the client's "Excluded Networks" field. They ensure traffic to these networks
              goes through the local gateway instead of the VPN tunnel after push-reset.
            </p>
            <div class="min-h-[60px] max-h-[200px] overflow-y-auto rounded-md border border-warning-300 dark:border-warning-700 bg-warning-50 dark:bg-warning-900/20 p-3 font-mono text-sm">
              <pre class="text-warning-900 dark:text-warning-100 whitespace-pre-wrap">{{ openVPNExcludedRoutes }}</pre>
            </div>
          </div>

          <!-- WireGuard Policy Routing - Platform-specific Scripts -->
          <div v-if="excludedIPs && excludedIPs.trim().length > 0" class="rounded-lg border border-border bg-surface p-5">
            <div class="flex items-center justify-between mb-4">
              <div class="flex items-center">
                <div class="flex-shrink-0 h-8 w-8 rounded-lg bg-success-100 dark:bg-success-900/30 flex items-center justify-center">
                  <CommandLineIcon class="h-4 w-4 text-success-600 dark:text-success-400" />
                </div>
                <div class="ml-3">
                  <h3 class="text-sm font-medium text-text">VPN Bypass Scripts</h3>
                  <p class="text-xs text-text-tertiary">Route excluded networks around the VPN tunnel</p>
                </div>
              </div>
            </div>

            <!-- Info Banner -->
            <div class="mb-4 p-3 bg-warning-500/10 border border-warning-500/20 rounded-md">
              <p class="text-xs text-warning-700 dark:text-warning-300 flex items-start">
                <ExclamationCircleIcon class="h-4 w-4 mr-1.5 flex-shrink-0 mt-0.5" />
                <span>
                  <strong>M365 Conditional Access:</strong> Use full tunnel (AllowedIPs = 0.0.0.0/0) with these scripts to bypass specific IPs. M365 will see your real IP.
                </span>
              </p>
            </div>

            <!-- Platform Tabs -->
            <div class="border-b border-border mb-4">
              <nav class="-mb-px flex space-x-4" aria-label="Tabs">
                <button
                  @click="policyRoutingPlatform = 'linux'"
                  :class="[
                    policyRoutingPlatform === 'linux'
                      ? 'border-success-500 text-success-600 dark:text-success-400'
                      : 'border-transparent text-text-secondary hover:text-text hover:border-border',
                    'flex items-center whitespace-nowrap py-2 px-1 border-b-2 font-medium text-sm transition-colors'
                  ]"
                >
                  <svg class="h-4 w-4 mr-1.5" viewBox="0 0 24 24" fill="currentColor">
                    <path d="M12.504 0c-.155 0-.311.002-.466.005-3.54.067-6.95 1.72-9.277 4.57C.32 7.876-.62 12.185.49 16.236c1.06 3.856 3.88 7.005 7.598 8.48 2.31.92 4.89 1.06 7.3.41 2.1-.57 4.02-1.72 5.52-3.33 2.63-2.82 3.79-6.87 3.13-10.68-.53-3.08-2.13-5.91-4.51-7.97C17.4 1.19 14.98.03 12.504 0zm-.15 2.13c2.01.05 3.96.76 5.59 2.04 1.76 1.39 3.04 3.35 3.59 5.54.55 2.17.35 4.52-.56 6.53-.82 1.81-2.17 3.35-3.88 4.4-2.15 1.31-4.81 1.72-7.29 1.12-2.48-.61-4.64-2.16-6.01-4.29-1.54-2.4-2.01-5.41-1.3-8.16.63-2.44 2.14-4.61 4.21-6.06 1.73-1.21 3.82-1.91 5.95-2.05.23-.01.46-.02.69-.02.34 0 .68.02 1.01.05z"/>
                  </svg>
                  Linux
                </button>
                <button
                  @click="policyRoutingPlatform = 'windows'"
                  :class="[
                    policyRoutingPlatform === 'windows'
                      ? 'border-info-500 text-info-600 dark:text-info-400'
                      : 'border-transparent text-text-secondary hover:text-text hover:border-border',
                    'flex items-center whitespace-nowrap py-2 px-1 border-b-2 font-medium text-sm transition-colors'
                  ]"
                >
                  <svg class="h-4 w-4 mr-1.5" viewBox="0 0 24 24" fill="currentColor">
                    <path d="M0 3.449L9.75 2.1v9.451H0m10.949-9.602L24 0v11.4H10.949M0 12.6h9.75v9.451L0 20.699M10.949 12.6H24V24l-12.9-1.801"/>
                  </svg>
                  Windows
                </button>
                <button
                  @click="policyRoutingPlatform = 'macos'"
                  :class="[
                    policyRoutingPlatform === 'macos'
                      ? 'border-border-secondary text-text-secondary dark:text-text-tertiary'
                      : 'border-transparent text-text-secondary hover:text-text hover:border-border',
                    'flex items-center whitespace-nowrap py-2 px-1 border-b-2 font-medium text-sm transition-colors'
                  ]"
                >
                  <svg class="h-4 w-4 mr-1.5" viewBox="0 0 24 24" fill="currentColor">
                    <path d="M18.71 19.5c-.83 1.24-1.71 2.45-3.05 2.47-1.34.03-1.77-.79-3.29-.79-1.53 0-2 .77-3.27.82-1.31.05-2.3-1.32-3.14-2.53C4.25 17 2.94 12.45 4.7 9.39c.87-1.52 2.43-2.48 4.12-2.51 1.28-.02 2.5.87 3.29.87.78 0 2.26-1.07 3.81-.91.65.03 2.47.26 3.64 1.98-.09.06-2.17 1.28-2.15 3.81.03 3.02 2.65 4.03 2.68 4.04-.03.07-.42 1.44-1.38 2.83M13 3.5c.73-.83 1.94-1.46 2.94-1.5.13 1.17-.34 2.35-1.04 3.19-.69.85-1.83 1.51-2.95 1.42-.15-1.15.41-2.35 1.05-3.11z"/>
                  </svg>
                  macOS
                </button>
              </nav>
            </div>

            <!-- Linux Content -->
            <div v-show="policyRoutingPlatform === 'linux'">
              <div class="flex items-center justify-between mb-2">
                <span class="text-xs text-text-tertiary">wg-quick PostUp/PostDown (add to .conf file)</span>
                <button
                  @click="copyToClipboard(linuxPolicyConfig)"
                  :disabled="!linuxPolicyConfig"
                  class="inline-flex items-center px-2 py-1 text-xs font-medium rounded bg-surface hover:bg-surface-tertiary border border-border text-text-secondary transition-colors disabled:opacity-50"
                >
                  <ClipboardDocumentIcon class="h-3 w-3 mr-1" />
                  Copy
                </button>
              </div>
              <div class="min-h-[200px] max-h-[350px] overflow-y-auto rounded-md border border-border bg-text p-3 font-mono text-xs">
                <pre class="text-success-400 whitespace-pre-wrap">{{ linuxPolicyConfig }}</pre>
              </div>
            </div>

            <!-- Windows Content -->
            <div v-show="policyRoutingPlatform === 'windows'">
              <div class="space-y-4">
                <!-- Add Routes Script -->
                <div>
                  <div class="flex items-center justify-between mb-2">
                    <span class="text-xs text-text-tertiary">add-routes.bat (run as Administrator before connecting)</span>
                    <button
                      @click="copyToClipboard(windowsAddRoutesScript)"
                      :disabled="!windowsAddRoutesScript"
                      class="inline-flex items-center px-2 py-1 text-xs font-medium rounded bg-surface hover:bg-surface-tertiary border border-border text-text-secondary transition-colors disabled:opacity-50"
                    >
                      <ClipboardDocumentIcon class="h-3 w-3 mr-1" />
                      Copy
                    </button>
                  </div>
                  <div class="min-h-[150px] max-h-[250px] overflow-y-auto rounded-md border border-border bg-text p-3 font-mono text-xs">
                    <pre class="text-info-400 whitespace-pre-wrap">{{ windowsAddRoutesScript }}</pre>
                  </div>
                </div>
                <!-- Remove Routes Script -->
                <div>
                  <div class="flex items-center justify-between mb-2">
                    <span class="text-xs text-text-tertiary">remove-routes.bat (run after disconnecting)</span>
                    <button
                      @click="copyToClipboard(windowsRemoveRoutesScript)"
                      :disabled="!windowsRemoveRoutesScript"
                      class="inline-flex items-center px-2 py-1 text-xs font-medium rounded bg-surface hover:bg-surface-tertiary border border-border text-text-secondary transition-colors disabled:opacity-50"
                    >
                      <ClipboardDocumentIcon class="h-3 w-3 mr-1" />
                      Copy
                    </button>
                  </div>
                  <div class="min-h-[100px] max-h-[200px] overflow-y-auto rounded-md border border-border bg-text p-3 font-mono text-xs">
                    <pre class="text-info-400 whitespace-pre-wrap">{{ windowsRemoveRoutesScript }}</pre>
                  </div>
                </div>
              </div>
            </div>

            <!-- macOS Content -->
            <div v-show="policyRoutingPlatform === 'macos'">
              <div class="flex items-center justify-between mb-2">
                <span class="text-xs text-text-tertiary">Shell script (run with sudo before/after connecting)</span>
                <button
                  @click="copyToClipboard(macosPolicyConfig)"
                  :disabled="!macosPolicyConfig"
                  class="inline-flex items-center px-2 py-1 text-xs font-medium rounded bg-surface hover:bg-surface-tertiary border border-border text-text-secondary transition-colors disabled:opacity-50"
                >
                  <ClipboardDocumentIcon class="h-3 w-3 mr-1" />
                  Copy
                </button>
              </div>
              <div class="min-h-[200px] max-h-[350px] overflow-y-auto rounded-md border border-border bg-text p-3 font-mono text-xs">
                <pre class="text-text-tertiary whitespace-pre-wrap">{{ macosPolicyConfig }}</pre>
              </div>
            </div>

            <!-- Stats -->
            <div class="mt-3 flex items-center justify-between text-xs text-text-tertiary">
              <span>{{ excludedCidrCount }} networks to bypass</span>
              <span>{{ excludedIpv4Count }} IPv4, {{ excludedIpv6Count }} IPv6</span>
            </div>
          </div>

    </div>

          <!-- Network Details -->
          <div v-if="networks.length > 0" class="rounded-lg border border-border bg-surface p-5">
            <h3 class="text-sm font-medium text-text mb-4">Network Details</h3>
            <div class="overflow-x-auto">
              <table class="min-w-full divide-y divide-border">
                <thead>
                  <tr>
                    <th class="px-3 py-2 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Network</th>
                    <th class="px-3 py-2 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Version</th>
                    <th class="px-3 py-2 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Prefix</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-border">
                  <tr v-for="(network, index) in networks.slice(0, 20)" :key="index" class="hover:bg-surface-tertiary">
                    <td class="px-3 py-2 text-sm font-mono text-text">{{ network.toString() }}</td>
                    <td class="px-3 py-2 text-sm">
                      <span
                        class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium"
                        :class="network.version === 4 ? 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-200' : 'bg-proto-ipsec-100 text-proto-ipsec-800-900/30-200'"
                      >
                        IPv{{ network.version }}
                      </span>
                    </td>
                    <td class="px-3 py-2 text-sm text-text-secondary">/{{ network.prefixLength }}</td>
                  </tr>
                </tbody>
              </table>
              <p v-if="networks.length > 20" class="mt-2 text-xs text-text-tertiary text-center">
                Showing first 20 of {{ networks.length }} networks
              </p>
            </div>
          </div>

      <!-- How It Works - Compact -->
      <div class="rounded-lg border border-border bg-surface p-5">
        <Disclosure v-slot="{ open }">
          <DisclosureButton class="w-full text-sm font-semibold text-text flex items-center gap-2 cursor-pointer focus:outline-none">
            <InformationCircleIcon class="h-4 w-4 text-primary-500" />
            How It Works
            <ChevronDownIcon class="h-4 w-4 text-text-tertiary ml-auto transition-transform" :class="open ? 'rotate-180' : ''" />
          </DisclosureButton>
          <DisclosurePanel>
            <div class="mt-4 grid grid-cols-1 md:grid-cols-3 gap-4 text-sm text-text-secondary">
              <div>
                <h4 class="font-medium text-text mb-1">CIDR Arithmetic</h4>
                <p class="text-xs">Binary subnet arithmetic splits networks when excluding ranges, creating smaller subnets that cover the remainder.</p>
              </div>
              <div>
                <h4 class="font-medium text-text mb-1">Dual-Stack</h4>
                <p class="text-xs">Supports IPv4 (32-bit) and IPv6 (128-bit) with BigInt arithmetic. Networks are processed independently by version.</p>
              </div>
              <div>
                <h4 class="font-medium text-text mb-1">Split Tunneling</h4>
                <p class="text-xs">Start with 0.0.0.0/0 + ::/0, exclude local networks to route only internet traffic through VPN.</p>
              </div>
            </div>
          </DisclosurePanel>
        </Disclosure>
      </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import {
  PlusIcon,
  ChevronDownIcon,
  ClipboardDocumentIcon,
  ExclamationCircleIcon,
  InformationCircleIcon,
  ArrowPathIcon,
  CommandLineIcon,
  GlobeAltIcon,
  ServerStackIcon,
  CloudIcon
} from '@heroicons/vue/24/outline'
import { Menu, MenuButton, MenuItem, MenuItems, Disclosure, DisclosureButton, DisclosurePanel } from '@headlessui/vue'
import { apiRequest } from '@/config/api'
import { CalculatorIcon } from '@heroicons/vue/24/solid'
import {
  calculateAllowedIPs,
  formatAsOpenVPNPushRoutes,
  COMMON_EXCLUSIONS,
  DEFAULT_ALLOWED
} from '@/utils/ipSubnetCalculator'

// Form state
const allowedIPs = ref(DEFAULT_ALLOWED.fullTunnel)
const excludedIPs = ref('')

// Defined networks from /api/v1/networks
const definedNetworks = ref([])
const selectedDefinedNetworks = ref([])

onMounted(async () => {
  try {
    const data = await apiRequest('/api/v1/networks', { method: 'GET' })
    definedNetworks.value = (data.networks || []).filter(n => n.network_cidr)
  } catch (err) {
    console.error('Failed to load defined networks:', err)
  }
})

function toggleDefinedNetwork(net) {
  const idx = selectedDefinedNetworks.value.indexOf(net.network_cidr)
  if (idx >= 0) {
    // Remove from selection and from excludedIPs
    selectedDefinedNetworks.value.splice(idx, 1)
    const cidrs = excludedIPs.value.split(',').map(s => s.trim()).filter(s => s && s !== net.network_cidr)
    excludedIPs.value = cidrs.join(', ')
  } else {
    // Add to selection and to excludedIPs
    selectedDefinedNetworks.value.push(net.network_cidr)
    addExcludedPreset(net.network_cidr)
  }
}

function clearSelectedDefinedNetworks() {
  const toRemove = new Set(selectedDefinedNetworks.value)
  const cidrs = excludedIPs.value.split(',').map(s => s.trim()).filter(s => s && !toRemove.has(s))
  excludedIPs.value = cidrs.join(', ')
  selectedDefinedNetworks.value = []
}

// Results
const result = ref('')
const networks = ref([])
const error = ref('')
const openVPNRoutes = ref('')
const openVPNExcludedRoutes = computed(() => {
  if (!excludedIPs.value || !excludedIPs.value.trim()) return ''
  return excludedIPs.value.split(',').map(s => s.trim()).filter(s => s).join('\n')
})

// Cloud Services IP Fetcher state
const selectedCloudProvider = ref('microsoft')
const selectedCloudService = ref('all')
const cloudFetchLoading = ref(false)
const cloudFetchError = ref('')
const cloudFetchLastUpdated = ref('')
const cloudFetchCount = ref(0)

// Cloud providers configuration
const cloudProviders = [
  {
    id: 'microsoft',
    name: 'Microsoft 365',
    description: 'Exchange, Teams, SharePoint, OneDrive',
    icon: CloudIcon,
    color: 'text-info-500',
    endpoint: '/api/v1/tools/m365-endpoints',
    services: [
      { value: 'all', label: 'All Services' },
      { value: 'optimize', label: 'Optimize Category (Critical)' },
      { value: 'allow', label: 'Allow Category (Important)' },
      { value: 'exchange', label: 'Exchange Online' },
      { value: 'sharepoint', label: 'SharePoint Online' },
      { value: 'teams', label: 'Microsoft Teams' },
      { value: 'common', label: 'Common Services' }
    ]
  },
  {
    id: 'aws',
    name: 'Amazon AWS',
    description: 'EC2, S3, CloudFront, Lambda',
    icon: ServerStackIcon,
    color: 'text-proto-openvpn-500',
    endpoint: '/api/v1/tools/cloud-ips/aws',
    services: [
      { value: 'all', label: 'All AWS Services' },
      { value: 'EC2', label: 'EC2 (Compute)' },
      { value: 'S3', label: 'S3 (Storage)' },
      { value: 'CLOUDFRONT', label: 'CloudFront (CDN)' },
      { value: 'AMAZON', label: 'Amazon Services' },
      { value: 'ROUTE53', label: 'Route 53 (DNS)' },
      { value: 'DYNAMODB', label: 'DynamoDB' },
      { value: 'GLOBALACCELERATOR', label: 'Global Accelerator' }
    ]
  },
  {
    id: 'google',
    name: 'Google',
    description: 'GCP, YouTube, Google Services',
    icon: GlobeAltIcon,
    color: 'text-error-500',
    endpoint: '/api/v1/tools/cloud-ips/google',
    services: [
      { value: 'all', label: 'All Google Services (YouTube, etc.)' },
      { value: 'cloud', label: 'Google Cloud Platform Only' }
    ]
  },
  {
    id: 'cloudflare',
    name: 'Cloudflare',
    description: 'CDN, DNS, DDoS Protection',
    icon: CloudIcon,
    color: 'text-proto-openvpn-400',
    endpoint: '/api/v1/tools/cloud-ips/cloudflare',
    services: []
  },
  {
    id: 'github',
    name: 'GitHub',
    description: 'Git, Actions, Pages, Copilot',
    icon: ServerStackIcon,
    color: 'text-text-tertiary',
    endpoint: '/api/v1/tools/cloud-ips/github',
    services: []
  },
  {
    id: 'zoom',
    name: 'Zoom',
    description: 'Video Conferencing',
    icon: CloudIcon,
    color: 'text-info-400',
    endpoint: '/api/v1/tools/cloud-ips/zoom',
    services: []
  },
  {
    id: 'netflix',
    name: 'Netflix',
    description: 'Streaming (Open Connect CDN)',
    icon: CloudIcon,
    color: 'text-error-600',
    endpoint: '/api/v1/tools/cloud-ips/netflix',
    services: []
  },
  {
    id: 'fastly',
    name: 'Fastly CDN',
    description: 'CDN for streaming services',
    icon: ServerStackIcon,
    color: 'text-error-400',
    endpoint: '/api/v1/tools/cloud-ips/fastly',
    services: []
  },
  {
    id: 'akamai',
    name: 'Akamai CDN',
    description: 'CDN for Disney+, HBO, etc.',
    icon: ServerStackIcon,
    color: 'text-info-500',
    endpoint: '/api/v1/tools/cloud-ips/akamai',
    services: []
  },
  {
    id: 'apple',
    name: 'Apple',
    description: 'Apple TV+, iCloud, App Store',
    icon: CloudIcon,
    color: 'text-text-tertiary',
    endpoint: '/api/v1/tools/cloud-ips/apple',
    services: []
  }
]

// Computed: Selected provider object
const selectedProvider = computed(() => {
  return cloudProviders.find(p => p.id === selectedCloudProvider.value) || cloudProviders[0]
})

// Computed: Selected service label
const selectedServiceLabel = computed(() => {
  const provider = selectedProvider.value
  if (!provider.services || provider.services.length === 0) return ''
  const svc = provider.services.find(s => s.value === selectedCloudService.value)
  return svc ? svc.label : provider.services[0].label
})

// Platform selection for VPN bypass scripts
const policyRoutingPlatform = ref('linux')

// Helper: Parse excluded CIDRs
const parsedExcludedCidrs = computed(() => {
  if (!excludedIPs.value || !excludedIPs.value.trim()) {
    return { all: [], ipv4: [], ipv6: [] }
  }

  const cidrs = excludedIPs.value
    .split(/[,;\n]+/)
    .map(s => s.trim())
    .filter(s => s.length > 0 && (s.includes('.') || s.includes(':')))

  const ipv4 = cidrs.filter(c => c.includes('.') && !c.includes(':'))
  const ipv6 = cidrs.filter(c => c.includes(':'))

  return { all: cidrs, ipv4, ipv6 }
})

// Stats for excluded CIDRs
const excludedCidrCount = computed(() => parsedExcludedCidrs.value.all.length)
const excludedIpv4Count = computed(() => parsedExcludedCidrs.value.ipv4.length)
const excludedIpv6Count = computed(() => parsedExcludedCidrs.value.ipv6.length)

// Linux wg-quick PostUp/PostDown config
const linuxPolicyConfig = computed(() => {
  const { ipv4, ipv6 } = parsedExcludedCidrs.value
  if (ipv4.length === 0 && ipv6.length === 0) return ''

  let config = `[Interface]
PrivateKey = YOUR_PRIVATE_KEY
Address = 10.0.0.2/32
DNS = 1.1.1.1

`

  ipv4.forEach(cidr => {
    config += `PostUp = ip route add ${cidr} via $(ip route show default | grep -oP 'via \\K[^ ]+') metric 10\n`
  })

  ipv6.forEach(cidr => {
    config += `PostUp = ip -6 route add ${cidr} via $(ip -6 route show default | grep -oP 'via \\K[^ ]+') metric 10\n`
  })

  config += `\n`

  ipv4.forEach(cidr => {
    config += `PostDown = ip route del ${cidr}\n`
  })

  ipv6.forEach(cidr => {
    config += `PostDown = ip -6 route del ${cidr}\n`
  })

  config += `
[Peer]
PublicKey = SERVER_PUBLIC_KEY
AllowedIPs = 0.0.0.0/0, ::/0
Endpoint = vpn.example.com:51820`

  return config
})

// Windows add-routes.bat script
const windowsAddRoutesScript = computed(() => {
  const { ipv4, ipv6 } = parsedExcludedCidrs.value
  if (ipv4.length === 0 && ipv6.length === 0) return '@echo off\necho No routes to add.\npause'

  let script = `@echo off
setlocal enabledelayedexpansion

echo Detecting default gateway...
for /f "tokens=3" %%i in ('route print 0.0.0.0 ^| findstr "0.0.0.0"') do (
    set GATEWAY=%%i
    goto :found
)
:found

if "%GATEWAY%"=="" (
    echo ERROR: Could not detect IPv4 default gateway
    pause
    exit /b 1
)

echo IPv4 Gateway detected: %GATEWAY%
`

  if (ipv6.length > 0) {
    script += `
set IF_IDX=
for /f "tokens=1,5" %%a in ('netsh interface ipv6 show route ^| findstr "::/0"') do (
    if "%%a"=="No" set IF_IDX=%%b
    if "%%a"=="Yes" set IF_IDX=%%b
)
if defined IF_IDX (
    echo IPv6 Default Route Interface: %IF_IDX%
) else (
    echo WARNING: No IPv6 default route found - skipping IPv6 routes
)
`
  }

  script += `echo.
echo Adding bypass routes...
echo.

`

  ipv4.forEach(cidr => {
    const [network, prefix] = cidr.split('/')
    const mask = prefixToMask(parseInt(prefix))
    script += `route add ${network} mask ${mask} %GATEWAY% metric 5\n`
  })

  if (ipv6.length > 0) {
    script += `\nif defined IF_IDX (\n`
    ipv6.forEach(cidr => {
      script += `    netsh interface ipv6 add route ${cidr} interface=%IF_IDX% metric=5\n`
    })
    script += `)\n`
  }

  const totalRoutes = ipv4.length + ipv6.length
  script += `
echo.
echo ${totalRoutes} route(s) added successfully.
echo Now connect WireGuard.
pause`

  return script
})

// Windows remove-routes.bat script
const windowsRemoveRoutesScript = computed(() => {
  const { ipv4, ipv6 } = parsedExcludedCidrs.value
  if (ipv4.length === 0 && ipv6.length === 0) return '@echo off\necho No routes to remove.\npause'

  let script = `@echo off
echo Removing bypass routes...
echo.

`

  ipv4.forEach(cidr => {
    const [network, prefix] = cidr.split('/')
    const mask = prefixToMask(parseInt(prefix))
    script += `route delete ${network} mask ${mask}\n`
  })

  if (ipv6.length > 0) {
    script += `
set IF_IDX=
for /f "tokens=1,5" %%a in ('netsh interface ipv6 show route ^| findstr "::/0"') do (
    if "%%a"=="No" set IF_IDX=%%b
    if "%%a"=="Yes" set IF_IDX=%%b
)
if defined IF_IDX (
`
    ipv6.forEach(cidr => {
      script += `    netsh interface ipv6 delete route ${cidr} interface=%IF_IDX%\n`
    })
    script += `)\n`
  }

  const totalRoutes = ipv4.length + ipv6.length
  script += `
echo.
echo ${totalRoutes} route(s) removed.
pause`

  return script
})

// macOS shell script
const macosPolicyConfig = computed(() => {
  const { ipv4, ipv6 } = parsedExcludedCidrs.value
  if (ipv4.length === 0 && ipv6.length === 0) return ''

  let script = `#!/bin/bash
# VPN Bypass Script for macOS
# Run with: sudo ./vpn-bypass.sh add|remove

GATEWAY=$(route -n get default 2>/dev/null | grep gateway | awk '{print $2}')
GATEWAY6=$(route -n get -inet6 default 2>/dev/null | grep gateway | awk '{print $2}')

if [ -z "$GATEWAY" ]; then
    echo "ERROR: Could not detect IPv4 default gateway"
    exit 1
fi

echo "IPv4 Gateway: $GATEWAY"
[ -n "$GATEWAY6" ] && echo "IPv6 Gateway: $GATEWAY6"
echo ""

case "$1" in
    add)
        echo "Adding bypass routes..."
`

  ipv4.forEach(cidr => {
    script += `        route add -net ${cidr} "$GATEWAY"\n`
  })

  if (ipv6.length > 0) {
    script += `        [ -n "$GATEWAY6" ] && {\n`
    ipv6.forEach(cidr => {
      script += `            route add -inet6 ${cidr} "$GATEWAY6"\n`
    })
    script += `        }\n`
  }

  script += `        echo "Routes added. Connect WireGuard now."
        ;;
    remove)
        echo "Removing bypass routes..."
`

  ipv4.forEach(cidr => {
    script += `        route delete -net ${cidr}\n`
  })

  if (ipv6.length > 0) {
    ipv6.forEach(cidr => {
      script += `        route delete -inet6 ${cidr}\n`
    })
  }

  script += `        echo "Routes removed."
        ;;
    *)
        echo "Usage: $0 {add|remove}"
        exit 1
        ;;
esac`

  return script
})

function prefixToMask(prefix) {
  if (prefix < 0 || prefix > 32) return '255.255.255.255'
  const mask = (~0 << (32 - prefix)) >>> 0
  return [
    (mask >>> 24) & 255,
    (mask >>> 16) & 255,
    (mask >>> 8) & 255,
    mask & 255
  ].join('.')
}

// Presets for allowed IPs
const allowedPresets = [
  { key: 'fullTunnel', label: 'Full Tunnel (Dual-Stack)', value: DEFAULT_ALLOWED.fullTunnel },
  { key: 'ipv4Only', label: 'Full Tunnel (IPv4 Only)', value: DEFAULT_ALLOWED.fullTunnelIPv4Only },
  { key: 'ipv6Only', label: 'Full Tunnel (IPv6 Only)', value: DEFAULT_ALLOWED.fullTunnelIPv6Only }
]

// Presets for excluded IPs - IPv4 only
const excludedPresetsIPv4 = [
  { key: 'privateIPv4', label: 'Private Networks (RFC1918)', value: COMMON_EXCLUSIONS.privateNetworksIPv4 },
  { key: 'allLocalIPv4', label: 'All Local Networks', value: COMMON_EXCLUSIONS.allLocalIPv4 },
  { key: 'comprehensiveIPv4', label: 'All Special-Use (IANA)', value: COMMON_EXCLUSIONS.comprehensiveIPv4 }
]

// Presets for excluded IPs - IPv6 only
const excludedPresetsIPv6 = [
  { key: 'privateIPv6', label: 'ULA (fc00::/7)', value: COMMON_EXCLUSIONS.privateNetworksIPv6 },
  { key: 'allLocalIPv6', label: 'All Local Networks', value: COMMON_EXCLUSIONS.allLocalIPv6 },
  { key: 'comprehensiveIPv6', label: 'All Special-Use (IANA)', value: COMMON_EXCLUSIONS.comprehensiveIPv6 }
]

// Presets for excluded IPs - Dual-Stack
const excludedPresetsDualStack = [
  { key: 'privateDual', label: 'Private Networks', value: COMMON_EXCLUSIONS.privateNetworks },
  { key: 'loopback', label: 'Loopback', value: COMMON_EXCLUSIONS.loopback },
  { key: 'linkLocal', label: 'Link-Local', value: COMMON_EXCLUSIONS.linkLocal },
  { key: 'multicast', label: 'Multicast', value: COMMON_EXCLUSIONS.multicast },
  { key: 'allLocal', label: 'All Local Networks', value: COMMON_EXCLUSIONS.allLocal },
  { key: 'comprehensive', label: 'All Special-Use (IANA)', value: COMMON_EXCLUSIONS.comprehensive }
]

// Presets for Microsoft 365 / Office 365
const excludedPresetsM365 = [
  { key: 'm365Auth', label: 'Authentication Only', value: COMMON_EXCLUSIONS.m365Auth, desc: 'Azure AD / Entra ID Login' },
  { key: 'm365Core', label: 'Core Services', value: COMMON_EXCLUSIONS.m365Core, desc: 'Exchange, SharePoint, Teams' },
  { key: 'm365Full', label: 'Full M365', value: COMMON_EXCLUSIONS.m365Full, desc: 'All Optimize + Allow endpoints' },
  { key: 'm365TeamsMedia', label: 'Teams Media', value: COMMON_EXCLUSIONS.m365TeamsMedia, desc: 'Voice/Video (UDP 3478-3481)' },
  { key: 'm365Exchange', label: 'Exchange Online', value: COMMON_EXCLUSIONS.m365Exchange, desc: 'Mail, Calendar, Contacts' },
  { key: 'm365SharePoint', label: 'SharePoint Online', value: COMMON_EXCLUSIONS.m365SharePoint, desc: 'Files, OneDrive' }
]

// Set allowed preset
function setAllowedPreset(value) {
  allowedIPs.value = value
}

// Add excluded preset (appends to existing)
function addExcludedPreset(value) {
  if (excludedIPs.value.trim()) {
    excludedIPs.value = excludedIPs.value.trim() + ', ' + value
  } else {
    excludedIPs.value = value
  }
}

// Calculate subnets
function calculate() {
  const calcResult = calculateAllowedIPs(allowedIPs.value, excludedIPs.value)

  if (calcResult.error) {
    error.value = calcResult.error
    result.value = ''
    networks.value = []
    openVPNRoutes.value = ''
  } else {
    error.value = ''
    result.value = calcResult.result
    networks.value = calcResult.networks
    openVPNRoutes.value = formatAsOpenVPNPushRoutes(calcResult.networks).join('\n')
  }
}

// Fetch cloud provider IPs from backend API
async function fetchCloudIPs() {
  cloudFetchLoading.value = true
  cloudFetchError.value = ''
  cloudFetchCount.value = 0

  try {
    const provider = selectedProvider.value
    let endpoint = provider.endpoint

    // Add service parameter for providers that support it
    if (provider.services && provider.services.length > 0) {
      if (provider.id === 'microsoft') {
        endpoint = `${provider.endpoint}/${selectedCloudService.value}`
      } else if (provider.id === 'aws' && selectedCloudService.value !== 'all') {
        endpoint = `${provider.endpoint}/${selectedCloudService.value}`
      } else if (provider.id === 'google') {
        endpoint = `${provider.endpoint}?type=${selectedCloudService.value}`
      }
    }

    const response = await apiRequest(endpoint)

    if (response.success && response.all_cidrs) {
      // Append to excluded IPs
      if (excludedIPs.value.trim()) {
        excludedIPs.value = excludedIPs.value.trim() + ', ' + response.all_cidrs
      } else {
        excludedIPs.value = response.all_cidrs
      }

      cloudFetchCount.value = response.count || 0
      cloudFetchLastUpdated.value = new Date().toLocaleTimeString()

      // Auto-clear success message after 5 seconds
      setTimeout(() => {
        cloudFetchCount.value = 0
      }, 5000)
    } else {
      cloudFetchError.value = response.error || `Failed to fetch ${provider.name} IPs`
    }
  } catch (err) {
    cloudFetchError.value = err.message || `Failed to fetch IPs`
  } finally {
    cloudFetchLoading.value = false
  }
}

// Copy to clipboard with fallback for HTTP
async function copyToClipboard(text) {
  if (!text) return

  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
    } else {
      // Fallback for HTTP contexts
      const textArea = document.createElement('textarea')
      textArea.value = text
      textArea.style.position = 'fixed'
      textArea.style.left = '-999999px'
      textArea.style.top = '-999999px'
      document.body.appendChild(textArea)
      textArea.focus()
      textArea.select()
      document.execCommand('copy')
      textArea.remove()
    }
  } catch (err) {
    console.error('Failed to copy:', err)
  }
}

</script>

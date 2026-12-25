<template>
  <div class="min-h-screen">
    <!-- Modern Clean Header -->
    <div>
      <div>
        <div class="phead">
          <div>
            <span class="k">[ VPN · CONNECTIONS ]</span>
            <h1>VPN Connections</h1>
            <p class="sub">All peers and clients across WireGuard, OpenVPN, and IPSec</p>
          </div>
          <div class="flex items-center space-x-3">
            <button
              v-if="activeTab === 'connect'"
              @click="connectTabRef?.openCreateTokenModal()"
              class="btn btn-primary btn-sm"
            >
              <PlusIcon class="h-4 w-4" aria-hidden="true" />
              Create Enrollment Token
            </button>
            <span class="dx-live"><span class="pdot"></span> Live</span>
          </div>
        </div>
      </div>
    </div>

    <div class="pb-8">
      <!-- Tab Navigation -->
      <div class="tabs">
        <button
          @click="activeTab = 'connections'"
          class="tab inline-flex items-center gap-2"
          :class="activeTab === 'connections' ? 'active' : ''"
        >
          <RectangleStackIcon style="width:15px;height:15px" aria-hidden="true" />
          All Connections
          <span class="c">{{ totalItems }}</span>
        </button>
        <button
          @click="activeTab = 'connect'"
          class="tab inline-flex items-center gap-2"
          :class="activeTab === 'connect' ? 'active' : ''"
        >
          <LinkIcon style="width:15px;height:15px" aria-hidden="true" />
          Connect Clients
          <span v-if="connectClientsCount > 0" class="c">{{ connectClientsCount }}</span>
        </button>
        <button
          @click="activeTab = 'templates'"
          class="tab inline-flex items-center gap-2"
          :class="activeTab === 'templates' ? 'active' : ''"
        >
          <DocumentDuplicateIcon style="width:15px;height:15px" aria-hidden="true" />
          Templates
          <span v-if="totalTemplates > 0" class="c">{{ totalTemplates }}</span>
        </button>
        <button
          @click="activeTab = 'site-to-site'"
          class="tab inline-flex items-center gap-2"
          :class="activeTab === 'site-to-site' ? 'active' : ''"
        >
          <ArrowsRightLeftIcon style="width:15px;height:15px" aria-hidden="true" />
          Site-to-Site
          <span v-if="s2sLinkCount > 0" class="c">{{ s2sLinkCount }}</span>
        </button>
        <button
          @click="activeTab = 'gap-analyzer'"
          class="tab inline-flex items-center gap-2"
          :class="activeTab === 'gap-analyzer' ? 'active' : ''"
        >
          <ScaleIcon style="width:15px;height:15px" aria-hidden="true" />
          Gap Analyzer
        </button>
        <button
          @click="activeTab = 'migration-jobs'"
          class="tab inline-flex items-center gap-2"
          :class="activeTab === 'migration-jobs' ? 'active' : ''"
        >
          <ArrowPathRoundedSquareIcon style="width:15px;height:15px" aria-hidden="true" />
          Migration Jobs
        </button>
      </div>

      <!-- Gap Analyzer Tab Content -->
      <div v-if="activeTab === 'gap-analyzer'">
        <GapAnalyzer />
      </div>

      <!-- Migration Jobs Tab Content -->
      <div v-if="activeTab === 'migration-jobs'">
        <MigrationJobs />
      </div>

      <!-- Connections Tab Content -->
      <div v-show="activeTab === 'connections'">
        <!-- KPI STRIP. The first three cards own filters.is_connected, the last
             three own filters.protocol; clicking the active card clears its filter. -->
        <div class="if-kpis" style="grid-template-columns:repeat(6,1fr)">
          <!-- Total Connections -->
          <button type="button" class="if-kpi is-clickable" v-bind="statusCard(null)">
            <div class="top">
              <span class="l">Total Connections</span>
              <div class="mk" style="background:rgba(0,205,171,.1)">
                <UsersIcon style="width:20px;height:20px;color:var(--teal)" />
              </div>
            </div>
            <div class="v">{{ totalItems }}</div>
            <div class="d">All VPN connections</div>
            <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
          </button>

          <!-- Connected -->
          <button type="button" class="if-kpi is-clickable" v-bind="statusCard(true)">
            <div class="top">
              <span class="l">Connected</span>
              <div class="mk" style="background:rgba(0,205,171,.1)">
                <CheckCircleIcon style="width:20px;height:20px;color:var(--teal)" />
              </div>
            </div>
            <div class="v" style="color:var(--teal)">{{ connectedCount }}</div>
            <div class="d">Currently active</div>
            <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
          </button>

          <!-- Disconnected -->
          <button type="button" class="if-kpi is-clickable" v-bind="statusCard(false)">
            <div class="top">
              <span class="l">Disconnected</span>
              <div class="mk" style="background:rgba(120,130,140,.14)">
                <XCircleIcon style="width:20px;height:20px;color:var(--fg-4)" />
              </div>
            </div>
            <div class="v">{{ totalItems - connectedCount }}</div>
            <div class="d">Currently inactive</div>
            <div class="accent" style="background:linear-gradient(90deg,var(--fg-4),transparent)"></div>
          </button>

          <!-- WireGuard -->
          <button type="button" class="if-kpi is-clickable" v-bind="protocolCard('wireguard')">
            <div class="top">
              <span class="l">WireGuard</span>
              <div class="mk" style="background:rgba(136,23,26,.14)">
                <ProtocolLogo protocol="wireguard" size="md" />
              </div>
            </div>
            <div class="v">{{ wireguardCount }}</div>
            <div class="d">WireGuard peers</div>
            <div class="accent" style="background:linear-gradient(90deg,#88171A,transparent)"></div>
          </button>

          <!-- OpenVPN -->
          <button type="button" class="if-kpi is-clickable" v-bind="protocolCard('openvpn')">
            <div class="top">
              <span class="l">OpenVPN</span>
              <div class="mk" style="background:rgba(234,126,32,.14)">
                <ProtocolLogo protocol="openvpn" size="md" />
              </div>
            </div>
            <div class="v">{{ openvpnCount }}</div>
            <div class="d">OpenVPN clients</div>
            <div class="accent" style="background:linear-gradient(90deg,#EA7E20,transparent)"></div>
          </button>

          <!-- IPSec -->
          <button type="button" class="if-kpi is-clickable" v-bind="protocolCard('ipsec')">
            <div class="top">
              <span class="l">IPSec</span>
              <div class="mk" style="background:rgba(37,99,235,.14)">
                <ProtocolLogo protocol="ipsec" size="md" />
              </div>
            </div>
            <div class="v">{{ ipsecCount }}</div>
            <div class="d">IPSec/IKEv2 connections</div>
            <div class="accent" style="background:linear-gradient(90deg,#2563EB,transparent)"></div>
          </button>
        </div>

        <!-- TOOLBAR -->
        <div class="if-tools">
          <!-- View Toggle -->
          <div class="if-vtog">
            <AppTooltip text="Table View">
              <button
                @click="viewMode = 'table'"
                :class="viewMode === 'table' ? 'on' : ''"
              >
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18M3 14h18M9 4v16"/></svg>
              </button>
            </AppTooltip>
            <AppTooltip text="Card View">
              <button
                @click="viewMode = 'cards'"
                :class="viewMode === 'cards' ? 'on' : ''"
              >
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/></svg>
              </button>
            </AppTooltip>
            <AppTooltip text="Geo View">
              <button
                @click="viewMode = 'geo'"
                :class="viewMode === 'geo' ? 'on' : ''"
              >
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c2.5 2.5 4 5.5 4 9s-1.5 6.5-4 9c-2.5-2.5-4-5.5-4-9s1.5-6.5 4-9z"/></svg>
              </button>
            </AppTooltip>
          </div>

          <!-- Search -->
          <div class="if-search">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="7"/><path d="M21 21l-4-4"/></svg>
            <input
              type="text"
              v-model="filters.search"
              placeholder="Search connections..."
            />
          </div>

            <!-- Protocol Filter -->
            <Menu as="div" class="relative inline-block">
              <MenuButton class="if-sel">
                {{ protocolLabel }}
                <ChevronDownIcon aria-hidden="true" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-2 w-48 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.protocol = null" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <UsersIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        All Protocols
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.protocol = 'wireguard'" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <svg class="mr-3 size-5 fill-proto-wireguard" viewBox="0 0 24 24"  aria-hidden="true"><path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/></svg>
                        WireGuard
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.protocol = 'openvpn'" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <svg class="mr-3 size-5 fill-proto-openvpn" viewBox="0 0 24 24"  aria-hidden="true"><path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/></svg>
                        OpenVPN
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.protocol = 'ipsec'" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <StrongSwanIcon :class="[active ? 'text-text' : 'text-proto-ipsec', 'mr-3 size-5']" aria-hidden="true" />
                        IPSec
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>

            <!-- Interface Filter -->
            <Menu as="div" class="relative inline-block">
              <MenuButton class="if-sel">
                {{ interfaceLabel }}
                <ChevronDownIcon aria-hidden="true" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg max-h-64 overflow-y-auto">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.interface_name = null" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <GlobeAltIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        All Interfaces
                      </button>
                    </MenuItem>
                    <MenuItem v-for="ifaceName in availableInterfaces" :key="ifaceName" v-slot="{ active }">
                      <button @click="filters.interface_name = ifaceName" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left', filters.interface_name === ifaceName ? 'font-semibold' : '']">
                        <GlobeAltIcon :class="[active ? 'text-text' : 'text-primary-500', 'mr-3 size-4']" aria-hidden="true" />
                        {{ ifaceName }}
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>

            <!-- Status Filter -->
            <Menu as="div" class="relative inline-block">
              <MenuButton class="if-sel">
                {{ statusLabel }}
                <ChevronDownIcon aria-hidden="true" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-2 w-48 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.is_connected = null" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <CheckCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        All Status
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.is_connected = true" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <CheckCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        Connected
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.is_connected = false" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <XCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        Disconnected
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>

          <div class="flex items-center gap-2" style="margin-left:auto">
            <!-- Add Connection Dropdown -->
            <Menu as="div" class="relative inline-block">
              <MenuButton class="btn btn-primary btn-sm">
                <PlusIcon class="h-4 w-4" />
                Add Connection
                <ChevronDownIcon class="h-4 w-4" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="startAddConnection('simple')"
                        :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                      >
                        <BoltIcon class="mr-3 h-5 w-5 text-primary-500" />
                        <div>
                          <div class="font-medium">Add Simple</div>
                          <div class="text-xs text-text-secondary">Quick creation with essentials</div>
                        </div>
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="startAddConnection('manual')"
                        :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                      >
                        <Cog6ToothIcon class="mr-3 h-5 w-5 text-secondary-500" />
                        <div>
                          <div class="font-medium">Add Manually</div>
                          <div class="text-xs text-text-secondary">Full configuration options</div>
                        </div>
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="startAddConnection('template')"
                        :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                      >
                        <DocumentDuplicateIcon class="mr-3 h-5 w-5 text-info-500" />
                        <div>
                          <div class="font-medium">Add from Template</div>
                          <div class="text-xs text-text-secondary">Use existing template</div>
                        </div>
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>

            <!-- Refresh -->
            <button
              @click="fetchConnections"
              :disabled="loading"
              class="btn btn-ghost btn-sm"
            >
              <ArrowPathIcon :class="['h-4 w-4', loading && 'animate-spin']" />
              Refresh
            </button>
          </div>
        </div>

        <!-- Loading State -->
        <div v-if="loading" class="pb-12">
          <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
            <div class="px-4 py-12 text-center bg-surface">
              <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
              <p class="mt-2 text-sm text-text-secondary">Loading connections...</p>
            </div>
          </div>
        </div>

        <!-- Error State -->
        <div v-else-if="error" class="pb-12">
          <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
            <div class="px-4 py-12 text-center bg-surface">
              <p class="text-sm text-primary-600 dark:text-primary-400">{{ error }}</p>
              <button
                @click="fetchConnections"
                class="mt-4 inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
              >
                <ArrowPathIcon class="h-4 w-4" />
                Retry
              </button>
            </div>
          </div>
        </div>

        <!-- Table View -->
        <div v-else-if="viewMode === 'table' && sortedConnections.length > 0" class="pb-12">
          <div class="if-table panel" style="margin:18px 0 0">
            <div class="ph">
              <span class="hl"><span class="gi"><UsersIcon /></span> Connections</span>
              <div class="flex items-center" style="gap:12px">
                <span style="font-size:11px;color:var(--fg-4);font-family:var(--mono)">{{ sortedConnections.length }} total</span>
                <!-- Pagination Controls -->
                <button
                  @click="currentPage = Math.max(1, currentPage - 1)"
                  :disabled="currentPage === 1"
                  class="btn btn-ghost btn-sm"
                  :class="{ 'opacity-40 cursor-not-allowed': currentPage === 1 }"
                >
                  <ChevronLeftIcon class="h-4 w-4" />
                </button>
                <span style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">
                  {{ ((currentPage - 1) * pageSize) + 1 }}-{{ Math.min(currentPage * pageSize, sortedConnections.length) }} of {{ sortedConnections.length }}
                </span>
                <button
                  @click="currentPage = Math.min(totalPages, currentPage + 1)"
                  :disabled="currentPage === totalPages"
                  class="btn btn-ghost btn-sm"
                  :class="{ 'opacity-40 cursor-not-allowed': currentPage === totalPages }"
                >
                  <ChevronRightIcon class="h-4 w-4" />
                </button>
              </div>
            </div>
            <!-- Bulk Action Bar -->
            <div v-if="selectedConnections.length > 0" class="p-3 flex items-center justify-between" style="background:rgba(0,205,171,.08);border-bottom:1px solid var(--line)">
              <span class="text-sm font-medium" style="color:var(--teal)">
                {{ selectedConnections.length }} connection{{ selectedConnections.length !== 1 ? 's' : '' }} selected
              </span>
              <div class="flex items-center space-x-2">
                <button @click="bulkDeleteSelected" :disabled="bulkDeleting" class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-white bg-error-600 hover:bg-error-700 rounded-md disabled:opacity-50">
                  <TrashIcon class="w-4 h-4 mr-1.5" />
                  {{ bulkDeleting ? 'Deleting...' : 'Delete Selected' }}
                </button>
                <button @click="selectedConnections = []" class="px-3 py-1.5 text-sm text-text-secondary hover:text-text">
                  Clear
                </button>
              </div>
            </div>

            <div class="overflow-x-auto">
              <table class="tbl">
                <thead>
                  <tr>
                    <th style="width:30px">
                      <AppCheckbox :model-value="allConnectionsSelected" size="sm" @update:model-value="toggleSelectAll" />
                    </th>
                    <th>
                      <button @click="sortBy('connection_name')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                        Connection Name
                        <span class="ml-1 flex-none">
                          <ChevronDownIcon v-if="sortColumn === 'connection_name' && sortOrder === 'desc'" class="h-4 w-4" />
                          <ChevronUpIcon v-else-if="sortColumn === 'connection_name' && sortOrder === 'asc'" class="h-4 w-4" />
                          <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                        </span>
                      </button>
                    </th>
                    <th>
                      <button @click="sortBy('protocol')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                        Protocol
                        <span class="ml-1 flex-none">
                          <ChevronDownIcon v-if="sortColumn === 'protocol' && sortOrder === 'desc'" class="h-4 w-4" />
                          <ChevronUpIcon v-else-if="sortColumn === 'protocol' && sortOrder === 'asc'" class="h-4 w-4" />
                          <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                        </span>
                      </button>
                    </th>
                    <th>
                      <button @click="sortBy('interface_name')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                        Interface
                        <span class="ml-1 flex-none">
                          <ChevronDownIcon v-if="sortColumn === 'interface_name' && sortOrder === 'desc'" class="h-4 w-4" />
                          <ChevronUpIcon v-else-if="sortColumn === 'interface_name' && sortOrder === 'asc'" class="h-4 w-4" />
                          <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                        </span>
                      </button>
                    </th>
                    <th>Endpoint</th>
                    <th>
                      <button @click="sortBy('is_connected')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                        Status
                        <span class="ml-1 flex-none">
                          <ChevronDownIcon v-if="sortColumn === 'is_connected' && sortOrder === 'desc'" class="h-4 w-4" />
                          <ChevronUpIcon v-else-if="sortColumn === 'is_connected' && sortOrder === 'asc'" class="h-4 w-4" />
                          <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                        </span>
                      </button>
                    </th>
                    <th style="text-align:right">Actions</th>
                  </tr>
                </thead>
                <tbody class="bg-surface divide-y divide-border">
                  <tr v-for="conn in paginatedConnections" :key="`${conn.protocol}-${conn.id}`" class="hover:bg-surface-secondary transition-colors" :class="isConnectionSelected(conn) ? 'bg-primary-50 dark:bg-primary-900/20' : ''">
                    <td style="width:30px">
                      <AppCheckbox :model-value="isConnectionSelected(conn)" size="sm" @update:model-value="toggleConnectionSelection(conn)" />
                    </td>
                    <td>
                      <div class="flex items-center space-x-3">
                        <PeerAvatar :peer-type="getConnectionType(conn)" size="md" />
                        <div class="min-w-0">
                          <div class="text-sm font-medium text-text truncate">{{ conn.connection_name }}</div>
                          <div class="ip" style="font-size:11px">
                            {{ conn.identifier ? truncateKey(conn.identifier) : conn.certificate_cn || '-' }}
                          </div>
                          <div v-if="extractConnectionIP(conn)" class="ip truncate" style="font-size:11px" :title="extractConnectionIP(conn)">
                            {{ truncateIP(extractConnectionIP(conn)) }}
                          </div>
                        </div>
                      </div>
                    </td>
                    <td>
                      <div class="flex items-center" :title="getProtocolDisplayName(conn.protocol, conn.obfuscation_enabled)">
                        <!-- AmneziaWG (when parent interface has obfuscation enabled) -->
                        <ProtocolLogo v-if="conn.protocol === 'wireguard' && conn.obfuscation_enabled" protocol="amneziawg" size="md" />
                        <!-- WireGuard Official Logo -->
                        <ProtocolLogo v-else-if="conn.protocol === 'wireguard'" protocol="wireguard" size="md" />
                        <!-- OpenVPN Official Logo -->
                        <ProtocolLogo v-else-if="conn.protocol === 'openvpn'" protocol="openvpn" size="md" />
                        <!-- IPSec Icon -->
                        <ProtocolLogo v-else protocol="ipsec" size="md" />
                      </div>
                    </td>
                    <td class="ip">
                      {{ conn.interface_name }}
                    </td>
                    <td>
                      <div v-if="conn.endpoint" class="flex items-center space-x-2">
                        <div
                          v-if="geolocationAvailable && getGeoData(conn.endpoint)"
                          class="cursor-pointer"
                          @mouseenter="showTooltip($event, conn.endpoint)"
                          @mouseleave="hideTooltip"
                        >
                          <FlagIcon
                            :country-code="getGeoData(conn.endpoint)?.country_code || 'XX'"
                            :country-name="getGeoData(conn.endpoint)?.country"
                            :show-tooltip="false"
                            size="md"
                          />
                        </div>
                        <span class="ip" :title="conn.endpoint">{{ formatEndpoint(conn.endpoint) }}</span>
                      </div>
                      <span v-else class="text-sm text-text-tertiary">-</span>
                    </td>
                    <td>
                      <div class="flex flex-col gap-1">
                        <div class="flex items-center gap-1.5">
                          <span class="pill" :class="conn.is_connected ? 'on' : 'off'">
                            <span class="pdot"></span>
                            {{ conn.is_connected ? 'Connected' : 'Disconnected' }}
                          </span>
                          <span
                            v-if="conn.connection_method && getConnectionMethodBadge(conn.connection_method)"
                            :class="getConnectionMethodBadge(conn.connection_method).classes"
                            class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset"
                          >
                            {{ getConnectionMethodBadge(conn.connection_method).label }}
                          </span>
                          <span
                            v-if="conn.mtu_warning"
                            :title="`MTU ${conn.mtu_warning.interface_mtu} exceeds recommended ${conn.mtu_warning.recommended_mtu}. ${conn.mtu_warning.tx_dropped || 0} packets dropped.`"
                            class="pill warn cursor-help"
                          >
                            <ExclamationTriangleIcon class="h-3 w-3" />
                            MTU
                          </span>
                        </div>
                        <div v-if="conn.last_handshake" class="text-xs text-text-secondary">
                          Last seen: {{ formatDate(conn.last_handshake) }}
                        </div>
                      </div>
                    </td>
                    <td>
                      <div class="if-acts">
                        <!-- Download/View Config -->
                        <AppTooltip :text="conn.protocol === 'wireguard' ? 'Download Config' : 'View/Download Config'">
                          <button @click="downloadConfig(conn)">
                            <ArrowDownTrayIcon class="h-5 w-5" />
                          </button>
                        </AppTooltip>
                        <!-- VPN Exit Routing (if overlay client) -->
                        <AppTooltip v-if="isOverlayConnection(conn)" text="Configure VPN Exit Routing">
                          <button @click="openRoutingConfig(conn)">
                            <GlobeAltIcon class="h-5 w-5" />
                          </button>
                        </AppTooltip>
                        <!-- Clone / Move -->
                        <AppTooltip text="Clone / Move to another interface">
                          <button @click="openCloneMoveDialog(conn)">
                            <ArrowsRightLeftIcon class="h-5 w-5" />
                          </button>
                        </AppTooltip>
                        <!-- Edit -->
                        <AppTooltip text="Edit">
                          <button @click="editConnection(conn)">
                            <PencilIcon class="h-5 w-5" />
                          </button>
                        </AppTooltip>
                        <!-- Regenerate Certificate (OpenVPN only) -->
                        <AppTooltip v-if="conn.protocol === 'openvpn'" text="Regenerate Certificate">
                          <button @click="regenerateCertificate(conn)" :disabled="regeneratingCert" :class="regeneratingCert ? 'opacity-50' : ''">
                            <ArrowPathIcon class="h-5 w-5" :class="{ 'animate-spin': regeneratingCert }" />
                          </button>
                        </AppTooltip>
                        <!-- Disconnect (OpenVPN only when connected) -->
                        <AppTooltip v-if="conn.is_connected && conn.protocol === 'openvpn'" text="Disconnect">
                          <button @click="disconnectConnection(conn)">
                            <XMarkIcon class="h-5 w-5" />
                          </button>
                        </AppTooltip>
                        <!-- Delete -->
                        <AppTooltip text="Delete">
                          <button class="del" @click="confirmDelete(conn)">
                            <TrashIcon class="h-5 w-5" />
                          </button>
                        </AppTooltip>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <!-- Bottom Pagination Info -->
            <div v-if="sortedConnections.length > 0" class="flex items-center" style="padding:14px 18px;border-top:1px solid var(--line)">
              <p style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">
                Showing {{ ((currentPage - 1) * pageSize) + 1 }} to {{ Math.min(currentPage * pageSize, sortedConnections.length) }} of {{ sortedConnections.length }} connection(s)
              </p>
            </div>
          </div>
        </div>

        <!-- Card View -->
        <div v-else-if="viewMode === 'cards' && sortedConnections.length > 0" class="pb-12">
          <div class="if-cards">
            <div
              v-for="conn in paginatedConnections"
              :key="`card-${conn.protocol}-${conn.id}`"
              class="if-card"
            >
              <div class="flex flex-1 flex-col w-full items-center">
                <!-- Protocol roundel -->
                <div class="if-ring" :style="{ background: conn.protocol === 'wireguard' && conn.obfuscation_enabled ? 'rgba(99,102,241,.16)' : conn.protocol === 'wireguard' ? 'rgba(136,23,26,.14)' : conn.protocol === 'openvpn' ? 'rgba(234,126,32,.14)' : 'rgba(37,99,235,.14)' }">
                  <ProtocolLogo :protocol="conn.protocol === 'wireguard' && conn.obfuscation_enabled ? 'amneziawg' : conn.protocol" size="lg" />
                </div>

                <!-- Connection Name -->
                <div class="nm">{{ conn.connection_name }}</div>

                <!-- Interface -->
                <div class="agent">
                  <ServerIcon class="h-3 w-3" />
                  {{ conn.interface_name }}
                </div>

                <!-- Protocol Tag -->
                <span class="ptag" :style="{
                  color: conn.protocol === 'wireguard' && conn.obfuscation_enabled ? '#6366F1' : conn.protocol === 'wireguard' ? '#88171A' : conn.protocol === 'openvpn' ? '#EA7E20' : '#2563EB',
                  background: conn.protocol === 'wireguard' && conn.obfuscation_enabled ? 'rgba(99,102,241,.16)' : conn.protocol === 'wireguard' ? 'rgba(136,23,26,.14)' : conn.protocol === 'openvpn' ? 'rgba(234,126,32,.14)' : 'rgba(37,99,235,.14)'
                }">
                  {{ getProtocolDisplayName(conn.protocol, conn.obfuscation_enabled) }}
                </span>

                <!-- Status -->
                <div class="stat">
                  <span :class="conn.is_connected ? 'a' : ''">{{ conn.is_connected ? 'Connected' : 'Disconnected' }}</span>
                  <span
                    v-if="conn.connection_method && getConnectionMethodBadge(conn.connection_method)"
                    class="c"
                  >
                    {{ getConnectionMethodBadge(conn.connection_method).label }}
                  </span>
                  <span
                    v-if="conn.mtu_warning"
                    :title="`MTU ${conn.mtu_warning.interface_mtu} > recommended ${conn.mtu_warning.recommended_mtu}`"
                    class="pill warn cursor-help"
                  >
                    <ExclamationTriangleIcon class="h-3 w-3" />
                    MTU
                  </span>
                </div>

                <!-- Identifier / Public Key -->
                <div class="agent" style="margin-top:8px">
                  {{ conn.identifier ? truncateKey(conn.identifier) : conn.certificate_cn || '-' }}
                </div>

                <!-- Endpoint with Flag -->
                <div class="agent" style="margin-top:8px">
                  <div
                    v-if="conn.endpoint && geolocationAvailable && getGeoData(conn.endpoint)"
                    class="flex items-center justify-center space-x-2 cursor-pointer"
                    @mouseenter="showTooltip($event, conn.endpoint)"
                    @mouseleave="hideTooltip"
                  >
                    <FlagIcon
                      :country-code="getGeoData(conn.endpoint)?.country_code"
                      :show-tooltip="false"
                      size="md"
                    />
                    <span>{{ formatEndpoint(conn.endpoint) }}</span>
                  </div>
                  <span v-else-if="conn.endpoint" :title="conn.endpoint">{{ formatEndpoint(conn.endpoint) }}</span>
                  <span v-else>No endpoint</span>
                </div>

                <!-- Last Seen -->
                <div v-if="conn.last_handshake" class="agent" style="margin-top:8px">
                  Last seen: {{ formatDate(conn.last_handshake) }}
                </div>
              </div>

              <!-- Card Actions -->
              <div class="if-acts" style="margin-top:14px;width:100%;justify-content:center">
                <!-- Download/View Config -->
                <AppTooltip :text="conn.protocol === 'wireguard' ? 'Download Config' : 'View/Download Config'">
                  <button type="button" @click="downloadConfig(conn)">
                    <ArrowDownTrayIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </AppTooltip>

                <!-- VPN Exit Routing (if overlay client) -->
                <AppTooltip v-if="isOverlayConnection(conn)" text="VPN Exit Routing">
                  <button type="button" @click="openRoutingConfig(conn)">
                    <GlobeAltIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </AppTooltip>

                <!-- Regenerate Certificate (OpenVPN only) -->
                <AppTooltip v-if="conn.protocol === 'openvpn'" text="Regenerate Certificate">
                  <button type="button" @click="regenerateCertificate(conn)" :disabled="regeneratingCert" :class="regeneratingCert ? 'opacity-50' : ''">
                    <ArrowPathIcon class="h-5 w-5" :class="{ 'animate-spin': regeneratingCert }" aria-hidden="true" />
                  </button>
                </AppTooltip>

                <!-- Edit -->
                <AppTooltip text="Edit">
                  <button type="button" @click="editConnection(conn)">
                    <PencilIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </AppTooltip>

                <!-- Delete -->
                <AppTooltip text="Delete">
                  <button type="button" class="del" @click="confirmDelete(conn)">
                    <TrashIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </AppTooltip>
              </div>
            </div>
          </div>

          <!-- Pagination for Cards -->
          <div class="mt-6 flex items-center justify-center" style="gap:10px">
            <button
              @click="currentPage = Math.max(1, currentPage - 1)"
              :disabled="currentPage <= 1"
              class="btn btn-ghost btn-sm"
              :class="{ 'opacity-40 cursor-not-allowed': currentPage <= 1 }"
            >
              <ChevronLeftIcon class="h-4 w-4" />
            </button>
            <span style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">
              {{ ((currentPage - 1) * pageSize) + 1 }}-{{ Math.min(currentPage * pageSize, sortedConnections.length) }} of {{ sortedConnections.length }}
            </span>
            <button
              @click="currentPage = Math.min(totalPages, currentPage + 1)"
              :disabled="currentPage >= totalPages"
              class="btn btn-ghost btn-sm"
              :class="{ 'opacity-40 cursor-not-allowed': currentPage >= totalPages }"
            >
              <ChevronRightIcon class="h-4 w-4" />
            </button>
          </div>
        </div>

        <!-- Geo View -->
        <div v-else-if="viewMode === 'geo'" class="pb-12">
          <PeersGeoGraph
            filter="clients"
            title="VPN Connections Geographic Distribution"
            subtitle="Geographic distribution of VPN connections - Click on markers to view/edit"
            :search-term="filters.search"
            @peer-click="handleConnectionClick"
          />
        </div>

        <!-- Empty State -->
        <div v-else-if="sortedConnections.length === 0 && !loading && !error" class="pb-12">
          <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
            <div class="px-4 py-12 text-center bg-surface">
              <UsersIcon class="mx-auto h-12 w-12 text-text-tertiary" />
              <h3 class="mt-2 text-sm font-semibold text-text">No connections found</h3>
              <p class="mt-1 text-sm text-text-secondary">No VPN connections match your current filters.</p>
            </div>
          </div>
        </div>
      </div>
      <!-- End Connections Tab Content -->

      <!-- Connect Clients Tab Content -->
      <div v-show="activeTab === 'connect'">
        <ConnectClientsTab
          ref="connectTabRef"
          :peers="connectClientPeers"
          :interfaces="wireguardInterfaces"
          :loading="loading"
          :gateway-url="gatewayUrl"
          :geo-data-cache="geoDataCache"
          :geolocation-available="geolocationAvailable"
          @edit-peer="handleConnectClientEdit"
          @delete-peer="handleConnectClientDelete"
          @manage-routing="openRoutingConfig"
        />
      </div>

      <!-- Templates Tab Content -->
      <div v-if="activeTab === 'templates'" class="space-y-6">
        <!-- KPI STRIP. Each card owns one templateProtocolFilter value; clicking
             the active card clears back to all protocols. -->
        <div class="if-kpis" style="grid-template-columns:repeat(4,1fr)">
          <!-- Total Templates -->
          <button type="button" class="if-kpi is-clickable" v-bind="templateCard(null)">
            <div class="top">
              <span class="l">Total Templates</span>
              <div class="mk" style="background:rgba(0,205,171,.1)">
                <DocumentDuplicateIcon style="width:20px;height:20px;color:var(--teal)" />
              </div>
            </div>
            <div class="v">{{ templateStats.total }}</div>
            <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
          </button>

          <!-- WireGuard Templates -->
          <button type="button" class="if-kpi is-clickable" v-bind="templateCard('wireguard')">
            <div class="top">
              <span class="l">WireGuard</span>
              <div class="mk" style="background:rgba(136,23,26,.14)">
                <ProtocolLogo protocol="wireguard" size="md" />
              </div>
            </div>
            <div class="v">{{ templateStats.wireguard }}</div>
            <div class="accent" style="background:linear-gradient(90deg,#88171A,transparent)"></div>
          </button>

          <!-- OpenVPN Templates -->
          <button type="button" class="if-kpi is-clickable" v-bind="templateCard('openvpn')">
            <div class="top">
              <span class="l">OpenVPN</span>
              <div class="mk" style="background:rgba(234,126,32,.14)">
                <ProtocolLogo protocol="openvpn" size="md" />
              </div>
            </div>
            <div class="v">{{ templateStats.openvpn }}</div>
            <div class="accent" style="background:linear-gradient(90deg,#EA7E20,transparent)"></div>
          </button>

          <!-- IPSec Templates -->
          <button type="button" class="if-kpi is-clickable" v-bind="templateCard('ipsec')">
            <div class="top">
              <span class="l">IPSec</span>
              <div class="mk" style="background:rgba(37,99,235,.14)">
                <ProtocolLogo protocol="ipsec" size="md" />
              </div>
            </div>
            <div class="v">{{ templateStats.ipsec }}</div>
            <div class="accent" style="background:linear-gradient(90deg,#2563EB,transparent)"></div>
          </button>

        </div>

        <!-- TOOLBAR -->
        <div class="if-tools">
            <!-- View Toggle -->
            <div class="if-vtog">
              <AppTooltip text="Table View">
                <button
                  @click="templateViewMode = 'table'"
                  :class="templateViewMode === 'table' ? 'on' : ''"
                >
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18M3 14h18M9 4v16"/></svg>
                </button>
              </AppTooltip>
              <AppTooltip text="Card View">
                <button
                  @click="templateViewMode = 'cards'"
                  :class="templateViewMode === 'cards' ? 'on' : ''"
                >
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/></svg>
                </button>
              </AppTooltip>
            </div>

            <!-- Search -->
            <div class="if-search">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="7"/><path d="M21 21l-4-4"/></svg>
              <input
                type="text"
                v-model="templateSearch"
                placeholder="Search templates..."
              />
            </div>

            <!-- Protocol Filter -->
            <Menu as="div" class="relative">
              <MenuButton class="if-sel">
                {{ templateProtocolLabel }}
                <ChevronDownIcon />
              </MenuButton>
              <transition
                enter-active-class="transition ease-out duration-100"
                enter-from-class="transform opacity-0 scale-95"
                enter-to-class="transform opacity-100 scale-100"
                leave-active-class="transition ease-in duration-75"
                leave-from-class="transform opacity-100 scale-100"
                leave-to-class="transform opacity-0 scale-95"
              >
                <MenuItems class="absolute left-0 z-10 mt-2 w-40 origin-top-left rounded-md bg-surface shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="templateProtocolFilter = null"
                        :class="[active ? 'bg-surface-tertiary' : '', 'block w-full px-4 py-2 text-left text-sm text-text']"
                      >
                        All Protocols
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="templateProtocolFilter = 'wireguard'"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center gap-2 w-full px-4 py-2 text-left text-sm text-text']"
                      >
                        <svg class="h-4 w-4 flex-shrink-0 fill-proto-wireguard" viewBox="0 0 24 24"  style="shape-rendering: geometricPrecision;">
                          <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                        </svg>
                        WireGuard
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="templateProtocolFilter = 'openvpn'"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center gap-2 w-full px-4 py-2 text-left text-sm text-text']"
                      >
                        <svg class="h-4 w-4 flex-shrink-0 fill-proto-openvpn" viewBox="0 0 24 24"  style="shape-rendering: geometricPrecision;">
                          <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                        </svg>
                        OpenVPN
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="templateProtocolFilter = 'ipsec'"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center gap-2 w-full px-4 py-2 text-left text-sm text-text']"
                      >
                        <svg class="h-4 w-4 flex-shrink-0 fill-proto-ipsec" viewBox="0 0 80 50" >
                          <path fill-rule="evenodd" d="M79.54,8.91c-1.1-.81-2.12-.6-3.65-.16-.36,.08-.72,.16-1.08,.24-.74-.16-1.66-.69-2.25-1.08-1.27-.86-.51-1.24-.24-2.33,.15-.61,.06-1.38-.08-1.93-.04-.2-.08-.4-.12-.6-.29-.47-1.87-1.25-2.45-1.52-1.23-.58-2.54-1.06-4.09-1.36-3.82-.74-8.23,1.19-9.35,3.45-.35,.7-.64,1.76-.48,2.73,.74,4.55,3.54,4.87,5.78,7.66,2.15,2.68,4.61,5.4,5.86,8.95,2.3,6.53-2.01,12.33-5.82,15.05-1.98,1.41-4.36,2.8-7.26,3.25,.24,.82,.48,1.63,.72,2.45,.58,1.81,.38,3.89,.32,5.82,1.87-.12,3.72-.79,5.26-1.32,8.22-2.86,12.22-8.15,15.01-16.29,1.54-4.49,.79-10.31-1.12-13.84-.72-1.33-1.67-2.43-2.57-3.57-.71-.9-2.2-2.58-3.25-3.05-.07-.08-.13-.16-.2-.24,1.42,.05,2.84,.11,4.25,.16,1.89,.29,4.02-.19,5.38-.52,1.07-.26,1.56-.25,2.09-1-.04-.53-.32-.68-.64-.92Zm-19.98,15.13c-.98-4.36-4.77-6.5-7.83-8.83-.97-.74-1.68-2.07-2.33-3.13-.77-1.27-1.91-3.78-1.52-5.98,.19-1.08,.49-2.11,.68-3.05-4.1-.23-8.77-.95-12.6-.24-8.21,1.52-13.17,6.51-16.73,12.52-1.06,1.79-2.35,3.44-3.29,5.22-.91,1.72-1.41,3.71-2.13,5.5-1.95,4.87-3.9,9.65-8.19,12.4C4.03,39.46,2.35,40.84,0,40.85v9.11c5.58,.01,11.16,.03,16.73,.04-.03-.67-.05-1.34-.08-2.01,0-3.08,.5-5.5,1.52-7.62,2.44-5.06,4.85-7.49,9.51-10.31,.92-.56,1.96-.66,3.01-1.12,1.87-.83,5.35-1.18,7.91-.68,4.06,.79,7.2,2.33,9.79,4.57,.87,.75,1.57,1.72,2.45,2.45v.08c.01-.08,.03-.16,.04-.24,1.21,.55,3.34-.89,4.05-1.36,2.72-1.81,5.62-5.21,4.61-9.71Z"/>
                        </svg>
                        IPSec/IKEv2
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>

          <!-- Create Button -->
          <button
            @click="openTemplateCreationDialog"
            class="btn btn-primary btn-sm"
            style="margin-left:auto"
          >
            <PlusIcon class="h-4 w-4" />
            Create Template
          </button>
        </div>

        <!-- Empty State -->
        <div v-if="filteredUnifiedTemplates.length === 0" class="card py-12 text-center rounded-xl">
          <DocumentDuplicateIcon class="mx-auto h-12 w-12 text-text-secondary" />
          <h3 class="mt-2 text-sm font-semibold text-text">No templates found</h3>
          <p class="mt-1 text-sm text-text-secondary">
            {{ templateSearch ? 'Try a different search term' : 'Get started by creating a new template' }}
          </p>
        </div>

        <!-- Table View -->
        <div v-else-if="templateViewMode === 'table'" class="if-table panel" style="margin:18px 0 0">
          <div class="ph">
            <span class="hl"><span class="gi"><DocumentDuplicateIcon /></span> Templates</span>
            <span style="font-size:11px;color:var(--fg-4);font-family:var(--mono)">{{ filteredUnifiedTemplates.length }} total</span>
          </div>
          <div class="overflow-x-auto">
            <table class="tbl">
              <thead>
                <tr>
                  <th>
                    <button @click="sortTemplatesBy('protocol')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Protocol
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="templateSortColumn === 'protocol' && templateSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="templateSortColumn === 'protocol' && templateSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortTemplatesBy('template_name')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Template Name
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="templateSortColumn === 'template_name' && templateSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="templateSortColumn === 'template_name' && templateSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortTemplatesBy('interface_name')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Interface
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="templateSortColumn === 'interface_name' && templateSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="templateSortColumn === 'interface_name' && templateSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortTemplatesBy('tunnel_type')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Tunnel Type
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="templateSortColumn === 'tunnel_type' && templateSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="templateSortColumn === 'tunnel_type' && templateSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>Networks</th>
                  <th style="text-align:right">Actions</th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr v-for="template in sortedTemplates" :key="`${template.protocol}-${template.id}`" class="hover:bg-surface-secondary">
                  <!-- Protocol -->
                  <td>
                    <div class="flex items-center gap-2">
                      <!-- WireGuard -->
                      <ProtocolLogo v-if="template.protocol === 'wireguard'" protocol="wireguard" size="md" />
                      <!-- IPSec/IKEv2 (strongSwan) -->
                      <ProtocolLogo v-else-if="template.protocol === 'ipsec'" protocol="ipsec" size="md" />
                      <!-- OpenVPN -->
                      <ProtocolLogo v-else protocol="openvpn" size="md" />
                    </div>
                  </td>
                  <!-- Template Name -->
                  <td>
                    <div class="flex items-center">
                      <div>
                        <div class="text-sm font-medium text-text">{{ template.template_name }}</div>
                        <div v-if="template.description" class="text-xs text-text-secondary truncate max-w-xs">{{ template.description }}</div>
                      </div>
                    </div>
                  </td>
                  <!-- Interface -->
                  <td class="ip">
                    {{ template.interface_name || 'N/A' }}
                  </td>
                  <!-- Tunnel Type -->
                  <td>
                    <span class="pill" :class="template.tunnel_type === 'full' ? 'used' : 'off'">
                      {{ template.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}
                    </span>
                  </td>
                  <!-- Networks -->
                  <td class="px-6 py-4 text-sm text-text">
                    <div v-if="template.tunnel_type === 'split'" class="space-y-1">
                      <!-- WireGuard Networks -->
                      <template v-if="template.protocol === 'wireguard'">
                        <div v-if="template.server_networks?.length" class="text-xs">
                          <span class="font-medium">Server:</span> {{ template.server_networks.length }}
                        </div>
                        <div v-if="template.peer_networks?.length" class="text-xs">
                          <span class="font-medium">Peer:</span> {{ template.peer_networks.length }}
                        </div>
                      </template>
                      <!-- IPSec Traffic Selectors -->
                      <template v-else-if="template.protocol === 'ipsec'">
                        <div v-if="template.local_ts?.length" class="text-xs">
                          <span class="font-medium">Local:</span> {{ template.local_ts.length }}
                        </div>
                        <div v-if="template.remote_ts?.length" class="text-xs">
                          <span class="font-medium">Remote:</span> {{ template.remote_ts.length }}
                        </div>
                      </template>
                      <!-- OpenVPN Networks -->
                      <template v-else>
                        <div v-if="template.push_routes?.length" class="text-xs">
                          <span class="font-medium">Push:</span> {{ template.push_routes.length }}
                        </div>
                        <div v-if="template.iroute?.length" class="text-xs">
                          <span class="font-medium">iRoute:</span> {{ template.iroute.length }}
                        </div>
                      </template>
                    </div>
                    <span v-else class="text-xs text-text-secondary">All traffic (0.0.0.0/0)</span>
                  </td>
                  <!-- Actions -->
                  <td>
                    <div class="if-acts">
                      <AppTooltip text="Edit template">
                        <button @click="openEditTemplateModal(template)">
                          <PencilIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <AppTooltip text="Delete template">
                        <button class="del" @click="confirmDeleteTemplate(template)">
                          <TrashIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Card View -->
        <div v-else class="pb-12">
          <div class="if-cards">
            <div
              v-for="template in filteredUnifiedTemplates"
              :key="`card-${template.protocol}-${template.id}`"
              class="if-card"
            >
              <div class="flex flex-1 flex-col w-full items-center">
                <!-- Protocol roundel -->
                <div class="if-ring" :style="{ background: template.protocol === 'wireguard' ? 'rgba(136,23,26,.14)' : template.protocol === 'openvpn' ? 'rgba(234,126,32,.14)' : 'rgba(37,99,235,.14)' }">
                  <ProtocolLogo :protocol="template.protocol === 'wireguard' ? 'wireguard' : template.protocol === 'openvpn' ? 'openvpn' : 'ipsec'" size="lg" />
                </div>

                <!-- Template Name -->
                <div class="nm">{{ template.template_name }}</div>

                <!-- Interface -->
                <div class="agent">
                  <ServerIcon class="h-3 w-3" />
                  {{ template.interface_name || 'No interface' }}
                </div>

                <!-- Protocol Tag -->
                <span class="ptag" :style="{
                  color: template.protocol === 'wireguard' ? '#88171A' : template.protocol === 'openvpn' ? '#EA7E20' : '#2563EB',
                  background: template.protocol === 'wireguard' ? 'rgba(136,23,26,.14)' : template.protocol === 'openvpn' ? 'rgba(234,126,32,.14)' : 'rgba(37,99,235,.14)'
                }">
                  {{ template.protocol === 'wireguard' ? 'WireGuard' : template.protocol === 'ipsec' ? 'IPSec/IKEv2' : 'OpenVPN' }}
                </span>

                <!-- Tunnel Type + Networks Count -->
                <div class="stat">
                  <span :class="template.tunnel_type === 'full' ? 'a' : ''">{{ template.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}</span>
                  <span v-if="template.tunnel_type === 'split'" class="c">
                    <UsersIcon class="h-3 w-3" />
                    <template v-if="template.protocol === 'wireguard'">{{ (template.server_networks?.length || 0) + (template.peer_networks?.length || 0) }}</template>
                    <template v-else-if="template.protocol === 'ipsec'">{{ (template.local_ts?.length || 0) + (template.remote_ts?.length || 0) }}</template>
                    <template v-else>{{ (template.push_routes?.length || 0) + (template.iroute?.length || 0) }}</template>
                  </span>
                </div>

                <!-- Client Type Badge -->
                <div class="agent" style="margin-top:8px">
                  <span :class="[getTemplateTypeBadgeClass(template), 'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset']">
                    {{ formatTemplateType(template) }}
                  </span>
                </div>
              </div>

              <!-- Card Actions -->
              <div class="if-acts" style="margin-top:14px;width:100%;justify-content:center">
                <!-- Edit -->
                <AppTooltip text="Edit Template">
                  <button type="button" @click="openEditTemplateModal(template)">
                    <PencilIcon class="h-5 w-5" />
                  </button>
                </AppTooltip>

                <!-- Delete -->
                <AppTooltip text="Delete Template">
                  <button type="button" class="del" @click="confirmDeleteTemplate(template)">
                    <TrashIcon class="h-5 w-5" />
                  </button>
                </AppTooltip>
              </div>
            </div>
          </div>
        </div>
      </div>
      <!-- End Templates Tab Content -->

      <!-- Site-to-Site Tab Content -->
      <div v-show="activeTab === 'site-to-site'">
        <SiteToSiteTab ref="s2sTabRef" @count-updated="s2sLinkCount = $event" />
      </div>
    </div>

    <!-- Geolocation Tooltip with Map -->
    <GeolocationTooltip
      :geo-data="tooltipGeoData"
      :target-element="tooltipTargetElement"
      :is-visible="tooltipVisible"
    />

    <!-- Peer Routing Config Modal -->
    <PeerRoutingConfig
      v-if="routingConfigPeer"
      :peer="routingConfigPeer"
      :client-protocol="routingConfigPeer.protocol"
      :is-open="showRoutingConfig"
      :provider-interface-id="overlayProviderInterfaceId"
      :server-interface-id="routingConfigPeer?.interface_id"
      @close="closeRoutingConfig"
      @saved="handleRoutingSaved"
    />

    <!-- WireGuard Template Modal -->
    <PeerTemplateModal
      v-if="showWireguardTemplateModal"
      :is-open="showWireguardTemplateModal"
      :template="selectedTemplate"
      @close="closeTemplateModal"
      @saved="handleTemplateSaved"
    />

    <!-- OpenVPN Template Modal (Extended) -->
    <ClientTemplateModal
      v-if="showOpenvpnTemplateModal"
      :is-open="showOpenvpnTemplateModal"
      :template="selectedTemplate"
      :interfaces="openvpnInterfaces"
      @close="closeTemplateModal"
      @saved="handleTemplateSaved"
    />

    <!-- Template Creation Modal (Protocol + Mode Selection) -->
    <TemplateCreationModal
      :is-open="showTemplateCreationModal"
      @close="showTemplateCreationModal = false"
      @create="handleTemplateCreate"
    />

    <!-- Simple WireGuard Template Modal -->
    <AddSimpleTemplateModal
      v-if="showSimpleWireguardTemplateModal"
      :open="showSimpleWireguardTemplateModal"
      @close="showSimpleWireguardTemplateModal = false"
      @created="handleSimpleTemplateSaved"
    />

    <!-- Simple OpenVPN Template Modal -->
    <AddSimpleClientTemplateModal
      v-if="showSimpleOpenvpnTemplateModal"
      :open="showSimpleOpenvpnTemplateModal"
      @close="showSimpleOpenvpnTemplateModal = false"
      @created="handleSimpleTemplateSaved"
    />

    <!-- Simple IPSec Template Modal -->
    <AddSimpleIPSecTemplateModal
      v-if="showSimpleIpsecTemplateModal"
      :open="showSimpleIpsecTemplateModal"
      @close="showSimpleIpsecTemplateModal = false"
      @saved="handleSimpleTemplateSaved"
    />

    <!-- Extended IPSec Template Modal -->
    <IPSecTemplateModal
      v-if="showIpsecTemplateModal"
      :open="showIpsecTemplateModal"
      :template="selectedTemplate?.protocol === 'ipsec' ? selectedTemplate : null"
      @close="showIpsecTemplateModal = false; selectedTemplate = null"
      @saved="handleTemplateSaved"
    />

    <!-- Protocol Selector Modal -->
    <ProtocolSelectorModal
      :open="showProtocolSelector"
      :title="protocolSelectorTitle"
      :subtitle="protocolSelectorSubtitle"
      @close="showProtocolSelector = false"
      @select="handleProtocolSelected"
    />

    <!-- Add Simple WireGuard Peer Modal -->
    <AddSimplePeerModal
      v-if="showAddSimplePeerModal"
      :open="showAddSimplePeerModal"
      :interfaces="wireguardInterfaces"
      :users="users"
      :default-interface-id="defaultInterfaceId"
      @close="showAddSimplePeerModal = false"
      @created="handleConnectionCreated"
    />

    <!-- Add Simple OpenVPN Client Modal -->
    <AddSimpleClientModal
      v-if="showAddSimpleClientModal"
      :open="showAddSimpleClientModal"
      @close="showAddSimpleClientModal = false"
      @created="handleConnectionCreated"
    />

    <!-- Add Simple IPSec Connection Modal -->
    <AddSimpleIPSecConnectionModal
      v-if="showAddSimpleIPSecConnectionModal"
      :open="showAddSimpleIPSecConnectionModal"
      @close="showAddSimpleIPSecConnectionModal = false"
      @created="handleConnectionCreated"
    />

    <!-- Add Extended WireGuard Peer Modal (Manual or Template-First) -->
    <AddExtendedPeerModal
      v-if="showAddExtendedPeerModal"
      :open="showAddExtendedPeerModal"
      :interfaces="wireguardInterfaces"
      :users="users"
      :template-first-mode="templateFirstMode"
      :default-interface-id="defaultInterfaceId"
      @close="showAddExtendedPeerModal = false; templateFirstMode = false"
      @created="handleConnectionCreated"
    />

    <!-- Add Extended OpenVPN Client Modal (Manual or Template-First) -->
    <AddExtendedClientModal
      v-if="showAddExtendedClientModal"
      :open="showAddExtendedClientModal"
      :users="users"
      :template-first-mode="templateFirstMode"
      @close="showAddExtendedClientModal = false; templateFirstMode = false"
      @created="handleConnectionCreated"
    />

    <!-- Add Extended IPSec Connection Modal (Manual or Template-First) -->
    <AddExtendedIPSecConnectionModal
      v-if="showAddExtendedIPSecConnectionModal"
      :open="showAddExtendedIPSecConnectionModal"
      :users="users"
      :template-first-mode="templateFirstMode"
      @close="showAddExtendedIPSecConnectionModal = false; templateFirstMode = false"
      @created="handleConnectionCreated"
    />

    <!-- WireGuard Client Config Download Modal -->
    <ClientConfigDownloadModal
      v-if="showConfigDownloadModal && selectedPeerForConfig"
      :is-open="showConfigDownloadModal"
      :peer="selectedPeerForConfig"
      @close="closeConfigDownloadModal"
    />

    <!-- Connect Client Setup Modal (privycs-connect) -->
    <ConnectClientSetupModal
      v-if="showConnectClientModal && selectedConnectClient"
      :is-open="showConnectClientModal"
      :peer="selectedConnectClient"
      @close="showConnectClientModal = false; selectedConnectClient = null"
    />

    <!-- OpenVPN Config View Modal -->
    <TransitionRoot as="template" :show="showOpenVPNConfigModal">
      <Dialog class="relative z-50" @close="closeOpenVPNConfigModal">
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

        <div class="fixed inset-0 z-50 overflow-y-auto">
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
              <DialogPanel class="dlg dlg--lg">
                <!-- Header -->
                <div class="dlg-head">
                  <span class="gi">
                    <DocumentDuplicateIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> VPN · OPENVPN CONFIG <span class="br">]</span></span>
                    <DialogTitle as="h2">OpenVPN Configuration</DialogTitle>
                    <p class="sub">{{ openVPNConfigClientName }} - {{ openVPNConfigFilename }}</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="closeOpenVPNConfigModal">
                    <XMarkIcon class="h-5 w-5" />
                  </button>
                </div>

                <!-- Config Content -->
                <div class="dlg-body">
                  <div style="background:var(--surface-2);border:1px solid var(--line);border-radius:11px;overflow:hidden">
                    <div v-if="openVPNConfigLoading" class="flex items-center justify-center py-12">
                      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
                      <span class="ml-3" style="color:var(--fg-3)">Loading configuration...</span>
                    </div>
                    <pre v-else class="p-4 text-xs font-mono overflow-x-auto max-h-96 whitespace-pre-wrap" style="color:var(--fg)">{{ openVPNConfigContent }}</pre>
                  </div>
                </div>

                <!-- Footer -->
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <!-- Copy Button -->
                    <button
                      type="button"
                      @click="copyOpenVPNConfig"
                      :disabled="openVPNConfigLoading"
                      :class="['btn btn-ghost', openVPNConfigLoading ? 'btn-disabled' : '']"
                    >
                      <ClipboardDocumentCheckIcon v-if="openVPNConfigCopied" class="h-4 w-4" />
                      <ClipboardIcon v-else class="h-4 w-4" />
                      {{ openVPNConfigCopied ? 'Copied!' : 'Copy' }}
                    </button>
                    <!-- Download Button -->
                    <button
                      type="button"
                      @click="downloadOpenVPNConfigFromModal"
                      :disabled="openVPNConfigLoading"
                      :class="['btn btn-primary', openVPNConfigLoading ? 'btn-disabled' : '']"
                    >
                      <ArrowDownTrayIcon class="h-4 w-4" />
                      Download
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- IPSec Profile Download Modal -->
    <IPSecProfileDownloadModal
      :open="!!ipsecProfileConnection"
      :connection="ipsecProfileConnection"
      @close="ipsecProfileConnection = null"
    />

    <!-- Delete Confirmation Modal -->
    <TransitionRoot as="template" :show="showDeleteModal">
      <Dialog class="relative z-50" @close="closeDeleteModal">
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

        <div class="fixed inset-0 z-50 overflow-y-auto">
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
              <DialogPanel class="dlg dlg--sm">
                <!-- Header -->
                <div class="dlg-head">
                  <span class="gi">
                    <TrashIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> VPN · DELETE CONNECTION <span class="br">]</span></span>
                    <DialogTitle as="h2">
                      Delete {{ connectionToDelete?.protocol === 'wireguard' ? 'Peer' : 'Client' }}
                    </DialogTitle>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="closeDeleteModal">
                    <XMarkIcon class="h-5 w-5" />
                  </button>
                </div>

                <div class="dlg-body">
                  <p class="text-sm" style="color:var(--fg-2)">
                    Are you sure you want to delete <span class="font-semibold" style="color:var(--fg)">{{ connectionToDelete?.connection_name }}</span>?
                    This action cannot be undone.
                  </p>
                  <p v-if="connectionToDelete?.protocol === 'wireguard'" class="mt-2 text-xs" style="color:var(--fg-4)">
                    The WireGuard interface will be restarted to apply changes.
                  </p>
                </div>

                <!-- Footer -->
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button
                      type="button"
                      :disabled="deleteLoading"
                      @click="closeDeleteModal"
                      :class="['btn btn-ghost', deleteLoading ? 'btn-disabled' : '']"
                    >
                      Cancel
                    </button>
                    <button
                      type="button"
                      :disabled="deleteLoading"
                      @click="executeDelete"
                      :class="['btn btn-primary', deleteLoading ? 'btn-disabled' : '']"
                    >
                      <span v-if="deleteLoading" class="flex items-center">
                        <svg class="animate-spin -ml-1 mr-2 h-4 w-4" fill="none" viewBox="0 0 24 24">
                          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                        </svg>
                        Deleting...
                      </span>
                      <span v-else>Delete</span>
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- WireGuard Peer Edit Modal -->
    <WireGuardPeerEditModal
      :open="showWireGuardEditModal"
      :peer="editingConnection"
      :interface-role="editingInterfaceRole"
      @close="closeEditModal"
      @updated="handleEditSuccess"
    />

    <!-- OpenVPN Client Edit Modal -->
    <OpenVPNClientEditModal
      :open="showOpenVPNEditModal"
      :client="editingConnection"
      :interface-role="editingInterfaceRole"
      @close="closeEditModal"
      @updated="handleEditSuccess"
    />

    <!-- IPSec Client Edit Modal -->
    <IPSecClientEditModal
      :open="showIPSecEditModal"
      :client="editingConnection"
      :interface-role="editingInterfaceRole"
      @close="closeEditModal"
      @updated="handleEditSuccess"
    />

    <!-- Peer Clone/Move Dialog -->
    <PeerCloneMoveDialog
      :is-open="cloneMoveDialogOpen"
      :peer-ids="cloneMovePeerIds"
      :selected-peers="cloneMoveSelectedPeers"
      :source-interface-id="cloneMoveSourceInterfaceId"
      :protocol="cloneMoveProtocol"
      @close="cloneMoveDialogOpen = false"
      @completed="onCloneMoveCompleted"
    />

      </div>

</template>

<script setup>
import { tr } from '@/i18n'
import { showDate } from '@/utils/dateTime'
import { ref, reactive, toRef, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import { useToast } from '@/composables/useToast'
import { useStatCardFilter } from '@/composables/useStatCardFilter.js'
import { useGeolocation } from '@/composables/useGeolocation'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import GeolocationTooltip from '@/components/ui/GeolocationTooltip.vue'
import AmneziaWGIcon from '@/components/ui/AmneziaWGIcon.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'
import GapAnalyzer from '@/components/vpn/unified/GapAnalyzer.vue'
import MigrationJobs from '@/components/vpn/unified/MigrationJobs.vue'
import PeersGeoGraph from '@/components/peers/PeersGeoGraph.vue'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import PeerTemplateModal from '@/components/peers/PeerTemplateModal.vue'
import ClientTemplateModal from '@/components/openvpn/ClientTemplateModal.vue'
import PeerRoutingConfig from '@/components/overlay/PeerRoutingConfig.vue'
import TemplateCreationModal from '@/components/templates/TemplateCreationModal.vue'
import AddSimpleTemplateModal from '@/components/peers/AddSimpleTemplateModal.vue'
import AddSimpleClientTemplateModal from '@/components/openvpn/AddSimpleClientTemplateModal.vue'
import ProtocolSelectorModal from '@/components/unified/ProtocolSelectorModal.vue'
import AddSimplePeerModal from '@/components/peers/AddSimplePeerModal.vue'
import AddSimpleClientModal from '@/components/openvpn/AddSimpleClientModal.vue'
import AddSimpleIPSecConnectionModal from '@/components/ipsec/AddSimpleIPSecConnectionModal.vue'
import AddSimpleIPSecTemplateModal from '@/components/ipsec/AddSimpleIPSecTemplateModal.vue'
import IPSecTemplateModal from '@/components/ipsec/IPSecTemplateModal.vue'
import AddExtendedPeerModal from '@/components/peers/AddExtendedPeerModal.vue'
import AddExtendedClientModal from '@/components/openvpn/AddExtendedClientModal.vue'
import AddExtendedIPSecConnectionModal from '@/components/ipsec/AddExtendedIPSecConnectionModal.vue'
import ClientConfigDownloadModal from '@/components/peers/ClientConfigDownloadModal.vue'
import ConnectClientSetupModal from '@/components/peers/ConnectClientSetupModal.vue'
import ConnectClientsTab from '@/components/peers/ConnectClientsTab.vue'
import SiteToSiteTab from '@/components/connectivity/SiteToSiteTab.vue'
import WireGuardPeerEditModal from '@/components/peers/WireGuardPeerEditModal.vue'
import OpenVPNClientEditModal from '@/components/vpn/openvpn/OpenVPNClientEditModal.vue'
import IPSecClientEditModal from '@/components/vpn/ipsec/IPSecClientEditModal.vue'
import { TransitionRoot, TransitionChild, Dialog, DialogPanel, DialogTitle } from '@headlessui/vue'
import { ClipboardIcon, ClipboardDocumentCheckIcon, ArrowPathIcon as RefreshIcon } from '@heroicons/vue/24/outline'
import { deletePeer as deleteWireguardPeer } from '@/services/overlayApi'
import { deleteOpenVPNClient, downloadOpenVPNClientConfig, regenerateOpenVPNClientCert, getOpenVPNClient } from '@/services/openvpnApi'
import { useDialog } from '@/composables/useDialog'
import { getInterfaces } from '@/services/interfacesApi'
import { apiRequest } from '@/config/api'
import {
  UsersIcon,
  ArrowPathIcon,
  MagnifyingGlassIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ArrowDownTrayIcon,
  PencilIcon,
  TrashIcon,
  XMarkIcon,
  TableCellsIcon,
  Squares2X2Icon,
  GlobeAltIcon,
  CheckCircleIcon,
  XCircleIcon,
  ServerIcon,
  DocumentDuplicateIcon,
  PlusIcon,
  BoltIcon,
  Cog6ToothIcon,
  ExclamationTriangleIcon,
  ArrowsRightLeftIcon,
  RectangleStackIcon,
  LinkIcon,
  ScaleIcon,
  ArrowPathRoundedSquareIcon
} from '@heroicons/vue/24/outline'
import PeerCloneMoveDialog from '@/components/peers/PeerCloneMoveDialog.vue'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import unifiedVpnApi from '@/services/unifiedVpnApi'
import { listPeerTemplates, deletePeerTemplate } from '@/services/peerTemplatesApi'
import { listClientTemplates, deleteClientTemplate } from '@/services/openvpnClientTemplatesApi'
import { listIPSecTemplates, deleteIPSecTemplate } from '@/services/ipsecTemplatesApi'
import IPSecProfileDownloadModal from '@/components/ipsec/IPSecProfileDownloadModal.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const router = useRouter()
const { showToast } = useToast()
const { showConfirm } = useDialog()
const { geolocationAvailable, checkGeolocationStatus, batchLookupIPs } = useGeolocation()

// Geo data cache for endpoint lookups
const geoDataCache = ref(new Map())

// Tooltip state for geolocation hover
const tooltipVisible = ref(false)
const tooltipGeoData = ref(null)
const tooltipTargetElement = ref(null)

// Active tab (URL-synced via child route path)
const route = useRoute()
const connPathToTab = { 'overview': 'connections', 'connect': 'connect', 'templates': 'templates', 'site-to-site': 'site-to-site', 'gap-analyzer': 'gap-analyzer', 'migration-jobs': 'migration-jobs' }
const connTabToPath = { 'connections': 'overview', 'connect': 'connect', 'templates': 'templates', 'site-to-site': 'site-to-site', 'gap-analyzer': 'gap-analyzer', 'migration-jobs': 'migration-jobs' }
const getTabFromPath = () => {
  const segment = route.path.split('/').filter(Boolean).pop() || ''
  return connPathToTab[segment] || 'connections'
}
const activeTab = ref(getTabFromPath())
watch(activeTab, (newTab) => {
  const pathSegment = connTabToPath[newTab] || newTab
  const targetPath = `/vpn/unified/connections/${pathSegment}`
  if (route.path !== targetPath) router.replace(targetPath)
})
watch(() => route.path, () => {
  const tab = getTabFromPath()
  if (tab !== activeTab.value) activeTab.value = tab
})

// Peer clone/move dialog
const cloneMoveDialogOpen = ref(false)
const cloneMovePeerIds = ref([])
const cloneMoveSelectedPeers = ref([])
const cloneMoveSourceInterfaceId = ref(0)
const cloneMoveProtocol = ref('wireguard')

const openCloneMoveDialog = (conn) => {
  cloneMovePeerIds.value = [conn.id]
  cloneMoveSelectedPeers.value = [{
    id: conn.id,
    peer_name: conn.peer_name || conn.client_name || conn.connection_name || conn.identifier,
    allowed_ips: conn.allowed_ips || conn.assigned_ip || conn.virtual_ip || '',
    public_key: conn.identifier,
    interface_id: conn.interface_id
  }]
  cloneMoveSourceInterfaceId.value = conn.interface_id
  cloneMoveProtocol.value = conn.protocol || 'wireguard'
  cloneMoveDialogOpen.value = true
}

const onCloneMoveCompleted = () => {
  cloneMoveDialogOpen.value = false
  fetchConnections()
}

// Routing config modal
const showRoutingConfig = ref(false)
const routingConfigPeer = ref(null)
const overlayProviderInterfaceId = ref(null)

// IPSec Profile Download Modal
const ipsecProfileConnection = ref(null)

// WireGuard Config Download Modal
const showConfigDownloadModal = ref(false)
const selectedPeerForConfig = ref(null)

// Connect Client Setup Modal
const showConnectClientModal = ref(false)
const selectedConnectClient = ref(null)

// OpenVPN Config View Modal
const showOpenVPNConfigModal = ref(false)
const openVPNConfigContent = ref('')
const openVPNConfigFilename = ref('')
const openVPNConfigClientName = ref('')
const openVPNConfigLoading = ref(false)
const openVPNConfigCopied = ref(false)

// Delete confirmation modal
const showDeleteModal = ref(false)
const connectionToDelete = ref(null)
const deleteLoading = ref(false)

// Certificate regeneration state
const regeneratingCert = ref(false)

// Edit modal state
const showWireGuardEditModal = ref(false)
const showOpenVPNEditModal = ref(false)
const showIPSecEditModal = ref(false)
const editingConnection = ref(null)
const editingInterfaceRole = ref('')

// Extract full IP from endpoint
const extractFullIP = (endpoint) => {
  if (!endpoint) return null

  let cleaned = endpoint

  // Remove protocol prefix (udp6:, udp:, tcp6:, tcp:, etc.)
  cleaned = cleaned.replace(/^(udp6|udp|tcp6|tcp):/, '')

  // Extract IPv6 from [ip]:port format
  const ipv6Match = cleaned.match(/^\[([^\]]+)\]/)
  if (ipv6Match) {
    return ipv6Match[1].split('/')[0]
  }

  // Check if this is IPv6 (multiple colons = IPv6, single colon = IPv4:port)
  // IPv6 addresses have at least 2 colons, IPv4:port has exactly 1
  const colonCount = (cleaned.match(/:/g) || []).length
  if (colonCount >= 2) {
    // This is IPv6 - remove CIDR suffix if present
    return cleaned.split('/')[0]
  }

  // IPv4:port format - extract just the IP (single colon)
  if (colonCount === 1) {
    return cleaned.split(':')[0]
  }

  // IPv4 with CIDR: 1.2.3.4/32
  if (cleaned.includes('/')) {
    return cleaned.split('/')[0]
  }

  return cleaned
}

// Helper to get geo data from cache
const getGeoData = (endpoint) => {
  if (!endpoint) return null
  const ip = extractFullIP(endpoint)
  return ip ? geoDataCache.value.get(ip) || null : null
}

// Geolocation tooltip handlers
const showTooltip = (event, endpoint) => {
  const geoData = getGeoData(endpoint)
  if (!geoData) return

  tooltipGeoData.value = geoData
  tooltipTargetElement.value = event.currentTarget
  tooltipVisible.value = true
}

const hideTooltip = () => {
  tooltipVisible.value = false
  tooltipGeoData.value = null
  tooltipTargetElement.value = null
}

// State
const loading = ref(false)
const error = ref(null)
const connections = ref([])
const currentPage = ref(1)
const pageSize = ref(20)
const totalItems = ref(0)
const viewMode = ref('table')

// Bulk selection for multi-delete
const selectedConnections = ref([])
const bulkDeleting = ref(false)

const allConnectionsSelected = computed(() => {
  return paginatedConnections.value.length > 0 &&
    paginatedConnections.value.every(c => isConnectionSelected(c))
})

function isConnectionSelected(conn) {
  return selectedConnections.value.some(s => s.protocol === conn.protocol && s.id === conn.id)
}

function toggleConnectionSelection(conn) {
  const idx = selectedConnections.value.findIndex(s => s.protocol === conn.protocol && s.id === conn.id)
  if (idx >= 0) {
    selectedConnections.value.splice(idx, 1)
  } else {
    selectedConnections.value.push({ protocol: conn.protocol, id: conn.id, name: conn.connection_name })
  }
}

function toggleSelectAll() {
  if (allConnectionsSelected.value) {
    selectedConnections.value = []
  } else {
    selectedConnections.value = paginatedConnections.value.map(c => ({
      protocol: c.protocol, id: c.id, name: c.connection_name
    }))
  }
}

async function bulkDeleteSelected() {
  if (selectedConnections.value.length === 0) return
  const confirmed = await showConfirm({
    title: tr('Delete Connections'),
    message: tr('Delete {0} connection(s)? This cannot be undone.', [selectedConnections.value.length]),
    confirmText: tr('Delete'),
    cancelText: tr('Cancel'),
    danger: true
  })
  if (!confirmed) return

  bulkDeleting.value = true
  const attempted = selectedConnections.value.length
  showToast(tr('Deleting {0} connection(s)...', [attempted]), 'info')
  try {
    const { apiRequest } = await import('@/config/api')
    const result = await apiRequest('/api/v1/vpn/connections/bulk-delete', {
      method: 'POST',
      data: {
        connection_ids: selectedConnections.value.map(c => ({ protocol: c.protocol, id: c.id }))
      }
    })
    // Backend returns {total, success, failed, results:[{protocol,id,success,error}]}
    const succeeded = result?.success ?? 0
    const failed = result?.failed ?? 0
    selectedConnections.value = []
    await fetchConnections()
    if (failed === 0) {
      showToast(tr('Deleted {0} connection(s)', [succeeded]), 'success')
    } else if (succeeded === 0) {
      const firstErr = result?.results?.find(r => !r.success)?.error || tr('unknown error')
      showToast(tr('Failed to delete {0} connection(s): {1}', [failed, firstErr]), 'error')
    } else {
      showToast(tr('Deleted {0}, failed {1} — see console for details', [succeeded, failed]), 'warning')
      console.warn('[bulkDelete] partial failure:', result?.results?.filter(r => !r.success))
    }
  } catch (e) {
    console.error('Bulk delete failed:', e)
    showToast(tr('Bulk delete failed: {0}', [e?.response?.data?.message || e?.message || tr('unknown error')]), 'error')
  } finally {
    bulkDeleting.value = false
  }
}

// Connect Clients tab
const connectTabRef = ref(null)
const s2sTabRef = ref(null)
const s2sLinkCount = ref(0)
const gatewayUrl = computed(() => window.location.origin)

// Connect client peers mapped from unified connections
const connectClientPeers = computed(() => {
  return connections.value
    .filter(c => c.peer_type === 'connect_client')
    .map(c => ({
      id: c.id,
      protocol: 'wireguard',
      connection_name: c.connection_name,
      overlay_provider_interface_id: c.overlay_provider_interface_id,
      peer_name: c.connection_name,
      peer_type: c.peer_type,
      public_key: c.identifier || '',
      interface_name: c.interface_name,
      interface_id: c.interface_id,
      allowed_ips: c.assigned_networks ? c.assigned_networks.split(',').map(s => s.trim()) : [],
      endpoint: c.endpoint || null,
      is_connected: c.is_connected,
      last_handshake_time: c.last_handshake_time || null,
      transfer_rx: c.transfer_rx || 0,
      transfer_tx: c.transfer_tx || 0,
    }))
})
const connectClientsCount = computed(() => connectClientPeers.value.length)

// Templates data
const wireguardTemplates = ref([])
const openvpnTemplates = ref([])
const ipsecTemplates = ref([])
const openvpnInterfaces = ref([])

// Template unified view state
const templateViewMode = ref('table')
const templateSearch = ref('')
const templateProtocolFilter = ref(null)

// Template KPI cards drive the same filter as the toolbar dropdown. The template
// list is not paginated, so no onChange is needed.
const { statCard: templateCard } = useStatCardFilter(templateProtocolFilter, { allValue: null })

// Add Connection state
const showProtocolSelector = ref(false)
const protocolSelectorTitle = ref(tr('Select Protocol'))
const protocolSelectorSubtitle = ref(tr('Choose the VPN protocol for the new connection'))
const pendingAddMode = ref(null) // 'simple', 'manual', 'template'
const showAddSimplePeerModal = ref(false)
const showAddSimpleClientModal = ref(false)
const showAddSimpleIPSecConnectionModal = ref(false)
const showAddExtendedPeerModal = ref(false)
const showAddExtendedClientModal = ref(false)
const showAddExtendedIPSecConnectionModal = ref(false)
const templateFirstMode = ref(false) // For "Add from Template" mode
const defaultInterfaceId = ref(null) // Pre-fill interface in add modals
const wireguardInterfaces = ref([])
const users = ref([])

const totalTemplates = computed(() => wireguardTemplates.value.length + openvpnTemplates.value.length + ipsecTemplates.value.length)

// Unified templates - merge all protocols with protocol indicator
const unifiedTemplates = computed(() => {
  const wgTemplates = wireguardTemplates.value.map(t => ({
    ...t,
    protocol: 'wireguard',
    type_label: t.peer_type || 'client',
    networks_count: (t.server_networks?.length || 0) + (t.peer_networks?.length || 0)
  }))

  const ovpnTemplates = openvpnTemplates.value.map(t => ({
    ...t,
    protocol: 'openvpn',
    type_label: t.client_type || 'standard',
    networks_count: (t.push_routes?.length || 0) + (t.iroute?.length || 0)
  }))

  const ipsTemplates = ipsecTemplates.value.map(t => {
    // Determine tunnel type from traffic selectors
    const localTs = t.local_ts || []
    const remoteTs = t.remote_ts || []
    const isFullTunnel = localTs.includes('0.0.0.0/0') ||
                         localTs.includes('::/0') ||
                         remoteTs.includes('0.0.0.0/0') ||
                         remoteTs.includes('::/0') ||
                         (localTs.length === 0 && remoteTs.length === 0)

    return {
      ...t,
      protocol: 'ipsec',
      tunnel_type: isFullTunnel ? 'full' : 'split',
      type_label: t.template_type || 'custom',
      networks_count: (localTs.length || 0) + (remoteTs.length || 0)
    }
  })

  return [...wgTemplates, ...ovpnTemplates, ...ipsTemplates]
})

// Filtered unified templates
const filteredUnifiedTemplates = computed(() => {
  let result = unifiedTemplates.value

  // Filter by protocol
  if (templateProtocolFilter.value) {
    result = result.filter(t => t.protocol === templateProtocolFilter.value)
  }

  // Filter by search
  if (templateSearch.value) {
    const query = templateSearch.value.toLowerCase()
    result = result.filter(t =>
      t.template_name?.toLowerCase().includes(query) ||
      t.description?.toLowerCase().includes(query) ||
      t.interface_name?.toLowerCase().includes(query)
    )
  }

  return result
})

// Template stats
const templateStats = computed(() => ({
  total: unifiedTemplates.value.length,
  wireguard: wireguardTemplates.value.length,
  openvpn: openvpnTemplates.value.length,
  ipsec: ipsecTemplates.value.length
}))

const templateProtocolLabel = computed(() => {
  if (!templateProtocolFilter.value) return tr('All Protocols')
  if (templateProtocolFilter.value === 'wireguard') return tr('WireGuard')
  if (templateProtocolFilter.value === 'openvpn') return tr('OpenVPN')
  if (templateProtocolFilter.value === 'ipsec') return tr('IPSec/IKEv2')
  return tr('All Protocols')
})

// Template sorting
const templateSortColumn = ref('template_name')
const templateSortOrder = ref('asc')

const sortTemplatesBy = (column) => {
  if (templateSortColumn.value === column) {
    templateSortOrder.value = templateSortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    templateSortColumn.value = column
    templateSortOrder.value = 'asc'
  }
}

// Sorted templates
const sortedTemplates = computed(() => {
  if (!templateSortColumn.value || !templateSortOrder.value) {
    return filteredUnifiedTemplates.value
  }

  return [...filteredUnifiedTemplates.value].sort((a, b) => {
    let aVal = a[templateSortColumn.value]
    let bVal = b[templateSortColumn.value]

    // Handle null/undefined
    if (aVal === null || aVal === undefined) aVal = ''
    if (bVal === null || bVal === undefined) bVal = ''

    // String comparison
    if (typeof aVal === 'string') {
      aVal = aVal.toLowerCase()
      bVal = bVal.toLowerCase()
    }

    if (aVal < bVal) return templateSortOrder.value === 'asc' ? -1 : 1
    if (aVal > bVal) return templateSortOrder.value === 'asc' ? 1 : -1
    return 0
  })
})

// Template modal state
const showTemplateCreationModal = ref(false)
const showSimpleWireguardTemplateModal = ref(false)
const showSimpleOpenvpnTemplateModal = ref(false)
const showSimpleIpsecTemplateModal = ref(false)
const showWireguardTemplateModal = ref(false)
const showOpenvpnTemplateModal = ref(false)
const showIpsecTemplateModal = ref(false)
const selectedTemplate = ref(null)

// Template type formatters
const formatTemplateType = (template) => {
  if (template.protocol === 'wireguard') {
    const types = { client: tr('Client'), server: tr('Server'), other: tr('Other') }
    return types[template.peer_type] || tr('Client')
  } else {
    const types = {
      standard: tr('Standard'),
      'site-to-site': tr('Site-to-Site'),
      mobile: tr('Mobile'),
      server: tr('Server'),
      router: tr('Router')
    }
    return types[template.client_type] || tr('Standard')
  }
}

const getTemplateTypeBadgeClass = (template) => {
  if (template.protocol === 'wireguard') {
    const classes = {
      client: 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-400 ring-info-600/20',
      server: 'bg-proto-ipsec-100 text-proto-ipsec-800-900/30-400 ring-proto-ipsec-600/20',
      other: 'bg-surface-tertiary text-text-secondary ring-border'
    }
    return classes[template.peer_type] || classes.client
  } else {
    const classes = {
      standard: 'bg-surface-secondary text-text-secondary dark:bg-surface-tertiary dark:text-text-tertiary ring-border',
      'site-to-site': 'bg-proto-ipsec-100 text-proto-ipsec-800-900/30-400 ring-proto-ipsec-600/20',
      mobile: 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-400 ring-info-600/20',
      server: 'bg-proto-openvpn-100 text-proto-openvpn-800-900/30-400 ring-proto-openvpn-600/20',
      router: 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-400 ring-error-600/20'
    }
    return classes[template.client_type] || classes.standard
  }
}

// Template actions
const openTemplateCreationDialog = () => {
  showTemplateCreationModal.value = true
}

const handleTemplateCreate = ({ protocol, mode }) => {
  selectedTemplate.value = null
  if (mode === 'simple') {
    // Use simple modals for quick creation
    if (protocol === 'wireguard') {
      showSimpleWireguardTemplateModal.value = true
    } else if (protocol === 'openvpn') {
      showSimpleOpenvpnTemplateModal.value = true
    } else if (protocol === 'ipsec') {
      showSimpleIpsecTemplateModal.value = true
    }
  } else {
    // Extended mode - use full configuration modals
    if (protocol === 'wireguard') {
      showWireguardTemplateModal.value = true
    } else if (protocol === 'openvpn') {
      showOpenvpnTemplateModal.value = true
    } else if (protocol === 'ipsec') {
      showIpsecTemplateModal.value = true
    }
  }
}

const handleSimpleTemplateSaved = () => {
  showSimpleWireguardTemplateModal.value = false
  showSimpleOpenvpnTemplateModal.value = false
  showSimpleIpsecTemplateModal.value = false
  fetchTemplates()
}

const openEditTemplateModal = (template) => {
  selectedTemplate.value = template
  if (template.protocol === 'wireguard') {
    showWireguardTemplateModal.value = true
  } else if (template.protocol === 'openvpn') {
    showOpenvpnTemplateModal.value = true
  } else if (template.protocol === 'ipsec') {
    showIpsecTemplateModal.value = true
  }
}

const closeTemplateModal = () => {
  showWireguardTemplateModal.value = false
  showOpenvpnTemplateModal.value = false
  showIpsecTemplateModal.value = false
  selectedTemplate.value = null
}

const handleTemplateSaved = () => {
  closeTemplateModal()
  fetchTemplates()
}

const confirmDeleteTemplate = async (template) => {
  const confirmed = await showConfirm({
    title: tr('Delete Template'),
    message: tr('Are you sure you want to delete template "{0}"?', [template.template_name]),
    confirmText: tr('Delete'),
    cancelText: tr('Cancel'),
    danger: true
  })
  if (!confirmed) return

  try {
    if (template.protocol === 'wireguard') {
      await deletePeerTemplate(template.id)
    } else if (template.protocol === 'openvpn') {
      await deleteClientTemplate(template.id)
    } else if (template.protocol === 'ipsec') {
      await deleteIPSecTemplate(template.id)
    }
    showToast(tr('Template deleted successfully'), 'success')
    fetchTemplates()
  } catch (error) {
    console.error('Failed to delete template:', error)
    showToast(error.response?.data?.message || tr('Failed to delete template'), 'error')
  }
}

// Sorting
const sortColumn = ref('connection_name')
const sortOrder = ref('asc')

// Filters
const filters = reactive({
  protocol: null,
  is_connected: null,
  interface_name: null,
  search: ''
})

// KPI cards drive the same filters as the toolbar dropdowns. No onChange: the
// watcher on [protocol, is_connected, interface_name] below already rewinds
// pagination and refetches.
const { statCard: statusCard } = useStatCardFilter(toRef(filters, 'is_connected'), { allValue: null })
const { statCard: protocolCard } = useStatCardFilter(toRef(filters, 'protocol'), { allValue: null })

// Computed
const connectedCount = computed(() => connections.value.filter(c => c.is_connected).length)
const wireguardCount = computed(() => connections.value.filter(c => c.protocol === 'wireguard').length)
const openvpnCount = computed(() => connections.value.filter(c => c.protocol === 'openvpn').length)
const ipsecCount = computed(() => connections.value.filter(c => c.protocol === 'ipsec').length)

const availableInterfaces = computed(() => {
  const names = new Set(connections.value.map(c => c.interface_name).filter(Boolean))
  return Array.from(names).sort((a, b) => String(a).localeCompare(String(b), undefined, { sensitivity: 'base', numeric: true }))
})
const interfaceLabel = computed(() => filters.interface_name || tr('All Interfaces'))

// Helper function to get protocol display name
const getProtocolDisplayName = (protocol, obfuscationEnabled = false) => {
  switch (protocol) {
    case 'wireguard':
      return obfuscationEnabled ? 'AmneziaWG' : tr('WireGuard')
    case 'amneziawg':
      return 'AmneziaWG'
    case 'openvpn':
      return tr('OpenVPN')
    case 'ipsec':
      return tr('IPSec')
    default:
      return protocol || tr('Unknown')
  }
}

const protocolLabel = computed(() => {
  if (!filters.protocol) return tr('All Protocols')
  return getProtocolDisplayName(filters.protocol)
})

const statusLabel = computed(() => {
  if (filters.is_connected === null) return tr('All Status')
  return filters.is_connected ? tr('Connected') : tr('Disconnected')
})

// Sorted connections
const sortedConnections = computed(() => {
  let filtered = connections.value
  // Client-side interface_name filter (in case API doesn't support it)
  if (filters.interface_name) {
    filtered = filtered.filter(c => c.interface_name === filters.interface_name)
  }

  if (!sortColumn.value || !sortOrder.value) {
    return filtered
  }

  return [...filtered].sort((a, b) => {
    let aVal = a[sortColumn.value]
    let bVal = b[sortColumn.value]

    // Handle null/undefined
    if (aVal == null) aVal = ''
    if (bVal == null) bVal = ''

    // Handle booleans
    if (typeof aVal === 'boolean') aVal = aVal ? 1 : 0
    if (typeof bVal === 'boolean') bVal = bVal ? 1 : 0

    // Handle strings
    if (typeof aVal === 'string') aVal = aVal.toLowerCase()
    if (typeof bVal === 'string') bVal = bVal.toLowerCase()

    if (aVal < bVal) return sortOrder.value === 'asc' ? -1 : 1
    if (aVal > bVal) return sortOrder.value === 'asc' ? 1 : -1
    return 0
  })
})

// Paginated connections
const totalPages = computed(() => Math.ceil(sortedConnections.value.length / pageSize.value))
const paginatedConnections = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return sortedConnections.value.slice(start, end)
})

// Methods
const sortBy = (column) => {
  if (sortColumn.value === column) {
    if (sortOrder.value === 'asc') {
      sortOrder.value = 'desc'
    } else if (sortOrder.value === 'desc') {
      sortColumn.value = null
      sortOrder.value = null
    }
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

const truncateKey = (key) => {
  if (!key || key.length <= 16) return key
  return key.substring(0, 8) + '...' + key.substring(key.length - 8)
}

// Extract internal IP from assigned_networks (first IPv4 host address)
const extractConnectionIP = (conn) => {
  // IPSec: assigned_networks holds the traffic selectors, not the address.
  if (conn.protocol === 'ipsec') return conn.tunnel_address?.split(',')[0] || null
  if (!conn.assigned_networks) return null
  const parts = conn.assigned_networks.split(',')
  for (const part of parts) {
    const trimmed = part.trim()
    if (trimmed.includes('.') && (trimmed.endsWith('/32') || !trimmed.includes('/'))) {
      return trimmed.replace('/32', '')
    }
  }
  // Fall back to first IPv6
  for (const part of parts) {
    const trimmed = part.trim()
    if (trimmed.includes(':') && (trimmed.endsWith('/128') || !trimmed.includes('/'))) {
      return trimmed.replace('/128', '')
    }
  }
  return parts[0]?.trim() || null
}

// Truncate IP for display - shows IPv4 full, truncates long IPv6
const truncateIP = (ip) => {
  if (!ip) return null
  if (ip.includes('.') && !ip.includes(':')) return ip
  if (ip.length > 24) return ip.substring(0, 14) + '...' + ip.substring(ip.length - 6)
  return ip
}

// Format networks summary - show first network + count of additional
const formatNetworksSummary = (networks) => {
  if (!networks) return '-'
  const networkList = networks.split(',').map(n => n.trim()).filter(n => n)
  if (networkList.length === 0) return '-'
  if (networkList.length === 1) return networkList[0]
  return tr('{0} +{1} more', [networkList[0], networkList.length - 1])
}

// Get tooltip text for tunnel networks
const getTunnelNetworksTooltip = (conn) => {
  const parts = []
  if (conn.peer_networks) {
    parts.push(tr('Networks behind peer: {0}', [conn.peer_networks]))
  }
  if (conn.server_networks) {
    parts.push(tr('Networks behind server: {0}', [conn.server_networks]))
  }
  return parts.join('\n') || tr('Split Tunnel')
}

// Format endpoint - remove protocol prefix, abbreviate IPv6, extract IP:port
const formatEndpoint = (endpoint) => {
  if (!endpoint) return '-'

  let cleaned = endpoint

  // Remove protocol prefix (udp6:, udp:, tcp:, etc.)
  cleaned = cleaned.replace(/^(udp6|udp|tcp6|tcp):/, '')

  let ip = cleaned
  let port = ''

  // Check for IPv6 with port [ip]:port
  const ipv6Match = cleaned.match(/^\[([^\]]+)\]:(\d+)$/)
  if (ipv6Match) {
    ip = ipv6Match[1]
    port = ipv6Match[2]
  } else {
    // Check for IPv4 with port ip:port or just ip
    const parts = cleaned.split(':')
    if (parts.length === 2 && !cleaned.includes('::')) {
      ip = parts[0]
      port = parts[1]
    }
  }

  // Abbreviate IPv6 addresses for display
  if (ip.includes(':')) {
    let segments = ip.split(':')
    segments = segments.filter(s => s !== '')
    if (segments.length > 4) {
      ip = `${segments[0]}:${segments[1]}::${segments[segments.length - 2]}:${segments[segments.length - 1]}`
    }
  }

  // Remove /prefix if present (for CIDR notation)
  ip = ip.split('/')[0]

  return port ? `${ip}:${port}` : ip
}

const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  const now = new Date()
  const diffMs = now - date
  const diffMins = Math.floor(diffMs / 60000)

  if (diffMins < 1) return tr('Just now')
  if (diffMins < 60) return tr('{0}m ago', [diffMins])
  if (diffMins < 1440) return tr('{0}h ago', [Math.floor(diffMins / 60)])
  return showDate(date)
}

// Get connection type for PeerAvatar
const getConnectionType = (conn) => {
  if (conn.protocol === 'openvpn') {
    return conn.client_type || 'openvpn_client'
  }
  if (conn.protocol === 'ipsec') {
    return conn.peer_type || conn.client_type || 'mobile'
  }
  return conn.peer_type || 'other'
}

// Get status badge classes
const getStatusBadge = (isConnected) => {
  if (isConnected) {
    return 'bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-400/10 dark:text-success-400 dark:ring-success-400/30'
  }
  return 'bg-surface-tertiary text-text-secondary ring-border dark:ring-border'
}

// Get connection method badge styling and label
const getConnectionMethodBadge = (method) => {
  switch (method) {
    case 'direct':
      return { label: tr('Direct'), classes: 'bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-400/10 dark:text-success-400 dark:ring-success-400/30' }
    case 'stun_assisted':
      return { label: tr('STUN'), classes: 'bg-info-50 text-info-700 ring-info-600/20 dark:bg-info-400/10 dark:text-info-400 dark:ring-info-400/30' }
    case 'turn_relay':
      return { label: tr('TURN Relay'), classes: 'bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-400/10 dark:text-warning-400 dark:ring-warning-400/30' }
    case 'tcp_tunnel':
      return { label: tr('TCP Tunnel'), classes: 'bg-error-50 text-error-700 ring-error-600/20 dark:bg-error-400/10 dark:text-error-400 dark:ring-error-400/30' }
    default:
      return null
  }
}

// Check if connection is overlay client (for routing config button)
const isOverlayConnection = (conn) => {
  // Check interface_role from API - now properly returned by backend
  return conn.interface_role === 'overlay_clients'
}

const fetchConnections = async () => {
  loading.value = true
  error.value = null
  try {
    const params = {
      page: 1,
      page_size: 10000 // Fetch all connections for client-side pagination
    }
    if (filters.protocol) params.protocol = filters.protocol
    if (filters.is_connected !== null) params.is_connected = filters.is_connected
    if (filters.interface_name) params.interface_name = filters.interface_name
    if (filters.search) params.search = filters.search

    const response = await unifiedVpnApi.listConnections(params)
    connections.value = response.connections || []
    totalItems.value = response.total || 0

    // Lookup geolocation for all endpoints using full (non-abbreviated) IPs
    if (geolocationAvailable.value) {
      const ips = connections.value
        .filter(c => c.endpoint)
        .map(c => extractFullIP(c.endpoint))
        .filter(ip => ip)

      if (ips.length > 0) {
        const results = await batchLookupIPs(ips)
        results.forEach((data, ip) => {
          geoDataCache.value.set(ip, data)
        })
      }
    }
  } catch (err) {
    console.error('Failed to fetch connections:', err)
    error.value = err.message || tr('Failed to load connections')
  } finally {
    loading.value = false
  }
}

const fetchTemplates = async () => {
  try {
    // Fetch WireGuard templates - API returns { data: [...] }
    const wgResponse = await listPeerTemplates()
    wireguardTemplates.value = wgResponse?.data || []

    // Fetch OpenVPN templates - API returns { data: [...] }
    const ovpnResponse = await listClientTemplates()
    openvpnTemplates.value = ovpnResponse?.data || []

    // Fetch IPSec templates - API returns { templates: [...] }
    const ipsecResponse = await listIPSecTemplates()
    ipsecTemplates.value = ipsecResponse?.templates || []

    // Fetch OpenVPN interfaces for template component
    const interfacesResponse = await unifiedVpnApi.listInterfaces({ protocol: 'openvpn' })
    openvpnInterfaces.value = interfacesResponse?.interfaces || []
  } catch (err) {
    console.error('Failed to fetch templates:', err)
  }
}

const disconnectConnection = async (conn) => {
  try {
    await unifiedVpnApi.disconnectConnection(conn.protocol, conn.id)
    showToast(tr('Disconnecting {0}...', [conn.connection_name]), 'success')
    setTimeout(fetchConnections, 2000)
  } catch (err) {
    showToast(tr('Failed to disconnect {0}', [conn.connection_name]), 'error')
  }
}

// Download/View Config - protocol-aware handling
const downloadConfig = async (conn) => {
  if (conn.protocol === 'wireguard') {
    const peerData = {
      id: conn.id,
      peer_id: conn.id,
      peer_name: conn.connection_name,
      peer_type: conn.peer_type || conn.device_type,
      public_key: conn.identifier || conn.public_key,
      interface_id: conn.interface_id,
      interface_name: conn.interface_name
    }

    // Connect Client: Show the privycs-connect setup modal
    if (peerData.peer_type === 'connect_client') {
      selectedConnectClient.value = peerData
      showConnectClientModal.value = true
    } else {
      // Standard WireGuard: Open the ClientConfigDownloadModal for QR code and advanced options
      selectedPeerForConfig.value = peerData
      showConfigDownloadModal.value = true
    }
  } else if (conn.protocol === 'ipsec') {
    // IPSec: Open profile download modal with iOS/Android/PKCS12 options
    ipsecProfileConnection.value = conn
  } else {
    // OpenVPN: Open config view modal
    openVPNConfigClientName.value = conn.connection_name
    openVPNConfigFilename.value = `${conn.connection_name}.ovpn`
    openVPNConfigLoading.value = true
    openVPNConfigContent.value = ''
    showOpenVPNConfigModal.value = true

    try {
      // downloadOpenVPNClientConfig returns text directly, not a blob
      openVPNConfigContent.value = await downloadOpenVPNClientConfig(conn.id)
    } catch (err) {
      console.error('Failed to load OpenVPN config:', err)
      // Show the reason, e.g. that the site has no public address yet.
      const reason = err.message || tr('Failed to load configuration')
      openVPNConfigContent.value = tr('Error: {0}', [reason])
      showToast(tr('Failed to load config: {0}', [reason]), 'error')
    } finally {
      openVPNConfigLoading.value = false
    }
  }
}

// Close WireGuard config download modal
const closeConfigDownloadModal = () => {
  showConfigDownloadModal.value = false
  selectedPeerForConfig.value = null
}

// Close OpenVPN config view modal
const closeOpenVPNConfigModal = () => {
  showOpenVPNConfigModal.value = false
  openVPNConfigContent.value = ''
  openVPNConfigFilename.value = ''
  openVPNConfigClientName.value = ''
  openVPNConfigCopied.value = false
}

// Copy OpenVPN config to clipboard
const copyOpenVPNConfig = async () => {
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(openVPNConfigContent.value)
    } else {
      // Fallback for HTTP (development)
      const textArea = document.createElement('textarea')
      textArea.value = openVPNConfigContent.value
      textArea.style.position = 'fixed'
      textArea.style.left = '-9999px'
      document.body.appendChild(textArea)
      textArea.focus()
      textArea.select()
      document.execCommand('copy')
      document.body.removeChild(textArea)
    }
    openVPNConfigCopied.value = true
    showToast(tr('Config copied to clipboard'), 'success')
    setTimeout(() => {
      openVPNConfigCopied.value = false
    }, 2000)
  } catch (err) {
    showToast(tr('Failed to copy config'), 'error')
  }
}

// Download OpenVPN config from modal
const downloadOpenVPNConfigFromModal = () => {
  const blob = new Blob([openVPNConfigContent.value], { type: 'application/x-openvpn-profile' })
  const url = window.URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = openVPNConfigFilename.value
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  window.URL.revokeObjectURL(url)
  showToast(tr('Config downloaded'), 'success')
}

// Open edit modal for connection
const editConnection = (conn) => {
  editingInterfaceRole.value = conn.interface_role || ''
  editingConnection.value = conn

  if (conn.protocol === 'wireguard') {
    showWireGuardEditModal.value = true
  } else if (conn.protocol === 'ipsec') {
    showIPSecEditModal.value = true
  } else {
    showOpenVPNEditModal.value = true
  }
}

// Close edit modals
const closeEditModal = () => {
  showWireGuardEditModal.value = false
  showOpenVPNEditModal.value = false
  showIPSecEditModal.value = false
  editingConnection.value = null
  editingInterfaceRole.value = ''
}

// Handle edit success
const handleEditSuccess = () => {
  closeEditModal()
  fetchConnections()
}

// Open delete confirmation modal
const confirmDelete = (conn) => {
  connectionToDelete.value = conn
  showDeleteModal.value = true
}

// Close delete modal
const closeDeleteModal = () => {
  showDeleteModal.value = false
  connectionToDelete.value = null
  deleteLoading.value = false
}

// Execute delete after confirmation
const executeDelete = async () => {
  if (!connectionToDelete.value) return

  deleteLoading.value = true
  const conn = connectionToDelete.value

  try {
    // Protocol-correct dispatch. Pre-fix this was an if-else with
    // wireguard explicit and EVERYTHING ELSE routed to the OpenVPN
    // delete API — IPSec connections fell into the OpenVPN branch and
    // produced 404 ("HTTP 404: Client not found") because no openvpn
    // client with the IPSec connection's id ever existed. The unified
    // view had a connection #8 of protocol=ipsec; the deleteOpenVPNClient
    // call hit /api/v1/openvpn/clients/8 which legitimately doesn't
    // exist. Issue #4 (IPSec client cannot be deleted) and Issue #6
    // (Add Connection unified view error chain).
    //
    // Use unifiedVpnApi.deleteConnection(protocol, id) which routes
    // to /api/v1/vpn/connections/{protocol}/{id} — the gateway's
    // unified-delete handler dispatches to the right protocol-specific
    // command on the agent (wg peer-delete / openvpn client-delete /
    // ipsec_remove_connection). One source of truth for delete-routing.
    if (conn.protocol === 'wireguard') {
      // WireGuard keeps its dedicated path because it also restarts the
      // interface — the unified delete does not currently do that.
      await deleteWireguardPeer(conn.id)
    } else {
      await unifiedVpnApi.deleteConnection(conn.protocol, conn.id)
    }

    showToast(tr('{0} deleted successfully', [conn.connection_name]), 'success')
    closeDeleteModal()

    // Wait for backend to process before refreshing.
    setTimeout(fetchConnections, 1500)
  } catch (err) {
    console.error('Failed to delete connection:', err)
    // 404 means the connection was already gone from the DB — the UI
    // showed a stale row. Treat as soft-success: drop the row from the
    // local cache and refresh the list, no error toast. Avoids the
    // dead-end loop where the user keeps clicking delete on an entry
    // that no longer exists. User-reported on v0.8.1.161: deleting a
    // since-removed client kept producing the same 404 toast forever.
    const status = err?.status || err?.response?.status
    if (status === 404) {
      showToast(tr('{0} was already removed; refreshing list', [conn.connection_name]), 'info')
      closeDeleteModal()
      connections.value = connections.value.filter(c => !(c.protocol === conn.protocol && c.id === conn.id))
      setTimeout(fetchConnections, 500)
      return
    }
    showToast(tr('Failed to delete {0}: {1}', [conn.connection_name, err.response?.data?.message || err.message]), 'error')
    deleteLoading.value = false
  }
}

// Regenerate OpenVPN certificate
const regenerateCertificate = async (conn) => {
  if (conn.protocol !== 'openvpn') return

  const confirmed = await showConfirm({
    title: tr('Regenerate Certificate'),
    message: tr('Are you sure you want to regenerate the certificate for "{0}"? The old certificate will be revoked and the client will need to download a new configuration.', [conn.connection_name]),
    confirmText: tr('Regenerate'),
    cancelText: tr('Cancel'),
    danger: true
  })

  if (!confirmed) return

  regeneratingCert.value = true
  showToast(tr('Regenerating certificate...'), 'info')

  try {
    await regenerateOpenVPNClientCert(conn.id)
    showToast(tr('Certificate regenerated successfully'), 'success')
    fetchConnections()
  } catch (err) {
    console.error('Failed to regenerate certificate:', err)
    showToast(tr('Failed to regenerate certificate: {0}', [err.response?.data?.message || err.message]), 'error')
  } finally {
    regeneratingCert.value = false
  }
}

// Open routing config modal
const openRoutingConfig = async (conn) => {
  // Transform connection to peer format for PeerRoutingConfig
  routingConfigPeer.value = {
    id: conn.id,
    peer_id: conn.id,
    peer_name: conn.connection_name,
    interface_id: conn.interface_id,
    interface_name: conn.interface_name,
    protocol: conn.protocol
  }

  // Look up the overlay_providers interface via the client interface's overlay_provider_interface_id
  try {
    if (conn.overlay_provider_interface_id) {
      overlayProviderInterfaceId.value = conn.overlay_provider_interface_id
    } else {
      // Fallback: read overlay_provider_interface_id from the client interface
      const ifaceResponse = await apiRequest(`/api/v1/interfaces/${conn.interface_id}`)
      overlayProviderInterfaceId.value = ifaceResponse?.overlay_provider_interface_id || null
    }
  } catch (err) {
    console.error('Failed to find overlay provider interface:', err)
    overlayProviderInterfaceId.value = null
  }

  showRoutingConfig.value = true
}

const closeRoutingConfig = () => {
  showRoutingConfig.value = false
  routingConfigPeer.value = null
}

const handleRoutingSaved = () => {
  showToast(tr('Routing configuration saved'), 'success')
  closeRoutingConfig()
}

// Add Connection methods
const fetchWireguardInterfaces = async () => {
  try {
    const response = await getInterfaces()
    wireguardInterfaces.value = response || []
  } catch (err) {
    console.error('Failed to fetch WireGuard interfaces:', err)
    wireguardInterfaces.value = []
  }
}

const startAddConnection = (mode) => {
  pendingAddMode.value = mode
  if (mode === 'simple') {
    protocolSelectorTitle.value = tr('Add Connection')
    protocolSelectorSubtitle.value = tr('Choose the VPN protocol for the new connection')
  } else if (mode === 'manual') {
    protocolSelectorTitle.value = tr('Add Connection Manually')
    protocolSelectorSubtitle.value = tr('Select protocol for manual configuration')
  } else if (mode === 'template') {
    protocolSelectorTitle.value = tr('Add from Template')
    protocolSelectorSubtitle.value = tr('Select protocol to choose a template')
  }
  showProtocolSelector.value = true
}

const handleProtocolSelected = async (protocol) => {
  showProtocolSelector.value = false

  if (pendingAddMode.value === 'manual') {
    // Add Manually - show extended modals with all fields (no template-first mode)
    templateFirstMode.value = false
    await fetchWireguardInterfaces()
    await loadUsers()
    const overlayClient = wireguardInterfaces.value.find(i => i.interface_role === 'overlay_clients')
    defaultInterfaceId.value = wireguardInterfaces.value.length === 1
      ? wireguardInterfaces.value[0].id
      : overlayClient?.id || null
    if (protocol === 'wireguard') {
      showAddExtendedPeerModal.value = true
    } else if (protocol === 'openvpn') {
      showAddExtendedClientModal.value = true
    } else if (protocol === 'ipsec') {
      showAddExtendedIPSecConnectionModal.value = true
    }
  } else if (pendingAddMode.value === 'template') {
    // Add from Template - show extended modals with template-first mode
    templateFirstMode.value = true
    await fetchWireguardInterfaces()
    await loadUsers()
    if (protocol === 'wireguard') {
      showAddExtendedPeerModal.value = true
    } else if (protocol === 'openvpn') {
      showAddExtendedClientModal.value = true
    } else if (protocol === 'ipsec') {
      showAddExtendedIPSecConnectionModal.value = true
    }
  } else {
    // Add Simple - use the simple modals
    templateFirstMode.value = false
    if (protocol === 'wireguard') {
      await fetchWireguardInterfaces()
      await loadUsers()
      // Pre-fill interface if only one available, or use first overlay_clients interface
      const overlayClient = wireguardInterfaces.value.find(i => i.interface_role === 'overlay_clients')
      defaultInterfaceId.value = wireguardInterfaces.value.length === 1
        ? wireguardInterfaces.value[0].id
        : overlayClient?.id || null
      showAddSimplePeerModal.value = true
    } else if (protocol === 'openvpn') {
      showAddSimpleClientModal.value = true
    } else if (protocol === 'ipsec') {
      showAddSimpleIPSecConnectionModal.value = true
    }
  }

  pendingAddMode.value = null
}

const handleConnectionCreated = () => {
  showAddSimplePeerModal.value = false
  showAddSimpleClientModal.value = false
  showAddSimpleIPSecConnectionModal.value = false
  showAddExtendedPeerModal.value = false
  showAddExtendedClientModal.value = false
  showAddExtendedIPSecConnectionModal.value = false
  templateFirstMode.value = false
  fetchConnections()
  showToast(tr('Connection created successfully'), 'success')
}

// Load users for peer/client assignment
const loadUsers = async () => {
  try {
    const data = await apiRequest('/api/v1/users')
    users.value = data.users || []
  } catch (error) {
    console.error('Failed to load users:', error)
  }
}

// Handle click on connection in geo map
const handleConnectionClick = (geoNode, allPeersAtLocation) => {
  const nodeToUse = allPeersAtLocation && allPeersAtLocation.length > 0 ? allPeersAtLocation[0] : geoNode

  // Node ids look like "wg:peer-5" or "ip:ipsec-conn-5". The same number
  // exists for several protocols, so both parts decide; the client may be on
  // another page of the list.
  const id = String(nodeToUse.id ?? '').match(/(\d+)$/)?.[1]
  if (!id) {
    console.warn('[UnifiedConnectionsView] Node without a connection id:', nodeToUse)
    return
  }
  router.push(`/vpn/unified/connections/${nodeToUse.protocol || 'wireguard'}/${id}`)
}

// Watchers
watch([() => filters.protocol, () => filters.is_connected, () => filters.interface_name], () => {
  currentPage.value = 1
  fetchConnections()
})

let searchTimer
watch(() => filters.search, () => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(() => {
    currentPage.value = 1
    fetchConnections()
  }, 300)
})

// Connect client handlers
const handleConnectClientEdit = (peer) => {
  // Find the original connection object to pass to editConnection
  const conn = connections.value.find(c => c.id === peer.id && c.peer_type === 'connect_client')
  if (conn) {
    editConnection(conn)
  }
}

const handleConnectClientDelete = async (peer) => {
  const confirmed = await showConfirm({
    title: tr('Delete Connect Client'),
    message: tr('Are you sure you want to delete "{0}"? This cannot be undone.', [peer.peer_name]),
    confirmText: tr('Delete'),
    cancelText: tr('Cancel'),
    danger: true
  })
  if (!confirmed) return
  try {
    await deleteWireguardPeer(peer.id)
    showToast(tr('Connect client deleted'), 'success')
    fetchConnections()
  } catch (err) {
    showToast(tr('Failed to delete connect client'), 'error')
  }
}

// Lifecycle
// Auto-refresh so connect/disconnect state does not go stale until a manual reload.
const CONNECTIONS_REFRESH_INTERVAL = 30000
let connectionsRefreshId = null

onMounted(async () => {
  await checkGeolocationStatus()
  fetchConnections()
  fetchTemplates()
  fetchWireguardInterfaces()

  connectionsRefreshId = setInterval(() => {
    fetchConnections()
  }, CONNECTIONS_REFRESH_INTERVAL)
})

onUnmounted(() => {
  clearTimeout(searchTimer)
  if (connectionsRefreshId) {
    clearInterval(connectionsRefreshId)
    connectionsRefreshId = null
  }
})
</script>

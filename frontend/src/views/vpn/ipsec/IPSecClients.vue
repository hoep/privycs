<template>
  <div class="min-h-screen">
    <!-- Header -->
    <div>
      <div>
        <div class="phead">
          <div>
            <span class="k">[ IPSEC CLIENTS ]</span>
            <h1>IPSec Clients</h1>
            <p class="sub">Manage IPSec client connections and security associations</p>
          </div>
          <div class="flex items-center space-x-3">
            <span class="dx-live"><span class="pdot"></span> Live</span>
            <!-- Add Client Dropdown -->
            <Menu as="div" class="relative inline-block text-left">
              <MenuButton class="btn btn-primary btn-sm">
                <PlusIcon class="h-4 w-4" />
                Add Client
                <ChevronDownIcon class="h-4 w-4" />
              </MenuButton>
              <transition
                enter-active-class="transition ease-out duration-100"
                enter-from-class="transform opacity-0 scale-95"
                enter-to-class="transform opacity-100 scale-100"
                leave-active-class="transition ease-in duration-75"
                leave-from-class="transform opacity-100 scale-100"
                leave-to-class="transform opacity-0 scale-95"
              >
                <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-surface border border-border shadow-lg focus:outline-none">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="openAddSimpleModal"
                        :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'w-full flex items-center px-4 py-2 text-sm']"
                      >
                        <PlusIcon class="mr-3 h-5 w-5 text-text-secondary" />
                        Add Manually
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="openAddFromTemplateModal"
                        :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'w-full flex items-center px-4 py-2 text-sm']"
                      >
                        <DocumentDuplicateIcon class="mr-3 h-5 w-5 text-text-secondary" />
                        Add from Template
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
          </div>
        </div>
      </div>
    </div>

    <div class="pb-8">
      <!-- Tab Navigation -->
      <nav class="tabs" aria-label="Tabs">
        <button
          @click="activeTab = 'clients'"
          :class="['tab', activeTab === 'clients' ? 'active' : '']"
        >
          IPSec Clients
          <span class="c">{{ clientConnections.length }}</span>
        </button>
        <button
          @click="activeTab = 'exitpoints'"
          :class="['tab', activeTab === 'exitpoints' ? 'active' : '']"
        >
          VPN Exit Points
          <span class="c">{{ exitPointConnections.length }}</span>
        </button>
        <button
          @click="activeTab = 'geo'"
          :class="['tab', activeTab === 'geo' ? 'active' : '']"
        >
          Geo
        </button>
        <button
          @click="activeTab = 'templates'"
          :class="['tab', activeTab === 'templates' ? 'active' : '']"
        >
          Templates
        </button>
      </nav>

      <!-- ==================== CLIENTS TAB ==================== -->
      <div v-show="activeTab === 'clients'">
        <!-- Stats Cards -->
        <div class="if-kpis">
          <!-- Total Clients -->
          <div class="if-kpi">
            <div class="top">
              <span class="l">Total Clients</span>
              <div class="mk" style="background:rgba(0,205,171,.1)">
                <UsersIcon style="width:20px;height:20px;color:var(--teal)" />
              </div>
            </div>
            <div class="v">{{ clientStats.total }}</div>
            <div class="d">All configured clients</div>
            <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
          </div>

          <!-- Connected -->
          <div class="if-kpi">
            <div class="top">
              <span class="l">Connected Clients</span>
              <div class="mk" style="background:rgba(0,205,171,.1)">
                <CheckCircleIcon style="width:20px;height:20px;color:var(--teal)" />
              </div>
            </div>
            <div class="v">{{ clientStats.connected }}</div>
            <div class="d">Active connections</div>
            <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
          </div>

          <!-- Disconnected -->
          <div class="if-kpi">
            <div class="top">
              <span class="l">Disconnected Clients</span>
              <div class="mk" style="background:rgba(0,205,171,.1)">
                <XCircleIcon style="width:20px;height:20px;color:var(--teal)" />
              </div>
            </div>
            <div class="v">{{ clientStats.disconnected }}</div>
            <div class="d">Offline clients</div>
            <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
          </div>

          <!-- Active Interfaces -->
          <div class="if-kpi">
            <div class="top">
              <span class="l">Active Interfaces</span>
              <div class="mk" style="background:rgba(0,205,171,.1)">
                <GlobeAltIcon style="width:20px;height:20px;color:var(--teal)" />
              </div>
            </div>
            <div class="v">{{ clientStats.activeInterfaces }}</div>
            <div class="d">Running interfaces</div>
            <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
          </div>
        </div>

        <!-- View Toggle and Filter Bar -->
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
          </div>

          <!-- Search -->
          <div class="if-search">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="7"/><path d="M21 21l-4-4"/></svg>
            <input
              type="text"
              v-model="filters.search"
              placeholder="Search clients..."
            />
          </div>

          <!-- Interface Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="if-sel">
              {{ filters.interface !== 'all' ? filters.interface : 'All Interfaces' }}
              <ChevronDownIcon aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.interface = 'all'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <GlobeAltIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      All Interfaces
                    </button>
                  </MenuItem>
                  <MenuItem v-for="iface in availableInterfaces" :key="iface" v-slot="{ active }">
                    <button @click="filters.interface = iface" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <GlobeAltIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      {{ iface }}
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>

          <!-- Status Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="if-sel">
              {{ filters.status !== 'all' ? filters.status.charAt(0).toUpperCase() + filters.status.slice(1) : 'All Status' }}
              <ChevronDownIcon aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'all'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <CheckCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      All Status
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'connected'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <CheckCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      Connected
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'disconnected'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <XCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      Disconnected
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>
        </div>

        <!-- Loading State -->
        <div v-if="loading" class="pb-12">
          <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
            <div class="px-4 py-12 text-center bg-surface">
              <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
              <p class="mt-2 text-sm text-text-secondary">Loading clients...</p>
            </div>
          </div>
        </div>

        <!-- Empty State -->
        <div v-else-if="filteredClientConnections.length === 0" class="pb-12">
          <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
            <div class="px-4 py-12 text-center bg-surface">
              <LockClosedIcon class="mx-auto h-12 w-12 text-text-secondary" />
              <h3 class="mt-2 text-sm font-medium text-text">No clients</h3>
              <p class="mt-1 text-sm text-text-secondary">No active IPSec client connections found.</p>
            </div>
          </div>
        </div>

        <!-- Table View -->
        <div v-else-if="viewMode === 'table'" class="if-table panel" style="margin:0">
          <div class="ph">
            <span class="hl"><span class="gi"><ProtocolLogo protocol="ipsec" size="md" /></span> IPSec Clients</span>
            <div class="flex items-center" style="gap:12px">
              <span style="font-size:11px;color:var(--fg-4);font-family:var(--mono)">{{ sortedClientConnections.length }} total</span>
              <!-- Pagination -->
              <div v-if="totalPages > 1" class="flex items-center space-x-2">
                <button
                  @click="currentPage = Math.max(1, currentPage - 1)"
                  :disabled="currentPage === 1"
                  class="btn btn-ghost btn-sm"
                  :class="{ 'opacity-40 cursor-not-allowed': currentPage === 1 }"
                >
                  <ChevronLeftIcon class="h-4 w-4" />
                </button>
                <span style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">{{ currentPage }} / {{ totalPages }}</span>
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
          </div>

          <!-- Bulk Action Bar -->
          <div v-if="selectedClients.length > 0" class="p-3 bg-primary-50 dark:bg-primary-900/20 border-b border-primary-200 dark:border-primary-800 flex items-center justify-between">
            <span class="text-sm font-medium text-primary-700 dark:text-primary-300">
              {{ selectedClients.length }} client{{ selectedClients.length !== 1 ? 's' : '' }} selected
            </span>
            <div class="flex items-center space-x-2">
              <button @click="bulkDeleteClients" :disabled="bulkDeleting" class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-white bg-error-600 hover:bg-error-700 rounded-md disabled:opacity-50">
                {{ bulkDeleting ? 'Deleting...' : 'Delete Selected' }}
              </button>
              <button @click="selectedClients = []" class="btn btn-ghost btn-sm">Clear</button>
            </div>
          </div>

          <div class="overflow-x-auto">
            <table class="tbl">
              <thead>
                <tr>
                  <th style="width:40px">
                    <AppCheckbox :model-value="allClientsSelected" size="sm" @update:model-value="toggleSelectAllClients" />
                  </th>
                  <th>
                    <button @click="sortByColumn('connection_name')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Client Name
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="sortColumn === 'connection_name' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'connection_name' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>
                    <button @click="sortByColumn('interface_name')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Interface
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="sortColumn === 'interface_name' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'interface_name' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th>IP Address</th>
                  <th>Endpoint</th>
                  <th>
                    <button @click="sortByColumn('is_connected')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                      Status
                      <span class="ml-1 flex-none">
                        <ChevronDownIcon v-if="sortColumn === 'is_connected' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'is_connected' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th style="text-align:right;white-space:nowrap;position:sticky;right:0;background:var(--card);z-index:2;box-shadow:-10px 0 10px -10px rgba(0,0,0,.18)">Actions</th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr v-for="conn in paginatedClients" :key="conn.id" class="hover:bg-surface-secondary transition-colors" :class="isClientSelected(conn) ? 'bg-primary-50 dark:bg-primary-900/20' : ''">
                  <td style="width:40px">
                    <AppCheckbox :model-value="isClientSelected(conn)" size="sm" @update:model-value="toggleClientSelection(conn)" />
                  </td>
                  <!-- Client Name with Avatar -->
                  <td>
                    <div class="if-name">
                      <PeerAvatar :peer-type="conn.device_type || 'mobile'" size="md" />
                      <div class="if-nmeta">
                        <b>{{ conn.connection_name }}</b>
                        <span class="ip">{{ conn.remote_id || conn.user_id || 'IPSec' }}</span>
                      </div>
                    </div>
                  </td>
                  <!-- Interface -->
                  <td>{{ conn.interface_name }}</td>
                  <!-- IP Address (Virtual IP from backend) -->
                  <td class="ip">{{ conn.virtual_ip || '-' }}</td>
                  <!-- Endpoint with Country Flag -->
                  <td>
                    <div v-if="conn.remote_address" class="flex items-center space-x-2">
                      <div
                        v-if="geolocationAvailable && getGeoData(conn.remote_address)"
                        class="cursor-pointer"
                        @mouseenter="showTooltip($event, conn.remote_address)"
                        @mouseleave="hideTooltip"
                      >
                        <FlagIcon
                          :country-code="getGeoData(conn.remote_address)?.country_code || 'XX'"
                          :country-name="getGeoData(conn.remote_address)?.country"
                          :show-tooltip="false"
                          size="md"
                        />
                      </div>
                      <span class="ip" :title="conn.remote_address">{{ formatEndpoint(conn.remote_address) }}</span>
                    </div>
                    <span v-else class="ip">-</span>
                  </td>
                  <!-- Connection Status -->
                  <td>
                    <div class="flex flex-col gap-1">
                      <div class="flex items-center gap-1.5">
                        <ActivityStateBadge
                          :is-connected="conn.is_connected"
                          :last-byte-delta-at="conn.last_byte_delta_at"
                        />
                        <span
                          v-if="conn.mtu_warning"
                          :title="`MTU ${conn.mtu_warning.interface_mtu} > recommended ${conn.mtu_warning.recommended_mtu}`"
                          class="inline-flex items-center gap-0.5 rounded-full px-2 py-0.5 text-[11px] font-medium ring-1 ring-inset cursor-help bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-400/10 dark:text-warning-400 dark:ring-warning-400/30"
                        >
                          <ExclamationTriangleIcon class="h-3 w-3" />
                          MTU
                        </span>
                      </div>
                      <div v-if="conn.connected_since" class="text-xs text-text-secondary">
                        Since: {{ formatDate(conn.connected_since) }}
                      </div>
                    </div>
                  </td>
                  <!-- Actions -->
                  <td style="white-space:nowrap;position:sticky;right:0;background:var(--card);z-index:1;box-shadow:-10px 0 10px -10px rgba(0,0,0,.18)">
                    <div class="if-acts">
                      <!-- Download Profile -->
                      <AppTooltip text="Download profile">
                        <button @click="openProfileDownload(conn)">
                          <ArrowDownTrayIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <!-- VPN Exit Routing (overlay_clients only) -->
                      <AppTooltip v-if="isOverlayClient(conn)" text="Configure VPN Exit Routing">
                        <button @click="openRoutingConfig(conn)">
                          <GlobeAltIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <!-- Terminate Connection -->
                      <AppTooltip text="Terminate connection">
                        <button class="del" @click="terminateConnection(conn)">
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
          <div v-if="sortedClientConnections.length > 0" class="flex items-center justify-between" style="padding:14px 18px;border-top:1px solid var(--line)">
            <span style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">
              Showing {{ ((currentPage - 1) * itemsPerPage) + 1 }} to {{ Math.min(currentPage * itemsPerPage, sortedClientConnections.length) }} of {{ sortedClientConnections.length }} client(s)
            </span>
          </div>
        </div>

        <!-- Card View -->
        <div v-else class="if-cards">
          <div
            v-for="conn in filteredClientConnections"
            :key="conn.id"
            class="if-card"
          >
            <div class="flex flex-1 flex-col w-full items-center">
              <!-- Protocol roundel -->
              <div class="if-ring" style="background:rgba(37,99,235,.14)">
                <ProtocolLogo protocol="ipsec" size="lg" />
              </div>

              <!-- Client Name -->
              <div class="nm">{{ conn.connection_name }}</div>

              <!-- Interface (agent slot) -->
              <div class="agent">
                <GlobeAltIcon class="h-3 w-3" />
                {{ conn.interface_name }}
              </div>

              <!-- Protocol Tag -->
              <span class="ptag" style="color:#2563EB;background:rgba(37,99,235,.14)">IPSec</span>

              <!-- IP Address -->
              <div class="agent" style="margin-top:10px">
                {{ conn.virtual_ip || 'No IP' }}
              </div>

              <!-- Endpoint with Flag -->
              <div class="agent" style="margin-top:12px">
                <div
                  v-if="conn.remote_address"
                  class="flex items-center justify-center space-x-2"
                >
                  <FlagIcon
                    v-if="getGeoData(conn.remote_address)"
                    :country-code="getGeoData(conn.remote_address)?.country_code || 'XX'"
                    :show-tooltip="false"
                    size="md"
                  />
                  <code>{{ formatEndpoint(conn.remote_address) }}</code>
                </div>
                <div v-else>No endpoint</div>
              </div>

              <!-- RX / TX -->
              <div class="mt-3 grid grid-cols-2 gap-2 text-sm w-full">
                <div class="bg-primary-50 dark:bg-primary-900/20 rounded-lg p-2">
                  <p class="text-xs text-primary-600 dark:text-primary-400 flex items-center justify-center">
                    <ArrowDownTrayIcon class="h-3 w-3 mr-1" />
                    RX
                  </p>
                  <p class="text-sm font-semibold text-primary-700 dark:text-primary-300">{{ formatBytes(conn.bytes_in) }}</p>
                </div>
                <div class="bg-secondary-50 dark:bg-secondary-900/20 rounded-lg p-2">
                  <p class="text-xs text-secondary-600 dark:text-secondary-400 flex items-center justify-center">
                    <ArrowUpTrayIcon class="h-3 w-3 mr-1" />
                    TX
                  </p>
                  <p class="text-sm font-semibold text-secondary-700 dark:text-secondary-300">{{ formatBytes(conn.bytes_out) }}</p>
                </div>
              </div>

              <!-- Status -->
              <div class="stat">
                <span :class="conn.is_connected ? 'a' : ''">{{ conn.is_connected ? 'Connected' : 'Disconnected' }}</span>
                <span
                  v-if="conn.mtu_warning"
                  :title="`MTU ${conn.mtu_warning.interface_mtu} > recommended ${conn.mtu_warning.recommended_mtu}`"
                  class="inline-flex items-center gap-0.5 rounded-full px-2 py-0.5 text-[11px] font-medium ring-1 ring-inset cursor-help bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-400/10 dark:text-warning-400 dark:ring-warning-400/30"
                >
                  <ExclamationTriangleIcon class="h-3 w-3" />
                  MTU
                </span>
              </div>
            </div>

            <!-- Card Actions -->
            <div class="if-acts" style="margin-top:14px;width:100%;justify-content:center">
              <AppTooltip text="Details">
                <router-link :to="`/vpn/unified/connections/ipsec/${conn.id}`" style="width:28px;height:28px;border-radius:7px;display:flex;align-items:center;justify-content:center;color:var(--fg-4)">
                  <EyeIcon class="h-5 w-5" />
                </router-link>
              </AppTooltip>
              <AppTooltip text="Download profile">
                <button @click="openProfileDownload(conn)">
                  <ArrowDownTrayIcon class="h-5 w-5" />
                </button>
              </AppTooltip>
              <AppTooltip text="Terminate connection">
                <button class="del" @click="terminateConnection(conn)">
                  <XMarkIcon class="h-5 w-5" />
                </button>
              </AppTooltip>
            </div>
          </div>
        </div>
      </div>

      <!-- ==================== EXIT POINTS TAB ==================== -->
      <div v-show="activeTab === 'exitpoints'">
        <!-- Stats Cards for Exit Points -->
        <div class="if-kpis">
          <div class="if-kpi">
            <div class="top">
              <span class="l">Total Exits</span>
              <div class="mk" style="background:rgba(0,205,171,.1)">
                <GlobeAltIcon style="width:20px;height:20px;color:var(--teal)" />
              </div>
            </div>
            <div class="v">{{ exitStats.total }}</div>
            <div class="d">All exit point tunnels</div>
            <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
          </div>
          <div class="if-kpi">
            <div class="top">
              <span class="l">Online</span>
              <div class="mk" style="background:rgba(0,205,171,.1)">
                <CheckCircleIcon style="width:20px;height:20px;color:var(--teal)" />
              </div>
            </div>
            <div class="v">{{ exitStats.online }}</div>
            <div class="d">Active exit points</div>
            <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
          </div>
          <div class="if-kpi">
            <div class="top">
              <span class="l">Data Received</span>
              <div class="mk" style="background:rgba(0,205,171,.1)">
                <ArrowDownTrayIcon style="width:20px;height:20px;color:var(--teal)" />
              </div>
            </div>
            <div class="v">{{ formatBytes(exitStats.bytesIn) }}</div>
            <div class="d">Inbound traffic</div>
            <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
          </div>
          <div class="if-kpi">
            <div class="top">
              <span class="l">Data Sent</span>
              <div class="mk" style="background:rgba(0,205,171,.1)">
                <ArrowUpTrayIcon style="width:20px;height:20px;color:var(--teal)" />
              </div>
            </div>
            <div class="v">{{ formatBytes(exitStats.bytesOut) }}</div>
            <div class="d">Outbound traffic</div>
            <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
          </div>
        </div>

        <!-- Exit Points Table -->
        <div v-if="exitPointConnections.length === 0" class="pb-12">
          <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
            <div class="px-4 py-12 text-center bg-surface">
              <GlobeAltIcon class="mx-auto h-12 w-12 text-text-secondary" />
              <h3 class="mt-2 text-sm font-medium text-text">No exit points</h3>
              <p class="mt-1 text-sm text-text-secondary">No IPSec overlay exit point connections found.</p>
            </div>
          </div>
        </div>
        <div v-else class="if-table panel" style="margin:0">
          <div class="ph">
            <span class="hl"><span class="gi"><GlobeAltIcon /></span> VPN Exit Points</span>
            <span style="font-size:11px;color:var(--fg-4);font-family:var(--mono)">{{ exitPointConnections.length }} exit point(s)</span>
          </div>
          <div class="overflow-x-auto">
            <table class="tbl">
              <thead>
                <tr>
                  <th scope="col">Exit Point</th>
                  <th scope="col">Interface</th>
                  <th scope="col">Remote</th>
                  <th scope="col">Data</th>
                  <th scope="col">State</th>
                  <th scope="col" style="text-align:right;white-space:nowrap;position:sticky;right:0;background:var(--card);z-index:2;box-shadow:-10px 0 10px -10px rgba(0,0,0,.18)">Actions</th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr
                  v-for="conn in exitPointConnections"
                  :key="conn.id"
                  :data-ipsec-conn-id="conn.id"
                  class="hover:bg-surface-secondary transition-colors"
                  :class="highlightedConnId === conn.id ? 'ring-2 ring-inset ring-primary-500 bg-primary-50/40 dark:bg-primary-900/20' : ''"
                >
                  <td>
                    <div class="if-name">
                      <PeerAvatar peer-type="vpn_exit" size="md" />
                      <div class="if-nmeta">
                        <b>{{ conn.connection_name }}</b>
                      </div>
                    </div>
                  </td>
                  <td>{{ conn.interface_name }}</td>
                  <td class="ip">{{ formatEndpoint(conn.remote_address) }}</td>
                  <td>
                    <div class="text-xs">
                      <p class="text-primary-600 dark:text-primary-400">RX: {{ formatBytes(conn.bytes_in) }}</p>
                      <p class="text-secondary-600 dark:text-secondary-400">TX: {{ formatBytes(conn.bytes_out) }}</p>
                    </div>
                  </td>
                  <td>
                    <span :class="conn.is_connected ? 'pill on' : 'pill off'"><span class="pdot"></span>{{ conn.is_connected ? 'Connected' : 'Disconnected' }}</span>
                  </td>
                  <td style="white-space:nowrap;position:sticky;right:0;background:var(--card);z-index:1;box-shadow:-10px 0 10px -10px rgba(0,0,0,.18)">
                    <div class="if-acts">
                      <AppTooltip text="Details">
                        <router-link :to="`/vpn/unified/connections/ipsec/${conn.id}`" style="width:28px;height:28px;border-radius:7px;display:flex;align-items:center;justify-content:center;color:var(--fg-4)">
                          <EyeIcon class="h-5 w-5" />
                        </router-link>
                      </AppTooltip>
                      <AppTooltip text="Terminate">
                        <button class="del" @click="terminateConnection(conn)">
                          <XMarkIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <!-- ==================== GEO TAB ==================== -->
      <div v-show="activeTab === 'geo'">
        <IPSecClientsGeoGraph
          title="IPSec Client Locations"
          subtitle="Geographic distribution of IPSec interfaces and connected clients"
          :search-term="filters.search"
        />
      </div>

      <!-- ==================== TEMPLATES TAB ==================== -->
      <div v-show="activeTab === 'templates'">
        <IPSecTemplatesTab :interfaces="interfaces" />
      </div>
    </div>

    <!-- Geolocation Tooltip with Map -->
    <GeolocationTooltip
      :geo-data="tooltipGeoData"
      :target-element="tooltipTargetElement"
      :is-visible="tooltipVisible"
    />

    <!-- IPSec Profile Download Modal -->
    <TransitionRoot as="template" :show="showProfileModal">
      <Dialog class="relative z-50" @close="closeProfileModal">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 transition-opacity" style="background:rgba(0,0,0,.55)" />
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
              <DialogPanel
                class="set-scope relative transform text-left transition-all sm:my-8 sm:w-full sm:max-w-lg"
                style="background:var(--card);border:1px solid var(--line);border-radius:16px;padding:24px"
              >
                <!-- Header -->
                <div class="flex items-start justify-between" style="margin-bottom:18px">
                  <div class="flex items-center" style="gap:12px">
                    <div class="flex-shrink-0">
                      <div class="flex items-center justify-center" style="width:40px;height:40px;border-radius:10px;background:rgba(0,205,171,.12)">
                        <ArrowDownTrayIcon style="width:22px;height:22px;color:var(--teal)" />
                      </div>
                    </div>
                    <div>
                      <span class="kick">[ DOWNLOAD PROFILE ]</span>
                      <DialogTitle style="font-size:16px;font-weight:700;color:var(--fg)">
                        Download VPN Profile
                      </DialogTitle>
                      <p style="font-size:12.5px;color:var(--fg-3);margin-top:2px">
                        {{ profileConnection?.connection_name }}
                      </p>
                    </div>
                  </div>
                  <button
                    @click="closeProfileModal"
                    class="focus:outline-none"
                    style="color:var(--fg-4)"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>

                <!-- Platform Download Buttons -->
                <div class="space-y-3">
                  <!-- iOS / macOS -->
                  <button
                    @click="downloadProfile('ios')"
                    :disabled="profileDownloading"
                    class="w-full flex items-center justify-between dl-row disabled:opacity-50"
                  >
                    <div class="flex items-center" style="gap:12px">
                      <div class="flex items-center justify-center" style="width:40px;height:40px;border-radius:10px;background:var(--surface-3)">
                        <svg style="width:22px;height:22px;color:var(--fg-2)" viewBox="0 0 24 24" fill="currentColor"><path d="M18.71 19.5c-.83 1.24-1.71 2.45-3.05 2.47-1.34.03-1.77-.79-3.29-.79-1.53 0-2 .77-3.27.82-1.31.05-2.3-1.32-3.14-2.53C4.25 17 2.94 12.45 4.7 9.39c.87-1.52 2.43-2.48 4.12-2.51 1.28-.02 2.5.87 3.29.87.78 0 2.26-1.07 3.8-.91.65.03 2.47.26 3.64 1.98-.09.06-2.17 1.28-2.15 3.81.03 3.02 2.65 4.03 2.68 4.04-.03.07-.42 1.44-1.38 2.83M13 3.5c.73-.83 1.94-1.46 2.94-1.5.13 1.17-.34 2.35-1.04 3.19-.69.85-1.83 1.51-2.95 1.42-.15-1.15.41-2.35 1.05-3.11z"/></svg>
                      </div>
                      <div class="text-left">
                        <p style="font-size:14px;font-weight:600;color:var(--fg)">iPhone / iPad / macOS</p>
                        <p style="font-size:12px;color:var(--fg-3)">.mobileconfig profile</p>
                      </div>
                    </div>
                    <div v-if="profileDownloading === 'ios'" class="animate-spin rounded-full h-5 w-5" style="border:2px solid var(--line-2);border-bottom-color:var(--teal)"></div>
                    <ArrowDownTrayIcon v-else class="h-5 w-5" style="color:var(--fg-4)" />
                  </button>

                  <!-- Android -->
                  <button
                    @click="downloadProfile('android')"
                    :disabled="profileDownloading"
                    class="w-full flex items-center justify-between dl-row disabled:opacity-50"
                  >
                    <div class="flex items-center" style="gap:12px">
                      <div class="flex items-center justify-center" style="width:40px;height:40px;border-radius:10px;background:rgba(0,205,171,.1)">
                        <svg style="width:22px;height:22px;color:var(--ok-fg)" viewBox="0 0 24 24" fill="currentColor"><path d="M17.523 15.341a.947.947 0 0 0 0-1.887.947.947 0 0 0 0 1.887zm-11.046 0a.947.947 0 0 0 0-1.887.947.947 0 0 0 0 1.887zm11.405-6.02l1.997-3.46a.416.416 0 0 0-.152-.567.416.416 0 0 0-.568.152l-2.024 3.505A12.24 12.24 0 0 0 12 7.739c-1.836 0-3.573.415-5.135 1.152L4.84 5.446a.416.416 0 0 0-.567-.152.416.416 0 0 0-.152.567l1.997 3.46C2.688 11.186.343 14.688 0 18.84h24c-.344-4.152-2.689-7.654-6.118-9.519z"/></svg>
                      </div>
                      <div class="text-left">
                        <p style="font-size:14px;font-weight:600;color:var(--fg)">Android</p>
                        <p style="font-size:12px;color:var(--fg-3)">.sswan strongSwan profile</p>
                      </div>
                    </div>
                    <div v-if="profileDownloading === 'android'" class="animate-spin rounded-full h-5 w-5" style="border:2px solid var(--line-2);border-bottom-color:var(--teal)"></div>
                    <ArrowDownTrayIcon v-else class="h-5 w-5" style="color:var(--fg-4)" />
                  </button>

                  <!-- Windows -->
                  <button
                    @click="downloadProfile('windows')"
                    :disabled="profileDownloading"
                    class="w-full flex items-center justify-between dl-row disabled:opacity-50"
                  >
                    <div class="flex items-center" style="gap:12px">
                      <div class="flex items-center justify-center" style="width:40px;height:40px;border-radius:10px;background:rgba(0,205,171,.1)">
                        <svg style="width:22px;height:22px;color:var(--teal)" viewBox="0 0 24 24" fill="currentColor"><path d="M0 3.449L9.75 2.1v9.451H0m10.949-9.602L24 0v11.4H10.949M0 12.6h9.75v9.451L0 20.699M10.949 12.6H24V24l-12.9-1.801"/></svg>
                      </div>
                      <div class="text-left">
                        <p style="font-size:14px;font-weight:600;color:var(--fg)">Windows</p>
                        <p style="font-size:12px;color:var(--fg-3)">.cmd auto-setup (double-click to install)</p>
                      </div>
                    </div>
                    <div v-if="profileDownloading === 'windows'" class="animate-spin rounded-full h-5 w-5" style="border:2px solid var(--line-2);border-bottom-color:var(--teal)"></div>
                    <ArrowDownTrayIcon v-else class="h-5 w-5" style="color:var(--fg-4)" />
                  </button>

                  <!-- Linux -->
                  <button
                    @click="downloadProfile('linux')"
                    :disabled="profileDownloading"
                    class="w-full flex items-center justify-between dl-row disabled:opacity-50"
                  >
                    <div class="flex items-center" style="gap:12px">
                      <div class="flex items-center justify-center" style="width:40px;height:40px;border-radius:10px;background:rgba(255,176,32,.12)">
                        <svg style="width:22px;height:22px;color:var(--warn-fg)" viewBox="0 0 24 24" fill="currentColor"><path d="M12.504 0c-.155 0-.315.008-.48.021-4.226.333-3.105 4.807-3.17 6.298-.076 1.092-.3 1.953-1.05 3.02-.885 1.051-2.127 2.75-2.716 4.521-.278.832-.41 1.684-.287 2.489a.424.424 0 0 0-.11.135c-.26.268-.45.6-.663.839-.199.199-.485.267-.797.4-.313.136-.658.269-.864.68-.09.189-.136.394-.132.602 0 .199.027.4.055.536.058.399.116.728.04.97-.249.68-.28 1.145-.106 1.484.174.334.535.47.94.601.81.2 1.91.135 2.774.6.926.466 1.866.67 2.616.47.526-.116.97-.464 1.208-.946.587-.003 1.23-.269 2.26-.334.699-.058 1.574.267 2.577.2.025.134.063.198.114.333l.003.003c.391.778 1.113 1.368 1.884 1.43.868.074 1.741-.07 2.51-.603.24-.16.45-.378.663-.544.213-.163.45-.343.762-.534.311-.2.677-.396.9-.665.24-.287.367-.648.268-1.07-.06-.258-.202-.529-.396-.734.098-.663.166-1.347-.003-1.964-.092-.33-.263-.6-.466-.798a.654.654 0 0 0-.074-.077c.396-.59.573-1.164.588-1.734.024-.6-.189-1.2-.57-1.8-.396-.6-.93-1.2-1.528-1.8-.546-.546-.97-1.146-1.238-1.8-.27-.66-.37-1.37-.37-2.1 0-2.25.37-5.1-2.26-6.45A4.322 4.322 0 0 0 12.504 0zm-.253 1.066a3.24 3.24 0 0 1 1.447.396c2.062 1.062 1.758 3.564 1.758 5.738 0 .837.116 1.655.451 2.437.33.78.831 1.455 1.433 2.055.578.578 1.082 1.137 1.437 1.69.359.555.53 1.062.51 1.524-.012.33-.1.66-.34.98-.002-.336-.128-.676-.372-.953-.382-.437-.93-.67-1.532-.839-.598-.165-1.247-.25-1.832-.53a3.99 3.99 0 0 1-1.07-.768c-.12.06-.236.134-.36.194-.497.236-.97.335-1.45.422-.48.088-.96.16-1.431.315a4.84 4.84 0 0 0-1.266.672c-.267-.11-.518-.244-.754-.4-.473-.314-.86-.715-1.162-1.183.223-.066.476-.114.71-.243.463-.252.726-.685.83-1.255.104-.574.037-1.277-.17-2.097-.429-1.702-1.587-3.316-2.426-4.308-.674-.797-.893-1.602-.867-2.543.027-.94.328-2 .837-2.893a5.93 5.93 0 0 1 1.72-1.947A3.67 3.67 0 0 1 12.25 1.066z"/></svg>
                      </div>
                      <div class="text-left">
                        <p style="font-size:14px;font-weight:600;color:var(--fg)">Linux</p>
                        <p style="font-size:12px;color:var(--fg-3)">.sh auto-setup script (strongSwan/swanctl)</p>
                      </div>
                    </div>
                    <div v-if="profileDownloading === 'linux'" class="animate-spin rounded-full h-5 w-5" style="border:2px solid var(--line-2);border-bottom-color:var(--teal)"></div>
                    <ArrowDownTrayIcon v-else class="h-5 w-5" style="color:var(--fg-4)" />
                  </button>

                  <!-- PKCS#12 Certificate Bundle -->
                  <button
                    @click="downloadProfile('pkcs12')"
                    :disabled="profileDownloading"
                    class="w-full flex items-center justify-between dl-row disabled:opacity-50"
                  >
                    <div class="flex items-center" style="gap:12px">
                      <div class="flex items-center justify-center" style="width:40px;height:40px;border-radius:10px;background:rgba(124,77,255,.14)">
                        <svg style="width:22px;height:22px;color:#7C4DFF" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="11" width="18" height="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>
                      </div>
                      <div class="text-left">
                        <p style="font-size:14px;font-weight:600;color:var(--fg)">PKCS#12 Certificate</p>
                        <p style="font-size:12px;color:var(--fg-3)">.p12 bundle (manual setup)</p>
                      </div>
                    </div>
                    <div v-if="profileDownloading === 'pkcs12'" class="animate-spin rounded-full h-5 w-5" style="border:2px solid var(--line-2);border-bottom-color:var(--teal)"></div>
                    <ArrowDownTrayIcon v-else class="h-5 w-5" style="color:var(--fg-4)" />
                  </button>
                </div>

                <!-- Footer -->
                <div class="btnbar" style="margin-top:18px">
                  <span class="sp"></span>
                  <button
                    @click="closeProfileModal"
                    class="btn btn-ghost btn-sm"
                  >
                    Close
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- VPN Exit Routing Config Modal -->
    <PeerRoutingConfig
      v-if="routingConfigPeer"
      :peer="routingConfigPeer"
      :is-open="showRoutingConfig"
      :provider-interface-id="overlayProviderInterfaceId"
      :server-interface-id="routingConfigPeer?.interface_id"
      @close="closeRoutingConfig"
      @saved="handleRoutingSaved"
    />

    <!-- Add Simple IPSec Connection Modal -->
    <AddSimpleIPSecConnectionModal
      :open="showAddSimpleModal"
      @close="showAddSimpleModal = false"
      @created="handleConnectionCreated"
    />

    <!-- Add Extended IPSec Connection Modal (Template Mode) -->
    <AddExtendedIPSecConnectionModal
      :open="showAddExtendedModal"
      :users="[]"
      :template-first-mode="true"
      @close="showAddExtendedModal = false"
      @created="handleConnectionCreated"
    />

    <!-- Confirmation modals replacing native window.confirm() — issue #4
         requested IPSec parity with the WireGuard/OpenVPN delete UX which
         already uses HeadlessUI dialogs. Reusing the existing
         ConfirmationModal component (was unused in the codebase prior). -->
    <ConfirmationModal
      :is-open="bulkConfirmOpen"
      title="Delete IPSec connections"
      :message="`Delete ${selectedClients.length} IPSec connection${selectedClients.length === 1 ? '' : 's'}? This cannot be undone.`"
      confirm-text="Delete"
      variant="danger"
      @confirm="confirmBulkDelete"
      @cancel="bulkConfirmOpen = false"
    />
    <ConfirmationModal
      :is-open="terminateConfirmOpen"
      title="Terminate connection"
      :message="`Terminate connection &quot;${connectionToTerminate?.connection_name || ''}&quot;? The IPSec SA will be torn down immediately.`"
      confirm-text="Terminate"
      variant="danger"
      @confirm="confirmTerminate"
      @cancel="terminateConfirmOpen = false"
    />
  </div>

</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useToast } from '@/composables/useToast'
import {
  UsersIcon,
  LockClosedIcon,
  ArrowPathIcon,
  CheckCircleIcon,
  XCircleIcon,
  ArrowDownTrayIcon,
  ArrowUpTrayIcon,
  MagnifyingGlassIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  TableCellsIcon,
  Squares2X2Icon,
  EyeIcon,
  XMarkIcon,
  GlobeAltIcon,
  TrashIcon,
  PlusIcon,
  DocumentDuplicateIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import { getIPSecConnections, terminateIPSecConnection, getIPSecInterfaces, downloadIPSecIOSProfile, downloadIPSecAndroidProfile, downloadIPSecWindowsProfile, downloadIPSecLinuxProfile, downloadIPSecPKCS12 } from '@/services/ipsecApi'
import IPSecClientsGeoGraph from '@/components/ipsec/IPSecClientsGeoGraph.vue'
import IPSecTemplatesTab from '@/components/ipsec/IPSecTemplatesTab.vue'
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import PeerRoutingConfig from '@/components/overlay/PeerRoutingConfig.vue'
import GeolocationTooltip from '@/components/ui/GeolocationTooltip.vue'
import ActivityStateBadge from '@/components/ui/ActivityStateBadge.vue'
import { useGeolocation } from '@/composables/useGeolocation'
import unifiedVpnApi from '@/services/unifiedVpnApi'
import AddSimpleIPSecConnectionModal from '@/components/ipsec/AddSimpleIPSecConnectionModal.vue'
import AddExtendedIPSecConnectionModal from '@/components/ipsec/AddExtendedIPSecConnectionModal.vue'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const toast = useToast()
const { batchLookupIPs, geolocationAvailable } = useGeolocation()

// Active tab (URL-synced via child route path)
const route = useRoute()
const router = useRouter()
const ipsecPathToTab = { 'overview': 'clients', 'exitpoints': 'exitpoints', 'geo': 'geo', 'templates': 'templates' }
const ipsecTabToPath = { 'clients': 'overview', 'exitpoints': 'exitpoints', 'geo': 'geo', 'templates': 'templates' }
const getTabFromPath = () => {
  const segment = route.path.split('/').filter(Boolean).pop() || ''
  return ipsecPathToTab[segment] || 'clients'
}
const activeTab = ref(getTabFromPath())
watch(activeTab, (newTab) => {
  const pathSegment = ipsecTabToPath[newTab] || newTab
  const targetPath = `/vpn/ipsec/clients/${pathSegment}`
  if (route.path !== targetPath) router.replace(targetPath)
})
watch(() => route.path, () => {
  const tab = getTabFromPath()
  if (tab !== activeTab.value) activeTab.value = tab
})

// State
const loading = ref(false)
const connections = ref([])
const interfaces = ref([])
const viewMode = ref('table')

// Bulk selection
const selectedClients = ref([])
const bulkDeleting = ref(false)

const allClientsSelected = computed(() => {
  return paginatedClients.value.length > 0 &&
    paginatedClients.value.every(c => selectedClients.value.includes(c.id))
})

function isClientSelected(conn) {
  return selectedClients.value.includes(conn.id)
}

function toggleClientSelection(conn) {
  const idx = selectedClients.value.indexOf(conn.id)
  if (idx >= 0) selectedClients.value.splice(idx, 1)
  else selectedClients.value.push(conn.id)
}

function toggleSelectAllClients() {
  if (allClientsSelected.value) selectedClients.value = []
  else selectedClients.value = paginatedClients.value.map(c => c.id)
}

// Bulk-delete confirmation state. The actual delete logic lives in
// confirmBulkDelete() so the modal can drive it via @confirm; clicking
// the bulk-delete button just opens the modal. Pre-fix this used native
// window.confirm() — replaced for parity with WG/OpenVPN UX (issue #4).
const bulkConfirmOpen = ref(false)

function bulkDeleteClients() {
  if (selectedClients.value.length === 0) return
  bulkConfirmOpen.value = true
}

async function confirmBulkDelete() {
  bulkConfirmOpen.value = false
  bulkDeleting.value = true
  try {
    const { apiRequest } = await import('@/config/api')
    await apiRequest('/api/v1/vpn/connections/bulk-delete', {
      method: 'POST',
      data: {
        connection_ids: selectedClients.value.map(id => ({ protocol: 'ipsec', id }))
      }
    })
    selectedClients.value = []
    await loadConnections()
  } catch (e) {
    toast.error('Bulk delete failed: ' + (e.message || e))
  } finally {
    bulkDeleting.value = false
  }
}

// Sorting & Pagination
const sortColumn = ref('connection_name')
const sortOrder = ref('asc')
const currentPage = ref(1)
const itemsPerPage = 10

// Geolocation
const geoDataCache = ref(new Map())
const tooltipVisible = ref(false)
const tooltipGeoData = ref(null)
const tooltipTargetElement = ref(null)

// Profile Download Modal
const showProfileModal = ref(false)
const profileConnection = ref(null)
const profileDownloading = ref(null)

// Routing Config Modal
const showRoutingConfig = ref(false)
const routingConfigPeer = ref(null)
const overlayProviderInterfaceId = ref(null)

// Add Client Modals
const showAddSimpleModal = ref(false)
const showAddExtendedModal = ref(false)

const openAddSimpleModal = () => {
  showAddSimpleModal.value = true
}

const openAddFromTemplateModal = () => {
  showAddExtendedModal.value = true
}

const handleConnectionCreated = () => {
  showAddSimpleModal.value = false
  showAddExtendedModal.value = false
  fetchConnections()
}

// Filters
const filters = ref({
  search: '',
  interface: 'all',
  status: 'all'
})

// Split connections into client vs exit point
const clientConnections = computed(() => {
  return connections.value.filter(c => !isExitPoint(c))
})

const exitPointConnections = computed(() => {
  return connections.value.filter(c => isExitPoint(c))
})

function isExitPoint(conn) {
  if (conn.is_exit_point) return true
  if (conn.interface_role === 'overlay_exit') return true
  return false
}

function isOverlayClient(conn) {
  return conn.interface_role === 'overlay_clients'
}

// Client stats — derived from the fully-filtered display list so the KPI
// cards track the active search/interface/status filters (same array the
// table rows render after all filters, before pagination).
const clientStats = computed(() => {
  const conns = filteredClientConnections.value
  const connected = conns.filter(c => c.is_connected).length
  return {
    total: conns.length,
    connected,
    disconnected: conns.length - connected,
    activeInterfaces: new Set(conns.map(c => c.interface_name)).size
  }
})

// Exit point stats
const exitStats = computed(() => {
  const conns = exitPointConnections.value
  return {
    total: conns.length,
    online: conns.filter(c => c.is_connected).length,
    bytesIn: conns.reduce((sum, c) => sum + (c.bytes_in || 0), 0),
    bytesOut: conns.reduce((sum, c) => sum + (c.bytes_out || 0), 0)
  }
})

// Available interfaces for filter
const availableInterfaces = computed(() => {
  const ifaces = new Set(connections.value.map(c => c.interface_name))
  return Array.from(ifaces).sort()
})

// Filtered client connections
const filteredClientConnections = computed(() => {
  let result = [...clientConnections.value]

  if (filters.value.search) {
    const search = filters.value.search.toLowerCase()
    result = result.filter(c =>
      c.connection_name?.toLowerCase().includes(search) ||
      c.interface_name?.toLowerCase().includes(search) ||
      c.remote_id?.toLowerCase().includes(search) ||
      c.remote_address?.toLowerCase().includes(search) ||
      c.virtual_ip?.toLowerCase().includes(search) ||
      c.user_id?.toLowerCase().includes(search)
    )
  }

  if (filters.value.interface !== 'all') {
    result = result.filter(c => c.interface_name === filters.value.interface)
  }

  if (filters.value.status !== 'all') {
    if (filters.value.status === 'connected') {
      result = result.filter(c => c.is_connected)
    } else if (filters.value.status === 'disconnected') {
      result = result.filter(c => !c.is_connected)
    }
  }

  return result
})

// Sorted client connections
const sortedClientConnections = computed(() => {
  const sorted = [...filteredClientConnections.value]
  sorted.sort((a, b) => {
    let valA = a[sortColumn.value]
    let valB = b[sortColumn.value]

    if (sortColumn.value === 'interface_name') {
      valA = a.interface_name || ''
      valB = b.interface_name || ''
    }

    if (typeof valA === 'string') valA = valA.toLowerCase()
    if (typeof valB === 'string') valB = valB.toLowerCase()

    if (valA < valB) return sortOrder.value === 'asc' ? -1 : 1
    if (valA > valB) return sortOrder.value === 'asc' ? 1 : -1
    return 0
  })
  return sorted
})

const totalPages = computed(() => Math.ceil(sortedClientConnections.value.length / itemsPerPage))

const paginatedClients = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage
  const end = start + itemsPerPage
  return sortedClientConnections.value.slice(start, end)
})

const sortByColumn = (column) => {
  if (sortColumn.value === column) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
  currentPage.value = 1
}

function getStatusBadge(isConnected) {
  if (isConnected) {
    return 'bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-400/10 dark:text-success-400 dark:ring-success-400/30'
  }
  return 'bg-surface-tertiary text-text-secondary ring-border dark:ring-border'
}

function extractIP(endpoint) {
  if (!endpoint) return null
  let cleaned = endpoint.replace(/^(udp6|udp|tcp6|tcp):/, '')
  // Handle IPv6 [addr]:port
  const ipv6Match = cleaned.match(/^\[([^\]]+)\]/)
  if (ipv6Match) return ipv6Match[1]
  // Handle IPv4 addr:port or just addr
  const parts = cleaned.split(':')
  if (parts.length <= 2 && !cleaned.includes('::')) {
    return parts[0].split('/')[0]
  }
  return cleaned.split('/')[0]
}

function formatEndpoint(endpoint) {
  if (!endpoint) return '-'
  let cleaned = endpoint.replace(/^(udp6|udp|tcp6|tcp):/, '')
  let ip = cleaned
  let port = ''
  const ipv6Match = cleaned.match(/^\[([^\]]+)\]:(\d+)$/)
  if (ipv6Match) {
    ip = ipv6Match[1]
    port = ipv6Match[2]
  } else {
    const parts = cleaned.split(':')
    if (parts.length === 2 && !cleaned.includes('::')) {
      ip = parts[0]
      port = parts[1]
    }
  }
  ip = ip.split('/')[0]
  return port ? `${ip}:${port}` : ip
}

function formatDate(dateStr) {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  const now = new Date()
  const diffMs = now - date
  const diffMins = Math.floor(diffMs / 60000)
  if (diffMins < 1) return 'Just now'
  if (diffMins < 60) return `${diffMins}m ago`
  if (diffMins < 1440) return `${Math.floor(diffMins / 60)}h ago`
  return date.toLocaleDateString()
}

function getGeoData(endpoint) {
  if (!endpoint) return null
  const ip = extractIP(endpoint)
  return ip ? geoDataCache.value.get(ip) || null : null
}

// Geolocation tooltip handlers
function showTooltip(event, endpoint) {
  const geoData = getGeoData(endpoint)
  if (!geoData) return
  tooltipGeoData.value = geoData
  tooltipTargetElement.value = event.currentTarget
  tooltipVisible.value = true
}

function hideTooltip() {
  tooltipVisible.value = false
  tooltipGeoData.value = null
  tooltipTargetElement.value = null
}

// Profile download modal
function openProfileDownload(conn) {
  profileConnection.value = conn
  profileDownloading.value = null
  showProfileModal.value = true
}

function closeProfileModal() {
  showProfileModal.value = false
  profileConnection.value = null
}

async function downloadProfile(type) {
  if (!profileConnection.value) return
  const connId = profileConnection.value.id
  const connName = profileConnection.value.connection_name
  profileDownloading.value = type

  try {
    let blob, filename
    if (type === 'ios') {
      blob = await downloadIPSecIOSProfile(connId)
      filename = `${connName}.mobileconfig`
    } else if (type === 'android') {
      blob = await downloadIPSecAndroidProfile(connId)
      filename = `${connName}.sswan`
    } else if (type === 'windows') {
      blob = await downloadIPSecWindowsProfile(connId)
      filename = `${connName}-vpn-setup.cmd`
    } else if (type === 'linux') {
      blob = await downloadIPSecLinuxProfile(connId)
      filename = `${connName}-vpn-setup.sh`
    } else {
      blob = await downloadIPSecPKCS12(connId)
      filename = `${connName}.p12`
    }

    // Trigger browser download
    const url = window.URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = filename
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    window.URL.revokeObjectURL(url)
    toast.success(`Downloaded ${filename}`)
  } catch (err) {
    console.error(`Failed to download IPSec ${type} profile:`, err)
    toast.error(`Failed to download ${type} profile`)
  } finally {
    profileDownloading.value = null
  }
}

// VPN Exit Routing Config
async function openRoutingConfig(conn) {
  routingConfigPeer.value = {
    id: conn.id,
    peer_id: conn.id,
    peer_name: conn.connection_name,
    interface_id: conn.interface_id,
    interface_name: conn.interface_name,
    protocol: 'ipsec'
  }

  try {
    const response = await unifiedVpnApi.listInterfaces({})
    const ifaces = response.interfaces || response || []
    const providerInterface = ifaces.find(i => i.interface_role === 'overlay_providers')
    overlayProviderInterfaceId.value = providerInterface?.id || null
  } catch (err) {
    console.error('Failed to find overlay provider interface:', err)
    overlayProviderInterfaceId.value = null
  }

  showRoutingConfig.value = true
}

function closeRoutingConfig() {
  showRoutingConfig.value = false
  routingConfigPeer.value = null
}

function handleRoutingSaved() {
  toast.success('Routing configuration saved')
  closeRoutingConfig()
}

// Methods
async function fetchConnections() {
  loading.value = true
  try {
    const response = await getIPSecConnections()
    connections.value = response.connections || []

    // Lookup geolocation for remote addresses
    if (geolocationAvailable.value) {
      const ips = connections.value
        .filter(c => c.remote_address)
        .map(c => extractIP(c.remote_address))
        .filter(ip => ip)

      if (ips.length > 0) {
        const results = await batchLookupIPs(ips)
        if (results && results.forEach) {
          results.forEach((data, ip) => {
            geoDataCache.value.set(ip, data)
          })
        }
      }
    }
  } catch (error) {
    console.error('Failed to fetch connections:', error)
    toast.error('Failed to load IPSec clients')
  } finally {
    loading.value = false
  }
}

async function fetchInterfaces() {
  try {
    const response = await getIPSecInterfaces()
    interfaces.value = response.interfaces || []
  } catch (error) {
    console.error('Failed to fetch IPSec interfaces:', error)
  }
}

// Terminate confirmation state. Same modal-driven pattern as bulkDelete.
// connectionToTerminate is the conn record being acted on; the modal
// reads its connection_name for the prompt and the confirm handler
// uses the cached id.
const terminateConfirmOpen = ref(false)
const connectionToTerminate = ref(null)

function terminateConnection(conn) {
  connectionToTerminate.value = conn
  terminateConfirmOpen.value = true
}

async function confirmTerminate() {
  const conn = connectionToTerminate.value
  terminateConfirmOpen.value = false
  if (!conn) return

  try {
    await terminateIPSecConnection(conn.id)
    toast.success(`Connection ${conn.connection_name} terminated`)
    fetchConnections()
  } catch (error) {
    console.error('Failed to terminate connection:', error)
    toast.error(`Failed to terminate connection: ${error.message}`)
  } finally {
    connectionToTerminate.value = null
  }
}

function formatBytes(bytes) {
  if (!bytes || bytes === 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  return `${(bytes / Math.pow(1024, i)).toFixed(1)} ${units[i]}`
}

// Highlight a row when arriving via a deep link from the unified exit-point
// view (?highlight=<connection_id>). The unified view's IPSec edit affordance
// hands off here because IPSec connections live behind their own API surface
// and don't share a modal with WireGuard/OpenVPN.
const highlightedConnId = ref(null)
function applyHighlightFromQuery() {
  const raw = route.query.highlight
  if (!raw) return
  const id = parseInt(String(raw), 10)
  if (Number.isNaN(id)) return
  highlightedConnId.value = id
  // Scroll into view once the row is rendered. Wait two frames so Vue has
  // committed both the activeTab swap and the v-for output.
  requestAnimationFrame(() => requestAnimationFrame(() => {
    const el = document.querySelector(`[data-ipsec-conn-id="${id}"]`)
    if (el && typeof el.scrollIntoView === 'function') {
      el.scrollIntoView({ behavior: 'smooth', block: 'center' })
    }
  }))
  // Clear the ring after a few seconds so it doesn't linger on every refresh.
  setTimeout(() => { highlightedConnId.value = null }, 4000)
}

// Lifecycle
let refreshInterval
onMounted(() => {
  fetchConnections().then(applyHighlightFromQuery)
  fetchInterfaces()
  refreshInterval = setInterval(fetchConnections, 30000)
})

// Re-apply highlight when the query changes via in-app navigation (e.g.
// switching from a different unified view click without a full reload).
watch(() => route.query.highlight, () => {
  applyHighlightFromQuery()
})

onUnmounted(() => {
  if (refreshInterval) clearInterval(refreshInterval)
})
</script>

<style>
/* Profile-download platform rows. Lives under .set-scope so the kit tokens
   resolve on the teleported DialogPanel. Not scoped because HeadlessUI
   teleports the panel to <body>, away from this component's DOM subtree. */
.set-scope .dl-row {
  padding: 14px 16px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--surface-2);
  transition: .15s;
}
.set-scope .dl-row:hover { border-color: var(--line-2); background: var(--surface-3); }
</style>

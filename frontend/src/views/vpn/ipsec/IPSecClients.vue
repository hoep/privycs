<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <UsersIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  IPSec Clients
                </h1>
                <p class="text-sm text-text-secondary">
                  Manage IPSec client connections and security associations
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <div class="flex items-center space-x-2 text-sm text-text-secondary">
              <div class="w-2 h-2 bg-success-500 rounded-full animate-pulse"></div>
              <span>Live</span>
            </div>
            <!-- Add Client Dropdown -->
            <Menu as="div" class="relative inline-block text-left">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700">
                <PlusIcon class="-ml-0.5 h-5 w-5" />
                Add Client
                <ChevronDownIcon class="-mr-1 h-4 w-4" />
              </MenuButton>
              <transition
                enter-active-class="transition ease-out duration-100"
                enter-from-class="transform opacity-0 scale-95"
                enter-to-class="transform opacity-100 scale-100"
                leave-active-class="transition ease-in duration-75"
                leave-from-class="transform opacity-100 scale-100"
                leave-to-class="transform opacity-0 scale-95"
              >
                <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-surface shadow-lg ring-1 ring-border focus:outline-none">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="openAddSimpleModal"
                        :class="[active ? 'bg-surface-tertiary' : '', 'w-full flex items-center px-4 py-2 text-sm text-text']"
                      >
                        <PlusIcon class="mr-3 h-5 w-5 text-text-secondary" />
                        Add Manually
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="openAddFromTemplateModal"
                        :class="[active ? 'bg-surface-tertiary' : '', 'w-full flex items-center px-4 py-2 text-sm text-text']"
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

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Tab Navigation -->
      <div class="border-b border-border mb-6">
        <nav class="-mb-px flex space-x-8" aria-label="Tabs">
          <button
            @click="activeTab = 'clients'"
            :class="[
              activeTab === 'clients'
                ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                : 'border-transparent text-text-secondary hover:border-border hover:text-text',
              'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium transition-colors'
            ]"
          >
            IPSec Clients
            <span class="ml-2 rounded-full bg-surface-tertiary px-2 py-0.5 text-xs font-medium text-text-secondary">{{ clientConnections.length }}</span>
          </button>
          <button
            @click="activeTab = 'exitpoints'"
            :class="[
              activeTab === 'exitpoints'
                ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                : 'border-transparent text-text-secondary hover:border-border hover:text-text',
              'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium transition-colors'
            ]"
          >
            VPN Exit Points
            <span class="ml-2 rounded-full bg-primary-100 dark:bg-primary-900/30 px-2 py-0.5 text-xs font-medium text-primary-600 dark:text-primary-400">{{ exitPointConnections.length }}</span>
          </button>
          <button
            @click="activeTab = 'geo'"
            :class="[
              activeTab === 'geo'
                ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                : 'border-transparent text-text-secondary hover:border-border hover:text-text',
              'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium transition-colors'
            ]"
          >
            Geo
          </button>
          <button
            @click="activeTab = 'templates'"
            :class="[
              activeTab === 'templates'
                ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                : 'border-transparent text-text-secondary hover:border-border hover:text-text',
              'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium transition-colors'
            ]"
          >
            Templates
          </button>
        </nav>
      </div>

      <!-- ==================== CLIENTS TAB ==================== -->
      <div v-show="activeTab === 'clients'">
        <!-- Stats Cards -->
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
          <!-- Total Clients -->
          <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Clients</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ clientStats.total }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <UsersIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">All configured clients</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>

          <!-- Connected -->
          <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Connected Clients</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ clientStats.connected }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <CheckCircleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Active connections</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>

          <!-- Disconnected -->
          <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Disconnected Clients</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ clientStats.disconnected }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <XCircleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Offline clients</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>

          <!-- Active Interfaces -->
          <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active Interfaces</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ clientStats.activeInterfaces }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <GlobeAltIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Running interfaces</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>
        </div>

        <!-- View Toggle and Filter Bar -->
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-8">
          <div class="flex items-center space-x-2 flex-wrap gap-2">
            <!-- View Toggle -->
            <nav class="flex space-x-1" aria-label="View toggle">
              <AppTooltip text="Table View">
              <button
                @click="viewMode = 'table'"
                :class="[
                  viewMode === 'table'
                    ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                    : 'text-text-secondary hover:text-text',
                  'rounded-md px-3 py-2 text-sm font-medium'
                ]"
               
              >
                <TableCellsIcon class="h-5 w-5" />
              </button>
              </AppTooltip>
              <AppTooltip text="Card View">
              <button
                @click="viewMode = 'cards'"
                :class="[
                  viewMode === 'cards'
                    ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                    : 'text-text-secondary hover:text-text',
                  'rounded-md px-3 py-2 text-sm font-medium'
                ]"
               
              >
                <Squares2X2Icon class="h-5 w-5" />
              </button>
              </AppTooltip>
            </nav>

            <!-- Interface Filter -->
            <Menu as="div" class="relative inline-block">
              <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-background px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-secondary">
                {{ filters.interface !== 'all' ? filters.interface : 'All Interfaces' }}
                <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-border rounded-md bg-surface border border-border">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.interface = 'all'" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <GlobeAltIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        All Interfaces
                      </button>
                    </MenuItem>
                    <MenuItem v-for="iface in availableInterfaces" :key="iface" v-slot="{ active }">
                      <button @click="filters.interface = iface" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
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
              <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-background px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-secondary">
                {{ filters.status !== 'all' ? filters.status.charAt(0).toUpperCase() + filters.status.slice(1) : 'All Status' }}
                <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-border rounded-md bg-surface border border-border">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.status = 'all'" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <CheckCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        All Status
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.status = 'connected'" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <CheckCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        Connected
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.status = 'disconnected'" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <XCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        Disconnected
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
          </div>
          <!-- Search -->
          <div class="relative">
            <MagnifyingGlassIcon class="pointer-events-none absolute left-3 top-1/2 h-5 w-5 -translate-y-1/2 text-text-tertiary" />
            <input
              type="text"
              v-model="filters.search"
              placeholder="Search clients..."
              class="block w-64 rounded-lg border-0 py-2 pl-10 pr-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-background"
            />
          </div>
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
        <div v-else-if="viewMode === 'table'" class="card">
          <div class="p-6 border-b border-border">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-lg font-semibold text-text">IPSec Clients</h3>
                <p class="mt-1 text-sm text-text-secondary">{{ sortedClientConnections.length }} client(s) total</p>
              </div>
              <div class="flex items-center space-x-4">
                <!-- Pagination -->
                <div v-if="totalPages > 1" class="flex items-center space-x-2">
                  <button
                    @click="currentPage = Math.max(1, currentPage - 1)"
                    :disabled="currentPage === 1"
                    class="px-2 py-1 text-sm text-text-secondary hover:text-text disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    <ChevronLeftIcon class="h-5 w-5" />
                  </button>
                  <span class="text-sm text-text-secondary">
                    Page {{ currentPage }} of {{ totalPages }}
                  </span>
                  <button
                    @click="currentPage = Math.min(totalPages, currentPage + 1)"
                    :disabled="currentPage === totalPages"
                    class="px-2 py-1 text-sm text-text-secondary hover:text-text disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    <ChevronRightIcon class="h-5 w-5" />
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- Bulk Action Bar -->
          <div v-if="selectedClients.length > 0" class="mb-3 p-3 bg-primary-50 dark:bg-primary-900/20 border border-primary-200 dark:border-primary-800 rounded-lg flex items-center justify-between">
            <span class="text-sm font-medium text-primary-700 dark:text-primary-300">
              {{ selectedClients.length }} client{{ selectedClients.length !== 1 ? 's' : '' }} selected
            </span>
            <div class="flex items-center space-x-2">
              <button @click="bulkDeleteClients" :disabled="bulkDeleting" class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-white bg-error-600 hover:bg-error-700 rounded-md disabled:opacity-50">
                {{ bulkDeleting ? 'Deleting...' : 'Delete Selected' }}
              </button>
              <button @click="selectedClients = []" class="px-3 py-1.5 text-sm text-text-secondary hover:text-text">Clear</button>
            </div>
          </div>

          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-border">
              <thead class="bg-surface-secondary">
                <tr>
                  <th class="px-3 py-3 text-center w-10">
                    <input type="checkbox" :checked="allClientsSelected" @change="toggleSelectAllClients" class="absolute left-4 top-1/2 -mt-2 h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-600 dark:border-border dark:bg-surface dark:ring-offset-surface" />
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortByColumn('connection_name')" class="group inline-flex">
                      Client Name
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                        <ChevronDownIcon v-if="sortColumn === 'connection_name' && sortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortColumn === 'connection_name' && sortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortByColumn('interface_name')" class="group inline-flex">
                      Interface
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                        <ChevronDownIcon v-if="sortColumn === 'interface_name' && sortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortColumn === 'interface_name' && sortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    IP Address
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    Endpoint
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortByColumn('is_connected')" class="group inline-flex">
                      Status
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                        <ChevronDownIcon v-if="sortColumn === 'is_connected' && sortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortColumn === 'is_connected' && sortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">
                    Actions
                  </th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr v-for="conn in paginatedClients" :key="conn.id" class="hover:bg-surface-hover transition-colors" :class="isClientSelected(conn) ? 'bg-primary-50 dark:bg-primary-900/20' : ''">
                  <td class="px-3 py-3 text-center w-10">
                    <input type="checkbox" :checked="isClientSelected(conn)" @change="toggleClientSelection(conn)" class="absolute left-4 top-1/2 -mt-2 h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-600 dark:border-border dark:bg-surface dark:ring-offset-surface" />
                  </td>
                  <!-- Client Name with Avatar -->
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex items-center space-x-3">
                      <PeerAvatar :peer-type="conn.device_type || 'mobile'" size="md" />
                      <div>
                        <div class="text-sm font-medium text-text">{{ conn.connection_name }}</div>
                        <div class="text-xs text-text-secondary font-mono">
                          {{ conn.remote_id || conn.user_id || 'IPSec' }}
                        </div>
                      </div>
                    </div>
                  </td>
                  <!-- Interface -->
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm text-text">{{ conn.interface_name }}</div>
                  </td>
                  <!-- IP Address (Virtual IP from backend) -->
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span class="text-sm text-text-secondary font-mono">{{ conn.virtual_ip || '-' }}</span>
                  </td>
                  <!-- Endpoint with Country Flag -->
                  <td class="px-6 py-4 whitespace-nowrap">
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
                      <span class="text-sm text-text-secondary font-mono" :title="conn.remote_address">{{ formatEndpoint(conn.remote_address) }}</span>
                    </div>
                    <span v-else class="text-sm text-text-tertiary">-</span>
                  </td>
                  <!-- Connection Status -->
                  <td class="px-6 py-4 whitespace-nowrap">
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
                  <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                    <div class="flex items-center justify-end space-x-2">
                      <!-- Download Profile -->
                      <AppTooltip text="Download profile">
                      <button
                        @click="openProfileDownload(conn)"
                        class="inline-flex items-center text-info-600 hover:text-info-900 dark:text-info-400 dark:hover:text-info-300 transition-colors"
                       
                      >
                        <ArrowDownTrayIcon class="h-4 w-4" />
                      </button>
                      </AppTooltip>
                      <!-- VPN Exit Routing (overlay_clients only) -->
                      <button
                        v-if="isOverlayClient(conn)"
                        @click="openRoutingConfig(conn)"
                        class="inline-flex items-center text-secondary-600 hover:text-secondary-900 dark:text-secondary-400 dark:hover:text-secondary-300 transition-colors"
                        title="Configure VPN Exit Routing"
                      >
                        <GlobeAltIcon class="h-4 w-4" />
                      </button>
                      <!-- Terminate Connection -->
                      <AppTooltip text="Terminate connection">
                      <button
                        @click="terminateConnection(conn)"
                        class="inline-flex items-center text-error-600 hover:text-error-900 dark:text-error-400 dark:hover:text-error-300 transition-colors"
                       
                      >
                        <TrashIcon class="h-4 w-4" />
                      </button>
                      </AppTooltip>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Bottom Pagination Info -->
          <div v-if="sortedClientConnections.length > 0" class="px-6 py-4 border-t border-border">
            <div class="flex items-center justify-between">
              <span class="text-sm text-text-secondary">
                Showing {{ ((currentPage - 1) * itemsPerPage) + 1 }} to {{ Math.min(currentPage * itemsPerPage, sortedClientConnections.length) }} of {{ sortedClientConnections.length }} client(s)
              </span>
            </div>
          </div>
        </div>

        <!-- Card View -->
        <div v-else class="pb-12">
          <ul role="list" class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
            <li
              v-for="conn in filteredClientConnections"
              :key="conn.id"
              class="col-span-1 flex flex-col divide-y divide-border/20 card text-center hover:shadow-md transition-all"
            >
              <div class="flex flex-1 flex-col p-6">
                <div class="mx-auto flex-shrink-0">
                  <PeerAvatar :peer-type="conn.device_type || 'mobile'" size="xl" />
                </div>
                <h3 class="mt-4 text-sm font-medium text-text">{{ conn.connection_name }}</h3>
                <span class="mt-1 inline-flex items-center rounded-md bg-surface-secondary px-2 py-1 text-xs font-medium text-text-secondary ring-1 ring-inset ring-border mx-auto">
                  {{ conn.interface_name }}
                </span>
                <div class="mt-4 space-y-1 text-sm">
                  <div class="flex items-center justify-center gap-2">
                    <span class="text-xs text-text-secondary">IP:</span>
                    <code class="text-xs font-mono text-text">{{ conn.virtual_ip || '-' }}</code>
                  </div>
                  <div v-if="conn.remote_address" class="flex items-center justify-center gap-2">
                    <FlagIcon
                      v-if="getGeoData(conn.remote_address)"
                      :country-code="getGeoData(conn.remote_address)?.country_code || 'XX'"
                      :show-tooltip="false"
                      size="sm"
                    />
                    <span class="text-xs text-text-secondary">Endpoint:</span>
                    <code class="text-xs font-mono text-text">{{ formatEndpoint(conn.remote_address) }}</code>
                  </div>
                </div>
                <div class="mt-3 grid grid-cols-2 gap-2 text-sm">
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
                <div class="mt-3 flex items-center justify-center gap-1.5">
                  <span :class="getStatusBadge(conn.is_connected)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">
                    {{ conn.is_connected ? 'Connected' : 'Disconnected' }}
                  </span>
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
              <div>
                <div class="-mt-px flex divide-x divide-border/20">
                  <div class="flex w-0 flex-1">
                    <router-link
                      :to="`/vpn/unified/connections/ipsec/${conn.id}`"
                      class="relative -mr-px inline-flex w-0 flex-1 items-center justify-center gap-x-1 rounded-bl-lg border border-transparent py-3 text-sm font-semibold text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20"
                    >
                      <EyeIcon class="h-4 w-4" />
                      Details
                    </router-link>
                  </div>
                  <div class="-ml-px flex w-0 flex-1">
                    <button
                      @click="openProfileDownload(conn)"
                      class="relative inline-flex w-0 flex-1 items-center justify-center gap-x-1 border border-transparent py-3 text-sm font-semibold text-info-600 dark:text-info-400 hover:bg-info-50 dark:hover:bg-info-900/20"
                    >
                      <ArrowDownTrayIcon class="h-4 w-4" />
                      Download
                    </button>
                  </div>
                  <div class="-ml-px flex w-0 flex-1">
                    <button
                      @click="terminateConnection(conn)"
                      class="relative inline-flex w-0 flex-1 items-center justify-center gap-x-1 rounded-br-lg border border-transparent py-3 text-sm font-semibold text-error-600 dark:text-error-400 hover:bg-error-50 dark:hover:bg-error-900/20"
                    >
                      <XMarkIcon class="h-4 w-4" />
                      Terminate
                    </button>
                  </div>
                </div>
              </div>
            </li>
          </ul>
        </div>
      </div>

      <!-- ==================== EXIT POINTS TAB ==================== -->
      <div v-show="activeTab === 'exitpoints'">
        <!-- Stats Cards for Exit Points -->
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
          <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Exits</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ exitStats.total }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <GlobeAltIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">All exit point tunnels</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>
          <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Online</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ exitStats.online }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <CheckCircleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Active exit points</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>
          <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Data Received</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ formatBytes(exitStats.bytesIn) }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <ArrowDownTrayIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Inbound traffic</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>
          <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Data Sent</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ formatBytes(exitStats.bytesOut) }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <ArrowUpTrayIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Outbound traffic</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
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
        <div v-else class="bg-surface rounded-xl shadow-sm border border-border pb-12">
          <div class="p-6 border-b border-border">
            <h3 class="text-lg font-semibold text-text">VPN Exit Points</h3>
            <p class="mt-1 text-sm text-text-secondary">{{ exitPointConnections.length }} exit point(s)</p>
          </div>
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-border">
              <thead class="bg-surface-secondary">
                <tr>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Exit Point</th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Interface</th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Remote</th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Data</th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">State</th>
                  <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr
                  v-for="conn in exitPointConnections"
                  :key="conn.id"
                  :data-ipsec-conn-id="conn.id"
                  class="hover:bg-surface-hover transition-colors"
                  :class="highlightedConnId === conn.id ? 'ring-2 ring-inset ring-primary-500 bg-primary-50/40 dark:bg-primary-900/20' : ''"
                >
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex items-center space-x-3">
                      <PeerAvatar peer-type="vpn_exit" size="md" />
                      <div>
                        <p class="text-sm font-medium text-text">{{ conn.connection_name }}</p>
                      </div>
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-text">{{ conn.interface_name }}</td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary font-mono">{{ formatEndpoint(conn.remote_address) }}</td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-xs">
                      <p class="text-primary-600 dark:text-primary-400">RX: {{ formatBytes(conn.bytes_in) }}</p>
                      <p class="text-secondary-600 dark:text-secondary-400">TX: {{ formatBytes(conn.bytes_out) }}</p>
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span :class="getStatusBadge(conn.is_connected)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">
                      {{ conn.is_connected ? 'Connected' : 'Disconnected' }}
                    </span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-right">
                    <div class="flex items-center justify-end gap-0.5">
                      <router-link :to="`/vpn/unified/connections/ipsec/${conn.id}`" class="p-1 rounded-md text-primary-600 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20 transition-colors" title="Details">
                        <EyeIcon class="h-5 w-5" />
                      </router-link>
                      <AppTooltip text="Terminate">
                      <button @click="terminateConnection(conn)" class="p-1 rounded-md text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20 transition-colors">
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
              <DialogPanel class="modal relative transform overflow-hidden px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <!-- Header -->
                <div class="flex items-start justify-between mb-5">
                  <div class="flex items-center space-x-3">
                    <div class="flex-shrink-0">
                      <div class="w-10 h-10 rounded-lg bg-info-600 flex items-center justify-center">
                        <ArrowDownTrayIcon class="h-6 w-6 text-white" />
                      </div>
                    </div>
                    <div>
                      <DialogTitle class="text-lg font-semibold text-text">
                        Download VPN Profile
                      </DialogTitle>
                      <p class="text-sm text-text-secondary mt-0.5">
                        {{ profileConnection?.connection_name }}
                      </p>
                    </div>
                  </div>
                  <button
                    @click="closeProfileModal"
                    class="rounded-md text-text-tertiary hover:text-text-secondary focus:outline-none"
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
                    class="w-full flex items-center justify-between p-4 rounded-lg border border-border hover:bg-surface-secondary transition-colors disabled:opacity-50"
                  >
                    <div class="flex items-center space-x-3">
                      <div class="w-10 h-10 rounded-lg bg-surface-tertiary dark:bg-surface-tertiary flex items-center justify-center">
                        <svg class="w-6 h-6 text-text dark:text-text-tertiary" viewBox="0 0 24 24" fill="currentColor"><path d="M18.71 19.5c-.83 1.24-1.71 2.45-3.05 2.47-1.34.03-1.77-.79-3.29-.79-1.53 0-2 .77-3.27.82-1.31.05-2.3-1.32-3.14-2.53C4.25 17 2.94 12.45 4.7 9.39c.87-1.52 2.43-2.48 4.12-2.51 1.28-.02 2.5.87 3.29.87.78 0 2.26-1.07 3.8-.91.65.03 2.47.26 3.64 1.98-.09.06-2.17 1.28-2.15 3.81.03 3.02 2.65 4.03 2.68 4.04-.03.07-.42 1.44-1.38 2.83M13 3.5c.73-.83 1.94-1.46 2.94-1.5.13 1.17-.34 2.35-1.04 3.19-.69.85-1.83 1.51-2.95 1.42-.15-1.15.41-2.35 1.05-3.11z"/></svg>
                      </div>
                      <div class="text-left">
                        <p class="text-sm font-medium text-text">iPhone / iPad / macOS</p>
                        <p class="text-xs text-text-secondary">.mobileconfig profile</p>
                      </div>
                    </div>
                    <div v-if="profileDownloading === 'ios'" class="animate-spin rounded-full h-5 w-5 border-b-2 border-primary-600"></div>
                    <ArrowDownTrayIcon v-else class="h-5 w-5 text-text-tertiary" />
                  </button>

                  <!-- Android -->
                  <button
                    @click="downloadProfile('android')"
                    :disabled="profileDownloading"
                    class="w-full flex items-center justify-between p-4 rounded-lg border border-border hover:bg-surface-secondary transition-colors disabled:opacity-50"
                  >
                    <div class="flex items-center space-x-3">
                      <div class="w-10 h-10 rounded-lg bg-success-100 dark:bg-success-900/30 flex items-center justify-center">
                        <svg class="w-6 h-6 text-success-600 dark:text-success-400" viewBox="0 0 24 24" fill="currentColor"><path d="M17.523 15.341a.947.947 0 0 0 0-1.887.947.947 0 0 0 0 1.887zm-11.046 0a.947.947 0 0 0 0-1.887.947.947 0 0 0 0 1.887zm11.405-6.02l1.997-3.46a.416.416 0 0 0-.152-.567.416.416 0 0 0-.568.152l-2.024 3.505A12.24 12.24 0 0 0 12 7.739c-1.836 0-3.573.415-5.135 1.152L4.84 5.446a.416.416 0 0 0-.567-.152.416.416 0 0 0-.152.567l1.997 3.46C2.688 11.186.343 14.688 0 18.84h24c-.344-4.152-2.689-7.654-6.118-9.519z"/></svg>
                      </div>
                      <div class="text-left">
                        <p class="text-sm font-medium text-text">Android</p>
                        <p class="text-xs text-text-secondary">.sswan strongSwan profile</p>
                      </div>
                    </div>
                    <div v-if="profileDownloading === 'android'" class="animate-spin rounded-full h-5 w-5 border-b-2 border-primary-600"></div>
                    <ArrowDownTrayIcon v-else class="h-5 w-5 text-text-tertiary" />
                  </button>

                  <!-- Windows -->
                  <button
                    @click="downloadProfile('windows')"
                    :disabled="profileDownloading"
                    class="w-full flex items-center justify-between p-4 rounded-lg border border-border hover:bg-surface-secondary transition-colors disabled:opacity-50"
                  >
                    <div class="flex items-center space-x-3">
                      <div class="w-10 h-10 rounded-lg bg-info-100 dark:bg-info-900/30 flex items-center justify-center">
                        <svg class="w-6 h-6 text-info-600 dark:text-info-400" viewBox="0 0 24 24" fill="currentColor"><path d="M0 3.449L9.75 2.1v9.451H0m10.949-9.602L24 0v11.4H10.949M0 12.6h9.75v9.451L0 20.699M10.949 12.6H24V24l-12.9-1.801"/></svg>
                      </div>
                      <div class="text-left">
                        <p class="text-sm font-medium text-text">Windows</p>
                        <p class="text-xs text-text-secondary">.cmd auto-setup (double-click to install)</p>
                      </div>
                    </div>
                    <div v-if="profileDownloading === 'windows'" class="animate-spin rounded-full h-5 w-5 border-b-2 border-primary-600"></div>
                    <ArrowDownTrayIcon v-else class="h-5 w-5 text-text-tertiary" />
                  </button>

                  <!-- Linux -->
                  <button
                    @click="downloadProfile('linux')"
                    :disabled="profileDownloading"
                    class="w-full flex items-center justify-between p-4 rounded-lg border border-border hover:bg-surface-secondary transition-colors disabled:opacity-50"
                  >
                    <div class="flex items-center space-x-3">
                      <div class="w-10 h-10 rounded-lg bg-warning-100 dark:bg-warning-900/30 flex items-center justify-center">
                        <svg class="w-6 h-6 text-warning-700 dark:text-warning-400" viewBox="0 0 24 24" fill="currentColor"><path d="M12.504 0c-.155 0-.315.008-.48.021-4.226.333-3.105 4.807-3.17 6.298-.076 1.092-.3 1.953-1.05 3.02-.885 1.051-2.127 2.75-2.716 4.521-.278.832-.41 1.684-.287 2.489a.424.424 0 0 0-.11.135c-.26.268-.45.6-.663.839-.199.199-.485.267-.797.4-.313.136-.658.269-.864.68-.09.189-.136.394-.132.602 0 .199.027.4.055.536.058.399.116.728.04.97-.249.68-.28 1.145-.106 1.484.174.334.535.47.94.601.81.2 1.91.135 2.774.6.926.466 1.866.67 2.616.47.526-.116.97-.464 1.208-.946.587-.003 1.23-.269 2.26-.334.699-.058 1.574.267 2.577.2.025.134.063.198.114.333l.003.003c.391.778 1.113 1.368 1.884 1.43.868.074 1.741-.07 2.51-.603.24-.16.45-.378.663-.544.213-.163.45-.343.762-.534.311-.2.677-.396.9-.665.24-.287.367-.648.268-1.07-.06-.258-.202-.529-.396-.734.098-.663.166-1.347-.003-1.964-.092-.33-.263-.6-.466-.798a.654.654 0 0 0-.074-.077c.396-.59.573-1.164.588-1.734.024-.6-.189-1.2-.57-1.8-.396-.6-.93-1.2-1.528-1.8-.546-.546-.97-1.146-1.238-1.8-.27-.66-.37-1.37-.37-2.1 0-2.25.37-5.1-2.26-6.45A4.322 4.322 0 0 0 12.504 0zm-.253 1.066a3.24 3.24 0 0 1 1.447.396c2.062 1.062 1.758 3.564 1.758 5.738 0 .837.116 1.655.451 2.437.33.78.831 1.455 1.433 2.055.578.578 1.082 1.137 1.437 1.69.359.555.53 1.062.51 1.524-.012.33-.1.66-.34.98-.002-.336-.128-.676-.372-.953-.382-.437-.93-.67-1.532-.839-.598-.165-1.247-.25-1.832-.53a3.99 3.99 0 0 1-1.07-.768c-.12.06-.236.134-.36.194-.497.236-.97.335-1.45.422-.48.088-.96.16-1.431.315a4.84 4.84 0 0 0-1.266.672c-.267-.11-.518-.244-.754-.4-.473-.314-.86-.715-1.162-1.183.223-.066.476-.114.71-.243.463-.252.726-.685.83-1.255.104-.574.037-1.277-.17-2.097-.429-1.702-1.587-3.316-2.426-4.308-.674-.797-.893-1.602-.867-2.543.027-.94.328-2 .837-2.893a5.93 5.93 0 0 1 1.72-1.947A3.67 3.67 0 0 1 12.25 1.066z"/></svg>
                      </div>
                      <div class="text-left">
                        <p class="text-sm font-medium text-text">Linux</p>
                        <p class="text-xs text-text-secondary">.sh auto-setup script (strongSwan/swanctl)</p>
                      </div>
                    </div>
                    <div v-if="profileDownloading === 'linux'" class="animate-spin rounded-full h-5 w-5 border-b-2 border-primary-600"></div>
                    <ArrowDownTrayIcon v-else class="h-5 w-5 text-text-tertiary" />
                  </button>

                  <!-- PKCS#12 Certificate Bundle -->
                  <button
                    @click="downloadProfile('pkcs12')"
                    :disabled="profileDownloading"
                    class="w-full flex items-center justify-between p-4 rounded-lg border border-border hover:bg-surface-secondary transition-colors disabled:opacity-50"
                  >
                    <div class="flex items-center space-x-3">
                      <div class="w-10 h-10 rounded-lg bg-proto-ipsec-100 dark:bg-proto-ipsec-900/30 flex items-center justify-center">
                        <svg class="w-6 h-6 text-proto-ipsec-600 dark:text-proto-ipsec-400" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="11" width="18" height="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>
                      </div>
                      <div class="text-left">
                        <p class="text-sm font-medium text-text">PKCS#12 Certificate</p>
                        <p class="text-xs text-text-secondary">.p12 bundle (manual setup)</p>
                      </div>
                    </div>
                    <div v-if="profileDownloading === 'pkcs12'" class="animate-spin rounded-full h-5 w-5 border-b-2 border-primary-600"></div>
                    <ArrowDownTrayIcon v-else class="h-5 w-5 text-text-tertiary" />
                  </button>
                </div>

                <!-- Footer -->
                <div class="mt-5 flex justify-end">
                  <button
                    @click="closeProfileModal"
                    class="px-4 py-2 text-sm font-medium text-text-secondary hover:text-text border border-border rounded-md hover:bg-surface-secondary transition-colors"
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

// Client stats
const clientStats = computed(() => {
  const conns = clientConnections.value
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

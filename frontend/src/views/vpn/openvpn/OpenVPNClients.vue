<template>
  <div class="min-h-screen">
    <!-- Header -->
    <div class="pt-2">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <router-link
              to="/vpn"
              class="p-2 hover:bg-surface-hover rounded-lg transition-colors"
            >
              <ArrowLeftIcon class="h-5 w-5 text-text-secondary" />
            </router-link>
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <UsersIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <span class="ekg">// OPENVPN CLIENTS</span>
              <h1 class="text-2xl font-semibold text-text">
                  OpenVPN Clients
                </h1>
                <p class="text-sm text-text-secondary">
                  Manage OpenVPN client certificates and connections
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <!-- Mass Delete Indicator -->
            <MassDeleteIndicator />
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
                        @click="openCreateModal"
                        :class="[active ? 'bg-surface-tertiary' : '', 'w-full flex items-center px-4 py-2 text-sm text-text']"
                      >
                        <PlusIcon class="mr-3 h-5 w-5 text-text-secondary" />
                        Add Manually
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="openCreateFromTemplate"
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
            Standard Clients
            <span :class="[
              activeTab === 'clients'
                ? 'bg-primary-100 text-primary-600 dark:bg-primary-900/50 dark:text-primary-400'
                : 'bg-surface-tertiary text-text',
              'ml-3 rounded-full py-0.5 px-2.5 text-xs font-medium'
            ]">
              {{ stats.total }}
            </span>
          </button>
          <button
            @click="activeTab = 'exit-points'"
            :class="[
              activeTab === 'exit-points'
                ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                : 'border-transparent text-text-secondary hover:border-border hover:text-text',
              'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium transition-colors'
            ]"
          >
            VPN Exit Points
            <span :class="[
              activeTab === 'exit-points'
                ? 'bg-primary-100 text-primary-600 dark:bg-primary-900/50 dark:text-primary-400'
                : 'bg-surface-tertiary text-text',
              'ml-3 rounded-full py-0.5 px-2.5 text-xs font-medium'
            ]">
              {{ exitPointStats.total }}
            </span>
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
            <span v-if="allClientTemplates.length > 0" class="ml-2 rounded-full bg-primary-100 dark:bg-primary-900/30 px-2 py-0.5 text-xs font-medium text-primary-600 dark:text-primary-400">{{ allClientTemplates.length }}</span>
          </button>
        </nav>
      </div>

      <!-- Standard Clients Tab Content -->
      <div v-if="activeTab === 'clients'">
        <!-- Stats Cards -->
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <!-- Total Clients -->
        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Clients</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.total }}</p>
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

        <!-- Connected Clients -->
        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Connected Clients</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.connected }}</p>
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

        <!-- Disconnected Clients -->
        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Disconnected Clients</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.disconnected }}</p>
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
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ activeInterfaceCount }}</p>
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
      <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-6">
        <div class="flex items-center space-x-2 flex-wrap gap-2">
          <!-- View Toggle -->
          <nav class="flex space-x-1" aria-label="View toggle">
            <AppTooltip text="Table View">
            <button
              @click="clientsView = 'table'"
              :class="[
                clientsView === 'table'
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
              @click="clientsView = 'cards'"
              :class="[
                clientsView === 'cards'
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
              {{ clientInterfaceFilter !== 'all' ? getInterfaceName(clientInterfaceFilter) : 'All Interfaces' }}
              <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-border rounded-md bg-surface border border-border">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="clientInterfaceFilter = 'all'" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <GlobeAltIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      All Interfaces
                    </button>
                  </MenuItem>
                  <MenuItem v-for="iface in clientAvailableInterfaces" :key="iface.id" v-slot="{ active }">
                    <button @click="clientInterfaceFilter = iface.id" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <GlobeAltIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      {{ iface.name }}
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>

          <!-- Status Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-background px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-secondary">
              {{ clientStatusFilter !== 'all' ? clientStatusFilter.charAt(0).toUpperCase() + clientStatusFilter.slice(1) : 'All Status' }}
              <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-border rounded-md bg-surface border border-border">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="clientStatusFilter = 'all'" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <CheckCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      All Status
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="clientStatusFilter = 'connected'" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <CheckCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      Connected
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="clientStatusFilter = 'disconnected'" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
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
            v-model="clientSearchFilter"
            type="text"
            placeholder="Search clients..."
            class="block w-64 rounded-lg border-0 py-2 pl-10 pr-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-background"
          />
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="card p-12 text-center">
        <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
        <p class="mt-4 text-sm text-text-secondary">Loading clients...</p>
      </div>

      <!-- Empty State -->
      <div v-else-if="clients.length === 0" class="card p-12 text-center">
        <UsersIcon class="mx-auto h-12 w-12 text-text-secondary" />
        <h3 class="mt-2 text-sm font-medium text-text">No clients</h3>
        <p class="mt-1 text-sm text-text-secondary">OpenVPN clients will appear here once added to an interface.</p>
        <button
          @click="openCreateModal"
          class="mt-4 inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700"
        >
          <PlusIcon class="-ml-0.5 h-5 w-5" />
          Add Client
        </button>
      </div>

      <!-- Table View -->
      <div v-else-if="clientsView === 'table'" class="card">
        <div class="p-6 border-b border-border">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-text">OpenVPN Clients</h3>
              <p class="mt-1 text-sm text-text-secondary">{{ sortedClients.length }} client(s) total</p>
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

        <div v-if="loading" class="p-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
          <p class="mt-4 text-sm text-text-secondary">Loading clients...</p>
        </div>

        <div v-else-if="clients.length === 0" class="p-12 text-center">
          <UsersIcon class="mx-auto h-12 w-12 text-text-secondary" />
          <h3 class="mt-2 text-sm font-medium text-text">No clients</h3>
          <p class="mt-1 text-sm text-text-secondary">OpenVPN clients will appear here once added to an interface.</p>
          <button
            @click="openCreateModal"
            class="mt-4 inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700"
          >
            <PlusIcon class="-ml-0.5 h-5 w-5" />
            Add Client
          </button>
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
                <th scope="col" class="relative px-7 sm:w-12 sm:px-6">
                  <input type="checkbox" :checked="allClientsSelected" @change="toggleSelectAllClients" class="absolute left-4 top-1/2 -mt-2 h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-600 dark:border-border dark:bg-surface dark:ring-offset-surface" />
                </th>
                <th class="px-2 py-2 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('client_name')" class="group inline-flex">
                    Client Name
                    <span class="ml-1 flex-none rounded text-text-secondary group-hover:text-text">
                      <ChevronDownIcon v-if="sortColumn === 'client_name' && sortOrder === 'desc'" class="h-4 w-4" />
                      <ChevronUpIcon v-else-if="sortColumn === 'client_name' && sortOrder === 'asc'" class="h-4 w-4" />
                      <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-2 py-2 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('interface_id')" class="group inline-flex">
                    Interface
                    <span class="ml-1 flex-none rounded text-text-secondary group-hover:text-text">
                      <ChevronDownIcon v-if="sortColumn === 'interface_id' && sortOrder === 'desc'" class="h-4 w-4" />
                      <ChevronUpIcon v-else-if="sortColumn === 'interface_id' && sortOrder === 'asc'" class="h-4 w-4" />
                      <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-2 py-2 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  IP Address
                </th>
                <th class="px-2 py-2 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  Endpoint
                </th>
                <th class="px-2 py-2 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('is_connected')" class="group inline-flex">
                    Status
                    <span class="ml-1 flex-none rounded text-text-secondary group-hover:text-text">
                      <ChevronDownIcon v-if="sortColumn === 'is_connected' && sortOrder === 'desc'" class="h-4 w-4" />
                      <ChevronUpIcon v-else-if="sortColumn === 'is_connected' && sortOrder === 'asc'" class="h-4 w-4" />
                      <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-2 py-2 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  Certificate
                </th>
                <th class="px-2 py-2 text-right text-xs font-medium text-text-secondary uppercase tracking-wider w-1 whitespace-nowrap">
                  Actions
                </th>
              </tr>
            </thead>
            <tbody class="bg-surface divide-y divide-border">
              <tr v-for="client in paginatedClients" :key="client.id" class="hover:bg-surface-hover transition-colors" :class="isClientSelected(client) ? 'bg-primary-50 dark:bg-primary-900/20' : ''">
                <td class="relative px-7 sm:w-12 sm:px-6">
                  <input type="checkbox" :checked="isClientSelected(client)" @change="toggleClientSelection(client)" class="absolute left-4 top-1/2 -mt-2 h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-600 dark:border-border dark:bg-surface dark:ring-offset-surface" />
                </td>
                <!-- Client Name with Avatar -->
                <td class="px-2 py-2 whitespace-nowrap">
                  <div class="flex items-center space-x-3">
                    <PeerAvatar :peer-type="client.client_type || 'other'" size="md" />
                    <div>
                      <div class="text-sm font-medium text-text">{{ client.client_name }}</div>
                      <div class="text-xs text-text-secondary">{{ getClientTypeLabel(client.client_type) }}</div>
                    </div>
                  </div>
                </td>
                <!-- Interface -->
                <td class="px-2 py-2 whitespace-nowrap">
                  <div class="text-sm text-text">{{ getInterfaceName(client.interface_id) }}</div>
                </td>
                <!-- IP Address -->
                <td class="px-2 py-2 whitespace-nowrap">
                  <code class="text-sm font-mono text-text">{{ client.assigned_ip || client.virtual_address || '-' }}</code>
                </td>
                <!-- Endpoint with Flag -->
                <td class="px-2 py-2 whitespace-nowrap">
                  <div
                    v-if="client.real_address"
                    class="flex items-center space-x-2"
                  >
                    <span
                      v-if="geolocationAvailable && getGeoData(client.real_address)"
                      class="cursor-pointer"
                      @mouseenter="showTooltip($event, client.real_address)"
                      @mouseleave="hideTooltip"
                    >
                      <FlagIcon
                        :country-code="getGeoData(client.real_address)?.country_code"
                        :show-tooltip="false"
                        size="lg"
                      />
                    </span>
                    <code
                        class="text-sm font-mono text-text"
                        :title="client.real_address"
                      >{{ truncateEndpoint(client.real_address) }}</code>
                  </div>
                  <div v-else class="text-sm text-text-secondary">-</div>
                </td>
                <!-- Connection Status -->
                <td class="px-2 py-2 whitespace-nowrap">
                  <div class="flex items-center gap-1.5">
                    <span :class="getStatusBadge(client.is_connected)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">
                      {{ client.is_connected ? 'Connected' : 'Disconnected' }}
                    </span>
                    <span
                      v-if="client.mtu_warning"
                      :title="`MTU ${client.mtu_warning.interface_mtu} exceeds recommended ${client.mtu_warning.recommended_mtu}. Causes packet fragmentation.`"
                      class="inline-flex items-center gap-0.5 rounded-full px-2 py-0.5 text-[11px] font-medium ring-1 ring-inset cursor-help bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-400/10 dark:text-warning-400 dark:ring-warning-400/30"
                    >
                      <ExclamationTriangleIcon class="h-3 w-3" />
                      MTU
                    </span>
                  </div>
                </td>
                <!-- Certificate Status -->
                <td class="px-2 py-2 whitespace-nowrap">
                  <span v-if="client.certificate_revoked" class="inline-flex items-center rounded-full bg-error-50 dark:bg-error-900/30 px-2.5 py-0.5 text-xs font-medium text-primary-700 dark:text-primary-300 ring-1 ring-inset ring-error-600/20">
                    Revoked
                  </span>
                  <span v-else class="inline-flex items-center rounded-full bg-primary-50 dark:bg-primary-900/30 px-2.5 py-0.5 text-xs font-medium text-success-700 dark:text-success-300 ring-1 ring-inset ring-success-600/20">
                    Valid
                  </span>
                </td>
                <!-- Actions -->
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium space-x-3">
                  <!-- Regenerate Certificate Button (only if no certificate) -->
                  <button
                    v-if="!client.can_download_config && !client.certificate_revoked"
                    @click="regenerateCertificate(client)"
                    :disabled="regeneratingCert"
                    class="inline-flex items-center text-warning-600 hover:text-warning-900 dark:text-warning-400 dark:hover:text-warning-300 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                    title="Generate Certificate"
                  >
                    <KeyIcon class="h-4 w-4" />
                  </button>
                  <!-- View Config Button -->
                  <button
                    v-if="client.can_download_config"
                    @click="viewConfig(client)"
                    :disabled="client.certificate_revoked"
                    class="inline-flex items-center text-secondary-600 hover:text-secondary-900 dark:text-secondary-400 dark:hover:text-secondary-300 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                    title="View config"
                  >
                    <EyeIcon class="h-4 w-4" />
                  </button>
                  <!-- Download Config Button -->
                  <AppTooltip text="Download config">
                  <button
                    @click="downloadConfig(client)"
                    :disabled="client.certificate_revoked || !client.can_download_config"
                    class="inline-flex items-center text-info-600 hover:text-info-900 dark:text-info-400 dark:hover:text-info-300 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                   
                  >
                    <ArrowDownTrayIcon class="h-4 w-4" />
                  </button>
                  </AppTooltip>
                  <!-- VPN Exit Routing Button (only for overlay_clients interfaces) -->
                  <button
                    v-if="isOverlayClient(client)"
                    @click="openRoutingConfig(client)"
                    class="inline-flex items-center text-secondary-600 hover:text-secondary-900 dark:text-secondary-400 dark:hover:text-secondary-300 transition-colors"
                    title="Configure VPN Exit Routing"
                  >
                    <GlobeAltIcon class="h-4 w-4" />
                  </button>
                  <AppTooltip text="Edit client">
                  <button
                    @click="openEditModal(client)"
                    class="inline-flex items-center text-secondary-600 hover:text-secondary-900 dark:text-secondary-400 dark:hover:text-secondary-300 transition-colors"
                   
                  >
                    <PencilIcon class="h-4 w-4" />
                  </button>
                  </AppTooltip>
                  <AppTooltip text="Delete client">
                  <button
                    @click="openDeleteModal(client)"
                    class="inline-flex items-center text-error-600 hover:text-error-900 dark:text-error-400 dark:hover:text-error-300 transition-colors"
                   
                  >
                    <TrashIcon class="h-4 w-4" />
                  </button>
                  </AppTooltip>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Bottom Pagination Info -->
        <div v-if="sortedClients.length > 0" class="px-6 py-4 border-t border-border">
          <div class="flex items-center justify-between">
            <span class="text-sm text-text-secondary">
              Showing {{ ((currentPage - 1) * itemsPerPage) + 1 }} to {{ Math.min(currentPage * itemsPerPage, sortedClients.length) }} of {{ sortedClients.length }} client(s)
            </span>
          </div>
        </div>
      </div>

      <!-- Card View -->
      <div v-else-if="clientsView === 'cards' && clients.length > 0" class="pb-12">
        <ul role="list" class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
          <li
            v-for="client in sortedClients"
            :key="client.id"
            class="col-span-1 flex flex-col divide-y divide-border rounded-lg bg-surface text-center shadow-lg border border-border hover:shadow-xl hover:scale-[1.02] transition-all duration-300"
          >
            <div class="flex flex-1 flex-col p-6">
              <!-- Avatar -->
              <div class="mx-auto flex-shrink-0">
                <PeerAvatar :peer-type="client.client_type || 'other'" size="xl" />
              </div>

              <!-- Client Name -->
              <h3 class="mt-6 text-sm font-semibold text-text">{{ client.client_name }}</h3>

              <dl class="mt-1 flex grow flex-col justify-between">
                <!-- Client Type -->
                <dt class="sr-only">Client Type</dt>
                <dd class="text-xs text-text-secondary flex items-center justify-center space-x-1">
                  <span>{{ getClientTypeLabel(client.client_type) }}</span>
                </dd>

                <!-- Interface -->
                <dt class="sr-only">Interface</dt>
                <dd class="mt-3 text-xs text-text-secondary flex items-center justify-center space-x-1">
                  <GlobeAltIcon class="h-3 w-3" />
                  <span>{{ getInterfaceName(client.interface_id) }}</span>
                </dd>

                <!-- IP Address -->
                <dt class="sr-only">IP Address</dt>
                <dd class="mt-3 text-xs text-text-secondary font-mono">
                  {{ client.assigned_ip || client.virtual_address || 'No IP' }}
                </dd>

                <!-- Status -->
                <dd class="mt-3 flex justify-center items-center gap-2 flex-wrap">
                  <span :class="getStatusBadge(client.is_connected)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">
                    {{ client.is_connected ? 'Connected' : 'Disconnected' }}
                  </span>
                  <span v-if="client.certificate_revoked" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium bg-error-50 text-error-700 ring-1 ring-inset ring-error-600/20 dark:bg-error-400/10 dark:text-error-400 dark:ring-error-400/30">
                    Revoked
                  </span>
                  <span
                    v-if="client.mtu_warning"
                    :title="`MTU ${client.mtu_warning.interface_mtu} > recommended ${client.mtu_warning.recommended_mtu}`"
                    class="inline-flex items-center gap-0.5 rounded-full px-2 py-0.5 text-[11px] font-medium ring-1 ring-inset cursor-help bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-400/10 dark:text-warning-400 dark:ring-warning-400/30"
                  >
                    <ExclamationTriangleIcon class="h-3 w-3" />
                    MTU
                  </span>
                </dd>

                <!-- Endpoint with Flag -->
                <dd class="mt-3 text-xs text-text-secondary">
                  <div
                    v-if="client.real_address && geolocationAvailable && getGeoData(client.real_address)"
                    class="flex items-center justify-center space-x-2"
                  >
                    <span
                      class="cursor-pointer"
                      @mouseenter="showTooltip($event, client.real_address)"
                      @mouseleave="hideTooltip"
                    >
                      <FlagIcon
                        :country-code="getGeoData(client.real_address)?.country_code"
                        :show-tooltip="false"
                        size="md"
                      />
                    </span>
                    <code class="font-mono" :title="client.real_address">{{ truncateEndpoint(client.real_address) }}</code>
                  </div>
                  <div v-else-if="client.real_address" class="font-mono" :title="client.real_address">{{ truncateEndpoint(client.real_address) }}</div>
                  <div v-else class="text-text-secondary">No endpoint</div>
                </dd>
              </dl>
            </div>

            <!-- Card Actions -->
            <div>
              <div class="-mt-px flex divide-x divide-border">
                <!-- Download Config -->
                <div class="flex w-0 flex-1">
                  <AppTooltip text="Download Config">
                  <button
                    type="button"
                    @click="downloadConfig(client)"
                    :disabled="client.certificate_revoked || !client.can_download_config"
                    class="relative inline-flex w-0 flex-1 items-center justify-center rounded-bl-lg border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-info-50 dark:hover:bg-info-900/20 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                   
                  >
                    <ArrowDownTrayIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                  </AppTooltip>
                </div>

                <!-- VPN Exit Routing (only for overlay_clients interfaces) -->
                <div v-if="isOverlayClient(client)" class="-ml-px flex w-0 flex-1">
                  <AppTooltip text="VPN Exit Routing">
                  <button
                    type="button"
                    @click="openRoutingConfig(client)"
                    class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-secondary-50 dark:hover:bg-secondary-900/20 transition-colors"
                   
                  >
                    <GlobeAltIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                  </AppTooltip>
                </div>

                <!-- Edit Client -->
                <div class="-ml-px flex w-0 flex-1">
                  <AppTooltip text="Edit Client">
                  <button
                    type="button"
                    @click="openEditModal(client)"
                    class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-secondary-50 dark:hover:bg-secondary-900/20 transition-colors"
                   
                  >
                    <PencilIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                  </AppTooltip>
                </div>

                <!-- Delete Client -->
                <div class="-ml-px flex w-0 flex-1">
                  <AppTooltip text="Delete Client">
                  <button
                    type="button"
                    @click="openDeleteModal(client)"
                    :class="[
                      'relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors',
                      isOverlayClient(client) ? '' : 'rounded-br-lg'
                    ]"
                   
                  >
                    <TrashIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                  </AppTooltip>
                </div>
              </div>
            </div>
          </li>
        </ul>
      </div>

      </div>
      <!-- End Standard Clients Tab Content -->

      <!-- Exit Points Tab Content -->
      <div v-if="activeTab === 'exit-points'">
        <!-- Exit Points Stats (matching WireGuard style) -->
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
          <!-- Total Exit Points -->
          <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider flex items-center gap-2">
                    Total Exit Points
                    <span v-if="exitPointSearch" class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400">
                      Filtered
                    </span>
                  </p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">
                    {{ exitPointStats.total }}
                    <span v-if="exitPointSearch" class="text-lg text-text-tertiary">/ {{ exitPoints.length }}</span>
                  </p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <GlobeAltIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">{{ exitPointSearch ? 'Matching filter criteria' : 'OpenVPN overlay exit points' }}</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>

          <!-- Connected / Healthy (like WireGuard) -->
          <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Connected / Healthy</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">
                    {{ exitPointStats.active }}<span class="text-2xl text-text-tertiary mx-1">/</span><span class="text-3xl text-primary-600 dark:text-primary-400">{{ exitPointStats.healthy }}</span>
                  </p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <CheckCircleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Active and healthy exit points</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>

          <!-- Countries -->
          <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Countries</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ exitPointStats.countries }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <MapPinIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Geographic coverage</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>
        </div>

        <!-- View Toggle and Search for Exit Points (matching WireGuard) -->
        <div class="mt-8 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div class="flex items-center space-x-2 flex-wrap gap-2">
            <!-- View Toggle -->
            <nav class="flex space-x-1" aria-label="View toggle">
              <AppTooltip text="Table View">
              <button
                @click="exitPointsView = 'table'"
                :class="[
                  exitPointsView === 'table'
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
                @click="exitPointsView = 'cards'"
                :class="[
                  exitPointsView === 'cards'
                    ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                    : 'text-text-secondary hover:text-text',
                  'rounded-md px-3 py-2 text-sm font-medium'
                ]"
               
              >
                <Squares2X2Icon class="h-5 w-5" />
              </button>
              </AppTooltip>
              <AppTooltip text="History View">
              <button
                @click="exitPointsView = 'history'; loadExitPointHistory()"
                :class="[
                  exitPointsView === 'history'
                    ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                    : 'text-text-secondary hover:text-text',
                  'rounded-md px-3 py-2 text-sm font-medium'
                ]"
               
              >
                <ClockIcon class="h-5 w-5" />
              </button>
              </AppTooltip>
            </nav>

            <!-- Status Filter -->
            <Menu as="div" class="relative inline-block">
              <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-background px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-secondary">
                {{ exitPointStatusFilter !== 'all' ? exitPointStatusFilter.charAt(0).toUpperCase() + exitPointStatusFilter.slice(1) : 'All Status' }}
                <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-border rounded-md bg-surface border border-border">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button @click="exitPointStatusFilter = 'all'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <CheckCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        All Status
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="exitPointStatusFilter = 'active'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <CheckCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        Active
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="exitPointStatusFilter = 'inactive'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <XCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        Inactive
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>

            <!-- Refresh -->
            <button
              @click="loadExitPoints"
              :disabled="loadingExitPoints"
              class="inline-flex items-center px-3 py-2 bg-surface border border-border text-text text-sm font-medium rounded-lg hover:bg-surface-tertiary transition-colors"
            >
              <ArrowPathIcon :class="['h-4 w-4 mr-2', loadingExitPoints && 'animate-spin']" />
              Refresh
            </button>
          </div>

          <!-- Search -->
          <div class="relative">
            <MagnifyingGlassIcon class="pointer-events-none absolute left-3 top-1/2 h-5 w-5 -translate-y-1/2 text-text-tertiary" />
            <input
              v-model="exitPointSearch"
              type="text"
              placeholder="Search exit points..."
              class="block w-64 rounded-lg border-0 py-2 pl-10 pr-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-background"
            />
          </div>
        </div>

        <!-- Exit Points Loading -->
        <div v-if="loadingExitPoints" class="card p-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-warning-600 border-r-transparent"></div>
          <p class="mt-4 text-sm text-text-secondary">Loading exit points...</p>
        </div>

        <!-- Exit Points Empty State -->
        <div v-else-if="exitPoints.length === 0" class="card p-12 text-center">
          <GlobeAltIcon class="mx-auto h-12 w-12 text-text-secondary" />
          <h3 class="mt-2 text-sm font-medium text-text">No exit points configured</h3>
          <p class="mt-1 text-sm text-text-secondary">Configure overlay exit points in the Overlay Configuration settings.</p>
        </div>

        <!-- Exit Points Table View (matching WireGuard) -->
        <div v-else-if="exitPointsView === 'table'" class="mt-8 pb-12">
          <div class="card">
            <div class="p-6 border-b border-border">
              <div class="flex items-center justify-between">
                <div>
                  <h3 class="text-lg font-semibold text-text">OpenVPN Exit Points</h3>
                  <p class="mt-1 text-sm text-text-secondary">{{ sortedExitPoints.length }} exit point(s) total</p>
                </div>
              </div>
            </div>
            <div class="overflow-x-auto">
              <table class="min-w-full divide-y divide-border">
                <thead class="bg-surface-secondary">
                  <tr>
                    <!-- Checkbox Column for Multi-Select -->
                    <th scope="col" class="relative px-7 sm:w-12 sm:px-6">
                      <input
                        type="checkbox"
                        class="absolute left-4 top-1/2 -mt-2 h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-600 dark:border-border dark:bg-surface dark:ring-offset-surface"
                        :checked="selectedExitPoints.length === sortedExitPoints.length && sortedExitPoints.length > 0"
                        :indeterminate="selectedExitPoints.length > 0 && selectedExitPoints.length < sortedExitPoints.length"
                        @change="selectedExitPoints.length === sortedExitPoints.length ? clearExitPointSelection() : selectAllExitPoints()"
                      />
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                      <button @click="sortExitPointsBy('exit_name')" class="group inline-flex">
                        Exit Point
                        <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                          <ChevronDownIcon v-if="exitPointSortColumn === 'exit_name' && exitPointSortOrder === 'desc'" class="h-5 w-5" />
                          <ChevronUpIcon v-else-if="exitPointSortColumn === 'exit_name' && exitPointSortOrder === 'asc'" class="h-5 w-5" />
                          <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                        </span>
                      </button>
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                      <button @click="sortExitPointsBy('interface_name')" class="group inline-flex">
                        Interface
                        <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                          <ChevronDownIcon v-if="exitPointSortColumn === 'interface_name' && exitPointSortOrder === 'desc'" class="h-5 w-5" />
                          <ChevronUpIcon v-else-if="exitPointSortColumn === 'interface_name' && exitPointSortOrder === 'asc'" class="h-5 w-5" />
                          <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                        </span>
                      </button>
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                      Endpoint
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                      <button @click="sortExitPointsBy('is_active')" class="group inline-flex">
                        Status
                        <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                          <ChevronDownIcon v-if="exitPointSortColumn === 'is_active' && exitPointSortOrder === 'desc'" class="h-5 w-5" />
                          <ChevronUpIcon v-else-if="exitPointSortColumn === 'is_active' && exitPointSortOrder === 'asc'" class="h-5 w-5" />
                          <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                        </span>
                      </button>
                    </th>
                    <th class="px-2 py-3 text-center text-xs font-medium text-text-secondary uppercase tracking-wider">
                      <button @click="sortExitPointsBy('health_status')" class="group inline-flex justify-center w-full">
                        Health
                        <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                          <ChevronDownIcon v-if="exitPointSortColumn === 'health_status' && exitPointSortOrder === 'desc'" class="h-5 w-5" />
                          <ChevronUpIcon v-else-if="exitPointSortColumn === 'health_status' && exitPointSortOrder === 'asc'" class="h-5 w-5" />
                          <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                        </span>
                      </button>
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                      <button @click="sortExitPointsBy('latency_ms')" class="group inline-flex">
                        Latency
                        <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                          <ChevronDownIcon v-if="exitPointSortColumn === 'latency_ms' && exitPointSortOrder === 'desc'" class="h-5 w-5" />
                          <ChevronUpIcon v-else-if="exitPointSortColumn === 'latency_ms' && exitPointSortOrder === 'asc'" class="h-5 w-5" />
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
                  <tr v-for="exit in paginatedExitPoints" :key="exit.id" class="hover:bg-surface-hover transition-colors">
                    <!-- Checkbox Cell for Multi-Select -->
                    <td class="relative px-7 sm:w-12 sm:px-6">
                      <input
                        type="checkbox"
                        class="absolute left-4 top-1/2 -mt-2 h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-600 dark:border-border dark:bg-surface dark:ring-offset-surface"
                        :checked="isExitPointSelected(exit)"
                        @change="toggleExitPointSelection(exit)"
                      />
                    </td>
                    <!-- Exit Point Name -->
                    <td class="px-2 py-2 whitespace-nowrap">
                      <div class="flex items-center space-x-3">
                        <div class="w-10 h-10 bg-warning-100 dark:bg-warning-900/30 rounded-full flex items-center justify-center">
                          <GlobeAltIcon class="h-5 w-5 text-warning-600 dark:text-warning-400" />
                        </div>
                        <div class="text-sm font-medium text-text">{{ exit.exit_name }}</div>
                      </div>
                    </td>
                    <!-- Interface -->
                    <td class="px-2 py-2 whitespace-nowrap">
                      <div class="text-sm text-text">{{ exit.interface_name || 'N/A' }}</div>
                    </td>
                    <!-- Endpoint (Flag + IP:port with tooltip) -->
                    <td class="px-4 py-4 whitespace-nowrap">
                      <div
                        class="flex items-center space-x-1.5 cursor-pointer rounded-md px-1.5 py-1 -mx-1.5 transition-colors hover:bg-surface-tertiary"
                        @mouseenter="showExitTooltip($event, exit)"
                        @mouseleave="hideTooltip"
                      >
                        <FlagIcon
                          v-if="exit.country_code"
                          :country-code="exit.country_code"
                          :show-tooltip="false"
                          size="md"
                        />
                        <code class="text-xs font-mono text-text">{{ exit.server_hostname || exit.server_ip }}:{{ exit.port || 1194 }}</code>
                      </div>
                    </td>
                    <!-- Status -->
                    <td class="px-2 py-2 whitespace-nowrap">
                      <div class="flex items-center gap-2">
                        <span :class="[
                          exit.is_active
                            ? 'bg-success-50 dark:bg-success-900/30 text-success-700 dark:text-success-300 ring-success-600/20'
                            : 'bg-surface-tertiary text-text-secondary ring-border',
                          'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset'
                        ]">
                          {{ exit.is_active ? 'Active' : 'Inactive' }}
                        </span>
                      </div>
                    </td>
                    <!-- Health Status -->
                    <td class="px-2 py-4 whitespace-nowrap">
                      <div class="flex items-center justify-center" :title="exit.health_status || 'unknown'">
                        <CheckCircleIcon v-if="exit.is_active && exit.health_status === 'healthy'" class="h-4 w-4 text-success-600 dark:text-success-400" />
                        <ExclamationTriangleIcon v-else-if="exit.is_active && exit.health_status === 'degraded'" class="h-4 w-4 text-warning-600 dark:text-warning-400" />
                        <XCircleIcon v-else-if="exit.is_active && (exit.health_status === 'unhealthy' || exit.health_status === 'unreachable')" class="h-4 w-4 text-error-600 dark:text-error-400" />
                        <MinusCircleIcon v-else class="h-4 w-4 text-text-tertiary" />
                      </div>
                    </td>
                    <!-- Latency -->
                    <td class="px-2 py-4 whitespace-nowrap">
                      <span v-if="exit.is_active && exit.health_status === 'healthy' && exit.latency_ms != null && exit.latency_ms > 0" :class="getLatencyClass(exit.latency_ms)" class="text-sm">
                        {{ exit.latency_ms.toFixed ? exit.latency_ms.toFixed(0) : exit.latency_ms }} ms
                      </span>
                      <span v-else class="text-sm text-text-tertiary">-</span>
                    </td>
                    <!-- Actions -->
                    <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium space-x-3">
                      <AppTooltip text="Edit Exit Point">
                      <button
                        @click="editExitPoint(exit)"
                        class="inline-flex items-center text-primary-600 hover:text-primary-900 dark:text-primary-400 dark:hover:text-primary-300 transition-colors"
                       
                      >
                        <PencilIcon class="h-4 w-4" />
                      </button>
                      </AppTooltip>
                      <AppTooltip text="Delete Exit Point">
                      <button
                        @click="deleteExitPoint(exit)"
                        class="inline-flex items-center text-error-600 hover:text-error-900 dark:text-error-400 dark:hover:text-error-300 transition-colors"
                       
                      >
                        <TrashIcon class="h-4 w-4" />
                      </button>
                      </AppTooltip>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
            <div class="px-6 py-4 border-t border-border flex items-center justify-between">
              <p class="text-sm text-text-secondary">Showing {{ exitPointShowingFrom }} to {{ exitPointShowingTo }} of {{ sortedExitPoints.length }} exit point(s)</p>
              <div v-if="exitPointTotalPages > 1" class="flex items-center space-x-2">
                <button @click="exitPointPage--" :disabled="exitPointPage <= 1" class="px-3 py-1 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed">Previous</button>
                <button @click="exitPointPage++" :disabled="exitPointPage >= exitPointTotalPages" class="px-3 py-1 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed">Next</button>
              </div>
            </div>
          </div>

          <!-- Bulk Actions Bar for Exit Points -->
          <Transition
            enter-active-class="transition ease-out duration-200"
            enter-from-class="opacity-0 translate-y-1"
            enter-to-class="opacity-100 translate-y-0"
            leave-active-class="transition ease-in duration-150"
            leave-from-class="opacity-100 translate-y-0"
            leave-to-class="opacity-0 translate-y-1"
          >
            <div
              v-if="selectedExitPoints.length > 0"
              class="fixed bottom-6 left-1/2 transform -translate-x-1/2 z-50"
            >
              <div class="card rounded-lg shadow-2xl px-6 py-4 flex items-center space-x-4 max-w-4xl">
                <!-- Selection Info -->
                <div class="flex items-center space-x-3">
                  <div class="flex items-center justify-center w-10 h-10 rounded-full bg-primary-100 dark:bg-primary-900/30">
                    <CheckCircleIcon class="w-6 h-6 text-primary-600 dark:text-primary-400" />
                  </div>
                  <div>
                    <p class="text-sm font-semibold text-text">
                      {{ selectedExitPoints.length }} exit point{{ selectedExitPoints.length !== 1 ? 's' : '' }} selected
                    </p>
                    <p class="text-xs text-text-secondary">
                      Choose an action below
                    </p>
                  </div>
                </div>

                <!-- Divider -->
                <div class="h-12 w-px bg-border"></div>

                <!-- Action Buttons -->
                <div class="flex items-center space-x-2">
                  <!-- Delete Button -->
                  <button
                    @click="confirmBulkDeleteExitPoints"
                    type="button"
                    class="inline-flex items-center gap-x-1.5 rounded-md bg-error-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-error-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-error-600 transition-colors"
                    :disabled="processingBulkDelete"
                  >
                    <TrashIcon class="h-4 w-4" />
                    Delete
                  </button>

                  <!-- Clear Selection -->
                  <button
                    @click="clearExitPointSelection"
                    type="button"
                    class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-secondary transition-colors"
                  >
                    <XMarkIcon class="h-4 w-4" />
                    Clear
                  </button>
                </div>
              </div>
            </div>
          </Transition>

          <!-- Bulk Delete Confirmation Modal -->
          <TransitionRoot as="template" :show="showBulkDeleteConfirmation">
            <Dialog as="div" class="relative z-50" @close="showBulkDeleteConfirmation = false">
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
                    <DialogPanel class="modal relative transform overflow-hidden px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                      <div class="sm:flex sm:items-start">
                        <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-error-100 dark:bg-error-900/30 sm:mx-0 sm:h-10 sm:w-10">
                          <ExclamationTriangleIcon class="h-6 w-6 text-error-600 dark:text-error-400" aria-hidden="true" />
                        </div>
                        <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left">
                          <DialogTitle as="h3" class="text-base font-semibold leading-6 text-text">
                            Delete {{ selectedExitPoints.length }} exit point{{ selectedExitPoints.length !== 1 ? 's' : '' }}
                          </DialogTitle>
                          <div class="mt-2">
                            <p class="text-sm text-text-secondary">
                              Are you sure you want to delete these {{ selectedExitPoints.length }} exit point{{ selectedExitPoints.length !== 1 ? 's' : '' }}?
                              Active exit points will be automatically deactivated before deletion. This action cannot be undone.
                            </p>
                          </div>
                        </div>
                      </div>
                      <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse gap-3">
                        <button
                          @click="executeBulkDeleteExitPoints"
                          type="button"
                          class="inline-flex w-full justify-center rounded-md bg-error-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-error-500 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed"
                          :disabled="processingBulkDelete"
                        >
                          {{ processingBulkDelete ? 'Deleting...' : 'Delete' }}
                        </button>
                        <button
                          @click="showBulkDeleteConfirmation = false"
                          type="button"
                          class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-secondary sm:mt-0 sm:w-auto"
                          :disabled="processingBulkDelete"
                        >
                          Cancel
                        </button>
                      </div>
                    </DialogPanel>
                  </TransitionChild>
                </div>
              </div>
            </Dialog>
          </TransitionRoot>
        </div>

        <!-- Exit Points Card View (matching WireGuard) -->
        <div v-else-if="exitPointsView === 'cards'" class="mt-8 pb-12">
          <ul role="list" class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
            <li
              v-for="exit in sortedExitPoints"
              :key="exit.id"
              class="col-span-1 flex flex-col divide-y divide-border/20 card text-center hover:shadow-md transition-all"
            >
              <div class="flex flex-1 flex-col p-6">
                <!-- Icon with tooltip -->
                <div
                  class="mx-auto w-16 h-16 bg-primary-100 dark:bg-primary-900/30 rounded-full flex items-center justify-center mb-3 cursor-pointer"
                  @mouseenter="showExitTooltip($event, exit)"
                  @mouseleave="hideTooltip"
                >
                  <FlagIcon :country-code="exit.country_code" size="lg" :show-tooltip="false" />
                </div>
                <!-- Name and Provider -->
                <h3 class="text-base font-semibold text-text">{{ exit.exit_name }}</h3>
                <dl class="mt-1 flex flex-grow flex-col justify-between">
                  <dt class="sr-only">Provider</dt>
                  <dd class="text-sm text-text-secondary">{{ exit.provider_name || 'Unknown Provider' }}</dd>
                  <dt class="sr-only">Server</dt>
                  <dd class="mt-1 text-xs font-mono text-text-tertiary">{{ exit.server_hostname }}:{{ exit.port }}</dd>
                  <dt class="sr-only">Status</dt>
                  <dd class="mt-3">
                    <span :class="[
                      exit.is_active
                        ? 'bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-900/30 dark:text-success-300'
                        : 'bg-surface-tertiary text-text ring-border',
                      'inline-flex items-center rounded-full px-2 py-1 text-xs font-medium ring-1 ring-inset'
                    ]">
                      {{ exit.is_active ? 'Active' : 'Inactive' }}
                    </span>
                  </dd>
                </dl>
                <!-- Health and Latency Row -->
                <div class="mt-4 flex items-center justify-center space-x-4">
                  <!-- Health Status -->
                  <div class="flex items-center space-x-1">
                    <span v-if="exit.is_active && exit.health_status === 'healthy'" class="inline-flex items-center justify-center w-5 h-5 rounded-full bg-success-100 dark:bg-success-900/30" title="Healthy">
                      <CheckCircleIcon class="h-3 w-3 text-success-600 dark:text-success-400" />
                    </span>
                    <span v-else-if="exit.is_active && exit.health_status === 'degraded'" class="inline-flex items-center justify-center w-5 h-5 rounded-full bg-warning-100 dark:bg-warning-900/30" title="Degraded">
                      <ExclamationTriangleIcon class="h-3 w-3 text-warning-600 dark:text-warning-400" />
                    </span>
                    <span v-else-if="exit.is_active && (exit.health_status === 'unhealthy' || exit.health_status === 'unreachable')" class="inline-flex items-center justify-center w-5 h-5 rounded-full bg-error-100 dark:bg-error-900/30" title="Unhealthy">
                      <XCircleIcon class="h-3 w-3 text-error-600 dark:text-error-400" />
                    </span>
                    <span v-else class="inline-flex items-center justify-center w-5 h-5 rounded-full bg-surface-tertiary" title="Unknown">
                      <MinusCircleIcon class="h-3 w-3 text-text-tertiary" />
                    </span>
                    <span class="text-xs text-text-secondary">{{ exit.health_status || 'unknown' }}</span>
                  </div>
                  <!-- Latency -->
                  <div class="flex items-center space-x-1">
                    <ClockIcon class="h-4 w-4 text-text-tertiary" />
                    <span v-if="exit.is_active && exit.health_status === 'healthy' && exit.latency_ms != null && exit.latency_ms > 0" :class="getLatencyClass(exit.latency_ms)" class="text-xs font-medium tabular-nums">
                      {{ exit.latency_ms.toFixed ? exit.latency_ms.toFixed(0) : exit.latency_ms }} ms
                    </span>
                    <span v-else class="text-xs text-text-tertiary">-</span>
                  </div>
                </div>
              </div>
              <!-- Actions (matching WireGuard: Edit and Delete only) -->
              <div>
                <div class="-mt-px flex divide-x divide-border/20">
                  <div class="flex w-0 flex-1">
                    <button
                      @click="editExitPoint(exit)"
                      class="relative -mr-px inline-flex w-0 flex-1 items-center justify-center gap-x-3 rounded-bl-lg border border-transparent py-4 text-sm font-semibold text-primary-600 hover:bg-primary-50 dark:hover:bg-primary-900/20"
                    >
                      <PencilIcon class="h-5 w-5" />
                      Edit
                    </button>
                  </div>
                  <div class="-ml-px flex w-0 flex-1">
                    <button
                      @click="deleteExitPoint(exit)"
                      class="relative inline-flex w-0 flex-1 items-center justify-center gap-x-3 rounded-br-lg border border-transparent py-4 text-sm font-semibold text-error-600 hover:bg-error-50 dark:hover:bg-error-900/20"
                    >
                      <TrashIcon class="h-5 w-5" />
                      Delete
                    </button>
                  </div>
                </div>
              </div>
            </li>
          </ul>
        </div>

        <!-- Exit Points History View (matching WireGuard table format exactly) -->
        <div v-else-if="exitPointsView === 'history'" class="mt-8 pb-12">
          <!-- History Filters Row -->
          <div class="mb-6 flex flex-col sm:flex-row sm:items-center gap-4">
            <!-- Active Filter Badge -->
            <div v-if="historyFilters.eventType" class="flex items-center gap-2">
              <span class="inline-flex items-center gap-x-1.5 rounded-full px-3 py-1.5 text-sm font-medium bg-primary-100 text-primary-700 dark:bg-primary-900 dark:text-primary-300">
                <span>Filtered: {{ historyEventTypeLabels[historyFilters.eventType] }}</span>
                <button @click="filterHistoryByEventType(historyFilters.eventType)" class="hover:text-primary-900 dark:hover:text-primary-100">
                  <XMarkIcon class="h-4 w-4" />
                </button>
              </span>
            </div>

            <!-- Event Type Filter Dropdown -->
            <Menu as="div" class="relative inline-block">
              <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-background px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-secondary">
                {{ historyFilters.eventType ? historyEventTypeLabels[historyFilters.eventType] : 'All Events' }}
                <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button @click="historyFilters.eventType = ''; loadExitPointHistory()" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <ClockIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        All Events
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="historyFilters.eventType = 'health_change'; loadExitPointHistory()" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <HeartIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        Health Changes
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="historyFilters.eventType = 'client_assignment'; loadExitPointHistory()" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <UserGroupIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        Client Assignments
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="historyFilters.eventType = 'client_reroute'; loadExitPointHistory()" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <ArrowPathRoundedSquareIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        Client Reroutes
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>

            <!-- Time Range Filter -->
            <div class="flex rounded-lg bg-surface-tertiary p-1">
              <button
                v-for="range in historyTimeRanges"
                :key="range.value"
                @click="historyFilters.hours = range.value; loadExitPointHistory()"
                :class="[
                  'px-4 py-2 text-sm font-medium rounded-md transition-all duration-200',
                  historyFilters.hours === range.value
                    ? 'bg-surface text-text shadow-sm'
                    : 'text-text-secondary hover:text-text'
                ]"
              >
                {{ range.label }}
              </button>
            </div>

            <!-- Spacer -->
            <div class="flex-1"></div>

            <!-- Refresh Button -->
            <button
              @click="loadExitPointHistory"
              :disabled="loadingHistory"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': loadingHistory }" />
              Refresh
            </button>

            <!-- Export Button -->
            <button
              @click="exportHistoryToCSV"
              :disabled="exitPointHistory.length === 0"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <ArrowDownTrayIcon class="h-4 w-4" />
              Export CSV
            </button>
          </div>

          <!-- Stats Cards (clickable to filter) -->
          <div class="grid grid-cols-1 md:grid-cols-3 gap-4 mb-6">
            <!-- Health Changes Card -->
            <AppTooltip text="Exit-Point Status Changes (healthy/unhealthy/offline)">
            <button
              @click="filterHistoryByEventType('health_change')"
              class="bg-surface rounded-lg shadow-sm border border-border p-4 text-left transition-all hover:shadow-md hover:border-success-300 dark:hover:border-success-600 cursor-pointer group"
              :class="{ 'ring-2 ring-success-500 border-success-500': historyFilters.eventType === 'health_change' }"
             
            >
              <div class="flex items-center">
                <div class="flex-shrink-0">
                  <HeartIcon class="h-8 w-8 text-success-500 group-hover:scale-110 transition-transform" />
                </div>
                <div class="ml-4">
                  <p class="text-sm font-medium text-text-secondary">Health Changes</p>
                  <p class="text-2xl font-semibold text-text">{{ historyStats.healthChanges }}</p>
                  <p class="text-xs text-text-tertiary mt-1">Click to filter</p>
                </div>
              </div>
            </button>
            </AppTooltip>

            <!-- Client Reroutes Card -->
            <AppTooltip text="Clients rerouted to different exit (when old exit became unhealthy)">
            <button
              @click="filterHistoryByEventType('client_reroute')"
              class="bg-surface rounded-lg shadow-sm border border-border p-4 text-left transition-all hover:shadow-md hover:border-info-300 dark:hover:border-primary-600 cursor-pointer group"
              :class="{ 'ring-2 ring-primary-500 border-primary-500': historyFilters.eventType === 'client_reroute' }"
             
            >
              <div class="flex items-center">
                <div class="flex-shrink-0">
                  <ArrowPathRoundedSquareIcon class="h-8 w-8 text-info-500 group-hover:scale-110 transition-transform" />
                </div>
                <div class="ml-4">
                  <p class="text-sm font-medium text-text-secondary">Client Reroutes</p>
                  <p class="text-2xl font-semibold text-text">{{ historyStats.reroutes }}</p>
                  <p class="text-xs text-text-tertiary mt-1">Click to filter</p>
                </div>
              </div>
            </button>
            </AppTooltip>

            <!-- Client Assignments Card -->
            <AppTooltip text="First-time client assignments to an exit point">
            <button
              @click="filterHistoryByEventType('client_assignment')"
              class="bg-surface rounded-lg shadow-sm border border-border p-4 text-left transition-all hover:shadow-md hover:border-secondary-300 dark:hover:border-secondary-600 cursor-pointer group"
              :class="{ 'ring-2 ring-secondary-500 border-secondary-500': historyFilters.eventType === 'client_assignment' }"
             
            >
              <div class="flex items-center">
                <div class="flex-shrink-0">
                  <UserGroupIcon class="h-8 w-8 text-secondary-500 group-hover:scale-110 transition-transform" />
                </div>
                <div class="ml-4">
                  <p class="text-sm font-medium text-text-secondary">Initial Assignments</p>
                  <p class="text-2xl font-semibold text-text">{{ historyStats.assignments }}</p>
                  <p class="text-xs text-text-tertiary mt-1">Click to filter</p>
                </div>
              </div>
            </button>
            </AppTooltip>
          </div>

          <!-- Loading State -->
          <div v-if="loadingHistory" class="card p-12 text-center">
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
            <p class="mt-2 text-sm text-text-secondary">Loading history...</p>
          </div>

          <!-- History Table (matching WireGuard exactly) -->
          <div v-else-if="exitPointHistory.length > 0" class="card">
            <div class="p-6 border-b border-border">
              <div class="flex items-center justify-between">
                <div>
                  <h3 class="text-lg font-semibold text-text">History Entries</h3>
                  <p class="mt-1 text-sm text-text-secondary">{{ exitPointHistory.length }} total entries</p>
                </div>
              </div>
            </div>

            <div class="overflow-x-auto">
              <table class="min-w-full divide-y divide-border">
                <thead class="bg-surface-secondary">
                  <tr>
                    <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                      <button @click="sortHistoryBy('created_at')" class="group inline-flex items-center cursor-pointer hover:text-text transition-colors">
                        Timestamp
                        <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                          <ChevronDownIcon v-if="historySortColumn === 'created_at' && historySortOrder === 'desc'" class="h-5 w-5 text-primary-500" />
                          <ChevronUpIcon v-else-if="historySortColumn === 'created_at' && historySortOrder === 'asc'" class="h-5 w-5 text-primary-500" />
                          <ChevronUpDownIcon v-else class="h-5 w-5 opacity-0 group-hover:opacity-100 transition-opacity" />
                        </span>
                      </button>
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                      <button @click="sortHistoryBy('event_type')" class="group inline-flex items-center cursor-pointer hover:text-text transition-colors">
                        Event Type
                        <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                          <ChevronDownIcon v-if="historySortColumn === 'event_type' && historySortOrder === 'desc'" class="h-5 w-5 text-primary-500" />
                          <ChevronUpIcon v-else-if="historySortColumn === 'event_type' && historySortOrder === 'asc'" class="h-5 w-5 text-primary-500" />
                          <ChevronUpDownIcon v-else class="h-5 w-5 opacity-0 group-hover:opacity-100 transition-opacity" />
                        </span>
                      </button>
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                      Summary
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                      Trigger
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                      <button @click="sortHistoryBy('latency_ms')" class="group inline-flex items-center cursor-pointer hover:text-text transition-colors">
                        Latency
                        <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                          <ChevronDownIcon v-if="historySortColumn === 'latency_ms' && historySortOrder === 'desc'" class="h-5 w-5 text-primary-500" />
                          <ChevronUpIcon v-else-if="historySortColumn === 'latency_ms' && historySortOrder === 'asc'" class="h-5 w-5 text-primary-500" />
                          <ChevronUpDownIcon v-else class="h-5 w-5 opacity-0 group-hover:opacity-100 transition-opacity" />
                        </span>
                      </button>
                    </th>
                  </tr>
                </thead>
                <tbody class="bg-surface divide-y divide-border">
                  <tr
                    v-for="entry in sortedHistoryData"
                    :key="entry.id"
                    class="hover:bg-surface-hover transition-colors"
                  >
                    <td class="px-2 py-2 whitespace-nowrap">
                      <div class="flex flex-col">
                        <span class="text-sm font-medium text-text">{{ formatHistoryDate(entry.created_at) }}</span>
                        <span class="text-sm text-text-secondary">{{ formatHistoryTimeOnly(entry.created_at) }}</span>
                      </div>
                    </td>
                    <td class="px-2 py-2 whitespace-nowrap">
                      <span class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset" :class="getHealthChangeBadgeClass(entry)">
                        {{ formatHealthChangeLabel(entry) }}
                      </span>
                    </td>
                    <td class="px-2 py-2 whitespace-nowrap">
                      <div class="flex items-center space-x-2">
                        <FlagIcon v-if="entry.exit_country" :country-code="entry.exit_country" size="lg" :show-tooltip="true" />
                        <div class="flex flex-col">
                          <span class="text-sm font-medium text-text">{{ entry.event_summary || formatEventSummary(entry) }}</span>
                          <span v-if="entry.exit_endpoint" class="text-sm text-text-secondary">{{ entry.exit_endpoint }}</span>
                        </div>
                      </div>
                    </td>
                    <td class="px-2 py-2 whitespace-nowrap">
                      <span class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset" :class="getTriggerBadgeClass(entry.trigger_reason)">
                        {{ formatTrigger(entry.trigger_reason) }}
                      </span>
                    </td>
                    <td class="px-2 py-2 whitespace-nowrap">
                      <div v-if="entry.latency_ms && entry.latency_ms > 0" class="flex items-center gap-1.5">
                        <span :class="getLatencyColorClass(entry.latency_ms)" class="text-sm font-mono">
                          {{ entry.latency_ms.toFixed(1) }} ms
                        </span>
                        <div class="w-16 h-1.5 bg-surface-tertiary rounded-full overflow-hidden">
                          <div
                            :class="getLatencyBarClass(entry.latency_ms)"
                            class="h-full rounded-full transition-all"
                            :style="{ width: Math.min(100, (entry.latency_ms / 300) * 100) + '%' }"
                          ></div>
                        </div>
                      </div>
                      <span v-else class="text-sm text-text-tertiary">-</span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <!-- Pagination -->
            <div class="px-6 py-4 border-t border-border flex items-center justify-between">
              <div class="text-sm text-text-secondary">
                Showing {{ exitPointHistory.length }} entries
              </div>
            </div>
          </div>

          <!-- Empty State - No history entries -->
          <div v-else class="card p-12 text-center">
            <ClockIcon class="mx-auto h-12 w-12 text-text-tertiary" />
            <h3 class="mt-2 text-sm font-semibold text-text">No History Entries</h3>
            <p class="mt-1 text-sm text-text-secondary">
              No OpenVPN overlay exit point history entries found.
            </p>
            <p class="mt-2 text-xs text-text-tertiary">
              History entries are recorded when exit points change status or health.
            </p>
          </div>
        </div>
      </div>
      <!-- End Exit Points Tab Content -->

      <!-- Geo Tab Content -->
      <div v-if="activeTab === 'geo'">
        <div class="space-y-8">
          <!-- Clients Geo Graph -->
          <OpenVPNClientsGeoGraph
            title="OpenVPN Clients Geographic Distribution"
            subtitle="Interface and client locations with connection lines"
            :search-term="searchQuery"
            @client-click="handleGeoClientClick"
            @interface-click="handleGeoInterfaceClick"
          />
          <!-- Connected Clients by Location -->
          <div v-if="connectedClientsWithGeo.length > 0" class="card overflow-hidden">
            <div class="px-6 py-4 border-b border-border">
              <h4 class="text-sm font-semibold text-text">Connected Clients by Location</h4>
            </div>
            <div class="p-6">
              <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
                <div
                  v-for="client in connectedClientsWithGeo"
                  :key="client.id"
                  class="flex items-center space-x-3 p-3 bg-surface-secondary rounded-lg border border-border"
                >
                  <span
                    v-if="geolocationAvailable && getGeoData(client.real_address)"
                    class="cursor-pointer"
                    @mouseenter="showTooltip($event, client.real_address)"
                    @mouseleave="hideTooltip"
                  >
                    <FlagIcon
                      :country-code="getGeoData(client.real_address)?.country_code"
                      :show-tooltip="false"
                      size="lg"
                    />
                  </span>
                  <div class="flex-1 min-w-0">
                    <p class="text-sm font-medium text-text truncate">{{ client.client_name }}</p>
                    <p class="text-xs text-text-secondary truncate">
                      {{ getGeoData(client.real_address)?.city || 'Unknown' }}, {{ getGeoData(client.real_address)?.country || 'Unknown' }}
                    </p>
                  </div>
                  <span class="inline-flex items-center rounded-full bg-primary-50 dark:bg-primary-900/30 px-2 py-0.5 text-xs font-medium text-success-700 dark:text-success-300 ring-1 ring-inset ring-success-600/20">
                    Online
                  </span>
                </div>
              </div>
            </div>
          </div>
          <!-- Exit Points Geo Graph -->
          <OverlayExitPointsGeoGraph
            title="Exit Points Geographic Distribution"
            subtitle="Global distribution of overlay exit points"
            @exit-click="editExitPoint"
          />
        </div>
      </div>
      <!-- End Geo Tab Content -->

      <!-- Templates Tab Content -->
      <div v-if="activeTab === 'templates'">
        <ClientTemplatesTab :interfaces="interfaces" />
      </div>
      <!-- End Templates Tab Content -->
    </div>

    <!-- Add Client Modal -->
    <TransitionRoot appear :show="showCreateModal" as="template">
      <Dialog as="div" class="relative z-50" @close="closeCreateModal">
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

        <div class="fixed inset-0 overflow-y-auto">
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
              <DialogPanel class="w-full max-w-2xl transform overflow-hidden rounded-xl bg-surface shadow-2xl transition-all">
                <div class="px-6 py-4 border-b border-border">
                  <div class="flex items-center justify-between">
                    <DialogTitle class="text-lg font-medium text-text">
                      Add OpenVPN Client
                    </DialogTitle>
                    <button @click="closeCreateModal" class="text-text-secondary hover:text-text">
                      <XMarkIcon class="h-6 w-6" />
                    </button>
                  </div>
                </div>

                <form @submit.prevent="submitCreate" class="p-6 space-y-4">
                  <!-- Row 1: Client Name + Device Type (2 columns like WireGuard) -->
                  <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Client Name <span class="text-error-500">*</span>
                      </label>
                      <div class="mt-1">
                        <input
                          v-model="formData.client_name"
                          @input="validateClientName"
                          type="text"
                          required
                          placeholder="John's Laptop"
                          :class="[
                            'block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background',
                            clientNameError ? 'border-error-500 focus:border-error-500 focus:ring-1 focus:ring-error-500' : 'focus:border-primary-500 focus:ring-1 focus:ring-primary-500'
                          ]"
                        />
                      </div>
                      <p v-if="clientNameError" class="mt-1 text-xs text-error-500">{{ clientNameError }}</p>
                      <p v-else class="mt-1 text-xs text-text-tertiary">Friendly name for this client</p>
                    </div>

                    <PeerTypeSelector
                      v-model="formData.client_type"
                      label="Device Type"
                      :show-preview="false"
                    />
                  </div>

                  <!-- Row 2: Template Selection (optional) -->
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Select Template <span class="text-xs text-text-tertiary">(Optional)</span>
                    </label>
                    <div class="mt-1">
                      <div v-if="loadingTemplates" class="flex items-center gap-2 text-text-secondary text-sm py-2">
                        <div class="h-4 w-4 animate-spin rounded-full border-2 border-primary-500 border-t-transparent"></div>
                        Loading templates...
                      </div>
                      <Menu v-else as="div" class="relative">
                        <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                          <span class="block truncate">{{ selectedTemplateId ? (availableTemplates.find(t => t.id === selectedTemplateId)?.template_name || 'Template') : 'Select a template to start' }}</span>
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
                                :class="[
                                  active ? 'bg-primary-600 text-white' : 'text-text',
                                  'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left italic'
                                ]"
                              >
                                No template (manual configuration)
                              </button>
                            </MenuItem>
                            <MenuItem v-for="template in availableTemplates" :key="template.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="applyTemplate(template)"
                                :class="[
                                  active ? 'bg-primary-600 text-white' : 'text-text',
                                  'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                                ]"
                              >
                                <span class="block truncate">{{ template.template_name }}</span>
                                <span class="block truncate text-xs" :class="active ? 'text-info-200' : 'text-text-secondary'">{{ template.tunnel_type === 'full' ? 'Full tunnel' : 'Split tunnel' }}</span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                    <p class="mt-1 text-xs text-text-tertiary">Choose a template to auto-fill configuration</p>
                  </div>

                  <!-- Row 3: Interface Selection -->
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Interface <span class="text-error-500">*</span>
                    </label>
                    <div class="mt-1">
                      <Menu as="div" class="relative">
                        <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                          <span class="block truncate">{{ selectedInterfaceLabel || 'Select Interface' }}</span>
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
                                :class="[
                                  active ? 'bg-primary-600 text-white' : 'text-text',
                                  'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                                ]"
                              >
                                {{ iface.interface_name }}
                                <span v-if="iface.interface_role === 'overlay_providers'" class="ml-2 text-xs text-primary-500">(VPN Provider)</span>
                                <span v-else-if="iface.interface_role === 'overlay_clients'" class="ml-2 text-xs text-primary-500">(Overlay)</span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                  </div>

                  <!-- VPN Provider Configuration (only for overlay_providers interfaces) -->
                  <div v-if="isCreatingOverlayProvider" class="rounded-lg border border-primary-500/30 bg-primary-500/5 p-4">
                    <div class="flex items-center gap-2 mb-3">
                      <CloudArrowUpIcon class="h-5 w-5 text-primary-500" />
                      <span class="text-sm font-medium text-primary-600 dark:text-primary-400">VPN Provider Configuration</span>
                    </div>

                    <!-- .ovpn File Upload with Drag & Drop -->
                    <div class="mb-4">
                      <label class="block text-sm font-medium text-text mb-2">
                        Import from .ovpn file <span class="text-error-500">*</span>
                      </label>
                      <input
                        ref="providerConfigFileInput"
                        type="file"
                        accept=".ovpn"
                        class="hidden"
                        @change="handleProviderOvpnUpload"
                      />
                      <div class="flex items-center gap-3">
                        <!-- Drag & Drop Zone -->
                        <div
                          @dragover.prevent="providerDragOver = true"
                          @dragleave.prevent="providerDragOver = false"
                          @drop.prevent="handleProviderOvpnDrop"
                          @click="providerConfigFileInput?.click()"
                          :class="[
                            'flex-1 flex items-center justify-center px-4 py-6 border-2 border-dashed rounded-lg cursor-pointer transition-colors',
                            providerDragOver ? 'border-primary-500 bg-primary-500/10' : 'border-border hover:border-primary-400 hover:bg-primary-700/5'
                          ]"
                        >
                          <div class="text-center">
                            <CloudArrowUpIcon class="mx-auto h-8 w-8 text-text-tertiary" />
                            <p class="mt-1 text-sm text-text-secondary">
                              <span class="font-medium text-primary-600">Click to upload</span> or drag and drop
                            </p>
                            <p class="text-xs text-text-tertiary">.ovpn file from Mullvad, NordVPN, Surfshark, etc.</p>
                          </div>
                        </div>
                      </div>
                      <!-- Show uploaded filename -->
                      <div v-if="providerOvpnFileName" class="mt-2 flex items-center gap-2 text-sm text-success-600">
                        <CheckCircleIcon class="h-4 w-4" />
                        <span>{{ providerOvpnFileName }}</span>
                      </div>
                    </div>

                    <!-- Username & Password -->
                    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 mb-4">
                      <div>
                        <label class="block text-sm font-medium text-text">
                          Username <span class="text-xs text-text-tertiary">(if required)</span>
                        </label>
                        <div class="mt-1">
                          <input
                            v-model="providerFormData.username"
                            type="text"
                            class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                            placeholder="VPN username"
                          />
                        </div>
                      </div>
                      <div>
                        <label class="block text-sm font-medium text-text">
                          Password <span class="text-xs text-text-tertiary">(if required)</span>
                        </label>
                        <div class="mt-1 relative">
                          <input
                            v-model="providerFormData.password"
                            :type="showProviderPassword ? 'text' : 'password'"
                            class="block w-full rounded-md px-3 py-2 pr-10 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                            placeholder="VPN password"
                          />
                          <button
                            type="button"
                            @click="showProviderPassword = !showProviderPassword"
                            class="absolute inset-y-0 right-0 flex items-center pr-3 text-text-tertiary hover:text-text"
                          >
                            <EyeSlashIcon v-if="showProviderPassword" class="h-5 w-5" />
                            <EyeIcon v-else class="h-5 w-5" />
                          </button>
                        </div>
                      </div>
                    </div>

                    <!-- Provider Location -->
                    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 mb-4">
                      <div>
                        <label class="block text-sm font-medium text-text">
                          Country Code <span class="text-xs text-text-tertiary">(e.g., DE, US)</span>
                        </label>
                        <div class="mt-1">
                          <input
                            v-model="providerFormData.country_code"
                            type="text"
                            maxlength="2"
                            class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500 uppercase"
                            placeholder="DE"
                          />
                        </div>
                      </div>
                      <div>
                        <label class="block text-sm font-medium text-text">
                          City <span class="text-xs text-text-tertiary">(Optional)</span>
                        </label>
                        <div class="mt-1">
                          <input
                            v-model="providerFormData.city"
                            type="text"
                            class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                            placeholder="Berlin"
                          />
                        </div>
                      </div>
                    </div>

                    <!-- Autostart Toggle -->
                    <div class="flex items-center justify-between">
                      <div>
                        <span class="text-sm font-medium text-text">Autostart on Boot</span>
                        <p class="text-xs text-text-tertiary">Start this exit point automatically when agent starts</p>
                      </div>
                      <button
                        type="button"
                        @click="providerFormData.autostart = !providerFormData.autostart"
                        :class="[
                          providerFormData.autostart ? 'bg-primary-600' : 'bg-surface-tertiary',
                          'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2'
                        ]"
                      >
                        <span
                          :class="[
                            providerFormData.autostart ? 'translate-x-5' : 'translate-x-0',
                            'pointer-events-none relative inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                          ]"
                        />
                      </button>
                    </div>

                    <p class="mt-3 text-xs text-primary-600 dark:text-primary-400">
                      VPN Provider exit points route traffic through external VPN services. Configuration will be parsed from the .ovpn file.
                    </p>
                  </div>

                  <!-- Row 4: Assigned User (Optional) - hide for overlay_providers -->
                  <div v-if="!isCreatingOverlayProvider">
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
                                :class="[
                                  active ? 'bg-primary-600 text-white' : 'text-text',
                                  'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left italic'
                                ]"
                              >
                                No user assigned
                              </button>
                            </MenuItem>
                            <MenuItem v-for="user in users" :key="user.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="formData.user_id = user.id"
                                :class="[
                                  active ? 'bg-primary-600 text-white' : 'text-text',
                                  'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                                ]"
                              >
                                <span class="block truncate">{{ user.display_name || user.email }}</span>
                                <span class="block truncate text-xs" :class="active ? 'text-info-200' : 'text-text-secondary'">{{ user.role }}</span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                    <p class="mt-1 text-xs text-text-tertiary">Assign this client to a specific user</p>
                  </div>

                  <!-- IP Addresses Section (like WireGuard Keys section) - hide for overlay_providers -->
                  <div v-if="!isCreatingOverlayProvider" class="space-y-4 rounded-lg bg-surface-secondary p-4">
                    <h4 class="text-sm font-semibold text-text">Client IP Address</h4>

                    <!-- IP Addresses Row (2 columns like WireGuard) -->
                    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                      <div>
                        <label class="block text-sm font-medium text-text">
                          IP Address (IPv4) <span class="text-error-500">*</span>
                        </label>
                        <div class="mt-1">
                          <input
                            v-model="formData.static_ip"
                            @input="validateStaticIP"
                            type="text"
                            required
                            :placeholder="suggestedIP || '10.8.0.50'"
                            :class="[
                              'block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm font-mono border-border bg-background',
                              staticIPError ? 'border-error-500 focus:border-error-500 focus:ring-1 focus:ring-error-500' : 'focus:border-primary-500 focus:ring-1 focus:ring-primary-500'
                            ]"
                          />
                        </div>
                        <p v-if="staticIPError" class="mt-1 text-xs text-error-500">{{ staticIPError }}</p>
                        <p v-else class="mt-1 text-xs text-text-tertiary">Client's IPv4 address in the VPN tunnel</p>
                      </div>

                      <div v-if="selectedInterfaceNetworkIPv6">
                        <label class="block text-sm font-medium text-text">
                          IP Address (IPv6) <span class="text-xs text-text-tertiary">(Optional)</span>
                        </label>
                        <div class="mt-1">
                          <input
                            v-model="formData.static_ip_ipv6"
                            @input="validateStaticIPv6"
                            type="text"
                            :placeholder="suggestedIPv6 || 'fd00::2'"
                            class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm font-mono border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                          />
                        </div>
                        <p class="mt-1 text-xs text-text-tertiary">Client's IPv6 address in the VPN tunnel</p>
                      </div>
                    </div>

                    <!-- Network info box -->
                    <div v-if="selectedInterfaceNetwork" class="text-xs text-primary-700 dark:text-primary-300 bg-primary-50 dark:bg-primary-900/30 p-2 rounded">
                      <p><span class="font-medium">Network:</span> {{ selectedInterfaceNetwork.network }} | <span class="font-medium">Next Free:</span> {{ suggestedIP }}</p>
                    </div>
                  </div>

                  <!-- Persistent Tunnel (simplified) - hide for overlay_providers -->
                  <div v-if="!isCreatingOverlayProvider" class="flex items-center justify-between py-2">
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

                  <!-- Network Configuration (only for non-overlay_clients interfaces) -->
                  <NetworkSelector
                    v-if="!isCreatingOverlayClient"
                    v-model:serverNetworks="formData.server_networks"
                    v-model:peerNetworks="formData.peer_networks"
                    serverLabel="Push Routes"
                    peerLabel="Networks Behind Peer"
                    serverHelpText="Routes pushed to the client. Traffic for these networks goes through the VPN tunnel. Format: one route per line (CIDR or 'route network netmask')."
                    peerHelpText="Networks that exist behind this client (e.g., a branch office LAN). The server routes traffic for these networks through this client's tunnel."
                  />

                  <!-- Bypass Networks (only for overlay_clients interfaces) -->
                  <BypassNetworkSelector
                    v-if="isCreatingOverlayClient"
                    v-model="formData.bypass_networks"
                    label="Bypass Networks"
                    helpText="Networks that bypass the overlay/privacy tunnel and go directly to the ISP. Used for streaming services or geo-dependent content."
                  />

                  <!-- Excluded Networks (client-side local routing) -->
                  <ExcludedNetworkSelector
                    v-model="formData.excluded_networks"
                    :vpn-subnet="createVpnSubnet"
                    label="Excluded Networks"
                    helpText="Networks routed via the client's local gateway, bypassing the VPN. Required for split-tunnel setups to keep local traffic local."
                  />

                  <!-- Actions -->
                  <div class="mt-6 flex justify-end gap-3">
                    <button
                      type="button"
                      @click="closeCreateModal"
                      class="rounded-md bg-surface px-4 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-secondary"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      :disabled="creating || !formData.interface_id || !formData.client_name"
                      class="inline-flex items-center gap-2 rounded-md bg-primary-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed"
                    >
                      <span v-if="creating" class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-solid border-current border-r-transparent"></span>
                      {{ creating ? 'Adding...' : 'Add Client' }}
                    </button>
                  </div>
                </form>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Edit Client Modal -->
    <TransitionRoot appear :show="showEditModal" as="template">
      <Dialog as="div" class="relative z-50" @close="handleEditDialogClose">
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

        <div class="fixed inset-0 overflow-y-auto">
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
              <DialogPanel class="w-full max-w-2xl transform overflow-hidden rounded-xl bg-surface shadow-2xl transition-all">
                <div class="px-6 py-4 border-b border-border">
                  <div class="flex items-center justify-between">
                    <DialogTitle class="text-lg font-medium text-text">
                      Edit Client: {{ editFormData.client_name }}
                    </DialogTitle>
                    <button @click="closeEditModal" class="text-text-secondary hover:text-text">
                      <XMarkIcon class="h-6 w-6" />
                    </button>
                  </div>
                </div>

                <form @submit.prevent="submitEdit" class="p-6 space-y-6">
                  <!-- Client Name -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-2">
                      Client Name
                    </label>
                    <input
                      v-model="editFormData.client_name"
                      type="text"
                      class="block w-full rounded-lg border-0 py-2 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-500 bg-background sm:text-sm"
                      placeholder="e.g., Alices-Laptop"
                    />
                  </div>

                  <!-- Device Type -->
                  <PeerTypeSelector
                    v-model="editFormData.client_type"
                    label="Device Type"
                    :show-preview="false"
                  />

                  <!-- Network Configuration (only for non-overlay_clients interfaces) -->
                  <NetworkSelector
                    v-if="!isEditingOverlayClient"
                    v-model:serverNetworks="editFormData.server_networks"
                    v-model:peerNetworks="editFormData.peer_networks"
                    serverLabel="Push Routes"
                    peerLabel="Networks Behind Peer"
                    serverHelpText="Routes pushed to the client. Traffic for these networks goes through the VPN tunnel. Format: one route per line (CIDR or 'route network netmask')."
                    peerHelpText="Networks that exist behind this client (e.g., a branch office LAN). The server routes traffic for these networks through this client's tunnel."
                  />

                  <!-- User Assignment -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-2">
                      Assign to User
                    </label>
                    <Listbox v-model="editFormData.user_id">
                      <div class="relative">
                        <ListboxButton class="relative w-full cursor-pointer rounded-lg bg-surface py-2.5 pl-3 pr-10 text-left ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-500 sm:text-sm">
                          <span :class="[editFormData.user_id ? 'text-text' : 'text-text-secondary']">
                            {{ editSelectedUserLabel }}
                          </span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                            <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" aria-hidden="true" />
                          </span>
                        </ListboxButton>
                        <transition
                          enter-active-class="transition ease-out duration-100"
                          enter-from-class="transform opacity-0 scale-95"
                          enter-to-class="transform opacity-100 scale-100"
                          leave-active-class="transition ease-in duration-75"
                          leave-from-class="transform opacity-100 scale-100"
                          leave-to-class="transform opacity-0 scale-95"
                        >
                          <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-border focus:outline-none sm:text-sm">
                            <ListboxOption
                              :value="''"
                              v-slot="{ active, selected }"
                              as="template"
                            >
                              <li :class="[
                                active ? 'bg-primary-600 text-white' : 'text-text',
                                'relative cursor-pointer select-none py-2 pl-10 pr-4'
                              ]">
                                <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">
                                  No user assigned
                                </span>
                                <span v-if="selected" :class="[active ? 'text-white' : 'text-info-600']" class="absolute inset-y-0 left-0 flex items-center pl-3">
                                  <CheckIcon class="h-5 w-5" aria-hidden="true" />
                                </span>
                              </li>
                            </ListboxOption>
                            <ListboxOption
                              v-for="user in users"
                              :key="user.id"
                              :value="user.id"
                              v-slot="{ active, selected }"
                              as="template"
                            >
                              <li :class="[
                                active ? 'bg-primary-600 text-white' : 'text-text',
                                'relative cursor-pointer select-none py-2 pl-10 pr-4'
                              ]">
                                <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">
                                  {{ user.display_name || user.email }}
                                  <span :class="[active ? 'text-info-200' : 'text-text-secondary']" class="ml-2 text-xs">
                                    {{ user.email }} - {{ user.role }}
                                  </span>
                                </span>
                                <span v-if="selected" :class="[active ? 'text-white' : 'text-info-600']" class="absolute inset-y-0 left-0 flex items-center pl-3">
                                  <CheckIcon class="h-5 w-5" aria-hidden="true" />
                                </span>
                              </li>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                  </div>

                  <!-- Persistent Tunnel Toggle -->
                  <div class="flex items-start justify-between p-4 bg-primary-50 dark:bg-primary-900/20 rounded-lg border border-primary-200 dark:border-primary-800">
                    <div class="flex-1 mr-4">
                      <label for="edit-persistent-tunnel" class="text-sm font-medium text-text">
                        Persistent Tunnel
                      </label>
                      <p class="mt-1 text-xs text-text-secondary">
                        Keeps the VPN connection active when the device goes to sleep (recommended for mobile devices like iPhone/Android).
                      </p>
                    </div>
                    <button
                      type="button"
                      @click="editFormData.persistent_tunnel = !editFormData.persistent_tunnel"
                      :class="[
                        editFormData.persistent_tunnel ? 'bg-primary-600' : 'bg-surface-tertiary',
                        'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 dark:focus:ring-offset-surface'
                      ]"
                      role="switch"
                      :aria-checked="editFormData.persistent_tunnel"
                    >
                      <span
                        :class="[
                          editFormData.persistent_tunnel ? 'translate-x-5' : 'translate-x-0',
                          'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                        ]"
                      />
                    </button>
                  </div>

                  <!-- Static IP Assignment -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-2">
                      Static IP Address
                    </label>
                    <input
                      v-model="editFormData.static_ip"
                      @input="validateEditStaticIP"
                      type="text"
                      placeholder="e.g. 10.8.0.10"
                      :class="[
                        'w-full rounded-lg border-0 py-2.5 px-3 text-text bg-surface ring-1 ring-inset placeholder:text-text-tertiary focus:ring-2 focus:ring-inset sm:text-sm font-mono',
                        editStaticIPError ? 'ring-error-500 focus:ring-error-500' : 'ring-border focus:ring-primary-500'
                      ]"
                    />
                    <p v-if="editStaticIPError" class="mt-1 text-xs text-error-500">{{ editStaticIPError }}</p>
                    <p v-else class="mt-1 text-xs text-text-secondary">Optional: Leave empty for automatic IP assignment</p>
                  </div>

                  <!-- Bypass Networks (only for overlay_clients interfaces) -->
                  <BypassNetworkSelector
                    v-if="isEditingOverlayClient"
                    v-model="editFormData.bypass_networks"
                    label="Bypass Networks"
                    helpText="Networks that bypass the overlay/privacy tunnel and go directly to the ISP. Used for streaming services or geo-dependent content."
                  />

                  <!-- Excluded Networks (client-side local routing) -->
                  <ExcludedNetworkSelector
                    v-model="editFormData.excluded_networks"
                    :vpn-subnet="editVpnSubnet"
                    label="Excluded Networks"
                    helpText="Networks routed via the client's local gateway, bypassing the VPN. Required for split-tunnel setups to keep local traffic local."
                  />

                  <!-- Push Routes -->
                  <div>
                    <div class="flex items-center justify-between mb-2">
                      <AppTooltip text="Routes pushed to the client. Traffic for these networks goes through the VPN tunnel. Format: one route per line (CIDR or 'route network netmask').">
                      <label class="block text-sm font-medium text-text">
                        Push Routes
                      </label>
                      </AppTooltip>
                      <button
                        type="button"
                        @click.stop="showClientPushRoutesCalculator = true"
                        class="inline-flex items-center gap-1 text-xs text-primary-600 hover:text-primary-500"
                      >
                        <CalculatorIcon class="h-4 w-4" />
                        Calculator
                      </button>
                    </div>
                    <textarea
                      v-model="editFormData.push_routes"
                      rows="3"
                      placeholder="route 192.168.1.0 255.255.255.0&#10;route 10.0.0.0 255.0.0.0"
                      class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 font-mono text-sm"
                    ></textarea>
                    <p class="mt-1 text-xs text-text-secondary">
                      Client-specific routes (one per line, format: route &lt;network&gt; &lt;netmask&gt;)
                    </p>
                  </div>

                  <!-- Actions -->
                  <div class="flex justify-end space-x-3 pt-4 border-t border-border">
                    <button
                      type="button"
                      @click="closeEditModal"
                      class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-lg hover:bg-surface-tertiary transition-colors"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      :disabled="saving"
                      class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                    >
                      {{ saving ? 'Saving...' : 'Save Changes' }}
                    </button>
                  </div>
                </form>

                <!-- Client Push Routes Calculator — child of Edit Modal's
                     DialogPanel so the parent's outside-click check recognises
                     clicks inside the calculator as "inside" and doesn't fire
                     @close (which would unmount both modals). -->
                <AllowedIpsGeneratorModal
                  :open="showClientPushRoutesCalculator"
                  mode="openvpn"
                  @close="showClientPushRoutesCalculator = false"
                  @apply="applyClientPushRoutes"
                  @apply-excluded="applyClientExcludedNetworks"
                />
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Delete Confirmation Modal -->
    <TransitionRoot appear :show="showDeleteModal" as="template">
      <Dialog as="div" class="relative z-50" @close="closeDeleteModal">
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

        <div class="fixed inset-0 overflow-y-auto">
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
              <DialogPanel class="w-full max-w-md transform overflow-hidden rounded-xl bg-surface shadow-2xl transition-all">
                <div class="p-6">
                  <div class="flex items-center justify-center w-12 h-12 mx-auto bg-primary-100 dark:bg-primary-900/30 rounded-full">
                    <ExclamationTriangleIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
                  </div>
                  <div class="mt-4 text-center">
                    <DialogTitle class="text-lg font-medium text-text">
                      Delete Client
                    </DialogTitle>
                    <p class="mt-2 text-sm text-text-secondary">
                      Are you sure you want to delete <span class="font-semibold">{{ clientToDelete?.client_name }}</span>? This action cannot be undone. The certificate will be revoked and the client will lose VPN access.
                    </p>
                  </div>
                  <div class="mt-6 flex justify-center space-x-3">
                    <button
                      type="button"
                      @click="closeDeleteModal"
                      class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-lg hover:bg-surface-tertiary transition-colors"
                    >
                      Cancel
                    </button>
                    <button
                      type="button"
                      @click="confirmDelete"
                      :disabled="deleting"
                      class="px-4 py-2 text-sm font-medium text-white bg-error-600 rounded-lg hover:bg-error-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                    >
                      {{ deleting ? 'Deleting...' : 'Delete Client' }}
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- View Config Modal -->
    <TransitionRoot appear :show="showConfigModal" as="template">
      <Dialog as="div" class="relative z-50" @close="closeConfigModal">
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

        <div class="fixed inset-0 overflow-y-auto">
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
              <DialogPanel class="w-full max-w-4xl transform overflow-hidden rounded-2xl bg-surface shadow-2xl transition-all">
                <!-- Header -->
                <div class="flex items-center justify-between px-6 py-4 border-b border-border">
                  <div>
                    <DialogTitle class="text-lg font-semibold text-text">
                      OpenVPN Configuration
                    </DialogTitle>
                    <p class="text-sm text-text-secondary">
                      {{ configViewClient?.client_name }}.ovpn
                    </p>
                  </div>
                  <div class="flex items-center space-x-2">
                    <button
                      @click="copyConfigToClipboard"
                      class="inline-flex items-center px-3 py-2 text-sm font-medium rounded-lg transition-colors"
                      :class="configCopied ? 'bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-400' : 'bg-surface-tertiary text-text-secondary hover:bg-surface-hover'"
                    >
                      <ClipboardDocumentCheckIcon v-if="configCopied" class="h-4 w-4 mr-1.5" />
                      <ClipboardIcon v-else class="h-4 w-4 mr-1.5" />
                      {{ configCopied ? 'Copied!' : 'Copy' }}
                    </button>
                    <button
                      @click="downloadConfig(configViewClient)"
                      class="inline-flex items-center px-3 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-700 transition-colors"
                    >
                      <ArrowDownTrayIcon class="h-4 w-4 mr-1.5" />
                      Download
                    </button>
                    <button
                      @click="closeConfigModal"
                      class="p-2 text-text-secondary hover:text-text transition-colors"
                    >
                      <XMarkIcon class="h-5 w-5" />
                    </button>
                  </div>
                </div>
                <!-- Content -->
                <div class="p-6 max-h-[70vh] overflow-auto">
                  <pre class="text-xs font-mono bg-surface-tertiary dark:bg-black text-text p-4 rounded-lg overflow-x-auto whitespace-pre-wrap break-all">{{ configViewContent }}</pre>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Peer Routing Config Modal (for overlay_clients interfaces) -->
    <PeerRoutingConfig
      v-if="selectedClientForRouting"
      :is-open="showRoutingModal"
      :peer="selectedClientForRouting"
      :provider-interface-id="overlayProviderInterfaceId"
      :server-interface-id="selectedClientForRouting?.interface_id"
      @close="closeRoutingConfig"
      @saved="handleRoutingConfigSaved"
    />

    <!-- Edit Exit Point Modal -->
    <AddExitModal
      v-if="showEditExitModal && editingExitProvider"
      :provider="editingExitProvider"
      :exit="editingExit"
      @close="showEditExitModal = false; editingExit = null"
      @updated="handleExitUpdated"
    />

    <!-- Geolocation Tooltip -->
    <GeolocationTooltip
      :geo-data="tooltipGeoData"
      :target-element="tooltipTargetElement"
      :is-visible="tooltipVisible"
    />
  </div>

</template>

<script setup>
import { ref, computed, onMounted, watch, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot,
  Listbox,
  ListboxButton,
  ListboxOptions,
  ListboxOption,
  Menu,
  MenuButton,
  MenuItem,
  MenuItems
} from '@headlessui/vue'
import {
  UsersIcon,
  PlusIcon,
  XMarkIcon,
  CheckIcon,
  ChevronUpDownIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ArrowLeftIcon,
  ArrowPathIcon,
  ArrowDownTrayIcon,
  PencilIcon,
  TrashIcon,
  CheckCircleIcon,
  XCircleIcon,
  NoSymbolIcon,
  ExclamationTriangleIcon,
  KeyIcon,
  EyeIcon,
  EyeSlashIcon,
  ClipboardIcon,
  ClipboardDocumentCheckIcon,
  GlobeAltIcon,
  MapPinIcon,
  TableCellsIcon,
  Squares2X2Icon,
  DocumentDuplicateIcon,
  CalculatorIcon,
  CloudArrowUpIcon,
  MagnifyingGlassIcon,
  PlayIcon,
  StopIcon,
  MinusCircleIcon,
  ClockIcon,
  HeartIcon,
  UserGroupIcon,
  ArrowPathRoundedSquareIcon
} from '@heroicons/vue/24/outline'
import { getOpenVPNClients, getOpenVPNInterfaces, createOpenVPNClient, updateOpenVPNClient, deleteOpenVPNClient, downloadOpenVPNClientConfig, regenerateOpenVPNClientCert } from '@/services/openvpnApi'
import { apiRequest } from '@/config/api'
import * as openvpnOverlayApi from '@/services/openvpnOverlayApi'
import { getExitHistory as getOpenVPNOverlayExitHistory } from '@/services/openvpnOverlayApi'
import { listPeerBypassNetworks, addPeerBypassNetwork, deletePeerBypassNetwork, listPeerExcludedNetworks, addPeerExcludedNetwork, deletePeerExcludedNetwork } from '@/services/overlayClientRoutingApi.js'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import ExcludedNetworkSelector from '@/components/peers/ExcludedNetworkSelector.vue'
import AllowedIpsGeneratorModal from '@/components/peers/AllowedIpsGeneratorModal.vue'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import PeerTypeSelector from '@/components/peers/PeerTypeSelector.vue'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import OverlayExitPointsGeoGraph from '@/components/overlay/OverlayExitPointsGeoGraph.vue'
import OpenVPNClientsGeoGraph from '@/components/openvpn/OpenVPNClientsGeoGraph.vue'
import AddExitModal from '@/components/openvpn-overlay/AddExitModal.vue'
import GeolocationTooltip from '@/components/ui/GeolocationTooltip.vue'
import ClientTemplatesTab from '@/components/openvpn/ClientTemplatesTab.vue'
import PeerRoutingConfig from '@/components/overlay/PeerRoutingConfig.vue'
import { listClientTemplates, listTemplatesByInterface } from '@/services/openvpnClientTemplatesApi'
import { getAllPeerTypes, getPeerType } from '@/utils/peerTypeIcons.js'
import { useToast } from '@/composables/useToast'
import { useDialog } from '@/composables/useDialog'
import { useOpenVPNWebSocket } from '@/composables/useOpenVPNWebSocket'
import { useGeolocation } from '@/composables/useGeolocation'
import MassDeleteIndicator from '@/components/ui/MassDeleteIndicator.vue'
import { useMassDeleteStore } from '@/stores/massDelete'
import AppTooltip from '@/components/ui/AppTooltip.vue'

// Toast notifications and dialog
const toast = useToast()
const { showConfirm } = useDialog()
const massDeleteStore = useMassDeleteStore()

// Geolocation for client endpoints
const { batchLookupIPs, checkGeolocationStatus, geolocationAvailable } = useGeolocation()

// WebSocket real-time updates for client connection status
useOpenVPNWebSocket({
  showToasts: true, // Show connection/disconnection notifications
  onClientConnected: (data) => {
    // Find and update the client in the list
    const clientName = data.client_name || data.common_name
    const idx = clients.value.findIndex(c =>
      c.client_name === clientName ||
      c.certificate_cn === clientName ||
      c.certificate_cn === data.common_name
    )
    if (idx !== -1) {
      clients.value[idx] = {
        ...clients.value[idx],
        is_connected: true,
        real_address: data.real_address,
        virtual_address: data.virtual_address,
        connected_since: new Date().toISOString()
      }
      // Recalculate stats
      stats.value.connected = clients.value.filter(c => c.is_connected).length
      stats.value.disconnected = clients.value.filter(c => !c.is_connected && c.certificate_status === 'active').length
    }
  },
  onClientDisconnected: (data) => {
    // Find and update the client in the list
    const idx = clients.value.findIndex(c =>
      c.client_name === data.client_name ||
      c.certificate_cn === data.client_name
    )
    if (idx !== -1) {
      clients.value[idx] = {
        ...clients.value[idx],
        is_connected: false,
        real_address: null,
        virtual_address: null,
        bytes_received: data.bytes_received || clients.value[idx].bytes_received,
        bytes_sent: data.bytes_sent || clients.value[idx].bytes_sent
      }
      // Recalculate stats
      stats.value.connected = clients.value.filter(c => c.is_connected).length
      stats.value.disconnected = clients.value.filter(c => !c.is_connected && c.certificate_status === 'active').length
    }
  }
})

// Active tab (URL-synced via child route path)
const route = useRoute()
const router = useRouter()
const ovpnPathToTab = { 'overview': 'clients', 'exit-points': 'exit-points', 'geo': 'geo', 'templates': 'templates' }
const ovpnTabToPath = { 'clients': 'overview', 'exit-points': 'exit-points', 'geo': 'geo', 'templates': 'templates' }
const getTabFromPath = () => {
  const segment = route.path.split('/').filter(Boolean).pop() || ''
  return ovpnPathToTab[segment] || 'clients'
}
const activeTab = ref(getTabFromPath())
watch(activeTab, (newTab) => {
  const pathSegment = ovpnTabToPath[newTab] || newTab
  const targetPath = `/vpn/openvpn/clients/${pathSegment}`
  if (route.path !== targetPath) router.replace(targetPath)
})
watch(() => route.path, () => {
  const tab = getTabFromPath()
  if (tab !== activeTab.value) activeTab.value = tab
})

// View Mode State
const clientsView = ref('table') // 'table' | 'cards'

// Client Filters
const clientSearchFilter = ref('')
const clientInterfaceFilter = ref('all')
const clientStatusFilter = ref('all')

// Available interfaces for client filter
const clientAvailableInterfaces = computed(() => {
  const ifaceMap = new Map()
  clients.value.forEach(c => {
    if (c.interface_id && !ifaceMap.has(c.interface_id)) {
      ifaceMap.set(c.interface_id, { id: c.interface_id, name: getInterfaceName(c.interface_id) })
    }
  })
  return Array.from(ifaceMap.values()).sort((a, b) => a.name.localeCompare(b.name))
})

// Active interface count
const activeInterfaceCount = computed(() => {
  return interfaces.value.filter(i => i.interface_type === 'server').length
})

// Exit Points State
const exitPoints = ref([])
const loadingExitPoints = ref(false)
const exitPointsView = ref('table')
const exitProviders = ref([]) // Providers for exit modal
const showEditExitModal = ref(false)
const editingExit = ref(null)

// Exit Points Multi-Select State
const selectedExitPoints = ref([])
const processingBulkDelete = ref(false)
const showBulkDeleteConfirmation = ref(false)

// Watch for geo view changes to trigger resize (fixes resize bug when switching views)
watch(exitPointsView, (newView) => {
  if (newView === 'geo') {
    // Use nextTick to ensure DOM is updated, then trigger resize
    nextTick(() => {
      window.dispatchEvent(new Event('resize'))
    })
  }
})

const exitPointStats = ref({
  total: 0,
  active: 0,
  healthy: 0,
  countries: 0
})

// Exit Points Sorting (default: latency ascending like WireGuard)
const exitPointSortColumn = ref('latency_ms')
const exitPointSortOrder = ref('asc')

// Pagination state - Exit Points
const exitPointPage = ref(1)
const exitPointPerPage = 20

// Exit Points Search and Filters
const exitPointSearch = ref('')
const exitPointStatusFilter = ref('all')

// Exit Points History State (matching WireGuard)
const exitPointHistory = ref([])
const loadingHistory = ref(false)
const historyFilters = ref({
  eventType: '',
  hours: 24
})
const historyTimeRanges = [
  { label: '1h', value: 1 },
  { label: '6h', value: 6 },
  { label: '24h', value: 24 },
  { label: '7d', value: 168 },
  { label: '30d', value: 720 }
]
const historyEventTypeLabels = {
  'health_change': 'Health Changes',
  'client_assignment': 'Client Assignments',
  'client_reroute': 'Client Reroutes'
}

// Computed: Filtered exit points (with search and status filter)
const filteredExitPoints = computed(() => {
  let result = exitPoints.value

  // Apply status filter
  if (exitPointStatusFilter.value !== 'all') {
    if (exitPointStatusFilter.value === 'active') {
      result = result.filter(exit => exit.is_active)
    } else if (exitPointStatusFilter.value === 'inactive') {
      result = result.filter(exit => !exit.is_active)
    }
  }

  // Apply search filter
  if (exitPointSearch.value) {
    const search = exitPointSearch.value.toLowerCase()
    result = result.filter(exit =>
      exit.exit_name?.toLowerCase().includes(search) ||
      exit.provider_name?.toLowerCase().includes(search) ||
      exit.country_code?.toLowerCase().includes(search) ||
      exit.server_hostname?.toLowerCase().includes(search)
    )
  }

  return result
})

// Computed: Sorted and filtered exit points
const sortedExitPoints = computed(() => {
  let sorted = [...filteredExitPoints.value]

  if (exitPointSortColumn.value && exitPointSortOrder.value) {
    sorted.sort((a, b) => {
      let aVal = a[exitPointSortColumn.value]
      let bVal = b[exitPointSortColumn.value]

      // Special handling for latency_ms: treat inactive/unhealthy as 0
      if (exitPointSortColumn.value === 'latency_ms') {
        const aIsValid = a.is_active && a.health_status === 'healthy'
        const bIsValid = b.is_active && b.health_status === 'healthy'
        if (!aIsValid) aVal = 0
        if (!bIsValid) bVal = 0
      }

      // Handle null/undefined
      if (aVal == null) aVal = ''
      if (bVal == null) bVal = ''

      if (typeof aVal === 'string' && typeof bVal === 'string') {
        return exitPointSortOrder.value === 'asc'
          ? aVal.localeCompare(bVal)
          : bVal.localeCompare(aVal)
      }

      if (typeof aVal === 'number' && typeof bVal === 'number') {
        return exitPointSortOrder.value === 'asc' ? aVal - bVal : bVal - aVal
      }

      // Boolean sorting for is_active
      if (typeof aVal === 'boolean' && typeof bVal === 'boolean') {
        return exitPointSortOrder.value === 'asc'
          ? (aVal === bVal ? 0 : aVal ? -1 : 1)
          : (aVal === bVal ? 0 : aVal ? 1 : -1)
      }

      return 0
    })
  }

  return sorted
})

// Paginated exit points
const exitPointTotalPages = computed(() => Math.max(1, Math.ceil(sortedExitPoints.value.length / exitPointPerPage)))
const paginatedExitPoints = computed(() => {
  const start = (exitPointPage.value - 1) * exitPointPerPage
  return sortedExitPoints.value.slice(start, start + exitPointPerPage)
})
const exitPointShowingFrom = computed(() => sortedExitPoints.value.length === 0 ? 0 : (exitPointPage.value - 1) * exitPointPerPage + 1)
const exitPointShowingTo = computed(() => Math.min(exitPointPage.value * exitPointPerPage, sortedExitPoints.value.length))

// Sort function for exit points
const sortExitPointsBy = (column) => {
  if (exitPointSortColumn.value === column) {
    // Same column clicked: cycle through states
    if (exitPointSortOrder.value === 'asc') {
      exitPointSortOrder.value = 'desc'
    } else if (exitPointSortOrder.value === 'desc') {
      // Third click: clear sorting
      exitPointSortColumn.value = null
      exitPointSortOrder.value = null
    }
  } else {
    // Different column clicked: start with ascending
    exitPointSortColumn.value = column
    exitPointSortOrder.value = 'asc'
  }
}

// State
const loading = ref(true)
const clients = ref([])
const interfaces = ref([])
const users = ref([])
const loadingUsers = ref(false)
const showCreateModal = ref(false)

// Bulk selection
const selectedClients = ref([])
const bulkDeleting = ref(false)

const allClientsSelected = computed(() => {
  return paginatedClients.value.length > 0 &&
    paginatedClients.value.every(c => selectedClients.value.includes(c.id))
})

function isClientSelected(client) {
  return selectedClients.value.includes(client.id)
}

function toggleClientSelection(client) {
  const idx = selectedClients.value.indexOf(client.id)
  if (idx >= 0) {
    selectedClients.value.splice(idx, 1)
  } else {
    selectedClients.value.push(client.id)
  }
}

function toggleSelectAllClients() {
  if (allClientsSelected.value) {
    selectedClients.value = []
  } else {
    selectedClients.value = paginatedClients.value.map(c => c.id)
  }
}

async function bulkDeleteClients() {
  const confirmed = await showConfirm({
    title: 'Delete OpenVPN Clients',
    message: `Delete ${selectedClients.value.length} OpenVPN client(s)? This cannot be undone.`,
    confirmText: 'Delete',
    cancelText: 'Cancel',
    danger: true
  })
  if (!confirmed) return
  bulkDeleting.value = true
  try {
    const { apiRequest } = await import('@/config/api')
    await apiRequest('/api/v1/vpn/connections/bulk-delete', {
      method: 'POST',
      data: {
        connection_ids: selectedClients.value.map(id => ({ protocol: 'openvpn', id }))
      }
    })
    selectedClients.value = []
    await loadClients()
  } catch (e) {
    toast.error('Bulk delete failed: ' + (e.message || e))
  } finally {
    bulkDeleting.value = false
  }
}
const showEditModal = ref(false)
const showDeleteModal = ref(false)
const showConfigModal = ref(false)
const creating = ref(false)
const saving = ref(false)
const deleting = ref(false)
const regeneratingCert = ref(false)
const clientToDelete = ref(null)
const clientToEdit = ref(null)
const configViewClient = ref(null)
const configViewContent = ref('')
const configCopied = ref(false)

// Routing config modal state (for overlay_clients interfaces)
const showRoutingModal = ref(false)
const selectedClientForRouting = ref(null)
const overlayProviderInterfaceId = ref(null)

// Validation errors
const clientNameError = ref('')
const staticIPError = ref('')
const staticIPv6Error = ref('')
const editClientNameError = ref('')
const editStaticIPError = ref('')

// Template state
const availableTemplates = ref([])
const allClientTemplates = ref([]) // For badge count
const selectedTemplateId = ref(null)
const templateFirstMode = ref(false)
const loadingTemplates = ref(false)

// IP calculation state
const selectedInterfaceNetwork = ref(null)
const selectedInterfaceNetworkIPv6 = ref(null)
const suggestedIP = ref('')
const suggestedIPv6 = ref('')

// Pagination & Sorting
const currentPage = ref(1)
const itemsPerPage = 10
const sortColumn = ref('client_name')
const sortOrder = ref('asc')

// Geolocation cache
const geoDataCache = ref({})

// Tooltip state for GeolocationTooltip
const tooltipVisible = ref(false)
const tooltipGeoData = ref(null)
const tooltipTargetElement = ref(null)

// Form Data
const formData = ref({
  interface_id: null,
  client_name: '',
  client_type: 'laptop',
  user_id: '',
  static_ip: '',
  static_ip_ipv6: '',
  server_networks: '',
  peer_networks: '',
  bypass_networks: '',
  excluded_networks: '',
  persistent_tunnel: true // Default enabled for mobile devices
})

const editFormData = ref({
  client_type: 'laptop',
  user_id: '',
  static_ip: '',
  server_networks: '',
  peer_networks: '',
  persistent_tunnel: true,
  bypass_networks: '',
  excluded_networks: '',
  push_routes: ''
})

// Push Routes Calculator Modal state
const showClientPushRoutesCalculator = ref(false)

// VPN Provider Config (for overlay_providers interfaces)
const providerOvpnFile = ref(null)
const providerOvpnFileName = ref('')
const providerOvpnContent = ref('')
const providerDragOver = ref(false)
const providerConfigFileInput = ref(null)
const showProviderPassword = ref(false)
const providerFormData = ref({
  username: '',
  password: '',
  country_code: '',
  city: '',
  autostart: true
})

const stats = ref({
  total: 0,
  connected: 0,
  disconnected: 0,
  revoked: 0
})

// Peer types from WireGuard system
const peerTypes = getAllPeerTypes()

// Computed
const selectedInterfaceLabel = computed(() => {
  if (!formData.value.interface_id) return 'Select interface...'
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  return iface ? iface.interface_name : 'Select interface...'
})

// Check if selected interface in create modal is overlay_clients
const isCreatingOverlayClient = computed(() => {
  if (!formData.value.interface_id) return false
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  return iface?.interface_role === 'overlay_clients'
})

// Check if selected interface in create modal is overlay_providers (VPN Provider)
// Note: This should not happen anymore since we filter out overlay_providers from dropdown
const isCreatingOverlayProvider = computed(() => {
  if (!formData.value.interface_id) return false
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  return iface?.interface_role === 'overlay_providers'
})

const selectedUserLabel = computed(() => {
  if (!formData.value.user_id) return 'No user assigned'
  const user = users.value.find(u => u.id === formData.value.user_id)
  return user ? (user.display_name || user.email) : 'No user assigned'
})

const editSelectedUserLabel = computed(() => {
  if (!editFormData.value.user_id) return 'No user assigned'
  const user = users.value.find(u => u.id === editFormData.value.user_id)
  return user ? (user.display_name || user.email) : 'No user assigned'
})

// Check if editing client's interface is overlay_clients
const isEditingOverlayClient = computed(() => {
  if (!clientToEdit.value) return false
  const iface = interfaces.value.find(i => i.id === clientToEdit.value.interface_id)
  return iface?.interface_role === 'overlay_clients'
})

// VPN tunnel subnet for create form (used to filter excluded network options)
const createVpnSubnet = computed(() => {
  if (!formData.value.interface_id) return ''
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  return iface?.server_network || ''
})

// VPN tunnel subnet for edit form
const editVpnSubnet = computed(() => {
  if (!clientToEdit.value) return ''
  const iface = interfaces.value.find(i => i.id === clientToEdit.value.interface_id)
  return iface?.server_network || ''
})

// Filtered clients (search + interface + status)
const filteredClients = computed(() => {
  let result = [...clients.value]

  if (clientSearchFilter.value) {
    const search = clientSearchFilter.value.toLowerCase()
    result = result.filter(c =>
      c.client_name?.toLowerCase().includes(search) ||
      c.common_name?.toLowerCase().includes(search) ||
      c.real_address?.toLowerCase().includes(search) ||
      c.virtual_address?.toLowerCase().includes(search) ||
      getInterfaceName(c.interface_id)?.toLowerCase().includes(search)
    )
  }

  if (clientInterfaceFilter.value !== 'all') {
    result = result.filter(c => c.interface_id === clientInterfaceFilter.value)
  }

  if (clientStatusFilter.value !== 'all') {
    if (clientStatusFilter.value === 'connected') {
      result = result.filter(c => c.is_connected)
    } else if (clientStatusFilter.value === 'disconnected') {
      result = result.filter(c => !c.is_connected)
    }
  }

  return result
})

const sortedClients = computed(() => {
  return [...filteredClients.value].sort((a, b) => {
    let valA = a[sortColumn.value]
    let valB = b[sortColumn.value]

    // Handle interface_id sorting by interface name
    if (sortColumn.value === 'interface_id') {
      valA = getInterfaceName(a.interface_id)
      valB = getInterfaceName(b.interface_id)
    }

    // Handle boolean sorting
    if (typeof valA === 'boolean') {
      valA = valA ? 1 : 0
      valB = valB ? 1 : 0
    }

    // Handle string sorting
    if (typeof valA === 'string') {
      valA = valA.toLowerCase()
      valB = valB.toLowerCase()
    }

    if (sortOrder.value === 'asc') {
      return valA > valB ? 1 : valA < valB ? -1 : 0
    } else {
      return valA < valB ? 1 : valA > valB ? -1 : 0
    }
  })
})

const totalPages = computed(() => Math.ceil(sortedClients.value.length / itemsPerPage))

const paginatedClients = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage
  const end = start + itemsPerPage
  return sortedClients.value.slice(start, end)
})

// Connected clients with geolocation data for geo view
const connectedClientsWithGeo = computed(() => {
  return clients.value.filter(client =>
    client.is_connected &&
    client.real_address &&
    getGeoData(client.real_address)
  )
})

// Methods
const sortBy = (column) => {
  if (sortColumn.value === column) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

const getClientTypeLabel = (type) => {
  const peerType = getPeerType(type)
  return peerType.label
}

const getInterfaceName = (interfaceId) => {
  const iface = interfaces.value.find(i => i.id === interfaceId)
  return iface ? iface.interface_name : `Interface #${interfaceId}`
}

const getStatusBadge = (isConnected) => {
  if (isConnected) {
    return 'bg-primary-600/10 text-primary-700 ring-primary-600/20 dark:bg-primary-400/10 dark:text-primary-400 dark:ring-primary-400/30'
  }
  return 'bg-surface-tertiary text-text-secondary ring-border'
}

// Extract IP from address (remove port and CIDR notation)
// Handles both IPv4 (1.2.3.4:port) and IPv6 (2001:db8::1 or [2001:db8::1]:port)
const extractIP = (address) => {
  if (!address) return null
  let ip = address

  // Handle IPv6 with brackets [2001:db8::1]:port
  if (ip.includes('[')) {
    const match = ip.match(/\[([^\]]+)\]/)
    if (match) {
      ip = match[1]
    }
  } else if (ip.includes(':')) {
    // Check if this is IPv6 (multiple colons) or IPv4:port (single colon)
    const colonCount = (ip.match(/:/g) || []).length
    if (colonCount === 1) {
      // IPv4 with port: 1.2.3.4:1234
      ip = ip.split(':')[0]
    }
    // else: IPv6 without brackets, keep as is
  }

  // Remove CIDR notation (e.g., /32 or /128)
  ip = ip.split('/')[0]
  return ip
}

// Truncate long IPv6 endpoints for display, preserving full address in tooltip
// IPv6 addresses can be up to 45 chars with port: [2001:db8::1]:1234
const truncateEndpoint = (endpoint, maxLength = 24) => {
  if (!endpoint) return '-'
  if (endpoint.length <= maxLength) return endpoint
  // Show first 12 and last 8 chars with ellipsis
  return endpoint.substring(0, 12) + '...' + endpoint.substring(endpoint.length - 8)
}

const getGeoData = (endpoint) => {
  if (!endpoint) return null
  const ip = extractIP(endpoint)
  if (!ip) return null
  return geoDataCache.value[ip] || null
}

// Geo view click handlers
const handleGeoClientClick = (client) => {
  // Could navigate to client details or show a modal
}

const handleGeoInterfaceClick = (iface) => {
  // Could navigate to interface details or show a modal
}

// Geolocation tooltip handlers
const showTooltip = (event, endpoint) => {
  const geoData = getGeoData(endpoint)
  if (!geoData) return

  tooltipGeoData.value = geoData
  tooltipTargetElement.value = event.currentTarget
  tooltipVisible.value = true
}

// Show tooltip for exit point - uses cached geo data just like client tooltips
const showExitTooltip = (event, exit) => {
  // Get the IP address (prefer server_ip, fallback to server_hostname)
  const exitIp = exit.server_ip || exit.server_hostname

  // Try to get cached geo data from geolocation lookup
  const cachedGeoData = exitIp ? geoDataCache.value[exitIp] : null

  // If we have cached geo data, use it directly (includes map coordinates)
  if (cachedGeoData) {
    tooltipGeoData.value = cachedGeoData
    tooltipTargetElement.value = event.currentTarget
    tooltipVisible.value = true
    return
  }

  // Fallback: Build geo data from exit properties if no cache available
  if (!exit.country_code) return

  tooltipGeoData.value = {
    ip: exitIp || '',
    country_code: exit.country_code,
    country: exit.country_name || getCountryName(exit.country_code) || exit.country_code,
    city: exit.city || '',
    region: exit.region || '',
    organization: exit.provider_name || '',
    latitude: null,
    longitude: null
  }
  tooltipTargetElement.value = event.currentTarget
  tooltipVisible.value = true
}

// Helper to get country name from code
const getCountryName = (code) => {
  const countries = {
    'AT': 'Austria', 'AU': 'Australia', 'BE': 'Belgium', 'BR': 'Brazil', 'CA': 'Canada',
    'CH': 'Switzerland', 'CZ': 'Czech Republic', 'DE': 'Germany', 'DK': 'Denmark', 'ES': 'Spain',
    'FI': 'Finland', 'FR': 'France', 'GB': 'United Kingdom', 'HK': 'Hong Kong', 'HU': 'Hungary',
    'IE': 'Ireland', 'IT': 'Italy', 'JP': 'Japan', 'KR': 'South Korea', 'LU': 'Luxembourg',
    'NL': 'Netherlands', 'NO': 'Norway', 'NZ': 'New Zealand', 'PL': 'Poland', 'PT': 'Portugal',
    'RO': 'Romania', 'SE': 'Sweden', 'SG': 'Singapore', 'US': 'United States', 'ZA': 'South Africa'
  }
  return countries[code?.toUpperCase()] || null
}

const hideTooltip = () => {
  tooltipVisible.value = false
  tooltipGeoData.value = null
  tooltipTargetElement.value = null
}

// Select interface from dropdown (used in new modal structure)
const selectInterface = (iface) => {
  formData.value.interface_id = iface.id
  onInterfaceChange()
}

const onInterfaceChange = async () => {
  // Calculate network info and suggested IP when interface changes
  calculateNetworkInfo()
  // Load templates for selected interface
  await loadTemplatesForInterface()
}

// Calculate network info from selected interface
const calculateNetworkInfo = () => {
  selectedInterfaceNetwork.value = null
  selectedInterfaceNetworkIPv6.value = null
  suggestedIP.value = ''
  suggestedIPv6.value = ''

  if (!formData.value.interface_id) return

  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)
  if (!iface || !iface.server_network) return

  // Parse IPv4 server_network (format: 10.8.0.254/24)
  const networkInfo = parseNetworkCIDR(iface.server_network)
  if (networkInfo) {
    selectedInterfaceNetwork.value = networkInfo

    // Calculate next free IP
    const usedIPs = getUsedIPsForInterface(formData.value.interface_id)
    const nextFree = findNextFreeIP(networkInfo, usedIPs)
    if (nextFree) {
      suggestedIP.value = nextFree
      formData.value.static_ip = nextFree
    }
  }

  // Parse IPv6 if available
  if (iface.server_network_ipv6) {
    selectedInterfaceNetworkIPv6.value = iface.server_network_ipv6
    // Extract prefix and suggest next IPv6
    const ipv6Parts = iface.server_network_ipv6.split('/')
    if (ipv6Parts.length === 2) {
      const baseIPv6 = ipv6Parts[0]
      // Simple suggestion: increment last segment
      const usedIPv6s = getUsedIPv6sForInterface(formData.value.interface_id)
      const nextFreeIPv6 = findNextFreeIPv6(baseIPv6, usedIPv6s)
      if (nextFreeIPv6) {
        suggestedIPv6.value = nextFreeIPv6
        formData.value.static_ip_ipv6 = nextFreeIPv6
      }
    }
  }
}

// Parse CIDR notation and return network info
const parseNetworkCIDR = (cidr) => {
  if (!cidr) return null

  const match = cidr.match(/^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})\/(\d{1,2})$/)
  if (!match) return null

  const octets = [parseInt(match[1]), parseInt(match[2]), parseInt(match[3]), parseInt(match[4])]
  const prefix = parseInt(match[5])

  if (octets.some(o => o < 0 || o > 255) || prefix < 8 || prefix > 30) return null

  const interfaceIP = octets.join('.')
  const mask = ~((1 << (32 - prefix)) - 1) >>> 0
  const ipInt = (octets[0] << 24) + (octets[1] << 16) + (octets[2] << 8) + octets[3]
  const networkInt = (ipInt & mask) >>> 0
  const broadcastInt = (networkInt | ~mask) >>> 0

  const networkIP = formatIPInt(networkInt)
  const firstHost = networkInt + 1
  const lastHost = broadcastInt - 1
  const interfaceIPInt = ipInt >>> 0

  // Calculate client range excluding interface IP
  let clientRange = ''
  if (interfaceIPInt === firstHost) {
    clientRange = `${formatIPInt(firstHost + 1)} - ${formatIPInt(lastHost)}`
  } else if (interfaceIPInt === lastHost) {
    clientRange = `${formatIPInt(firstHost)} - ${formatIPInt(lastHost - 1)}`
  } else {
    clientRange = `${formatIPInt(firstHost)} - ${formatIPInt(lastHost)}`
  }

  return {
    network: `${networkIP}/${prefix}`,
    interfaceIP,
    interfaceIPInt,
    firstHost,
    lastHost,
    clientRange,
    prefix
  }
}

// Format IP integer to string
const formatIPInt = (int) => [
  (int >>> 24) & 255,
  (int >>> 16) & 255,
  (int >>> 8) & 255,
  int & 255
].join('.')

// Parse IP string to integer
const parseIPToInt = (ip) => {
  const parts = ip.split('.').map(Number)
  if (parts.length !== 4 || parts.some(isNaN)) return null
  return (parts[0] << 24) + (parts[1] << 16) + (parts[2] << 8) + parts[3]
}

// Get list of used IPs for an interface
const getUsedIPsForInterface = (interfaceId) => {
  const used = new Set()
  clients.value
    .filter(c => c.interface_id === interfaceId)
    .forEach(c => {
      if (c.assigned_ip) used.add(c.assigned_ip)
      if (c.static_ip) used.add(c.static_ip)
    })
  return used
}

// Get list of used IPv6s for an interface
const getUsedIPv6sForInterface = (interfaceId) => {
  const used = new Set()
  clients.value
    .filter(c => c.interface_id === interfaceId)
    .forEach(c => {
      if (c.assigned_ip_ipv6) used.add(c.assigned_ip_ipv6)
      if (c.static_ip_ipv6) used.add(c.static_ip_ipv6)
    })
  return used
}

// Find next free IP in range
const findNextFreeIP = (networkInfo, usedIPs) => {
  if (!networkInfo) return null

  const { interfaceIPInt, firstHost, lastHost } = networkInfo

  // Start from firstHost, skip interface IP
  for (let ip = firstHost; ip <= lastHost; ip++) {
    if (ip === interfaceIPInt) continue
    const ipStr = formatIPInt(ip)
    if (!usedIPs.has(ipStr)) {
      return ipStr
    }
  }
  return null
}

// Find next free IPv6 (simplified - just increment last segment)
const findNextFreeIPv6 = (baseIPv6, usedIPv6s) => {
  // Parse base IPv6 and find next available
  // Simplified: assume format like fd00:vpn::X
  const parts = baseIPv6.split('::')
  if (parts.length !== 2) return null

  const prefix = parts[0]
  const lastPart = parts[1] || '0'

  // Try incrementing from 2 (1 is usually the server)
  for (let i = 2; i < 65535; i++) {
    const candidate = `${prefix}::${i.toString(16)}`
    if (!usedIPv6s.has(candidate)) {
      return candidate
    }
  }
  return null
}

// Validate IPv6 input
const validateStaticIPv6 = () => {
  const ip = formData.value.static_ip_ipv6
  staticIPv6Error.value = ''

  if (!ip) return true

  // Basic IPv6 validation
  if (!ip.includes(':')) {
    staticIPv6Error.value = 'Invalid IPv6 format'
    return false
  }

  return true
}

// Validation Functions
const validateClientName = () => {
  const name = formData.value.client_name
  clientNameError.value = ''

  if (!name) {
    return true // Empty is handled by required attribute
  }

  if (name.length < 3) {
    clientNameError.value = 'Client name must be at least 3 characters'
    return false
  }

  if (name.length > 64) {
    clientNameError.value = 'Client name must be at most 64 characters'
    return false
  }

  // Only allow alphanumeric, hyphens, and underscores (namespace-safe)
  const validPattern = /^[a-zA-Z0-9][a-zA-Z0-9_-]*$/
  if (!validPattern.test(name)) {
    clientNameError.value = 'Client name can only contain letters, numbers, hyphens, and underscores. Must start with a letter or number.'
    return false
  }

  // Detect placeholder patterns - client names are used for namespace naming
  const placeholderPattern = /^(insert|your|placeholder|example|xxx|replace|todo|fixme|change_me|edit_this|test|client|user|name)$/i
  if (placeholderPattern.test(name)) {
    clientNameError.value = 'Please provide a meaningful client name (not a placeholder)'
    return false
  }

  return true
}

const validateStaticIP = () => {
  const ip = formData.value.static_ip
  staticIPError.value = ''

  if (!ip) {
    return true // Empty is allowed (auto-assign)
  }

  // Basic IPv4 validation
  const ipv4Pattern = /^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})$/
  const match = ip.match(ipv4Pattern)

  if (!match) {
    staticIPError.value = 'Invalid IPv4 address format (e.g., 10.8.0.10)'
    return false
  }

  // Check each octet is valid
  for (let i = 1; i <= 4; i++) {
    const octet = parseInt(match[i], 10)
    if (octet < 0 || octet > 255) {
      staticIPError.value = 'Each IP octet must be between 0 and 255'
      return false
    }
  }

  return true
}

const validateEditStaticIP = () => {
  const ip = editFormData.value.static_ip
  editStaticIPError.value = ''

  if (!ip) {
    return true
  }

  const ipv4Pattern = /^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})$/
  const match = ip.match(ipv4Pattern)

  if (!match) {
    editStaticIPError.value = 'Invalid IPv4 address format (e.g., 10.8.0.10)'
    return false
  }

  for (let i = 1; i <= 4; i++) {
    const octet = parseInt(match[i], 10)
    if (octet < 0 || octet > 255) {
      editStaticIPError.value = 'Each IP octet must be between 0 and 255'
      return false
    }
  }

  return true
}

// Fetch geo data for all client endpoints
const fetchGeoDataForClients = async () => {
  // Get all unique IPs from connected clients
  const ips = clients.value
    .filter(c => c.real_address)
    .map(c => extractIP(c.real_address))
    .filter(ip => ip !== null)

  if (ips.length === 0) return

  // Check geolocation availability
  await checkGeolocationStatus()
  if (!geolocationAvailable.value) return

  // Batch lookup all IPs
  const results = await batchLookupIPs(ips)

  // Convert Map to object for geoDataCache
  const cacheObj = {}
  results.forEach((data, ip) => {
    cacheObj[ip] = data
  })
  geoDataCache.value = { ...geoDataCache.value, ...cacheObj }
}

// Data Loading
const loadClients = async () => {
  try {
    loading.value = true
    const response = await getOpenVPNClients()

    if (response && response.clients) {
      clients.value = response.clients || []
      stats.value.total = response.total || clients.value.length

      // Calculate stats
      stats.value.connected = clients.value.filter(c => c.is_connected).length
      stats.value.disconnected = clients.value.filter(c => !c.is_connected && !c.certificate_revoked).length
      stats.value.revoked = clients.value.filter(c => c.certificate_revoked).length

      // Fetch geo data for client endpoints
      await fetchGeoDataForClients()
    }
  } catch (error) {
    console.error('Failed to load OpenVPN clients:', error)
  } finally {
    loading.value = false
  }
}

const loadInterfaces = async () => {
  try {
    const response = await getOpenVPNInterfaces()
    if (response && response.interfaces) {
      interfaces.value = response.interfaces.filter(i => i.interface_type === 'server')
    }
  } catch (error) {
    console.error('Failed to load OpenVPN interfaces:', error)
  }
}

const loadUsers = async () => {
  try {
    loadingUsers.value = true
    const response = await apiRequest('/api/v1/users')
    if (response && response.users) {
      users.value = response.users.filter(u => u.is_active !== false)
    }
  } catch (error) {
    console.error('Failed to load users:', error)
  } finally {
    loadingUsers.value = false
  }
}

// Template Functions
const loadAllTemplates = async () => {
  loadingTemplates.value = true
  try {
    const response = await listClientTemplates()
    const templates = response.data || []
    availableTemplates.value = templates
    allClientTemplates.value = templates // For badge count
  } catch (error) {
    console.error('Failed to load all templates:', error)
    availableTemplates.value = []
    allClientTemplates.value = []
  } finally {
    loadingTemplates.value = false
  }
}

const loadTemplatesForInterface = async () => {
  if (!formData.value.interface_id) {
    availableTemplates.value = []
    return
  }

  loadingTemplates.value = true
  try {
    const response = await listTemplatesByInterface(formData.value.interface_id)
    availableTemplates.value = response.data || []
  } catch (error) {
    console.error('Failed to load templates:', error)
    availableTemplates.value = []
  } finally {
    loadingTemplates.value = false
  }
}

const applyTemplate = (template) => {
  selectedTemplateId.value = template.id

  // Apply interface from template
  if (template.interface_id) {
    formData.value.interface_id = template.interface_id
    onInterfaceChange()
  }

  // Apply template values to form
  if (template.client_type) {
    formData.value.client_type = template.client_type
  }

  // Apply network settings (push_routes = server networks, iroute = peer networks)
  if (template.push_routes?.length > 0) {
    formData.value.server_networks = template.push_routes.join(', ')
  }
  if (template.iroute?.length > 0) {
    formData.value.peer_networks = template.iroute.join(', ')
  }

  // Apply bypass networks if present
  if (template.bypass_networks?.length > 0) {
    formData.value.bypass_networks = template.bypass_networks.join(', ')
  }

  // Apply VPN Provider defaults (username/password) if present
  if (template.default_username) {
    providerFormData.value.username = template.default_username
  }
  if (template.default_password) {
    providerFormData.value.password = template.default_password
  }

  // Exit template-first mode after applying
  if (templateFirstMode.value) {
    templateFirstMode.value = false
  }

  toast.success(`Template "${template.template_name}" applied`)
}

const clearTemplate = () => {
  selectedTemplateId.value = null
  // Reset form to defaults (except interface and client name)
  formData.value.client_type = 'other'
  formData.value.server_networks = ''
  formData.value.peer_networks = ''
  formData.value.bypass_networks = ''
}

// Create Modal
const openCreateModal = async () => {
  templateFirstMode.value = false
  selectedTemplateId.value = null
  availableTemplates.value = []
  await Promise.all([loadInterfaces(), loadUsers()])
  showCreateModal.value = true
}

const openCreateFromTemplate = async () => {
  templateFirstMode.value = true
  selectedTemplateId.value = null
  availableTemplates.value = []
  await Promise.all([loadInterfaces(), loadUsers(), loadAllTemplates()])
  showCreateModal.value = true
}

const closeCreateModal = () => {
  showCreateModal.value = false
  clientNameError.value = ''
  staticIPError.value = ''
  staticIPv6Error.value = ''
  selectedInterfaceNetwork.value = null
  selectedInterfaceNetworkIPv6.value = null
  suggestedIP.value = ''
  suggestedIPv6.value = ''
  // Reset template state
  availableTemplates.value = []
  selectedTemplateId.value = null
  templateFirstMode.value = false
  formData.value = {
    interface_id: null,
    client_name: '',
    client_type: 'laptop',
    user_id: '',
    static_ip: '',
    static_ip_ipv6: '',
    server_networks: '',
    peer_networks: '',
    bypass_networks: '',
    excluded_networks: '',
    persistent_tunnel: true
  }
  // Reset provider config
  providerOvpnFile.value = null
  providerOvpnFileName.value = ''
  providerOvpnContent.value = ''
  showProviderPassword.value = false
  providerFormData.value = {
    username: '',
    password: '',
    country_code: '',
    city: '',
    autostart: true
  }
}

// Handle .ovpn file upload for VPN Provider
const handleProviderOvpnUpload = (event) => {
  const file = event.target.files?.[0]
  if (file) {
    processProviderOvpnFile(file)
  }
}

// Handle drag & drop for .ovpn file
const handleProviderOvpnDrop = (event) => {
  providerDragOver.value = false
  const file = event.dataTransfer?.files?.[0]
  if (file && file.name.endsWith('.ovpn')) {
    processProviderOvpnFile(file)
  } else {
    toast.error('Please drop a valid .ovpn file')
  }
}

// Process the .ovpn file
const processProviderOvpnFile = (file) => {
  providerOvpnFile.value = file
  providerOvpnFileName.value = file.name

  const reader = new FileReader()
  reader.onload = (e) => {
    const content = e.target?.result
    providerOvpnContent.value = content

    // Try to extract country code from filename (e.g., "mullvad-de1.ovpn" -> "DE")
    const match = file.name.match(/[-_]([a-z]{2})\d*\.ovpn$/i)
    if (match && !providerFormData.value.country_code) {
      providerFormData.value.country_code = match[1].toUpperCase()
    }

    // Auto-generate client name from filename
    if (!formData.value.client_name) {
      const baseName = file.name.replace('.ovpn', '').replace(/[^a-zA-Z0-9-_]/g, '-')
      formData.value.client_name = baseName
    }
  }
  reader.readAsText(file)
}

const submitCreate = async () => {
  if (!formData.value.interface_id) {
    toast.error('Please select an interface')
    return
  }

  // Validate inputs
  if (!validateClientName()) {
    toast.error(clientNameError.value)
    return
  }

  if (!formData.value.client_name || formData.value.client_name.length < 3) {
    toast.error('Client name is required (minimum 3 characters)')
    return
  }

  try {
    creating.value = true

    // =====================================================================
    // OVERLAY PROVIDERS: Create Exit Point (with namespace, veth, OpenVPN)
    // =====================================================================
    if (isCreatingOverlayProvider.value) {
      await submitCreateOverlayExit()
      return
    }

    // =====================================================================
    // STANDARD CLIENTS: Create normal OpenVPN client
    // =====================================================================
    if (!validateStaticIP()) {
      toast.error(staticIPError.value)
      return
    }

    const payload = {
      client_name: formData.value.client_name,
      client_type: formData.value.client_type,
      user_id: formData.value.user_id || undefined,
      static_ip: formData.value.static_ip || undefined,
      static_ip_ipv6: formData.value.static_ip_ipv6 || undefined,
      persistent_tunnel: formData.value.persistent_tunnel,
      push_routes: formData.value.server_networks
        ? formData.value.server_networks.split(',').map(n => n.trim()).filter(n => n)
        : [],
      iroutes: formData.value.peer_networks
        ? formData.value.peer_networks.split(',').map(n => n.trim()).filter(n => n)
        : []
    }

    const clientName = formData.value.client_name
    const response = await createOpenVPNClient(formData.value.interface_id, payload)

    // Save bypass networks for overlay_clients interfaces
    if (isCreatingOverlayClient.value && formData.value.bypass_networks) {
      const bypassNetworks = formData.value.bypass_networks
        .split(',')
        .map(n => n.trim())
        .filter(n => n)

      const createdClient = response?.data || response
      const clientId = createdClient?.id || createdClient?.client_id

      if (clientId && bypassNetworks.length > 0) {
        for (const network of bypassNetworks) {
          try {
            await addPeerBypassNetwork(clientId, network)
          } catch (error) {
            console.error('Failed to add bypass network:', network, error)
          }
        }
      }
    }

    // Save excluded networks (for all OpenVPN clients)
    if (formData.value.excluded_networks) {
      const excludedNetworks = formData.value.excluded_networks
        .split(',')
        .map(n => n.trim())
        .filter(n => n)

      const createdClient = response?.data || response
      const clientId = createdClient?.id || createdClient?.client_id

      if (clientId && excludedNetworks.length > 0) {
        for (const network of excludedNetworks) {
          try {
            await addPeerExcludedNetwork(clientId, network)
          } catch (error) {
            console.error('Failed to add excluded network:', network, error)
          }
        }
      }
    }

    await loadClients()
    closeCreateModal()
    toast.success(`Client "${clientName}" created successfully`)
  } catch (error) {
    console.error('Failed to create OpenVPN client:', error)
    toast.error('Failed to create client: ' + (error.message || 'Unknown error'))
  } finally {
    creating.value = false
  }
}

// Create Overlay Exit Point for VPN Provider interfaces
const submitCreateOverlayExit = async () => {
  const exitName = formData.value.client_name
  const iface = interfaces.value.find(i => i.id === formData.value.interface_id)

  if (!iface?.agent_id) {
    toast.error('Interface has no agent assigned')
    creating.value = false
    return
  }

  // Validate .ovpn file is uploaded
  if (!providerOvpnContent.value) {
    toast.error('Please upload a .ovpn configuration file')
    creating.value = false
    return
  }

  try {
    // Parse .ovpn file to extract required data
    const ovpnConfig = parseOvpnConfig(providerOvpnContent.value)

    if (!ovpnConfig.remote_host) {
      toast.error('Could not extract remote host from .ovpn file')
      creating.value = false
      return
    }

    // Step 1: Get or create provider for this agent
    let providerId = null
    const existingProviders = await openvpnOverlayApi.getProviders(iface.agent_id)
    // Backend returns {"providers": [...], "total": N}
    const providers = existingProviders?.providers || existingProviders?.data?.providers || []

    if (Array.isArray(providers) && providers.length > 0) {
      // Use first existing provider for this agent
      providerId = providers[0].id
    } else {
      // Create new provider with CA and auth from .ovpn
      const providerData = {
        name: iface.interface_name + ' Provider',
        provider_type: 'commercial',
        auth_type: ovpnConfig.auth_type || 'userpass',
        ca_certificate: ovpnConfig.ca_certificate || '',
        tls_auth_key: ovpnConfig.tls_auth_key || undefined,
        tls_auth_direction: ovpnConfig.tls_auth_direction,
        tls_crypt_key: ovpnConfig.tls_crypt_key || undefined,
        default_port: ovpnConfig.remote_port || 1194,
        default_protocol: ovpnConfig.protocol || 'udp',
        default_cipher: ovpnConfig.cipher || 'AES-256-GCM'
      }

      // Add auth credentials if provided
      if (providerFormData.value.username) {
        providerData.username = providerFormData.value.username
        providerData.password = providerFormData.value.password
      }

      const newProvider = await openvpnOverlayApi.createProvider(iface.agent_id, providerData)
      providerId = newProvider?.data?.id || newProvider?.id
    }

    if (!providerId) {
      toast.error('Failed to get or create provider')
      creating.value = false
      return
    }

    // Step 2: Create the exit point
    const exitData = {
      provider_id: providerId,
      exit_name: exitName,
      remote_host: ovpnConfig.remote_host,
      remote_port: ovpnConfig.remote_port || 1194,
      protocol: ovpnConfig.protocol || 'udp',
      country_code: providerFormData.value.country_code || 'XX',
      city: providerFormData.value.city || undefined,
      autostart: providerFormData.value.autostart,
      extra_config: ovpnConfig.extra_config || undefined
    }

    // Add per-exit auth credentials if different from provider
    if (providerFormData.value.username) {
      exitData.auth_username = providerFormData.value.username
      exitData.auth_password = providerFormData.value.password
    }

    const exitResult = await openvpnOverlayApi.createExit(exitData)
    const exitId = exitResult?.data?.id || exitResult?.id

    if (!exitId) {
      toast.error('Failed to create exit point')
      creating.value = false
      return
    }

    // Step 3: Activate the exit (creates namespace, starts OpenVPN)
    toast.info(`Activating exit point "${exitName}"...`)
    try {
      await openvpnOverlayApi.activateExit(exitId)
      toast.success(`Exit point "${exitName}" created and activated!`)
    } catch (activateError) {
      console.error('Activation failed:', activateError)
      toast.warning(`Exit "${exitName}" created but activation failed. You can activate it manually.`)
    }

    // Refresh both clients and exit points to show the new exit
    await loadClients()
    await loadExitPoints()
    closeCreateModal()
  } catch (error) {
    console.error('Failed to create overlay exit:', error)
    toast.error('Failed to create exit: ' + (error.message || 'Unknown error'))
  } finally {
    creating.value = false
  }
}

// Parse .ovpn configuration file
const parseOvpnConfig = (content) => {
  const config = {
    remote_host: null,
    remote_port: 1194,
    protocol: 'udp',
    ca_certificate: null,
    tls_auth_key: null,
    tls_auth_direction: null,
    tls_crypt_key: null,
    cipher: null,
    auth_type: 'userpass',
    extra_config: ''
  }

  const lines = content.split('\n')
  let inCa = false, inTlsAuth = false, inTlsCrypt = false
  let caLines = [], tlsAuthLines = [], tlsCryptLines = []

  for (const line of lines) {
    const trimmed = line.trim()

    // Parse remote host
    const remoteMatch = trimmed.match(/^remote\s+(\S+)(?:\s+(\d+))?(?:\s+(udp|tcp))?/)
    if (remoteMatch) {
      config.remote_host = remoteMatch[1]
      if (remoteMatch[2]) config.remote_port = parseInt(remoteMatch[2])
      if (remoteMatch[3]) config.protocol = remoteMatch[3]
      continue
    }

    // Parse protocol
    if (trimmed.startsWith('proto ')) {
      config.protocol = trimmed.split(' ')[1]?.replace('4', '').replace('6', '') || 'udp'
      continue
    }

    // Parse cipher
    if (trimmed.startsWith('cipher ')) {
      config.cipher = trimmed.split(' ')[1]
      continue
    }

    // Parse CA certificate
    if (trimmed === '<ca>') { inCa = true; continue }
    if (trimmed === '</ca>') { inCa = false; config.ca_certificate = caLines.join('\n'); continue }
    if (inCa) { caLines.push(line); continue }

    // Parse TLS auth key
    if (trimmed === '<tls-auth>') { inTlsAuth = true; continue }
    if (trimmed === '</tls-auth>') { inTlsAuth = false; config.tls_auth_key = tlsAuthLines.join('\n'); continue }
    if (inTlsAuth) { tlsAuthLines.push(line); continue }

    // Parse TLS crypt key
    if (trimmed === '<tls-crypt>') { inTlsCrypt = true; continue }
    if (trimmed === '</tls-crypt>') { inTlsCrypt = false; config.tls_crypt_key = tlsCryptLines.join('\n'); continue }
    if (inTlsCrypt) { tlsCryptLines.push(line); continue }

    // Parse key-direction
    if (trimmed.startsWith('key-direction ')) {
      config.tls_auth_direction = parseInt(trimmed.split(' ')[1])
      continue
    }
  }

  return config
}

// Edit Modal
const openEditModal = async (client) => {
  await loadUsers()
  clientToEdit.value = client

  // Check if this is an overlay_clients interface
  const iface = interfaces.value.find(i => i.id === client.interface_id)
  const isOverlay = iface?.interface_role === 'overlay_clients'

  editFormData.value = {
    client_name: client.client_name || '',
    client_type: client.client_type || 'laptop',
    user_id: client.user_id || '',
    static_ip: client.static_ip || client.assigned_ip || '',
    server_networks: (client.push_routes || []).join(', '),
    peer_networks: (client.iroutes || []).join(', '),
    persistent_tunnel: client.persistent_tunnel !== false, // Default to true if undefined
    bypass_networks: '',
    excluded_networks: '',
    // Show push_routes in multi-line format for all client types
    push_routes: (client.push_routes || []).join('\n')
  }

  // Load bypass networks for overlay_clients interfaces
  if (isOverlay) {
    try {
      const bypassData = await listPeerBypassNetworks(client.id)
      if (bypassData && bypassData.networks && bypassData.networks.length > 0) {
        editFormData.value.bypass_networks = bypassData.networks.map(n => n.network).join(', ')
      }
    } catch (error) {
      console.error('Failed to load bypass networks:', error)
    }
  }

  // Load excluded networks (for all OpenVPN clients)
  try {
    const excludedData = await listPeerExcludedNetworks(client.id)
    if (excludedData && excludedData.networks && excludedData.networks.length > 0) {
      editFormData.value.excluded_networks = excludedData.networks.map(n => n.network).join(', ')
    }
  } catch (error) {
    console.error('Failed to load excluded networks:', error)
  }

  showEditModal.value = true
}

const closeEditModal = () => {
  showEditModal.value = false
  clientToEdit.value = null
  editStaticIPError.value = ''
}

// Handle Dialog close event - only close if calculator is not open
const handleEditDialogClose = () => {
  if (!showClientPushRoutesCalculator.value) {
    closeEditModal()
  }
}

// Apply calculated push routes from the calculator modal
const applyClientPushRoutes = (routes) => {
  editFormData.value.push_routes = routes
  showClientPushRoutesCalculator.value = false
}

// Apply excluded networks (net_gateway) from the calculator modal
const applyClientExcludedNetworks = (excluded) => {
  editFormData.value.excluded_networks = excluded
}

const submitEdit = async () => {
  if (!clientToEdit.value) return

  // Validate static IP
  if (!validateEditStaticIP()) {
    toast.error(editStaticIPError.value)
    return
  }

  try {
    saving.value = true

    // Check if this is an overlay_clients interface
    const iface = interfaces.value.find(i => i.id === clientToEdit.value.interface_id)
    const isOverlay = iface?.interface_role === 'overlay_clients'

    // Use push_routes field (newline-separated) for all client types
    // Fall back to server_networks (comma-separated) for backwards compatibility
    let pushRoutesArray = []
    if (editFormData.value.push_routes) {
      pushRoutesArray = editFormData.value.push_routes.split(/[\n,]/).map(n => n.trim()).filter(n => n)
    } else if (editFormData.value.server_networks) {
      pushRoutesArray = editFormData.value.server_networks.split(',').map(n => n.trim()).filter(n => n)
    }

    const payload = {
      client_name: editFormData.value.client_name || clientToEdit.value.client_name,
      client_type: editFormData.value.client_type,
      user_id: editFormData.value.user_id || undefined,
      static_ip: editFormData.value.static_ip || undefined,
      persistent_tunnel: editFormData.value.persistent_tunnel,
      push_routes: pushRoutesArray,
      iroutes: editFormData.value.peer_networks
        ? editFormData.value.peer_networks.split(',').map(n => n.trim()).filter(n => n)
        : []
    }

    const clientName = clientToEdit.value.client_name
    await updateOpenVPNClient(clientToEdit.value.id, payload)

    // Handle bypass networks for overlay_clients interfaces
    if (iface?.interface_role === 'overlay_clients') {
      try {
        // Get existing bypass networks
        const existingData = await listPeerBypassNetworks(clientToEdit.value.id)
        const existingNetworks = existingData?.networks || []

        // Parse new bypass networks from form
        const newNetworks = editFormData.value.bypass_networks
          ? editFormData.value.bypass_networks.split(',').map(n => n.trim()).filter(n => n)
          : []

        // Delete networks that are no longer in the list
        for (const existing of existingNetworks) {
          if (!newNetworks.includes(existing.network)) {
            await deletePeerBypassNetwork(clientToEdit.value.id, existing.network)
          }
        }

        // Add networks that are new
        const existingNetworkCidrs = existingNetworks.map(n => n.network)
        for (const network of newNetworks) {
          if (!existingNetworkCidrs.includes(network)) {
            await addPeerBypassNetwork(clientToEdit.value.id, network)
          }
        }
      } catch (error) {
        console.error('Failed to update bypass networks:', error)
      }
    }

    // Handle excluded networks (client-side local routing) for ALL OpenVPN clients
    try {
      const existingExclData = await listPeerExcludedNetworks(clientToEdit.value.id)
      const existingExclNetworks = existingExclData?.networks || []

      const newExclNetworks = editFormData.value.excluded_networks
        ? editFormData.value.excluded_networks.split(',').map(n => n.trim()).filter(n => n)
        : []

      // Delete networks that are no longer in the list
      for (const existing of existingExclNetworks) {
        if (!newExclNetworks.includes(existing.network)) {
          await deletePeerExcludedNetwork(clientToEdit.value.id, existing.network)
        }
      }

      // Add networks that are new
      const existingExclCidrs = existingExclNetworks.map(n => n.network)
      for (const network of newExclNetworks) {
        if (!existingExclCidrs.includes(network)) {
          await addPeerExcludedNetwork(clientToEdit.value.id, network)
        }
      }
    } catch (error) {
      console.error('Failed to update excluded networks:', error)
    }

    await loadClients()
    closeEditModal()
    toast.success(`Client "${clientName}" updated successfully`)
  } catch (error) {
    console.error('Failed to update OpenVPN client:', error)
    toast.error('Failed to update client: ' + (error.message || 'Unknown error'))
  } finally {
    saving.value = false
  }
}

// Delete Modal
const openDeleteModal = (client) => {
  clientToDelete.value = client
  showDeleteModal.value = true
}

const closeDeleteModal = () => {
  showDeleteModal.value = false
  clientToDelete.value = null
}

const confirmDelete = async () => {
  if (!clientToDelete.value) return

  const clientName = clientToDelete.value.client_name
  try {
    deleting.value = true
    await deleteOpenVPNClient(clientToDelete.value.id)
    await loadClients()
    closeDeleteModal()
    toast.success(`Client "${clientName}" deleted successfully`)
  } catch (error) {
    console.error('Failed to delete OpenVPN client:', error)
    closeDeleteModal()
    toast.error('Failed to delete client: ' + (error.message || 'Unknown error'))
  } finally {
    deleting.value = false
  }
}

// Check if a client is on an overlay_clients interface
const isOverlayClient = (client) => {
  if (!client?.interface_id) return false
  const iface = interfaces.value.find(i => i.id === client.interface_id)
  return iface?.interface_role === 'overlay_clients'
}

// Open VPN Exit Routing configuration modal
const openRoutingConfig = (client) => {
  // Transform OpenVPN client to peer-like structure for PeerRoutingConfig
  selectedClientForRouting.value = {
    id: client.id,
    peer_name: client.client_name || client.certificate_cn,
    peer_type: 'openvpn_client',
    interface_id: client.interface_id,
    is_connected: client.is_connected,
    // Mark as OpenVPN client for the routing component
    is_openvpn_client: true,
    openvpn_client_id: client.id
  }
  // Get the overlay_provider_interface_id from the client's OpenVPN interface
  // This is the WireGuard interface that provides VPN exits for this overlay
  const clientInterface = interfaces.value.find(i => i.id === client.interface_id)
  overlayProviderInterfaceId.value = clientInterface?.overlay_provider_interface_id || null
  showRoutingModal.value = true
}

const closeRoutingConfig = () => {
  showRoutingModal.value = false
  selectedClientForRouting.value = null
}

const handleRoutingConfigSaved = (data) => {
  closeRoutingConfig()
  toast.success('VPN Exit Routing updated successfully')
  // Reload clients to reflect any changes
  loadClients()
}

// Download Config
const downloadConfig = async (client) => {
  try {
    const config = await downloadOpenVPNClientConfig(client.id)

    // Create blob and download
    const blob = new Blob([config], { type: 'application/x-openvpn-profile' })
    const url = window.URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${client.client_name}.ovpn`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    window.URL.revokeObjectURL(url)
    toast.success(`Configuration downloaded: ${client.client_name}.ovpn`)
  } catch (error) {
    console.error('Failed to download config:', error)
    toast.error('Failed to download config: ' + (error.message || 'Unknown error'))
  }
}

// View Config Modal
const viewConfig = async (client) => {
  try {
    configViewClient.value = client
    configViewContent.value = 'Loading...'
    configCopied.value = false
    showConfigModal.value = true

    const config = await downloadOpenVPNClientConfig(client.id)
    configViewContent.value = config
  } catch (error) {
    console.error('Failed to load config:', error)
    configViewContent.value = 'Error loading configuration: ' + (error.message || 'Unknown error')
  }
}

const closeConfigModal = () => {
  showConfigModal.value = false
  configViewClient.value = null
  configViewContent.value = ''
  configCopied.value = false
}

const copyConfigToClipboard = async () => {
  try {
    // Try modern clipboard API first
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(configViewContent.value)
    } else {
      // Fallback for HTTP (development)
      const textArea = document.createElement('textarea')
      textArea.value = configViewContent.value
      textArea.style.position = 'fixed'
      textArea.style.left = '-999999px'
      textArea.style.top = '-999999px'
      document.body.appendChild(textArea)
      textArea.focus()
      textArea.select()
      document.execCommand('copy')
      textArea.remove()
    }
    configCopied.value = true
    toast.success('Configuration copied to clipboard')
    setTimeout(() => {
      configCopied.value = false
    }, 2000)
  } catch (error) {
    console.error('Failed to copy to clipboard:', error)
    toast.error('Failed to copy to clipboard')
  }
}

// Regenerate Certificate
const regenerateCertificate = async (client) => {
  try {
    regeneratingCert.value = true
    toast.info(`Generating certificate for ${client.client_name}...`)

    await regenerateOpenVPNClientCert(client.id)
    await loadClients()

    toast.success(`Certificate generated for ${client.client_name}`)
  } catch (error) {
    console.error('Failed to regenerate certificate:', error)
    toast.error('Failed to generate certificate: ' + (error.message || 'Unknown error'))
  } finally {
    regeneratingCert.value = false
  }
}

// Exit Points Functions
const loadExitPoints = async () => {
  loadingExitPoints.value = true
  try {
    // Load all providers first
    const providersResponse = await openvpnOverlayApi.getProviders()
    const providers = providersResponse.providers || []
    exitProviders.value = providers // Store for edit modal

    // Load all exits from all providers
    const allExits = []
    for (const provider of providers) {
      try {
        const exitsResponse = await openvpnOverlayApi.getExits(provider.id)
        const exits = (exitsResponse.exits || []).map(exit => ({
          ...exit,
          provider_name: provider.name
        }))
        allExits.push(...exits)
      } catch (err) {
        console.error(`Failed to load exits for provider ${provider.id}:`, err)
      }
    }

    exitPoints.value = allExits

    // Calculate stats (matching WireGuard style)
    const activeCount = allExits.filter(e => e.is_active).length
    const healthyCount = allExits.filter(e => e.is_active && e.health_status === 'healthy').length
    const uniqueCountries = new Set(allExits.map(e => e.country_code).filter(Boolean))

    exitPointStats.value = {
      total: allExits.length,
      active: activeCount,
      healthy: healthyCount,
      countries: uniqueCountries.size
    }

    // Geolocation lookup for exit point server IPs (for consistent tooltip display)
    // Must check status first to initialize geolocationAvailable
    if (allExits.length > 0) {
      await checkGeolocationStatus()

      if (geolocationAvailable.value) {
        // Use server_ip OR server_hostname (which contains IP when server_ip is null)
        const serverIps = allExits
          .map(exit => exit.server_ip || exit.server_hostname)
          .filter(ip => ip && !geoDataCache.value[ip])

        if (serverIps.length > 0) {
          try {
            const results = await batchLookupIPs(serverIps)
            const cacheObj = {}
            results.forEach((data, ip) => {
              cacheObj[ip] = data
            })
            geoDataCache.value = { ...geoDataCache.value, ...cacheObj }
          } catch (err) {
            console.warn('[OpenVPNClients] Failed to lookup exit point server IPs:', err)
          }
        }
      }
    }
  } catch (error) {
    console.error('Failed to load exit points:', error)
    toast.error('Failed to load exit points')
  } finally {
    loadingExitPoints.value = false
  }
}

// History sorting state
const historySortColumn = ref('created_at')
const historySortOrder = ref('desc')

// Load exit point history for OpenVPN overlay
// Uses the OpenVPN-specific history endpoint that returns current exit states
const loadExitPointHistory = async () => {
  loadingHistory.value = true
  try {
    const response = await getOpenVPNOverlayExitHistory({
      hours: historyFilters.value.hours,
      event_type: historyFilters.value.eventType || undefined
    })

    // Map response to match WireGuard history format for consistent UI
    exitPointHistory.value = (response.history || []).map(entry => ({
      id: entry.id,
      event_type: entry.event_type,
      created_at: entry.created_at,
      peer_id: entry.exit_id,
      peer_name: entry.exit_name,
      peer_country: entry.exit_country,
      old_status: entry.old_status,
      new_status: entry.new_status,
      exit_peer_id: entry.exit_id,
      exit_peer_name: entry.exit_name,
      exit_endpoint: '',
      exit_country: entry.exit_country,
      latency_ms: entry.latency_ms,
      routing_policy: '',
      trigger_reason: entry.trigger_reason || 'health_check',
      agent_id: entry.agent_id,
      event_summary: entry.event_summary,
      provider_name: entry.provider_name
    }))
  } catch (error) {
    console.error('[OpenVPNClients] Failed to load exit point history:', error)
    exitPointHistory.value = []
  } finally {
    loadingHistory.value = false
  }
}

// Filter history by event type (toggle)
const filterHistoryByEventType = (eventType) => {
  if (historyFilters.value.eventType === eventType) {
    historyFilters.value.eventType = ''
  } else {
    historyFilters.value.eventType = eventType
  }
  loadExitPointHistory()
}

// History stats computed from data
const historyStats = computed(() => {
  const healthChanges = exitPointHistory.value.filter(e => e.event_type === 'health_change').length
  const reroutes = exitPointHistory.value.filter(e => e.event_type === 'client_reroute').length
  const assignments = exitPointHistory.value.filter(e => e.event_type === 'client_assignment').length
  return { healthChanges, reroutes, assignments }
})

// Sorted history data
const sortedHistoryData = computed(() => {
  if (!historySortColumn.value) return exitPointHistory.value

  return [...exitPointHistory.value].sort((a, b) => {
    let aVal = a[historySortColumn.value]
    let bVal = b[historySortColumn.value]

    if (historySortColumn.value === 'created_at') {
      aVal = new Date(aVal).getTime()
      bVal = new Date(bVal).getTime()
    }

    if (aVal < bVal) return historySortOrder.value === 'asc' ? -1 : 1
    if (aVal > bVal) return historySortOrder.value === 'asc' ? 1 : -1
    return 0
  })
})

// Sort history by column
const sortHistoryBy = (column) => {
  if (historySortColumn.value === column) {
    historySortOrder.value = historySortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    historySortColumn.value = column
    historySortOrder.value = 'desc'
  }
}

// Format date for history table
const formatHistoryDate = (timestamp) => {
  if (!timestamp) return ''
  return new Date(timestamp).toLocaleDateString()
}

// Format time for history table
const formatHistoryTimeOnly = (timestamp) => {
  if (!timestamp) return ''
  return new Date(timestamp).toLocaleTimeString()
}

// Get health change direction
const getHealthChangeDirection = (oldStatus, newStatus) => {
  const priority = { 'healthy': 3, 'degraded': 2, 'unhealthy': 1, 'unknown': 0 }
  const oldP = priority[oldStatus] ?? 0
  const newP = priority[newStatus] ?? 0
  if (newP > oldP) return 'upgrade'
  if (newP < oldP) return 'downgrade'
  return 'unknown'
}

// Format health change label
const formatHealthChangeLabel = (entry) => {
  if (entry.event_type !== 'health_change') {
    const labels = { 'client_assignment': 'Assignment', 'client_reroute': 'Reroute' }
    return labels[entry.event_type] || entry.event_type
  }
  const direction = getHealthChangeDirection(entry.old_status, entry.new_status)
  if (direction === 'upgrade') return 'Upgrade'
  if (direction === 'downgrade') return 'Downgrade'
  return 'Health Change'
}

// Get health change badge class
const getHealthChangeBadgeClass = (entry) => {
  if (entry.event_type === 'client_assignment') {
    return 'text-info-700 bg-info-50 ring-info-600/20 dark:text-info-400 dark:bg-info-400/10'
  }
  if (entry.event_type === 'client_reroute') {
    return 'text-secondary-700 bg-secondary-50 ring-secondary-600/20 dark:text-secondary-400 dark:bg-secondary-400/10'
  }
  if (entry.event_type !== 'health_change') {
    return 'text-text-secondary bg-surface-tertiary ring-border'
  }
  const direction = getHealthChangeDirection(entry.old_status, entry.new_status)
  if (direction === 'upgrade') {
    return 'text-success-700 bg-success-50 ring-success-600/20 dark:text-success-400 dark:bg-success-400/10'
  }
  if (direction === 'downgrade') {
    return 'text-error-700 bg-error-50 ring-error-600/20 dark:text-error-400 dark:bg-error-400/10'
  }
  return 'text-warning-700 bg-warning-50 ring-warning-600/20 dark:text-warning-400 dark:bg-warning-400/10'
}

// Format trigger reason
const formatTrigger = (trigger) => {
  const labels = {
    'health_check': 'Health Check',
    'health_check_stabilized': 'Health Check',
    'unhealthy_exit': 'Unhealthy Exit',
    'round_robin_rotation': 'Round Robin',
    'manual': 'Manual'
  }
  return labels[trigger || ''] || trigger || '-'
}

// Get trigger badge class
const getTriggerBadgeClass = (trigger) => {
  const classes = {
    'health_check': 'text-success-700 bg-success-50 ring-success-600/20 dark:text-success-400 dark:bg-success-400/10',
    'health_check_stabilized': 'text-success-700 bg-success-50 ring-success-600/20 dark:text-success-400 dark:bg-success-400/10',
    'unhealthy_exit': 'text-error-700 bg-error-50 ring-error-600/20 dark:text-error-400 dark:bg-error-400/10',
    'round_robin_rotation': 'text-secondary-700 bg-secondary-50 ring-secondary-600/20 dark:text-secondary-400 dark:bg-secondary-400/10',
    'manual': 'text-info-700 bg-info-50 ring-info-600/20 dark:text-info-400 dark:bg-info-400/10'
  }
  return classes[trigger || ''] || 'text-text-secondary bg-surface-tertiary ring-border'
}

// Format event summary fallback
const formatEventSummary = (entry) => {
  if (entry.event_type === 'health_change') {
    return `${entry.peer_name || 'Exit'}: ${entry.old_status || '?'} → ${entry.new_status || '?'}`
  }
  if (entry.event_type === 'client_assignment') {
    return `${entry.peer_name || 'Client'} → ${entry.exit_peer_name || '?'}`
  }
  if (entry.event_type === 'client_reroute') {
    return `${entry.peer_name || 'Client'} rerouted → ${entry.exit_peer_name || '?'}`
  }
  return entry.event_type || 'Unknown event'
}

// Get latency color class
const getLatencyColorClass = (latencyMs) => {
  if (!latencyMs || latencyMs <= 0) return 'text-text-tertiary'
  if (latencyMs < 50) return 'text-success-600 dark:text-success-400'
  if (latencyMs < 100) return 'text-warning-600 dark:text-warning-400'
  if (latencyMs < 200) return 'text-warning-600 dark:text-warning-400'
  return 'text-error-600 dark:text-error-400'
}

// Get latency bar class
const getLatencyBarClass = (latencyMs) => {
  if (!latencyMs || latencyMs <= 0) return 'bg-text-tertiary'
  if (latencyMs < 50) return 'bg-success-500'
  if (latencyMs < 100) return 'bg-warning-500'
  if (latencyMs < 200) return 'bg-warning-500'
  return 'bg-error-500'
}

// Export history to CSV
const exportHistoryToCSV = () => {
  const headers = ['Timestamp', 'Event Type', 'Peer Name', 'Exit Point', 'Exit Country', 'Latency (ms)', 'Trigger', 'Summary']
  const rows = exitPointHistory.value.map(entry => [
    new Date(entry.created_at).toISOString(),
    entry.event_type,
    entry.peer_name || '',
    entry.exit_peer_name || '',
    entry.exit_country || '',
    entry.latency_ms ? entry.latency_ms.toFixed(1) : '',
    entry.trigger_reason || '',
    entry.event_summary || ''
  ])

  const csvContent = [
    headers.join(','),
    ...rows.map(row => row.map(cell => `"${cell}"`).join(','))
  ].join('\n')

  const blob = new Blob([csvContent], { type: 'text/csv' })
  const url = window.URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `openvpn-exit-history-${new Date().toISOString()}.csv`
  a.click()
  window.URL.revokeObjectURL(url)
}

const editExitPoint = (exit) => {
  editingExit.value = exit
  showEditExitModal.value = true
}

// Get provider for the editing exit
const editingExitProvider = computed(() => {
  if (!editingExit.value) return null
  return exitProviders.value.find(p => p.id === editingExit.value.provider_id) || { id: editingExit.value.provider_id, name: editingExit.value.provider_name || 'Unknown' }
})

const handleExitUpdated = async () => {
  showEditExitModal.value = false
  editingExit.value = null
  toast.success('Exit point updated successfully')
  await loadExitPoints()
}

const deleteExitPoint = async (exit) => {
  const confirmed = await showConfirm({
    title: 'Delete Exit Point',
    message: `Delete exit point "${exit.exit_name}"?`,
    confirmText: 'Delete',
    cancelText: 'Cancel',
    danger: true
  })
  if (!confirmed) return

  try {
    await openvpnOverlayApi.deleteExit(exit.provider_id, exit.id)
    toast.success(`Exit point "${exit.exit_name}" deleted`)
    await loadExitPoints()
  } catch (error) {
    console.error('Failed to delete exit point:', error)
    toast.error('Failed to delete exit point: ' + (error.message || 'Unknown error'))
  }
}

// Exit Points Multi-Select Functions
const toggleExitPointSelection = (exit) => {
  const index = selectedExitPoints.value.findIndex(e => e.id === exit.id)
  if (index === -1) {
    selectedExitPoints.value.push(exit)
  } else {
    selectedExitPoints.value.splice(index, 1)
  }
}

const selectAllExitPoints = () => {
  selectedExitPoints.value = [...sortedExitPoints.value]
}

const clearExitPointSelection = () => {
  selectedExitPoints.value = []
}

const isExitPointSelected = (exit) => {
  return selectedExitPoints.value.some(e => e.id === exit.id)
}

const confirmBulkDeleteExitPoints = () => {
  showBulkDeleteConfirmation.value = true
}

const executeBulkDeleteExitPoints = async () => {
  if (selectedExitPoints.value.length === 0) return

  processingBulkDelete.value = true
  const exitIds = selectedExitPoints.value.map(e => e.id)
  const totalCount = exitIds.length

  try {
    // Start mass delete indicator
    massDeleteStore.startOperation(totalCount, 'exits')

    const response = await openvpnOverlayApi.multiDeleteExits(exitIds)

    // Handle response
    const successCount = response.success_count || totalCount
    const failureCount = response.failure_count || 0

    if (failureCount > 0) {
      toast.warning(`Deleted ${successCount} exit points, ${failureCount} failed`)
    } else {
      toast.success(`Successfully deleted ${successCount} exit points`)
    }

    // Clear selection and refresh
    clearExitPointSelection()
    await loadExitPoints()

  } catch (error) {
    console.error('Bulk delete failed:', error)
    toast.error('Bulk delete failed: ' + (error.message || 'Unknown error'))
    massDeleteStore.reset()
  } finally {
    processingBulkDelete.value = false
    showBulkDeleteConfirmation.value = false
  }
}

// Get latency color class based on value (matching WireGuard style)
const getLatencyClass = (latencyMs) => {
  if (!latencyMs || latencyMs <= 0) return 'text-text-tertiary'
  if (latencyMs < 50) return 'text-success-600 dark:text-success-400'
  if (latencyMs < 100) return 'text-warning-600 dark:text-warning-400'
  if (latencyMs < 200) return 'text-warning-600 dark:text-warning-400'
  return 'text-error-600 dark:text-error-400'
}

// Activate exit point (start OpenVPN tunnel)
const activateExitPoint = async (exit) => {
  try {
    toast.info(`Activating exit point "${exit.exit_name}"...`)
    await openvpnOverlayApi.activateExit(exit.provider_id, exit.id)
    toast.success(`Exit point "${exit.exit_name}" activated`)
    await loadExitPoints()
  } catch (error) {
    console.error('Failed to activate exit point:', error)
    toast.error('Failed to activate exit point: ' + (error.message || 'Unknown error'))
  }
}

// Deactivate exit point (stop OpenVPN tunnel)
const deactivateExitPoint = async (exit) => {
  try {
    toast.info(`Deactivating exit point "${exit.exit_name}"...`)
    await openvpnOverlayApi.deactivateExit(exit.provider_id, exit.id)
    toast.success(`Exit point "${exit.exit_name}" deactivated`)
    await loadExitPoints()
  } catch (error) {
    console.error('Failed to deactivate exit point:', error)
    toast.error('Failed to deactivate exit point: ' + (error.message || 'Unknown error'))
  }
}

onMounted(async () => {
  await loadInterfaces()
  await loadClients()
  await loadExitPoints()
  await loadAllTemplates() // Load templates for badge count

  // Check for action query parameter to auto-open modals
  const actionParam = route.query.action
  if (actionParam === 'add') {
    openCreateModal()
  }
})
</script>

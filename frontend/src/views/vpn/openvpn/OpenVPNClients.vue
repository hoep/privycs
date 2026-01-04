<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header -->
    <div class="bg-surface border-b border-border">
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
            <span class="inline-flex items-center rounded-md bg-primary-50 dark:bg-primary-900/30 px-2.5 py-1 text-xs font-medium text-primary-700 dark:text-primary-300 ring-1 ring-inset ring-primary-700/10">
              OpenVPN
            </span>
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
            Overlay Exit Points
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

      <!-- Standard Clients Tab Content -->
      <div v-if="activeTab === 'clients'">
        <!-- Stats Cards -->
        <div class="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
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
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Connected</p>
                <p class="mt-3 text-4xl font-bold text-primary-600 dark:text-primary-400 tabular-nums leading-tight">{{ stats.connected }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <CheckCircleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Disconnected</p>
                <p class="mt-3 text-4xl font-bold text-text-secondary tabular-nums leading-tight">{{ stats.disconnected }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-surface-tertiary rounded-lg">
                  <XCircleIcon class="h-7 w-7 text-text-secondary" />
                </div>
              </div>
            </div>
          </div>
          <div class="h-1 bg-text-tertiary"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Revoked</p>
                <p class="mt-3 text-4xl font-bold text-primary-600 dark:text-primary-400 tabular-nums leading-tight">{{ stats.revoked }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <NoSymbolIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>
      </div>

      <!-- View Toggle Bar -->
      <div class="flex items-center justify-between mb-6">
        <div class="flex items-center space-x-2 flex-wrap gap-2">
          <!-- View Toggle -->
          <nav class="flex space-x-1" aria-label="View toggle">
            <button
              @click="clientsView = 'table'"
              :class="[
                clientsView === 'table'
                  ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                  : 'text-text-secondary hover:text-text',
                'rounded-md px-3 py-2 text-sm font-medium'
              ]"
              title="Table View"
            >
              <TableCellsIcon class="h-5 w-5" />
            </button>
            <button
              @click="clientsView = 'cards'"
              :class="[
                clientsView === 'cards'
                  ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                  : 'text-text-secondary hover:text-text',
                'rounded-md px-3 py-2 text-sm font-medium'
              ]"
              title="Card View"
            >
              <Squares2X2Icon class="h-5 w-5" />
            </button>
            <button
              @click="clientsView = 'geo'"
              :class="[
                clientsView === 'geo'
                  ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                  : 'text-text-secondary hover:text-text',
                'rounded-md px-3 py-2 text-sm font-medium'
              ]"
              title="Geo View"
            >
              <GlobeAltIcon class="h-5 w-5" />
            </button>
          </nav>
        </div>
        <div class="flex items-center space-x-3">
          <!-- Refresh -->
          <button
            @click="loadClients"
            :disabled="loading"
            class="inline-flex items-center px-3 py-2 bg-surface border border-border text-text text-sm font-medium rounded-lg hover:bg-surface-tertiary transition-colors"
          >
            <ArrowPathIcon :class="['h-4 w-4 mr-2', loading && 'animate-spin']" />
            Refresh
          </button>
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
              <!-- Refresh -->
              <button
                @click="loadClients"
                :disabled="loading"
                class="inline-flex items-center px-3 py-2 bg-surface border border-border text-text text-sm font-medium rounded-lg hover:bg-surface-tertiary transition-colors"
              >
                <ArrowPathIcon :class="['h-4 w-4 mr-2', loading && 'animate-spin']" />
                Refresh
              </button>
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

        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-border">
            <thead class="bg-surface-secondary">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('client_name')" class="group inline-flex">
                    Client Name
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                      <ChevronDownIcon v-if="sortColumn === 'client_name' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'client_name' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('interface_id')" class="group inline-flex">
                    Interface
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                      <ChevronDownIcon v-if="sortColumn === 'interface_id' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'interface_id' && sortOrder === 'asc'" class="h-5 w-5" />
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
                  <button @click="sortBy('is_connected')" class="group inline-flex">
                    Status
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                      <ChevronDownIcon v-if="sortColumn === 'is_connected' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'is_connected' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  Certificate
                </th>
                <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">
                  Actions
                </th>
              </tr>
            </thead>
            <tbody class="bg-surface divide-y divide-border">
              <tr v-for="client in paginatedClients" :key="client.id" class="hover:bg-surface-hover transition-colors">
                <!-- Client Name with Avatar -->
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="flex items-center space-x-3">
                    <PeerAvatar :peer-type="client.client_type || 'other'" size="md" />
                    <div>
                      <div class="text-sm font-medium text-text">{{ client.client_name }}</div>
                      <div class="text-xs text-text-secondary">{{ getClientTypeLabel(client.client_type) }}</div>
                    </div>
                  </div>
                </td>
                <!-- Interface -->
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm text-text">{{ getInterfaceName(client.interface_id) }}</div>
                </td>
                <!-- IP Address -->
                <td class="px-6 py-4 whitespace-nowrap">
                  <code class="text-sm font-mono text-text">{{ client.assigned_ip || client.virtual_address || '-' }}</code>
                </td>
                <!-- Endpoint with Flag -->
                <td class="px-6 py-4 whitespace-nowrap">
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
                <td class="px-6 py-4 whitespace-nowrap">
                  <span :class="getStatusBadge(client.is_connected)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">
                    {{ client.is_connected ? 'Connected' : 'Disconnected' }}
                  </span>
                </td>
                <!-- Certificate Status -->
                <td class="px-6 py-4 whitespace-nowrap">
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
                  <button
                    @click="downloadConfig(client)"
                    :disabled="client.certificate_revoked || !client.can_download_config"
                    class="inline-flex items-center text-info-600 hover:text-info-900 dark:text-info-400 dark:hover:text-info-300 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                    title="Download config"
                  >
                    <ArrowDownTrayIcon class="h-4 w-4" />
                  </button>
                  <!-- VPN Exit Routing Button (only for overlay_clients interfaces) -->
                  <button
                    v-if="isOverlayClient(client)"
                    @click="openRoutingConfig(client)"
                    class="inline-flex items-center text-secondary-600 hover:text-secondary-900 dark:text-secondary-400 dark:hover:text-secondary-300 transition-colors"
                    title="Configure VPN Exit Routing"
                  >
                    <GlobeAltIcon class="h-4 w-4" />
                  </button>
                  <button
                    @click="openEditModal(client)"
                    class="inline-flex items-center text-secondary-600 hover:text-secondary-900 dark:text-secondary-400 dark:hover:text-secondary-300 transition-colors"
                    title="Edit client"
                  >
                    <PencilIcon class="h-4 w-4" />
                  </button>
                  <button
                    @click="openDeleteModal(client)"
                    class="inline-flex items-center text-error-600 hover:text-error-900 dark:text-error-400 dark:hover:text-error-300 transition-colors"
                    title="Delete client"
                  >
                    <TrashIcon class="h-4 w-4" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Bottom Pagination Info -->
        <div v-if="sortedClients.length > 0" class="px-6 py-4 bg-surface-secondary border-t border-border">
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
                  <button
                    type="button"
                    @click="downloadConfig(client)"
                    :disabled="client.certificate_revoked || !client.can_download_config"
                    class="relative inline-flex w-0 flex-1 items-center justify-center rounded-bl-lg border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-info-50 dark:hover:bg-info-900/20 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                    title="Download Config"
                  >
                    <ArrowDownTrayIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </div>

                <!-- VPN Exit Routing (only for overlay_clients interfaces) -->
                <div v-if="isOverlayClient(client)" class="-ml-px flex w-0 flex-1">
                  <button
                    type="button"
                    @click="openRoutingConfig(client)"
                    class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-secondary-50 dark:hover:bg-secondary-900/20 transition-colors"
                    title="VPN Exit Routing"
                  >
                    <GlobeAltIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </div>

                <!-- Edit Client -->
                <div class="-ml-px flex w-0 flex-1">
                  <button
                    type="button"
                    @click="openEditModal(client)"
                    class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-secondary-50 dark:hover:bg-secondary-900/20 transition-colors"
                    title="Edit Client"
                  >
                    <PencilIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </div>

                <!-- Delete Client -->
                <div class="-ml-px flex w-0 flex-1">
                  <button
                    type="button"
                    @click="openDeleteModal(client)"
                    :class="[
                      'relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors',
                      isOverlayClient(client) ? '' : 'rounded-br-lg'
                    ]"
                    title="Delete Client"
                  >
                    <TrashIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </div>
              </div>
            </div>
          </li>
        </ul>
      </div>

      <!-- Geo View -->
      <div v-else-if="clientsView === 'geo'" class="pb-12">
        <OpenVPNClientsGeoGraph
          title="OpenVPN Clients Geographic Distribution"
          subtitle="Interface and client locations with connection lines"
          :search-term="searchQuery"
          @client-click="handleGeoClientClick"
          @interface-click="handleGeoInterfaceClick"
        />
        <!-- Connected Clients List -->
        <div v-if="connectedClientsWithGeo.length > 0" class="mt-6 card overflow-hidden">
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
      </div>
      </div>
      <!-- End Standard Clients Tab Content -->

      <!-- Exit Points Tab Content -->
      <div v-if="activeTab === 'exit-points'">
        <!-- Exit Points Stats -->
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[130px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Exit Points</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ exitPointStats.total }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <GlobeAltIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>

          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[130px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active</p>
                  <p class="mt-3 text-4xl font-bold text-primary-600 dark:text-primary-400 tabular-nums leading-tight">{{ exitPointStats.active }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <CheckCircleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>

          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[130px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Countries</p>
                  <p class="mt-3 text-4xl font-bold text-primary-600 dark:text-primary-400 tabular-nums leading-tight">{{ exitPointStats.countries }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <MapPinIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>
        </div>

        <!-- View Toggle for Exit Points -->
        <div class="flex items-center justify-between mb-6">
          <h3 class="text-lg font-semibold text-text">Exit Points</h3>
          <div class="flex items-center space-x-2 flex-wrap gap-2">
            <!-- View Toggle -->
            <nav class="flex space-x-1" aria-label="View toggle">
              <button
                @click="exitPointsView = 'table'"
                :class="[
                  exitPointsView === 'table'
                    ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                    : 'text-text-secondary hover:text-text',
                  'rounded-md px-3 py-2 text-sm font-medium'
                ]"
                title="Table View"
              >
                <TableCellsIcon class="h-5 w-5" />
              </button>
              <button
                @click="exitPointsView = 'cards'"
                :class="[
                  exitPointsView === 'cards'
                    ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                    : 'text-text-secondary hover:text-text',
                  'rounded-md px-3 py-2 text-sm font-medium'
                ]"
                title="Card View"
              >
                <Squares2X2Icon class="h-5 w-5" />
              </button>
              <button
                @click="exitPointsView = 'geo'"
                :class="[
                  exitPointsView === 'geo'
                    ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                    : 'text-text-secondary hover:text-text',
                  'rounded-md px-3 py-2 text-sm font-medium'
                ]"
                title="Geo View"
              >
                <GlobeAltIcon class="h-5 w-5" />
              </button>
            </nav>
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

        <!-- Exit Points Table View -->
        <div v-else-if="exitPointsView === 'table'" class="card overflow-hidden">
          <table class="min-w-full divide-y divide-border">
            <thead class="bg-surface-secondary">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Exit Point</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Country</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Provider</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Protocol</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Status</th>
                <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
              </tr>
            </thead>
            <tbody class="bg-surface divide-y divide-border">
              <tr v-for="exit in exitPoints" :key="exit.id" class="hover:bg-surface-hover transition-colors">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="flex items-center">
                    <div class="w-10 h-10 bg-primary-100 dark:bg-primary-900/30 rounded-full flex items-center justify-center">
                      <GlobeAltIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
                    </div>
                    <div class="ml-4">
                      <div class="text-sm font-medium text-text">{{ exit.exit_name }}</div>
                      <div class="text-xs text-text-secondary">{{ exit.server_address }}</div>
                    </div>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="flex items-center">
                    <FlagIcon :country-code="exit.country_code" size="sm" class="mr-2" />
                    <span class="text-sm text-text">{{ exit.country_code }}</span>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">
                  {{ exit.provider_name || 'N/A' }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="inline-flex items-center rounded-md bg-primary-50 dark:bg-primary-900/30 px-2 py-1 text-xs font-medium text-primary-700 dark:text-primary-300 ring-1 ring-inset ring-info-600/20">
                    {{ exit.protocol || 'OpenVPN' }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span :class="[
                    exit.is_active
                      ? 'bg-primary-50 dark:bg-primary-900/30 text-success-700 dark:text-success-300 ring-success-600/20'
                      : 'bg-surface-tertiary text-text ring-border',
                    'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset'
                  ]">
                    {{ exit.is_active ? 'Active' : 'Inactive' }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium space-x-3">
                  <button
                    @click="editExitPoint(exit)"
                    class="text-secondary-600 hover:text-secondary-900 dark:text-secondary-400 dark:hover:text-secondary-300 transition-colors"
                    title="Edit exit point"
                  >
                    <PencilIcon class="h-4 w-4" />
                  </button>
                  <button
                    @click="deleteExitPoint(exit)"
                    class="text-error-600 hover:text-error-900 dark:text-error-400 dark:hover:text-error-300 transition-colors"
                    title="Delete exit point"
                  >
                    <TrashIcon class="h-4 w-4" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Exit Points Card View -->
        <div v-else-if="exitPointsView === 'cards'" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          <div
            v-for="exit in exitPoints"
            :key="exit.id"
            class="card hover:shadow-md transition-shadow overflow-hidden"
          >
            <div class="p-6">
              <div class="flex items-start justify-between">
                <div class="flex items-center">
                  <div class="w-12 h-12 bg-primary-100 dark:bg-primary-900/30 rounded-full flex items-center justify-center">
                    <FlagIcon :country-code="exit.country_code" size="lg" />
                  </div>
                  <div class="ml-4">
                    <h4 class="text-lg font-semibold text-text">{{ exit.exit_name }}</h4>
                    <p class="text-sm text-text-secondary">{{ exit.provider_name }}</p>
                  </div>
                </div>
                <span :class="[
                  exit.is_active
                    ? 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-300'
                    : 'bg-surface-tertiary text-text-secondary',
                  'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium'
                ]">
                  {{ exit.is_active ? 'Active' : 'Inactive' }}
                </span>
              </div>
              <div class="mt-4 space-y-2">
                <div class="flex items-center justify-between text-sm">
                  <span class="text-text-secondary">Server</span>
                  <span class="font-mono text-text">{{ exit.server_address }}</span>
                </div>
                <div class="flex items-center justify-between text-sm">
                  <span class="text-text-secondary">Protocol</span>
                  <span class="text-text">{{ exit.protocol || 'OpenVPN' }}</span>
                </div>
                <div class="flex items-center justify-between text-sm">
                  <span class="text-text-secondary">Country</span>
                  <span class="text-text">{{ exit.country_code }}</span>
                </div>
              </div>
            </div>
            <div class="px-6 py-3 bg-surface-secondary border-t border-border flex justify-end space-x-3">
              <button
                @click="editExitPoint(exit)"
                class="text-sm text-secondary-600 hover:text-secondary-900 dark:text-secondary-400 dark:hover:text-secondary-300 font-medium"
              >
                Edit
              </button>
              <button
                @click="deleteExitPoint(exit)"
                class="text-sm text-error-600 hover:text-error-900 dark:text-error-400 dark:hover:text-error-300 font-medium"
              >
                Delete
              </button>
            </div>
          </div>
        </div>

        <!-- Exit Points Geo View -->
        <div v-else-if="exitPointsView === 'geo'">
          <OverlayExitPointsGeoGraph
            title="Exit Points Geographic Distribution"
            subtitle="Global distribution of overlay exit points"
            @exit-click="editExitPoint"
          />
        </div>
      </div>
      <!-- End Exit Points Tab Content -->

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
          <div class="fixed inset-0 bg-black/50 backdrop-blur-sm" />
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

                    <div>
                      <label class="block text-sm font-medium text-text">Device Type</label>
                      <div class="mt-1">
                        <Menu as="div" class="relative">
                          <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                            <span class="flex items-center">
                              <PeerAvatar :peer-type="formData.client_type" size="sm" class="mr-2" />
                              <span>{{ getClientTypeLabel(formData.client_type) }}</span>
                            </span>
                            <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                              <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                            </span>
                          </MenuButton>
                          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                            <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                              <MenuItem v-for="type in peerTypes" :key="type.value" v-slot="{ active }">
                                <button
                                  type="button"
                                  @click="formData.client_type = type.value"
                                  :class="[
                                    active ? 'bg-primary-600 text-white' : 'text-text',
                                    'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left flex items-center'
                                  ]"
                                >
                                  <PeerAvatar :peer-type="type.value" size="sm" class="mr-2" />
                                  {{ type.label }}
                                </button>
                              </MenuItem>
                            </MenuItems>
                          </transition>
                        </Menu>
                      </div>
                      <p class="mt-1 text-xs text-text-tertiary">Select device type for icon display</p>
                    </div>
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
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                  </div>

                  <!-- Row 4: Assigned User (Optional) -->
                  <div>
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

                  <!-- IP Addresses Section (like WireGuard Keys section) -->
                  <div class="space-y-4 rounded-lg bg-surface-secondary p-4">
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

                  <!-- Persistent Tunnel (simplified) -->
                  <div class="flex items-center justify-between py-2">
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
                    serverLabel="Networks Behind Server"
                    peerLabel="Networks Behind Client"
                    serverHelpText="Networks this client can reach through the VPN server"
                    peerHelpText="Networks behind this client that the server can route to"
                  />

                  <!-- Bypass Networks (only for overlay_clients interfaces) -->
                  <BypassNetworkSelector
                    v-if="isCreatingOverlayClient"
                    v-model="formData.bypass_networks"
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
          <div class="fixed inset-0 bg-black/50 backdrop-blur-sm" />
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
                  <!-- Client Type -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-2">
                      Client Type
                    </label>
                    <Listbox v-model="editFormData.client_type">
                      <div class="relative">
                        <ListboxButton class="relative w-full cursor-pointer rounded-lg bg-surface py-2.5 pl-3 pr-10 text-left ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-500 sm:text-sm">
                          <span class="flex items-center">
                            <PeerAvatar :peer-type="editFormData.client_type" size="sm" class="mr-2" />
                            <span class="text-text">{{ getClientTypeLabel(editFormData.client_type) }}</span>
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
                              v-for="type in peerTypes"
                              :key="type.value"
                              :value="type.value"
                              v-slot="{ active, selected }"
                              as="template"
                            >
                              <li :class="[
                                active ? 'bg-primary-600 text-white' : 'text-text',
                                'relative cursor-pointer select-none py-2 pl-10 pr-4'
                              ]">
                                <span class="flex items-center">
                                  <PeerAvatar :peer-type="type.value" size="sm" class="mr-2" />
                                  <span :class="[selected ? 'font-medium' : 'font-normal']">{{ type.label }}</span>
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

                  <!-- Network Configuration (only for non-overlay_clients interfaces) -->
                  <NetworkSelector
                    v-if="!isEditingOverlayClient"
                    v-model:serverNetworks="editFormData.server_networks"
                    v-model:peerNetworks="editFormData.peer_networks"
                    serverLabel="Networks Behind Server"
                    peerLabel="Networks Behind Client"
                    serverHelpText="Networks this client can reach through the VPN server"
                    peerHelpText="Networks behind this client that the server can route to"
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
                  />

                  <!-- Client-specific Push Routes (for overlay_clients) -->
                  <div v-if="isEditingOverlayClient">
                    <div class="flex items-center justify-between mb-2">
                      <label class="block text-sm font-medium text-text">
                        Client Push Routes
                      </label>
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
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Client Push Routes Calculator Modal (outside Edit Modal, uses handleEditDialogClose pattern) -->
    <AllowedIpsGeneratorModal
      :open="showClientPushRoutesCalculator"
      mode="openvpn"
      @close="showClientPushRoutesCalculator = false"
      @apply="applyClientPushRoutes"
    />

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
          <div class="fixed inset-0 bg-black/50 backdrop-blur-sm" />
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
          <div class="fixed inset-0 bg-black/80 backdrop-blur-sm" />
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

    <!-- Geolocation Tooltip -->
    <GeolocationTooltip
      :geo-data="tooltipGeoData"
      :target-element="tooltipTargetElement"
      :is-visible="tooltipVisible"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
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
  ClipboardIcon,
  ClipboardDocumentCheckIcon,
  GlobeAltIcon,
  MapPinIcon,
  TableCellsIcon,
  Squares2X2Icon,
  DocumentDuplicateIcon,
  CalculatorIcon
} from '@heroicons/vue/24/outline'
import { getOpenVPNClients, getOpenVPNInterfaces, createOpenVPNClient, updateOpenVPNClient, deleteOpenVPNClient, downloadOpenVPNClientConfig, regenerateOpenVPNClientCert } from '@/services/openvpnApi'
import { apiRequest } from '@/config/api'
import * as openvpnOverlayApi from '@/services/openvpnOverlayApi'
import { listPeerBypassNetworks, addPeerBypassNetwork, deletePeerBypassNetwork } from '@/services/overlayClientRoutingApi.js'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import AllowedIpsGeneratorModal from '@/components/peers/AllowedIpsGeneratorModal.vue'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import OverlayExitPointsGeoGraph from '@/components/overlay/OverlayExitPointsGeoGraph.vue'
import OpenVPNClientsGeoGraph from '@/components/openvpn/OpenVPNClientsGeoGraph.vue'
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

// Toast notifications and dialog
const toast = useToast()
const { showConfirm } = useDialog()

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

// Tab State
const activeTab = ref('clients')

// View Mode State
const clientsView = ref('table') // 'table' | 'cards' | 'geo'

// Exit Points State
const exitPoints = ref([])
const loadingExitPoints = ref(false)
const exitPointsView = ref('table')
const exitPointStats = ref({
  total: 0,
  active: 0,
  countries: 0
})

// State
const loading = ref(true)
const clients = ref([])
const interfaces = ref([])
const users = ref([])
const loadingUsers = ref(false)
const showCreateModal = ref(false)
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
  push_routes: ''
})

// Push Routes Calculator Modal state
const showClientPushRoutesCalculator = ref(false)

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

const sortedClients = computed(() => {
  return [...clients.value].sort((a, b) => {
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
  console.log('[OpenVPNClients] Geo client clicked:', client)
  // Could navigate to client details or show a modal
}

const handleGeoInterfaceClick = (iface) => {
  console.log('[OpenVPNClients] Geo interface clicked:', iface)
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

  // Only allow alphanumeric, hyphens, and underscores
  const validPattern = /^[a-zA-Z0-9][a-zA-Z0-9_-]*$/
  if (!validPattern.test(name)) {
    clientNameError.value = 'Client name can only contain letters, numbers, hyphens, and underscores. Must start with a letter or number.'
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
    availableTemplates.value = response.data || []
  } catch (error) {
    console.error('Failed to load all templates:', error)
    availableTemplates.value = []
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
    persistent_tunnel: true
  }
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

  if (!validateStaticIP()) {
    toast.error(staticIPError.value)
    return
  }

  if (!formData.value.client_name || formData.value.client_name.length < 3) {
    toast.error('Client name is required (minimum 3 characters)')
    return
  }

  try {
    creating.value = true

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

// Edit Modal
const openEditModal = async (client) => {
  await loadUsers()
  clientToEdit.value = client

  // Check if this is an overlay_clients interface
  const iface = interfaces.value.find(i => i.id === client.interface_id)
  const isOverlay = iface?.interface_role === 'overlay_clients'

  editFormData.value = {
    client_type: client.client_type || 'laptop',
    user_id: client.user_id || '',
    static_ip: client.static_ip || client.assigned_ip || '',
    server_networks: (client.push_routes || []).join(', '),
    peer_networks: (client.iroutes || []).join(', '),
    persistent_tunnel: client.persistent_tunnel !== false, // Default to true if undefined
    bypass_networks: '',
    // For overlay clients, show push_routes in multi-line format
    push_routes: isOverlay ? (client.push_routes || []).join('\n') : ''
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

    // For overlay clients, use the dedicated push_routes field (newline-separated)
    // For regular clients, use server_networks (comma-separated)
    let pushRoutesArray = []
    if (isOverlay && editFormData.value.push_routes) {
      pushRoutesArray = editFormData.value.push_routes.split(/[\n,]/).map(n => n.trim()).filter(n => n)
    } else if (editFormData.value.server_networks) {
      pushRoutesArray = editFormData.value.server_networks.split(',').map(n => n.trim()).filter(n => n)
    }

    const payload = {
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
  console.log('OpenVPN Routing: interfaces loaded:', interfaces.value.map(i => ({ id: i.id, name: i.interface_name, overlay_provider_interface_id: i.overlay_provider_interface_id })))
  console.log('OpenVPN Routing: clientInterface found:', clientInterface)
  overlayProviderInterfaceId.value = clientInterface?.overlay_provider_interface_id || null
  console.log('OpenVPN Routing: client_id=%d, interface_id=%d, overlay_provider_interface_id=%d',
    client.id, client.interface_id, overlayProviderInterfaceId.value)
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

    // Calculate stats
    const activeCount = allExits.filter(e => e.is_active).length
    const uniqueCountries = new Set(allExits.map(e => e.country_code).filter(Boolean))

    exitPointStats.value = {
      total: allExits.length,
      active: activeCount,
      countries: uniqueCountries.size
    }
  } catch (error) {
    console.error('Failed to load exit points:', error)
    toast.error('Failed to load exit points')
  } finally {
    loadingExitPoints.value = false
  }
}

const editExitPoint = (exit) => {
  // Navigate to overlay config or open modal
  toast.info(`Editing exit point: ${exit.exit_name}`)
  // TODO: Implement edit modal or navigation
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

onMounted(async () => {
  await loadInterfaces()
  await loadClients()
  await loadExitPoints()
})
</script>

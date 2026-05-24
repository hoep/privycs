<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Modern Clean Header -->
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
                  VPN Peers
                </h1>
                <p class="text-sm text-text-secondary">
                  Manage WireGuard peer connections and configurations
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

            <!-- Connect Tab: Create Token Button -->
            <button
              v-if="activeTab === 'connect'"
              @click="connectTabRef?.openCreateTokenModal()"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600"
            >
              <PlusIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
              Create Enrollment Token
            </button>

            <!-- Other Tabs: Add Peer Dropdown Menu -->
            <Menu v-else as="div" class="relative inline-block text-left">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600">
                <PlusIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
                Add Peer
                <ChevronDownIcon class="-mr-1 h-5 w-5" aria-hidden="true" />
              </MenuButton>
              <transition
                enter-active-class="transition ease-out duration-100"
                enter-from-class="transform opacity-0 scale-95"
                enter-to-class="transform opacity-100 scale-100"
                leave-active-class="transition ease-in duration-75"
                leave-from-class="transform opacity-100 scale-100"
                leave-to-class="transform opacity-0 scale-95"
              >
                <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-surface shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="openSimpleAddModal"
                        :class="[
                          active ? 'bg-surface-secondary text-text' : 'text-text',
                          'group flex items-center px-4 py-2 text-sm w-full'
                        ]"
                      >
                        <BoltIcon class="mr-3 h-5 w-5 text-text-secondary group-hover:text-text-secondary" aria-hidden="true" />
                        Add Simple
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="openAddModal"
                        :class="[
                          active ? 'bg-surface-secondary text-text' : 'text-text',
                          'group flex items-center px-4 py-2 text-sm w-full'
                        ]"
                      >
                        <PlusIcon class="mr-3 h-5 w-5 text-text-secondary group-hover:text-text-secondary" aria-hidden="true" />
                        Add Manually
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="openAddModalWithTemplate"
                        :class="[
                          active ? 'bg-surface-secondary text-text' : 'text-text',
                          'group flex items-center px-4 py-2 text-sm w-full'
                        ]"
                      >
                        <DocumentDuplicateIcon class="mr-3 h-5 w-5 text-text-secondary group-hover:text-text-secondary" aria-hidden="true" />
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
            <span class="ml-2 rounded-full bg-surface-tertiary px-2 py-0.5 text-xs font-medium text-text-secondary">{{ clientPeersCount }}</span>
          </button>
          <button
            @click="activeTab = 'connect'"
            :class="[
              activeTab === 'connect'
                ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                : 'border-transparent text-text-secondary hover:border-border hover:text-text',
              'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium transition-colors'
            ]"
          >
            Connect Clients
            <span v-if="connectClientsCount > 0" class="ml-2 rounded-full bg-primary-100 dark:bg-primary-900/30 px-2 py-0.5 text-xs font-medium text-primary-600 dark:text-primary-400">{{ connectClientsCount }}</span>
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
            <span class="ml-2 rounded-full bg-primary-100 dark:bg-primary-900/30 px-2 py-0.5 text-xs font-medium text-primary-600 dark:text-primary-400">{{ exitPointPeersCount }}</span>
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
            <span v-if="allTemplates.length > 0" class="ml-2 rounded-full bg-primary-100 dark:bg-primary-900/30 px-2 py-0.5 text-xs font-medium text-primary-600 dark:text-primary-400">{{ allTemplates.length }}</span>
          </button>
        </nav>
      </div>

      <!-- Clients Tab Content -->
      <div v-show="activeTab === 'clients'">
      <!-- Enhanced Stats Overview Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <!-- Total Peers -->
        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider flex items-center gap-2">
                  Total Peers
                  <span v-if="stats.isFiltered" class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400">
                    Filtered
                  </span>
                </p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">
                  {{ stats.total }}
                  <span v-if="stats.isFiltered" class="text-lg text-text-tertiary">/ {{ stats.unfilteredTotal }}</span>
                </p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <UsersIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">{{ stats.isFiltered ? 'Matching filter criteria' : 'All configured peers' }}</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Connected Peers -->
        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Connected Peers</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.connected }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <CheckCircleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">{{ stats.isFiltered ? 'In filtered results' : 'Active connections' }}</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Disconnected Peers -->
        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Disconnected Peers</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.disconnected }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <XCircleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">{{ stats.isFiltered ? 'In filtered results' : 'Offline peers' }}</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Active Interfaces -->
        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active Interfaces</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.activeInterfaces }}</p>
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
      <div class="mt-8 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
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
            <AppTooltip text="Geo View">
            <button
              @click="viewMode = 'geo'"
              :class="[
                viewMode === 'geo'
                  ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                  : 'text-text-secondary hover:text-text',
                'rounded-md px-3 py-2 text-sm font-medium'
              ]"
             
            >
              <GlobeAltIcon class="h-5 w-5" />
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
            v-model="filters.search"
            type="text"
            placeholder="Search peers..."
            class="block w-64 rounded-lg border-0 py-2 pl-10 pr-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-background"
          />
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
            <p class="mt-2 text-sm text-text-secondary">Loading peers...</p>
          </div>
        </div>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <p class="text-sm text-primary-600 dark:text-primary-400">{{ error }}</p>
            <button
              @click="loadPeers"
              class="mt-4 inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
            >
              <ArrowPathIcon class="h-4 w-4" />
              Retry
            </button>
          </div>
        </div>
      </div>

      <!-- Table View -->
      <div v-else-if="viewMode === 'table' && filteredPeers.length > 0" class="mt-8 pb-12">
        <div class="card rounded-xl shadow-sm">
          <div class="p-6 border-b border-border">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-lg font-semibold text-text">VPN Peers</h3>
                <p class="mt-1 text-sm text-text-secondary">{{ sortedPeers.length }} peer(s) total</p>
              </div>
              <!-- Pagination Controls -->
              <div v-if="peersTotalPages > 1" class="flex items-center space-x-2">
                <button
                  @click="peersPage = Math.max(1, peersPage - 1)"
                  :disabled="peersPage === 1"
                  class="px-2 py-1 text-sm text-text-secondary hover:text-text disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  <ChevronLeftIcon class="h-5 w-5" />
                </button>
                <span class="text-sm text-text-secondary">
                  Page {{ peersPage }} of {{ peersTotalPages }}
                </span>
                <button
                  @click="peersPage = Math.min(peersTotalPages, peersPage + 1)"
                  :disabled="peersPage === peersTotalPages"
                  class="px-2 py-1 text-sm text-text-secondary hover:text-text disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  <ChevronRightIcon class="h-5 w-5" />
                </button>
              </div>
            </div>
          </div>

          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-border">
              <thead class="bg-surface-secondary">
                <tr>
                  <!-- Checkbox Column -->
                  <th scope="col" class="relative px-7 sm:w-12 sm:px-6">
                    <input
                      type="checkbox"
                      class="absolute left-4 top-1/2 -mt-2 h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-600 dark:border-border dark:bg-surface dark:ring-offset-surface"
                      :checked="selectedPeers.length === paginatedPeers.length && paginatedPeers.length > 0"
                      :indeterminate="selectedPeers.length > 0 && selectedPeers.length < paginatedPeers.length"
                      @change="selectedPeers.length === paginatedPeers.length ? clearSelection() : selectAllPeers()"
                    />
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider min-w-[200px]">
                    <button @click="sortBy('peer_name')" class="group inline-flex">
                      Peer Name
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'peer_name' && sortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortColumn === 'peer_name' && sortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('interface_name')" class="group inline-flex">
                      Interface
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'interface_name' && sortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortColumn === 'interface_name' && sortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    Endpoint
                  </th>
                  <th class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('is_connected')" class="group inline-flex">
                      Status
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'is_connected' && sortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortColumn === 'is_connected' && sortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th class="px-4 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">
                    Actions
                  </th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr v-for="peer in paginatedPeers" :key="peer.id" class="hover:bg-surface-secondary transition-colors">
                  <!-- Checkbox Cell -->
                  <td class="relative px-7 sm:w-12 sm:px-6">
                    <input
                      type="checkbox"
                      class="absolute left-4 top-1/2 -mt-2 h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-600 dark:border-border dark:bg-surface dark:ring-offset-surface"
                      :checked="isPeerSelected(peer)"
                      @change="togglePeerSelection(peer)"
                    />
                  </td>
                  <td class="px-6 py-3">
                    <div class="flex items-center space-x-3">
                      <PeerAvatar :peer-type="peer.peer_type || 'other'" size="md" />
                      <div class="min-w-0">
                        <div class="text-sm font-medium text-text truncate">{{ peer.peer_name || 'Unnamed Peer' }}</div>
                        <div class="text-[11px] text-text-secondary font-mono">{{ truncateKey(peer.public_key) }}</div>
                        <div class="text-[11px] text-text-secondary font-mono truncate" :title="extractPeerIP(peer) || ''">
                          {{ truncateIP(extractPeerIP(peer)) || '-' }}
                        </div>
                      </div>
                    </div>
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap">
                    <div class="text-xs text-text">{{ peer.interface_name }}</div>
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap">
                    <div
                      v-if="peer.endpoint"
                      class="flex items-center space-x-1.5 cursor-pointer rounded-md px-1.5 py-0.5 -mx-1.5 transition-colors hover:bg-surface-tertiary"
                      @mouseenter="showTooltip($event, peer.endpoint)"
                      @mouseleave="hideTooltip"
                    >
                      <FlagIcon
                        v-if="geolocationAvailable && getGeoData(peer.endpoint)"
                        :country-code="getGeoData(peer.endpoint)?.country_code"
                        :show-tooltip="false"
                        size="lg"
                      />
                      <code class="text-xs font-mono text-text">{{ peer.endpoint }}</code>
                    </div>
                    <div v-else class="text-xs text-text-secondary">N/A</div>
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap">
                    <div class="flex items-center gap-1.5 flex-wrap">
                      <span :class="getStatusBadge(peer.is_connected)" class="inline-flex items-center rounded-full px-2 py-0.5 text-[11px] font-medium ring-1 ring-inset">
                        {{ peer.is_connected ? 'Connected' : 'Disconnected' }}
                      </span>
                      <span v-if="!peer.in_config_file" class="inline-flex items-center rounded-full px-2 py-0.5 text-[11px] font-medium bg-primary-50 text-primary-700 ring-1 ring-inset ring-primary-600/20 dark:bg-warning-400/10 dark:text-warning-400 dark:ring-warning-400/30">
                        ORPHANED
                      </span>
                      <span
                        v-if="peer.mtu_warning"
                        :title="`MTU ${peer.mtu_warning.interface_mtu} exceeds recommended ${peer.mtu_warning.recommended_mtu} for ${peer.interface_role || 'this'} interface. May cause packet fragmentation and slow page loads.`"
                        class="inline-flex items-center gap-0.5 rounded-full px-2 py-0.5 text-[11px] font-medium ring-1 ring-inset cursor-help bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-400/10 dark:text-warning-400 dark:ring-warning-400/30"
                      >
                        <ExclamationTriangleIcon class="h-3 w-3" />
                        MTU
                      </span>
                    </div>
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap text-right text-sm font-medium space-x-2">
                    <AppTooltip text="Download client config with kill switch">
                    <button
                      @click="openConfigDownloadModal(peer)"
                      class="inline-flex items-center text-info-600 hover:text-info-900 dark:text-info-400 dark:hover:text-info-300 transition-colors"
                     
                    >
                      <ArrowDownTrayIcon class="h-4 w-4" />
                    </button>
                    </AppTooltip>
                    <button
                      v-if="isOverlayClientInterface(peer.interface_id)"
                      @click="openRoutingConfig(peer)"
                      class="inline-flex items-center text-secondary-600 hover:text-secondary-900 dark:text-secondary-400 dark:hover:text-secondary-300 transition-colors"
                      title="Configure VPN exit routing"
                    >
                      <GlobeAltIcon class="h-4 w-4" />
                    </button>
                    <AppTooltip text="Clone / Move to another interface">
                    <button
                      @click="openCloneMoveDialog([peer])"
                      class="inline-flex items-center text-primary-600 hover:text-primary-900 dark:text-primary-400 dark:hover:text-primary-300 transition-colors"
                     
                    >
                      <ArrowsRightLeftIcon class="h-4 w-4" />
                    </button>
                    </AppTooltip>
                    <AppTooltip text="Edit peer">
                    <button
                      @click="openEditModal(peer)"
                      class="inline-flex items-center text-secondary-600 hover:text-secondary-900 dark:text-secondary-400 dark:hover:text-secondary-300 transition-colors"
                     
                    >
                      <PencilIcon class="h-4 w-4" />
                    </button>
                    </AppTooltip>
                    <AppTooltip text="Delete peer">
                    <button
                      @click="deletePeer(peer)"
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
          <div class="px-6 py-4 border-t border-border">
            <div class="text-sm text-text-secondary">
              Showing {{ ((peersPage - 1) * peersPerPage) + 1 }} to {{ Math.min(peersPage * peersPerPage, sortedPeers.length) }} of {{ sortedPeers.length }} peer(s)
            </div>
          </div>
        </div>
      </div>

      <!-- Card View -->
      <div v-else-if="viewMode === 'cards' && filteredPeers.length > 0" class="mt-8 pb-12">
        <ul role="list" class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
          <li
            v-for="peer in filteredPeers"
            :key="peer.id"
            class="col-span-1 flex flex-col divide-y divide-border/20 card text-center hover:shadow-md transition-all"
          >
            <div class="flex flex-1 flex-col p-6">
              <!-- Icon -->
              <div class="mx-auto flex-shrink-0">
                <PeerAvatar :peer-type="peer.peer_type || 'other'" size="xl" />
              </div>

              <!-- Peer Name -->
              <h3 class="mt-6 text-sm font-semibold text-text">{{ peer.peer_name || 'Unnamed Peer' }}</h3>

              <dl class="mt-1 flex grow flex-col justify-between">
                <!-- Interface -->
                <dt class="sr-only">Interface</dt>
                <dd class="text-xs text-text-secondary flex items-center justify-center space-x-1">
                  <GlobeAltIcon class="h-3 w-3" />
                  <span>{{ peer.interface_name }}</span>
                </dd>

                <!-- Public Key -->
                <dt class="sr-only">Public Key</dt>
                <dd class="mt-3 text-xs text-text-secondary font-mono">
                  {{ truncateKey(peer.public_key) }}
                </dd>

                <!-- Status -->
                <dd class="mt-3 flex justify-center items-center gap-2 flex-wrap">
                  <span :class="getStatusBadge(peer.is_connected)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">
                    {{ peer.is_connected ? 'Connected' : 'Disconnected' }}
                  </span>
                  <span v-if="!peer.in_config_file" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium bg-primary-50 text-primary-700 ring-1 ring-inset ring-primary-600/20 dark:bg-warning-400/10 dark:text-warning-400 dark:ring-warning-400/30">
                    ORPHANED
                  </span>
                  <span
                    v-if="peer.mtu_warning"
                    :title="`MTU ${peer.mtu_warning.interface_mtu} > recommended ${peer.mtu_warning.recommended_mtu}`"
                    :class="peer.mtu_warning.severity === 'critical'
                      ? 'bg-error-50 text-error-700 ring-error-600/20 dark:bg-error-400/10 dark:text-error-400 dark:ring-error-400/30'
                      : 'bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-400/10 dark:text-warning-400 dark:ring-warning-400/30'"
                    class="inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset cursor-help"
                  >
                    <ExclamationTriangleIcon class="h-3 w-3" />
                    MTU
                  </span>
                </dd>

                <!-- Client AllowedIPs (what the .conf actually contains) -->
                <AppTooltip text="The [Peer] AllowedIPs string the client's downloaded .conf contains. The DB column allowed_ips stores the server-side cryptokey IPs (peer's host IPs) — those duplicate the Address column and are not what the client routes through the tunnel.">
                <dd
                  class="mt-3 text-xs text-text-secondary space-y-1"
                 
                >
                  <div class="flex items-center justify-center space-x-1 font-mono">
                    <span>{{ peer.client_allowed_ips || (peer.allowed_ips && peer.allowed_ips.length > 0 ? peer.allowed_ips[0] : 'No IPs') }}</span>
                  </div>
                </dd>
                </AppTooltip>

                <!-- Endpoint -->
                <dd class="mt-3 text-xs text-text-secondary">
                  <div
                    v-if="peer.endpoint"
                    class="flex items-center justify-center space-x-2 cursor-pointer rounded-md px-2 py-1 transition-colors hover:bg-surface-tertiary"
                    @mouseenter="showTooltip($event, peer.endpoint)"
                    @mouseleave="hideTooltip"
                  >
                    <FlagIcon
                      v-if="geolocationAvailable && getGeoData(peer.endpoint)"
                      :country-code="getGeoData(peer.endpoint)?.country_code"
                      :show-tooltip="false"
                      size="md"
                    />
                    <code class="font-mono">{{ peer.endpoint }}</code>
                  </div>
                  <div v-else class="text-text-secondary">No endpoint</div>
                </dd>
              </dl>
            </div>

            <!-- Card Actions -->
            <div>
              <div class="-mt-px flex divide-x divide-border/20">
                <!-- Edit Peer -->
                <div class="flex w-0 flex-1">
                  <AppTooltip text="Edit Peer">
                  <button
                    type="button"
                    @click="openEditModal(peer)"
                    class="relative inline-flex w-0 flex-1 items-center justify-center rounded-bl-lg border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20 transition-colors"
                   
                  >
                    <PencilIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                  </AppTooltip>
                </div>

                <!-- Delete Peer -->
                <div class="-ml-px flex w-0 flex-1">
                  <AppTooltip text="Delete Peer">
                  <button
                    type="button"
                    @click="deletePeer(peer)"
                    class="relative inline-flex w-0 flex-1 items-center justify-center rounded-br-lg border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors"
                   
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

      <!-- Geo View for Clients -->
      <div v-else-if="viewMode === 'geo'" class="mt-8 pb-12">
        <PeersGeoGraph
          filter="clients"
          title="Client Peers"
          subtitle="Geographic distribution of client VPN peers - Click on a peer to edit"
          :searchTerm="filters.search"
          @peer-click="handleGeoMapPeerClick"
          @interface-click="handleGeoMapInterfaceClick"
        />
      </div>

      <!-- Empty State -->
      <div v-else-if="!loading && !error && filteredPeers.length === 0" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <UsersIcon class="mx-auto h-12 w-12 text-text-secondary" />
            <h3 class="mt-2 text-sm font-semibold text-text">No peers found</h3>
            <p class="mt-1 text-sm text-text-secondary">
              {{ filters.interface !== 'all' || filters.status !== 'all' || filters.search
                ? 'Try adjusting your filters'
                : 'Get started by adding a new peer' }}
            </p>
          </div>
        </div>
      </div>
    </div>
      <!-- End Clients Tab Content -->

      <!-- Connect Clients Tab Content -->
      <div v-show="activeTab === 'connect'">
        <ConnectClientsTab
          ref="connectTabRef"
          :peers="peers"
          :interfaces="interfaces"
          :loading="loading"
          :gateway-url="gatewayUrl"
          @edit-peer="openEditModal"
          @delete-peer="deletePeer"
          @manage-routing="openRoutingConfig"
        />
      </div>

      <!-- VPN Exit Points Tab Content -->
      <div v-show="activeTab === 'exitpoints'">
        <!-- Exit Points Stats -->
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
          <!-- Total Exit Points -->
          <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider flex items-center gap-2">
                    Total Exit Points
                    <span v-if="exitPointStats.isFiltered" class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400">
                      Filtered
                    </span>
                  </p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">
                    {{ exitPointStats.total }}
                    <span v-if="exitPointStats.isFiltered" class="text-lg text-text-tertiary">/ {{ exitPointStats.unfilteredTotal }}</span>
                  </p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <GlobeAltIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">{{ exitPointStats.isFiltered ? 'Matching filter criteria' : 'VPN exit point peers' }}</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>

          <!-- Connected Exit Points -->
          <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Connected / Healthy</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">
                    {{ exitPointStats.connected }}<span class="text-2xl text-text-tertiary mx-1">/</span><span class="text-3xl text-primary-600 dark:text-primary-400">{{ exitPointStats.healthy }}</span>
                  </p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <CheckCircleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">{{ exitPointStats.isFiltered ? 'In filtered results' : 'Active and healthy exit points' }}</p>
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
                    <MapIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">{{ exitPointStats.isFiltered ? 'In filtered results' : 'Geographic coverage' }}</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>
        </div>

        <!-- Exit Points View Toggle and Search -->
        <div class="mt-8 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div class="flex items-center space-x-2 flex-wrap gap-2">
            <!-- View Toggle -->
            <nav class="flex space-x-1" aria-label="View toggle">
              <button
                @click="exitPointsViewMode = 'table'"
                :class="[
                  exitPointsViewMode === 'table'
                    ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                    : 'text-text-secondary hover:text-text',
                  'rounded-md px-3 py-2 text-sm font-medium'
                ]"
              >
                <TableCellsIcon class="h-5 w-5" />
              </button>
              <button
                @click="exitPointsViewMode = 'cards'"
                :class="[
                  exitPointsViewMode === 'cards'
                    ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                    : 'text-text-secondary hover:text-text',
                  'rounded-md px-3 py-2 text-sm font-medium'
                ]"
              >
                <Squares2X2Icon class="h-5 w-5" />
              </button>
              <AppTooltip text="Geo View">
              <button
                @click="exitPointsViewMode = 'geo'"
                :class="[
                  exitPointsViewMode === 'geo'
                    ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                    : 'text-text-secondary hover:text-text',
                  'rounded-md px-3 py-2 text-sm font-medium'
                ]"
               
              >
                <GlobeAltIcon class="h-5 w-5" />
              </button>
              </AppTooltip>
              <AppTooltip text="History View">
              <button
                @click="exitPointsViewMode = 'history'; loadEndpointHistory()"
                :class="[
                  exitPointsViewMode === 'history'
                    ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                    : 'text-text-secondary hover:text-text',
                  'rounded-md px-3 py-2 text-sm font-medium'
                ]"
               
              >
                <ClockIcon class="h-5 w-5" />
              </button>
              </AppTooltip>
            </nav>

          <!-- Interface Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-background px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-secondary">
              {{ exitPointsFilters.interface !== 'all' ? exitPointsFilters.interface : 'All Interfaces' }}
              <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-border rounded-md bg-surface border border-border">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="exitPointsFilters.interface = 'all'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <GlobeAltIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      All Interfaces
                    </button>
                  </MenuItem>
                  <MenuItem v-for="iface in availableExitPointInterfaces" :key="iface" v-slot="{ active }">
                    <button @click="exitPointsFilters.interface = iface" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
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
              {{ exitPointsFilters.status !== 'all' ? exitPointsFilters.status.charAt(0).toUpperCase() + exitPointsFilters.status.slice(1) : 'All Status' }}
              <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-border rounded-md bg-surface border border-border">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="exitPointsFilters.status = 'all'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <CheckCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      All Status
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="exitPointsFilters.status = 'connected'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <CheckCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      Connected
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="exitPointsFilters.status = 'disconnected'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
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
            v-model="exitPointSearch"
            @input="() => {}"
            type="text"
            placeholder="Search exit points..."
            class="block w-64 rounded-lg border-0 py-2 pl-10 pr-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-background"
          />
        </div>
      </div>

        <!-- Exit Points Table View -->
        <div v-if="exitPointsViewMode === 'table' && sortedExitPoints.length > 0" class="mt-8 pb-12">
          <div class="card">
            <div class="p-6 border-b border-border">
              <div class="flex items-center justify-between">
                <div>
                  <h3 class="text-lg font-semibold text-text">VPN Exit Points</h3>
                  <p class="mt-1 text-sm text-text-secondary">{{ sortedExitPoints.length }} exit point(s) total</p>
                </div>
                <!-- Pagination Controls -->
                <div v-if="exitPointsTotalPages > 1" class="flex items-center space-x-2">
                  <button
                    @click="exitPointsPage = Math.max(1, exitPointsPage - 1)"
                    :disabled="exitPointsPage === 1"
                    class="px-2 py-1 text-sm text-text-secondary hover:text-text disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    <ChevronLeftIcon class="h-5 w-5" />
                  </button>
                  <span class="text-sm text-text-secondary">
                    Page {{ exitPointsPage }} of {{ exitPointsTotalPages }}
                  </span>
                  <button
                    @click="exitPointsPage = Math.min(exitPointsTotalPages, exitPointsPage + 1)"
                    :disabled="exitPointsPage === exitPointsTotalPages"
                    class="px-2 py-1 text-sm text-text-secondary hover:text-text disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    <ChevronRightIcon class="h-5 w-5" />
                  </button>
                </div>
              </div>
            </div>

            <div class="overflow-x-auto">
              <table class="min-w-full divide-y divide-border">
                <thead class="bg-surface-secondary">
                  <tr>
                    <!-- Checkbox Column -->
                    <th scope="col" class="relative px-7 sm:w-12 sm:px-6">
                      <input
                        type="checkbox"
                        class="absolute left-4 top-1/2 -mt-2 h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-600 dark:border-border dark:bg-surface dark:ring-offset-surface"
                        :checked="selectedExitPoints.length === paginatedExitPoints.length && paginatedExitPoints.length > 0"
                        :indeterminate="selectedExitPoints.length > 0 && selectedExitPoints.length < paginatedExitPoints.length"
                        @change="selectedExitPoints.length === paginatedExitPoints.length ? clearExitPointSelection() : selectAllExitPoints()"
                      />
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                      <button @click="sortExitPointsBy('peer_name')" class="group inline-flex">
                        Peer Name
                        <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                          <ChevronDownIcon v-if="exitPointSortColumn === 'peer_name' && exitPointSortOrder === 'desc'" class="h-5 w-5" />
                          <ChevronUpIcon v-else-if="exitPointSortColumn === 'peer_name' && exitPointSortOrder === 'asc'" class="h-5 w-5" />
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
                      <button @click="sortExitPointsBy('is_connected')" class="group inline-flex">
                        Status
                        <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                          <ChevronDownIcon v-if="exitPointSortColumn === 'is_connected' && exitPointSortOrder === 'desc'" class="h-5 w-5" />
                          <ChevronUpIcon v-else-if="exitPointSortColumn === 'is_connected' && exitPointSortOrder === 'asc'" class="h-5 w-5" />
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
                  <tr v-for="peer in paginatedExitPoints" :key="peer.id" class="hover:bg-surface-hover transition-colors">
                    <!-- Checkbox Cell -->
                    <td class="relative px-7 sm:w-12 sm:px-6">
                      <input
                        type="checkbox"
                        class="absolute left-4 top-1/2 -mt-2 h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-600 dark:border-border dark:bg-surface dark:ring-offset-surface"
                        :checked="isExitPointSelected(peer)"
                        @change="toggleExitPointSelection(peer)"
                      />
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="flex items-center space-x-3">
                        <PeerAvatar :peer-type="peer.peer_type || 'other'" size="md" />
                        <div>
                          <div class="text-sm font-medium text-text">{{ peer.peer_name || 'Unnamed Peer' }}</div>
                          <div class="text-xs text-text-secondary font-mono">{{ truncateKey(peer.public_key) }}</div>
                        </div>
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="text-sm text-text">{{ peer.interface_name }}</div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div
                        v-if="peer.endpoint"
                        class="flex items-center space-x-2 cursor-pointer rounded-md px-2 py-1 -mx-2 transition-colors hover:bg-surface-tertiary"
                        @mouseenter="showTooltip($event, peer.endpoint)"
                        @mouseleave="hideTooltip"
                      >
                        <FlagIcon
                          v-if="geolocationAvailable && getGeoData(peer.endpoint)"
                          :country-code="getGeoData(peer.endpoint)?.country_code"
                          :show-tooltip="false"
                          size="lg"
                        />
                        <code class="text-sm font-mono text-text">{{ peer.endpoint }}</code>
                      </div>
                      <div v-else class="text-sm text-text-secondary">N/A</div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="flex items-center gap-2">
                        <span :class="getStatusBadge(peer.is_connected)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">
                          {{ peer.is_connected ? 'Connected' : 'Disconnected' }}
                        </span>
                      </div>
                    </td>
                    <td class="px-2 py-4 whitespace-nowrap">
                      <div class="flex items-center justify-center" :title="getHealthStatusTooltip(peer.health_status)">
                        <component
                          :is="getHealthStatusIcon(peer.health_status)"
                          :class="getHealthStatusClass(peer.health_status)"
                          class="h-4 w-4"
                        />
                      </div>
                    </td>
                    <td class="px-2 py-4 whitespace-nowrap">
                      <span v-if="peer.is_connected && peer.health_status === 'healthy' && peer.latency_ms && peer.latency_ms > 0" :class="getLatencyClass(peer.latency_ms)" class="text-sm">
                        {{ peer.latency_ms.toFixed(0) }} ms
                      </span>
                      <span v-else class="text-sm text-text-tertiary">-</span>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium space-x-3">
                      <AppTooltip text="Edit Peer">
                      <button
                        @click="openEditModal(peer)"
                        class="inline-flex items-center text-primary-600 hover:text-primary-900 dark:text-primary-400 dark:hover:text-primary-300 transition-colors"
                       
                      >
                        <PencilIcon class="h-4 w-4" />
                      </button>
                      </AppTooltip>
                      <AppTooltip text="Delete Peer">
                      <button
                        @click="deletePeer(peer)"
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
          </div>
        </div>

        <!-- Exit Points Card View -->
        <div v-else-if="exitPointsViewMode === 'cards' && sortedExitPoints.length > 0" class="mt-8 pb-12">
          <!-- Pagination Controls for Cards View -->
          <div v-if="exitPointsTotalPages > 1" class="flex items-center justify-end mb-4 space-x-2">
            <button
              @click="exitPointsPage = Math.max(1, exitPointsPage - 1)"
              :disabled="exitPointsPage === 1"
              class="px-2 py-1 text-sm text-text-secondary hover:text-text disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <ChevronLeftIcon class="h-5 w-5" />
            </button>
            <span class="text-sm text-text-secondary">
              Page {{ exitPointsPage }} of {{ exitPointsTotalPages }}
            </span>
            <button
              @click="exitPointsPage = Math.min(exitPointsTotalPages, exitPointsPage + 1)"
              :disabled="exitPointsPage === exitPointsTotalPages"
              class="px-2 py-1 text-sm text-text-secondary hover:text-text disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <ChevronRightIcon class="h-5 w-5" />
            </button>
          </div>
          <ul role="list" class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
            <li
              v-for="peer in paginatedExitPoints"
              :key="peer.id"
              class="col-span-1 flex flex-col divide-y divide-border/20 card text-center hover:shadow-md transition-all"
            >
              <div class="flex flex-1 flex-col p-6">
                <!-- Icon -->
                <div class="mx-auto flex-shrink-0">
                  <PeerAvatar :peer-type="peer.peer_type || 'other'" size="xl" />
                </div>

                <!-- Peer Name -->
                <h3 class="mt-6 text-sm font-semibold text-text">{{ peer.peer_name || 'Unnamed Peer' }}</h3>

                <dl class="mt-1 flex grow flex-col justify-between">
                  <!-- Interface -->
                  <dt class="sr-only">Interface</dt>
                  <dd class="text-xs text-text-secondary flex items-center justify-center space-x-1">
                    <GlobeAltIcon class="h-3 w-3" />
                    <span>{{ peer.interface_name }}</span>
                  </dd>

                  <!-- Country Summary -->
                  <dt class="sr-only">Country</dt>
                  <dd v-if="peer.provider_country_code" class="mt-2 flex items-center justify-center space-x-1.5">
                    <FlagIcon
                      :country-code="peer.provider_country_code"
                      :show-tooltip="true"
                      size="md"
                    />
                    <span class="text-xs text-text-secondary">{{ peer.provider_country_code }}</span>
                  </dd>

                  <!-- Public Key -->
                  <dt class="sr-only">Public Key</dt>
                  <dd class="mt-3 text-xs text-text-secondary font-mono">
                    {{ truncateKey(peer.public_key) }}
                  </dd>

                  <!-- Status & Health -->
                  <dd class="mt-3 flex justify-center items-center gap-2 flex-wrap">
                    <span :class="getStatusBadge(peer.is_connected)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">
                      {{ peer.is_connected ? 'Connected' : 'Disconnected' }}
                    </span>
                    <div class="flex items-center" :title="getHealthStatusTooltip(peer.health_status)">
                      <component
                        :is="getHealthStatusIcon(peer.health_status)"
                        :class="getHealthStatusClass(peer.health_status)"
                        class="h-5 w-5"
                      />
                    </div>
                  </dd>

                  <!-- Client AllowedIPs (what the .conf actually contains) -->
                  <AppTooltip text="The [Peer] AllowedIPs string the client's downloaded .conf contains. The DB column allowed_ips stores the server-side cryptokey IPs (peer's host IPs) — those duplicate the Address column.">
                  <dd
                    class="mt-3 text-xs text-text-secondary space-y-1"
                   
                  >
                    <div class="flex items-center justify-center space-x-1 font-mono">
                      <span>{{ peer.client_allowed_ips || (peer.allowed_ips && peer.allowed_ips.length > 0 ? peer.allowed_ips[0] : 'No IPs') }}</span>
                    </div>
                  </dd>
                  </AppTooltip>

                  <!-- Endpoint -->
                  <dd class="mt-3 text-xs text-text-secondary">
                    <div
                      v-if="peer.endpoint"
                      class="flex items-center justify-center space-x-2 cursor-pointer rounded-md px-2 py-1 transition-colors hover:bg-surface-tertiary"
                      @mouseenter="showTooltip($event, peer.endpoint)"
                      @mouseleave="hideTooltip"
                    >
                      <FlagIcon
                        v-if="geolocationAvailable && getGeoData(peer.endpoint)"
                        :country-code="getGeoData(peer.endpoint)?.country_code"
                        :show-tooltip="false"
                        size="md"
                      />
                      <code class="font-mono">{{ peer.endpoint }}</code>
                    </div>
                    <div v-else class="text-text-secondary">No endpoint</div>
                  </dd>
                </dl>
              </div>

              <!-- Card Actions -->
              <div>
                <div class="-mt-px flex divide-x divide-border/20">
                  <!-- Edit Peer -->
                  <div class="flex w-0 flex-1">
                    <AppTooltip text="Edit Peer">
                    <button
                      type="button"
                      @click="openEditModal(peer)"
                      class="relative inline-flex w-0 flex-1 items-center justify-center rounded-bl-lg border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20 transition-colors"
                     
                    >
                      <PencilIcon class="h-5 w-5" aria-hidden="true" />
                    </button>
                    </AppTooltip>
                  </div>

                  <!-- Delete Peer -->
                  <div class="-ml-px flex w-0 flex-1">
                    <AppTooltip text="Delete Peer">
                    <button
                      type="button"
                      @click="deletePeer(peer)"
                      class="relative inline-flex w-0 flex-1 items-center justify-center rounded-br-lg border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors"
                     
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

        <!-- Geo View for Exit Points -->
        <div v-else-if="exitPointsViewMode === 'geo'" class="mt-8 pb-12">
          <PeersGeoGraph
            filter="exitpoints"
            title="VPN Exit Points"
            subtitle="Geographic distribution of VPN exit point peers - Click on a peer to edit"
            :searchTerm="exitPointSearch"
            @peer-click="handleGeoMapPeerClick"
            @interface-click="handleGeoMapInterfaceClick"
          />
        </div>

        <!-- History View for Exit Points -->
        <div v-else-if="exitPointsViewMode === 'history'" class="mt-8 pb-12">
          <!-- History Filters -->
          <div class="mb-6 flex flex-col sm:flex-row sm:items-center gap-4">
            <!-- Active Filter Badge -->
            <div v-if="historyFilters.eventType" class="flex items-center gap-2">
              <span class="inline-flex items-center gap-x-1.5 rounded-full px-3 py-1.5 text-sm font-medium bg-primary-100 text-primary-700 dark:bg-primary-900 dark:text-primary-300">
                <span>Filtered: {{ historyEventTypeLabels[historyFilters.eventType] }}</span>
                <button @click="filterByEventType(historyFilters.eventType)" class="hover:text-primary-900 dark:hover:text-primary-100">
                  <XMarkIcon class="h-4 w-4" />
                </button>
              </span>
            </div>

            <!-- Event Type Filter - Headless UI Dropdown -->
            <Menu as="div" class="relative inline-block">
              <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-background px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-secondary">
                {{ historyFilters.eventType ? historyEventTypeLabels[historyFilters.eventType] : 'All Events' }}
                <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button @click="historyFilters.eventType = ''; loadEndpointHistory()" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <ClockIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        All Events
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="historyFilters.eventType = 'health_change'; loadEndpointHistory()" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <HeartIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        Health Changes
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="historyFilters.eventType = 'client_assignment'; loadEndpointHistory()" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <UserGroupIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        Client Assignments
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="historyFilters.eventType = 'client_reroute'; loadEndpointHistory()" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <ArrowPathRoundedSquareIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        Client Reroutes
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>

            <!-- Time Range Filter - Button Group -->
            <div class="flex rounded-lg bg-surface-tertiary p-1">
              <button
                v-for="range in historyTimeRanges"
                :key="range.value"
                @click="historyFilters.hours = range.value; loadEndpointHistory()"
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
              @click="loadEndpointHistory()"
              :disabled="historyLoading"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': historyLoading }" />
              Refresh
            </button>

            <!-- Export Button -->
            <button
              @click="exportHistoryToCSV"
              :disabled="historyData.length === 0"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <ArrowDownTrayIcon class="h-4 w-4" />
              Export CSV
            </button>
          </div>

          <!-- Stats Cards - Clickable to filter table -->
          <div class="grid grid-cols-1 md:grid-cols-3 gap-4 mb-6">
            <!-- Health Changes Card -->
            <AppTooltip text="Exit-Point Status Changes (healthy/unhealthy/offline)">
            <button
              @click="filterByEventType('health_change')"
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
              @click="filterByEventType('client_reroute')"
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
              @click="filterByEventType('client_assignment')"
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
          <div v-if="historyLoading" class="card p-12 text-center">
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
            <p class="mt-2 text-sm text-text-secondary">Loading history...</p>
          </div>

          <!-- Error State -->
          <div v-else-if="historyError" class="card p-12 text-center">
            <p class="text-sm text-primary-600 dark:text-primary-400">{{ historyError }}</p>
            <button
              @click="loadEndpointHistory()"
              class="mt-4 inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white hover:bg-primary-500"
            >
              <ArrowPathIcon class="h-4 w-4" />
              Retry
            </button>
          </div>

          <!-- History Table -->
          <div v-else-if="historyData.length > 0" class="card">
            <div class="p-6 border-b border-border">
              <div class="flex items-center justify-between">
                <div>
                  <h3 class="text-lg font-semibold text-text">History Entries</h3>
                  <p class="mt-1 text-sm text-text-secondary">{{ historyTotalCount }} total entries</p>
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
                      <button @click="sortHistoryBy('exit_country')" class="group inline-flex items-center cursor-pointer hover:text-text transition-colors">
                        Summary
                        <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                          <ChevronDownIcon v-if="historySortColumn === 'exit_country' && historySortOrder === 'desc'" class="h-5 w-5 text-primary-500" />
                          <ChevronUpIcon v-else-if="historySortColumn === 'exit_country' && historySortOrder === 'asc'" class="h-5 w-5 text-primary-500" />
                          <ChevronUpDownIcon v-else class="h-5 w-5 opacity-0 group-hover:opacity-100 transition-opacity" />
                        </span>
                      </button>
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                      <button @click="sortHistoryBy('trigger_reason')" class="group inline-flex items-center cursor-pointer hover:text-text transition-colors">
                        Trigger
                        <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                          <ChevronDownIcon v-if="historySortColumn === 'trigger_reason' && historySortOrder === 'desc'" class="h-5 w-5 text-primary-500" />
                          <ChevronUpIcon v-else-if="historySortColumn === 'trigger_reason' && historySortOrder === 'asc'" class="h-5 w-5 text-primary-500" />
                          <ChevronUpDownIcon v-else class="h-5 w-5 opacity-0 group-hover:opacity-100 transition-opacity" />
                        </span>
                      </button>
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
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="flex flex-col">
                        <span class="text-sm font-medium text-text">{{ formatHistoryDate(entry.created_at) }}</span>
                        <span class="text-sm text-text-secondary">{{ formatHistoryTime(entry.created_at) }}</span>
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <span class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset" :class="getHealthChangeBadgeClass(entry)">
                        {{ formatHealthChangeLabel(entry) }}
                      </span>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="flex items-center space-x-2">
                        <FlagIcon v-if="entry.exit_country" :country-code="entry.exit_country" size="lg" :show-tooltip="true" />
                        <div class="flex flex-col">
                          <span class="text-sm font-medium text-text">{{ entry.event_summary }}</span>
                          <span v-if="entry.exit_endpoint" class="text-sm text-text-secondary">{{ entry.exit_endpoint }}</span>
                        </div>
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <span class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset" :class="getTriggerBadgeClass(entry.trigger_reason)">
                        {{ formatTrigger(entry.trigger_reason) }}
                      </span>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div v-if="entry.latency_ms && entry.latency_ms > 0" class="flex items-center gap-1.5">
                        <span :class="getLatencyClass(entry.latency_ms)" class="text-sm font-mono">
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
                Showing {{ ((historyCurrentPage - 1) * historyPageSize) + 1 }} to {{ Math.min(historyCurrentPage * historyPageSize, historyTotalCount) }} of {{ historyTotalCount }} entries
              </div>
              <div class="flex items-center gap-2">
                <button
                  @click="historyPreviousPage"
                  :disabled="historyCurrentPage === 1"
                  class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  <ChevronLeftIcon class="h-4 w-4" />
                  Previous
                </button>
                <button
                  @click="historyNextPage"
                  :disabled="historyCurrentPage * historyPageSize >= historyTotalCount"
                  class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  Next
                  <ChevronRightIcon class="h-4 w-4" />
                </button>
              </div>
            </div>
          </div>

          <!-- Empty State -->
          <div v-else class="card p-12 text-center">
            <ClockIcon class="mx-auto h-12 w-12 text-text-tertiary" />
            <h3 class="mt-2 text-sm font-semibold text-text">No history entries</h3>
            <p class="mt-1 text-sm text-text-secondary">
              Exit point health changes and client routing will appear here once overlay routing is active.
            </p>
          </div>
        </div>

        <!-- Empty State -->
        <div v-else-if="sortedExitPoints.length === 0" class="mt-8 pb-12">
          <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
            <div class="px-4 py-12 text-center bg-surface">
              <GlobeAltIcon class="mx-auto h-12 w-12 text-text-secondary" />
              <h3 class="mt-2 text-sm font-semibold text-text">No exit points found</h3>
              <p class="mt-1 text-sm text-text-secondary">
                {{ exitPointSearch ? 'Try adjusting your search' : 'No VPN exit points configured' }}
              </p>
            </div>
          </div>
        </div>
      </div>
      <!-- End VPN Exit Points Tab Content -->

      <!-- Geo Tab Content (All Peers) -->
      <div v-show="activeTab === 'geo'">
        <PeersGeoGraph
          filter="all"
          title="All VPN Peers"
          subtitle="Geographic distribution of all VPN peers - Click on a peer to edit"
          @peer-click="handleGeoMapPeerClick"
          @interface-click="handleGeoMapInterfaceClick"
        />
      </div>
      <!-- End Geo Tab Content -->

      <!-- Templates Tab Content -->
      <div v-show="activeTab === 'templates'">
        <PeerTemplatesTab />
      </div>
      <!-- End Templates Tab Content -->
    </div>

    <!-- Add/Edit Peer Modal -->
    <div v-if="modalOpen" class="fixed inset-0 z-50 overflow-y-auto" aria-labelledby="modal-title" role="dialog" aria-modal="true">
      <div class="flex min-h-screen items-end justify-center px-4 pb-20 pt-4 text-center sm:block sm:p-0" style="overflow: visible;">
        <div class="fixed inset-0 bg-overlay transition-opacity" aria-hidden="true" @click="closeModal"></div>
        <span class="hidden sm:inline-block sm:h-screen sm:align-middle" aria-hidden="true">&#8203;</span>
        <div class="relative inline-block transform rounded-lg bg-surface px-4 pb-4 pt-5 text-left align-bottom shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl sm:p-6 sm:align-middle" style="overflow: visible;">
          <div>
            <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-info-500/10">
              <UsersIcon class="h-6 w-6 text-primary-600" aria-hidden="true" />
            </div>
            <div class="mt-3 text-center sm:mt-5">
              <h3 class="text-base font-semibold leading-6 text-text" id="modal-title">
                {{ modalMode === 'add' ? 'Add New Peer' : 'Edit Peer' }}
              </h3>
              <div class="mt-2">
                <p class="text-sm text-text-secondary">
                  {{ modalMode === 'add' ? 'Create a new WireGuard peer configuration' : `Update peer configuration for ${selectedPeer?.peer_name || 'peer'}` }}
                </p>
              </div>
            </div>
          </div>

          <form @submit.prevent="savePeer" class="mt-5 sm:mt-6">
            <div class="space-y-4">
              <!-- Peer Name & Peer Type -->
              <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div>
                  <label class="block text-sm font-medium text-text">
                    Peer Name <span class="text-xs text-text-tertiary">(Optional)</span>
                  </label>
                  <div class="mt-1 relative">
                    <input
                      v-model="formData.peer_name"
                      type="text"
                      :maxlength="isProviderInterface ? 20 : 255"
                      :class="[
                        'block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm',
                        !peerNameValidation.valid
                          ? 'border-error-500 focus:border-error-500 focus:ring-error-500'
                          : 'border-border focus:border-primary-500 focus:ring-primary-500',
                        'bg-background focus:ring-1'
                      ]"
                      placeholder="John's Laptop"
                    />
                    <!-- Byte counter (only for overlay_providers interfaces) -->
                    <span
                      v-if="formData.peer_name && isProviderInterface"
                      :class="[
                        'absolute right-2 top-1/2 -translate-y-1/2 text-xs',
                        peerNameByteCount > 15 ? 'text-error-500' : peerNameByteCount > 12 ? 'text-warning-500' : 'text-text-tertiary'
                      ]"
                    >
                      {{ peerNameByteCount }}/15
                    </span>
                  </div>
                  <!-- Validation error message -->
                  <p v-if="!peerNameValidation.valid" class="mt-1 text-xs text-error-500">
                    {{ peerNameValidation.error }}
                  </p>
                  <p v-else-if="isProviderInterface" class="mt-1 text-xs text-text-tertiary">
                    Max 15 bytes (special chars like umlauts count as 2 bytes) - required for namespace interface names
                  </p>
                  <p v-else class="mt-1 text-xs text-text-tertiary">
                    Friendly name for this peer (no strict format required)
                  </p>
                </div>

                <div>
                  <PeerTypeSelector
                    v-model="formData.peer_type"
                    label="Device Type"
                    :show-preview="false"
                  />
                  <p class="mt-1 text-xs text-text-tertiary">Select device type for icon display</p>
                </div>
              </div>

              <!-- Template Selection (Template-First Mode) -->
              <div v-if="templateFirstMode && modalMode === 'add'">
                <div>
                  <label class="block text-sm font-medium text-text">
                    Select Template <span class="text-error-500">*</span>
                  </label>
                  <div class="mt-1">
                    <Menu as="div" class="relative">
                      <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                        <span class="block truncate">{{ selectedTemplateId ? (allTemplates?.find(t => t.id === selectedTemplateId)?.template_name || 'Template') : 'Select a template to start' }}</span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                          <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                        </span>
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                        <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                          <MenuItem v-for="template in allTemplates" :key="template.id" v-slot="{ active }">
                            <button
                              type="button"
                              @click="applyTemplate(template)"
                              :class="[
                                active ? 'bg-primary-600 text-white' : 'text-text',
                                'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                              ]"
                            >
                              <div>
                                <span class="block truncate font-medium">{{ template.template_name }}</span>
                                <span class="block truncate text-xs text-text-secondary">
                                  {{ template.interface_name || 'Interface' }} - {{ template.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}
                                </span>
                              </div>
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>
                  <p class="mt-1 text-xs text-text-tertiary">Choose a template to auto-fill configuration</p>
                </div>
              </div>

              <!-- Interface Selection -->
              <div>
                <div>
                  <label class="block text-sm font-medium text-text">
                    Interface <span class="text-error-500">*</span>
                  </label>
                  <div class="mt-1">
                    <Menu as="div" class="relative">
                      <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                        <span class="block truncate">{{ formData.interface_id ? (availableInterfacesForSelect?.find(i => i.id === parseInt(formData.interface_id))?.interface_name || 'Interface') : 'Select Interface' }}</span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                          <ChevronDownIcon class="h-5 w-5 text-text-secondary" />
                        </span>
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                        <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                          <MenuItem v-for="iface in availableInterfacesForSelect" :key="iface.id" v-slot="{ active }">
                            <button
                              @click="selectInterfaceForManualAdd(iface)"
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
              </div>

              <!-- Template Selection (Add mode only) -->
              <div v-if="modalMode === 'add' && formData.interface_id">
                <div>
                  <label class="block text-sm font-medium text-text">
                    Use Template <span class="text-xs text-text-tertiary">(Optional)</span>
                  </label>
                  <div class="mt-1">
                    <Menu as="div" class="relative">
                      <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                        <span class="block truncate">{{ selectedTemplateId ? (availableTemplates?.find(t => t.id === selectedTemplateId)?.template_name || 'Template') : 'No template (manual configuration)' }}</span>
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
                              <span class="block truncate font-medium">{{ template.template_name }}</span>
                              <span class="block truncate text-xs text-text-secondary">{{ template.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}</span>
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>
                  <p class="mt-1 text-xs text-text-tertiary">Auto-fill configuration from a template</p>
                </div>
              </div>

              <!-- VPN Provider Config Import (only for overlay_providers interfaces) -->
              <div v-if="isProviderInterface && modalMode === 'add'" class="rounded-lg border border-primary-500/30 bg-info-500/5 p-4">
                <div class="flex items-center gap-2 mb-3">
                  <CloudArrowUpIcon class="h-5 w-5 text-info-500" />
                  <span class="text-sm font-medium text-primary-600">VPN Provider Configuration</span>
                </div>

                <!-- Config File Upload with Drag & Drop -->
                <div class="mb-4">
                  <label class="block text-sm font-medium text-text mb-2">
                    Import from .conf file <span class="text-xs text-text-tertiary">(Optional)</span>
                  </label>
                  <input
                    ref="configFileInput"
                    type="file"
                    accept=".conf"
                    class="hidden"
                    @change="handleProviderConfigUpload"
                  />
                  <div class="flex items-center gap-3">
                    <!-- Drag & Drop Zone -->
                    <div
                      @dragover.prevent="dragOver = true"
                      @dragleave.prevent="dragOver = false"
                      @drop.prevent="handleConfigDrop"
                      @click="($refs.configFileInput as HTMLInputElement)?.click()"
                      :class="[
                        'flex-1 flex items-center justify-center px-4 py-6 border-2 border-dashed rounded-lg cursor-pointer transition-colors',
                        dragOver ? 'border-primary-500 bg-info-500/10' : 'border-border hover:border-info-400 hover:bg-primary-700/5'
                      ]"
                    >
                      <div class="text-center">
                        <CloudArrowUpIcon class="mx-auto h-8 w-8 text-text-tertiary" />
                        <p class="mt-1 text-sm text-text-secondary">
                          <span class="font-medium text-primary-600">Click to upload</span> or drag and drop
                        </p>
                        <p class="text-xs text-text-tertiary">.conf file from Mullvad, NordVPN, etc.</p>
                      </div>
                    </div>
                  </div>
                  <!-- Show uploaded filename -->
                  <div v-if="providerConfigFileName" class="mt-2 flex items-center gap-2 text-sm text-success-600">
                    <CheckCircleIcon class="h-4 w-4" />
                    <span>{{ providerConfigFileName }}</span>
                  </div>
                </div>

                <!-- Provider Location -->
                <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Country Code <span class="text-xs text-text-tertiary">(e.g., DE, US)</span>
                    </label>
                    <div class="mt-1">
                      <input
                        v-model="formData.provider_country_code"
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
                        v-model="formData.provider_city"
                        type="text"
                        class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                        placeholder="Berlin"
                      />
                    </div>
                  </div>
                </div>

                <!-- Autostart Toggle -->
                <div class="mt-4">
                  <SwitchGroup>
                    <div class="flex items-center justify-between">
                      <SwitchLabel class="text-sm font-medium text-text">
                        Autostart on Boot
                        <span class="block text-xs text-text-tertiary font-normal">Start namespace automatically when agent starts</span>
                      </SwitchLabel>
                      <Switch
                        v-model="formData.overlay_autostart"
                        :class="formData.overlay_autostart ? 'bg-primary-600' : 'bg-surface-tertiary'"
                        class="relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2"
                      >
                        <span
                          :class="formData.overlay_autostart ? 'translate-x-5' : 'translate-x-0'"
                          class="pointer-events-none relative inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out"
                        >
                          <span
                            :class="formData.overlay_autostart ? 'opacity-0 duration-100 ease-out' : 'opacity-100 duration-200 ease-in'"
                            class="absolute inset-0 flex h-full w-full items-center justify-center transition-opacity"
                          >
                            <svg class="h-3 w-3 text-text-tertiary" fill="none" viewBox="0 0 12 12">
                              <path d="M4 8l2-2m0 0l2-2M6 6L4 4m2 2l2 2" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
                            </svg>
                          </span>
                          <span
                            :class="formData.overlay_autostart ? 'opacity-100 duration-200 ease-in' : 'opacity-0 duration-100 ease-out'"
                            class="absolute inset-0 flex h-full w-full items-center justify-center transition-opacity"
                          >
                            <svg class="h-3 w-3 text-primary-600" fill="currentColor" viewBox="0 0 12 12">
                              <path d="M3.707 5.293a1 1 0 00-1.414 1.414l1.414-1.414zM5 8l-.707.707a1 1 0 001.414 0L5 8zm4.707-3.293a1 1 0 00-1.414-1.414l1.414 1.414zm-7.414 2l2 2 1.414-1.414-2-2-1.414 1.414zm3.414 2l4-4-1.414-1.414-4 4 1.414 1.414z" />
                            </svg>
                          </span>
                        </span>
                      </Switch>
                    </div>
                  </SwitchGroup>
                </div>

                <p class="mt-3 text-xs text-primary-600">
                  VPN Provider peers route traffic through external VPN services. The public key and endpoint will be filled from the .conf file.
                </p>
              </div>

              <!-- User Assignment (hide for provider interfaces) -->
              <div v-if="!isProviderInterface">
                <div>
                  <label class="block text-sm font-medium text-text">
                    Assigned User <span class="text-xs text-text-tertiary">(Optional)</span>
                  </label>
                  <div class="mt-1">
                    <Menu as="div" class="relative">
                      <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                        <span class="block truncate">{{ formData.user_id ? (users?.find(u => u.id === formData.user_id)?.email || 'User') : 'No user assigned' }}</span>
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
                              <span class="block truncate">{{ user.email }}</span>
                              <span class="block truncate text-xs text-text-secondary">{{ user.full_name }}</span>
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>
                  <p class="mt-1 text-xs text-text-tertiary">Assign this peer to a specific user</p>
                </div>
              </div>

              <!-- Tunnel Type Selector (Full Tunnel vs Split Tunnel) -->
              <!-- For overlay_clients: Full = all traffic through VPN exit, Split = only specific networks through VPN exit -->
              <div>
                <label class="block text-sm font-medium text-text mb-2">
                  Tunnel Type <span class="text-error-500">*</span>
                </label>
                <div class="grid grid-cols-2 gap-4">
                  <button
                    type="button"
                    @click="formData.tunnel_type = 'full'"
                    :class="[
                      formData.tunnel_type === 'full'
                        ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-300'
                        : 'border-border hover:border-primary-300 dark:hover:border-primary-600 text-text-secondary',
                      'relative p-4 border-2 rounded-lg transition-all cursor-pointer'
                    ]"
                  >
                    <div class="flex items-center justify-between">
                      <h3 class="text-sm font-semibold">Full Client</h3>
                      <div v-if="formData.tunnel_type === 'full'" class="flex h-5 w-5 items-center justify-center rounded-full bg-primary-600 dark:bg-primary-500">
                        <CheckIcon class="h-3 w-3 text-white" />
                      </div>
                    </div>
                    <p class="mt-1 text-xs text-left">Route all traffic through VPN</p>
                    <p class="mt-1 text-xs text-left font-mono text-text-tertiary">AllowedIPs: 0.0.0.0/0, ::/0</p>
                  </button>

                  <button
                    type="button"
                    @click="formData.tunnel_type = 'split'"
                    :class="[
                      formData.tunnel_type === 'split'
                        ? 'border-primary-500 bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-300'
                        : 'border-border hover:border-primary-300 dark:hover:border-primary-600 text-text-secondary',
                      'relative p-4 border-2 rounded-lg transition-all cursor-pointer'
                    ]"
                  >
                    <div class="flex items-center justify-between">
                      <h3 class="text-sm font-semibold">Split Client</h3>
                      <div v-if="formData.tunnel_type === 'split'" class="flex h-5 w-5 items-center justify-center rounded-full bg-primary-600 dark:bg-primary-500">
                        <CheckIcon class="h-3 w-3 text-white" />
                      </div>
                    </div>
                    <p class="mt-1 text-xs text-left">Route to networks behind server</p>
                    <p class="mt-1 text-xs text-left font-mono text-text-tertiary">Server Networks: Define below</p>
                  </button>
                </div>
                <p class="mt-2 text-xs text-text-tertiary">
                  {{ formData.tunnel_type === 'full' ? 'All peer traffic will be routed through the VPN.' : 'Only traffic to networks behind the server will use the VPN.' }}
                </p>
              </div>

              <!-- Overlay Client Info (shown instead of tunnel type selector for overlay_clients) -->
              <div v-if="isOverlayClientInterfaceSelected" class="rounded-md bg-primary-50 dark:bg-primary-900/20 p-4 border border-primary-200 dark:border-primary-800">
                <div class="flex items-start gap-3">
                  <div class="flex-shrink-0">
                    <GlobeAltIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
                  </div>
                  <div>
                    <h3 class="text-sm font-medium text-secondary-800 dark:text-secondary-200">VPN Exit Routing Client</h3>
                    <p class="mt-1 text-sm text-secondary-700 dark:text-secondary-300">
                      This peer uses VPN exit routing. All traffic is routed through a selected VPN exit node.
                      Configure routing policy and bypass networks via the routing config button.
                    </p>
                  </div>
                </div>
              </div>

              <!-- Key Generation Section -->
              <div class="space-y-4 rounded-lg bg-surface-secondary p-4 dark:bg-surface-secondary/50">
                <div class="flex items-center justify-between">
                  <h4 class="text-sm font-semibold text-text">WireGuard Keys</h4>
                  <button
                    v-if="modalMode === 'add'"
                    type="button"
                    @click="generateKeyPair"
                    class="inline-flex items-center gap-2 rounded-md bg-primary-600 px-3 py-1.5 text-xs font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 transition-colors"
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
                      :readonly="modalMode === 'edit'"
                      :disabled="modalMode === 'edit'"
                      :class="[
                        'block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm font-mono border-border',
                        modalMode === 'edit' ? 'bg-surface-secondary cursor-not-allowed opacity-75' : 'bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500'
                      ]"
                      placeholder="7fW3dQXBwXQdL..."
                    ></textarea>
                  </div>
                  <p class="mt-1 text-xs text-text-tertiary">
                    {{ modalMode === 'edit' ? 'Public key cannot be changed for security reasons' : 'Peer\'s WireGuard public key' }}
                  </p>
                </div>

                <!-- Private Key (shown only when generated) -->
                <div v-if="generatedPrivateKey" class="rounded-md bg-primary-50 dark:bg-primary-900/20 p-3 border border-primary-200 dark:border-primary-800">
                  <div class="flex items-start justify-between">
                    <div class="flex-1">
                      <label class="block text-sm font-medium text-primary-800 dark:text-primary-200">
                        Private Key (Client-Side Only)
                      </label>
                      <div class="mt-1 relative">
                        <textarea
                          :value="generatedPrivateKey"
                          readonly
                          rows="2"
                          class="block w-full rounded-md px-3 py-2 text-warning-900 dark:text-warning-100 shadow-sm sm:text-sm font-mono bg-warning-100 dark:bg-warning-900/40 border-warning-300 dark:border-warning-700"
                        ></textarea>
                      </div>
                      <p class="mt-1 text-xs text-text-tertiary">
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

                <!-- Preshared Key -->
                <div>
                  <div class="flex items-center justify-between">
                    <label class="block text-sm font-medium text-text">
                      Preshared Key <span class="text-xs text-text-tertiary">(Optional - Extra Security)</span>
                    </label>
                    <button
                      v-if="modalMode === 'add'"
                      type="button"
                      @click="generatePresharedKey"
                      class="inline-flex items-center gap-2 rounded-md bg-primary-600 px-3 py-1.5 text-xs font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 transition-colors"
                    >
                      <KeyIcon class="h-4 w-4" />
                      Generate Preshared Key
                    </button>
                  </div>
                  <div class="mt-1">
                    <textarea
                      v-model="formData.preshared_key"
                      rows="2"
                      :readonly="modalMode === 'edit'"
                      :disabled="modalMode === 'edit'"
                      :class="[
                        'block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm font-mono border-border',
                        modalMode === 'edit' ? 'bg-surface-secondary cursor-not-allowed opacity-75' : 'bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500'
                      ]"
                      :placeholder="modalMode === 'edit' ? 'Preshared key is set but cannot be displayed for security reasons' : 'Optional preshared key for post-quantum security'"
                    ></textarea>
                  </div>
                  <p class="mt-1 text-xs text-text-tertiary">
                    {{ modalMode === 'edit' ? 'For security, preshared keys cannot be viewed or modified after creation' : 'Adds an additional layer of symmetric encryption (recommended for high-security environments)' }}
                  </p>
                </div>
              </div>

              <!-- WireGuard Interface IP & Endpoint -->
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
                  <p class="mt-1 text-xs text-text-tertiary">Peer's IPv4 address in the VPN tunnel</p>
                </div>

                <div>
                  <label class="block text-sm font-medium text-text">
                    Endpoint <span class="text-xs text-text-tertiary">(Optional)</span>
                  </label>
                  <div class="mt-1">
                    <input
                      v-model="formData.endpoint"
                      type="text"
                      class="block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm font-mono border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500"
                      placeholder="192.168.1.100:51820"
                    />
                  </div>
                  <p class="mt-1 text-xs text-text-tertiary">IP:Port for peer endpoint</p>
                </div>
              </div>

              <!-- IPv6 Address (Optional) -->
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
                <p class="mt-1 text-xs text-text-tertiary">Peer's IPv6 address in the VPN tunnel</p>
              </div>

              <!-- Network Selector - Only shown for routing interfaces with Split Tunnel -->
              <div v-if="formData.tunnel_type === 'split' && isRoutingInterface">
                <NetworkSelector
                  v-model:serverNetworks="formData.server_networks"
                  v-model:peerNetworks="formData.peer_networks"
                  serverLabel="Server Networks"
                  peerLabel="Networks Behind Peer"
                  serverHelpText="Networks accessible through the VPN server. Added to the peer's AllowedIPs so traffic for these networks is routed through the WireGuard tunnel."
                  peerHelpText="Networks that exist behind this peer (e.g., a branch office LAN). Added to the server's routing table so traffic for these networks is sent through this peer's tunnel."
                />
              </div>

              <!-- Allowed IPs — editable in BOTH full and split tunnel modes.
                   Edit changes which networks the client routes through the
                   tunnel. Saved to peer.server_networks; specific networks
                   switch the peer to split tunnel on next config generation. -->
              <div v-if="!isRoutingInterface && !isProviderInterface">
                <div class="flex items-center justify-between">
                  <AppTooltip text="The [Peer] AllowedIPs string the client's downloaded .conf file contains — what the client routes through the tunnel. Edit to change which networks are tunneled. Saved to peer.server_networks; the runtime config generator combines this with the v0.8.1.185 ::/0 default-claim to produce the final .conf value.">
                  <label
                    class="block text-sm font-medium text-text"
                   
                  >
                    Allowed IPs (in client .conf)
                    <span class="text-xs text-text-tertiary">(Comma-separated)</span>
                  </label>
                  </AppTooltip>
                  <button
                    type="button"
                    @click="showAllowedIpsGenerator = true"
                    class="inline-flex items-center gap-2 rounded-md bg-primary-600 px-3 py-1.5 text-xs font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 transition-colors"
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
                    placeholder="0.0.0.0/0, ::/0"
                  />
                </div>
                <p class="mt-1 text-xs text-text-tertiary">
                  Edit to change which networks the client routes through the tunnel.
                  An empty value or "0.0.0.0/0, ::/0" yields full tunnel; specific
                  networks switch the peer to split tunnel automatically.
                  Cryptokey routing IPs (peer's own host IPs) come from the IPv4/IPv6 fields above.
                </p>
              </div>

              <!-- Full Tunnel Info - shown for full tunnel mode (and not for overlay_providers) -->
              <div v-if="formData.tunnel_type === 'full' && !isProviderInterface" class="rounded-md bg-primary-50 dark:bg-primary-900/20 p-4 border border-primary-200 dark:border-primary-800">
                <div class="flex items-start gap-3">
                  <div class="flex-shrink-0">
                    <svg class="h-5 w-5 text-primary-600 dark:text-primary-400" fill="currentColor" viewBox="0 0 20 20">
                      <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clip-rule="evenodd" />
                    </svg>
                  </div>
                  <div>
                    <h3 class="text-sm font-medium text-info-800 dark:text-info-200">Full Tunnel Mode</h3>
                    <p v-if="isOverlayClientInterfaceSelected" class="mt-1 text-sm text-primary-700 dark:text-primary-300">
                      All traffic from this peer will be routed through the VPN exit provider for maximum anonymity.
                      Bypass networks (configured separately) will still be routed directly.
                    </p>
                    <p v-else class="mt-1 text-sm text-primary-700 dark:text-primary-300">
                      All traffic from this peer will be routed through the VPN. No network selection needed.
                    </p>
                  </div>
                </div>
              </div>

              <!-- Bypass Networks (only for overlay_clients interfaces) -->
              <BypassNetworkSelector
                v-if="isOverlayClientInterfaceSelected"
                v-model="formData.bypass_networks"
              />

              <!-- Persistent Keepalive -->
              <div>
                <label class="block text-sm font-medium text-text">
                  Persistent Keepalive <span class="text-xs text-text-tertiary">(seconds)</span>
                </label>
                <div class="mt-1">
                  <NumberInput
                    v-model="formData.persistent_keepalive"
                    :min="0"
                    :max="65535"
                    placeholder="25"
                    size="md"
                  />
                </div>
                <p class="mt-1 text-xs text-text-tertiary">Recommended: 25 for NAT traversal</p>
              </div>

              <!-- DNS Only flag (overlay routing exclusion) -->
              <!-- Mirrors the toggle in WireGuardPeerEditModal so both edit
                   surfaces can flip the flag and stay in sync with the
                   exit-point row badges. -->
              <div v-if="modalMode === 'edit'" class="flex items-start gap-3 p-3 rounded-md bg-surface-secondary">
                <AppSwitch
                  v-model="formData.dns_only"
                  label="DNS Only"
                  description="Exclude this exit from standard overlay routing (geo, latency, round-robin, failover). It will still be available for DNS routing policies."
                />
              </div>

              <!-- Error Message -->
              <div v-if="formError" class="rounded-md bg-primary-50 dark:bg-primary-900/20 p-4">
                <div class="flex">
                  <div class="flex-shrink-0">
                    <XCircleIcon class="h-5 w-5 text-error-400" aria-hidden="true" />
                  </div>
                  <div class="ml-3">
                    <h3 class="text-sm font-medium text-error-800 dark:text-error-400">{{ formError }}</h3>
                  </div>
                </div>
              </div>
            </div>

            <!-- Form Actions -->
            <div class="mt-5 sm:mt-6 flex flex-col-reverse sm:flex-row sm:justify-end gap-3">
              <button
                type="button"
                @click="closeModal"
                :disabled="saving"
                class="inline-flex justify-center rounded-md bg-surface-secondary px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed"
              >
                Cancel
              </button>
              <button
                type="submit"
                :disabled="saving"
                class="inline-flex justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <span v-if="!saving">{{ modalMode === 'add' ? 'Add Peer' : 'Save Changes' }}</span>
                <span v-else class="flex items-center">
                  <div class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-solid border-white border-r-transparent mr-2"></div>
                  Saving...
                </span>
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>
  </div>

  <!-- Delete Confirmation Modal -->
  <TransitionRoot as="template" :show="deleteConfirmOpen">
    <Dialog as="div" class="relative z-50" @close="cancelDelete">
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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
              <div>
                <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-error-100 dark:bg-error-900/20">
                  <ExclamationCircleIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                </div>
                <div class="mt-3 text-center sm:mt-5">
                  <DialogTitle as="h3" class="text-base font-semibold leading-6 text-text">
                    Delete Peer
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="text-sm text-text-secondary">
                      Are you sure you want to delete peer
                      <span class="font-semibold text-text">
                        {{ peerToDelete?.peer_name || peerToDelete?.public_key?.substring(0, 12) }}
                      </span>?
                      This action cannot be undone. The peer will be removed from the WireGuard interface and will no longer be able to connect.
                    </p>
                  </div>

                  <!-- Error Message -->
                  <div v-if="formError" class="mt-4 rounded-md bg-primary-50 dark:bg-primary-900/20 p-3">
                    <div class="flex">
                      <div class="flex-shrink-0">
                        <ExclamationCircleIcon class="h-5 w-5 text-error-400 dark:text-error-500" aria-hidden="true" />
                      </div>
                      <div class="ml-3">
                        <p class="text-sm text-error-700 dark:text-error-400">{{ formError }}</p>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
              <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
                <button
                  type="button"
                  @click="confirmDeletePeer"
                  :disabled="deleting"
                  class="inline-flex w-full justify-center rounded-md bg-error-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-error-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-error-600 disabled:opacity-50 disabled:cursor-not-allowed sm:col-start-2"
                >
                  <span v-if="!deleting">Delete</span>
                  <span v-else class="flex items-center">
                    <div class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-solid border-white border-r-transparent mr-2"></div>
                    Deleting...
                  </span>
                </button>
                <button
                  type="button"
                  @click="cancelDelete"
                  :disabled="deleting"
                  class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed sm:col-start-1 sm:mt-0"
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

  <!-- Client Config Download Modal -->
  <ClientConfigDownloadModal
    v-if="selectedPeerForConfig"
    :is-open="configDownloadModalOpen"
    :peer="selectedPeerForConfig"
    @close="closeConfigDownloadModal"
  />

  <!-- Peer Routing Config Modal -->
  <PeerRoutingConfig
    v-if="selectedPeerForRouting"
    :is-open="routingConfigModalOpen"
    :peer="selectedPeerForRouting"
    :provider-interface-id="overlayProviderInterfaceId"
    :server-interface-id="selectedPeerForRouting?.interface_id"
    @close="closeRoutingConfig"
    @saved="handleRoutingConfigSaved"
  />

  <!-- Peer Clone/Move Dialog -->
  <PeerCloneMoveDialog
    :is-open="cloneMoveDialogOpen"
    :peer-ids="cloneMovePeerIds"
    :selected-peers="cloneMoveSelectedPeers"
    :source-interface-id="cloneMoveSourceInterfaceId"
    @close="cloneMoveDialogOpen = false"
    @completed="onCloneMoveCompleted"
  />

  <!-- Geolocation Tooltip -->
  <GeolocationTooltip
    :geo-data="tooltipGeoData"
    :target-element="tooltipTargetElement"
    :is-visible="tooltipVisible"
  />

  <!-- Bulk Actions Component for Client Peers -->
  <PeerBulkActions
    :selected-peers="selectedPeers"
    :interface-id="currentInterfaceId"
    @clear-selection="clearSelection"
    @bulk-operation-complete="handleBulkOperationComplete"
  />

  <!-- Bulk Actions Component for Exit Points -->
  <PeerBulkActions
    :selected-peers="selectedExitPoints"
    :interface-id="exitPointInterfaceId"
    @clear-selection="clearExitPointSelection"
    @bulk-operation-complete="handleExitPointBulkOperationComplete"
  />

  <!-- Simple Add Peer Modal -->
  <AddSimplePeerModal
    :open="simpleAddModalOpen"
    :interfaces="availableInterfacesForSelect"
    :users="users"
    :default-interface-id="defaultInterfaceIdForModal"
    @close="simpleAddModalOpen = false"
    @created="handleSimplePeerCreated"
  />

  <!-- Allowed IPs Generator Modal (for Add Manually dialog) -->
  <AllowedIpsGeneratorModal
    :open="showAllowedIpsGenerator"
    :initial-allowed-ips="formData.allowed_ips"
    :tunnel-type="formData.tunnel_type"
    @close="showAllowedIpsGenerator = false"
    @apply="handleAllowedIpsGenerated"
  />

</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { apiRequest } from '@/config/api.js'
import { Menu, MenuButton, MenuItem, MenuItems, Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Switch, SwitchGroup, SwitchLabel } from '@headlessui/vue'
import {
  UsersIcon,
  CheckCircleIcon,
  XCircleIcon,
  QuestionMarkCircleIcon,
  GlobeAltIcon,
  PlusIcon,
  MagnifyingGlassIcon,
  ArrowPathIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  PencilIcon,
  TrashIcon,
  ArrowDownTrayIcon,
  DocumentIcon,
  TableCellsIcon,
  Squares2X2Icon,
  KeyIcon,
  MapIcon,
  ExclamationCircleIcon,
  ClipboardDocumentIcon,
  CloudArrowUpIcon,
  ArrowUpTrayIcon,
  DocumentDuplicateIcon,
  ClockIcon,
  HeartIcon,
  ArrowPathRoundedSquareIcon,
  UserGroupIcon,
  BoltIcon,
  SparklesIcon,
  XMarkIcon,
  ExclamationTriangleIcon,
  ArrowsRightLeftIcon
} from '@heroicons/vue/24/outline'
import { CheckIcon } from '@heroicons/vue/20/solid'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import PeerTypeSelector from '@/components/peers/PeerTypeSelector.vue'
import ClientConfigDownloadModal from '@/components/peers/ClientConfigDownloadModal.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'
import BypassNetworkSelector from '@/components/peers/BypassNetworkSelector.vue'
import PeersGeoGraph from '@/components/peers/PeersGeoGraph.vue'
import PeerBulkActions from '@/components/peers/PeerBulkActions.vue'
import PeerTemplatesTab from '@/components/peers/PeerTemplatesTab.vue'
import PeerCloneMoveDialog from '@/components/peers/PeerCloneMoveDialog.vue'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import MassDeleteIndicator from '@/components/ui/MassDeleteIndicator.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import GeolocationTooltip from '@/components/ui/GeolocationTooltip.vue'
import PeerRoutingConfig from '@/components/overlay/PeerRoutingConfig.vue'
import ConnectClientsTab from '@/components/peers/ConnectClientsTab.vue'
import AddSimplePeerModal from '@/components/peers/AddSimplePeerModal.vue'
import AllowedIpsGeneratorModal from '@/components/peers/AllowedIpsGeneratorModal.vue'
import { useGeolocation } from '@/composables/useGeolocation'
import { useToast } from '@/composables/useToast'

const { showToast } = useToast()
import { listTemplatesByInterface, listPeerTemplates } from '@/services/peerTemplatesApi'
import overlayApi from '@/services/overlayApi'
import { listPeerBypassNetworks, addPeerBypassNetwork, deletePeerBypassNetwork } from '@/services/overlayClientRoutingApi.js'
import AppTooltip from '@/components/ui/AppTooltip.vue'

// Peer data interface
interface Peer {
  id: number
  peer_name: string
  peer_type?: string
  public_key: string
  interface_name: string
  interface_id: number
  wg_interface_ip?: string
  allowed_ips: string[]
  // Computed server-side: what the client's .conf [Peer] AllowedIPs string contains
  client_allowed_ips?: string
  peer_networks?: string
  server_networks?: string
  endpoint: string | null
  persistent_keepalive?: number
  is_connected: boolean
  in_config_file: boolean
  last_handshake_time: string | null
  user_id?: string
  transfer_rx?: number
  transfer_tx?: number
  latency_ms?: number
  health_status?: string
  interface_role?: string
  mtu_warning?: { severity: string; interface_mtu: number; recommended_mtu: number } | null
  provider_country_code?: string
  provider_city?: string
}

// Interface data interface
interface InterfaceData {
  id: number
  interface_name: string
  status: string
}

const peers = ref<Peer[]>([])
const interfaces = ref<InterfaceData[]>([])
const loading = ref(false)
const connectTabRef = ref(null)
const error = ref('')

// View mode (table or cards)
const viewMode = ref<'table' | 'cards' | 'geo'>('table')

// Active tab (URL-synced via child route path)
const route = useRoute()
const router = useRouter()
const peerPathToTab: Record<string, string> = { 'clients': 'clients', 'connect': 'connect', 'exitpoints': 'exitpoints', 'geo': 'geo', 'templates': 'templates' }
const getTabFromPath = () => {
  const segment = route.path.split('/').filter(Boolean).pop() || ''
  return peerPathToTab[segment] || 'clients'
}
const activeTab = ref<'clients' | 'connect' | 'exitpoints' | 'geo' | 'templates'>(getTabFromPath() as any)

watch(activeTab, (newTab) => {
  const targetPath = `/vpn/wireguard/peers/${newTab}`
  if (route.path !== targetPath) router.replace(targetPath)
})
watch(() => route.path, () => {
  const tab = getTabFromPath()
  if (tab !== activeTab.value) activeTab.value = tab as any
})

// Exit Points tab state
const exitPointsViewMode = ref<'table' | 'cards' | 'geo' | 'history'>('table')
const exitPointSearch = ref('')

// Exit Points Filters
const exitPointsFilters = ref({
  interface: 'all',
  status: 'all'
})

// Exit Points Sorting (default: peer_name ascending)
const exitPointSortColumn = ref<string | null>('latency_ms')
const exitPointSortOrder = ref<'asc' | 'desc' | null>('asc')

// Sorting (Clients tab)
const sortColumn = ref<string | null>('peer_name')
const sortOrder = ref<'asc' | 'desc' | null>('asc')

// Filters
const filters = ref({
  interface: 'all',
  status: 'all',
  search: ''
})

// Pagination - Standard Clients
const peersPage = ref(1)
const peersPerPage = ref(20)

// Pagination - VPN Exit Points
const exitPointsPage = ref(1)
const exitPointsPerPage = ref(20)

// Modal state
const modalOpen = ref(false)
const modalMode = ref<'add' | 'edit'>('add')
const selectedPeer = ref<Peer | null>(null)
const saving = ref(false)
const formError = ref('')

// Simple Add Peer Modal state
const simpleAddModalOpen = ref(false)

// Config download modal state
const configDownloadModalOpen = ref(false)
const selectedPeerForConfig = ref<Peer | null>(null)

// Delete confirmation modal state
const deleteConfirmOpen = ref(false)
const peerToDelete = ref<Peer | null>(null)
const deleting = ref(false)

// Routing config modal state
const routingConfigModalOpen = ref(false)
const selectedPeerForRouting = ref<Peer | null>(null)
const overlayProviderInterfaceId = ref<number | null>(null)

// Peer clone/move dialog state
const cloneMoveDialogOpen = ref(false)
const cloneMovePeerIds = ref<number[]>([])
const cloneMoveSelectedPeers = ref<any[]>([])
const cloneMoveSourceInterfaceId = ref(0)

// Allowed IPs generator modal state (for Add Manually dialog)
const showAllowedIpsGenerator = ref(false)

// Endpoint History state
interface EndpointHistoryEntry {
  id: number
  event_type: string
  created_at: string
  peer_id?: number
  peer_name?: string
  peer_country?: string
  old_status?: string
  new_status?: string
  exit_peer_id?: number
  exit_peer_name?: string
  exit_endpoint?: string
  exit_country?: string
  latency_ms?: number
  routing_policy?: string
  trigger_reason?: string
  agent_id?: string
  event_summary?: string
}

const historyData = ref<EndpointHistoryEntry[]>([])
const historyLoading = ref(false)
const historyError = ref('')
const historyTotalCount = ref(0)
const historyCurrentPage = ref(1)
const historyPageSize = ref(50)
// Stats from API - represents totals across ALL data for the time range, not just current page
const historyStatsFromApi = ref<{ health_changes: number; client_reroutes: number; client_assignments: number } | null>(null)

const historyFilters = ref({
  eventType: '',
  hours: '24'
})

// History sorting
const historySortColumn = ref<string | null>('created_at')
const historySortOrder = ref<'asc' | 'desc' | null>('desc')

// History time range options for button group
const historyTimeRanges = [
  { label: '1H', value: '1' },
  { label: '1D', value: '24' },
  { label: '1W', value: '168' },
  { label: '1M', value: '720' }
]

// History event type labels for dropdown
const historyEventTypeLabels: Record<string, string> = {
  'health_change': 'Health Changes',
  'client_assignment': 'Client Assignments',
  'client_reroute': 'Client Reroutes'
}

// Form data
const formData = ref({
  peer_name: '',
  peer_type: 'other',
  interface_id: '',
  public_key: '',
  wg_interface_ip: '',
  wg_interface_ipv6: '',
  tunnel_type: 'full',
  peer_networks: '',
  server_networks: '',
  allowed_ips: '',  // For server/standard/overlay_clients split tunnel
  endpoint: '',
  persistent_keepalive: 0,
  preshared_key: '',
  user_id: '',
  overlay_autostart: true,
  bypass_networks: '',
  routing_policy: null,
  round_robin_region: null,
  round_robin_interval: null,
  // dns_only mirrors the badge in /vpn/unified/exits — peers flagged here
  // are excluded from overlay routing (geo, latency, round-robin, failover)
  // and only used for DNS routing policies.
  dns_only: false
})

// Peer name validation constants
// Linux interface names are limited to IFNAMSIZ-1 = 15 bytes (not characters!)
// The peer name becomes the WireGuard interface name inside namespace
const PEER_NAME_MAX_BYTES = 15
const PEER_NAME_FORBIDDEN_CHARS = /[\/\s\0]/  // slash, whitespace, null byte
const PEER_NAME_FORBIDDEN_START = /^[0-9]/     // should not start with digit

// Computed: Peer name validation
// CRITICAL: Strict validation only applies to overlay_providers interfaces
// because the peer name becomes the namespace interface name (ns-XX-YYY)
// For all other interface types (server, routing, overlay_clients), peer name is just a label
const peerNameValidation = computed(() => {
  const name = formData.value.peer_name
  if (!name || name.trim() === '') {
    return { valid: true, error: '' }  // Optional field
  }

  // Only apply strict validation for overlay_providers interfaces
  const isOverlayProvider = isProviderInterface.value

  if (!isOverlayProvider) {
    // For non-overlay-provider interfaces, peer name is just a label - no strict validation needed
    return { valid: true, error: '' }
  }

  // STRICT VALIDATION for overlay_providers interfaces (namespace creation)
  // Check for forbidden characters
  if (PEER_NAME_FORBIDDEN_CHARS.test(name)) {
    return { valid: false, error: 'Name cannot contain / (slash), spaces or special characters' }
  }

  // Check for starting with digit (can cause issues with some tools)
  if (PEER_NAME_FORBIDDEN_START.test(name)) {
    return { valid: false, error: 'Name should not start with a number' }
  }

  // Check byte length (UTF-8 characters like ü take 2 bytes)
  const byteLength = new TextEncoder().encode(name).length
  if (byteLength > PEER_NAME_MAX_BYTES) {
    return {
      valid: false,
      error: `Name too long: ${byteLength}/${PEER_NAME_MAX_BYTES} bytes (max 15 bytes for Linux interface names)`
    }
  }

  return { valid: true, error: '', byteLength }
})

// Computed: Peer name byte count for live display
const peerNameByteCount = computed(() => {
  const name = formData.value.peer_name
  if (!name) return 0
  return new TextEncoder().encode(name).length
})

// Generated private key (shown only once)
const generatedPrivateKey = ref('')

// Template state
const selectedTemplateId = ref<number | null>(null)
const availableTemplates = ref<any[]>([])
const templateFirstMode = ref(false)
const allTemplates = ref<any[]>([])

// Geolocation
const {
  geolocationAvailable,
  checkGeolocationStatus,
  batchLookupIPs
} = useGeolocation()

const geolocationData = ref<Map<string, any>>(new Map())
const tooltipVisible = ref(false)
const tooltipGeoData = ref(null)
const tooltipTargetElement = ref(null)

// VPN Provider config upload state
const providerConfigFileName = ref('')
const configFileInput = ref<HTMLInputElement | null>(null)
const dragOver = ref(false)

// Multi-select state for bulk operations
const selectedPeers = ref<Peer[]>([])

// Multi-select state for Exit Points bulk operations
const selectedExitPoints = ref<Peer[]>([])

// Computed: Available interfaces for filter
const availableInterfaces = computed(() => {
  const interfaceNames = new Set(peers.value.map(p => p.interface_name))
  return Array.from(interfaceNames).sort()
})

// Computed: Available interfaces for exit points filter
const availableExitPointInterfaces = computed(() => {
  const interfaceNames = new Set(exitPointPeers.value.map(p => p.interface_name))
  return Array.from(interfaceNames).sort()
})

// Computed: Available interfaces for modal select
const availableInterfacesForSelect = computed(() => {
  return Array.isArray(interfaces.value) ? interfaces.value : []
})

// Computed: Default interface ID for add modals (pre-fill with overlay_clients or single interface)
const defaultInterfaceIdForModal = computed(() => {
  const ifaces = availableInterfacesForSelect.value
  if (ifaces.length === 1) return ifaces[0].id
  const overlayClient = ifaces.find((i: any) => i.interface_role === 'overlay_clients')
  return overlayClient?.id || null
})

// Computed: Selected interface object (for detecting overlay_providers role)
const selectedInterfaceForPeer = computed(() => {
  if (!formData.value.interface_id) return null
  return availableInterfacesForSelect.value.find(
    (i: any) => i.id === parseInt(formData.value.interface_id)
  ) || null
})

// Computed: Check if selected interface is overlay_providers (VPN Provider Interface)
const isProviderInterface = computed(() => {
  return selectedInterfaceForPeer.value?.interface_role === 'overlay_providers'
})

// Computed: Check if selected interface is overlay_clients (VPN Client Interface with exit routing)
const isOverlayClientInterfaceSelected = computed(() => {
  return selectedInterfaceForPeer.value?.interface_role === 'overlay_clients'
})

// Computed: Check if selected interface is routing (site-to-site VPN)
const isRoutingInterface = computed(() => {
  return selectedInterfaceForPeer.value?.interface_role === 'routing'
})

// Computed: Check if selected interface is server/standard (needs Allowed IPs field for split tunnel)
const isServerOrStandardInterface = computed(() => {
  const role = selectedInterfaceForPeer.value?.interface_role
  return role === 'server' || role === 'standard' || !role
})

// Computed: Map interface names to their roles
const interfaceRoleMap = computed(() => {
  const map: Record<string, string> = {}
  interfaces.value.forEach((iface: any) => {
    map[iface.interface_name] = iface.interface_role || ''
  })
  return map
})

// Computed: Client peers (excluding overlay_providers interfaces and connect_client peers)
const clientPeers = computed(() => {
  return peers.value.filter(peer => {
    const role = interfaceRoleMap.value[peer.interface_name]
    return role !== 'overlay_providers' && peer.peer_type !== 'connect_client'
  })
})

// Computed: Stats (for Clients tab - uses filtered results when filters are active)
const stats = computed(() => {
  // Check if any filter is active
  const hasActiveFilters = filters.value.interface !== 'all' ||
                           filters.value.status !== 'all' ||
                           filters.value.search !== ''

  const sourceData = hasActiveFilters ? filteredPeers.value : clientPeers.value

  const total = sourceData.length
  const connected = sourceData.filter(p => p.is_connected).length
  const disconnected = total - connected
  // Count ALL interfaces with status 'active' (not just those with clients)
  const activeInterfaces = interfaces.value.filter((iface: any) => iface.status === 'active').length

  // Also provide unfiltered totals for comparison
  const unfilteredTotal = clientPeers.value.length
  const isFiltered = hasActiveFilters && total !== unfilteredTotal

  return {
    total,
    connected,
    disconnected,
    activeInterfaces,
    isFiltered,
    unfilteredTotal
  }
})

// Computed: Exit point peers (only overlay_providers interfaces)
const exitPointPeers = computed(() => {
  return peers.value.filter(peer => {
    const role = interfaceRoleMap.value[peer.interface_name]
    return role === 'overlay_providers'
  })
})

// Computed: Client peers count for tab badge
const clientPeersCount = computed(() => clientPeers.value.length)

// Computed: Connect client peers (peer_type === 'connect_client')
const connectClientPeers = computed(() => {
  return peers.value.filter(peer => peer.peer_type === 'connect_client')
})

// Computed: Connect clients count for tab badge
const connectClientsCount = computed(() => connectClientPeers.value.length)

// Gateway URL for enrollment commands
const gatewayUrl = computed(() => window.location.origin)

// Computed: Exit point peers count for tab badge
const exitPointPeersCount = computed(() => exitPointPeers.value.length)

// Computed: Exit point stats (uses filtered results when filters are active)
const exitPointStats = computed(() => {
  // Use filtered results if any filter is active, otherwise use all exit points
  const hasActiveFilters = exitPointsFilters.value.interface !== 'all' ||
                           exitPointsFilters.value.status !== 'all' ||
                           exitPointSearch.value !== ''

  const sourceData = hasActiveFilters ? filteredExitPoints.value : exitPointPeers.value

  const total = sourceData.length
  const connected = sourceData.filter(p => p.is_connected).length
  const healthy = sourceData.filter(p => p.is_connected && p.health_status === 'healthy').length
  // Count unique countries from endpoint geolocation data
  const countryCodes = sourceData
    .map(p => {
      if (p.endpoint) {
        const geo = getGeoData(p.endpoint)
        return geo?.country_code
      }
      return null
    })
    .filter(Boolean)
  const countries = new Set(countryCodes).size

  // Also provide unfiltered totals for comparison
  const unfilteredTotal = exitPointPeers.value.length
  const isFiltered = hasActiveFilters && total !== unfilteredTotal

  return { total, connected, healthy, countries, isFiltered, unfilteredTotal }
})

// Computed: Filtered exit points (with search and filters)
const filteredExitPoints = computed(() => {
  let result = exitPointPeers.value

  // Apply interface filter
  if (exitPointsFilters.value.interface !== 'all') {
    result = result.filter(peer => peer.interface_name === exitPointsFilters.value.interface)
  }

  // Apply status filter
  if (exitPointsFilters.value.status !== 'all') {
    if (exitPointsFilters.value.status === 'connected') {
      result = result.filter(peer => peer.is_connected)
    } else if (exitPointsFilters.value.status === 'disconnected') {
      result = result.filter(peer => !peer.is_connected)
    }
  }

  // Apply search filter
  if (exitPointSearch.value) {
    const search = exitPointSearch.value.toLowerCase()
    result = result.filter(peer =>
      peer.peer_name?.toLowerCase().includes(search) ||
      peer.provider_country_code?.toLowerCase().includes(search) ||
      peer.provider_city?.toLowerCase().includes(search) ||
      peer.endpoint?.toLowerCase().includes(search)
    )
  }

  return result
})

// Computed: Sorted and filtered exit points
const sortedExitPoints = computed(() => {
  let sorted = [...filteredExitPoints.value]

  if (exitPointSortColumn.value && exitPointSortOrder.value) {
    sorted.sort((a: any, b: any) => {
      let aVal = a[exitPointSortColumn.value!]
      let bVal = b[exitPointSortColumn.value!]

      // Special handling for latency_ms: treat disconnected/unhealthy peers as 0
      if (exitPointSortColumn.value === 'latency_ms') {
        const aIsValid = a.is_connected && a.health_status === 'healthy'
        const bIsValid = b.is_connected && b.health_status === 'healthy'
        if (!aIsValid) aVal = 0
        if (!bIsValid) bVal = 0
      }

      if (aVal === null || aVal === undefined) return 1
      if (bVal === null || bVal === undefined) return -1

      if (typeof aVal === 'string' && typeof bVal === 'string') {
        return exitPointSortOrder.value === 'asc'
          ? aVal.localeCompare(bVal)
          : bVal.localeCompare(aVal)
      }

      if (typeof aVal === 'number' && typeof bVal === 'number') {
        return exitPointSortOrder.value === 'asc' ? aVal - bVal : bVal - aVal
      }

      // Boolean sorting for is_connected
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

// Computed: Total pages for Exit Points
const exitPointsTotalPages = computed(() => {
  return Math.ceil(sortedExitPoints.value.length / exitPointsPerPage.value)
})

// Computed: Paginated exit points
const paginatedExitPoints = computed(() => {
  const start = (exitPointsPage.value - 1) * exitPointsPerPage.value
  const end = start + exitPointsPerPage.value
  return sortedExitPoints.value.slice(start, end)
})

// Computed: Filtered peers (for Clients tab - excludes overlay_providers)
const filteredPeers = computed(() => {
  return clientPeers.value.filter(peer => {
    // Interface filter
    if (filters.value.interface !== 'all' && peer.interface_name !== filters.value.interface) {
      return false
    }

    // Status filter
    if (filters.value.status === 'connected' && !peer.is_connected) {
      return false
    }
    if (filters.value.status === 'disconnected' && peer.is_connected) {
      return false
    }

    // Search filter
    if (filters.value.search) {
      const search = filters.value.search.toLowerCase()
      return (
        peer.peer_name?.toLowerCase().includes(search) ||
        peer.public_key.toLowerCase().includes(search) ||
        peer.interface_name.toLowerCase().includes(search) ||
        peer.allowed_ips?.some(ip => ip.toLowerCase().includes(search))
      )
    }

    return true
  })
})

// Computed: Sorted and filtered peers
const sortedPeers = computed(() => {
  let sorted = [...filteredPeers.value]

  if (sortColumn.value && sortOrder.value) {
    sorted.sort((a: any, b: any) => {
      const aVal = a[sortColumn.value!]
      const bVal = b[sortColumn.value!]

      if (aVal === null || aVal === undefined) return 1
      if (bVal === null || bVal === undefined) return -1

      if (typeof aVal === 'string' && typeof bVal === 'string') {
        return sortOrder.value === 'asc'
          ? aVal.localeCompare(bVal)
          : bVal.localeCompare(aVal)
      }

      if (typeof aVal === 'number' && typeof bVal === 'number') {
        return sortOrder.value === 'asc' ? aVal - bVal : bVal - aVal
      }

      // Boolean sorting for is_connected
      if (typeof aVal === 'boolean' && typeof bVal === 'boolean') {
        return sortOrder.value === 'asc'
          ? (aVal === bVal ? 0 : aVal ? -1 : 1)
          : (aVal === bVal ? 0 : aVal ? 1 : -1)
      }

      return 0
    })
  }

  return sorted
})

// Computed: Total pages
const peersTotalPages = computed(() => {
  return Math.ceil(sortedPeers.value.length / peersPerPage.value)
})

// Computed: Paginated peers
const paginatedPeers = computed(() => {
  const start = (peersPage.value - 1) * peersPerPage.value
  const end = start + peersPerPage.value
  return sortedPeers.value.slice(start, end)
})

// Sort function (Clients tab)
const sortBy = (column: string) => {
  if (sortColumn.value === column) {
    // Same column clicked: cycle through states
    if (sortOrder.value === 'asc') {
      sortOrder.value = 'desc'
    } else if (sortOrder.value === 'desc') {
      // Third click: clear sorting
      sortColumn.value = null
      sortOrder.value = null
    }
  } else {
    // Different column clicked: start with ascending
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

// Sort function (VPN Exit Points tab)
const sortExitPointsBy = (column: string) => {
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

// History sorting function
const sortHistoryBy = (column: string) => {
  if (historySortColumn.value === column) {
    // Same column clicked: cycle through states
    if (historySortOrder.value === 'asc') {
      historySortOrder.value = 'desc'
    } else if (historySortOrder.value === 'desc') {
      // Third click: reset to default (created_at desc)
      historySortColumn.value = 'created_at'
      historySortOrder.value = 'desc'
    }
  } else {
    // Different column clicked: start with ascending
    historySortColumn.value = column
    historySortOrder.value = 'asc'
  }
}

// Sorted history data computed property
const sortedHistoryData = computed(() => {
  if (!historySortColumn.value || !historySortOrder.value) {
    return historyData.value
  }

  return [...historyData.value].sort((a, b) => {
    const column = historySortColumn.value as keyof EndpointHistoryEntry
    let aVal = a[column]
    let bVal = b[column]

    // Handle null/undefined values
    if (aVal === null || aVal === undefined) aVal = ''
    if (bVal === null || bVal === undefined) bVal = ''

    // Handle date comparison
    if (column === 'created_at') {
      aVal = new Date(aVal as string).getTime()
      bVal = new Date(bVal as string).getTime()
    }

    // Handle numeric comparison
    if (column === 'latency_ms') {
      aVal = Number(aVal) || 0
      bVal = Number(bVal) || 0
    }

    // String comparison for other columns
    if (typeof aVal === 'string' && typeof bVal === 'string') {
      aVal = aVal.toLowerCase()
      bVal = bVal.toLowerCase()
    }

    if (aVal < bVal) return historySortOrder.value === 'asc' ? -1 : 1
    if (aVal > bVal) return historySortOrder.value === 'asc' ? 1 : -1
    return 0
  })
})

// Helper functions
const formatBytes = (bytes: number): string => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

const truncateKey = (key: string) => {
  if (!key) return 'N/A'
  return `${key.substring(0, 12)}...${key.substring(key.length - 12)}`
}

const extractPeerIP = (peer: any) => {
  const ips = peer.allowed_ips
  if (!ips) return null
  const list = Array.isArray(ips) ? ips : String(ips).split(',')
  for (const entry of list) {
    const trimmed = entry.trim()
    if (trimmed.includes('.') && (trimmed.endsWith('/32') || !trimmed.includes('/'))) {
      return trimmed.replace('/32', '')
    }
  }
  for (const entry of list) {
    const trimmed = entry.trim()
    if (trimmed.includes(':') && (trimmed.endsWith('/128') || !trimmed.includes('/'))) {
      return trimmed.replace('/128', '')
    }
  }
  return list[0]?.trim() || null
}

// Truncate IP for display - shows IPv4 full, truncates IPv6 middle
const truncateIP = (ip: string | null) => {
  if (!ip) return null
  // IPv4: show as-is (short enough)
  if (ip.includes('.') && !ip.includes(':')) return ip
  // IPv6: truncate middle (e.g. fd43:43:45::ffff:ffff:ffff:ffff -> fd43:43:45::...ffff)
  if (ip.length > 24) {
    return ip.substring(0, 14) + '...' + ip.substring(ip.length - 6)
  }
  return ip
}

const copyToClipboard = async (text: string) => {
  try {
    await navigator.clipboard.writeText(text)
  } catch (err) {
    console.error('Failed to copy:', err)
  }
}

const getStatusBadge = (isConnected: boolean) => {
  return isConnected
    ? 'bg-primary-600/10 text-primary-700 ring-primary-600/20 dark:bg-primary-400/10 dark:text-primary-400 dark:ring-primary-400/30'
    : 'bg-surface-tertiary text-text-secondary ring-border'
}

// Format networks summary - show first network + count of additional
const formatNetworksSummary = (networks: string) => {
  if (!networks) return '-'
  const networkList = networks.split(',').map(n => n.trim()).filter(n => n)
  if (networkList.length === 0) return '-'
  if (networkList.length === 1) return networkList[0]
  return `${networkList[0]} +${networkList.length - 1} more`
}

// Health status helper functions
const getHealthStatusIcon = (healthStatus?: string) => {
  if (!healthStatus || healthStatus === 'unknown') return QuestionMarkCircleIcon
  if (healthStatus === 'healthy') return CheckCircleIcon
  if (healthStatus === 'unhealthy') return XCircleIcon
  return QuestionMarkCircleIcon
}

const getHealthStatusClass = (healthStatus?: string) => {
  if (!healthStatus || healthStatus === 'unknown') return 'text-text-tertiary'
  if (healthStatus === 'healthy') return 'text-success-500 dark:text-success-400'
  if (healthStatus === 'unhealthy') return 'text-error-500 dark:text-error-400'
  return 'text-text-tertiary'
}

const getHealthStatusTooltip = (healthStatus?: string) => {
  if (!healthStatus || healthStatus === 'unknown') return 'Health status unknown'
  if (healthStatus === 'healthy') return 'Healthy - Internet connectivity working'
  if (healthStatus === 'unhealthy') return 'Unhealthy - No internet connectivity'
  return 'Health status unknown'
}

// Latency helper functions
const getLatencyClass = (latency: number) => {
  if (latency < 50) return 'text-primary-600 dark:text-primary-400'
  if (latency < 100) return 'text-primary-600 dark:text-primary-400'
  if (latency < 200) return 'text-primary-600 dark:text-primary-400'
  return 'text-primary-600 dark:text-primary-400'
}

const getLatencyBarClass = (latency: number) => {
  if (latency < 50) return 'bg-primary-500'
  if (latency < 100) return 'bg-primary-500'
  if (latency < 200) return 'bg-primary-500'
  return 'bg-primary-500'
}

// Key generation functions
const generateKeyPair = async () => {
  try {
    // Call backend API to generate WireGuard keypair
    const response = await apiRequest('/api/v1/wireguard/generate-keypair', {
      method: 'POST'
    })

    if (response.private_key && response.public_key) {
      generatedPrivateKey.value = response.private_key
      formData.value.public_key = response.public_key
    } else {
      console.error('Invalid response from key generation API')
      showToast('Failed to generate key pair: Invalid response', 'error')
    }
  } catch (err: any) {
    console.error('Failed to generate key pair:', err)
    showToast('Failed to generate key pair: ' + (err.message || 'Unknown error'), 'error')
  }
}

const copyPrivateKey = async () => {
  if (!generatedPrivateKey.value) return

  try {
    await navigator.clipboard.writeText(generatedPrivateKey.value)
    showToast('Private key copied to clipboard', 'success')
  } catch (err) {
    console.error('Failed to copy private key:', err)
    showToast('Failed to copy to clipboard', 'error')
  }
}

const generatePresharedKey = async () => {
  try {
    // Call backend API to generate WireGuard preshared key
    const response = await apiRequest('/api/v1/wireguard/generate-psk', {
      method: 'POST'
    })

    if (response.preshared_key) {
      formData.value.preshared_key = response.preshared_key
    } else {
      console.error('Invalid response from preshared key generation API')
      showToast('Failed to generate preshared key: Invalid response', 'error')
    }
  } catch (err: any) {
    console.error('Failed to generate preshared key:', err)
    showToast('Failed to generate preshared key: ' + (err.message || 'Unknown error'), 'error')
  }
}

// Endpoint History Functions
const loadEndpointHistory = async () => {
  historyLoading.value = true
  historyError.value = ''

  try {
    const params: Record<string, any> = {
      limit: historyPageSize.value,
      offset: (historyCurrentPage.value - 1) * historyPageSize.value,
      hours: parseInt(historyFilters.value.hours)
    }

    if (historyFilters.value.eventType) {
      params.event_type = historyFilters.value.eventType
    }

    const response = await overlayApi.getEndpointHistory(params)
    historyData.value = response.history || []
    historyTotalCount.value = response.total_count || 0
    // Store stats from API response for accurate totals across all pages
    if (response.stats) {
      historyStatsFromApi.value = response.stats
    }
  } catch (err: any) {
    historyError.value = err.message || 'Failed to load history'
  } finally {
    historyLoading.value = false
  }
}

// Filter history by event type (called when clicking stat cards)
const filterByEventType = (eventType: string) => {
  // Toggle filter: if already selected, clear it to show all
  if (historyFilters.value.eventType === eventType) {
    historyFilters.value.eventType = ''
  } else {
    historyFilters.value.eventType = eventType
  }
  // Reset to first page when filtering
  historyCurrentPage.value = 1
  loadEndpointHistory()
}

const historyPreviousPage = () => {
  if (historyCurrentPage.value > 1) {
    historyCurrentPage.value--
    loadEndpointHistory()
  }
}

const historyNextPage = () => {
  if (historyCurrentPage.value * historyPageSize.value < historyTotalCount.value) {
    historyCurrentPage.value++
    loadEndpointHistory()
  }
}

const historyStats = computed(() => {
  // Use API stats when available (accurate totals for the entire time range)
  if (historyStatsFromApi.value) {
    return {
      healthChanges: historyStatsFromApi.value.health_changes,
      reroutes: historyStatsFromApi.value.client_reroutes,
      assignments: historyStatsFromApi.value.client_assignments
    }
  }
  // Fallback to counting current page data (less accurate but works as backup)
  const healthChanges = historyData.value.filter(e => e.event_type === 'health_change').length
  const reroutes = historyData.value.filter(e => e.event_type === 'client_reroute').length
  const assignments = historyData.value.filter(e => e.event_type === 'client_assignment').length
  return { healthChanges, reroutes, assignments }
})

const formatHistoryDate = (timestamp: string) => {
  const date = new Date(timestamp)
  return date.toLocaleDateString()
}

const formatHistoryTime = (timestamp: string) => {
  const date = new Date(timestamp)
  return date.toLocaleTimeString()
}

const getCountryFlag = (countryCode: string | undefined) => {
  if (!countryCode || countryCode.length !== 2) return ''
  const codePoints = countryCode
    .toUpperCase()
    .split('')
    .map(char => 127397 + char.charCodeAt(0))
  return String.fromCodePoint(...codePoints)
}

const formatEventType = (eventType: string) => {
  const labels: Record<string, string> = {
    'health_change': 'Health Change',
    'client_assignment': 'Assignment',
    'client_reroute': 'Reroute'
  }
  return labels[eventType] || eventType
}

// Determine if a health change is an upgrade, downgrade, or unknown
// Status priority: healthy > degraded > unhealthy > unknown
const getHealthChangeDirection = (oldStatus: string | undefined, newStatus: string | undefined): 'upgrade' | 'downgrade' | 'unknown' => {
  const statusPriority: Record<string, number> = {
    'healthy': 3,
    'degraded': 2,
    'unhealthy': 1,
    'unknown': 0
  }

  const oldPriority = statusPriority[oldStatus || 'unknown'] ?? 0
  const newPriority = statusPriority[newStatus || 'unknown'] ?? 0

  if (newPriority > oldPriority) return 'upgrade'
  if (newPriority < oldPriority) return 'downgrade'
  return 'unknown'
}

// Get formatted label for health change direction
const formatHealthChangeLabel = (entry: EndpointHistoryEntry): string => {
  if (entry.event_type !== 'health_change') {
    return formatEventType(entry.event_type)
  }

  const direction = getHealthChangeDirection(entry.old_status, entry.new_status)
  if (direction === 'upgrade') return 'Upgrade'
  if (direction === 'downgrade') return 'Downgrade'
  return 'Health Change'
}

// Get badge class for health change based on direction
const getHealthChangeBadgeClass = (entry: EndpointHistoryEntry): string => {
  if (entry.event_type !== 'health_change') {
    return getEventBadgeClass(entry.event_type)
  }

  const direction = getHealthChangeDirection(entry.old_status, entry.new_status)

  if (direction === 'upgrade') {
    return 'text-success-700 bg-success-50 ring-success-600/20 dark:text-success-400 dark:bg-success-400/10'
  }
  if (direction === 'downgrade') {
    return 'text-error-700 bg-error-50 ring-error-600/20 dark:text-error-400 dark:bg-error-400/10'
  }
  // unknown
  return 'text-warning-700 bg-warning-50 ring-warning-600/20 dark:text-warning-400 dark:bg-warning-400/10'
}

const formatTrigger = (trigger: string | undefined) => {
  const labels: Record<string, string> = {
    'health_check': 'Health Check',
    'health_check_stabilized': 'Health Check',
    'unhealthy_exit': 'Unhealthy Exit',
    'round_robin_rotation': 'Round Robin',
    'manual': 'Manual'
  }
  return labels[trigger || ''] || trigger || '-'
}

const getEventBadgeClass = (eventType: string) => {
  const classes: Record<string, string> = {
    'health_change': 'text-warning-700 bg-warning-50 ring-warning-600/20 dark:text-warning-400 dark:bg-warning-400/10',
    'client_assignment': 'text-info-700 bg-info-50 ring-info-600/20 dark:text-info-400 dark:bg-info-400/10',
    'client_reroute': 'text-secondary-700 bg-secondary-50 ring-secondary-600/20 dark:text-secondary-400 dark:bg-secondary-400/10'
  }
  return classes[eventType] || 'text-text-secondary bg-surface-tertiary ring-border'
}

const getTriggerBadgeClass = (trigger: string | undefined) => {
  const classes: Record<string, string> = {
    'health_check': 'text-success-700 bg-success-50 ring-success-600/20 dark:text-success-400 dark:bg-success-400/10',
    'health_check_stabilized': 'text-success-700 bg-success-50 ring-success-600/20 dark:text-success-400 dark:bg-success-400/10',
    'unhealthy_exit': 'text-error-700 bg-error-50 ring-error-600/20 dark:text-error-400 dark:bg-error-400/10',
    'round_robin_rotation': 'text-secondary-700 bg-secondary-50 ring-secondary-600/20 dark:text-secondary-400 dark:bg-secondary-400/10',
    'manual': 'text-info-700 bg-info-50 ring-info-600/20 dark:text-info-400 dark:bg-info-400/10'
  }
  return classes[trigger || ''] || 'text-text-secondary bg-surface-tertiary ring-border'
}

const exportHistoryToCSV = () => {
  const headers = ['Timestamp', 'Event Type', 'Peer Name', 'Exit Point', 'Exit Country', 'Latency (ms)', 'Trigger', 'Summary']
  const rows = historyData.value.map(entry => [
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
  a.download = `endpoint-history-${new Date().toISOString()}.csv`
  a.click()
  window.URL.revokeObjectURL(url)
}

// Load peers from dedicated API
const loadPeers = async () => {
  loading.value = true
  error.value = ''

  try {
    // Load peers from new dedicated API
    const peersResponse = await apiRequest('/api/v1/peers')
    const peersData = Array.isArray(peersResponse) ? peersResponse : []

    // Load interfaces for dropdown
    const interfacesResponse = await apiRequest('/api/v1/interfaces')
    const interfacesData = Array.isArray(interfacesResponse) ? interfacesResponse : []

    // Store interfaces for select dropdown (include interface_role for provider detection)
    interfaces.value = interfacesData.map((iface: any) => ({
      id: iface.id,
      interface_name: iface.interface_name,
      interface_role: iface.interface_role,
      status: iface.status
    }))

    // Map peers data
    peers.value = peersData.map((peer: any) => ({
      id: peer.id,
      peer_name: peer.peer_name || '',
      peer_type: peer.peer_type || 'other',
      public_key: peer.public_key,
      interface_name: peer.interface_name,
      interface_id: peer.interface_id,
      wg_interface_ip: peer.wg_interface_ip || '',
      allowed_ips: peer.allowed_ips || [],
      // Computed by gateway via ComputeWGClientAllowedIPsBase: the [Peer]
      // AllowedIPs string the client's downloaded .conf actually contains
      // (split-tunnel networks or full-tunnel default). Required by the
      // edit modal so the user sees what's in their .conf, not the
      // server-side cryptokey IPs (which duplicate wg_interface_ip).
      client_allowed_ips: peer.client_allowed_ips || '',
      peer_networks: peer.peer_networks || '',
      server_networks: peer.server_networks || '',
      endpoint: peer.endpoint || null,
      persistent_keepalive: peer.persistent_keepalive || 0,
      user_id: peer.user_id || null,
      is_connected: peer.is_connected || false,
      in_config_file: peer.in_config_file !== undefined ? peer.in_config_file : true,
      last_handshake_time: peer.last_handshake_time || null,
      latency_ms: peer.latency_ms || 0,
      health_status: peer.health_status || 'unknown',
      interface_role: peer.interface_role || 'server',
      mtu_warning: peer.mtu_warning || null,
      transfer_rx: peer.transfer_rx || 0,
      transfer_tx: peer.transfer_tx || 0
    }))

    // Load geolocation data for peer endpoints
    await loadGeolocationData()
  } catch (err: any) {
    console.error('Error loading peers:', err)
    error.value = err.message || 'Failed to load peers'
  } finally {
    loading.value = false
  }
}

// Load geolocation data for peer endpoints
const loadGeolocationData = async () => {
  // Check if geolocation is available
  await checkGeolocationStatus()
  if (!geolocationAvailable.value) {
    return
  }

  // Extract unique IPs from peer endpoints
  const endpointIPs: string[] = []
  peers.value.forEach(peer => {
    if (peer.endpoint) {
      // Extract IP from endpoint
      // Format: "IP:port" for IPv4 or "[IPv6]:port" for IPv6
      let ip = peer.endpoint

      // Check if it's IPv6 with brackets
      if (ip.startsWith('[')) {
        // Extract IPv6 from [IPv6]:port format
        const match = ip.match(/^\[([^\]]+)\]/)
        if (match) {
          ip = match[1]
        }
      } else {
        // IPv4: split at last colon to remove port
        const lastColon = ip.lastIndexOf(':')
        if (lastColon !== -1) {
          ip = ip.substring(0, lastColon)
        }
      }

      if (ip && !endpointIPs.includes(ip)) {
        endpointIPs.push(ip)
      }
    }
  })

  if (endpointIPs.length === 0) {
    return
  }

  // Batch lookup all IPs
  const results = await batchLookupIPs(endpointIPs)
  geolocationData.value = results
}

// Get geolocation data for an IP
const getGeoData = (endpoint: string | null) => {
  if (!endpoint || !geolocationAvailable.value) return null

  // Extract IP from endpoint
  // Format: "IP:port" for IPv4 or "[IPv6]:port" for IPv6
  let ip = endpoint

  // Check if it's IPv6 with brackets
  if (ip.startsWith('[')) {
    // Extract IPv6 from [IPv6]:port format
    const match = ip.match(/^\[([^\]]+)\]/)
    if (match) {
      ip = match[1]
    }
  } else {
    // IPv4: split at last colon to remove port
    const lastColon = ip.lastIndexOf(':')
    if (lastColon !== -1) {
      ip = ip.substring(0, lastColon)
    }
  }

  return geolocationData.value.get(ip) || null
}

// Tooltip handlers
const showTooltip = (event: MouseEvent, endpoint: string | null) => {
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

// Modal functions
const openAddModal = () => {
  modalMode.value = 'add'
  selectedPeer.value = null
  formError.value = ''
  generatedPrivateKey.value = ''

  // Reset template state
  selectedTemplateId.value = null
  availableTemplates.value = []

  // Reset form
  formData.value = {
    peer_name: '',
    peer_type: 'other',
    interface_id: '',
    public_key: '',
    wg_interface_ip: '',
    wg_interface_ipv6: '',
    tunnel_type: 'full',
    peer_networks: '',
    server_networks: '',
    allowed_ips: '',  // For server/standard/overlay_clients split tunnel
    endpoint: '',
    persistent_keepalive: 0,
    preshared_key: '',
    user_id: '',
    // VPN Provider specific fields
    provider_country_code: '',
    provider_city: '',
    provider_private_key: '',  // Private key from VPN provider .conf file
    overlay_autostart: true,   // Auto-start namespace on boot (for overlay_providers)
    // VPN Exit Networks fields (for overlay_clients)
    bypass_networks: '',
    routing_policy: null,
    round_robin_region: null,
    round_robin_interval: null,
    dns_only: false
  }

  modalOpen.value = true

  // Pre-fill interface if a default is available, then trigger IP suggestion
  if (defaultInterfaceIdForModal.value) {
    formData.value.interface_id = defaultInterfaceIdForModal.value.toString()
    suggestNextAvailableIPForInlineModal(defaultInterfaceIdForModal.value)
  }
}

// Open Add Peer modal with focus on template selection
const openAddModalWithTemplate = async () => {
  // Use same setup as regular add modal
  openAddModal()

  // Enable template-first mode
  templateFirstMode.value = true

  // Load all available templates
  await loadAllTemplates()

  // User workflow: Select template → Interface auto-filled → Complete remaining fields
}

// Select interface in inline "Add Manually" modal and auto-suggest IPs
const selectInterfaceForManualAdd = async (iface: any) => {
  formData.value.interface_id = iface.id.toString()
  await suggestNextAvailableIPForInlineModal(iface.id)
}

// Auto-suggest next available IPv4/IPv6 for inline "Add Manually" modal
const suggestNextAvailableIPForInlineModal = async (interfaceId: number) => {
  try {
    const iface = availableInterfacesForSelect.value.find((i: any) => i.id === interfaceId)
    if (!iface) return

    // address can be a string or array — normalize to find IPv4 and IPv6
    const addresses = Array.isArray((iface as any).address) ? (iface as any).address : [(iface as any).address].filter(Boolean)
    const ipv4Addr = addresses.find((a: string) => /^\d+\.\d+\.\d+\.\d+\//.test(a)) || ''
    const ipv6Addr = (iface as any).address_ipv6 || addresses.find((a: string) => /^[a-fA-F0-9:]+\//.test(a) && a.includes(':')) || ''

    const addrMatch = ipv4Addr.match(/^(\d+\.\d+\.\d+)\.(\d+)\/(\d+)/)
    if (!addrMatch) return

    const networkPrefix = addrMatch[1]
    const interfaceHost = parseInt(addrMatch[2])

    // Fetch peers for this interface
    const allPeers = await apiRequest(`/api/v1/peers?interface_id=${interfaceId}`)
    const peers = Array.isArray(allPeers) ? allPeers.filter((p: any) => p.interface_id === interfaceId) : []
    const usedIPs = new Set<number>()
    usedIPs.add(interfaceHost)

    peers.forEach((peer: any) => {
      const wgIP = peer.wg_interface_ip || ''
      const wgMatch = wgIP.match(new RegExp(`^${networkPrefix.replace(/\./g, '\\.')}\\.(\\d+)`))
      if (wgMatch) usedIPs.add(parseInt(wgMatch[1]))
      // Also check allowed_ips
      const allowedIPs = Array.isArray(peer.allowed_ips) ? peer.allowed_ips : (typeof peer.allowed_ips === 'string' ? peer.allowed_ips.split(',') : [])
      allowedIPs.forEach((ip: string) => {
        const m = ip.trim().match(new RegExp(`^${networkPrefix.replace(/\./g, '\\.')}\\.(\\d+)`))
        if (m) usedIPs.add(parseInt(m[1]))
      })
    })

    // Find next available IPv4
    for (let i = 2; i < 255; i++) {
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
        // Non-critical
      }
    }
  } catch (e) {
    console.error('Failed to suggest next available IP:', e)
  }
}

// Open Simple Add Peer modal
const openSimpleAddModal = () => {
  simpleAddModalOpen.value = true
}

// Handle peer created from Simple Add Modal
const handleSimplePeerCreated = () => {
  simpleAddModalOpen.value = false
  loadPeers()
}

// Handle allowed IPs generated from the modal
const handleAllowedIpsGenerated = (generatedIPs: string) => {
  formData.value.allowed_ips = generatedIPs
  showAllowedIpsGenerator.value = false
}

// Handle VPN Provider config file upload (.conf from Mullvad, NordVPN, etc.)
const handleProviderConfigUpload = (event: Event) => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return

  providerConfigFileName.value = file.name

  const reader = new FileReader()
  reader.onload = (e) => {
    const content = e.target?.result as string
    if (!content) return

    // Parse WireGuard config file
    const config = parseWireGuardConfig(content)

    // Fill form fields from parsed config
    if (config.peerPublicKey) {
      formData.value.public_key = config.peerPublicKey
    }
    if (config.endpoint) {
      formData.value.endpoint = config.endpoint
    }
    if (config.presharedKey) {
      formData.value.preshared_key = config.presharedKey
    }
    if (config.persistentKeepalive) {
      formData.value.persistent_keepalive = config.persistentKeepalive
    }

    // Extract IPv4 and IPv6 addresses from the [Interface] Address field
    if (config.address) {
      const addresses = config.address.split(',').map(a => a.trim())
      for (const addr of addresses) {
        if (addr.includes(':')) {
          // IPv6 address
          formData.value.wg_interface_ipv6 = addr
        } else if (addr.includes('.')) {
          // IPv4 address
          formData.value.wg_interface_ip = addr
        }
      }
    }

    // Store the provider's private key (CRITICAL for namespace-based routing)
    if (config.privateKey) {
      formData.value.provider_private_key = config.privateKey
    }

    // For VPN providers, default to full tunnel (0.0.0.0/0)
    formData.value.tunnel_type = 'full'
    formData.value.peer_networks = '0.0.0.0/0, ::/0'

    // Try to extract country code from filename (e.g., "mullvad-de1.conf" -> "DE")
    const countryMatch = file.name.match(/[-_]([a-z]{2})[\d-_]/i)
    if (countryMatch) {
      formData.value.provider_country_code = countryMatch[1].toUpperCase()
    }

    // Try to extract city from filename (e.g., "mullvad-de-ber.conf" -> "Berlin")
    const cityAbbreviations: Record<string, string> = {
      'ber': 'Berlin', 'fra': 'Frankfurt', 'muc': 'Munich', 'ham': 'Hamburg',
      'ams': 'Amsterdam', 'lon': 'London', 'par': 'Paris', 'zur': 'Zurich',
      'nyc': 'New York', 'lax': 'Los Angeles', 'chi': 'Chicago', 'mia': 'Miami',
      'tok': 'Tokyo', 'sgp': 'Singapore', 'syd': 'Sydney'
    }
    const cityMatch = file.name.match(/[-_]([a-z]{3})[-_\d.]/i)
    if (cityMatch) {
      const cityAbbr = cityMatch[1].toLowerCase()
      if (cityAbbreviations[cityAbbr]) {
        formData.value.provider_city = cityAbbreviations[cityAbbr]
      }
    }

    // Generate peer name from filename ONLY if not already set by user
    // Convert to uppercase and replace spaces/underscores with hyphens for namespace compatibility
    if (!formData.value.peer_name || formData.value.peer_name.trim() === '') {
      const baseName = file.name
        .replace(/\.conf$/i, '')
        .replace(/[\s_]+/g, '-')  // Replace spaces and underscores with hyphens
        .toUpperCase()
      formData.value.peer_name = baseName
    }

  }
  reader.readAsText(file)

  // Reset input so same file can be uploaded again
  input.value = ''
}

// Handle drag and drop for config files
const handleConfigDrop = (event: DragEvent) => {
  dragOver.value = false
  const files = event.dataTransfer?.files
  if (!files || files.length === 0) return

  const file = files[0]
  if (!file.name.endsWith('.conf')) {
    console.warn('[PeersView] Dropped file is not a .conf file:', file.name)
    return
  }

  // Create a synthetic event to reuse the existing handler
  const syntheticEvent = {
    target: { files: [file] }
  } as unknown as Event

  handleProviderConfigUpload(syntheticEvent)
}

// Parse WireGuard .conf file content
const parseWireGuardConfig = (content: string) => {
  const result: {
    privateKey?: string
    address?: string
    dns?: string
    peerPublicKey?: string
    endpoint?: string
    allowedIPs?: string
    presharedKey?: string
    persistentKeepalive?: number
  } = {}

  let inPeerSection = false
  const lines = content.split('\n')

  for (const line of lines) {
    const trimmed = line.trim()

    if (trimmed.toLowerCase() === '[peer]') {
      inPeerSection = true
      continue
    }
    if (trimmed.toLowerCase() === '[interface]') {
      inPeerSection = false
      continue
    }

    const match = trimmed.match(/^(\w+)\s*=\s*(.+)$/i)
    if (!match) continue

    const [, key, value] = match
    const keyLower = key.toLowerCase()
    const valueTrimmed = value.trim()

    if (inPeerSection) {
      // Peer section - this is the VPN provider's server
      switch (keyLower) {
        case 'publickey':
          result.peerPublicKey = valueTrimmed
          break
        case 'endpoint':
          result.endpoint = valueTrimmed
          break
        case 'allowedips':
          result.allowedIPs = valueTrimmed
          break
        case 'presharedkey':
          result.presharedKey = valueTrimmed
          break
        case 'persistentkeepalive':
          result.persistentKeepalive = parseInt(valueTrimmed, 10)
          break
      }
    } else {
      // Interface section - our local config (usually not needed for provider peer)
      switch (keyLower) {
        case 'privatekey':
          result.privateKey = valueTrimmed
          break
        case 'address':
          result.address = valueTrimmed
          break
        case 'dns':
          result.dns = valueTrimmed
          break
      }
    }
  }

  return result
}

// Load next free IP when interface is selected
const loadNextFreeIP = async (interfaceId: string) => {
  if (!interfaceId) return

  try {
    const response = await apiRequest(`/api/interfaces/${interfaceId}/next-free-ip`)
    if (response.ipv4) {
      formData.value.wg_interface_ip = response.ipv4
    }
    if (response.ipv6) {
      formData.value.wg_interface_ipv6 = response.ipv6
    }
  } catch (err) {
    console.error('Failed to fetch next free IP:', err)
  }
}

// Load templates for selected interface
const loadTemplatesForInterface = async (interfaceId: string) => {
  if (!interfaceId) {
    availableTemplates.value = []
    return
  }

  try {
    const response = await listTemplatesByInterface(parseInt(interfaceId))
    // Handle API response format: {success: true, data: [...], count: n}
    if (response && response.data && Array.isArray(response.data)) {
      availableTemplates.value = response.data
    } else if (Array.isArray(response)) {
      availableTemplates.value = response
    } else {
      availableTemplates.value = []
    }
  } catch (err) {
    console.error('Failed to load templates:', err)
    availableTemplates.value = []
  }
}

// Load all templates (for template-first workflow)
const loadAllTemplates = async () => {
  try {
    const response = await listPeerTemplates()
    // Handle API response format: {success: true, data: [...], count: n}
    if (response && response.data && Array.isArray(response.data)) {
      allTemplates.value = response.data
    } else if (Array.isArray(response)) {
      allTemplates.value = response
    } else {
      allTemplates.value = []
    }
  } catch (err) {
    console.error('Failed to load all templates:', err)
    allTemplates.value = []
  }
}

// Apply template to form
const applyTemplate = (template: any) => {
  selectedTemplateId.value = template.id

  // If in template-first mode, set the interface from template
  if (templateFirstMode.value && template.interface_id) {
    formData.value.interface_id = template.interface_id.toString()
    templateFirstMode.value = false // Exit template-first mode after selection
  }

  // Apply template values to form
  formData.value.tunnel_type = template.tunnel_type
  formData.value.persistent_keepalive = template.persistent_keepalive || 0

  // Apply networks (convert arrays to comma-separated strings)
  if (template.server_networks && template.server_networks.length > 0) {
    formData.value.server_networks = template.server_networks.join(', ')
  }
  if (template.peer_networks && template.peer_networks.length > 0) {
    formData.value.peer_networks = template.peer_networks.join(', ')
  }

  // Apply VPN Exit Networks fields (for overlay_clients templates)
  if (template.bypass_networks && template.bypass_networks.length > 0) {
    formData.value.bypass_networks = template.bypass_networks.join(', ')
  }
  if (template.routing_policy) {
    formData.value.routing_policy = template.routing_policy
  }
  if (template.round_robin_region) {
    formData.value.round_robin_region = template.round_robin_region
  }
  if (template.round_robin_interval) {
    formData.value.round_robin_interval = template.round_robin_interval
  }
}

// Clear template selection
const clearTemplate = () => {
  selectedTemplateId.value = null

  // Reset template-related fields (keep IPs and keys)
  formData.value.tunnel_type = 'full'
  formData.value.server_networks = ''
  formData.value.peer_networks = ''
  formData.value.persistent_keepalive = 0
  formData.value.bypass_networks = ''
  formData.value.routing_policy = null
  formData.value.round_robin_region = null
  formData.value.round_robin_interval = null
}

// Watch for interface selection changes
watch(() => formData.value.interface_id, (newInterfaceId) => {
  if (modalMode.value === 'add' && newInterfaceId) {
    loadNextFreeIP(newInterfaceId)
    loadTemplatesForInterface(newInterfaceId)
  }
})

const openEditModal = async (peer: Peer) => {
  modalMode.value = 'edit'
  selectedPeer.value = peer
  formError.value = ''
  generatedPrivateKey.value = ''

  // Determine client type from server_networks
  // For overlay_clients interfaces:
  //   - peer_bypass_networks (separate table) = server-side routing (IP rules for direct access)
  //   - server_networks (peer field) = client-side split-tunnel AllowedIPs
  //   - If server_networks is empty: Full tunnel (0.0.0.0/0, ::/0) - all traffic through VPN exit
  //   - If server_networks is set: Split tunnel - only these networks through VPN exit
  // For other interfaces: server_networks defines split tunnel networks
  const isOverlayClient = isOverlayClientInterface(peer.interface_id)

  // Split tunnel if server_networks is defined (now works for ALL interface types including overlay_clients)
  const isSplitClient = peer.server_networks && peer.server_networks.trim().length > 0

  // Extract IPv4 and IPv6 from allowed_ips ONLY
  // Peers do NOT have wg_interface_ip - only allowed_ips
  // allowed_ips stores as ["10.100.110.5/32", "fd42:42:42::5/128"] (array) or "10.100.110.5/32,fd42:42:42::5/128" (comma-separated string)
  let ipv4 = ''
  let ipv6 = ''


  // Parse allowed_ips to extract IPv4 and IPv6
  if (peer.allowed_ips && peer.allowed_ips.length > 0) {
    const allowedIpsArray = Array.isArray(peer.allowed_ips)
      ? peer.allowed_ips
      : peer.allowed_ips.split(',').map(ip => ip.trim())


    for (const ip of allowedIpsArray) {
      const trimmedIp = ip.trim()
      if (trimmedIp.includes(':') && !ipv6) {
        ipv6 = trimmedIp
      } else if (trimmedIp.includes('.') && !ipv4) {
        ipv4 = trimmedIp
      }
    }
  }


  // Populate form with peer data. allowed_ips reflects the client-side
  // [Peer] AllowedIPs from the API's computed client_allowed_ips field, so
  // the user sees what's actually in their downloaded .conf — NOT the
  // server-side cryptokey IPs (which are already shown in the wg_interface_ip
  // / wg_interface_ipv6 fields above and would just duplicate). The displayed
  // input is read-only; to change tunneled networks, the user edits Server
  // Networks (NetworkSelector) or Excluded Networks below.
  formData.value = {
    peer_name: peer.peer_name || '',
    peer_type: peer.peer_type || 'other',
    interface_id: peer.interface_id.toString(),
    public_key: peer.public_key,
    wg_interface_ip: ipv4,
    wg_interface_ipv6: ipv6,
    tunnel_type: isSplitClient ? 'split' : 'full',
    peer_networks: peer.peer_networks || '',
    server_networks: peer.server_networks || '',
    allowed_ips: peer.client_allowed_ips || '',
    endpoint: peer.endpoint || '',
    persistent_keepalive: peer.persistent_keepalive || 0,
    preshared_key: '', // Not editable through UI for security
    user_id: peer.user_id || '',
    bypass_networks: '',
    dns_only: peer.dns_only === true
  }

  // Load bypass networks for overlay_clients interfaces
  if (isOverlayClient) {
    try {
      const bypassData = await listPeerBypassNetworks(peer.id)
      if (bypassData && bypassData.networks && bypassData.networks.length > 0) {
        formData.value.bypass_networks = bypassData.networks.map((n: any) => n.network).join(', ')
      }
    } catch (error) {
      console.error('Failed to load bypass networks:', error)
    }
  }


  modalOpen.value = true
}

const closeModal = () => {
  modalOpen.value = false
  selectedPeer.value = null
  formError.value = ''
  providerConfigFileName.value = ''
}

// Handle click on peer in geo map - find full peer data and open edit modal
const handleGeoMapPeerClick = (geoNode: any, allPeersAtLocation?: any[]) => {

  // If multiple peers at location, use the first one (could be enhanced with a selection modal)
  const nodeToUse = geoNode

  // Extract numeric ID from geo-graph ID format (e.g., "peer-3930" -> 3930)
  let numericId: number | null = null
  if (nodeToUse.id) {
    if (typeof nodeToUse.id === 'string' && nodeToUse.id.startsWith('peer-')) {
      numericId = parseInt(nodeToUse.id.replace('peer-', ''), 10)
    } else if (typeof nodeToUse.id === 'number') {
      numericId = nodeToUse.id
    }
  }


  // Find the full peer data from our peers array by matching ID or name
  const fullPeer = peers.value.find(p =>
    p.id === numericId ||
    p.peer_name === nodeToUse.name ||
    (nodeToUse.interface_id && p.interface_id === nodeToUse.interface_id && p.peer_name === nodeToUse.name)
  )

  if (fullPeer) {
    openEditModal(fullPeer)
  } else {
    console.warn('[PeersView] Could not find full peer data for:', nodeToUse, 'numericId:', numericId)
  }
}

// Handle click on interface in geo map - navigate to interface detail
const handleGeoMapInterfaceClick = (geoNode: any, allInterfacesAtLocation?: any[]) => {

  // Extract numeric ID from geo-graph ID format (e.g., "interface-85" -> 85)
  let numericId: number | null = null
  if (geoNode.id) {
    if (typeof geoNode.id === 'string' && geoNode.id.startsWith('interface-')) {
      numericId = parseInt(geoNode.id.replace('interface-', ''), 10)
    } else if (typeof geoNode.id === 'number') {
      numericId = geoNode.id
    }
  }


  // Find the interface from our interfaces array
  const iface = interfaces.value.find((i: any) =>
    i.id === numericId ||
    i.interface_name === geoNode.name
  )

  if (iface) {
    // Navigate to the interfaces view with highlight
    router.push({ name: 'interfaces', query: { highlight: iface.id?.toString() } })
  } else {
    console.warn('[PeersView] Could not find interface data for:', geoNode, 'numericId:', numericId)
  }
}

// Peer clone/move dialog functions
const openCloneMoveDialog = (peersToClone: any[]) => {
  cloneMovePeerIds.value = peersToClone.map(p => p.id)
  cloneMoveSelectedPeers.value = peersToClone
  cloneMoveSourceInterfaceId.value = peersToClone[0]?.interface_id || 0
  cloneMoveDialogOpen.value = true
}

const onCloneMoveCompleted = () => {
  cloneMoveDialogOpen.value = false
  fetchPeers()
}

// Config download modal functions
const openConfigDownloadModal = (peer: Peer) => {
  // Simply pass the peer to the modal
  // The modal component will fetch the configuration data itself via the new API
  selectedPeerForConfig.value = peer
  configDownloadModalOpen.value = true
}

const closeConfigDownloadModal = () => {
  configDownloadModalOpen.value = false
  selectedPeerForConfig.value = null
}

// Routing config modal functions
const openRoutingConfig = (peer: Peer) => {
  selectedPeerForRouting.value = peer
  // Find the overlay_providers interface ID
  const providerInterface = interfaces.value.find(i => i.interface_role === 'overlay_providers')
  overlayProviderInterfaceId.value = providerInterface?.id || null
  routingConfigModalOpen.value = true
}

const closeRoutingConfig = () => {
  routingConfigModalOpen.value = false
  selectedPeerForRouting.value = null
}

const handleRoutingConfigSaved = (data: { peerId: number; policy: string }) => {
  // Optionally refresh peer data or show a notification
}

// Check if interface is overlay_clients type (for routing config button visibility)
const isOverlayClientInterface = (interfaceId: number): boolean => {
  const iface = interfaces.value.find(i => i.id === interfaceId)
  return iface?.interface_role === 'overlay_clients'
}

const incrementKeepalive = () => {
  const currentValue = formData.value.persistent_keepalive || 0

  // If currently 0 (disabled), set to 25 (recommended default)
  if (currentValue === 0) {
    formData.value.persistent_keepalive = 25
  } else {
    // Increment by 5, but not beyond max
    formData.value.persistent_keepalive = Math.min(currentValue + 5, 65535)
  }
}

const decrementKeepalive = () => {
  const currentValue = formData.value.persistent_keepalive || 0

  // Decrement by 5, but not below 0
  formData.value.persistent_keepalive = Math.max(currentValue - 5, 0)
}

const savePeer = async () => {
  saving.value = true
  formError.value = ''

  try {
    // Validate peer name (if provided) - important for Linux namespace/interface limits
    if (!peerNameValidation.value.valid) {
      formError.value = peerNameValidation.value.error
      saving.value = false
      return
    }

    // Validate wg_interface_ip (not required for VPN provider peers)
    if (!isProviderInterface.value) {
      if (!formData.value.wg_interface_ip || formData.value.wg_interface_ip.trim() === '') {
        formError.value = 'WireGuard Interface IP is required'
        saving.value = false
        return
      }
    } else {
      // For provider peers, endpoint and public_key are required
      if (!formData.value.endpoint || formData.value.endpoint.trim() === '') {
        formError.value = 'Endpoint is required for VPN provider peers'
        saving.value = false
        return
      }
      if (!formData.value.public_key || formData.value.public_key.trim() === '') {
        formError.value = 'Public Key is required for VPN provider peers'
        saving.value = false
        return
      }
    }

    // Validate tunnel type specific requirements
    if (formData.value.tunnel_type === 'split') {
      // For routing interfaces: require peer_networks or server_networks
      // For server/standard/overlay_clients: require allowed_ips
      // For overlay_providers: no network fields needed
      if (isRoutingInterface.value) {
        if (!formData.value.peer_networks && !formData.value.server_networks) {
          formError.value = 'For Split Tunnel on routing interfaces, at least one network must be configured'
          saving.value = false
          return
        }
      } else if (!isProviderInterface.value) {
        // Server/standard/overlay_clients need allowed_ips
        if (!formData.value.allowed_ips) {
          formError.value = 'For Split Tunnel, Allowed IPs must be configured'
          saving.value = false
          return
        }
      }
    }

    // Parse cryptokey allowed_ips (peer's own host IPs that the WG server
    // uses for cryptokey routing). For routing interfaces this is the
    // peer's own networks (peer_networks). For non-routing peers we leave
    // the array empty here and let the backend derive from wg_interface_ip
    // / wg_interface_ipv6 fields.
    //
    // CRITICAL: formData.value.allowed_ips is the CLIENT-side .conf value
    // (what the client routes through the tunnel). It is NOT appended to
    // the cryptokey allowed_ips array — that would corrupt server-side
    // routing. Instead it is persisted to server_networks below, where the
    // runtime config generator (wireguard_client_config.go) reads it to
    // emit the .conf [Peer] AllowedIPs string.
    let allowedIps: string[] = []
    if (isRoutingInterface.value) {
      allowedIps = formData.value.peer_networks
        ? formData.value.peer_networks.split(',').map(ip => ip.trim()).filter(ip => ip.length > 0)
        : []
    } else if (formData.value.peer_networks) {
      // Backward compatibility for other cases
      allowedIps = formData.value.peer_networks.split(',').map(ip => ip.trim()).filter(ip => ip.length > 0)
    }

    // Compute the server_networks value to persist. For non-routing /
    // non-provider peers the user edits this via the "Allowed IPs (.conf)"
    // field; that input maps directly to server_networks. For routing
    // interfaces the existing formData.server_networks (from the
    // NetworkSelector) wins.
    let serverNetworksValue: string | null = formData.value.server_networks?.trim() || null
    if (!isRoutingInterface.value && !isProviderInterface.value && formData.value.allowed_ips !== undefined) {
      const trimmed = (formData.value.allowed_ips || '').trim()
      serverNetworksValue = trimmed || null
    }

    // Prepare peer data - use optional chaining to handle null/undefined values
    const peerData: any = {
      peer_name: formData.value.peer_name,
      peer_type: formData.value.peer_type || 'other',
      wg_interface_ip: formData.value.wg_interface_ip?.trim() || null,
      wg_interface_ipv6: formData.value.wg_interface_ipv6?.trim() || null,
      tunnel_type: formData.value.tunnel_type,
      allowed_ips: allowedIps,
      peer_networks: formData.value.peer_networks?.trim() || null,
      server_networks: serverNetworksValue,
      endpoint: formData.value.endpoint?.trim() || null,
      persistent_keepalive: formData.value.persistent_keepalive || 0,
      user_id: formData.value.user_id || null
    }

    // Only ship dns_only on edit — the add path doesn't expose the toggle
    // and the backend treats absence as "no change".
    if (modalMode.value === 'edit') {
      peerData.dns_only = formData.value.dns_only === true
    }

    // Add VPN Exit Networks fields (for overlay_clients peers)
    if (formData.value.bypass_networks) {
      peerData.bypass_networks = formData.value.bypass_networks.trim()
    }
    if (formData.value.routing_policy) {
      peerData.routing_policy = formData.value.routing_policy
    }
    if (formData.value.round_robin_region) {
      peerData.round_robin_region = formData.value.round_robin_region
    }
    if (formData.value.round_robin_interval) {
      peerData.round_robin_interval = formData.value.round_robin_interval
    }

    // Add VPN Provider specific fields if this is a provider interface
    if (isProviderInterface.value) {
      peerData.provider_country_code = formData.value.provider_country_code?.toUpperCase() || null
      peerData.provider_city = formData.value.provider_city || null
      peerData.overlay_autostart = formData.value.overlay_autostart !== false  // Default true
      // Provider peers need their private key from the .conf file for namespace-based routing
      if (formData.value.provider_private_key) {
        peerData.private_key = formData.value.provider_private_key
      }
    }

    // KEYS PROTECTION: Only include keys if they are new or explicitly changed
    if (modalMode.value === 'add') {
      // CREATE mode: Always include all keys
      peerData.public_key = formData.value.public_key.trim()
      peerData.preshared_key = formData.value.preshared_key.trim() || null
      // For provider peers, private_key is already set from provider_private_key above
      // For regular peers, use generated key
      if (!isProviderInterface.value) {
        peerData.private_key = generatedPrivateKey.value || null
      }
    } else {
      // EDIT mode: Only include keys if they were changed
      // Check if public_key changed from original peer value
      if (selectedPeer.value && formData.value.public_key.trim() !== selectedPeer.value.public_key) {
        peerData.public_key = formData.value.public_key.trim()
      }
      // Only send preshared_key if user explicitly entered one (not empty)
      if (formData.value.preshared_key.trim()) {
        peerData.preshared_key = formData.value.preshared_key.trim()
      }
      // Only send private_key if newly generated in this session
      if (generatedPrivateKey.value) {
        peerData.private_key = generatedPrivateKey.value
      }
    }

    if (modalMode.value === 'add') {
      // Add new peer
      const interfaceId = parseInt(formData.value.interface_id)
      await apiRequest(`/api/interfaces/${interfaceId}/peers`, {
        method: 'POST',
        body: JSON.stringify(peerData)
      })
    } else if (selectedPeer.value) {
      // Update existing peer
      // CRITICAL: vpn_exit peers require special rename flow via agent
      // If peer_name changed for vpn_exit peer, call rename endpoint first
      const isVpnExitPeer = selectedPeer.value.peer_type === 'vpn_exit'
      const peerNameChanged = formData.value.peer_name !== selectedPeer.value.peer_name

      if (isVpnExitPeer && peerNameChanged) {
        // Call rename endpoint for vpn_exit peers (triggers agent namespace/config rename)
        await apiRequest(`/api/v1/peers/${selectedPeer.value.id}/rename`, {
          method: 'PUT',
          body: JSON.stringify({ new_peer_name: formData.value.peer_name })
        })
        // Remove peer_name from peerData since rename was already handled
        delete peerData.peer_name
      }

      // Update remaining peer metadata (or all metadata if not vpn_exit rename)
      await apiRequest(`/api/v1/peers/${selectedPeer.value.id}`, {
        method: 'PUT',
        body: JSON.stringify(peerData)
      })

      // Handle bypass networks for overlay_clients interfaces (stored in separate table)
      if (isOverlayClientInterface(selectedPeer.value.interface_id)) {
        // Get existing bypass networks
        try {
          const existingData = await listPeerBypassNetworks(selectedPeer.value.id)
          const existingNetworks = existingData?.networks || []

          // Parse new bypass networks from form
          const newNetworks = formData.value.bypass_networks
            ? formData.value.bypass_networks.split(',').map((n: string) => n.trim()).filter((n: string) => n)
            : []

          // Delete networks that are no longer in the list
          for (const existing of existingNetworks) {
            if (!newNetworks.includes(existing.network)) {
              await deletePeerBypassNetwork(selectedPeer.value.id, existing.network)
            }
          }

          // Add networks that are new
          const existingNetworkCidrs = existingNetworks.map((n: any) => n.network)
          for (const network of newNetworks) {
            if (!existingNetworkCidrs.includes(network)) {
              await addPeerBypassNetwork(selectedPeer.value.id, network)
            }
          }
        } catch (error) {
          console.error('Failed to update bypass networks:', error)
        }
      }
    }

    // Reload peers and close modal
    await loadPeers()
    closeModal()
  } catch (err: any) {
    console.error('Error saving peer:', err)
    formError.value = err.message || 'Failed to save peer'
  } finally {
    saving.value = false
  }
}

const deletePeer = (peer: Peer) => {
  peerToDelete.value = peer
  deleteConfirmOpen.value = true
}

const confirmDeletePeer = async () => {
  if (!peerToDelete.value) return

  deleting.value = true
  try {
    await apiRequest(`/api/v1/peers/${peerToDelete.value.id}`, {
      method: 'DELETE'
    })

    // Close modal
    deleteConfirmOpen.value = false
    peerToDelete.value = null

    // Wait for agent to process deletion and gateway to delete from DB
    // The deletion happens asynchronously: Gateway sends command to agent,
    // agent removes from config, agent sends success, gateway deletes from DB
    await new Promise(resolve => setTimeout(resolve, 1500))

    // Reload peers after deletion
    await loadPeers()
  } catch (err: any) {
    console.error('Error deleting peer:', err)
    formError.value = 'Failed to delete peer: ' + (err.message || 'Unknown error')
  } finally {
    deleting.value = false
  }
}

const cancelDelete = () => {
  deleteConfirmOpen.value = false
  peerToDelete.value = null
  formError.value = ''
}

// Multi-select functions for bulk operations
const togglePeerSelection = (peer: Peer) => {
  const index = selectedPeers.value.findIndex(p => p.id === peer.id)
  if (index > -1) {
    selectedPeers.value.splice(index, 1)
  } else {
    selectedPeers.value.push(peer)
  }
}

const selectAllPeers = () => {
  selectedPeers.value = [...paginatedPeers.value]
}

const clearSelection = () => {
  selectedPeers.value = []
}

const isPeerSelected = (peer: Peer) => {
  return selectedPeers.value.some(p => p.id === peer.id)
}

const handleBulkOperationComplete = (result: any) => {

  // Reload peers after bulk operation
  loadPeers()

  // Clear selection
  clearSelection()
}

// Exit Points Multi-select functions
const toggleExitPointSelection = (peer: Peer) => {
  const index = selectedExitPoints.value.findIndex(p => p.id === peer.id)
  if (index > -1) {
    selectedExitPoints.value.splice(index, 1)
  } else {
    selectedExitPoints.value.push(peer)
  }
}

const selectAllExitPoints = () => {
  selectedExitPoints.value = [...paginatedExitPoints.value]
}

const clearExitPointSelection = () => {
  selectedExitPoints.value = []
}

const isExitPointSelected = (peer: Peer) => {
  return selectedExitPoints.value.some(p => p.id === peer.id)
}

const handleExitPointBulkOperationComplete = (result: any) => {
  loadPeers()
  clearExitPointSelection()
}

// Computed: Get interface ID for Exit Points bulk operations (from first peer)
const exitPointInterfaceId = computed(() => {
  return sortedExitPoints.value[0]?.interface_id || 0
})

// Computed: Get interface ID for bulk operations (from first peer)
const currentInterfaceId = computed(() => {
  return filteredPeers.value[0]?.interface_id || 0
})

// Users list for assignment
const users = ref<Array<{id: string, email: string, full_name: string}>>([])

// Auto-refresh interval (30 seconds)
const AUTO_REFRESH_INTERVAL = 30000
let refreshIntervalId: ReturnType<typeof setInterval> | null = null

onMounted(async () => {
  await loadPeers()
  await loadUsers()
  await loadAllTemplates() // Load templates for badge count

  // Check for action query parameter to auto-open modals
  const actionParam = route.query.action as string
  if (actionParam === 'add') {
    openAddModal()
  }

  // Start auto-refresh interval
  refreshIntervalId = setInterval(() => {
    loadPeers()
  }, AUTO_REFRESH_INTERVAL)
})

onUnmounted(() => {
  // Clear auto-refresh interval
  if (refreshIntervalId) {
    clearInterval(refreshIntervalId)
    refreshIntervalId = null
  }
})

// Load users for peer assignment
const loadUsers = async () => {
  try {
    const data = await apiRequest('/api/v1/users')
    users.value = data.users || []
  } catch (error) {
    console.error('Failed to load users:', error)
  }
}
</script>

<style scoped>
/* Scoped styles for PeersView */
</style>

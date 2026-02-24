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
            <button
              @click="fetchConnections"
              :disabled="loading"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary disabled:opacity-50"
            >
              <ArrowPathIcon class="h-5 w-5" :class="{ 'animate-spin': loading }" />
              Refresh
            </button>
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
              <p class="text-xs text-text-secondary truncate">All ESP tunnels</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>

          <!-- Connected -->
          <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Connected</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ clientStats.connected }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <CheckCircleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Active tunnels</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>

          <!-- Data In -->
          <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Data Received</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ formatBytes(clientStats.bytesIn) }}</p>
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

          <!-- Data Out -->
          <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Data Sent</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ formatBytes(clientStats.bytesOut) }}</p>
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

        <!-- Filters -->
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-8">
          <div class="flex items-center space-x-2 flex-wrap gap-2">
            <!-- View Toggle -->
            <nav class="flex space-x-1" aria-label="View toggle">
              <button
                @click="viewMode = 'table'"
                :class="[
                  viewMode === 'table'
                    ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                    : 'text-text-secondary hover:text-text',
                  'rounded-md px-3 py-2 text-sm font-medium'
                ]"
                title="Table View"
              >
                <TableCellsIcon class="h-5 w-5" />
              </button>
              <button
                @click="viewMode = 'cards'"
                :class="[
                  viewMode === 'cards'
                    ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                    : 'text-text-secondary hover:text-text',
                  'rounded-md px-3 py-2 text-sm font-medium'
                ]"
                title="Card View"
              >
                <Squares2X2Icon class="h-5 w-5" />
              </button>
            </nav>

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

            <!-- Interface Filter -->
            <Menu as="div" class="relative inline-block">
              <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
                {{ filters.interface !== 'all' ? filters.interface : 'All Interfaces' }}
                <ChevronDownIcon class="-mr-1 h-5 w-5 text-text-secondary" aria-hidden="true" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.interface = 'all'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        All Interfaces
                      </button>
                    </MenuItem>
                    <MenuItem v-for="iface in availableInterfaces" :key="iface" v-slot="{ active }">
                      <button @click="filters.interface = iface" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        {{ iface }}
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>

            <!-- State Filter -->
            <Menu as="div" class="relative inline-block">
              <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
                {{ getStateLabel(filters.state) }}
                <ChevronDownIcon class="-mr-1 h-5 w-5 text-text-secondary" aria-hidden="true" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.state = 'all'" :class="[active ? 'bg-surface-tertiary' : '', 'text-text flex items-center px-4 py-2 text-sm w-full text-left']">
                        All States
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.state = 'installed'" :class="[active ? 'bg-surface-tertiary' : '', 'text-text flex items-center px-4 py-2 text-sm w-full text-left']">
                        Installed
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.state = 'rekeying'" :class="[active ? 'bg-surface-tertiary' : '', 'text-text flex items-center px-4 py-2 text-sm w-full text-left']">
                        Rekeying
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.state = 'deleting'" :class="[active ? 'bg-surface-tertiary' : '', 'text-text flex items-center px-4 py-2 text-sm w-full text-left']">
                        Deleting
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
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
        <div v-else-if="viewMode === 'table'" class="pb-12">
          <div class="bg-surface rounded-xl shadow-sm border border-border">
            <div class="p-6 border-b border-border">
              <div class="flex items-center justify-between">
                <div>
                  <h3 class="text-lg font-semibold text-text">IPSec Clients</h3>
                  <p class="mt-1 text-sm text-text-secondary">{{ filteredClientConnections.length }} client(s) total</p>
                </div>
              </div>
            </div>
            <div class="overflow-x-auto">
              <table class="min-w-full divide-y divide-border">
                <thead class="bg-surface-secondary">
                  <tr>
                    <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Client</th>
                    <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Interface</th>
                    <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Mode</th>
                    <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">VIP / Remote</th>
                    <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Traffic Selectors</th>
                    <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Data</th>
                    <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">State</th>
                    <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
                  </tr>
                </thead>
                <tbody class="bg-surface divide-y divide-border">
                  <tr v-for="conn in filteredClientConnections" :key="conn.id" class="hover:bg-surface-hover">
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="flex items-center">
                        <div class="flex-shrink-0 h-10 w-10">
                          <div class="h-10 w-10 rounded-full bg-primary-100 dark:bg-primary-900/30 flex items-center justify-center">
                            <LockClosedIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
                          </div>
                        </div>
                        <div class="ml-3">
                          <p class="text-sm font-medium text-text">{{ conn.name }}</p>
                          <p class="text-xs text-text-secondary">SPI: {{ (conn.spi_in || '').slice(0, 8) }}...</p>
                        </div>
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <span class="inline-flex items-center rounded-md bg-surface-secondary px-2 py-1 text-xs font-medium text-text-secondary ring-1 ring-inset ring-border">
                        {{ conn.interface_name }}
                      </span>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <span class="inline-flex items-center rounded-md bg-slate-100 dark:bg-slate-800 px-2 py-1 text-xs font-medium text-slate-700 dark:text-slate-300">
                        {{ conn.mode || 'tunnel' }}
                      </span>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <span class="text-sm text-text">{{ conn.virtual_ip || conn.remote_host || '-' }}</span>
                    </td>
                    <td class="px-6 py-4">
                      <div class="text-xs text-text-secondary">
                        <p><span class="font-medium">L:</span> {{ formatTrafficSelectors(conn.local_ts) }}</p>
                        <p><span class="font-medium">R:</span> {{ formatTrafficSelectors(conn.remote_ts) }}</p>
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="text-xs">
                        <p class="text-primary-600 dark:text-primary-400">
                          <ArrowDownTrayIcon class="h-3 w-3 inline mr-1" />
                          {{ formatBytes(conn.bytes_in) }}
                        </p>
                        <p class="text-success-600 dark:text-success-400">
                          <ArrowUpTrayIcon class="h-3 w-3 inline mr-1" />
                          {{ formatBytes(conn.bytes_out) }}
                        </p>
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <span
                        :class="[
                          'inline-flex items-center gap-x-1.5 rounded-md px-2 py-1 text-xs font-medium',
                          getHealthClass(conn)
                        ]"
                      >
                        <span class="h-1.5 w-1.5 rounded-full" :class="getHealthDotClass(conn)"></span>
                        {{ getHealthLabel(conn) }}
                      </span>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                      <div class="flex items-center justify-end gap-0.5">
                        <router-link
                          :to="`/vpn/ipsec/clients/${conn.id}`"
                          class="p-1 rounded-md text-primary-600 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20 transition-colors"
                          title="View Details"
                        >
                          <EyeIcon class="h-5 w-5" />
                        </router-link>
                        <button
                          @click="terminateConnection(conn)"
                          class="p-1 rounded-md text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20 transition-colors"
                          title="Terminate"
                        >
                          <XMarkIcon class="h-5 w-5" />
                        </button>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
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
                <div class="mx-auto h-16 w-16 flex-shrink-0 rounded-full bg-primary-600 flex items-center justify-center ring-2 ring-border/10">
                  <LockClosedIcon class="h-8 w-8 text-white" />
                </div>
                <h3 class="mt-4 text-sm font-medium text-text">{{ conn.name }}</h3>
                <span class="mt-1 inline-flex items-center rounded-md bg-surface-secondary px-2 py-1 text-xs font-medium text-text-secondary ring-1 ring-inset ring-border mx-auto">
                  {{ conn.interface_name }}
                </span>
                <div class="mt-4 flex items-center justify-center gap-3 text-sm">
                  <span class="inline-flex items-center rounded-md bg-slate-100 dark:bg-slate-800 px-2 py-1 text-xs font-medium text-slate-700 dark:text-slate-300">{{ conn.mode || 'tunnel' }}</span>
                  <span class="text-text-secondary">{{ conn.virtual_ip || '-' }}</span>
                </div>
                <div class="mt-3 grid grid-cols-2 gap-2 text-sm">
                  <div class="bg-primary-50 dark:bg-primary-900/20 rounded-lg p-2">
                    <p class="text-xs text-primary-600 dark:text-primary-400 flex items-center justify-center">
                      <ArrowDownTrayIcon class="h-3 w-3 mr-1" />
                      RX
                    </p>
                    <p class="text-sm font-semibold text-primary-700 dark:text-primary-300">{{ formatBytes(conn.bytes_in) }}</p>
                  </div>
                  <div class="bg-success-50 dark:bg-success-900/20 rounded-lg p-2">
                    <p class="text-xs text-success-600 dark:text-success-400 flex items-center justify-center">
                      <ArrowUpTrayIcon class="h-3 w-3 mr-1" />
                      TX
                    </p>
                    <p class="text-sm font-semibold text-success-700 dark:text-success-300">{{ formatBytes(conn.bytes_out) }}</p>
                  </div>
                </div>
                <div class="mt-3 flex items-center justify-center">
                  <span
                    :class="[
                      'inline-flex items-center gap-x-1.5 rounded-md px-2 py-1 text-xs font-medium',
                      getHealthClass(conn)
                    ]"
                  >
                    <span class="h-1.5 w-1.5 rounded-full" :class="getHealthDotClass(conn)"></span>
                    {{ getHealthLabel(conn) }}
                  </span>
                </div>
              </div>
              <div>
                <div class="-mt-px flex divide-x divide-border/20">
                  <div class="flex w-0 flex-1">
                    <router-link
                      :to="`/vpn/ipsec/clients/${conn.id}`"
                      class="relative -mr-px inline-flex w-0 flex-1 items-center justify-center gap-x-1 rounded-bl-lg border border-transparent py-3 text-sm font-semibold text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20"
                    >
                      <EyeIcon class="h-4 w-4" />
                      Details
                    </router-link>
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
                <tr v-for="conn in exitPointConnections" :key="conn.id" class="hover:bg-surface-hover">
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex items-center">
                      <div class="h-10 w-10 rounded-full bg-primary-100 dark:bg-primary-900/30 flex items-center justify-center">
                        <GlobeAltIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
                      </div>
                      <div class="ml-3">
                        <p class="text-sm font-medium text-text">{{ conn.name }}</p>
                      </div>
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-text">{{ conn.interface_name }}</td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">{{ conn.remote_host || '-' }}</td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-xs">
                      <p class="text-primary-600 dark:text-primary-400">RX: {{ formatBytes(conn.bytes_in) }}</p>
                      <p class="text-success-600 dark:text-success-400">TX: {{ formatBytes(conn.bytes_out) }}</p>
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span :class="['inline-flex items-center gap-x-1.5 rounded-md px-2 py-1 text-xs font-medium', getHealthClass(conn)]">
                      <span class="h-1.5 w-1.5 rounded-full" :class="getHealthDotClass(conn)"></span>
                      {{ getHealthLabel(conn) }}
                    </span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-right">
                    <div class="flex items-center justify-end gap-0.5">
                      <router-link :to="`/vpn/ipsec/clients/${conn.id}`" class="p-1 rounded-md text-primary-600 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20 transition-colors" title="Details">
                        <EyeIcon class="h-5 w-5" />
                      </router-link>
                      <button @click="terminateConnection(conn)" class="p-1 rounded-md text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20 transition-colors" title="Terminate">
                        <XMarkIcon class="h-5 w-5" />
                      </button>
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
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useToast } from '@/composables/useToast'
import {
  UsersIcon,
  LockClosedIcon,
  ArrowPathIcon,
  CheckCircleIcon,
  ArrowDownTrayIcon,
  ArrowUpTrayIcon,
  MagnifyingGlassIcon,
  ChevronDownIcon,
  TableCellsIcon,
  Squares2X2Icon,
  EyeIcon,
  XMarkIcon,
  GlobeAltIcon,
  DocumentDuplicateIcon,
  SignalIcon
} from '@heroicons/vue/24/outline'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import { getIPSecConnections, terminateIPSecConnection, getIPSecInterfaces } from '@/services/ipsecApi'
import IPSecClientsGeoGraph from '@/components/ipsec/IPSecClientsGeoGraph.vue'
import IPSecTemplatesTab from '@/components/ipsec/IPSecTemplatesTab.vue'

const toast = useToast()

// State
const loading = ref(false)
const connections = ref([])
const interfaces = ref([])
const viewMode = ref('table')
const activeTab = ref('clients')

// Filters
const filters = ref({
  search: '',
  interface: 'all',
  state: 'all'
})

// Split connections into client vs exit point
const clientConnections = computed(() => {
  return connections.value.filter(c => !c.is_exit_point)
})

const exitPointConnections = computed(() => {
  return connections.value.filter(c => c.is_exit_point)
})

// Client stats
const clientStats = computed(() => {
  const conns = clientConnections.value
  return {
    total: conns.length,
    connected: conns.filter(c => c.state === 'installed' || !c.state).length,
    bytesIn: conns.reduce((sum, c) => sum + (c.bytes_in || 0), 0),
    bytesOut: conns.reduce((sum, c) => sum + (c.bytes_out || 0), 0)
  }
})

// Exit point stats
const exitStats = computed(() => {
  const conns = exitPointConnections.value
  return {
    total: conns.length,
    online: conns.filter(c => c.state === 'installed' || !c.state).length,
    bytesIn: conns.reduce((sum, c) => sum + (c.bytes_in || 0), 0),
    bytesOut: conns.reduce((sum, c) => sum + (c.bytes_out || 0), 0)
  }
})

// Geo data for map
const geoData = computed(() => {
  return connections.value.map(c => ({
    name: c.name,
    latitude: c.latitude || 0,
    longitude: c.longitude || 0,
    country: c.country || '',
    city: c.city || '',
    is_connected: c.state === 'installed' || !c.state,
    bytes_in: c.bytes_in || 0,
    bytes_out: c.bytes_out || 0
  })).filter(p => p.latitude !== 0 || p.longitude !== 0)
})

// Available interfaces for filter
const availableInterfaces = computed(() => {
  const interfaces = new Set(connections.value.map(c => c.interface_name))
  return Array.from(interfaces).sort()
})

// Filtered client connections
const filteredClientConnections = computed(() => {
  let result = [...clientConnections.value]

  if (filters.value.search) {
    const search = filters.value.search.toLowerCase()
    result = result.filter(c =>
      c.name?.toLowerCase().includes(search) ||
      c.interface_name?.toLowerCase().includes(search) ||
      c.spi_in?.toLowerCase().includes(search) ||
      c.spi_out?.toLowerCase().includes(search) ||
      c.virtual_ip?.toLowerCase().includes(search)
    )
  }

  if (filters.value.interface !== 'all') {
    result = result.filter(c => c.interface_name === filters.value.interface)
  }

  if (filters.value.state !== 'all') {
    result = result.filter(c => (c.state || 'installed') === filters.value.state)
  }

  return result
})

// Methods
async function fetchConnections() {
  loading.value = true
  try {
    const response = await getIPSecConnections()
    connections.value = response.connections || []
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

async function terminateConnection(conn) {
  if (!confirm(`Terminate connection "${conn.name}"?`)) return

  try {
    await terminateIPSecConnection(conn.id)
    toast.success(`Connection ${conn.name} terminated`)
    fetchConnections()
  } catch (error) {
    console.error('Failed to terminate connection:', error)
    toast.error(`Failed to terminate connection: ${error.message}`)
  }
}

// Helper functions
function getStateLabel(state) {
  const labels = {
    all: 'All States',
    installed: 'Installed',
    rekeying: 'Rekeying',
    deleting: 'Deleting'
  }
  return labels[state] || state
}

function getHealthClass(conn) {
  const state = conn.state || 'installed'
  if (state === 'installed') return 'bg-success-50 text-success-700 dark:bg-success-900/20 dark:text-success-400'
  if (state === 'rekeying') return 'bg-warning-50 text-warning-700 dark:bg-warning-900/20 dark:text-warning-400'
  if (state === 'deleting') return 'bg-danger-50 text-danger-700 dark:bg-danger-900/20 dark:text-danger-400'
  return 'bg-surface-secondary text-text-secondary'
}

function getHealthDotClass(conn) {
  const state = conn.state || 'installed'
  if (state === 'installed') return 'bg-success-500'
  if (state === 'rekeying') return 'bg-warning-500 animate-pulse'
  if (state === 'deleting') return 'bg-danger-500'
  return 'bg-text-secondary'
}

function getHealthLabel(conn) {
  const state = conn.state || 'installed'
  if (state === 'installed') return 'Healthy'
  if (state === 'rekeying') return 'Rekeying'
  if (state === 'deleting') return 'Deleting'
  return state
}

function formatTrafficSelectors(ts) {
  if (!ts || ts.length === 0) return '0.0.0.0/0'
  if (Array.isArray(ts)) return ts.join(', ')
  return ts
}

function formatBytes(bytes) {
  if (!bytes || bytes === 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  return `${(bytes / Math.pow(1024, i)).toFixed(1)} ${units[i]}`
}

// Lifecycle
let refreshInterval
onMounted(() => {
  fetchConnections()
  fetchInterfaces()
  refreshInterval = setInterval(fetchConnections, 30000)
})

onUnmounted(() => {
  if (refreshInterval) clearInterval(refreshInterval)
})
</script>

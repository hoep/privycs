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
                  VPN Connections
                </h1>
                <p class="text-sm text-text-secondary">
                  All peers and clients across WireGuard and OpenVPN
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <div class="flex items-center space-x-2 text-sm text-text-secondary">
              <div class="w-2 h-2 bg-success-500 rounded-full animate-pulse"></div>
              <span>Live</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stats Overview Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <!-- Total Connections -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Connections</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ totalItems }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <UsersIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">All VPN connections</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Connected -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Connected</p>
                <p class="mt-3 text-4xl font-bold text-success-600 dark:text-success-400 tabular-nums leading-tight">{{ connectedCount }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <SignalIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Currently active</p>
          </div>
          <div class="h-1 bg-success-500"></div>
        </div>

        <!-- Disconnected -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Disconnected</p>
                <p class="mt-3 text-4xl font-bold text-text-secondary tabular-nums leading-tight">{{ totalItems - connectedCount }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-surface-tertiary rounded-lg">
                  <SignalSlashIcon class="h-7 w-7 text-text-secondary" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Currently inactive</p>
          </div>
          <div class="h-1 bg-gray-400 dark:bg-gray-600"></div>
        </div>

        <!-- WireGuard Connections -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">WireGuard</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ wireguardCount }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <ShieldCheckIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">WireGuard peers</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>
      </div>

      <!-- Filter Bar -->
      <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div class="flex items-center space-x-2 flex-wrap gap-2">
          <!-- Search -->
          <div class="relative">
            <MagnifyingGlassIcon class="pointer-events-none absolute left-3 top-1/2 h-5 w-5 -translate-y-1/2 text-text-tertiary" />
            <input
              type="text"
              v-model="filters.search"
              placeholder="Search connections..."
              class="block w-64 rounded-lg border-0 py-2 pl-10 pr-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-background"
            />
          </div>

          <!-- Protocol Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
              {{ protocolLabel }}
              <ChevronDownIcon class="-mr-1 size-5 text-text-secondary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute left-0 z-10 mt-2 w-48 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.protocol = null" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <UsersIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                      All Protocols
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.protocol = 'wireguard'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ShieldCheckIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                      WireGuard
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.protocol = 'openvpn'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <LockClosedIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                      OpenVPN
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>

          <!-- Status Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
              {{ statusLabel }}
              <ChevronDownIcon class="-mr-1 size-5 text-text-secondary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute left-0 z-10 mt-2 w-48 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.is_connected = null" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <SignalIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                      All Status
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.is_connected = true" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <SignalIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                      Connected
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.is_connected = false" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <SignalSlashIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                      Disconnected
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>
        </div>

        <!-- View Mode Toggle -->
        <div class="flex items-center space-x-1 bg-surface border border-border rounded-lg p-0.5">
          <button
            @click="viewMode = 'table'"
            :class="[
              viewMode === 'table'
                ? 'bg-primary-600 text-white'
                : 'text-text-secondary hover:bg-surface-tertiary',
              'p-2 rounded-md transition-all'
            ]"
            title="Table View"
          >
            <TableCellsIcon class="h-5 w-5" />
          </button>
          <button
            @click="viewMode = 'cards'"
            :class="[
              viewMode === 'cards'
                ? 'bg-primary-600 text-white'
                : 'text-text-secondary hover:bg-surface-tertiary',
              'p-2 rounded-md transition-all'
            ]"
            title="Card View"
          >
            <Squares2X2Icon class="h-5 w-5" />
          </button>
          <button
            @click="viewMode = 'geo'"
            :class="[
              viewMode === 'geo'
                ? 'bg-primary-600 text-white'
                : 'text-text-secondary hover:bg-surface-tertiary',
              'p-2 rounded-md transition-all'
            ]"
            title="Geo View"
          >
            <MapIcon class="h-5 w-5" />
          </button>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
            <p class="mt-2 text-sm text-text-secondary">Loading connections...</p>
          </div>
        </div>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="mt-8 pb-12">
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
      <div v-else-if="viewMode === 'table' && sortedConnections.length > 0" class="mt-8 pb-12">
        <div class="bg-surface rounded-xl shadow-sm border border-border overflow-hidden">
          <div class="p-6 border-b border-border">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-lg font-semibold text-text">Connections</h3>
                <p class="mt-1 text-sm text-text-secondary">{{ totalItems }} connection(s) total</p>
              </div>
            </div>
          </div>
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-border">
              <thead class="bg-surface-secondary">
                <tr>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('connection_name')" class="group inline-flex items-center">
                      Connection
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'connection_name' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'connection_name' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('protocol')" class="group inline-flex items-center">
                      Protocol
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'protocol' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'protocol' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('interface_name')" class="group inline-flex items-center">
                      Interface
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'interface_name' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'interface_name' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Endpoint</th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('transfer_rx')" class="group inline-flex items-center">
                      Traffic
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'transfer_rx' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'transfer_rx' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('is_connected')" class="group inline-flex items-center">
                      Status
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'is_connected' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'is_connected' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr v-for="conn in paginatedConnections" :key="`${conn.protocol}-${conn.id}`" class="hover:bg-surface-secondary transition-colors">
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex items-center">
                      <div
                        class="flex-shrink-0 h-8 w-8 rounded-full flex items-center justify-center"
                        :class="conn.is_connected ? 'bg-success-100 dark:bg-success-900/30' : 'bg-surface-tertiary'"
                      >
                        <UserIcon
                          class="h-4 w-4"
                          :class="conn.is_connected ? 'text-success-600 dark:text-success-400' : 'text-text-secondary'"
                        />
                      </div>
                      <div class="ml-3">
                        <div class="text-sm font-medium text-text">{{ conn.connection_name }}</div>
                        <div class="text-xs text-text-secondary font-mono">
                          {{ conn.identifier ? truncateKey(conn.identifier) : conn.certificate_cn || '-' }}
                        </div>
                      </div>
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex items-center" :title="conn.protocol === 'wireguard' ? 'WireGuard' : 'OpenVPN'">
                      <!-- WireGuard Official Logo (brand color: #88171A) -->
                      <svg v-if="conn.protocol === 'wireguard'" class="h-5 w-5" viewBox="0 0 24 24" fill="#88171A">
                        <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                      </svg>
                      <!-- OpenVPN Official Logo (brand color: #EA7E20) -->
                      <svg v-else class="h-5 w-5" viewBox="0 0 24 24" fill="#EA7E20">
                        <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                      </svg>
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm text-text">{{ conn.interface_name }}</div>
                    <div class="text-xs text-text-secondary">{{ conn.agent_id }}</div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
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
                      <span class="text-sm text-text-secondary font-mono" :title="conn.endpoint">{{ formatEndpoint(conn.endpoint) }}</span>
                    </div>
                    <span v-else class="text-sm text-text-tertiary">-</span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-xs">
                      <div class="flex items-center text-success-600 dark:text-success-400">
                        <ArrowDownIcon class="w-3 h-3 mr-1" />
                        {{ formatBytes(conn.transfer_rx) }}
                      </div>
                      <div class="flex items-center text-primary-600 dark:text-primary-400">
                        <ArrowUpIcon class="w-3 h-3 mr-1" />
                        {{ formatBytes(conn.transfer_tx) }}
                      </div>
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex items-center space-x-2">
                      <span
                        class="w-2 h-2 rounded-full"
                        :class="conn.is_connected ? 'bg-success-500 animate-pulse' : 'bg-gray-400'"
                      ></span>
                      <span class="text-sm" :class="conn.is_connected ? 'text-success-600 dark:text-success-400' : 'text-text-secondary'">
                        {{ conn.is_connected ? 'Connected' : 'Disconnected' }}
                      </span>
                    </div>
                    <div v-if="conn.last_handshake" class="text-xs text-text-secondary mt-1">
                      Last seen: {{ formatDate(conn.last_handshake) }}
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-right">
                    <Menu as="div" class="relative inline-block text-left">
                      <MenuButton class="p-1 rounded-md hover:bg-surface-tertiary text-text-secondary hover:text-text">
                        <EllipsisVerticalIcon class="h-5 w-5" />
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                        <MenuItems class="absolute right-0 z-10 mt-2 w-48 origin-top-right rounded-md bg-surface border border-border shadow-lg">
                          <div class="py-1">
                            <MenuItem v-slot="{ active }">
                              <router-link :to="`/vpn/unified/connections/${conn.protocol}/${conn.id}`" :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-4 py-2 text-sm text-text']">
                                <EyeIcon class="mr-3 h-5 w-5 text-text-secondary" />
                                View Details
                              </router-link>
                            </MenuItem>
                            <MenuItem v-slot="{ active }">
                              <button @click="downloadConfig(conn)" :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-4 py-2 text-sm text-text']">
                                <ArrowDownTrayIcon class="mr-3 h-5 w-5 text-text-secondary" />
                                Download Config
                              </button>
                            </MenuItem>
                            <MenuItem v-if="conn.is_connected && conn.protocol === 'openvpn'" v-slot="{ active }">
                              <button @click="disconnectConnection(conn)" :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-4 py-2 text-sm text-warning-600']">
                                <XMarkIcon class="mr-3 h-5 w-5" />
                                Disconnect
                              </button>
                            </MenuItem>
                            <MenuItem v-slot="{ active }">
                              <button @click="confirmDelete(conn)" :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-4 py-2 text-sm text-error-600']">
                                <TrashIcon class="mr-3 h-5 w-5" />
                                Delete
                              </button>
                            </MenuItem>
                          </div>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Pagination -->
          <div v-if="totalPages > 1" class="px-6 py-4 border-t border-border flex items-center justify-between">
            <p class="text-sm text-text-secondary">
              Page {{ currentPage }} of {{ totalPages }}
            </p>
            <div class="flex items-center space-x-2">
              <button
                @click="currentPage = Math.max(1, currentPage - 1)"
                :disabled="currentPage <= 1"
                class="px-3 py-1 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed"
              >
                Previous
              </button>
              <button
                @click="currentPage = Math.min(totalPages, currentPage + 1)"
                :disabled="currentPage >= totalPages"
                class="px-3 py-1 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed"
              >
                Next
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Card View -->
      <div v-else-if="viewMode === 'cards' && sortedConnections.length > 0" class="mt-8 pb-12">
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
          <div
            v-for="conn in paginatedConnections"
            :key="`card-${conn.protocol}-${conn.id}`"
            class="card hover:shadow-md transition-all overflow-hidden"
          >
            <!-- Card Header with Status -->
            <div class="p-4 border-b border-border">
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-3">
                  <div
                    class="flex-shrink-0 h-10 w-10 rounded-full flex items-center justify-center"
                    :class="conn.is_connected ? 'bg-success-100 dark:bg-success-900/30' : 'bg-surface-tertiary'"
                  >
                    <UserIcon
                      class="h-5 w-5"
                      :class="conn.is_connected ? 'text-success-600 dark:text-success-400' : 'text-text-secondary'"
                    />
                  </div>
                  <div class="min-w-0 flex-1">
                    <h4 class="text-sm font-semibold text-text truncate">{{ conn.connection_name }}</h4>
                    <p class="text-xs text-text-secondary font-mono truncate">{{ conn.identifier ? truncateKey(conn.identifier) : conn.certificate_cn || '-' }}</p>
                  </div>
                </div>
                <div class="flex-shrink-0" :title="conn.protocol === 'wireguard' ? 'WireGuard' : 'OpenVPN'">
                  <!-- WireGuard Official Logo -->
                  <svg v-if="conn.protocol === 'wireguard'" class="h-5 w-5" viewBox="0 0 24 24" fill="#88171A">
                    <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                  </svg>
                  <!-- OpenVPN Official Logo -->
                  <svg v-else class="h-5 w-5" viewBox="0 0 24 24" fill="#EA7E20">
                    <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                  </svg>
                </div>
              </div>
            </div>

            <!-- Card Content -->
            <div class="p-4 space-y-3">
              <!-- Interface -->
              <div class="flex items-center justify-between">
                <span class="text-xs text-text-secondary uppercase tracking-wider">Interface</span>
                <span class="text-sm text-text">{{ conn.interface_name }}</span>
              </div>

              <!-- Location -->
              <div class="flex items-center justify-between">
                <span class="text-xs text-text-secondary uppercase tracking-wider">Location</span>
                <div v-if="conn.endpoint && geolocationAvailable && getGeoData(conn.endpoint)" class="flex items-center space-x-2">
                  <div
                    class="cursor-pointer"
                    @mouseenter="showTooltip($event, conn.endpoint)"
                    @mouseleave="hideTooltip"
                  >
                    <FlagIcon
                      :country-code="getGeoData(conn.endpoint)?.country_code || 'XX'"
                      :country-name="getGeoData(conn.endpoint)?.country"
                      :show-tooltip="false"
                      size="sm"
                    />
                  </div>
                  <span class="text-sm text-text">{{ getGeoData(conn.endpoint)?.city || getGeoData(conn.endpoint)?.country || '-' }}</span>
                </div>
                <span v-else class="text-sm text-text-tertiary">-</span>
              </div>

              <!-- Traffic -->
              <div class="flex items-center justify-between">
                <span class="text-xs text-text-secondary uppercase tracking-wider">Traffic</span>
                <div class="flex items-center space-x-2 text-xs">
                  <span class="flex items-center text-success-600 dark:text-success-400">
                    <ArrowDownIcon class="w-3 h-3 mr-1" />
                    {{ formatBytes(conn.transfer_rx) }}
                  </span>
                  <span class="flex items-center text-primary-600 dark:text-primary-400">
                    <ArrowUpIcon class="w-3 h-3 mr-1" />
                    {{ formatBytes(conn.transfer_tx) }}
                  </span>
                </div>
              </div>

              <!-- Status -->
              <div class="flex items-center justify-between">
                <span class="text-xs text-text-secondary uppercase tracking-wider">Status</span>
                <div class="flex items-center space-x-2">
                  <span
                    class="w-2 h-2 rounded-full"
                    :class="conn.is_connected ? 'bg-success-500 animate-pulse' : 'bg-gray-400'"
                  ></span>
                  <span class="text-sm" :class="conn.is_connected ? 'text-success-600 dark:text-success-400' : 'text-text-secondary'">
                    {{ conn.is_connected ? 'Connected' : 'Disconnected' }}
                  </span>
                </div>
              </div>

              <!-- Last Seen -->
              <div v-if="conn.last_handshake" class="flex items-center justify-between">
                <span class="text-xs text-text-secondary uppercase tracking-wider">Last Seen</span>
                <span class="text-sm text-text-secondary">{{ formatDate(conn.last_handshake) }}</span>
              </div>
            </div>

            <!-- Card Actions -->
            <div class="p-4 pt-0 flex justify-end space-x-2">
              <router-link
                :to="`/vpn/unified/connections/${conn.protocol}/${conn.id}`"
                class="p-2 rounded-md text-text-secondary hover:bg-surface-tertiary transition-colors"
                title="View Details"
              >
                <EyeIcon class="h-4 w-4" />
              </router-link>
              <button
                @click="downloadConfig(conn)"
                class="p-2 rounded-md text-text-secondary hover:bg-surface-tertiary transition-colors"
                title="Download Config"
              >
                <ArrowDownTrayIcon class="h-4 w-4" />
              </button>
            </div>
          </div>
        </div>

        <!-- Pagination for Cards -->
        <div v-if="totalPages > 1" class="mt-6 flex items-center justify-center space-x-2">
          <button
            @click="currentPage = Math.max(1, currentPage - 1)"
            :disabled="currentPage <= 1"
            class="px-4 py-2 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed"
          >
            Previous
          </button>
          <span class="text-sm text-text-secondary">Page {{ currentPage }} of {{ totalPages }}</span>
          <button
            @click="currentPage = Math.min(totalPages, currentPage + 1)"
            :disabled="currentPage >= totalPages"
            class="px-4 py-2 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed"
          >
            Next
          </button>
        </div>
      </div>

      <!-- Geo View -->
      <div v-else-if="viewMode === 'geo'" class="mt-8 pb-12">
        <PeersGeoGraph
          filter="clients"
          title="VPN Connections Geographic Distribution"
          subtitle="Geographic distribution of VPN connections - Click on markers to view/edit"
          :search-term="filters.search"
          @peer-click="handleConnectionClick"
        />
      </div>

      <!-- Empty State -->
      <div v-else-if="sortedConnections.length === 0" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <UsersIcon class="mx-auto h-12 w-12 text-text-tertiary" />
            <h3 class="mt-2 text-sm font-semibold text-text">No connections found</h3>
            <p class="mt-1 text-sm text-text-secondary">No VPN connections match your current filters.</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Geolocation Tooltip with Map -->
    <GeolocationTooltip
      :geo-data="tooltipGeoData"
      :target-element="tooltipTargetElement"
      :is-visible="tooltipVisible"
    />
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import { useToast } from '@/composables/useToast'
import { useGeolocation } from '@/composables/useGeolocation'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import GeolocationTooltip from '@/components/ui/GeolocationTooltip.vue'
import PeersGeoGraph from '@/components/peers/PeersGeoGraph.vue'
import {
  UsersIcon,
  UserIcon,
  ArrowPathIcon,
  MagnifyingGlassIcon,
  SignalIcon,
  SignalSlashIcon,
  ShieldCheckIcon,
  LockClosedIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ArrowDownIcon,
  ArrowUpIcon,
  ArrowDownTrayIcon,
  EyeIcon,
  TrashIcon,
  XMarkIcon,
  EllipsisVerticalIcon,
  TableCellsIcon,
  Squares2X2Icon,
  MapIcon
} from '@heroicons/vue/24/outline'
import unifiedVpnApi from '@/services/unifiedVpnApi'

const router = useRouter()
const { showToast } = useToast()
const { geolocationAvailable, checkGeolocationStatus, batchLookupIPs } = useGeolocation()

// Geo data cache for endpoint lookups
const geoDataCache = ref(new Map())

// Tooltip state for geolocation hover
const tooltipVisible = ref(false)
const tooltipGeoData = ref(null)
const tooltipTargetElement = ref(null)

// Extract full IP from endpoint
// Handles multiple formats:
// - CIDR notation: 2001:db8:f604:8bff::686/128 -> 2001:db8:f604:8bff::686
// - Protocol prefix: udp6:[ip]:port, udp:[ip]:port, tcp:ip:port
// - Bracketed IPv6: [ip]:port
// - IPv4 with port: ip:port
const extractFullIP = (endpoint) => {
  if (!endpoint) return null

  let cleaned = endpoint

  // Remove protocol prefix (udp6:, udp:, tcp6:, tcp:, etc.)
  cleaned = cleaned.replace(/^(udp6|udp|tcp6|tcp):/, '')

  // Extract IPv6 from [ip]:port format
  const ipv6Match = cleaned.match(/^\[([^\]]+)\]/)
  if (ipv6Match) {
    // Remove CIDR notation if present inside brackets
    return ipv6Match[1].split('/')[0]
  }

  // Check if this is IPv6 (contains ::)
  if (cleaned.includes('::')) {
    // Remove CIDR notation (e.g., /128) and any trailing port
    // Format could be: ip/cidr or ip
    cleaned = cleaned.split('/')[0]
    return cleaned
  }

  // IPv4:port format - extract just the IP
  if (cleaned.includes(':')) {
    return cleaned.split(':')[0]
  }

  // IPv4 with CIDR: 1.2.3.4/32
  if (cleaned.includes('/')) {
    return cleaned.split('/')[0]
  }

  // Just IP without port or CIDR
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

// Sorting
const sortColumn = ref('connection_name')
const sortOrder = ref('asc')

// Filters
const filters = reactive({
  protocol: null,
  is_connected: null,
  search: ''
})

// Computed
const connectedCount = computed(() => connections.value.filter(c => c.is_connected).length)
const wireguardCount = computed(() => connections.value.filter(c => c.protocol === 'wireguard').length)

const protocolLabel = computed(() => {
  if (!filters.protocol) return 'All Protocols'
  return filters.protocol === 'wireguard' ? 'WireGuard' : 'OpenVPN'
})

const statusLabel = computed(() => {
  if (filters.is_connected === null) return 'All Status'
  return filters.is_connected ? 'Connected' : 'Disconnected'
})

// Sorted connections
const sortedConnections = computed(() => {
  if (!sortColumn.value || !sortOrder.value) {
    return connections.value
  }

  return [...connections.value].sort((a, b) => {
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

// Paginated connections (client-side pagination after sorting)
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

const formatBytes = (bytes) => {
  return unifiedVpnApi.formatTransferBytes(bytes || 0)
}

const truncateKey = (key) => {
  if (!key || key.length <= 16) return key
  return key.substring(0, 8) + '...' + key.substring(key.length - 8)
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
    // It's an IPv6 address - expand :: first to get all segments
    let segments = ip.split(':')
    // Filter out empty segments from :: notation
    segments = segments.filter(s => s !== '')
    if (segments.length > 4) {
      // Show first 2 and last 2 segments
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

  if (diffMins < 1) return 'Just now'
  if (diffMins < 60) return `${diffMins}m ago`
  if (diffMins < 1440) return `${Math.floor(diffMins / 60)}h ago`
  return date.toLocaleDateString()
}

const fetchConnections = async () => {
  loading.value = true
  error.value = null
  try {
    const params = {
      page: 1,
      page_size: 1000 // Fetch all for client-side sorting
    }
    if (filters.protocol) params.protocol = filters.protocol
    if (filters.is_connected !== null) params.is_connected = filters.is_connected
    if (filters.search) params.search = filters.search

    const response = await unifiedVpnApi.listConnections(params)
    connections.value = response.connections || []
    totalItems.value = response.total || 0

    // Lookup geolocation for all endpoints using full (non-abbreviated) IPs
    if (geolocationAvailable.value) {
      const ips = connections.value
        .filter(c => c.endpoint)
        .map(c => extractFullIP(c.endpoint))
        .filter(ip => ip) // Remove nulls

      if (ips.length > 0) {
        const results = await batchLookupIPs(ips)
        // Store results in cache
        results.forEach((data, ip) => {
          geoDataCache.value.set(ip, data)
        })
      }
    }
  } catch (err) {
    console.error('Failed to fetch connections:', err)
    error.value = err.message || 'Failed to load connections'
  } finally {
    loading.value = false
  }
}

const disconnectConnection = async (conn) => {
  try {
    await unifiedVpnApi.disconnectConnection(conn.protocol, conn.id)
    showToast(`Disconnecting ${conn.connection_name}...`, 'success')
    setTimeout(fetchConnections, 2000)
  } catch (err) {
    showToast(`Failed to disconnect ${conn.connection_name}`, 'error')
  }
}

const downloadConfig = async (conn) => {
  try {
    const blob = await unifiedVpnApi.downloadConnectionConfig(conn.protocol, conn.id)
    const url = window.URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${conn.connection_name}.${conn.protocol === 'wireguard' ? 'conf' : 'ovpn'}`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    window.URL.revokeObjectURL(url)
    showToast('Config downloaded', 'success')
  } catch (err) {
    showToast('Failed to download config', 'error')
  }
}

const confirmDelete = async (conn) => {
  if (!confirm(`Are you sure you want to delete ${conn.connection_name}?`)) return
  try {
    await unifiedVpnApi.deleteConnection(conn.protocol, conn.id)
    showToast(`Deleting ${conn.connection_name}...`, 'success')
    setTimeout(fetchConnections, 2000)
  } catch (err) {
    showToast(`Failed to delete ${conn.connection_name}`, 'error')
  }
}

// Handle click on connection in geo map - navigate to detail view
const handleConnectionClick = (geoNode, allPeersAtLocation) => {
  // Use the first peer if multiple at same location, otherwise use the clicked node
  const nodeToUse = allPeersAtLocation && allPeersAtLocation.length > 0 ? allPeersAtLocation[0] : geoNode

  // Extract numeric ID from geo-graph ID format (e.g., "peer-3930" -> 3930)
  let numericId = null
  if (nodeToUse.id) {
    if (typeof nodeToUse.id === 'string' && nodeToUse.id.startsWith('peer-')) {
      numericId = parseInt(nodeToUse.id.replace('peer-', ''), 10)
    } else if (typeof nodeToUse.id === 'number') {
      numericId = nodeToUse.id
    }
  }

  // Find the connection by ID or name
  const connection = connections.value.find(c =>
    c.id === numericId ||
    c.peer_id === numericId ||
    c.connection_name === nodeToUse.name
  )

  if (connection) {
    const protocol = connection.protocol || 'wireguard'
    const id = connection.id || connection.peer_id
    router.push(`/vpn/unified/connections/${protocol}/${id}`)
  } else {
    console.warn('[UnifiedConnectionsView] Could not find connection for geo node:', nodeToUse)
  }
}

// Watchers
watch([() => filters.protocol, () => filters.is_connected], () => {
  currentPage.value = 1
  fetchConnections()
})

watch(() => filters.search, () => {
  const timeout = setTimeout(() => {
    currentPage.value = 1
    fetchConnections()
  }, 300)
  return () => clearTimeout(timeout)
})

// Lifecycle
onMounted(async () => {
  await checkGeolocationStatus()
  fetchConnections()
})
</script>

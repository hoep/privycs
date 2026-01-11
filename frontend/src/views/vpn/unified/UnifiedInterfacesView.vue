<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Modern Clean Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  VPN Interfaces
                </h1>
                <p class="text-sm text-text-secondary">
                  Unified view of WireGuard and OpenVPN interfaces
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
        <!-- Total Interfaces -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Interfaces</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.total }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <GlobeAltIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">All VPN interfaces</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Active Interfaces -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.active }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <CheckCircleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Currently running</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- WireGuard -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">WireGuard</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.wireguard }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <ShieldCheckIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">WireGuard interfaces</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- OpenVPN -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">OpenVPN</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.openvpn }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <LockClosedIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">OpenVPN interfaces</p>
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
              placeholder="Search interfaces..."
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
                    <button @click="filters.protocol = ''" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <GlobeAltIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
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
                    <button @click="filters.status = ''" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <CheckCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                      All Status
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'active'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <CheckCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                      Active
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'inactive'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <XCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                      Inactive
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>

          <!-- Role Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
              {{ roleLabel }}
              <ChevronDownIcon class="-mr-1 size-5 text-text-secondary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute left-0 z-10 mt-2 w-48 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.role = ''" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ServerIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                      All Roles
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.role = 'server'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ServerIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                      Server
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.role = 'routing'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ArrowsRightLeftIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                      Routing
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.role = 'overlay_clients'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <UsersIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                      Overlay Clients
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.role = 'overlay_providers'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <CloudIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                      Overlay Providers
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
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
            <p class="mt-2 text-sm text-text-secondary">Loading interfaces...</p>
          </div>
        </div>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <p class="text-sm text-primary-600 dark:text-primary-400">{{ error }}</p>
            <button
              @click="fetchInterfaces"
              class="mt-4 inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
            >
              <ArrowPathIcon class="h-4 w-4" />
              Retry
            </button>
          </div>
        </div>
      </div>

      <!-- Table View -->
      <div v-else-if="viewMode === 'table' && sortedInterfaces.length > 0" class="mt-8 pb-12">
        <div class="bg-surface rounded-xl shadow-sm border border-border overflow-hidden">
          <div class="p-6 border-b border-border">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-lg font-semibold text-text">Interfaces</h3>
                <p class="mt-1 text-sm text-text-secondary">{{ pagination.total }} interface(s) total</p>
              </div>
            </div>
          </div>
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-border">
              <thead class="bg-surface-secondary">
                <tr>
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
                      Name
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'interface_name' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'interface_name' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('agent_id')" class="group inline-flex items-center">
                      Agent
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'agent_id' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'agent_id' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('interface_role')" class="group inline-flex items-center">
                      Role
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'interface_role' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'interface_role' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('listen_port')" class="group inline-flex items-center">
                      Port
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'listen_port' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'listen_port' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('connected_count')" class="group inline-flex items-center">
                      Connections
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'connected_count' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'connected_count' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('status')" class="group inline-flex items-center">
                      Status
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'status' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'status' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr v-for="iface in paginatedInterfaces" :key="`${iface.protocol}-${iface.id}`" class="hover:bg-surface-secondary transition-colors">
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex items-center space-x-2">
                      <div
                        class="flex-shrink-0 h-7 w-7 rounded-md flex items-center justify-center"
                        :class="iface.protocol === 'wireguard' ? 'bg-error-100 dark:bg-error-900/30' : 'bg-warning-100 dark:bg-warning-900/30'"
                      >
                        <ShieldCheckIcon
                          v-if="iface.protocol === 'wireguard'"
                          class="h-4 w-4 text-error-600 dark:text-error-400"
                        />
                        <LockClosedIcon
                          v-else
                          class="h-4 w-4 text-warning-600 dark:text-warning-400"
                        />
                      </div>
                      <span class="text-sm text-text-secondary">{{ iface.protocol === 'wireguard' ? 'WireGuard' : 'OpenVPN' }}</span>
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="font-medium text-text">{{ iface.interface_name }}</div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">
                    {{ iface.agent_id }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary capitalize">
                    {{ formatRole(iface.interface_role) }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary font-mono">
                    {{ iface.listen_port }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm">
                    <span class="text-primary-600 dark:text-primary-400 font-medium">{{ iface.connected_count || 0 }}</span>
                    <span class="text-text-secondary"> / {{ iface.connection_count || 0 }}</span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span :class="getStatusBadgeClass(iface.status)">
                      {{ iface.status }}
                    </span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-right">
                    <Menu as="div" class="relative inline-block text-left">
                      <MenuButton class="p-1 rounded-md hover:bg-surface-tertiary text-text-secondary hover:text-text">
                        <EllipsisVerticalIcon class="h-5 w-5" />
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                        <MenuItems class="absolute right-0 z-10 mt-2 w-48 origin-top-right rounded-md bg-surface border border-border shadow-lg">
                          <div class="py-1">
                            <MenuItem v-if="iface.status !== 'active'" v-slot="{ active }">
                              <button @click="handleStart(iface)" :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-4 py-2 text-sm text-text']">
                                <PlayIcon class="mr-3 h-5 w-5 text-text-secondary" />
                                Start
                              </button>
                            </MenuItem>
                            <MenuItem v-if="iface.status === 'active'" v-slot="{ active }">
                              <button @click="handleStop(iface)" :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-4 py-2 text-sm text-text']">
                                <StopIcon class="mr-3 h-5 w-5 text-text-secondary" />
                                Stop
                              </button>
                            </MenuItem>
                            <MenuItem v-slot="{ active }">
                              <button @click="handleRestart(iface)" :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-4 py-2 text-sm text-text']">
                                <ArrowPathIcon class="mr-3 h-5 w-5 text-text-secondary" />
                                Restart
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
      <div v-else-if="viewMode === 'cards' && sortedInterfaces.length > 0" class="mt-8 pb-12">
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
          <div
            v-for="iface in paginatedInterfaces"
            :key="`card-${iface.protocol}-${iface.id}`"
            class="card hover:shadow-md transition-all overflow-hidden"
          >
            <!-- Card Header with Status -->
            <div class="p-4 border-b border-border">
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-3">
                  <div
                    class="flex-shrink-0 h-10 w-10 rounded-full flex items-center justify-center"
                    :class="iface.status === 'active' ? 'bg-success-100 dark:bg-success-900/30' : 'bg-surface-tertiary'"
                  >
                    <GlobeAltIcon
                      class="h-5 w-5"
                      :class="iface.status === 'active' ? 'text-success-600 dark:text-success-400' : 'text-text-secondary'"
                    />
                  </div>
                  <div class="min-w-0 flex-1">
                    <h4 class="text-sm font-semibold text-text truncate">{{ iface.interface_name }}</h4>
                    <p class="text-xs text-text-secondary truncate">{{ iface.agent_id }}</p>
                  </div>
                </div>
                <div
                  class="flex-shrink-0 h-8 w-8 rounded-md flex items-center justify-center"
                  :class="iface.protocol === 'wireguard' ? 'bg-error-100 dark:bg-error-900/30' : 'bg-warning-100 dark:bg-warning-900/30'"
                >
                  <ShieldCheckIcon
                    v-if="iface.protocol === 'wireguard'"
                    class="h-4 w-4 text-error-600 dark:text-error-400"
                  />
                  <LockClosedIcon
                    v-else
                    class="h-4 w-4 text-warning-600 dark:text-warning-400"
                  />
                </div>
              </div>
            </div>

            <!-- Card Content -->
            <div class="p-4 space-y-3">
              <!-- Role -->
              <div class="flex items-center justify-between">
                <span class="text-xs text-text-secondary uppercase tracking-wider">Role</span>
                <span class="text-sm text-text capitalize">{{ formatRole(iface.interface_role) }}</span>
              </div>

              <!-- Port -->
              <div class="flex items-center justify-between">
                <span class="text-xs text-text-secondary uppercase tracking-wider">Port</span>
                <span class="text-sm text-text font-mono">{{ iface.listen_port }}</span>
              </div>

              <!-- Connections -->
              <div class="flex items-center justify-between">
                <span class="text-xs text-text-secondary uppercase tracking-wider">Connections</span>
                <div class="text-sm">
                  <span class="text-primary-600 dark:text-primary-400 font-medium">{{ iface.connected_count || 0 }}</span>
                  <span class="text-text-secondary"> / {{ iface.connection_count || 0 }}</span>
                </div>
              </div>

              <!-- Status -->
              <div class="flex items-center justify-between">
                <span class="text-xs text-text-secondary uppercase tracking-wider">Status</span>
                <div class="flex items-center space-x-2">
                  <span
                    class="w-2 h-2 rounded-full"
                    :class="iface.status === 'active' ? 'bg-success-500 animate-pulse' : 'bg-gray-400'"
                  ></span>
                  <span class="text-sm capitalize" :class="iface.status === 'active' ? 'text-success-600 dark:text-success-400' : 'text-text-secondary'">
                    {{ iface.status }}
                  </span>
                </div>
              </div>
            </div>

            <!-- Card Actions -->
            <div class="p-4 pt-0 flex justify-end space-x-2">
              <button
                v-if="iface.status !== 'active'"
                @click="handleStart(iface)"
                class="p-2 rounded-md text-success-600 hover:bg-success-50 dark:hover:bg-success-900/20 transition-colors"
                title="Start"
              >
                <PlayIcon class="h-4 w-4" />
              </button>
              <button
                v-if="iface.status === 'active'"
                @click="handleStop(iface)"
                class="p-2 rounded-md text-warning-600 hover:bg-warning-50 dark:hover:bg-warning-900/20 transition-colors"
                title="Stop"
              >
                <StopIcon class="h-4 w-4" />
              </button>
              <button
                @click="handleRestart(iface)"
                class="p-2 rounded-md text-text-secondary hover:bg-surface-tertiary transition-colors"
                title="Restart"
              >
                <ArrowPathIcon class="h-4 w-4" />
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

      <!-- Empty State -->
      <div v-else-if="sortedInterfaces.length === 0" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <GlobeAltIcon class="mx-auto h-12 w-12 text-text-tertiary" />
            <h3 class="mt-2 text-sm font-semibold text-text">No interfaces found</h3>
            <p class="mt-1 text-sm text-text-secondary">No VPN interfaces match your current filters.</p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  GlobeAltIcon,
  ShieldCheckIcon,
  LockClosedIcon,
  CheckCircleIcon,
  XCircleIcon,
  MagnifyingGlassIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ServerIcon,
  UsersIcon,
  CloudIcon,
  ArrowsRightLeftIcon,
  ArrowPathIcon,
  PlayIcon,
  StopIcon,
  EllipsisVerticalIcon,
  TableCellsIcon,
  Squares2X2Icon
} from '@heroicons/vue/24/outline'
import { listInterfaces, getInterfaceStats, startInterface, stopInterface, restartInterface } from '@/services/unifiedVpnApi'

// State
const loading = ref(true)
const error = ref(null)
const interfaces = ref([])
const viewMode = ref('table')
const stats = ref({
  total: 0,
  active: 0,
  wireguard: 0,
  openvpn: 0
})

// Sorting
const sortColumn = ref('interface_name')
const sortOrder = ref('asc')

// Pagination
const currentPage = ref(1)
const pageSize = ref(20)

const filters = ref({
  search: '',
  protocol: '',
  status: '',
  role: ''
})

const pagination = ref({
  page: 1,
  pageSize: 20,
  total: 0,
  totalPages: 1
})

// Computed labels for filter buttons
const protocolLabel = computed(() => {
  if (!filters.value.protocol) return 'All Protocols'
  return filters.value.protocol === 'wireguard' ? 'WireGuard' : 'OpenVPN'
})

const statusLabel = computed(() => {
  if (!filters.value.status) return 'All Status'
  return filters.value.status.charAt(0).toUpperCase() + filters.value.status.slice(1)
})

const roleLabel = computed(() => {
  if (!filters.value.role) return 'All Roles'
  return formatRole(filters.value.role)
})

// Sorted interfaces
const sortedInterfaces = computed(() => {
  if (!sortColumn.value || !sortOrder.value) {
    return interfaces.value
  }

  return [...interfaces.value].sort((a, b) => {
    let aVal = a[sortColumn.value]
    let bVal = b[sortColumn.value]

    if (aVal == null) aVal = ''
    if (bVal == null) bVal = ''

    if (typeof aVal === 'string') aVal = aVal.toLowerCase()
    if (typeof bVal === 'string') bVal = bVal.toLowerCase()

    if (aVal < bVal) return sortOrder.value === 'asc' ? -1 : 1
    if (aVal > bVal) return sortOrder.value === 'asc' ? 1 : -1
    return 0
  })
})

// Paginated interfaces
const totalPages = computed(() => Math.ceil(sortedInterfaces.value.length / pageSize.value))
const paginatedInterfaces = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return sortedInterfaces.value.slice(start, end)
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

const formatRole = (role) => {
  if (!role) return 'Unknown'
  return role.replace(/_/g, ' ').replace(/\b\w/g, l => l.toUpperCase())
}

const getStatusBadgeClass = (status) => {
  const base = 'inline-flex items-center px-2 py-0.5 rounded text-xs font-medium capitalize'
  if (status === 'active') {
    return `${base} bg-success-100 dark:bg-success-900/30 text-success-700 dark:text-success-400`
  }
  return `${base} bg-surface-tertiary text-text-secondary`
}

const fetchStats = async () => {
  try {
    const response = await getInterfaceStats()
    if (response) {
      stats.value.total = (response.wireguard_count || 0) + (response.openvpn_count || 0)
      stats.value.active = response.active_interfaces || 0
      stats.value.wireguard = response.wireguard_count || 0
      stats.value.openvpn = response.openvpn_count || 0
    }
  } catch (err) {
    console.error('Failed to fetch stats:', err)
  }
}

const fetchInterfaces = async () => {
  loading.value = true
  error.value = null
  try {
    const params = {
      page: 1,
      page_size: 1000 // Fetch all for client-side sorting
    }
    if (filters.value.protocol) params.protocol = filters.value.protocol
    if (filters.value.status) params.status = filters.value.status
    if (filters.value.role) params.role = filters.value.role
    if (filters.value.search) params.search = filters.value.search

    const response = await listInterfaces(params)
    interfaces.value = response?.interfaces || []
    pagination.value.total = response?.total || 0
    pagination.value.totalPages = response?.total_pages || 1
  } catch (err) {
    console.error('Failed to fetch interfaces:', err)
    error.value = err.message || 'Failed to load interfaces'
  } finally {
    loading.value = false
  }
}

const handleStart = async (iface) => {
  try {
    await startInterface(iface.protocol, iface.id)
    await fetchInterfaces()
    await fetchStats()
  } catch (err) {
    console.error('Failed to start interface:', err)
  }
}

const handleStop = async (iface) => {
  try {
    await stopInterface(iface.protocol, iface.id)
    await fetchInterfaces()
    await fetchStats()
  } catch (err) {
    console.error('Failed to stop interface:', err)
  }
}

const handleRestart = async (iface) => {
  try {
    await restartInterface(iface.protocol, iface.id)
    await fetchInterfaces()
  } catch (err) {
    console.error('Failed to restart interface:', err)
  }
}

// Watch filters and reset pagination
watch(filters, () => {
  currentPage.value = 1
  fetchInterfaces()
}, { deep: true })

// Lifecycle
onMounted(() => {
  fetchStats()
  fetchInterfaces()
})
</script>

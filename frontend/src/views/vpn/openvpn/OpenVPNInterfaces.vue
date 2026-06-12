<template>
  <div class="min-h-screen">
    <!-- Header -->
    <div class="pt-2">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="phead">
          <div>
            <span class="k">[ OPENVPN INTERFACES ]</span>
            <h1>OpenVPN Interfaces</h1>
            <p class="sub">Manage OpenVPN server and client interfaces</p>
          </div>
          <div class="flex items-center space-x-3">
            <!-- Mass Delete Indicator -->
            <MassDeleteIndicator />
            <div class="flex items-center space-x-2 text-sm text-text-secondary">
              <div class="w-2 h-2 bg-success-500 rounded-full animate-pulse"></div>
              <span>Live</span>
            </div>
            <button
              type="button"
              @click="showAddTwinModal = true"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-surface-tertiary px-3 py-2 text-sm font-semibold text-text shadow-sm hover:bg-surface-secondary focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600"
            >
              <ShareIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
              Add Digital Twin
            </button>
            <router-link
              to="/vpn/openvpn/interfaces/add"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600"
            >
              <PlusIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
              Create Interface
            </router-link>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stats Cards -->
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
            <p class="text-xs text-text-secondary truncate">All configured interfaces</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Active -->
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
            <p class="text-xs text-text-secondary truncate">Running interfaces</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Total Clients -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Clients</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.totalClients }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <UsersIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Across all interfaces</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Connected Clients -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Connected Clients</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.connectedClients }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <SignalIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Active connections</p>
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

          <!-- Agent Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
              {{ filters.agent !== 'all' ? filters.agent : 'All Agents' }}
              <ChevronDownIcon class="-mr-1 h-5 w-5 text-text-secondary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-surface border border-border shadow-lg">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.agent = 'all'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ServerIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 h-5 w-5']" aria-hidden="true" />
                      All Agents
                    </button>
                  </MenuItem>
                  <MenuItem v-for="agent in availableAgents" :key="agent" v-slot="{ active }">
                    <button @click="filters.agent = agent" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ServerIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 h-5 w-5']" aria-hidden="true" />
                      {{ agent }}
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>

          <!-- Status Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
              {{ filters.status !== 'all' ? filters.status.charAt(0).toUpperCase() + filters.status.slice(1) : 'All Status' }}
              <ChevronDownIcon class="-mr-1 h-5 w-5 text-text-secondary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-surface border border-border shadow-lg">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'all'" :class="[active ? 'bg-surface-tertiary' : '', 'text-text flex items-center px-4 py-2 text-sm w-full text-left']">
                      All Status
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'active'" :class="[active ? 'bg-surface-tertiary' : '', 'text-text flex items-center px-4 py-2 text-sm w-full text-left']">
                      Active
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'inactive'" :class="[active ? 'bg-surface-tertiary' : '', 'text-text flex items-center px-4 py-2 text-sm w-full text-left']">
                      Inactive
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>
        </div>
      </div>

      <!-- Table View -->
      <div v-if="viewMode === 'table'" class="card">
        <div class="p-6 border-b border-border">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-text">Interfaces</h3>
              <p class="mt-1 text-sm text-text-secondary">{{ interfaces.length }} interface{{ interfaces.length !== 1 ? 's' : '' }} total</p>
            </div>
          </div>
        </div>

        <div v-if="loading" class="p-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
          <p class="mt-4 text-sm text-text-secondary">Loading interfaces...</p>
        </div>

        <div v-else-if="interfaces.length === 0" class="p-12 text-center">
          <GlobeAltIcon class="mx-auto h-12 w-12 text-text-secondary" />
          <h3 class="mt-2 text-sm font-medium text-text">No interfaces</h3>
          <p class="mt-1 text-sm text-text-secondary">Get started by creating a new OpenVPN interface.</p>
          <div class="mt-6">
            <router-link
              to="/vpn/openvpn/interfaces/add"
              class="inline-flex items-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
            >
              <PlusIcon class="-ml-0.5 mr-1.5 h-5 w-5" />
              Create Interface
            </router-link>
          </div>
        </div>

        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-border">
            <thead class="bg-surface-secondary">
              <tr>
                <!-- Twin connector gutter -->
                <th scope="col" class="w-6 py-3 pl-1 pr-0" aria-label="Twin cluster"></th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('interface_name')" class="group inline-flex">
                    Name
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                      <ChevronDownIcon v-if="sortColumn === 'interface_name' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'interface_name' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('agent_id')" class="group inline-flex">
                    Agent
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                      <ChevronDownIcon v-if="sortColumn === 'agent_id' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'agent_id' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('interface_role')" class="group inline-flex">
                    Role
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                      <ChevronDownIcon v-if="sortColumn === 'interface_role' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'interface_role' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Port</th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('client_count')" class="group inline-flex">
                    Connections
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                      <ChevronDownIcon v-if="sortColumn === 'client_count' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'client_count' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('status')" class="group inline-flex">
                    Status
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                      <ChevronDownIcon v-if="sortColumn === 'status' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'status' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-3 py-3 text-center text-xs font-medium text-text-secondary uppercase tracking-wider">Autostart</th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('interface_mode')" class="group inline-flex">
                    Mode
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                      <ChevronDownIcon v-if="sortColumn === 'interface_mode' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'interface_mode' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-3 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Address</th>
                <th scope="col" class="px-3 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
              </tr>
            </thead>
            <tbody class="bg-surface divide-y divide-border">
              <template v-for="cluster in tableClusters" :key="cluster.key">
              <!-- MASTER ROW -->
              <tr class="hover:bg-surface-hover">
                <!-- Connector gutter cell -->
                <td class="w-6 py-4 pl-1 pr-0 whitespace-nowrap align-middle text-center">
                  <button
                    v-if="cluster.twins.length > 0"
                    type="button"
                    @click="toggleCollapsed(cluster.key)"
                    :title="isCollapsed(cluster.key) ? 'Expand twins' : 'Collapse twins'"
                    class="inline-flex items-center justify-center w-5 h-5 rounded hover:bg-surface-tertiary transition-colors"
                    :aria-expanded="!isCollapsed(cluster.key)"
                  >
                    <ChevronDownIcon v-if="!isCollapsed(cluster.key)" class="h-3 w-3 text-text-tertiary" aria-hidden="true" />
                    <ChevronRightIcon v-else class="h-3 w-3 text-text-tertiary" aria-hidden="true" />
                  </button>
                  <span v-else class="inline-block w-5 h-5" aria-hidden="true" />
                </td>
                <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                  <div class="flex flex-col items-start gap-1">
                    <div class="flex items-center gap-2">
                      <component :is="getRoleIcon(cluster.master)" class="h-5 w-5" :class="getRoleIconColor(cluster.master)" />
                      <span class="text-sm font-medium text-text">{{ cluster.master.interface_name }}</span>
                    </div>
                    <TwinChipMenu v-if="twinFor('openvpn', cluster.master.id)" :link="twinFor('openvpn', cluster.master.id)"
                      @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                  </div>
                </td>
                <td class="whitespace-nowrap py-4 pl-4 pr-3 text-sm font-medium text-text sm:pl-3">
                  {{ cluster.master.agent_id }}
                </td>
                <td class="whitespace-nowrap px-3 py-4 text-sm">
                  <div class="flex items-center gap-2">
                    <component :is="getRoleIcon(cluster.master)" class="h-4 w-4" :class="getRoleIconColor(cluster.master)" />
                    <span class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset whitespace-pre-line text-center leading-tight" :class="getRoleBadgeClass(cluster.master)">
                      {{ getRoleDisplay(cluster.master) }}
                    </span>
                  </div>
                </td>
                <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                  {{ cluster.master.listen_port || 'N/A' }}
                </td>
                <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                  <span class="inline-flex items-center gap-x-1.5">
                    <span class="font-medium">{{ cluster.master.connected_clients || 0 }}</span>
                    <span class="text-text-secondary">/</span>
                    <span>{{ cluster.master.client_count || 0 }}</span>
                  </span>
                </td>
                <td class="whitespace-nowrap px-3 py-4 text-sm">
                  <span
                    :class="[
                      'inline-flex items-center gap-x-1.5 rounded-md px-2 py-1 text-xs font-medium',
                      cluster.master.status === 'active'
                        ? 'bg-success-50 text-success-700 dark:bg-success-900/20 dark:text-success-400'
                        : 'bg-surface-secondary text-text-secondary'
                    ]"
                  >
                    <span :class="['h-1.5 w-1.5 rounded-full', cluster.master.status === 'active' ? 'bg-success-500' : 'bg-text-secondary']"></span>
                    {{ cluster.master.status }}
                  </span>
                </td>
                <!-- Autostart Toggle Column -->
                <td class="whitespace-nowrap px-3 py-4 text-sm text-center">
                  <SwitchGroup>
                    <div class="flex items-center justify-center">
                      <Switch
                        :model-value="cluster.master.autostart"
                        @update:model-value="toggleAutostart(cluster.master)"
                        :disabled="autostartLoading[cluster.master.id]"
                        :class="[
                          cluster.master.autostart ? 'bg-primary-600' : 'bg-surface-tertiary',
                          autostartLoading[cluster.master.id] ? 'opacity-50 cursor-wait' : 'cursor-pointer',
                          'relative inline-flex h-6 w-11 flex-shrink-0 rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2 dark:focus:ring-offset-surface'
                        ]"
                      >
                        <span class="sr-only">Autostart {{ cluster.master.autostart ? 'enabled' : 'disabled' }}</span>
                        <span :class="[cluster.master.autostart ? 'translate-x-5' : 'translate-x-0', 'pointer-events-none relative inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                      </Switch>
                    </div>
                  </SwitchGroup>
                </td>
                <!-- Mode (OpenVPN-specific) -->
                <td class="whitespace-nowrap px-3 py-4 text-sm">
                  <span class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset" :class="getModeBadgeClass(cluster.master)">
                    {{ getModeDisplay(cluster.master) }}
                  </span>
                </td>
                <!-- Address (OpenVPN-specific) -->
                <td class="px-3 py-4 text-sm text-text">
                  <div class="flex flex-col gap-0.5">
                    <div>{{ cluster.master.server_network || 'N/A' }}</div>
                    <div v-if="cluster.master.server_network_ipv6" class="text-xs text-text-secondary" :title="cluster.master.server_network_ipv6">
                      {{ shortenIPv6(cluster.master.server_network_ipv6) }}
                    </div>
                  </div>
                </td>
                <td class="whitespace-nowrap px-3 py-4 text-sm text-right">
                  <div class="flex items-center justify-end gap-0.5">
                    <AppTooltip text="Start Interface">
                      <button type="button" @click="startInterface(cluster.master)" :disabled="cluster.master.status === 'active' || cluster.master.status === 'running'" :class="['p-1 rounded-md transition-colors', cluster.master.status === 'active' || cluster.master.status === 'running' ? 'text-text-secondary cursor-not-allowed' : 'text-success-600 hover:bg-success-50 dark:text-success-400 dark:hover:bg-success-900/20']">
                        <PlayIcon class="h-5 w-5" />
                      </button>
                    </AppTooltip>
                    <AppTooltip text="Stop Interface">
                      <button type="button" @click="stopInterface(cluster.master)" :disabled="cluster.master.status === 'inactive' || cluster.master.status === 'stopped'" :class="['p-1 rounded-md transition-colors', cluster.master.status === 'inactive' || cluster.master.status === 'stopped' ? 'text-text-secondary cursor-not-allowed' : 'text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20']">
                        <StopIcon class="h-5 w-5" />
                      </button>
                    </AppTooltip>
                    <AppTooltip text="Restart Interface">
                      <button type="button" @click="restartInterface(cluster.master)" class="p-1 rounded-md text-info-600 hover:bg-info-50 dark:text-info-400 dark:hover:bg-info-900/20 transition-colors">
                        <ArrowPathIcon class="h-5 w-5" />
                      </button>
                    </AppTooltip>
                    <AppTooltip text="Edit Interface">
                      <button type="button" @click="openEditModal(cluster.master)" class="p-1 rounded-md text-primary-600 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20 transition-colors">
                        <PencilIcon class="h-5 w-5" />
                      </button>
                    </AppTooltip>
                    <button v-if="cluster.master.interface_role === 'overlay_clients'" type="button" @click="navigateToExitPool(cluster.master)" class="p-1 rounded-md text-warning-600 hover:bg-warning-50 dark:text-warning-400 dark:hover:bg-warning-900/20 transition-colors" title="Manage Exit Pool">
                      <EyeIcon class="h-5 w-5" />
                    </button>
                    <AppTooltip text="Delete Interface">
                      <button type="button" @click="confirmDeleteInterface(cluster.master)" class="p-1 rounded-md text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20 transition-colors">
                        <TrashIcon class="h-5 w-5" />
                      </button>
                    </AppTooltip>
                  </div>
                </td>
              </tr>

              <!-- TWIN ROWS -->
              <template v-if="cluster.twins.length > 0 && !isCollapsed(cluster.key)">
                <tr v-for="(twin, twinIdx) in cluster.twins" :key="`openvpn-twin-${twin.id}`" class="hover:bg-surface-hover bg-surface-secondary/40">
                  <td class="w-6 py-4 pl-1 pr-0 whitespace-nowrap text-border-secondary align-top">
                    <TwinClusterConnector :variant="twinIdx === cluster.twins.length - 1 ? 'elbow-last' : 'elbow-mid'" class="text-border-secondary" />
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                    <div class="flex flex-col items-start gap-1">
                      <div class="flex items-center gap-1.5">
                        <component :is="getRoleIcon(twin)" class="h-5 w-5" :class="getRoleIconColor(twin)" />
                        <span class="text-sm font-medium text-text">{{ twin.interface_name }}</span>
                      </div>
                      <TwinChipMenu v-if="twinFor('openvpn', twin.id)" :link="twinFor('openvpn', twin.id)"
                        @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                    </div>
                  </td>
                  <td class="whitespace-nowrap py-4 pl-4 pr-3 text-sm font-medium text-text sm:pl-3">
                    {{ twin.agent_id }}
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <div class="flex items-center gap-2">
                      <component :is="getRoleIcon(twin)" class="h-4 w-4" :class="getRoleIconColor(twin)" />
                      <span class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset" :class="getRoleBadgeClass(twin)">{{ getRoleDisplay(twin) }}</span>
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text">{{ twin.listen_port || 'N/A' }}</td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                    <span class="inline-flex items-center gap-x-1.5">
                      <span class="font-medium">{{ twin.connected_clients || 0 }}</span>
                      <span class="text-text-secondary">/</span>
                      <span>{{ twin.client_count || 0 }}</span>
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <span :class="['inline-flex items-center gap-x-1.5 rounded-md px-2 py-1 text-xs font-medium', twin.status === 'active' ? 'bg-success-50 text-success-700 dark:bg-success-900/20 dark:text-success-400' : 'bg-surface-secondary text-text-secondary']">
                      <span :class="['h-1.5 w-1.5 rounded-full', twin.status === 'active' ? 'bg-success-500' : 'bg-text-secondary']"></span>
                      {{ twin.status }}
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-center">
                    <SwitchGroup>
                      <div class="flex items-center justify-center">
                        <Switch :model-value="twin.autostart" @update:model-value="toggleAutostart(twin)" :disabled="autostartLoading[twin.id]" :class="[twin.autostart ? 'bg-primary-600' : 'bg-surface-tertiary', autostartLoading[twin.id] ? 'opacity-50 cursor-wait' : 'cursor-pointer', 'relative inline-flex h-6 w-11 flex-shrink-0 rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2 dark:focus:ring-offset-surface']">
                          <span class="sr-only">Autostart {{ twin.autostart ? 'enabled' : 'disabled' }}</span>
                          <span :class="[twin.autostart ? 'translate-x-5' : 'translate-x-0', 'pointer-events-none relative inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                        </Switch>
                      </div>
                    </SwitchGroup>
                  </td>
                  <!-- Mode (OpenVPN-specific) -->
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <span class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset" :class="getModeBadgeClass(twin)">{{ getModeDisplay(twin) }}</span>
                  </td>
                  <!-- Address (OpenVPN-specific) -->
                  <td class="px-3 py-4 text-sm text-text">
                    <div class="flex flex-col gap-0.5">
                      <div>{{ twin.server_network || 'N/A' }}</div>
                      <div v-if="twin.server_network_ipv6" class="text-xs text-text-secondary" :title="twin.server_network_ipv6">{{ shortenIPv6(twin.server_network_ipv6) }}</div>
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-right">
                    <div class="flex items-center justify-end gap-0.5">
                      <AppTooltip text="Start"><button type="button" @click="startInterface(twin)" :disabled="twin.status === 'active' || twin.status === 'running'" :class="['p-1 rounded-md transition-colors', twin.status === 'active' || twin.status === 'running' ? 'text-text-secondary cursor-not-allowed' : 'text-success-600 hover:bg-success-50 dark:text-success-400 dark:hover:bg-success-900/20']"><PlayIcon class="h-5 w-5" /></button></AppTooltip>
                      <AppTooltip text="Stop"><button type="button" @click="stopInterface(twin)" :disabled="twin.status === 'inactive' || twin.status === 'stopped'" :class="['p-1 rounded-md transition-colors', twin.status === 'inactive' || twin.status === 'stopped' ? 'text-text-secondary cursor-not-allowed' : 'text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20']"><StopIcon class="h-5 w-5" /></button></AppTooltip>
                      <AppTooltip text="Restart"><button type="button" @click="restartInterface(twin)" class="p-1 rounded-md text-info-600 hover:bg-info-50 dark:text-info-400 dark:hover:bg-info-900/20 transition-colors"><ArrowPathIcon class="h-5 w-5" /></button></AppTooltip>
                      <AppTooltip text="Edit"><button type="button" @click="openEditModal(twin)" class="p-1 rounded-md text-primary-600 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20 transition-colors"><PencilIcon class="h-5 w-5" /></button></AppTooltip>
                      <button v-if="twin.interface_role === 'overlay_clients'" type="button" @click="navigateToExitPool(twin)" class="p-1 rounded-md text-warning-600 hover:bg-warning-50 dark:text-warning-400 dark:hover:bg-warning-900/20 transition-colors" title="Manage Exit Pool"><EyeIcon class="h-5 w-5" /></button>
                      <AppTooltip text="Delete"><button type="button" @click="confirmDeleteInterface(twin)" class="p-1 rounded-md text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20 transition-colors"><TrashIcon class="h-5 w-5" /></button></AppTooltip>
                    </div>
                  </td>
                </tr>
              </template>

              </template>
            </tbody>
          </table>
          <div class="px-6 py-4 border-t border-border">
            <div class="flex items-center justify-between">
              <span class="text-sm text-text-secondary">
                {{ sortedInterfaces.length }} item(s)
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- Card View -->
      <div v-else-if="viewMode === 'cards'" class="mt-2">
        <!-- Cluster-aware card layout: master card + indented twin cards -->
        <template v-for="cluster in tableClusters" :key="`ovpn-cg-${cluster.key}`">
          <!-- Master card (or standalone) -->
          <div class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3 mb-0">
          <div
            class="col-span-1 flex flex-col divide-y divide-border rounded-lg bg-surface shadow border border-border hover:shadow-lg transition-shadow"
          >
          <div class="flex flex-1 flex-col p-6">
            <div class="mx-auto h-16 w-16 flex-shrink-0 rounded-full bg-primary-600 flex items-center justify-center">
              <GlobeAltIcon class="h-8 w-8 text-white" />
            </div>
            <h3 class="mt-6 text-sm font-semibold text-text text-center flex items-center justify-center gap-1.5">
              {{ cluster.master.interface_name }}
            </h3>
            <div v-if="twinFor('openvpn', cluster.master.id)" class="mt-1 flex min-w-0 justify-center">
              <TwinChipMenu :link="twinFor('openvpn', cluster.master.id)"
                @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
            </div>
            <dl class="mt-1 flex grow flex-col justify-between">
              <dt class="sr-only">Agent</dt>
              <dd class="text-xs text-text-secondary flex items-center justify-center space-x-1 mt-2">
                <ServerIcon class="h-3 w-3" />
                <span>{{ cluster.master.agent_id }}</span>
              </dd>
              <dt class="sr-only">Type</dt>
              <dd class="mt-3 flex justify-center flex-wrap gap-2">
                <span :class="['inline-flex items-center rounded-md px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset', cluster.master.interface_type === 'server' ? 'bg-info-50 text-info-700 ring-info-600/20 dark:bg-info-900/30 dark:text-info-400 dark:ring-info-400/30' : 'bg-secondary-50 text-secondary-700 ring-secondary-600/20 dark:bg-secondary-900/30 dark:text-secondary-400 dark:ring-secondary-400/30']">
                  {{ cluster.master.interface_type }}
                </span>
                <span class="inline-flex items-center rounded-md px-2.5 py-0.5 text-xs font-medium bg-surface-secondary text-text-secondary ring-1 ring-inset ring-border">
                  {{ cluster.master.protocol }}:{{ cluster.master.listen_port }}
                </span>
              </dd>
              <dd class="mt-3 flex justify-center items-center gap-2 flex-wrap">
                <span :class="getStatusClass(cluster.master.status)" class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium">
                  <span v-if="cluster.master.status === 'active'" class="w-1.5 h-1.5 rounded-full bg-success-600 dark:bg-success-400"></span>
                  {{ cluster.master.status }}
                </span>
                <span class="inline-flex items-center rounded-full bg-primary-100 dark:bg-primary-900/30 px-2.5 py-0.5 text-xs font-medium text-info-700 dark:text-info-400">
                  <UsersIcon class="h-3 w-3 mr-1" />
                  {{ cluster.master.connected_clients || 0 }}/{{ cluster.master.client_count || 0 }}
                </span>
              </dd>
              <dd class="mt-3 flex justify-center items-center">
                <SwitchGroup as="div" class="flex items-center gap-2">
                  <SwitchLabel class="text-xs font-medium text-text">Autostart</SwitchLabel>
                  <Switch :model-value="cluster.master.autostart" @update:model-value="toggleAutostart(cluster.master)" :disabled="autostartLoading[cluster.master.id]" :class="[cluster.master.autostart ? 'bg-primary-600' : 'bg-surface-tertiary', autostartLoading[cluster.master.id] ? 'opacity-50 cursor-wait' : 'cursor-pointer', 'relative inline-flex h-6 w-11 flex-shrink-0 rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2 dark:focus:ring-offset-surface']">
                    <span class="sr-only">Autostart {{ cluster.master.autostart ? 'enabled' : 'disabled' }}</span>
                    <span :class="[cluster.master.autostart ? 'translate-x-5' : 'translate-x-0', 'pointer-events-none relative inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                  </Switch>
                </SwitchGroup>
              </dd>
            </dl>
          </div>
          <div class="flex divide-x divide-border">
            <div class="flex w-0 flex-1"><button @click="startInterface(cluster.master)" :disabled="cluster.master.status === 'active'" class="relative -mr-px inline-flex w-0 flex-1 items-center justify-center gap-x-2 rounded-bl-lg border border-transparent py-4 text-sm font-medium hover:bg-surface-tertiary transition-colors disabled:opacity-50 disabled:cursor-not-allowed text-primary-600 dark:text-primary-400"><PlayIcon class="h-5 w-5" />Start</button></div>
            <div class="-ml-px flex w-0 flex-1"><button @click="stopInterface(cluster.master)" :disabled="cluster.master.status === 'inactive'" class="relative inline-flex w-0 flex-1 items-center justify-center gap-x-2 border border-transparent py-4 text-sm font-medium hover:bg-surface-tertiary transition-colors disabled:opacity-50 disabled:cursor-not-allowed text-primary-600 dark:text-primary-400"><StopIcon class="h-5 w-5" />Stop</button></div>
            <div class="-ml-px flex w-0 flex-1"><button @click="openEditModal(cluster.master)" :class="['relative inline-flex w-0 flex-1 items-center justify-center gap-x-2 border border-transparent py-4 text-sm font-medium hover:bg-surface-tertiary transition-colors text-primary-600 dark:text-primary-400', cluster.master.interface_role !== 'overlay_clients' ? 'rounded-br-lg' : '']"><PencilIcon class="h-5 w-5" />Edit</button></div>
            <div v-if="cluster.master.interface_role === 'overlay_clients'" class="-ml-px flex w-0 flex-1"><button @click="navigateToExitPool(cluster.master)" class="relative inline-flex w-0 flex-1 items-center justify-center gap-x-2 rounded-br-lg border border-transparent py-4 text-sm font-medium hover:bg-surface-tertiary transition-colors text-warning-600 dark:text-warning-400"><EyeIcon class="h-5 w-5" />Exits</button></div>
          </div>
        </div>
        </div>

          <!-- Twin cards — indented with left border + elbow connector -->
          <template v-if="cluster.twins.length > 0 && !isCollapsed(cluster.key)">
            <div
              v-for="(twin, twinIdx) in cluster.twins"
              :key="`ovpn-card-twin-${twin.id}`"
              class="relative pl-6 sm:pl-8 border-l-2 border-border-secondary mt-3"
            >
              <div class="absolute -left-px top-0 text-border-secondary">
                <TwinClusterConnector :variant="twinIdx === cluster.twins.length - 1 ? 'elbow-last' : 'elbow-mid'" class="text-border-secondary" />
              </div>
              <div class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3">
                <div class="col-span-1 flex flex-col divide-y divide-border rounded-lg bg-surface shadow border border-border hover:shadow-lg transition-shadow">
                  <div class="flex flex-1 flex-col p-6">
                    <div class="mx-auto h-16 w-16 flex-shrink-0 rounded-full bg-primary-600/70 flex items-center justify-center">
                      <GlobeAltIcon class="h-8 w-8 text-white" />
                    </div>
                    <h3 class="mt-6 text-sm font-semibold text-text text-center flex items-center justify-center gap-1.5">
                      {{ twin.interface_name }}
                    </h3>
                    <div v-if="twinFor('openvpn', twin.id)" class="mt-1 flex min-w-0 justify-center">
                      <TwinChipMenu :link="twinFor('openvpn', twin.id)" @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                    </div>
                    <dl class="mt-1 flex grow flex-col justify-between">
                      <dt class="sr-only">Agent</dt>
                      <dd class="text-xs text-text-secondary flex items-center justify-center space-x-1 mt-2">
                        <ServerIcon class="h-3 w-3" />
                        {{ twin.agent_id }}
                      </dd>
                      <dd class="mt-3 flex justify-center flex-wrap gap-2">
                        <span :class="['inline-flex items-center rounded-md px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset', twin.interface_type === 'server' ? 'bg-info-50 text-info-700 ring-info-600/20 dark:bg-info-900/30 dark:text-info-400 dark:ring-info-400/30' : 'bg-secondary-50 text-secondary-700 ring-secondary-600/20 dark:bg-secondary-900/30 dark:text-secondary-400 dark:ring-secondary-400/30']">{{ twin.interface_type }}</span>
                        <span class="inline-flex items-center rounded-md px-2.5 py-0.5 text-xs font-medium bg-surface-secondary text-text-secondary ring-1 ring-inset ring-border">{{ twin.protocol }}:{{ twin.listen_port }}</span>
                      </dd>
                      <dd class="mt-3 flex justify-center items-center gap-2 flex-wrap">
                        <span :class="getStatusClass(twin.status)" class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium">
                          <span v-if="twin.status === 'active'" class="w-1.5 h-1.5 rounded-full bg-success-600 dark:bg-success-400"></span>
                          {{ twin.status }}
                        </span>
                        <span class="inline-flex items-center rounded-full bg-primary-100 dark:bg-primary-900/30 px-2.5 py-0.5 text-xs font-medium text-info-700 dark:text-info-400">
                          <UsersIcon class="h-3 w-3 mr-1" />{{ twin.connected_clients || 0 }}/{{ twin.client_count || 0 }}
                        </span>
                      </dd>
                      <dd class="mt-3 flex justify-center items-center">
                        <SwitchGroup as="div" class="flex items-center gap-2">
                          <SwitchLabel class="text-xs font-medium text-text">Autostart</SwitchLabel>
                          <Switch :model-value="twin.autostart" @update:model-value="toggleAutostart(twin)" :disabled="autostartLoading[twin.id]" :class="[twin.autostart ? 'bg-primary-600' : 'bg-surface-tertiary', autostartLoading[twin.id] ? 'opacity-50 cursor-wait' : 'cursor-pointer', 'relative inline-flex h-6 w-11 flex-shrink-0 rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2 dark:focus:ring-offset-surface']">
                            <span class="sr-only">Autostart {{ twin.autostart ? 'enabled' : 'disabled' }}</span>
                            <span :class="[twin.autostart ? 'translate-x-5' : 'translate-x-0', 'pointer-events-none relative inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                          </Switch>
                        </SwitchGroup>
                      </dd>
                    </dl>
                  </div>
                  <div class="flex divide-x divide-border">
                    <div class="flex w-0 flex-1"><button @click="startInterface(twin)" :disabled="twin.status === 'active'" class="relative -mr-px inline-flex w-0 flex-1 items-center justify-center gap-x-2 rounded-bl-lg border border-transparent py-4 text-sm font-medium hover:bg-surface-tertiary transition-colors disabled:opacity-50 disabled:cursor-not-allowed text-primary-600 dark:text-primary-400"><PlayIcon class="h-5 w-5" />Start</button></div>
                    <div class="-ml-px flex w-0 flex-1"><button @click="stopInterface(twin)" :disabled="twin.status === 'inactive'" class="relative inline-flex w-0 flex-1 items-center justify-center gap-x-2 border border-transparent py-4 text-sm font-medium hover:bg-surface-tertiary transition-colors disabled:opacity-50 disabled:cursor-not-allowed text-primary-600 dark:text-primary-400"><StopIcon class="h-5 w-5" />Stop</button></div>
                    <div class="-ml-px flex w-0 flex-1"><button @click="openEditModal(twin)" class="relative inline-flex w-0 flex-1 items-center justify-center gap-x-2 rounded-br-lg border border-transparent py-4 text-sm font-medium hover:bg-surface-tertiary transition-colors text-primary-600 dark:text-primary-400"><PencilIcon class="h-5 w-5" />Edit</button></div>
                  </div>
                </div>
              </div>
            </div>
          </template>
        </template>
      </div>

      <!-- Empty State -->
      <div v-if="!loading && filteredInterfaces.length === 0" class="mt-8 text-center py-12 card">
        <GlobeAltIcon class="mx-auto h-12 w-12 text-text-secondary" />
        <h3 class="mt-2 text-sm font-medium text-text">No interfaces found</h3>
        <p class="mt-1 text-sm text-text-secondary">
          {{ filters.search || filters.agent !== 'all' || filters.status !== 'all' ? 'Try adjusting your filters' : 'Get started by creating a new OpenVPN interface.' }}
        </p>
      </div>
    </div>

    <!-- Create Interface Modal -->
    <div v-if="showCreateModal" class="fixed inset-0 bg-overlay flex items-center justify-center z-50 p-4">
      <div class="bg-surface rounded-lg max-w-4xl w-full mx-4 max-h-[90vh] overflow-y-auto">
        <!-- Modal Header -->
        <div class="sticky top-0 bg-surface px-6 py-4 border-b border-border z-10">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-medium text-text">Create OpenVPN Interface</h3>
              <p class="mt-1 text-sm text-text-secondary">Step {{ wizardStep }} of 2</p>
            </div>
            <button @click="closeCreateModal" class="text-text-secondary hover:text-text">
              <XMarkIcon class="h-6 w-6" />
            </button>
          </div>
        </div>

        <!-- Step 1: Role Selection -->
        <div v-if="wizardStep === 1" class="p-6 space-y-6">
          <div>
            <h4 class="text-sm font-medium text-text mb-4">Select Interface Role</h4>
            <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
              <!-- Server Role -->
              <button
                type="button"
                @click="selectRole('server')"
                :class="[
                  'p-6 rounded-lg border-2 transition-all text-left',
                  formData.interface_role === 'server'
                    ? 'border-primary-600 bg-primary-50 dark:bg-primary-900/20'
                    : 'border-border hover:border-primary-400'
                ]"
              >
                <div class="flex flex-col items-start space-y-3">
                  <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <svg class="h-6 w-6 text-primary-600 dark:text-primary-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M5.25 14.25h13.5m-13.5 0a3 3 0 01-3-3m3 3a3 3 0 100 6h13.5a3 3 0 100-6m-16.5-3a3 3 0 013-3h13.5a3 3 0 013 3m-19.5 0a4.5 4.5 0 01.9-2.7L5.737 5.1a3.375 3.375 0 012.7-1.35h7.126c1.062 0 2.062.5 2.7 1.35l2.587 3.45a4.5 4.5 0 01.9 2.7m0 0a3 3 0 01-3 3m0 3h.008v.008h-.008v-.008zm0-6h.008v.008h-.008v-.008zm-3 6h.008v.008h-.008v-.008zm0-6h.008v.008h-.008v-.008z" />
                    </svg>
                  </div>
                  <div>
                    <h5 class="font-semibold text-text">VPN Server</h5>
                    <p class="text-sm text-text-secondary mt-1">Standard OpenVPN server for remote clients</p>
                  </div>
                </div>
              </button>

              <!-- Routing Role -->
              <button
                type="button"
                @click="selectRole('routing')"
                :class="[
                  'p-6 rounded-lg border-2 transition-all text-left',
                  formData.interface_role === 'routing'
                    ? 'border-primary-600 bg-primary-50 dark:bg-primary-900/20'
                    : 'border-border hover:border-primary-400'
                ]"
              >
                <div class="flex flex-col items-start space-y-3">
                  <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <svg class="h-6 w-6 text-primary-600 dark:text-primary-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M7.5 21L3 16.5m0 0L7.5 12M3 16.5h13.5m0-13.5L21 7.5m0 0L16.5 12M21 7.5H7.5" />
                    </svg>
                  </div>
                  <div>
                    <h5 class="font-semibold text-text">Site-to-Site</h5>
                    <p class="text-sm text-text-secondary mt-1">Connect remote networks and offices</p>
                  </div>
                </div>
              </button>

              <!-- Overlay Role -->
              <button
                type="button"
                @click="selectRole('overlay')"
                :class="[
                  'p-6 rounded-lg border-2 transition-all text-left',
                  formData.interface_role === 'overlay'
                    ? 'border-primary-600 bg-primary-50 dark:bg-primary-900/20'
                    : 'border-border hover:border-primary-400'
                ]"
              >
                <div class="flex flex-col items-start space-y-3">
                  <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <svg class="h-6 w-6 text-primary-600 dark:text-primary-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M6.429 9.75L2.25 12l4.179 2.25m0-4.5l5.571 3 5.571-3m-11.142 0L2.25 7.5 12 2.25l9.75 5.25-4.179 2.25m0 0L21.75 12l-4.179 2.25m0 0l4.179 2.25L12 21.75 2.25 16.5l4.179-2.25m11.142 0l-5.571 3-5.571-3" />
                    </svg>
                  </div>
                  <div>
                    <h5 class="font-semibold text-text">Overlay Network</h5>
                    <p class="text-sm text-text-secondary mt-1">Multi-tenant with network namespaces</p>
                  </div>
                </div>
              </button>
            </div>
          </div>

          <!-- Actions Step 1 -->
          <div class="flex justify-end space-x-3 pt-4 border-t border-border">
            <button
              type="button"
              @click="closeCreateModal"
              class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-md hover:bg-surface-tertiary"
            >
              Cancel
            </button>
            <button
              type="button"
              @click="wizardStep = 2"
              :disabled="!formData.interface_role"
              class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-md hover:bg-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              Next: Configuration
            </button>
          </div>
        </div>

        <!-- Step 2: Configuration -->
        <form v-if="wizardStep === 2" @submit.prevent="submitCreate" class="p-6 space-y-6">
          <!-- Basic Configuration -->
          <Disclosure v-slot="{ open }" defaultOpen>
            <DisclosureButton class="flex w-full justify-between items-center rounded-lg bg-surface-tertiary/50 px-4 py-3 text-left text-sm font-medium hover:bg-surface-tertiary">
              <span>Basic Configuration</span>
              <ChevronUpIcon :class="[open ? 'rotate-180 transform' : '', 'h-5 w-5 transition-transform duration-200']" />
            </DisclosureButton>
            <DisclosurePanel class="px-4 pt-4 pb-2 space-y-4">
              <!-- Agent Selection - DROPDOWN -->
              <div>
                <label class="block text-sm font-medium text-text mb-2">
                  Agent <span class="text-error-500">*</span>
                </label>
                <Menu as="div" class="relative">
                  <MenuButton class="inline-flex w-full justify-between gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
                    {{ selectedAgent ? selectedAgent.name : 'Select Agent' }}
                    <ChevronUpIcon class="-mr-1 h-5 w-5 text-text-tertiary rotate-180" aria-hidden="true" />
                  </MenuButton>
                  <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                    <MenuItems class="absolute left-0 z-10 mt-2 w-full origin-top-left rounded-md bg-surface shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none max-h-60 overflow-auto">
                      <div class="py-1">
                        <MenuItem v-for="agent in agents" :key="agent.id" v-slot="{ active }">
                          <button type="button" @click="selectAgent(agent)" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                            <span :class="[agent.status === 'connected' ? 'bg-success-500' : 'bg-text-secondary', 'inline-block w-2 h-2 rounded-full mr-2']"></span>
                            {{ agent.name }}
                          </button>
                        </MenuItem>
                      </div>
                    </MenuItems>
                  </transition>
                </Menu>
                <p v-if="!formData.agent_id" class="mt-1 text-xs text-primary-600 dark:text-primary-400">Agent selection required</p>
              </div>

              <!-- Interface Name -->
              <div>
                <label class="block text-sm font-medium text-text mb-2">
                  Interface Name <span class="text-error-500">*</span>
                </label>
                <input
                  v-model="formData.interface_name"
                  type="text"
                  required
                  placeholder="ovpn0"
                  class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
                />
              </div>

              <!-- Protocol & Port -->
              <div class="grid grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    Protocol <span class="text-error-500">*</span>
                  </label>
                  <Listbox v-model="formData.protocol">
                    <div class="relative">
                      <ListboxButton class="relative w-full cursor-pointer rounded-md bg-surface py-2 pl-3 pr-10 text-left border border-border focus:outline-none focus:ring-2 focus:ring-primary-500">
                        <span class="block truncate text-text">{{ selectedProtocol.label }}</span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                          <ChevronUpIcon class="h-5 w-5 text-text-tertiary rotate-180" aria-hidden="true" />
                        </span>
                      </ListboxButton>
                      <transition
                        leave-active-class="transition duration-100 ease-in"
                        leave-from-class="opacity-100"
                        leave-to-class="opacity-0"
                      >
                        <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none">
                          <ListboxOption
                            v-for="option in protocolOptions"
                            :key="option.value"
                            :value="option.value"
                            v-slot="{ active, selected }"
                            as="template"
                          >
                            <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-pointer select-none py-2 pl-3 pr-9']">
                              <div>
                                <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">{{ option.label }}</span>
                                <span :class="[active ? 'text-primary-200' : 'text-text-secondary', 'text-xs']">{{ option.description }}</span>
                              </div>
                            </li>
                          </ListboxOption>
                        </ListboxOptions>
                      </transition>
                    </div>
                  </Listbox>
                </div>
                <!-- Port mit Tailwind Chevrons -->
                <div>
                  <label class="block text-sm font-medium text-text mb-2">
                    Port <span class="text-error-500">*</span>
                  </label>
                  <div class="relative">
                    <input
                      v-model="formData.listen_port"
                      type="text"
                      required
                      placeholder="1194"
                      @blur="validatePort"
                      :class="[
                        'w-full rounded-md border shadow-sm focus:ring-primary-500 pr-8',
                        portConflict || !isPortValid
                          ? 'border-error-500 focus:border-error-500'
                          : 'border-border focus:border-primary-500',
                        'bg-surface text-text'
                      ]"
                    />
                    <!-- Tailwind Chevron Increment/Decrement Buttons -->
                    <div class="absolute inset-y-0 right-0 flex flex-col border-l border-border">
                      <button
                        type="button"
                        @click="incrementPort"
                        class="px-2 hover:bg-surface-tertiary flex items-center justify-center flex-1 border-b border-border rounded-tr-md transition-colors"
                      >
                        <ChevronUpIcon class="h-3 w-3 text-text-secondary" />
                      </button>
                      <button
                        type="button"
                        @click="decrementPort"
                        class="px-2 hover:bg-surface-tertiary flex items-center justify-center flex-1 rounded-br-md transition-colors"
                      >
                        <ChevronDownIcon class="h-3 w-3 text-text-secondary" />
                      </button>
                    </div>
                  </div>
                  <p v-if="portConflict" class="mt-1 text-xs text-primary-600 dark:text-primary-400">Port {{ formData.listen_port }} is already in use</p>
                  <p v-else-if="!isPortValid" class="mt-1 text-xs text-primary-600 dark:text-primary-400">Port must be between 1-65535</p>
                  <p v-else class="mt-1 text-xs text-text-secondary">Port 1-65535</p>
                </div>
              </div>
            </DisclosurePanel>
          </Disclosure>

          <!-- Network Configuration -->
          <Disclosure v-slot="{ open }" defaultOpen>
            <DisclosureButton class="flex w-full justify-between items-center rounded-lg bg-surface-tertiary/50 px-4 py-3 text-left text-sm font-medium hover:bg-surface-tertiary">
              <span>Network Configuration</span>
              <ChevronUpIcon :class="[open ? 'rotate-180 transform' : '', 'h-5 w-5 transition-transform duration-200']" />
            </DisclosureButton>
            <DisclosurePanel class="px-4 pt-4 pb-2 space-y-4">
              <!-- Gateway IP/CIDR IPv4 -->
              <div>
                <label class="block text-sm font-medium text-text mb-2">
                  Gateway IP/CIDR (IPv4) <span class="text-error-500">*</span>
                </label>
                <input
                  v-model="formData.subnet"
                  type="text"
                  required
                  placeholder="z.B. 10.8.0.254/24"
                  @blur="checkSubnetConflict"
                  :class="[
                    'w-full rounded-md border shadow-sm focus:ring-primary-500',
                    !isCIDRValid(formData.subnet) || subnetConflict
                      ? 'border-error-500 focus:border-error-500'
                      : 'border-border focus:border-primary-500',
                    'bg-surface text-text'
                  ]"
                />
                <p v-if="subnetConflict" class="mt-1 text-xs text-primary-600 dark:text-primary-400">
                  Subnet {{ formData.subnet }} kollidiert mit {{ subnetConflict }}
                </p>
                <p v-else-if="!isCIDRValid(formData.subnet) && formData.subnet" class="mt-1 text-xs text-primary-600 dark:text-primary-400">
                  Ungueltige CIDR Notation. Bitte Gateway-IP mit Prefix angeben (z.B. 10.8.0.254/24)
                </p>
                <p v-else class="mt-1 text-xs text-text-secondary">
                  Gateway-IP mit CIDR Prefix (z.B. 10.8.0.254/24 fuer Client-Pool 10.8.0.1-253)
                </p>
              </div>

              <!-- VPN Subnet IPv6 -->
              <div>
                <label class="block text-sm font-medium text-text mb-2">
                  VPN Subnet (IPv6) <span class="text-text-secondary text-xs">Optional</span>
                </label>
                <input
                  v-model="formData.subnet_ipv6"
                  type="text"
                  placeholder="fd00::/64"
                  :class="[
                    'w-full rounded-md border shadow-sm focus:ring-primary-500',
                    !isCIDRv6Valid(formData.subnet_ipv6) && formData.subnet_ipv6
                      ? 'border-error-500 focus:border-error-500'
                      : 'border-border focus:border-primary-500',
                    'bg-surface text-text'
                  ]"
                />
                <p v-if="!isCIDRv6Valid(formData.subnet_ipv6) && formData.subnet_ipv6" class="mt-1 text-xs text-primary-600 dark:text-primary-400">
                  Invalid IPv6 CIDR notation
                </p>
                <p v-else class="mt-1 text-xs text-text-secondary">IPv6 CIDR notation (e.g., fd00::/64)</p>
              </div>

              <!-- DNS Servers -->
              <div>
                <label class="block text-sm font-medium text-text mb-2">
                  DNS Servers <span class="text-text-secondary text-xs">Optional</span>
                </label>
                <input
                  v-model="formData.dns"
                  type="text"
                  placeholder="8.8.8.8, 8.8.4.4"
                  class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
                />
                <p class="mt-1 text-xs text-text-secondary">Comma-separated DNS servers</p>
              </div>
            </DisclosurePanel>
          </Disclosure>

          <!-- PKI Configuration -->
          <Disclosure v-slot="{ open }">
            <DisclosureButton class="flex w-full justify-between items-center rounded-lg bg-surface-tertiary/50 px-4 py-3 text-left text-sm font-medium hover:bg-surface-tertiary">
              <span>PKI Configuration</span>
              <ChevronUpIcon :class="[open ? 'rotate-180 transform' : '', 'h-5 w-5 transition-transform duration-200']" />
            </DisclosureButton>
            <DisclosurePanel class="px-4 pt-4 pb-2 space-y-4">
              <!-- CA Selection -->
              <div>
                <label class="block text-sm font-medium text-text mb-2">
                  Certificate Authority <span class="text-text-secondary text-xs">Optional</span>
                </label>
                <input
                  v-model="formData.ca_id"
                  type="text"
                  placeholder="Leave empty for new CA"
                  class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500"
                />
                <p class="mt-1 text-xs text-text-secondary">Leave empty for automatic CA creation</p>
              </div>
            </DisclosurePanel>
          </Disclosure>

          <!-- Actions Step 2 -->
          <div class="flex justify-between space-x-3 pt-4 border-t border-border">
            <button
              type="button"
              @click="wizardStep = 1"
              class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-md hover:bg-surface-tertiary"
            >
              Back
            </button>
            <div class="flex space-x-3">
              <button
                type="button"
                @click="closeCreateModal"
                class="px-4 py-2 text-sm font-medium text-text bg-surface border border-border rounded-md hover:bg-surface-tertiary"
              >
                Cancel
              </button>
              <button
                type="submit"
                :disabled="creating || !canSubmit"
                class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-md hover:bg-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                {{ creating ? 'Erstelle...' : 'Interface Erstellen' }}
              </button>
            </div>
          </div>
        </form>
      </div>
    </div>
  </div>

  <!-- Edit Interface Modal — uses shared OpenVPNEditModal component.
       The component pre-fills ALL fields from props.interfaceData (including
       server_network_ipv6, tun_mtu, description, autostart, cipher,
       auth_digest, compress, keepalive, max_clients, client_to_client,
       log_verbosity) and handles the PUT request itself. Same component used
       by the Unified Interfaces view to guarantee feature parity. -->
  <OpenVPNEditModal
    :open="showEditModal"
    :interface-data="editingInterface"
    @close="closeEditModal"
    @updated="onInterfaceUpdated"
  />

  <!-- Delete Blocked Modal (when interface has clients) -->
  <TransitionRoot as="template" :show="deleteBlockedModalOpen">
    <Dialog as="div" class="relative z-50" @close="closeDeleteBlockedModal">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-text-secondary/75 transition-opacity" />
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
              <div class="sm:flex sm:items-start">
                <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/30 sm:mx-0 sm:h-10 sm:w-10">
                  <ExclamationTriangleIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                </div>
                <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left">
                  <DialogTitle as="h3" class="text-base font-semibold leading-6 text-text">
                    Cannot Delete Interface
                  </DialogTitle>
                  <div class="mt-2">
                    <!-- Single interface blocked -->
                    <template v-if="blockedInterface">
                      <p class="text-sm text-text-secondary">
                        The interface <strong class="text-text">{{ blockedInterface.interface_name }}</strong>
                        cannot be deleted because it has
                        <strong class="text-primary-600 dark:text-primary-400">{{ blockedClientCount }} {{ blockedClientCount === 1 ? 'client' : 'clients' }}</strong>
                        configured.
                      </p>
                      <p class="mt-3 text-sm text-text-secondary">
                        Please remove all clients from this interface before attempting to delete it.
                      </p>
                    </template>
                    <!-- Multiple interfaces blocked (bulk delete) -->
                    <template v-else-if="blockedInterfacesList.length > 0">
                      <p class="text-sm text-text-secondary">
                        The following interfaces cannot be deleted because they have clients configured:
                      </p>
                      <ul class="mt-2 space-y-1">
                        <li v-for="iface in blockedInterfacesList" :key="iface.id" class="text-sm">
                          <strong class="text-text">{{ iface.interface_name }}</strong>
                          <span class="text-primary-600 dark:text-primary-400"> ({{ iface.client_count }} {{ iface.client_count === 1 ? 'client' : 'clients' }})</span>
                        </li>
                      </ul>
                      <p class="mt-3 text-sm text-text-secondary">
                        Please remove all clients from these interfaces before attempting to delete them.
                      </p>
                    </template>
                  </div>
                </div>
              </div>
              <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
                <button
                  type="button"
                  @click="closeDeleteBlockedModal"
                  class="inline-flex w-full justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 sm:w-auto"
                >
                  OK
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>

  <!-- Push Routes Calculator Modal -->
  <AllowedIpsGeneratorModal
    :open="showPushRoutesCalculator"
    mode="openvpn"
    @close="showPushRoutesCalculator = false"
    @apply="applyPushRoutes"
  />

  <!-- Exit Pool Config Modal for overlay_clients -->
  <ExitPoolConfigModal
    :is-open="showExitPoolConfigModal"
    :interface-id="selectedInterfaceForExitPool?.id"
    vpn-type="openvpn"
    @close="showExitPoolConfigModal = false"
    @updated="loadInterfaces"
  />

  <AddTwinModal
    :open="showAddTwinModal"
    :interfaces="twinSourceInterfaces"
    protocol-filter="openvpn"
    @close="showAddTwinModal = false"
    @created="loadInterfaces"
  />

  <ConfirmationModal
    :is-open="unlinkTwinConfirmOpen"
    title="Unlink digital twin"
    message="The clone interface and all its peers/clients stay intact and become editable again; autosync stops. This does not delete anything."
    confirm-text="Unlink"
    variant="danger"
    @confirm="executeUnlinkTwin"
    @cancel="unlinkTwinConfirmOpen = false"
  />
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { GlobeAltIcon, UsersIcon, PlusIcon, XMarkIcon, ChevronUpIcon, ChevronDownIcon, ChevronUpDownIcon, ChevronRightIcon, PlayIcon, StopIcon, ArrowPathIcon, PencilIcon, TrashIcon, TableCellsIcon, Squares2X2Icon, MagnifyingGlassIcon, ServerIcon, CheckCircleIcon, ExclamationTriangleIcon, MapIcon, ShareIcon, CalculatorIcon, EyeIcon, SignalIcon } from '@heroicons/vue/24/outline'
import { useRouter } from 'vue-router'
import { Menu, MenuButton, MenuItems, MenuItem, Listbox, ListboxButton, ListboxOptions, ListboxOption, Disclosure, DisclosureButton, DisclosurePanel, Switch, SwitchGroup, SwitchLabel, Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { getOpenVPNInterfaces, createOpenVPNInterface, updateOpenVPNInterface, deleteOpenVPNInterface, startOpenVPNInterface, stopOpenVPNInterface, restartOpenVPNInterface, setOpenVPNAutostart } from '@/services/openvpnApi'
import { formatStatus } from '@/types/openvpn'
import { apiRequest } from '@/config/api'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'
import { useOpenVPNWebSocket } from '@/composables/useOpenVPNWebSocket'
import MassDeleteIndicator from '@/components/ui/MassDeleteIndicator.vue'
import AddTwinModal from '@/components/vpn/unified/AddTwinModal.vue'
import TwinChipMenu from '@/components/vpn/unified/TwinChipMenu.vue'
import TwinClusterConnector from '@/components/vpn/unified/TwinClusterConnector.vue'
import { useTwinLinks, groupTwinsAdjacent } from '@/composables/useTwinLinks'
import { useClusterGrouping } from '@/composables/useClusterGrouping'
import AllowedIpsGeneratorModal from '@/components/peers/AllowedIpsGeneratorModal.vue'
import ExitPoolConfigModal from '@/components/overlay/ExitPoolConfigModal.vue'
import OpenVPNEditModal from '@/components/vpn/openvpn/OpenVPNEditModal.vue'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const { showConfirm, showAlert } = useDialog()
const { showToast } = useToast()
const router = useRouter()

// Digital-twin link overlay + pill handlers. The twin-pair connector
// pill emits fully-resolved payloads (it knows both sides of the pair),
// so these handlers just issue the API call — keyed by the clone id.
const { refresh: refreshTwinLinks, twinFor } = useTwinLinks()

const openTwinGap = ({ parentId, cloneId }) => {
  const query = {}
  if (parentId) query.parent = parentId
  if (cloneId) query.clone = cloneId
  router.push({ path: '/vpn/unified/connections/gap-analyzer', query })
}
const toggleTwinAutosync = async ({ protocol, cloneId, next }) => {
  try {
    await apiRequest('/api/v1/interfaces/twin/autosync', {
      method: 'POST',
      data: { protocol, clone_interface_id: cloneId, autosync: next }
    })
    showToast(`Autosync ${next ? 'enabled' : 'disabled'} for this twin`, 'success')
    await refreshTwinLinks()
  } catch (e) {
    showToast(e?.message || 'Failed to change autosync', 'error')
  }
}
// v0.9.0.15 Headless-UI sweep: confirm via ConfirmationModal.
const unlinkTwinConfirmOpen = ref(false)
const unlinkTwinTarget = ref(null)
const unlinkTwin = ({ protocol, cloneId }) => {
  unlinkTwinTarget.value = { protocol, cloneId }
  unlinkTwinConfirmOpen.value = true
}
const executeUnlinkTwin = async () => {
  unlinkTwinConfirmOpen.value = false
  const t = unlinkTwinTarget.value
  if (!t) return
  try {
    await apiRequest('/api/v1/interfaces/twin/unlink', {
      method: 'POST',
      data: { protocol: t.protocol, clone_interface_id: t.cloneId }
    })
    showToast('Twin unlinked — clone released and kept intact', 'success')
    await refreshTwinLinks()
  } catch (e) {
    showToast(e?.message || 'Failed to unlink twin', 'error')
  } finally {
    unlinkTwinTarget.value = null
  }
}

// Exit Pool Config Modal state
const showExitPoolConfigModal = ref(false)
const selectedInterfaceForExitPool = ref(null)

// Open Exit Pool Config Modal for overlay_clients interfaces
const navigateToExitPool = (iface) => {
  selectedInterfaceForExitPool.value = iface
  showExitPoolConfigModal.value = true
}

// WebSocket real-time updates for OpenVPN interfaces
const { connected: wsConnected, totalConnectedClients: wsConnectedClients } = useOpenVPNWebSocket({
  showToasts: false, // We show our own toasts
  onInterfaceStatusChange: (data) => {
    // Update local interface when status changes via WebSocket
    const idx = interfaces.value.findIndex(i => i.id === data.interface_id)
    if (idx !== -1) {
      interfaces.value[idx] = {
        ...interfaces.value[idx],
        status: data.status,
        process_id: data.process_id,
        connected_clients: data.connected_client_count || 0
      }
      // Recalculate stats
      stats.value.active = interfaces.value.filter(i => i.status === 'active').length
      stats.value.connectedClients = interfaces.value.reduce((sum, i) => sum + (i.connected_clients || 0), 0)
    }
  },
  onClientConnected: (data) => {
    // Update connected client count for the interface
    const idx = interfaces.value.findIndex(i => i.id === data.interface_id)
    if (idx !== -1) {
      interfaces.value[idx].connected_clients = (interfaces.value[idx].connected_clients || 0) + 1
      stats.value.connectedClients = interfaces.value.reduce((sum, i) => sum + (i.connected_clients || 0), 0)
    }
  },
  onClientDisconnected: (data) => {
    // Update connected client count for the interface
    const idx = interfaces.value.findIndex(i => i.id === data.interface_id)
    if (idx !== -1 && interfaces.value[idx].connected_clients > 0) {
      interfaces.value[idx].connected_clients = interfaces.value[idx].connected_clients - 1
      stats.value.connectedClients = interfaces.value.reduce((sum, i) => sum + (i.connected_clients || 0), 0)
    }
  }
})

const loading = ref(true)
const interfaces = ref([])
const showAddTwinModal = ref(false)
const twinSourceInterfaces = computed(() => interfaces.value.map(i => ({ ...i, protocol: 'openvpn' })))
const selectedInterfaces = ref([])
const sortColumn = ref(null)
const sortOrder = ref(null)

// View Mode and Filters
const viewMode = ref('table')
const filters = ref({
  search: '',
  agent: 'all',
  role: 'all',
  status: 'all',
  protocol: 'all'
})

// Delete blocked modal state (when interface has clients)
const deleteBlockedModalOpen = ref(false)
const blockedInterface = ref(null)
const blockedClientCount = ref(0)
const blockedInterfacesList = ref([]) // For bulk delete

// Computed: Available agents from interfaces
const availableAgents = computed(() => {
  const agents = new Set()
  interfaces.value.forEach(iface => {
    if (iface.agent_id) agents.add(iface.agent_id)
  })
  return Array.from(agents).sort()
})

// Computed: Filtered interfaces
const filteredInterfaces = computed(() => {
  let filtered = [...interfaces.value]

  // Search filter
  if (filters.value.search) {
    const searchLower = filters.value.search.toLowerCase()
    filtered = filtered.filter(iface =>
      iface.interface_name?.toLowerCase().includes(searchLower) ||
      iface.agent_id?.toLowerCase().includes(searchLower) ||
      iface.server_network?.toLowerCase().includes(searchLower)
    )
  }

  // Agent filter
  if (filters.value.agent !== 'all') {
    filtered = filtered.filter(iface => iface.agent_id === filters.value.agent)
  }

  // Role filter
  if (filters.value.role !== 'all') {
    filtered = filtered.filter(iface => iface.interface_role === filters.value.role)
  }

  // Status filter
  if (filters.value.status !== 'all') {
    filtered = filtered.filter(iface => iface.status === filters.value.status)
  }

  // Protocol filter
  if (filters.value.protocol !== 'all') {
    filtered = filtered.filter(iface => iface.protocol === filters.value.protocol)
  }

  return filtered
})

// Computed: Sorted interfaces (applies to filtered)
const sortedInterfaces = computed(() => {
  let sorted = [...filteredInterfaces.value]

  if (sortColumn.value && sortOrder.value) {
    sorted.sort((a, b) => {
      const aVal = a[sortColumn.value]
      const bVal = b[sortColumn.value]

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

      return 0
    })
  }

  // Keep each digital-twin clone in the row directly below its source.
  return groupTwinsAdjacent(sorted, twinFor, () => 'openvpn')
})

// Twin-cluster grouping for nested display.
const { clusters: tableClusters, isCollapsed, toggleCollapsed } = useClusterGrouping(
  sortedInterfaces,
  twinFor,
  () => 'openvpn'
)

// Sort function
const sortBy = (column) => {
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
const showCreateModal = ref(false)
const showEditModal = ref(false)
const editingInterface = ref(null)
const showPushRoutesCalculator = ref(false)
const creating = ref(false)
const wizardStep = ref(1)
const agents = ref([])
const loadingAgents = ref(false)
const portConflict = ref(false)
const subnetConflict = ref(null)
const isPortValid = ref(true)
const wireguardInterfaces = ref([])
const autostartLoading = ref({})

const protocolOptions = [
  { value: 'udp', label: 'UDP', description: 'Faster, recommended for most use cases' },
  { value: 'tcp', label: 'TCP', description: 'More reliable, works through restrictive firewalls' },
  { value: 'udp6', label: 'UDP6', description: 'UDP over IPv6' },
  { value: 'tcp6', label: 'TCP6', description: 'TCP over IPv6' }
]

const formData = ref({
  agent_id: '',
  interface_name: '',
  interface_type: 'server',
  interface_role: '',
  protocol: 'udp',
  listen_port: '1194',
  subnet: '', // Gateway IP/CIDR - user MUST provide this value
  subnet_ipv6: '',
  dns: '',
  push_routes: '',
  ca_id: ''
})

const selectedProtocol = computed(() =>
  protocolOptions.find(p => p.value === formData.value.protocol) || protocolOptions[0]
)

const selectedAgent = computed(() =>
  agents.value.find(a => a.id === formData.value.agent_id) || null
)

const canSubmit = computed(() => {
  return formData.value.agent_id &&
         formData.value.interface_name &&
         formData.value.listen_port &&
         isCIDRValid(formData.value.subnet) &&
         (!formData.value.subnet_ipv6 || isCIDRv6Valid(formData.value.subnet_ipv6)) &&
         !portConflict.value &&
         !subnetConflict.value &&
         isPortValid.value
})

// CIDR Validation - STRICTER
const isCIDRValid = (cidr) => {
  if (!cidr) return false
  const cidrRegex = /^(\d{1,3}\.){3}\d{1,3}\/\d{1,2}$/
  if (!cidrRegex.test(cidr)) return false

  const [ip, prefix] = cidr.split('/')
  const prefixNum = parseInt(prefix)
  if (prefixNum < 0 || prefixNum > 32) return false

  const octets = ip.split('.').map(Number)
  return octets.every(octet => octet >= 0 && octet <= 255)
}

const isCIDRv6Valid = (cidr) => {
  if (!cidr) return true
  const cidrRegex = /^([0-9a-fA-F:]+)\/\d{1,3}$/
  return cidrRegex.test(cidr)
}

// Gateway IP/CIDR will be parsed by agent to extract:
// - Gateway IP for interface
// - Subnet mask
// - Client IP pool (all IPs except gateway)

// Port Increment/Decrement
const incrementPort = () => {
  let port = parseInt(formData.value.listen_port) || 1194
  if (port < 65535) {
    formData.value.listen_port = String(port + 1)
    validatePort()
  }
}

const decrementPort = () => {
  let port = parseInt(formData.value.listen_port) || 1194
  if (port > 1) {
    formData.value.listen_port = String(port - 1)
    validatePort()
  }
}

// Port Validation
const validatePort = () => {
  const port = parseInt(formData.value.listen_port)
  isPortValid.value = !isNaN(port) && port >= 1 && port <= 65535
  if (isPortValid.value) {
    checkPortConflict()
  }
}

// Get all used ports for a specific agent (both OpenVPN and WireGuard)
const getUsedPorts = (agentId) => {
  const usedPorts = new Set()

  // Collect OpenVPN ports
  interfaces.value.forEach(iface => {
    if (iface.agent_id === agentId && iface.listen_port) {
      usedPorts.add(iface.listen_port)
    }
  })

  // Collect WireGuard ports
  wireguardInterfaces.value.forEach(iface => {
    if (iface.agent_id === agentId && iface.listen_port) {
      usedPorts.add(iface.listen_port)
    }
  })

  return usedPorts
}

// Find next free port starting from basePort
const getNextFreePort = (basePort, agentId) => {
  const usedPorts = getUsedPorts(agentId)
  let port = basePort

  // Find next available port (max 100 attempts to avoid infinite loop)
  for (let i = 0; i < 100; i++) {
    if (!usedPorts.has(port)) {
      return port
    }
    port++
  }

  // Fallback: return basePort + interfaces count
  return basePort + interfaces.value.length
}

// Check Port Conflicts
// When editing, the interface being edited must be excluded from the check —
// otherwise keeping the current port is incorrectly flagged as a conflict
// with itself. editingInterface.value is null during create flow.
const checkPortConflict = () => {
  const port = parseInt(formData.value.listen_port)
  const editingId = editingInterface.value?.id ?? null

  // Check OpenVPN interfaces (exclude self on edit)
  const openvpnConflict = interfaces.value.some(iface =>
    iface.listen_port === port &&
    iface.agent_id === formData.value.agent_id &&
    iface.id !== editingId
  )

  // Check WireGuard interfaces (different protocol — never self-match)
  const wireguardConflict = wireguardInterfaces.value.some(iface =>
    iface.listen_port === port && iface.agent_id === formData.value.agent_id
  )

  portConflict.value = openvpnConflict || wireguardConflict
}

// Helper: Check if two CIDRs overlap
const cidrOverlaps = (cidr1, cidr2) => {
  if (!isCIDRValid(cidr1) || !isCIDRValid(cidr2)) return false

  const [ip1, prefix1] = cidr1.split('/')
  const [ip2, prefix2] = cidr2.split('/')

  const ipToInt = (ip) => {
    return ip.split('.').reduce((acc, octet) => (acc << 8) + parseInt(octet), 0) >>> 0
  }

  const int1 = ipToInt(ip1)
  const int2 = ipToInt(ip2)

  const mask1 = (~0 << (32 - parseInt(prefix1))) >>> 0
  const mask2 = (~0 << (32 - parseInt(prefix2))) >>> 0

  const network1 = (int1 & mask1) >>> 0
  const network2 = (int2 & mask2) >>> 0

  // Check if one network is subnet of another or they overlap
  const smallerMask = Math.min(parseInt(prefix1), parseInt(prefix2))
  const checkMask = (~0 << (32 - smallerMask)) >>> 0

  return ((network1 & checkMask) >>> 0) === ((network2 & checkMask) >>> 0)
}

// Check Subnet Conflicts with CORRECT overlap detection
const checkSubnetConflict = () => {
  if (!isCIDRValid(formData.value.subnet)) {
    subnetConflict.value = null
    return
  }

  const subnet = formData.value.subnet

  // Check OpenVPN interfaces for CIDR overlap
  const openvpnConflict = interfaces.value.find(iface =>
    iface.agent_id === formData.value.agent_id &&
    iface.server_network &&
    cidrOverlaps(subnet, iface.server_network)
  )

  // Check WireGuard interfaces for CIDR overlap
  const wireguardConflict = wireguardInterfaces.value.find(iface =>
    iface.agent_id === formData.value.agent_id &&
    iface.address &&
    cidrOverlaps(subnet, iface.address)
  )

  if (openvpnConflict) {
    subnetConflict.value = `OpenVPN ${openvpnConflict.interface_name}`
  } else if (wireguardConflict) {
    subnetConflict.value = `WireGuard ${wireguardConflict.interface_name}`
  } else {
    subnetConflict.value = null
  }
}

const stats = ref({
  total: 0,
  active: 0,
  connectedClients: 0,
  totalClients: 0
})

// Load Agents with DNS from database
const loadAgents = async () => {
  try {
    loadingAgents.value = true
    const response = await apiRequest('/api/v1/agents')
    // Response IS the agents array directly (not wrapped in {agents: []})
    if (response && Array.isArray(response)) {
      // Map agents with DNS servers from database
      agents.value = response.map(agent => ({
        id: agent.id,
        name: agent.id,
        status: agent.status || 'disconnected',
        dns: agent.dns_servers || '8.8.8.8, 8.8.4.4' // From agent_configurations table
      }))
    }
  } catch (error) {
    console.error('Failed to load agents:', error)
    // Fallback agent
    agents.value = [{ id: 'unknown', name: 'Loading...', status: 'unknown' }]
  } finally {
    loadingAgents.value = false
  }
}

// Load WireGuard Interfaces for conflict detection
const loadWireGuardInterfaces = async () => {
  try {
    const response = await apiRequest('/api/v1/interfaces')
    if (response && response.interfaces) {
      wireguardInterfaces.value = response.interfaces
    }
  } catch (error) {
    console.error('Failed to load WireGuard interfaces:', error)
    wireguardInterfaces.value = []
  }
}

const loadInterfaces = async () => {
  try {
    loading.value = true
    const response = await getOpenVPNInterfaces()

    if (response && response.interfaces) {
      // The list API exposes the live connected count as `connected_client_count`;
      // normalize it to `connected_clients` (the property the table + live WebSocket
      // updates use) so the initial render matches the dashboard.
      interfaces.value = (response.interfaces || []).map(i => ({
        ...i,
        connected_clients: i.connected_client_count ?? i.connected_clients ?? 0
      }))
      refreshTwinLinks()
      stats.value.total = response.total || 0

      stats.value.active = interfaces.value.filter(i => i.status === 'active').length
      stats.value.connectedClients = interfaces.value.reduce((sum, i) => sum + (i.connected_clients || 0), 0)
      stats.value.totalClients = interfaces.value.reduce((sum, i) => sum + (i.client_count || 0), 0)
    }
  } catch (error) {
    console.error('Failed to load OpenVPN interfaces:', error)
  } finally {
    loading.value = false
  }
}

const startInterface = async (iface) => {
  try {
    const response = await startOpenVPNInterface(iface.id)

    if (response && response.success) {
      await loadInterfaces()
      showToast(response.message || `Interface "${iface.interface_name}" started`, 'success')
    } else {
      showAlert({
        title: 'Failed to Start',
        message: response?.message || `Could not start interface "${iface.interface_name}"`,
        type: 'error'
      })
    }
  } catch (error) {
    console.error('Failed to start interface:', error)
    showAlert({
      title: 'Failed to Start',
      message: `Could not start interface "${iface.interface_name}":\n${error.message || 'Unknown error'}`,
      type: 'error'
    })
  }
}

const stopInterface = async (iface) => {
  try {
    const response = await stopOpenVPNInterface(iface.id)

    if (response && response.success) {
      await loadInterfaces()
      showToast(response.message || `Interface "${iface.interface_name}" stopped`, 'success')
    } else {
      showAlert({
        title: 'Failed to Stop',
        message: response?.message || `Could not stop interface "${iface.interface_name}"`,
        type: 'error'
      })
    }
  } catch (error) {
    console.error('Failed to stop interface:', error)
    showAlert({
      title: 'Failed to Stop',
      message: `Could not stop interface "${iface.interface_name}":\n${error.message || 'Unknown error'}`,
      type: 'error'
    })
  }
}

const restartInterface = async (iface) => {
  try {
    const response = await restartOpenVPNInterface(iface.id)

    if (response && response.success) {
      await loadInterfaces()
      showToast(response.message || `Interface "${iface.interface_name}" restarted`, 'success')
    } else {
      showAlert({
        title: 'Failed to Restart',
        message: response?.message || `Could not restart interface "${iface.interface_name}"`,
        type: 'error'
      })
    }
  } catch (error) {
    console.error('Failed to restart interface:', error)
    showAlert({
      title: 'Failed to Restart',
      message: `Could not restart interface "${iface.interface_name}":\n${error.message || 'Unknown error'}`,
      type: 'error'
    })
  }
}

const toggleAutostart = async (iface) => {
  const newAutostart = !iface.autostart

  // Set loading state
  autostartLoading.value[iface.id] = true

  // Optimistic UI update
  const oldAutostart = iface.autostart
  iface.autostart = newAutostart

  try {
    const response = await setOpenVPNAutostart(iface.id, newAutostart)

    if (response && response.success) {
      showToast(
        newAutostart
          ? `Autostart enabled for "${iface.interface_name}"`
          : `Autostart disabled for "${iface.interface_name}"`,
        'success'
      )
      // Reload to ensure we have the latest data
      await loadInterfaces()
    } else {
      // Revert on failure
      iface.autostart = oldAutostart
      showAlert({
        title: 'Autostart Toggle Failed',
        message: response?.message || 'Could not change autostart setting',
        type: 'error'
      })
    }
  } catch (error) {
    // Revert on error
    iface.autostart = oldAutostart
    console.error('Failed to toggle autostart:', error)
    showAlert({
      title: 'Autostart Toggle Failed',
      message: error.message || 'Unknown error',
      type: 'error'
    })
  } finally {
    autostartLoading.value[iface.id] = false
  }
}

const openEditModal = (iface) => {
  editingInterface.value = iface
  // Pre-fill form with existing data
  formData.value = {
    agent_id: iface.agent_id,
    interface_name: iface.interface_name,
    interface_type: iface.interface_type,
    interface_role: iface.interface_role || 'server',
    protocol: iface.protocol || 'udp',
    listen_port: String(iface.listen_port),
    subnet: iface.server_network || '',  // Gateway IP/CIDR format
    subnet_ipv6: iface.server_network_ipv6 || '',
    dns: iface.push_dns ? iface.push_dns.join(', ') : '',
    push_routes: iface.push_routes ? iface.push_routes.join('\n') : '',
    ca_id: iface.ca_id || null
  }
  wizardStep.value = 1
  showEditModal.value = true
}

const closeEditModal = () => {
  // Don't close if the calculator modal is open (prevents HeadlessUI focus trap issues)
  if (showPushRoutesCalculator.value) return

  showEditModal.value = false
  editingInterface.value = null
  wizardStep.value = 1
}

// Called after OpenVPNEditModal successfully PUTs the update. Refresh the
// list so the row reflects the new values, then close the modal.
const onInterfaceUpdated = async () => {
  await loadInterfaces()
  showEditModal.value = false
  editingInterface.value = null
}

// Apply calculated push routes from the calculator modal
const applyPushRoutes = (routes) => {
  formData.value.push_routes = routes
  showPushRoutesCalculator.value = false
}

const updateInterface = async () => {
  try {
    creating.value = true

    const payload = {
      interface_type: formData.value.interface_type,
      interface_role: formData.value.interface_role,
      protocol: formData.value.protocol,
      listen_port: parseInt(formData.value.listen_port),
      server_network: formData.value.subnet,
      push_dns: formData.value.dns ? formData.value.dns.split(',').map(d => d.trim()).filter(d => d) : [],
      push_routes: formData.value.push_routes ? formData.value.push_routes.split(/[\n,]/).map(r => r.trim()).filter(r => r) : [],
      ca_id: formData.value.ca_id || null
    }

    await updateOpenVPNInterface(editingInterface.value.id, payload)
    await loadInterfaces()
    closeEditModal()
    showToast('Interface updated successfully', 'success')
  } catch (error) {
    console.error('Failed to update interface:', error)
    showAlert({
      title: 'Update Failed',
      message: `Could not update interface:\n${error.message || 'Unknown error'}`,
      type: 'error'
    })
  } finally {
    creating.value = false
  }
}

const confirmDeleteInterface = async (iface) => {
  // Check if interface has clients - block deletion if so
  if (iface.client_count > 0) {
    blockedInterface.value = iface
    blockedClientCount.value = iface.client_count
    blockedInterfacesList.value = []
    deleteBlockedModalOpen.value = true
    return
  }

  const confirmed = await showConfirm({
    title: 'Delete Interface?',
    message: `Are you sure you want to delete the interface "${iface.interface_name}"?\n\nThis action cannot be undone.`,
    confirmText: 'Delete',
    cancelText: 'Cancel',
    danger: true
  })

  if (!confirmed) return

  try {
    await deleteOpenVPNInterface(iface.id)
    await loadInterfaces()
    showToast(`Interface "${iface.interface_name}" deleted`, 'success')
  } catch (error) {
    console.error('Failed to delete interface:', error)
    showAlert({
      title: 'Delete Failed',
      message: `Could not delete interface "${iface.interface_name}":\n${error.message || 'Unknown error'}`,
      type: 'error'
    })
  }
}

const closeDeleteBlockedModal = () => {
  deleteBlockedModalOpen.value = false
  blockedInterface.value = null
  blockedClientCount.value = 0
  blockedInterfacesList.value = []
}

// Selection Management
const toggleSelection = (iface) => {
  const index = selectedInterfaces.value.findIndex(i => i.id === iface.id)
  if (index === -1) {
    selectedInterfaces.value.push(iface)
  } else {
    selectedInterfaces.value.splice(index, 1)
  }
}

const selectAll = () => {
  selectedInterfaces.value = [...interfaces.value]
}

const clearSelection = () => {
  selectedInterfaces.value = []
}

const isSelected = (iface) => {
  return selectedInterfaces.value.some(i => i.id === iface.id)
}

// Bulk Delete
const confirmBulkDelete = async () => {
  const count = selectedInterfaces.value.length

  // Check if any selected interface has clients
  const interfacesWithClients = selectedInterfaces.value.filter(i => i.client_count > 0)
  if (interfacesWithClients.length > 0) {
    blockedInterface.value = null
    blockedClientCount.value = 0
    blockedInterfacesList.value = interfacesWithClients
    deleteBlockedModalOpen.value = true
    return
  }

  const confirmed = await showConfirm({
    title: `Delete ${count} Interface${count > 1 ? 's' : ''}?`,
    message: `Are you sure you want to delete ${count} selected interface${count > 1 ? 's' : ''}?\n\nThis action cannot be undone.`,
    confirmText: 'Delete All',
    cancelText: 'Cancel',
    danger: true
  })

  if (!confirmed) return

  const interfaceNames = selectedInterfaces.value.map(i => i.interface_name).join(', ')

  try {
    // Delete all selected interfaces in parallel
    await Promise.all(
      selectedInterfaces.value.map(iface => deleteOpenVPNInterface(iface.id))
    )

    clearSelection()
    await loadInterfaces()
    showToast(`${count} interface${count > 1 ? 's' : ''} deleted: ${interfaceNames}`, 'success')
  } catch (error) {
    console.error('Failed to delete interfaces:', error)
    showAlert({
      title: 'Delete Failed',
      message: `Some interfaces could not be deleted:\n${error.message || 'Unknown error'}`,
      type: 'error'
    })
    // Reload to refresh state
    await loadInterfaces()
  }
}

const getStatusClass = (status) => {
  const statusInfo = formatStatus(status)
  return `${statusInfo.bgColor} ${statusInfo.textColor} ring-1 ring-inset ${statusInfo.ringColor}`
}

// Role display helper functions (matching WireGuard UI)
const getRoleIcon = (iface) => {
  const role = iface.interface_role || iface.interface_type || 'server'
  switch (role.toLowerCase()) {
    case 'server':
      return ServerIcon
    case 'routing':
      return MapIcon
    case 'overlay':
      return ShareIcon
    case 'overlay_providers':
      return GlobeAltIcon
    case 'overlay_clients':
      return GlobeAltIcon
    default:
      return ServerIcon
  }
}

const getRoleIconColor = (iface) => {
  const role = iface.interface_role || iface.interface_type || 'server'
  switch (role.toLowerCase()) {
    case 'server':
      return 'text-primary-600 dark:text-primary-400'
    case 'routing':
      return 'text-primary-600 dark:text-primary-400'
    case 'overlay':
      return 'text-primary-600 dark:text-primary-400'
    case 'overlay_providers':
      return 'text-primary-600 dark:text-primary-400'
    case 'overlay_clients':
      return 'text-primary-600 dark:text-primary-400'
    default:
      return 'text-text-secondary'
  }
}

const getRoleBadgeClass = (iface) => {
  const role = iface.interface_role || iface.interface_type || 'server'
  switch (role.toLowerCase()) {
    case 'server':
      return 'bg-info-50 text-info-700 ring-info-600/20 dark:bg-info-900/20 dark:text-info-400 dark:ring-info-400/30'
    case 'routing':
      return 'bg-secondary-50 text-secondary-700 ring-secondary-600/20 dark:bg-secondary-900/20 dark:text-secondary-400 dark:ring-secondary-400/30'
    case 'overlay':
      return 'bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-900/20 dark:text-success-400 dark:ring-success-400/30'
    case 'overlay_providers':
      return 'bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-900/20 dark:text-warning-400 dark:ring-warning-400/30'
    case 'overlay_clients':
      return 'bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-900/20 dark:text-success-400 dark:ring-success-400/30'
    default:
      return 'bg-surface-secondary text-text-secondary ring-border'
  }
}

const getRoleDisplay = (iface) => {
  const role = iface.interface_role || iface.interface_type || 'server'
  if (role.toLowerCase() === 'overlay_providers') {
    return 'Overlay\nProviders'
  }
  if (role.toLowerCase() === 'overlay_clients') {
    return 'Overlay\nClients'
  }
  return role.charAt(0).toUpperCase() + role.slice(1)
}

const getModeBadgeClass = (iface) => {
  const mode = iface.interface_mode || iface.interface_type || 'server'
  switch (mode.toLowerCase()) {
    case 'server':
      return 'bg-secondary-50 text-secondary-700 ring-secondary-600/20 dark:bg-secondary-900/20 dark:text-secondary-400 dark:ring-secondary-400/30'
    case 'client':
      return 'bg-secondary-50 text-secondary-700 ring-secondary-600/20 dark:bg-secondary-900/20 dark:text-secondary-400 dark:ring-secondary-400/30'
    case 'hybrid':
      return 'bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-900/20 dark:text-warning-400 dark:ring-warning-400/30'
    default:
      return 'bg-surface-secondary text-text-secondary ring-border'
  }
}

const getModeDisplay = (iface) => {
  const mode = iface.interface_mode || iface.interface_type || 'server'
  return mode.charAt(0).toUpperCase() + mode.slice(1)
}

// Shorten an IPv6 address/CIDR for table display: a /64 gateway address such as
// "fd57:42:42::ffff:ffff:ffff:ffff/64" is collapsed to its network prefix
// "fd57:42:42::/64". The full value is preserved and surfaced via a hover title.
// Non-/64 or unparseable inputs are returned unchanged.
const shortenIPv6 = (cidr) => {
  if (!cidr || !cidr.includes(':')) return cidr || ''
  const [addr, prefix] = cidr.split('/')
  if (prefix !== '64') return cidr
  let groups
  if (addr.includes('::')) {
    const [head, tail] = addr.split('::')
    const headGroups = head ? head.split(':') : []
    const tailGroups = tail ? tail.split(':') : []
    const missing = 8 - headGroups.length - tailGroups.length
    if (missing < 0) return cidr
    groups = [...headGroups, ...Array(missing).fill('0'), ...tailGroups]
  } else {
    groups = addr.split(':')
  }
  if (groups.length < 4) return cidr
  const net = groups.slice(0, 4).map(g => g.replace(/^0+/, '') || '0')
  while (net.length > 1 && net[net.length - 1] === '0') net.pop()
  return net.join(':') + '::/64'
}

const selectRole = (role) => {
  formData.value.interface_role = role
  const agentId = formData.value.agent_id

  if (role === 'server') {
    formData.value.interface_type = 'server'
    // Auto-assign next free port starting from 1194
    formData.value.listen_port = String(getNextFreePort(1194, agentId))
    formData.value.subnet = '10.8.0.254/24'  // Gateway IP/CIDR
  } else if (role === 'routing') {
    formData.value.interface_type = 'p2p'
    // Auto-assign next free port starting from 1195
    formData.value.listen_port = String(getNextFreePort(1195, agentId))
    formData.value.subnet = '10.9.0.1/30'  // Gateway IP/CIDR
  } else if (role === 'overlay') {
    formData.value.interface_type = 'server'
    // Auto-assign next free port starting from 1196
    formData.value.listen_port = String(getNextFreePort(1196, agentId))
    formData.value.subnet = '10.10.0.254/16'  // Gateway IP/CIDR
  } else if (role === 'overlay_clients') {
    formData.value.interface_type = 'server'
    // Overlay clients use port range starting from 1210
    formData.value.listen_port = String(getNextFreePort(1210, agentId))
    formData.value.subnet = '10.210.0.254/24'  // Gateway IP/CIDR
  }

  // Re-check for conflicts after port assignment
  checkPortConflict()
}

const selectAgent = (agent) => {
  formData.value.agent_id = agent.id
  // Pre-populate DNS from agent endpoint config
  if (agent.dns && !formData.value.dns) {
    formData.value.dns = agent.dns
  }

  // Re-assign port if current port conflicts with new agent's ports
  const currentPort = parseInt(formData.value.listen_port)
  const usedPorts = getUsedPorts(agent.id)
  if (usedPorts.has(currentPort)) {
    // Find next free port based on role
    const role = formData.value.interface_role
    let basePort = 1194
    if (role === 'routing') basePort = 1195
    else if (role === 'overlay') basePort = 1196
    else if (role === 'overlay_clients') basePort = 1210
    formData.value.listen_port = String(getNextFreePort(basePort, agent.id))
  }

  // Re-check conflicts when agent changes
  checkPortConflict()
  checkSubnetConflict()
}

const openSetupWizard = async () => {
  await loadAgents()
  await loadWireGuardInterfaces()
  showCreateModal.value = true
  wizardStep.value = 1  // Start with role selection
}

const openExpertMode = async () => {
  await loadAgents()
  await loadWireGuardInterfaces()
  // Pre-select a default role for expert mode
  formData.value.interface_role = 'server'
  selectRole('server')
  showCreateModal.value = true
  wizardStep.value = 2  // Skip role selection, go directly to configuration
}

const openCreateModal = async () => {
  // Legacy function - redirect to wizard
  await openSetupWizard()
}

const closeCreateModal = () => {
  showCreateModal.value = false
  wizardStep.value = 1
  portConflict.value = false
  subnetConflict.value = null
  isPortValid.value = true
  formData.value = {
    agent_id: '',
    interface_name: '',
    interface_type: 'server',
    interface_role: '',
    protocol: 'udp',
    listen_port: '1194',
    subnet: '',  // Gateway IP/CIDR - user MUST provide this value
    subnet_ipv6: '',
    dns: '',
    ca_id: ''
  }
}

const submitCreate = async () => {
  if (!canSubmit.value) {
    showAlert({
      title: 'Validation Error',
      message: 'Please fix all validation errors before proceeding.',
      type: 'error'
    })
    return
  }

  try {
    creating.value = true

    const payload = {
      agent_id: formData.value.agent_id,
      interface_name: formData.value.interface_name,
      interface_type: formData.value.interface_type,
      interface_role: formData.value.interface_role,
      protocol: formData.value.protocol,
      listen_port: parseInt(formData.value.listen_port),
      server_network: formData.value.subnet,  // Backend expects 'server_network'
      push_dns: formData.value.dns ? formData.value.dns.split(',').map(d => d.trim()) : [],
      ca_id: formData.value.ca_id || null
    }

    await createOpenVPNInterface(payload)

    await loadInterfaces()
    closeCreateModal()
  } catch (error) {
    console.error('Failed to create OpenVPN interface:', error)
    showToast('Failed to create: ' + (error.message || 'Unknown error'), 'error')
  } finally {
    creating.value = false
  }
}

// Watch for port changes
watch(() => formData.value.listen_port, () => {
  validatePort()
})

// Watch for subnet changes
watch(() => formData.value.subnet, () => {
  checkSubnetConflict()
})

// Watch for agent changes
watch(() => formData.value.agent_id, () => {
  checkPortConflict()
  checkSubnetConflict()
})

onMounted(() => {
  loadInterfaces()
})
</script>

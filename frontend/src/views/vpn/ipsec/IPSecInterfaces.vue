<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <StrongSwanIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  IPSec/IKEv2 Interfaces
                </h1>
                <p class="text-sm text-text-secondary">
                  Manage IPSec VPN interfaces with strongSwan
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <div class="flex items-center space-x-2 text-sm text-text-secondary">
              <div class="w-2 h-2 bg-success-500 rounded-full animate-pulse"></div>
              <span>Live</span>
            </div>
            <Menu as="div" class="relative inline-block text-left">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600">
                <PlusIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
                Create Interface
                <ChevronDownIcon class="-mr-1 h-4 w-4" aria-hidden="true" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md card shadow-lg ring-1 ring-black/5 dark:ring-white/10 focus:outline-none">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <router-link
                        to="/vpn/ipsec/interfaces/add"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-4 py-2 text-sm text-text']"
                      >
                        <ShieldCheckIcon class="mr-3 h-5 w-5 text-text-secondary" />
                        <div class="flex flex-col items-start">
                          <span class="font-medium">Road Warrior</span>
                          <span class="text-xs text-text-secondary">Remote access VPN</span>
                        </div>
                      </router-link>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <router-link
                        to="/vpn/ipsec/interfaces/add?type=site_to_site"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-4 py-2 text-sm text-text']"
                      >
                        <ArrowsRightLeftIcon class="mr-3 h-5 w-5 text-text-secondary" />
                        <div class="flex flex-col items-start">
                          <span class="font-medium">Site-to-Site</span>
                          <span class="text-xs text-text-secondary">Network interconnection</span>
                        </div>
                      </router-link>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <router-link
                        to="/vpn/ipsec/interfaces/add?type=overlay_exit"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-4 py-2 text-sm text-text']"
                      >
                        <GlobeAltIcon class="mr-3 h-5 w-5 text-text-secondary" />
                        <div class="flex flex-col items-start">
                          <span class="font-medium">Overlay Exit</span>
                          <span class="text-xs text-text-secondary">Exit node configuration</span>
                        </div>
                      </router-link>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        type="button"
                        @click="showAddTwinModal = true"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-4 py-2 text-sm text-text']"
                      >
                        <ArrowsRightLeftIcon class="mr-3 h-5 w-5 text-text-secondary" />
                        <div class="flex flex-col items-start">
                          <span class="font-medium">Digital Twin</span>
                          <span class="text-xs text-text-secondary">Clone an interface to another agent</span>
                        </div>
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
      <!-- Stats Cards - 4 cards matching WireGuard pattern -->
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
                  <StrongSwanIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">All configured interfaces</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Active Interfaces -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active Interfaces</p>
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

        <!-- Total Connections -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Connections</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.totalConnections }}</p>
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
              <ChevronDownIcon class="-mr-1 size-5 text-text-secondary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-border rounded-md bg-surface border border-border">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.agent = 'all'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ServerIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      All Agents
                    </button>
                  </MenuItem>
                  <MenuItem v-for="agent in availableAgents" :key="agent" v-slot="{ active }">
                    <button @click="filters.agent = agent" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ServerIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      {{ agent }}
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>

          <!-- Type Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
              {{ getTypeLabel(filters.type) }}
              <ChevronDownIcon class="-mr-1 size-5 text-text-secondary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-border rounded-md bg-surface border border-border">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.type = 'all'" :class="[active ? 'bg-surface-tertiary' : '', 'text-text flex items-center px-4 py-2 text-sm w-full text-left']">
                      All Types
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.type = 'roadwarrior'" :class="[active ? 'bg-surface-tertiary' : '', 'text-text flex items-center px-4 py-2 text-sm w-full text-left']">
                      Road Warrior
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.type = 'site_to_site'" :class="[active ? 'bg-surface-tertiary' : '', 'text-text flex items-center px-4 py-2 text-sm w-full text-left']">
                      Site-to-Site
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.type = 'overlay_exit'" :class="[active ? 'bg-surface-tertiary' : '', 'text-text flex items-center px-4 py-2 text-sm w-full text-left']">
                      Overlay Exit
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>

          <!-- Status Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
              {{ getStatusLabel(filters.status) }}
              <ChevronDownIcon class="-mr-1 size-5 text-text-secondary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-border rounded-md bg-surface border border-border">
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
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'establishing'" :class="[active ? 'bg-surface-tertiary' : '', 'text-text flex items-center px-4 py-2 text-sm w-full text-left']">
                      Establishing
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'error'" :class="[active ? 'bg-surface-tertiary' : '', 'text-text flex items-center px-4 py-2 text-sm w-full text-left']">
                      Error
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>
        </div>

        <!-- Refresh Button -->
        <button
          @click="fetchInterfaces"
          :disabled="loading"
          class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary disabled:opacity-50"
        >
          <ArrowPathIcon class="h-5 w-5" :class="{ 'animate-spin': loading }" />
          Refresh
        </button>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
            <p class="mt-2 text-sm text-text-secondary">Loading interfaces...</p>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else-if="filteredInterfaces.length === 0" class="pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <StrongSwanIcon class="mx-auto h-12 w-12 text-text-secondary" />
            <h3 class="mt-2 text-sm font-medium text-text">No interfaces</h3>
            <p class="mt-1 text-sm text-text-secondary">Get started by creating a new IPSec interface.</p>
            <div class="mt-6">
              <router-link
                to="/vpn/ipsec/interfaces/add"
                class="inline-flex items-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
              >
                <PlusIcon class="-ml-0.5 mr-1.5 h-5 w-5" />
                Create Interface
              </router-link>
            </div>
          </div>
        </div>
      </div>

      <!-- Table View -->
      <div v-else-if="viewMode === 'table'" class="pb-12">
        <div class="bg-surface rounded-xl shadow-sm border border-border">
          <div class="p-6 border-b border-border">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-lg font-semibold text-text">Interfaces</h3>
                <p class="mt-1 text-sm text-text-secondary">{{ filteredInterfaces.length }} interface(s) total</p>
              </div>
            </div>
          </div>
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-border">
              <thead class="bg-surface-secondary">
                <tr>
                  <!-- Twin connector gutter -->
                  <th scope="col" class="w-6 py-3 pl-1 pr-0" aria-label="Twin cluster"></th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('interface_name')" class="group inline-flex">
                      Name
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                        <ChevronDownIcon v-if="sortColumn === 'interface_name' && sortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortColumn === 'interface_name' && sortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('agent_id')" class="group inline-flex">
                      Agent
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                        <ChevronDownIcon v-if="sortColumn === 'agent_id' && sortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortColumn === 'agent_id' && sortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Role</th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Port</th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('child_sa_count')" class="group inline-flex">
                      Connections
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                        <ChevronDownIcon v-if="sortColumn === 'child_sa_count' && sortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortColumn === 'child_sa_count' && sortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('status')" class="group inline-flex">
                      Status
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                        <ChevronDownIcon v-if="sortColumn === 'status' && sortOrder === 'desc'" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortColumn === 'status' && sortOrder === 'asc'" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-center text-xs font-medium text-text-secondary uppercase tracking-wider">
                    Autostart
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">IKE Ver</th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Address</th>
                  <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">
                    Actions
                  </th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <template v-for="cluster in tableClusters" :key="cluster.key">
                <!-- MASTER ROW -->
                <tr class="hover:bg-surface-hover">
                  <!-- Connector gutter -->
                  <td class="w-6 py-4 pl-1 pr-0 whitespace-nowrap align-middle text-center">
                    <button v-if="cluster.twins.length > 0" type="button" @click="toggleCollapsed(cluster.key)" :title="isCollapsed(cluster.key) ? 'Expand twins' : 'Collapse twins'" class="inline-flex items-center justify-center w-5 h-5 rounded hover:bg-surface-tertiary transition-colors" :aria-expanded="!isCollapsed(cluster.key)">
                      <ChevronDownIcon v-if="!isCollapsed(cluster.key)" class="h-3 w-3 text-text-tertiary" aria-hidden="true" />
                      <ChevronRightIcon v-else class="h-3 w-3 text-text-tertiary" aria-hidden="true" />
                    </button>
                    <span v-else class="inline-block w-5 h-5" aria-hidden="true" />
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                    <div class="flex flex-col items-start gap-1">
                      <div class="flex items-center gap-2">
                        <StrongSwanIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
                        <span class="text-sm font-medium text-text">{{ cluster.master.interface_name }}</span>
                      </div>
                      <TwinChipMenu v-if="twinFor('ipsec', cluster.master.id)" :link="twinFor('ipsec', cluster.master.id)"
                        @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                    </div>
                  </td>
                  <td class="whitespace-nowrap py-4 pl-4 pr-3 text-sm font-medium text-text sm:pl-3">
                    {{ cluster.master.agent_id }}
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                    <span :class="getTypeBadgeClass(cluster.master.interface_type)" class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset">
                      {{ getTypeDisplayName(cluster.master.interface_type) }}
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text">{{ cluster.master.listen_port || '500/4500' }}</td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                    <span class="inline-flex items-center gap-x-1.5">
                      <span class="font-medium text-text">{{ cluster.master.connected_clients || 0 }}</span>
                      <span class="text-text-secondary">/</span>
                      <span>{{ cluster.master.child_sa_count || 0 }}</span>
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <span :class="['inline-flex items-center gap-x-1.5 rounded-md px-2 py-1 text-xs font-medium', cluster.master.status === 'active' ? 'bg-success-50 text-success-700 dark:bg-success-900/20 dark:text-success-400' : cluster.master.status === 'establishing' ? 'bg-warning-50 text-warning-700 dark:bg-warning-900/20 dark:text-warning-400' : cluster.master.status === 'error' ? 'bg-danger-50 text-danger-700 dark:bg-danger-900/20 dark:text-danger-400' : 'bg-surface-secondary text-text-secondary']">
                      <span :class="['h-1.5 w-1.5 rounded-full', cluster.master.status === 'active' ? 'bg-success-500' : cluster.master.status === 'establishing' ? 'bg-warning-500 animate-pulse' : cluster.master.status === 'error' ? 'bg-danger-500' : 'bg-text-secondary']"></span>
                      {{ getStatusDisplayName(cluster.master.status) }}
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-center">
                    <SwitchGroup>
                      <div class="flex items-center justify-center">
                        <Switch :model-value="cluster.master.autostart" @update:model-value="toggleAutostart(cluster.master)" :disabled="autostartLoading[cluster.master.id]" :class="[cluster.master.autostart ? 'bg-primary-600' : 'bg-surface-tertiary', autostartLoading[cluster.master.id] ? 'opacity-50 cursor-wait' : 'cursor-pointer', 'relative inline-flex h-6 w-11 flex-shrink-0 rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2 dark:focus:ring-offset-surface']">
                          <span class="sr-only">Autostart {{ cluster.master.autostart ? 'enabled' : 'disabled' }}</span>
                          <span :class="[cluster.master.autostart ? 'translate-x-5' : 'translate-x-0', 'pointer-events-none relative inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                        </Switch>
                      </div>
                    </SwitchGroup>
                  </td>
                  <!-- IKE Ver (IPSec-specific) -->
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                    <span class="inline-flex items-center rounded-md bg-surface-tertiary dark:bg-surface-tertiary px-2 py-1 text-xs font-medium text-text-secondary dark:text-text-tertiary">
                      IKEv{{ cluster.master.ike_version || 2 }}
                    </span>
                  </td>
                  <!-- Address (IPSec-specific) -->
                  <td class="px-3 py-4 text-sm text-text">
                    <div class="flex flex-col gap-0.5">
                      <span>{{ formatRemoteAddrs(cluster.master.local_addrs) }}</span>
                      <span v-if="cluster.master.remote_addrs" class="text-xs text-text-secondary">{{ formatRemoteAddrs(cluster.master.remote_addrs) }}</span>
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <div class="flex items-center gap-0.5">
                      <AppTooltip text="Start Interface">
                        <button type="button" @click="startInterface(cluster.master)" :disabled="cluster.master.status === 'active'" :class="['p-1 rounded-md transition-colors', cluster.master.status === 'active' ? 'text-text-muted cursor-not-allowed' : 'text-success-600 hover:bg-success-50 dark:text-success-400 dark:hover:bg-success-900/20']"><PlayIcon class="h-5 w-5" /></button>
                      </AppTooltip>
                      <AppTooltip text="Stop Interface">
                        <button type="button" @click="stopInterface(cluster.master)" :disabled="cluster.master.status === 'inactive'" :class="['p-1 rounded-md transition-colors', cluster.master.status === 'inactive' ? 'text-text-muted cursor-not-allowed' : 'text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20']"><StopIcon class="h-5 w-5" /></button>
                      </AppTooltip>
                      <AppTooltip text="Restart Interface">
                        <button type="button" @click="restartInterface(cluster.master)" class="p-1 rounded-md text-info-600 hover:bg-info-50 dark:text-info-400 dark:hover:bg-info-900/20 transition-colors"><ArrowPathIcon class="h-5 w-5" /></button>
                      </AppTooltip>
                      <AppTooltip text="Edit Interface">
                        <button type="button" @click="openEditModal(cluster.master)" class="p-1 rounded-md text-primary-600 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20 transition-colors"><PencilSquareIcon class="h-5 w-5" /></button>
                      </AppTooltip>
                      <AppTooltip text="Delete Interface">
                        <button type="button" @click="confirmDelete(cluster.master)" class="p-1 rounded-md text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20 transition-colors"><TrashIcon class="h-5 w-5" /></button>
                      </AppTooltip>
                    </div>
                  </td>
                </tr>

                <!-- TWIN ROWS -->
                <template v-if="cluster.twins.length > 0 && !isCollapsed(cluster.key)">
                  <tr v-for="(twin, twinIdx) in cluster.twins" :key="`ipsec-twin-${twin.id}`" class="hover:bg-surface-hover bg-surface-secondary/40">
                    <td class="w-6 py-4 pl-1 pr-0 whitespace-nowrap text-border-secondary align-top">
                      <TwinClusterConnector :variant="twinIdx === cluster.twins.length - 1 ? 'elbow-last' : 'elbow-mid'" class="text-border-secondary" />
                    </td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                      <div class="flex flex-col items-start gap-1">
                        <div class="flex items-center gap-1.5">
                          <StrongSwanIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
                          <span class="text-sm font-medium text-text">{{ twin.interface_name }}</span>
                        </div>
                        <TwinChipMenu v-if="twinFor('ipsec', twin.id)" :link="twinFor('ipsec', twin.id)"
                          @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                      </div>
                    </td>
                    <td class="whitespace-nowrap py-4 pl-4 pr-3 text-sm font-medium text-text sm:pl-3">
                      {{ twin.agent_id }}
                    </td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                      <span :class="getTypeBadgeClass(twin.interface_type)" class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset">{{ getTypeDisplayName(twin.interface_type) }}</span>
                    </td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm text-text">{{ twin.listen_port || '500/4500' }}</td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                      <span class="inline-flex items-center gap-x-1.5">
                        <span class="font-medium">{{ twin.connected_clients || 0 }}</span>
                        <span class="text-text-secondary">/</span>
                        <span>{{ twin.child_sa_count || 0 }}</span>
                      </span>
                    </td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm">
                      <span :class="['inline-flex items-center gap-x-1.5 rounded-md px-2 py-1 text-xs font-medium', twin.status === 'active' ? 'bg-success-50 text-success-700 dark:bg-success-900/20 dark:text-success-400' : twin.status === 'establishing' ? 'bg-warning-50 text-warning-700 dark:bg-warning-900/20 dark:text-warning-400' : 'bg-surface-secondary text-text-secondary']">
                        <span :class="['h-1.5 w-1.5 rounded-full', twin.status === 'active' ? 'bg-success-500' : twin.status === 'establishing' ? 'bg-warning-500 animate-pulse' : 'bg-text-secondary']"></span>
                        {{ getStatusDisplayName(twin.status) }}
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
                    <!-- IKE Ver (IPSec-specific) -->
                    <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                      <span class="inline-flex items-center rounded-md bg-surface-tertiary px-2 py-1 text-xs font-medium text-text-secondary">IKEv{{ twin.ike_version || 2 }}</span>
                    </td>
                    <!-- Address (IPSec-specific) -->
                    <td class="px-3 py-4 text-sm text-text">
                      <div class="flex flex-col gap-0.5">
                        <span>{{ formatRemoteAddrs(twin.local_addrs) }}</span>
                        <span v-if="twin.remote_addrs" class="text-xs text-text-secondary">{{ formatRemoteAddrs(twin.remote_addrs) }}</span>
                      </div>
                    </td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm">
                      <div class="flex items-center gap-0.5">
                        <AppTooltip text="Start"><button type="button" @click="startInterface(twin)" :disabled="twin.status === 'active'" :class="['p-1 rounded-md transition-colors', twin.status === 'active' ? 'text-text-muted cursor-not-allowed' : 'text-success-600 hover:bg-success-50 dark:text-success-400 dark:hover:bg-success-900/20']"><PlayIcon class="h-5 w-5" /></button></AppTooltip>
                        <AppTooltip text="Stop"><button type="button" @click="stopInterface(twin)" :disabled="twin.status === 'inactive'" :class="['p-1 rounded-md transition-colors', twin.status === 'inactive' ? 'text-text-muted cursor-not-allowed' : 'text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20']"><StopIcon class="h-5 w-5" /></button></AppTooltip>
                        <AppTooltip text="Edit"><button type="button" @click="openEditModal(twin)" class="p-1 rounded-md text-primary-600 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20 transition-colors"><PencilSquareIcon class="h-5 w-5" /></button></AppTooltip>
                        <AppTooltip text="Delete"><button type="button" @click="confirmDelete(twin)" class="p-1 rounded-md text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20 transition-colors"><TrashIcon class="h-5 w-5" /></button></AppTooltip>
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
                  {{ filteredInterfaces.length }} item(s)
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Card View -->
      <div v-else class="pb-12">
        <!-- Cluster-aware card layout: master card + indented twin cards -->
        <template v-for="cluster in tableClusters" :key="`ipsec-cg-${cluster.key}`">
          <!-- Master card (or standalone) -->
          <ul role="list" class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 mb-0">
            <li class="col-span-1 flex flex-col divide-y divide-border/20 card text-center hover:shadow-md transition-all">
              <div class="flex flex-1 flex-col p-6">
                <div class="mx-auto h-16 w-16 flex-shrink-0 rounded-full bg-primary-600 flex items-center justify-center ring-2 ring-border/10">
                  <StrongSwanIcon class="h-8 w-8 text-white" />
                </div>
                <h3 class="mt-4 text-sm font-medium text-text flex items-center justify-center gap-1.5">
                  {{ cluster.master.interface_name }}
                </h3>
                <div v-if="twinFor('ipsec', cluster.master.id)" class="mt-1 flex min-w-0 justify-center">
                  <TwinChipMenu :link="twinFor('ipsec', cluster.master.id)" @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                </div>
                <span class="mt-1 inline-flex items-center rounded-md bg-surface-secondary px-2 py-1 text-xs font-medium text-text-secondary ring-1 ring-inset ring-border mx-auto">
                  {{ cluster.master.agent_id }}
                </span>
                <div class="mt-4 flex items-center justify-center gap-3 text-sm">
                  <span :class="getTypeBadgeClass(cluster.master.interface_type)" class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset">{{ getTypeDisplayName(cluster.master.interface_type) }}</span>
                  <span class="inline-flex items-center rounded-md bg-surface-tertiary px-2 py-1 text-xs font-medium text-text-secondary dark:text-text-tertiary">IKEv{{ cluster.master.ike_version || 2 }}</span>
                  <span class="text-text-secondary">{{ cluster.master.connected_clients || 0 }}/{{ cluster.master.child_sa_count || 0 }} clients</span>
                </div>
                <div class="mt-4 flex items-center justify-center gap-3">
                  <span :class="['inline-flex items-center gap-x-1.5 rounded-md px-2 py-1 text-xs font-medium', cluster.master.status === 'active' ? 'bg-success-50 text-success-700 dark:bg-success-900/20 dark:text-success-400' : cluster.master.status === 'establishing' ? 'bg-warning-50 text-warning-700 dark:bg-warning-900/20 dark:text-warning-400' : 'bg-surface-secondary text-text-secondary']">
                    <span :class="['h-1.5 w-1.5 rounded-full', cluster.master.status === 'active' ? 'bg-success-500' : cluster.master.status === 'establishing' ? 'bg-warning-500 animate-pulse' : 'bg-text-secondary']"></span>
                    {{ getStatusDisplayName(cluster.master.status) }}
                  </span>
                  <SwitchGroup>
                    <div class="flex items-center">
                      <Switch :model-value="cluster.master.autostart" @update:model-value="toggleAutostart(cluster.master)" :disabled="autostartLoading[cluster.master.id]" :class="[cluster.master.autostart ? 'bg-primary-600' : 'bg-surface-tertiary', 'relative inline-flex h-5 w-9 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2']">
                        <span :class="[cluster.master.autostart ? 'translate-x-4' : 'translate-x-0', 'pointer-events-none inline-block h-4 w-4 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                      </Switch>
                      <SwitchLabel class="ml-1.5 text-xs text-text-secondary">Auto</SwitchLabel>
                    </div>
                  </SwitchGroup>
                </div>
              </div>
              <div>
                <div class="-mt-px flex divide-x divide-border/20">
                  <div class="flex w-0 flex-1">
                    <button v-if="cluster.master.status !== 'active'" @click="startInterface(cluster.master)" class="relative -mr-px inline-flex w-0 flex-1 items-center justify-center gap-x-1 rounded-bl-lg border border-transparent py-3 text-sm font-semibold text-success-600 dark:text-success-400 hover:bg-success-50 dark:hover:bg-success-900/20"><PlayIcon class="h-4 w-4" />Start</button>
                    <button v-else @click="stopInterface(cluster.master)" class="relative -mr-px inline-flex w-0 flex-1 items-center justify-center gap-x-1 rounded-bl-lg border border-transparent py-3 text-sm font-semibold text-error-600 dark:text-error-400 hover:bg-error-50 dark:hover:bg-error-900/20"><StopIcon class="h-4 w-4" />Stop</button>
                  </div>
                  <div class="-ml-px flex w-0 flex-1"><button @click="openEditModal(cluster.master)" class="relative inline-flex w-0 flex-1 items-center justify-center gap-x-1 border border-transparent py-3 text-sm font-semibold text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20"><PencilSquareIcon class="h-4 w-4" />Edit</button></div>
                  <div class="-ml-px flex w-0 flex-1"><button @click="confirmDelete(cluster.master)" class="relative inline-flex w-0 flex-1 items-center justify-center gap-x-1 rounded-br-lg border border-transparent py-3 text-sm font-semibold text-error-600 dark:text-error-400 hover:bg-error-50 dark:hover:bg-error-900/20"><TrashIcon class="h-4 w-4" />Delete</button></div>
                </div>
              </div>
            </li>
          </ul>

          <!-- Twin cards — indented with left border + elbow connector -->
          <template v-if="cluster.twins.length > 0 && !isCollapsed(cluster.key)">
            <div
              v-for="(twin, twinIdx) in cluster.twins"
              :key="`ipsec-card-twin-${twin.id}`"
              class="relative pl-6 sm:pl-8 border-l-2 border-border-secondary mt-3"
            >
              <div class="absolute -left-px top-0 text-border-secondary">
                <TwinClusterConnector :variant="twinIdx === cluster.twins.length - 1 ? 'elbow-last' : 'elbow-mid'" class="text-border-secondary" />
              </div>
              <ul role="list" class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
                <li class="col-span-1 flex flex-col divide-y divide-border/20 card text-center hover:shadow-md transition-all">
                  <div class="flex flex-1 flex-col p-6">
                    <div class="mx-auto h-16 w-16 flex-shrink-0 rounded-full bg-primary-600/70 flex items-center justify-center ring-2 ring-border/10">
                      <StrongSwanIcon class="h-8 w-8 text-white" />
                    </div>
                    <h3 class="mt-4 text-sm font-medium text-text flex items-center justify-center gap-1.5">
                      {{ twin.interface_name }}
                    </h3>
                    <div v-if="twinFor('ipsec', twin.id)" class="mt-1 flex min-w-0 justify-center">
                      <TwinChipMenu :link="twinFor('ipsec', twin.id)" @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                    </div>
                    <span class="mt-1 inline-flex items-center rounded-md bg-surface-secondary px-2 py-1 text-xs font-medium text-text-secondary ring-1 ring-inset ring-border mx-auto" :title="twin.agent_id">
                      {{ twin.agent_id }}
                    </span>
                    <div class="mt-4 flex items-center justify-center gap-3 text-sm">
                      <span :class="getTypeBadgeClass(twin.interface_type)" class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset">{{ getTypeDisplayName(twin.interface_type) }}</span>
                      <span class="inline-flex items-center rounded-md bg-surface-tertiary px-2 py-1 text-xs font-medium text-text-secondary dark:text-text-tertiary">IKEv{{ twin.ike_version || 2 }}</span>
                      <span class="text-text-secondary">{{ twin.connected_clients || 0 }}/{{ twin.child_sa_count || 0 }} clients</span>
                    </div>
                    <div class="mt-4 flex items-center justify-center gap-3">
                      <span :class="['inline-flex items-center gap-x-1.5 rounded-md px-2 py-1 text-xs font-medium', twin.status === 'active' ? 'bg-success-50 text-success-700 dark:bg-success-900/20 dark:text-success-400' : twin.status === 'establishing' ? 'bg-warning-50 text-warning-700 dark:bg-warning-900/20 dark:text-warning-400' : 'bg-surface-secondary text-text-secondary']">
                        <span :class="['h-1.5 w-1.5 rounded-full', twin.status === 'active' ? 'bg-success-500' : twin.status === 'establishing' ? 'bg-warning-500 animate-pulse' : 'bg-text-secondary']"></span>
                        {{ getStatusDisplayName(twin.status) }}
                      </span>
                      <SwitchGroup>
                        <div class="flex items-center">
                          <Switch :model-value="twin.autostart" @update:model-value="toggleAutostart(twin)" :disabled="autostartLoading[twin.id]" :class="[twin.autostart ? 'bg-primary-600' : 'bg-surface-tertiary', 'relative inline-flex h-5 w-9 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2']">
                            <span :class="[twin.autostart ? 'translate-x-4' : 'translate-x-0', 'pointer-events-none inline-block h-4 w-4 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                          </Switch>
                          <SwitchLabel class="ml-1.5 text-xs text-text-secondary">Auto</SwitchLabel>
                        </div>
                      </SwitchGroup>
                    </div>
                  </div>
                  <div>
                    <div class="-mt-px flex divide-x divide-border/20">
                      <div class="flex w-0 flex-1">
                        <button v-if="twin.status !== 'active'" @click="startInterface(twin)" class="relative -mr-px inline-flex w-0 flex-1 items-center justify-center gap-x-1 rounded-bl-lg border border-transparent py-3 text-sm font-semibold text-success-600 dark:text-success-400 hover:bg-success-50 dark:hover:bg-success-900/20"><PlayIcon class="h-4 w-4" />Start</button>
                        <button v-else @click="stopInterface(twin)" class="relative -mr-px inline-flex w-0 flex-1 items-center justify-center gap-x-1 rounded-bl-lg border border-transparent py-3 text-sm font-semibold text-error-600 dark:text-error-400 hover:bg-error-50 dark:hover:bg-error-900/20"><StopIcon class="h-4 w-4" />Stop</button>
                      </div>
                      <div class="-ml-px flex w-0 flex-1"><button @click="openEditModal(twin)" class="relative inline-flex w-0 flex-1 items-center justify-center gap-x-1 border border-transparent py-3 text-sm font-semibold text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20"><PencilSquareIcon class="h-4 w-4" />Edit</button></div>
                      <div class="-ml-px flex w-0 flex-1"><button @click="confirmDelete(twin)" class="relative inline-flex w-0 flex-1 items-center justify-center gap-x-1 rounded-br-lg border border-transparent py-3 text-sm font-semibold text-error-600 dark:text-error-400 hover:bg-error-50 dark:hover:bg-error-900/20"><TrashIcon class="h-4 w-4" />Delete</button></div>
                    </div>
                  </div>
                </li>
              </ul>
            </div>
          </template>
        </template>
      </div>
    </div>

    <!-- Delete Confirmation Modal -->
    <TransitionRoot as="template" :show="showDeleteModal">
      <Dialog as="div" class="relative z-50" @close="showDeleteModal = false">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-border bg-opacity-75 transition-opacity" />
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
                  <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-danger-100 sm:mx-0 sm:h-10 sm:w-10">
                    <ExclamationTriangleIcon class="h-6 w-6 text-danger-600" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left">
                    <DialogTitle as="h3" class="text-base font-semibold leading-6 text-text">Delete Interface</DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-text-secondary">
                        Are you sure you want to delete the interface <strong>{{ interfaceToDelete?.interface_name }}</strong>?
                        This will terminate all active connections and remove the configuration.
                      </p>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
                  <button
                    type="button"
                    class="inline-flex w-full justify-center rounded-md bg-danger-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-danger-500 sm:ml-3 sm:w-auto"
                    @click="deleteInterface"
                    :disabled="deleting"
                  >
                    <span v-if="deleting">Deleting...</span>
                    <span v-else>Delete</span>
                  </button>
                  <button
                    type="button"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary sm:mt-0 sm:w-auto"
                    @click="showDeleteModal = false"
                    :disabled="deleting"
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

    <!-- Edit Interface Modal -->
    <IPSecEditModal
      :open="showEditModal"
      :interface-data="editingInterface"
      @close="showEditModal = false"
      @saved="handleEditSaved"
    />

    <AddTwinModal
      :open="showAddTwinModal"
      :interfaces="twinSourceInterfaces"
      protocol-filter="ipsec"
      @close="showAddTwinModal = false"
      @created="fetchInterfaces"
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
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useToast } from '@/composables/useToast'
import {
  PlusIcon,
  ServerIcon,
  CheckCircleIcon,
  ArrowPathIcon,
  ShieldCheckIcon,
  LockClosedIcon,
  MagnifyingGlassIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ChevronRightIcon,
  TableCellsIcon,
  Squares2X2Icon,
  PlayIcon,
  StopIcon,
  EyeIcon,
  TrashIcon,
  PencilSquareIcon,
  ExclamationTriangleIcon,
  UsersIcon,
  SignalIcon,
  GlobeAltIcon,
  ArrowsRightLeftIcon
} from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import IPSecEditModal from '@/components/vpn/ipsec/IPSecEditModal.vue'
import AddTwinModal from '@/components/vpn/unified/AddTwinModal.vue'
import TwinChipMenu from '@/components/vpn/unified/TwinChipMenu.vue'
import TwinClusterConnector from '@/components/vpn/unified/TwinClusterConnector.vue'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import { useTwinLinks, groupTwinsAdjacent } from '@/composables/useTwinLinks'
import { useClusterGrouping } from '@/composables/useClusterGrouping'
import { useRouter } from 'vue-router'
import { apiRequest } from '@/config/api'
import { Menu, MenuButton, MenuItem, MenuItems, Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild, Switch, SwitchGroup, SwitchLabel } from '@headlessui/vue'
import {
  getIPSecInterfaces,
  startIPSecInterface,
  stopIPSecInterface,
  deleteIPSecInterface
} from '@/services/ipsecApi'

import AppTooltip from '@/components/ui/AppTooltip.vue'
const toast = useToast()
const router = useRouter()

// Digital-twin link overlay + pill handlers. The twin-pair connector
// pill emits fully-resolved payloads keyed by the clone interface id.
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
    toast.success(`Autosync ${next ? 'enabled' : 'disabled'} for this twin`)
    await refreshTwinLinks()
  } catch (e) {
    toast.error(e?.message || 'Failed to change autosync')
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
    toast.success('Twin unlinked — clone released and kept intact')
    await refreshTwinLinks()
  } catch (e) {
    toast.error(e?.message || 'Failed to unlink twin')
  } finally {
    unlinkTwinTarget.value = null
  }
}

// State
const loading = ref(false)
const showEditModal = ref(false)
const editingInterface = ref(null)
const interfaces = ref([])
const showAddTwinModal = ref(false)
const twinSourceInterfaces = computed(() => interfaces.value.map(i => ({ ...i, protocol: 'ipsec' })))
const viewMode = ref('table')
const showDeleteModal = ref(false)
const interfaceToDelete = ref(null)
const deleting = ref(false)
const autostartLoading = ref({})

// Filters
const filters = ref({
  search: '',
  agent: 'all',
  status: 'all',
  type: 'all'
})

// Sorting
const sortColumn = ref('interface_name')
const sortOrder = ref('asc')

// Stats
const stats = computed(() => {
  const total = interfaces.value.length
  const active = interfaces.value.filter(i => i.status === 'active').length
  const totalConnections = interfaces.value.reduce((sum, i) => sum + (i.child_sa_count || 0), 0)
  const connectedClients = interfaces.value.reduce((sum, i) => sum + (i.connected_clients || 0), 0)

  return { total, active, totalConnections, connectedClients }
})

// Available agents for filter
const availableAgents = computed(() => {
  const agents = new Set(interfaces.value.map(i => i.agent_id))
  return Array.from(agents).sort()
})

// Filtered interfaces
const filteredInterfaces = computed(() => {
  let result = [...interfaces.value]

  // Search filter
  if (filters.value.search) {
    const search = filters.value.search.toLowerCase()
    result = result.filter(i =>
      i.interface_name?.toLowerCase().includes(search) ||
      i.agent_id?.toLowerCase().includes(search) ||
      i.local_id?.toLowerCase().includes(search) ||
      i.remote_id?.toLowerCase().includes(search)
    )
  }

  // Agent filter
  if (filters.value.agent !== 'all') {
    result = result.filter(i => i.agent_id === filters.value.agent)
  }

  // Status filter
  if (filters.value.status !== 'all') {
    result = result.filter(i => i.status === filters.value.status)
  }

  // Type filter
  if (filters.value.type !== 'all') {
    result = result.filter(i => i.interface_type === filters.value.type)
  }

  // Sorting
  result.sort((a, b) => {
    let aVal = a[sortColumn.value] || ''
    let bVal = b[sortColumn.value] || ''

    if (typeof aVal === 'string') aVal = aVal.toLowerCase()
    if (typeof bVal === 'string') bVal = bVal.toLowerCase()

    if (aVal < bVal) return sortOrder.value === 'asc' ? -1 : 1
    if (aVal > bVal) return sortOrder.value === 'asc' ? 1 : -1
    return 0
  })

  // Keep each digital-twin clone in the row directly below its source.
  return groupTwinsAdjacent(result, twinFor, () => 'ipsec')
})

// Twin-cluster grouping for nested display.
const { clusters: tableClusters, isCollapsed, toggleCollapsed } = useClusterGrouping(
  filteredInterfaces,
  twinFor,
  () => 'ipsec'
)

// Methods
async function fetchInterfaces() {
  loading.value = true
  try {
    const params = {}
    if (filters.value.agent !== 'all') params.agent_id = filters.value.agent
    if (filters.value.status !== 'all') params.status = filters.value.status
    if (filters.value.type !== 'all') params.interface_type = filters.value.type

    const response = await getIPSecInterfaces(params)
    interfaces.value = response.interfaces || []
    refreshTwinLinks()
  } catch (error) {
    console.error('Failed to fetch interfaces:', error)
    toast.error('Failed to load IPSec interfaces')
  } finally {
    loading.value = false
  }
}

function sortBy(column) {
  if (sortColumn.value === column) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

async function startInterface(iface) {
  try {
    await startIPSecInterface(iface.id)
    toast.success(`Interface ${iface.interface_name} started`)
    fetchInterfaces()
  } catch (error) {
    console.error('Failed to start interface:', error)
    toast.error(`Failed to start interface: ${error.message}`)
  }
}

async function stopInterface(iface) {
  try {
    await stopIPSecInterface(iface.id)
    toast.success(`Interface ${iface.interface_name} stopped`)
    fetchInterfaces()
  } catch (error) {
    console.error('Failed to stop interface:', error)
    toast.error(`Failed to stop interface: ${error.message}`)
  }
}

async function restartInterface(iface) {
  try {
    await stopIPSecInterface(iface.id)
    await startIPSecInterface(iface.id)
    toast.success(`Interface ${iface.interface_name} restarted`)
    fetchInterfaces()
  } catch (error) {
    console.error('Failed to restart interface:', error)
    toast.error(`Failed to restart interface: ${error.message}`)
  }
}

async function toggleAutostart(iface) {
  const newAutostart = !iface.autostart
  autostartLoading.value[iface.id] = true

  try {
    const { updateIPSecInterface } = await import('@/services/ipsecApi')
    await updateIPSecInterface(iface.id, { autostart: newAutostart })
    iface.autostart = newAutostart
    toast.success(`Autostart ${newAutostart ? 'enabled' : 'disabled'} for ${iface.interface_name}`)
  } catch (error) {
    console.error('Failed to toggle autostart:', error)
    toast.error(`Failed to toggle autostart: ${error.message}`)
  } finally {
    autostartLoading.value[iface.id] = false
  }
}

function confirmDelete(iface) {
  interfaceToDelete.value = iface
  showDeleteModal.value = true
}

async function deleteInterface() {
  if (!interfaceToDelete.value) return

  deleting.value = true
  try {
    await deleteIPSecInterface(interfaceToDelete.value.id)
    toast.success(`Interface ${interfaceToDelete.value.interface_name} deleted`)
    showDeleteModal.value = false
    interfaceToDelete.value = null
    fetchInterfaces()
  } catch (error) {
    console.error('Failed to delete interface:', error)
    toast.error(`Failed to delete interface: ${error.message}`)
  } finally {
    deleting.value = false
  }
}

// Edit Modal functions
function openEditModal(iface) {
  editingInterface.value = iface
  showEditModal.value = true
}

function handleEditSaved() {
  fetchInterfaces()
}

// Helper functions
function getStatusLabel(status) {
  const labels = {
    all: 'All Status',
    active: 'Active',
    inactive: 'Inactive',
    establishing: 'Establishing',
    error: 'Error'
  }
  return labels[status] || status
}

function getTypeLabel(type) {
  const labels = {
    all: 'All Types',
    roadwarrior: 'Road Warrior',
    site_to_site: 'Site-to-Site',
    overlay_exit: 'Overlay Exit'
  }
  return labels[type] || type
}

function getTypeDisplayName(type) {
  const names = {
    roadwarrior: 'Road Warrior',
    site_to_site: 'Site-to-Site',
    overlay_exit: 'Overlay'
  }
  return names[type] || type
}

function getTypeBadgeClass(type) {
  const classes = {
    roadwarrior: 'bg-info-50 text-info-700 ring-info-600/20 dark:bg-info-900/20 dark:text-info-400 dark:ring-info-400/30',
    site_to_site: 'bg-secondary-50 text-secondary-700 ring-secondary-600/20 dark:bg-secondary-900/20 dark:text-secondary-400 dark:ring-secondary-400/30',
    overlay_exit: 'bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-900/20 dark:text-warning-400 dark:ring-warning-400/30'
  }
  return classes[type] || 'bg-surface-secondary text-text ring-border'
}

function getAuthDisplayName(method) {
  const names = {
    psk: 'Pre-Shared Key',
    pubkey: 'Certificate',
    'eap-mschapv2': 'EAP-MSCHAPv2',
    'eap-tls': 'EAP-TLS',
    'eap-radius': 'EAP-RADIUS'
  }
  return names[method] || method
}

function getStatusDisplayName(status) {
  const names = {
    active: 'Active',
    inactive: 'Inactive',
    establishing: 'Establishing',
    error: 'Error'
  }
  return names[status] || status
}

function formatRemoteAddrs(addrs) {
  if (!addrs || addrs.length === 0) return '%any'
  if (Array.isArray(addrs)) return addrs.join(', ')
  return addrs
}

// Lifecycle
let refreshInterval
onMounted(() => {
  fetchInterfaces()
  refreshInterval = setInterval(fetchInterfaces, 30000)
})

onUnmounted(() => {
  if (refreshInterval) clearInterval(refreshInterval)
})
</script>

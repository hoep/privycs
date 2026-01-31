<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-info-600 rounded-lg flex items-center justify-center">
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
            <router-link
              to="/vpn/ipsec/interfaces/add"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-info-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-info-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-info-600"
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
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-5 gap-6 mb-8">
        <!-- Total Interfaces -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.total }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                  <StrongSwanIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">All configured interfaces</p>
          </div>
          <div class="h-1 bg-info-500"></div>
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
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <CheckCircleIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Running interfaces</p>
          </div>
          <div class="h-1 bg-success-500"></div>
        </div>

        <!-- Establishing -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Establishing</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.establishing }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                  <ArrowPathIcon class="h-7 w-7 text-warning-600 dark:text-warning-400 animate-spin" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Connecting</p>
          </div>
          <div class="h-1 bg-warning-500"></div>
        </div>

        <!-- IKE SAs -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">IKE SAs</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.ikeSAs }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <ShieldCheckIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Active security associations</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Child SAs -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Child SAs</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.childSAs }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-violet-100 dark:bg-violet-900/30 rounded-lg">
                  <LockClosedIcon class="h-7 w-7 text-violet-600 dark:text-violet-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">ESP tunnels</p>
          </div>
          <div class="h-1 bg-violet-500"></div>
        </div>
      </div>

      <!-- View Toggle and Filter Bar -->
      <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-8">
        <div class="flex items-center space-x-2 flex-wrap gap-2">
          <!-- View Toggle -->
          <nav class="flex space-x-1" aria-label="View toggle">
            <button
              @click="viewMode = 'table'"
              :class="[
                viewMode === 'table'
                  ? 'bg-info-100 dark:bg-info-900/30 text-info-700 dark:text-info-400'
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
                  ? 'bg-info-100 dark:bg-info-900/30 text-info-700 dark:text-info-400'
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
              placeholder="Search interfaces..."
              class="block w-64 rounded-lg border-0 py-2 pl-10 pr-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-info-600 sm:text-sm sm:leading-6 bg-background"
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
              {{ getStatusLabel(filters.status) }}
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

          <!-- Type Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
              {{ getTypeLabel(filters.type) }}
              <ChevronDownIcon class="-mr-1 h-5 w-5 text-text-secondary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-surface border border-border shadow-lg">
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

      <!-- Table View -->
      <div v-if="viewMode === 'table'" class="card">
        <div class="p-6 border-b border-border">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-text">IPSec Interfaces</h3>
              <p class="mt-1 text-sm text-text-secondary">{{ filteredInterfaces.length }} interface{{ filteredInterfaces.length !== 1 ? 's' : '' }} total</p>
            </div>
          </div>
        </div>

        <div v-if="loading" class="p-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-info-600 border-r-transparent"></div>
          <p class="mt-4 text-sm text-text-secondary">Loading interfaces...</p>
        </div>

        <div v-else-if="filteredInterfaces.length === 0" class="p-12 text-center">
          <StrongSwanIcon class="mx-auto h-12 w-12 text-text-secondary" />
          <h3 class="mt-2 text-sm font-medium text-text">No interfaces</h3>
          <p class="mt-1 text-sm text-text-secondary">Get started by creating a new IPSec interface.</p>
          <div class="mt-6">
            <router-link
              to="/vpn/ipsec/interfaces/add"
              class="inline-flex items-center rounded-md bg-info-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-info-500"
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
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Type</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Auth</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">IKE Version</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Remote</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Status</th>
                <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
              </tr>
            </thead>
            <tbody class="bg-surface divide-y divide-border">
              <tr v-for="iface in filteredInterfaces" :key="iface.id" class="hover:bg-surface-secondary transition-colors">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="flex items-center">
                    <ServerIcon class="h-5 w-5 text-text-secondary mr-2" />
                    <span class="text-sm text-text">{{ iface.agent_id }}</span>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="flex items-center">
                    <StrongSwanIcon class="h-5 w-5 text-info-500 mr-2" />
                    <span class="text-sm font-medium text-text">{{ iface.interface_name }}</span>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span :class="getTypeBadgeClass(iface.interface_type)" class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset">
                    {{ getTypeDisplayName(iface.interface_type) }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="text-sm text-text">{{ getAuthDisplayName(iface.auth_method) }}</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="inline-flex items-center rounded-md bg-slate-100 dark:bg-slate-800 px-2 py-1 text-xs font-medium text-slate-700 dark:text-slate-300">
                    IKEv{{ iface.ike_version || 2 }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="text-sm text-text-secondary">{{ formatRemoteAddrs(iface.remote_addrs) }}</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span :class="getStatusBadgeClass(iface.status)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium">
                    <span class="mr-1.5 h-1.5 w-1.5 rounded-full" :class="getStatusDotClass(iface.status)"></span>
                    {{ getStatusDisplayName(iface.status) }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                  <div class="flex items-center justify-end space-x-2">
                    <button
                      v-if="iface.status !== 'active'"
                      @click="startInterface(iface)"
                      class="text-success-600 hover:text-success-900 dark:text-success-400 dark:hover:text-success-300"
                      title="Start"
                    >
                      <PlayIcon class="h-5 w-5" />
                    </button>
                    <button
                      v-else
                      @click="stopInterface(iface)"
                      class="text-warning-600 hover:text-warning-900 dark:text-warning-400 dark:hover:text-warning-300"
                      title="Stop"
                    >
                      <StopIcon class="h-5 w-5" />
                    </button>
                    <button
                      @click="openEditModal(iface)"
                      class="text-info-600 hover:text-info-900 dark:text-info-400 dark:hover:text-info-300"
                      title="Edit Interface"
                    >
                      <PencilSquareIcon class="h-5 w-5" />
                    </button>
                    <button
                      @click="confirmDelete(iface)"
                      class="text-danger-600 hover:text-danger-900 dark:text-danger-400 dark:hover:text-danger-300"
                      title="Delete"
                    >
                      <TrashIcon class="h-5 w-5" />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Card View -->
      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <div v-if="loading" class="col-span-full p-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-info-600 border-r-transparent"></div>
          <p class="mt-4 text-sm text-text-secondary">Loading interfaces...</p>
        </div>

        <div v-else-if="filteredInterfaces.length === 0" class="col-span-full p-12 text-center">
          <StrongSwanIcon class="mx-auto h-12 w-12 text-text-secondary" />
          <h3 class="mt-2 text-sm font-medium text-text">No interfaces</h3>
          <p class="mt-1 text-sm text-text-secondary">Get started by creating a new IPSec interface.</p>
        </div>

        <div
          v-else
          v-for="iface in filteredInterfaces"
          :key="iface.id"
          class="card hover:shadow-lg transition-shadow"
        >
          <div class="p-6">
            <div class="flex items-start justify-between mb-4">
              <div class="flex items-center">
                <div class="w-10 h-10 bg-info-100 dark:bg-info-900/30 rounded-lg flex items-center justify-center">
                  <StrongSwanIcon class="w-6 h-6 text-info-600 dark:text-info-400" />
                </div>
                <div class="ml-3">
                  <h3 class="text-lg font-semibold text-text">{{ iface.interface_name }}</h3>
                  <p class="text-sm text-text-secondary">{{ iface.agent_id }}</p>
                </div>
              </div>
              <span :class="getStatusBadgeClass(iface.status)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium">
                <span class="mr-1.5 h-1.5 w-1.5 rounded-full" :class="getStatusDotClass(iface.status)"></span>
                {{ getStatusDisplayName(iface.status) }}
              </span>
            </div>

            <div class="space-y-3">
              <div class="flex justify-between text-sm">
                <span class="text-text-secondary">Type</span>
                <span :class="getTypeBadgeClass(iface.interface_type)" class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset">
                  {{ getTypeDisplayName(iface.interface_type) }}
                </span>
              </div>
              <div class="flex justify-between text-sm">
                <span class="text-text-secondary">Auth Method</span>
                <span class="text-text">{{ getAuthDisplayName(iface.auth_method) }}</span>
              </div>
              <div class="flex justify-between text-sm">
                <span class="text-text-secondary">IKE Version</span>
                <span class="inline-flex items-center rounded-md bg-slate-100 dark:bg-slate-800 px-2 py-1 text-xs font-medium text-slate-700 dark:text-slate-300">
                  IKEv{{ iface.ike_version || 2 }}
                </span>
              </div>
              <div class="flex justify-between text-sm">
                <span class="text-text-secondary">Remote</span>
                <span class="text-text truncate max-w-[150px]" :title="formatRemoteAddrs(iface.remote_addrs)">
                  {{ formatRemoteAddrs(iface.remote_addrs) }}
                </span>
              </div>
              <div v-if="iface.child_sa_count > 0" class="flex justify-between text-sm">
                <span class="text-text-secondary">Child SAs</span>
                <span class="text-text">{{ iface.child_sa_count }}</span>
              </div>
            </div>

            <div class="mt-6 flex items-center justify-between border-t border-border pt-4">
              <div class="flex space-x-2">
                <button
                  v-if="iface.status !== 'active'"
                  @click="startInterface(iface)"
                  class="inline-flex items-center rounded-md bg-success-100 dark:bg-success-900/30 px-2.5 py-1.5 text-xs font-medium text-success-700 dark:text-success-400 hover:bg-success-200"
                >
                  <PlayIcon class="h-4 w-4 mr-1" />
                  Start
                </button>
                <button
                  v-else
                  @click="stopInterface(iface)"
                  class="inline-flex items-center rounded-md bg-warning-100 dark:bg-warning-900/30 px-2.5 py-1.5 text-xs font-medium text-warning-700 dark:text-warning-400 hover:bg-warning-200"
                >
                  <StopIcon class="h-4 w-4 mr-1" />
                  Stop
                </button>
              </div>
              <div class="flex space-x-2">
                <button
                  @click="openEditModal(iface)"
                  class="inline-flex items-center rounded-md bg-info-100 dark:bg-info-900/30 px-2.5 py-1.5 text-xs font-medium text-info-700 dark:text-info-400 hover:bg-info-200"
                >
                  <PencilSquareIcon class="h-4 w-4 mr-1" />
                  Edit
                </button>
                <button
                  @click="confirmDelete(iface)"
                  class="inline-flex items-center rounded-md bg-danger-100 dark:bg-danger-900/30 px-2.5 py-1.5 text-xs font-medium text-danger-700 dark:text-danger-400 hover:bg-danger-200"
                >
                  <TrashIcon class="h-4 w-4" />
                </button>
              </div>
            </div>
          </div>
        </div>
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
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" />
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
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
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
  TableCellsIcon,
  Squares2X2Icon,
  PlayIcon,
  StopIcon,
  EyeIcon,
  TrashIcon,
  PencilSquareIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import IPSecEditModal from '@/components/vpn/ipsec/IPSecEditModal.vue'
import { Menu, MenuButton, MenuItem, MenuItems, Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import {
  getIPSecInterfaces,
  startIPSecInterface,
  stopIPSecInterface,
  deleteIPSecInterface
} from '@/services/ipsecApi'

const toast = useToast()

// State
const loading = ref(false)
const showEditModal = ref(false)
const editingInterface = ref(null)
const interfaces = ref([])
const viewMode = ref('table')
const showDeleteModal = ref(false)
const interfaceToDelete = ref(null)
const deleting = ref(false)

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
  const establishing = interfaces.value.filter(i => i.status === 'establishing').length
  const ikeSAs = interfaces.value.filter(i => i.status === 'active').length
  const childSAs = interfaces.value.reduce((sum, i) => sum + (i.child_sa_count || 0), 0)

  return { total, active, establishing, ikeSAs, childSAs }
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

  return result
})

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
    roadwarrior: 'bg-blue-50 text-blue-700 ring-blue-600/20 dark:bg-blue-900/30 dark:text-blue-400',
    site_to_site: 'bg-purple-50 text-purple-700 ring-purple-600/20 dark:bg-purple-900/30 dark:text-purple-400',
    overlay_exit: 'bg-orange-50 text-orange-700 ring-orange-600/20 dark:bg-orange-900/30 dark:text-orange-400'
  }
  return classes[type] || 'bg-gray-50 text-gray-700 ring-gray-600/20 dark:bg-gray-900/30 dark:text-gray-400'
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

function getStatusBadgeClass(status) {
  const classes = {
    active: 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400',
    inactive: 'bg-gray-100 text-gray-800 dark:bg-gray-800 dark:text-gray-400',
    establishing: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400',
    error: 'bg-danger-100 text-danger-800 dark:bg-danger-900/30 dark:text-danger-400'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

function getStatusDotClass(status) {
  const classes = {
    active: 'bg-success-500',
    inactive: 'bg-gray-400',
    establishing: 'bg-warning-500 animate-pulse',
    error: 'bg-danger-500'
  }
  return classes[status] || 'bg-gray-400'
}

function formatRemoteAddrs(addrs) {
  if (!addrs || addrs.length === 0) return '%any'
  if (Array.isArray(addrs)) return addrs.join(', ')
  return addrs
}

// Lifecycle
onMounted(() => {
  fetchInterfaces()
})

// Auto-refresh every 30 seconds
let refreshInterval
onMounted(() => {
  refreshInterval = setInterval(fetchInterfaces, 30000)
})

// Cleanup
import { onUnmounted } from 'vue'
onUnmounted(() => {
  if (refreshInterval) clearInterval(refreshInterval)
})
</script>

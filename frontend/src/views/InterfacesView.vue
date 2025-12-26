<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Modern Clean Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-secondary-600 rounded-lg flex items-center justify-center">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Network Interfaces
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Manage WireGuard VPN interfaces and peer configurations
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <div class="flex items-center space-x-2 text-sm text-gray-500 dark:text-gray-400">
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
                      <button
                        @click="openSetupWizard"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-4 py-2 text-sm text-gray-700 dark:text-gray-300']"
                      >
                        <svg class="mr-3 h-5 w-5 text-gray-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                          <path stroke-linecap="round" stroke-linejoin="round" d="M9.594 3.94c.09-.542.56-.94 1.11-.94h2.593c.55 0 1.02.398 1.11.94l.213 1.281c.063.374.313.686.645.87.074.04.147.083.22.127.324.196.72.257 1.075.124l1.217-.456a1.125 1.125 0 011.37.49l1.296 2.247a1.125 1.125 0 01-.26 1.431l-1.003.827c-.293.24-.438.613-.431.992a6.759 6.759 0 010 .255c-.007.378.138.75.43.99l1.005.828c.424.35.534.954.26 1.43l-1.298 2.247a1.125 1.125 0 01-1.369.491l-1.217-.456c-.355-.133-.75-.072-1.076.124a6.57 6.57 0 01-.22.128c-.331.183-.581.495-.644.869l-.213 1.28c-.09.543-.56.941-1.11.941h-2.594c-.55 0-1.02-.398-1.11-.94l-.213-1.281c-.062-.374-.312-.686-.644-.87a6.52 6.52 0 01-.22-.127c-.325-.196-.72-.257-1.076-.124l-1.217.456a1.125 1.125 0 01-1.369-.49l-1.297-2.247a1.125 1.125 0 01.26-1.431l1.004-.827c.292-.24.437-.613.43-.992a6.932 6.932 0 010-.255c.007-.378-.138-.75-.43-.99l-1.004-.828a1.125 1.125 0 01-.26-1.43l1.297-2.247a1.125 1.125 0 011.37-.491l1.216.456c.356.133.751.072 1.076-.124.072-.044.146-.087.22-.128.332-.183.582-.495.644-.869l.214-1.281z" />
                          <path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                        </svg>
                        <div class="flex flex-col items-start">
                          <span class="font-medium">Setup Wizard</span>
                          <span class="text-xs text-gray-500 dark:text-gray-400">Guided configuration</span>
                        </div>
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="openExpertMode"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-4 py-2 text-sm text-gray-700 dark:text-gray-300']"
                      >
                        <svg class="mr-3 h-5 w-5 text-gray-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                          <path stroke-linecap="round" stroke-linejoin="round" d="M17.25 6.75L22.5 12l-5.25 5.25m-10.5 0L1.5 12l5.25-5.25m7.5-3l-4.5 16.5" />
                        </svg>
                        <div class="flex flex-col items-start">
                          <span class="font-medium">Expert Mode</span>
                          <span class="text-xs text-gray-500 dark:text-gray-400">Advanced configuration</span>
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
      <!-- Enhanced Stats Overview Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <!-- Total Interfaces -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total Interfaces</p>
                <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ stats.total }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                  <GlobeAltIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400 truncate">All configured interfaces</p>
          </div>
          <div class="h-1 bg-gradient-to-r from-secondary-500 to-secondary-600"></div>
        </div>

        <!-- Active Interfaces -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Active Interfaces</p>
                <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ stats.active }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <CheckCircleIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Currently running</p>
          </div>
          <div class="h-1 bg-gradient-to-r from-success-500 to-success-600"></div>
        </div>

        <!-- Total Peers -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total Peers</p>
                <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ stats.totalPeers }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                  <UsersIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Across all interfaces</p>
          </div>
          <div class="h-1 bg-gradient-to-r from-info-500 to-info-600"></div>
        </div>

        <!-- Connected Peers -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Connected Peers</p>
                <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ stats.connectedPeers }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                  <SignalIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Active connections</p>
          </div>
          <div class="h-1 bg-gradient-to-r from-secondary-500 to-secondary-600"></div>
        </div>
      </div>

      <!-- View Toggle and Filter Bar -->
      <div class="mt-8 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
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
            <input
              type="text"
              v-model="filters.search"
              placeholder="Search interfaces..."
              class="block w-full rounded-md border-0 py-1.5 pl-10 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-surface dark:bg-gray-800 dark:text-white"
            />
            <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
              <MagnifyingGlassIcon class="h-5 w-5 text-text-secondary" />
            </div>
          </div>

          <!-- Agent Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-white dark:bg-gray-800 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700">
              {{ filters.agent !== 'all' ? filters.agent : 'All Agents' }}
              <ChevronDownIcon class="-mr-1 size-5 text-gray-500" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-gray-200 dark:divide-gray-700 rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.agent = 'all'" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ServerIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                      All Agents
                    </button>
                  </MenuItem>
                  <MenuItem v-for="agent in availableAgents" :key="agent" v-slot="{ active }">
                    <button @click="filters.agent = agent" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ServerIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                      {{ agent }}
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>

          <!-- Role Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-white dark:bg-gray-800 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700">
              {{ filters.role !== 'all' ? (filters.role.charAt(0).toUpperCase() + filters.role.slice(1)) : 'All Roles' }}
              <ChevronDownIcon class="-mr-1 size-5 text-gray-500" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-gray-200 dark:divide-gray-700 rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.role = 'all'" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <GlobeAltIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                      All Roles
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.role = 'server'" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ServerIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                      Server
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.role = 'routing'" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <MapIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                      Routing
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.role = 'overlay'" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ShareIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                      Overlay
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>

          <!-- Status Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-white dark:bg-gray-800 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700">
              {{ filters.status !== 'all' ? filters.status.charAt(0).toUpperCase() + filters.status.slice(1) : 'All Status' }}
              <ChevronDownIcon class="-mr-1 size-5 text-gray-500" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-gray-200 dark:divide-gray-700 rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'all'" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <CheckCircleIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                      All Status
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'active'" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <CheckCircleIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                      Active
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'inactive'" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <XCircleIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                      Inactive
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
            <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">Loading interfaces...</p>
          </div>
        </div>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <p class="text-sm text-error-600 dark:text-error-400">{{ error }}</p>
            <button
              @click="loadInterfaces"
              class="mt-4 inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
            >
              <ArrowPathIcon class="h-4 w-4" />
              Retry
            </button>
          </div>
        </div>
      </div>

      <!-- Table View -->
      <div v-else-if="viewMode === 'table' && filteredInterfaces.length > 0" class="mt-8 pb-12">
        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
          <div class="p-6 border-b border-gray-200 dark:border-gray-700">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Interfaces</h3>
                <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ filteredInterfaces.length }} interface(s) total</p>
              </div>
            </div>
          </div>
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
            <thead class="bg-gray-50 dark:bg-gray-900/50">
              <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  <button @click="sortBy('agent_id')" class="group inline-flex">
                    Agent
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'agent_id' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'agent_id' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  <button @click="sortBy('interface_name')" class="group inline-flex">
                    Interface
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'interface_name' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'interface_name' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  <button @click="sortBy('interface_role')" class="group inline-flex">
                    Role
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'interface_role' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'interface_role' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  <button @click="sortBy('interface_mode')" class="group inline-flex">
                    Mode
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'interface_mode' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'interface_mode' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Port</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Address</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  <button @click="sortBy('peer_count')" class="group inline-flex">
                    Peers
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'peer_count' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'peer_count' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  <button @click="sortBy('status')" class="group inline-flex">
                    Status
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'status' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'status' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-center text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Autostart
                </th>
                <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Actions
                </th>
              </tr>
            </thead>
            <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
                <tr
                  v-for="iface in sortedInterfaces"
                  :key="iface.id"
                  class="hover:bg-gray-50 dark:hover:bg-gray-700/50"
                >
                  <td class="whitespace-nowrap py-4 pl-4 pr-3 text-sm font-medium text-text sm:pl-6">
                    {{ iface.agent_id }}
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                    <div class="flex items-center gap-2">
                      <component :is="getRoleIcon(iface)" class="h-5 w-5" :class="getRoleIconColor(iface)" />
                      <span class="text-sm font-medium text-gray-900 dark:text-white">{{ iface.interface_name }}</span>
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                    <div class="flex items-center gap-2">
                      <component :is="getRoleIcon(iface)" class="h-4 w-4" :class="getRoleIconColor(iface)" />
                      <span class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset whitespace-pre-line text-center leading-tight" :class="getRoleBadgeClass(iface)">
                        {{ getRoleDisplay(iface) }}
                      </span>
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                    <span class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset" :class="getModeBadgeClass(iface)">
                      {{ getModeDisplay(iface) }}
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                    {{ iface.listen_port || 'N/A' }}
                  </td>
                  <td class="px-3 py-4 text-sm text-text">
                    <div class="flex flex-col gap-0.5">
                      <div>{{ iface.address[0] || 'N/A' }}</div>
                      <div v-if="iface.address.length > 1" class="text-xs text-text-secondary">
                        {{ iface.address.slice(1).join(', ') }}
                      </div>
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                    <span class="inline-flex items-center gap-x-1.5">
                      <span class="font-medium text-text">{{ iface.connected_peers }}</span>
                      <span class="text-text-secondary">/</span>
                      <span>{{ iface.peer_count }}</span>
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <span
                      :class="[
                        'inline-flex items-center gap-x-1.5 rounded-md px-2 py-1 text-xs font-medium',
                        iface.status === 'active'
                          ? 'bg-success-50 text-success-700 dark:bg-success-900/20 dark:text-success-400'
                          : 'bg-gray-50 text-gray-600 dark:bg-gray-900/20 dark:text-gray-400'
                      ]"
                    >
                      <span
                        :class="[
                          'h-1.5 w-1.5 rounded-full',
                          iface.status === 'active' ? 'bg-success-500' : 'bg-gray-400'
                        ]"
                      ></span>
                      {{ iface.status }}
                    </span>
                  </td>
                  <!-- Autostart Toggle - Headless UI Switch -->
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-center">
                    <SwitchGroup>
                      <div class="flex items-center justify-center">
                        <Switch
                          :model-value="iface.autostart"
                          @update:model-value="toggleAutostart(iface)"
                          :disabled="autostartLoading[iface.id]"
                          :class="[
                            iface.autostart ? 'bg-primary-600' : 'bg-gray-200 dark:bg-gray-700',
                            autostartLoading[iface.id] ? 'opacity-50 cursor-wait' : 'cursor-pointer',
                            'relative inline-flex h-6 w-11 flex-shrink-0 rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2 dark:focus:ring-offset-gray-800'
                          ]"
                        >
                          <span class="sr-only">Autostart {{ iface.autostart ? 'enabled' : 'disabled' }}</span>
                          <span
                            :class="[
                              iface.autostart ? 'translate-x-5' : 'translate-x-0',
                              'pointer-events-none relative inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                            ]"
                          >
                            <!-- Icon when off -->
                            <span
                              :class="[
                                iface.autostart ? 'opacity-0 duration-100 ease-out' : 'opacity-100 duration-200 ease-in',
                                'absolute inset-0 flex h-full w-full items-center justify-center transition-opacity'
                              ]"
                              aria-hidden="true"
                            >
                              <svg class="h-3 w-3 text-gray-400" fill="none" viewBox="0 0 12 12">
                                <path d="M4 8l2-2m0 0l2-2M6 6L4 4m2 2l2 2" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
                              </svg>
                            </span>
                            <!-- Icon when on -->
                            <span
                              :class="[
                                iface.autostart ? 'opacity-100 duration-200 ease-in' : 'opacity-0 duration-100 ease-out',
                                'absolute inset-0 flex h-full w-full items-center justify-center transition-opacity'
                              ]"
                              aria-hidden="true"
                            >
                              <svg class="h-3 w-3 text-primary-600" fill="currentColor" viewBox="0 0 12 12">
                                <path d="M3.707 5.293a1 1 0 00-1.414 1.414l1.414-1.414zM5 8l-.707.707a1 1 0 001.414 0L5 8zm4.707-3.293a1 1 0 00-1.414-1.414l1.414 1.414zm-7.414 2l2 2 1.414-1.414-2-2-1.414 1.414zm3.414 2l4-4-1.414-1.414-4 4 1.414 1.414z" />
                              </svg>
                            </span>
                          </span>
                        </Switch>
                      </div>
                    </SwitchGroup>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <div class="flex items-center gap-0.5">
                      <!-- Start Button -->
                      <button
                        type="button"
                        @click="startInterface(iface)"
                        :disabled="iface.status === 'active'"
                        :class="[
                          'p-1 rounded-md transition-colors',
                          iface.status === 'active'
                            ? 'text-gray-400 dark:text-gray-600 cursor-not-allowed'
                            : 'text-success-600 hover:bg-success-50 dark:text-success-400 dark:hover:bg-success-900/20'
                        ]"
                        title="Start Interface"
                      >
                        <PlayIcon class="h-5 w-5" />
                      </button>

                      <!-- Stop Button -->
                      <button
                        type="button"
                        @click="stopInterface(iface)"
                        :disabled="iface.status === 'inactive'"
                        :class="[
                          'p-1 rounded-md transition-colors',
                          iface.status === 'inactive'
                            ? 'text-gray-400 dark:text-gray-600 cursor-not-allowed'
                            : 'text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20'
                        ]"
                        title="Stop Interface"
                      >
                        <StopIcon class="h-5 w-5" />
                      </button>

                      <!-- Restart Button -->
                      <button
                        type="button"
                        @click="restartInterface(iface)"
                        class="p-1 rounded-md text-info-600 hover:bg-info-50 dark:text-info-400 dark:hover:bg-info-900/20 transition-colors"
                        title="Restart Interface"
                      >
                        <ArrowPathIcon class="h-5 w-5" />
                      </button>

                      <!-- Edit Button -->
                      <button
                        type="button"
                        @click="openEditModal(iface)"
                        class="p-1 rounded-md text-primary-600 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20 transition-colors"
                        title="Edit Interface"
                      >
                        <PencilIcon class="h-5 w-5" />
                      </button>

                      <!-- Delete Button -->
                      <button
                        type="button"
                        @click="confirmDeleteInterface(iface)"
                        class="p-1 rounded-md text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20 transition-colors"
                        title="Delete Interface"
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
      </div>

      <!-- Card View -->
      <div v-else-if="viewMode === 'cards' && filteredInterfaces.length > 0" class="mt-8 pb-12">
        <ul role="list" class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
          <li
            v-for="iface in filteredInterfaces"
            :key="iface.id"
            class="col-span-1 flex flex-col divide-y divide-border/20 card text-center hover:shadow-md transition-all"
          >
            <div class="flex flex-1 flex-col p-6">
              <!-- Icon -->
              <div class="mx-auto h-16 w-16 flex-shrink-0 rounded-full bg-secondary-600 flex items-center justify-center ring-2 ring-border/10">
                <GlobeAltIcon class="h-8 w-8 text-white" />
              </div>

              <!-- Interface Name -->
              <h3 class="mt-6 text-sm font-semibold text-gray-900 dark:text-white">{{ iface.interface_name }}</h3>

              <dl class="mt-1 flex grow flex-col justify-between">
                <!-- Agent ID -->
                <dt class="sr-only">Agent</dt>
                <dd class="text-xs text-gray-600 dark:text-gray-400 flex items-center justify-center space-x-1">
                  <ServerIcon class="h-3 w-3" />
                  <span>{{ iface.agent_id }}</span>
                </dd>

                <!-- Type Badge -->
                <dt class="sr-only">Type</dt>
                <dd class="mt-3">
                  <span :class="getInterfaceTypeBadge(iface.interface_type)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">
                    {{ iface.interface_type }}
                  </span>
                </dd>

                <!-- Status and Peers -->
                <dd class="mt-3 flex justify-center items-center gap-2 flex-wrap">
                  <span :class="getStatusBadge(iface.status)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">
                    {{ iface.status }}
                  </span>
                  <span class="inline-flex items-center rounded-full bg-info-500/10 px-2.5 py-0.5 text-xs font-medium text-info-600 dark:text-info-400 ring-1 ring-inset ring-info-500/20">
                    <UsersIcon class="h-3 w-3 mr-1" />
                    {{ iface.peer_count || 0 }} peers
                  </span>
                </dd>

                <!-- Autostart Toggle (Card View) - Headless UI Switch -->
                <dd class="mt-3">
                  <SwitchGroup>
                    <div class="flex items-center justify-center gap-2">
                      <SwitchLabel class="text-xs text-gray-500 dark:text-gray-400">Autostart</SwitchLabel>
                      <Switch
                        :model-value="iface.autostart"
                        @update:model-value="toggleAutostart(iface)"
                        :disabled="autostartLoading[iface.id]"
                        :class="[
                          iface.autostart ? 'bg-primary-600' : 'bg-gray-200 dark:bg-gray-700',
                          autostartLoading[iface.id] ? 'opacity-50 cursor-wait' : 'cursor-pointer',
                          'relative inline-flex h-5 w-9 flex-shrink-0 rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2 dark:focus:ring-offset-gray-800'
                        ]"
                      >
                        <span class="sr-only">Autostart</span>
                        <span
                          :class="[
                            iface.autostart ? 'translate-x-4' : 'translate-x-0',
                            'pointer-events-none relative inline-block h-4 w-4 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                          ]"
                        >
                          <span
                            :class="[
                              iface.autostart ? 'opacity-0 duration-100 ease-out' : 'opacity-100 duration-200 ease-in',
                              'absolute inset-0 flex h-full w-full items-center justify-center transition-opacity'
                            ]"
                            aria-hidden="true"
                          >
                            <svg class="h-2.5 w-2.5 text-gray-400" fill="none" viewBox="0 0 12 12">
                              <path d="M4 8l2-2m0 0l2-2M6 6L4 4m2 2l2 2" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
                            </svg>
                          </span>
                          <span
                            :class="[
                              iface.autostart ? 'opacity-100 duration-200 ease-in' : 'opacity-0 duration-100 ease-out',
                              'absolute inset-0 flex h-full w-full items-center justify-center transition-opacity'
                            ]"
                            aria-hidden="true"
                          >
                            <svg class="h-2.5 w-2.5 text-primary-600" fill="currentColor" viewBox="0 0 12 12">
                              <path d="M3.707 5.293a1 1 0 00-1.414 1.414l1.414-1.414zM5 8l-.707.707a1 1 0 001.414 0L5 8zm4.707-3.293a1 1 0 00-1.414-1.414l1.414 1.414zm-7.414 2l2 2 1.414-1.414-2-2-1.414 1.414zm3.414 2l4-4-1.414-1.414-4 4 1.414 1.414z" />
                            </svg>
                          </span>
                        </span>
                      </Switch>
                    </div>
                  </SwitchGroup>
                </dd>

                <!-- Address and Port -->
                <dd class="mt-3 text-xs text-gray-600 dark:text-gray-400 space-y-1">
                  <div class="flex items-center justify-center space-x-1">
                    <span class="font-mono">{{ iface.address && iface.address.length > 0 ? iface.address[0] : 'N/A' }}</span>
                  </div>
                  <div v-if="iface.listen_port" class="flex items-center justify-center space-x-1">
                    <span class="text-gray-500 dark:text-gray-500">Port:</span>
                    <span class="font-mono">{{ iface.listen_port }}</span>
                  </div>
                </dd>
              </dl>
            </div>

            <!-- Card Actions -->
            <div>
              <div class="-mt-px flex divide-x divide-border/20">
                <!-- Start Interface -->
                <div class="flex w-0 flex-1">
                  <button
                    type="button"
                    @click="startInterface(iface)"
                    :disabled="iface.status === 'active'"
                    :class="[
                      'relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 rounded-bl-lg transition-colors',
                      iface.status === 'active'
                        ? 'text-gray-400 dark:text-gray-600 cursor-not-allowed'
                        : 'text-success-600 dark:text-success-400 hover:bg-success-50 dark:hover:bg-success-900/20'
                    ]"
                    title="Start Interface"
                  >
                    <PlayIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </div>

                <!-- Stop Interface -->
                <div class="-ml-px flex w-0 flex-1">
                  <button
                    type="button"
                    @click="stopInterface(iface)"
                    :disabled="iface.status === 'inactive'"
                    :class="[
                      'relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 transition-colors',
                      iface.status === 'inactive'
                        ? 'text-gray-400 dark:text-gray-600 cursor-not-allowed'
                        : 'text-error-600 dark:text-error-400 hover:bg-error-50 dark:hover:bg-error-900/20'
                    ]"
                    title="Stop Interface"
                  >
                    <StopIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </div>

                <!-- Restart Interface -->
                <div class="-ml-px flex w-0 flex-1">
                  <button
                    type="button"
                    @click="restartInterface(iface)"
                    class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-info-600 dark:text-info-400 hover:bg-info-50 dark:hover:bg-info-900/20 transition-colors"
                    title="Restart Interface"
                  >
                    <ArrowPathIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </div>

                <!-- Edit Interface -->
                <div class="-ml-px flex w-0 flex-1">
                  <button
                    type="button"
                    @click="openEditModal(iface)"
                    class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20 transition-colors"
                    title="Edit Interface"
                  >
                    <PencilIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </div>

                <!-- Delete Interface -->
                <div class="-ml-px flex w-0 flex-1">
                  <button
                    type="button"
                    @click="confirmDeleteInterface(iface)"
                    class="relative inline-flex w-0 flex-1 items-center justify-center rounded-br-lg border border-transparent py-4 text-error-600 dark:text-error-400 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors"
                    title="Delete Interface"
                  >
                    <TrashIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </div>
              </div>
            </div>
          </li>
        </ul>
      </div>

      <!-- Empty State -->
      <div v-else-if="!loading && !error && filteredInterfaces.length === 0" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <GlobeAltIcon class="mx-auto h-12 w-12 text-text-secondary" />
            <h3 class="mt-2 text-sm font-semibold text-text">No interfaces found</h3>
            <p class="mt-1 text-sm text-text-secondary">
              {{ filters.agent !== 'all' || filters.role !== 'all' || filters.status !== 'all' || filters.search
                ? 'Try adjusting your filters'
                : 'Get started by creating a new interface' }}
            </p>
          </div>
        </div>
      </div>
    </div>

  </div>

  <!-- Setup Wizard Component -->
  <InterfaceSetupWizard
    :open="wizardOpen"
    :agents="availableAgents"
    :existing-interfaces="interfaces"
    @close="wizardOpen = false"
    @complete="handleWizardComplete"
  />

  <!-- Expert Mode Component -->
  <InterfaceRoleModeModal
    :open="expertModeOpen"
    :agents="availableAgents"
    :existing-interfaces="interfaces"
    :initial-data="expertModalInitialData"
    @close="expertModeOpen = false; expertModalInitialData = {}"
    @submit="handleExpertModeSubmit"
  />

  <!-- Delete Confirmation Dialog -->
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
        <div class="fixed inset-0 bg-gray-500/75 dark:bg-gray-900/75 transition-opacity" />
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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
              <div class="sm:flex sm:items-start">
                <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-error-100 dark:bg-error-900/30 sm:mx-0 sm:h-10 sm:w-10">
                  <TrashIcon class="h-6 w-6 text-error-600 dark:text-error-400" aria-hidden="true" />
                </div>
                <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left">
                  <DialogTitle as="h3" class="text-base font-semibold leading-6 text-gray-900 dark:text-white">
                    Delete Interface
                  </DialogTitle>
                  <div class="mt-2">
                    <p v-if="!forceDeleteMode" class="text-sm text-gray-500 dark:text-gray-400">
                      Are you sure you want to delete the interface <strong class="text-gray-900 dark:text-white">{{ interfaceToDelete?.interface_name }}</strong>?
                      This will also remove it physically from the VPN server. This action cannot be undone.
                    </p>
                    <!-- Force delete mode -->
                    <div v-else class="space-y-3">
                      <div class="rounded-md bg-warning-50 dark:bg-warning-900/20 p-3">
                        <p class="text-sm text-warning-800 dark:text-warning-200">
                          {{ deleteErrorMessage }}
                        </p>
                      </div>
                      <p class="text-sm text-gray-500 dark:text-gray-400">
                        Do you want to <strong class="text-error-600 dark:text-error-400">force delete</strong> the interface
                        <strong class="text-gray-900 dark:text-white">{{ interfaceToDelete?.interface_name }}</strong>
                        from the database only? The config file on the server may need to be removed manually.
                      </p>
                    </div>
                  </div>
                </div>
              </div>
              <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
                <!-- Normal delete button -->
                <button
                  v-if="!forceDeleteMode"
                  type="button"
                  :disabled="deleting"
                  @click="deleteInterface(false)"
                  class="inline-flex w-full justify-center rounded-md bg-error-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-error-500 sm:ml-3 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  {{ deleting ? 'Deleting...' : 'Delete' }}
                </button>
                <!-- Force delete button -->
                <button
                  v-else
                  type="button"
                  :disabled="deleting"
                  @click="deleteInterface(true)"
                  class="inline-flex w-full justify-center rounded-md bg-error-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-error-500 sm:ml-3 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  {{ deleting ? 'Deleting...' : 'Force Delete from Database' }}
                </button>
                <button
                  type="button"
                  :disabled="deleting"
                  @click="cancelDelete"
                  class="mt-3 inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:mt-0 sm:w-auto"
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

  <!-- Delete Blocked Modal (when interface has peers/clients) -->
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
        <div class="fixed inset-0 bg-gray-500/75 dark:bg-gray-900/75 transition-opacity" />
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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
              <div class="sm:flex sm:items-start">
                <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-warning-100 dark:bg-warning-900/30 sm:mx-0 sm:h-10 sm:w-10">
                  <ExclamationTriangleIcon class="h-6 w-6 text-warning-600 dark:text-warning-400" aria-hidden="true" />
                </div>
                <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left">
                  <DialogTitle as="h3" class="text-base font-semibold leading-6 text-gray-900 dark:text-white">
                    Cannot Delete Interface
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="text-sm text-gray-500 dark:text-gray-400">
                      The interface <strong class="text-gray-900 dark:text-white">{{ interfaceToDelete?.interface_name }}</strong>
                      cannot be deleted because it has
                      <strong class="text-warning-600 dark:text-warning-400">{{ blockedInterfacePeerCount }} {{ blockedInterfacePeerCount === 1 ? 'peer' : 'peers' }}</strong>
                      configured.
                    </p>
                    <p class="mt-3 text-sm text-gray-500 dark:text-gray-400">
                      Please remove all peers from this interface before attempting to delete it.
                    </p>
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

  <!-- Whitelist Manager Modal -->
  <WhitelistManager
    :is-open="showWhitelistManager"
    :interface-id="selectedInterface?.id.toString() || ''"
    @close="showWhitelistManager = false"
    @updated="handleWhitelistUpdated"
  />
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { apiRequest } from '@/config/api.js'
import { useWebSocket } from '@/composables/useWebSocket.js'
import { useToast } from '@/composables/useToast.js'
import { Menu, MenuButton, MenuItem, MenuItems, Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot, Switch, SwitchGroup, SwitchLabel } from '@headlessui/vue'
import {
  GlobeAltIcon,
  CheckCircleIcon,
  UsersIcon,
  SignalIcon,
  PlusIcon,
  MagnifyingGlassIcon,
  ArrowPathIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ServerIcon,
  ComputerDesktopIcon,
  XCircleIcon,
  PlayIcon,
  StopIcon,
  PencilIcon,
  TrashIcon,
  EyeIcon,
  TableCellsIcon,
  Squares2X2Icon,
  ArrowsRightLeftIcon,
  ShareIcon,
  MapIcon,
  CircleStackIcon,
  CubeTransparentIcon,
  ShieldCheckIcon,
  ExclamationTriangleIcon,
} from '@heroicons/vue/24/outline'
import InterfaceSetupWizard from '@/components/interfaces/InterfaceSetupWizard.vue'
import InterfaceRoleModeModal from '@/components/interfaces/InterfaceRoleModeModal.vue'

const { showToast } = useToast()

// Interface data
interface WireGuardInterface {
  id: number
  agent_id: string
  interface_name: string
  interface_type?: string  // DEPRECATED: Use interface_role instead
  interface_role?: string
  interface_mode?: string
  listen_port: number | null
  public_key: string
  address: string[]
  dns: string[]
  mtu: number
  status: string
  peer_count: number
  connected_peers: number
  created_at: string
  updated_at: string
  autostart: boolean
  systemd_enabled: boolean
}

// Interface type configuration (can be modified later)
const interfaceTypes = [
  { value: 'server', label: 'Server', icon: ServerIcon, color: 'blue' },
  { value: 'client', label: 'Client', icon: ComputerDesktopIcon, color: 'green' },
  { value: 'routing', label: 'Routing', icon: ArrowPathIcon, color: 'purple' }
]

const interfaces = ref<WireGuardInterface[]>([])
const loading = ref(false)
const error = ref('')

// View mode (table or cards)
const viewMode = ref<'table' | 'cards'>('table')

const showWhitelistManager = ref(false)
const selectedInterface = ref<WireGuardInterface | null>(null)

// Sorting
const sortColumn = ref<string | null>(null)
const sortOrder = ref<'asc' | 'desc' | null>(null)

// Filters
const filters = ref({
  agent: 'all',
  role: 'all',
  status: 'all',
  search: ''
})

// Computed: Available agents for filter
const availableAgents = computed(() => {
  // Only include agents from visible interfaces (exclude overlay peer interfaces)
  const visibleInterfaces = interfaces.value.filter(i => i.interface_role !== 'overlay')
  const agents = new Set(visibleInterfaces.map(i => i.agent_id))
  return Array.from(agents).sort()
})

// Computed: Filtered interfaces
const filteredInterfaces = computed(() => {
  return interfaces.value.filter(iface => {
    // Hide overlay peer interfaces - these are managed inside their container interface (overlay_providers)
    // They exist only inside network namespaces and shouldn't be shown as separate interfaces
    if (iface.interface_role === 'overlay') {
      return false
    }

    // Agent filter
    if (filters.value.agent !== 'all' && iface.agent_id !== filters.value.agent) {
      return false
    }

    // Role filter
    if (filters.value.role !== 'all' && (iface.interface_role || iface.interface_type) !== filters.value.role) {
      return false
    }

    // Status filter
    if (filters.value.status !== 'all' && iface.status !== filters.value.status) {
      return false
    }

    // Search filter
    if (filters.value.search) {
      const search = filters.value.search.toLowerCase()
      return (
        iface.interface_name.toLowerCase().includes(search) ||
        iface.agent_id.toLowerCase().includes(search) ||
        iface.address.some(addr => addr.toLowerCase().includes(search))
      )
    }

    return true
  })
})

// Computed: Sorted and filtered interfaces
const sortedInterfaces = computed(() => {
  let sorted = [...filteredInterfaces.value]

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

      return 0
    })
  }

  return sorted
})

// Computed: Statistics
const stats = computed(() => {
  // Filter out overlay peer interfaces from stats (they are managed inside overlay_providers container)
  const visibleInterfaces = interfaces.value.filter(i => i.interface_role !== 'overlay')
  return {
    total: visibleInterfaces.length,
    active: visibleInterfaces.filter(i => i.status === 'active').length,
    totalPeers: visibleInterfaces.reduce((sum, i) => sum + i.peer_count, 0),
    connectedPeers: visibleInterfaces.reduce((sum, i) => sum + i.connected_peers, 0)
  }
})

// Sort function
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

// Modal State
const modalOpen = ref(false)
const modalMode = ref<'add' | 'edit'>('edit')
const editingInterface = ref<WireGuardInterface | null>(null)
const saving = ref(false)

// Wizard and Expert Mode State
const wizardOpen = ref(false)
const expertModeOpen = ref(false)
const expertModalInitialData = ref({})

const editForm = ref({
  agent_id: '',
  interface_name: '',
  interface_role: 'server',
  interface_mode: 'server',
  listen_port: null as number | null,
  ipv4Address: '',
  ipv6Address: '',
  dnsInput: '',
  mtu: 1420,
  status: 'active'
})

const validationErrors = ref({
  interface_name: '',
  listen_port: '',
  ipv4Address: '',
  ipv6Address: '',
  dnsInput: '',
  mtu: ''
})

// Validation functions
const validateInterfaceName = (name: string): string => {
  if (!name.trim()) return 'Interface name is required'
  if (!/^[a-zA-Z0-9_-]+$/.test(name)) return 'Only alphanumeric characters, hyphens and underscores allowed'
  if (name.length > 15) return 'Interface name must be 15 characters or less'
  return ''
}

const validateIPv4 = (ip: string): string => {
  if (!ip.trim()) return '' // Optional field
  // IPv4 with CIDR notation: xxx.xxx.xxx.xxx/xx
  const ipv4Regex = /^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\/(?:[0-9]|[1-2][0-9]|3[0-2])$/
  if (!ipv4Regex.test(ip.trim())) return 'Invalid IPv4 address with CIDR (e.g., 10.8.0.1/24)'
  return ''
}

const validateIPv6 = (ip: string): string => {
  if (!ip.trim()) return '' // Optional field
  // Basic IPv6 with CIDR notation validation
  const ipv6Regex = /^([0-9a-fA-F]{0,4}:){2,7}[0-9a-fA-F]{0,4}\/(?:[0-9]|[1-9][0-9]|1[0-1][0-9]|12[0-8])$/
  if (!ipv6Regex.test(ip.trim())) return 'Invalid IPv6 address with CIDR (e.g., fd00::1/64)'
  return ''
}

const validatePort = (port: number | null): string => {
  if (port === null || port === undefined) return '' // Optional field
  if (port < 1 || port > 65535) return 'Port must be between 1 and 65535'
  return ''
}

const validateMTU = (mtu: number): string => {
  if (mtu < 1280 || mtu > 9000) return 'MTU must be between 1280 and 9000'
  return ''
}

const validateDNS = (dns: string): string => {
  if (!dns.trim()) return '' // Optional field
  const dnsServers = dns.split(',').map(s => s.trim()).filter(s => s)
  const ipv4Regex = /^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$/
  const ipv6Regex = /^([0-9a-fA-F]{0,4}:){2,7}[0-9a-fA-F]{0,4}$/

  for (const server of dnsServers) {
    if (!ipv4Regex.test(server) && !ipv6Regex.test(server)) {
      return `Invalid DNS server: ${server}`
    }
  }
  return ''
}

const validateForm = (): boolean => {
  validationErrors.value = {
    interface_name: validateInterfaceName(editForm.value.interface_name),
    listen_port: validatePort(editForm.value.listen_port),
    ipv4Address: validateIPv4(editForm.value.ipv4Address),
    ipv6Address: validateIPv6(editForm.value.ipv6Address),
    dnsInput: validateDNS(editForm.value.dnsInput),
    mtu: validateMTU(editForm.value.mtu)
  }

  // Check if at least one IP address is provided
  if (!editForm.value.ipv4Address.trim() && !editForm.value.ipv6Address.trim()) {
    validationErrors.value.ipv4Address = 'At least one IP address (IPv4 or IPv6) is required'
    validationErrors.value.ipv6Address = 'At least one IP address (IPv4 or IPv6) is required'
  }

  return !Object.values(validationErrors.value).some(error => error !== '')
}

// Open modal for adding new interface
const openAddModal = () => {
  modalMode.value = 'add'
  editingInterface.value = null
  editForm.value = {
    agent_id: availableAgents.value[0] || '',
    interface_name: '',
    interface_role: 'server',
    interface_mode: 'server',
    listen_port: 51820,
    ipv4Address: '',
    ipv6Address: '',
    dnsInput: '1.1.1.1, 8.8.8.8',
    mtu: 1420,
    status: 'active'
  }
  validationErrors.value = {
    interface_name: '',
    listen_port: '',
    ipv4Address: '',
    ipv6Address: '',
    dnsInput: '',
    mtu: ''
  }
  modalOpen.value = true
}

// Open Expert Modal for editing existing interface
const openEditModal = (iface: WireGuardInterface) => {
  editingInterface.value = iface

  // Separate IPv4 and IPv6 addresses (handle null/undefined address array)
  const addressArray = iface.address || []
  const ipv4 = addressArray.find(addr => addr.includes('.')) || ''
  const ipv6 = addressArray.find(addr => addr.includes(':')) || ''

  // Handle null/undefined dns array
  const dnsArray = iface.dns || []

  // Prepare initial data for Expert Modal
  // Set initialData FIRST, then open the modal to ensure data is available when watch triggers
  expertModalInitialData.value = {
    agentId: iface.agent_id || '',
    interfaceName: iface.interface_name || '',
    role: iface.interface_role || iface.interface_type || 'server',
    mode: iface.interface_mode || 'server',
    listenPort: iface.listen_port ?? 51820,
    address: ipv4,
    ipv6Address: ipv6,
    dns: dnsArray.join(', '),
    mtu: iface.mtu || 1420,
    natConfig: {
      enableIPv4NAT: true,
      enableIPv6NAT: false
    }
  }

  // Log for debugging
  console.log('[InterfacesView] Opening edit modal with data:', expertModalInitialData.value)

  expertModeOpen.value = true
}

// Close modal
const closeModal = () => {
  modalOpen.value = false
  editingInterface.value = null
  editForm.value = {
    agent_id: '',
    interface_name: '',
    interface_role: 'server',
    interface_mode: 'server',
    listen_port: null,
    ipv4Address: '',
    ipv6Address: '',
    dnsInput: '',
    mtu: 1420,
    status: 'active'
  }
  validationErrors.value = {
    interface_name: '',
    listen_port: '',
    ipv4Address: '',
    ipv6Address: '',
    dnsInput: '',
    mtu: ''
  }
}

// Open Setup Wizard
const openSetupWizard = () => {
  wizardOpen.value = true
}

// Open Expert Mode
const openExpertMode = () => {
  // Reset to empty initial data for creating new interface
  expertModalInitialData.value = {}
  editingInterface.value = null
  expertModeOpen.value = true
}

// Handle wizard completion
const handleWizardComplete = async (config: any) => {
  wizardOpen.value = false

  try {
    // Import the interfacesApi
    const { createInterface } = await import('@/services/interfacesApi.js')

    // Create the interface via API
    await createInterface(config)

    // Show success toast
    showToast('Interface created successfully', 'success')

    // Reload interfaces
    await loadInterfaces()
  } catch (err: any) {
    console.error('Failed to create interface:', err)
    showToast(`Failed to create interface: ${err.message || 'Unknown error'}`, 'error')
  }
}

// Handle expert mode submission (create or update)
const handleExpertModeSubmit = async (config: any) => {
  expertModeOpen.value = false

  try {
    // Import the interfacesApi
    const { createInterface, updateInterface } = await import('@/services/interfacesApi.js')

    // Check if we're editing an existing interface
    if (editingInterface.value) {
      // Update existing interface
      await updateInterface(editingInterface.value.id, config)
      showToast('Interface updated successfully', 'success')
      editingInterface.value = null
    } else {
      // Create new interface
      await createInterface(config)
      showToast('Interface created successfully', 'success')
    }

    // Reset initial data
    expertModalInitialData.value = {}

    // Reload interfaces
    await loadInterfaces()
  } catch (err: any) {
    console.error('Failed to save interface:', err)
    showToast(`Failed to save interface: ${err.message || 'Unknown error'}`, 'error')
  }
}

// Save interface (add or edit)
const saveInterface = async () => {
  // Validate form before saving
  if (!validateForm()) {
    return
  }

  saving.value = true
  try {
    // Combine IPv4 and IPv6 addresses into array
    const addresses = []
    if (editForm.value.ipv4Address.trim()) {
      addresses.push(editForm.value.ipv4Address.trim())
    }
    if (editForm.value.ipv6Address.trim()) {
      addresses.push(editForm.value.ipv6Address.trim())
    }

    const payload = {
      agent_id: editForm.value.agent_id,
      interface_name: editForm.value.interface_name,
      interface_role: editForm.value.interface_role,
      interface_mode: editForm.value.interface_mode,
      listen_port: editForm.value.listen_port,
      address: addresses,
      dns: editForm.value.dnsInput.split(',').map(s => s.trim()).filter(s => s),
      mtu: editForm.value.mtu,
      status: editForm.value.status
    }

    if (modalMode.value === 'add') {
      // Create new interface
      await apiRequest('/api/v1/interfaces', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json'
        },
        body: JSON.stringify(payload)
      })
    } else {
      // Update existing interface
      await apiRequest(`/api/v1/interfaces/${editingInterface.value!.id}`, {
        method: 'PUT',
        headers: {
          'Content-Type': 'application/json'
        },
        body: JSON.stringify(payload)
      })
    }

    // Reload interfaces
    await loadInterfaces()
    closeModal()
  } catch (err: any) {
    console.error(`Failed to ${modalMode.value} interface:`, err)
    alert(`Failed to ${modalMode.value} interface: ` + (err.message || 'Unknown error'))
  } finally {
    saving.value = false
  }
}

// Interface Actions
const startInterface = async (iface: WireGuardInterface) => {
  if (iface.status === 'active') return

  try {
    await apiRequest(`/api/v1/interfaces/${iface.id}/start`, {
      method: 'POST'
    })
    await loadInterfaces()
    showToast(`Interface ${iface.interface_name} started successfully`, 'success')
  } catch (err: any) {
    console.error('Failed to start interface:', err)
    showToast(`Failed to start ${iface.interface_name}: ${err.message || 'Unknown error'}`, 'error')
  }
}

const stopInterface = async (iface: WireGuardInterface) => {
  if (iface.status === 'inactive') return

  try {
    await apiRequest(`/api/v1/interfaces/${iface.id}/stop`, {
      method: 'POST'
    })
    await loadInterfaces()
    showToast(`Interface ${iface.interface_name} stopped successfully`, 'success')
  } catch (err: any) {
    console.error('Failed to stop interface:', err)
    showToast(`Failed to stop ${iface.interface_name}: ${err.message || 'Unknown error'}`, 'error')
  }
}

const restartInterface = async (iface: WireGuardInterface) => {
  try {
    await apiRequest(`/api/v1/interfaces/${iface.id}/restart`, {
      method: 'POST'
    })
    await loadInterfaces()
    showToast(`Interface ${iface.interface_name} restarted successfully`, 'success')
  } catch (err: any) {
    console.error('Failed to restart interface:', err)
    showToast(`Failed to restart ${iface.interface_name}: ${err.message || 'Unknown error'}`, 'error')
  }
}

// Delete interface confirmation
const deleteConfirmOpen = ref(false)
const interfaceToDelete = ref<WireGuardInterface | null>(null)
const deleting = ref(false)
const forceDeleteMode = ref(false)
const deleteErrorMessage = ref('')

// Block delete modal (when interface has peers/clients)
const deleteBlockedModalOpen = ref(false)
const blockedInterfacePeerCount = ref(0)

// Autostart toggle state
const autostartLoading = ref<Record<number, boolean>>({})

// Toggle autostart for an interface
const toggleAutostart = async (iface: WireGuardInterface) => {
  const newAutostart = !iface.autostart
  autostartLoading.value[iface.id] = true

  try {
    await apiRequest(`/api/v1/interfaces/${iface.id}/autostart`, {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({ autostart: newAutostart })
    })

    // Update local state
    iface.autostart = newAutostart

    const roleText = iface.interface_role === 'overlay_providers' ? 'namespace peers' : 'interface'
    showToast(
      `Autostart ${newAutostart ? 'enabled' : 'disabled'} for ${iface.interface_name} ${roleText}`,
      'success'
    )
  } catch (err: any) {
    console.error('Failed to toggle autostart:', err)
    showToast(`Failed to toggle autostart: ${err.message || 'Unknown error'}`, 'error')
  } finally {
    autostartLoading.value[iface.id] = false
  }
}

const confirmDeleteInterface = (iface: WireGuardInterface) => {
  // Check if interface has peers/clients - block deletion if so
  if (iface.peer_count > 0) {
    interfaceToDelete.value = iface
    blockedInterfacePeerCount.value = iface.peer_count
    deleteBlockedModalOpen.value = true
    return
  }

  // No peers - allow deletion
  interfaceToDelete.value = iface
  deleteConfirmOpen.value = true
  forceDeleteMode.value = false
  deleteErrorMessage.value = ''
}

const closeDeleteBlockedModal = () => {
  deleteBlockedModalOpen.value = false
  interfaceToDelete.value = null
  blockedInterfacePeerCount.value = 0
}

const cancelDelete = () => {
  deleteConfirmOpen.value = false
  interfaceToDelete.value = null
  forceDeleteMode.value = false
  deleteErrorMessage.value = ''
}

const deleteInterface = async (force: boolean = false) => {
  if (!interfaceToDelete.value) return

  deleting.value = true
  deleteErrorMessage.value = ''
  try {
    const url = force
      ? `/api/v1/interfaces/${interfaceToDelete.value.id}?force=true`
      : `/api/v1/interfaces/${interfaceToDelete.value.id}`
    await apiRequest(url, {
      method: 'DELETE'
    })
    await loadInterfaces()
    showToast(`Interface ${interfaceToDelete.value.interface_name} deleted successfully`, 'success')
    deleteConfirmOpen.value = false
    interfaceToDelete.value = null
    forceDeleteMode.value = false
  } catch (err: any) {
    console.error('Failed to delete interface:', err)
    const errorMsg = err.message || 'Unknown error'
    deleteErrorMessage.value = errorMsg
    // If error suggests using force, enable force mode
    if (errorMsg.includes('force=true') || errorMsg.includes('Agent not found') || errorMsg.includes('not connected')) {
      forceDeleteMode.value = true
    } else {
      showToast(`Failed to delete interface: ${errorMsg}`, 'error')
    }
  } finally {
    deleting.value = false
  }
}

const handleWhitelistUpdated = () => {
  showToast('Whitelist/blacklist updated successfully', 'success')
}

// Load interfaces from API
const loadInterfaces = async () => {
  loading.value = true
  error.value = ''

  try {
    const data = await apiRequest('/api/v1/interfaces')
    // API returns array directly (not wrapped in object)
    interfaces.value = Array.isArray(data) ? data : (data.interfaces || [])
  } catch (err: any) {
    error.value = err.message || 'Failed to load interfaces'
    console.error('Failed to load interfaces:', err)
  } finally {
    loading.value = false
  }
}

// WebSocket setup for real-time updates
const { connected, connect, disconnect, on } = useWebSocket()

// Handle interface status updates from WebSocket
const handleInterfaceStatusUpdate = (data: any) => {
  console.log('[InterfacesView] Received interface status update:', data)

  // Find and update the interface in the list
  const iface = interfaces.value.find(
    i => i.interface_name === data.interface_name && i.agent_id === data.agent_id
  )

  if (iface) {
    console.log(`[InterfacesView] Updating ${iface.interface_name} status: ${iface.status} -> ${data.status}`)
    iface.status = data.status
  } else {
    // Interface not found - reload full list
    console.log('[InterfacesView] Interface not found locally - reloading full list')
    loadInterfaces()
  }
}

// Helper functions for badge styling (Card View)
const getStatusBadge = (status: string) => {
  switch (status?.toLowerCase()) {
    case 'active':
      return 'bg-success-500/10 text-success-600 dark:text-success-400 ring-success-500/20'
    case 'inactive':
      return 'bg-error-500/10 text-error-600 dark:text-error-400 ring-error-500/20'
    case 'pending':
      return 'bg-warning-500/10 text-warning-600 dark:text-warning-400 ring-warning-500/20'
    default:
      return 'bg-gray-500/10 text-gray-600 dark:text-gray-400 ring-gray-500/20'
  }
}

const getInterfaceTypeBadge = (type: string) => {
  switch (type?.toLowerCase()) {
    case 'server':
      return 'bg-info-500/10 text-info-600 dark:text-info-400 ring-info-500/20'
    case 'client':
      return 'bg-success-500/10 text-success-600 dark:text-success-400 ring-success-500/20'
    case 'routing':
      return 'bg-secondary-500/10 text-secondary-600 dark:text-secondary-400 ring-secondary-500/20'
    default:
      return 'bg-gray-500/10 text-gray-600 dark:text-gray-400 ring-gray-500/20'
  }
}

// Get Role+Mode explanation for edit modal
const getRoleModeExplanation = (role: string, mode: string): string => {
  const combinations: Record<string, Record<string, string>> = {
    server: {
      server: 'VPN Server listening for client connections. NAT enabled for internet routing.',
      client: 'VPN Client connecting to remote server. NAT enabled for internet access.',
      hybrid: 'VPN Server accepting connections and connecting to peers. NAT enabled for internet routing.'
    },
    routing: {
      server: 'Site-to-site router listening for connections. No NAT - preserves source IPs.',
      client: 'Site-to-site router connecting to remote site. No NAT - transparent routing.',
      hybrid: 'Site-to-site router with bidirectional connectivity. No NAT - network bridging.'
    },
    overlay: {
      server: 'Mesh node listening for peer connections. No NAT - pure peer forwarding.',
      client: 'Mesh exit node connecting to peers. NAT enabled as internet gateway.',
      hybrid: 'Mesh node with full connectivity. No NAT - equal peer in network.'
    }
  }

  return combinations[role]?.[mode] || 'Select role and mode combination for description'
}

// Helper functions for table display
const getRoleIcon = (iface: WireGuardInterface) => {
  const role = iface.interface_role || iface.interface_type || 'server'
  switch (role.toLowerCase()) {
    case 'server':
      return ServerIcon
    case 'routing':
      return MapIcon  // Map icon - perfect for network routing
    case 'overlay':
      return ShareIcon  // Network sharing/mesh icon
    case 'overlay_providers':
      return GlobeAltIcon  // Globe icon for VPN exit points
    case 'overlay_clients':
      return ShieldCheckIcon  // Shield icon for protected client connections
    default:
      return GlobeAltIcon
  }
}

const getRoleIconColor = (iface: WireGuardInterface) => {
  const role = iface.interface_role || iface.interface_type || 'server'
  switch (role.toLowerCase()) {
    case 'server':
      return 'text-info-600 dark:text-info-400'
    case 'routing':
      return 'text-secondary-600 dark:text-secondary-400'
    case 'overlay':
      return 'text-success-600 dark:text-success-400'
    case 'overlay_providers':
      return 'text-warning-600 dark:text-warning-400'
    case 'overlay_clients':
      return 'text-success-600 dark:text-success-400'  // Green for protected connections
    default:
      return 'text-gray-600 dark:text-gray-400'
  }
}

const getRoleBadgeClass = (iface: WireGuardInterface) => {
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
      return 'bg-gray-50 text-gray-700 ring-gray-600/20 dark:bg-gray-900/20 dark:text-gray-400 dark:ring-gray-400/30'
  }
}

const getRoleDisplay = (iface: WireGuardInterface) => {
  const role = iface.interface_role || iface.interface_type || 'server'
  if (role.toLowerCase() === 'overlay_providers') {
    return 'Overlay\nProviders'
  }
  if (role.toLowerCase() === 'overlay_clients') {
    return 'Overlay\nClients'
  }
  return role.charAt(0).toUpperCase() + role.slice(1)
}

const getModeBadgeClass = (iface: WireGuardInterface) => {
  const mode = iface.interface_mode || 'server'
  switch (mode.toLowerCase()) {
    case 'server':
      return 'bg-secondary-50 text-secondary-700 ring-secondary-600/20 dark:bg-secondary-900/20 dark:text-secondary-400 dark:ring-secondary-400/30'
    case 'client':
      return 'bg-secondary-50 text-secondary-700 ring-secondary-600/20 dark:bg-secondary-900/20 dark:text-secondary-400 dark:ring-secondary-400/30'
    case 'hybrid':
      return 'bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-900/20 dark:text-warning-400 dark:ring-warning-400/30'
    default:
      return 'bg-gray-50 text-gray-700 ring-gray-600/20 dark:bg-gray-900/20 dark:text-gray-400 dark:ring-gray-400/30'
  }
}

const getModeDisplay = (iface: WireGuardInterface) => {
  const mode = iface.interface_mode || 'server'
  return mode.charAt(0).toUpperCase() + mode.slice(1)
}

// Lifecycle hooks
let unsubscribeWebSocket: (() => void) | null = null

// Auto-refresh interval (30 seconds)
const AUTO_REFRESH_INTERVAL = 30000
let refreshIntervalId: ReturnType<typeof setInterval> | null = null

onMounted(async () => {
  loadInterfaces()

  // Listen for interface status updates (WebSocket managed globally by App.vue)
  unsubscribeWebSocket = on('interface_status_update', handleInterfaceStatusUpdate)

  // Start auto-refresh interval
  refreshIntervalId = setInterval(() => {
    loadInterfaces()
  }, AUTO_REFRESH_INTERVAL)
})

onUnmounted(() => {
  if (unsubscribeWebSocket) {
    unsubscribeWebSocket()
  }

  // Clear auto-refresh interval
  if (refreshIntervalId) {
    clearInterval(refreshIntervalId)
    refreshIntervalId = null
  }
})
</script>

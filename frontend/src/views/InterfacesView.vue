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
                  Network Interfaces
                </h1>
                <p class="text-sm text-text-secondary">
                  Manage WireGuard VPN interfaces and peer configurations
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
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-4 py-2 text-sm text-text']"
                      >
                        <svg class="mr-3 h-5 w-5 text-text-secondary" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                          <path stroke-linecap="round" stroke-linejoin="round" d="M9.594 3.94c.09-.542.56-.94 1.11-.94h2.593c.55 0 1.02.398 1.11.94l.213 1.281c.063.374.313.686.645.87.074.04.147.083.22.127.324.196.72.257 1.075.124l1.217-.456a1.125 1.125 0 011.37.49l1.296 2.247a1.125 1.125 0 01-.26 1.431l-1.003.827c-.293.24-.438.613-.431.992a6.759 6.759 0 010 .255c-.007.378.138.75.43.99l1.005.828c.424.35.534.954.26 1.43l-1.298 2.247a1.125 1.125 0 01-1.369.491l-1.217-.456c-.355-.133-.75-.072-1.076.124a6.57 6.57 0 01-.22.128c-.331.183-.581.495-.644.869l-.213 1.28c-.09.543-.56.941-1.11.941h-2.594c-.55 0-1.02-.398-1.11-.94l-.213-1.281c-.062-.374-.312-.686-.644-.87a6.52 6.52 0 01-.22-.127c-.325-.196-.72-.257-1.076-.124l-1.217.456a1.125 1.125 0 01-1.369-.49l-1.297-2.247a1.125 1.125 0 01.26-1.431l1.004-.827c.292-.24.437-.613.43-.992a6.932 6.932 0 010-.255c.007-.378-.138-.75-.43-.99l-1.004-.828a1.125 1.125 0 01-.26-1.43l1.297-2.247a1.125 1.125 0 011.37-.491l1.216.456c.356.133.751.072 1.076-.124.072-.044.146-.087.22-.128.332-.183.582-.495.644-.869l.214-1.281z" />
                          <path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                        </svg>
                        <div class="flex flex-col items-start">
                          <span class="font-medium">Setup Wizard</span>
                          <span class="text-xs text-text-secondary">Guided configuration</span>
                        </div>
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="openExpertMode"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-4 py-2 text-sm text-text']"
                      >
                        <svg class="mr-3 h-5 w-5 text-text-secondary" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                          <path stroke-linecap="round" stroke-linejoin="round" d="M17.25 6.75L22.5 12l-5.25 5.25m-10.5 0L1.5 12l5.25-5.25m7.5-3l-4.5 16.5" />
                        </svg>
                        <div class="flex flex-col items-start">
                          <span class="font-medium">Expert Mode</span>
                          <span class="text-xs text-text-secondary">Advanced configuration</span>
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

        <!-- Total Peers -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Peers</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.totalPeers }}</p>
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

        <!-- Connected Peers -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Connected Peers</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.connectedPeers }}</p>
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

          <!-- Role Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
              {{ filters.role !== 'all' ? (filters.role.charAt(0).toUpperCase() + filters.role.slice(1)) : 'All Roles' }}
              <ChevronDownIcon class="-mr-1 size-5 text-text-secondary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-border rounded-md bg-surface border border-border">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.role = 'all'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <GlobeAltIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      All Roles
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.role = 'server'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ServerIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      Server
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.role = 'routing'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <MapIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      Routing
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.role = 'overlay'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ShareIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      Overlay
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
              <ChevronDownIcon class="-mr-1 size-5 text-text-secondary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-border rounded-md bg-surface border border-border">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'all'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <CheckCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      All Status
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'active'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <CheckCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      Active
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'inactive'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <XCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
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
                  <button @click="sortBy('peer_count')" class="group inline-flex">
                    Connections
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                      <ChevronDownIcon v-if="sortColumn === 'peer_count' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'peer_count' && sortOrder === 'asc'" class="h-5 w-5" />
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
                <th scope="col" class="px-6 py-3 text-center text-xs font-medium text-text-secondary uppercase tracking-wider">
                  Autostart
                </th>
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
                <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">
                  Actions
                </th>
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
                  <td class="whitespace-nowrap px-3 py-3 text-xs text-text">
                    <div class="flex flex-col items-start gap-1">
                      <div class="flex items-center gap-1.5">
                        <component :is="getRoleIcon(cluster.master)" class="h-4 w-4 flex-shrink-0" :class="getRoleIconColor(cluster.master)" />
                        <span class="text-xs font-medium text-text">{{ cluster.master.interface_name }}</span>
                      </div>
                      <TwinChipMenu v-if="twinFor('wireguard', cluster.master.id)" :link="twinFor('wireguard', cluster.master.id)"
                        @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                    </div>
                  </td>
                  <td class="whitespace-nowrap py-3 pl-3 pr-2 text-xs font-medium text-text">
                    {{ cluster.master.agent_id }}
                  </td>
                  <td class="whitespace-nowrap px-3 py-3 text-xs text-text">
                    <div class="flex items-center gap-1.5">
                      <span class="inline-flex items-center rounded-md px-1.5 py-0.5 text-[11px] font-medium ring-1 ring-inset whitespace-pre-line text-center leading-tight" :class="getRoleBadgeClass(cluster.master)">
                        {{ getRoleDisplay(cluster.master) }}
                      </span>
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-3 text-xs text-text">
                    {{ cluster.master.listen_port || 'N/A' }}
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                    <span class="inline-flex items-center gap-x-1.5">
                      <span class="font-medium text-text">{{ cluster.master.connected_peers }}</span>
                      <span class="text-text-secondary">/</span>
                      <span>{{ cluster.master.peer_count }}</span>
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
                  <!-- Autostart Toggle -->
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
                  <!-- Mode (WireGuard-specific) -->
                  <td class="whitespace-nowrap px-3 py-3 text-xs text-text">
                    <span class="inline-flex items-center rounded-md px-1.5 py-0.5 text-[11px] font-medium ring-1 ring-inset" :class="getModeBadgeClass(cluster.master)">
                      {{ getModeDisplay(cluster.master) }}
                    </span>
                  </td>
                  <!-- Address (WireGuard-specific) -->
                  <td class="px-3 py-3 text-xs text-text">
                    <div class="flex flex-col gap-0.5" :title="cluster.master.address?.join(', ')">
                      <div v-for="(addr, idx) in cluster.master.address" :key="idx" :class="idx > 0 ? 'text-[11px] text-text-secondary' : ''">
                        {{ truncateIP(addr) }}
                      </div>
                      <div v-if="!cluster.master.address?.length">N/A</div>
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <div class="flex items-center gap-0.5">
                      <!-- Start Button -->
                      <AppTooltip text="Start Interface">
                        <button type="button"
                          @click="startInterface(cluster.master)"
                          :disabled="cluster.master.status === 'active'"
                          :class="[
                            'p-1 rounded-md transition-colors',
                            cluster.master.status === 'active'
                              ? 'text-text-muted cursor-not-allowed'
                              : 'text-success-600 hover:bg-success-50 dark:text-success-400 dark:hover:bg-success-900/20'
                          ]">
                          <PlayIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <!-- Stop Button -->
                      <AppTooltip text="Stop Interface">
                        <button type="button"
                          @click="stopInterface(cluster.master)"
                          :disabled="cluster.master.status === 'inactive'"
                          :class="[
                            'p-1 rounded-md transition-colors',
                            cluster.master.status === 'inactive'
                              ? 'text-text-muted cursor-not-allowed'
                              : 'text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20'
                          ]">
                          <StopIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <!-- Restart Button -->
                      <AppTooltip text="Restart Interface">
                        <button type="button"
                          @click="restartInterface(cluster.master)"
                          class="p-1 rounded-md text-info-600 hover:bg-info-50 dark:text-info-400 dark:hover:bg-info-900/20 transition-colors">
                          <ArrowPathIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <!-- Exit Pool Button (only for overlay_clients) -->
                      <AppTooltip text="Manage Exit Pool">
                        <button v-if="cluster.master.interface_role === 'overlay_clients'"
                          type="button"
                          @click="viewInterfaceDetails(cluster.master)"
                          class="p-1 rounded-md text-warning-600 hover:bg-warning-50 dark:text-warning-400 dark:hover:bg-warning-900/20 transition-colors">
                          <EyeIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <!-- Edit Button -->
                      <AppTooltip text="Edit Interface">
                        <button type="button"
                          @click="openEditModal(cluster.master)"
                          class="p-1 rounded-md text-primary-600 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20 transition-colors">
                          <PencilIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <!-- Delete Button -->
                      <AppTooltip text="Delete Interface">
                        <button type="button"
                          @click="confirmDeleteInterface(cluster.master)"
                          class="p-1 rounded-md text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20 transition-colors">
                          <TrashIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                    </div>
                  </td>
                </tr>

                <!-- TWIN ROWS -->
                <template v-if="cluster.twins.length > 0 && !isCollapsed(cluster.key)">
                  <tr v-for="(twin, twinIdx) in cluster.twins" :key="`wg-twin-${twin.id}`" class="hover:bg-surface-hover bg-surface-secondary/40">
                    <td class="w-6 py-4 pl-1 pr-0 whitespace-nowrap text-border-secondary align-top">
                      <TwinClusterConnector :variant="twinIdx === cluster.twins.length - 1 ? 'elbow-last' : 'elbow-mid'" class="text-border-secondary" />
                    </td>
                    <td class="whitespace-nowrap px-3 py-3 text-xs text-text">
                      <div class="flex flex-col items-start gap-1">
                        <div class="flex items-center gap-1.5">
                          <component :is="getRoleIcon(twin)" class="h-4 w-4 flex-shrink-0" :class="getRoleIconColor(twin)" />
                          <span class="text-xs font-medium text-text">{{ twin.interface_name }}</span>
                        </div>
                        <TwinChipMenu v-if="twinFor('wireguard', twin.id)" :link="twinFor('wireguard', twin.id)"
                          @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                      </div>
                    </td>
                    <td class="whitespace-nowrap py-3 pl-3 pr-2 text-xs font-medium text-text">
                      {{ twin.agent_id }}
                    </td>
                    <td class="whitespace-nowrap px-3 py-3 text-xs text-text">
                      <span class="inline-flex items-center rounded-md px-1.5 py-0.5 text-[11px] font-medium ring-1 ring-inset whitespace-pre-line text-center leading-tight" :class="getRoleBadgeClass(twin)">{{ getRoleDisplay(twin) }}</span>
                    </td>
                    <td class="whitespace-nowrap px-3 py-3 text-xs text-text">{{ twin.listen_port || 'N/A' }}</td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                      <span class="inline-flex items-center gap-x-1.5">
                        <span class="font-medium">{{ twin.connected_peers }}</span>
                        <span class="text-text-secondary">/</span>
                        <span>{{ twin.peer_count }}</span>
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
                          <Switch
                            :model-value="twin.autostart"
                            @update:model-value="toggleAutostart(twin)"
                            :disabled="autostartLoading[twin.id]"
                            :class="[twin.autostart ? 'bg-primary-600' : 'bg-surface-tertiary', autostartLoading[twin.id] ? 'opacity-50 cursor-wait' : 'cursor-pointer', 'relative inline-flex h-6 w-11 flex-shrink-0 rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2 dark:focus:ring-offset-surface']"
                          >
                            <span class="sr-only">Autostart {{ twin.autostart ? 'enabled' : 'disabled' }}</span>
                            <span :class="[twin.autostart ? 'translate-x-5' : 'translate-x-0', 'pointer-events-none relative inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                          </Switch>
                        </div>
                      </SwitchGroup>
                    </td>
                    <!-- Mode (WireGuard-specific) -->
                    <td class="whitespace-nowrap px-3 py-3 text-xs text-text">
                      <span class="inline-flex items-center rounded-md px-1.5 py-0.5 text-[11px] font-medium ring-1 ring-inset" :class="getModeBadgeClass(twin)">{{ getModeDisplay(twin) }}</span>
                    </td>
                    <!-- Address (WireGuard-specific) -->
                    <td class="px-3 py-3 text-xs text-text">
                      <div class="flex flex-col gap-0.5" :title="twin.address?.join(', ')">
                        <div v-for="(addr, idx) in twin.address" :key="idx" :class="idx > 0 ? 'text-[11px] text-text-secondary' : ''">{{ truncateIP(addr) }}</div>
                        <div v-if="!twin.address?.length">N/A</div>
                      </div>
                    </td>
                    <td class="whitespace-nowrap px-3 py-4 text-sm">
                      <div class="flex items-center gap-0.5">
                        <AppTooltip text="Start Interface">
                          <button type="button" @click="startInterface(twin)" :disabled="twin.status === 'active'" :class="['p-1 rounded-md transition-colors', twin.status === 'active' ? 'text-text-muted cursor-not-allowed' : 'text-success-600 hover:bg-success-50 dark:text-success-400 dark:hover:bg-success-900/20']">
                            <PlayIcon class="h-5 w-5" />
                          </button>
                        </AppTooltip>
                        <AppTooltip text="Stop Interface">
                          <button type="button" @click="stopInterface(twin)" :disabled="twin.status === 'inactive'" :class="['p-1 rounded-md transition-colors', twin.status === 'inactive' ? 'text-text-muted cursor-not-allowed' : 'text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20']">
                            <StopIcon class="h-5 w-5" />
                          </button>
                        </AppTooltip>
                        <AppTooltip text="Restart Interface">
                          <button type="button" @click="restartInterface(twin)" class="p-1 rounded-md text-info-600 hover:bg-info-50 dark:text-info-400 dark:hover:bg-info-900/20 transition-colors">
                            <ArrowPathIcon class="h-5 w-5" />
                          </button>
                        </AppTooltip>
                        <AppTooltip text="Edit Interface">
                          <button type="button" @click="openEditModal(twin)" class="p-1 rounded-md text-primary-600 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20 transition-colors">
                            <PencilIcon class="h-5 w-5" />
                          </button>
                        </AppTooltip>
                        <AppTooltip text="Delete Interface">
                          <button type="button" @click="confirmDeleteInterface(twin)" class="p-1 rounded-md text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20 transition-colors">
                            <TrashIcon class="h-5 w-5" />
                          </button>
                        </AppTooltip>
                      </div>
                    </td>
                  </tr>
                </template>
              </template>
              </tbody>
            </table>
          </div>
          <!-- Table Footer -->
          <div class="px-6 py-4 border-t border-border flex items-center justify-between">
            <p class="text-sm text-text-secondary">
              Showing {{ filteredInterfaces.length }} of {{ interfaces.length }} interface(s)
            </p>
          </div>
        </div>
      </div>

      <!-- Card View -->
      <div v-else-if="viewMode === 'cards' && filteredInterfaces.length > 0" class="mt-8 pb-12">
        <!-- Outer loop over clusters. Master card renders normally; twin cards
             indent with a left border + elbow connector. -->
        <template v-for="cluster in tableClusters" :key="`cg-${cluster.key}`">
          <!-- Master card (or standalone) -->
          <ul role="list" class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 mb-0">
            <li class="col-span-1 flex flex-col divide-y divide-border/20 card text-center hover:shadow-md transition-all">
              <div class="flex flex-1 flex-col p-6">
                <div class="mx-auto h-16 w-16 flex-shrink-0 rounded-full bg-primary-600 flex items-center justify-center ring-2 ring-border/10">
                  <GlobeAltIcon class="h-8 w-8 text-white" />
                </div>
                <h3 class="mt-6 text-sm font-semibold text-text flex items-center justify-center gap-1.5">
                  {{ cluster.master.interface_name }}
                </h3>
                <div v-if="twinFor('wireguard', cluster.master.id)" class="mt-1 flex min-w-0 justify-center">
                  <TwinChipMenu :link="twinFor('wireguard', cluster.master.id)"
                    @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                </div>
                <dl class="mt-1 flex grow flex-col justify-between">
                  <dt class="sr-only">Agent</dt>
                  <dd class="text-xs text-text-secondary flex items-center justify-center space-x-1">
                    <ServerIcon class="h-3 w-3" />
                    <span>{{ cluster.master.agent_id }}</span>
                  </dd>
                  <dt class="sr-only">Type</dt>
                  <dd class="mt-3">
                    <span :class="getInterfaceTypeBadge(cluster.master.interface_type)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">
                      {{ cluster.master.interface_type }}
                    </span>
                  </dd>
                  <dd class="mt-3 flex justify-center items-center gap-2 flex-wrap">
                    <span :class="getStatusBadge(cluster.master.status)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">
                      {{ cluster.master.status }}
                    </span>
                    <span class="inline-flex items-center rounded-full bg-info-500/10 px-2.5 py-0.5 text-xs font-medium text-primary-600 dark:text-primary-400 ring-1 ring-inset ring-primary-500/20">
                      <UsersIcon class="h-3 w-3 mr-1" />
                      {{ cluster.master.peer_count || 0 }} peers
                    </span>
                  </dd>
                  <dd class="mt-3">
                    <SwitchGroup>
                      <div class="flex items-center justify-center gap-2">
                        <SwitchLabel class="text-xs text-text-secondary">Autostart</SwitchLabel>
                        <Switch :model-value="cluster.master.autostart" @update:model-value="toggleAutostart(cluster.master)" :disabled="autostartLoading[cluster.master.id]" :class="[cluster.master.autostart ? 'bg-primary-600' : 'bg-surface-tertiary', autostartLoading[cluster.master.id] ? 'opacity-50 cursor-wait' : 'cursor-pointer', 'relative inline-flex h-5 w-9 flex-shrink-0 rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2 dark:focus:ring-offset-surface']">
                          <span class="sr-only">Autostart</span>
                          <span :class="[cluster.master.autostart ? 'translate-x-4' : 'translate-x-0', 'pointer-events-none relative inline-block h-4 w-4 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                        </Switch>
                      </div>
                    </SwitchGroup>
                  </dd>
                  <dd class="mt-3 text-xs text-text-secondary space-y-1">
                    <div class="flex items-center justify-center space-x-1">
                      <span class="font-mono">{{ cluster.master.address && cluster.master.address.length > 0 ? cluster.master.address[0] : 'N/A' }}</span>
                    </div>
                    <div v-if="cluster.master.listen_port" class="flex items-center justify-center space-x-1">
                      <span class="text-text-secondary">Port:</span>
                      <span class="font-mono">{{ cluster.master.listen_port }}</span>
                    </div>
                  </dd>
                </dl>
              </div>
              <div class="-mt-px flex divide-x divide-border/20">
                <div class="flex w-0 flex-1">
                  <AppTooltip text="Start Interface"><button type="button" @click="startInterface(cluster.master)" :disabled="cluster.master.status === 'active'" :class="['relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 rounded-bl-lg transition-colors', cluster.master.status === 'active' ? 'text-text-muted cursor-not-allowed' : 'text-primary-600 dark:text-primary-400 hover:bg-success-50 dark:hover:bg-success-900/20']"><PlayIcon class="h-5 w-5" /></button></AppTooltip>
                </div>
                <div class="-ml-px flex w-0 flex-1">
                  <AppTooltip text="Stop Interface"><button type="button" @click="stopInterface(cluster.master)" :disabled="cluster.master.status === 'inactive'" :class="['relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 transition-colors', cluster.master.status === 'inactive' ? 'text-text-muted cursor-not-allowed' : 'text-primary-600 dark:text-primary-400 hover:bg-error-50 dark:hover:bg-error-900/20']"><StopIcon class="h-5 w-5" /></button></AppTooltip>
                </div>
                <div class="-ml-px flex w-0 flex-1">
                  <AppTooltip text="Restart Interface"><button type="button" @click="restartInterface(cluster.master)" class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-info-50 dark:hover:bg-info-900/20 transition-colors"><ArrowPathIcon class="h-5 w-5" /></button></AppTooltip>
                </div>
                <div class="-ml-px flex w-0 flex-1">
                  <AppTooltip text="Edit Interface"><button type="button" @click="openEditModal(cluster.master)" class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20 transition-colors"><PencilIcon class="h-5 w-5" /></button></AppTooltip>
                </div>
                <div class="-ml-px flex w-0 flex-1">
                  <AppTooltip text="Delete Interface"><button type="button" @click="confirmDeleteInterface(cluster.master)" class="relative inline-flex w-0 flex-1 items-center justify-center rounded-br-lg border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors"><TrashIcon class="h-5 w-5" /></button></AppTooltip>
                </div>
              </div>
            </li>
          </ul>

          <!-- Twin cards — indented with left border + elbow connector -->
          <template v-if="cluster.twins.length > 0 && !isCollapsed(cluster.key)">
            <div
              v-for="(twin, twinIdx) in cluster.twins"
              :key="`wg-card-twin-${twin.id}`"
              class="relative pl-6 sm:pl-8 border-l-2 border-border-secondary mt-3"
            >
              <!-- Elbow connector SVG at top-left of indented area -->
              <div class="absolute -left-px top-0 text-border-secondary">
                <TwinClusterConnector
                  :variant="twinIdx === cluster.twins.length - 1 ? 'elbow-last' : 'elbow-mid'"
                  class="text-border-secondary"
                />
              </div>
              <ul role="list" class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
                <li class="col-span-1 flex flex-col divide-y divide-border/20 card text-center hover:shadow-md transition-all">
                  <div class="flex flex-1 flex-col p-6">
                    <div class="mx-auto h-16 w-16 flex-shrink-0 rounded-full bg-primary-600/70 flex items-center justify-center ring-2 ring-border/10">
                      <GlobeAltIcon class="h-8 w-8 text-white" />
                    </div>
                    <h3 class="mt-6 text-sm font-semibold text-text flex items-center justify-center gap-1.5">
                      {{ twin.interface_name }}
                    </h3>
                    <div v-if="twinFor('wireguard', twin.id)" class="mt-1 flex min-w-0 justify-center">
                      <TwinChipMenu :link="twinFor('wireguard', twin.id)"
                        @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                    </div>
                    <dl class="mt-1 flex grow flex-col justify-between">
                      <dt class="sr-only">Agent</dt>
                      <dd class="text-xs text-text-secondary flex items-center justify-center space-x-1">
                        <ServerIcon class="h-3 w-3" />
                        {{ twin.agent_id }}
                      </dd>
                      <dd class="mt-3">
                        <span :class="getInterfaceTypeBadge(twin.interface_type)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">{{ twin.interface_type }}</span>
                      </dd>
                      <dd class="mt-3 flex justify-center items-center gap-2 flex-wrap">
                        <span :class="getStatusBadge(twin.status)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">{{ twin.status }}</span>
                        <span class="inline-flex items-center rounded-full bg-info-500/10 px-2.5 py-0.5 text-xs font-medium text-primary-600 dark:text-primary-400 ring-1 ring-inset ring-primary-500/20">
                          <UsersIcon class="h-3 w-3 mr-1" />{{ twin.peer_count || 0 }} peers
                        </span>
                      </dd>
                      <dd class="mt-3">
                        <SwitchGroup>
                          <div class="flex items-center justify-center gap-2">
                            <SwitchLabel class="text-xs text-text-secondary">Autostart</SwitchLabel>
                            <Switch :model-value="twin.autostart" @update:model-value="toggleAutostart(twin)" :disabled="autostartLoading[twin.id]" :class="[twin.autostart ? 'bg-primary-600' : 'bg-surface-tertiary', autostartLoading[twin.id] ? 'opacity-50 cursor-wait' : 'cursor-pointer', 'relative inline-flex h-5 w-9 flex-shrink-0 rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2 dark:focus:ring-offset-surface']">
                              <span class="sr-only">Autostart</span>
                              <span :class="[twin.autostart ? 'translate-x-4' : 'translate-x-0', 'pointer-events-none relative inline-block h-4 w-4 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                            </Switch>
                          </div>
                        </SwitchGroup>
                      </dd>
                      <dd class="mt-3 text-xs text-text-secondary space-y-1">
                        <div class="flex items-center justify-center space-x-1">
                          <span class="font-mono">{{ twin.address && twin.address.length > 0 ? twin.address[0] : 'N/A' }}</span>
                        </div>
                        <div v-if="twin.listen_port" class="flex items-center justify-center space-x-1">
                          <span class="text-text-secondary">Port:</span>
                          <span class="font-mono">{{ twin.listen_port }}</span>
                        </div>
                      </dd>
                    </dl>
                  </div>
                  <div class="-mt-px flex divide-x divide-border/20">
                    <div class="flex w-0 flex-1"><AppTooltip text="Start Interface"><button type="button" @click="startInterface(twin)" :disabled="twin.status === 'active'" :class="['relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 rounded-bl-lg transition-colors', twin.status === 'active' ? 'text-text-muted cursor-not-allowed' : 'text-primary-600 dark:text-primary-400 hover:bg-success-50 dark:hover:bg-success-900/20']"><PlayIcon class="h-5 w-5" /></button></AppTooltip></div>
                    <div class="-ml-px flex w-0 flex-1"><AppTooltip text="Stop Interface"><button type="button" @click="stopInterface(twin)" :disabled="twin.status === 'inactive'" :class="['relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 transition-colors', twin.status === 'inactive' ? 'text-text-muted cursor-not-allowed' : 'text-primary-600 dark:text-primary-400 hover:bg-error-50 dark:hover:bg-error-900/20']"><StopIcon class="h-5 w-5" /></button></AppTooltip></div>
                    <div class="-ml-px flex w-0 flex-1"><AppTooltip text="Restart Interface"><button type="button" @click="restartInterface(twin)" class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-info-50 dark:hover:bg-info-900/20 transition-colors"><ArrowPathIcon class="h-5 w-5" /></button></AppTooltip></div>
                    <div class="-ml-px flex w-0 flex-1"><AppTooltip text="Edit Interface"><button type="button" @click="openEditModal(twin)" class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20 transition-colors"><PencilIcon class="h-5 w-5" /></button></AppTooltip></div>
                    <div class="-ml-px flex w-0 flex-1"><AppTooltip text="Delete Interface"><button type="button" @click="confirmDeleteInterface(twin)" class="relative inline-flex w-0 flex-1 items-center justify-center rounded-br-lg border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors"><TrashIcon class="h-5 w-5" /></button></AppTooltip></div>
                  </div>
                </li>
              </ul>
            </div>
          </template>
        </template>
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
              <div class="sm:flex sm:items-start">
                <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/30 sm:mx-0 sm:h-10 sm:w-10">
                  <TrashIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                </div>
                <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left">
                  <DialogTitle as="h3" class="text-base font-semibold leading-6 text-text">
                    Delete Interface
                  </DialogTitle>
                  <div class="mt-2">
                    <p v-if="!forceDeleteMode" class="text-sm text-text-secondary">
                      Are you sure you want to delete the interface <strong class="text-text">{{ interfaceToDelete?.interface_name }}</strong>?
                      This will also remove it physically from the VPN server. This action cannot be undone.
                    </p>
                    <!-- Force delete mode -->
                    <div v-else class="space-y-3">
                      <div class="rounded-md bg-primary-50 dark:bg-primary-900/20 p-3">
                        <p class="text-sm text-primary-800 dark:text-primary-200">
                          {{ deleteErrorMessage }}
                        </p>
                      </div>
                      <p class="text-sm text-text-secondary">
                        Do you want to <strong class="text-primary-600 dark:text-primary-400">force delete</strong> the interface
                        <strong class="text-text">{{ interfaceToDelete?.interface_name }}</strong>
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
                  class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary sm:mt-0 sm:w-auto"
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
              <div class="sm:flex sm:items-start">
                <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/30 sm:mx-0 sm:h-10 sm:w-10">
                  <ExclamationTriangleIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                </div>
                <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left">
                  <DialogTitle as="h3" class="text-base font-semibold leading-6 text-text">
                    Cannot Delete Interface
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="text-sm text-text-secondary">
                      The interface <strong class="text-text">{{ interfaceToDelete?.interface_name }}</strong>
                      cannot be deleted because it has
                      <strong class="text-primary-600 dark:text-primary-400">{{ blockedInterfacePeerCount }} {{ blockedInterfacePeerCount === 1 ? 'peer' : 'peers' }}</strong>
                      configured.
                    </p>
                    <p class="mt-3 text-sm text-text-secondary">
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

  <!-- Exit Pool Config Modal for overlay_clients -->
  <ExitPoolConfigModal
    :is-open="showExitPoolConfigModal"
    :interface-id="selectedInterfaceForExitPool?.id"
    vpn-type="wireguard"
    @close="showExitPoolConfigModal = false"
    @updated="loadInterfaces"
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

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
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
  ChevronRightIcon,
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
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import InterfaceRoleModeModal from '@/components/interfaces/InterfaceRoleModeModal.vue'
import MassDeleteIndicator from '@/components/ui/MassDeleteIndicator.vue'
import ExitPoolConfigModal from '@/components/overlay/ExitPoolConfigModal.vue'
import TwinChipMenu from '@/components/vpn/unified/TwinChipMenu.vue'
import TwinClusterConnector from '@/components/vpn/unified/TwinClusterConnector.vue'
import { useTwinLinks, groupTwinsAdjacent } from '@/composables/useTwinLinks'
import { useClusterGrouping } from '@/composables/useClusterGrouping'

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

const router = useRouter()

// Digital-twin link overlay + pill handlers. The twin-pair connector
// pill emits fully-resolved payloads keyed by the clone interface id.
const { refresh: refreshTwinLinks, twinFor } = useTwinLinks()

const openTwinGap = ({ parentId, cloneId }: any) => {
  const query: Record<string, any> = {}
  if (parentId) query.parent = parentId
  if (cloneId) query.clone = cloneId
  router.push({ path: '/vpn/unified/connections/gap-analyzer', query })
}
const toggleTwinAutosync = async ({ protocol, cloneId, next }: any) => {
  try {
    await apiRequest('/api/v1/interfaces/twin/autosync', {
      method: 'POST',
      data: { protocol, clone_interface_id: cloneId, autosync: next }
    })
    showToast(`Autosync ${next ? 'enabled' : 'disabled'} for this twin`, 'success')
    await refreshTwinLinks()
  } catch (e: any) {
    showToast(e?.message || 'Failed to change autosync', 'error')
  }
}
// v0.9.0.15 Headless-UI sweep: unlinkTwin opens ConfirmationModal,
// executeUnlinkTwin runs on @confirm. The args (protocol+cloneId) are
// stashed in unlinkTwinTarget so the modal callback can still reach them.
const unlinkTwinConfirmOpen = ref(false)
const unlinkTwinTarget = ref<{ protocol: string; cloneId: any } | null>(null)
const unlinkTwin = ({ protocol, cloneId }: any) => {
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
  } catch (e: any) {
    showToast(e?.message || 'Failed to unlink twin', 'error')
  } finally {
    unlinkTwinTarget.value = null
  }
}

const interfaces = ref<WireGuardInterface[]>([])
const loading = ref(false)
const error = ref('')

// View mode (table or cards)
const viewMode = ref<'table' | 'cards'>('table')

const showWhitelistManager = ref(false)
const selectedInterface = ref<WireGuardInterface | null>(null)

// Exit Pool Config Modal state
const showExitPoolConfigModal = ref(false)
const selectedInterfaceForExitPool = ref<WireGuardInterface | null>(null)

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

// All connected agents (fetched from API, not just from existing interfaces)
const allAgents = ref<string[]>([])
const fetchAllAgents = async () => {
  try {
    const response = await apiRequest('/api/v1/agents')
    const agents = Array.isArray(response) ? response : (response?.agents || [])
    allAgents.value = agents.map((a: any) => a.id || a.agent_id || a).filter(Boolean)
  } catch { /* ignore */ }
}

// Computed: Available agents for filter + wizard (includes all connected agents)
const availableAgents = computed(() => {
  const visibleInterfaces = interfaces.value.filter(i => i.interface_role !== 'overlay')
  const fromInterfaces = new Set(visibleInterfaces.map(i => i.agent_id))
  // Merge with all known agents so new agents without interfaces appear in wizard
  for (const a of allAgents.value) {
    fromInterfaces.add(a)
  }
  return Array.from(fromInterfaces).sort()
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

  // Keep each digital-twin clone in the row directly below its source.
  return groupTwinsAdjacent(sorted, twinFor, () => 'wireguard')
})

// Twin-cluster grouping for nested table/card display.
const { clusters: tableClusters, isCollapsed, toggleCollapsed } = useClusterGrouping(
  filteredInterfaces,
  twinFor,
  () => 'wireguard'
)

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
    showToast(`Failed to ${modalMode.value} interface: ${err.message || 'Unknown error'}`, 'error')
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

// Open Exit Pool Config Modal for overlay_clients interfaces
const viewInterfaceDetails = (iface: WireGuardInterface) => {
  selectedInterfaceForExitPool.value = iface
  showExitPoolConfigModal.value = true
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
    refreshTwinLinks()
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

  // Find and update the interface in the list
  const iface = interfaces.value.find(
    i => i.interface_name === data.interface_name && i.agent_id === data.agent_id
  )

  if (iface) {
    iface.status = data.status
  } else {
    // Interface not found - reload full list
    loadInterfaces()
  }
}

// Truncate IP address for display (especially IPv6)
const truncateIP = (ip: string | undefined): string => {
  if (!ip) return ''
  // IPv4 addresses are short enough, return as-is
  if (!ip.includes(':')) return ip
  // IPv6 addresses: truncate if longer than 20 chars
  if (ip.length > 20) {
    const parts = ip.split('/')
    const addr = parts[0]
    const cidr = parts[1] ? `/${parts[1]}` : ''
    // Show first 8 chars + ... + last 6 chars + CIDR
    return `${addr.substring(0, 8)}...${addr.slice(-6)}${cidr}`
  }
  return ip
}

// Helper functions for badge styling (Card View)
const getStatusBadge = (status: string) => {
  switch (status?.toLowerCase()) {
    case 'active':
      return 'bg-success-500/10 text-primary-600 dark:text-primary-400 ring-success-500/20'
    case 'inactive':
      return 'bg-error-500/10 text-primary-600 dark:text-primary-400 ring-error-500/20'
    case 'pending':
      return 'bg-warning-500/10 text-primary-600 dark:text-primary-400 ring-warning-500/20'
    default:
      return 'bg-surface-secondary text-text-secondary ring-border'
  }
}

const getInterfaceTypeBadge = (type: string) => {
  switch (type?.toLowerCase()) {
    case 'server':
      return 'bg-info-500/10 text-primary-600 dark:text-primary-400 ring-primary-500/20'
    case 'client':
      return 'bg-success-500/10 text-primary-600 dark:text-primary-400 ring-success-500/20'
    case 'routing':
      return 'bg-secondary-500/10 text-primary-600 dark:text-primary-400 ring-secondary-500/20'
    default:
      return 'bg-surface-secondary text-text-secondary ring-border'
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
      return 'text-primary-600 dark:text-primary-400'
    case 'routing':
      return 'text-primary-600 dark:text-primary-400'
    case 'overlay':
      return 'text-primary-600 dark:text-primary-400'
    case 'overlay_providers':
      return 'text-primary-600 dark:text-primary-400'
    case 'overlay_clients':
      return 'text-primary-600 dark:text-primary-400'  // Green for protected connections
    default:
      return 'text-text-secondary'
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
      return 'bg-surface-secondary text-text ring-border'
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
      return 'bg-surface-secondary text-text ring-border'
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
  fetchAllAgents()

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

<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Modern Clean Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-indigo-600 rounded-lg flex items-center justify-center">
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
              <div class="w-2 h-2 bg-green-500 rounded-full animate-pulse"></div>
              <span>Live</span>
            </div>
            <Menu as="div" class="relative inline-block text-left">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600">
                <PlusIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
                Create Interface
                <ChevronDownIcon class="-mr-1 h-4 w-4" aria-hidden="true" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-white dark:bg-gray-800 shadow-lg ring-1 ring-black/5 dark:ring-white/10 focus:outline-none">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="openSetupWizard"
                        :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'flex items-center w-full px-4 py-2 text-sm text-gray-700 dark:text-gray-300']"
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
                        :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'flex items-center w-full px-4 py-2 text-sm text-gray-700 dark:text-gray-300']"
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
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-1">
        <!-- Total Interfaces -->
        <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-3 hover:shadow-2xl hover:scale-105 transition-all duration-300">
          <div class="flex items-start justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-indigo-500 to-indigo-600 text-white">
                <GlobeAltIcon class="h-5 w-5" />
              </div>
              <div>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Total
                </p>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Interfaces
                </p>
              </div>
            </div>
            <div class="text-right">
              <p class="text-2xl font-bold text-gray-900 dark:text-white">
                {{ stats.total }}
              </p>
            </div>
          </div>
        </div>

        <!-- Active Interfaces -->
        <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-3 hover:shadow-2xl hover:scale-105 transition-all duration-300">
          <div class="flex items-start justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-green-500 to-green-600 text-white">
                <CheckCircleIcon class="h-5 w-5" />
              </div>
              <div>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Active
                </p>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Interfaces
                </p>
              </div>
            </div>
            <div class="text-right">
              <p class="text-2xl font-bold text-gray-900 dark:text-white">
                {{ stats.active }}
              </p>
            </div>
          </div>
        </div>

        <!-- Total Peers -->
        <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-3 hover:shadow-2xl hover:scale-105 transition-all duration-300">
          <div class="flex items-start justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-blue-500 to-blue-600 text-white">
                <UsersIcon class="h-5 w-5" />
              </div>
              <div>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Total
                </p>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Peers
                </p>
              </div>
            </div>
            <div class="text-right">
              <p class="text-2xl font-bold text-gray-900 dark:text-white">
                {{ stats.totalPeers }}
              </p>
            </div>
          </div>
        </div>

        <!-- Connected Peers -->
        <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-3 hover:shadow-2xl hover:scale-105 transition-all duration-300">
          <div class="flex items-start justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-purple-500 to-purple-600 text-white">
                <SignalIcon class="h-5 w-5" />
              </div>
              <div>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Connected
                </p>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Peers
                </p>
              </div>
            </div>
            <div class="text-right">
              <p class="text-2xl font-bold text-gray-900 dark:text-white">
                {{ stats.connectedPeers }}
              </p>
            </div>
          </div>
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
            <p class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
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
                      <span class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset" :class="getRoleBadgeClass(iface)">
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
                          ? 'bg-green-50 text-green-700 dark:bg-green-900/20 dark:text-green-400'
                          : 'bg-gray-50 text-gray-600 dark:bg-gray-900/20 dark:text-gray-400'
                      ]"
                    >
                      <span
                        :class="[
                          'h-1.5 w-1.5 rounded-full',
                          iface.status === 'active' ? 'bg-green-500' : 'bg-gray-400'
                        ]"
                      ></span>
                      {{ iface.status }}
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <div class="flex items-center gap-2">
                      <!-- Start Button -->
                      <button
                        type="button"
                        @click="startInterface(iface)"
                        :disabled="iface.status === 'active'"
                        :class="[
                          'p-1.5 rounded-md transition-colors',
                          iface.status === 'active'
                            ? 'text-gray-400 dark:text-gray-600 cursor-not-allowed'
                            : 'text-green-600 hover:bg-green-50 dark:text-green-400 dark:hover:bg-green-900/20'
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
                          'p-1.5 rounded-md transition-colors',
                          iface.status === 'inactive'
                            ? 'text-gray-400 dark:text-gray-600 cursor-not-allowed'
                            : 'text-red-600 hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-900/20'
                        ]"
                        title="Stop Interface"
                      >
                        <StopIcon class="h-5 w-5" />
                      </button>

                      <!-- Restart Button -->
                      <button
                        type="button"
                        @click="restartInterface(iface)"
                        class="p-1.5 rounded-md text-blue-600 hover:bg-blue-50 dark:text-blue-400 dark:hover:bg-blue-900/20 transition-colors"
                        title="Restart Interface"
                      >
                        <ArrowPathIcon class="h-5 w-5" />
                      </button>

                      <!-- Edit Button -->
                      <button
                        type="button"
                        @click="openEditModal(iface)"
                        class="p-1.5 rounded-md text-primary-600 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20 transition-colors"
                        title="Edit Interface"
                      >
                        <PencilIcon class="h-5 w-5" />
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
            class="col-span-1 flex flex-col divide-y divide-border/20 rounded-lg bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm text-center shadow-xl border border-white/20 dark:border-gray-700/20 hover:shadow-2xl hover:scale-105 transition-all duration-300"
          >
            <div class="flex flex-1 flex-col p-6">
              <!-- Icon -->
              <div class="mx-auto h-16 w-16 flex-shrink-0 rounded-full bg-gradient-to-br from-indigo-500 to-indigo-600 flex items-center justify-center ring-2 ring-border/10">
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
                  <span class="inline-flex items-center rounded-full bg-blue-500/10 px-2.5 py-0.5 text-xs font-medium text-blue-600 dark:text-blue-400 ring-1 ring-inset ring-blue-500/20">
                    <UsersIcon class="h-3 w-3 mr-1" />
                    {{ iface.peer_count || 0 }} peers
                  </span>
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
                        : 'text-green-600 dark:text-green-400 hover:bg-green-50 dark:hover:bg-green-900/20'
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
                        : 'text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20'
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
                    class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-blue-600 dark:text-blue-400 hover:bg-blue-50 dark:hover:bg-blue-900/20 transition-colors"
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
                    class="relative inline-flex w-0 flex-1 items-center justify-center rounded-br-lg border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20 transition-colors"
                    title="Edit Interface"
                  >
                    <PencilIcon class="h-5 w-5" aria-hidden="true" />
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

    <!-- Add/Edit Interface Modal -->
    <div v-if="modalOpen" class="fixed inset-0 z-50 overflow-y-auto" aria-labelledby="modal-title" role="dialog" aria-modal="true">
      <div class="flex min-h-screen items-end justify-center px-4 pb-20 pt-4 text-center sm:block sm:p-0" style="overflow: visible;">
        <div class="fixed inset-0 bg-black bg-opacity-50 transition-opacity" aria-hidden="true" @click="closeModal"></div>

        <!-- This element is to trick the browser into centering the modal contents. -->
        <span class="hidden sm:inline-block sm:h-screen sm:align-middle" aria-hidden="true">&#8203;</span>

        <div class="relative inline-block transform rounded-lg bg-surface px-4 pb-4 pt-5 text-left align-bottom shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl sm:p-6 sm:align-middle" style="overflow: visible;">
          <div>
            <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-primary-500/10">
              <GlobeAltIcon class="h-6 w-6 text-primary-600" aria-hidden="true" />
            </div>
            <div class="mt-3 text-center sm:mt-5">
              <h3 class="text-base font-semibold leading-6 text-text" id="modal-title">
                {{ modalMode === 'add' ? 'Add New Interface' : 'Edit Interface' }}
              </h3>
              <div class="mt-2">
                <p class="text-sm text-text-secondary">
                  {{ modalMode === 'add' ? 'Create a new WireGuard interface configuration' : `Update interface configuration for ${editingInterface?.interface_name}` }}
                </p>
              </div>
            </div>
          </div>

          <form @submit.prevent="saveInterface" class="mt-5 sm:mt-6">
            <div class="space-y-4">
              <!-- Agent ID -->
              <div>
                <label class="block text-sm font-medium text-text">Agent ID</label>
                <div class="mt-1">
                  <!-- Dropdown for Add mode -->
                  <Menu v-if="modalMode === 'add'" as="div" class="relative">
                    <MenuButton class="relative w-full cursor-default rounded-md bg-background py-2 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-primary-600 sm:text-sm">
                      <span class="block truncate">{{ editForm.agent_id || 'Select Agent' }}</span>
                      <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                        <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                      </span>
                    </MenuButton>
                    <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100">
                      <MenuItems class="absolute z-[9999] mt-1 max-h-56 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                        <MenuItem v-for="agent in availableAgents" :key="agent" v-slot="{ active }">
                          <button
                            @click="editForm.agent_id = agent"
                            :class="[
                              active ? 'bg-primary-600 text-white' : 'text-text',
                              'relative cursor-default select-none py-2 pl-3 pr-9 w-full text-left'
                            ]"
                          >
                            {{ agent }}
                          </button>
                        </MenuItem>
                      </MenuItems>
                    </transition>
                  </Menu>
                  <!-- Read-only for Edit mode -->
                  <input
                    v-else
                    type="text"
                    :value="editingInterface?.agent_id"
                    disabled
                    class="block w-full rounded-md border-border bg-surface-secondary px-3 py-2 text-text-secondary shadow-sm sm:text-sm cursor-not-allowed"
                  />
                </div>
              </div>

              <!-- Interface Name & Type -->
              <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div>
                  <label class="block text-sm font-medium text-text">Interface Name</label>
                  <div class="mt-1">
                    <input
                      v-model="editForm.interface_name"
                      type="text"
                      required
                      :class="[
                        'block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm',
                        validationErrors.interface_name
                          ? 'border-red-300 dark:border-red-700 bg-background focus:border-red-500 dark:focus:border-red-600 focus:ring-1 focus:ring-red-500 dark:focus:ring-red-600'
                          : 'border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500'
                      ]"
                      placeholder="wg0"
                      @blur="validationErrors.interface_name = validateInterfaceName(editForm.interface_name)"
                    />
                  </div>
                  <p v-if="validationErrors.interface_name" class="mt-1 text-sm text-red-600 dark:text-red-400">{{ validationErrors.interface_name }}</p>
                </div>

                <div>
                  <label class="block text-sm font-medium text-text">Interface Role</label>
                  <div class="mt-1">
                    <select
                      v-model="editForm.interface_role"
                      class="block w-full rounded-md border-border bg-background px-3 py-2 text-text shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500 sm:text-sm"
                    >
                      <option value="server">Server (Always NAT)</option>
                      <option value="routing">Routing (Never NAT)</option>
                      <option value="overlay">Overlay (Selective NAT)</option>
                    </select>
                    <p class="mt-1 text-xs text-text-tertiary">Primary purpose of this interface</p>
                  </div>
                </div>
              </div>

              <!-- Interface Mode -->
              <div>
                <label class="block text-sm font-medium text-text">Interface Mode</label>
                <div class="mt-1">
                  <select
                    v-model="editForm.interface_mode"
                    class="block w-full rounded-md border-border bg-background px-3 py-2 text-text shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500 sm:text-sm"
                  >
                    <option value="server">Server (Listen only)</option>
                    <option value="client">Client (Connect only)</option>
                    <option value="hybrid">Hybrid (Both)</option>
                  </select>
                  <p class="mt-1 text-xs text-text-tertiary">Connection mode</p>
                </div>
              </div>

              <!-- Role+Mode Explanation -->
              <div class="rounded-md bg-blue-50 dark:bg-blue-900/20 p-3">
                <div class="flex">
                  <div class="flex-shrink-0">
                    <svg class="h-5 w-5 text-blue-400" viewBox="0 0 20 20" fill="currentColor">
                      <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clip-rule="evenodd" />
                    </svg>
                  </div>
                  <div class="ml-3 flex-1">
                    <p class="text-sm text-blue-700 dark:text-blue-300">
                      {{ getRoleModeExplanation(editForm.interface_role, editForm.interface_mode) }}
                    </p>
                  </div>
                </div>
              </div>

              <!-- Listen Port & MTU -->
              <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div>
                  <label class="block text-sm font-medium text-text">Listen Port</label>
                  <div class="mt-1">
                    <input
                      v-model.number="editForm.listen_port"
                      type="number"
                      min="1"
                      max="65535"
                      :class="[
                        'block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm',
                        validationErrors.listen_port
                          ? 'border-red-300 dark:border-red-700 bg-background focus:border-red-500 dark:focus:border-red-600 focus:ring-1 focus:ring-red-500 dark:focus:ring-red-600'
                          : 'border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500'
                      ]"
                      placeholder="51820"
                      @blur="validationErrors.listen_port = validatePort(editForm.listen_port)"
                    />
                  </div>
                  <p v-if="validationErrors.listen_port" class="mt-1 text-sm text-red-600 dark:text-red-400">{{ validationErrors.listen_port }}</p>
                </div>

                <div>
                  <label class="block text-sm font-medium text-text">MTU</label>
                  <div class="mt-1">
                    <input
                      v-model.number="editForm.mtu"
                      type="number"
                      min="1280"
                      max="9000"
                      :class="[
                        'block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm',
                        validationErrors.mtu
                          ? 'border-red-300 dark:border-red-700 bg-background focus:border-red-500 dark:focus:border-red-600 focus:ring-1 focus:ring-red-500 dark:focus:ring-red-600'
                          : 'border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500'
                      ]"
                      placeholder="1420"
                      @blur="validationErrors.mtu = validateMTU(editForm.mtu)"
                    />
                  </div>
                  <p v-if="validationErrors.mtu" class="mt-1 text-sm text-red-600 dark:text-red-400">{{ validationErrors.mtu }}</p>
                </div>
              </div>

              <!-- IPv4 & IPv6 Address -->
              <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div>
                  <label class="block text-sm font-medium text-text">IPv4 Address</label>
                  <div class="mt-1">
                    <input
                      v-model="editForm.ipv4Address"
                      type="text"
                      :class="[
                        'block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm',
                        validationErrors.ipv4Address
                          ? 'border-red-300 dark:border-red-700 bg-background focus:border-red-500 dark:focus:border-red-600 focus:ring-1 focus:ring-red-500 dark:focus:ring-red-600'
                          : 'border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500'
                      ]"
                      placeholder="10.8.0.1/24"
                      @blur="validationErrors.ipv4Address = validateIPv4(editForm.ipv4Address)"
                    />
                    <p v-if="!validationErrors.ipv4Address" class="mt-1 text-xs text-text-tertiary">IPv4 with CIDR notation</p>
                    <p v-else class="mt-1 text-sm text-red-600 dark:text-red-400">{{ validationErrors.ipv4Address }}</p>
                  </div>
                </div>

                <div>
                  <label class="block text-sm font-medium text-text">IPv6 Address</label>
                  <div class="mt-1">
                    <input
                      v-model="editForm.ipv6Address"
                      type="text"
                      :class="[
                        'block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm',
                        validationErrors.ipv6Address
                          ? 'border-red-300 dark:border-red-700 bg-background focus:border-red-500 dark:focus:border-red-600 focus:ring-1 focus:ring-red-500 dark:focus:ring-red-600'
                          : 'border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500'
                      ]"
                      placeholder="fd00::1/64"
                      @blur="validationErrors.ipv6Address = validateIPv6(editForm.ipv6Address)"
                    />
                    <p v-if="!validationErrors.ipv6Address" class="mt-1 text-xs text-text-tertiary">IPv6 with CIDR notation</p>
                    <p v-else class="mt-1 text-sm text-red-600 dark:text-red-400">{{ validationErrors.ipv6Address }}</p>
                  </div>
                </div>
              </div>

              <!-- DNS -->
              <div>
                <label class="block text-sm font-medium text-text">DNS Servers</label>
                <div class="mt-1">
                  <input
                    v-model="editForm.dnsInput"
                    type="text"
                    :class="[
                      'block w-full rounded-md px-3 py-2 text-text shadow-sm placeholder:text-text-tertiary focus:outline-none sm:text-sm',
                      validationErrors.dnsInput
                        ? 'border-red-300 dark:border-red-700 bg-background focus:border-red-500 dark:focus:border-red-600 focus:ring-1 focus:ring-red-500 dark:focus:ring-red-600'
                        : 'border-border bg-background focus:border-primary-500 focus:ring-1 focus:ring-primary-500'
                    ]"
                    placeholder="1.1.1.1, 8.8.8.8"
                    @blur="validationErrors.dnsInput = validateDNS(editForm.dnsInput)"
                  />
                  <p v-if="!validationErrors.dnsInput" class="mt-1 text-xs text-text-tertiary">Comma-separated list of DNS server addresses</p>
                  <p v-else class="mt-1 text-sm text-red-600 dark:text-red-400">{{ validationErrors.dnsInput }}</p>
                </div>
              </div>

              <!-- Status -->
              <div>
                <label class="block text-sm font-medium text-text">Status</label>
                <div class="mt-1">
                  <select
                    v-model="editForm.status"
                    class="block w-full rounded-md border-border bg-background px-3 py-2 text-text shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500 sm:text-sm"
                  >
                    <option value="active">Active</option>
                    <option value="inactive">Inactive</option>
                  </select>
                </div>
              </div>
            </div>

            <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
              <button
                type="submit"
                :disabled="saving"
                class="inline-flex w-full justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 sm:col-start-2 disabled:opacity-50"
              >
                {{ saving ? 'Saving...' : 'Save changes' }}
              </button>
              <button
                type="button"
                @click="closeModal"
                class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-hover sm:col-start-1 sm:mt-0"
              >
                Cancel
              </button>
            </div>
          </form>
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
    @close="expertModeOpen = false"
    @submit="handleExpertModeSubmit"
  />
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { apiRequest } from '@/config/api.js'
import { useWebSocket } from '@/composables/useWebSocket.js'
import { useToast } from '@/composables/useToast.js'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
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
  EyeIcon,
  TableCellsIcon,
  Squares2X2Icon,
  ArrowsRightLeftIcon,
  ShareIcon,
  MapIcon,
  CircleStackIcon,
  CubeTransparentIcon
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
  const agents = new Set(interfaces.value.map(i => i.agent_id))
  return Array.from(agents).sort()
})

// Computed: Filtered interfaces
const filteredInterfaces = computed(() => {
  return interfaces.value.filter(iface => {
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
  return {
    total: interfaces.value.length,
    active: interfaces.value.filter(i => i.status === 'active').length,
    totalPeers: interfaces.value.reduce((sum, i) => sum + i.peer_count, 0),
    connectedPeers: interfaces.value.reduce((sum, i) => sum + i.connected_peers, 0)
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

// Open modal for editing existing interface
const openEditModal = (iface: WireGuardInterface) => {
  modalMode.value = 'edit'
  editingInterface.value = iface

  // Separate IPv4 and IPv6 addresses
  const ipv4 = iface.address.find(addr => addr.includes('.')) || ''
  const ipv6 = iface.address.find(addr => addr.includes(':')) || ''

  editForm.value = {
    agent_id: iface.agent_id,
    interface_name: iface.interface_name,
    interface_role: iface.interface_role || iface.interface_type || 'server',
    interface_mode: iface.interface_mode || 'server',
    listen_port: iface.listen_port,
    ipv4Address: ipv4,
    ipv6Address: ipv6,
    dnsInput: iface.dns.join(', '),
    mtu: iface.mtu,
    status: iface.status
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

// Handle expert mode submission
const handleExpertModeSubmit = async (config: any) => {
  expertModeOpen.value = false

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

// Load interfaces from API
const loadInterfaces = async () => {
  loading.value = true
  error.value = ''

  try {
    const data = await apiRequest('/api/v1/interfaces')
    interfaces.value = data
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
      return 'bg-green-500/10 text-green-600 dark:text-green-400 ring-green-500/20'
    case 'inactive':
      return 'bg-red-500/10 text-red-600 dark:text-red-400 ring-red-500/20'
    case 'pending':
      return 'bg-yellow-500/10 text-yellow-600 dark:text-yellow-400 ring-yellow-500/20'
    default:
      return 'bg-gray-500/10 text-gray-600 dark:text-gray-400 ring-gray-500/20'
  }
}

const getInterfaceTypeBadge = (type: string) => {
  switch (type?.toLowerCase()) {
    case 'server':
      return 'bg-blue-500/10 text-blue-600 dark:text-blue-400 ring-blue-500/20'
    case 'client':
      return 'bg-green-500/10 text-green-600 dark:text-green-400 ring-green-500/20'
    case 'routing':
      return 'bg-purple-500/10 text-purple-600 dark:text-purple-400 ring-purple-500/20'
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
    default:
      return GlobeAltIcon
  }
}

const getRoleIconColor = (iface: WireGuardInterface) => {
  const role = iface.interface_role || iface.interface_type || 'server'
  switch (role.toLowerCase()) {
    case 'server':
      return 'text-blue-600 dark:text-blue-400'
    case 'routing':
      return 'text-purple-600 dark:text-purple-400'
    case 'overlay':
      return 'text-green-600 dark:text-green-400'
    default:
      return 'text-gray-600 dark:text-gray-400'
  }
}

const getRoleBadgeClass = (iface: WireGuardInterface) => {
  const role = iface.interface_role || iface.interface_type || 'server'
  switch (role.toLowerCase()) {
    case 'server':
      return 'bg-blue-50 text-blue-700 ring-blue-600/20 dark:bg-blue-900/20 dark:text-blue-400 dark:ring-blue-400/30'
    case 'routing':
      return 'bg-purple-50 text-purple-700 ring-purple-600/20 dark:bg-purple-900/20 dark:text-purple-400 dark:ring-purple-400/30'
    case 'overlay':
      return 'bg-green-50 text-green-700 ring-green-600/20 dark:bg-green-900/20 dark:text-green-400 dark:ring-green-400/30'
    default:
      return 'bg-gray-50 text-gray-700 ring-gray-600/20 dark:bg-gray-900/20 dark:text-gray-400 dark:ring-gray-400/30'
  }
}

const getRoleDisplay = (iface: WireGuardInterface) => {
  const role = iface.interface_role || iface.interface_type || 'server'
  return role.charAt(0).toUpperCase() + role.slice(1)
}

const getModeBadgeClass = (iface: WireGuardInterface) => {
  const mode = iface.interface_mode || 'server'
  switch (mode.toLowerCase()) {
    case 'server':
      return 'bg-indigo-50 text-indigo-700 ring-indigo-600/20 dark:bg-indigo-900/20 dark:text-indigo-400 dark:ring-indigo-400/30'
    case 'client':
      return 'bg-cyan-50 text-cyan-700 ring-cyan-600/20 dark:bg-cyan-900/20 dark:text-cyan-400 dark:ring-cyan-400/30'
    case 'hybrid':
      return 'bg-orange-50 text-orange-700 ring-orange-600/20 dark:bg-orange-900/20 dark:text-orange-400 dark:ring-orange-400/30'
    default:
      return 'bg-gray-50 text-gray-700 ring-gray-600/20 dark:bg-gray-900/20 dark:text-gray-400 dark:ring-gray-400/30'
  }
}

const getModeDisplay = (iface: WireGuardInterface) => {
  const mode = iface.interface_mode || 'server'
  return mode.charAt(0).toUpperCase() + mode.slice(1)
}

onMounted(() => {
  loadInterfaces()

  // Listen for interface status updates (WebSocket managed globally by App.vue)
  const unsubscribe = on('interface_status_update', handleInterfaceStatusUpdate)

  // Cleanup on unmount
  onUnmounted(() => {
    unsubscribe()
  })
})
</script>

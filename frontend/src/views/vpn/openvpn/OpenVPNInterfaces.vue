<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <router-link
              to="/vpn"
              class="p-2 hover:bg-gray-100 dark:hover:bg-gray-800 rounded-lg transition-colors"
            >
              <svg class="h-5 w-5 text-gray-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M10.5 19.5L3 12m0 0l7.5-7.5M3 12h18" />
              </svg>
            </router-link>
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-indigo-600 rounded-lg flex items-center justify-center">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  OpenVPN Interfaces
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Manage OpenVPN server and client interfaces
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <span class="inline-flex items-center rounded-md bg-indigo-50 dark:bg-indigo-900/30 px-2.5 py-1 text-xs font-medium text-indigo-700 dark:text-indigo-300 ring-1 ring-inset ring-indigo-700/10">
              OpenVPN
            </span>
            <!-- Delete Selected Button (only visible when interfaces are selected) -->
            <button
              v-if="selectedInterfaces.length > 0"
              @click="confirmBulkDelete"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-red-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-red-500"
            >
              <TrashIcon class="-ml-0.5 h-5 w-5" />
              Delete Selected ({{ selectedInterfaces.length }})
            </button>
            <Menu as="div" class="relative inline-block text-left">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-indigo-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-indigo-600">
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
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <!-- Total Interfaces -->
        <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total Interfaces</p>
                <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ stats.total }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-indigo-100 dark:bg-indigo-900/30 rounded-lg">
                  <GlobeAltIcon class="h-7 w-7 text-indigo-600 dark:text-indigo-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400 truncate">All configured interfaces</p>
          </div>
          <div class="h-1 bg-gradient-to-r from-indigo-500 to-indigo-600"></div>
        </div>

        <!-- Active -->
        <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Active</p>
                <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ stats.active }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-green-100 dark:bg-green-900/30 rounded-lg">
                  <CheckCircleIcon class="h-7 w-7 text-green-600 dark:text-green-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Running interfaces</p>
          </div>
          <div class="h-1 bg-gradient-to-r from-green-500 to-green-600"></div>
        </div>

        <!-- Connected Clients -->
        <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Connected Clients</p>
                <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ stats.connectedClients }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-blue-100 dark:bg-blue-900/30 rounded-lg">
                  <UsersIcon class="h-7 w-7 text-blue-600 dark:text-blue-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Active connections</p>
          </div>
          <div class="h-1 bg-gradient-to-r from-blue-500 to-blue-600"></div>
        </div>

        <!-- Total Clients -->
        <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total Clients</p>
                <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ stats.totalClients }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-gray-100 dark:bg-gray-700 rounded-lg">
                  <UsersIcon class="h-7 w-7 text-gray-600 dark:text-gray-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400 truncate">All configured clients</p>
          </div>
          <div class="h-1 bg-gradient-to-r from-gray-400 to-gray-500"></div>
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
                  ? 'bg-indigo-100 dark:bg-indigo-900/30 text-indigo-700 dark:text-indigo-400'
                  : 'text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-300',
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
                  ? 'bg-indigo-100 dark:bg-indigo-900/30 text-indigo-700 dark:text-indigo-400'
                  : 'text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-300',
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
              class="block w-full rounded-md border-0 py-1.5 pl-10 text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6 bg-white dark:bg-gray-800"
            />
            <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
              <MagnifyingGlassIcon class="h-5 w-5 text-gray-400" />
            </div>
          </div>

          <!-- Agent Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-white dark:bg-gray-800 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700">
              {{ filters.agent !== 'all' ? filters.agent : 'All Agents' }}
              <ChevronDownIcon class="-mr-1 h-5 w-5 text-gray-500" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 shadow-lg">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.agent = 'all'" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ServerIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 h-5 w-5']" aria-hidden="true" />
                      All Agents
                    </button>
                  </MenuItem>
                  <MenuItem v-for="agent in availableAgents" :key="agent" v-slot="{ active }">
                    <button @click="filters.agent = agent" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ServerIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 h-5 w-5']" aria-hidden="true" />
                      {{ agent }}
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
              <ChevronDownIcon class="-mr-1 h-5 w-5 text-gray-500" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 shadow-lg">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'all'" :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'text-gray-700 dark:text-gray-300 flex items-center px-4 py-2 text-sm w-full text-left']">
                      All Status
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'active'" :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'text-gray-700 dark:text-gray-300 flex items-center px-4 py-2 text-sm w-full text-left']">
                      Active
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'inactive'" :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'text-gray-700 dark:text-gray-300 flex items-center px-4 py-2 text-sm w-full text-left']">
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
      <div v-if="viewMode === 'table'" class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="p-6 border-b border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Interfaces</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ interfaces.length }} interface{{ interfaces.length !== 1 ? 's' : '' }} total</p>
            </div>
          </div>
        </div>

        <div v-if="loading" class="p-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-indigo-600 border-r-transparent"></div>
          <p class="mt-4 text-sm text-gray-500 dark:text-gray-400">Loading interfaces...</p>
        </div>

        <div v-else-if="interfaces.length === 0" class="p-12 text-center">
          <GlobeAltIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-2 text-sm font-medium text-gray-900 dark:text-white">No interfaces</h3>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Get started by creating a new OpenVPN interface.</p>
          <div class="mt-6">
            <button
              @click="openCreateModal"
              class="inline-flex items-center rounded-md bg-indigo-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500"
            >
              <PlusIcon class="-ml-0.5 mr-1.5 h-5 w-5" />
              Create Interface
            </button>
          </div>
        </div>

        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
            <thead class="bg-gray-50 dark:bg-gray-900/50">
              <tr>
                <th scope="col" class="relative px-7 sm:w-12 sm:px-6">
                  <input
                    type="checkbox"
                    :checked="selectedInterfaces.length === interfaces.length && interfaces.length > 0"
                    :indeterminate="selectedInterfaces.length > 0 && selectedInterfaces.length < interfaces.length"
                    @change="selectedInterfaces.length === interfaces.length ? clearSelection() : selectAll()"
                    class="absolute left-4 top-1/2 -mt-2 h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-600 dark:border-gray-600 dark:bg-gray-700 dark:ring-offset-gray-800"
                  />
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
                  <button @click="sortBy('interface_type')" class="group inline-flex">
                    Type
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'interface_type' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'interface_type' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  <button @click="sortBy('listen_port')" class="group inline-flex">
                    Port
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'listen_port' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'listen_port' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  <button @click="sortBy('client_count')" class="group inline-flex">
                    Clients
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'client_count' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'client_count' && sortOrder === 'asc'" class="h-5 w-5" />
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
                <th scope="col" class="px-6 py-3 text-center text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Autostart</th>
                <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">Actions</th>
              </tr>
            </thead>
            <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
              <tr v-for="iface in sortedInterfaces" :key="iface.id" class="hover:bg-gray-50 dark:hover:bg-gray-700/50">
                <td class="relative px-7 sm:w-12 sm:px-6">
                  <input
                    type="checkbox"
                    :checked="isSelected(iface)"
                    @change="toggleSelection(iface)"
                    class="absolute left-4 top-1/2 -mt-2 h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-600 dark:border-gray-600 dark:bg-gray-700 dark:ring-offset-gray-800"
                  />
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <router-link :to="`/vpn/openvpn/interfaces/${iface.id}`" class="text-sm font-medium text-indigo-600 dark:text-indigo-400 hover:text-indigo-900">
                    {{ iface.interface_name }}
                  </router-link>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900 dark:text-gray-300">
                  {{ iface.agent_id }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span :class="[
                    'inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset',
                    iface.interface_type === 'server'
                      ? 'bg-blue-50 text-blue-700 ring-blue-600/20 dark:bg-blue-900/30 dark:text-blue-400 dark:ring-blue-400/30'
                      : 'bg-purple-50 text-purple-700 ring-purple-600/20 dark:bg-purple-900/30 dark:text-purple-400 dark:ring-purple-400/30'
                  ]">
                    {{ iface.interface_type }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                  {{ iface.protocol }}:{{ iface.listen_port }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900 dark:text-gray-300">
                  {{ iface.connected_clients || 0 }} / {{ iface.client_count || 0 }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span :class="getStatusClass(iface.status)" class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium">
                    <span v-if="iface.status === 'active'" class="w-1.5 h-1.5 rounded-full bg-green-600 dark:bg-green-400"></span>
                    {{ iface.status }}
                  </span>
                </td>
                <!-- Autostart Toggle Column -->
                <td class="whitespace-nowrap px-3 py-4 text-sm text-center">
                  <SwitchGroup>
                    <div class="flex items-center justify-center">
                      <Switch
                        :model-value="iface.autostart"
                        @update:model-value="toggleAutostart(iface)"
                        :disabled="autostartLoading[iface.id]"
                        :class="[
                          iface.autostart ? 'bg-indigo-600' : 'bg-gray-200 dark:bg-gray-700',
                          autostartLoading[iface.id] ? 'opacity-50 cursor-wait' : 'cursor-pointer',
                          'relative inline-flex h-6 w-11 flex-shrink-0 rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-indigo-600 focus:ring-offset-2 dark:focus:ring-offset-gray-800'
                        ]"
                      >
                        <span class="sr-only">Autostart {{ iface.autostart ? 'enabled' : 'disabled' }}</span>
                        <span
                          :class="[
                            iface.autostart ? 'translate-x-5' : 'translate-x-0',
                            'pointer-events-none relative inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                          ]"
                        />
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
                      :disabled="iface.status === 'active' || iface.status === 'running'"
                      :class="[
                        'p-1 rounded-md transition-colors',
                        iface.status === 'active' || iface.status === 'running'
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
                      :disabled="iface.status === 'inactive' || iface.status === 'stopped'"
                      :class="[
                        'p-1 rounded-md transition-colors',
                        iface.status === 'inactive' || iface.status === 'stopped'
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
                      class="p-1 rounded-md text-blue-600 hover:bg-blue-50 dark:text-blue-400 dark:hover:bg-blue-900/20 transition-colors"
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
                      class="p-1 rounded-md text-red-600 hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-900/20 transition-colors"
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

      <!-- Card View -->
      <div v-else-if="viewMode === 'cards'" class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3">
        <div
          v-for="iface in filteredInterfaces"
          :key="iface.id"
          class="col-span-1 flex flex-col divide-y divide-gray-200 dark:divide-gray-700 rounded-lg bg-white dark:bg-gray-800 shadow border border-gray-200 dark:border-gray-700 hover:shadow-lg transition-shadow"
        >
          <div class="flex flex-1 flex-col p-6">
            <!-- Icon -->
            <div class="mx-auto h-16 w-16 flex-shrink-0 rounded-full bg-gradient-to-br from-indigo-500 to-indigo-600 flex items-center justify-center">
              <GlobeAltIcon class="h-8 w-8 text-white" />
            </div>

            <!-- Interface Name -->
            <h3 class="mt-6 text-sm font-semibold text-gray-900 dark:text-white text-center">{{ iface.interface_name }}</h3>

            <dl class="mt-1 flex grow flex-col justify-between">
              <!-- Agent ID -->
              <dt class="sr-only">Agent</dt>
              <dd class="text-xs text-gray-600 dark:text-gray-400 flex items-center justify-center space-x-1 mt-2">
                <ServerIcon class="h-3 w-3" />
                <span>{{ iface.agent_id }}</span>
              </dd>

              <!-- Type & Role Badge -->
              <dt class="sr-only">Type</dt>
              <dd class="mt-3 flex justify-center flex-wrap gap-2">
                <span :class="[
                  'inline-flex items-center rounded-md px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset',
                  iface.interface_type === 'server'
                    ? 'bg-blue-50 text-blue-700 ring-blue-600/20 dark:bg-blue-900/30 dark:text-blue-400 dark:ring-blue-400/30'
                    : 'bg-purple-50 text-purple-700 ring-purple-600/20 dark:bg-purple-900/30 dark:text-purple-400 dark:ring-purple-400/30'
                ]">
                  {{ iface.interface_type }}
                </span>
                <span class="inline-flex items-center rounded-md px-2.5 py-0.5 text-xs font-medium bg-gray-50 text-gray-700 ring-1 ring-inset ring-gray-600/20 dark:bg-gray-900/30 dark:text-gray-400">
                  {{ iface.protocol }}:{{ iface.listen_port }}
                </span>
              </dd>

              <!-- Status and Clients -->
              <dd class="mt-3 flex justify-center items-center gap-2 flex-wrap">
                <span :class="getStatusClass(iface.status)" class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium">
                  <span v-if="iface.status === 'active'" class="w-1.5 h-1.5 rounded-full bg-green-600 dark:bg-green-400"></span>
                  {{ iface.status }}
                </span>
                <span class="inline-flex items-center rounded-full bg-blue-100 dark:bg-blue-900/30 px-2.5 py-0.5 text-xs font-medium text-blue-700 dark:text-blue-400">
                  <UsersIcon class="h-3 w-3 mr-1" />
                  {{ iface.connected_clients || 0 }}/{{ iface.client_count || 0 }}
                </span>
              </dd>

              <!-- Autostart Toggle -->
              <dd class="mt-3 flex justify-center items-center">
                <SwitchGroup as="div" class="flex items-center gap-2">
                  <SwitchLabel class="text-xs font-medium text-gray-700 dark:text-gray-300">Autostart</SwitchLabel>
                  <Switch
                    :model-value="iface.autostart"
                    @update:model-value="toggleAutostart(iface)"
                    :disabled="autostartLoading[iface.id]"
                    :class="[
                      iface.autostart ? 'bg-indigo-600' : 'bg-gray-200 dark:bg-gray-700',
                      autostartLoading[iface.id] ? 'opacity-50 cursor-wait' : 'cursor-pointer',
                      'relative inline-flex h-6 w-11 flex-shrink-0 rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-indigo-600 focus:ring-offset-2 dark:focus:ring-offset-gray-800'
                    ]"
                  >
                    <span class="sr-only">Autostart {{ iface.autostart ? 'enabled' : 'disabled' }}</span>
                    <span
                      :class="[
                        iface.autostart ? 'translate-x-5' : 'translate-x-0',
                        'pointer-events-none relative inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                      ]"
                    />
                  </Switch>
                </SwitchGroup>
              </dd>
            </dl>
          </div>

          <!-- Card Actions -->
          <div class="flex divide-x divide-gray-200 dark:divide-gray-700">
            <div class="flex w-0 flex-1">
              <button
                @click="startInterface(iface)"
                :disabled="iface.status === 'active'"
                class="relative -mr-px inline-flex w-0 flex-1 items-center justify-center gap-x-2 rounded-bl-lg border border-transparent py-4 text-sm font-medium hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors disabled:opacity-50 disabled:cursor-not-allowed text-green-600 dark:text-green-400"
              >
                <PlayIcon class="h-5 w-5" />
                Start
              </button>
            </div>
            <div class="-ml-px flex w-0 flex-1">
              <button
                @click="stopInterface(iface)"
                :disabled="iface.status === 'inactive'"
                class="relative inline-flex w-0 flex-1 items-center justify-center gap-x-2 border border-transparent py-4 text-sm font-medium hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors disabled:opacity-50 disabled:cursor-not-allowed text-red-600 dark:text-red-400"
              >
                <StopIcon class="h-5 w-5" />
                Stop
              </button>
            </div>
            <div class="-ml-px flex w-0 flex-1">
              <button
                @click="openEditModal(iface)"
                class="relative inline-flex w-0 flex-1 items-center justify-center gap-x-2 rounded-br-lg border border-transparent py-4 text-sm font-medium hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors text-indigo-600 dark:text-indigo-400"
              >
                <PencilIcon class="h-5 w-5" />
                Edit
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-if="!loading && filteredInterfaces.length === 0" class="mt-8 text-center py-12 bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <GlobeAltIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-medium text-gray-900 dark:text-white">No interfaces found</h3>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
          {{ filters.search || filters.agent !== 'all' || filters.status !== 'all' ? 'Try adjusting your filters' : 'Get started by creating a new OpenVPN interface.' }}
        </p>
      </div>
    </div>

    <!-- Create Interface Modal -->
    <div v-if="showCreateModal" class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center z-50 p-4">
      <div class="bg-white dark:bg-gray-800 rounded-lg max-w-4xl w-full mx-4 max-h-[90vh] overflow-y-auto">
        <!-- Modal Header -->
        <div class="sticky top-0 bg-white dark:bg-gray-800 px-6 py-4 border-b border-gray-200 dark:border-gray-700 z-10">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-medium text-gray-900 dark:text-white">Create OpenVPN Interface</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Step {{ wizardStep }} of 2</p>
            </div>
            <button @click="closeCreateModal" class="text-gray-400 hover:text-gray-500">
              <XMarkIcon class="h-6 w-6" />
            </button>
          </div>
        </div>

        <!-- Step 1: Role Selection -->
        <div v-if="wizardStep === 1" class="p-6 space-y-6">
          <div>
            <h4 class="text-sm font-medium text-gray-900 dark:text-white mb-4">Select Interface Role</h4>
            <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
              <!-- Server Role -->
              <button
                type="button"
                @click="selectRole('server')"
                :class="[
                  'p-6 rounded-lg border-2 transition-all text-left',
                  formData.interface_role === 'server'
                    ? 'border-indigo-600 bg-indigo-50 dark:bg-indigo-900/20'
                    : 'border-gray-300 dark:border-gray-600 hover:border-indigo-400'
                ]"
              >
                <div class="flex flex-col items-start space-y-3">
                  <div class="p-2 bg-indigo-100 dark:bg-indigo-900/30 rounded-lg">
                    <svg class="h-6 w-6 text-indigo-600 dark:text-indigo-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M5.25 14.25h13.5m-13.5 0a3 3 0 01-3-3m3 3a3 3 0 100 6h13.5a3 3 0 100-6m-16.5-3a3 3 0 013-3h13.5a3 3 0 013 3m-19.5 0a4.5 4.5 0 01.9-2.7L5.737 5.1a3.375 3.375 0 012.7-1.35h7.126c1.062 0 2.062.5 2.7 1.35l2.587 3.45a4.5 4.5 0 01.9 2.7m0 0a3 3 0 01-3 3m0 3h.008v.008h-.008v-.008zm0-6h.008v.008h-.008v-.008zm-3 6h.008v.008h-.008v-.008zm0-6h.008v.008h-.008v-.008z" />
                    </svg>
                  </div>
                  <div>
                    <h5 class="font-semibold text-gray-900 dark:text-white">VPN Server</h5>
                    <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">Standard OpenVPN server for remote clients</p>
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
                    ? 'border-indigo-600 bg-indigo-50 dark:bg-indigo-900/20'
                    : 'border-gray-300 dark:border-gray-600 hover:border-indigo-400'
                ]"
              >
                <div class="flex flex-col items-start space-y-3">
                  <div class="p-2 bg-blue-100 dark:bg-blue-900/30 rounded-lg">
                    <svg class="h-6 w-6 text-blue-600 dark:text-blue-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M7.5 21L3 16.5m0 0L7.5 12M3 16.5h13.5m0-13.5L21 7.5m0 0L16.5 12M21 7.5H7.5" />
                    </svg>
                  </div>
                  <div>
                    <h5 class="font-semibold text-gray-900 dark:text-white">Site-to-Site</h5>
                    <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">Connect remote networks and offices</p>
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
                    ? 'border-indigo-600 bg-indigo-50 dark:bg-indigo-900/20'
                    : 'border-gray-300 dark:border-gray-600 hover:border-indigo-400'
                ]"
              >
                <div class="flex flex-col items-start space-y-3">
                  <div class="p-2 bg-purple-100 dark:bg-purple-900/30 rounded-lg">
                    <svg class="h-6 w-6 text-purple-600 dark:text-purple-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M6.429 9.75L2.25 12l4.179 2.25m0-4.5l5.571 3 5.571-3m-11.142 0L2.25 7.5 12 2.25l9.75 5.25-4.179 2.25m0 0L21.75 12l-4.179 2.25m0 0l4.179 2.25L12 21.75 2.25 16.5l4.179-2.25m11.142 0l-5.571 3-5.571-3" />
                    </svg>
                  </div>
                  <div>
                    <h5 class="font-semibold text-gray-900 dark:text-white">Overlay Network</h5>
                    <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">Multi-tenant with network namespaces</p>
                  </div>
                </div>
              </button>
            </div>
          </div>

          <!-- Actions Step 1 -->
          <div class="flex justify-end space-x-3 pt-4 border-t border-gray-200 dark:border-gray-700">
            <button
              type="button"
              @click="closeCreateModal"
              class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-md hover:bg-gray-50 dark:hover:bg-gray-600"
            >
              Cancel
            </button>
            <button
              type="button"
              @click="wizardStep = 2"
              :disabled="!formData.interface_role"
              class="px-4 py-2 text-sm font-medium text-white bg-indigo-600 rounded-md hover:bg-indigo-500 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              Next: Configuration
            </button>
          </div>
        </div>

        <!-- Step 2: Configuration -->
        <form v-if="wizardStep === 2" @submit.prevent="submitCreate" class="p-6 space-y-6">
          <!-- Basic Configuration -->
          <Disclosure v-slot="{ open }" defaultOpen>
            <DisclosureButton class="flex w-full justify-between items-center rounded-lg bg-gray-100 dark:bg-gray-700/50 px-4 py-3 text-left text-sm font-medium hover:bg-gray-200 dark:hover:bg-gray-700">
              <span>Basic Configuration</span>
              <ChevronUpIcon :class="[open ? 'rotate-180 transform' : '', 'h-5 w-5 transition-transform duration-200']" />
            </DisclosureButton>
            <DisclosurePanel class="px-4 pt-4 pb-2 space-y-4">
              <!-- Agent Selection - DROPDOWN -->
              <div>
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                  Agent <span class="text-red-500">*</span>
                </label>
                <Menu as="div" class="relative">
                  <MenuButton class="inline-flex w-full justify-between gap-x-1.5 rounded-md bg-white dark:bg-gray-800 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700">
                    {{ selectedAgent ? selectedAgent.name : 'Select Agent' }}
                    <ChevronUpIcon class="-mr-1 h-5 w-5 text-gray-400 rotate-180" aria-hidden="true" />
                  </MenuButton>
                  <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                    <MenuItems class="absolute left-0 z-10 mt-2 w-full origin-top-left rounded-md bg-white dark:bg-gray-800 shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none max-h-60 overflow-auto">
                      <div class="py-1">
                        <MenuItem v-for="agent in agents" :key="agent.id" v-slot="{ active }">
                          <button type="button" @click="selectAgent(agent)" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                            <span :class="[agent.status === 'connected' ? 'bg-green-500' : 'bg-gray-400', 'inline-block w-2 h-2 rounded-full mr-2']"></span>
                            {{ agent.name }}
                          </button>
                        </MenuItem>
                      </div>
                    </MenuItems>
                  </transition>
                </Menu>
                <p v-if="!formData.agent_id" class="mt-1 text-xs text-red-600 dark:text-red-400">Agent selection required</p>
              </div>

              <!-- Interface Name -->
              <div>
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                  Interface Name <span class="text-red-500">*</span>
                </label>
                <input
                  v-model="formData.interface_name"
                  type="text"
                  required
                  placeholder="ovpn0"
                  class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
                />
              </div>

              <!-- Protocol & Port -->
              <div class="grid grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                    Protocol <span class="text-red-500">*</span>
                  </label>
                  <Listbox v-model="formData.protocol">
                    <div class="relative">
                      <ListboxButton class="relative w-full cursor-pointer rounded-md bg-white dark:bg-gray-700 py-2 pl-3 pr-10 text-left border border-gray-300 dark:border-gray-600 focus:outline-none focus:ring-2 focus:ring-indigo-500">
                        <span class="block truncate text-gray-900 dark:text-white">{{ selectedProtocol.label }}</span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                          <ChevronUpIcon class="h-5 w-5 text-gray-400 rotate-180" aria-hidden="true" />
                        </span>
                      </ListboxButton>
                      <transition
                        leave-active-class="transition duration-100 ease-in"
                        leave-from-class="opacity-100"
                        leave-to-class="opacity-0"
                      >
                        <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-white dark:bg-gray-700 py-1 shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none">
                          <ListboxOption
                            v-for="option in protocolOptions"
                            :key="option.value"
                            :value="option.value"
                            v-slot="{ active, selected }"
                            as="template"
                          >
                            <li :class="[active ? 'bg-indigo-600 text-white' : 'text-gray-900 dark:text-gray-100', 'relative cursor-pointer select-none py-2 pl-3 pr-9']">
                              <div>
                                <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">{{ option.label }}</span>
                                <span :class="[active ? 'text-indigo-200' : 'text-gray-500 dark:text-gray-400', 'text-xs']">{{ option.description }}</span>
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
                  <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                    Port <span class="text-red-500">*</span>
                  </label>
                  <div class="relative">
                    <input
                      v-model="formData.listen_port"
                      type="text"
                      required
                      placeholder="1194"
                      @blur="validatePort"
                      :class="[
                        'w-full rounded-md border shadow-sm focus:ring-indigo-500 pr-8',
                        portConflict || !isPortValid
                          ? 'border-red-500 focus:border-red-500'
                          : 'border-gray-300 dark:border-gray-600 focus:border-indigo-500',
                        'bg-white dark:bg-gray-700 text-gray-900 dark:text-white'
                      ]"
                    />
                    <!-- Tailwind Chevron Increment/Decrement Buttons -->
                    <div class="absolute inset-y-0 right-0 flex flex-col border-l border-gray-300 dark:border-gray-600">
                      <button
                        type="button"
                        @click="incrementPort"
                        class="px-2 hover:bg-gray-100 dark:hover:bg-gray-600 flex items-center justify-center flex-1 border-b border-gray-300 dark:border-gray-600 rounded-tr-md transition-colors"
                      >
                        <ChevronUpIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
                      </button>
                      <button
                        type="button"
                        @click="decrementPort"
                        class="px-2 hover:bg-gray-100 dark:hover:bg-gray-600 flex items-center justify-center flex-1 rounded-br-md transition-colors"
                      >
                        <ChevronDownIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
                      </button>
                    </div>
                  </div>
                  <p v-if="portConflict" class="mt-1 text-xs text-red-600 dark:text-red-400">Port {{ formData.listen_port }} bereits belegt</p>
                  <p v-else-if="!isPortValid" class="mt-1 text-xs text-red-600 dark:text-red-400">Port muss zwischen 1-65535 sein</p>
                  <p v-else class="mt-1 text-xs text-gray-500 dark:text-gray-400">Port 1-65535</p>
                </div>
              </div>
            </DisclosurePanel>
          </Disclosure>

          <!-- Network Configuration -->
          <Disclosure v-slot="{ open }" defaultOpen>
            <DisclosureButton class="flex w-full justify-between items-center rounded-lg bg-gray-100 dark:bg-gray-700/50 px-4 py-3 text-left text-sm font-medium hover:bg-gray-200 dark:hover:bg-gray-700">
              <span>Network Configuration</span>
              <ChevronUpIcon :class="[open ? 'rotate-180 transform' : '', 'h-5 w-5 transition-transform duration-200']" />
            </DisclosureButton>
            <DisclosurePanel class="px-4 pt-4 pb-2 space-y-4">
              <!-- Gateway IP/CIDR IPv4 -->
              <div>
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                  Gateway IP/CIDR (IPv4) <span class="text-red-500">*</span>
                </label>
                <input
                  v-model="formData.subnet"
                  type="text"
                  required
                  placeholder="10.100.150.254/24"
                  @blur="checkSubnetConflict"
                  :class="[
                    'w-full rounded-md border shadow-sm focus:ring-indigo-500',
                    !isCIDRValid(formData.subnet) || subnetConflict
                      ? 'border-red-500 focus:border-red-500'
                      : 'border-gray-300 dark:border-gray-600 focus:border-indigo-500',
                    'bg-white dark:bg-gray-700 text-gray-900 dark:text-white'
                  ]"
                />
                <p v-if="subnetConflict" class="mt-1 text-xs text-red-600 dark:text-red-400">
                  Subnet {{ formData.subnet }} kollidiert mit {{ subnetConflict }}
                </p>
                <p v-else-if="!isCIDRValid(formData.subnet) && formData.subnet" class="mt-1 text-xs text-red-600 dark:text-red-400">
                  Ungültige CIDR Notation. Bitte Gateway-IP mit Prefix angeben (z.B. 10.100.150.254/24)
                </p>
                <p v-else class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                  Gateway-IP mit CIDR (z.B. 10.100.150.254/24). Client-Pool: 10.100.150.1-253
                </p>
              </div>

              <!-- VPN Subnet IPv6 -->
              <div>
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                  VPN Subnet (IPv6) <span class="text-gray-400 text-xs">Optional</span>
                </label>
                <input
                  v-model="formData.subnet_ipv6"
                  type="text"
                  placeholder="fd00::/64"
                  :class="[
                    'w-full rounded-md border shadow-sm focus:ring-indigo-500',
                    !isCIDRv6Valid(formData.subnet_ipv6) && formData.subnet_ipv6
                      ? 'border-red-500 focus:border-red-500'
                      : 'border-gray-300 dark:border-gray-600 focus:border-indigo-500',
                    'bg-white dark:bg-gray-700 text-gray-900 dark:text-white'
                  ]"
                />
                <p v-if="!isCIDRv6Valid(formData.subnet_ipv6) && formData.subnet_ipv6" class="mt-1 text-xs text-red-600 dark:text-red-400">
                  Ungültige IPv6 CIDR Notation
                </p>
                <p v-else class="mt-1 text-xs text-gray-500 dark:text-gray-400">IPv6 CIDR Notation (z.B. fd00::/64)</p>
              </div>

              <!-- DNS Servers -->
              <div>
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                  DNS Servers <span class="text-gray-400 text-xs">Optional</span>
                </label>
                <input
                  v-model="formData.dns"
                  type="text"
                  placeholder="8.8.8.8, 8.8.4.4"
                  class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
                />
                <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Komma-separierte DNS Server</p>
              </div>
            </DisclosurePanel>
          </Disclosure>

          <!-- PKI Configuration -->
          <Disclosure v-slot="{ open }">
            <DisclosureButton class="flex w-full justify-between items-center rounded-lg bg-gray-100 dark:bg-gray-700/50 px-4 py-3 text-left text-sm font-medium hover:bg-gray-200 dark:hover:bg-gray-700">
              <span>PKI Configuration</span>
              <ChevronUpIcon :class="[open ? 'rotate-180 transform' : '', 'h-5 w-5 transition-transform duration-200']" />
            </DisclosureButton>
            <DisclosurePanel class="px-4 pt-4 pb-2 space-y-4">
              <!-- CA Selection -->
              <div>
                <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                  Certificate Authority <span class="text-gray-400 text-xs">Optional</span>
                </label>
                <input
                  v-model="formData.ca_id"
                  type="text"
                  placeholder="Leer lassen für neue CA"
                  class="w-full rounded-md border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
                />
                <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">Leer lassen für automatische CA-Erstellung</p>
              </div>
            </DisclosurePanel>
          </Disclosure>

          <!-- Actions Step 2 -->
          <div class="flex justify-between space-x-3 pt-4 border-t border-gray-200 dark:border-gray-700">
            <button
              type="button"
              @click="wizardStep = 1"
              class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-md hover:bg-gray-50 dark:hover:bg-gray-600"
            >
              Zurück
            </button>
            <div class="flex space-x-3">
              <button
                type="button"
                @click="closeCreateModal"
                class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-md hover:bg-gray-50 dark:hover:bg-gray-600"
              >
                Abbrechen
              </button>
              <button
                type="submit"
                :disabled="creating || !canSubmit"
                class="px-4 py-2 text-sm font-medium text-white bg-indigo-600 rounded-md hover:bg-indigo-500 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                {{ creating ? 'Erstelle...' : 'Interface Erstellen' }}
              </button>
            </div>
          </div>
        </form>
      </div>
    </div>
  </div>

  <!-- Edit Interface Modal (reuses same structure as create) -->
  <div v-if="showEditModal && editingInterface" class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center z-50 p-4">
    <div class="bg-white dark:bg-gray-800 rounded-lg max-w-2xl w-full mx-4 max-h-[90vh] overflow-y-auto">
      <!-- Modal Header -->
      <div class="sticky top-0 bg-white dark:bg-gray-800 px-6 py-4 border-b border-gray-200 dark:border-gray-700 z-10">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-lg font-medium text-gray-900 dark:text-white">Edit OpenVPN Interface</h3>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ editingInterface.interface_name }}</p>
          </div>
          <button @click="closeEditModal" class="text-gray-400 hover:text-gray-500">
            <XMarkIcon class="h-6 w-6" />
          </button>
        </div>
      </div>

      <!-- Edit Form -->
      <form @submit.prevent="updateInterface" class="p-6 space-y-6">
        <!-- Protocol -->
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
            Protocol <span class="text-red-500">*</span>
          </label>
          <Listbox v-model="formData.protocol">
            <div class="relative">
              <ListboxButton class="relative w-full cursor-pointer rounded-md bg-white dark:bg-gray-700 py-2 pl-3 pr-10 text-left border border-gray-300 dark:border-gray-600 focus:outline-none focus:ring-2 focus:ring-indigo-500">
                <span class="block truncate text-gray-900 dark:text-white">{{ selectedProtocol.label }}</span>
                <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                  <ChevronUpIcon class="h-5 w-5 text-gray-400 rotate-180" aria-hidden="true" />
                </span>
              </ListboxButton>
              <transition
                leave-active-class="transition duration-100 ease-in"
                leave-from-class="opacity-100"
                leave-to-class="opacity-0"
              >
                <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-white dark:bg-gray-700 py-1 shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none">
                  <ListboxOption
                    v-for="option in protocolOptions"
                    :key="option.value"
                    :value="option.value"
                    v-slot="{ active, selected }"
                    as="template"
                  >
                    <li :class="[active ? 'bg-indigo-600 text-white' : 'text-gray-900 dark:text-gray-100', 'relative cursor-pointer select-none py-2 pl-3 pr-9']">
                      <div>
                        <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">{{ option.label }}</span>
                        <span :class="[active ? 'text-indigo-200' : 'text-gray-500 dark:text-gray-400', 'text-xs']">{{ option.description }}</span>
                      </div>
                    </li>
                  </ListboxOption>
                </ListboxOptions>
              </transition>
            </div>
          </Listbox>
        </div>

        <!-- Listen Port -->
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
            Listen Port <span class="text-red-500">*</span>
          </label>
          <div class="relative">
            <input
              v-model="formData.listen_port"
              type="text"
              required
              placeholder="1194"
              @blur="validatePort"
              :class="[
                'w-full rounded-md border shadow-sm focus:ring-indigo-500 pr-8',
                portConflict || !isPortValid
                  ? 'border-red-500 focus:border-red-500'
                  : 'border-gray-300 dark:border-gray-600 focus:border-indigo-500',
                'bg-white dark:bg-gray-700 text-gray-900 dark:text-white'
              ]"
            />
            <!-- Tailwind Chevron Increment/Decrement Buttons -->
            <div class="absolute inset-y-0 right-0 flex flex-col border-l border-gray-300 dark:border-gray-600">
              <button
                type="button"
                @click="incrementPort"
                class="px-2 hover:bg-gray-100 dark:hover:bg-gray-600 flex items-center justify-center flex-1 border-b border-gray-300 dark:border-gray-600 rounded-tr-md transition-colors"
              >
                <ChevronUpIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
              </button>
              <button
                type="button"
                @click="decrementPort"
                class="px-2 hover:bg-gray-100 dark:hover:bg-gray-600 flex items-center justify-center flex-1 rounded-br-md transition-colors"
              >
                <ChevronDownIcon class="h-3 w-3 text-gray-500 dark:text-gray-400" />
              </button>
            </div>
          </div>
          <p v-if="portConflict" class="mt-1 text-xs text-red-600 dark:text-red-400">Port {{ formData.listen_port }} bereits belegt</p>
          <p v-else-if="!isPortValid" class="mt-1 text-xs text-red-600 dark:text-red-400">Port muss zwischen 1-65535 sein</p>
          <p v-else class="mt-1 text-xs text-gray-500 dark:text-gray-400">Port 1-65535</p>
        </div>

        <!-- Actions -->
        <div class="flex justify-end space-x-3 pt-4 border-t border-gray-200 dark:border-gray-700">
          <button
            type="button"
            @click="closeEditModal"
            class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-md hover:bg-gray-50 dark:hover:bg-gray-600"
          >
            Abbrechen
          </button>
          <button
            type="submit"
            :disabled="creating"
            class="px-4 py-2 text-sm font-medium text-white bg-indigo-600 rounded-md hover:bg-indigo-500 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ creating ? 'Speichere...' : 'Änderungen Speichern' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { GlobeAltIcon, UsersIcon, PlusIcon, XMarkIcon, ChevronUpIcon, ChevronDownIcon, ChevronUpDownIcon, PlayIcon, StopIcon, ArrowPathIcon, PencilIcon, TrashIcon, TableCellsIcon, Squares2X2Icon, MagnifyingGlassIcon, ServerIcon, CheckCircleIcon } from '@heroicons/vue/24/outline'
import { Menu, MenuButton, MenuItems, MenuItem, Listbox, ListboxButton, ListboxOptions, ListboxOption, Disclosure, DisclosureButton, DisclosurePanel, Switch, SwitchGroup, SwitchLabel } from '@headlessui/vue'
import { getOpenVPNInterfaces, createOpenVPNInterface, updateOpenVPNInterface, deleteOpenVPNInterface, startOpenVPNInterface, stopOpenVPNInterface, restartOpenVPNInterface, setOpenVPNAutostart } from '@/services/openvpnApi'
import { formatStatus } from '@/types/openvpn'
import { apiRequest } from '@/config/api'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'

const { showConfirm, showAlert } = useDialog()
const { showToast } = useToast()

const loading = ref(true)
const interfaces = ref([])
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
      iface.subnet?.toLowerCase().includes(searchLower)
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

  return sorted
})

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
  { value: 'udp', label: 'UDP', description: 'Schneller, empfohlen für die meisten Fälle' },
  { value: 'tcp', label: 'TCP', description: 'Zuverlässiger, funktioniert durch restriktive Firewalls' },
  { value: 'udp6', label: 'UDP6', description: 'UDP über IPv6' },
  { value: 'tcp6', label: 'TCP6', description: 'TCP über IPv6' }
]

const formData = ref({
  agent_id: '',
  interface_name: '',
  interface_type: 'server',
  interface_role: '',
  protocol: 'udp',
  listen_port: '1194',
  subnet: '10.100.150.254/24', // Gateway IP/CIDR (will be parsed by agent)
  subnet_ipv6: '',
  dns: '',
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

// Check Port Conflicts
const checkPortConflict = () => {
  const port = parseInt(formData.value.listen_port)

  // Check OpenVPN interfaces
  const openvpnConflict = interfaces.value.some(iface =>
    iface.listen_port === port && iface.agent_id === formData.value.agent_id
  )

  // Check WireGuard interfaces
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
    iface.subnet &&
    cidrOverlaps(subnet, iface.subnet)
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
    agents.value = [{ id: 'agent-privycs-dev', name: 'agent-privycs-dev', status: 'connected', dns: '8.8.8.8, 8.8.4.4' }]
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
      interfaces.value = response.interfaces || []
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
      showToast(response.message || `Interface "${iface.interface_name}" gestartet`, 'success')
    } else {
      showAlert({
        title: 'Fehler beim Starten',
        message: response?.message || `Interface "${iface.interface_name}" konnte nicht gestartet werden`,
        type: 'error'
      })
    }
  } catch (error) {
    console.error('Failed to start interface:', error)
    showAlert({
      title: 'Fehler beim Starten',
      message: `Interface "${iface.interface_name}" konnte nicht gestartet werden:\n${error.message || 'Unbekannter Fehler'}`,
      type: 'error'
    })
  }
}

const stopInterface = async (iface) => {
  try {
    const response = await stopOpenVPNInterface(iface.id)

    if (response && response.success) {
      await loadInterfaces()
      showToast(response.message || `Interface "${iface.interface_name}" gestoppt`, 'success')
    } else {
      showAlert({
        title: 'Fehler beim Stoppen',
        message: response?.message || `Interface "${iface.interface_name}" konnte nicht gestoppt werden`,
        type: 'error'
      })
    }
  } catch (error) {
    console.error('Failed to stop interface:', error)
    showAlert({
      title: 'Fehler beim Stoppen',
      message: `Interface "${iface.interface_name}" konnte nicht gestoppt werden:\n${error.message || 'Unbekannter Fehler'}`,
      type: 'error'
    })
  }
}

const restartInterface = async (iface) => {
  try {
    const response = await restartOpenVPNInterface(iface.id)

    if (response && response.success) {
      await loadInterfaces()
      showToast(response.message || `Interface "${iface.interface_name}" neu gestartet`, 'success')
    } else {
      showAlert({
        title: 'Fehler beim Neustarten',
        message: response?.message || `Interface "${iface.interface_name}" konnte nicht neu gestartet werden`,
        type: 'error'
      })
    }
  } catch (error) {
    console.error('Failed to restart interface:', error)
    showAlert({
      title: 'Fehler beim Neustarten',
      message: `Interface "${iface.interface_name}" konnte nicht neu gestartet werden:\n${error.message || 'Unbekannter Fehler'}`,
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
          ? `Autostart für "${iface.interface_name}" aktiviert`
          : `Autostart für "${iface.interface_name}" deaktiviert`,
        'success'
      )
      // Reload to ensure we have the latest data
      await loadInterfaces()
    } else {
      // Revert on failure
      iface.autostart = oldAutostart
      showAlert({
        title: 'Fehler beim Ändern der Autostart-Einstellung',
        message: response?.message || 'Autostart-Einstellung konnte nicht geändert werden',
        type: 'error'
      })
    }
  } catch (error) {
    // Revert on error
    iface.autostart = oldAutostart
    console.error('Failed to toggle autostart:', error)
    showAlert({
      title: 'Fehler beim Ändern der Autostart-Einstellung',
      message: error.message || 'Unbekannter Fehler',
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
    subnet_ipv6: '',
    dns: iface.push_dns ? iface.push_dns.join(', ') : '',
    ca_id: iface.ca_id || null
  }
  wizardStep.value = 1
  showEditModal.value = true
}

const closeEditModal = () => {
  showEditModal.value = false
  editingInterface.value = null
  wizardStep.value = 1
}

const updateInterface = async () => {
  try {
    creating.value = true

    const payload = {
      interface_type: formData.value.interface_type,
      interface_role: formData.value.interface_role,
      protocol: formData.value.protocol,
      listen_port: parseInt(formData.value.listen_port),
      ca_id: formData.value.ca_id || null
    }

    await updateOpenVPNInterface(editingInterface.value.id, payload)
    await loadInterfaces()
    closeEditModal()
    showToast('Interface erfolgreich aktualisiert', 'success')
  } catch (error) {
    console.error('Failed to update interface:', error)
    showAlert({
      title: 'Fehler beim Aktualisieren',
      message: `Interface konnte nicht aktualisiert werden:\n${error.message || 'Unbekannter Fehler'}`,
      type: 'error'
    })
  } finally {
    creating.value = false
  }
}

const confirmDeleteInterface = async (iface) => {
  const confirmed = await showConfirm({
    title: 'Interface löschen?',
    message: `Möchten Sie das Interface "${iface.interface_name}" wirklich löschen?\n\nDiese Aktion kann nicht rückgängig gemacht werden.`,
    confirmText: 'Löschen',
    cancelText: 'Abbrechen',
    danger: true
  })

  if (!confirmed) return

  try {
    await deleteOpenVPNInterface(iface.id)
    await loadInterfaces()
    showToast(`Interface "${iface.interface_name}" gelöscht`, 'success')
  } catch (error) {
    console.error('Failed to delete interface:', error)
    showAlert({
      title: 'Fehler beim Löschen',
      message: `Interface "${iface.interface_name}" konnte nicht gelöscht werden:\n${error.message || 'Unbekannter Fehler'}`,
      type: 'error'
    })
  }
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
  const confirmed = await showConfirm({
    title: `${count} Interface${count > 1 ? 's' : ''} löschen?`,
    message: `Möchten Sie wirklich ${count} ausgewählte${count > 1 ? '' : 's'} Interface${count > 1 ? 's' : ''} löschen?\n\nDiese Aktion kann nicht rückgängig gemacht werden.`,
    confirmText: 'Alle löschen',
    cancelText: 'Abbrechen',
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
    showToast(`${count} Interface${count > 1 ? 's' : ''} gelöscht: ${interfaceNames}`, 'success')
  } catch (error) {
    console.error('Failed to delete interfaces:', error)
    showAlert({
      title: 'Fehler beim Löschen',
      message: `Einige Interfaces konnten nicht gelöscht werden:\n${error.message || 'Unbekannter Fehler'}`,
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

const selectRole = (role) => {
  formData.value.interface_role = role
  if (role === 'server') {
    formData.value.interface_type = 'server'
    formData.value.listen_port = '1194'
    formData.value.subnet = '10.8.0.254/24'  // Gateway IP/CIDR
  } else if (role === 'routing') {
    formData.value.interface_type = 'p2p'
    formData.value.listen_port = '1195'
    formData.value.subnet = '10.9.0.1/30'  // Gateway IP/CIDR
  } else if (role === 'overlay') {
    formData.value.interface_type = 'server'
    formData.value.listen_port = '1196'
    formData.value.subnet = '10.10.0.254/16'  // Gateway IP/CIDR
  }
}

const selectAgent = (agent) => {
  formData.value.agent_id = agent.id
  // Pre-populate DNS from agent endpoint config
  if (agent.dns && !formData.value.dns) {
    formData.value.dns = agent.dns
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
    subnet: '10.100.150.254/24',  // Gateway IP/CIDR
    subnet_ipv6: '',
    dns: '',
    ca_id: ''
  }
}

const submitCreate = async () => {
  if (!canSubmit.value) {
    showAlert({
      title: 'Validierungsfehler',
      message: 'Bitte beheben Sie alle Validierungsfehler bevor Sie fortfahren.',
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
    alert('Fehler beim Erstellen: ' + (error.message || 'Unbekannter Fehler'))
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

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
                  VPN Exit Points
                </h1>
                <p class="text-sm text-text-secondary">
                  Overlay exit servers across WireGuard, OpenVPN, and IPSec providers
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <div class="flex items-center space-x-2 text-sm text-text-secondary">
              <div class="w-2 h-2 bg-success-500 rounded-full animate-pulse"></div>
              <span>Live</span>
            </div>

            <!-- Add Exit Point Dropdown -->
            <Menu as="div" class="relative inline-block text-left">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700">
                <PlusIcon class="-ml-0.5 h-5 w-5" />
                Add Exit Point
                <ChevronDownIcon class="-mr-1 h-4 w-4" />
              </MenuButton>
              <transition
                enter-active-class="transition ease-out duration-100"
                enter-from-class="transform opacity-0 scale-95"
                enter-to-class="transform opacity-100 scale-100"
                leave-active-class="transition ease-in duration-75"
                leave-from-class="transform opacity-100 scale-100"
                leave-to-class="transform opacity-0 scale-95"
              >
                <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-surface shadow-lg ring-1 ring-border focus:outline-none">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="openAddWireGuardExit"
                        :class="[active ? 'bg-surface-tertiary' : '', 'w-full flex items-center px-4 py-2 text-sm text-text']"
                      >
                        <svg class="mr-3 h-5 w-5" viewBox="0 0 24 24" fill="#88171A">
                          <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272z"/>
                        </svg>
                        WireGuard Peer
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="openAddOpenVPNExit"
                        :class="[active ? 'bg-surface-tertiary' : '', 'w-full flex items-center px-4 py-2 text-sm text-text']"
                      >
                        <svg class="mr-3 h-5 w-5" viewBox="0 0 24 24" fill="#EA7E20">
                          <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                        </svg>
                        OpenVPN Client
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="openAddIPSecExit"
                        :class="[active ? 'bg-surface-tertiary' : '', 'w-full flex items-center px-4 py-2 text-sm text-text']"
                      >
                        <StrongSwanIcon class="mr-3 h-5 w-5 text-info-600 dark:text-info-400" />
                        IPSec Connection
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
      <!-- Stats Overview Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-6 gap-6 mb-8">
        <!-- Total Exits -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Exits</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ totalItems }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <GlobeAltIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">All exit points</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- Healthy -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Healthy</p>
                <p class="mt-3 text-4xl font-bold text-success-600 dark:text-success-400 tabular-nums leading-tight">{{ healthyCount }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <CheckCircleIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Available servers</p>
          </div>
          <div class="h-1 bg-success-500"></div>
        </div>

        <!-- Countries -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Countries</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ countriesCount }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <MapPinIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Geographic coverage</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <!-- WireGuard Exits -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">WireGuard</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ wireguardCount }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-red-100 dark:bg-red-900/30 rounded-lg">
                  <svg class="h-7 w-7" viewBox="0 0 24 24" fill="#88171A">
                    <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                  </svg>
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">WireGuard exits</p>
          </div>
          <div class="h-1" style="background-color: #88171A"></div>
        </div>

        <!-- OpenVPN Exits -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">OpenVPN</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ openvpnCount }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                  <LockClosedIcon class="h-7 w-7 text-warning-600 dark:text-warning-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">OpenVPN exits</p>
          </div>
          <div class="h-1 bg-warning-500"></div>
        </div>

        <!-- IPSec Exits -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">IPSec</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ ipsecCount }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                  <StrongSwanIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">IPSec/IKEv2 exits</p>
          </div>
          <div class="h-1 bg-info-500"></div>
        </div>
      </div>

      <!-- View Toggle and Filter Bar -->
      <div class="mt-8 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div class="flex items-center space-x-2 flex-wrap gap-2">
          <!-- View Toggle (FIRST) -->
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
            <button
              @click="viewMode = 'geo'"
              :class="[
                viewMode === 'geo'
                  ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                  : 'text-text-secondary hover:text-text',
                'rounded-md px-3 py-2 text-sm font-medium'
              ]"
              title="Geo View"
            >
              <MapIcon class="h-5 w-5" />
            </button>
            <button
              @click="viewMode = 'history'; loadHistory()"
              :class="[
                viewMode === 'history'
                  ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                  : 'text-text-secondary hover:text-text',
                'rounded-md px-3 py-2 text-sm font-medium'
              ]"
              title="History"
            >
              <ClockIcon class="h-5 w-5" />
            </button>
          </nav>

          <!-- Search -->
          <div class="relative">
            <MagnifyingGlassIcon class="pointer-events-none absolute left-3 top-1/2 h-5 w-5 -translate-y-1/2 text-text-tertiary" />
            <input
              type="text"
              v-model="filters.search"
              placeholder="Search exit points..."
              class="block w-64 rounded-lg border-0 py-2 pl-10 pr-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-background"
            />
          </div>

          <!-- Interface Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
              {{ interfaceLabel }}
              <ChevronDownIcon class="-mr-1 size-5 text-text-secondary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg max-h-64 overflow-y-auto">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.interface_name = null" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ServerStackIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                      All Interfaces
                    </button>
                  </MenuItem>
                  <MenuItem v-for="iface in uniqueInterfaceNames" :key="iface" v-slot="{ active }">
                    <button @click="filters.interface_name = iface" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <GlobeAltIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                      {{ iface }}
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>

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
                      <GlobeAltIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                      All Protocols
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.protocol = 'wireguard'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <span class="mr-3 flex h-5 w-5 items-center justify-center rounded font-bold text-[9px] text-white" style="background-color: #88171A">W</span>
                      WireGuard
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.protocol = 'openvpn'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <span class="mr-3 flex h-5 w-5 items-center justify-center rounded font-bold text-[9px] text-white" style="background-color: #EA7E20">O</span>
                      OpenVPN
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.protocol = 'ipsec'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <StrongSwanIcon :class="[active ? 'text-info-600 dark:text-info-400' : 'text-info-500', 'mr-3 size-5']" />
                      IPSec
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>

          <!-- Health Status Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
              {{ healthLabel }}
              <ChevronDownIcon class="-mr-1 size-5 text-text-secondary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute left-0 z-10 mt-2 w-48 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.health_status = null" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <SignalIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                      All Status
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.health_status = 'online'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <CheckCircleIcon :class="['mr-3 size-5 text-success-500']" />
                      Online
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.health_status = 'degraded'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ExclamationCircleIcon :class="['mr-3 size-5 text-warning-500']" />
                      Degraded
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.health_status = 'offline'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <XCircleIcon :class="['mr-3 size-5 text-text-tertiary']" />
                      Offline
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>
        </div>
      </div>

      <!-- Loading State - Only show for table/cards, not geo (geo has own loading) -->
      <div v-if="loading && viewMode !== 'geo'" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
            <p class="mt-2 text-sm text-text-secondary">Loading exit points...</p>
          </div>
        </div>
      </div>

      <!-- Error State - Only show for table/cards, not geo or history (they have own states) -->
      <div v-else-if="error && viewMode !== 'geo' && viewMode !== 'history'" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <p class="text-sm text-error-600 dark:text-error-400">{{ error }}</p>
            <button
              @click="fetchExitPoints"
              class="mt-4 inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
            >
              <ArrowPathIcon class="h-4 w-4" />
              Retry
            </button>
          </div>
        </div>
      </div>

      <!-- Table View -->
      <div v-else-if="viewMode === 'table' && sortedExits.length > 0" class="mt-8 pb-12">
        <div class="bg-surface rounded-xl shadow-sm border border-border overflow-hidden">
          <div class="p-6 border-b border-border">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-lg font-semibold text-text">Exit Points</h3>
                <p class="mt-1 text-sm text-text-secondary">{{ totalItems }} exit point(s) total</p>
              </div>
              <div v-if="totalPages > 1" class="flex items-center space-x-2">
                <span class="text-sm text-text-secondary">{{ currentPage }} / {{ totalPages }}</span>
                <button
                  @click="currentPage = Math.max(1, currentPage - 1)"
                  :disabled="currentPage <= 1"
                  class="p-1.5 rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                  title="Previous page"
                >
                  <ChevronLeftIcon class="h-5 w-5" />
                </button>
                <button
                  @click="currentPage = Math.min(totalPages, currentPage + 1)"
                  :disabled="currentPage >= totalPages"
                  class="p-1.5 rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                  title="Next page"
                >
                  <ChevronRightIcon class="h-5 w-5" />
                </button>
              </div>
            </div>
          </div>
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-border">
              <thead class="bg-surface-secondary">
                <tr>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('exit_name')" class="group inline-flex items-center">
                      Exit Point
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'exit_name' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'exit_name' && sortOrder === 'asc'" class="h-4 w-4" />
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
                      Provider
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'interface_name' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'interface_name' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('country_code')" class="group inline-flex items-center">
                      Location
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'country_code' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'country_code' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Endpoint</th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('latency_ms')" class="group inline-flex items-center">
                      Latency
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'latency_ms' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'latency_ms' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('health_status')" class="group inline-flex items-center">
                      Status
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'health_status' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'health_status' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">
                    Actions
                  </th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr v-for="exit in paginatedExits" :key="`${exit.protocol}-${exit.id}`" class="hover:bg-surface-secondary transition-colors">
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex items-center">
                      <div
                        class="flex-shrink-0 h-8 w-8 rounded-full flex items-center justify-center"
                        :class="exit.is_connected ? 'bg-success-100 dark:bg-success-900/30' : 'bg-surface-tertiary'"
                      >
                        <GlobeAltIcon
                          class="h-4 w-4"
                          :class="exit.is_connected ? 'text-success-600 dark:text-success-400' : 'text-text-secondary'"
                        />
                      </div>
                      <div class="ml-3">
                        <div class="text-sm font-medium text-text flex items-center gap-1.5">
                          {{ exit.exit_name }}
                          <span v-if="exit.dns_only" class="inline-flex items-center rounded px-1.5 py-0.5 text-[10px] font-medium bg-info-100 text-info-700 dark:bg-info-900/30 dark:text-info-300">DNS</span>
                        </div>
                        <div class="text-xs text-text-secondary font-mono">
                          {{ exit.id }}
                        </div>
                      </div>
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex items-center" :title="getProtocolDisplayName(exit.protocol)">
                      <!-- WireGuard Official Logo (brand color: #88171A) -->
                      <svg v-if="exit.protocol === 'wireguard'" class="h-5 w-5" viewBox="0 0 24 24" fill="#88171A">
                        <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                      </svg>
                      <!-- OpenVPN Official Logo (brand color: #EA7E20) -->
                      <svg v-else-if="exit.protocol === 'openvpn'" class="h-5 w-5" viewBox="0 0 24 24" fill="#EA7E20">
                        <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                      </svg>
                      <!-- IPSec Icon (info color: #0066CC) -->
                      <StrongSwanIcon v-else class="h-5 w-5 text-info-600 dark:text-info-400" />
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">
                    <div v-if="exit.interface_name">
                      {{ exit.interface_name }}
                    </div>
                    <div v-else class="text-text-tertiary">Not assigned</div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div v-if="exit.country_code" class="flex items-center space-x-2">
                      <div
                        class="cursor-pointer"
                        @mouseenter="showTooltip($event, exit)"
                        @mouseleave="hideTooltip"
                      >
                        <FlagIcon
                          :country-code="exit.country_code"
                          :country-name="getCountryName(exit.country_code)"
                          :show-tooltip="false"
                          size="md"
                        />
                      </div>
                      <span class="text-sm text-text">{{ exit.city || getCountryName(exit.country_code) }}</span>
                    </div>
                    <span v-else class="text-sm text-text-tertiary">-</span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary font-mono">
                    {{ formatEndpoint(exit.endpoint) }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <!-- Only show latency if exit is connected/healthy -->
                    <span v-if="exit.latency_ms && (exit.is_connected || exit.health_status === 'healthy')" :class="getLatencyClass(exit.latency_ms)">
                      {{ exit.latency_ms }}ms
                    </span>
                    <span v-else class="text-text-secondary">-</span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex items-center space-x-2">
                      <span
                        class="w-2 h-2 rounded-full"
                        :class="getExitStatusIndicator(exit).dotClass"
                      ></span>
                      <span class="text-sm" :class="getExitStatusIndicator(exit).textClass">
                        {{ getExitStatusIndicator(exit).label }}
                      </span>
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-right">
                    <button
                      @click="handleExitPointClick(exit)"
                      class="text-primary-600 hover:text-primary-500 dark:text-primary-400 dark:hover:text-primary-300"
                      title="Edit exit point"
                    >
                      <PencilIcon class="h-4 w-4" />
                    </button>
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
      <div v-else-if="viewMode === 'cards' && sortedExits.length > 0" class="mt-8 pb-12">
        <!-- Card View Header with Pagination -->
        <div class="flex items-center justify-between mb-6">
          <div>
            <h3 class="text-lg font-semibold text-text">Exit Points</h3>
            <p class="text-sm text-text-secondary">{{ sortedExits.length }} exit point(s) total</p>
          </div>
          <div v-if="totalPages > 1" class="flex items-center space-x-2">
            <span class="text-sm text-text-secondary">{{ currentPage }} / {{ totalPages }}</span>
            <button
              @click="currentPage = Math.max(1, currentPage - 1)"
              :disabled="currentPage <= 1"
              class="p-1.5 rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
              title="Previous page"
            >
              <ChevronLeftIcon class="h-5 w-5" />
            </button>
            <button
              @click="currentPage = Math.min(totalPages, currentPage + 1)"
              :disabled="currentPage >= totalPages"
              class="p-1.5 rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
              title="Next page"
            >
              <ChevronRightIcon class="h-5 w-5" />
            </button>
          </div>
        </div>

        <ul role="list" class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
          <li
            v-for="exit in paginatedExits"
            :key="`card-${exit.protocol}-${exit.id}`"
            class="col-span-1 flex flex-col divide-y divide-border/20 card text-center hover:shadow-md transition-all"
          >
            <div class="flex flex-1 flex-col p-6">
              <!-- Icon -->
              <div class="mx-auto flex-shrink-0">
                <div
                  class="h-16 w-16 rounded-full flex items-center justify-center"
                  :class="exit.is_connected ? 'bg-success-100 dark:bg-success-900/30' : 'bg-surface-tertiary'"
                >
                  <GlobeAltIcon
                    class="h-8 w-8"
                    :class="exit.is_connected ? 'text-success-600 dark:text-success-400' : 'text-text-secondary'"
                  />
                </div>
              </div>

              <!-- Exit Name -->
              <h3 class="mt-6 text-sm font-semibold text-text">{{ exit.exit_name }}</h3>

              <dl class="mt-1 flex grow flex-col justify-between">
                <!-- Protocol -->
                <dt class="sr-only">Protocol</dt>
                <dd class="text-xs text-text-secondary flex items-center justify-center space-x-1">
                  <span>{{ getProtocolDisplayName(exit.protocol) }}</span>
                </dd>

                <!-- Provider Interface -->
                <dt class="sr-only">Provider</dt>
                <dd class="mt-3 text-xs text-text-secondary flex items-center justify-center space-x-1">
                  <GlobeAltIcon class="h-3 w-3" />
                  <span>{{ exit.interface_name || 'Not assigned' }}</span>
                </dd>

                <!-- ID -->
                <dt class="sr-only">ID</dt>
                <dd class="mt-3 text-xs text-text-secondary font-mono">
                  {{ exit.id }}
                </dd>

                <!-- Status -->
                <dd class="mt-3 flex justify-center items-center gap-2 flex-wrap">
                  <span
                    :class="getExitStatusBadge(exit)"
                    class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset"
                  >
                    {{ getExitStatusIndicator(exit).label }}
                  </span>
                </dd>

                <!-- Location with Flag -->
                <dd class="mt-3 text-xs text-text-secondary">
                  <div
                    v-if="exit.country_code"
                    class="flex items-center justify-center space-x-2 cursor-pointer rounded-md px-2 py-1 transition-colors hover:bg-surface-tertiary"
                    @mouseenter="showTooltip($event, exit)"
                    @mouseleave="hideTooltip"
                  >
                    <FlagIcon
                      :country-code="exit.country_code"
                      :country-name="getCountryName(exit.country_code)"
                      :show-tooltip="false"
                      size="md"
                    />
                    <span>{{ exit.city || getCountryName(exit.country_code) }}</span>
                  </div>
                  <div v-else class="text-text-tertiary">No location</div>
                </dd>

                <!-- Latency -->
                <dd v-if="exit.latency_ms && (exit.is_connected || exit.health_status === 'healthy')" class="mt-3 text-xs">
                  <span :class="getLatencyClass(exit.latency_ms)">{{ exit.latency_ms }}ms latency</span>
                </dd>
              </dl>
            </div>

            <!-- Card Actions -->
            <div>
              <div class="-mt-px flex divide-x divide-border/20">
                <!-- Edit -->
                <div class="flex w-0 flex-1">
                  <button
                    type="button"
                    @click="handleExitPointClick(exit)"
                    class="relative inline-flex w-0 flex-1 items-center justify-center rounded-bl-lg border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-secondary-50 dark:hover:bg-secondary-900/20 transition-colors"
                    title="Edit Exit Point"
                  >
                    <PencilIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </div>
              </div>
            </div>
          </li>
        </ul>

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

      <!-- Geo View - Full height container (always render when geo mode, has own loading/error) -->
      <div v-if="viewMode === 'geo'" class="mt-8 pb-12" style="min-height: 70vh;">
        <UnifiedGeoGraph
          mode="exits"
          :protocol="filters.protocol || 'all'"
          :health-status="filters.health_status"
          title="Exit Points Geographic Distribution"
          subtitle="Geographic distribution of VPN exit points - Click on markers to edit"
          :search-term="filters.search"
          @exit-click="handleExitPointClick"
        />
      </div>

      <!-- History View -->
      <div v-if="viewMode === 'history'" class="mt-8 pb-12">
        <!-- History Filters -->
        <div class="mb-6 flex flex-col sm:flex-row sm:items-center gap-4">
          <!-- Active Filter Badge -->
          <div v-if="historyFilters.eventType" class="flex items-center gap-2">
            <span class="inline-flex items-center gap-x-1.5 rounded-full px-3 py-1.5 text-sm font-medium bg-primary-100 text-primary-700 dark:bg-primary-900 dark:text-primary-300">
              <span>Filtered: {{ historyEventTypeLabels[historyFilters.eventType] }}</span>
              <button @click="filterByEventType(historyFilters.eventType)" class="hover:text-primary-900 dark:hover:text-primary-100">
                <XMarkIcon class="h-4 w-4" />
              </button>
            </span>
          </div>

          <!-- Event Type Filter - Headless UI Dropdown -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-background px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-secondary">
              {{ historyFilters.eventType ? historyEventTypeLabels[historyFilters.eventType] : 'All Events' }}
              <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="historyFilters.eventType = ''; loadHistory()" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ClockIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      All Events
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="historyFilters.eventType = 'health_change'; loadHistory()" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <HeartIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      Health Changes
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="historyFilters.eventType = 'client_assignment'; loadHistory()" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <UserGroupIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      Client Assignments
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="historyFilters.eventType = 'client_reroute'; loadHistory()" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ArrowPathRoundedSquareIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                      Client Reroutes
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>

          <!-- Time Range Filter - Button Group -->
          <div class="flex rounded-lg bg-surface-tertiary p-1">
            <button
              v-for="range in historyTimeRanges"
              :key="range.value"
              @click="historyFilters.hours = range.value; loadHistory()"
              :class="[
                'px-4 py-2 text-sm font-medium rounded-md transition-all duration-200',
                historyFilters.hours === range.value
                  ? 'bg-surface text-text shadow-sm'
                  : 'text-text-secondary hover:text-text'
              ]"
            >
              {{ range.label }}
            </button>
          </div>

          <!-- Spacer -->
          <div class="flex-1"></div>

          <!-- Refresh Button -->
          <button
            @click="loadHistory()"
            :disabled="historyLoading"
            class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': historyLoading }" />
            Refresh
          </button>

          <!-- Export Button -->
          <button
            @click="exportHistoryToCSV"
            :disabled="historyData.length === 0"
            class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <ArrowDownTrayIcon class="h-4 w-4" />
            Export CSV
          </button>
        </div>

        <!-- Stats Cards - Clickable to filter table -->
        <div class="grid grid-cols-1 md:grid-cols-3 gap-4 mb-6">
          <!-- Health Changes Card -->
          <button
            @click="filterByEventType('health_change')"
            class="bg-surface rounded-lg shadow-sm border border-border p-4 text-left transition-all hover:shadow-md hover:border-success-300 dark:hover:border-success-600 cursor-pointer group"
            :class="{ 'ring-2 ring-success-500 border-success-500': historyFilters.eventType === 'health_change' }"
            title="Exit-Point Status Changes (healthy/unhealthy/offline)"
          >
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <HeartIcon class="h-8 w-8 text-success-500 group-hover:scale-110 transition-transform" />
              </div>
              <div class="ml-4">
                <p class="text-sm font-medium text-text-secondary">Health Changes</p>
                <p class="text-2xl font-semibold text-text">{{ historyStats.healthChanges }}</p>
                <p class="text-xs text-text-tertiary mt-1">Click to filter</p>
              </div>
            </div>
          </button>

          <!-- Client Reroutes Card -->
          <button
            @click="filterByEventType('client_reroute')"
            class="bg-surface rounded-lg shadow-sm border border-border p-4 text-left transition-all hover:shadow-md hover:border-primary-300 dark:hover:border-primary-600 cursor-pointer group"
            :class="{ 'ring-2 ring-primary-500 border-primary-500': historyFilters.eventType === 'client_reroute' }"
            title="Clients rerouted to different exit (when old exit became unhealthy)"
          >
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <ArrowPathRoundedSquareIcon class="h-8 w-8 text-primary-500 group-hover:scale-110 transition-transform" />
              </div>
              <div class="ml-4">
                <p class="text-sm font-medium text-text-secondary">Client Reroutes</p>
                <p class="text-2xl font-semibold text-text">{{ historyStats.reroutes }}</p>
                <p class="text-xs text-text-tertiary mt-1">Click to filter</p>
              </div>
            </div>
          </button>

          <!-- Client Assignments Card -->
          <button
            @click="filterByEventType('client_assignment')"
            class="bg-surface rounded-lg shadow-sm border border-border p-4 text-left transition-all hover:shadow-md hover:border-secondary-300 dark:hover:border-secondary-600 cursor-pointer group"
            :class="{ 'ring-2 ring-secondary-500 border-secondary-500': historyFilters.eventType === 'client_assignment' }"
            title="First-time client assignments to an exit point"
          >
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <UserGroupIcon class="h-8 w-8 text-secondary-500 group-hover:scale-110 transition-transform" />
              </div>
              <div class="ml-4">
                <p class="text-sm font-medium text-text-secondary">Initial Assignments</p>
                <p class="text-2xl font-semibold text-text">{{ historyStats.assignments }}</p>
                <p class="text-xs text-text-tertiary mt-1">Click to filter</p>
              </div>
            </div>
          </button>
        </div>

        <!-- Loading State -->
        <div v-if="historyLoading" class="card p-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
          <p class="mt-2 text-sm text-text-secondary">Loading history...</p>
        </div>

        <!-- Error State -->
        <div v-else-if="historyError" class="card p-12 text-center">
          <p class="text-sm text-error-600 dark:text-error-400">{{ historyError }}</p>
          <button
            @click="loadHistory()"
            class="mt-4 inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white hover:bg-primary-500"
          >
            <ArrowPathIcon class="h-4 w-4" />
            Retry
          </button>
        </div>

        <!-- History Table -->
        <div v-else-if="sortedHistoryData.length > 0" class="card">
          <div class="p-6 border-b border-border">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-lg font-semibold text-text">History Entries</h3>
                <p class="mt-1 text-sm text-text-secondary">{{ historyTotalCount }} total entries</p>
              </div>
              <div v-if="historyTotalPages > 1" class="flex items-center space-x-2">
                <span class="text-sm text-text-secondary">{{ historyCurrentPage }} / {{ historyTotalPages }}</span>
                <button
                  @click="historyPreviousPage"
                  :disabled="historyCurrentPage <= 1"
                  class="p-1.5 rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                >
                  <ChevronLeftIcon class="h-5 w-5" />
                </button>
                <button
                  @click="historyNextPage"
                  :disabled="historyCurrentPage >= historyTotalPages"
                  class="p-1.5 rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                >
                  <ChevronRightIcon class="h-5 w-5" />
                </button>
              </div>
            </div>
          </div>

          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-border">
              <thead class="bg-surface-secondary">
                <tr>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortHistoryBy('created_at')" class="group inline-flex items-center cursor-pointer hover:text-text transition-colors">
                      Timestamp
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                        <ChevronDownIcon v-if="historySortColumn === 'created_at' && historySortOrder === 'desc'" class="h-5 w-5 text-primary-500" />
                        <ChevronUpIcon v-else-if="historySortColumn === 'created_at' && historySortOrder === 'asc'" class="h-5 w-5 text-primary-500" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 opacity-0 group-hover:opacity-100 transition-opacity" />
                      </span>
                    </button>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortHistoryBy('event_type')" class="group inline-flex items-center cursor-pointer hover:text-text transition-colors">
                      Event
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                        <ChevronDownIcon v-if="historySortColumn === 'event_type' && historySortOrder === 'desc'" class="h-5 w-5 text-primary-500" />
                        <ChevronUpIcon v-else-if="historySortColumn === 'event_type' && historySortOrder === 'asc'" class="h-5 w-5 text-primary-500" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 opacity-0 group-hover:opacity-100 transition-opacity" />
                      </span>
                    </button>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Exit Point</th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Summary</th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortHistoryBy('latency_ms')" class="group inline-flex items-center cursor-pointer hover:text-text transition-colors">
                      Latency
                      <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text">
                        <ChevronDownIcon v-if="historySortColumn === 'latency_ms' && historySortOrder === 'desc'" class="h-5 w-5 text-primary-500" />
                        <ChevronUpIcon v-else-if="historySortColumn === 'latency_ms' && historySortOrder === 'asc'" class="h-5 w-5 text-primary-500" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 opacity-0 group-hover:opacity-100 transition-opacity" />
                      </span>
                    </button>
                  </th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr v-for="entry in sortedHistoryData" :key="entry.id" class="hover:bg-surface-secondary transition-colors">
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-text">
                    <div class="flex flex-col">
                      <span class="font-medium">{{ formatHistoryDate(entry.created_at) }}</span>
                      <span class="text-text-tertiary text-xs">{{ formatHistoryTime(entry.created_at) }}</span>
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span :class="[
                      'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ring-1 ring-inset',
                      getHealthChangeBadgeClass(entry)
                    ]">
                      {{ formatHealthChangeLabel(entry) }}
                    </span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex items-center space-x-2">
                      <FlagIcon v-if="entry.exit_country" :country-code="entry.exit_country" size="lg" :show-tooltip="true" />
                      <div class="flex flex-col">
                        <span class="text-sm font-medium text-text">{{ entry.exit_peer_name || entry.peer_name || '-' }}</span>
                        <span v-if="entry.exit_endpoint" class="text-sm text-text-secondary font-mono">{{ entry.exit_endpoint }}</span>
                      </div>
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <!-- Status transition for health changes -->
                    <div v-if="entry.event_type === 'health_change' && (entry.old_status || entry.new_status)" class="flex items-center gap-2">
                      <span class="text-sm text-text-secondary">{{ entry.old_status || 'unknown' }}</span>
                      <ArrowsRightLeftIcon class="h-4 w-4 text-text-tertiary" />
                      <span :class="[
                        'text-sm font-medium',
                        entry.new_status === 'healthy' || entry.new_status === 'connected' ? 'text-success-600 dark:text-success-400' :
                        entry.new_status === 'degraded' ? 'text-warning-600 dark:text-warning-400' :
                        entry.new_status === 'unhealthy' ? 'text-warning-600 dark:text-warning-400' :
                        entry.new_status === 'offline' ? 'text-error-600 dark:text-error-400' :
                        'text-text-secondary'
                      ]">{{ entry.new_status || 'unknown' }}</span>
                    </div>
                    <!-- Trigger for other events -->
                    <span v-else-if="entry.trigger_reason" :class="[
                      'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ring-1 ring-inset',
                      getTriggerBadgeClass(entry.trigger_reason)
                    ]">
                      {{ formatTrigger(entry.trigger_reason) }}
                    </span>
                    <span v-else class="text-sm text-text-tertiary">-</span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div v-if="entry.latency_ms && entry.latency_ms > 0" class="flex items-center gap-1.5">
                      <span :class="getLatencyClass(entry.latency_ms)" class="text-sm font-mono">
                        {{ entry.latency_ms.toFixed(1) }} ms
                      </span>
                      <div class="w-16 h-1.5 bg-surface-tertiary rounded-full overflow-hidden">
                        <div
                          :class="getLatencyBarClass(entry.latency_ms)"
                          class="h-full rounded-full transition-all"
                          :style="{ width: Math.min(100, (entry.latency_ms / 300) * 100) + '%' }"
                        ></div>
                      </div>
                    </div>
                    <span v-else class="text-sm text-text-tertiary">-</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Empty State -->
        <div v-else class="card p-12 text-center">
          <ClockIcon class="mx-auto h-12 w-12 text-text-secondary" />
          <h3 class="mt-2 text-sm font-semibold text-text">No events</h3>
          <p class="mt-1 text-sm text-text-secondary">Health changes and routing events will appear here.</p>
        </div>
      </div>

      <!-- Empty State - Only for table/cards (not geo or history which have their own empty states) -->
      <div v-else-if="viewMode !== 'geo' && viewMode !== 'history' && sortedExits.length === 0" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-surface">
            <GlobeAltIcon class="mx-auto h-12 w-12 text-text-tertiary" />
            <h3 class="mt-2 text-sm font-semibold text-text">No exit points found</h3>
            <p class="mt-1 text-sm text-text-secondary">No VPN exit points match your current filters.</p>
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

    <!-- WireGuard Exit Point Edit Modal -->
    <div v-if="showWgEditModal" class="fixed inset-0 z-50 overflow-y-auto" aria-labelledby="wg-modal-title" role="dialog" aria-modal="true">
      <div class="flex min-h-screen items-end justify-center px-4 pb-20 pt-4 text-center sm:block sm:p-0">
        <div class="fixed inset-0 bg-black bg-opacity-50 transition-opacity" aria-hidden="true" @click="closeWgEditModal"></div>
        <span class="hidden sm:inline-block sm:h-screen sm:align-middle" aria-hidden="true">&#8203;</span>
        <div class="relative inline-block transform rounded-lg bg-surface px-4 pb-4 pt-5 text-left align-bottom shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6 sm:align-middle">
          <div class="absolute right-0 top-0 pr-4 pt-4">
            <button type="button" @click="closeWgEditModal" class="rounded-md bg-surface text-text-secondary hover:text-text focus:outline-none">
              <XMarkIcon class="h-6 w-6" />
            </button>
          </div>
          <div>
            <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/30">
              <PencilIcon class="h-6 w-6 text-primary-600" />
            </div>
            <div class="mt-3 text-center sm:mt-5">
              <h3 class="text-base font-semibold leading-6 text-text" id="wg-modal-title">
                Edit WireGuard Exit Point
              </h3>
              <p class="mt-2 text-sm text-text-secondary">
                Update configuration for {{ editingWgPeer?.peer_name || 'exit point' }}
              </p>
            </div>
          </div>

          <form @submit.prevent="saveWgPeer" class="mt-5 sm:mt-6 space-y-4">
            <!-- Status indicator -->
            <div class="flex items-center gap-2 p-3 rounded-md" :class="editingWgPeer?.is_connected ? 'bg-success-50 dark:bg-success-900/20' : 'bg-error-50 dark:bg-error-900/20'">
              <span class="flex h-2 w-2 rounded-full" :class="editingWgPeer?.is_connected ? 'bg-success-500' : 'bg-error-500'"></span>
              <span class="text-sm font-medium" :class="editingWgPeer?.is_connected ? 'text-success-700 dark:text-success-300' : 'text-error-700 dark:text-error-300'">
                {{ editingWgPeer?.is_connected ? 'Connected' : 'Disconnected' }}
              </span>
              <span v-if="editingWgPeer?.country_code" class="ml-auto text-xs text-text-secondary">
                {{ editingWgPeer.country_code }}
              </span>
            </div>

            <!-- Read-only info -->
            <div class="space-y-2 text-sm">
              <div class="flex justify-between">
                <span class="text-text-secondary">Endpoint</span>
                <span class="font-mono text-text">{{ editingWgPeer?.endpoint || '-' }}</span>
              </div>
              <div class="flex justify-between">
                <span class="text-text-secondary">Allowed IPs</span>
                <span class="font-mono text-text">{{ editingWgPeer?.allowed_ips || '-' }}</span>
              </div>
            </div>

            <div class="flex items-center gap-3 p-3 rounded-md bg-surface-secondary">
              <input
                id="dns-only-toggle"
                v-model="wgFormData.dns_only"
                type="checkbox"
                class="h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-500"
              />
              <div>
                <label for="dns-only-toggle" class="text-sm font-medium text-text cursor-pointer">DNS Only</label>
                <p class="text-xs text-text-tertiary">Exclude from standard overlay routing. Only used for DNS routing policies.</p>
              </div>
            </div>

            <div class="mt-5 sm:mt-6 flex gap-3">
              <button
                type="button"
                @click="closeWgEditModal"
                class="flex-1 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary"
              >
                Cancel
              </button>
              <button
                type="submit"
                class="flex-1 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
              >
                Save Changes
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>

    <!-- OpenVPN Exit Point Edit Modal -->
    <AddExitModal
      v-if="showOvpnEditModal && editingOvpnProvider"
      :provider="editingOvpnProvider"
      :exit="editingOvpnExit"
      @close="showOvpnEditModal = false; editingOvpnExit = null; editingOvpnProvider = null"
      @updated="handleOvpnExitUpdated"
    />

    <!-- Add Exit Point Modals -->
    <AddSimplePeerModal
      :open="showAddWgModal"
      :interfaces="wgInterfaces"
      :users="wgUsers"
      @close="showAddWgModal = false"
      @created="handleExitCreated"
    />

    <AddExitModal
      v-if="showAddOvpnModal"
      @close="showAddOvpnModal = false"
      @created="handleExitCreated"
    />

    <AddIPSecExitModal
      v-if="showAddIPSecModal"
      :open="showAddIPSecModal"
      @close="showAddIPSecModal = false"
      @created="handleExitCreated"
    />
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import GeolocationTooltip from '@/components/ui/GeolocationTooltip.vue'
import UnifiedGeoGraph from '@/components/unified/UnifiedGeoGraph.vue'
import AddExitModal from '@/components/openvpn-overlay/AddExitModal.vue'
import { useToast } from '@/composables/useToast'
import {
  GlobeAltIcon,
  ArrowPathIcon,
  MagnifyingGlassIcon,
  SignalIcon,
  ShieldCheckIcon,
  LockClosedIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  CheckCircleIcon,
  ExclamationCircleIcon,
  MapPinIcon,
  TableCellsIcon,
  Squares2X2Icon,
  MapIcon,
  XMarkIcon,
  PencilIcon,
  UsersIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ClockIcon,
  ArrowsRightLeftIcon,
  BoltIcon,
  ExclamationTriangleIcon,
  XCircleIcon,
  HeartIcon,
  ArrowPathRoundedSquareIcon,
  UserGroupIcon,
  ArrowDownTrayIcon,
  PlusIcon,
  ServerStackIcon
} from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import AddSimplePeerModal from '@/components/peers/AddSimplePeerModal.vue'
import AddIPSecExitModal from '@/components/ipsec/AddIPSecExitModal.vue'
import { formatDistanceToNow, parseISO, format } from 'date-fns'
import unifiedVpnApi from '@/services/unifiedVpnApi'
import { apiRequest } from '@/config/api'
import { getInterfaces } from '@/services/interfacesApi'
import * as openvpnOverlayApi from '@/services/openvpnOverlayApi'
import * as overlayApi from '@/services/overlayApi'

// Router and Toast
const router = useRouter()
const { showToast } = useToast()

// Edit modal state for WireGuard
const showWgEditModal = ref(false)
const editingWgPeer = ref(null)
const wgFormData = reactive({
  peer_name: '',
  endpoint: '',
  allowed_ips: '',
  dns_only: false
})

// Edit modal state for OpenVPN
const showOvpnEditModal = ref(false)
const editingOvpnExit = ref(null)
const editingOvpnProvider = ref(null)

// Add exit point modal state
const showAddWgModal = ref(false)
const showAddOvpnModal = ref(false)
const showAddIPSecModal = ref(false)
const wgInterfaces = ref([])
const wgUsers = ref([])

async function openAddWireGuardExit() {
  try {
    const [ifaceData, userData] = await Promise.all([
      getInterfaces(),
      apiRequest('/api/v1/users')
    ])
    const ifaces = Array.isArray(ifaceData) ? ifaceData : (ifaceData.interfaces || [])
    wgInterfaces.value = ifaces.filter(i => i.interface_role === 'overlay_providers')
    wgUsers.value = userData.users || []
  } catch (error) {
    console.error('Failed to load WireGuard data:', error)
  }
  showAddWgModal.value = true
}

function openAddOpenVPNExit() {
  showAddOvpnModal.value = true
}

function openAddIPSecExit() {
  showAddIPSecModal.value = true
}

function handleExitCreated() {
  showAddWgModal.value = false
  showAddOvpnModal.value = false
  showAddIPSecModal.value = false
  fetchExitPoints()
}

// Country name mapping
const countryNames = {
  AT: 'Austria', AU: 'Australia', BE: 'Belgium', BR: 'Brazil', CA: 'Canada',
  CH: 'Switzerland', CZ: 'Czech Republic', DE: 'Germany', DK: 'Denmark',
  ES: 'Spain', FI: 'Finland', FR: 'France', GB: 'United Kingdom', GR: 'Greece',
  HK: 'Hong Kong', HU: 'Hungary', IE: 'Ireland', IL: 'Israel', IN: 'India',
  IT: 'Italy', JP: 'Japan', KR: 'South Korea', MX: 'Mexico', NL: 'Netherlands',
  NO: 'Norway', NZ: 'New Zealand', PL: 'Poland', PT: 'Portugal', RO: 'Romania',
  RU: 'Russia', SE: 'Sweden', SG: 'Singapore', TR: 'Turkey', TW: 'Taiwan',
  UA: 'Ukraine', US: 'United States', ZA: 'South Africa'
}

// State
const loading = ref(false)
const error = ref(null)
const exits = ref([])
const currentPage = ref(1)
const pageSize = ref(20)
const totalItems = ref(0)
const viewMode = ref('table')
const stats = ref({
  healthy_exits: 0,
  countries_count: 0,
  wireguard_count: 0,
  openvpn_count: 0,
  ipsec_count: 0
})

// History state
const historyLoading = ref(false)
const historyError = ref('')
const historyData = ref([])
const historyTotalCount = ref(0)
const historyCurrentPage = ref(1)
const historyPageSize = ref(50)
const historyStatsFromApi = ref(null)
const historyFilters = ref({
  eventType: '',
  hours: '24'
})
const historySortColumn = ref('created_at')
const historySortOrder = ref('desc')

const historyTimeRanges = [
  { label: '1h', value: '1' },
  { label: '24h', value: '24' },
  { label: '7d', value: '168' },
  { label: '30d', value: '720' }
]

const historyEventTypeLabels = {
  'health_change': 'Health Changes',
  'client_assignment': 'Client Assignments',
  'client_reroute': 'Client Reroutes'
}

// Tooltip state for geolocation hover
const tooltipVisible = ref(false)
const tooltipGeoData = ref(null)
const tooltipTargetElement = ref(null)

// Stats stabilization - only update if stable for 3 seconds
const pendingStats = ref(null)
const statsStabilizeTimer = ref(null)
const STATS_STABILIZE_DELAY = 3000 // 3 seconds

// Sorting
const sortColumn = ref('exit_name')
const sortOrder = ref('asc')

// Filters
const filters = reactive({
  interface_name: null,
  protocol: null,
  health_status: null,
  search: ''
})

// Computed - use atomic stats from backend to prevent flapping
const healthyCount = computed(() => stats.value.healthy_exits)
const countriesCount = computed(() => stats.value.countries_count)
const wireguardCount = computed(() => stats.value.wireguard_count || 0)
const openvpnCount = computed(() => stats.value.openvpn_count || 0)
const ipsecCount = computed(() => stats.value.ipsec_count || 0)

// Unique interface names from loaded exits for the interface filter dropdown
const uniqueInterfaceNames = computed(() => {
  const names = new Set()
  exits.value.forEach(e => { if (e.interface_name) names.add(e.interface_name) })
  return [...names].sort()
})

const interfaceLabel = computed(() => {
  return filters.interface_name || 'All Interfaces'
})

const protocolLabel = computed(() => {
  if (!filters.protocol) return 'All Protocols'
  if (filters.protocol === 'wireguard') return 'WireGuard'
  if (filters.protocol === 'openvpn') return 'OpenVPN'
  if (filters.protocol === 'ipsec') return 'IPSec'
  return 'All Protocols'
})

const healthLabel = computed(() => {
  if (!filters.health_status) return 'All Status'
  const labels = { online: 'Online', degraded: 'Degraded', offline: 'Offline' }
  return labels[filters.health_status] || filters.health_status
})

// Sorted exits (with client-side interface filter)
const sortedExits = computed(() => {
  let data = exits.value
  if (filters.interface_name) {
    data = data.filter(e => e.interface_name === filters.interface_name)
  }

  if (!sortColumn.value || !sortOrder.value) {
    return data
  }

  return [...data].sort((a, b) => {
    let aVal = a[sortColumn.value]
    let bVal = b[sortColumn.value]

    if (aVal == null) aVal = ''
    if (bVal == null) bVal = ''

    if (typeof aVal === 'boolean') aVal = aVal ? 1 : 0
    if (typeof bVal === 'boolean') bVal = bVal ? 1 : 0

    if (typeof aVal === 'string') aVal = aVal.toLowerCase()
    if (typeof bVal === 'string') bVal = bVal.toLowerCase()

    if (aVal < bVal) return sortOrder.value === 'asc' ? -1 : 1
    if (aVal > bVal) return sortOrder.value === 'asc' ? 1 : -1
    return 0
  })
})

// Paginated exits
const totalPages = computed(() => Math.ceil(sortedExits.value.length / pageSize.value))
const paginatedExits = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return sortedExits.value.slice(start, end)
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

const getCountryName = (code) => {
  return countryNames[code?.toUpperCase()] || code
}

const getLatencyClass = (latency) => {
  if (latency < 50) return 'text-success-600 dark:text-success-400 text-sm font-medium'
  if (latency < 150) return 'text-warning-600 dark:text-warning-400 text-sm font-medium'
  return 'text-error-600 dark:text-error-400 text-sm font-medium'
}

// Get consistent exit status indicator (fixes latency/status inconsistency)
const getExitStatusIndicator = (exit) => {
  // Priority: is_connected > health_status > default
  if (exit.is_connected) {
    return {
      label: 'Online',
      dotClass: 'bg-success-500 animate-pulse',
      textClass: 'text-success-600 dark:text-success-400'
    }
  }

  if (exit.health_status === 'healthy') {
    return {
      label: 'Healthy',
      dotClass: 'bg-success-500',
      textClass: 'text-success-600 dark:text-success-400'
    }
  }

  if (exit.health_status === 'unhealthy' || exit.health_status === 'degraded') {
    return {
      label: exit.health_status === 'degraded' ? 'Degraded' : 'Unhealthy',
      dotClass: 'bg-warning-500',
      textClass: 'text-warning-600 dark:text-warning-400'
    }
  }

  // Default: Offline
  return {
    label: 'Offline',
    dotClass: 'bg-gray-400',
    textClass: 'text-text-secondary'
  }
}

// Get exit status badge classes (for card view - matches connections view pattern)
const getExitStatusBadge = (exit) => {
  if (exit.is_connected) {
    return 'bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-900/30 dark:text-success-400 dark:ring-success-500/30'
  }
  if (exit.health_status === 'healthy') {
    return 'bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-900/30 dark:text-success-400 dark:ring-success-500/30'
  }
  if (exit.health_status === 'unhealthy' || exit.health_status === 'degraded') {
    return 'bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-900/30 dark:text-warning-400 dark:ring-warning-500/30'
  }
  return 'bg-gray-50 text-gray-600 ring-gray-500/10 dark:bg-gray-900/30 dark:text-gray-400 dark:ring-gray-500/30'
}

// Get protocol display name
const getProtocolDisplayName = (protocol) => {
  switch (protocol) {
    case 'wireguard':
      return 'WireGuard'
    case 'openvpn':
      return 'OpenVPN'
    case 'ipsec':
      return 'IPSec'
    default:
      return protocol || 'Unknown'
  }
}

// Format endpoint - abbreviate IPv6
const formatEndpoint = (endpoint) => {
  if (!endpoint) return '-'

  let ip = endpoint
  let port = ''

  // Check for IPv6 with port [ip]:port
  const ipv6Match = endpoint.match(/^\[([^\]]+)\]:(\d+)$/)
  if (ipv6Match) {
    ip = ipv6Match[1]
    port = ipv6Match[2]
  } else {
    // Check for IPv4 with port ip:port
    const parts = endpoint.split(':')
    if (parts.length === 2 && !endpoint.includes('::')) {
      ip = parts[0]
      port = parts[1]
    }
  }

  // Abbreviate IPv6 addresses
  if (ip.includes(':')) {
    const segments = ip.split(':')
    if (segments.length > 4) {
      ip = `${segments[0]}:${segments[1]}::${segments[segments.length - 2]}:${segments[segments.length - 1]}`
    }
  }

  return port ? `${ip}:${port}` : ip
}

// Country code to approximate coordinates mapping (for map display)
const countryCoordinates = {
  US: [-95.7, 37.1], GB: [-1.5, 53.0], DE: [10.4, 51.2], FR: [2.2, 46.2],
  NL: [5.3, 52.1], CH: [8.2, 46.8], SE: [15.0, 62.0], NO: [8.5, 61.0],
  CA: [-106.3, 56.1], AU: [133.8, -25.3], JP: [138.3, 36.2], SG: [103.8, 1.4],
  HK: [114.2, 22.3], BR: [-51.9, -14.2], MX: [-102.6, 23.6], IN: [78.9, 20.6],
  KR: [127.8, 35.9], ES: [-3.7, 40.5], IT: [12.6, 41.9], PL: [19.1, 51.9],
  AT: [14.6, 47.5], BE: [4.5, 50.5], FI: [25.7, 61.9], DK: [9.5, 56.3],
  IE: [-7.7, 53.4], PT: [-8.2, 39.4], CZ: [15.5, 49.8], RO: [24.9, 45.9],
  HU: [19.5, 47.2], GR: [22.0, 39.1], TW: [121.0, 23.7], NZ: [174.9, -41.3],
  ZA: [22.9, -30.6], AR: [-63.6, -38.4], CL: [-71.5, -35.7], CO: [-74.3, 4.6],
  TR: [32.9, 39.1], RU: [37.6, 55.8], UA: [31.2, 48.4], IL: [34.9, 31.0]
}

// Geolocation tooltip handlers
const showTooltip = (event, exit) => {
  if (!exit.country_code) return

  // Get coordinates from country code for map display
  const coords = countryCoordinates[exit.country_code?.toUpperCase()]
  const longitude = coords ? coords[0] : null
  const latitude = coords ? coords[1] : null

  // Build geo data from exit properties
  tooltipGeoData.value = {
    ip: exit.endpoint || '',
    country_code: exit.country_code,
    country: getCountryName(exit.country_code),
    city: exit.city || '',
    region: '',
    organization: exit.interface_name || '',
    latitude: latitude,
    longitude: longitude
  }
  tooltipTargetElement.value = event.currentTarget
  tooltipVisible.value = true
}

const hideTooltip = () => {
  tooltipVisible.value = false
  tooltipGeoData.value = null
  tooltipTargetElement.value = null
}

// Handle click on exit point in geo map - open edit modal
const handleExitPointClick = (item) => {

  if (item.protocol === 'wireguard') {
    // Open WireGuard peer edit modal
    openWgEditModal(item)
  } else if (item.protocol === 'openvpn') {
    // Open OpenVPN exit edit modal
    openOvpnEditModal(item)
  } else {
    console.warn('[UnifiedExitPointsView] Unknown protocol:', item.protocol)
  }
}

// Open WireGuard peer edit modal
const openWgEditModal = async (item) => {
  try {

    // Extract peer ID from various possible formats
    let peerId = item.original_id
    if (!peerId && typeof item.id === 'string') {
      const match = item.id.match(/(?:peer|wg)-(\d+)/)
      if (match) peerId = parseInt(match[1], 10)
    }
    if (!peerId && typeof item.id === 'number') {
      peerId = item.id
    }


    // Try to find matching exit from already loaded exits array
    const matchingExit = exits.value.find(e =>
      e.protocol === 'wireguard' && (e.id === peerId || e.peer_id === peerId)
    )

    if (matchingExit) {
      editingWgPeer.value = {
        id: matchingExit.id || matchingExit.peer_id || peerId,
        peer_name: matchingExit.exit_name || matchingExit.peer_name || item.name || '',
        allowed_ips: matchingExit.allowed_ips || '',
        public_key: matchingExit.public_key || '',
        endpoint: matchingExit.endpoint || item.endpoint || '',
        is_connected: matchingExit.is_connected,
        health_status: matchingExit.health_status,
        country_code: matchingExit.country_code || item.geoData?.country_code || ''
      }
    } else {
      // Fallback to geo-graph data
      editingWgPeer.value = {
        id: peerId,
        peer_name: item.name || item.peer_name || '',
        allowed_ips: item.allowed_ips || '',
        public_key: item.public_key || '',
        endpoint: item.endpoint || '',
        is_connected: item.is_connected,
        health_status: item.health_status,
        country_code: item.geoData?.country_code || ''
      }
    }

    wgFormData.peer_name = editingWgPeer.value.peer_name
    wgFormData.endpoint = editingWgPeer.value.endpoint
    wgFormData.allowed_ips = editingWgPeer.value.allowed_ips
    wgFormData.dns_only = editingWgPeer.value.dns_only || false
    showWgEditModal.value = true
  } catch (err) {
    console.error('[UnifiedExitPointsView] Failed to open edit modal:', err)
    showToast('Failed to load peer data', 'error')
  }
}

// Save WireGuard peer changes
const saveWgPeer = async () => {
  if (!editingWgPeer.value) return

  try {
    await apiRequest(`/api/v1/peers/${editingWgPeer.value.id}`, {
      method: 'PUT',
      body: JSON.stringify({
        dns_only: wgFormData.dns_only
      })
    })

    showToast('Exit point updated successfully', 'success')
    showWgEditModal.value = false
    editingWgPeer.value = null
    fetchExitPoints()
  } catch (err) {
    console.error('[UnifiedExitPointsView] Failed to update peer:', err)
    showToast('Failed to update exit point', 'error')
  }
}

// Close WireGuard edit modal
const closeWgEditModal = () => {
  showWgEditModal.value = false
  editingWgPeer.value = null
}

// Open OpenVPN exit edit modal
const openOvpnEditModal = async (item) => {
  try {
    // Use original_id if available, otherwise extract from id
    let exitId = item.original_id
    if (!exitId && typeof item.id === 'string') {
      const match = item.id.match(/ovpn-(\d+)/)
      if (match) exitId = parseInt(match[1], 10)
    }

    if (!exitId || !item.provider_id) {
      console.error('[UnifiedExitPointsView] Could not extract exit/provider ID from:', item)
      return
    }

    // Fetch provider and exit data
    const providersResponse = await openvpnOverlayApi.getProviders()
    const providers = providersResponse.providers || []
    const provider = providers.find(p => p.id === item.provider_id)

    if (!provider) {
      console.error('[UnifiedExitPointsView] Provider not found:', item.provider_id)
      return
    }

    const exitsResponse = await openvpnOverlayApi.getExits(item.provider_id)
    const exits = exitsResponse.exits || []
    const exit = exits.find(e => e.id === exitId)

    if (!exit) {
      console.error('[UnifiedExitPointsView] Exit not found:', exitId)
      return
    }

    editingOvpnProvider.value = provider
    editingOvpnExit.value = exit
    showOvpnEditModal.value = true
  } catch (err) {
    console.error('[UnifiedExitPointsView] Failed to fetch exit:', err)
    showToast('Failed to load exit point data', 'error')
  }
}

// Handle OpenVPN exit updated
const handleOvpnExitUpdated = () => {
  showOvpnEditModal.value = false
  editingOvpnExit.value = null
  editingOvpnProvider.value = null
  showToast('Exit point updated successfully', 'success')
  fetchExitPoints()
}

// Stabilized stats update - waits for stats to be stable before displaying
const updateStatsWithStabilization = (newStats) => {
  // Clear existing timer
  if (statsStabilizeTimer.value) {
    clearTimeout(statsStabilizeTimer.value)
  }

  // Check if stats are the same as pending (stable)
  if (pendingStats.value &&
      pendingStats.value.healthy_exits === newStats.healthy_exits &&
      pendingStats.value.countries_count === newStats.countries_count &&
      pendingStats.value.openvpn_count === newStats.openvpn_count) {
    // Stats are stable - apply immediately
    stats.value = newStats
    pendingStats.value = null
    return
  }

  // New stats value - wait for stabilization
  pendingStats.value = newStats

  // Set timer to apply stats after delay if they remain stable
  statsStabilizeTimer.value = setTimeout(() => {
    if (pendingStats.value) {
      stats.value = pendingStats.value
      pendingStats.value = null
    }
  }, STATS_STABILIZE_DELAY)
}

const fetchExitPoints = async () => {
  loading.value = true
  error.value = null
  try {
    const params = {
      page: 1,
      page_size: 1000 // Fetch all for client-side sorting
    }
    if (filters.protocol) params.protocol = filters.protocol
    // health_status filter applied client-side (matches display logic: online/degraded/offline)
    if (filters.search) params.search = filters.search

    const response = await unifiedVpnApi.listExitPoints(params)
    let allExits = response.exits || []

    // Client-side status filter matching the table display logic
    if (filters.health_status) {
      allExits = allExits.filter(exit => {
        const status = getExitStatusIndicator(exit)
        return status.label.toLowerCase() === filters.health_status
      })
    }

    exits.value = allExits
    totalItems.value = response.total || 0

    // Use atomic stats from backend with stabilization to prevent flapping
    if (response.stats) {
      const newStats = {
        healthy_exits: response.stats.healthy_exits || 0,
        countries_count: response.stats.countries_count || 0,
        wireguard_count: response.stats.wireguard_count || 0,
        openvpn_count: response.stats.openvpn_count || 0,
        ipsec_count: response.stats.ipsec_count || 0
      }

      // First load - apply immediately
      if (stats.value.healthy_exits === 0 && stats.value.countries_count === 0) {
        stats.value = newStats
      } else {
        // Subsequent loads - use stabilization
        updateStatsWithStabilization(newStats)
      }
    }
  } catch (err) {
    console.error('Failed to fetch exit points:', err)
    error.value = err.message || 'Failed to load exit points'
  } finally {
    loading.value = false
  }
}

const fetchStats = async () => {
  try {
    const response = await unifiedVpnApi.getExitPointStats()
    stats.value = response
  } catch (err) {
    console.error('Failed to fetch exit point stats:', err)
  }
}

// History methods
const loadHistory = async () => {
  historyLoading.value = true
  historyError.value = ''

  try {
    const params = {
      limit: historyPageSize.value,
      offset: (historyCurrentPage.value - 1) * historyPageSize.value,
      hours: parseInt(historyFilters.value.hours)
    }

    if (historyFilters.value.eventType) {
      params.event_type = historyFilters.value.eventType
    }

    const response = await overlayApi.getEndpointHistory(params)
    historyData.value = response.history || []
    historyTotalCount.value = response.total_count || 0
    // Store stats from API response for accurate totals across all pages
    if (response.stats) {
      historyStatsFromApi.value = response.stats
    }
  } catch (err) {
    historyError.value = err.message || 'Failed to load history'
    console.error('Failed to load history:', err)
  } finally {
    historyLoading.value = false
  }
}

// Filter history by event type (called when clicking stat cards)
const filterByEventType = (eventType) => {
  // Toggle filter: if already selected, clear it to show all
  if (historyFilters.value.eventType === eventType) {
    historyFilters.value.eventType = ''
  } else {
    historyFilters.value.eventType = eventType
  }
  // Reset to first page when filtering
  historyCurrentPage.value = 1
  loadHistory()
}

const historyPreviousPage = () => {
  if (historyCurrentPage.value > 1) {
    historyCurrentPage.value--
    loadHistory()
  }
}

const historyNextPage = () => {
  if (historyCurrentPage.value * historyPageSize.value < historyTotalCount.value) {
    historyCurrentPage.value++
    loadHistory()
  }
}

const historyTotalPages = computed(() => Math.ceil(historyTotalCount.value / historyPageSize.value))

const historyStats = computed(() => {
  // Use API stats when available (accurate totals for the entire time range)
  if (historyStatsFromApi.value) {
    return {
      healthChanges: historyStatsFromApi.value.health_changes,
      reroutes: historyStatsFromApi.value.client_reroutes,
      assignments: historyStatsFromApi.value.client_assignments
    }
  }
  // Fallback to counting current page data
  const healthChanges = historyData.value.filter(e => e.event_type === 'health_change').length
  const reroutes = historyData.value.filter(e => e.event_type === 'client_reroute').length
  const assignments = historyData.value.filter(e => e.event_type === 'client_assignment').length
  return { healthChanges, reroutes, assignments }
})

const sortHistoryBy = (column) => {
  if (historySortColumn.value === column) {
    if (historySortOrder.value === 'asc') {
      historySortOrder.value = 'desc'
    } else if (historySortOrder.value === 'desc') {
      historySortColumn.value = 'created_at'
      historySortOrder.value = 'desc'
    }
  } else {
    historySortColumn.value = column
    historySortOrder.value = 'asc'
  }
}

const sortedHistoryData = computed(() => {
  if (!historySortColumn.value || !historySortOrder.value) {
    return historyData.value
  }

  return [...historyData.value].sort((a, b) => {
    const column = historySortColumn.value
    let aVal = a[column]
    let bVal = b[column]

    if (aVal == null) aVal = ''
    if (bVal == null) bVal = ''

    if (typeof aVal === 'string') aVal = aVal.toLowerCase()
    if (typeof bVal === 'string') bVal = bVal.toLowerCase()

    if (aVal < bVal) return historySortOrder.value === 'asc' ? -1 : 1
    if (aVal > bVal) return historySortOrder.value === 'asc' ? 1 : -1
    return 0
  })
})

const formatHistoryDate = (timestamp) => {
  if (!timestamp) return ''
  try {
    return format(parseISO(timestamp), 'MMM d, yyyy HH:mm')
  } catch {
    return timestamp
  }
}

const formatHistoryTime = (timestamp) => {
  if (!timestamp) return 'Unknown'
  try {
    return formatDistanceToNow(parseISO(timestamp), { addSuffix: true })
  } catch {
    return timestamp
  }
}

const getHistoryEventIcon = (type) => {
  switch (type) {
    case 'health_change': return ExclamationTriangleIcon
    case 'client_assignment': return CheckCircleIcon
    case 'client_reroute': return ArrowsRightLeftIcon
    case 'activated': return CheckCircleIcon
    case 'deactivated': return XCircleIcon
    default: return BoltIcon
  }
}

const getHistoryEventIconClass = (type) => {
  switch (type) {
    case 'health_change': return 'bg-warning-500'
    case 'client_assignment': return 'bg-success-500'
    case 'client_reroute': return 'bg-primary-500'
    case 'activated': return 'bg-success-500'
    case 'deactivated': return 'bg-error-500'
    default: return 'bg-surface-tertiary'
  }
}

const getHistoryEventBadgeClass = (type) => {
  switch (type) {
    case 'health_change': return 'bg-warning-100 dark:bg-warning-900/30 text-warning-800 dark:text-warning-300'
    case 'client_assignment': return 'bg-success-100 dark:bg-success-900/30 text-success-800 dark:text-success-300'
    case 'client_reroute': return 'bg-primary-100 dark:bg-primary-900/30 text-primary-800 dark:text-primary-300'
    case 'activated': return 'bg-success-100 dark:bg-success-900/30 text-success-800 dark:text-success-300'
    case 'deactivated': return 'bg-error-100 dark:bg-error-900/30 text-error-800 dark:text-error-300'
    default: return 'bg-surface-tertiary text-text-secondary'
  }
}

const formatHistoryEventType = (type) => {
  switch (type) {
    case 'health_change': return 'Health Change'
    case 'client_assignment': return 'Client Assignment'
    case 'client_reroute': return 'Client Reroute'
    case 'activated': return 'Activated'
    case 'deactivated': return 'Deactivated'
    default: return type
  }
}

// Health change direction helper - determines if a health change is an upgrade, downgrade, or unknown
const getHealthChangeDirection = (oldStatus, newStatus) => {
  // Priority: healthy/connected > degraded > unhealthy > offline > unknown
  const statusPriority = {
    'healthy': 4,
    'connected': 4,
    'degraded': 3,
    'unhealthy': 2,
    'offline': 1,
    'unknown': 0
  }

  const oldPriority = statusPriority[oldStatus] ?? 0
  const newPriority = statusPriority[newStatus] ?? 0

  if (newPriority > oldPriority) return 'upgrade'
  if (newPriority < oldPriority) return 'downgrade'
  return 'unknown'
}

// Format status transition summary (e.g., "unhealthy → healthy")
const formatStatusTransition = (entry) => {
  if (entry.event_type !== 'health_change') return null
  if (!entry.old_status && !entry.new_status) return null

  const oldStatus = entry.old_status || 'unknown'
  const newStatus = entry.new_status || 'unknown'
  return `${oldStatus} → ${newStatus}`
}

// Get formatted label for health change direction
const formatHealthChangeLabel = (entry) => {
  if (entry.event_type !== 'health_change') {
    return formatHistoryEventType(entry.event_type)
  }

  const direction = getHealthChangeDirection(entry.old_status, entry.new_status)
  if (direction === 'upgrade') return 'Upgrade'
  if (direction === 'downgrade') return 'Downgrade'
  return 'Health Change'
}

// Get badge class for health change based on direction (upgrade=green, downgrade=red)
const getHealthChangeBadgeClass = (entry) => {
  if (entry.event_type !== 'health_change') {
    return getHistoryEventBadgeClass(entry.event_type)
  }

  const direction = getHealthChangeDirection(entry.old_status, entry.new_status)

  if (direction === 'upgrade') {
    return 'text-success-700 bg-success-50 ring-success-600/20 dark:text-success-400 dark:bg-success-400/10'
  }
  if (direction === 'downgrade') {
    return 'text-error-700 bg-error-50 ring-error-600/20 dark:text-error-400 dark:bg-error-400/10'
  }
  // unknown
  return 'text-warning-700 bg-warning-50 ring-warning-600/20 dark:text-warning-400 dark:bg-warning-400/10'
}

// Format trigger reason for display
const formatTrigger = (trigger) => {
  const labels = {
    'health_check': 'Health Check',
    'health_check_stabilized': 'Health Check',
    'direct_health_checker': 'Health Check',
    'unhealthy_exit': 'Unhealthy Exit',
    'round_robin_rotation': 'Round Robin',
    'manual': 'Manual'
  }
  return labels[trigger] || trigger || '-'
}

// Get badge class for trigger reason
const getTriggerBadgeClass = (trigger) => {
  const classes = {
    'health_check': 'text-success-700 bg-success-50 ring-success-600/20 dark:text-success-400 dark:bg-success-400/10',
    'health_check_stabilized': 'text-success-700 bg-success-50 ring-success-600/20 dark:text-success-400 dark:bg-success-400/10',
    'direct_health_checker': 'text-success-700 bg-success-50 ring-success-600/20 dark:text-success-400 dark:bg-success-400/10',
    'unhealthy_exit': 'text-error-700 bg-error-50 ring-error-600/20 dark:text-error-400 dark:bg-error-400/10',
    'round_robin_rotation': 'text-secondary-700 bg-secondary-50 ring-secondary-600/20 dark:text-secondary-400 dark:bg-secondary-400/10',
    'manual': 'text-info-700 bg-info-50 ring-info-600/20 dark:text-info-400 dark:bg-info-400/10'
  }
  return classes[trigger] || 'text-text-secondary bg-surface-tertiary ring-border'
}

// Latency progress bar class
const getLatencyBarClass = (latency) => {
  if (latency < 50) return 'bg-success-500'
  if (latency < 100) return 'bg-primary-500'
  if (latency < 200) return 'bg-warning-500'
  return 'bg-error-500'
}

const exportHistoryToCSV = () => {
  if (historyData.value.length === 0) return

  const headers = ['Timestamp', 'Event Type', 'Exit Point', 'Country', 'Old Status', 'New Status', 'Trigger Reason', 'Latency (ms)']
  const rows = historyData.value.map(entry => [
    entry.created_at,
    entry.event_type,
    entry.exit_peer_name || entry.peer_name || '',
    entry.exit_country || '',
    entry.old_status || '',
    entry.new_status || '',
    entry.trigger_reason || '',
    entry.latency_ms ? entry.latency_ms.toFixed(1) : ''
  ])

  const csv = [headers.join(','), ...rows.map(r => r.map(v => `"${v}"`).join(','))].join('\n')
  const blob = new Blob([csv], { type: 'text/csv' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `exit-history-${new Date().toISOString().split('T')[0]}.csv`
  a.click()
  URL.revokeObjectURL(url)
}

// Watchers
watch([() => filters.protocol, () => filters.health_status], () => {
  currentPage.value = 1
  fetchExitPoints()
})

watch(() => filters.interface_name, () => {
  currentPage.value = 1
})

watch(() => filters.search, () => {
  const timeout = setTimeout(() => {
    currentPage.value = 1
    fetchExitPoints()
  }, 300)
  return () => clearTimeout(timeout)
})

// Lifecycle
onMounted(() => {
  fetchExitPoints()
  fetchStats()
})
</script>

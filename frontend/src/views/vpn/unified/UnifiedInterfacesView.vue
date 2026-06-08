<template>
  <div class="min-h-screen">
    <!-- Modern Clean Header -->
    <div class="pt-2">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="phead">
          <div>
            <span class="k">[ VPN · INTERFACES ]</span>
            <h1>VPN Interfaces</h1>
            <p class="sub">Unified view of WireGuard, OpenVPN, and IPSec interfaces</p>
          </div>
          <div class="flex items-center space-x-3">
            <div class="flex items-center space-x-2 text-sm text-text-secondary">
              <div class="w-2 h-2 bg-success-500 rounded-full animate-pulse"></div>
              <span>Live</span>
            </div>
            <button
              type="button"
              @click="showAddTwinModal = true"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-surface-tertiary px-3 py-2 text-sm font-semibold text-text shadow-sm hover:bg-surface-secondary focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600"
            >
              <ArrowsRightLeftIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
              Add Digital Twin
            </button>
            <button
              type="button"
              @click="showAddInterfaceModal = true"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600"
            >
              <PlusIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
              Add Interface
            </button>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stats Overview Cards -->
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5 gap-4 mb-8">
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
                <div class="p-2.5 bg-error-100 dark:bg-error-900/30 rounded-lg">
                  <!-- WireGuard Official Logo -->
                  <svg class="h-7 w-7 fill-proto-wireguard" viewBox="0 0 24 24" >
                    <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                  </svg>
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">WireGuard interfaces</p>
          </div>
          <div class="h-1 bg-error-500"></div>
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
                <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                  <!-- OpenVPN Official Logo -->
                  <svg class="h-7 w-7 fill-proto-openvpn" viewBox="0 0 24 24" >
                    <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                  </svg>
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">OpenVPN interfaces</p>
          </div>
          <div class="h-1 bg-warning-500"></div>
        </div>

        <!-- IPSec -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">IPSec</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.ipsec }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                  <!-- Official strongSwan Swan Logo -->
                  <svg class="h-7 w-7 fill-proto-ipsec" viewBox="0 0 80 50" >
                    <path fill-rule="evenodd" d="M79.54,8.91c-1.1-.81-2.12-.6-3.65-.16-.36,.08-.72,.16-1.08,.24-.74-.16-1.66-.69-2.25-1.08-1.27-.86-.51-1.24-.24-2.33,.15-.61,.06-1.38-.08-1.93-.04-.2-.08-.4-.12-.6-.29-.47-1.87-1.25-2.45-1.52-1.23-.58-2.54-1.06-4.09-1.36-3.82-.74-8.23,1.19-9.35,3.45-.35,.7-.64,1.76-.48,2.73,.74,4.55,3.54,4.87,5.78,7.66,2.15,2.68,4.61,5.4,5.86,8.95,2.3,6.53-2.01,12.33-5.82,15.05-1.98,1.41-4.36,2.8-7.26,3.25,.24,.82,.48,1.63,.72,2.45,.58,1.81,.38,3.89,.32,5.82,1.87-.12,3.72-.79,5.26-1.32,8.22-2.86,12.22-8.15,15.01-16.29,1.54-4.49,.79-10.31-1.12-13.84-.72-1.33-1.67-2.43-2.57-3.57-.71-.9-2.2-2.58-3.25-3.05-.07-.08-.13-.16-.2-.24,1.42,.05,2.84,.11,4.25,.16,1.89,.29,4.02-.19,5.38-.52,1.07-.26,1.56-.25,2.09-1-.04-.53-.32-.68-.64-.92Zm-19.98,15.13c-.98-4.36-4.77-6.5-7.83-8.83-.97-.74-1.68-2.07-2.33-3.13-.77-1.27-1.91-3.78-1.52-5.98,.19-1.08,.49-2.11,.68-3.05-4.1-.23-8.77-.95-12.6-.24-8.21,1.52-13.17,6.51-16.73,12.52-1.06,1.79-2.35,3.44-3.29,5.22-.91,1.72-1.41,3.71-2.13,5.5-1.95,4.87-3.9,9.65-8.19,12.4C4.03,39.46,2.35,40.84,0,40.85v9.11c5.58,.01,11.16,.03,16.73,.04-.03-.67-.05-1.34-.08-2.01,0-3.08,.5-5.5,1.52-7.62,2.44-5.06,4.85-7.49,9.51-10.31,.92-.56,1.96-.66,3.01-1.12,1.87-.83,5.35-1.18,7.91-.68,4.06,.79,7.2,2.33,9.79,4.57,.87,.75,1.57,1.72,2.45,2.45v.08c.01-.08,.03-.16,.04-.24,1.21,.55,3.34-.89,4.05-1.36,2.72-1.81,5.62-5.21,4.61-9.71Z"/>
                  </svg>
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">IPSec/IKEv2 interfaces</p>
          </div>
          <div class="h-1 bg-info-500"></div>
        </div>
      </div>

      <!-- View Toggle and Filter Bar -->
      <div class="mt-8 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div class="flex items-center space-x-2 flex-wrap gap-2">
          <!-- View Toggle (FIRST) -->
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
                      <svg class="mr-3 h-5 w-5 fill-proto-wireguard" viewBox="0 0 24 24" >
                        <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                      </svg>
                      WireGuard
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.protocol = 'openvpn'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <svg class="mr-3 h-5 w-5 fill-proto-openvpn" viewBox="0 0 24 24" >
                        <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                      </svg>
                      OpenVPN
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.protocol = 'ipsec'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <StrongSwanIcon :class="[active ? 'text-text' : 'text-proto-ipsec', 'mr-3 h-5 w-5']" />
                      IPSec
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
                  <!-- Twin connector gutter column -->
                  <th scope="col" class="w-6 sm:w-6 py-3 pl-1 pr-0" aria-label="Twin cluster"></th>
                  <th scope="col" class="w-12 px-3 py-3 text-center text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortBy('protocol')" class="group inline-flex items-center">
                      <span class="sr-only">Protocol</span>
                      <span class="flex-none rounded text-text-secondary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortColumn === 'protocol' && sortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="sortColumn === 'protocol' && sortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4" />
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
                    Port
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    Connections
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    Status
                  </th>
                  <th scope="col" class="px-6 py-3 text-center text-xs font-medium text-text-secondary uppercase tracking-wider">
                    Autostart
                  </th>
                  <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <!-- Twin-cluster rendering: each cluster has a master row and
                     optional indented twin rows with connector SVG in column 0.
                     Standalone interfaces (no twins) render as plain rows with
                     an empty connector cell so all rows remain column-aligned. -->
                <template v-for="cluster in pagedClusters" :key="cluster.key">

                  <!-- MASTER ROW (or standalone) -->
                  <tr
                    :class="[
                      'hover:bg-surface-secondary transition-colors',
                      cluster.twins.length > 0 ? 'border-b-0' : ''
                    ]"
                  >
                  <!-- Connector cell: collapse toggle for masters with twins, empty for standalone -->
                  <td class="w-6 sm:w-6 py-4 pl-1 pr-0 whitespace-nowrap text-center align-middle">
                    <button
                      v-if="cluster.twins.length > 0"
                      type="button"
                      @click="toggleCollapsed(cluster.key)"
                      :title="isCollapsed(cluster.key) ? 'Expand twin cluster' : 'Collapse twin cluster'"
                      class="inline-flex items-center justify-center w-5 h-5 rounded hover:bg-surface-tertiary transition-colors focus:outline-none focus:ring-1 focus:ring-primary-500"
                      :aria-expanded="!isCollapsed(cluster.key)"
                    >
                      <ChevronDownIcon v-if="!isCollapsed(cluster.key)" class="h-3 w-3 text-text-tertiary" aria-hidden="true" />
                      <ChevronRightIcon v-else class="h-3 w-3 text-text-tertiary" aria-hidden="true" />
                    </button>
                    <!-- Empty spacer for standalone rows -->
                    <span v-else class="inline-block w-5 h-5" aria-hidden="true" />
                  </td>

                  <!-- Protocol Logo Only (narrow column) — uses cluster.master -->
                  <td class="w-12 px-3 py-4 whitespace-nowrap text-center">
                    <AmneziaWGIcon v-if="cluster.master.protocol === 'wireguard' && cluster.master.obfuscation_enabled" size-class="h-5 w-5 mx-auto" />
                    <svg v-else-if="cluster.master.protocol === 'wireguard'" class="h-5 w-5 mx-auto fill-proto-wireguard" viewBox="0 0 24 24" ><path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/></svg>
                    <svg v-else-if="cluster.master.protocol === 'openvpn'" class="h-5 w-5 mx-auto fill-proto-openvpn" viewBox="0 0 24 24" ><path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/></svg>
                    <StrongSwanIcon v-else class="h-5 w-5 mx-auto text-proto-ipsec" />
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex flex-col items-start gap-1">
                      <div class="flex items-center gap-1.5">
                        <span class="font-medium text-text">{{ cluster.master.interface_name }}</span>
                      </div>
                      <TwinChipMenu v-if="twinFor(cluster.master.protocol, cluster.master.id)" :link="twinFor(cluster.master.protocol, cluster.master.id)"
                        @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">
                    {{ cluster.master.agent_id }}
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                    <div class="flex items-center gap-2">
                      <component :is="getRoleIcon(cluster.master)" class="h-4 w-4" :class="getRoleIconColor(cluster.master)" />
                      <span class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset whitespace-pre-line text-center leading-tight" :class="getRoleBadgeClass(cluster.master)">
                        {{ getRoleDisplay(cluster.master) }}
                      </span>
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary font-mono">
                    {{ cluster.master.listen_port }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm">
                    <span class="text-primary-600 dark:text-primary-400 font-medium">{{ cluster.master.connected_count || 0 }}</span>
                    <span class="text-text-secondary"> / {{ cluster.master.connection_count || 0 }}</span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span :class="getStatusBadgeClass(cluster.master.status)">
                      {{ cluster.master.status }}
                    </span>
                  </td>
                  <!-- Autostart Toggle -->
                  <td class="px-6 py-4 whitespace-nowrap text-center">
                    <SwitchGroup>
                      <div class="flex items-center justify-center">
                        <Switch
                          :model-value="cluster.master.autostart"
                          @update:model-value="toggleAutostart(cluster.master)"
                          :disabled="autostartLoading[`${cluster.master.protocol}-${cluster.master.id}`]"
                          :class="[
                            cluster.master.autostart ? 'bg-primary-600' : 'bg-surface-tertiary',
                            autostartLoading[`${cluster.master.protocol}-${cluster.master.id}`] ? 'opacity-50 cursor-wait' : 'cursor-pointer',
                            'relative inline-flex h-6 w-11 flex-shrink-0 rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2 dark:focus:ring-offset-surface'
                          ]"
                        >
                          <span class="sr-only">Autostart {{ cluster.master.autostart ? 'enabled' : 'disabled' }}</span>
                          <span
                            :class="[
                              cluster.master.autostart ? 'translate-x-5' : 'translate-x-0',
                              'pointer-events-none relative inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                            ]"
                          >
                            <span :class="[cluster.master.autostart ? 'opacity-0 duration-100 ease-out' : 'opacity-100 duration-200 ease-in', 'absolute inset-0 flex h-full w-full items-center justify-center transition-opacity']" aria-hidden="true">
                              <svg class="h-3 w-3 text-text-secondary" fill="none" viewBox="0 0 12 12"><path d="M4 8l2-2m0 0l2-2M6 6L4 4m2 2l2 2" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" /></svg>
                            </span>
                            <span :class="[cluster.master.autostart ? 'opacity-100 duration-200 ease-in' : 'opacity-0 duration-100 ease-out', 'absolute inset-0 flex h-full w-full items-center justify-center transition-opacity']" aria-hidden="true">
                              <svg class="h-3 w-3 text-primary-600" fill="currentColor" viewBox="0 0 12 12"><path d="M3.707 5.293a1 1 0 00-1.414 1.414l1.414-1.414zM5 8l-.707.707a1 1 0 001.414 0L5 8zm4.707-3.293a1 1 0 00-1.414-1.414l1.414 1.414zm-7.414 2l2 2 1.414-1.414-2-2-1.414 1.414zm3.414 2l4-4-1.414-1.414-4 4 1.414 1.414z" /></svg>
                            </span>
                          </span>
                        </Switch>
                      </div>
                    </SwitchGroup>
                  </td>
                  <!-- Actions -->
                  <td class="px-6 py-4 whitespace-nowrap text-right">
                    <div class="flex items-center justify-end gap-0.5">
                      <AppTooltip text="Start Interface">
                        <button type="button" @click="handleStart(cluster.master)" :disabled="cluster.master.status === 'active'" :class="['p-1 rounded-md transition-colors', cluster.master.status === 'active' ? 'text-text-muted cursor-not-allowed' : 'text-success-600 hover:bg-success-50 dark:text-success-400 dark:hover:bg-success-900/20']">
                          <PlayIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <AppTooltip text="Stop Interface">
                        <button type="button" @click="handleStop(cluster.master)" :disabled="cluster.master.status === 'inactive'" :class="['p-1 rounded-md transition-colors', cluster.master.status === 'inactive' ? 'text-text-muted cursor-not-allowed' : 'text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20']">
                          <StopIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <AppTooltip text="Restart Interface">
                        <button type="button" @click="handleRestart(cluster.master)" class="p-1 rounded-md text-info-600 hover:bg-info-50 dark:text-info-400 dark:hover:bg-info-900/20 transition-colors">
                          <ArrowPathIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <button v-if="cluster.master.interface_role === 'overlay_clients'" type="button" @click="viewInterfaceDetails(cluster.master)" class="p-1 rounded-md text-warning-600 hover:bg-warning-50 dark:text-warning-400 dark:hover:bg-warning-900/20 transition-colors" title="Manage Exit Pool">
                        <EyeIcon class="h-5 w-5" />
                      </button>
                      <AppTooltip text="Edit Interface">
                        <button type="button" @click="handleEdit(cluster.master)" class="p-1 rounded-md text-primary-600 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20 transition-colors">
                          <PencilIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <AppTooltip text="Migrate / Clone to another Agent">
                        <button type="button" @click="openMigrationDialog(cluster.master)" class="p-1 rounded-md text-text-secondary hover:bg-primary-50 dark:hover:bg-primary-900/20 hover:text-primary-600 transition-colors">
                          <ArrowsRightLeftIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <AppTooltip text="Delete Interface">
                        <button type="button" @click="handleDelete(cluster.master)" class="p-1 rounded-md text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20 transition-colors">
                          <TrashIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                    </div>
                  </td>
                </tr>

                  <!-- TWIN ROWS (hidden when cluster is collapsed) -->
                  <template v-if="cluster.twins.length > 0 && !isCollapsed(cluster.key)">
                    <tr
                      v-for="(twin, twinIdx) in cluster.twins"
                      :key="`${twin.protocol}-${twin.id}-twin`"
                      class="hover:bg-surface-secondary transition-colors bg-surface-secondary/40"
                    >
                      <!-- Connector cell with SVG elbow -->
                      <td class="w-6 sm:w-6 py-4 pl-1 pr-0 whitespace-nowrap text-border-secondary align-top">
                        <TwinClusterConnector
                          :variant="twinIdx === cluster.twins.length - 1 ? 'elbow-last' : 'elbow-mid'"
                          class="text-border-secondary"
                        />
                      </td>
                      <!-- Protocol Logo (reuse same pattern) -->
                      <td class="w-12 px-3 py-4 whitespace-nowrap text-center opacity-75">
                        <AmneziaWGIcon v-if="twin.protocol === 'wireguard' && twin.obfuscation_enabled" size-class="h-5 w-5 mx-auto" />
                        <svg v-else-if="twin.protocol === 'wireguard'" class="h-5 w-5 mx-auto fill-proto-wireguard" viewBox="0 0 24 24" ><path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/></svg>
                        <svg v-else-if="twin.protocol === 'openvpn'" class="h-5 w-5 mx-auto fill-proto-openvpn" viewBox="0 0 24 24" ><path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/></svg>
                        <StrongSwanIcon v-else class="h-5 w-5 mx-auto text-proto-ipsec" />
                      </td>
                      <!-- Name cell: indented name + twin chip -->
                      <td class="px-6 py-4 whitespace-nowrap">
                        <div class="flex flex-col items-start gap-1 pl-1">
                          <div class="flex items-center gap-1.5">
                            <span class="font-medium text-text">{{ twin.interface_name }}</span>
                          </div>
                          <TwinChipMenu v-if="twinFor(twin.protocol, twin.id)" :link="twinFor(twin.protocol, twin.id)"
                            @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                        </div>
                      </td>
                      <!-- Agent cell -->
                      <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">
                        {{ twin.agent_id }}
                      </td>
                      <!-- Role cell -->
                      <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                        <div class="flex items-center gap-2">
                          <component :is="getRoleIcon(twin)" class="h-4 w-4" :class="getRoleIconColor(twin)" />
                          <span class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset whitespace-pre-line text-center leading-tight" :class="getRoleBadgeClass(twin)">
                            {{ getRoleDisplay(twin) }}
                          </span>
                        </div>
                      </td>
                      <!-- Port -->
                      <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary font-mono">
                        {{ twin.listen_port }}
                      </td>
                      <!-- Connections -->
                      <td class="px-6 py-4 whitespace-nowrap text-sm">
                        <span class="text-primary-600 dark:text-primary-400 font-medium">{{ twin.connected_count || 0 }}</span>
                        <span class="text-text-secondary"> / {{ twin.connection_count || 0 }}</span>
                      </td>
                      <!-- Status -->
                      <td class="px-6 py-4 whitespace-nowrap">
                        <span :class="getStatusBadgeClass(twin.status)">{{ twin.status }}</span>
                      </td>
                      <!-- Autostart -->
                      <td class="px-6 py-4 whitespace-nowrap text-center">
                        <SwitchGroup>
                          <div class="flex items-center justify-center">
                            <Switch
                              :model-value="twin.autostart"
                              @update:model-value="toggleAutostart(twin)"
                              :disabled="autostartLoading[`${twin.protocol}-${twin.id}`]"
                              :class="[
                                twin.autostart ? 'bg-primary-600' : 'bg-surface-tertiary',
                                autostartLoading[`${twin.protocol}-${twin.id}`] ? 'opacity-50 cursor-wait' : 'cursor-pointer',
                                'relative inline-flex h-6 w-11 flex-shrink-0 rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2 dark:focus:ring-offset-surface'
                              ]"
                            >
                              <span class="sr-only">Autostart {{ twin.autostart ? 'enabled' : 'disabled' }}</span>
                              <span :class="[twin.autostart ? 'translate-x-5' : 'translate-x-0', 'pointer-events-none relative inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out']" />
                            </Switch>
                          </div>
                        </SwitchGroup>
                      </td>
                      <!-- Actions (same set as master) -->
                      <td class="px-6 py-4 whitespace-nowrap text-right">
                        <div class="flex items-center justify-end gap-0.5">
                          <AppTooltip text="Start Interface">
                            <button type="button" @click="handleStart(twin)" :disabled="twin.status === 'active'" :class="['p-1 rounded-md transition-colors', twin.status === 'active' ? 'text-text-muted cursor-not-allowed' : 'text-success-600 hover:bg-success-50 dark:text-success-400 dark:hover:bg-success-900/20']">
                              <PlayIcon class="h-5 w-5" />
                            </button>
                          </AppTooltip>
                          <AppTooltip text="Stop Interface">
                            <button type="button" @click="handleStop(twin)" :disabled="twin.status === 'inactive'" :class="['p-1 rounded-md transition-colors', twin.status === 'inactive' ? 'text-text-muted cursor-not-allowed' : 'text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20']">
                              <StopIcon class="h-5 w-5" />
                            </button>
                          </AppTooltip>
                          <AppTooltip text="Restart Interface">
                            <button type="button" @click="handleRestart(twin)" class="p-1 rounded-md text-info-600 hover:bg-info-50 dark:text-info-400 dark:hover:bg-info-900/20 transition-colors">
                              <ArrowPathIcon class="h-5 w-5" />
                            </button>
                          </AppTooltip>
                          <AppTooltip text="Edit Interface">
                            <button type="button" @click="handleEdit(twin)" class="p-1 rounded-md text-primary-600 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20 transition-colors">
                              <PencilIcon class="h-5 w-5" />
                            </button>
                          </AppTooltip>
                          <AppTooltip text="Delete Interface">
                            <button type="button" @click="handleDelete(twin)" class="p-1 rounded-md text-error-600 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20 transition-colors">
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
              Showing {{ ((currentPage - 1) * pageSize) + 1 }} to {{ Math.min(currentPage * pageSize, sortedInterfaces.length) }} of {{ sortedInterfaces.length }} interface(s)
            </p>
            <div v-if="totalPages > 1" class="flex items-center space-x-2">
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
        <!-- Outer loop over clusters; each cluster renders a master card then
             indented twin cards below it in the same grid flow. -->
        <template v-for="cluster in pagedClusters" :key="`cg-${cluster.key}`">
          <!-- Master card (or standalone) -->
          <ul role="list" class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4"
              :class="cluster.twins.length > 0 ? 'mb-0' : 'mb-6'">
          <li
            :key="`card-${cluster.master.protocol}-${cluster.master.id}`"
            class="col-span-1 flex flex-col divide-y divide-border/20 card text-center hover:shadow-md transition-all"
          >
            <!-- Use v-for with single-element array to alias cluster.master as 'iface'
                 so the existing card body can be reused verbatim. -->
            <template v-for="iface in [cluster.master]" :key="`cm-${iface.id}`">
            <!-- Collapse button for master with twins -->
            <div v-if="cluster.twins.length > 0" class="flex items-center justify-between px-4 pt-3 pb-0">
              <div class="flex items-center gap-1.5">
                <span class="text-xs text-text-tertiary font-medium">Master</span>
              </div>
              <button
                type="button"
                @click="toggleCollapsed(cluster.key)"
                :title="isCollapsed(cluster.key) ? 'Expand twins' : 'Collapse twins'"
                class="text-xs text-text-secondary hover:text-text flex items-center gap-1 transition-colors"
              >
                <span>{{ cluster.twins.length }} twin{{ cluster.twins.length === 1 ? '' : 's' }}</span>
                <ChevronDownIcon v-if="!isCollapsed(cluster.key)" class="h-3 w-3" />
                <ChevronUpIcon v-else class="h-3 w-3" />
              </button>
            </div>
            <div class="flex flex-1 flex-col p-6">
              <!-- Protocol Icon -->
              <div class="mx-auto h-16 w-16 flex-shrink-0 rounded-full flex items-center justify-center ring-2 ring-border/10"
                   :class="iface.status === 'active' ? 'bg-success-100 dark:bg-success-900/30' : 'bg-surface-tertiary'">
                <AmneziaWGIcon v-if="iface.protocol === 'wireguard' && iface.obfuscation_enabled" size-class="h-8 w-8" />
                <svg v-else-if="iface.protocol === 'wireguard'" class="h-8 w-8 fill-proto-wireguard" viewBox="0 0 24 24" ><path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/></svg>
                <svg v-else-if="iface.protocol === 'openvpn'" class="h-8 w-8 fill-proto-openvpn" viewBox="0 0 24 24" ><path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/></svg>
                <StrongSwanIcon v-else class="h-8 w-8 text-proto-ipsec" />
              </div>

              <!-- Interface Name -->
              <h3 class="mt-6 text-sm font-semibold text-text">{{ iface.interface_name }}</h3>
              <div v-if="twinFor(iface.protocol, iface.id)" class="mt-1 flex min-w-0 justify-center">
                <TwinChipMenu :link="twinFor(iface.protocol, iface.id)"
                  @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
              </div>

              <dl class="mt-1 flex grow flex-col justify-between">
                <!-- Agent ID -->
                <dt class="sr-only">Agent</dt>
                <dd class="text-xs text-text-secondary flex items-center justify-center space-x-1">
                  <ServerIcon class="h-3 w-3" />
                  {{ iface.agent_id }}
                </dd>

                <!-- Protocol Badge -->
                <dt class="sr-only">Protocol</dt>
                <dd class="mt-3">
                  <span :class="getProtocolBadgeClass(iface.protocol)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">
                    {{ getInterfaceProtocolName(iface) }}
                  </span>
                </dd>

                <!-- Status and Connections -->
                <dd class="mt-3 flex justify-center items-center gap-2 flex-wrap">
                  <span :class="getStatusBadgeClass(iface.status)">
                    {{ iface.status }}
                  </span>
                  <span class="inline-flex items-center rounded-full bg-info-500/10 px-2.5 py-0.5 text-xs font-medium text-primary-600 dark:text-primary-400 ring-1 ring-inset ring-primary-500/20">
                    <UsersIcon class="h-3 w-3 mr-1" />
                    {{ iface.connected_count || 0 }}/{{ iface.connection_count || 0 }}
                  </span>
                </dd>

                <!-- Autostart Toggle -->
                <dd class="mt-3">
                  <SwitchGroup>
                    <div class="flex items-center justify-center gap-2">
                      <SwitchLabel class="text-xs text-text-secondary">Autostart</SwitchLabel>
                      <Switch
                        :model-value="iface.autostart"
                        @update:model-value="toggleAutostart(iface)"
                        :disabled="autostartLoading[`${iface.protocol}-${iface.id}`]"
                        :class="[
                          iface.autostart ? 'bg-primary-600' : 'bg-surface-tertiary',
                          autostartLoading[`${iface.protocol}-${iface.id}`] ? 'opacity-50 cursor-wait' : 'cursor-pointer',
                          'relative inline-flex h-5 w-9 flex-shrink-0 rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2 dark:focus:ring-offset-surface'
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
                            <svg class="h-2.5 w-2.5 text-text-secondary" fill="none" viewBox="0 0 12 12">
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

                <!-- Role Badge with Icon -->
                <dd class="mt-3">
                  <div class="flex items-center justify-center gap-1.5">
                    <component :is="getRoleIcon(iface)" class="h-4 w-4" :class="getRoleIconColor(iface)" />
                    <span class="inline-flex items-center rounded-md px-2 py-0.5 text-xs font-medium ring-1 ring-inset whitespace-pre-line text-center leading-tight" :class="getRoleBadgeClass(iface)">
                      {{ getRoleDisplay(iface) }}
                    </span>
                  </div>
                  <div v-if="iface.listen_port" class="mt-2 text-xs text-text-secondary flex items-center justify-center space-x-1">
                    <span>Port:</span>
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
                  <AppTooltip text="Start Interface">
                  <button
                    type="button"
                    @click="handleStart(iface)"
                    :disabled="iface.status === 'active'"
                    :class="[
                      'relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 rounded-bl-lg transition-colors',
                      iface.status === 'active'
                        ? 'text-text-muted cursor-not-allowed'
                        : 'text-success-600 dark:text-success-400 hover:bg-success-50 dark:hover:bg-success-900/20'
                    ]"
                   
                  >
                    <PlayIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                  </AppTooltip>
                </div>

                <!-- Stop Interface -->
                <div class="-ml-px flex w-0 flex-1">
                  <AppTooltip text="Stop Interface">
                  <button
                    type="button"
                    @click="handleStop(iface)"
                    :disabled="iface.status === 'inactive'"
                    :class="[
                      'relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 transition-colors',
                      iface.status === 'inactive'
                        ? 'text-text-muted cursor-not-allowed'
                        : 'text-error-600 dark:text-error-400 hover:bg-error-50 dark:hover:bg-error-900/20'
                    ]"
                   
                  >
                    <StopIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                  </AppTooltip>
                </div>

                <!-- Restart Interface -->
                <div class="-ml-px flex w-0 flex-1">
                  <AppTooltip text="Restart Interface">
                  <button
                    type="button"
                    @click="handleRestart(iface)"
                    class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-info-600 dark:text-info-400 hover:bg-info-50 dark:hover:bg-info-900/20 transition-colors"
                   
                  >
                    <ArrowPathIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                  </AppTooltip>
                </div>

                <!-- Edit Interface -->
                <div class="-ml-px flex w-0 flex-1">
                  <AppTooltip text="Edit Interface">
                  <button
                    type="button"
                    @click="handleEdit(iface)"
                    class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20 transition-colors"
                   
                  >
                    <PencilIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                  </AppTooltip>
                </div>

                <!-- Delete Interface -->
                <div class="-ml-px flex w-0 flex-1">
                  <AppTooltip text="Delete Interface">
                  <button
                    type="button"
                    @click="handleDelete(iface)"
                    class="relative inline-flex w-0 flex-1 items-center justify-center rounded-br-lg border border-transparent py-4 text-error-600 dark:text-error-400 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors"
                   
                  >
                    <TrashIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                  </AppTooltip>
                </div>
              </div>
            </div>
            </template><!-- end cluster.master alias template -->
          </li>
          </ul>

          <!-- Twin cards: indented with left-border connector, shown when not collapsed -->
          <ul
            v-if="cluster.twins.length > 0 && !isCollapsed(cluster.key)"
            role="list"
            class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 pl-6 border-l-2 border-border-secondary mb-6 mt-2"
          >
            <li
              v-for="twin in cluster.twins"
              :key="`card-twin-${twin.protocol}-${twin.id}`"
              class="col-span-1 flex flex-col divide-y divide-border/20 card text-center hover:shadow-md transition-all relative"
            >
              <div class="flex flex-1 flex-col p-6">
                <!-- Protocol Icon -->
                <div class="mx-auto h-16 w-16 flex-shrink-0 rounded-full flex items-center justify-center ring-2 ring-border/10 opacity-90"
                     :class="twin.status === 'active' ? 'bg-success-100 dark:bg-success-900/30' : 'bg-surface-tertiary'">
                  <AmneziaWGIcon v-if="twin.protocol === 'wireguard' && twin.obfuscation_enabled" size-class="h-8 w-8" />
                  <svg v-else-if="twin.protocol === 'wireguard'" class="h-8 w-8 fill-proto-wireguard" viewBox="0 0 24 24" ><path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/></svg>
                  <svg v-else-if="twin.protocol === 'openvpn'" class="h-8 w-8 fill-proto-openvpn" viewBox="0 0 24 24" ><path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/></svg>
                  <StrongSwanIcon v-else class="h-8 w-8 text-proto-ipsec" />
                </div>
                <h3 class="text-sm font-semibold text-text mt-6 mb-0">{{ twin.interface_name }}</h3>
                <div v-if="twinFor(twin.protocol, twin.id)" class="mt-1 flex min-w-0 justify-center">
                  <TwinChipMenu :link="twinFor(twin.protocol, twin.id)"
                    @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                </div>
                <dl class="mt-1 flex grow flex-col justify-between">
                  <dt class="sr-only">Agent</dt>
                  <dd class="text-xs text-text-secondary flex items-center justify-center space-x-1">
                    <ServerIcon class="h-3 w-3" />
                    {{ twin.agent_id }}
                  </dd>
                  <dt class="sr-only">Protocol</dt>
                  <dd class="mt-3">
                    <span :class="getProtocolBadgeClass(twin.protocol)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">
                      {{ getInterfaceProtocolName(twin) }}
                    </span>
                  </dd>
                  <dd class="mt-3 flex justify-center items-center gap-2 flex-wrap">
                    <span :class="getStatusBadgeClass(twin.status)">{{ twin.status }}</span>
                    <span class="inline-flex items-center rounded-full bg-info-500/10 px-2.5 py-0.5 text-xs font-medium text-primary-600 dark:text-primary-400 ring-1 ring-inset ring-primary-500/20">
                      <UsersIcon class="h-3 w-3 mr-1" />
                      {{ twin.connected_count || 0 }}/{{ twin.connection_count || 0 }}
                    </span>
                  </dd>
                  <dd class="mt-3">
                    <div class="flex items-center justify-center gap-1.5">
                      <component :is="getRoleIcon(twin)" class="h-4 w-4" :class="getRoleIconColor(twin)" />
                      <span class="inline-flex items-center rounded-md px-2 py-0.5 text-xs font-medium ring-1 ring-inset" :class="getRoleBadgeClass(twin)">
                        {{ getRoleDisplay(twin) }}
                      </span>
                    </div>
                  </dd>
                </dl>
              </div>
              <!-- Card Actions -->
              <div>
                <div class="-mt-px flex divide-x divide-border/20">
                  <div class="flex w-0 flex-1">
                    <AppTooltip text="Start">
                      <button type="button" @click="handleStart(twin)" :disabled="twin.status === 'active'" :class="['relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 rounded-bl-lg transition-colors', twin.status === 'active' ? 'text-text-muted cursor-not-allowed' : 'text-success-600 dark:text-success-400 hover:bg-success-50 dark:hover:bg-success-900/20']">
                        <PlayIcon class="h-5 w-5" aria-hidden="true" />
                      </button>
                    </AppTooltip>
                  </div>
                  <div class="-ml-px flex w-0 flex-1">
                    <AppTooltip text="Stop">
                      <button type="button" @click="handleStop(twin)" :disabled="twin.status === 'inactive'" :class="['relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 transition-colors', twin.status === 'inactive' ? 'text-text-muted cursor-not-allowed' : 'text-error-600 dark:text-error-400 hover:bg-error-50 dark:hover:bg-error-900/20']">
                        <StopIcon class="h-5 w-5" aria-hidden="true" />
                      </button>
                    </AppTooltip>
                  </div>
                  <div class="-ml-px flex w-0 flex-1">
                    <AppTooltip text="Edit">
                      <button type="button" @click="handleEdit(twin)" class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20 transition-colors">
                        <PencilIcon class="h-5 w-5" aria-hidden="true" />
                      </button>
                    </AppTooltip>
                  </div>
                  <div class="-ml-px flex w-0 flex-1">
                    <AppTooltip text="Delete">
                      <button type="button" @click="handleDelete(twin)" class="relative inline-flex w-0 flex-1 items-center justify-center rounded-br-lg border border-transparent py-4 text-error-600 dark:text-error-400 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors">
                        <TrashIcon class="h-5 w-5" aria-hidden="true" />
                      </button>
                    </AppTooltip>
                  </div>
                </div>
              </div>
            </li>
          </ul>

        </template>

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
            <button
              type="button"
              @click="showAddInterfaceModal = true"
              class="mt-4 inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
            >
              <PlusIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
              Add Interface
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Unified Add Interface Modal -->
    <UnifiedAddInterfaceModal
      :open="showAddInterfaceModal"
      :agents="agents"
      :wireguard-interfaces="wireguardInterfaces"
      :openvpn-interfaces="openvpnInterfaces"
      :ipsec-interfaces="ipsecInterfaces"
      @close="showAddInterfaceModal = false"
      @complete="handleInterfaceCreated"
    />

    <!-- Add Digital Twin Modal -->
    <AddTwinModal
      :open="showAddTwinModal"
      :agents="agents"
      :interfaces="allInterfaces"
      @close="showAddTwinModal = false"
      @created="handleInterfaceCreated"
    />

    <!-- Exit Pool Config Modal for overlay_clients -->
    <ExitPoolConfigModal
      :is-open="showExitPoolConfigModal"
      :interface-id="selectedInterfaceForExitPool?.id"
      :vpn-type="selectedInterfaceForExitPool?.protocol || 'wireguard'"
      @close="showExitPoolConfigModal = false"
      @updated="fetchInterfaces"
    />

    <!-- WireGuard Edit Modal -->
    <InterfaceRoleModeModal
      :open="showWireGuardEditModal"
      :agents="agents.map(a => a.agent_id || a.id || a)"
      :existing-interfaces="allInterfaces"
      :initial-data="wireGuardEditData"
      @close="showWireGuardEditModal = false; wireGuardEditData = {}"
      @submit="handleWireGuardEditSubmit"
    />

    <!-- OpenVPN Edit Modal -->
    <OpenVPNEditModal
      :open="showOpenVPNEditModal"
      :interface-data="editingInterface"
      :existing-interfaces="allInterfaces"
      @close="showOpenVPNEditModal = false; editingInterface = null"
      @updated="fetchInterfaces"
    />

    <!-- IPSec Edit Modal -->
    <IPSecEditModal
      :open="showIPSecEditModal"
      :interface-data="editingInterface"
      :existing-interfaces="allInterfaces"
      @close="showIPSecEditModal = false; editingInterface = null"
      @saved="fetchInterfaces"
    />

    <!-- Delete Confirmation Modal -->
    <TransitionRoot as="template" :show="showDeleteModal">
      <Dialog class="relative z-50" @close="closeDeleteModal">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-overlay dark:bg-overlay transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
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
              <DialogPanel class="modal relative transform overflow-hidden px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-md sm:p-6">
                <div class="sm:flex sm:items-start">
                  <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-error-100 dark:bg-error-900/30 sm:mx-0 sm:h-10 sm:w-10">
                    <ExclamationTriangleIcon class="h-6 w-6 text-error-600 dark:text-error-400" />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left">
                    <DialogTitle class="text-base font-semibold leading-6 text-text">
                      Delete Interface
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-text-secondary">
                        Are you sure you want to delete the interface
                        <span class="font-medium text-text">{{ interfaceToDelete?.interface_name }}</span>?
                        This will stop the interface and remove it from the system. This action cannot be undone.
                      </p>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse gap-3">
                  <button
                    type="button"
                    :disabled="deleteLoading"
                    @click="executeDeleteInterface"
                    class="inline-flex w-full justify-center rounded-md bg-error-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-error-500 disabled:opacity-50 disabled:cursor-not-allowed sm:w-auto"
                  >
                    <span v-if="deleteLoading" class="flex items-center">
                      <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      Deleting...
                    </span>
                    <span v-else>Delete Interface</span>
                  </button>
                  <button
                    type="button"
                    :disabled="deleteLoading"
                    @click="closeDeleteModal"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-secondary disabled:opacity-50 sm:mt-0 sm:w-auto"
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

    <!-- Interface Migration Dialog -->
    <InterfaceMigrationDialog
      :is-open="migrationDialogOpen"
      :source-agent-id="migrationSource.agentId"
      :protocol="migrationSource.protocol"
      :interface-id="migrationSource.interfaceId"
      :interface-name="migrationSource.interfaceName"
      :interface-role="migrationSource.interfaceRole"
      @close="onMigrationComplete"
      @migrated="onMigrationComplete"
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
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { Menu, MenuButton, MenuItems, MenuItem, Switch, SwitchGroup, SwitchLabel, TransitionRoot, TransitionChild, Dialog, DialogPanel, DialogTitle } from '@headlessui/vue'
import {
  GlobeAltIcon,
  CheckCircleIcon,
  XCircleIcon,
  MagnifyingGlassIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ChevronRightIcon,
  ServerIcon,
  UsersIcon,
  CloudIcon,
  ArrowsRightLeftIcon,
  ArrowPathIcon,
  PlayIcon,
  StopIcon,
  PencilIcon,
  TrashIcon,
  EyeIcon,
  TableCellsIcon,
  Squares2X2Icon,
  MapIcon,
  ShareIcon,
  ShieldCheckIcon,
  PlusIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import AmneziaWGIcon from '@/components/ui/AmneziaWGIcon.vue'
import { listInterfaces, getInterfaceStats, startInterface, stopInterface, restartInterface, setInterfaceAutostart, deleteInterface } from '@/services/unifiedVpnApi'
import { useToast } from '@/composables/useToast'
import { apiRequest } from '@/config/api'
import InterfaceMigrationDialog from '@/components/migration/InterfaceMigrationDialog.vue'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import UnifiedAddInterfaceModal from '@/components/vpn/unified/UnifiedAddInterfaceModal.vue'
import AddTwinModal from '@/components/vpn/unified/AddTwinModal.vue'
import ExitPoolConfigModal from '@/components/overlay/ExitPoolConfigModal.vue'
import InterfaceRoleModeModal from '@/components/interfaces/InterfaceRoleModeModal.vue'
import OpenVPNEditModal from '@/components/vpn/openvpn/OpenVPNEditModal.vue'
import IPSecEditModal from '@/components/vpn/ipsec/IPSecEditModal.vue'
import TwinChipMenu from '@/components/vpn/unified/TwinChipMenu.vue'
import TwinClusterConnector from '@/components/vpn/unified/TwinClusterConnector.vue'
import { useTwinLinks, groupTwinsAdjacent } from '@/composables/useTwinLinks'
import { useClusterGrouping } from '@/composables/useClusterGrouping'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const router = useRouter()

// Digital-twin link overlay — resolves each interface to its twin role
// and named counterpart(s) for the twin-pair connector pill.
const { refresh: refreshTwinLinks, twinFor } = useTwinLinks()

// The pill emits fully-resolved payloads (it knows both sides of the
// pair, including which clone of a 1:N source an action targets), so
// these handlers just issue the API call. Every twin API is keyed by
// the clone interface id.
const toggleTwinAutosync = async ({ protocol, cloneId, next }) => {
  try {
    await apiRequest('/api/v1/interfaces/twin/autosync', {
      method: 'POST',
      data: { protocol, clone_interface_id: cloneId, autosync: next }
    })
    showToast(`Autosync ${next ? 'enabled' : 'disabled'} for this twin`, 'success')
    await refreshTwinLinks()
    await fetchInterfaces()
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
    await fetchInterfaces()
  } catch (e) {
    showToast(e?.message || 'Failed to unlink twin', 'error')
  } finally {
    unlinkTwinTarget.value = null
  }
}

// Open the Gap Analyzer pre-selected on this twin pair.
const openTwinGap = ({ parentId, cloneId }) => {
  const query = {}
  if (parentId) query.parent = parentId
  if (cloneId) query.clone = cloneId
  router.push({ path: '/vpn/unified/connections/gap-analyzer', query })
}
const { showToast } = useToast()

// State
const loading = ref(true)
const error = ref(null)
const interfaces = ref([])
const viewMode = ref('table')
const autostartLoading = ref({})
const stats = ref({
  total: 0,
  active: 0,
  wireguard: 0,
  openvpn: 0,
  ipsec: 0
})

// Add Interface Modal State
const showAddInterfaceModal = ref(false)
const showAddTwinModal = ref(false)
const agents = ref([])

// Exit Pool Config Modal state
const showExitPoolConfigModal = ref(false)
const selectedInterfaceForExitPool = ref(null)

// WireGuard Edit Modal state
const showWireGuardEditModal = ref(false)
const wireGuardEditData = ref({})
const editingInterface = ref(null)

// OpenVPN Edit Modal state
const showOpenVPNEditModal = ref(false)
const wireguardInterfaces = ref([])
const openvpnInterfaces = ref([])
const ipsecInterfaces = ref([])

// Merged interface list used by edit modals so they can detect
// cross-protocol port/CIDR conflicts (same agent, different protocols).
const allInterfaces = computed(() => [
  ...wireguardInterfaces.value.map(i => ({ ...i, protocol: 'wireguard' })),
  ...openvpnInterfaces.value.map(i => ({ ...i, protocol: 'openvpn' })),
  ...ipsecInterfaces.value.map(i => ({ ...i, protocol: 'ipsec' }))
])

// IPSec Edit Modal state
const showIPSecEditModal = ref(false)

// Delete confirmation modal state
const showDeleteModal = ref(false)
const interfaceToDelete = ref(null)
const deleteLoading = ref(false)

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
  return getProtocolDisplayName(filters.value.protocol)
})

// Helper function to get protocol display name (string-based, used for the
// top-of-page filter label where we only have the protocol filter value).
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

// Per-interface protocol name. AmneziaWG runs under protocol="wireguard" in
// the DB (same kernel-tooling family) but should surface as its own brand
// in the UI when obfuscation is on — otherwise the operator can't tell at
// a glance whether DPI bypass is active.
const getInterfaceProtocolName = (iface) => {
  if (iface?.protocol === 'wireguard' && iface?.obfuscation_enabled) {
    return 'AmneziaWG'
  }
  return getProtocolDisplayName(iface?.protocol)
}

// Helper function to get protocol badge class
const getProtocolBadgeClass = (protocol) => {
  switch (protocol) {
    case 'wireguard':
      return 'bg-error-50 text-error-700 ring-error-600/20 dark:bg-error-900/20 dark:text-error-400'
    case 'openvpn':
      return 'bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-900/20 dark:text-warning-400'
    case 'ipsec':
      return 'bg-info-50 text-info-700 ring-info-600/20 dark:bg-info-900/20 dark:text-info-400'
    default:
      return 'bg-surface-secondary text-text-secondary ring-border/20 dark:bg-surface-secondary/20 dark:text-text-tertiary'
  }
}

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
  let list = interfaces.value
  if (sortColumn.value && sortOrder.value) {
    list = [...interfaces.value].sort((a, b) => {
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
  }
  // Keep each digital-twin clone in the row directly below its source.
  return groupTwinsAdjacent(list, twinFor, (i) => i.protocol)
})

// Paginated interfaces
const totalPages = computed(() => Math.ceil(sortedInterfaces.value.length / pageSize.value))
const paginatedInterfaces = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return sortedInterfaces.value.slice(start, end)
})

// Twin-cluster grouping for the current page.
// We group only the paginated slice so pagination counts stay correct.
const _paginatedRef = computed(() => paginatedInterfaces.value)
const { clusters: pagedClusters, isCollapsed, toggleCollapsed } = useClusterGrouping(
  _paginatedRef,
  twinFor,
  (iface) => iface.protocol
)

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

// Role helper functions (matching InterfacesView.vue)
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
      return ShieldCheckIcon
    default:
      return GlobeAltIcon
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
      return 'bg-surface-secondary text-text ring-border'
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

const fetchStats = async () => {
  try {
    const response = await getInterfaceStats()
    if (response) {
      stats.value.total = (response.wireguard_count || 0) + (response.openvpn_count || 0) + (response.ipsec_count || 0)
      stats.value.active = response.active_interfaces || 0
      stats.value.wireguard = response.wireguard_count || 0
      stats.value.openvpn = response.openvpn_count || 0
      stats.value.ipsec = response.ipsec_count || 0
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
    // Refresh the twin-link overlay alongside the interface list
    // (non-blocking — the pills appear when it resolves).
    refreshTwinLinks()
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
    showToast(`Interface "${iface.interface_name}" started`, 'success')
    await fetchInterfaces()
    await fetchStats()
  } catch (err) {
    console.error('Failed to start interface:', err)
    const msg = err?.response?.data?.message || err?.message || 'Unknown error'
    showToast(`Failed to start interface "${iface.interface_name}": ${msg}`, 'error')
  }
}

const handleStop = async (iface) => {
  try {
    await stopInterface(iface.protocol, iface.id)
    showToast(`Interface "${iface.interface_name}" stopped`, 'success')
    await fetchInterfaces()
    await fetchStats()
  } catch (err) {
    console.error('Failed to stop interface:', err)
    const msg = err?.response?.data?.message || err?.message || 'Unknown error'
    showToast(`Failed to stop interface "${iface.interface_name}": ${msg}`, 'error')
  }
}

const handleRestart = async (iface) => {
  try {
    await restartInterface(iface.protocol, iface.id)
    showToast(`Interface "${iface.interface_name}" restarted`, 'success')
    await fetchInterfaces()
  } catch (err) {
    console.error('Failed to restart interface:', err)
    const msg = err?.response?.data?.message || err?.message || 'Unknown error'
    showToast(`Failed to restart interface "${iface.interface_name}": ${msg}`, 'error')
  }
}

const handleEdit = async (iface) => {
  try {
    if (iface.protocol === 'wireguard') {
      // Fetch detailed WireGuard interface data from protocol-specific API
      const detailedIface = await apiRequest(`/api/v1/interfaces/${iface.id}`)

      editingInterface.value = { ...iface, ...detailedIface }

      // Separate IPv4 and IPv6 addresses from the detailed response
      const addressArray = detailedIface.address || []
      const ipv4 = addressArray.find(addr => addr && addr.includes('.')) || ''
      const ipv6 = addressArray.find(addr => addr && addr.includes(':')) || ''
      const dnsArray = detailedIface.dns || []

      wireGuardEditData.value = {
        agentId: detailedIface.agent_id || iface.agent_id || '',
        interfaceName: detailedIface.interface_name || iface.interface_name || '',
        role: detailedIface.interface_role || iface.interface_role || 'server',
        mode: detailedIface.interface_mode || iface.interface_mode || 'server',
        listenPort: detailedIface.listen_port ?? iface.listen_port ?? 51820,
        address: ipv4,
        ipv6Address: ipv6,
        dns: dnsArray.join(', '),
        mtu: detailedIface.mtu || 1420,
        natConfig: {
          enableIPv4NAT: detailedIface.nat_config?.enable_ipv4_nat ?? true,
          enableIPv6NAT: detailedIface.nat_config?.enable_ipv6_nat ?? false
        },
        // Advanced options from detailed API response
        fwMark: detailedIface.fw_mark || 0,
        table: detailedIface.table || 'auto',
        description: detailedIface.description || '',
        autostart: detailedIface.autostart ?? true,
        preUp: detailedIface.pre_up || '',
        postUp: detailedIface.post_up || '',
        preDown: detailedIface.pre_down || '',
        postDown: detailedIface.post_down || '',
        // Overlay provider config
        overlayProviderInterfaceId: detailedIface.overlay_provider_interface_id || null,
        overlayRoutingPolicy: detailedIface.overlay_routing_policy || 'lowest_latency',
        // AmneziaWG obfuscation state — required for the edit modal's
        // ObfuscationSection to pre-fill toggle + values, and for the
        // variantWillSwitch detection in the variant-switch warning modal.
        // The detail API returns obfuscation_enabled (bool) and
        // obfuscation_config (jsonb) at the top level of the interface.
        obfuscation_enabled: detailedIface.obfuscation_enabled === true,
        obfuscation_config: detailedIface.obfuscation_config || null
      }
      showWireGuardEditModal.value = true
    } else if (iface.protocol === 'ipsec') {
      // Fetch detailed IPSec interface data from protocol-specific API
      const detailedIface = await apiRequest(`/api/v1/ipsec/interfaces/${iface.id}`)

      editingInterface.value = { ...iface, ...detailedIface }
      showIPSecEditModal.value = true
    } else {
      // Fetch detailed OpenVPN interface data from protocol-specific API
      const detailedIface = await apiRequest(`/api/v1/openvpn/interfaces/${iface.id}`)

      editingInterface.value = { ...iface, ...detailedIface }
      showOpenVPNEditModal.value = true
    }
  } catch (err) {
    console.error('Failed to fetch detailed interface data:', err)
    // Fallback to basic data if detailed fetch fails
    editingInterface.value = iface
    if (iface.protocol === 'wireguard') {
      const addressArray = iface.address || []
      const ipv4 = addressArray.find(addr => addr && addr.includes('.')) || ''
      const ipv6 = addressArray.find(addr => addr && addr.includes(':')) || ''
      wireGuardEditData.value = {
        agentId: iface.agent_id || '',
        interfaceName: iface.interface_name || '',
        role: iface.interface_role || 'server',
        mode: iface.interface_mode || 'server',
        listenPort: iface.listen_port ?? 51820,
        address: ipv4,
        ipv6Address: ipv6,
        dns: (iface.dns || []).join(', '),
        mtu: iface.mtu || 1420,
        natConfig: { enableIPv4NAT: true, enableIPv6NAT: false },
        fwMark: 0, table: 'auto', description: '', autostart: true,
        preUp: '', postUp: '', preDown: '', postDown: '',
        overlayProviderInterfaceId: null, overlayRoutingPolicy: 'lowest_latency'
      }
      showWireGuardEditModal.value = true
    } else if (iface.protocol === 'ipsec') {
      showIPSecEditModal.value = true
    } else {
      showOpenVPNEditModal.value = true
    }
  }
}

// Migration dialog state
const migrationDialogOpen = ref(false)
const migrationSource = ref({ agentId: '', protocol: '', interfaceId: 0, interfaceName: '', interfaceRole: '' })

const openMigrationDialog = (iface) => {
  migrationSource.value = {
    agentId: iface.agent_id,
    protocol: iface.vpn_type || iface.protocol || 'wireguard',
    interfaceId: iface.id,
    interfaceName: iface.interface_name,
    interfaceRole: iface.interface_role || 'server'
  }
  migrationDialogOpen.value = true
}

const onMigrationComplete = async () => {
  migrationDialogOpen.value = false
  await Promise.all([
    fetchInterfaces(),
    fetchStats(),
    fetchWireGuardInterfaces(),
    fetchOpenVPNInterfaces(),
    fetchIPSecInterfaces()
  ])
}

// Open delete confirmation modal
const handleDelete = (iface) => {
  // Check if interface has connections - prevent deletion
  if (iface.connection_count > 0 || iface.connected_count > 0) {
    showToast(`Cannot delete interface "${iface.interface_name}" - it has ${iface.connection_count} connection(s). Please remove all connections first.`, 'error')
    return
  }
  interfaceToDelete.value = iface
  showDeleteModal.value = true
}

// Close delete modal
const closeDeleteModal = () => {
  showDeleteModal.value = false
  interfaceToDelete.value = null
  deleteLoading.value = false
}

// Execute delete after confirmation
const executeDeleteInterface = async () => {
  if (!interfaceToDelete.value) return

  deleteLoading.value = true
  const iface = interfaceToDelete.value

  try {
    // Call the API to delete the interface
    // This triggers: agent stops interface -> agent deletes interface -> gateway deletes from DB
    await deleteInterface(iface.protocol, iface.id)

    showToast(`Interface "${iface.interface_name}" deleted successfully`, 'success')
    closeDeleteModal()

    // Wait for backend to process before refreshing
    setTimeout(async () => {
      await fetchInterfaces()
      await fetchStats()
    }, 1500)
  } catch (err) {
    console.error('Failed to delete interface:', err)
    showToast(`Failed to delete interface "${iface.interface_name}": ${err.response?.data?.message || err.message}`, 'error')
    deleteLoading.value = false
  }
}

const viewInterfaceDetails = (iface) => {
  selectedInterfaceForExitPool.value = iface
  showExitPoolConfigModal.value = true
}

// Handle WireGuard edit modal submission
// Note: Modal emits snake_case keys, we forward them directly to the API
const handleWireGuardEditSubmit = async (config) => {
  showWireGuardEditModal.value = false

  if (!editingInterface.value) return

  try {
    // The modal already provides properly formatted data with snake_case keys
    // We just need to ensure all required fields are present
    const payload = {
      interface_name: config.interface_name,
      interface_role: config.interface_role,
      interface_mode: config.interface_mode,
      listen_port: config.listen_port,
      address: config.address,
      dns: config.dns,
      mtu: config.mtu,
      // Advanced options (already snake_case from modal)
      fw_mark: config.fw_mark || 0,
      table: config.table || 'auto',
      pre_up: config.pre_up || '',
      post_up: config.post_up || '',
      pre_down: config.pre_down || '',
      post_down: config.post_down || '',
      description: config.description || '',
      autostart: config.autostart ?? true,
      // NAT configuration
      nat_config: config.nat_config || {
        enable_ipv4_nat: true,
        enable_ipv6_nat: false
      },
      // Overlay provider config (if applicable)
      overlay_provider_interface_id: config.overlay_provider_interface_id || null,
      overlay_routing_policy: config.overlay_routing_policy || 'lowest_latency',
      // AmneziaWG obfuscation — both fields MUST be sent on every update;
      // omitting them caused the backend to default obfuscation_enabled=false
      // and the JSONB column to receive an empty-string-cast-to-jsonb error,
      // which then silently rolled back the entire UPDATE (incl. overlay
      // provider link). Keep these flat in the payload as the API expects.
      obfuscation_enabled: config.obfuscation_enabled || false,
      obfuscation_config: config.obfuscation_config || null,
    }

    await apiRequest(`/api/v1/interfaces/${editingInterface.value.id}`, {
      method: 'PUT',
      body: JSON.stringify(payload)
    })

    showToast(`Interface "${payload.interface_name}" updated successfully`, 'success')

    // Reload interfaces
    await fetchInterfaces()
    await fetchStats()
  } catch (err) {
    console.error('Failed to update WireGuard interface:', err)
    const msg = err?.response?.data?.message || err?.message || 'Unknown error'
    showToast(`Failed to update interface: ${msg}`, 'error')
  } finally {
    editingInterface.value = null
    wireGuardEditData.value = {}
  }
}

const toggleAutostart = async (iface) => {
  const key = `${iface.protocol}-${iface.id}`
  autostartLoading.value[key] = true
  try {
    await setInterfaceAutostart(iface.protocol, iface.id, !iface.autostart)
    iface.autostart = !iface.autostart
    showToast(`Autostart ${iface.autostart ? 'enabled' : 'disabled'} for "${iface.interface_name}"`, 'success')
  } catch (err) {
    console.error('Failed to toggle autostart:', err)
    const msg = err?.response?.data?.message || err?.message || 'Unknown error'
    showToast(`Failed to toggle autostart for "${iface.interface_name}": ${msg}`, 'error')
  } finally {
    autostartLoading.value[key] = false
  }
}

// Fetch agents for the modal
const fetchAgents = async () => {
  try {
    const response = await apiRequest('/api/v1/agents')
    // API returns array directly, not wrapped in object
    agents.value = Array.isArray(response) ? response : (response?.agents || [])
  } catch (err) {
    console.error('Failed to fetch agents:', err)
    agents.value = []
  }
}

// Fetch WireGuard interfaces for conflict checking
const fetchWireGuardInterfaces = async () => {
  try {
    const response = await apiRequest('/api/v1/interfaces')
    wireguardInterfaces.value = response?.interfaces || []
  } catch (err) {
    console.error('Failed to fetch WireGuard interfaces:', err)
    wireguardInterfaces.value = []
  }
}

// Fetch OpenVPN interfaces for conflict checking
const fetchOpenVPNInterfaces = async () => {
  try {
    const response = await apiRequest('/api/v1/openvpn/interfaces')
    openvpnInterfaces.value = response?.interfaces || []
  } catch (err) {
    console.error('Failed to fetch OpenVPN interfaces:', err)
    openvpnInterfaces.value = []
  }
}

// Fetch IPSec interfaces for conflict checking
const fetchIPSecInterfaces = async () => {
  try {
    const response = await apiRequest('/api/v1/ipsec/interfaces')
    ipsecInterfaces.value = response?.interfaces || []
  } catch (err) {
    console.error('Failed to fetch IPSec interfaces:', err)
    ipsecInterfaces.value = []
  }
}

// Handle interface creation complete
const handleInterfaceCreated = async (result) => {
  showAddInterfaceModal.value = false

  // UnifiedAddInterfaceModal emits 'complete' with a {protocol, data}
  // result that still needs the create call here. AddTwinModal emits
  // 'created' with NO payload -- its clone job already started
  // server-side, so there is nothing to create, only the refresh below.
  if (result && result.protocol && result.data) {
    const ifaceName = result?.data?.interface_name || 'interface'

    try {
      if (result.protocol === 'wireguard') {
        const { createInterface } = await import('@/services/interfacesApi.js')
        await createInterface(result.data)
      } else if (result.protocol === 'openvpn') {
        const { createOpenVPNInterface } = await import('@/services/openvpnApi.js')
        await createOpenVPNInterface(result.data)
      } else if (result.protocol === 'ipsec') {
        const { createIPSecInterface } = await import('@/services/ipsecApi.js')
        await createIPSecInterface(result.data)
      }
      showToast(`Interface "${ifaceName}" created successfully`, 'success')
    } catch (err) {
      console.error('Failed to create interface:', err)
      const msg = err?.response?.data?.message || err?.message || 'Unknown error'
      showToast(`Failed to create interface "${ifaceName}": ${msg}`, 'error')
    }
  }

  await Promise.all([
    fetchInterfaces(),
    fetchStats(),
    fetchWireGuardInterfaces(),
    fetchOpenVPNInterfaces(),
    fetchIPSecInterfaces()
  ])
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
  fetchAgents()
  fetchWireGuardInterfaces()
  fetchOpenVPNInterfaces()
  fetchIPSecInterfaces()
})
</script>

<template>
  <div class="min-h-screen">
    <!-- Modern Clean Header -->
    <div class="pt-2">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="phead">
          <div>
            <span class="k">[ VPN · CONNECTIONS ]</span>
            <h1>VPN Connections</h1>
            <p class="sub">All peers and clients across WireGuard, OpenVPN, and IPSec</p>
          </div>
          <div class="flex items-center space-x-3">
            <button
              v-if="activeTab === 'connect'"
              @click="connectTabRef?.openCreateTokenModal()"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600"
            >
              <PlusIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
              Create Enrollment Token
            </button>
            <div class="flex items-center space-x-2 text-sm text-text-secondary">
              <div class="w-2 h-2 bg-success-500 rounded-full animate-pulse"></div>
              <span>Live</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Tab Navigation -->
      <div class="border-b border-border mb-6">
        <nav class="-mb-px flex space-x-8" aria-label="Tabs">
          <button
            @click="activeTab = 'connections'"
            :class="[
              activeTab === 'connections'
                ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                : 'border-transparent text-text-secondary hover:border-border hover:text-text',
              'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium transition-colors'
            ]"
          >
            All Connections
            <span :class="[
              activeTab === 'connections'
                ? 'bg-primary-100 text-primary-600 dark:bg-primary-900/50 dark:text-primary-400'
                : 'bg-surface-tertiary text-text',
              'ml-3 rounded-full py-0.5 px-2.5 text-xs font-medium'
            ]">
              {{ totalItems }}
            </span>
          </button>
          <button
            @click="activeTab = 'connect'"
            :class="[
              activeTab === 'connect'
                ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                : 'border-transparent text-text-secondary hover:border-border hover:text-text',
              'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium transition-colors'
            ]"
          >
            Connect Clients
            <span v-if="connectClientsCount > 0" :class="[
              activeTab === 'connect'
                ? 'bg-primary-100 text-primary-600 dark:bg-primary-900/50 dark:text-primary-400'
                : 'bg-surface-tertiary text-text',
              'ml-3 rounded-full py-0.5 px-2.5 text-xs font-medium'
            ]">
              {{ connectClientsCount }}
            </span>
          </button>
          <button
            @click="activeTab = 'templates'"
            :class="[
              activeTab === 'templates'
                ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                : 'border-transparent text-text-secondary hover:border-border hover:text-text',
              'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium transition-colors'
            ]"
          >
            Templates
            <span v-if="totalTemplates > 0" class="ml-2 rounded-full bg-primary-100 dark:bg-primary-900/30 px-2 py-0.5 text-xs font-medium text-primary-600 dark:text-primary-400">{{ totalTemplates }}</span>
          </button>
          <button
            @click="activeTab = 'site-to-site'"
            :class="[
              activeTab === 'site-to-site'
                ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                : 'border-transparent text-text-secondary hover:border-border hover:text-text',
              'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium transition-colors'
            ]"
          >
            Site-to-Site
            <span v-if="s2sLinkCount > 0" :class="[
              activeTab === 'site-to-site'
                ? 'bg-primary-100 text-primary-600 dark:bg-primary-900/50 dark:text-primary-400'
                : 'bg-surface-tertiary text-text',
              'ml-3 rounded-full py-0.5 px-2.5 text-xs font-medium'
            ]">
              {{ s2sLinkCount }}
            </span>
          </button>
          <button
            @click="activeTab = 'gap-analyzer'"
            :class="[
              activeTab === 'gap-analyzer'
                ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                : 'border-transparent text-text-secondary hover:border-border hover:text-text',
              'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium transition-colors'
            ]"
          >
            Gap Analyzer
          </button>
          <button
            @click="activeTab = 'migration-jobs'"
            :class="[
              activeTab === 'migration-jobs'
                ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                : 'border-transparent text-text-secondary hover:border-border hover:text-text',
              'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium transition-colors'
            ]"
          >
            Migration Jobs
          </button>
        </nav>
      </div>

      <!-- Gap Analyzer Tab Content -->
      <div v-if="activeTab === 'gap-analyzer'">
        <GapAnalyzer />
      </div>

      <!-- Migration Jobs Tab Content -->
      <div v-if="activeTab === 'migration-jobs'">
        <MigrationJobs />
      </div>

      <!-- Connections Tab Content -->
      <div v-show="activeTab === 'connections'">
        <!-- Stats Overview Cards -->
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-6 gap-4 mb-8">
          <!-- Total Connections -->
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Connections</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ totalItems }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <UsersIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">All VPN connections</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>

          <!-- Connected -->
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Connected</p>
                  <p class="mt-3 text-4xl font-bold text-primary-600 dark:text-primary-400 tabular-nums leading-tight">{{ connectedCount }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                    <CheckCircleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Currently active</p>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>

          <!-- Disconnected -->
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Disconnected</p>
                  <p class="mt-3 text-4xl font-bold text-text-secondary tabular-nums leading-tight">{{ totalItems - connectedCount }}</p>
                </div>
                <div class="flex-shrink-0 ml-4">
                  <div class="p-2.5 bg-surface-tertiary rounded-lg">
                    <XCircleIcon class="h-7 w-7 text-text-secondary" />
                  </div>
                </div>
              </div>
              <p class="text-xs text-text-secondary truncate">Currently inactive</p>
            </div>
            <div class="h-1 bg-text-tertiary"></div>
          </div>

          <!-- WireGuard Connections -->
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">WireGuard</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ wireguardCount }}</p>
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
              <p class="text-xs text-text-secondary truncate">WireGuard peers</p>
            </div>
            <div class="h-1 bg-error-500"></div>
          </div>

          <!-- OpenVPN Connections -->
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">OpenVPN</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ openvpnCount }}</p>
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
              <p class="text-xs text-text-secondary truncate">OpenVPN clients</p>
            </div>
            <div class="h-1 bg-warning-500"></div>
          </div>

          <!-- IPSec Connections -->
          <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
            <div class="p-6 h-[150px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">IPSec</p>
                  <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ ipsecCount }}</p>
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
              <p class="text-xs text-text-secondary truncate">IPSec/IKEv2 connections</p>
            </div>
            <div class="h-1 bg-info-500"></div>
          </div>
        </div>

        <!-- View Toggle and Filter Bar -->
        <div class="flex items-center justify-between mb-6">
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
              <AppTooltip text="Geo View">
              <button
                @click="viewMode = 'geo'"
                :class="[
                  viewMode === 'geo'
                    ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                    : 'text-text-secondary hover:text-text',
                  'rounded-md px-3 py-2 text-sm font-medium'
                ]"
               
              >
                <GlobeAltIcon class="h-5 w-5" />
              </button>
              </AppTooltip>
            </nav>

            <!-- Search -->
            <div class="relative">
              <MagnifyingGlassIcon class="pointer-events-none absolute left-3 top-1/2 h-5 w-5 -translate-y-1/2 text-text-tertiary" />
              <input
                type="text"
                v-model="filters.search"
                placeholder="Search connections..."
                class="block w-64 rounded-lg border-0 py-2 pl-10 pr-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-background"
              />
            </div>

            <!-- Protocol Filter -->
            <Menu as="div" class="relative inline-block">
              <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-background px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-secondary">
                {{ protocolLabel }}
                <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-2 w-48 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.protocol = null" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <UsersIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        All Protocols
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.protocol = 'wireguard'" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <svg class="mr-3 size-5 fill-proto-wireguard" viewBox="0 0 24 24"  aria-hidden="true"><path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/></svg>
                        WireGuard
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.protocol = 'openvpn'" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <svg class="mr-3 size-5 fill-proto-openvpn" viewBox="0 0 24 24"  aria-hidden="true"><path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/></svg>
                        OpenVPN
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.protocol = 'ipsec'" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <StrongSwanIcon :class="[active ? 'text-text' : 'text-proto-ipsec', 'mr-3 size-5']" aria-hidden="true" />
                        IPSec
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>

            <!-- Interface Filter -->
            <Menu as="div" class="relative inline-block">
              <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-background px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-secondary">
                {{ interfaceLabel }}
                <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg max-h-64 overflow-y-auto">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.interface_name = null" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <GlobeAltIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        All Interfaces
                      </button>
                    </MenuItem>
                    <MenuItem v-for="ifaceName in availableInterfaces" :key="ifaceName" v-slot="{ active }">
                      <button @click="filters.interface_name = ifaceName" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left', filters.interface_name === ifaceName ? 'font-semibold' : '']">
                        <GlobeAltIcon :class="[active ? 'text-text' : 'text-primary-500', 'mr-3 size-4']" aria-hidden="true" />
                        {{ ifaceName }}
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>

            <!-- Status Filter -->
            <Menu as="div" class="relative inline-block">
              <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-background px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-secondary">
                {{ statusLabel }}
                <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-2 w-48 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.is_connected = null" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <CheckCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        All Status
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.is_connected = true" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <CheckCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        Connected
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button @click="filters.is_connected = false" :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                        <XCircleIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                        Disconnected
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
          </div>

          <div class="flex items-center gap-2">
            <!-- Add Connection Dropdown -->
            <Menu as="div" class="relative inline-block">
              <MenuButton class="inline-flex items-center px-4 py-2 bg-primary-600 text-white text-sm font-medium rounded-lg hover:bg-primary-700 transition-colors">
                <PlusIcon class="h-4 w-4 mr-2" />
                Add Connection
                <ChevronDownIcon class="h-4 w-4 ml-2" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="startAddConnection('simple')"
                        :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                      >
                        <BoltIcon class="mr-3 h-5 w-5 text-primary-500" />
                        <div>
                          <div class="font-medium">Add Simple</div>
                          <div class="text-xs text-text-secondary">Quick creation with essentials</div>
                        </div>
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="startAddConnection('manual')"
                        :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                      >
                        <Cog6ToothIcon class="mr-3 h-5 w-5 text-secondary-500" />
                        <div>
                          <div class="font-medium">Add Manually</div>
                          <div class="text-xs text-text-secondary">Full configuration options</div>
                        </div>
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="startAddConnection('template')"
                        :class="[active ? 'bg-surface-secondary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                      >
                        <DocumentDuplicateIcon class="mr-3 h-5 w-5 text-info-500" />
                        <div>
                          <div class="font-medium">Add from Template</div>
                          <div class="text-xs text-text-secondary">Use existing template</div>
                        </div>
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>

            <!-- Refresh -->
            <button
              @click="fetchConnections"
              :disabled="loading"
              class="inline-flex items-center px-3 py-2 bg-surface border border-border text-text text-sm font-medium rounded-lg hover:bg-surface-tertiary transition-colors"
            >
              <ArrowPathIcon :class="['h-4 w-4 mr-2', loading && 'animate-spin']" />
              Refresh
            </button>
          </div>
        </div>

        <!-- Loading State -->
        <div v-if="loading" class="pb-12">
          <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
            <div class="px-4 py-12 text-center bg-surface">
              <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
              <p class="mt-2 text-sm text-text-secondary">Loading connections...</p>
            </div>
          </div>
        </div>

        <!-- Error State -->
        <div v-else-if="error" class="pb-12">
          <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
            <div class="px-4 py-12 text-center bg-surface">
              <p class="text-sm text-primary-600 dark:text-primary-400">{{ error }}</p>
              <button
                @click="fetchConnections"
                class="mt-4 inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
              >
                <ArrowPathIcon class="h-4 w-4" />
                Retry
              </button>
            </div>
          </div>
        </div>

        <!-- Table View -->
        <div v-else-if="viewMode === 'table' && sortedConnections.length > 0" class="pb-12">
          <div class="card rounded-xl shadow-sm">
            <div class="p-6 border-b border-border">
              <div class="flex items-center justify-between">
                <div>
                  <h3 class="text-lg font-semibold text-text">VPN Connections</h3>
                  <p class="mt-1 text-sm text-text-secondary">{{ sortedConnections.length }} connection(s) total</p>
                </div>
                <!-- Pagination Controls -->
                <div class="flex items-center space-x-1">
                  <button
                    @click="currentPage = Math.max(1, currentPage - 1)"
                    :disabled="currentPage === 1"
                    class="p-1 rounded text-text-secondary hover:text-text hover:bg-surface-tertiary disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
                  >
                    <ChevronLeftIcon class="h-5 w-5" />
                  </button>
                  <span class="text-sm text-text-secondary px-2">
                    {{ ((currentPage - 1) * pageSize) + 1 }}-{{ Math.min(currentPage * pageSize, sortedConnections.length) }} of {{ sortedConnections.length }}
                  </span>
                  <button
                    @click="currentPage = Math.min(totalPages, currentPage + 1)"
                    :disabled="currentPage === totalPages"
                    class="p-1 rounded text-text-secondary hover:text-text hover:bg-surface-tertiary disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
                  >
                    <ChevronRightIcon class="h-5 w-5" />
                  </button>
                </div>
              </div>
            </div>
            <!-- Bulk Action Bar -->
            <div v-if="selectedConnections.length > 0" class="mb-4 p-3 bg-primary-50 dark:bg-primary-900/20 border border-primary-200 dark:border-primary-800 rounded-lg flex items-center justify-between">
              <span class="text-sm font-medium text-primary-700 dark:text-primary-300">
                {{ selectedConnections.length }} connection{{ selectedConnections.length !== 1 ? 's' : '' }} selected
              </span>
              <div class="flex items-center space-x-2">
                <button @click="bulkDeleteSelected" :disabled="bulkDeleting" class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-white bg-error-600 hover:bg-error-700 rounded-md disabled:opacity-50">
                  <TrashIcon class="w-4 h-4 mr-1.5" />
                  {{ bulkDeleting ? 'Deleting...' : 'Delete Selected' }}
                </button>
                <button @click="selectedConnections = []" class="px-3 py-1.5 text-sm text-text-secondary hover:text-text">
                  Clear
                </button>
              </div>
            </div>

            <div class="overflow-x-auto">
              <table class="min-w-full divide-y divide-border">
                <thead class="bg-surface-secondary">
                  <tr>
                    <th scope="col" class="relative px-7 sm:w-12 sm:px-6">
                      <input type="checkbox" :checked="allConnectionsSelected" @change="toggleSelectAll" class="absolute left-4 top-1/2 -mt-2 h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-600 dark:border-border dark:bg-surface dark:ring-offset-surface" />
                    </th>
                    <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                      <button @click="sortBy('connection_name')" class="group inline-flex items-center">
                        Connection Name
                        <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                          <ChevronDownIcon v-if="sortColumn === 'connection_name' && sortOrder === 'desc'" class="h-4 w-4" />
                          <ChevronUpIcon v-else-if="sortColumn === 'connection_name' && sortOrder === 'asc'" class="h-4 w-4" />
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
                        Interface
                        <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                          <ChevronDownIcon v-if="sortColumn === 'interface_name' && sortOrder === 'desc'" class="h-4 w-4" />
                          <ChevronUpIcon v-else-if="sortColumn === 'interface_name' && sortOrder === 'asc'" class="h-4 w-4" />
                          <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                        </span>
                      </button>
                    </th>
                    <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Endpoint</th>
                    <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                      <button @click="sortBy('is_connected')" class="group inline-flex items-center">
                        Status
                        <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                          <ChevronDownIcon v-if="sortColumn === 'is_connected' && sortOrder === 'desc'" class="h-4 w-4" />
                          <ChevronUpIcon v-else-if="sortColumn === 'is_connected' && sortOrder === 'asc'" class="h-4 w-4" />
                          <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                        </span>
                      </button>
                    </th>
                    <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
                  </tr>
                </thead>
                <tbody class="bg-surface divide-y divide-border">
                  <tr v-for="conn in paginatedConnections" :key="`${conn.protocol}-${conn.id}`" class="hover:bg-surface-secondary transition-colors" :class="isConnectionSelected(conn) ? 'bg-primary-50 dark:bg-primary-900/20' : ''">
                    <td class="relative px-7 sm:w-12 sm:px-6">
                      <input type="checkbox" :checked="isConnectionSelected(conn)" @change="toggleConnectionSelection(conn)" class="absolute left-4 top-1/2 -mt-2 h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-600 dark:border-border dark:bg-surface dark:ring-offset-surface" />
                    </td>
                    <td class="px-6 py-3">
                      <div class="flex items-center space-x-3">
                        <PeerAvatar :peer-type="getConnectionType(conn)" size="md" />
                        <div class="min-w-0">
                          <div class="text-sm font-medium text-text truncate">{{ conn.connection_name }}</div>
                          <div class="text-[11px] text-text-secondary font-mono">
                            {{ conn.identifier ? truncateKey(conn.identifier) : conn.certificate_cn || '-' }}
                          </div>
                          <div v-if="extractConnectionIP(conn)" class="text-[11px] text-text-secondary font-mono truncate" :title="extractConnectionIP(conn)">
                            {{ truncateIP(extractConnectionIP(conn)) }}
                          </div>
                        </div>
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="flex items-center" :title="getProtocolDisplayName(conn.protocol, conn.obfuscation_enabled)">
                        <!-- AmneziaWG (when parent interface has obfuscation enabled) -->
                        <AmneziaWGIcon v-if="conn.protocol === 'wireguard' && conn.obfuscation_enabled" size-class="h-5 w-5" />
                        <!-- WireGuard Official Logo (brand color: rgb(var(--color-proto-wireguard))) -->
                        <svg v-else-if="conn.protocol === 'wireguard'" class="h-5 w-5 fill-proto-wireguard" viewBox="0 0 24 24" >
                          <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                        </svg>
                        <!-- OpenVPN Official Logo (brand color: rgb(var(--color-proto-openvpn))) -->
                        <svg v-else-if="conn.protocol === 'openvpn'" class="h-5 w-5 fill-proto-openvpn" viewBox="0 0 24 24" >
                          <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                        </svg>
                        <!-- IPSec Icon -->
                        <StrongSwanIcon v-else class="h-5 w-5 text-proto-ipsec" />
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="text-sm text-text">{{ conn.interface_name }}</div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div v-if="conn.endpoint" class="flex items-center space-x-2">
                        <div
                          v-if="geolocationAvailable && getGeoData(conn.endpoint)"
                          class="cursor-pointer"
                          @mouseenter="showTooltip($event, conn.endpoint)"
                          @mouseleave="hideTooltip"
                        >
                          <FlagIcon
                            :country-code="getGeoData(conn.endpoint)?.country_code || 'XX'"
                            :country-name="getGeoData(conn.endpoint)?.country"
                            :show-tooltip="false"
                            size="md"
                          />
                        </div>
                        <span class="text-sm text-text-secondary font-mono" :title="conn.endpoint">{{ formatEndpoint(conn.endpoint) }}</span>
                      </div>
                      <span v-else class="text-sm text-text-tertiary">-</span>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="flex flex-col gap-1">
                        <div class="flex items-center gap-1.5">
                          <span :class="getStatusBadge(conn.is_connected)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset w-fit">
                            {{ conn.is_connected ? 'Connected' : 'Disconnected' }}
                          </span>
                          <span
                            v-if="conn.connection_method && getConnectionMethodBadge(conn.connection_method)"
                            :class="getConnectionMethodBadge(conn.connection_method).classes"
                            class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset"
                          >
                            {{ getConnectionMethodBadge(conn.connection_method).label }}
                          </span>
                          <span
                            v-if="conn.mtu_warning"
                            :title="`MTU ${conn.mtu_warning.interface_mtu} exceeds recommended ${conn.mtu_warning.recommended_mtu}. ${conn.mtu_warning.tx_dropped || 0} packets dropped.`"
                            class="inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset cursor-help bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-400/10 dark:text-warning-400 dark:ring-warning-400/30"
                          >
                            <ExclamationTriangleIcon class="h-3 w-3" />
                            MTU
                          </span>
                        </div>
                        <div v-if="conn.last_handshake" class="text-xs text-text-secondary">
                          Last seen: {{ formatDate(conn.last_handshake) }}
                        </div>
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium space-x-2">
                      <!-- Download/View Config -->
                      <button
                        @click="downloadConfig(conn)"
                        class="inline-flex items-center text-info-600 hover:text-info-900 dark:text-info-400 dark:hover:text-info-300 transition-colors"
                        :title="conn.protocol === 'wireguard' ? 'Download Config' : 'View/Download Config'"
                      >
                        <ArrowDownTrayIcon class="h-4 w-4" />
                      </button>
                      <!-- VPN Exit Routing (if overlay client) -->
                      <button
                        v-if="isOverlayConnection(conn)"
                        @click="openRoutingConfig(conn)"
                        class="inline-flex items-center text-secondary-600 hover:text-secondary-900 dark:text-secondary-400 dark:hover:text-secondary-300 transition-colors"
                        title="Configure VPN Exit Routing"
                      >
                        <GlobeAltIcon class="h-4 w-4" />
                      </button>
                      <!-- Clone / Move -->
                      <AppTooltip text="Clone / Move to another interface">
                      <button
                        @click="openCloneMoveDialog(conn)"
                        class="inline-flex items-center text-primary-600 hover:text-primary-900 dark:text-primary-400 dark:hover:text-primary-300 transition-colors"
                       
                      >
                        <ArrowsRightLeftIcon class="h-4 w-4" />
                      </button>
                      </AppTooltip>
                      <!-- Edit -->
                      <AppTooltip text="Edit">
                      <button
                        @click="editConnection(conn)"
                        class="inline-flex items-center text-secondary-600 hover:text-secondary-900 dark:text-secondary-400 dark:hover:text-secondary-300 transition-colors"
                       
                      >
                        <PencilIcon class="h-4 w-4" />
                      </button>
                      </AppTooltip>
                      <!-- Regenerate Certificate (OpenVPN only) -->
                      <button
                        v-if="conn.protocol === 'openvpn'"
                        @click="regenerateCertificate(conn)"
                        :disabled="regeneratingCert"
                        class="inline-flex items-center text-proto-ipsec-600 hover:text-proto-ipsec-900-400 dark:hover:text-proto-ipsec-300 transition-colors disabled:opacity-50"
                        title="Regenerate Certificate"
                      >
                        <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': regeneratingCert }" />
                      </button>
                      <!-- Disconnect (OpenVPN only when connected) -->
                      <button
                        v-if="conn.is_connected && conn.protocol === 'openvpn'"
                        @click="disconnectConnection(conn)"
                        class="inline-flex items-center text-warning-600 hover:text-warning-900 dark:text-warning-400 dark:hover:text-warning-300 transition-colors"
                        title="Disconnect"
                      >
                        <XMarkIcon class="h-4 w-4" />
                      </button>
                      <!-- Delete -->
                      <AppTooltip text="Delete">
                      <button
                        @click="confirmDelete(conn)"
                        class="inline-flex items-center text-error-600 hover:text-error-900 dark:text-error-400 dark:hover:text-error-300 transition-colors"
                       
                      >
                        <TrashIcon class="h-4 w-4" />
                      </button>
                      </AppTooltip>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <!-- Bottom Pagination Info -->
            <div v-if="sortedConnections.length > 0" class="px-6 py-4 border-t border-border">
              <div class="text-sm text-text-secondary">
                Showing {{ ((currentPage - 1) * pageSize) + 1 }} to {{ Math.min(currentPage * pageSize, sortedConnections.length) }} of {{ sortedConnections.length }} connection(s)
              </div>
            </div>
          </div>
        </div>

        <!-- Card View -->
        <div v-else-if="viewMode === 'cards' && sortedConnections.length > 0" class="pb-12">
          <ul role="list" class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
            <li
              v-for="conn in paginatedConnections"
              :key="`card-${conn.protocol}-${conn.id}`"
              class="col-span-1 flex flex-col divide-y divide-border/20 card text-center hover:shadow-md transition-all"
            >
              <div class="flex flex-1 flex-col p-6">
                <!-- Icon -->
                <div class="mx-auto flex-shrink-0">
                  <PeerAvatar :peer-type="getConnectionType(conn)" size="xl" />
                </div>

                <!-- Connection Name -->
                <h3 class="mt-6 text-sm font-semibold text-text">{{ conn.connection_name }}</h3>

                <dl class="mt-1 flex grow flex-col justify-between">
                  <!-- Protocol -->
                  <dt class="sr-only">Protocol</dt>
                  <dd class="text-xs text-text-secondary flex items-center justify-center space-x-1">
                    <span>{{ getProtocolDisplayName(conn.protocol, conn.obfuscation_enabled) }}</span>
                  </dd>

                  <!-- Interface -->
                  <dt class="sr-only">Interface</dt>
                  <dd class="mt-3 text-xs text-text-secondary flex items-center justify-center space-x-1">
                    <GlobeAltIcon class="h-3 w-3" />
                    <span>{{ conn.interface_name }}</span>
                  </dd>

                  <!-- Identifier / Public Key -->
                  <dt class="sr-only">Identifier</dt>
                  <dd class="mt-3 text-xs text-text-secondary font-mono">
                    {{ conn.identifier ? truncateKey(conn.identifier) : conn.certificate_cn || '-' }}
                  </dd>

                  <!-- Status -->
                  <dd class="mt-3 flex justify-center items-center gap-2 flex-wrap">
                    <span :class="getStatusBadge(conn.is_connected)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">
                      {{ conn.is_connected ? 'Connected' : 'Disconnected' }}
                    </span>
                    <span
                      v-if="conn.connection_method && getConnectionMethodBadge(conn.connection_method)"
                      :class="getConnectionMethodBadge(conn.connection_method).classes"
                      class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset"
                    >
                      {{ getConnectionMethodBadge(conn.connection_method).label }}
                    </span>
                    <span
                      v-if="conn.mtu_warning"
                      :title="`MTU ${conn.mtu_warning.interface_mtu} > recommended ${conn.mtu_warning.recommended_mtu}`"
                      :class="conn.mtu_warning.severity === 'critical'
                        ? 'bg-error-50 text-error-700 ring-error-600/20 dark:bg-error-400/10 dark:text-error-400 dark:ring-error-400/30'
                        : 'bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-400/10 dark:text-warning-400 dark:ring-warning-400/30'"
                      class="inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset cursor-help"
                    >
                      <ExclamationTriangleIcon class="h-3 w-3" />
                      MTU
                    </span>
                  </dd>

                  <!-- Endpoint with Flag -->
                  <dd class="mt-3 text-xs text-text-secondary">
                    <div
                      v-if="conn.endpoint && geolocationAvailable && getGeoData(conn.endpoint)"
                      class="flex items-center justify-center space-x-2 cursor-pointer rounded-md px-2 py-1 transition-colors hover:bg-surface-tertiary"
                      @mouseenter="showTooltip($event, conn.endpoint)"
                      @mouseleave="hideTooltip"
                    >
                      <FlagIcon
                        :country-code="getGeoData(conn.endpoint)?.country_code"
                        :show-tooltip="false"
                        size="md"
                      />
                      <code class="font-mono">{{ formatEndpoint(conn.endpoint) }}</code>
                    </div>
                    <div v-else-if="conn.endpoint" class="font-mono" :title="conn.endpoint">{{ formatEndpoint(conn.endpoint) }}</div>
                    <div v-else class="text-text-secondary">No endpoint</div>
                  </dd>

                  <!-- Last Seen -->
                  <dd v-if="conn.last_handshake" class="mt-3 text-xs text-text-secondary">
                    Last seen: {{ formatDate(conn.last_handshake) }}
                  </dd>
                </dl>
              </div>

              <!-- Card Actions -->
              <div>
                <div class="-mt-px flex divide-x divide-border/20">
                  <!-- Download/View Config -->
                  <div class="flex w-0 flex-1">
                    <button
                      type="button"
                      @click="downloadConfig(conn)"
                      class="relative inline-flex w-0 flex-1 items-center justify-center rounded-bl-lg border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-info-50 dark:hover:bg-info-900/20 transition-colors"
                      :title="conn.protocol === 'wireguard' ? 'Download Config' : 'View/Download Config'"
                    >
                      <ArrowDownTrayIcon class="h-5 w-5" aria-hidden="true" />
                    </button>
                  </div>

                  <!-- VPN Exit Routing (if overlay client) -->
                  <div v-if="isOverlayConnection(conn)" class="-ml-px flex w-0 flex-1">
                    <AppTooltip text="VPN Exit Routing">
                    <button
                      type="button"
                      @click="openRoutingConfig(conn)"
                      class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-secondary-50 dark:hover:bg-secondary-900/20 transition-colors"
                     
                    >
                      <GlobeAltIcon class="h-5 w-5" aria-hidden="true" />
                    </button>
                    </AppTooltip>
                  </div>

                  <!-- Regenerate Certificate (OpenVPN only) -->
                  <div v-if="conn.protocol === 'openvpn'" class="-ml-px flex w-0 flex-1">
                    <AppTooltip text="Regenerate Certificate">
                    <button
                      type="button"
                      @click="regenerateCertificate(conn)"
                      :disabled="regeneratingCert"
                      class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-proto-ipsec-600-400 hover:bg-proto-ipsec-50 dark:hover:bg-proto-ipsec-900/20 transition-colors disabled:opacity-50"
                     
                    >
                      <ArrowPathIcon class="h-5 w-5" :class="{ 'animate-spin': regeneratingCert }" aria-hidden="true" />
                    </button>
                    </AppTooltip>
                  </div>

                  <!-- Edit -->
                  <div class="-ml-px flex w-0 flex-1">
                    <AppTooltip text="Edit">
                    <button
                      type="button"
                      @click="editConnection(conn)"
                      class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-secondary-50 dark:hover:bg-secondary-900/20 transition-colors"
                     
                    >
                      <PencilIcon class="h-5 w-5" aria-hidden="true" />
                    </button>
                    </AppTooltip>
                  </div>

                  <!-- Delete -->
                  <div class="-ml-px flex w-0 flex-1">
                    <AppTooltip text="Delete">
                    <button
                      type="button"
                      @click="confirmDelete(conn)"
                      class="relative inline-flex w-0 flex-1 items-center justify-center rounded-br-lg border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors"
                     
                    >
                      <TrashIcon class="h-5 w-5" aria-hidden="true" />
                    </button>
                    </AppTooltip>
                  </div>
                </div>
              </div>
            </li>
          </ul>

          <!-- Pagination for Cards -->
          <div class="mt-6 flex items-center justify-center space-x-1">
            <button
              @click="currentPage = Math.max(1, currentPage - 1)"
              :disabled="currentPage <= 1"
              class="p-1 rounded text-text-secondary hover:text-text hover:bg-surface-tertiary disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
            >
              <ChevronLeftIcon class="h-5 w-5" />
            </button>
            <span class="text-sm text-text-secondary px-2">
              {{ ((currentPage - 1) * pageSize) + 1 }}-{{ Math.min(currentPage * pageSize, sortedConnections.length) }} of {{ sortedConnections.length }}
            </span>
            <button
              @click="currentPage = Math.min(totalPages, currentPage + 1)"
              :disabled="currentPage >= totalPages"
              class="p-1 rounded text-text-secondary hover:text-text hover:bg-surface-tertiary disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
            >
              <ChevronRightIcon class="h-5 w-5" />
            </button>
          </div>
        </div>

        <!-- Geo View -->
        <div v-else-if="viewMode === 'geo'" class="pb-12">
          <PeersGeoGraph
            filter="clients"
            title="VPN Connections Geographic Distribution"
            subtitle="Geographic distribution of VPN connections - Click on markers to view/edit"
            :search-term="filters.search"
            @peer-click="handleConnectionClick"
          />
        </div>

        <!-- Empty State -->
        <div v-else-if="sortedConnections.length === 0 && !loading && !error" class="pb-12">
          <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
            <div class="px-4 py-12 text-center bg-surface">
              <UsersIcon class="mx-auto h-12 w-12 text-text-tertiary" />
              <h3 class="mt-2 text-sm font-semibold text-text">No connections found</h3>
              <p class="mt-1 text-sm text-text-secondary">No VPN connections match your current filters.</p>
            </div>
          </div>
        </div>
      </div>
      <!-- End Connections Tab Content -->

      <!-- Connect Clients Tab Content -->
      <div v-show="activeTab === 'connect'">
        <ConnectClientsTab
          ref="connectTabRef"
          :peers="connectClientPeers"
          :interfaces="wireguardInterfaces"
          :loading="loading"
          :gateway-url="gatewayUrl"
          :geo-data-cache="geoDataCache"
          :geolocation-available="geolocationAvailable"
          @edit-peer="handleConnectClientEdit"
          @delete-peer="handleConnectClientDelete"
          @manage-routing="openRoutingConfig"
        />
      </div>

      <!-- Templates Tab Content -->
      <div v-if="activeTab === 'templates'" class="space-y-6">
        <!-- Stats Cards -->
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
          <!-- Total Templates -->
          <div class="card relative overflow-hidden rounded-xl shadow-sm">
            <div class="p-6 h-[120px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Templates</p>
                  <p class="mt-2 text-3xl font-bold text-text">{{ templateStats.total }}</p>
                </div>
                <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <DocumentDuplicateIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <div class="h-1 bg-primary-500"></div>
          </div>

          <!-- WireGuard Templates -->
          <div class="card relative overflow-hidden rounded-xl shadow-sm">
            <div class="p-6 h-[120px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">WireGuard</p>
                  <p class="mt-2 text-3xl font-bold text-text">{{ templateStats.wireguard }}</p>
                </div>
                <div class="p-2 bg-proto-wireguard/10 rounded-lg">
                  <svg class="h-6 w-6 flex-shrink-0 fill-proto-wireguard" viewBox="0 0 24 24"  style="shape-rendering: geometricPrecision;">
                    <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                  </svg>
                </div>
              </div>
            </div>
            <div class="h-1 bg-proto-wireguard"></div>
          </div>

          <!-- OpenVPN Templates -->
          <div class="card relative overflow-hidden rounded-xl shadow-sm">
            <div class="p-6 h-[120px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">OpenVPN</p>
                  <p class="mt-2 text-3xl font-bold text-text">{{ templateStats.openvpn }}</p>
                </div>
                <div class="p-2 bg-proto-openvpn/10 rounded-lg">
                  <svg class="h-6 w-6 flex-shrink-0 fill-proto-openvpn" viewBox="0 0 24 24"  style="shape-rendering: geometricPrecision;">
                    <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                  </svg>
                </div>
              </div>
            </div>
            <div class="h-1 bg-proto-openvpn"></div>
          </div>

          <!-- IPSec Templates -->
          <div class="card relative overflow-hidden rounded-xl shadow-sm">
            <div class="p-6 h-[120px] flex flex-col justify-between">
              <div class="flex items-start justify-between">
                <div class="flex-1">
                  <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">IPSec</p>
                  <p class="mt-2 text-3xl font-bold text-text">{{ templateStats.ipsec }}</p>
                </div>
                <div class="p-2 bg-proto-ipsec/10 rounded-lg">
                  <svg class="h-6 w-6 flex-shrink-0 fill-proto-ipsec" viewBox="0 0 80 50" >
                    <path fill-rule="evenodd" d="M79.54,8.91c-1.1-.81-2.12-.6-3.65-.16-.36,.08-.72,.16-1.08,.24-.74-.16-1.66-.69-2.25-1.08-1.27-.86-.51-1.24-.24-2.33,.15-.61,.06-1.38-.08-1.93-.04-.2-.08-.4-.12-.6-.29-.47-1.87-1.25-2.45-1.52-1.23-.58-2.54-1.06-4.09-1.36-3.82-.74-8.23,1.19-9.35,3.45-.35,.7-.64,1.76-.48,2.73,.74,4.55,3.54,4.87,5.78,7.66,2.15,2.68,4.61,5.4,5.86,8.95,2.3,6.53-2.01,12.33-5.82,15.05-1.98,1.41-4.36,2.8-7.26,3.25,.24,.82,.48,1.63,.72,2.45,.58,1.81,.38,3.89,.32,5.82,1.87-.12,3.72-.79,5.26-1.32,8.22-2.86,12.22-8.15,15.01-16.29,1.54-4.49,.79-10.31-1.12-13.84-.72-1.33-1.67-2.43-2.57-3.57-.71-.9-2.2-2.58-3.25-3.05-.07-.08-.13-.16-.2-.24,1.42,.05,2.84,.11,4.25,.16,1.89,.29,4.02-.19,5.38-.52,1.07-.26,1.56-.25,2.09-1-.04-.53-.32-.68-.64-.92Zm-19.98,15.13c-.98-4.36-4.77-6.5-7.83-8.83-.97-.74-1.68-2.07-2.33-3.13-.77-1.27-1.91-3.78-1.52-5.98,.19-1.08,.49-2.11,.68-3.05-4.1-.23-8.77-.95-12.6-.24-8.21,1.52-13.17,6.51-16.73,12.52-1.06,1.79-2.35,3.44-3.29,5.22-.91,1.72-1.41,3.71-2.13,5.5-1.95,4.87-3.9,9.65-8.19,12.4C4.03,39.46,2.35,40.84,0,40.85v9.11c5.58,.01,11.16,.03,16.73,.04-.03-.67-.05-1.34-.08-2.01,0-3.08,.5-5.5,1.52-7.62,2.44-5.06,4.85-7.49,9.51-10.31,.92-.56,1.96-.66,3.01-1.12,1.87-.83,5.35-1.18,7.91-.68,4.06,.79,7.2,2.33,9.79,4.57,.87,.75,1.57,1.72,2.45,2.45v.08c.01-.08,.03-.16,.04-.24,1.21,.55,3.34-.89,4.05-1.36,2.72-1.81,5.62-5.21,4.61-9.71Z"/>
                  </svg>
                </div>
              </div>
            </div>
            <div class="h-1 bg-proto-ipsec"></div>
          </div>

        </div>

        <!-- Toolbar -->
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div class="flex items-center gap-3">
            <!-- View Toggle -->
            <nav class="flex space-x-1" aria-label="View toggle">
              <AppTooltip text="Table View">
              <button
                @click="templateViewMode = 'table'"
                :class="[
                  templateViewMode === 'table'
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
                @click="templateViewMode = 'cards'"
                :class="[
                  templateViewMode === 'cards'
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
              <input
                type="text"
                v-model="templateSearch"
                placeholder="Search templates..."
                class="block w-full rounded-md border-0 py-1.5 pl-10 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-surface"
              />
              <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
                <MagnifyingGlassIcon class="h-5 w-5 text-text-secondary" />
              </div>
            </div>

            <!-- Protocol Filter -->
            <Menu as="div" class="relative">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
                {{ templateProtocolLabel }}
                <ChevronDownIcon class="-mr-1 h-5 w-5 text-text-secondary" />
              </MenuButton>
              <transition
                enter-active-class="transition ease-out duration-100"
                enter-from-class="transform opacity-0 scale-95"
                enter-to-class="transform opacity-100 scale-100"
                leave-active-class="transition ease-in duration-75"
                leave-from-class="transform opacity-100 scale-100"
                leave-to-class="transform opacity-0 scale-95"
              >
                <MenuItems class="absolute left-0 z-10 mt-2 w-40 origin-top-left rounded-md bg-surface shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="templateProtocolFilter = null"
                        :class="[active ? 'bg-surface-tertiary' : '', 'block w-full px-4 py-2 text-left text-sm text-text']"
                      >
                        All Protocols
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="templateProtocolFilter = 'wireguard'"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center gap-2 w-full px-4 py-2 text-left text-sm text-text']"
                      >
                        <svg class="h-4 w-4 flex-shrink-0 fill-proto-wireguard" viewBox="0 0 24 24"  style="shape-rendering: geometricPrecision;">
                          <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                        </svg>
                        WireGuard
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="templateProtocolFilter = 'openvpn'"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center gap-2 w-full px-4 py-2 text-left text-sm text-text']"
                      >
                        <svg class="h-4 w-4 flex-shrink-0 fill-proto-openvpn" viewBox="0 0 24 24"  style="shape-rendering: geometricPrecision;">
                          <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                        </svg>
                        OpenVPN
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="templateProtocolFilter = 'ipsec'"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center gap-2 w-full px-4 py-2 text-left text-sm text-text']"
                      >
                        <svg class="h-4 w-4 flex-shrink-0 fill-proto-ipsec" viewBox="0 0 80 50" >
                          <path fill-rule="evenodd" d="M79.54,8.91c-1.1-.81-2.12-.6-3.65-.16-.36,.08-.72,.16-1.08,.24-.74-.16-1.66-.69-2.25-1.08-1.27-.86-.51-1.24-.24-2.33,.15-.61,.06-1.38-.08-1.93-.04-.2-.08-.4-.12-.6-.29-.47-1.87-1.25-2.45-1.52-1.23-.58-2.54-1.06-4.09-1.36-3.82-.74-8.23,1.19-9.35,3.45-.35,.7-.64,1.76-.48,2.73,.74,4.55,3.54,4.87,5.78,7.66,2.15,2.68,4.61,5.4,5.86,8.95,2.3,6.53-2.01,12.33-5.82,15.05-1.98,1.41-4.36,2.8-7.26,3.25,.24,.82,.48,1.63,.72,2.45,.58,1.81,.38,3.89,.32,5.82,1.87-.12,3.72-.79,5.26-1.32,8.22-2.86,12.22-8.15,15.01-16.29,1.54-4.49,.79-10.31-1.12-13.84-.72-1.33-1.67-2.43-2.57-3.57-.71-.9-2.2-2.58-3.25-3.05-.07-.08-.13-.16-.2-.24,1.42,.05,2.84,.11,4.25,.16,1.89,.29,4.02-.19,5.38-.52,1.07-.26,1.56-.25,2.09-1-.04-.53-.32-.68-.64-.92Zm-19.98,15.13c-.98-4.36-4.77-6.5-7.83-8.83-.97-.74-1.68-2.07-2.33-3.13-.77-1.27-1.91-3.78-1.52-5.98,.19-1.08,.49-2.11,.68-3.05-4.1-.23-8.77-.95-12.6-.24-8.21,1.52-13.17,6.51-16.73,12.52-1.06,1.79-2.35,3.44-3.29,5.22-.91,1.72-1.41,3.71-2.13,5.5-1.95,4.87-3.9,9.65-8.19,12.4C4.03,39.46,2.35,40.84,0,40.85v9.11c5.58,.01,11.16,.03,16.73,.04-.03-.67-.05-1.34-.08-2.01,0-3.08,.5-5.5,1.52-7.62,2.44-5.06,4.85-7.49,9.51-10.31,.92-.56,1.96-.66,3.01-1.12,1.87-.83,5.35-1.18,7.91-.68,4.06,.79,7.2,2.33,9.79,4.57,.87,.75,1.57,1.72,2.45,2.45v.08c.01-.08,.03-.16,.04-.24,1.21,.55,3.34-.89,4.05-1.36,2.72-1.81,5.62-5.21,4.61-9.71Z"/>
                        </svg>
                        IPSec/IKEv2
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
          </div>

          <!-- Create Button -->
          <button
            @click="openTemplateCreationDialog"
            class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
          >
            <PlusIcon class="-ml-0.5 h-5 w-5" />
            Create Template
          </button>
        </div>

        <!-- Empty State -->
        <div v-if="filteredUnifiedTemplates.length === 0" class="card py-12 text-center rounded-xl">
          <DocumentDuplicateIcon class="mx-auto h-12 w-12 text-text-secondary" />
          <h3 class="mt-2 text-sm font-semibold text-text">No templates found</h3>
          <p class="mt-1 text-sm text-text-secondary">
            {{ templateSearch ? 'Try a different search term' : 'Get started by creating a new template' }}
          </p>
        </div>

        <!-- Table View -->
        <div v-else-if="templateViewMode === 'table'" class="card rounded-xl shadow-sm overflow-hidden">
          <div class="p-6 border-b border-border">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-lg font-semibold text-text">Templates</h3>
                <p class="mt-1 text-sm text-text-secondary">{{ filteredUnifiedTemplates.length }} template(s)</p>
              </div>
            </div>
          </div>
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-border">
              <thead class="bg-surface-secondary">
                <tr>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortTemplatesBy('protocol')" class="group inline-flex items-center">
                      Protocol
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="templateSortColumn === 'protocol' && templateSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="templateSortColumn === 'protocol' && templateSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortTemplatesBy('template_name')" class="group inline-flex items-center">
                      Template Name
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="templateSortColumn === 'template_name' && templateSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="templateSortColumn === 'template_name' && templateSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortTemplatesBy('interface_name')" class="group inline-flex items-center">
                      Interface
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="templateSortColumn === 'interface_name' && templateSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="templateSortColumn === 'interface_name' && templateSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="sortTemplatesBy('tunnel_type')" class="group inline-flex items-center">
                      Tunnel Type
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="templateSortColumn === 'tunnel_type' && templateSortOrder === 'desc'" class="h-4 w-4" />
                        <ChevronUpIcon v-else-if="templateSortColumn === 'tunnel_type' && templateSortOrder === 'asc'" class="h-4 w-4" />
                        <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    Networks
                  </th>
                  <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">
                    Actions
                  </th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr v-for="template in sortedTemplates" :key="`${template.protocol}-${template.id}`" class="hover:bg-surface-secondary">
                  <!-- Protocol -->
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex items-center gap-2">
                      <!-- WireGuard -->
                      <svg v-if="template.protocol === 'wireguard'" class="h-5 w-5 flex-shrink-0 fill-proto-wireguard" viewBox="0 0 24 24"  style="shape-rendering: geometricPrecision;">
                        <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                      </svg>
                      <!-- IPSec/IKEv2 (strongSwan) -->
                      <svg v-else-if="template.protocol === 'ipsec'" class="h-5 w-5 flex-shrink-0 fill-proto-ipsec" viewBox="0 0 80 50" >
                        <path fill-rule="evenodd" d="M79.54,8.91c-1.1-.81-2.12-.6-3.65-.16-.36,.08-.72,.16-1.08,.24-.74-.16-1.66-.69-2.25-1.08-1.27-.86-.51-1.24-.24-2.33,.15-.61,.06-1.38-.08-1.93-.04-.2-.08-.4-.12-.6-.29-.47-1.87-1.25-2.45-1.52-1.23-.58-2.54-1.06-4.09-1.36-3.82-.74-8.23,1.19-9.35,3.45-.35,.7-.64,1.76-.48,2.73,.74,4.55,3.54,4.87,5.78,7.66,2.15,2.68,4.61,5.4,5.86,8.95,2.3,6.53-2.01,12.33-5.82,15.05-1.98,1.41-4.36,2.8-7.26,3.25,.24,.82,.48,1.63,.72,2.45,.58,1.81,.38,3.89,.32,5.82,1.87-.12,3.72-.79,5.26-1.32,8.22-2.86,12.22-8.15,15.01-16.29,1.54-4.49,.79-10.31-1.12-13.84-.72-1.33-1.67-2.43-2.57-3.57-.71-.9-2.2-2.58-3.25-3.05-.07-.08-.13-.16-.2-.24,1.42,.05,2.84,.11,4.25,.16,1.89,.29,4.02-.19,5.38-.52,1.07-.26,1.56-.25,2.09-1-.04-.53-.32-.68-.64-.92Zm-19.98,15.13c-.98-4.36-4.77-6.5-7.83-8.83-.97-.74-1.68-2.07-2.33-3.13-.77-1.27-1.91-3.78-1.52-5.98,.19-1.08,.49-2.11,.68-3.05-4.1-.23-8.77-.95-12.6-.24-8.21,1.52-13.17,6.51-16.73,12.52-1.06,1.79-2.35,3.44-3.29,5.22-.91,1.72-1.41,3.71-2.13,5.5-1.95,4.87-3.9,9.65-8.19,12.4C4.03,39.46,2.35,40.84,0,40.85v9.11c5.58,.01,11.16,.03,16.73,.04-.03-.67-.05-1.34-.08-2.01,0-3.08,.5-5.5,1.52-7.62,2.44-5.06,4.85-7.49,9.51-10.31,.92-.56,1.96-.66,3.01-1.12,1.87-.83,5.35-1.18,7.91-.68,4.06,.79,7.2,2.33,9.79,4.57,.87,.75,1.57,1.72,2.45,2.45v.08c.01-.08,.03-.16,.04-.24,1.21,.55,3.34-.89,4.05-1.36,2.72-1.81,5.62-5.21,4.61-9.71Z"/>
                      </svg>
                      <!-- OpenVPN -->
                      <svg v-else class="h-5 w-5 flex-shrink-0 fill-proto-openvpn" viewBox="0 0 24 24"  style="shape-rendering: geometricPrecision;">
                        <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                      </svg>
                    </div>
                  </td>
                  <!-- Template Name -->
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex items-center">
                      <div>
                        <div class="text-sm font-medium text-text">{{ template.template_name }}</div>
                        <div v-if="template.description" class="text-xs text-text-secondary truncate max-w-xs">{{ template.description }}</div>
                      </div>
                    </div>
                  </td>
                  <!-- Interface -->
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-text">
                    {{ template.interface_name || 'N/A' }}
                  </td>
                  <!-- Tunnel Type -->
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span :class="[
                      template.tunnel_type === 'full'
                        ? 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-400'
                        : 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-400',
                      'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium'
                    ]">
                      {{ template.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}
                    </span>
                  </td>
                  <!-- Networks -->
                  <td class="px-6 py-4 text-sm text-text">
                    <div v-if="template.tunnel_type === 'split'" class="space-y-1">
                      <!-- WireGuard Networks -->
                      <template v-if="template.protocol === 'wireguard'">
                        <div v-if="template.server_networks?.length" class="text-xs">
                          <span class="font-medium">Server:</span> {{ template.server_networks.length }}
                        </div>
                        <div v-if="template.peer_networks?.length" class="text-xs">
                          <span class="font-medium">Peer:</span> {{ template.peer_networks.length }}
                        </div>
                      </template>
                      <!-- IPSec Traffic Selectors -->
                      <template v-else-if="template.protocol === 'ipsec'">
                        <div v-if="template.local_ts?.length" class="text-xs">
                          <span class="font-medium">Local:</span> {{ template.local_ts.length }}
                        </div>
                        <div v-if="template.remote_ts?.length" class="text-xs">
                          <span class="font-medium">Remote:</span> {{ template.remote_ts.length }}
                        </div>
                      </template>
                      <!-- OpenVPN Networks -->
                      <template v-else>
                        <div v-if="template.push_routes?.length" class="text-xs">
                          <span class="font-medium">Push:</span> {{ template.push_routes.length }}
                        </div>
                        <div v-if="template.iroute?.length" class="text-xs">
                          <span class="font-medium">iRoute:</span> {{ template.iroute.length }}
                        </div>
                      </template>
                    </div>
                    <span v-else class="text-xs text-text-secondary">All traffic (0.0.0.0/0)</span>
                  </td>
                  <!-- Actions -->
                  <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                    <div class="flex items-center justify-end gap-2">
                      <AppTooltip text="Edit template">
                      <button
                        @click="openEditTemplateModal(template)"
                        class="text-primary-600 dark:text-primary-400 hover:text-primary-900 dark:hover:text-primary-300"
                       
                      >
                        <PencilIcon class="h-5 w-5" />
                      </button>
                      </AppTooltip>
                      <AppTooltip text="Delete template">
                      <button
                        @click="confirmDeleteTemplate(template)"
                        class="text-primary-600 dark:text-primary-400 hover:text-error-900 dark:hover:text-error-300"
                       
                      >
                        <TrashIcon class="h-5 w-5" />
                      </button>
                      </AppTooltip>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Card View -->
        <div v-else class="pb-12">
          <ul role="list" class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
            <li
              v-for="template in filteredUnifiedTemplates"
              :key="`card-${template.protocol}-${template.id}`"
              class="col-span-1 flex flex-col divide-y divide-border/20 card text-center hover:shadow-md transition-all"
            >
              <div class="flex flex-1 flex-col p-6">
                <!-- Protocol Icon -->
                <div class="mx-auto flex-shrink-0">
                  <div :class="[
                    template.protocol === 'wireguard' ? 'bg-proto-wireguard/10' :
                    template.protocol === 'ipsec' ? 'bg-proto-ipsec/10' : 'bg-proto-openvpn/10',
                    'w-16 h-16 rounded-full flex items-center justify-center'
                  ]">
                    <!-- WireGuard -->
                    <svg v-if="template.protocol === 'wireguard'" class="h-8 w-8 fill-proto-wireguard" viewBox="0 0 24 24"  style="shape-rendering: geometricPrecision;">
                      <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z M14.703 2.153a.118.118 0 0 0-.016.19.179.179 0 0 0 .246.065c.075-.038.148-.078.238-.125-.072-.062-.13-.114-.19-.163-.106-.087-.193-.032-.278.033z"/>
                    </svg>
                    <!-- IPSec/IKEv2 -->
                    <svg v-else-if="template.protocol === 'ipsec'" class="h-8 w-8 fill-proto-ipsec" viewBox="0 0 80 50" >
                      <path fill-rule="evenodd" d="M79.54,8.91c-1.1-.81-2.12-.6-3.65-.16-.36,.08-.72,.16-1.08,.24-.74-.16-1.66-.69-2.25-1.08-1.27-.86-.51-1.24-.24-2.33,.15-.61,.06-1.38-.08-1.93-.04-.2-.08-.4-.12-.6-.29-.47-1.87-1.25-2.45-1.52-1.23-.58-2.54-1.06-4.09-1.36-3.82-.74-8.23,1.19-9.35,3.45-.35,.7-.64,1.76-.48,2.73,.74,4.55,3.54,4.87,5.78,7.66,2.15,2.68,4.61,5.4,5.86,8.95,2.3,6.53-2.01,12.33-5.82,15.05-1.98,1.41-4.36,2.8-7.26,3.25,.24,.82,.48,1.63,.72,2.45,.58,1.81,.38,3.89,.32,5.82,1.87-.12,3.72-.79,5.26-1.32,8.22-2.86,12.22-8.15,15.01-16.29,1.54-4.49,.79-10.31-1.12-13.84-.72-1.33-1.67-2.43-2.57-3.57-.71-.9-2.2-2.58-3.25-3.05-.07-.08-.13-.16-.2-.24,1.42,.05,2.84,.11,4.25,.16,1.89,.29,4.02-.19,5.38-.52,1.07-.26,1.56-.25,2.09-1-.04-.53-.32-.68-.64-.92Zm-19.98,15.13c-.98-4.36-4.77-6.5-7.83-8.83-.97-.74-1.68-2.07-2.33-3.13-.77-1.27-1.91-3.78-1.52-5.98,.19-1.08,.49-2.11,.68-3.05-4.1-.23-8.77-.95-12.6-.24-8.21,1.52-13.17,6.51-16.73,12.52-1.06,1.79-2.35,3.44-3.29,5.22-.91,1.72-1.41,3.71-2.13,5.5-1.95,4.87-3.9,9.65-8.19,12.4C4.03,39.46,2.35,40.84,0,40.85v9.11c5.58,.01,11.16,.03,16.73,.04-.03-.67-.05-1.34-.08-2.01,0-3.08,.5-5.5,1.52-7.62,2.44-5.06,4.85-7.49,9.51-10.31,.92-.56,1.96-.66,3.01-1.12,1.87-.83,5.35-1.18,7.91-.68,4.06,.79,7.2,2.33,9.79,4.57,.87,.75,1.57,1.72,2.45,2.45v.08c.01-.08,.03-.16,.04-.24,1.21,.55,3.34-.89,4.05-1.36,2.72-1.81,5.62-5.21,4.61-9.71Z"/>
                    </svg>
                    <!-- OpenVPN -->
                    <svg v-else class="h-8 w-8 fill-proto-openvpn" viewBox="0 0 24 24"  style="shape-rendering: geometricPrecision;">
                      <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                    </svg>
                  </div>
                </div>

                <!-- Template Name -->
                <h3 class="mt-4 text-sm font-semibold text-text">{{ template.template_name }}</h3>

                <dl class="mt-1 flex grow flex-col justify-between">
                  <!-- Protocol -->
                  <dd class="text-xs text-text-secondary">
                    {{ template.protocol === 'wireguard' ? 'WireGuard' : template.protocol === 'ipsec' ? 'IPSec/IKEv2' : 'OpenVPN' }}
                  </dd>

                  <!-- Interface -->
                  <dd class="mt-2 text-xs text-text-secondary flex items-center justify-center gap-1">
                    <GlobeAltIcon class="h-3 w-3" />
                    <span>{{ template.interface_name || 'No interface' }}</span>
                  </dd>

                  <!-- Tunnel Type & Client Type Badges -->
                  <dd class="mt-3 flex justify-center items-center gap-2 flex-wrap">
                    <span :class="[
                      template.tunnel_type === 'full'
                        ? 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-400'
                        : 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-400',
                      'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium'
                    ]">
                      {{ template.tunnel_type === 'full' ? 'Full' : 'Split' }}
                    </span>
                    <span :class="[getTemplateTypeBadgeClass(template), 'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset']">
                      {{ formatTemplateType(template) }}
                    </span>
                  </dd>

                  <!-- Networks Count (for Split Tunnel) -->
                  <dd v-if="template.tunnel_type === 'split'" class="mt-3 text-xs text-text-tertiary">
                    <template v-if="template.protocol === 'wireguard'">
                      {{ (template.server_networks?.length || 0) + (template.peer_networks?.length || 0) }} networks
                    </template>
                    <template v-else-if="template.protocol === 'ipsec'">
                      {{ (template.local_ts?.length || 0) + (template.remote_ts?.length || 0) }} selectors
                    </template>
                    <template v-else>
                      {{ (template.push_routes?.length || 0) + (template.iroute?.length || 0) }} routes
                    </template>
                  </dd>
                </dl>
              </div>

              <!-- Card Actions -->
              <div>
                <div class="-mt-px flex divide-x divide-border/20">
                  <!-- Edit -->
                  <div class="flex w-0 flex-1">
                    <AppTooltip text="Edit Template">
                    <button
                      type="button"
                      @click="openEditTemplateModal(template)"
                      class="relative inline-flex w-0 flex-1 items-center justify-center rounded-bl-lg border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20 transition-colors"
                     
                    >
                      <PencilIcon class="h-5 w-5" />
                    </button>
                    </AppTooltip>
                  </div>

                  <!-- Delete -->
                  <div class="-ml-px flex w-0 flex-1">
                    <AppTooltip text="Delete Template">
                    <button
                      type="button"
                      @click="confirmDeleteTemplate(template)"
                      class="relative inline-flex w-0 flex-1 items-center justify-center rounded-br-lg border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors"
                     
                    >
                      <TrashIcon class="h-5 w-5" />
                    </button>
                    </AppTooltip>
                  </div>
                </div>
              </div>
            </li>
          </ul>
        </div>
      </div>
      <!-- End Templates Tab Content -->

      <!-- Site-to-Site Tab Content -->
      <div v-show="activeTab === 'site-to-site'">
        <SiteToSiteTab ref="s2sTabRef" @count-updated="s2sLinkCount = $event" />
      </div>
    </div>

    <!-- Geolocation Tooltip with Map -->
    <GeolocationTooltip
      :geo-data="tooltipGeoData"
      :target-element="tooltipTargetElement"
      :is-visible="tooltipVisible"
    />

    <!-- Peer Routing Config Modal -->
    <PeerRoutingConfig
      v-if="routingConfigPeer"
      :peer="routingConfigPeer"
      :is-open="showRoutingConfig"
      :provider-interface-id="overlayProviderInterfaceId"
      :server-interface-id="routingConfigPeer?.interface_id"
      @close="closeRoutingConfig"
      @saved="handleRoutingSaved"
    />

    <!-- WireGuard Template Modal -->
    <PeerTemplateModal
      v-if="showWireguardTemplateModal"
      :is-open="showWireguardTemplateModal"
      :template="selectedTemplate"
      @close="closeTemplateModal"
      @saved="handleTemplateSaved"
    />

    <!-- OpenVPN Template Modal (Extended) -->
    <ClientTemplateModal
      v-if="showOpenvpnTemplateModal"
      :is-open="showOpenvpnTemplateModal"
      :template="selectedTemplate"
      :interfaces="openvpnInterfaces"
      @close="closeTemplateModal"
      @saved="handleTemplateSaved"
    />

    <!-- Template Creation Modal (Protocol + Mode Selection) -->
    <TemplateCreationModal
      :is-open="showTemplateCreationModal"
      @close="showTemplateCreationModal = false"
      @create="handleTemplateCreate"
    />

    <!-- Simple WireGuard Template Modal -->
    <AddSimpleTemplateModal
      v-if="showSimpleWireguardTemplateModal"
      :open="showSimpleWireguardTemplateModal"
      @close="showSimpleWireguardTemplateModal = false"
      @created="handleSimpleTemplateSaved"
    />

    <!-- Simple OpenVPN Template Modal -->
    <AddSimpleClientTemplateModal
      v-if="showSimpleOpenvpnTemplateModal"
      :open="showSimpleOpenvpnTemplateModal"
      @close="showSimpleOpenvpnTemplateModal = false"
      @created="handleSimpleTemplateSaved"
    />

    <!-- Simple IPSec Template Modal -->
    <AddSimpleIPSecTemplateModal
      v-if="showSimpleIpsecTemplateModal"
      :open="showSimpleIpsecTemplateModal"
      @close="showSimpleIpsecTemplateModal = false"
      @saved="handleSimpleTemplateSaved"
    />

    <!-- Extended IPSec Template Modal -->
    <IPSecTemplateModal
      v-if="showIpsecTemplateModal"
      :open="showIpsecTemplateModal"
      :template="selectedTemplate?.protocol === 'ipsec' ? selectedTemplate : null"
      @close="showIpsecTemplateModal = false; selectedTemplate = null"
      @saved="handleTemplateSaved"
    />

    <!-- Protocol Selector Modal -->
    <ProtocolSelectorModal
      :open="showProtocolSelector"
      :title="protocolSelectorTitle"
      :subtitle="protocolSelectorSubtitle"
      @close="showProtocolSelector = false"
      @select="handleProtocolSelected"
    />

    <!-- Add Simple WireGuard Peer Modal -->
    <AddSimplePeerModal
      v-if="showAddSimplePeerModal"
      :open="showAddSimplePeerModal"
      :interfaces="wireguardInterfaces"
      :users="users"
      :default-interface-id="defaultInterfaceId"
      @close="showAddSimplePeerModal = false"
      @created="handleConnectionCreated"
    />

    <!-- Add Simple OpenVPN Client Modal -->
    <AddSimpleClientModal
      v-if="showAddSimpleClientModal"
      :open="showAddSimpleClientModal"
      @close="showAddSimpleClientModal = false"
      @created="handleConnectionCreated"
    />

    <!-- Add Simple IPSec Connection Modal -->
    <AddSimpleIPSecConnectionModal
      v-if="showAddSimpleIPSecConnectionModal"
      :open="showAddSimpleIPSecConnectionModal"
      @close="showAddSimpleIPSecConnectionModal = false"
      @created="handleConnectionCreated"
    />

    <!-- Add Extended WireGuard Peer Modal (Manual or Template-First) -->
    <AddExtendedPeerModal
      v-if="showAddExtendedPeerModal"
      :open="showAddExtendedPeerModal"
      :interfaces="wireguardInterfaces"
      :users="users"
      :template-first-mode="templateFirstMode"
      :default-interface-id="defaultInterfaceId"
      @close="showAddExtendedPeerModal = false; templateFirstMode = false"
      @created="handleConnectionCreated"
    />

    <!-- Add Extended OpenVPN Client Modal (Manual or Template-First) -->
    <AddExtendedClientModal
      v-if="showAddExtendedClientModal"
      :open="showAddExtendedClientModal"
      :users="users"
      :template-first-mode="templateFirstMode"
      @close="showAddExtendedClientModal = false; templateFirstMode = false"
      @created="handleConnectionCreated"
    />

    <!-- Add Extended IPSec Connection Modal (Manual or Template-First) -->
    <AddExtendedIPSecConnectionModal
      v-if="showAddExtendedIPSecConnectionModal"
      :open="showAddExtendedIPSecConnectionModal"
      :users="users"
      :template-first-mode="templateFirstMode"
      @close="showAddExtendedIPSecConnectionModal = false; templateFirstMode = false"
      @created="handleConnectionCreated"
    />

    <!-- WireGuard Client Config Download Modal -->
    <ClientConfigDownloadModal
      v-if="showConfigDownloadModal && selectedPeerForConfig"
      :is-open="showConfigDownloadModal"
      :peer="selectedPeerForConfig"
      @close="closeConfigDownloadModal"
    />

    <!-- Connect Client Setup Modal (privycs-connect) -->
    <ConnectClientSetupModal
      v-if="showConnectClientModal && selectedConnectClient"
      :is-open="showConnectClientModal"
      :peer="selectedConnectClient"
      @close="showConnectClientModal = false; selectedConnectClient = null"
    />

    <!-- OpenVPN Config View Modal -->
    <TransitionRoot as="template" :show="showOpenVPNConfigModal">
      <Dialog class="relative z-50" @close="closeOpenVPNConfigModal">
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

        <div class="fixed inset-0 z-50 overflow-y-auto">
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
              <DialogPanel class="modal relative transform overflow-hidden px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-4xl sm:p-6">
                <!-- Header -->
                <div class="flex items-start justify-between mb-4">
                  <div class="flex items-center space-x-3">
                    <div class="flex-shrink-0">
                      <div class="w-10 h-10 rounded-lg bg-proto-openvpn flex items-center justify-center">
                        <svg class="h-6 w-6 text-white" viewBox="0 0 24 24" fill="currentColor">
                          <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                        </svg>
                      </div>
                    </div>
                    <div>
                      <DialogTitle class="text-lg font-semibold text-text">
                        OpenVPN Configuration
                      </DialogTitle>
                      <p class="text-sm text-text-secondary mt-0.5">
                        {{ openVPNConfigClientName }} - {{ openVPNConfigFilename }}
                      </p>
                    </div>
                  </div>
                  <div class="flex items-center space-x-2">
                    <!-- Copy Button -->
                    <button
                      @click="copyOpenVPNConfig"
                      :disabled="openVPNConfigLoading"
                      class="inline-flex items-center px-3 py-1.5 text-sm font-medium rounded-md border border-border text-text-secondary hover:text-text hover:bg-surface-secondary transition-colors disabled:opacity-50"
                    >
                      <ClipboardDocumentCheckIcon v-if="openVPNConfigCopied" class="h-4 w-4 mr-1.5 text-success-500" />
                      <ClipboardIcon v-else class="h-4 w-4 mr-1.5" />
                      {{ openVPNConfigCopied ? 'Copied!' : 'Copy' }}
                    </button>
                    <!-- Download Button -->
                    <button
                      @click="downloadOpenVPNConfigFromModal"
                      :disabled="openVPNConfigLoading"
                      class="inline-flex items-center px-3 py-1.5 text-sm font-medium rounded-md bg-primary-600 text-white hover:bg-primary-700 transition-colors disabled:opacity-50"
                    >
                      <ArrowDownTrayIcon class="h-4 w-4 mr-1.5" />
                      Download
                    </button>
                    <!-- Close Button -->
                    <button
                      @click="closeOpenVPNConfigModal"
                      class="rounded-md text-text-tertiary hover:text-text-secondary focus:outline-none"
                    >
                      <XMarkIcon class="h-6 w-6" />
                    </button>
                  </div>
                </div>

                <!-- Config Content -->
                <div class="bg-surface-secondary border border-border rounded-lg overflow-hidden">
                  <div v-if="openVPNConfigLoading" class="flex items-center justify-center py-12">
                    <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
                    <span class="ml-3 text-text-secondary">Loading configuration...</span>
                  </div>
                  <pre v-else class="p-4 text-xs font-mono text-text overflow-x-auto max-h-96 whitespace-pre-wrap">{{ openVPNConfigContent }}</pre>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- IPSec Profile Download Modal -->
    <TransitionRoot as="template" :show="showIPSecProfileModal">
      <Dialog class="relative z-50" @close="closeIPSecProfileModal">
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

        <div class="fixed inset-0 z-50 overflow-y-auto">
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
              <DialogPanel class="modal relative transform overflow-hidden px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <!-- Header -->
                <div class="flex items-start justify-between mb-5">
                  <div class="flex items-center space-x-3">
                    <div class="flex-shrink-0">
                      <div class="w-10 h-10 rounded-lg bg-info-600 flex items-center justify-center">
                        <ArrowDownTrayIcon class="h-6 w-6 text-white" />
                      </div>
                    </div>
                    <div>
                      <DialogTitle class="text-lg font-semibold text-text">
                        Download VPN Profile
                      </DialogTitle>
                      <p class="text-sm text-text-secondary mt-0.5">
                        {{ ipsecProfileConnection?.connection_name }}
                      </p>
                    </div>
                  </div>
                  <button
                    @click="closeIPSecProfileModal"
                    class="rounded-md text-text-tertiary hover:text-text-secondary focus:outline-none"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>

                <!-- Platform Download Buttons -->
                <div class="space-y-3">
                  <!-- iOS / macOS -->
                  <button
                    @click="downloadIPSecProfile('ios')"
                    :disabled="ipsecProfileDownloading"
                    class="w-full flex items-center justify-between p-4 rounded-lg border border-border hover:bg-surface-secondary transition-colors disabled:opacity-50"
                  >
                    <div class="flex items-center space-x-3">
                      <div class="w-10 h-10 rounded-lg bg-surface-tertiary dark:bg-surface-tertiary flex items-center justify-center">
                        <svg class="w-6 h-6 text-text dark:text-text-tertiary" viewBox="0 0 24 24" fill="currentColor"><path d="M18.71 19.5c-.83 1.24-1.71 2.45-3.05 2.47-1.34.03-1.77-.79-3.29-.79-1.53 0-2 .77-3.27.82-1.31.05-2.3-1.32-3.14-2.53C4.25 17 2.94 12.45 4.7 9.39c.87-1.52 2.43-2.48 4.12-2.51 1.28-.02 2.5.87 3.29.87.78 0 2.26-1.07 3.8-.91.65.03 2.47.26 3.64 1.98-.09.06-2.17 1.28-2.15 3.81.03 3.02 2.65 4.03 2.68 4.04-.03.07-.42 1.44-1.38 2.83M13 3.5c.73-.83 1.94-1.46 2.94-1.5.13 1.17-.34 2.35-1.04 3.19-.69.85-1.83 1.51-2.95 1.42-.15-1.15.41-2.35 1.05-3.11z"/></svg>
                      </div>
                      <div class="text-left">
                        <p class="text-sm font-medium text-text">iPhone / iPad / macOS</p>
                        <p class="text-xs text-text-secondary">.mobileconfig profile</p>
                      </div>
                    </div>
                    <div v-if="ipsecProfileDownloading === 'ios'" class="animate-spin rounded-full h-5 w-5 border-b-2 border-primary-600"></div>
                    <ArrowDownTrayIcon v-else class="h-5 w-5 text-text-tertiary" />
                  </button>

                  <!-- Android -->
                  <button
                    @click="downloadIPSecProfile('android')"
                    :disabled="ipsecProfileDownloading"
                    class="w-full flex items-center justify-between p-4 rounded-lg border border-border hover:bg-surface-secondary transition-colors disabled:opacity-50"
                  >
                    <div class="flex items-center space-x-3">
                      <div class="w-10 h-10 rounded-lg bg-success-100 dark:bg-success-900/30 flex items-center justify-center">
                        <svg class="w-6 h-6 text-success-600 dark:text-success-400" viewBox="0 0 24 24" fill="currentColor"><path d="M17.523 15.341a.947.947 0 0 0 0-1.887.947.947 0 0 0 0 1.887zm-11.046 0a.947.947 0 0 0 0-1.887.947.947 0 0 0 0 1.887zm11.405-6.02l1.997-3.46a.416.416 0 0 0-.152-.567.416.416 0 0 0-.568.152l-2.024 3.505A12.24 12.24 0 0 0 12 7.739c-1.836 0-3.573.415-5.135 1.152L4.84 5.446a.416.416 0 0 0-.567-.152.416.416 0 0 0-.152.567l1.997 3.46C2.688 11.186.343 14.688 0 18.84h24c-.344-4.152-2.689-7.654-6.118-9.519z"/></svg>
                      </div>
                      <div class="text-left">
                        <p class="text-sm font-medium text-text">Android</p>
                        <p class="text-xs text-text-secondary">.sswan strongSwan profile</p>
                      </div>
                    </div>
                    <div v-if="ipsecProfileDownloading === 'android'" class="animate-spin rounded-full h-5 w-5 border-b-2 border-primary-600"></div>
                    <ArrowDownTrayIcon v-else class="h-5 w-5 text-text-tertiary" />
                  </button>

                  <!-- Windows -->
                  <button
                    @click="downloadIPSecProfile('windows')"
                    :disabled="ipsecProfileDownloading"
                    class="w-full flex items-center justify-between p-4 rounded-lg border border-border hover:bg-surface-secondary transition-colors disabled:opacity-50"
                  >
                    <div class="flex items-center space-x-3">
                      <div class="w-10 h-10 rounded-lg bg-info-100 dark:bg-info-900/30 flex items-center justify-center">
                        <svg class="w-6 h-6 text-info-600 dark:text-info-400" viewBox="0 0 24 24" fill="currentColor"><path d="M0 3.449L9.75 2.1v9.451H0m10.949-9.602L24 0v11.4H10.949M0 12.6h9.75v9.451L0 20.699M10.949 12.6H24V24l-12.9-1.801"/></svg>
                      </div>
                      <div class="text-left">
                        <p class="text-sm font-medium text-text">Windows</p>
                        <p class="text-xs text-text-secondary">.cmd auto-setup (double-click to install)</p>
                      </div>
                    </div>
                    <div v-if="ipsecProfileDownloading === 'windows'" class="animate-spin rounded-full h-5 w-5 border-b-2 border-primary-600"></div>
                    <ArrowDownTrayIcon v-else class="h-5 w-5 text-text-tertiary" />
                  </button>

                  <!-- Linux -->
                  <button
                    @click="downloadIPSecProfile('linux')"
                    :disabled="ipsecProfileDownloading"
                    class="w-full flex items-center justify-between p-4 rounded-lg border border-border hover:bg-surface-secondary transition-colors disabled:opacity-50"
                  >
                    <div class="flex items-center space-x-3">
                      <div class="w-10 h-10 rounded-lg bg-warning-100 dark:bg-warning-900/30 flex items-center justify-center">
                        <svg class="w-6 h-6 text-warning-700 dark:text-warning-400" viewBox="0 0 24 24" fill="currentColor"><path d="M12.504 0c-.155 0-.315.008-.48.021-4.226.333-3.105 4.807-3.17 6.298-.076 1.092-.3 1.953-1.05 3.02-.885 1.051-2.127 2.75-2.716 4.521-.278.832-.41 1.684-.287 2.489a.424.424 0 0 0-.11.135c-.26.268-.45.6-.663.839-.199.199-.485.267-.797.4-.313.136-.658.269-.864.68-.09.189-.136.394-.132.602 0 .199.027.4.055.536.058.399.116.728.04.97-.249.68-.28 1.145-.106 1.484.174.334.535.47.94.601.81.2 1.91.135 2.774.6.926.466 1.866.67 2.616.47.526-.116.97-.464 1.208-.946.587-.003 1.23-.269 2.26-.334.699-.058 1.574.267 2.577.2.025.134.063.198.114.333l.003.003c.391.778 1.113 1.368 1.884 1.43.868.074 1.741-.07 2.51-.603.24-.16.45-.378.663-.544.213-.163.45-.343.762-.534.311-.2.677-.396.9-.665.24-.287.367-.648.268-1.07-.06-.258-.202-.529-.396-.734.098-.663.166-1.347-.003-1.964-.092-.33-.263-.6-.466-.798a.654.654 0 0 0-.074-.077c.396-.59.573-1.164.588-1.734.024-.6-.189-1.2-.57-1.8-.396-.6-.93-1.2-1.528-1.8-.546-.546-.97-1.146-1.238-1.8-.27-.66-.37-1.37-.37-2.1 0-2.25.37-5.1-2.26-6.45A4.322 4.322 0 0 0 12.504 0zm-.253 1.066a3.24 3.24 0 0 1 1.447.396c2.062 1.062 1.758 3.564 1.758 5.738 0 .837.116 1.655.451 2.437.33.78.831 1.455 1.433 2.055.578.578 1.082 1.137 1.437 1.69.359.555.53 1.062.51 1.524-.012.33-.1.66-.34.98-.002-.336-.128-.676-.372-.953-.382-.437-.93-.67-1.532-.839-.598-.165-1.247-.25-1.832-.53a3.99 3.99 0 0 1-1.07-.768c-.12.06-.236.134-.36.194-.497.236-.97.335-1.45.422-.48.088-.96.16-1.431.315a4.84 4.84 0 0 0-1.266.672c-.267-.11-.518-.244-.754-.4-.473-.314-.86-.715-1.162-1.183.223-.066.476-.114.71-.243.463-.252.726-.685.83-1.255.104-.574.037-1.277-.17-2.097-.429-1.702-1.587-3.316-2.426-4.308-.674-.797-.893-1.602-.867-2.543.027-.94.328-2 .837-2.893a5.93 5.93 0 0 1 1.72-1.947A3.67 3.67 0 0 1 12.25 1.066z"/></svg>
                      </div>
                      <div class="text-left">
                        <p class="text-sm font-medium text-text">Linux</p>
                        <p class="text-xs text-text-secondary">.sh auto-setup script (strongSwan/swanctl)</p>
                      </div>
                    </div>
                    <div v-if="ipsecProfileDownloading === 'linux'" class="animate-spin rounded-full h-5 w-5 border-b-2 border-primary-600"></div>
                    <ArrowDownTrayIcon v-else class="h-5 w-5 text-text-tertiary" />
                  </button>

                  <!-- PKCS#12 Certificate Bundle -->
                  <button
                    @click="downloadIPSecProfile('pkcs12')"
                    :disabled="ipsecProfileDownloading"
                    class="w-full flex items-center justify-between p-4 rounded-lg border border-border hover:bg-surface-secondary transition-colors disabled:opacity-50"
                  >
                    <div class="flex items-center space-x-3">
                      <div class="w-10 h-10 rounded-lg bg-proto-ipsec-100-900/30 flex items-center justify-center">
                        <svg class="w-6 h-6 text-proto-ipsec-600-400" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="11" width="18" height="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>
                      </div>
                      <div class="text-left">
                        <p class="text-sm font-medium text-text">PKCS#12 Certificate</p>
                        <p class="text-xs text-text-secondary">.p12 bundle (manual setup)</p>
                      </div>
                    </div>
                    <div v-if="ipsecProfileDownloading === 'pkcs12'" class="animate-spin rounded-full h-5 w-5 border-b-2 border-primary-600"></div>
                    <ArrowDownTrayIcon v-else class="h-5 w-5 text-text-tertiary" />
                  </button>
                </div>

                <!-- Footer -->
                <div class="mt-5 flex justify-end">
                  <button
                    @click="closeIPSecProfileModal"
                    class="px-4 py-2 text-sm font-medium text-text-secondary hover:text-text border border-border rounded-md hover:bg-surface-secondary transition-colors"
                  >
                    Close
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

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
          <div class="fixed inset-0 bg-overlay transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-50 overflow-y-auto">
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
                    <TrashIcon class="h-6 w-6 text-error-600 dark:text-error-400" />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left">
                    <DialogTitle class="text-base font-semibold leading-6 text-text">
                      Delete {{ connectionToDelete?.protocol === 'wireguard' ? 'Peer' : 'Client' }}
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-text-secondary">
                        Are you sure you want to delete <span class="font-medium text-text">{{ connectionToDelete?.connection_name }}</span>?
                        This action cannot be undone.
                      </p>
                      <p v-if="connectionToDelete?.protocol === 'wireguard'" class="mt-2 text-xs text-text-tertiary">
                        The WireGuard interface will be restarted to apply changes.
                      </p>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse gap-3">
                  <button
                    type="button"
                    :disabled="deleteLoading"
                    @click="executeDelete"
                    class="inline-flex w-full justify-center rounded-md bg-error-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-error-500 disabled:opacity-50 sm:w-auto"
                  >
                    <span v-if="deleteLoading" class="flex items-center">
                      <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      Deleting...
                    </span>
                    <span v-else>Delete</span>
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

    <!-- WireGuard Peer Edit Modal -->
    <WireGuardPeerEditModal
      :open="showWireGuardEditModal"
      :peer="editingConnection"
      :interface-role="editingInterfaceRole"
      @close="closeEditModal"
      @updated="handleEditSuccess"
    />

    <!-- OpenVPN Client Edit Modal -->
    <OpenVPNClientEditModal
      :open="showOpenVPNEditModal"
      :client="editingConnection"
      :interface-role="editingInterfaceRole"
      @close="closeEditModal"
      @updated="handleEditSuccess"
    />

    <!-- IPSec Client Edit Modal -->
    <IPSecClientEditModal
      :open="showIPSecEditModal"
      :client="editingConnection"
      :interface-role="editingInterfaceRole"
      @close="closeEditModal"
      @updated="handleEditSuccess"
    />

    <!-- Peer Clone/Move Dialog -->
    <PeerCloneMoveDialog
      :is-open="cloneMoveDialogOpen"
      :peer-ids="cloneMovePeerIds"
      :selected-peers="cloneMoveSelectedPeers"
      :source-interface-id="cloneMoveSourceInterfaceId"
      :protocol="cloneMoveProtocol"
      @close="cloneMoveDialogOpen = false"
      @completed="onCloneMoveCompleted"
    />

      </div>

</template>

<script setup>
import { ref, reactive, computed, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import { useToast } from '@/composables/useToast'
import { useGeolocation } from '@/composables/useGeolocation'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import GeolocationTooltip from '@/components/ui/GeolocationTooltip.vue'
import AmneziaWGIcon from '@/components/ui/AmneziaWGIcon.vue'
import GapAnalyzer from '@/components/vpn/unified/GapAnalyzer.vue'
import MigrationJobs from '@/components/vpn/unified/MigrationJobs.vue'
import PeersGeoGraph from '@/components/peers/PeersGeoGraph.vue'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import PeerTemplateModal from '@/components/peers/PeerTemplateModal.vue'
import ClientTemplateModal from '@/components/openvpn/ClientTemplateModal.vue'
import PeerRoutingConfig from '@/components/overlay/PeerRoutingConfig.vue'
import TemplateCreationModal from '@/components/templates/TemplateCreationModal.vue'
import AddSimpleTemplateModal from '@/components/peers/AddSimpleTemplateModal.vue'
import AddSimpleClientTemplateModal from '@/components/openvpn/AddSimpleClientTemplateModal.vue'
import ProtocolSelectorModal from '@/components/unified/ProtocolSelectorModal.vue'
import AddSimplePeerModal from '@/components/peers/AddSimplePeerModal.vue'
import AddSimpleClientModal from '@/components/openvpn/AddSimpleClientModal.vue'
import AddSimpleIPSecConnectionModal from '@/components/ipsec/AddSimpleIPSecConnectionModal.vue'
import AddSimpleIPSecTemplateModal from '@/components/ipsec/AddSimpleIPSecTemplateModal.vue'
import IPSecTemplateModal from '@/components/ipsec/IPSecTemplateModal.vue'
import AddExtendedPeerModal from '@/components/peers/AddExtendedPeerModal.vue'
import AddExtendedClientModal from '@/components/openvpn/AddExtendedClientModal.vue'
import AddExtendedIPSecConnectionModal from '@/components/ipsec/AddExtendedIPSecConnectionModal.vue'
import ClientConfigDownloadModal from '@/components/peers/ClientConfigDownloadModal.vue'
import ConnectClientSetupModal from '@/components/peers/ConnectClientSetupModal.vue'
import ConnectClientsTab from '@/components/peers/ConnectClientsTab.vue'
import SiteToSiteTab from '@/components/connectivity/SiteToSiteTab.vue'
import WireGuardPeerEditModal from '@/components/peers/WireGuardPeerEditModal.vue'
import OpenVPNClientEditModal from '@/components/vpn/openvpn/OpenVPNClientEditModal.vue'
import IPSecClientEditModal from '@/components/vpn/ipsec/IPSecClientEditModal.vue'
import { TransitionRoot, TransitionChild, Dialog, DialogPanel, DialogTitle } from '@headlessui/vue'
import { ClipboardIcon, ClipboardDocumentCheckIcon, ArrowPathIcon as RefreshIcon } from '@heroicons/vue/24/outline'
import { deletePeer as deleteWireguardPeer } from '@/services/overlayApi'
import { deleteOpenVPNClient, downloadOpenVPNClientConfig, regenerateOpenVPNClientCert, getOpenVPNClient } from '@/services/openvpnApi'
import { useDialog } from '@/composables/useDialog'
import { getInterfaces } from '@/services/interfacesApi'
import { apiRequest } from '@/config/api'
import {
  UsersIcon,
  ArrowPathIcon,
  MagnifyingGlassIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ArrowDownTrayIcon,
  PencilIcon,
  TrashIcon,
  XMarkIcon,
  TableCellsIcon,
  Squares2X2Icon,
  GlobeAltIcon,
  CheckCircleIcon,
  XCircleIcon,
  DocumentDuplicateIcon,
  PlusIcon,
  BoltIcon,
  Cog6ToothIcon,
  ExclamationTriangleIcon,
  ArrowsRightLeftIcon
} from '@heroicons/vue/24/outline'
import PeerCloneMoveDialog from '@/components/peers/PeerCloneMoveDialog.vue'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import unifiedVpnApi from '@/services/unifiedVpnApi'
import { listPeerTemplates, deletePeerTemplate } from '@/services/peerTemplatesApi'
import { listClientTemplates, deleteClientTemplate } from '@/services/openvpnClientTemplatesApi'
import { listIPSecTemplates, deleteIPSecTemplate } from '@/services/ipsecTemplatesApi'
import { downloadIPSecIOSProfile, downloadIPSecAndroidProfile, downloadIPSecWindowsProfile, downloadIPSecLinuxProfile, downloadIPSecPKCS12 } from '@/services/ipsecApi'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const router = useRouter()
const { showToast } = useToast()
const { showConfirm } = useDialog()
const { geolocationAvailable, checkGeolocationStatus, batchLookupIPs } = useGeolocation()

// Geo data cache for endpoint lookups
const geoDataCache = ref(new Map())

// Tooltip state for geolocation hover
const tooltipVisible = ref(false)
const tooltipGeoData = ref(null)
const tooltipTargetElement = ref(null)

// Active tab (URL-synced via child route path)
const route = useRoute()
const connPathToTab = { 'overview': 'connections', 'connect': 'connect', 'templates': 'templates', 'site-to-site': 'site-to-site', 'gap-analyzer': 'gap-analyzer', 'migration-jobs': 'migration-jobs' }
const connTabToPath = { 'connections': 'overview', 'connect': 'connect', 'templates': 'templates', 'site-to-site': 'site-to-site', 'gap-analyzer': 'gap-analyzer', 'migration-jobs': 'migration-jobs' }
const getTabFromPath = () => {
  const segment = route.path.split('/').filter(Boolean).pop() || ''
  return connPathToTab[segment] || 'connections'
}
const activeTab = ref(getTabFromPath())
watch(activeTab, (newTab) => {
  const pathSegment = connTabToPath[newTab] || newTab
  const targetPath = `/vpn/unified/connections/${pathSegment}`
  if (route.path !== targetPath) router.replace(targetPath)
})
watch(() => route.path, () => {
  const tab = getTabFromPath()
  if (tab !== activeTab.value) activeTab.value = tab
})

// Peer clone/move dialog
const cloneMoveDialogOpen = ref(false)
const cloneMovePeerIds = ref([])
const cloneMoveSelectedPeers = ref([])
const cloneMoveSourceInterfaceId = ref(0)
const cloneMoveProtocol = ref('wireguard')

const openCloneMoveDialog = (conn) => {
  cloneMovePeerIds.value = [conn.id]
  cloneMoveSelectedPeers.value = [{
    id: conn.id,
    peer_name: conn.peer_name || conn.client_name || conn.connection_name || conn.identifier,
    allowed_ips: conn.allowed_ips || conn.assigned_ip || conn.virtual_ip || '',
    public_key: conn.identifier,
    interface_id: conn.interface_id
  }]
  cloneMoveSourceInterfaceId.value = conn.interface_id
  cloneMoveProtocol.value = conn.protocol || 'wireguard'
  cloneMoveDialogOpen.value = true
}

const onCloneMoveCompleted = () => {
  cloneMoveDialogOpen.value = false
  fetchConnections()
}

// Routing config modal
const showRoutingConfig = ref(false)
const routingConfigPeer = ref(null)
const overlayProviderInterfaceId = ref(null)

// IPSec Profile Download Modal
const showIPSecProfileModal = ref(false)
const ipsecProfileConnection = ref(null)
const ipsecProfileDownloading = ref(null)

// WireGuard Config Download Modal
const showConfigDownloadModal = ref(false)
const selectedPeerForConfig = ref(null)

// Connect Client Setup Modal
const showConnectClientModal = ref(false)
const selectedConnectClient = ref(null)

// OpenVPN Config View Modal
const showOpenVPNConfigModal = ref(false)
const openVPNConfigContent = ref('')
const openVPNConfigFilename = ref('')
const openVPNConfigClientName = ref('')
const openVPNConfigLoading = ref(false)
const openVPNConfigCopied = ref(false)

// Delete confirmation modal
const showDeleteModal = ref(false)
const connectionToDelete = ref(null)
const deleteLoading = ref(false)

// Certificate regeneration state
const regeneratingCert = ref(false)

// Edit modal state
const showWireGuardEditModal = ref(false)
const showOpenVPNEditModal = ref(false)
const showIPSecEditModal = ref(false)
const editingConnection = ref(null)
const editingInterfaceRole = ref('')

// Extract full IP from endpoint
const extractFullIP = (endpoint) => {
  if (!endpoint) return null

  let cleaned = endpoint

  // Remove protocol prefix (udp6:, udp:, tcp6:, tcp:, etc.)
  cleaned = cleaned.replace(/^(udp6|udp|tcp6|tcp):/, '')

  // Extract IPv6 from [ip]:port format
  const ipv6Match = cleaned.match(/^\[([^\]]+)\]/)
  if (ipv6Match) {
    return ipv6Match[1].split('/')[0]
  }

  // Check if this is IPv6 (multiple colons = IPv6, single colon = IPv4:port)
  // IPv6 addresses have at least 2 colons, IPv4:port has exactly 1
  const colonCount = (cleaned.match(/:/g) || []).length
  if (colonCount >= 2) {
    // This is IPv6 - remove CIDR suffix if present
    return cleaned.split('/')[0]
  }

  // IPv4:port format - extract just the IP (single colon)
  if (colonCount === 1) {
    return cleaned.split(':')[0]
  }

  // IPv4 with CIDR: 1.2.3.4/32
  if (cleaned.includes('/')) {
    return cleaned.split('/')[0]
  }

  return cleaned
}

// Helper to get geo data from cache
const getGeoData = (endpoint) => {
  if (!endpoint) return null
  const ip = extractFullIP(endpoint)
  return ip ? geoDataCache.value.get(ip) || null : null
}

// Geolocation tooltip handlers
const showTooltip = (event, endpoint) => {
  const geoData = getGeoData(endpoint)
  if (!geoData) return

  tooltipGeoData.value = geoData
  tooltipTargetElement.value = event.currentTarget
  tooltipVisible.value = true
}

const hideTooltip = () => {
  tooltipVisible.value = false
  tooltipGeoData.value = null
  tooltipTargetElement.value = null
}

// State
const loading = ref(false)
const error = ref(null)
const connections = ref([])
const currentPage = ref(1)
const pageSize = ref(20)
const totalItems = ref(0)
const viewMode = ref('table')

// Bulk selection for multi-delete
const selectedConnections = ref([])
const bulkDeleting = ref(false)

const allConnectionsSelected = computed(() => {
  return paginatedConnections.value.length > 0 &&
    paginatedConnections.value.every(c => isConnectionSelected(c))
})

function isConnectionSelected(conn) {
  return selectedConnections.value.some(s => s.protocol === conn.protocol && s.id === conn.id)
}

function toggleConnectionSelection(conn) {
  const idx = selectedConnections.value.findIndex(s => s.protocol === conn.protocol && s.id === conn.id)
  if (idx >= 0) {
    selectedConnections.value.splice(idx, 1)
  } else {
    selectedConnections.value.push({ protocol: conn.protocol, id: conn.id, name: conn.connection_name })
  }
}

function toggleSelectAll() {
  if (allConnectionsSelected.value) {
    selectedConnections.value = []
  } else {
    selectedConnections.value = paginatedConnections.value.map(c => ({
      protocol: c.protocol, id: c.id, name: c.connection_name
    }))
  }
}

async function bulkDeleteSelected() {
  if (selectedConnections.value.length === 0) return
  const confirmed = await showConfirm({
    title: 'Delete Connections',
    message: `Delete ${selectedConnections.value.length} connection(s)? This cannot be undone.`,
    confirmText: 'Delete',
    cancelText: 'Cancel',
    danger: true
  })
  if (!confirmed) return

  bulkDeleting.value = true
  const attempted = selectedConnections.value.length
  showToast(`Deleting ${attempted} connection(s)...`, 'info')
  try {
    const { apiRequest } = await import('@/config/api')
    const result = await apiRequest('/api/v1/vpn/connections/bulk-delete', {
      method: 'POST',
      data: {
        connection_ids: selectedConnections.value.map(c => ({ protocol: c.protocol, id: c.id }))
      }
    })
    // Backend returns {total, success, failed, results:[{protocol,id,success,error}]}
    const succeeded = result?.success ?? 0
    const failed = result?.failed ?? 0
    selectedConnections.value = []
    await fetchConnections()
    if (failed === 0) {
      showToast(`Deleted ${succeeded} connection(s)`, 'success')
    } else if (succeeded === 0) {
      const firstErr = result?.results?.find(r => !r.success)?.error || 'unknown error'
      showToast(`Failed to delete ${failed} connection(s): ${firstErr}`, 'error')
    } else {
      showToast(`Deleted ${succeeded}, failed ${failed} — see console for details`, 'warning')
      console.warn('[bulkDelete] partial failure:', result?.results?.filter(r => !r.success))
    }
  } catch (e) {
    console.error('Bulk delete failed:', e)
    showToast(`Bulk delete failed: ${e?.response?.data?.message || e?.message || 'unknown error'}`, 'error')
  } finally {
    bulkDeleting.value = false
  }
}

// Connect Clients tab
const connectTabRef = ref(null)
const s2sTabRef = ref(null)
const s2sLinkCount = ref(0)
const gatewayUrl = computed(() => window.location.origin)

// Connect client peers mapped from unified connections
const connectClientPeers = computed(() => {
  return connections.value
    .filter(c => c.peer_type === 'connect_client')
    .map(c => ({
      id: c.id,
      peer_name: c.connection_name,
      peer_type: c.peer_type,
      public_key: c.identifier || '',
      interface_name: c.interface_name,
      interface_id: c.interface_id,
      allowed_ips: c.assigned_networks ? c.assigned_networks.split(',').map(s => s.trim()) : [],
      endpoint: c.endpoint || null,
      is_connected: c.is_connected,
      last_handshake_time: c.last_handshake_time || null,
      transfer_rx: c.transfer_rx || 0,
      transfer_tx: c.transfer_tx || 0,
    }))
})
const connectClientsCount = computed(() => connectClientPeers.value.length)

// Templates data
const wireguardTemplates = ref([])
const openvpnTemplates = ref([])
const ipsecTemplates = ref([])
const openvpnInterfaces = ref([])

// Template unified view state
const templateViewMode = ref('table')
const templateSearch = ref('')
const templateProtocolFilter = ref(null)

// Add Connection state
const showProtocolSelector = ref(false)
const protocolSelectorTitle = ref('Select Protocol')
const protocolSelectorSubtitle = ref('Choose the VPN protocol for the new connection')
const pendingAddMode = ref(null) // 'simple', 'manual', 'template'
const showAddSimplePeerModal = ref(false)
const showAddSimpleClientModal = ref(false)
const showAddSimpleIPSecConnectionModal = ref(false)
const showAddExtendedPeerModal = ref(false)
const showAddExtendedClientModal = ref(false)
const showAddExtendedIPSecConnectionModal = ref(false)
const templateFirstMode = ref(false) // For "Add from Template" mode
const defaultInterfaceId = ref(null) // Pre-fill interface in add modals
const wireguardInterfaces = ref([])
const users = ref([])

const totalTemplates = computed(() => wireguardTemplates.value.length + openvpnTemplates.value.length + ipsecTemplates.value.length)

// Unified templates - merge all protocols with protocol indicator
const unifiedTemplates = computed(() => {
  const wgTemplates = wireguardTemplates.value.map(t => ({
    ...t,
    protocol: 'wireguard',
    type_label: t.peer_type || 'client',
    networks_count: (t.server_networks?.length || 0) + (t.peer_networks?.length || 0)
  }))

  const ovpnTemplates = openvpnTemplates.value.map(t => ({
    ...t,
    protocol: 'openvpn',
    type_label: t.client_type || 'standard',
    networks_count: (t.push_routes?.length || 0) + (t.iroute?.length || 0)
  }))

  const ipsTemplates = ipsecTemplates.value.map(t => {
    // Determine tunnel type from traffic selectors
    const localTs = t.local_ts || []
    const remoteTs = t.remote_ts || []
    const isFullTunnel = localTs.includes('0.0.0.0/0') ||
                         localTs.includes('::/0') ||
                         remoteTs.includes('0.0.0.0/0') ||
                         remoteTs.includes('::/0') ||
                         (localTs.length === 0 && remoteTs.length === 0)

    return {
      ...t,
      protocol: 'ipsec',
      tunnel_type: isFullTunnel ? 'full' : 'split',
      type_label: t.template_type || 'custom',
      networks_count: (localTs.length || 0) + (remoteTs.length || 0)
    }
  })

  return [...wgTemplates, ...ovpnTemplates, ...ipsTemplates]
})

// Filtered unified templates
const filteredUnifiedTemplates = computed(() => {
  let result = unifiedTemplates.value

  // Filter by protocol
  if (templateProtocolFilter.value) {
    result = result.filter(t => t.protocol === templateProtocolFilter.value)
  }

  // Filter by search
  if (templateSearch.value) {
    const query = templateSearch.value.toLowerCase()
    result = result.filter(t =>
      t.template_name?.toLowerCase().includes(query) ||
      t.description?.toLowerCase().includes(query) ||
      t.interface_name?.toLowerCase().includes(query)
    )
  }

  return result
})

// Template stats
const templateStats = computed(() => ({
  total: unifiedTemplates.value.length,
  wireguard: wireguardTemplates.value.length,
  openvpn: openvpnTemplates.value.length,
  ipsec: ipsecTemplates.value.length
}))

const templateProtocolLabel = computed(() => {
  if (!templateProtocolFilter.value) return 'All Protocols'
  if (templateProtocolFilter.value === 'wireguard') return 'WireGuard'
  if (templateProtocolFilter.value === 'openvpn') return 'OpenVPN'
  if (templateProtocolFilter.value === 'ipsec') return 'IPSec/IKEv2'
  return 'All Protocols'
})

// Template sorting
const templateSortColumn = ref('template_name')
const templateSortOrder = ref('asc')

const sortTemplatesBy = (column) => {
  if (templateSortColumn.value === column) {
    templateSortOrder.value = templateSortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    templateSortColumn.value = column
    templateSortOrder.value = 'asc'
  }
}

// Sorted templates
const sortedTemplates = computed(() => {
  if (!templateSortColumn.value || !templateSortOrder.value) {
    return filteredUnifiedTemplates.value
  }

  return [...filteredUnifiedTemplates.value].sort((a, b) => {
    let aVal = a[templateSortColumn.value]
    let bVal = b[templateSortColumn.value]

    // Handle null/undefined
    if (aVal === null || aVal === undefined) aVal = ''
    if (bVal === null || bVal === undefined) bVal = ''

    // String comparison
    if (typeof aVal === 'string') {
      aVal = aVal.toLowerCase()
      bVal = bVal.toLowerCase()
    }

    if (aVal < bVal) return templateSortOrder.value === 'asc' ? -1 : 1
    if (aVal > bVal) return templateSortOrder.value === 'asc' ? 1 : -1
    return 0
  })
})

// Template modal state
const showTemplateCreationModal = ref(false)
const showSimpleWireguardTemplateModal = ref(false)
const showSimpleOpenvpnTemplateModal = ref(false)
const showSimpleIpsecTemplateModal = ref(false)
const showWireguardTemplateModal = ref(false)
const showOpenvpnTemplateModal = ref(false)
const showIpsecTemplateModal = ref(false)
const selectedTemplate = ref(null)

// Template type formatters
const formatTemplateType = (template) => {
  if (template.protocol === 'wireguard') {
    const types = { client: 'Client', server: 'Server', other: 'Other' }
    return types[template.peer_type] || 'Client'
  } else {
    const types = {
      standard: 'Standard',
      'site-to-site': 'Site-to-Site',
      mobile: 'Mobile',
      server: 'Server',
      router: 'Router'
    }
    return types[template.client_type] || 'Standard'
  }
}

const getTemplateTypeBadgeClass = (template) => {
  if (template.protocol === 'wireguard') {
    const classes = {
      client: 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-400 ring-info-600/20',
      server: 'bg-proto-ipsec-100 text-proto-ipsec-800-900/30-400 ring-proto-ipsec-600/20',
      other: 'bg-surface-tertiary text-text-secondary ring-border'
    }
    return classes[template.peer_type] || classes.client
  } else {
    const classes = {
      standard: 'bg-surface-secondary text-text-secondary dark:bg-surface-tertiary dark:text-text-tertiary ring-border',
      'site-to-site': 'bg-proto-ipsec-100 text-proto-ipsec-800-900/30-400 ring-proto-ipsec-600/20',
      mobile: 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-400 ring-info-600/20',
      server: 'bg-proto-openvpn-100 text-proto-openvpn-800-900/30-400 ring-proto-openvpn-600/20',
      router: 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-400 ring-error-600/20'
    }
    return classes[template.client_type] || classes.standard
  }
}

// Template actions
const openTemplateCreationDialog = () => {
  showTemplateCreationModal.value = true
}

const handleTemplateCreate = ({ protocol, mode }) => {
  selectedTemplate.value = null
  if (mode === 'simple') {
    // Use simple modals for quick creation
    if (protocol === 'wireguard') {
      showSimpleWireguardTemplateModal.value = true
    } else if (protocol === 'openvpn') {
      showSimpleOpenvpnTemplateModal.value = true
    } else if (protocol === 'ipsec') {
      showSimpleIpsecTemplateModal.value = true
    }
  } else {
    // Extended mode - use full configuration modals
    if (protocol === 'wireguard') {
      showWireguardTemplateModal.value = true
    } else if (protocol === 'openvpn') {
      showOpenvpnTemplateModal.value = true
    } else if (protocol === 'ipsec') {
      showIpsecTemplateModal.value = true
    }
  }
}

const handleSimpleTemplateSaved = () => {
  showSimpleWireguardTemplateModal.value = false
  showSimpleOpenvpnTemplateModal.value = false
  showSimpleIpsecTemplateModal.value = false
  fetchTemplates()
}

const openEditTemplateModal = (template) => {
  selectedTemplate.value = template
  if (template.protocol === 'wireguard') {
    showWireguardTemplateModal.value = true
  } else if (template.protocol === 'openvpn') {
    showOpenvpnTemplateModal.value = true
  } else if (template.protocol === 'ipsec') {
    showIpsecTemplateModal.value = true
  }
}

const closeTemplateModal = () => {
  showWireguardTemplateModal.value = false
  showOpenvpnTemplateModal.value = false
  showIpsecTemplateModal.value = false
  selectedTemplate.value = null
}

const handleTemplateSaved = () => {
  closeTemplateModal()
  fetchTemplates()
}

const confirmDeleteTemplate = async (template) => {
  const confirmed = await showConfirm({
    title: 'Delete Template',
    message: `Are you sure you want to delete template "${template.template_name}"?`,
    confirmText: 'Delete',
    cancelText: 'Cancel',
    danger: true
  })
  if (!confirmed) return

  try {
    if (template.protocol === 'wireguard') {
      await deletePeerTemplate(template.id)
    } else if (template.protocol === 'openvpn') {
      await deleteClientTemplate(template.id)
    } else if (template.protocol === 'ipsec') {
      await deleteIPSecTemplate(template.id)
    }
    showToast('Template deleted successfully', 'success')
    fetchTemplates()
  } catch (error) {
    console.error('Failed to delete template:', error)
    showToast(error.response?.data?.message || 'Failed to delete template', 'error')
  }
}

// Sorting
const sortColumn = ref('connection_name')
const sortOrder = ref('asc')

// Filters
const filters = reactive({
  protocol: null,
  is_connected: null,
  interface_name: null,
  search: ''
})

// Computed
const connectedCount = computed(() => connections.value.filter(c => c.is_connected).length)
const wireguardCount = computed(() => connections.value.filter(c => c.protocol === 'wireguard').length)
const openvpnCount = computed(() => connections.value.filter(c => c.protocol === 'openvpn').length)
const ipsecCount = computed(() => connections.value.filter(c => c.protocol === 'ipsec').length)

const availableInterfaces = computed(() => {
  const names = new Set(connections.value.map(c => c.interface_name).filter(Boolean))
  return Array.from(names).sort()
})
const interfaceLabel = computed(() => filters.interface_name || 'All Interfaces')

// Helper function to get protocol display name
const getProtocolDisplayName = (protocol, obfuscationEnabled = false) => {
  switch (protocol) {
    case 'wireguard':
      return obfuscationEnabled ? 'AmneziaWG' : 'WireGuard'
    case 'amneziawg':
      return 'AmneziaWG'
    case 'openvpn':
      return 'OpenVPN'
    case 'ipsec':
      return 'IPSec'
    default:
      return protocol || 'Unknown'
  }
}

const protocolLabel = computed(() => {
  if (!filters.protocol) return 'All Protocols'
  return getProtocolDisplayName(filters.protocol)
})

const statusLabel = computed(() => {
  if (filters.is_connected === null) return 'All Status'
  return filters.is_connected ? 'Connected' : 'Disconnected'
})

// Sorted connections
const sortedConnections = computed(() => {
  let filtered = connections.value
  // Client-side interface_name filter (in case API doesn't support it)
  if (filters.interface_name) {
    filtered = filtered.filter(c => c.interface_name === filters.interface_name)
  }

  if (!sortColumn.value || !sortOrder.value) {
    return filtered
  }

  return [...filtered].sort((a, b) => {
    let aVal = a[sortColumn.value]
    let bVal = b[sortColumn.value]

    // Handle null/undefined
    if (aVal == null) aVal = ''
    if (bVal == null) bVal = ''

    // Handle booleans
    if (typeof aVal === 'boolean') aVal = aVal ? 1 : 0
    if (typeof bVal === 'boolean') bVal = bVal ? 1 : 0

    // Handle strings
    if (typeof aVal === 'string') aVal = aVal.toLowerCase()
    if (typeof bVal === 'string') bVal = bVal.toLowerCase()

    if (aVal < bVal) return sortOrder.value === 'asc' ? -1 : 1
    if (aVal > bVal) return sortOrder.value === 'asc' ? 1 : -1
    return 0
  })
})

// Paginated connections
const totalPages = computed(() => Math.ceil(sortedConnections.value.length / pageSize.value))
const paginatedConnections = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return sortedConnections.value.slice(start, end)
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

const truncateKey = (key) => {
  if (!key || key.length <= 16) return key
  return key.substring(0, 8) + '...' + key.substring(key.length - 8)
}

// Extract internal IP from assigned_networks (first IPv4 host address)
const extractConnectionIP = (conn) => {
  if (!conn.assigned_networks) return null
  const parts = conn.assigned_networks.split(',')
  for (const part of parts) {
    const trimmed = part.trim()
    if (trimmed.includes('.') && (trimmed.endsWith('/32') || !trimmed.includes('/'))) {
      return trimmed.replace('/32', '')
    }
  }
  // Fall back to first IPv6
  for (const part of parts) {
    const trimmed = part.trim()
    if (trimmed.includes(':') && (trimmed.endsWith('/128') || !trimmed.includes('/'))) {
      return trimmed.replace('/128', '')
    }
  }
  return parts[0]?.trim() || null
}

// Truncate IP for display - shows IPv4 full, truncates long IPv6
const truncateIP = (ip) => {
  if (!ip) return null
  if (ip.includes('.') && !ip.includes(':')) return ip
  if (ip.length > 24) return ip.substring(0, 14) + '...' + ip.substring(ip.length - 6)
  return ip
}

// Format networks summary - show first network + count of additional
const formatNetworksSummary = (networks) => {
  if (!networks) return '-'
  const networkList = networks.split(',').map(n => n.trim()).filter(n => n)
  if (networkList.length === 0) return '-'
  if (networkList.length === 1) return networkList[0]
  return `${networkList[0]} +${networkList.length - 1} more`
}

// Get tooltip text for tunnel networks
const getTunnelNetworksTooltip = (conn) => {
  const parts = []
  if (conn.peer_networks) {
    parts.push(`Networks behind peer: ${conn.peer_networks}`)
  }
  if (conn.server_networks) {
    parts.push(`Networks behind server: ${conn.server_networks}`)
  }
  return parts.join('\n') || 'Split Tunnel'
}

// Format endpoint - remove protocol prefix, abbreviate IPv6, extract IP:port
const formatEndpoint = (endpoint) => {
  if (!endpoint) return '-'

  let cleaned = endpoint

  // Remove protocol prefix (udp6:, udp:, tcp:, etc.)
  cleaned = cleaned.replace(/^(udp6|udp|tcp6|tcp):/, '')

  let ip = cleaned
  let port = ''

  // Check for IPv6 with port [ip]:port
  const ipv6Match = cleaned.match(/^\[([^\]]+)\]:(\d+)$/)
  if (ipv6Match) {
    ip = ipv6Match[1]
    port = ipv6Match[2]
  } else {
    // Check for IPv4 with port ip:port or just ip
    const parts = cleaned.split(':')
    if (parts.length === 2 && !cleaned.includes('::')) {
      ip = parts[0]
      port = parts[1]
    }
  }

  // Abbreviate IPv6 addresses for display
  if (ip.includes(':')) {
    let segments = ip.split(':')
    segments = segments.filter(s => s !== '')
    if (segments.length > 4) {
      ip = `${segments[0]}:${segments[1]}::${segments[segments.length - 2]}:${segments[segments.length - 1]}`
    }
  }

  // Remove /prefix if present (for CIDR notation)
  ip = ip.split('/')[0]

  return port ? `${ip}:${port}` : ip
}

const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  const now = new Date()
  const diffMs = now - date
  const diffMins = Math.floor(diffMs / 60000)

  if (diffMins < 1) return 'Just now'
  if (diffMins < 60) return `${diffMins}m ago`
  if (diffMins < 1440) return `${Math.floor(diffMins / 60)}h ago`
  return date.toLocaleDateString()
}

// Get connection type for PeerAvatar
const getConnectionType = (conn) => {
  if (conn.protocol === 'openvpn') {
    return conn.client_type || 'openvpn_client'
  }
  if (conn.protocol === 'ipsec') {
    return conn.peer_type || conn.client_type || 'mobile'
  }
  return conn.peer_type || 'other'
}

// Get status badge classes
const getStatusBadge = (isConnected) => {
  if (isConnected) {
    return 'bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-400/10 dark:text-success-400 dark:ring-success-400/30'
  }
  return 'bg-surface-tertiary text-text-secondary ring-border dark:ring-border'
}

// Get connection method badge styling and label
const getConnectionMethodBadge = (method) => {
  switch (method) {
    case 'direct':
      return { label: 'Direct', classes: 'bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-400/10 dark:text-success-400 dark:ring-success-400/30' }
    case 'stun_assisted':
      return { label: 'STUN', classes: 'bg-info-50 text-info-700 ring-info-600/20 dark:bg-info-400/10 dark:text-info-400 dark:ring-info-400/30' }
    case 'turn_relay':
      return { label: 'TURN Relay', classes: 'bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-400/10 dark:text-warning-400 dark:ring-warning-400/30' }
    case 'tcp_tunnel':
      return { label: 'TCP Tunnel', classes: 'bg-error-50 text-error-700 ring-error-600/20 dark:bg-error-400/10 dark:text-error-400 dark:ring-error-400/30' }
    default:
      return null
  }
}

// Check if connection is overlay client (for routing config button)
const isOverlayConnection = (conn) => {
  // Check interface_role from API - now properly returned by backend
  return conn.interface_role === 'overlay_clients'
}

const fetchConnections = async () => {
  loading.value = true
  error.value = null
  try {
    const params = {
      page: 1,
      page_size: 10000 // Fetch all connections for client-side pagination
    }
    if (filters.protocol) params.protocol = filters.protocol
    if (filters.is_connected !== null) params.is_connected = filters.is_connected
    if (filters.interface_name) params.interface_name = filters.interface_name
    if (filters.search) params.search = filters.search

    const response = await unifiedVpnApi.listConnections(params)
    connections.value = response.connections || []
    totalItems.value = response.total || 0

    // Lookup geolocation for all endpoints using full (non-abbreviated) IPs
    if (geolocationAvailable.value) {
      const ips = connections.value
        .filter(c => c.endpoint)
        .map(c => extractFullIP(c.endpoint))
        .filter(ip => ip)

      if (ips.length > 0) {
        const results = await batchLookupIPs(ips)
        results.forEach((data, ip) => {
          geoDataCache.value.set(ip, data)
        })
      }
    }
  } catch (err) {
    console.error('Failed to fetch connections:', err)
    error.value = err.message || 'Failed to load connections'
  } finally {
    loading.value = false
  }
}

const fetchTemplates = async () => {
  try {
    // Fetch WireGuard templates - API returns { data: [...] }
    const wgResponse = await listPeerTemplates()
    wireguardTemplates.value = wgResponse?.data || []

    // Fetch OpenVPN templates - API returns { data: [...] }
    const ovpnResponse = await listClientTemplates()
    openvpnTemplates.value = ovpnResponse?.data || []

    // Fetch IPSec templates - API returns { templates: [...] }
    const ipsecResponse = await listIPSecTemplates()
    ipsecTemplates.value = ipsecResponse?.templates || []

    // Fetch OpenVPN interfaces for template component
    const interfacesResponse = await unifiedVpnApi.listInterfaces({ protocol: 'openvpn' })
    openvpnInterfaces.value = interfacesResponse?.interfaces || []
  } catch (err) {
    console.error('Failed to fetch templates:', err)
  }
}

const disconnectConnection = async (conn) => {
  try {
    await unifiedVpnApi.disconnectConnection(conn.protocol, conn.id)
    showToast(`Disconnecting ${conn.connection_name}...`, 'success')
    setTimeout(fetchConnections, 2000)
  } catch (err) {
    showToast(`Failed to disconnect ${conn.connection_name}`, 'error')
  }
}

// Download/View Config - protocol-aware handling
const downloadConfig = async (conn) => {
  if (conn.protocol === 'wireguard') {
    const peerData = {
      id: conn.id,
      peer_id: conn.id,
      peer_name: conn.connection_name,
      peer_type: conn.peer_type || conn.device_type,
      public_key: conn.identifier || conn.public_key,
      interface_id: conn.interface_id,
      interface_name: conn.interface_name
    }

    // Connect Client: Show the privycs-connect setup modal
    if (peerData.peer_type === 'connect_client') {
      selectedConnectClient.value = peerData
      showConnectClientModal.value = true
    } else {
      // Standard WireGuard: Open the ClientConfigDownloadModal for QR code and advanced options
      selectedPeerForConfig.value = peerData
      showConfigDownloadModal.value = true
    }
  } else if (conn.protocol === 'ipsec') {
    // IPSec: Open profile download modal with iOS/Android/PKCS12 options
    ipsecProfileConnection.value = conn
    ipsecProfileDownloading.value = null
    showIPSecProfileModal.value = true
  } else {
    // OpenVPN: Open config view modal
    openVPNConfigClientName.value = conn.connection_name
    openVPNConfigFilename.value = `${conn.connection_name}.ovpn`
    openVPNConfigLoading.value = true
    openVPNConfigContent.value = ''
    showOpenVPNConfigModal.value = true

    try {
      // downloadOpenVPNClientConfig returns text directly, not a blob
      openVPNConfigContent.value = await downloadOpenVPNClientConfig(conn.id)
    } catch (err) {
      console.error('Failed to load OpenVPN config:', err)
      openVPNConfigContent.value = 'Error: Failed to load configuration'
      showToast('Failed to load config', 'error')
    } finally {
      openVPNConfigLoading.value = false
    }
  }
}

// IPSec Profile Download handlers
const downloadIPSecProfile = async (type) => {
  if (!ipsecProfileConnection.value) return
  const connId = ipsecProfileConnection.value.id
  const connName = ipsecProfileConnection.value.connection_name
  ipsecProfileDownloading.value = type

  try {
    let blob, filename
    if (type === 'ios') {
      blob = await downloadIPSecIOSProfile(connId)
      filename = `${connName}.mobileconfig`
    } else if (type === 'android') {
      blob = await downloadIPSecAndroidProfile(connId)
      filename = `${connName}.sswan`
    } else if (type === 'windows') {
      blob = await downloadIPSecWindowsProfile(connId)
      filename = `${connName}-vpn-setup.cmd`
    } else if (type === 'linux') {
      blob = await downloadIPSecLinuxProfile(connId)
      filename = `${connName}-vpn-setup.sh`
    } else {
      blob = await downloadIPSecPKCS12(connId)
      filename = `${connName}.p12`
    }

    // Trigger browser download
    const url = window.URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = filename
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    window.URL.revokeObjectURL(url)
    showToast(`Downloaded ${filename}`, 'success')
  } catch (err) {
    console.error(`Failed to download IPSec ${type} profile:`, err)
    showToast(`Failed to download ${type} profile`, 'error')
  } finally {
    ipsecProfileDownloading.value = null
  }
}

const closeIPSecProfileModal = () => {
  showIPSecProfileModal.value = false
  ipsecProfileConnection.value = null
  ipsecProfileDownloading.value = null
}

// Close WireGuard config download modal
const closeConfigDownloadModal = () => {
  showConfigDownloadModal.value = false
  selectedPeerForConfig.value = null
}

// Close OpenVPN config view modal
const closeOpenVPNConfigModal = () => {
  showOpenVPNConfigModal.value = false
  openVPNConfigContent.value = ''
  openVPNConfigFilename.value = ''
  openVPNConfigClientName.value = ''
  openVPNConfigCopied.value = false
}

// Copy OpenVPN config to clipboard
const copyOpenVPNConfig = async () => {
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(openVPNConfigContent.value)
    } else {
      // Fallback for HTTP (development)
      const textArea = document.createElement('textarea')
      textArea.value = openVPNConfigContent.value
      textArea.style.position = 'fixed'
      textArea.style.left = '-9999px'
      document.body.appendChild(textArea)
      textArea.focus()
      textArea.select()
      document.execCommand('copy')
      document.body.removeChild(textArea)
    }
    openVPNConfigCopied.value = true
    showToast('Config copied to clipboard', 'success')
    setTimeout(() => {
      openVPNConfigCopied.value = false
    }, 2000)
  } catch (err) {
    showToast('Failed to copy config', 'error')
  }
}

// Download OpenVPN config from modal
const downloadOpenVPNConfigFromModal = () => {
  const blob = new Blob([openVPNConfigContent.value], { type: 'application/x-openvpn-profile' })
  const url = window.URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = openVPNConfigFilename.value
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  window.URL.revokeObjectURL(url)
  showToast('Config downloaded', 'success')
}

// Open edit modal for connection
const editConnection = (conn) => {
  editingInterfaceRole.value = conn.interface_role || ''
  editingConnection.value = conn

  if (conn.protocol === 'wireguard') {
    showWireGuardEditModal.value = true
  } else if (conn.protocol === 'ipsec') {
    showIPSecEditModal.value = true
  } else {
    showOpenVPNEditModal.value = true
  }
}

// Close edit modals
const closeEditModal = () => {
  showWireGuardEditModal.value = false
  showOpenVPNEditModal.value = false
  showIPSecEditModal.value = false
  editingConnection.value = null
  editingInterfaceRole.value = ''
}

// Handle edit success
const handleEditSuccess = () => {
  closeEditModal()
  fetchConnections()
}

// Open delete confirmation modal
const confirmDelete = (conn) => {
  connectionToDelete.value = conn
  showDeleteModal.value = true
}

// Close delete modal
const closeDeleteModal = () => {
  showDeleteModal.value = false
  connectionToDelete.value = null
  deleteLoading.value = false
}

// Execute delete after confirmation
const executeDelete = async () => {
  if (!connectionToDelete.value) return

  deleteLoading.value = true
  const conn = connectionToDelete.value

  try {
    // Protocol-correct dispatch. Pre-fix this was an if-else with
    // wireguard explicit and EVERYTHING ELSE routed to the OpenVPN
    // delete API — IPSec connections fell into the OpenVPN branch and
    // produced 404 ("HTTP 404: Client not found") because no openvpn
    // client with the IPSec connection's id ever existed. The unified
    // view had a connection #8 of protocol=ipsec; the deleteOpenVPNClient
    // call hit /api/v1/openvpn/clients/8 which legitimately doesn't
    // exist. Issue #4 (IPSec client cannot be deleted) and Issue #6
    // (Add Connection unified view error chain).
    //
    // Use unifiedVpnApi.deleteConnection(protocol, id) which routes
    // to /api/v1/vpn/connections/{protocol}/{id} — the gateway's
    // unified-delete handler dispatches to the right protocol-specific
    // command on the agent (wg peer-delete / openvpn client-delete /
    // ipsec_remove_connection). One source of truth for delete-routing.
    if (conn.protocol === 'wireguard') {
      // WireGuard keeps its dedicated path because it also restarts the
      // interface — the unified delete does not currently do that.
      await deleteWireguardPeer(conn.id)
    } else {
      await unifiedVpnApi.deleteConnection(conn.protocol, conn.id)
    }

    showToast(`${conn.connection_name} deleted successfully`, 'success')
    closeDeleteModal()

    // Wait for backend to process before refreshing.
    setTimeout(fetchConnections, 1500)
  } catch (err) {
    console.error('Failed to delete connection:', err)
    // 404 means the connection was already gone from the DB — the UI
    // showed a stale row. Treat as soft-success: drop the row from the
    // local cache and refresh the list, no error toast. Avoids the
    // dead-end loop where the user keeps clicking delete on an entry
    // that no longer exists. User-reported on v0.8.1.161: deleting a
    // since-removed client kept producing the same 404 toast forever.
    const status = err?.status || err?.response?.status
    if (status === 404) {
      showToast(`${conn.connection_name} was already removed; refreshing list`, 'info')
      closeDeleteModal()
      connections.value = connections.value.filter(c => !(c.protocol === conn.protocol && c.id === conn.id))
      setTimeout(fetchConnections, 500)
      return
    }
    showToast(`Failed to delete ${conn.connection_name}: ${err.response?.data?.message || err.message}`, 'error')
    deleteLoading.value = false
  }
}

// Regenerate OpenVPN certificate
const regenerateCertificate = async (conn) => {
  if (conn.protocol !== 'openvpn') return

  const confirmed = await showConfirm({
    title: 'Regenerate Certificate',
    message: `Are you sure you want to regenerate the certificate for "${conn.connection_name}"? The old certificate will be revoked and the client will need to download a new configuration.`,
    confirmText: 'Regenerate',
    cancelText: 'Cancel',
    danger: true
  })

  if (!confirmed) return

  regeneratingCert.value = true
  showToast('Regenerating certificate...', 'info')

  try {
    await regenerateOpenVPNClientCert(conn.id)
    showToast('Certificate regenerated successfully', 'success')
    fetchConnections()
  } catch (err) {
    console.error('Failed to regenerate certificate:', err)
    showToast(`Failed to regenerate certificate: ${err.response?.data?.message || err.message}`, 'error')
  } finally {
    regeneratingCert.value = false
  }
}

// Open routing config modal
const openRoutingConfig = async (conn) => {
  // Transform connection to peer format for PeerRoutingConfig
  routingConfigPeer.value = {
    id: conn.id,
    peer_id: conn.id,
    peer_name: conn.connection_name,
    interface_id: conn.interface_id,
    interface_name: conn.interface_name,
    protocol: conn.protocol
  }

  // Look up the overlay_providers interface via the client interface's overlay_provider_interface_id
  try {
    if (conn.overlay_provider_interface_id) {
      overlayProviderInterfaceId.value = conn.overlay_provider_interface_id
    } else {
      // Fallback: read overlay_provider_interface_id from the client interface
      const ifaceResponse = await apiRequest(`/api/v1/interfaces/${conn.interface_id}`)
      overlayProviderInterfaceId.value = ifaceResponse?.overlay_provider_interface_id || null
    }
  } catch (err) {
    console.error('Failed to find overlay provider interface:', err)
    overlayProviderInterfaceId.value = null
  }

  showRoutingConfig.value = true
}

const closeRoutingConfig = () => {
  showRoutingConfig.value = false
  routingConfigPeer.value = null
}

const handleRoutingSaved = () => {
  showToast('Routing configuration saved', 'success')
  closeRoutingConfig()
}

// Add Connection methods
const fetchWireguardInterfaces = async () => {
  try {
    const response = await getInterfaces()
    wireguardInterfaces.value = response || []
  } catch (err) {
    console.error('Failed to fetch WireGuard interfaces:', err)
    wireguardInterfaces.value = []
  }
}

const startAddConnection = (mode) => {
  pendingAddMode.value = mode
  if (mode === 'simple') {
    protocolSelectorTitle.value = 'Add Connection'
    protocolSelectorSubtitle.value = 'Choose the VPN protocol for the new connection'
  } else if (mode === 'manual') {
    protocolSelectorTitle.value = 'Add Connection Manually'
    protocolSelectorSubtitle.value = 'Select protocol for manual configuration'
  } else if (mode === 'template') {
    protocolSelectorTitle.value = 'Add from Template'
    protocolSelectorSubtitle.value = 'Select protocol to choose a template'
  }
  showProtocolSelector.value = true
}

const handleProtocolSelected = async (protocol) => {
  showProtocolSelector.value = false

  if (pendingAddMode.value === 'manual') {
    // Add Manually - show extended modals with all fields (no template-first mode)
    templateFirstMode.value = false
    await fetchWireguardInterfaces()
    await loadUsers()
    const overlayClient = wireguardInterfaces.value.find(i => i.interface_role === 'overlay_clients')
    defaultInterfaceId.value = wireguardInterfaces.value.length === 1
      ? wireguardInterfaces.value[0].id
      : overlayClient?.id || null
    if (protocol === 'wireguard') {
      showAddExtendedPeerModal.value = true
    } else if (protocol === 'openvpn') {
      showAddExtendedClientModal.value = true
    } else if (protocol === 'ipsec') {
      showAddExtendedIPSecConnectionModal.value = true
    }
  } else if (pendingAddMode.value === 'template') {
    // Add from Template - show extended modals with template-first mode
    templateFirstMode.value = true
    await fetchWireguardInterfaces()
    await loadUsers()
    if (protocol === 'wireguard') {
      showAddExtendedPeerModal.value = true
    } else if (protocol === 'openvpn') {
      showAddExtendedClientModal.value = true
    } else if (protocol === 'ipsec') {
      showAddExtendedIPSecConnectionModal.value = true
    }
  } else {
    // Add Simple - use the simple modals
    templateFirstMode.value = false
    if (protocol === 'wireguard') {
      await fetchWireguardInterfaces()
      await loadUsers()
      // Pre-fill interface if only one available, or use first overlay_clients interface
      const overlayClient = wireguardInterfaces.value.find(i => i.interface_role === 'overlay_clients')
      defaultInterfaceId.value = wireguardInterfaces.value.length === 1
        ? wireguardInterfaces.value[0].id
        : overlayClient?.id || null
      showAddSimplePeerModal.value = true
    } else if (protocol === 'openvpn') {
      showAddSimpleClientModal.value = true
    } else if (protocol === 'ipsec') {
      showAddSimpleIPSecConnectionModal.value = true
    }
  }

  pendingAddMode.value = null
}

const handleConnectionCreated = () => {
  showAddSimplePeerModal.value = false
  showAddSimpleClientModal.value = false
  showAddSimpleIPSecConnectionModal.value = false
  showAddExtendedPeerModal.value = false
  showAddExtendedClientModal.value = false
  showAddExtendedIPSecConnectionModal.value = false
  templateFirstMode.value = false
  fetchConnections()
  showToast('Connection created successfully', 'success')
}

// Load users for peer/client assignment
const loadUsers = async () => {
  try {
    const data = await apiRequest('/api/v1/users')
    users.value = data.users || []
  } catch (error) {
    console.error('Failed to load users:', error)
  }
}

// Handle click on connection in geo map
const handleConnectionClick = (geoNode, allPeersAtLocation) => {
  const nodeToUse = allPeersAtLocation && allPeersAtLocation.length > 0 ? allPeersAtLocation[0] : geoNode

  let numericId = null
  if (nodeToUse.id) {
    if (typeof nodeToUse.id === 'string' && nodeToUse.id.startsWith('peer-')) {
      numericId = parseInt(nodeToUse.id.replace('peer-', ''), 10)
    } else if (typeof nodeToUse.id === 'number') {
      numericId = nodeToUse.id
    }
  }

  const connection = connections.value.find(c =>
    c.id === numericId ||
    c.peer_id === numericId ||
    c.connection_name === nodeToUse.name
  )

  if (connection) {
    const protocol = connection.protocol || 'wireguard'
    const id = connection.id || connection.peer_id
    router.push(`/vpn/unified/connections/${protocol}/${id}`)
  } else {
    console.warn('[UnifiedConnectionsView] Could not find connection for geo node:', nodeToUse)
  }
}

// Watchers
watch([() => filters.protocol, () => filters.is_connected, () => filters.interface_name], () => {
  currentPage.value = 1
  fetchConnections()
})

watch(() => filters.search, () => {
  const timeout = setTimeout(() => {
    currentPage.value = 1
    fetchConnections()
  }, 300)
  return () => clearTimeout(timeout)
})

// Connect client handlers
const handleConnectClientEdit = (peer) => {
  // Find the original connection object to pass to editConnection
  const conn = connections.value.find(c => c.id === peer.id && c.peer_type === 'connect_client')
  if (conn) {
    editConnection(conn)
  }
}

const handleConnectClientDelete = async (peer) => {
  const confirmed = await showConfirm({
    title: 'Delete Connect Client',
    message: `Are you sure you want to delete "${peer.peer_name}"? This cannot be undone.`,
    confirmText: 'Delete',
    cancelText: 'Cancel',
    danger: true
  })
  if (!confirmed) return
  try {
    await deleteWireguardPeer(peer.id)
    showToast('Connect client deleted', 'success')
    fetchConnections()
  } catch (err) {
    showToast('Failed to delete connect client', 'error')
  }
}

// Lifecycle
onMounted(async () => {
  await checkGeolocationStatus()
  fetchConnections()
  fetchTemplates()
  fetchWireguardInterfaces()
})
</script>

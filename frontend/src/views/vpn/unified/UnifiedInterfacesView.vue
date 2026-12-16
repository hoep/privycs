<template>
  <div class="min-h-screen">
    <!-- Modern Clean Header -->
    <div>
      <div>
        <div class="phead">
          <div>
            <span class="k">[ VPN · INTERFACES ]</span>
            <h1>VPN Interfaces</h1>
            <p class="sub">Unified view of WireGuard, OpenVPN, and IPSec interfaces</p>
          </div>
          <div class="flex items-center space-x-3">
            <span class="dx-live"><span class="pdot"></span> Live</span>
            <button type="button" @click="showAddTwinModal = true" class="btn btn-ghost btn-sm">
              <ArrowsRightLeftIcon class="h-4 w-4" aria-hidden="true" />
              Add Digital Twin
            </button>
            <button type="button" @click="showAddInterfaceModal = true" class="btn btn-primary btn-sm">
              <PlusIcon class="h-4 w-4" aria-hidden="true" />
              Add Interface
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Interface names are unique; names created before that rule still used twice -->
    <div
      v-if="duplicateNames.length > 0"
      data-testid="duplicate-names"
      role="status"
      style="display:flex;gap:10px;align-items:flex-start;margin:0 0 18px;padding:12px 16px;border-radius:12px;border:1px solid rgba(245,158,11,.35);background:rgba(245,158,11,.08);color:var(--fg-2);font-size:13px"
    >
      <ExclamationTriangleIcon style="width:18px;height:18px;flex:none;color:var(--warn-fg)" aria-hidden="true" />
      <div>
        <b style="color:var(--fg)">Interface names used more than once:</b>
        <span class="mono"> {{ duplicateNames.join(', ') }}</span>.
        Interface names must be unique across all sites. Rename all but one of each (site-to-site links from before
        v0.9.5.199 name both ends alike; create them again to give each end its own name).
      </div>
    </div>

    <div class="pb-8">
      <!-- KPI STRIP. Total/Active own a filters.status value, the three protocol
           cards own a filters.protocol value; clicking the active card clears
           that filter back to all. -->
      <div class="if-kpis">
        <!-- Total Interfaces -->
        <button type="button" class="if-kpi is-clickable" v-bind="statusCard('')">
          <div class="top">
            <span class="l">Total Interfaces</span>
            <div class="mk" style="background:rgba(0,205,171,.1)">
              <GlobeAltIcon style="width:20px;height:20px;color:var(--teal)" />
            </div>
          </div>
          <div class="v">{{ filteredStats.total }}</div>
          <div class="d">All VPN interfaces</div>
          <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
        </button>

        <!-- Active -->
        <button type="button" class="if-kpi is-clickable" v-bind="statusCard('active')">
          <div class="top">
            <span class="l">Active</span>
            <div class="mk" style="background:rgba(0,205,171,.1)">
              <CheckCircleIcon style="width:20px;height:20px;color:var(--teal)" />
            </div>
          </div>
          <div class="v">{{ filteredStats.active }}</div>
          <div class="d">Currently running</div>
          <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
        </button>

        <!-- WireGuard -->
        <button type="button" class="if-kpi is-clickable" v-bind="protocolCard('wireguard')">
          <div class="top">
            <span class="l">WireGuard</span>
            <div class="mk" style="background:rgba(136,23,26,.14)">
              <ProtocolLogo protocol="wireguard" size="md" />
            </div>
          </div>
          <div class="v">{{ filteredStats.wireguard }}</div>
          <div class="d">WireGuard interfaces</div>
          <div class="accent" style="background:linear-gradient(90deg,#88171A,transparent)"></div>
        </button>

        <!-- OpenVPN -->
        <button type="button" class="if-kpi is-clickable" v-bind="protocolCard('openvpn')">
          <div class="top">
            <span class="l">OpenVPN</span>
            <div class="mk" style="background:rgba(234,126,32,.14)">
              <ProtocolLogo protocol="openvpn" size="md" />
            </div>
          </div>
          <div class="v">{{ filteredStats.openvpn }}</div>
          <div class="d">OpenVPN interfaces</div>
          <div class="accent" style="background:linear-gradient(90deg,#EA7E20,transparent)"></div>
        </button>

        <!-- IPSec -->
        <button type="button" class="if-kpi is-clickable" v-bind="protocolCard('ipsec')">
          <div class="top">
            <span class="l">IPSec</span>
            <div class="mk" style="background:rgba(37,99,235,.14)">
              <ProtocolLogo protocol="ipsec" size="md" />
            </div>
          </div>
          <div class="v">{{ filteredStats.ipsec }}</div>
          <div class="d">IPSec/IKEv2 interfaces</div>
          <div class="accent" style="background:linear-gradient(90deg,#2563EB,transparent)"></div>
        </button>
      </div>

      <!-- TOOLBAR -->
      <div class="if-tools">
        <!-- View Toggle (FIRST) -->
        <div class="if-vtog">
          <AppTooltip text="Table View">
            <button
              @click="viewMode = 'table'"
              :class="viewMode === 'table' ? 'on' : ''"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18M3 14h18M9 4v16"/></svg>
            </button>
          </AppTooltip>
          <AppTooltip text="Card View">
            <button
              @click="viewMode = 'cards'"
              :class="viewMode === 'cards' ? 'on' : ''"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/></svg>
            </button>
          </AppTooltip>
        </div>

        <!-- Search -->
        <div class="if-search">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="7"/><path d="M21 21l-4-4"/></svg>
          <input
            type="text"
            v-model="filters.search"
            placeholder="Search interfaces..."
          />
        </div>

        <!-- Protocol Filter -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="if-sel">
            {{ protocolLabel }}
            <ChevronDownIcon aria-hidden="true" />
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
          <MenuButton class="if-sel">
            {{ statusLabel }}
            <ChevronDownIcon aria-hidden="true" />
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
          <MenuButton class="if-sel">
            {{ roleLabel }}
            <ChevronDownIcon aria-hidden="true" />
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
      <div v-else-if="viewMode === 'table' && sortedInterfaces.length > 0" class="if-table panel" style="margin:0">
        <div class="ph">
          <span class="hl"><span class="gi"><GlobeAltIcon /></span> Interfaces</span>
          <div class="flex items-center" style="gap:12px">
            <span style="font-size:11px;color:var(--fg-4);font-family:var(--mono)">{{ pagination.total }} total</span>
            <!-- Protocol sort control (preserves sortBy('protocol')) -->
            <button @click="sortBy('protocol')" class="group inline-flex items-center" title="Sort by protocol" style="background:transparent;border:0;cursor:pointer;color:var(--fg-4)">
              <span class="sr-only">Sort by protocol</span>
              <ChevronDownIcon v-if="sortColumn === 'protocol' && sortOrder === 'desc'" class="h-4 w-4" />
              <ChevronUpIcon v-else-if="sortColumn === 'protocol' && sortOrder === 'asc'" class="h-4 w-4" />
              <ChevronUpDownIcon v-else class="h-4 w-4" />
            </button>
          </div>
        </div>
        <!-- Top Pagination (mirrors footer; visible when more than one page) -->
        <div v-if="totalPages > 1" class="flex items-center justify-between" style="padding:10px 18px;border-bottom:1px solid var(--line)">
          <p style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">
            Showing {{ ((currentPage - 1) * pageSize) + 1 }}&ndash;{{ Math.min(currentPage * pageSize, sortedInterfaces.length) }} of {{ sortedInterfaces.length }}
          </p>
          <div class="flex items-center" style="gap:10px">
            <button
              @click="currentPage = Math.max(1, currentPage - 1)"
              :disabled="currentPage <= 1"
              class="btn btn-ghost btn-sm"
              :class="{ 'opacity-40 cursor-not-allowed': currentPage <= 1 }"
              aria-label="Previous page" title="Previous page"
            ><ChevronLeftIcon class="h-4 w-4" /></button>
            <span style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">{{ currentPage }} / {{ totalPages }}</span>
            <button
              @click="currentPage = Math.min(totalPages, currentPage + 1)"
              :disabled="currentPage >= totalPages"
              class="btn btn-ghost btn-sm"
              :class="{ 'opacity-40 cursor-not-allowed': currentPage >= totalPages }"
              aria-label="Next page" title="Next page"
            ><ChevronRightIcon class="h-4 w-4" /></button>
          </div>
        </div>

        <div class="overflow-x-auto">
          <table class="tbl">
            <thead>
              <tr>
                <th style="width:30px"></th>
                <th>
                  <button @click="sortBy('interface_name')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                    Name
                    <span class="ml-1 flex-none">
                      <ChevronDownIcon v-if="sortColumn === 'interface_name' && sortOrder === 'desc'" class="h-4 w-4" />
                      <ChevronUpIcon v-else-if="sortColumn === 'interface_name' && sortOrder === 'asc'" class="h-4 w-4" />
                      <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th>
                  <button @click="sortBy('agent_id')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                    Agent
                    <span class="ml-1 flex-none">
                      <ChevronDownIcon v-if="sortColumn === 'agent_id' && sortOrder === 'desc'" class="h-4 w-4" />
                      <ChevronUpIcon v-else-if="sortColumn === 'agent_id' && sortOrder === 'asc'" class="h-4 w-4" />
                      <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th>
                  <button @click="sortBy('interface_role')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                    Role
                    <span class="ml-1 flex-none">
                      <ChevronDownIcon v-if="sortColumn === 'interface_role' && sortOrder === 'desc'" class="h-4 w-4" />
                      <ChevronUpIcon v-else-if="sortColumn === 'interface_role' && sortOrder === 'asc'" class="h-4 w-4" />
                      <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th>Port</th>
                <th>Connections</th>
                <th>Status</th>
                <th>Autostart</th>
                <th style="text-align:right">Actions</th>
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
                  <!-- Expand toggle cell: collapse toggle for masters with twins, empty for standalone -->
                  <td style="width:30px">
                    <span
                      v-if="cluster.twins.length > 0"
                      class="if-name"
                    >
                      <span
                        class="exp"
                        :class="!isCollapsed(cluster.key) ? 'open' : ''"
                        role="button"
                        @click="toggleCollapsed(cluster.key)"
                        :title="isCollapsed(cluster.key) ? 'Expand twin cluster' : 'Collapse twin cluster'"
                        :aria-expanded="!isCollapsed(cluster.key)"
                      >
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><path d="M9 6l6 6-6 6"/></svg>
                      </span>
                    </span>
                    <span v-else class="if-name"><span class="exp spacer"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><path d="M9 6l6 6-6 6"/></svg></span></span>
                  </td>

                  <!-- Name cell: protocol roundel + name + twin chip -->
                  <td>
                    <div class="if-name">
                      <span class="pround" style="width:34px;height:34px" :style="{ background: cluster.master.protocol === 'wireguard' && cluster.master.obfuscation_enabled ? 'rgba(99,102,241,.16)' : cluster.master.protocol === 'wireguard' ? 'rgba(136,23,26,.14)' : cluster.master.protocol === 'openvpn' ? 'rgba(234,126,32,.14)' : 'rgba(37,99,235,.14)' }">
                        <ProtocolLogo :protocol="cluster.master.protocol === 'wireguard' && cluster.master.obfuscation_enabled ? 'amneziawg' : cluster.master.protocol" size="md" />
                      </span>
                      <div class="if-nmeta">
                        <b>{{ cluster.master.interface_name }}</b>
                        <TwinChipMenu v-if="twinFor(cluster.master.protocol, cluster.master.id)" :link="twinFor(cluster.master.protocol, cluster.master.id)"
                          @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                        <span v-if="cluster.isSiteToSite" class="twinbadge"
                          :title="`Site-to-site tunnel: same interface on ${cluster.twins.length + 1} endpoints`">site2site</span>
                      </div>
                    </div>
                  </td>
                  <td class="ip">
                    {{ cluster.master.agent_id }}
                  </td>
                  <td>
                    <div class="role">
                      <component :is="getRoleIcon(cluster.master)" class="sh" :class="getRoleIconColor(cluster.master)" />
                      <span class="rb" :class="getRoleBadgeClass(cluster.master)">
                        {{ getRoleDisplay(cluster.master) }}
                      </span>
                    </div>
                  </td>
                  <td class="ip">
                    {{ cluster.master.listen_port }}
                  </td>
                  <td class="if-conn">
                    <b>{{ cluster.master.connected_count || 0 }}</b> / {{ cluster.master.connection_count || 0 }}
                  </td>
                  <td>
                    <span :class="cluster.master.status === 'active' ? 'st-active' : getStatusBadgeClass(cluster.master.status)">
                      {{ cluster.master.status }}
                    </span>
                  </td>
                  <!-- Autostart Toggle -->
                  <td class="px-6 py-4 whitespace-nowrap text-center">
                    <div class="flex items-center justify-center">
                      <AppSwitch
                        :model-value="cluster.master.autostart"
                        @update:model-value="() => toggleAutostart(cluster.master)"
                        :disabled="autostartLoading[`${cluster.master.protocol}-${cluster.master.id}`]"
                        size="md"
                      />
                    </div>
                  </td>
                  <!-- Actions -->
                  <td>
                    <div class="if-acts">
                      <AppTooltip text="Start Interface">
                        <button type="button" class="play" @click="handleStart(cluster.master)" :disabled="cluster.master.status === 'active'" :class="cluster.master.status === 'active' ? 'cursor-not-allowed opacity-50' : ''">
                          <PlayIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <AppTooltip text="Stop Interface">
                        <button type="button" @click="handleStop(cluster.master)" :disabled="cluster.master.status === 'inactive'" :class="cluster.master.status === 'inactive' ? 'cursor-not-allowed opacity-50' : ''">
                          <StopIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <AppTooltip text="Restart Interface">
                        <button type="button" @click="handleRestart(cluster.master)">
                          <ArrowPathIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <button v-if="cluster.master.interface_role === 'overlay_clients'" type="button" @click="viewInterfaceDetails(cluster.master)" title="Manage Exit Pool">
                        <EyeIcon class="h-5 w-5" />
                      </button>
                      <AppTooltip v-if="cluster.master.interface_role === 'overlay_providers' && (cluster.master.protocol || 'wireguard') === 'wireguard'" text="Provider Server Catalog">
                        <button type="button" @click="openProviderCatalog(cluster.master)">
                          <ServerStackIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <AppTooltip v-if="cluster.master.interface_role === 'overlay_providers' && (cluster.master.protocol || 'wireguard') === 'wireguard'" text="Provider Accounts">
                        <button type="button" @click="showProviderAccountsModal = true">
                          <IdentificationIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <AppTooltip text="Edit Interface">
                        <button type="button" @click="handleEdit(cluster.master)">
                          <PencilIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <AppTooltip text="Migrate / Clone to another Agent">
                        <button type="button" @click="openMigrationDialog(cluster.master)">
                          <ArrowsRightLeftIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <AppTooltip text="Delete Interface">
                        <button type="button" class="del" @click="handleDelete(cluster.master)">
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
                      class="trow-twin hover:bg-surface-secondary transition-colors"
                    >
                      <!-- Connector cell with SVG elbow -->
                      <td style="width:30px" class="text-border-secondary align-top">
                        <TwinClusterConnector
                          :variant="twinIdx === cluster.twins.length - 1 ? 'elbow-last' : 'elbow-mid'"
                          class="text-border-secondary"
                        />
                      </td>
                      <!-- Name cell: elbow + protocol roundel + name + twin chip -->
                      <td>
                        <div class="if-name">
                          <span class="if-elbow">&#x2514;</span>
                          <span class="pround" style="width:30px;height:30px" :style="{ background: twin.protocol === 'wireguard' && twin.obfuscation_enabled ? 'rgba(99,102,241,.16)' : twin.protocol === 'wireguard' ? 'rgba(136,23,26,.14)' : twin.protocol === 'openvpn' ? 'rgba(234,126,32,.14)' : 'rgba(37,99,235,.14)' }">
                            <ProtocolLogo :protocol="twin.protocol === 'wireguard' && twin.obfuscation_enabled ? 'amneziawg' : twin.protocol" size="sm" />
                          </span>
                          <div class="if-nmeta">
                            <b>{{ twin.interface_name }}</b>
                            <TwinChipMenu v-if="twinFor(twin.protocol, twin.id)" :link="twinFor(twin.protocol, twin.id)"
                              @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                          </div>
                        </div>
                      </td>
                      <!-- Agent cell -->
                      <td class="ip">
                        {{ twin.agent_id }}
                      </td>
                      <!-- Role cell -->
                      <td>
                        <div class="role">
                          <component :is="getRoleIcon(twin)" class="sh" :class="getRoleIconColor(twin)" />
                          <span class="rb" :class="getRoleBadgeClass(twin)">
                            {{ getRoleDisplay(twin) }}
                          </span>
                        </div>
                      </td>
                      <!-- Port -->
                      <td class="ip">
                        {{ twin.listen_port }}
                      </td>
                      <!-- Connections -->
                      <td class="if-conn">
                        <b>{{ twin.connected_count || 0 }}</b> / {{ twin.connection_count || 0 }}
                      </td>
                      <!-- Status -->
                      <td>
                        <span :class="twin.status === 'active' ? 'st-active' : getStatusBadgeClass(twin.status)">{{ twin.status }}</span>
                      </td>
                      <!-- Autostart -->
                      <td class="px-6 py-4 whitespace-nowrap text-center">
                        <div class="flex items-center justify-center">
                          <AppSwitch
                            :model-value="twin.autostart"
                            @update:model-value="() => toggleAutostart(twin)"
                            :disabled="autostartLoading[`${twin.protocol}-${twin.id}`]"
                            size="md"
                          />
                        </div>
                      </td>
                      <!-- Actions (same set as master) -->
                      <td>
                        <div class="if-acts">
                          <AppTooltip text="Start Interface">
                            <button type="button" class="play" @click="handleStart(twin)" :disabled="twin.status === 'active'" :class="twin.status === 'active' ? 'cursor-not-allowed opacity-50' : ''">
                              <PlayIcon class="h-5 w-5" />
                            </button>
                          </AppTooltip>
                          <AppTooltip text="Stop Interface">
                            <button type="button" @click="handleStop(twin)" :disabled="twin.status === 'inactive'" :class="twin.status === 'inactive' ? 'cursor-not-allowed opacity-50' : ''">
                              <StopIcon class="h-5 w-5" />
                            </button>
                          </AppTooltip>
                          <AppTooltip text="Restart Interface">
                            <button type="button" @click="handleRestart(twin)">
                              <ArrowPathIcon class="h-5 w-5" />
                            </button>
                          </AppTooltip>
                          <AppTooltip text="Edit Interface">
                            <button type="button" @click="handleEdit(twin)">
                              <PencilIcon class="h-5 w-5" />
                            </button>
                          </AppTooltip>
                          <AppTooltip text="Delete Interface">
                            <button type="button" class="del" @click="handleDelete(twin)">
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
          <div class="flex items-center justify-between" style="padding:14px 18px;border-top:1px solid var(--line)">
            <p style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">
              Showing {{ ((currentPage - 1) * pageSize) + 1 }}&ndash;{{ Math.min(currentPage * pageSize, sortedInterfaces.length) }} of {{ sortedInterfaces.length }}
            </p>
            <div v-if="totalPages > 1" class="flex items-center" style="gap:10px">
              <button
                @click="currentPage = Math.max(1, currentPage - 1)"
                :disabled="currentPage <= 1"
                class="btn btn-ghost btn-sm"
                :class="{ 'opacity-40 cursor-not-allowed': currentPage <= 1 }"
                aria-label="Previous page" title="Previous page"
            ><ChevronLeftIcon class="h-4 w-4" /></button>
              <span style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">{{ currentPage }} / {{ totalPages }}</span>
              <button
                @click="currentPage = Math.min(totalPages, currentPage + 1)"
                :disabled="currentPage >= totalPages"
                class="btn btn-ghost btn-sm"
                :class="{ 'opacity-40 cursor-not-allowed': currentPage >= totalPages }"
                aria-label="Next page" title="Next page"
            ><ChevronRightIcon class="h-4 w-4" /></button>
            </div>
          </div>
      </div>

      <!-- Card View -->
      <div v-else-if="viewMode === 'cards' && sortedInterfaces.length > 0">
        <div class="if-cards">
        <!-- Outer loop over clusters; each cluster renders a master card then
             indented twin cards below it in the same grid flow. -->
        <template v-for="cluster in pagedClusters" :key="`cg-${cluster.key}`">
          <!-- Master card (or standalone) -->
            <div class="if-card">
            <!-- Use v-for with single-element array to alias cluster.master as 'iface'
                 so the existing card body can be reused verbatim. -->
            <template v-for="iface in [cluster.master]" :key="`cm-${iface.id}`">
            <!-- Collapse button for master with twins -->
            <button
              v-if="cluster.twins.length > 0"
              type="button"
              @click="toggleCollapsed(cluster.key)"
              :title="isCollapsed(cluster.key) ? 'Expand twins' : 'Collapse twins'"
              class="twinbadge"
              style="display:inline-flex;align-items:center;gap:4px;cursor:pointer;border:0"
            >
              <span v-if="cluster.isSiteToSite">{{ cluster.twins.length + 1 }} endpoints</span>
              <span v-else>{{ cluster.twins.length }} twin{{ cluster.twins.length === 1 ? '' : 's' }}</span>
              <ChevronDownIcon v-if="!isCollapsed(cluster.key)" class="h-3 w-3" />
              <ChevronUpIcon v-else class="h-3 w-3" />
            </button>
            <div class="flex flex-1 flex-col w-full items-center">
              <!-- Protocol roundel -->
              <div class="if-ring" :style="{ background: iface.protocol === 'wireguard' && iface.obfuscation_enabled ? 'rgba(99,102,241,.16)' : iface.protocol === 'wireguard' ? 'rgba(136,23,26,.14)' : iface.protocol === 'openvpn' ? 'rgba(234,126,32,.14)' : 'rgba(37,99,235,.14)' }">
                <ProtocolLogo :protocol="iface.protocol === 'wireguard' && iface.obfuscation_enabled ? 'amneziawg' : iface.protocol" size="lg" />
              </div>

              <!-- Interface Name -->
              <div class="nm">{{ iface.interface_name }}</div>
              <div v-if="twinFor(iface.protocol, iface.id)" class="mt-1 flex min-w-0 justify-center">
                <TwinChipMenu :link="twinFor(iface.protocol, iface.id)"
                  @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
              </div>

              <!-- Agent ID -->
              <div class="agent">
                <ServerIcon class="h-3 w-3" />
                {{ iface.agent_id }}
              </div>

              <!-- Protocol Tag -->
              <span class="ptag" :style="{
                color: iface.protocol === 'wireguard' && iface.obfuscation_enabled ? '#6366F1' : iface.protocol === 'wireguard' ? '#88171A' : iface.protocol === 'openvpn' ? '#EA7E20' : '#2563EB',
                background: iface.protocol === 'wireguard' && iface.obfuscation_enabled ? 'rgba(99,102,241,.16)' : iface.protocol === 'wireguard' ? 'rgba(136,23,26,.14)' : iface.protocol === 'openvpn' ? 'rgba(234,126,32,.14)' : 'rgba(37,99,235,.14)'
              }">
                {{ getInterfaceProtocolName(iface) }}
              </span>

              <!-- Status and Connections -->
              <div class="stat">
                <span :class="iface.status === 'active' ? 'a' : ''">{{ iface.status }}</span>
                <span class="c">
                  <UsersIcon class="h-3 w-3" />
                  {{ iface.connected_count || 0 }}/{{ iface.connection_count || 0 }}
                </span>
              </div>

              <!-- Autostart Toggle (Switch kept for behavior) -->
              <div class="auto">
                <span>Autostart</span>
                <AppSwitch
                  :model-value="iface.autostart"
                  @update:model-value="() => toggleAutostart(iface)"
                  :disabled="autostartLoading[`${iface.protocol}-${iface.id}`]"
                />
              </div>

              <!-- Role Badge with Icon -->
              <div class="role2">
                <component :is="getRoleIcon(iface)" class="h-4 w-4" :class="getRoleIconColor(iface)" />
                <span class="rb" :class="getRoleBadgeClass(iface)">
                  {{ getRoleDisplay(iface) }}
                </span>
              </div>

              <!-- Port -->
              <div v-if="iface.listen_port" class="port">Port: <b>{{ iface.listen_port }}</b></div>
            </div>

            <!-- Card Actions -->
            <div class="if-acts" style="margin-top:14px;width:100%;justify-content:center">
              <AppTooltip text="Start Interface">
                <button type="button" class="play" @click="handleStart(iface)" :disabled="iface.status === 'active'" :class="iface.status === 'active' ? 'cursor-not-allowed opacity-50' : ''">
                  <PlayIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </AppTooltip>
              <AppTooltip text="Stop Interface">
                <button type="button" @click="handleStop(iface)" :disabled="iface.status === 'inactive'" :class="iface.status === 'inactive' ? 'cursor-not-allowed opacity-50' : ''">
                  <StopIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </AppTooltip>
              <AppTooltip text="Restart Interface">
                <button type="button" @click="handleRestart(iface)">
                  <ArrowPathIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </AppTooltip>
              <AppTooltip text="Edit Interface">
                <button type="button" @click="handleEdit(iface)">
                  <PencilIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </AppTooltip>
              <AppTooltip text="Delete Interface">
                <button type="button" class="del" @click="handleDelete(iface)">
                  <TrashIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </AppTooltip>
            </div>
            </template><!-- end cluster.master alias template -->
          </div>

          <!-- Twin cards: dashed-border twin variant, shown when not collapsed -->
          <template v-if="cluster.twins.length > 0 && !isCollapsed(cluster.key)">
            <div
              v-for="twin in cluster.twins"
              :key="`card-twin-${twin.protocol}-${twin.id}`"
              class="if-card twin"
            >
              <div class="twinbadge">Digital Twin</div>
              <div class="flex flex-1 flex-col w-full items-center">
                <!-- Protocol roundel -->
                <div class="if-ring" :style="{ background: twin.protocol === 'wireguard' && twin.obfuscation_enabled ? 'rgba(99,102,241,.16)' : twin.protocol === 'wireguard' ? 'rgba(136,23,26,.14)' : twin.protocol === 'openvpn' ? 'rgba(234,126,32,.14)' : 'rgba(37,99,235,.14)' }">
                  <ProtocolLogo :protocol="twin.protocol === 'wireguard' && twin.obfuscation_enabled ? 'amneziawg' : twin.protocol" size="lg" />
                </div>
                <div class="nm">{{ twin.interface_name }}</div>
                <div v-if="twinFor(twin.protocol, twin.id)" class="mt-1 flex min-w-0 justify-center">
                  <TwinChipMenu :link="twinFor(twin.protocol, twin.id)"
                    @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                </div>
                <div class="agent">
                  <ServerIcon class="h-3 w-3" />
                  {{ twin.agent_id }}
                </div>
                <span class="ptag" :style="{
                  color: twin.protocol === 'wireguard' && twin.obfuscation_enabled ? '#6366F1' : twin.protocol === 'wireguard' ? '#88171A' : twin.protocol === 'openvpn' ? '#EA7E20' : '#2563EB',
                  background: twin.protocol === 'wireguard' && twin.obfuscation_enabled ? 'rgba(99,102,241,.16)' : twin.protocol === 'wireguard' ? 'rgba(136,23,26,.14)' : twin.protocol === 'openvpn' ? 'rgba(234,126,32,.14)' : 'rgba(37,99,235,.14)'
                }">
                  {{ getInterfaceProtocolName(twin) }}
                </span>
                <div class="stat">
                  <span :class="twin.status === 'active' ? 'a' : ''">{{ twin.status }}</span>
                  <span class="c">
                    <UsersIcon class="h-3 w-3" />
                    {{ twin.connected_count || 0 }}/{{ twin.connection_count || 0 }}
                  </span>
                </div>
                <div class="role2">
                  <component :is="getRoleIcon(twin)" class="h-4 w-4" :class="getRoleIconColor(twin)" />
                  <span class="rb" :class="getRoleBadgeClass(twin)">
                    {{ getRoleDisplay(twin) }}
                  </span>
                </div>
                <div v-if="twin.listen_port" class="port">Port: <b>{{ twin.listen_port }}</b></div>
              </div>
              <!-- Card Actions -->
              <div class="if-acts" style="margin-top:14px;width:100%;justify-content:center">
                <AppTooltip text="Start">
                  <button type="button" class="play" @click="handleStart(twin)" :disabled="twin.status === 'active'" :class="twin.status === 'active' ? 'cursor-not-allowed opacity-50' : ''">
                    <PlayIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </AppTooltip>
                <AppTooltip text="Stop">
                  <button type="button" @click="handleStop(twin)" :disabled="twin.status === 'inactive'" :class="twin.status === 'inactive' ? 'cursor-not-allowed opacity-50' : ''">
                    <StopIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </AppTooltip>
                <AppTooltip text="Edit">
                  <button type="button" @click="handleEdit(twin)">
                    <PencilIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </AppTooltip>
                <AppTooltip text="Delete">
                  <button type="button" class="del" @click="handleDelete(twin)">
                    <TrashIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </AppTooltip>
              </div>
            </div>
          </template>

        </template>
        </div><!-- .if-cards -->

        <!-- Pagination for Cards -->
        <div v-if="totalPages > 1" class="mt-6 flex items-center justify-center" style="gap:10px">
          <button
            @click="currentPage = Math.max(1, currentPage - 1)"
            :disabled="currentPage <= 1"
            class="btn btn-ghost btn-sm"
            :class="{ 'opacity-40 cursor-not-allowed': currentPage <= 1 }"
            aria-label="Previous page" title="Previous page"
          ><ChevronLeftIcon class="h-4 w-4" /></button>
          <span style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">{{ currentPage }} / {{ totalPages }}</span>
          <button
            @click="currentPage = Math.min(totalPages, currentPage + 1)"
            :disabled="currentPage >= totalPages"
            class="btn btn-ghost btn-sm"
            :class="{ 'opacity-40 cursor-not-allowed': currentPage >= totalPages }"
            aria-label="Next page" title="Next page"
          ><ChevronRightIcon class="h-4 w-4" /></button>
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

    <!-- Provider Server Catalog for overlay_providers -->
    <ProviderCatalogModal
      :is-open="showProviderCatalogModal"
      :interface-id="selectedProviderCatalogInterface?.id"
      @close="showProviderCatalogModal = false"
    />

    <!-- Provider accounts (read-only device lists) -->
    <ProviderAccountsModal
      :is-open="showProviderAccountsModal"
      @close="showProviderAccountsModal = false"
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

    <!-- OpenVPN Edit Modal. Both edit modals stay mounted and load data as
         soon as interface-data changes, so each one only gets the interface
         while it is the one open: otherwise editing a WireGuard interface
         made the IPsec modal ask for the PPK of an IPsec interface with the
         WireGuard interface's ID. -->
    <OpenVPNEditModal
      :open="showOpenVPNEditModal"
      :interface-data="showOpenVPNEditModal ? editingInterface : null"
      :existing-interfaces="allInterfaces"
      @close="showOpenVPNEditModal = false; editingInterface = null"
      @updated="fetchInterfaces"
    />

    <!-- IPSec Edit Modal -->
    <IPSecEditModal
      :open="showIPSecEditModal"
      :interface-data="showIPSecEditModal ? editingInterface : null"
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
              <DialogPanel class="dlg dlg--sm">
                <!-- ================= HEADER ================= -->
                <div class="dlg-head">
                  <span class="gi">
                    <ExclamationTriangleIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> VPN · DELETE INTERFACE <span class="br">]</span></span>
                    <DialogTitle as="h2">Delete Interface</DialogTitle>
                    <p class="sub">This stops the interface and removes it from the system. This action cannot be undone.</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="closeDeleteModal">
                    <XMarkIcon class="h-5 w-5" />
                  </button>
                </div>

                <!-- ================= BODY ================= -->
                <div class="dlg-body">
                  <p style="font-size:14px;color:var(--fg-2);line-height:1.5">
                    Are you sure you want to delete the interface
                    <span style="font-weight:600;color:var(--fg)">{{ interfaceToDelete?.interface_name }}</span>?
                    This will stop the interface and remove it from the system. This action cannot be undone.
                  </p>
                </div>

                <!-- ================= FOOTER ================= -->
                <div class="dlg-foot dlg-foot--end">
                  <button
                    type="button"
                    :disabled="deleteLoading"
                    @click="closeDeleteModal"
                    class="btn btn-ghost"
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    :disabled="deleteLoading"
                    @click="executeDeleteInterface"
                    class="btn btn-primary"
                  >
                    <span v-if="deleteLoading" class="flex items-center">
                      <svg class="animate-spin -ml-1 mr-2 h-4 w-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      Deleting...
                    </span>
                    <span v-else>Delete Interface</span>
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
import { ref, computed, onMounted, onUnmounted, watch, toRef } from 'vue'
import { useRouter } from 'vue-router'
import { useWebSocket } from '@/composables/useWebSocket.js'
import { Menu, MenuButton, MenuItems, MenuItem, TransitionRoot, TransitionChild, Dialog, DialogPanel, DialogTitle } from '@headlessui/vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import {
  GlobeAltIcon,
  CheckCircleIcon,
  XCircleIcon,
  MagnifyingGlassIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ChevronLeftIcon,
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
  ExclamationTriangleIcon,
  XMarkIcon,
  ServerStackIcon,
  IdentificationIcon
} from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import AmneziaWGIcon from '@/components/ui/AmneziaWGIcon.vue'
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'
import { listInterfaces, getInterfaceStats, startInterface, stopInterface, restartInterface, setInterfaceAutostart, deleteInterface } from '@/services/unifiedVpnApi'
import { useToast } from '@/composables/useToast'
import { apiRequest } from '@/config/api'
import InterfaceMigrationDialog from '@/components/migration/InterfaceMigrationDialog.vue'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import { useOfflineInterfaceDelete, isSiteOffline } from '@/composables/useOfflineInterfaceDelete'
import UnifiedAddInterfaceModal from '@/components/vpn/unified/UnifiedAddInterfaceModal.vue'
import AddTwinModal from '@/components/vpn/unified/AddTwinModal.vue'
import ExitPoolConfigModal from '@/components/overlay/ExitPoolConfigModal.vue'
import ProviderCatalogModal from '@/components/overlay/ProviderCatalogModal.vue'
import ProviderAccountsModal from '@/components/overlay/ProviderAccountsModal.vue'
import InterfaceRoleModeModal from '@/components/interfaces/InterfaceRoleModeModal.vue'
import OpenVPNEditModal from '@/components/vpn/openvpn/OpenVPNEditModal.vue'
import IPSecEditModal from '@/components/vpn/ipsec/IPSecEditModal.vue'
import TwinChipMenu from '@/components/vpn/unified/TwinChipMenu.vue'
import TwinClusterConnector from '@/components/vpn/unified/TwinClusterConnector.vue'
import { useTwinLinks, groupTwinsAdjacent } from '@/composables/useTwinLinks'
import { useClusterGrouping } from '@/composables/useClusterGrouping'
import { useS2SLinkPairs } from '@/composables/useS2SLinkPairs'
import { useStatCardFilter } from '@/composables/useStatCardFilter.js'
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
const showProviderCatalogModal = ref(false)
const showProviderAccountsModal = ref(false)
const selectedProviderCatalogInterface = ref(null)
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

// KPI cards drive the same filters as the toolbar dropdowns. The deep `filters`
// watcher below already rewinds pagination and refetches, so no onChange here.
const { statCard: statusCard } = useStatCardFilter(toRef(filters.value, 'status'))
const { statCard: protocolCard } = useStatCardFilter(toRef(filters.value, 'protocol'))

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
// Names used by more than one interface (compared without regard to case).
// New names are refused by the gateway; this lists those from before.
const duplicateNames = computed(() => {
  const seen = new Map()
  for (const iface of interfaces.value || []) {
    const name = iface.interface_name || iface.name
    if (!name) continue
    const key = name.toLowerCase()
    seen.set(key, { name: seen.get(key)?.name || name, count: (seen.get(key)?.count || 0) + 1 })
  }
  return [...seen.values()].filter((v) => v.count > 1).map((v) => v.name).sort()
})

const sortedInterfaces = computed(() => {
  let list = interfaces.value
  if (sortColumn.value && sortOrder.value) {
    list = [...interfaces.value].sort((a, b) => {
      let aVal = a[sortColumn.value]
      let bVal = b[sortColumn.value]

      if (aVal == null) aVal = ''
      if (bVal == null) bVal = ''

      // Natural-numeric compare so numbered interface names order correctly
      // (wgProviders2 < wgProviders10, not plain string order). Applies to any
      // string-valued column; purely numeric columns fall through below.
      if (typeof aVal === 'string' || typeof bVal === 'string') {
        const cmp = String(aVal).localeCompare(String(bVal), undefined, { numeric: true, sensitivity: 'base' })
        return sortOrder.value === 'asc' ? cmp : -cmp
      }

      if (aVal < bVal) return sortOrder.value === 'asc' ? -1 : 1
      if (aVal > bVal) return sortOrder.value === 'asc' ? 1 : -1
      return 0
    })
  }
  return groupTwinsAdjacent(list, twinFor, (i) => i.protocol)
})

// KPI card counts derive from the SAME filtered list the table/cards render
// (interfaces.value is server-filtered: the filters watcher re-fetches with
// protocol/status/role/search). This keeps the cards in sync with the list
// when a filter changes, instead of showing the unfiltered global stats
// endpoint (getInterfaceStats) which ignores filters. We reuse the row-level
// status/protocol semantics (iface.status === 'active', iface.protocol).
const filteredStats = computed(() => {
  const list = interfaces.value
  return {
    total: list.length,
    active: list.filter(i => i.status === 'active').length,
    wireguard: list.filter(i => i.protocol === 'wireguard').length,
    openvpn: list.filter(i => i.protocol === 'openvpn').length,
    ipsec: list.filter(i => i.protocol === 'ipsec').length
  }
})

// Cluster FIRST (over the full sorted list), then paginate the CLUSTERS. This
// keeps a twin master and its clones -- and both endpoints of a site-to-site
// tunnel -- in the same group even when they would straddle a page boundary
// (previously grouping only the paginated slice split them across pages).
const { s2sLinkOf, loadS2SLinks } = useS2SLinkPairs()
const { clusters: allClusters, isCollapsed, toggleCollapsed } = useClusterGrouping(
  sortedInterfaces,
  twinFor,
  (iface) => iface.protocol,
  { groupSiteToSite: true, s2sLinkOf }
)
const totalPages = computed(() => Math.max(1, Math.ceil(allClusters.value.length / pageSize.value)))
const pagedClusters = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return allClusters.value.slice(start, start + pageSize.value)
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
      page_size: 5000 // Fetch all for client-side sorting/pagination (system may hold thousands of interfaces)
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

const { confirmConsoleOnly } = useOfflineInterfaceDelete()

// The site is offline: the gateway refused the delete. Removing the interface
// from the console only is the admin's explicit choice.
const deleteFromConsoleOnly = async (iface) => {
  closeDeleteModal()
  if (!(await confirmConsoleOnly(iface.interface_name))) return
  try {
    await deleteInterface(iface.protocol, iface.id, { force: true })
    showToast(`Interface "${iface.interface_name}" removed from the console. It still runs on its site.`, 'warning')
    await fetchInterfaces()
    await fetchStats()
  } catch (err) {
    showToast(`Failed to delete interface "${iface.interface_name}": ${err.message}`, 'error')
  }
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
    if (isSiteOffline(err)) {
      await deleteFromConsoleOnly(iface)
      return
    }
    console.error('Failed to delete interface:', err)
    showToast(`Failed to delete interface "${iface.interface_name}": ${err.response?.data?.message || err.message}`, 'error')
    deleteLoading.value = false
  }
}

const openProviderCatalog = (iface) => {
  selectedProviderCatalogInterface.value = iface
  showProviderCatalogModal.value = true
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
  // result. For WireGuard, data is the form and the create call happens here;
  // for OpenVPN and IPsec the dialog already created the interface and data
  // is the gateway's answer. AddTwinModal emits
  // 'created' with NO payload -- its clone job already started
  // server-side, so there is nothing to create, only the refresh below.
  if (result && result.protocol && result.data) {
    const ifaceName = result?.data?.interface_name || 'interface'
    let createWarned = false

    try {
      if (result.protocol === 'wireguard') {
        const { createInterface } = await import('@/services/interfacesApi.js')
        await createInterface(result.data)
      } else if (result.protocol === 'openvpn' || result.protocol === 'ipsec') {
        // The OpenVPN and IPsec dialogs (wizard and expert) create the
        // interface themselves and pass on the gateway's answer. Creating it
        // here again sent a second request that failed with "Interface with
        // this name already exists", so the console reported an error for an
        // interface it had just created.
        if (result.data?.warning) {
          // Created, but not started or not enabled for boot.
          showToast(`Interface "${ifaceName}": ${result.data.warning}`, 'warning')
          createWarned = true
        }
      }
      if (!createWarned) showToast(`Interface "${ifaceName}" created successfully`, 'success')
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

// Live interface status/autostart updates via WebSocket. The gateway's live
// snapshot reconcile broadcasts interface_status_update whenever a WireGuard
// interface's status or autostart changes, so the list reflects reality
// without a manual refresh. Mirrors views/InterfacesView.vue.
const { on: onWebSocketMessage } = useWebSocket()
let unsubscribeInterfaceStatus = null

const handleInterfaceStatusUpdate = (data) => {
  if (!data || !data.interface_name) return
  // These updates are WireGuard-scoped; match by name + agent + protocol so a
  // same-named OpenVPN/IPSec interface is never touched.
  const iface = interfaces.value.find(
    i => i.interface_name === data.interface_name &&
         i.agent_id === data.agent_id &&
         i.protocol === 'wireguard'
  )
  if (!iface) return
  if (data.status !== undefined && data.status !== null) {
    iface.status = data.status
  }
  if (data.autostart !== undefined && data.autostart !== null) {
    iface.autostart = data.autostart
  }
}

// Lifecycle
onMounted(() => {
  fetchStats()
  loadS2SLinks()
  fetchInterfaces()
  fetchAgents()
  fetchWireGuardInterfaces()
  fetchOpenVPNInterfaces()
  fetchIPSecInterfaces()

  // WebSocket connection is managed globally by App.vue.
  unsubscribeInterfaceStatus = onWebSocketMessage('interface_status_update', handleInterfaceStatusUpdate)
})

onUnmounted(() => {
  if (unsubscribeInterfaceStatus) {
    unsubscribeInterfaceStatus()
    unsubscribeInterfaceStatus = null
  }
})
</script>

<template>
  <div class="min-h-screen">
    <!-- Modern Clean Header -->
    <div>
      <div>
        <div class="phead">
          <div>
            <span class="k">[ NETWORK INTERFACES ]</span>
            <h1>Network Interfaces</h1>
            <p class="sub">Manage WireGuard VPN interfaces and peer configurations</p>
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

    <div class="pb-8">
      <!-- KPI STRIP -->
      <div class="if-kpis">
        <!-- Total Interfaces -->
        <button type="button" class="if-kpi is-clickable" v-bind="statCard('all')">
          <div class="top">
            <span class="l">Total Interfaces</span>
            <div class="mk" style="background:rgba(0,205,171,.1)">
              <GlobeAltIcon style="width:20px;height:20px;color:var(--teal)" />
            </div>
          </div>
          <div class="v">{{ stats.total }}</div>
          <div class="d">All configured interfaces</div>
          <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
        </button>

        <!-- Active Interfaces -->
        <button type="button" class="if-kpi is-clickable" v-bind="statCard('active')">
          <div class="top">
            <span class="l">Active Interfaces</span>
            <div class="mk" style="background:rgba(0,205,171,.1)">
              <CheckCircleIcon style="width:20px;height:20px;color:var(--teal)" />
            </div>
          </div>
          <div class="v">{{ stats.active }}</div>
          <div class="d">Currently running</div>
          <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
        </button>

        <!-- Total Peers -->
        <div class="if-kpi">
          <div class="top">
            <span class="l">Total Peers</span>
            <div class="mk" style="background:rgba(136,23,26,.14)">
              <UsersIcon style="width:20px;height:20px;color:#88171A" />
            </div>
          </div>
          <div class="v">{{ stats.totalPeers }}</div>
          <div class="d">Across all interfaces</div>
          <div class="accent" style="background:linear-gradient(90deg,#88171A,transparent)"></div>
        </div>

        <!-- Connected Peers -->
        <div class="if-kpi">
          <div class="top">
            <span class="l">Connected Peers</span>
            <div class="mk" style="background:rgba(0,205,171,.1)">
              <SignalIcon style="width:20px;height:20px;color:var(--teal)" />
            </div>
          </div>
          <div class="v">{{ stats.connectedPeers }}</div>
          <div class="d">Active connections</div>
          <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
        </div>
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

        <!-- Agent Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="if-sel">
              {{ filters.agent !== 'all' ? filters.agent : 'All Agents' }}
              <ChevronDownIcon aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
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
            <MenuButton class="if-sel">
              {{ filters.role !== 'all' ? (wordTitle(filters.role)) : 'All Roles' }}
              <ChevronDownIcon aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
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
            <MenuButton class="if-sel">
              {{ filters.status !== 'all' ? wordTitle(filters.status) : 'All Status' }}
              <ChevronDownIcon aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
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
      <div v-else-if="viewMode === 'table' && filteredInterfaces.length > 0" class="if-table panel" style="margin:0">
        <div class="ph">
          <span class="hl"><span class="gi"><GlobeAltIcon /></span> Interfaces</span>
          <div class="flex items-center" style="gap:12px">
            <span style="font-size:11px;color:var(--fg-4);font-family:var(--mono)">{{ filteredInterfaces.length }} total</span>
          </div>
        </div>
        <!-- Top Pagination -->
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
                <th>
                  <button @click="sortBy('peer_count')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                    Connections
                    <span class="ml-1 flex-none">
                      <ChevronDownIcon v-if="sortColumn === 'peer_count' && sortOrder === 'desc'" class="h-4 w-4" />
                      <ChevronUpIcon v-else-if="sortColumn === 'peer_count' && sortOrder === 'asc'" class="h-4 w-4" />
                      <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th>
                  <button @click="sortBy('status')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                    Status
                    <span class="ml-1 flex-none">
                      <ChevronDownIcon v-if="sortColumn === 'status' && sortOrder === 'desc'" class="h-4 w-4" />
                      <ChevronUpIcon v-else-if="sortColumn === 'status' && sortOrder === 'asc'" class="h-4 w-4" />
                      <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th>Autostart</th>
                <th>
                  <button @click="sortBy('interface_mode')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                    Mode
                    <span class="ml-1 flex-none">
                      <ChevronDownIcon v-if="sortColumn === 'interface_mode' && sortOrder === 'desc'" class="h-4 w-4" />
                      <ChevronUpIcon v-else-if="sortColumn === 'interface_mode' && sortOrder === 'asc'" class="h-4 w-4" />
                      <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th style="text-align:right;white-space:nowrap;position:sticky;right:0;background:var(--card);z-index:2;box-shadow:-10px 0 10px -10px rgba(0,0,0,.18)">Actions</th>
              </tr>
            </thead>
            <tbody class="bg-surface divide-y divide-border">
              <template v-for="cluster in tableClusters" :key="cluster.key">

                <!-- MASTER ROW (or standalone) -->
                <tr
                  :class="[
                    'hover:bg-surface-secondary transition-colors',
                    cluster.twins.length > 0 ? 'border-b-0' : ''
                  ]"
                >
                  <!-- Expand toggle cell -->
                  <td style="width:30px">
                    <span v-if="cluster.twins.length > 0" class="if-name">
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
                      <span class="pround" style="width:34px;height:34px" :style="{ background: cluster.master.obfuscation_enabled ? 'rgba(99,102,241,.16)' : 'rgba(136,23,26,.14)' }">
                        <ProtocolLogo :protocol="cluster.master.obfuscation_enabled ? 'amneziawg' : 'wireguard'" size="md" />
                      </span>
                      <div class="if-nmeta">
                        <b>{{ cluster.master.interface_name }}</b>
                        <TwinChipMenu v-if="twinFor('wireguard', cluster.master.id)" :link="twinFor('wireguard', cluster.master.id)"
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
                    {{ cluster.master.listen_port || 'N/A' }}
                  </td>
                  <td class="if-conn">
                    <b>{{ cluster.master.connected_peers }}</b> / {{ cluster.master.peer_count }}
                  </td>
                  <td>
                    <span :class="cluster.master.status === 'active' ? 'st-active' : ''">
                      {{ cluster.master.status }}
                    </span>
                  </td>
                  <!-- Autostart Toggle -->
                  <td class="px-6 py-4 whitespace-nowrap text-center">
                    <div class="flex items-center justify-center">
                      <AppSwitch
                        :model-value="cluster.master.autostart"
                        @update:model-value="() => toggleAutostart(cluster.master)"
                        :disabled="autostartLoading[cluster.master.id]"
                        size="md"
                      />
                    </div>
                  </td>
                  <!-- Mode (WireGuard-specific) -->
                  <td>
                    <span class="rb" :class="getModeBadgeClass(cluster.master)">
                      {{ getModeDisplay(cluster.master) }}
                    </span>
                  </td>
                  <!-- Actions -->
                  <td style="white-space:nowrap;position:sticky;right:0;background:var(--card);z-index:1;box-shadow:-10px 0 10px -10px rgba(0,0,0,.18)">
                    <div class="if-acts">
                      <AppTooltip text="Start Interface">
                        <button type="button" class="play" @click="startInterface(cluster.master)" :disabled="cluster.master.status === 'active'" :class="cluster.master.status === 'active' ? 'cursor-not-allowed opacity-50' : ''">
                          <PlayIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <AppTooltip text="Stop Interface">
                        <button type="button" @click="stopInterface(cluster.master)" :disabled="cluster.master.status === 'inactive'" :class="cluster.master.status === 'inactive' ? 'cursor-not-allowed opacity-50' : ''">
                          <StopIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <AppTooltip text="Restart Interface">
                        <button type="button" @click="restartInterface(cluster.master)">
                          <ArrowPathIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <button v-if="cluster.master.interface_role === 'overlay_clients'" type="button" @click="viewInterfaceDetails(cluster.master)" title="Manage Exit Pool">
                        <EyeIcon class="h-5 w-5" />
                      </button>
                      <AppTooltip text="Edit Interface">
                        <button type="button" @click="openEditModal(cluster.master)">
                          <PencilIcon class="h-5 w-5" />
                        </button>
                      </AppTooltip>
                      <AppTooltip text="Delete Interface">
                        <button type="button" class="del" @click="confirmDeleteInterface(cluster.master)">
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
                    :key="`wg-twin-${twin.id}`"
                    class="trow-twin hover:bg-surface-secondary transition-colors"
                  >
                    <!-- Connector cell with SVG elbow -->
                    <td style="width:30px" class="text-border-secondary align-top">
                      <TwinClusterConnector
                        :variant="twinIdx === cluster.twins.length - 1 ? 'elbow-last' : 'elbow-mid'"
                        class="text-border-secondary"
                      />
                    </td>
                    <!-- Name cell -->
                    <td>
                      <div class="if-name">
                        <span class="if-elbow">&#x2514;</span>
                        <span class="pround" style="width:30px;height:30px" :style="{ background: twin.obfuscation_enabled ? 'rgba(99,102,241,.16)' : 'rgba(136,23,26,.14)' }">
                          <ProtocolLogo :protocol="twin.obfuscation_enabled ? 'amneziawg' : 'wireguard'" size="sm" />
                        </span>
                        <div class="if-nmeta">
                          <b>{{ twin.interface_name }}</b>
                          <TwinChipMenu v-if="twinFor('wireguard', twin.id)" :link="twinFor('wireguard', twin.id)"
                            @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                        </div>
                      </div>
                    </td>
                    <td class="ip">
                      {{ twin.agent_id }}
                    </td>
                    <td>
                      <div class="role">
                        <component :is="getRoleIcon(twin)" class="sh" :class="getRoleIconColor(twin)" />
                        <span class="rb" :class="getRoleBadgeClass(twin)">
                          {{ getRoleDisplay(twin) }}
                        </span>
                      </div>
                    </td>
                    <td class="ip">
                      {{ twin.listen_port || 'N/A' }}
                    </td>
                    <td class="if-conn">
                      <b>{{ twin.connected_peers }}</b> / {{ twin.peer_count }}
                    </td>
                    <td>
                      <span :class="twin.status === 'active' ? 'st-active' : ''">{{ twin.status }}</span>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-center">
                      <div class="flex items-center justify-center">
                        <AppSwitch
                          :model-value="twin.autostart"
                          @update:model-value="() => toggleAutostart(twin)"
                          :disabled="autostartLoading[twin.id]"
                          size="md"
                        />
                      </div>
                    </td>
                    <!-- Mode (WireGuard-specific) -->
                    <td>
                      <span class="rb" :class="getModeBadgeClass(twin)">{{ getModeDisplay(twin) }}</span>
                    </td>
                    <!-- Actions (same set as master) -->
                    <td style="white-space:nowrap;position:sticky;right:0;background:var(--card);z-index:1;box-shadow:-10px 0 10px -10px rgba(0,0,0,.18)">
                      <div class="if-acts">
                        <AppTooltip text="Start Interface">
                          <button type="button" class="play" @click="startInterface(twin)" :disabled="twin.status === 'active'" :class="twin.status === 'active' ? 'cursor-not-allowed opacity-50' : ''">
                            <PlayIcon class="h-5 w-5" />
                          </button>
                        </AppTooltip>
                        <AppTooltip text="Stop Interface">
                          <button type="button" @click="stopInterface(twin)" :disabled="twin.status === 'inactive'" :class="twin.status === 'inactive' ? 'cursor-not-allowed opacity-50' : ''">
                            <StopIcon class="h-5 w-5" />
                          </button>
                        </AppTooltip>
                        <AppTooltip text="Restart Interface">
                          <button type="button" @click="restartInterface(twin)">
                            <ArrowPathIcon class="h-5 w-5" />
                          </button>
                        </AppTooltip>
                        <AppTooltip text="Edit Interface">
                          <button type="button" @click="openEditModal(twin)">
                            <PencilIcon class="h-5 w-5" />
                          </button>
                        </AppTooltip>
                        <AppTooltip text="Delete Interface">
                          <button type="button" class="del" @click="confirmDeleteInterface(twin)">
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
      <div v-else-if="viewMode === 'cards' && filteredInterfaces.length > 0">
        <div class="if-cards">
        <!-- Outer loop over clusters; each cluster renders a master card then
             indented twin cards below it in the same grid flow. -->
        <template v-for="cluster in tableClusters" :key="`cg-${cluster.key}`">
          <!-- Master card (or standalone) -->
          <div class="if-card">
            <!-- Alias cluster.master as 'iface' so the card body reads cleanly. -->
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
              <div class="if-ring" :style="{ background: iface.obfuscation_enabled ? 'rgba(99,102,241,.16)' : 'rgba(136,23,26,.14)' }">
                <ProtocolLogo :protocol="iface.obfuscation_enabled ? 'amneziawg' : 'wireguard'" size="lg" />
              </div>

              <!-- Interface Name -->
              <div class="nm">{{ iface.interface_name }}</div>
              <div v-if="twinFor('wireguard', iface.id)" class="mt-1 flex min-w-0 justify-center">
                <TwinChipMenu :link="twinFor('wireguard', iface.id)"
                  @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
              </div>

              <!-- Agent ID -->
              <div class="agent">
                <ServerIcon class="h-3 w-3" />
                {{ iface.agent_id }}
              </div>

              <!-- Protocol Tag -->
              <span class="ptag" :style="{
                color: iface.obfuscation_enabled ? '#6366F1' : '#88171A',
                background: iface.obfuscation_enabled ? 'rgba(99,102,241,.16)' : 'rgba(136,23,26,.14)'
              }">
                {{ iface.obfuscation_enabled ? 'AmneziaWG' : 'WireGuard' }}
              </span>

              <!-- Status and Connections -->
              <div class="stat">
                <span :class="iface.status === 'active' ? 'a' : ''">{{ iface.status }}</span>
                <span class="c">
                  <UsersIcon class="h-3 w-3" />
                  {{ iface.connected_peers || 0 }}/{{ iface.peer_count || 0 }}
                </span>
              </div>

              <!-- Autostart Toggle -->
              <div class="auto">
                <span>Autostart</span>
                <AppSwitch
                  :model-value="iface.autostart"
                  @update:model-value="() => toggleAutostart(iface)"
                  :disabled="autostartLoading[iface.id]"
                />
              </div>

              <!-- Role Badge with Icon -->
              <div class="role2">
                <component :is="getRoleIcon(iface)" class="h-4 w-4" :class="getRoleIconColor(iface)" />
                <span class="rb" :class="getRoleBadgeClass(iface)">
                  {{ getRoleDisplay(iface) }}
                </span>
              </div>

              <!-- Address + Port -->
              <div class="port">
                <span class="font-mono">{{ iface.address && iface.address.length > 0 ? iface.address[0] : 'N/A' }}</span>
                <template v-if="iface.listen_port"> · Port: <b>{{ iface.listen_port }}</b></template>
              </div>
            </div>

            <!-- Card Actions -->
            <div class="if-acts" style="margin-top:14px;width:100%;justify-content:center">
              <AppTooltip text="Start Interface">
                <button type="button" class="play" @click="startInterface(iface)" :disabled="iface.status === 'active'" :class="iface.status === 'active' ? 'cursor-not-allowed opacity-50' : ''">
                  <PlayIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </AppTooltip>
              <AppTooltip text="Stop Interface">
                <button type="button" @click="stopInterface(iface)" :disabled="iface.status === 'inactive'" :class="iface.status === 'inactive' ? 'cursor-not-allowed opacity-50' : ''">
                  <StopIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </AppTooltip>
              <AppTooltip text="Restart Interface">
                <button type="button" @click="restartInterface(iface)">
                  <ArrowPathIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </AppTooltip>
              <AppTooltip text="Edit Interface">
                <button type="button" @click="openEditModal(iface)">
                  <PencilIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </AppTooltip>
              <AppTooltip text="Delete Interface">
                <button type="button" class="del" @click="confirmDeleteInterface(iface)">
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
              :key="`wg-card-twin-${twin.id}`"
              class="if-card twin"
            >
              <div class="twinbadge">Digital Twin</div>
              <div class="flex flex-1 flex-col w-full items-center">
                <div class="if-ring" :style="{ background: twin.obfuscation_enabled ? 'rgba(99,102,241,.16)' : 'rgba(136,23,26,.14)' }">
                  <ProtocolLogo :protocol="twin.obfuscation_enabled ? 'amneziawg' : 'wireguard'" size="lg" />
                </div>
                <div class="nm">{{ twin.interface_name }}</div>
                <div v-if="twinFor('wireguard', twin.id)" class="mt-1 flex min-w-0 justify-center">
                  <TwinChipMenu :link="twinFor('wireguard', twin.id)"
                    @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                </div>
                <div class="agent">
                  <ServerIcon class="h-3 w-3" />
                  {{ twin.agent_id }}
                </div>
                <span class="ptag" :style="{
                  color: twin.obfuscation_enabled ? '#6366F1' : '#88171A',
                  background: twin.obfuscation_enabled ? 'rgba(99,102,241,.16)' : 'rgba(136,23,26,.14)'
                }">
                  {{ twin.obfuscation_enabled ? 'AmneziaWG' : 'WireGuard' }}
                </span>
                <div class="stat">
                  <span :class="twin.status === 'active' ? 'a' : ''">{{ twin.status }}</span>
                  <span class="c">
                    <UsersIcon class="h-3 w-3" />
                    {{ twin.connected_peers || 0 }}/{{ twin.peer_count || 0 }}
                  </span>
                </div>
                <div class="auto">
                  <span>Autostart</span>
                  <AppSwitch
                    :model-value="twin.autostart"
                    @update:model-value="() => toggleAutostart(twin)"
                    :disabled="autostartLoading[twin.id]"
                  />
                </div>
                <div class="role2">
                  <component :is="getRoleIcon(twin)" class="h-4 w-4" :class="getRoleIconColor(twin)" />
                  <span class="rb" :class="getRoleBadgeClass(twin)">
                    {{ getRoleDisplay(twin) }}
                  </span>
                </div>
                <div class="port">
                  <span class="font-mono">{{ twin.address && twin.address.length > 0 ? twin.address[0] : 'N/A' }}</span>
                  <template v-if="twin.listen_port"> · Port: <b>{{ twin.listen_port }}</b></template>
                </div>
              </div>
              <!-- Card Actions -->
              <div class="if-acts" style="margin-top:14px;width:100%;justify-content:center">
                <AppTooltip text="Start Interface">
                  <button type="button" class="play" @click="startInterface(twin)" :disabled="twin.status === 'active'" :class="twin.status === 'active' ? 'cursor-not-allowed opacity-50' : ''">
                    <PlayIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </AppTooltip>
                <AppTooltip text="Stop Interface">
                  <button type="button" @click="stopInterface(twin)" :disabled="twin.status === 'inactive'" :class="twin.status === 'inactive' ? 'cursor-not-allowed opacity-50' : ''">
                    <StopIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </AppTooltip>
                <AppTooltip text="Restart Interface">
                  <button type="button" @click="restartInterface(twin)">
                    <ArrowPathIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </AppTooltip>
                <AppTooltip text="Edit Interface">
                  <button type="button" @click="openEditModal(twin)">
                    <PencilIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </AppTooltip>
                <AppTooltip text="Delete Interface">
                  <button type="button" class="del" @click="confirmDeleteInterface(twin)">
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
            <DialogPanel class="dlg dlg--sm">
              <!-- ================= HEADER ================= -->
              <div class="dlg-head">
                <span class="gi">
                  <TrashIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> DELETE INTERFACE <span class="br">]</span></span>
                  <DialogTitle as="h3">Delete Interface</DialogTitle>
                </div>
                <button type="button" class="x" aria-label="Close" @click="cancelDelete">
                  <XMarkIcon class="h-5 w-5" />
                </button>
              </div>

              <!-- ================= BODY ================= -->
              <div class="dlg-body">
                <p v-if="!forceDeleteMode" class="text-sm" style="color:var(--fg-2);line-height:1.55">
                  Are you sure you want to delete the interface <strong style="color:var(--fg)">{{ interfaceToDelete?.interface_name }}</strong>?
                  This will also remove it physically from the VPN server. This action cannot be undone.
                </p>
                <!-- Force delete mode -->
                <div v-else class="space-y-3">
                  <div class="rounded-md p-3" style="background:rgba(239,68,68,.08);border:1px solid var(--line)">
                    <p class="text-sm" style="color:var(--fg-2)">
                      {{ deleteErrorMessage }}
                    </p>
                  </div>
                  <p class="text-sm" style="color:var(--fg-2);line-height:1.55">
                    Do you want to <strong class="text-error-600 dark:text-error-400">force delete</strong> the interface
                    <strong style="color:var(--fg)">{{ interfaceToDelete?.interface_name }}</strong>
                    from the database only? The config file on the server may need to be removed manually.
                  </p>
                </div>
              </div>

              <!-- ================= FOOTER ================= -->
              <div class="dlg-foot dlg-foot--end">
                <button
                  type="button"
                  :disabled="deleting"
                  @click="cancelDelete"
                  class="btn btn-ghost"
                >
                  Cancel
                </button>
                <!-- Normal delete button -->
                <button
                  v-if="!forceDeleteMode"
                  type="button"
                  :disabled="deleting"
                  @click="deleteInterface(false)"
                  class="btn btn-primary"
                  style="background:#ef4444;color:#fff;box-shadow:0 10px 24px -10px rgba(239,68,68,.6)"
                >
                  {{ deleting ? 'Deleting...' : 'Delete' }}
                </button>
                <!-- Force delete button -->
                <button
                  v-else
                  type="button"
                  :disabled="deleting"
                  @click="deleteInterface(true)"
                  class="btn btn-primary"
                  style="background:#ef4444;color:#fff;box-shadow:0 10px 24px -10px rgba(239,68,68,.6)"
                >
                  {{ deleting ? 'Deleting...' : 'Force Delete from Database' }}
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
            <DialogPanel class="dlg dlg--sm">
              <!-- ================= HEADER ================= -->
              <div class="dlg-head">
                <span class="gi">
                  <ExclamationTriangleIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> CANNOT DELETE <span class="br">]</span></span>
                  <DialogTitle as="h3">Cannot Delete Interface</DialogTitle>
                </div>
                <button type="button" class="x" aria-label="Close" @click="closeDeleteBlockedModal">
                  <XMarkIcon class="h-5 w-5" />
                </button>
              </div>

              <!-- ================= BODY ================= -->
              <div class="dlg-body">
                <p class="text-sm" style="color:var(--fg-2);line-height:1.55">
                  The interface <strong style="color:var(--fg)">{{ interfaceToDelete?.interface_name }}</strong>
                  cannot be deleted because it has
                  <strong style="color:var(--fg)">{{ blockedInterfacePeerCount }} {{ blockedInterfacePeerCount === 1 ? 'peer' : 'peers' }}</strong>
                  configured.
                </p>
                <p class="mt-3 text-sm" style="color:var(--fg-2);line-height:1.55">
                  Please remove all peers from this interface before attempting to delete it.
                </p>
              </div>

              <!-- ================= FOOTER ================= -->
              <div class="dlg-foot dlg-foot--end">
                <button
                  type="button"
                  @click="closeDeleteBlockedModal"
                  class="btn btn-primary"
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
import { tr, wordTitle } from '@/i18n'
import { ref, computed, toRef, watch, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { apiRequest } from '@/config/api.js'
import { buildWireGuardEditData } from '@/utils/wireguardEditData'
import { useWebSocket } from '@/composables/useWebSocket.js'
import { useToast } from '@/composables/useToast.js'
import { Menu, MenuButton, MenuItem, MenuItems, Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import {
  GlobeAltIcon,
  CheckCircleIcon,
  UsersIcon,
  SignalIcon,
  PlusIcon,
  ArrowPathIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ServerIcon,
  ComputerDesktopIcon,
  XCircleIcon,
  PlayIcon,
  StopIcon,
  PencilIcon,
  TrashIcon,
  EyeIcon,
  ArrowsRightLeftIcon,
  ShareIcon,
  MapIcon,
  CircleStackIcon,
  CubeTransparentIcon,
  ShieldCheckIcon,
  ExclamationTriangleIcon,
  XMarkIcon,
} from '@heroicons/vue/24/outline'
import InterfaceSetupWizard from '@/components/interfaces/InterfaceSetupWizard.vue'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import InterfaceRoleModeModal from '@/components/interfaces/InterfaceRoleModeModal.vue'
import MassDeleteIndicator from '@/components/ui/MassDeleteIndicator.vue'
import ExitPoolConfigModal from '@/components/overlay/ExitPoolConfigModal.vue'
import TwinChipMenu from '@/components/vpn/unified/TwinChipMenu.vue'
import TwinClusterConnector from '@/components/vpn/unified/TwinClusterConnector.vue'
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'
import { useTwinLinks, groupTwinsAdjacent } from '@/composables/useTwinLinks'
import { useClusterGrouping } from '@/composables/useClusterGrouping'
import { useS2SLinkPairs } from '@/composables/useS2SLinkPairs'
import { useStatCardFilter } from '@/composables/useStatCardFilter.js'
import { isSiteOffline } from '@/composables/useOfflineInterfaceDelete'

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
  obfuscation_enabled?: boolean
}

// Interface type configuration (can be modified later)
const interfaceTypes = [
  { value: 'server', label: tr('Server'), icon: ServerIcon, color: 'blue' },
  { value: 'client', label: tr('Client'), icon: ComputerDesktopIcon, color: 'green' },
  { value: 'routing', label: tr('Routing'), icon: ArrowPathIcon, color: 'purple' }
]

const router = useRouter()

// Digital-twin link overlay + pill handlers. The twin-pair connector
// pill emits fully-resolved payloads keyed by the clone interface id.
const { refresh: refreshTwinLinks, twinFor } = useTwinLinks()

const openTwinGap = ({ protocol, parentId, cloneId }: any) => {
  const query: Record<string, any> = {}
  if (protocol) query.protocol = protocol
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
    showToast(tr('Autosync {0} for this twin', [next ? tr('enabled') : tr('disabled')]), 'success')
    await refreshTwinLinks()
  } catch (e: any) {
    showToast(e?.message || tr('Failed to change autosync'), 'error')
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
    showToast(tr('Twin unlinked — clone released and kept intact'), 'success')
    await refreshTwinLinks()
  } catch (e: any) {
    showToast(e?.message || tr('Failed to unlink twin'), 'error')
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
const sortColumn = ref<string>('interface_name')
const sortOrder = ref<'asc' | 'desc'>('asc')

// Pagination
const pageSize = ref(20)
const currentPage = ref(1)

// Filters
const filters = ref({
  agent: 'all',
  role: 'all',
  status: 'all',
  search: ''
})

// KPI cards drive the same status filter as the toolbar dropdown. Both the table
// and the card view render tableClusters (derived from filteredInterfaces), so
// setting the filter covers whichever view mode is active. A filtered list can
// be shorter than the current page, so rewind pagination.
const { statCard } = useStatCardFilter(toRef(filters.value, 'status'), {
  allValue: 'all',
  onChange: () => { currentPage.value = 1 }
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
  return Array.from(fromInterfaces).sort((a, b) =>
    String(a).localeCompare(String(b), undefined, { sensitivity: 'base', numeric: true }))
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

// Computed: Sorted and filtered interfaces (natural-numeric sort for interface_name)
const sortedInterfaces = computed(() => {
  let sorted = [...filteredInterfaces.value]

  sorted.sort((a: any, b: any) => {
    const aVal = a[sortColumn.value]
    const bVal = b[sortColumn.value]

    if (aVal === null || aVal === undefined) return 1
    if (bVal === null || bVal === undefined) return -1

    if (sortColumn.value === 'interface_name') {
      // Natural-numeric: wgProviders2 < wgProviders10
      const cmp = String(aVal).localeCompare(String(bVal), undefined, { numeric: true, sensitivity: 'base' })
      return sortOrder.value === 'asc' ? cmp : -cmp
    }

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

  return groupTwinsAdjacent(sorted, twinFor, () => 'wireguard')
})

// Pagination — computed from sortedInterfaces
// Cluster FIRST (over the full sorted list), then paginate the CLUSTERS, so a
// twin master + clones, and both endpoints of a site-to-site tunnel, stay in
// one group even across a page boundary (previously grouping only the paginated
// slice split them across pages).
const { s2sLinkOf, loadS2SLinks } = useS2SLinkPairs()
const { clusters: allClusters, isCollapsed, toggleCollapsed } = useClusterGrouping(
  sortedInterfaces,
  twinFor,
  () => 'wireguard',
  { groupSiteToSite: true, s2sLinkOf }
)
const totalPages = computed(() => Math.max(1, Math.ceil(allClusters.value.length / pageSize.value)))
const tableClusters = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return allClusters.value.slice(start, start + pageSize.value)
})

// Computed: Statistics
const stats = computed(() => {
  // KPI cards count the SAME array the rows render (filteredInterfaces),
  // so changing a filter (agent/role/status/search) updates the cards too.
  // filteredInterfaces already excludes overlay peer interfaces.
  const visibleInterfaces = filteredInterfaces.value
  return {
    total: visibleInterfaces.length,
    active: visibleInterfaces.filter(i => i.status === 'active').length,
    totalPeers: visibleInterfaces.reduce((sum, i) => sum + i.peer_count, 0),
    connectedPeers: visibleInterfaces.reduce((sum, i) => sum + i.connected_peers, 0)
  }
})

// Sort function
const sortBy = (column: string) => {
  currentPage.value = 1
  if (sortColumn.value === column) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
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
  if (!name.trim()) return tr('Interface name is required')
  if (!/^[a-zA-Z0-9_-]+$/.test(name)) return tr('Only alphanumeric characters, hyphens and underscores allowed')
  if (name.length > 15) return tr('Interface name must be 15 characters or less')
  return ''
}

const validateIPv4 = (ip: string): string => {
  if (!ip.trim()) return '' // Optional field
  // IPv4 with CIDR notation: xxx.xxx.xxx.xxx/xx
  const ipv4Regex = /^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\/(?:[0-9]|[1-2][0-9]|3[0-2])$/
  if (!ipv4Regex.test(ip.trim())) return tr('Invalid IPv4 address with CIDR (e.g., 10.8.0.1/24)')
  return ''
}

const validateIPv6 = (ip: string): string => {
  if (!ip.trim()) return '' // Optional field
  // Basic IPv6 with CIDR notation validation
  const ipv6Regex = /^([0-9a-fA-F]{0,4}:){2,7}[0-9a-fA-F]{0,4}\/(?:[0-9]|[1-9][0-9]|1[0-1][0-9]|12[0-8])$/
  if (!ipv6Regex.test(ip.trim())) return tr('Invalid IPv6 address with CIDR (e.g., fd00::1/64)')
  return ''
}

const validatePort = (port: number | null): string => {
  if (port === null || port === undefined) return '' // Optional field
  if (port < 1 || port > 65535) return tr('Port must be between 1 and 65535')
  return ''
}

const validateMTU = (mtu: number): string => {
  if (mtu < 1280 || mtu > 9000) return tr('MTU must be between 1280 and 9000')
  return ''
}

const validateDNS = (dns: string): string => {
  if (!dns.trim()) return '' // Optional field
  const dnsServers = dns.split(',').map(s => s.trim()).filter(s => s)
  const ipv4Regex = /^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$/
  const ipv6Regex = /^([0-9a-fA-F]{0,4}:){2,7}[0-9a-fA-F]{0,4}$/

  for (const server of dnsServers) {
    if (!ipv4Regex.test(server) && !ipv6Regex.test(server)) {
      return tr('Invalid DNS server: {0}', [server])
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
    validationErrors.value.ipv4Address = tr('At least one IP address (IPv4 or IPv6) is required')
    validationErrors.value.ipv6Address = tr('At least one IP address (IPv4 or IPv6) is required')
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

// Open Expert Modal for editing existing interface. Loads the detail record
// (obfuscation, description, autostart, hooks, overlay) and maps it with the
// same helper as the unified page; a reduced list row would make the modal
// save an AmneziaWG interface as plain WireGuard.
const openEditModal = async (iface: WireGuardInterface) => {
  try {
    const detailed = await apiRequest(`/api/v1/interfaces/${iface.id}`)
    editingInterface.value = { ...iface, ...detailed }
    expertModalInitialData.value = buildWireGuardEditData(detailed, iface)
    expertModeOpen.value = true
  } catch (err) {
    console.error('Failed to load interface for editing:', err)
    editingInterface.value = null
    showToast(tr('Could not load "{0}" for editing. Please try again.', [iface.interface_name]), 'error')
  }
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
    showToast(tr('Interface created successfully'), 'success')

    // Reload interfaces
    await loadInterfaces()
  } catch (err: any) {
    console.error('Failed to create interface:', err)
    showToast(tr('Failed to create interface: {0}', [err.message || tr('Unknown error')]), 'error')
  }
}

// Handle expert mode submission (create or update)
const handleExpertModeSubmit = async (config: any) => {
  expertModeOpen.value = false

  try {
    // Import the interfacesApi
    const { createInterface, updateInterface, renameInterfaceIfChanged } = await import('@/services/interfacesApi.js')

    // Check if we're editing an existing interface
    if (editingInterface.value) {
      // Update existing interface
      // A changed name is a rename on the site first; the update keeps names.
      await renameInterfaceIfChanged(editingInterface.value.id, editingInterface.value.interface_name, config.interface_name)
      await updateInterface(editingInterface.value.id, config)
      showToast(tr('Interface updated successfully'), 'success')
      editingInterface.value = null
    } else {
      // Create new interface
      await createInterface(config)
      showToast(tr('Interface created successfully'), 'success')
    }

    // Reset initial data
    expertModalInitialData.value = {}

    // Reload interfaces
    await loadInterfaces()
  } catch (err: any) {
    console.error('Failed to save interface:', err)
    showToast(tr('Failed to save interface: {0}', [err.message || tr('Unknown error')]), 'error')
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
      // Update existing interface (a changed name is renamed on the site first)
      const { renameInterfaceIfChanged } = await import('@/services/interfacesApi.js')
      await renameInterfaceIfChanged(editingInterface.value!.id, editingInterface.value!.interface_name, payload.interface_name)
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
    showToast(modalMode.value === 'add'
      ? tr('Failed to add interface: {0}', [err.message || tr('Unknown error')])
      : tr('Failed to edit interface: {0}', [err.message || tr('Unknown error')]), 'error')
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
    showToast(tr('Interface {0} started successfully', [iface.interface_name]), 'success')
  } catch (err: any) {
    console.error('Failed to start interface:', err)
    showToast(tr('Failed to start {0}: {1}', [iface.interface_name, err.message || tr('Unknown error')]), 'error')
  }
}

const stopInterface = async (iface: WireGuardInterface) => {
  if (iface.status === 'inactive') return

  try {
    await apiRequest(`/api/v1/interfaces/${iface.id}/stop`, {
      method: 'POST'
    })
    await loadInterfaces()
    showToast(tr('Interface {0} stopped successfully', [iface.interface_name]), 'success')
  } catch (err: any) {
    console.error('Failed to stop interface:', err)
    showToast(tr('Failed to stop {0}: {1}', [iface.interface_name, err.message || tr('Unknown error')]), 'error')
  }
}

const restartInterface = async (iface: WireGuardInterface) => {
  try {
    await apiRequest(`/api/v1/interfaces/${iface.id}/restart`, {
      method: 'POST'
    })
    await loadInterfaces()
    showToast(tr('Interface {0} restarted successfully', [iface.interface_name]), 'success')
  } catch (err: any) {
    console.error('Failed to restart interface:', err)
    showToast(tr('Failed to restart {0}: {1}', [iface.interface_name, err.message || tr('Unknown error')]), 'error')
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

    const roleText = iface.interface_role === 'overlay_providers' ? tr('namespace peers') : tr('interface')
    showToast(
      tr('Autostart {0} for {1} {2}', [newAutostart ? tr('enabled') : tr('disabled'), iface.interface_name, roleText]),
      'success'
    )
  } catch (err: any) {
    console.error('Failed to toggle autostart:', err)
    showToast(tr('Failed to toggle autostart: {0}', [err.message || tr('Unknown error')]), 'error')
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
    showToast(tr('Interface {0} deleted successfully', [interfaceToDelete.value.interface_name]), 'success')
    deleteConfirmOpen.value = false
    interfaceToDelete.value = null
    forceDeleteMode.value = false
  } catch (err: any) {
    console.error('Failed to delete interface:', err)
    const errorMsg = err.message || tr('Unknown error')
    deleteErrorMessage.value = errorMsg
    // If error suggests using force, enable force mode
    if (isSiteOffline(err) || errorMsg.includes('force=true') || errorMsg.includes('Agent not found') || errorMsg.includes('not connected')) {
      forceDeleteMode.value = true
    } else {
      showToast(tr('Failed to delete interface: {0}', [errorMsg]), 'error')
    }
  } finally {
    deleting.value = false
  }
}

const handleWhitelistUpdated = () => {
  showToast(tr('Whitelist/blacklist updated successfully'), 'success')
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
    error.value = err.message || tr('Failed to load interfaces')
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
      server: tr('VPN Server listening for client connections. NAT enabled for internet routing.'),
      client: tr('VPN Client connecting to remote server. NAT enabled for internet access.'),
      hybrid: tr('VPN Server accepting connections and connecting to peers. NAT enabled for internet routing.')
    },
    routing: {
      server: tr('Site-to-site router listening for connections. No NAT - preserves source IPs.'),
      client: tr('Site-to-site router connecting to remote site. No NAT - transparent routing.'),
      hybrid: tr('Site-to-site router with bidirectional connectivity. No NAT - network bridging.')
    },
    overlay: {
      server: tr('Mesh node listening for peer connections. No NAT - pure peer forwarding.'),
      client: tr('Mesh exit node connecting to peers. NAT enabled as internet gateway.'),
      hybrid: tr('Mesh node with full connectivity. No NAT - equal peer in network.')
    }
  }

  return combinations[role]?.[mode] || tr('Select role and mode combination for description')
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
    return tr('Overlay\nProviders')
  }
  if (role.toLowerCase() === 'overlay_clients') {
    return tr('Overlay\nClients')
  }
  return wordTitle(role)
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
  return wordTitle(mode)
}

// Lifecycle hooks
let unsubscribeWebSocket: (() => void) | null = null

// Reset to page 1 whenever filters change so stale page offsets don't show blank pages
watch(filters, () => { currentPage.value = 1 }, { deep: true })

// Auto-refresh interval (30 seconds)
const AUTO_REFRESH_INTERVAL = 30000
let refreshIntervalId: ReturnType<typeof setInterval> | null = null

onMounted(async () => {
  loadS2SLinks()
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

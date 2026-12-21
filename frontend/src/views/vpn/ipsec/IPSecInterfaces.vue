<template>
  <div class="min-h-screen">
    <!-- Header -->
    <div>
      <div>
        <div class="phead">
          <div>
            <span class="k">[ IPSEC · IKEV2 INTERFACES ]</span>
            <h1>IPSec/IKEv2 Interfaces</h1>
            <p class="sub">Manage IPSec VPN interfaces with strongSwan</p>
          </div>
          <div class="flex items-center space-x-3">
            <span class="dx-live"><span class="pdot"></span> Live</span>
            <Menu as="div" class="relative inline-block text-left">
              <MenuButton class="btn btn-primary btn-sm">
                <PlusIcon class="h-4 w-4" aria-hidden="true" />
                Create Interface
                <ChevronDownIcon class="h-4 w-4" aria-hidden="true" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md card shadow-lg ring-1 ring-black/5 dark:ring-white/10 focus:outline-none">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <router-link
                        to="/vpn/ipsec/interfaces/add"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-4 py-2 text-sm text-text']"
                      >
                        <ShieldCheckIcon class="mr-3 h-5 w-5 text-text-secondary" />
                        <div class="flex flex-col items-start">
                          <span class="font-medium">Road Warrior</span>
                          <span class="text-xs text-text-secondary">Remote access VPN</span>
                        </div>
                      </router-link>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <router-link
                        to="/vpn/ipsec/interfaces/add?type=site_to_site"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-4 py-2 text-sm text-text']"
                      >
                        <ArrowsRightLeftIcon class="mr-3 h-5 w-5 text-text-secondary" />
                        <div class="flex flex-col items-start">
                          <span class="font-medium">Site-to-Site</span>
                          <span class="text-xs text-text-secondary">Network interconnection</span>
                        </div>
                      </router-link>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <router-link
                        to="/vpn/ipsec/interfaces/add?type=overlay_exit"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-4 py-2 text-sm text-text']"
                      >
                        <GlobeAltIcon class="mr-3 h-5 w-5 text-text-secondary" />
                        <div class="flex flex-col items-start">
                          <span class="font-medium">Overlay Exit</span>
                          <span class="text-xs text-text-secondary">Exit node configuration</span>
                        </div>
                      </router-link>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        type="button"
                        @click="showAddTwinModal = true"
                        :class="[active ? 'bg-surface-tertiary' : '', 'flex items-center w-full px-4 py-2 text-sm text-text']"
                      >
                        <ArrowsRightLeftIcon class="mr-3 h-5 w-5 text-text-secondary" />
                        <div class="flex flex-col items-start">
                          <span class="font-medium">Digital Twin</span>
                          <span class="text-xs text-text-secondary">Clone an interface to another agent</span>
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
      <!-- KPI STRIP. The two status cards own one filters.status value each;
           clicking filters the list below, clicking the active card clears back
           to all. The connection/client cards are sums over interfaces, not a
           row subset, so they stay plain. -->
      <div class="if-kpis">
        <!-- Total Interfaces -->
        <button type="button" class="if-kpi is-clickable" v-bind="statCard('all')">
          <div class="top">
            <span class="l">Total Interfaces</span>
            <div class="mk" style="background:rgba(37,99,235,.14)">
              <ProtocolLogo protocol="ipsec" size="md" />
            </div>
          </div>
          <div class="v">{{ stats.total }}</div>
          <div class="d">All configured interfaces</div>
          <div class="accent" style="background:linear-gradient(90deg,#2563EB,transparent)"></div>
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

        <!-- Total Connections -->
        <div class="if-kpi">
          <div class="top">
            <span class="l">Total Connections</span>
            <div class="mk" style="background:rgba(0,205,171,.1)">
              <UsersIcon style="width:20px;height:20px;color:var(--teal)" />
            </div>
          </div>
          <div class="v">{{ stats.totalConnections }}</div>
          <div class="d">Across all interfaces</div>
          <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
        </div>

        <!-- Connected Clients -->
        <div class="if-kpi">
          <div class="top">
            <span class="l">Connected Clients</span>
            <div class="mk" style="background:rgba(0,205,171,.1)">
              <SignalIcon style="width:20px;height:20px;color:var(--teal)" />
            </div>
          </div>
          <div class="v">{{ stats.connectedClients }}</div>
          <div class="d">Active connections</div>
          <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
        </div>
      </div>

      <!-- TOOLBAR -->
      <div class="if-tools">
        <!-- View Toggle (FIRST) -->
        <div class="if-vtog">
          <AppTooltip text="Table View">
            <button @click="viewMode = 'table'" :class="viewMode === 'table' ? 'on' : ''">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18M3 14h18M9 4v16"/></svg>
            </button>
          </AppTooltip>
          <AppTooltip text="Card View">
            <button @click="viewMode = 'cards'" :class="viewMode === 'cards' ? 'on' : ''">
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

        <!-- Type Filter -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="if-sel">
            {{ getTypeLabel(filters.type) }}
            <ChevronDownIcon aria-hidden="true" />
          </MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="filters.type = 'all'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    All Types
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="filters.type = 'roadwarrior'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    Road Warrior
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="filters.type = 'site_to_site'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    Site-to-Site
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="filters.type = 'overlay_exit'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    Overlay Exit
                  </button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>

        <!-- Status Filter -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="if-sel">
            {{ getStatusLabel(filters.status) }}
            <ChevronDownIcon aria-hidden="true" />
          </MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="filters.status = 'all'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    All Status
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="filters.status = 'active'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    Active
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="filters.status = 'inactive'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    Inactive
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="filters.status = 'establishing'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    Establishing
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="filters.status = 'error'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    Error
                  </button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>

        <!-- Refresh Button -->
        <button
          @click="fetchInterfaces"
          :disabled="loading"
          class="btn btn-ghost btn-sm"
          :class="{ 'opacity-50': loading }"
        >
          <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': loading }" />
          Refresh
        </button>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="pb-12">
        <div class="panel" style="margin:0">
          <div class="px-4 py-12 text-center">
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
            <p class="mt-2 text-sm text-text-secondary">Loading interfaces...</p>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else-if="filteredInterfaces.length === 0" class="pb-12">
        <div class="panel" style="margin:0">
          <div class="empty">
            <div class="ic"><ProtocolLogo protocol="ipsec" size="lg" /></div>
            <h3>No interfaces</h3>
            <p>Get started by creating a new IPSec interface.</p>
            <router-link to="/vpn/ipsec/interfaces/add" class="btn btn-primary btn-sm">
              <PlusIcon class="h-4 w-4" />
              Create Interface
            </router-link>
          </div>
        </div>
      </div>

      <!-- Table View -->
      <div v-else-if="viewMode === 'table'" class="if-table panel" style="margin:0">
        <div class="ph">
          <span class="hl"><span class="gi"><GlobeAltIcon /></span> Interfaces</span>
          <span style="font-size:11px;color:var(--fg-4);font-family:var(--mono)">{{ filteredInterfaces.length }} total</span>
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
                <th>Role</th>
                <th>Port</th>
                <th>
                  <button @click="sortBy('child_sa_count')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                    Connections
                    <span class="ml-1 flex-none">
                      <ChevronDownIcon v-if="sortColumn === 'child_sa_count' && sortOrder === 'desc'" class="h-4 w-4" />
                      <ChevronUpIcon v-else-if="sortColumn === 'child_sa_count' && sortOrder === 'asc'" class="h-4 w-4" />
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
                <th style="text-align:center">Autostart</th>
                <th>IKE Ver</th>
                <th style="text-align:right;white-space:nowrap;position:sticky;right:0;background:var(--card);z-index:2;box-shadow:-10px 0 10px -10px rgba(0,0,0,.18)">Actions</th>
              </tr>
            </thead>
              <tbody class="bg-surface divide-y divide-border">
                <template v-for="cluster in tableClusters" :key="cluster.key">
                <!-- MASTER ROW -->
                <tr
                  :class="[
                    'hover:bg-surface-secondary transition-colors',
                    cluster.twins.length > 0 ? 'border-b-0' : ''
                  ]"
                >
                  <!-- Connector gutter -->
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
                  <td>
                    <div class="if-name">
                      <span class="pround" style="width:34px;height:34px;background:rgba(37,99,235,.14)">
                        <ProtocolLogo protocol="ipsec" size="md" />
                      </span>
                      <div class="if-nmeta">
                        <b>{{ cluster.master.interface_name }}</b>
                        <TwinChipMenu v-if="twinFor('ipsec', cluster.master.id)" :link="twinFor('ipsec', cluster.master.id)"
                          @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                      </div>
                    </div>
                  </td>
                  <td class="ip">
                    {{ cluster.master.agent_id }}
                  </td>
                  <td>
                    <span :class="getTypeBadgeClass(cluster.master.interface_type)" class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset">
                      {{ getTypeDisplayName(cluster.master.interface_type) }}
                    </span>
                  </td>
                  <td class="ip">{{ cluster.master.listen_port || '500/4500' }}</td>
                  <td class="if-conn">
                    <b>{{ cluster.master.connected_clients || 0 }}</b> / {{ cluster.master.child_sa_count || 0 }}
                  </td>
                  <td>
                    <span :class="cluster.master.status === 'active' ? 'st-active' : statusPillClass(cluster.master.status)">
                      {{ getStatusDisplayName(cluster.master.status) }}
                    </span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-center">
                    <SwitchGroup>
                      <div class="flex items-center justify-center">
                        <AppSwitch size="md" :model-value="cluster.master.autostart" @update:model-value="() => toggleAutostart(cluster.master)" :disabled="autostartLoading[cluster.master.id]" />
                      </div>
                    </SwitchGroup>
                  </td>
                  <!-- IKE Ver (IPSec-specific) -->
                  <td>
                    <span class="rb server">IKEv{{ cluster.master.ike_version || 2 }}</span>
                  </td>
                  <td style="white-space:nowrap;position:sticky;right:0;background:var(--card);z-index:1;box-shadow:-10px 0 10px -10px rgba(0,0,0,.18)">
                    <div class="if-acts">
                      <AppTooltip text="Start Interface">
                        <button type="button" class="play" @click="startInterface(cluster.master)" :disabled="cluster.master.status === 'active'" :class="cluster.master.status === 'active' ? 'cursor-not-allowed opacity-50' : ''"><PlayIcon class="h-5 w-5" /></button>
                      </AppTooltip>
                      <AppTooltip text="Stop Interface">
                        <button type="button" @click="stopInterface(cluster.master)" :disabled="cluster.master.status === 'inactive'" :class="cluster.master.status === 'inactive' ? 'cursor-not-allowed opacity-50' : ''"><StopIcon class="h-5 w-5" /></button>
                      </AppTooltip>
                      <AppTooltip text="Restart Interface">
                        <button type="button" @click="restartInterface(cluster.master)"><ArrowPathIcon class="h-5 w-5" /></button>
                      </AppTooltip>
                      <AppTooltip text="Edit Interface">
                        <button type="button" @click="openEditModal(cluster.master)"><PencilSquareIcon class="h-5 w-5" /></button>
                      </AppTooltip>
                      <AppTooltip text="Delete Interface">
                        <button type="button" class="del" @click="confirmDelete(cluster.master)"><TrashIcon class="h-5 w-5" /></button>
                      </AppTooltip>
                    </div>
                  </td>
                </tr>

                <!-- TWIN ROWS -->
                <template v-if="cluster.twins.length > 0 && !isCollapsed(cluster.key)">
                  <tr v-for="(twin, twinIdx) in cluster.twins" :key="`ipsec-twin-${twin.id}`" class="trow-twin hover:bg-surface-secondary transition-colors">
                    <td style="width:30px" class="text-border-secondary align-top">
                      <TwinClusterConnector :variant="twinIdx === cluster.twins.length - 1 ? 'elbow-last' : 'elbow-mid'" class="text-border-secondary" />
                    </td>
                    <td>
                      <div class="if-name">
                        <span class="if-elbow">&#x2514;</span>
                        <span class="pround" style="width:30px;height:30px;background:rgba(37,99,235,.14)">
                          <ProtocolLogo protocol="ipsec" size="sm" />
                        </span>
                        <div class="if-nmeta">
                          <b>{{ twin.interface_name }}</b>
                          <TwinChipMenu v-if="twinFor('ipsec', twin.id)" :link="twinFor('ipsec', twin.id)"
                            @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                        </div>
                      </div>
                    </td>
                    <td class="ip">
                      {{ twin.agent_id }}
                    </td>
                    <td>
                      <span :class="getTypeBadgeClass(twin.interface_type)" class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset">{{ getTypeDisplayName(twin.interface_type) }}</span>
                    </td>
                    <td class="ip">{{ twin.listen_port || '500/4500' }}</td>
                    <td class="if-conn">
                      <b>{{ twin.connected_clients || 0 }}</b> / {{ twin.child_sa_count || 0 }}
                    </td>
                    <td>
                      <span :class="twin.status === 'active' ? 'st-active' : statusPillClass(twin.status)">
                        {{ getStatusDisplayName(twin.status) }}
                      </span>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-center">
                      <SwitchGroup>
                        <div class="flex items-center justify-center">
                          <AppSwitch size="md" :model-value="twin.autostart" @update:model-value="() => toggleAutostart(twin)" :disabled="autostartLoading[twin.id]" />
                        </div>
                      </SwitchGroup>
                    </td>
                    <!-- IKE Ver (IPSec-specific) -->
                    <td>
                      <span class="rb server">IKEv{{ twin.ike_version || 2 }}</span>
                    </td>
                    <td style="white-space:nowrap;position:sticky;right:0;background:var(--card);z-index:1;box-shadow:-10px 0 10px -10px rgba(0,0,0,.18)">
                      <div class="if-acts">
                        <AppTooltip text="Start"><button type="button" class="play" @click="startInterface(twin)" :disabled="twin.status === 'active'" :class="twin.status === 'active' ? 'cursor-not-allowed opacity-50' : ''"><PlayIcon class="h-5 w-5" /></button></AppTooltip>
                        <AppTooltip text="Stop"><button type="button" @click="stopInterface(twin)" :disabled="twin.status === 'inactive'" :class="twin.status === 'inactive' ? 'cursor-not-allowed opacity-50' : ''"><StopIcon class="h-5 w-5" /></button></AppTooltip>
                        <AppTooltip text="Edit"><button type="button" @click="openEditModal(twin)"><PencilSquareIcon class="h-5 w-5" /></button></AppTooltip>
                        <AppTooltip text="Delete"><button type="button" class="del" @click="confirmDelete(twin)"><TrashIcon class="h-5 w-5" /></button></AppTooltip>
                      </div>
                    </td>
                  </tr>
                </template>

                </template>
              </tbody>
            </table>
          </div>
          <div class="flex items-center justify-between" style="padding:14px 18px;border-top:1px solid var(--line)">
            <span style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">
              Showing {{ ((currentPage - 1) * pageSize) + 1 }}&ndash;{{ Math.min(currentPage * pageSize, sortedInterfaces.length) }} of {{ sortedInterfaces.length }}
            </span>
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
      <div v-else>
        <div class="if-cards">
        <!-- Cluster-aware card layout: master card + indented twin cards -->
        <template v-for="cluster in tableClusters" :key="`ipsec-cg-${cluster.key}`">
          <!-- Master card (or standalone) -->
          <div class="if-card">
            <!-- Collapse button for master with twins -->
            <button
              v-if="cluster.twins.length > 0"
              type="button"
              @click="toggleCollapsed(cluster.key)"
              :title="isCollapsed(cluster.key) ? 'Expand twins' : 'Collapse twins'"
              class="twinbadge"
              style="display:inline-flex;align-items:center;gap:4px;cursor:pointer;border:0"
            >
              <span>{{ cluster.twins.length }} twin{{ cluster.twins.length === 1 ? '' : 's' }}</span>
              <ChevronDownIcon v-if="!isCollapsed(cluster.key)" class="h-3 w-3" />
              <ChevronUpIcon v-else class="h-3 w-3" />
            </button>
            <div class="flex flex-1 flex-col w-full items-center">
              <div class="if-ring" style="background:rgba(37,99,235,.14)">
                <ProtocolLogo protocol="ipsec" size="lg" />
              </div>
              <div class="nm">{{ cluster.master.interface_name }}</div>
              <div v-if="twinFor('ipsec', cluster.master.id)" class="mt-1 flex min-w-0 justify-center">
                <TwinChipMenu :link="twinFor('ipsec', cluster.master.id)" @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
              </div>
              <div class="agent">
                <ServerIcon class="h-3 w-3" />
                {{ cluster.master.agent_id }}
              </div>
              <span class="ptag" style="color:#2563EB;background:rgba(37,99,235,.14)">
                {{ getTypeDisplayName(cluster.master.interface_type) }} · IKEv{{ cluster.master.ike_version || 2 }}
              </span>
              <div class="stat">
                <span :class="cluster.master.status === 'active' ? 'a' : ''">{{ getStatusDisplayName(cluster.master.status) }}</span>
                <span class="c">
                  <UsersIcon class="h-3 w-3" />
                  {{ cluster.master.connected_clients || 0 }}/{{ cluster.master.child_sa_count || 0 }}
                </span>
              </div>
              <div class="auto">
                <span>Autostart</span>
                <SwitchGroup>
                  <AppSwitch :model-value="cluster.master.autostart" @update:model-value="() => toggleAutostart(cluster.master)" :disabled="autostartLoading[cluster.master.id]" />
                </SwitchGroup>
              </div>
            </div>
            <!-- Card Actions -->
            <div class="if-acts" style="margin-top:14px;width:100%;justify-content:center">
              <AppTooltip text="Start Interface">
                <button type="button" class="play" @click="startInterface(cluster.master)" :disabled="cluster.master.status === 'active'" :class="cluster.master.status === 'active' ? 'cursor-not-allowed opacity-50' : ''">
                  <PlayIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </AppTooltip>
              <AppTooltip text="Stop Interface">
                <button type="button" @click="stopInterface(cluster.master)" :disabled="cluster.master.status === 'inactive'" :class="cluster.master.status === 'inactive' ? 'cursor-not-allowed opacity-50' : ''">
                  <StopIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </AppTooltip>
              <AppTooltip text="Restart Interface">
                <button type="button" @click="restartInterface(cluster.master)">
                  <ArrowPathIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </AppTooltip>
              <AppTooltip text="Edit Interface">
                <button type="button" @click="openEditModal(cluster.master)">
                  <PencilSquareIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </AppTooltip>
              <AppTooltip text="Delete Interface">
                <button type="button" class="del" @click="confirmDelete(cluster.master)">
                  <TrashIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </AppTooltip>
            </div>
          </div>

          <!-- Twin cards: dashed-border twin variant, shown when not collapsed -->
          <template v-if="cluster.twins.length > 0 && !isCollapsed(cluster.key)">
            <div
              v-for="twin in cluster.twins"
              :key="`ipsec-card-twin-${twin.id}`"
              class="if-card twin"
            >
              <div class="twinbadge">Digital Twin</div>
              <div class="flex flex-1 flex-col w-full items-center">
                <div class="if-ring" style="background:rgba(37,99,235,.14)">
                  <ProtocolLogo protocol="ipsec" size="lg" />
                </div>
                <div class="nm">{{ twin.interface_name }}</div>
                <div v-if="twinFor('ipsec', twin.id)" class="mt-1 flex min-w-0 justify-center">
                  <TwinChipMenu :link="twinFor('ipsec', twin.id)" @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                </div>
                <div class="agent">
                  <ServerIcon class="h-3 w-3" />
                  {{ twin.agent_id }}
                </div>
                <span class="ptag" style="color:#2563EB;background:rgba(37,99,235,.14)">
                  {{ getTypeDisplayName(twin.interface_type) }} · IKEv{{ twin.ike_version || 2 }}
                </span>
                <div class="stat">
                  <span :class="twin.status === 'active' ? 'a' : ''">{{ getStatusDisplayName(twin.status) }}</span>
                  <span class="c">
                    <UsersIcon class="h-3 w-3" />
                    {{ twin.connected_clients || 0 }}/{{ twin.child_sa_count || 0 }}
                  </span>
                </div>
                <div class="auto">
                  <span>Autostart</span>
                  <SwitchGroup>
                    <AppSwitch :model-value="twin.autostart" @update:model-value="() => toggleAutostart(twin)" :disabled="autostartLoading[twin.id]" />
                  </SwitchGroup>
                </div>
              </div>
              <!-- Card Actions -->
              <div class="if-acts" style="margin-top:14px;width:100%;justify-content:center">
                <AppTooltip text="Start">
                  <button type="button" class="play" @click="startInterface(twin)" :disabled="twin.status === 'active'" :class="twin.status === 'active' ? 'cursor-not-allowed opacity-50' : ''">
                    <PlayIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </AppTooltip>
                <AppTooltip text="Stop">
                  <button type="button" @click="stopInterface(twin)" :disabled="twin.status === 'inactive'" :class="twin.status === 'inactive' ? 'cursor-not-allowed opacity-50' : ''">
                    <StopIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </AppTooltip>
                <AppTooltip text="Edit">
                  <button type="button" @click="openEditModal(twin)">
                    <PencilSquareIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </AppTooltip>
                <AppTooltip text="Delete">
                  <button type="button" class="del" @click="confirmDelete(twin)">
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
          <div class="fixed inset-0 transition-opacity" style="background:rgba(0,0,0,.55)" />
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
                <div class="dlg-head">
                  <span class="gi">
                    <ExclamationTriangleIcon class="h-5 w-5" aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> DELETE INTERFACE <span class="br">]</span></span>
                    <DialogTitle as="h2">Delete Interface</DialogTitle>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showDeleteModal = false">
                    <XMarkIcon class="h-5 w-5" />
                  </button>
                </div>
                <div class="dlg-body">
                  <p style="font-size:14px;color:var(--fg-2);line-height:1.5;margin:0">
                    Are you sure you want to delete the interface <strong style="color:var(--fg)">{{ interfaceToDelete?.interface_name }}</strong>?
                    This will terminate all active connections and remove the configuration.
                  </p>
                </div>
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button
                      type="button"
                      class="btn btn-ghost"
                      @click="showDeleteModal = false"
                      :disabled="deleting"
                    >
                      Cancel
                    </button>
                    <button
                      type="button"
                      class="btn btn-danger"
                      @click="deleteInterface"
                      :disabled="deleting"
                    >
                      <span v-if="deleting">Deleting...</span>
                      <span v-else>Delete</span>
                    </button>
                  </div>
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

    <AddTwinModal
      :open="showAddTwinModal"
      :interfaces="twinSourceInterfaces"
      protocol-filter="ipsec"
      @close="showAddTwinModal = false"
      @created="fetchInterfaces"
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
import { ref, computed, toRef, watch, onMounted, onUnmounted } from 'vue'
import { useToast } from '@/composables/useToast'
import { useStatCardFilter } from '@/composables/useStatCardFilter.js'
import {
  PlusIcon,
  ServerIcon,
  CheckCircleIcon,
  ArrowPathIcon,
  ShieldCheckIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  PlayIcon,
  StopIcon,
  TrashIcon,
  PencilSquareIcon,
  ExclamationTriangleIcon,
  UsersIcon,
  SignalIcon,
  GlobeAltIcon,
  ArrowsRightLeftIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'
import IPSecEditModal from '@/components/vpn/ipsec/IPSecEditModal.vue'
import AddTwinModal from '@/components/vpn/unified/AddTwinModal.vue'
import TwinChipMenu from '@/components/vpn/unified/TwinChipMenu.vue'
import TwinClusterConnector from '@/components/vpn/unified/TwinClusterConnector.vue'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import { useOfflineInterfaceDelete, isSiteOffline } from '@/composables/useOfflineInterfaceDelete'
import { useTwinLinks, groupTwinsAdjacent } from '@/composables/useTwinLinks'
import { useClusterGrouping } from '@/composables/useClusterGrouping'
import { useRouter } from 'vue-router'
import { apiRequest } from '@/config/api'
import { Menu, MenuButton, MenuItem, MenuItems, Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild, SwitchGroup } from '@headlessui/vue'
import {
  getIPSecInterfaces,
  startIPSecInterface,
  stopIPSecInterface,
  deleteIPSecInterface
} from '@/services/ipsecApi'

import AppTooltip from '@/components/ui/AppTooltip.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
const toast = useToast()
const router = useRouter()

// Digital-twin link overlay + pill handlers. The twin-pair connector
// pill emits fully-resolved payloads keyed by the clone interface id.
const { refresh: refreshTwinLinks, twinFor } = useTwinLinks()

const openTwinGap = ({ parentId, cloneId }) => {
  const query = {}
  if (parentId) query.parent = parentId
  if (cloneId) query.clone = cloneId
  router.push({ path: '/vpn/unified/connections/gap-analyzer', query })
}
const toggleTwinAutosync = async ({ protocol, cloneId, next }) => {
  try {
    await apiRequest('/api/v1/interfaces/twin/autosync', {
      method: 'POST',
      data: { protocol, clone_interface_id: cloneId, autosync: next }
    })
    toast.success(`Autosync ${next ? 'enabled' : 'disabled'} for this twin`)
    await refreshTwinLinks()
  } catch (e) {
    toast.error(e?.message || 'Failed to change autosync')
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
    toast.success('Twin unlinked — clone released and kept intact')
    await refreshTwinLinks()
  } catch (e) {
    toast.error(e?.message || 'Failed to unlink twin')
  } finally {
    unlinkTwinTarget.value = null
  }
}

// State
const loading = ref(false)
const showEditModal = ref(false)
const editingInterface = ref(null)
const interfaces = ref([])
const showAddTwinModal = ref(false)
const twinSourceInterfaces = computed(() => interfaces.value.map(i => ({ ...i, protocol: 'ipsec' })))
const viewMode = ref('table')
const showDeleteModal = ref(false)
const interfaceToDelete = ref(null)
const deleting = ref(false)
const autostartLoading = ref({})

// Filters
const filters = ref({
  search: '',
  agent: 'all',
  status: 'all',
  type: 'all'
})

// KPI cards drive filters.status ('all' is this view's no-filter sentinel).
// No onChange rewind: the deep watcher on `filters` below already resets
// currentPage for every filter write, including these.
const { statCard } = useStatCardFilter(toRef(filters.value, 'status'), { allValue: 'all' })

// Sorting
const sortColumn = ref('interface_name')
const sortOrder = ref('asc')

// Pagination
const pageSize = ref(20)
const currentPage = ref(1)

// Stats — derived from the fully-filtered list so the KPI cards track the
// active search/agent/status/type filters (same set the table rows render;
// groupTwinsAdjacent only reorders, it never adds or drops rows).
const stats = computed(() => {
  const list = filteredInterfaces.value
  const total = list.length
  const active = list.filter(i => i.status === 'active').length
  const totalConnections = list.reduce((sum, i) => sum + (i.child_sa_count || 0), 0)
  const connectedClients = list.reduce((sum, i) => sum + (i.connected_clients || 0), 0)

  return { total, active, totalConnections, connectedClients }
})

// Available agents for filter
const availableAgents = computed(() => {
  const agents = new Set(interfaces.value.map(i => i.agent_id))
  return Array.from(agents).sort()
})

// Filtered interfaces (filter only, no sort — sort is a separate step)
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

  return result
})

// Sorted interfaces — natural-numeric sort for interface_name
const sortedInterfaces = computed(() => {
  const result = [...filteredInterfaces.value]

  result.sort((a, b) => {
    const aVal = a[sortColumn.value]
    const bVal = b[sortColumn.value]

    if (aVal == null || aVal === '') return 1
    if (bVal == null || bVal === '') return -1

    if (sortColumn.value === 'interface_name') {
      const cmp = String(aVal).localeCompare(String(bVal), undefined, { numeric: true, sensitivity: 'base' })
      return sortOrder.value === 'asc' ? cmp : -cmp
    }

    const aStr = typeof aVal === 'string' ? aVal.toLowerCase() : aVal
    const bStr = typeof bVal === 'string' ? bVal.toLowerCase() : bVal

    if (aStr < bStr) return sortOrder.value === 'asc' ? -1 : 1
    if (aStr > bStr) return sortOrder.value === 'asc' ? 1 : -1
    return 0
  })

  return groupTwinsAdjacent(result, twinFor, () => 'ipsec')
})

// Pagination — computed from sortedInterfaces
const totalPages = computed(() => Math.ceil(sortedInterfaces.value.length / pageSize.value))
const paginatedInterfaces = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return sortedInterfaces.value.slice(start, start + pageSize.value)
})

// Twin-cluster grouping feeds off the PAGINATED slice so page counts stay correct.
const _paginatedRef = computed(() => paginatedInterfaces.value)
const { clusters: tableClusters, isCollapsed, toggleCollapsed } = useClusterGrouping(
  _paginatedRef,
  twinFor,
  () => 'ipsec'
)

// Reset to page 1 whenever filters change so stale page offsets don't show blank pages
watch(filters, () => { currentPage.value = 1 }, { deep: true })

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
    refreshTwinLinks()
  } catch (error) {
    console.error('Failed to fetch interfaces:', error)
    toast.error('Failed to load IPSec interfaces')
  } finally {
    loading.value = false
  }
}

function sortBy(column) {
  currentPage.value = 1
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

async function restartInterface(iface) {
  try {
    await stopIPSecInterface(iface.id)
    await startIPSecInterface(iface.id)
    toast.success(`Interface ${iface.interface_name} restarted`)
    fetchInterfaces()
  } catch (error) {
    console.error('Failed to restart interface:', error)
    toast.error(`Failed to restart interface: ${error.message}`)
  }
}

async function toggleAutostart(iface) {
  const newAutostart = !iface.autostart
  autostartLoading.value[iface.id] = true

  try {
    // Dedicated endpoint: changes the site's boot off-list and the row only.
    // The full edit (PUT /interfaces/{id}) redeploys the whole config.
    const { setIPSecInterfaceAutostart } = await import('@/services/ipsecApi')
    await setIPSecInterfaceAutostart(iface.id, newAutostart)
    iface.autostart = newAutostart
    toast.success(`Autostart ${newAutostart ? 'enabled' : 'disabled'} for ${iface.interface_name}`)
  } catch (error) {
    console.error('Failed to toggle autostart:', error)
    toast.error(`Failed to toggle autostart: ${error.message}`)
  } finally {
    autostartLoading.value[iface.id] = false
  }
}

function confirmDelete(iface) {
  interfaceToDelete.value = iface
  showDeleteModal.value = true
}

const { confirmConsoleOnly } = useOfflineInterfaceDelete()

async function deleteInterface() {
  if (!interfaceToDelete.value) return

  const iface = interfaceToDelete.value
  deleting.value = true
  try {
    await deleteIPSecInterface(iface.id)
    toast.success(`Interface ${iface.interface_name} deleted`)
    showDeleteModal.value = false
    interfaceToDelete.value = null
    fetchInterfaces()
  } catch (error) {
    if (isSiteOffline(error)) {
      // The site is offline: removing it from the console only is the
      // admin's explicit choice.
      showDeleteModal.value = false
      interfaceToDelete.value = null
      if (await confirmConsoleOnly(iface.interface_name)) {
        try {
          await deleteIPSecInterface(iface.id, { force: true })
          toast.warning(`Interface ${iface.interface_name} removed from the console. It still runs on its site.`)
          fetchInterfaces()
        } catch (err) {
          toast.error(`Failed to delete interface: ${err.message}`)
        }
      }
      return
    }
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
    roadwarrior: 'bg-info-50 text-info-700 ring-info-600/20 dark:bg-info-900/20 dark:text-info-400 dark:ring-info-400/30',
    site_to_site: 'bg-secondary-50 text-secondary-700 ring-secondary-600/20 dark:bg-secondary-900/20 dark:text-secondary-400 dark:ring-secondary-400/30',
    overlay_exit: 'bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-900/20 dark:text-warning-400 dark:ring-warning-400/30'
  }
  return classes[type] || 'bg-surface-secondary text-text ring-border'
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

// Console-kit status pill mapping for non-active states (active uses .st-active).
function statusPillClass(status) {
  if (status === 'establishing') return 'pill warn'
  if (status === 'error') return 'pill err'
  return 'pill off'
}

function formatRemoteAddrs(addrs) {
  if (!addrs || addrs.length === 0) return '%any'
  if (Array.isArray(addrs)) return addrs.join(', ')
  return addrs
}

// Lifecycle
let refreshInterval
onMounted(() => {
  fetchInterfaces()
  refreshInterval = setInterval(fetchInterfaces, 30000)
})

onUnmounted(() => {
  if (refreshInterval) clearInterval(refreshInterval)
})
</script>

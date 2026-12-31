<template>
  <div class="min-h-screen">
    <!-- Header -->
    <div>
      <div>
        <div class="phead">
          <div>
            <span class="k">[ OPENVPN INTERFACES ]</span>
            <h1>OpenVPN Interfaces</h1>
            <p class="sub">Manage OpenVPN server and client interfaces</p>
          </div>
          <div class="flex flex-wrap items-center gap-3">
            <!-- Mass Delete Indicator -->
            <MassDeleteIndicator />
            <span class="dx-live"><span class="pdot"></span> Live</span>
            <button
              type="button"
              @click="showAddTwinModal = true"
              class="btn btn-ghost btn-sm"
            >
              <ShareIcon class="h-4 w-4" aria-hidden="true" />
              Add Digital Twin
            </button>
            <router-link
              to="/vpn/openvpn/interfaces/add"
              class="btn btn-primary btn-sm"
            >
              <PlusIcon class="h-4 w-4" aria-hidden="true" />
              Create Interface
            </router-link>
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
            <div class="mk" style="background:rgba(234,126,32,.14)">
              <ProtocolLogo protocol="openvpn" size="md" />
            </div>
          </div>
          <div class="v">{{ kpiTotal }}</div>
          <div class="d">All configured interfaces</div>
          <div class="accent" style="background:linear-gradient(90deg,#EA7E20,transparent)"></div>
        </button>

        <!-- Active -->
        <button type="button" class="if-kpi is-clickable" v-bind="statCard('active')">
          <div class="top">
            <span class="l">Active</span>
            <div class="mk" style="background:rgba(0,205,171,.1)">
              <CheckCircleIcon style="width:20px;height:20px;color:var(--teal)" />
            </div>
          </div>
          <div class="v">{{ kpiActive }}</div>
          <div class="d">Running interfaces</div>
          <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
        </button>

        <!-- Total Clients -->
        <div class="if-kpi">
          <div class="top">
            <span class="l">Total Clients</span>
            <div class="mk" style="background:rgba(0,205,171,.1)">
              <UsersIcon style="width:20px;height:20px;color:var(--teal)" />
            </div>
          </div>
          <div class="v">{{ kpiTotalClients }}</div>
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
          <div class="v">{{ kpiConnectedClients }}</div>
          <div class="d">Active connections</div>
          <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
        </div>
      </div>

      <!-- TOOLBAR -->
      <div class="if-tools">
        <!-- View Toggle -->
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
            <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left rounded-md bg-surface border border-border shadow-lg">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="filters.agent = 'all'" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <ServerIcon :class="[active ? 'text-[var(--teal)]' : 'text-text-secondary', 'mr-3 h-5 w-5']" aria-hidden="true" />
                    All Agents
                  </button>
                </MenuItem>
                <MenuItem v-for="agent in availableAgents" :key="agent" v-slot="{ active }">
                  <button @click="filters.agent = agent" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <ServerIcon :class="[active ? 'text-[var(--teal)]' : 'text-text-secondary', 'mr-3 h-5 w-5']" aria-hidden="true" />
                    {{ agent }}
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
            <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left rounded-md bg-surface border border-border shadow-lg">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="filters.status = 'all'" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    All Status
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="filters.status = 'active'" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    Active
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="filters.status = 'inactive'" :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    Inactive
                  </button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>
      </div>

      <!-- Table View -->
      <div v-if="viewMode === 'table'" class="if-table panel" style="margin:0">
        <div class="ph">
          <span class="hl"><span class="gi"><GlobeAltIcon /></span> Interfaces</span>
          <span style="font-size:11px;color:var(--fg-4);font-family:var(--mono)">{{ sortedInterfaces.length }} total</span>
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

        <div v-if="loading" class="p-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
          <p class="mt-4 text-sm text-text-secondary">Loading interfaces...</p>
        </div>

        <div v-else-if="interfaces.length === 0" class="p-12 text-center">
          <GlobeAltIcon class="mx-auto h-12 w-12 text-text-secondary" />
          <h3 class="mt-2 text-sm font-medium text-text">No interfaces</h3>
          <p class="mt-1 text-sm text-text-secondary">Get started by creating a new OpenVPN interface.</p>
          <div class="mt-6">
            <router-link
              to="/vpn/openvpn/interfaces/add"
              class="btn btn-primary btn-sm"
            >
              <PlusIcon class="h-4 w-4" />
              Create Interface
            </router-link>
          </div>
        </div>

        <div v-else class="overflow-x-auto">
          <table class="tbl">
            <thead>
              <tr>
                <!-- Twin connector gutter -->
                <th style="width:30px" aria-label="Twin cluster"></th>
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
                  <button @click="sortBy('client_count')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                    Connections
                    <span class="ml-1 flex-none">
                      <ChevronDownIcon v-if="sortColumn === 'client_count' && sortOrder === 'desc'" class="h-4 w-4" />
                      <ChevronUpIcon v-else-if="sortColumn === 'client_count' && sortOrder === 'asc'" class="h-4 w-4" />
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
                <th class="act-sticky">Actions</th>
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
                <!-- Connector gutter cell -->
                <td style="width:30px">
                  <span v-if="cluster.twins.length > 0" class="if-name">
                    <span
                      class="exp"
                      :class="!isCollapsed(cluster.key) ? 'open' : ''"
                      role="button"
                      @click="toggleCollapsed(cluster.key)"
                      :title="isCollapsed(cluster.key) ? 'Expand twins' : 'Collapse twins'"
                      :aria-expanded="!isCollapsed(cluster.key)"
                    >
                      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><path d="M9 6l6 6-6 6"/></svg>
                    </span>
                  </span>
                  <span v-else class="if-name"><span class="exp spacer"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><path d="M9 6l6 6-6 6"/></svg></span></span>
                </td>
                <td>
                  <div class="if-name">
                    <span class="pround" style="width:34px;height:34px;background:rgba(234,126,32,.14)">
                      <ProtocolLogo protocol="openvpn" size="md" />
                    </span>
                    <div class="if-nmeta">
                      <b>{{ cluster.master.interface_name }}</b>
                      <TwinChipMenu v-if="twinFor('openvpn', cluster.master.id)" :link="twinFor('openvpn', cluster.master.id)"
                        @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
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
                  <b>{{ cluster.master.connected_clients || 0 }}</b> / {{ cluster.master.client_count || 0 }}
                </td>
                <td>
                  <span :class="cluster.master.status === 'active' ? 'st-active' : statusPillClass(cluster.master.status)">
                    {{ cluster.master.status }}
                  </span>
                </td>
                <!-- Autostart Toggle Column -->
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
                <!-- Mode (OpenVPN-specific) -->
                <td>
                  <span class="rb" :class="getModeBadgeClass(cluster.master)">
                    {{ getModeDisplay(cluster.master) }}
                  </span>
                </td>
                <td class="act-sticky">
                  <div class="if-acts">
                    <AppTooltip text="Start Interface">
                      <button type="button" class="play" @click="startInterface(cluster.master)" :disabled="cluster.master.status === 'active' || cluster.master.status === 'running'" :class="cluster.master.status === 'active' || cluster.master.status === 'running' ? 'cursor-not-allowed opacity-50' : ''">
                        <PlayIcon class="h-5 w-5" />
                      </button>
                    </AppTooltip>
                    <AppTooltip text="Stop Interface">
                      <button type="button" @click="stopInterface(cluster.master)" :disabled="cluster.master.status === 'inactive' || cluster.master.status === 'stopped'" :class="cluster.master.status === 'inactive' || cluster.master.status === 'stopped' ? 'cursor-not-allowed opacity-50' : ''">
                        <StopIcon class="h-5 w-5" />
                      </button>
                    </AppTooltip>
                    <AppTooltip text="Restart Interface">
                      <button type="button" @click="restartInterface(cluster.master)">
                        <ArrowPathIcon class="h-5 w-5" />
                      </button>
                    </AppTooltip>
                    <AppTooltip text="Edit Interface">
                      <button type="button" @click="openEditModal(cluster.master)">
                        <PencilIcon class="h-5 w-5" />
                      </button>
                    </AppTooltip>
                    <button v-if="cluster.master.interface_role === 'overlay_clients'" type="button" @click="navigateToExitPool(cluster.master)" title="Manage Exit Pool">
                      <EyeIcon class="h-5 w-5" />
                    </button>
                    <AppTooltip text="Delete Interface">
                      <button type="button" class="del" @click="confirmDeleteInterface(cluster.master)">
                        <TrashIcon class="h-5 w-5" />
                      </button>
                    </AppTooltip>
                  </div>
                </td>
              </tr>

              <!-- TWIN ROWS -->
              <template v-if="cluster.twins.length > 0 && !isCollapsed(cluster.key)">
                <tr v-for="(twin, twinIdx) in cluster.twins" :key="`openvpn-twin-${twin.id}`" class="trow-twin hover:bg-surface-secondary transition-colors">
                  <td style="width:30px" class="text-border-secondary align-top">
                    <TwinClusterConnector :variant="twinIdx === cluster.twins.length - 1 ? 'elbow-last' : 'elbow-mid'" class="text-border-secondary" />
                  </td>
                  <td>
                    <div class="if-name">
                      <span class="if-elbow">&#x2514;</span>
                      <span class="pround" style="width:30px;height:30px;background:rgba(234,126,32,.14)">
                        <ProtocolLogo protocol="openvpn" size="sm" />
                      </span>
                      <div class="if-nmeta">
                        <b>{{ twin.interface_name }}</b>
                        <TwinChipMenu v-if="twinFor('openvpn', twin.id)" :link="twinFor('openvpn', twin.id)"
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
                      <span class="rb" :class="getRoleBadgeClass(twin)">{{ getRoleDisplay(twin) }}</span>
                    </div>
                  </td>
                  <td class="ip">{{ twin.listen_port || 'N/A' }}</td>
                  <td class="if-conn">
                    <b>{{ twin.connected_clients || 0 }}</b> / {{ twin.client_count || 0 }}
                  </td>
                  <td>
                    <span :class="twin.status === 'active' ? 'st-active' : statusPillClass(twin.status)">{{ twin.status }}</span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-center">
                    <div class="flex items-center justify-center">
                      <AppSwitch :model-value="twin.autostart" @update:model-value="() => toggleAutostart(twin)" :disabled="autostartLoading[twin.id]" size="md" />
                    </div>
                  </td>
                  <!-- Mode (OpenVPN-specific) -->
                  <td>
                    <span class="rb" :class="getModeBadgeClass(twin)">{{ getModeDisplay(twin) }}</span>
                  </td>
                  <td class="act-sticky">
                    <div class="if-acts">
                      <AppTooltip text="Start"><button type="button" class="play" @click="startInterface(twin)" :disabled="twin.status === 'active' || twin.status === 'running'" :class="twin.status === 'active' || twin.status === 'running' ? 'cursor-not-allowed opacity-50' : ''"><PlayIcon class="h-5 w-5" /></button></AppTooltip>
                      <AppTooltip text="Stop"><button type="button" @click="stopInterface(twin)" :disabled="twin.status === 'inactive' || twin.status === 'stopped'" :class="twin.status === 'inactive' || twin.status === 'stopped' ? 'cursor-not-allowed opacity-50' : ''"><StopIcon class="h-5 w-5" /></button></AppTooltip>
                      <AppTooltip text="Restart"><button type="button" @click="restartInterface(twin)"><ArrowPathIcon class="h-5 w-5" /></button></AppTooltip>
                      <AppTooltip text="Edit"><button type="button" @click="openEditModal(twin)"><PencilIcon class="h-5 w-5" /></button></AppTooltip>
                      <button v-if="twin.interface_role === 'overlay_clients'" type="button" @click="navigateToExitPool(twin)" title="Manage Exit Pool"><EyeIcon class="h-5 w-5" /></button>
                      <AppTooltip text="Delete"><button type="button" class="del" @click="confirmDeleteInterface(twin)"><TrashIcon class="h-5 w-5" /></button></AppTooltip>
                    </div>
                  </td>
                </tr>
              </template>

              </template>
            </tbody>
          </table>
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
      </div>

      <!-- Card View -->
      <div v-else-if="viewMode === 'cards'">
        <div class="if-cards">
        <!-- Cluster-aware card layout: master card then indented twin cards -->
        <template v-for="cluster in tableClusters" :key="`ovpn-cg-${cluster.key}`">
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
              <!-- Protocol roundel -->
              <div class="if-ring" style="background:rgba(234,126,32,.14)">
                <ProtocolLogo protocol="openvpn" size="lg" />
              </div>

              <!-- Interface Name -->
              <div class="nm">{{ cluster.master.interface_name }}</div>
              <div v-if="twinFor('openvpn', cluster.master.id)" class="mt-1 flex min-w-0 justify-center">
                <TwinChipMenu :link="twinFor('openvpn', cluster.master.id)"
                  @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
              </div>

              <!-- Agent ID -->
              <div class="agent">
                <ServerIcon class="h-3 w-3" />
                {{ cluster.master.agent_id }}
              </div>

              <!-- Protocol Tag -->
              <span class="ptag" style="color:#EA7E20;background:rgba(234,126,32,.14)">
                OpenVPN {{ cluster.master.protocol }}:{{ cluster.master.listen_port }}
              </span>

              <!-- Status and Connections -->
              <div class="stat">
                <span :class="cluster.master.status === 'active' ? 'a' : ''">{{ cluster.master.status }}</span>
                <span class="c">
                  <UsersIcon class="h-3 w-3" />
                  {{ cluster.master.connected_clients || 0 }}/{{ cluster.master.client_count || 0 }}
                </span>
              </div>

              <!-- Autostart Toggle (Switch kept for behavior) -->
              <div class="auto">
                <span>Autostart</span>
                <AppSwitch :model-value="cluster.master.autostart" @update:model-value="() => toggleAutostart(cluster.master)" :disabled="autostartLoading[cluster.master.id]" />
              </div>

              <!-- Role Badge with Icon -->
              <div class="role2">
                <component :is="getRoleIcon(cluster.master)" class="h-4 w-4" :class="getRoleIconColor(cluster.master)" />
                <span class="rb" :class="getRoleBadgeClass(cluster.master)">
                  {{ getRoleDisplay(cluster.master) }}
                </span>
              </div>

              <!-- Address -->
              <div v-if="cluster.master.server_network" class="port">Address: <b>{{ cluster.master.server_network }}</b></div>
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
                  <PencilIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </AppTooltip>
              <button v-if="cluster.master.interface_role === 'overlay_clients'" type="button" @click="navigateToExitPool(cluster.master)" title="Manage Exit Pool">
                <EyeIcon class="h-5 w-5" aria-hidden="true" />
              </button>
              <AppTooltip text="Delete Interface">
                <button type="button" class="del" @click="confirmDeleteInterface(cluster.master)">
                  <TrashIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </AppTooltip>
            </div>
          </div>

          <!-- Twin cards: dashed-border twin variant, shown when not collapsed -->
          <template v-if="cluster.twins.length > 0 && !isCollapsed(cluster.key)">
            <div
              v-for="twin in cluster.twins"
              :key="`ovpn-card-twin-${twin.id}`"
              class="if-card twin"
            >
              <div class="twinbadge">Digital Twin</div>
              <div class="flex flex-1 flex-col w-full items-center">
                <div class="if-ring" style="background:rgba(234,126,32,.14)">
                  <ProtocolLogo protocol="openvpn" size="lg" />
                </div>
                <div class="nm">{{ twin.interface_name }}</div>
                <div v-if="twinFor('openvpn', twin.id)" class="mt-1 flex min-w-0 justify-center">
                  <TwinChipMenu :link="twinFor('openvpn', twin.id)"
                    @open="openTwinGap" @toggle-autosync="toggleTwinAutosync" @unlink="unlinkTwin" />
                </div>
                <div class="agent">
                  <ServerIcon class="h-3 w-3" />
                  {{ twin.agent_id }}
                </div>
                <span class="ptag" style="color:#EA7E20;background:rgba(234,126,32,.14)">
                  OpenVPN {{ twin.protocol }}:{{ twin.listen_port }}
                </span>
                <div class="stat">
                  <span :class="twin.status === 'active' ? 'a' : ''">{{ twin.status }}</span>
                  <span class="c">
                    <UsersIcon class="h-3 w-3" />
                    {{ twin.connected_clients || 0 }}/{{ twin.client_count || 0 }}
                  </span>
                </div>
                <div class="auto">
                  <span>Autostart</span>
                  <AppSwitch :model-value="twin.autostart" @update:model-value="() => toggleAutostart(twin)" :disabled="autostartLoading[twin.id]" />
                </div>
                <div class="role2">
                  <component :is="getRoleIcon(twin)" class="h-4 w-4" :class="getRoleIconColor(twin)" />
                  <span class="rb" :class="getRoleBadgeClass(twin)">
                    {{ getRoleDisplay(twin) }}
                  </span>
                </div>
                <div v-if="twin.server_network" class="port">Address: <b>{{ twin.server_network }}</b></div>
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
                    <PencilIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </AppTooltip>
                <AppTooltip text="Delete">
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
      <div v-if="!loading && filteredInterfaces.length === 0" class="panel" style="margin-top:32px">
        <div class="empty">
          <div class="ic"><GlobeAltIcon /></div>
          <h3>No interfaces found</h3>
          <p>
            {{ filters.search || filters.agent !== 'all' || filters.status !== 'all' ? 'Try adjusting your filters' : 'Get started by creating a new OpenVPN interface.' }}
          </p>
        </div>
      </div>
    </div>
  </div>

  <!-- Edit Interface Modal — uses shared OpenVPNEditModal component.
       The component pre-fills ALL fields from props.interfaceData (including
       server_network_ipv6, tun_mtu, description, autostart, cipher,
       auth_digest, compress, keepalive, max_clients, client_to_client,
       log_verbosity) and handles the PUT request itself. Same component used
       by the Unified Interfaces view to guarantee feature parity. -->
  <OpenVPNEditModal
    :open="showEditModal"
    :interface-data="editingInterface"
    @close="closeEditModal"
    @updated="onInterfaceUpdated"
  />

  <!-- Delete Blocked Modal (when interface has clients) -->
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
              <div class="dlg-head">
                <span class="gi"><ExclamationTriangleIcon aria-hidden="true" /></span>
                <div>
                  <span class="k"><span class="br">[</span> DELETE BLOCKED <span class="br">]</span></span>
                  <DialogTitle as="h3">Cannot Delete Interface</DialogTitle>
                </div>
                <button type="button" class="x" aria-label="Close" @click="closeDeleteBlockedModal">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>
              <div class="dlg-body">
                <!-- Single interface blocked -->
                <template v-if="blockedInterface">
                  <p class="fhint" style="margin-top:0;font-size:13px;color:var(--fg-2)">
                    The interface <strong style="color:var(--fg)">{{ blockedInterface.interface_name }}</strong>
                    cannot be deleted because it has
                    <strong style="color:var(--teal)">{{ blockedClientCount }} {{ blockedClientCount === 1 ? 'client' : 'clients' }}</strong>
                    configured.
                  </p>
                  <p class="fhint" style="font-size:13px;color:var(--fg-2)">
                    Please remove all clients from this interface before attempting to delete it.
                  </p>
                </template>
                <!-- Multiple interfaces blocked (bulk delete) -->
                <template v-else-if="blockedInterfacesList.length > 0">
                  <p class="fhint" style="margin-top:0;font-size:13px;color:var(--fg-2)">
                    The following interfaces cannot be deleted because they have clients configured:
                  </p>
                  <ul style="margin-top:8px;display:flex;flex-direction:column;gap:4px;padding:0;list-style:none">
                    <li v-for="iface in blockedInterfacesList" :key="iface.id" style="font-size:13px;color:var(--fg-2)">
                      <strong style="color:var(--fg)">{{ iface.interface_name }}</strong>
                      <span style="color:var(--teal)"> ({{ iface.client_count }} {{ iface.client_count === 1 ? 'client' : 'clients' }})</span>
                    </li>
                  </ul>
                  <p class="fhint" style="font-size:13px;color:var(--fg-2)">
                    Please remove all clients from these interfaces before attempting to delete them.
                  </p>
                </template>
              </div>
              <div class="dlg-foot dlg-foot--end">
                <div class="foot-btns">
                  <button type="button" @click="closeDeleteBlockedModal" class="btn btn-primary">OK</button>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>

  <!-- Exit Pool Config Modal for overlay_clients -->
  <ExitPoolConfigModal
    :is-open="showExitPoolConfigModal"
    :interface-id="selectedInterfaceForExitPool?.id"
    vpn-type="openvpn"
    @close="showExitPoolConfigModal = false"
    @updated="loadInterfaces"
  />

  <AddTwinModal
    :open="showAddTwinModal"
    :interfaces="twinSourceInterfaces"
    protocol-filter="openvpn"
    @close="showAddTwinModal = false"
    @created="loadInterfaces"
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

<script setup>
import { tr, wordTitle } from '@/i18n'
import { ref, computed, onMounted, watch, toRef } from 'vue'
import { GlobeAltIcon, UsersIcon, PlusIcon, XMarkIcon, ChevronUpIcon, ChevronDownIcon, ChevronUpDownIcon, ChevronLeftIcon, ChevronRightIcon, PlayIcon, StopIcon, ArrowPathIcon, PencilIcon, TrashIcon, ServerIcon, CheckCircleIcon, ExclamationTriangleIcon, MapIcon, ShareIcon, EyeIcon, SignalIcon } from '@heroicons/vue/24/outline'
import { useRouter } from 'vue-router'
import { Menu, MenuButton, MenuItems, MenuItem, Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import { getOpenVPNInterfaces, deleteOpenVPNInterface, startOpenVPNInterface, stopOpenVPNInterface, restartOpenVPNInterface, setOpenVPNAutostart } from '@/services/openvpnApi'
import { formatStatus } from '@/types/openvpn'
import { apiRequest } from '@/config/api'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'
import { useOpenVPNWebSocket } from '@/composables/useOpenVPNWebSocket'
import MassDeleteIndicator from '@/components/ui/MassDeleteIndicator.vue'
import AddTwinModal from '@/components/vpn/unified/AddTwinModal.vue'
import TwinChipMenu from '@/components/vpn/unified/TwinChipMenu.vue'
import TwinClusterConnector from '@/components/vpn/unified/TwinClusterConnector.vue'
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'
import { useTwinLinks, groupTwinsAdjacent } from '@/composables/useTwinLinks'
import { useClusterGrouping } from '@/composables/useClusterGrouping'
import { useStatCardFilter } from '@/composables/useStatCardFilter.js'
import ExitPoolConfigModal from '@/components/overlay/ExitPoolConfigModal.vue'
import OpenVPNEditModal from '@/components/vpn/openvpn/OpenVPNEditModal.vue'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import { useOfflineInterfaceDelete, isSiteOffline } from '@/composables/useOfflineInterfaceDelete'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const { showConfirm, showAlert } = useDialog()
const { confirmConsoleOnly } = useOfflineInterfaceDelete()
const { showToast } = useToast()
const router = useRouter()

// Digital-twin link overlay + pill handlers. The twin-pair connector
// pill emits fully-resolved payloads (it knows both sides of the pair),
// so these handlers just issue the API call — keyed by the clone id.
const { refresh: refreshTwinLinks, twinFor } = useTwinLinks()

const openTwinGap = ({ protocol, parentId, cloneId }) => {
  const query = {}
  if (protocol) query.protocol = protocol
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
    showToast(tr('Autosync {0} for this twin', [next ? tr('enabled') : tr('disabled')]), 'success')
    await refreshTwinLinks()
  } catch (e) {
    showToast(e?.message || tr('Failed to change autosync'), 'error')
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
    showToast(tr('Twin unlinked — clone released and kept intact'), 'success')
    await refreshTwinLinks()
  } catch (e) {
    showToast(e?.message || tr('Failed to unlink twin'), 'error')
  } finally {
    unlinkTwinTarget.value = null
  }
}

// Exit Pool Config Modal state
const showExitPoolConfigModal = ref(false)
const selectedInterfaceForExitPool = ref(null)

// Open Exit Pool Config Modal for overlay_clients interfaces
const navigateToExitPool = (iface) => {
  selectedInterfaceForExitPool.value = iface
  showExitPoolConfigModal.value = true
}

// WebSocket real-time updates for OpenVPN interfaces
const { connected: wsConnected, totalConnectedClients: wsConnectedClients } = useOpenVPNWebSocket({
  showToasts: false, // We show our own toasts
  onInterfaceStatusChange: (data) => {
    // Update local interface when status changes via WebSocket
    const idx = interfaces.value.findIndex(i => i.id === data.interface_id)
    if (idx !== -1) {
      interfaces.value[idx] = {
        ...interfaces.value[idx],
        status: data.status,
        process_id: data.process_id,
        connected_clients: data.connected_client_count || 0
      }
      // Recalculate stats
      stats.value.active = interfaces.value.filter(i => i.status === 'active').length
      stats.value.connectedClients = interfaces.value.reduce((sum, i) => sum + (i.connected_clients || 0), 0)
    }
  },
  onClientConnected: (data) => {
    // Update connected client count for the interface
    const idx = interfaces.value.findIndex(i => i.id === data.interface_id)
    if (idx !== -1) {
      interfaces.value[idx].connected_clients = (interfaces.value[idx].connected_clients || 0) + 1
      stats.value.connectedClients = interfaces.value.reduce((sum, i) => sum + (i.connected_clients || 0), 0)
    }
  },
  onClientDisconnected: (data) => {
    // Update connected client count for the interface
    const idx = interfaces.value.findIndex(i => i.id === data.interface_id)
    if (idx !== -1 && interfaces.value[idx].connected_clients > 0) {
      interfaces.value[idx].connected_clients = interfaces.value[idx].connected_clients - 1
      stats.value.connectedClients = interfaces.value.reduce((sum, i) => sum + (i.connected_clients || 0), 0)
    }
  }
})

const loading = ref(true)
const interfaces = ref([])
const showAddTwinModal = ref(false)
const twinSourceInterfaces = computed(() => interfaces.value.map(i => ({ ...i, protocol: 'openvpn' })))
const selectedInterfaces = ref([])
const sortColumn = ref('interface_name')
const sortOrder = ref('asc')

// Pagination
const pageSize = ref(20)
const currentPage = ref(1)

// View Mode and Filters
const viewMode = ref('table')
const filters = ref({
  search: '',
  agent: 'all',
  role: 'all',
  status: 'all',
  protocol: 'all'
})

// KPI cards drive the same filters.status as the toolbar dropdown. No onChange
// needed: the deep watcher on `filters` below already rewinds currentPage.
const { statCard } = useStatCardFilter(toRef(filters.value, 'status'), { allValue: 'all' })

// Delete blocked modal state (when interface has clients)
const deleteBlockedModalOpen = ref(false)
const blockedInterface = ref(null)
const blockedClientCount = ref(0)
const blockedInterfacesList = ref([]) // For bulk delete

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
      iface.server_network?.toLowerCase().includes(searchLower)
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

// Computed: Sorted interfaces — natural-numeric sort for interface_name
const sortedInterfaces = computed(() => {
  let sorted = [...filteredInterfaces.value]

  sorted.sort((a, b) => {
    const aVal = a[sortColumn.value]
    const bVal = b[sortColumn.value]

    if (aVal === null || aVal === undefined) return 1
    if (bVal === null || bVal === undefined) return -1

    if (sortColumn.value === 'interface_name') {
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

  return groupTwinsAdjacent(sorted, twinFor, () => 'openvpn')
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
  () => 'openvpn'
)

// KPI cards derive from the same filtered array the table/cards render, so changing
// a filter updates the stat cards in lockstep with the list (uses the same per-row
// fields/status helper the rows use).
const kpiTotal = computed(() => filteredInterfaces.value.length)
const kpiActive = computed(() => filteredInterfaces.value.filter(i => i.status === 'active').length)
const kpiTotalClients = computed(() => filteredInterfaces.value.reduce((sum, i) => sum + (i.client_count || 0), 0))
const kpiConnectedClients = computed(() => filteredInterfaces.value.reduce((sum, i) => sum + (i.connected_clients || 0), 0))

// Sort function
const sortBy = (column) => {
  currentPage.value = 1
  if (sortColumn.value === column) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}
const showEditModal = ref(false)
const editingInterface = ref(null)
const autostartLoading = ref({})

const stats = ref({
  total: 0,
  active: 0,
  connectedClients: 0,
  totalClients: 0
})

const loadInterfaces = async () => {
  try {
    loading.value = true
    const response = await getOpenVPNInterfaces()

    if (response && response.interfaces) {
      // The list API exposes the live connected count as `connected_client_count`;
      // normalize it to `connected_clients` (the property the table + live WebSocket
      // updates use) so the initial render matches the dashboard.
      interfaces.value = (response.interfaces || []).map(i => ({
        ...i,
        connected_clients: i.connected_client_count ?? i.connected_clients ?? 0
      }))
      refreshTwinLinks()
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
      showToast(response.message || tr('Interface "{0}" started', [iface.interface_name]), 'success')
    } else {
      showAlert({
        title: tr('Failed to Start'),
        message: response?.message || tr('Could not start interface "{0}"', [iface.interface_name]),
        type: 'error'
      })
    }
  } catch (error) {
    console.error('Failed to start interface:', error)
    showAlert({
      title: tr('Failed to Start'),
      message: tr("Could not start interface \"{0}\":\n{1}", [iface.interface_name, error.message || tr('Unknown error')]),
      type: 'error'
    })
  }
}

const stopInterface = async (iface) => {
  try {
    const response = await stopOpenVPNInterface(iface.id)

    if (response && response.success) {
      await loadInterfaces()
      showToast(response.message || tr('Interface "{0}" stopped', [iface.interface_name]), 'success')
    } else {
      showAlert({
        title: tr('Failed to Stop'),
        message: response?.message || tr('Could not stop interface "{0}"', [iface.interface_name]),
        type: 'error'
      })
    }
  } catch (error) {
    console.error('Failed to stop interface:', error)
    showAlert({
      title: tr('Failed to Stop'),
      message: tr("Could not stop interface \"{0}\":\n{1}", [iface.interface_name, error.message || tr('Unknown error')]),
      type: 'error'
    })
  }
}

const restartInterface = async (iface) => {
  try {
    const response = await restartOpenVPNInterface(iface.id)

    if (response && response.success) {
      await loadInterfaces()
      showToast(response.message || tr('Interface "{0}" restarted', [iface.interface_name]), 'success')
    } else {
      showAlert({
        title: tr('Failed to Restart'),
        message: response?.message || tr('Could not restart interface "{0}"', [iface.interface_name]),
        type: 'error'
      })
    }
  } catch (error) {
    console.error('Failed to restart interface:', error)
    showAlert({
      title: tr('Failed to Restart'),
      message: tr("Could not restart interface \"{0}\":\n{1}", [iface.interface_name, error.message || tr('Unknown error')]),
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
          ? tr('Autostart enabled for "{0}"', [iface.interface_name])
          : tr('Autostart disabled for "{0}"', [iface.interface_name]),
        'success'
      )
      // Reload to ensure we have the latest data
      await loadInterfaces()
    } else {
      // Revert on failure
      iface.autostart = oldAutostart
      showAlert({
        title: tr('Autostart Toggle Failed'),
        message: response?.message || tr('Could not change autostart setting'),
        type: 'error'
      })
    }
  } catch (error) {
    // Revert on error
    iface.autostart = oldAutostart
    console.error('Failed to toggle autostart:', error)
    showAlert({
      title: tr('Autostart Toggle Failed'),
      message: error.message || tr('Unknown error'),
      type: 'error'
    })
  } finally {
    autostartLoading.value[iface.id] = false
  }
}

const openEditModal = (iface) => {
  editingInterface.value = iface
  showEditModal.value = true
}

const closeEditModal = () => {
  showEditModal.value = false
  editingInterface.value = null
}

// Called after OpenVPNEditModal successfully PUTs the update. Refresh the
// list so the row reflects the new values, then close the modal.
const onInterfaceUpdated = async () => {
  await loadInterfaces()
  showEditModal.value = false
  editingInterface.value = null
}

const confirmDeleteInterface = async (iface) => {
  // Check if interface has clients - block deletion if so
  if (iface.client_count > 0) {
    blockedInterface.value = iface
    blockedClientCount.value = iface.client_count
    blockedInterfacesList.value = []
    deleteBlockedModalOpen.value = true
    return
  }

  const confirmed = await showConfirm({
    title: tr('Delete Interface?'),
    message: tr("Are you sure you want to delete the interface \"{0}\"?\n\nThis action cannot be undone.", [iface.interface_name]),
    confirmText: tr('Delete'),
    cancelText: tr('Cancel'),
    danger: true
  })

  if (!confirmed) return

  try {
    await deleteOpenVPNInterface(iface.id)
    await loadInterfaces()
    showToast(tr('Interface "{0}" deleted', [iface.interface_name]), 'success')
  } catch (error) {
    if (isSiteOffline(error)) {
      await removeFromConsoleOnly([iface])
      return
    }
    console.error('Failed to delete interface:', error)
    showAlert({
      title: tr('Delete Failed'),
      message: tr("Could not delete interface \"{0}\":\n{1}", [iface.interface_name, error.message || tr('Unknown error')]),
      type: 'error'
    })
  }
}

const closeDeleteBlockedModal = () => {
  deleteBlockedModalOpen.value = false
  blockedInterface.value = null
  blockedClientCount.value = 0
  blockedInterfacesList.value = []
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

  // Check if any selected interface has clients
  const interfacesWithClients = selectedInterfaces.value.filter(i => i.client_count > 0)
  if (interfacesWithClients.length > 0) {
    blockedInterface.value = null
    blockedClientCount.value = 0
    blockedInterfacesList.value = interfacesWithClients
    deleteBlockedModalOpen.value = true
    return
  }

  const confirmed = await showConfirm({
    title: tr('Delete {0} Interface{1}?', [count, count > 1 ? 's' : '']),
    message: tr("Are you sure you want to delete {0} selected interface{1}?\n\nThis action cannot be undone.", [count, count > 1 ? 's' : '']),
    confirmText: tr('Delete All'),
    cancelText: tr('Cancel'),
    danger: true
  })

  if (!confirmed) return

  const interfaceNames = selectedInterfaces.value.map(i => i.interface_name).join(', ')

  try {
    // Delete all selected interfaces in parallel. Interfaces on an offline
    // site are refused by the gateway; they are collected and offered for a
    // console-only removal once, after the others are done.
    const offline = []
    await Promise.all(
      selectedInterfaces.value.map(iface => deleteOpenVPNInterface(iface.id).catch((err) => {
        if (!isSiteOffline(err)) throw err
        offline.push(iface)
      }))
    )

    clearSelection()
    await loadInterfaces()
    if (offline.length < count) {
      const done = selectedNamesExcept(interfaceNames, offline)
      showToast(tr('{0} interface{1} deleted: {2}', [count - offline.length, count - offline.length > 1 ? 's' : '', done]), 'success')
    }
    if (offline.length) await removeFromConsoleOnly(offline)
  } catch (error) {
    console.error('Failed to delete interfaces:', error)
    showAlert({
      title: tr('Delete Failed'),
      message: tr("Some interfaces could not be deleted:\n{0}", [error.message || tr('Unknown error')]),
      type: 'error'
    })
    // Reload to refresh state
    await loadInterfaces()
  }
}

// Names from the comma-joined list that are not in the offline set.
const selectedNamesExcept = (joined, offline) => {
  const skip = new Set(offline.map(i => i.interface_name))
  return joined.split(', ').filter(n => !skip.has(n)).join(', ')
}

// The gateway refused these because their site is offline. Removing them
// from the console only is the admin's explicit choice.
const removeFromConsoleOnly = async (ifaces) => {
  const names = ifaces.map(i => i.interface_name).join(', ')
  if (!(await confirmConsoleOnly(names))) return
  try {
    await Promise.all(ifaces.map(i => deleteOpenVPNInterface(i.id, { force: true })))
    showToast(tr('Removed from the console: {0}. They still run on their site.', [names]), 'warning')
  } catch (error) {
    showAlert({ title: tr('Delete Failed'), message: error.message || tr('Unknown error'), type: 'error' })
  }
  await loadInterfaces()
}

const getStatusClass = (status) => {
  const statusInfo = formatStatus(status)
  return `${statusInfo.bgColor} ${statusInfo.textColor} ring-1 ring-inset ${statusInfo.ringColor}`
}

// Console-kit status pill for non-active states in the table (active uses .st-active).
const statusPillClass = (status) => {
  switch ((status || '').toLowerCase()) {
    case 'inactive':
    case 'stopped':
      return 'pill off'
    case 'error':
    case 'failed':
      return 'pill err'
    default:
      return 'pill warn'
  }
}

// Role display helper functions (matching WireGuard UI)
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
      return GlobeAltIcon
    default:
      return ServerIcon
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
      return 'bg-surface-secondary text-text-secondary ring-border'
  }
}

const getRoleDisplay = (iface) => {
  const role = iface.interface_role || iface.interface_type || 'server'
  if (role.toLowerCase() === 'overlay_providers') {
    return tr('Overlay\nProviders')
  }
  if (role.toLowerCase() === 'overlay_clients') {
    return tr('Overlay\nClients')
  }
  return wordTitle(role)
}

const getModeBadgeClass = (iface) => {
  const mode = iface.interface_mode || iface.interface_type || 'server'
  switch (mode.toLowerCase()) {
    case 'server':
      return 'bg-secondary-50 text-secondary-700 ring-secondary-600/20 dark:bg-secondary-900/20 dark:text-secondary-400 dark:ring-secondary-400/30'
    case 'client':
      return 'bg-secondary-50 text-secondary-700 ring-secondary-600/20 dark:bg-secondary-900/20 dark:text-secondary-400 dark:ring-secondary-400/30'
    case 'hybrid':
      return 'bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-900/20 dark:text-warning-400 dark:ring-warning-400/30'
    default:
      return 'bg-surface-secondary text-text-secondary ring-border'
  }
}

const getModeDisplay = (iface) => {
  const mode = iface.interface_mode || iface.interface_type || 'server'
  return wordTitle(mode)
}

// Shorten an IPv6 address/CIDR for table display: a /64 gateway address such as
// "fd57:42:42::ffff:ffff:ffff:ffff/64" is collapsed to its network prefix
// "fd57:42:42::/64". The full value is preserved and surfaced via a hover title.
// Non-/64 or unparseable inputs are returned unchanged.
const shortenIPv6 = (cidr) => {
  if (!cidr || !cidr.includes(':')) return cidr || ''
  const [addr, prefix] = cidr.split('/')
  if (prefix !== '64') return cidr
  let groups
  if (addr.includes('::')) {
    const [head, tail] = addr.split('::')
    const headGroups = head ? head.split(':') : []
    const tailGroups = tail ? tail.split(':') : []
    const missing = 8 - headGroups.length - tailGroups.length
    if (missing < 0) return cidr
    groups = [...headGroups, ...Array(missing).fill('0'), ...tailGroups]
  } else {
    groups = addr.split(':')
  }
  if (groups.length < 4) return cidr
  const net = groups.slice(0, 4).map(g => g.replace(/^0+/, '') || '0')
  while (net.length > 1 && net[net.length - 1] === '0') net.pop()
  return net.join(':') + '::/64'
}

// Reset to page 1 whenever filters change so stale page offsets don't show blank pages
watch(filters, () => { currentPage.value = 1 }, { deep: true })

onMounted(() => {
  loadInterfaces()
})
</script>

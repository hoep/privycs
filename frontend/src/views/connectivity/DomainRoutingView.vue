<template>
  <div class="min-h-screen">
    <!-- Connectivity Header with Tabs -->
    <div>
      <div>
        <div class="phead">
          <div>
            <span class="k">[ CONNECTIVITY ]</span>
            <h1>Connectivity</h1>
            <p class="sub">Manage networks, routing templates, and agent assignments</p>
          </div>
          <div class="phact">
            <button v-if="activeSubTab === 0" @click="openCreateRuleModal()" class="btn btn-primary btn-sm">
              <PlusIcon aria-hidden="true" />
              Add Routing Rule
            </button>
            <button v-else @click="openCreateTemplateModal()" class="btn btn-primary btn-sm">
              <PlusIcon aria-hidden="true" />
              Create Template
            </button>
          </div>
        </div>

        <!-- Tabs -->
        <nav data-tabs="conn" class="tabs">
          <router-link to="/connectivity/networks" class="tab" :class="{ active: $route.path === '/connectivity/networks' }">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/></svg>
            Networks
          </router-link>
          <router-link to="/connectivity/network-groups" class="tab" :class="{ active: $route.path === '/connectivity/network-groups' }">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M12 3l9 5-9 5-9-5zM3 13l9 5 9-5"/></svg>
            Network Groups
          </router-link>
          <router-link to="/connectivity/templates" class="tab" :class="{ active: $route.path === '/connectivity/templates' }">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M9 4v16M15 4v16M3 9h18M3 15h18"/></svg>
            Route Templates
          </router-link>
          <router-link to="/connectivity/groups" class="tab" :class="{ active: $route.path === '/connectivity/groups' }">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="4" y="4" width="16" height="7" rx="1.5"/><rect x="4" y="14" width="16" height="6" rx="1.5"/></svg>
            Agent Groups
          </router-link>
          <router-link to="/connectivity/assignments" class="tab" :class="{ active: $route.path === '/connectivity/assignments' }">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M7 7h11l-3-3M17 17H6l3 3"/></svg>
            Assignments
          </router-link>
          <router-link to="/connectivity/domain-routing" class="tab" :class="{ active: $route.path === '/connectivity/domain-routing' }">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18"/></svg>
            Domain Routing
          </router-link>
          <router-link to="/connectivity/services" class="tab" :class="{ active: $route.path === '/connectivity/services' }">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><ellipse cx="12" cy="6" rx="8" ry="3"/><path d="M4 6v6c0 1.7 3.6 3 8 3s8-1.3 8-3V6M4 12v6c0 1.7 3.6 3 8 3s8-1.3 8-3v-6"/></svg>
            Services
          </router-link>
        </nav>
      </div>
    </div>

    <!-- Content -->
    <div class="pb-8">
        <!-- KPI strip -->
        <div class="dx-kpis" style="grid-template-columns:repeat(4,1fr)">
          <div class="dx-kpi">
            <div class="top"><span class="l">Total Groups</span><span class="mk"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/></svg></span></div>
            <div class="v">{{ groups.length }}</div>
            <div class="d">Domain routing groups configured</div>
          </div>
          <div class="dx-kpi">
            <div class="top"><span class="l">Active Groups</span><span class="mk"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M8 12l3 3 5-6"/></svg></span></div>
            <div class="v">{{ activeGroups }}</div>
            <div class="d">Currently routing traffic</div>
          </div>
          <div class="dx-kpi">
            <div class="top"><span class="l">Total Domains</span><span class="mk"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18"/></svg></span></div>
            <div class="v">{{ totalDomains }}</div>
            <div class="d">Domain patterns configured</div>
          </div>
          <div class="dx-kpi" style="--acc:linear-gradient(90deg,#7fd0ff,transparent)">
            <div class="top"><span class="l">Active Exits</span><span class="mk" style="background:rgba(59,130,246,.12);color:#7fd0ff"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M7 7h11l-3-3M17 17H6l3 3"/></svg></span></div>
            <div class="v">{{ activeExits }}</div>
            <div class="d">Unique exit points in use</div>
          </div>
        </div>

        <!-- Sub-tabs: Routing Rules / Service Templates -->
        <div class="subtabs">
          <button @click="activeSubTab = 0" class="subtab" :class="{ on: activeSubTab === 0 }">
            Routing Rules <span class="c">{{ groups.length }}</span>
          </button>
          <button @click="activeSubTab = 1" class="subtab" :class="{ on: activeSubTab === 1 }">
            Service Templates <span class="c">{{ templates.length }}</span>
          </button>
        </div>

            <!-- ============================================================ -->
            <!-- Tab A: Routing Rules Table -->
            <!-- ============================================================ -->
            <div v-show="activeSubTab === 0">
              <!-- Loading -->
              <div v-if="loading" class="panel" style="margin:0">
                <div class="px-4 py-12 text-center">
                  <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-r-transparent" style="border-color:var(--teal);border-right-color:transparent"></div>
                  <p class="mt-2 text-sm" style="color:var(--fg-3)">Loading groups...</p>
                </div>
              </div>

              <!-- Empty State -->
              <div v-else-if="groups.length === 0" class="panel" style="margin:0">
                <div class="px-4 py-12 text-center">
                  <GlobeAltIcon class="mx-auto h-12 w-12" style="color:var(--fg-4)" />
                  <h3 class="mt-2 text-sm font-semibold text-text">No Routing Rules</h3>
                  <p class="mt-1 text-sm" style="color:var(--fg-3)">Add a routing rule to start directing domain traffic through VPN exits or the default gateway.</p>
                  <div class="mt-6">
                    <button @click="openCreateRuleModal()" class="btn btn-sm btn-primary">
                      <PlusIcon aria-hidden="true" />
                      Add Routing Rule
                    </button>
                  </div>
                </div>
              </div>

              <!-- Groups Table -->
              <div v-else class="panel" style="margin:0">
                <div class="ph">
                  <div>
                    <h3>Routing Rules</h3>
                    <div style="font-size:12px;color:var(--fg-3);margin-top:3px">{{ filteredGroups.length }} routing rule(s)</div>
                  </div>
                  <!-- Agent filter (real agents only) -->
                  <div class="ph-filter">
                    <Menu as="div" class="relative">
                      <MenuButton class="linp relative cursor-pointer text-left flex items-center justify-between" style="min-width:200px;padding-right:36px">
                        <span :class="agentFilter ? '' : 'text-text-secondary'">{{ agentFilter || 'All agents' }}</span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-3"><ChevronDownIcon class="h-5 w-5" style="color:var(--fg-4)" /></span>
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                        <MenuItems class="absolute right-0 z-[9999] mt-1 max-h-60 overflow-auto origin-top-right dx-menu">
                          <MenuItem v-slot="{ active }">
                            <button @click="agentFilter = ''" :class="[{ active }, agentFilter === '' ? 'font-semibold' : '']">All agents</button>
                          </MenuItem>
                          <MenuItem v-for="agent in sortedAgents" :key="agent.id" v-slot="{ active }">
                            <button @click="agentFilter = agent.id" :class="[{ active }, agentFilter === agent.id ? 'font-semibold' : '']">
                              {{ agent.id }}
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>
                </div>

                <!-- Bulk action bar (shown when >=1 row selected) -->
                <div v-if="selectedGroupCount > 0" class="bulkbar">
                  <span class="bulkcount">{{ selectedGroupCount }} selected</span>
                  <div class="bulkacts">
                    <button @click="openBulkCopyModal()" class="btn btn-sm btn-primary">
                      <DocumentDuplicateIcon aria-hidden="true" />
                      Copy to agent
                    </button>
                    <button @click="clearGroupSelection()" class="btn btn-sm btn-ghost">Clear</button>
                  </div>
                </div>
                <div class="overflow-x-auto">
                  <table class="tbl" style="table-layout:fixed;width:100%">
                    <colgroup>
                      <col style="width:38px" />
                      <col style="width:40px" />
                      <col style="width:17%" />
                      <col style="width:12%" />
                      <col style="width:18%" />
                      <col style="width:9%" />
                      <col style="width:20%" />
                      <col style="width:72px" />
                      <col style="width:128px" />
                    </colgroup>
                    <thead>
                      <tr>
                        <th style="text-align:center">
                          <AppCheckbox
                            :model-value="allFilteredSelected"
                            size="sm"
                            @update:model-value="toggleSelectAllFiltered()"
                            title="Select all (filtered)"
                          />
                        </th>
                        <th></th>
                        <th>
                          <button @click="sortBy('name')" class="sorthead">
                            Service
                            <ChevronDownIcon v-if="sortColumn === 'name' && sortOrder === 'desc'" class="sorticon" />
                            <ChevronUpIcon v-else-if="sortColumn === 'name' && sortOrder === 'asc'" class="sorticon" />
                            <ChevronUpDownIcon v-else class="sorticon sortable" />
                          </button>
                        </th>
                        <th>
                          <button @click="sortBy('agent')" class="sorthead">
                            Agent
                            <ChevronDownIcon v-if="sortColumn === 'agent' && sortOrder === 'desc'" class="sorticon" />
                            <ChevronUpIcon v-else-if="sortColumn === 'agent' && sortOrder === 'asc'" class="sorticon" />
                            <ChevronUpDownIcon v-else class="sorticon sortable" />
                          </button>
                        </th>
                        <th>
                          <button @click="sortBy('description')" class="sorthead">
                            Description
                            <ChevronDownIcon v-if="sortColumn === 'description' && sortOrder === 'desc'" class="sorticon" />
                            <ChevronUpIcon v-else-if="sortColumn === 'description' && sortOrder === 'asc'" class="sorticon" />
                            <ChevronUpDownIcon v-else class="sorticon sortable" />
                          </button>
                        </th>
                        <th>Layers</th>
                        <th>
                          <button @click="sortBy('route')" class="sorthead">
                            Route Through
                            <ChevronDownIcon v-if="sortColumn === 'route' && sortOrder === 'desc'" class="sorticon" />
                            <ChevronUpIcon v-else-if="sortColumn === 'route' && sortOrder === 'asc'" class="sorticon" />
                            <ChevronUpDownIcon v-else class="sorticon sortable" />
                          </button>
                        </th>
                        <th>
                          <button @click="sortBy('status')" class="sorthead">
                            Status
                            <ChevronDownIcon v-if="sortColumn === 'status' && sortOrder === 'desc'" class="sorticon" />
                            <ChevronUpIcon v-else-if="sortColumn === 'status' && sortOrder === 'asc'" class="sorticon" />
                            <ChevronUpDownIcon v-else class="sorticon sortable" />
                          </button>
                        </th>
                        <th style="text-align:right">Actions</th>
                      </tr>
                    </thead>
                    <tbody>
                      <template v-for="group in paginatedGroups" :key="group.id">
                        <!-- Main Row -->
                        <tr>
                          <td style="text-align:center">
                            <AppCheckbox
                              :model-value="isGroupSelected(group.id)"
                              size="sm"
                              @update:model-value="toggleGroupSelected(group.id)"
                              :title="`Select ${group.group_name}`"
                            />
                          </td>
                          <td>
                            <button class="exptog" @click="toggleExpand(group.id)">
                              <ChevronRightIcon :class="['transition-transform', expandedGroups[group.id] ? 'rotate-90' : '']" />
                            </button>
                          </td>
                          <td>
                            <div class="ent">
                              <span class="svc-ico"><component :is="getServiceIcon(group)" /></span>
                              <b>{{ group.group_name }}</b>
                            </div>
                          </td>
                          <td>
                            <span class="mono-cell">{{ agentName(group.agent_id) }}</span>
                          </td>
                          <td>
                            <span class="mono-cell desc-2">{{ group.description || '-' }}</span>
                          </td>
                          <td>
                            <div class="layers">
                              <span v-if="group.dns_intercept_enabled !== false" class="lg" title="DNS Interception">DNS</span>
                              <span v-if="group.auto_resolve_enabled !== false || group.conntrack_discovery_enabled" class="lg">
                                <template v-if="group.auto_resolve_enabled !== false">Resolve</template>
                                <span v-if="group.conntrack_discovery_enabled" class="ct" title="Conntrack Discovery">CT</span>
                              </span>
                            </div>
                          </td>
                          <td>
                            <div class="rthru">
                              <span class="ex" :title="formatRouteThrough(group)">
                                <ProtocolLogo :protocol="group.exit_protocol" size="sm" :class="protocolLogoColor(group.exit_protocol)" :title="group.exit_protocol" class="flex-shrink-0" />
                                <span class="truncate">{{ formatRouteThrough(group) }}</span>
                                <template v-if="resolveExit(group)">
                                  <!-- Live connected/disconnected dot.
                                       Uses is_connected from the new
                                       UI-endpoint response; falls back
                                       to health_status for exits whose
                                       connection state is not reported. -->
                                  <span :class="['inline-block w-1.5 h-1.5 rounded-full flex-shrink-0', exitDotClass(resolveExit(group))]" :title="exitDotTitle(resolveExit(group))"></span>
                                </template>
                              </span>
                              <span v-if="resolveExit(group)" class="loc">
                                <FlagIcon
                                  v-if="resolveExit(group).country_code"
                                  :country-code="resolveExit(group).country_code"
                                  size="sm"
                                  :show-tooltip="false"
                                  class="flex-shrink-0"
                                />
                                <span v-if="resolveExit(group).endpoint" class="truncate">{{ resolveExit(group).endpoint }}</span>
                                <span v-else-if="resolveExit(group).city" class="truncate">{{ resolveExit(group).city }}<span v-if="resolveExit(group).country_code">, {{ resolveExit(group).country_code }}</span></span>
                                <span v-if="resolveExit(group).latency_ms > 0" class="tabular-nums flex-shrink-0">{{ resolveExit(group).latency_ms.toFixed(1) }}ms</span>
                              </span>
                              <span v-if="groupProblem(group)" class="prob" :title="groupProblem(group)">{{ groupProblem(group) }}</span>
                              <span v-else-if="groupPending(group)" class="loc">Waiting for the site</span>
                            </div>
                          </td>
                          <td>
                            <Switch
                              :model-value="group.enabled"
                              @update:model-value="toggleGroup(group)"
                              :class="['tog', group.enabled ? '' : 'off']"
                            >
                              <span class="sr-only">Toggle</span>
                            </Switch>
                          </td>
                          <td style="text-align:right">
                            <div class="rowacts">
                              <AppTooltip text="Edit">
                                <button @click="openEditRuleModal(group)" title="Edit">
                                  <PencilIcon />
                                </button>
                              </AppTooltip>
                              <AppTooltip text="Sync">
                                <button @click="syncGroupToAgent(group.id)" title="Sync">
                                  <ArrowPathIcon />
                                </button>
                              </AppTooltip>
                              <!-- Only shown for synced copies (carry a source_group_id). -->
                              <AppTooltip v-if="group.source_group_id" text="Sync learned IPs from source">
                                <button @click="syncLearnedForGroup(group)" :disabled="syncingLearnedGroupId === group.id" title="Sync learned IPs">
                                  <CloudArrowDownIcon v-if="syncingLearnedGroupId !== group.id" />
                                  <ArrowPathIcon v-else class="animate-spin" />
                                </button>
                              </AppTooltip>
                              <AppTooltip text="Test routing rules">
                                <button @click="runTestGroup(group)" :disabled="testingGroupId === group.id" title="Test">
                                  <BeakerIcon v-if="testingGroupId !== group.id" />
                                  <ArrowPathIcon v-else class="animate-spin" />
                                </button>
                              </AppTooltip>
                              <AppTooltip text="Copy to agent">
                                <button @click="openCopyModal(group)" title="Copy to agent">
                                  <DocumentDuplicateIcon />
                                </button>
                              </AppTooltip>
                              <AppTooltip text="Delete">
                                <button class="del" @click="confirmDeleteGroup(group)" title="Delete">
                                  <TrashIcon />
                                </button>
                              </AppTooltip>
                            </div>
                          </td>
                        </tr>

                        <!-- Expanded Row: Domain List -->
                        <tr v-if="expandedGroups[group.id]">
                          <td colspan="9" style="background:var(--surface-2)">
                            <div class="ml-7">
                              <div class="flex flex-wrap gap-1.5 mb-2">
                                <span v-for="rule in (group.rules || [])" :key="rule.id" class="inline-flex items-center gap-x-1 rounded-full bg-background px-2.5 py-1 text-xs font-mono text-text ring-1 ring-inset ring-border group/chip">
                                  {{ rule.domain_pattern }}
                                  <button @click="removeDomainRule(rule.id)" class="opacity-0 group-hover/chip:opacity-100 -mr-0.5 ml-0.5 text-error-400 hover:text-error-600 transition-opacity">
                                    <XMarkIcon class="w-3 h-3" />
                                  </button>
                                </span>
                                <span v-if="(group.rules || []).length === 0" class="text-xs text-text-tertiary">No domains configured</span>
                              </div>
                              <div class="flex items-center space-x-2 mt-2">
                                <input
                                  v-model="newDomainInputs[group.id]"
                                  @keyup.enter="addDomainToGroup(group.id)"
                                  type="text"
                                  placeholder="Domain or IPv4 network"
                                  class="linp"
                                  style="width:16rem"
                                />
                                <button @click="addDomainToGroup(group.id)" class="btn btn-primary" style="padding:11px 18px">
                                  Add
                                </button>
                              </div>
                            </div>
                          </td>
                        </tr>
                      </template>
                    </tbody>
                  </table>
                </div>
                <div class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0;display:flex;align-items:center;justify-content:space-between">
                  <span class="mono" style="font-size:11px;color:var(--fg-4)">Showing {{ rulesShowingFrom }} to {{ rulesShowingTo }} of {{ sortedGroups.length }} rule(s)</span>
                  <div v-if="rulesTotalPages > 1" class="flex items-center space-x-2">
                    <button @click="rulesPage--" :disabled="rulesPage <= 1" class="btn btn-sm btn-ghost">Previous</button>
                    <button @click="rulesPage++" :disabled="rulesPage >= rulesTotalPages" class="btn btn-sm btn-ghost">Next</button>
                  </div>
                </div>
              </div>
            </div>

            <!-- ============================================================ -->
            <!-- Tab B: Service Templates Table -->
            <!-- ============================================================ -->
            <div v-show="activeSubTab === 1">
              <!-- Loading -->
              <div v-if="templatesLoading" class="panel" style="margin:0">
                <div class="px-4 py-12 text-center">
                  <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-r-transparent" style="border-color:var(--teal);border-right-color:transparent"></div>
                  <p class="mt-2 text-sm" style="color:var(--fg-3)">Loading templates...</p>
                </div>
              </div>

              <!-- Empty State -->
              <div v-else-if="templates.length === 0" class="empty">
                <div class="ic"><Square3Stack3DIcon /></div>
                <h3>No Service Templates</h3>
                <p>Service templates are domain pools that can be used when creating routing rules.</p>
              </div>

              <!-- Templates Table -->
              <div v-else class="panel" style="margin:0">
                <div class="ph">
                  <div>
                    <h3>Service Templates</h3>
                    <div style="font-size:12px;color:var(--fg-3);margin-top:3px">{{ templates.length }} template(s)</div>
                  </div>
                </div>
                <div class="overflow-x-auto">
                  <table class="tbl" style="table-layout:fixed;width:100%">
                    <colgroup>
                      <col style="width:42%" />
                      <col style="width:16%" />
                      <col style="width:16%" />
                      <col style="width:14%" />
                      <col style="width:128px" />
                    </colgroup>
                    <thead>
                      <tr>
                        <th>
                          <button @click="templateSortBy('name')" class="sorthead">
                            Service
                            <ChevronDownIcon v-if="templateSortColumn === 'name' && templateSortOrder === 'desc'" class="sorticon" />
                            <ChevronUpIcon v-else-if="templateSortColumn === 'name' && templateSortOrder === 'asc'" class="sorticon" />
                            <ChevronUpDownIcon v-else class="sorticon sortable" />
                          </button>
                        </th>
                        <th>
                          <button @click="templateSortBy('category')" class="sorthead">
                            Category
                            <ChevronDownIcon v-if="templateSortColumn === 'category' && templateSortOrder === 'desc'" class="sorticon" />
                            <ChevronUpIcon v-else-if="templateSortColumn === 'category' && templateSortOrder === 'asc'" class="sorticon" />
                            <ChevronUpDownIcon v-else class="sorticon sortable" />
                          </button>
                        </th>
                        <th>
                          <button @click="templateSortBy('domains')" class="sorthead">
                            Domains
                            <ChevronDownIcon v-if="templateSortColumn === 'domains' && templateSortOrder === 'desc'" class="sorticon" />
                            <ChevronUpIcon v-else-if="templateSortColumn === 'domains' && templateSortOrder === 'asc'" class="sorticon" />
                            <ChevronUpDownIcon v-else class="sorticon sortable" />
                          </button>
                        </th>
                        <th>
                          <button @click="templateSortBy('type')" class="sorthead">
                            Type
                            <ChevronDownIcon v-if="templateSortColumn === 'type' && templateSortOrder === 'desc'" class="sorticon" />
                            <ChevronUpIcon v-else-if="templateSortColumn === 'type' && templateSortOrder === 'asc'" class="sorticon" />
                            <ChevronUpDownIcon v-else class="sorticon sortable" />
                          </button>
                        </th>
                        <th style="text-align:right">Actions</th>
                      </tr>
                    </thead>
                    <tbody>
                      <template v-for="tmpl in paginatedTemplates" :key="tmpl.id">
                        <tr>
                          <td>
                            <div class="ent">
                              <button class="exptog" @click="toggleTemplateExpand(tmpl.id)">
                                <ChevronRightIcon :class="['transition-transform', expandedTemplates[tmpl.id] ? 'rotate-90' : '']" />
                              </button>
                              <span class="svc-ico"><component :is="getTemplateIcon(tmpl)" /></span>
                              <div>
                                <b>{{ tmpl.display_name }}</b>
                                <small>{{ tmpl.description || '-' }}</small>
                              </div>
                            </div>
                          </td>
                          <td>
                            <span class="cnt-pill">{{ tmpl.category }}</span>
                          </td>
                          <td>
                            <span class="badge-on">{{ (tmpl.domains || []).length }} domains</span>
                          </td>
                          <td>
                            <span v-if="tmpl.is_builtin" class="typ remote">Built-in</span>
                            <span v-else class="cnt-pill">Custom</span>
                          </td>
                          <td style="text-align:right">
                            <div class="rowacts">
                              <AppTooltip text="Edit">
                                <button @click="openEditTemplateModal(tmpl)" title="Edit">
                                  <PencilIcon />
                                </button>
                              </AppTooltip>
                              <button v-if="!tmpl.is_builtin" class="del" @click="confirmDeleteTemplate(tmpl)" title="Delete">
                                <TrashIcon />
                              </button>
                            </div>
                          </td>
                        </tr>

                        <!-- Expanded Row: Template Domains -->
                        <tr v-if="expandedTemplates[tmpl.id]">
                          <td colspan="5" style="background:var(--surface-2)">
                            <div class="ml-7">
                              <div class="flex flex-wrap gap-1.5 mb-2">
                                <span v-for="domain in (tmpl.domains || [])" :key="domain.id" class="inline-flex items-center gap-x-1 rounded-full bg-background px-2.5 py-1 text-xs font-mono text-text ring-1 ring-inset ring-border group/chip">
                                  {{ domain.domain_pattern }}
                                  <button @click="removeTemplateDomainEntry(domain.id)" class="opacity-0 group-hover/chip:opacity-100 -mr-0.5 ml-0.5 text-error-400 hover:text-error-600 transition-opacity">
                                    <XMarkIcon class="w-3 h-3" />
                                  </button>
                                </span>
                                <span v-if="(tmpl.domains || []).length === 0" class="text-xs text-text-tertiary">No domains configured</span>
                              </div>
                              <div class="flex items-center space-x-2 mt-2">
                                <input
                                  v-model="newTemplateDomainInputs[tmpl.id]"
                                  @keyup.enter="addDomainToTemplate(tmpl.id)"
                                  type="text"
                                  placeholder="Domain or IPv4 network"
                                  class="linp"
                                  style="width:16rem"
                                />
                                <button @click="addDomainToTemplate(tmpl.id)" class="btn btn-sm btn-primary">
                                  Add
                                </button>
                              </div>
                            </div>
                          </td>
                        </tr>
                      </template>
                    </tbody>
                  </table>
                </div>
                <div class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0;display:flex;align-items:center;justify-content:space-between">
                  <span class="mono" style="font-size:11px;color:var(--fg-4)">Showing {{ templatesShowingFrom }} to {{ templatesShowingTo }} of {{ sortedTemplates.length }} template(s)</span>
                  <div v-if="templatesTotalPages > 1" class="flex items-center space-x-2">
                    <button @click="templatesPage--" :disabled="templatesPage <= 1" class="btn btn-sm btn-ghost">Previous</button>
                    <button @click="templatesPage++" :disabled="templatesPage >= templatesTotalPages" class="btn btn-sm btn-ghost">Next</button>
                  </div>
                </div>
              </div>
            </div>

    </div>

    <!-- ================================================================ -->
    <!-- Create/Edit Routing Rule Modal -->
    <!-- ================================================================ -->
    <TransitionRoot as="template" :show="showRuleModal">
      <Dialog as="div" class="relative z-50" @close="showRuleModal = false">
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
              <DialogPanel class="dlg dlg--md">
                <div class="dlg-head">
                  <span class="gi">
                    <ArrowsRightLeftIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> DOMAIN ROUTING <span class="br">]</span></span>
                    <DialogTitle as="h3">{{ editingGroupId ? 'Edit Routing Rule' : 'Add Routing Rule' }}</DialogTitle>
                    <p class="sub">{{ editingGroupId ? 'Update the routing rule configuration.' : 'Route domain traffic through a VPN exit or the default gateway.' }}</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showRuleModal = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <div class="dlg-body">
                    <!-- Agent Selector (create only) -->
                    <div v-if="!editingGroupId" style="margin-bottom:18px">
                      <label class="flabel">Agent</label>
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn">
                          <span class="truncate">{{ ruleForm.agentId || 'Select agent...' }}</span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                          <MenuItems class="seldrop">
                            <MenuItem v-for="agent in sortedAgents" :key="agent.id" v-slot="{ active }">
                              <button type="button" @click="ruleForm.agentId = agent.id" :class="['selopt', active ? 'selopt-active' : '', ruleForm.agentId === agent.id ? 'selopt-sel' : '']">
                                <span class="truncate">{{ agent.id }}</span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>

                    <!-- Template Selector (create only) -->
                    <div v-if="!editingGroupId" style="margin-bottom:18px">
                      <label class="flabel">Service Template</label>
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn">
                          <span class="truncate">{{ ruleForm.templateId ? (templates.find(t => t.id === ruleForm.templateId)?.display_name || 'Select...') : 'None (custom)' }}</span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                          <MenuItems class="seldrop">
                            <MenuItem v-slot="{ active }">
                              <button type="button" @click="ruleForm.templateId = 0; onTemplateSelect()" :class="['selopt', active ? 'selopt-active' : '', ruleForm.templateId === 0 ? 'selopt-sel' : '']">
                                <span class="truncate">None (custom)</span>
                              </button>
                            </MenuItem>
                            <MenuItem v-for="tmpl in sortedTemplatesForSelect" :key="tmpl.id" v-slot="{ active }">
                              <button
                                type="button"
                                @click="ruleForm.templateId = tmpl.id; onTemplateSelect()"
                                :class="['selopt', active ? 'selopt-active' : '', ruleForm.templateId === tmpl.id ? 'selopt-sel' : '']"
                              >
                                <span class="truncate">{{ tmpl.display_name }} ({{ (tmpl.domains || []).length }} domains){{ usedTemplateIdsForAgent.has(tmpl.id) ? ' (already used, needs another name)' : '' }}</span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>

                    <div class="f2" style="margin-bottom:18px">
                      <div>
                        <label class="flabel">Name</label>
                        <input v-model="ruleForm.groupName" type="text" placeholder="e.g., Netflix US" class="inp" />
                      </div>
                      <div>
                        <label class="flabel">Description</label>
                        <input v-model="ruleForm.description" type="text" placeholder="Optional description" class="inp" />
                      </div>
                    </div>

                    <!-- Route Target -->
                    <div style="margin-bottom:18px">
                      <AppRadioGroup
                        v-model="ruleForm.exitProtocol"
                        label="Route Through"
                        :options="[
                          { value: 'default', label: 'Default Gateway', description: 'Route through the system\'s default internet connection' },
                          { value: 'vpn', label: 'VPN Exit Point', description: 'Route through a specific VPN tunnel' },
                        ]"
                      />

                      <!-- VPN Exit Selector (shown when VPN selected) -->
                      <div v-if="ruleForm.exitProtocol === 'vpn'" class="mt-2 ml-8">
                        <Menu as="div" class="relative">
                          <MenuButton class="sel selbtn">
                            <span class="truncate">{{ ruleForm.exitSelection ? formatExitLabel(availableExits.find(e => `${e.protocol}:${e.exit_id}` === ruleForm.exitSelection) || {}) || ruleForm.exitSelection : 'Select VPN exit...' }}</span>
                            <ChevronDownIcon class="selchev" aria-hidden="true" />
                          </MenuButton>
                          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                            <MenuItems class="seldrop">
                              <MenuItem v-for="exit in sortedAvailableExits" :key="`${exit.protocol}-${exit.exit_id}`" v-slot="{ active }">
                                <button
                                  type="button"
                                  @click="ruleForm.exitSelection = `${exit.protocol}:${exit.exit_id}`"
                                  :class="['selopt', active ? 'selopt-active' : '', ruleForm.exitSelection === `${exit.protocol}:${exit.exit_id}` ? 'selopt-sel' : '']"
                                >
                                  <span :class="['inline-block w-2 h-2 rounded-full flex-shrink-0', exitDotClass(exit)]" :title="exitDotTitle(exit)"></span>
                                  <span class="truncate">{{ formatExitLabel(exit) }}</span>
                                </button>
                              </MenuItem>
                            </MenuItems>
                          </transition>
                        </Menu>
                      </div>
                    </div>

                    <!-- Domains Preview (when template selected) -->
                    <div v-if="ruleForm.templateId > 0 && selectedTemplateDomains.length > 0 && !editingGroupId" style="margin-bottom:18px">
                      <label class="flabel">Domains from template</label>
                      <div class="rounded-md p-3 max-h-32 overflow-y-auto" style="background:var(--surface-2)">
                        <div class="flex flex-wrap gap-1.5">
                          <span v-for="d in selectedTemplateDomains" :key="d" class="inline-flex items-center rounded-full bg-background px-2 py-0.5 text-xs font-mono text-text ring-1 ring-inset ring-border">
                            {{ d }}
                          </span>
                        </div>
                      </div>
                    </div>

                    <!-- Resolution Methods -->
                    <div>
                      <label class="flabel">Resolution Methods</label>
                      <p class="fhint" style="margin-top:0;margin-bottom:12px">Configure which IP discovery mechanisms are active for this group.</p>
                      <div class="space-y-3">
                        <label class="flex items-center justify-between p-3 rounded-lg border border-border cursor-pointer transition-colors" style="background:var(--surface-2)">
                          <div class="flex-1 mr-3">
                            <span class="text-sm font-medium text-text">DNS Interception</span>
                            <p class="text-xs" style="color:var(--fg-3)">Capture DNS queries via dnsmasq for real-time IP discovery</p>
                          </div>
                          <Switch
                            :model-value="ruleForm.dnsInterceptEnabled"
                            @update:model-value="ruleForm.dnsInterceptEnabled = $event"
                            :class="['tog', ruleForm.dnsInterceptEnabled ? '' : 'off']"
                          >
                            <span class="sr-only">Toggle</span>
                          </Switch>
                        </label>
                        <label class="flex items-center justify-between p-3 rounded-lg border border-border cursor-pointer transition-colors" style="background:var(--surface-2)">
                          <div class="flex-1 mr-3">
                            <span class="text-sm font-medium text-text">Auto DNS Resolution</span>
                            <p class="text-xs" style="color:var(--fg-3)">Periodically resolve domains server-side (60s interval)</p>
                          </div>
                          <Switch
                            :model-value="ruleForm.autoResolveEnabled"
                            @update:model-value="ruleForm.autoResolveEnabled = $event"
                            :class="['tog', ruleForm.autoResolveEnabled ? '' : 'off']"
                          >
                            <span class="sr-only">Toggle</span>
                          </Switch>
                        </label>
                        <label class="flex items-center justify-between p-3 rounded-lg border border-border cursor-pointer transition-colors" style="background:var(--surface-2)">
                          <div class="flex-1 mr-3">
                            <span class="text-sm font-medium text-text">Conntrack Discovery</span>
                            <p class="text-xs" style="color:var(--fg-3)">Scan active connections for CDN/OCA IPs via reverse DNS (CPU-intensive)</p>
                          </div>
                          <Switch
                            :model-value="ruleForm.conntrackDiscoveryEnabled"
                            @update:model-value="ruleForm.conntrackDiscoveryEnabled = $event"
                            :class="['tog', ruleForm.conntrackDiscoveryEnabled ? '' : 'off']"
                          >
                            <span class="sr-only">Toggle</span>
                          </Switch>
                        </label>
                      </div>
                    </div>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" @click="showRuleModal = false" class="btn btn-ghost">Cancel</button>
                    <button type="button" @click="saveRule()" :disabled="!canSaveRule || savingRule" class="btn btn-primary">
                      {{ savingRule ? 'Saving...' : (editingGroupId ? 'Update' : 'Create') }}
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- ================================================================ -->
    <!-- Create/Edit Template Modal -->
    <!-- ================================================================ -->
    <TransitionRoot as="template" :show="showTemplateModal">
      <Dialog as="div" class="relative z-50" @close="showTemplateModal = false">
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
              <DialogPanel class="dlg dlg--md">
                <div class="dlg-head">
                  <span class="gi">
                    <RectangleGroupIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> DOMAIN ROUTING <span class="br">]</span></span>
                    <DialogTitle as="h3">{{ editingTemplateId ? 'Edit Template' : 'Create Service Template' }}</DialogTitle>
                    <p class="sub">Define a domain pattern set for routing rules</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showTemplateModal = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <div class="dlg-body">
                    <div style="margin-bottom:18px">
                      <label class="flabel">Name</label>
                      <input v-model="templateForm.name" type="text" placeholder="e.g., HBO Max" class="inp" :disabled="!!editingTemplateId" />
                      <p v-if="editingTemplateId" class="fhint">The name cannot be changed. Lists show the display name.</p>
                    </div>
                    <div style="margin-bottom:18px">
                      <label class="flabel">Display Name</label>
                      <input v-model="templateForm.displayName" type="text" placeholder="e.g., HBO Max" class="inp" />
                    </div>
                    <div style="margin-bottom:18px">
                      <label class="flabel">Description</label>
                      <input v-model="templateForm.description" type="text" placeholder="Optional description" class="inp" />
                    </div>
                    <div class="f2">
                      <div>
                        <label class="flabel">Icon</label>
                        <Menu as="div" class="relative">
                          <MenuButton class="sel selbtn">
                            <span class="truncate">{{ { globe: 'Globe', film: 'Film', play: 'Play', 'musical-note': 'Music' }[templateForm.icon] || 'Globe' }}</span>
                            <ChevronDownIcon class="selchev" aria-hidden="true" />
                          </MenuButton>
                          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                            <MenuItems class="seldrop">
                              <MenuItem v-for="opt in [{value:'globe',label:'Globe'},{value:'film',label:'Film'},{value:'play',label:'Play'},{value:'musical-note',label:'Music'}]" :key="opt.value" v-slot="{ active }">
                                <button type="button" @click="templateForm.icon = opt.value" :class="['selopt', active ? 'selopt-active' : '', templateForm.icon === opt.value ? 'selopt-sel' : '']">
                                  <span class="truncate">{{ opt.label }}</span>
                                </button>
                              </MenuItem>
                            </MenuItems>
                          </transition>
                        </Menu>
                      </div>
                      <div>
                        <label class="flabel">Category</label>
                        <Menu as="div" class="relative">
                          <MenuButton class="sel selbtn">
                            <span class="truncate">{{ { streaming: 'Streaming', social: 'Social', gaming: 'Gaming', custom: 'Custom' }[templateForm.category] || 'Custom' }}</span>
                            <ChevronDownIcon class="selchev" aria-hidden="true" />
                          </MenuButton>
                          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                            <MenuItems class="seldrop">
                              <MenuItem v-for="opt in [{value:'streaming',label:'Streaming'},{value:'social',label:'Social'},{value:'gaming',label:'Gaming'},{value:'custom',label:'Custom'}]" :key="opt.value" v-slot="{ active }">
                                <button type="button" @click="templateForm.category = opt.value" :class="['selopt', active ? 'selopt-active' : '', templateForm.category === opt.value ? 'selopt-sel' : '']">
                                  <span class="truncate">{{ opt.label }}</span>
                                </button>
                              </MenuItem>
                            </MenuItems>
                          </transition>
                        </Menu>
                      </div>
                    </div>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" @click="showTemplateModal = false" class="btn btn-ghost">Cancel</button>
                    <button type="button" @click="saveTemplate()" :disabled="!templateForm.name || savingTemplate" class="btn btn-primary">
                      {{ savingTemplate ? 'Saving...' : (editingTemplateId ? 'Update' : 'Create') }}
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- ================================================================ -->
    <!-- Delete Confirmation Modal -->
    <!-- ================================================================ -->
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
                  <span class="gi">
                    <ExclamationTriangleIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> DOMAIN ROUTING <span class="br">]</span></span>
                    <DialogTitle as="h3">{{ deleteType === 'group' ? 'Delete Routing Rule' : 'Delete Template' }}</DialogTitle>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showDeleteModal = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>
                <div class="dlg-body">
                  <p class="fhint" style="font-family:var(--sans);font-size:13.5px;color:var(--fg-2)">
                    {{ deleteType === 'group'
                      ? `This will remove "${deleteTargetName}" and all its routing rules from the agent.`
                      : `This will permanently delete the "${deleteTargetName}" template.` }}
                  </p>
                </div>
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" @click="showDeleteModal = false" class="btn btn-ghost">Cancel</button>
                    <button type="button" @click="executeDelete()" class="btn btn-danger">Delete</button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
    <!-- ================================================================ -->
    <!-- Copy Routing Rule To Agent Modal -->
    <!-- ================================================================ -->
    <TransitionRoot as="template" :show="showCopyModal">
      <Dialog as="div" class="relative z-50" @close="showCopyModal = false">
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
              <DialogPanel class="dlg dlg--md">
                <div class="dlg-head">
                  <span class="gi">
                    <DocumentDuplicateIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> DOMAIN ROUTING <span class="br">]</span></span>
                    <DialogTitle as="h3">{{ copyMode === 'bulk' ? 'Copy Routing Rules to Agent' : 'Copy Routing Rule to Agent' }}</DialogTitle>
                    <p v-if="copyMode === 'bulk'" class="sub">Duplicate the <b>{{ selectedGroupCount }}</b> selected rule(s) onto another agent and pick the VPN exit valid on that agent.</p>
                    <p v-else class="sub">Duplicate <b>{{ copyForm.sourceGroupName }}</b> onto another agent and pick the VPN exit valid on that agent.</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showCopyModal = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <div class="dlg-body">
                  <!-- Target Agent Selector -->
                  <div style="margin-bottom:18px">
                    <label class="flabel">Target Agent</label>
                    <Menu as="div" class="relative">
                      <MenuButton class="sel selbtn">
                        <span class="truncate">{{ copyForm.targetAgentId || 'Select agent...' }}</span>
                        <ChevronDownIcon class="selchev" aria-hidden="true" />
                      </MenuButton>
                      <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                        <MenuItems class="seldrop">
                          <MenuItem v-for="agent in copyTargetAgents" :key="agent.id" v-slot="{ active }">
                            <button type="button" @click="copyForm.targetAgentId = agent.id" :class="['selopt', active ? 'selopt-active' : '', copyForm.targetAgentId === agent.id ? 'selopt-sel' : '']">
                              <span class="truncate">{{ agent.id }}</span>
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                    <!-- DNS-capability hint: agents without the deployed DNS
                         stack can't run domain routing, so they're hidden. -->
                    <p v-if="copyTargetAgentsExcludedForDns > 0" class="fhint" style="display:flex;align-items:flex-start;gap:6px">
                      <ExclamationTriangleIcon class="h-4 w-4 flex-shrink-0 mt-px" style="color:var(--warn-fg)" />
                      <span>{{ copyTargetAgentsExcludedForDns }} agent(s) hidden — they lack the DNS stack required for domain routing. Deploy the DNS stack from the site's DNS settings to enable them.</span>
                    </p>
                  </div>

                  <!-- Route Target -->
                  <div style="margin-bottom:18px">
                    <AppRadioGroup
                      v-model="copyForm.exitProtocol"
                      label="Route Through (on target agent)"
                      :options="[
                        { value: 'default', label: 'Default Gateway', description: 'Route through the system\'s default internet connection' },
                        { value: 'vpn', label: 'VPN Exit Point', description: 'Route through a specific VPN tunnel on the target agent' },
                      ]"
                    />

                    <!-- VPN Exit Selector (shown when VPN selected) -->
                    <div v-if="copyForm.exitProtocol === 'vpn'" class="mt-2 ml-8">
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn" :disabled="!copyForm.targetAgentId">
                          <span class="truncate">{{ copyForm.exitSelection ? formatExitLabel(copyTargetExits.find(e => `${e.protocol}:${e.exit_id}` === copyForm.exitSelection) || {}) || copyForm.exitSelection : (copyForm.targetAgentId ? 'Select VPN exit...' : 'Select a target agent first') }}</span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>
                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                          <MenuItems class="seldrop">
                            <MenuItem v-if="sortedCopyTargetExits.length === 0" v-slot="{ active }">
                              <button type="button" disabled :class="['selopt', active ? 'selopt-active' : '', 'opacity-50 cursor-not-allowed']">No exits configured on this agent</button>
                            </MenuItem>
                            <MenuItem v-for="exit in sortedCopyTargetExits" :key="`${exit.protocol}-${exit.exit_id}`" v-slot="{ active }">
                              <button
                                type="button"
                                @click="copyForm.exitSelection = `${exit.protocol}:${exit.exit_id}`"
                                :class="['selopt', active ? 'selopt-active' : '', copyForm.exitSelection === `${exit.protocol}:${exit.exit_id}` ? 'selopt-sel' : '']"
                              >
                                <span :class="['inline-block w-2 h-2 rounded-full flex-shrink-0', exitDotClass(exit)]" :title="exitDotTitle(exit)"></span>
                                <span class="truncate">{{ formatExitLabel(exit) }}</span>
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>
                  </div>

                  <!-- Keep learned IPs in sync -->
                  <div>
                    <AppCheckbox v-model="copyForm.keepSynced" size="sm" class="items-start cursor-pointer select-none">
                      <span class="block">
                        <span class="text-sm font-medium text-text">Keep learned IPs in sync</span>
                        <span class="block text-xs mt-0.5" style="color:var(--fg-3)">
                          Continuously merge IPs learned by the source rule into the copy. You can also trigger a manual sync later from the copied rule's actions.
                        </span>
                      </span>
                    </AppCheckbox>
                  </div>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" @click="showCopyModal = false" class="btn btn-ghost">Cancel</button>
                    <button type="button" @click="executeCopy()" :disabled="!canCopy || copying" class="btn btn-primary">
                      {{ copying ? 'Copying...' : 'Copy' }}
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
    <!-- ================================================================ -->
    <!-- Test Results Modal -->
    <!-- ================================================================ -->
    <TransitionRoot as="template" :show="showTestModal">
      <Dialog as="div" class="relative z-50" @close="showTestModal = false">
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
                  <!-- Dynamic status icon (running/pass/fail) — kept as a
                       colored circle rather than the static teal .gi chip so
                       the test outcome stays visible at a glance. -->
                  <div :class="[
                    'w-10 h-10 rounded-full flex items-center justify-center flex-shrink-0',
                    !testRunning && testCompletedCount > 0
                      ? (testAllPassed ? 'bg-success-100 dark:bg-success-900/30' : 'bg-error-100 dark:bg-error-900/30')
                      : 'bg-primary-100 dark:bg-primary-900/30'
                  ]">
                    <CheckCircleIcon v-if="!testRunning && testAllPassed && testCompletedCount > 0" class="w-6 h-6 text-success-600" aria-hidden="true" />
                    <XCircleIcon v-else-if="!testRunning && !testAllPassed && testCompletedCount > 0" class="w-6 h-6 text-error-600" aria-hidden="true" />
                    <BeakerIcon v-else class="w-6 h-6 text-primary-600" aria-hidden="true" />
                  </div>
                  <div>
                    <span class="k"><span class="br">[</span> DOMAIN ROUTING <span class="br">]</span></span>
                    <DialogTitle as="h3">{{ testGroupName }}</DialogTitle>
                    <p class="sub">
                      <template v-if="testRunning && testChecks.length > 0">{{ testCompletedCount }}/{{ testChecks.length }} checks</template>
                      <template v-else-if="testRunning">Initializing...</template>
                      <template v-else-if="testCompletedCount > 0">
                        {{ testAllPassed ? (testHasWarnings ? 'All checks passed (with warnings)' : 'All checks passed') : 'Some checks failed' }}
                      </template>
                    </p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showTestModal = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <div class="dlg-body">
                  <!-- Progress bar -->
                  <div v-if="testRunning && testChecks.length > 0" class="mb-4">
                    <div class="h-1 w-full bg-surface-tertiary rounded-full overflow-hidden">
                      <div class="h-full bg-primary-500 rounded-full transition-all duration-300 ease-out"
                        :style="{ width: (testCompletedCount / testChecks.length * 100) + '%' }"></div>
                    </div>
                  </div>

                  <!-- Check List - ALL checks shown from the start -->
                  <div class="space-y-1 max-h-[28rem] overflow-y-auto" ref="testResultsContainer">
                    <div v-for="(check, idx) in testChecks" :key="idx"
                      :class="[
                        'flex items-start gap-3 px-3 py-2.5 rounded-lg transition-all duration-200',
                        check.status === 'done' && check.result?.status === 'warning' ? 'bg-warning-50/50 dark:bg-warning-900/10' :
                        check.status === 'done' && check.result?.passed ? 'bg-success-50/50 dark:bg-success-900/10' :
                        check.status === 'done' ? 'bg-error-50/50 dark:bg-error-900/10' :
                        check.status === 'running' ? 'bg-primary-50/50 dark:bg-primary-900/10 ring-1 ring-primary-200 dark:ring-primary-800' :
                        'bg-surface-secondary/30'
                      ]">
                      <!-- Status icon -->
                      <div class="flex-shrink-0 mt-0.5">
                        <template v-if="check.status === 'done'">
                          <CheckCircleIcon v-if="check.result?.passed && check.result?.status !== 'warning'" class="w-5 h-5 text-success-500" />
                          <ExclamationTriangleIcon v-else-if="check.result?.status === 'warning'" class="w-5 h-5 text-warning-500" />
                          <XCircleIcon v-else class="w-5 h-5 text-error-500" />
                        </template>
                        <ArrowPathIcon v-else-if="check.status === 'running'" class="w-5 h-5 text-primary-500 animate-spin" />
                        <div v-else class="w-5 h-5 rounded-full border-2 border-border"></div>
                      </div>
                      <!-- Content -->
                      <div class="flex-1 min-w-0">
                        <p :class="[
                          'text-sm font-medium',
                          check.status === 'done' ? 'text-text' :
                          check.status === 'running' ? 'text-primary-700 dark:text-primary-300' :
                          'text-text-tertiary'
                        ]">{{ check.label }}</p>
                        <p v-if="check.status === 'done' && check.result?.detail" class="text-xs text-text-tertiary mt-0.5 break-words font-mono leading-relaxed">{{ check.result.detail }}</p>
                      </div>
                      <!-- Status badge -->
                      <div v-if="check.status === 'done'" class="flex-shrink-0">
                        <span :class="[
                          'inline-flex items-center rounded-full px-1.5 py-0.5 text-xs font-medium',
                          check.result?.status === 'warning' ? 'text-warning-600 dark:text-warning-400' :
                          check.result?.passed ? 'text-success-600 dark:text-success-400' :
                          'text-error-600 dark:text-error-400'
                        ]">
                          {{ check.result?.status === 'warning' ? 'warn' : check.result?.passed ? 'ok' : 'fail' }}
                        </span>
                      </div>
                    </div>
                  </div>
                </div>
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" @click="showTestModal = false" class="btn btn-primary">Close</button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
  </div>
</template>

<script setup>
import { originalMessage, tr } from '@/i18n'
import { ref, computed, onMounted, onBeforeUnmount, reactive, watch, nextTick } from 'vue'
import {
  Switch,
  Dialog, DialogPanel, DialogTitle,
  TransitionRoot, TransitionChild,
  Menu, MenuButton, MenuItem, MenuItems
} from '@headlessui/vue'
import {
  GlobeAltIcon,
  ServerIcon,
  ChevronDownIcon,
  ChevronRightIcon,
  PlusIcon,
  ArrowsRightLeftIcon,
  RectangleGroupIcon,
  CheckCircleIcon,
  ArrowPathIcon,
  TrashIcon,
  XMarkIcon,
  ExclamationTriangleIcon,
  FilmIcon,
  PlayIcon,
  MusicalNoteIcon,
  Square3Stack3DIcon,
  MapIcon,
  PencilIcon,
  BeakerIcon,
  XCircleIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  CircleStackIcon,
  DocumentDuplicateIcon,
  CloudArrowDownIcon
} from '@heroicons/vue/24/outline'
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'
import AppRadioGroup from '@/components/ui/AppRadioGroup.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import { apiRequest } from '@/config/api'
import { apiErrorText } from '@/utils/apiErrorText'
import { useToast } from '@/composables/useToast'
import { useWebSocket } from '@/composables/useWebSocket'
import domainRoutingApi from '@/services/domainRoutingApi'
import { getUnifiedExits, getUnifiedExitsForUI } from '@/services/openvpnOverlayApi'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const { addToast } = useToast()
const { on: wsOn } = useWebSocket()

// ============================================================================
// State
// ============================================================================

const loading = ref(false)
const templatesLoading = ref(false)
const agents = ref([])
const groups = ref([])
const templates = ref([])
const availableExits = ref([])    // for modal (filtered by selected agent)
const allExitsMap = ref({})       // global lookup: "protocol:exit_id" -> exit object
const agentsWithExits = ref(new Set()) // agents whose exits could be loaded

// Real (selectable) agents only — exclude the gateway-host pseudo-agent by id
// (`privycs-system`). Not by is_system_agent: that flag is also true for a REAL
// agent on the gateway host, which must stay selectable. `agents.value` itself
// is left untouched (it may be used elsewhere, e.g. agentName() lookups).
const realAgents = computed(() =>
  (agents.value ?? []).filter(a => a.id !== 'privycs-system' && a.id !== 'system-agent')
)

// Alphabetical (case-insensitive) entity lists for the rule-editor dropdowns.
const sortedAgents = computed(() =>
  [...realAgents.value].sort((a, b) =>
    String(a.id).localeCompare(String(b.id), undefined, { sensitivity: 'base', numeric: true }))
)
const sortedTemplatesForSelect = computed(() =>
  [...(templates.value ?? [])].sort((a, b) =>
    String(a.display_name || '').localeCompare(String(b.display_name || ''), undefined, { sensitivity: 'base', numeric: true }))
)
const sortedAvailableExits = computed(() =>
  [...(availableExits.value ?? [])].sort((a, b) =>
    String(formatExitLabel(a) || '').localeCompare(String(formatExitLabel(b) || ''), undefined, { sensitivity: 'base', numeric: true }))
)
const expandedGroups = reactive({})
const expandedTemplates = reactive({})
const newDomainInputs = reactive({})
const newTemplateDomainInputs = reactive({})
const activeSubTab = ref(0)

// Sort state - Routing Rules
const sortColumn = ref(null)
const sortOrder = ref(null)

const sortBy = (column) => {
  if (sortColumn.value === column) {
    if (sortOrder.value === 'asc') sortOrder.value = 'desc'
    else if (sortOrder.value === 'desc') { sortColumn.value = null; sortOrder.value = null }
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

// Pagination state - Routing Rules
const rulesPage = ref(1)
const rulesPerPage = 20

// Sort state - Templates
const templateSortColumn = ref(null)
const templateSortOrder = ref(null)

const templateSortBy = (column) => {
  if (templateSortColumn.value === column) {
    if (templateSortOrder.value === 'asc') templateSortOrder.value = 'desc'
    else if (templateSortOrder.value === 'desc') { templateSortColumn.value = null; templateSortOrder.value = null }
  } else {
    templateSortColumn.value = column
    templateSortOrder.value = 'asc'
  }
}

// Pagination state - Templates
const templatesPage = ref(1)
const templatesPerPage = 20

// Rule modal state
const showRuleModal = ref(false)
const editingGroupId = ref(null)
const savingRule = ref(false)
const ruleForm = ref({
  agentId: '',
  groupName: '',
  description: '',
  exitProtocol: 'default',
  exitSelection: '',
  templateId: 0,
  dnsInterceptEnabled: true,
  autoResolveEnabled: true,
  conntrackDiscoveryEnabled: false
})

// Template modal state
const showTemplateModal = ref(false)
const editingTemplateId = ref(null)
const savingTemplate = ref(false)
const templateForm = ref({
  name: '',
  displayName: '',
  description: '',
  icon: 'globe',
  category: 'custom'
})

// Test modal state
const showTestModal = ref(false)
const testChecks = ref([])       // { label, status: 'pending'|'running'|'done', result: null|checkObj }
const testGroupName = ref('')
const testingGroupId = ref(null)
const testAllPassed = ref(false)
const testRunning = ref(false)
const testResultsContainer = ref(null)
const testResultQueue = ref([])  // buffered results for staggered display
const testCompletedCount = computed(() => testChecks.value.filter(c => c.status === 'done').length)
const testHasWarnings = computed(() => testChecks.value.some(c => c.result?.status === 'warning'))

// Delete modal state
const showDeleteModal = ref(false)
const deleteType = ref('group')
const deleteTargetId = ref(null)
const deleteTargetName = ref('')

// Copy-to-agent modal state
const showCopyModal = ref(false)
const copying = ref(false)
const copyTargetExits = ref([])   // exits available on the chosen target agent
const copyMode = ref('single')    // 'single' (one row action) | 'bulk' (selected rows)
const copyForm = ref({
  sourceGroupId: null,
  sourceGroupName: '',
  sourceAgentId: '',
  targetAgentId: '',
  exitProtocol: 'default',
  exitSelection: '',
  keepSynced: false
})

// Bulk row-selection state (group ids). A reactive Set keeps membership
// checks O(1); selectedGroupCount drives the bulk action bar visibility.
const selectedGroupIds = ref(new Set())

// Agent filter above the rules table. '' = All agents; otherwise an agent_id.
const agentFilter = ref('')

// ============================================================================
// Computed
// ============================================================================

const activeGroups = computed(() => groups.value.filter(g => g.enabled).length)
const totalDomains = computed(() => groups.value.reduce((sum, g) => sum + (g.rules || []).length, 0))
const activeExits = computed(() => {
  const exitSet = new Set()
  groups.value.filter(g => g.enabled).forEach(g => exitSet.add(`${g.exit_protocol}:${g.exit_id}`))
  return exitSet.size
})

const canSaveRule = computed(() => {
  if (!ruleForm.value.groupName) return false
  if (!editingGroupId.value && !ruleForm.value.agentId) return false
  if (ruleForm.value.exitProtocol === 'default') return true
  if (ruleForm.value.exitProtocol === 'vpn') return !!ruleForm.value.exitSelection
  return false
})

// Agents the source group can be copied onto (exclude the source agent itself).
// Only DNS-routing-capable agents are eligible: a domain-routing group needs
// dnsmasq + ipset on the target, so an agent without the DNS stack deployed
// (dns_routing_capable === false) can't run the copied rule and is filtered out.
const copyTargetAgents = computed(() =>
  sortedAgents.value
    .filter(a => a.id !== copyForm.value.sourceAgentId)
    .filter(a => a.dns_routing_capable === true)
)

// Count of agents hidden from the target list because they lack the DNS stack
// (excludes the source agent itself). Drives the "N agent(s) hidden" hint.
const copyTargetAgentsExcludedForDns = computed(() =>
  sortedAgents.value
    .filter(a => a.id !== copyForm.value.sourceAgentId)
    .filter(a => a.dns_routing_capable !== true)
    .length
)

const sortedCopyTargetExits = computed(() =>
  [...(copyTargetExits.value ?? [])].sort((a, b) =>
    String(formatExitLabel(a) || '').localeCompare(String(formatExitLabel(b) || ''), undefined, { sensitivity: 'base', numeric: true }))
)

const canCopy = computed(() => {
  if (!copyForm.value.targetAgentId) return false
  if (copyForm.value.exitProtocol === 'default') return true
  if (copyForm.value.exitProtocol === 'vpn') return !!copyForm.value.exitSelection
  return false
})

const usedTemplateIdsForAgent = computed(() => {
  const agentId = ruleForm.value.agentId
  if (!agentId) return new Set()
  const ids = new Set()
  for (const g of groups.value) {
    if (g.agent_id === agentId && g.template_id) ids.add(g.template_id)
  }
  return ids
})

const selectedTemplateDomains = computed(() => {
  if (!ruleForm.value.templateId) return []
  const tmpl = templates.value.find(t => t.id === ruleForm.value.templateId)
  if (!tmpl || !tmpl.domains) return []
  return tmpl.domains.map(d => d.domain_pattern)
})

// Groups after applying the agent filter (the table, pagination and the
// select-all checkbox all derive from this filtered set).
const filteredGroups = computed(() => {
  if (!agentFilter.value) return groups.value
  return groups.value.filter(g => g.agent_id === agentFilter.value)
})

const sortedGroups = computed(() => {
  if (!sortColumn.value) return filteredGroups.value
  const col = sortColumn.value
  const dir = sortOrder.value === 'asc' ? 1 : -1
  return [...filteredGroups.value].sort((a, b) => {
    let va, vb
    switch (col) {
      case 'name': va = a.group_name?.toLowerCase() || ''; vb = b.group_name?.toLowerCase() || ''; break
      case 'agent': va = agentName(a.agent_id).toLowerCase(); vb = agentName(b.agent_id).toLowerCase(); break
      case 'description': va = a.description?.toLowerCase() || ''; vb = b.description?.toLowerCase() || ''; break
      case 'route': va = formatRouteThrough(a); vb = formatRouteThrough(b); break
      case 'status': va = a.enabled ? 1 : 0; vb = b.enabled ? 1 : 0; break
      default: return 0
    }
    if (va < vb) return -1 * dir
    if (va > vb) return 1 * dir
    return 0
  })
})

const sortedTemplates = computed(() => {
  if (!templateSortColumn.value) return templates.value
  const col = templateSortColumn.value
  const dir = templateSortOrder.value === 'asc' ? 1 : -1
  return [...templates.value].sort((a, b) => {
    let va, vb
    switch (col) {
      case 'name': va = a.display_name?.toLowerCase() || ''; vb = b.display_name?.toLowerCase() || ''; break
      case 'category': va = a.category?.toLowerCase() || ''; vb = b.category?.toLowerCase() || ''; break
      case 'domains': va = (a.domains || []).length; vb = (b.domains || []).length; break
      case 'type': va = a.is_builtin ? 1 : 0; vb = b.is_builtin ? 1 : 0; break
      default: return 0
    }
    if (va < vb) return -1 * dir
    if (va > vb) return 1 * dir
    return 0
  })
})

// Paginated computed properties
const rulesTotalPages = computed(() => Math.max(1, Math.ceil(sortedGroups.value.length / rulesPerPage)))
const paginatedGroups = computed(() => {
  const start = (rulesPage.value - 1) * rulesPerPage
  return sortedGroups.value.slice(start, start + rulesPerPage)
})
const rulesShowingFrom = computed(() => sortedGroups.value.length === 0 ? 0 : (rulesPage.value - 1) * rulesPerPage + 1)
const rulesShowingTo = computed(() => Math.min(rulesPage.value * rulesPerPage, sortedGroups.value.length))

// ---- Bulk selection ----
const selectedGroupCount = computed(() => selectedGroupIds.value.size)

// "Select all" reflects the currently filtered (not just paginated) set so the
// header checkbox and the bulk action both operate on what the user sees.
const allFilteredSelected = computed(() =>
  filteredGroups.value.length > 0 &&
  filteredGroups.value.every(g => selectedGroupIds.value.has(g.id))
)

const isGroupSelected = (groupId) => selectedGroupIds.value.has(groupId)

const toggleGroupSelected = (groupId) => {
  const next = new Set(selectedGroupIds.value)
  if (next.has(groupId)) next.delete(groupId)
  else next.add(groupId)
  selectedGroupIds.value = next
}

const toggleSelectAllFiltered = () => {
  const next = new Set(selectedGroupIds.value)
  if (allFilteredSelected.value) {
    // Deselect everything currently in view.
    filteredGroups.value.forEach(g => next.delete(g.id))
  } else {
    filteredGroups.value.forEach(g => next.add(g.id))
  }
  selectedGroupIds.value = next
}

const clearGroupSelection = () => {
  selectedGroupIds.value = new Set()
}

const templatesTotalPages = computed(() => Math.max(1, Math.ceil(sortedTemplates.value.length / templatesPerPage)))
const paginatedTemplates = computed(() => {
  const start = (templatesPage.value - 1) * templatesPerPage
  return sortedTemplates.value.slice(start, start + templatesPerPage)
})
const templatesShowingFrom = computed(() => sortedTemplates.value.length === 0 ? 0 : (templatesPage.value - 1) * templatesPerPage + 1)
const templatesShowingTo = computed(() => Math.min(templatesPage.value * templatesPerPage, sortedTemplates.value.length))

// ============================================================================
// Data Loading
// ============================================================================

const loadAgents = async () => {
  try {
    const response = await apiRequest('/api/v1/agents')
    agents.value = response.agents || response || []
  } catch (err) {
    console.error('Failed to load agents:', err)
  }
}

// quiet refreshes the table without replacing it by the loading indicator.
const loadGroups = async ({ quiet = false } = {}) => {
  if (!quiet) loading.value = true
  try {
    const response = await domainRoutingApi.listAllGroups()
    groups.value = response.groups || []
    // Rules deleted in the meantime must not stay in a bulk copy.
    const existing = new Set(groups.value.map(g => g.id))
    if ([...selectedGroupIds.value].some(id => !existing.has(id))) {
      selectedGroupIds.value = new Set([...selectedGroupIds.value].filter(id => existing.has(id)))
    }
  } catch (err) {
    console.error('Failed to load groups:', err)
    if (!quiet) addToast(tr('Error'), apiErrorText(err) || tr('Failed to load domain routing groups'), 'error')
  } finally {
    loading.value = false
  }
}

// The site answers a moment after a change; then its state is worth showing.
let recheckTimer = null
const recheckGroups = () => {
  clearTimeout(recheckTimer)
  recheckTimer = setTimeout(() => loadGroups({ quiet: true }), 3000)
}

// savedToast confirms a change, and says so if the site gets it only later.
const savedToast = (message, response) => {
  if (response?.site_offline) {
    addToast(tr('Saved'), tr('{0}. The site is offline and gets the change when it reconnects.', [message]), 'warning')
  } else {
    addToast(tr('Success'), message, 'success')
  }
  recheckGroups()
}

let exitsRequest = 0
const loadExits = async (agentId) => {
  const request = ++exitsRequest
  if (!agentId) {
    availableExits.value = []
    return
  }
  try {
    // Use the UI-specific endpoint so the dropdown can show
    // disconnected / dns-only exits alongside healthy ones with a
    // status indicator instead of silently dropping them (which led
    // to "undefined exit point" labels in tables).
    const response = await getUnifiedExitsForUI(agentId)
    if (request === exitsRequest) availableExits.value = response.exits || response || []
  } catch (err) {
    console.error('Failed to load exits:', err)
    if (request !== exitsRequest) return
    availableExits.value = []
    addToast(tr('Error'), apiErrorText(err) || tr('Failed to load the exits of this site'), 'error')
  }
}

const loadAllExits = async () => {
  // Global lookup used by the routing-groups table to resolve every
  // referenced exit by protocol+id. The UI endpoint is used here too
  // so an offline / dns-only exit that a group still references can
  // still be rendered with its name and a red dot, not as
  // "wireguard exit #NNNN".
  const map = {}
  const loaded = new Set()
  await Promise.all(agents.value.map(async (agent) => {
    try {
      const response = await getUnifiedExitsForUI(agent.id)
      const exits = response.exits || response || []
      for (const exit of exits) {
        map[`${exit.protocol}:${exit.exit_id}`] = exit
      }
      loaded.add(agent.id)
    } catch (err) {
      // ignore per-agent failures
    }
  }))
  allExitsMap.value = map
  agentsWithExits.value = loaded
}

const loadTemplates = async () => {
  templatesLoading.value = true
  try {
    const response = await domainRoutingApi.listTemplates()
    templates.value = response.templates || []
  } catch (err) {
    console.error('Failed to load templates:', err)
    templates.value = []
  } finally {
    templatesLoading.value = false
  }
}

// ============================================================================
// Routing Rules Actions
// ============================================================================

const toggleGroup = async (group) => {
  try {
    const response = await domainRoutingApi.updateGroup(group.id, { enabled: !group.enabled })
    group.enabled = !group.enabled
    savedToast(`${group.group_name} ${group.enabled ? 'enabled' : 'disabled'}`, response)
  } catch (err) {
    console.error('Failed to toggle group:', err)
    addToast(tr('Error'), apiErrorText(err) || tr('Failed to toggle group'), 'error')
  }
}

const toggleExpand = (groupId) => {
  expandedGroups[groupId] = !expandedGroups[groupId]
}

const toggleTemplateExpand = (templateId) => {
  expandedTemplates[templateId] = !expandedTemplates[templateId]
}

const addDomainToGroup = async (groupId) => {
  const domain = (newDomainInputs[groupId] || '').trim().toLowerCase()
  if (!domain) return

  try {
    const response = await domainRoutingApi.addRule(groupId, domain)
    newDomainInputs[groupId] = ''
    await loadGroups({ quiet: true })
    savedToast(tr('Added {0}', [response?.rule?.domain_pattern || domain]), response)
  } catch (err) {
    console.error('Failed to add domain:', err)
    addToast(tr('Error'), apiErrorText(err) || tr('Failed to add domain rule'), 'error')
  }
}

const removeDomainRule = async (ruleId) => {
  try {
    const response = await domainRoutingApi.removeRule(ruleId)
    await loadGroups({ quiet: true })
    savedToast(tr('Domain rule removed'), response)
  } catch (err) {
    console.error('Failed to remove rule:', err)
    addToast(tr('Error'), apiErrorText(err) || tr('Failed to remove domain rule'), 'error')
  }
}

const syncGroupToAgent = async (groupId) => {
  try {
    await domainRoutingApi.syncGroup(groupId)
    addToast(tr('Success'), tr('Rules sent to the site'), 'success')
    recheckGroups()
  } catch (err) {
    console.error('Failed to sync:', err)
    addToast(tr('Error'), apiErrorText(err) || tr('Failed to sync group'), 'error')
  }
}

// Manually merge IPs the source group has learned into this synced copy.
// Only offered for groups carrying a source_group_id (copied with keep_synced).
const syncingLearnedGroupId = ref(null)
const syncLearnedForGroup = async (group) => {
  if (syncingLearnedGroupId.value) return
  syncingLearnedGroupId.value = group.id
  try {
    const res = await domainRoutingApi.syncLearnedIPs(group.id)
    const merged = res?.merged ?? res?.merged_count ?? res?.count ?? 0
    addToast(tr('Learned IPs synced'), tr('{0} IP(s) merged into "{1}"', [merged, group.group_name]), 'success')
    await loadGroups()
  } catch (err) {
    console.error('Failed to sync learned IPs:', err)
    addToast(tr('Error'), apiErrorText(err) || tr('Failed to sync learned IPs'), 'error')
  } finally {
    syncingLearnedGroupId.value = null
  }
}

// ============================================================================
// Test Group
// ============================================================================

const scrollTestResults = () => {
  nextTick(() => {
    if (testResultsContainer.value) {
      testResultsContainer.value.scrollTop = testResultsContainer.value.scrollHeight
    }
  })
}

// Staggered display: apply buffered results one by one with a minimum delay
let staggerTimer = null
const STAGGER_MS = 300

const flushNextResult = () => {
  if (testResultQueue.value.length === 0) return
  const { index, check } = testResultQueue.value.shift()
  if (index < testChecks.value.length) {
    testChecks.value[index] = { ...testChecks.value[index], status: 'done', result: check }
    // Mark next pending as running
    for (let i = index + 1; i < testChecks.value.length; i++) {
      if (testChecks.value[i].status === 'pending') {
        testChecks.value[i] = { ...testChecks.value[i], status: 'running' }
        break
      }
    }
    testChecks.value = [...testChecks.value]
    scrollTestResults()
  }
  if (testResultQueue.value.length > 0) {
    staggerTimer = setTimeout(flushNextResult, STAGGER_MS)
  }
}

const enqueueResult = (index, check) => {
  testResultQueue.value.push({ index, check })
  // If nothing is currently being staggered, start immediately
  if (testResultQueue.value.length === 1) {
    staggerTimer = setTimeout(flushNextResult, STAGGER_MS)
  }
}

// Build a best-effort local preview of the check plan that the agent
// would produce for a given group. Used to populate the test modal
// immediately on open so the user never sees an empty "Initializing..."
// panel while the agent warms up DNS caches etc. The real server-side
// plan arrives via WebSocket a moment later and replaces this list.
//
// Keep in rough sync with cmd/agent/websocket_agent_domain_routing.go
// handleDomainRoutingTest which caps samples at 3 per family.
const buildLocalCheckPlan = (group) => {
  const rules = (Array.isArray(group.rules) ? group.rules : []).filter(r => r.enabled !== false)
  const cidrs = rules.filter(r => r.rule_type === 'cidr' || r.rule_type === 'ip_range')
  const domains = rules.filter(r => r.rule_type !== 'cidr' && r.rule_type !== 'ip_range')

  const cidrCount = Math.min(cidrs.length, 3)
  const domainCount = Math.min(domains.length, 3)

  const plan = []
  plan.push({ label: tr('Routing table'), status: 'running', result: null })

  for (let i = 0; i < cidrCount; i++) {
    const src = cidrs[i]
    const label = src && src.domain_pattern
      ? tr('IP rule for {0}', [src.domain_pattern])
      : tr('IP rule ({0}/{1})', [i + 1, cidrCount])
    plan.push({ label, status: 'pending', result: null })
  }

  for (let i = 0; i < domainCount; i++) {
    const src = domains[i]
    const label = src && src.domain_pattern
      ? tr('DNS resolve {0}', [src.domain_pattern])
      : tr('DNS resolve ({0}/{1})', [i + 1, domainCount])
    plan.push({ label, status: 'pending', result: null })
  }

  plan.push({ label: tr('Exit gateway reachable'), status: 'pending', result: null })
  if (domainCount > 0) {
    plan.push({ label: tr('Addresses of the domains'), status: 'pending', result: null })
  }
  plan.push({ label: tr('Route through the exit'), status: 'pending', result: null })

  return plan
}

const runTestGroup = async (group) => {
  testingGroupId.value = group.id
  testGroupName.value = group.group_name
  testChecks.value = []
  testResultQueue.value = []
  testAllPassed.value = false
  testRunning.value = true
  if (staggerTimer) { clearTimeout(staggerTimer); staggerTimer = null }

  showTestModal.value = true

  // Pre-seed the check list with a deterministic plan derived from the
  // group's own rules. On a cold agent the first DNS resolve can take
  // several seconds, and the server-side plan broadcast may not reach
  // the frontend before the user notices the modal is "Initializing..."
  // with no content. Seeding locally means the user sees the check
  // structure from millisecond zero; the incoming WebSocket plan (if
  // and when it arrives) overwrites this list with the authoritative
  // server-side labels. The shape mirrors handleDomainRoutingTest in
  // cmd/agent/websocket_agent_domain_routing.go:2520-2540 — keep the
  // two in rough sync so the overlay transition is smooth.
  testChecks.value = buildLocalCheckPlan(group)

  // Listen for the plan (all checks upfront as pending). Replaces the
  // locally seeded plan with the server's authoritative version so the
  // labels include concrete domain / CIDR values.
  const unsubPlan = wsOn('domain_routing_test_plan', (data) => {
    if (data.group_id === group.id && data.checks) {
      testChecks.value = data.checks.map((c, i) => ({
        label: c.label,
        status: i === 0 ? 'running' : 'pending',
        result: null
      }))
    }
  })

  // Listen for progress - buffer results for staggered display
  const unsubProgress = wsOn('domain_routing_test_progress', (data) => {
    if (data.group_id === group.id && data.index != null && data.check) {
      enqueueResult(data.index, data.check)
    }
  })

  let httpResponse = null
  try {
    httpResponse = await domainRoutingApi.testGroup(group.id)
  } catch (err) {
    console.error('Failed to test group:', err)
    addToast(tr('Error'), apiErrorText(err) || tr('Failed to test routing rules'), 'error')
    // Without an answer nothing is known: no list of failed checks.
    showTestModal.value = false
  }

  unsubPlan()
  unsubProgress()

  // Wait for stagger queue to drain before finalizing
  await new Promise(resolve => {
    const waitForDrain = () => {
      if (testResultQueue.value.length === 0) {
        resolve()
      } else {
        setTimeout(waitForDrain, 100)
      }
    }
    waitForDrain()
  })

  // Apply final state
  if (httpResponse) {
    // Fallback: if WS didn't deliver the plan at all, build from HTTP
    if (testChecks.value.length === 0 && httpResponse.checks) {
      testChecks.value = httpResponse.checks.map(c => ({ label: c.label, status: 'done', result: c }))
    }
    testAllPassed.value = httpResponse.all_passed === true
  }

  // Mark any remaining non-done checks (e.g., traceroute skipped)
  testChecks.value = testChecks.value.map(c =>
    c.status !== 'done'
      ? { ...c, status: 'done', result: c.result || { passed: false, status: 'skipped', label: c.label, detail: tr('Skipped') } }
      : c
  )

  testingGroupId.value = null
  testRunning.value = false
}

// ============================================================================
// Rule Modal
// ============================================================================

const openCreateRuleModal = () => {
  editingGroupId.value = null
  ruleForm.value = {
    agentId: realAgents.value.length === 1 ? realAgents.value[0].id : '',
    groupName: '',
    description: '',
    exitProtocol: 'default',
    exitSelection: '',
    templateId: 0,
    dnsInterceptEnabled: true,
    autoResolveEnabled: true,
    conntrackDiscoveryEnabled: false
  }
  if (ruleForm.value.agentId) {
    loadExits(ruleForm.value.agentId)
  }
  showRuleModal.value = true
}

const openEditRuleModal = (group) => {
  editingGroupId.value = group.id
  const isDefault = group.exit_protocol === 'default'
  ruleForm.value = {
    agentId: group.agent_id,
    groupName: group.group_name,
    description: group.description || '',
    exitProtocol: isDefault ? 'default' : 'vpn',
    exitSelection: isDefault ? '' : `${group.exit_protocol}:${group.exit_id}`,
    templateId: group.template_id || 0,
    dnsInterceptEnabled: group.dns_intercept_enabled !== false,
    autoResolveEnabled: group.auto_resolve_enabled !== false,
    conntrackDiscoveryEnabled: group.conntrack_discovery_enabled === true
  }
  // Load exits for this group's agent so the VPN exit dropdown is populated
  loadExits(group.agent_id)
  showRuleModal.value = true
}

const onTemplateSelect = () => {
  const tmpl = templates.value.find(t => t.id === ruleForm.value.templateId)
  if (tmpl) {
    ruleForm.value.groupName = tmpl.display_name
    ruleForm.value.description = tmpl.description || ''
  }
}

const saveRule = async () => {
  savingRule.value = true
  try {
    let exitProtocol, exitId, response, message

    if (ruleForm.value.exitProtocol === 'default') {
      exitProtocol = 'default'
      exitId = 0
    } else if (ruleForm.value.exitProtocol === 'vpn' && ruleForm.value.exitSelection) {
      const [proto, id] = ruleForm.value.exitSelection.split(':')
      exitProtocol = proto
      exitId = parseInt(id)
    } else {
      exitProtocol = 'default'
      exitId = 0
    }

    if (editingGroupId.value) {
      // Update existing group
      response = await domainRoutingApi.updateGroup(editingGroupId.value, {
        group_name: ruleForm.value.groupName,
        description: ruleForm.value.description,
        exit_protocol: exitProtocol,
        exit_id: exitId,
        dns_intercept_enabled: ruleForm.value.dnsInterceptEnabled,
        auto_resolve_enabled: ruleForm.value.autoResolveEnabled,
        conntrack_discovery_enabled: ruleForm.value.conntrackDiscoveryEnabled
      })
      message = tr('Routing rule updated')
    } else if (ruleForm.value.templateId > 0) {
      // Create from template
      response = await domainRoutingApi.createFromPreset(ruleForm.value.agentId, {
        template_id: ruleForm.value.templateId,
        group_name: ruleForm.value.groupName,
        description: ruleForm.value.description,
        exit_protocol: exitProtocol,
        exit_id: exitId,
        dns_intercept_enabled: ruleForm.value.dnsInterceptEnabled,
        auto_resolve_enabled: ruleForm.value.autoResolveEnabled,
        conntrack_discovery_enabled: ruleForm.value.conntrackDiscoveryEnabled
      })
      message = tr('Routing rule created from template')
    } else {
      // Create custom group
      response = await domainRoutingApi.createGroup(ruleForm.value.agentId, {
        group_name: ruleForm.value.groupName,
        description: ruleForm.value.description,
        exit_protocol: exitProtocol,
        exit_id: exitId,
        enabled: true,
        dns_intercept_enabled: ruleForm.value.dnsInterceptEnabled,
        auto_resolve_enabled: ruleForm.value.autoResolveEnabled,
        conntrack_discovery_enabled: ruleForm.value.conntrackDiscoveryEnabled
      })
      message = tr('Routing rule "{0}" created', [ruleForm.value.groupName])
    }

    showRuleModal.value = false
    await loadGroups({ quiet: true })
    savedToast(message, response)
  } catch (err) {
    console.error('Failed to save rule:', err)
    addToast(tr('Error'), apiErrorText(err) || tr('Failed to save routing rule'), 'error')
  } finally {
    savingRule.value = false
  }
}

// ============================================================================
// Copy Rule To Agent
// ============================================================================

const openCopyModal = (group) => {
  copyMode.value = 'single'
  copyForm.value = {
    sourceGroupId: group.id,
    sourceGroupName: group.group_name,
    sourceAgentId: group.agent_id,
    targetAgentId: '',
    exitProtocol: 'default',
    exitSelection: '',
    keepSynced: false
  }
  copyTargetExits.value = []
  showCopyModal.value = true
}

// Open the same copy modal for the current bulk selection. The exit / agent
// pickers behave identically; on confirm executeCopy() loops over every
// selected group id. sourceAgentId is intentionally left blank so the target
// dropdown offers ALL real agents (selected groups may span several agents).
const openBulkCopyModal = () => {
  if (selectedGroupCount.value === 0) return
  copyMode.value = 'bulk'
  copyForm.value = {
    sourceGroupId: null,
    sourceGroupName: '',
    sourceAgentId: '',
    targetAgentId: '',
    exitProtocol: 'default',
    exitSelection: '',
    keepSynced: false
  }
  copyTargetExits.value = []
  showCopyModal.value = true
}

// Reload the target agent's exits whenever the target changes so the exit
// dropdown only ever offers exits that are valid on the chosen agent.
watch(() => copyForm.value.targetAgentId, async (agentId) => {
  copyForm.value.exitSelection = ''
  copyTargetExits.value = []
  if (!agentId) return
  try {
    const response = await getUnifiedExitsForUI(agentId)
    copyTargetExits.value = response.exits || response || []
  } catch (err) {
    console.error('Failed to load target agent exits:', err)
    copyTargetExits.value = []
  }
})

// A 409 from the copy endpoint means the group already exists on the target
// agent. In bulk mode that is a soft "skipped", not a hard failure.
const isAlreadyExistsError = (err) => {
  const status = err?.status ?? err?.response?.status
  if (status === 409) return true
  const msg = originalMessage(err).toLowerCase()
  return msg.includes('already exist')
}

const executeCopy = async () => {
  if (!canCopy.value) return
  copying.value = true
  try {
    let exitProtocol = 'default'
    let exitId = 0
    if (copyForm.value.exitProtocol === 'vpn' && copyForm.value.exitSelection) {
      const [proto, id] = copyForm.value.exitSelection.split(':')
      exitProtocol = proto
      exitId = parseInt(id)
    }
    const payload = {
      target_agent_id: copyForm.value.targetAgentId,
      exit_protocol: exitProtocol,
      exit_id: exitId,
      keep_synced: copyForm.value.keepSynced === true
    }

    if (copyMode.value === 'bulk') {
      await executeBulkCopy(payload)
    } else {
      const response = await domainRoutingApi.copyGroupToAgent(copyForm.value.sourceGroupId, payload)
      showCopyModal.value = false
      await loadGroups({ quiet: true })
      savedToast(tr('Routing rule "{0}" copied to {1}', [copyForm.value.sourceGroupName, copyForm.value.targetAgentId]), response)
    }
  } catch (err) {
    console.error('Failed to copy rule:', err)
    addToast(tr('Error'), apiErrorText(err) || tr('Failed to copy routing rule'), 'error')
  } finally {
    copying.value = false
  }
}

// Bulk copy: run the same copyGroupToAgent endpoint over every selected group
// with a small concurrency cap, collecting per-group success / skipped (409) /
// failed outcomes, then surface a single summary toast.
const BULK_COPY_CONCURRENCY = 3

const executeBulkCopy = async (payload) => {
  const ids = [...selectedGroupIds.value]
  let copied = 0
  let skipped = 0
  let failed = 0
  let failure = ''

  const queue = [...ids]
  const runWorker = async () => {
    while (queue.length > 0) {
      const groupId = queue.shift()
      try {
        await domainRoutingApi.copyGroupToAgent(groupId, payload)
        copied++
      } catch (err) {
        if (isAlreadyExistsError(err)) {
          skipped++
        } else {
          failed++
          failure = failure || apiErrorText(err)
          console.error(`Failed to copy group ${groupId}:`, err)
        }
      }
    }
  }

  const workers = Array.from(
    { length: Math.min(BULK_COPY_CONCURRENCY, ids.length) },
    () => runWorker()
  )
  await Promise.all(workers)

  const parts = [tr('Copied {0}/{1} groups', [copied, ids.length])]
  if (skipped > 0) parts.push(tr('{0} already existed', [skipped]))
  if (failed > 0) parts.push(tr('{0} failed{1}', [failed, failure ? ` (${failure})` : '']))
  const summary = parts.join('; ')
  const toastType = failed > 0 ? (copied > 0 ? 'warning' : 'error') : 'success'
  addToast(failed > 0 ? tr('Bulk copy completed with errors') : tr('Bulk copy complete'), tr('{0} to {1}', [summary, payload.target_agent_id]), toastType)

  showCopyModal.value = false
  clearGroupSelection()
  await loadGroups({ quiet: true })
  recheckGroups()
}

// ============================================================================
// Template Modal
// ============================================================================

const openCreateTemplateModal = () => {
  editingTemplateId.value = null
  templateForm.value = { name: '', displayName: '', description: '', icon: 'globe', category: 'custom' }
  showTemplateModal.value = true
}

const openEditTemplateModal = (tmpl) => {
  editingTemplateId.value = tmpl.id
  templateForm.value = {
    name: tmpl.name,
    displayName: tmpl.display_name,
    description: tmpl.description || '',
    icon: tmpl.icon || 'globe',
    category: tmpl.category || 'custom'
  }
  showTemplateModal.value = true
}

const saveTemplate = async () => {
  savingTemplate.value = true
  try {
    if (editingTemplateId.value) {
      await domainRoutingApi.updateTemplate(editingTemplateId.value, {
        display_name: templateForm.value.displayName,
        description: templateForm.value.description,
        icon: templateForm.value.icon,
        category: templateForm.value.category
      })
      addToast(tr('Success'), tr('Template updated'), 'success')
    } else {
      await domainRoutingApi.createTemplate({
        name: templateForm.value.name,
        display_name: templateForm.value.displayName || templateForm.value.name,
        description: templateForm.value.description,
        icon: templateForm.value.icon,
        category: templateForm.value.category
      })
      addToast(tr('Success'), tr('Template "{0}" created', [templateForm.value.name]), 'success')
    }
    showTemplateModal.value = false
    await loadTemplates()
  } catch (err) {
    console.error('Failed to save template:', err)
    addToast(tr('Error'), apiErrorText(err) || tr('Failed to save template'), 'error')
  } finally {
    savingTemplate.value = false
  }
}

// ============================================================================
// Template Domain Management
// ============================================================================

const addDomainToTemplate = async (templateId) => {
  const domain = (newTemplateDomainInputs[templateId] || '').trim().toLowerCase()
  if (!domain) return

  try {
    await domainRoutingApi.addTemplateDomain(templateId, domain)
    newTemplateDomainInputs[templateId] = ''
    await loadTemplates()
    addToast(tr('Success'), tr('Added {0} to template', [domain]), 'success')
  } catch (err) {
    console.error('Failed to add template domain:', err)
    addToast(tr('Error'), apiErrorText(err) || tr('Failed to add domain to template'), 'error')
  }
}

const removeTemplateDomainEntry = async (domainId) => {
  try {
    await domainRoutingApi.removeTemplateDomain(domainId)
    await loadTemplates()
    addToast(tr('Success'), tr('Domain removed from template'), 'success')
  } catch (err) {
    console.error('Failed to remove template domain:', err)
    addToast(tr('Error'), apiErrorText(err) || tr('Failed to remove domain from template'), 'error')
  }
}

// ============================================================================
// Delete
// ============================================================================

const confirmDeleteGroup = (group) => {
  deleteType.value = 'group'
  deleteTargetId.value = group.id
  deleteTargetName.value = group.group_name
  showDeleteModal.value = true
}

const confirmDeleteTemplate = (tmpl) => {
  deleteType.value = 'template'
  deleteTargetId.value = tmpl.id
  deleteTargetName.value = tmpl.display_name
  showDeleteModal.value = true
}

const executeDelete = async () => {
  try {
    if (deleteType.value === 'group') {
      const response = await domainRoutingApi.deleteGroup(deleteTargetId.value)
      await loadGroups({ quiet: true })
      savedToast(tr('"{0}" deleted', [deleteTargetName.value]), response)
    } else {
      await domainRoutingApi.deleteTemplate(deleteTargetId.value)
      await loadTemplates()
      addToast(tr('Success'), tr('Template "{0}" deleted', [deleteTargetName.value]), 'success')
    }
    showDeleteModal.value = false
  } catch (err) {
    console.error('Failed to delete:', err)
    addToast(tr('Error'), apiErrorText(err) || tr('Failed to delete'), 'error')
  }
}

// ============================================================================
// Helpers
// ============================================================================

const agentName = (agentId) => {
  const agent = agents.value.find(a => a.id === agentId)
  return agent ? agent.id : agentId || '-'
}

const getServiceIcon = (group) => {
  const name = (group.group_name || '').toLowerCase()
  if (name.includes('netflix') || name.includes('disney') || name.includes('prime') || name.includes('hbo')) return FilmIcon
  if (name.includes('youtube')) return PlayIcon
  if (name.includes('spotify') || name.includes('music')) return MusicalNoteIcon
  return GlobeAltIcon
}

const getTemplateIcon = (tmpl) => {
  if (tmpl.icon === 'film') return FilmIcon
  if (tmpl.icon === 'play') return PlayIcon
  if (tmpl.icon === 'musical-note') return MusicalNoteIcon
  return GlobeAltIcon
}

const protocolLogoColor = (protocol) => {
  switch (protocol) {
    case 'wireguard': return 'text-primary-600 dark:text-primary-400'
    case 'openvpn': return 'text-proto-openvpn-600-400'
    case 'ipsec': return 'text-proto-ipsec-600-400'
    default: return 'text-text-tertiary'
  }
}

const protocolBadgeClass = (protocol) => {
  switch (protocol) {
    case 'wireguard': return 'bg-primary-50 dark:bg-primary-900/20 text-primary-700 dark:text-primary-300 ring-primary-200 dark:ring-primary-800'
    case 'openvpn': return 'bg-proto-openvpn-50-900/20 text-proto-openvpn-700-300 ring-proto-openvpn-200-800'
    case 'ipsec': return 'bg-proto-ipsec-50-900/20 text-proto-ipsec-700-300 ring-proto-ipsec-200-800'
    case 'default': return 'bg-surface-secondary dark:bg-surface-tertiary text-text-secondary ring-border'
    default: return 'bg-surface-secondary dark:bg-surface-tertiary text-text-secondary ring-border'
  }
}

// Build a lookup map from protocol:exit_id -> exit object for fast resolution
// Uses allExitsMap (loaded for ALL agents) so the table can resolve any exit
const exitLookup = computed(() => {
  return allExitsMap.value
})

const resolveExit = (group) => {
  return exitLookup.value[`${group.exit_protocol}:${group.exit_id}`] || null
}

const formatRouteThrough = (group) => {
  if (group.exit_protocol === 'default') return tr('Default Gateway')

  const exit = resolveExit(group)
  if (exit) return exit.exit_name
  return tr('{0} exit #{1}', [group.exit_protocol, group.exit_id])
}

// What keeps a switched-on rule from routing, or '' if nothing is known to.
const groupProblem = (group) => {
  if (!group.enabled) return ''
  if (group.exit_protocol !== 'default' && agentsWithExits.value.has(group.agent_id) && !resolveExit(group)) {
    return tr('The exit no longer exists. Edit the rule and choose another one.')
  }
  if (group.apply_state && !group.apply_state.success) {
    return tr('Not in place: {0}', [group.apply_state.error || tr('the site reported an error')])
  }
  return ''
}

// A gateway that does not report states leaves apply_state out altogether.
const groupPending = (group) =>
  group.enabled && group.apply_state === null && (group.rules || []).some(r => r.enabled !== false)

// Status-dot helpers. Returns 'connected' | 'disconnected' | 'unknown'
// depending on the exit object's live state. Used by both the dropdown
// entries and the routing-groups table.
const exitConnectionState = (exit) => {
  if (!exit) return 'unknown'
  if (exit.is_connected === true) return 'connected'
  if (exit.is_connected === false) return 'disconnected'
  return 'unknown'
}

// Status-dot color classes for the Tailwind circle in templates.
const exitDotClass = (exit) => {
  switch (exitConnectionState(exit)) {
    case 'connected':
      return 'bg-success-500'
    case 'disconnected':
      return 'bg-error-500'
    default:
      return 'bg-border-secondary'
  }
}

// Human-readable tooltip for the status dot — shown on hover.
const exitDotTitle = (exit) => {
  if (!exit) return tr('Exit not found')
  const state = exitConnectionState(exit)
  const parts = [state === 'connected' ? tr('Connected') : state === 'disconnected' ? tr('Disconnected') : tr('Status unknown')]
  if (exit.dns_only) parts.push(tr('DNS-only'))
  if (exit.health_status && exit.health_status !== 'healthy') parts.push(tr('health: {0}', [exit.health_status]))
  return parts.join(' · ')
}

const formatExitLabel = (exit) => {
  // Full label for dropdown: "DE-FRA-MV-403 - Frankfurt, DE (wireguard) [5.8ms]"
  const parts = [exit.exit_name]
  const location = [exit.city, exit.country_code].filter(Boolean).join(', ')
  if (location) parts.push(`- ${location}`)
  parts.push(`(${exit.protocol})`)
  if (exit.latency_ms > 0) parts.push(`[${exit.latency_ms.toFixed(1)}ms]`)
  return parts.join(' ')
}

// ============================================================================
// Lifecycle
// ============================================================================

// Load templates whenever switching to templates tab
watch(activeSubTab, (newVal) => {
  if (newVal === 1 && templates.value.length === 0) {
    loadTemplates()
  }
})

// Reload exits when agent changes in modal
watch(() => ruleForm.value.agentId, (newAgentId) => {
  // An edited rule stays on its site; openEditRuleModal has set its exit.
  if (editingGroupId.value) return
  ruleForm.value.exitSelection = ''
  loadExits(newAgentId)
})

// A page that has become empty, such as after a delete, gives way to the last.
watch(rulesTotalPages, (pages) => {
  if (rulesPage.value > pages) rulesPage.value = pages
})
watch(templatesTotalPages, (pages) => {
  if (templatesPage.value > pages) templatesPage.value = pages
})

// Reset pagination to page 1 when the agent filter changes so the table never
// lands on a now-empty page.
watch(agentFilter, () => {
  rulesPage.value = 1
})

onBeforeUnmount(() => clearTimeout(recheckTimer))

onMounted(async () => {
  await loadAgents()
  await Promise.all([loadGroups(), loadTemplates(), loadAllExits()])
})
</script>

<style scoped>
/* ===== Tabs nav (console-kit .tabs/.tab is global; ensure router-link tabs render inline with icon) ===== */
.tabs{margin-top:24px}
.tab{text-decoration:none}
.tab svg{width:15px;height:15px;vertical-align:-3px}

/* ===== KPI strip children (verbatim from mockup inline style; .dx-kpis/.dx-kpi shell is global) ===== */
.dx-kpis{margin-bottom:22px}
.dx-kpi::after{content:"";position:absolute;left:0;right:0;bottom:0;height:3px;background:var(--acc,linear-gradient(90deg,var(--teal),transparent))}
.dx-kpi .top{display:flex;align-items:flex-start;justify-content:space-between}
.dx-kpi .l{font-family:var(--mono);font-size:11px;letter-spacing:.08em;text-transform:uppercase;color:var(--fg-3)}
.dx-kpi .mk{width:34px;height:34px;border-radius:10px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.dx-kpi .mk svg{width:18px;height:18px}
.dx-kpi .v{font-size:38px;font-weight:700;letter-spacing:-.03em;line-height:1;margin:16px 0 6px;color:var(--fg)}
.dx-kpi .d{font-size:11.5px;color:var(--fg-4)}

/* ===== sub-tabs (domain routing) — verbatim from mockup ===== */
.subtabs{display:flex;gap:24px;border-bottom:1px solid var(--line);margin-bottom:22px}
.subtab{display:inline-flex;align-items:center;gap:8px;font-size:14px;font-weight:600;color:var(--fg-3);background:transparent;border:0;border-bottom:2px solid transparent;padding:12px 2px;cursor:pointer;transition:.2s;margin-bottom:-1px}
.subtab.on{color:var(--teal);border-bottom-color:var(--teal)}
.subtab .c{font-family:var(--mono);font-size:11px;color:var(--fg-4);background:var(--surface-2);border:1px solid var(--line);border-radius:7px;padding:1px 7px}
.subtab.on .c{color:var(--teal);background:rgba(0,205,171,.1);border-color:var(--line-teal)}

/* ===== sortable column header buttons (copied from NetworkAccessMatrix) ===== */
.sorthead{display:inline-flex;align-items:center;gap:6px;font-family:var(--mono);font-size:10.5px;letter-spacing:.06em;text-transform:uppercase;color:var(--fg-4);font-weight:500;background:transparent;border:0;cursor:pointer;padding:0}
.sorthead:hover{color:var(--fg-2)}
.sorticon{width:14px;height:14px;color:var(--fg-4)}
.sorticon.sortable{visibility:hidden}
.sorthead:hover .sorticon.sortable{visibility:visible}

/* ===== entity name cell (verbatim from mockup) ===== */
.ent{display:flex;align-items:center;gap:13px;min-width:0}
.ent b{font-size:13.5px;font-weight:600;color:var(--fg);display:block;min-width:0;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.ent small{font-size:11.5px;color:var(--fg-4);display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden;overflow-wrap:anywhere}

/* fixed table-layout: bound the cells so the table never exceeds its container
   (the "abgeschnitten" cause). Service name = single line + ellipsis after the
   full column width; description = max 2 lines then ellipsis. */
.ent > div{min-width:0}
table.tbl td .mono-cell{display:block;white-space:normal;overflow-wrap:anywhere}
table.tbl td .mono-cell.desc-2{display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden}

/* ===== service icon chip (verbatim from mockup) ===== */
.svc-ico{width:30px;height:30px;border-radius:8px;background:var(--surface-2);border:1px solid var(--line);display:flex;align-items:center;justify-content:center;flex:none;color:var(--fg-2)}
:global(body.light) .svc-ico{background:#f4f8f7}
.svc-ico svg{width:16px;height:16px}

/* ===== expand toggle (verbatim from mockup) ===== */
.exptog{width:18px;height:18px;color:var(--fg-4);cursor:pointer;flex:none;background:transparent;border:0;display:inline-flex;align-items:center;justify-content:center;padding:0}
.exptog svg{width:14px;height:14px}

/* ===== domain routing layers (verbatim from mockup) ===== */
.layers{display:flex;flex-direction:column;gap:5px}
.layers .lg{display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:11px;color:var(--fg-2)}
.layers .ct{font-family:var(--mono);font-size:9px;font-weight:700;color:var(--warn-fg);background:rgba(245,158,11,.14);border:1px solid rgba(245,158,11,.3);border-radius:5px;padding:1px 5px}

/* ===== route-through cell (verbatim from mockup) ===== */
.rthru{display:flex;flex-direction:column;gap:3px}
.rthru .ex{display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:12px;color:var(--fg);font-weight:500;min-width:0}
.rthru .ex .dot{width:6px;height:6px;border-radius:50%;background:var(--ok-fg);box-shadow:0 0 6px var(--ok-fg)}
.rthru .loc{display:inline-flex;align-items:center;gap:6px;font-family:var(--mono);font-size:10.5px;color:var(--fg-4);min-width:0}
.rthru .flag{font-size:12px}
.rthru .prob{font-size:11.5px;line-height:1.35;color:var(--warn-fg);overflow-wrap:anywhere}

/* ===== cell utilities (verbatim from mockup) ===== */
.mono-cell{font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}
.mono-cell.fg{color:var(--fg)}
.cnt-pill{font-family:var(--mono);font-size:12px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line);border-radius:8px;padding:4px 10px}
:global(body.light) .cnt-pill{background:#f4f8f7}
.badge-on{font-family:var(--mono);font-size:11px;font-weight:600;color:var(--ok-fg);background:rgba(34,197,94,.12);border:1px solid rgba(34,197,94,.3);border-radius:7px;padding:4px 10px}
.typ{font-family:var(--mono);font-size:11px;font-weight:600;padding:5px 10px;border-radius:8px;border:1px solid;display:inline-block;white-space:nowrap}
.typ.remote{color:#7fd0ff;background:rgba(59,130,246,.1);border-color:rgba(59,130,246,.28)}

/* ===== agent filter (panel header, right-aligned) ===== */
.ph-filter{margin-left:auto}

/* ===== bulk selection ===== */
.rowcheck{width:15px;height:15px;cursor:pointer;accent-color:var(--teal);vertical-align:middle}
.bulkbar{display:flex;align-items:center;justify-content:space-between;gap:14px;padding:11px 16px;border-bottom:1px solid var(--line);background:rgba(0,205,171,.06)}
.bulkcount{font-family:var(--mono);font-size:12px;font-weight:600;color:var(--teal)}
.bulkacts{display:flex;align-items:center;gap:8px}

/* ===== row actions (verbatim from mockup) ===== */
.rowacts{display:flex;align-items:center;gap:3px;justify-content:flex-end}
.rowacts :deep(button){width:28px;height:28px;border-radius:7px;border:0;background:transparent;color:var(--fg-4);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.15s}
.rowacts :deep(button svg){width:15px;height:15px}
.rowacts :deep(button:hover){background:rgba(0,205,171,.1);color:var(--teal)}
.rowacts :deep(button.del:hover){background:rgba(238,66,61,.12);color:var(--danger-fg)}
.rowacts :deep(button:disabled){opacity:.5;cursor:not-allowed}

/* ===== buttons (mockup admin-kit: inline, auto-width — overrides console-kit full-width .btn) ===== */
.btn{width:auto;display:inline-flex;align-items:center;justify-content:center;gap:8px;font-family:var(--sans);font-weight:600;font-size:13.5px;border:0;cursor:pointer;border-radius:11px;padding:10px 17px;transition:.2s;white-space:nowrap}
.btn :deep(svg),.btn svg{width:16px;height:16px;margin:0}
.btn-sm{padding:7px 13px;font-size:12.5px;border-radius:9px}
.btn-primary{background:var(--teal);color:#04231d;box-shadow:0 10px 24px -10px rgba(0,205,171,.6)}
.btn-primary:hover{background:var(--teal-2);transform:translateY(-1px)}
.btn-primary:disabled{opacity:.6;cursor:not-allowed;transform:none}
.btn-ghost{background:transparent;color:var(--fg);border:1px solid var(--line-2)}
.btn-ghost:hover{border-color:var(--line-teal);background:rgba(0,205,171,.06)}
.btn-ghost:disabled{opacity:.6;cursor:not-allowed}
.btn-danger{background:var(--danger-fg);color:#fff}
.btn-danger:hover{filter:brightness(1.08);transform:translateY(-1px)}

/* ===== form fields (modals) — mockup .lf / .linp ===== */
.lf>label{display:block;font-size:12.5px;font-weight:500;color:var(--fg-2);margin-bottom:7px}
.linp{width:100%;font-family:var(--sans);font-size:14px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:10px;padding:11px 13px;transition:border-color .2s,box-shadow .2s;outline:none}
:global(body.light) .linp{background:#fff}
.linp::placeholder{color:var(--fg-4)}
.linp:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.16)}
.lf{margin-bottom:18px}

/* ===== Headless-UI dropdown panels — console look ===== */
.dx-menu{min-width:220px;background:var(--card);border:1px solid var(--line-2);border-radius:12px;box-shadow:0 22px 50px -18px rgba(0,0,0,.6);overflow:hidden;padding:7px}
:global(body.light) .dx-menu{background:#fff}
.dx-menu :deep(button),.dx-menu :deep(a){display:flex;align-items:center;gap:11px;width:100%;font-size:13.5px;color:var(--fg-2);padding:11px 13px;border-radius:9px;background:transparent;border:0;cursor:pointer;text-align:left;transition:.15s;text-decoration:none}
.dx-menu :deep(button:hover),.dx-menu :deep(a:hover),.dx-menu :deep(.active){background:rgba(0,205,171,.1);color:var(--teal)}
.dx-menu :deep(svg){width:16px;height:16px;flex:none}
</style>

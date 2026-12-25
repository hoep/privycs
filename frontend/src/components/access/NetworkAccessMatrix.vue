<template>
  <div>
    <!-- KPI strip -->
    <div class="dx-kpis">
      <!-- Total Grants -->
      <div class="dx-kpi">
        <div class="top"><span class="l">Total Grants</span><span class="mk"><ShieldCheckIcon /></span></div>
        <div class="v">{{ stats.total }}</div>
        <div class="d">All network access grants</div>
      </div>

      <!-- Active Grants -->
      <div class="dx-kpi">
        <div class="top"><span class="l">Active Grants</span><span class="mk"><CheckCircleIcon /></span></div>
        <div class="v">{{ stats.active }}</div>
        <div class="d">Currently active grants</div>
      </div>

      <!-- Expiring Soon -->
      <div class="dx-kpi">
        <div class="top"><span class="l">Expiring Soon</span><span class="mk"><ClockIcon /></span></div>
        <div class="v">{{ stats.expiring }}</div>
        <div class="d">Grants expiring within 7 days</div>
      </div>

      <!-- Protected Networks -->
      <div class="dx-kpi">
        <div class="top"><span class="l">Protected Networks</span><span class="mk"><GlobeAltIcon /></span></div>
        <div class="v">{{ stats.networks }}</div>
        <div class="d">Networks with access grants</div>
      </div>
    </div>

    <!-- Toolbar with Grant Access Button -->
    <div class="dx-tools">
      <!-- Search -->
      <div class="dx-search">
        <MagnifyingGlassIcon />
        <input
          type="text"
          v-model="filters.search"
          placeholder="Search users, networks..."
        />
      </div>

      <!-- User Filter -->
      <Menu as="div" class="relative inline-block">
        <MenuButton class="dx-sel">
          {{ selectedUserName || 'All Users' }}
          <ChevronDownIcon aria-hidden="true" />
        </MenuButton>
        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
          <MenuItems class="absolute left-0 z-10 mt-2 w-64 origin-top-left dx-menu max-h-64 overflow-y-auto">
            <MenuItem v-slot="{ active }">
              <button @click="filters.user_id = null" :class="[{ active }]">
                <UsersIcon aria-hidden="true" />
                All Users
              </button>
            </MenuItem>
            <MenuItem v-for="user in sortedUsers" :key="user.id" v-slot="{ active }">
              <button @click="filters.user_id = user.id" :class="[{ active }]">
                <UserIcon aria-hidden="true" />
                {{ user.email }}
              </button>
            </MenuItem>
          </MenuItems>
        </transition>
      </Menu>

      <!-- Network Filter -->
      <Menu as="div" class="relative inline-block">
        <MenuButton class="dx-sel">
          {{ selectedNetworkName || 'All Networks' }}
          <ChevronDownIcon aria-hidden="true" />
        </MenuButton>
        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
          <MenuItems class="absolute left-0 z-10 mt-2 w-64 origin-top-left dx-menu max-h-64 overflow-y-auto">
            <MenuItem v-slot="{ active }">
              <button @click="filters.network_id = null" :class="[{ active }]">
                <GlobeAltIcon aria-hidden="true" />
                All Networks
              </button>
            </MenuItem>
            <MenuItem v-for="network in sortedNetworks" :key="network.id" v-slot="{ active }">
              <button @click="filters.network_id = network.id" :class="[{ active }]">
                <GlobeAltIcon aria-hidden="true" />
                {{ network.name }} ({{ network.cidr }})
              </button>
            </MenuItem>
          </MenuItems>
        </transition>
      </Menu>

      <!-- Access Type Filter -->
      <Menu as="div" class="relative inline-block">
        <MenuButton class="dx-sel">
          {{ filters.access_type ? formatAccessType(filters.access_type) : 'All Access Types' }}
          <ChevronDownIcon aria-hidden="true" />
        </MenuButton>
        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
          <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left dx-menu">
            <MenuItem v-slot="{ active }">
              <button @click="filters.access_type = null" :class="[{ active }]">
                All Access Types
              </button>
            </MenuItem>
            <MenuItem v-for="type in accessTypes" :key="type.value" v-slot="{ active }">
              <button @click="filters.access_type = type.value" :class="[{ active }]">
                {{ type.label }}
              </button>
            </MenuItem>
          </MenuItems>
        </transition>
      </Menu>

      <div class="dx-spacer"></div>

      <!-- Grant Access Button -->
      <button
        @click="openGrantModal"
        class="btn btn-sm btn-primary"
      >
        <PlusIcon aria-hidden="true" />
        Grant Access
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="panel" style="margin:0">
      <div class="px-4 py-12 text-center">
        <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-r-transparent" style="border-color:var(--teal);border-right-color:transparent"></div>
        <p class="mt-2 text-sm" style="color:var(--fg-3)">Loading access grants...</p>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="panel" style="margin:0">
      <div class="px-4 py-12 text-center">
        <p class="text-sm" style="color:var(--danger-fg)">{{ error }}</p>
        <button
          @click="fetchData"
          class="btn btn-sm btn-primary mt-4"
        >
          Retry
        </button>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else-if="filteredGrants.length === 0" class="panel" style="margin:0">
      <div class="px-4 py-12 text-center">
        <GlobeAltIcon class="mx-auto h-12 w-12" style="color:var(--fg-4)" />
        <h3 class="mt-2 text-sm font-semibold text-text">No access grants</h3>
        <p class="mt-1 text-sm" style="color:var(--fg-3)">Get started by granting network access to users.</p>
        <div class="mt-6">
          <button
            @click="openGrantModal"
            class="btn btn-sm btn-primary"
          >
            <PlusIcon aria-hidden="true" />
            Grant Access
          </button>
        </div>
      </div>
    </div>

    <!-- Access Control Matrix -->
    <div v-else class="panel" style="margin:0">
      <div class="ph">
        <div>
          <h3>Access Control Matrix</h3>
          <div style="font-size:12px;color:var(--fg-3);margin-top:3px">Manage network access permissions for users and groups</div>
        </div>
      </div>

      <div class="overflow-x-auto">
        <table class="tbl">
          <thead>
            <tr>
              <th>
                <button @click="sortBy('subject')" class="sorthead">
                  Subject
                  <ChevronDownIcon v-if="sortColumn === 'subject' && sortOrder === 'desc'" class="sorticon" />
                  <ChevronUpIcon v-else-if="sortColumn === 'subject' && sortOrder === 'asc'" class="sorticon" />
                  <ChevronUpDownIcon v-else class="sorticon sortable" />
                </button>
              </th>
              <th>
                <button @click="sortBy('object')" class="sorthead">
                  Object
                  <ChevronDownIcon v-if="sortColumn === 'object' && sortOrder === 'desc'" class="sorticon" />
                  <ChevronUpIcon v-else-if="sortColumn === 'object' && sortOrder === 'asc'" class="sorticon" />
                  <ChevronUpDownIcon v-else class="sorticon sortable" />
                </button>
              </th>
              <th>
                <button @click="sortBy('access_type')" class="sorthead">
                  Access Type
                  <ChevronDownIcon v-if="sortColumn === 'access_type' && sortOrder === 'desc'" class="sorticon" />
                  <ChevronUpIcon v-else-if="sortColumn === 'access_type' && sortOrder === 'asc'" class="sorticon" />
                  <ChevronUpDownIcon v-else class="sorticon sortable" />
                </button>
              </th>
              <th>
                <button @click="sortBy('priority')" class="sorthead">
                  Priority
                  <ChevronDownIcon v-if="sortColumn === 'priority' && sortOrder === 'desc'" class="sorticon" />
                  <ChevronUpIcon v-else-if="sortColumn === 'priority' && sortOrder === 'asc'" class="sorticon" />
                  <ChevronUpDownIcon v-else class="sorticon sortable" />
                </button>
              </th>
              <th>Status</th>
              <th style="text-align:right">Actions</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="grant in filteredGrants" :key="grant.id">
              <td>
                <div class="subj">
                  <span class="si">
                    <component :is="grant.grant_source === 'user_group' ? UserGroupIcon : UserIcon" />
                  </span>
                  <div>
                    <b>{{ grant.grant_source === 'user_group' ? grant.group_name : (grant.user_email || 'Unknown') }}</b>
                    <small>{{ grant.grant_source === 'user_group' ? 'User Group' : 'Individual User' }}</small>
                  </div>
                </div>
              </td>
              <td>
                <div class="subj">
                  <span class="si">
                    <component :is="grant.grant_target === 'network_group' ? Square3Stack3DIcon : GlobeAltIcon" />
                  </span>
                  <div>
                    <b>{{ grant.grant_target === 'network_group' ? grant.network_group : (grant.network_name || 'All Networks') }}</b>
                    <small>{{ grant.grant_target === 'network_group' ? 'Network Group' : (grant.network_cidr || 'All Networks') }}</small>
                  </div>
                </div>
              </td>
              <td>
                <span :class="['atype', grant.access_type === 'deny' ? 'deny' : (grant.access_type === 'full' ? 'full' : 'read')]">
                  {{ formatAccessType(grant.access_type) }}
                </span>
              </td>
              <td>
                <span :class="grant.is_active ? 'prio' : 'prio off'">
                  {{ grant.is_active ? 'Active' : 'Inactive' }}
                </span>
              </td>
              <td class="mono-cell">
                {{ grant.expires_at ? formatDate(grant.expires_at) : 'Never' }}
              </td>
              <td style="text-align:right">
                <button @click="revokeAccess(grant)" class="revoke">
                  Revoke
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0">
        <span class="mono" style="font-size:11px;color:var(--fg-4)">{{ filteredGrants.length }} item(s)</span>
      </div>
    </div>

    <!-- Grant Access Modal -->
    <TransitionRoot as="template" :show="showGrantModal">
      <Dialog as="div" class="relative z-50" @close="closeGrantModal">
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
                    <ShieldCheckIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> ACCESS GRANT <span class="br">]</span></span>
                    <DialogTitle as="h3">Grant Access</DialogTitle>
                    <p class="sub">Grant network access to a user or group</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="closeGrantModal">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <form @submit.prevent="saveGrant">
                  <div class="dlg-body">
                    <!-- Grant Type Selection -->
                    <div style="margin-bottom:18px">
                      <label class="flabel">Grant To</label>
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn">
                          <span class="truncate" style="display:flex;align-items:center;gap:8px">
                            <component :is="grantForm.grant_type === 'user' ? UserIcon : UserGroupIcon" class="h-4 w-4 flex-shrink-0" aria-hidden="true" />
                            <span class="truncate">{{ selectedGrantTypeLabel }}</span>
                          </span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>

                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                          <MenuItems class="seldrop">
                            <MenuItem v-slot="{ active }" v-for="type in grantTypes" :key="type.value">
                              <button
                                type="button"
                                @click="grantForm.grant_type = type.value"
                                :class="['selopt', active ? 'selopt-active' : '', grantForm.grant_type === type.value ? 'selopt-sel' : '']"
                              >
                                <span class="truncate" style="display:flex;align-items:center;gap:9px">
                                  <component :is="type.value === 'user' ? UserIcon : UserGroupIcon" class="h-4 w-4 flex-shrink-0" aria-hidden="true" />
                                  <span class="truncate">{{ type.label }}</span>
                                </span>
                                <CheckIcon v-if="grantForm.grant_type === type.value" class="selopt-check" aria-hidden="true" />
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>

                    <!-- User Selection (if grant_type === 'user') -->
                    <div v-if="grantForm.grant_type === 'user'" style="margin-bottom:18px">
                      <label class="flabel">User</label>
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn">
                          <span class="truncate" style="display:flex;align-items:center;gap:8px">
                            <UserIcon class="h-4 w-4 flex-shrink-0" aria-hidden="true" />
                            <span class="truncate">{{ selectedGrantUserLabel }}</span>
                          </span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>

                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                          <MenuItems class="seldrop">
                            <MenuItem v-slot="{ active }" v-for="user in sortedUsers" :key="user.id">
                              <button
                                type="button"
                                @click="grantForm.user_id = user.id"
                                :class="['selopt', active ? 'selopt-active' : '', grantForm.user_id === user.id ? 'selopt-sel' : '']"
                              >
                                <span class="flex-1 min-w-0" style="display:flex;align-items:center;gap:9px">
                                  <UserIcon class="h-4 w-4 flex-shrink-0" aria-hidden="true" />
                                  <span class="flex-1 min-w-0">
                                    <span class="block truncate">{{ user.email }}</span>
                                    <span v-if="user.first_name && user.last_name" class="text-xs opacity-75 truncate block">
                                      {{ user.first_name }} {{ user.last_name }}
                                    </span>
                                  </span>
                                </span>
                                <CheckIcon v-if="grantForm.user_id === user.id" class="selopt-check" aria-hidden="true" />
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>

                    <!-- Group Selection (if grant_type === 'group') -->
                    <div v-else style="margin-bottom:18px">
                      <label class="flabel">User Group</label>
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn">
                          <span class="truncate" style="display:flex;align-items:center;gap:8px">
                            <UserGroupIcon class="h-4 w-4 flex-shrink-0" aria-hidden="true" />
                            <span class="truncate">{{ selectedGrantGroupLabel }}</span>
                          </span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>

                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                          <MenuItems class="seldrop">
                            <MenuItem v-slot="{ active }" v-for="group in sortedUserGroups" :key="group.id">
                              <button
                                type="button"
                                @click="grantForm.group_id = group.id"
                                :class="['selopt', active ? 'selopt-active' : '', grantForm.group_id === group.id ? 'selopt-sel' : '']"
                              >
                                <span class="flex-1 min-w-0" style="display:flex;align-items:center;gap:9px">
                                  <UserGroupIcon class="h-4 w-4 flex-shrink-0" aria-hidden="true" />
                                  <span class="flex-1 min-w-0">
                                    <span class="block truncate">{{ group.group_name || group.name }}</span>
                                    <span v-if="group.description" class="text-xs opacity-75 truncate block">
                                      {{ group.description }}
                                    </span>
                                  </span>
                                </span>
                                <CheckIcon v-if="grantForm.group_id === group.id" class="selopt-check" aria-hidden="true" />
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>

                    <!-- Network Target Type Selection -->
                    <div style="margin-bottom:18px">
                      <label class="flabel">Target Type</label>
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn">
                          <span class="truncate" style="display:flex;align-items:center;gap:8px">
                            <component :is="grantForm.network_target_type === 'network' ? GlobeAltIcon : Square3Stack3DIcon" class="h-4 w-4 flex-shrink-0" aria-hidden="true" />
                            <span class="truncate">{{ selectedNetworkTargetTypeLabel }}</span>
                          </span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>

                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                          <MenuItems class="seldrop">
                            <MenuItem v-slot="{ active }" v-for="type in networkTargetTypes" :key="type.value">
                              <button
                                type="button"
                                @click="grantForm.network_target_type = type.value"
                                :class="['selopt', active ? 'selopt-active' : '', grantForm.network_target_type === type.value ? 'selopt-sel' : '']"
                              >
                                <span class="truncate" style="display:flex;align-items:center;gap:9px">
                                  <component :is="type.value === 'network' ? GlobeAltIcon : Square3Stack3DIcon" class="h-4 w-4 flex-shrink-0" aria-hidden="true" />
                                  <span class="truncate">{{ type.label }}</span>
                                </span>
                                <CheckIcon v-if="grantForm.network_target_type === type.value" class="selopt-check" aria-hidden="true" />
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>

                    <!-- Network Selection (if network_target_type === 'network') -->
                    <div v-if="grantForm.network_target_type === 'network'" style="margin-bottom:18px">
                      <label class="flabel">Network</label>
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn">
                          <span class="truncate" style="display:flex;align-items:center;gap:8px">
                            <GlobeAltIcon class="h-4 w-4 flex-shrink-0" aria-hidden="true" />
                            <span class="truncate">{{ selectedGrantNetworkLabel }}</span>
                          </span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>

                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                          <MenuItems class="seldrop">
                            <!-- All Networks Option -->
                            <MenuItem v-slot="{ active }">
                              <button
                                type="button"
                                @click="grantForm.network_id = 'all'"
                                :class="['selopt', active ? 'selopt-active' : '', grantForm.network_id === 'all' ? 'selopt-sel' : '']"
                              >
                                <span class="truncate" style="display:flex;align-items:center;gap:9px">
                                  <GlobeAltIcon class="h-4 w-4 flex-shrink-0" aria-hidden="true" />
                                  <span class="truncate">All Networks</span>
                                </span>
                                <CheckIcon v-if="grantForm.network_id === 'all'" class="selopt-check" aria-hidden="true" />
                              </button>
                            </MenuItem>

                            <!-- Individual Networks -->
                            <MenuItem v-slot="{ active }" v-for="network in sortedNetworks" :key="network.id">
                              <button
                                type="button"
                                @click="grantForm.network_id = network.id"
                                :class="['selopt', active ? 'selopt-active' : '', grantForm.network_id === network.id ? 'selopt-sel' : '']"
                              >
                                <span class="truncate" style="display:flex;align-items:center;gap:9px">
                                  <GlobeAltIcon class="h-4 w-4 flex-shrink-0" aria-hidden="true" />
                                  <span class="truncate">{{ network.name }}</span>
                                </span>
                                <CheckIcon v-if="grantForm.network_id === network.id" class="selopt-check" aria-hidden="true" />
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>

                    <!-- Network Group Selection (if network_target_type === 'network_group') -->
                    <div v-else style="margin-bottom:18px">
                      <label class="flabel">Network Group</label>
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn">
                          <span class="truncate" style="display:flex;align-items:center;gap:8px">
                            <Square3Stack3DIcon class="h-4 w-4 flex-shrink-0" aria-hidden="true" />
                            <span class="truncate">{{ selectedGrantNetworkGroupLabel }}</span>
                          </span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>

                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                          <MenuItems class="seldrop">
                            <MenuItem v-slot="{ active }" v-for="group in sortedNetworkGroups" :key="group.id">
                              <button
                                type="button"
                                @click="grantForm.network_group_id = group.id"
                                :class="['selopt', active ? 'selopt-active' : '', grantForm.network_group_id === group.id ? 'selopt-sel' : '']"
                              >
                                <span class="flex-1 min-w-0" style="display:flex;align-items:center;gap:9px">
                                  <Square3Stack3DIcon class="h-4 w-4 flex-shrink-0" aria-hidden="true" />
                                  <span class="flex-1 min-w-0">
                                    <span class="block truncate">{{ group.group_name }}</span>
                                    <span v-if="group.description" class="text-xs opacity-75 truncate block">
                                      {{ group.description }}
                                    </span>
                                  </span>
                                </span>
                                <CheckIcon v-if="grantForm.network_group_id === group.id" class="selopt-check" aria-hidden="true" />
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>

                    <!-- Access Type Selection -->
                    <div style="margin-bottom:18px">
                      <label class="flabel">Access Type</label>
                      <Menu as="div" class="relative">
                        <MenuButton class="sel selbtn">
                          <span class="truncate" style="display:flex;align-items:center;gap:8px">
                            <ShieldCheckIcon class="h-4 w-4 flex-shrink-0" aria-hidden="true" />
                            <span class="truncate">{{ selectedGrantAccessTypeLabel }}</span>
                          </span>
                          <ChevronDownIcon class="selchev" aria-hidden="true" />
                        </MenuButton>

                        <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                          <MenuItems class="seldrop">
                            <MenuItem v-slot="{ active }" v-for="type in grantAccessTypes" :key="type.value">
                              <button
                                type="button"
                                @click="grantForm.access_type = type.value"
                                :class="['selopt', active ? 'selopt-active' : '', grantForm.access_type === type.value ? 'selopt-sel' : '']"
                              >
                                <span class="truncate" style="display:flex;align-items:center;gap:9px">
                                  <ShieldCheckIcon class="h-4 w-4 flex-shrink-0" aria-hidden="true" />
                                  <span class="truncate">{{ type.label }}</span>
                                </span>
                                <CheckIcon v-if="grantForm.access_type === type.value" class="selopt-check" aria-hidden="true" />
                              </button>
                            </MenuItem>
                          </MenuItems>
                        </transition>
                      </Menu>
                    </div>

                    <!-- Expires At -->
                    <div style="margin-bottom:0">
                      <label class="flabel">
                        <ClockIcon class="h-4 w-4 inline-block mr-1" />
                        Expires At (Optional)
                      </label>
                      <input type="datetime-local" v-model="grantForm.expires_at" class="inp" />
                    </div>
                  </div>

                  <div class="dlg-foot dlg-foot--end">
                    <div class="foot-btns">
                      <button type="button" class="btn btn-ghost" @click="closeGrantModal">Cancel</button>
                      <button type="submit" class="btn btn-primary">Grant Access</button>
                    </div>
                  </div>
                </form>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { fromInputValue, showDate, showTime } from '@/utils/dateTime'
import { ref, computed, onMounted } from 'vue'
import { Menu, MenuButton, MenuItems, MenuItem, Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import {
  ShieldCheckIcon,
  CheckCircleIcon,
  ClockIcon,
  GlobeAltIcon,
  MagnifyingGlassIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  PlusIcon,
  UsersIcon,
  UserIcon,
  CheckIcon,
  UserGroupIcon,
  Square3Stack3DIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'

const { showConfirm } = useDialog()
const { showToast } = useToast()

// State (populated by fetchData() on mount via the access-control / users / networks APIs)
const loading = ref(false)
const error = ref(null)
const grants = ref([])
const users = ref([])
const networks = ref([])

// Sorting
const sortColumn = ref('subject')
const sortOrder = ref<'asc' | 'desc'>('asc')

// Grant Access Modal
const showGrantModal = ref(false)
// The empty grant form, for the initial state, opening and closing alike.
// Opening and closing used to reset the form without network_target_type:
// the dialog then showed "Select target type" with the network-group field,
// and a grant saved that way carried no network at all. network_id starts
// empty so the network is always chosen, never "All Networks" by default.
const emptyGrantForm = () => ({
  grant_type: 'user', // 'user' or 'group'
  user_id: '',
  group_id: '',
  network_target_type: 'network', // 'network' or 'network_group'
  network_id: '',
  network_group_id: '',
  access_type: 'full',
  expires_at: ''
})
const grantForm = ref(emptyGrantForm())
const userGroups = ref([])
const networkGroups = ref([])

const filters = ref({
  search: '',
  user_id: null,
  network_id: null,
  access_type: null
})

const stats = computed(() => ({
  total: grants.value.length,
  active: grants.value.filter(g => g.is_active).length,
  expiring: grants.value.filter(g => g.expires_at && new Date(g.expires_at) < new Date(Date.now() + 7 * 24 * 60 * 60 * 1000)).length,
  networks: new Set(grants.value.map(g => g.network_id)).size
}))

const accessTypes = [
  { value: 'full', label: tr('Full Access') },
  { value: 'deny', label: tr('Deny Access') },
  { value: 'ssh_only', label: tr('SSH Only') },
  { value: 'web_only', label: tr('Web Only') },
  { value: 'rdp_only', label: tr('RDP Only') },
  { value: 'custom', label: tr('Custom') }
]
// The grant form has no port or protocol fields, and the API refuses a custom
// grant without them; the filter menu keeps Custom for existing grants.
const grantAccessTypes = accessTypes.filter(t => t.value !== 'custom')

const grantTypes = [
  { value: 'user', label: tr('Individual User') },
  { value: 'group', label: tr('User Group') }
]

const networkTargetTypes = [
  { value: 'network', label: tr('Individual Network') },
  { value: 'network_group', label: tr('Network Group') }
]

const sortedUsers = computed(() =>
  [...users.value].sort((a, b) =>
    String(a.email ?? '').localeCompare(String(b.email ?? ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

const sortedNetworks = computed(() =>
  [...networks.value].sort((a, b) =>
    String(a.name ?? '').localeCompare(String(b.name ?? ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

const sortedUserGroups = computed(() =>
  [...userGroups.value].sort((a, b) =>
    String(a.group_name || a.name || '').localeCompare(String(b.group_name || b.name || ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

const sortedNetworkGroups = computed(() =>
  [...networkGroups.value].sort((a, b) =>
    String(a.group_name ?? '').localeCompare(String(b.group_name ?? ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

const selectedUserName = computed(() => {
  const user = users.value.find(u => u.id === filters.value.user_id)
  return user ? user.email : null
})

const selectedNetworkName = computed(() => {
  const network = networks.value.find(n => n.id === filters.value.network_id)
  return network ? network.name : null
})

// Grant Modal computed labels
const selectedGrantUserLabel = computed(() => {
  if (!grantForm.value.user_id) return tr('Select a user')
  const user = users.value.find(u => u.id === grantForm.value.user_id)
  if (!user) return tr('Select a user')
  if (user.first_name && user.last_name) {
    return `${user.email} - ${user.first_name} ${user.last_name}`
  }
  return user.email
})

const selectedGrantGroupLabel = computed(() => {
  if (!grantForm.value.group_id) return tr('Select a group')
  const group = userGroups.value.find(g => g.id === grantForm.value.group_id)
  return group ? (group.group_name || group.name) : tr('Select a group')
})

const selectedGrantNetworkLabel = computed(() => {
  if (!grantForm.value.network_id) return tr('Select a network')
  if (grantForm.value.network_id === 'all') return tr('All Networks')
  const network = networks.value.find(n => n.id === grantForm.value.network_id)
  if (!network) return tr('Select a network')
  return network.type ? `${network.name} (${network.type})` : network.name
})

const selectedGrantNetworkGroupLabel = computed(() => {
  if (!grantForm.value.network_group_id) return tr('Select a network group')
  const group = networkGroups.value.find(g => g.id === grantForm.value.network_group_id)
  return group ? group.group_name : tr('Select a network group')
})

const selectedNetworkTargetTypeLabel = computed(() => {
  const type = networkTargetTypes.find(t => t.value === grantForm.value.network_target_type)
  return type ? type.label : tr('Select target type')
})

const selectedGrantAccessTypeLabel = computed(() => {
  const type = accessTypes.find(t => t.value === grantForm.value.access_type)
  return type ? type.label : tr('Select access type')
})

const selectedGrantTypeLabel = computed(() => {
  const type = grantTypes.find(t => t.value === grantForm.value.grant_type)
  return type ? type.label : tr('Select grant type')
})

const filteredGrants = computed(() => {
  const filtered = grants.value.filter(grant => {
    if (filters.value.user_id && grant.user_id !== filters.value.user_id) return false
    if (filters.value.network_id && grant.network_id !== filters.value.network_id) return false
    if (filters.value.access_type && grant.access_type !== filters.value.access_type) return false
    if (filters.value.search) {
      const search = filters.value.search.toLowerCase()
      // The API returns flat fields (user_email, network_name, ...).
      const haystack = [grant.user_email, grant.group_name, grant.network_name, grant.network_group]
        .filter(Boolean).join(' ').toLowerCase()
      if (!haystack.includes(search)) return false
    }
    return true
  })

  // Apply sorting
  return filtered.sort((a, b) => {
    let aVal, bVal

    switch (sortColumn.value) {
      case 'subject':
        aVal = a.grant_source === 'user_group' ? a.group_name : a.user_email
        bVal = b.grant_source === 'user_group' ? b.group_name : b.user_email
        break
      case 'object':
        aVal = a.grant_target === 'network_group' ? a.network_group : a.network_name
        bVal = b.grant_target === 'network_group' ? b.network_group : b.network_name
        break
      case 'access_type':
        aVal = a.access_type
        bVal = b.access_type
        break
      case 'priority':
        aVal = a.priority || 0
        bVal = b.priority || 0
        break
      default:
        return 0
    }

    if (aVal === null || aVal === undefined) return 1
    if (bVal === null || bVal === undefined) return -1

    if (typeof aVal === 'string' && typeof bVal === 'string') {
      return sortOrder.value === 'asc'
        ? aVal.localeCompare(bVal)
        : bVal.localeCompare(aVal)
    }

    return sortOrder.value === 'asc'
      ? (aVal < bVal ? -1 : 1)
      : (aVal > bVal ? -1 : 1)
  })
})

const sortBy = (column: string) => {
  if (sortColumn.value === column) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

const formatAccessType = (type: string) => {
  const types = {
    'full': tr('Full Access'),
    'ssh_only': tr('SSH Only'),
    'web_only': tr('Web Only'),
    'rdp_only': tr('RDP Only'),
    'custom': tr('Custom')
  }
  return types[type] || type
}

const getAccessTypeBadgeClass = (type: string) => {
  const classes = {
    'full': 'bg-secondary-50 text-secondary-700 ring-1 ring-inset ring-secondary-600/20 dark:bg-secondary-500/10 dark:text-secondary-400 dark:ring-secondary-500/20',
    'deny': 'bg-danger-50 text-danger-700 ring-1 ring-inset ring-danger-600/20 dark:bg-danger-500/10 dark:text-danger-400 dark:ring-danger-500/20',
    'ssh_only': 'bg-info-50 text-info-700 ring-1 ring-inset ring-info-600/20 dark:bg-info-500/10 dark:text-info-400 dark:ring-primary-500/20',
    'web_only': 'bg-success-50 text-success-700 ring-1 ring-inset ring-success-600/20 dark:bg-success-500/10 dark:text-success-400 dark:ring-success-500/20',
    'rdp_only': 'bg-primary-50 text-primary-700 ring-1 ring-inset ring-primary-600/20 dark:bg-warning-500/10 dark:text-warning-400 dark:ring-warning-500/20',
    'custom': 'bg-surface-secondary text-text-secondary ring-1 ring-inset ring-border dark:bg-surface-tertiary dark:text-text-tertiary dark:ring-border'
  }
  return classes[type] || classes['custom']
}

const formatDate = (dateString: string) => {
  const date = new Date(dateString)
  return showDate(date) + ' ' + showTime(date)
}

const fetchData = async () => {
  loading.value = true
  error.value = null
  try {
    const { apiRequest, buildApiUrl } = await import('@/config/api')
    const [grantsData, usersData, networksData, groupsData, networkGroupsData] = await Promise.all([
      apiRequest(buildApiUrl('/api/v1/access-control')),
      apiRequest(buildApiUrl('/api/v1/users')),
      apiRequest(buildApiUrl('/api/v1/networks')),
      apiRequest(buildApiUrl('/api/v1/user-groups')),
      apiRequest(buildApiUrl('/api/v1/network-groups'))
    ])

    grants.value = grantsData.data || []
    users.value = usersData.users || []
    networks.value = networksData.networks || []
    userGroups.value = groupsData.data || []
    networkGroups.value = networkGroupsData.data || []
  } catch (err: any) {
    error.value = err.message || tr('Failed to load access grants')
  } finally {
    loading.value = false
  }
}

const openGrantModal = () => {
  grantForm.value = emptyGrantForm()
  showGrantModal.value = true
}

const closeGrantModal = () => {
  showGrantModal.value = false
  grantForm.value = emptyGrantForm()
}

const saveGrant = async () => {
  try {
    const { apiRequest, buildApiUrl } = await import('@/config/api')

    // Build payload for unified access control API
    const payload: any = {
      access_type: grantForm.value.access_type,
      // datetime-local gives "2026-12-22T10:00" in the zone of the user; the API wants
      // RFC 3339 with a zone, and rejected the raw value with a 400.
      expires_at: grantForm.value.expires_at ? fromInputValue(grantForm.value.expires_at).toISOString() : null,
      priority: 1000
    }

    // Set subject (user, user_group, or all_users)
    if (grantForm.value.grant_type === 'user') {
      payload.user_id = grantForm.value.user_id
    } else {
      payload.user_group_id = grantForm.value.group_id
    }

    // Set object (network, network_group, or all_networks)
    if (grantForm.value.network_target_type === 'network') {
      if (grantForm.value.network_id === 'all') {
        payload.applies_to_all_networks = true
      } else {
        payload.network_id = grantForm.value.network_id
      }
    } else {
      payload.network_group_id = grantForm.value.network_group_id
    }

    await apiRequest(buildApiUrl('/api/v1/access-control'), {
      method: 'POST',
      body: JSON.stringify(payload)
    })

    closeGrantModal()
    await fetchData()
  } catch (err) {
    console.error('Failed to grant access:', err)
    const reason = err instanceof Error && err.message ? `: ${err.message}` : ''
    showToast(tr('Failed to grant access{0}', [reason]), 'error')
  }
}

const revokeAccess = async (grant: any) => {
  const targetName = grant.grant_target === 'network_group' ? grant.network_group : grant.network_name
  const sourceName = grant.grant_source === 'user_group' ? grant.group_name : grant.user_email
  const confirmed = await showConfirm({
    title: tr('Revoke Access'),
    message: tr('Are you sure you want to revoke access for {0} to {1}?', [sourceName, targetName]),
    confirmText: tr('Revoke'),
    cancelText: tr('Cancel'),
    danger: true
  })
  if (!confirmed) return
  try {
    const { apiRequest, buildApiUrl } = await import('@/config/api')
    await apiRequest(buildApiUrl(`/api/v1/access-control/${grant.id}`), {
      method: 'DELETE'
    })
    await fetchData()
  } catch (err: any) {
    error.value = err.message || tr('Failed to revoke access')
    showToast(tr('Failed to revoke access'), 'error')
  }
}

onMounted(() => {
  fetchData()
})
</script>

<style scoped>
/* ===== KPI strip children (verbatim from mockup inline style; .dx-kpi shell is global) ===== */
.dx-kpi::after{content:"";position:absolute;left:0;right:0;bottom:0;height:3px;background:var(--acc,linear-gradient(90deg,var(--teal),transparent))}
.dx-kpi .top{display:flex;align-items:flex-start;justify-content:space-between}
.dx-kpi .l{font-family:var(--mono);font-size:11px;letter-spacing:.08em;text-transform:uppercase;color:var(--fg-3)}
.dx-kpi .mk{width:34px;height:34px;border-radius:10px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.dx-kpi .mk svg{width:18px;height:18px}
.dx-kpi .v{font-size:36px;font-weight:700;letter-spacing:-.03em;line-height:1;margin:16px 0 6px;color:var(--fg)}
.dx-kpi .d{font-size:11.5px;color:var(--fg-4)}

/* ===== toolbar (ported from console mockup .dx-tools / .dx-search / .dx-sel) ===== */
.dx-tools{display:flex;align-items:center;gap:12px;margin-bottom:20px;margin-top:18px;flex-wrap:wrap}
.dx-search{position:relative;flex:1;min-width:200px;max-width:320px}
.dx-search svg{position:absolute;left:14px;top:50%;transform:translateY(-50%);width:16px;height:16px;color:var(--fg-4)}
.dx-search input{width:100%;font-family:var(--sans);font-size:14px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:11px 14px 11px 40px;outline:none}
:global(body.light) .dx-search input{background:#fff}
.dx-search input:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.15)}
.dx-sel{display:inline-flex;align-items:center;gap:9px;font-size:14px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:11px 15px;cursor:pointer;transition:.2s;white-space:nowrap}
:global(body.light) .dx-sel{background:#fff}
.dx-sel:hover{border-color:var(--line-teal)}
.dx-sel svg{width:14px;height:14px;color:var(--fg-4)}
.dx-spacer{flex:1}

/* ===== subject / object cells + access-type / priority / revoke (verbatim from mockup) ===== */
.subj{display:flex;align-items:center;gap:12px}
.subj .si{width:32px;height:32px;border-radius:9px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.subj .si svg{width:17px;height:17px}
.subj b{font-size:13.5px;font-weight:600;color:var(--fg);display:block}
.subj small{font-family:var(--mono);font-size:11px;color:var(--fg-4)}
.atype{font-family:var(--mono);font-size:11.5px;font-weight:600;padding:5px 11px;border-radius:8px;border:1px solid;display:inline-block}
.atype.deny{color:var(--danger-fg);background:rgba(238,66,61,.12);border-color:rgba(238,66,61,.3)}
.atype.full{color:var(--teal);background:rgba(0,205,171,.12);border-color:var(--line-teal)}
.atype.read{color:#7fd0ff;background:rgba(59,130,246,.12);border-color:rgba(59,130,246,.3)}
.prio{font-family:var(--mono);font-size:11.5px;font-weight:600;color:var(--ok-fg);background:rgba(34,197,94,.12);border:1px solid rgba(34,197,94,.3);border-radius:8px;padding:4px 10px}
.prio.off{color:var(--fg-3);background:rgba(127,140,150,.12);border-color:var(--line-2)}
.revoke{font-family:var(--sans);font-size:13px;font-weight:600;color:var(--danger-fg);background:transparent;border:0;cursor:pointer;transition:.15s}
.revoke:hover{text-decoration:underline}
.mono-cell{font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}

/* sortable column header buttons */
.sorthead{display:inline-flex;align-items:center;gap:6px;font-family:var(--mono);font-size:10.5px;letter-spacing:.06em;text-transform:uppercase;color:var(--fg-4);font-weight:500;background:transparent;border:0;cursor:pointer;padding:0}
.sorthead:hover{color:var(--fg-2)}
.sorticon{width:14px;height:14px;color:var(--fg-4)}
.sorticon.sortable{visibility:hidden}
.sorthead:hover .sorticon.sortable{visibility:visible}

/* ===== buttons (mockup admin-kit: inline, auto-width — overrides console-kit full-width .btn) ===== */
.btn{width:auto;display:inline-flex;align-items:center;justify-content:center;gap:8px;font-family:var(--sans);font-weight:600;font-size:13.5px;border:0;cursor:pointer;border-radius:11px;padding:10px 17px;transition:.2s;white-space:nowrap}
.btn :deep(svg),.btn svg{width:16px;height:16px;margin:0}
.btn-sm{padding:7px 13px;font-size:12.5px;border-radius:9px}
.btn-primary{background:var(--teal);color:#04231d;box-shadow:0 10px 24px -10px rgba(0,205,171,.6)}
.btn-primary:hover{background:var(--teal-2);transform:translateY(-1px)}
.btn-ghost{background:transparent;color:var(--fg);border:1px solid var(--line-2)}
.btn-ghost:hover{border-color:var(--line-teal);background:rgba(0,205,171,.06)}

/* ===== Headless-UI dropdown panels — console look (copied from UsersView) ===== */
.dx-menu{min-width:220px;background:var(--card);border:1px solid var(--line-2);border-radius:12px;box-shadow:0 22px 50px -18px rgba(0,0,0,.6);overflow:hidden;padding:7px}
:global(body.light) .dx-menu{background:#fff}
.dx-menu :deep(button),.dx-menu :deep(a){display:flex;align-items:center;gap:11px;width:100%;font-size:13.5px;color:var(--fg-2);padding:11px 13px;border-radius:9px;background:transparent;border:0;cursor:pointer;text-align:left;transition:.15s;text-decoration:none}
.dx-menu :deep(button:hover),.dx-menu :deep(a:hover),.dx-menu :deep(.active){background:rgba(0,205,171,.1);color:var(--teal)}
.dx-menu :deep(svg){width:16px;height:16px;flex:none}
</style>

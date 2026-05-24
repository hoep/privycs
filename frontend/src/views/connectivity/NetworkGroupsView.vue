<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Modern Clean Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <Square3Stack3DIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  Network Groups
                </h1>
                <p class="text-sm text-text-secondary">
                  Organize networks into logical groups for access control
                </p>
              </div>
            </div>
          </div>
        </div>

        <!-- Tabs -->
        <div class="mt-6">
          <nav class="flex space-x-8">
            <router-link
              to="/connectivity/networks"
              :class="[
                $route.path === '/connectivity/networks'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <GlobeAltIcon class="h-4 w-4" />
              <span>Networks</span>
            </router-link>
            <router-link
              to="/connectivity/network-groups"
              :class="[
                $route.path === '/connectivity/network-groups'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <Square3Stack3DIcon class="h-4 w-4" />
              <span>Network Groups</span>
            </router-link>
            <router-link
              to="/connectivity/templates"
              :class="[
                $route.path === '/connectivity/templates'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <MapIcon class="h-4 w-4" />
              <span>Route Templates</span>
            </router-link>
            <router-link
              to="/connectivity/groups"
              :class="[
                $route.path === '/connectivity/groups'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <ServerIcon class="h-4 w-4" />
              <span>Agent Groups</span>
            </router-link>
            <router-link
              to="/connectivity/assignments"
              :class="[
                $route.path === '/connectivity/assignments'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <ArrowsRightLeftIcon class="h-4 w-4" />
              <span>Assignments</span>
            </router-link>
            <router-link
              to="/connectivity/domain-routing"
              :class="[
                $route.path === '/connectivity/domain-routing'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <GlobeAltIcon class="h-4 w-4" />
              <span>Domain Routing</span>
            </router-link>
            <router-link
              to="/connectivity/services"
              :class="[
                $route.path === '/connectivity/services'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <CircleStackIcon class="h-4 w-4" />
              <span>Services</span>
            </router-link>
          </nav>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stat Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Groups</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ networkGroups.length }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <FolderIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Network groups defined</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Networks</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ totalNetworksInGroups }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                  <GlobeAltIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Networks assigned across all groups</p>
          </div>
          <div class="h-1 bg-secondary-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Avg Networks/Group</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ avgNetworksPerGroup }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <ChartBarIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Average networks per group</p>
          </div>
          <div class="h-1 bg-success-500"></div>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="flex items-center justify-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
      </div>

      <!-- Empty State -->
      <div v-else-if="networkGroups.length === 0" class="bg-surface rounded-xl shadow-sm border border-border">
        <div class="px-4 py-12 text-center">
          <Square3Stack3DIcon class="mx-auto h-12 w-12 text-text-tertiary" />
          <h3 class="mt-2 text-sm font-semibold text-text">No network groups</h3>
          <p class="mt-1 text-sm text-text-secondary">Get started by creating a network group.</p>
          <div class="mt-6">
            <button
              @click="openCreateModal"
              class="inline-flex items-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700"
            >
              <PlusIcon class="-ml-0.5 mr-1.5 h-5 w-5" />
              Create Network Group
            </button>
          </div>
        </div>
      </div>

      <!-- Network Groups Table -->
      <div v-else class="bg-surface rounded-xl shadow-sm border border-border">
        <div class="p-6 border-b border-border">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-text">Network Groups</h3>
              <p class="mt-1 text-sm text-text-secondary">{{ sortedGroups.length }} group(s)</p>
            </div>
            <div class="flex items-center space-x-4">
              <div v-if="totalPages > 1" class="flex items-center space-x-2">
                <button
                  @click="currentPage = Math.max(1, currentPage - 1)"
                  :disabled="currentPage === 1"
                  class="px-2 py-1 text-sm text-text-secondary hover:text-text disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  <ChevronLeftIcon class="h-5 w-5" />
                </button>
                <span class="text-sm text-text-secondary">
                  Page {{ currentPage }} of {{ totalPages }}
                </span>
                <button
                  @click="currentPage = Math.min(totalPages, currentPage + 1)"
                  :disabled="currentPage === totalPages"
                  class="px-2 py-1 text-sm text-text-secondary hover:text-text disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  <ChevronRightIcon class="h-5 w-5" />
                </button>
              </div>
              <button
                @click="openCreateModal"
                class="inline-flex items-center px-3 py-1.5 bg-primary-600 hover:bg-primary-700 text-white text-xs font-medium rounded-lg transition-colors"
              >
                <PlusIcon class="h-3.5 w-3.5 mr-1.5" />
                Create Group
              </button>
            </div>
          </div>
        </div>

        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-border">
            <thead class="bg-surface-secondary">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('group_name')" class="group inline-flex">
                    Group Name
                    <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                      <ChevronDownIcon v-if="sortColumn === 'group_name' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'group_name' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  Description
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  Color
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('member_count')" class="group inline-flex">
                    Members
                    <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                      <ChevronDownIcon v-if="sortColumn === 'member_count' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'member_count' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  Status
                </th>
                <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">
                  Actions
                </th>
              </tr>
            </thead>
            <tbody class="bg-surface divide-y divide-border">
              <tr v-for="group in paginatedGroups" :key="group.id" class="hover:bg-surface-hover">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="flex items-center">
                    <component
                      :is="getIcon(group.icon)"
                      :style="{ color: group.color || '#3B82F6' }"
                      class="flex-shrink-0 h-6 w-6"
                    />
                    <div class="ml-3">
                      <div class="text-sm font-medium text-text">{{ group.group_name }}</div>
                    </div>
                  </div>
                </td>
                <td class="px-6 py-4">
                  <div class="text-sm text-text-secondary">
                    {{ group.description || '-' }}
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="flex items-center space-x-2">
                    <div
                      :style="{ backgroundColor: group.color || '#3B82F6' }"
                      class="w-6 h-6 rounded border border-border"
                    ></div>
                    <span class="text-sm text-text-secondary">{{ group.color || '#3B82F6' }}</span>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="text-sm text-text">{{ group.member_count || 0 }} networks</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-300">
                    Active
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium space-x-2">
                  <AppTooltip text="Edit group">
                  <button
                    @click="editGroup(group)"
                    class="text-info-600 hover:text-info-900 dark:text-info-400"
                   
                  >
                    <PencilIcon class="h-5 w-5" />
                  </button>
                  </AppTooltip>
                  <AppTooltip text="Manage members">
                  <button
                    @click="openManageModal(group)"
                    class="text-secondary-600 hover:text-secondary-900 dark:text-secondary-400"
                   
                  >
                    <UsersIcon class="h-5 w-5" />
                  </button>
                  </AppTooltip>
                  <AppTooltip text="Delete group">
                  <button
                    @click="deleteGroup(group)"
                    class="text-error-600 hover:text-error-900 dark:text-error-400"
                   
                  >
                    <TrashIcon class="h-5 w-5" />
                  </button>
                  </AppTooltip>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div v-if="sortedGroups.length > 0" class="px-6 py-4 border-t border-border rounded-b-xl">
          <div class="flex items-center justify-between">
            <span class="text-sm text-text-secondary">
              Showing {{ ((currentPage - 1) * itemsPerPage) + 1 }} to {{ Math.min(currentPage * itemsPerPage, sortedGroups.length) }} of {{ sortedGroups.length }} group(s)
            </span>
            <div v-if="totalPages > 1" class="flex items-center space-x-2">
              <button
                @click="currentPage = Math.max(1, currentPage - 1)"
                :disabled="currentPage === 1"
                class="px-2 py-1 text-sm text-text-secondary hover:text-text disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <ChevronLeftIcon class="h-5 w-5" />
              </button>
              <span class="text-sm text-text-secondary">
                Page {{ currentPage }} of {{ totalPages }}
              </span>
              <button
                @click="currentPage = Math.min(totalPages, currentPage + 1)"
                :disabled="currentPage === totalPages"
                class="px-2 py-1 text-sm text-text-secondary hover:text-text disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <ChevronRightIcon class="h-5 w-5" />
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Create/Edit Network Group Modal -->
    <TransitionRoot :show="showCreateModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showCreateModal = false">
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
              <DialogPanel class="relative transform overflow-visible rounded-lg bg-surface px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div>
                  <div class="mt-3 text-center sm:mt-0 sm:text-left">
                    <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                      {{ isEditMode ? 'Edit Network Group' : 'Create Network Group' }}
                    </DialogTitle>
                    <div class="mt-4 space-y-4">
                      <div>
                        <label class="block text-sm font-medium text-text mb-1">
                          Group Name *
                        </label>
                        <input
                          v-model="newGroup.group_name"
                          type="text"
                          class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-primary-500"
                          placeholder="e.g., Cloud Networks"
                        />
                      </div>

                      <div>
                        <label class="block text-sm font-medium text-text mb-1">
                          Description
                        </label>
                        <textarea
                          v-model="newGroup.description"
                          rows="3"
                          class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-primary-500"
                          placeholder="Optional description"
                        ></textarea>
                      </div>

                      <div class="grid grid-cols-2 gap-4">
                        <div>
                          <label class="block text-sm font-medium text-text mb-1">
                            Color
                          </label>
                          <input
                            v-model="newGroup.color"
                            type="color"
                            class="w-full h-10 rounded-lg cursor-pointer"
                          />
                        </div>

                        <div>
                          <label class="block text-sm font-medium text-text mb-1">
                            Icon
                          </label>
                          <Menu as="div" class="relative inline-block w-full">
                            <MenuButton class="inline-flex w-full justify-between gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
                              <span class="flex items-center">
                                <component :is="getIconComponent(newGroup.icon)" class="mr-2 h-5 w-5 text-text-tertiary" />
                                {{ getIconLabel(newGroup.icon) }}
                              </span>
                              <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
                            </MenuButton>
                            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                              <MenuItems class="absolute right-0 z-[100] mt-2 w-full origin-top-right divide-y divide-border rounded-md bg-surface border border-border shadow-lg">
                                <div class="py-1">
                                  <MenuItem v-slot="{ active }">
                                    <button @click="newGroup.icon = 'CloudIcon'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                                      <CloudIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                                      Cloud
                                    </button>
                                  </MenuItem>
                                  <MenuItem v-slot="{ active }">
                                    <button @click="newGroup.icon = 'ServerIcon'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                                      <ServerIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                                      Server
                                    </button>
                                  </MenuItem>
                                  <MenuItem v-slot="{ active }">
                                    <button @click="newGroup.icon = 'GlobeAltIcon'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                                      <GlobeAltIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                                      Globe
                                    </button>
                                  </MenuItem>
                                  <MenuItem v-slot="{ active }">
                                    <button @click="newGroup.icon = 'ShieldCheckIcon'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                                      <ShieldCheckIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                                      Shield
                                    </button>
                                  </MenuItem>
                                  <MenuItem v-slot="{ active }">
                                    <button @click="newGroup.icon = 'BuildingOfficeIcon'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                                      <BuildingOfficeIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                                      Office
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
                </div>
                <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
                  <button
                    @click="createGroup"
                    :disabled="!newGroup.group_name"
                    type="button"
                    class="inline-flex w-full justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700 sm:ml-3 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    {{ isEditMode ? 'Update Group' : 'Create Group' }}
                  </button>
                  <button
                    @click="showCreateModal = false"
                    type="button"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary sm:mt-0 sm:w-auto"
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

    <!-- Manage Networks Modal - Tailwind Plus Style -->
    <TransitionRoot :show="showManageModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showManageModal = false">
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
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-3xl sm:p-6">
                <div>
                  <div class="sm:flex sm:items-start">
                    <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/30 sm:mx-0 sm:h-10 sm:w-10">
                      <Square3Stack3DIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                    </div>
                    <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left flex-1">
                      <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                        Manage Networks - {{ selectedGroup?.group_name }}
                      </DialogTitle>
                      <p class="text-sm text-text-secondary mt-1">
                        Assign and remove networks from this group
                      </p>
                    </div>
                  </div>

                  <!-- Two Column Layout: Available Networks (Left) and Assigned Networks (Right) -->
                  <div class="mt-6 grid grid-cols-2 gap-6">
                    <!-- Available Networks (LEFT) -->
                    <div>
                      <h4 class="text-sm font-medium text-text mb-3">
                        Available Networks ({{ availableNetworks.length }})
                      </h4>
                      <div class="border border-border rounded-lg max-h-96 overflow-y-auto">
                        <div v-if="availableNetworks.length === 0" class="p-4 text-center text-sm text-text-secondary">
                          All networks are assigned
                        </div>
                        <div
                          v-for="network in availableNetworks"
                          :key="network.id"
                          class="p-3 border-b border-border last:border-b-0 hover:bg-surface-hover flex items-center justify-between"
                        >
                          <div class="flex items-center space-x-3">
                            <GlobeAltIcon class="h-5 w-5 text-text-secondary" />
                            <div>
                              <div class="flex items-center space-x-2">
                                <p class="text-sm font-medium text-text">{{ network.network_name || network.name }}</p>
                                <span v-if="network.description && network.description.startsWith('Auto-discovered')" class="inline-flex items-center px-1.5 py-0.5 rounded text-[10px] font-medium bg-info-100 dark:bg-info-900/30 text-info-700 dark:text-info-400">
                                  discovered
                                </span>
                              </div>
                              <p class="text-xs text-text-secondary">{{ network.network_cidr || network.cidr }}</p>
                            </div>
                          </div>
                          <AppTooltip text="Add to group">
                          <button
                            @click="addNetworkToGroup(network)"
                            class="p-1 text-success-600 hover:text-success-700 dark:text-success-400 dark:hover:text-success-300"
                           
                          >
                            <PlusCircleIcon class="h-5 w-5" />
                          </button>
                          </AppTooltip>
                        </div>
                      </div>
                    </div>

                    <!-- Assigned Networks (RIGHT) -->
                    <div>
                      <h4 class="text-sm font-medium text-text mb-3">
                        Assigned Networks ({{ assignedNetworks.length }})
                      </h4>
                      <div class="border border-border rounded-lg max-h-96 overflow-y-auto">
                        <div v-if="assignedNetworks.length === 0" class="p-4 text-center text-sm text-text-secondary">
                          No networks assigned
                        </div>
                        <div
                          v-for="network in assignedNetworks"
                          :key="network.id"
                          class="p-3 border-b border-border last:border-b-0 hover:bg-surface-hover flex items-center justify-between"
                        >
                          <div class="flex items-center space-x-3">
                            <GlobeAltIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
                            <div>
                              <div class="flex items-center space-x-2">
                                <p class="text-sm font-medium text-text">{{ network.network_name || network.name }}</p>
                                <span v-if="network.description && network.description.startsWith('Auto-discovered')" class="inline-flex items-center px-1.5 py-0.5 rounded text-[10px] font-medium bg-info-100 dark:bg-info-900/30 text-info-700 dark:text-info-400">
                                  discovered
                                </span>
                              </div>
                              <p class="text-xs text-text-secondary">{{ network.network_cidr || network.cidr }}</p>
                            </div>
                          </div>
                          <AppTooltip text="Remove from group">
                          <button
                            @click="removeNetworkFromGroup(network)"
                            class="p-1 text-error-600 hover:text-error-700 dark:text-error-400 dark:hover:text-error-300"
                           
                          >
                            <MinusCircleIcon class="h-5 w-5" />
                          </button>
                          </AppTooltip>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
                  <button
                    @click="showManageModal = false"
                    type="button"
                    class="inline-flex w-full justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700 sm:ml-3 sm:w-auto"
                  >
                    Done
                  </button>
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
import { ref, computed, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'
import {
  Square3Stack3DIcon,
  GlobeAltIcon,
  MapIcon,
  ServerIcon,
  ArrowsRightLeftIcon,
  PlusIcon,
  PencilIcon,
  TrashIcon,
  ArrowPathIcon,
  CloudIcon,
  ShieldCheckIcon,
  BuildingOfficeIcon,
  PlusCircleIcon,
  MinusCircleIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  UsersIcon,
  CircleStackIcon,
  FolderIcon,
  ChartBarIcon
} from '@heroicons/vue/24/outline'
import { apiRequest, buildApiUrl } from '@/config/api'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const { showConfirm } = useDialog()
const { showToast } = useToast()

const networkGroups = ref([])
const allNetworks = ref([])
const loading = ref(true)
const showCreateModal = ref(false)
const showManageModal = ref(false)
const selectedGroup = ref(null)
const assignedNetworks = ref([])
const loadingMembers = ref(false)
const isEditMode = ref(false)
const currentEditId = ref(null)

// Pagination
const currentPage = ref(1)
const itemsPerPage = 20

// Sorting
const sortColumn = ref('group_name')
const sortOrder = ref('asc')

const newGroup = ref({
  group_name: '',
  description: '',
  color: '#3B82F6',
  icon: 'ServerIcon'
})

const getIcon = (iconName) => {
  const icons = {
    CloudIcon,
    ServerIcon,
    GlobeAltIcon,
    ShieldCheckIcon,
    BuildingOfficeIcon
  }
  return icons[iconName] || ServerIcon
}

// Stat card computeds
const totalNetworksInGroups = computed(() => networkGroups.value.reduce((sum, g) => sum + (g.member_count || 0), 0))
const avgNetworksPerGroup = computed(() => {
  if (networkGroups.value.length === 0) return '0'
  return (totalNetworksInGroups.value / networkGroups.value.length).toFixed(1)
})

const availableNetworks = computed(() => {
  const assignedIds = new Set(assignedNetworks.value.map(n => n.id))
  return allNetworks.value.filter(n => !assignedIds.has(n.id))
})

const sortedGroups = computed(() => {
  const sorted = [...networkGroups.value].sort((a, b) => {
    const aVal = a[sortColumn.value]
    const bVal = b[sortColumn.value]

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
  return sorted
})

const totalPages = computed(() => Math.ceil(sortedGroups.value.length / itemsPerPage))

const paginatedGroups = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage
  const end = start + itemsPerPage
  return sortedGroups.value.slice(start, end)
})

const sortBy = (column) => {
  if (sortColumn.value === column) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

const loadNetworkGroups = async () => {
  loading.value = true
  try {
    const url = buildApiUrl('/api/v1/network-groups')
    const data = await apiRequest(url)
    networkGroups.value = data.data || []
  } catch (error) {
    console.error('Failed to load network groups:', error)
  } finally {
    loading.value = false
  }
}

const loadAllNetworks = async () => {
  try {
    const url = buildApiUrl('/api/v1/networks')
    const data = await apiRequest(url)
    allNetworks.value = data.networks || []
  } catch (error) {
    console.error('Failed to load networks:', error)
  }
}

const openCreateModal = () => {
  isEditMode.value = false
  currentEditId.value = null
  newGroup.value = {
    group_name: '',
    description: '',
    color: '#3B82F6',
    icon: 'ServerIcon'
  }
  showCreateModal.value = true
}

const editGroup = (group) => {
  isEditMode.value = true
  currentEditId.value = group.id
  newGroup.value = {
    group_name: group.group_name,
    description: group.description || '',
    color: group.color || '#3B82F6',
    icon: group.icon || 'ServerIcon'
  }
  showCreateModal.value = true
}

const createGroup = async () => {
  try {
    const url = buildApiUrl(isEditMode.value ? `/api/v1/network-groups/${currentEditId.value}` : '/api/v1/network-groups')
    await apiRequest(url, {
      method: isEditMode.value ? 'PUT' : 'POST',
      body: JSON.stringify(newGroup.value)
    })
    showCreateModal.value = false
    newGroup.value = {
      group_name: '',
      description: '',
      color: '#3B82F6',
      icon: 'ServerIcon'
    }
    await loadNetworkGroups()
  } catch (error) {
    console.error('Failed to save network group:', error)
    showToast('Failed to save network group', 'error')
  }
}

const openManageModal = async (group) => {
  selectedGroup.value = group
  showManageModal.value = true
  loadingMembers.value = true
  try {
    const url = buildApiUrl(`/api/v1/network-groups/${group.id}/members`)
    const data = await apiRequest(url)
    assignedNetworks.value = data.data || []
  } catch (error) {
    console.error('Failed to load group members:', error)
    assignedNetworks.value = []
  } finally {
    loadingMembers.value = false
  }
}

const addNetworkToGroup = async (network) => {
  try {
    const url = buildApiUrl(`/api/v1/network-groups/${selectedGroup.value.id}/members`)
    await apiRequest(url, {
      method: 'POST',
      body: JSON.stringify({ network_id: network.id })
    })
    assignedNetworks.value.push(network)
    await loadNetworkGroups()
  } catch (error) {
    console.error('Failed to add network to group:', error)
    showToast('Failed to add network to group', 'error')
  }
}

const removeNetworkFromGroup = async (network) => {
  try {
    const url = buildApiUrl(`/api/v1/network-groups/${selectedGroup.value.id}/members/${network.id}`)
    await apiRequest(url, { method: 'DELETE' })
    assignedNetworks.value = assignedNetworks.value.filter(n => n.id !== network.id)
    await loadNetworkGroups()
  } catch (error) {
    console.error('Failed to remove network from group:', error)
    showToast('Failed to remove network from group', 'error')
  }
}

const deleteGroup = async (group) => {
  const confirmed = await showConfirm({
    title: 'Delete Network Group',
    message: `Are you sure you want to delete network group "${group.group_name}"? This action cannot be undone.`,
    confirmText: 'Delete',
    cancelText: 'Cancel',
    danger: true
  })
  if (!confirmed) return

  try {
    const url = buildApiUrl(`/api/v1/network-groups/${group.id}`)
    await apiRequest(url, { method: 'DELETE' })
    await loadNetworkGroups()
  } catch (error) {
    console.error('Failed to delete network group:', error)
    showToast('Failed to delete network group', 'error')
  }
}

// Helper functions for icon dropdown
const getIconComponent = (iconName) => {
  const iconMap = {
    'CloudIcon': CloudIcon,
    'ServerIcon': ServerIcon,
    'GlobeAltIcon': GlobeAltIcon,
    'ShieldCheckIcon': ShieldCheckIcon,
    'BuildingOfficeIcon': BuildingOfficeIcon
  }
  return iconMap[iconName] || ServerIcon
}

const getIconLabel = (iconName) => {
  const labelMap = {
    'CloudIcon': 'Cloud',
    'ServerIcon': 'Server',
    'GlobeAltIcon': 'Globe',
    'ShieldCheckIcon': 'Shield',
    'BuildingOfficeIcon': 'Office'
  }
  return labelMap[iconName] || 'Server'
}

onMounted(async () => {
  await Promise.all([loadNetworkGroups(), loadAllNetworks()])
})
</script>

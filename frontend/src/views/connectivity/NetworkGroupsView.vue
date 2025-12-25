<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Modern Clean Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-gradient-to-br from-info-600 to-info-600 rounded-lg flex items-center justify-center">
                <Square3Stack3DIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Network Groups
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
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
                  ? 'text-info-600 dark:text-info-400 font-semibold bg-info-50 dark:bg-info-900/20'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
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
                  ? 'text-info-600 dark:text-info-400 font-semibold bg-info-50 dark:bg-info-900/20'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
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
                  ? 'text-info-600 dark:text-info-400 font-semibold bg-info-50 dark:bg-info-900/20'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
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
                  ? 'text-info-600 dark:text-info-400 font-semibold bg-info-50 dark:bg-info-900/20'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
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
                  ? 'text-info-600 dark:text-info-400 font-semibold bg-info-50 dark:bg-info-900/20'
                  : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <ArrowsRightLeftIcon class="h-4 w-4" />
              <span>Assignments</span>
            </router-link>
          </nav>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-6 py-8">
      <div class="flex items-center justify-between mb-6">
        <div class="flex items-center space-x-4">
          <button
            @click="loadNetworkGroups"
            :disabled="loading"
            class="inline-flex items-center px-4 py-2 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 text-gray-700 dark:text-gray-300 text-sm font-medium rounded-lg hover:bg-gray-50 dark:hover:bg-gray-600 transition-colors"
          >
            <ArrowPathIcon :class="['h-5 w-5 mr-2', loading && 'animate-spin']" />
            Refresh
          </button>
        </div>
        <button
          @click="openCreateModal"
          class="inline-flex items-center px-4 py-2 bg-info-600 hover:bg-info-700 text-white text-sm font-medium rounded-lg transition-colors"
        >
          <PlusIcon class="h-5 w-5 mr-2" />
          Create Network Group
        </button>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="flex items-center justify-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-info-600"></div>
      </div>

      <!-- Empty State -->
      <div v-else-if="networkGroups.length === 0" class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="px-4 py-12 text-center">
          <Square3Stack3DIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No network groups</h3>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Get started by creating a network group.</p>
          <div class="mt-6">
            <button
              @click="openCreateModal"
              class="inline-flex items-center rounded-md bg-info-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-info-500"
            >
              <PlusIcon class="-ml-0.5 mr-1.5 h-5 w-5" />
              Create Network Group
            </button>
          </div>
        </div>
      </div>

      <!-- Network Groups Table -->
      <div v-else class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
            <thead class="bg-gray-50 dark:bg-gray-900/50">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  <button @click="sortBy('group_name')" class="group inline-flex">
                    Group Name
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'group_name' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'group_name' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Description
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Color
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  <button @click="sortBy('member_count')" class="group inline-flex">
                    Members
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'member_count' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'member_count' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Status
                </th>
                <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                  Actions
                </th>
              </tr>
            </thead>
            <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
              <tr v-for="group in paginatedGroups" :key="group.id" class="hover:bg-gray-50 dark:hover:bg-gray-700/50">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="flex items-center">
                    <div
                      :style="{ backgroundColor: group.color || '#3B82F6' }"
                      class="flex-shrink-0 h-10 w-10 rounded-lg flex items-center justify-center text-white"
                    >
                      <component :is="getIcon(group.icon)" class="h-6 w-6" />
                    </div>
                    <div class="ml-4">
                      <div class="text-sm font-medium text-gray-900 dark:text-white">{{ group.group_name }}</div>
                    </div>
                  </div>
                </td>
                <td class="px-6 py-4">
                  <div class="text-sm text-gray-600 dark:text-gray-400">
                    {{ group.description || '-' }}
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="flex items-center space-x-2">
                    <div
                      :style="{ backgroundColor: group.color || '#3B82F6' }"
                      class="w-6 h-6 rounded border border-gray-200 dark:border-gray-600"
                    ></div>
                    <span class="text-sm text-gray-600 dark:text-gray-400">{{ group.color || '#3B82F6' }}</span>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="text-sm text-gray-900 dark:text-white">{{ group.member_count || 0 }} networks</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-300">
                    Active
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium space-x-2">
                  <button
                    @click="editGroup(group)"
                    class="text-info-600 hover:text-info-900 dark:text-info-400"
                    title="Edit group"
                  >
                    <PencilIcon class="h-5 w-5" />
                  </button>
                  <button
                    @click="openManageModal(group)"
                    class="text-secondary-600 hover:text-secondary-900 dark:text-secondary-400"
                    title="Manage members"
                  >
                    <UsersIcon class="h-5 w-5" />
                  </button>
                  <button
                    @click="deleteGroup(group)"
                    class="text-error-600 hover:text-error-900 dark:text-error-400"
                    title="Delete group"
                  >
                    <TrashIcon class="h-5 w-5" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div v-if="sortedGroups.length > 0" class="px-6 py-4 bg-gray-50 dark:bg-gray-900/50 border-t border-gray-200 dark:border-gray-700">
          <div class="flex items-center justify-between">
            <span class="text-sm text-gray-500 dark:text-gray-400">
              Showing {{ ((currentPage - 1) * itemsPerPage) + 1 }} to {{ Math.min(currentPage * itemsPerPage, sortedGroups.length) }} of {{ sortedGroups.length }} group(s)
            </span>
            <div v-if="totalPages > 1" class="flex items-center space-x-2">
              <button
                @click="currentPage = Math.max(1, currentPage - 1)"
                :disabled="currentPage === 1"
                class="px-2 py-1 text-sm text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-white disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <ChevronLeftIcon class="h-5 w-5" />
              </button>
              <span class="text-sm text-gray-600 dark:text-gray-400">
                Page {{ currentPage }} of {{ totalPages }}
              </span>
              <button
                @click="currentPage = Math.min(totalPages, currentPage + 1)"
                :disabled="currentPage === totalPages"
                class="px-2 py-1 text-sm text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-white disabled:opacity-50 disabled:cursor-not-allowed"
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
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" />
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
              <DialogPanel class="relative transform overflow-visible rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div>
                  <div class="mt-3 text-center sm:mt-0 sm:text-left">
                    <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                      {{ isEditMode ? 'Edit Network Group' : 'Create Network Group' }}
                    </DialogTitle>
                    <div class="mt-4 space-y-4">
                      <div>
                        <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                          Group Name *
                        </label>
                        <input
                          v-model="newGroup.group_name"
                          type="text"
                          class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-900 text-gray-900 dark:text-white focus:ring-2 focus:ring-info-500"
                          placeholder="e.g., Cloud Networks"
                        />
                      </div>

                      <div>
                        <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                          Description
                        </label>
                        <textarea
                          v-model="newGroup.description"
                          rows="3"
                          class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-900 text-gray-900 dark:text-white focus:ring-2 focus:ring-info-500"
                          placeholder="Optional description"
                        ></textarea>
                      </div>

                      <div class="grid grid-cols-2 gap-4">
                        <div>
                          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                            Color
                          </label>
                          <input
                            v-model="newGroup.color"
                            type="color"
                            class="w-full h-10 rounded-lg cursor-pointer"
                          />
                        </div>

                        <div>
                          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                            Icon
                          </label>
                          <Menu as="div" class="relative inline-block w-full">
                            <MenuButton class="inline-flex w-full justify-between gap-x-1.5 rounded-md bg-white dark:bg-gray-800 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700">
                              <span class="flex items-center">
                                <component :is="getIconComponent(newGroup.icon)" class="mr-2 h-5 w-5 text-gray-500" />
                                {{ getIconLabel(newGroup.icon) }}
                              </span>
                              <ChevronDownIcon class="-mr-1 size-5 text-gray-500" aria-hidden="true" />
                            </MenuButton>
                            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
                              <MenuItems class="absolute right-0 z-[100] mt-2 w-full origin-top-right divide-y divide-gray-200 dark:divide-gray-700 rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 shadow-lg">
                                <div class="py-1">
                                  <MenuItem v-slot="{ active }">
                                    <button @click="newGroup.icon = 'CloudIcon'" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                                      <CloudIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                                      Cloud
                                    </button>
                                  </MenuItem>
                                  <MenuItem v-slot="{ active }">
                                    <button @click="newGroup.icon = 'ServerIcon'" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                                      <ServerIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                                      Server
                                    </button>
                                  </MenuItem>
                                  <MenuItem v-slot="{ active }">
                                    <button @click="newGroup.icon = 'GlobeAltIcon'" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                                      <GlobeAltIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                                      Globe
                                    </button>
                                  </MenuItem>
                                  <MenuItem v-slot="{ active }">
                                    <button @click="newGroup.icon = 'ShieldCheckIcon'" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                                      <ShieldCheckIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                                      Shield
                                    </button>
                                  </MenuItem>
                                  <MenuItem v-slot="{ active }">
                                    <button @click="newGroup.icon = 'BuildingOfficeIcon'" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                                      <BuildingOfficeIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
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
                    class="inline-flex w-full justify-center rounded-md bg-info-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-info-500 sm:ml-3 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    {{ isEditMode ? 'Update Group' : 'Create Group' }}
                  </button>
                  <button
                    @click="showCreateModal = false"
                    type="button"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:mt-0 sm:w-auto"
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
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" />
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
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-3xl sm:p-6">
                <div>
                  <div class="sm:flex sm:items-start">
                    <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-info-100 dark:bg-info-900/30 sm:mx-0 sm:h-10 sm:w-10">
                      <Square3Stack3DIcon class="h-6 w-6 text-info-600 dark:text-info-400" aria-hidden="true" />
                    </div>
                    <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left flex-1">
                      <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                        Manage Networks - {{ selectedGroup?.group_name }}
                      </DialogTitle>
                      <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">
                        Assign and remove networks from this group
                      </p>
                    </div>
                  </div>

                  <!-- Two Column Layout: Available Networks (Left) and Assigned Networks (Right) -->
                  <div class="mt-6 grid grid-cols-2 gap-6">
                    <!-- Available Networks (LEFT) -->
                    <div>
                      <h4 class="text-sm font-medium text-gray-900 dark:text-white mb-3">
                        Available Networks ({{ availableNetworks.length }})
                      </h4>
                      <div class="border border-gray-200 dark:border-gray-700 rounded-lg max-h-96 overflow-y-auto">
                        <div v-if="availableNetworks.length === 0" class="p-4 text-center text-sm text-gray-500 dark:text-gray-400">
                          All networks are assigned
                        </div>
                        <div
                          v-for="network in availableNetworks"
                          :key="network.id"
                          class="p-3 border-b border-gray-200 dark:border-gray-700 last:border-b-0 hover:bg-gray-50 dark:hover:bg-gray-700/50 flex items-center justify-between"
                        >
                          <div class="flex items-center space-x-3">
                            <GlobeAltIcon class="h-5 w-5 text-gray-600 dark:text-gray-400" />
                            <div>
                              <p class="text-sm font-medium text-gray-900 dark:text-white">{{ network.network_name }}</p>
                              <p class="text-xs text-gray-500 dark:text-gray-400">{{ network.network_cidr }}</p>
                            </div>
                          </div>
                          <button
                            @click="addNetworkToGroup(network)"
                            class="p-1 text-success-600 hover:text-success-700 dark:text-success-400 dark:hover:text-success-300"
                            title="Add to group"
                          >
                            <PlusCircleIcon class="h-5 w-5" />
                          </button>
                        </div>
                      </div>
                    </div>

                    <!-- Assigned Networks (RIGHT) -->
                    <div>
                      <h4 class="text-sm font-medium text-gray-900 dark:text-white mb-3">
                        Assigned Networks ({{ assignedNetworks.length }})
                      </h4>
                      <div class="border border-gray-200 dark:border-gray-700 rounded-lg max-h-96 overflow-y-auto">
                        <div v-if="assignedNetworks.length === 0" class="p-4 text-center text-sm text-gray-500 dark:text-gray-400">
                          No networks assigned
                        </div>
                        <div
                          v-for="network in assignedNetworks"
                          :key="network.id"
                          class="p-3 border-b border-gray-200 dark:border-gray-700 last:border-b-0 hover:bg-gray-50 dark:hover:bg-gray-700/50 flex items-center justify-between"
                        >
                          <div class="flex items-center space-x-3">
                            <GlobeAltIcon class="h-5 w-5 text-info-600 dark:text-info-400" />
                            <div>
                              <p class="text-sm font-medium text-gray-900 dark:text-white">{{ network.network_name }}</p>
                              <p class="text-xs text-gray-500 dark:text-gray-400">{{ network.network_cidr }}</p>
                            </div>
                          </div>
                          <button
                            @click="removeNetworkFromGroup(network)"
                            class="p-1 text-error-600 hover:text-error-700 dark:text-error-400 dark:hover:text-error-300"
                            title="Remove from group"
                          >
                            <MinusCircleIcon class="h-5 w-5" />
                          </button>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse">
                  <button
                    @click="showManageModal = false"
                    type="button"
                    class="inline-flex w-full justify-center rounded-md bg-info-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-info-500 sm:ml-3 sm:w-auto"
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
  UsersIcon
} from '@heroicons/vue/24/outline'
import { apiRequest, buildApiUrl } from '@/config/api'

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
const itemsPerPage = 10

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
    alert('Failed to save network group')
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
    alert('Failed to add network to group')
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
    alert('Failed to remove network from group')
  }
}

const deleteGroup = async (group) => {
  if (!confirm(`Delete network group "${group.group_name}"?`)) return
  try {
    const url = buildApiUrl(`/api/v1/network-groups/${group.id}`)
    await apiRequest(url, { method: 'DELETE' })
    await loadNetworkGroups()
  } catch (error) {
    console.error('Failed to delete network group:', error)
    alert('Failed to delete network group')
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

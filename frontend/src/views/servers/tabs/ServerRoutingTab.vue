<template>
  <div class="space-y-6">
    <!-- Active Routes Section -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
      <div class="p-6 border-b border-gray-200 dark:border-gray-700">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Active Routes</h3>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
              Routes currently configured on this agent
            </p>
          </div>
          <div class="flex items-center space-x-3">
            <button
              @click="loadRoutes"
              :disabled="loading"
              class="inline-flex items-center px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-info-500 disabled:opacity-50"
            >
              <ArrowPathIcon :class="['h-4 w-4 mr-2', loading ? 'animate-spin' : '']" />
              Refresh
            </button>
            <button
              @click="openAssignModal"
              class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-info-600 hover:bg-info-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-info-500"
            >
              <PlusIcon class="h-4 w-4 mr-2" />
              Assign Route
            </button>
          </div>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="p-12 text-center">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-info-600 mx-auto"></div>
        <p class="mt-4 text-gray-500 dark:text-gray-400">Loading routes...</p>
      </div>

      <!-- Empty State -->
      <div v-else-if="routes.length === 0" class="p-12 text-center">
        <MapIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No routes configured</h3>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
          Get started by assigning a route template to this agent.
        </p>
        <div class="mt-6">
          <button
            @click="openAssignModal"
            class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-info-600 hover:bg-info-700"
          >
            <PlusIcon class="h-4 w-4 mr-2" />
            Assign First Route
          </button>
        </div>
      </div>

      <!-- Routes Table -->
      <div v-else class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
          <thead class="bg-gray-50 dark:bg-gray-900/50">
            <tr>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Destination
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Gateway
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Interface
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Metric
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Template
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Status
              </th>
              <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Actions
              </th>
            </tr>
          </thead>
          <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
            <tr
              v-for="route in routes"
              :key="route.id"
              class="hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors"
            >
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center">
                  <code class="text-sm font-mono text-gray-900 dark:text-white">
                    {{ route.destination_cidr }}
                  </code>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <code class="text-sm font-mono text-gray-700 dark:text-gray-300">
                  {{ route.gateway || 'N/A' }}
                </code>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span class="inline-flex items-center px-2.5 py-0.5 rounded-md text-xs font-medium bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-300">
                  {{ route.interface_name || 'N/A' }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-700 dark:text-gray-300">
                {{ route.metric || '-' }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span v-if="route.template_name" class="text-sm text-gray-700 dark:text-gray-300">
                  {{ route.template_name }}
                </span>
                <span v-else class="text-sm text-gray-400 italic">
                  Manual
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span
                  :class="[
                    'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                    route.enabled
                      ? 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-300'
                      : 'bg-gray-100 text-gray-800 dark:bg-gray-900/30 dark:text-gray-300'
                  ]"
                >
                  <span :class="['w-1.5 h-1.5 rounded-full mr-1.5', route.is_active ? 'bg-success-500' : 'bg-gray-400']"></span>
                  {{ route.is_active ? 'Active' : 'Inactive' }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                <button
                  @click="deleteRoute(route.id)"
                  class="text-error-600 hover:text-error-900 dark:text-error-400 dark:hover:text-error-300"
                >
                  <TrashIcon class="h-5 w-5" />
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Route Assignment Modal -->
    <TransitionRoot :show="isAssignModalOpen" as="template">
      <Dialog @close="closeAssignModal" class="relative z-50">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 dark:bg-gray-900 dark:bg-opacity-80 transition-opacity" />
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
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl sm:p-6">
                <div class="absolute right-0 top-0 pr-4 pt-4">
                  <button
                    @click="closeAssignModal"
                    class="rounded-md bg-white dark:bg-gray-800 text-gray-400 hover:text-gray-500 focus:outline-none"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>

                <div class="sm:flex sm:items-start">
                  <div class="mt-3 text-center sm:mt-0 sm:text-left w-full">
                    <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                      Assign Route Template
                    </DialogTitle>
                    <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
                      Select a route template to assign to {{ serverId }}
                    </p>

                    <form @submit.prevent="handleAssignRoute" class="mt-6 space-y-6">
                      <!-- Route Template Selection -->
                      <div>
                        <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                          Route Template <span class="text-error-500">*</span>
                        </label>
                        <Listbox v-model="assignForm.route_template_id">
                          <div class="relative">
                            <ListboxButton class="inline-flex w-full justify-between gap-x-1.5 rounded-lg bg-white dark:bg-gray-700 px-3 py-2 text-sm font-medium text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600">
                              <span :class="assignForm.route_template_id ? '' : 'text-gray-500 dark:text-gray-400'">
                                {{ getTemplateLabel }}
                              </span>
                              <ChevronDownIcon class="-mr-1 size-5 text-gray-500 dark:text-gray-400" />
                            </ListboxButton>
                            <transition
                              enter-active-class="transition ease-out duration-100"
                              enter-from-class="transform opacity-0 scale-95"
                              enter-to-class="transform opacity-100 scale-100"
                              leave-active-class="transition ease-in duration-75"
                              leave-from-class="transform opacity-100 scale-100"
                              leave-to-class="transform opacity-0 scale-95"
                            >
                              <ListboxOptions class="absolute z-10 mt-2 w-full rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 shadow-lg max-h-60 overflow-auto">
                                <ListboxOption
                                  v-for="template in routeTemplates"
                                  :key="template.id"
                                  :value="template.id"
                                  v-slot="{ active, selected }"
                                  as="template"
                                >
                                  <li
                                    :class="[
                                      active ? 'bg-gray-100 dark:bg-gray-700' : '',
                                      selected ? 'font-semibold' : '',
                                      'px-4 py-3 text-sm cursor-pointer'
                                    ]"
                                  >
                                    <div class="flex flex-col">
                                      <span class="text-gray-900 dark:text-white">{{ template.template_name }}</span>
                                      <span class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">
                                        {{ template.destination_cidr }} via {{ template.gateway || template.interface_name }}
                                      </span>
                                    </div>
                                  </li>
                                </ListboxOption>
                              </ListboxOptions>
                            </transition>
                          </div>
                        </Listbox>
                      </div>

                      <!-- Override Options -->
                      <div class="border-t border-gray-200 dark:border-gray-700 pt-4">
                        <h4 class="text-sm font-medium text-gray-900 dark:text-white mb-3">Override Options (Optional)</h4>

                        <div class="grid grid-cols-2 gap-4">
                          <!-- Override Gateway -->
                          <div>
                            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                              Gateway Override
                            </label>
                            <input
                              v-model="assignForm.override_gateway"
                              type="text"
                              placeholder="e.g., 10.8.0.1"
                              class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-info-500"
                            />
                          </div>

                          <!-- Override Metric -->
                          <div>
                            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                              Metric Override
                            </label>
                            <input
                              v-model.number="assignForm.override_metric"
                              type="number"
                              min="0"
                              max="65535"
                              placeholder="e.g., 100"
                              class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-info-500"
                            />
                          </div>

                          <!-- Override Interface -->
                          <div class="col-span-2">
                            <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                              Interface Override
                            </label>
                            <input
                              v-model="assignForm.override_interface"
                              type="text"
                              placeholder="e.g., wg0"
                              class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-info-500"
                            />
                          </div>
                        </div>
                      </div>

                      <!-- Form Actions -->
                      <div class="flex justify-end space-x-3 pt-4 border-t border-gray-200 dark:border-gray-700">
                        <button
                          type="button"
                          @click="closeAssignModal"
                          class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-600"
                        >
                          Cancel
                        </button>
                        <button
                          type="submit"
                          :disabled="isSaving || !assignForm.route_template_id"
                          class="px-4 py-2 text-sm font-medium text-white bg-info-600 rounded-lg hover:bg-info-700 disabled:opacity-50"
                        >
                          <span v-if="isSaving">Assigning...</span>
                          <span v-else>Assign Route</span>
                        </button>
                      </div>
                    </form>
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

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild,
  Listbox,
  ListboxButton,
  ListboxOptions,
  ListboxOption
} from '@headlessui/vue'
import {
  MapIcon,
  PlusIcon,
  ArrowPathIcon,
  TrashIcon,
  XMarkIcon,
  ChevronDownIcon
} from '@heroicons/vue/24/outline'
import {
  listRouteTemplates,
  getAgentRoutes,
  createRouteAssignment,
  deleteRouteAssignment,
  type RouteTemplate,
  type RouteAssignment
} from '@/services/routingApi'

const props = defineProps<{
  serverId: string
}>()

const routes = ref<RouteAssignment[]>([])
const routeTemplates = ref<RouteTemplate[]>([])
const loading = ref(false)
const isSaving = ref(false)
const isAssignModalOpen = ref(false)

const assignForm = ref({
  route_template_id: '',
  override_gateway: '',
  override_metric: null as number | null,
  override_interface: ''
})

const getTemplateLabel = computed(() => {
  const template = routeTemplates.value.find(t => t.id === assignForm.value.route_template_id)
  return template ? template.template_name : 'Select a template...'
})

async function loadRoutes() {
  loading.value = true
  try {
    routes.value = await getAgentRoutes(props.serverId)
  } catch (error) {
    console.error('Failed to load routes:', error)
    routes.value = []
  } finally {
    loading.value = false
  }
}

async function loadRouteTemplates() {
  try {
    routeTemplates.value = await listRouteTemplates()
  } catch (error) {
    console.error('Failed to load route templates:', error)
    routeTemplates.value = []
  }
}

function openAssignModal() {
  assignForm.value = {
    route_template_id: '',
    override_gateway: '',
    override_metric: null,
    override_interface: ''
  }
  isAssignModalOpen.value = true
}

function closeAssignModal() {
  isAssignModalOpen.value = false
}

async function handleAssignRoute() {
  if (!assignForm.value.route_template_id) return

  isSaving.value = true
  try {
    await createRouteAssignment({
      route_template_id: assignForm.value.route_template_id,
      target_type: 'agent',
      target_id: props.serverId,
      override_gateway: assignForm.value.override_gateway || undefined,
      override_metric: assignForm.value.override_metric || undefined,
      override_interface: assignForm.value.override_interface || undefined,
      enabled: true
    })

    closeAssignModal()
    await loadRoutes()
  } catch (error) {
    console.error('Failed to assign route:', error)
    alert('Failed to assign route. Please check console for details.')
  } finally {
    isSaving.value = false
  }
}

async function deleteRoute(routeId: string) {
  if (!confirm('Are you sure you want to remove this route assignment?')) return

  try {
    await deleteRouteAssignment(routeId)
    await loadRoutes()
  } catch (error) {
    console.error('Failed to delete route:', error)
    alert('Failed to delete route. Please check console for details.')
  }
}

onMounted(async () => {
  await Promise.all([
    loadRoutes(),
    loadRouteTemplates()
  ])
})
</script>

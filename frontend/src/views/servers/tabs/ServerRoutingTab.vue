<template>
  <div class="space-y-6">
    <!-- Active Routes Section -->
    <div class="card">
      <div class="p-6 border-b border-border">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-lg font-semibold text-text">Active Routes</h3>
            <p class="mt-1 text-sm text-text-tertiary">
              Routes currently configured on this agent
            </p>
          </div>
          <div class="flex items-center space-x-3">
            <button
              @click="loadRoutes"
              :disabled="loading"
              class="inline-flex items-center px-3 py-2 border border-border rounded-lg text-sm font-medium text-text-secondary bg-surface hover:bg-surface-secondary focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
            >
              <ArrowPathIcon :class="['h-4 w-4 mr-2', loading ? 'animate-spin' : '']" />
              Refresh
            </button>
            <button
              @click="openAssignModal"
              class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
            >
              <PlusIcon class="h-4 w-4 mr-2" />
              Assign Route
            </button>
          </div>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="p-12 text-center">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
        <p class="mt-4 text-text-tertiary">Loading routes...</p>
      </div>

      <!-- Empty State -->
      <div v-else-if="sortedRoutes.length === 0" class="p-12 text-center">
        <MapIcon class="mx-auto h-12 w-12 text-text-tertiary" />
        <h3 class="mt-2 text-sm font-semibold text-text">No routes configured</h3>
        <p class="mt-1 text-sm text-text-tertiary">
          Get started by assigning a route template to this agent.
        </p>
        <div class="mt-6">
          <button
            @click="openAssignModal"
            class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg text-sm font-medium text-white bg-primary-600 hover:bg-primary-700"
          >
            <PlusIcon class="h-4 w-4 mr-2" />
            Assign First Route
          </button>
        </div>
      </div>

      <!-- Routes Table -->
      <div v-else class="overflow-x-auto">
        <table class="min-w-full divide-y divide-border">
          <thead class="bg-surface-secondary">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('destination_cidr')" class="group inline-flex">
                  Destination
                  <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'destination_cidr' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'destination_cidr' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('gateway')" class="group inline-flex">
                  Gateway
                  <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'gateway' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'gateway' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('interface_name')" class="group inline-flex">
                  Interface
                  <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'interface_name' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'interface_name' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('metric')" class="group inline-flex">
                  Metric
                  <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'metric' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'metric' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('template_name')" class="group inline-flex">
                  Template
                  <span class="ml-2 flex-none rounded text-text-secondary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'template_name' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'template_name' && sortOrder === 'asc'" class="h-5 w-5" />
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
            <tr
              v-for="route in sortedRoutes"
              :key="route.id"
              class="hover:bg-surface-hover"
            >
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center">
                  <code class="text-sm font-mono text-text">
                    {{ route.destination_cidr }}
                  </code>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <code class="text-sm font-mono text-text-secondary">
                  {{ route.gateway || 'N/A' }}
                </code>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span class="inline-flex items-center px-2.5 py-0.5 rounded-md text-xs font-medium bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-300">
                  {{ route.interface_name || 'N/A' }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">
                {{ route.metric || '-' }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span v-if="route.template_name" class="text-sm text-text-secondary">
                  {{ route.template_name }}
                </span>
                <span v-else class="text-sm text-text-tertiary italic">
                  Manual
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span
                  :class="[
                    'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                    route.enabled
                      ? 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-300'
                      : 'bg-surface-tertiary text-text-tertiary'
                  ]"
                >
                  <span :class="['w-1.5 h-1.5 rounded-full mr-1.5', route.is_active ? 'bg-success-500' : 'bg-text-tertiary']"></span>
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
        <div class="px-6 py-4 border-t border-border">
          <div class="flex items-center justify-between">
            <span class="text-sm text-text-secondary">
              {{ sortedRoutes.length }} item(s)
            </span>
          </div>
        </div>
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
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl sm:p-6">
                <div class="absolute right-0 top-0 pr-4 pt-4">
                  <button
                    @click="closeAssignModal"
                    class="rounded-md bg-surface text-text-tertiary hover:text-text-secondary focus:outline-none"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>

                <div class="sm:flex sm:items-start">
                  <div class="mt-3 text-center sm:mt-0 sm:text-left w-full">
                    <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                      Assign Route Template
                    </DialogTitle>
                    <p class="mt-2 text-sm text-text-tertiary">
                      Select a route template to assign to {{ serverId }}
                    </p>

                    <form @submit.prevent="handleAssignRoute" class="mt-6 space-y-6">
                      <!-- Route Template Selection -->
                      <div>
                        <label class="block text-sm font-medium text-text-secondary mb-1">
                          Route Template <span class="text-error-500">*</span>
                        </label>
                        <Listbox v-model="assignForm.route_template_id">
                          <div class="relative">
                            <ListboxButton class="inline-flex w-full justify-between gap-x-1.5 rounded-lg bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-secondary">
                              <span :class="assignForm.route_template_id ? '' : 'text-text-tertiary'">
                                {{ getTemplateLabel }}
                              </span>
                              <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" />
                            </ListboxButton>
                            <transition
                              enter-active-class="transition ease-out duration-100"
                              enter-from-class="transform opacity-0 scale-95"
                              enter-to-class="transform opacity-100 scale-100"
                              leave-active-class="transition ease-in duration-75"
                              leave-from-class="transform opacity-100 scale-100"
                              leave-to-class="transform opacity-0 scale-95"
                            >
                              <ListboxOptions class="absolute z-10 mt-2 w-full rounded-md bg-surface border border-border shadow-lg max-h-60 overflow-auto">
                                <ListboxOption
                                  v-for="template in sortedRouteTemplates"
                                  :key="template.id"
                                  :value="template.id"
                                  v-slot="{ active, selected }"
                                  as="template"
                                >
                                  <li
                                    :class="[
                                      active ? 'bg-surface-secondary' : '',
                                      selected ? 'font-semibold' : '',
                                      'px-4 py-3 text-sm cursor-pointer'
                                    ]"
                                  >
                                    <div class="flex flex-col">
                                      <span class="text-text">{{ template.template_name }}</span>
                                      <span class="text-xs text-text-tertiary mt-0.5">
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
                      <div class="border-t border-border pt-4">
                        <h4 class="text-sm font-medium text-text mb-3">Override Options (Optional)</h4>

                        <div class="grid grid-cols-2 gap-4">
                          <!-- Override Gateway -->
                          <div>
                            <label class="block text-sm font-medium text-text-secondary mb-1">
                              Gateway Override
                            </label>
                            <input
                              v-model="assignForm.override_gateway"
                              type="text"
                              placeholder="e.g., 10.8.0.1"
                              class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-primary-500"
                            />
                          </div>

                          <!-- Override Metric -->
                          <div>
                            <label class="block text-sm font-medium text-text-secondary mb-1">
                              Metric Override
                            </label>
                            <NumberInput
                              v-model="assignForm.override_metric"
                              :min="0"
                              :max="65535"
                              placeholder="e.g., 100"
                              inputClass="w-full"
                            />
                          </div>

                          <!-- Override Interface -->
                          <div class="col-span-2">
                            <label class="block text-sm font-medium text-text-secondary mb-1">
                              Interface Override
                            </label>
                            <input
                              v-model="assignForm.override_interface"
                              type="text"
                              placeholder="e.g., wg0"
                              class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-primary-500"
                            />
                          </div>
                        </div>
                      </div>

                      <!-- Form Actions -->
                      <div class="flex justify-end space-x-3 pt-4 border-t border-border">
                        <button
                          type="button"
                          @click="closeAssignModal"
                          class="px-4 py-2 text-sm font-medium text-text-secondary bg-surface border border-border rounded-lg hover:bg-surface-secondary"
                        >
                          Cancel
                        </button>
                        <button
                          type="submit"
                          :disabled="isSaving || !assignForm.route_template_id"
                          class="px-4 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg hover:bg-primary-700 disabled:opacity-50"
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
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon
} from '@heroicons/vue/24/outline'
import {
  listRouteTemplates,
  getAgentRoutes,
  createRouteAssignment,
  deleteRouteAssignment,
  type RouteTemplate,
  type RouteAssignment
} from '@/services/routingApi'
import NumberInput from '@/components/ui/NumberInput.vue'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'

const { showConfirm } = useDialog()
const { showToast } = useToast()

const props = defineProps<{
  serverId: string
}>()

const routes = ref<RouteAssignment[]>([])
const routeTemplates = ref<RouteTemplate[]>([])
const loading = ref(false)
const isSaving = ref(false)
const isAssignModalOpen = ref(false)

// Sorting
const sortColumn = ref<string>('destination_cidr')
const sortOrder = ref<'asc' | 'desc'>('asc')

const assignForm = ref({
  route_template_id: '',
  override_gateway: '',
  override_metric: null as number | null,
  override_interface: ''
})

// Alphabetically sorted copy for the route-template picker dropdown
const sortedRouteTemplates = computed(() =>
  [...routeTemplates.value].sort((a, b) =>
    String(a.template_name ?? '').localeCompare(String(b.template_name ?? ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

const getTemplateLabel = computed(() => {
  const template = routeTemplates.value.find(t => t.id === assignForm.value.route_template_id)
  return template ? template.template_name : 'Select a template...'
})

// Sorted routes computed
const sortedRoutes = computed(() => {
  const sorted = [...routes.value].sort((a, b) => {
    const aVal = a[sortColumn.value as keyof RouteAssignment]
    const bVal = b[sortColumn.value as keyof RouteAssignment]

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

function sortBy(column: string) {
  if (sortColumn.value === column) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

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
    showToast('Failed to assign route', 'error')
  } finally {
    isSaving.value = false
  }
}

async function deleteRoute(routeId: string) {
  const confirmed = await showConfirm({
    title: 'Remove Route Assignment',
    message: 'Are you sure you want to remove this route assignment?',
    confirmText: 'Remove',
    cancelText: 'Cancel',
    danger: true
  })
  if (!confirmed) return

  try {
    await deleteRouteAssignment(routeId)
    await loadRoutes()
  } catch (error) {
    console.error('Failed to delete route:', error)
    showToast('Failed to delete route', 'error')
  }
}

onMounted(async () => {
  await Promise.all([
    loadRoutes(),
    loadRouteTemplates()
  ])
})
</script>

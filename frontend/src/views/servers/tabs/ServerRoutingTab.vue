<template>
  <div>
    <!-- Active Routes Section -->
    <div class="pnl" style="margin:0">
      <div class="pnl-h">
        <div class="pt">
          <b>Active Routes</b>
          <span>Routes currently configured on this agent</span>
        </div>
        <div class="ph-act">
          <button
            @click="loadRoutes"
            :disabled="loading"
            class="btn btn-ghost btn-sm"
          >
            <ArrowPathIcon :class="['h-4 w-4', loading ? 'animate-spin' : '']" />
            Refresh
          </button>
          <button
            @click="openAssignModal"
            class="btn btn-primary btn-sm"
          >
            <PlusIcon class="h-4 w-4" />
            Assign Route
          </button>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="pnl-b">
        <div class="empty2">
          <div class="ei">
            <ArrowPathIcon class="animate-spin" style="width:26px;height:26px" />
          </div>
          <h3>Loading routes...</h3>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else-if="sortedRoutes.length === 0" class="pnl-b">
        <div class="empty2">
          <div class="ei">
            <MapIcon style="width:26px;height:26px" />
          </div>
          <h3>No routes configured</h3>
          <p>Get started by assigning a route template to this agent.</p>
          <button @click="openAssignModal" class="btn btn-primary btn-sm">
            <PlusIcon class="h-4 w-4" />
            Assign First Route
          </button>
        </div>
      </div>

      <!-- Routes Table -->
      <template v-else>
        <table class="tbl">
          <thead>
            <tr>
              <th>
                <button @click="sortBy('destination_cidr')" class="group inline-flex items-center" style="background:none;border:0;color:inherit;font:inherit;letter-spacing:inherit;text-transform:inherit;cursor:pointer;padding:0">
                  Destination
                  <span class="ml-1 flex-none">
                    <ChevronDownIcon v-if="sortColumn === 'destination_cidr' && sortOrder === 'desc'" class="h-4 w-4" />
                    <ChevronUpIcon v-else-if="sortColumn === 'destination_cidr' && sortOrder === 'asc'" class="h-4 w-4" />
                    <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th>
                <button @click="sortBy('gateway')" class="group inline-flex items-center" style="background:none;border:0;color:inherit;font:inherit;letter-spacing:inherit;text-transform:inherit;cursor:pointer;padding:0">
                  Gateway
                  <span class="ml-1 flex-none">
                    <ChevronDownIcon v-if="sortColumn === 'gateway' && sortOrder === 'desc'" class="h-4 w-4" />
                    <ChevronUpIcon v-else-if="sortColumn === 'gateway' && sortOrder === 'asc'" class="h-4 w-4" />
                    <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th>
                <button @click="sortBy('interface_name')" class="group inline-flex items-center" style="background:none;border:0;color:inherit;font:inherit;letter-spacing:inherit;text-transform:inherit;cursor:pointer;padding:0">
                  Interface
                  <span class="ml-1 flex-none">
                    <ChevronDownIcon v-if="sortColumn === 'interface_name' && sortOrder === 'desc'" class="h-4 w-4" />
                    <ChevronUpIcon v-else-if="sortColumn === 'interface_name' && sortOrder === 'asc'" class="h-4 w-4" />
                    <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th>
                <button @click="sortBy('metric')" class="group inline-flex items-center" style="background:none;border:0;color:inherit;font:inherit;letter-spacing:inherit;text-transform:inherit;cursor:pointer;padding:0">
                  Metric
                  <span class="ml-1 flex-none">
                    <ChevronDownIcon v-if="sortColumn === 'metric' && sortOrder === 'desc'" class="h-4 w-4" />
                    <ChevronUpIcon v-else-if="sortColumn === 'metric' && sortOrder === 'asc'" class="h-4 w-4" />
                    <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th>
                <button @click="sortBy('template_name')" class="group inline-flex items-center" style="background:none;border:0;color:inherit;font:inherit;letter-spacing:inherit;text-transform:inherit;cursor:pointer;padding:0">
                  Template
                  <span class="ml-1 flex-none">
                    <ChevronDownIcon v-if="sortColumn === 'template_name' && sortOrder === 'desc'" class="h-4 w-4" />
                    <ChevronUpIcon v-else-if="sortColumn === 'template_name' && sortOrder === 'asc'" class="h-4 w-4" />
                    <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th>Status</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="route in sortedRoutes"
              :key="route.id"
            >
              <td class="ip">{{ route.destination_cidr }}</td>
              <td class="ip">{{ route.gateway || 'N/A' }}</td>
              <td class="ip" style="color:var(--teal)">{{ route.interface_name || 'N/A' }}</td>
              <td>{{ route.metric || '-' }}</td>
              <td>
                <span v-if="route.template_name">{{ route.template_name }}</span>
                <span v-else style="color:var(--fg-4);font-style:italic">Manual</span>
              </td>
              <td>
                <span :class="['pill', route.is_active ? 'on' : 'off']">
                  <span class="pdot"></span>
                  {{ route.is_active ? 'Active' : 'Inactive' }}
                </span>
              </td>
              <td>
                <div class="rowact">
                  <button @click="deleteRoute(route.id)" title="Remove route">
                    <TrashIcon style="width:15px;height:15px;color:var(--danger-fg)" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
        <div class="tbl-tools">
          <span style="font-family:var(--mono);font-size:12px;color:var(--fg-4)">
            {{ sortedRoutes.length }} item(s)
          </span>
        </div>
      </template>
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
          <div class="fixed inset-0 transition-opacity" style="background:rgba(2,12,11,.66);backdrop-filter:blur(2px)" />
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
              <DialogPanel
                class="cfg-scope relative transform overflow-hidden text-left transition-all sm:my-8 sm:w-full sm:max-w-2xl"
                style="background:var(--card);border:1px solid var(--line);border-radius:16px;box-shadow:0 24px 64px rgba(0,0,0,.45)"
              >
                <div class="pnl-h">
                  <div class="pt">
                    <b>Assign Route Template</b>
                    <span>Select a route template to assign to {{ serverId }}</span>
                  </div>
                  <div class="ph-act">
                    <button
                      @click="closeAssignModal"
                      class="rounded-md focus:outline-none"
                      style="color:var(--fg-4)"
                    >
                      <XMarkIcon class="h-6 w-6" />
                    </button>
                  </div>
                </div>

                <form @submit.prevent="handleAssignRoute" class="pnl-b">
                  <!-- Route Template Selection -->
                  <div class="fld">
                    <label class="fl">
                      Route Template <span style="color:var(--danger-fg)">*</span>
                    </label>
                    <AppListbox
                      v-model="assignForm.route_template_id"
                      :options="templateOptions"
                      placeholder="Select a template..."
                    />
                  </div>

                  <!-- Override Options -->
                  <div style="border-top:1px solid var(--line);padding-top:16px;margin-top:4px">
                    <h4 class="fl" style="margin-bottom:12px">Override Options (Optional)</h4>

                    <div class="row2">
                      <!-- Override Gateway -->
                      <div class="fld">
                        <label class="fl">Gateway Override</label>
                        <input
                          v-model="assignForm.override_gateway"
                          type="text"
                          placeholder="e.g., 10.8.0.1"
                          class="inp mono"
                        />
                      </div>

                      <!-- Override Metric -->
                      <div class="fld">
                        <label class="fl">Metric Override</label>
                        <NumberInput
                          v-model="assignForm.override_metric"
                          :min="0"
                          :max="65535"
                          placeholder="e.g., 100"
                          inputClass="w-full"
                        />
                      </div>

                      <!-- Override Interface -->
                      <div class="fld" style="grid-column:1 / -1">
                        <label class="fl">Interface Override</label>
                        <input
                          v-model="assignForm.override_interface"
                          type="text"
                          placeholder="e.g., wg0"
                          class="inp mono"
                        />
                      </div>
                    </div>
                  </div>

                  <!-- Form Actions -->
                  <div class="btnrow" style="border-top:1px solid var(--line);padding-top:16px">
                    <button
                      type="button"
                      @click="closeAssignModal"
                      class="btn btn-ghost btn-sm"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      :disabled="isSaving || !assignForm.route_template_id"
                      class="btn btn-primary btn-sm"
                      :style="(isSaving || !assignForm.route_template_id) ? 'opacity:.5;cursor:not-allowed' : ''"
                    >
                      <span v-if="isSaving">Assigning...</span>
                      <span v-else>Assign Route</span>
                    </button>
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
import { ref, computed, onMounted } from 'vue'
import {
  Dialog,
  DialogPanel,
  TransitionRoot,
  TransitionChild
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
import AppListbox from '@/components/ui/AppListbox.vue'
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

// Options for the AppListbox route-template picker. Label keeps the
// destination/gateway context that the previous two-line dropdown showed.
const templateOptions = computed(() =>
  sortedRouteTemplates.value.map(template => ({
    value: template.id,
    label: `${template.template_name} — ${template.destination_cidr} via ${template.gateway || template.interface_name}`
  }))
)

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

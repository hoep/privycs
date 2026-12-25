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
            @click="loadRoutes()"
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
        <div class="overflow-x-auto"><table class="tbl">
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
                <span v-else style="color:var(--fg-4);font-style:italic">Site's own</span>
              </td>
              <td>
                <span :class="['pill', STATES[route.state].pill]">
                  <span class="pdot"></span>
                  {{ STATES[route.state].label }}
                </span>
                <div v-if="route.detail" style="font-size:11.5px;color:var(--fg-3);margin-top:4px;max-width:340px">{{ route.detail }}</div>
              </td>
              <td>
                <div v-if="route.target_type === 'agent'" class="rowact">
                  <button title="Remove assignment" @click="deleteRoute(route)">
                    <TrashIcon style="width:15px;height:15px;color:var(--danger-fg)" />
                  </button>
                </div>
                <span v-else-if="route.assignment_id" style="font-size:11.5px;color:var(--fg-4)">through a group</span>
              </td>
            </tr>
          </tbody>
        </table></div>
        <div class="tbl-tools">
          <span style="font-family:var(--mono);font-size:12px;color:var(--fg-4)">
            {{ sortedRoutes.length }} item(s)
          </span>
        </div>
      </template>
    </div>

    <!-- Route Assignment Modal -->
    <TransitionRoot as="template" :show="isAssignModalOpen">
      <Dialog as="div" class="relative z-50" @close="closeAssignModal">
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
                    <MapIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> ROUTING · ASSIGN <span class="br">]</span></span>
                    <DialogTitle as="h3">Assign Route Template</DialogTitle>
                    <p class="sub">Select a route template to assign to {{ serverId }}</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="closeAssignModal">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <form @submit.prevent="handleAssignRoute">
                  <div class="dlg-body">
                    <!-- Route Template Selection -->
                    <div>
                      <label class="flabel">Route Template <span class="req">*</span></label>
                      <AppListbox
                        v-model="assignForm.route_template_id"
                        :options="templateOptions"
                        placeholder="Select a template..."
                      />
                    </div>

                    <!-- Override Options -->
                    <div class="dlg-sec" style="border-top:1px solid var(--line);padding-top:20px;margin-top:20px">
                      <div class="sec-t">Override Options</div>
                      <div class="sec-d">Optional per-agent overrides for this route assignment.</div>

                      <div class="f2">
                        <!-- Override Gateway -->
                        <div>
                          <label class="flabel">Gateway Override</label>
                          <input
                            v-model="assignForm.override_gateway"
                            type="text"
                            placeholder="e.g., 10.8.0.1"
                            class="inp mono"
                          />
                        </div>

                        <!-- Override Metric -->
                        <div>
                          <label class="flabel">Metric Override</label>
                          <NumberInput
                            v-model="assignForm.override_metric"
                            :min="0"
                            :max="65535"
                            placeholder="e.g., 100"
                            inputClass="w-full"
                          />
                        </div>

                        <!-- Override Interface -->
                        <div style="grid-column:1 / -1">
                          <label class="flabel">Interface Override</label>
                          <input
                            v-model="assignForm.override_interface"
                            type="text"
                            placeholder="e.g., wg0"
                            class="inp mono"
                          />
                        </div>
                      </div>
                    </div>
                  </div>

                  <!-- Form Actions -->
                  <div class="dlg-foot dlg-foot--end">
                    <div class="foot-btns">
                      <button type="button" class="btn btn-ghost" @click="closeAssignModal">
                        Cancel
                      </button>
                      <button
                        type="submit"
                        :disabled="isSaving || !assignForm.route_template_id"
                        :class="['btn', 'btn-primary', (isSaving || !assignForm.route_template_id) ? 'btn-disabled' : '']"
                      >
                        <span v-if="isSaving">Assigning...</span>
                        <span v-else>Assign Route</span>
                      </button>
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
import { ref, computed, onMounted, onUnmounted } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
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
  type AssignedRouteStatus
} from '@/services/routingApi'
import NumberInput from '@/components/ui/NumberInput.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'
import { apiErrorText } from '@/utils/apiErrorText'

const { showConfirm } = useDialog()
const { showToast } = useToast()

const props = defineProps<{
  serverId: string
}>()

interface RouteRow extends Partial<AssignedRouteStatus> {
  id: string
  destination_cidr: string
  state: AssignedRouteStatus['state']
}

const STATES: Record<string, { label: string; pill: string }> = {
  active: { label: tr('Active'), pill: 'on' },
  present: { label: tr('Active'), pill: 'on' },
  kept: { label: tr('Not used'), pill: 'warn' },
  failed: { label: tr('Failed'), pill: 'err' },
  pending: { label: tr('Pending'), pill: 'off' }
}

const routes = ref<RouteRow[]>([])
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

function destinationsOf(template: RouteTemplate): string {
  const n = template.network_ids?.length || 0
  return n > 0 ? tr('{0} network(s)', [n]) : (template.destination_cidr || tr('its network'))
}

// Options for the AppListbox route-template picker. Label keeps the
// destination/gateway context that the previous two-line dropdown showed.
const templateOptions = computed(() =>
  sortedRouteTemplates.value.map(template => ({
    value: template.id,
    label: tr('{0} — {1} via {2}', [template.template_name, destinationsOf(template), template.gateway || template.interface_name])
  }))
)

// Sorted routes computed
const sortedRoutes = computed(() => {
  const sorted = [...routes.value].sort((a, b) => {
    const aVal = a[sortColumn.value as keyof RouteRow]
    const bVal = b[sortColumn.value as keyof RouteRow]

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

// The assigned routes, and the site's own. An assigned route in place is also
// among the ones the site reports, and is shown once.
function mergeRoutes(own: any[], assigned: AssignedRouteStatus[]): RouteRow[] {
  const key = (r: any) => `${r.destination_cidr}@${r.routing_table_id || 254}`
  const inPlace = new Set(assigned.filter(r => r.state === 'active' || r.state === 'present').map(key))
  return [
    ...assigned.map(r => ({ ...r, id: `${r.assignment_id} ${r.destination_cidr}` })),
    ...own.filter(r => !inPlace.has(key(r))).map((r, i) => ({
      id: `own-${i}`,
      destination_cidr: r.destination_cidr,
      gateway: r.gateway,
      interface_name: r.interface_name,
      metric: r.metric,
      state: 'active' as const
    }))
  ]
}

async function loadRoutes(quiet = false) {
  if (!quiet) loading.value = true
  try {
    const { routes: own, assigned } = await getAgentRoutes(props.serverId)
    routes.value = mergeRoutes(own, assigned)
  } catch (error) {
    console.error('Failed to load routes:', error)
    if (!quiet) {
      routes.value = []
      showToast(tr('Failed to load routes: {0}', [apiErrorText(error)]), 'error')
    }
  } finally {
    loading.value = false
  }
}

// The site answers after the change was saved, so look again shortly after.
let recheckTimer: ReturnType<typeof setTimeout> | undefined
async function reloadAfterChange() {
  await loadRoutes()
  clearTimeout(recheckTimer)
  recheckTimer = setTimeout(() => loadRoutes(true), 2500)
}
onUnmounted(() => clearTimeout(recheckTimer))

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
      agent_id: props.serverId,
      override_gateway: assignForm.value.override_gateway || undefined,
      override_metric: assignForm.value.override_metric ?? undefined,
      override_interface: assignForm.value.override_interface || undefined,
      enabled: true
    })

    closeAssignModal()
    await reloadAfterChange()
  } catch (error) {
    console.error('Failed to assign route:', error)
    showToast(tr('Failed to assign route: {0}', [apiErrorText(error)]), 'error')
  } finally {
    isSaving.value = false
  }
}

async function deleteRoute(route: RouteRow) {
  const confirmed = await showConfirm({
    title: tr('Remove Route Assignment'),
    message: tr('Remove the template "{0}" from this site? All routes of the template are removed.', [route.template_name]),
    confirmText: tr('Remove'),
    cancelText: tr('Cancel'),
    danger: true
  })
  if (!confirmed) return

  try {
    await deleteRouteAssignment(route.assignment_id!)
    await reloadAfterChange()
  } catch (error) {
    console.error('Failed to delete route:', error)
    showToast(tr('Failed to remove the assignment: {0}', [apiErrorText(error)]), 'error')
  }
}

onMounted(async () => {
  await Promise.all([
    loadRoutes(),
    loadRouteTemplates()
  ])
})
</script>

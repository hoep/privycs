<template>
  <div class="space-y-6">
    <!-- Header -->
    <div>
      <span class="ekg">Digital Twin</span>
      <h2 class="text-base font-semibold text-text">Gap Analyzer</h2>
      <p class="mt-1 text-[13px] text-text-secondary">
        Compares two interfaces for clone fidelity across WireGuard, OpenVPN and
        IPSec. The compared fields are exactly the ones the twin reconciler
        syncs: network definitions, bypass/excluded sets (per network type), the
        routing rule and the per-entity settings columns. Values that are
        re-homed onto the clone by design (pool-assigned IPs, keys, certificates,
        exit bindings, handshakes, health) are shown as informational rows, never
        as gaps — a sync would not change them.
      </p>
    </div>

    <!-- Verdict banner -->
    <div v-if="comparedOnce && !isLoading" class="panel">
      <div class="pb flex items-center gap-4">
        <component :is="verdict.gaps === 0 ? CheckCircleIcon : ExclamationTriangleIcon"
          :class="['h-10 w-10 flex-shrink-0', verdict.gaps === 0 ? 'text-success-700 dark:text-success-400' : 'text-warning-700 dark:text-warning-400']" />
        <div class="min-w-0">
          <p :class="['text-base font-bold', verdict.gaps === 0 ? 'text-success-700 dark:text-success-400' : 'text-warning-700 dark:text-warning-400']">
            {{ verdict.gaps === 0 ? 'DIGITAL TWINS — no gaps' : `GAPS — ${verdict.gaps} difference${verdict.gaps === 1 ? '' : 's'} that matter` }}
          </p>
          <p class="text-xs text-text-secondary mt-1 truncate">
            {{ parentLabel }} &nbsp;vs&nbsp; {{ cloneLabel }} ·
            {{ verdict.peerPairs }} peer pair{{ verdict.peerPairs === 1 ? '' : 's' }},
            {{ verdict.onlyParent }} only-in-parent, {{ verdict.onlyClone }} only-in-clone
          </p>
        </div>
      </div>
    </div>

    <!-- Sync action panel (matched entities with gaps only) -->
    <div v-if="comparedOnce && !isLoading && syncableActions.length > 0" class="panel">
      <div class="ph">
        <span class="hl"><span class="gi"><ArrowPathIcon /></span> Sync gapped {{ entityNoun }}</span>
        <span class="text-xs text-text-secondary">Parent: <span class="font-medium text-text">{{ parentLabel }}</span> · Clone: <span class="font-medium text-text">{{ cloneLabel }}</span></span>
      </div>
      <ul class="pb divide-y divide-border" style="padding-top:0;padding-bottom:0">
        <li v-for="(a, ai) in syncableActions" :key="ai" class="flex items-center justify-between gap-3 py-2.5">
          <div class="min-w-0">
            <span class="text-sm font-medium text-text truncate">{{ a.label }}</span>
            <span v-if="a.kind === 'pair'" class="pill warn ml-2">{{ a.gapCount }} gap{{ a.gapCount === 1 ? '' : 's' }}</span>
            <span v-else class="pill warn ml-2">{{ a.kind === 'onlyParent' ? 'only in parent' : 'only in clone' }}</span>
          </div>
          <div class="flex items-center gap-2 flex-shrink-0">
            <template v-if="a.kind === 'pair'">
              <AppTooltip text="Overwrite the Clone peer to match Parent">
              <button type="button" @click="openSync(a, 'toClone')"
                class="btn btn-primary btn-sm">
                Sync → Clone
              </button>
              </AppTooltip>
              <AppTooltip text="Overwrite the Parent peer to match Clone">
              <button type="button" @click="openSync(a, 'toParent')"
                class="btn btn-ghost btn-sm">
                Sync → Parent
              </button>
              </AppTooltip>
            </template>
            <button v-else type="button" @click="openSync(a, 'clone')"
              :title="`Clone this peer onto ${a.targetLabel} (IPs re-homed into its subnet)`"
              class="btn btn-primary btn-sm">
              {{ a.kind === 'onlyParent' ? 'Sync → Clone (create)' : 'Sync → Parent (create)' }}
            </button>
          </div>
        </li>
      </ul>
    </div>

    <!-- Manual sync is dispatched per protocol by the backend
         (HandleEntitySync in cmd/gateway/peer_sync_api.go: wireguard |
         openvpn | ipsec). A protocol the dispatcher does not know answers
         status "unsupported_protocol", so instead of offering a button that
         is guaranteed to be rejected we say so. -->
    <div v-if="comparedOnce && !isLoading && !canManualSync && verdict.gaps > 0" class="panel">
      <div class="pb flex items-start gap-3">
        <ArrowPathIcon class="h-5 w-5 flex-shrink-0 text-primary-700 dark:text-primary-300 mt-0.5" />
        <p class="text-sm text-text">
          Manual sync is not available for protocol
          <span class="font-medium">{{ selectedProtocol || 'unknown' }}</span> —
          the sync endpoint only dispatches WireGuard, OpenVPN and IPSec. Link
          the pair as a digital twin and enable Autosync below to let the
          backend reconciler align whatever it supports.
        </p>
      </div>
    </div>

    <!-- Interface Picker (Headless Listbox x2) -->
    <div class="panel" style="overflow:visible">
      <div class="ph">
        <span class="hl"><span class="gi"><ScaleIcon /></span> Compare interfaces</span>
      </div>
      <div class="pb">
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <div class="field">
          <label>Parent Interface</label>
          <Listbox v-model="selectedParentKey">
            <div class="relative">
              <ListboxButton class="relative w-full cursor-pointer rounded-[10px] bg-[var(--surface-2)] border border-[var(--line-2)] py-2.5 pl-3 pr-10 text-left text-sm text-text transition-colors hover:border-[var(--line-teal)] focus:outline-none focus:border-[var(--teal)] focus:shadow-[0_0_0_3px_rgba(0,205,171,0.16)]">
                <span class="block truncate">{{ parentLabel || 'Select parent interface…' }}</span>
                <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                  <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                </span>
              </ListboxButton>
              <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                <ListboxOptions class="absolute z-50 mt-1 max-h-72 w-full overflow-auto rounded-md bg-surface border border-border py-1 shadow-lg focus:outline-none">
                  <ListboxOption v-for="iface in interfaceOptions" :key="iface.key" :value="iface.key" v-slot="{ active, selected }">
                    <li :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'relative cursor-pointer select-none py-2 pl-10 pr-4 text-sm']">
                      <span :class="['block truncate', selected ? 'font-semibold' : 'font-normal']">{{ iface.label }}</span>
                      <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-[var(--teal)]">
                        <CheckIcon class="h-5 w-5" />
                      </span>
                    </li>
                  </ListboxOption>
                  <li v-if="interfaceOptions.length === 0" class="py-2 pl-4 text-text-secondary text-sm">No interfaces available.</li>
                </ListboxOptions>
              </transition>
            </div>
          </Listbox>
        </div>

        <div class="field">
          <label>Clone / Comparison Interface</label>
          <Listbox v-model="selectedCloneKey">
            <div class="relative">
              <ListboxButton class="relative w-full cursor-pointer rounded-[10px] bg-[var(--surface-2)] border border-[var(--line-2)] py-2.5 pl-3 pr-10 text-left text-sm text-text transition-colors hover:border-[var(--line-teal)] focus:outline-none focus:border-[var(--teal)] focus:shadow-[0_0_0_3px_rgba(0,205,171,0.16)]">
                <span class="block truncate">{{ cloneLabel || 'Select clone interface…' }}</span>
                <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                  <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                </span>
              </ListboxButton>
              <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                <ListboxOptions class="absolute z-50 mt-1 max-h-72 w-full overflow-auto rounded-md bg-surface border border-border py-1 shadow-lg focus:outline-none">
                  <ListboxOption v-for="iface in cloneInterfaceOptions" :key="iface.key" :value="iface.key" v-slot="{ active, selected }">
                    <li :class="[active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text', 'relative cursor-pointer select-none py-2 pl-10 pr-4 text-sm']">
                      <span :class="['block truncate', selected ? 'font-semibold' : 'font-normal']">{{ iface.label }}</span>
                      <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-[var(--teal)]">
                        <CheckIcon class="h-5 w-5" />
                      </span>
                    </li>
                  </ListboxOption>
                  <li v-if="cloneInterfaceOptions.length === 0" class="py-2 pl-4 text-text-secondary text-sm">Pick a parent first.</li>
                </ListboxOptions>
              </transition>
            </div>
          </Listbox>
        </div>
      </div>

      <div class="mt-4 flex flex-wrap items-center gap-3">
        <button type="button" :disabled="!canCompare || isLoading" @click="runCompare"
          class="btn btn-primary" :class="{ 'opacity-50 cursor-not-allowed': !canCompare || isLoading }">
          <ArrowPathIcon v-if="isLoading" class="animate-spin" />
          <DocumentMagnifyingGlassIcon v-else />
          {{ isLoading ? 'Comparing…' : 'Compare' }}
        </button>

        <div class="flex items-center gap-2">
          <AppSwitch v-model="showOnlyDiffs" />
          <span class="text-sm text-text">Show only gaps</span>
        </div>

        <!-- Already linked: live autosync toggle + unlink (release-only) -->
        <div v-if="isLinkedPair" class="flex items-center gap-2 pl-2 border-l border-border">
          <span class="if-twins">linked twin</span>
          <AppSwitch :model-value="!!existingTwin.autosync" :disabled="twinBusy" @update:model-value="setExistingAutosync" />
          <span class="text-sm text-text">Autosync</span>
          <AppTooltip text="Remove the twin link. Clone interface and its peers/clients are kept and become editable again.">
          <button type="button" :disabled="twinBusy" @click="unlinkExisting"
            class="btn btn-danger btn-sm" :class="{ 'opacity-50 cursor-not-allowed': twinBusy }">
            <ArrowPathIcon v-if="twinBusy" class="animate-spin" />
            Unlink twin
          </button>
          </AppTooltip>
        </div>

        <!-- Not linked: marry the selected pair -->
        <div v-else class="flex flex-wrap items-center gap-2 pl-2 border-l border-border">
          <AppSwitch v-model="marryAutosync" />
          <span class="text-sm text-text">Autosync</span>
          <AppTooltip text="Marry these two interfaces: clone becomes a managed read-only mirror of parent">
          <button type="button" :disabled="!canCompare || marryBusy" @click="linkAsTwin"
            class="btn btn-primary btn-sm" :class="{ 'opacity-50 cursor-not-allowed': !canCompare || marryBusy }">
            <ArrowPathIcon v-if="marryBusy" class="animate-spin" />
            Link as digital twin
          </button>
          </AppTooltip>
        </div>

        <p v-if="errorMessage" class="text-sm text-error-600 dark:text-error-400 ml-auto">{{ errorMessage }}</p>
      </div>
      </div>
    </div>

    <!-- Flat comparison table -->
    <div v-if="allRows.length > 0" class="panel">
      <div class="ph">
        <span class="hl"><span class="gi"><DocumentMagnifyingGlassIcon /></span> Field comparison</span>
        <span style="font-size:11px;color:var(--fg-4);font-family:var(--mono)">{{ sortedRows.length }} row{{ sortedRows.length === 1 ? '' : 's' }}</span>
      </div>
      <div class="overflow-x-auto" id="gap-table-area">
        <table class="tbl">
          <thead>
            <tr>
              <th>
                <button @click="sortBy('peer')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                  Peer
                  <span class="ml-1 flex-none">
                    <ChevronDownIcon v-if="sortColumn === 'peer' && sortOrder === 'desc'" class="h-4 w-4" />
                    <ChevronUpIcon v-else-if="sortColumn === 'peer' && sortOrder === 'asc'" class="h-4 w-4" />
                    <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th>
                <button @click="sortBy('field')" class="group inline-flex items-center" style="background:transparent;border:0;cursor:pointer;color:inherit;font:inherit;text-transform:inherit;letter-spacing:inherit">
                  Field
                  <span class="ml-1 flex-none">
                    <ChevronDownIcon v-if="sortColumn === 'field' && sortOrder === 'desc'" class="h-4 w-4" />
                    <ChevronUpIcon v-else-if="sortColumn === 'field' && sortOrder === 'asc'" class="h-4 w-4" />
                    <ChevronUpDownIcon v-else class="h-4 w-4 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th>Parent</th>
              <th>Clone</th>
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
            </tr>
          </thead>
          <tbody>
            <tr v-for="(row, index) in sortedRows" :key="index">
              <td class="whitespace-nowrap"><b style="color:var(--fg);font-weight:600">{{ row.peer }}</b></td>
              <td class="whitespace-nowrap">{{ row.field }}</td>
              <td class="ip break-words whitespace-pre-wrap">
                <span v-if="(row.parentItems || []).length === 0">—</span>
                <div v-for="(it, i) in (row.parentItems || [])" :key="i" :class="itemClass(row, it, row.cloneItems || [])">{{ it }}</div>
              </td>
              <td class="ip break-words whitespace-pre-wrap">
                <span v-if="(row.cloneItems || []).length === 0">—</span>
                <div v-for="(it, i) in (row.cloneItems || [])" :key="i" :class="itemClass(row, it, row.parentItems || [])">{{ it }}</div>
              </td>
              <td class="whitespace-nowrap">
                <span v-if="!row.gap" class="pill on">
                  <CheckIcon class="h-3 w-3 flex-shrink-0" />{{ row.note || 'match' }}
                </span>
                <span v-else class="pill warn">
                  <ExclamationTriangleIcon class="h-3 w-3 flex-shrink-0" />{{ row.note || 'gap' }}
                </span>
              </td>
            </tr>
            <tr v-if="sortedRows.length === 0">
              <td colspan="5" class="text-center italic" style="color:var(--fg-3)">
                {{ showOnlyDiffs ? 'No gaps — interfaces are digital twins' : 'No comparable rows' }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <!-- Table Footer -->
      <div v-if="sortedRows.length > 0" class="flex items-center justify-between" style="padding:14px 18px;border-top:1px solid var(--line)">
        <p style="font-size:13px;color:var(--fg-3)">Showing 1 to {{ sortedRows.length }} of {{ sortedRows.length }} row(s)</p>
      </div>
      <!-- Honesty footnote: columns the reconciler DOES copy but the list
           endpoint does not return. They cannot be diffed here, so they are
           named rather than silently omitted (a missing row would read as
           "no gap"). Sync still copies them. -->
      <div v-if="unreadableSyncedFields.length > 0" style="padding:0 18px 14px">
        <p style="font-size:12px;color:var(--fg-4)">
          Synced by the reconciler but not returned by the {{ selectedProtocol }} list API, so not
          comparable here: <span style="font-family:var(--mono)">{{ unreadableSyncedFields.join(', ') }}</span>.
          A sync copies them regardless.
        </p>
      </div>
    </div>

    <div v-else-if="!isLoading && comparedOnce" class="panel">
      <div class="empty">
        <div class="ic"><ScaleIcon /></div>
        <p>No comparable peers found on these interfaces.</p>
      </div>
    </div>
    <div v-else-if="!isLoading" class="panel">
      <div class="empty">
        <div class="ic"><ScaleIcon /></div>
        <p>Pick a parent and a clone interface, then click Compare.</p>
      </div>
    </div>

    <!-- Sync confirm dialog -->
    <TransitionRoot as="template" :show="syncDialog.open">
      <Dialog as="div" class="relative z-50" @close="closeSync">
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
              <DialogPanel class="dlg dlg--lg">
                <div class="dlg-head">
                  <span class="gi"><ArrowPathIcon aria-hidden="true" /></span>
                  <div>
                    <span class="k"><span class="br">[</span> DIGITAL TWIN · SYNC <span class="br">]</span></span>
                    <DialogTitle as="h3">{{ dlgDir.structural ? `Clone ${entitySingular} to missing interface` : `Sync ${entitySingular} to base` }}</DialogTitle>
                    <p class="sub">
                      base <b class="text-text font-medium">{{ dlgDir.baseLabel }}</b> &rarr; target (overwritten) <b class="text-text font-medium">{{ dlgDir.targetLabel }}</b>
                      &middot; {{ entitySingular }} <b class="text-text font-medium">{{ syncDialog.action?.label }}</b>
                    </p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="closeSync">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <div class="dlg-body">
                  <div v-if="!dlgDir.structural" class="max-h-72 overflow-y-auto rounded-md border border-border">
                    <table class="tbl">
                      <thead>
                        <tr>
                          <th>Field</th>
                          <th>Parent</th>
                          <th>Clone</th>
                        </tr>
                      </thead>
                      <tbody>
                        <tr v-for="(r, i) in (syncDialog.action?.gapRows || [])" :key="i">
                          <td class="whitespace-nowrap"><b style="color:var(--fg);font-weight:600">{{ r.field }}</b></td>
                          <td class="ip break-words whitespace-pre-wrap">{{ r.parent }}</td>
                          <td class="ip break-words whitespace-pre-wrap">{{ r.clone }}</td>
                        </tr>
                      </tbody>
                    </table>
                  </div>
                  <div v-else class="rounded-md border border-border bg-surface-secondary p-4 text-sm text-text">
                    This {{ entitySingular }} exists only on <span class="font-medium">{{ dlgDir.baseLabel }}</span>.
                    It will be <span class="font-medium">cloned</span> onto
                    <span class="font-medium">{{ dlgDir.targetLabel }}</span> via the clone endpoint.
                  </div>

                  <p class="mt-4 text-xs text-text-secondary">
                    <template v-if="dlgDir.structural">
                      The {{ entitySingular }} is created on the target interface with its
                      keys/certificates preserved and its addressing re-homed onto the
                      target's own subnet and pools. This creates a production
                      {{ entitySingular }} and redeploys the target interface.
                    </template>
                    <template v-else>
                      {{ syncExplainer }} The server computes the authoritative result.
                      This mutates a production {{ entitySingular }}.
                    </template>
                  </p>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" :disabled="syncDialog.busy" @click="closeSync"
                      class="btn btn-ghost" :class="{ 'btn-disabled': syncDialog.busy }">
                      Cancel
                    </button>
                    <button type="button" :disabled="syncDialog.busy" @click="confirmSync"
                      class="btn btn-primary" :class="{ 'btn-disabled': syncDialog.busy }">
                      <ArrowPathIcon v-if="syncDialog.busy" class="animate-spin" />
                      {{ syncDialog.busy ? 'Syncing…' : 'Confirm sync' }}
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <ConfirmationModal
      :is-open="unlinkConfirmOpen"
      title="Unlink digital twin"
      message="The clone interface and all its peers/clients stay intact and become editable again; autosync stops. Nothing is deleted."
      confirm-text="Unlink"
      variant="danger"
      @confirm="executeUnlinkExisting"
      @cancel="unlinkConfirmOpen = false"
    />
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import {
  Listbox, ListboxButton, ListboxOptions, ListboxOption,
  Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild,
} from '@headlessui/vue'
import { useToast } from '@/composables/useToast'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import {
  CheckIcon, CheckCircleIcon, ChevronUpDownIcon, ChevronDownIcon, ChevronUpIcon,
  ExclamationTriangleIcon, DocumentMagnifyingGlassIcon, ArrowPathIcon, ScaleIcon,
  XMarkIcon,
} from '@heroicons/vue/24/outline'
import { getInterface } from '@/services/interfacesApi'
import { apiRequest } from '@/config/api'
import { listInterfaces } from '@/services/unifiedVpnApi'
import { listPeerBypassNetworks, listPeerExcludedNetworks, getPeerRouting } from '@/services/overlayClientRoutingApi'
import { listIPSecBypassNetworks } from '@/services/ipsecApi'
import {
  buildRows as buildRowsLogic,
  matchEntities,
  getProtocolSpec,
  normalizeProtocol,
  unreadableSyncedFields as unreadableSyncedFieldsFor,
  firstV4,
  firstV6,
} from './gapAnalyzer.logic'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const allInterfaces = ref([])
// "protocol:id" -- each protocol counts its interfaces on its own, so the id
// alone names up to three of them.
const selectedParentKey = ref(null)
const selectedCloneKey = ref(null)
const idOfKey = (key) => (key ? Number(key.split(':')[1]) : null)
const selectedParentId = computed(() => idOfKey(selectedParentKey.value))
const selectedCloneId = computed(() => idOfKey(selectedCloneKey.value))
const route = useRoute()
const marryAutosync = ref(false)
const marryBusy = ref(false)
const isLoading = ref(false)
const comparedOnce = ref(false)
const errorMessage = ref('')
const showOnlyDiffs = ref(true)
const allRows = ref([])
const parentIfaceAddr = ref([])
const cloneIfaceAddr = ref([])
const structural = ref({ onlyParent: 0, onlyClone: 0, peerPairs: 0 })

// --- Phase 4: synchronizer action state ---
const toast = useToast()
const peerActions = ref([])               // [{ label, parentId, cloneId, gapCount, gapRows }]
// mode: 'toClone' = clone peer is overwritten from parent;
//       'toParent' = parent peer is overwritten from clone.
const syncDialog = ref({ open: false, action: null, mode: 'toClone', busy: false })

const syncableActions = computed(() => peerActions.value.filter(a => a.gapCount > 0))
const dlgDir = computed(() => {
  const a = syncDialog.value.action
  if (a && a.kind && a.kind !== 'pair') {
    return { baseLabel: a.srcLabel, targetLabel: a.targetLabel, structural: true }
  }
  return syncDialog.value.mode === 'toClone'
    ? { baseLabel: parentLabel.value, targetLabel: cloneLabel.value, structural: false }
    : { baseLabel: cloneLabel.value, targetLabel: parentLabel.value, structural: false }
})

const openSync = (a, mode) => { syncDialog.value = { open: true, action: a, mode, busy: false } }
const closeSync = () => { if (!syncDialog.value.busy) syncDialog.value = { open: false, action: null, mode: 'toClone', busy: false } }

const confirmSync = async () => {
  const a = syncDialog.value.action
  if (!a) return
  // The protocol travels with every request: POST /api/v1/peers/sync
  // dispatches on it (normalizeEntitySyncProtocol) and clone-move validates it
  // against the same three values. Guarded by canManualSync so we never send a
  // protocol the dispatcher would answer with "unsupported_protocol".
  const protocol = selectedProtocol.value
  if (!canManualSync.value) {
    toast.error(tr('Manual sync does not support protocol {0}', [protocol || tr('unknown')]))
    return
  }
  syncDialog.value.busy = true
  try {
    if (a.kind === 'pair') {
      // In-place twin sync of an EXISTING entity on both sides. The id fields
      // keep their WireGuard-era names on the wire: for OpenVPN they carry
      // openvpn_clients ids, for IPSec ipsec_connections ids.
      const toClone = syncDialog.value.mode === 'toClone'
      const resp = await apiRequest('/api/v1/peers/sync', {
        method: 'POST',
        data: {
          protocol,
          base_peer_id: toClone ? a.parentId : a.cloneId,
          target_peer_id: toClone ? a.cloneId : a.parentId,
        },
      })
      const r = resp?.data || resp
      const status = r?.status
      if (status === 'synced') {
        const planned = (r?.plan || []).length
        toast.success(planned > 0
          ? tr('Synced "{0}" — {1} field(s) aligned', [a.label, planned])
          : tr('Synced "{0}"', [a.label]))
        syncDialog.value = { open: false, action: null, mode: 'toClone', busy: false }
        await runCompare()
        return
      }
      if (status === 'already_twin') {
        toast.info(tr('"{0}" is already a digital twin — nothing to sync', [a.label]))
      } else if (status === 'deploy_failed') {
        // 200 is not the documented code for this, but treat it defensively:
        // the DB IS synced, only the agent push failed.
        toast.error(tr('"{0}" synced in the database, but the agent re-deploy failed: {1}', [a.label, r?.error || tr('see server log')]))
        await runCompare()
      } else {
        toast.error(tr('Sync failed ({0}): {1}', [status || tr('error'), r?.error || tr('unknown')]))
      }
    } else {
      // Entity exists on one side only → clone it onto the missing interface.
      // clone-move re-homes the addressing onto the target's subnet/pools;
      // allow_reassign falls back to the next free IP on a host collision.
      const resp = await apiRequest('/api/v1/peers/clone-move/execute', {
        method: 'POST',
        data: {
          peer_ids: [a.peerId],
          target_interface_id: a.targetInterfaceId,
          mode: 'clone',
          protocol,
          allow_reassign: true,
        },
      })
      const r = resp?.data || resp
      const ok = (r?.summary?.success || r?.Summary?.Success || 0) > 0
      if (ok) {
        toast.success(tr('Cloned "{0}" onto {1}', [a.label, a.targetLabel]))
        syncDialog.value = { open: false, action: null, mode: 'toClone', busy: false }
        await runCompare()
        return
      }
      const firstErr = (r?.results || r?.Results || [])[0]
      toast.error(tr('Clone failed: {0}', [firstErr?.error || firstErr?.Error || tr('see server log')]))
    }
  } catch (err) {
    // apiRequest throws on every non-2xx, and the sync endpoint answers
    // 409 (ip_conflict / unsupported_protocol), 502 (deploy_failed) and
    // 500 (error) — the server's `error` string is carried in the message.
    const msg = err?.message || String(err)
    if (err?.status === 502) {
      // deploy_failed: the DB was written, only the agent push failed. Re-run
      // the comparison so the table reflects the corrected DB state.
      toast.error(tr('Synced in the database, but the agent re-deploy failed: {0}', [msg]))
      await runCompare()
    } else {
      toast.error(tr('Sync failed: {0}', [msg]))
    }
  } finally {
    syncDialog.value.busy = false
    if (syncDialog.value.open) syncDialog.value.open = false
  }
}

// Sort state — identical pattern to UsersView.vue
const sortColumn = ref('status')
const sortOrder = ref('desc')
const sortBy = (col) => {
  if (sortColumn.value === col) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = col
    sortOrder.value = 'asc'
  }
}

const interfaceKey = (protocol, id) => `${normalizeProtocol(protocol)}:${id}`
const interfaceOptions = computed(() => allInterfaces.value.map(i => ({
  id: i.id,
  key: interfaceKey(i.protocol, i.id),
  protocol: normalizeProtocol(i.protocol),
  label: `${i.interface_name || i.name} — ${i.agent_id || i.agent_hostname || 'agent ?'} ${i.obfuscation_enabled ? '(AWG)' : i.protocol ? '(' + i.protocol + ')' : ''}`,
})).sort((a, b) => a.label.localeCompare(b.label)))
// A twin pair is always same-protocol: once a parent is chosen, only
// same-protocol interfaces are offered as the clone.
const cloneInterfaceOptions = computed(() => {
  const parentProto = selectedParentKey.value?.split(':')[0]
  return interfaceOptions.value.filter(i =>
    i.key !== selectedParentKey.value && (!parentProto || i.protocol === parentProto))
})
const parentLabel = computed(() => interfaceOptions.value.find(i => i.key === selectedParentKey.value)?.label || '')
const cloneLabel = computed(() => interfaceOptions.value.find(i => i.key === selectedCloneKey.value)?.label || '')
const canCompare = computed(() => !!selectedParentKey.value && !!selectedCloneKey.value && selectedParentKey.value !== selectedCloneKey.value)

const verdict = computed(() => ({
  gaps: allRows.value.filter(r => r.gap).length,
  peerPairs: structural.value.peerPairs,
  onlyParent: structural.value.onlyParent,
  onlyClone: structural.value.onlyClone,
}))

const sortedRows = computed(() => {
  const rows = showOnlyDiffs.value ? allRows.value.filter(r => r.gap) : allRows.value
  const dir = sortOrder.value === 'asc' ? 1 : -1
  const key = sortColumn.value
  return [...rows].sort((a, b) => {
    let av, bv
    if (key === 'status') { av = a.gap ? 1 : 0; bv = b.gap ? 1 : 0 }
    else { av = String(a[key] || '').toLowerCase(); bv = String(b[key] || '').toLowerCase() }
    if (av < bv) return -1 * dir
    if (av > bv) return 1 * dir
    return 0
  })
})

onMounted(async () => {
  try {
    // Unified list: all three protocols, each carrying a `protocol` field.
    const result = await listInterfaces({ page_size: 100 })
    allInterfaces.value = Array.isArray(result)
      ? result
      : (result?.interfaces || result?.data?.interfaces || result?.data || [])
  } catch (err) {
    errorMessage.value = tr('Failed to load interfaces: {0}', [err.message || err])
  }
  // Deep-link from the overview twin chips: ?protocol=<p>&parent=<id>&clone=<id>
  const p = Number(route.query.parent), c = Number(route.query.clone)
  if (p && c && p !== c) {
    selectedParentKey.value = interfaceKey(route.query.protocol, p)
    selectedCloneKey.value = interfaceKey(route.query.protocol, c)
    runCompare()
  }
})

// Per-entry highlight: on a gap row, only the individual entries that are
// absent from the other side are coloured. Entries present on both sides
// (matches) keep the primary text font. (Pure comparison/buildRows logic
// lives in ./gapAnalyzer.logic.js so it is unit-testable.)
const itemClass = (row, item, otherItems) => {
  if (!row.gap) return ''
  const has = (otherItems || []).some(o => String(o).toLowerCase() === String(item).toLowerCase())
  return has ? '' : 'text-warning-700 dark:text-warning-400 font-semibold'
}

// Protocol of the currently selected parent interface (from the unified
// list). Drives endpoint dispatch and which sync controls are shown.
// AmneziaWG normalises to 'wireguard'.
const selectedProtocol = computed(() =>
  normalizeProtocol(selectedParentKey.value?.split(':')[0])
)

// The three protocols the backend's manual-sync dispatcher accepts —
// normalizeEntitySyncProtocol / executeEntitySync in
// cmd/gateway/peer_sync_api.go (wireguard -> executePeerSync, openvpn ->
// syncOpenVPNClientPair, ipsec -> syncIPSecConnectionPair). Everything else
// answers status "unsupported_protocol", and the same three are the only ones
// validateCloneMoveRequest accepts. Offering a sync outside this set would be
// a button that is guaranteed to fail.
const SYNC_PROTOCOLS = ['wireguard', 'openvpn', 'ipsec']
const canManualSync = computed(() => SYNC_PROTOCOLS.includes(selectedProtocol.value))

const entityNoun = computed(() => ({
  openvpn: 'clients', ipsec: 'connections',
}[selectedProtocol.value] || 'peers'))
const entitySingular = computed(() => ({
  openvpn: 'client', ipsec: 'connection',
}[selectedProtocol.value] || 'peer'))

// What the apply actually does, per protocol — kept in step with
// peer_sync_api.go so the confirm dialog never promises more than the server
// performs.
const syncExplainer = computed(() => ({
  openvpn:
    tr('Per-client settings, the bypass/excluded network sets and the routing rule are copied from the base. The assigned IP stays the clone\'s own (it is pool-assigned and re-homed by design). The target client\'s CCD is then rewritten on the agent.'),
  ipsec:
    tr('Connection settings, the bypass/excluded network sets, the routing rule and the interface\'s EAP users are copied from the base. The virtual IP stays the clone\'s own (pool-assigned, re-homed by design). strongSwan has no incremental command, so the target interface\'s swanctl config is regenerated and re-deployed.'),
}[selectedProtocol.value] ||
  tr('Network definitions and settings are copied from the base verbatim. The VIP is re-homed into the target interface subnet (host identity preserved — never copied verbatim). The target interface is then regenerated and redeployed (wg/awg syncconf).')))

// ---------------------------------------------------------------------------
// GAP DETECTION — the field set per protocol MUST be the set the reconciler
// actually syncs. A field the reconciler closes but the analyzer does not show
// hides real drift; a field the analyzer shows but the reconciler never touches
// promises a fix that will never arrive (and reads as permanent phantom drift).
//
// Sources of truth — read them before touching these tables:
//   wireguard  internal/gateway/services/peer_sync_evaluator_service.go
//              (BuildPeerSyncPlan) + repository/wireguard_sqlimpl.go
//              (SyncPeerRoutingRuleToClone)
//   openvpn    internal/gateway/repository/openvpn_sqlimpl.go
//              (SyncClientFieldsToClone, SyncBypassNetworksToClone,
//               SetClientRehomedFields, SyncRoutingRuleToClone)
//   ipsec      internal/gateway/repository/ipsec_sqlimpl.go
//              (SyncConnectionFieldsToClone, SyncBypassNetworksToClone,
//               SyncConnectionRoutingRuleToClone, SyncEAPUsersToClone)
// ---------------------------------------------------------------------------

// ROW_POLICY re-classifies rows emitted by gapAnalyzer.logic.js against the
// reconciler's exclusion lists.
//   info:    never a gap — the column is deliberately NOT synced (re-homed onto
//            the clone's own subnet/pools by design, or not a stored column at
//            all). Shown as an informational row, never as something to fix.
//   gapNote: the row IS synced; only the wording is corrected.
const ROW_POLICY = {
  wireguard: {
    // Computed at response time from peer_type + server_networks + the OWNING
    // interface's address (services.ComputeWGClientAllowedIPsBase). A twin has a
    // different interface address by definition, so this value differs by
    // definition — and no column exists to sync.
    client_allowed_ips: { info: true, note: tr('derived from the interface address — not a column, never synced') },
  },
  openvpn: {
    // assigned_ip / assigned_ip_ipv6 are explicitly excluded from
    // SyncClientFieldsToClone: the clone owns its own pools and
    // rehomeOpenVPNClientToTarget re-homes them.
    'VIP (IPv4)': { info: true, note: tr('assigned from the clone IP pool — re-homed by design, not synced') },
    'VIP (IPv6)': { info: true, note: tr('assigned from the clone IP pool — re-homed by design, not synced') },
  },
  ipsec: {
    // virtual_ip / virtual_ip_ipv6 are explicitly excluded from
    // SyncConnectionFieldsToClone: the clone owns its own virtual_ip_pool and
    // SetConnectionConnected writes the real pool-assigned VIP back at connect
    // time. Copying it would un-home the clone.
    'VIP (IPv4)': { info: true, note: tr('assigned from the clone virtual_ip_pool — re-homed by design, not synced') },
    'VIP (IPv6)': { info: true, note: tr('assigned from the clone virtual_ip_pool — re-homed by design, not synced') },
    // remote_id IS in SyncConnectionFieldsToClone (it is the client's IKE
    // identity; the re-homed one is the interface's local_id). A difference is
    // a real, fixable gap.
    'remote_id (IKE identity)': { gapNote: tr('IKE identity differs — copied verbatim by the sync') },
  },
}

// EXTRA_FIELDS are the syncable settings columns the pure row builders do not
// emit. Only columns the list endpoints actually return can be compared.
const EXTRA_FIELDS = {
  wireguard: [
    { field: 'peer_name', get: (e) => e.peer_name },
    { field: 'peer_type', get: (e) => e.peer_type },
    { field: 'user_id', get: (e) => e.user_id },
    { field: 'persistent_keepalive', get: (e) => e.persistent_keepalive },
    { field: 'dns_only', get: (e) => e.dns_only },
    { field: 'expires_at', get: (e) => e.expires_at, ts: true },
  ],
  openvpn: [
    { field: 'client_name', get: (e) => e.client_name },
    { field: 'client_type', get: (e) => e.client_type },
    { field: 'user_id', get: (e) => e.user_id },
    { field: 'persistent_tunnel', get: (e) => e.persistent_tunnel },
    { field: 'certificate_revoked', get: (e) => e.certificate_revoked },
    // certificate_revoked_reason / certificate_revoked_at are NOT listed:
    // convertOpenVPNClientToResponse (cmd/gateway/openvpn_interfaces_helpers.go)
    // never assigns them, so both sides always read empty and the row would
    // report "match" on a value nobody read. LIVE PROOF (2026-07-13, GET
    // /api/v1/openvpn/interfaces/{id}/clients): the keys are absent from every
    // response object. They are synced, so they are named in the caveat list
    // (UNREADABLE_SYNCED_FIELDS.openvpn) instead of faked as a clean row.
  ],
  ipsec: [
    { field: 'connection_name', get: (e) => e.connection_name },
    { field: 'user_id', get: (e) => e.user_id },
    { field: 'device_type', get: (e) => e.device_type },
    { field: 'remote_address', get: (e) => e.remote_address },
  ],
}

// Columns the reconciler copies but the read API does not expose. Named in the
// UI rather than silently dropped: an omitted row reads as "no gap", which is
// exactly the lie this analyzer exists to prevent.
//
// The list comes from gapAnalyzer.logic.js — ONE source of truth. A second copy
// here drifted from it and told the operator two untruths: it claimed a sync
// copies ccd_config (which SyncClientFieldsToClone deliberately EXCLUDES —
// SetClientRehomedFields rebases it onto the clone's own subnet), and it omitted
// synced-but-unprojected columns the reconciler really does copy — chief among
// them routing_policy on wireguard_peers, the column whose missing sync was the
// original production twin bug.
const unreadableSyncedFields = computed(() =>
  (comparedOnce.value && allRows.value.length > 0 && unreadableSyncedFieldsFor(selectedProtocol.value)) || [])

const fmtScalar = (v) => {
  if (v === null || v === undefined) return ''
  if (typeof v === 'boolean') return v ? 'true' : 'false'
  return String(v).trim()
}

// cmpRow builds one scalar comparison row in the shape the table renders.
// opts.ts compares two timestamps as instants (the two sides may format the
// same moment differently); opts.info marks a row that can never be a gap.
const cmpRow = (peerLabel, field, pVal, cVal, opts = {}) => {
  const p = fmtScalar(pVal)
  const c = fmtScalar(cVal)
  let same
  if (opts.ts) {
    const tp = Date.parse(p)
    const tc = Date.parse(c)
    same = (!p && !c) ||
      (!Number.isNaN(tp) && !Number.isNaN(tc) ? tp === tc : p === c)
  } else {
    same = p.toLowerCase() === c.toLowerCase()
  }
  return {
    peer: peerLabel,
    field,
    parent: p || '—',
    clone: c || '—',
    parentItems: p ? [p] : [],
    cloneItems: c ? [c] : [],
    gap: !same && !opts.info,
    note: same ? 'match' : (opts.note || tr('setting differs')),
  }
}

const applyRowPolicy = (protocol, rows) => {
  const policy = ROW_POLICY[protocol] || {}
  return rows.map((r) => {
    const p = policy[r.field]
    if (!p) return r
    if (p.info) return { ...r, gap: false, note: p.note }
    if (r.gap && p.gapNote) return { ...r, note: p.gapNote }
    return r
  })
}

// peer_routing_rules is per-entity state OUTSIDE the peer/client/connection row
// and IS reconciled for every protocol (SyncPeerRoutingRuleToClone /
// SyncRoutingRuleToClone / SyncConnectionRoutingRuleToClone), so its drift
// belongs here. Only the user-authored policy columns are diffed: the exit
// BINDING names rows that exist on ONE agent only — the routing engine owns it
// and the sync never copies it, so it is informational, never a gap.
const routingRows = (peerLabel, pRule, cRule) => {
  const pOn = !!pRule?.configured
  const cOn = !!cRule?.configured
  if (!pOn && !cOn) return []
  const rows = [
    cmpRow(peerLabel, 'routing_policy', pRule?.routing_policy, cRule?.routing_policy,
      { note: tr('exit-selection policy differs (peer_routing_rules)') }),
  ]
  const rr = (r) => String(r?.routing_policy || '').toLowerCase() === 'round_robin'
  if (rr(pRule) || rr(cRule)) {
    rows.push(cmpRow(peerLabel, 'round_robin_region', pRule?.region, cRule?.region,
      { note: tr('round-robin region differs') }))
    rows.push(cmpRow(peerLabel, 'round_robin_interval', pRule?.interval_seconds, cRule?.interval_seconds,
      { note: tr('round-robin interval differs') }))
  }
  rows.push(cmpRow(peerLabel, 'exit binding', pRule?.exit_peer_name, cRule?.exit_peer_name,
    { info: true, note: tr('exit binding is agent-local, chosen by the routing engine — never synced') }))
  return rows
}

// buildPairRows = the protocol's pure rows (re-classified against the sync
// exclusion lists) + the syncable settings columns + the routing rule.
const buildPairRows = (protocol, spec, ctx, pEnt, cEnt, bypassMap, excludedMap, ruleMap = {}) => {
  const rows = applyRowPolicy(protocol, buildRowsLogic(spec, ctx, pEnt, cEnt, bypassMap, excludedMap))
  if (!pEnt || !cEnt) return rows // presence row only — nothing to diff
  const label = rows[0]?.peer || spec.label(pEnt)
  // A field the pure builder already emits wins: never diff the same column twice.
  const seen = new Set(rows.map(r => r.field))
  const extra = (EXTRA_FIELDS[protocol] || [])
    .filter(d => !seen.has(d.field))
    .map(d => cmpRow(label, d.field, d.get(pEnt), d.get(cEnt),
      { ts: d.ts, note: tr('setting differs (synced by the reconciler)') }))
  return [
    ...rows,
    ...extra,
    ...routingRows(label, ruleMap[spec.idOf(pEnt)], ruleMap[spec.idOf(cEnt)]),
  ]
}

// ---------------------------------------------------------------------------
// Per-protocol entity fetch + interface-address resolution. Each branch
// returns { parentEnts, cloneEnts, parentAddr, cloneAddr } in a normalised
// shape the pure logic in gapAnalyzer.logic.js consumes.
// ---------------------------------------------------------------------------
const arrOf = (resp, ...keys) => {
  if (Array.isArray(resp)) return resp
  for (const k of keys) {
    const v = resp?.[k] ?? resp?.data?.[k]
    if (Array.isArray(v)) return v
  }
  return resp?.data || []
}

const fetchEntitiesWireguard = async () => {
  const [pIface, cIface, allPeers] = await Promise.all([
    getInterface(selectedParentId.value),
    getInterface(selectedCloneId.value),
    apiRequest('/api/v1/peers', { method: 'GET' }),
  ])
  const pMeta = pIface?.interface || pIface?.data || pIface || {}
  const cMeta = cIface?.interface || cIface?.data || cIface || {}
  const peersArr = arrOf(allPeers, 'peers')
  return {
    parentEnts: peersArr.filter(p => Number(p.interface_id) === Number(selectedParentId.value)),
    cloneEnts: peersArr.filter(p => Number(p.interface_id) === Number(selectedCloneId.value)),
    parentAddr: pMeta.address || [],
    cloneAddr: cMeta.address || [],
  }
}

const fetchEntitiesIPSec = async () => {
  const [pResp, cResp] = await Promise.all([
    apiRequest('/api/v1/ipsec/connections', { method: 'GET', params: { interface_id: selectedParentId.value, limit: 1000 } }),
    apiRequest('/api/v1/ipsec/connections', { method: 'GET', params: { interface_id: selectedCloneId.value, limit: 1000 } }),
  ])
  const parentEnts = arrOf(pResp, 'connections')
  const cloneEnts = arrOf(cResp, 'connections')
  return {
    parentEnts, cloneEnts,
    parentAddr: ifaceAddrFromUnified(selectedParentId.value, parentEnts, 'virtual_ip'),
    cloneAddr: ifaceAddrFromUnified(selectedCloneId.value, cloneEnts, 'virtual_ip'),
  }
}

const fetchEntitiesOpenVPN = async () => {
  const [pResp, cResp] = await Promise.all([
    apiRequest(`/api/v1/openvpn/interfaces/${selectedParentId.value}/clients`, { method: 'GET' }),
    apiRequest(`/api/v1/openvpn/interfaces/${selectedCloneId.value}/clients`, { method: 'GET' }),
  ])
  const parentEnts = arrOf(pResp, 'clients')
  const cloneEnts = arrOf(cResp, 'clients')
  return {
    parentEnts, cloneEnts,
    parentAddr: ifaceAddrFromUnified(selectedParentId.value, parentEnts, 'assigned_ip'),
    cloneAddr: ifaceAddrFromUnified(selectedCloneId.value, cloneEnts, 'assigned_ip'),
  }
}

// ifaceAddrFromUnified resolves the interface subnet used for the VIP
// "inside its own subnet" check. Prefers the unified list's network_address
// (single source covering all protocols); falls back to deriving the
// prefix from the first entity's VIP so a missing network_address still
// yields a sensible subnet-shift verdict.
const ifaceAddrFromUnified = (ifaceId, ents, vipField) => {
  const iface = allInterfaces.value.find(i =>
    i.id === ifaceId && normalizeProtocol(i.protocol) === selectedProtocol.value)
  const addr = iface?.network_address || iface?.server_network || iface?.address
  if (addr) return Array.isArray(addr) ? addr : [addr]
  const sample = ents.find(e => e?.[vipField])
  const out = []
  if (sample) {
    const v4 = firstV4(sample[vipField]); if (v4) out.push(v4)
    const v6 = firstV6(sample[vipField]); if (v6) out.push(v6)
  }
  return out
}

// Per-protocol bypass/excluded fetch. WG + OpenVPN share the protocol-
// agnostic overlay routing endpoint, with the protocol named;
// IPSec uses its dedicated connection bypass endpoint. WireGuard remains
// byte-for-byte the original two-call pattern.
const fetchBypassExcluded = async (protocol, ids) => {
  const bypassMap = {}, excludedMap = {}
  const idList = [...ids]
  if (protocol === 'ipsec') {
    await Promise.all(idList.flatMap(id => [
      listIPSecBypassNetworks(id, 'bypass').then(r => { bypassMap[id] = r }).catch(() => { bypassMap[id] = [] }),
      listIPSecBypassNetworks(id, 'excluded').then(r => { excludedMap[id] = r }).catch(() => { excludedMap[id] = [] }),
    ]))
    return { bypassMap, excludedMap }
  }
  // wireguard + openvpn
  await Promise.all(idList.flatMap(id => [
    listPeerBypassNetworks(id, protocol).then(r => { bypassMap[id] = r }).catch(() => { bypassMap[id] = [] }),
    listPeerExcludedNetworks(id, protocol).then(r => { excludedMap[id] = r }).catch(() => { excludedMap[id] = [] }),
  ]))
  return { bypassMap, excludedMap }
}

// Per-entity routing rule (peer_routing_rules). All three protocols use the
// same endpoint and name their protocol: ids repeat across protocols. A missing rule answers { configured: false }, which
// routingRows() reads as "no rule" rather than as an empty policy.
const fetchRoutingRules = async (protocol, ids) => {
  const ruleMap = {}
  await Promise.all([...ids].map(id =>
    getPeerRouting(id, protocol)
      .then(r => { ruleMap[id] = r?.data || r })
      .catch(() => { ruleMap[id] = null })))
  return ruleMap
}

const runCompare = async () => {
  if (!canCompare.value) return
  isLoading.value = true
  errorMessage.value = ''
  allRows.value = []
  peerActions.value = []
  try {
    const protocol = selectedProtocol.value
    const spec = getProtocolSpec(protocol)

    // 1. Fetch parent/clone entities + interface addresses from the
    //    protocol-appropriate endpoint.
    let fetched
    if (protocol === 'ipsec') fetched = await fetchEntitiesIPSec()
    else if (protocol === 'openvpn') fetched = await fetchEntitiesOpenVPN()
    else fetched = await fetchEntitiesWireguard()

    parentIfaceAddr.value = fetched.parentAddr
    cloneIfaceAddr.value = fetched.cloneAddr

    // 2. Pair parent<->clone by the protocol's identity key (WG public_key,
    //    OpenVPN certificate_serial, IPSec remote_id; name fallback).
    const { pairs, structural: struct } = matchEntities(spec, fetched.parentEnts, fetched.cloneEnts)
    structural.value = struct

    // 3. Fetch the per-entity child state for every involved entity id:
    //    bypass and excluded networks are fetched SEPARATELY per network_type
    //    (the same CIDR may legitimately exist as both a bypass and an excluded
    //    row — merging the two types is what produced phantom drift before),
    //    plus the peer_routing_rules row.
    const ids = new Set()
    pairs.forEach(([pp, cp]) => { if (pp) ids.add(spec.idOf(pp)); if (cp) ids.add(spec.idOf(cp)) })
    const [{ bypassMap, excludedMap }, ruleMap] = await Promise.all([
      fetchBypassExcluded(protocol, ids),
      fetchRoutingRules(protocol, ids),
    ])

    const ctx = { parentIfaceAddr: parentIfaceAddr.value, cloneIfaceAddr: cloneIfaceAddr.value }
    const collected = []
    const actions = []
    for (const [pp, cp] of pairs) {
      const rows = buildPairRows(protocol, spec, ctx, pp, cp, bypassMap, excludedMap, ruleMap)
      collected.push(...rows)
      // Manual sync is offered for every protocol the backend dispatcher knows
      // (wireguard | openvpn | ipsec). For anything else no action is emitted —
      // the request would come back "unsupported_protocol".
      if (!canManualSync.value) continue
      const label = rows[0]?.peer || spec.label(pp || cp)
      if (pp && cp) {
        // Matched pair → in-place sync (POST /api/v1/peers/sync, dispatched on
        // the protocol; the id fields carry peer / client / connection ids).
        const gapRows = rows.filter(r => r.gap)
        actions.push({
          kind: 'pair', label,
          parentId: spec.idOf(pp), cloneId: spec.idOf(cp),
          gapCount: gapRows.length, gapRows,
        })
      } else if (pp && !cp) {
        // Only on parent → clone it onto the CLONE interface
        // (/api/v1/peers/clone-move/execute, which validates the same three
        // protocols and re-homes the addressing onto the target).
        actions.push({
          kind: 'onlyParent', label, peerId: spec.idOf(pp),
          targetInterfaceId: selectedCloneId.value, targetLabel: cloneLabel.value, srcLabel: parentLabel.value,
          gapCount: 1, gapRows: rows,
        })
      } else if (!pp && cp) {
        // Only on clone → clone it onto the PARENT interface.
        actions.push({
          kind: 'onlyClone', label, peerId: spec.idOf(cp),
          targetInterfaceId: selectedParentId.value, targetLabel: parentLabel.value, srcLabel: cloneLabel.value,
          gapCount: 1, gapRows: rows,
        })
      }
    }
    allRows.value = collected
    peerActions.value = actions
  } catch (err) {
    errorMessage.value = tr('Failed to compare: {0}', [err.message || err])
  } finally {
    comparedOnce.value = true
    isLoading.value = false
  }
}

// Marry the two compared interfaces: parent = source, clone becomes a
// managed read-only mirror. Records the link retroactively (no clone).
const linkAsTwin = async () => {
  if (!canCompare.value) return
  const protocol = selectedProtocol.value
  marryBusy.value = true
  errorMessage.value = ''
  try {
    const resp = await apiRequest('/api/v1/interfaces/twin/link', {
      method: 'POST',
      data: {
        source_interface_id: selectedParentId.value,
        clone_interface_id: selectedCloneId.value,
        protocol,
        autosync: marryAutosync.value,
      },
    })
    const ok = resp?.success ?? resp?.data?.success
    if (ok === false) {
      errorMessage.value = resp?.message || resp?.data?.message || tr('Linking failed')
      return
    }
    toast.success(tr('Linked as digital twin{0} — clone is now a managed mirror', [marryAutosync.value ? tr(' (autosync on)') : '']))
  } catch (err) {
    errorMessage.value = tr('Link request failed: {0}', [err.message || err])
  } finally {
    marryBusy.value = false
  }
  await refreshTwinStatus()
}

// --- Existing-twin lifecycle: unlink + live autosync toggle ---
const existingTwin = ref(null) // { linked, autosync, source_interface_id, twin_id, protocol } | null
const twinBusy = ref(false)

const pairProtocol = () =>
  normalizeProtocol((selectedCloneKey.value || selectedParentKey.value)?.split(':')[0])

const isLinkedPair = computed(() =>
  !!existingTwin.value &&
  Number(existingTwin.value.source_interface_id) === Number(selectedParentId.value))

const refreshTwinStatus = async () => {
  existingTwin.value = null
  if (!selectedCloneId.value) return
  try {
    const r = await apiRequest('/api/v1/interfaces/twin/status', {
      method: 'GET',
      params: { protocol: pairProtocol(), clone_interface_id: selectedCloneId.value },
    })
    const data = r?.data || r
    existingTwin.value = data?.linked ? data : null
  } catch {
    existingTwin.value = null
  }
}

const setExistingAutosync = async (val) => {
  if (!existingTwin.value || twinBusy.value) return
  twinBusy.value = true
  try {
    await apiRequest('/api/v1/interfaces/twin/autosync', {
      method: 'POST',
      data: { protocol: existingTwin.value.protocol, clone_interface_id: selectedCloneId.value, autosync: val },
    })
    existingTwin.value = { ...existingTwin.value, autosync: val }
    toast.success(tr('Autosync {0} for this twin', [val ? tr('enabled') : tr('disabled')]))
  } catch (e) {
    toast.error(e?.message || tr('Failed to change autosync'))
  } finally {
    twinBusy.value = false
  }
}

// v0.9.0.15 Headless-UI sweep: confirm via ConfirmationModal.
const unlinkConfirmOpen = ref(false)
const unlinkExisting = () => {
  if (!existingTwin.value || twinBusy.value) return
  unlinkConfirmOpen.value = true
}
const executeUnlinkExisting = async () => {
  unlinkConfirmOpen.value = false
  if (!existingTwin.value || twinBusy.value) return
  twinBusy.value = true
  try {
    await apiRequest('/api/v1/interfaces/twin/unlink', {
      method: 'POST',
      data: { protocol: existingTwin.value.protocol, clone_interface_id: selectedCloneId.value },
    })
    toast.success(tr('Twin unlinked — clone released and kept intact'))
    existingTwin.value = null
  } catch (e) {
    toast.error(e?.message || tr('Failed to unlink twin'))
  } finally {
    twinBusy.value = false
  }
}

// When the parent changes, drop a clone selection whose protocol no longer
// matches (a twin pair must be same-protocol).
watch(selectedParentKey, () => {
  if (!selectedCloneKey.value) return
  const stillValid = cloneInterfaceOptions.value.some(i => i.key === selectedCloneKey.value)
  if (!stillValid) selectedCloneKey.value = null
})

watch([selectedCloneKey, selectedParentKey], refreshTwinStatus)
onMounted(refreshTwinStatus)
</script>

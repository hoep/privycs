<template>
  <div class="space-y-6">
    <!-- Header -->
    <div>
      <h2 class="text-xl font-semibold text-text">Digital Twin / Gap Analyzer</h2>
      <p class="mt-1 text-sm text-text-secondary">
        Compares two interfaces for clone fidelity. A true digital twin keeps
        the host part of every client IP and identical network definitions;
        only the interface subnet prefix is expected to differ. Everything
        else (keys, keepalive, handshakes, health, …) is intentionally
        ignored — the only question here is twin vs gaps.
      </p>
    </div>

    <!-- Verdict banner -->
    <div v-if="comparedOnce && !isLoading" :class="[
      'card p-6 flex items-center gap-4',
      verdict.gaps === 0
        ? 'bg-success-50 ring-1 ring-inset ring-success-600/20 dark:bg-success-500/10 dark:ring-success-500/20'
        : 'bg-warning-50 ring-1 ring-inset ring-warning-600/20 dark:bg-warning-500/10 dark:ring-warning-500/20'
    ]">
      <component :is="verdict.gaps === 0 ? CheckCircleIcon : ExclamationTriangleIcon"
        :class="['h-10 w-10 flex-shrink-0', verdict.gaps === 0 ? 'text-success-700 dark:text-success-400' : 'text-warning-700 dark:text-warning-400']" />
      <div class="min-w-0">
        <p :class="['text-lg font-bold', verdict.gaps === 0 ? 'text-success-700 dark:text-success-400' : 'text-warning-700 dark:text-warning-400']">
          {{ verdict.gaps === 0 ? 'DIGITAL TWINS — no gaps' : `GAPS — ${verdict.gaps} difference${verdict.gaps === 1 ? '' : 's'} that matter` }}
        </p>
        <p class="text-xs text-text-secondary mt-1 truncate">
          {{ parentLabel }} &nbsp;vs&nbsp; {{ cloneLabel }} ·
          {{ verdict.peerPairs }} peer pair{{ verdict.peerPairs === 1 ? '' : 's' }},
          {{ verdict.onlyParent }} only-in-parent, {{ verdict.onlyClone }} only-in-clone
        </p>
      </div>
    </div>

    <!-- Sync action panel (matched peers with gaps only) -->
    <div v-if="comparedOnce && !isLoading && syncableActions.length > 0" class="card p-6">
      <div class="flex items-center justify-between mb-3">
        <h3 class="text-sm font-semibold text-text">Sync gapped peers</h3>
        <span class="text-xs text-text-secondary">Parent: <span class="font-medium text-text">{{ parentLabel }}</span> · Clone: <span class="font-medium text-text">{{ cloneLabel }}</span></span>
      </div>
      <ul class="divide-y divide-border">
        <li v-for="(a, ai) in syncableActions" :key="ai" class="flex items-center justify-between gap-3 py-2.5">
          <div class="min-w-0">
            <span class="text-sm font-medium text-text truncate">{{ a.label }}</span>
            <span v-if="a.kind === 'pair'" class="ml-2 rounded-full px-2 py-0.5 text-xs font-medium bg-warning-50 text-warning-700 ring-1 ring-inset ring-warning-600/20 dark:bg-warning-500/10 dark:text-warning-400 dark:ring-warning-500/20">{{ a.gapCount }} gap{{ a.gapCount === 1 ? '' : 's' }}</span>
            <span v-else class="ml-2 rounded-full px-2 py-0.5 text-xs font-medium bg-warning-50 text-warning-700 ring-1 ring-inset ring-warning-600/20 dark:bg-warning-500/10 dark:text-warning-400 dark:ring-warning-500/20">{{ a.kind === 'onlyParent' ? 'only in parent' : 'only in clone' }}</span>
          </div>
          <div class="flex items-center gap-2 flex-shrink-0">
            <template v-if="a.kind === 'pair'">
              <AppTooltip text="Overwrite the Clone peer to match Parent">
              <button type="button" @click="openSync(a, 'toClone')"
               
                class="inline-flex items-center px-3 py-1.5 rounded-md text-xs font-medium bg-primary-600 hover:bg-primary-700 text-white transition-colors">
                Sync → Clone
              </button>
              </AppTooltip>
              <AppTooltip text="Overwrite the Parent peer to match Clone">
              <button type="button" @click="openSync(a, 'toParent')"
               
                class="inline-flex items-center px-3 py-1.5 rounded-md text-xs font-medium bg-surface-tertiary hover:bg-surface-secondary text-text transition-colors">
                Sync → Parent
              </button>
              </AppTooltip>
            </template>
            <button v-else type="button" @click="openSync(a, 'clone')"
              :title="`Clone this peer onto ${a.targetLabel} (IPs re-homed into its subnet)`"
              class="inline-flex items-center px-3 py-1.5 rounded-md text-xs font-medium bg-primary-600 hover:bg-primary-700 text-white transition-colors">
              {{ a.kind === 'onlyParent' ? 'Sync → Clone (create)' : 'Sync → Parent (create)' }}
            </button>
          </div>
        </li>
      </ul>
    </div>

    <!-- Interface Picker (Headless Listbox x2) -->
    <div class="card p-6">
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <div>
          <label class="block text-sm font-medium text-text mb-2">Parent Interface</label>
          <Listbox v-model="selectedParentId">
            <div class="relative">
              <ListboxButton class="relative w-full cursor-pointer rounded-md bg-surface-secondary border border-border py-2.5 pl-3 pr-10 text-left text-text shadow-sm hover:bg-surface-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500">
                <span class="block truncate">{{ parentLabel || 'Select parent interface…' }}</span>
                <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                  <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                </span>
              </ListboxButton>
              <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                <ListboxOptions class="absolute z-10 mt-1 max-h-72 w-full overflow-auto rounded-md bg-surface border border-border py-1 shadow-lg focus:outline-none">
                  <ListboxOption v-for="iface in interfaceOptions" :key="iface.id" :value="iface.id" v-slot="{ active, selected }">
                    <li :class="[active ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300' : 'text-text', 'relative cursor-pointer select-none py-2 pl-10 pr-4']">
                      <span :class="['block truncate', selected ? 'font-semibold' : 'font-normal']">{{ iface.label }}</span>
                      <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-primary-600">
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

        <div>
          <label class="block text-sm font-medium text-text mb-2">Clone / Comparison Interface</label>
          <Listbox v-model="selectedCloneId">
            <div class="relative">
              <ListboxButton class="relative w-full cursor-pointer rounded-md bg-surface-secondary border border-border py-2.5 pl-3 pr-10 text-left text-text shadow-sm hover:bg-surface-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500">
                <span class="block truncate">{{ cloneLabel || 'Select clone interface…' }}</span>
                <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                  <ChevronUpDownIcon class="h-5 w-5 text-text-secondary" />
                </span>
              </ListboxButton>
              <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                <ListboxOptions class="absolute z-10 mt-1 max-h-72 w-full overflow-auto rounded-md bg-surface border border-border py-1 shadow-lg focus:outline-none">
                  <ListboxOption v-for="iface in cloneInterfaceOptions" :key="iface.id" :value="iface.id" v-slot="{ active, selected }">
                    <li :class="[active ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300' : 'text-text', 'relative cursor-pointer select-none py-2 pl-10 pr-4']">
                      <span :class="['block truncate', selected ? 'font-semibold' : 'font-normal']">{{ iface.label }}</span>
                      <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-primary-600">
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

      <div class="mt-4 flex items-center gap-3">
        <button type="button" :disabled="!canCompare || isLoading" @click="runCompare" :class="[
          !canCompare || isLoading ? 'bg-surface-tertiary text-text-secondary cursor-not-allowed' : 'bg-primary-600 hover:bg-primary-700 text-white',
          'inline-flex items-center px-4 py-2 rounded-md text-sm font-medium transition-colors'
        ]">
          <ArrowPathIcon v-if="isLoading" class="h-4 w-4 mr-2 animate-spin" />
          <DocumentMagnifyingGlassIcon v-else class="h-4 w-4 mr-2" />
          {{ isLoading ? 'Comparing…' : 'Compare' }}
        </button>

        <div class="flex items-center gap-2">
          <Switch v-model="showOnlyDiffs" :class="[showOnlyDiffs ? 'bg-primary-600' : 'bg-surface-tertiary', 'relative inline-flex h-6 w-11 items-center rounded-full transition-colors focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2']">
            <span :class="[showOnlyDiffs ? 'translate-x-6' : 'translate-x-1', 'inline-block h-4 w-4 transform rounded-full bg-white transition']" />
          </Switch>
          <span class="text-sm text-text">Show only gaps</span>
        </div>

        <!-- Already linked: live autosync toggle + unlink (release-only) -->
        <div v-if="isLinkedPair" class="flex items-center gap-2 pl-2 border-l border-border">
          <span class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium bg-primary-50 text-primary-700 ring-1 ring-inset ring-primary-600/20 dark:bg-primary-900/20 dark:text-primary-300">linked twin</span>
          <Switch :model-value="!!existingTwin.autosync" :disabled="twinBusy" @update:model-value="setExistingAutosync"
            :class="[existingTwin.autosync ? 'bg-primary-600' : 'bg-surface-tertiary', twinBusy ? 'opacity-50' : '', 'relative inline-flex h-6 w-11 items-center rounded-full transition-colors focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2']">
            <span :class="[existingTwin.autosync ? 'translate-x-6' : 'translate-x-1', 'inline-block h-4 w-4 transform rounded-full bg-white transition']" />
          </Switch>
          <span class="text-sm text-text">Autosync</span>
          <AppTooltip text="Remove the twin link. Clone interface and its peers/clients are kept and become editable again.">
          <button type="button" :disabled="twinBusy" @click="unlinkExisting"
           
            :class="[twinBusy ? 'bg-surface-tertiary text-text-secondary cursor-not-allowed' : 'bg-error-600 hover:bg-error-700 text-white',
              'inline-flex items-center px-3 py-2 rounded-md text-sm font-medium transition-colors']">
            <ArrowPathIcon v-if="twinBusy" class="h-4 w-4 mr-2 animate-spin" />
            Unlink twin
          </button>
          </AppTooltip>
        </div>

        <!-- Not linked: marry the selected pair -->
        <div v-else class="flex items-center gap-2 pl-2 border-l border-border">
          <Switch v-model="marryAutosync" :class="[marryAutosync ? 'bg-primary-600' : 'bg-surface-tertiary', 'relative inline-flex h-6 w-11 items-center rounded-full transition-colors focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2']">
            <span :class="[marryAutosync ? 'translate-x-6' : 'translate-x-1', 'inline-block h-4 w-4 transform rounded-full bg-white transition']" />
          </Switch>
          <span class="text-sm text-text">Autosync</span>
          <AppTooltip text="Marry these two interfaces: clone becomes a managed read-only mirror of parent">
          <button type="button" :disabled="!canCompare || marryBusy" @click="linkAsTwin"
           
            :class="[!canCompare || marryBusy ? 'bg-surface-tertiary text-text-secondary cursor-not-allowed' : 'bg-primary-600 hover:bg-primary-700 text-white',
              'inline-flex items-center px-3 py-2 rounded-md text-sm font-medium transition-colors']">
            <ArrowPathIcon v-if="marryBusy" class="h-4 w-4 mr-2 animate-spin" />
            Link as digital twin
          </button>
          </AppTooltip>
        </div>

        <p v-if="errorMessage" class="text-sm text-error-600 dark:text-error-400 ml-auto">{{ errorMessage }}</p>
      </div>
    </div>

    <!-- Flat comparison table (formatted identically to /users) -->
    <div v-if="allRows.length > 0" class="card overflow-hidden">
      <div class="overflow-x-auto" id="gap-table-area">
        <table class="min-w-full divide-y divide-border">
          <thead class="bg-surface-secondary">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('peer')" class="group inline-flex">
                  Peer
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'peer' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'peer' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('field')" class="group inline-flex">
                  Field
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'field' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'field' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Parent</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Clone</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('status')" class="group inline-flex">
                  Status
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'status' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'status' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
            </tr>
          </thead>
          <tbody class="bg-surface divide-y divide-border">
            <tr v-for="(row, index) in sortedRows" :key="index" class="hover:bg-surface-hover transition-colors">
              <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-text">{{ row.peer }}</td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-text">{{ row.field }}</td>
              <td class="px-6 py-4 text-sm font-mono break-words whitespace-pre-wrap text-text">
                <span v-if="row.parentItems.length === 0">—</span>
                <div v-for="(it, i) in row.parentItems" :key="i" :class="itemClass(row, it, row.cloneItems)">{{ it }}</div>
              </td>
              <td class="px-6 py-4 text-sm font-mono break-words whitespace-pre-wrap text-text">
                <span v-if="row.cloneItems.length === 0">—</span>
                <div v-for="(it, i) in row.cloneItems" :key="i" :class="itemClass(row, it, row.parentItems)">{{ it }}</div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm">
                <span v-if="!row.gap" class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-success-50 text-success-700 ring-1 ring-inset ring-success-600/20 dark:bg-success-500/10 dark:text-success-400 dark:ring-success-500/20">
                  <CheckIcon class="h-3 w-3 mr-1 flex-shrink-0" />{{ row.note || 'match' }}
                </span>
                <span v-else class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-warning-50 text-warning-700 ring-1 ring-inset ring-warning-600/20 dark:bg-warning-500/10 dark:text-warning-400 dark:ring-warning-500/20">
                  <ExclamationTriangleIcon class="h-3 w-3 mr-1 flex-shrink-0" />{{ row.note || 'gap' }}
                </span>
              </td>
            </tr>
            <tr v-if="sortedRows.length === 0">
              <td colspan="5" class="px-6 py-6 text-center text-sm text-text-secondary italic">
                {{ showOnlyDiffs ? 'No gaps — interfaces are digital twins' : 'No comparable rows' }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <!-- Table Footer (same pattern as /users) -->
      <div v-if="sortedRows.length > 0" class="px-6 py-4 border-t border-border flex items-center justify-between">
        <p class="text-sm text-text-secondary">Showing 1 to {{ sortedRows.length }} of {{ sortedRows.length }} row(s)</p>
      </div>
    </div>

    <div v-else-if="!isLoading && comparedOnce" class="card p-12 text-center">
      <ScaleIcon class="mx-auto h-12 w-12 text-text-secondary opacity-40" />
      <p class="mt-3 text-sm text-text-secondary">No comparable peers found on these interfaces.</p>
    </div>
    <div v-else-if="!isLoading" class="card p-12 text-center">
      <ScaleIcon class="mx-auto h-12 w-12 text-text-secondary opacity-40" />
      <p class="mt-3 text-sm text-text-secondary">Pick a parent and a clone interface, then click Compare.</p>
    </div>

    <!-- Sync confirm dialog -->
    <TransitionRoot :show="syncDialog.open" as="template">
      <Dialog as="div" class="relative z-50" @close="closeSync">
        <TransitionChild as="template" enter="duration-150 ease-out" enter-from="opacity-0" enter-to="opacity-100" leave="duration-100 ease-in" leave-from="opacity-100" leave-to="opacity-0">
          <div class="fixed inset-0 bg-black/40" />
        </TransitionChild>
        <div class="fixed inset-0 flex items-center justify-center p-4">
          <TransitionChild as="template" enter="duration-150 ease-out" enter-from="opacity-0 scale-95" enter-to="opacity-100 scale-100" leave="duration-100 ease-in" leave-from="opacity-100 scale-100" leave-to="opacity-0 scale-95">
            <DialogPanel class="w-full max-w-2xl rounded-lg bg-surface border border-border shadow-xl">
              <div class="p-6">
                <DialogTitle class="text-base font-semibold text-text">{{ dlgDir.structural ? 'Clone peer to missing interface' : 'Sync peer to base' }}</DialogTitle>
                <p class="mt-1 text-sm text-text-secondary">
                  base <span class="font-medium text-text">{{ dlgDir.baseLabel }}</span> → target (overwritten) <span class="font-medium text-text">{{ dlgDir.targetLabel }}</span>
                  · peer <span class="font-medium text-text">{{ syncDialog.action?.label }}</span>
                </p>

                <div v-if="!dlgDir.structural" class="mt-4 max-h-72 overflow-y-auto rounded-md border border-border">
                  <table class="min-w-full divide-y divide-border text-sm">
                    <thead class="bg-surface-secondary">
                      <tr>
                        <th class="px-3 py-2 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Field</th>
                        <th class="px-3 py-2 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Parent</th>
                        <th class="px-3 py-2 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Clone</th>
                      </tr>
                    </thead>
                    <tbody class="divide-y divide-border">
                      <tr v-for="(r, i) in (syncDialog.action?.gapRows || [])" :key="i">
                        <td class="px-3 py-2 font-medium text-text whitespace-nowrap">{{ r.field }}</td>
                        <td class="px-3 py-2 font-mono text-text break-words whitespace-pre-wrap">{{ r.parent }}</td>
                        <td class="px-3 py-2 font-mono text-text break-words whitespace-pre-wrap">{{ r.clone }}</td>
                      </tr>
                    </tbody>
                  </table>
                </div>
                <div v-else class="mt-4 rounded-md border border-border bg-surface-secondary p-4 text-sm text-text">
                  This peer exists only on <span class="font-medium">{{ dlgDir.baseLabel }}</span>.
                  It will be <span class="font-medium">cloned</span> onto
                  <span class="font-medium">{{ dlgDir.targetLabel }}</span> via the clone endpoint.
                </div>

                <p class="mt-4 text-xs text-text-secondary">
                  <template v-if="dlgDir.structural">
                    The peer is created on the target interface with its keys
                    preserved and its IPs re-homed into the target subnet (host
                    identity preserved; on a host-octet collision the next free IP
                    is assigned). This creates a production peer and redeploys the
                    target interface.
                  </template>
                  <template v-else>
                    Network definitions are copied from the base verbatim. The VIP
                    is re-homed into the target interface subnet (host identity
                    preserved — never copied verbatim). The target interface is then
                    regenerated and redeployed (wg/awg syncconf). The server
                    computes the authoritative result. This mutates a production
                    peer.
                  </template>
                </p>

                <div class="mt-6 flex justify-end gap-3">
                  <button type="button" :disabled="syncDialog.busy" @click="closeSync"
                    class="px-4 py-2 rounded-md text-sm font-medium bg-surface-tertiary text-text hover:bg-surface-secondary disabled:opacity-50 transition-colors">
                    Cancel
                  </button>
                  <button type="button" :disabled="syncDialog.busy" @click="confirmSync" :class="[
                    syncDialog.busy ? 'bg-surface-tertiary text-text-secondary cursor-not-allowed' : 'bg-primary-600 hover:bg-primary-700 text-white',
                    'inline-flex items-center px-4 py-2 rounded-md text-sm font-medium transition-colors']">
                    <ArrowPathIcon v-if="syncDialog.busy" class="h-4 w-4 mr-2 animate-spin" />
                    {{ syncDialog.busy ? 'Syncing…' : 'Confirm sync' }}
                  </button>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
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
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import {
  Listbox, ListboxButton, ListboxOptions, ListboxOption,
  Switch,
  Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild,
} from '@headlessui/vue'
import { useToast } from '@/composables/useToast'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import {
  CheckIcon, CheckCircleIcon, ChevronUpDownIcon, ChevronDownIcon, ChevronUpIcon,
  ExclamationTriangleIcon, DocumentMagnifyingGlassIcon, ArrowPathIcon, ScaleIcon,
} from '@heroicons/vue/24/outline'
import { getInterfaces, getInterface } from '@/services/interfacesApi'
import { apiRequest } from '@/config/api'
import { listPeerBypassNetworks, listPeerExcludedNetworks } from '@/services/overlayClientRoutingApi'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const allInterfaces = ref([])
const selectedParentId = ref(null)
const selectedCloneId = ref(null)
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
  syncDialog.value.busy = true
  try {
    if (a.kind === 'pair') {
      // In-place twin sync of an EXISTING peer on both sides.
      const toClone = syncDialog.value.mode === 'toClone'
      const resp = await apiRequest('/api/v1/peers/sync', {
        method: 'POST',
        data: { base_peer_id: toClone ? a.parentId : a.cloneId, target_peer_id: toClone ? a.cloneId : a.parentId },
      })
      const status = resp?.status || resp?.data?.status
      if (status === 'synced') {
        toast.success(`Synced "${a.label}" — ${(resp.plan || resp?.data?.plan || []).length} field(s) aligned`)
        syncDialog.value = { open: false, action: null, mode: 'toClone', busy: false }
        await runCompare()
        return
      }
      if (status === 'already_twin') {
        toast.info(`"${a.label}" is already a digital twin — nothing to sync`)
      } else {
        toast.error(`Sync failed (${status || 'error'}): ${resp?.error || resp?.data?.error || 'unknown'}`)
      }
    } else {
      // Peer exists on one side only → clone it onto the missing
      // interface. clone-move re-homes IPs into the target subnet
      // (host preserved); allow_reassign falls back to next free IP
      // on the rare host-octet collision.
      const resp = await apiRequest('/api/v1/peers/clone-move/execute', {
        method: 'POST',
        data: {
          peer_ids: [a.peerId],
          target_interface_id: a.targetInterfaceId,
          mode: 'clone',
          protocol: 'wireguard',
          allow_reassign: true,
        },
      })
      const r = resp?.data || resp
      const ok = (r?.summary?.success || r?.Summary?.Success || 0) > 0
      if (ok) {
        toast.success(`Cloned "${a.label}" onto ${a.targetLabel}`)
        syncDialog.value = { open: false, action: null, mode: 'toClone', busy: false }
        await runCompare()
        return
      }
      const firstErr = (r?.results || r?.Results || [])[0]
      toast.error(`Clone failed: ${firstErr?.error || firstErr?.Error || 'see server log'}`)
    }
  } catch (err) {
    toast.error(`Sync request failed: ${err.message || err}`)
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

const interfaceOptions = computed(() => allInterfaces.value.map(i => ({
  id: i.id,
  label: `${i.interface_name || i.name} — ${i.agent_id || i.agent_hostname || 'agent ?'} ${i.obfuscation_enabled ? '(AWG)' : i.protocol ? '(' + i.protocol + ')' : ''}`,
})))
const cloneInterfaceOptions = computed(() => interfaceOptions.value.filter(i => i.id !== selectedParentId.value))
const parentLabel = computed(() => interfaceOptions.value.find(i => i.id === selectedParentId.value)?.label || '')
const cloneLabel = computed(() => interfaceOptions.value.find(i => i.id === selectedCloneId.value)?.label || '')
const canCompare = computed(() => !!selectedParentId.value && !!selectedCloneId.value && selectedParentId.value !== selectedCloneId.value)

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
    const result = await getInterfaces()
    allInterfaces.value = Array.isArray(result) ? result : (result?.interfaces || result?.data || [])
  } catch (err) {
    errorMessage.value = `Failed to load interfaces: ${err.message || err}`
  }
  // Deep-link from the overview twin chips: ?parent=<id>&clone=<id>
  const p = Number(route.query.parent), c = Number(route.query.clone)
  if (p && c && p !== c) {
    selectedParentId.value = p
    selectedCloneId.value = c
    runCompare()
  }
})

// ---------- IP / subnet helpers (pure) ----------
const asList = (v) => {
  if (v === null || v === undefined || v === '') return []
  if (Array.isArray(v)) return v.map(x => String(x).trim()).filter(Boolean)
  return String(v).split(',').map(x => x.trim()).filter(Boolean)
}
const stripMask = (ip) => String(ip || '').split('/')[0].trim()
const firstV4 = (v) => { for (const t of asList(v)) { const h = stripMask(t); if (h.includes('.') && !h.includes(':')) return h } return '' }
const firstV6 = (v) => { for (const t of asList(v)) { const h = stripMask(t); if (h.includes(':')) return h } return '' }
const v4Octet = (ip) => ip ? ip.split('.')[3] || '' : ''
const v4Prefix = (ip) => { const p = String(ip || '').split('.'); return p.length === 4 ? `${p[0]}.${p[1]}.${p[2]}.` : '' }
const v6Prefix = (ip) => { const i = String(ip || '').indexOf('::'); if (i >= 0) return ip.slice(0, i + 2); const j = String(ip || '').lastIndexOf(':'); return j >= 0 ? ip.slice(0, j + 1) : '' }
const v6Suffix = (ip) => { const i = String(ip || '').indexOf('::'); return i >= 0 ? ip.slice(i + 2) : (ip || '') }
const ifaceV4 = (addr) => firstV4(addr)
const ifaceV6 = (addr) => firstV6(addr)
const isHostCidr = (cidr) => /\/(32|128)\s*$/.test(String(cidr).trim())
const setEqual = (a, b) => {
  const sa = [...new Set(asList(a).map(s => s.toLowerCase()))].sort()
  const sb = [...new Set(asList(b).map(s => s.toLowerCase()))].sort()
  return sa.length === sb.length && sa.every((x, i) => x === sb[i])
}
const fmt = (v) => { const l = asList(v); return l.length ? l.join('\n') : '—' }
// Per-entry highlight: on a gap row, only the individual entries that are
// absent from the other side are coloured. Entries present on both sides
// (matches) keep the primary text font.
const itemClass = (row, item, otherItems) => {
  if (!row.gap) return ''
  const has = (otherItems || []).some(o => String(o).toLowerCase() === String(item).toLowerCase())
  return has ? '' : 'text-warning-700 dark:text-warning-400 font-semibold'
}
const netStrings = (resp) => {
  const arr = Array.isArray(resp) ? resp : (resp?.data || resp?.networks || resp?.bypass_networks || resp?.excluded_networks || [])
  return (Array.isArray(arr) ? arr : []).map(x =>
    typeof x === 'string' ? x : (x?.network || x?.cidr || x?.destination || x?.network_cidr || '')
  ).map(s => String(s).trim()).filter(Boolean)
}

const vipRow = (peer, label, pVip, cVip, isV6) => {
  const prefix = isV6 ? v6Prefix : v4Prefix
  const host = isV6 ? v6Suffix : v4Octet
  const pIf = isV6 ? ifaceV6(parentIfaceAddr.value) : ifaceV4(parentIfaceAddr.value)
  const cIf = isV6 ? ifaceV6(cloneIfaceAddr.value) : ifaceV4(cloneIfaceAddr.value)
  if (!pVip && !cVip) return null
  let gap = false, note = ''
  if (!pVip || !cVip) {
    gap = true; note = `VIP missing on ${!pVip ? 'parent' : 'clone'} side`
  } else if (host(pVip) !== host(cVip)) {
    gap = true; note = `host ${isV6 ? 'suffix' : 'octet'} differs (parent ${host(pVip) || '?'} / clone ${host(cVip) || '?'})`
  } else {
    const pIn = pIf ? prefix(pVip) === prefix(pIf) : true
    const cIn = cIf ? prefix(cVip) === prefix(cIf) : true
    if (!pIn || !cIn) {
      gap = true
      note = `VIP outside its interface subnet (${[!pIn ? 'parent' : null, !cIn ? 'clone' : null].filter(Boolean).join(' & ')})`
    } else if (prefix(pVip) !== prefix(cVip)) {
      note = 'subnet-shifted (twin OK)'
    } else {
      note = 'match'
    }
  }
  return { peer, field: label, parent: pVip || '—', clone: cVip || '—', parentItems: pVip ? [pVip] : [], cloneItems: cVip ? [cVip] : [], gap, note }
}

const buildRows = (pPeer, cPeer, bypassMap, excludedMap) => {
  const label = pPeer?.peer_name || cPeer?.peer_name
    || (pPeer?.public_key || cPeer?.public_key || '').slice(0, 16) || '(unnamed)'

  if (!pPeer || !cPeer) {
    return [{
      peer: label, field: 'peer presence',
      parent: pPeer ? 'present' : '—', clone: cPeer ? 'present' : '—',
      parentItems: pPeer ? ['present'] : [], cloneItems: cPeer ? ['present'] : [],
      gap: true, note: !pPeer ? 'only in clone' : 'only in parent',
    }]
  }

  const rows = []
  const r4 = vipRow(label, 'VIP (IPv4)', firstV4(pPeer.wg_interface_ip || pPeer.allowed_ips), firstV4(cPeer.wg_interface_ip || cPeer.allowed_ips), false)
  if (r4) rows.push(r4)
  const r6 = vipRow(label, 'VIP (IPv6)', firstV6(pPeer.allowed_ips || pPeer.wg_interface_ip), firstV6(cPeer.allowed_ips || cPeer.wg_interface_ip), true)
  if (r6) rows.push(r6)

  // Routed networks = allowed_ips WITHOUT host entries (/32, /128). The
  // peer's own VIP host is subnet-shifted by design between twins (the
  // two interfaces MUST differ or they'd collide), so it must not count
  // as a gap — only true routed prefixes (/24, /64, …) must match.
  const pRouted = asList(pPeer.allowed_ips).filter(x => !isHostCidr(x))
  const cRouted = asList(cPeer.allowed_ips).filter(x => !isHostCidr(x))
  const rEq = setEqual(pRouted, cRouted)
  rows.push({ peer: label, field: 'AllowedIPs (routed nets)', parent: fmt(pRouted), clone: fmt(cRouted), parentItems: pRouted, cloneItems: cRouted, gap: !rEq, note: rEq ? 'match' : 'routed nets differ' })

  const defs = [
    ['Bypass Networks', netStrings(bypassMap[pPeer.id]), netStrings(bypassMap[cPeer.id])],
    ['Excluded Networks', netStrings(excludedMap[pPeer.id]), netStrings(excludedMap[cPeer.id])],
    ['Networks behind peers', asList(pPeer.peer_networks), asList(cPeer.peer_networks)],
    ['Networks behind server', asList(pPeer.server_networks), asList(cPeer.server_networks)],
    ['client_allowed_ips', asList(pPeer.client_allowed_ips), asList(cPeer.client_allowed_ips)],
  ]
  for (const [field, p, c] of defs) {
    const eq = setEqual(p, c)
    rows.push({ peer: label, field, parent: fmt(p), clone: fmt(c), parentItems: p, cloneItems: c, gap: !eq, note: eq ? 'match' : 'definition differs' })
  }
  return rows
}

const runCompare = async () => {
  if (!canCompare.value) return
  isLoading.value = true
  errorMessage.value = ''
  allRows.value = []
  peerActions.value = []
  try {
    const [pIface, cIface, allPeers] = await Promise.all([
      getInterface(selectedParentId.value),
      getInterface(selectedCloneId.value),
      apiRequest('/api/v1/peers', { method: 'GET' }),
    ])
    const pMeta = pIface?.interface || pIface?.data || pIface || {}
    const cMeta = cIface?.interface || cIface?.data || cIface || {}
    parentIfaceAddr.value = pMeta.address || []
    cloneIfaceAddr.value = cMeta.address || []

    const peersArr = Array.isArray(allPeers) ? allPeers : (allPeers?.data || allPeers?.peers || [])
    const parentPeers = peersArr.filter(p => Number(p.interface_id) === Number(selectedParentId.value))
    const clonePeers = peersArr.filter(p => Number(p.interface_id) === Number(selectedCloneId.value))

    const pairs = []
    const usedClone = new Set()
    for (const pp of parentPeers) {
      let idx = pp.peer_name ? clonePeers.findIndex(c => (c.peer_name || '') === pp.peer_name) : -1
      if (idx === -1 && pp.public_key) idx = clonePeers.findIndex(c => c.public_key === pp.public_key)
      const cp = idx !== -1 ? clonePeers[idx] : null
      if (idx !== -1) usedClone.add(idx)
      pairs.push([pp, cp])
    }
    clonePeers.forEach((cp, i) => { if (!usedClone.has(i)) pairs.push([null, cp]) })

    structural.value = {
      peerPairs: pairs.filter(([p, c]) => p && c).length,
      onlyParent: pairs.filter(([p, c]) => p && !c).length,
      onlyClone: pairs.filter(([p, c]) => !p && c).length,
    }

    const ids = new Set()
    pairs.forEach(([pp, cp]) => { if (pp) ids.add(pp.id); if (cp) ids.add(cp.id) })
    const bypassMap = {}, excludedMap = {}
    await Promise.all([...ids].flatMap(id => [
      listPeerBypassNetworks(id, 'bypass').then(r => { bypassMap[id] = r }).catch(() => { bypassMap[id] = [] }),
      listPeerExcludedNetworks(id).then(r => { excludedMap[id] = r }).catch(() => { excludedMap[id] = [] }),
    ]))

    const collected = []
    const actions = []
    for (const [pp, cp] of pairs) {
      const rows = buildRows(pp, cp, bypassMap, excludedMap)
      collected.push(...rows)
      // Only matched pairs (both sides present) are syncable — the
      // endpoint updates an EXISTING target peer in place.
      const label = rows[0]?.peer || pp?.peer_name || cp?.peer_name || `peer ${pp?.id || cp?.id}`
      if (pp && cp) {
        // Matched pair → in-place sync (/api/v1/peers/sync).
        const gapRows = rows.filter(r => r.gap)
        actions.push({ kind: 'pair', label, parentId: pp.id, cloneId: cp.id, gapCount: gapRows.length, gapRows })
      } else if (pp && !cp) {
        // Only on parent → clone it onto the CLONE interface
        // (/api/v1/peers/clone-move/execute, re-homes IPs into target subnet).
        actions.push({
          kind: 'onlyParent', label, peerId: pp.id,
          targetInterfaceId: selectedCloneId.value, targetLabel: cloneLabel.value, srcLabel: parentLabel.value,
          gapCount: 1, gapRows: rows,
        })
      } else if (!pp && cp) {
        // Only on clone → clone it onto the PARENT interface.
        actions.push({
          kind: 'onlyClone', label, peerId: cp.id,
          targetInterfaceId: selectedParentId.value, targetLabel: parentLabel.value, srcLabel: cloneLabel.value,
          gapCount: 1, gapRows: rows,
        })
      }
    }
    allRows.value = collected
    peerActions.value = actions
  } catch (err) {
    errorMessage.value = `Failed to compare: ${err.message || err}`
  } finally {
    comparedOnce.value = true
    isLoading.value = false
  }
}

// Marry the two compared interfaces: parent = source, clone becomes a
// managed read-only mirror. Records the link retroactively (no clone).
const linkAsTwin = async () => {
  if (!canCompare.value) return
  const src = allInterfaces.value.find(i => i.id === selectedParentId.value)
  const protocol = (src && src.protocol) || 'wireguard'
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
      errorMessage.value = resp?.message || resp?.data?.message || 'Linking failed'
      return
    }
    toast.success(`Linked as digital twin${marryAutosync.value ? ' (autosync on)' : ''} — clone is now a managed mirror`)
  } catch (err) {
    errorMessage.value = `Link request failed: ${err.message || err}`
  } finally {
    marryBusy.value = false
  }
  await refreshTwinStatus()
}

// --- Existing-twin lifecycle: unlink + live autosync toggle ---
const existingTwin = ref(null) // { linked, autosync, source_interface_id, twin_id, protocol } | null
const twinBusy = ref(false)

const pairProtocol = () =>
  allInterfaces.value.find(i => i.id === selectedCloneId.value)?.protocol ||
  allInterfaces.value.find(i => i.id === selectedParentId.value)?.protocol ||
  'wireguard'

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
    toast.success(`Autosync ${val ? 'enabled' : 'disabled'} for this twin`)
  } catch (e) {
    toast.error(e?.message || 'Failed to change autosync')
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
    toast.success('Twin unlinked — clone released and kept intact')
    existingTwin.value = null
  } catch (e) {
    toast.error(e?.message || 'Failed to unlink twin')
  } finally {
    twinBusy.value = false
  }
}

watch([selectedCloneId, selectedParentId], refreshTwinStatus)
onMounted(refreshTwinStatus)
</script>

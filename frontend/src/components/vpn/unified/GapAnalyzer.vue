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

    <!-- Non-WireGuard twins: manual sync is WireGuard-only. IPSec/OpenVPN
         twins are kept aligned by the backend twin autosync. -->
    <div v-if="comparedOnce && !isLoading && !isWireguardPair && verdict.gaps > 0"
      class="card p-4 flex items-start gap-3 bg-primary-50 ring-1 ring-inset ring-primary-600/20 dark:bg-primary-900/20 dark:ring-primary-500/20">
      <ArrowPathIcon class="h-5 w-5 flex-shrink-0 text-primary-700 dark:text-primary-300 mt-0.5" />
      <p class="text-sm text-text">
        Manual per-peer sync is available for WireGuard only. These
        {{ selectedProtocol === 'ipsec' ? 'IPSec' : 'OpenVPN' }} interfaces are
        kept in sync automatically by twin autosync when linked — enable
        Autosync below (or link them as a digital twin) to align the gaps.
      </p>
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
import { getInterface } from '@/services/interfacesApi'
import { apiRequest } from '@/config/api'
import { listInterfaces } from '@/services/unifiedVpnApi'
import { listPeerBypassNetworks, listPeerExcludedNetworks } from '@/services/overlayClientRoutingApi'
import { listIPSecBypassNetworks } from '@/services/ipsecApi'
import {
  buildRows as buildRowsLogic,
  matchEntities,
  getProtocolSpec,
  normalizeProtocol,
  firstV4,
  firstV6,
} from './gapAnalyzer.logic'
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
  protocol: normalizeProtocol(i.protocol),
  label: `${i.interface_name || i.name} — ${i.agent_id || i.agent_hostname || 'agent ?'} ${i.obfuscation_enabled ? '(AWG)' : i.protocol ? '(' + i.protocol + ')' : ''}`,
})))
// A twin pair is always same-protocol: once a parent is chosen, only
// same-protocol interfaces are offered as the clone.
const cloneInterfaceOptions = computed(() => {
  const parentProto = interfaceOptions.value.find(i => i.id === selectedParentId.value)?.protocol
  return interfaceOptions.value.filter(i =>
    i.id !== selectedParentId.value && (!parentProto || i.protocol === parentProto))
})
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
    // Unified list: all three protocols, each carrying a `protocol` field.
    const result = await listInterfaces({ page_size: 100 })
    allInterfaces.value = Array.isArray(result)
      ? result
      : (result?.interfaces || result?.data?.interfaces || result?.data || [])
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
  normalizeProtocol(allInterfaces.value.find(i => i.id === selectedParentId.value)?.protocol)
)
const isWireguardPair = computed(() => selectedProtocol.value === 'wireguard')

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
  const iface = allInterfaces.value.find(i => i.id === ifaceId)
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
// agnostic overlay routing endpoint (client type auto-detected server-side);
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
    listPeerBypassNetworks(id, 'bypass').then(r => { bypassMap[id] = r }).catch(() => { bypassMap[id] = [] }),
    listPeerExcludedNetworks(id).then(r => { excludedMap[id] = r }).catch(() => { excludedMap[id] = [] }),
  ]))
  return { bypassMap, excludedMap }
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

    // 3. Fetch bypass/excluded networks for every involved entity id.
    const ids = new Set()
    pairs.forEach(([pp, cp]) => { if (pp) ids.add(spec.idOf(pp)); if (cp) ids.add(spec.idOf(cp)) })
    const { bypassMap, excludedMap } = await fetchBypassExcluded(protocol, ids)

    const ctx = { parentIfaceAddr: parentIfaceAddr.value, cloneIfaceAddr: cloneIfaceAddr.value }
    const collected = []
    const actions = []
    for (const [pp, cp] of pairs) {
      const rows = buildRowsLogic(spec, ctx, pp, cp, bypassMap, excludedMap)
      collected.push(...rows)
      // Manual sync actions are WireGuard-only (the /api/v1/peers/sync and
      // clone-move endpoints are WG-specific). IPSec/OpenVPN twins are kept
      // aligned by the backend twin autosync, so we emit no sync actions
      // for them and the template shows an inline note instead.
      if (!isWireguardPair.value) continue
      const label = rows[0]?.peer || spec.label(pp || cp)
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
  const protocol = normalizeProtocol(src && src.protocol)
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
  normalizeProtocol(
    allInterfaces.value.find(i => i.id === selectedCloneId.value)?.protocol ||
    allInterfaces.value.find(i => i.id === selectedParentId.value)?.protocol
  )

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

// When the parent changes, drop a clone selection whose protocol no longer
// matches (a twin pair must be same-protocol).
watch(selectedParentId, () => {
  if (!selectedCloneId.value) return
  const stillValid = cloneInterfaceOptions.value.some(i => i.id === selectedCloneId.value)
  if (!stillValid) selectedCloneId.value = null
})

watch([selectedCloneId, selectedParentId], refreshTwinStatus)
onMounted(refreshTwinStatus)
</script>

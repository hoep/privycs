<template>
  <!--
    Digital-twin pair connector. The pill reads parent  ∞  clone
    left-to-right: the source interface on the left, the managed clone
    on the right, the infinity glyph between them as the twin marker.
    The CURRENT interface's own side is bold, the counterpart dimmed —
    so the same pill on the source row and on the clone row instantly
    shows which half you are looking at. A 1:N source collapses the
    right side to an "N clones" count; the menu then lists each clone.
  -->
  <Menu as="span" class="relative inline-block max-w-full align-middle">
    <MenuButton
      :title="pillTitle"
      class="inline-flex max-w-full items-center gap-1 rounded-full border border-primary-600/20 bg-primary-50 px-2 py-0.5 text-xs font-medium transition-colors hover:bg-[rgba(0,205,171,0.12)] dark:border-primary-400/25 dark:bg-primary-900/20 hover:bg-[rgba(0,205,171,0.12)]"
    >
      <span
        :title="leftLabel"
        :class="['min-w-0 max-w-[7rem] truncate', leftBold ? 'font-semibold text-text' : 'text-text-secondary']"
      >{{ leftLabel }}</span>
      <span class="relative mx-0.5 inline-flex flex-shrink-0 items-center justify-center">
        <span class="text-sm font-bold leading-none text-primary-600 dark:text-primary-400">&#8734;</span>
        <span
          class="absolute -right-1 -top-0.5 h-1.5 w-1.5 rounded-full ring-2 ring-primary-50 dark:ring-primary-900/20"
          :class="autosyncActive ? 'bg-success-500' : 'bg-text-tertiary/50'"
          :title="autosyncActive ? 'autosync on' : 'autosync off'"
        />
      </span>
      <span
        :title="rightLabel"
        :class="['min-w-0 max-w-[7rem] truncate', rightBold ? 'font-semibold text-text' : 'text-text-secondary']"
      >{{ rightLabel }}</span>
    </MenuButton>
    <Teleport to="body"><transition
      enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100"
      leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95"
    >
      <MenuItems v-float-menu="'left'" class="w-72 origin-top-left divide-y divide-border rounded-md border border-border bg-surface shadow-lg focus:outline-none">
        <!-- Relationship summary -->
        <div class="px-3.5 py-2.5">
          <p class="text-sm font-semibold text-text">{{ headerTitle }}</p>
          <p class="mt-0.5 text-xs leading-snug text-text-secondary">{{ headerSubtitle }}</p>
        </div>
        <!-- One action group per counterpart (1:1 -> a single group) -->
        <div v-for="cp in link.counterparts" :key="cp.twinId" class="py-1">
          <div v-if="multi" class="flex items-center gap-1.5 px-3.5 pb-1 pt-1.5">
            <span class="min-w-0 flex-1 truncate text-sm font-semibold text-text" :title="cp.interfaceName">
              {{ displayName(cp) }}
            </span>
            <span class="inline-flex flex-shrink-0 items-center gap-1 text-xs text-text-secondary">
              <span class="h-1.5 w-1.5 rounded-full" :class="cp.autosync ? 'bg-success-500' : 'bg-text-tertiary/50'" />
              {{ cp.autosync ? 'sync on' : 'sync off' }}
            </span>
          </div>
          <MenuItem v-slot="{ active }">
            <button
              type="button" @click="emitOpen(cp)"
              :class="[active ? 'bg-surface-tertiary' : '', 'flex w-full items-center px-3.5 py-2.5 text-base text-text']"
            >
              <ArrowsRightLeftIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
              Open Gap Analyzer
            </button>
          </MenuItem>
          <MenuItem v-slot="{ active }">
            <button
              type="button" @click="emitToggle(cp)"
              :class="[active ? 'bg-surface-tertiary' : '', 'flex w-full items-center px-3.5 py-2.5 text-base text-text']"
            >
              <BoltIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
              {{ cp.autosync ? 'Disable autosync' : 'Enable autosync' }}
            </button>
          </MenuItem>
          <MenuItem v-slot="{ active }">
            <button
              type="button" @click="emitUnlink(cp)"
              :class="[active ? 'bg-error-50 dark:bg-error-900/20' : '', 'flex w-full items-center px-3.5 py-2.5 text-base text-error-700 dark:text-error-300']"
            >
              <LinkSlashIcon class="mr-3 size-5" />
              Unlink twin (keep clone)
            </button>
          </MenuItem>
        </div>
      </MenuItems>
    </transition></Teleport>
  </Menu>
</template>

<script setup>
import { tr } from '@/i18n'
import { computed } from 'vue'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import { ArrowsRightLeftIcon, BoltIcon, LinkSlashIcon } from '@heroicons/vue/24/outline'

// link is the resolved descriptor from useTwinLinks().twinFor():
//   { role: 'source'|'clone', protocol, selfId, selfName,
//     counterparts: [{ interfaceId, interfaceName, autosync, twinId, lastSyncStatus }] }
const props = defineProps({ link: { type: Object, required: true } })
const emit = defineEmits(['open', 'toggle-autosync', 'unlink'])

const isClone = computed(() => props.link.role === 'clone')
const multi = computed(() => props.link.counterparts.length > 1)

const displayName = (cp) => cp.interfaceName || tr('interface #{0}', [cp.interfaceId])
const selfLabel = computed(() => props.link.selfName || tr('interface #{0}', [props.link.selfId]))
const counterpartLabel = computed(() => {
  const cps = props.link.counterparts
  if (cps.length === 1) return displayName(cps[0])
  return tr('{0} clones', [cps.length])
})

// Pair pill reads parent (source) on the left, clone on the right.
const leftLabel = computed(() => (isClone.value ? counterpartLabel.value : selfLabel.value))
const rightLabel = computed(() => (isClone.value ? selfLabel.value : counterpartLabel.value))
const leftBold = computed(() => !isClone.value) // source occupies the left side
const rightBold = computed(() => isClone.value) // clone occupies the right side

// Green only when every counterpart syncs; the menu carries per-clone truth.
const autosyncActive = computed(
  () => props.link.counterparts.length > 0 && props.link.counterparts.every((c) => c.autosync)
)

const headerTitle = computed(() => (isClone.value ? tr('Managed twin clone') : tr('Twin source')))
const headerSubtitle = computed(() => {
  if (isClone.value) return tr('Read-only mirror of {0} — edit the source', [counterpartLabel.value])
  return multi.value
    ? tr('Source of {0} managed clones', [props.link.counterparts.length])
    : tr('Mirrored by {0}', [counterpartLabel.value])
})
const pillTitle = computed(() =>
  isClone.value
    ? tr('Digital twin — this interface mirrors {0}', [counterpartLabel.value])
    : tr('Digital twin — mirrored by {0}', [counterpartLabel.value])
)

// Resolve the parent/clone interface ids for a given counterpart row.
// Every twin API call is keyed by the clone interface id.
function pairFor(cp) {
  return isClone.value
    ? { parentId: cp.interfaceId, cloneId: props.link.selfId }
    : { parentId: props.link.selfId, cloneId: cp.interfaceId }
}
function emitOpen(cp) {
  emit('open', { protocol: props.link.protocol, ...pairFor(cp) })
}
function emitToggle(cp) {
  emit('toggle-autosync', { protocol: props.link.protocol, cloneId: pairFor(cp).cloneId, next: !cp.autosync })
}
function emitUnlink(cp) {
  emit('unlink', { protocol: props.link.protocol, cloneId: pairFor(cp).cloneId })
}
</script>

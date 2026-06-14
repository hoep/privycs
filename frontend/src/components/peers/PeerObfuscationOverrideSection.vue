<template>
  <!--
    Per-peer Jc/Jmin/Jmax override for AmneziaWG-enabled interfaces.
    Render ONLY when parent interface has obfuscation_enabled=true.

    Two-way binding:
      <PeerObfuscationOverrideSection v-model="form.obfuscation_overrides" :parent-defaults="parentInterface.obfuscation_config" />

    modelValue: { jc?: number, jmin?: number, jmax?: number } | null
      - null            → peer inherits parent interface unchanged
      - empty object {} → also treated as inherit (NULL in DB)
      - { jc: 12 }      → override only Jc, Jmin/Jmax stay parent values

    Per AmneziaWG spec only Jc/Jmin/Jmax can vary per peer. H/S/I are
    tunnel-wide and the gateway's UnmarshalJSON rejects any other key
    at decode time.

    Conventions:
      - Headless UI Disclosure (collapsed by default)
      - Theme tokens only
  -->
  <Disclosure v-slot="{ open }">
    <DisclosureButton class="flex w-full items-center justify-between rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-left text-sm font-medium text-text hover:border-[var(--line-teal)]">
      <span class="flex items-center gap-2">
        <ShieldExclamationIcon class="h-4 w-4 text-warning-600" aria-hidden="true" />
        Override Junk Settings (Mobile-Roaming)
        <span v-if="hasActiveOverride" class="rounded-full bg-warning-100 px-1.5 py-0.5 text-[10px] font-medium text-warning-800">
          Custom Junk
        </span>
      </span>
      <ChevronUpIcon :class="[open ? 'rotate-180 transform' : '', 'h-4 w-4 text-text-secondary']" />
    </DisclosureButton>
    <DisclosurePanel class="mt-2 rounded-[10px] border border-[var(--line-2)] bg-[rgba(127,127,127,0.06)] p-3">
      <p class="text-xs text-text-secondary mb-3">
        Per AmneziaWG specification, only <code class="font-mono">Jc</code>/<code class="font-mono">Jmin</code>/<code class="font-mono">Jmax</code>
        can vary per peer. Useful when this peer roams between networks
        with different DPI environments (e.g. home WiFi vs. cellular vs.
        censored hotel WiFi). Leave a field blank to inherit the parent
        interface default.
      </p>
      <div class="grid grid-cols-3 gap-3">
        <label class="block">
          <span class="block text-xs font-medium text-text-secondary">Jc</span>
          <input
            type="number"
            min="0"
            max="128"
            :value="local.jc ?? ''"
            :placeholder="parentPlaceholder('jc')"
            @input="updateField('jc', $event.target.value)"
            class="mt-1 block w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] text-sm text-text px-3 py-2 focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)] [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
          />
          <span class="block mt-0.5 text-[10px] text-text-secondary">Count (0–128)</span>
        </label>
        <label class="block">
          <span class="block text-xs font-medium text-text-secondary">Jmin</span>
          <input
            type="number"
            min="0"
            max="1280"
            :value="local.jmin ?? ''"
            :placeholder="parentPlaceholder('jmin')"
            @input="updateField('jmin', $event.target.value)"
            class="mt-1 block w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] text-sm text-text px-3 py-2 focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)] [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
          />
          <span class="block mt-0.5 text-[10px] text-text-secondary">Bytes (0–1280)</span>
        </label>
        <label class="block">
          <span class="block text-xs font-medium text-text-secondary">Jmax</span>
          <input
            type="number"
            min="0"
            max="1280"
            :value="local.jmax ?? ''"
            :placeholder="parentPlaceholder('jmax')"
            @input="updateField('jmax', $event.target.value)"
            class="mt-1 block w-full rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] text-sm text-text px-3 py-2 focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)] [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
          />
          <span class="block mt-0.5 text-[10px] text-text-secondary">Bytes (0–1280)</span>
        </label>
      </div>
      <p class="mt-3 text-[10px] text-text-secondary">
        Other AWG fields (H1-H4, S1-S4, I1-I5) are tunnel-wide and cannot
        be overridden per peer.
      </p>
      <div class="mt-2 flex justify-end">
        <button
          type="button"
          class="text-xs text-text-secondary hover:text-text underline disabled:opacity-50"
          :disabled="!hasActiveOverride"
          @click="clearAll"
        >
          Reset to inherit
        </button>
      </div>
    </DisclosurePanel>
  </Disclosure>
</template>

<script setup>
import { computed, reactive, watch } from 'vue'
import { Disclosure, DisclosureButton, DisclosurePanel } from '@headlessui/vue'
import { ShieldExclamationIcon, ChevronUpIcon } from '@heroicons/vue/24/outline'

const props = defineProps({
  modelValue: {
    // null | {} | { jc?, jmin?, jmax? }
    type: Object,
    default: null,
  },
  parentDefaults: {
    // The parent interface's obfuscation_config (read-only here),
    // used to render placeholder hints like "inherit (16)".
    type: Object,
    default: () => ({}),
  },
})

const emit = defineEmits(['update:modelValue'])

// Local mutable copy. Null/undefined → empty (all-inherit).
const local = reactive({
  jc: props.modelValue?.jc ?? null,
  jmin: props.modelValue?.jmin ?? null,
  jmax: props.modelValue?.jmax ?? null,
})

watch(
  () => props.modelValue,
  (mv) => {
    local.jc = mv?.jc ?? null
    local.jmin = mv?.jmin ?? null
    local.jmax = mv?.jmax ?? null
  },
  { deep: true },
)

const hasActiveOverride = computed(
  () => local.jc !== null || local.jmin !== null || local.jmax !== null,
)

function parentPlaceholder(field) {
  const v = props.parentDefaults?.[field]
  if (v === undefined || v === null) return ''
  return `inherit (${v})`
}

function updateField(field, raw) {
  // Empty string → null (clear override → inherit parent)
  // Any number → numeric value
  if (raw === '' || raw === null || raw === undefined) {
    local[field] = null
  } else {
    const n = Number(raw)
    local[field] = Number.isNaN(n) ? null : n
  }
  emitChange()
}

function clearAll() {
  local.jc = null
  local.jmin = null
  local.jmax = null
  emitChange()
}

function emitChange() {
  // If none of the three fields is set, emit null so the server stores
  // SQL NULL (the inherit-from-interface sentinel) instead of an empty
  // JSON object that the gateway would still treat as inherit but is
  // less clean.
  if (!hasActiveOverride.value) {
    emit('update:modelValue', null)
    return
  }
  const out = {}
  if (local.jc !== null) out.jc = local.jc
  if (local.jmin !== null) out.jmin = local.jmin
  if (local.jmax !== null) out.jmax = local.jmax
  emit('update:modelValue', out)
}
</script>

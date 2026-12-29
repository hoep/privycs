<template>
  <!--
    AmneziaWG (DPI-bypass) obfuscation form section. Drop into any WG
    interface create/edit form. Two-way binding via v-model:
      <ObfuscationSection v-model="form.obfuscation" :awg-capable="agent.awg_capable" />
    form.obfuscation shape:
      {
        obfuscation_enabled: bool,
        obfuscation_config: { jc, jmin, jmax, s1..s4, h1..h4, i1..i5 } | null
      }

    Conventions:
      - Headless UI: Switch, Disclosure
      - Theme tokens only (bg-primary-*, bg-surface-*, text-content-*, etc.)
      - No hardcoded color classes — Dark/Light/Skin switch must work automatically
  -->
  <div class="space-y-4">
    <div class="flex items-start justify-between gap-4 rounded-lg border border-border bg-surface p-4">
      <div class="flex-1">
        <div class="flex items-center gap-2">
          <AmneziaWGIcon size-class="h-5 w-5" />
          <span class="text-sm font-semibold text-text">DPI Bypass Mode (AmneziaWG)</span>
        </div>
        <p class="mt-1 text-xs text-text-secondary">
          Disguises VPN traffic to evade Deep Packet Inspection. Required in
          censored networks. Both server and clients must support AmneziaWG.
        </p>
        <p v-if="!awgCapable" class="mt-1 text-xs text-warning-700">
          AmneziaWG kernel module not available on this agent. Run
          <code class="rounded bg-surface-tertiary px-1 py-0.5 font-mono text-xs">scripts/install_amneziawg.sh</code>
          on the host first.
        </p>
      </div>
      <Switch
        v-model="enabled"
        :disabled="!awgCapable"
        :class="[
          enabled ? 'bg-primary-600' : 'bg-[rgba(127,127,127,0.35)]',
          'relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50',
        ]"
      >
        <span class="sr-only">Enable obfuscation</span>
        <span
          aria-hidden="true"
          :class="[
            enabled ? 'translate-x-5' : 'translate-x-0',
            'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out',
          ]"
        />
      </Switch>
    </div>

    <!-- Advanced Panel — visible only when toggle is on -->
    <div v-if="enabled" class="rounded-lg border border-border bg-surface-secondary p-4 space-y-4">
      <div class="flex items-center justify-between gap-2 flex-wrap">
        <h4 class="text-sm font-semibold text-text">Obfuscation Parameters</h4>
        <div class="flex items-center gap-2">
          <AppTooltip text="Standard values for ISP-level blocking. Low bandwidth overhead. Jc=7, Jmin=16, Jmax=80, no mimicry.">
          <button
            type="button"
            :disabled="!!loadingRecommended"
            class="inline-flex items-center gap-1.5 rounded-md bg-primary-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
           
            @click="loadRecommended('default')"
          >
            <SparklesIcon class="h-3.5 w-3.5" aria-hidden="true" />
            {{ loadingRecommended === 'default' ? 'Generating…' : 'Generate Recommended' }}
          </button>
          </AppTooltip>
          <AppTooltip text="Aggressive profile for active-DPI environments (Russia TSPU, China GFW, Iran). Heavier junk burst + TLS Client Hello mimicry on first packet. Higher bandwidth overhead.">
          <button
            type="button"
            :disabled="!!loadingRecommended"
            class="inline-flex items-center gap-1.5 rounded-md bg-warning-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-warning-700 focus:outline-none focus:ring-2 focus:ring-warning-500 disabled:opacity-50 disabled:cursor-not-allowed"
           
            @click="loadRecommended('aggressive')"
          >
            <SparklesIcon class="h-3.5 w-3.5" aria-hidden="true" />
            {{ loadingRecommended === 'aggressive' ? 'Generating…' : 'Aggressive (DPI)' }}
          </button>
          </AppTooltip>
        </div>
      </div>

      <!-- Junk Traffic group -->
      <div>
        <h5 class="text-xs font-semibold uppercase tracking-wide text-text-secondary mb-2">Junk Traffic</h5>
        <div class="grid grid-cols-3 gap-3">
          <NumericField v-model.number="cfg.jc" label="Jc" :min="0" :max="128" hint="Count (0–128)" />
          <NumericField v-model.number="cfg.jmin" label="Jmin" :min="0" :max="1280" hint="Bytes (0–1280)" />
          <NumericField v-model.number="cfg.jmax" label="Jmax" :min="0" :max="1280" hint="Bytes (0–1280)" />
        </div>
        <p v-if="jmaxLessThanJmin" class="mt-1 text-xs text-error-600">
          Jmax must be ≥ Jmin.
        </p>
      </div>

      <!-- Padding group -->
      <div>
        <h5 class="text-xs font-semibold uppercase tracking-wide text-text-secondary mb-2">Padding</h5>
        <div class="grid grid-cols-4 gap-3">
          <NumericField v-model.number="cfg.s1" label="S1" :min="0" :max="64" hint="Init (0–64)" />
          <NumericField v-model.number="cfg.s2" label="S2" :min="0" :max="64" hint="Resp (0–64)" />
          <NumericField v-model.number="cfg.s3" label="S3" :min="0" :max="64" hint="Cookie (0–64)" />
          <NumericField v-model.number="cfg.s4" label="S4" :min="0" :max="32" hint="Data (0–32)" />
        </div>
      </div>

      <!-- Headers + Mimicry groups — collapsed by default -->
      <Disclosure v-slot="{ open: discOpen }">
        <DisclosureButton class="flex w-full items-center justify-between rounded-md bg-surface px-3 py-2 text-left text-sm font-medium text-text hover:bg-surface-tertiary">
          <span>Advanced (Headers H1-H4, Mimicry I1-I5)</span>
          <ChevronUpIcon :class="[discOpen ? 'rotate-180 transform' : '', 'h-4 w-4 text-text-secondary']" />
        </DisclosureButton>
        <DisclosurePanel class="mt-3 space-y-4 px-1">
          <div>
            <h5 class="text-xs font-semibold uppercase tracking-wide text-text-secondary mb-2">Dynamic Magic Headers</h5>
            <div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
              <NumericField v-model.number="cfg.h1" label="H1" :min="0" :max="4294967295" hint="uint32" />
              <NumericField v-model.number="cfg.h2" label="H2" :min="0" :max="4294967295" hint="uint32" />
              <NumericField v-model.number="cfg.h3" label="H3" :min="0" :max="4294967295" hint="uint32" />
              <NumericField v-model.number="cfg.h4" label="H4" :min="0" :max="4294967295" hint="uint32" />
            </div>
          </div>
          <div>
            <h5 class="text-xs font-semibold uppercase tracking-wide text-text-secondary mb-2">Mimicry Packets (Hex Blobs, optional)</h5>
            <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <TextField v-model="cfg.i1" label="I1" placeholder="hex bytes" />
              <TextField v-model="cfg.i2" label="I2" placeholder="hex bytes" />
              <TextField v-model="cfg.i3" label="I3" placeholder="hex bytes" />
              <TextField v-model="cfg.i4" label="I4" placeholder="hex bytes" />
              <TextField v-model="cfg.i5" label="I5" placeholder="hex bytes" />
            </div>
          </div>
        </DisclosurePanel>
      </Disclosure>

      <!-- Live Preview -->
      <div>
        <h5 class="text-xs font-semibold uppercase tracking-wide text-text-secondary mb-2">Preview ([Interface] fields)</h5>
        <pre class="overflow-x-auto rounded-md border border-border bg-surface px-3 py-2 font-mono text-xs text-text">{{ previewText || '# (no obfuscation fields would be emitted)' }}</pre>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, defineComponent, h, reactive, ref, watch } from 'vue'
import {
  Switch,
  Disclosure,
  DisclosureButton,
  DisclosurePanel,
} from '@headlessui/vue'
import {
  SparklesIcon,
  ChevronUpIcon,
} from '@heroicons/vue/24/outline'
import AmneziaWGIcon from '@/components/ui/AmneziaWGIcon.vue'
import { getRecommendedObfuscation } from '@/services/interfacesApi'
import AppTooltip from '@/components/ui/AppTooltip.vue'

// Tiny inline field components. Wrapped in defineComponent + render
// function (h) because:
//   1. The Vue 3 production build ships WITHOUT the template-compiler,
//      so the `template: \`...\`` form here used to silently render
//      nothing in the deployed bundle (works in dev, breaks in prod).
//   2. <script setup> auto-resolves component references in the template
//      against the binding's IDENTITY — defineComponent makes that
//      explicit and forwards a proper component object so the compile-
//      time bindings hook attaches without a "Failed to resolve component"
//      warning. The previous bare-const-object form depended on Vue's
//      best-effort fallback which works in dev but skips in prod builds.
// Both side-effects produced the same user-visible symptom: the headers
// (Junk Traffic, Padding, Dynamic Magic Headers, Mimicry Packets) showed
// up but no input fields underneath, because the unresolved <NumericField/>
// / <TextField/> tags were left as unknown HTML elements.
const NumericField = defineComponent({
  props: ['modelValue', 'label', 'min', 'max', 'hint'],
  emits: ['update:modelValue'],
  setup(props, { emit }) {
    return () =>
      h('label', { class: 'block' }, [
        h('span', { class: 'block text-xs font-medium text-text-secondary' }, props.label),
        h('input', {
          type: 'number',
          min: props.min,
          max: props.max,
          value: props.modelValue,
          onInput: (e) => emit('update:modelValue', e.target.value === '' ? 0 : Number(e.target.value)),
          class: 'mt-1 block w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm px-2 py-1.5',
        }),
        props.hint
          ? h('span', { class: 'block mt-0.5 text-[10px] text-text-secondary' }, props.hint)
          : null,
      ])
  },
})

const TextField = defineComponent({
  props: ['modelValue', 'label', 'placeholder'],
  emits: ['update:modelValue'],
  setup(props, { emit }) {
    return () =>
      h('label', { class: 'block' }, [
        h('span', { class: 'block text-xs font-medium text-text-secondary' }, props.label),
        h('input', {
          type: 'text',
          value: props.modelValue,
          placeholder: props.placeholder,
          onInput: (e) => emit('update:modelValue', e.target.value),
          class: 'mt-1 block w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm px-2 py-1.5 font-mono text-xs',
        }),
      ])
  },
})

const props = defineProps({
  // {
  //   obfuscation_enabled: bool,
  //   obfuscation_config: { jc, jmin, jmax, s1..s4, h1..h4, i1..i5 } | null
  // }
  modelValue: {
    type: Object,
    default: () => ({ obfuscation_enabled: false, obfuscation_config: null }),
  },
  awgCapable: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['update:modelValue'])

// Local reactive copy so individual NumericField bindings work cleanly.
// Initialised either from the incoming modelValue.obfuscation_config or
// to a zeroed shape so the inputs always have numeric defaults.
const defaultCfg = () => ({
  jc: 0, jmin: 0, jmax: 0,
  s1: 0, s2: 0, s3: 0, s4: 0,
  h1: 0, h2: 0, h3: 0, h4: 0,
  i1: '', i2: '', i3: '', i4: '', i5: '',
})

const enabled = ref(props.modelValue?.obfuscation_enabled || false)
const cfg = reactive({
  ...defaultCfg(),
  ...(props.modelValue?.obfuscation_config || {}),
})
const loadingRecommended = ref(false)

// Watch-emit loop guard.
//
// Prior implementation had a feedback loop: the prop→local watch (below)
// mutated `cfg` via Object.assign, which fired the local→emit watch, which
// pushed the same values back to the parent, which re-fired the prop
// watch, etc. Generate Recommended in particular caused this loop because
// Object.assign batches many field mutations in quick succession,
// producing cascading watch invocations that the browser eventually gave
// up on ("Cannot read properties of undefined" or full-tab crash).
//
// Two-layer break:
//  (1) `syncingFromProps` flag — set true while the prop watcher mutates
//      local state; the emit watch checks it and skips.
//  (2) Equality short-circuit on the emit payload — even if the flag
//      didn't catch every race, identical payloads never get emitted.
let syncingFromProps = false
let lastEmittedSig = ''

// Sync incoming modelValue on prop change (e.g. when an edit-view loads
// existing data after mount).
watch(
  () => props.modelValue,
  (mv) => {
    syncingFromProps = true
    enabled.value = mv?.obfuscation_enabled || false
    Object.assign(cfg, defaultCfg(), mv?.obfuscation_config || {})
    // Release flag after the next micro-task so the chained watchers
    // queued by the assignments above all see syncingFromProps=true.
    Promise.resolve().then(() => {
      syncingFromProps = false
    })
  },
  { deep: true },
)

// Emit on any local change. We do NOT send obfuscation_config when the
// toggle is off — DB stores NULL and the server resets the column.
watch(
  [enabled, cfg],
  () => {
    if (syncingFromProps) return
    const payload = {
      obfuscation_enabled: enabled.value,
      obfuscation_config: enabled.value ? { ...cfg } : null,
    }
    // Equality short-circuit. JSON.stringify is cheap for this small
    // object and avoids dependency on deep-equal libraries.
    const sig = JSON.stringify(payload)
    if (sig === lastEmittedSig) return
    lastEmittedSig = sig
    emit('update:modelValue', payload)
  },
  { deep: true },
)

// Validation helper visible in template.
const jmaxLessThanJmin = computed(
  () => cfg.jmax > 0 && cfg.jmin > 0 && cfg.jmax < cfg.jmin,
)

// Live preview — mirrors the order RenderInterfaceFields uses on the
// backend, with the same "skip if zero/empty" logic. Lets the operator
// see exactly what will end up in the [Interface] block.
const previewText = computed(() => {
  if (!enabled.value) return ''
  const lines = []
  if (cfg.jc > 0) lines.push(`Jc = ${cfg.jc}`)
  if (cfg.jmin > 0) lines.push(`Jmin = ${cfg.jmin}`)
  if (cfg.jmax > 0) lines.push(`Jmax = ${cfg.jmax}`)
  if (cfg.s1 > 0) lines.push(`S1 = ${cfg.s1}`)
  if (cfg.s2 > 0) lines.push(`S2 = ${cfg.s2}`)
  if (cfg.s3 > 0) lines.push(`S3 = ${cfg.s3}`)
  if (cfg.s4 > 0) lines.push(`S4 = ${cfg.s4}`)
  if (cfg.h1 > 0) lines.push(`H1 = ${cfg.h1}`)
  if (cfg.h2 > 0) lines.push(`H2 = ${cfg.h2}`)
  if (cfg.h3 > 0) lines.push(`H3 = ${cfg.h3}`)
  if (cfg.h4 > 0) lines.push(`H4 = ${cfg.h4}`)
  for (let i = 1; i <= 5; i++) {
    const v = cfg[`i${i}`]
    if (v && v.length > 0) lines.push(`I${i} = ${v}`)
  }
  return lines.join('\n')
})

// loadRecommended accepts a profile name. 'default' returns the
// upstream-recommended values (Jc=7/Jmin=16/Jmax=80, I-fields empty);
// 'aggressive' returns values tuned for active-DPI environments (Russia
// TSPU, China GFW, Iran — Jc=15/Jmin=40/Jmax=500, max padding, I1 TLS-Hello
// mimicry). H1-H4 are randomised on both profiles.
async function loadRecommended(profile = 'default') {
  if (loadingRecommended.value) return
  loadingRecommended.value = profile
  try {
    const resp = await getRecommendedObfuscation(profile)
    const recommended = resp?.obfuscation_config
    if (recommended) {
      Object.assign(cfg, defaultCfg(), recommended)
    }
  } catch (err) {
    // eslint-disable-next-line no-console
    console.error('Failed to load AWG recommended values:', err)
  } finally {
    loadingRecommended.value = false
  }
}
</script>

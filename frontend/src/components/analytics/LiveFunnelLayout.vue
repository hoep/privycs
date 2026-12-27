<template>
  <div class="panel lf-layout">
    <div class="ph">
      <span class="hl"><span class="gi"><slot name="icon" /></span> {{ title }}</span>
      <span class="lf-live" :class="[tone, { bad: error }]"><i></i>{{ status }}</span>
    </div>
    <p class="lf-sub">{{ subtitle }}</p>
    <div class="lf-layout-tiles"><slot name="tiles" /></div>
    <div class="lf-layout-grid">
      <div class="lf-layout-side"><slot name="left" /></div>
      <div class="lf-layout-center"><slot name="center" /></div>
      <div class="lf-layout-side"><slot name="right" /></div>
    </div>
  </div>
</template>

<script setup>
// Page layout of the Analytics live tabs: header, tiles, side tables around
// the large funnel.
defineProps({
  title: { type: String, default: '' },
  subtitle: { type: String, default: '' },
  status: { type: String, default: '' },
  error: { type: Boolean, default: false },
  tone: { type: String, default: 'teal' }, // teal | danger
})
</script>

<style>
/* not scoped: the slots are rendered by the parent tabs */
.lf-layout { min-width: 0; }
.lf-layout .lf-sub { margin: 0; padding: 10px 16px 0; font-size: 13px; color: var(--fg-2); }
.lf-layout .lf-live { font-family: var(--mono); font-size: 11px; display: inline-flex; align-items: center; gap: 6px; white-space: nowrap; }
.lf-layout .lf-live i { width: 7px; height: 7px; border-radius: 50%; animation: lf-layout-pulse 1.6s infinite; }
.lf-layout .lf-live.teal { color: var(--teal); }
.lf-layout .lf-live.teal i { background: var(--teal); }
.lf-layout .lf-live.danger { color: var(--danger-fg); }
.lf-layout .lf-live.danger i { background: var(--danger-fg); }
.lf-layout .lf-live.bad { color: var(--warn-fg); }
.lf-layout .lf-live.bad i { background: var(--warn-fg); animation: none; }
.lf-layout .lf-layout-tiles { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); border-bottom: 1px solid var(--line); margin-top: 10px; border-top: 1px solid var(--line); }
.lf-layout .lf-layout-grid { display: grid; grid-template-columns: 280px minmax(0, 1fr) 300px; gap: 14px; padding: 14px; }
.lf-layout .lf-layout-side { display: grid; gap: 14px; align-content: start; min-width: 0; }
.lf-layout .lf-layout-center { min-width: 0; }
.lf-layout .lf-box { border: 1px solid var(--line); border-radius: 10px; overflow: hidden; min-width: 0; }
.lf-layout .lf-box-h { display: flex; justify-content: space-between; align-items: center; gap: 8px; padding: 9px 12px; border-bottom: 1px solid var(--line); font-weight: 600; font-size: 13px; }
.lf-layout .lf-box-h .k { font-family: var(--mono); font-size: 10px; letter-spacing: .1em; color: var(--teal); text-transform: uppercase; font-weight: 500; }
/* fixed layout: a long client or signature name wraps instead of pushing
   the value column out of the box */
.lf-layout .lf-tbl { width: 100%; border-collapse: collapse; font-size: 12px; table-layout: fixed; }
.lf-layout .lf-tbl td { padding: 6px 12px; border-bottom: 1px solid var(--line); vertical-align: top; white-space: normal; overflow-wrap: anywhere; }
.lf-layout .lf-tbl td:first-child { width: auto; }
.lf-layout .lf-tbl td:last-child { width: 76px; padding-left: 4px; }
.lf-layout .lf-tbl tr:last-child td { border-bottom: 0; }
.lf-layout .lf-tbl td:last-child { text-align: right; font-family: var(--mono); font-variant-numeric: tabular-nums; color: var(--fg-2); white-space: nowrap; }
.lf-layout .lf-tbl .sub { color: var(--fg-3); font-size: 11px; }
.lf-layout .lf-tbl .dim { color: var(--fg-3); }
.lf-layout .lf-empty { padding: 10px 12px; font-size: 12px; color: var(--fg-3); }
.lf-layout .lf-canvas-full { display: block; width: 100%; height: min(70vh, 680px); border: 1px solid var(--line); border-radius: 10px; }
.lf-layout .lf-legend { display: flex; flex-wrap: wrap; gap: 14px; padding: 8px 4px 0; font-size: 11px; color: var(--fg-3); }
.lf-layout .lf-dot { display: inline-block; width: 7px; height: 7px; border-radius: 50%; margin-right: 6px; vertical-align: middle; }
.lf-layout .lf-feed { max-height: 300px; overflow: auto; }
.lf-layout .lf-feed-row { display: grid; grid-template-columns: 62px minmax(0, 1fr); gap: 8px; padding: 6px 12px; border-bottom: 1px solid var(--line); font-size: 12px; }
.lf-layout .lf-feed-row:last-child { border-bottom: 0; }
.lf-layout .lf-feed-row time { font-family: var(--mono); color: var(--fg-3); font-variant-numeric: tabular-nums; }
.lf-layout .lf-feed-row b { font-family: var(--mono); font-weight: 500; color: var(--danger-fg); }
.lf-layout .lf-feed-row .sub { color: var(--fg-3); font-size: 11px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
@keyframes lf-layout-pulse { 50% { opacity: .25; } }
@media (prefers-reduced-motion: reduce) { .lf-layout .lf-live i { animation: none; } }
@media (max-width: 1100px) {
  .lf-layout .lf-layout-grid { grid-template-columns: minmax(0, 1fr); }
  .lf-layout .lf-layout-side { grid-template-columns: repeat(auto-fit, minmax(240px, 1fr)); }
}
@media (max-width: 640px) {
  .lf-layout .lf-layout-tiles { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .lf-layout .lf-canvas-full { height: min(70vh, 520px); }
}
</style>

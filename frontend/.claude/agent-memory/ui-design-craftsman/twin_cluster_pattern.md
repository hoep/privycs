---
name: twin-cluster-pattern
description: Master/twin cluster rendering pattern for VPN interface views — table rows and cards with connector SVG, theme token for connector color, collapse/expand state.
metadata:
  type: project
---

## Twin Cluster Pattern

### Components and Composables
- `src/components/vpn/unified/TwinClusterConnector.vue` — SVG gutter element, variants: `trunk`, `elbow-mid`, `elbow-last`. Color via `currentColor` so it inherits from `text-border-secondary` set on parent.
- `src/composables/useClusterGrouping.js` — groups flat interface arrays into `{ master, twins[], key, isTwinOnly }` clusters. Exports `useClusterGrouping(interfacesRef, twinForFn, protocolOf)` and `shortAgentName(agentId)` (strips `agent-privycs-` prefix). Collapse state persisted to localStorage under `privycs.twinCluster.collapsed.<masterKey>`.

### Theme Token for Connector Color
`border-border-secondary` (gray-300 light / gray-700 dark) — the strongest available border token. Used in:
- `TwinClusterConnector` wrapper: `class="text-border-secondary"`
- Card twin indent: `class="border-l-2 border-border-secondary"`

**Why:** `border-border-strong` does not exist in this theme. `border-border-secondary` is the most visually distinct border token.

### Table View Pattern
```html
<template v-for="cluster in tableClusters" :key="cluster.key">
  <!-- Master row: collapse button, filled ◆ diamond on interface name if has twins -->
  <tr class="hover:bg-surface-hover">
    <td class="w-6 ..."> <!-- gutter: collapse button or empty span -->
    <!-- ... data cells using cluster.master.field ... -->
  </tr>
  <!-- Twin rows -->
  <template v-if="cluster.twins.length > 0 && !isCollapsed(cluster.key)">
    <tr v-for="(twin, twinIdx) in cluster.twins" :key="`proto-twin-${twin.id}`" class="hover:bg-surface-hover bg-surface-secondary/40">
      <td class="w-6 ... text-border-secondary align-top">
        <TwinClusterConnector :variant="twinIdx === cluster.twins.length - 1 ? 'elbow-last' : 'elbow-mid'" class="text-border-secondary" />
      </td>
      <!-- ... data cells using twin.field ... -->
    </tr>
  </template>
</template>
```

Table header must have an extra empty `<th scope="col" class="w-6 py-3 pl-1 pr-0" aria-label="Twin cluster"></th>` as first column.

### Card View Pattern
```html
<template v-for="cluster in tableClusters" :key="`cg-${cluster.key}`">
  <!-- Master card in normal grid -->
  <ul role="list" class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 mb-0">
    <li class="col-span-1 ...">
      <!-- card body with cluster.master.field -->
      <!-- ◆ (filled) diamond SVG in h3 title if cluster.twins.length > 0 -->
    </li>
  </ul>
  <!-- Twin cards: indented with left border -->
  <template v-if="cluster.twins.length > 0 && !isCollapsed(cluster.key)">
    <div v-for="(twin, twinIdx) in cluster.twins" :key="`proto-card-twin-${twin.id}`"
         class="relative pl-6 sm:pl-8 border-l-2 border-border-secondary mt-3">
      <!-- Elbow connector at top-left -->
      <div class="absolute -left-px top-0 text-border-secondary">
        <TwinClusterConnector :variant="twinIdx === cluster.twins.length - 1 ? 'elbow-last' : 'elbow-mid'" class="text-border-secondary" />
      </div>
      <ul role="list" class="grid ...">
        <li class="...">
          <!-- ◇ (open) diamond SVG in h3 title -->
          <!-- card body with twin.field; agent displayed as shortAgentName(twin.agent_id) with :title="twin.agent_id" -->
        </li>
      </ul>
    </div>
  </template>
</template>
```

### Diamond Markers
- Master with twins: filled diamond `<path d="M5 0.5L9.5 5L5 9.5L0.5 5Z" fill="currentColor" />` class `text-primary-500`
- Twin: open diamond `<path d="M5 0.8L9.2 5L5 9.2L0.8 5Z" stroke="currentColor" stroke-width="1.2" />` class `text-text-tertiary`
- Both: `width="10" height="10" viewBox="0 0 10 10" fill="none" aria-hidden="true"`

### How to apply
When adding or modifying VPN interface list views, use this cluster pattern for all table and card views. Do not revert to flat `v-for="iface in filteredInterfaces"` in those sections.

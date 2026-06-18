<!--
  BlankLayout — renders the routed page with no app chrome (no sidebar, header
  or breadcrumbs). Used by pages that bring their own full-viewport shell, such
  as the self-service portal (PortalShell). Keeps App.vue's global ToastContainer
  / DialogContainer intact since those live outside the layout.
-->
<template>
  <slot />
</template>

<script setup></script>

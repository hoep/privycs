<script setup>
// Mobile-only nav drop-down — visible only below the `sm` breakpoint
// (<640 px). Pages that already have a desktop-only horizontal nav
// (`hidden sm:inline-block` on each link) wrap this component around
// the same set of links so users on phones can still reach every
// section. Without this they saw a logo + a single action button on
// small screens and had no way to navigate.
//
// API:
//   <MobileNavMenu>
//     ...nav items go in the default slot...
//   </MobileNavMenu>
//
// The slot content is rendered inside an off-canvas drawer that
// slides down from the fixed nav-bar; tapping any link or the
// backdrop closes the drawer. Drawer uses the same Bars3 / XMark
// icons as the docs header so the affordance is consistent across
// the site.

import { ref } from 'vue'
import { Bars3Icon, XMarkIcon } from '@heroicons/vue/24/outline'

const open = ref(false)

function close() {
    open.value = false
}
</script>

<template>
    <!-- Hamburger button — visible ONLY on mobile (<640px). Placed
         inline next to the desktop nav-items so the layout stays a
         single flex row. -->
    <button
        @click="open = !open"
        class="sm:hidden p-2 rounded-lg text-text-secondary hover:bg-surface-hover transition-colors"
        :aria-label="open ? 'Close menu' : 'Open menu'"
        :aria-expanded="open"
    >
        <Bars3Icon v-if="!open" class="w-5 h-5" />
        <XMarkIcon v-else class="w-5 h-5" />
    </button>

    <!-- Drawer + backdrop. `fixed inset-x-0 top-16` sits flush under
         the fixed nav-bar (which is h-16). `z-40` keeps it below the
         cookie banner (z-100) but above page content (z-0/10). -->
    <Transition
        enter-active-class="transition duration-200 ease-out"
        enter-from-class="opacity-0 -translate-y-2"
        enter-to-class="opacity-100 translate-y-0"
        leave-active-class="transition duration-150 ease-in"
        leave-from-class="opacity-100 translate-y-0"
        leave-to-class="opacity-0 -translate-y-2"
    >
        <div v-if="open" class="sm:hidden fixed inset-x-0 top-16 z-40 bg-surface border-b border-border shadow-lg">
            <nav
                class="flex flex-col py-2 px-4"
                @click="close"
            >
                <!-- Tailwind: full-width tap targets ≥44 px high
                     (WCAG 2.5.5). The space-y-1 gives every direct
                     child a fresh hit area. -->
                <div class="flex flex-col gap-1">
                    <slot />
                </div>
            </nav>
        </div>
    </Transition>

    <!-- Backdrop — clicking outside closes the drawer. Same z layer
         as the drawer so the drawer panel sits above the dim. Mobile
         only. -->
    <Transition
        enter-active-class="transition duration-200 ease-out"
        enter-from-class="opacity-0"
        enter-to-class="opacity-100"
        leave-active-class="transition duration-150 ease-in"
        leave-from-class="opacity-100"
        leave-to-class="opacity-0"
    >
        <div
            v-if="open"
            class="sm:hidden fixed inset-0 top-16 z-30 bg-black/30"
            @click="close"
            aria-hidden="true"
        />
    </Transition>
</template>

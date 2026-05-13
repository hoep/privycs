<template>
  <!-- The mk16.de original brand mark used as a CSS mask-image.
       The mask treats the SVG as pure alpha geometry: backgroundColor
       fills wherever the mask is opaque, and the SVG's internal
       multi-colour composition + any background fills are discarded.
       Net effect: tintable single-colour silhouette of the real
       brand mark, sized to the requested h-/w- class.

       Why mask-image and not inline <path>: the source SVG uses
       internal masks that don't round-trip cleanly through Vue's
       inline-<path> template. mask-image leaves the source alone
       and lets the browser rasterise it once.

       Tint default: AmneziaWgIndigo (#6366F1), matched to the
       Android theme used by the client apps. Pass tint='white'
       (or any CSS colour) when the icon sits on a coloured button
       background where the brand colour would wash out. -->
  <div
    role="img"
    :aria-label="alt"
    class="inline-block"
    :class="sizeClass"
    :style="maskStyle"
  ></div>
</template>

<script setup>
import { computed } from 'vue'
import amneziaLogo from '@/assets/logos/amneziawg.svg'

const props = defineProps({
  alt: {
    type: String,
    default: 'AmneziaWG',
  },
  // Tailwind size class (override default h-4 w-4).
  sizeClass: {
    type: String,
    default: 'h-4 w-4',
  },
  // Optional silhouette colour override. Default is the AmneziaWgIndigo
  // brand colour (#6366F1, matched to the Android theme). Pass any CSS
  // colour string (e.g. 'white', '#fff', 'currentColor') for buttons
  // that sit on coloured backgrounds.
  tint: {
    type: String,
    default: '#6366F1',
  },
})

const maskStyle = computed(() => ({
  backgroundColor: props.tint,
  maskImage: `url("${amneziaLogo}")`,
  WebkitMaskImage: `url("${amneziaLogo}")`,
  maskRepeat: 'no-repeat',
  WebkitMaskRepeat: 'no-repeat',
  maskSize: 'contain',
  WebkitMaskSize: 'contain',
  maskPosition: 'center',
  WebkitMaskPosition: 'center',
}))
</script>

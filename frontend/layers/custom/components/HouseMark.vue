<script setup lang="ts">
  // The house as a logo mark: a filled silhouette of the front (spire, dormer, hipped roof, chimney,
  // cornice, porch roof, steps) with lit windows, on the same grid as GibsonFacade.vue so the two
  // match. The body takes `currentColor`; the windows take the gaslight color under the Gibson
  // themes and the theme's primary otherwise. It is the app logo (components/App/Logo.vue, HeaderText.vue).
  withDefaults(defineProps<{ label?: string }>(), { label: "Homebox" });

  const L = 136; // left column: bay and front window
  const R = 279; // right column: arched windows and door
  const arches = [R - 38, R + 4];
</script>

<template>
  <!-- eslint-disable tailwindcss/no-custom-classname -->
  <svg viewBox="28 0 344 432" role="img" :aria-label="label" class="x-house-mark" fill="currentColor">
    <g>
      <rect x="79" y="24" width="26" height="70" />
      <polygon points="163,59 200,0 237,59" />
      <polygon points="116,57 126,51 274,51 284,57 284,106 116,106" />
      <polygon points="40,104 120,79 280,79 360,104" />
      <rect x="38" y="101" width="324" height="11" />
      <rect x="44" y="110" width="312" height="296" />
      <rect x="36" y="220" width="328" height="12" />
      <polygon :points="`${R - 43},404 ${R + 43},404 ${R + 47},432 ${R - 47},432`" />
      <rect x="32" y="400" width="336" height="8" />
    </g>
    <g class="x-house-mark-glass">
      <rect x="144" y="72" width="23" height="31" />
      <rect x="233" y="72" width="23" height="31" />
      <path d="M184.5,103 V64 A15.5 15.5 0 0 1 215.5,64 V103 Z" />
      <polygon :points="`${L - 51},137 ${L - 35},134 ${L - 35},207 ${L - 51},204`" />
      <rect :x="L - 25" y="134" width="50" height="73" />
      <polygon :points="`${L + 35},134 ${L + 51},137 ${L + 51},204 ${L + 35},207`" />
      <path v-for="x in arches" :key="x" :d="`M${x + 4},213 V169 A13 13 0 0 1 ${x + 30},169 V213 Z`" />
      <rect :x="L - 27" y="293" width="54" height="44" />
      <rect :x="R - 37" y="288" width="74" height="90" />
    </g>
  </svg>
</template>

<style scoped>
  .x-house-mark-glass {
    fill: hsl(var(--x-glow, var(--primary)));
  }
</style>

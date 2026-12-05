<script setup lang="ts">
  // Replaces upstream's components/App/HeaderText.vue (the "HomeBox" wordmark with a box for the
  // "o") with the house mark and the name in text (TASKS H6). Wired in ../../nuxt.config.ts; upstream's
  // file is untouched. Upstream renders it with `class="h-6"`.
  import HouseMark from "../HouseMark.vue";
</script>

<template>
  <span class="inline-flex items-center gap-2 text-secondary-foreground">
    <HouseMark class="-my-1.5 h-9 w-auto shrink-0" />
    <span class="x-wordmark text-2xl font-bold leading-none tracking-tight">HomeBox</span>
  </span>
</template>

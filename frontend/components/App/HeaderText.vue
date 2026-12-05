<script setup lang="ts">
  // Header wordmark (TASKS H6, S3): the house mark and the name, in place of upstream's
  // "HomeBox" wordmark with a box for the "o". Rendered with `class="h-6"`.
  import HouseMark from "~~/layers/custom/components/HouseMark.vue";
</script>

<template>
  <span class="inline-flex items-center gap-2 text-secondary-foreground">
    <HouseMark class="-my-1.5 h-9 w-auto shrink-0" />
    <span class="x-wordmark text-2xl font-bold leading-none tracking-tight">HomeBox</span>
  </span>
</template>

<script setup lang="ts">
  // Replaces upstream's components/App/Logo.vue (the box) with the house (TASKS H6). Wired in
  // ../../nuxt.config.ts; upstream's file is untouched.
  import HouseMark from "../HouseMark.vue";
</script>

<template>
  <HouseMark class="block size-full text-secondary" />
</template>

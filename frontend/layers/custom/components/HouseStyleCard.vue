<script setup lang="ts">
  // "House style" picker (TASKS H2): Light / Night / Off, each previewed with the facade drawing in
  // that theme's colors.
  import { useI18n } from "vue-i18n";
  import BaseCard from "@/components/Base/Card.vue";
  import type { HouseStyle } from "../lib/house";
  import { HOUSE_THEMES } from "../lib/house";
  import { useHouseStyle } from "../composables/useHouseStyle";
  import GibsonFacade from "./GibsonFacade.vue";

  const { t } = useI18n();
  const { style, offTheme, setStyle } = useHouseStyle();

  const options = computed<Array<{ value: HouseStyle; theme: string }>>(() => [
    { value: "light", theme: HOUSE_THEMES.light },
    { value: "night", theme: HOUSE_THEMES.night },
    { value: "off", theme: offTheme.value },
  ]);

  // Upstream's default theme is the bare `homebox` class (`:root,.homebox` in main.css); every other
  // theme is `theme-<name>`. The Off preview also drops the Gibson-only drawing colors it would
  // otherwise inherit from <html>.
  function previewClass(o: { value: HouseStyle; theme: string }): string[] {
    if (o.value !== "off") return [`theme-${o.theme}`];
    return [o.theme === "homebox" ? "homebox" : `theme-${o.theme}`, "x-no-house-vars"];
  }
</script>

<template>
  <BaseCard>
    <template #title>{{ t("x.house.style.title") }}</template>
    <template #subtitle>{{ t("x.house.style.subtitle") }}</template>
    <div role="radiogroup" :aria-label="t('x.house.style.title')" class="grid grid-cols-3 gap-3 p-4">
      <button
        v-for="o in options"
        :key="o.value"
        type="button"
        role="radio"
        :aria-checked="style === o.value"
        :data-testid="`x-house-style-${o.value}`"
        class="overflow-hidden rounded-md border-2 text-left transition-colors focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2"
        :class="style === o.value ? 'border-primary' : 'border-transparent hover:border-border'"
        @click="setStyle(o.value)"
      >
        <!-- the theme class scopes that theme's variables to the preview -->
        <div :class="previewClass(o)" class="bg-background text-foreground">
          <GibsonFacade :label="t(`x.house.style.${o.value}`)" />
          <div class="flex items-center justify-between px-2 py-1.5 text-sm font-medium">
            <span>{{ t(`x.house.style.${o.value}`) }}</span>
            <span class="flex gap-0.5" aria-hidden="true">
              <span class="size-3 rounded-sm bg-primary" />
              <span class="size-3 rounded-sm bg-secondary" />
              <span class="size-3 rounded-sm bg-accent" />
            </span>
          </div>
        </div>
      </button>
    </div>
  </BaseCard>
</template>

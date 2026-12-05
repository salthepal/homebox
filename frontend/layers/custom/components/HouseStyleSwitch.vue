<script setup lang="ts">
  // Compact "House style" switch (TASKS H2, H6): Light / Night / Off as a small segmented control,
  // so choosing the theme doesn't take a whole section of the home page.
  import { useI18n } from "vue-i18n";
  import MdiWeatherSunny from "~icons/mdi/weather-sunny";
  import MdiWeatherNight from "~icons/mdi/weather-night";
  import MdiPaletteOutline from "~icons/mdi/palette-outline";
  import type { HouseStyle } from "../lib/house";
  import { useHouseStyle } from "../composables/useHouseStyle";

  const { t } = useI18n();
  const { style, setStyle } = useHouseStyle();

  const options = [
    { value: "light" as HouseStyle, icon: MdiWeatherSunny },
    { value: "night" as HouseStyle, icon: MdiWeatherNight },
    { value: "off" as HouseStyle, icon: MdiPaletteOutline },
  ];
</script>

<template>
  <div
    role="radiogroup"
    :aria-label="t('x.house.style.title')"
    :title="t('x.house.style.subtitle')"
    class="inline-flex items-center gap-0.5 rounded-md border bg-background p-0.5 text-xs"
  >
    <button
      v-for="o in options"
      :key="o.value"
      type="button"
      role="radio"
      :aria-checked="style === o.value"
      :data-testid="`x-house-style-${o.value}`"
      class="inline-flex items-center gap-1 rounded px-2 py-1 font-medium transition-colors focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-1"
      :class="style === o.value ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:bg-accent/60'"
      @click="setStyle(o.value)"
    >
      <component :is="o.icon" class="size-3.5" aria-hidden="true" />
      <span>{{ t(`x.house.style.${o.value}`) }}</span>
    </button>
  </div>
</template>

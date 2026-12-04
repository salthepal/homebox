<script setup lang="ts">
  // Item page tab: this item's recurring maintenance schedules.
  import { useI18n } from "vue-i18n";
  import type { EntityOut } from "~~/lib/api/types/data-contracts";
  import BaseContainer from "@/components/Base/Container.vue";
  import BaseSectionHeader from "@/components/Base/SectionHeader.vue";
  import RecurringPanel from "../../../../components/RecurringPanel.vue";

  const props = defineProps<{ item: EntityOut }>();
  const { t } = useI18n();
</script>

<template>
  <BaseContainer class="flex flex-col gap-2">
    <BaseSectionHeader> {{ t("x.recurring.item_tab") }} </BaseSectionHeader>
    <p class="text-sm text-muted-foreground">{{ t("x.recurring.item_hint") }}</p>
    <RecurringPanel :entity-id="props.item.id" />
  </BaseContainer>
</template>

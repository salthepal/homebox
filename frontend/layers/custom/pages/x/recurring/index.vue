<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import BaseContainer from "@/components/Base/Container.vue";
  import BaseSectionHeader from "@/components/Base/SectionHeader.vue";
  import RecurringPanel from "../../../components/RecurringPanel.vue";

  const { t } = useI18n();

  definePageMeta({
    middleware: ["auth"],
  });
  useHead({
    title: "HomeBox | " + t("x.recurring.title"),
  });
</script>

<template>
  <BaseContainer class="flex flex-col gap-4">
    <div>
      <BaseSectionHeader> {{ t("x.recurring.title") }} </BaseSectionHeader>
      <p class="text-sm text-muted-foreground">{{ t("x.recurring.subtitle") }}</p>
    </div>
    <RecurringPanel />
  </BaseContainer>
</template>

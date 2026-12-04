<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import { Badge } from "@/components/ui/badge";
  import { Progress } from "@/components/ui/progress";
  import type { XProject } from "../lib/api/client";
  import { projectCosts, projectProgress } from "../lib/projects";
  import { fmtDay } from "../composables/useDates";
  import { useItemNames } from "../composables/useItemNames";
  import { useMoney } from "../composables/useMoney";

  const props = defineProps<{ project: XProject }>();
  const { t } = useI18n();
  const { resolve, seed, nameOf } = useItemNames();
  const formatMoney = useMoney();

  const progress = computed(() => projectProgress(props.project));
  const costs = computed(() => projectCosts(props.project));

  watch(
    () => props.project.entity_ids,
    ids => {
      seed(props.project.entities);
      return resolve(ids);
    },
    { immediate: true }
  );
</script>

<template>
  <NuxtLink
    :to="`/x/projects/${project.id}`"
    class="flex flex-col gap-2 rounded-lg border bg-card p-3 text-card-foreground shadow-sm transition-colors hover:bg-accent/40"
    data-testid="x-project-card"
  >
    <div class="flex items-start justify-between gap-2">
      <span class="font-medium leading-tight">{{ project.name }}</span>
      <Badge v-if="project.priority > 0" variant="outline" class="shrink-0">
        {{ t(`x.projects.priority.${project.priority}`) }}
      </Badge>
    </div>

    <div class="flex flex-col gap-1">
      <Progress :model-value="progress.percent" :aria-label="t('x.projects.progress_label')" />
      <span class="text-xs text-muted-foreground">{{
        progress.total === 0
          ? t("x.projects.card.no_steps")
          : t("x.projects.card.progress", { done: progress.done, total: progress.total })
      }}</span>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-x-3 text-xs text-muted-foreground">
      <span :class="costs.overBudget ? 'font-medium text-destructive' : ''">{{
        costs.budget !== null
          ? t("x.projects.card.cost", { actual: formatMoney(costs.actual), budget: formatMoney(costs.budget) })
          : t("x.projects.card.cost_no_budget", { actual: formatMoney(costs.actual) })
      }}</span>
      <span v-if="project.target_date">{{ t("x.projects.card.target", { date: fmtDay(project.target_date) }) }}</span>
    </div>

    <div v-if="project.entity_ids.length" class="flex flex-wrap gap-1">
      <Badge v-for="id in project.entity_ids" :key="id" variant="secondary" class="max-w-full truncate">
        {{ nameOf(id) }}
      </Badge>
    </div>
  </NuxtLink>
</template>

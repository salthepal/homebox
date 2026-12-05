<script setup lang="ts">
  // "Complete step" dialog: the day it was done (the user's calendar, defaults to today), actual cost, and
  // "log as maintenance" (default on when the step has an item).
  import { useI18n } from "vue-i18n";
  import { DialogRoot } from "reka-ui";
  import { Button } from "@/components/ui/button";
  import { DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
  import { Input } from "@/components/ui/input";
  import { Label } from "@/components/ui/label";
  import FormCheckbox from "~/components/Form/Checkbox.vue";
  import type { XCompleteStepInput, XProjectStep } from "../lib/api/client";
  import { localDay, parseMoney } from "../lib/projects";
  import { useItemNames } from "../composables/useItemNames";

  const props = defineProps<{ step: XProjectStep | null; saving?: boolean }>();
  const open = defineModel<boolean>("open", { required: true });
  const emit = defineEmits<{ (e: "submit", input: XCompleteStepInput): void }>();

  const { t } = useI18n();
  const { resolve, nameOf } = useItemNames();

  const actual_cost = ref("");
  const date = ref(localDay());
  const log_as_maintenance = ref(false);
  const hasItem = computed(() => !!props.step?.entity_id);

  watch(
    open,
    async isOpen => {
      if (!isOpen || !props.step) return;
      actual_cost.value =
        props.step.actual_cost != null
          ? String(props.step.actual_cost)
          : props.step.est_cost != null
            ? String(props.step.est_cost)
            : "";
      log_as_maintenance.value = !!props.step.entity_id;
      date.value = localDay();
      await resolve([props.step.entity_id]);
    },
    { immediate: true }
  );

  function submit() {
    emit("submit", {
      date: date.value || localDay(),
      actual_cost: parseMoney(actual_cost.value),
      log_as_maintenance: hasItem.value && log_as_maintenance.value,
    });
  }
</script>

<template>
  <DialogRoot v-model:open="open">
    <DialogContent>
      <DialogHeader>
        <DialogTitle>{{ t("x.projects.steps.complete_dialog.title") }}</DialogTitle>
      </DialogHeader>

      <form class="flex flex-col gap-3" @submit.prevent="submit">
        <p class="text-sm font-medium">{{ step?.title }}</p>

        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div class="flex flex-col gap-1.5">
            <Label for="x-c-date">{{ t("x.projects.steps.complete_dialog.date") }}</Label>
            <Input id="x-c-date" v-model="date" type="date" :max="localDay()" required data-testid="x-complete-date" />
          </div>
          <div class="flex flex-col gap-1.5">
            <Label for="x-c-cost">{{ t("x.projects.steps.complete_dialog.actual_cost") }}</Label>
            <Input
              id="x-c-cost"
              v-model="actual_cost"
              type="number"
              min="0"
              step="0.01"
              inputmode="decimal"
              autofocus
            />
          </div>
        </div>

        <div class="flex flex-col gap-1">
          <FormCheckbox
            v-if="hasItem"
            v-model="log_as_maintenance"
            :label="t('x.projects.steps.complete_dialog.log_as_maintenance')"
            data-testid="x-complete-log"
          />
          <span class="text-xs text-muted-foreground">{{
            hasItem
              ? t("x.projects.steps.complete_dialog.log_hint", { item: nameOf(step?.entity_id) })
              : t("x.projects.steps.complete_dialog.log_needs_item")
          }}</span>
        </div>

        <DialogFooter>
          <Button type="button" variant="ghost" @click="open = false">{{ t("x.projects.form.cancel") }}</Button>
          <Button type="submit" :disabled="saving" data-testid="x-complete-confirm">
            {{ t("x.projects.steps.complete_dialog.confirm") }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </DialogRoot>
</template>
